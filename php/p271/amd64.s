//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp14 ·gcasmH14
#define Hp141 ·gcasmH141
#define Hp210 ·gcasmH210
#define Hp331 ·gcasmH331
#define Hp36 ·gcasmH36
#define Hp395 ·gcasmH395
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
#define Ty18 ·gcasmType18
#define Ty19 ·gcasmType19
#define Ty2 ·gcasmType2
#define Ty20 ·gcasmType20
#define Ty21 ·gcasmType21
#define Ty22 ·gcasmType22
#define Ty23 ·gcasmType23
#define Ty24 ·gcasmType24
#define Ty25 ·gcasmType25
#define Ty26 ·gcasmType26
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Ty8 ·gcasmType8
#define Ty9 ·gcasmType9

#define A MOVL
#define B MOVQ
#define C NO_LOCAL_POINTERS
#define D MOVLQSX
#define a (SP)
#define E AX
#define F CX
#define G DX
#define H BX
#define I LEAL
#define J CMPL
#define K TESTL
#define L SI
#define M RET
#define N CALL
#define O MOVBLZX
#define P XORL
#define Q ADDL
#define R R10
#define S DI
#define T JNE
#define U JEQ
#define V R11
#define W R8
#define X JMP
#define Y R9
#define Z R12
#define c TESTB
#define d SP
#define f ADDQ
#define g R13
#define j SUBL
#define k R15
#define l MOVWLZX
#define n CMOVLNE
#define q ANDL
#define r SHRL
#define s MOVSD
#define t CMPQ
#define u SARL
#define v MOVWQSX
#define w MOVB
#define y SHLL
#define z INCL
#define AA IMUL3L
#define AB MOVBQSX
#define AC SHLQ
#define AD IMULL
#define AE ORL
#define AF LEAQ
#define AG JHI
#define AH CMOVLGT
#define AI XCHGL
#define AJ SETEQ
#define AK DECL
#define AM XORQ
#define AN SETNE
#define AO TESTQ
#define AP CMOVLEQ
#define AQ BYTE
#define AR JLS
#define AS JCC
#define AT SHRQ
#define AU UCOMISD
#define AV ADDSD
#define AW MULSD
#define AY JGT
#define AZ SETHI
#define Aa SETCS
#define Ac JCS
#define Ad MOVW
#define Af IMULQ
#define Ag BTL
#define Ah MOVUPS
#define Aj XORPS
#define Ak JGE
#define Al CMOVLGE
#define Am SUBQ
#define An ROLL
#define Aq NEGL
#define Ar JLE
#define As ADJSP
#define At CMOVLLT
#define Au JLT
#define Av ORQ
#define Aw LONG
#define Ay SUBSD
#define Az SETGT
#define BA CVTSL2SD
#define BB CMOVLHI
#define BC CVTSQ2SD
#define BD MULQ
#define BE NEGQ
#define BF CMOVLLS
#define BG SARQ
#define BH SETLT
#define BI CMOVLCS
#define BJ DIVQ
#define BK NOTL
#define BM CMOVQLT
#define BN CVTTSD2SQ
#define BO DIVSD
#define BQ CMOVQNE
#define BR ROLQ
#define BS MOVSS
#define BT INCQ
#define BU CMOVQHI
#define BV SETCC
TEXT ·Fn10015(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	8(H),F;f	32(E),F;A(F),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn10034(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;B	·_consts+880(SB),G;A(E)(G*1),G;I	8(F),H;A$4,(E)(H*1);A	F,F;B	G,(E)(F*1)
M

TEXT ·Fn10064(SB),$48-12
C
B m+0(FP),E
B	32(E),G;f	·_consts+888(SB),G;A(G),H;K	H,H;T	a0;P	G,G;X	a1;a0:A$8693342,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;AJ	DL;O	DL,G;a1:A	G,E
A E,r0+8(FP)
M

TEXT ·Fn10079(SB),$72-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$8,H;A$7,F;A$9169016,S;A$8534839,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn9927(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),L
Q$24,L;A(G)(L*1),H;P	F,F;A$7710,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn9890(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn10095(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;A(L)(G*1),L;Q$8,L;A(L)(G*1),H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),E
B	32(E),E
A	l0+8(FP),F
A	F,F;A$1,(E)(F*1);a0:
M

TEXT ·Fn10116(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	H,F;f	32(E),F;A(F),F;A	F,40a;A$20,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;A	E,44a
B	m+0(FP),F
B	32(F),G;I	4(E),L;A$7,(G)(L*1);A	E,L;A$8546690,(G)(L*1);B	F,E;A$9436744,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;A	44a,G;I	16(G),L;A$0,(F)(L*1);I	12(G),L;A$0,(F)(L*1);I	8(G),L;A	E,(F)(L*1);A	40a,L;Q$8,L;X	a1;a0:I	12(H),L;a1:A	L,E;A(F)(E*1),H;K	H,H;T	a0;A	G,(F)(E*1)
M

TEXT ·Fn10118(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;A(L)(G*1),L;A	L,44a;Q$20,F;A(F)(G*1),H;Q$20,H;A	H,48a;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	E,40a
B	m+0(FP),E
A$20,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;A	E,52a
B	m+0(FP),F
B	32(F),G;I	4(E),L;A$8,(G)(L*1);A	E,L;A$8934998,(G)(L*1);B	F,E;A	48a,H;A	40a,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;A	52a,G;I	16(G),L;A$0,(F)(L*1);I	12(G),L;A$0,(F)(L*1);I	8(G),L;A	E,(F)(L*1);A	44a,L;Q$8,L;X	a1;a0:I	12(H),L;a1:A	L,E;A(E)(F*1),H;K	H,H;T	a0;A	G,(F)(E*1)
M

TEXT ·Fn10270(SB),$40-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),Y;I	44(H),R;A(R)(Y*1),R;K	R,R;U	a0;I	8(H),V;B	64(E),Z;D	R,R;A(V)(Y*1),H;t	Z,R;AR	a2;B	56(E),Y;AC$4,R;B(Y)(R*1),V;B	8(Y)(R*1),G;B	Ty0(SB),Y;t	V,Y;T	a1
B	E,m+0(FP)
B(G),Y;A	S,W;P	S,S;N	Y
B	m+0(FP),Y
J	40(Y),$0;U	a0
M
a0:
M
a1:B	V,E;B	Y,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn10271(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),R;I	40(H),V;A(V)(R*1),V;K	V,V;U	a0;I	8(H),Z;B	64(E),g;D	V,V;A(Z)(R*1),H;t	g,V;AR	a2;B	56(E),R;AC$4,V;B(R)(V*1),Z;B	8(R)(V*1),G;B	Ty2(SB),R;t	Z,R;T	a1
B	E,m+0(FP)
B(G),R;A	W,Y;A	S,W;P	S,S;N	R
B	m+0(FP),R
J	40(R),$0;U	a0
M
a0:
M
a1:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn10387(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$8851011,H;B E,(d);A H,8a;N ·gcasmFwdFn37176(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$8721985,H;B E,(d);A H,8a;N ·gcasmFwdFn37176(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(F),F;B	·_consts+896(SB),G;A$0,(F)(G*1);B	·_consts+904(SB),G;A$23486,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn10447(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:A	G,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$48,G;B(F)(G*1),F;a2:B	F,E
B E,r0+16(FP)
M

TEXT ·Fn10448(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),G;I	8(H),L;A(G)(L*1),H;K	H,H;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,44a;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l1+12(FP),F
A	F,F
B	m+0(FP),G
f	32(G),F;A	E,(F);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn1047(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+128(SB),F;A(E)(F*1),F;A	H,G;A	F,(E)(G*1);Q$12,F;z(E)(F*1)
M

TEXT ·Fn10549(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;X	a1;a0:B	32(E),L;A	F,G;B	L,F;a1:I	8(G),L;A(L)(F*1),F;A	F,36a;A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a2;A	36a,F;K	F,F;T	a0
M
a2:
M

TEXT ·Fn10602(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	136(H),G;A(F)(G*1),G;I	513(G),H;O(F)(H*1),F;Q$513,G;K	F,F;A$9432357,E;n	G,E
A E,r0+16(FP)
M

TEXT ·Fn1064(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$9403849,H;A$10391936,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11232(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0;A$9511215,H;A$10391992,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11119(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn10641(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(E),G;Q$792,H;A(G)(H*1),E;A	F,(G)(H*1)
A E,r0+16(FP)
M

TEXT ·Fn10743(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$52,G;A(G)(F*1),G;Q$16,G;B(F)(G*1),F;a2:B	F,E
B E,r0+16(FP)
M

TEXT ·Fn10744(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$52,G;A(G)(F*1),G;Q$8,G;B(F)(G*1),F;a2:B	F,E
B E,r0+16(FP)
M

TEXT ·Fn10746(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$36,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10747(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$32,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10748(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$52,G;A(F)(G*1),G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10749(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$88,G;A(G)(F*1),G;Q$520,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10750(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$88,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10756(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$52,G;A(G)(F*1),G;Q$4,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10794(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	32(H),G;A(F)(G*1),G;K	G,G;T	a0;I	56(H),G;O(F)(G*1),G;J	G,$1;U	a0;P	F,F;X	a1;a0:I	40(H),G;A(F)(G*1),F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10797(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	32(H),G;I	624(H),L;B(F)(L*1),L;DECQ	L;B(F)(G*1),G;t	G,L;AR	a0;I	40(H),G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10798(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;I	32(H),L;B(G)(L*1),L;Q$624,H;t	F,L;CMOVQCS	F,L;B	L,(G)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn1082(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	64(H),G;f	32(E),G;O(G),G;J	G,$1;U	a1
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn10828(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;B$0,(E)(F*1);I	16(H),G;A$0,(E)(G*1);A	H,G;B$0,(E)(G*1);A$27830356,(E)(F*1)
M

TEXT ·Fn1083(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	64(H),G;f	32(E),G;O(G),G;J	G,$1;T	a0;A	F,H;A	S,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn11466(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:A	F,H;A	S,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn11465(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn10830(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;B$0,(E)(F*1);I	16(H),G;B$0,(E)(G*1);A	H,G;B$0,(E)(G*1);A$27830392,(E)(F*1)
M

TEXT ·Fn10835(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;B$0,(E)(F*1);I	16(H),G;A$0,(E)(G*1);A	H,G;B$0,(E)(G*1);A$27830440,(E)(F*1)
M

TEXT ·Fn10839(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;B$0,(E)(F*1);I	16(H),G;A$0,(E)(G*1);A	H,G;B$0,(E)(G*1);A$27830488,(E)(F*1)
M

TEXT ·Fn10920(SB),$24-8
C
B m+0(FP),E
B	32(E),F;B	·_consts+720(SB),G;Ad$1,(F)(G*1);B	·_consts+912(SB),G;A(F)(G*1),H;q$-16,H;AE$2,H;A	H,(F)(G*1);B	·_consts+920(SB),G;O(F)(G*1),F;K	F,F;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn13860(SB)
B	m+0(FP),F
J	40(F),$0;T	a0;N Hp14(SB);X	a2;a0:
M
a1:
M
a2:X	a2

TEXT ·Fn10927(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;Q$20,F;X	a1;a0:A	H,F;a1:I	1(F),H;A	F,L;f	G,L;AB(L),L;O	SIB,S;J	S,$32;T	a2;A	H,F;X	a1;a2:I-14(L),W;J	W,$-6;AG	a0;J	S,$43;T	a3;A$1,E;X	a4;a3:J	S,$45;T	a5;P	E,E;a4:A	H,S;f	G,S;AB(S),L;X	a6;a5:A	F,H;A$1,E;a6:I-48(L),F;J	F,$9;AG	a7;z	H;P	L,L;X	ac;a7:P	F,F;a8:B	F,H;BE	F;K	E,E;BQ	F,H;t	H,$-1;Au	a9;B	·_consts+928(SB),F;B	H,(G)(F*1);P	E,E;X	aa;a9:A$-1,E;aa:
A E,r0+32(FP)
M
ab:z	H;A	S,F;ac:f	L,L;AF(L)(L*4),L;A	H,S;f	G,S;AB(S),S;Q$-48,S;A	F,F;Am	F,L;J	S,$10;Ac	ab;B	L,F;X	a8

TEXT ·Fn10930(SB),$32-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),W;Q	S,L;A	L,L;I	20(F),S;K	F,F;A$0,Y;n	S,Y;A	Y,(W)(L*1);B	·_consts+936(SB),L;A(W)(L*1),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a2;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty3(SB),H;t	W,H;T	a1
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:P	E,E
A E,r0+32(FP)
M
a1:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn10938(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;Q$20,F;X	a1;a0:A	H,F;a1:I	1(F),H;A	F,L;f	G,L;AB(L),L;O	SIB,S;J	S,$32;T	a2;A	H,F;X	a1;a2:I-14(L),W;J	W,$-6;AG	a0;J	S,$43;T	a3;A$1,E;X	a4;a3:J	S,$45;T	a5;P	E,E;a4:A	H,S;f	G,S;AB(S),L;X	a6;a5:A	F,H;A$1,E;a6:I-48(L),F;J	F,$9;AG	a7;z	H;P	L,L;X	ac;a7:P	F,F;a8:B	F,H;BE	F;K	E,E;BQ	F,H;t	H,$-1;Au	a9;B	·_consts+944(SB),F;B	H,(G)(F*1);P	E,E;X	aa;a9:A$-1,E;aa:
A E,r0+32(FP)
M
ab:z	H;A	S,F;ac:f	L,L;AF(L)(L*4),L;A	H,S;f	G,S;AB(S),S;Q$-48,S;A	F,F;Am	F,L;J	S,$10;Ac	ab;B	L,F;X	a8

TEXT ·Fn10948(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;l(F)(G*1),G;AK	G;l	G,G;J	G,$2;AG	a0;B	·_consts+952(SB),H;Q	H,G;O(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn10959(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;f	·_consts+912(SB),E;A(E),F;q$-16,F;q$15,H;AE	H,F;A	F,(E)
M

TEXT ·Fn10960(SB),$0-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+912(SB),G;O(F)(G*1),E;B	·_consts+960(SB),G;A(G)(F*1),G;B	·_consts+968(SB),H;A(H)(F*1),F;K	G,G;A$0,G;A$16,H;n	H,G;AE	G,E;K	F,F;A$0,F;A$32,G;n	G,F;AE	F,E
A E,r0+8(FP)
M

TEXT ·Fn10968(SB),$48-8
C
B m+0(FP),E
B	32(E),F;f	·_consts+960(SB),F;J(F),$0;U	a2
B	E,m+0(FP)
X	a1;a0:B	F,E;a1:A$1,H;B E,(d);A H,8a;N ·gcasmFwdFn10967(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;K	E,E;U	a2;B	32(F),G;f	·_consts+960(SB),G;J(G),$0;T	a0;a2:
M
a3:
M

TEXT ·Fn10970(SB),$0-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+960(SB),G;A(F)(G*1),G;K	G,G;T	a0;P	E,E
A E,r0+8(FP)
M
a0:B	·_consts+976(SB),G;A(F)(G*1),E
A E,r0+8(FP)
M

TEXT ·Fn11004(SB),$48-8
C
B m+0(FP),E
B	32(E),G;f	·_consts+984(SB),G;A(G),H;A$9182133,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),E
B	32(E),F;f	·_consts+992(SB),F;J(F),$0;T	a0;B E,(d);N ·gcasmFwdFn11068(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn11027(SB),$0-8
C
B m+0(FP),E
B	32(E),E;B	·_consts+1000(SB),F;A$0,(E)(F*1);B	·_consts+1008(SB),F;A$0,(E)(F*1);B	·_consts+1016(SB),F;w$0,(E)(F*1)
M

TEXT ·Fn11055(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;U	a0
A	H,l0+8(FP)
A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a2;B	32(E),F
A	l0+8(FP),H
a0:I	4(H),G;A(G)(F*1),H;K	H,H;U	a1;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;a1:
M
a2:
M

TEXT ·Fn11076(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+1024(SB),F;O(E)(F*1),F;J	F,$1;T	a0;B	·_consts+1032(SB),F;A(E)(F*1),F;K	F,F;T	a1;a0:B	·_consts+1040(SB),F;A	H,(E)(F*1);a1:
M

TEXT ·Fn11078(SB),$32-8
C
B m+0(FP),E
B	32(E),L;B	·_consts+1048(SB),S;A(S)(L*1),S;K	S,S;U	a1;B	·_consts+1056(SB),W;B	64(E),Y;D	S,S;A(W)(L*1),H;t	Y,S;AR	a3;B	56(E),L;AC$4,S;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty4(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn11097(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	20(H),L;A(G)(L*1),L;A(G)(L*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11110(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;P	E,E;X	a1;a0:B	32(G),F
A	l0+8(FP),G
Q$8,G;A$5,(F)(G*1);A$-1,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn11103(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$73;AG	a0;B	32(E),F;B	·_consts+1064(SB),G;Q	H,G;O(F)(G*1),F;X	a1;a0:A$1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn11116(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;B	L,72a;B(G)(L*1),F;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn11225(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;D	E,G;B	72a,H;B	G,(F)(H*1);J	E,$-1;A$0,E;A$-1,F;AP	F,E
A E,r0+24(FP)
M

TEXT ·Fn11146(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$97,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37989(SB);D 16a,E;A	E,G
B	m+0(FP),L
f	32(L),G;O(G),G;J	G,$97;A$0,G;AP	E,G;K	G,G;U	a0;A$4,G;X	a1;a0:B	L,E
A	l0+8(FP),H
A$9510917,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37992(SB);D 16a,E
A	l0+8(FP),G
Q	E,G;A	G,L
B	m+0(FP),S
f	32(S),L;O(L),L;K	L,L;A$0,L;n	G,L;K	L,L;AJ	DL;O	DL,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn11182(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
D l3+28(FP),L
B	32(E),F;I	4(H),G;A(G)(F*1),G;I	8(G),H;B$0,(F)(H*1);I	24(G),H;A(H)(F*1),H;I	28(G),L;A	H,(F)(L*1);Q$20,G;A	H,(F)(G*1);P	E,E
A E,r0+32(FP)
M

TEXT ·Fn11198(SB),$72-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+1072(SB),F;A(F),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,60a;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	60a,H
A	l0+8(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13311(SB);D 24a,E
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn11469(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn38025(SB);D 16a,E;K	E,E
A	l1+12(FP),G
A$0,L;n	L,G;K	G,G;U	a1
B	m+0(FP),E
B E,(d);N ·gcasmFwdFn11422(SB)
B	m+0(FP),F
J	40(F),$0;T	a0;N Hp14(SB);X	a2;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:X	a2

TEXT ·Fn11483(SB),$0-16
C
B m+0(FP),E
B l0+8(FP),H
B	32(E),E;B	·_consts+1080(SB),F;w$0,(E)(F*1);B	·_consts+1088(SB),F;A(E)(F*1),F;Q$248,F;B	H,(E)(F*1)
M

TEXT ·Fn11513(SB),$80-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	80(E),G;A	G,68a;I-16(G),Y;Q$-4,G;f	32(E),G;A	Y,80(E);A$0,(G);P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn11512(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	68a,E;A	E,80(G)
M

TEXT ·Fn11549(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+1096(SB),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn13602(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:B	32(F),F
A	l0+8(FP),G
I	8(G),H;A$776,(F)(H*1);A	G,G;A	E,(F)(G*1)
M

TEXT ·Fn11559(SB),$88-24
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;A	80(E),S;A	S,76a;I-16(S),L;A	L,80(E);I-8(S),W;A$1,(G)(W*1);A	H,W;A(G)(W*1),H;A	L,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn13303(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	76a,E;A	E,80(G)
M

TEXT ·Fn11566(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	80(E),F;A	F,44a;I-16(F),L;A	L,80(E);I-8(F),S;A$1,(G)(S*1);A	H,S;A(G)(S*1),H;A	L,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13301(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	44a,E;A	E,80(G)
M

TEXT ·Fn11595(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11596(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0
A	l1+12(FP),F
K	F,F;U	a2;A	E,52a;A	E,H;P	S,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13360(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	52a,H;B E,(d);A H,8a;N ·gcasmFwdFn13350(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	52a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn11597(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11596(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0
A	l1+12(FP),F
K	F,F;U	a2;A	E,52a;A	E,H;P	S,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13360(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	52a,H;B E,(d);A H,8a;N ·gcasmFwdFn13350(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A	52a,E;a2:
A E,r0+24(FP)
M

TEXT ·Fn11610(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A$28088176,H
A	l0+8(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13250(SB);D 24a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	48(E),G;A(F)(G*1),E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn11693(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;l(F)(G*1),G;J	G,$516;U	a0;A$16,E;X	a1;a0:A$12,E;a1:I(E)(H*1),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn11697(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	·_consts+1104(SB),W;A(W)(G*1),W;B	·_consts+1112(SB),Y;A(Y)(G*1),Y;Q$92,Y;A(Y)(G*1),S;A	F,L;A	H,F;A	W,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn11630(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn11700(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$7,(G)(E*1);A	F,E;A$23707240,(G)(E*1)
M

TEXT ·Fn11711(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	8(H),L;B(L)(G*1),W;AO	W,W;T	a0;A	L,68a;B E,(d);A H,8a;N ·Fn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,F;B(F)(G*1),W
A	l0+8(FP),H
a0:B	·_consts+1120(SB),L;A(L)(G*1),L;B	·_consts+1128(SB),Y;A(Y)(G*1),Y;AE	W,Y;I(L)(Y*4),Y;A	Y,Y;A(Y)(G*1),Y;J	Y,$-1;U	a1;I(L)(Y*1),R;I	24(R),R;A	R,R;A(R)(G*1),R;Q	L,Y;J	H,R;U	a4;A	L,60a;B	W,72a;X	a5;a1:P	E,E;a2:K	E,E;T	a3;P	E,E
A E,r0+16(FP)
M
a3:A	E,F;A(G)(F*1),E
A E,r0+16(FP)
M
a4:A	Y,E;X	a2;a5:I	16(Y),V;B(G)(V*1),V;t	V,W;T	a6;K	R,R;U	a6;I	16(R),V;A(V)(G*1),S;I	16(H),V;A(G)(V*1),V;J	V,S;T	a6;A	Y,64a;I	20(R),G;I	20(H),F;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37983(SB);D 24a,E
B	m+0(FP),G
B	32(G),L;K	E,E;U	a8;B	G,E
A	l0+8(FP),H
B	72a,W;A	64a,Y;B	L,G;A	60a,L;a6:Q$12,Y;A(Y)(G*1),Y;J	Y,$-1;U	a7;I(Y)(L*1),R;I	24(R),R;A	R,R;A(G)(R*1),R;Q	L,Y;J	H,R;T	a5;X	a4;a7:P	E,E;X	a2;a8:B	L,G;A	64a,Y;X	a4

TEXT ·Fn11724(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+1136(SB),E;O(G)(E*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn11791(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;A	S,S;I	48(H),W;A	W,(G)(S*1);I	208(H),S;A(S)(G*1),S;A	F,F;A	S,(G)(F*1);I	204(H),F;A(F)(G*1),F;A	L,H;A	F,(G)(H*1);P	E,E
A E,r0+32(FP)
M

TEXT ·Fn11804(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B E,(d);N ·gcasmFwdFn11448(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,52a;A	E,H;A$216,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
B	m+0(FP),E
A	52a,H
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	52a,E
A E,r0+16(FP)
M

TEXT ·Fn11812(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
I	4(F),G;f	32(E),G;A(G),Y;q$8388608,Y;r$23,Y;P	R,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn11794(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn11828(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),R;A(R)(G*1),R;I	16(F),V;A(V)(G*1),Y;Q$20,H;I	20(F),W;A	R,F;A$9362338,S;A$2,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn13786(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn11843(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$80,H;r$2,F;q$1073741820,F;Q(G)(H*1),F;Q$-12,F;A	F,F;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn11859(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	16(H),L;O(G)(L*1),L;J	L,$6;U	a0;A$64,H;A$8937478,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;N Hp14(SB);X	a3;a0:I	8(H),L;A(G)(L*1),L;I	2(H),S;l(G)(S*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11865(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M
a3:X	a3

TEXT ·Fn1187(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn11225(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:K	E,E;A$0,E;A$2,F;n	F,E
A E,r0+32(FP)
M
a1:A$2,E
A E,r0+32(FP)
M

TEXT ·Fn1189(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	4(H),L;A(G)(L*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	L,44a;A$3,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11207(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),E;A	44a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn12002(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;A	H,G;A(G)(F*1),L;I-1(L),S;A	S,(F)(G*1);J	L,$1;T	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn13596(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn12034(SB),$32-8
C
B m+0(FP),E
B	32(E),G;B	·_consts+1144(SB),L;B(G)(L*1),L;AO	L,L;U	a0
B	E,m+0(FP)
B	120(E),G;B	128(E),L;B	416(G),G;B	E,H;P	F,F;B	L,E;N	G
B	m+0(FP),G
B	32(G),G;a0:f	·_consts+1152(SB),G;w$0,(G)
M

TEXT ·Fn12039(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn12027(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;T	a2;A	E,60a;B	G,E
A	l0+8(FP),H
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12037(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A	60a,E;a2:
A E,r0+24(FP)
M

TEXT ·Fn12044(SB),$48-8
C
B m+0(FP),E
B	32(E),F;B	·_consts+1160(SB),G;A(G)(F*1),G;K	G,G;U	a0
B	E,m+0(FP)
X	a2;a0:
M
a1:B	32(E),L;A	F,G;B	L,F;a2:I	8(G),L;A(L)(F*1),F;A	F,36a;A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn12055(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	80(E),F;A	F,36a;Q$-16,F;A	F,80(E);B	·_consts+1168(SB),L;I(L)(H*4),L;A	L,L;A(G)(L*1),L;A	F,S;A	L,(G)(S*1);A$8937275,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13878(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	36a,E;A	E,80(G)
M

TEXT ·Fn12073(SB),$64-16
C
B m+0(FP),E
B l0+8(FP),H
A	80(E),S;A	S,52a;Q$-16,S;A	S,G;f	32(E),G;A	S,80(E);B	H,(G);A$2,H;A$9011106,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn12075(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
A	80(E),S;A	S,52a;Q$-16,S;A	S,G;f	32(E),G;A	S,80(E);A	H,(G);A$2,H;A$9595652,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn12130(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,56a;A	F,(G)(L*1);I	12(F),L;A(L)(G*1),L;I	4(F),W;A(W)(G*1),W;I	8(F),Y;A(Y)(G*1),S;Q	L,H;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13664(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	56a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12175(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,56a;A	F,(G)(L*1);I	12(F),L;A(L)(G*1),L;I	4(F),W;A(W)(G*1),W;I	8(F),Y;A(Y)(G*1),S;Q	L,H;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13662(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	56a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12190(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,56a;A	F,(G)(L*1);I	12(F),L;A(L)(G*1),L;I	4(F),W;A(W)(G*1),W;I	8(F),Y;A(Y)(G*1),S;Q	L,H;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13667(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	56a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn1238(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,G;f	32(E),G;A(G),H;A$9139580,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a0;A$9582747,E
A E,r0+16(FP)
M
a0:A$9582854,E
A E,r0+16(FP)
M

TEXT ·Fn12439(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A(L)(G*1),L;I(H)(L*1),L;I	8(L),L;A	L,L;A(G)(L*1),L;K	L,L;T	a0
B	E,m+0(FP)
A	H,L;B	L,32a;A	F,(G)(L*1);B E,(d);A H,8a;N ·gcasmFwdFn12084(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),G;B	32a,H;A(H)(G*1),F;a0:I	28(F),E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn12571(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12572(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12574(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,G;A$8,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12572(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12602(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,Y;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12598(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12604(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),G;Q	H,G;P	S,S;A	F,L;A	H,W;A	G,H;A	S,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12598(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn1262(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	4(H),W;A$0,(G)(W*1);A	H,W;A$9844351,(G)(W*1);Q$8,H;P	F,F;A	F,S;A$1,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13253(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn12623(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,Y;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12619(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12625(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),G;Q	H,G;P	S,S;A	F,L;A	H,W;A	G,H;A	S,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12619(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12639(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12640(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12642(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,G;A$8,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12640(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12646(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,Y;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12640(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12649(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A	F,(G)(L*1);Q$12,F;A(F)(G*1),F;I(H)(F*1),F;I	8(F),F;A	F,F;A$1,(G)(F*1);A(L)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12667(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12668(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12670(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12575(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12671(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12577(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12672(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12578(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12675(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12600(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12668(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12678(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12603(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12580(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12680(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12605(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12581(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12682(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12583(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12683(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12584(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12684(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12585(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12685(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12586(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12686(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12665(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12587(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12690(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12609(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12588(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12691(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12610(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12589(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12692(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12611(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12590(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12693(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12612(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12591(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12694(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12613(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12592(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12695(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12614(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12593(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12703(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,Y;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12700(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12715(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12716(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12718(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,G;A$8,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12716(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12719(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,Y;B	Y,64a;A	F,(G)(Y*1);I	4(F),Y;A(Y)(G*1),Y;I	8(F),R;A(R)(G*1),G;Q	H,Y;A$1,S;A	F,L;A	H,W;A	Y,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn12716(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12736(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,48a;A	F,(G)(L*1);P	H,H;A$8542591,F;A	H,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	48a,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn12753(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,32a;A	F,(G)(L*1);I	4(F),L;A(L)(G*1),H;I	8(F),L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12754(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	32a,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn1294(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
B	G,32a;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;B	32a,G;a0:A$0,(F)(G*1)
M
a1:
M

TEXT ·Fn12954(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,56a;A	F,(G)(L*1);I	12(F),L;A(L)(G*1),L;I	4(F),W;A(W)(G*1),W;I	8(F),Y;A(Y)(G*1),S;Q	L,H;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn13684(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	56a,G;A(F)(G*1),E;Q$28,E
A E,r0+16(FP)
M

TEXT ·Fn12963(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;I	12(F),S;A(G)(S*1),S;I(S)(H*1),W;I(S)(H*1),H;I	8(H),H;A	H,H;A$4,(G)(H*1);A	W,H;B	L,(G)(H*1);I	28(F),E
A E,r0+16(FP)
M

TEXT ·Fn12970(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;Q$24,L;A(G)(L*1),G;K	G,G;Ak	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12967(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12966(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn12985(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(F),L;A(G)(L*1),L;I	16(F),S;I	24(H),W;O(G)(W*1),W;I(H)(L*1),H;I	8(H),H;A	H,H;I	28(F),E;J	W,$8;AN	CL;O	CL,F;P(G)(S*1),F;K$1,F;A$3,F;A$2,L;n	L,F;A	F,(G)(H*1)
A E,r0+16(FP)
M

TEXT ·Fn13047(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A(G)(L*1),L;I	28(H),S;A(G)(S*1),G;J	G,L;AS	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12481(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:I	28(F),E
A E,r0+16(FP)
M

TEXT ·Fn1306(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	G,G;X	a2;a0:B	32(E),G;A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	G,G;X	a2;a1:A	L,L;A(L)(G*1),G;a2:
B	E,m+0(FP)
K	G,G;T	a3;A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a3:A	G,H;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn1786(SB)
B	m+0(FP),G
J	40(G),$0;U	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1308(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:
B	E,m+0(FP)
K	L,L;T	a3;A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a3:Q$20,L;A(L)(G*1),G;A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn1768(SB)
B	m+0(FP),G
J	40(G),$0;U	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13134(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;Q(G)(L*1),H;A	H,H;BT(G)(H*1);I	28(F),E
A E,r0+16(FP)
M

TEXT ·Fn13138(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;Q(G)(L*1),H;A	H,H;DECQ(G)(H*1);I	28(F),E
A E,r0+16(FP)
M

TEXT ·Fn13195(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(G)(E*1),E;Q$72,E;A(E)(G*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn13198(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(G)(E*1),E;Q$72,E;A(E)(G*1),E;Q$8,F;J	E,$3;A$2,E;A$3,H;AP	H,E;A	E,(G)(F*1)
M

TEXT ·Fn1328(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:
B	E,m+0(FP)
K	L,L;U	a3;I	12(L),W;A(W)(G*1),W;K	W,W;T	a7;X	a5;a3:A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M
a5:Q$44,L;A(L)(G*1),G;a6:A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn1768(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;P	E,E
A E,r0+16(FP)
M
a7:I	4(W),Y;A(G)(Y*1),Y;J	Y,$14;U	a8;Q$24,W;A(W)(G*1),W;K	W,W;T	a7;X	a5;a8:A	W,G;X	a6

TEXT ·Fn13296(SB),$88-24
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
A	80(E),S;A	S,76a;I-16(S),G;I-8(S),L;f	32(E),L;A	G,80(E);A$1,(L);A	G,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn13297(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	76a,E;A	E,80(G)
M

TEXT ·Fn13298(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),S;A	S,60a;I-16(S),G;I-8(S),L;f	32(E),L;A	G,80(E);A$1,(L);A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13284(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn13299(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),L;A	L,60a;I-16(L),G;I-8(L),W;f	32(E),W;A	G,80(E);A$1,(W);A	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13291(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	60a,E;A	E,80(G)
M

TEXT ·Fn133(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·Fn369(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn1330(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:
B	E,m+0(FP)
K	L,L;U	a3;Q$12,L;A(L)(G*1),L;K	L,L;T	a7;X	a5;a3:A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M
a5:P	G,G;a6:A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn1768(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;P	E,E
A E,r0+16(FP)
M
a7:I	4(L),W;A(G)(W*1),W;J	W,$1;U	a8;Q$24,L;A(L)(G*1),L;K	L,L;T	a7;X	a5;a8:A	L,G;X	a6

TEXT ·Fn13349(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
K$4,H;A$9037322,E;A$8891405,F;n	F,E;K$1,H;A$9114399,F;n	F,E
A E,r0+16(FP)
M

TEXT ·Fn1335(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:K	L,L;T	a4
B	E,m+0(FP)
A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;U	a3;P	E,E
A E,r0+16(FP)
M
a3:A$-1,E
A E,r0+16(FP)
M
a4:Q$8,F;O(G)(F*1),F;I	40(L),H;J	F,$3;AJ	CL;O	CL,F;A	F,(G)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13353(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	36(H),L;A(L)(G*1),L;Q$4,L;A(L)(G*1),L;Q$28,L;A(G)(L*1),L;A(L)(G*1),L;I	20(H),W;A(W)(G*1),W;Q$4,W;A(W)(G*1),F;I	8(H),W;A(W)(G*1),S;A	L,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13352(SB)
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn1338(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$9,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1339(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$9,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1340(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$4,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1341(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$4,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1342(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$5,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1343(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$5,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13430(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;K	F,F;U	a0;I	20(F),H;O(G)(H*1),H;K	H,H;U	a1;a0:I(L)(S*1),H;A	H,H;I	20(F),L;K	F,F;A$0,E;n	L,E;A	E,(G)(H*1);P	E,E
A E,r0+32(FP)
M
a1:A$-1,E
A E,r0+32(FP)
M

TEXT ·Fn13432(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;K	F,F;U	a0;I	16(F),H;A(G)(H*1),H;K	H,H;U	a1;a0:I(S)(L*1),H;A	H,H;A	F,(G)(H*1);P	E,E
A E,r0+32(FP)
M
a1:A$-1,E
A E,r0+32(FP)
M

TEXT ·Fn13434(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	96(H),G;O(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	G,36a;Q$88,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;A	36a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn1344(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$6,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13444(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn11440(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,36a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	36a,E;I	52(E),G;w$0,(F)(G*1);I	48(E),G;A$0,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn1345(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$6,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13458(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	96(H),G;O(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	G,36a;Q$88,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:Q$48,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn1346(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$7,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13460(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),G;I-1(G),L;A	L,(F);J	G,$1;T	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn13596(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn1347(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$7,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13472(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;B	·_consts+1176(SB),R;A(R)(G*1),W;B	·_consts+1184(SB),R;A(R)(G*1),Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn13533(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn13473(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;B	·_consts+1184(SB),R;A(R)(G*1),W;B	·_consts+1176(SB),R;A(R)(G*1),Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn13533(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn1348(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	H,H;U	a0;Q$4,H;A(H)(G*1),H;K	H,H;T	a1;a0:A$10401464,H;a1:Q$10,H;O(G)(H*1),H;Q$8,F;K	H,H;A$2,H;A$3,L;n	L,H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13486(SB),$0-8
C
B m+0(FP),E
B	32(E),E;B	·_consts+1192(SB),F;A(F)(E*1),F;K	F,F;AY	a0;P	H,H;X	a1;a0:B	·_consts+1200(SB),G;B	·_consts+1208(SB),H;A(H)(E*1),H;AK	F;AD	F,H;Q(E)(G*1),H;a1:A	H,F;A(F)(E*1),F;B	·_consts+1216(SB),G;A	F,(E)(G*1);B	·_consts+1192(SB),F;AK(E)(F*1)
M

TEXT ·Fn1349(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$10,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13492(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;B	·_consts+1224(SB),H;O(H)(F*1),H;A(G)(F*1),G;Ag$2,H;Ac	a0;B	·_consts+1232(SB),H;A(F)(H*1),H;B	·_consts+1240(SB),L;A(L)(F*1),L;AE	G,L;I(H)(L*4),L;A	L,L;A(L)(F*1),L;J	L,$-1;T	a4;P	G,G;X	a3;a0:B	·_consts+1248(SB),H;A(F)(H*1),H;t	H,G;AR	a1;B	·_consts+1232(SB),H;y$4,G;Q(F)(H*1),G;I	8(G),H;O(H)(F*1),H;K	H,H;T	a3;a1:P	E,E;a2:A	E,G;A(G)(F*1),G;Q$44,G;A(G)(F*1),H;I-1(H),L;A	L,(F)(G*1);J	H,$1;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a3:A	G,E;X	a2;a4:I(L)(H*1),S;I	16(S),S;A	S,S;B(F)(S*1),S;I(L)(H*1),W;t	S,G;T	a5;I(L)(H*1),S;I	24(S),S;A	S,S;A(F)(S*1),S;K	S,S;U	a6;a5:I(L)(H*1),L;I	12(L),L;A	L,L;A(L)(F*1),L;J	L,$-1;T	a4;P	G,G;X	a3;a6:A	W,E;X	a2

TEXT ·Fn13496(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	12(H),L;q$1073741823,(G)(L*1);I	8(H),L;A(G)(L*1),F;A$28089768,H;B E,(d);A H,8a;B F,16a;N ·gcasmFwdFn13312(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn13509(SB),$56-8
C
B m+0(FP),E
c	AL,(E);A$28089512,H;A$8,F;A$9882,S;P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13253(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;f	·_consts+1256(SB),E;B$0,(E)
M

TEXT ·Fn1351(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1725(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,44a;B	F,E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;Q$8,G;w	AL,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13513(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(G)(F*1),G;B	·_consts+1264(SB),H;O(H)(F*1),H;D	G,L;Ag$2,H;Ac	a0;B	·_consts+1272(SB),H;A(F)(H*1),H;B	·_consts+1280(SB),S;A(S)(F*1),S;AE	G,S;I(H)(S*4),G;A	G,G;A(G)(F*1),G;J	G,$-1;T	a5;P	G,G;X	a4;a0:B	·_consts+1288(SB),H;A(F)(H*1),H;t	H,L;AR	a1;B	·_consts+1272(SB),H;y$4,G;Q(F)(H*1),G;I	8(G),H;O(H)(F*1),H;K	H,H;T	a4;a1:P	E,E;a2:K	E,E;T	a3;P	E,E
A E,r0+16(FP)
M
a3:A	E,G;A(G)(F*1),G;Q$8,G;A(G)(F*1),E
A E,r0+16(FP)
M
a4:A	G,E;X	a2;a5:I(G)(H*1),S;I	16(S),S;A	S,S;B(F)(S*1),S;I(G)(H*1),W;t	S,L;T	a6;I(G)(H*1),S;I	24(S),S;A	S,S;A(F)(S*1),S;K	S,S;U	a7;a6:I(G)(H*1),G;I	12(G),G;A	G,G;A(G)(F*1),G;J	G,$-1;T	a5;P	G,G;X	a4;a7:A	W,E;X	a2

TEXT ·Fn13515(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	20(H),G;w	SIB,(E)(G*1);I	16(H),G;A	S,(E)(G*1);I	12(H),G;A	F,(E)(G*1);I	8(H),F;A$0,(E)(F*1);A	H,F;B$0,(E)(F*1)
M

TEXT ·Fn13521(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,L;f	32(E),L;A(L),L;K	L,L;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
X	a2;a0:
M
a1:
A	l1+12(FP),F
a2:B	64(E),S;D	F,W;t	S,W;AR	a5;B	56(E),S;AC$4,W;B(S)(W*1),Y;B	8(S)(W*1),G;B	Ty4(SB),H;t	Y,H;T	a4;A	L,28a;B(G),F;I	8(L),H;N	F
B	m+0(FP),E
J	40(E),$0;T	a3;B	32(E),L;A	28a,S;A	S,S;A(L)(S*1),L;K	L,L;T	a1;X	a0;a3:
M
a4:B	Y,E;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn13525(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	24(H),L;A	H,H;A(G)(H*1),H;I	8(H),S;K	F,F;n	F,L;A	L,F;A	H,(G)(F*1);K	H,H;A$0,E;n	S,E
A E,r0+16(FP)
M

TEXT ·Fn13526(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(F)(G*1),G;Q$24,H;A	H,H;A	G,(F)(H*1);I	8(G),F;K	G,G;A$0,E;n	F,E
A E,r0+16(FP)
M

TEXT ·Fn13537(SB),$48-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);K	W,W;U	a0;P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn11413(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;X	a3;a0:B E,(d);N ·gcasmFwdFn11434(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:B	32(F),F;a3:
A	l3+20(FP),G
A	G,G;A$0,(F)(G*1)
A	l2+16(FP),G
A	G,G;A	E,(F)(G*1);P	E,E
A E,r0+32(FP)
M

TEXT ·Fn13553(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(G)(F*1),G;I	19(G),L;O(F)(L*1),L;Ag$6,L;AS	a0;Q$24,G;A(G)(F*1),F;y$4,F;I(F)(H*1),F;I	44(F),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn13573(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$28090144;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	32(E),E;B	·_consts+1296(SB),F;A$0,(E)(F*1);B	·_consts+1304(SB),F;A$0,(E)(F*1)
M

TEXT ·Fn13583(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),L;A	L,60a;I-16(L),G;A	G,80(E);Q$-4,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13582(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
M

TEXT ·Fn13589(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(G)(F*1),G;Q$4,G;A(F)(G*1),E;I	4(E),G;O(F)(G*1),G;Ag$6,G;Ac	a0;A	E,G;z(F)(G*1);a0:
A E,r0+16(FP)
M

TEXT ·Fn13614(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	80(E),F;A	F,36a;I-16(F),G;I-4(F),L;f	32(E),L;A	G,80(E);A	H,(L);Q$-4,F;A$28094448,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13516(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	36a,E;A	E,80(G)
M

TEXT ·Fn13615(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;B	·_consts+1312(SB),S;A(S)(L*1),S;K	S,S;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
X	a2;a0:
M
a1:
A	l0+8(FP),H
a2:I	8(S),W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a5;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a4;A	S,28a;B(G),F;N	F
B	m+0(FP),E
J	40(E),$0;T	a3;B	32(E),L;A	28a,S;A	S,S;A(S)(L*1),S;K	S,S;T	a1;X	a0;a3:
M
a4:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn13625(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	96(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
I	88(H),L;A$0,(G)(L*1);A	36a,L;A$0,(G)(L*1)
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13626(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn13638(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;O(G)(L*1),L;J	L,$4;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13639(SB);B 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
B E,r0+16(FP)
M
a0:
B E,r0+16(FP)
M
a1:A	F,F;w$0,(G)(F*1);A	H,F;B(G)(F*1),E
B E,r0+16(FP)
M

TEXT ·Fn13684(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13685(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;D	E,H;B	H,(F)(G*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn13706(SB),$48-8
C
B m+0(FP),E
P	H,H;A$9370347,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn14212(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;T	a1;B	G,E;P	H,H;A$9324597,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn14212(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn13740(SB),$0-8
C
B m+0(FP),E
B	32(E),E;B	·_consts+1320(SB),F;w$0,(E)(F*1);B	·_consts+1328(SB),F;B$0,(E)(F*1);B	·_consts+1336(SB),F;B$0,(E)(F*1)
M

TEXT ·Fn13741(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;K	G,G;U	a1;I	16(H),L;O(F)(L*1),F;J	F,$1;U	a0
B	E,m+0(FP)
A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a1
M
a0:A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M
a1:
M

TEXT ·Fn13754(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),E;K	E,E;AY	a0;P	E,E
A E,r0+16(FP)
M
a0:I	12(H),G;A	H,H;A(H)(F*1),H;AK	E;AD	H,E;Q(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn13757(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;A	36a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn13765(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),F;f	·_consts+1344(SB),F;J(F),H;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn37923(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn13768(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	30(H),G;f	32(E),G;O(G),G;J	G,$1;T	a0
A	H,l0+8(FP)
A	H,F;A$9938,S;A$28088620,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13517(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),E
A	l0+8(FP),F
Q$20,F;B$0,(E)(F*1)
M
a0:B E,(d);A H,8a;N ·gcasmFwdFn13770(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn13772(SB),$16-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(F)(G*1),G;I	20(H),L;J	G,$8;Ac	a0
A	H,l0+8(FP)
A$5381,E;X	ac;a0:A$5381,E;a1:I-1(G),S;J	S,$2;AY	a2;J	G,$1;U	a9;J	G,$2;U	a8;J	G,$3;U	a7;X	aa;a2:J	S,$4;AY	a3;J	G,$4;U	a6;J	G,$5;U	a5;X	aa;a3:J	G,$6;U	a4;J	G,$7;T	aa;A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a4:A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a5:A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a6:A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a7:A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a8:A	L,G;f	F,G;AB(G),G;B	E,S;AC$2,E;AF(S)(E*8),S;z	L;AF(S)(G*1),E;a9:A	L,G;f	F,G;AB(G),G;B	E,L;AC$2,E;AF(L)(E*8),L;AF(L)(G*1),E;aa:BTSQ$63,E;I	8(H),G;B	E,(F)(G*1)
B E,r0+16(FP)
M
ab:B	H,E
A	l0+8(FP),H
ac:B	E,0a;I	7(L),S;A	S,S;f	F,S;AB(S),S;I	6(L),W;A	W,W;f	F,W;AB(W),W;I	5(L),Y;A	Y,Y;f	F,Y;AB(Y),Y;I	4(L),R;A	R,R;f	F,R;AB(R),R;I	3(L),V;A	V,V;f	F,V;AB(V),V;I	2(L),Z;A	Z,Z;f	F,Z;AB(Z),Z;I	1(L),g;A	g,g;f	F,g;AB(g),g;A	L,k;f	F,k;AB(k),k;AC$2,E;B	0a,H;AF(H)(E*8),H;f	k,H;B	H,k;AC$2,H;AF(k)(H*8),H;f	g,H;B	H,g;AC$2,H;AF(g)(H*8),H;f	Z,H;B	H,Z;AC$2,H;AF(Z)(H*8),H;f	V,H;B	H,V;AC$2,H;AF(V)(H*8),H;f	R,H;B	H,R;AC$2,H;AF(R)(H*8),H;f	Y,H;B	H,Y;AC$2,H;AF(Y)(H*8),H;f	W,H;B	H,W;AC$2,H;AF(W)(H*8),H;f	S,H;Q$8,L;Q$-8,G;J	G,$7;AG	ab;B	H,E
A	l0+8(FP),H
X	a1

TEXT ·Fn13778(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),H;I	4(H),G;O(F)(G*1),F;Ag$7,F;Ac	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn13783(SB),$0-8
C
B m+0(FP),E
B	32(E),E;B	·_consts+1352(SB),F;A$3901,(E)(F*1);B	·_consts+1360(SB),F;A$3900,(E)(F*1);B	·_consts+1368(SB),F;A$3901,(E)(F*1)
M

TEXT ·Fn138(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-20(H),G;A	G,G;A(F)(G*1),G;J	G,$2;T	a0
A	H,l0+8(FP)
I-8(H),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn13810(SB),$40-8
C
B m+0(FP),E
B	32(E),F;f	·_consts+1376(SB),F;A(F),H;K	H,H;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;f	·_consts+1376(SB),E;B$0,(E);a0:
M
a1:
M

TEXT ·Fn13815(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$213;AR	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(E),F;B	·_consts+1384(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn13837(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,G;f	32(E),G;A(G),G;K	G,G;U	a0
A	H,l0+8(FP)
A	G,H;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13817(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn13845(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	48(H),G;A(G)(F*1),G;B	·_consts+1392(SB),L;Q$80,H;A(H)(F*1),H;I-36(G),S;I(H)(H*2),H;y$2,H;Q(F)(L*1),H;Q$4,H;A	H,H;I-48(G),L;A(L)(F*1),L;A(S)(F*1),S;A(F)(H*1),H;Ag$2,L;AS	a1;J	H,S;AS	a0;I-40(G),W;A	H,Y;y$4,Y;Q(F)(W*1),Y;I	8(Y),W;X	aa;a0:P	E,E;X	a3;a1:J	H,S;AS	a2;I-40(G),W;A	H,Y;y$5,Y;Q(F)(W*1),Y;I	8(Y),W;X	a5;a2:P	E,E;a3:
A E,r0+16(FP)
M
a4:Q$32,W;a5:A	W,Y;O(Y)(F*1),Y;K	Y,Y;T	a6;z	H;J	S,H;T	a4;P	E,E;X	a3;a6:J	H,S;Ac	a7;P	E,E;X	a3;a7:Q$-40,G;A(F)(G*1),F;Ag$2,L;AS	a8;y$4,H;I(H)(F*1),E;X	a3;a8:y$5,H;I(H)(F*1),E;X	a3;a9:Q$16,W;aa:A	W,Y;O(Y)(F*1),Y;K	Y,Y;T	a6;z	H;J	S,H;T	a9;P	E,E;X	a3

TEXT ·Fn13847(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	48(H),F;A(F)(E*1),F;B	·_consts+1392(SB),G;Q$80,H;A(H)(E*1),H;I(H)(H*2),H;y$2,H;Q(E)(G*1),H;I	4(H),G;I-36(F),H;A	G,G;I-48(F),L;A(L)(E*1),L;A(H)(E*1),H;A(E)(G*1),S;Ag$2,L;AS	a0;J	S,H;AS	a1;I-40(F),W;A	S,Y;y$4,Y;Q(E)(W*1),Y;I	8(Y),W;X	ae;a0:J	S,H;AS	a1;I-40(F),W;A	S,Y;y$5,Y;Q(E)(W*1),Y;I	8(Y),W;X	a3;a1:
M
a2:Q$32,W;a3:A	W,Y;O(Y)(E*1),Y;K	Y,Y;T	a4;z	S;J	H,S;T	a2;X	a1;a4:J	S,H;AS	a1;I-1(H),W;Ag$2,L;AS	a5;J	S,W;U	a6;A	S,L;y$4,S;Q$-40,F;Q(E)(F*1),S;I	24(S),F;z	L;X	ab;a5:J	S,W;U	a6;Q$-40,F;A	S,L;y$5,S;Q(E)(F*1),S;I	40(S),F;z	L;X	a8;a6:A	H,(E)(G*1);X	a1;a7:Q$32,F;a8:A	F,S;O(S)(E*1),S;K	S,S;T	a9;z	L;J	H,L;T	a7;X	a6;a9:A	L,H;X	a6;aa:Q$16,F;ab:A	F,S;O(S)(E*1),S;K	S,S;T	ac;z	L;J	H,L;T	aa;X	a6;ac:A	L,H;X	a6;ad:Q$16,W;ae:A	W,Y;O(Y)(E*1),Y;K	Y,Y;T	a4;z	S;J	H,S;T	ad;X	a1

TEXT ·Fn13848(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	48(H),F;A(F)(E*1),F;B	·_consts+1392(SB),G;Q$80,H;A(H)(E*1),H;I(H)(H*2),H;y$2,H;Q(E)(G*1),H;I-36(F),G;I-48(F),L;O(L)(E*1),L;Q$4,H;A(G)(E*1),G;Ag$2,L;AS	a1;K	G,G;U	a0;Q$-40,F;A(E)(F*1),F;Q$8,F;P	L,L;X	a9;a0:A	H,F;A$0,(E)(F*1);X	a3;a1:K	G,G;U	a2;Q$-40,F;A(E)(F*1),F;Q$8,F;P	L,L;X	a5;a2:A	H,F;A$0,(E)(F*1);a3:
M
a4:Q$32,F;a5:A	F,S;O(S)(E*1),S;K	S,S;T	a6;z	L;J	G,L;T	a4;X	a7;a6:A	H,F;A	L,(E)(F*1);X	a3;a7:A	G,L;X	a6;a8:Q$16,F;a9:A	F,S;O(S)(E*1),S;K	S,S;T	a6;z	L;J	G,L;T	a8;X	a7

TEXT ·Fn13859(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+1400(SB),L;w$0,(G)(L*1);B	·_consts+1408(SB),L;A(G)(L*1),L;K	L,L;T	a0
B	E,m+0(FP)
B	·_consts+1416(SB),L;A(G)(L*1),G;A	H,F;P	S,S;A	G,H;B E,(d);A H,8a;A F,12a;B S,16a;N ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn13863(SB),$32-20
C
B m+0(FP),E
B l0+8(FP),H
D l1+16(FP),F
B	32(E),L;f	·_consts+1424(SB),L;A(L),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a2;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty5(SB),L;t	W,L;T	a1
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0
M
a0:
M
a1:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn13864(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;f	·_consts+1432(SB),L;A(L),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty6(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a1;P	E,E
A E,r0+16(FP)
M
a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn13887(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;K	F,F;U	a0;Q$20,F;X	a3;a0:A$30719,E;a1:B	·_consts+1440(SB),F;A	E,(G)(F*1);P	E,E
A E,r0+32(FP)
M
a2:A	H,F;a3:I	1(F),H;A	F,L;f	G,L;AB(L),L;O	SIB,S;J	S,$32;T	a4;A	H,F;X	a3;a4:I-14(L),W;J	W,$-6;AG	a2;J	S,$43;T	a5;A$1,E;X	a6;a5:J	S,$45;T	a7;P	E,E;a6:A	H,S;f	G,S;AB(S),L;X	a8;a7:A$1,E;A	F,H;a8:I-48(L),F;J	F,$9;AG	a9;z	H;P	L,L;X	ac;a9:P	F,F;aa:A	F,H;Aq	F;K	E,E;n	F,H;A	H,E;X	a1;ab:z	H;ac:Q	L,L;I(L)(L*4),L;j	F,L;A	H,F;f	G,F;AB(F),F;Q$-48,F;J	F,$10;Ac	ab;A	L,F;X	aa

TEXT ·Fn13908(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+1448(SB),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn37926(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;J	E,$-1;T	a1;B	32(F),G;f	·_consts+832(SB),G;J(G),$8;U	a1;B	F,E;B E,(d);N ·Fn10920(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn13933(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;f	·_consts+1456(SB),G;Ad$0,(G);A	H,S;A$23776080,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13406(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn13950(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$5;AG	a0;B	32(E),F;B	·_consts+1464(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8984268,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn13955(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$10;U	a0;J	H,$15;T	a1;a0:B	32(E),E;f	·_consts+1472(SB),E;A$1,(E);a1:
M

TEXT ·Fn13957(SB),$32-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+1480(SB),G;O(G)(F*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn13954(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+8(FP)
M
a0:
A E,r0+8(FP)
M
a1:B	·_consts+1488(SB),G;O(G)(F*1),E
A E,r0+8(FP)
M

TEXT ·Fn13969(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),F;f	32(E),F;J(F),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B E,(d);N ·Fn13957(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:K	E,E;U	a3;B	32(F),E;f	·_consts+1472(SB),E;A$1,(E);a3:
M

TEXT ·Fn13974(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;A	G,32a;Q$8,G;A	G,36a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
J	40(E),$0;U	a0
M
a0:B	32(E),F;A	36a,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	32a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn13976(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;f	·_consts+1496(SB),F;O(F),F;Ag$0,F;AS	a1
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);N ·gcasmFwdFn11074(SB);D 8a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13963(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;T	a1;B	G,E;B E,(d);N ·Fn10920(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn13998(SB),$24-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+1504(SB),G;A(F)(G*1),G;K	G,G;Ak	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	120(E),F;B	128(E),G;B	688(F),F;B	E,H;B	G,E;N	F
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),H
A	E,G;a0:f	·_consts+1504(SB),F;q$511,H;A	H,(F);A	G,E
A E,r0+16(FP)
M

TEXT ·Fn14003(SB),$40-12
C
B m+0(FP),E
B	120(E),G;B	128(E),W;B	376(G),G;B	E,H;A$2,F;P	S,S;A	S,L;B	W,E;N	G;K	E,E;Au	a0
A E,r0+8(FP)
M
a0:
B	m+0(FP),F
B	32(F),F;f	·_consts+832(SB),F;Aq	E;A	E,(F);A$-1,E
A E,r0+8(FP)
M

TEXT ·Fn14004(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn14085(SB);D 8a,E
A	l0+8(FP),F
J	E,F;U	a0
B	m+0(FP),F
B	32(F),F;f	·_consts+832(SB),F;A$63,(F);A$-1,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn14005(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn14086(SB);D 8a,E
A	l0+8(FP),F
J	E,F;U	a0
B	m+0(FP),F
B	32(F),F;f	·_consts+832(SB),F;A$63,(F);A$-1,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn14006(SB),$40-12
C
B m+0(FP),E
B	120(E),G;B	128(E),W;B	376(G),G;B	E,H;A$5,F;P	S,S;A	S,L;B	W,E;N	G;K	E,E;Au	a0
A E,r0+8(FP)
M
a0:
B	m+0(FP),F
B	32(F),F;f	·_consts+832(SB),F;Aq	E;A	E,(F);A$-1,E
A E,r0+8(FP)
M

TEXT ·Fn14052(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:
B	m+0(FP),E
B	32(E),G;A	F,H;B	G,F;a2:A	H,G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);A	36a,F;K	F,F;T	a1;X	a0

TEXT ·Fn14055(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:
B	m+0(FP),E
B	32(E),G;A	F,H;B	G,F;a2:A	H,32a;I	28(H),G;A(F)(G*1),G;A	G,36a;I	24(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	32a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);A	36a,F;K	F,F;T	a1;X	a0

TEXT ·Fn14057(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$-10;Ac	a0;B	32(E),F;B	·_consts+1512(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8646096,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14059(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-1(H),F;J	F,$3;AG	a0;B	32(E),F;B	·_consts+1512(SB),G;I(G)(H*4),G;I-4(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8646096,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14116(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),E;A	E,F;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	F,E
A E,r0+16(FP)
M

TEXT ·Fn14128(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14127(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;f	·_consts+832(SB),F;A(F),F;K	E,E;A$0,E;n	F,E
A E,r0+24(FP)
M

TEXT ·Fn14131(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;f	·_consts+1520(SB),G;A$9796,(G);B	120(E),G;B	128(E),W;B	88(G),G;A	H,S;j	F,S;A$10089,F;A	H,L;B	E,H;B	W,E;N	G;z	E
A E,r0+16(FP)
M

TEXT ·Fn14139(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I-12(H),G;A	G,G;f	32(E),G;A(G),G;B	120(E),Y;B	128(E),R;B	456(Y),Y;I(F)(H*1),L;A	F,V;B	E,H;A	G,F;A	S,W;B	R,E;B	V,S;N	Y;K	E,E;U	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn14140(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I-12(H),G;A	G,G;f	32(E),G;A(G),G;B	120(E),Y;B	128(E),R;B	464(Y),Y;I(F)(H*1),L;A	F,V;B	E,H;A	G,F;A	S,W;B	R,E;B	V,S;N	Y;K	E,E;U	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn14145(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	120(E),G;B	128(E),L;B	240(G),G;A	F,S;A	H,F;B	E,H;B	L,E;N	G;K	E,E;Au	a0
A E,r0+16(FP)
M
a0:
B	m+0(FP),F
B	32(F),F;f	·_consts+832(SB),F;Aq	E;A	E,(F);A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn14147(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
J	S,$1;A$1,G;BF	G,S;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn38025(SB);D 16a,E;K	E,E;T	a1
B	m+0(FP),E
A$9722665,H;B E,(d);A H,8a;N ·Fn14149(SB)
B	m+0(FP),F
J	40(F),$0;T	a0;N Hp14(SB);X	a2;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:X	a2

TEXT ·Fn14148(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$1;A$1,F;BF	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;T	a1
B	m+0(FP),E
A$9722699,H;B E,(d);A H,8a;N ·Fn14149(SB)
B	m+0(FP),F
J	40(F),$0;T	a0;N Hp14(SB);X	a2;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:X	a2

TEXT ·Fn14149(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;f	·_consts+1528(SB),G;A(G),F;A	F,44a;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37943(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0;A	44a,H;B E,(d);A H,8a;N ·gcasmFwdFn37926(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn14160(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A$8,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31610(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a2;J	E,$-2;T	a0;B	G,E;A$9722699,H;B E,(d);A H,8a;N ·Fn14149(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;N Hp14(SB);X	a4;a0:B	G,E;B E,(d);N ·gcasmFwdFn14151(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;N Hp14(SB);X	a3;a1:
M
a2:
M
a3:X	a3;a4:X	a4

TEXT ·Fn14164(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;J	G,$1;U	a3;A	H,G;A(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:Q$12,H;A(H)(F*1),H;I(H)(G*4),H;I-4(H),H;A	H,H;A(H)(F*1),F;AA$28,G,G;K	F,F;U	a1;A	F,F;AF(F)(F*1),F;AF	1(F),F;BSRQ	F,F;f$-32,F;BE	F;j	F,G;I	4(G),F;X	a2;a1:I-28(G),F;a2:J	F,$65;BH	CL;O	CL,F;X	a4;a3:P	F,F;a4:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14166(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:I	8(H),G;A(G)(F*1),F;J	F,$1;A$1,E;A$-1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn1427(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;U	a0;B	32(E),G;f	·_consts+136(SB),G;A(G),G;A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;B S,16a;N ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn420(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn14283(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),H;A	H,44a;A	F,L;A(L)(G*1),F;A	F,40a;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn14222(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	G,E;A	44a,H;A	40a,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14362(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I-8(H),L;A	L,L;A(G)(L*1),L;J	L,F;U	a0;B	·_consts+832(SB),F;A$28,(G)(F*1);A$-1,E
A E,r0+16(FP)
M
a0:Q$-24,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14363(SB),$8-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	F,F;U	a0;K	S,S;T	a1;a0:N Hp14(SB);X	a2;a1:B	32(E),E;I	4(H),G;A	F,(E)(G*1);A	H,F;A	S,(E)(F*1)
M
a2:X	a2

TEXT ·Fn14364(SB),$8-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;K	L,L;U	a0;K	F,F;T	a1;a0:N Hp14(SB);X	a2;a1:A	H,H;A(G)(H*1),G;J	G,F;A$0,E;AP	L,E
A E,r0+16(FP)
M
a2:X	a2

TEXT ·Fn14365(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),L;I	8(H),S;I	8(H),W;A	W,W;J	F,$1;A$1,Y;BF	Y,F;A	F,(G)(L*1);A	H,(G)(S*1);A$0,44(E);B	W,48(E);A$1,40(E)
M

TEXT ·Fn14377(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	52(H),W;A	W,68a;A(W)(G*1),L;A	F,H;A$1,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn37944(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F
A	l3+20(FP),L
A	L,L;A	E,(F)(L*1);A	68a,L;A(L)(F*1),H;I	68(H),L;A(F)(L*1),L;K	L,L;Ak	a0;A	H,G;A(G)(F*1),F;X	a1;a0:A	H,64a;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn37920(SB);D 16a,E;A	64a,H;A	H,F
B	m+0(FP),G
f	32(G),F;A(F),F;K	E,E;U	a1;A	F,60a;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn37921(SB);A	60a,F;a1:r$5,F;q$1,F;P$1,F;O	CL,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn14433(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	12(H),F;B$0,(E)(F*1);I	4(H),F;B$0,(E)(F*1);A	H,F;A$27832196,(E)(F*1)
M

TEXT ·Fn14438(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;O(F)(G*1),F;K	F,F;T	a1;P	F,F;X	a2;a1:z	H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;I	1(E),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14449(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	S,L;A	F,S;A$2047,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn37964(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
Q$2047,F;A	F,F;w$0,(E)(F*1)
M

TEXT ·Fn14460(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A(G)(F*1),G;K	G,G;U	a0;P	F,F;X	a3;a0:A	H,G;A(G)(F*1),H;I	68(H),G;A(G)(F*1),G;K	G,G;Ak	a1;A	H,G;A(F)(G*1),F;X	a2;a1:
B	E,m+0(FP)
A	H,44a;B E,(d);A H,8a;N ·gcasmFwdFn37920(SB);D 16a,E;A	44a,H;A	H,F
B	m+0(FP),G
f	32(G),F;A(F),F;K	E,E;U	a2;A	F,40a;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn37921(SB);A	40a,F;a2:r$4,F;q$1,F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14580(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	44(H),G;A(F)(G*1),F;J	F,$5;T	a0;A$1,E
A E,r0+16(FP)
M
a0:J	F,$7;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14581(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),G;Q$28,H;A(H)(G*1),H;K	H,H;T	a1;P	F,F;X	a2;a1:Q$16,H;A(H)(G*1),G;K	F,G;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14582(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	28(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$16,G;A(G)(F*1),F;r$4,F;q$1,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14583(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	28(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$16,G;A(G)(F*1),F;q$1,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14607(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	80(E),G;A	G,68a;I-16(G),Y;Q$-4,G;f	32(E),G;A	Y,80(E);A	W,(G);B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn14608(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	68a,E;A	E,80(G)
M

TEXT ·Fn14611(SB),$80-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	80(E),W;A	W,68a;Q$-16,W;A	W,G;f	32(E),G;A	W,80(E);A	S,(G);A	F,S;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·Fn14607(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	68a,E;A	E,80(G)
M

TEXT ·Fn14615(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),W;A	W,68a;Q$-16,W;A	W,G;f	32(E),G;A	W,80(E);A	S,(G);A	F,S;A$599,L;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·Fn14607(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	68a,E;A	E,80(G)
M

TEXT ·Fn14624(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	·_consts+1536(SB),G;Q	H,G;f	32(E),G;AE$-2147483648,(G);A	S,F;A	L,S;A	W,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn14780(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn14627(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a1
B	E,m+0(FP)
B	32(E),G;I	20(F),L;A(G)(L*1),S;I	1644(H),F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14628(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14632(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I	1644(H),G;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14628(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;I	8(E),G;A(F)(G*1),F;J	F,$10177;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14634(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I	1644(H),G;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14628(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;I	8(E),G;A(F)(G*1),F;J	F,$10178;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn14645(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;U	a0;B	32(E),G;I	24(S),L;A(G)(L*1),G;K	G,G;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14633(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn14653(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	·_consts+1544(SB),G;Q	H,G;f	32(E),G;J(G),$0;A$24026472,L;A$24026496,G;n	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn14654(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn14670(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;U	a0;B	32(E),G;I	24(S),W;A(G)(W*1),G;K	G,G;T	a1;a0:
B	E,m+0(FP)
A$598,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·Fn14611(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
M
a2:
M

TEXT ·Fn14706(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;r$3,F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14707(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;r$4,F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14708(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14709(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I-9(H),G;D	G,F;A$8388619,E;r	F,E;J	G,$24;Aa	DL;O	DL,G;q	G,E;J	H,$13;AJ	DL;O	DL,G;AE	G,E
A E,r0+16(FP)
M

TEXT ·Fn14712(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;r$6,F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn14713(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;I	32(H),G;K$64,F;AP	H,G;A	G,H;a0:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn14714(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+1552(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;I-32(H),G;K$32,F;AP	H,G;A	G,H;a0:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn14753(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	H,H;U	a1
B	E,m+0(FP)
J	F,$13;A$14,G;AP	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14597(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn14770(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(G)(F*1),L;I	1(L),S;A	S,(F)(G*1);I	4(H),G;A(G)(F*1),G;Q	L,G;A	G,G;O(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn14937(SB),$16-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(G)(L*1),L;J	L,$1;T	a1;Q$12,H;A(G)(H*1),G;K	G,G;T	a0
A	F,l1+12(FP)
A	G,4a;N Hp141(SB);A	4a,E;K	E,E
A	l1+12(FP),F
A	E,G;a0:U	a3;A	F,E;A	G,F;P	G,G;DIVL	F;X	a2;a1:P	E,E;a2:
A E,r0+16(FP)
M
a3:N	Tdiv(SB);AI	E,E

TEXT ·Fn15020(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-3(H),F;J	F,$-9;AS	a0;A$9,F;X	a1;a0:I-2(H),F;Aq	F;a1:B	32(E),G;B	·_consts+1560(SB),H;I(H)(F*4),F;A	F,F;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn15039(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),L;I-16(L),W;A	W,80(E);Q$-4,L;A	F,(G)(L*1);B	·_consts+1528(SB),L;A(G)(L*1),G;A	F,S;A	H,F;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn38011(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn15077(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	20(H),G;O(F)(G*1),G;K$3,G;U	a1;P	F,F;X	a2;a1:A	H,G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15078(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	G,G;X	a2;a0:B	32(E),F;I	20(H),G;O(F)(G*1),G;K$3,G;U	a1;P	G,G;X	a2;a1:A	H,G;A(F)(G*1),G;Q$8,H;Q(F)(H*1),G;a2:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn15080(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	20(H),G;O(F)(G*1),G;K$3,G;U	a1;P	F,F;X	a2;a1:I	8(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15081(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	G,G;X	a2;a0:B	32(E),F;I	20(H),G;O(F)(G*1),G;K$3,G;U	a1;P	G,G;X	a2;a1:I	12(H),G;A(F)(G*1),G;Q$8,H;j(F)(H*1),G;a2:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn15082(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,F;X	a2;a0:B	32(E),F;I	20(H),G;O(F)(G*1),G;K$3,G;U	a1;A$-1,F;X	a2;a1:I	8(H),G;A(F)(G*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15101(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	F,H;A	F,G;y$5,F;Q	H,F;r$26,G;q$31,G;I(G)(F*1),E;AE$-2147483648,E
A E,r0+16(FP)
M

TEXT ·Fn15102(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	S,L;A$1,W;A	F,S;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15103(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;I	4(E),G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn15104(SB),$80-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);A	F,H;P	F,F;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15103(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),F;K	E,E;T	a0
A	l0+8(FP),E
A	E,E;B$0,(F)(E*1)
M
a0:A	E,E;B(F)(E*1),E
A	l0+8(FP),G
A	G,G;B	E,(F)(G*1)
M
a1:
M

TEXT ·Fn15105(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	S,L;P	W,W;A	F,S;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15103(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;I	4(E),G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn15106(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A$-1,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15103(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;I	4(E),G;A(F)(G*1),E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn15144(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+1568(SB),F;A$0,(E)(F*1);B	·_consts+1576(SB),F;K	H,H;A$10313,G;n	H,G;A	G,(E)(F*1)
M

TEXT ·Fn15153(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),W;Q$-4,G;f	32(E),G;A	W,80(E);A	S,(G);A	S,L;A	F,S;A$8852330,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15157(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn15154(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),W;Q$-4,G;f	32(E),G;A	W,80(E);A	S,(G);A	S,L;A	F,S;A$8644516,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15157(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn15155(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),W;Q$-4,G;f	32(E),G;A	W,80(E);A	S,(G);A	S,L;A	F,S;A$8852560,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15157(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn15156(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),W;Q$-4,G;f	32(E),G;A	W,80(E);A	S,(G);A	S,L;A	F,S;A$8649546,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15157(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn15164(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn15163(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;B	32(F),F;I	12(E),G
A	l1+12(FP),H
A	H,(F)(G*1);K	H,H;U	a0;A	H,G;z(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn15172(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
P	L,L;A	S,W;A	L,Y;A	L,R;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn15168(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:J	E,$1;A$0,F;n	E,F;K	E,E;A$-1,E;n	F,E
A E,r0+24(FP)
M

TEXT ·Fn15173(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	L,W;P	Y,Y;A	Y,R;A	Y,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn15168(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:J	E,$1;A$0,F;n	E,F;K	E,E;A$-1,E;n	F,E
A E,r0+24(FP)
M

TEXT ·Fn15174(SB),$96-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
P	Y,Y;A	Y,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn15168(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:J	E,$1;A$0,F;n	E,F;K	E,E;A$-1,E;n	F,E
A E,r0+32(FP)
M

TEXT ·Fn15175(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	S,W;A	L,Y;A$1,R;P	S,S;A	S,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn15168(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:J	E,$1;A$0,F;n	E,F;A	F,E
A E,r0+24(FP)
M

TEXT ·Fn15176(SB),$96-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	W,Y;A$1,R;A	L,W;P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn15168(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:J	E,$1;A$0,F;n	E,F;A	F,E
A E,r0+32(FP)
M

TEXT ·Fn15277(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a4;B	32(E),F;I	396(H),G;A(F)(G*1),G;Q$388,H;A(F)(H*1),F;J	G,$3;U	a0;P	F,F;X	a3;a0:I-1(F),G;J	G,$2;AS	a1;A$1,F;X	a3;a1:I-115(F),G;J	G,$2;AS	a2;A$1,F;X	a3;a2:Q$-1500,F;J	F,$100;Aa	CL;O	CL,F;a3:A	F,E
A E,r0+16(FP)
M
a4:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn15293(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	H,H;T	a0;P	E,E;X	a2;a0:K	F,F;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
P	S,S;A$1,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15294(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a2;P	E,E;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn15309(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+1584(SB),F;A(F),E;A	H,(F)
A E,r0+16(FP)
M

TEXT ·Fn15310(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+1592(SB),F;A(F),E;A	H,(F)
A E,r0+16(FP)
M

TEXT ·Fn15312(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	36(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$4,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15313(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	36(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$28,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15314(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	36(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$32,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15315(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	8(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$40,G;A(F)(G*1),F;J	F,$1;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15316(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	8(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$44,G;A(F)(G*1),F;K	F,F;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15317(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	8(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$48,G;A(F)(G*1),F;K	F,F;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15355(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),E;I	4(H),G;A(E)(G*1),G;AK	G;J	G,$1;AG	a0;I	36(H),G;A	F,(E)(G*1);a0:
M

TEXT ·Fn15376(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:B	32(E),G;A	F,H;B	G,F;a2:I	24(H),G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn15363(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn15400(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	4(H),G;A(F)(G*1),G;J	G,$18;T	a1;P	F,F;X	a2;a1:I	16(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15432(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A	80(E),F;A	F,44a;I-16(F),G;A	G,80(E);Q$-4,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn15431(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;A	44a,H;I-4(H),L;A(F)(L*1),E;A	H,80(G)
A E,r0+16(FP)
M

TEXT ·Fn15470(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1
B	E,m+0(FP)
A	H,l0+8(FP)
A$9439340,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Ar	a0
B	m+0(FP),G
B	32(G),L
A	l0+8(FP),H
A	H,S;O(S)(L*1),S;K	S,S;U	a6;B	·_consts+1600(SB),W;O(W)(L*1),Y;A	H,F;X	a8;a0:
A	l0+8(FP),E
X	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:K	E,E;U	a3
B	m+0(FP),E
A	l0+8(FP),H
A$9582413,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn15466(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a4
A E,r0+16(FP)
M
a3:
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:
A E,r0+16(FP)
M
a6:P	E,E;X	a2;a7:z	H;a8:O	DIB,S;J	Y,S;T	ab;J	H,$9439340;U	ac;P	S,S;X	aa;a9:z	S;aa:I(S)(H*1),R;A	R,R;O(R)(L*1),R;I(W)(S*1),V;O(V)(L*1),V;J	V,R;T	ab;I-1(E),V;J	S,V;U	ae;K	R,R;T	a9;X	ad;ab:I	1(H),S;O(S)(L*1),S;K	S,S;T	a7;X	af;ac:A	H,E;X	a2;ad:A	H,E;X	a2;ae:A	H,E;X	a2;af:A	F,H;X	a6

TEXT ·Fn155(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	16(F),W;A(W)(G*1),W;I-3(W),Y;J	Y,$4;AY	a5;J	W,$3;T	a1;I	20(F),W;l(G)(W*1),W;I	22(F),Y;A	Y,Y;O(Y)(G*1),G;P$28261,W;P$100,G;AE	W,G;K	G,G;U	a0;P	G,G;X	ac;a0:A$1,G;X	ac;a1:J	W,$5;T	a3;I	20(F),W;A(G)(W*1),W;I	24(F),Y;A	Y,Y;O(Y)(G*1),G;P$1918989427,W;P$116,G;AE	W,G;K	G,G;U	a2;P	G,G;X	ac;a2:A$1,G;X	ac;a3:J	W,$7;T	ab;I	20(F),W;A(G)(W*1),W;I	23(F),Y;A	Y,Y;A(G)(Y*1),G;P$1920103779,W;P$1953391986,G;AE	W,G;K	G,G;U	a4;P	G,G;X	ac;a4:A$1,G;X	ac;a5:J	Y,$8;AY	a9;J	W,$8;T	a7;I	20(F),W;B(G)(W*1),G;B$7809653462537629289,W;t	G,W;U	a6;P	G,G;X	ac;a6:A$1,G;X	ac;a7:J	W,$11;T	ab;I	20(F),W;I	23(F),Y;A	Y,Y;B$7954890152741135730,R;AM(G)(W*1),R;B$8315161612809040501,W;AM(G)(Y*1),W;Av	R,W;AO	W,W;U	a8;P	G,G;X	ac;a8:A$1,G;X	ac;a9:J	W,$16;T	aa;I	20(F),W;B(G)(W*1),W;I	28(F),Y;A	Y,Y;B$6874010861743337065,R;AM	W,R;B$7310575178854198885,W;AM(G)(Y*1),W;Av	R,W;AO	W,W;AJ	DL;O	DL,G;X	ac;aa:J	W,$18;T	ab;I	20(F),W;B(G)(W*1),W;I	28(F),Y;A	Y,Y;I	36(F),R;A	R,R;l(G)(R*1),R;B$6874010861743337065,V;AM	W,V;B$7017839073089909875,W;AM(G)(Y*1),W;Av	V,W;AM$25972,R;Av	W,R;AO	R,R;AJ	DL;O	DL,G;X	ac;ab:P	G,G;ac:
B	E,m+0(FP)
K	G,G;U	ad;Q$20,F;A$9000617,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12053(SB)
B	m+0(FP),G
J	40(G),$0;T	ae;A$28089064,E
A E,r0+24(FP)
M
ad:B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13568(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	af;ae:P	E,E
A E,r0+24(FP)
M
af:
A E,r0+24(FP)
M

TEXT ·Fn15508(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	H,H;T	a0;P	F,F;X	a7;a0:B	32(E),G;I	44(H),Y;A(Y)(G*1),Y;K	Y,Y;T	a1;P	F,F;X	a7;a1:A	80(E),R;I-16(R),V;A	V,80(E);K	S,S;T	a2;P	F,F;X	a6;a2:I	4(Y),V;A(V)(G*1),V;K	V,V;T	a3;P	F,F;X	a6;a3:
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
A	Y,76a;A	R,72a;Q$16,Y;A(Y)(G*1),H;P	W,W;A	F,G;A	S,F;A	L,S;A	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15169(SB);D 32a,E;A	72a,Y;Q$-4,Y;A	76a,H
A	l2+16(FP),F
A	l3+20(FP),S
A	l1+12(FP),L
A	E,W
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn15170(SB);D 32a,E
B	m+0(FP),G
B	32(G),Y;A	72a,R;I-4(R),V;A(V)(Y*1),V;K	V,V;T	a4;P	F,F;X	a5;a4:I	16(E),F;A(F)(Y*1),F;a5:B	G,E;a6:A	R,80(E);a7:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn1551(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	43(H),G;O(E)(G*1),G;A	F,L;w	DL,(E)(L*1);I	44(H),G;l(E)(G*1),G;I	1(F),L;Ad	G,(E)(L*1);I	4(H),G;A(G)(E*1),G;Q$52,G;A(G)(E*1),G;Q$4,F;A	G,(E)(F*1)
M

TEXT ·Fn15516(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;U	a3;B	32(E),G;I	40(H),R;A(R)(G*1),H;K	H,H;U	a2;A	80(E),Y;I-16(Y),R;A	R,80(E);K	F,F;U	a1;I	4(H),R;A(R)(G*1),R;K	R,R;U	a0;I	16(H),R;A(R)(G*1),R;A	F,V;O(V)(G*1),V;A	R,Z;P$15104,R;An$15,Z;K	V,V;U	a6;I	1(F),g;X	ad;a0:P	F,F;X	a5;a1:P	F,F;X	a5;a2:P	E,E;X	a4;a3:P	E,E;a4:
A E,r0+24(FP)
M
a5:A	Y,80(E);A	F,E;X	a4;a6:I(R)(R*8),R;I(R)(Z*1),V;An$7,V;I(V)(V*4),V;K	S,S;U	a7;A	S,Z;O(Z)(G*1),Z;K	Z,Z;U	a7;I	1(S),g;X	ab;a7:
B	E,m+0(FP)
A	Y,72a;I(R)(R*8),G;I(G)(V*1),R;I-4(Y),V;I-4(Y),Z;A	Z,76a;An$7,R;I(R)(R*4),R;P	R,G;A	R,Z;An$14,R;Q	R,G;P	G,Z;A	G,R;An$26,G;Q	Z,G;P	G,R;A	G,Z;An$5,G;Q	R,G;P	G,Z;An$24,G;I(G)(Z*1),W;P	L,L;A	V,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn15170(SB);D 32a,E
B	m+0(FP),G
B	32(G),R;A	76a,V;A(V)(R*1),V;K	V,V;T	a8;P	F,F;X	a9;a8:I	16(E),F;A(F)(R*1),F;a9:B	G,E;A	72a,Y;X	a5;aa:z	g;ab:O	R12B,Z;Q	Z,R;I(R)(R*8),R;Q	R,V;A	g,Z;O(Z)(G*1),Z;An$7,V;I(V)(V*4),V;K	Z,Z;T	aa;X	a7;ac:z	g;A	Z,L;A	V,Z;A	L,V;ad:O	R11B,V;Q	V,R;I(R)(R*8),R;I(R)(Z*1),V;A	g,Z;O(Z)(G*1),Z;An$7,V;I(V)(V*4),V;K	Z,Z;T	ac;A	V,Z;X	a6

TEXT ·Fn15518(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a3;B	32(E),G;I	36(H),L;A(L)(G*1),L;K	L,L;U	a2;K	F,F;U	a1;I	4(L),S;A(S)(G*1),S;K	S,S;U	a0;I	16(L),W;A(W)(G*1),W;A	F,Y;O(Y)(G*1),Y;A	W,R;P$15104,W;An$15,R;K	Y,Y;U	a5;I	1(F),V;X	aj;a0:P	E,E;X	a4;a1:P	E,E;X	a4;a2:P	E,E;X	a4;a3:P	E,E;a4:
A E,r0+16(FP)
M
a5:A	L,Y;A(Y)(G*1),Y;I(W)(W*8),W;I(W)(W*8),V;Q	R,W;AK	S;An$7,W;I(W)(W*4),W;Q	V,W;An$7,W;I(W)(W*4),W;P	W,V;A	W,R;An$14,W;Q	V,W;P	W,R;A	W,V;An$26,W;Q	R,W;P	W,V;A	W,R;An$5,W;Q	V,W;P	W,R;An$24,W;Q	R,W;A	S,R;q	W,S;I(S)(S*4),V;I(Y)(V*4),V;A	V,Z;A(Z)(G*1),Z;K	Z,Z;U	a6
B	E,m+0(FP)
A	F,l1+12(FP)
A	L,48a;A	Y,64a;A	W,60a;A	R,68a;A	S,56a;P	H,H;X	a8;a6:P	E,E;X	a4;a7:A	V,Z;A	W,V;A	k,H;A	g,W;a8:A	W,g;AE$-2147483648,W;J	Z,W;T	ac;A	V,52a;A	H,44a;I	4(V),W;I	12(L),Z;A(G)(Z*1),Z;A(G)(W*1),W;K	Z,Z;U	a9;J	F,W;T	a9;I	8(V),Z;A(G)(Z*1),Z;K	Z,Z;T	a9;I	12(V),Z;A(G)(Z*1),Z;K	Z,Z;U	ag;a9:A	W,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;K	E,E;U	aa;B	G,E
A	l1+12(FP),F
A	44a,H;A	56a,S;A	64a,Y;A	68a,R;A	52a,V;A	60a,g;B	L,G;A	48a,L;X	ac;aa:A	52a,S;I	8(S),W;A(W)(L*1),W;K	W,W;U	ab;B	G,E
A	l1+12(FP),F
A	44a,H;A	64a,Y;A	68a,R;A	S,V;A	60a,g;B	L,G;A	48a,L;A	56a,S;X	ac;ab:I	12(S),W;A(W)(L*1),W;K	W,W;U	ah;B	G,E
A	l1+12(FP),F
A	44a,H;A	64a,Y;A	68a,R;A	S,V;A	60a,g;B	L,G;A	48a,L;A	56a,S;ac:I(S)(H*1),W;I	1(W),W;I(S)(H*1),Z;K	W,R;U	ad;I	20(V),W;X	ae;ad:A	Y,W;ae:A	W,V;A(G)(V*1),V;K	V,V;U	af;I	1(H),k;j	V,Z;z	Z;q	R,Z;J	Z,k;AS	a7;P	E,E;X	a4;af:P	E,E;X	a4;ag:A	V,S;B	G,L;ah:I	16(S),F;A(L)(F*1),E;X	a4;ai:z	V;A	Y,H;A	R,Y;A	H,R;aj:O	R9B,Y;Q	Y,W;I(W)(W*8),W;I(W)(R*1),Y;A	V,R;O(R)(G*1),R;An$7,Y;I(Y)(Y*4),Y;K	R,R;T	ai;A	Y,R;X	a5

TEXT ·Fn15520(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	40(H),G;A(E)(G*1),G;J	G,$2;T	a0;A	F,F;z(E)(F*1);a0:
M

TEXT ·Fn15540(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-2(H),F;J	F,$73;AG	a0;B	32(E),F;B	·_consts+1608(SB),G;I(G)(H*2),G;I-4(G),G;A	G,G;l(F)(G*1),F;X	a1;a0:A$1500,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15541(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a4
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn37926(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;K	E,E;U	a2;B	32(F),F;B	·_consts+832(SB),G;A(F)(G*1),G;I-2(G),H;J	H,$73;AG	a0;B	·_consts+1608(SB),H;I(H)(G*2),G;I-4(G),G;A	G,G;l(F)(G*1),F;X	a1;a0:A$1500,F;a1:A	F,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M
a4:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn15568(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;f	·_consts+1616(SB),E;J	H,$10382;A$0,F;n	H,F;A	F,(E)
M

TEXT ·Fn15588(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;A$0,F;AH	E,F;A	F,E
A E,r0+16(FP)
M

TEXT ·Fn15618(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;A	G,36a;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	F,(G);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn15161(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	36a,E;A	E,80(G)
M

TEXT ·Fn15628(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),G;X	a2;a0:
M
a1:B	32(E),L;A	G,H;B	L,G;a2:A	H,L;A(G)(L*1),G;A	G,36a;A	H,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn15617(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,G;K	G,G;T	a1;X	a0;a3:
M

TEXT ·Fn15632(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a1
B	E,m+0(FP)
A$24060368,F;A$100,S;A$40,L;A$10392,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn37970(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn15633(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),H;A	F,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),L
Q$4,L;A(L)(G*1),H
A	l1+12(FP),L
Q$4,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;a0:
A E,r0+16(FP)
M

TEXT ·Fn1565(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;A	H,S;A(L)(S*1),H;I	52(H),S;A(L)(S*1),S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a2;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty7(SB),L;t	W,L;T	a1
B	E,m+0(FP)
A	F,l1+12(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;B	E,(F)(G*1);P	E,E
A E,r0+16(FP)
M
a1:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn15667(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;A$-1,E;X	a2;a0:K	F,F;T	a1;A$-1,E;X	a2;a1:
B	E,m+0(FP)
B	32(E),G;A	H,L;A(G)(L*1),S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn15668(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn15680(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E;X	a2;a0:B	32(E),F;I	8(H),G;A(F)(G*1),H;K	H,H;T	a1;A$-1,E;X	a2;a1:
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn15551(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn157(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	16(F),W;A(W)(G*1),W;I-3(W),Y;J	Y,$4;AY	a5;J	W,$3;T	a1;I	20(F),W;l(G)(W*1),W;I	22(F),Y;A	Y,Y;O(Y)(G*1),G;P$28261,W;P$100,G;AE	W,G;K	G,G;U	a0;P	G,G;X	ac;a0:A$1,G;X	ac;a1:J	W,$5;T	a3;I	20(F),W;A(G)(W*1),W;I	24(F),Y;A	Y,Y;O(Y)(G*1),G;P$1918989427,W;P$116,G;AE	W,G;K	G,G;U	a2;P	G,G;X	ac;a2:A$1,G;X	ac;a3:J	W,$7;T	ab;I	20(F),W;A(G)(W*1),W;I	23(F),Y;A	Y,Y;A(G)(Y*1),G;P$1920103779,W;P$1953391986,G;AE	W,G;K	G,G;U	a4;P	G,G;X	ac;a4:A$1,G;X	ac;a5:J	Y,$8;AY	a9;J	W,$8;T	a7;I	20(F),W;B(G)(W*1),G;B$7809653462537629289,W;t	G,W;U	a6;P	G,G;X	ac;a6:A$1,G;X	ac;a7:J	W,$11;T	ab;I	20(F),W;I	23(F),Y;A	Y,Y;B$7954890152741135730,R;AM(G)(W*1),R;B$8315161612809040501,W;AM(G)(Y*1),W;Av	R,W;AO	W,W;U	a8;P	G,G;X	ac;a8:A$1,G;X	ac;a9:J	W,$16;T	aa;I	20(F),W;B(G)(W*1),W;I	28(F),Y;A	Y,Y;B$6874010861743337065,R;AM	W,R;B$7310575178854198885,W;AM(G)(Y*1),W;Av	R,W;AO	W,W;AJ	DL;O	DL,G;X	ac;aa:J	W,$18;T	ab;I	20(F),W;B(G)(W*1),W;I	28(F),Y;A	Y,Y;I	36(F),R;A	R,R;l(G)(R*1),R;B$6874010861743337065,V;AM	W,V;B$7017839073089909875,W;AM(G)(Y*1),W;Av	V,W;AM$25972,R;Av	W,R;AO	R,R;AJ	DL;O	DL,G;X	ac;ab:P	G,G;ac:
B	E,m+0(FP)
K	G,G;U	ad
A	S,l2+16(FP)
Q$20,F;A$9000617,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn12053(SB)
B	m+0(FP),G
J	40(G),$0;T	ae
A	l2+16(FP),E
A E,r0+24(FP)
M
ad:B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13558(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	af;ae:P	E,E
A E,r0+24(FP)
M
af:
A E,r0+24(FP)
M

TEXT ·Fn15779(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E;X	a4;a0:B	32(E),F;I	12(H),G;A(G)(F*1),F;K	F,F;U	a1;P	E,E;X	a4;a1:
B	E,m+0(FP)
A	H,l0+8(FP)
A	G,44a;B E,(d);A H,8a;N ·gcasmFwdFn15749(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;B	32(E),F;A	44a,G;A(G)(F*1),F;K	F,F;U	a2;P	E,E;X	a4;a2:
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn15750(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a4;a3:P	E,E
A E,r0+16(FP)
M
a4:
A E,r0+16(FP)
M

TEXT ·Fn15800(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a1;B	32(E),G;J	F,$8850815;T	a0;A$1,E;X	a5;a0:A	F,E;A$8850815,H;X	a3;a1:A$-1,E
A E,r0+16(FP)
M
a2:z	F;z	H;a3:A	F,L;O(L)(G*1),L;A	H,S;O(S)(G*1),S;J	S,L;T	a4;K	L,L;T	a2;A	E,F;A$1,E;X	a5;a4:A	E,F;P	E,E;a5:K	E,E;T	a7;J	F,$8763907;U	a6;A$8763907,E;X	aa;a6:A$1,E;X	a8;a7:A$1,E
A E,r0+16(FP)
M
a8:K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M
a9:z	F;z	E;aa:A	F,H;O(H)(G*1),H;A	E,L;O(L)(G*1),L;J	L,H;T	ab;K	H,H;T	a9;A$1,E;X	a8;ab:P	E,E;X	a8

TEXT ·Fn15801(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);K	S,S;U	a2;B	32(E),G;J	F,$8850815;T	a0;A$1,E;X	a6;a0:K	F,F;T	a1;P	E,E;X	a6;a1:A	F,E;A$8850815,H;X	a4;a2:A$-1,E
A E,r0+32(FP)
M
a3:z	F;z	H;a4:A	F,L;O(L)(G*1),L;A	H,S;O(S)(G*1),S;J	S,L;T	a5;K	L,L;T	a3;A	E,F;A$1,E;X	a6;a5:A	E,F;P	E,E;a6:K	E,E;T	a9;J	F,$8763907;U	a8;K	F,F;U	a7;A$8763907,E;X	ac;a7:P	E,E;X	aa;a8:A$1,E;X	aa;a9:A$1,E
A E,r0+32(FP)
M
aa:K	E,E;AN	CL;O	CL,E
A E,r0+32(FP)
M
ab:z	F;z	E;ac:A	F,H;O(H)(G*1),H;A	E,L;O(L)(G*1),L;J	L,H;T	ad;K	H,H;T	ab;A$1,E;X	aa;ad:P	E,E;X	aa

TEXT ·Fn1585(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	8(H),S;O(L)(S*1),S;J	S,$1;U	a0;A	H,S;B	·_consts+144(SB),W;f	L,W;D(W),W;B	64(E),Y;A(L)(S*1),H;t	Y,W;AR	a4;B	56(E),L;AC$4,W;B(L)(W*1),S;B	8(L)(W*1),G;B	Ty4(SB),L;t	S,L;T	a3;B(G),F;As$-16;N	F;As$16
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:A	H,F;A(L)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M
a3:B	S,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a4:N	Tbnd(SB);AI	E,E

TEXT ·Fn15991(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	52(H),L;A(L)(G*1),L;Q$76,L;A(L)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,S;A$10456,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn15180(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn160(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13408(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;B	·_consts(SB),G;A(F)(G*1),H;K	H,H;U	a2;B E,(d);A H,8a;N ·gcasmFwdFn378(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(F),F;a2:f	·_consts+8(SB),F;A$0,(F);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1600(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:
B	E,m+0(FP)
K	L,L;T	a3;A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a3:Q$28,L;A(L)(G*1),G;A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn1768(SB)
B	m+0(FP),G
J	40(G),$0;U	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1601(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;P	L,L;X	a2;a0:A	H,L;A(L)(G*1),L;K	L,L;T	a1;P	L,L;X	a2;a1:A	L,L;A(L)(G*1),L;a2:
B	E,m+0(FP)
K	L,L;T	a3;A$11,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
M
a3:Q$24,L;A(L)(G*1),G;A	H,S;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn1768(SB)
B	m+0(FP),G
J	40(G),$0;U	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16053(SB),$24-8
C
B m+0(FP),E
B	32(E),F;f	·_consts+1624(SB),F;O(F),F;K	F,F;U	a0
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn16051(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;f	·_consts+1624(SB),E;w$0,(E);a0:
M
a1:
M

TEXT ·Fn16132(SB),$0-20
C
B m+0(FP),E
s l0+8(FP),X0
B	X0,F;BTRQ$63,F;B	F,X1;Aj	X2,X2;AU	X2,X0;A$-1,F;A$1,G;BB	G,F;s	·gcf64_7ff0000000000000(SB),X0;AU	X0,X1;A$0,E;A	F,G;n	E,G;CMOVLPC	G,E
A E,r0+16(FP)
M

TEXT ·Fn16194(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	F,F;X	a3;a0:K	F,F;U	a1;P	F,F;X	a3;a1:B	32(E),F;I	12(H),G;A(G)(F*1),G;K	G,G;T	a2;P	F,F;X	a3;a2:Q$4,G;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16206(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),G;I	12(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
A	H,l0+8(FP)
A	L,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16207(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0
A	l0+8(FP),H
A	E,F;B	G,E;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16145(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn16309(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),E;K	E,E;U	a0;I	12(E),H;A(H)(F*1),H;A	H,(F)(G*1);a0:
A E,r0+16(FP)
M

TEXT ·Fn16311(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	H,H;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),H;K	H,H;T	a1;P	H,H;X	a2;a1:I	12(H),L;A(L)(F*1),L;A	L,(F)(G*1);a2:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn16313(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	664(H),W;A(W)(G*1),W;I	660(H),Y;A	Y,52a;A(Y)(G*1),F;A	W,H;A$9133198,S;A$20,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;A	52a,F;B$0,(E)(F*1)
M

TEXT ·Fn16315(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	292(H),G;A	G,44a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17198(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	44a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$296,G;A	G,44a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:B	32(F),E;A	44a,F;A$0,(E)(F*1)
M

TEXT ·Fn16371(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),L;A	96(E),S;A	L,W;j	S,L;J	L,$65536;Ak	a0;N Hp14(SB);X	a4;a0:I-32(W),L;A	L,80(E);B	64(E),L;D	F,S;t	L,S;AR	a3;B	56(E),L;AC$4,S;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty6(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a1;P	E,E
A E,r0+16(FP)
M
a1:Q$32,80(F)
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);a4:AI	E,E;X	a4

TEXT ·Fn16373(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),L;A	96(E),S;A	L,W;j	S,L;J	L,$65536;Ak	a0;N Hp14(SB);X	a4;a0:I-32(W),L;A	L,80(E);B	64(E),L;D	F,S;t	L,S;AR	a3;B	56(E),L;AC$4,S;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty4(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a1
M
a1:Q$32,80(F)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);a4:AI	E,E;X	a4

TEXT ·Fn16384(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),V;I	216(H),Z;A(Z)(V*1),Z;I	84(Z),g;Q$76,Z;f	V,Z;D(Z),Z;B	64(E),k;A(g)(V*1),R;t	k,Z;AR	a2;B	56(E),V;AC$4,Z;B(V)(Z*1),g;B	8(V)(Z*1),G;B	Ty8(SB),V;t	g,V;T	a1
B	E,m+0(FP)
B(G),V;P	W,W;A	L,Y;A	S,L;A	F,S;A	H,F;A	W,H;N	V
B	m+0(FP),V
J	40(V),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:B	g,E;B	V,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn16390(SB),$48-12
C
B m+0(FP),E
c	AL,(E);P	H,H;A$21,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+8(FP)
M
a2:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn16391(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);O	CL,F;J	F,$14;AG	a0;B	32(E),G;I(H)(F*4),F;I	840(F),F;A	F,F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16406(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	52(H),G;O(F)(G*1),G;J	G,$14;AR	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
B	·_consts+1632(SB),L;I(L)(G*8),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn18477(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16411(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;A$9131380,F;A$60,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9131380,F;A$61,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn16439(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	40(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16444(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a3;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a3;a1:I	1896(H),G;A(G)(F*1),G;K	G,G;T	a2;P	F,F;X	a3;a2:Q$676,G;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16458(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	2232(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16464(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;Q$12,H;A(H)(G*1),H;A	F,F;A(F)(G*1),F;Q$12,F;A(F)(G*1),F;J	F,H;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn16476(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	36(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16480(SB),$56-12
C
B m+0(FP),E
B E,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$9133944,H;A$5250,F;A$8720477,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$20,H;A$786689,F;P	S,S;A	S,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn16486(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	72(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16487(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	2036(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16490(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	1992(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16498(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	952(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16499(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	1784(H),G;A(G)(F*1),G;Q$80,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16500(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	2008(H),G;B(F)(G*1),F;a2:B	F,E
B E,r0+16(FP)
M

TEXT ·Fn16506(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:B	·_consts+1640(SB),G;Q	H,G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16518(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	52(H),Y;A$9,(G)(Y*1);I	48(H),Y;A$24117328,(G)(Y*1);A$1,S;A$10609,L;A	H,W;A	F,H;A$44,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn17613(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn16552(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	696(H),F;B(F)(E*1),F;I	688(H),G;B(G)(E*1),G;f	F,G;Q$704,H;t	F,G;B$-1,F;BU	F,G;B	G,(E)(H*1)
M

TEXT ·Fn16553(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	1896(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16568(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	688(H),G;B(F)(G*1),F;AT$1,F;B$-8543223759426509416,E;BD	F;AT$28,G;B	G,E
A E,r0+16(FP)
M

TEXT ·Fn16573(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	664(H),G;A(G)(F*1),G;K	G,G;T	a1;I	584(H),G;A(G)(F*1),G;K	G,G;U	a0;A$1,E
A E,r0+16(FP)
M
a0:I	744(H),G;A(G)(F*1),F;K	F,F;AN	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16574(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0
M
a0:B	32(E),E;I	48(H),G;D	F,F;IMUL3Q	$1000000000,F,F;B	F,(E)(G*1)
M

TEXT ·Fn16577(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,S;A	F,L;P	W,W;A	W,Y;A	W,R;A$10648,H;A$9209507,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·Fn19121(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn16584(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$121;AG	a0;B	32(E),F;B	·_consts+1648(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16586(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),G;A	H,L;A(G)(L*1),L;K	L,L;T	a1
B	E,m+0(FP)
A	H,l0+8(FP)
I	2188(H),L;A(G)(L*1),H;A$9134275,F;A$124,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn16323(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn16618(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
I	2009(H),G;f	32(E),G;O(G),G;Ag$6,G;AS	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
A$10,F;P	S,S;A	S,L;A	L,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn16383(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16625(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn18459(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn16656(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9134275,F;A$5032,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn16645(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	4(H),F;f	32(E),F;A(F),F;A	F,76a;B E,(d);A H,8a;N ·gcasmFwdFn16340(SB);D 16a,E;O	AL,F;J	F,$14;AG	a0
B	m+0(FP),E
B	32(E),G;A	76a,R;I(R)(F*4),R;I	840(R),R;A	R,R;A(G)(R*1),G;X	a1;a0:
B	m+0(FP),E
P	G,G;a1:
A	l0+8(FP),S
I	1016(S),R;I	1080(S),Y;A	S,H;A	G,F;A	R,S
A	l1+12(FP),L
A	l2+16(FP),W
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn16644(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a2;P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn1665(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn1671(SB);B 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;B	E,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16654(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$109;U	a2;J	H,$116;U	a2;J	H,$121;AG	a0;B	32(E),F;B	·_consts+1648(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$-1,F;a1:A	F,H;a2:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn16683(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn16723(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	G,E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn16736(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+32(FP)
M
a1:
A E,r0+32(FP)
M
a2:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn16697(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$2604,H;A(G)(H*1),H;K	H,H;U	a0;A	F,F;O(G)(F*1),F;J	F,$21;T	a0;A$21,E;X	a1;a0:A$23,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn16712(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	F,F;U	a0;I	52(F),L;A(L)(G*1),S;I	1(S),W;A	W,(G)(L*1);K	S,S;Ar	a2;a0:
B	E,m+0(FP)
I	40(H),F;A	F,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17223(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	36a,G
A	l1+12(FP),H
A	H,(F)(G*1);A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1673(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
B	32(E),L;K	H,H;U	a1;I	52(H),W;A(L)(W*1),W;Q$4,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty9(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0
M
a0:
M
a1:I	8(S),E;A$1,(L)(E*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn16732(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	2680(H),G;A	F,(E)(G*1);J	F,$2;Ac	a0;I	2464(H),F;A$1,(E)(F*1);a0:
M

TEXT ·Fn16744(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	12(H),G;f	32(E),G;A(G),H;J	H,$65536;U	a0;J	F,H;U	a0;P	E,E;X	a1;a0:A	F,(G);A$1,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn16747(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	12(H),G;f	32(E),G;A(G),H;J	H,$131071;U	a0;J	F,H;U	a0;P	E,E;X	a1;a0:A	F,(G);A$1,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn16759(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	2656(H),L;A	L,52a;A(G)(L*1),H;A$9123030,F;A$1489,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;A	52a,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16760(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	2152(H),G;f	32(E),G;A(G),H;A$9123030,F;A$1498,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
Q$2148,G;B$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16769(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	224(H),F;f	32(E),F;A(F),G;Ag$9,G;AS	a0;q$-4609,G;AE$4096,G;A	G,(F);a0:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16771(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	728(H),L;A	L,52a;A(G)(L*1),H;A$9123030,F;A$1479,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
Q$736,G;A$0,(F)(G*1);A	52a,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16775(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	724(H),L;A	L,52a;A(G)(L*1),H;A$9123030,F;A$1468,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
Q$732,G;A$0,(F)(G*1);A	52a,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16784(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	656(H),L;A	L,36a;A(G)(L*1),H;A$10555,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;A	36a,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn16854(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),F;I	464(H),G;A(G)(F*1),G;K	G,G;U	a0;I	596(H),G;A(G)(F*1),G;K	G,G;T	a1;a0:I	904(H),G;A$1,(F)(G*1);a1:A$1,E
A E,r0+32(FP)
M

TEXT ·Fn16891(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	116(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16892(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	128(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16893(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a3;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;U	a1;P	F,F;X	a3;a1:I	128(H),G;A(G)(F*1),G;K	G,G;U	a2;P	F,F;X	a3;a2:I	116(H),G;A(G)(F*1),F;J	F,$1;AJ	CL;O	CL,F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16894(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a3;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;U	a1;P	F,F;X	a3;a1:I	116(H),G;A(G)(F*1),G;K	G,G;U	a2;P	F,F;X	a3;a2:I	96(H),G;A(G)(F*1),F;K	F,F;AJ	CL;O	CL,F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn16904(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E;X	a2;a0:B	32(E),G;A	H,L;A(G)(L*1),G;K	G,G;U	a1;A$-1,E;X	a2;a1:
B	E,m+0(FP)
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16905(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16906(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E;X	a2;a0:B	32(E),G;A	H,L;A(G)(L*1),G;K	G,G;U	a1;A$-1,E;X	a2;a1:
B	E,m+0(FP)
A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16905(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16959(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
I	2010(H),G;f	32(E),G;O(G),G;Ag$1,G;AS	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
A$15,F;P	S,S;A	S,L;A	L,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn16383(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16984(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	688(H),G;f	32(E),G;J(G),$0;T	a0
B	E,m+0(FP)
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16317(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A$1,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn16986(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn16974(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F
A	l1+12(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn16989(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$2,E
A E,r0+16(FP)
M

TEXT ·Fn17015(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$24,H;A$9122547,F;A$352,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	20(E),G;A$1,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn17020(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),L;A	H,S;y$8,H;q$65280,S;r$8,S;AE	S,H;Ad	H,(G)(L*1);Q$2,(G)(F*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn17024(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),L;w	BL,(G)(L*1);z(G)(F*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn17034(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	16(H),G;f	32(E),G;O(G),G;Ag$0,G;AS	a0
B	E,m+0(FP)
A$9132646,F;A$233,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn17045(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;A(E)(F*1),G;A	G,H;Ad$0,(E)(H*1);Q$2,G;A	G,(E)(F*1)
M

TEXT ·Fn17051(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$16,H;A$9134288,F;A$355,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	4(E),G;A$4,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn17053(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(H),L;A	L,52a;A(G)(L*1),H;A$9134288,F;A$341,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
A	F,F
A	l2+16(FP),G
A	G,(E)(F*1);A	52a,F
A	l1+12(FP),G
A	G,(E)(F*1)
M

TEXT ·Fn17054(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$16,H;A$9134288,F;A$355,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	4(E),G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1706(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;A	S,G;A(F)(G*1),G;J	G,H;T	a0;I	4(S),G;w$1,(F)(G*1);A$19,E;X	a1;a0:P	E,E;a1:
A E,r0+24(FP)
M

TEXT ·Fn17077(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$30;AG	a0;B	32(E),F;B	·_consts+1656(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17094(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;A	G,52a;I-16(G),L;I-4(G),W;f	32(E),W;A	L,80(E);A	H,(W);I-4(G),H;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17095(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn17132(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;A	H,G;A(E)(G*1),G;I	4(S),H;Q(E)(H*1),G;A	G,G;A	F,(E)(G*1)
M

TEXT ·Fn17144(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(F),L;A	F,F;A(F)(G*1),H;A(L)(G*1),F;A	F,60a;B E,(d);A H,8a;N ·gcasmFwdFn19055(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	60a,G;K$8,G;A$5,S;A$-1,G;n	G,S
A	l0+8(FP),H
P	L,L;A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17141(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn17149(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn19065(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;J	E,$911;U	a0;P	E,E;X	a2;a0:B	32(F),G
A	l0+8(FP),L
Q$4,L;A(G)(L*1),G;B	F,E;A$24126696,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17040(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn17159(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$4,H;A$9135051,F;A$124,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
A	G,G;A	E,(F)(G*1);K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn17160(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,48a;A(G)(L*1),H;A$9135051,F;A$131,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;B	48a,F;A$0,(E)(F*1)
M

TEXT ·Fn17165(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$8,H;A$9135051,F;A$31,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
A	G,G;A	E,(F)(G*1);K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn17179(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17177(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn17184(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	44(H),G;f	32(E),G;A(G),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17219(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn17187(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17210(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn17191(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	40(H),L;A(L)(G*1),L;A	L,52a;A	L,L;A(L)(G*1),H;A$9119336,F;A$71,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	52a,H;A$9119336,F;A$72,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn17212(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17211(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A	l2+16(FP),F
K	F,F;AJ	CL;O	CL,F
A	l0+8(FP),G
K	G,G;AN	DL;O	DL,G;q	G,F;K	E,E;Az	DL;O	DL,E;AE	F,E
A E,r0+24(FP)
M

TEXT ·Fn17216(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
I	28(H),G;f	32(E),G;O(G),G;Ag$7,G;AS	a0;A$1,E;X	a1;a0:
B	E,m+0(FP)
A$2,F;P	S,S;A	S,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17205(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17224(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	44(H),F;A(F)(E*1),F;I	32(F),G;A(E)(G*1),G;I	32(H),L;A	G,(E)(L*1);I	28(H),G;Q$28,F;A(F)(E*1),F;q$15,F;AE	F,(E)(G*1)
M

TEXT ·Fn17227(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;A$9129035,F;A$53,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9129035,F;A$54,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn1726(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	4(H),G;A(F)(G*1),F;K	F,F;T	a1;a0:A$10401464,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17261(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17259(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn1727(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;K	H,H;U	a0;I	4(H),G;A(F)(G*1),G;K	G,G;T	a1;a0:A$10401464,G;a1:Q$9,G;O(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn17270(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);I-1(F),G;J	G,$11;AG	a0;B	32(E),G;B	·_consts+1664(SB),H;I(H)(F*1),F;I-1(F),F;A	F,F;O(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn17273(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17271(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn1728(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:A	G,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn1729(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$8,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17308(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$20,H;A$9133880,F;A$246,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	16(E),G;A$1,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn17309(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$20,H;A$9133880,F;A$246,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	16(E),G;A$9,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn17315(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),G;J	G,$1;AY	a1;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	H,G;A(F)(G*1),G;A(G)(F*1),E
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn17319(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;Au	a1
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	80(E),F;A	F,52a;Q$-32,F;A	F,80(E);B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E
B	m+0(FP),F
B	32(F),F;B	F,56a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l2+16(FP),S
J	E,S;AY	a0;B	56a,E;X	a4;a0:
A	l0+8(FP),F
A	F,G;B	56a,L;B(G)(L*1),G;A	52a,H;I-24(H),W;B	G,(L)(W*1);I	16(F),G;A(G)(L*1),G;I-8(H),Y;A	G,(L)(Y*1);I	8(F),G;B(G)(L*1),G;I-16(H),Y;B	G,(L)(Y*1);I-20(H),G;A(G)(L*1),Y;K	Y,Y;Ar	a2;A(W)(L*1),W;I(W)(Y*4),W;I-4(W),W;X	ad;a1:A$-1,E
A E,r0+24(FP)
M
a2:K	Y,Y;T	a3;I-12(H),G;A$0,(L)(G*1);a3:Q$-24,H
B	m+0(FP),E
B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E
B	m+0(FP),F
B	32(F),F;B	F,56a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l2+16(FP),S
J	E,S;AY	a8;B	56a,E;a4:
A	l0+8(FP),G
I	8(G),L;A(E)(L*1),L;K	L,L;U	a6;K	S,S;U	a5;I	4(G),H;A(H)(E*1),H
A	l1+12(FP),W
I(S)(W*1),W;I-1(W),W;P	F,F;P	Y,Y;P	R,R;X	ab;a5:P	E,E;X	a9;a6:K	S,S;T	a7;P	E,E;X	a9;a7:
B	m+0(FP),E
A	l1+12(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l2+16(FP),E
X	a9;a8:A$-1,E;a9:A	52a,F
B	m+0(FP),G
A	F,80(G)
A E,r0+24(FP)
M
aa:A	L,Z;y$2,Z;A	H,k;j	Z,H;I	1(H),Z;r$31,Z;O	R10B,F;Q	k,Z;AK	W;J	F,Y;Aa	R15B;O	R15B,R;A	g,H;A	Z,F;A	V,Y;ab:A	G,V;A	F,Z;q$-4,F;Q(E)(V*1),F;A	F,V;A(E)(V*1),V;A	H,g;y$2,H;A	Y,k;j	H,Y;u$31,Y;A	Z,H;y$3,Z;D	Z,F;r	F,V;q	Y,V;O	R11B,Y;Q	Y,R;A	W,V;w	R10B,(E)(V*1);I	1(k),V;J	S,V;T	aa;A	S,E;X	a9;ac:Q$-4,W;AK	Y;ad:A	W,R;A(L)(R*1),R;K	R,R;T	ae;J	Y,$1;AY	ac;P	Y,Y;ae:A	Y,(L)(G*1);X	a2

TEXT ·Fn1732(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;Q$-16,G;A	G,G;A(G)(F*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn17323(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;Au	a1
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	80(E),F;A	F,52a;Q$-32,F;A	F,80(E);B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E
B	m+0(FP),F
B	32(F),F;B	F,56a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l2+16(FP),S
J	E,S;AY	a0;B	56a,E;X	a4;a0:
A	l0+8(FP),F
A	F,G;B	56a,L;B(G)(L*1),G;A	52a,H;I-24(H),W;B	G,(L)(W*1);I	16(F),G;A(G)(L*1),G;I-8(H),Y;A	G,(L)(Y*1);I	8(F),G;B(G)(L*1),G;I-16(H),Y;B	G,(L)(Y*1);I-20(H),G;A(G)(L*1),Y;K	Y,Y;Ar	a2;A(W)(L*1),W;I(W)(Y*4),W;I-4(W),W;X	ad;a1:A$-1,E
A E,r0+24(FP)
M
a2:K	Y,Y;T	a3;I-12(H),G;A$0,(L)(G*1);a3:Q$-24,H
B	m+0(FP),E
B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E
B	m+0(FP),F
B	32(F),F;B	F,56a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l2+16(FP),S
J	E,S;AY	a8;B	56a,E;a4:
A	l0+8(FP),G
I	8(G),L;A(E)(L*1),L;K	L,L;U	a6;K	S,S;U	a5;I	4(G),H;A(H)(E*1),H
A	l1+12(FP),F
P	W,W;P	Y,Y;P	R,R;X	ab;a5:P	E,E;X	a9;a6:K	S,S;T	a7;P	E,E;X	a9;a7:
B	m+0(FP),E
A	l1+12(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l2+16(FP),E
X	a9;a8:A$-1,E;a9:A	52a,F
B	m+0(FP),G
A	F,80(G)
A E,r0+24(FP)
M
aa:A	L,Z;y$2,Z;A	H,g;j	Z,H;I	1(H),Z;r$31,Z;O	R9B,F;Q	g,Z;I	1(k),g;J	F,W;Aa	R15B;O	R15B,k;A	V,H;A	Z,W;A	R,Y;A	g,F;A	k,R;ab:A	G,V;A	W,Z;q$-4,W;Q(E)(V*1),W;A	W,W;A(E)(W*1),W;A	H,V;y$2,H;A	Y,g;j	H,Y;u$31,Y;A	Z,H;y$3,Z;D	Z,Z;A	F,k;B	Z,F;r	F,W;q	Y,W;O	R8B,W;I(W)(R*1),Y;A	k,R;w	R9B,(E)(R*1);I	1(g),R;J	S,R;T	aa;A	S,E;X	a9;ac:Q$-4,W;AK	Y;ad:A	W,R;A(L)(R*1),R;K	R,R;T	ae;J	Y,$1;AY	ac;P	Y,Y;ae:A	Y,(L)(G*1);X	a2

TEXT ·Fn17324(SB),$88-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;Au	a2
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	80(E),F;A	F,68a;Q$-32,F;A	F,80(E);B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;A	E,56a
B	m+0(FP),F
B	32(F),F;B	F,72a;Q$7,E;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),F
I	12(F),G;B	72a,L;A(G)(L*1),G;A	E,S;y$3,E;K	G,G;A$0,W;A$255,Y;n	Y,W;A	56a,Y;J	Y,E;T	a0;K	G,G;AJ	R9B;O	R9B,Y;X	a1;a0:A	G,Y;a1:I(Y)(S*1),R
A	l2+16(FP),S
J	S,R;Ak	a5;A	F,R;B(R)(L*1),R;A	68a,H;I-24(H),V;B	R,(L)(V*1);I	16(F),R;A(R)(L*1),R;I-8(H),Z;A	R,(L)(Z*1);I	8(F),R;B(R)(L*1),R;I-16(H),Z;B	R,(L)(Z*1);I-20(H),R;A(R)(L*1),Z;K	Z,Z;Ar	a3;A(V)(L*1),V;I(V)(Z*4),V;I-4(V),V;X	ae;a2:A$-1,E
A E,r0+24(FP)
M
a3:A	G,64a;A	Y,60a;A	W,52a;K	Z,Z;T	a4;I-12(H),R;A$0,(L)(R*1);a4:Q$-24,H
B	m+0(FP),E
B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E
B	m+0(FP),F
B	32(F),F;B	F,72a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	60a,F;Q	E,F
A	l2+16(FP),S
J	S,F;Au	a9
A	l0+8(FP),F
A	64a,G;A	52a,W;B	72a,L;a5:I	8(F),Y;A(L)(Y*1),Y;K	Y,Y;U	a7;K	S,S;U	a6;I	4(F),H;A(H)(L*1),H
A	l1+12(FP),R
P	E,E;P	V,V;X	ac;a6:P	E,E;X	aa;a7:K	S,S;T	a8;P	E,E;X	aa;a8:
B	m+0(FP),E
A	l1+12(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l2+16(FP),E
X	aa;a9:A$-1,E;aa:A	68a,F
B	m+0(FP),G
A	F,80(G)
A E,r0+24(FP)
M
ab:A	Y,g;y$2,g;A	H,E;j	g,H;I	1(H),g;r$31,g;O	DL,F;Q	g,E;z	R;J	F,V;Aa	R13B;O	R13B,G
A	l0+8(FP),F
A	k,H;A	Z,V;ac:A	F,Z;A	E,g;q$-4,E;Q(L)(Z*1),E;A	E,Z;A(L)(Z*1),Z;A	H,k;y$2,H;A	V,E;j	H,V;u$31,V;A	g,H;y$3,g;D	g,g;B	g,F;r	F,Z;q	V,Z;O	R12B,V;P	W,V;Q	V,G;A	R,Z;w	DL,(L)(Z*1);I	1(E),Z;J	S,Z;T	ab;A	S,E;X	aa;ad:Q$-4,V;AK	Z;ae:A	V,g;A(L)(g*1),g;K	g,g;T	af;J	Z,$1;AY	ad;P	Z,Z;af:A	Z,(L)(R*1);X	a3

TEXT ·Fn17331(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;K	F,F;U	a0;I	4(H),F;A(E)(F*1),F;K	F,F;U	a0;A$1,F;X	a1;a0:P	F,F;a1:I	12(H),G;A	F,(E)(G*1)
M

TEXT ·Fn17337(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),G;J	G,$1;U	a0;P	F,F;X	a2;a0:A	H,G;A(F)(G*1),G;A(G)(F*1),G;J	G,$1;U	a1;P	F,F;X	a2;a1:I	12(H),G;A(G)(F*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17340(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(F)(G*1),G;K	G,G;AY	a0;P	E,E
A E,r0+16(FP)
M
a0:A	H,G;A(F)(G*1),G;A(F)(G*1),E;q$1,E
A E,r0+16(FP)
M

TEXT ·Fn17355(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17354(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a1;B	32(G),F
A	l0+8(FP),G
I	4(G),H;A(H)(F*1),L;K	L,L;Ar	a2;A	G,S;A(F)(S*1),S;I(S)(L*4),S;I-4(S),S;X	a4;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:K	L,L;T	a1;Q$12,G;A$0,(F)(G*1);X	a1;a3:AK	L;Q$-4,S;a4:A	S,W;A(F)(W*1),W;K	W,W;T	a5;J	L,$1;AY	a3;P	L,L;a5:A	L,(F)(H*1);X	a2

TEXT ·Fn17360(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17391(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	G,E;P	H,H
A	l0+8(FP),F
A	F,S
A	l2+16(FP),L
A	l3+20(FP),W
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn17297(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn17366(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn17367(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a0;B	32(G),F
A	l0+8(FP),G
I	4(G),H;A(H)(F*1),L;K	L,L;Ar	a1;A	G,S;A(F)(S*1),S;I(S)(L*4),S;I-4(S),S;X	a4;a0:P	E,E
A E,r0+32(FP)
M
a1:K	L,L;T	a2;Q$12,G;A$0,(F)(G*1);a2:
A E,r0+32(FP)
M
a3:AK	L;Q$-4,S;a4:A	S,W;A(F)(W*1),W;K	W,W;T	a5;J	L,$1;AY	a3;P	L,L;a5:A	L,(F)(H*1);X	a1

TEXT ·Fn17433(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	H,$3;T	a0
B	E,m+0(FP)
B	32(E),G;A	F,W;A(W)(G*1),W;I	16(W),Y;A(Y)(G*1),H;Q$20,W;A(W)(G*1),F;A$9135452,S;A$90,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:A$1,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn17454(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17451(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn17459(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a0;P	G,G;X	a1;a0:B	32(E),G;I	44(H),L;A(G)(L*1),G;a1:K	G,G;U	a3
B	E,m+0(FP)
A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17219(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn1746(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn1744(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,40a;I-16(E),H;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1440(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;I	8(E),S;O(L)(S*1),L;K	L,L;U	a2;A	S,44a;A	E,H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(F),F;A	44a,G;A$0,(F)(G*1);a2:A	40a,E
A E,r0+16(FP)
M

TEXT ·Fn17478(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,S;A	F,L;P	W,W;A	W,Y;A	W,R;A$11081,H;A$9212818,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·Fn19121(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn17485(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),G;f	32(E),G;J(G),$24;U	a0;P	E,E;X	a1;a0:A	H,F;P	H,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17490(SB);D 16a,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn17487(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(F),G;f	32(E),G;J(G),$24;U	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17494(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17501(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;J	G,$5;T	a0;I	4(H),G;A(G)(F*1),G;Q$4,G;A(G)(F*1),G;Q$40,G;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17506(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;J	G,$1;T	a0;I	4(H),G;A(G)(F*1),G;Q$24,G;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17509(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),L;A	F,(G)(L*1);I	20(H),L;A$0,(G)(L*1);K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A$21,H;B E,(d);A H,8a;N ·gcasmFwdFn19055(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F
A	l0+8(FP),G
A	G,G;A	E,(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17537(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn19726(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a4;K	E,E;U	a3;B	32(F),G
A	l0+8(FP),L
A	L,W;A(W)(G*1),S;A	E,W;A(W)(G*1),W;A	S,Y;j	W,Y;K	Y,Y;U	a0;A	Y,E;X	a2;a0:K	S,S;U	a1;A	E,60a;Q$8,L;A(L)(G*1),H;I	8(E),L;A(L)(G*1),G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37983(SB);D 24a,E;K	E,E;T	a2
B	m+0(FP),F
B	32(F),G;A	60a,E
A	l0+8(FP),L
a1:I	4(L),F;A(F)(G*1),Y;I	4(E),F;j(G)(F*1),Y;A	Y,E;a2:
A E,r0+16(FP)
M
a3:A$-1,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17560(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn18474(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;B	F,E
A	l0+8(FP),H
A	l1+12(FP),F
A	l2+16(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17559(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:A$1,E
A E,r0+24(FP)
M

TEXT ·Fn17561(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	28(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	16(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn17570(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;A(G)(L*1),L;K	L,L;T	a0;P	L,L;X	a4;a0:A	L,S;O(S)(G*1),S;K	S,S;T	a1;P	L,L;X	a4;a1:z	L;P	E,E;A$256,F;X	a3;a2:z	L;I	256(R),F;A	Z,S;A	W,E;a3:A	S,W;r$2,S;P	W,S;A	S,Y;q$15,S;q$15,Y;A	F,R;B	Y,F;A	E,V;y	F,E;D	E,Y;Q$-32,S;Aq	S;A	L,Z;O(Z)(G*1),Z;AB	R8B,W;AE	R,W;AD	W,W;A	V,V;A	S,F;AT	F,V;D	V,S;Av	Y,S;P	S,W;K	Z,Z;T	a2;A	W,L;r$16,W;P	W,L;a4:Q$4,H;A(H)(G*1),H;K	H,H;U	a6;A	H,S;O(S)(G*1),S;K	S,S;U	a5;z	H;P	E,E;A$256,F;X	a9;a5:P	E,E;X	a7;a6:P	E,E;a7:y$2,L;P	L,E
A E,r0+16(FP)
M
a8:z	H;I	256(R),F;A	Z,S;A	W,E;a9:A	S,W;r$2,S;P	W,S;A	S,Y;q$15,S;q$15,Y;A	F,R;B	Y,F;A	E,V;y	F,E;D	E,Y;Q$-32,S;Aq	S;A	H,Z;O(Z)(G*1),Z;AB	R8B,W;AE	R,W;AD	W,W;A	V,V;A	S,F;AT	F,V;D	V,S;Av	Y,S;P	S,W;K	Z,Z;T	a8;A	W,E;r$16,E;P	W,E;X	a7

TEXT ·Fn17578(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a2
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn17572(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9130627,F;A$153,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17588(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;Au	a0;B	32(E),G;Q$4,H;Q	F,F;Q(G)(H*1),F;A	F,F;l(G)(F*1),F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17606(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;f	·_consts+1672(SB),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A$0,(G);A$10929,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn17660(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	40(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$68,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$72,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn17668(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	8(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$16,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn17669(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	8(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$16,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:B	32(F),E
A	l0+8(FP),F
Q$20,F;A$0,(E)(F*1)
M

TEXT ·Fn1768(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn1735(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M
a1:B	32(E),E;Q$8,F;A$1,(E)(F*1)
M

TEXT ·Fn1770(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);Ag$0,F;AS	a0;A$27972580,F;X	a1;a0:A$27972576,F;a1:
B	E,m+0(FP)
B	32(E),G;A	F,L;A(G)(L*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11547(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2
M
a2:
M

TEXT ·Fn17705(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$4,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9135555,F;A$1215,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn17708(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;A	H,G;A(E)(G*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	4(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn17743(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	32(H),G;AE	F,(E)(G*1);I	52(H),F;z(E)(F*1)
M

TEXT ·Fn17744(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	32(H),G;BK	F;q	F,(E)(G*1);I	52(H),F;z(E)(F*1)
M

TEXT ·Fn17745(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,F;X	a2;a0:B	32(E),F;I	8(H),G;A(G)(F*1),G;K	G,G;T	a1;A$-1,F;X	a2;a1:Q$24,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17803(SB),$112-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B$0,56a;P	W,W;A	W,Y;A	W,R;A	W,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;A 60a,Z;A Z,44a;N ·gcasmFwdFn17802(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn17810(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	80(H),G;A	G,36a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17373(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$84,G;A	G,36a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
B E,(d);A H,8a;N ·Fn17660(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn17811(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	80(H),G;A	G,36a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17373(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$84,G;A	G,36a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
B E,(d);A H,8a;N ·Fn17826(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn17826(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	40(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$68,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$72,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn1784(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A(G)(F*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;B E,(d);A H,8a;N ·gcasmFwdFn1767(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;A	36a,F;B$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn17865(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	12(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:A	G,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn17874(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	20(H),G;f	32(E),G;z(G);A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19448(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;T	a1;B	G,E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn17881(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn17885(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),L;K	L,L;U	a2
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
I	40(L),F;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn18764(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18763(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F
A	l0+8(FP),G
Q$4,G;A(F)(G*1),F;J	F,E;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1789(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;X	a1;a0:A	G,H;a1:I	24(H),G;A(F)(G*1),G;K	G,G;U	a2;I	4(G),H;A(F)(H*1),H;J	H,$14;T	a0;K	G,G;a2:AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn17891(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(G)(F*1),L;K	L,L;T	a0
B	E,m+0(FP)
A	G,44a;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19214(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;A	E,(F)(G*1);A	E,L;a0:A	L,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17892(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0
B	E,m+0(FP)
A	F,L;A(L)(G*1),H;A$11,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;U	a3;B	32(G),F;A	E,H;B	G,E;B	F,G;a0:K	H,H;T	a1;P	E,E;X	a2;a1:I	8(H),F;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19030(SB);D 16a,E;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn1790(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;X	a1;a0:A	G,H;a1:I	28(H),G;A(F)(G*1),G;K	G,G;U	a2;I	4(G),H;A(F)(H*1),H;J	H,$1;T	a0;K	G,G;a2:AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn17912(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),E;A	E,F;r$23,F;K	E,E;A$2,G;At	G,F;P	F,E;A	E,F;A$2938661835,G;Af	F,G;AC$32,F;f	G,F;RCRQ$1,F;AT$36,F;I(F)(F*8),G;I(F)(G*2),F;A	E,G;j	F,G;I(G)(G*2),F;I(G)(F*4),F;P	F,E
A E,r0+16(FP)
M

TEXT ·Fn17916(SB),$72-12
C
B m+0(FP),E
D l0+8(FP),H
A$3,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19019(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a1;A	E,60a;B	G,E;A$3,H;A$1,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19022(SB);D 24a,E
B	m+0(FP),E
J	40(E),$0;T	a0;A	60a,H;B E,(d);A H,8a;N ·gcasmFwdFn17909(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn1792(SB),$56-12
C
B m+0(FP),E
c	AL,(E);P	H,H;A	H,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn15635(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;A	E,44a;B	G,E;B E,(d);N ·gcasmFwdFn15095(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+8(FP)
M
a1:B	32(F),F;A	44a,G;I	80(G),H;A	E,(F)(H*1);A	G,E;a2:
A E,r0+8(FP)
M

TEXT ·Fn17960(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Au	a1
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17957(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn17973(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l0+8(FP),G
I	20(G),H;A$1,(F)(H*1);Q$40,G;A	E,(F)(G*1);A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17974(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	40(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$20,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn17989(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(F)(G*1),G;K	G,G;T	a0;I	40(H),G;z(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn18003(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11322,W;A$11323,Y;A$11324,R;A	F,S;A$1,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18014(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
J	F,$1172;A$408,G;A$1172,R;AP	R,G;A$6,S;A$4097,L;A	F,W;P	Y,Y;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn18636(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn18029(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$152,H;A$9133085,F;A$53,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	88(E),G;A$-1,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn18030(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn18027(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9133085,F;A$66,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn18033(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(F)(G*1),G;K	G,G;T	a0;I	40(H),G;z(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn18035(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
I	4(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn18036(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+32(FP)
M
a0:B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn18037(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn18038(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	4(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18039(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18040(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn18049(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11327,W;A$11328,Y;A$11329,R;A	F,S;A$2,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18060(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(G)(F*1),L;K	L,L;T	a0
B	E,m+0(FP)
A	G,44a;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19214(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	44a,G;A	E,(F)(G*1);A	E,L;a0:A	L,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18061(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a1
B	E,m+0(FP)
A	F,L;A(L)(G*1),H;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;T	a0;P	E,E;X	a3;a0:B	32(G),F;A	E,H;B	G,E;B	F,G;a1:K	H,H;T	a2;P	E,E;X	a3;a2:I	8(H),F;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19030(SB);D 16a,E;a3:
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18074(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$4,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn18079(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	28(H),G;A(G)(F*1),G;K	G,G;T	a0
B	E,m+0(FP)
A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,G;a0:A	G,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18080(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2;B	32(E),F;I	28(H),G;A(G)(F*1),G;K	G,G;T	a0
B	E,m+0(FP)
A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,G;a0:A	G,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18094(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(G)(L*1),L;A	F,S;j(G)(S*1),L;K	L,L;T	a0;Q$4,H;A(H)(G*1),L;Q$4,F;j(G)(F*1),L;a0:A	L,E
A E,r0+16(FP)
M

TEXT ·Fn18111(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0
B	E,m+0(FP)
A	F,L;A(L)(G*1),H;A$10,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;U	a3;B	32(G),F;A	E,H;B	G,E;B	F,G;a0:K	H,H;T	a1;P	E,E;X	a2;a1:I	8(H),F;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19030(SB);D 16a,E;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18132(SB),$120-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	4(H),Y;A(Y)(G*1),Y;I	16(H),R;O(G)(R*1),R;I-1(Y),V;Ag$2,R;AS	a1;I	8(H),R;A(R)(G*1),R;K	R,R;Ar	a0;B	G,104a;A	Y,96a;A	H,Z;A(G)(Z*1),Z;P	L,L;P	W,W;X	a7;a0:P	G,G;X	a5;a1:K	Y,Y;T	a2;P	G,G;X	a3;a2:A	H,R;A(G)(R*1),R;I(R)(Y*4),Y;I-4(Y),Y;A	Y,Y;A(Y)(G*1),G;A	G,Y;r$16,G;y$5,V;K	G,G;A$0,R;A$16,Z;n	Z,R;A	Y,Z;n	G,Y;A	Y,G;r$8,Y;K	Y,Y;A$0,g;A$8,k;n	k,g;n	Y,G;A	G,Y;r$4,G;K	G,G;A$0,k;A	g,L;A$4,g;n	g,k;n	G,Y;A	Y,G;r$2,Y;K	Y,Y;A$0,g;A	k,W;A$2,k;n	k,g;n	Y,G;K	Z,Z;AN	R9B;O	R9B,Y;AE	Y,V;AE	R,V;AE	L,V;AE	W,V;AE	V,g;J	G,$1;AZ	DL;O	DL,G;Q	g,G;a3:
B	E,m+0(FP)
J	G,$2048;A$64,G;A$128,Y;AH	Y,G;A$1,L;A	S,W;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn18129(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a4;P	E,E
A E,r0+24(FP)
M
a4:
A E,r0+24(FP)
M
a5:K	Y,Y;A$0,Y;n	G,Y;A	Y,G;X	a3;a6:I-1(Y),g;A	92a,Z;Q$4,Z;AK	V;A	96a,Y;A	R,L;A	g,R;A	G,W;B	104a,G;a7:A	R,100a;A	Z,92a;A	Z,g;A(g)(G*1),g;A	g,88a;A	g,k;r$16,g;K	g,g;n	g,k;A	k,84a;A$0,g;A$16,Y;n	Y,g;r$8,k;K	k,k;A	84a,Y;n	k,Y;A	Y,80a;A$0,k;A$8,G;n	G,k;r$4,Y;K	Y,Y;A	80a,G;n	Y,G;A	G,76a;A$0,Y;A$4,Z;n	Z,Y;r$2,G;K	G,G;A$0,Z;A$2,R;n	R,Z;A	76a,R;n	G,R;K	V,V;A$-1,G;n	L,G;U	a8;P	Y,Y;X	a9;a8:A	V,L;A	88a,V;K	V,V;AN	R11B;O	R11B,V;AE	V,g;AE	k,g;AE	Y,g;AE	Z,g;J	R,$1;AZ	R9B;O	R9B,Y;Q	g,Y;A	L,V;a9:A	G,R;BK	G;q$32,G;Q	W,G;Q	Y,G;A	100a,Y;J	Y,$1;T	a6;A	96a,Y;X	a5

TEXT ·Fn18136(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);Q$8,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18664(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F
A	l2+16(FP),G
A	G,G;A(F)(G*1),F;K	F,F;AJ	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn18144(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	76(H),G;AE$1,(F)(G*1);I	108(H),G;z(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn1815(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);Q$-64,H;B E,(d);A H,8a;N ·gcasmFwdFn1813(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l0+8(FP),G
Q$-40,G;A	G,G;A(F)(G*1),G
A	l1+12(FP),H
I	8(H),L;A$4,(F)(L*1);A	H,H;B	G,(F)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18151(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(G)(F*1),G;K	G,G;U	a3;I	4(G),L;A(L)(F*1),L;I	16(G),S;O(F)(S*1),S;I-1(L),W;Ag$2,S;AS	a1;I	8(G),S;A(S)(F*1),S;K	S,S;Ar	a0;A	L,36a;A	G,G;A(F)(G*1),G;P	E,E;P	H,H;X	a7;a0:P	E,E;X	a5;a1:K	L,L;T	a2;P	F,F;X	a4;a2:A	G,G;A(F)(G*1),G;I(G)(L*4),G;I-4(G),G;A	G,G;A(G)(F*1),F;A	F,G;r$16,F;y$5,W;K	F,F;A$0,L;A$16,S;n	S,L;A	G,S;n	F,G;A	G,F;r$8,G;K	G,G;A$0,Y;A$8,H;n	H,Y;n	G,F;A	F,G;r$4,F;K	F,F;A$0,R;A$4,V;n	V,R;n	F,G;A	G,F;r$2,G;K	G,G;A$0,V;A$2,Z;n	Z,V;n	G,F;K	S,S;AN	DL;O	DL,G;AE	G,W;AE	L,W;AE	Y,W;AE	R,W;AE	W,V;J	F,$1;AZ	CL;O	CL,F;Q	V,F;X	a4;a3:A$-1,E
A E,r0+16(FP)
M
a4:I	7(F),E;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A E,r0+16(FP)
M
a5:K	L,L;A$0,F;n	E,F;X	a4;a6:AK	S;Q$4,G;AK	W;A	R,E;A	L,H;A	36a,L;a7:A	G,Y;A(Y)(F*1),Y;A	Y,R;r$16,Y;K	Y,Y;A	R,V;n	Y,R;A$0,Y;A$16,Z;n	Z,Y;A	R,g;r$8,R;K	R,R;n	R,g;A	g,32a;A$0,R;A$8,k;n	k,R;r$4,g;K	g,g;A	32a,L;n	g,L;A	L,28a;A$0,g;A$4,k;n	k,g;r$2,L;K	L,L;A$0,k;A$2,Z;n	Z,k;A	28a,Z;n	L,Z;K	W,W;A$-1,L;n	E,L;U	a8;P	Y,Y;X	a9;a8:K	V,V;AN	R11B;O	R11B,V;AE	V,Y;AE	R,Y;AE	g,Y;AE	k,Y;J	Z,$1;AZ	R10B;O	R10B,R;Q	R,Y;a9:A	L,R;BK	L;q$32,L;Q	H,L;Q	Y,L;J	S,$1;T	a6;A	L,E;A	36a,L;X	a5

TEXT ·Fn18155(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	68(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	72(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn18171(SB),$48-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	F,G;f	32(E),G;A(G),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18164(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	G,E
A	l0+8(FP),H
A$9843598,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17213(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+32(FP)
M
a1:K	E,E;Az	CL;O	CL,E
A E,r0+32(FP)
M
a2:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn18191(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn18185(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:B	32(F),G
A	l0+8(FP),H
I	8(H),L;A(G)(L*1),L;A(G)(L*1),G;A	E,S;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:A$1,E;a3:
A E,r0+16(FP)
M

TEXT ·Fn18199(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A(F)(G*1),G;K	G,G;T	a0;A$1,F;X	a2;a0:I	8(G),H;A(H)(F*1),H;K	H,H;T	a1;A$1,F;X	a2;a1:Q$16,G;A(G)(F*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn18201(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),L;A(L)(G*1),L;A	L,48a;Q$8,L;I	12(F),S;A(S)(G*1),S;A	S,44a;Q$8,S;I	8(H),W;A	L,L;A(L)(G*1),H;A	S,L;A(L)(G*1),F;A(G)(W*1),G;A	G,52a;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17326(SB);D 16a,E;K	E,E;U	a0;P	G,G;X	a3;a0:
B	m+0(FP),E
B	32(E),G;A	48a,L;Q$16,L;A(L)(G*1),H;A	44a,L;Q$16,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17326(SB);D 16a,E;K	E,E;U	a1;P	G,G;X	a3;a1:A	52a,G;J	G,$24179644;U	a2;A$1,G;X	a3;a2:
B	m+0(FP),E
B	32(E),G;A	48a,L;Q$12,L;A(L)(G*1),H;A	44a,L;Q$12,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17326(SB);D 16a,E;K	E,E;AJ	DL;O	DL,G;a3:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn18214(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$4,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9125948,F;A$47,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn18221(SB),$112-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B$0,56a;P	W,W;A	W,Y;A	W,R;A	W,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;A 60a,Z;A Z,44a;N ·gcasmFwdFn18219(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18223(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	72(H),G;AE$1,(F)(G*1);I	104(H),G;z(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn18228(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	64(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	68(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn18231(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);Q$8,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18659(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F
A	l0+8(FP),G
Q$104,G;z(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18246(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn18240(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:
A	l0+8(FP),H
A	E,S;B	F,E;A$116,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:A$1,E;a3:
A E,r0+16(FP)
M

TEXT ·Fn18259(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	F,$3;T	a0;B	32(E),F;A	L,G;A$672,(F)(G*1);A$1,E;X	a1;a0:A$-2,E;a1:
A E,r0+24(FP)
M

TEXT ·Fn18278(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
P	H,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17702(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:
A	l0+8(FP),H
A$408,F;A	E,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:A$1,E;a3:
A E,r0+24(FP)
M

TEXT ·Fn18286(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
P	H,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17699(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:
A	l0+8(FP),H
A$408,F;A	E,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:A$1,E;a3:
A E,r0+24(FP)
M

TEXT ·Fn18295(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	F,H;A	S,F;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17724(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A$408,F;A	E,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A$1,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn1831(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	48(H),F;f	32(E),F;A(F),H;A	H,36a;Q$-80,H;B E,(d);A H,8a;N ·gcasmFwdFn1813(SB)
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),F;A	36a,G;I-60(G),H
A	l0+8(FP),L
Q$80,L;A	L,L;I-72(G),S;A(S)(F*1),S;A(H)(F*1),H;A(F)(L*1),L;Ag$2,S;AS	a1;J	L,H;AS	a0;I-64(G),W;A	L,Y;y$4,Y;Q(F)(W*1),Y;I	8(Y),W;X	ab;a0:P	E,E;X	a4;a1:J	L,H;AS	a2;I-64(G),W;A	L,Y;y$5,Y;Q(F)(W*1),Y;I	8(Y),W;X	a6;a2:P	E,E;X	a4;a3:P	E,E
A E,r0+16(FP)
M
a4:
A E,r0+16(FP)
M
a5:Q$32,W;a6:A	W,Y;O(Y)(F*1),Y;K	Y,Y;T	a7;z	L;J	H,L;T	a5;P	E,E;X	a4;a7:J	L,H;Ac	a8;P	E,E;X	a4;a8:Q$-64,G;A(F)(G*1),F;Ag$2,S;AS	a9;y$4,L;I(L)(F*1),E;X	a4;a9:y$5,L;I(L)(F*1),E;X	a4;aa:Q$16,W;ab:A	W,Y;O(Y)(F*1),Y;K	Y,Y;T	a7;z	L;J	H,L;T	aa;P	E,E;X	a4

TEXT ·Fn18344(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
I	72(H),G;f	32(E),G;A(G),H;A$9118763,F;A$105,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
Q$68,G;A	E,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn18360(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;A(F)(G*1),F;J	F,$1087;A$224,E;A$128,G;AP	G,E;J	F,$1034;AP	G,E
A E,r0+16(FP)
M

TEXT ·Fn18371(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);A	F,H;A	S,F;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18350(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	32(G),L
A	l0+8(FP),H
I	8(H),W;A(L)(W*1),W;A(L)(W*1),F;A	E,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A$1,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn18374(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	F,$3;T	a0;B	32(E),F;A	L,G;A$0,(F)(G*1);A$2,E;X	a1;a0:A$-2,E;a1:
A E,r0+24(FP)
M

TEXT ·Fn18396(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11507,W;A$11508,Y;A$11509,R;A	F,S;A$11,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18405(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11510,W;A$11511,Y;A$11512,R;A	F,S;A$4,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18420(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:K	S,S;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
B	32(E),G;I	48(H),Y;A(Y)(G*1),Y;I	52(H),R;A(R)(G*1),G;A	Y,H;A	L,W;A	S,L;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn18445(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn18422(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2;B	32(E),G;I	60(H),L;A	L,36a;A(G)(L*1),H;K	H,H;U	a0;I	24(H),S;A$11516,(G)(S*1);a0:
B	E,m+0(FP)
A$11517,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),E;A	36a,F;A$0,(E)(F*1);X	a2;a1:
M
a2:
M

TEXT ·Fn18425(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;B	L,48a;A(L)(G*1),L;I	4(H),S;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18439(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;B	48a,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn18433(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9133552,F;A$219,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn18430(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11518,W;A$11519,Y;A$11520,R;A	F,S;A$10,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18053(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18435(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11518,W;A$11519,Y;A$11520,R;A	F,S;A$10,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18436(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a1
B	E,m+0(FP)
B	32(E),G;I	20(H),W;A(W)(G*1),W;I	4(H),Y;A(Y)(G*1),G;A	W,H;P	S,S;A	F,L;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18058(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18437(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	20(H),W;A(W)(G*1),W;K	W,W;U	a1
B	E,m+0(FP)
I	4(H),Y;A(Y)(G*1),G;A	W,H;A	S,L;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18059(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:A$1,E
A E,r0+24(FP)
M

TEXT ·Fn18441(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),L;I	88(H),W;A(L)(W*1),L;K	L,L;T	a1;P	E,E;X	a2;a1:B	64(E),W;D	L,L;t	W,L;AR	a5;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty10(SB),H;t	Y,H;T	a4
B	E,m+0(FP)
B(G),L;A	F,H;A	S,F;N	L
B	m+0(FP),L
J	40(L),$0;T	a3;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M
a4:B	Y,E;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn18443(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
I	104(H),W;f	32(E),W;A(W),W;K	W,W;U	a1;B	64(E),Y;D	W,W;t	Y,W;AR	a3;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty11(SB),H;t	R,H;T	a2
B	E,m+0(FP)
B(G),W;A	F,H;A	S,F;A	L,S;N	W
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M
a2:B	R,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn18446(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	132(H),L;f	32(E),L;A(L),L;K	L,L;U	a1;B	64(E),W;D	L,L;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty10(SB),H;t	Y,H;T	a2
B	E,m+0(FP)
B(G),L;A	F,H;A	S,F;N	L
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M
a2:B	Y,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn18466(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a1
B	E,m+0(FP)
B	32(E),G;A	H,W;A(W)(G*1),W;I	4(H),Y;A(Y)(G*1),G;A	W,H;P	S,S;A	F,L;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18058(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18468(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11522,W;A$11523,Y;A$11524,R;A	F,S;A$3,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18485(SB),$112-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B$0,56a;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;A 60a,Z;A Z,44a;N ·gcasmFwdFn18484(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+40(FP)
M
a0:
A E,r0+40(FP)
M

TEXT ·Fn1856(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;X	a2;a0:
M
a1:B	32(E),G;AK	F
A	l0+8(FP),H
a2:A	F,36a;K	H,H;T	a3;P	S,S;X	a7;a3:I	20(H),L;A(G)(L*1),S;K	S,S;AY	a4;P	S,S;X	a7;a4:I-1(S),W;A	W,(G)(L*1);I	28(H),L;A(G)(L*1),L;J	S,$1;U	a5;I(L)(S*4),W;I-8(W),W;A	W,W;A(G)(W*1),W;X	a6;a5:P	W,W;a6:I	16(H),Y;A	W,(G)(Y*1);I(L)(S*4),L;I-4(L),L;A	L,L;A(G)(L*1),S;A$0,(G)(L*1);a7:A	S,H;B E,(d);A H,8a;N ·gcasmFwdFn16142(SB)
B	m+0(FP),E
J	40(E),$0;T	a8;A	36a,F;J	F,$1;T	a1;X	a0;a8:
M

TEXT ·Fn18628(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),L;A(L)(G*1),L;K	L,L;T	a0;I	60(H),L;A(L)(G*1),G;A	G,44a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn18586(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	44a,F;J	E,F;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a0:A	L,H;B E,(d);A H,8a;A F,12a;N ·Fn18436(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn18645(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11591,W;A$11592,Y;A$11593,R;A	F,S;A$12,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18654(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),L;K	H,H;U	a0;I	12(H),W;A(W)(L*1),W;X	a1;a0:P	W,W;a1:K	W,W;T	a2;P	W,W;X	a3;a2:Q$108,W;A(W)(L*1),W;a3:I	24(H),Y;f	Y,L;D(L),L;B	64(E),Y;t	Y,L;AR	a6;B	56(E),Y;AC$4,L;B(Y)(L*1),R;B	8(Y)(L*1),G;B	Ty11(SB),H;t	R,H;T	a5
B	E,m+0(FP)
B(G),L;A	W,H;N	L
B	m+0(FP),L
J	40(L),$0;U	a4;P	E,E
A E,r0+24(FP)
M
a4:
A E,r0+24(FP)
M
a5:B	R,E;B	Ty1(SB),F;N	Tsig(SB);a6:N	Tbnd(SB);AI	E,E

TEXT ·Fn18658(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11594,W;A$11595,Y;A$11596,R;A	F,S;A$15,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn18673(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	S,S;U	a0;I	40(H),G;AE	F,(E)(G*1)
M
a0:I	40(H),G;BK	F;q	F,(E)(G*1)
M

TEXT ·Fn18686(SB),$96-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
c	AL,(E);A	Y,R;A	W,Y;A	L,W;A	S,L;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18684(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+32(FP)
M
a0:B	32(G),F
A	l1+12(FP),G
Q$40,G;AE$4,(F)(G*1);A$1,E
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn18690(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;A(G)(L*1),L;K	L,L;U	a1
B	E,m+0(FP)
I	4(H),L;A(G)(L*1),H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn18709(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);K	H,H;U	a0;B	32(E),G;I	24(H),Y;A	W,(G)(Y*1);I	20(H),W;A	L,(G)(W*1);I	12(H),L;A	F,(G)(L*1);I	16(H),F;A	S,(G)(F*1);a0:A	H,E
A E,r0+32(FP)
M

TEXT ·Fn18731(SB),$48-8
C
B m+0(FP),E
c	AL,(E);A$28160908,H;B E,(d);A H,8a;N ·gcasmFwdFn18734(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;K	E,E;U	a0;B	·_consts+1680(SB),E;w$1,(F)(E*1);a0:AN	AL;B	·_consts+1688(SB),G;O	AL,E;A	E,(F)(G*1)
M
a1:
M

TEXT ·Fn18759(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),G;f	32(E),G;A(G),H;A$9131873,F;A$466,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9131873,F;A$467,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn18765(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(L)(G*1),L;A	H,S;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19043(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a1;A	E,H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn18073(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;P	H,H;A	H,S
A	l1+12(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18768(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn18766(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(L)(G*1),L;A	H,S;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19043(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a1;B	32(G),W;A	E,Y;A(Y)(W*1),F;B	G,E;P	H,H;A	H,S
A	l1+12(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18768(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn18775(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$127;AG	a0;B	32(E),G;B	·_consts+1696(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;K	F,G;AN	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn18809(SB),$48-8
C
B m+0(FP),E
c	AL,(E);A$167772451,H;B E,(d);A H,8a;N ·gcasmFwdFn17923(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;B	32(F),E;X	a3;a0:B	F,E;A$24269440,H;B E,(d);A H,8a;N ·gcasmFwdFn17913(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:B	32(F),E;a3:f	·_consts+1704(SB),E;w$1,(E)
M

TEXT ·Fn18819(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;P	H,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18820(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn18821(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9132944,F;A$236,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn18824(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+1712(SB),L;A(L)(G*1),L;J	L,$-1;U	a2;J	L,$255;AG	a0;B	·_consts+1720(SB),S;I(S)(L*8),L;A	L,L;A(L)(G*1),G;X	a1;a0:P	G,G;a1:
B	E,m+0(FP)
A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18820(SB)
B	m+0(FP),G
J	40(G),$0;U	a2
M
a2:
M

TEXT ·Fn18836(SB),$56-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A	l2+16(FP),F
A	l3+20(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn18847(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-48(H),F;O	CL,F;J	F,$54;AG	a0;B	32(E),G;B	·_consts+1728(SB),H;I(H)(F*4),F;A	F,F;A(G)(F*1),F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn18854(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,L;q$15,F;B	·_consts+1736(SB),S;Q	S,F;O(F)(G*1),F;I	1(H),S;w	CL,(G)(S*1);r$4,L;B	·_consts+1736(SB),F;Q	L,F;O(F)(G*1),F;A	H,H;w	CL,(G)(H*1);A$2,E
A E,r0+16(FP)
M

TEXT ·Fn18860(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	20(H),L;A(G)(L*1),F;K	F,F;T	a0;P	E,E;X	a2;a0:A	F,L;A(G)(L*1),G;K	G,G;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18858(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn18899(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	12(H),G;B$-4294967292,L;B	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$1,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn1890(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A	G,44a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn3760(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G;A	44a,L;A	E,(G)(L*1)
A	l0+8(FP),L
Q$8,L;A	L,44a;A(L)(G*1),H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn3760(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:B	32(F),F;A	44a,G;A	E,(F)(G*1)
M

TEXT ·Fn18904(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	12(H),G;B$-4294967292,L;B	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$2,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn18907(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	12(H),G;B$-4294967288,L;B	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$2,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn18911(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	16(H),G;A$-1,(E)(G*1);I	12(H),G;A	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$2,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn18919(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	16(H),G;A$-1,(E)(G*1);I	12(H),G;A	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$5,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn18925(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	16(H),G;A$-1,(E)(G*1);I	12(H),G;A	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A$7,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn18938(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	16(H),W;A	W,52a;A(W)(G*1),W;I	20(H),Y;A(Y)(G*1),F;A	W,H;A$9131314,S;A$29,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;A	52a,F;A$0,(E)(F*1)
M

TEXT ·Fn18959(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,G;f	32(E),G;O(G),G;Ag$1,G;AS	a1
A	H,l0+8(FP)
A$1,F;A	F,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18961(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	G,E
A	l0+8(FP),H
X	a1;a0:B	G,E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn18962(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a2
A	l0+8(FP),H
a1:B E,(d);A H,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),F
J	40(F),$0;U	a3;a2:
M
a3:
M

TEXT ·Fn18979(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),Y;I	76(H),R;A(R)(Y*1),R;K	R,R;U	a1;I	108(H),V;B	64(E),Z;D	R,R;A(V)(Y*1),H;t	Z,R;AR	a3;B	56(E),Y;AC$4,R;B(Y)(R*1),V;B	8(Y)(R*1),G;B	Ty12(SB),Y;t	V,Y;T	a2
B	E,m+0(FP)
B(G),Y;N	Y
B	m+0(FP),Y
J	40(Y),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M
a2:B	V,E;B	Y,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn18980(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),W;I	68(H),Y;A(Y)(W*1),Y;K	Y,Y;U	a1;I	108(H),R;B	64(E),V;D	Y,Y;A(R)(W*1),H;t	V,Y;AR	a3;B	56(E),W;AC$4,Y;B(W)(Y*1),R;B	8(W)(Y*1),G;B	Ty13(SB),W;t	R,W;T	a2
B	E,m+0(FP)
B(G),W;N	W
B	m+0(FP),W
J	40(W),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:A$1,E
A E,r0+24(FP)
M
a2:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn18981(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),L;I	84(H),W;A(W)(L*1),W;K	W,W;U	a0;I	108(H),Y;B	64(E),R;D	W,W;A(Y)(L*1),H;t	R,W;AR	a2;B	56(E),L;AC$4,W;B(L)(W*1),Y;B	8(L)(W*1),G;B	Ty14(SB),L;t	Y,L;T	a1
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0
M
a0:
M
a1:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn18988(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B E,(d);N ·gcasmFwdFn17932(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn18993(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$22,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3
A	l1+12(FP),F
K	F,F;U	a2;B	32(G),G;K	E,E;U	a0;A	E,E;A(G)(E*1),E;X	a1;a0:P	E,E;a1:A	F,F;A	E,(G)(F*1);a2:
M
a3:
M

TEXT ·Fn1900(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;I	12(S),G;A(G)(F*1),G;Q$20,G;A(G)(F*1),G;Q$36,G;O(F)(G*1),G;A	S,H;K	G,G;A$1240,G;A$1249,L;n	L,G;A	G,(F)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn1901(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	12(H),G;A(G)(F*1),L;Q$20,L;A(L)(F*1),L;A	L,(F)(G*1);I	36(L),G;O(F)(G*1),G;A	H,H;A	L,L;K	G,G;A$1241,G;A$1250,S;n	S,G;A	G,(F)(H*1);A(L)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn19010(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A	F,H;B E,(d);A H,8a;N ·Fn19066(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;A$1,F;X	a3;a0:B	F,E
A	l1+12(FP),H
A	l2+16(FP),F
A	l3+20(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19068(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:K	E,E;AN	CL;O	CL,F;a3:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn19027(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	4(F),G;A	L,(E)(G*1);A	F,G;A	S,(E)(G*1);A	H,G;A(E)(G*1),H;A	F,(E)(G*1);Q$8,F;A	H,(E)(F*1)
M

TEXT ·Fn19029(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$4,H;P	F,F;A	F,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;A	E,G;A$1,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn1903(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;I	12(S),G;A(G)(F*1),G;Q$20,G;A(G)(F*1),G;Q$36,G;O(F)(G*1),G;A	S,H;K	G,G;A$1241,G;A$1250,L;n	L,G;A	G,(F)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn19031(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),G;A	H,L;A$0,(G)(L*1);A$9131575,F;A$144,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn19034(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;J	G,$255;AG	a0;B	·_consts+1720(SB),H;I(H)(G*8),G;A	G,G;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn19035(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(G)(H*1),H;J	H,$255;AG	a0;B	·_consts+1720(SB),L;I(L)(H*8),H;A	H,H;A	F,(G)(H*1);a0:SETLS	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn19037(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,H;Q(G)(H*1),F;A	F,(G)(H*1);A	S,H;A	F,(G)(H*1);A$1,E
A E,r0+24(FP)
M

TEXT ·Fn1904(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	12(H),G;A(G)(F*1),L;Q$20,L;A(L)(F*1),L;A	L,(F)(G*1);I	36(L),G;O(F)(G*1),G;A	H,H;A	L,L;K	G,G;A$1240,G;A$1249,S;n	S,G;A	G,(F)(H*1);A(L)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn1905(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;A	S,G;A$1251,(F)(G*1);I	12(S),G;A(F)(G*1),G;Q$32,G;z(F)(G*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn19052(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	4(H),F;A(E)(F*1),F;I	8(F),G;A$0,(E)(G*1);Q$20,F;AE$13,(E)(F*1)
M

TEXT ·Fn19062(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(G)(L*1),L;A(L)(G*1),H;A	F,L;A(L)(G*1),L;I(L)(L*2),L;B	·_consts+1744(SB),S;I(S)(L*8),L;A	L,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
A E,r0+16(FP)
M

TEXT ·Fn19063(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),L;Q$4,L;A(L)(G*1),H;A	F,L;A(L)(G*1),L;I(L)(L*2),L;B	·_consts+1752(SB),S;I(S)(L*8),L;A	L,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
A E,r0+16(FP)
M

TEXT ·Fn19066(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19059(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:A	E,44a;A	E,H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn19065(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,40a;B	F,E;A	44a,H;B E,(d);A H,8a;N ·gcasmFwdFn17014(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:A	40a,E;a3:
A E,r0+16(FP)
M

TEXT ·Fn19076(SB),$32-8
C
B m+0(FP),E
c	AL,(E);B E,(d);N ·Fn19029(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:B	32(F),F;B	·_consts+1760(SB),G;A	E,(F)(G*1);B	·_consts+1768(SB),G;K	E,E;AN	AL;O	AL,E;A	E,(F)(G*1)
M

TEXT ·Fn19080(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·Fn19438(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),F;K	E,E;U	a0;I	20(E),G;A$11754,(F)(G*1);K	E,E;a0:U	a1;I	24(E),G;A$11755,(F)(G*1);a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19108(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,S;A	F,L;P	W,W;A	W,Y;A	W,R;A$11769,H;A$9183438,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·Fn19121(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn19109(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
A$9257269,F;A	H,S;P	L,L;A	L,W;A$9844351,Y;A$11770,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn19127(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn19110(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,S;A	F,L;P	W,W;A	W,Y;A	W,R;A$11771,H;A$9257269,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·Fn19121(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn19121(SB),$128-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
A	R,64a;B$0,68a;A	W,R;A	Y,V;A	S,W;A	L,Y;P	S,S;A	F,L;A	S,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 64a,Z;A Z,40a;A 68a,Z;A Z,44a;A 72a,Z;A Z,48a;N ·gcasmFwdFn19120(SB);D 56a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+40(FP)
M
a0:
A E,r0+40(FP)
M

TEXT ·Fn19122(SB),$128-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
A$0,64a;A	R,68a;A	V,72a;A	Y,R;P	V,V;A	W,Y;A	L,W;A	S,L;A	F,S;A	H,F;A	V,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 64a,Z;A Z,40a;A 68a,Z;A Z,44a;A 72a,Z;A Z,48a;N ·gcasmFwdFn19120(SB);D 56a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+40(FP)
M
a0:
A E,r0+40(FP)
M

TEXT ·Fn19125(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
Ag$0,F;AS	a0;A$9133923,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:A$9133923,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn19126(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
Ag$0,F;AS	a0;P	F,F;A	S,L;A$9133923,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·Fn18836(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A$9133923,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn19141(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,S;A	F,L;P	W,W;A	W,Y;A	W,R;A$11785,H;A$9292999,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·Fn19121(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn1915(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a2;K	F,F;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:B	32(E),F;I	8(H),G;O(F)(G*1),F;J	F,$1;AN	CL;O	CL,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19175(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	28(H),L;A(G)(L*1),H;A$9135575,F;A$115,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$24339304,F;B E,(d);A H,8a;A F,12a;N ·Fn17094(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn19206(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$24339304,S;P	L,L;A	L,W;A	L,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn17467(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;A	E,76a;A	E,H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn19203(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	76a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn19208(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn18477(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;B	F,E
A	l0+8(FP),H
A	l1+12(FP),F
A$-1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19189(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn19209(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn18474(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;B	F,E
A	l0+8(FP),H
A	l1+12(FP),F
A	l2+16(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19189(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:A$1,E
A E,r0+24(FP)
M

TEXT ·Fn19216(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	4(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19215(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$8,G;A(G)(F*1),H;B E,(d);A H,8a;N ·Fn19031(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9118368,F;A$323,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn19237(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;A(H)(G*1),H;A	F,F;A(F)(G*1),F;A(F)(G*1),F;J	F,H;BH	CL;Az	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn1924(SB),$56-24
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
c	AL,(E);J	F,$8;Ac	a0;I-1(F),G;A	G,L;r$1,G;AE	L,G;A	G,L;r$2,G;AE	L,G;A	G,L;r$4,G;AE	L,G;A	G,L;r$8,G;AE	L,G;A	G,L;r$16,G;AE	L,G;z	G;X	a1;a0:A$8,G;a1:B	32(E),L;I	8(H),S;B(L)(S*1),L;A	G,F;t	L,F;Ak	a2
B	E,m+0(FP)
B E,(d);A H,8a;B F,16a;N ·gcasmFwdFn1925(SB)
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
M
a3:
M

TEXT ·Fn19250(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;T	a0;P	E,E;X	a2;a0:B	32(E),G;I	4(F),L;A(G)(L*1),L;K	L,L;U	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
I	16(F),L;A(G)(L*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19258(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19259(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,L;A$11854,W;A$11855,Y;A$11856,R;A	F,S;A$5,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn18051(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn19276(SB),$48-12
C
B m+0(FP),E
P	H,H;A$5,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;P	H,H;A	E,F;B	G,E;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn19275(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+8(FP)
M
a1:
A E,r0+8(FP)
M
a2:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn19284(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;Ak	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
A	F,S;P	L,L;A	H,F;A	L,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn19282(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19288(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B E,(d);N ·Fn19276(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a2
A	l1+12(FP),S
K	S,S;AY	a0;P	E,E;X	a3;a0:K	E,E;T	a1;P	E,E;X	a3;a1:A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19267(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a3;a2:P	E,E
A E,r0+16(FP)
M
a3:
A E,r0+16(FP)
M

TEXT ·Fn19290(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
s l2+16(FP),X0
B E,(d);N ·Fn19276(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a2
A	l1+12(FP),S
K	S,S;AY	a0;P	E,E;X	a3;a0:K	E,E;T	a1;P	E,E;X	a3;a1:A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19267(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a3;a2:P	E,E
A E,r0+24(FP)
M
a3:
A E,r0+24(FP)
M

TEXT ·Fn19291(SB),$48-12
C
B m+0(FP),E
B E,(d);N ·Fn19276(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	F,F;X	a3;a0:A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn19268(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+8(FP)
M
a2:J	E,$1;AJ	CL;O	CL,F;a3:A	F,E
A E,r0+8(FP)
M

TEXT ·Fn19294(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	28(H),G;A$0,(F)(G*1);A	H,G;A(F)(G*1),E;A$0,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn19314(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn19355(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:B	32(F),G
A	l0+8(FP),H
I	8(H),L;A(G)(L*1),L;A(G)(L*1),G;A	E,S;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:A$1,E;a3:
A E,r0+16(FP)
M

TEXT ·Fn19324(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);P	H,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn19339(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a3;a0:B	32(G),L
A	l0+8(FP),H
I	8(H),W;A(L)(W*1),W;A(L)(W*1),F;A	E,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18579(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:A$1,E;a3:
A E,r0+24(FP)
M

TEXT ·Fn19375(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	28(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	32(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn19388(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$9328761,F;B E,(d);A H,8a;A F,12a;N ·Fn18628(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	G,E
A	l0+8(FP),H
A$6,F;A$1536,S;A$4105,L;P	W,W
A	l1+12(FP),Y
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn18636(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn19395(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$1024;Au	a1;J	H,$4096;AS	a0;A$3,E
A E,r0+16(FP)
M
a0:J	H,$8192;A$5,E;A$4,F;BI	F,E
A E,r0+16(FP)
M
a1:A$2,E
A E,r0+16(FP)
M

TEXT ·Fn1940(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	24(H),F;f	32(E),F;A(F),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn1941(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I-1(G),E;A	E,(F)
M

TEXT ·Fn19426(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),G;K	G,G;AY	a0;P	L,L;X	a1;a0:A	H,L;A(F)(L*1),L;A(L)(F*1),L;q$1,L;a1:K	L,L;U	a4;K	H,H;U	a3;I	12(H),L;A(L)(F*1),L;B	·_consts+1776(SB),S;A(F)(S*1),S;K	L,L;A$1,W;A$-1,Y;n	Y,W;J	S,L;T	a6;B	·_consts+1784(SB),S;A(S)(F*1),S;J	S,G;Au	a6;K	L,L;A$1,L;n	L,Y;J	S,G;AY	a7;K	G,G;Ar	a2;A	H,H;A(F)(H*1),H;B	·_consts+1792(SB),L;A(L)(F*1),L;I(H)(G*4),H;I-4(H),H;I(L)(G*4),L;I-4(L),L;z	G;X	a9;a2:P	E,E;X	a5;a3:A$1,E;X	a5;a4:P	E,E
A E,r0+16(FP)
M
a5:K	E,E;Az	CL;O	CL,E
A E,r0+16(FP)
M
a6:A	W,E;X	a5;a7:A	Y,W;X	a6;a8:Q$-4,H;Q$-4,L;a9:A	H,S;A(S)(F*1),S;A	L,R;A(R)(F*1),R;J	R,S;Ac	a6;AG	a7;AK	G;J	G,$2;Ak	a8;P	E,E;X	a5

TEXT ·Fn19435(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$28,H;A$9128290,F;A$213,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	8(E),G;A$1,(F)(G*1);I	16(E),G;A$0,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn19438(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$28,H;A$9128290,F;A$213,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	8(E),G;A$1,(F)(G*1);I	16(E),G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19439(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;A$9128290,F;A$478,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9128290,F;A$479,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn1945(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn1942(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	E,S;B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn1943(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;I	16(E),H;B	G,E
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn1915(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:K	E,E;AN	CL;O	CL,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn19463(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	4(H),S;A(L)(S*1),S;K	S,S;T	a1;I	8(H),S;A	H,W;A(W)(L*1),W;Q$32,W;f	L,W;D(W),W;B	64(E),Y;A(S)(L*1),H;t	Y,W;AR	a3;B	56(E),L;AC$4,W;B(L)(W*1),S;B	8(L)(W*1),G;B	Ty6(SB),L;t	S,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:I	32(H),F;A(F)(L*1),E
A E,r0+16(FP)
M
a2:B	S,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn19476(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0
B	E,m+0(FP)
A	F,L;A(L)(G*1),H;A$15,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;U	a3;B	32(G),F;A	E,H;B	G,E;B	F,G;a0:K	H,H;T	a1;P	E,E;X	a2;a1:I	8(H),F;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn19030(SB);D 16a,E;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19481(SB),$32-8
C
B m+0(FP),E
c	AL,(E);B E,(d);N ·Fn19029(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:B	32(F),F;B	·_consts+1800(SB),G;A	E,(F)(G*1);B	·_consts+1808(SB),G;K	E,E;AN	AL;O	AL,E;A	E,(F)(G*1)
M

TEXT ·Fn19508(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;A(H)(G*1),H;A	F,F;A(F)(G*1),F;A(F)(G*1),F;J	F,H;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn1958(SB),$56-12
C
B m+0(FP),E
c	AL,(E);B E,(d);N ·gcasmFwdFn1938(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,44a;B	F,E;A$1,H;A$4,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+8(FP)
M
a1:B	32(G),F;A	E,G;A	44a,H;A	H,(F)(G*1)
A E,r0+8(FP)
M

TEXT ·Fn1959(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn1939(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,44a;B	F,E;A$1,H;A$4,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,40a;B	32(G),F;A	E,L;A	44a,H;A	H,(F)(L*1);B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn1950(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	40a,E
A E,r0+16(FP)
M

TEXT ·Fn1960(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn1939(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,44a;B	F,E;A$1,H;A$4,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,40a;B	32(G),F;A	E,L;A	44a,H;A	H,(F)(L*1);B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn1947(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	40a,E
A E,r0+16(FP)
M

TEXT ·Fn19720(SB),$0-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+1816(SB),G;A(G)(F*1),G;K	G,G;T	a0;A$10,E
A E,r0+8(FP)
M
a0:A	G,G;A(G)(F*1),E;Q$10,E
A E,r0+8(FP)
M

TEXT ·Fn19725(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn19715(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;K	E,E;U	a1;B	32(F),F
A	l0+8(FP),G
I	132(G),H;O(F)(H*1),H;Ag$1,H;Ac	a0;A$-1,E
A E,r0+16(FP)
M
a0:Q$136,G;A(F)(G*1),E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19780(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	F,F;T	a0;P	F,F;A	S,L;A	F,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn19781(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
A	l2+16(FP),L
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn19781(SB);D 24a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn19783(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	F,F;U	a0;A$9289887,F;A	S,L;A$4,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn19781(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A$9294062,F;A	S,L;A$5,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn19781(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn1982(SB),$56-12
C
B m+0(FP),E
c	AL,(E);A$1,H;A$16,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,44a;B	G,E;A$8,H;B E,(d);B H,8a;N ·gcasmFwdFn1910(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+8(FP)
M
a1:B	32(F),F;A	44a,G;I	4(G),H;B$8,(F)(H*1);A	G,H;A	E,(F)(H*1);A	G,E
A E,r0+8(FP)
M

TEXT ·Fn19839(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	56(H),G;A(G)(F*1),G;K	G,G;U	a0;A	G,G;A(G)(F*1),F;K	F,F;A$0,G;AH	F,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn19872(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),E;I	12(H),G;A	W,(E)(G*1);I	8(H),G;A	L,(E)(G*1);I	4(H),G;A	S,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn19874(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$103;AG	a0;B	32(E),F;B	·_consts+1824(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8646597,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn19886(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),L;A(L)(G*1),L;Q$4,L;A(L)(G*1),L;A	F,W;A(W)(G*1),W;A(W)(G*1),W;Q$4,W;A(W)(G*1),W;I	12(L),Y;A(Y)(G*1),S;I	12(W),Y;A(Y)(G*1),Y;A	S,R;j	Y,R;K	R,R;T	a1;K	S,S;T	a0;P	R,R;X	a1;a0:Q$16,L;A(L)(G*1),H;I	16(W),L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37983(SB);D 24a,E;A	E,R;a1:A	R,E
A E,r0+16(FP)
M

TEXT ·Fn19919(SB),$64-12
C
B m+0(FP),E
c	AL,(E);A$156,H;A$9118514,F;A$2914,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	148(E),G;A$0,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn19937(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;A	H,L;A(G)(L*1),H;A$9126223,F;A$90,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9126223,F;A$91,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn19941(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	20(H),G;f	32(E),G;A(G),E;AE	F,E;A	E,H;AE$128,E;K$1920,F;n	E,H;A	H,(G)
M

TEXT ·Fn19947(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2;B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a0;A$-1,F;X	a1;a0:A	G,G;A(G)(F*1),F;a1:K	F,F;A$0,E;AH	F,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn19955(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;K	H,H;T	a0;P	Y,Y;X	a1;a0:I	44(H),Y;A(Y)(G*1),Y;Q$4,Y;A(Y)(G*1),Y;a1:K	Y,Y;U	a3
B	E,m+0(FP)
I	8(Y),R;A(R)(G*1),H;A	Y,Y;A(Y)(G*1),G;P	L,L;A	F,W;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn18001(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a2;P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn19993(SB),$64-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;A	F,Y;A(Y)(G*1),F;Q$4,W;A(W)(G*1),L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn17025(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:K	E,E;A$0,E;A$2,F;AH	F,E
A E,r0+32(FP)
M

TEXT ·Fn20009(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;K	H,H;U	a0;I	12(S),L;A(L)(G*1),L;A	H,H;A	L,(G)(H*1);a0:K	F,F;U	a1;I	16(S),H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);a1:A$1,E
A E,r0+24(FP)
M

TEXT ·Fn20029(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	H,H;U	a0;A	H,G;I	80(S),H;A	H,(E)(G*1);a0:K	F,F;U	a1;A	F,F;I	72(S),G;A	G,(E)(F*1);a1:
M

TEXT ·Fn20039(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,H;A$0,(G)(H*1);I-5(F),H;J	H,$17;AG	a0;B	·_consts+1832(SB),H;I(H)(F*4),F;I-20(F),F;A	F,F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20043(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,H;A$0,(G)(H*1);I-1(F),H;J	H,$21;AG	a0;B	·_consts+1840(SB),H;I(H)(F*4),F;I-4(F),F;A	F,F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20048(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,H;A$0,(G)(H*1);I-1(F),H;J	H,$14;AG	a0;B	·_consts+1848(SB),H;I(H)(F*4),F;I-4(F),F;A	F,F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20069(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	4(H),G;A	G,60a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17981(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l1+12(FP),H
A$9399557,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn18003(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F
A	l0+8(FP),G
A	G,G;A	E,(F)(G*1);A	60a,G;A	E,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn20076(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$44,H;A$9133150,F;A$97,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;U	a2;B	32(G),F
A	l0+8(FP),G
K	G,G;T	a0;P	G,G;X	a1;a0:Q$4,G;A(F)(G*1),G;a1:A	E,H;A	G,(F)(H*1);X	a3;a2:P	E,E;a3:
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20089(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$16,H;A$9133227,F;A$53,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;U	a2;B	32(G),F
A	l0+8(FP),G
K	G,G;T	a0;P	G,G;X	a1;a0:Q$4,G;A(F)(G*1),G;a1:A	E,H;A	G,(F)(H*1);a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20094(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn20067(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9133227,F;A$131,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn20137(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20534(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20138(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn20139(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20537(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20138(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn20215(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	64(H),W;A(W)(G*1),W;I	24(H),Y;A(Y)(G*1),F;y$4,F;A	W,H;A$9134719,S;A$558,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$152,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn20225(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
Q$624,H;B E,(d);A H,8a;N ·Fn20215(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn20533(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$848,F;A$9134324,S;A$327,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn20257(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);J	S,$16;T	a0;B	32(E),G;I	8(F),L;B(L)(G*1),L;I	40(H),W;B	L,(G)(W*1);A	F,F;B(F)(G*1),F;Q$32,H;B	F,(G)(H*1);J	S,$16;a0:AJ	CL;O	CL,E
A E,r0+24(FP)
M

TEXT ·Fn20312(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,48a;A$648,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
A	l0+8(FP),G
I	628(G),L;I	376(G),W;B	48a,Y;A	W,(Y)(L*1);I	624(G),L;j$-128,G;A	G,(Y)(L*1)
M

TEXT ·Fn20375(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20534(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20376(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn20377(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20537(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20376(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn20389(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn20533(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$248,F;A$9135708,S;A$73,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn20400(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn20533(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$704,F;A$9134896,S;A$88,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn20421(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$2;AG	a0;B	32(E),F;B	·_consts+1856(SB),G;I(G)(H*4),G;A	G,G;A(G)(F*1),G;Q$4,G;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn20465(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,48a;A$416,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
A	l0+8(FP),G
I	392(G),L;I	256(G),W;B	48a,Y;A	W,(Y)(L*1);I	388(G),L;j$-128,G;A	G,(Y)(L*1)
M

TEXT ·Fn20468(SB),$112-20
C
B m+0(FP),E
D l0+8(FP),H
A$2,F;A$192,S;A$64,L;A	L,W;A$16,Y;A$24436428,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;B Y,32a;A R,40a;N ·gcasmFwdFn20472(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn20491(SB),$112-20
C
B m+0(FP),E
D l0+8(FP),H
A$2,F;A$128,S;A$64,L;A	L,W;A$16,Y;A$24436380,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;B Y,32a;A R,40a;N ·gcasmFwdFn20472(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn2052(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(F),L;O(G)(L*1),L;J	L,$4;U	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
I-8(H),L;A	L,L;A(G)(L*1),H;A	F,L;B(G)(L*1),F;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn1932(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20523(SB),$112-20
C
B m+0(FP),E
D l0+8(FP),H
A$65538,F;A$192,S;A$64,L;P	W,W;A$18,Y;A$24436560,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;B Y,32a;A R,40a;N ·gcasmFwdFn20472(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn20538(SB),$96-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	8(F),V;A(V)(G*1),V;I	12(F),Z;A(Z)(G*1),G;A	V,F;A	W,Y;A$1,R;A	L,W;A	S,L;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn20535(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn20539(SB),$96-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	8(F),V;A(V)(G*1),V;I	12(F),Z;A(Z)(G*1),G;A	V,F;A	W,Y;P	R,R;A	L,W;A	S,L;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn20535(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn20570(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);P	L,L;A	L,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn20569(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F
A	l2+16(FP),G
A	G,G;A$0,(F)(G*1);a0:AN	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn2059(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(G)(F*1),G;A	G,36a;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·Fn1940(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	36a,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn20597(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	4(H),F;B$0,(E)(F*1);A	H,F;A$16842784,(E)(F*1);I	12(H),F;B$0,(E)(F*1);I	20(H),F;B$0,(E)(F*1);I	28(H),F;A$0,(E)(F*1)
M

TEXT ·Fn20606(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn20607(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;B	32(F),G
A	l0+8(FP),L
Q$8,L;A(G)(L*1),H;B	F,E
A	l1+12(FP),F
A	l2+16(FP),S
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:K	E,E;AN	CL;O	CL,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20627(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$16;AS	a0;P	E,E;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20624(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a1;P	E,E;X	a2;a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A$16,(F)(G*1);A$1,E;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20629(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$92,H;A$9120127,F;A$24,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$92,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20633(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;T	a0;A	S,L;A	F,W;X	a6;a0:
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
B	32(E),G;I	20(H),L;A(L)(G*1),W;I	16(H),Y;A(Y)(G*1),R;I(R)(S*8),V;A	V,(G)(Y*1);A	S,Y;r$29,Y;I	88(H),Z;A	Z,76a;J	R,V;AZ	R10B;O	R10B,R;Q	R,W;Q	Y,W;A	W,(G)(L*1);A(Z)(G*1),L;K	L,L;U	a3;I(S)(L*1),W;AE	S,W;I(H)(L*1),Y;I	24(Y),Y;J	W,$64;Ac	a2;A	L,64a;I-64(L),G;Aq	G;K	G,G;U	a1;A	Y,H;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
B	m+0(FP),E
A	l0+8(FP),H
a1:I	24(H),F;A	F,56a;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn20622(SB)
A	l1+12(FP),G
A	64a,L;j	L,G;A	G,72a
B	m+0(FP),E
B	32(E),G;B	G,80a;A	56a,H;P	F,F;A$68,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	72a,F;Q$64,F
A	l2+16(FP),S
A	64a,G;I(G)(S*1),G;I-64(G),G
B	m+0(FP),E
A	l0+8(FP),H
A	S,L
A	l1+12(FP),W
A	76a,Z;A	G,S;B	80a,G;X	a4;a2:B	G,80a;A	Y,H;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	76a,G
A	l2+16(FP),S
B	80a,L;Q	S,(L)(G*1)
B	m+0(FP),E
A	l0+8(FP),H
A	S,L
A	l1+12(FP),W
X	a6;a3:A	S,L;A	F,W;a4:A	S,Y;r$6,Y;K	Y,Y;U	a5;A	S,68a;A	F,60a;A	Y,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn20622(SB);A	68a,S;A	S,G;q$-64,G
B	m+0(FP),E
B	32(E),L;A	60a,W;I(G)(W*1),F;q$63,S
A	l0+8(FP),H
A	l1+12(FP),W
A	76a,Z;B	L,G
A	l2+16(FP),L
a5:K	S,S;U	a6;A	S,(G)(Z*1);Q$24,H;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
B	m+0(FP),E
A	l0+8(FP),H
A	l2+16(FP),L
A	l1+12(FP),W
a6:Q$92,H;A	W,F;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn20515(SB);D 24a,E;A$1,E
A E,r0+24(FP)
M

TEXT ·Fn20638(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$188,H;A$9120495,F;A$61,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$188,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20644(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-1457(H),F;J	F,$2;AG	a0;B	32(E),F;B	·_consts+1864(SB),G;I(G)(H*4),G;I-5828(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn20681(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$360,H;A$9119672,F;A$73,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a4;K	E,E;U	a2;B	32(G),F
A	l0+8(FP),G
K	G,G;T	a0;P	G,G;X	a1;a0:Q$4,G;A(F)(G*1),G;a1:A	E,H;A	G,(F)(H*1);X	a3;a2:P	E,E;a3:
A E,r0+16(FP)
M
a4:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20694(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$1,H;A$9119767,F;A$52,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F
A	l0+8(FP),G
A	G,G;O(F)(G*1),G;A	E,H;w	DL,(F)(H*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20702(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$96,H;A$9119907,F;A$24,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$96,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2071(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;Q$-80,H;A	H,H;A(H)(G*1),H;A	H,L;A(L)(G*1),L;A	F,F;A	L,(G)(F*1);I	8(H),F;A(F)(G*1),F;A	S,H;A	F,(G)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20721(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$20;AS	a0;P	E,E;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20518(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a1;P	E,E;X	a2;a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A$20,(F)(G*1);A$1,E;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20725(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,48a;Q$20,H;P	F,F;A$76,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),H
I	16(H),G;B	48a,L;A$-1009589776,(L)(G*1);I	8(H),G;B$1167088121787636990,W;B	W,(L)(G*1);A	H,G;B$-1167088121787636991,W;B	W,(L)(G*1)
B	m+0(FP),E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20726(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:K	E,E;AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn20729(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$28;AS	a0;P	E,E;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20710(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a1;P	E,E;X	a2;a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A$28,(F)(G*1);A$1,E;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20738(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$32;AS	a0;P	E,E;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20710(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a1;P	E,E;X	a2;a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A$32,(F)(G*1);A$1,E;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20744(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$24;AS	a0;P	E,E;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20710(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3;K	E,E;T	a1;P	E,E;X	a2;a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A$24,(F)(G*1);A$1,E;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn20750(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$48;AS	a0;P	F,F;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20715(SB);D 16a,E;K	E,E;U	a1
B	m+0(FP),F
B	32(F),F
A	l2+16(FP),G
A	G,G;A$48,(F)(G*1);a1:AN	CL;O	CL,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20759(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$64;AS	a0;P	F,F;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20715(SB);D 16a,E;K	E,E;U	a1
B	m+0(FP),F
B	32(F),F
A	l2+16(FP),G
A	G,G;A$64,(F)(G*1);a1:AN	CL;O	CL,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20765(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$28;AS	a0;P	F,F;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20715(SB);D 16a,E;K	E,E;U	a1
B	m+0(FP),F
B	32(F),F
A	l2+16(FP),G
A	G,G;A$28,(F)(G*1);a1:AN	CL;O	CL,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20771(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,$32;AS	a0;P	F,F;X	a2;a0:
B	E,m+0(FP)
A	S,l2+16(FP)
A	H,G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20715(SB);D 16a,E;K	E,E;U	a1
B	m+0(FP),F
B	32(F),F
A	l2+16(FP),G
A	G,G;A$32,(F)(G*1);a1:AN	CL;O	CL,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn20780(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	G,48a;P	F,F;A$200,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),G
I	396(G),L;B	48a,W;A$0,(W)(L*1);Q$376,G;A$0,(W)(G*1)
M

TEXT ·Fn20851(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$108,H;A$9120264,F;A$18,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$108,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn20854(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20857(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	20(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20859(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	24(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20860(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20861(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	24(H),F;B$0,(E)(F*1);I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$0,(E)(F*1);A	H,F;B$0,(E)(F*1)
M

TEXT ·Fn20865(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	10(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20867(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	14(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20868(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	18(H),G;f	32(E),G;A	F,E;An$16,F;P	E,F;q$-16711936,F;r$8,F;An$24,E;P	E,F;A	F,(G)
M

TEXT ·Fn20870(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	14(F),G;B(E)(G*1),G;I	14(H),L;B	G,(E)(L*1);I	8(F),G;B(G)(E*1),G;I	8(H),L;B	G,(E)(L*1);A	F,F;B(E)(F*1),F;A	H,G;B	F,(E)(G*1)
M

TEXT ·Fn20905(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-1454(H),F;J	F,$2;AG	a0;B	32(E),F;B	·_consts+1872(SB),G;I(G)(H*4),G;I-5816(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn20938(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;U	a1;Ag$0,F;AS	a0;P	E,E
A E,r0+16(FP)
M
a0:r$1,F;q$1,F;A	F,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn20940(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;T	a0;A$1,E
A E,r0+16(FP)
M
a0:K$3,F;AJ	DL;O	DL,E;K$132,F;AN	CL;O	CL,F;q	F,E
A E,r0+16(FP)
M

TEXT ·Fn20954(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;T	a0;A$1,G;X	a2;a0:Ag$0,F;AS	a1;A$1,G;X	a2;a1:Ag$1,F;BV	DL;O	DL,G;K$132,F;AN	CL;O	CL,F;q	F,G;a2:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn2098(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(L)(G*1),L;Q$-8,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1931(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn21039(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$260,H;A$9128616,F;A$47,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21062(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$292,H;A$9124374,F;A$65,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2107(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-8,E;A	E,E;A(E)(G*1),E;Q$32,E;B(G)(E*1),E;Q$8,F;AO	E,E;A$2,E;A$3,H;AP	H,E;A	E,(G)(F*1)
M

TEXT ·Fn21077(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$260,H;A$9128530,F;A$44,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21082(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$44,H;A$9118415,F;A$1131,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	4(E),G;A$1,(F)(G*1);A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21089(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	88(H),G;f	32(E),G;A(G),G;q$61440,G;J	G,$4096;U	a1;K	G,G;U	a0;P	F,F;X	a2;a0:J	F,$6;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:J	F,$912;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn21118(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	76(H),G;f	32(E),G;A(G),G;Ag$12,G;AS	a0;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18177(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18175(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn21169(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	20(H),L;A	L,44a;A(G)(L*1),S;A	S,40a;AE$1,S;A	S,(G)(L*1);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn17700(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;A	44a,G;A	40a,H;A	H,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn2130(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(L)(G*1),L;Q$-8,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1975(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn21389(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;U	a2;K$135,F;U	a0;BK	F;q$1,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M
a2:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn21394(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$32,H;A$9123217,F;A$77,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	4(E),G;A$2,(F)(G*1);A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21468(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;Q$4,F;A(F)(G*1),E;A	E,F;j	H,F;A	H,G;j	E,H;K	E,E;A	F,E;AH	H,F;K	G,G;AH	F,E
A E,r0+16(FP)
M

TEXT ·Fn21494(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$12,H;A$9129375,F;A$56,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G;A$32,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21496(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	8(H),R;A(R)(G*1),R;I	4(H),V;A(V)(G*1),V;A	H,Z;A(Z)(G*1),G;A	R,H;A	S,W;A	L,Y;A	G,S;A	F,L;A	V,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn18345(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn21498(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn18343(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$8,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn18343(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9129375,F;A$152,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn21501(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$12,H;A$9129375,F;A$56,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G;A$56,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21506(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn18402(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$8,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn21863(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A$9129513,F;A$138,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn21524(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),S;A	S,60a;I-16(S),G;A	G,80(E);Q$-4,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn21522(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn21532(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$68,H;A$9130851,F;A$110,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21535(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn21534(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9130851,F;A$123,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn21573(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$28,H;A$9130974,F;A$68,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21591(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$48,H;A$9131056,F;A$146,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2161(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(L)(G*1),L;Q$-8,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1979(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn21610(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$28,H;A$9130730,F;A$71,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21619(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$48,H;A$9130689,F;A$87,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21628(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$40,H;A$9130811,F;A$75,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2163(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:
A	F,l1+12(FP)
I	16(H),L;A(L)(G*1),L;Q$-8,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn1979(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13651(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn21637(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$48,H;A$9130650,F;A$334,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21653(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$28,H;A$9130394,F;A$132,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn21673(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn21672(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9131015,F;A$384,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn21715(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	36(H),G;f	32(E),G;A(G),G;K	G,G;U	a0
A	H,l0+8(FP)
A	G,H;A$32,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:A$9126436,F;A$74,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
M
a1:
M

TEXT ·Fn21741(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;T	a0;P	F,F;X	a2;a0:K	H,H;U	a1;B	32(E),G;I	4(H),L;Q$8,F;A	F,(G)(L*1);K	H,H;a1:AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn21748(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$4;T	a0;B	32(E),F;A	H,G;A(F)(G*1),H;A$0,(F)(G*1);X	a1;a0:P	H,H;a1:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn21758(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K$132,H;AN	CL;O	CL,F;K$3,H;U	a0;AE$2,F;a0:B	32(E),G;B	·_consts+1880(SB),H;I(H)(F*4),F;A	F,F;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn21784(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K$132,H;AN	CL;O	CL,F;K$3,H;U	a0;AE$2,F;a0:B	32(E),G;B	·_consts+1888(SB),H;I(H)(F*4),F;A	F,F;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn21813(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$12;A$0,E;A$9328844,F;AP	F,E;J	H,$11;A$9275818,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn21873(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:Ag$0,F;Ac	a1;A$1,F;X	a2;a1:B	32(E),F;I	8(H),G;A(F)(G*1),F;K	F,F;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn21894(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a3;K$3,F;U	a2;B	32(E),G;I	144(H),L;A(L)(G*1),L;K	L,L;T	a0;P	E,E;X	a4;a0:Ag$0,F;AS	a1;I	148(H),F;A(F)(G*1),F;K	F,F;T	a1;P	E,E;X	a4;a1:A$1,E;X	a4;a2:A$1,E
A E,r0+16(FP)
M
a3:P	E,E;a4:
A E,r0+16(FP)
M

TEXT ·Fn2191(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-80,E;A	E,E;A(E)(G*1),E;Q$8,E;A(E)(G*1),E;Q$8,F;K	E,E;A$3,E;A$2,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn2193(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;T	a2;I	16(H),L;A(L)(G*1),L;I-80(L),W;A	W,W;I-4(L),Y;O(G)(Y*1),Y;A(W)(G*1),H;J	Y,$1;T	a0;I-32(L),W;B(W)(G*1),W;B	·_consts+152(SB),Y;B	W,(G)(Y*1);I-40(L),W;B(W)(G*1),W;B	·_consts+160(SB),Y;B	W,(G)(Y*1);I-48(L),W;B(W)(G*1),W;B	·_consts+168(SB),Y;B	W,(G)(Y*1);I-56(L),W;B(W)(G*1),W;B	·_consts+176(SB),Y;B	W,(G)(Y*1);I-64(L),W;B(W)(G*1),W;B	·_consts+184(SB),Y;B	W,(G)(Y*1);I-72(L),W;B(W)(G*1),W;B	·_consts+192(SB),Y;B	W,(G)(Y*1);I-24(L),W;B(W)(G*1),W;B	·_consts+200(SB),Y;B	W,(G)(Y*1);I-16(L),W;B(W)(G*1),W;B	·_consts+208(SB),Y;B	W,(G)(Y*1);Q$-8,L;A(L)(G*1),L;B	·_consts+216(SB),W;A	L,(G)(W*1);A$1263,G;X	a1;a0:A$1262,G;a1:A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn1991(SB)
B	m+0(FP),G
J	40(G),$0;T	a3
M
a2:B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a4;a3:
M
a4:
M

TEXT ·Fn21955(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;A$9121716,F;A$734,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9121716,F;A$735,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn21980(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	16(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17305(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9121947,F;A$750,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn21981(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$4;U	a0;P	H,H;X	a2;a0:B	32(E),F;A	H,G;A(G)(F*1),H;I	88(H),L;A(L)(F*1),L;K$61440,L;U	a1;P	H,H;X	a2;a1:A$0,(F)(G*1);a2:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn22001(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a3;K$3,F;U	a2;B	32(E),G;I	128(H),L;A(L)(G*1),L;K	L,L;T	a0;P	E,E;X	a4;a0:Ag$0,F;AS	a1;I	140(H),F;A(F)(G*1),F;K	F,F;T	a1;P	E,E;X	a4;a1:A$1,E;X	a4;a2:A$1,E
A E,r0+16(FP)
M
a3:P	E,E;a4:
A E,r0+16(FP)
M

TEXT ·Fn22039(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
Q$296,H;A$64,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9127607,F;A$81,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn22049(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
Q$152,H;A$32,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9127607,F;A$81,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn22063(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn22058(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn20064(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9120084,F;A$84,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn22073(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·Fn18030(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn20064(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9120041,F;A$61,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn2208(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	24(H),F;A$0,(E)(F*1);I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$0,(E)(F*1);A	H,F;B$0,(E)(F*1)
M

TEXT ·Fn22105(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$256,H;A$9120172,F;A$55,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22117(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$144,H;A$9119813,F;A$64,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22139(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(F)(G*1),H;B E,(d);A H,8a;N ·Fn19031(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9130260,F;A$875,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn22144(SB),$112-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$14939,56a;A$14934,L;A$14935,W;A$14936,Y;A$14937,R;A$14938,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;N ·gcasmFwdFn22138(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn22164(SB),$112-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$14960,56a;A$14955,L;A$14956,W;A$14957,Y;A$14958,R;A$14959,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;N ·gcasmFwdFn22138(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn22185(SB),$112-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$14976,56a;A$14971,L;A$14972,W;A$14973,Y;A$14974,R;A$14975,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 56a,Z;A Z,40a;N ·gcasmFwdFn22138(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn22189(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	140(H),G;f	32(E),G;A(G),H;A	H,36a;Q$16,H;A$64,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	36a,H;Q$80,H;A$64,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F
A	l0+8(FP),G
Q$136,G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn22219(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$1,F;X	a2;a0:B	32(E),F;I	40(H),G;A(F)(G*1),G;K	G,G;T	a1;A$1,F;X	a2;a1:A	G,G;A(F)(G*1),F;J	F,$1;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn2222(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn2210(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),F;I	8(E),G;O(G)(F*1),G
A	l0+8(FP),H
D	H,L;Ag$2,G;Ac	a0;I	16(E),G;A(F)(G*1),G;I	12(E),S;A(S)(F*1),S;AE	H,S;I(G)(S*4),H;A	H,H;A(H)(F*1),H;J	H,$-1;T	a7;P	H,H;X	a6;a0:I	20(E),G;A(F)(G*1),G;t	G,L;AR	a1;I	16(E),G;y$4,H;Q(F)(G*1),H;I	8(H),G;O(G)(F*1),G;K	G,G;T	a6;a1:P	E,E;X	a3;a2:P	E,E
A E,r0+16(FP)
M
a3:K	E,E;U	a4;A	E,G;A(G)(F*1),F;X	a5;a4:P	F,F;a5:K	F,F;A$8862912,E;n	F,E
A E,r0+16(FP)
M
a6:A	H,E;X	a3;a7:I(H)(G*1),S;I	16(S),S;A	S,S;B(F)(S*1),S;I(H)(G*1),W;t	S,L;T	a8;I(H)(G*1),S;I	24(S),S;A	S,S;A(F)(S*1),S;K	S,S;U	a9;a8:I(H)(G*1),H;I	12(H),H;A	H,H;A(H)(F*1),H;J	H,$-1;T	a7;P	H,H;X	a6;a9:A	W,E;X	a3

TEXT ·Fn22220(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E)
M

TEXT ·Fn22224(SB),$0-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B	32(E),G;I	20(H),L;A(L)(G*1),L;A	F,F;A	L,(G)(F*1);I	28(H),F;A(F)(G*1),F;J	W,F;BB	F,W;A	W,E
A E,r0+40(FP)
M

TEXT ·Fn22239(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),G;I	16(H),L;O(G)(L*1),L;Ag$0,L;AS	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
I	340(H),L;A(G)(L*1),H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn22248(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	16(H),G;O(F)(G*1),F;Ag$1,F;Ac	a0;A$24507600,E;X	a1;a0:A$24507632,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn22261(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	12(H),G;A(F)(G*1),F;J	F,$32768;T	a0;A$24507712,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn22328(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	12(H),G;A(F)(G*1),F;J	F,$32768;T	a0;A$24509616,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn22397(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),G;I	12(H),L;A(G)(L*1),H;K	H,H;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18463(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn22398(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),G;I	12(H),W;A(G)(W*1),H;K	H,H;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18464(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a3;a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn22423(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	580(H),G;A(F)(G*1),F;J	F,$32768;T	a0;A$24511472,E;X	a1;a0:A$24511616,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn22459(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	16(H),G;O(F)(G*1),F;Ag$1,F;Ac	a0;A$24515008,E;X	a1;a0:A$24515152,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn2247(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-1(H),F;O	CL,F;J	F,$59;AG	a0;B	32(E),G;B	·_consts+224(SB),H;I(H)(F*4),F;A	F,F;A(G)(F*1),F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn22472(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	12(H),G;A(F)(G*1),F;J	F,$32768;T	a0;A$24515344,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn22534(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	164(H),G;A(G)(F*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	G,44a;I	8(H),G;A(G)(F*1),G;Q$16,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17304(SB);D 16a,E;Q$7,E;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn2254(SB),$120-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$1,56a;A$224,W;A$80,Y;A$9299340,R;A$9358969,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;B W,24a;A Y,32a;A R,36a;A V,40a;A 56a,Z;A Z,44a;N ·gcasmFwdFn2255(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn2256(SB),$120-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$0,56a;A$304,W;A$8,Y;A$9301876,R;A$9335473,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;B W,24a;A Y,32a;A R,36a;A V,40a;A 56a,Z;A Z,44a;N ·gcasmFwdFn2255(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn2257(SB),$120-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$0,56a;A$312,W;A$120,Y;A$9248553,R;A$9440851,V;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;B W,24a;A Y,32a;A R,36a;A V,40a;A 56a,Z;A Z,44a;N ·gcasmFwdFn2255(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn22586(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
I	4(H),G;f	32(E),G;J(G),$2;U	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn22590(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn22587(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	8(H),W;A(W)(G*1),W;I	12(H),Y;A(Y)(G*1),F;A	W,H;A$9133288,S;A$31,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
A$9133288,F;A$32,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn22600(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$36,H;A$9128357,F;A$59,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22615(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$4296,H;A$9129197,F;A$43,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$4296,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2262(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A$0,(F)(G*1);I	4(H),G;B$0,(F)(G*1);A	H,G;B	G,32a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:B	32(F),E;B	32a,F;A$0,(E)(F*1)
M

TEXT ·Fn22634(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$264,H;A$9134741,F;A$44,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$264,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22674(SB),$112-20
C
B m+0(FP),E
D l0+8(FP),H
A$2,F;A$192,S;A$64,L;A	L,W;A$16,Y;A$24532984,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;B Y,32a;A R,40a;N ·gcasmFwdFn20472(SB);D 48a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn22676(SB),$24-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;A(G)(L*1),L;I	4(F),S;A(S)(G*1),S;A	S,W;r$4,S;P	L,S;q$252645135,S;A	S,Y;y$4,S;P	W,S;A	S,W;y$18,S;P	W,S;q$-859045888,S;A	S,R;r$18,S;AE	R,S;P	S,W;P	L,Y;A	Y,L;y$18,Y;P	L,Y;q$-859045888,Y;A	Y,S;r$18,Y;AE	S,Y;P	Y,L;A	W,S;r$1,W;P	L,W;q$1431655765,W;P	W,L;Q	W,W;P	W,S;A	L,W;r$8,L;P	S,L;q$16711935,L;P	L,S;y$8,L;P	W,L;A	S,W;r$1,S;P	L,S;q$1431655765,S;P	S,L;Q	S,S;P	S,W;A	L,S;r$4,L;q$251658240,L;A	W,Y;q$65280,W;AE	L,W;A	Y,L;y$16,Y;q$16711680,Y;AE	W,Y;r$16,L;O	SIB,L;I	128(H),W;AE	Y,L;P	E,E;X	a1;a0:q$268435455,g;z	E;Q$8,W;A	R,F
A	l0+8(FP),H
B	V,S;A	g,L;a1:D	E,Y;A	F,R;B	Y,F;A$1,V;y	F,V;K$33027,V;U	a2;A$1,F;X	a3;a2:A$2,F;a3:D	F,F;A	L,Y;r	F,L;A	L,Z;r$7,L;q$3,L;A	Z,g;r$8,Z;q$60,Z;AE	L,Z;B	·_consts+1896(SB),L;I(L)(Z*4),L;A	L,L;A	g,Z;q$63,g;B	·_consts+1904(SB),k;I(k)(g*4),g;A	g,g;A	Z,k;r$13,Z;q$252,Z;B	·_consts+1912(SB),H;Q	Z,H;A(L)(G*1),L;A(g)(G*1),Z;A(H)(G*1),H;K$33027,V;U	a4;A$27,V;X	a5;a4:A$26,V;a5:B	F,8a;D	k,g;D	V,V;B	V,F;y	F,Y;D	Y,Y;Av	g,Y;r$21,k;q$15,k;B	Y,g;r$22,Y;q$48,Y;AE	k,Y;B	·_consts+1920(SB),k;I(k)(Y*4),Y;A	Y,Y;AE	L,Z;AE	Z,H;AE(G)(Y*1),H;A	S,L;q$268435455,S;B	8a,F;r	F,S;A	S,4a;A	S,Y;r$6,S;q$3,S;A	Y,Z;r$7,Y;q$60,Y;AE	S,Y;B	·_consts+1928(SB),S;I(S)(Y*4),S;A	S,S;A	Z,Y;q$63,Z;B	·_consts+1936(SB),k;I(k)(Z*4),Z;A	Z,Z;A(Z)(G*1),Z;A	Y,k;r$13,Y;q$15,Y;A	k,F;r$14,k;q$48,k;AE	Y,k;B	·_consts+1944(SB),Y;I(Y)(k*4),Y;A	Y,Y;D	F,k;B	V,F;y	F,L;D	L,L;Av	k,L;B	L,V;r$20,L;q$224,L;A	4a,k;A	k,F;r$20,k;q$1,k;r$21,F;q$6,F;AE	k,F;y$2,F;AE	F,L;B	·_consts+1952(SB),k;Q	k,L;AE(G)(S*1),Z;AE(G)(Y*1),Z;AE(G)(L*1),Z;A	W,L;A	H,S;y$16,H;l	Z,Y;y$2,Y;I	4(W),k;A	k,k;A	S,F;q$67043328,S;r$16,Z;AE	S,Z;y$6,Z;r$26,F;AE	Z,F;An$2,H;AE	Y,H;A	H,(G)(L*1);A	F,(G)(k*1);J	E,$15;T	a0;I	8(R),F;B(F)(G*1),F
A	l0+8(FP),H
I	256(H),L;B	F,(G)(L*1);I	16(R),F;B(F)(G*1),F;Q$384,H;B	F,(G)(H*1);A$1,E
A E,r0+24(FP)
M

TEXT ·Fn22680(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$344,H;A$9134575,F;A$42,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$344,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22699(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$392,H;A$9135405,F;A$52,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$392,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22700(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20534(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn22701(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22702(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20537(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn22701(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22724(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$392,H;A$9135004,F;A$45,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$392,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22725(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20534(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20531(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22726(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20537(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn20531(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22732(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a1
B	E,m+0(FP)
A$680,F;A$9134790,S;A$82,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18843(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22733(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20534(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn22734(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22735(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn20537(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l5+28(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn22734(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn22750(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$256,H;A$9132774,F;A$41,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$256,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22772(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$92,H;A$9120219,F;A$24,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$92,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22790(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
A$168,H;A$9119723,F;A$24,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,60a;A	E,H
A	l0+8(FP),F
A$168,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	60a,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn22794(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$40,H;A$9135620,F;A$110,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F;A	E,G
A	l0+8(FP),H
A	H,(F)(G*1);X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2290(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	44(H),G;O(F)(G*1),G;Ag$0,G;Ac	a0;P	E,E
A E,r0+16(FP)
M
a0:I	16(H),G;A(F)(G*1),E
A E,r0+16(FP)
M
a1:A$8761856,E
A E,r0+16(FP)
M

TEXT ·Fn2291(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	44(H),G;O(F)(G*1),G;Ag$0,G;Ac	a0;P	E,E
A E,r0+16(FP)
M
a0:I	36(H),G;A(F)(G*1),E
A E,r0+16(FP)
M
a1:A$28,E
A E,r0+16(FP)
M

TEXT ·Fn22916(SB),$40-24
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;I	17(H),L;O(G)(L*1),L;K$144,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	F,l1+16(FP)
B E,(d);A H,8a;N ·gcasmFwdFn22918(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),G
B	l1+16(FP),F
A	l0+8(FP),H
a0:I	16(H),E;Ad$4,(G)(E*1);A	H,E;B	F,(G)(E*1)
M
a1:
M

TEXT ·Fn22996(SB),$80-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	20(H),Y;A$1,(G)(Y*1);A	H,Y;A(G)(Y*1),H;A$8812240,F;P	S,S;A$1,L;A$-1,W;B E,(d);A H,8a;A F,12a;B S,16a;A L,24a;A W,28a;N ·gcasmFwdFn22917(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn22998(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),H;I	17(H),G;O(F)(G*1),G;K$144,G;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn22918(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;Ad$1,(F)(E*1)
M

TEXT ·Fn23011(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	8(H),L;A(L)(G*1),L;I	16(L),S;f	G,S;v(S),S;K	S,S;Au	a1
B	E,m+0(FP)
A$24,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn23012(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:I	8(L),F;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn23015(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	120(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:I	144(H),G;l(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn23069(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	16(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:A	H,G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn23100(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);J	L,F;A	L,G;AH	F,L;K	L,L;U	a0;B	32(E),H;X	a3;a0:P	E,E;a1:j	G,F;K	E,E;n	E,F;A	F,E
A E,r0+32(FP)
M
a2:AK	L;z	S;z	W;a3:A	S,Y;O(Y)(H*1),Y;A	W,R;O(R)(H*1),R;J	R,Y;T	a4;J	L,$1;T	a2;P	E,E;X	a1;a4:j	R,Y;A	Y,E;X	a1

TEXT ·Fn23140(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	36(H),L;A(G)(L*1),L;A(L)(G*1),L;Q$12,L;A(L)(G*1),H;A	H,44a;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn14285(SB);D 16a,E;K	E,E;U	a0
B	m+0(FP),E
A	44a,H;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn14286(SB);D 16a,E;a0:
M

TEXT ·Fn23144(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,60a;Q$-16,G;A	G,L;f	32(E),L;A	G,80(E);A	S,(L);A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn14064(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
M

TEXT ·Fn23158(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;Q$4,H;A(G)(H*1),H;B(G)(H*1),L;t	L,F;Au	a0;B	F,(G)(H*1);P	E,E;X	a1;a0:A$11,E;a1:
A E,r0+24(FP)
M

TEXT ·Fn23202(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	4(F),G;A	G,G;O(E)(G*1),G;AB	DL,H;K	H,H;Au	a0;A	S,F;B	G,(E)(F*1);A$1,F;X	a8;a0:I	5(F),L;f	E,L;AB(L),L;K	L,L;Au	a1;A	S,F;A	L,G;O	DL,G;A	H,H;q$127,H;AC$7,H;Av	G,H;B	H,(E)(F*1);A$2,F;X	a8;a1:I	6(F),H;f	E,H;AB(H),H;A	H,W;q$127,H;y$14,G;AE	H,G;O	SIB,H;q$2080895,G;K	W,W;Au	a2;A	S,F;y$7,H;q$16256,H;AE	G,H;A	H,G;B	G,(E)(F*1);A$3,F;X	a8;a2:I	7(F),L;f	E,L;AB(L),L;A	L,W;q$127,L;y$14,H;AE	L,H;q$2080895,H;K	W,W;Au	a3;A	S,F;y$7,G;AE	G,H;A	H,G;B	G,(E)(F*1);A$4,F;X	a8;a3:I	8(F),L;O(E)(L*1),L;A	G,W;y$14,G;AB	SIB,Y;AE	G,L;K	Y,Y;Au	a4;A	S,F;y$7,H;AE	H,L;r$18,W;AC$32,W;A	L,G;Av	G,W;B	W,(E)(F*1);A$5,F;X	a8;a4:I	9(F),G;f	E,G;AB(G),G;O	DL,R;A	H,V;y$14,H;y$7,W;AE	H,R;AE	W,V;K	G,G;Au	a5;A	S,F;y$7,L;q$266354560,L;AE	R,L;r$18,V;AC$32,V;A	L,G;Av	G,V;B	V,(E)(F*1);A$6,F;X	a8;a5:I	10(F),G;f	E,G;AB(G),G;O	DL,H;y$14,L;AE	L,H;K	G,G;Au	a6;A	S,F;q$-266354561,H;y$7,R;q$266354560,R;AE	R,H;r$11,V;AC$32,V;A	H,G;Av	G,V;B	V,(E)(F*1);A$7,F;X	a8;a6:I	11(F),G;f	E,G;AB(G),G;O	DL,L;y$14,R;AE	R,L;q$2080895,H;K	G,G;Au	a7;A	S,F;q$-266354561,L;y$7,H;AE	H,L;r$4,V;AC$32,V;A	L,G;Av	G,V;B	V,(E)(F*1);A$8,F;X	a8;a7:Q$12,F;O(E)(F*1),F;A	S,G;y$8,L;q$532709120,L;y$15,H;AE	H,F;AE	F,L;r$3,Y;q$15,Y;y$4,V;AE	Y,V;A	L,F;A	V,H;AC$32,H;Av	F,H;B	H,(E)(G*1);A$9,F;a8:I	16(S),G;Ad$0,(E)(G*1);I	8(S),G;B$0,(E)(G*1);Q$4,F;I	18(S),G;Ad	F,(E)(G*1)
M

TEXT ·Fn2322(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,E;An$16,E;P	H,E;q$-16711936,E;r$8,E;An$24,H;P	H,E
A E,r0+16(FP)
M

TEXT ·Fn23244(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	17(H),G;O(F)(G*1),G;K$144,G;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn22918(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F
A	l0+8(FP),H
a0:I	16(H),E;Ad$4,(F)(E*1)
M
a1:
M

TEXT ·Fn23254(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;A(F)(E*1),F;Q$212,F;A(F)(E*1),G;I	4(H),L;A	G,(E)(L*1);A	H,(E)(F*1)
M

TEXT ·Fn2341(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;K	F,F;U	a0;Q$20,F;X	a3;a0:A$128,E;a1:B	·_consts+232(SB),F;B	E,(G)(F*1);P	E,E
A E,r0+32(FP)
M
a2:A	H,F;a3:I	1(F),H;A	F,L;f	G,L;AB(L),L;O	SIB,S;J	S,$32;T	a4;A	H,F;X	a3;a4:I-14(L),W;J	W,$-6;AG	a2;J	S,$43;T	a5;A$1,E;X	a6;a5:J	S,$45;T	a7;P	E,E;a6:A	H,S;f	G,S;AB(S),L;X	a8;a7:A$1,E;A	F,H;a8:I-48(L),F;J	F,$9;AG	a9;z	H;P	L,L;X	ac;a9:P	F,F;aa:A	F,H;Aq	F;K	E,E;n	F,H;D	H,E;X	a1;ab:z	H;ac:Q	L,L;I(L)(L*4),L;j	F,L;A	H,F;f	G,F;AB(F),F;Q$-48,F;J	F,$10;Ac	ab;A	L,F;X	aa

TEXT ·Fn23431(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;K	F,F;U	a0
A	F,l1+12(FP)
I	56(F),L;A	S,(G)(L*1);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn23432(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
A	l1+12(FP),E
A E,r0+24(FP)
M
a0:A	H,L;A(G)(L*1),H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn23325(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn23683(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	24(H),G;A(E)(G*1),G;Q$8,G;B(E)(G*1),H;AO	H,H;U	a0;Q$24,F;A(E)(F*1),F;f	E,F;D(F),F;Am	F,H;B	H,(E)(G*1);a0:
M

TEXT ·Fn23690(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,L;O(L)(G*1),L;J	L,$169;T	a0;Q$2,F;O(F)(G*1),L;Q$24,H;O(H)(G*1),H;Q	L,H;w	BL,(G)(F*1);a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2370(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn2410(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn23708(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,L;O(L)(G*1),L;J	L,$172;U	a0;P	E,E;X	a2;a0:Q$6,F;O(F)(G*1),F;Ag$4,F;AS	a1;P	E,E;X	a2;a1:I	20(H),F;Ad$0,(G)(F*1);A$2,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn23735(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$7,F;O(G)(F*1),F;Ag$5,F;AS	a0;I	20(H),F;Ad$0,(G)(F*1);A$2,E;X	a1;a0:A$1,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn23855(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	6(F),G;f	32(E),G;l(G),G;K$1056,G;U	a0;A$1,E;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn23699(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn23972(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,G;f	32(E),G;A(G),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn23002(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
A	F,F;A(E)(F*1),F;I	19(F),G;w$73,(E)(G*1);Q$16,F;l(E)(F*1),G;AE$2048,G;Ad	G,(E)(F*1)
M

TEXT ·Fn24036(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A	G,44a;A(G)(F*1),G;Q$160,G;I	8(H),L;A	L,(F)(G*1);B E,(d);A H,8a;N ·gcasmFwdFn24012(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;A	44a,G;A(F)(G*1),G;Q$160,G;A$0,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn24037(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	20(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn24038(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l0+8(FP),G
Q$12,G;A(F)(G*1),G;Q$120,G;A$0,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn24042(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn24012(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;B	32(F),F
A	l0+8(FP),G
Q$32,G
A	l1+12(FP),H
z	H;A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24158(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
c	AL,(E);Ag$0,F;Ac	a0;B	32(E),F;A	H,G;z(F)(G*1);a0:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn24244(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	24(H),G;w$0,(F)(G*1);I	72(H),G;A(F)(G*1),H;A$0,(F)(G*1);B E,(d);A H,8a;N ·gcasmFwdFn23062(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24272(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;B$0,(E)(F*1);I	8(H),F;A$0,(E)(F*1);I	12(H),F;A$640,(E)(F*1);I	4(H),F;A$16384,(E)(F*1)
M

TEXT ·Fn24279(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a0;A$1,E
A E,r0+16(FP)
M
a0:I	8(G),H;A(H)(F*1),H;Q$12,G;A(F)(G*1),F;J	F,H;SETLS	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn24312(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),R;K	H,H;U	a1;A	H,V;A(R)(V*1),V;Q$32,V;f	V,R;D(R),R;B	64(E),V;t	V,R;AR	a3;B	56(E),V;AC$4,R;B(V)(R*1),Z;B	8(V)(R*1),G;B	Ty15(SB),R;t	Z,R;T	a2
B	E,m+0(FP)
B(G),R;A	W,Y;P	W,W;N	R
B	m+0(FP),R
J	40(R),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:A	W,F;A$0,(R)(F*1);A$55,E
A E,r0+32(FP)
M
a2:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn2433(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn2713(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn24373(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),L;X	a2;a0:
M
a1:B	32(E),S;A	L,H;B	S,L;a2:I	28(H),S;A(L)(S*1),S;B	·_consts+1960(SB),W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a5;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a4;A	S,28a;B(G),F;N	F
B	m+0(FP),E
J	40(E),$0;T	a3;A	28a,L;K	L,L;T	a1;X	a0;a3:
M
a4:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn24376(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	80(E),G;I-32(G),L;A	L,80(E);A	L,S;w$0,(F)(S*1);A	H,W;O(F)(W*1),W;K	W,W;U	a0;z	H;P	Y,Y;P	R,R;P	V,V;X	a3;a0:P	F,F;a1:A	G,80(E);K	F,F;Az	CL;O	CL,E
A E,r0+16(FP)
M
a2:z	H;A	W,Z;A	V,W;A	Z,V;a3:I-48(W),Z;O	R12B,Z;J	Z,$9;AG	a5;O	R11B,V;K	V,V;AJ	R12B;O	R12B,Z;K	R,R;AN	R13B;O	R13B,g;K	Z,g;T	a9;Q	V,V;I(V)(V*4),V;O	R8B,W;I(V)(W*1),W;I-48(W),W;J	W,$255;AG	a8;A	L,V;w	R8B,(F)(V*1);K	R,R;U	a4;A$1,R;X	a6;a4:J	Y,$3;AY	a7;z	Y;A$1,R;X	a6;a5:O	R8B,W;J	W,$46;T	ae;K	R,R;U	ad;J	Y,$4;U	ac;I	1(L),R;w$0,(F)(R*1);z	L;P	R,R;P	W,W;a6:A	H,V;O(F)(V*1),V;K	V,V;T	a2;X	aa;a7:P	F,F;X	a1;a8:P	F,F;X	a1;a9:P	F,F;X	a1;aa:J	Y,$4;Ak	ab;P	F,F;X	a1;ab:I-4(G),H;A(F)(S*1),L;A	H,H;A	L,(F)(H*1);A$1,F;X	a1;ac:P	F,F;X	a1;ad:P	F,F;X	a1;ae:P	F,F;X	a1

TEXT ·Fn24408(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	20(H),G;A(F)(G*1),F;I	340(F),G;K	F,F;A$0,E;n	G,E
A E,r0+16(FP)
M

TEXT ·Fn24439(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn24438(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),L;f	·_consts+1960(SB),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),H;t	W,H;T	a2;B(G),F
A	l0+8(FP),H
As$-16;N	F;As$16
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn24488(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	288(H),F;A(E)(F*1),F;K	F,F;U	a0;A	F,F;w$0,(E)(F*1);a0:I	2164(H),F;q$-17,(E)(F*1)
M

TEXT ·Fn24493(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$15;AG	a0;B	32(E),F;B	·_consts+1976(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$9335841,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn24505(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(G)(L*1),L;J	L,F;AR	a0;A	H,H;A(H)(G*1),H;I(H)(F*4),F;A	F,F;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn24510(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;T	a0;P	F,F;A	F,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn24509(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+16(FP)
M
a0:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn24509(SB);D 24a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn24514(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-8(H),F;J	F,$24;AG	a0;B	32(E),F;B	·_consts+1984(SB),G;I(G)(H*4),G;I-32(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$9844351,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn24528(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,G;q$15,F;B	·_consts+1992(SB),L;Q	L,F;O(F)(E*1),F;I	1(H),L;w	CL,(E)(L*1);r$4,G;B	·_consts+1992(SB),F;Q	G,F;O(F)(E*1),F;A	H,G;w	CL,(E)(G*1)
M

TEXT ·Fn24539(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	L,F;T	a1;K	F,F;U	a0;B	32(E),G;X	a4;a0:P	E,E;X	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:K	E,E;T	a1;A$1,E
A E,r0+24(FP)
M
a3:AK	F;z	H;z	S;a4:A	H,L;O(L)(G*1),L;A	S,W;O(W)(G*1),W;J	W,L;T	a5;J	F,$1;T	a3;P	E,E;X	a2;a5:j	W,L;A	L,E;X	a2

TEXT ·Fn24542(SB),$32-12
C
B m+0(FP),E
B	32(E),L;f	·_consts+2000(SB),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty10(SB),H;t	W,H;T	a2
B	E,m+0(FP)
B(G),L;A$1,H;A$24,F;N	L
B	m+0(FP),L
J	40(L),$0;T	a1;K	E,E;U	a0;B	32(L),F;I	8(E),G;A$0,(F)(G*1);I	12(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1);a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn24564(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	·_consts+2008(SB),G;Q	F,G;f	32(E),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
B E,(d);A H,8a;N ·gcasmFwdFn25769(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;B	·_consts+2008(SB),F
A	l1+12(FP),G
Q	G,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn24569(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	2105(H),F;f	32(E),F;O(F),F;J	F,$4;A$0,E;A$4,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn2463(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$4,(G)(E*1);A	F,E;B$495,(G)(E*1)
M

TEXT ·Fn24680(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	G,48a;P	F,F;A$368,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),G
I	72(G),L;B	48a,W;B$0,(W)(L*1);I	360(G),L;A$1,(W)(L*1);Q$80,G;B$0,(W)(G*1)
M

TEXT ·Fn24712(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$8,F;A(G)(F*1),F;I	32(F),H;B$0,(G)(H*1);I	24(F),H;B$-1,(G)(H*1);I	44(F),H;I	60(F),L;A$0,(G)(L*1);I	52(F),L;B$0,(G)(L*1);A	H,H;B$0,(G)(H*1);I	68(F),H;A$1024,(G)(H*1);I	72(F),H;A$2,(G)(H*1);Q$64,F;A$1,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24720(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$8,F;A(F)(G*1),F;Q$16,F;A(F)(G*1),F;K	F,F;T	a0;P	E,E
A E,r0+16(FP)
M
a0:Q$360,F;A(G)(F*1),F;J	F,$268435457;AJ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn24729(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;A	G,44a;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	F,(G);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn24728(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	44a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn24732(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
Q$96,H;B E,(d);A H,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),L;f	·_consts+1960(SB),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),H;t	W,H;T	a2;B(G),F
A	l0+8(FP),H
As$-16;N	F;As$16
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn24745(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	20(H),F;A(F)(E*1),F;K	F,F;U	a0;I	4(H),G;A(G)(E*1),G;J	G,$-1;U	a0;A	G,H;r$6,G;I	52(F),L;A(L)(E*1),L;J	L,G;AR	a0;I	48(F),L;A	L,L;A(L)(E*1),L;I(L)(G*8),L;A	L,L;B(E)(L*1),S;Q$56,F;A	H,H;BTSQ	H,S;B	S,(E)(L*1);A(F)(E*1),H;J	H,G;AR	a0;A	G,(E)(F*1);a0:
M

TEXT ·Fn24772(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),G;I	20(H),L;A(G)(L*1),L;K	L,L;U	a0;Q$280,L;A(G)(L*1),G;K	G,G;U	a0
B	E,m+0(FP)
A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn24785(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn24789(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	12(H),F;A$131072,(E)(F*1);I	8(H),F;A$0,(E)(F*1);A	H,F;B$0,(E)(F*1);I	16(H),F;A$0,(E)(F*1);I	20(H),F;O(E)(F*1),G;q$254,G;w	DL,(E)(F*1)
M

TEXT ·Fn24809(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	1232(H),F;B$0,(E)(F*1);I	1128(H),F;B$0,(E)(F*1);I	1564(H),F;O(E)(F*1),G;q$249,G;w	DL,(E)(F*1)
M

TEXT ·Fn24810(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;T	a0;B	32(E),E;I	1584(H),F;B$0,(E)(F*1);I	1560(H),F;A$0,(E)(F*1);I	1592(H),F;B$0,(E)(F*1);a0:
M

TEXT ·Fn24813(SB),$128-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a6;B	32(E),G;I	1240(H),L;I	1328(H),S;A	F,F;f	F,(G)(L*1);A	80(E),L;I-16(L),W;A	W,80(E);O(G)(S*1),S;Ag$0,S;Ac	a5;I	1272(H),S;B(S)(G*1),G;AO	G,G;U	a5
B	E,m+0(FP)
A	H,l0+8(FP)
B	F,64a;A	L,52a;A	W,48a;A	S,60a;A	W,H;B E,(d);A H,8a;N ·gcasmFwdFn25425(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),G
I	1312(G),L;B(L)(F*1),L;A	48a,H;A	H,S;B	S,104a;B(S)(F*1),W;t	W,L;T	a0;I	1320(G),L;A(F)(L*1),L;A	52a,W;I-8(W),Y;A(F)(Y*1),Y;J	Y,L;U	a4;a0:I	1312(G),F;A	F,44a;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25427(SB);B 16a,E
B	m+0(FP),G
B	32(G),L;AO	E,E;Ak	a1;B	G,E
A	l0+8(FP),G
A	52a,W;B	L,F;X	a4;a1:
A	l0+8(FP),F
I	1304(F),S;B(S)(L*1),W;f	W,E;I	1288(F),W;B(W)(L*1),H;t	H,E;Ar	a2;B	G,E;A	F,G;A	52a,W;B	L,F;X	a4;a2:B	L,112a;A	S,56a;B	E,96a;B	H,88a;A	52a,G;Q$-8,G;B(G)(L*1),G;Q$1320,F;B	G,(L)(F*1);B	104a,F;B(F)(L*1),F;A	44a,G;A	G,G;B	F,(L)(G*1);B E,(d);B H,8a;N Hp395(SB);B 16a,E;B	E,80a;B	88a,F;Af	E,F;B	96a,G;Am	F,G;A	56a,F;B	112a,L;B	G,(L)(F*1);A	60a,F;B(F)(L*1),F;B	F,72a;B	E,H;B$9223372036854775807,E;B E,(d);B H,8a;N Hp395(SB);B 16a,E;B	72a,F;B	80a,G;Af	F,G
A	l0+8(FP),L
I	1296(L),S;B	112a,W;B(S)(W*1),Y;t	E,F;B$9223372036854775807,F;BM	F,G;AF(G)(Y*1),F;AO	Y,Y;BH	R9B;O	R9B,Y;t	G,F;Az	DL;O	DL,G;P	G,Y;K	Y,Y;U	a3;BG$63,F;BTCQ$63,F;a3:I	1280(L),E;B(E)(W*1),E;t	F,E;B	E,G;BM	F,E;AO	G,G;CMOVQEQ	F,E;B	E,(W)(S*1)
B	m+0(FP),E
A	L,G;A	52a,W;B	112a,F;a4:Q$1296,G;B(F)(G*1),H;B	64a,L;B	L,S;BTSQ$63,L;B	H,Y;Am	S,H;t	Y,L;B$-9223372036854775808,L;CMOVQLE	L,H;B	H,(F)(G*1);A	W,L;a5:A	L,80(E);a6:
M

TEXT ·Fn24814(SB),$128-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a6;B	32(E),G;I	1136(H),L;I	1224(H),S;A	F,F;f	F,(G)(L*1);A	80(E),L;I-16(L),W;A	W,80(E);O(G)(S*1),S;Ag$0,S;Ac	a5;I	1168(H),S;B(S)(G*1),G;AO	G,G;U	a5
B	E,m+0(FP)
A	H,l0+8(FP)
B	F,64a;A	L,52a;A	W,48a;A	S,60a;A	W,H;B E,(d);A H,8a;N ·gcasmFwdFn25425(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),G
I	1208(G),L;B(L)(F*1),L;A	48a,H;A	H,S;B	S,104a;B(S)(F*1),W;t	W,L;T	a0;I	1216(G),L;A(F)(L*1),L;A	52a,W;I-8(W),Y;A(F)(Y*1),Y;J	Y,L;U	a4;a0:I	1208(G),F;A	F,44a;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25427(SB);B 16a,E
B	m+0(FP),G
B	32(G),L;AO	E,E;Ak	a1;B	G,E
A	l0+8(FP),G
A	52a,W;B	L,F;X	a4;a1:
A	l0+8(FP),F
I	1200(F),S;B(S)(L*1),W;f	W,E;I	1184(F),W;B(W)(L*1),H;t	H,E;Ar	a2;B	G,E;A	F,G;A	52a,W;B	L,F;X	a4;a2:B	L,112a;A	S,56a;B	E,96a;B	H,88a;A	52a,G;Q$-8,G;B(G)(L*1),G;Q$1216,F;B	G,(L)(F*1);B	104a,F;B(F)(L*1),F;A	44a,G;A	G,G;B	F,(L)(G*1);B E,(d);B H,8a;N Hp395(SB);B 16a,E;B	E,80a;B	88a,F;Af	E,F;B	96a,G;Am	F,G;A	56a,F;B	112a,L;B	G,(L)(F*1);A	60a,F;B(F)(L*1),F;B	F,72a;B	E,H;B$9223372036854775807,E;B E,(d);B H,8a;N Hp395(SB);B 16a,E;B	72a,F;B	80a,G;Af	F,G
A	l0+8(FP),L
I	1192(L),S;B	112a,W;B(S)(W*1),Y;t	E,F;B$9223372036854775807,F;BM	F,G;AF(G)(Y*1),F;AO	Y,Y;BH	R9B;O	R9B,Y;t	G,F;Az	DL;O	DL,G;P	G,Y;K	Y,Y;U	a3;BG$63,F;BTCQ$63,F;a3:I	1176(L),E;B(E)(W*1),E;t	F,E;B	E,G;BM	F,E;AO	G,G;CMOVQEQ	F,E;B	E,(W)(S*1)
B	m+0(FP),E
A	L,G;A	52a,W;B	112a,F;a4:Q$1192,G;B(F)(G*1),H;B	64a,L;B	L,S;BTSQ$63,L;B	H,Y;Am	S,H;t	Y,L;B$-9223372036854775808,L;CMOVQLE	L,H;B	H,(F)(G*1);A	W,L;a5:A	L,80(E);a6:
M

TEXT ·Fn24835(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	16(H),Y;A(Y)(G*1),Y;Q$216,Y;A(Y)(G*1),Y;I	8(F),R;A(G)(R*1),G;K	G,G;A$1,L;A$2,G;n	G,L;A	S,F;A	Y,S;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn24996(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn24838(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
I	80(H),F;f	32(E),F;O(F),F;Ag$0,F;AS	a2
B	E,m+0(FP)
A	H,l0+8(FP)
Q$32,H;B E,(d);A H,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$48,H;B E,(d);A H,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),E
J	40(E),$0;U	a1;a0:
M
a1:
A	l0+8(FP),H
P	F,F;A$88,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);a2:
M

TEXT ·Fn24839(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(G)(F*1),G;K	G,G;U	a0;P	F,F;X	a1;a0:I	52(H),G;A(F)(G*1),G;Q$68,H;A(H)(F*1),F;J	F,G;Aa	CL;O	CL,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn2484(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),H;A	H,44a;I-16(H),G;I-1(H),L;f	32(E),L;A	G,80(E);w	CL,(L);AK	H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	44a,E;A	E,80(G)
M

TEXT ·Fn24859(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746198,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F
A	l1+12(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn24835(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24884(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$16,F;A(G)(F*1),F;Q$28,F;A(G)(F*1),F;K	F,F;U	a0;A$1,F;X	a1;a0:I	12(H),F;l(F)(G*1),F;Q$14,H;l(H)(G*1),G;q	G,F;q$32,F;r$5,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn24903(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746239,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F
A	l1+12(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn24835(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24910(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746239,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F;A$9511338,S;P	L,L;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn24833(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$2,E
A E,r0+16(FP)
M

TEXT ·Fn24917(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$8398516,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn24524(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a1;A	E,44a;A	E,H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	44a,H;Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn24918(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),G;A	G,60a;A$1,S;A	F,L;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn24405(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;A	60a,F;K	F,F;U	a0;B	32(G),G;Q$440,F;AE$4,(G)(F*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24939(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746280,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F
A	l1+12(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn24835(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn24946(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746280,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F;A$9511338,S;P	L,L;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn24833(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$2,E
A E,r0+16(FP)
M

TEXT ·Fn24959(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;B(F)(G*1),G;AO	G,G;AY	a0;I	72(H),G;O(F)(G*1),F;X	a1;a0:A$1,F;a1:q$1,F;A	F,E
A E,r0+16(FP)
M

TEXT ·Fn24967(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I	1096(F),H;A	H,44a;B E,(d);A H,8a;N ·gcasmFwdFn25425(SB)
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
I	1104(G),L;B(L)(F*1),L
A	l0+8(FP),H
I	48(H),S;B	L,(F)(S*1);A	44a,L;A	L,L;B(L)(F*1),L;I	40(H),S;B	L,(F)(S*1);A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn24966(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn24985(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),S;A	S,60a;I-16(S),G;A	G,80(E);AK	S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn24337(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G);P$1,E
A E,r0+16(FP)
M

TEXT ·Fn24997(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	L,G;P$1,G;K	W,W;A$0,Y;A$2,W;n	W,Y;A$0,R;n	R,W;AE	Y,L;AE	G,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn24996(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn25016(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	277(H),G;f	32(E),G;l(G),E;q$65407,E;K	F,F;A$0,F;A$128,H;n	H,F;AE	F,E;Ad	E,(G)
M

TEXT ·Fn25031(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a1;B	32(E),L;A	F,S;A(L)(S*1),S;Q$12,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a5;B	56(E),S;AC$4,L;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty16(SB),L;t	W,L;T	a4
B	E,m+0(FP)
A	F,l1+12(FP)
B(G),L;N	L
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),L;f	·_consts+1960(SB),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty4(SB),H;t	W,H;T	a2;B(G),F
A	l1+12(FP),H
N	F
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);a4:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn25038(SB),$32-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	208(H),S;A(S)(L*1),F;K	F,F;U	a1;A	F,S;A(S)(L*1),S;Q$20,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty17(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
B E,r0+16(FP)
M
a0:
B E,r0+16(FP)
M
a1:B$-1,E
B E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25043(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$8,F;A(G)(F*1),F;I	32(F),L;B$0,(G)(L*1);I	24(F),L;B$-1,(G)(L*1);Q$1936,H;B(G)(H*1),H;Q$16,F;B	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25060(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;J	F,$32;A$616,F;A$520,G;AP	G,F;I(H)(F*1),G;I	72(G),G;A	G,G;A$0,(E)(G*1);I(H)(F*1),F;I	77(F),F;A	F,F;w$6,(E)(F*1)
M

TEXT ·Fn25083(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746156,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F
A	l1+12(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn24835(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25085(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$8,F;A(G)(F*1),F;I	48(F),H;A$2,(G)(H*1);I	16(F),H;I	32(F),L;A$0,(G)(L*1);I	24(F),L;B$0,(G)(L*1);A	H,H;B$0,(G)(H*1);I	40(F),H;A$16384,(G)(H*1);I	44(F),H;A$1,(G)(H*1);Q$36,F;A$1,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25091(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	16(H),G;f	32(E),G;A(G),H;A$8746156,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2
A	l0+8(FP),H
A	E,F;A$9511338,S;P	L,L;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn24833(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:A$2,E
A E,r0+16(FP)
M

TEXT ·Fn25107(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	H,H;U	a0;K	F,F;T	a1;a0:AE	F,H;K	H,H;AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;AJ	DL;O	DL,E
A E,r0+16(FP)
M

TEXT ·Fn25111(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$101;AG	a0;B	32(E),F;B	·_consts+2016(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8646096,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25112(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$5;AG	a0;B	32(E),F;B	·_consts+2024(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8707889,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25113(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$32;AG	a0;B	32(E),F;B	·_consts+2032(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8707871,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25125(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I	100(H),F;J	F,$107;AG	a0;B	32(E),F;B	·_consts+2040(SB),G;Q	H,G;O(F)(G*1),F;X	a1;a0:A$42,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25129(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25124(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;B	32(G),F
A	l1+12(FP),L
A	L,L;O(F)(L*1),F;K	F,F;T	a1;K	E,E;T	a1;B	G,E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn24819(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn25160(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	12(H),F;A$0,(E)(F*1);I	4(H),F;A$16240,(E)(F*1);A	H,F;A$0,(E)(F*1);I	8(H),F;A$63,(E)(F*1)
M

TEXT ·Fn25175(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(G)(L*1),L;J	L,F;AR	a0;A	H,H;A(H)(G*1),H;I(H)(F*4),F;A	F,F;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25184(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-5(H),F;J	F,$3;AG	a0;B	32(E),F;B	·_consts+2048(SB),G;I(G)(H*1),G;I-5(G),G;A	G,G;O(F)(G*1),F;X	a1;a0:A$3,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25194(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	H,H;U	a0;J	H,$81;AN	DL;O	DL,G;X	a1;a0:P	G,G;a1:K	G,G;T	a2;J	F,$81;U	a2;K	F,F;U	a2;A	F,H;a2:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn25214(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	2105(H),G;Ad$257,(F)(G*1);Q$2108,H;O(H)(F*1),L;q$243,L;w	SIB,(F)(H*1);O(G)(F*1),F;J	F,$4;A$0,E;A$4,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn25232(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	1075(H),L;O(G)(L*1),L;Ag$1,L;AS	a0;A$1,E;X	a5;a0:I	1576(H),L;A(L)(G*1),L;I	1580(H),S;A(S)(G*1),F;J	F,L;T	a1;A$1,E;X	a5;a1:K	L,L;T	a2;P	E,E;X	a5;a2:K	F,F;T	a3;P	E,E;X	a5;a3:A	L,S;A(G)(S*1),S;A	F,W;A(G)(W*1),G;J	G,S;U	a4;P	E,E;X	a5;a4:A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn24799(SB);D 16a,E;a5:
A E,r0+16(FP)
M

TEXT ·Fn25238(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);J	S,$7;T	a0;B	32(E),G;I	8(H),L;A(G)(L*1),L;A	L,S;A(G)(S*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	F,H;A	L,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25249(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:P	E,E
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn25263(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$7;AG	a0;B	32(E),F;B	·_consts+2056(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$9335120,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25284(SB),$48-8
C
B m+0(FP),E
B	32(E),F;f	·_consts+2064(SB),F;A(F),H;K	H,H;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn37923(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;f	·_consts+2064(SB),E;A$0,(E);a0:
M
a1:
M

TEXT ·Fn25286(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$11;AG	a0;B	32(E),F;B	·_consts+2072(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8707908,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25307(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;B	·_consts+2080(SB),S;A(S)(L*1),S;Q$64,S;A(S)(L*1),L;K	L,L;U	a1;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty10(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$4,E
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25310(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;B	·_consts+2080(SB),W;A(W)(L*1),W;Q$36,W;A(W)(L*1),L;K	L,L;U	a1;B	64(E),W;D	L,L;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty11(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
B(G),L;A$4,S;N	L
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:A$4,E
A E,r0+16(FP)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25311(SB),$32-12
C
B m+0(FP),E
B	32(E),L;B	·_consts+2080(SB),S;A(S)(L*1),S;Q$40,S;A(S)(L*1),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty18(SB),H;t	W,H;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a1;P	E,E
A E,r0+8(FP)
M
a0:P	E,E;a1:
A E,r0+8(FP)
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25328(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;Q$4,H;A(H)(G*1),G;q$10,G;J	G,$10;A$520,G;A$616,H;AP	H,G;I(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn25329(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A	H,H;A(H)(F*1),H;Q$4,H;A(H)(F*1),H;q$10,H;J	H,$10;A$272,E;A$352,H;AP	H,E;Q(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn25392(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	4(H),F;A(E)(F*1),G;K	G,G;U	a0;A	H,G;A(E)(G*1),G;w$0,(E)(G*1);a0:A$0,(E)(F*1)
M

TEXT ·Fn25397(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(L)(G*1),S;A	F,F;A	S,(G)(F*1);A	H,F;A(F)(G*1),E;A$0,(G)(F*1);B$0,(G)(L*1)
A E,r0+16(FP)
M

TEXT ·Fn25398(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	4(H),G;A(E)(G*1),L;J	L,F;Ac	a0;A	F,(E)(G*1);A	H,G;A(E)(G*1),G;Q	G,F;A	F,F;w$0,(E)(F*1);a0:
M

TEXT ·Fn25407(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;f	·_consts+2088(SB),G;D(G),G;B	64(F),L;t	L,G;AR	a3;B	56(F),L;AC$4,G;B(L)(G*1),W;B	8(L)(G*1),G;B	Ty11(SB),H;t	W,H;T	a2;B(G),L
A	l0+8(FP),H
A	E,S;B	F,E;P	F,F;As$-24;N	L;As$24
B	m+0(FP),L
J	40(L),$0;T	a1;a0:
M
a1:
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25437(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;A(E)(F*1),F;I	16(H),G;A	F,(E)(G*1);I	12(H),G;A	F,(E)(G*1);I	8(H),G;A	F,(E)(G*1)
M

TEXT ·Fn25444(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(F)(G*1),G;A(G)(F*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:I	16(G),H;A(H)(F*1),H;Q$12,G;A(F)(G*1),F;J	F,H;AN	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn25460(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),G;AK	G;J	G,$1;AG	a0;I	8(H),G;A(F)(G*1),F;K	F,F;AN	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25461(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	85(H),F;B$0,(E)(F*1);I	80(H),F;B$0,(E)(F*1);I	72(H),F;B$0,(E)(F*1);I	64(H),F;B$0,(E)(F*1);I	56(H),F;B$0,(E)(F*1)
M

TEXT ·Fn25464(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	16(H),G;A$16558,(E)(G*1);I	8(H),G;B$0,(E)(G*1);I	4(H),G;A	F,(E)(G*1);A	H,F;A$0,(E)(F*1)
M

TEXT ·Fn25476(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	24(H),L;A(L)(G*1),L;K	L,L;U	a0;I	4(H),L;A(L)(G*1),L;I	16(H),S;B(G)(S*1),S;I	28(H),W;A(W)(G*1),W;I-64(W),Y;Aq	Y;D	F,R;AM	R,S;B	S,V;AT$33,S;AM	S,V;B$-49064778989728563,S;Af	V,S;B	S,V;AT$33,S;AM	S,V;B$-4265267296055464877,S;Af	V,S;B	S,V;AT$33,S;AM	S,V;A	Y,F;AT	F,V;I(L)(V*4),S;A	S,S;A(S)(G*1),S;K	S,S;U	a0;A	H,S;A(S)(G*1),S;A$1,E;X	a4;a0:P	E,E;a1:K	E,E;T	a2;P	E,E
A E,r0+16(FP)
M
a2:I	92(E),F;O(G)(F*1),F;K$2,F;A$0,F;n	F,E
A E,r0+16(FP)
M
a3:A	Z,V;A	Y,E;a4:I(S)(V*8),Y;A	Y,Y;B(G)(Y*1),Y;t	Y,R;U	a5;I	1(E),Y;z	V;D	W,F;A$-1,Z;y	F,Z;D	Z,Z;NOTQ	Z;q	V,Z;I(L)(Z*4),V;A	V,V;A(V)(G*1),V;J	V,Y;AS	a3;X	a0;a5:I	8(H),F;A(F)(G*1),F;I(F)(V*4),F;A	F,F;A(F)(G*1),E;X	a1

TEXT ·Fn25519(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	24(H),L;A(L)(G*1),L;K	L,L;U	a0;I	4(H),L;A(L)(G*1),L;I	16(H),S;B(G)(S*1),S;I	28(H),W;A(W)(G*1),W;I-64(W),Y;Aq	Y;D	F,R;AM	R,S;B	S,V;AT$33,S;AM	S,V;B$-49064778989728563,S;Af	V,S;B	S,V;AT$33,S;AM	S,V;B$-4265267296055464877,S;Af	V,S;B	S,V;AT$33,S;AM	S,V;A	Y,F;AT	F,V;I(L)(V*4),S;A	S,S;A(S)(G*1),S;K	S,S;U	a0;A	H,S;A(S)(G*1),S;A$1,E;X	a6;a0:P	E,E;a1:K	E,E;T	a2;P	F,F;X	a4;a2:I	92(E),F;O(G)(F*1),F;Ag$1,F;AS	a3;P	F,F;X	a4;a3:I	44(E),F;A(F)(G*1),F;a4:A	F,E
A E,r0+16(FP)
M
a5:A	Z,V;A	Y,E;a6:I(S)(V*8),Y;A	Y,Y;B(G)(Y*1),Y;t	Y,R;U	a7;I	1(E),Y;z	V;D	W,F;A$-1,Z;y	F,Z;D	Z,Z;NOTQ	Z;q	V,Z;I(L)(Z*4),V;A	V,V;A(V)(G*1),V;J	V,Y;AS	a5;X	a0;a7:I	8(H),F;A(F)(G*1),F;I(F)(V*4),F;A	F,F;A(F)(G*1),E;X	a1

TEXT ·Fn25527(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	1624(H),G;f	32(E),G;O(G),G;Ag$0,G;AS	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
P	S,S;A$8708300,L;A$9,W;A	S,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn25474(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25543(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	S,S;U	a0
A	H,l0+8(FP)
A	S,l2+16(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
A	l2+16(FP),G
A	l0+8(FP),L
I(L)(G*1),H;a0:A	H,E
A E,r0+24(FP)
M

TEXT ·Fn25544(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$13;AG	a0;B	32(E),F;B	·_consts+2096(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8707918,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25559(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	9(H),G;Ad$0,(E)(G*1);I	4(H),G;A	S,(E)(G*1);A	H,G;A	F,(E)(G*1);I	11(H),F;w$0,(E)(F*1);I	8(H),F;f	F,E;K	L,L;AN(E)
M

TEXT ·Fn25561(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$136,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	a1;I-4(E),L;A	L,L;O(G)(L*1),L;K$3,L;T	a0;K	E,E;X	a1;a0:A	E,52a;B	G,56a;A	E,H;A$136,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,G;K	G,G;A	G,E;B	56a,G;a1:A$-901,F;A$0,H;n	H,F
A	l0+8(FP),H
A	H,H;A	E,(G)(H*1);A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25564(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$116,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	a1;I-4(E),L;A	L,L;O(G)(L*1),L;K$3,L;T	a0;K	E,E;X	a1;a0:A	E,52a;B	G,56a;A	E,H;A$116,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,G;K	G,G;A	G,E;B	56a,G;a1:A$-901,F;A$0,H;n	H,F
A	l0+8(FP),H
A	H,H;A	E,(G)(H*1);A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25576(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
I	16(H),F;f	32(E),F;A(F),E;J	E,$-1;U	a0;z	E;A	E,(F);a0:
M

TEXT ·Fn25581(SB),$0-32
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B l2+24(FP),S
B	32(E),E;I	24(H),G;B$0,(E)(G*1);I	16(H),G;B	F,(E)(G*1);I	8(H),G;B	S,(E)(G*1);A	H,G;B	F,(E)(G*1)
M

TEXT ·Fn25583(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I	16(H),F;f	32(E),F;B(F),G;AO	G,G;U	a0;DECQ	G;B	G,(F);P	E,E;X	a1;a0:A$-1,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn25610(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	F,F;Au	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·Fn19284(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:J	E,$1;A$0,E;A$-1,F;n	F,E
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn25625(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,64a;A(L)(G*1),H;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn17993(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,60a;B	32(G),F;B	64a,L;A(L)(F*1),H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	60a,E
A E,r0+16(FP)
M

TEXT ·Fn25634(SB),$0-8
C
B m+0(FP),E
B	32(E),E;f	·_consts+2104(SB),E;J(E),$0;T	a0;A$1,(E);a0:
M

TEXT ·Fn25642(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),H;K	H,H;U	a0
B	E,m+0(FP)
B	F,32a;B E,(d);A H,8a;N ·gcasmFwdFn18570(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),G;B	32a,F;a0:A$0,(G)(F*1);P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25656(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
c	AL,(E);J	S,$15;AS	a0;A$-1,E;X	a1;a0:
B	E,m+0(FP)
B	32(E),G;A	Y,R;A(G)(R*1),H;I	15(F),G;I-15(S),R;A$20,F;A	G,S;A	W,Y;A	L,W;A	R,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn25612(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+32(FP)
M
a2:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn25667(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;A	W,R;A(R)(G*1),H;I	4(H),R;A(R)(G*1),F;A	H,R;A(R)(G*1),G;Q$8,H;A	L,W;A	S,L;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn25615(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn25697(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),L;A	L,60a;I-16(L),G;A	G,80(E);Q$-4,L;A$256,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn25698(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn25699(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),L;A	L,60a;I-16(L),G;A	G,80(E);Q$-4,L;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn25698(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn25725(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	4(H),L;f	32(E),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty10(SB),L;t	W,L;T	a2
B	E,m+0(FP)
A	F,l1+12(FP)
B(G),L;A	H,S;A	F,H;A	S,F;As$-24;N	L;As$24
B	m+0(FP),L
J	40(L),$0;T	a1;K	E,E;U	a0
A	l1+12(FP),S
K	S,S;U	a0;A	E,52a;A	E,H;P	F,F;B	L,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25727(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(L)(G*1),L;A	H,S;A(S)(G*1),S;Q$4,H;Q	L,S;j(G)(H*1),S;J	F,S;SETLS	CL;O	CL,E;J	L,S;BV	CL;O	CL,F;q	F,E
A E,r0+16(FP)
M

TEXT ·Fn25892(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),E;I	784(H),F;A$2147483647,(E)(F*1);I	780(H),F;A$2147483647,(E)(F*1);a0:
M

TEXT ·Fn25902(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	188(H),L;f	32(E),L;A(L),L;K	L,L;U	a0;B	64(E),W;D	L,L;t	W,L;AR	a4;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty14(SB),L;t	Y,L;T	a3;B(G),L;As$-16;N	L;As$16
B	m+0(FP),L
J	40(L),$0;T	a1
M
a0:A$8721294,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25806(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;N Hp14(SB);X	a2;a1:
M
a2:X	a2;a3:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a4:N	Tbnd(SB);AI	E,E

TEXT ·Fn25922(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$34;AR	a0;A$8650082,E
A E,r0+16(FP)
M
a0:B	32(E),F;B	·_consts+2112(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn25923(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	G,48a;P	F,F;A$164,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),G
I	80(G),L;B	48a,W;Ad$2,(W)(L*1);I	76(G),L;A$131074,(W)(L*1);Q$16,G;A$1,(W)(G*1)
M

TEXT ·Fn25930(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;J	F,$2;AR	a2;J	F,$3;T	a0;I	52(H),F;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M
a2:I(H)(F*4),F;I	24(F),F;A	F,F;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn25931(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;J	F,$2;AR	a2;J	F,$3;T	a0;I	56(H),F;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M
a2:I(H)(F*4),F;I	36(F),F;A	F,F;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn25941(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),L;I	44(H),S;A(L)(S*1),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),L;t	W,L;T	a2
B	E,m+0(FP)
A	H,l0+8(FP)
B(G),F;As$-16;N	F;As$16
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M
a1:
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25943(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$6;AG	a0;D	H,F;A$1,G;y	F,G;K$73,G;U	a0;P	F,F;X	a1;a0:J	H,$7;AN	CL;O	CL,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn25946(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	44(H),G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	36a,G;a0:B$0,(F)(G*1)
M

TEXT ·Fn25957(SB),$32-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),L;A	H,S;A(L)(S*1),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn25992(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	220(H),W;A(W)(G*1),S;I	224(H),W;A(W)(G*1),L;I	4(H),G;I	168(H),F;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn25991(SB);D 24a,E
A	l0+8(FP),G
Q$228,G
B	m+0(FP),W
f	32(W),G;A	E,(G);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn25997(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;I	16(H),G;A	L,(E)(G*1);I	12(H),G;A	S,(E)(G*1);I	4(H),G;B$0,(E)(G*1);A	H,G;A	F,(E)(G*1)
M

TEXT ·Fn26031(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),L;K	L,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	G,32a;A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G
A	l0+8(FP),H
a0:I	8(H),E;B$0,(F)(E*1);B$0,(F)(G*1)
M

TEXT ·Fn2604(SB),$0-32
C
B m+0(FP),E
s l0+8(FP),X0
s l1+16(FP),X1
B	X0,E;BTRQ$63,E;B	E,X1;s	·gcf64_3ff0000000000000(SB),X2;AU	X1,X2;AR	a0;Ay	X1,X2;X	a1;a0:Aj	X2,X2;a1:Ah	X2,X0
s X0,r0+24(FP)
M

TEXT ·Fn26044(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	72(H),L;A(L)(G*1),S;I	76(H),W;A(G)(W*1),Y;I	64(H),R;J	Y,S;T	a4;I	68(H),Y;A(Y)(G*1),Y;AD	S,Y;AE	Y,S;K	S,S;Ak	a0;P	H,H;X	a5;a0:
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A	R,60a;A	L,68a;A	W,64a;A	Y,56a;A	R,F;B	F,72a;I(Y)(Y*1),H;A(F)(G*1),F;A	F,52a;B E,(d);A H,8a;N ·gcasmFwdFn25953(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;T	a1
A	l1+12(FP),F
P	H,H;X	a5;a1:B	G,80a;B	72a,L;A	E,(G)(L*1);A	56a,S;K	S,S;U	a2;I(E)(S*1),H;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	56a,S;K	S,S
B	m+0(FP),F
B	80a,G;B	72a,L;a2:U	a3;A(L)(G*1),H;B	F,E;A	52a,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB)
B	m+0(FP),F
B	80a,G;a3:A	64a,L;A(L)(G*1),S;Q	S,S;A	S,(G)(L*1);B	F,E;A	52a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	68a,F;A(F)(G*1),S
A	l0+8(FP),H
A	F,L;A	60a,R
A	l1+12(FP),F
a4:I	1(S),W;A	W,(G)(L*1);A	R,L;Q$68,H;A(G)(H*1),H;AD	S,H;Q(G)(L*1),H;a5:K	H,H;T	a6;A$26,E
A E,r0+16(FP)
M
a6:Q$4,F;A(G)(F*1),F;A	H,H;A	F,(G)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn26091(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$9;AG	a0;B	32(E),F;B	·_consts+2120(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8984287,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn26096(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),W;Q$-4,G;f	32(E),G;A	W,80(E);A$0,(G);P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn26097(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn26106(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	120(H),G;A(G)(F*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,52a;I	4(H),L;A(L)(F*1),S;K	S,S;U	a1;A	H,44a;A	L,48a;P	S,S;P	W,W;X	a3;a0:
M
a1:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	52a,G;A$0,(F)(G*1);X	a0;a2:A	W,36a;A	S,40a;I(W)(R*1),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn26109(SB)
B	m+0(FP),E
B	32(E),F;A	40a,S;z	S;A	36a,W;Q$4,W;A	52a,G;A	44a,H;A	48a,L;a3:A	H,Y;A(F)(Y*1),Y;A(F)(L*1),R;J	Y,S;AG	a2;A	R,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	44a,H;X	a1

TEXT ·Fn2611(SB),$48-32
C
B m+0(FP),E
s l0+8(FP),X0
s l1+16(FP),X1
c	AL,(E);s	·gcf64_c000000000000000(SB),X1;AW	X0,X1;AW	X1,X0;B	X0,F;B	F,G;AT$52,F;q$2047,F;I-969(F),L;J	L,$63;Ac	a1;J	F,$969;AS	a0;s	·gcf64_3ff0000000000000(SB),X2;X	a9;a0:J	F,$1033;AS	a5;P	F,F;a1:B	32(E),E;B	·_consts+240(SB),G;s(E)(G*1),X1;B	·_consts+248(SB),G;s(E)(G*1),X2;B	·_consts+256(SB),G;s(E)(G*1),X3;B	·_consts+264(SB),G;s(E)(G*1),X4;B	·_consts+272(SB),G;s(E)(G*1),X5;B	·_consts+280(SB),G;f	E,G;B	·_consts+288(SB),H;s(E)(H*1),X6;B	·_consts+296(SB),H;f	E,H;B	·_consts+304(SB),L;B	·_consts+312(SB),S;AW	X0,X1;AV	X2,X1;Ah	X1,X7;Ay	X2,X1;AW	X1,X3;AW	X1,X4;AV	X0,X4;AV	X4,X3;Ah	X3,X1;AW	X3,X3;Ah	X3,X2;AW	X3,X3;AW	X1,X5;AV(G),X5;AW	X5,X3;AW	X1,X6;AV(H),X6;AW	X6,X2;B	X7,G;B	G,H;y$4,G;q$2032,G;Q	G,L;s(E)(L*1),X4;Q	S,G;B	H,L;AC$45,H;AV	X1,X4;AV	X2,X4;AV	X3,X4;f(E)(G*1),H;K	F,F;T	a4;Ag$31,L;Ac	a2;B$-4544132024016830464,E;f	H,E;B	E,X1;AW	X1,X4;AV	X4,X1;s	·gcf64_7f00000000000000(SB),X2;AW	X1,X2;X	a9;a2:B$4602678819172646912,E;f	H,E;B	E,X1;AW	X1,X4;Ah	X1,X2;AV	X4,X1;s	·gcf64_3ff0000000000000(SB),X3;AU	X1,X3;AR	a3;AV	X1,X3;Ay	X1,X2;AV	X4,X2;s	·gcf64_3ff0000000000000(SB),X4;Ay	X3,X4;AV	X4,X1;AV	X2,X1;AV	X3,X1;s	·gcf64_bff0000000000000(SB),X2;AV	X2,X1;a3:s	·gcf64_0010000000000000(SB),X2;AW	X1,X2;X	a9;a4:B	H,X2;AW	X2,X4;AV	X4,X2;X	a9;a5:B$-4503599627370496,L;t	G,L;T	a6;Aj	X2,X2;X	a9;a6:J	F,$2047;T	a7;s	·gcf64_3ff0000000000000(SB),X2;AV	X0,X2;X	a9;a7:AO	G,G;Ak	a8;P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn37870(SB);s 16a,X0;Ah	X0,X2;X	a9;a8:P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn37871(SB);s 16a,X0;Ah	X0,X2;a9:s	·gcf64_3fe9884540000000(SB),X0;AW	X2,X0
s X0,r0+24(FP)
M

TEXT ·Fn26115(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	24(H),G;A$0,(F)(G*1);I	4(H),G;A(F)(G*1),H;K	H,H;T	a0;A$1,(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn26119(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
A	W,G;r$4,W;B	32(E),E;q$15,W;A	W,8a;K	R,R;A$0,V;AH	R,V;A	V,4a;K	Y,Y;A$0,R;AH	Y,R;P	Y,Y;X	a1;a0:Q	F,H;Q	L,S;z	Y;A	Z,W;a1:J	Y,V;U	a6;A	W,Z;P	g,g;X	a3;a2:A	k,G;A	12a,k;Q$64,k;u$7,k;A	k,0a;I(S)(g*1),Z;A	Z,Z;z	g;Q$16,W;K	k,k;A$0,k;A	0a,V;AH	V,k;J	k,$255;A$255,V;Al	V,k;w	R15B,(E)(Z*1);A	4a,V;A	8a,Z;a3:J	g,R;U	a0;A	W,16a;A	G,k;q$-256,G;q$15,W;y$4,W;Q	W,G;A	16a,W;B	E,24a;A$-3,E;A	E,20a;P	E,E;A	E,12a;B	24a,E;X	a5;a4:A	G,V;f	E,V;v(V),V;u$4,W;Q	H,W;Q	Z,W;A	W,W;O(E)(W*1),W;AD	W,V;A	12a,W;Q	V,W;Q$2,G;I	1(Z),V;A	8a,Z;A	V,20a;A	W,12a;A	16a,W;A	4a,V;a5:A	20a,Z;J	Z,$5;T	a4;X	a2;a6:
M

TEXT ·Fn26121(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
A	W,G;r$4,W;A	F,V;Aq	F;I(F)(F*2),F;B	32(E),E;q$15,W;A	W,8a;Q	H,F;K	Y,Y;A$0,H;AH	Y,H;K	R,R;A$0,Y;AH	R,Y;P	R,R;X	a1;a0:z	S;z	F;z	R;A	Z,W;a1:J	R,H;U	a6;A	W,Z;P	g,g;X	a3;a2:A	k,W;A	12a,k;Q$64,k;u$7,k;A	k,4a;A	g,Z;AD	L,Z;Q	S,Z;A	Z,Z;z	g;Q$16,W;K	k,k;A$0,k;A	4a,L;AH	L,k;J	k,$255;A$255,L;Al	L,k;w	R15B,(E)(Z*1)
A	l3+20(FP),L
A	8a,Z;a3:J	g,Y;U	a0;A	W,16a;A	W,k;u$4,W;AD	V,W;Q	F,W;B	E,24a;P	E,E;A	E,20a;P	E,E;A	E,12a;B	24a,E;X	a5;a4:q$-256,G;q$15,k;y$4,k;Q	k,G;Q	Z,G;A	G,G;f	E,G;v(G),G;A	W,k;O(E)(k*1),k;AD	G,k;A	12a,G;Q	k,G;Q	V,W;Q$2,Z;A	16a,k;A	Z,20a;A	G,12a
A	l4+24(FP),G
A	8a,Z;a5:A	20a,Z;J	Z,$16;T	a4;X	a2;a6:
M

TEXT ·Fn26147(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$-1,E;X	a1;a0:A	L,F;A	S,H;a1:z	E;D	E,G;A	F,L;B	G,F;A	H,S;y	F,H;J	L,H;AY	a0
A E,r0+16(FP)
M

TEXT ·Fn2615(SB),$88-32
C
B m+0(FP),E
s l0+8(FP),X0
s l1+16(FP),X1
A	80(E),H;A	H,72a;I-16(H),F;s	·gcf64_400921fb54442d18(SB),X2;AW	X2,X0;B	X0,G;AT$32,G;q$2147483647,G;A	F,80(E);J	G,$1072243195;AG	a1;J	G,$1044816030;AS	a0;s	·gcf64_3ff0000000000000(SB),X0;X	a7;a0:Aj	X1,X1;B E,(d);s X0,8a;s X1,16a;N ·gcasmFwdFn37863(SB);s 24a,X0
B	m+0(FP),E
A	72a,H;X	a7;a1:J	G,$2146435072;Ac	a2;Ay	X0,X0;X	a7;a2:A	F,76a;A	F,H;B E,(d);s X0,8a;A H,16a;N ·gcasmFwdFn37864(SB);D 24a,E
B	m+0(FP),F
B	32(F),G;A	72a,L;I-8(L),S;A	76a,W;A	W,W;q$3,E;s(G)(S*1),X1;s(G)(W*1),X0;J	E,$1;U	a5;J	E,$2;U	a4;J	E,$3;T	a3;B	F,E;A$1,H;B E,(d);s X0,8a;s X1,16a;A H,24a;N ·gcasmFwdFn37865(SB);s 32a,X0;X	a6;a3:B	F,E;B E,(d);s X0,8a;s X1,16a;N ·gcasmFwdFn37863(SB);s 24a,X0;X	a6;a4:B	F,E;B E,(d);s X0,8a;s X1,16a;N ·gcasmFwdFn37863(SB);s 24a,X0;B	X0,F;BTCQ$63,F;B	F,X0;X	a6;a5:B	F,E;A$1,H;B E,(d);s X0,8a;s X1,16a;A H,24a;N ·gcasmFwdFn37865(SB);s 32a,X0;B	X0,F;BTCQ$63,F;B	F,X0;a6:
B	m+0(FP),E
A	72a,H;a7:A	H,80(E);s	·gcf64_3fe0000000000000(SB),X1;AW	X1,X0;AV	X1,X0
s X0,r0+24(FP)
M

TEXT ·Fn26150(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A	F,S;A(S)(G*1),S;B	·_consts+2128(SB),W;Q	W,H;A(H)(G*1),H;Q$36,H;f	G,H;D(H),F;BK	S;Q(G)(L*1),S;D	S,G;A$1,H;y	F,H;D	H,H;AF(G)(H*1),E;u	F,E
A E,r0+16(FP)
M

TEXT ·Fn26151(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(F),L;I	8(F),S;A(S)(G*1),S;B	·_consts+2128(SB),W;Q	W,H;A(H)(G*1),H;Q$36,H;f	G,H;D(H),F;BK	S;Q(G)(L*1),S;D	S,G;A$1,H;y	F,H;D	H,H;AF(G)(H*1),E;u	F,E
A E,r0+16(FP)
M

TEXT ·Fn26161(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	E,E;X	a1;a0:A	H,E;A	G,H;a1:I	1(H),G;u$1,G;J	F,G;AY	a2;I	1(E),H;J	G,$1;T	a0;X	a3;a2:A	E,H;a3:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn2617(SB),$0-32
C
B m+0(FP),E
s l0+8(FP),X0
s l1+16(FP),X1
B	X0,E;BTRQ$63,E;B	E,X1;s	·gcf64_3ff0000000000000(SB),X2;AU	X2,X1;AR	a0;Aj	X2,X2;X	a1;a0:AW	X0,X0;Ay	X0,X2;a1:Ah	X2,X0
s X0,r0+24(FP)
M

TEXT ·Fn26177(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	8(H),G;A(G)(F*1),G;K	G,G;U	a0;Q$-4,G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),H
a0:I	12(H),G;A(G)(F*1),G;K	G,G;U	a1;Q$-4,G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),H
a1:I-4(H),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a2:
M

TEXT ·Fn26182(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),F;I	144(H),G;A(G)(F*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,52a;I	4(H),L;A(L)(F*1),S;K	S,S;U	a1;A	H,44a;A	L,48a;P	S,S;P	W,W;X	a3;a0:
M
a1:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	52a,G;A$0,(F)(G*1);X	a0;a2:A	W,36a;A	S,40a;I(W)(R*1),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn26109(SB)
B	m+0(FP),E
B	32(E),F;A	40a,S;z	S;A	36a,W;Q$4,W;A	52a,G;A	44a,H;A	48a,L;a3:A	H,Y;A(F)(Y*1),Y;A(F)(L*1),R;J	Y,S;AG	a2;A	R,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	44a,H;X	a1

TEXT ·Fn26207(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	7(F),E;u$2,E;Q$2,E;u$2,E;I	7(H),F;u$2,F;Q$2,F;u$2,F;AD	F,E
A E,r0+16(FP)
M

TEXT ·Fn26211(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),L;K	L,L;U	a0
B	E,m+0(FP)
B	G,32a;I-4(L),G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G;A$0,(F)(G*1);a0:
M

TEXT ·Fn26248(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
AD	F,H;K	H,H;Ak	a0;I-32(H),E;Aq	E;r$6,E;Aq	E
A E,r0+16(FP)
M
a0:I	32(H),E;r$6,E
A E,r0+16(FP)
M

TEXT ·Fn2628(SB),$0-32
C
B m+0(FP),E
s l0+8(FP),X0
s l1+16(FP),X1
s	·gcf64_3ff0000000000000(SB),X1;AU	X0,X1;AR	a0;AW	X0,X0;Ay	X0,X1;X	a1;a0:Aj	X1,X1;a1:Ah	X1,X0
s X0,r0+24(FP)
M

TEXT ·Fn2635(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	32(H),L;A	L,52a;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn2637(SB)
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;A	52a,G;A(F)(G*1),G;Q$12,G;A(F)(G*1),F;K	F,F;A$-1,E
A	l2+16(FP),F
n	F,E
A E,r0+24(FP)
M

TEXT ·Fn26401(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$4,G;X	a1;a0:A	S,L;A(E)(L*1),L;A	H,W;A	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26402(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$8,G;X	a1;a0:A	S,L;B(E)(L*1),L;A	H,W;B	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26411(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$8,G;X	a1;a0:A	S,L;A(E)(L*1),L;A	H,W;A	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26412(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$4,G;X	a1;a0:A	S,L;B(E)(L*1),L;A	H,W;B	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26413(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$16,G;X	a1;a0:A	S,L;B(E)(L*1),L;A	H,W;B	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26418(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$32,G;X	a1;a0:A	H,52a;A	G,48a;A	S,F;A$64,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	52a,G
A	l1+12(FP),F
I(F)(G*1),H;A	48a,G;AK	G
B	m+0(FP),E
A	l2+16(FP),S
a1:K	G,G;T	a0
M

TEXT ·Fn26419(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$16,G;X	a1;a0:A	S,L;A(E)(L*1),L;A	H,W;A	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26421(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$32,G;X	a1;a0:A	S,L;B(E)(L*1),L;A	H,W;B	L,(E)(W*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26424(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$16,G;X	a1;a0:A	H,52a;A	G,48a;A	S,F;A$64,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	52a,G
A	l1+12(FP),F
I(F)(G*1),H;A	48a,G;AK	G
B	m+0(FP),E
A	l2+16(FP),S
a1:K	G,G;T	a0
M

TEXT ·Fn2649(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,L;f	32(E),L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty6(SB),L;t	W,L;T	a2
B	E,m+0(FP)
A	H,l0+8(FP)
B(G),L;A	F,H;N	L
B	m+0(FP),F
J	40(F),$0;T	a1;J	E,$-1;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F
A	l0+8(FP),G
A	G,G;A	E,(F)(G*1);A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn26639(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$4,G;X	a1;a0:A	H,L;A$-2139062144,(E)(L*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26650(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$8,G;X	a1;a0:A	H,L;A$-2139062144,(E)(L*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26657(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$32,G;X	a1;a0:A	H,52a;A	G,48a;A$128,F;A$64,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,G
A	l1+12(FP),F
I(F)(G*1),H;A	48a,G;AK	G
B	m+0(FP),E
a1:K	G,G;T	a0
M

TEXT ·Fn26658(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;A$16,G;X	a1;a0:A	H,L;A$-2139062144,(E)(L*1);Q	F,H;AK	G;a1:K	G,G;T	a0
M

TEXT ·Fn26663(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
A$16,G;X	a1;a0:A	H,52a;A	G,48a;A$128,F;A$64,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,G
A	l1+12(FP),F
I(F)(G*1),H;A	48a,G;AK	G
B	m+0(FP),E
a1:K	G,G;T	a0
M

TEXT ·Fn26784(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;y$4,S;B	·_consts+2136(SB),L;Q	S,L;y$6,F;Q(G)(L*1),F;I(F)(H*4),F;A	F,F;A(G)(F*1),E;Q$24798208,E
A E,r0+24(FP)
M

TEXT ·Fn26791(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;A(G)(L*1),L;K	L,L;T	a0;P	E,E
A E,r0+24(FP)
M
a0:j	S,F;Q$4,H;f	H,G;D(G),G;A	F,E;B	G,F;A$1,H;y	F,H;I-1(H),G;q	E,G;q	E,H;j	H,G;A	G,E
A E,r0+24(FP)
M

TEXT ·Fn26795(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;O	Popcnt(SB),G;K	G,G;U	a0;P	G,G;POPCNTL	H,G;X	a1;a0:
A	H,l0+8(FP)
B	F,24a;A	H,E;A E,(d);N ·gcasmBitsOnesCount32(SB);B 8a,E;B	24a,F
A	l0+8(FP),H
B	E,G;a1:J	G,$1;U	a2;P	F,F;X	a4;a2:BTSQ$32,H;BSFQ	H,G;J	G,$6;AR	a3;P	F,F;X	a4;a3:B	·_consts+2144(SB),H;I(H)(G*4),G;A	G,G;A(F)(G*1),F;a4:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn2680(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),S;A	S,52a;Q$-16,S;A	S,G;f	32(E),G;A	S,80(E);A	F,(G);A$4,H;A$8626051,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn2709(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn26800(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(F),L;A(L)(G*1),L;Q$4,F;A(F)(G*1),F;Q	F,F;I(F)(H*4),F;I(F)(L*1),F;I	24791040(F),F;A	F,F;O(G)(F*1),F;K	S,S;AJ	DL;O	DL,E;J	F,$3;Aa	CL;O	CL,F;q	F,E
A E,r0+24(FP)
M

TEXT ·Fn2681(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a0;P	G,G;X	a1;a0:B	32(E),G;I	196(H),L;A(G)(L*1),G;a1:
B	E,m+0(FP)
A	S,l2+16(FP)
A	F,H;A	S,F;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn2655(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2
A	l2+16(FP),L
J	E,L;U	a3;B	G,E
A	l0+8(FP),H
A$9146938,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn25806(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;N Hp14(SB);X	a4;a2:
M
a3:
M
a4:X	a4

TEXT ·Fn26812(SB),$120-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B	32(E),G;P	Z,Z;X	a1;a0:A	Z,108a;A	L,R;O(G)(R*1),R;A	S,V;O(G)(V*1),V;I(F)(F*1),g;A	H,k;j	g,H;I(Z)(H*1),g;A	g,100a;A	g,g;O(G)(g*1),S;A	k,g;j	F,k;Q	Z,k;A	k,96a;A	k,k;O(G)(k*1),L;I(Z)(g*1),k;A	k,92a;A	k,k;O(G)(k*1),W;Q	F,g;Q	g,Z;A	Z,88a;A	Z,Z;O(G)(Z*1),Y;A	R,H;A	V,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26810(SB);D 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),R
f	32(R),G;O(G),F;A	E,H;A	100a,S;A	96a,L;A	92a,W;A	88a,Y;B	R,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	108a,Z;z	Z
A	l1+12(FP),F
A	l0+8(FP),H
A	l3+20(FP),L
A	l2+16(FP),S
A	l4+24(FP),W
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a1:J	Z,$4;T	a0;P	L,L;X	a3;a2:A	L,104a;A	R,R;O(G)(R*1),R;A	Y,V;O(G)(V*1),V;I(F)(F*1),Z;A	H,g;j	Z,H;I(L)(H*1),Z;I	4(Z),Z;A	Z,84a;A	Z,Z;O(G)(Z*1),S;A	g,Z;j	F,g;I(L)(g*1),g;I	4(g),g;A	g,80a;A	g,g;O(G)(g*1),g;I(L)(Z*1),k;I	4(k),k;A	k,76a;A	k,k;O(G)(k*1),W;Q	F,Z;I(L)(Z*1),Z;I	4(Z),Z;A	Z,72a;A	Z,Z;O(G)(Z*1),Y;A	R,H;A	V,F;A	g,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26810(SB);D 32a,E
A	l7+36(FP),G
A	G,G
B	m+0(FP),R
f	32(R),G;O(G),F;A	E,H;A	84a,S;A	80a,L;A	76a,W;A	72a,Y;B	R,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	104a,L;z	L
A	l1+12(FP),F
A	l0+8(FP),H
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a3:J	L,$4;T	a2
M

TEXT ·Fn26815(SB),$120-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B	32(E),G;I	1(H),Z;A$4,g;X	a1;a0:A	Z,108a;A	g,100a;A	L,R;O(G)(R*1),H;A	S,R;O(G)(R*1),F;I-3(Z),R;A	R,92a;A	R,R;O(G)(R*1),S;I-2(Z),R;A	R,88a;A	R,R;O(G)(R*1),L;I-1(Z),R;A	R,84a;A	R,R;O(G)(R*1),W;A	Z,R;O(G)(R*1),Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26810(SB);D 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),R
f	32(R),G;O(G),F;A	E,H;A	92a,S;A	88a,L;A	84a,W;A	108a,Y;B	R,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	108a,R
A	l1+12(FP),F
I(F)(R*1),Z;A	100a,g;AK	g
A	l0+8(FP),H
A	l3+20(FP),L
A	l2+16(FP),S
A	l4+24(FP),W
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a1:K	g,g;T	a0;I(H)(F*4),Z;I	1(Z),Z;A$4,H;X	a3;a2:A	Z,104a;A	H,96a;A	R,R;O(G)(R*1),H;A	Y,R;O(G)(R*1),F;I-3(Z),R;A	R,80a;A	R,R;O(G)(R*1),S;I-2(Z),R;A	R,76a;A	R,R;O(G)(R*1),L;I-1(Z),R;A	R,72a;A	R,R;O(G)(R*1),W;A	Z,R;O(G)(R*1),Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26810(SB);D 32a,E
A	l7+36(FP),G
A	G,G
B	m+0(FP),R
f	32(R),G;O(G),F;A	E,H;A	80a,S;A	76a,L;A	72a,W;A	104a,Y;B	R,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	104a,R
A	l1+12(FP),F
I(F)(R*1),Z;A	96a,H;AK	H
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a3:K	H,H;T	a2
M

TEXT ·Fn26821(SB),$168-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B	32(E),G;P	Z,Z;X	a1;a0:A	Z,116a;A	L,g;O(G)(g*1),g;A	S,k;O(G)(k*1),k;A	F,L;Aq	F;I(F)(F*2),F;Q	H,F;Q	F,Z;A	Z,108a;A	Z,F;O(G)(F*1),S;A	S,156a;I(L)(Z*1),F;A	F,F;O(G)(F*1),F;A	F,152a;I(Z)(L*2),Z;A	Z,H;O(G)(H*1),W;A	W,148a;I(Z)(L*1),H;A	H,H;O(G)(H*1),Y;A	Y,144a;I(Z)(L*2),Z;A	Z,H;O(G)(H*1),R;A	R,140a;Q	L,Z;A	Z,100a;A	Z,Z;O(G)(Z*1),V;A	V,136a;A	g,H;A	F,L;A	k,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;N ·gcasmFwdFn26818(SB);D 40a,E;A	E,124a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
f	32(E),G;O(G),G;A	G,132a;A	156a,H;A	152a,F;A	148a,S;A	144a,L;A	140a,W;A	136a,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26819(SB);D 32a,E
A	l1+12(FP),G
A	G,Z;y$2,G;A	100a,W;j	G,W;I(Z)(W*1),Y;I(W)(Z*2),R;I(Z)(R*1),V;I(R)(Z*2),G;A	G,48a;A	124a,H;A	132a,F;A	E,S;A	108a,L
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 48a,Z;A Z,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	116a,Z;z	Z
A	l1+12(FP),F
A	l0+8(FP),H
A	l3+20(FP),L
A	l2+16(FP),S
A	l4+24(FP),W
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a1:J	Z,$4;T	a0;P	L,L;X	a3;a2:A	L,112a;A	R,Z;O(G)(Z*1),Z;A	Y,g;O(G)(g*1),g;A	F,k;Aq	F;I(F)(F*2),F;Q	H,F;I(L)(F*1),H;I(L)(F*1),F;I	4(F),F;A	F,104a;A	F,F;O(G)(F*1),S;A	S,156a;I(H)(k*1),F;I	4(F),F;A	F,F;O(G)(F*1),L;A	L,152a;I(H)(k*2),F;I(H)(k*2),H;I	4(H),H;A	H,H;O(G)(H*1),W;A	W,148a;I(F)(k*1),H;I	4(H),H;A	H,H;O(G)(H*1),Y;A	Y,144a;I(F)(k*2),H;I(F)(k*2),F;I	4(F),F;A	F,F;O(G)(F*1),R;A	R,140a;I(H)(k*1),F;A	F,136a;I(k)(H*1),k;I	4(k),k;A	k,k;O(G)(k*1),V;A	V,132a;A	Z,H;A	g,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;N ·gcasmFwdFn26818(SB);D 40a,E;A	E,120a
A	l7+36(FP),G
A	G,G
B	m+0(FP),E
f	32(E),G;O(G),G;A	G,128a;A	156a,H;A	152a,F;A	148a,S;A	144a,L;A	140a,W;A	132a,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26819(SB);D 32a,E
A	l1+12(FP),G
A	G,Z;y$2,G;A	136a,W;j	G,W;I	4(W),G;I(Z)(W*1),Y;I	4(Y),Y;I(W)(Z*2),g;I(W)(Z*2),R;I	4(R),R;I(Z)(g*1),V;I	4(V),V;I(g)(Z*2),Z;I	4(Z),Z;A	Z,48a;A	120a,H;A	128a,F;A	E,S;A	104a,L;A	G,W
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 48a,Z;A Z,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	112a,L;z	L
A	l1+12(FP),F
A	l0+8(FP),H
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a3:J	L,$4;T	a2
M

TEXT ·Fn26828(SB),$200-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B	32(E),G;I-3(H),Z;A$4,g;X	a1;a0:A	Z,144a;A	g,136a;A	L,g;O(G)(g*1),H;A	S,g;O(G)(g*1),F;A	Z,g;O(G)(g*1),S;A	S,188a;I	1(Z),g;A	g,128a;A	g,g;O(G)(g*1),L;A	L,184a;I	2(Z),g;A	g,124a;A	g,g;O(G)(g*1),W;A	W,180a;I	3(Z),g;A	g,120a;A	g,g;O(G)(g*1),Y;A	Y,176a;I	4(Z),g;A	g,116a;A	g,g;O(G)(g*1),R;A	R,172a;Q$5,Z;A	Z,112a;A	Z,Z;O(G)(Z*1),V;A	V,168a;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;N ·gcasmFwdFn26818(SB);D 40a,E;A	E,152a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
f	32(E),G;O(G),G;A	G,164a;A	188a,H;A	184a,F;A	180a,S;A	176a,L;A	172a,W;A	168a,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26819(SB);D 32a,E;A	112a,G;A	G,48a;A	152a,H;A	164a,F;A	E,S;A	144a,L;A	128a,W;A	124a,Y;A	120a,R;A	116a,V
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 48a,Z;A Z,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	144a,Z
A	l1+12(FP),F
Q	F,Z;A	136a,g;AK	g
A	l0+8(FP),H
A	l3+20(FP),L
A	l2+16(FP),S
A	l4+24(FP),W
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a1:K	g,g;T	a0;I(H)(F*4),Z;I-3(Z),Z;A$4,H;X	a3;a2:A	Z,140a;A	H,132a;A	R,g;O(G)(g*1),H;A	Y,g;O(G)(g*1),F;A	Z,g;O(G)(g*1),S;A	S,188a;I	1(Z),g;A	g,108a;A	g,g;O(G)(g*1),L;A	L,184a;I	2(Z),g;A	g,104a;A	g,g;O(G)(g*1),W;A	W,180a;I	3(Z),g;A	g,100a;A	g,g;O(G)(g*1),Y;A	Y,176a;I	4(Z),g;A	g,160a;A	g,g;O(G)(g*1),R;A	R,172a;Q$5,Z;A	Z,156a;A	Z,Z;O(G)(Z*1),V;A	V,168a;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;N ·gcasmFwdFn26818(SB);D 40a,E;A	E,148a
A	l7+36(FP),G
A	G,G
B	m+0(FP),E
f	32(E),G;O(G),G;A	G,164a;A	188a,H;A	184a,F;A	180a,S;A	176a,L;A	172a,W;A	168a,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn26819(SB);D 32a,E;A	156a,G;A	G,48a;A	148a,H;A	164a,F;A	E,S;A	140a,L;A	108a,W;A	104a,Y;A	100a,R;A	160a,V
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;A V,36a;A 48a,Z;A Z,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	140a,Z
A	l1+12(FP),F
Q	F,Z;A	132a,H;AK	H
A	l5+28(FP),Y
A	l6+32(FP),R
A	l7+36(FP),V
a3:K	H,H;T	a2
M

TEXT ·Fn26866(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+2152(SB),L;Q	H,L;O(L)(G*1),L;B	·_consts+2160(SB),W;Q	H,W;O(W)(G*1),W;B	·_consts+2168(SB),Y;Q	Y,H;O(H)(G*1),G;D	L,H;A	F,E;B	H,F;u	F,E;D	W,F;y	F,E;D	E,H;D	G,F;u	F,S;D	S,G;AF(H)(G*1),E
A E,r0+24(FP)
M

TEXT ·Fn26906(SB),$0-20
C
B m+0(FP),E
B l0+8(FP),H
P	E,E;a0:z	E;AT$7,H;AO	H,H;T	a0
A E,r0+16(FP)
M

TEXT ·Fn26910(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	G,G;X	a1;a0:A	40a,L;D	L,G;A	44a,L;AK	L;D	L,S;B	F,H;B	S,F;y	F,E;D	E,S;Av	S,G;B	H,E
A	l0+8(FP),H
A	L,F;a1:K	F,F;Ar	a2;A	F,44a;A	G,40a;B E,(d);A H,8a;N ·gcasmFwdFn26909(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a2:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn26921(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	224(H),L;B(L)(G*1),L;I	16(F),S;B	L,(G)(S*1);I	216(H),L;B(L)(G*1),L;I	8(F),S;B	L,(G)(S*1);Q$208,H;B(H)(G*1),H;A	F,F;B	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn27003(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(L)(G*1),L;I	8(F),S;j(G)(S*1),L;K	L,L;T	a0;A	H,H;A(G)(H*1),L;A	F,F;j(G)(F*1),L;a0:A	L,E
A E,r0+16(FP)
M

TEXT ·Fn27014(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I(H)(F*4),G;I	132(G),G;A	G,G;AF(E)(G*1),H;D(H),H;D	S,F;A$1,L;y	F,L;D	L,L;Av	L,H;A	H,(E)(G*1)
M

TEXT ·Fn27031(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+2176(SB),L;Q	L,H;O(G)(H*1),H;J	H,$1;T	a0;I(F)(S*4),F;B	·_consts+2184(SB),H;Q	H,F;A(G)(F*1),F;K	F,F;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn27040(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),G;I	22(H),L;f	F,L;v(L),L;I	12(H),S;A(S)(F*1),S;A	H,H;j	L,G;j(F)(H*1),S;I(G)(S*8),E
A E,r0+16(FP)
M

TEXT ·Fn27041(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;I	12(H),L;A(L)(F*1),L;I	30(H),S;f	F,S;v(S),S;I	20(H),W;A(W)(F*1),W;A	G,G;I	4(H),Y;A(Y)(F*1),Y;A	H,H;j(F)(H*1),Y;j	S,L;j(F)(G*1),W;I(L)(W*8),F;I	7(F),F;r$3,F;J	Y,F;BH	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn27058(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$11;AG	a0;B	32(E),F;B	·_consts+2192(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn27065(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
P	G,G;X	a1;a0:A	G,40a;A	F,44a;Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn27037(SB);D 16a,E;A	40a,F;D	F,G;A	44a,F;AK	F;D	F,L;A	F,H;B	L,F;y	F,E;D	E,F;Av	F,G
B	m+0(FP),E
A	H,F
A	l0+8(FP),H
a1:K	F,F;AY	a0;A	G,E
A E,r0+16(FP)
M

TEXT ·Fn27084(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·Fn26910(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;B	32(G),L
A	l3+20(FP),S
A	S,S;I	1(E),W;A	W,(L)(S*1);B	G,E
A	l0+8(FP),H
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn26910(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),F
A	l4+24(FP),G
A	G,G;z	E;A	E,(F)(G*1)
M

TEXT ·Fn27085(SB),$72-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	64(H),L;B(G)(L*1),L;I	56(H),S;B	L,(G)(S*1);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn26909(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a1
A	l0+8(FP),L
I	56(L),G;I	60(L),W;B	F,E
A	l1+12(FP),H
A$16,F;A	F,S;A	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·Fn27084(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn27112(SB),$88-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
B	32(E),G;I	4048(F),V;A(G)(V*1),V;A(G)(V*1),V;Q$132,V;O(G)(V*1),G;K	G,G;T	a0
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn27203(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn27113(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	·_consts+2128(SB),L;Q	H,L;A(L)(G*1),L;Q$77,L;O(L)(G*1),L;K	L,L;U	a0;P	L,L;X	a4;a0:I	12(F),L;O(L)(G*1),L;J	L,$1;U	a1;A$1,L;X	a4;a1:I	4048(F),L;A(G)(L*1),L;A(G)(L*1),L;I	155(L),W;O(W)(G*1),W;Ag$7,W;AS	a2;P	L,L;X	a4;a2:I	16(L),W;f	G,W;AB(W),W;K	W,W;Ar	a3;P	L,L;X	a4;a3:Q$3,L;O(L)(G*1),L;J	L,$13;AJ	SIB;O	SIB,L;a4:K	L,L;U	a5
B	E,m+0(FP)
I	4048(F),L;A(G)(L*1),L;A(G)(L*1),L;A	L,W;O(W)(G*1),W;Q$133,L;O(L)(G*1),S;A	F,H;A	W,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn26370(SB)
B	m+0(FP),G
J	40(G),$0;T	a6;a5:
M
a6:
M

TEXT ·Fn27133(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;X	a1;a0:A	H,G;w	CL,(E)(G*1);z	H;AK	S;a1:K	S,S;T	a0
M

TEXT ·Fn27140(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;Q	F,F;I(F)(H*4),F;I(S)(F*1),F;I	24791040(F),F;A	F,F;O(F)(G*1),F;B	·_consts+2200(SB),H;Q	H,F;O(F)(G*1),F;I-11(F),G;J	G,$5;AY	a1;J	G,$1;AG	a0;A$3,F;X	a4;a0:J	G,$2;Ak	a4;X	a3;a1:J	F,$17;T	a2;A$9,F;X	a4;a2:J	F,$18;T	a3;A$10,F;X	a4;a3:J	F,$4;T	a4;A$3,F;a4:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn27150(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	17(H),G;f	F,G;AB(G),G;K	G,G;AY	a0;P	E,E
A E,r0+16(FP)
M
a0:Q$16,H;f	H,F;AB(F),F;J	G,$5;Aa	DL;O	DL,E;J	F,$4;Az	CL;O	CL,F;P	F,E
A E,r0+16(FP)
M

TEXT ·Fn27152(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2208(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2216(SB),L;Q	H,L;O(L)(F*1),L;Q	L,G;B	·_consts+2224(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;A$0,E;A$2,F;CMOVLCC	F,E;A$1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn27153(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2216(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2208(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;A$0,E;A$2,F;BF	F,E;A$1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn27155(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2232(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2224(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;A$0,E;A$2,F;BF	F,E;A$1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn27156(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2240(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2248(SB),L;Q	H,L;O(L)(F*1),L;Q	L,G;B	·_consts+2256(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;A$0,E;A$2,F;BF	F,E;A$1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn27157(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2248(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2240(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;A$0,E;A$2,F;BF	F,E;A$1,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn27170(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;q$253,F;A	G,L;q$254,G;J	F,$13;AN	CL;O	CL,E;J	L,$2;AZ	CL;O	CL,F;q	F,E;K	H,H;AN	CL;O	CL,F;J	G,$14;AN	DL;O	DL,G;q	G,F;q	F,E
A E,r0+16(FP)
M

TEXT ·Fn27174(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2264(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2272(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;BB	G,F;J	F,$7;AZ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn27176(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I(H)(F*2),L;I(H)(F*2),F;I	2(F),F;A	F,F;l(F)(G*1),F;A	L,H;l(H)(G*1),G;J	F,$640;Aa	CL;A$0,E;A$2,H;BI	H,E;O	CL,F;J	G,$639;BB	F,E
A E,r0+16(FP)
M

TEXT ·Fn27194(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;A	H,G;A(G)(F*1),L;K	L,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	G,32a;I-4(L),G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G
A	l0+8(FP),H
a0:I	16(H),E;A$0,(F)(E*1);I	8(H),E;B$0,(F)(E*1);B$0,(F)(G*1);a1:
M

TEXT ·Fn27201(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+2280(SB),L;Q	H,L;A(G)(L*1),L;I	1364(L),S;A$1,(G)(S*1);B	·_consts+2288(SB),S;Q	H,S;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn27079(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;B	·_consts+2280(SB),F
A	l0+8(FP),G
Q	G,F;A$0,(E)(F*1)
M

TEXT ·Fn27217(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	40(H),F;A$8,(E)(F*1);I	32(H),F;B$4294967296,G;B	G,(E)(F*1);I	24(H),F;B$193273528365000,G;B	G,(E)(F*1);A	H,F;A$1,(E)(F*1)
M

TEXT ·Fn27218(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	40(H),F;A$8,(E)(F*1);I	32(H),F;B$4294967296,G;B	G,(E)(F*1);I	24(H),F;B$85899345990000,G;B	G,(E)(F*1);A	H,F;A$0,(E)(F*1)
M

TEXT ·Fn27231(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn29061(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l1+12(FP),G
A	G,G;A(G)(F*1),H;K	H,H;U	a3;B	G,32a;B E,(d);A H,8a;N ·gcasmFwdFn26208(SB)
B	m+0(FP),E
J	40(E),$0;U	a1;a0:
M
a1:B	32(E),F;B	32a,G;A(F)(G*1),L;K	L,L;U	a2;I-4(L),G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G;a2:A$0,(F)(G*1);a3:
M

TEXT ·Fn27235(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),L;J	H,L;U	a1;K	L,L;U	a0
B	E,m+0(FP)
B	F,32a;I-4(L),F;A	F,F;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;B	32a,F;a0:A$0,(G)(F*1);a1:
M

TEXT ·Fn27241(SB),$64-32
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),F;B	F,48a;A	H,G;B(F)(G*1),E;B	E,40a;A$2,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E
A	l0+8(FP),F
Q$8,F;B	48a,G;f	G,F;D(F),F
B	l1+16(FP),G
Af	F,G;B	40a,H;t	H,$1;Az	CL;O	CL,F;Am	F,E;f	G,E;B E,(d);B H,8a;N Hp395(SB);B 16a,E
B E,r0+24(FP)
M

TEXT ·Fn27395(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$2824,H;A(H)(G*1),H;Q$228,H;A	F,F;A(F)(G*1),F;B	·_consts+2296(SB),L;Q(G)(H*1),L;A	L,H;A	F,(G)(H*1);J	F,$2;A$0,E;A$8,F;CMOVLCC	F,E
A E,r0+16(FP)
M

TEXT ·Fn27404(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,F;T	a0;A$8,E
A E,r0+16(FP)
M
a0:Q$2824,H;A(H)(G*1),H;Q$228,H;B	·_consts+2304(SB),L;Q(G)(H*1),L;A	L,H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn27406(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,F;T	a0;A$8,E
A E,r0+16(FP)
M
a0:Q$2824,H;A(H)(G*1),H;Q$228,H;B	·_consts+2312(SB),L;Q(G)(H*1),L;A	L,H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn27414(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,F;T	a0;A$8,E
A E,r0+16(FP)
M
a0:Q$2824,H;B	·_consts+2320(SB),L;Q(G)(H*1),L;A	L,H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn27416(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,F;T	a0;A$8,E
A E,r0+16(FP)
M
a0:Q$2824,H;B	·_consts+2328(SB),L;Q(G)(H*1),L;A	L,H;A(H)(G*1),H;A	F,F;z	H;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn27418(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,F;T	a0;A$8,E
A E,r0+16(FP)
M
a0:Q$2824,H;A(H)(G*1),H;Q$228,H;B	·_consts+2336(SB),L;Q(G)(H*1),L;A	L,H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn2742(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;B	·_consts+320(SB),G;Q	H,G;A$-1,(E)(G*1);B	·_consts+328(SB),G;Q	H,G;A	F,(E)(G*1);B	·_consts+336(SB),F;Q	H,F;A$1,(E)(F*1)
M

TEXT ·Fn2745(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;B	·_consts+344(SB),G;Q	H,G;A	F,(E)(G*1);a0:K	S,S;U	a1;B	·_consts+352(SB),F;Q	H,F;A	S,(E)(F*1);a1:
M

TEXT ·Fn27476(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	G,40a;X	a1;a0:I	1(V),L;A	32a,W;A	L,(S)(W*1)
A	l1+12(FP),F
B	S,G
A	l0+8(FP),H
A	28a,S;a1:K	S,S;Ar	a3;I-1(S),L;A	L,28a;D	L,L;A	F,E;B	L,F;r	F,E;A	E,36a;I	4(H),L;A	L,32a;A(L)(G*1),E;A	E,24a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),G
A	G,L;B	40a,S;A(S)(L*1),W;A	E,Y;y$3,E;A	24a,R;A	R,V;j	E,R;A	36a,Z;q$1,Z;Q	Y,W;K	R,R;T	a2;y$7,Z;A	W,L;w	R12B,(S)(L*1);X	a0;a2:A	W,W;O(S)(W*1),g;Q$-7,R;Aq	R;D	R,F;y	F,Z;D	Z,Z;q$31,R;B	R,F;A$-2,R;An	F,R;q	g,R;w	R10B,(S)(W*1);A(S)(L*1),L;Q	Y,L;A	L,L;O(S)(L*1),W;D	W,W;Av	Z,W;w	R8B,(S)(L*1);X	a0;a3:
M

TEXT ·Fn27486(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;X	a1;a0:I	16(H),L;I	32(H),W;I	40(H),Y;l(G)(Y*1),Y;A	Y,R;q$-256,Y;r$1,Y;I	4(Y),V;j	Y,R;I-4(R),Y;I-1(S),R;A	R,68a;D	R,R;A	F,H;B	R,F;r	F,H;K$1,H;A$0,R;n	Y,R;n	V,Y;A	R,F;f(G)(W*1),F;A	L,H;A	Y,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn27470(SB)
B	m+0(FP),E
B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),H
A	68a,S;a1:K	S,S;AY	a0
M

TEXT ·Fn27496(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	4(H),L;O(L)(G*1),S;K$7,S;T	a0
B	E,m+0(FP)
A$8,F;X	a4;a0:B	G,48a;A	L,44a;A(L)(G*1),E;A	E,36a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),F
A	F,F;B	48a,G;A(G)(F*1),L;A	E,S;y$3,E;A	36a,W;A	W,Y;j	E,W;Q	S,L;K	W,W;T	a1;A	L,E;w$-128,(G)(E*1);X	a2;a1:A	L,E;O(G)(E*1),H;I-7(W),L;Aq	L;D	L,W;B	F,R;B	W,F;A$1,V;y	F,V;D	V,W;q$31,L;B	L,F;A$-2,L;An	F,L;q	H,L;w	SIB,(G)(E*1);A(G)(R*1),E;Q	S,E;A	E,E;O(G)(E*1),H;D	H,H;Av	W,H;w	BL,(G)(E*1);a2:I	1(Y),E;A	44a,F;A	E,(G)(F*1)
M
a3:I-1(F),G;A	G,40a;D	G,F;A$128,G;r	F,G;q$1,G;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn27475(SB)
B	m+0(FP),E
A	l0+8(FP),H
A	40a,F;a4:K	F,F;AY	a3
M

TEXT ·Fn27504(SB),$80-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,64a;K	F,F;U	a2
B	E,m+0(FP)
A	F,l1+12(FP)
I	4(H),F;A	F,60a;A(G)(F*1),E;A	E,56a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),H
A	H,F;B	64a,G;A(G)(F*1),L;A	E,S;y$3,E;A	56a,W;A	W,Y;j	E,W;Q	S,L;K	W,W;T	a0;A	L,L;w$-128,(G)(L*1);X	a1;a0:Q$-7,W;Aq	W;A	L,L;O(G)(L*1),R;D	W,V;B	F,E;B	V,F;A$1,Z;y	F,Z;D	Z,V;q$31,W;B	W,F;A$-2,W;An	F,W;q	W,R;w	R10B,(G)(L*1);A(G)(E*1),L;Q	S,L;A	L,L;O(G)(L*1),W;D	W,W;Av	V,W;w	R8B,(G)(L*1);a1:I	1(Y),L;A	60a,W;A	L,(G)(W*1)
B	m+0(FP),E
A	l1+12(FP),F
A$7,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·Fn27476(SB)
M
a2:I	4(H),F;A	F,60a;A(G)(F*1),E;A	E,52a;A$8,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),F
A	F,F;B	64a,G;A(G)(F*1),F;A	E,L;y$3,E;A	52a,S;A	S,W;j	E,S;Q	L,F;K	S,S;T	a3;A	F,E;w$0,(G)(E*1);X	a4;a3:I-7(S),E;Aq	E;A	F,H;O(G)(H*1),L;q$31,E;B	E,F;A$-2,E;An	F,E;q	E,L;w	SIB,(G)(H*1);a4:I	1(W),E;A	60a,F;A	E,(G)(F*1)
M

TEXT ·Fn27509(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,G;P	L,L;X	a1;a0:A	W,L;a1:I	1(L),W;AT$7,G;AO	G,G;T	a0;K	F,F;U	a2;A	W,52a;I(S)(H*1),G;I(L)(G*1),H;I	1(H),H;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	52a,W;a2:A	W,E
A E,r0+24(FP)
M

TEXT ·Fn27526(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2344(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2352(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;BB	G,F;J	F,$7;AZ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn2753(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(L)(G*1),L;I	4(F),S;A(G)(S*1),S;J	S,L;U	a0;P	G,G;X	a1;a0:A	H,L;A(L)(G*1),H;A	F,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;AJ	DL;O	DL,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn27536(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+2360(SB),L;Q	H,L;O(L)(G*1),L;B	·_consts+2368(SB),W;Q	H,W;O(W)(G*1),W;B	·_consts+2376(SB),Y;Q	Y,H;O(H)(G*1),G;D	L,H;A	F,E;B	H,F;u	F,E;D	W,F;y	F,E;D	E,H;D	G,F;u	F,S;D	S,G;AF(H)(G*1),E
A E,r0+24(FP)
M

TEXT ·Fn27548(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$124,H;B E,(d);A H,8a;N ·gcasmFwdFn26112(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;T	a0;P	E,E;X	a1;a0:A	E,52a;B	G,56a;A	E,H;A$124,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);B	56a,G;A	52a,E;a1:K	E,E;U	a2;I	1(E),F
A	l0+8(FP),H
w	BL,(G)(F*1);A	E,F;w$0,(G)(F*1);a2:
A E,r0+16(FP)
M

TEXT ·Fn2755(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	16(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn30772(SB)
B	m+0(FP),E
J	40(E),$0;U	a0
M
a0:B	32(E),F
A	l0+8(FP),G
A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
A	l0+8(FP),F
Q$8,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn27554(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+2384(SB),F;Q	H,F;B$0,(E)(F*1);B	·_consts+2392(SB),F;Q	H,F;B$0,(E)(F*1);B	·_consts+2400(SB),F;Q	H,F;A$0,(E)(F*1)
M

TEXT ·Fn27557(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;B	·_consts+1640(SB),R;Q	F,R;A(R)(G*1),R;Q$140,R;A(R)(G*1),Y;r$3,Y;q$1,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn27556(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M

TEXT ·Fn2757(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,S;P	L,L;A$1,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn11479(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0
A	l0+8(FP),H
K	H,H;U	a2;K	E,E;T	a2;A	E,60a;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	60a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn27573(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;P	G,G;X	a1;a0:Q$4,G;a1:J	G,$8;U	a2;I(G)(H*1),L;A	L,L;A(F)(L*1),L;K	L,L;U	a0;A	G,36a;I-4(L),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G
A	l0+8(FP),H
X	a0;a2:
M

TEXT ·Fn27603(SB),$88-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn27604(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),F
A	l2+16(FP),S
A	l6+32(FP),L
A	l7+36(FP),W
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn27605(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn27609(SB),$56-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
c	AL,(E);J	W,$8;AG	a0;B	32(E),G;I	4048(F),R;A(R)(G*1),R;A(R)(G*1),R;Q$155,R;l(R)(G*1),G;AA$1336,S,R;Q	F,R;q$7,G;AA$76,G,G;I(G)(R*1),G;I	744(G),G;X	a1;a0:I	7192(H),G;a1:
B	E,m+0(FP)
A	L,l3+20(FP)
A	G,44a;A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn27033(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;A	44a,L;I(L)(E*4),L;A	L,L;A(L)(G*1),L
A	l5+28(FP),S
I	8(S),W;A	L,(G)(W*1)
A	l4+24(FP),L
J	L,$8;AG	a2
A	l1+12(FP),L
I	4048(L),W;A(W)(G*1),W;A(W)(G*1),W;Q$155,W;l(W)(G*1),G
A	l2+16(FP),W
AA$1336,W,W;Q	W,L;q$7,G;AA$76,G,G;I(G)(L*1),G;I	136(G),G;X	a3;a2:
A	l0+8(FP),G
Q$3544,G;a3:A	G,40a;B	F,E
A	l3+20(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn27033(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;A	40a,G;I(G)(E*4),G;A	G,G;A(G)(F*1),G
A	l5+28(FP),L
Q$12,L;A	G,(F)(L*1)
M

TEXT ·Fn27623(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	H,G;u$3,H;K	H,H;U	a0;A	H,H;AF(H)(H*1),H;AF	1(H),H;BSRQ	H,H;f$-32,H;BE	H;P$31,H;X	a1;a0:P	H,H;a1:K	H,H;U	a2;I	2(H),L;D	L,L;A	F,S;B	L,F;A$-2,W;y	F,W;X	a3;a2:A	F,S;P	W,W;a3:B	32(E),F;A	S,L;Q	W,G;A	G,(F)(L*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn27626(SB),$72-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;K	F,F;AY	a0;A$32768,W;X	a1;a0:I(S)(F*2),W;I-2(W),W;A	W,W;l(W)(G*1),W;a1:
A	F,l1+12(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
I	40(H),Y;l(Y)(G*1),Y;I(S)(F*2),R;A	R,R;I	32(H),V;A	Y,Z;r$8,Y;l(R)(G*1),R;B(G)(V*1),G;J	W,$32767;AG	a2;A	L,V;j	F,L;r$6,W;AD	Y,W;r$1,W;I(W)(L*4),L;j	V,F;I	1(F),g;y$2,g;r$6,R;AD	R,Y;r$1,Y;j	Y,g;j	L,Z;A	Z,Y;Q	g,L;f	Y,G;X	a3;a2:j	L,F;I(Z)(F*4),V;I	4(V),V;r$6,R;AD	R,Y;r$1,Y;j	Y,V;A	V,L;a3:
B	E,m+0(FP)
A	H,l0+8(FP)
Q$16,H;B	G,F;A	L,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn27470(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),L
Q$48,L;O(G)(L*1),L;K	L,L;U	a4
A	l3+20(FP),E
A	l2+16(FP),S
I(S)(E*2),H;A	H,H;l(H)(G*1),L;A	L,W;r$4,L;J	E,$3;AZ	R9B;O	R9B,Y;I(Y)(L*1),L;I	4(L),L
A	l1+12(FP),Y
P	F,F;X	a6;a4:
M
a5:Q$2,S;A	R,F;a6:A	S,R;AB	R9B,V;l(R)(G*1),Z;J	F,V;Ak	a7;I-32768(Z),V;Aq	V;D	L,g;A	F,k;B	g,F;u	F,V;Q	Z,V;X	a8;a7:D	L,g;A	F,V;B	g,F;A	Z,k;r	F,Z;j	Z,k;A	k,F;A	V,k;A	F,V;a8:Ad	V,(G)(R*1);I	1(k),R;I-1(E),V;J	V,R;T	a5;l(H)(G*1),E;J	W,$32;Aa	CL;O	CL,F;Q	F,E;Ad	E,(G)(H*1);X	a4

TEXT ·Fn2783(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;w$0,(F);Q$2504,H;B E,(d);A H,8a;N ·Fn14160(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$2520,H;B E,(d);A H,8a;N ·Fn14160(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$2536,H;B E,(d);A H,8a;N ·Fn14160(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn2784(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
Q$2504,H;B E,(d);A H,8a;N ·gcasmFwdFn31597(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$2520,H;B E,(d);A H,8a;N ·gcasmFwdFn31597(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$2536,H;B E,(d);A H,8a;N ·gcasmFwdFn31597(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn28203(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$64;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28209(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28215(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$64;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28221(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28227(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28233(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28239(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28245(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28251(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$16;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28257(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$16;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28267(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$8;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28285(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$4;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28292(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$8;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28300(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$16;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28305(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;P	E,E;P	W,W;X	a1;a0:I(H)(F*2),H;I(S)(L*2),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;O(R)(G*1),R;I(Y)(S*1),V;A	V,V;O(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;z	Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28317(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$64;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$256;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28323(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$256;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28329(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$64;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28335(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28341(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28347(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28353(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28359(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$64;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28365(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28371(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28381(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$16;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28399(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$8;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28406(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$16;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$16;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28414(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$32;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$32;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28419(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q	H,H;Q	S,S;P	E,E;P	W,W;X	a1;a0:I(H)(F*4),H;I(S)(L*4),S;z	E;a1:J	E,$8;U	a4;P	Y,Y;X	a3;a2:I(Y)(H*1),R;A	R,R;l(R)(G*1),R;I(Y)(S*1),V;A	V,V;l(V)(G*1),V;j	V,R;A	R,V;u$31,R;P	R,V;j	R,V;Q	V,W;Q$2,Y;a3:J	Y,$128;T	a2;X	a0;a4:I(W)(W*1),E
A E,r0+24(FP)
M

TEXT ·Fn28534(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$2,L;A$17527,W;A	W,Y;A$17534,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn28533(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn28535(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$4,L;A$17530,W;A	W,Y;A$17535,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn28533(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn28537(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$8,L;A$17531,W;A	W,Y;A$17536,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn28533(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn28539(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$16,L;A$17532,W;A	W,Y;A$17537,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn28533(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn28541(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A$32,L;A$17533,W;A	W,Y;A$17538,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn28533(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn28543(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
BS l1+12(FP),X0
Aj	X1,X1;CVTSL2SS	H,X1;MULSS	X0,X0;BS	·gcf32_461c4000(SB),X2;DIVSS	X2,X0;MULSS	X1,X0;MULSS	X1,X0;BS	·gcf32_3e000000(SB),X1;MULSS	X1,X0
BS X0,r0+16(FP)
M

TEXT ·Fn28545(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;U	a0;Q$-4,G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),H
a0:I	4(H),G;A(G)(F*1),G;K	G,G;U	a1;Q$-4,G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),H
a1:I-4(H),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a2:
M

TEXT ·Fn28552(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	32(H),G;A(E)(G*1),G;I	24(H),L;s(E)(L*1),X0;Q$16,H;s(E)(H*1),X1;I-1(G),E;Aj	X2,X2;BA	F,X2;Aj	X3,X3;BA	E,X3;BO	X3,X2;Ay	X1,X0;AW	X2,X0;AV	X1,X0
s X0,r0+16(FP)
M

TEXT ·Fn28559(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;BS(G)(H*1),X0;Q$4,F;f	G,F;SUBSS(F),X0;Aj	X1,X1;UCOMISS	X0,X1;AR	a0;A$-1,F;X	a1;a0:UCOMISS	X1,X0;AZ	CL;O	CL,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn28576(SB),$32-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	40(H),Y;Q$32,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:Q	H,F;z	E;a1:J	E,L;U	a4;P	Z,Z;X	a3;a2:I(Z)(F*1),g;A	g,g;O(G)(g*1),g;A	g,k;AD	g,g;A	k,k;A	g,g;f	k,R;f	g,V;z	Z;a3:J	Z,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,0a;B	V,8a;B	R,16a;N Hp141(SB);B	0a,E;AO	E,E;B	E,F;B	16a,R;B	8a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28577(SB),$32-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	44(H),Y;Q$36,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:Q	H,F;z	E;a1:J	E,L;U	a4;P	Z,Z;X	a3;a2:I(Z)(F*1),g;A	g,g;O(G)(g*1),g;A	g,k;AD	g,g;A	k,k;A	g,g;f	k,R;f	g,V;z	Z;a3:J	Z,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,0a;B	V,8a;B	R,16a;N Hp141(SB);B	0a,E;AO	E,E;B	E,F;B	16a,R;B	8a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28578(SB),$32-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	48(H),Y;Q$36,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:Q	H,F;z	E;a1:J	E,L;U	a4;P	Z,Z;X	a3;a2:I(Z)(F*1),g;A	g,g;O(G)(g*1),g;A	g,k;AD	g,g;A	k,k;A	g,g;f	k,R;f	g,V;z	Z;a3:J	Z,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,0a;B	V,8a;B	R,16a;N Hp141(SB);B	0a,E;AO	E,E;B	E,F;B	16a,R;B	8a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28581(SB),$160-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	40(H),L;I	32(H),S;I	40(F),W;Q$32,F;I	16(H),Y;A(Y)(G*1),Y;A	Y,116a;I	24(H),Y;A(Y)(G*1),E;A	E,112a;A(L)(G*1),L;A	L,104a;A(S)(G*1),L;A	L,128a;A(W)(G*1),L;A	L,100a;A(F)(G*1),F;A	F,124a;A$16,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	E,96a;A	116a,E;A$16,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	E,88a;A	96a,F;A	F,G;y$4,F;A	E,L;y$4,E;A	116a,W;A	W,S;j	E,S;A	112a,Y;A	Y,R;j	F,R;K	S,S;AY	a0;P	E,E;X	a1;a0:A	R,92a;A	S,108a;j	S,W;A	104a,G;I(G)(W*1),H;A	100a,G;Q	W,G
B	m+0(FP),E
A	128a,F;A	124a,L;A	S,W;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28574(SB);B 32a,E;A	96a,G;A	88a,L;A	108a,S;A	116a,W;A	112a,Y;A	92a,R;a1:K	R,R;Ar	a2;B	E,144a;j	R,Y;A	128a,F;A	Y,G;AD	F,Y;A	104a,V;I(V)(Y*1),H;A	124a,L;AD	L,G;A	100a,V;Q	V,G;j	S,W
B	m+0(FP),E
A	G,S;A	R,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28574(SB);B 32a,E;B	144a,G;f	G,E;A	96a,G;A	88a,L;a2:K	G,G;A$0,R;AH	G,R;A	R,72a;K	L,L;A$0,G;AH	L,G;A	G,132a;A	124a,L
B	m+0(FP),V
A	128a,F;A	100a,Z;A	104a,g;P	H,H;X	a4;a3:A	F,G;y$4,G;A	L,S;y$4,S;Q	G,g;Q	S,Z;z	H;A	k,G;a4:J	H,R;U	a7;A	Z,80a;A	g,84a;A	H,76a;P	S,S;X	a6;a5:B	E,136a;A	S,120a;I(S)(g*1),H;Q	Z,S;B	V,E;A$16,W;A	W,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28574(SB);B 32a,E;B	136a,G;f	G,E;A	120a,S;Q$16,S;A	128a,F;A	132a,G;A	76a,H;A	124a,L;A	72a,R
B	m+0(FP),V
A	80a,Z;A	84a,g;a6:A	G,k;y$4,G;J	S,G;T	a5;X	a3;a7:
B E,r0+16(FP)
M

TEXT ·Fn28584(SB),$56-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	40(H),Y;Q$32,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;Q	F,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:I(g)(H*2),F;z	E;A	Z,Y;a1:J	E,L;U	a4;A	Y,Z;A	F,g;X	a3;a2:A	F,k;l(G)(k*1),k;A	k,4a;AD	k,k;A	k,0a;A	4a,k;A	k,k;B	k,24a;A	0a,k;A	k,k;B	k,16a;B	24a,k;f	k,R;B	16a,k;f	k,V;Q$2,F;AK	Y;a3:K	Y,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,8a;B	V,32a;B	R,40a;N Hp141(SB);B	8a,E;AO	E,E;B	E,F;B	40a,R;B	32a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28585(SB),$56-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	44(H),Y;Q$36,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;Q	F,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:I(g)(H*2),F;z	E;A	Z,Y;a1:J	E,L;U	a4;A	Y,Z;A	F,g;X	a3;a2:A	F,k;l(G)(k*1),k;A	k,4a;AD	k,k;A	k,0a;A	4a,k;A	k,k;B	k,24a;A	0a,k;A	k,k;B	k,16a;B	24a,k;f	k,R;B	16a,k;f	k,V;Q$2,F;AK	Y;a3:K	Y,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,8a;B	V,32a;B	R,40a;N Hp141(SB);B	8a,E;AO	E,E;B	E,F;B	40a,R;B	32a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28586(SB),$56-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	48(H),Y;Q$36,H;A(G)(H*1),H;AD	H,L;Q(G)(Y*1),L;Q	L,F;Q	F,F;K	W,W;A$0,L;AH	W,L;K	S,S;A$0,Y;AH	S,Y;P	E,E;P	R,R;P	V,V;X	a1;a0:I(g)(H*2),F;z	E;A	Z,Y;a1:J	E,L;U	a4;A	Y,Z;A	F,g;X	a3;a2:A	F,k;l(G)(k*1),k;A	k,4a;AD	k,k;A	k,0a;A	4a,k;A	k,k;B	k,24a;A	0a,k;A	k,k;B	k,16a;B	24a,k;f	k,R;B	16a,k;f	k,V;Q$2,F;AK	Y;a3:K	Y,Y;T	a2;X	a0;a4:AD	S,W;D	W,F;AO	F,F;T	a5;B	F,8a;B	V,32a;B	R,40a;N Hp141(SB);B	8a,E;AO	E,E;B	E,F;B	40a,R;B	32a,V;a5:U	a6;Af	R,R;B	R,E;P	G,G;BJ	F;Am	E,V;B	V,E;P	G,G;BJ	F
B E,r0+32(FP)
M
a6:N	Tdiv(SB);AI	E,E

TEXT ·Fn28590(SB),$160-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	40(H),L;I	32(H),S;I	40(F),W;Q$32,F;I	16(H),Y;A(Y)(G*1),Y;A	Y,116a;I	24(H),Y;A(Y)(G*1),E;A	E,112a;A(L)(G*1),L;A	L,104a;A(S)(G*1),L;A	L,128a;A(W)(G*1),L;A	L,100a;A(F)(G*1),F;A	F,124a;A$16,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	E,96a;A	116a,E;A$16,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	E,88a;A	96a,F;A	F,G;y$4,F;A	E,L;y$4,E;A	116a,W;A	W,S;j	E,S;A	112a,Y;A	Y,R;j	F,R;K	S,S;AY	a0;P	E,E;X	a1;a0:A	R,92a;A	S,108a;j	S,W;A	104a,G;I(G)(W*1),H;A	100a,G;Q	W,G
B	m+0(FP),E
A	128a,F;A	124a,L;A	S,W;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28589(SB);B 32a,E;A	96a,G;A	88a,L;A	108a,S;A	116a,W;A	112a,Y;A	92a,R;a1:K	R,R;Ar	a2;B	E,144a;j	R,Y;A	128a,F;A	Y,G;AD	F,Y;A	104a,V;I(V)(Y*1),H;A	124a,L;AD	L,G;A	100a,V;Q	V,G;j	S,W
B	m+0(FP),E
A	G,S;A	R,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28589(SB);B 32a,E;B	144a,G;f	G,E;A	96a,G;A	88a,L;a2:K	G,G;A$0,R;AH	G,R;A	R,72a;K	L,L;A$0,G;AH	L,G;A	G,132a;A	124a,L
B	m+0(FP),V
A	128a,F;A	100a,Z;A	104a,g;P	H,H;X	a4;a3:A	F,G;y$4,G;A	L,S;y$4,S;Q	G,g;Q	S,Z;z	H;A	k,G;a4:J	H,R;U	a7;A	Z,80a;A	g,84a;A	H,76a;P	S,S;X	a6;a5:B	E,136a;A	S,120a;I(S)(g*1),H;Q	Z,S;B	V,E;A$16,W;A	W,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn28575(SB);B 32a,E;B	136a,G;f	G,E;A	120a,S;Q$16,S;A	128a,F;A	132a,G;A	76a,H;A	124a,L;A	72a,R
B	m+0(FP),V
A	80a,Z;A	84a,g;a6:A	G,k;y$4,G;J	S,G;T	a5;X	a3;a7:
B E,r0+16(FP)
M

TEXT ·Fn2901(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$1167088121787636990,G;B	G,(E)(F*1);A	H,F;B$-1167088121787636991,G;B	G,(E)(F*1)
M

TEXT ·Fn29057(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	56(H),G;A(G)(F*1),L;K	L,L;U	a0
A	H,l0+8(FP)
A	G,36a;I-4(L),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G
A	l0+8(FP),H
a0:A$0,(F)(G*1);I	48(H),G;A(G)(F*1),L;K	L,L;U	a1;A	G,36a;I-4(L),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	36a,G;a1:A$0,(F)(G*1)
M

TEXT ·Fn29070(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2128(SB),G;Q	H,G;A(F)(G*1),G;Q$68,G;O(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:I	448(H),G;O(G)(F*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:B	·_consts+2408(SB),G;Q	H,G;A(F)(G*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn29081(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;B	·_consts+2416(SB),G;Q	H,G;O(G)(E*1),G;A	F,F;A	G,(E)(F*1);B	·_consts+2424(SB),F;Q	H,F;O(F)(E*1),F;A	S,G;A	F,(E)(G*1)
M

TEXT ·Fn29090(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:I	16(H),G;O(F)(G*1),G;Ag$0,G;Ac	a1;P	F,F;X	a2;a1:I	32(H),G;A(G)(F*1),F;K	F,F;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn29093(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2128(SB),G;Q	H,G;A(F)(G*1),G;Q$67,G;O(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:I	447(H),G;O(G)(F*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:B	·_consts+2408(SB),G;Q	H,G;A(F)(G*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn29100(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I-1(F),G;O	DL,G;B	32(E),L;J	G,$7;AR	a0;P	F,F;X	a2;a0:I(H)(F*4),F;I	216(F),F;A	F,F;A(F)(L*1),F;J	F,$-1;T	a1;P	F,F;X	a2;a1:I(H)(F*4),F;I	396(F),F;A	F,F;A(F)(L*1),F;a2:K	F,F;T	a3;P	E,E
A E,r0+24(FP)
M
a3:I(F)(S*4),F;I	1388(F),F;A	F,F;A(F)(L*1),E
A E,r0+24(FP)
M

TEXT ·Fn29111(SB),$72-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;K	F,F;AY	a0;A$32768,W;X	a1;a0:I(S)(F*2),W;I-2(W),W;A	W,W;l(W)(G*1),W;a1:
A	F,l1+12(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
I	40(H),Y;l(Y)(G*1),Y;I(S)(F*2),R;A	R,R;I	32(H),V;A	Y,Z;r$8,Y;l(R)(G*1),R;B(G)(V*1),G;J	W,$32767;AG	a2;A	L,V;j	F,L;r$6,W;AD	Y,W;r$1,W;I(W)(L*4),L;j	V,F;I	1(F),g;y$2,g;r$6,R;AD	R,Y;r$1,Y;j	Y,g;j	L,Z;A	Z,Y;Q	g,L;f	Y,G;X	a3;a2:j	L,F;I(Z)(F*4),V;I	4(V),V;r$6,R;AD	R,Y;r$1,Y;j	Y,V;A	V,L;a3:
B	E,m+0(FP)
A	H,l0+8(FP)
Q$16,H;B	G,F;A	L,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn27470(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),L
Q$48,L;O(G)(L*1),L;K	L,L;U	a4
A	l3+20(FP),E
I-1(E),H
A	l2+16(FP),S
I(S)(E*2),L;A	L,L;l(L)(G*1),W;A	W,Y;r$4,W;J	H,$1;A$1,R;CMOVLLE	R,H;J	E,$3;Az	AL;O	AL,E;I(E)(W*1),E;I	4(E),E
A	l1+12(FP),W
P	F,F;X	a6;a4:
M
a5:Q$2,S;A	R,F;a6:A	S,R;AB	R8B,V;l(R)(G*1),Z;J	F,V;Ak	a7;I-32768(Z),V;Aq	V;D	E,g;A	F,k;B	g,F;u	F,V;Q	Z,V;X	a8;a7:D	E,g;A	F,V;B	g,F;A	Z,k;r	F,Z;j	Z,k;A	k,F;A	V,k;A	F,V;a8:Ad	V,(G)(R*1);I	1(k),R;J	H,R;T	a5;l(L)(G*1),E;J	Y,$32;Aa	CL;O	CL,F;Q	F,E;Ad	E,(G)(L*1);X	a4

TEXT ·Fn29123(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;A	H,G;A(G)(F*1),L;K	L,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	G,32a;I-4(L),G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G
A	l0+8(FP),H
a0:I	16(H),E;B$0,(F)(E*1);I	8(H),E;B$0,(F)(E*1);B$0,(F)(G*1);a1:
M

TEXT ·Fn29164(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),L;K	L,L;U	a0
A	H,l0+8(FP)
A	G,36a;I-4(L),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G
A	l0+8(FP),H
a0:A$0,(F)(G*1);A	H,G;A(G)(F*1),L;K	L,L;U	a1;B	G,40a;I-4(L),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	40a,G;a1:A$0,(F)(G*1)
M

TEXT ·Fn29165(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A	H,H;A(G)(H*1),H;B	·_consts+2432(SB),S;Q	F,S;O(G)(S*1),S;BK	H;Q(G)(L*1),H;D	H,G;D	S,F;A$1,H;y	F,H;D	H,H;AF(G)(H*1),E;u	F,E
A E,r0+16(FP)
M

TEXT ·Fn29166(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),L;Q$8,H;A(G)(H*1),H;B	·_consts+2440(SB),S;Q	F,S;O(G)(S*1),S;BK	H;Q(G)(L*1),H;D	H,G;D	S,F;A$1,H;y	F,H;D	H,H;AF(G)(H*1),E;u	F,E
A E,r0+16(FP)
M

TEXT ·Fn29172(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	·_consts+2432(SB),G;Q	H,G;f	32(E),G;D	H,H;A	F,E;B	H,F;A$1,L;y	F,L;O(G),G;K$1375872,L;U	a0;Q$-2,G;D	G,F;u	F,E;X	a1;a0:Q$-2,G;Aq	G;D	G,F;y	F,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn29173(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	·_consts+2440(SB),G;Q	H,G;f	32(E),G;D	H,H;A	F,E;B	H,F;A$1,L;y	F,L;O(G),G;K$2686720,L;U	a0;Q$-2,G;D	G,F;u	F,E;X	a1;a0:Q$-2,G;Aq	G;D	G,F;y	F,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn29216(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+2448(SB),F;Q	H,F;A(E)(F*1),F;K	F,F;T	a0;I	12(H),F;A	F,G;P	L,L;X	a2;a0:I	8(H),F;A$0,(E)(F*1)
M
a1:A	L,S;r$1,S;A	S,W;P$-2097792136,S;A	F,Y;I	1(L),R;Q$4,F;K$1,L;n	S,W;A	W,S;r$1,W;A	W,V;P$-2097792136,W;K$1,S;n	W,V;A	V,S;r$1,V;A	V,W;P$-2097792136,V;K$1,S;n	V,W;A	W,S;r$1,W;A	W,V;P$-2097792136,W;K$1,S;n	W,V;A	V,S;r$1,V;A	V,W;P$-2097792136,V;K$1,S;n	V,W;A	W,S;r$1,W;A	W,V;P$-2097792136,W;K$1,S;n	W,V;A	V,S;r$1,V;A	V,W;P$-2097792136,V;K$1,S;n	V,W;A	W,S;r$1,W;A	W,V;P$-2097792136,W;K$1,S;n	W,V;A	V,(E)(Y*1);A	R,L;a2:J	L,$256;T	a1;P	F,F;X	a4;a3:Q$4,G;z	F;a4:J	F,$256;U	a7;I(H)(F*4),L;I	12(L),L;A	L,L;A(E)(L*1),L;A$1024,S;X	a6;a5:O	SIB,W;I(H)(W*4),W;I	12(W),W;A	W,W;r$8,L;P(E)(W*1),L;I(G)(S*1),W;A	W,W;A	L,(E)(W*1);Q$1024,S;a6:J	S,$8192;T	a5;X	a3;a7:B	·_consts+2448(SB),F;Q	H,F;A$1,(E)(F*1);X	a0

TEXT ·Fn29236(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$11;AG	a0;B	32(E),F;B	·_consts+2456(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn29260(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	112(H),G;A	F,(E)(G*1);B	·_consts+2464(SB),G;Q	F,G;A(G)(E*1),G;I	116(H),L;A	G,(E)(L*1);I	92(H),G;A$1,(E)(G*1);B	·_consts+2472(SB),G;Q	G,F;A(F)(E*1),F;I	120(H),G;A	F,(E)(G*1)
M

TEXT ·Fn29289(SB),$104-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
c	AL,(E);A	Y,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn29291(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),L
A	l6+32(FP),W
A	W,W;A	E,(L)(W*1);A	80(G),H;I-16(H),W;A	W,80(G)
A	l4+24(FP),S
I	8(S),W;O(L)(W*1),W;J	W,$4;T	a0;P	F,F;X	a4;a0:I	24(S),Y;f	L,Y;I	12(S),R
A	l2+16(FP),V
I	2(V),Z;l(Z)(L*1),Z;A	S,g;A(L)(g*1),g;I	2(g),k;l(k)(L*1),k;j	k,Z;A	Z,84a;I-2(H),k;A	V,V;A	g,g;I-4(H),F;v	Z,S;u$15,S;P	S,Z;D(Y),Y;B	Y,88a;A(R)(L*1),R;A	84a,Y;Ad	Y,(L)(k*1);l(V)(L*1),Y;l(g)(L*1),V;j	V,Y;v	Y,V;u$15,V;A	Y,g;P	V,Y;Ad	g,(L)(F*1);j	S,Z;j	V,Y;K	W,W;U	a3;J	W,$1;T	a1;v	Z,F;v	Y,L;Q	L,F;u$2,F;X	a4;a1:J	W,$3;T	a2;v	Z,L;v	Y,S;I(S)(L*1),F;u$3,F;X	a4;a2:P	F,F;X	a4;a3:A	E,80a;A	H,76a;Q$-4,H
A	l4+24(FP),S
Q$16,S;B	G,E;A	R,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn29264(SB);D 24a,E;D	E,F;B	88a,G;Af	G,F;f$8192,F;AT$14,F;A	80a,E
B	m+0(FP),G
A	76a,H;a4:A	H,80(G);Q	F,E
A E,r0+40(FP)
M
a5:P	E,E
A E,r0+40(FP)
M

TEXT ·Fn29292(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;Q$16,H;A(G)(H*1),H;A	F,S;f	G,S;v(S),S;Q$2,F;f	G,F;v(F),F;u$3,S;AD	S,H;Q(G)(L*1),H;u$3,F;I(H)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn29318(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	2(H),L;f	G,L;v(L),L;I	2(F),S;f	G,S;v(S),S;j	S,L;A	H,H;f	G,H;v(H),H;A	F,F;f	G,F;v(F),F;j	F,H;AD	L,L;AD	H,H;I(L)(H*1),E
A E,r0+16(FP)
M

TEXT ·Fn29342(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;l(F)(E*1),G;Q$2,H;l(H)(E*1),H;y$3,G;q$65528,G;y$19,H;AE	H,G;A	G,(E)(F*1)
M

TEXT ·Fn29381(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2480(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2488(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;BB	G,F;J	F,$7;AZ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn29391(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+2496(SB),L;Q	H,L;O(L)(G*1),L;B	·_consts+2504(SB),W;Q	H,W;O(W)(G*1),W;B	·_consts+2512(SB),Y;Q	Y,H;O(H)(G*1),G;D	L,H;A	F,E;B	H,F;u	F,E;D	W,F;y	F,E;D	E,H;D	G,F;u	F,S;D	S,G;AF(H)(G*1),E
A E,r0+24(FP)
M

TEXT ·Fn29400(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),L;K	L,L;U	a1;I	20(H),L;A(L)(F*1),S;K	S,S;U	a0
B	E,m+0(FP)
B	G,40a;A	L,36a;I-4(S),G;A	G,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	40a,G;A	36a,L;a0:A$0,(F)(G*1);A$0,(F)(L*1);a1:
M

TEXT ·Fn29431(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;A(L)(G*1),L;Q$236,L;A(L)(G*1),L;A	L,60a;A	L,W;B	·_consts+2520(SB),Y;Q	H,Y;A(W)(G*1),W;A	W,56a;O(G)(Y*1),S;A	S,68a;A$-1,F;X	a1;a0:B	G,E;A	60a,L;A	68a,S;A	56a,W;A	64a,F;a1:A	W,G;u$31,W;AE	G,W;J	F,W;U	a2;z	F;A	F,64a;A	L,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn29253(SB);D 24a,E;K	E,E;U	a2
B	m+0(FP),G
B	32(G),L;I	172(E),W;A(L)(W*1),L;J	L,$1;T	a0;A	64a,E;X	a3;a2:A$-1,E;a3:
A E,r0+16(FP)
M

TEXT ·Fn29438(SB),$120-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	204(F),W;A(W)(G*1),W;Q$12,W;A(W)(G*1),W;Q$200,S;B	·_consts+2528(SB),Y;Q	F,Y;B	·_consts+2536(SB),R;Q	F,R;A(S)(G*1),S;s(G)(Y*1),X1;s(G)(R*1),X2;K	W,W;T	a0;Aj	X1,X1;X	a6;a0:
B	E,m+0(FP)
A	L,l3+20(FP)
A	S,60a;s	X1,96a;s	X2,88a;I	32(W),S;f	G,S;I	8(W),Y;s(G)(Y*1),X0;Q$184,W;s(G)(W*1),X1;s	X1,80a;BO	X1,X0;AW(S),X0;s	X0,64a;A	L,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn29426(SB);s 16a,X0;s	64a,X1;s	80a,X2;BO	X2,X1;s	·gcf64_fff0000000000000(SB),X2;AU	X2,X0;T	a1;JPS	a1;s	·gcf64_7ff0000000000000(SB),X2;X	a2;a1:SQRTSD	X0,X2;B	X2,F;BTRQ$63,F;B	F,X2;a2:s	X2,72a
B	m+0(FP),E
B	32(E),F
A	l3+20(FP),G
I	32(G),H;Q$8,G;s(F)(H*1),X0;s(F)(G*1),X3;Aj	X4,X4;AU	X1,X4;AR	a3;s	·gcf64_beb0c6f7a0b5ed8d(SB),X4;X	a4;a3:s	·gcf64_3eb0c6f7a0b5ed8d(SB),X4;a4:s	X1,104a;AW	X3,X0;AV	X1,X4;BO	X4,X0;A	60a,F;Aj	X1,X1;BA	F,X1;s	·gcf64_4059000000000000(SB),X2;BO	X2,X1;B E,(d);s X0,8a;s X1,16a;N ·gcasmFwdFn37887(SB);s 24a,X0;s	104a,X2;AW	X0,X2;s	72a,X3;AW	X2,X3;s	88a,X2;AU	X2,X3;AG	a5;Ah	X3,X2;a5:s	96a,X1;AU	X3,X1;AG	a6;Ah	X2,X1;a6:Ah	X1,X0
s X0,r0+24(FP)
M

TEXT ·Fn29457(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	40(H),F;s(E)(F*1),X1;I	32(H),F;s(E)(F*1),X2;I	56(H),F;s(E)(F*1),X3;Ay	X2,X1;s	·gcf64_3f847ae147ae147b(SB),X4;AU	X4,X2;AR	a1;I	16(H),F;s(E)(F*1),X5;s	·gcf64_3eb0c6f7a0b5ed8d(SB),X6;AV	X2,X6;BO	X6,X5;s	·gcf64_4014000000000000(SB),X2;AU	X5,X2;AR	a0;I	80(H),F;s(E)(F*1),X2;Ah	X3,X5;Ay	X2,X5;X	a2;a0:Ah	X3,X5;X	a2;a1:Ah	X3,X5;a2:AU	X4,X1;AR	a3;I	16(H),F;f	E,F;s	·gcf64_3ff0000000000000(SB),X2;Ay	X5,X2;s	·gcf64_4059000000000000(SB),X4;AW	X2,X4;s	·gcf64_bf747ae147ae147b(SB),X2;AW	X4,X2;s	·gcf64_bfd0000000000000(SB),X4;AW	X1,X4;BO(F),X4;s	·gcf64_3ff0000000000000(SB),X1;AV	X4,X1;AV	X1,X2;X	a4;a3:s	·gcf64_3ff0000000000000(SB),X2;a4:s	·gcf64_3fe8000000000000(SB),X1;AU	X1,X2;AG	a5;s	·gcf64_3fe8000000000000(SB),X2;a5:I	64(H),F;s(E)(F*1),X1;Ay	X1,X3;AU	X2,X3;AG	a6;Ah	X3,X2;a6:Ah	X2,X0
s X0,r0+16(FP)
M

TEXT ·Fn295(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	88(H),G;O(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	G,36a;Q$80,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:Q$48,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn29501(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2544(SB),G;Q	H,G;O(G)(F*1),G;A	H,L;B	·_consts+2552(SB),S;Q	S,H;O(H)(F*1),H;Q(F)(L*1),H;Q$256,H;O(H)(F*1),F;q$254,F;K$253,G;AJ	DL;O	DL,E;J	F,$2;AJ	CL;O	CL,F;AE	F,E
A E,r0+16(FP)
M

TEXT ·Fn29578(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2560(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2568(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;BB	G,F;J	F,$7;AZ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn29608(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;B(H)(G*1),H;A	F,F;B(F)(G*1),F;t	F,H;BH	CL;Az	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn29629(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+2576(SB),G;Q	H,G;O(G)(F*1),G;B	·_consts+2584(SB),L;Q	L,H;O(H)(F*1),F;J	F,G;BB	G,F;J	F,$7;AZ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn29665(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-1(H),F;J	F,$2;AG	a0;B	32(E),F;B	·_consts+2592(SB),G;I(G)(H*4),G;I-4(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn29668(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I(H)(F*4),G;I	132(G),G;A	G,G;q$31,S;B	S,F;A$-2,H;An	F,H;q	H,(E)(G*1)
M

TEXT ·Fn29670(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+2600(SB),L;Q	H,L;w$0,(G)(L*1);B	·_consts+2608(SB),L;Q	H,L;Ad$0,(G)(L*1);Q$9796,H;P	F,F;A$160,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
M

TEXT ·Fn29694(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	496(H),F;B$0,(E)(F*1);I	488(H),F;B$0,(E)(F*1);I	480(H),F;B$0,(E)(F*1)
M

TEXT ·Fn29749(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+2616(SB),L;Q	H,L;O(L)(G*1),L;B	·_consts+2624(SB),W;Q	H,W;O(W)(G*1),W;B	·_consts+2632(SB),Y;Q	Y,H;O(H)(G*1),G;D	L,H;A	F,E;B	H,F;u	F,E;D	W,F;y	F,E;D	E,H;D	G,F;u	F,S;D	S,G;AF(H)(G*1),E
A E,r0+24(FP)
M

TEXT ·Fn298(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	100(H),G;f	E,G;D(G),G;I	8(F),H;A$4,(E)(H*1);A	F,F;B	G,(E)(F*1)
M

TEXT ·Fn29806(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,G;A(E)(G*1),G;I	4(H),L;f	E,L;D(L),L;I	8(H),S;A(E)(S*1),F;Af	L,L;AT	F,L;j	L,G;Q$12,H;A	G,G;AC$8,G;AT	F,G;A	G,(E)(H*1)
M

TEXT ·Fn29823(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	52(F),G;A$18810,(E)(G*1);I	48(F),G;A$18811,(E)(G*1);I	44(F),G;A$18812,(E)(G*1);Q$40,F;A	H,(E)(F*1)
M

TEXT ·Fn29845(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;A(G)(L*1),W;K	W,W;T	a0;I	8(H),W;A	S,(G)(W*1);A	F,(G)(L*1);I	4(H),F;A$0,(G)(F*1);a0:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn29851(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	12(H),G;A(F)(G*1),G;K	G,G;AY	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	80(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),H
a0:I	80(H),E;A$0,(F)(E*1);a1:
M

TEXT ·Fn29872(SB),$24-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	80(E),L;A	L,4a;I-64(L),W;I	16(H),Y;f	G,Y;v(Y),Y;A	H,R;f	G,R;v(R),R;I(Y)(R*1),V;A	V,8a;I	8(H),Z;f	G,Z;v(Z),Z;I	24(H),g;f	G,g;v(g),g;AA$20091,Z,k;u$16,k;Q	Z,k;AA$35468,g,E;u$16,E;Q	k,E;I-52(L),k;j	E,V;A	V,(G)(k*1);j	Y,R;AA$35468,Z,Y;u$16,Y;AA$20091,g,V;u$16,V;Q	g,V;j	V,Y;I-56(L),V;A	R,Z;j	Y,R;A	R,(G)(V*1);I-60(L),R;Q	Z,Y;A	Y,(G)(R*1);A	W,W;A	8a,Y;Q	Y,E;A	E,(G)(W*1);I	18(H),E;f	G,E;v(E),E;I	2(H),W;f	G,W;v(W),W;I(W)(E*1),Y;I	10(H),R;f	G,R;v(R),R;I	26(H),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-36(L),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	E,W;AA$35468,R,E;u$16,E;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,E;I-40(L),Y;A	W,R;j	E,W;A	W,(G)(Y*1);I-44(L),W;Q	R,E;A	E,(G)(W*1);I-48(L),E;I(Z)(k*1),W;A	W,(G)(E*1);I	20(H),E;f	G,E;v(E),E;I	4(H),W;f	G,W;v(W),W;I(E)(W*1),Y;I	12(H),R;f	G,R;v(R),R;I	28(H),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-20(L),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	E,W;AA$35468,R,E;u$16,E;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,E;I-24(L),Y;A	W,R;j	E,W;A	W,(G)(Y*1);I-28(L),W;Q	R,E;A	E,(G)(W*1);I-32(L),E;I(Z)(k*1),W;A	W,(G)(E*1);I	6(H),E;f	G,E;v(E),E;I	22(H),W;f	G,W;v(W),W;A	E,Y;j	W,E;I	14(H),R;f	G,R;v(R),R;I	30(H),V;f	G,V;v(V),V;AA$35468,R,Z;u$16,Z;AA$20091,V,g;u$16,g;Q	V,g;j	g,Z;I-8(L),g;A	E,k;j	Z,E;A	E,(G)(g*1);I-12(L),E;Q	k,Z;A	Z,(G)(E*1);I(Y)(W*1),E;AA$20091,R,W;u$16,W;Q	R,W;AA$35468,V,Y;u$16,Y;Q	Y,W;I-4(L),Y;A	E,R;j	W,E;A	E,(G)(Y*1);I-16(L),E;Q	R,W;A	W,(G)(E*1);P	W,W;X	a1;a0:Q$4,W;Q$32,F
A	l0+8(FP),H
A	4a,L
A	l2+16(FP),S
a1:A	F,Y;O(Y)(G*1),R;I(W)(L*1),V;I-64(V),V;I(W)(L*1),Z;I-48(Z),Z;A	Z,Z;A(Z)(G*1),Z;I(W)(L*1),g;I-16(g),g;A	g,g;A(G)(g*1),g;AA$20091,Z,k;u$16,k;Q	Z,k;AA$35468,g,E;u$16,E;Q	k,E;A	V,V;A(V)(G*1),V;I(W)(L*1),k;I-32(k),k;A	k,k;A(G)(k*1),k;I(k)(V*1),H;I(H)(E*1),S;I	4(S),S;u$3,S;Q	R,S;I	1(F),R;A	R,R;AA$35468,Z,Z;u$16,Z;AA$20091,g,L;u$16,L;Q	g,L;j	L,Z;j	k,V;I(V)(Z*1),L;I	4(L),L;u$3,L;I	2(F),g;A	g,g;j	Z,V;Q$4,V;u$3,V;I	3(F),Z;A	Z,Z;j	E,H;I	4(H),E;u$3,E;K	S,S;A$0,H;AH	S,H;J	H,$255;A$255,S;Al	S,H;w	BL,(G)(Y*1);O(R)(G*1),H;Q	L,H;K	H,H;A$0,L;AH	H,L;J	L,$255;Al	S,L;w	SIB,(G)(R*1);O(g)(G*1),H;Q	V,H;K	H,H;A$0,L;AH	H,L;J	L,$255;Al	S,L;w	SIB,(G)(g*1);O(Z)(G*1),H;Q	H,E;K	E,E;A$0,H;AH	E,H;J	H,$255;Al	S,H;w	BL,(G)(Z*1);J	W,$12;T	a0
A	l2+16(FP),E
K	E,E;U	a2
A	l0+8(FP),E
I	32(E),F
B	m+0(FP),H
A	80(H),H;A	H,0a;I-64(H),L;I	48(E),W;f	G,W;v(W),W;A	F,F;f	G,F;v(F),F;I(F)(W*1),Y;I	40(E),R;f	G,R;v(R),R;I	56(E),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-52(H),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	W,F;AA$35468,R,W;u$16,W;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,W;I-56(H),Y;A	F,R;j	W,F;A	F,(G)(Y*1);I-60(H),F;Q	R,W;A	W,(G)(F*1);A	L,F;I(Z)(k*1),L;A	L,(G)(F*1);I	50(E),F;f	G,F;v(F),F;I	34(E),L;f	G,L;v(L),L;I(F)(L*1),W;I	42(E),Y;f	G,Y;v(Y),Y;I	58(E),R;f	G,R;v(R),R;AA$20091,Y,V;u$16,V;Q	Y,V;AA$35468,R,Z;u$16,Z;Q	Z,V;I-36(H),Z;A	W,g;j	V,W;A	W,(G)(Z*1);j	F,L;AA$35468,Y,F;u$16,F;AA$20091,R,W;u$16,W;Q	R,W;j	W,F;I-40(H),W;A	L,Y;j	F,L;A	L,(G)(W*1);I-44(H),L;Q	Y,F;A	F,(G)(L*1);I-48(H),F;I(V)(g*1),L;A	L,(G)(F*1);I	52(E),F;f	G,F;v(F),F;I	36(E),L;f	G,L;v(L),L;I(F)(L*1),W;I	44(E),Y;f	G,Y;v(Y),Y;I	60(E),R;f	G,R;v(R),R;AA$20091,Y,V;u$16,V;Q	Y,V;AA$35468,R,Z;u$16,Z;Q	Z,V;I-20(H),Z;A	W,g;j	V,W;A	W,(G)(Z*1);j	F,L;AA$35468,Y,F;u$16,F;AA$20091,R,W;u$16,W;Q	R,W;j	W,F;I-24(H),W;A	L,Y;j	F,L;A	L,(G)(W*1);I-28(H),L;Q	Y,F;A	F,(G)(L*1);I-32(H),F;I(V)(g*1),L;A	L,(G)(F*1);I	38(E),F;f	G,F;v(F),F;I	54(E),L;f	G,L;v(L),L;A	F,W;j	L,F;I	46(E),Y;f	G,Y;v(Y),Y;Q$62,E;f	G,E;v(E),E;AA$35468,Y,R;u$16,R;AA$20091,E,V;u$16,V;Q	E,V;j	V,R;I-8(H),V;A	F,Z;j	R,F;A	F,(G)(V*1);I-12(H),F;Q	Z,R;A	R,(G)(F*1);I(W)(L*1),F;AA$20091,Y,L;u$16,L;Q	Y,L;AA$35468,E,E;u$16,E;Q	L,E;I-4(H),L;A	F,W;j	E,F;A	F,(G)(L*1);I-16(H),F;Q	W,E;A	E,(G)(F*1)
A	l1+12(FP),E
Q$4,E;P	F,F;X	a4;a2:
M
a3:Q$4,F;Q$32,E;A	0a,H;a4:A	F,12a;A	E,L;O(L)(G*1),W;I(F)(H*1),Y;I-64(Y),Y;I(F)(H*1),R;I-48(R),R;A	R,R;A(R)(G*1),R;I(F)(H*1),V;I-16(V),V;A	V,V;A(G)(V*1),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;A	Y,Y;A(Y)(G*1),Y;I(F)(H*1),g;I-32(g),g;A	g,g;A(G)(g*1),g;I(g)(Y*1),k;I(k)(Z*1),H;I	4(H),H;u$3,H;Q	W,H;I	1(E),W;A	W,W;AA$35468,R,R;u$16,R;AA$20091,V,F;u$16,F;Q	V,F;j	F,R;j	g,Y;I(Y)(R*1),F;I	4(F),F;u$3,F;I	2(E),V;A	V,V;j	R,Y;Q$4,Y;u$3,Y;I	3(E),R;A	R,R;j	Z,k;I	4(k),Z;u$3,Z;K	H,H;A$0,g;AH	H,g;J	g,$255;Al	S,g;w	R13B,(G)(L*1);O(W)(G*1),H;Q	H,F;K	F,F;A$0,H;AH	F,H;J	H,$255;Al	S,H;w	BL,(G)(W*1);O(V)(G*1),F;Q	Y,F;K	F,F;A$0,H;AH	F,H;J	H,$255;Al	S,H;w	BL,(G)(V*1);O(R)(G*1),F;Q	Z,F;K	F,F;A$0,H;AH	F,H;J	H,$255;Al	S,H;w	BL,(G)(R*1);A	12a,F;J	F,$12;T	a3;X	a2

TEXT ·Fn29881(SB),$120-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),E;B	·_consts+2640(SB),G;B	·_consts+2648(SB),R;B	·_consts+2656(SB),V;B	·_consts+2664(SB),Z;I(S)(S*1),g;A	g,44a;A(G)(E*1),G;A	G,40a;A(R)(E*1),R;A	R,12a;A(V)(E*1),V;A	V,36a;A(Z)(E*1),Z;A	Z,8a;A$9,k;X	a1;a0:I	1(Y),H;A	40a,G
A	l5+28(FP),Y
A	12a,R;A	36a,V;A	F,k
A	l1+12(FP),F
a1:A	H,20a;j	g,H;A	H,H;B	H,104a;O(H)(E*1),H;A	H,60a;A	20a,R;I(S)(R*1),F;A	F,F;B	F,96a;O(F)(E*1),F;j	F,H;A	H,32a;I(H)(Z*1),G;A	G,G;O(G)(E*1),G;j	S,R;A	R,R;B	R,88a;O(R)(E*1),R;A	R,56a;A	20a,Y;A	Y,H;B	H,80a;O(H)(E*1),H;j	H,R;Q	Z,R;A	R,R;O(R)(E*1),R;I(L)(L*1),V;AE$1,V;A	V,52a;I(G)(R*4),G;J	G,V;AY	a8;A	S,G;y$2,S;A	Y,R;j	S,Y;A	Y,S;O(S)(E*1),S;A	G,Y;Aq	G;I(G)(G*2),G;Q	R,G;A	G,G;O(G)(E*1),V;j	V,S;Q	Z,S;A	S,S;O(S)(E*1),S;J	W,S;Au	a7;A	V,48a;A	60a,S;j	S,V;Q	Z,V;A	V,V;O(V)(E*1),V;J	W,V;Ac	a7;A	56a,V;j	V,S;Q	Z,S;A	S,S;O(S)(E*1),S;J	W,S;Ac	a7;I(Y)(Y*2),L;Q	R,L;A	L,L;O(L)(E*1),L;I(R)(Y*2),Y;A	Y,Y;B	Y,72a;O(E)(Y*1),Y;j	Y,L;Q	Z,L;A	L,L;O(L)(E*1),L;J	W,L;AS	a2;A	40a,G;A	12a,L;A	36a,Z
A	l5+28(FP),g
X	a6;a2:A	Y,L;j	F,Y;Q	Z,Y;A	Y,Y;O(Y)(E*1),Y;J	W,Y;AS	a3;A	40a,G;A	12a,L;A	36a,Z
A	l5+28(FP),g
X	a6;a3:A	F,Y;j	H,F;Q	Z,F;A	F,F;O(F)(E*1),F;J	W,F;AS	a4;A	40a,G;A	12a,L;A	36a,Z
A	l5+28(FP),g
X	a6;a4:A	H,56a;j	V,H;A	32a,W;A	36a,Z;Q	Z,W;A	W,W;f	E,W;I(H)(H*2),H;AB(W),W
A	l5+28(FP),g
J	g,S;SETGE	DIB;O	DIB,S;J	g,F;BV	CL;O	CL,F;K	S,F;T	a5;I(H)(W*1),F;I	4(F),F;u$3,F;A	40a,G;Q	G,F;A	F,F;f	E,F;AB(F),F;I(H)(W*1),H;I	3(H),H;u$3,H;Q	G,H;A	H,H;f	E,H;AB(H),H;A	12a,L;I(V)(L*1),S;Q	S,H;A	H,H;O(E)(H*1),H;B	88a,S;w	BL,(E)(S*1);A	56a,H;j	F,H;I(L)(H*1),F;A	F,F;O(E)(F*1),F;B	80a,H;w	CL,(E)(H*1);X	a6;a5:I(Z)(H*1),F;Q	W,F;A	F,F;f	E,F;AB(F),F;I(F)(F*8),H;I	63(H),H;u$7,H;A	12a,S;I(H)(S*1),W;A	48a,g;Q	g,W;A	W,W;O(E)(W*1),W;w	R8B,(E)(G*1);I(F)(F*1),G;I(G)(G*8),G;I	62(G),G;u$7,G;I(S)(G*1),W;A	60a,g;Q	g,W;A	W,W;O(E)(W*1),W;B	104a,g;w	R8B,(E)(g*1);I(F)(F*2),F;I(F)(F*8),F;I	63(F),F;u$7,F;I(S)(F*1),W;Q	V,W;A	W,W;O(E)(W*1),W;B	88a,V;w	R8B,(E)(V*1);A	56a,W;j	F,W;I(W)(S*1),F;A	F,F;O(E)(F*1),F;B	80a,W;w	CL,(E)(W*1);j	G,Y;I(Y)(S*1),F;A	F,F;O(E)(F*1),F;B	96a,G;w	CL,(E)(G*1);j	H,L;I(L)(S*1),F;A	F,F;O(E)(F*1),F;B	72a,G;w	CL,(E)(G*1);A	40a,G;A	S,L
A	l5+28(FP),g
a6:
A	l3+20(FP),L
A	l4+24(FP),W
A	l2+16(FP),Y
A	8a,Z;A	44a,g;a7:A	Y,S;A	R,Y;A	52a,V;a8:I-1(k),F;J	F,$1;AG	a0;B	·_consts+2640(SB),G;B	·_consts+2648(SB),H;B	·_consts+2656(SB),L;B	·_consts+2664(SB),Y;A(G)(E*1),G;A	G,28a;A(H)(E*1),H;A	H,4a;A(L)(E*1),L;A	L,24a;A(Y)(E*1),Y;A	Y,0a
A	l1+12(FP),F
A$9,R;X	aa;a9:z	Z;A	S,H;A	W,L
A	l2+16(FP),S
A	l4+24(FP),W
A	0a,Y;A	52a,V;A	F,R;A	Z,F;aa:A	F,16a;A	F,Z;j	g,F;A	F,F;B	F,104a;O(F)(E*1),k;A	k,60a;I(S)(Z*1),F;A	F,F;B	F,96a;O(F)(E*1),F;j	F,k;I(k)(Y*1),H;A	H,H;O(H)(E*1),H;j	S,Z;A	Z,Z;B	Z,88a;O(Z)(E*1),Z;A	Z,56a;A	16a,G;A	G,L;B	L,80a;O(L)(E*1),L;j	L,Z;Q	Y,Z;A	Z,Z;O(Z)(E*1),Z;I(H)(Z*4),H;J	H,V;Ar	ab;A	4a,S;A	24a,W
A	l5+28(FP),Y
A	G,Z;A	28a,G;X	aj;ab:A	S,H;y$2,S;A	G,Z;j	S,G;A	G,G;O(G)(E*1),G;A	H,S;Aq	H;I(H)(H*2),H;Q	Z,H;A	H,H;B	H,72a;O(H)(E*1),H;j	H,G;Q	Y,G;A	G,G;O(G)(E*1),G;J	W,G;Ak	ac;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;ac:A	H,48a;A	60a,G;j	G,H;Q	Y,H;A	H,H;O(H)(E*1),H;J	W,H;AS	ad;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;ad:A	56a,H;j	H,G;Q	Y,G;A	G,G;O(G)(E*1),G;J	W,G;AS	ae;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;ae:I(S)(S*2),V;Q	Z,V;A	V,V;O(V)(E*1),V;I(Z)(S*2),S;A	S,S;B	S,64a;O(E)(S*1),S;j	S,V;Q	Y,V;A	V,V;O(V)(E*1),V;J	W,V;AS	af;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;af:A	S,V;j	F,S;Q	Y,S;A	S,S;O(S)(E*1),S;J	W,S;AS	ag;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;ag:A	F,S;j	L,F;Q	Y,F;A	F,F;O(F)(E*1),F;J	W,F;AS	ah;A	28a,G;A	4a,S;A	24a,W
A	l5+28(FP),Y
X	aj;ah:A	L,56a;j	H,L;A	24a,W;Q	W,k;A	k,k;f	E,k;I(L)(L*2),L;AB(k),k
A	l5+28(FP),Y
J	Y,G;SETGE	DL;O	DL,G;J	Y,F;BV	CL;O	CL,F;K	G,F;T	ai;I(L)(k*1),F;I	4(F),F;u$3,F;A	28a,G;Q	G,F;A	F,F;f	E,F;AB(F),F;I(L)(k*1),L;I	3(L),L;u$3,L;Q	G,L;A	L,L;f	E,L;AB(L),L;A	4a,S;Q	S,H;Q	L,H;A	H,H;O(E)(H*1),H;B	88a,L;w	BL,(E)(L*1);A	56a,H;j	F,H;I(S)(H*1),F;A	F,F;O(E)(F*1),F;B	80a,H;w	CL,(E)(H*1);X	aj;ai:I(W)(L*1),F;Q	k,F;A	F,F;f	E,F;AB(F),F;I(F)(F*8),G;I	63(G),G;u$7,G;A	4a,L;I(G)(L*1),k;A	48a,Y;Q	k,Y;A	Y,Y;O(E)(Y*1),Y;B	72a,k;w	R9B,(E)(k*1);I(F)(F*1),Y;I(Y)(Y*8),Y;I	62(Y),Y;u$7,Y;I(L)(Y*1),k;A	60a,W;Q	k,W;A	W,W;O(E)(W*1),W;B	104a,k;w	R8B,(E)(k*1);I(F)(F*2),F;I(F)(F*8),F;I	63(F),F;u$7,F;I(L)(F*1),W;Q	W,H;A	H,H;O(E)(H*1),H;B	88a,W;w	BL,(E)(W*1);A	56a,H;j	F,H;I(H)(L*1),F;A	F,F;O(E)(F*1),F;B	80a,H;w	CL,(E)(H*1);j	Y,S;I(S)(L*1),F;A	F,F;O(E)(F*1),F;B	96a,H;w	CL,(E)(H*1);j	G,V;I(V)(L*1),F;A	F,F;O(E)(F*1),F;B	64a,G;w	CL,(E)(G*1);A	28a,G;A	L,S;A	24a,W
A	l5+28(FP),Y
aj:I-1(R),F;J	F,$1;AG	a9
M

TEXT ·Fn29888(SB),$104-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),E;B	·_consts+2640(SB),G;B	·_consts+2648(SB),R;B	·_consts+2656(SB),V;B	·_consts+2664(SB),Z;A(G)(E*1),G;A	G,28a;A(R)(E*1),R;A	R,8a;A(V)(E*1),V;A	V,24a;A(Z)(E*1),Z;A	Z,4a;A$9,g;X	a1;a0:Q	S,H
A	l3+20(FP),L
A	l4+24(FP),W
A	Z,Y;A	8a,R;A	24a,V;A	4a,Z;A	F,g
A	l1+12(FP),F
a1:I-2(H),k;A	k,k;B	k,88a;O(k)(E*1),k;A	k,44a;I	1(H),F;A	F,F;B	F,80a;O(F)(E*1),F;j	F,k;I(k)(Z*1),R;A	R,R;O(R)(E*1),R;I-1(H),G;A	G,G;B	G,72a;O(G)(E*1),G;A	G,40a;A	H,Y;B	Y,64a;O(Y)(E*1),Y;j	Y,G;Q	Z,G;A	G,G;O(G)(E*1),G;I(L)(L*1),V;AE$1,V;A	V,36a;I(R)(G*4),G;J	G,V;Ar	a2;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a2:I-4(H),G;A	G,G;O(G)(E*1),G;I-3(H),R;A	R,R;O(R)(E*1),V;j	V,G;Q	Z,G;A	G,G;O(G)(E*1),G;J	W,G;Ak	a3;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a3:A	V,32a;A	44a,G;j	G,V;Q	Z,V;A	V,V;O(V)(E*1),V;J	W,V;AS	a4;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a4:A	40a,V;j	V,G;Q	Z,G;A	G,G;O(G)(E*1),G;J	W,G;AS	a5;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a5:B	R,56a;I	3(H),L;A	L,L;O(L)(E*1),L;I	2(H),R;A	R,R;B	R,48a;O(R)(E*1),R;j	R,L;Q	Z,L;A	L,L;O(L)(E*1),L;J	W,L;AS	a6;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a6:A	R,L;j	F,R;Q	Z,R;A	R,R;O(R)(E*1),R;J	W,R;AS	a7;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a7:A	F,R;j	Y,F;Q	Z,F;A	F,F;O(F)(E*1),F;J	W,F;AS	a8;A	28a,G;A	24a,W;A	8a,Y
A	l5+28(FP),Z
X	aa;a8:A	Y,40a;j	V,Y;A	24a,W;Q	W,k;A	k,k;f	E,k;I(Y)(Y*2),Y;AB(k),k
A	l5+28(FP),Z
J	Z,G;SETGE	DL;O	DL,G;J	Z,F;BV	CL;O	CL,F;K	F,G;T	a9;I(Y)(k*1),F;I	4(F),F;u$3,F;A	28a,G;Q	G,F;A	F,F;f	E,F;AB(F),F;I(Y)(k*1),L;I	3(L),L;u$3,L;Q	G,L;A	L,L;f	E,L;AB(L),L;A	8a,Y;I(V)(Y*1),R;Q	R,L;A	L,L;O(E)(L*1),L;B	72a,R;w	SIB,(E)(R*1);A	40a,L;j	F,L;I(L)(Y*1),F;A	F,F;O(E)(F*1),F;B	64a,L;w	CL,(E)(L*1);X	aa;a9:I(W)(Y*1),F;Q	k,F;A	F,F;f	E,F;AB(F),F;I(F)(F*8),G;I	63(G),G;u$7,G;A	8a,Y;I(G)(Y*1),k;A	32a,Z;Q	k,Z;A	Z,Z;O(E)(Z*1),Z;B	56a,k;w	R12B,(E)(k*1);I(F)(F*1),Z;I(Z)(Z*8),Z;I	62(Z),Z;u$7,Z;I(Y)(Z*1),k;A	44a,W;Q	k,W;A	W,W;O(E)(W*1),W;B	88a,k;w	R8B,(E)(k*1);I(F)(F*2),F;I(F)(F*8),F;I	63(F),F;u$7,F;I(F)(Y*1),W;Q	V,W;A	W,W;O(E)(W*1),W;B	72a,V;w	R8B,(E)(V*1);A	40a,W;j	F,W;I(W)(Y*1),F;A	F,F;O(E)(F*1),F;B	64a,W;w	CL,(E)(W*1);j	Z,R;I(R)(Y*1),F;A	F,F;O(E)(F*1),F;B	80a,W;w	CL,(E)(W*1);j	G,L;I(L)(Y*1),F;A	F,F;O(E)(F*1),F;B	48a,G;w	CL,(E)(G*1);A	28a,G;A	24a,W
A	l5+28(FP),Z
aa:I-1(g),F;J	F,$1;AG	a0;B	·_consts+2640(SB),G;B	·_consts+2648(SB),H;B	·_consts+2656(SB),L;B	·_consts+2664(SB),W;A(G)(E*1),G;A	G,20a;A(H)(E*1),H;A	H,0a;A(L)(E*1),L;A	L,16a;A(W)(E*1),W;A	36a,Y
A	l4+24(FP),R
A	l1+12(FP),F
A$9,V;X	ac;ab:A	12a,g;Q	S,g;A	Z,H;A	36a,Y
A	l4+24(FP),R
A	l5+28(FP),Z
A	F,V;A	g,F;ac:A	F,12a;I-2(F),g;A	g,g;B	g,88a;O(g)(E*1),k;A	k,44a;I	1(F),g;A	g,g;B	g,80a;O(g)(E*1),g;j	g,k;I(k)(W*1),H;A	H,H;O(H)(E*1),H;I-1(F),G;A	G,G;B	G,72a;O(G)(E*1),G;A	G,40a;A	F,Z;B	Z,64a;O(Z)(E*1),Z;j	Z,G;Q	W,G;A	G,G;O(G)(E*1),G;I(H)(G*4),G;J	G,Y;Ar	ad;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;ad:I-4(F),G;A	G,G;O(G)(E*1),G;I-3(F),H;A	H,H;B	H,56a;O(H)(E*1),H;j	H,G;Q	W,G;A	G,G;O(G)(E*1),G;J	R,G;Ak	ae;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;ae:A	H,32a;A	44a,G;j	G,H;Q	W,H;A	H,H;O(H)(E*1),H;J	R,H;AS	af;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;af:A	40a,H;j	H,G;Q	W,G;A	G,G;O(G)(E*1),G;J	R,G;AS	ag;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;ag:I	3(F),Y;A	Y,Y;O(Y)(E*1),Y;Q$2,F;A	F,F;B	F,48a;O(F)(E*1),F;j	F,Y;Q	W,Y;A	Y,Y;O(Y)(E*1),Y;J	R,Y;AS	ah;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;ah:A	F,Y;j	g,F;Q	W,F;A	F,F;O(F)(E*1),F;J	R,F;AS	ai;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;ai:A	g,F;j	Z,g;Q	W,g;A	g,g;O(g)(E*1),g;J	R,g;AS	aj;A	20a,G
A	l5+28(FP),R
A	0a,Z;X	al;aj:A	Z,40a;j	H,Z;Q	L,k;A	k,k;f	E,k;I(Z)(Z*2),Z;AB(k),k
A	l5+28(FP),R
J	R,G;SETGE	DL;O	DL,G;J	R,g;BV	R13B;O	R13B,g;K	g,G;T	ak;I(Z)(k*1),F;I	4(F),F;u$3,F;A	20a,G;Q	G,F;A	F,F;f	E,F;AB(F),F;I(Z)(k*1),Y;I	3(Y),Y;u$3,Y;Q	G,Y;A	Y,Y;f	E,Y;AB(Y),Y;A	0a,Z;Q	Z,H;Q	Y,H;A	H,H;O(E)(H*1),H;B	72a,Y;w	BL,(E)(Y*1);A	40a,H;j	F,H;I(H)(Z*1),F;A	F,F;O(E)(F*1),F;B	64a,H;w	CL,(E)(H*1);X	al;ak:I(L)(Z*1),G;Q	k,G;A	G,G;f	E,G;AB(G),G;I(G)(G*8),Z;I	63(Z),Z;u$7,Z;A	0a,g;I(Z)(g*1),k;A	32a,R;Q	k,R;A	R,R;O(E)(R*1),R;B	56a,k;w	R10B,(E)(k*1);I(G)(G*1),R;I(R)(R*8),R;I	62(R),R;u$7,R;I(g)(R*1),k;A	44a,L;Q	k,L;A	L,L;O(E)(L*1),L;B	88a,k;w	SIB,(E)(k*1);I(G)(G*2),G;I(G)(G*8),G;I	63(G),G;u$7,G;I(G)(g*1),L;Q	L,H;A	H,H;O(E)(H*1),H;B	72a,L;w	BL,(E)(L*1);A	40a,H;j	G,H;I(H)(g*1),G;A	G,G;O(E)(G*1),G;B	64a,H;w	DL,(E)(H*1);j	R,F;Q	g,F;A	F,F;O(E)(F*1),F;B	80a,G;w	CL,(E)(G*1);j	Z,Y;I(Y)(g*1),F;A	F,F;O(E)(F*1),F;B	48a,G;w	CL,(E)(G*1);A	20a,G;A	16a,L
A	l5+28(FP),R
A	g,Z;al:I-1(V),F;J	F,$1;AG	ab
M

TEXT ·Fn29922(SB),$56-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
J	S,F;U	a0;K	L,L;U	a0;A	S,H;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);a0:
M

TEXT ·Fn29929(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$-4,F;A	F,F;A(F)(G*1),F;A	H,H;A(H)(G*1),G;A	F,H;P	G,F;r$1,F;q$2139062143,F;q	H,G;I(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn29930(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;A	H,H;A(H)(G*1),G;A	F,H;P	G,F;r$1,F;q$2139062143,F;q	H,G;I(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn29931(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,H;A(H)(G*1),H;Q$-4,F;A	F,F;A(F)(G*1),F;A	H,G;P	F,H;r$1,H;q$2139062143,H;q	F,G;I(H)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn29932(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),H;A(H)(G*1),H;A	F,F;A(F)(G*1),F;A	H,G;P	F,H;r$1,H;q$2139062143,H;q	F,G;I(H)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn30015(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$63;Au	a0;A$63,F;a0:B	32(E),G;y$6,H;Q	H,F;B	·_consts+2672(SB),H;Q	H,F;O(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn3002(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;A(L)(G*1),L;Q$28,L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
A	F,W;B$2,(G)(W*1);A	S,F;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn2999(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:A$-1,E
A E,r0+24(FP)
M

TEXT ·Fn30020(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;A	80(E),W;I-64(W),Y;I	16(F),R;f	G,R;v(R),R;A	F,V;f	G,V;v(V),V;I(R)(V*1),Z;A	Z,20a;I	8(F),g;f	G,g;v(g),g;I	24(F),k;f	G,k;v(k),k;AA$20091,g,E;u$16,E;Q	g,E;AA$35468,k,L;u$16,L;Q	L,E;I-52(W),L;j	E,Z;A	Z,(G)(L*1);j	R,V;AA$35468,g,L;u$16,L;AA$20091,k,R;u$16,R;Q	k,R;j	R,L;I-56(W),R;A	V,Z;j	L,V;A	V,(G)(R*1);I-60(W),R;Q	Z,L;A	L,(G)(R*1);A	Y,L;A	20a,R;Q	R,E;A	E,(G)(L*1);I	18(F),E;f	G,E;v(E),E;I	2(F),L;f	G,L;v(L),L;I(L)(E*1),R;A	R,16a;I	10(F),V;f	G,V;v(V),V;I	26(F),Z;f	G,Z;v(Z),Z;AA$20091,V,g;u$16,g;Q	V,g;AA$35468,Z,k;u$16,k;Q	k,g;I-36(W),k;j	g,R;A	R,(G)(k*1);j	E,L;AA$35468,V,E;u$16,E;AA$20091,Z,R;u$16,R;Q	Z,R;j	R,E;I-40(W),R;A	L,V;j	E,L;A	L,(G)(R*1);I-44(W),L;Q	V,E;A	E,(G)(L*1);I-48(W),E;A	16a,L;Q	g,L;A	L,(G)(E*1);I	20(F),E;f	G,E;v(E),E;I	4(F),L;f	G,L;v(L),L;I(E)(L*1),R;A	R,12a;I	12(F),V;f	G,V;v(V),V;I	28(F),Z;f	G,Z;v(Z),Z;AA$20091,V,g;u$16,g;Q	V,g;AA$35468,Z,k;u$16,k;Q	k,g;I-20(W),k;j	g,R;A	R,(G)(k*1);j	E,L;AA$35468,V,E;u$16,E;AA$20091,Z,R;u$16,R;Q	Z,R;j	R,E;I-24(W),R;A	L,V;j	E,L;A	L,(G)(R*1);I-28(W),L;Q	V,E;A	E,(G)(L*1);I-32(W),E;A	12a,L;Q	g,L;A	L,(G)(E*1);I	6(F),E;f	G,E;v(E),E;I	22(F),L;f	G,L;v(L),L;A	E,R;j	L,E;A	E,8a;I	14(F),V;f	G,V;v(V),V;I	30(F),Z;f	G,Z;v(Z),Z;AA$35468,V,g;u$16,g;AA$20091,Z,k;u$16,k;Q	Z,k;j	k,g;I-8(W),k;j	g,E;A	E,(G)(k*1);I-12(W),E;A	8a,k;Q	k,g;A	g,(G)(E*1);I(R)(L*1),E;AA$20091,V,L;u$16,L;Q	V,L;AA$35468,Z,R;u$16,R;Q	R,L;I-4(W),R;A	E,V;j	L,E;A	E,(G)(R*1);I-16(W),E;Q	V,L;A	L,(G)(E*1);P	E,E;X	a1;a0:Q$32,E;A	4a,Y;Q$4,Y
A	l1+12(FP),F
A	l0+8(FP),H
A	l2+16(FP),S
a1:A	Y,4a;I(S)(E*1),L;I(H)(E*1),W;A	W,W;O(W)(G*1),W;I	16(Y),R;A	R,R;A(R)(G*1),R;I	48(Y),V;A	V,V;A(V)(G*1),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;A	Y,g;A(g)(G*1),g;I	32(Y),k;A	k,k;A(k)(G*1),k;I(k)(g*1),F;I(F)(Z*1),Y;I	4(Y),Y;u$3,Y;Q	Y,W;A	L,L;I(E)(H*1),Y;I	1(Y),Y;A	Y,Y;B	Y,24a;AA$35468,R,R;u$16,R;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,R;j	k,g;I(g)(R*1),Y;I	4(Y),Y;u$3,Y;I(E)(S*1),V;I	1(V),V;A	V,V;I(E)(H*1),k;I	2(k),k;A	k,k;j	R,g;I	4(g),R;u$3,R;I(E)(S*1),g;I	2(g),g;A	g,g;I(E)(H*1),H;I	3(H),H;A	H,H;j	Z,F;Q$4,F;u$3,F;I(E)(S*1),Z;I	3(Z),Z;A	Z,Z;K	W,W;A$0,S;AH	W,S;J	S,$255;A$255,W;Al	W,S;w	DIB,(G)(L*1);B	24a,L;O(L)(G*1),L;Q	Y,L;K	L,L;A$0,S;AH	L,S;J	S,$255;Al	W,S;w	DIB,(G)(V*1);O(k)(G*1),L;Q	R,L;K	L,L;A$0,S;AH	L,S;J	S,$255;Al	W,S;w	DIB,(G)(g*1);O(H)(G*1),H;Q	H,F;K	F,F;A$0,H;AH	F,H;J	H,$255;Al	W,H;w	BL,(G)(Z*1);J	E,$96;T	a0
A	l3+20(FP),E
K	E,E;U	a2;B	G,32a
A	l1+12(FP),E
I	32(E),F
B	m+0(FP),H
A	80(H),H;I-64(H),L;I	48(E),S;f	G,S;v(S),S;A	F,F;f	G,F;v(F),F;I(F)(S*1),Y;I	40(E),R;f	G,R;v(R),R;I	56(E),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-52(H),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	S,F;AA$35468,R,S;u$16,S;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,S;I-56(H),Y;A	F,R;j	S,F;A	F,(G)(Y*1);I-60(H),F;Q	R,S;A	S,(G)(F*1);A	L,F;I(Z)(k*1),S;A	S,(G)(F*1);I	50(E),F;f	G,F;v(F),F;I	34(E),S;f	G,S;v(S),S;I(F)(S*1),Y;I	42(E),R;f	G,R;v(R),R;I	58(E),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-36(H),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	F,S;AA$35468,R,F;u$16,F;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,F;I-40(H),Y;A	S,R;j	F,S;A	S,(G)(Y*1);I-44(H),S;Q	R,F;A	F,(G)(S*1);I-48(H),F;I(Z)(k*1),S;A	S,(G)(F*1);I	52(E),F;f	G,F;v(F),F;I	36(E),S;f	G,S;v(S),S;I(F)(S*1),Y;I	44(E),R;f	G,R;v(R),R;I	60(E),V;f	G,V;v(V),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;I-20(H),g;A	Y,k;j	Z,Y;A	Y,(G)(g*1);j	F,S;AA$35468,R,F;u$16,F;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,F;I-24(H),Y;A	S,R;j	F,S;A	S,(G)(Y*1);I-28(H),S;Q	R,F;A	F,(G)(S*1);I-32(H),F;I(Z)(k*1),S;A	S,(G)(F*1);I	38(E),F;f	G,F;v(F),F;I	54(E),S;f	G,S;v(S),S;A	F,Y;j	S,F;I	46(E),R;f	G,R;v(R),R;Q$62,E;f	G,E;v(E),E;AA$35468,R,V;u$16,V;AA$20091,E,Z;u$16,Z;Q	E,Z;j	Z,V;I-8(H),Z;A	F,g;j	V,F;A	F,(G)(Z*1);I-12(H),F;Q	g,V;A	V,(G)(F*1);I(Y)(S*1),F;AA$20091,R,S;u$16,S;Q	R,S;AA$35468,E,E;u$16,E;Q	S,E;I-4(H),S;A	F,Y;j	E,F;A	F,(G)(S*1);I-16(H),F;Q	Y,E;A	E,(G)(F*1)
A	l2+16(FP),E
A	l0+8(FP),F
P	H,H;X	a4;a2:
M
a3:Q$32,H;A	0a,L;Q$4,L
A	l2+16(FP),E
A	l0+8(FP),F
a4:A	L,0a;I(H)(E*1),S;I	4(S),S;I(H)(F*1),Y;I	4(Y),Y;A	Y,Y;O(Y)(G*1),Y;I	16(L),R;A	R,R;A(R)(G*1),R;I	48(L),V;A	V,V;A(V)(G*1),V;AA$20091,R,Z;u$16,Z;Q	R,Z;AA$35468,V,g;u$16,g;Q	g,Z;A	L,g;A(g)(G*1),g;I	32(L),k;A	k,k;A(k)(G*1),k;I(k)(g*1),L;I(L)(Z*1),G;I	4(G),G;u$3,G;Q	Y,G;A	S,S;I(H)(F*1),Y;I	5(Y),Y;A	Y,Y;B	Y,24a;AA$35468,R,R;u$16,R;AA$20091,V,Y;u$16,Y;Q	V,Y;j	Y,R;j	k,g;I(g)(R*1),Y;I	4(Y),Y;u$3,Y;I(H)(E*1),V;I	5(V),V;A	V,V;I(H)(F*1),k;I	6(k),k;A	k,k;j	R,g;I	4(g),R;u$3,R;I(H)(E*1),g;I	6(g),g;A	g,g;I(H)(F*1),F;I	7(F),F;A	F,F;j	Z,L;Q$4,L;u$3,L;I(H)(E*1),Z;I	7(Z),Z;A	Z,Z;K	G,G;A$0,E;AH	G,E;J	E,$255;Al	W,E;B	32a,G;w	AL,(G)(S*1);B	24a,E;O(G)(E*1),E;Q	Y,E;K	E,E;A$0,S;AH	E,S;J	S,$255;Al	W,S;w	DIB,(G)(V*1);O(G)(k*1),E;Q	R,E;K	E,E;A$0,S;AH	E,S;J	S,$255;Al	W,S;w	DIB,(G)(g*1);O(G)(F*1),E;Q	L,E;K	E,E;A$0,F;AH	E,F;J	F,$255;Al	W,F;w	CL,(G)(Z*1);J	H,$96;T	a3;X	a2

TEXT ·Fn30022(SB),$488-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	G,472a;I	6(S),L;l(L)(G*1),L;A	L,460a;I	98(H),W;O(W)(G*1),W;I	96(H),Y;O(Y)(G*1),Y;I(Y)(W*1),R;A	R,40a;I	99(H),V;O(V)(G*1),V;I	97(H),Z;O(Z)(G*1),Z;I(Z)(V*1),g;A	g,36a;j	g,R;A	R,32a;I	34(H),E;O(E)(G*1),E;I	32(H),L;O(L)(G*1),L;I(E)(L*1),F;A	F,28a;I	35(H),g;O(g)(G*1),g;A	g,456a;I	33(H),k;O(k)(G*1),k;A	k,452a;Q	k,g;A	g,24a;j	g,F;A	F,20a;Q	R,F;A	F,16a;I	66(H),R;O(R)(G*1),R;A	R,448a;I	64(H),g;O(g)(G*1),g;A	g,444a;Q	g,R;A	R,12a;I	67(H),g;O(g)(G*1),g;A	g,440a;I	65(H),k;O(k)(G*1),k;A	k,436a;Q	k,g;A	g,8a;j	g,R;A	R,4a;I	2(H),g;O(g)(G*1),g;A	g,432a;A	H,k;O(k)(G*1),k;A	k,428a;Q	k,g;A	g,392a;I	3(H),k;O(k)(G*1),k;z	H;O(H)(G*1),H;I(k)(H*1),G;A	G,388a;j	G,g;A	g,384a;Q	g,R;A	R,380a;Q	R,F;A	F,376a;u$31,F;A	F,372a;I	4(S),F;A	F,424a;j	W,Y;j	V,Z;A	Y,W;j	Z,Y;A	Y,368a;j	E,L;A	452a,V;A	456a,F;j	F,V;A	L,F;j	V,L;A	L,364a;I(L)(Y*1),E;A	E,360a;A	444a,R;A	448a,g;j	g,R;A	436a,g;A	440a,L;j	L,g;A	R,L;j	g,R;A	R,356a;A	428a,Y;A	432a,G;j	G,Y;j	k,H;A	Y,G;j	H,Y;A	Y,352a;I(Y)(R*1),k;A	k,348a;Q	k,E;A	E,344a;u$31,E;A	E,244a;Q	Z,W;Q	V,F;I(F)(W*1),V;Q	g,L;Q	H,G;I(G)(L*1),H;A	H,240a;I(H)(V*1),Z;A	Z,236a;u$31,Z;A	Z,232a;A	S,Z;B	Z,464a;A	40a,g;A	36a,Z;Q	g,Z;A	28a,g;A	24a,k;Q	k,g;I(g)(Z*1),k;A	k,228a;A	12a,Y;A	8a,R;Q	R,Y;A	392a,R;A	388a,H;Q	R,H;I(H)(Y*1),R;A	R,224a;j	Z,g;j	Y,H;I(H)(g*1),Y;A	Y,220a;u$31,Y;A	Y,216a;j	g,H;A	H,212a;u$31,H;A	H,208a;j	k,R;A	R,204a;u$31,R;A	R,200a;j	W,F;j	L,G;I(G)(F*1),L;A	L,196a;u$31,L;A	L,316a;j	F,G;A	G,312a;u$31,G;A	G,308a;I	26(S),F;B	472a,G;l(F)(G*1),F;A	F,456a;A	240a,L;j	V,L;A	L,304a;u$31,L;A	L,300a;I	12(S),L;l(L)(G*1),L;A	L,452a;A	364a,V;A	368a,W;j	W,V;A	352a,W;A	356a,R;j	R,W;I(W)(V*1),R;A	R,296a;u$31,R;A	R,292a;j	V,W;A	W,288a;u$31,W;A	W,284a;A	348a,W;A	360a,V;j	V,W;A	W,280a;u$31,W;A	W,276a;I	14(S),W;A	W,420a;A	20a,V;A	32a,R;j	R,V;A	384a,R;A	4a,H;j	H,R;I(R)(V*1),H;A	H,272a;u$31,H;A	H,268a;j	V,R;A	R,264a;u$31,R;A	R,260a;A	380a,R;A	16a,V;j	V,R;A	R,256a;u$31,R;A	R,252a
A	l1+12(FP),R
I	98(R),V;O(V)(G*1),V;I	96(R),H;O(H)(G*1),H;I(V)(H*1),g;A	g,248a;I	99(R),Y;O(Y)(G*1),Y;I	97(R),Z;O(Z)(G*1),Z;I(Z)(Y*1),k;A	k,340a;j	k,g;A	g,336a;I	34(R),E;O(E)(G*1),E;I	32(R),L;O(L)(G*1),L;I(E)(L*1),F;A	F,332a;I	35(R),W;O(W)(G*1),W;A	W,448a;I	33(R),k;O(k)(G*1),k;I(W)(k*1),S;A	S,328a;j	S,F;A	F,324a;Q	g,F;A	F,320a;I	66(R),g;O(g)(G*1),g;A	g,444a;I	64(R),S;O(S)(G*1),S;A	S,440a;Q	g,S;A	S,132a;I	67(R),g;O(g)(G*1),g;A	g,436a;I	65(R),W;O(W)(G*1),W;A	W,432a;Q	g,W;A	W,128a;j	W,S;A	S,124a;I	2(R),W;O(W)(G*1),W;A	W,428a;A	R,g;O(g)(G*1),g;A	g,416a;Q	g,W;A	W,120a;I	3(R),g;O(g)(G*1),g;z	R;O(R)(G*1),R;A	R,412a;Q	g,R;j	R,W;A	W,116a;Q	W,S;A	S,112a;Q	S,F;A	F,108a;u$31,F;A	F,104a;A	424a,F;l(F)(G*1),F;A	F,408a;j	V,H;j	Y,Z;A	H,Y;j	Z,H;A	H,100a;j	E,L;A	448a,V;j	V,k;A	L,V;j	k,L;A	L,96a;I(L)(H*1),E;A	E,92a;A	440a,F;A	444a,S;j	S,F;A	432a,S;A	436a,W;j	W,S;A	F,W;j	S,F;A	F,172a;A	416a,H;A	428a,L;j	L,H;A	412a,L;j	g,L;A	H,g;j	L,H;A	H,168a;Q	H,F;A	F,164a;Q	F,E;A	E,160a;u$31,E;A	E,156a
A	l2+16(FP),F
I	2(F),E;l(G)(E*1),E;A	E,448a;Q	Z,Y;Q	k,V;I(V)(Y*1),Z;A	Z,152a;Q	W,S;Q	g,L;I(L)(S*1),W;A	W,148a;I(W)(Z*1),g;A	g,144a;u$31,g;A	g,140a;B	464a,g;l(G)(g*1),g;A	g,444a;A	248a,g;A	340a,k;Q	k,g;A	332a,k;A	328a,H;Q	k,H;I(H)(g*1),k;A	132a,W;A	128a,Z;Q	Z,W;A	120a,Z;Q	Z,R;I(R)(W*1),Z;A	Z,136a;I	8(F),E;l(E)(G*1),E;A	E,440a;j	g,H;j	W,R;I(R)(H*1),W;A	W,g;u$31,W;I	16(F),E;l(E)(G*1),E;A	E,436a;j	H,R;A	R,H;u$31,R;I	24(F),E;l(E)(G*1),E;A	E,432a;j	k,Z;A	Z,192a;u$31,Z;I	10(F),E;l(E)(G*1),E;A	E,428a;j	Y,V;j	S,L;I(L)(V*1),S;A	S,Y;u$31,S;A	S,188a;I	18(F),E;l(E)(G*1),E;j	V,L;A	L,184a;u$31,L;A	L,180a;A	148a,L;A	152a,V;j	V,L;A	L,176a;u$31,L;A	L,88a;A	96a,L;A	100a,V;j	V,L;A	168a,V;A	172a,S;j	S,V;I(V)(L*1),S;A	S,84a;u$31,S;A	S,80a;I	20(F),S;l(S)(G*1),S;A	S,416a;j	L,V;A	V,76a;u$31,V;A	V,72a;I	28(F),S;l(S)(G*1),S;A	S,412a;A	164a,S;A	92a,L;j	L,S;A	S,68a;u$31,S;A	S,64a;A	420a,L;l(L)(G*1),L;A	L,404a;A	324a,L;A	336a,S;j	S,L;A	116a,S;A	124a,V;j	V,S;I(S)(L*1),V;A	V,60a;u$31,V;A	V,56a;I	22(F),V;l(V)(G*1),V;A	V,400a;j	L,S;A	S,52a;u$31,S;Q$30,F;l(F)(G*1),F;A	F,396a;A	112a,G;A	320a,F;j	F,G;A	G,48a;u$31,G;A	G,44a;A	108a,F;A	104a,G;P	G,F;j	G,F;A	460a,G;AD	G,F;A	160a,G;A	156a,V;P	V,G;j	V,G;A	408a,V;AD	V,G;A	144a,V;A	140a,L;P	L,V;j	L,V;A	448a,L;AD	L,V;A	136a,L;Q	k,L;A	444a,k;AD	k,L;P	W,g;j	W,g;A	440a,W;AD	W,g;Q	g,L;P	R,H;j	R,H;A	436a,R;AD	R,H;Q	L,H;A	192a,L;P	Z,L;j	Z,L;A	432a,Z;AD	Z,L;Q	L,H;Q	V,H;A	188a,L;P	L,Y;j	L,Y;A	428a,L;AD	L,Y;Q	Y,H;A	180a,Y;A	184a,V;P	Y,V;j	Y,V;AD	E,V;Q	V,H;A	176a,Y;A	88a,V;P	V,Y;j	V,Y;A	456a,V;AD	V,Y;Q	Y,H;Q	H,G;A	84a,H;A	80a,Y;P	Y,H;j	Y,H;A	452a,Y;AD	Y,H;Q	H,G;A	72a,H;A	76a,g;P	H,g;j	H,g;A	416a,H;AD	H,g;Q	g,G;A	68a,g;A	64a,H;P	H,g;j	H,g;A	412a,H;AD	H,g;Q	g,G;Q	G,F;A	56a,G;A	60a,g;P	G,g;j	G,g;A	404a,G;AD	G,g;Q	g,F;A	52a,g;P	S,g;j	S,g;A	400a,S;AD	S,g;Q	g,F;A	44a,g;A	48a,S;P	g,S;j	g,S;A	396a,g;AD	g,S;Q	S,F;A	F,456a;A	376a,S;A	372a,F;P	F,S;j	F,S;A	460a,F;AD	F,S;A	S,460a;A	344a,F;A	244a,g;P	g,F;j	g,F;A	408a,g;AD	g,F;A	236a,g;A	232a,G;P	G,g;j	G,g;A	448a,G;AD	G,g;A	228a,G;A	224a,S;Q	S,G;AD	k,G;A	216a,S;A	220a,k;P	S,k;j	S,k;AD	W,k;Q	k,G;A	208a,S;A	212a,W;P	S,W;j	S,W;AD	R,W;Q	W,G;A	204a,S;A	200a,W;P	W,S;j	W,S;AD	Z,S;Q	S,G;Q	g,G;A	196a,S;A	316a,W;P	W,S;j	W,S;AD	L,S;Q	S,G;A	308a,L;A	312a,S;P	L,S;j	L,S;AD	E,S;Q	S,G;A	304a,L;A	300a,S;P	S,L;j	S,L;AD	V,L;Q	L,G;Q	G,F;A	296a,G;A	292a,L;P	L,G;j	L,G;AD	Y,G;Q	G,F;A	284a,G;A	288a,L;P	G,L;j	G,L;A	416a,G;AD	G,L;Q	L,F;A	280a,G;A	276a,L;P	L,G;j	L,G;AD	H,G;Q	G,F;A	460a,G;Q	G,F;A	268a,G;A	272a,H;P	G,H;j	G,H;A	404a,G;AD	G,H;Q	H,F;A	264a,G;A	260a,H;P	H,G;j	H,G;A	400a,H;AD	H,G;Q	G,F;A	252a,G;A	256a,H;P	G,H;j	G,H;A	396a,G;AD	G,H;Q	H,F;A	456a,E;j	F,E;A	E,F;u$31,F;P	F,E;j	F,E;r$5,E
A E,r0+24(FP)
M

TEXT ·Fn30062(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	28(H),G;A(E)(G*1),G;O(E)(G*1),H;q$243,H;y$2,F;q$12,F;AE	F,H;w	BL,(E)(G*1)
M

TEXT ·Fn30063(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	28(H),G;A(E)(G*1),G;O(E)(G*1),H;q$239,H;y$4,F;q$16,F;AE	F,H;w	BL,(E)(G*1)
M

TEXT ·Fn301(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	88(H),G;O(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	G,36a;Q$80,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;A	36a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn30106(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);D	F,G;AO	G,G;U	a1;B	G,L;AC$2,G;B	E,S;A$2147418112,E;B	G,W;P	G,G;BJ	L;B	32(S),G;A$4294967295,L;t	L,W;AS	a0;P	E,E;X	a3;a0:t	E,$4;AS	a2;P	E,E;X	a3;a1:B	E,S;a2:B	S,40a
A	F,l1+12(FP)
A	F,H;y$2,H;B	S,E;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;B	40a,F;B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),H
a3:A	H,L;A	E,(G)(L*1);K	E,E;T	a4;P	E,E
A E,r0+16(FP)
M
a4:Q$4,H;A	F,(G)(H*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn30152(SB),$16-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	F,F;Ar	a0;A	H,L;I	12(H),S;A	S,4a;I	8(H),W;A	W,0a;B(G)(L*1),Y;A(G)(S*1),R;A(G)(W*1),V;I	1(F),Z;P	E,E;X	ab;a0:P	E,E;a1:A	H,L;I	12(H),S;A(G)(S*1),W;I	8(H),Y;B(G)(L*1),R;A(G)(Y*1),V;K	W,W;Au	a2;A	Y,F;X	a7;a2:I	16(H),Z;A(G)(Z*1),g;I	24(H),k;A(G)(k*1),k;J	k,g;AR	a3;I	7(g),H;A	H,(G)(Z*1);A	g,H;B(G)(H*1),H;AC$56,R;B	H,Z;AC$56,H;B	Z,g;q$65280,Z;AC$40,Z;Av	H,Z;B	g,H;q$16711680,g;AC$24,g;A$4278190080,k;ANDQ	H,k;AC$8,k;Av	g,k;Av	Z,k;B	H,Z;AT$40,H;q$65280,H;B	Z,g;AT$8,Z;A	Y,F;A$4278190080,Y;ANDQ	Y,Z;AT$24,g;q$16711680,g;Av	Z,g;Av	g,H;Av	H,k;AT$8,k;Av	k,R;B	R,(G)(L*1);Q$56,W;X	a7;a3:I	20(H),k;A(G)(k*1),k;J	k,g;AR	a4;I	1(g),H;A	H,(G)(Z*1);A	g,H;O(G)(H*1),H;AC$8,R;Av	R,H;X	a6;a4:Q$28,H;A(G)(H*1),Z;K	Z,Z;U	a5;A	Y,F;P	W,W;X	a7;a5:A$1,(G)(H*1);AC$8,R;B	R,H;a6:B	H,(G)(L*1);Q$8,W;A	Y,F;B	H,R;a7:A	V,H;r$1,V;q$16777215,V;A	W,Y;A	F,Z;B	Y,F;B	R,g;AT	F,R;J	R,V;AR	a8;I	1(V),k;A	k,k;AC	F,k;Am	k,g;B	g,(G)(L*1);j	V,H;J	R,V;X	a9;a8:I	1(V),H;J	R,V;a9:AZ	SIB;O	SIB,L;D	L,L;A	E,Y;Aq	Y;A	H,R;AF(R)(R*1),R;AF	1(R),R;K	L,L;n	Y,E;BSRQ	R,L;f$-32,L;BE	L;P$24,L;j	L,W;A	W,(G)(S*1);D	L,F;y	F,H;AK	H;A	H,(G)(Z*1)
A E,r0+16(FP)
M
aa:B	V,E;A	Y,V;B	k,Y;ab:K	R,R;Ak	ag;I	16(H),g;A(G)(g*1),k;I	24(H),F;A(G)(F*1),F;J	F,k;AR	ac;I	7(k),F;A	F,(G)(g*1);A	k,g;B(G)(g*1),g;AC$56,Y;B	g,k;AC$56,g;B	k,F;q$65280,k;AC$40,k;Av	g,k;B	F,g;q$16711680,F;AC$24,F;A$4278190080,W;ANDQ	g,W;AC$8,W;Av	F,W;Av	k,W;B	g,k;AT$40,g;q$65280,g;B	k,F;AT$8,k;A$4278190080,S;ANDQ	S,k;AT$24,F;q$16711680,F;Av	k,F;Av	F,g;Av	g,W;AT$8,W;Av	W,Y;B	Y,(G)(L*1);Q$56,R;A	4a,S;A	0a,W;X	ag;ac:I	20(H),F;A(G)(F*1),F;J	F,k;AR	ad;I	1(k),F;A	F,(G)(g*1);A	k,g;O(G)(g*1),g;AC$8,Y;Av	Y,g;X	af;ad:I	28(H),g;A(G)(g*1),k;K	k,k;U	ae;P	R,R;X	ag;ae:A$1,(G)(g*1);AC$8,Y;B	Y,g;af:B	g,(G)(L*1);Q$8,R;B	g,Y;ag:A	V,g;r$1,V;q$16777215,V;A	R,F;B	Y,k;AT	F,Y;J	Y,V;AR	ah;I	1(V),W;A	W,W;AC	F,W;Am	W,k;B	k,(G)(L*1);j	V,g;J	Y,V;A	0a,W;X	ai;ah:I	1(V),g;J	Y,V;ai:AZ	R9B;O	R9B,Y;I-2(Z),V;D	V,F;y	F,Y;D	Y,Y;D	E,V;AK	Z;A	g,E;AF(E)(E*1),E;AF	1(E),E;Av	Y,V;BSRQ	E,Y;f$-32,Y;BE	Y;P$24,Y;D	Y,F;y	F,g;j	Y,R;I-1(g),Y;J	Z,$1;AG	aa;A	R,(G)(S*1);A	Y,(G)(W*1);B	V,E;X	a1

TEXT ·Fn30167(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	8(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
I	16(G),L;B$0,(F)(L*1);A	36a,L;B$0,(F)(L*1);A	G,G;B$0,(F)(G*1);a0:
M

TEXT ·Fn30174(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(F),L;f	G,L;D(L),L;A	F,S;B	L,F;A$4,W;y	F,W;K	W,W;U	a0;A	S,L;A(L)(G*1),L;A	H,Y;A(Y)(G*1),F;A	L,H;A	W,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);a0:
M

TEXT ·Fn30186(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	24(H),G;A(G)(F*1),G;I	32(H),L;A(L)(F*1),H;I(G)(H*1),E;I-1(E),E;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l1+12(FP),F
J	E,F;At	E,F;A	F,E
A E,r0+16(FP)
M

TEXT ·Fn30190(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A$0,(F)(G*1);I	4(H),G;A(F)(G*1),H;K	H,H;T	a0;A$1,(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn30196(SB),$0-8
C
B m+0(FP),E
B	32(E),E;B	·_consts+2680(SB),F;A$19024,(E)(F*1);B	·_consts+2688(SB),F;A$19025,(E)(F*1);B	·_consts+2696(SB),F;A$19026,(E)(F*1)
M

TEXT ·Fn30210(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:J	F,$5;AR	a1;P	F,F;X	a2;a1:B	32(E),G;I(H)(F*4),F;I	28(F),F;A	F,F;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn30352(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	4(H),S;A(L)(S*1),W;K	W,W;U	a1;Q$40,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,28a;B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),L
A	l0+8(FP),H
A	28a,S;X	a1;a0:
M
a1:I	20(H),E;A$0,(L)(E*1);A$0,(L)(S*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn30353(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	4(H),W;A(L)(W*1),W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a2;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty11(SB),L;t	Y,L;T	a1
B	E,m+0(FP)
B(G),L;P	F,F;A$132,S;N	L
B	m+0(FP),L
J	40(L),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(L),F;I	128(E),G;A$0,(F)(G*1)
A E,r0+16(FP)
M
a1:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn30539(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	452(H),F;A(F)(E*1),F;I	60(F),G;A$0,(E)(G*1);I	116(H),G;A(G)(E*1),G;Q$68,F;A	G,(E)(F*1)
M

TEXT ·Fn30590(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	452(H),F;A(F)(E*1),F;I	312(H),G;A(G)(E*1),G;I	116(F),L;A	G,(E)(L*1);I	116(H),G;A(G)(E*1),G;Q$120,F;A	G,(E)(F*1)
M

TEXT ·Fn30657(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30658(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30658(SB)
B	m+0(FP),E
J	40(E),$0;U	a1;a0:
M
a1:B	32(E),F
A	l0+8(FP),G
Q$4,G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	36a,G;A$0,(F)(G*1)
M

TEXT ·Fn30669(SB),$32-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;A	H,S;A(L)(S*1),S;I	20(S),W;A$49,(L)(W*1);A	S,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a2;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),L;t	W,L;T	a1
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn3071(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);A	H,G;A	F,H;A	S,F;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3066(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;B	G,E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:B	32(F),F
A	l0+8(FP),G
Q$8,G;A$1,(F)(G*1);P	E,E
A E,r0+24(FP)
M
a2:A$1,E
A E,r0+24(FP)
M

TEXT ·Fn30723(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A	G,44a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn37923(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:B	32(F),E;A	44a,F;A$0,(E)(F*1)
A	l0+8(FP),F
A	F,F;B$0,(E)(F*1)
M

TEXT ·Fn30748(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	32(H),G;A$0,(E)(G*1);I	8(H),G;A$0,(E)(G*1);I	4(H),G;A	S,(E)(G*1);A	H,G;A	F,(E)(G*1);I	20(H),F;B$0,(E)(F*1)
M

TEXT ·Fn30789(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),E;A	H,F;A(E)(F*1),F;K	F,F;U	a0;I	96(F),G;A(E)(G*1),G;K	G,G;U	a0;Q$88,F;A	H,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn30807(SB),$64-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	L,G;f	32(E),G;A$0,(G);K	F,F;U	a1
B	E,m+0(FP)
A	F,H;A$333319,F;A	W,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn30846(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:A$81,E
A E,r0+32(FP)
M

TEXT ·Fn30808(SB),$64-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	L,G;f	32(E),G;A$0,(G);K	F,F;U	a1
B	E,m+0(FP)
A	F,H;A$333312,F;A	W,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn30846(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:A$81,E
A E,r0+32(FP)
M

TEXT ·Fn30818(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30819(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$32,G;A(F)(G*1),H
A	l2+16(FP),L
A	L,L;A	H,(F)(L*1);B$0,(F)(G*1);a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3082(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	4(H),L;A$0,(G)(L*1);A	H,L;A$15,(G)(L*1);A$16,H;A$12,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),F
A	l0+8(FP),G
Q$8,G;A	E,(F)(G*1)
M

TEXT ·Fn30822(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	32(H),G;A(F)(G*1),L;Q$36,H;A(F)(H*1),H;J	H,L;AR	a0;I	1(L),H;A	H,(F)(G*1);A	L,G;O(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn30848(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),E;I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$0,(E)(F*1);A	H,F;B$0,(E)(F*1);a0:
M

TEXT ·Fn30853(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	20(H),L;B(G)(L*1),L;I	20(F),W;B	L,(G)(W*1);A	H,L;A(G)(L*1),G;I	28(H),L;I	28(F),S;A	G,H;A	L,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn30849(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn30862(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;A(G)(L*1),L;A(L)(G*1),L;I	20(H),S;A	S,36a;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30730(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E;A	36a,F;A$0,(E)(F*1)
M

TEXT ·Fn30904(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	F,F;Au	a0;Q	S,F;K	F,F;A$0,E;AH	F,E
A E,r0+24(FP)
M
a0:j	S,F;A	F,E;u$31,E;q	F,E
A E,r0+24(FP)
M

TEXT ·Fn30939(SB),$16-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$936,H;A(H)(G*1),H;K	H,H;U	af;I	24(H),L;A(L)(G*1),L;K	L,L;U	ae;I	48(H),S;A(S)(G*1),S;J	S,L;AG	ad;I	4(L),W;Q$52,H;A(H)(G*1),H;Q	S,H;J	W,H;AG	ac;I	1(L),Y;O(Y)(G*1),Y;A	L,R;O(R)(G*1),R;y$8,R;AE	R,Y;J	Y,$1;U	a0;J	Y,$3;T	a5;J	Y,$1;a0:T	a1;A$2,E;X	a2;a1:A$3,E;a2:I(E)(L*1),R;I	2(R),R;J	R,H;AG	ah;J	Y,$1;T	a3;I	2(L),R;O(G)(R*1),R;Q$3,L;y$8,R;X	a4;a3:I	3(L),V;O(G)(V*1),R;I	2(L),V;O(G)(V*1),V;y$8,R;y$16,V;Q$5,L;AE	V,R;A	W,V;A	L,W;A	V,L;a4:J	W,S;Ac	ah;A	L,L;O(L)(G*1),L;AE	L,R;A	E,L;AD	R,E;I(E)(W*1),S;J	S,H;AG	ah;P	E,E;X	ar;a5:J	Y,$2;U	a6;J	Y,$4;T	ab;J	Y,$2;a6:T	a7;A$2,E;X	a8;a7:A$3,E;a8:I(E)(L*1),R;I	2(R),R;J	R,H;AG	ah;J	Y,$2;T	a9;I	2(L),R;O(G)(R*1),R;Q$3,L;y$8,R;X	aa;a9:I	3(L),V;O(G)(V*1),R;I	2(L),V;O(G)(V*1),V;y$8,R;y$16,V;Q$5,L;AE	V,R;A	W,V;A	L,W;A	V,L;aa:J	W,S;Ac	ah;A	L,L;O(L)(G*1),L;AE	L,R;A	E,L;AD	R,E;I(E)(E*2),S;Q	W,S;J	S,H;AG	ah;K	R,R;U	ah;A	Y,4a;P	E,E;X	aj;ab:A$-1,E;X	ag;ac:A$-1,E;X	ag;ad:A$-1,E;X	ag;ae:A$-1,E;X	ag;af:P	E,E
A E,r0+16(FP)
M
ag:BK	E;r$31,E
A E,r0+16(FP)
M
ah:A$-1,E;X	ag;ai:A	S,L;A	H,R;aj:I(E)(R*1),H;r$1,H;A	L,S;AD	H,L;I(L)(L*2),L;I(L)(W*1),V;I(L)(W*1),Z;I	1(Z),Z;A	Z,Z;A	V,g;O(Z)(G*1),Z;O(g)(G*1),g;J	Y,$2;U	ak;I(L)(W*1),k;I	2(k),k;A	k,k;O(G)(k*1),k;I(L)(W*1),Y;I	4(Y),Y;A	Y,Y;O(Y)(G*1),Y;I(L)(W*1),L;I	3(L),L;A	L,L;O(L)(G*1),L;y$8,Z;y$16,g;AE	Z,g;y$8,Y;y$16,L;AE	k,g;AE	Y,L;A	4a,Y;A$5,Z;X	al;ak:I(L)(W*1),k;I	2(k),k;A	k,k;O(G)(k*1),L;y$8,g;AE	Z,g;y$8,L;A$3,Z;al:J	F,g;Ac	am;Q	V,Z;A	Z,Z;O(Z)(G*1),Z;AE	Z,L;J	F,L;AR	an;I	1(H),E;A	R,H;am:J	H,E;AG	ai;X	ah;an:I(V)(S*2),H;I(V)(S*2),L;I	1(L),L;A	L,L;A	H,H;O(L)(G*1),L;O(H)(G*1),H;J	Y,$2;T	ao;y$8,H;AE	H,L;X	ap;ao:I(V)(S*2),S;I	2(S),S;A	S,S;O(S)(G*1),G;y$8,L;y$16,H;AE	H,L;AE	G,L;ap:j	g,F;I(F)(L*1),E;X	ag;aq:A	S,L;ar:J	E,R;AS	ah;I(R)(E*1),H;r$1,H;A	L,S;AD	H,L;I(L)(W*1),V;I(L)(W*1),Z;I	1(Z),Z;A	Z,Z;A	V,V;O(Z)(G*1),Z;O(V)(G*1),V;J	Y,$1;T	as;y$8,V;AE	V,Z;X	at;as:I(L)(W*1),L;I	2(L),L;A	L,L;O(L)(G*1),L;y$8,Z;y$16,V;AE	V,Z;AE	L,Z;at:J	F,Z;AR	au;I	1(H),E;J	F,Z;au:AG	av;A	H,R;av:T	aq;A	H,E;X	ag

TEXT ·Fn30945(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;A$8740818,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;U	a0;A$12,E;X	a1;a0:
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
Q$56,G;A(F)(G*1),G
A	l2+16(FP),H
A	H,H;A	G,(F)(H*1);P	E,E;a1:
A E,r0+24(FP)
M

TEXT ·Fn30955(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;Q$4,F;A(E)(F*1),F;I(F)(S*8),F;A	F,F;Q	L,(E)(F*1)
M

TEXT ·Fn30957(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),E;Q$4,F;A(E)(F*1),F;I(F)(S*8),F;I	4(F),F;A	F,F;Q	L,(E)(F*1)
M

TEXT ·Fn30961(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	250(H),L;f	G,L;v(L),L;Q$248,H;f	H,G;v(G),G;D	S,H;Af	H,L;D	F,F;Af	F,G;AF(L)(G*1),F;B	F,G;BG$63,F;AF(F)(G*1),E;AF	8192(E),E;AT$14,E
A E,r0+24(FP)
M

TEXT ·Fn30962(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	246(H),L;f	G,L;v(L),L;Q$244,H;f	H,G;v(G),G;D	S,H;Af	H,L;D	F,F;Af	F,G;AF(L)(G*1),F;B	F,G;BG$63,F;AF(F)(G*1),E;AF	8192(E),E;AT$14,E
A E,r0+24(FP)
M

TEXT ·Fn30986(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;Q$424,H;A(H)(G*1),H;I(H)(F*4),F;A	F,F;A(F)(G*1),F;J	L,$2;AS	a2;a0:A	S,F;w$0,(G)(F*1);P	E,E
A E,r0+24(FP)
M
a1:z	F;A	L,S;A	H,L;a2:A	F,H;O(G)(H*1),H;K	H,H;U	a0;A	S,W;w	BL,(G)(W*1);I-1(L),H;I	1(S),L;J	H,$1;AG	a1;A	L,S;X	a0

TEXT ·Fn31004(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A	H,H;A(H)(G*1),H;y$16,H;AE(G)(L*1),H;I	4(F),L;A	F,F;A(F)(G*1),F;y$16,F;AE(G)(L*1),F;J	F,H;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn31018(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$255;AG	a0;B	32(E),G;Q$16,H;Q	F,F;Q(G)(H*1),F;A	F,F;l(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31022(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;A(L)(G*1),L;Q$100,L;A(L)(G*1),L;I	20(H),S;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30730(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
Q$16,F;B$0,(E)(F*1)
M

TEXT ·Fn31077(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$255;AG	a0;B	32(E),F;B	·_consts+2704(SB),G;I(G)(H*2),G;A	G,G;l(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31091(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	32(H),W;A(W)(G*1),W;K	W,W;U	a4;I	16(H),Y;A(G)(Y*1),Y;A(Y)(G*1),Y;A	Y,R;O(G)(R*1),R;J	R,$255;U	a3;J	R,$30;U	a2;I	8(H),F;I	1(Y),H;A(G)(F*1),F;J	R,$28;T	a0;I	3(Y),L;J	F,L;AS	a3;J	F,H;Ac	a3;X	a3;a0:J	R,$29;T	a1;I	5(Y),L;J	F,L;AS	a3;J	F,H;Ac	a3;X	a3;a1:J	R,$246;AR	a3;X	a3;a2:
B	E,m+0(FP)
A	W,60a;I	8(H),W;A(G)(W*1),F;A	Y,H;P	S,S;A	S,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31085(SB);D 24a,E
B	m+0(FP),G
B	32(G),G;A	60a,W;a3:I	180(W),F;A$513,(G)(F*1);P	E,E
A E,r0+16(FP)
M
a4:A$3,E
A E,r0+16(FP)
M

TEXT ·Fn31106(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	140(H),G;A(F)(G*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:A	G,H;O(F)(H*1),F;J	F,$47;AJ	CL;O	CL,F;I(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn31111(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);P	S,S;A	S,L;A	L,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn31112(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F
A	l2+16(FP),G
A	G,G;K	E,E
A	l1+12(FP),H
A$0,L;n	L,H;A	H,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn31137(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	4(H),L;A(L)(G*1),L;K	L,L;T	a0;P	E,E;X	a5;a0:I	16(L),S;A(S)(G*1),S;K	S,S;T	a1;P	E,E;X	a5;a1:
B	E,m+0(FP)
A	H,l0+8(FP)
A	L,52a;A	S,44a;I	20(L),W;X	a3;a2:B	G,E;B	L,G;A	S,W;a3:A	W,48a;A	W,L;A(L)(G*1),L;A	L,40a;A	L,L;A(L)(G*1),L;Q$8,L;A(L)(G*1),H;A$8914679,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;K	E,E;U	a4;A	48a,S;Q$4,S;A	44a,W;A	52a,Y;I(Y)(W*4),R;I	20(R),R;J	R,S;AG	a2
A	l0+8(FP),H
P	E,E;B	L,G;X	a5;a4:
A	l0+8(FP),H
A	40a,E;B	L,G;a5:K	E,E;T	a6;A$11,E
A E,r0+16(FP)
M
a6:A	E,F;A(G)(F*1),F;Q$28,H;A	F,(G)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31162(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),L;j(G)(L*1),F;Q$20,H;A(G)(H*1),G;I	1(F),H;J	G,F;A$0,E;BB	H,E
A E,r0+16(FP)
M

TEXT ·Fn31171(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	176(H),L;A(L)(G*1),L;A	F,F;A	L,(G)(F*1);I	180(H),F;A(F)(G*1),F;A	S,H;A	F,(G)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn31190(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	132(H),L;A(L)(G*1),L;A	F,F;A	L,(G)(F*1);I	136(H),F;A(F)(G*1),F;A	S,H;A	F,(G)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn31199(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;A	H,G;A(G)(F*1),G;I	144(G),L;A(L)(F*1),L;I	20(H),S;A	L,(F)(S*1);Q$140,G;A(G)(F*1),G;Q$48,G;A(G)(F*1),G;Q$16,H;A	G,(F)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31204(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$255;AG	a0;B	32(E),G;Q$16,H;A(G)(H*1),H;I(H)(F*1),F;I	6(F),F;A	F,F;O(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31207(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A$0,(G)(L*1);Q$16,H;A(G)(H*1),H;I	4(H),L;O(L)(G*1),L;Q$5,H;O(H)(G*1),H;A	F,F;y$8,L;AE	H,L;A	L,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31211(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A$2,(G)(L*1);Q$16,H;A(G)(H*1),H;I	4(H),L;O(L)(G*1),L;Q$5,H;O(H)(G*1),H;A	F,F;y$8,L;AE	H,L;A	L,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31219(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A$4,(G)(L*1);Q$16,H;A(G)(H*1),H;I	4(H),L;O(L)(G*1),L;Q$5,H;O(H)(G*1),H;A	F,F;y$8,L;AE	H,L;A	L,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31223(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;A$6,(G)(L*1);Q$16,H;A(G)(H*1),H;I	4(H),L;O(L)(G*1),L;Q$5,H;O(H)(G*1),H;A	F,F;y$8,L;AE	H,L;A	L,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31256(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	24(H),L;A(L)(G*1),L;K	L,L;T	a0;Q$12,H;A(H)(G*1),L;a0:A	F,H;A$-1,(G)(H*1);I	40(L),H;A(H)(G*1),H;Q$4,F;A	H,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31274(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;Q$4,H;A(H)(G*1),H;A	F,F;A(F)(G*1),F;Q$4,F;A(F)(G*1),F;J	F,H;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+16(FP)
M

TEXT ·Fn31275(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	28(H),L;A(L)(G*1),L;A	H,S;B	S,32a;A(S)(G*1),F;A	L,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30730(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
Q$24,F;A$0,(E)(F*1);B	32a,F;B$0,(E)(F*1)
M

TEXT ·Fn31304(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	104(H),G;f	32(E),G;A(G),G;I	844(H),F;A	G,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn30820(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:B	32(G),E
A	l0+8(FP),F
I	856(F),G;A$0,(E)(G*1);Q$848,F;B$0,(E)(F*1)
M

TEXT ·Fn31337(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;K	H,H;T	a0;P	G,G;X	a1;a0:I	184(H),G;A(F)(G*1),G;a1:
B	E,m+0(FP)
A	G,G;A$64,(F)(G*1);B E,(d);A H,8a;N ·gcasmFwdFn25818(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),G;I	12(E),H;I	8(E),L;I	8(E),S;A	S,S;A$1,(G)(H*1);A	E,(G)(L*1);A$0,44(F);B	S,48(F);A$1,40(F);a2:
M

TEXT ·Fn31347(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),G;A	H,F;r$3,H;B	·_consts+2712(SB),L;Q	L,H;O(G)(H*1),G;q$7,F;A$1,H;y	F,H;q	G,H;X	a1;a0:P	H,H;a1:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn31359(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	708(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	256(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn31381(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;K	F,F;U	a0;I	772(H),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:K	S,S;U	a1;I	256(H),F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1);a1:
M

TEXT ·Fn3143(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	H,G;B(G)(E*1),H;A	F,F;B(F)(E*1),L;B	L,(E)(G*1);B	H,(E)(F*1)
M

TEXT ·Fn31434(SB),$192-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),L;I	4(H),S;A(S)(G*1),S;y$2,S;I	44(F),W;A(W)(G*1),Y;A	Y,R;u$8,Y;I	12(F),V;A(V)(G*1),V;A	S,Z;u$8,S;y$2,L;J	V,Y;SETLE	R13B;O	R13B,g;J	V,S;SETLE	R15B;O	R15B,k;K	g,k;T	aa;I	4(F),g;A(g)(G*1),g;J	g,Y;Az	R15B;O	R15B,k;J	g,S;Az	AL;O	AL,E;K	k,E;T	aa;A	W,116a;I	40(F),k;A(G)(k*1),k;A	k,84a;O	R10B,E;A	L,H;u$8,L;O	R15B,W;u$8,k;J	S,Y;T	a0;J	k,L;U	a9;a0:J	R,Z;T	a2;J	g,S;AY	a1;J	V,S;Ar	a1;I	8(F),W;A(G)(W*1),W;J	W,L;Ar	a1;I	36(F),W;A(G)(W*1),W;j	g,S;I(W)(S*4),S;A	S,W;A(G)(W*1),W;A	W,Y;A(Y)(G*1),Y;A	F,R;A(G)(R*1),R;I-1(R),V;J	R,L;AH	V,L;J	Y,L;Ar	bg;X	bc;a1:I	24(F),L;A(G)(L*1),L;I	28(F),S;A	L,(G)(S*1);A	H,L;A	116a,W;X	aa;a2:
A	F,l1+12(FP)
A	H,112a;A	Z,108a;A	V,52a;A	k,64a;j	R,Z;A	84a,V;J	V,H;T	a4;K	Z,Z;Ar	a3;I	28(F),L;I-256(E),R;A(G)(L*1),V;Aq	R;A	52a,Z;X	b4;a3:I	28(F),L;A(G)(L*1),R;A	52a,V;X	av;a4:B	G,176a;A	R,104a;A	Y,60a;A	S,72a;A	g,68a;A	E,92a;A	L,48a;A	W,56a;A	Z,76a;j	V,H;A	H,80a;D	H,g;B	g,152a;J	k,L;T	a5;J	S,Y;A	E,100a;A$0,E;B	E,144a;A	100a,E;X	a6;a5:A$4294967295,E;B	g,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E;A	72a,F;A	60a,G;J	F,G
A	l1+12(FP),F
B	176a,G;A	80a,H;A	48a,L;A	72a,S;A	56a,W;A	60a,Y;A	104a,R;A	84a,V;A	76a,Z;B	152a,g;A	64a,k;B	E,144a;A	92a,E;a6:D	Z,S;T	a7;A	E,96a;P	E,E;B	E,136a;A	96a,E;X	a8;a7:B	S,160a;A$4294967295,E;B	S,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E
A	l1+12(FP),F
B	176a,G;A	80a,H;A	48a,L;B	160a,S;A	56a,W;A	60a,Y;A	104a,R;A	84a,V;A	76a,Z;B	152a,g;A	64a,k;B	E,136a;A	92a,E;a8:y$8,Z;y$8,H;O	R10B,R;Af	g,R;O	R11B,V;Af	S,V;Am	V,R;D	Z,S;B	S,128a;D	H,H;A	52a,V;A	68a,Z;B	144a,g;X	ad;a9:I	28(F),L;A(G)(L*1),L;X	ab;aa:A	Z,(G)(W*1);I	40(F),H;A	L,(G)(H*1);Q$16,F;A(G)(F*1),E
A E,r0+16(FP)
M
ab:O	R12B,S;j	E,S;I	4(L),Y;Q	S,(G)(Y*1);I	8(L),Y;O	BL,R;Q	W,R;AD	S,R;Q	R,(G)(Y*1);A	H,L;A	116a,W;X	aa;ac:A	52a,V;B	L,R;A	g,W;A	48a,L;B	144a,g;ad:B	R,120a;Am	H,R;B	120a,L;AO	L,L;AY	ae;AO	R,R;AY	aj;ae:AF(R)(S*1),V;AO	R,R;AY	af;AO	V,V;AY	ai;af:AF(L)(S*1),R;AO	R,R;Au	ag;AO	V,V;Ar	ah;ag:I	28(F),V;A(G)(V*1),V;I	4(V),R;j	E,(G)(R*1);B	g,R;B	136a,g;Af	L,g;BE	g;AT$32,g;Q$8,V;Q	g,W;AD	W,E;j	E,(G)(V*1);AK	Y;f	H,L;A$256,E;X	ak;ah:I	28(F),L;A(G)(L*1),L;B	g,V;Af	R,g;AT$32,g;B	g,168a;j	E,g;I	4(L),E;Q	g,(G)(E*1);Q$8,L;Q$256,W;AD	g,W;Q	W,(G)(L*1);z	k;P	g,g;B	168a,E;B	R,L;B	V,R;X	ak;ai:I	28(F),L;A(G)(L*1),L;I-256(E),V;Aq	V;I	4(L),g;A(G)(g*1),S;j	E,S;Q$256,S;A	S,(G)(g*1);B	136a,g;B	g,S;Af	R,S;BE	S;AT$32,S;Q$8,L;Q	S,W;AD	W,V;Q	V,(G)(L*1);z	Y;B	S,g;P	E,E;B	R,L;B	128a,S;B	144a,R;X	ak;aj:I	28(F),R;A(G)(R*1),R;Af	L,g;AT$32,g;B	g,168a;j	E,g;I	4(R),E;Q	g,(G)(E*1);I	8(R),E;AD	g,W;Q	W,(G)(E*1);AK	k;Am	S,L;B	144a,R;A$256,g;B	168a,E;ak:J	Y,Z;Ak	al;A	52a,W;X	am;al:A	52a,W;J	Y,W;Ak	am;I	8(F),V;A(G)(V*1),V;J	V,k;Ar	am;A	Y,44a;I	36(F),V;A(G)(V*1),V;j	Z,Y;I(V)(Y*4),Y;A	Y,V;A(G)(V*1),V;A	V,W;A(W)(G*1),W;A	F,Z;A(G)(Z*1),Z;I-1(Z),R;J	k,Z;A	k,Z;At	R,k;J	W,k;Ar	as;X	ap;am:I	24(F),V;A(G)(V*1),V;an:I	28(F),W;A	V,(G)(W*1);A	48a,W;J	k,W;U	ao;A	52a,V;B	L,R;A	g,W;A	48a,L;B	144a,g;X	ad;ao:A	V,88a;A	72a,V;J	Y,V;T	ac;A	112a,H;A	108a,Z;A	88a,L;A	g,W;X	ab;ap:I	32(F),W;A(G)(W*1),R;I	24(F),V;A(G)(V*1),V;J	V,R;T	aq;I	16(F),W;A$98,(G)(W*1);A	52a,W;A	44a,Y;A	Z,k;A	R,V;B	144a,R;A	68a,Z;X	an;aq:I	16(R),V;A	V,(G)(W*1);A	Y,W;A(W)(G*1),Y;I	12(R),V;A	Y,(G)(V*1);A	R,Y;A	k,(G)(Y*1);I	4(R),Y;B$0,(G)(Y*1);A	R,(G)(W*1);A	52a,W;A	44a,Y;A	Z,k;A	R,V;B	144a,R;A	68a,Z;X	an;ar:A	W,V;A	Y,W;as:J	W,k;U	at;I	12(V),W;A(W)(G*1),W;A	W,Y;A(Y)(G*1),Y;J	Y,k;Ar	ar;I	12(V),Y;X	ap;at:A	52a,W;A	44a,Y;B	144a,R;A	Z,k;A	68a,Z;X	an;au:A$256,E;av:I	4(R),Z;j	E,(G)(Z*1);Q$8,R;I(W)(W*1),Z;Aq	Z;AD	E,Z;Q	Z,(G)(R*1);J	Y,g;Ar	aw;J	Y,V;AY	aw;I	8(F),R;A(G)(R*1),R;J	R,k;Ar	aw;I	36(F),R;A(G)(R*1),R;A	Y,Z;j	g,Y;I(R)(Y*4),Y;I-4(Y),Y;A	Y,R;A(R)(G*1),R;A	R,E;A(E)(G*1),E;A	F,H;A(G)(H*1),H;I-1(H),V;J	H,k;A	k,H;AH	V,k;J	E,k;Ar	b1;X	ay;aw:I	24(F),R;A(G)(R*1),R;ax:A	R,(G)(L*1);AK	Y;J	S,Y;T	au;A	108a,Z;A	R,L;A$256,E;X	ab;ay:I	32(F),R;A(G)(R*1),V;I	24(F),E;A(G)(E*1),E;J	E,V;T	az;I	16(F),E;A$98,(G)(E*1);A	112a,H;A	Z,Y;A	64a,k;A	V,R;A	52a,V;X	ax;az:I	16(V),E;A	E,(G)(R*1);I	12(V),E;A	V,R;I	4(V),H;A	Y,Y;A(Y)(G*1),F;A	F,(G)(E*1);A	k,(G)(R*1);B$0,(G)(H*1);A	V,(G)(Y*1)
A	l1+12(FP),F
A	112a,H;A	Z,Y;A	64a,k;A	V,R;A	52a,V;X	ax;b0:A	V,E;A	Y,R;b1:J	E,k;U	b2;I	12(R),Y;A(Y)(G*1),Y;A	Y,V;A(V)(G*1),V;J	V,k;Ar	b0;I	12(R),Y;X	ay;b2:A	112a,H;A	Z,Y;A	52a,V;A	64a,k;X	ax;b3:A	Y,V;A	R,Y;A$256,R;b4:I	4(V),E;Q	R,(G)(E*1);Q$8,V;I(W)(W*1),E;AD	E,R;Q	R,(G)(V*1);I	1(Y),R;J	g,R;AY	b5;J	Z,R;Ar	b5;I	8(F),V;A(G)(V*1),V;J	V,k;Ar	b5;I	36(F),V;A(G)(V*1),V;j	g,Y;I(V)(Y*4),Y;I	4(Y),Y;A	Y,V;A(V)(G*1),V;A	V,E;A(E)(G*1),E;A	F,H;A(G)(H*1),H;I-1(H),Z;J	H,k;A	k,H;AH	Z,k;J	E,k;Ar	ba;X	b7;b5:I	24(F),Y;A(G)(Y*1),Y;b6:A	Y,(G)(L*1);J	S,R;T	b3;A	108a,Z;A	Y,L;P	E,E;X	ab;b7:I	32(F),V;A(G)(V*1),Z;I	24(F),E;A(G)(E*1),E;J	E,Z;T	b8;I	16(F),V;A$98,(G)(V*1);A	112a,H;A	64a,k;A	Z,Y;A	52a,Z;X	b6;b8:I	16(Z),E;A	E,(G)(V*1);I	12(Z),V;A	Z,E;I	4(Z),H;A	Y,Y;A(Y)(G*1),F;A	F,(G)(V*1);A	k,(G)(E*1);B$0,(G)(H*1);A	Z,(G)(Y*1)
A	l1+12(FP),F
A	112a,H;A	64a,k;A	Z,Y;A	52a,Z;X	b6;b9:A	Z,E;A	Y,V;ba:J	E,k;U	bb;I	12(V),Y;A(Y)(G*1),Y;A	Y,Z;A(Z)(G*1),Z;J	Z,k;Ar	b9;I	12(V),Y;X	b7;bb:A	112a,H;A	52a,Z;A	64a,k;A	V,Y;X	b6;bc:I	32(F),W;A(G)(W*1),Y;I	24(F),R;A(G)(R*1),R;J	R,Y;T	bd;I	16(F),S;A$98,(G)(S*1);I	28(F),S;A	Y,(G)(S*1);A	H,L;A	116a,W;X	aa;bd:I	16(Y),R;A	R,(G)(W*1);I	12(Y),W;A	Y,R;I	4(Y),V;A	S,S;A(S)(G*1),g;A	g,(G)(W*1);A	L,(G)(R*1);B$0,(G)(V*1);A	Y,(G)(S*1);be:I	28(F),S;A	Y,(G)(S*1);A	H,L;A	116a,W;X	aa;bf:A	S,W;bg:J	Y,L;U	bh;I	12(W),S;A(S)(G*1),S;A	S,Y;A(Y)(G*1),Y;J	Y,L;Ar	bf;I	12(W),S;X	bc;bh:A	W,Y;X	be

TEXT ·Fn31484(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,60a;I-16(G),L;A	L,80(E);AD	S,F;I-4(G),S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn30728(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
M

TEXT ·Fn31507(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),L;A(L)(G*1),W;A	H,Y;A(G)(Y*1),R;J	R,W;Ac	a1;a0:A	R,(G)(Y*1);A(L)(G*1),G;A	F,S;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn31508(SB);D 24a,E
A E,r0+16(FP)
M
a1:A	R,V;O(V)(G*1),V;J	V,$10;AY	a2;K	V,V;U	a6;J	V,$9;Ak	a6;X	a0;a2:I-12(V),Z;J	Z,$1;AR	a6;J	V,$32;U	a6;J	V,$37;T	a0;z	R;A$37,S;X	a4;a3:A	R,V;O(V)(G*1),S;z	R;a4:J	S,$10;U	a5;J	S,$13;U	a5;J	R,W;T	a3;A	W,R;X	a6;a5:AK	R;a6:z	R;J	W,R;AG	a1;X	a0

TEXT ·Fn31549(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;A	H,G;A(G)(F*1),G;I	420(G),L;B(L)(F*1),L;I	24(H),S;B	L,(F)(S*1);Q$488,G;A(G)(F*1),G;Q$20,G;B(G)(F*1),G;Q$16,H;BR$32,G;B	G,(F)(H*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31563(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,E;y$13,E;P	H,E;A	E,F;r$17,F;P	F,E;A	E,F;y$5,F;P	F,E
A E,r0+16(FP)
M

TEXT ·Fn31593(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$257;AR	a0;P	H,H;a0:B	32(E),F;B	·_consts+2720(SB),G;I(G)(H*2),G;A	G,G;f	G,F;v(F),E;Q$25766768,E
A E,r0+16(FP)
M

TEXT ·Fn31594(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$390;AG	a0;B	32(E),F;B	·_consts+2728(SB),G;I(G)(H*2),G;A	G,G;f	G,F;v(F),F;Q$25766768,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31643(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$256,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32116(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25829096,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn31646(SB),$128-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	80(E),L;I-16(L),W;A	W,80(E);A	S,S;A(S)(G*1),S;K	S,S;AY	aa
B	E,m+0(FP)
A	H,l0+8(FP)
A	L,56a;I	240(H),S;A(S)(G*1),W;J	W,F;AY	a0;I	152(H),W;I	157(H),Y;f	G,Y;I	156(H),R;f	G,R;I	158(H),V;f	G,V;A(W)(G*1),W;AB(Y),Y;AB(R),R;v(V),V;X	a8;a0:
A	F,l1+12(FP)
A	S,92a;I-1721424(F),G;I-4(L),F;Aj	X0,X0;BA	G,X0;s	·gcf64_4010000000000000(SB),X1;AW	X1,X0;s	·gcf64_4096e00000000000(SB),X1;AV	X1,X0;A$1461,H;B E,(d);s X0,8a;A H,16a;A F,20a;N ·Fn32142(SB);s 24a,X0;AU	X0,X0;T	a1;JPC	a2;a1:P	G,G;X	a5;a2:s	·gcf64_c1e0000000000000(SB),X1;AU	X0,X1;Ac	a3;A$-2147483648,G;X	a5;a3:s	·gcf64_41e0000000000000(SB),X1;AU	X1,X0;Ac	a4;A$2147483647,G;X	a5;a4:CVTTSD2SL	X0,G;a5:A	G,72a;I-1(G),H
B	m+0(FP),E
A$4,F;B E,(d);A H,8a;A F,12a;N ·Fn32139(SB);D 16a,E
A	l1+12(FP),G
j	E,G;A	72a,S;AA$-365,S,W;I(G)(W*1),Y;I(G)(W*1),R;I-1721059(R),R;K$3,S;U	a6;A$25842960,E;X	a7;a6:A$25842928,E;a7:A	Y,88a;A	E,64a;A$1,F;A$2,L;n	L,F;A$60,L;A$59,S;n	S,L
B	m+0(FP),S
B	32(S),S;B	S,112a;I(G)(W*1),G;I-1721058(G),G;A	G,76a;J	R,L;A$0,G;Al	F,G;I(G)(Y*1),F;I(F)(F*2),E;y$2,E;Q$-20652702,E;A$367,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	64a,F;I(F)(E*2),F;A	F,F;B	112a,G;f	G,F;v(F),F;A	88a,Y;j	F,Y;Q$-1721058,Y
A	l1+12(FP),F
A	l0+8(FP),H
A	56a,L;A	92a,S;A	72a,W;A	E,R;A	76a,V
B	m+0(FP),E
a8:I	244(H),Z;A(Z)(G*1),Z;J	Z,W;T	a9;A(G)(S*1),S;J	S,F;AY	a9;A	W,80a;A	V,84a;A	Y,60a;A	R,68a;D	W,H;DECQ	H;B	H,96a;A$400,F;B E,(d);B H,8a;B F,16a;N ·Fn32140(SB);B 24a,E;B	E,104a
B	m+0(FP),E
B	96a,H;A$100,F;B E,(d);B H,8a;B F,16a;N ·Fn32140(SB);B 24a,E;B	104a,G;Am	E,G
B	m+0(FP),L
B	32(L),S;A	84a,W;I(G)(W*1),V;I	2(V),V;B	L,E
A	l0+8(FP),H
A	56a,L;A	80a,W;A	60a,Y;A	68a,R;B	S,G;a9:I	102(H),F;w$1,(G)(F*1);I	12(H),F;A	R,(G)(F*1);I	123(H),F;w$1,(G)(F*1);I	96(H),F;A	R,(G)(F*1);I	24(H),F;A	Y,(G)(F*1);I	105(H),F;Ad$257,(G)(F*1);I	28(H),F;A	V,(G)(F*1);I	119(H),F;w$1,(G)(F*1);I	80(H),F;A	W,(G)(F*1);I	100(H),F;Ad$257,(G)(F*1);I	4(H),F;I-1(W),S;Aq	S;I	8(H),Y;K	W,W;Az	R10B;AH	W,S;O	R10B,W;A	W,(G)(F*1);A	S,(G)(Y*1);aa:A	L,80(E);I	4(H),E;A$0,(G)(E*1);I	100(H),E;Ad$257,(G)(E*1);I	80(H),E;A(G)(E*1),E;I	8(H),F;Q$543,E;A	E,(G)(F*1)
M

TEXT ·Fn31665(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	G,48a;Q$4,H;P	F,F;A$120,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),G
I	124(G),L;B	48a,W;w$2,(W)(L*1);Q$140,G;O(W)(G*1),L;q$240,L;w	SIB,(W)(G*1)
M

TEXT ·Fn3167(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+360(SB),E;f	G,E;D(E),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn31695(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$23;AR	a0;P	F,F;X	a2;a0:B	32(E),G;I	140(H),L;O(L)(G*1),L;Ag$3,L;AS	a1;A$1,F;X	a2;a1:I(H)(F*1),F;I	100(F),F;A	F,F;O(F)(G*1),F;K	F,F;AN	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31705(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	140(H),G;f	32(E),G;O(G),E;q$239,E;K	F,F;A$0,F;A$16,H;n	H,F;AE	F,E;w	AL,(G)
M

TEXT ·Fn31724(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I(S)(H*1),L;I	100(L),L;A	L,L;f	G,L;AB(L),L;I(F)(H*1),H;I	100(H),H;A	H,H;f	H,G;AB(G),G;J	G,L;At	S,F;A	F,E
A E,r0+24(FP)
M

TEXT ·Fn31735(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
I	160(F),H;Q$196,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn34359(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0
A	l0+8(FP),H
A	E,F;B	G,E;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34402(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn31745(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25833332,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn31746(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,48a;A$-7,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	48a,F;P	G,G;A$25832840,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25832865;Ac	a0;A	G,40a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:Q$40,L;A(L)(F*1),L;Q$4,L;A(L)(F*1),F;K	F,F;A$9844351,L;n	F,L;X	a5;a3:Q$31,L;X	a5;a4:A$9844351,L;a5:A	L,44a
B	m+0(FP),E
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn31748(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	16(H),L;O(L)(G*1),L;K	L,L;T	a0;A$9844351,L;X	a2;a0:J	L,$1;T	a1;I	31(H),L;X	a2;a1:J	L,$2;T	ae;I	40(H),L;A(L)(G*1),L;Q$4,L;A(L)(G*1),L;K	L,L;T	a2;A$9844351,L;a2:A	F,W;P	L,F;K$3,F;U	a3;A	S,F;A	W,H;X	al;a3:K	S,S;AN	R9B;O	R9B,Y;K$3,L;T	a4;A	Y,Z;A	W,R;A	S,V;A	L,Y;X	ac;a4:K	S,S;T	a5;A	Y,Z;A	W,R;A	S,V;A	L,Y;X	ac;a5:A	L,Y;O(G)(Y*1),Y;A	W,R;w	R9B,(G)(R*1);K	Y,Y;U	ad;I	1(L),Y;I	1(W),R;I-1(S),V;K$3,Y;U	a6;J	S,$1;T	a7;a6:J	S,$1;AN	R12B;O	R12B,Z;X	ac;a7:A	Y,Y;O(G)(Y*1),Y;A	R,Z;w	R9B,(G)(Z*1);K	Y,Y;U	ag;I	2(L),Y;I	2(W),R;I-2(S),V;K$3,Y;U	a8;J	S,$2;T	a9;a8:J	S,$2;AN	R12B;O	R12B,Z;X	ac;a9:A	Y,Y;O(G)(Y*1),Y;A	R,Z;w	R9B,(G)(Z*1);K	Y,Y;U	ag;I	3(L),Y;I	3(W),R;I-3(S),V;K$3,Y;U	aa;J	S,$3;T	ab;aa:J	S,$3;AN	R12B;O	R12B,Z;X	ac;ab:A	Y,Y;O(G)(Y*1),Y;A	R,Z;w	R9B,(G)(Z*1);K	Y,Y;U	ag;I-4(S),R;I	4(W),F;Q$4,L;J	S,$4;AN	R11B;O	R11B,Y;A	Y,Z;A	R,V;A	L,Y;A	F,R;ac:K	Z,Z;U	ai;A	Y,L;O(G)(L*1),L;K	L,L;U	ag;J	V,$4;AS	ak;A	S,F;A	W,H;A	V,S;A	R,W;A	Y,L;X	al;ad:A	S,V;A	W,R;X	ag;ae:N Hp14(SB);af:AI	E,E;X	af;ag:K	V,V;U	ah;A	W,52a
A	S,l2+16(FP)
B	G,56a;A	R,H;P	F,F;A	V,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);B	56a,G
A	l2+16(FP),S
A	52a,W;ah:I(S)(W*1),F;I-1(F),F;A	F,F;w$0,(G)(F*1);A	W,E
A E,r0+24(FP)
M
ai:P	V,V;X	ag;aj:A	L,V;ak:A	Y,L;A(G)(L*1),L;I-16843008(L),Z;Aq	Z;AE	L,Z;q$-2139062144,Z;J	Z,$-2139062144;T	am;A	R,Z;A	L,(G)(Z*1);I-4(V),L;Q$4,R;Q$4,Y;J	L,$3;AG	aj;A	S,F;A	W,H;A	L,S;A	R,W;A	Y,L;al:K	S,S;T	ao;A	F,S;A	W,R;A	H,W;X	ai;am:A	S,F;A	W,H;A	R,W;A	Y,L;A	V,S;X	ao;an:AK	S;z	L;ao:A	L,Y;O(G)(Y*1),Y;A	W,R;w	R9B,(G)(R*1);K	Y,Y;U	ap;z	W;J	S,$1;T	an;A	F,S;A	W,R;A	H,W;X	ai;ap:A	S,V;A	W,R;A	F,S;A	H,W;X	ag

TEXT ·Fn31758(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25833504,(F)(G*1);I	4(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31759(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25833504,(F)(G*1);I	4(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn31762(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$240,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn31764(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn31763(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),S
A	l2+16(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:B	32(G),F;I	232(E),G;w$0,(F)(G*1);A	E,G;A$25833764,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn31764(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;A	E,G;A$25833764,(F)(G*1)
A	l1+12(FP),G
Q$232,G;O(F)(G*1),G;I	232(E),H;w	DL,(F)(H*1)
A E,r0+16(FP)
M

TEXT ·Fn31775(SB),$80-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
I	92(H),G;f	32(E),G;J(G),$0;AN	DL;O	DL,G;K	L,L;AN	R9B;O	R9B,L;q	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn31770(SB);B 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
B E,r0+32(FP)
M
a0:
B E,r0+32(FP)
M

TEXT ·Fn31801(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$116,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31919(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25835660,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn31804(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),S
A	l2+16(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:B	32(G),F;A	E,G;A$25836012,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn31809(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,S;A$2,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn31686(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;J	E,$12;T	a0;A$9401236,E;X	a2;a0:B	G,E
A	l0+8(FP),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31720(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M

TEXT ·Fn31812(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31805(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25836684,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn3182(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),W;Q$-56,W;A	W,Y;A(Y)(G*1),G;A	H,S;A	F,L;A	W,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn3183(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn31823(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$112,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32306(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25836972,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn31828(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·Fn32289(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;B	32(G),F;A	E,G;A$25837036,(F)(G*1)
A	l1+12(FP),G
P	H,H;X	a2;a0:P	E,E
A E,r0+16(FP)
M
a1:Q$2,H;a2:I(H)(G*1),L;I	12(L),L;A	L,L;l(F)(L*1),L;I(H)(E*1),S;I	12(S),S;A	S,S;Ad	L,(F)(S*1);K	L,L;T	a1
A E,r0+16(FP)
M

TEXT ·Fn31832(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$20,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn31828(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn31836(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$240,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn31764(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25837108,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn3184(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),W;I-52(W),Y;A	Y,Y;A(Y)(G*1),G;Q$-56,W;A	H,S;A	F,L;A	W,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn3183(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn31842(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25837508,(F);Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn31846(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn32060(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	84(E),G;B$1099511627776,H;B	H,(F)(G*1);I	76(E),G;B$0,(F)(G*1);A	E,G;A$25837568,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn31873(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;A	S,G;A(E)(G*1),L;K	L,L;AY	a1;A	F,L;q$-256,F;J	F,$256;U	a0;A$1,(E)(G*1);X	a1;a0:I	88(H),F;A	L,(E)(F*1)
M
a1:
M

TEXT ·Fn31874(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,L;A(G)(L*1),S;K	S,S;AY	a1;J	F,$1;T	a0;I	88(H),F;A(G)(F*1),F;X	a2;a0:A$1,(G)(L*1);P	E,E
A E,r0+24(FP)
M
a1:P	F,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn31877(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,56a;A$-3,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	56a,F;P	G,G;A$25837696,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25837725;Ac	a0;A	G,44a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:I	40(L),S;A(S)(F*1),S;Q$4,S;A(S)(F*1),F;K	F,F;A$9844351,S;n	F,S;X	a5;a3:I	31(L),S;X	a5;a4:A$9844351,S;a5:A	S,48a
B	m+0(FP),E
A	S,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	48a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E
A	l0+8(FP),F
I	64(F),G;I	52(F),L;I	56(F),S;A	44a,W;I(W)(W*8),Y;I(W)(Y*4),W;Q	E,W;I(W)(W*8),Y;I(W)(Y*4),W;A	W,52a
B	m+0(FP),E
B	32(E),W;A(G)(W*1),H;AF(W)(L*1),G;v(G),G;A(S)(W*1),L;A	G,S;r$5,G;Q$54,F;K$2,S;n	F,H;K	S,S;At	L,G;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35782(SB);D 16a,E;J	E,$1;A$1,F;BF	F,E;A	52a,F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn31882(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25837944,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn31883(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,48a;A$-3,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	48a,F;P	G,G;A$25837696,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25837725;Ac	a0;A	G,40a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:Q$40,L;A(L)(F*1),L;Q$4,L;A(L)(F*1),F;K	F,F;A$9844351,L;n	F,L;X	a5;a3:Q$31,L;X	a5;a4:A$9844351,L;a5:A	L,44a
B	m+0(FP),E
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn31898(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;B$0,(G)(L*1);I	12(H),L;B$0,(G)(L*1);A	H,L;A$25838504,(G)(L*1);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31899(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn31939(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(G)(F*1),G;K	G,G;U	a1;I	744(G),H;A(H)(F*1),H;K	H,H;T	a0;Q$868,G;A(G)(F*1),H;a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31952(SB),$32-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(F)(G*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;Aj	X0,X0
s X0,r0+16(FP)
M
a0:B	32(F),F;Q$712,E;A	E,E;s(F)(E*1),X0
s X0,r0+16(FP)
M
a1:B	·_consts+1640(SB),E;Q	G,E;s(F)(E*1),X0
s X0,r0+16(FP)
M

TEXT ·Fn31954(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(G)(F*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	724(E),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M
a1:B	·_consts+2736(SB),H;Q	H,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn31956(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(G)(F*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	52(E),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M
a1:Q$60,G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn31960(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(G)(F*1),G;K	G,G;T	a0;P	F,F;X	a2;a0:I	372(G),H;O(F)(H*1),H;K	H,H;U	a1;P	F,F;X	a2;a1:Q$376,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn31962(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(F)(G*1),G;K	G,G;U	a0;Q$88,G;X	a1;a0:
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),F;I	80(E),G;a1:A	G,G;A(F)(G*1),F;J	F,$-1;AN	CL;O	CL,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn31964(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(F)(G*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	80(E),G;A	G,G;f	G,F;AB(F),E
A E,r0+16(FP)
M
a1:Q$88,G;A	G,G;f	G,F;AB(F),E
A E,r0+16(FP)
M

TEXT ·Fn31966(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	112(H),G;A(F)(G*1),G;K	G,G;T	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn32441(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;I	46(E),G;A	G,G;f	G,F;AB(F),E
A E,r0+16(FP)
M
a1:Q$54,G;A	G,G;f	G,F;AB(F),E
A E,r0+16(FP)
M

TEXT ·Fn32001(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25839108,(F);Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32021(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31805(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25841560,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32030(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31805(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25841808,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32046(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I	24(H),G;f	32(E),G;A(G),F;t	F,$6;AS	a0;AC$3,F;B$1099511693568,G;AT	F,G;X	a1;a0:P	G,G;a1:q$1,G;A	G,E
A E,r0+16(FP)
M

TEXT ·Fn32061(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25842204,(F);Q$40,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn32063(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
J	F,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
Q$4,H;Q$4,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34404(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
Q$40,H
A	l1+12(FP),F
Q$40,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34404(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn32065(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;Q$-4,H;A	H,H;A(H)(G*1),H;Q$4,H;A(G)(H*1),H;A	F,F;A(F)(G*1),F;Q$-4,F;A	F,F;A(F)(G*1),F;Q$4,F;A(G)(F*1),F;J	F,H;AJ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn32069(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;O(F)(G*1),G;J	G,$1;T	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	4(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$84,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn32072(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	124(H),G;I	4(H),L;A	H,S;O(F)(S*1),S;A(G)(F*1),G;A(L)(F*1),L;K	S,S;T	a0;I	4(H),L;a0:I(L)(G*2),G;j$-128,H;A(H)(F*1),H;K	G,G;U	a5;J	H,$-1;Au	a4;K	H,H;Ak	a2;A	G,H;l(H)(F*1),H;K	H,H;U	a1;P	E,E;X	ad;a1:P	E,E;X	a6;a2:U	a3;P	E,E;X	a8;a3:P	E,E;X	a6;a4:P	E,E;X	a6;a5:P	E,E;a6:
A E,r0+16(FP)
M
a7:Q	S,G;A	L,E;a8:J	H,$1;U	a9;A	G,L;l(L)(F*1),L;q$-1024,L;J	L,$55296;T	a9;I	2(G),L;l(L)(F*1),L;q$64512,L;J	L,$56320;U	aa;a9:A$-1,L;A$2,S;X	ab;aa:A$-2,L;A$4,S;ab:Q	L,H;I	1(E),L;K	H,H;T	a7;A	L,E;X	a6;ac:A	H,E;A	G,H;A	L,G;ad:q$64512,H;I	2(G),L;J	H,$55296;T	ae;I	2(G),H;l(H)(F*1),H;q$64512,H;J	H,$56320;T	ae;I	4(G),L;ae:A	L,G;l(G)(F*1),G;I	1(E),H;K	G,G;T	ac;A	H,E;X	a6

TEXT ·Fn32082(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	124(F),L;A(L)(G*1),L;I	4(F),W;A(W)(G*1),W;A	F,Y;O(G)(Y*1),Y;I	4(F),R;I	128(F),V;A(V)(G*1),S;K	Y,Y;n	W,R;I(R)(L*2),F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn35508(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn32097(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	24(H),G;w$0,(F)(G*1);I	16(H),G;B$0,(F)(G*1);I	8(H),G;B$0,(F)(G*1);A	H,G;B$0,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn32099(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),E;I	16(H),G;A	W,(E)(G*1);I	12(H),G;A	L,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	20(H),G;A	F,(E)(G*1)
M

TEXT ·Fn32100(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),L;Ad$0,(G)(L*1);I	8(H),L;A	F,(G)(L*1);A	H,F;A$25842484,(G)(F*1);I	4(H),F;A$0,(G)(F*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn32115(SB),$104-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
A	V,R;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn32114(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,92a;A	E,H;A$13,F
A	l6+32(FP),S
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn31688(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+40(FP)
M
a1:A	92a,E
A E,r0+40(FP)
M

TEXT ·Fn32117(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$256,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32116(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32118(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31682(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F
A	l0+8(FP),G
Q$232,G;s(F)(G*1),X0
A	l1+12(FP),G
Q$232,G;s(F)(G*1),X1;AU	X1,X0;AJ	DL;SETPC	CL;q	F,G;O	DL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn32139(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
K	H,H;Au	a0;A	H,E;A	F,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A E,r0+16(FP)
M
a0:I	1(H),E;A	F,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;AK	E
A E,r0+16(FP)
M

TEXT ·Fn32140(SB),$48-32
C
B m+0(FP),E
B l0+8(FP),H
B l1+16(FP),F
AO	H,H;Au	a0;B	H,E;B	F,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E
B E,r0+24(FP)
M
a0:AF	1(H),E;B	F,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E;DECQ	E
B E,r0+24(FP)
M

TEXT ·Fn32142(SB),$56-32
C
B m+0(FP),E
s l0+8(FP),X0
D l1+16(FP),H
D l2+20(FP),F
Aj	X1,X1;BA	H,X1;s	X1,32a;Ah	X0,X2;BO	X1,X2;B	32(E),E;B	E,40a;O	Sse41(SB),G;K	G,G;U	a0;ROUNDSD$1,X2,X2;X	a1;a0:
s	X0,l0+8(FP)
Ah	X2,X0;s X0,(d);N ·gcasmMathFloor(SB);s 8a,X0;B	40a,E
A	l2+20(FP),F
O	Sse41(SB),G;s	32a,X1;Ah	X0,X2
s	l0+8(FP),X0
a1:K	F,F;U	a9;K	G,G;U	a2;ROUNDSD$1,X0,X3;X	a3;a2:s	X2,24a;s X0,(d);N ·gcasmMathFloor(SB);s 8a,X0;B	40a,E
A	l2+20(FP),F
s	32a,X1;s	24a,X2;Ah	X0,X3;a3:AW	X2,X1;Ay	X1,X3;AU	X3,X3;T	a4;JPC	a5;a4:P	G,G;X	a8;a5:s	·gcf64_c1e0000000000000(SB),X1;AU	X3,X1;Ac	a6;A$-2147483648,G;X	a8;a6:s	·gcf64_41e0000000000000(SB),X1;AU	X1,X3;Ac	a7;A$2147483647,G;X	a8;a7:CVTTSD2SL	X3,G;a8:A	F,F;A	G,(E)(F*1);a9:Ah	X2,X0
s X0,r0+24(FP)
M

TEXT ·Fn32149(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),S
A	l2+16(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),F;A	E,E;A$25843520,(F)(E*1)
M

TEXT ·Fn32151(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25843520,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32153(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D	H,F;AF(F)(F*2),F;B	F,G;AC$2,F;AF	17(F),H;B	H,L;BG$63,H;B$-2912643801112034465,E;B	G,S;Af	L;AF(G)(S*4),G;AF	17(G),G;BG$4,G;Am	H,G;AF(G)(G*8),H;AF(G)(H*2),G;Am	G,F;f$17,F;AO	F,F;A$12,G;B$-7,H;BM	H,G;t	G,F;SETLE	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn32158(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,G;f	32(E),G;J(G),$0;Ar	a0;P	F,F;X	a1;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
I	1(F),H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32157(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;A	E,44a;B	G,E
A	l1+12(FP),H
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32157(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;A	44a,F;j	E,F;a1:A	F,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn32172(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25844488,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32173(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),S
A	l2+16(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),F;A	E,E;A$25844488,(F)(E*1)
M

TEXT ·Fn32186(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25845152,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32187(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),S
A	l2+16(FP),L
A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),F;A	E,E;A$25845152,(F)(E*1)
M

TEXT ·Fn32194(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);I(F)(F*2),H;y$2,H;A	H,44a;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32190(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,40a;A	44a,H;Q$-12,H;B	G,E
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32190(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:B	32(G),F
A	l2+16(FP),G
A	G,G;A(F)(G*1),F;A	40a,G;j	E,G;K	F,F;A$0,E;CMOVLLE	G,E
A E,r0+24(FP)
M

TEXT ·Fn32206(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25845784,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32207(SB),$56-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D	F,F;B	F,40a;AF(F)(F*4),G;AF(F)(G*2),E;AF	3(E),E;AO	E,E;Au	a0;A$30,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E;X	a1;a0:AF(F)(G*2),E;AF	4(E),E;A$30,H;B E,(d);B H,8a;N Hp395(SB);B 16a,E;DECQ	E;a1:B	40a,F;IMUL3Q	$354,F,F;AF(E)(F*1),E;AF-354(E),E
B E,r0+24(FP)
M

TEXT ·Fn32210(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,G;f	32(E),G;J(G),$0;AY	a0;I(F)(F*4),G;I(F)(G*2),H;I(F)(G*2),F;I	14(F),F;D	F,F;B	F,G;BG$63,F;A$2290649225,L;Af	L,G;BG$36,G;j	F,G;AA$30,G,F;j	F,H;I	14(H),F;J	F,$11;A$354,F;A$355,G;At	G,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn32213(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25846032,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32216(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25846280,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32224(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25848044,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32231(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$256,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32116(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25848512,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32280(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25849596,(F);Q$72,H;B E,(d);A H,8a;N ·gcasmFwdFn34827(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn34827(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn32281(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25849596,(F);Q$72,H;B E,(d);A H,8a;N ·gcasmFwdFn34827(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn34827(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32287(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	10(H),G;w$17,(F)(G*1);I	8(H),G;Ad$0,(F)(G*1);I	4(H),G;A$0,(F)(G*1);A	H,G;A$25849780,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn32288(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	10(H),G;w	CL,(E)(G*1);I	8(H),F;Ad	S,(E)(F*1);I	4(H),F;A$0,(E)(F*1);A	H,F;A$25849780,(E)(F*1)
M

TEXT ·Fn32289(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A$0,(G)(L*1);A	H,L;A$25849780,(G)(L*1);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32290(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn32297(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn32289(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32299(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	10(H),G;f	F,G;AB(G),G;J	G,$-1;T	a0;A$9844351,E
A E,r0+16(FP)
M
a0:B	·_consts+2744(SB),H;I(H)(G*4),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn32307(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$112,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32306(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32342(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$76,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,52a;A	E,H;A$76,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
B	m+0(FP),E
A	52a,H;B E,(d);A H,8a;N ·gcasmFwdFn32060(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25852716,(F)(G*1);A	52a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn32349(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	12(H),G;A	S,(E)(G*1);I	8(H),G;A$0,(E)(G*1);I	4(H),G;A	F,(E)(G*1);A	H,F;A$25852656,(E)(F*1)
M

TEXT ·Fn32363(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25853212,(F);Q$320,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$80,H;B E,(d);A H,8a;N ·gcasmFwdFn32448(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·Fn32061(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn32421(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	36(H),G;A(G)(F*1),G;I	12(H),L;A(L)(F*1),E;Q$8,H;Q(F)(H*1),E;J	G,E;AH	G,E;AK	E
A E,r0+16(FP)
M

TEXT ·Fn32487(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;Au	a1;B	32(E),G;I	697(H),L;f	G,L;AB(L),L;J	F,L;Au	a0;A	L,F;a0:I(F)(H*1),F;I	676(F),F;A	F,F;f	G,F;AB(F),F;X	a2;a1:P	F,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn32502(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	4(H),W;w	SIB,(G)(W*1);I	2(H),L;Ad	S,(G)(L*1);A	H,L;Ad	F,(G)(L*1);I	8(H),F;w$0,(G)(F*1);A	H,E
A E,r0+24(FP)
M

TEXT ·Fn32521(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	72(H),G;O(G)(F*1),G;K	G,G;U	a0
A	H,l0+8(FP)
I	64(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a2;B	32(E),F
A	l0+8(FP),H
a0:I	16(H),G;O(G)(F*1),G;K	G,G;U	a1;I	8(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;a1:
M
a2:
M

TEXT ·Fn32589(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	132(H),L;A(L)(G*1),L;K	L,L;AY	a0;P	L,L;X	a5;a0:I	4(H),S;I	128(H),W;I	88(H),Y;A	S,S;O(S)(G*1),S;A(W)(G*1),W;A(Y)(G*1),Y;K	S,S;T	a1;I	88(H),Y;a1:I(Y)(W*1),S;AK	L;X	a3;a2:z	S;AK	L;a3:A	S,W;O(W)(G*1),W;O	CL,Y;J	W,Y;U	a4;K	L,L;T	a2;J	W,Y;a4:AJ	SIB;O	SIB,L;a5:K	L,L;T	a8;I	264(H),L;A(L)(G*1),L;K	L,L;Ar	a7;I	136(H),S;I	260(H),W;I	220(H),Y;A	S,S;O(S)(G*1),S;A(W)(G*1),W;A(Y)(G*1),Y;K	S,S;T	a6;I	220(H),Y;a6:I(Y)(W*1),H;AK	L;X	ab;a7:P	E,E;X	a9;a8:A$1,E;a9:
A E,r0+16(FP)
M
aa:z	H;AK	L;ab:A	H,S;O(S)(G*1),S;O	CL,W;J	S,W;U	ac;K	L,L;T	aa;J	S,W;ac:AJ	CL;O	CL,E;X	a9

TEXT ·Fn32596(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25857664,(F);Q$136,H;B E,(d);A H,8a;N ·Fn32069(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·Fn32069(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn32597(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25857664,(F);Q$136,H;B E,(d);A H,8a;N ·Fn32069(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·Fn32069(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32599(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25857368,(F);Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32605(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,G;B(E)(G*1),G;A	H,L;B	G,(E)(L*1);I	8(F),G;A(E)(G*1),G;Q$8,H;A	G,(E)(H*1);Q$4,F;A$0,(E)(F*1)
M

TEXT ·Fn32607(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),H;K	H,H;U	a2
B	E,m+0(FP)
I	8(H),G;O(F)(G*1),G;K	G,G;U	a0;A	H,36a;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn3261(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
P	G,G;X	a1;a0:
A	l0+8(FP),H
A	E,G;B	F,E;a1:A	G,44a;B E,(d);A H,8a;N ·gcasmFwdFn34897(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;J	E,$-1;U	a2
A	l1+12(FP),G
J	E,G;Ar	a0;a2:A	44a,E
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn32614(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25857888,(F);Q$4,H;B E,(d);A H,8a;N ·Fn32607(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32620(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;A	H,G;A$0,(E)(G*1);Q$4,F;A(E)(F*1),F;I	4(H),G;A	S,H;AC$32,H;Av	H,F;B	F,(E)(G*1)
M

TEXT ·Fn32623(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25858020,(F);Q$352,H;B E,(d);A H,8a;N ·gcasmFwdFn32298(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$288,H;B E,(d);A H,8a;N ·gcasmFwdFn32393(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn32087(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn32627(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25858084,(F);Q$352,H;B E,(d);A H,8a;N ·gcasmFwdFn32393(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$288,H;B E,(d);A H,8a;N ·gcasmFwdFn32393(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn32087(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn32637(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	12(H),G;A$0,(E)(G*1);I	8(H),G;A	S,(E)(G*1);I	4(H),G;A	F,(E)(G*1);A	H,F;A$25858528,(E)(F*1)
M

TEXT ·Fn32673(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	202(H),G;O(G)(F*1),G;K	G,G;U	a0;A$1,F;X	a2;a0:I	404(H),G;O(G)(F*1),G;J	G,$1;U	a1;P	F,F;X	a2;a1:I	362(H),G;O(G)(F*1),F;a2:q$1,F;A	F,E
A E,r0+16(FP)
M

TEXT ·Fn32687(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	24(H),F;A$0,(E)(F*1);A	H,F;A$1,(E)(F*1);I	8(H),F;B$0,(E)(F*1);I	13(H),F;B$0,(E)(F*1)
M

TEXT ·Fn32688(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	24(H),F;A$0,(E)(F*1);I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$-4294967296,G;B	G,(E)(F*1);A	H,F;A$2,(E)(F*1)
M

TEXT ·Fn32692(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	12(H),G;B$0,(E)(G*1);I	20(H),G;B$0,(E)(G*1);I	8(H),G;A	F,(E)(G*1);A	H,F;A$8,(E)(F*1)
M

TEXT ·Fn32700(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;A$25857320,F;A$25859188,S;P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn15043(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a0;B	32(G),F
A	l0+8(FP),G
Q$4,G;A(F)(G*1),G;I	4(E),H;A(F)(H*1),F;J	F,G;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn32709(SB),$40-12
C
B m+0(FP),E
B	32(E),F;f	·_consts+2752(SB),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+8(FP)
M
a0:B	32(F),F;B	·_consts+2760(SB),G;A$0,(F)(G*1);B	·_consts+2752(SB),G;A$0,(F)(G*1);A$1,E
A E,r0+8(FP)
M

TEXT ·Fn3272(SB),$40-8
C
B m+0(FP),E
A	80(E),F;Q$-16,F;A	F,G;f	32(E),G;A	F,80(E);A$8639659,(G);A$9593330,H;B E,(d);A H,8a;A F,12a;N ·Fn15039(SB)
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn32722(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,G;A(E)(G*1),L;A	H,S;A	L,(E)(S*1);I	4(F),L;l(E)(L*1),L;I	4(H),S;Ad	L,(E)(S*1);Q$8,F;A(E)(F*1),F;Q$8,H;A	F,(E)(H*1);A$0,(E)(G*1)
M

TEXT ·Fn32734(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25861596,(F);Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn32735(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn32298(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn32736(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25861596,(F);Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn32735(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn32298(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32763(SB),$40-44
C
B m+0(FP),E
D l0+8(FP),H
s l1+16(FP),X0
D l2+24(FP),F
D l3+28(FP),S
D l4+32(FP),L
B	32(E),W;A	L,L;A(W)(L*1),L;K	L,L;AY	a0;A	H,L;A(W)(L*1),L;Q$32,L;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty19(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a1;P	E,E
A E,r0+40(FP)
M
a0:A	F,E;a1:
A E,r0+40(FP)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn32765(SB),$40-44
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
D l3+28(FP),L
D l4+32(FP),W
B	32(E),Y;A	W,W;A(Y)(W*1),W;K	W,W;AY	a0;A	H,W;A(Y)(W*1),W;Q$56,W;f	Y,W;D(W),W;B	64(E),Y;t	Y,W;AR	a3;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty20(SB),W;t	R,W;T	a2
B	E,m+0(FP)
B(G),W;N	W
B	m+0(FP),W
J	40(W),$0;U	a1;P	E,E
A E,r0+40(FP)
M
a0:A	S,E;a1:
A E,r0+40(FP)
M
a2:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn32767(SB),$72-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	W,G;f	32(E),G;J(G),$0;AY	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
A	W,l4+24(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn32416(SB);s 16a,X0
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),W
A	l0+8(FP),H
A	H,Y;A(W)(Y*1),Y;Q$40,Y;f	Y,W;D(W),W;B	64(E),Y;t	Y,W;AR	a3;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty21(SB),W;t	R,W;T	a2;B(G),W
A	l2+16(FP),F
A	l3+20(FP),S
A	l4+24(FP),L
As$-24;N	W;As$24
B	m+0(FP),W
J	40(W),$0;T	a1
A	l2+16(FP),S
a0:A	S,E
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M
a2:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn32768(SB),$72-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
A	W,G;f	32(E),G;J(G),$0;AY	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
A	W,l4+24(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn32416(SB);s 16a,X0
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),W
A	l0+8(FP),H
A	H,Y;A(W)(Y*1),Y;Q$36,Y;f	Y,W;D(W),W;B	64(E),Y;t	Y,W;AR	a3;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty21(SB),W;t	R,W;T	a2;B(G),W
A	l2+16(FP),F
A	l3+20(FP),S
A	l4+24(FP),L
As$-24;N	W;As$24
B	m+0(FP),W
J	40(W),$0;T	a1
A	l2+16(FP),S
a0:A	S,E
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M
a2:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn32791(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;A	S,G;A(E)(G*1),L;K	L,L;AY	a1;A	F,L;q$-256,F;J	F,$256;U	a0;A$1,(E)(G*1);X	a1;a0:I	108(H),F;A	L,(E)(F*1)
M
a1:
M

TEXT ·Fn32792(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,L;A(G)(L*1),S;K	S,S;AY	a1;J	F,$1;T	a0;I	108(H),F;A(G)(F*1),F;X	a2;a0:A$1,(G)(L*1);P	E,E
A E,r0+24(FP)
M
a1:P	F,F;a2:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn32803(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25862596,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32804(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,48a;A$-3,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	48a,F;P	G,G;A$25862248,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25862277;Ac	a0;A	G,40a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:Q$40,L;A(L)(F*1),L;Q$4,L;A(L)(F*1),F;K	F,F;A$9844351,L;n	F,L;X	a5;a3:Q$31,L;X	a5;a4:A$9844351,L;a5:A	L,44a
B	m+0(FP),E
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn32816(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25862932,(F)(G*1);I	12(H),G;O(F)(G*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn32817(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25862932,(F)(G*1);I	12(H),G;O(F)(G*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M
a1:
M

TEXT ·Fn32821(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	4(H),L;I	4(F),W;A	W,52a;A(W)(G*1),Y;A	F,R;B	R,56a;A(R)(G*1),H;I	8(H),V;A(V)(G*1),V;I	4(H),Z;f	G,Z;v(Z),Z;A	Z,g;r$5,Z;A(L)(G*1),L;A	L,44a;K	g,g;At	V,Z;J	Y,Z;Ac	a0;A$65535,Z;X	a2;a0:I	16(H),V;A(V)(G*1),V;Ag$1,g;AS	a1;I	6(H),V;a1:I(V)(Y*2),V;A	V,V;l(V)(G*1),V;A	V,Z;q$64512,V;J	V,$55296;T	a2;I	8(F),V;A(V)(G*1),V;I	1(Y),g;J	V,g;AY	a3;a2:A	Z,Y;q$63488,Z;J	Z,$55296;A$-1,V;AP	V,Y;X	a4;a3:A	Y,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35538(SB);D 16a,E
B	m+0(FP),G
B	32(G),L
A	l1+12(FP),F
A	l2+16(FP),S
A	52a,W;B	56a,R;A$-1,V;A	E,Y;B	L,G
B	m+0(FP),E
A	44a,L;a4:J	Y,L;AJ	R12B;O	R12B,Z;U	a5;I	12(F),g;O(G)(g*1),g;Ag$0,g;AS	a5;A	Y,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34913(SB);D 16a,E;A	E,48a
B	m+0(FP),E
A	44a,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34913(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;A	48a,S;J	E,S;AJ	DIB;O	DIB,Z;B	G,E
A	l1+12(FP),F
A	l2+16(FP),S
A	52a,W;B	56a,R;A$-1,V;B	L,G;a5:K	Z,Z;U	ab;A(G)(W*1),L;A(G)(R*1),H;I	8(H),Y;A(G)(Y*1),Y;I	4(H),R;f	G,R;v(R),R;A	R,Z;r$5,R;K	Z,Z;At	Y,R;J	L,R;Ac	a6;A$65535,R;X	a8;a6:I	16(H),Y;A(G)(Y*1),Y;Ag$1,Z;AS	a7;I	6(H),Y;a7:I(Y)(L*2),Y;A	Y,Y;l(G)(Y*1),Y;A	Y,R;q$64512,Y;J	Y,$55296;T	a8;I	8(F),Y;A(G)(Y*1),Y;I	1(L),Z;J	Y,Z;AY	a9;a8:A	R,F;q$63488,R;J	R,$55296;AP	V,F;X	aa;a9:A	L,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35538(SB);D 16a,E
B	m+0(FP),G
B	32(G),G;A	52a,L;A(L)(G*1),S;A	L,W;A	E,F;A	S,L
A	l2+16(FP),S
aa:I	64(S),H;J	F,$65536;A$2,F;A$1,S;BI	S,F;Q	L,F;A	F,(G)(W*1);A	F,(G)(H*1);ab:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn32825(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A$25863196,(F)(G*1);A	H,G;A$25863172,(F)(G*1);I	16(H),G;O(F)(G*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	8(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn32864(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	68(H),G;f	32(E),G;A(G),G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn33548(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	aa;K	E,E;U	a0;A$1,G;X	a9;a0:B	32(G),L
A	l0+8(FP),H
I	8(H),S;l(L)(S*1),S;Ag$0,S;AS	a1;P	G,G;X	a9;a1:I	12(H),W;A(W)(L*1),W;v	S,S;A	S,Y;r$5,S;K	Y,Y;At	W,S;K	S,S;T	a2;P	G,G;X	a9;a2:
A	l1+12(FP),S
I	8(S),W;A(W)(L*1),W;I	4(S),Y;A(Y)(L*1),F;J	F,W;T	a3;P	G,G;X	a9;a3:A	S,Y;A(Y)(L*1),Y;I	8(Y),R;A(R)(L*1),R;I	4(Y),V;f	L,V;v(V),V;A	V,Z;r$5,V;K	Z,Z;At	R,V;J	F,V;Ac	a4;A$65535,R;X	a6;a4:I	16(Y),R;A(R)(L*1),R;Ag$1,Z;AS	a5;I	6(Y),R;a5:I(R)(F*2),R;A	R,R;l(L)(R*1),L;A	L,R;q$64512,L;J	L,$55296;T	a6;I	1(F),L;J	W,L;AY	a7;a6:A	R,L;q$63488,R;J	R,$55296;A$-1,W;AP	W,L;X	a8;a7:B	G,E;A	Y,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35538(SB);D 16a,E
B	m+0(FP),G
A	l0+8(FP),H
A	E,L;a8:A	L,48a;Q$4,H;B	G,E;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35538(SB);D 16a,E;A	48a,H;J	E,H;AJ	DL;O	DL,G;U	a9
B	m+0(FP),L
B	32(L),S
A	l1+12(FP),W
Q$12,W;O(S)(W*1),S;Ag$0,S;AS	a9;A	E,44a;B	L,E;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34913(SB);D 16a,E;A	E,52a
B	m+0(FP),E
A	44a,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34913(SB);D 16a,E;A	52a,G;J	E,G;AJ	DL;O	DL,G;a9:A	G,E
A E,r0+16(FP)
M
aa:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn32884(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25864188,(F);Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32888(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	200(F),G;l(E)(G*1),G;K	G,G;T	a0;Q$68,F;AE$256,(E)(F*1);a0:
M

TEXT ·Fn32892(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	4(F),G;O(E)(G*1),G;J	G,$1;U	a0;A$1,G;X	a2;a0:I	68(F),G;A(E)(G*1),G;Ag$6,G;AS	a1;A$1,G;X	a2;a1:q$128,G;r$7,G;a2:K	G,G;T	a3;Q$68,F;AE$256,(E)(F*1);a3:
M

TEXT ·Fn32897(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25865380,(F);Q$4,H;B E,(d);A H,8a;N ·Fn32607(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn32917(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,40a;A$25885200,(G)(L*1);Q$4,H;B E,(d);A H,8a;A F,12a;N ·Fn35514(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	40a,G;A$25866316,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn32918(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;B	L,40a;A$25885200,(G)(L*1);Q$4,H;Q$4,F;B E,(d);A H,8a;A F,12a;N ·Fn35514(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;B	40a,G;A$25866316,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn3294(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$28,G;A(F)(G*1),F;K	F,F;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B E,(d);N ·gcasmFwdFn33572(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,H;A$1,S;B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3282(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn32946(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$232,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31669(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25866612,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn3295(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$28,G;A(F)(G*1),F;K	F,F;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B E,(d);N ·gcasmFwdFn33563(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,H;P	S,S;B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3282(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn3296(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$28,G;A(F)(G*1),F;K	F,F;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B E,(d);N ·gcasmFwdFn33561(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,H;P	S,S;B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3282(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn32978(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;I	12(H),S;A(S)(L*1),H;K	H,H;U	a0;A	H,S;A(S)(L*1),S;Q$164,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a2;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty16(SB),L;t	W,L;T	a1
B	E,m+0(FP)
B(G),L;N	L
B	m+0(FP),L
J	40(L),$0;U	a0
M
a0:
M
a1:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn33008(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	F,F;U	a0;l	S,G;r$1,G;A	F,F;K$1,S;A$1,S;BQ	F,S;K	G,G;T	a5;X	a3;a0:P	F,F;a1:B	32(E),E;I	16(H),G;B	F,(E)(G*1);AO	F,F;T	a2;A	L,F;A$9,(E)(F*1);a2:
M
a3:B	S,F;X	a1;a4:B	W,S;a5:Af	F,F;A	G,W;r$1,G;q$32767,G;K$1,W;A$1,W;BQ	F,W;Af	S,W;K	G,G;T	a4;B	W,S;X	a3

TEXT ·Fn33069(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(H),L;A(L)(G*1),L;I	4(H),W;AF(G)(W*1),Y;v(Y),Y;A	Y,R;r$5,Y;A	F,F;l(G)(W*1),W;A(G)(F*1),F;K	R,R;At	L,Y;Ag$0,W;Ac	a4;v	W,W;K	W,W;Au	a0;A	W,L;r$5,L;a0:K	L,L;Ar	a1;P	E,E;X	a2;a1:A	L,E;a2:j	E,L;J	Y,L;At	Y,L;K	Y,Y;A$0,Y;Al	L,Y;K	F,F;U	a3;I	16(H),L;A(L)(G*1),L;K	S,S;Ak	a7;P	S,S;X	af;a3:K	Y,Y;AN	CL;AB	CL,F;X	a6;a4:A$255,E;a5:AB	AL,F;a6:A	F,E
A E,r0+24(FP)
M
a7:J	S,Y;Az	R10B;BH	R11B;AH	Y,S;O	R10B,Y;O	R11B,R;j	Y,R;K	S,S;Ar	aa;Ag$1,W;AS	a8;I	6(H),L;a8:I(L)(E*2),H;J	F,H;U	a9;I	1(S),L;X	ac;a9:A	R,E;X	a5;aa:A	R,E;X	a5;ab:Q$2,H;Q$2,F;ac:A	H,S;l(S)(G*1),S;A	F,W;l(W)(G*1),W;J	W,S;T	ad;AK	L;J	L,$1;AY	ab;A	R,E;X	a5;ad:j	W,S;r$15,S;AE$1,S;A	S,E;X	a5;ae:Q$2,S;af:I(S)(F*1),R;A	R,R;l(R)(G*1),R;K	R,R;T	ae;u$1,S;X	a7

TEXT ·Fn33086(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	80(H),L;A(L)(G*1),L;K	L,L;U	a0
A	H,l0+8(FP)
A	F,l1+12(FP)
A	L,H;B E,(d);A H,8a;A F,12a;N ·Fn32978(SB)
B	m+0(FP),E
J	40(E),$0;T	a2;B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),H
a0:I	84(H),L;A(L)(G*1),H;K	H,H;U	a1;B E,(d);A H,8a;A F,12a;N ·Fn32978(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
M
a2:
M

TEXT ·Fn33131(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25874376,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33134(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25874520,(F);Q$112,H;B E,(d);A H,8a;N ·gcasmFwdFn35874(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn33135(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25874520,(F);Q$112,H;B E,(d);A H,8a;N ·gcasmFwdFn35874(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33141(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25874956,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33142(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,48a;A$-4,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	48a,F;P	G,G;A$25874628,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25874656;Ac	a0;A	G,40a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:Q$40,L;A(L)(F*1),L;Q$4,L;A(L)(F*1),F;K	F,F;A$9844351,L;n	F,L;X	a5;a3:Q$31,L;X	a5;a4:A$9844351,L;a5:A	L,44a
B	m+0(FP),E
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn33146(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25875116,(F)(G*1);I	48(H),G;A(F)(G*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	40(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn33219(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	732(H),G;A(G)(E*1),G;Q$736,H;I	8(G),L;I	4(G),S;l(E)(S*1),S;v	S,W;A(H)(E*1),Y;A(L)(E*1),L;K	W,W;Au	a0;r$5,W;A	W,L;a0:J	L,Y;Ar	a1;A	Y,W;X	a2;a1:A	Y,W;A	L,Y;a2:K	W,W;Au	a3;A	Y,W;X	a4;a3:A	Y,W;P	Y,Y;a4:I	16(G),R;A(R)(E*1),R;Ag$1,S;AS	a5;I	6(G),R;a5:K	F,F;Ar	a6;z	F;X	ad;a6:U	a7;K	Y,Y;Ar	a7;Aq	F;X	a9;a7:A	Y,(E)(H*1)
M
a8:AK	F;A	L,W;a9:I(R)(W*2),G;I-2(G),G;A	G,G;l(G)(E*1),G;q$64512,G;I-1(W),L;J	G,$56320;T	aa;J	W,$2;Ac	aa;I(R)(W*2),G;I-4(G),G;A	G,G;l(G)(E*1),G;q$64512,G;J	G,$55296;T	aa;I-2(W),L;aa:J	F,$2;Au	ab;K	L,L;AY	a8;A	L,Y;X	a7;ab:A	L,Y;X	a7;ac:A	S,Y;ad:J	Y,L;Ak	ae;I(R)(Y*2),G;A	G,G;l(E)(G*1),G;X	af;ae:K	L,L;Ak	a7;I(R)(Y*2),G;A	G,G;l(E)(G*1),G;K	G,G;U	a7;af:q$64512,G;I	1(Y),S;J	G,$55296;T	ag;J	L,S;U	ag;I(R)(Y*2),G;I	2(G),G;A	G,G;l(G)(E*1),G;q$64512,G;J	G,$56320;T	ag;I	2(Y),S;ag:AK	F;J	F,$1;AY	ac;A	S,Y;X	a7

TEXT ·Fn33220(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	732(H),G;A(G)(E*1),G;Q$736,H;I	8(G),L;I	4(G),S;l(E)(S*1),S;v	S,W;A(H)(E*1),Y;A(L)(E*1),L;K	W,W;Au	a0;r$5,W;A	W,L;a0:J	L,Y;Ar	a1;A	Y,W;X	a2;a1:A	Y,W;A	L,Y;a2:K	W,W;Au	a3;A	Y,W;X	a4;a3:A	Y,W;P	Y,Y;a4:I	16(G),R;A(R)(E*1),R;Ag$1,S;AS	a5;I	6(G),R;a5:A	F,G;Aq	F;K	F,F;Ar	a6;I-1(G),F;Aq	F;X	ad;a6:U	a7;K	Y,Y;AY	a9;a7:A	Y,(E)(H*1)
M
a8:AK	G;A	L,W;a9:I(R)(W*2),F;I-2(F),F;A	F,F;l(F)(E*1),F;q$64512,F;I-1(W),L;J	F,$56320;T	aa;J	W,$2;Ac	aa;I(R)(W*2),F;I-4(F),F;A	F,F;l(F)(E*1),F;q$64512,F;J	F,$55296;T	aa;I-2(W),L;aa:J	G,$2;Au	ab;K	L,L;AY	a8;A	L,Y;X	a7;ab:A	L,Y;X	a7;ac:A	S,Y;ad:J	Y,L;Ak	ae;I(R)(Y*2),G;A	G,G;l(E)(G*1),G;X	af;ae:K	L,L;Ak	a7;I(R)(Y*2),G;A	G,G;l(E)(G*1),G;K	G,G;U	a7;af:q$64512,G;I	1(Y),S;J	G,$55296;T	ag;J	L,S;U	ag;I(R)(Y*2),G;I	2(G),G;A	G,G;l(G)(E*1),G;q$64512,G;J	G,$56320;T	ag;I	2(Y),S;ag:AK	F;J	F,$1;AY	ac;A	S,Y;X	a7

TEXT ·Fn33294(SB),$48-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),R;A	H,V;A(R)(V*1),V;Q$180,V;f	V,R;D(R),R;B	64(E),V;t	V,R;AR	a2;B	56(E),V;AC$4,R;B(V)(R*1),Z;B	8(V)(R*1),G;B	Ty22(SB),R;t	Z,R;T	a1
B	E,m+0(FP)
B(G),R;D	F,F;N	R
B	m+0(FP),R
J	40(R),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn33373(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	12(H),W;A(W)(G*1),W;I	92(W),Y;O(Y)(G*1),Y;K	Y,Y;T	a0;A$9844351,W;X	a2;a0:J	Y,$1;T	a1;Q$107,W;X	a2;a1:J	Y,$2;T	a7;I	116(W),Y;A(Y)(G*1),Y;Q$4,Y;A(Y)(G*1),Y;K	Y,Y;A$9844351,W;n	Y,W;a2:
A	H,l0+8(FP)
A	S,l2+16(FP)
I	4(L),Y;O(Y)(G*1),Y;K	Y,Y;U	a4;J	Y,$1;U	a3;J	Y,$2;T	a7;Q$28,L;A(L)(G*1),L;Q$4,L;A(L)(G*1),G;K	G,G;A$9844351,L;n	G,L;X	a5;a3:Q$19,L;X	a5;a4:A$9844351,L;a5:
B	E,m+0(FP)
A	W,H;A	L,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
A	l0+8(FP),H
I	60(H),G
B	m+0(FP),L
f	32(L),G;Q$20,H;K	E,E;AJ	DIB;O	DIB,S;P$1,S;w	DIB,(G);B	L,E
A	l2+16(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34404(SB)
B	m+0(FP),G
J	40(G),$0;U	a6
M
a6:
M
a7:N Hp14(SB);a8:AI	E,E;X	a8

TEXT ·Fn33375(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	12(H),G;A(G)(E*1),G;Q$124,G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);Q$-112,G;w	DL,(E)(F*1)
M

TEXT ·Fn33407(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;A(L)(G*1),L;I	8(H),W;A(W)(G*1),W;Q$16,W;O(G)(W*1),S;r$1,S;q$1,S;A	L,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn33043(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn33410(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25881312,(F);Q$32,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33412(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25881476,(F);Q$24,H;B E,(d);A H,8a;N ·Fn33949(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33415(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25881636,(F);Q$24,H;B E,(d);A H,8a;N ·Fn33831(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33417(SB),$56-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	8(H),W;A(W)(G*1),S;j	L,S;K	S,S;Ar	a0;I	4(H),W;A(W)(G*1),G;I(G)(L*1),H;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);a0:
M

TEXT ·Fn33464(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$127;AG	a0;B	32(E),F;B	·_consts+2768(SB),G;Q	H,G;O(F)(G*1),F;J	F,$255;A$38,G;AP	G,F;AB	CL,F;X	a1;a0:A$38,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn33473(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25883376,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33474(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	F,48a;A$2,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;B	48a,F;P	G,G;A$25882972,H;X	a1;a0:A	L,H;a1:A	H,L;O(L)(F*1),L;I(G)(G*8),S;I(G)(S*4),G;Q	L,G;I(H)(E*1),L;I	1(L),L;J	L,$25883006;Ac	a0;A	G,40a
A	l0+8(FP),L
I	16(L),S;O(S)(F*1),S;K	S,S;U	a4;J	S,$1;U	a3;J	S,$2;U	a2;N Hp14(SB);X	a6;a2:Q$40,L;A(L)(F*1),L;Q$4,L;A(L)(F*1),F;K	F,F;A$9844351,L;n	F,L;X	a5;a3:Q$31,L;X	a5;a4:A$9844351,L;a5:A	L,44a
B	m+0(FP),E
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	44a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a6:X	a6

TEXT ·Fn33476(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;A	H,S;A(S)(L*1),H;K	H,H;U	a1;A	H,W;A(W)(L*1),W;Q$4,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
B	S,24a;B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),L;B	24a,S;X	a1;a0:
M
a1:A$0,(L)(S*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn33523(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	320(H),L;A(G)(L*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
A	L,44a;B E,(d);A H,8a;N ·gcasmFwdFn33454(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),G
A	l1+12(FP),F
A	44a,L;a0:A	F,(G)(L*1)
M
a1:
M

TEXT ·Fn33531(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A$2,(F)(G*1);I	4(H),G;q$-2147483648,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn33542(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;A	H,F;A(F)(E*1),F;I	8(F),G;A(G)(E*1),G;Q$4,F;f	E,F;v(F),F;A	F,L;r$5,F;Q$8,H;K	L,L;At	G,F;A	F,(E)(H*1)
M

TEXT ·Fn33553(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$256,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn32116(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25884908,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn33575(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25885296,(F)(G*1);I	112(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn33576(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25885296,(F)(G*1);I	112(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn33594(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25885436,(F)(G*1);I	4(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn33595(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25885436,(F)(G*1);I	4(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn33607(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$840,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn33603(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn33616(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),R;I	676(H),V;A	H,Z;A(Z)(R*1),Z;Q$36,Z;f	R,Z;D(Z),Z;B	64(E),g;A(V)(R*1),R;t	g,Z;AR	a2;B	56(E),V;AC$4,Z;B(V)(Z*1),g;B	8(V)(Z*1),G;B	Ty15(SB),V;t	g,V;T	a1
B	E,m+0(FP)
B(G),V;A	W,Y;A	R,W;N	V
B	m+0(FP),R
J	40(R),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:B	g,E;B	V,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn33680(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	F,F;Ak	a0;P	F,F;X	a2;a0:I	4(H),L;A(G)(L*1),L;J	L,F;AY	a1;P	F,F;X	a2;a1:Q$12,H;A(H)(G*1),H;I(H)(F*4),F;A	F,F;A(F)(G*1),F;a2:K	F,F;T	a3;P	E,E
A E,r0+16(FP)
M
a3:A	F,F;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn33681(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$4,H;A(H)(G*1),H;K	F,F;Ak	a0;P	F,F;X	a2;a0:I	4(H),L;A(G)(L*1),L;J	L,F;AY	a1;P	F,F;X	a2;a1:Q$12,H;A(H)(G*1),H;I(H)(F*4),F;A	F,F;A(F)(G*1),F;a2:K	F,F;T	a3;P	E,E
A E,r0+16(FP)
M
a3:Q$68,F;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn33725(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25886740,(F)(G*1);I	8(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33726(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;J(G),$0;AY	a2
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
A$28249164,H;B E,(d);A H,8a;N ·gcasmFwdFn35368(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn33721(SB)
B	m+0(FP),E
J	40(E),$0;U	a1;a0:
M
a1:B	32(E),F;f	·_consts+2776(SB),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn37808(SB);a2:
M

TEXT ·Fn33733(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25886844,(F)(G*1);I	40(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn33734(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25886844,(F)(G*1);I	40(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33735(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$44,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a
A	l0+8(FP),G
Q$4,G;A	E,H;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn33732(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn33766(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	84(H),W;A(W)(G*1),W;J	W,$2147483647;U	ao;I	80(H),Y;A(Y)(G*1),Y;J	Y,W;Ar	a0;P	E,E;X	ap;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A	L,l3+20(FP)
I	76(H),Y;A	Y,68a;A(Y)(G*1),R;I	24(R),V;A(V)(G*1),V;K	V,V;U	ak;J	V,$1;T	a6;I	16(R),V;A(V)(G*1),V;A	V,60a;Q$4,R;A(G)(R*1),R;K	V,V;AY	a5;K$3,W;U	a1;P	H,H;X	a4;a1:D	W,Z;B	Z,g;BG$63,Z;A$2748779070,k;Af	k,g;B	g,k;BG$38,g;j	Z,g;AA$100,g,g;J	W,g;U	a2;A$12,H;X	a4;a2:BG$40,k;j	Z,k;AA$400,k,Z;J	W,Z;U	a3;P	H,H;X	a4;a3:A$12,H;a4:I(H)(R*1),L;I	25843488(L),L;A	L,L;f	L,G;AB(G),S;A	W,H;A	R,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn32143(SB);B 24a,E;A	60a,G;I(G)(G*2),L;I(G)(L*2),G;I	7(G),G;Aj	X0,X0;BA	G,X0;Aj	X1,X1;BC	E,X1;AV	X1,X0
B	m+0(FP),G
B	32(G),G;A$1,E;X	aa;a5:A	W,H;A	R,F;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn32143(SB);B 24a,E;A	60a,G;I(G)(G*2),L;I(G)(L*2),G;I-7(G),G;A	G,G;Aj	X0,X0;BC	G,X0;Aj	X1,X1;BC	E,X1;AV	X1,X0
B	m+0(FP),G
B	32(G),G;P	E,E;X	aa;a6:A	V,64a;I	4(R),Z;Q$8,R;A(G)(Z*1),Z;A(G)(R*1),G;J	V,$3;T	a9;J	Z,$1;T	a9;J	G,$29;T	a9;K$3,W;U	a7;A$28,G;X	a9;a7:D	W,G;B	G,R;BG$63,G;A$2748779070,g;Af	g,R;B	R,g;BG$38,R;j	G,R;AA$100,R,R;J	W,R;U	a8;A$29,G;X	a9;a8:BG$40,g;j	G,g;AA$400,g,R;J	W,R;A$29,G;A$28,R;n	R,G;a9:A	W,H;A	Z,F;A	G,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn32143(SB);B 24a,E;A	64a,G;J	G,$3;AJ	DL
B	m+0(FP),L
B	32(L),L;O	DL,G;Aj	X0,X0;BC	E,X0;A	G,E;B	L,G;aa:A	68a,F;A(G)(F*1),H;Q$12,H;A(H)(G*1),H;AU	X0,X0;T	ab;JPC	ac;ab:P	L,L;X	af;ac:s	·gcf64_c1e0000000000000(SB),X1;AU	X0,X1;Ac	ad;A$-2147483648,L;X	af;ad:s	·gcf64_41e0000000000000(SB),X1;AU	X1,X0;Ac	ae;A$2147483647,L;X	af;ae:CVTTSD2SL	X0,L;af:J	L,$-5;Au	ag;I	5(L),S;A	S,S;B	S,W;AC$32,S;IMUL3Q	$613566757,W,W;f	W,S;RCRQ$1,S;AT$34,S;X	ah;ag:I	6(L),W;Aq	W;A	W,S;B	S,W;AC$32,W;IMUL3Q	$613566757,S,S;f	W,S;RCRQ$1,S;AT$34,S;BK	S;ah:A	S,W;Aq	S;I(W)(S*8),S;I(S)(L*1),W;I(L)(S*1),L;I	5(L),L;J	W,$-5;A$7,S;n	L,S;j	S,H;K	E,E;A$7,L;A$-7,S;n	S,L;U	ai;K	H,H;Az	DIB;O	DIB,S;X	aj;ai:K	H,H;BH	R8B;O	R8B,S;aj:K	S,S;A$0,S;n	L,S;Q	S,H;Aj	X1,X1;BA	H,X1;AV	X1,X0;X	al;ak:I	4(R),L;A(G)(L*1),F;I	8(R),L;A(G)(L*1),S;A	W,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn32143(SB);B 24a,E
B	m+0(FP),G
B	32(G),G;Aj	X0,X0;BC	E,X0;A	68a,F;al:A(G)(F*1),H;Q$20,H;A(H)(G*1),H
A	l3+20(FP),L
A	L,L;s	·gcf64_4194997000000000(SB),X1;AW	X1,X0;Aj	X1,X1;BA	H,X1;AV	X1,X0;s	X0,(G)(L*1);A(G)(F*1),H;Q$28,H;A(G)(H*1),H;J	H,$2;U	am
A	l1+12(FP),H
Aj	X1,X1;BA	H,X1;Ay	X1,X0;s	X0,(G)(L*1);am:A(G)(F*1),F;Q$28,F;A(G)(F*1),F;K	F,F;U	an;A$1,E;X	ap;an:s(G)(L*1),X0
A	l2+16(FP),F
Aj	X1,X1;BA	F,X1;Ay	X1,X0;s	X0,(G)(L*1);A$1,E;X	ap;ao:P	E,E;ap:
A E,r0+24(FP)
M

TEXT ·Fn33772(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,F;s(G)(F*1),X0;A	S,F;s(G)(F*1),X1;AU	X0,X1;AR	a0;A$-1,F;X	a1;a0:AU	X1,X0;AN	DL;SETPS	CL;AE	F,G;O	DL,F;a1:A	F,E
A E,r0+24(FP)
M

TEXT ·Fn33784(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;B$0,(F)(G*1);I	16(H),G;B$0,(F)(G*1);A	H,G;A$25887940,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn33790(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;I	16(H),S;A(S)(L*1),H;K	H,H;U	a1;A	H,W;A(W)(L*1),W;Q$4,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,28a;B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),L
A	l1+12(FP),F
A	28a,S;X	a1;a0:
M
a1:A	F,(L)(S*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn33791(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;I	20(H),S;A(S)(L*1),H;K	H,H;U	a1;A	H,W;A(W)(L*1),W;Q$4,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,28a;B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),L
A	l1+12(FP),F
A	28a,S;X	a1;a0:
M
a1:A	F,(L)(S*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn33792(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;J(G),$0;Ar	a0;Aj	X0,X0;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn31681(SB);s 16a,X0
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
s X0,r0+16(FP)
M
a2:Aj	X0,X0
s X0,r0+16(FP)
M

TEXT ·Fn33797(SB),$32-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	H,H;U	a0;B	32(E),W;A	L,Y;A(W)(Y*1),Y;K	Y,Y;AY	a0;A	H,Y;A(W)(Y*1),Y;Q$92,Y;f	Y,W;D(W),W;B	64(E),Y;t	Y,W;AR	a3;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty23(SB),W;t	R,W;T	a2
B	E,m+0(FP)
B(G),W;N	W
B	m+0(FP),W
J	40(W),$0;T	a1;a0:
M
a1:
M
a2:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn33810(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25888124,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33811(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+2784(SB),F;A(F),H;A	H,52a;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;A	52a,L;K	L,L;T	a0;P	S,S;X	a3;a0:K	E,E;AY	a1;P	S,S;X	a3;a1:A	E,44a;B	G,56a;Q$-32,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	44a,F;B	56a,G;A	52a,L;A	L,H;P	S,S;a2:A	L,W;O(W)(G*1),W;I(S)(S*8),Y;I(S)(Y*4),S;Q	W,S;I(L)(E*1),L;I	1(L),L;I(H)(F*1),W;J	L,W;Ac	a2
B	m+0(FP),F
a3:A	S,40a
A	l0+8(FP),L
I	16(L),W;O(W)(G*1),W;K	W,W;U	a6;J	W,$1;U	a5;J	W,$2;U	a4;N Hp14(SB);X	a8;a4:Q$40,L;A(L)(G*1),L;Q$4,L;A(L)(G*1),G;K	G,G;A$9844351,L;n	G,L;X	a7;a5:Q$31,L;X	a7;a6:A$9844351,L;a7:A	L,48a;B	F,E;A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;A	48a,H;A	E,F
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35783(SB);D 16a,E;A	40a,F;I(F)(F*8),G;I(F)(G*4),F;Q	F,E
A E,r0+16(FP)
M
a8:X	a8

TEXT ·Fn33831(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25888292,(F);Q$400,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33034(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn33872(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
I	256(H),F;f	32(E),F;A(F),F;J	H,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
A	l0+8(FP),H
a0:A	H,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn33875(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;J(G),$0;Ar	a0;A$-1,E;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn33061(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn33892(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	24(H),G;A$0,(F)(G*1);I	16(H),G;B$0,(F)(G*1);I	8(H),G;B$0,(F)(G*1);A	H,G;B$0,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn33896(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	24(H),F;A$-1,(E)(F*1);I	16(H),F;B$-1,(E)(F*1);I	8(H),F;B$-1,(E)(F*1);A	H,F;B$-1,(E)(F*1)
M

TEXT ·Fn33918(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25889192,(F);Q$12,H;B E,(d);A H,8a;N ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn33920(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	360(H),G;A$0,(E)(G*1);I	16(H),G;A$0,(E)(G*1);I	364(H),G;A(E)(G*1),G;K	G,G;U	a0;I	132(G),L;A$0,(E)(L*1);Q$8,G;l(E)(G*1),L;A	L,S;q$30,L;K$1,S;A$2,S;n	S,L;Ad	L,(E)(G*1);a0:I	376(H),G;Q$380,H;Q	F,F;Q(E)(G*1),F;A	F,(E)(H*1)
M

TEXT ·Fn33929(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25889552,(F);Q$408,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33034(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn33949(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25889740,(F);Q$404,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33034(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn33951(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	360(H),G;A$0,(E)(G*1);I	16(H),G;A$0,(E)(G*1);I	364(H),G;A(E)(G*1),G;K	G,G;U	a0;I	132(G),L;A$0,(E)(L*1);Q$8,G;l(E)(G*1),L;A	L,S;q$30,L;K$1,S;A$2,S;n	S,L;Ad	L,(E)(G*1);a0:I	392(H),G;A	F,(E)(G*1);I	380(H),G;A	F,(E)(G*1);I	388(H),F;A$0,(E)(F*1)
M

TEXT ·Fn33999(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A$25890396,(F)(G*1);A	H,G;A$25890348,(F)(G*1);Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn34000(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25890396,(F)(G*1);I-4(H),G;A	G,44a;A	G,G;A$25890348,(F)(G*1);Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	44a,E
A E,r0+16(FP)
M

TEXT ·Fn34001(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A$25890396,(F)(G*1);A	H,G;A$25890348,(F)(G*1);Q$8,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn3405(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;I	24(H),G;B$0,(F)(G*1);I	8(H),G;B$0,(F)(G*1);B E,(d);A H,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn34103(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn34166(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;I	76(E),G
A	l2+16(FP),H
A	H,(F)(G*1);A	E,G;A$25891808,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn34104(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34168(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;A	E,G;A$25891808,(F)(G*1)
A	l1+12(FP),G
Q$76,G;A(F)(G*1),G;I	76(E),H;A	G,(F)(H*1)
A E,r0+16(FP)
M

TEXT ·Fn34107(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$80,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn34104(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25891952,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34109(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$80,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn34104(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25892096,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34111(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$80,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·Fn34104(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25892240,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34114(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$76,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34168(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	32(G),F;A	E,G;A$25892384,(F)(G*1);A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34118(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25892536,(F);Q$76,H;B E,(d);A H,8a;N ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34167(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34119(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25892536,(F);Q$76,H;B E,(d);A H,8a;N ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34167(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34143(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$220,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34140(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34153(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25893512,(F)(G*1);I	76(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34167(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34154(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25893512,(F)(G*1);I	76(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34167(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34162(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25894216,(F)(G*1);I	76(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$80,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34167(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34169(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;I	68(H),S;A(S)(L*1),H;K	H,H;U	a1;A	H,W;A(W)(L*1),W;Q$4,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty4(SB),L;t	Y,L;T	a2
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,28a;B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),L
A	l1+12(FP),F
A	28a,S;X	a1;a0:
M
a1:A	F,(L)(S*1)
M
a2:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn34180(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;A	G,60a;Q$-80,G;A	G,80(E);A	F,S;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn34179(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn34191(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a2;B	32(E),G;A	F,F;A(G)(F*1),F;K	F,F;AY	a0;I	32(H),F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn34193(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a0;B	32(E),G;A	F,F;A(G)(F*1),F;K	F,F;AY	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	28(H),F;A$0,(G)(F*1);B E,(d);N ·gcasmFwdFn34189(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F
A	l0+8(FP),G
Q$32,G;A	E,(F)(G*1);a0:
M
a1:
M

TEXT ·Fn34260(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34259(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$92,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn34291(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),F;I	24(H),G;J	F,G;U	a0
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn34294(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,F;A(E)(F*1),G;K	G,G;AY	a0;I	20(H),G;A(E)(G*1),G;K	G,G;Ar	a0;A	G,(E)(F*1);a0:
M

TEXT ·Fn34314(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25895944,(F);Q$4,H;B E,(d);A H,8a;N ·gcasmFwdFn35874(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34317(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,G;f	32(E),G;J(G),$0;Ar	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
Q$4,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35886(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn34329(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25896260,(F)(G*1);I	56(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35230(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$60,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34551(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34330(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25896260,(F)(G*1);I	56(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35230(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
Q$60,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34551(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34352(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(F),H;A(G)(H*1),H;I	8(S),L;Q$4,S;A(S)(G*1),E;Q$4,F;A(F)(G*1),F;j(G)(L*1),H;A	E,G;j	F,G;J	F,E;AP	H,G;A	G,E
A E,r0+24(FP)
M

TEXT ·Fn34372(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$3;AG	a0;B	32(E),G;B	·_consts+2792(SB),L;I(L)(F*2),F;A	F,F;l(G)(F*1),F;Q	H,F;A	F,F;A(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn34406(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$36,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34402(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34413(SB),$80-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$9844351,F;P	S,S;A	S,L;A	L,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn34401(SB);D 32a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),F
A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn34390(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34417(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25897764,(F)(G*1);I	108(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34418(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25897764,(F)(G*1);I	108(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34433(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,F;A(E)(F*1),F;K	F,F;AY	a0;I	108(H),F;A(E)(F*1),F;I	116(H),G;K	F,F;A$9844351,H;n	F,H;A	H,(E)(G*1);a0:
M

TEXT ·Fn34437(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
B	32(E),F;I	8(H),G;O(F)(G*1),G;K	G,G;U	a0
A	H,l0+8(FP)
A	H,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn34440(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;K	H,H;U	a2
B	E,m+0(FP)
I	8(H),G;O(F)(G*1),G;K	G,G;U	a0;A	H,36a;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn34441(SB),$40-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+2800(SB),G;A$0,(F)(G*1);B	·_consts+2808(SB),G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:A$1,E
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn34530(SB),$96-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B	32(E),G;I	4(H),V;A(G)(V*1),V;I	8(H),Z;f	Z,G;AB(G),G;A	V,H;A	L,Y;A	W,R;A	G,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn34569(SB);D 40a,E
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn34592(SB),$0-20
C
B m+0(FP),E
s l0+8(FP),X0
B	X0,F;BTRQ$63,F;B$9218868437227405312,G;t	G,F;Aa	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn34595(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I(H)(F*1),G;A	S,L;f	32(E),L;A	G,(L);K	F,F;BH	CL;O	CL,E;J	H,G;Az	CL;O	CL,F;P	F,E
A E,r0+24(FP)
M

TEXT ·Fn34596(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	S,G;f	32(E),G;D	F,F;D	H,H;Af	H,F;AF-2147483648(F),H;A	F,(G);B$-4294967296,F;t	F,H;AZ	CL;O	CL,E
A E,r0+24(FP)
M

TEXT ·Fn34622(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25984444,(F)(G*1);I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;U	a0
M
a0:
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn34631(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	4(H),G;A(G)(E*1),G;Q$12,H;A(H)(E*1),H;AD	F,H;I(G)(H*4),F;I(F)(S*4),F;A	F,F;BS(E)(F*1),X0
BS X0,r0+24(FP)
M

TEXT ·Fn34642(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	4(H),G;f	32(E),G;A(G),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35425(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:K	E,E;AN	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn34660(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
A$304,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;A	E,44a;A	E,H;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34656(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a0;A	E,H
A	l0+8(FP),F
B	G,E;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn34657(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn34680(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	224(H),G;A(G)(F*1),G;Q$16,G;A(G)(F*1),G;Q$236,H;A(H)(F*1),H;I(G)(H*4),G;A	G,H;A(H)(F*1),H;I(G)(H*4),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn34682(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A$0,(G)(F*1);Q$224,H;A(H)(G*1),H;K	H,H;U	a0;A	H,H;A(H)(G*1),H;I	8(H),L;A(L)(G*1),L;A	L,(G)(F*1);X	a1;a0:P	H,H;a1:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn34687(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	28(H),F;B$0,(E)(F*1);I	24(H),F;A$-1,(E)(F*1);I	36(H),F;B$0,(E)(F*1);I	8(H),F;A$0,(E)(F*1)
M

TEXT ·Fn34689(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;I	536(H),G;Ad	S,(E)(G*1);I	24(H),G;A	F,(E)(G*1);I	20(H),G;A$0,(E)(G*1);I	16(H),G;A	F,(E)(G*1);I	8(H),F;B$0,(E)(F*1)
M

TEXT ·Fn34719(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25987240,(F)(G*1);I	8(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn34720(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25987240,(F)(G*1);I	8(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$16,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn34722(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,$65535;T	a0;B	32(E),F;I	80(H),G;A(F)(G*1),H;A$0,(F)(G*1);X	a1;a0:P	H,H;a1:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn34723(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	8(H),G;f	32(E),G;A(G),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn35250(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;I	68(E),G;A(F)(G*1),E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn34736(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	8(H),W;A$0,(G)(W*1);A	H,W;A$25987336,(G)(W*1);I	4(S),W;O(G)(W*1),W;K	W,W;U	a2;J	W,$1;U	a1;J	W,$2;U	a0;N Hp14(SB);X	a5;a0:I	28(S),W;A(W)(G*1),W;Q$4,W;A(W)(G*1),G;K	G,G;A$9844351,W;n	G,W;A	W,G;X	a3;a1:I	19(S),G;X	a3;a2:A$9844351,G;a3:
B	E,m+0(FP)
A	F,H;A	G,F;A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn35658(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a4;P	E,E
A E,r0+24(FP)
M
a4:B	32(G),F
A	l0+8(FP),G
I	4(G),H;A	E,(F)(H*1);A	G,E
A E,r0+24(FP)
M
a5:X	a5

TEXT ·Fn34740(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	H,G;f	32(E),G;A$25987476,(G);Q$4,H;B E,(d);A H,8a;A F,12a;N ·Fn35514(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn34743(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	12(H),W;A(G)(W*1),W;I	8(H),Y;f	Y,G;v(G),L;A	L,G;r$5,G;I	4(H),Y;K	L,L;At	W,G;A	F,H;A	Y,F;P	S,S;A	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35560(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn34775(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	80(H),W;A(G)(W*1),W;I	76(H),Y;f	Y,G;v(G),L;A	L,G;r$5,G;I	72(H),Y;K	L,L;At	W,G;A	F,H;A	Y,F;P	S,S;A	G,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35560(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn34783(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	68(H),L;A	F,(G)(L*1);I	8(H),F;Ad$2,(G)(F*1);I	4(H),F;A$26254004,(G)(F*1);A	H,F;A$25987932,(G)(F*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn34792(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25988016,(F);j$-128,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$92,H;B E,(d);A H,8a;N ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34755(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34798(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25988120,(F);Q$116,H;B E,(d);A H,8a;N ·gcasmFwdFn35874(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34799(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25988120,(F);Q$116,H;B E,(d);A H,8a;N ·gcasmFwdFn35874(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn35751(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn3480(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	112(H),L;A	L,52a;A(L)(G*1),H;D	F,F;B	F,56a;B E,(d);A H,8a;B F,16a;N ·gcasmFwdFn35793(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	52a,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35792(SB);B 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:B	56a,F;t	E,F;AJ	CL;O	CL,E
A E,r0+16(FP)
M

TEXT ·Fn34813(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	68(H),G;A$0,(F)(G*1);I	8(H),G;Ad$2,(F)(G*1);I	4(H),G;A$26254004,(F)(G*1);A	H,G;I	76(H),L;Ad$2,(F)(L*1);I	72(H),L;A$26254004,(F)(L*1);A$25988368,(F)(G*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn34814(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A$25988368,(F);Q$72,H;B E,(d);A H,8a;N ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34784(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M

TEXT ·Fn34826(SB),$32-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),L;I	12(H),S;A(S)(L*1),S;K	S,S;T	a0;I	8(H),S;A(S)(L*1),S;K	S,S;T	a0;A	H,S;A(L)(S*1),S;Q$4,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn34840(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A$152,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;B	32(F),F;X	a3;a0:A	E,60a;A	E,H
A	l2+16(FP),S
B	F,E
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn35481(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:B	32(G),F;A	60a,E;a3:B	·_consts+2816(SB),G
A	l0+8(FP),H
I(G)(H*4),G;A	G,G;A	E,(F)(G*1)
M

TEXT ·Fn34841(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A	F,(G)(L*1);K	F,F;T	a0;I	4(H),F;A$0,(G)(F*1);A	H,E
A E,r0+16(FP)
M
a0:
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),F
I	4(F),G
B	m+0(FP),L
f	32(L),G;A	E,(G);A	F,E
A E,r0+16(FP)
M

TEXT ·Fn34843(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A	F,(G)(L*1);K	F,F;T	a0;I	4(H),E;A$0,(G)(E*1)
M
a0:
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),F
Q$4,F
B	m+0(FP),G
f	32(G),F;A	E,(F)
M

TEXT ·Fn34847(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$25989008,(F)(G*1);I	4(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn34902(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;J(G),$0;AY	a0
B	E,m+0(FP)
P	F,F;A$22634,S;A	H,L;A$26019936,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35848(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn34930(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$12;AG	a0;B	32(E),F;B	·_consts+2824(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn34934(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$1114112;AS	a0;r$4,H;a0:B	32(E),G;J	H,$128;Ac	a8;B	·_consts+2832(SB),L;O(L)(G*1),L;K	L,L;A$65535,S;A$4095,W;n	W,S;J	H,S;AG	a1;B	·_consts+2840(SB),F;A	H,L;r$5,H;q$134217726,H;Q(G)(F*1),H;A	H,F;l(F)(G*1),F;q$63,L;I(L)(F*1),H;X	a8;a1:J	H,$1114111;AG	a7;B	·_consts+2848(SB),S;A(G)(S*1),S;J	S,H;AY	a2;B	·_consts+2856(SB),F;A(G)(F*1),H;Q$-2,H;X	a8;a2:B	·_consts+2840(SB),S;A(G)(S*1),S;K	L,L;U	a3;A$128,E;X	a4;a3:A$2040,E;a4:A	H,L;r$13,H;q$524286,H;Q	S,H;Q	E,H;A	H,H;l(H)(G*1),H;A	L,W;r$8,L;q$62,L;Q	S,L;I(L)(H*2),H;A	H,H;f	G,H;v(H),H;K	H,H;Au	a5;l	H,F;A	W,H;r$3,W;q$62,W;I(W)(S*1),L;I(L)(F*2),F;A	F,F;l(F)(G*1),F;X	a6;a5:A	W,L;r$4,W;q$31,W;q$32767,H;I(S)(H*2),H;r$2,W;q$6,W;A	L,S;r$3,L;A	L,Y;q$48,L;Q	L,H;Q	W,H;A	H,L;l(L)(G*1),F;q$14,Y;I(Y)(H*1),H;I	2(H),H;A	H,H;l(H)(G*1),H;I	2(Y),L;D	L,L;A	F,E;B	L,F;y	F,E;q$196608,E;AE	H,E;A	S,H;A	E,F;a6:q$15,H;Q	F,H;X	a8;a7:B	·_consts+2856(SB),F;A(G)(F*1),H;AK	H;a8:B	·_consts+2864(SB),F;B	·_consts+2872(SB),L;O(L)(G*1),L;A(F)(G*1),F;K	L,L;T	a9;I(F)(H*2),F;A	F,F;l(F)(G*1),F;X	ac;a9:J	L,$1;T	aa;I(F)(H*4),H;A	H,H;A(G)(H*1),F;X	ac;aa:J	L,$2;T	ab;Q	H,F;A	F,F;O(G)(F*1),F;X	ac;ab:A$-1,F;ac:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn34936(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;J(G),$0;AY	a0
B	E,m+0(FP)
P	F,F;A$22637,S;A	H,L;A$26053168,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35848(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn34975(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(G)(F*1),G;I	4(H),L;A(L)(F*1),E;K	G,G;T	a0;P	E,E;X	a3;a0:
A	H,l0+8(FP)
B	F,32a;A	G,28a;A	E,24a;Q$-32,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	24a,F;K	F,F;Ar	a1;B	32a,H;A	28a,G;A	G,L;P	S,S;X	a4;a1:P	E,E;a2:B	32a,F
A	l0+8(FP),H
a3:I	8(H),G;I	12(H),L;Q$16,H;P(F)(G*1),E;P(F)(L*1),E;P(F)(H*1),E
A E,r0+16(FP)
M
a4:A	G,W;l(H)(W*1),W;I(S)(S*8),Y;I(S)(Y*4),S;Q	W,S;I(G)(E*2),G;I	2(G),G;I(L)(F*2),W;J	W,G;AG	a4;A	S,E;X	a2

TEXT ·Fn35099(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;J	F,$1;AY	a0;I	48(H),G;A$0,(E)(G*1);J	F,$1;U	a1;a0:I	52(H),F;A$1,(E)(F*1);a1:
M

TEXT ·Fn35101(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I	28(H),F;f	32(E),F;A(F),F;q$15,F;J	F,$1;A$9405563,G;A$9420891,H;AP	H,G;K	F,F;A$9383275,E;n	G,E
A E,r0+16(FP)
M

TEXT ·Fn35119(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I	52(H),F;f	32(E),F;A(F),F;q$-268435456,F;J	F,$268435456;A$9374018,E;A$9420875,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn35142(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),L;K	L,L;U	a2;I	34(H),S;O(F)(S*1),S;K	S,S;T	a0
B	E,m+0(FP)
A	G,36a;A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	36a,G;a0:A$0,(F)(G*1);X	a2;a1:
M
a2:
M

TEXT ·Fn35225(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn35230(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn35227(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	16(H),F;B$0,(E)(F*1);I	8(H),F;B$0,(E)(F*1);A	H,F;B$0,(E)(F*1);I	24(H),F;A$-1,(E)(F*1)
M

TEXT ·Fn35231(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a3;a0:B	32(E),F;I	4(H),G;A(F)(G*1),G;K	G,G;T	a1;P	F,F;X	a3;a1:A	G,H;I	8(G),L;O(F)(L*1),L;l(F)(H*1),F;K	L,L;U	a2;A	F,H;y$8,H;q$65280,F;r$8,F;AE	H,F;a2:l	F,F;Q	G,F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn35264(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),G;K	G,G;U	a0;P	E,E;X	a2;a0:P	E,E
A E,r0+16(FP)
M
a1:Q$2,E;a2:I(E)(G*1),L;A	L,L;l(F)(L*1),L;K	L,L;T	a1;B	F,32a;A	G,28a;u$1,E;A	E,24a;Q$-32,E;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	24a,F;K	F,F;Ar	a3;A	28a,G;B	32a,H;A	G,L;P	S,S;X	a5;a3:P	E,E;a4:
A E,r0+16(FP)
M
a5:A	G,W;l(H)(W*1),W;I(S)(S*8),Y;I(S)(Y*4),S;Q	W,S;I(G)(E*2),G;I	2(G),G;I(L)(F*2),W;J	W,G;AG	a5;A	S,E;X	a4

TEXT ·Fn35265(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),H;K	H,H;U	a1
B	E,m+0(FP)
A	H,44a;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;K	E,E;Ar	a0;A	E,40a;Q$-32,E
B	m+0(FP),F
B	32(F),F;B	F,48a;A$32,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E;A	40a,F;A	44a,G;B	48a,L;A	G,H;P	S,S;X	a3;a0:P	E,E;X	a2;a1:P	E,E
A E,r0+16(FP)
M
a2:
A E,r0+16(FP)
M
a3:A	G,W;O(L)(W*1),W;I(S)(S*8),Y;I(S)(Y*4),S;Q	W,S;I(G)(E*1),G;I	1(G),G;I(H)(F*1),W;J	G,W;Ac	a3;A	S,E;X	a2

TEXT ·Fn35270(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
B	32(E),F;A	H,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn35281(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;I	16(H),L;A(L)(F*1),L;J	L,G;AY	a0;I	20(H),G;A(G)(F*1),F;K	F,F;AN	CL;O	CL,F;X	a1;a0:A$1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn35291(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),F;K	F,F;Ar	a0;A$-1,F;X	a2;a0:I	4(H),F;A(F)(G*1),F;K	F,F;T	a1;A$-1,F;X	a2;a1:Q$12,F;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn35293(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,F;A(E)(F*1),F;K	F,F;AY	a0;I	4(H),F;A(F)(E*1),F;K	F,F;U	a0;I	4(F),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:
M

TEXT ·Fn35324(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A	G,36a;A(F)(G*1),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn35353(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
Q$48,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn35361(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),L;I-16(L),S;A	S,80(E);Q$-12,L;A	F,(G)(L*1);A	S,L;A	H,(G)(L*1);A$9593396,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·Fn15039(SB)
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn35411(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$64,H;B E,(d);A H,8a;N ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G;K	E,E;U	a2;A	E,44a
A	l1+12(FP),L
A	L,L;A(G)(L*1),G;A	E,H;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;N ·Fn35514(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),G;A	44a,E;a2:
A	l0+8(FP),F
A	F,F;A	E,(G)(F*1)
M

TEXT ·Fn35424(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;A(G)(F*1),G;J	G,$1;U	a0;P	F,F;X	a2;a0:I	44(H),G;A(F)(G*1),G;K	G,G;T	a1;A$1,F;X	a2;a1:Q$4,G;A(G)(F*1),F;K	F,F;AJ	CL;O	CL,F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn35459(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;I	12(H),W;B$0,(G)(W*1);I	8(H),W;A	S,(G)(W*1);I	4(H),S;A	L,(G)(S*1);A	H,L;A	F,(G)(L*1);A	H,E
A E,r0+24(FP)
M

TEXT ·Fn35462(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	12(H),G;A(G)(E*1),G;A	F,L;A	G,(E)(L*1);I	16(H),G;A(G)(E*1),G;I	8(F),L;A	G,(E)(L*1);I	4(H),G;A(G)(E*1),G;Q$4,G;A(G)(E*1),G;Q$4,F;A	G,(E)(F*1)
M

TEXT ·Fn35463(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,G;A(G)(E*1),G;I	12(H),L;A	G,(E)(L*1);I	4(H),G;A(G)(E*1),G;I	4(F),L;A(L)(E*1),L;Q$4,G;A	L,(E)(G*1);Q$8,F;A(F)(E*1),F;I	16(H),G;A	F,(E)(G*1)
M

TEXT ·Fn35506(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	6(H),L;Ad	F,(G)(L*1);I	4(H),F;Ad$34,(G)(F*1);A	H,F;A$26254004,(G)(F*1);A	H,E
A E,r0+16(FP)
M

TEXT ·Fn35514(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),L;Ad$2,(G)(L*1);A	H,L;A$26254004,(G)(L*1);P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn35515(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn35531(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	8(H),W;A(G)(W*1),W;I	4(H),Y;f	Y,G;v(G),S;A	S,G;r$5,G;K	S,S;At	W,G;A	G,S;A	H,L;A$22913,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35778(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn35578(SB),$80-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;O(L)(G*1),L;K	L,L;U	a3;J	L,$1;U	a2;J	L,$2;U	a0;N Hp14(SB);X	a8;a0:Q$28,F;A(F)(G*1),F;I	8(F),L;A(L)(G*1),L;K	L,L;T	a4;Q$4,F;A(F)(G*1),F;K	F,F;T	a1;A$9844351,F;a1:A	F,L;O(L)(G*1),G;J	G,$64;A$9844351,G;AP	G,F;X	a5;a2:I	19(F),L;X	a4;a3:A$9844351,L;a4:A	L,F;a5:
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·Fn35748(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a6
A	l0+8(FP),H
P	S,S;A	S,L;A$22933,W;A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn35574(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a7;a6:
M
a7:
M
a8:X	a8

TEXT ·Fn35579(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(F),L;O(L)(G*1),L;K	L,L;U	a3;J	L,$1;U	a2;J	L,$2;U	a0;N Hp14(SB);X	a8;a0:Q$28,F;A(F)(G*1),F;I	8(F),L;A(L)(G*1),L;K	L,L;T	a4;Q$4,F;A(F)(G*1),F;K	F,F;T	a1;A$9844351,F;a1:A	F,L;O(L)(G*1),G;J	G,$64;A$9844351,G;AP	G,F;X	a5;a2:I	19(F),L;X	a4;a3:A$9844351,L;a4:A	L,F;a5:
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·Fn35748(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a6
A	l0+8(FP),H
P	S,S;A	S,L;A$22934,W;A	E,G;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn35574(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a7;a6:P	E,E
A E,r0+16(FP)
M
a7:
A E,r0+16(FP)
M
a8:X	a8

TEXT ·Fn35593(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	4(H),W;O(G)(W*1),Y;AF(G)(W*1),R;Ag$0,Y;AS	a0;Ad$2,(G)(W*1);a0:
B	E,m+0(FP)
I	8(H),W;A(G)(W*1),G;v(R),S;A	S,W;r$5,W;K	S,S;At	G,W;A	W,S;A	F,L;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35557(SB)
B	m+0(FP),G
J	40(G),$0;U	a1
M
a1:
M

TEXT ·Fn35616(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I-4096(F),G;J	G,$21;AG	a0;B	32(E),G;B	·_consts+2880(SB),H;I(H)(F*4),F;I-16384(F),F;A	F,F;A(G)(F*1),F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn35627(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	80(E),H;I-16(H),L;A	L,80(E);I-4(H),L;A$0,(G)(L*1);J	H,$4;T	a0;A$-1,L;X	aa;a0:I-4(H),L;A	L,L;A(G)(L*1),S;K	S,S;Ar	a1;A$-1,L;X	aa;a1:J	F,$1114112;Ac	a2;A$1,(G)(L*1);A$-1,L;X	aa;a2:J	F,$55295;AG	a3;A	F,L;r$4,F;q$268435454,F;Q$26129888,F;X	a7;a3:J	F,$56320;AS	a4;A$640,L;X	a5;a4:P	L,L;a5:J	F,$65535;AG	a6;A	F,S;r$4,F;q$268435454,F;I(L)(F*1),F;I	26129888(F),F;A	S,L;X	a7;a6:A	F,L;r$10,F;q$4194302,F;B	·_consts+2888(SB),S;Q	F,S;l(S)(G*1),S;A	L,W;r$4,L;q$126,L;I(L)(S*2),F;I	26129888(F),F;A	W,L;a7:A	F,F;l(F)(G*1),F;q$31,L;Q	L,L;I(L)(F*8),F;B	·_consts+2896(SB),L;Q	L,F;l(F)(G*1),F;B	·_consts+2904(SB),L;I(L)(F*4),F;A	F,F;A(G)(F*1),F;A	F,L;q$4095,F;q$1023,L;J	F,$1024;Ac	aa;J	F,$2048;AS	a8;P	L,L;X	aa;a8:J	F,$3072;AS	a9;A$1,L;X	aa;a9:B	·_consts+2912(SB),F;I(F)(L*2),F;A	F,F;l(F)(G*1),L;aa:A	H,80(E);A	L,E
A E,r0+24(FP)
M

TEXT ·Fn35648(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	88(H),G;A(F)(G*1),G;r$28,G;B	·_consts+2920(SB),H;Q	H,G;f	G,F;AB(F),E
A E,r0+16(FP)
M

TEXT ·Fn35688(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),H;A	H,36a;Q$112,H;B E,(d);A H,8a;N ·gcasmFwdFn35641(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	36a,H;B E,(d);A H,8a;N ·gcasmFwdFn35641(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	36a,H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn35693(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
B	G,32a;B E,(d);A H,8a;N ·gcasmFwdFn35230(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;B	32a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn35729(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	S,L;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn35873(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:B	32(G),F;A	E,G;A$26273432,(F)(G*1)
A E,r0+24(FP)
M

TEXT ·Fn35736(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	8(F),G;A(E)(G*1),G;Q$4,F;f	E,F;v(F),F;A	F,L;r$5,F;Q$112,H;K	L,L;At	G,F;A	F,(E)(H*1)
M

TEXT ·Fn35748(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0;B	32(E),F;X	a1;a0:
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn34392(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	bt;B	32(F),F;A	E,H;a1:A	H,G;O(F)(G*1),G;K	G,G;U	bs;J	G,$122;T	a2;A$1,E;X	br;a2:J	G,$101;T	a7;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$76;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$76;T	a3;Q$3,H;O(F)(H*1),G;X	a4;a3:A	L,G;a4:O	DL,F;K	F,F;T	a5;A$4,E;X	br;a5:J	F,$45;T	a6;A$4,E;X	br;a6:J	F,$95;T	bq;A$4,E;X	br;a7:AB	DL,L;J	L,$97;Au	aw;I-97(G),L;J	L,$7;AY	ah;J	G,$97;T	ac;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$90;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$69;T	a8;Q$3,H;O(F)(H*1),G;X	a9;a8:A	L,G;a9:O	DL,F;K	F,F;T	aa;A$2,E;X	br;aa:J	F,$45;T	ab;A$2,E;X	br;ab:J	F,$95;T	bq;A$2,E;X	br;ac:J	G,$104;T	bq;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$89;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$69;T	ad;Q$3,H;O(F)(H*1),G;X	ae;ad:A	L,G;ae:O	DL,F;K	F,F;T	af;A$6,E;X	br;af:J	F,$45;T	ag;A$6,E;X	br;ag:J	F,$95;T	bq;A$6,E;X	br;ah:J	G,$108;T	am;I	1(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$73;U	ai;Q$2,H;X	aj;ai:I	2(H),L;O(F)(L*1),G;Q$3,H;A	G,L;aj:q$223,L;J	L,$84;T	bq;A	H,G;O(G)(F*1),F;K	F,F;T	ak;A$3,E;X	br;ak:J	F,$45;T	al;A$3,E;X	br;al:J	F,$95;T	bq;A$3,E;X	br;am:J	G,$110;T	ar;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$76;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$68;T	an;Q$3,H;O(F)(H*1),G;X	ao;an:A	L,G;ao:O	DL,F;K	F,F;T	ap;A$5,E;X	br;ap:J	F,$45;T	aq;A$5,E;X	br;aq:J	F,$95;T	bq;A$5,E;X	br;ar:J	G,$116;T	bq;I	1(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$85;U	as;Q$2,H;X	at;as:I	2(H),L;O(F)(L*1),G;Q$3,H;A	G,L;at:q$223,L;J	L,$82;T	bq;A	H,G;O(G)(F*1),F;K	F,F;T	au;A$2,E;X	br;au:J	F,$45;T	av;A$2,E;X	br;av:J	F,$95;T	bq;A$2,E;X	br;aw:I-65(G),L;J	L,$7;AY	bb;J	G,$65;T	b1;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$90;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$69;T	ax;Q$3,H;O(F)(H*1),G;X	ay;ax:A	L,G;ay:O	DL,F;K	F,F;T	az;A$2,E;X	br;az:J	F,$45;T	b0;A$2,E;X	br;b0:J	F,$95;T	bq;A$2,E;X	br;b1:J	G,$69;T	b6;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$76;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$76;T	b2;Q$3,H;O(F)(H*1),G;X	b3;b2:A	L,G;b3:O	DL,F;K	F,F;T	b4;A$4,E;X	br;b4:J	F,$45;T	b5;A$4,E;X	br;b5:J	F,$95;T	bq;A$4,E;X	br;b6:J	G,$72;T	bq;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$89;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$69;T	b7;Q$3,H;O(F)(H*1),G;X	b8;b7:A	L,G;b8:O	DL,F;K	F,F;T	b9;A$6,E;X	br;b9:J	F,$45;T	ba;A$6,E;X	br;ba:J	F,$95;T	bq;A$6,E;X	br;bb:J	G,$76;T	bg;I	1(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$73;U	bc;Q$2,H;X	bd;bc:I	2(H),L;O(F)(L*1),G;Q$3,H;A	G,L;bd:q$223,L;J	L,$84;T	bq;A	H,G;O(G)(F*1),F;K	F,F;T	be;A$3,E;X	br;be:J	F,$45;T	bf;A$3,E;X	br;bf:J	F,$95;T	bq;A$3,E;X	br;bg:J	G,$78;T	bl;I	1(H),G;O(F)(G*1),G;q$223,G;J	G,$76;T	bq;I	2(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$68;T	bh;Q$3,H;O(F)(H*1),G;X	bi;bh:A	L,G;bi:O	DL,F;K	F,F;T	bj;A$5,E;X	br;bj:J	F,$45;T	bk;A$5,E;X	br;bk:J	F,$95;T	bq;A$5,E;X	br;bl:J	G,$84;T	bq;I	1(H),G;O(F)(G*1),G;A	G,L;q$223,G;J	G,$85;U	bm;Q$2,H;X	bn;bm:I	2(H),L;O(F)(L*1),G;Q$3,H;A	G,L;bn:q$223,L;J	L,$82;T	bq;A	H,G;O(G)(F*1),F;K	F,F;T	bo;A$2,E;X	br;bo:J	F,$45;T	bp;A$2,E;X	br;bp:J	F,$95;T	bq;A$2,E;X	br;bq:A$1,E;br:
A E,r0+16(FP)
M
bs:A$1,E
A E,r0+16(FP)
M
bt:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn35766(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;P	E,E;X	a1;a0:Q$2,E;a1:I(E)(H*1),G;A	G,G;l(F)(G*1),G;K	G,G;T	a0;u$1,E
A E,r0+16(FP)
M

TEXT ·Fn35773(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;P	G,G;X	a1;a0:Q$2,G;a1:I(G)(F*1),L;A	L,L;l(E)(L*1),L;I(G)(H*1),S;A	S,S;Ad	L,(E)(S*1);K	L,L;T	a0
M

TEXT ·Fn35776(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	S,S;Ar	a0;Q	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);a0:
M

TEXT ·Fn35779(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I-97(H),F;l	F,F;I-32(H),G;J	F,$26;BI	G,H;l	H,E
A E,r0+16(FP)
M

TEXT ·Fn35797(SB),$56-40
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B l2+24(FP),S
D l3+32(FP),L
D l4+36(FP),W
B	32(E),R;I	52(H),V;A(R)(V*1),V;Q$28,V;f	V,R;D(R),R;B	64(E),V;t	V,R;AR	a2;B	56(E),V;AC$4,R;B(V)(R*1),Z;B	8(V)(R*1),G;B	Ty24(SB),R;t	Z,R;T	a1
B	E,m+0(FP)
B(G),R;A	W,Y;A$10,W;N	R
B	m+0(FP),R
J	40(R),$0;U	a0
M
a0:
M
a1:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a2:N	Tbnd(SB);AI	E,E

TEXT ·Fn35811(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	64(H),G;A(G)(F*1),G;I	20(G),L;I	8(G),S;Q$40,H;A(H)(F*1),H;Q	H,G;Q(F)(S*1),G;Q$96,G;A	G,G;O(F)(G*1),G;Q(F)(L*1),G;D	G,E
B E,r0+16(FP)
M

TEXT ·Fn35812(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;Q$64,H;A(G)(H*1),H;I	20(H),L;j(G)(L*1),F;I(F)(H*1),F;I	132(F),F;A	F,F;O(G)(F*1),E;I	8(H),F;j(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn35813(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;O(F)(G*1),G;Ag$5,G;AS	a0
B	E,m+0(FP)
I	60(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E;A	36a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn35815(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	60(H),G;A(G)(F*1),G;I	8(G),H;A(H)(F*1),H;Q$4,G;f	G,F;v(F),F;A	F,G;r$5,F;K	G,G;At	H,F;D	F,E
B E,r0+16(FP)
M

TEXT ·Fn35896(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$26276456,(F)(G*1);I	16(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn35899(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	S,S;Au	a0;B	32(E),E;I	4(H),G;A(E)(G*1),G;J	G,S;Ar	a0;I	16(H),G;A(E)(G*1),G;I(G)(S*4),G;A	G,G;A	F,(E)(G*1);a0:
M

TEXT ·Fn35905(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A$26276508,(F)(G*1);I	16(H),G;A	G,36a;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(F),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
M

TEXT ·Fn35907(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
c	AL,(E);K	S,S;Au	a0;B	32(E),E;I	4(H),G;A(E)(G*1),G;J	G,S;Ar	a0;I	16(H),G;A(E)(G*1),G;I(G)(S*8),G;A	G,G;B	F,(E)(G*1);a0:
M

TEXT ·Fn35964(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),G;Q$4,G;l(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn36072(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;T	a0;B	32(F),F
A	l0+8(FP),G
Q$4,G;A$-10,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn35991(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:B	32(E),G;A	F,H;B	G,F;a2:A	H,G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn35987(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn36019(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A$1,(F)(G*1);I	40(H),G;A$0,(F)(G*1);I	28(H),G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn36020(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	40(H),G;A$0,(F)(G*1);I	20(H),G;A$0,(F)(G*1);I	28(H),G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn36031(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
K	S,S;U	a0;A	F,H;A$55,F;A	S,L;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn16434(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a3;B	G,E;a0:B E,(d);N ·gcasmFwdFn17914(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn16451(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:AK	E
A E,r0+24(FP)
M
a3:A$-1,E
A E,r0+24(FP)
M

TEXT ·Fn36077(SB),$32-12
C
B m+0(FP),E
B	32(E),L;f	·_consts+2928(SB),L;A(L),L;K	L,L;U	a1;B	64(E),S;D	L,L;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty18(SB),H;t	W,H;T	a2
B	E,m+0(FP)
B(G),F;N	F
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+8(FP)
M
a0:
A E,r0+8(FP)
M
a1:A$28252984,E
A E,r0+8(FP)
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn36086(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E;X	a1;a0:
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;T	a1
B	m+0(FP),E
B E,(d);N ·Fn36077(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),F;A	E,G;A$2,(F)(G*1);P	E,E;a1:
A E,r0+16(FP)
M
a2:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn36088(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E;X	a5;a0:
B	E,m+0(FP)
A	H,l0+8(FP)
B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;T	a1
B	m+0(FP),G
X	a4;a1:
B	m+0(FP),G
B	32(G),L;I-4(E),W;A	W,W;O(L)(W*1),L;K$3,L;T	a2;K	E,E;X	a4;a2:
A	l0+8(FP),S
K	S,S;T	a3;K	E,E;X	a4;a3:A	E,52a;A	E,H;P	F,F;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,G;K	G,G;A	G,E
B	m+0(FP),G
a4:T	a5;B	G,E;B E,(d);N ·Fn36077(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),F;A	E,G;A$2,(F)(G*1);P	E,E;a5:
A E,r0+16(FP)
M
a6:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn36091(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	4(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn36123(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,F;f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
A	l1+12(FP),F
I	20(F),G
B	m+0(FP),E
f	32(E),G;A(G),H;K	H,H;U	a0;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
a0:
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);A$2,E
A E,r0+24(FP)
M

TEXT ·Fn36133(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	F,F;U	a0
A	H,l0+8(FP)
B	32(E),G;A	F,F;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l1+12(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);A$2,E
A E,r0+24(FP)
M

TEXT ·Fn36139(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$56,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	a1;I-4(E),L;A	L,L;O(G)(L*1),L;K$3,L;T	a0;K	E,E;X	a1;a0:A	E,52a;B	G,56a;A	E,H;A$56,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,E;K	E,E;B	56a,G;a1:U	a2;I	16(E),F;A$0,(G)(F*1);I	12(E),F
A	l0+8(FP),H
A	H,(G)(F*1);A	E,F;A$7,(G)(F*1);a2:
A E,r0+16(FP)
M

TEXT ·Fn36140(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$56,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	a1;I-4(E),L;A	L,L;O(G)(L*1),L;K$3,L;T	a0;K	E,E;X	a1;a0:A	E,52a;B	G,56a;A	E,H;A$56,S;B	F,E;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,E;K	E,E;B	56a,G;a1:U	a2;I	16(E),F;A$0,(G)(F*1);I	12(E),F
A	l0+8(FP),H
A	H,(G)(F*1);A	E,F;A$8,(G)(F*1);a2:
A E,r0+16(FP)
M

TEXT ·Fn36147(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	20(S),H;AA$92,F,F;Q(G)(H*1),F;Q$-92,F;A	F,F;AE$1,(G)(F*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn36222(SB),$48-12
C
B m+0(FP),E
c	AL,(E);A$20,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;U	a0
B	m+0(FP),F
B	32(F),F;I	16(E),G;A$0,(F)(G*1);I	8(E),G;B$0,(F)(G*1);A	E,G;B$0,(F)(G*1);a0:
A E,r0+8(FP)
M

TEXT ·Fn36226(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	28(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn36234(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	32(H),G;A(G)(F*1),G;Q$40,H;A(H)(F*1),H;Q$56,H;A(F)(H*1),L;J	L,G;AS	a0;A	G,(F)(H*1);a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn36241(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	56(H),L;f	32(E),L;D(L),L;B	64(E),W;t	W,L;AR	a6;B	56(E),W;AC$4,L;B(L)(W*1),Y;B	8(L)(W*1),G;B	Ty10(SB),L;t	Y,L;T	a5
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,l2+16(FP)
B(G),L;A	F,H;A	S,F;N	L
B	m+0(FP),L
J	40(L),$0;T	a0
A	l2+16(FP),S
J	E,S;AS	a2;B	32(L),S
A	l0+8(FP),W
A	W,W;f	W,S;D(S),S;B	64(L),W;t	W,S;AR	a4;B	56(L),W;AC$4,S;B(S)(W*1),Y;B	8(S)(W*1),G;B	Ty6(SB),H;t	Y,H;T	a3;A	E,28a;B(G),F;A	E,H;B	L,E;N	F
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A	28a,F;Q	F,E;a2:
A E,r0+24(FP)
M
a3:B	Y,E;B	Ty1(SB),F;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a6:N	Tbnd(SB);AI	E,E

TEXT ·Fn36242(SB),$32-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);J	S,F;AR	a0;B	32(E),L;I	56(H),W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a3;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty10(SB),H;t	Y,H;T	a2
B	E,m+0(FP)
B(G),L;AK	S;A	F,H;A	S,F;N	L
B	m+0(FP),L
J	40(L),$0;U	a1;P	E,E
A E,r0+24(FP)
M
a0:P	E,E;a1:
A E,r0+24(FP)
M
a2:B	Y,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn36250(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	F,H;AR	a0;B	32(E),F;A	H,G;O(F)(G*1),F;J	F,$10;T	a0;A$1,E;X	a1;a0:P	E,E;a1:
A E,r0+16(FP)
M

TEXT ·Fn36251(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;A	F,F;A(G)(F*1),H;O(G)(H*1),H;B	·_consts+2936(SB),S;Q	S,H;O(G)(H*1),H;A	L,L;w	BL,(G)(L*1);z(G)(F*1);A$1,E
A E,r0+24(FP)
M

TEXT ·Fn36255(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);J	S,F;AR	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	S,l2+16(FP)
B	32(E),L;X	a2;a0:J	S,F;AJ	CL;O	CL,E
A E,r0+24(FP)
M
a1:B	32(F),W;B	F,E
A	l0+8(FP),H
A	L,F;B	W,L;a2:A	H,W;f	W,L;D(L),L;B	64(E),W;t	W,L;AR	a5;B	56(E),W;AC$4,L;B(W)(L*1),Y;B	8(W)(L*1),G;B	Ty6(SB),L;t	Y,L;T	a4;A	F,28a;B(G),L;A	F,H;N	L
B	m+0(FP),F
J	40(F),$0;T	a3;A	28a,L;Q	E,L
A	l2+16(FP),S
J	S,L;AG	a1;A	L,F;X	a0;a3:P	E,E
A E,r0+24(FP)
M
a4:B	Y,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a5:N	Tbnd(SB);AI	E,E

TEXT ·Fn36264(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,24a;A	F,E;A$3,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),F
I(F)(E*4),F;A	F,F;B	24a,G;A(G)(F*1),F;I(E)(E*2),G
A	l1+12(FP),L
j	G,L;y$3,L;I-16(L),G;Aq	G;D	G,G;A	F,E;B	G,F;r	F,E;O	AL,E
A E,r0+16(FP)
M

TEXT ·Fn36265(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$-500;Ac	a0;B	32(E),F;B	·_consts+2944(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8984311,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36285(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$127;AG	a0;B	32(E),G;B	·_consts+2952(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36297(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I	1(H),G;J	F,G;AR	a0;B	32(E),F;A	G,G;O(G)(F*1),G;J	G,$10;T	a0;A	H,G;O(G)(F*1),F;K	F,F;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn36299(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$1114111;A$4,E;A$-400,F;BB	F,E;J	H,$65535;A$2,F;BF	F,E
A E,r0+16(FP)
M

TEXT ·Fn36307(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);I	1(H),G;J	F,G;AR	a0;B	32(E),F;A	H,H;O(H)(F*1),H;J	H,$10;T	a0;A	G,G;O(G)(F*1),F;K	F,F;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn36317(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	3(H),G;O(G)(F*1),E;I	2(H),G;O(G)(F*1),G;A	H,L;O(L)(F*1),L;z	H;O(H)(F*1),F;q$127,L;y$16,L;y$8,F;AE	F,L;AE	G,L;y$8,L;AE	L,E
A E,r0+16(FP)
M

TEXT ·Fn36318(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,F;f	32(E),F;A	H,G;An$16,H;P	G,H;q$-16711936,H;r$8,H;An$24,G;P	G,H;A	H,(F);A$4,E
A E,r0+16(FP)
M

TEXT ·Fn36324(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;A	H,G;O(G)(F*1),E;I	1(H),G;O(G)(F*1),G;I	3(H),L;O(L)(F*1),L;Q$2,H;O(H)(F*1),F;q$127,L;y$16,L;y$8,F;AE	F,L;AE	G,L;y$8,L;AE	L,E
A E,r0+16(FP)
M

TEXT ·Fn36354(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+2960(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36358(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+2968(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36362(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+2976(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36366(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+2984(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36370(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+2992(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36371(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3000(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36375(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3008(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36376(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3016(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36380(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3024(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36384(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3032(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36385(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3040(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36389(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3048(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36393(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3056(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36397(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3064(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36401(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3072(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn3641(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);N ·gcasmFwdFn13255(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;K	E,E;T	a0
A	l1+12(FP),G
Q$8,G;A$1,(F)(G*1);A$-1,E
A E,r0+16(FP)
M
a0:
A	l1+12(FP),G
A	G,H;A	E,(F)(H*1);Q$8,G;A$775,(F)(G*1);P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn36430(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$255;AG	a0;B	32(E),G;B	·_consts+3080(SB),L;I(L)(H*2),H;A	H,H;l(G)(H*1),G;D	F,F;r	F,G;q$1,G;X	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn36434(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
I	500(H),G;f	32(E),G;J(G),$23344;T	a3;K	F,F;T	a0;P	F,F;X	a1;a0:A	S,G;AE	F,S;A	F,F;A	G,G;Af	G,F;J	S,$65536;Ac	a1;B	F,G;AT$32,G;K	G,G;A$-1,G;n	G,F;a1:A	F,60a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;U	a2
B	m+0(FP),G
B	32(G),L;I-4(E),W;A	W,W;O(W)(L*1),L;K$3,L;U	a2;A	60a,S;K	S,S;U	a2;A	E,52a;A	E,H;P	F,F;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,E;a2:
A E,r0+24(FP)
M
a3:AD	S,F;A	F,48a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;U	a4
B	m+0(FP),G
B	32(G),L;I-4(E),W;A	W,W;O(W)(L*1),L;K$3,L;U	a4;A	48a,S;K	S,S;U	a4;A	E,56a;A	E,H;P	F,F;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	56a,E;a4:
A E,r0+24(FP)
M

TEXT ·Fn36472(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	540(H),G;A(G)(F*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:Q$20,G;A(G)(F*1),E
A E,r0+16(FP)
M
a1:A$38,E
A E,r0+16(FP)
M

TEXT ·Fn36473(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	540(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$24,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36474(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	144(H),G;A(G)(F*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:Q$20,G;A(G)(F*1),E
A E,r0+16(FP)
M
a1:A$38,E
A E,r0+16(FP)
M

TEXT ·Fn36482(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);Q$16540,H;Q$16540,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
Q$16,G;l(G)(F*1),E
A	l1+12(FP),G
Q$16,G;l(G)(F*1),F;j	F,E;a0:
A E,r0+16(FP)
M

TEXT ·Fn36489(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	6(H),G;f	32(E),G;l(G),E;AE	E,F;l	F,H;J	E,H;U	a0;Ad	F,(G);a0:
M

TEXT ·Fn36494(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	28(H),G;z(E)(G*1);A	F,H;w$-128,(E)(H*1);l(E)(G*1),G;Q$12,F;A	G,H;y$8,G;r$8,H;AE	H,G;l	G,G;A	G,(E)(F*1)
M

TEXT ·Fn36496(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(F)(G*1),H;J	H,$-1;U	a0
B	E,m+0(FP)
A	G,44a;B E,(d);A H,8a;N ·gcasmFwdFn14042(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;A	44a,G;A$-1,(F)(G*1);a0:
M

TEXT ·Fn3651(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;B	·_consts+368(SB),G;B$0,(F)(G*1);B	·_consts+376(SB),G;A$0,(F)(G*1);B	·_consts+384(SB),G;B$0,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn3653(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	16(H),F;B$0,(E)(F*1);I	8(H),F;A$0,(E)(F*1);A	H,F;B$2199023255552,G;B	G,(E)(F*1);I	24(H),F;B$0,(E)(F*1)
M

TEXT ·Fn36534(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;A	G,60a;Q$-1024,G;A	G,80(E);A$1024,S;A	F,L;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn36535(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn36551(SB),$160-52
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B l5+32(FP),Y
D l6+40(FP),R
A	R,80a;B$0,88a;A$0,96a;A	W,R;B	Y,V;A	S,W;A	L,Y;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;B V,40a;A 80a,Z;A Z,48a;B 88a,Z;B Z,56a;A 96a,Z;A Z,64a;N ·gcasmFwdFn36552(SB);D 72a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+48(FP)
M
a0:
A E,r0+48(FP)
M

TEXT ·Fn36553(SB),$160-52
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B l5+32(FP),Y
D l6+40(FP),R
A	R,80a;B$0,88a;A$2,96a;A	W,R;B	Y,V;A	S,W;A	L,Y;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;B V,40a;A 80a,Z;A Z,48a;B 88a,Z;B Z,56a;A 96a,Z;A Z,64a;N ·gcasmFwdFn36552(SB);D 72a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+48(FP)
M
a0:
A E,r0+48(FP)
M

TEXT ·Fn36554(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$48;AR	a0;A$8527166,E
A E,r0+16(FP)
M
a0:B	32(E),F;B	·_consts+3088(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn36577(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),S;A	S,48a;Q$-16,S;A	S,52a;A	S,80(E);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn36575(SB);A	52a,G;A	G,G
B	m+0(FP),L
f	32(L),G;A(G),E;A	48a,G;A	G,80(L)
A E,r0+24(FP)
M

TEXT ·Fn36583(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	8(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn36592(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	G,G;X	a2;a0:B	32(E),G;A	H,L;A(G)(L*1),L;J	L,$3;U	a1;P	G,G;X	a2;a1:I	12(H),L;A(G)(L*1),H;A$9205723,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;AJ	DL;O	DL,G;a2:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn3660(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+376(SB),E;A(G)(E*1),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn36602(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn36603(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;K	E,E;U	a2;B	32(F),G;I	256(E),L;A(G)(L*1),G;J	G,$1;U	a2;A	E,44a;A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn36595(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A	44a,E;a2:
A E,r0+16(FP)
M

TEXT ·Fn36620(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	256(H),G;A(F)(G*1),G;J	G,$1;T	a1;P	F,F;X	a2;a1:I	628(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36622(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	672(H),G;A(G)(F*1),G;J	G,$-1;T	a0;Q$332,H;A(H)(F*1),G;a0:A	G,E
A E,r0+16(FP)
M
a1:A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn36623(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	256(H),G;A(F)(G*1),G;K	G,G;U	a1;P	F,F;X	a2;a1:I	728(H),G;A(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36629(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),F
K	F,F;T	a0
B	m+0(FP),G
P	L,L;X	a8;a0:J	E,$-1;T	a1;I	140(F),G;A	G,L
B	m+0(FP),G
X	a8;a1:
B	m+0(FP),G
B	32(G),L;I	1(E),S;I	152(F),W;A(W)(L*1),Y;J	Y,S;Ac	a2;j	E,Y;I-1(Y),S;A	S,(L)(W*1);I	148(F),S;A(S)(L*1),W;I(W)(E*1),Y;I	1(Y),Y;A	Y,(L)(S*1);I	144(F),S;A(S)(L*1),L;Q	W,L;X	a8;a2:A	E,44a;A	W,52a;J	S,$1024;Ac	a6;J	S,$-9;AR	a3;P	L,L;X	a8;a3:I	9(E),H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;T	a4
B	m+0(FP),G
P	L,L;X	a8;a4:
B	m+0(FP),G
B	32(G),L
A	l0+8(FP),S
I	156(S),W;A(W)(L*1),Y;A	44a,R;I(Y)(R*1),Y;I	9(Y),Y;A	Y,(L)(W*1);Q$144,S;A(S)(L*1),W;I	8(E),Y;K	W,W;T	a5;A	52a,W;A$0,(L)(W*1);A	E,(L)(S*1);A	E,S;A$0,(L)(S*1);A	Y,L;X	a8;a5:A	W,S;A(S)(L*1),W;A	E,R;A	W,(L)(R*1);A	E,(L)(S*1);A	Y,L;X	a8;a6:B	G,E;A$2048,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;T	a7
B	m+0(FP),G
P	L,L;X	a8;a7:
B	m+0(FP),G
B	32(G),L
A	l0+8(FP),S
I	144(S),W;A(W)(L*1),Y;A	E,(L)(W*1);A	E,W;A	Y,(L)(W*1);I	156(S),W;Q$2048,(L)(W*1);A	44a,W;I-2043(W),Y;Aq	Y;A	52a,R;A	Y,(L)(R*1);Q$148,S;Q$5,W;A	W,(L)(S*1);I	4(E),L;a8:K	L,L;U	a9;A	L,48a;B	G,E;A	L,H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37985(SB);D 16a,E;A	48a,L;a9:A	L,E
A E,r0+16(FP)
M

TEXT ·Fn3664(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-24(H),F;A	F,G;f	32(E),G;J(G),$0;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn3669(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn3666(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn35911(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn36664(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$9844351,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	128(H),G;A(F)(G*1),F;K	F,F;A$9844351,E;n	F,E
A E,r0+16(FP)
M

TEXT ·Fn36677(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	256(H),G;A(F)(G*1),G;J	G,$1;T	a1;P	F,F;X	a2;a1:I	275(H),G;O(F)(G*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36678(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E;X	a2;a0:B	32(E),F;I	256(H),G;A(F)(G*1),F;J	F,$1;T	a1;A$-1,E;X	a2;a1:
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn36714(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn367(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$17;AG	a0;B	32(E),F;B	·_consts+16(SB),G;I(G)(H*4),G;A	G,G;A(F)(G*1),F;X	a1;a0:A$8984268,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36707(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	220(H),L;A(G)(L*1),L;K	L,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
I	792(H),L;A(G)(L*1),F;I	800(H),L;Q(G)(L*1),F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn36734(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),G
A	l1+12(FP),F
A	l0+8(FP),H
a0:I	800(H),E;A	F,(G)(E*1)
M
a1:
M

TEXT ·Fn36725(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn36633(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
I	260(H),L;A$2,(G)(L*1);A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn36594(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:B	32(G),E
A	l0+8(FP),F
Q$256,F;A$1,(E)(F*1)
M

TEXT ·Fn36740(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;A	H,G;A(F)(G*1),F;J	F,$26626304;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn36754(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	869(F),L;w$1,(G)(L*1);K	H,H;T	a0;P	H,H;X	a3;a0:A	H,L;A(G)(L*1),L;K	L,L;U	a1;P	H,H;X	a3;a1:Q$1784,H;A(H)(G*1),H;K	H,H;T	a2;P	H,H;X	a3;a2:A	H,H;A(G)(H*1),H;A(H)(G*1),H;a3:K	H,H;U	a4;Q$870,F;w$1,(G)(F*1);a4:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn36775(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$41;AR	a0;A$9844351,E
A E,r0+16(FP)
M
a0:B	32(E),F;B	·_consts+3096(SB),G;I(G)(H*8),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
M

TEXT ·Fn36789(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(G)(H*1),H;A	F,L;A(L)(G*1),L;J	L,H;AG	a0;Q$4,F;A(F)(G*1),F;J	F,H;Aa	CL;O	CL,F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn36802(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;O(F),F;J	F,$127;A$1,G;A$-1,H;AP	H,G;J	F,$32;BI	H,G;K	F,F;A$0,E;n	G,E
A E,r0+16(FP)
M

TEXT ·Fn36811(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;AB(F),F;A	F,G;q$254,F;K	G,G;A$2,E;A$1,G;Al	G,E;J	F,$142;A$3,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn36829(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;AB(F),F;I	95(F),G;O	DL,G;J	G,$63;A$2,E;A$1,G;BI	G,E;K	F,F;Al	G,E
A E,r0+16(FP)
M

TEXT ·Fn36841(SB),$32-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);J	H,$41;AG	a0;B	32(E),L;AA$28,H,S;B	·_consts+3104(SB),W;Q	W,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty6(SB),H;t	W,H;T	a2
B	E,m+0(FP)
B(G),L;A	F,H;N	L
B	m+0(FP),F
J	40(F),$0;U	a1;P	E,E
A E,r0+16(FP)
M
a0:A$1,E;a1:
A E,r0+16(FP)
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn36849(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	12(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
P	F,F;A$16,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a0:
M
a1:
M

TEXT ·Fn36855(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn18694(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
P	F,F;A$16,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a0:
M
a1:
M

TEXT ·Fn369(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	60(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	G,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn37002(SB),$48-36
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
D l3+28(FP),L
c	AL,(E);B$4294967296,W;t	F,W;AS	a0;B	32(E),W;f	·_consts+3112(SB),W;D(W),W;B	64(E),Y;t	Y,W;AR	a4;B	56(E),Y;AC$4,W;B(Y)(W*1),R;B	8(Y)(W*1),G;B	Ty20(SB),W;t	R,W;T	a3;B(G),W;As$-8;N	W;As$8
B	m+0(FP),W
J	40(W),$0;T	a1
A E,r0+32(FP)
M
a0:B E,(d);N ·gcasmFwdFn37036(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;N Hp14(SB);X	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:X	a2;a3:B	R,E;B	W,H;B	Ty1(SB),F;N	Tsig(SB);a4:N	Tbnd(SB);AI	E,E

TEXT ·Fn37007(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),R;f	·_consts+3120(SB),R;D(R),R;B	64(E),V;t	V,R;AR	a1;B	56(E),V;AC$4,R;B(V)(R*1),Z;B	8(V)(R*1),G;B	Ty25(SB),R;t	Z,R;T	a0;B(G),R;P	W,W;A	L,Y;A	S,L;A$40,S;N	R
M
a0:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a1:N	Tbnd(SB);AI	E,E

TEXT ·Fn37015(SB),$56-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B l2+16(FP),S
D l3+24(FP),L
D l4+28(FP),W
B	32(E),R;f	·_consts+3128(SB),R;D(R),R;B	64(E),V;t	V,R;AR	a1;B	56(E),V;AC$4,R;B(V)(R*1),Z;B	8(V)(R*1),G;B	Ty26(SB),R;t	Z,R;T	a0;B(G),R;A	W,Y;P	W,W;N	R
M
a0:B	Z,E;B	R,H;B	Ty1(SB),F;N	Tsig(SB);a1:N	Tbnd(SB);AI	E,E

TEXT ·Fn37020(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	G,48a;P	F,F;A$200,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB)
A	l0+8(FP),G
I	228(G),L;A	L,L;B	48a,W;Ad$7936,(W)(L*1);Q$224,G;A	G,G;A$0,(W)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn37046(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),L;K	L,L;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	G,32a;A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G
A	l0+8(FP),H
a0:B$0,(F)(G*1);I	8(H),G;A	G,G;A$0,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn37068(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),G;f	·_consts+3136(SB),G;J(G),$0;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37067(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn37102(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+896(SB),F;A$0,(E)(F*1);B	·_consts+904(SB),F;K	H,H;A$23486,G;n	H,G;A	G,(E)(F*1)
M

TEXT ·Fn37118(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:B	32(E),G;A	F,H;B	G,F;a2:A	H,G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn37119(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn37132(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:B	32(E),G;A	F,H;B	G,F;a2:A	H,G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn37119(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn37144(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:B	32(E),G;A	F,H;B	G,F;a2:A	H,G;A(F)(G*1),F;A	F,36a;B E,(d);A H,8a;N ·gcasmFwdFn37145(SB)
B	m+0(FP),E
J	40(E),$0;T	a3;A	36a,F;K	F,F;T	a1;X	a0;a3:
M

TEXT ·Fn37174(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	F,F;X	a2;a0:B	32(E),F;I	12(H),G;A(G)(F*1),G;K	G,G;T	a1;P	F,F;X	a2;a1:Q$100,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37180(SB),$48-8
C
B m+0(FP),E
B	32(E),F;f	·_consts+3144(SB),F;J(F),$0;T	a0
B	E,m+0(FP)
A$4,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;f	·_consts+3144(SB),F;A	E,(F);a0:
M

TEXT ·Fn37235(SB),$72-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
K	L,L;A$9767671,L;A$9769113,G;n	G,L;P	F,F;A	F,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn37099(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn37353(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a1;B	32(E),F;I	1(H),G;O(F)(G*1),G;J	G,$1;T	a0
B	E,m+0(FP)
A	H,l0+8(FP)
I	4(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn37354(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;O(F)(G*1),G;J	G,$1;T	a0;I	16(H),G;B(F)(G*1),G;Q$8,H;B(F)(H*1),F;t	F,G;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37360(SB),$0-24
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;O(F)(G*1),G;J	G,$1;T	a0;I	8(H),G;B(F)(G*1),G;Q$16,H;Am(F)(H*1),G;X	a1;a0:P	G,G;a1:B	G,E
B E,r0+16(FP)
M

TEXT ·Fn37370(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
B	32(E),G;I	8(H),L;B(G)(L*1),L;t	L,F;AS	a0;A	H,F;w$0,(G)(F*1);A$-1,E
A E,r0+24(FP)
M
a0:I	16(H),L;B	F,(G)(L*1);A	H,F;w$1,(G)(F*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn37392(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn37524(SB)
B	m+0(FP),E
J	40(E),$0;T	a2;B	32(E),F
A	l0+8(FP),G
A	G,L;A(L)(F*1),H;K	H,H;U	a0;A	H,36a;B E,(d);A H,8a;N ·gcasmFwdFn37382(SB)
B	m+0(FP),E
A	36a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),G
a0:Q$4,G;A(G)(F*1),H;K	H,H;U	a1;A	H,32a;B E,(d);A H,8a;N ·gcasmFwdFn37382(SB)
B	m+0(FP),E
A	32a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M
a2:
M

TEXT ·Fn374(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
A$1,H;A$104,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	E,52a;A	E,H
A	l0+8(FP),F
A$104,S;B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);A	52a,E
A E,r0+16(FP)
M

TEXT ·Fn37404(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
B	32(E),F;X	a2;a0:
M
a1:
B	m+0(FP),E
B	32(E),G;A	F,H;B	G,F;a2:A	H,32a;A	H,G;A(F)(G*1),G;A	G,36a;I	12(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	32a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);A	36a,F;K	F,F;T	a1;X	a0

TEXT ·Fn37422(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37439(SB);B 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;AO	E,E;Au	a2;B	32(G),W
A	l0+8(FP),H
I	28(H),Y;A(W)(Y*1),L;B	E,F
A	l2+16(FP),S
B	G,E;B E,(d);A H,8a;B F,16a;A S,24a;A L,28a;N ·gcasmFwdFn37424(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn37426(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;A$-1,E
A E,r0+16(FP)
M
a0:B	32(E),F;I	12(H),G;A(F)(G*1),G;A(G)(F*1),G;Q$24,G;A(G)(F*1),E;r$6,E;q$1,E
A E,r0+16(FP)
M

TEXT ·Fn37430(SB),$64-36
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
D l3+28(FP),L
B	32(E),G;I	48(H),W;B(G)(W*1),W;t	W,F;AG	a0;A$18,F;X	a4;a0:I	64(H),W;A	S,Y;q$8,Y;A(W)(G*1),W;K	Y,Y;T	a1;B	F,R;y$4,F;I(W)(F*1),V;I	4(V),V;A	V,V;A(V)(G*1),V;K	V,V;T	a5;X	a2;a1:B	F,R;a2:y$4,R;I(W)(R*1),V;A	V,V;A(V)(G*1),V;K	V,V;T	a3;A$18,F;X	a4;a3:K	Y,Y;T	a5;I(W)(R*1),W;I	12(W),W;A	W,W;O(G)(W*1),W;Ag$0,W;AS	a5;A$23,F;a4:
B	E,m+0(FP)
A	L,l3+28(FP)
Q$8,H;K	L,L;n	L,H;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37398(SB)
B	m+0(FP),E
B	32(E),G
A	l3+28(FP),L
A	l2+24(FP),S
P	V,V;a5:K	V,V;T	a6;P	E,E
A E,r0+32(FP)
M
a6:I	48(V),W;A(G)(W*1),H;P	F,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn37517(SB);D 24a,E
A E,r0+32(FP)
M

TEXT ·Fn37457(SB),$0-24
C
B m+0(FP),E
B l0+8(FP),H
AF	16383(H),F;AT$14,F;AF(F)(F*4),F;AF(F)(H*1),E;AF	6(E),E;t	H,E;B$-1,F;BU	F,E
B E,r0+16(FP)
M

TEXT ·Fn37478(SB),$48-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37949(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;Ak	a0;B	32(F),F;B	·_consts+832(SB),G;A(F)(G*1),G
A	l0+8(FP),H
K	H,H;U	a0;I	4(H),L;A	G,(F)(L*1);A	H,G;A$4,(F)(G*1);a0:D	E,E
B E,r0+16(FP)
M
a1:P	E,E
B E,r0+16(FP)
M

TEXT ·Fn37490(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;A$878082192,(E)(F*1);A	H,F;B$2541551403134113400,G;B	G,(E)(F*1)
M

TEXT ·Fn37509(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37439(SB);B 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;AO	E,E;Au	a2
A	l0+8(FP),H
B	E,F
A	l2+16(FP),S
A	l3+20(FP),L
B	G,E;B E,(d);A H,8a;B F,16a;A S,24a;A L,28a;N ·gcasmFwdFn37510(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:
A E,r0+24(FP)
M
a2:A$-1,E
A E,r0+24(FP)
M

TEXT ·Fn37514(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a8;B	32(E),F;A	H,G;A(G)(F*1),G;Q$4,H;l(F)(H*1),H;K	G,G;U	a7;J	H,$23;Ac	a6;K$3,G;T	a0;A$-1,L;X	a4;a0:A	G,L;O(L)(F*1),L;BK	L;O	SIB,L;B	·_consts+3152(SB),S;I(S)(L*4),L;A	L,L;A(F)(L*1),L;I	1(G),W;A	L,Y;P$16777215,L;K$3,W;T	a1;AK	H;A	W,G;X	a4;a1:I	1(G),W;O(W)(F*1),W;P	Y,W;P$16777215,W;O	R8B,W;I(S)(W*4),W;A	W,W;r$8,L;I	2(G),Y;P(F)(W*1),L;K$3,Y;T	a2;Q$-2,H;A	Y,G;X	a4;a2:I	2(G),W;O(W)(F*1),W;P	L,W;O	R8B,W;I(S)(W*4),W;A	W,W;r$8,L;I	3(G),Y;P(F)(W*1),L;K$3,Y;T	a3;Q$-3,H;A	Y,G;X	a4;a3:I	3(G),W;O(W)(F*1),W;P	L,W;O	R8B,W;I(S)(W*4),S;A	S,S;r$8,L;Q$4,G;Q$-4,H;P(F)(S*1),L;a4:A	H,0a;A	H,S;A$3435973837,W;Af	W,S;AT$36,S;J	S,$1;T	a5;P	Y,Y;P	W,W;P	E,E;P	R,R;X	ag;a5:B	S,72a;A	G,12a;I-1(S),W;P	Y,Y;P	R,R;P	V,V;P	Z,Z;X	af;a6:A$-1,E;X	aa;a7:P	E,E;X	a9;a8:P	E,E;a9:
A E,r0+16(FP)
M
aa:J	H,$8;AS	ad;ab:K	H,H;U	ac;A	G,L;O(L)(F*1),L;P	E,L;O	SIB,L;B	·_consts+3152(SB),S;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$1;U	ac;I	1(G),L;O(L)(F*1),L;P	E,L;O	SIB,L;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$2;U	ac;I	2(G),L;O(L)(F*1),L;P	E,L;O	SIB,L;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$3;U	ac;I	3(G),L;O(L)(F*1),L;P	E,L;O	SIB,L;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$4;U	ac;I	4(G),L;O(F)(L*1),L;P	E,L;O	SIB,L;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$5;U	ac;I	5(G),L;O(L)(F*1),L;P	E,L;O	SIB,L;I(S)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;J	H,$6;U	ac;Q$6,G;O(G)(F*1),G;P	E,G;O	DL,G;I(S)(G*4),G;A	G,G;r$8,E;P(F)(G*1),E;ac:BK	E;X	a9;ad:A	G,L;O(L)(F*1),L;P	E,L;O	SIB,L;r$8,E;I	1(G),S;A	S,S;O(S)(F*1),S;I	2(G),W;A	W,W;O(W)(F*1),W;I	3(G),Y;A	Y,Y;O(Y)(F*1),Y;I	4(G),R;A	R,R;O(R)(F*1),R;B	·_consts+3152(SB),V;I(V)(L*4),L;A	L,L;P(F)(L*1),E;P	E,S;O	DIB,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;P	E,W;O	R8B,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;P	E,Y;O	R9B,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;P	E,R;O	R10B,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;I	5(G),L;A	L,L;O(L)(F*1),L;P	E,L;O	SIB,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;I	6(G),L;A	L,L;O(L)(F*1),L;P	E,L;O	SIB,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;I	7(G),L;A	L,L;O(L)(F*1),L;P	E,L;O	SIB,L;I(V)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;Q$8,G;Q$-8,H;J	H,$7;AG	ad;X	ab;ae:I-1(G),g;A	8a,G;Q$20,G;A	k,L;A	S,R;A	W,V;A	Y,Z;B	72a,S;A	g,W;A	H,Y;A	0a,H;af:A	G,8a;A	W,16a;A	G,g;P(F)(g*1),L;A	L,32a;A	L,g;r$22,L;q$1020,L;A	g,k;r$14,g;q$1020,g;A	g,60a;r$6,k;q$1020,k;A	32a,H;O	BL,H;I	16(G),E;A	E,E;P(F)(E*1),Y;A	Y,28a;A	Y,E;r$22,Y;q$1020,Y;A	Y,56a;r$14,E;q$1020,E;A	E,52a;A	28a,S;r$6,S;q$1020,S;A	28a,W;O	R8B,W;I	12(G),E;A	E,E;P(F)(E*1),R;A	R,24a;A	R,E;r$22,R;q$1020,R;A	R,48a;r$14,E;q$1020,E;A	E,44a;A	24a,g;r$6,g;q$1020,g;B	·_consts+3176(SB),E;Q	E,k;A(F)(k*1),k;Q	E,S;Q	E,g;A	24a,R;O	R10B,R;B	·_consts+3184(SB),Y;B	Y,64a;I(Y)(H*4),H;A	H,H;P(F)(H*1),k;I(Y)(W*4),H;A	H,H;A(H)(F*1),H;P(F)(S*1),H;I(Y)(R*4),S;A	S,S;A(S)(F*1),S;P(F)(g*1),S;I	8(G),W;A	W,W;P(F)(W*1),V;A	V,W;r$22,V;q$1020,V;A	W,R;r$14,W;q$1020,W;A	R,g;r$6,R;q$1020,R;Q	E,R;O	R13B,g;I(Y)(g*4),g;A	g,g;A(g)(F*1),g;P(F)(R*1),g;A	g,40a;I	4(G),R;A	R,R;P(F)(R*1),Z;A	Z,20a;A	Z,R;r$22,Z;q$1020,Z;B	·_consts+3160(SB),G;Q	G,L;A	56a,Y;Q	G,Y;A	48a,g;Q	G,g;Q	G,V;Q	Z,G;A	G,36a;r$14,R;q$1020,R;B	·_consts+3168(SB),G;A	60a,Z;Q	G,Z;P(F)(Z*1),k;P(F)(L*1),k;A	52a,L;Q	G,L;P(F)(L*1),H;P(F)(Y*1),H;A	44a,L;Q	G,L;P(F)(L*1),S;P(F)(g*1),S;I(G)(W*1),L;A	40a,W;P(F)(L*1),W;P(F)(V*1),W;Q	R,G;A	20a,L;A	L,Y;r$6,L;q$1020,L;Q	E,L;O	R9B,Y;B	64a,R;I(R)(Y*4),Y;A	Y,Y;A(Y)(F*1),Y;P(F)(L*1),Y;P(F)(G*1),Y;A	36a,G;P(F)(G*1),Y;A	16a,G;J	G,$1;T	ae;B	72a,L;I(L)(L*4),R;A	12a,V;I(V)(R*4),G;I-20(G),G;A	S,E;A	H,R;A	0a,H;B	L,S;A	k,L;ag:A	G,4a;I	16(G),V;I	12(G),Z;I	8(G),g;I	4(G),k;A	G,H;P(F)(H*1),L;O	SIB,H;r$8,L;B	·_consts+3152(SB),G;I(G)(H*4),H;A	H,H;P(F)(H*1),L;O	SIB,H;I(G)(H*4),H;A	H,H;r$8,L;P(F)(H*1),L;O	SIB,H;I(G)(H*4),H;A	H,H;r$8,L;P(F)(H*1),L;O	SIB,H;I(G)(H*4),H;A	H,H;P(F)(H*1),Y;P(F)(k*1),Y;r$8,L;P	Y,L;O	SIB,Y;I(G)(Y*4),Y;A	Y,Y;r$8,L;P(F)(Y*1),L;O	SIB,Y;I(G)(Y*4),Y;A	Y,Y;r$8,L;P(F)(Y*1),L;O	SIB,Y;I(G)(Y*4),Y;A	Y,Y;r$8,L;P(F)(Y*1),L;O	SIB,Y;I(G)(Y*4),Y;A	Y,Y;P(F)(Y*1),W;P(F)(g*1),W;r$8,L;P	L,W;O	R8B,L;I(G)(L*4),L;A	L,L;r$8,W;P(F)(L*1),W;O	R8B,L;I(G)(L*4),L;A	L,L;r$8,W;P(F)(L*1),W;O	R8B,L;I(G)(L*4),L;A	L,L;r$8,W;P(F)(L*1),W;O	R8B,L;I(G)(L*4),L;A	L,L;P(F)(L*1),E;P(F)(Z*1),E;r$8,W;P	W,E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;P(F)(L*1),R;P(F)(V*1),R;r$8,E;P	R,E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;r$8,E;P(F)(L*1),E;O	AL,L;I(G)(L*4),L;A	L,L;AA$-20,S,S;r$8,E;A	4a,G;Q$20,G;A	0a,W;I(S)(W*1),H;P(F)(L*1),E;X	aa

TEXT ·Fn37516(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;A	H,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
A	l0+8(FP),F
Q$12,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a0:
M

TEXT ·Fn37520(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a1
B	E,m+0(FP)
B	32(E),G;A	F,L;A(G)(L*1),L;I	4(F),W;l(G)(W*1),S;A	L,F;B E,(d);A H,8a;A F,12a;B S,16a;N ·gcasmFwdFn37437(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn37529(SB),$96-24
C
B m+0(FP),E
D l0+8(FP),H
I	24(H),G;f	32(E),G;A(G),H;A	80(E),F;A	F,76a;I-16(F),G;A	G,80(E);Q$-4,F;A$28254700,S;A$28254704,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn14097(SB);D 32a,E
B	m+0(FP),G
B	32(G),Y;J	E,$-1;T	a0;A$-1,E;X	a5;a0:A	E,84a;B	·_consts+3192(SB),L;A(L)(Y*1),F;A	F,80a;A	E,H;B	G,E;B E,(d);A H,8a;A F,12a;N ·Fn37760(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;K	E,E;T	a1;P	E,E;B	L,Y;X	a6;a1:B	·_consts+832(SB),S;A(L)(S*1),S;J	S,$44;U	a3;I-45(S),W;J	W,$17;AG	a2;B	L,Y;X	a6;a2:J	S,$63;U	a3;J	S,$31;U	a3;J	S,$2;U	a3;B	L,Y;X	a6;a3:B	G,E;A	84a,H;A	80a,F;B E,(d);A H,8a;A F,12a;N ·Fn37761(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;B	·_consts+832(SB),S;A(L)(S*1),S;J	S,$54;U	a4;B	L,Y;X	a6;a4:B	L,Y;a5:A$44,28254668(Y);a6:A	76a,F;A	F,80(G);K	E,E;Ak	a8;B	·_consts+832(SB),F;A(Y)(F*1),F
A	l0+8(FP),G
K	G,G;U	a7;I	4(G),H;A	F,(Y)(H*1);A	G,F;A$22,(Y)(F*1);a7:B$-1,E;X	a9;a8:P	E,E;a9:
B E,r0+16(FP)
M

TEXT ·Fn37530(SB),$96-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	164(H),Y;A(Y)(G*1),Y;K	Y,Y;U	a0
A	H,l0+8(FP)
A	Y,H;B E,(d);A H,8a;N ·gcasmFwdFn37923(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a6;B	32(E),G
A	l0+8(FP),H
a0:I	160(H),Y;A(Y)(G*1),H;A	80(E),F;A	F,76a;I-16(F),G;A	G,80(E);Q$-4,F;A$28254700,S;A$28254704,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn14097(SB);D 32a,E
B	m+0(FP),G
B	32(G),Y;J	E,$-1;U	a4;A	E,84a;B	·_consts+3192(SB),L;A(L)(Y*1),F;A	F,80a;A	E,H;B	G,E;B E,(d);A H,8a;A F,12a;N ·Fn37760(SB);D 16a,E;K	E,E;T	a1
B	m+0(FP),G
X	a5;a1:
B	m+0(FP),E
B	32(E),G;f	·_consts+832(SB),G;A(G),G;J	G,$44;U	a3;I-45(G),L;J	L,$17;AG	a2;B	E,G;X	a5;a2:J	G,$63;U	a3;J	G,$31;U	a3;J	G,$2;U	a3;B	E,G;X	a5;a3:A	84a,H;A	80a,F;B E,(d);A H,8a;A F,12a;N ·Fn37761(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;B	·_consts+832(SB),S;A(L)(S*1),S;J	S,$54;T	a5;B	L,Y;a4:A$44,28254668(Y);a5:A	76a,E;A	E,80(G)
M
a6:
M

TEXT ·Fn37533(SB),$0-24
C
B m+0(FP),E
B l0+8(FP),H
AO	H,H;Au	a0;Aj	X0,X0;BC	H,X0;X	a1;a0:B	H,F;q$1,H;B	F,G;AT$1,F;Av	H,F;Aj	X0,X0;BC	F,X0;AV	X0,X0;B	G,H;a1:s	·gcf64_3ff0189374bc6a7f(SB),X1;AW	X1,X0;Aj	X1,X1;AU	X1,X0;AR	a4;s	·gcf64_43f0000000000000(SB),X1;AU	X1,X0;Ac	a2;B$-1,F;X	a5;a2:s	·gcf64_43e0000000000000(SB),X1;AU	X0,X1;AR	a3;BN	X0,F;X	a5;a3:Ay	X1,X0;BN	X0,F;BTSQ$63,F;X	a5;a4:P	F,F;a5:t	H,F;B$-1,G;BU	G,F;B	F,E
B E,r0+16(FP)
M

TEXT ·Fn37580(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
I	80(F),G;f	32(E),G;J(G),$1;U	a1
B	E,m+0(FP)
A$-1,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn37570(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:
A E,r0+32(FP)
M
a1:A$8,E
A E,r0+32(FP)
M

TEXT ·Fn37587(SB),$0-20
C
B m+0(FP),E
B l0+8(FP),H
AO	H,H;Au	a0;P	E,E;X	a3;a0:P	E,E;a1:
A E,r0+16(FP)
M
a2:A	F,E;a3:I	1(E),F;AT$7,H;AO	H,H;T	a2;A	F,E;X	a1

TEXT ·Fn37588(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
B	32(E),G;A	H,L;A(G)(L*1),G;K	G,G;U	a0
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,H;A$23685,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37590(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l1+12(FP),F
A	l0+8(FP),H
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn37589(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	48(H),G;f	32(E),G;A(G),G;K	G,G;U	a0
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,H;A$23686,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37590(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l1+12(FP),F
A	l0+8(FP),H
a0:B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
M
a1:
M

TEXT ·Fn3759(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),F;I	8(H),G;A$0,(F)(G*1);A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn3774(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E
A	l0+8(FP),F
Q$4,F;A(F)(E*1),F;K	F,F;U	a0;Q$8,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn37608(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37545(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),L
Q$56,L;A(G)(L*1),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn37613(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	F,F;U	a0;A	F,F;A(G)(F*1),F;K	F,F;A$0,E;A$4,F;n	F,E;X	a1;a0:P	E,E;a1:A	H,F;A	E,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn37614(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),G;A	H,H;A(G)(H*1),H;K	H,H;U	a0;A	F,F;A	H,(G)(F*1);a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn3762(SB),$48-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3749(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),E
A	l0+8(FP),F
Q$8,F;AK(E)(F*1);a0:
M
a1:
M

TEXT ·Fn37639(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	40(H),L;A$23707,(G)(L*1);I	20(H),L;A$23708,(G)(L*1);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37637(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn37641(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;K	H,H;T	a0;B$-1,L;X	a2;a0:A	H,L;A(G)(L*1),L;K	L,L;U	a1;B$-1,L;X	a2;a1:I	4(H),L;A(G)(L*1),L;Q$-257,L;J	L,$-256;A$312,L;B$-1,S;CMOVQCS	S,L;a2:t	L,$-1;T	a3;A$11,E
A E,r0+16(FP)
M
a3:Q$4,H;O(G)(H*1),H;AK	H;A	F,F;w	BL,(G)(F*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn37648(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$15;AG	a0;B	32(E),F;B	·_consts+3200(SB),G;Q	H,G;O(F)(G*1),F;X	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37655(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
I	52(H),G;f	32(E),G;J(G),$0;U	a0;A$11,E;X	a1;a0:
B	E,m+0(FP)
A	L,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn37546(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn37665(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
B	32(E),E;B	·_consts+3208(SB),G;Q	H,G;w	DIB,(E)(G*1);B	·_consts+3216(SB),G;Q	H,G;B	F,(E)(G*1);B	·_consts+3224(SB),G;Q	H,G;f	G,E;t	F,$-1;AJ(E)
M

TEXT ·Fn37696(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);Q$8,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37545(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),L
Q$304,L;A(G)(L*1),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37542(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn37698(SB),$0-24
C
B m+0(FP),E
B l0+8(FP),H
AO	H,H;Au	a0;Aj	X0,X0;BC	H,X0;X	a1;a0:B	H,F;q$1,H;B	F,G;AT$1,F;Av	H,F;Aj	X0,X0;BC	F,X0;AV	X0,X0;B	G,H;a1:s	·gcf64_3ff199999999999a(SB),X1;AW	X1,X0;Aj	X1,X1;AU	X1,X0;AR	a4;s	·gcf64_43f0000000000000(SB),X1;AU	X1,X0;Ac	a2;B$-1,F;X	a5;a2:s	·gcf64_43e0000000000000(SB),X1;AU	X0,X1;AR	a3;BN	X0,F;X	a5;a3:Ay	X1,X0;BN	X0,F;BTSQ$63,F;X	a5;a4:P	F,F;a5:AF	65549(F),E;t	H,E;B$-1,F;BU	F,E
B E,r0+16(FP)
M

TEXT ·Fn377(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	12(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	G,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn37700(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;O(F)(G*1),G;J	G,$1;T	a0;I	104(H),G;l(F)(G*1),F;J	F,$14;A$0,F;A$2,G;AP	G,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37709(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$64;AG	a0;B	32(E),F;B	·_consts+3232(SB),G;Q	H,G;O(F)(G*1),F;X	a1;a0:A$20,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37725(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),G;A	G,44a;I	16(H),G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
A	l0+8(FP),F
Q$32,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	44a,H;B E,(d);A H,8a;N ·gcasmFwdFn14042(SB);D 16a,E
A E,r0+16(FP)
M

TEXT ·Fn37729(SB),$24-8
C
B m+0(FP),E
B	104(E),F;B	112(E),G;B	296(F),F;B	E,H;B	G,E;N	F;l	E,F;K	F,F;T	a0
M
a0:
B	m+0(FP),E
B	32(E),E;f	·_consts+832(SB),E;A	F,(E)
M

TEXT ·Fn37736(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	80(E),S;I-112(S),W;A	W,80(E);I-16(S),Y;I-24(S),R;I-40(S),V;I-48(S),Z;I-8(S),g;B$0,(G)(g*1);I-32(S),k;B$0,(G)(k*1);B$0,(G)(Y*1);B$0,(G)(R*1);B$0,(G)(V*1);B$0,(G)(Z*1);Ad$0,(G)(g*1);B	·_consts+3240(SB),Y;A(Y)(G*1),Y;A	Y,(G)(k*1);I	8(H),Y;A(Y)(G*1),Y;J	Y,$999999999;AR	a0;A	S,Y;A$28,R;B	G,W;B	E,G;X	a6;a0:
B	E,m+0(FP)
A	S,68a;A	H,V;B(V)(G*1),F;AO	F,F;Ak	a1;P	F,F;X	a5;a1:A	W,76a;A	R,84a;A	Y,72a;I-92(S),L;I-92(S),Y;A	Y,80a;A$0,(G)(Y*1);A	W,H;A	L,S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn37734(SB)
B	m+0(FP),E
B	32(E),G;A	68a,H;I-104(H),L;B(L)(G*1),L;B	L,W;q$1,L;B	L,Y;BE	L;AM	L,W;AO	W,W;AN	R8B;O	R8B,W;A	80a,R;AE(G)(R*1),W;K	W,W;U	a2;B$-1,R;X	a4;a2:AO	L,L;Ak	a3;B$-1,R;X	a4;a3:A	76a,W;A	W,W;B(W)(G*1),W;A	72a,R;A	R,R;f	W,R;t	W,R;AZ	R8B;O	R8B,W;Am	Y,W;B	W,Y;q$1,W;BE	W;AM	W,Y;AO	W,W;B$-1,W;BM	W,R;AO	Y,Y;BQ	W,R;a4:A	H,S;B	R,F;A	84a,R;a5:B	F,(G)(R*1);I-48(S),H;I-88(S),F;I-52(S),L;A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn37752(SB);D 24a,E
B	m+0(FP),G
B	32(G),W;A	68a,Y;I-80(Y),R;l(W)(R*1),R;AE	E,R;l	R,R;K	R,R;A$0,R;A$58,V;n	V,R;a6:A	Y,80(G);K	R,R;U	a7;f	·_consts+832(SB),W;A	R,(W);A$-1,E;X	a8;a7:P	E,E;a8:
A E,r0+16(FP)
M

TEXT ·Fn37744(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn37780(SB)
B	m+0(FP),H
B	104(H),F;B	112(H),E;B	64(F),F;B	F,G
A	l0+8(FP),F
As$-8;N	G;As$8;l	E,F;K	F,F;T	a0;P	E,E
A E,r0+16(FP)
M
a0:
B	m+0(FP),G
B	32(G),G;f	·_consts+832(SB),G;A	F,(G);A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn37760(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),H
B	104(H),F;B	112(H),G;B	264(F),F
A	l1+12(FP),S
A	E,L;B	G,E;B	F,G
A	l0+8(FP),F
As$-24;N	G;As$24;l	E,F;K	F,F;T	a0;P	E,E
A E,r0+16(FP)
M
a0:
B	m+0(FP),G
B	32(G),G;f	·_consts+832(SB),G;A	F,(G);A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn37761(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),H
B	104(H),F;B	112(H),G;B	240(F),F
A	l1+12(FP),S
A	E,L;B	G,E;B	F,G
A	l0+8(FP),F
As$-24;N	G;As$24;l	E,F;K	F,F;T	a0;P	E,E
A E,r0+16(FP)
M
a0:
B	m+0(FP),G
B	32(G),G;f	·_consts+832(SB),G;A	F,(G);A$-1,E
A E,r0+16(FP)
M

TEXT ·Fn37800(SB),$0-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+3248(SB),G;A(F)(G*1),H;J	H,$28255056;U	a0;A$28255056,(F)(G*1);B	·_consts+3256(SB),G;A$0,(F)(G*1);B	·_consts+3264(SB),G;A$8388608,(F)(G*1);B	·_consts+3272(SB),G;A$8388608,(F)(G*1);B	·_consts+3280(SB),G;A(F)(G*1),G;B	·_consts+3288(SB),H;A	G,(F)(H*1);B	·_consts+3296(SB),G;A$8388608,(F)(G*1);B	·_consts+3304(SB),G;A$28255056,(F)(G*1);B	·_consts+3312(SB),G;A$28255056,(F)(G*1);a0:A$28255056,E
A E,r0+8(FP)
M

TEXT ·Fn37804(SB),$8-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),G;I-16(G),L;B	32(E),S;A	L,80(E);K$3,H;T	a1;A	H,H;A(S)(H*1),H;J	H,F;T	a0;N Hp14(SB);X	a3;a0:A$-6,F;X	a2;a1:A$-28,F;a2:A	G,80(E);A	F,G;Aq	F;q$-17,G;J	G,$-27;A$0,E;AP	F,E
A E,r0+16(FP)
M
a3:X	a3

TEXT ·Fn37825(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;J	H,$21;Ac	a0;B	·_consts+832(SB),G;A$28,(F)(G*1);A$-1,E
A E,r0+16(FP)
M
a0:B	·_consts+3320(SB),G;I(G)(H*2),G;A	G,G;f	G,F;v(F),E
A E,r0+16(FP)
M

TEXT ·Fn37833(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I-33(H),F;J	F,$93;AG	a0;I-48(H),F;AE$32,H;I-97(H),G;J	F,$10;Aa	CL;O	CL,F;J	G,$26;Aa	DL;O	DL,G;AE	G,F;K	F,F;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37835(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-48(H),G;J	G,$10;Ac	a2;J	H,$131071;AG	a0;B	32(E),G;A	H,F;r$8,H;B	·_consts+3328(SB),L;Q	L,H;O(H)(G*1),H;A	F,S;r$3,S;q$31,S;y$5,H;AE	H,S;I(S)(L*1),H;O(H)(G*1),G;q$7,F;r	F,G;q$1,G;X	a1;a0:J	H,$196606;Aa	CL;O	CL,G;a1:K	G,G;AN	CL;O	CL,F;X	a3;a2:A$1,F;a3:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn37855(SB),$56-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l2+16(FP),F
J	E,F;AS	a0;A	E,44a
B	m+0(FP),E
A	l0+8(FP),H
A	l1+12(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37985(SB);D 16a,E;A	44a,E;a0:
A E,r0+24(FP)
M

TEXT ·Fn37867(SB),$48-24
C
B m+0(FP),E
s l0+8(FP),X0
c	AL,(E);s	·gcf64_c0962066151add8b(SB),X1;AV	X0,X1;B	X1,F;B	F,G;AT$52,F;q$2047,F;I-969(F),L;J	L,$63;Ac	a1;J	F,$969;AS	a0;s	·gcf64_3ff0000000000000(SB),X2;X	a9;a0:J	F,$1033;AS	a5;P	F,F;a1:B	32(E),E;B	·_consts+240(SB),G;s(E)(G*1),X2;B	·_consts+248(SB),G;s(E)(G*1),X3;B	·_consts+256(SB),G;s(E)(G*1),X4;B	·_consts+264(SB),G;s(E)(G*1),X5;B	·_consts+272(SB),G;s(E)(G*1),X6;B	·_consts+280(SB),G;f	E,G;B	·_consts+288(SB),H;s(E)(H*1),X7;B	·_consts+296(SB),H;f	E,H;B	·_consts+304(SB),L;B	·_consts+312(SB),S;AW	X1,X2;AV	X3,X2;Ah	X2,X8;Ay	X3,X2;AW	X2,X4;AW	X2,X5;AV	X1,X5;AV	X5,X4;Ah	X4,X1;AW	X4,X4;Ah	X4,X2;AW	X4,X4;AW	X1,X6;AV(G),X6;AW	X6,X4;AW	X1,X7;AV(H),X7;AW	X7,X2;B	X8,G;B	G,H;y$4,G;q$2032,G;Q	G,L;s(E)(L*1),X3;Q	S,G;B	H,L;AC$45,H;AV	X1,X3;AV	X2,X3;AV	X4,X3;f(E)(G*1),H;K	F,F;T	a4;Ag$31,L;Ac	a2;B$-4544132024016830464,E;f	H,E;B	E,X1;AW	X1,X3;AV	X3,X1;s	·gcf64_7f00000000000000(SB),X2;AW	X1,X2;X	a9;a2:B$4602678819172646912,E;f	H,E;B	E,X1;AW	X1,X3;Ah	X1,X2;AV	X3,X1;s	·gcf64_3ff0000000000000(SB),X4;AU	X1,X4;AR	a3;AV	X1,X4;Ay	X1,X2;AV	X3,X2;s	·gcf64_3ff0000000000000(SB),X3;Ay	X4,X3;AV	X3,X1;AV	X2,X1;AV	X4,X1;s	·gcf64_bff0000000000000(SB),X2;AV	X2,X1;a3:s	·gcf64_0010000000000000(SB),X2;AW	X1,X2;X	a9;a4:B	H,X2;AW	X2,X3;AV	X3,X2;X	a9;a5:B$-4503599627370496,L;t	G,L;T	a6;Aj	X2,X2;X	a9;a6:J	F,$2047;T	a7;s	·gcf64_3ff0000000000000(SB),X2;AV	X1,X2;X	a9;a7:AO	G,G;Ak	a8;P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn37870(SB);s 16a,X0;Ah	X0,X2;X	a9;a8:P	H,H;B E,(d);A H,8a;N ·gcasmFwdFn37871(SB);s 16a,X0;Ah	X0,X2;a9:s	·gcf64_7fc0000000000000(SB),X0;AW	X0,X2;AW	X2,X0
s X0,r0+16(FP)
M

TEXT ·Fn3790(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a2;B	32(E),G;A	H,L;A(G)(L*1),S;K	S,S;U	a0
B	E,m+0(FP)
B	L,40a;I	4(H),L;A$0,(G)(L*1);A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3782(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),F;B	40a,G;A	E,(F)(G*1);a0:
M
a1:
M
a2:
M

TEXT ·Fn3791(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	H,L;B	L,56a;A(G)(L*1),G;A	F,H;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3781(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;B	56a,G;A	E,(F)(G*1);a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn37945(SB),$72-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,60a;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	S,(G);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn38018(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
M

TEXT ·Fn37971(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	G,24a;A	F,E;A$10,H;A E,(d);A H,4a;N Hp210(SB);D 8a,E
A	l0+8(FP),F
A	F,G;B	24a,L;A	E,(L)(G*1);Q$4,F;I(E)(E*1),G;I(G)(G*4),G
A	l1+12(FP),S
j	G,S;A	S,(L)(F*1)
M

TEXT ·Fn38009(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;P	E,E;X	a1;a0:Q$4,E;a1:I(E)(H*1),G;A	G,G;A(F)(G*1),G;K	G,G;T	a0;u$2,E
A E,r0+16(FP)
M

TEXT ·Fn3814(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(G)(F*1),G;I	51(G),H;w$1,(F)(H*1);I	28(G),H;A(F)(H*1),H;A(H)(F*1),H;Q$4,G;A	H,(F)(G*1);A$1,E
A E,r0+16(FP)
M

TEXT ·Fn3825(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),F;I	4(S),G;A(G)(F*1),G;Q$28,G;A(G)(F*1),G;Q$4,H;A(F)(H*1),H;A(H)(F*1),L;Q$8,G;A	L,(F)(G*1);A$0,(F)(H*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3826(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(F)(G*1),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn3761(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;B	32(F),F;I	48(E),G
A	l0+8(FP),H
A	H,(F)(G*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn3833(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);K	L,L;U	a4;B	32(E),F;I	4(H),G;A(G)(F*1),G;I	4(G),L;A(L)(F*1),H;K	H,H;U	a4;I	16(H),S;I	12(H),W;A(F)(W*1),Y;A(F)(S*1),R;K	Y,Y;U	a0;I	16(Y),V;A	R,(F)(V*1);a0:K	R,R;U	a1;Q$12,R;A	Y,(F)(R*1);a1:A	G,G;A(G)(F*1),Y;J	Y,H;T	a2;A(F)(W*1),W;A	W,(F)(G*1);a2:A(L)(F*1),G;J	G,H;T	a3;A(F)(S*1),G;A	G,(F)(L*1);a3:
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn3830(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;a4:P	E,E
A E,r0+24(FP)
M
a5:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3834(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A$2708,F;A	S,L;A$1,W;A$2709,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn3808(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
I	160(G),H;w$0,(F)(H*1);Q$164,G;A$2,(F)(G*1);K	E,E;a0:AJ	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3835(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A$2710,F;A	S,L;P	W,W;A$2711,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn3808(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
I	160(G),H;w$0,(F)(H*1);Q$164,G;A$2,(F)(G*1);K	E,E;a0:AJ	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3840(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A$2713,F;A	S,L;A$1,W;A$2714,S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn3808(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
I	160(G),H;w$0,(F)(H*1);Q$164,G;A$2,(F)(G*1);K	E,E;a0:AJ	CL;O	CL,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3860(SB),$40-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;Q$56,F;A(G)(F*1),F;J	F,$28;U	a1
B	E,m+0(FP)
A	H,F;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn3908(SB)
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A$1,E
A E,r0+24(FP)
M
a1:I	20(H),F;A(F)(G*1),F;Q$4,F;A$2682,(G)(F*1);A$1,E
A E,r0+24(FP)
M

TEXT ·Fn3869(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,H;A$2720,(G)(H*1);I	49(S),H;w$0,(G)(H*1);I	12(S),H;A(G)(H*1),H;I	4(S),L;A	H,(G)(L*1);A	F,E
A E,r0+24(FP)
M

TEXT ·Fn3871(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	S,H;A$2723,(G)(H*1);I	49(S),H;w$0,(G)(H*1);I	12(S),H;A(G)(H*1),H;I	4(S),L;A	H,(G)(L*1);A	F,E
A E,r0+24(FP)
M

TEXT ·Fn3873(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;A	S,H;O(G)(H*1),H;I	12(F),L;A	H,(G)(L*1);I	56(F),H;A$12,(G)(H*1);Q$4,F;A$1,(G)(F*1);I	1(S),E
A E,r0+24(FP)
M

TEXT ·Fn3912(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;U	a0
B	E,m+0(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
B E,(d);A H,8a;N ·gcasmFwdFn3744(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;B	32(F),F;A	E,G
A	l1+12(FP),H
A	H,(F)(G*1);Q$4,E
A	l2+16(FP),G
A	G,(F)(E*1);a0:
M
a1:
M

TEXT ·Fn3913(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;N ·Fn3934(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;K	E,E;U	a0;B	32(F),F;I	12(E),G
A	l2+16(FP),H
A	H,(F)(G*1);I	4(E),G
A	l1+12(FP),H
A	H,(F)(G*1);a0:
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn3916(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	84(H),G;f	32(E),G;A(G),H;A$76,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	44(E),G;A$2,(F)(G*1)
A	l0+8(FP),G
Q$16,G;A(F)(G*1),G;I	16(E),H;A	G,(F)(H*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn3918(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$37;A$0,F;n	H,F;J	H,$36;AG	a0;I(H)(H*4),F;y$3,F;Q$21376448,F;a0:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn3934(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	84(H),G;f	32(E),G;A(G),H;A$92,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	44(E),G;A$1,(F)(G*1)
A	l0+8(FP),G
Q$16,G;A(F)(G*1),G;I	16(E),H;A	G,(F)(H*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn3938(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$64,H;A(H)(G*1),H;K	H,H;T	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:I	4(H),L;A(G)(L*1),L;J	L,F;U	a2;Q$68,H;A(H)(G*1),H;K	H,H;T	a1;X	a0;a2:A	H,E
A E,r0+16(FP)
M

TEXT ·Fn4112(SB),$88-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	F,F;U	a1
B	E,m+0(FP)
A	H,l0+8(FP)
A	F,l1+12(FP)
B	32(E),G;I(F)(H*1),L;I-1(L),L;A	L,L;O(L)(G*1),L;B	·_consts+392(SB),W;Q	W,L;O(L)(G*1),L;A	H,Y;O(Y)(G*1),Y;Q	Y,W;O(W)(G*1),W;B	·_consts+400(SB),Y;A(Y)(G*1),Y;AD	W,W;AD	L,W;I(F)(W*1),L;K	Y,Y;T	a0;B	G,72a;A	Y,64a;A	L,60a;N Hp141(SB);A	64a,E;K	E,E
A	l1+12(FP),F
B	72a,G
A	l0+8(FP),H
A	60a,L;A	E,Y
B	m+0(FP),E
a0:U	ab;B	·_consts+408(SB),W;B	E,S;A	L,E;B	G,L;P	G,G;DIVL	Y;y$4,G;Q	G,W;A(W)(L*1),W;K	W,W;U	a3;I	21380672(G),Y;X	a7;a1:P	E,E;a2:
A E,r0+16(FP)
M
a3:P	E,E;a4:K	E,E;T	a5;P	E,E;X	a2;a5:I	4(E),F;A(L)(F*1),E;X	a2;a6:I	21380656(G),Y;a7:I	8(Y),G;A(G)(L*1),G;J	F,G;U	a8;AS	a9;X	a3;a8:A	Y,68a;B	S,E;A	F,S;A	H,F;A	W,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn3799(SB);D 24a,E
B	m+0(FP),G
B	32(G),L;K	E,E;T	aa
A	l1+12(FP),F
A	l0+8(FP),H
B	G,S;A	68a,Y;a9:I	12(Y),G;A(G)(L*1),G;y$4,G;B	·_consts+416(SB),W;Q	G,W;A(W)(L*1),W;K	W,W;T	a6;X	a3;aa:A	68a,E;X	a4;ab:N	Tdiv(SB);AI	E,E

TEXT ·Fn4113(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a2
B	E,m+0(FP)
A	H,l0+8(FP)
P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a0
A	l0+8(FP),H
Q$16,H;P	F,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M
a2:
M

TEXT ·Fn4120(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	84(H),G;f	32(E),G;A(G),H;A$60,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	44(E),G;A$3,(F)(G*1)
A	l0+8(FP),G
Q$16,G;A(F)(G*1),G;I	16(E),H;A	G,(F)(H*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn4123(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
I	84(H),G;f	32(E),G;A(G),H;A$60,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a0;B	32(G),F;I	44(E),G;A$8,(F)(G*1)
A	l0+8(FP),G
Q$16,G;A(F)(G*1),G;I	16(E),H;A	G,(F)(H*1);a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn4146(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	16(H),G;B$0,(F)(G*1);I	8(H),G;B$0,(F)(G*1);A	H,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn4158(SB)
B	m+0(FP),E
J	40(E),$0;U	a0
M
a0:B	32(E),F
A	l0+8(FP),G
Q$4,G;A(G)(F*1),G;A	G,36a;Q$16,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn3742(SB);A	36a,F;Q$20,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn3742(SB);A	36a,F;Q$24,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn3742(SB);A	36a,F;Q$28,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn3742(SB);A	36a,F;Q$36,F
B	m+0(FP),E
f	32(E),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn3742(SB)
B	m+0(FP),F
B	32(F),F;A	36a,G;I	56(G),L;B$0,(F)(L*1);I	48(G),L;A$3181,(F)(L*1);I	40(G),L;Ad$256,(F)(L*1);I	12(G),L;A$0,(F)(L*1);Q$4,G;B$0,(F)(G*1)
M

TEXT ·Fn4172(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;O(G)(L*1),L;A	H,H;J	L,$45;AJ	SIB;A$3093,S;A$3100,W;AP	W,S;A	S,(G)(H*1);O	SIB,G;I(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn4173(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;O(G)(L*1),L;A	H,H;J	L,$45;AJ	SIB;A$3096,S;A$3101,W;AP	W,S;A	S,(G)(H*1);O	SIB,G;I(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn4195(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;O(G)(L*1),L;A	H,H;J	L,$47;AJ	SIB;A$3119,S;A$3121,W;AP	W,S;A	S,(G)(H*1);O	SIB,G;I(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn4200(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;O(G)(L*1),L;A	H,H;J	L,$47;AJ	SIB;A$3125,S;A$3128,W;AP	W,S;A	S,(G)(H*1);O	SIB,G;I(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn4219(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,L;O(G)(L*1),L;A	H,H;J	L,$47;AJ	SIB;A$3143,S;A$3147,W;AP	W,S;A	S,(G)(H*1);O	SIB,G;I(G)(F*1),E
A E,r0+24(FP)
M

TEXT ·Fn4299(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn4274(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
I	60(G),H;A$2,(F)(H*1);I	16(G),H;A(H)(F*1),H;Q$8,H;A$0,(F)(H*1);Q$4,G;A(G)(F*1),G;Q$144,G;A$3,(F)(G*1);a0:A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn4334(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
J	H,$198;A$0,F;n	H,F;J	H,$197;AG	a0;I(H)(H*4),F;y$3,F;Q$21704512,F;a0:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn4336(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	8(H),F;A$0,(E)(F*1);I	32(H),F;Ad$0,(E)(F*1);I	12(H),F;A(E)(F*1),F;I	24(H),G;A	F,(E)(G*1);I	20(H),G;A	F,(E)(G*1)
M

TEXT ·Fn436(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),F;f	32(E),F;J(F),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B E,(d);N ·gcasmFwdFn15148(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;f	·_consts+24(SB),F;A(F),H;K	H,H;U	a2;B E,(d);A H,8a;N ·gcasmFwdFn13518(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn437(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;f	·_consts+32(SB),F;O(F),E;w	BL,(F)
A E,r0+16(FP)
M

TEXT ·Fn4388(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;B	·_consts+424(SB),G;A(G)(E*1),G;A	H,H;A	G,(E)(H*1);B	·_consts+432(SB),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1)
M

TEXT ·Fn446(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;T	a0;P	E,E;X	a2;a0:B	32(E),F;I	4(H),G;A(F)(G*1),H;K	H,H;T	a1;P	E,E;X	a2;a1:
B	E,m+0(FP)
A	G,44a;B E,(d);A H,8a;N ·gcasmFwdFn416(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),F;A	44a,G;A$0,(F)(G*1);a2:
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn455(SB),$80-40
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
P	F,F;A	F,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn15558(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a0;K	E,E;U	a2;A	E,68a;A	E,H
A	l1+12(FP),F
A	l2+16(FP),S
A	l3+20(FP),L
A	l4+24(FP),W
B	G,E;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn15683(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	68a,H;B E,(d);A H,8a;N ·gcasmFwdFn15550(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
B E,r0+32(FP)
M
a1:D	E,E
B E,r0+32(FP)
M
a2:B$-1,E
B E,r0+32(FP)
M

TEXT ·Fn463(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;O(F)(G*1),G;J	G,$8;T	a0;A	H,G;A(G)(F*1),G;Q$16,G;A(G)(F*1),G;B	·_consts+40(SB),H;A(F)(H*1),F;J	F,G;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn4633(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	28(H),G;A$0,(F)(G*1);I	56(H),G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	36a,G;a0:A$0,(F)(G*1)
M
a1:
M

TEXT ·Fn467(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;O(F)(G*1),G;J	G,$8;T	a0;A	H,G;A(G)(F*1),G;Q$16,G;A(G)(F*1),G;B	·_consts+48(SB),H;A(F)(H*1),F;J	F,G;AJ	CL;O	CL,F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn4750(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,L;f	32(E),L;A(L),L;K	L,L;U	a0;B	64(E),S;D	L,L;t	S,L;AR	a4;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty4(SB),L;t	W,L;T	a3
A	H,l0+8(FP)
B(G),F;As$-16;N	F;As$16
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M
a3:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a4:N	Tbnd(SB);AI	E,E

TEXT ·Fn4763(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(F)(G*1),G;K	G,G;U	a0;A	G,H;O(F)(H*1),F;K	F,F;T	a1;a0:P	G,G;a1:A	G,E
A E,r0+16(FP)
M

TEXT ·Fn4865(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;K	H,H;T	a0;P	L,L;X	a1;a0:I	104(H),L;A(G)(L*1),L;a1:
B	E,m+0(FP)
A	L,L;O(G)(L*1),G;J	G,$1;T	a2;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11413(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3
A E,r0+24(FP)
M
a2:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a4;a3:P	E,E
A E,r0+24(FP)
M
a4:
A E,r0+24(FP)
M

TEXT ·Fn4866(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;K	H,H;T	a0;P	L,L;X	a1;a0:I	104(H),L;A(G)(L*1),L;a1:A	L,L;O(G)(L*1),G;J	G,$1;U	a3
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a2
M
a2:
M
a3:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn4867(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;K	H,H;T	a0;P	L,L;X	a1;a0:I	104(H),L;A(G)(L*1),L;a1:
B	E,m+0(FP)
A	L,L;O(G)(L*1),G;J	G,$1;T	a2;A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·Fn11469(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3
A E,r0+24(FP)
M
a2:A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11463(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a4;a3:P	E,E
A E,r0+24(FP)
M
a4:
A E,r0+24(FP)
M

TEXT ·Fn4868(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B	32(E),G;K	H,H;T	a0;P	L,L;X	a1;a0:I	104(H),L;A(G)(L*1),L;a1:
B	E,m+0(FP)
A	L,L;O(G)(L*1),G;J	G,$1;T	a2;A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11492(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a3
A E,r0+24(FP)
M
a2:A	F,H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a4;a3:P	E,E
A E,r0+24(FP)
M
a4:
A E,r0+24(FP)
M

TEXT ·Fn487(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn16556(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn4882(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
K	S,S;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn4886(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a2;K	E,E;U	a1;a0:P	E,E
A E,r0+24(FP)
M
a1:A$1,E
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn4966(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$4,(G)(E*1);A	F,E;B$80600,(G)(E*1)
M

TEXT ·Fn5022(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+440(SB),H;B(G)(H*1),H;I	8(F),L;A$4,(G)(L*1);A	F,F;B	H,(G)(F*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn5030(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+448(SB),E;B(G)(E*1),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn5058(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+448(SB),H;B(G)(H*1),H;I	8(F),L;A$4,(G)(L*1);A	F,F;B	H,(G)(F*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn5100(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:P	H,H;A$8852225,F;A	H,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn5105(SB),$64-12
C
B m+0(FP),E
D l0+8(FP),H
I	20(H),G;f	32(E),G;A(G),H;K	H,H;U	a2
B	E,m+0(FP)
A	H,52a;A$3720,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13742(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A	52a,H;B E,(d);A H,8a;N ·Fn13741(SB)
B	m+0(FP),E
J	40(E),$0;U	a1;a0:
M
a1:A	52a,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a2:
M

TEXT ·Fn5115(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn5121(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;B	·_consts+440(SB),G;B$3,(F)(G*1);B	·_consts+448(SB),G;B$0,(F)(G*1);B	·_consts+456(SB),G;A$0,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn5134(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	S,(G);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn5135(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn5136(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	S,(G);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn5135(SB)
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a1;a0:
M
a1:X	a1

TEXT ·Fn5161(SB),$0-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
B	32(E),G;K	F,F;U	a0;I	16(F),H;A(G)(H*1),H;K	H,H;A$0,E;n	F,E;X	a1;a0:P	E,E;a1:I	20(E),F;I(L)(S*1),H;A	H,H;K	E,E;A$0,E;n	F,E;A	E,(G)(H*1);P	E,E
A E,r0+32(FP)
M

TEXT ·Fn5180(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	H,G;f	32(E),G;A(G),L;I(S)(L*1),H;A	H,(G);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn5181(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn5227(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+464(SB),G;O(G)(F*1),G;A	H,H;BR$61,H;Ag$2,G;Ac	a0;B	·_consts+472(SB),G;A(F)(G*1),G;B	·_consts+480(SB),L;A(L)(F*1),L;AE	H,L;I(G)(L*4),L;A	L,L;A(L)(F*1),L;J	L,$-1;T	a5;P	H,H;X	a4;a0:B	·_consts+488(SB),G;A(F)(G*1),G;t	G,H;AR	a1;B	·_consts+472(SB),G;y$4,H;Q(F)(G*1),H;I	8(H),G;O(G)(F*1),G;K	G,G;T	a4;a1:P	E,E;a2:K	E,E;T	a3;P	E,E
A E,r0+16(FP)
M
a3:A	E,G;A(G)(F*1),E
A E,r0+16(FP)
M
a4:A	H,E;X	a2;a5:I(L)(G*1),S;I	16(S),S;A	S,S;B(F)(S*1),S;I(L)(G*1),W;t	S,H;T	a6;I(L)(G*1),S;I	24(S),S;A	S,S;A(F)(S*1),S;K	S,S;U	a7;a6:I(L)(G*1),L;I	12(L),L;A	L,L;A(L)(F*1),L;J	L,$-1;T	a5;P	H,H;X	a4;a7:A	W,E;X	a2

TEXT ·Fn530(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),L;A	96(E),S;A	L,W;j	S,L;J	L,$65536;Ak	a0;N Hp14(SB);X	a4;a0:I-32(W),L;A	L,80(E);B	64(E),L;D	H,S;t	L,S;AR	a3;B	56(E),L;AC$4,S;B(L)(S*1),W;B	8(L)(S*1),G;B	Ty4(SB),H;t	W,H;T	a2
B	E,m+0(FP)
B(G),L;A	F,H;N	L
B	m+0(FP),F
J	40(F),$0;U	a1
M
a1:Q$32,80(F)
M
a2:B	W,E;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);a4:AI	E,E;X	a4

TEXT ·Fn5310(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+496(SB),E;f	G,E;D(E),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn5335(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$27991232,H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$27991288,H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$27991664,H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn5372(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	20(H),L;A(G)(L*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	L,36a;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn5371(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),E;A	36a,F;A$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn5425(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);Q$48,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),H
I	96(H),G;O(F)(G*1),F;K	F,F;U	a2;A	G,36a;Q$88,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:B	32(F),E;A	36a,F;A$0,(E)(F*1);a2:
M

TEXT ·Fn5428(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	80(H),G;B(E)(G*1),G;t	G,$-1;T	a0;Q$8,F;A$1,(E)(F*1)
M
a0:A	F,H;B	G,(E)(H*1);Q$8,F;A$4,(E)(F*1)
M

TEXT ·Fn5433(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A	H,F;A$5,S;A$27991664,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;T	a0;P	E,E
A E,r0+16(FP)
M
a0:
B	m+0(FP),F
B	32(F),F;A	E,G;A(G)(F*1),G;Q$8,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn5450(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),L;I	4(H),S;A(S)(L*1),S;A(L)(S*1),S;A(S)(L*1),H;I	864(H),S;A(S)(L*1),S;Q$120,S;f	S,L;D(L),L;B	64(E),S;t	S,L;AR	a3;B	56(E),S;AC$4,L;B(S)(L*1),W;B	8(S)(L*1),G;B	Ty7(SB),L;t	W,L;T	a2
B	E,m+0(FP)
B(G),F;As$-24;N	F;As$24
B	m+0(FP),F
J	40(F),$0;T	a0;B	E,H;B	F,E;B E,(d);B H,8a;N ·gcasmFwdFn13718(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:
A E,r0+16(FP)
M
a2:B	W,E;B	L,H;B	Ty1(SB),F;N	Tsig(SB);a3:N	Tbnd(SB);AI	E,E

TEXT ·Fn5487(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
D l3+28(FP),L
B	32(E),G;I	4(H),W;A(W)(G*1),W;I	16(W),Y;A(Y)(G*1),H;Q$20,W;A(W)(G*1),G;A	S,L;B	F,S;A	G,F;B E,(d);A H,8a;A F,12a;B S,16a;A L,24a;N ·gcasmFwdFn36692(SB);B 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+32(FP)
M
a0:B	32(G),F
A	l3+28(FP),G
A	G,G;B	E,(F)(G*1);BG$63,E
A E,r0+32(FP)
M

TEXT ·Fn5549(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	4(H),L;A(L)(G*1),L;I	12(L),W;A(W)(G*1),G;K	G,G;U	a0
B	E,m+0(FP)
A	S,l2+16(FP)
A	L,52a;A	G,F;A	S,H;B E,(d);A H,8a;B F,16a;N ·gcasmFwdFn11565(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),G;A	52a,L;Q$16,L;A(L)(G*1),F
A	l2+16(FP),H
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn5555(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),H;I	4(H),G;A(G)(F*1),F;K	F,F;U	a0;A	H,40a;A	G,44a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn22907(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	44a,G;A$0,(F)(G*1);A	40a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;A$1,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn5569(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-16(H),F;A	F,G;f	32(E),G;J(G),$0;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn5579(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn5571(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-12(H),G;A	G,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn36628(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn561(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(S),L;A(L)(G*1),L;A	L,68a;A	S,L;A(L)(G*1),G;A	G,64a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),H
A	l1+12(FP),F
A	E,S;A	68a,L;A	64a,W
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn11556(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M

TEXT ·Fn567(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);K	H,H;T	a1
B	E,m+0(FP)
A	F,H;A	S,F;P	S,S;A	S,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn566(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M
a1:B	32(E),F;I-8(H),G;A	G,G;A(F)(G*1),E
A E,r0+24(FP)
M

TEXT ·Fn5703(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);J	F,$1;U	a0;A$-1,E;X	a1;a0:
B	E,m+0(FP)
B	32(E),G;I	4(H),L;A(G)(L*1),H;A	S,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn36676(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a2;a1:
A E,r0+24(FP)
M
a2:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn5710(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	4(H),G;A(F)(G*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;A	H,32a;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;A	32a,H;B E,(d);A H,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;A	36a,G;A$0,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn573(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;X	a1;a0:B	32(E),F
A	l0+8(FP),H
a1:K	H,H;T	a2;P	F,F;X	a4;a2:A	H,G;A(F)(G*1),L;K	L,L;T	a3;P	F,F;X	a4;a3:I-1(L),S;A	S,(F)(G*1);I	8(H),G;A(F)(G*1),S;I	4(H),W;K	S,S;AN	DIB;O	DIB,S;J	L,$3;BH	R9B;O	R9B,Y;AE	Y,S;A	S,(F)(G*1);A(F)(W*1),G;I(G)(L*4),G;I-4(G),G;A	G,G;A(F)(G*1),F;a4:K	F,F;U	a5;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn20024(SB)
B	m+0(FP),E
J	40(E),$0;U	a0;X	a6;a5:B E,(d);A H,8a;N ·Fn19439(SB)
B	m+0(FP),F
J	40(F),$0;U	a7;a6:
M
a7:
M

TEXT ·Fn5748(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+504(SB),E;O(G)(E*1),E;Q$8,F;K	E,E;A$3,E;A$2,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn5818(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),H;I	269(H),L;O(F)(L*1),L;Ag$0,L;Ac	a0
B	E,m+0(FP)
B	G,32a;B E,(d);A H,8a;N ·gcasmFwdFn5828(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;B	32a,G;a0:A$0,(F)(G*1)
M
a1:
M

TEXT ·Fn5819(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	F,F;A(E)(F*1),F;I	269(F),G;O(E)(G*1),G;Ag$0,G;Ac	a0;Q$216,F;z(E)(F*1);a0:
M

TEXT ·Fn5830(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;A(F),H;A	H,36a;B E,(d);A H,8a;N ·gcasmFwdFn5829(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;B	32(E),F;A	36a,H;I	123(H),G;O(F)(G*1),F;Ag$0,F;Ac	a2;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a1;a0:
M
a1:
M
a2:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn5855(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(F)(G*1),G;I	122(G),H;O(F)(H*1),H;Ag$2,H;AS	a0;I	92(G),H;A(H)(F*1),H;K	H,H;T	a0;Q$96,G;A(G)(F*1),F;K	F,F;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:A$1,E
A E,r0+16(FP)
M

TEXT ·Fn5899(SB),$80-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);N ·gcasmFwdFn11445(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:A	E,52a;B	32(F),G;B	G,64a
A	l0+8(FP),L
A	L,L;B	L,56a;A(G)(L*1),G;A	E,H;A$128,S;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;N Hp331(SB);B	56a,G;A	52a,L;B	64a,W;A	L,(W)(G*1)
M

TEXT ·Fn5906(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
I	16(H),F;f	32(E),F;l(F),F;q$61440,F;J	F,$8192;A$0,E;A$8544340,G;AP	G,E;J	F,$4096;A$8894536,F;AP	F,E
A E,r0+16(FP)
M

TEXT ·Fn5914(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn14000(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;D	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5915(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn14001(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;D	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5916(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn14085(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;A	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5917(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn14086(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;A	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5922(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·Fn14003(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;D	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5923(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a1;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:
A	F,l1+12(FP)
B E,(d);N ·Fn14006(SB);D 8a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
I	8(G),H;A$4,(F)(H*1);A	G,G;D	E,H;B	H,(F)(G*1)
M

TEXT ·Fn5945(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$4,(G)(E*1);B	·_consts+512(SB),E;f	G,E;D(E),E;A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn5950(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37754(SB);D 16a,E;K	E,E;U	a1
B	m+0(FP),E
A	l2+16(FP),H
A	l3+20(FP),F
A$9516204,S;P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn11088(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:A$-1,E
A E,r0+24(FP)
M
a1:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn596(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	36(H),W;A(W)(G*1),W;K	W,W;U	a0
B	E,m+0(FP)
I	24(H),Y;A(Y)(G*1),G;A	W,H;A$311,S;A	F,L;A	G,F;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn18059(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn5979(SB),$168-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;T	a0;I	16(H),E;A(E)(G*1),E;Q$-4,E;A	E,E;A(E)(G*1),E;I	24(E),H;I	16(E),L;I	8(E),S;A	S,20a;A	E,E;B(H)(G*1),W;B(L)(G*1),Y;B(S)(G*1),R;B(E)(G*1),V;P	F,F;P	Z,Z;P	g,g;P	k,k;P	F,F;B	F,24a;X	a3;a0:
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a1
M
a1:
M
a2:BT	F;B	R,Y;B	S,R;A	20a,S;a3:B	·_consts+520(SB),S;B(S)(G*1),S;AT	F,S;q$1,S;K	S,S;U	a4;B	24a,S;AM	W,S;AM	Y,k;AM	R,g;AM	V,Z;X	a5;a4:B	24a,S;a5:B	S,24a;B	R,56a;AM	R,W;AM	V,Y;AC$17,R;AM	Y,R;AM	W,V;B	56a,S;AM	Y,S;BR$45,W;B	W,(G)(H*1);B	R,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	S,(G)(Y*1);t	F,$63;T	a2;B	24a,F;B	E,152a;P	E,E;B	E,104a;B	152a,E;X	a7;a6:BT	F;B	F,104a;B	96a,F;B	E,144a;B	S,E;B	R,S;B	E,R;B	144a,E;a7:B	F,96a;B	·_consts+528(SB),Y;B(Y)(G*1),Y;B	104a,F;AT	F,Y;q$1,Y;K	Y,Y;U	a8;B	96a,Y;AM	W,Y;AM	R,k;AM	S,g;AM	V,Z;X	a9;a8:B	96a,Y;a9:B	Y,96a;B	S,48a;AM	S,W;AM	V,R;AC$17,S;AM	R,S;AM	W,V;B	48a,Y;AM	Y,R;BR$45,W;B	W,(G)(H*1);B	S,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	R,(G)(Y*1);t	F,$63;T	a6;B	96a,F;B	E,136a;P	E,E;B	E,88a;B	136a,E;X	ab;aa:BT	F;B	F,88a;B	80a,F;B	E,128a;B	R,E;B	S,R;B	E,S;B	128a,E;ab:B	F,80a;B	·_consts+536(SB),Y;B(Y)(G*1),Y;B	88a,F;AT	F,Y;q$1,Y;K	Y,Y;U	ac;B	80a,Y;AM	W,Y;AM	S,k;AM	R,g;AM	V,Z;X	ad;ac:B	80a,Y;ad:B	Y,80a;B	R,40a;AM	R,W;AM	V,S;AC$17,R;AM	S,R;AM	W,V;B	40a,Y;AM	Y,S;BR$45,W;B	W,(G)(H*1);B	R,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	S,(G)(Y*1);t	F,$63;T	aa;B	80a,F;B	E,120a;P	E,E;B	E,72a;B	120a,E;X	af;ae:BT	F;B	F,72a;B	64a,F;B	E,112a;B	S,E;B	R,S;B	E,R;B	112a,E;af:B	F,64a;B	·_consts+544(SB),Y;B(Y)(G*1),Y;B	72a,F;AT	F,Y;q$1,Y;K	Y,Y;U	ag;B	64a,Y;AM	W,Y;AM	R,k;AM	S,g;AM	V,Z;X	ah;ag:B	64a,Y;ah:B	Y,64a;B	S,32a;AM	S,W;AM	V,R;AC$17,S;AM	R,S;AM	W,V;B	32a,Y;AM	Y,R;BR$45,W;B	W,(G)(H*1);B	S,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	R,(G)(Y*1);t	F,$63;T	ae;B	64a,F;B	F,(G)(H*1);B	k,(G)(L*1);B	g,(G)(Y*1);B	Z,(G)(E*1)
M

TEXT ·Fn5980(SB),$168-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;T	a0;I	16(H),E;A(E)(G*1),E;Q$-4,E;A	E,E;A(E)(G*1),E;I	24(E),H;I	16(E),L;I	8(E),S;A	S,20a;A	E,E;B(H)(G*1),W;B(L)(G*1),Y;B(S)(G*1),R;B(E)(G*1),V;P	F,F;P	Z,Z;P	g,g;P	k,k;P	F,F;B	F,24a;X	a3;a0:
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a1
M
a1:
M
a2:BT	F;B	R,Y;B	S,R;A	20a,S;a3:B	·_consts+552(SB),S;B(S)(G*1),S;AT	F,S;q$1,S;K	S,S;U	a4;B	24a,S;AM	W,S;AM	Y,k;AM	R,g;AM	V,Z;X	a5;a4:B	24a,S;a5:B	S,24a;B	R,56a;AM	R,W;AM	V,Y;AC$17,R;AM	Y,R;AM	W,V;B	56a,S;AM	Y,S;BR$45,W;B	W,(G)(H*1);B	R,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	S,(G)(Y*1);t	F,$63;T	a2;B	24a,F;B	E,152a;P	E,E;B	E,104a;B	152a,E;X	a7;a6:BT	F;B	F,104a;B	96a,F;B	E,144a;B	S,E;B	R,S;B	E,R;B	144a,E;a7:B	F,96a;B	·_consts+560(SB),Y;B(Y)(G*1),Y;B	104a,F;AT	F,Y;q$1,Y;K	Y,Y;U	a8;B	96a,Y;AM	W,Y;AM	R,k;AM	S,g;AM	V,Z;X	a9;a8:B	96a,Y;a9:B	Y,96a;B	S,48a;AM	S,W;AM	V,R;AC$17,S;AM	R,S;AM	W,V;B	48a,Y;AM	Y,R;BR$45,W;B	W,(G)(H*1);B	S,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	R,(G)(Y*1);t	F,$63;T	a6;B	96a,F;B	E,136a;P	E,E;B	E,88a;B	136a,E;X	ab;aa:BT	F;B	F,88a;B	80a,F;B	E,128a;B	R,E;B	S,R;B	E,S;B	128a,E;ab:B	F,80a;B	·_consts+568(SB),Y;B(Y)(G*1),Y;B	88a,F;AT	F,Y;q$1,Y;K	Y,Y;U	ac;B	80a,Y;AM	W,Y;AM	S,k;AM	R,g;AM	V,Z;X	ad;ac:B	80a,Y;ad:B	Y,80a;B	R,40a;AM	R,W;AM	V,S;AC$17,R;AM	S,R;AM	W,V;B	40a,Y;AM	Y,S;BR$45,W;B	W,(G)(H*1);B	R,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	S,(G)(Y*1);t	F,$63;T	aa;B	80a,F;B	E,120a;P	E,E;B	E,72a;B	120a,E;X	af;ae:BT	F;B	F,72a;B	64a,F;B	E,112a;B	S,E;B	R,S;B	E,R;B	112a,E;af:B	F,64a;B	·_consts+576(SB),Y;B(Y)(G*1),Y;B	72a,F;AT	F,Y;q$1,Y;K	Y,Y;U	ag;B	64a,Y;AM	W,Y;AM	R,k;AM	S,g;AM	V,Z;X	ah;ag:B	64a,Y;ah:B	Y,64a;B	S,32a;AM	S,W;AM	V,R;AC$17,S;AM	R,S;AM	W,V;B	32a,Y;AM	Y,R;BR$45,W;B	W,(G)(H*1);B	S,(G)(L*1);B	V,(G)(E*1);A	20a,Y;B	R,(G)(Y*1);t	F,$63;T	ae;B	64a,F;B	F,(G)(H*1);B	k,(G)(L*1);B	g,(G)(Y*1);B	Z,(G)(E*1)
M

TEXT ·Fn5983(SB),$48-12
C
B m+0(FP),E
B	32(E),G;f	·_consts+584(SB),G;A(G),F;K	F,F;U	a1
B	E,m+0(FP)
A$1,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+8(FP)
M
a0:
A E,r0+8(FP)
M
a1:P	E,E
A E,r0+8(FP)
M

TEXT ·Fn5993(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn5990(SB);s 8a,X0
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:B	32(F),E
A	l1+12(FP),F
I	8(F),G;A$5,(E)(G*1);A	F,F;s	X0,(E)(F*1)
M

TEXT ·Fn5996(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$4,(G)(E*1);A	F,E;B$2147483647,(G)(E*1)
M

TEXT ·Fn6005(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;O(F)(G*1),G;J	G,$1;T	a0
A	H,l0+8(FP)
I-12(H),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn6006(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;f	·_consts+592(SB),F;A(F),H;A$-1,(F);J	H,$-1;U	a0;B E,(d);A H,8a;N ·gcasmFwdFn14042(SB);D 16a,E;a0:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn602(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+56(SB),R;A(R)(G*1),L;B	·_consts+64(SB),R;A(R)(G*1),W;P	F,F;A	F,S;A$134,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn19134(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn603(SB),$80-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;B	·_consts+56(SB),Y;A(Y)(G*1),L;B	·_consts+64(SB),Y;A(Y)(G*1),W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn19136(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn6041(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;I	28(H),G;A(F)(G*1),G;K	G,G;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+600(SB),E;w$0,(F)(E*1);B	·_consts+608(SB),E;w$0,(F)(E*1)
M

TEXT ·Fn6052(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	20(H),G;A(G)(F*1),H;K	H,H;U	a0
B	E,m+0(FP)
A	G,36a;B E,(d);A H,8a;N ·gcasmFwdFn13518(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;A	36a,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a0:
M
a1:
M

TEXT ·Fn6349(SB),$80-44
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
D l6+32(FP),R
D l7+36(FP),V
c	AL,(E);A	S,H;A	R,F;A	W,S;A$9844351,W;P	Y,Y;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;N ·gcasmFwdFn6514(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+40(FP)
M
a0:B	32(G),F
A	l5+28(FP),G
A	G,G;A	E,(F)(G*1);P	E,E
A E,r0+40(FP)
M

TEXT ·Fn6541(SB),$80-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
K	W,W;T	a0;A	L,H;A	H,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn6496(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+32(FP)
M
a0:A	F,H;A	S,F;A	L,S;A$1,L;A$2,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn6498(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+32(FP)
M
a2:
A E,r0+32(FP)
M

TEXT ·Fn6591(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	152(H),G;A(F)(G*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A	G,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),E
A	l0+8(FP),F
Q$160,F;A$0,(E)(F*1);A	36a,F;B$0,(E)(F*1);a0:
M
a1:
M

TEXT ·Fn6602(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;T	a0;P	E,E
A E,r0+24(FP)
M
a0:
B	m+0(FP),F
B	32(F),F;I	8(E),G;O(F)(G*1),F;J	F,$7;A$0,F;AP	E,F;A	F,E
A E,r0+24(FP)
M

TEXT ·Fn6606(SB),$64-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
c	AL,(E);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;U	a0;A	E,H
B	m+0(FP),E
B E,(d);A H,8a;N ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F
A	l3+20(FP),G
A	G,G;w	AL,(F)(G*1);a0:
M
a1:
M

TEXT ·Fn6610(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;U	a0;A	E,H
A	l3+20(FP),F
A	l4+24(FP),S
B	m+0(FP),E
B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn6482(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn6625(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;A	H,L;A(G)(L*1),H;K	H,H;U	a0
B	E,m+0(FP)
B	L,32a;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn6967(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),F;B	32a,G;A$0,(F)(G*1);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn684(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
A	H,F;f	32(E),F;O(F),F;K	F,F;T	a0;P	E,E
A E,r0+16(FP)
M
a0:z	H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;z	E
A E,r0+16(FP)
M

TEXT ·Fn6862(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	16(H),G;A(G)(E*1),G;Q$-83320,G;A	G,G;A(G)(E*1),G;Q$148,G;f	E,G;v(G),G;I	8(F),H;A$4,(E)(H*1);A	F,F;B	G,(E)(F*1)
M

TEXT ·Fn6867(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),L;Q$-83320,L;A	L,W;A(W)(G*1),S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn6470(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn6868(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),L;Q$-83320,L;A	L,W;A(W)(G*1),S;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn6471(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn6871(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),W;Q$-83320,W;A	W,W;A(W)(G*1),S;B	·_consts+616(SB),W;A(W)(G*1),L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn6474(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn6873(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	16(H),W;A(W)(G*1),W;Q$-83320,W;A	W,W;A(W)(G*1),S;B	·_consts+616(SB),W;A(W)(G*1),L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn6476(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn692(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,H;A(H)(G*1),H;Q$24,H;A(G)(H*1),H;K	H,H;U	a0;P	F,F;X	a1;a0:A	F,F;A(F)(G*1),H;I-1(H),L;A	L,(G)(F*1);J	H,$1;A$3,F;A$1,G;n	G,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn6953(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;B	·_consts+624(SB),W;Q	H,W;A(W)(G*1),W;B	·_consts+632(SB),Y;Q	H,Y;A(Y)(G*1),Y;I	82006(H),R;B	·_consts+640(SB),V;Q	H,V;B(G)(V*1),L;K	F,F;A$0,S;n	R,S;A	W,H;A	Y,F;B E,(d);A H,8a;A F,12a;A S,16a;B L,24a;N ·gcasmFwdFn6954(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:
A E,r0+16(FP)
M

TEXT ·Fn696(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+72(SB),G;A(F)(G*1),G;J	G,H;U	a1
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn673(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+80(SB),E;w$0,(F)(E*1)
M

TEXT ·Fn6964(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	8(H),G;f	32(E),G;z(G);Q$24,H;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn6986(SB),$72-24
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
K	L,L;T	a0;A	S,H;A	H,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn6976(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A	F,H;A	S,F;A$1,S;A$5284,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn6982(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn7033(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	H,G;A(G)(E*1),H;A	F,F;A(F)(E*1),L;A	L,(E)(G*1);A	H,(E)(F*1)
M

TEXT ·Fn7090(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-32,E;A	E,E;A(E)(G*1),E;Q$48,E;A(E)(G*1),E;Q$8,F;K	E,E;A$3,E;A$2,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn720(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+88(SB),E;A(G)(E*1),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn724(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;f	·_consts+88(SB),G;A$0,(G);A$335,H;A$336,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn667(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:B	32(G),F;f	·_consts+96(SB),F;A	E,(F);K	E,E;A$-1,E;A$0,F;n	F,E
A E,r0+16(FP)
M

TEXT ·Fn729(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);J	H,$15;AG	a0;D	H,F;A$1,G;y	F,G;K$62459,G;T	a3;J	H,$10;U	a2;J	H,$11;U	a1;a0:A$-34,F;X	a4;a1:A$17,F;X	a4;a2:B	32(E),F;f	·_consts+104(SB),F;A(F),H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;I	1(E),F
B	m+0(FP),E
X	a4;a3:A$4,F;a4:I	1(F),H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E;A	E,44a
B	m+0(FP),F
B	32(F),G;K	E,E;U	aj
A	l0+8(FP),L
D	L,L;t	L,$15;AG	ai;AF ·Fn729_jt170(SB),H;X(H)(L*8);AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x8F057331;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x70FA8CCE;X a5;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x84C51615;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7B3AE9EA;X af;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x9D4CE18B;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x62B31E74;X ai;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x8F033F0D;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x70FCC0F2;X a6;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x80F272F8;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7F0D8D07;X a7;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x80F585B5;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7F0A7A4A;X a8;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x80FAAFB3;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7F05504C;X a9;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x8100E991;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7EFF166E;X aa;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x8103FC4E;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7EFC03B1;X ab;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x80DB9010;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7F246FEF;X ac;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x84BCD95A;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7B4326A5;X ad;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x84CB4927;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7B34B6D8;X ae;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x84AB3BA0;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x7B54C45F;X ag;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x9D49EBB1;AQ$0x0F;AQ$0x1F;AQ$0x80;Aw$0x62B6144E;X ah;a5:A	E,L;A$1,(G)(L*1);P	G,G;X	ap;a6:A	E,L;A$2,(G)(L*1);P	G,G;X	ap;a7:A	E,L;A$10000000,(G)(L*1);P	G,G;X	ap;a8:A	E,L;A$2,(G)(L*1);P	G,G;X	ap;a9:A	E,L;A$250,(G)(L*1);P	G,G;X	ap;aa:A	E,L;A$10000000,(G)(L*1);P	G,G;X	ap;ab:A	E,L;A$1,(G)(L*1);P	G,G;X	ap;ac:B	·_consts+104(SB),L;A(G)(L*1),G;A	E,H;B	F,E;A	G,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn685(SB);D 16a,E;X	ao;ad:A	E,H;B	F,E;A$9373674,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn685(SB);D 16a,E;I	1(E),G;A	44a,E
B	m+0(FP),F
X	ap;ae:A	E,L;A$20000000,(G)(L*1);P	G,G;X	ap;af:A	E,L;A$0,(G)(L*1);P	G,G;X	ap;ag:A	E,L;A$1,(G)(L*1);P	G,G;X	ap;ah:A	E,L;A$1088,(G)(L*1);P	G,G;X	ap;ai:A$-34,G;X	ap;aj:
A	l0+8(FP),L
J	L,$15;AR	ak;A$-34,G;X	ap;ak:D	L,S;B	F,H;B	S,F;A$1,W;y	F,W;K$62459,W;U	al;B	H,F;A$4,G;X	ap;al:J	L,$10;U	an;J	L,$11;U	am;B	H,F;A$-34,G;X	ap;am:B	H,F;A$17,G;X	ap;an:B	·_consts+104(SB),F;A(G)(F*1),F;B	H,E;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E;ao:I	1(E),G;A	44a,E
B	m+0(FP),F
ap:K	G,G;U	aq
A E,r0+16(FP)
M
aq:A	E,H;B	F,E;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn7387(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn7350(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:B	32(F),F
A	l1+12(FP),G
Q$8,G;K	E,E;A$3,E;A$2,H;n	H,E;A	E,(F)(G*1)
M

TEXT ·Fn7390(SB),$32-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:
A	F,l1+12(FP)
B E,(d);N ·gcasmFwdFn7371(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:B	32(F),F
A	l1+12(FP),G
Q$8,G;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(F)(G*1)
M

TEXT ·Fn7393(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+648(SB),E;A(G)(E*1),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn7434(SB),$80-40
C
B m+0(FP),E
D l0+8(FP),H
B l1+16(FP),F
D l2+24(FP),S
B	32(E),G;A	H,L;A(L)(G*1),L;I	4(L),W;A(W)(G*1),H;Q$8,L;A(L)(G*1),S;B E,(d);A H,8a;B F,16a;A S,24a;N ·gcasmFwdFn7435(SB);D 32a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
B E,r0+32(FP)
M
a0:B	32(G),F
A	l2+24(FP),G
A	G,G;D	E,E;B	E,(F)(G*1)
B E,r0+32(FP)
M

TEXT ·Fn7482(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(G)(E*1),E;Q$-32,E;A	E,E;O(G)(E*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn7512(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
J	S,$6;T	a0
A	H,l0+8(FP)
A	F,l1+12(FP)
A	S,l2+16(FP)
A$6,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13564(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;U	a3;B	G,E
A	l1+12(FP),F
A	l0+8(FP),H
A	l2+16(FP),S
a0:B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn7479(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M
a3:P	E,E
A E,r0+24(FP)
M

TEXT ·Fn7528(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;B	·_consts+656(SB),L;O(L)(G*1),L;D	H,W;Ag$2,L;Ac	a0;B	·_consts+664(SB),L;A(G)(L*1),L;B	·_consts+672(SB),Y;A(Y)(G*1),Y;AE	H,Y;I(L)(Y*4),Y;A	Y,Y;A(Y)(G*1),Y;J	Y,$-1;T	a6;P	H,H;X	a5;a0:B	·_consts+680(SB),L;A(G)(L*1),L;t	L,W;AR	a1;B	·_consts+664(SB),L;y$4,H;Q(G)(L*1),H;I	8(H),L;O(L)(G*1),L;K	L,L;T	a5;a1:P	F,F;a2:K	F,F;T	a4
B	E,m+0(FP)
A$1,H;A$8857045,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),G
J	40(G),$0;U	a3;P	E,E
A E,r0+16(FP)
M
a3:P	E,E
A E,r0+16(FP)
M
a4:A	F,F;A(F)(G*1),E
A E,r0+16(FP)
M
a5:A	H,F;X	a2;a6:I(Y)(L*1),R;I	16(R),R;A	R,R;B(G)(R*1),R;I(Y)(L*1),V;t	R,W;T	a7;I(Y)(L*1),R;I	24(R),R;A	R,R;A(G)(R*1),R;K	R,R;U	a8;a7:I(Y)(L*1),Y;I	12(Y),Y;A	Y,Y;A(Y)(G*1),Y;J	Y,$-1;T	a6;P	H,H;X	a5;a8:A	V,F;X	a2

TEXT ·Fn7631(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;K	H,H;U	a2
B	E,m+0(FP)
A	H,G;A(G)(F*1),F;K	F,F;U	a0;A	H,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn7632(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;K	H,H;U	a1;A	H,G;A(G)(F*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB);a1:
M

TEXT ·Fn764(SB),$80-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	4(H),G;A(G)(F*1),G;Q$8,G;A(G)(F*1),F;A	F,68a;B E,(d);A H,8a;N ·Fn23011(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G;I	16(E),Y;B$0,(G)(Y*1);A	68a,H;Q$52,H;B	F,E;P	F,F;A	F,S
A	l0+8(FP),L
A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn761(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn7670(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;I	12(H),G;A(G)(F*1),F;K	F,F;U	a0;A	H,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7679(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;A(G)(F*1),H;I	12(H),G;A(G)(F*1),F;K	F,F;U	a0
B	E,m+0(FP)
A	H,36a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,H;a0:B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn7694(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(G)(F*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7695(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn7705(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7697(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn9589(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7699(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
B	G,32a;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn7666(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7755(SB),$96-32
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
A	80(E),G;A	G,84a;Q$-16,G;A	G,80(E);A	Y,R;A	W,Y;A	L,W;A	S,L;A	F,S;A	H,F;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;A Y,28a;A R,32a;N ·gcasmFwdFn7728(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	84a,E;A	E,80(G)
M

TEXT ·Fn7765(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I-8(H),G;A	G,G;A(G)(F*1),G;K	G,G;U	a0;A	G,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),H
a0:I-12(H),G;A	G,G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn7766(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;f	·_consts+688(SB),F;J(F),$0;U	a0
B	E,m+0(FP)
A$27998536,H;B E,(d);A H,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;f	·_consts+688(SB),F;A$0,(F);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn7767(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),F;f	·_consts+696(SB),F;A(F),H;K	H,H;U	a0
B	E,m+0(FP)
B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),F;f	·_consts+696(SB),F;A$0,(F);a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn7831(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);N ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G
A	l1+12(FP),W
I	8(W),Y;A$775,(G)(Y*1);A	W,Y;A	E,(G)(Y*1);B	F,E
A	l0+8(FP),H
A	W,F;A$23386208,S
A	l2+16(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn7832(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn7838(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);N ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G
A	l1+12(FP),W
I	8(W),Y;A$775,(G)(Y*1);A	W,Y;A	E,(G)(Y*1);B	F,E
A	l0+8(FP),H
A	W,F;A$23386896,S
A	l2+16(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn7832(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn7840(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);B E,(d);N ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G
A	l1+12(FP),W
I	8(W),Y;A$775,(G)(Y*1);A	W,Y;A	E,(G)(Y*1);B	F,E
A	l0+8(FP),H
A	W,F;A$23386976,S
A	l2+16(FP),L
B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn7832(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:
M
a1:
M

TEXT ·Fn7852(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),E;A	H,G;l(E)(G*1),G;I	8(F),H;A$4,(E)(H*1);A	F,F;A	G,H;y$8,G;r$8,H;AE	H,G;l	G,G;B	G,(E)(F*1)
M

TEXT ·Fn8069(SB),$72-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),Y;A(G)(Y*1),Y;K	Y,Y;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),Y;A(G)(Y*1),G;Q$-56,G;A	F,H;A	G,F;A$8465773,S;A$7,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn8065(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8070(SB),$72-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),Y;A(G)(Y*1),Y;K	Y,Y;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),Y;A(G)(Y*1),G;Q$-56,G;A	F,H;A	G,F;A$8465818,S;A$11,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn8065(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8156(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),G;f	32(E),G;J(G),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:P	H,H;A$8892423,F;A	H,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8170(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(G)(L*1),F;Q$16,H;Q$-4168,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8171(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8212(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	96(H),G;A(E)(G*1),G;Q$48,G;B(E)(G*1),G;I	8(F),H;A$4,(E)(H*1);A	F,F;B	G,(E)(F*1)
M

TEXT ·Fn8238(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(G)(E*1),E;Q$-20,E;A	E,E;A(E)(G*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn8255(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	80(H),G;A(F)(G*1),G;K	G,G;T	a0;P	E,E
A E,r0+16(FP)
M
a0:I	16(G),H;O(F)(H*1),F;Q$8,G;K	F,F;A$0,E;n	G,E
A E,r0+16(FP)
M

TEXT ·Fn8257(SB),$56-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),G;I	48(H),W;A(W)(G*1),W;Q$-24,W;A	W,W;A(W)(G*1),S;I	88(H),W;A(W)(G*1),L;I	80(H),G;I	84(H),F;A	G,H;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn8236(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:
M

TEXT ·Fn8293(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-16,E;A	E,E;A(E)(G*1),E;Q$16,E;A(E)(G*1),E;Q$8,F;K	E,E;A$3,E;A$2,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn8300(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;Q$16,H;B(H)(G*1),H;Q$16,F;B(F)(G*1),F;t	F,H;BH	CL;Az	DL;O	DL,G;O	CL,E;j	G,E
A E,r0+24(FP)
M

TEXT ·Fn8301(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;Q$16,H;s(G)(H*1),X0;Q$16,F;s(G)(F*1),X1;AU	X0,X1;A$1,F;A$-1,G;BB	G,F;AU	X1,X0;A$0,E;n	F,E;CMOVLPS	F,E
A E,r0+24(FP)
M

TEXT ·Fn8308(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-16,E;A	E,E;A(E)(G*1),E;Q$20,E;A(E)(G*1),E;Q$8,F;q$1,E;AE$2,E;A	E,(G)(F*1)
M

TEXT ·Fn8316(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-16,E;A	E,E;A(E)(G*1),E;Q$16,E;A(E)(G*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn8330(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I-16(H),L;A	L,L;A(L)(G*1),L;A	L,W;A(W)(G*1),W;A	F,F;A	W,(G)(F*1);I	16(L),F;A(F)(G*1),F;A	S,L;A	F,(G)(L*1);B E,(d);A H,8a;N ·gcasmFwdFn13540(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn8335(SB),$48-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I-16(H),L;A	L,L;A(L)(G*1),L;A	L,W;A(W)(G*1),W;A	F,F;A	W,(G)(F*1);I	16(L),F;A(F)(G*1),F;A	S,L;Q	F,F;A	F,(G)(L*1);B E,(d);A H,8a;N ·gcasmFwdFn13540(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;U	a0;P	E,E
A E,r0+24(FP)
M
a0:
A E,r0+24(FP)
M

TEXT ·Fn8337(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;I	9(H),F;O(E)(F*1),F;K	F,F;U	a0;A	H,F;A(E)(F*1),F;z(E)(F*1);a0:
M

TEXT ·Fn8342(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	48(H),G;A(G)(E*1),G;Q$-16,G;A	G,G;A(G)(E*1),G;Q$16,G;A(G)(E*1),G;I	8(F),H;A$4,(E)(H*1);A	F,F;AK	G;A	G,G;B	G,(E)(F*1)
M

TEXT ·Fn8348(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(G)(L*1),G;Q$-88,G;I	16(H),F;A	G,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8349(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8354(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(G)(L*1),G;Q$-88,G;I	16(H),F;A	G,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8350(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn843(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
I-32(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0;A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:Q$-88,H;B E,(d);A H,8a;N ·gcasmFwdFn15010(SB);D 16a,E
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a1:
M

TEXT ·Fn8435(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B	·_consts+704(SB),L;A(G)(L*1),H;A$8640822,F;P	S,S;B E,(d);A H,8a;A F,12a;B S,16a;N ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8436(SB),$64-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:B	·_consts+704(SB),L;A(G)(L*1),H;A$8640860,F;P	S,S;B E,(d);A H,8a;A F,12a;B S,16a;N ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn846(SB),$40-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A$9138593,H;B E,(d);A H,8a;N ·gcasmFwdFn11233(SB)
B	m+0(FP),E
J	40(E),$0;T	a0;A$9511208,H;B E,(d);A H,8a;N ·gcasmFwdFn11120(SB)
B	m+0(FP),E
J	40(E),$0;T	a0
A	l1+12(FP),H
A	l0+8(FP),F
B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13408(SB)
B	m+0(FP),G
J	40(G),$0;U	a1;a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8505(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(G)(L*1),H;Q$-88,H;A	F,S;A$1,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn8506(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8507(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(G)(L*1),H;Q$-88,H;A	F,S;A$2,F;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn8506(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn852(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);K	H,H;U	a2
B	E,m+0(FP)
B	32(E),F;I	68(H),G;A(F)(G*1),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn8524(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn8526(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8529(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);A$1,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn8526(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8531(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13683(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8532(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13680(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8533(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13681(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8534(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn13682(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8537(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8654(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8538(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8656(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8539(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8655(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8540(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8658(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8541(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8657(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8542(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8659(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8543(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8660(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8548(SB),$80-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),W;I-64(W),Y;A	Y,80(E);I	24(H),Y;A(Y)(G*1),Y;K	Y,Y;U	a0;I	16(Y),R;A(R)(G*1),R;Q$20,Y;B	E,L;B	G,S;A	W,G;A	R,W;A	Y,R;X	a5;a0:I	16(H),Y;B(Y)(G*1),Y;AO	Y,Y;Ak	a1;I-12(W),R;w$0,(G)(R*1);I-13(W),R;BE	Y;X	ag;a1:I-12(W),R;w$0,(G)(R*1);I-12(W),R;X	a3;a2:B	L,E;B	G,Y;B	S,G;a3:AK	R;A	R,V;B	E,L;B$-3689348814741910323,E;B	G,S;BD	Y;AT$3,G;AF(G)(G*1),Z;AF(Z)(Z*4),Z;B	Y,g;Am	Z,Y;AE$48,Y;w	R9B,(S)(V*1);t	g,$9;AG	a2;a4:A	W,G;j	R,W;Q$-12,W;a5:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,60a;I	24(F),Y;A(Y)(S*1),Y;K	Y,Y;T	a7;I	16(F),Y;B(Y)(S*1),Y;AO	Y,Y;Ak	a6;I-44(G),V;w$0,(S)(V*1);BE	Y;I-45(G),V;X	ae;a6:I-44(G),V;w$0,(S)(V*1);I-44(G),V;X	ab;a7:I	16(Y),V;A(V)(S*1),V;Q$20,Y;a8:B	L,64a;B	L,E;A	R,H;A	W,F;A	Y,S;A	V,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13679(SB);D 24a,E;Aq	E;B	64a,G;B	32(G),W;A	60a,Y;A	Y,80(G);K	E,E;T	a9
A	l0+8(FP),F
Q$12,F;A(F)(W*1),F
A	l1+12(FP),G
Q$12,G;A(G)(W*1),G;J	G,F;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a9:
A E,r0+16(FP)
M
aa:B	G,Y;A	g,G;ab:AK	V;A	V,Z;B$-3689348814741910323,E;A	G,g;BD	Y;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	Y,E;Am	k,Y;AE$48,Y;w	R9B,(S)(Z*1);t	E,$9;AG	aa;ac:j	V,g;I-44(g),Z;A	V,Y;A	Z,V;X	a8;ad:B	G,Y;A	g,G;ae:A	V,Z;AK	V;B$-3689348814741910323,E;A	G,g;BD	Y;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	Y,E;Am	k,Y;AE$48,Y;w	R9B,(S)(Z*1);t	E,$9;AG	ad;A	V,G;w$45,(S)(G*1);X	ac;af:B	L,E;B	G,Y;B	S,G;ag:A	R,V;AK	R;B	E,L;B$-3689348814741910323,E;B	G,S;BD	Y;AT$3,G;AF(G)(G*1),Z;AF(Z)(Z*4),Z;B	Y,g;Am	Z,Y;AE$48,Y;w	R9B,(S)(V*1);t	g,$9;AG	af;A	R,G;w$45,(S)(G*1);X	a4

TEXT ·Fn8550(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),Y;I-64(Y),R;A	R,80(E);I	24(F),R;A(R)(G*1),R;K	R,R;U	a0;I	16(R),V;A(V)(G*1),V;Q$20,R;B	E,L;B	G,S;A	Y,G;A	V,Y;A	R,V;X	a5;a0:I	16(F),R;B(R)(G*1),R;AO	R,R;Ak	a1;I-12(Y),V;w$0,(G)(V*1);I-13(Y),V;BE	R;X	ag;a1:I-12(Y),V;w$0,(G)(V*1);I-12(Y),V;X	a3;a2:B	L,E;B	G,R;B	S,G;a3:AK	V;A	V,Z;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	a2;a4:A	Y,G;j	V,Y;Q$-12,Y;a5:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,76a;I	24(H),R;A(R)(S*1),R;K	R,R;T	a7;I	16(H),R;B(R)(S*1),R;AO	R,R;Ak	a6;I-44(G),Z;w$0,(S)(Z*1);BE	R;I-45(G),Z;X	ae;a6:I-44(G),Z;w$0,(S)(Z*1);I-44(G),Z;X	ab;a7:I	16(R),Z;A(Z)(S*1),Z;Q$20,R;a8:B	L,80a;B	L,E;A	V,H;A	Y,F;A	R,S;A	Z,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn9360(SB);D 32a,E;B	80a,G;B	32(G),Y;A	76a,R;A	R,80(G);K	E,E;T	a9
A	l0+8(FP),F
Q$12,F;A(F)(Y*1),F
A	l1+12(FP),G
Q$12,G;A(G)(Y*1),G;J	G,F;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a9:
A E,r0+16(FP)
M
aa:B	G,R;A	W,G;ab:AK	Z;A	Z,g;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	aa;ac:j	Z,W;I-44(W),g;A	Z,R;A	g,Z;X	a8;ad:B	G,R;A	W,G;ae:A	Z,g;AK	Z;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	ad;A	Z,G;w$45,(S)(G*1);X	ac;af:B	L,E;B	G,R;B	S,G;ag:A	V,Z;AK	V;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	af;A	V,G;w$45,(S)(G*1);X	a4

TEXT ·Fn8551(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),Y;I-64(Y),R;A	R,80(E);I	24(F),R;A(R)(G*1),R;K	R,R;U	a0;I	16(R),V;A(V)(G*1),V;Q$20,R;B	E,L;B	G,S;A	Y,G;A	V,Y;A	R,V;X	a5;a0:I	16(F),R;B(R)(G*1),R;AO	R,R;Ak	a1;I-12(Y),V;w$0,(G)(V*1);I-13(Y),V;BE	R;X	ag;a1:I-12(Y),V;w$0,(G)(V*1);I-12(Y),V;X	a3;a2:B	L,E;B	G,R;B	S,G;a3:AK	V;A	V,Z;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	a2;a4:A	Y,G;j	V,Y;Q$-12,Y;a5:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,76a;I	24(H),R;A(R)(S*1),R;K	R,R;T	a7;I	16(H),R;B(R)(S*1),R;AO	R,R;Ak	a6;I-44(G),Z;w$0,(S)(Z*1);BE	R;I-45(G),Z;X	ae;a6:I-44(G),Z;w$0,(S)(Z*1);I-44(G),Z;X	ab;a7:I	16(R),Z;A(Z)(S*1),Z;Q$20,R;a8:B	L,80a;B	L,E;A	V,H;A	Y,F;A	R,S;A	Z,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn9360(SB);D 32a,E;B	80a,G;B	32(G),Y;A	76a,R;A	R,80(G);K	E,E;T	a9
A	l0+8(FP),F
Q$12,F;A(F)(Y*1),F
A	l1+12(FP),G
Q$12,G;A(G)(Y*1),G;J	G,F;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a9:
A E,r0+16(FP)
M
aa:B	G,R;A	W,G;ab:AK	Z;A	Z,g;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	aa;ac:j	Z,W;I-44(W),g;A	Z,R;A	g,Z;X	a8;ad:B	G,R;A	W,G;ae:A	Z,g;AK	Z;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	ad;A	Z,G;w$45,(S)(G*1);X	ac;af:B	L,E;B	G,R;B	S,G;ag:A	V,Z;AK	V;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	af;A	V,G;w$45,(S)(G*1);X	a4

TEXT ·Fn8558(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),Y;I-64(Y),R;A	R,80(E);I	24(H),R;A(R)(G*1),R;K	R,R;U	a0;I	16(R),V;A(V)(G*1),V;Q$20,R;B	E,L;B	G,S;A	Y,G;A	V,Y;A	R,V;X	a5;a0:I	16(H),R;B(R)(G*1),R;AO	R,R;Ak	a1;I-12(Y),V;w$0,(G)(V*1);I-13(Y),V;BE	R;X	ag;a1:I-12(Y),V;w$0,(G)(V*1);I-12(Y),V;X	a3;a2:B	L,E;B	G,R;B	S,G;a3:AK	V;A	V,Z;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	a2;a4:A	Y,G;j	V,Y;Q$-12,Y;a5:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,76a;I	24(F),R;A(R)(S*1),R;K	R,R;T	a7;I	16(F),R;B(R)(S*1),R;AO	R,R;Ak	a6;I-44(G),Z;w$0,(S)(Z*1);BE	R;I-45(G),Z;X	ae;a6:I-44(G),Z;w$0,(S)(Z*1);I-44(G),Z;X	ab;a7:I	16(R),Z;A(Z)(S*1),Z;Q$20,R;a8:B	L,80a;B	L,E;A	V,H;A	Y,F;A	R,S;A	Z,L;P	W,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn9360(SB);D 32a,E;B	80a,G;B	32(G),Y;A	76a,R;A	R,80(G);K	E,E;T	a9
A	l0+8(FP),F
Q$12,F;A(F)(Y*1),F
A	l1+12(FP),G
Q$12,G;A(G)(Y*1),G;J	G,F;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a9:
A E,r0+16(FP)
M
aa:B	G,R;A	W,G;ab:AK	Z;A	Z,g;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	aa;ac:j	Z,W;I-44(W),g;A	Z,R;A	g,Z;X	a8;ad:B	G,R;A	W,G;ae:A	Z,g;AK	Z;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	ad;A	Z,G;w$45,(S)(G*1);X	ac;af:B	L,E;B	G,R;B	S,G;ag:A	V,Z;AK	V;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	af;A	V,G;w$45,(S)(G*1);X	a4

TEXT ·Fn8559(SB),$96-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	80(E),Y;I-64(Y),R;A	R,80(E);I	24(H),R;A(R)(G*1),R;K	R,R;U	a0;I	16(R),V;A(V)(G*1),V;Q$20,R;B	E,L;B	G,S;A	Y,G;A	V,Y;A	R,V;X	a5;a0:I	16(H),R;B(R)(G*1),R;AO	R,R;Ak	a1;I-12(Y),V;w$0,(G)(V*1);I-13(Y),V;BE	R;X	ag;a1:I-12(Y),V;w$0,(G)(V*1);I-12(Y),V;X	a3;a2:B	L,E;B	G,R;B	S,G;a3:AK	V;A	V,Z;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	a2;a4:A	Y,G;j	V,Y;Q$-12,Y;a5:
A	H,l0+8(FP)
A	F,l1+12(FP)
A	G,76a;I	24(F),R;A(R)(S*1),R;K	R,R;T	a7;I	16(F),R;B(R)(S*1),R;AO	R,R;Ak	a6;I-44(G),Z;w$0,(S)(Z*1);BE	R;I-45(G),Z;X	ae;a6:I-44(G),Z;w$0,(S)(Z*1);I-44(G),Z;X	ab;a7:I	16(R),Z;A(Z)(S*1),Z;Q$20,R;a8:B	L,80a;B	L,E;A	V,H;A	Y,F;A	R,S;A	Z,L;A$1,W;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;A W,24a;N ·gcasmFwdFn9360(SB);D 32a,E;B	80a,G;B	32(G),Y;A	76a,R;A	R,80(G);K	E,E;T	a9
A	l0+8(FP),F
Q$12,F;A(F)(Y*1),F
A	l1+12(FP),G
Q$12,G;A(G)(Y*1),G;J	G,F;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a9:
A E,r0+16(FP)
M
aa:B	G,R;A	W,G;ab:AK	Z;A	Z,g;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	aa;ac:j	Z,W;I-44(W),g;A	Z,R;A	g,Z;X	a8;ad:B	G,R;A	W,G;ae:A	Z,g;AK	Z;B$-3689348814741910323,E;A	G,W;BD	R;AT$3,G;AF(G)(G*1),k;AF(k)(k*4),k;B	R,E;Am	k,R;AE$48,R;w	R10B,(S)(g*1);t	E,$9;AG	ad;A	Z,G;w$45,(S)(G*1);X	ac;af:B	L,E;B	G,R;B	S,G;ag:A	V,Z;AK	V;B	E,L;B$-3689348814741910323,E;B	G,S;BD	R;AT$3,G;AF(G)(G*1),g;AF(g)(g*4),g;B	R,k;Am	g,R;AE$48,R;w	R10B,(S)(Z*1);t	k,$9;AG	af;A	V,G;w$45,(S)(G*1);X	a4

TEXT ·Fn8563(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8565(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn8568(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn8569(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;K	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
Q$12,G;A(G)(F*1),G
A	l1+12(FP),H
Q$12,H;A(H)(F*1),F;J	F,G;Aa	CL;AZ	DL;O	DL,G;O	CL,E;j	G,E;a0:
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn865(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	76(H),G;f	32(E),G;O(G),G;J	G,$1;U	a1
B	E,m+0(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn866(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
I	76(H),G;f	32(E),G;O(G),G;J	G,$1;T	a0;A	F,H;A	S,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn11466(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1
A E,r0+24(FP)
M
a0:A	F,H;A	S,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn11465(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:P	E,E
A E,r0+24(FP)
M
a2:
A E,r0+24(FP)
M

TEXT ·Fn8724(SB),$64-8
C
B m+0(FP),E
B	32(E),G;f	·_consts+712(SB),G;A(G),H;K	H,H;U	a0
B	E,m+0(FP)
A$8708152,F;A$16,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13311(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn8738(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+720(SB),E;f	G,E;v(E),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn876(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn37806(SB);D 16a,E;K	E,E;U	a0;A	E,52a
B	m+0(FP),E
P	H,H;A$2,F;A$8809800,S;A	H,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;A	52a,F;K	F,F;a0:AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn877(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn37806(SB);D 16a,E;K	E,E;U	a0;A	E,52a
B	m+0(FP),E
P	H,H;A$2,F;A$8809875,S;A	H,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;A	52a,F;K	F,F;a0:AJ	CL;O	CL,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M

TEXT ·Fn882(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+112(SB),E;O(G)(E*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn8851(SB),$72-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
c	AL,(E);K	F,F;T	a0;P	G,G;X	a7;a0:B	32(E),G;I	16(F),W;A	W,60a;A(W)(G*1),G;J	G,$4;T	a1;I	20(F),H;A$4,F;A$8879606,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E;K	E,E;U	a6
B	m+0(FP),E
B	32(E),W;A	60a,Y;A(Y)(W*1),G
A	l1+12(FP),F
A	l3+20(FP),L
A	l2+16(FP),S
A	Y,W;a1:J	G,$3;T	a2;I	20(F),H;A$3,F;A$8578816,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E;K	E,E;U	a5
B	m+0(FP),E
B	32(E),W;A	60a,Y;A(Y)(W*1),G
A	l1+12(FP),F
A	l3+20(FP),L
A	l2+16(FP),S
a2:J	G,$2;T	a3;I	20(F),H;A$2,F;A$8746113,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E;K	E,E;U	a4
B	m+0(FP),E
A	l1+12(FP),F
a3:I	20(F),H;B E,(d);A H,8a;N ·gcasmFwdFn37968(SB);D 16a,E;K	E,E;AN	CL;O	CL,F
B	m+0(FP),E
A	l3+20(FP),L
A	l2+16(FP),S
A	F,G
A	l1+12(FP),F
X	a7;a4:
B	m+0(FP),E
A	l1+12(FP),F
A	l3+20(FP),L
A	l2+16(FP),S
A$1,G;X	a7;a5:
B	m+0(FP),E
A	l1+12(FP),F
A	l3+20(FP),L
A	l2+16(FP),S
A$1,G;X	a7;a6:
B	m+0(FP),E
A	l1+12(FP),F
A	l3+20(FP),L
A	l2+16(FP),S
A$1,G;a7:K	G,G;U	a8;A$8192,H;A$9042072,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),E
J	40(E),$0;T	a9
A	l1+12(FP),F
a8:A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn13417(SB);D 16a,E
A	l2+16(FP),F
A	l3+20(FP),G
Q	G,F;A	F,F
B	m+0(FP),G
f	32(G),F;w	AL,(F);P	E,E
A E,r0+32(FP)
M
a9:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn887(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;A	F,F;B(G)(F*1),H;A	S,L;f(G)(L*1),H;B	H,(G)(F*1);I	8(S),F;B	H,(G)(F*1);A$1,E
A E,r0+24(FP)
M

TEXT ·Fn8883(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:B	·_consts+728(SB),E;B(G)(E*1),E;I	8(F),H;A$4,(G)(H*1);A	F,F;B	E,(G)(F*1)
M

TEXT ·Fn890(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),G;I	8(S),H;B(H)(G*1),H;A	F,F;B(F)(G*1),L;A	S,S;B(G)(S*1),S;t	S,L;AJ	DIB;CMOVQEQ	H,L;B	L,(G)(F*1);O	DIB,E
A E,r0+24(FP)
M

TEXT ·Fn8977(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
I	28(H),F;f	32(E),F;J(F),$0;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:A$28000880,H;B E,(d);A H,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;U	a2;a1:
M
a2:B	32(F),E;f	·_consts+736(SB),E;A$0,(E)
M

TEXT ·Fn8994(SB),$40-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn8999(SB)
B	m+0(FP),F
J	40(F),$0;T	a2
A	l2+16(FP),G
AK	G;J	G,$1;AG	a0;B	32(F),F
A	l4+24(FP),W
I	8(W),G;A$15,(F)(G*1);X	a1;a0:A$28089048,W;a1:A	W,E
A E,r0+32(FP)
M
a2:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn8998(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);B E,(d);A H,8a;N ·gcasmFwdFn13602(SB);D 16a,E
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),F;I	20(E),G;A$28010152,(F)(G*1);I	24(E),G;A$0,(F)(G*1)
A	l0+8(FP),G
I	24(G),H;A(F)(H*1),H;K	H,H;U	a4;I	19(G),L;O(L)(F*1),L;Ag$1,L;AS	a0;I	216(G),L;A(L)(F*1),L;K	L,L;T	a1;a0:I	32(G),L;X	a2;a1:B	·_consts+744(SB),S;A(S)(F*1),S;Q	L,S;A	S,S;A(S)(F*1),L;a2:A	L,L;A(L)(F*1),L;A	H,S;y$4,H;A	G,G;O(F)(G*1),G;I	32(E),W;Q	L,H;J	G,$1;T	ab;A	S,G;q$3,S;K	S,S;T	a9;X	a5;a3:P	E,E
A E,r0+16(FP)
M
a4:
A E,r0+16(FP)
M
a5:AK	G;q$268435455,G;J	G,$3;AS	a7;X	a4;a6:Q$64,W;A	G,L;a7:I	8(L),G;B(F)(G*1),G;I	8(W),S;B	G,(F)(S*1);A	L,G;B(F)(G*1),G;A	W,S;B	G,(F)(S*1);I	24(L),G;A	G,G;B(F)(G*1),G;I	24(W),S;A	S,S;B	G,(F)(S*1);I	16(L),G;A	G,G;B(F)(G*1),G;I	16(W),S;A	S,S;B	G,(F)(S*1);I	40(L),G;A	G,G;B(F)(G*1),G;I	40(W),S;A	S,S;B	G,(F)(S*1);I	32(L),G;A	G,G;B(F)(G*1),G;I	32(W),S;A	S,S;B	G,(F)(S*1);I	48(L),G;A	G,G;B(F)(G*1),G;I	48(W),S;A	S,S;B	G,(F)(S*1);I	56(L),G;A	G,G;B(F)(G*1),G;I	56(W),S;A	S,S;B	G,(F)(S*1);I	64(L),G;J	G,H;T	a6;X	a4;a8:AK	S;a9:I	8(L),Y;B(F)(Y*1),Y;I	8(W),R;B	Y,(F)(R*1);A	L,Y;B(F)(Y*1),Y;A	W,R;B	Y,(F)(R*1);Q$16,W;Q$16,L;J	S,$1;T	a8;X	a5;aa:Q$16,W;A	G,L;ab:I	4(L),G;A	G,G;A(G)(F*1),G;A	L,S;A(S)(F*1),S;I	8(L),Y;A	Y,Y;A(Y)(F*1),Y;I	8(W),R;A	R,R;A	Y,(F)(R*1);I	4(W),R;A	R,R;A	G,(F)(R*1);A	W,G;A	S,(F)(G*1);K$65280,Y;U	ac;A	S,G;z(F)(G*1);ac:I	12(L),G;A	G,G;A(F)(G*1),G;I	12(W),S;A	S,S;A	G,(F)(S*1);I	16(L),G;J	G,H;T	aa;X	a4

TEXT ·Fn9005(SB),$48-8
C
B m+0(FP),E
B	32(E),G;f	·_consts+752(SB),G;J(G),$0;T	a0;A$9783789,H;A$8,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A$9843598,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn9008(SB),$48-8
C
B m+0(FP),E
B	32(E),G;f	·_consts+752(SB),G;J(G),$0;T	a0
B	E,m+0(FP)
A$9783798,H;A$9,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn9015(SB),$48-8
C
B m+0(FP),E
B	32(E),G;f	·_consts+752(SB),G;J(G),$0;T	a0;A$9790392,H;A$7,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;T	a1
M
a0:A$9836849,H;A$76,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn10962(SB);D 16a,E
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn9037(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(L)(G*1),L;Q$-52,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9038(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn9039(SB),$40-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a0;B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;T	a1
M
a0:I	16(H),L;A(L)(G*1),L;Q$-48,L;A	L,L;A(L)(G*1),H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9038(SB)
B	m+0(FP),G
J	40(G),$0;U	a2;a1:
M
a2:
M

TEXT ·Fn9042(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(G)(L*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(G)(E*1),E;Q$-24,E;A	E,E;O(G)(E*1),E;Q$8,F;K	E,E;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn9052(SB),$56-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	F,G;f	32(E),G;O(G),G;J	G,$2;T	a1
B	E,m+0(FP)
A$1,H;A$8586985,F;P	S,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),G
J	40(G),$0;T	a0;N Hp14(SB);X	a2;a0:P	E,E
A E,r0+16(FP)
M
a1:P	E,E
A E,r0+16(FP)
M
a2:X	a2

TEXT ·Fn9103(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;Q$28,H;A(G)(H*1),H;K	H,H;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	8(F),E;A$5,(G)(E*1);A	F,E;B$4614256656552045848,F;B	F,(G)(E*1)
M

TEXT ·Fn9137(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;I	16(H),F;B$1167088121787636990,G;B	G,(E)(F*1);I	8(H),F;B$-1167088121787636991,G;B	G,(E)(F*1);A	H,F;B$0,(E)(F*1)
M

TEXT ·Fn920(SB),$56-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
c	AL,(E);K	H,H;U	a0;B	32(E),G;I	12(H),L;A(G)(L*1),S;K	S,S;T	a0
B	E,m+0(FP)
A	F,l1+12(FP)
A	L,44a;P	H,H;X	a2;a0:
M
a1:Q$16,H;a2:B	·_consts+120(SB),S;Q	H,S;A(G)(S*1),S;K	S,S;U	a3;A	H,40a;A	S,H;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;K	E,E;U	a4;B	G,E
A	l1+12(FP),F
A	40a,H;B	L,G;A	44a,L;a3:J	H,$240;T	a1;P	E,E;X	a5;a4:A	40a,E;Q$27969728,E;B	L,G;A	44a,L;a5:A	E,(G)(L*1);X	a0

TEXT ·Fn929(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A(G)(F*1),L;I-1(L),S;A	S,(F)(G*1);A	H,G;A(G)(F*1),G;I(G)(L*4),G;I-4(G),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
M

TEXT ·Fn9396(SB),$56-36
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
D l3+20(FP),L
D l4+24(FP),W
D l5+28(FP),Y
I	16(F),G;f	32(E),G;J(G),$0;U	a0
A	F,l1+12(FP)
A$8729643,H;A$8192,F;A$9043226,S;P	L,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l1+12(FP),F
a0:A	F,H;A$1,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9397(SB)
B	m+0(FP),G
J	40(G),$0;T	a1;P	E,E
A E,r0+32(FP)
M
a1:P	E,E
A E,r0+32(FP)
M

TEXT ·Fn9402(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
A	80(E),S;A	S,60a;I-16(S),G;A	G,80(E);AK	S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn9401(SB);D 24a,E
B	m+0(FP),G
J	40(G),$0;U	a0;P	E,E
A E,r0+16(FP)
M
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
M

TEXT ·Fn9474(SB),$64-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
c	AL,(E);A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),F
A	l1+12(FP),G
A	F,L;P	G,F
B	m+0(FP),S
B	32(S),W;K$3,F;U	a0
A	l2+16(FP),Y
A	Y,Z;A	L,V;A	G,R;X	ag;a0:
A	l2+16(FP),Y
K	Y,Y;AN	R10B;O	R10B,R;K$3,G;T	a1;A	R,G;A	L,V;A	Y,Z
A	l1+12(FP),R
X	a9;a1:K	Y,Y;T	a2;A	R,G;A	L,V;A	Y,Z
A	l1+12(FP),R
X	a9;a2:A	G,R;O(W)(R*1),R;A	L,V;w	R10B,(W)(V*1);K	R,R;U	aa;I	1(G),R;I	1(L),V;I-1(Y),Z;K$3,R;U	a3;J	Y,$1;T	a4;a3:J	Y,$1;AN	DL;O	DL,G;X	a9;a4:A	R,R;O(W)(R*1),R;A	V,g;w	R10B,(W)(g*1);K	R,R;U	ab;I	2(G),R;I	2(L),V;I-2(Y),Z;K$3,R;U	a5;J	Y,$2;T	a6;a5:J	Y,$2;AN	DL;O	DL,G;X	a9;a6:A	R,R;O(W)(R*1),R;A	V,g;w	R10B,(W)(g*1);K	R,R;U	ab;I	3(G),R;I	3(L),V;I-3(Y),Z;K$3,R;U	a7;J	Y,$3;T	a8;a7:J	Y,$3;AN	DL;O	DL,G;X	a9;a8:A	R,R;O(W)(R*1),R;A	V,g;w	R10B,(W)(g*1);K	R,R;U	ab;I-4(Y),V;I	4(L),H;I	4(G),F;J	Y,$4;AN	DL;O	DL,R;A	R,G;A	V,Z;A	F,R;A	H,V;a9:K	G,G;U	ad;A	R,G;O(W)(G*1),G;K	G,G;U	ab;J	Z,$4;Ac	ag;X	af;aa:A	Y,Z;A	L,V;ab:K	Z,Z;U	ac;A	E,52a;B	S,E;A	V,H;P	F,F;A	Z,S;B E,(d);A H,8a;A F,12a;A S,16a;N Hp36(SB);A	52a,E
A	l0+8(FP),L
A	l2+16(FP),Y
ac:J	E,Y;BI	E,Y;I(Y)(L*1),E
A E,r0+24(FP)
M
ad:P	Z,Z;X	ab;ae:A	G,Z;af:A	R,G;A(W)(G*1),G;I-16843008(G),g;Aq	g;AE	G,g;q$-2139062144,g;J	g,$-2139062144;T	ai;A	V,g;A	G,(W)(g*1);I-4(Z),G;Q$4,V;Q$4,R;J	G,$3;AG	ae;A	G,Z;ag:K	Z,Z;T	ai;X	ad;ah:AK	Z;z	R;A	G,V;ai:A	R,G;O(W)(G*1),G;A	V,g;w	DL,(W)(g*1);K	G,G;U	ab;I	1(V),G;J	Z,$1;T	ah;A	G,V;X	ad

TEXT ·Fn9502(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
I-8(H),F;A	F,F;f	32(E),F;A(F),F;K	F,F;U	a0
A	H,l0+8(FP)
A	F,H;B E,(d);A H,8a;N ·gcasmFwdFn14136(SB)
B	m+0(FP),E
A	l0+8(FP),H
a0:B E,(d);A H,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),F
J	40(F),$0;U	a1
M
a1:
M

TEXT ·Fn9524(SB),$72-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;f	·_consts+760(SB),G;A(G),H;A$8451976,F;A$17,S;B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn13251(SB);D 24a,E
B	m+0(FP),G
B	32(G),L;K	E,E;T	a0;P	W,W;X	a3;a0:A	E,W;A(W)(L*1),W;I	38(W),Y;O(L)(Y*1),Y;K	Y,Y;U	a1;A$24,E;X	a2;a1:A$20,E;a2:Q	E,W;A	W,W;A(W)(L*1),W;B	·_consts+768(SB),Y;A(Y)(L*1),Y;K	W,W;T	a3;A	Y,W;a3:K	W,W;T	a4;P	F,F;X	ab;a4:A	W,56a;I	16(W),Y;A	Y,60a;A(Y)(L*1),R;J	R,$4;T	a5;I	20(W),H;B	G,E;A$4,F;A$8879606,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E
B	m+0(FP),G
B	32(G),W;K	E,E;U	aa;A	60a,Y;A(Y)(W*1),R;A	56a,W;a5:J	R,$3;T	a6;I	20(W),H;B	G,E;A$3,F;A$8578816,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E
B	m+0(FP),G
B	32(G),W;K	E,E;U	a9;A	60a,Y;A(Y)(W*1),R;A	56a,W;a6:J	R,$2;T	a7;I	20(W),H;B	G,E;A$2,F;A$8746113,S;A	F,L;B E,(d);A H,8a;A F,12a;A S,16a;A L,20a;N ·gcasmFwdFn13678(SB);D 24a,E;K	E,E;U	a8
B	m+0(FP),G
A	56a,W;a7:I	20(W),H;B	G,E;B E,(d);A H,8a;N ·gcasmFwdFn37968(SB);D 16a,E
B	m+0(FP),F
B	32(F),L;K	E,E;AN	CL;O	CL,F;X	ab;a8:
B	m+0(FP),G
B	32(G),L;A$1,F;X	ab;a9:A$1,F;B	W,L;X	ab;aa:A$1,F;B	W,L;ab:f	·_consts+776(SB),L;w	CL,(L);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn9586(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-260(H),F;J	F,$151;AG	a0;B	32(E),F;B	·_consts+784(SB),G;I(G)(H*4),G;I-1040(G),G;A	G,G;A(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn9635(SB),$24-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;I	28(H),L;A(L)(G*1),L;K	L,L;U	a1
B	E,m+0(FP)
B E,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),F
J	40(F),$0;U	a0
M
a0:
M
a1:I	16(H),E;A(E)(G*1),E;Q$-4,E;A	E,E;A(E)(G*1),E;Q$8,E;A(E)(G*1),E;Q$8,F;J	E,$1;A$2,E;A$3,H;n	H,E;A	E,(G)(F*1)
M

TEXT ·Fn9688(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
K	H,H;U	a0
B	E,m+0(FP)
A	H,l0+8(FP)
A$23633176,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9780(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
Q$84,H;A$23633176,F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn9780(SB)
B	m+0(FP),E
J	40(E),$0;T	a1
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;T	a1;a0:
M
a1:
M

TEXT ·Fn9723(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;I	50(H),G;O(F)(G*1),G;J	G,$1;T	a0;I	48(H),G;l(F)(G*1),G;A	S,H;B	G,(F)(H*1);A$4,E;X	a1;a0:A$1,E;a1:I	8(S),G;A	E,(F)(G*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn9734(SB),$0-28
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
B	32(E),F;I	16(H),G;l(F)(G*1),G;AO	G,G;T	a0;A$1,E;X	a1;a0:A	S,H;B	G,(F)(H*1);A$4,E;a1:I	8(S),G;A	E,(F)(G*1);P	E,E
A E,r0+24(FP)
M

TEXT ·Fn9745(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-48(H),F;O	CL,F;J	F,$54;AG	a0;B	32(E),G;B	·_consts+792(SB),H;Q	H,F;O(G)(F*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn9757(SB),$0-16
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),E;A	H,G;O(E)(G*1),L;J	L,$2;AG	a0;I	1(L),S;w	DIB,(E)(G*1);I(L)(H*1),G;I	1(G),G;A	G,G;w	CL,(E)(G*1);a0:
M

TEXT ·Fn9772(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);I-45(H),F;J	F,$81;AG	a0;B	32(E),F;B	·_consts+800(SB),G;I(G)(H*1),G;I-45(G),G;A	G,G;O(F)(G*1),F;X	a1;a0:P	F,F;a1:A	F,E
A E,r0+16(FP)
M

TEXT ·Fn9817(SB),$48-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+808(SB),G;A(G)(F*1),G;J	G,$-1;T	a5;B	·_consts+816(SB),G;A(F)(G*1),G;J	G,$1;AY	a0;A$1,L;X	a2;a0:B	·_consts+824(SB),G;A(G)(F*1),G;K	G,G;T	a1;A$1,L;X	a2;a1:I	20(G),L;A	L,L;A(L)(F*1),L;K	L,L;Ak	a2;Q$28,G;O(F)(G*1),G;J	G,$1;U	a3;A$1,L;a2:
B	E,m+0(FP)
A	L,H;B E,(d);A H,8a;N ·gcasmFwdFn37767(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;X	a4;a3:B	·_consts+832(SB),G;A$8,(F)(G*1);P	E,E;a4:f	·_consts+808(SB),F;A	E,(F);X	a6;a5:A	G,E;a6:
A E,r0+8(FP)
M

TEXT ·Fn9819(SB),$0-20
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;B	·_consts+840(SB),G;A(F)(G*1),G;B	·_consts+848(SB),H;A	G,(F)(H*1);B	·_consts+840(SB),G;A$7588,(F)(G*1);P	E,E
A E,r0+16(FP)
M

TEXT ·Fn9875(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),E;K$96,E;T	a0;AE$32,E;A	E,(F);a0:
M

TEXT ·Fn9876(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
I	4(H),F;f	32(E),F;A(F),E;A	E,G;q$96,E;J	E,$32;T	a0;q$-97,G;A	G,(F);a0:
M

TEXT ·Fn9878(SB),$48-12
C
B m+0(FP),E
c	AL,(E);A$16,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;I	8(E),G;B$0,(F)(G*1);A	E,G;B$0,(F)(G*1)
A E,r0+8(FP)
M

TEXT ·Fn9879(SB),$40-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;I	8(H),G;A$0,(F)(G*1);A	H,G;B$0,(F)(G*1);I	12(H),G;A(F)(G*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),H
B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
M

TEXT ·Fn9910(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
B	32(E),G;A	H,L;A(L)(G*1),L;A(L)(G*1),L;Q$8,L;A(L)(G*1),H;A	F,L;A(L)(G*1),L;A(L)(G*1),L;Q$8,L;A(L)(G*1),F;B E,(d);A H,8a;A F,12a;N ·gcasmFwdFn37990(SB);D 16a,E
A E,r0+16(FP)
M

TEXT ·Fn9911(SB),$0-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),E;B	·_consts+856(SB),F;A	H,(E)(F*1);I	16(H),F;B	·_consts+864(SB),G;K	H,H;A$0,H;n	F,H;A	H,(E)(G*1)
M

TEXT ·Fn9917(SB),$0-12
C
B m+0(FP),E
B	32(E),F;B	·_consts+872(SB),G;A(F)(G*1),G;K	G,G;T	a0;P	E,E
A E,r0+8(FP)
M
a0:A	G,H;O(F)(H*1),F;K	F,F;A$0,E;n	G,E
A E,r0+8(FP)
M

TEXT ·Fn992(SB),$48-12
C
B m+0(FP),E
D l0+8(FP),H
B	32(E),F;A	H,G;B	G,32a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$4,G;A	G,G;B	G,32a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$8,G;A	G,G;B	G,32a;A(G)(F*1),H;B E,(d);A H,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),G
Q$16,G;B$0,(F)(G*1)
M

TEXT ·Fn9921(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$16,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;I	8(E),G
A	l0+8(FP),L
A	L,(F)(G*1);I	12(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1)
A E,r0+16(FP)
M

TEXT ·Fn9948(SB),$64-20
C
B m+0(FP),E
D l0+8(FP),H
D l1+12(FP),F
D l2+16(FP),S
A	80(E),G;A	G,52a;I-16(G),L;Q$-4,G;f	32(E),G;A	L,80(E);A	S,(G);B E,(d);A H,8a;A F,12a;A S,16a;N ·gcasmFwdFn9947(SB)
B	m+0(FP),G
J	40(G),$0;U	a0
M
a0:A	52a,E;A	E,80(G)
M

TEXT ·Fn9951(SB),$48-12
C
B m+0(FP),E
c	AL,(E);A$20,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;I	16(E),G;w$0,(F)(G*1);I	8(E),G;B$4294967296,L;B	L,(F)(G*1);A	E,G;B$0,(F)(G*1)
A E,r0+8(FP)
M

TEXT ·Fn9992(SB),$48-20
C
B m+0(FP),E
D l0+8(FP),H
c	AL,(E);A$24,H;B E,(d);A H,8a;N ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;I	4(E),G;B$0,(F)(G*1);A	E,G
A	l0+8(FP),L
A	L,(F)(G*1);I	12(E),G;B$0,(F)(G*1);I	20(E),G;A$0,(F)(G*1)
A E,r0+16(FP)
M

DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c000000000000000+0(SB)/8,$0xc000000000000000
GLOBL ·gcf64_c000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7f00000000000000+0(SB)/8,$0x7f00000000000000
GLOBL ·gcf64_7f00000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0010000000000000+0(SB)/8,$0x0010000000000000
GLOBL ·gcf64_0010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe9884540000000+0(SB)/8,$0x3fe9884540000000
GLOBL ·gcf64_3fe9884540000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_461c4000+0(SB)/4,$0x461c4000
GLOBL ·gcf32_461c4000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3e000000+0(SB)/4,$0x3e000000
GLOBL ·gcf32_3e000000(SB),RODATA|NOPTR,$4
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_beb0c6f7a0b5ed8d+0(SB)/8,$0xbeb0c6f7a0b5ed8d
GLOBL ·gcf64_beb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_4014000000000000+0(SB)/8,$0x4014000000000000
GLOBL ·gcf64_4014000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf747ae147ae147b+0(SB)/8,$0xbf747ae147ae147b
GLOBL ·gcf64_bf747ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd0000000000000+0(SB)/8,$0xbfd0000000000000
GLOBL ·gcf64_bfd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe8000000000000+0(SB)/8,$0x3fe8000000000000
GLOBL ·gcf64_3fe8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4010000000000000+0(SB)/8,$0x4010000000000000
GLOBL ·gcf64_4010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4096e00000000000+0(SB)/8,$0x4096e00000000000
GLOBL ·gcf64_4096e00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4194997000000000+0(SB)/8,$0x4194997000000000
GLOBL ·gcf64_4194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0189374bc6a7f+0(SB)/8,$0x3ff0189374bc6a7f
GLOBL ·gcf64_3ff0189374bc6a7f(SB),RODATA|NOPTR,$8
DATA ·gcf64_43f0000000000000+0(SB)/8,$0x43f0000000000000
GLOBL ·gcf64_43f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff199999999999a+0(SB)/8,$0x3ff199999999999a
GLOBL ·gcf64_3ff199999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_c0962066151add8b+0(SB)/8,$0xc0962066151add8b
GLOBL ·gcf64_c0962066151add8b(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fc0000000000000+0(SB)/8,$0x7fc0000000000000
GLOBL ·gcf64_7fc0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn729_jtpc(SB),NOSPLIT,$0-8
AF ·Fn729(SB),E
B E,ret+0(FP)
M
