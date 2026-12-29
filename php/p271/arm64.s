//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp14 ·gcasmH14
#define Hp141 ·gcasmH141
#define Hp210 ·gcasmH210
#define Hp331 ·gcasmH331
#define Hp36 ·gcasmH36
#define Hp395 ·gcasmH395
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

#define A MOVW
#define C MOVD
#define D NO_LOCAL_POINTERS
#define a (RSP)
#define E MOVWU
#define F R1
#define G R0
#define H R2
#define I R3
#define J ADD
#define K R4
#define L RET
#define M R30
#define N CALL
#define O R5
#define P CBNZW
#define Q CBZW
#define R CMPW
#define S STPW
#define T R6
#define U JMP
#define V R7
#define W MOVBU
#define X R8
#define Y ZR
#define Z MOVB
#define c SUB
#define d R10
#define f R11
#define g R9
#define j R12
#define k R13
#define l R27
#define n CSEL
#define q AND
#define r R14
#define s BNE
#define t FMOVD
#define u CSET
#define v R15
#define w EOR
#define y MOVHU
#define z BEQ
#define AA R16
#define AB R26
#define AC MOVH
#define AD R17
#define AE CMP
#define AF ORR
#define AG UBFX
#define AH LDP
#define AI MULW
#define AJ R21
#define AK BHI
#define AL MADDW
#define AM R20
#define AN R23
#define AO R22
#define AP BHS
#define AQ CMNW
#define AR HINT
#define AS TBZ
#define AT R19
#define AU TSTW
#define AV FMULD
#define AW R24
#define AY TBNZ
#define AZ FADDD
#define Aa LSR
#define Ac BGT
#define Ad R25
#define Af LSL
#define Ag BLO
#define Ah RORW
#define Aj FCMPD
#define Ak SDIVW
#define Al WORD
#define Am SBFX
#define An UBFIZ
#define Aq BLE
#define Ar UMULH
#define As BLS
#define At FSUBD
#define Au SCVTFWD
#define Av MUL
#define Aw CBZ
#define Ay ASR
#define Az SBFIZ
#define BA BGE
#define BB BLT
#define BC CMN
#define BD UDIV
#define BE CBNZ
#define BF SDIV
#define BG FDIVD
#define BH FMOVS
#define BI STP
#define BJ SCVTFD
#define BK FSTPD
TEXT ·Fn10015(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn10034(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;C	·_consts+880(SB),F;E(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;C	F,(G)(H)
L(M)

TEXT ·Fn10064(SB),$64-12
D
C m+0(FP),G
C	32(G),I;C	·_consts+888(SB),K;A(I)(K),F;P	F,a0;C	Y,I;U	a1;a0:C$8693342,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;R$0,G;u	EQ,I;a1:C	I,G
A G,r0+8(FP)
L(M)

TEXT ·Fn10079(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$8,F;C$7,H;C$9169016,I;C$8534839,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn9927(SB)
C	m+0(FP),G
A	40(G),T;P	T,a0;C	32(G),K
A	l0+8(FP),O
J$24,O,O;E	O,O;A(K)(O),F;C	Y,H;C$7710,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn9890(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn10095(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	H,O;A(K)(O),O;J$8,O,O;E	O,O;A(K)(O),F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;P	G,a0
C	m+0(FP),G
C	32(G),G
A	l0+8(FP),F
E	F,F;C$1,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn10116(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),H;E	F,I;A(H)(I),H;A	H,64a;C$20,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;A	G,68a
C	m+0(FP),H
C	32(H),I;J$4,G,K;E	K,K;C$7,O;A	O,(I)(K);E	G,K;C$8546690,O;A	O,(I)(K);C	H,G;C$9436744,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn9952(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;A	68a,I;J$16,I,K;E	K,K;A	Y,(H)(K);J$12,I,K;E	K,K;A	Y,(H)(K);J$8,I,K;E	K,K;A	G,(H)(K);A	64a,K;J$8,K,K;U	a1;a0:J$12,F,K;a1:E	K,G;A(H)(G),F;P	F,a0;A	I,(H)(G)
L(M)

TEXT ·Fn10118(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	F,K;A(I)(K),K;A	K,60a;J$20,H,H;E	H,H;A(I)(H),H;J$20,H,F;A	F,64a;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	G,56a
C	m+0(FP),G
C$20,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;A	G,68a
C	m+0(FP),H
C	32(H),I;J$4,G,K;E	K,K;C$8,O;A	O,(I)(K);E	G,K;C$8934998,O;A	O,(I)(K);C	H,G;A	64a,F;A	56a,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn9952(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;A	68a,I;J$16,I,K;E	K,K;A	Y,(H)(K);J$12,I,K;E	K,K;A	Y,(H)(K);J$8,I,K;E	K,K;A	G,(H)(K);A	60a,K;J$8,K,K;U	a1;a0:J$12,F,K;a1:E	K,G;A(H)(G),F;P	F,a0;A	I,(H)(G)
L(M)

TEXT ·Fn10270(SB),$48-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),T;J$44,F,V;E	V,V;A(T)(V),V;Q	V,a0;J$8,F,X;E	X,X;AH	56(G),(g,d);A(T)(X),F;AE	d,V;AP	a2;J	V<<4,g,T;AH(T),(T,AB);C	Ty0(SB),V;AE	V,T;s	a1
C	G,m+0(FP)
C(AB),T;C	I,O;C	Y,I;N(T)
C	m+0(FP),T
A	40(T),T;Q	T,a0
L(M)
a0:
L(M)
a1:C	T,G;C	V,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn10271(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),V;J$40,F,X;E	X,X;A(V)(X),X;Q	X,a0;J$8,F,g;E	g,g;AH	56(G),(d,f);A(V)(g),F;AE	f,X;AP	a2;J	X<<4,d,V;AH(V),(V,AB);C	Ty2(SB),X;AE	X,V;s	a1
C	G,m+0(FP)
C(AB),V;C	O,T;C	I,O;C	Y,I;N(V)
C	m+0(FP),V
A	40(V),V;Q	V,a0
L(M)
a0:
L(M)
a1:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn10387(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$8851011,F;C G,8a;A F,16a;N ·gcasmFwdFn37176(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C$8721985,F;C G,8a;A F,16a;N ·gcasmFwdFn37176(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(H),F;C	·_consts+896(SB),H;A	Y,(F)(H);C	·_consts+904(SB),H;C$23486,I;A	I,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10447(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;P	F,a0;C	Y,F;U	a2;a0:E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$48,F,F;E	F,F;C(H)(F),F;a2:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn10448(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),I;J$8,F,K;E	K,K;A(I)(K),F;P	F,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
A	H,l1+12(FP)
A	F,68a;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),H
C	32(H),H
A	l1+12(FP),I
E	I,I;A	G,(H)(I);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn1047(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+128(SB),H;A(G)(H),H;E	F,F;A	H,(G)(F);J$12,H,F;E	F,F;A(G)(F),H;J$1,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn10549(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;U	a1;a0:C	32(G),H;C	F,I;a1:J$8,I,K;E	K,K;A(H)(K),H;A	H,52a;C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a2;A	52a,F;P	F,a0
L(M)
a2:
L(M)

TEXT ·Fn10602(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$136,F,F;E	F,F;A(H)(F),F;J$513,F,I;E	I,I;W(H)(I),H;J$513,F,F;R$0,H;C$9432357,H;n	NE,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1064(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$9403849,F;C$10391936,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11232(SB);A 24a,G
C	m+0(FP),G
A	40(G),I;P	I,a0;C$9511215,F;C$10391992,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11119(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10641(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(G),I;J$792,F,F;E	F,F;A(I)(F),G;A	H,(I)(F)
A G,r0+16(FP)
L(M)

TEXT ·Fn10743(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$52,F,F;E	F,F;A(H)(F),F;J$16,F,F;E	F,F;C(H)(F),F;a2:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn10744(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$52,F,F;E	F,F;A(H)(F),F;J$8,F,F;E	F,F;C(H)(F),F;a2:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn10746(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$36,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10747(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$32,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10748(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$52,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10749(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$88,F,F;E	F,F;A(H)(F),F;J$520,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10750(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$88,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10756(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$52,F,F;E	F,F;A(H)(F),F;J$4,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10794(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$32,F,I;E	I,I;A(H)(I),I;P	I,a0;J$56,F,I;E	I,I;W(H)(I),I;R$1,I;z	a0;C	Y,F;U	a1;a0:J$40,F,F;E	F,F;A(H)(F),F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10797(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$32,F,I;E	I,I;C(H)(I),I;J$624,F,K;E	K,K;C(H)(K),K;c$1,K,K;AE	K,I;As	a0;J$40,F,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10798(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),I;J$32,F,K;E	K,K;C(I)(K),K;J$624,F,F;E	F,F;AE	K,H;n	LO,H,K,H;C	H,(I)(F);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1082(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$64,F,K;E	K,K;W(I)(K),I;R$1,I;z	a1
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn10828(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;C	Y,(G)(H);J$16,F,I;E	I,I;A	Y,(G)(I);E	F,F;C	Y,(G)(F);C$27830356,F;A	F,(G)(H)
L(M)

TEXT ·Fn1083(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$64,F,O;E	O,O;W(K)(O),K;R$1,K;s	a0;C	H,F;C	I,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn11466(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
A G,r0+24(FP)
L(M)
a0:C	H,F;C	I,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn11465(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn10830(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;C	Y,(G)(H);J$16,F,I;E	I,I;C	Y,(G)(I);E	F,F;C	Y,(G)(F);C$27830392,F;A	F,(G)(H)
L(M)

TEXT ·Fn10835(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;C	Y,(G)(H);J$16,F,I;E	I,I;A	Y,(G)(I);E	F,F;C	Y,(G)(F);C$27830440,F;A	F,(G)(H)
L(M)

TEXT ·Fn10839(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;C	Y,(G)(H);J$16,F,I;E	I,I;A	Y,(G)(I);E	F,F;C	Y,(G)(F);C$27830488,F;A	F,(G)(H)
L(M)

TEXT ·Fn10920(SB),$48-8
D
C m+0(FP),G
C	32(G),F;C	·_consts+720(SB),H;C$1,I;AC	I,(F)(H);C	·_consts+912(SB),H;A(F)(H),I;q$-16,I,I;AF$2,I,I;A	I,(F)(H);C	·_consts+920(SB),H;W(F)(H),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn13860(SB)
C	m+0(FP),F
A	40(F),F;P	F,a0;N Hp14(SB);U	a2;a0:
L(M)
a1:
L(M)
a2:U	a2

TEXT ·Fn10927(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;J$20,H,H;U	a1;a0:C	I,H;a1:J$1,H,I;E	H,K;Z(F)(K),K;q$255,K,O;R$32,O;s	a2;C	I,H;U	a1;a2:c$14,K,T;AQ$6,T;AK	a0;R$43,O;s	a3;C$1,G;U	a4;a3:R$45,O;s	a5;C	Y,G;a4:E	I,O;Z(F)(O),K;U	a6;a5:C	H,I;C$1,G;a6:c$48,K,H;R$9,H;AK	a7;J$1,I,I;C	Y,K;U	ac;a7:C	Y,H;a8:C	Y,I;c	H,I,I;R$0,G;n	NE,I,H,H;BC$1,H;BB	a9;C	·_consts+928(SB),I;C	H,(F)(I);C	Y,G;U	aa;a9:C$-1,G;aa:
A G,r0+32(FP)
L(M)
ab:J$1,I,I;C	H,K;C	O,H;ac:J	K,K,K;J	K<<2,K,K;E	I,O;Z(F)(O),O;c$48,O,O;E	H,H;c	H,K,H;R$10,O;Ag	ab;U	a8

TEXT ·Fn10930(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),O;J	I,K,I;E	I,I;J$20,H,K;R$0,H;n	NE,K,Y,K;A	K,(O)(I);C	·_consts+936(SB),I;A(O)(I),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a2;J	I<<4,K,I;AH(I),(I,AB);C	Ty3(SB),F;AE	F,I;s	a1
C	G,m+0(FP)
C(AB),F;N(F)
C	m+0(FP),F
A	40(F),F;Q	F,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:C	Y,G
A G,r0+32(FP)
L(M)
a1:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn10938(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;J$20,H,H;U	a1;a0:C	I,H;a1:J$1,H,I;E	H,K;Z(F)(K),K;q$255,K,O;R$32,O;s	a2;C	I,H;U	a1;a2:c$14,K,T;AQ$6,T;AK	a0;R$43,O;s	a3;C$1,G;U	a4;a3:R$45,O;s	a5;C	Y,G;a4:E	I,O;Z(F)(O),K;U	a6;a5:C	H,I;C$1,G;a6:c$48,K,H;R$9,H;AK	a7;J$1,I,I;C	Y,K;U	ac;a7:C	Y,H;a8:C	Y,I;c	H,I,I;R$0,G;n	NE,I,H,H;BC$1,H;BB	a9;C	·_consts+944(SB),I;C	H,(F)(I);C	Y,G;U	aa;a9:C$-1,G;aa:
A G,r0+32(FP)
L(M)
ab:J$1,I,I;C	H,K;C	O,H;ac:J	K,K,K;J	K<<2,K,K;E	I,O;Z(F)(O),O;c$48,O,O;E	H,H;c	H,K,H;R$10,O;Ag	ab;U	a8

TEXT ·Fn10948(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;y(H)(F),F;c$1,F,F;q$65535,F,F;R$2,F;AK	a0;C	·_consts+952(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn10959(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+912(SB),H;A(G)(H),I;q$-16,I,I;q$15,F,F;AF	F,I,F;A	F,(G)(H)
L(M)

TEXT ·Fn10960(SB),$16-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+912(SB),H;W(F)(H),H;AH	·_consts+960(SB),(I,K);A(F)(I),I;A(F)(K),F;R$0,I;C$16,I;n	NE,I,Y,I;AF	I,H,H;R$0,F;C$32,F;n	NE,F,Y,F;AF	F,H,G
A G,r0+8(FP)
L(M)

TEXT ·Fn10968(SB),$64-8
D
C m+0(FP),G
C	32(G),H;C	·_consts+960(SB),I;A(H)(I),H;Q	H,a2
C	G,m+0(FP)
U	a1;a0:C	H,G;a1:C$1,F;C G,8a;A F,16a;N ·gcasmFwdFn10967(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a3;Q	G,a2;C	32(H),I;C	·_consts+960(SB),K;A(I)(K),I;P	I,a0;a2:
L(M)
a3:
L(M)

TEXT ·Fn10970(SB),$16-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+960(SB),H;A(F)(H),H;P	H,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:C	·_consts+976(SB),H;A(F)(H),G
A G,r0+8(FP)
L(M)

TEXT ·Fn11004(SB),$64-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+984(SB),K;A(I)(K),F;C$9182133,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;P	G,a0
C	m+0(FP),G
C	32(G),F;C	·_consts+992(SB),H;A(F)(H),F;P	F,a0;C G,8a;N ·gcasmFwdFn11068(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn11027(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+1000(SB),F;A	Y,(G)(F);C	·_consts+1008(SB),F;A	Y,(G)(F);C	·_consts+1016(SB),F;Z	Y,(G)(F)
L(M)

TEXT ·Fn11055(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;Q	I,a0
A	F,l0+8(FP)
C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a2;C	32(G),H
A	l0+8(FP),F
a0:J$4,F,I;E	I,I;A(H)(I),F;Q	F,a1;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn11076(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+1024(SB),H;W(G)(H),H;R$1,H;s	a0;C	·_consts+1032(SB),H;A(G)(H),H;P	H,a1;a0:C	·_consts+1040(SB),H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn11078(SB),$48-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+1048(SB),K;A(I)(K),K;Q	K,a1;C	·_consts+1056(SB),O;AH	56(G),(T,V);A(I)(O),F;AE	V,K;AP	a3;J	K<<4,T,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn11097(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$20,F,K;E	K,K;A(I)(K),K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn11110(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a2;Q	G,a0;C	Y,G;U	a1;a0:C	32(I),F
A	l0+8(FP),H
J$8,H,H;E	H,H;C$5,I;A	I,(F)(H);C$-1,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn11103(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$73,F;AK	a0;C	32(G),H;C	·_consts+1064(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn11116(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	H,O;C	O,96a;C(K)(O),H;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn11225(SB);A 40a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(K),F;A	G,H;C	96a,I;C	H,(F)(I);AQ$1,G;CSETM	EQ,G
A G,r0+24(FP)
L(M)

TEXT ·Fn11146(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$97,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37989(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;E	G,O;W(K)(O),K;R$97,K;n	EQ,G,Y,K;Q	K,a0;C$4,I;U	a1;a0:C	I,G
A	l0+8(FP),F
C$9510917,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37992(SB);A 24a,G
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),K
J	K,G,K;E	K,O;W(I)(O),I;R$0,I;n	NE,K,Y,I;R$0,I;u	EQ,I;a1:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn11182(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
A l3+28(FP),K
C	32(G),H;J$4,F,F;E	F,F;A(H)(F),F;J$8,F,I;E	I,I;C	Y,(H)(I);J$24,F,I;E	I,I;A(H)(I),I;J$28,F,K;E	K,K;A	I,(H)(K);J$20,F,F;E	F,F;A	I,(H)(F);C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn11198(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1072(SB),I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,68a;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	68a,F
A	l0+8(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13311(SB);A 32a,G
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn11469(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn38025(SB);A 24a,G;R$0,G
A	l1+12(FP),I
n	EQ,I,Y,I;Q	I,a1
C	m+0(FP),G
C G,8a;N ·gcasmFwdFn11422(SB)
C	m+0(FP),F
A	40(F),F;P	F,a0;N Hp14(SB);U	a2;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:U	a2

TEXT ·Fn11483(SB),$16-16
D
C m+0(FP),G
C l0+8(FP),F
C	32(G),G;C	·_consts+1080(SB),H;Z	Y,(G)(H);C	·_consts+1088(SB),H;A(G)(H),H;J$248,H,H;E	H,H;C	F,(G)(H)
L(M)

TEXT ·Fn11513(SB),$96-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),T;A	80(G),V;A	V,84a;c$16,V,X;A	X,80(G);c$4,V,V;E	V,V;A	Y,(T)(V);C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn11512(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0
L(M)
a0:A	84a,G;A	G,80(T)
L(M)

TEXT ·Fn11549(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1096(SB),I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn13602(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0
L(M)
a0:C	32(H),F
A	l0+8(FP),H
J$8,H,I;E	I,I;C$776,K;A	K,(F)(I);E	H,H;A	G,(F)(H)
L(M)

TEXT ·Fn11559(SB),$112-24
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),K;A	80(G),O;A	O,100a;c$16,O,I;A	I,80(G);c$8,O,O;E	O,O;C$1,T;A	T,(K)(O);E	F,O;A(K)(O),F;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn13303(SB);A 40a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	100a,G;A	G,80(K)
L(M)

TEXT ·Fn11566(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;A	80(G),K;A	K,68a;c$16,K,H;A	H,80(G);c$8,K,K;E	K,K;C$1,O;A	O,(I)(K);E	F,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn13301(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:A	68a,G;A	G,80(I)
L(M)

TEXT ·Fn11595(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11596(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0
A	l1+12(FP),F
Q	F,a2;A	G,68a;C	F,H;C	G,F;C	I,G;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13360(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0;A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn13350(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn11597(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11596(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0
A	l1+12(FP),F
Q	F,a2;A	G,68a;C	F,H;C	G,F;C	I,G;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13360(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0;A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn13350(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn11610(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;C$28088176,F
A	l0+8(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13250(SB);A 32a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;J$48,G,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn11693(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;y(H)(I),I;R$516,I;z	a0;C$16,G;U	a1;a0:C$12,G;a1:J	F,G,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn11697(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;AH	·_consts+1104(SB),(T,V);A(O)(T),T;A(O)(V),V;J$92,V,V;E	V,V;A(O)(V),I;C	H,K;C	F,H;C	T,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn11630(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn11700(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$7,F;A	F,(I)(G);E	H,G;C$23707240,F;A	F,(I)(G)
L(M)

TEXT ·Fn11711(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$8,F,O;E	O,O;C(K)(O),T;BE	T,a0;C	O,80a;C G,8a;A F,16a;N ·Fn13772(SB);C 24a,G
C	m+0(FP),G
C	32(G),K;C	80a,H;C(K)(H),T
A	l0+8(FP),F
a0:AH	·_consts+1120(SB),(O,V);A(K)(O),O;A(K)(V),V;AF	T,V,V;J	V<<2,O,V;E	V,V;A(K)(V),V;AQ$1,V;z	a1;J	O,V,V;J$24,V,X;E	X,X;A(K)(X),X;R	X,F;z	a4;A	O,64a;C	T,72a;U	a5;a1:C	Y,G;a2:P	G,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:E	G,F;A(K)(F),G
A G,r0+16(FP)
L(M)
a4:C	V,G;U	a2;a5:J$16,V,g;E	g,g;C(K)(g),g;AE	g,T;s	a6;Q	X,a6;J$16,X,g;E	g,g;A(K)(g),I;J$16,F,g;E	g,g;A(K)(g),g;R	I,g;s	a6;A	V,68a;J$20,X,K;J$20,F,H;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37983(SB);A 32a,G
C	m+0(FP),K
C	32(K),O;Q	G,a8;C	K,G
A	l0+8(FP),F
C	72a,T;A	68a,V;C	O,K;A	64a,O;a6:J$12,V,V;E	V,V;A(K)(V),V;AQ$1,V;z	a7;J	O,V,V;J$24,V,X;E	X,X;A(K)(X),X;R	X,F;s	a5;U	a4;a7:C	Y,G;U	a2;a8:C	O,K;A	68a,V;U	a4

TEXT ·Fn11724(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+1136(SB),G;W(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn11791(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),O;E	I,I;J$48,F,T;A	T,(O)(I);J$208,F,I;E	I,I;A(O)(I),I;E	H,H;A	I,(O)(H);J$204,F,F;E	F,F;A(O)(F),F;E	K,H;A	F,(O)(H);C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn11804(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C G,8a;N ·gcasmFwdFn11448(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;A	G,68a;C	Y,H;C$216,I;C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
C	m+0(FP),G
A	68a,F
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn13598(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn11812(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),X;J$4,H,g;E	g,g;A(X)(g),X;q$8388608,X,X;AG$23,X,$9,T;C	Y,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn11794(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn11828(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),V;J$16,F,X;E	X,X;A(V)(X),X;J$16,H,g;E	g,g;A(V)(g),T;J$20,F,F;J$20,H,O;C	X,H;C$9362338,I;C$2,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn13786(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn11843(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$80,F,F;E	F,F;A(I)(F),F;AG$2,H,$30,H;q$1073741820,H,H;J	F,H,F;c$12,F,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn11859(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$16,F,O;E	O,O;W(K)(O),O;R$6,O;z	a0;C$64,F;C$8937478,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13872(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;N Hp14(SB);U	a3;a0:J$8,F,I;E	I,I;A(K)(I),I;J$2,F,O;E	O,O;y(K)(O),H;C	I,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn11865(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)
a3:U	a3

TEXT ·Fn1187(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;Q	F,a1
C	G,m+0(FP)
C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn11225(SB);A 40a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:R$0,G;C$2,F;n	NE,F,Y,G
A G,r0+32(FP)
L(M)
a1:C$2,G
A G,r0+32(FP)
L(M)

TEXT ·Fn1189(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
C	K,64a;C$3,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11207(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;C	32(I),G;C	64a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn12002(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;E	F,I;A(H)(I),K;c$1,K,O;A	O,(H)(I);R$1,K;s	a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn13596(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn12034(SB),$48-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+1144(SB),K;C(I)(K),K;Aw	K,a0
C	G,m+0(FP)
AH	120(G),(I,K);C	416(I),I;C	G,F;C	Y,H;C	K,G;N(I)
C	m+0(FP),I
C	32(I),I;a0:C	·_consts+1152(SB),G;Z	Y,(I)(G)
L(M)

TEXT ·Fn12039(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn12027(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;P	G,a2;A	G,68a;C	K,G
A	l0+8(FP),F
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn12037(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn12044(SB),$64-8
D
C m+0(FP),G
C	32(G),H;C	·_consts+1160(SB),I;A(H)(I),I;Q	I,a0
C	G,m+0(FP)
U	a2;a0:
L(M)
a1:C	32(G),H;C	F,I;a2:J$8,I,K;E	K,K;A(H)(K),H;A	H,52a;C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn12055(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;A	80(G),K;A	K,52a;c$16,K,H;A	H,80(G);C	·_consts+1168(SB),K;J	F<<2,K,K;E	K,K;A(I)(K),K;E	H,O;A	K,(I)(O);C$8937275,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn13878(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:A	52a,G;A	G,80(I)
L(M)

TEXT ·Fn12073(SB),$80-16
D
C m+0(FP),G
C l0+8(FP),F
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,I;A	I,80(G);E	I,O;C	F,(K)(O);C$2,F;C$9011106,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn12075(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,I;A	I,80(G);E	I,O;A	F,(K)(O);C$2,F;C$9595652,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn12130(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A	H,(K)(O);J$12,H,O;E	O,O;A(K)(O),O;J$4,H,T;E	T,T;A(K)(T),T;J$8,H,V;E	V,V;A(K)(V),I;J	O,F,F;C	T,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13664(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12175(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A	H,(K)(O);J$12,H,O;E	O,O;A(K)(O),O;J$4,H,T;E	T,T;A(K)(T),T;J$8,H,V;E	V,V;A(K)(V),I;J	O,F,F;C	T,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13662(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12190(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A	H,(K)(O);J$12,H,O;E	O,O;A(K)(O),O;J$4,H,T;E	T,T;A(K)(T),T;J$8,H,V;E	V,V;A(K)(V),I;J	O,F,F;C	T,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13667(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1238(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),F;C$9139580,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;P	G,a0;C$9582747,G
A G,r0+16(FP)
L(M)
a0:C$9582854,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12439(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;J	K,F,K;J$8,K,K;E	K,K;A(I)(K),K;P	K,a0
C	G,m+0(FP)
E	F,K;C	K,48a;A	H,(I)(K);C G,8a;A F,16a;N ·gcasmFwdFn12084(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	48a,I;A(F)(I),H;a0:J$28,H,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12571(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12572(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12574(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	T,F,T;C$8,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12572(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12602(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	V,F,V;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12598(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12604(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),T;J	T,F,T;C	Y,I;C	H,K;C	F,O;C	T,F;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12598(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1262(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$4,F,T;E	T,T;A	Y,(O)(T);E	F,T;C$9844351,V;A	V,(O)(T);J$8,F,F;C	Y,H;C	Y,I;C$1,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13253(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn12623(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	V,F,V;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12619(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12625(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),T;J	T,F,T;C	Y,I;C	H,K;C	F,O;C	T,F;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12619(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12639(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12640(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12642(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	T,F,T;C$8,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12640(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12646(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	V,F,V;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12640(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12649(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A	H,(I)(K);J$12,H,H;E	H,H;A(I)(H),H;J	H,F,F;J$8,F,F;E	F,F;C$1,H;A	H,(I)(F);A(I)(K),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12667(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12668(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12670(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12575(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12671(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12577(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12672(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12578(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12675(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12600(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12668(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12678(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12603(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12580(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12680(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12605(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12581(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12682(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12583(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12683(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12584(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12684(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12585(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12685(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12586(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12686(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12665(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12587(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12690(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12609(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12588(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12691(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12610(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12589(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12692(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12611(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12590(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12693(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12612(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12591(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12694(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12613(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12592(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12695(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12614(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12593(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12703(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	V,F,V;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12700(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12715(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12716(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12718(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	T,F,T;C$8,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12716(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12719(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;E	F,V;C	V,80a;A	H,(T)(V);J$4,H,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;J	V,F,V;C$1,I;C	H,K;C	F,O;C	V,F;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn12716(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(T),F;C	80a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12736(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A	H,(K)(O);C	Y,F;C$8542591,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),G
A G,r0+16(FP)
L(M)

TEXT ·Fn12753(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;C	K,48a;A	H,(I)(K);J$4,H,K;E	K,K;A(I)(K),F;J$8,H,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn12754(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;C	48a,H;A(F)(H),G
A G,r0+16(FP)
L(M)

TEXT ·Fn1294(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),H;C	48a,I;a0:A	Y,(H)(I)
L(M)
a1:
L(M)

TEXT ·Fn12954(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A	H,(K)(O);J$12,H,O;E	O,O;A(K)(O),O;J$4,H,T;E	T,T;A(K)(T),T;J$8,H,V;E	V,V;A(K)(V),I;J	O,F,F;C	T,H;C G,8a;S(F,H),16a;A I,24a;N ·Fn13684(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),F;J$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12963(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;E(I)(K),K;J$12,H,O;E	O,O;A(I)(O),O;J	F,O,F;J$8,F,O;E	O,O;C$4,T;A	T,(I)(O);E	F,F;C	K,(I)(F);J$28,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn12970(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$24,K,K;E	K,K;A(I)(K),I;AS$31,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn12967(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+16(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn12966(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn12985(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,H,K;E	K,K;A(I)(K),K;J$16,H,O;E	O,O;A(I)(O),O;J$24,F,T;E	T,T;W(I)(T),T;J	K,F,F;J$8,F,F;E	F,F;J$28,H,G;R$8,T;u	NE,H;w	H,O,H;q$1,H,H;R$0,H;C$2,H;C$3,K;n	NE,H,K,H;A	H,(I)(F)
A G,r0+16(FP)
L(M)

TEXT ·Fn13047(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;J$28,F,O;E	O,O;A(I)(O),I;R	K,I;AP	a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn12481(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:J$28,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1306(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,K;U	a2;a0:C	32(G),K;E	F,O;A(K)(O),O;P	O,a1;C	Y,K;U	a2;a1:E	O,O;A(K)(O),K;a2:
C	G,m+0(FP)
P	K,a3;C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a3:C	K,F;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn1786(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1308(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;P	F,a0;C	Y,O;U	a2;a0:E	F,O;A(K)(O),O;P	O,a1;C	Y,O;U	a2;a1:E	O,O;A(K)(O),O;a2:
C	G,m+0(FP)
P	O,a3;C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a3:J$20,O,O;E	O,O;A(K)(O),K;C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·Fn1768(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13134(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;J	F,K,F;E	F,F;C(I)(F),K;J$1,K,K;C	K,(I)(F);J$28,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13138(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;J	F,K,F;E	F,F;C(I)(F),K;c$1,K,K;C	K,(I)(F);J$28,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13195(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;J$72,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn13198(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;J$72,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$3,G;C$3,G;C$2,H;n	EQ,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn1328(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;P	F,a0;C	Y,O;U	a2;a0:E	F,O;A(K)(O),O;P	O,a1;C	Y,O;U	a2;a1:E	O,O;A(K)(O),O;a2:
C	G,m+0(FP)
Q	O,a3;J$12,O,T;E	T,T;A(K)(T),T;P	T,a7;U	a5;a3:C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:J$44,O,O;E	O,O;A(K)(O),K;a6:C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·Fn1768(SB)
C	m+0(FP),K
A	40(K),K;P	K,a4;C	Y,G
A G,r0+16(FP)
L(M)
a7:J$4,T,V;E	V,V;A(K)(V),V;R$14,V;z	a8;J$24,T,T;E	T,T;A(K)(T),T;P	T,a7;U	a5;a8:C	T,K;U	a6

TEXT ·Fn13296(SB),$112-24
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),K;A	80(G),O;A	O,100a;c$16,O,I;A	I,80(G);c$8,O,O;E	O,O;C$1,T;A	T,(K)(O);C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn13297(SB);A 40a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	100a,G;A	G,80(K)
L(M)

TEXT ·Fn13298(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,I;A	I,80(G);c$8,O,O;E	O,O;C$1,T;A	T,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13284(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+16(FP)
L(M)

TEXT ·Fn13299(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,K;A	K,80(G);c$8,T,T;E	T,T;C$1,V;A	V,(O)(T);C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13291(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn133(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·Fn369(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn1330(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;P	F,a0;C	Y,O;U	a2;a0:E	F,O;A(K)(O),O;P	O,a1;C	Y,O;U	a2;a1:E	O,O;A(K)(O),O;a2:
C	G,m+0(FP)
Q	O,a3;J$12,O,O;E	O,O;A(K)(O),O;P	O,a7;U	a5;a3:C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:C	Y,I;a6:C	F,K;C	I,F;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·Fn1768(SB)
C	m+0(FP),K
A	40(K),K;P	K,a4;C	Y,G
A G,r0+16(FP)
L(M)
a7:J$4,O,T;E	T,T;A(K)(T),T;R$1,T;z	a8;J$24,O,O;E	O,O;A(K)(O),O;P	O,a7;U	a5;a8:C	O,I;U	a6

TEXT ·Fn13349(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
q$4,F,H;q$1,F,F;R$0,H;C$8891405,H;C$9037322,I;n	NE,H,I,H;R$0,F;C$9114399,F;n	NE,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1335(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a0;C	Y,K;U	a2;a0:E	F,K;A(I)(K),K;P	K,a1;C	Y,K;U	a2;a1:E	K,K;A(I)(K),K;a2:P	K,a4
C	G,m+0(FP)
C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:C$-1,G
A G,r0+16(FP)
L(M)
a4:J$8,H,F;E	F,F;W(I)(F),F;J$40,K,H;E	H,H;R$3,F;u	EQ,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13353(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$36,F,O;E	O,O;A(K)(O),O;J$4,O,O;E	O,O;A(K)(O),O;J$28,O,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),O;J$20,F,T;E	T,T;A(K)(T),T;J$4,T,T;E	T,T;A(K)(T),H;J$8,F,T;E	T,T;A(K)(T),I;C	O,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13352(SB)
C	m+0(FP),K
A	40(K),K;P	K,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn1338(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$9,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1339(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$9,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1340(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$4,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1341(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$4,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1342(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$5,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1343(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$5,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13430(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;Q	H,a0;J$20,H,O;E	O,O;W(F)(O),O;Q	O,a1;a0:J	I,K,I;E	I,I;J$20,H,K;R$0,H;n	NE,K,Y,H;A	H,(F)(I);C	Y,G
A G,r0+32(FP)
L(M)
a1:C$-1,G
A G,r0+32(FP)
L(M)

TEXT ·Fn13432(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;Q	H,a0;J$16,H,O;E	O,O;A(F)(O),O;Q	O,a1;a0:J	K,I,I;E	I,I;A	H,(F)(I);C	Y,G
A G,r0+32(FP)
L(M)
a1:C$-1,G
A G,r0+32(FP)
L(M)

TEXT ·Fn13434(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$96,F,I;E	I,I;W(H)(I),H;Q	H,a0
C	G,m+0(FP)
C	I,48a;J$88,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn1344(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$6,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13444(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn11440(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;A	G,52a
A	l0+8(FP),H
C	G,I;C	F,G;C	I,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn13598(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;A	52a,G;J$52,G,H;E	H,H;Z	Y,(F)(H);J$48,G,H;E	H,H;A	Y,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn1345(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$6,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13458(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$96,F,I;E	I,I;W(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;J$88,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:J$48,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn1346(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$7,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13460(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),K;c$1,K,O;A	O,(H)(I);R$1,K;s	a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn13596(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn1347(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$7,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13472(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),V;AH	·_consts+1176(SB),(X,g);A(V)(X),O;A(V)(g),T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn13533(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn13473(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),V;AH	·_consts+1176(SB),(X,g);A(V)(g),O;A(V)(X),T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn13533(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn1348(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;Q	F,a0;J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C$10401464,F;a1:J$10,F,F;E	F,F;W(I)(F),F;J$8,H,H;E	H,H;R$0,F;C$3,F;C$2,K;n	NE,F,K,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13486(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+1192(SB),F;A(G)(F),F;R$0,F;Ac	a0;C	Y,F;U	a1;a0:AH	·_consts+1200(SB),(H,I);A(G)(H),H;A(G)(I),I;c$1,F,F;AL	I,H,F,F;a1:E	F,F;A(G)(F),F;C	·_consts+1216(SB),H;A	F,(G)(H);C	·_consts+1192(SB),F;A(G)(F),H;c$1,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn1349(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$10,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13492(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,F;E	F,F;E(H)(F),F;C	·_consts+1224(SB),I;W(H)(I),I;C	F,K;AY$2,I,a0;AH	·_consts+1232(SB),(I,O);A(H)(I),I;A(H)(O),O;AF	F,O,F;J	F<<2,I,F;E	F,F;A(H)(F),F;AQ$1,F;s	a4;C	Y,F;U	a3;a0:C	·_consts+1248(SB),I;E(H)(I),I;AE	K,I;As	a1;C	·_consts+1232(SB),I;A(H)(I),I;J	F<<4,I,F;J$8,F,I;E	I,I;W(H)(I),I;P	I,a3;a1:C	Y,G;a2:E	G,F;A(H)(F),F;J$44,F,F;E	F,F;A(H)(F),I;c$1,I,K;A	K,(H)(F);R$1,I;u	EQ,G
A G,r0+16(FP)
L(M)
a3:C	F,G;U	a2;a4:J	I,F,F;J$16,F,O;E	O,O;C(H)(O),O;AE	O,K;s	a5;J$24,F,O;E	O,O;A(H)(O),O;Q	O,a6;a5:J$12,F,F;E	F,F;A(H)(F),F;AQ$1,F;s	a4;C	Y,F;U	a3;a6:C	F,G;U	a2

TEXT ·Fn13496(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$12,F,K;E	K,K;A(I)(K),O;q$1073741823,O,O;A	O,(I)(K);J$8,F,K;E	K,K;E(I)(K),H;C$28089768,F;C G,8a;A F,16a;C H,24a;N ·gcasmFwdFn13312(SB);A 32a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0
L(M)
a0:
L(M)

TEXT ·Fn13509(SB),$80-8
D
C m+0(FP),G
Z(G),l;C$28089512,F;C$8,H;C$9882,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13253(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:C	32(O),G;C	·_consts+1256(SB),F;C	Y,(G)(F)
L(M)

TEXT ·Fn1351(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1725(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,68a;C	H,G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;A	68a,H;J$8,H,H;E	H,H;Z	G,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13513(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,F;E	F,F;A(H)(F),F;C	·_consts+1264(SB),I;W(H)(I),I;C	F,K;AY$2,I,a0;AH	·_consts+1272(SB),(I,O);A(H)(I),I;A(H)(O),O;AF	F,O,F;J	F<<2,I,F;E	F,F;A(H)(F),F;AQ$1,F;s	a5;C	Y,F;U	a4;a0:C	·_consts+1288(SB),I;E(H)(I),I;AE	K,I;As	a1;C	·_consts+1272(SB),I;A(H)(I),I;J	F<<4,I,F;J$8,F,I;E	I,I;W(H)(I),I;P	I,a4;a1:C	Y,G;a2:P	G,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:E	G,F;A(H)(F),F;J$8,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a4:C	F,G;U	a2;a5:J	I,F,F;J$16,F,O;E	O,O;C(H)(O),O;AE	O,K;s	a6;J$24,F,O;E	O,O;A(H)(O),O;Q	O,a7;a6:J$12,F,F;E	F,F;A(H)(F),F;AQ$1,F;s	a5;C	Y,F;U	a4;a7:C	F,G;U	a2

TEXT ·Fn13515(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$20,F,O;E	O,O;Z	K,(G)(O);J$16,F,K;E	K,K;A	I,(G)(K);J$12,F,I;E	I,I;A	H,(G)(I);J$8,F,H;E	H,H;A	Y,(G)(H);E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn13521(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),I;Q	I,a0
C	G,m+0(FP)
A	H,l1+12(FP)
U	a2;a0:
L(M)
a1:
A	l1+12(FP),H
a2:AH	56(G),(K,O);A	H,T;AE	O,T;AP	a5;J	T<<4,K,K;AH(K),(K,AB);C	Ty4(SB),F;AE	F,K;s	a4;A	I,36a;C(AB),H;J$8,I,F;N(H)
C	m+0(FP),G
A	40(G),H;P	H,a3;C	32(G),I;A	36a,K;E	K,K;A(I)(K),I;P	I,a1;U	a0;a3:
L(M)
a4:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn13525(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$24,F,K;E	F,F;A(I)(F),F;J$8,F,O;R$0,H;n	NE,H,K,H;E	H,H;A	F,(I)(H);R$0,F;n	NE,O,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13526(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;J$24,F,F;E	F,F;A	I,(H)(F);J$8,I,F;R$0,I;n	NE,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13537(SB),$64-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;Q	O,a0;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn11413(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;U	a3;a0:C G,8a;N ·gcasmFwdFn11434(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:C	32(F),F;a3:
A	l3+20(FP),H
E	H,H;A	Y,(F)(H)
A	l2+16(FP),H
E	H,H;A	G,(F)(H);C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn13553(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),I;J$19,I,K;E	K,K;W(H)(K),K;AS$6,K,a0;J$24,I,I;E	I,I;A(H)(I),H;J	H<<4,F,F;J$44,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13573(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$28090144,H;R	H,F;z	a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C	32(G),G;C	·_consts+1296(SB),F;A	Y,(G)(F);C	·_consts+1304(SB),F;A	Y,(G)(F)
L(M)

TEXT ·Fn13583(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13582(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:A	68a,F;A	F,80(O)
A G,r0+24(FP)
L(M)

TEXT ·Fn13589(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,F;E	F,F;A(H)(F),F;J$4,F,F;E	F,F;A(H)(F),G;J$4,G,F;E	F,F;W(H)(F),F;AY$6,F,a0;E	G,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn13614(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;A	80(G),K;A	K,52a;c$16,K,O;A	O,80(G);c$4,K,O;E	O,O;A	F,(I)(O);c$4,K,H;C$28094448,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn13516(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:A	52a,G;A	G,80(I)
L(M)

TEXT ·Fn13615(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+1312(SB),K;A(I)(K),K;Q	K,a0
C	G,m+0(FP)
A	F,l0+8(FP)
U	a2;a0:
L(M)
a1:
A	l0+8(FP),F
a2:J$8,K,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a5;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a4;A	K,36a;C(AB),H;N(H)
C	m+0(FP),G
A	40(G),H;P	H,a3;C	32(G),I;A	36a,K;E	K,K;A(I)(K),K;P	K,a1;U	a0;a3:
L(M)
a4:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn13625(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$96,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),I
A	l0+8(FP),F
J$88,F,K;E	K,K;A	Y,(I)(K);C	48a,K;A	Y,(I)(K)
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn13626(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13638(SB),$64-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;W(I)(K),K;R$4,K;z	a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn13639(SB);C 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
C G,r0+16(FP)
L(M)
a0:
C G,r0+16(FP)
L(M)
a1:E	H,H;Z	Y,(I)(H);E	F,F;C(I)(F),G
C G,r0+16(FP)
L(M)

TEXT ·Fn13684(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn13685(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(I),F
A	l0+8(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;A	G,I;C	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn13706(SB),$64-8
D
C m+0(FP),G
C	Y,F;C$9370347,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn14212(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;P	G,a1;C	I,G;C	Y,F;C$9324597,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn14212(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13740(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+1320(SB),F;Z	Y,(G)(F);C	·_consts+1328(SB),F;C	Y,(G)(F);C	·_consts+1336(SB),F;C	Y,(G)(F)
L(M)

TEXT ·Fn13741(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;Q	I,a1;J$16,F,K;E	K,K;W(H)(K),H;R$1,H;z	a0
C	G,m+0(FP)
C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1
L(M)
a0:C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)
a1:
L(M)

TEXT ·Fn13754(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$0,I;Ac	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$12,F,K;E	K,K;A(H)(K),K;E	F,F;A(H)(F),F;c$1,I,H;AL	F,K,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13757(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn13765(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),H;C	·_consts+1344(SB),I;A(H)(I),H;R	H,F;z	a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn37923(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13768(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$30,F,O;E	O,O;W(K)(O),K;R$1,K;s	a0
A	F,l0+8(FP)
C	F,H;C$9938,I;C$28088620,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13517(SB)
C	m+0(FP),K
A	40(K),O;P	O,a1;C	32(K),G
A	l0+8(FP),F
J$20,F,F;E	F,F;C	Y,(G)(F)
L(M)
a0:C G,8a;A F,16a;N ·gcasmFwdFn13770(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn13772(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),I;J$20,F,K;R$8,I;Ag	a0;C$5381,G;U	ac;a0:C$5381,G;a1:c$1,I,O;R$2,O;Ac	a2;R$1,I;z	a9;R$2,I;z	a8;R$3,I;z	a7;U	aa;a2:R$4,O;Ac	a3;R$4,I;z	a6;R$5,I;z	a5;U	aa;a3:R$6,I;z	a4;R$7,I;s	aa;E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a4:E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a5:E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a6:E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a7:E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a8:E	K,I;Z(H)(I),I;J	G<<5,G,O;J$1,K,K;J	I,O,G;a9:E	K,I;Z(H)(I),I;J	G<<5,G,K;J	I,K,G;aa:AF$-9223372036854775808,G,G;J$8,F,F;E	F,F;C	G,(H)(F)
C G,r0+16(FP)
L(M)
ab:C	O,G;ac:J$7,K,O;E	O,O;Z(H)(O),O;J$6,K,T;E	T,T;Z(H)(T),T;J$5,K,V;E	V,V;Z(H)(V),V;J$4,K,X;E	X,X;Z(H)(X),X;J$3,K,g;E	g,g;Z(H)(g),g;J$2,K,d;E	d,d;Z(H)(d),d;J$1,K,f;E	f,f;Z(H)(f),f;E	K,j;Z(H)(j),j;J	G<<5,G,k;J	j,k,j;J	j<<5,j,j;J	f,j,f;J	f<<5,f,f;J	d,f,d;J	d<<5,d,d;J	g,d,g;J	g<<5,g,g;J	X,g,X;J	X<<5,X,X;J	V,X,V;J	V<<5,V,V;J	T,V,T;J	T<<5,T,T;J	O,T,O;J$8,K,K;c$8,I,I;R$7,I;AK	ab;C	O,G;U	a1

TEXT ·Fn13778(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;J$4,F,I;E	I,I;W(H)(I),H;AY$7,H,a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn13783(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+1352(SB),F;C$3901,H;A	H,(G)(F);C	·_consts+1360(SB),F;C$3900,I;A	I,(G)(F);C	·_consts+1368(SB),F;A	H,(G)(F)
L(M)

TEXT ·Fn138(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$20,F,I;E	I,I;A(H)(I),I;R$2,I;s	a0
A	F,l0+8(FP)
c$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn13810(SB),$48-8
D
C m+0(FP),G
C	32(G),H;C	·_consts+1376(SB),I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	·_consts+1376(SB),F;C	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn13815(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$213,F;As	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;C	·_consts+1384(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn13837(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;c$8,F,H;E	H,O;A(K)(O),K;Q	K,a0
A	F,l0+8(FP)
C	K,F;C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13817(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn13845(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$48,F,I;E	I,I;A(H)(I),I;C	·_consts+1392(SB),K;A(H)(K),K;J$80,F,F;E	F,F;A(H)(F),F;c$36,I,O;E	O,O;Af$2,F,F;J	F<<1,F,F;J	K,F,F;J$4,F,F;E	F,F;c$48,I,K;E	K,K;A(H)(O),O;A(H)(F),F;A(H)(K),K;AS$2,K,a1;R	O,F;AP	a0;c$40,I,T;E	T,T;A(H)(T),T;J	F<<4,T,T;J$8,T,T;U	aa;a0:C	Y,G;U	a3;a1:R	O,F;AP	a2;c$40,I,T;E	T,T;A(H)(T),T;J	F<<5,T,T;J$8,T,T;U	a5;a2:C	Y,G;a3:
A G,r0+16(FP)
L(M)
a4:J$32,T,T;a5:E	T,V;W(H)(V),V;P	V,a6;J$1,F,F;R	F,O;s	a4;C	Y,G;U	a3;a6:R	O,F;Ag	a7;C	Y,G;U	a3;a7:c$40,I,I;E	I,I;A(H)(I),H;AS$2,K,a8;J	F<<4,H,G;U	a3;a8:J	F<<5,H,G;U	a3;a9:J$16,T,T;aa:E	T,V;W(H)(V),V;P	V,a6;J$1,F,F;R	F,O;s	a9;C	Y,G;U	a3

TEXT ·Fn13847(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$48,F,H;E	H,H;A(G)(H),H;C	·_consts+1392(SB),I;A(G)(I),I;J$80,F,F;E	F,F;A(G)(F),F;Af$2,F,F;J	F<<1,F,F;J	I,F,F;J$4,F,F;c$36,H,I;E	I,I;E	F,F;c$48,H,K;E	K,K;A(G)(I),I;A(G)(F),O;A(G)(K),K;AS$2,K,a0;R	I,O;AP	a1;c$40,H,T;E	T,T;A(G)(T),T;J	O<<4,T,T;J$8,T,T;U	ae;a0:R	I,O;AP	a1;c$40,H,T;E	T,T;A(G)(T),T;J	O<<5,T,T;J$8,T,T;U	a3;a1:
L(M)
a2:J$32,T,T;a3:E	T,V;W(G)(V),V;P	V,a4;J$1,O,O;R	O,I;s	a2;U	a1;a4:R	I,O;AP	a1;c$1,I,T;AS$2,K,a5;R	T,O;z	a6;c$40,H,H;E	H,H;A(G)(H),H;J	O<<4,H,H;J$24,H,H;J$1,O,K;U	ab;a5:R	T,O;z	a6;c$40,H,H;E	H,H;A(G)(H),H;J	O<<5,H,H;J$40,H,H;J$1,O,K;U	a8;a6:A	I,(G)(F);U	a1;a7:J$32,H,H;a8:E	H,O;W(G)(O),O;P	O,a9;J$1,K,K;R	K,I;s	a7;U	a6;a9:C	K,I;U	a6;aa:J$16,H,H;ab:E	H,O;W(G)(O),O;P	O,ac;J$1,K,K;R	K,I;s	aa;U	a6;ac:C	K,I;U	a6;ad:J$16,T,T;ae:E	T,V;W(G)(V),V;P	V,a4;J$1,O,O;R	O,I;s	ad;U	a1

TEXT ·Fn13848(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$48,F,H;E	H,H;A(G)(H),H;C	·_consts+1392(SB),I;A(G)(I),I;J$80,F,F;E	F,F;A(G)(F),F;Af$2,F,F;J	F<<1,F,F;J	I,F,F;c$36,H,I;E	I,I;c$48,H,K;E	K,K;W(G)(K),K;J$4,F,F;A(G)(I),I;AS$2,K,a1;Q	I,a0;c$40,H,H;E	H,H;A(G)(H),H;J$8,H,H;C	Y,K;U	a9;a0:E	F,F;A	Y,(G)(F);U	a3;a1:Q	I,a2;c$40,H,H;E	H,H;A(G)(H),H;J$8,H,H;C	Y,K;U	a5;a2:E	F,F;A	Y,(G)(F);a3:
L(M)
a4:J$32,H,H;a5:E	H,O;W(G)(O),O;P	O,a6;J$1,K,K;R	K,I;s	a4;U	a7;a6:E	F,F;A	K,(G)(F);U	a3;a7:C	I,K;U	a6;a8:J$16,H,H;a9:E	H,O;W(G)(O),O;P	O,a6;J$1,K,K;R	K,I;s	a8;U	a7

TEXT ·Fn13859(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	·_consts+1400(SB),O;Z	Y,(K)(O);C	·_consts+1408(SB),O;A(K)(O),O;P	O,a0
C	G,m+0(FP)
C	·_consts+1416(SB),O;A(K)(O),K;C	F,H;C	Y,I;C	K,F;C G,8a;S(F,H),16a;C I,24a;N ·gcasmFwdFn11970(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13863(SB),$48-20
D
C m+0(FP),G
C l0+8(FP),F
A l1+16(FP),H
C	32(G),I;C	·_consts+1424(SB),K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a2;J	I<<4,K,I;AH(I),(I,AB);C	Ty5(SB),K;AE	K,I;s	a1
C	G,m+0(FP)
C(AB),I;N(I)
C	m+0(FP),I
A	40(I),I;Q	I,a0
L(M)
a0:
L(M)
a1:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn13864(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+1432(SB),K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty6(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a1;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn13887(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;Q	H,a0;J$20,H,H;U	a3;a0:C$30719,G;a1:C	·_consts+1440(SB),H;A	G,(F)(H);C	Y,G
A G,r0+32(FP)
L(M)
a2:C	I,H;a3:J$1,H,I;E	H,K;Z(F)(K),K;q$255,K,O;R$32,O;s	a4;C	I,H;U	a3;a4:c$14,K,T;AQ$6,T;AK	a2;R$43,O;s	a5;C$1,G;U	a6;a5:R$45,O;s	a7;C	Y,G;a6:E	I,O;Z(F)(O),K;U	a8;a7:C$1,G;C	H,I;a8:c$48,K,H;R$9,H;AK	a9;J$1,I,I;C	Y,K;U	ac;a9:C	Y,H;aa:C	Y,I;c	H,I,K;R$0,G;n	NE,K,H,G;U	a1;ab:J$1,I,I;C	K,O;C	H,K;C	O,H;ac:J	K,K,K;J	K<<2,K,K;c	H,K,H;E	I,K;Z(F)(K),K;c$48,K,K;R$10,K;Ag	ab;U	aa

TEXT ·Fn13908(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1448(SB),I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn37926(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;AQ$1,G;s	a1;C	32(H),F;C	·_consts+832(SB),I;A(F)(I),F;R$8,F;z	a1;C	H,G;C G,8a;N ·Fn10920(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13933(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	·_consts+1456(SB),O;AC	Y,(K)(O);C	F,I;C$23776080,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13406(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13950(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$5,F;AK	a0;C	32(G),H;C	·_consts+1464(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8984268,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn13955(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$10,F;z	a0;R$15,F;s	a1;a0:C	32(G),G;C	·_consts+1472(SB),F;C$1,H;A	H,(G)(F);a1:
L(M)

TEXT ·Fn13957(SB),$48-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+1480(SB),H;W(F)(H),H;P	H,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn13954(SB);A 16a,G
C	m+0(FP),F
A	40(F),F;Q	F,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:
A G,r0+8(FP)
L(M)
a1:C	·_consts+1488(SB),H;W(F)(H),G
A G,r0+8(FP)
L(M)

TEXT ·Fn13969(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C G,8a;N ·Fn13957(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a2;a1:
L(M)
a2:Q	G,a3;C	32(F),G;C	·_consts+1472(SB),F;C$1,H;A	H,(G)(F);a3:
L(M)

TEXT ·Fn13974(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;A	I,44a;J$8,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a0
L(M)
a0:C	32(G),H;C	48a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	44a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn13976(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;C	·_consts+1496(SB),I;W(H)(I),H;AS$0,H,a1
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;N ·gcasmFwdFn11074(SB);A 16a,G
C	m+0(FP),G
A	40(G),F;P	F,a0
A	l0+8(FP),F
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn13963(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;P	G,a1;C	I,G;C G,8a;N ·Fn10920(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn13998(SB),$32-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1504(SB),I;A(H)(I),I;AS$31,I,a0
C	G,m+0(FP)
A	F,l0+8(FP)
AH	120(G),(H,I);C	688(H),H;C	G,F;C	I,G;N(H)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
C	G,I;a0:C	·_consts+1504(SB),K;q$511,F,F;A	F,(H)(K);C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14003(SB),$48-12
D
C m+0(FP),G
AH	120(G),(O,T);C	376(O),O;C	G,F;C$2,H;C	Y,I;C	Y,K;C	T,G;N(O);AY$31,G,a0
A G,r0+8(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),H;C	Y,I;c	G,I,I;A	I,(F)(H);C$-1,G
A G,r0+8(FP)
L(M)

TEXT ·Fn14004(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn14085(SB);A 16a,G
A	l0+8(FP),F
R	F,G;z	a0
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),H;C$63,I;A	I,(F)(H);C$-1,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn14005(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn14086(SB);A 16a,G
A	l0+8(FP),F
R	F,G;z	a0
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),H;C$63,I;A	I,(F)(H);C$-1,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn14006(SB),$48-12
D
C m+0(FP),G
AH	120(G),(O,T);C	376(O),O;C	G,F;C$5,H;C	Y,I;C	Y,K;C	T,G;N(O);AY$31,G,a0
A G,r0+8(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),H;C	Y,I;c	G,I,I;A	I,(F)(H);C$-1,G
A G,r0+8(FP)
L(M)

TEXT ·Fn14052(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:
C	m+0(FP),I
C	32(I),H;C	I,G;A	52a,F;a2:E	F,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);A	52a,G;P	G,a1;U	a0

TEXT ·Fn14055(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:
C	m+0(FP),I
C	32(I),H;C	I,G;A	52a,F;a2:A	F,48a;J$28,F,I;E	I,I;J$24,F,K;E	K,K;A(H)(K),F;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	48a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);A	52a,G;P	G,a1;U	a0

TEXT ·Fn14057(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;AQ$10,F;Ag	a0;C	32(G),H;C	·_consts+1512(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8646096,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14059(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$1,F,F;R$3,F;AK	a0;C	32(G),H;C	·_consts+1512(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8646096,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14116(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;Ah$16,F,H;w	H,F,H;C$4278255360,I;q	I,H,H;Ah$8,F,F;w	H>>8,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14128(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14127(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(K),F;C	·_consts+832(SB),H;A(F)(H),F;R$0,G;n	NE,F,Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn14131(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;C	·_consts+1520(SB),T;C$9796,V;A	V,(O)(T);AH	120(G),(O,T);C	88(O),O;c	H,F,I;C$10089,H;C	F,K;C	G,F;C	T,G;N(O);J$1,G,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14139(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;c$12,F,V;E	V,V;A(T)(V),T;AH	120(G),(V,X);C	456(V),V;J	F,H,K;E	H,g;C	G,F;C	T,H;C	I,O;C	X,G;C	g,I;N(V);Q	G,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn14140(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;c$12,F,V;E	V,V;A(T)(V),T;AH	120(G),(V,X);C	464(V),V;J	F,H,K;E	H,g;C	G,F;C	T,H;C	I,O;C	X,G;C	g,I;N(V);Q	G,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn14145(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
AH	120(G),(K,O);C	240(K),K;C	H,I;C	F,H;C	G,F;C	O,G;N(K);AY$31,G,a0
A G,r0+16(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),H;C	Y,I;c	G,I,I;A	I,(F)(H);C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14147(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
R$1,I;C$1,K;n	LS,K,I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn38025(SB);A 24a,G;P	G,a1
C	m+0(FP),G
C$9722665,F;C G,8a;A F,16a;N ·Fn14149(SB)
C	m+0(FP),H
A	40(H),H;P	H,a0;N Hp14(SB);U	a2;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:U	a2

TEXT ·Fn14148(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
R$1,F;C$1,H;n	LS,H,F,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;P	G,a1
C	m+0(FP),G
C$9722699,F;C G,8a;A F,16a;N ·Fn14149(SB)
C	m+0(FP),H
A	40(H),H;P	H,a0;N Hp14(SB);U	a2;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:U	a2

TEXT ·Fn14149(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+1528(SB),K;A(I)(K),H;A	H,68a;C G,8a;S(F,H),16a;N ·gcasmFwdFn37943(SB);A 24a,G
C	m+0(FP),G
A	40(G),I;P	I,a0;A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn37926(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn14160(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C$8,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn31610(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a2;AQ$2,G;s	a0;C	I,G;C$9722699,F;C G,8a;A F,16a;N ·Fn14149(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;N Hp14(SB);U	a4;a0:C	I,G;C G,8a;N ·gcasmFwdFn14151(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1;N Hp14(SB);U	a3;a1:
L(M)
a2:
L(M)
a3:U	a3;a4:U	a4

TEXT ·Fn14164(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;R$1,I;z	a3;E	F,I;A(H)(I),I;P	I,a0;C	Y,F;U	a2;a0:c$1,I,K;Af$5,I,O;J$12,F,F;E	F,F;A(H)(F),F;J	K<<2,F,F;E	F,F;c	I<<2,O,I;A(H)(F),F;Q	F,a1;J$32,I,H;CLZW	F,F;J$32,F,F;c	F,H,F;J$4,F,F;U	a2;a1:c$28,I,F;a2:R$65,F;u	LT,F;U	a4;a3:C	Y,F;a4:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14166(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;P	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$8,F,F;E	F,F;A(H)(F),F;R$1,F;C$-1,F;C$1,H;n	EQ,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1427(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	I,a0;C	32(G),K;C	·_consts+136(SB),O;A(K)(O),K;E	F,I;C	K,F;C G,8a;S(F,H),16a;C I,24a;N ·gcasmFwdFn11970(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
L(M)
a0:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn420(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn14283(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),F;A	F,68a;E	H,K;A(I)(K),H;A	H,64a;C G,8a;S(F,H),16a;N ·gcasmFwdFn14222(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	I,G;A	68a,F;A	64a,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14362(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;c$8,F,K;E	K,K;A(I)(K),K;R	K,H;z	a0;C	·_consts+832(SB),F;C$28,H;A	H,(I)(F);C$-1,G
A G,r0+16(FP)
L(M)
a0:c$24,F,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14363(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	H,a0;P	I,a1;a0:N Hp14(SB);U	a2;a1:C	32(G),G;J$4,F,K;E	K,K;A	H,(G)(K);E	F,F;A	I,(G)(F)
L(M)
a2:U	a2

TEXT ·Fn14364(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;Q	K,a0;P	H,a1;a0:N Hp14(SB);U	a2;a1:E	F,F;A(I)(F),F;R	F,H;n	EQ,K,Y,G
A G,r0+16(FP)
L(M)
a2:U	a2

TEXT ·Fn14365(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;J$8,F,O;E	O,O;J$8,F,T;E	T,T;R$1,H;C$1,V;n	LS,V,H,H;A	H,(I)(K);A	F,(I)(O);C	T,48(G);S(V,Y),40(G)
L(M)

TEXT ·Fn14377(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$52,F,T;E	T,T;C	T,80a;A(O)(T),K;C	H,F;C$1,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn37944(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a3;C	32(O),H
A	l3+20(FP),I
E	I,I;A	G,(H)(I);C	80a,I;A(H)(I),F;J$68,F,I;E	I,I;A(H)(I),I;AS$31,I,a0;E	F,F;A(H)(F),F;U	a2;a0:A	F,76a;E	F,H;C	H,80a;C	O,G;C G,8a;A F,16a;N ·gcasmFwdFn37920(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;C	80a,K;A(I)(K),I;Q	G,a1;A	I,72a;C	H,G;A	76a,F;C G,8a;A F,16a;N ·gcasmFwdFn37921(SB);A	72a,I;a1:C	I,F;a2:AG$5,F,$1,F;R$0,F;u	EQ,G
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn14433(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$12,F,H;E	H,H;C	Y,(G)(H);J$4,F,H;E	H,H;C	Y,(G)(H);E	F,F;C$27832196,H;A	H,(G)(F)
L(M)

TEXT ·Fn14438(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,H;U	a2;a0:C	32(G),H;E	F,I;W(H)(I),H;P	H,a1;C	Y,H;U	a2;a1:J$1,F,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;J$1,G,H;a2:C	H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14449(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	I,K;C	H,I;C$2047,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn37964(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:C	32(O),G
A	l0+8(FP),F
J$2047,F,F;E	F,F;Z	Y,(G)(F)
L(M)

TEXT ·Fn14460(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),I;Q	I,a0;C	Y,F;U	a4;a0:E	F,I;A(H)(I),F;J$68,F,I;E	I,I;A(H)(I),I;AS$31,I,a1;E	F,F;A(H)(F),F;U	a3;a1:
C	G,m+0(FP)
A	F,60a;E	F,H;C	H,64a;C G,8a;A F,16a;N ·gcasmFwdFn37920(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;C	64a,K;A(I)(K),I;Q	G,a2;A	I,56a;C	H,G;A	60a,F;C G,8a;A F,16a;N ·gcasmFwdFn37921(SB);A	56a,I;a2:C	I,F;a3:AG$4,F,$1,F;R$0,F;u	NE,F;a4:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14580(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$44,F,F;E	F,F;A(H)(F),F;R$5,F;s	a0;C$1,G
A G,r0+16(FP)
L(M)
a0:R$7,F;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14581(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$16,F,F;E	F,F;A(I)(F),F;AU	H,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14582(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$16,F,F;E	F,F;A(H)(F),F;AG$4,F,$1,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14583(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$16,F,F;E	F,F;A(H)(F),F;q$1,F,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14607(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;A	80(G),V;A	V,84a;c$16,V,X;A	X,80(G);c$4,V,V;E	V,V;A	O,(T)(V);C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn14608(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0
L(M)
a0:A	84a,G;A	G,80(T)
L(M)

TEXT ·Fn14611(SB),$96-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),T;A	80(G),V;A	V,84a;c$16,V,O;A	O,80(G);E	O,V;A	I,(T)(V);C	H,I;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·Fn14607(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0
L(M)
a0:A	84a,G;A	G,80(T)
L(M)

TEXT ·Fn14615(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;A	80(G),V;A	V,84a;c$16,V,O;A	O,80(G);E	O,V;A	I,(T)(V);C	H,I;C$599,K;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·Fn14607(SB)
C	m+0(FP),T
A	40(T),V;Q	V,a0
L(M)
a0:A	84a,G;A	G,80(T)
L(M)

TEXT ·Fn14624(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),T;C	·_consts+1536(SB),V;J	V,F,V;E	V,V;A(T)(V),X;AF$-2147483648,X,X;A	X,(T)(V);C	I,H;C	K,I;C	O,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn14780(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn14627(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a1
C	G,m+0(FP)
C	32(G),K;J$20,H,O;E	O,O;A(K)(O),I;J$1644,F,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14628(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14632(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$1644,F,K;C	H,I;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14628(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;J$8,G,H;E	H,H;A(F)(H),F;C$10177,H;R	H,F;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14634(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$1644,F,K;C	H,I;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14628(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;J$8,G,H;E	H,H;A(F)(H),F;C$10178,H;R	H,F;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14645(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	I,a0;C	32(G),K;J$24,I,O;E	O,O;A(K)(O),K;Q	K,a0
C	G,m+0(FP)
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14633(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn14653(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;C	·_consts+1544(SB),T;J	T,F,T;E	T,T;A(O)(T),O;R$0,O;C$24026496,O;C$24026472,T;n	NE,O,T,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn14654(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn14670(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	I,a0;C	32(G),O;J$24,I,T;E	T,T;A(O)(T),O;P	O,a1;a0:
C	G,m+0(FP)
C$598,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·Fn14611(SB)
C	m+0(FP),O
A	40(O),O;P	O,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn14706(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;AG$3,F,$1,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14707(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;AG$4,F,$1,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14708(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14709(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
c$9,F,H;A	H,I;q$31,I,I;C$8388619,K;Aa	I,K,I;R$24,H;u	LO,H;q	I,H,H;R$13,F;u	EQ,F;AF	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14712(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;AG$6,F,$1,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14713(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,I;E	I,I;A(H)(I),H;q$64,H,H;J$32,F,I;R$0,H;n	EQ,F,I,F;a0:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14714(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+1552(SB),I;J	F<<2,I,I;E	I,I;A(H)(I),H;q$32,H,H;c$32,F,I;R$0,H;n	EQ,F,I,F;a0:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn14753(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Q	F,a1
C	G,m+0(FP)
R$13,H;C$14,K;n	EQ,K,H,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14597(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn14770(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),K;J$1,K,O;A	O,(H)(I);J$4,F,F;E	F,F;A(H)(F),F;J	F,K,F;E	F,F;W(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn14937(SB),$32-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;R$1,K;s	a1;J$12,F,F;E	F,F;A(I)(F),F;P	F,a0
A	H,l1+12(FP)
A	F,20a;N Hp141(SB);A	20a,F
A	l1+12(FP),H
a0:Q	F,a3;UDIVW	F,H,F;U	a2;a1:C	Y,F;a2:C	F,G
A G,r0+16(FP)
L(M)
a3:N	Tdiv(SB);AR$0

TEXT ·Fn15020(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$3,F,H;AQ$9,H;AP	a0;C$9,F;U	a1;a0:C$2,H;c	F,H,F;a1:C	32(G),H;C	·_consts+1560(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn15039(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;A	80(G),O;c$16,O,T;A	T,80(G);c$4,O,O;E	O,O;A	H,(K)(O);C	·_consts+1528(SB),O;A(K)(O),K;C	H,I;C	F,H;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn38011(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn15077(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$20,F,I;E	I,I;W(H)(I),I;AU$3,I;z	a1;C	Y,F;U	a2;a1:E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15078(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$20,F,I;E	I,I;W(H)(I),I;AU$3,I;z	a1;C	Y,F;U	a2;a1:E	F,I;A(H)(I),I;J$8,F,F;E	F,F;A(H)(F),F;J	F,I,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15080(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$20,F,I;E	I,I;W(H)(I),I;AU$3,I;z	a1;C	Y,F;U	a2;a1:J$8,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15081(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$20,F,I;E	I,I;W(H)(I),I;AU$3,I;z	a1;C	Y,F;U	a2;a1:J$12,F,I;E	I,I;A(H)(I),I;J$8,F,F;E	F,F;A(H)(F),F;c	F,I,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15082(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,F;U	a2;a0:C	32(G),H;J$20,F,I;E	I,I;W(H)(I),I;AU$3,I;z	a1;C$-1,F;U	a2;a1:J$8,F,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15101(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
w	H,F,F;J	H<<5,F,F;AG$26,H,$5,H;J	F,H,F;AF$-2147483648,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15102(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	I,K;C$1,O;C	H,I;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15103(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a2;Q	G,a0;C	32(T),F;J$4,G,H;E	H,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15104(SB),$96-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C	H,F;C	Y,H;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15103(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;C	32(T),F;P	G,a0
A	l0+8(FP),G
E	G,G;C	Y,(F)(G)
L(M)
a0:E	G,G;C(F)(G),G
A	l0+8(FP),H
E	H,H;C	G,(F)(H)
L(M)
a1:
L(M)

TEXT ·Fn15105(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	I,K;C	Y,O;C	H,I;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15103(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a2;Q	G,a0;C	32(T),F;J$4,G,H;E	H,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15106(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C$-1,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15103(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;P	G,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(T),F;J$4,G,H;E	H,H;A(F)(H),G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15144(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+1568(SB),H;A	Y,(G)(H);C	·_consts+1576(SB),H;R$0,F;C$10313,I;n	NE,F,I,F;A	F,(G)(H)
L(M)

TEXT ·Fn15153(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,V;A	V,80(G);c$4,T,T;E	T,T;A	I,(O)(T);C	I,K;C	H,I;C$8852330,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15157(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn15154(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,V;A	V,80(G);c$4,T,T;E	T,T;A	I,(O)(T);C	I,K;C	H,I;C$8644516,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15157(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn15155(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,V;A	V,80(G);c$4,T,T;E	T,T;A	I,(O)(T);C	I,K;C	H,I;C$8852560,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15157(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn15156(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,V;A	V,80(G);c$4,T,T;E	T,T;A	I,(O)(T);C	I,K;C	H,I;C$8649546,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15157(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn15164(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn15163(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C	32(H),F;J$12,G,H;E	H,H
A	l1+12(FP),I
A	I,(F)(H);Q	I,a0;E	I,H;A(F)(H),I;J$1,I,I;A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15172(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	Y,K;C	I,O;C	Y,T;C	Y,V;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn15168(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:R$1,G;n	NE,G,Y,F;R$0,G;C$-1,H;n	NE,F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15173(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	K,O;C	Y,T;C	Y,V;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn15168(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:R$1,G;n	NE,G,Y,F;R$0,G;C$-1,H;n	NE,F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15174(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	Y,T;C	Y,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn15168(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:R$1,G;n	NE,G,Y,F;R$0,G;C$-1,H;n	NE,F,H,G
A G,r0+32(FP)
L(M)

TEXT ·Fn15175(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	I,O;C	K,T;C$1,V;C	Y,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn15168(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:R$1,G;n	NE,G,Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn15176(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	O,T;C$1,V;C	K,O;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn15168(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:R$1,G;n	NE,G,Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn15277(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a4;C	32(G),H;J$396,F,I;E	I,I;A(H)(I),I;J$388,F,F;E	F,F;A(H)(F),F;R$3,I;z	a0;C	Y,F;U	a3;a0:c$1,F,H;R$2,H;AP	a1;C$1,F;U	a3;a1:c$115,F,H;R$2,H;AP	a2;C$1,F;U	a3;a2:c$1500,F,F;R$100,F;u	LO,F;a3:C	F,G
A G,r0+16(FP)
L(M)
a4:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15293(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
P	F,a0;C	Y,G;U	a2;a0:P	H,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C	Y,I;C$1,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15294(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a3;P	G,a2;C	Y,G;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15309(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1584(SB),I;A(H)(I),G;A	F,(H)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn15310(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+1592(SB),I;A(H)(I),G;A	F,(H)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn15312(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$36,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$4,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15313(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$36,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$28,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15314(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$36,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$32,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15315(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$40,F,F;E	F,F;A(H)(F),F;R$1,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15316(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$44,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15317(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$48,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15355(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),G;J$4,F,I;E	I,I;A(G)(I),I;c$1,I,I;R$1,I;AK	a0;J$36,F,F;E	F,F;A	H,(G)(F);a0:
L(M)

TEXT ·Fn15376(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:C	32(G),H;a2:J$24,F,I;E	I,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn15363(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn15400(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$18,I;s	a1;C	Y,F;U	a2;a1:J$16,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15432(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A	80(G),I;A	I,68a;c$16,I,K;A	K,80(G);c$4,I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn15431(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;A	68a,H;c$4,H,K;E	K,K;A(F)(K),G;A	H,80(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn15470(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1
C	G,m+0(FP)
A	F,l0+8(FP)
C$9439340,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;R$0,G;Aq	a0
C	m+0(FP),I
C	32(I),K
A	l0+8(FP),F
E	F,O;W(K)(O),O;Q	O,a6;C	·_consts+1600(SB),T;W(K)(T),V;C	F,H;U	a8;a0:
A	l0+8(FP),G
U	a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:Q	G,a3
C	m+0(FP),G
A	l0+8(FP),F
C$9582413,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn15466(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a4
A G,r0+16(FP)
L(M)
a3:
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn15578(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:
A G,r0+16(FP)
L(M)
a6:C	Y,G;U	a2;a7:J$1,F,F;a8:q$255,O,O;R	O,V;s	ab;C$9439340,O;R	O,F;z	ac;C	Y,O;U	aa;a9:J$1,O,O;aa:J	F,O,X;E	X,X;W(K)(X),X;J	O,T,g;E	g,g;W(K)(g),g;R	X,g;s	ab;c$1,G,g;R	g,O;z	ae;P	X,a9;U	ad;ab:J$1,F,O;E	O,O;W(K)(O),O;P	O,a7;U	af;ac:C	F,G;U	a2;ad:C	F,G;U	a2;ae:C	F,G;U	a2;af:C	H,F;U	a6

TEXT ·Fn155(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$16,H,T;E	T,T;A(O)(T),T;c$3,T,V;R$4,V;Ac	a5;R$3,T;s	a1;J$20,H,T;E	T,T;y(O)(T),T;J$22,H,V;E	V,V;W(O)(V),O;C$28261,V;w	T,V,T;C$100,V;w	O,V,O;AF	T,O,O;Q	O,a0;C	Y,O;U	ac;a0:C$1,O;U	ac;a1:R$5,T;s	a3;J$20,H,T;E	T,T;A(O)(T),T;J$24,H,V;E	V,V;W(O)(V),O;C$1918989427,V;w	T,V,T;C$116,V;w	O,V,O;AF	T,O,O;Q	O,a2;C	Y,O;U	ac;a2:C$1,O;U	ac;a3:R$7,T;s	ab;J$20,H,T;E	T,T;A(O)(T),T;J$23,H,V;E	V,V;A(O)(V),O;C$1920103779,V;w	T,V,T;C$1953391986,V;w	O,V,O;AF	T,O,O;Q	O,a4;C	Y,O;U	ac;a4:C$1,O;U	ac;a5:R$8,V;Ac	a9;R$8,T;s	a7;J$20,H,T;E	T,T;C(O)(T),O;C$7809653462537629289,T;AE	T,O;z	a6;C	Y,O;U	ac;a6:C$1,O;U	ac;a7:R$11,T;s	ab;J$20,H,T;E	T,T;C(O)(T),T;J$23,H,V;E	V,V;C(O)(V),O;C$7954890152741135730,V;w	T,V,T;C$8315161612809040501,V;w	O,V,O;AF	T,O,O;Aw	O,a8;C	Y,O;U	ac;a8:C$1,O;U	ac;a9:R$16,T;s	aa;J$20,H,T;E	T,T;C(O)(T),T;J$28,H,V;E	V,V;C(O)(V),O;C$6874010861743337065,V;w	T,V,T;C$7310575178854198885,V;w	O,V,O;AF	T,O,O;AE$0,O;u	EQ,O;U	ac;aa:R$18,T;s	ab;J$20,H,T;E	T,T;C(O)(T),T;J$28,H,V;E	V,V;C(O)(V),V;J$36,H,X;E	X,X;y(O)(X),O;C$6874010861743337065,X;w	T,X,T;C$7017839073089909875,X;w	V,X,V;AF	T,V,T;C$25972,V;w	O,V,O;AF	O,T,O;AE$0,O;u	EQ,O;U	ac;ab:C	Y,O;ac:
C	G,m+0(FP)
Q	O,ad;J$20,H,H;C$9000617,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn12053(SB)
C	m+0(FP),I
A	40(I),I;P	I,ae;C$28089064,G
A G,r0+24(FP)
L(M)
ad:C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13568(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,af;ae:C	Y,G
A G,r0+24(FP)
L(M)
af:
A G,r0+24(FP)
L(M)

TEXT ·Fn15508(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;P	F,a0;C	Y,F;U	a7;a0:C	32(G),T;J$44,F,V;E	V,V;A(T)(V),V;P	V,a1;C	Y,F;U	a7;a1:A	80(G),X;c$16,X,g;A	g,80(G);P	I,a2;C	Y,F;U	a6;a2:J$4,V,g;E	g,g;A(T)(g),g;P	g,a3;C	Y,F;U	a6;a3:
C	G,m+0(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
A	V,100a;A	X,96a;J$16,V,V;E	V,V;A(T)(V),F;C	Y,O;C	H,T;C	I,H;C	K,I;C	T,K;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15169(SB);A 40a,G;A	96a,T;c$4,T,T;A	100a,F
A	l2+16(FP),H
A	l3+20(FP),I
A	l1+12(FP),K
C	G,O
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn15170(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;A	96a,X;c$4,X,g;E	g,g;A(V)(g),g;P	g,a4;C	Y,F;U	a5;a4:J$16,G,F;E	F,F;A(V)(F),F;a5:C	T,G;a6:A	X,80(G);a7:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1551(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$43,F,I;E	I,I;W(G)(I),I;E	H,K;Z	I,(G)(K);J$44,F,I;E	I,I;y(G)(I),I;J$1,H,K;E	K,K;AC	I,(G)(K);J$4,F,F;E	F,F;A(G)(F),F;J$52,F,F;E	F,F;A(G)(F),F;J$4,H,H;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn15516(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	F,a3;C	32(G),V;J$40,F,X;E	X,X;A(V)(X),F;Q	F,a2;A	80(G),X;c$16,X,g;A	g,80(G);Q	H,a1;J$4,F,g;E	g,g;A(V)(g),g;Q	g,a0;J$16,F,g;E	g,g;A(V)(g),g;E	H,d;W(V)(d),d;C$15104,f;w	g,f,f;Ah$17,g,g;Q	d,a6;J$1,H,j;U	ad;a0:C	Y,F;U	a5;a1:C	Y,F;U	a5;a2:C	Y,G;U	a4;a3:C	Y,G;a4:
A G,r0+24(FP)
L(M)
a5:A	X,80(G);C	F,G;U	a4;a6:J	f<<3,f,d;J	g,d,g;Ah$25,g,g;J	g<<2,g,g;Q	I,a7;E	I,f;W(V)(f),f;Q	f,a7;J$1,I,j;U	ab;a7:
C	G,m+0(FP)
A	X,92a;J	d<<3,d,V;J	g,V,g;c$4,X,T;c$4,X,X;E	X,X;C	X,96a;Ah$25,g,X;J	X<<2,X,X;w	X,V,V;Ah$18,X,g;J	V,g,V;w	X,V,X;Ah$6,V,g;J	X,g,X;w	V,X,V;Ah$27,X,g;J	V,g,V;w	X,V,X;Ah$8,V,V;J	X,V,O;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn15170(SB);A 40a,G
C	m+0(FP),V
C	32(V),X;C	96a,g;A(X)(g),g;P	g,a8;C	Y,F;U	a9;a8:J$16,G,F;E	F,F;A(X)(F),F;a9:C	V,G;A	92a,X;U	a5;aa:J$1,j,j;ab:q$255,f,f;J	d,f,d;J	d<<3,d,d;J	g,d,g;E	j,f;W(V)(f),f;Ah$25,g,g;J	g<<2,g,g;P	f,aa;U	a7;ac:J$1,j,j;C	d,K;C	f,d;C	K,f;ad:q$255,d,d;J	f,d,d;J	d<<3,d,d;J	g,d,g;E	j,f;W(V)(f),f;Ah$25,g,g;J	g<<2,g,g;P	f,ac;C	d,f;U	a6

TEXT ·Fn15518(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a3;C	32(G),I;J$36,F,K;E	K,K;A(I)(K),K;Q	K,a2;Q	H,a1;J$4,K,O;E	O,O;A(I)(O),O;Q	O,a0;J$16,K,T;E	T,T;A(I)(T),T;E	H,V;W(I)(V),V;C$15104,X;w	T,X,X;Ah$17,T,T;Q	V,a5;J$1,H,g;U	aj;a0:C	Y,G;U	a4;a1:C	Y,G;U	a4;a2:C	Y,G;U	a4;a3:C	Y,G;a4:
A G,r0+16(FP)
L(M)
a5:E	K,V;A(I)(V),V;C$81,g;AI	X,g,g;J	X<<3,X,X;J	T,X,T;c$1,O,O;Ah$25,T,T;J	T<<2,T,T;J	T,g,T;Ah$25,T,T;J	T<<2,T,T;w	T,g,X;Ah$18,T,g;J	X,g,X;w	T,X,T;Ah$6,X,g;J	T,g,T;w	X,T,X;Ah$27,T,g;J	X,g,X;w	T,X,T;Ah$8,X,X;J	T,X,T;q	T,O,X;Af$2,X,g;J	g<<2,g,g;J	V,g,g;E	g,d;A(I)(d),d;Q	d,a6
C	G,m+0(FP)
A	H,l1+12(FP)
A	K,68a;A	V,84a;A	T,80a;A	O,64a;A	X,76a;C	Y,F;U	a8;a6:C	Y,G;U	a4;a7:C	f,d;C	j,F;a8:AF$-2147483648,T,f;R	f,d;s	ac;A	g,72a;A	F,60a;J$4,g,d;E	d,d;J$12,K,f;E	f,f;A(I)(d),d;A(I)(f),f;Q	f,a9;R	d,H;s	a9;J$8,g,f;E	f,f;A(I)(f),f;P	f,a9;J$12,g,f;E	f,f;A(I)(f),f;Q	f,ag;a9:C	d,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;Q	G,aa;C	I,G;A	60a,F
A	l1+12(FP),H
A	64a,O;A	80a,T;A	84a,V;A	76a,X;A	72a,g;C	K,I;A	68a,K;U	ac;aa:A	72a,O;J$8,O,T;E	T,T;A(K)(T),T;Q	T,ab;C	I,G;A	60a,F
A	l1+12(FP),H
A	80a,T;A	84a,V;A	76a,X;C	O,g;C	K,I;A	68a,K;A	64a,O;U	ac;ab:J$12,O,T;E	T,T;A(K)(T),T;Q	T,ah;C	I,G;A	60a,F
A	l1+12(FP),H
A	80a,T;A	84a,V;A	76a,X;C	O,g;C	K,I;A	68a,K;A	64a,O;ac:J	F,X,d;J$1,d,f;AU	O,f;z	ad;J$20,g,g;U	ae;ad:C	V,g;ae:E	g,f;A(I)(f),f;Q	f,af;J$1,F,j;c	f,d,d;J$1,d,d;q	O,d,d;R	j,d;AP	a7;C	Y,G;U	a4;af:C	Y,G;U	a4;ag:C	g,O;C	I,K;ah:J$16,O,F;E	F,F;A(K)(F),G;U	a4;ai:J$1,g,g;C	X,F;C	V,X;C	F,V;aj:q$255,V,V;J	X,V,V;J	V<<3,V,V;J	T,V,T;E	g,X;W(I)(X),X;Ah$25,T,T;J	T<<2,T,T;P	X,ai;C	V,X;U	a5

TEXT ·Fn15520(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$40,F,F;E	F,F;A(G)(F),F;R$2,F;s	a0;E	H,F;A(G)(F),H;J$1,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn15540(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$2,F,F;R$73,F;AK	a0;C	32(G),H;C	·_consts+1608(SB),I;J	F<<1,I,F;E	F,F;y(H)(F),F;U	a1;a0:C$1500,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15541(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a4
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn37926(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a3;Q	G,a2;C	32(H),F;C	·_consts+832(SB),H;A(F)(H),H;c$2,H,H;R$73,H;AK	a0;C	·_consts+1608(SB),I;J	H<<1,I,H;E	H,H;y(F)(H),F;U	a1;a0:C$1500,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15568(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+1616(SB),H;C$10382,I;R	I,F;n	NE,F,Y,F;A	F,(G)(H)
L(M)

TEXT ·Fn15588(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;R$0,G;n	GT,G,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15618(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;A	80(G),K;A	K,52a;c$16,K,O;A	O,80(G);c$4,K,K;E	K,K;A	H,(I)(K);C G,8a;S(F,H),16a;N ·gcasmFwdFn15161(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:A	52a,G;A	G,80(I)
L(M)

TEXT ·Fn15628(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),I;U	a2;a0:
L(M)
a1:C	32(G),I;a2:E	F,K;A(I)(K),I;A	I,52a;C	F,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn15617(SB)
C	m+0(FP),G
A	40(G),I;P	I,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn15632(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a1
C	G,m+0(FP)
C$24060368,H;C$100,I;C$40,K;C$10392,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn37970(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15633(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),F;E	H,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;P	G,a0
C	m+0(FP),G
C	32(G),I
A	l0+8(FP),K
J$4,K,K;E	K,K;A(I)(K),F
A	l1+12(FP),K
J$4,K,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn1565(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),F;J$52,F,K;E	K,K;A(I)(K),K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a2;J	I<<4,K,I;AH(I),(I,AB);C	Ty7(SB),K;AE	K,I;s	a1
C	G,m+0(FP)
A	H,l1+12(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;C	G,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)
a1:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn15667(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C$-1,G;U	a2;a0:P	H,a1;C$-1,G;U	a2;a1:
C	G,m+0(FP)
C	32(G),K;E	F,O;A(K)(O),I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn15668(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn15680(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G;U	a2;a0:C	32(G),H;J$8,F,I;E	I,I;A(H)(I),F;P	F,a1;C$-1,G;U	a2;a1:
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn15551(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn157(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$16,H,T;E	T,T;A(O)(T),T;c$3,T,V;R$4,V;Ac	a5;R$3,T;s	a1;J$20,H,T;E	T,T;y(O)(T),T;J$22,H,V;E	V,V;W(O)(V),O;C$28261,V;w	T,V,T;C$100,V;w	O,V,O;AF	T,O,O;Q	O,a0;C	Y,O;U	ac;a0:C$1,O;U	ac;a1:R$5,T;s	a3;J$20,H,T;E	T,T;A(O)(T),T;J$24,H,V;E	V,V;W(O)(V),O;C$1918989427,V;w	T,V,T;C$116,V;w	O,V,O;AF	T,O,O;Q	O,a2;C	Y,O;U	ac;a2:C$1,O;U	ac;a3:R$7,T;s	ab;J$20,H,T;E	T,T;A(O)(T),T;J$23,H,V;E	V,V;A(O)(V),O;C$1920103779,V;w	T,V,T;C$1953391986,V;w	O,V,O;AF	T,O,O;Q	O,a4;C	Y,O;U	ac;a4:C$1,O;U	ac;a5:R$8,V;Ac	a9;R$8,T;s	a7;J$20,H,T;E	T,T;C(O)(T),O;C$7809653462537629289,T;AE	T,O;z	a6;C	Y,O;U	ac;a6:C$1,O;U	ac;a7:R$11,T;s	ab;J$20,H,T;E	T,T;C(O)(T),T;J$23,H,V;E	V,V;C(O)(V),O;C$7954890152741135730,V;w	T,V,T;C$8315161612809040501,V;w	O,V,O;AF	T,O,O;Aw	O,a8;C	Y,O;U	ac;a8:C$1,O;U	ac;a9:R$16,T;s	aa;J$20,H,T;E	T,T;C(O)(T),T;J$28,H,V;E	V,V;C(O)(V),O;C$6874010861743337065,V;w	T,V,T;C$7310575178854198885,V;w	O,V,O;AF	T,O,O;AE$0,O;u	EQ,O;U	ac;aa:R$18,T;s	ab;J$20,H,T;E	T,T;C(O)(T),T;J$28,H,V;E	V,V;C(O)(V),V;J$36,H,X;E	X,X;y(O)(X),O;C$6874010861743337065,X;w	T,X,T;C$7017839073089909875,X;w	V,X,V;AF	T,V,T;C$25972,V;w	O,V,O;AF	O,T,O;AE$0,O;u	EQ,O;U	ac;ab:C	Y,O;ac:
C	G,m+0(FP)
Q	O,ad
A	I,l2+16(FP)
J$20,H,H;C$9000617,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn12053(SB)
C	m+0(FP),I
A	40(I),I;P	I,ae
A	l2+16(FP),G
A G,r0+24(FP)
L(M)
ad:C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13558(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,af;ae:C	Y,G
A G,r0+24(FP)
L(M)
af:
A G,r0+24(FP)
L(M)

TEXT ·Fn15779(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G;U	a4;a0:C	32(G),H;J$12,F,I;E	I,I;A(H)(I),H;Q	H,a1;C	Y,G;U	a4;a1:
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,64a;C G,8a;A F,16a;N ·gcasmFwdFn15749(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;C	32(G),H;C	64a,I;A(H)(I),H;Q	H,a2;C	Y,G;U	a4;a2:
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn15750(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a4;a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:
A G,r0+16(FP)
L(M)

TEXT ·Fn15800(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a1;C	32(G),F;C$8850815,I;R	I,H;s	a0;C$1,G;U	a5;a0:C	H,G;C$8850815,I;U	a3;a1:C$-1,G
A G,r0+16(FP)
L(M)
a2:J$1,H,H;J$1,I,I;a3:E	H,K;W(F)(K),K;E	I,O;W(F)(O),O;R	K,O;s	a4;P	K,a2;C	G,H;C$1,G;U	a5;a4:C	G,H;C	Y,G;a5:P	G,a7;C$8763907,I;R	I,H;z	a6;C$8763907,G;U	aa;a6:C$1,G;U	a8;a7:C$1,G
A G,r0+16(FP)
L(M)
a8:R$0,G;u	NE,G
A G,r0+16(FP)
L(M)
a9:J$1,H,H;J$1,G,G;aa:E	H,I;W(F)(I),I;E	G,K;W(F)(K),K;R	I,K;s	ab;P	I,a9;C$1,G;U	a8;ab:C	Y,G;U	a8

TEXT ·Fn15801(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;Q	I,a2;C	32(G),F;C$8850815,I;R	I,H;s	a0;C$1,G;U	a6;a0:P	H,a1;C	Y,G;U	a6;a1:C	H,G;C$8850815,I;U	a4;a2:C$-1,G
A G,r0+32(FP)
L(M)
a3:J$1,H,H;J$1,I,I;a4:E	H,K;W(F)(K),K;E	I,O;W(F)(O),O;R	K,O;s	a5;P	K,a3;C	G,H;C$1,G;U	a6;a5:C	G,H;C	Y,G;a6:P	G,a9;C$8763907,I;R	I,H;z	a8;Q	H,a7;C$8763907,G;U	ac;a7:C	Y,G;U	aa;a8:C$1,G;U	aa;a9:C$1,G
A G,r0+32(FP)
L(M)
aa:R$0,G;u	NE,G
A G,r0+32(FP)
L(M)
ab:J$1,H,H;J$1,G,G;ac:E	H,I;W(F)(I),I;E	G,K;W(F)(K),K;R	I,K;s	ad;P	I,ab;C$1,G;U	aa;ad:C	Y,G;U	aa

TEXT ·Fn1585(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$8,F,K;E	K,K;W(I)(K),K;R$1,K;z	a0;E	F,K;C	·_consts+144(SB),O;A(I)(O),O;AH	56(G),(T,V);A(I)(K),F;AE	V,O;AP	a4;J	O<<4,T,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a3;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a0:E	F,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)
a3:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a4:N	Tbnd(SB);AR$0

TEXT ·Fn15991(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$52,F,O;E	O,O;A(K)(O),O;J$76,O,O;E	O,O;A(K)(O),F;Q	F,a0
C	G,m+0(FP)
C	H,I;C$10456,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn15180(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn160(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn13408(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),H;C	·_consts(SB),I;A(H)(I),F;Q	F,a2;C G,8a;A F,16a;N ·gcasmFwdFn378(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(H),H;a2:C	·_consts+8(SB),F;A	Y,(H)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1600(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;P	F,a0;C	Y,O;U	a2;a0:E	F,O;A(K)(O),O;P	O,a1;C	Y,O;U	a2;a1:E	O,O;A(K)(O),O;a2:
C	G,m+0(FP)
P	O,a3;C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a3:J$28,O,O;E	O,O;A(K)(O),K;C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·Fn1768(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1601(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;P	F,a0;C	Y,O;U	a2;a0:E	F,O;A(K)(O),O;P	O,a1;C	Y,O;U	a2;a1:E	O,O;A(K)(O),O;a2:
C	G,m+0(FP)
P	O,a3;C$11,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1428(SB)
C	m+0(FP),I
A	40(I),I;P	I,a4;C$-1,G
A G,r0+16(FP)
L(M)
a3:J$24,O,O;E	O,O;A(K)(O),K;C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·Fn1768(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16053(SB),$48-8
D
C m+0(FP),G
C	32(G),F;C	·_consts+1624(SB),H;W(F)(H),F;Q	F,a0
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn16051(SB)
C	m+0(FP),F
A	40(F),H;P	H,a1;C	32(F),G;C	·_consts+1624(SB),F;Z	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn16132(SB),$16-20
D
C m+0(FP),G
t l0+8(FP),F0
t	F0,F;q$9223372036854775807,F,F;t	F,F1;Aj$(0.0),F0;C$1,F;C$-1,H;n	GT,F,H,F;t	·gcf64_7ff0000000000000(SB),F0;Aj	F0,F1;n	EQ,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16194(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,F;U	a3;a0:Q	H,a1;C	Y,F;U	a3;a1:C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;P	F,a2;C	Y,F;U	a3;a2:J$4,F,F;E	F,F;A(H)(F),F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16206(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),I;J$12,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
A	F,l0+8(FP)
E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn16207(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0
A	l0+8(FP),F
C	G,H;C	I,G;C G,8a;S(F,H),16a;N ·gcasmFwdFn16145(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn16309(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),G;Q	G,a0;J$12,G,I;E	I,I;A(H)(I),I;A	I,(H)(F);a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn16311(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,I;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),I;P	I,a1;C	Y,I;U	a2;a1:J$12,I,K;E	K,K;A(H)(K),K;A	K,(H)(F);a2:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16313(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$664,F,T;E	T,T;A(O)(T),T;J$660,F,V;E	V,V;C	V,64a;A(O)(V),H;C	T,F;C$9133198,I;C$20,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:C	32(O),G;C	64a,F;C	Y,(G)(F)
L(M)

TEXT ·Fn16315(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$292,F,I;E	I,I;C	I,64a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17198(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	64a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$296,I,I;E	I,I;C	I,64a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17985(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:
L(M)
a1:C	32(H),G;C	64a,F;A	Y,(G)(F)
L(M)

TEXT ·Fn16371(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),I;A	96(G),K;c	K,I,K;R$65536,K;BA	a0;N Hp14(SB);U	a4;a0:c$32,I,I;A	I,80(G);AH	56(G),(I,K);A	H,O;AE	K,O;AP	a3;J	O<<4,I,I;AH(I),(I,AB);C	Ty6(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;Q	I,a1;C	Y,G
A G,r0+16(FP)
L(M)
a1:A	80(H),F;J$32,F,F;A	F,80(H)
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);a4:AR$0;U	a4

TEXT ·Fn16373(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),I;A	96(G),K;c	K,I,K;R$65536,K;BA	a0;N Hp14(SB);U	a4;a0:c$32,I,I;A	I,80(G);AH	56(G),(I,K);A	H,O;AE	K,O;AP	a3;J	O<<4,I,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;Q	I,a1
L(M)
a1:A	80(H),G;J$32,G,G;A	G,80(H)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);a4:AR$0;U	a4

TEXT ·Fn16384(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),X;J$216,F,g;E	g,g;A(X)(g),g;J$84,g,d;E	d,d;J$76,g,g;E	g,g;A(X)(g),g;AH	56(G),(f,j);A(X)(d),V;AE	j,g;AP	a2;J	g<<4,f,X;AH(X),(X,AB);C	Ty8(SB),g;AE	g,X;s	a1
C	G,m+0(FP)
C(AB),X;C	Y,O;C	K,T;C	I,K;C	H,I;C	F,H;C	Y,F;N(X)
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	X,G;C	g,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn16390(SB),$64-12
D
C m+0(FP),G
Z(G),l;C	Y,F;C$21,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a2;Q	G,a0;C	32(I),F;E	G,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+8(FP)
L(M)
a2:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn16391(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;q$255,H,H;R$14,H;AK	a0;C	32(G),I;J	H<<2,F,F;J$840,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16406(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$52,F,I;E	I,I;W(H)(I),I;R$14,I;As	a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C	·_consts+1632(SB),K;J	I<<3,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a2;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn18477(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16411(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C$9131380,H;C$60,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$9131380,H;C$61,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn16439(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$40,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16444(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a3;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a3;a1:J$1896,F,F;E	F,F;A(H)(F),F;P	F,a2;C	Y,F;U	a3;a2:J$676,F,F;E	F,F;A(H)(F),F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16458(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$2232,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16464(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;J$12,F,F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;J$12,H,H;E	H,H;A(I)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16476(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$36,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16480(SB),$80-12
D
C m+0(FP),G
C G,8a;N ·gcasmFwdFn17928(SB)
C	m+0(FP),G
A	40(G),F;P	F,a0;C$9133944,F;C$5250,H;C$8720477,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17929(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0;C$20,F;C$786689,H;C	Y,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17930(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn16486(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$72,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16487(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$2036,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16490(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$1992,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16498(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$952,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16499(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$1784,F,F;E	F,F;A(H)(F),F;J$80,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16500(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$2008,F,F;E	F,F;C(H)(F),F;a2:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn16506(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:C	·_consts+1640(SB),I;J	I,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16518(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;J$52,F,V;E	V,V;C$9,X;A	X,(T)(V);J$48,F,V;E	V,V;C$24117328,X;A	X,(T)(V);C$1,I;C$10609,K;C	F,O;C	H,F;C$44,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn17613(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn16552(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$696,F,H;E	H,H;C(G)(H),H;J$688,F,I;E	I,I;C(G)(I),I;J	I,H,I;J$704,F,F;E	F,F;AE	I,H;C$-1,H;n	HI,H,I,H;C	H,(G)(F)
L(M)

TEXT ·Fn16553(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$1896,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16568(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$688,F,F;E	F,F;C(H)(F),F;Aa$1,F,F;C$-8543223759426509416,H;Ar	H,F,F;Aa$28,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16573(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$664,F,I;E	I,I;A(H)(I),I;P	I,a1;J$584,F,I;E	I,I;A(H)(I),I;Q	I,a0;C$1,G
A G,r0+16(FP)
L(M)
a0:J$744,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16574(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0
L(M)
a0:C	32(G),G;J$48,F,F;E	F,F;A	H,H;C$1000000000,I;Av	I,H,H;C	H,(G)(F)
L(M)

TEXT ·Fn16577(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	F,I;C	H,K;C	Y,O;C	Y,T;C	Y,V;C$10648,F;C$9209507,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·Fn19121(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn16584(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$121,F;AK	a0;C	32(G),H;C	·_consts+1648(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16586(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),K;E	F,O;A(K)(O),O;P	O,a1
C	G,m+0(FP)
A	F,l0+8(FP)
J$2188,F,O;E	O,O;A(K)(O),F;C$9134275,H;C$124,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn16323(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn16618(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),T;J$2009,F,V;E	V,V;W(T)(V),T;AS$6,T,a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C$10,H;C	Y,I;C	Y,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn16383(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;P	T,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16625(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18459(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn16656(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9134275,H;C$5032,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn16645(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),H;A	H,100a;C G,8a;A F,16a;N ·gcasmFwdFn16340(SB);A 24a,G;q$255,G,H;R$14,H;AK	a0
C	m+0(FP),G
C	32(G),V;A	100a,X;J	H<<2,X,X;J$840,X,X;E	X,X;A(V)(X),V;U	a1;a0:
C	m+0(FP),G
C	Y,V;a1:
A	l0+8(FP),F
J$1016,F,I;J$1080,F,T;C	V,H
A	l1+12(FP),K
A	l2+16(FP),O
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn16644(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a2;C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn1665(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn1671(SB);C 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;C	G,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16654(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$109,F;z	a1;R$116,F;z	a1;R$121,F;AK	a0;C	32(G),H;C	·_consts+1648(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16683(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn16723(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a0;Q	G,a2;C	T,G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn16736(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+32(FP)
L(M)
a1:
A G,r0+32(FP)
L(M)
a2:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn16697(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$2604,F,F;E	F,F;A(I)(F),F;Q	F,a0;E	H,F;W(I)(F),F;R$21,F;s	a0;C$21,G;U	a1;a0:C$23,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn16712(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;Q	H,a0;J$52,H,K;E	K,K;A(I)(K),O;J$1,O,T;A	T,(I)(K);R$0,O;Aq	a2;a0:
C	G,m+0(FP)
J$40,F,H;E	H,H;C	H,48a;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn17223(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	48a,H
A	l1+12(FP),I
A	I,(F)(H);C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1673(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
C	32(G),K;Q	F,a1;J$52,F,O;E	O,O;A(K)(O),O;J$4,O,O;E	O,O;A(K)(O),K;AH	56(G),(O,T);AE	T,K;AP	a3;J	K<<4,O,K;AH(K),(K,AB);C	Ty9(SB),O;AE	O,K;s	a2
C	G,m+0(FP)
C(AB),K;N(K)
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)
a1:J$8,I,G;E	G,G;C$1,F;A	F,(K)(G)
L(M)
a2:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn16732(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$2680,F,I;E	I,I;A	H,(G)(I);R$2,H;Ag	a0;J$2464,F,F;E	F,F;C$1,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn16744(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,F;E	F,F;A(I)(F),K;R$65536,K;z	a0;R	K,H;z	a0;C	Y,G;U	a1;a0:A	H,(I)(F);C$1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn16747(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,F;E	F,F;A(I)(F),K;C$131071,O;R	O,K;z	a0;R	K,H;z	a0;C	Y,G;U	a1;a0:A	H,(I)(F);C$1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn16759(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$2656,F,O;E	O,O;C	O,64a;A(K)(O),F;C$9123030,H;C$1489,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;C	64a,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16760(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$2152,F,O;E	O,O;A(K)(O),F;C$9123030,H;C$1498,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
J$2148,H,H;E	H,H;C	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16769(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$224,F,F;E	F,F;A(H)(F),I;AS$9,I,a0;C$-4609,K;q	K,I,I;AF$4096,I,I;A	I,(H)(F);a0:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16771(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$728,F,O;E	O,O;C	O,64a;A(K)(O),F;C$9123030,H;C$1479,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
J$736,H,H;E	H,H;A	Y,(F)(H);C	64a,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16775(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$724,F,O;E	O,O;C	O,64a;A(K)(O),F;C$9123030,H;C$1468,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
J$732,H,H;E	H,H;A	Y,(F)(H);C	64a,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16784(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$656,F,K;E	K,K;C	K,48a;A(I)(K),F;C$10555,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19451(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;C	48a,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16854(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),H;J$464,F,I;E	I,I;A(H)(I),I;Q	I,a0;J$596,F,I;E	I,I;A(H)(I),I;P	I,a1;a0:J$904,F,F;E	F,F;C$1,G;A	G,(H)(F);a1:C$1,G
A G,r0+32(FP)
L(M)

TEXT ·Fn16891(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$116,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16892(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$128,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16893(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a3;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a3;a1:J$128,F,I;E	I,I;A(H)(I),I;Q	I,a2;C	Y,F;U	a3;a2:J$116,F,F;E	F,F;A(H)(F),F;R$1,F;u	EQ,F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16894(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a3;a0:C	32(G),H;E	F,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a3;a1:J$116,F,I;E	I,I;A(H)(I),I;Q	I,a2;C	Y,F;U	a3;a2:J$96,F,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16904(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G;U	a2;a0:C	32(G),I;E	F,K;A(I)(K),I;Q	I,a1;C$-1,G;U	a2;a1:
C	G,m+0(FP)
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn16905(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16906(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G;U	a2;a0:C	32(G),I;E	F,K;A(I)(K),I;Q	I,a1;C$-1,G;U	a2;a1:
C	G,m+0(FP)
C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn16905(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16959(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),T;J$2010,F,V;E	V,V;W(T)(V),T;AS$1,T,a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C$15,H;C	Y,I;C	Y,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn16383(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;P	T,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16984(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$688,F,K;E	K,K;A(I)(K),I;P	I,a0
C	G,m+0(FP)
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn16317(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;P	G,a0;C	Y,G;U	a1;a0:C$1,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn16986(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn16974(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	I,G
A	l1+12(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn16989(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17015(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$24,F;C$9122547,H;C$352,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$20,G,H;E	H,H;C$1,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn17020(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),K;q$65280,F,O;AG$8,O,$24,O;AF	F<<8,O,F;E	K,K;AC	F,(I)(K);A(I)(H),F;J$2,F,F;A	F,(I)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17024(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),K;E	K,K;Z	F,(I)(K);A(I)(H),F;J$1,F,F;A	F,(I)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17034(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$16,F,O;E	O,O;W(K)(O),K;AS$0,K,a0
C	G,m+0(FP)
C$9132646,H;C$233,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17045(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,F;A(G)(F),H;E	H,I;AC	Y,(G)(I);J$2,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn17051(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$16,F;C$9134288,H;C$355,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$4,G,H;E	H,H;C$4,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn17053(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,F,O;E	O,O;C	O,64a;A(K)(O),F;C$9134288,H;C$341,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:C	32(K),G
A	l0+8(FP),F
E	F,F
A	l2+16(FP),H
A	H,(G)(F);C	64a,F
A	l1+12(FP),H
A	H,(G)(F)
L(M)

TEXT ·Fn17054(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$16,F;C$9134288,H;C$355,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$4,G,H;E	H,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1706(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),H;E	I,K;A(H)(K),K;R	K,F;s	a0;J$4,I,F;E	F,F;C$1,I;Z	I,(H)(F);C$19,G;U	a1;a0:C	Y,G;a1:
A G,r0+24(FP)
L(M)

TEXT ·Fn17077(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$30,F;AK	a0;C	32(G),H;C	·_consts+1656(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17094(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,T;E	T,T;A	F,(K)(T);c$4,O,F;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17095(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn17132(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;E	F,F;A(G)(F),F;J$4,I,I;E	I,I;A(G)(I),I;J	I,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn17144(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,H,K;E	K,K;E	H,H;A(I)(H),F;A(I)(K),H;A	H,68a;C G,8a;A F,16a;N ·gcasmFwdFn19055(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;A	68a,O;q$8,O,O;R$0,O;C$-1,O;C$5,T;n	NE,O,T,I
A	l0+8(FP),F
C	Y,K;C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17141(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn17149(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19065(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;R$911,G;z	a0;C	Y,G;U	a2;a0:C	32(H),I
A	l0+8(FP),K
J$4,K,K;E	K,K;A(I)(K),I;C	H,G;C$24126696,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn17040(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn17159(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$4,F;C$9135051,H;C$124,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
E	H,H;A	G,(F)(H);R$0,G;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17160(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,64a;A(K)(O),F;C$9135051,H;C$131,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:C	32(K),G;C	64a,F;A	Y,(G)(F)
L(M)

TEXT ·Fn17165(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$8,F;C$9135051,H;C$31,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
E	H,H;A	G,(F)(H);R$0,G;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17179(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17177(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17184(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$44,F,O;E	O,O;A(K)(O),F;Q	F,a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17219(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17187(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17210(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17191(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$40,F,O;E	O,O;A(K)(O),O;A	O,68a;E	O,O;A(K)(O),F;C$9119336,H;C$71,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0;A	68a,F;C$9119336,H;C$72,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17212(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17211(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A	l2+16(FP),F
R$0,F;u	EQ,F
A	l0+8(FP),H
R$0,H;u	NE,H;q	H,F,F;R$0,G;u	GT,H;AF	H,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17216(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$28,F,T;E	T,T;W(O)(T),O;AS$7,O,a0;C$1,G;U	a1;a0:
C	G,m+0(FP)
C$2,H;C	Y,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17205(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17224(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$44,F,H;E	H,H;A(G)(H),H;J$32,H,I;E	I,I;A(G)(I),I;J$32,F,K;E	K,K;A	I,(G)(K);J$28,F,F;E	F,F;A(G)(F),I;J$28,H,H;E	H,H;A(G)(H),H;q$15,H,H;AF	H,I,H;A	H,(G)(F)
L(M)

TEXT ·Fn17227(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C$9129035,H;C$53,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$9129035,H;C$54,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn1726(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),H;J$4,F,F;E	F,F;A(H)(F),F;P	F,a1;a0:C$10401464,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17261(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17259(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1727(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;Q	F,a0;J$4,F,F;E	F,F;A(H)(F),F;P	F,a1;a0:C$10401464,F;a1:J$9,F,F;E	F,F;W(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn17270(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;c$1,H,F;R$11,F;AK	a0;C	32(G),F;C	·_consts+1664(SB),I;J	H,I,H;c$1,H,H;E	H,H;W(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17273(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17271(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1728(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1729(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$8,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17308(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$20,F;C$9133880,H;C$246,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$16,G,H;E	H,H;C$1,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn17309(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$20,F;C$9133880,H;C$246,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$16,G,H;E	H,H;C$9,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn17315(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$1,I;Ac	a1;z	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:E	F,F;A(H)(F),F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17319(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;AY$31,I,a1
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
A	80(G),H;A	H,76a;c$32,H,H;A	H,80(G);C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G
C	m+0(FP),H
C	32(H),H;C	H,80a;C$8,F;Q F,gcasmdivs88;AQ$1,F;z gcasmdivs88;Ak F,G,G;B gcasmdivd88;gcasmdivs88:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd88:
A	l2+16(FP),I
R	I,G;Ac	a0;C	80a,G;U	a4;a0:
A	l0+8(FP),H
E	H,K;C	80a,O;C(O)(K),K;A	76a,T;c$24,T,V;E	V,V;C	K,(O)(V);J$16,H,K;E	K,K;A(O)(K),K;c$8,T,X;E	X,X;A	K,(O)(X);J$8,H,K;E	K,K;C(O)(K),K;c$16,T,X;E	X,X;C	K,(O)(X);c$20,T,K;E	K,K;A(O)(K),X;R$0,X;Aq	a2;A(O)(V),V;J	X<<2,V,V;c$4,V,V;U	ad;a1:C$-1,G
A G,r0+24(FP)
L(M)
a2:P	X,a3;c$12,T,K;E	K,K;A	Y,(O)(K);a3:c$24,T,F
C	m+0(FP),G
C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G
C	m+0(FP),H
C	32(H),H;C	H,80a;C$8,F;Q F,gcasmdivs292;AQ$1,F;z gcasmdivs292;Ak F,G,G;B gcasmdivd292;gcasmdivs292:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd292:
A	l2+16(FP),I
R	I,G;Ac	a8;C	80a,G;a4:
A	l0+8(FP),K
J$8,K,O;E	O,O;A(G)(O),O;Q	O,a6;Q	I,a5;J$4,K,F;E	F,F
A	l1+12(FP),H
J	H,I,H;A(G)(F),F;c$1,H,H;C	Y,T;C	Y,V;C	Y,X;U	ab;a5:C	Y,G;U	a9;a6:P	I,a7;C	Y,G;U	a9;a7:
C	m+0(FP),G
A	l1+12(FP),F
C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l2+16(FP),G
U	a9;a8:C$-1,G;a9:A	76a,F
C	m+0(FP),H
A	F,80(H)
A G,r0+24(FP)
L(M)
aa:c	O<<2,T,d;J$1,d,d;E	d,d;q$255,X,f;J	d>>31,T,T;c$1,H,H;R	g,f;u	LO,X;ab:E	K,g;A(G)(g),g;q$-4,T,d;J	g,d,g;E	g,g;A(G)(g),g;c	F<<2,V,d;A	d,d;E	g,g;Az$3,T,$29,f;q$31,f,f;Aa	f,g,g;q	d->31,g,g;q$255,g,g;J	X,g,X;E	H,d;Z	X,(G)(d);J$1,V,V;R	V,I;s	aa;C	I,G;U	a9;ac:c$4,V,V;c$1,X,X;ad:E	V,g;A(O)(g),g;P	g,ae;R$1,X;Ac	ac;C	Y,X;ae:A	X,(O)(K);U	a2

TEXT ·Fn1732(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;c$16,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn17323(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;AY$31,I,a1
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
A	80(G),H;A	H,76a;c$32,H,H;A	H,80(G);C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G
C	m+0(FP),H
C	32(H),H;C	H,80a;C$8,F;Q F,gcasmdivs88;AQ$1,F;z gcasmdivs88;Ak F,G,G;B gcasmdivd88;gcasmdivs88:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd88:
A	l2+16(FP),I
R	I,G;Ac	a0;C	80a,G;U	a4;a0:
A	l0+8(FP),H
E	H,K;C	80a,O;C(O)(K),K;A	76a,T;c$24,T,V;E	V,V;C	K,(O)(V);J$16,H,K;E	K,K;A(O)(K),K;c$8,T,X;E	X,X;A	K,(O)(X);J$8,H,K;E	K,K;C(O)(K),K;c$16,T,X;E	X,X;C	K,(O)(X);c$20,T,K;E	K,K;A(O)(K),X;R$0,X;Aq	a2;A(O)(V),V;J	X<<2,V,V;c$4,V,V;U	ad;a1:C$-1,G
A G,r0+24(FP)
L(M)
a2:P	X,a3;c$12,T,K;E	K,K;A	Y,(O)(K);a3:c$24,T,F
C	m+0(FP),G
C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G
C	m+0(FP),H
C	32(H),H;C	H,80a;C$8,F;Q F,gcasmdivs292;AQ$1,F;z gcasmdivs292;Ak F,G,G;B gcasmdivd292;gcasmdivs292:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd292:
A	l2+16(FP),I
R	I,G;Ac	a8;C	80a,G;a4:
A	l0+8(FP),K
J$8,K,O;E	O,O;A(G)(O),O;Q	O,a6;Q	I,a5;J$4,K,F;E	F,F;A(G)(F),F
A	l1+12(FP),H
C	Y,T;C	Y,V;C	Y,X;U	ab;a5:C	Y,G;U	a9;a6:P	I,a7;C	Y,G;U	a9;a7:
C	m+0(FP),G
A	l1+12(FP),F
C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l2+16(FP),G
U	a9;a8:C$-1,G;a9:A	76a,F
C	m+0(FP),H
A	F,80(H)
A G,r0+24(FP)
L(M)
aa:c	O<<2,T,d;J$1,d,d;E	d,d;q$255,X,f;J	d>>31,T,T;J$1,H,H;R	g,f;u	LO,X;ab:E	K,g;A(G)(g),g;q$-4,T,d;J	g,d,g;E	g,g;A(G)(g),g;c	F<<2,V,d;A	d,d;E	g,g;Az$3,T,$29,f;q$31,f,f;Aa	f,g,g;q	d->31,g,g;q$255,g,g;J	X,g,X;E	H,d;Z	X,(G)(d);J$1,V,V;R	V,I;s	aa;C	I,G;U	a9;ac:c$4,V,V;c$1,X,X;ad:E	V,g;A(O)(g),g;P	g,ae;R$1,X;Ac	ac;C	Y,X;ae:A	X,(O)(K);U	a2

TEXT ·Fn17324(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;AY$31,I,a3
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
A	80(G),H;A	H,76a;c$32,H,H;A	H,80(G);C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;A	G,64a
C	m+0(FP),H
C	32(H),H;C	H,80a;J$7,G,G;C$8,F;Q F,gcasmdivs92;AQ$1,F;z gcasmdivs92;Ak F,G,G;B gcasmdivd92;gcasmdivs92:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd92:
A	l0+8(FP),H
J$12,H,I;E	I,I;C	80a,K;A(K)(I),I;Af$3,G,O;R$0,I;A	64a,T;R	O,T;s	a0;R$0,I;u	EQ,O;U	a1;a0:C	I,O;a1:J	G,O,T
A	l2+16(FP),V
R	T,V;BB	a2;R$0,I;U	a6;a2:E	H,T;C(K)(T),T;A	76a,X;c$24,X,g;E	g,g;C	T,(K)(g);J$16,H,T;E	T,T;A(K)(T),T;c$8,X,d;E	d,d;A	T,(K)(d);J$8,H,T;E	T,T;C(K)(T),T;c$16,X,d;E	d,d;C	T,(K)(d);c$20,X,T;E	T,T;A(K)(T),d;R$0,d;Aq	a4;A(K)(g),g;J	d<<2,g,g;c$4,g,g;U	af;a3:C$-1,G
A G,r0+24(FP)
L(M)
a4:A	I,72a;A	O,68a;P	d,a5;c$12,X,T;E	T,T;A	Y,(K)(T);a5:c$24,X,F
C	m+0(FP),G
C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G
C	m+0(FP),H
C	32(H),H;C	H,80a;C$8,F;Q F,gcasmdivs356;AQ$1,F;z gcasmdivs356;Ak F,G,G;B gcasmdivd356;gcasmdivs356:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd356:A	68a,H;J	H,G,H
A	l2+16(FP),I
R	H,I;BB	aa;A	72a,K;R$0,K
A	l0+8(FP),H
C	K,I
A	l2+16(FP),V
C	80a,K;a6:J$8,H,O;E	O,O;A(K)(O),O;Q	O,a8;Q	V,a7;C$255,F;n	NE,F,Y,F;J$4,H,T;E	T,T;A(K)(T),T
A	l1+12(FP),X
C	Y,G;C	Y,g;U	ad;a7:C	Y,G;U	ab;a8:P	V,a9;C	Y,G;U	ab;a9:
C	m+0(FP),G
A	l1+12(FP),F
C	Y,H;C	V,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l2+16(FP),G
U	ab;aa:C$-1,G;ab:A	76a,F
C	m+0(FP),H
A	F,80(H)
A G,r0+24(FP)
L(M)
ac:c	O<<2,G,f;J$1,f,f;E	f,f;q$255,I,j;J	f>>31,G,G;J$1,X,X;R	j,d;u	HI,I;ad:E	H,d;A(K)(d),d;q$-4,G,f;J	d,f,d;E	d,d;A(K)(d),d;c	T<<2,g,f;A	f,f;E	d,d;Az$3,G,$29,j;q$31,j,j;Aa	j,d,d;q	f->31,d,d;q$255,d,d;w	F,d,d;J	I,d,I;E	X,f;Z	I,(K)(f);J$1,g,g;R	g,V;s	ac;C	V,G;U	ab;ae:c$4,g,g;c$1,d,d;af:E	g,f;A(K)(f),f;P	f,ag;R$1,d;Ac	ae;C	Y,d;ag:A	d,(K)(T);U	a4

TEXT ·Fn17331(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;Q	H,a0;J$4,F,H;E	H,H;A(G)(H),H;Q	H,a0;C$1,H;U	a1;a0:C	Y,H;a1:J$12,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn17337(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$1,I;z	a0;C	Y,F;U	a2;a0:E	F,I;A(H)(I),I;E	I,I;A(H)(I),I;R$1,I;z	a1;C	Y,F;U	a2;a1:J$12,F,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17340(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$0,I;Ac	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;q$1,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17355(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17354(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a0;Q	G,a1;C	32(O),F
A	l0+8(FP),H
J$4,H,I;E	I,I;A(F)(I),K;R$0,K;Aq	a2;E	H,O;A(F)(O),O;J	K<<2,O,O;c$4,O,O;U	a4;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:P	K,a1;J$12,H,H;E	H,H;A	Y,(F)(H);U	a1;a3:c$1,K,K;c$4,O,O;a4:E	O,T;A(F)(T),T;P	T,a5;R$1,K;Ac	a3;C	Y,K;a5:A	K,(F)(I);U	a2

TEXT ·Fn17360(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17391(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2;C	K,G;C	Y,F
A	l0+8(FP),H
C	H,I
A	l2+16(FP),K
A	l3+20(FP),O
C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn17297(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17366(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn17367(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a0;C	32(T),F
A	l0+8(FP),H
J$4,H,I;E	I,I;A(F)(I),K;R$0,K;Aq	a1;E	H,O;A(F)(O),O;J	K<<2,O,O;c$4,O,O;U	a4;a0:C	Y,G
A G,r0+32(FP)
L(M)
a1:P	K,a2;J$12,H,H;E	H,H;A	Y,(F)(H);a2:
A G,r0+32(FP)
L(M)
a3:c$1,K,K;c$4,O,O;a4:E	O,T;A(F)(T),T;P	T,a5;R$1,K;Ac	a3;C	Y,K;a5:A	K,(F)(I);U	a1

TEXT ·Fn17433(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$3,F;s	a0
C	G,m+0(FP)
C	32(G),O;E	H,T;A(O)(T),T;J$16,T,V;E	V,V;A(O)(V),F;J$20,T,T;E	T,T;A(O)(T),H;C$9135452,I;C$90,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:C$1,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17454(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17451(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17459(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a0;C	Y,K;U	a1;a0:C	32(G),K;J$44,F,O;E	O,O;A(K)(O),K;a1:Q	K,a3
C	G,m+0(FP)
C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17219(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1746(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn1744(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;A	G,60a;c$16,G,F;C	H,G;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn1440(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;J$8,G,O;E	O,O;W(K)(O),K;Q	K,a2;C	O,64a;C	G,F;C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(H),F;C	64a,H;A	Y,(F)(H);a2:A	60a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17478(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	F,I;C	H,K;C	Y,O;C	Y,T;C	Y,V;C$11081,F;C$9212818,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·Fn19121(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn17485(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),I;R$24,I;z	a0;C	Y,G;U	a1;a0:C	F,H;C	Y,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn17490(SB);A 24a,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn17487(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),I;R$24,I;z	a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn17494(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17501(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;R$5,I;s	a0;J$4,F,F;E	F,F;A(H)(F),F;J$4,F,F;E	F,F;A(H)(F),F;J$40,F,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17506(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;R$1,I;s	a0;J$4,F,F;E	F,F;A(H)(F),F;J$24,F,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17509(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;A	H,(I)(K);J$20,F,K;E	K,K;A	Y,(I)(K);Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C$21,F;C G,8a;A F,16a;N ·gcasmFwdFn19055(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F
A	l0+8(FP),H
E	H,H;A	G,(F)(H);a0:C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17537(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19726(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a4;Q	G,a3;C	32(H),K
A	l0+8(FP),O
E	O,T;A(K)(T),I;E	G,T;A(K)(T),T;c	T,I,T;Q	T,a0;C	T,G;U	a2;a0:Q	I,a1;A	G,68a;J$8,O,O;E	O,O;A(K)(O),F;J$8,G,O;E	O,O;A(K)(O),K;C	H,G;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37983(SB);A 32a,G;P	G,a2
C	m+0(FP),F
C	32(F),K;A	68a,G
A	l0+8(FP),O
a1:J$4,O,F;E	F,F;A(K)(F),F;J$4,G,H;E	H,H;A(K)(H),H;c	H,F,T;C	T,G;a2:
A G,r0+16(FP)
L(M)
a3:C$-1,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17560(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn18474(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;C	H,G
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17559(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn17561(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$28,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$16,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn17570(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;P	I,a0;C	Y,I;U	a4;a0:E	I,K;W(H)(K),K;P	K,a1;C	Y,I;U	a4;a1:J$1,I,I;C	Y,G;C$256,O;U	a3;a2:J$1,I,I;J$256,O,O;C	K,G;C	g,K;a3:E	K,T;w	T>>2,K,T;q$15,T,V;q$15,T,T;Af	T,G,T;A	T,T;C$32,X;c	V,X,V;E	I,g;W(H)(g),g;Z	K,K;AF	K,O,K;AI	K,K,K;E	G,d;E	V,V;Aa	V,d,V;A	V,V;AF	V,T,T;w	T,K,K;P	g,a2;E	K,I;w	I>>16,K,I;a4:J$4,F,F;E	F,F;A(H)(F),F;Q	F,a6;E	F,K;W(H)(K),K;Q	K,a5;J$1,F,F;C	Y,G;C$256,O;U	a9;a5:C	Y,G;U	a7;a6:C	Y,G;a7:w	I<<2,G,G
A G,r0+16(FP)
L(M)
a8:J$1,F,F;J$256,O,O;C	K,G;C	g,K;a9:E	K,T;w	T>>2,K,T;q$15,T,V;q$15,T,T;Af	T,G,T;A	T,T;C$32,X;c	V,X,V;E	F,g;W(H)(g),g;Z	K,K;AF	K,O,K;AI	K,K,K;E	G,d;E	V,V;Aa	V,d,V;A	V,V;AF	V,T,T;w	T,K,K;P	g,a8;E	K,F;w	F>>16,K,G;U	a7

TEXT ·Fn17578(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a2
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn17572(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9130627,H;C$153,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17588(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;AY$31,H,a0;C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;J	H<<1,F,F;E	F,F;y(I)(F),F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17606(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+1672(SB),K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	Y,(I)(K);C$10929,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19451(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17660(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$40,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$68,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$72,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17668(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$12,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$16,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17669(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$12,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$16,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:
L(M)
a1:C	32(H),G
A	l0+8(FP),F
J$20,F,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn1768(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	F,a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn1735(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)
a1:C	32(G),G;J$8,H,F;E	F,F;C$1,H;A	H,(G)(F)
L(M)

TEXT ·Fn1770(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;AS$0,H,a0;C$27972580,H;U	a1;a0:C$27972576,H;a1:
C	G,m+0(FP)
C	32(G),I;E	H,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11547(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2
L(M)
a2:
L(M)

TEXT ·Fn17705(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9135555,H;C$1215,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17708(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;E	F,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$4,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn17743(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$32,F,I;E	I,I;A(G)(I),K;AF	H,K,H;A	H,(G)(I);J$52,F,F;E	F,F;A(G)(F),H;J$1,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn17744(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$32,F,I;E	I,I;A(G)(I),K;BIC	H,K,H;A	H,(G)(I);J$52,F,F;E	F,F;A(G)(F),H;J$1,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn17745(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,F;U	a2;a0:C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;P	F,a1;C$-1,F;U	a2;a1:J$24,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17803(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	Y,O;C	Y,T;C	Y,V;C	Y,X;C	Y,g;C	Y,d;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;S(g,d),48a;N ·gcasmFwdFn17802(SB);A 56a,G
C	m+0(FP),f
A	40(f),f;Q	f,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn17810(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$80,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17373(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$84,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17307(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
C G,8a;A F,16a;N ·Fn17660(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17811(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$80,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17373(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$84,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
C G,8a;A F,16a;N ·Fn17826(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17826(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$40,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$68,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$72,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn1784(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn1767(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;C	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn17865(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17874(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$20,F,K;E	K,K;A(I)(K),O;J$1,O,O;A	O,(I)(K);C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19448(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;P	G,a1;C	I,G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn17881(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn17885(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;Q	K,a2
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
J$40,K,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn18764(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn18763(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F
A	l0+8(FP),H
J$4,H,H;E	H,H;A(F)(H),F;R	F,G;u	EQ,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1789(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;a0:J$24,F,F;E	F,F;A(H)(F),F;Q	F,a1;J$4,F,I;E	I,I;A(H)(I),I;R$14,I;s	a0;a1:R$0,F;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17891(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),K;P	K,a0
C	G,m+0(FP)
C	I,64a;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19214(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	64a,H;A	G,(F)(H);C	G,K;a0:C	K,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17892(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a0
C	G,m+0(FP)
E	H,K;A(I)(K),F;C$11,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a4;Q	G,a3;C	32(I),H;C	G,F;C	I,G;C	H,I;a0:P	F,a1;C	Y,G;U	a2;a1:J$8,F,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn19030(SB);A 24a,G;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1790(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;a0:J$28,F,F;E	F,F;A(H)(F),F;Q	F,a1;J$4,F,I;E	I,I;A(H)(I),I;R$1,I;s	a0;a1:R$0,F;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17912(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;AG$23,F,$9,H;R$0,F;C$2,I;n	LT,I,H,H;w	F,H,F;E	F,H;C$2938661835,I;Av	I,H,H;An$32,F,$32,I;c	H,I,I;J	I>>1,H,H;Aa$36,H,H;C$19,I;MSUBW	H,F,I,H;C$13,I;AI	I,H,H;w	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17916(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C$3,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19019(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a1;A	G,68a;C	I,G;C$3,F;C$1,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19022(SB);A 32a,G
C	m+0(FP),G
A	40(G),K;P	K,a0;A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn17909(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn1792(SB),$80-12
D
C m+0(FP),G
Z(G),l;C	Y,F;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn15635(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2;A	G,68a;C	I,G;C G,8a;N ·gcasmFwdFn15095(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a1;a0:C	Y,G
A G,r0+8(FP)
L(M)
a1:C	32(F),F;A	68a,H;J$80,H,I;E	I,I;A	G,(F)(I);C	H,G;a2:
A G,r0+8(FP)
L(M)

TEXT ·Fn17960(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;AY$31,G,a1
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17957(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17973(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn17984(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(F),F
A	l0+8(FP),H
J$20,H,I;E	I,I;C$1,K;A	K,(F)(I);J$40,H,H;E	H,H;A	G,(F)(H);C	K,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17974(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$40,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17985(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;C	48a,H;A	Y,(F)(H)
A	l0+8(FP),H
J$20,H,H;E	H,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn17989(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),I;P	I,a0;J$40,F,F;E	F,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);a0:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18003(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11322,O;C$11323,T;C$11324,V;C	H,I;C$1,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18014(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
R$1172,H;C$1172,V;C$408,X;n	EQ,V,X,V;C$6,I;C$4097,K;C	H,O;C	Y,T;C	V,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn18636(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn18029(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$152,F;C$9133085,H;C$53,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$88,G,H;E	H,H;C$-1,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn18030(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn18027(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9133085,H;C$66,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18033(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),I;P	I,a0;J$40,F,F;E	F,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);a0:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18035(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$4,F,V;E	V,V;A(T)(V),T;Q	T,a0;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn18036(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;P	T,a1
A G,r0+32(FP)
L(M)
a0:C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn18037(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn18038(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),K;Q	K,a0;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18039(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
A G,r0+24(FP)
L(M)
a0:C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18040(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn18049(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11327,O;C$11328,T;C$11329,V;C	H,I;C$2,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18060(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),K;P	K,a0
C	G,m+0(FP)
C	I,64a;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19214(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	64a,H;A	G,(F)(H);C	G,K;a0:C	K,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18061(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a1
C	G,m+0(FP)
E	H,K;A(I)(K),F;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a4;P	G,a0;C	Y,G;U	a3;a0:C	32(I),H;C	G,F;C	I,G;C	H,I;a1:P	F,a2;C	Y,G;U	a3;a2:J$8,F,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn19030(SB);A 24a,G;a3:
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18074(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$4,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18079(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$28,F,I;E	I,I;A(H)(I),I;P	I,a0
C	G,m+0(FP)
E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a1;C	G,I;a0:C	I,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18080(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2;C	32(G),H;J$28,F,I;E	I,I;A(H)(I),I;P	I,a0
C	G,m+0(FP)
E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a1;C	G,I;a0:C	I,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18094(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;E	H,O;A(I)(O),O;c	O,K,K;P	K,a0;J$4,F,F;E	F,F;A(I)(F),F;J$4,H,H;E	H,H;A(I)(H),H;c	H,F,K;a0:C	K,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18111(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a0
C	G,m+0(FP)
E	H,K;A(I)(K),F;C$10,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a4;Q	G,a3;C	32(I),H;C	G,F;C	I,G;C	H,I;a0:P	F,a1;C	Y,G;U	a2;a1:J$8,F,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn19030(SB);A 24a,G;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18132(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;J$4,F,V;E	V,V;A(T)(V),V;J$16,F,X;E	X,X;W(T)(X),X;c$1,V,g;AS$2,X,a1;J$8,F,X;E	X,X;A(T)(X),X;R$0,X;Aq	a0;E	F,d;A(T)(d),d;C	Y,K;C	Y,O;U	a7;a0:C	Y,K;U	a5;a1:P	V,a2;C	Y,T;U	a3;a2:E	F,V;A(T)(V),V;J	g<<2,V,V;E	V,V;A(T)(V),T;AG$16,T,$16,V;R$0,V;C$16,X;n	NE,X,Y,X;n	NE,V,T,V;AG$8,V,$24,d;R$0,d;C$8,f;n	NE,f,Y,f;n	NE,d,V,V;AG$4,V,$28,d;R$0,d;C$4,j;n	NE,j,Y,j;n	NE,d,V,V;AG$2,V,$30,d;R$0,d;C$2,k;n	NE,k,Y,k;n	NE,d,V,V;R$0,T;u	NE,T;AF	g<<5,T,T;AF	X,T,T;AF	f,T,T;AF	j,T,T;AF	k,T,T;R$1,V;u	HI,V;J	V,T,T;a3:
C	G,m+0(FP)
R$2048,T;C$128,T;C$64,V;n	GT,T,V,T;C$1,K;C	I,O;C	H,I;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn18129(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a4;C	Y,G
A G,r0+24(FP)
L(M)
a4:
A G,r0+24(FP)
L(M)
a5:R$0,V;n	NE,K,Y,T;U	a3;a6:c$1,X,X;J$4,d,d;c$1,g,g;C	r,K;C	f,O;a7:E	d,f;A(T)(f),f;AG$16,f,$16,j;R$0,g;C$-1,k;n	NE,K,k,r;R$0,j;n	NE,j,f,v;AG$8,v,$24,AA;R$0,AA;n	NE,AA,v,v;AG$4,v,$28,AD;R$0,AD;n	NE,AD,v,v;AG$2,v,$30,AT;R$0,AT;n	NE,AT,v,v;R$0,j;Q	g,a8;C	Y,f;U	a9;a8:C$16,j;n	NE,j,Y,AM;R$0,AA;C$8,AA;n	NE,AA,Y,AJ;R$0,AD;C$4,AD;n	NE,AD,Y,AO;R$0,AT;C$2,AT;n	NE,AT,Y,AN;R$0,f;u	NE,f;AF	f,AM,f;AF	AJ,f,f;AF	AO,f,f;AF	AN,f,f;R$1,v;u	HI,v;J	v,f,f;a9:MVN	r,j;q$32,j,j;J	O,j,j;J	j,f,f;R$1,X;s	a6;C	f,K;U	a5

TEXT ·Fn18136(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;J$8,F,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18664(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(K),F
A	l2+16(FP),H
E	H,H;A(F)(H),F;R$0,F;u	EQ,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn18144(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$76,F,I;E	I,I;A(H)(I),K;AF$1,K,K;A	K,(H)(I);J$108,F,F;E	F,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1815(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;c$64,F,F;C G,8a;A F,16a;N ·gcasmFwdFn1813(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F
A	l0+8(FP),H
c$40,H,H;E	H,H;E(F)(H),H
A	l1+12(FP),I
J$8,I,K;E	K,K;C$4,O;A	O,(F)(K);E	I,I;C	H,(F)(I);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18151(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;Q	I,a3;J$4,I,K;E	K,K;A(H)(K),K;J$16,I,O;E	O,O;W(H)(O),O;c$1,K,T;AS$2,O,a1;J$8,I,O;E	O,O;A(H)(O),O;R$0,O;Aq	a0;E	I,I;A(H)(I),I;C	Y,G;C	Y,F;U	a7;a0:C	Y,G;U	a5;a1:P	K,a2;C	Y,H;U	a4;a2:E	I,I;A(H)(I),I;J	T<<2,I,I;E	I,I;A(H)(I),H;AG$16,H,$16,I;R$0,I;C$16,K;n	NE,K,Y,K;n	NE,I,H,I;AG$8,I,$24,O;R$0,O;C$8,F;n	NE,F,Y,V;n	NE,O,I,I;AG$4,I,$28,O;R$0,O;C$4,X;n	NE,X,Y,X;n	NE,O,I,I;AG$2,I,$30,O;R$0,O;C$2,g;n	NE,g,Y,g;n	NE,O,I,I;R$0,H;u	NE,H;AF	T<<5,H,H;AF	K,H,H;AF	V,H,H;AF	X,H,H;AF	g,H,H;R$1,I;u	HI,I;J	I,H,H;U	a4;a3:C$-1,G
A G,r0+16(FP)
L(M)
a4:J$7,H,G;C$8,F;Q F,gcasmdivs304;AQ$1,F;z gcasmdivs304;Ak F,G,G;B gcasmdivd304;gcasmdivs304:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd304:
A G,r0+16(FP)
L(M)
a5:R$0,K;n	NE,G,Y,H;U	a4;a6:c$1,O,O;J$4,I,I;c$1,T,T;C	d,G;C	V,F;a7:E	I,V;A(H)(V),V;AG$16,V,$16,X;R$0,T;C$-1,g;n	NE,G,g,d;R$0,X;n	NE,X,V,f;AG$8,f,$24,j;R$0,j;n	NE,j,f,f;AG$4,f,$28,k;R$0,k;n	NE,k,f,f;AG$2,f,$30,r;R$0,r;n	NE,r,f,f;R$0,X;Q	T,a8;C	Y,V;U	a9;a8:C$16,X;n	NE,X,Y,v;R$0,j;C$8,j;n	NE,j,Y,AA;R$0,k;C$4,k;n	NE,k,Y,AD;R$0,r;C$2,r;n	NE,r,Y,AT;R$0,V;u	NE,V;AF	V,v,V;AF	AA,V,V;AF	AD,V,V;AF	AT,V,V;R$1,f;u	HI,f;J	f,V,V;a9:MVN	d,X;q$32,X,X;J	F,X,X;J	X,V,V;R$1,O;s	a6;C	V,G;U	a5

TEXT ·Fn18155(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$68,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$72,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn18171(SB),$64-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),I;E	H,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18164(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2;C	I,G
A	l0+8(FP),F
C$9843598,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn17213(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+32(FP)
L(M)
a1:R$0,G;u	GT,G
A G,r0+32(FP)
L(M)
a2:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn18191(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn18185(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	Y,G;U	a3;a0:C	32(H),K
A	l0+8(FP),F
J$8,F,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),K;C	G,I;C	H,G;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C$1,G;a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn18199(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;P	F,a0;C$1,F;U	a2;a0:J$8,F,I;E	I,I;A(H)(I),I;P	I,a1;C$1,F;U	a2;a1:J$16,F,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18201(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;A(I)(K),K;A	K,68a;J$8,K,K;J$12,H,O;E	O,O;A(I)(O),O;A	O,64a;J$8,O,O;J$8,F,T;E	T,T;E	K,K;A(I)(K),F;E	O,K;A(I)(K),H;A(I)(T),I;A	I,60a;C G,8a;S(F,H),16a;N ·gcasmFwdFn17326(SB);A 24a,G;Q	G,a0;C	Y,I;U	a3;a0:
C	m+0(FP),G
C	32(G),I;A	68a,K;J$16,K,K;E	K,K;A(I)(K),F;A	64a,K;J$16,K,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn17326(SB);A 24a,G;Q	G,a1;C	Y,I;U	a3;a1:A	60a,I;C$24179644,K;R	K,I;z	a2;C$1,I;U	a3;a2:
C	m+0(FP),G
C	32(G),I;A	68a,K;J$12,K,K;E	K,K;A(I)(K),F;A	64a,K;J$12,K,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn17326(SB);A 24a,G;R$0,G;u	EQ,I;a3:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18214(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9125948,H;C$47,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18221(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	Y,O;C	Y,T;C	Y,V;C	Y,X;C	Y,g;C	Y,d;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;S(g,d),48a;N ·gcasmFwdFn18219(SB);A 56a,G
C	m+0(FP),f
A	40(f),f;Q	f,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18223(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$72,F,I;E	I,I;A(H)(I),K;AF$1,K,K;A	K,(H)(I);J$104,F,F;E	F,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18228(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$64,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$68,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn18231(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$8,F,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn18659(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F
A	l0+8(FP),H
J$104,H,H;E	H,H;A(F)(H),I;J$1,I,I;A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18246(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn18240(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	Y,G;U	a3;a0:
A	l0+8(FP),F
C	G,I;C	H,G;C$116,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C$1,G;a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn18259(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$3,H;s	a0;C	32(G),F;E	K,H;C$672,I;A	I,(F)(H);C$1,G;U	a1;a0:C$-2,G;a1:
A G,r0+24(FP)
L(M)

TEXT ·Fn18278(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	Y,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17702(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G;U	a3;a0:
A	l0+8(FP),F
C$408,H;C	G,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C$1,G;a3:
A G,r0+24(FP)
L(M)

TEXT ·Fn18286(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	Y,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17699(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G;U	a3;a0:
A	l0+8(FP),F
C$408,H;C	G,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C$1,G;a3:
A G,r0+24(FP)
L(M)

TEXT ·Fn18295(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	H,F;C	I,H;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17724(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2
A	l0+8(FP),F
C$408,H;C	G,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C$1,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1831(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$48,F,I;E	I,I;A(H)(I),H;A	H,52a;c$80,H,F;C G,8a;A F,16a;N ·gcasmFwdFn1813(SB)
C	m+0(FP),H
A	40(H),I;P	I,a3;C	32(H),F;A	52a,H;c$60,H,I;E	I,I
A	l0+8(FP),K
J$80,K,K;E	K,K;c$72,H,O;E	O,O;A(F)(I),I;A(F)(K),K;A(F)(O),O;AS$2,O,a1;R	I,K;AP	a0;c$64,H,T;E	T,T;A(F)(T),T;J	K<<4,T,T;J$8,T,T;U	ab;a0:C	Y,G;U	a4;a1:R	I,K;AP	a2;c$64,H,T;E	T,T;A(F)(T),T;J	K<<5,T,T;J$8,T,T;U	a6;a2:C	Y,G;U	a4;a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:
A G,r0+16(FP)
L(M)
a5:J$32,T,T;a6:E	T,V;W(F)(V),V;P	V,a7;J$1,K,K;R	K,I;s	a5;C	Y,G;U	a4;a7:R	I,K;Ag	a8;C	Y,G;U	a4;a8:c$64,H,H;E	H,H;A(F)(H),F;AS$2,O,a9;J	K<<4,F,G;U	a4;a9:J	K<<5,F,G;U	a4;aa:J$16,T,T;ab:E	T,V;W(F)(V),V;P	V,a7;J$1,K,K;R	K,I;s	aa;C	Y,G;U	a4

TEXT ·Fn18344(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$72,F,O;E	O,O;A(K)(O),F;C$9118763,H;C$105,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F
A	l0+8(FP),H
J$68,H,H;E	H,H;A	G,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn18360(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;R$1087,F;C$128,H;C$224,I;n	EQ,H,I,I;R$1034,F;n	EQ,H,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18371(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C	H,F;C	I,H;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18350(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2;C	32(K),O
A	l0+8(FP),F
J$8,F,T;E	T,T;A(O)(T),T;E	T,T;A(O)(T),H;C	G,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C$1,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn18374(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$3,H;s	a0;C	32(G),F;E	K,H;A	Y,(F)(H);C$2,G;U	a1;a0:C$-2,G;a1:
A G,r0+24(FP)
L(M)

TEXT ·Fn18396(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11507,O;C$11508,T;C$11509,V;C	H,I;C$11,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18405(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11510,O;C$11511,T;C$11512,V;C	H,I;C$4,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18420(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:P	I,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C	32(G),T;J$48,F,V;E	V,V;A(T)(V),V;J$52,F,X;E	X,X;A(T)(X),T;C	V,F;C	K,O;C	I,K;C	H,I;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn18445(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;P	T,a3;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn18422(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2;C	32(G),I;J$60,F,K;E	K,K;C	K,48a;A(I)(K),F;Q	F,a0;J$24,F,O;E	O,O;C$11516,T;A	T,(I)(O);a0:
C	G,m+0(FP)
C$11517,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19451(SB)
C	m+0(FP),I
A	40(I),K;P	K,a1;C	32(I),G;C	48a,F;A	Y,(G)(F);U	a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn18425(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;C	K,64a;A(I)(K),K;J$4,F,O;E	O,O;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn18439(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),H;C	64a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18433(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9133552,H;C$219,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18430(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11518,O;C$11519,T;C$11520,V;C	H,I;C$10,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18053(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18435(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11518,O;C$11519,T;C$11520,V;C	H,I;C$10,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18436(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a1
C	G,m+0(FP)
C	32(G),O;J$20,F,T;E	T,T;A(O)(T),T;J$4,F,V;E	V,V;A(O)(V),O;C	T,F;C	Y,I;C	H,K;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18058(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:R$0,G;u	NE,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18437(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;J$20,F,T;E	T,T;A(O)(T),T;Q	T,a1
C	G,m+0(FP)
J$4,F,V;E	V,V;A(O)(V),O;C	T,F;C	I,K;C	H,I;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18059(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn18441(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),K;J$88,F,O;E	O,O;A(K)(O),K;P	K,a1;C	Y,G;U	a2;a1:AH	56(G),(O,T);AE	T,K;AP	a5;J	K<<4,O,K;AH(K),(K,AB);C	Ty10(SB),F;AE	F,K;s	a4
C	G,m+0(FP)
C(AB),K;C	H,F;C	I,H;N(K)
C	m+0(FP),I
A	40(I),I;P	I,a3;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)
a4:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn18443(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$104,F,T;E	T,T;A(O)(T),O;Q	O,a1;AH	56(G),(T,V);AE	V,O;AP	a3;J	O<<4,T,O;AH(O),(O,AB);C	Ty11(SB),F;AE	F,O;s	a2
C	G,m+0(FP)
C(AB),O;C	H,F;C	I,H;C	K,I;N(O)
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C	O,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn18446(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$132,F,O;E	O,O;A(K)(O),K;Q	K,a1;AH	56(G),(O,T);AE	T,K;AP	a3;J	K<<4,O,K;AH(K),(K,AB);C	Ty10(SB),F;AE	F,K;s	a2
C	G,m+0(FP)
C(AB),K;C	H,F;C	I,H;N(K)
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn18466(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a1
C	G,m+0(FP)
C	32(G),O;E	F,T;A(O)(T),T;J$4,F,V;E	V,V;A(O)(V),O;C	T,F;C	Y,I;C	H,K;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18058(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:R$0,G;u	NE,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18468(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11522,O;C$11523,T;C$11524,V;C	H,I;C$3,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18485(SB),$128-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	Y,g;C	Y,d;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;S(g,d),48a;N ·gcasmFwdFn18484(SB);A 56a,G
C	m+0(FP),f
A	40(f),f;Q	f,a0;C	Y,G
A G,r0+40(FP)
L(M)
a0:
A G,r0+40(FP)
L(M)

TEXT ·Fn1856(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),I;U	a2;a0:
L(M)
a1:C	32(G),I;c$1,H,H
A	l0+8(FP),F
a2:A	H,52a;P	F,a3;C	Y,O;U	a7;a3:J$20,F,K;E	K,K;A(I)(K),O;R$0,O;Ac	a4;C	Y,O;U	a7;a4:c$1,O,T;A	T,(I)(K);J$28,F,K;E	K,K;A(I)(K),K;R$1,O;z	a5;J	O<<2,K,O;c$8,O,O;E	O,O;A(I)(O),O;U	a6;a5:C	Y,O;a6:J$16,F,V;E	V,V;A	O,(I)(V);J	T<<2,K,K;E	K,K;A(I)(K),O;A	Y,(I)(K);a7:C	O,F;C G,8a;A F,16a;N ·gcasmFwdFn16142(SB)
C	m+0(FP),G
A	40(G),H;P	H,a8;A	52a,H;R$1,H;s	a1;U	a0;a8:
L(M)

TEXT ·Fn18628(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),K;P	K,a0;J$60,F,K;E	K,K;A(I)(K),I;A	I,68a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn18586(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a1;A	68a,F;R	F,G;u	EQ,G
A G,r0+16(FP)
L(M)
a0:C	K,F;C G,8a;S(F,H),16a;N ·Fn18436(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn18645(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11591,O;C$11592,T;C$11593,V;C	H,I;C$12,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18654(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;Q	F,a0;J$12,F,O;E	O,O;A(K)(O),O;U	a1;a0:C	Y,O;a1:P	O,a2;C	Y,O;U	a3;a2:J$108,O,O;E	O,O;A(K)(O),O;a3:J$24,F,T;E	T,T;A(K)(T),K;AH	56(G),(T,V);AE	V,K;AP	a6;J	K<<4,T,K;AH(K),(K,AB);C	Ty11(SB),F;AE	F,K;s	a5
C	G,m+0(FP)
C(AB),K;C	O,F;N(K)
C	m+0(FP),K
A	40(K),K;Q	K,a4;C	Y,G
A G,r0+24(FP)
L(M)
a4:
A G,r0+24(FP)
L(M)
a5:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a6:N	Tbnd(SB);AR$0

TEXT ·Fn18658(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11594,O;C$11595,T;C$11596,V;C	H,I;C$15,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn18673(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	I,a0;J$40,F,F;E	F,F;A(G)(F),I;AF	H,I,H;A	H,(G)(F)
L(M)
a0:J$40,F,F;E	F,F;A(G)(F),I;BIC	H,I,H;A	H,(G)(F)
L(M)

TEXT ·Fn18686(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
Z(G),l;C	T,V;C	O,T;C	K,O;C	I,K;C$1,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18684(SB);A 48a,G
C	m+0(FP),X
A	40(X),g;P	g,a1;P	G,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:C	32(X),F
A	l1+12(FP),H
J$40,H,H;E	H,H;A(F)(H),I;AF$4,I,I;A	I,(F)(H);C$1,G
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn18690(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;A(K)(O),O;Q	O,a1
C	G,m+0(FP)
J$4,F,O;E	O,O;A(K)(O),F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17992(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn18709(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;Q	F,a0;C	32(G),T;J$24,F,V;E	V,V;A	O,(T)(V);J$20,F,O;E	O,O;A	K,(T)(O);J$12,F,K;E	K,K;A	H,(T)(K);J$16,F,H;E	H,H;A	I,(T)(H);a0:C	F,G
A G,r0+32(FP)
L(M)

TEXT ·Fn18731(SB),$64-8
D
C m+0(FP),G
Z(G),l;C$28160908,F;C G,8a;A F,16a;N ·gcasmFwdFn18734(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;Q	G,a0;C	·_consts+1680(SB),H;C$1,I;Z	I,(F)(H);a0:C	·_consts+1688(SB),H;R$0,G;u	NE,G;A	G,(F)(H)
L(M)
a1:
L(M)

TEXT ·Fn18759(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C$9131873,H;C$466,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0
A	l0+8(FP),F
C$9131873,H;C$467,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18765(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;E	F,O;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn19043(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a1;C	G,F;C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn18073(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	Y,F;C	Y,I
A	l1+12(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18768(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18766(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;E	F,O;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn19043(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a1;C	32(I),O;E	G,T;A(O)(T),H;C	I,G;C	Y,F;C	Y,I
A	l1+12(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18768(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18775(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$127,F;AK	a0;C	32(G),I;C	·_consts+1696(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;AU	F,H;u	NE,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18809(SB),$64-8
D
C m+0(FP),G
Z(G),l;C$167772451,F;C G,8a;A F,16a;N ·gcasmFwdFn17923(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C	32(H),G;U	a3;a0:C	H,G;C$24269440,F;C G,8a;A F,16a;N ·gcasmFwdFn17913(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a2;a1:
L(M)
a2:C	32(H),G;a3:C	·_consts+1704(SB),F;C$1,H;Z	H,(G)(F)
L(M)

TEXT ·Fn18819(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	F,H;C	Y,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn18820(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn18821(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9132944,H;C$236,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18824(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+1712(SB),K;A(I)(K),K;AQ$1,K;z	a2;R$255,K;AK	a0;C	·_consts+1720(SB),O;J	K<<3,O,K;E	K,K;A(I)(K),I;U	a1;a0:C	Y,I;a1:
C	G,m+0(FP)
C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18820(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2
L(M)
a2:
L(M)

TEXT ·Fn18836(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
A	l2+16(FP),H
A	l3+20(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn18847(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$48,F,F;q$255,F,F;R$54,F;AK	a0;C	32(G),H;C	·_consts+1728(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18854(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;q$15,H,K;C	·_consts+1736(SB),O;J	O,K,K;E	K,K;W(I)(K),K;J$1,F,O;E	O,O;Z	K,(I)(O);E	H,H;C	·_consts+1736(SB),K;J	H>>4,K,H;E	H,H;W(I)(H),H;E	F,F;Z	H,(I)(F);C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18860(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$20,F,O;E	O,O;A(K)(O),H;P	H,a0;C	Y,G;U	a2;a0:E	H,O;A(K)(O),K;P	K,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18858(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn18899(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$12,F,K;E	K,K;C$-4294967292,O;C	O,(G)(K);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$1,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn1890(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;C	I,64a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3760(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I;C	64a,K;A	G,(I)(K)
A	l0+8(FP),K
J$8,K,K;E	K,K;C	K,64a;A(I)(K),F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn3760(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:
L(M)
a1:C	32(H),F;C	64a,H;A	G,(F)(H)
L(M)

TEXT ·Fn18904(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$12,F,K;E	K,K;C$-4294967292,O;C	O,(G)(K);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$2,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn18907(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$12,F,K;E	K,K;C$-4294967288,O;C	O,(G)(K);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$2,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn18911(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$16,F,O;E	O,O;C$-1,T;A	T,(G)(O);J$12,F,O;E	O,O;A	K,(G)(O);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$2,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn18919(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$16,F,O;E	O,O;C$-1,T;A	T,(G)(O);J$12,F,O;E	O,O;A	K,(G)(O);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$5,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn18925(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$16,F,O;E	O,O;C$-1,T;A	T,(G)(O);J$12,F,O;E	O,O;A	K,(G)(O);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C$7,K;A	K,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn18938(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$16,F,T;E	T,T;C	T,64a;A(O)(T),T;J$20,F,V;E	V,V;A(O)(V),H;C	T,F;C$9131314,I;C$29,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:C	32(O),G;C	64a,F;A	Y,(G)(F)
L(M)

TEXT ·Fn18959(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;E	F,O;W(K)(O),K;AS$1,K,a1
A	F,l0+8(FP)
C$1,H;C	H,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18961(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	K,G
A	l0+8(FP),F
U	a1;a0:C	K,G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn18962(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a2
A	l0+8(FP),F
a1:C G,8a;A F,16a;N ·gcasmFwdFn18963(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a3;a2:
L(M)
a3:
L(M)

TEXT ·Fn18979(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$76,F,V;E	V,V;A(T)(V),V;Q	V,a1;J$108,F,X;E	X,X;AH	56(G),(g,d);A(T)(X),F;AE	d,V;AP	a3;J	V<<4,g,T;AH(T),(T,AB);C	Ty12(SB),V;AE	V,T;s	a2
C	G,m+0(FP)
C(AB),T;N(T)
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:C	T,G;C	V,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn18980(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$68,F,T;E	T,T;A(O)(T),T;Q	T,a1;J$108,F,V;E	V,V;AH	56(G),(X,g);A(O)(V),F;AE	g,T;AP	a3;J	T<<4,X,O;AH(O),(O,AB);C	Ty13(SB),T;AE	T,O;s	a2
C	G,m+0(FP)
C(AB),O;N(O)
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C$1,G
A G,r0+24(FP)
L(M)
a2:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn18981(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$84,F,O;E	O,O;A(K)(O),O;Q	O,a0;J$108,F,T;E	T,T;AH	56(G),(V,X);A(K)(T),F;AE	X,O;AP	a2;J	O<<4,V,K;AH(K),(K,AB);C	Ty14(SB),O;AE	O,K;s	a1
C	G,m+0(FP)
C(AB),K;N(K)
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)
a1:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn18988(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C G,8a;N ·gcasmFwdFn17932(SB);A 16a,G
C	m+0(FP),F
A	40(F),F;Q	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn18993(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$22,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3
A	l1+12(FP),F
Q	F,a2;C	32(I),H;Q	G,a0;E	G,G;A(H)(G),G;U	a1;a0:C	Y,G;a1:E	F,F;A	G,(H)(F);a2:
L(M)
a3:
L(M)

TEXT ·Fn1900(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;J$12,I,H;E	H,H;A(F)(H),H;J$20,H,H;E	H,H;A(F)(H),H;J$36,H,H;E	H,H;W(F)(H),H;E	I,I;R$0,H;C$1249,H;C$1240,K;n	NE,H,K,H;A	H,(F)(I);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1901(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),K;J$20,K,K;E	K,K;A(H)(K),K;A	K,(H)(I);J$36,K,I;E	I,I;W(H)(I),I;E	F,F;E	K,K;R$0,I;C$1250,I;C$1241,O;n	NE,I,O,I;A	I,(H)(F);A(H)(K),G
A G,r0+16(FP)
L(M)

TEXT ·Fn19010(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	H,F;C G,8a;A F,16a;N ·Fn19066(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C$1,F;U	a3;a0:C	H,G
A	l1+12(FP),F
A	l2+16(FP),H
A	l3+20(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19068(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:R$0,G;u	NE,F;a3:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19027(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$4,H,O;E	O,O;A	K,(G)(O);E	H,K;A	I,(G)(K);E	F,F;A(G)(F),I;A	H,(G)(F);J$8,H,F;E	F,F;A	I,(G)(F)
L(M)

TEXT ·Fn19029(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$4,F;C	Y,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;E	G,H;C$1,I;A	I,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn1903(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;J$12,I,H;E	H,H;A(F)(H),H;J$20,H,H;E	H,H;A(F)(H),H;J$36,H,H;E	H,H;W(F)(H),H;E	I,I;R$0,H;C$1250,H;C$1241,K;n	NE,H,K,H;A	H,(F)(I);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19031(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),K;E	F,O;A	Y,(K)(O);C$9131575,H;C$144,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn19034(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;R$255,F;AK	a0;C	·_consts+1720(SB),I;J	F<<3,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19035(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;R$255,F;AK	a0;C	·_consts+1720(SB),K;J	F<<3,K,F;E	F,F;A	H,(I)(F);a0:u	LS,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19037(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,F;A(K)(F),O;J	H,O,H;A	H,(K)(F);E	I,F;A	H,(K)(F);C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn1904(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),K;J$20,K,K;E	K,K;A(H)(K),K;A	K,(H)(I);J$36,K,I;E	I,I;W(H)(I),I;E	F,F;E	K,K;R$0,I;C$1249,I;C$1240,O;n	NE,I,O,I;A	I,(H)(F);A(H)(K),G
A G,r0+16(FP)
L(M)

TEXT ·Fn1905(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,H;C$1251,K;A	K,(F)(H);J$12,I,H;E	H,H;A(F)(H),H;J$32,H,H;E	H,H;A(F)(H),I;J$1,I,I;A	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19052(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$4,F,F;E	F,F;A(G)(F),F;J$8,F,H;E	H,H;A	Y,(G)(H);J$20,F,F;E	F,F;A(G)(F),H;C$13,I;AF	I,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn19062(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;E	K,K;A(I)(K),F;E	H,K;A(I)(K),K;Af$3,K,K;J	K<<1,K,K;C	·_consts+1744(SB),O;J	O,K,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19063(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;J$4,K,K;E	K,K;A(I)(K),F;E	H,K;A(I)(K),K;Af$3,K,K;J	K<<1,K,K;C	·_consts+1752(SB),O;J	K,O,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19066(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19059(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	Y,G;U	a3;a0:A	G,68a;C	G,F;C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn19065(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;A	G,64a;C	H,G;A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn17014(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:A	64a,G;a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn19076(SB),$48-8
D
C m+0(FP),G
Z(G),l;C G,8a;N ·Fn19029(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0
L(M)
a0:C	32(F),F;C	·_consts+1760(SB),H;A	G,(F)(H);C	·_consts+1768(SB),H;R$0,G;u	NE,G;A	G,(F)(H)
L(M)

TEXT ·Fn19080(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·Fn19438(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a2;C	32(H),F;Q	G,a0;J$20,G,H;E	H,H;C$11754,I;A	I,(F)(H);a0:Q	G,a1;J$24,G,H;E	H,H;C$11755,I;A	I,(F)(H);a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19108(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	F,I;C	H,K;C	Y,O;C	Y,T;C	Y,V;C$11769,F;C$9183438,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·Fn19121(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn19109(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C$9257269,H;C	F,I;C	Y,K;C	Y,O;C$9844351,T;C$11770,F;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn19127(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn19110(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	F,I;C	H,K;C	Y,O;C	Y,T;C	Y,V;C$11771,F;C$9257269,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·Fn19121(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn19121(SB),$144-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
C	T,X;C	V,g;C	Y,d;C	Y,f;C	K,T;C	O,V;C	H,K;C	I,O;C	Y,H;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;S(g,d),48a;A f,56a;N ·gcasmFwdFn19120(SB);A 64a,G
C	m+0(FP),j
A	40(j),j;Q	j,a0;C	Y,G
A G,r0+40(FP)
L(M)
a0:
A G,r0+40(FP)
L(M)

TEXT ·Fn19122(SB),$144-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	Y,g;C	V,d;C	X,f;C	T,V;C	Y,X;C	O,T;C	K,O;C	I,K;C	H,I;C	F,H;C	Y,F;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;S(g,d),48a;A f,56a;N ·gcasmFwdFn19120(SB);A 64a,G
C	m+0(FP),j
A	40(j),j;Q	j,a0;C	Y,G
A G,r0+40(FP)
L(M)
a0:
A G,r0+40(FP)
L(M)

TEXT ·Fn19125(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
AS$0,H,a0;C$9133923,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
A G,r0+24(FP)
L(M)
a0:C$9133923,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn19126(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
AS$0,H,a0;C	Y,H;C	I,K;C$9133923,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·Fn18836(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1
L(M)
a0:C$9133923,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn19141(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	F,I;C	H,K;C	Y,O;C	Y,T;C	Y,V;C$11785,F;C$9292999,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·Fn19121(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn1915(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a2;Q	H,a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C	32(G),H;J$8,F,F;E	F,F;W(H)(F),F;R$1,F;u	NE,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19175(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),F;C$9135575,H;C$115,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$24339304,H;C G,8a;S(F,H),16a;N ·Fn17094(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn19206(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$24339304,I;C	Y,K;C	Y,O;C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn17467(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a0;Q	G,a2;A	G,100a;C	G,F;C	V,G;C G,8a;A F,16a;N ·gcasmFwdFn19203(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	100a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn19208(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn18477(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;C	H,G
A	l0+8(FP),F
A	l1+12(FP),H
C$-1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19189(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19209(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19057(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn18474(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;C	H,G
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19189(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19216(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn19215(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$8,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·Fn19031(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9118368,H;C$323,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn19237(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;E	H,H;A(I)(H),H;R	F,H;u	LT,F;u	GT,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1924(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
Z(G),l;R$8,H;Ag	a0;c$1,H,I;E	I,K;AF	K>>1,I,I;E	I,K;AF	K>>2,I,I;E	I,K;AF	K>>4,I,I;E	I,K;AF	K>>8,I,I;E	I,K;AF	K>>16,I,I;J$1,I,I;U	a1;a0:C$8,I;a1:C	32(G),K;J$8,F,O;E	O,O;C(K)(O),K;E	I,H;AE	K,H;Aq	a2
C	G,m+0(FP)
C G,8a;A F,16a;C H,24a;N ·gcasmFwdFn1925(SB)
C	m+0(FP),I
A	40(I),I;P	I,a3;a2:
L(M)
a3:
L(M)

TEXT ·Fn19250(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	H,a0;C	Y,G;U	a2;a0:C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;Q	K,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
J$16,H,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn19258(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19259(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	I,K;C$11854,O;C$11855,T;C$11856,V;C	H,I;C$5,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn18051(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn19276(SB),$64-12
D
C m+0(FP),G
C	Y,F;C$5,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2;C	Y,F;C	G,H;C	I,G;C G,8a;S(F,H),16a;N ·gcasmFwdFn19275(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+8(FP)
L(M)
a1:
A G,r0+8(FP)
L(M)
a2:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19284(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
AS$31,H,a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C	H,I;C	Y,K;C	F,H;C	Y,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn19282(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19288(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C G,8a;N ·Fn19276(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a2
A	l1+12(FP),I
R$0,I;Ac	a0;C	Y,G;U	a3;a0:P	G,a1;C	Y,G;U	a3;a1:
A	l0+8(FP),H
C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19267(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a3;a2:C	Y,G
A G,r0+16(FP)
L(M)
a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn19290(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
t l2+16(FP),F0
C G,8a;N ·Fn19276(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a2
A	l1+12(FP),I
R$0,I;Ac	a0;C	Y,G;U	a3;a0:P	G,a1;C	Y,G;U	a3;a1:
A	l0+8(FP),H
C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19267(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a3;a2:C	Y,G
A G,r0+24(FP)
L(M)
a3:
A G,r0+24(FP)
L(M)

TEXT ·Fn19291(SB),$64-12
D
C m+0(FP),G
C G,8a;N ·Fn19276(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1;P	G,a0;C	Y,F;U	a3;a0:C	G,H;C	F,G;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19268(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:C	Y,G
A G,r0+8(FP)
L(M)
a2:R$1,G;u	EQ,F;a3:C	F,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19294(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$28,F,I;E	I,I;A	Y,(H)(I);E	F,F;A(H)(F),G;A	Y,(H)(F)
A G,r0+16(FP)
L(M)

TEXT ·Fn19314(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn19355(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	Y,G;U	a3;a0:C	32(H),K
A	l0+8(FP),F
J$8,F,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),K;C	G,I;C	H,G;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C$1,G;a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn19324(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	Y,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn19339(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	Y,G;U	a3;a0:C	32(K),O
A	l0+8(FP),F
J$8,F,T;E	T,T;A(O)(T),T;E	T,T;A(O)(T),H;C	G,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18579(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C$1,G;a3:
A G,r0+24(FP)
L(M)

TEXT ·Fn19375(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$28,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$32,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn19388(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$9328761,H;C G,8a;S(F,H),16a;N ·Fn18628(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2;C	I,G
A	l0+8(FP),F
C$6,H;C$1536,I;C$4105,K;C	Y,O
A	l1+12(FP),T
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn18636(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19395(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
R$1024,F;BB	a1;R$4096,F;AP	a0;C$3,G
A G,r0+16(FP)
L(M)
a0:R$8192,F;C$4,F;C$5,H;n	LO,F,H,G
A G,r0+16(FP)
L(M)
a1:C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1940(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,I;E	I,I;A(H)(I),K;P	K,a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn1941(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:c$1,K,G;A	G,(H)(I)
L(M)

TEXT ·Fn19426(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;R$0,I;Ac	a0;C	Y,K;U	a1;a0:E	F,K;A(H)(K),K;E	K,K;A(H)(K),K;q$1,K,K;a1:Q	K,a4;Q	F,a3;J$12,F,K;E	K,K;A(H)(K),K;C	·_consts+1776(SB),O;A(H)(O),O;R$0,K;C$-1,T;C$1,V;n	NE,T,V,X;R	K,O;s	a6;C	·_consts+1784(SB),O;A(H)(O),O;R	I,O;BB	a6;R$0,K;n	NE,V,T,K;R	I,O;Ac	a7;R$0,I;Aq	a2;E	F,F;A(H)(F),F;C	·_consts+1792(SB),O;A(H)(O),O;J	I<<2,F,F;J	I<<2,O,O;c$4,F,F;c$4,O,O;J$1,I,I;U	a9;a2:C	Y,G;U	a5;a3:C$1,G;U	a5;a4:C	Y,G
A G,r0+16(FP)
L(M)
a5:R$0,G;u	GT,G
A G,r0+16(FP)
L(M)
a6:C	X,G;U	a5;a7:C	K,X;U	a6;a8:c$4,F,F;c$4,O,O;a9:E	F,T;A(H)(T),T;E	O,V;A(H)(V),V;R	T,V;Ag	a6;AK	a7;c$1,I,I;R$2,I;BA	a8;C	Y,G;U	a5

TEXT ·Fn19435(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$28,F;C$9128290,H;C$213,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$8,G,H;E	H,H;C$1,I;A	I,(F)(H);J$16,G,H;E	H,H;A	Y,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19438(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$28,F;C$9128290,H;C$213,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$8,G,H;E	H,H;C$1,I;A	I,(F)(H);J$16,G,H;E	H,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19439(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C$9128290,H;C$478,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$9128290,H;C$479,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn1945(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn1942(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
C	G,I;C	H,G
A	l1+12(FP),H
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn1943(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2;J$16,G,F;C	K,G
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·Fn1915(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:R$0,G;u	NE,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19463(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;P	K,a1;J$8,F,K;E	K,K;E	F,O;A(I)(O),O;J$32,O,O;E	O,O;A(I)(O),O;AH	56(G),(T,V);A(I)(K),F;AE	V,O;AP	a3;J	O<<4,T,I;AH(I),(I,AB);C	Ty6(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:J$32,F,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn19476(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a0
C	G,m+0(FP)
E	H,K;A(I)(K),F;C$15,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18739(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a4;Q	G,a3;C	32(I),H;C	G,F;C	I,G;C	H,I;a0:P	F,a1;C	Y,G;U	a2;a1:J$8,F,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn19030(SB);A 24a,G;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19481(SB),$48-8
D
C m+0(FP),G
Z(G),l;C G,8a;N ·Fn19029(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0
L(M)
a0:C	32(F),F;C	·_consts+1800(SB),H;A	G,(F)(H);C	·_consts+1808(SB),H;R$0,G;u	NE,G;A	G,(F)(H)
L(M)

TEXT ·Fn19508(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;E	H,H;A(I)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1958(SB),$80-12
D
C m+0(FP),G
Z(G),l;C G,8a;N ·gcasmFwdFn1938(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;A	G,68a;C	F,G;C$1,F;C$4,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+8(FP)
L(M)
a1:C	32(I),F;E	G,H;A	68a,I;A	I,(F)(H)
A G,r0+8(FP)
L(M)

TEXT ·Fn1959(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn1939(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;A	G,68a;C	H,G;C$1,F;C$4,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;A	G,64a;C	32(I),H;E	G,K;A	68a,F;A	F,(H)(K);C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn1950(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	64a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn1960(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn1939(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;A	G,68a;C	H,G;C$1,F;C$4,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;A	G,64a;C	32(I),H;E	G,K;A	68a,F;A	F,(H)(K);C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn1947(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	64a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19720(SB),$16-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+1816(SB),H;A(F)(H),H;P	H,a0;C$10,G
A G,r0+8(FP)
L(M)
a0:E	H,H;A(F)(H),F;J$10,F,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19725(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn19715(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a2;Q	G,a1;C	32(H),F
A	l0+8(FP),H
J$132,H,I;E	I,I;W(F)(I),I;AY$1,I,a0;C$-1,G
A G,r0+16(FP)
L(M)
a0:J$136,H,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19780(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
P	H,a0;C	Y,H;C	I,K;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn19781(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a1
A G,r0+24(FP)
L(M)
a0:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
A	l2+16(FP),K
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn19781(SB);A 32a,G
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn19783(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Q	H,a0;C$9289887,H;C	I,K;C$4,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn19781(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a1
L(M)
a0:C$9294062,H;C	I,K;C$5,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn19781(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn1982(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$1,F;C$16,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;A	G,68a;C	I,G;C$8,F;BI(G,F),8a;N ·gcasmFwdFn1910(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:C	Y,G
A G,r0+8(FP)
L(M)
a1:C	32(H),F;A	68a,H;J$4,H,I;E	I,I;C$8,K;C	K,(F)(I);E	H,I;A	G,(F)(I);C	H,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19839(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$56,F,F;E	F,F;A(H)(F),F;Q	F,a0;E	F,F;A(H)(F),F;R$0,F;n	GT,F,Y,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19872(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),G;J$12,F,T;E	T,T;A	O,(G)(T);J$8,F,O;E	O,O;A	K,(G)(O);J$4,F,K;E	K,K;A	I,(G)(K);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn19874(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$103,F;AK	a0;C	32(G),H;C	·_consts+1824(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8646597,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19886(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;A(K)(O),O;E	O,O;A(K)(O),O;J$4,O,O;E	O,O;A(K)(O),O;E	H,T;A(K)(T),T;E	T,T;A(K)(T),T;J$4,T,T;E	T,T;A(K)(T),T;J$12,O,V;E	V,V;A(K)(V),I;J$12,T,V;E	V,V;A(K)(V),V;c	V,I,V;P	V,a1;P	I,a0;C	Y,V;U	a1;a0:J$16,O,O;E	O,O;A(K)(O),F;J$16,T,O;E	O,O;A(K)(O),H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37983(SB);A 32a,G;C	G,V;a1:C	V,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19919(SB),$80-12
D
C m+0(FP),G
Z(G),l;C$156,F;C$9118514,H;C$2914,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$148,G,H;E	H,H;A	Y,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn19937(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;E	F,O;A(K)(O),F;C$9126223,H;C$90,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$9126223,H;C$91,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn19941(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$20,F,F;E	F,F;A(G)(F),I;AF	H,I,I;q$1920,H,H;AF$128,I,K;R$0,H;n	NE,K,I,H;A	H,(G)(F)
L(M)

TEXT ·Fn19947(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2;C	32(G),H;E	F,F;A(H)(F),F;P	F,a0;C$-1,F;U	a1;a0:E	F,F;A(H)(F),F;a1:R$0,F;n	GT,F,Y,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn19955(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;P	F,a0;C	Y,V;U	a1;a0:J$44,F,V;E	V,V;A(T)(V),V;J$4,V,V;E	V,V;A(T)(V),V;a1:Q	V,a3
C	G,m+0(FP)
J$8,V,X;E	X,X;A(T)(X),F;E	V,V;A(T)(V),T;C	Y,K;C	H,O;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn18001(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a2;C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn19993(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;E	H,V;A(T)(V),H;J$4,O,O;E	O,O;A(T)(O),K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn17025(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:R$0,G;C$2,F;n	GT,F,Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn20009(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;Q	F,a0;J$12,I,O;E	O,O;A(K)(O),O;E	F,F;A	O,(K)(F);a0:Q	H,a1;J$16,I,F;E	F,F;A(K)(F),F;E	H,H;A	F,(K)(H);a1:C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20029(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	F,a0;E	F,F;J$80,I,K;A	K,(G)(F);a0:Q	H,a1;E	H,F;J$72,I,H;A	H,(G)(F);a1:
L(M)

TEXT ·Fn20039(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,I;A	Y,(F)(I);c$5,H,H;R$17,H;AK	a0;C	·_consts+1832(SB),I;J	H<<2,I,H;E	H,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20043(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,I;A	Y,(F)(I);c$1,H,H;R$21,H;AK	a0;C	·_consts+1840(SB),I;J	H<<2,I,H;E	H,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20048(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,I;A	Y,(F)(I);c$1,H,H;R$14,H;AK	a0;C	·_consts+1848(SB),I;J	H<<2,I,H;E	H,H;A(F)(H),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20069(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$4,F,I;E	I,I;C	I,64a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17981(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l1+12(FP),F
C$9399557,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·Fn18003(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(K),F
A	l0+8(FP),H
E	H,H;A	G,(F)(H);C	64a,H;A	G,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn20076(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$44,F;C$9133150,H;C$97,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a4;Q	G,a2;C	32(K),F
A	l0+8(FP),H
P	H,a0;C	Y,H;U	a1;a0:J$4,H,H;E	H,H;A(F)(H),H;a1:E	G,I;A	H,(F)(I);U	a3;a2:C	Y,G;a3:
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20089(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$16,F;C$9133227,H;C$53,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a3;Q	G,a2;C	32(K),F
A	l0+8(FP),H
P	H,a0;C	Y,H;U	a1;a0:J$4,H,H;E	H,H;A(F)(H),H;a1:E	G,I;A	H,(F)(I);a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20094(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17726(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$8,H,F;C G,8a;A F,16a;N ·gcasmFwdFn20067(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9133227,H;C$131,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20137(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20534(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20138(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn20139(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20537(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20138(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn20215(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),O;J$64,F,T;E	T,T;A(O)(T),T;J$24,F,V;E	V,V;A(O)(V),O;Af$4,O,H;C	T,F;C$9134719,I;C$558,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),G
A	40(G),O;P	O,a1
A	l0+8(FP),F
C$152,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20225(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$624,F,F;C G,8a;A F,16a;N ·Fn20215(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn20533(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$848,H;C$9134324,I;C$327,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20257(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;R$16,I;s	a0;C	32(G),I;J$8,H,K;E	K,K;C(I)(K),K;J$40,F,O;E	O,O;C	K,(I)(O);E	H,H;C(I)(H),H;J$32,F,F;E	F,F;C	H,(I)(F);a0:u	EQ,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20312(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	K,64a;C$648,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
A	l0+8(FP),K
J$628,K,O;E	O,O;J$376,K,T;C	64a,V;A	T,(V)(O);J$624,K,O;E	O,O;J$128,K,K;A	K,(V)(O)
L(M)

TEXT ·Fn20375(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20534(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20376(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn20377(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20537(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20376(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn20389(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn20533(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$248,H;C$9135708,I;C$73,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20400(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn20533(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$704,H;C$9134896,I;C$88,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20421(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$2,F;AK	a0;C	32(G),H;C	·_consts+1856(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;J$4,F,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20465(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	K,64a;C$416,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
A	l0+8(FP),K
J$392,K,O;E	O,O;J$256,K,T;C	64a,V;A	T,(V)(O);J$388,K,O;E	O,O;J$128,K,K;A	K,(V)(O)
L(M)

TEXT ·Fn20468(SB),$128-20
D
C m+0(FP),G
A l0+8(FP),F
C$2,H;C$192,I;C$64,K;C	K,O;C$16,T;C$24436428,V;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;C T,40a;A V,48a;N ·gcasmFwdFn20472(SB);A 56a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn20491(SB),$128-20
D
C m+0(FP),G
A l0+8(FP),F
C$2,H;C$128,I;C$64,K;C	K,O;C$16,T;C$24436380,V;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;C T,40a;A V,48a;N ·gcasmFwdFn20472(SB);A 56a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn2052(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,H,O;E	O,O;W(K)(O),O;R$4,O;z	a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
c$8,F,O;E	O,O;A(K)(O),F;E	H,O;C(K)(O),H;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn1932(SB);A 40a,G
C	m+0(FP),K
A	40(K),K;P	K,a2;a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20523(SB),$128-20
D
C m+0(FP),G
A l0+8(FP),F
C$65538,H;C$192,I;C$64,K;C	Y,O;C$18,T;C$24436560,V;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;C T,40a;A V,48a;N ·gcasmFwdFn20472(SB);A 56a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn20538(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),X;J$8,H,g;E	g,g;A(X)(g),g;J$12,H,d;E	d,d;A(X)(d),X;C	g,H;C	O,T;C$1,V;C	K,O;C	I,K;C	X,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn20535(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn20539(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),X;J$8,H,g;E	g,g;A(X)(g),g;J$12,H,d;E	d,d;A(X)(d),X;C	g,H;C	O,T;C	Y,V;C	K,O;C	I,K;C	X,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn20535(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn20570(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C	Y,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn20569(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;Q	G,a0;C	32(T),F
A	l2+16(FP),H
E	H,H;A	Y,(F)(H);a0:R$0,G;u	NE,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn2059(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),I;A	I,52a;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·Fn1940(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;A	52a,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn20597(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$4,F,H;E	H,H;C	Y,(G)(H);E	F,H;C$16842784,I;A	I,(G)(H);J$12,F,H;E	H,H;C	Y,(G)(H);J$20,F,H;E	H,H;C	Y,(G)(H);J$28,F,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn20606(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn20607(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;C	32(H),K
A	l0+8(FP),O
J$8,O,O;E	O,O;A(K)(O),F;C	H,G
A	l1+12(FP),H
A	l2+16(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17992(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:R$0,G;u	NE,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20627(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$16,K;AP	a0;C	Y,G;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20624(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3;P	G,a1;C	Y,G;U	a2;a1:C	32(I),F
A	l2+16(FP),H
E	H,H;C$16,I;A	I,(F)(H);C$1,G;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20629(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$92,F;C$9120127,H;C$24,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$92,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20633(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	I,a0;C	I,O;C	H,T;U	a6;a0:
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
C	32(G),K;J$20,F,O;E	O,O;A(K)(O),T;J$16,F,V;E	V,V;A(K)(V),X;J	I<<3,X,g;A	g,(K)(V);E	I,V;J$88,F,d;E	d,d;C	d,88a;R	g,X;CSINC	LS,T,T,T;J	V>>29,T,T;A	T,(K)(O);A(K)(d),O;Q	O,a3;J	O,F,T;J	I,O,V;AF	I,V,X;J$24,T,T;R$64,X;Ag	a2;A	O,72a;A	V,84a;C$64,K;c	O,K,K;Q	K,a1;C	T,F;C	K,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
C	m+0(FP),G
A	l0+8(FP),F
a1:J$24,F,H;A	H,64a;C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn20622(SB)
A	l1+12(FP),K
A	72a,O;c	O,K,K;A	K,80a
C	m+0(FP),G
C	32(G),K;C	K,96a;A	64a,F;C	Y,H;C$68,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	80a,K;J$64,K,H;A	84a,K;c$64,K,I
C	m+0(FP),G
A	l0+8(FP),F
A	l2+16(FP),O
A	l1+12(FP),T
C	88a,d;C	96a,K;U	a4;a2:C	K,96a;C	T,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);C	88a,K;C	96a,O;A(O)(K),T
A	l2+16(FP),I
J	I,T,T;A	T,(O)(K)
C	m+0(FP),G
A	l0+8(FP),F
C	I,O
A	l1+12(FP),T
U	a6;a3:C	I,O;C	H,T;a4:AG$6,I,$26,V;Q	V,a5;A	I,76a;A	H,68a;C	V,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn20622(SB);A	76a,K;q$-64,K,O
C	m+0(FP),G
C	32(G),T;A	68a,V;J	V,O,H;q$63,K,I
A	l0+8(FP),F
A	l2+16(FP),O
C	88a,d;C	T,K
A	l1+12(FP),T
a5:Q	I,a6;A	I,(K)(d);J$24,F,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
C	m+0(FP),G
A	l0+8(FP),F
A	l2+16(FP),O
A	l1+12(FP),T
a6:J$92,F,F;C	T,H;C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn20515(SB);A 32a,G;C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20638(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$188,F;C$9120495,H;C$61,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$188,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20644(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$1457,F,F;R$2,F;AK	a0;C	32(G),H;C	·_consts+1864(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20681(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$360,F;C$9119672,H;C$73,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a4;Q	G,a2;C	32(K),F
A	l0+8(FP),H
P	H,a0;C	Y,H;U	a1;a0:J$4,H,H;E	H,H;A(F)(H),H;a1:E	G,I;A	H,(F)(I);U	a3;a2:C	Y,G;a3:
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20694(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$1,F;C$9119767,H;C$52,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F
A	l0+8(FP),H
E	H,H;W(F)(H),H;E	G,I;Z	H,(F)(I);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20702(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$96,F;C$9119907,H;C$24,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$96,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2071(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;c$80,F,F;E	F,F;A(K)(F),F;E	F,O;A(K)(O),O;E	H,H;A	O,(K)(H);J$8,F,F;E	F,F;A(K)(F),F;E	I,H;A	F,(K)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20721(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$20,K;AP	a0;C	Y,G;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20518(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3;P	G,a1;C	Y,G;U	a2;a1:C	32(I),F
A	l2+16(FP),H
E	H,H;C$20,I;A	I,(F)(H);C$1,G;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20725(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	K,64a;J$20,F,F;C	Y,H;C$76,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),F
J$16,F,K;E	K,K;C$-1009589776,O;C	64a,T;A	O,(T)(K);J$8,F,K;E	K,K;C$1167088121787636990,O;C	O,(T)(K);E	F,K;C$-1167088121787636991,O;C	O,(T)(K)
C	m+0(FP),G
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20726(SB);A 24a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:R$0,G;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20729(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$28,K;AP	a0;C	Y,G;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20710(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3;P	G,a1;C	Y,G;U	a2;a1:C	32(I),F
A	l2+16(FP),H
E	H,H;C$28,I;A	I,(F)(H);C$1,G;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20738(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$32,K;AP	a0;C	Y,G;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20710(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3;P	G,a1;C	Y,G;U	a2;a1:C	32(I),F
A	l2+16(FP),H
E	H,H;C$32,I;A	I,(F)(H);C$1,G;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20744(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$24,K;AP	a0;C	Y,G;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20710(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a3;P	G,a1;C	Y,G;U	a2;a1:C	32(I),F
A	l2+16(FP),H
E	H,H;C$24,I;A	I,(F)(H);C$1,G;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20750(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$48,K;AP	a0;C	Y,F;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20715(SB);A 24a,G;Q	G,a1
C	m+0(FP),F
C	32(F),F
A	l2+16(FP),H
E	H,H;C$48,I;A	I,(F)(H);a1:R$0,G;u	NE,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20759(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$64,K;AP	a0;C	Y,F;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20715(SB);A 24a,G;Q	G,a1
C	m+0(FP),F
C	32(F),F
A	l2+16(FP),H
E	H,H;C$64,I;A	I,(F)(H);a1:R$0,G;u	NE,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20765(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$28,K;AP	a0;C	Y,F;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20715(SB);A 24a,G;Q	G,a1
C	m+0(FP),F
C	32(F),F
A	l2+16(FP),H
E	H,H;C$28,I;A	I,(F)(H);a1:R$0,G;u	NE,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20771(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$32,K;AP	a0;C	Y,F;U	a2;a0:
C	G,m+0(FP)
A	I,l2+16(FP)
C	F,I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn20715(SB);A 24a,G;Q	G,a1
C	m+0(FP),F
C	32(F),F
A	l2+16(FP),H
E	H,H;C$32,I;A	I,(F)(H);a1:R$0,G;u	NE,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn20780(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	K,64a;C	Y,H;C$200,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),K
J$396,K,O;E	O,O;C	64a,T;A	Y,(T)(O);J$376,K,K;E	K,K;A	Y,(T)(K)
L(M)

TEXT ·Fn20851(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$108,F;C$9120264,H;C$18,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$108,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20854(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20857(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$20,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20859(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$24,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20860(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$28,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20861(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$24,F,H;E	H,H;C	Y,(G)(H);J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C	Y,(G)(H);E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn20865(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$10,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20867(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$14,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20868(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$18,F,F;E	F,F;Ah$16,H,I;w	I,H,I;C$4278255360,K;q	K,I,I;Ah$8,H,H;w	I>>8,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn20870(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$14,H,I;E	I,I;C(G)(I),I;J$14,F,K;E	K,K;C	I,(G)(K);J$8,H,I;E	I,I;C(G)(I),I;J$8,F,K;E	K,K;C	I,(G)(K);E	H,H;C(G)(H),H;E	F,F;C	H,(G)(F)
L(M)

TEXT ·Fn20905(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$1454,F,F;R$2,F;AK	a0;C	32(G),H;C	·_consts+1872(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20938(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Q	H,a1;AS$0,H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:AG$1,H,$1,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20940(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
P	H,a0;C$1,G
A G,r0+16(FP)
L(M)
a0:AU$3,H;u	EQ,F;C$132,I;AU	I,H;u	NE,H;q	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn20954(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
P	H,a0;C$1,F;U	a2;a0:AS$0,H,a1;C$1,F;U	a2;a1:AU$2,H;u	EQ,F;C$132,I;AU	I,H;u	NE,H;q	H,F,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2098(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),K;c$8,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn1931(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn21039(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$260,F;C$9128616,H;C$47,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21062(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$292,F;C$9124374,H;C$65,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2107(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$8,G,G;E	G,G;A(I)(G),G;J$32,G,G;E	G,G;C(I)(G),G;J$8,H,F;E	F,F;AE$0,G;C$3,G;C$2,H;n	EQ,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn21077(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$260,F;C$9128530,H;C$44,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21082(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$44,F;C$9118415,H;C$1131,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$4,G,H;E	H,H;C$1,I;A	I,(F)(H);E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21089(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$88,F,F;E	F,F;A(I)(F),F;q$61440,F,F;R$4096,F;z	a1;Q	F,a0;C	Y,F;U	a2;a0:R$6,H;u	EQ,G
A G,r0+16(FP)
L(M)
a1:R$912,H;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21118(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$76,F,K;E	K,K;A(I)(K),I;AS$12,I,a0;C G,8a;S(F,H),16a;N ·gcasmFwdFn18177(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
A G,r0+24(FP)
L(M)
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn18175(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn21169(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$20,F,K;E	K,K;C	K,64a;A(I)(K),O;A	O,60a;AF$1,O,O;A	O,(I)(K);C G,8a;S(F,H),16a;N ·gcasmFwdFn17700(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(I),F;C	64a,H;A	60a,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn2130(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),K;c$8,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn1975(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn21389(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Q	H,a2;C$135,F;AU	F,H;z	a0;MVN	H,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21394(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$32,F;C$9123217,H;C$77,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;J$4,G,H;E	H,H;C$2,I;A	I,(F)(H);E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21468(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;J$4,H,H;E	H,H;A(I)(H),H;c	F,H,I;c	H,F,K;R$0,H;n	GT,K,I,H;R$0,F;n	GT,H,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21494(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$12,F;C$9129375,H;C$56,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H;C$32,I;A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21496(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),V;J$8,F,X;E	X,X;A(V)(X),X;J$4,F,g;E	g,g;A(V)(g),g;E	F,d;A(V)(d),V;C	X,F;C	I,O;C	K,T;C	V,I;C	H,K;C	g,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn18345(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn21498(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18343(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$8,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18343(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9129375,H;C$152,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21501(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$12,F;C$9129375,H;C$56,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H;C$56,I;A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21506(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18402(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$8,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn21863(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C$9129513,H;C$138,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21524(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);c$4,K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn21522(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+16(FP)
L(M)

TEXT ·Fn21532(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$68,F;C$9130851,H;C$110,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21535(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn21534(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
C$9130851,H;C$123,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21573(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$28,F;C$9130974,H;C$68,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21591(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$48,F;C$9131056,H;C$146,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2161(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),K;c$8,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn1979(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn21610(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$28,F;C$9130730,H;C$71,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21619(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$48,F;C$9130689,H;C$87,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21628(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$40,F;C$9130811,H;C$75,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2163(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:
A	H,l1+12(FP)
J$16,F,K;E	K,K;A(I)(K),K;c$8,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn1979(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13651(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn21637(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$48,F;C$9130650,H;C$334,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21653(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$28,F;C$9130394,H;C$132,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21673(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn21672(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9131015,H;C$384,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21715(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$36,F,O;E	O,O;A(K)(O),K;Q	K,a0
A	F,l0+8(FP)
C	K,F;C$32,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
a0:C$9126436,H;C$74,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1
L(M)
a1:
L(M)

TEXT ·Fn21741(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	H,a0;C	Y,F;U	a2;a0:Q	F,a1;C	32(G),I;J$4,F,K;E	K,K;J$8,H,H;A	H,(I)(K);a1:R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21748(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$4,H;s	a0;C	32(G),H;E	F,F;A(H)(F),I;A	Y,(H)(F);U	a1;a0:C	Y,I;a1:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21758(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$132,H;AU	H,F;u	NE,H;AU$3,F;z	a0;AF$2,H,H;a0:C	32(G),F;C	·_consts+1880(SB),I;J	H<<2,I,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)

TEXT ·Fn21784(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$132,H;AU	H,F;u	NE,H;AU$3,F;z	a0;AF$2,H,H;a0:C	32(G),F;C	·_consts+1888(SB),I;J	H<<2,I,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)

TEXT ·Fn21813(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
R$12,F;C$9328844,H;n	EQ,H,Y,H;R$11,F;C$9275818,F;n	EQ,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21873(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:AY$0,H,a1;C$1,F;U	a2;a1:C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn21894(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a3;AU$3,H;z	a2;C	32(G),I;J$144,F,K;E	K,K;A(I)(K),K;P	K,a0;C	Y,G;U	a4;a0:AS$0,H,a1;J$148,F,F;E	F,F;A(I)(F),F;P	F,a1;C	Y,G;U	a4;a1:C$1,G;U	a4;a2:C$1,G
A G,r0+16(FP)
L(M)
a3:C	Y,G;a4:
A G,r0+16(FP)
L(M)

TEXT ·Fn2191(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$80,G,G;E	G,G;A(I)(G),G;J$8,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$2,G;C$3,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn2193(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),O;P	O,a2;J$16,F,O;E	O,O;A(K)(O),O;c$80,O,T;E	T,T;c$4,O,V;E	V,V;W(K)(V),V;A(K)(T),F;R$1,V;s	a0;c$32,O,T;E	T,T;C(K)(T),T;C	·_consts+152(SB),V;C	T,(K)(V);c$40,O,T;E	T,T;C(K)(T),T;C	·_consts+160(SB),V;C	T,(K)(V);c$48,O,T;E	T,T;C(K)(T),T;C	·_consts+168(SB),V;C	T,(K)(V);c$56,O,T;E	T,T;C(K)(T),T;C	·_consts+176(SB),V;C	T,(K)(V);c$64,O,T;E	T,T;C(K)(T),T;C	·_consts+184(SB),V;C	T,(K)(V);c$72,O,T;E	T,T;C(K)(T),T;C	·_consts+192(SB),V;C	T,(K)(V);c$24,O,T;E	T,T;C(K)(T),T;C	·_consts+200(SB),V;C	T,(K)(V);c$16,O,T;E	T,T;C(K)(T),T;C	·_consts+208(SB),V;C	T,(K)(V);c$8,O,O;E	O,O;A(K)(O),O;C	·_consts+216(SB),T;A	O,(K)(T);C$1263,I;U	a1;a0:C$1262,I;a1:C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn1991(SB)
C	m+0(FP),K
A	40(K),K;P	K,a3
L(M)
a2:C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a4;a3:
L(M)
a4:
L(M)

TEXT ·Fn21955(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C$9121716,H;C$734,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
C$9121716,H;C$735,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21980(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17305(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9121947,H;C$750,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn21981(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$4,H;z	a0;C	Y,I;U	a2;a0:C	32(G),H;E	F,F;A(H)(F),I;J$88,I,K;E	K,K;A(H)(K),K;AU$61440,K;z	a1;C	Y,I;U	a2;a1:A	Y,(H)(F);a2:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22001(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a3;AU$3,H;z	a2;C	32(G),I;J$128,F,K;E	K,K;A(I)(K),K;P	K,a0;C	Y,G;U	a4;a0:AS$0,H,a1;J$140,F,F;E	F,F;A(I)(F),F;P	F,a1;C	Y,G;U	a4;a1:C$1,G;U	a4;a2:C$1,G
A G,r0+16(FP)
L(M)
a3:C	Y,G;a4:
A G,r0+16(FP)
L(M)

TEXT ·Fn22039(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$296,F,F;C$64,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
C$9127607,H;C$81,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn22049(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$152,F,F;C$32,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
C$9127607,H;C$81,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn22063(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn22058(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),H
J$8,H,F;C G,8a;A F,16a;N ·gcasmFwdFn20064(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9120084,H;C$84,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn22073(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·Fn18030(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),H
J$8,H,F;C G,8a;A F,16a;N ·gcasmFwdFn20064(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9120041,H;C$61,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn2208(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$24,F,H;E	H,H;A	Y,(G)(H);J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C	Y,(G)(H);E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn22105(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$256,F;C$9120172,H;C$55,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22117(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$144,F;C$9119813,H;C$64,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22139(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·Fn19031(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C$9130260,H;C$875,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn22144(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$14934,K;C$14935,O;C$14936,T;C$14937,V;C$14938,X;C$14939,g;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn22138(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn22164(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$14955,K;C$14956,O;C$14957,T;C$14958,V;C$14959,X;C$14960,g;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn22138(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn22185(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$14971,K;C$14972,O;C$14973,T;C$14974,V;C$14975,X;C$14976,g;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn22138(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn22189(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$140,F,K;E	K,K;A(I)(K),I;A	I,52a;J$16,I,F;C$64,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;A	52a,I;J$80,I,F;C$64,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F
A	l0+8(FP),H
J$136,H,H;E	H,H;A	Y,(F)(H);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22219(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$1,F;U	a2;a0:C	32(G),H;J$40,F,F;E	F,F;A(H)(F),F;P	F,a1;C$1,F;U	a2;a1:E	F,F;A(H)(F),F;R$1,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2222(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn2210(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a2;C	32(H),F;J$8,G,H;E	H,H;W(F)(H),H
A	l0+8(FP),I
C	I,K;AY$2,H,a0;J$16,G,H;E	H,H;A(F)(H),H;J$12,G,O;E	O,O;A(F)(O),O;AF	I,O,I;J	I<<2,H,I;E	I,I;A(F)(I),I;AQ$1,I;s	a7;C	Y,H;U	a6;a0:J$20,G,H;E	H,H;E(F)(H),H;AE	K,H;As	a1;J$16,G,H;E	H,H;A(F)(H),H;J	I<<4,H,H;J$8,H,I;E	I,I;W(F)(I),I;P	I,a6;a1:C	Y,G;U	a3;a2:C	Y,G
A G,r0+16(FP)
L(M)
a3:Q	G,a4;E	G,H;A(F)(H),F;U	a5;a4:C	Y,F;a5:R$0,F;C$8862912,H;n	NE,F,H,G
A G,r0+16(FP)
L(M)
a6:C	H,G;U	a3;a7:J	H,I,I;J$16,I,O;E	O,O;C(F)(O),O;AE	O,K;s	a8;J$24,I,O;E	O,O;A(F)(O),O;Q	O,a9;a8:J$12,I,I;E	I,I;A(F)(I),I;AQ$1,I;s	a7;C	Y,H;U	a6;a9:C	I,G;U	a3

TEXT ·Fn22220(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l
L(M)

TEXT ·Fn22224(SB),$16-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	32(G),I;J$20,F,K;E	K,K;A(I)(K),K;E	H,H;A	K,(I)(H);J$28,F,F;E	F,F;A(I)(F),F;R	F,O;n	HI,F,O,G
A G,r0+40(FP)
L(M)

TEXT ·Fn22239(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),K;J$16,F,O;E	O,O;W(K)(O),O;AS$0,O,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
J$340,F,O;E	O,O;A(K)(O),F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17992(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a3;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn22248(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$16,F,F;E	F,F;W(H)(F),F;AY$1,F,a0;C$24507600,G;U	a1;a0:C$24507632,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn22261(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;R$32768,F;s	a0;C$24507712,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn22328(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;R$32768,F;s	a0;C$24509616,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn22397(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),K;J$12,F,O;E	O,O;A(K)(O),F;P	F,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18463(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a3;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn22398(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),O;J$12,F,T;E	T,T;A(O)(T),F;P	F,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18464(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a3;a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn22423(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$580,F,F;E	F,F;A(H)(F),F;R$32768,F;s	a0;C$24511472,G;U	a1;a0:C$24511616,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn22459(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$16,F,F;E	F,F;W(H)(F),F;AY$1,F,a0;C$24515008,G;U	a1;a0:C$24515152,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn2247(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$1,F,F;q$255,F,F;R$59,F;AK	a0;C	32(G),H;C	·_consts+224(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22472(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;R$32768,F;s	a0;C$24515344,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn22534(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$164,F,I;E	I,I;A(H)(I),I;Q	I,a0
C	G,m+0(FP)
A	I,68a;J$8,F,I;E	I,I;A(H)(I),I;J$16,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17304(SB);A 24a,G;J$7,G,G;C$8,F;Q F,gcasmdivs88;AQ$1,F;z gcasmdivs88;Ak F,G,G;B gcasmdivd88;gcasmdivs88:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd88:A	68a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn18832(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn2254(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$224,O;C$80,T;C$9299340,V;C$9358969,X;C$1,g;C G,8a;S(F,H),16a;S(I,K),24a;C O,32a;S(T,V),40a;S(X,g),48a;N ·gcasmFwdFn2255(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn2256(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$304,O;C$8,T;C$9301876,V;C$9335473,X;C	Y,g;C G,8a;S(F,H),16a;S(I,K),24a;C O,32a;S(T,V),40a;S(X,g),48a;N ·gcasmFwdFn2255(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn2257(SB),$128-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$312,O;C$120,T;C$9248553,V;C$9440851,X;C	Y,g;C G,8a;S(F,H),16a;S(I,K),24a;C O,32a;S(T,V),40a;S(X,g),48a;N ·gcasmFwdFn2255(SB);A 56a,G
C	m+0(FP),d
A	40(d),d;Q	d,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn22586(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$4,F,T;E	T,T;A(O)(T),O;R$2,O;z	a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn22590(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a2;a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn22587(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),O;J$8,F,T;E	T,T;A(O)(T),T;J$12,F,V;E	V,V;A(O)(V),H;C	T,F;C$9133288,I;C$31,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18831(SB)
C	m+0(FP),G
A	40(G),O;P	O,a1
A	l0+8(FP),F
C$9133288,H;C$32,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn22600(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$36,F;C$9128357,H;C$59,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22615(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$4296,F;C$9129197,H;C$43,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$4296,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2262(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A	Y,(H)(I);J$4,F,I;E	I,I;C	Y,(H)(I);E	F,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0
L(M)
a0:C	32(H),G;C	48a,F;A	Y,(G)(F)
L(M)

TEXT ·Fn22634(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$264,F;C$9134741,H;C$44,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$264,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22674(SB),$128-20
D
C m+0(FP),G
A l0+8(FP),F
C$2,H;C$192,I;C$64,K;C	K,O;C$16,T;C$24532984,V;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;C T,40a;A V,48a;N ·gcasmFwdFn20472(SB);A 56a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn22676(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;A(I)(K),K;J$4,H,O;E	O,O;A(I)(O),O;E	O,T;w	T>>4,K,T;C$252645135,V;q	T,V,T;w	T<<4,O,O;w	O<<18,O,V;w	K,T,K;w	K<<18,K,T;C$-859045888,X;q	X,V,g;q	X,T,X;C$3435921408,d;q	d,V,V;AF	V>>18,g,V;w	V,O,O;q	d,T,T;AF	T>>18,X,T;w	T,K,K;E	O,T;w	T>>1,K,T;C$1431655765,V;q	V,T,T;w	T,K,K;w	T<<1,O,O;E	K,T;w	T>>8,O,T;C$16711935,X;q	T,X,T;w	O,T,O;w	T<<8,K,K;E	O,T;w	T>>1,K,T;q	V,T,T;w	T,K,K;w	T<<1,O,O;AG$4,K,$28,T;q$251658240,T,T;q$65280,O,V;AF	T,V,T;An$16,O,$8,V;AF	T,V,T;AG$16,O,$8,O;J$128,F,V;AF	T,O,O;C	Y,G;U	a1;a0:q$268435455,O,O;J$1,G,G;J$8,V,V;a1:A	G,T;q$31,T,T;C$1,X;Af	T,X,T;C$33027,g;AU	g,T;z	a2;C$1,T;U	a3;a2:C$2,T;a3:E	O,g;A	T,T;q$31,T,T;Aa	T,g,g;AG$7,g,$2,d;AG$8,g,$24,f;q$60,f,f;AF	d,f,d;AH	·_consts+1896(SB),(f,j);J	d<<2,f,d;E	d,d;q$63,g,f;J	f<<2,j,f;E	f,f;AG$13,g,$19,j;q$252,j,j;C	·_consts+1912(SB),k;J	j,k,j;E	j,j;A(I)(d),d;A(I)(f),f;A(I)(j),j;z	a4;C$27,k;U	a5;a4:C$26,k;a5:A	g,r;A	k,k;q$31,k,k;Af	k,O,O;A	O,O;AF	r,O,O;AG$21,g,$4,g;AG$22,O,$10,r;q$48,r,r;AF	g,r,g;AH	·_consts+1920(SB),(r,v);J	g<<2,r,g;E	g,g;A(I)(g),g;AF	d,f,d;AF	d,j,d;AF	d,g,g;q$268435455,K,d;Aa	T,d,T;AG$6,T,$2,d;AG$7,T,$25,f;q$60,f,f;AF	d,f,d;J	d<<2,v,d;E	d,d;A(I)(d),d;q$63,T,f;AH	·_consts+1936(SB),(j,r);J	f<<2,j,f;E	f,f;A(I)(f),f;AG$13,T,$4,j;AG$14,T,$18,v;q$48,v,v;AF	j,v,j;J	j<<2,r,j;E	j,j;A(I)(j),j;A	T,r;Af	k,K,K;A	K,K;AF	r,K,K;AG$20,K,$12,k;q$224,k,k;AG$20,T,$1,r;AG$21,T,$11,T;q$6,T,T;AF	r,T,T;AF	T<<2,k,T;C	·_consts+1952(SB),k;J	T,k,T;E	T,T;A(I)(T),T;AF	d,f,d;AF	d,j,d;AF	d,T,T;E	V,d;Af$16,g,f;q$65535,T,j;J$4,V,k;E	k,k;q$67043328,g,r;E	T,T;AF	T>>16,r,T;EXTRW$26,g,T,T;Ah$30,f,g;AF	j<<2,g,g;A	g,(I)(d);A	T,(I)(k);R$15,G;s	a0;J$8,H,K;E	K,K;C(I)(K),K;J$256,F,O;E	O,O;C	K,(I)(O);J$16,H,H;E	H,H;C(I)(H),H;J$384,F,F;E	F,F;C	H,(I)(F);C	X,G
A G,r0+24(FP)
L(M)

TEXT ·Fn22680(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$344,F;C$9134575,H;C$42,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$344,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22699(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$392,F;C$9135405,H;C$52,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$392,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22700(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20534(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn22701(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22702(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20537(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn22701(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22724(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$392,F;C$9135004,H;C$45,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$392,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22725(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20534(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20531(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22726(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20537(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn20531(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22732(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a1
C	G,m+0(FP)
C$680,H;C$9134790,I;C$82,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18843(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22733(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20534(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn22734(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22735(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn20537(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;P	X,a1;P	G,a0;C	Y,G;U	a2;a0:C	V,G
A	l0+8(FP),F
A	l5+28(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn22734(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn22750(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$256,F;C$9132774,H;C$41,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$256,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22772(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$92,F;C$9120219,H;C$24,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$92,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22790(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$168,F;C$9119723,H;C$24,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18826(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;P	G,a0;C	Y,G;U	a1;a0:A	G,68a;C	G,F
A	l0+8(FP),H
C$168,I;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22794(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$40,F;C$9135620,H;C$110,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn18827(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2;Q	G,a0;C	32(K),F;E	G,H
A	l0+8(FP),I
A	I,(F)(H);U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2290(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$44,F,I;E	I,I;W(H)(I),I;AY$0,I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$16,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a1:C$8761856,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2291(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$44,F,I;E	I,I;W(H)(I),I;AY$0,I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$36,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a1:C$28,G
A G,r0+16(FP)
L(M)

TEXT ·Fn22916(SB),$48-24
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),I;J$17,F,K;E	K,K;W(I)(K),K;C$144,O;AU	O,K;z	a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,l1+16(FP)
C G,8a;A F,16a;N ·gcasmFwdFn22918(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),I
A	l0+8(FP),F
C	l1+16(FP),H
a0:J$16,F,G;E	G,G;C$4,K;AC	K,(I)(G);E	F,G;C	H,(I)(G)
L(M)
a1:
L(M)

TEXT ·Fn22996(SB),$96-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),T;J$20,F,V;E	V,V;C$1,K;A	K,(T)(V);E	F,V;A(T)(V),F;C$8812240,H;C	Y,I;C$-1,O;C G,8a;S(F,H),16a;C I,24a;S(K,O),32a;N ·gcasmFwdFn22917(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0
L(M)
a0:
L(M)

TEXT ·Fn22998(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;J$17,F,I;E	I,I;W(H)(I),I;C$144,K;AU	K,I;z	a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn22918(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;C$1,F;AC	F,(H)(G)
L(M)

TEXT ·Fn23011(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;J$16,K,O;E	O,O;AC(I)(O),O;AY$31,O,a1
C	G,m+0(FP)
C$24,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn23012(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:J$8,K,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn23015(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$120,F,I;E	I,I;A(H)(I),I;P	I,a1;C	Y,F;U	a2;a1:J$144,F,F;E	F,F;y(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn23069(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$16,F,I;E	I,I;A(H)(I),I;P	I,a1;C	Y,F;U	a2;a1:E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn23100(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;R	H,K;n	GT,H,K,F;Q	F,a0;C	32(G),T;U	a3;a0:C	Y,G;a1:c	K,H,F;R$0,G;n	NE,G,F,G
A G,r0+32(FP)
L(M)
a2:c$1,F,F;J$1,I,I;J$1,O,O;a3:E	I,V;W(T)(V),V;E	O,X;W(T)(X),X;R	V,X;s	a4;R$1,F;s	a2;C	Y,G;U	a1;a4:c	X,V,G;U	a1

TEXT ·Fn23140(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$36,F,K;E	K,K;A(I)(K),K;E	K,K;A(I)(K),K;J$12,K,K;E	K,K;A(I)(K),F;A	F,68a;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn14285(SB);A 24a,G;Q	G,a0
C	m+0(FP),G
A	68a,F;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn14286(SB);A 24a,G;a0:
L(M)

TEXT ·Fn23144(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,O;A	O,80(G);E	O,T;A	I,(K)(T);C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn14064(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+24(FP)
L(M)

TEXT ·Fn23158(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;E	F,F;C(I)(F),K;AE	K,H;Ac	a0;C	H,(I)(F);C	Y,G;U	a1;a0:C$11,G;a1:
A G,r0+24(FP)
L(M)

TEXT ·Fn23202(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$4,H,F;E	F,F;W(G)(F),F;C	F,K;Z	F,F;AY$31,F,a0;E	I,F;E	K,H;C	H,(G)(F);C$1,F;U	a8;a0:J$5,H,O;E	O,O;Z(G)(O),O;AY$31,O,a1;E	I,H;q$255,O,K;q$127,F,F;AF	F<<7,K,F;C	F,(G)(H);C$2,F;U	a8;a1:J$6,H,F;E	F,F;Z(G)(F),F;q$127,F,T;AF	K<<14,T,K;C$2080895,T;q	T,K,K;AY$31,F,a2;E	I,F;An$7,O,$8,H;q$16256,H,H;AF	K,H,H;E	H,H;C	H,(G)(F);C$3,F;U	a8;a2:q$255,O,F;J$7,H,O;E	O,O;Z(G)(O),O;q$127,O,V;AF	F<<14,V,F;q	T,F,F;AY$31,O,a3;E	I,H;AF	K<<7,F,F;E	F,F;C	F,(G)(H);C$4,F;U	a8;a3:J$8,H,O;E	O,O;W(G)(O),O;C	O,V;AF	K<<14,V,V;Z	O,O;AY$31,O,a4;E	I,H;AF	F<<7,V,F;E	F,F;AG$18,K,$14,K;AF	K<<32,F,F;C	F,(G)(H);C$5,F;U	a8;a4:J$9,H,X;E	X,X;Z(G)(X),X;AF	K<<7,F,K;q$255,X,g;AF	F<<14,g,F;AY$31,X,a5;E	I,H;Af$7,V,O;C$266354560,T;q	T,O,O;AF	O,F,F;E	F,F;AG$18,K,$14,K;AF	K<<32,F,F;C	F,(G)(H);C$6,F;U	a8;a5:J$10,H,X;E	X,X;Z(G)(X),X;q$255,X,g;AF	V<<14,g,V;AY$31,X,a6;E	I,H;C$-266354561,O;q	O,V,O;Af$7,F,F;C$266354560,T;q	T,F,F;AF	O,F,F;E	F,F;AG$11,K,$21,K;AF	K<<32,F,F;C	F,(G)(H);C$7,F;U	a8;a6:J$11,H,X;E	X,X;Z(G)(X),X;q	T,V,T;q$255,X,V;AF	F<<14,V,F;AY$31,X,a7;E	I,H;C$-266354561,O;q	O,F,F;AF	T<<7,F,F;E	F,F;AG$4,K,$28,K;AF	K<<32,F,F;C	F,(G)(H);C$8,F;U	a8;a7:J$12,H,H;E	H,H;W(G)(H),H;E	I,V;Af$8,F,F;C$532709120,X;q	X,F,F;AF	T<<15,H,H;AF	F,H,F;AG$3,O,$4,H;AF	K<<4,H,H;E	F,F;E	H,H;AF	H<<32,F,F;C	F,(G)(V);C$9,F;a8:J$16,I,H;E	H,H;AC	Y,(G)(H);J$8,I,H;E	H,H;C	Y,(G)(H);J$4,F,F;J$18,I,H;E	H,H;AC	F,(G)(H)
L(M)

TEXT ·Fn2322(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Ah$16,F,H;w	H,F,H;C$4278255360,I;q	I,H,H;Ah$8,F,F;w	H>>8,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn23244(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$17,F,I;E	I,I;W(H)(I),I;C$144,K;AU	K,I;z	a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn22918(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),H
A	l0+8(FP),F
a0:J$16,F,G;E	G,G;C$4,F;AC	F,(H)(G)
L(M)
a1:
L(M)

TEXT ·Fn23254(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;A(G)(H),H;J$212,H,H;E	H,H;A(G)(H),I;J$4,F,K;E	K,K;A	I,(G)(K);A	F,(G)(H)
L(M)

TEXT ·Fn2341(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;Q	H,a0;J$20,H,H;U	a3;a0:C$128,G;a1:C	·_consts+232(SB),H;C	G,(F)(H);C	Y,G
A G,r0+32(FP)
L(M)
a2:C	I,H;a3:J$1,H,I;E	H,K;Z(F)(K),K;q$255,K,O;R$32,O;s	a4;C	I,H;U	a3;a4:c$14,K,T;AQ$6,T;AK	a2;R$43,O;s	a5;C$1,G;U	a6;a5:R$45,O;s	a7;C	Y,G;a6:E	I,O;Z(F)(O),K;U	a8;a7:C$1,G;C	H,I;a8:c$48,K,H;R$9,H;AK	a9;J$1,I,I;C	Y,K;U	ac;a9:C	Y,H;aa:C	Y,I;c	H,I,K;R$0,G;n	NE,K,H,H;A	H,G;U	a1;ab:J$1,I,I;C	K,O;C	H,K;C	O,H;ac:J	K,K,K;J	K<<2,K,K;c	H,K,H;E	I,K;Z(F)(K),K;c$48,K,K;R$10,K;Ag	ab;U	aa

TEXT ·Fn23431(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;Q	H,a0
A	H,l1+12(FP)
J$56,H,O;E	O,O;A	I,(K)(O);C G,8a;S(F,H),16a;N ·gcasmFwdFn23432(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1
A	l1+12(FP),G
A G,r0+24(FP)
L(M)
a0:E	F,O;A(K)(O),F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn23325(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn23683(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$24,F,F;E	F,F;A(G)(F),F;J$8,F,F;E	F,F;C(G)(F),I;Aw	I,a0;J$24,H,H;E	H,H;A(G)(H),H;E	H,H;A(G)(H),H;c	H,I,H;C	H,(G)(F);a0:
L(M)

TEXT ·Fn23690(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;W(I)(K),K;R$169,K;s	a0;J$2,H,H;E	H,H;W(I)(H),K;J$24,F,F;E	F,F;W(I)(F),F;J	F,K,F;Z	F,(I)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2370(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn2410(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn23708(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;W(I)(K),K;R$172,K;z	a0;C	Y,G;U	a2;a0:J$6,H,H;E	H,H;W(I)(H),H;AS$4,H,a1;C	Y,G;U	a2;a1:J$20,F,F;E	F,F;AC	Y,(I)(F);C$2,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn23735(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$7,H,H;E	H,H;W(I)(H),H;AS$5,H,a0;J$20,F,F;E	F,F;AC	Y,(I)(F);C$2,G;U	a1;a0:C$1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn23855(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$6,H,K;E	K,K;y(I)(K),I;C$1056,K;AU	K,I;z	a0;C$1,G;U	a1;a0:
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn23699(SB)
C	m+0(FP),I
A	40(I),I;P	I,a2;C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn23972(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	I,I;A(K)(I),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn23002(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G
A	l0+8(FP),F
E	F,F;A(G)(F),F;J$19,F,H;E	H,H;C$73,I;Z	I,(G)(H);J$16,F,F;E	F,F;y(G)(F),H;AF$2048,H,H;AC	H,(G)(F)
L(M)

TEXT ·Fn24036(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;C	I,64a;A(H)(I),I;J$160,I,I;E	I,I;J$8,F,K;A	K,(H)(I);C G,8a;A F,16a;N ·gcasmFwdFn24012(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;C	64a,H;A(F)(H),H;J$160,H,H;E	H,H;A	Y,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn24037(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn24038(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H;J$120,H,H;E	H,H;A	Y,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn24042(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn24012(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	32(H),F
A	l0+8(FP),H
J$32,H,H;E	H,H
A	l1+12(FP),I
J$1,I,I;A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24158(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
Z(G),l;AY$0,H,a0;C	32(G),H;E	F,F;A(H)(F),I;J$1,I,I;A	I,(H)(F);a0:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn24244(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,I;E	I,I;Z	Y,(H)(I);J$72,F,I;E	I,I;A(H)(I),F;A	Y,(H)(I);C G,8a;A F,16a;N ·gcasmFwdFn23062(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24272(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;C	Y,(G)(H);J$8,F,H;E	H,H;A	Y,(G)(H);J$12,F,H;E	H,H;C$640,I;A	I,(G)(H);J$4,F,F;E	F,F;C$16384,H;A	H,(G)(F)
L(M)

TEXT ·Fn24279(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;P	F,a0;C$1,G
A G,r0+16(FP)
L(M)
a0:J$8,F,I;E	I,I;A(H)(I),I;J$12,F,F;E	F,F;A(H)(F),F;R	I,F;u	LS,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24312(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),V;Q	F,a1;E	F,X;A(V)(X),X;J$32,X,X;E	X,X;A(V)(X),V;AH	56(G),(X,g);AE	g,V;AP	a3;J	V<<4,X,V;AH(V),(V,AB);C	Ty15(SB),X;AE	X,V;s	a2
C	G,m+0(FP)
C(AB),V;C	O,T;C	Y,O;N(V)
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:E	O,F;A	Y,(V)(F);C$55,G
A G,r0+32(FP)
L(M)
a2:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn2433(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn2713(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn24373(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),I;U	a2;a0:
L(M)
a1:C	32(G),I;a2:J$28,F,K;E	K,K;A(I)(K),K;C	·_consts+1960(SB),O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a5;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a4;A	K,36a;C(AB),H;N(H)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	36a,F;P	F,a1;U	a0;a3:
L(M)
a4:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn24376(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;A	80(G),I;c$32,I,K;A	K,80(G);E	K,O;Z	Y,(H)(O);E	F,T;W(H)(T),T;Q	T,a0;J$1,F,F;C	Y,V;C	Y,X;C	Y,g;U	a3;a0:C	Y,F;a1:A	I,80(G);R$0,F;u	GT,G
A G,r0+16(FP)
L(M)
a2:J$1,F,F;C	T,d;C	g,T;C	d,g;a3:c$48,T,d;q$255,d,d;R$9,d;AK	a5;AU$255,g;u	EQ,d;R$0,X;u	NE,f;AU	f,d;s	a9;An$1,g,$8,g;J	g<<2,g,g;q$255,T,T;J	T,g,T;c$48,T,T;R$255,T;AK	a8;E	K,g;Z	T,(H)(g);Q	X,a4;C$1,X;U	a6;a4:R$3,V;Ac	a7;J$1,V,V;C$1,X;U	a6;a5:q$255,T,T;R$46,T;s	ae;Q	X,ad;R$4,V;z	ac;J$1,K,T;E	T,T;Z	Y,(H)(T);J$1,K,K;C	Y,X;C	Y,T;a6:E	F,g;W(H)(g),g;P	g,a2;U	aa;a7:C	Y,F;U	a1;a8:C	Y,F;U	a1;a9:C	Y,F;U	a1;aa:R$4,V;BA	ab;C	Y,F;U	a1;ab:c$4,I,K;A(H)(O),O;E	K,K;A	O,(H)(K);C$1,F;U	a1;ac:C	Y,F;U	a1;ad:C	Y,F;U	a1;ae:C	Y,F;U	a1

TEXT ·Fn24408(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$20,F,F;E	F,F;A(H)(F),F;J$340,F,H;R$0,F;n	NE,H,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24439(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn24438(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),I;C	·_consts+1960(SB),K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),F;AE	F,I;s	a2;C(AB),H
A	l0+8(FP),F
N(H)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn24488(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$288,F,H;E	H,H;A(G)(H),H;Q	H,a0;E	H,H;Z	Y,(G)(H);a0:J$2164,F,F;E	F,F;A(G)(F),H;q$-17,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn24493(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$15,F;AK	a0;C	32(G),H;C	·_consts+1976(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$9335841,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24505(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;R	K,H;AP	a0;E	F,F;A(I)(F),F;J	H<<2,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24510(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
P	H,a0;C	Y,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn24509(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
A G,r0+16(FP)
L(M)
a0:
A	F,l0+8(FP)
A	H,l1+12(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn24509(SB);A 32a,G
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn24514(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$8,F,F;R$24,F;AK	a0;C	32(G),H;C	·_consts+1984(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$9844351,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24528(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;q$15,H,I;C	·_consts+1992(SB),K;J	K,I,I;E	I,I;W(G)(I),I;J$1,F,K;E	K,K;Z	I,(G)(K);E	H,H;C	·_consts+1992(SB),I;J	H>>4,I,H;E	H,H;W(G)(H),H;E	F,F;Z	H,(G)(F)
L(M)

TEXT ·Fn24539(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R	H,K;s	a1;Q	H,a0;C	32(G),K;U	a4;a0:C	Y,G;U	a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:P	G,a1;C$1,G
A G,r0+24(FP)
L(M)
a3:c$1,H,H;J$1,F,F;J$1,I,I;a4:E	F,O;W(K)(O),O;E	I,T;W(K)(T),T;R	O,T;s	a5;R$1,H;s	a3;C	Y,G;U	a2;a5:c	T,O,G;U	a2

TEXT ·Fn24542(SB),$48-12
D
C m+0(FP),G
C	32(G),I;C	·_consts+2000(SB),K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty10(SB),F;AE	F,I;s	a2
C	G,m+0(FP)
C(AB),I;C$1,F;C$24,H;N(I)
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F;J$8,G,H;E	H,H;A	Y,(F)(H);J$12,G,H;E	H,H;A	Y,(F)(H);E	G,H;C	Y,(F)(H);a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn24564(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	·_consts+2008(SB),K;J	H,K,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C G,8a;A F,16a;N ·gcasmFwdFn25769(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	·_consts+2008(SB),F
A	l1+12(FP),H
J	H,F,F;E	F,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn24569(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$2105,F,F;E	F,F;W(H)(F),F;R$4,F;C$4,F;n	EQ,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2463(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$4,F;A	F,(I)(G);E	H,G;C$495,F;C	F,(I)(G)
L(M)

TEXT ·Fn24680(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	K,64a;C	Y,H;C$368,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),K
J$72,K,O;E	O,O;C	64a,T;C	Y,(T)(O);J$360,K,O;E	O,O;C$1,V;A	V,(T)(O);J$80,K,K;E	K,K;C	Y,(T)(K)
L(M)

TEXT ·Fn24712(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;J$8,H,H;E	H,H;A(F)(H),H;J$32,H,I;E	I,I;C	Y,(F)(I);J$24,H,I;E	I,I;C$-1,K;C	K,(F)(I);J$44,H,I;J$60,H,K;E	K,K;A	Y,(F)(K);J$52,H,K;E	K,K;C	Y,(F)(K);E	I,I;C	Y,(F)(I);J$68,H,I;E	I,I;C$1024,K;A	K,(F)(I);J$72,H,I;E	I,I;C$2,K;A	K,(F)(I);J$64,H,H;E	H,H;C$1,I;A	I,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24720(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;J$8,H,H;E	H,H;A(F)(H),H;J$16,H,H;E	H,H;A(F)(H),H;P	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$360,H,H;E	H,H;A(F)(H),F;C$268435457,H;R	H,F;u	EQ,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24729(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);c$4,K,K;E	K,K;A	H,(I)(K);C G,8a;S(F,H),16a;N ·gcasmFwdFn24728(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn24732(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$96,F,F;C G,8a;A F,16a;N ·gcasmFwdFn25153(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),I;C	·_consts+1960(SB),K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),F;AE	F,I;s	a2;C(AB),H
A	l0+8(FP),F
N(H)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn24745(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$20,F,H;E	H,H;A(G)(H),H;Q	H,a0;J$4,F,F;E	F,F;A(G)(F),F;AQ$1,F;z	a0;AG$6,F,$26,I;J$52,H,K;E	K,K;A(G)(K),K;R	I,K;As	a0;J$48,H,K;E	K,K;A(G)(K),K;J	I<<3,K,K;E	K,K;C(G)(K),O;J$56,H,H;E	H,H;E	F,F;C$1,T;Af	F,T,F;AF	F,O,F;C	F,(G)(K);A(G)(H),F;R	I,F;As	a0;A	I,(G)(H);a0:
L(M)

TEXT ·Fn24772(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),I;J$20,F,K;E	K,K;A(I)(K),K;Q	K,a0;J$280,K,K;E	K,K;A(I)(K),I;Q	I,a0
C	G,m+0(FP)
C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn24785(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn24789(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$12,F,H;E	H,H;C$131072,I;A	I,(G)(H);J$8,F,H;E	H,H;A	Y,(G)(H);E	F,H;C	Y,(G)(H);J$16,F,H;E	H,H;A	Y,(G)(H);J$20,F,F;E	F,F;W(G)(F),H;q$254,H,H;Z	H,(G)(F)
L(M)

TEXT ·Fn24809(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$1232,F,H;E	H,H;C	Y,(G)(H);J$1128,F,H;E	H,H;C	Y,(G)(H);J$1564,F,F;E	F,F;W(G)(F),H;C$249,I;q	I,H,H;Z	H,(G)(F)
L(M)

TEXT ·Fn24810(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	H,a0;C	32(G),G;J$1584,F,H;E	H,H;C	Y,(G)(H);J$1560,F,H;E	H,H;A	Y,(G)(H);J$1592,F,F;E	F,F;C	Y,(G)(F);a0:
L(M)

TEXT ·Fn24813(SB),$160-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a6;C	32(G),I;J$1240,F,K;E	K,K;C(I)(K),O;J$1328,F,T;E	T,T;E	H,H;J	O,H,O;C	O,(I)(K);A	80(G),K;c$16,K,O;A	O,80(G);W(I)(T),T;AY$0,T,a5;J$1272,F,T;E	T,T;C(I)(T),I;Aw	I,a5
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,80a;A	K,76a;A	O,72a;C	T,136a;C	O,F;C G,8a;A F,16a;N ·gcasmFwdFn25425(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
J$1312,I,K;E	K,K;C(H)(K),K;A	72a,F;E	F,O;C	O,128a;C(H)(O),T;AE	K,T;s	a0;J$1320,I,K;E	K,K;A(H)(K),K;A	76a,T;c$8,T,V;E	V,V;A(H)(V),V;R	K,V;z	a4;a0:J$1312,I,H;A	H,68a;C G,8a;S(F,H),16a;N ·gcasmFwdFn25427(SB);C 24a,G
C	m+0(FP),I
C	32(I),K;AS$63,G,a1;C	I,G
A	l0+8(FP),I
A	76a,T;C	K,H;U	a4;a1:
A	l0+8(FP),H
J$1304,H,O;E	O,O;C(K)(O),T;J	G,T,G;J$1288,H,T;E	T,T;C(K)(T),F;AE	G,F;Aq	a2;C	I,G;C	H,I;A	76a,T;C	K,H;U	a4;a2:C	K,144a;C	O,120a;C	G,112a;C	F,104a;A	76a,I;c$8,I,I;E	I,I;C(K)(I),I;J$1320,H,H;E	H,H;C	I,(K)(H);C	128a,H;C(K)(H),H;A	68a,I;E	I,I;C	H,(K)(I);Aw F,gcasmdivs388;BC$1,F;z gcasmdivs388;BF F,G,G;B gcasmdivd388;gcasmdivs388:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd388:C	G,96a;C	112a,H;C	104a,I;MSUB	G,H,I,H;C	120a,I;C	144a,K;C	H,(K)(I);C	136a,H;C(K)(H),H;C	H,88a;C	G,F;C$9223372036854775807,G;Aw F,gcasmdivs440;BC$1,F;z gcasmdivs440;BF F,G,G;B gcasmdivd440;gcasmdivs440:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd440:C	88a,H;C	96a,I;Av	I,H,I
A	l0+8(FP),K
J$1296,K,O;E	O,O;C	144a,T;C(T)(O),V;AE	H,G;C$9223372036854775807,H;n	LT,H,I,H;J	H,V,I;AE$0,V;u	LT,V;AE	I,H;u	GT,H;w	H,V,H;Q	H,a3;Ay$63,I,G;w$-9223372036854775808,G,I;a3:J$1280,K,G;E	G,G;C(T)(G),G;AE	G,I;n	LT,I,G,F;AE$0,G;n	EQ,I,F,G;C	G,(T)(O)
C	m+0(FP),G
C	K,I;A	76a,T;C	144a,H;a4:J$1296,I,F;E	F,F;C(H)(F),I;C	80a,K;AF$-9223372036854775808,K,O;c	K,I,K;AE	O,I;C$-9223372036854775808,I;n	LE,I,K,I;C	I,(H)(F);C	T,K;a5:A	K,80(G);a6:
L(M)

TEXT ·Fn24814(SB),$160-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a6;C	32(G),I;J$1136,F,K;E	K,K;C(I)(K),O;J$1224,F,T;E	T,T;E	H,H;J	O,H,O;C	O,(I)(K);A	80(G),K;c$16,K,O;A	O,80(G);W(I)(T),T;AY$0,T,a5;J$1168,F,T;E	T,T;C(I)(T),I;Aw	I,a5
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,80a;A	K,76a;A	O,72a;C	T,136a;C	O,F;C G,8a;A F,16a;N ·gcasmFwdFn25425(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
J$1208,I,K;E	K,K;C(H)(K),K;A	72a,F;E	F,O;C	O,128a;C(H)(O),T;AE	K,T;s	a0;J$1216,I,K;E	K,K;A(H)(K),K;A	76a,T;c$8,T,V;E	V,V;A(H)(V),V;R	K,V;z	a4;a0:J$1208,I,H;A	H,68a;C G,8a;S(F,H),16a;N ·gcasmFwdFn25427(SB);C 24a,G
C	m+0(FP),I
C	32(I),K;AS$63,G,a1;C	I,G
A	l0+8(FP),I
A	76a,T;C	K,H;U	a4;a1:
A	l0+8(FP),H
J$1200,H,O;E	O,O;C(K)(O),T;J	G,T,G;J$1184,H,T;E	T,T;C(K)(T),F;AE	G,F;Aq	a2;C	I,G;C	H,I;A	76a,T;C	K,H;U	a4;a2:C	K,144a;C	O,120a;C	G,112a;C	F,104a;A	76a,I;c$8,I,I;E	I,I;C(K)(I),I;J$1216,H,H;E	H,H;C	I,(K)(H);C	128a,H;C(K)(H),H;A	68a,I;E	I,I;C	H,(K)(I);Aw F,gcasmdivs388;BC$1,F;z gcasmdivs388;BF F,G,G;B gcasmdivd388;gcasmdivs388:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd388:C	G,96a;C	112a,H;C	104a,I;MSUB	G,H,I,H;C	120a,I;C	144a,K;C	H,(K)(I);C	136a,H;C(K)(H),H;C	H,88a;C	G,F;C$9223372036854775807,G;Aw F,gcasmdivs440;BC$1,F;z gcasmdivs440;BF F,G,G;B gcasmdivd440;gcasmdivs440:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd440:C	88a,H;C	96a,I;Av	I,H,I
A	l0+8(FP),K
J$1192,K,O;E	O,O;C	144a,T;C(T)(O),V;AE	H,G;C$9223372036854775807,H;n	LT,H,I,H;J	H,V,I;AE$0,V;u	LT,V;AE	I,H;u	GT,H;w	H,V,H;Q	H,a3;Ay$63,I,G;w$-9223372036854775808,G,I;a3:J$1176,K,G;E	G,G;C(T)(G),G;AE	G,I;n	LT,I,G,F;AE$0,G;n	EQ,I,F,G;C	G,(T)(O)
C	m+0(FP),G
C	K,I;A	76a,T;C	144a,H;a4:J$1192,I,F;E	F,F;C(H)(F),I;C	80a,K;AF$-9223372036854775808,K,O;c	K,I,K;AE	O,I;C$-9223372036854775808,I;n	LE,I,K,I;C	I,(H)(F);C	T,K;a5:A	K,80(G);a6:
L(M)

TEXT ·Fn24835(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;J$16,F,V;E	V,V;A(T)(V),V;J$216,V,V;E	V,V;A(T)(V),V;J$8,H,X;E	X,X;A(T)(X),T;R$0,T;C$2,T;C$1,X;n	NE,T,X,K;C	I,H;C	V,I;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn24996(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn24838(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$80,F,I;E	I,I;W(H)(I),H;AS$0,H,a2
C	G,m+0(FP)
A	F,l0+8(FP)
J$32,F,F;C G,8a;A F,16a;N ·gcasmFwdFn25153(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$48,H,F;C G,8a;A F,16a;N ·gcasmFwdFn25153(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a1;a0:
L(M)
a1:
A	l0+8(FP),F
C	Y,H;C$88,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);a2:
L(M)

TEXT ·Fn24839(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;Q	I,a0;C	Y,F;U	a1;a0:J$52,F,I;E	I,I;A(H)(I),I;J$68,F,F;E	F,F;A(H)(F),F;R	I,F;u	LO,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2484(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);c$1,K,O;E	O,O;Z	H,(I)(O);c$1,K,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:A	68a,G;A	G,80(I)
L(M)

TEXT ·Fn24859(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746198,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	I,G
A	l1+12(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·Fn24835(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24884(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,H,H;E	H,H;A(I)(H),H;J$28,H,H;E	H,H;A(I)(H),H;Q	H,a0;C$1,F;U	a1;a0:J$12,F,H;E	H,H;y(I)(H),H;J$14,F,F;E	F,F;y(I)(F),F;q	F,H,F;q$32,F,F;AG$5,F,$27,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24903(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746239,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	I,G
A	l1+12(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·Fn24835(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24910(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746239,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	Y,K;C	I,G;C$9511338,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn24833(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24917(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$8398516,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn24524(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a1;A	G,68a;C	G,F;C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn25153(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;A	68a,H;J$16,H,F;C G,8a;A F,16a;N ·gcasmFwdFn25153(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn24918(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),O;A	O,68a;C$1,I;C	H,K;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn24405(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a1;Q	G,a0;A	68a,F;Q	F,a0;C	32(O),H;J$440,F,F;E	F,F;A(H)(F),I;AF$4,I,I;A	I,(H)(F);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24939(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746280,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	I,G
A	l1+12(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·Fn24835(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24946(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746280,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	Y,K;C	I,G;C$9511338,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn24833(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24959(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;C(H)(I),I;AE$0,I;Ac	a0;J$72,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$1,F;a1:q$1,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24967(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$1096,H,F;A	F,68a;C G,8a;A F,16a;N ·gcasmFwdFn25425(SB)
C	m+0(FP),G
C	32(G),H
A	l1+12(FP),I
J$1104,I,K;E	K,K;C(H)(K),K
A	l0+8(FP),F
J$48,F,O;E	O,O;C	K,(H)(O);A	68a,K;E	K,K;C(H)(K),K;J$40,F,O;E	O,O;C	K,(H)(O);C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn24966(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn24985(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);c$1,K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn24337(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(K);w$1,G,G
A G,r0+16(FP)
L(M)

TEXT ·Fn24997(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
w$1,K,T;R$0,O;C$2,V;n	NE,V,Y,X;n	EQ,V,Y,V;AF	K,X,K;AF	T,V,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn24996(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn25016(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$277,F,F;E	F,F;y(G)(F),I;C$65407,K;q	K,I,I;R$0,H;C$128,H;n	NE,H,Y,H;AF	H,I,H;AC	H,(G)(F)
L(M)

TEXT ·Fn25031(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a1;C	32(G),I;E	H,K;A(I)(K),K;J$12,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a5;J	I<<4,K,I;AH(I),(I,AB);C	Ty16(SB),K;AE	K,I;s	a4
C	G,m+0(FP)
A	H,l1+12(FP)
C(AB),I;N(I)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),I;C	·_consts+1960(SB),K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),F;AE	F,I;s	a2;C(AB),H
A	l1+12(FP),F
N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);a4:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn25038(SB),$48-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$208,F,K;E	K,K;A(I)(K),H;Q	H,a1;E	H,K;A(I)(K),K;J$20,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty17(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),I;N(I)
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
C G,r0+16(FP)
L(M)
a0:
C G,r0+16(FP)
L(M)
a1:C$-1,G
C G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25043(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,H,H;E	H,H;A(I)(H),H;J$32,H,K;E	K,K;C	Y,(I)(K);J$24,H,K;E	K,K;C$-1,O;C	O,(I)(K);J$1936,F,F;E	F,F;C(I)(F),F;J$16,H,H;E	H,H;C	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25060(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;R$32,H;C$520,H;C$616,I;n	EQ,H,I,H;J	H,F,F;J$72,F,H;E	H,H;A	Y,(G)(H);J$77,F,F;E	F,F;C$6,H;Z	H,(G)(F)
L(M)

TEXT ·Fn25083(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746156,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	I,G
A	l1+12(FP),I
C G,8a;S(F,H),16a;A I,24a;N ·Fn24835(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25085(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;J$8,H,H;E	H,H;A(F)(H),H;J$48,H,I;E	I,I;C$2,K;A	K,(F)(I);J$16,H,I;J$32,H,K;E	K,K;A	Y,(F)(K);J$24,H,K;E	K,K;C	Y,(F)(K);E	I,I;C	Y,(F)(I);J$40,H,I;E	I,I;C$16384,K;A	K,(F)(I);J$44,H,I;E	I,I;C$1,K;A	K,(F)(I);J$36,H,H;E	H,H;A	K,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25091(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;C$8746156,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25192(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;Q	G,a2
A	l0+8(FP),F
C	G,H;C	Y,K;C	I,G;C$9511338,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn24833(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C$2,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25107(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Q	F,a0;P	H,a1;a0:AF	H,F,F;R$0,F;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;R$0,G;u	EQ,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25111(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$101,F;AK	a0;C	32(G),H;C	·_consts+2016(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8646096,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25112(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$5,F;AK	a0;C	32(G),H;C	·_consts+2024(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8707889,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25113(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$32,F;AK	a0;C	32(G),H;C	·_consts+2032(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8707871,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25125(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;J$100,F,H;R$107,H;AK	a0;C	32(G),H;C	·_consts+2040(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$42,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25129(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn25124(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;C	32(I),H
A	l1+12(FP),K
E	K,K;W(H)(K),H;P	H,a1;P	G,a1;C	I,G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn24819(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn25160(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$12,F,H;E	H,H;A	Y,(G)(H);J$4,F,H;E	H,H;C$16240,I;A	I,(G)(H);E	F,H;A	Y,(G)(H);J$8,F,F;E	F,F;C$63,H;A	H,(G)(F)
L(M)

TEXT ·Fn25175(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;R	K,H;AP	a0;E	F,F;A(I)(F),F;J	H<<2,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25184(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$5,F,H;R$3,H;AK	a0;C	32(G),H;C	·_consts+2048(SB),I;J	F,I,F;c$5,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$3,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25194(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Q	F,a0;R$81,F;u	NE,I;U	a1;a0:C	Y,I;a1:P	I,a2;R$81,H;z	a2;Q	H,a2;C	H,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25214(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$2105,F,I;E	I,I;C$257,K;AC	K,(H)(I);J$2108,F,F;E	F,F;W(H)(F),K;C$243,O;q	O,K,K;Z	K,(H)(F);W(H)(I),F;R$4,F;C$4,F;n	EQ,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25232(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$1075,F,K;E	K,K;W(I)(K),K;AS$1,K,a0;C$1,G;U	a5;a0:J$1576,F,K;E	K,K;A(I)(K),K;J$1580,F,O;E	O,O;A(I)(O),H;R	K,H;s	a1;C$1,G;U	a5;a1:P	K,a2;C	Y,G;U	a5;a2:P	H,a3;C	Y,G;U	a5;a3:E	K,O;A(I)(O),O;E	H,T;A(I)(T),I;R	O,I;z	a4;C	Y,G;U	a5;a4:C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn24799(SB);A 24a,G;a5:
A G,r0+16(FP)
L(M)

TEXT ·Fn25238(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;R$7,I;s	a0;C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;E	K,O;A(I)(O),I;Q	I,a0
C	G,m+0(FP)
C	H,F;C	K,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25249(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:C	Y,G
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn25263(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$7,F;AK	a0;C	32(G),H;C	·_consts+2056(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$9335120,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25284(SB),$64-8
D
C m+0(FP),G
C	32(G),H;C	·_consts+2064(SB),I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn37923(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	·_consts+2064(SB),F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn25286(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$11,F;AK	a0;C	32(G),H;C	·_consts+2072(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8707908,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25307(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	·_consts+2080(SB),K;A(I)(K),K;J$64,K,K;E	K,K;A(I)(K),I;Q	I,a1;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty10(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),I;N(I)
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$4,G
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25310(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	·_consts+2080(SB),O;A(K)(O),O;J$36,O,O;E	O,O;A(K)(O),K;Q	K,a1;AH	56(G),(O,T);AE	T,K;AP	a3;J	K<<4,O,K;AH(K),(K,AB);C	Ty11(SB),O;AE	O,K;s	a2
C	G,m+0(FP)
C(AB),K;C$4,I;N(K)
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C$4,G
A G,r0+16(FP)
L(M)
a2:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25311(SB),$48-12
D
C m+0(FP),G
C	32(G),I;C	·_consts+2080(SB),K;A(I)(K),K;J$40,K,K;E	K,K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty18(SB),F;AE	F,I;s	a2
C	G,m+0(FP)
C(AB),F;N(F)
C	m+0(FP),F
A	40(F),F;Q	F,a1;C	Y,G
A G,r0+8(FP)
L(M)
a0:C	Y,G;a1:
A G,r0+8(FP)
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25328(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;J$4,F,F;E	F,F;A(I)(F),F;C$10,I;q	I,F,F;R$10,F;C$616,F;C$520,I;n	EQ,F,I,F;J	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25329(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),I;E	F,F;A(H)(F),F;J$4,F,F;E	F,F;A(H)(F),F;C$10,H;q	H,F,F;R$10,F;C$352,F;C$272,H;n	EQ,F,H,F;J	F,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25392(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$4,F,H;E	H,H;A(G)(H),I;Q	I,a0;E	F,F;A(G)(F),F;E	F,F;Z	Y,(G)(F);a0:A	Y,(G)(H)
L(M)

TEXT ·Fn25397(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),O;E	H,H;A	O,(I)(H);E	F,F;A(I)(F),G;A	Y,(I)(F);C	Y,(I)(K)
A G,r0+16(FP)
L(M)

TEXT ·Fn25398(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$4,F,I;E	I,I;A(G)(I),K;R	K,H;AK	a0;A	H,(G)(I);E	F,F;A(G)(F),F;J	H,F,F;E	F,F;Z	Y,(G)(F);a0:
L(M)

TEXT ·Fn25407(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;C	·_consts+2088(SB),K;A(I)(K),I;AH	56(H),(K,O);AE	O,I;AP	a3;J	I<<4,K,K;AH(K),(K,AB);C	Ty11(SB),F;AE	F,K;s	a2;C(AB),K
A	l0+8(FP),F
C	G,I;C	H,G;C	Y,H;N(K)
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)
a2:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25437(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;A(G)(H),H;J$16,F,I;E	I,I;A	H,(G)(I);J$12,F,I;E	I,I;A	H,(G)(I);J$8,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn25444(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$16,F,I;E	I,I;A(H)(I),I;J$12,F,F;E	F,F;A(H)(F),F;R	I,F;u	NE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25460(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;c$1,I,I;R$1,I;AK	a0;J$8,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25461(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$85,F,H;E	H,H;C	Y,(G)(H);J$80,F,H;E	H,H;C	Y,(G)(H);J$72,F,H;E	H,H;C	Y,(G)(H);J$64,F,H;E	H,H;C	Y,(G)(H);J$56,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn25464(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$16,F,I;E	I,I;C$16558,K;A	K,(G)(I);J$8,F,I;E	I,I;C	Y,(G)(I);J$4,F,I;E	I,I;A	H,(G)(I);E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn25476(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$24,F,K;E	K,K;A(I)(K),K;Q	K,a0;J$4,F,K;E	K,K;A(I)(K),K;J$16,F,O;E	O,O;C(I)(O),O;J$28,F,T;E	T,T;A(I)(T),T;C$64,V;c	T,V,V;A	H,H;w	O,H,O;w	O>>33,O,O;C$-49064778989728563,X;Av	O,X,O;w	O>>33,O,O;C$-4265267296055464877,X;Av	O,X,O;w	O>>33,O,O;E	V,V;Aa	V,O,O;J	O<<2,K,V;E	V,V;A(I)(V),V;Q	V,a0;E	F,V;A(I)(V),V;C$1,G;U	a4;a0:C	Y,G;a1:P	G,a2;C	Y,G
A G,r0+16(FP)
L(M)
a2:J$92,G,F;E	F,F;W(I)(F),F;q$2,F,F;R$0,F;n	EQ,G,Y,G
A G,r0+16(FP)
L(M)
a3:C	X,G;a4:J	O<<3,V,X;E	X,X;C(I)(X),X;AE	X,H;z	a5;J$1,G,X;J$1,O,O;C	T,g;q$31,g,g;C$-1,d;Af	g,d,g;A	g,g;BIC	g,O,O;J	O<<2,K,g;E	g,g;A(I)(g),g;R	X,g;AP	a3;U	a0;a5:J$8,F,F;E	F,F;A(I)(F),F;J	O<<2,F,F;E	F,F;A(I)(F),G;U	a1

TEXT ·Fn25519(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$24,F,K;E	K,K;A(I)(K),K;Q	K,a0;J$4,F,K;E	K,K;A(I)(K),K;J$16,F,O;E	O,O;C(I)(O),O;J$28,F,T;E	T,T;A(I)(T),T;C$64,V;c	T,V,V;A	H,H;w	O,H,O;w	O>>33,O,O;C$-49064778989728563,X;Av	O,X,O;w	O>>33,O,O;C$-4265267296055464877,X;Av	O,X,O;w	O>>33,O,O;E	V,V;Aa	V,O,O;J	O<<2,K,V;E	V,V;A(I)(V),V;Q	V,a0;E	F,V;A(I)(V),V;C$1,G;U	a6;a0:C	Y,G;a1:P	G,a2;C	Y,F;U	a4;a2:J$92,G,F;E	F,F;W(I)(F),F;AS$1,F,a3;C	Y,F;U	a4;a3:J$44,G,F;E	F,F;A(I)(F),F;a4:C	F,G
A G,r0+16(FP)
L(M)
a5:C	X,G;a6:J	O<<3,V,X;E	X,X;C(I)(X),X;AE	X,H;z	a7;J$1,G,X;J$1,O,O;C	T,g;q$31,g,g;C$-1,d;Af	g,d,g;A	g,g;BIC	g,O,O;J	O<<2,K,g;E	g,g;A(I)(g),g;R	X,g;AP	a5;U	a0;a7:J$8,F,F;E	F,F;A(I)(F),F;J	O<<2,F,F;E	F,F;A(I)(F),G;U	a1

TEXT ·Fn25527(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),V;J$1624,F,X;E	X,X;W(V)(X),V;AS$0,V,a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C	Y,I;C$8708300,K;C$9,O;C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn25474(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;P	V,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25543(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Q	I,a0
A	F,l0+8(FP)
A	I,l2+16(FP)
C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
A	l0+8(FP),K
A	l2+16(FP),O
J	O,K,F;a0:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn25544(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$13,F;AK	a0;C	32(G),H;C	·_consts+2096(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8707918,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25559(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$9,F,O;E	O,O;AC	Y,(G)(O);J$4,F,O;E	O,O;A	I,(G)(O);E	F,I;A	H,(G)(I);J$11,F,H;E	H,H;Z	Y,(G)(H);J$8,F,F;E	F,F;R$0,K;u	NE,H;Z	H,(G)(F)
L(M)

TEXT ·Fn25561(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$136,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;Q	G,a0;c$4,G,K;E	K,K;W(I)(K),K;AU$3,K;z	a0;A	G,76a;C	I,80a;C	G,F;C$136,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	76a,G;C	80a,I;a0:
A	l0+8(FP),F
E	F,F;A	G,(I)(F);R$0,G;C$-901,F;n	EQ,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25564(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$116,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;Q	G,a0;c$4,G,K;E	K,K;W(I)(K),K;AU$3,K;z	a0;A	G,76a;C	I,80a;C	G,F;C$116,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	76a,G;C	80a,I;a0:
A	l0+8(FP),F
E	F,F;A	G,(I)(F);R$0,G;C$-901,F;n	EQ,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25576(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$16,F,F;E	F,F;A(G)(F),H;AQ$1,H;z	a0;J$1,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn25581(SB),$16-32
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C l2+24(FP),I
C	32(G),G;J$24,F,K;E	K,K;C	Y,(G)(K);J$16,F,K;E	K,K;C	H,(G)(K);J$8,F,K;E	K,K;C	I,(G)(K);E	F,F;C	H,(G)(F)
L(M)

TEXT ·Fn25583(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,F;E	F,F;C(H)(F),I;Aw	I,a0;c$1,I,I;C	I,(H)(F);C	Y,G;U	a1;a0:C$-1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn25610(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
AY$31,H,a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·Fn19284(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:R$1,G;CSETM	NE,G
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25625(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	F,O;C	O,80a;A(K)(O),F;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn17993(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;A	G,76a;C	32(K),H;C	80a,I;A(H)(I),F;C	K,G;C G,8a;A F,16a;N ·gcasmFwdFn17985(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	76a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25634(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+2104(SB),F;A(G)(F),H;P	H,a0;C$1,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn25642(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),F;Q	F,a0
C	G,m+0(FP)
C	H,48a;C G,8a;A F,16a;N ·gcasmFwdFn18570(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),I;C	48a,H;a0:A	Y,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25656(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
Z(G),l;R$15,I;AP	a0;C$-1,G;U	a1;a0:
C	G,m+0(FP)
C	32(G),V;E	T,X;A(V)(X),F;J$15,H,V;c$15,I,X;C$20,H;C	V,I;C	O,T;C	K,O;C	X,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn25612(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;P	V,a2;a1:
A G,r0+32(FP)
L(M)
a2:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn25667(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),V;E	O,X;A(V)(X),X;J$4,X,g;E	g,g;A(V)(g),H;E	X,g;A(V)(g),V;J$8,X,F;C	K,O;C	I,K;C	V,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn25615(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn25697(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,K;C$256,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn25698(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(O)
A G,r0+16(FP)
L(M)

TEXT ·Fn25699(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,K;C$1,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn25698(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(O)
A G,r0+16(FP)
L(M)

TEXT ·Fn25725(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty10(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
A	H,l1+12(FP)
C(AB),I;C	F,K;C	H,F;C	K,H;N(I)
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0
A	l1+12(FP),F
Q	F,a0;A	G,68a;C	Y,H;C	G,K;C	I,G;C	F,O;C	K,F;C	O,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	68a,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25727(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;E	F,O;A(I)(O),O;J$4,F,F;E	F,F;A(I)(F),F;J	O,K,I;c	F,I,F;R	F,H;u	LS,H;R	F,K;u	HS,F;q	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25892(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),G;J$784,F,H;E	H,H;C$2147483647,I;A	I,(G)(H);J$780,F,F;E	F,F;A	I,(G)(F);a0:
L(M)

TEXT ·Fn25902(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$188,F,O;E	O,O;A(K)(O),K;Q	K,a0;AH	56(G),(O,T);AE	T,K;AP	a4;J	K<<4,O,K;AH(K),(K,AB);C	Ty14(SB),O;AE	O,K;s	a3;C(AB),K;N(K)
C	m+0(FP),K
A	40(K),K;P	K,a1
L(M)
a0:C$8721294,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25806(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;N Hp14(SB);U	a2;a1:
L(M)
a2:U	a2;a3:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a4:N	Tbnd(SB);AR$0

TEXT ·Fn25922(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$34,F;As	a0;C$8650082,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;C	·_consts+2112(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn25923(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	K,64a;C	Y,H;C$164,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),K
J$80,K,O;E	O,O;C$2,T;C	64a,V;AC	T,(V)(O);J$76,K,O;E	O,O;C$131074,T;A	T,(V)(O);J$16,K,K;E	K,K;C$1,O;A	O,(V)(K)
L(M)

TEXT ·Fn25930(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;R$2,H;As	a2;R$3,H;s	a0;J$52,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:J	H<<2,F,F;J$24,F,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn25931(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;R$2,H;As	a2;R$3,H;s	a0;J$56,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:J	H<<2,F,F;J$36,F,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn25941(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),I;J$44,F,K;E	K,K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
A	F,l0+8(FP)
C(AB),H;N(H)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)
a1:
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25943(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
R$6,F;AK	a0;A	F,H;q$31,H,H;C$1,I;Af	H,I,H;C$73,I;AU	I,H;z	a0;C	Y,F;U	a1;a0:R$7,F;u	NE,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25946(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$44,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;a0:C	Y,(H)(I)
L(M)

TEXT ·Fn25957(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),I;E	F,K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn25992(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$220,F,T;E	T,T;A(O)(T),I;J$224,F,T;E	T,T;A(O)(T),K;J$4,F,O;J$168,F,H;C	O,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn25991(SB);A 32a,G
C	m+0(FP),O
C	32(O),O
A	l0+8(FP),T
J$228,T,T;E	T,T;A	G,(O)(T);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn25997(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$16,F,O;E	O,O;A	K,(G)(O);J$12,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;C	Y,(G)(I);E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn26031(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),K;Q	K,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,48a;C	K,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
C	48a,I;a0:J$8,F,G;E	G,G;C	Y,(H)(G);C	Y,(H)(I)
L(M)

TEXT ·Fn2604(SB),$16-32
D
C m+0(FP),G
t l0+8(FP),F0
t l1+16(FP),F1
t	F0,G;q$9223372036854775807,G,G;t	G,F1;t$(1.0),F2;Aj	F2,F1;BPL	a0;At	F1,F2,F1;U	a1;a0:t	Y,F1;a1:t	F1,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn26044(SB),$128-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$72,F,K;E	K,K;A(I)(K),O;J$76,F,T;E	T,T;A(I)(T),V;J$64,F,X;R	O,V;s	a4;J$68,F,V;E	V,V;A(I)(V),V;AI	O,V,V;AF	O,V,O;AS$31,O,a0;C	Y,F;U	a5;a0:
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
A	X,84a;C	K,104a;C	T,96a;A	V,80a;E	X,H;C	H,88a;J	V,V,F;A(I)(H),H;A	H,76a;C G,8a;A F,16a;N ·gcasmFwdFn25953(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;P	G,a1
A	l1+12(FP),H
C	Y,F;U	a5;a1:C	I,112a;C	88a,K;A	G,(I)(K);A	80a,F;Q	F,a2;J	F,G,K;C	H,G;C	Y,H;C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	80a,F
C	m+0(FP),H
C	112a,I;C	88a,K;a2:Q	F,a3;A(I)(K),K;C	H,G;A	76a,H;C	F,I;C	K,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
C	m+0(FP),H
C	112a,I;a3:C	96a,K;A(I)(K),O;J	O,O,O;A	O,(I)(K);C	H,G;A	76a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),I;C	104a,H;A(I)(H),O
A	l0+8(FP),F
C	H,K;A	84a,X
A	l1+12(FP),H
a4:J$1,O,T;A	T,(I)(K);E	X,K;A(I)(K),K;J$68,F,F;E	F,F;A(I)(F),F;AL	O,K,F,F;a5:P	F,a6;C$26,G
A G,r0+16(FP)
L(M)
a6:J$4,H,H;E	H,H;A(I)(H),H;E	F,F;A	H,(I)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26091(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$9,F;AK	a0;C	32(G),H;C	·_consts+2120(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8984287,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26096(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),O;A	80(G),T;A	T,68a;c$16,T,V;A	V,80(G);c$4,T,T;E	T,T;A	Y,(O)(T);C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn26097(SB)
C	m+0(FP),O
A	40(O),T;Q	T,a0
L(M)
a0:A	68a,G;A	G,80(O)
L(M)

TEXT ·Fn26106(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),H;J$120,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,64a;J$4,F,K;E	K,K;A(H)(K),O;Q	O,a1;A	F,52a;C	K,56a;C	Y,O;C	Y,T;U	a3;a0:
L(M)
a1:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	64a,I;A	Y,(H)(I);U	a0;a2:A	T,44a;A	O,48a;J	X,T,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn26109(SB)
C	m+0(FP),G
C	32(G),H;A	48a,I;J$1,I,O;A	44a,I;J$4,I,T;A	52a,F;C	64a,I;C	56a,K;a3:E	F,V;A(H)(V),V;A(H)(K),X;R	V,O;Ag	a2;C	X,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	52a,F;U	a1

TEXT ·Fn2611(SB),$64-32
D
C m+0(FP),G
t l0+8(FP),F0
t l1+16(FP),F1
Z(G),l;t$(-2.0),F1;AV	F0,F1,F1;AV	F1,F0,F1;t	F1,H;AG$52,H,$11,I;c$969,I,K;R$63,K;Ag	a1;R$969,I;AP	a0;t$(1.0),F1;U	a9;a0:R$1033,I;AP	a5;C	Y,I;a1:C	32(G),G;AH	·_consts+240(SB),(F,H);t(G)(F),F2;t(G)(H),F3;AH	·_consts+256(SB),(F,H);t(G)(F),F4;t(G)(H),F5;AH	·_consts+272(SB),(F,H);t(G)(F),F6;t(G)(H),F7;AH	·_consts+288(SB),(F,H);t(G)(F),F8;t(G)(H),F9;AH	·_consts+304(SB),(F,H);AV	F2,F1,F2;AZ	F3,F2,F2;At	F3,F2,F3;AV	F3,F4,F4;AV	F3,F5,F3;AZ	F3,F1,F1;AZ	F4,F1,F1;AV	F1,F1,F3;AV	F3,F3,F4;AV	F1,F6,F5;AZ	F5,F7,F5;AV	F5,F4,F4;AV	F1,F8,F5;AZ	F5,F9,F5;AV	F5,F3,F3;t	F2,K;An$4,K,$7,O;J	F,O,F;E	F,F;t(G)(F),F2;J	H,O,F;E	F,F;C(G)(F),G;AZ	F1,F2,F1;AZ	F1,F3,F1;AZ	F1,F4,F1;J	K<<45,G,G;P	I,a4;AY$31,K,a2;C$4544132024016830464,F;c	F,G,G;t	G,F2;AV	F1,F2,F1;AZ	F1,F2,F1;t	·gcf64_7f00000000000000(SB),F2;AV	F1,F2,F1;U	a9;a2:C$4602678819172646912,F;J	F,G,G;t	G,F2;AV	F1,F2,F1;AZ	F1,F2,F3;t$(1.0),F4;Aj	F4,F3;BPL	a3;AZ	F4,F3,F5;At	F3,F2,F2;AZ	F1,F2,F1;At	F5,F4,F2;AZ	F3,F2,F2;AZ	F1,F2,F1;AZ	F1,F5,F1;t$(-1.0),F2;AZ	F1,F2,F3;a3:t	·gcf64_0010000000000000(SB),F2;AV	F3,F2,F1;U	a9;a4:t	G,F2;AV	F1,F2,F3;AZ	F3,F2,F1;U	a9;a5:C$4503599627370496,K;BC	K,H;s	a6;t	Y,F1;U	a9;a6:R$2047,I;s	a7;t$(1.0),F2;AZ	F1,F2,F1;U	a9;a7:AS$63,H,a8;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn37870(SB);t 24a,F0;t	F0,F1;U	a9;a8:C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn37871(SB);t 24a,F0;t	F0,F1;a9:t	·gcf64_3fe9884540000000(SB),F2;AV	F1,F2,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn26115(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,I;E	I,I;A	Y,(H)(I);J$4,F,F;E	F,F;A(H)(F),I;P	I,a0;C$1,G;A	G,(H)(F);U	a1;a0:C$1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn26119(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
C	32(G),G;AG$4,O,$4,X;R$0,V;n	GT,V,Y,V;R$0,T;n	GT,T,Y,T;C	Y,g;U	a1;a0:J	F,H,F;J	I,K,I;J$1,g,g;C	d,X;a1:R	V,g;z	a6;C	X,d;C	Y,f;U	a3;a2:J$64,r,j;Am$7,j,$25,j;J	f,I,k;E	k,k;J$1,f,f;J$16,X,X;R$0,j;n	GT,j,Y,j;R$255,j;C$255,r;n	GE,r,j,j;Z	j,(G)(k);a3:R	T,f;z	a0;q$-256,O,j;q$15,X,k;J	k<<4,j,j;C$-3,k;C	Y,r;U	a5;a4:E	j,v;AC(G)(v),v;A	X,AA;J	AA->4,F,AA;J	k,AA,AA;E	AA,AA;W(G)(AA),AA;AL	v,r,AA,r;J$2,j,j;J$1,k,k;a5:R$5,k;s	a4;U	a2;a6:
L(M)

TEXT ·Fn26121(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
c	H<<2,H,X;C	32(G),G;AG$4,O,$4,g;J	F,X,F;R$0,T;n	GT,T,Y,T;R$0,V;n	GT,V,Y,V;C	Y,X;U	a1;a0:J$1,I,I;J$1,F,F;J$1,X,X;C	d,g;a1:R	T,X;z	a6;C	g,d;C	Y,f;U	a3;a2:J$64,r,j;Am$7,j,$25,j;AL	K,I,f,k;E	k,k;J$1,f,f;J$16,g,g;R$0,j;n	GT,j,Y,j;R$255,j;C$255,r;n	GE,r,j,j;Z	j,(G)(k);a3:R	V,f;z	a0;Am$4,g,$28,j;AL	H,F,j,j;C	Y,k;C	Y,r;U	a5;a4:q$-256,O,v;q$15,g,AA;J	AA<<4,v,v;J	k,v,v;E	v,v;AC(G)(v),v;E	j,AA;W(G)(AA),AA;AL	AA,r,v,r;J	j,H,j;J$2,k,k;a5:R$16,k;s	a4;U	a2;a6:
L(M)

TEXT ·Fn26147(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$-1,G;a0:J$1,G,G;A	G,I;q$31,I,I;Af	I,F,I;R	I,H;Ac	a0
A G,r0+16(FP)
L(M)

TEXT ·Fn2615(SB),$112-32
D
C m+0(FP),G
t l0+8(FP),F0
t l1+16(FP),F1
A	80(G),H;A	H,96a;c$16,H,F;t	·gcf64_400921fb54442d18(SB),F2;AV	F0,F2,F0;t	F0,I;AG$32,I,$31,I;A	F,80(G);C$1072243195,K;R	K,I;AK	a1;C$1044816030,F;R	F,I;AP	a0;t$(1.0),F0;U	a8;a0:t	Y,F1;C G,8a;BK(F0,F1),16a;N ·gcasmFwdFn37863(SB);t 32a,F0
C	m+0(FP),G
A	96a,H;U	a8;a1:C$2146435072,K;R	K,I;Ag	a2;At	F0,F0,F1;U	a7;a2:A	F,100a;C G,8a;t F0,16a;A F,24a;N ·gcasmFwdFn37864(SB);A 32a,G
C	m+0(FP),H
C	32(H),I;A	96a,K;c$8,K,O;E	O,O;A	100a,T;E	T,T;q$3,G,V;t(I)(O),F1;t(I)(T),F0;R$1,V;z	a5;R$2,V;z	a4;R$3,V;s	a3;C	H,G;C$1,F;C G,8a;BK(F0,F1),16a;A F,32a;N ·gcasmFwdFn37865(SB);t 40a,F0;U	a6;a3:C	H,G;C G,8a;BK(F0,F1),16a;N ·gcasmFwdFn37863(SB);t 32a,F0;U	a6;a4:C	H,G;C G,8a;BK(F0,F1),16a;N ·gcasmFwdFn37863(SB);t 32a,F0;t	F0,F;w$-9223372036854775808,F,F;t	F,F0;U	a6;a5:C	H,G;C$1,F;C G,8a;BK(F0,F1),16a;A F,32a;N ·gcasmFwdFn37865(SB);t 40a,F0;t	F0,H;w$-9223372036854775808,H,H;t	H,F0;a6:
C	m+0(FP),G
A	96a,H;t	F0,F1;a7:t	F1,F0;a8:A	H,80(G);t$(0.5),F1;AV	F1,F0,F2;AZ	F1,F2,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn26150(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A(I)(K),K;E	H,H;A(I)(H),H;C	·_consts+2128(SB),O;J	F,O,F;E	F,F;A(I)(F),F;J$36,F,F;E	F,F;A(I)(F),F;MVN	H,H;J	H,K,H;A	H,H;q$31,F,F;C$1,I;Af	F,I,I;A	I,I;J	I,H,H;A	H,H;Ay	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26151(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,H,K;E	K,K;A(I)(K),K;J$8,H,H;E	H,H;A(I)(H),H;C	·_consts+2128(SB),O;J	F,O,F;E	F,F;A(I)(F),F;J$36,F,F;E	F,F;A(I)(F),F;MVN	H,H;J	H,K,H;A	H,H;q$31,F,F;C$1,I;Af	F,I,I;A	I,I;J	I,H,H;A	H,H;Ay	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26161(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	Y,G;U	a1;a0:C	I,G;a1:J$1,F,F;Am$1,F,$31,F;R	F,H;Ac	a2;J$1,G,I;R$1,F;s	a0;U	a3;a2:C	G,I;a3:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2617(SB),$16-32
D
C m+0(FP),G
t l0+8(FP),F0
t l1+16(FP),F1
t	F0,G;q$9223372036854775807,G,G;t	G,F1;t$(1.0),F2;Aj	F1,F2;BPL	a0;t	Y,F1;U	a1;a0:AV	F0,F0,F1;At	F1,F2,F1;a1:t	F1,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn26177(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;Q	I,a0;c$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
a0:J$12,F,I;E	I,I;A(H)(I),I;Q	I,a1;c$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
a1:c$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a2:
L(M)

TEXT ·Fn26182(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),H;J$144,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,64a;J$4,F,K;E	K,K;A(H)(K),O;Q	O,a1;A	F,52a;C	K,56a;C	Y,O;C	Y,T;U	a3;a0:
L(M)
a1:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	64a,I;A	Y,(H)(I);U	a0;a2:A	T,44a;A	O,48a;J	X,T,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn26109(SB)
C	m+0(FP),G
C	32(G),H;A	48a,I;J$1,I,O;A	44a,I;J$4,I,T;A	52a,F;C	64a,I;C	56a,K;a3:E	F,V;A(H)(V),V;A(H)(K),X;R	V,O;Ag	a2;C	X,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	52a,F;U	a1

TEXT ·Fn26207(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
J$7,H,H;Am$2,H,$30,H;J$2,H,H;Am$2,H,$30,H;J$7,F,F;Am$2,F,$30,F;J$2,F,F;Am$2,F,$30,F;AI	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26211(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),K;Q	K,a0
C	G,m+0(FP)
C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;A	Y,(H)(I);a0:
L(M)

TEXT ·Fn26248(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
AI	H,F,F;AS$31,F,a0;C$32,H;c	F,H,F;E	F,F;C	Y,H;c	F>>6,H,G
A G,r0+16(FP)
L(M)
a0:J$32,F,F;AG$6,F,$26,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2628(SB),$16-32
D
C m+0(FP),G
t l0+8(FP),F0
t l1+16(FP),F1
t$(1.0),F1;Aj	F1,F0;BPL	a0;AV	F0,F0,F2;At	F2,F1,F1;U	a1;a0:t	Y,F1;a1:t	F1,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn2635(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$32,F,O;E	O,O;C	O,64a;A(K)(O),F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn2637(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(K),F;C	64a,H;A(F)(H),H;J$12,H,H;E	H,H;A(F)(H),F;R$0,F
A	l2+16(FP),F
C$-1,H;n	NE,F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn26401(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$4,K;U	a1;a0:E	I,O;A(G)(O),O;E	F,T;A	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26402(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$8,K;U	a1;a0:E	I,O;C(G)(O),O;E	F,T;C	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26411(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$8,K;U	a1;a0:E	I,O;A(G)(O),O;E	F,T;A	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26412(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$4,K;U	a1;a0:E	I,O;C(G)(O),O;E	F,T;C	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26413(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$16,K;U	a1;a0:E	I,O;C(G)(O),O;E	F,T;C	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26418(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$32,K;U	a1;a0:A	F,68a;A	K,64a;C	I,H;C$64,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
A	l1+12(FP),H
A	68a,K;J	K,H,F;A	64a,K;c$1,K,K
C	m+0(FP),G
A	l2+16(FP),I
a1:P	K,a0
L(M)

TEXT ·Fn26419(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$16,K;U	a1;a0:E	I,O;A(G)(O),O;E	F,T;A	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26421(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$32,K;U	a1;a0:E	I,O;C(G)(O),O;E	F,T;C	O,(G)(T);J	F,H,F;c$1,K,K;a1:P	K,a0
L(M)

TEXT ·Fn26424(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$16,K;U	a1;a0:A	F,68a;A	K,64a;C	I,H;C$64,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB)
A	l1+12(FP),H
A	68a,K;J	K,H,F;A	64a,K;c$1,K,K
C	m+0(FP),G
A	l2+16(FP),I
a1:P	K,a0
L(M)

TEXT ·Fn2649(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty6(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
A	F,l0+8(FP)
C(AB),I;C	H,F;N(I)
C	m+0(FP),H
A	40(H),I;P	I,a1;AQ$1,G;s	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F
A	l0+8(FP),H
E	H,H;A	G,(F)(H);C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn26639(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$4,I;U	a1;a0:E	F,K;C$-2139062144,O;A	O,(G)(K);J	F,H,F;c$1,I,I;a1:P	I,a0
L(M)

TEXT ·Fn26650(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$8,I;U	a1;a0:E	F,K;C$-2139062144,O;A	O,(G)(K);J	F,H,F;c$1,I,I;a1:P	I,a0
L(M)

TEXT ·Fn26657(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$32,I;U	a1;a0:A	F,68a;A	I,64a;C$128,H;C$64,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l1+12(FP),H
A	68a,K;J	K,H,F;A	64a,K;c$1,K,I
C	m+0(FP),G
a1:P	I,a0
L(M)

TEXT ·Fn26658(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;C$16,I;U	a1;a0:E	F,K;C$-2139062144,O;A	O,(G)(K);J	F,H,F;c$1,I,I;a1:P	I,a0
L(M)

TEXT ·Fn26663(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C$16,I;U	a1;a0:A	F,68a;A	I,64a;C$128,H;C$64,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l1+12(FP),H
A	68a,K;J	K,H,F;A	64a,K;c$1,K,I
C	m+0(FP),G
a1:P	I,a0
L(M)

TEXT ·Fn26784(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;C	·_consts+2136(SB),O;J	I<<4,O,I;E	I,I;A(K)(I),I;J	H<<6,I,H;J	F<<2,H,F;E	F,F;A(K)(F),F;C$24798208,H;J	H,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn26791(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;A(K)(O),O;P	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:c	I,H,H;J$4,F,F;E	F,F;A(K)(F),F;q$31,F,F;C$1,I;Af	F,I,F;c$1,F,I;q	H,I,I;q	H,F,F;c	F,I,G
A G,r0+24(FP)
L(M)

TEXT ·Fn26795(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;E	F,H;t	H,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;t	F0,H;R$1,H;z	a0;C	Y,F;U	a2;a0:RBITW	F,F;CLZW	F,F;R$6,F;As	a1;C	Y,F;U	a2;a1:C	32(G),H;C	·_consts+2144(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2680(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,I;A	I,80(G);E	I,O;A	H,(K)(O);C$4,F;C$8626051,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn2709(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn26800(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,H,O;E	O,O;A(K)(O),O;J$4,H,H;E	H,H;A(K)(H),H;Af$2,F,F;J	H<<1,F,F;J	O,F,F;C$24791040,H;J	F,H,F;E	F,F;W(K)(F),F;R$0,I;u	EQ,H;R$3,F;u	LO,F;q	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn2681(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a0;C	Y,K;U	a1;a0:C	32(G),K;J$196,F,O;E	O,O;A(K)(O),K;a1:
C	G,m+0(FP)
A	I,l2+16(FP)
C	H,F;C	I,H;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn2655(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a2
A	l2+16(FP),I
R	I,G;z	a3;C	K,G
A	l0+8(FP),F
C$9146938,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn25806(SB)
C	m+0(FP),I
A	40(I),I;P	I,a2;N Hp14(SB);U	a4;a2:
L(M)
a3:
L(M)
a4:U	a4

TEXT ·Fn26812(SB),$144-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	32(G),g;C	Y,d;U	a1;a0:A	d,132a;E	K,V;W(g)(V),V;E	I,X;W(g)(X),X;c	H<<1,F,f;J	f,d,f;A	f,124a;E	f,f;W(g)(f),I;c	H,F,f;J	f,d,f;A	f,120a;E	f,f;W(g)(f),K;J	F,d,f;A	f,116a;E	f,f;W(g)(f),O;J	F,H,f;J	f,d,d;A	d,112a;E	d,d;W(g)(d),T;C	V,F;C	X,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26810(SB);A 40a,G
C	m+0(FP),V
C	32(V),X
A	l4+24(FP),g
E	g,g;W(X)(g),H;C	G,F;A	124a,I;A	120a,K;A	116a,O;A	112a,T;C	V,G;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26811(SB)
C	m+0(FP),G
C	32(G),g;A	132a,V;J$1,V,d
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
A	l4+24(FP),O
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a1:R$4,d;s	a0;C	Y,I;U	a3;a2:A	I,128a;E	V,V;W(g)(V),V;E	T,X;W(g)(X),X;c	H<<1,F,d;J	d,I,d;J$4,d,d;A	d,108a;E	d,d;W(g)(d),d;c	H,F,f;J	f,I,f;J$4,f,f;A	f,104a;E	f,f;W(g)(f),K;J	F,I,f;J$4,f,f;A	f,100a;E	f,f;W(g)(f),O;J	F,H,f;J	f,I,f;J$4,f,f;A	f,96a;E	f,f;W(g)(f),T;C	V,F;C	X,H;C	d,I;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26810(SB);A 40a,G
C	m+0(FP),V
C	32(V),X
A	l7+36(FP),g
E	g,g;W(X)(g),H;C	G,F;A	108a,I;A	104a,K;A	100a,O;A	96a,T;C	V,G;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26811(SB)
C	m+0(FP),G
C	32(G),g;A	128a,V;J$1,V,I
A	l0+8(FP),F
A	l1+12(FP),H
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a3:R$4,I;s	a2
L(M)

TEXT ·Fn26815(SB),$144-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	32(G),g;J$1,F,d;C$4,f;U	a1;a0:A	d,132a;A	f,124a;E	K,V;W(g)(V),F;E	I,V;W(g)(V),H;c$3,d,V;A	V,116a;E	V,V;W(g)(V),I;c$2,d,V;A	V,112a;E	V,V;W(g)(V),K;c$1,d,V;A	V,108a;E	V,V;W(g)(V),O;E	d,V;W(g)(V),T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26810(SB);A 40a,G
C	m+0(FP),V
C	32(V),X
A	l4+24(FP),g
E	g,g;W(X)(g),H;C	G,F;A	116a,I;A	112a,K;A	108a,O;A	132a,T;C	V,G;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26811(SB)
C	m+0(FP),G
C	32(G),g
A	l1+12(FP),H
A	132a,V;J	V,H,d;A	124a,V;c$1,V,f
A	l0+8(FP),F
A	l2+16(FP),I
A	l3+20(FP),K
A	l4+24(FP),O
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a1:P	f,a0;J	H<<2,F,d;J$1,d,d;C$4,F;U	a3;a2:A	d,128a;A	F,120a;E	V,V;W(g)(V),F;E	T,V;W(g)(V),H;c$3,d,V;A	V,104a;E	V,V;W(g)(V),I;c$2,d,V;A	V,100a;E	V,V;W(g)(V),K;c$1,d,V;A	V,96a;E	V,V;W(g)(V),O;E	d,V;W(g)(V),T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26810(SB);A 40a,G
C	m+0(FP),V
C	32(V),X
A	l7+36(FP),g
E	g,g;W(X)(g),H;C	G,F;A	104a,I;A	100a,K;A	96a,O;A	128a,T;C	V,G;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26811(SB)
C	m+0(FP),G
C	32(G),g
A	l1+12(FP),H
A	128a,V;J	V,H,d;A	120a,V;c$1,V,F
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a3:P	F,a2
L(M)

TEXT ·Fn26821(SB),$208-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	32(G),g;C	Y,d;U	a1;a0:A	d,168a;E	K,f;W(g)(f),f;E	I,j;W(g)(j),j;c	H<<2,H,k;J	k,F,k;J	k,d,d;A	d,160a;E	d,k;W(g)(k),I;A	I,152a;J	H,d,d;E	d,k;W(g)(k),K;A	K,148a;J	H,d,d;E	d,k;W(g)(k),O;A	O,144a;J	H,d,d;E	d,k;W(g)(k),T;A	T,140a;J	H,d,d;E	d,k;W(g)(k),V;A	V,136a;J	H,d,d;A	d,132a;E	d,d;W(g)(d),X;A	X,128a;C	f,F;C	j,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;N ·gcasmFwdFn26818(SB);A 48a,G;A	G,176a
C	m+0(FP),G
C	32(G),g
A	l4+24(FP),d
E	d,d;W(g)(d),g;Z	g,119a;A	152a,F;A	148a,H;A	144a,I;A	140a,K;A	136a,O;A	128a,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26819(SB);A 40a,G;W	119a,H;A	132a,g
A	l1+12(FP),d
c	d<<2,g,O;J	d,O,T;J	d,T,V;J	d,V,X;J	d,X,g;A	176a,F;C	G,I;A	160a,K
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn26820(SB)
C	m+0(FP),G
C	32(G),g;A	168a,d;J$1,d,d
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
A	l4+24(FP),O
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a1:R$4,d;s	a0;C	Y,I;U	a3;a2:A	I,164a;E	V,d;W(g)(d),d;E	T,f;W(g)(f),f;c	H<<2,H,j;J	j,F,j;J	j,I,j;J$4,j,k;A	k,156a;E	k,k;W(g)(k),I;A	I,124a;J	H,j,j;J$4,j,k;E	k,k;W(g)(k),K;A	K,120a;J	H,j,j;J$4,j,k;E	k,k;W(g)(k),O;A	O,192a;J	H,j,j;J$4,j,k;E	k,k;W(g)(k),T;A	T,188a;J	H,j,j;J$4,j,k;E	k,k;W(g)(k),V;A	V,184a;J	H,j,j;A	j,196a;J$4,j,j;E	j,j;W(g)(j),X;A	X,180a;C	d,F;C	f,H;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;N ·gcasmFwdFn26818(SB);A 48a,G;A	G,172a
C	m+0(FP),G
C	32(G),g
A	l7+36(FP),d
E	d,d;W(g)(d),g;Z	g,119a;A	124a,F;A	120a,H;A	192a,I;A	188a,K;A	184a,O;A	180a,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26819(SB);A 40a,G;W	119a,H;A	196a,g
A	l1+12(FP),d
c	d<<2,g,g;J$4,g,O;J	d,g,g;J$4,g,T;J	d,g,g;J$4,g,V;J	d,g,g;J$4,g,X;J	d,g,g;J$4,g,g;A	172a,F;C	G,I;A	156a,K
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn26820(SB)
C	m+0(FP),G
C	32(G),g;A	164a,d;J$1,d,I
A	l0+8(FP),F
A	l1+12(FP),H
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a3:R$4,I;s	a2
L(M)

TEXT ·Fn26828(SB),$240-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	32(G),g;c$3,F,d;C$4,f;U	a1;a0:A	d,204a;A	f,196a;E	K,f;W(g)(f),F;E	I,f;W(g)(f),H;E	d,f;W(g)(f),I;A	I,188a;J$1,d,f;A	f,184a;E	f,f;W(g)(f),K;A	K,180a;J$2,d,f;A	f,176a;E	f,f;W(g)(f),O;A	O,172a;J$3,d,f;A	f,168a;E	f,f;W(g)(f),T;A	T,164a;J$4,d,f;A	f,160a;E	f,f;W(g)(f),V;A	V,156a;J$5,d,d;A	d,152a;E	d,d;W(g)(d),X;A	X,148a;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;N ·gcasmFwdFn26818(SB);A 48a,G;A	G,212a
C	m+0(FP),G
C	32(G),g
A	l4+24(FP),d
E	d,d;W(g)(d),g;Z	g,119a;A	188a,F;A	180a,H;A	172a,I;A	164a,K;A	156a,O;A	148a,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26819(SB);A 40a,G;W	119a,H;A	212a,F;C	G,I;A	204a,K;A	184a,O;A	176a,T;A	168a,V;A	160a,X;A	152a,g
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn26820(SB)
C	m+0(FP),G
C	32(G),g
A	l1+12(FP),H
A	204a,d;J	d,H,d;A	196a,f;c$1,f,f
A	l0+8(FP),F
A	l2+16(FP),I
A	l3+20(FP),K
A	l4+24(FP),O
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a1:P	f,a0;J	H<<2,F,d;c$3,d,d;C$4,F;U	a3;a2:A	d,200a;A	F,192a;E	V,f;W(g)(f),F;E	T,f;W(g)(f),H;E	d,f;W(g)(f),I;A	I,144a;J$1,d,f;A	f,140a;E	f,f;W(g)(f),K;A	K,136a;J$2,d,f;A	f,132a;E	f,f;W(g)(f),O;A	O,128a;J$3,d,f;A	f,124a;E	f,f;W(g)(f),T;A	T,120a;J$4,d,f;A	f,228a;E	f,f;W(g)(f),V;A	V,224a;J$5,d,d;A	d,220a;E	d,d;W(g)(d),X;A	X,216a;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;N ·gcasmFwdFn26818(SB);A 48a,G;A	G,208a
C	m+0(FP),G
C	32(G),g
A	l7+36(FP),d
E	d,d;W(g)(d),g;Z	g,119a;A	144a,F;A	136a,H;A	128a,I;A	120a,K;A	224a,O;A	216a,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn26819(SB);A 40a,G;W	119a,H;A	208a,F;C	G,I;A	200a,K;A	140a,O;A	132a,T;A	124a,V;A	228a,X;A	220a,g
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;S(V,X),40a;A g,48a;N ·gcasmFwdFn26820(SB)
C	m+0(FP),G
C	32(G),g
A	l1+12(FP),H
A	200a,d;J	d,H,d;A	192a,f;c$1,f,F
A	l5+28(FP),T
A	l6+32(FP),V
A	l7+36(FP),X
a3:P	F,a2
L(M)

TEXT ·Fn26866(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;AH	·_consts+2152(SB),(O,T);J	F,O,O;E	O,O;W(K)(O),O;J	F,T,T;E	T,T;W(K)(T),T;C	·_consts+2168(SB),V;J	F,V,F;E	F,F;W(K)(F),F;A	H,H;A	O,K;q$31,K,K;Ay	K,H,H;A	T,K;q$31,K,K;Af	K,H,H;A	H,H;A	I,I;A	F,F;q$31,F,F;Ay	F,I,F;A	F,F;J	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn26906(SB),$16-20
D
C m+0(FP),G
C l0+8(FP),F
C	Y,G;a0:J$1,G,G;Aa$7,F,F;BE	F,a0
A G,r0+16(FP)
L(M)

TEXT ·Fn26910(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	Y,I;U	a1;a0:A	64a,K;A	68a,O;c$1,O,O;A	O,T;q$31,T,T;Af	T,G,T;A	T,T;AF	K,T,I;C	H,G
A	l0+8(FP),F
C	O,H;a1:R$0,H;Aq	a2;A	H,68a;A	I,64a;C G,8a;A F,16a;N ·gcasmFwdFn26909(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a2:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn26921(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$224,F,K;E	K,K;C(I)(K),K;J$16,H,O;E	O,O;C	K,(I)(O);J$216,F,K;E	K,K;C(I)(K),K;J$8,H,O;E	O,O;C	K,(I)(O);J$208,F,F;E	F,F;C(I)(F),F;E	H,H;C	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27003(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),K;J$8,H,O;E	O,O;A(I)(O),O;c	O,K,K;P	K,a0;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;c	H,F,K;a0:C	K,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27014(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J	H<<2,F,F;J$132,F,F;E	F,F;A(G)(F),H;A	I,I;q$31,I,I;C$1,K;Af	I,K,I;A	I,I;AF	I,H,H;A	H,(G)(F)
L(M)

TEXT ·Fn27031(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;C	·_consts+2176(SB),O;J	F,O,F;E	F,F;W(K)(F),F;R$1,F;s	a0;J	I<<2,H,F;C	·_consts+2184(SB),H;J	F,H,F;E	F,F;A(K)(F),F;R$0,F;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn27040(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;J$22,F,K;E	K,K;AC(H)(K),K;J$12,F,O;E	O,O;A(H)(O),O;E	F,F;A(H)(F),F;c	K,I,H;c	F,O,F;J	F<<3,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27041(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;J$12,F,K;E	K,K;A(H)(K),K;J$30,F,O;E	O,O;AC(H)(O),O;J$20,F,T;E	T,T;A(H)(T),T;E	I,I;A(H)(I),I;J$4,F,V;E	V,V;A(H)(V),V;E	F,F;A(H)(F),F;c	F,V,F;c	O,K,H;c	I,T,I;J	I<<3,H,H;J$7,H,H;AG$3,H,$29,H;R	F,H;u	GT,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27058(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$11,F;AK	a0;C	32(G),H;C	·_consts+2192(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27065(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	Y,I;U	a1;a0:A	I,64a;A	H,68a;J$8,F,F;C G,8a;A F,16a;N ·gcasmFwdFn27037(SB);A 24a,G;A	64a,H;A	68a,I;c$1,I,I;A	I,K;q$31,K,K;Af	K,G,K;A	K,K;AF	H,K,H
C	m+0(FP),G
A	l0+8(FP),F
C	H,K;C	I,H;C	K,I;a1:R$0,H;Ac	a0;C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27084(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;C G,8a;S(F,H),16a;N ·Fn26910(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;C	32(I),K
A	l3+20(FP),O
E	O,O;J$1,G,T;A	T,(K)(O);C	I,G
A	l0+8(FP),F
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·Fn26910(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:
L(M)
a1:C	32(I),F
A	l4+24(FP),H
E	H,H;J$1,G,G;A	G,(F)(H)
L(M)

TEXT ·Fn27085(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$64,F,K;E	K,K;C(I)(K),K;J$56,F,O;E	O,O;C	K,(I)(O);C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn26909(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a1
A	l0+8(FP),T
J$56,T,K;J$60,T,O;C	H,G
A	l1+12(FP),F
C$16,H;C	H,I;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·Fn27084(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn27112(SB),$112-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
C	32(G),X;J$4048,H,g;E	g,g;A(X)(g),g;E	g,g;A(X)(g),g;J$132,g,g;E	g,g;W(X)(g),X;P	X,a0
C	G,m+0(FP)
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn27203(SB)
C	m+0(FP),X
A	40(X),X;P	X,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn27113(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	·_consts+2128(SB),O;J	F,O,O;E	O,O;A(K)(O),O;J$77,O,O;E	O,O;W(K)(O),O;Q	O,a0;C	Y,O;U	a4;a0:J$12,H,O;E	O,O;W(K)(O),O;R$1,O;z	a1;C$1,O;U	a4;a1:J$4048,H,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),O;J$155,O,T;E	T,T;W(K)(T),T;AS$7,T,a2;C	Y,O;U	a4;a2:J$16,O,T;E	T,T;Z(K)(T),T;R$0,T;Aq	a3;C	Y,O;U	a4;a3:J$3,O,O;E	O,O;W(K)(O),O;R$13,O;u	EQ,O;a4:Q	O,a5
C	G,m+0(FP)
J$4048,H,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),O;E	O,T;W(K)(T),T;J$133,O,O;E	O,O;W(K)(O),I;C	H,F;C	T,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn26370(SB)
C	m+0(FP),K
A	40(K),K;P	K,a6;a5:
L(M)
a6:
L(M)

TEXT ·Fn27133(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;U	a1;a0:E	F,K;Z	H,(G)(K);J$1,F,F;c$1,I,I;a1:P	I,a0
L(M)

TEXT ·Fn27140(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;Af$2,F,F;J	H<<1,F,F;J	I,F,F;C$24791040,H;J	F,H,F;E	F,F;W(K)(F),F;C	·_consts+2200(SB),H;J	H,F,F;E	F,F;W(K)(F),F;c$11,F,H;R$5,H;Ac	a1;R$1,H;AK	a0;C$3,F;U	a4;a0:R$2,H;BA	a4;U	a3;a1:R$17,F;s	a2;C$9,F;U	a4;a2:R$18,F;s	a3;C$10,F;U	a4;a3:R$4,F;s	a4;C$3,F;a4:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn27150(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$17,F,I;E	I,I;Z(H)(I),I;R$0,I;Ac	a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$16,F,F;E	F,F;Z(H)(F),F;R$5,I;u	LO,H;R$4,F;u	GT,F;w	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27152(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2208(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,K;E	K,K;W(H)(K),K;J	K,I,I;C	·_consts+2224(SB),K;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;C$2,F;n	HS,F,Y,F;C$1,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27153(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2208(SB),(I,K);J	F,K,K;E	K,K;W(H)(K),K;J	F,I,F;E	F,F;W(H)(F),F;R	K,F;C$2,F;n	LS,F,Y,F;C$1,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27155(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2224(SB),(I,K);J	F,K,K;E	K,K;W(H)(K),K;J	F,I,F;E	F,F;W(H)(F),F;R	K,F;C$2,F;n	LS,F,Y,F;C$1,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27156(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2240(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,K;E	K,K;W(H)(K),K;J	K,I,I;C	·_consts+2256(SB),K;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;C$2,F;n	LS,F,Y,F;C$1,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27157(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2240(SB),(I,K);J	F,K,K;E	K,K;W(H)(K),K;J	F,I,F;E	F,F;W(H)(F),F;R	K,F;C$2,F;n	LS,F,Y,F;C$1,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27170(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$253,I;q	H,I,I;q$254,H,K;R$13,I;u	NE,I;R$2,H;u	HI,H;q	I,H,H;R$0,F;u	NE,F;R$14,K;u	NE,I;q	I,F,F;q	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27174(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2264(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;n	HI,I,F,F;R$7,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27176(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J	H<<1,F,F;J$2,F,H;E	H,H;y(I)(H),H;E	F,F;y(I)(F),F;R$640,H;u	LO,H;C$2,I;n	LO,I,Y,I;R$639,F;n	HI,H,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27194(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;E	F,I;A(H)(I),K;Q	K,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
C	48a,I;a0:J$16,F,G;E	G,G;A	Y,(H)(G);J$8,F,G;E	G,G;C	Y,(H)(G);C	Y,(H)(I);a1:
L(M)

TEXT ·Fn27201(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;C	·_consts+2280(SB),K;J	F,K,K;E	K,K;A(I)(K),K;J$1364,K,O;E	O,O;C$1,T;A	T,(I)(O);C	·_consts+2288(SB),O;J	F,O,O;E	O,O;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn27079(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G;C	·_consts+2280(SB),F
A	l0+8(FP),H
J	H,F,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn27217(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$40,F,H;E	H,H;C$8,I;A	I,(G)(H);J$32,F,H;E	H,H;C$4294967296,I;C	I,(G)(H);J$24,F,H;E	H,H;C$193273528365000,I;C	I,(G)(H);E	F,F;C$1,H;A	H,(G)(F)
L(M)

TEXT ·Fn27218(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$40,F,H;E	H,H;C$8,I;A	I,(G)(H);J$32,F,H;E	H,H;C$4294967296,I;C	I,(G)(H);J$24,F,H;E	H,H;C$85899345990000,I;C	I,(G)(H);E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn27231(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn29061(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l1+12(FP),I
E	I,I;A(H)(I),F;Q	F,a3;C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn26208(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a1;a0:
L(M)
a1:C	32(G),H;C	48a,I;A(H)(I),K;Q	K,a2;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;a2:A	Y,(H)(I);a3:
L(M)

TEXT ·Fn27235(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),K;R	K,F;z	a1;Q	K,a0
C	G,m+0(FP)
C	H,48a;c$4,K,H;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),I;C	48a,H;a0:A	Y,(I)(H);a1:
L(M)

TEXT ·Fn27241(SB),$80-32
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),H;C	H,64a;E	F,I;C(H)(I),G;C	G,56a;C$2,F;Aw F,gcasmdivs56;BC$1,F;z gcasmdivs56;BF F,G,G;B gcasmdivd56;gcasmdivs56:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd56:
A	l0+8(FP),H
J$8,H,H;E	H,H;C	64a,I;A(I)(H),H;C	56a,F;AE$1,F;u	GT,I;E	I,I;c	I,G,I
C	l1+16(FP),K
MADD	K,I,H,G;Aw F,gcasmdivs108;BC$1,F;z gcasmdivs108;BF F,G,G;B gcasmdivd108;gcasmdivs108:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd108:
C G,r0+24(FP)
L(M)

TEXT ·Fn27395(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$2824,F,F;E	F,F;A(I)(F),F;J$228,F,F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;C	·_consts+2296(SB),K;J	F,K,F;E	F,F;A	H,(I)(F);R$2,H;C$8,F;n	HS,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27404(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;P	H,a0;C$8,G
A G,r0+16(FP)
L(M)
a0:J$2824,F,F;E	F,F;A(I)(F),F;J$228,F,F;E	F,F;A(I)(F),F;C	·_consts+2304(SB),K;J	F,K,F;E	F,F;A(I)(F),F;E	H,H;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27406(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;P	H,a0;C$8,G
A G,r0+16(FP)
L(M)
a0:J$2824,F,F;E	F,F;A(I)(F),F;J$228,F,F;E	F,F;A(I)(F),F;C	·_consts+2312(SB),K;J	F,K,F;E	F,F;A(I)(F),F;E	H,H;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27414(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;P	H,a0;C$8,G
A G,r0+16(FP)
L(M)
a0:J$2824,F,F;E	F,F;A(I)(F),F;C	·_consts+2320(SB),K;J	F,K,F;E	F,F;A(I)(F),F;E	H,H;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27416(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;P	H,a0;C$8,G
A G,r0+16(FP)
L(M)
a0:J$2824,F,F;E	F,F;A(I)(F),F;C	·_consts+2328(SB),K;J	F,K,F;E	F,F;A(I)(F),F;E	H,H;J$1,F,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27418(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;P	H,a0;C$8,G
A G,r0+16(FP)
L(M)
a0:J$2824,F,F;E	F,F;A(I)(F),F;J$228,F,F;E	F,F;A(I)(F),F;C	·_consts+2336(SB),K;J	F,K,F;E	F,F;A(I)(F),F;E	H,H;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2742(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;C	·_consts+320(SB),I;J	F,I,I;E	I,I;C$-1,K;A	K,(G)(I);C	·_consts+328(SB),I;J	F,I,I;E	I,I;A	H,(G)(I);C	·_consts+336(SB),H;J	F,H,F;E	F,F;C$1,H;A	H,(G)(F)
L(M)

TEXT ·Fn2745(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;C	·_consts+344(SB),K;J	F,K,K;E	K,K;A	H,(G)(K);a0:Q	I,a1;C	·_consts+352(SB),H;J	F,H,F;E	F,F;A	I,(G)(F);a1:
L(M)

TEXT ·Fn27476(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;C	K,64a;U	a1;a0:J$1,V,O;C	40a,T;A	O,(K)(T);C	H,F
A	l1+12(FP),H
A	36a,I;a1:R$0,I;Aq	a3;c$1,I,I;A	I,36a;E	H,H;C	H,56a;A	I,H;q$31,H,H;C	H,48a;J$4,F,H;E	H,H;C	H,40a;A(K)(H),G;A	G,32a;C$8,F;Q F,gcasmdivs128;AQ$1,F;z gcasmdivs128;Ak F,G,G;B gcasmdivd128;gcasmdivs128:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd128:
A	l0+8(FP),H
E	H,I;C	64a,K;A(K)(I),O;C	56a,T;C	48a,V;Aa	V,T,T;J	G,O,O;A	32a,V;c	G<<3,V,X;P	X,a2;An$7,T,$1,I;E	O,O;Z	I,(K)(O);U	a0;a2:q$1,T,T;E	O,O;W(K)(O),g;C$7,d;c	X,d,X;A	X,d;q$31,d,d;Af	d,T,T;A	T,T;q$31,X,X;NEG	X,X;C$-2,d;Ah	X,d,X;q	g,X,X;Z	X,(K)(O);A(K)(I),I;J	G,I,I;E	I,I;W(K)(I),O;A	O,O;AF	T,O,O;Z	O,(K)(I);U	a0;a3:
L(M)

TEXT ·Fn27486(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;U	a1;a0:E	H,O;J$16,F,T;J$32,F,V;E	V,V;C(K)(V),V;J$40,F,X;E	X,X;y(K)(X),K;C	K,X;q$65280,K,g;AG$1,g,$31,g;q$65280,K,K;J$4,g,g;c	K>>1,X,K;c$4,K,K;c$1,I,X;A	X,84a;A	X,X;q$31,X,X;Aa	X,O,O;q$1,O,O;R$0,O;n	NE,K,Y,O;n	NE,g,K,I;E	O,K;J	K,V,H;C	T,F;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn27470(SB)
C	m+0(FP),G
C	32(G),K
A	l0+8(FP),F
A	l1+12(FP),H
A	84a,I;a1:R$0,I;Ac	a0
L(M)

TEXT ·Fn27496(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;W(I)(K),O;AU$7,O;s	a0
C	G,m+0(FP)
C$8,H;U	a4;a0:C	I,64a;C	K,56a;A(I)(K),G;A	G,48a;C$8,F;Q F,gcasmdivs84;AQ$1,F;z gcasmdivs84;Ak F,G,G;B gcasmdivd84;gcasmdivs84:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd84:
A	l0+8(FP),H
E	H,H;C	64a,I;A(I)(H),K;J	G,K,K;A	48a,O;c	G<<3,O,T;P	T,a1;E	K,G;C$-128,F;Z	F,(I)(G);U	a2;a1:E	K,F;W(I)(F),K;C$7,V;c	T,V,T;A	T,V;q$31,V,V;C$1,X;Af	V,X,V;A	V,V;q$31,T,T;NEG	T,T;C$-2,X;Ah	T,X,T;q	K,T,K;Z	K,(I)(F);A(I)(H),F;J	G,F,G;E	G,G;W(I)(G),F;A	F,F;AF	V,F,F;Z	F,(I)(G);a2:J$1,O,G;C	56a,F;A	G,(I)(F)
L(M)
a3:c$1,H,I;A	I,52a;A	I,I;q$31,I,I;C$128,K;Aa	I,K,I;q$1,I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn27475(SB)
C	m+0(FP),G
A	l0+8(FP),F
A	52a,H;a4:R$0,H;Ac	a3
L(M)

TEXT ·Fn27504(SB),$96-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	I,80a;Q	H,a2
C	G,m+0(FP)
A	H,l1+12(FP)
J$4,F,H;E	H,H;C	H,72a;A(I)(H),G;A	G,68a;C$8,F;Q F,gcasmdivs72;AQ$1,F;z gcasmdivs72;Ak F,G,G;B gcasmdivd72;gcasmdivs72:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd72:
A	l0+8(FP),F
E	F,H;C	80a,I;A(I)(H),K;J	G,K,K;A	68a,O;c	G<<3,O,T;P	T,a0;E	K,K;C$-128,T;Z	T,(I)(K);U	a1;a0:C$7,V;c	T,V,T;E	K,K;W(I)(K),X;A	T,g;q$31,g,g;C$1,d;Af	g,d,g;A	g,g;q$31,T,T;NEG	T,T;C$-2,d;Ah	T,d,T;q	T,X,T;Z	T,(I)(K);A(I)(H),K;J	G,K,K;E	K,K;W(I)(K),T;A	T,T;AF	g,T,T;Z	T,(I)(K);a1:J$1,O,K;C	72a,O;A	K,(I)(O)
C	m+0(FP),G
A	l1+12(FP),H
C$7,I;C G,8a;S(F,H),16a;A I,24a;N ·Fn27476(SB)
L(M)
a2:J$4,F,H;E	H,H;C	H,72a;A(I)(H),G;A	G,64a;C$8,F;Q F,gcasmdivs276;AQ$1,F;z gcasmdivs276;Ak F,G,G;B gcasmdivd276;gcasmdivs276:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd276:
A	l0+8(FP),H
E	H,H;C	80a,I;A(I)(H),H;J	G,H,H;A	64a,K;c	G<<3,K,O;P	O,a3;E	H,G;Z	Y,(I)(G);U	a4;a3:C$7,G;c	O,G,G;E	H,F;W(I)(F),H;q$31,G,G;NEG	G,G;C$-2,O;Ah	G,O,G;q	G,H,G;Z	G,(I)(F);a4:J$1,K,G;C	72a,F;A	G,(I)(F)
L(M)

TEXT ·Fn27509(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
E	H,K;C	Y,O;U	a1;a0:C	T,O;a1:J$1,O,T;Aa$7,K,K;BE	K,a0;Q	H,a2;A	T,68a;J	F,I,K;J	K,O,O;J$1,O,F;C	H,I;C	K,H;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,T;a2:C	T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn27526(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2344(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;n	HI,I,F,F;R$7,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn2753(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;J$4,H,O;E	O,O;A(I)(O),O;R	K,O;z	a0;C	Y,I;U	a1;a0:E	F,K;A(I)(K),F;E	H,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;R$0,G;u	EQ,I;a1:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27536(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;AH	·_consts+2360(SB),(O,T);J	F,O,O;E	O,O;W(K)(O),O;J	F,T,T;E	T,T;W(K)(T),T;C	·_consts+2376(SB),V;J	F,V,F;E	F,F;W(K)(F),F;A	H,H;A	O,K;q$31,K,K;Ay	K,H,H;A	T,K;q$31,K,K;Af	K,H,H;A	H,H;A	I,I;A	F,F;q$31,F,F;Ay	F,I,F;A	F,F;J	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn27548(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$124,F;C G,8a;A F,16a;N ·gcasmFwdFn26112(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;P	G,a0;C	Y,G;U	a1;a0:A	G,76a;C	I,80a;C	G,F;C$124,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);C	80a,I;A	76a,G;a1:Q	G,a2;J$1,G,F;E	F,F
A	l0+8(FP),H
Z	H,(I)(F);E	G,F;Z	Y,(I)(F);a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn2755(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn30772(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a0
L(M)
a0:C	32(G),H
A	l0+8(FP),I
E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
J$8,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn27554(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+2384(SB),H;J	F,H,H;E	H,H;C	Y,(G)(H);C	·_consts+2392(SB),H;J	F,H,H;E	H,H;C	Y,(G)(H);C	·_consts+2400(SB),H;J	F,H,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn27557(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),V;C	·_consts+1640(SB),X;J	H,X,X;E	X,X;A(V)(X),X;J$140,X,X;E	X,X;A(V)(X),V;AG$3,V,$1,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn27556(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)

TEXT ·Fn2757(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,I;C	Y,K;C$1,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn11479(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a0
A	l0+8(FP),F
Q	F,a2;P	G,a2;A	G,68a;C	O,G;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn27573(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	Y,I;U	a1;a0:J$4,I,I;a1:R$8,I;z	a2;J	F,I,K;E	K,K;A(H)(K),K;Q	K,a0;A	I,52a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
A	52a,I;U	a0;a2:
L(M)

TEXT ·Fn27603(SB),$112-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn27604(SB)
C	m+0(FP),G
A	40(G),X;P	X,a0
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
A	l6+32(FP),K
A	l7+36(FP),O
C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn27605(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn27609(SB),$80-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
Z(G),l;R$8,O;AK	a0;C	32(G),V;J$4048,H,X;E	X,X;A(V)(X),X;E	X,X;A(V)(X),X;J$155,X,X;E	X,X;y(V)(X),V;C$1336,X;AL	X,H,I,X;q$7,V,V;C$76,g;AL	g,X,V,V;J$744,V,V;U	a1;a0:C$7192,X;J	X,F,V;a1:
C	G,m+0(FP)
A	K,l3+20(FP)
A	V,68a;C	K,F;C G,8a;A F,16a;N ·gcasmFwdFn27033(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;A	68a,K;J	G<<2,K,K;E	K,K;A(I)(K),K
A	l5+28(FP),O
J$8,O,T;E	T,T;A	K,(I)(T)
A	l4+24(FP),K
R$8,K;AK	a2
A	l1+12(FP),K
J$4048,K,T;E	T,T;A(I)(T),T;E	T,T;A(I)(T),T;J$155,T,T;E	T,T;y(I)(T),I;C$1336,T
A	l2+16(FP),V
AL	T,K,V,K;q$7,I,I;C$76,T;AL	I,K,T,I;J$136,I,I;U	a3;a2:
A	l0+8(FP),K
J$3544,K,I;a3:A	I,64a;C	H,G
A	l3+20(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn27033(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;A	64a,I;J	G<<2,I,I;E	I,I;A(H)(I),I
A	l5+28(FP),K
J$12,K,K;E	K,K;A	I,(H)(K)
L(M)

TEXT ·Fn27623(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Am$3,F,$29,I;Q	I,a0;CLZW	I,I;w$31,I,I;U	a1;a0:C	Y,I;a1:Q	I,a2;J$2,I,K;A	K,K;q$31,K,K;C$-2,O;Af	K,O,K;U	a3;a2:C	Y,K;a3:C	32(G),O;E	H,H;J	F,K,F;A	F,(O)(H);C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn27626(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;R$0,H;Ac	a0;C$32768,T;U	a1;a0:J	H<<1,I,T;c$2,T,T;E	T,T;y(O)(T),T;a1:
A	H,l1+12(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
J$40,F,V;E	V,V;y(O)(V),V;J	H<<1,I,X;E	X,X;y(O)(X),X;J$32,F,g;E	g,g;AG$8,V,$24,d;C(O)(g),O;C$32767,g;R	g,T;AK	a2;c	H,K,g;AG$6,T,$26,T;AI	d,T,T;AG$1,T,$31,T;J	g<<2,T,T;c	K,H,g;J$1,g,g;Af$2,g,g;AG$6,X,$26,X;AI	X,d,X;E	X,X;c	X>>1,g,X;c	T,V,V;E	V,V;J	X,T,T;J	V,O,O;U	a3;a2:c	K,H,g;J$1,g,g;J	g<<2,V,V;AG$6,X,$26,X;AI	X,d,X;E	X,X;c	X>>1,V,T;a3:
C	G,m+0(FP)
A	F,l0+8(FP)
J$16,F,F;C	O,H;C	T,I;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn27470(SB)
C	m+0(FP),K
C	32(K),K
A	l0+8(FP),O
J$48,O,O;E	O,O;W(K)(O),O;Q	O,a4
A	l2+16(FP),I
A	l3+20(FP),G
J	G<<1,I,F;E	F,F;y(K)(F),H;E	H,O;R$3,G;u	HI,T;J	O>>4,T,O;J$4,O,O
A	l1+12(FP),T
C	Y,V;U	a6;a4:
L(M)
a5:J$2,I,I;a6:E	I,X;y(K)(X),g;Z	T,d;R	d,V;BA	a7;C$32768,d;c	g,d,f;A	f,f;A	O,j;q$31,j,j;Ay	j,f,f;J	g,f,g;U	a8;a7:E	g,d;A	O,f;q$31,f,f;Aa	f,d,d;c	d,g,g;C$32768,d;a8:AC	g,(K)(X);J$1,V,V;c$1,G,X;R	V,X;s	a5;y(K)(F),G;R$32,H;u	LO,H;J	G,H,G;AC	G,(K)(F);U	a4

TEXT ·Fn2783(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;Z	Y,(H)(I);J$2504,F,F;C G,8a;A F,16a;N ·Fn14160(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$2520,H,F;C G,8a;A F,16a;N ·Fn14160(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$2536,H,F;C G,8a;A F,16a;N ·Fn14160(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn2784(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
J$2504,F,F;C G,8a;A F,16a;N ·gcasmFwdFn31597(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$2520,H,F;C G,8a;A F,16a;N ·gcasmFwdFn31597(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$2536,H,F;C G,8a;A F,16a;N ·gcasmFwdFn31597(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn28203(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$64,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28209(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28215(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$64,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28221(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28227(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28233(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28239(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28245(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28251(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$16,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28257(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$16,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28267(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$8,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28285(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$4,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28292(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$8,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28300(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$16,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28305(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;C	Y,G;C	Y,T;U	a1;a0:J	H<<1,F,F;J	K<<1,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;W(O)(X),X;J	I,V,g;E	g,g;W(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$1,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28317(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$64,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$256,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28323(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$256,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28329(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$64,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28335(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28341(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28347(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28353(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28359(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$64,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28365(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28371(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28381(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$16,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28399(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$8,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28406(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$16,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$16,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28414(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$32,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$32,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28419(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J	F,F,F;J	I,I,I;C	Y,G;C	Y,T;U	a1;a0:J	H<<2,F,F;J	K<<2,I,I;J$1,G,G;a1:R$8,G;z	a4;C	Y,V;U	a3;a2:J	F,V,X;E	X,X;y(O)(X),X;J	I,V,g;E	g,g;y(O)(g),g;c	g,X,X;A	X,g;w	g->31,X,X;c	g->31,X,X;J	T,X,T;J$2,V,V;a3:R$128,V;s	a2;U	a0;a4:J	T,T,G
A G,r0+24(FP)
L(M)

TEXT ·Fn28534(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$2,K;C$17527,O;C	O,T;C$17534,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn28533(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn28535(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$4,K;C$17530,O;C	O,T;C$17535,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn28533(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn28537(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$8,K;C$17531,O;C	O,T;C$17536,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn28533(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn28539(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$16,K;C$17532,O;C	O,T;C$17537,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn28533(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn28541(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C$32,K;C$17533,O;C	O,T;C$17538,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn28533(SB)
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn28543(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
BH l1+12(FP),F0
SCVTFWS	F,F1;FMULS	F0,F0,F2;BH	·gcf32_461c4000(SB),F3;FDIVS	F3,F2,F2;FMULS	F1,F2,F2;FMULS	F2,F1,F1;BH$(0.125),F2;FMULS	F1,F2,F0
BH F0,r0+16(FP)
L(M)

TEXT ·Fn28545(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),I;Q	I,a0;c$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
a0:J$4,F,I;E	I,I;A(H)(I),I;Q	I,a1;c$4,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
a1:c$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a2:
L(M)

TEXT ·Fn28552(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$32,F,I;E	I,I;A(G)(I),I;J$24,F,K;E	K,K;t(G)(K),F1;J$16,F,F;E	F,F;t(G)(F),F2;c$1,I,G;Au	H,F3;Au	G,F4;BG	F4,F3,F3;At	F2,F1,F1;AV	F1,F3,F1;AZ	F2,F1,F0
t F0,r0+16(FP)
L(M)

TEXT ·Fn28559(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;BH(I)(F),F0;J$4,H,F;E	F,F;BH(I)(F),F1;FSUBS	F1,F0,F0;FCMPS$(0.0),F0;BPL	a0;C$-1,F;U	a1;a0:u	GT,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn28576(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$40,F,V;E	V,V;A(T)(V),V;J$32,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	H,F,H;J$1,G,G;a1:R	K,G;z	a4;C	Y,d;U	a3;a2:J	H,d,f;E	f,f;W(T)(f),f;AI	f,f,j;E	f,f;E	j,j;J	X,f,X;J	g,j,g;J$1,d,d;a3:R	V,d;s	a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28577(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$44,F,V;E	V,V;A(T)(V),V;J$36,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	H,F,H;J$1,G,G;a1:R	K,G;z	a4;C	Y,d;U	a3;a2:J	H,d,f;E	f,f;W(T)(f),f;AI	f,f,j;E	f,f;E	j,j;J	X,f,X;J	g,j,g;J$1,d,d;a3:R	V,d;s	a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28578(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$48,F,V;E	V,V;A(T)(V),V;J$36,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	H,F,H;J$1,G,G;a1:R	K,G;z	a4;C	Y,d;U	a3;a2:J	H,d,f;E	f,f;W(T)(f),f;AI	f,f,j;E	f,f;E	j,j;J	X,f,X;J	g,j,g;J$1,d,d;a3:R	V,d;s	a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28581(SB),$176-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$40,F,K;E	K,K;J$32,F,O;E	O,O;J$40,H,T;E	T,T;J$32,H,H;E	H,H;J$16,F,V;E	V,V;A(I)(V),V;A	V,132a;J$24,F,V;E	V,V;A(I)(V),G;A	G,128a;A(I)(K),K;A	K,120a;A(I)(O),K;A	K,144a;A(I)(T),K;A	K,116a;A(I)(H),H;A	H,140a;C$16,F;Q F,gcasmdivs132;AQ$1,F;z gcasmdivs132;Ak F,G,G;B gcasmdivd132;gcasmdivs132:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd132:A	G,112a;A	132a,G;C$16,F;Q F,gcasmdivs148;AQ$1,F;z gcasmdivs148;Ak F,G,G;B gcasmdivd148;gcasmdivs148:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd148:A	G,104a;A	132a,H;c	G<<4,H,O;A	128a,T;A	112a,I;c	I<<4,T,K;R$0,O;Ac	a0;C	Y,F;U	a1;a0:A	K,108a;A	O,124a;c	O,H,V;A	120a,X;J	V,X,F;A	116a,X;J	V,X,I
C	m+0(FP),G
A	144a,H;A	140a,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28574(SB);C 40a,G;A	132a,H;A	112a,I;A	108a,K;A	124a,O;A	128a,T;C	G,F;A	104a,G;a1:R$0,K;Aq	a2;C	F,160a;c	K,T,V;A	120a,X;A	144a,g;AL	V,X,g,F;A	116a,X;A	140a,d;AL	V,X,d,I;c	O,H,O
C	m+0(FP),G
C	g,H;C	K,T;C	d,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28574(SB);C 40a,G;C	160a,V;J	G,V,F;A	104a,G;A	112a,I;a2:R$0,I;n	GT,I,Y,V;A	V,88a;R$0,G;n	GT,G,Y,X;A	X,148a
C	m+0(FP),G
A	144a,H;A	140a,K;A	116a,g;A	120a,d;C	Y,I;U	a4;a3:J	H<<4,d,d;J	K<<4,g,g;J$1,I,I;a4:R	V,I;z	a7;A	g,96a;A	d,100a;A	I,92a;C	Y,O;U	a6;a5:C	F,152a;A	O,136a;J	d,O,F;J	g,O,I;C$16,O;C	O,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28574(SB);C 40a,G;C	152a,V;J	G,V,F;A	136a,V;J$16,V,O
C	m+0(FP),G
A	144a,H;A	92a,I;A	140a,K;A	88a,V;A	148a,X;A	96a,g;A	100a,d;a6:Af$4,X,f;R	f,O;s	a5;U	a3;a7:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn28584(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$40,F,V;E	V,V;A(T)(V),V;J$32,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;J	H,H,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	F<<1,d,H;J$1,G,G;C	f,V;a1:R	K,G;z	a4;C	H,d;C	V,f;U	a3;a2:E	H,j;y(T)(j),j;AI	j,j,k;E	j,j;E	k,k;J	X,j,X;J	g,k,g;J$2,H,H;c$1,V,V;a3:P	V,a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28585(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$44,F,V;E	V,V;A(T)(V),V;J$36,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;J	H,H,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	F<<1,d,H;J$1,G,G;C	f,V;a1:R	K,G;z	a4;C	H,d;C	V,f;U	a3;a2:E	H,j;y(T)(j),j;AI	j,j,k;E	j,j;E	k,k;J	X,j,X;J	g,k,g;J$2,H,H;c$1,V,V;a3:P	V,a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28586(SB),$48-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$48,F,V;E	V,V;A(T)(V),V;J$36,F,F;E	F,F;A(T)(F),F;AL	K,V,F,K;J	H,K,H;J	H,H,H;R$0,O;n	GT,O,Y,K;R$0,I;n	GT,I,Y,V;C	Y,G;C	Y,X;C	Y,g;U	a1;a0:J	F<<1,d,H;J$1,G,G;C	f,V;a1:R	K,G;z	a4;C	H,d;C	V,f;U	a3;a2:E	H,j;y(T)(j),j;AI	j,j,k;E	j,j;E	k,k;J	X,j,X;J	g,k,g;J$2,H,H;c$1,V,V;a3:P	V,a2;U	a0;a4:AI	I,O,F;A	F,F;BE	F,a5;C	F,16a;C	g,24a;C	X,32a;N Hp141(SB);C	16a,F;C	32a,X;C	24a,g;a5:Aw	F,a6;Av	X,X,H;BD	F,H,H;c	H,g,H;BD	F,H,G
C G,r0+32(FP)
L(M)
a6:N	Tdiv(SB);AR$0

TEXT ·Fn28590(SB),$176-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$40,F,K;E	K,K;J$32,F,O;E	O,O;J$40,H,T;E	T,T;J$32,H,H;E	H,H;J$16,F,V;E	V,V;A(I)(V),V;A	V,132a;J$24,F,V;E	V,V;A(I)(V),G;A	G,128a;A(I)(K),K;A	K,120a;A(I)(O),K;A	K,144a;A(I)(T),K;A	K,116a;A(I)(H),H;A	H,140a;C$16,F;Q F,gcasmdivs132;AQ$1,F;z gcasmdivs132;Ak F,G,G;B gcasmdivd132;gcasmdivs132:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd132:A	G,112a;A	132a,G;C$16,F;Q F,gcasmdivs148;AQ$1,F;z gcasmdivs148;Ak F,G,G;B gcasmdivd148;gcasmdivs148:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd148:A	G,104a;A	132a,H;c	G<<4,H,O;A	128a,T;A	112a,I;c	I<<4,T,K;R$0,O;Ac	a0;C	Y,F;U	a1;a0:A	K,108a;A	O,124a;c	O,H,V;A	120a,X;J	V,X,F;A	116a,X;J	V,X,I
C	m+0(FP),G
A	144a,H;A	140a,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28589(SB);C 40a,G;A	132a,H;A	112a,I;A	108a,K;A	124a,O;A	128a,T;C	G,F;A	104a,G;a1:R$0,K;Aq	a2;C	F,160a;c	K,T,V;A	120a,X;A	144a,g;AL	V,X,g,F;A	116a,X;A	140a,d;AL	V,X,d,I;c	O,H,O
C	m+0(FP),G
C	g,H;C	K,T;C	d,K;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28589(SB);C 40a,G;C	160a,V;J	G,V,F;A	104a,G;A	112a,I;a2:R$0,I;n	GT,I,Y,V;A	V,88a;R$0,G;n	GT,G,Y,X;A	X,148a
C	m+0(FP),G
A	144a,H;A	140a,K;A	116a,g;A	120a,d;C	Y,I;U	a4;a3:J	H<<4,d,d;J	K<<4,g,g;J$1,I,I;a4:R	V,I;z	a7;A	g,96a;A	d,100a;A	I,92a;C	Y,O;U	a6;a5:C	F,152a;A	O,136a;J	d,O,F;J	g,O,I;C$16,O;C	O,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn28575(SB);C 40a,G;C	152a,V;J	G,V,F;A	136a,V;J$16,V,O
C	m+0(FP),G
A	144a,H;A	92a,I;A	140a,K;A	88a,V;A	148a,X;A	96a,g;A	100a,d;a6:Af$4,X,f;R	f,O;s	a5;U	a3;a7:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn2901(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C$1167088121787636990,I;C	I,(G)(H);E	F,F;C$-1167088121787636991,H;C	H,(G)(F)
L(M)

TEXT ·Fn29057(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$56,F,I;E	I,I;A(H)(I),K;Q	K,a0
A	F,l0+8(FP)
C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
C	48a,I;a0:A	Y,(H)(I);J$48,F,I;E	I,I;A(H)(I),K;Q	K,a1;C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;a1:A	Y,(H)(I)
L(M)

TEXT ·Fn29070(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+2128(SB),I;J	F,I,I;E	I,I;A(H)(I),I;J$68,I,I;E	I,I;W(H)(I),I;P	I,a0;C	Y,F;U	a2;a0:J$448,F,I;E	I,I;W(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:C	·_consts+2408(SB),I;J	F,I,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29081(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;C	·_consts+2416(SB),K;J	F,K,K;E	K,K;W(G)(K),K;E	H,H;A	K,(G)(H);C	·_consts+2424(SB),H;J	F,H,F;E	F,F;W(G)(F),F;E	I,H;A	F,(G)(H)
L(M)

TEXT ·Fn29090(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;P	I,a0;C	Y,F;U	a2;a0:J$16,F,I;E	I,I;W(H)(I),I;AY$0,I,a1;C	Y,F;U	a2;a1:J$32,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29093(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+2128(SB),I;J	F,I,I;E	I,I;A(H)(I),I;J$67,I,I;E	I,I;W(H)(I),I;P	I,a0;C	Y,F;U	a2;a0:J$447,F,I;E	I,I;W(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:C	·_consts+2408(SB),I;J	F,I,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29100(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
c$1,H,K;q$255,K,K;C	32(G),O;R$7,K;As	a0;C	Y,F;U	a2;a0:J	H<<2,F,H;J$216,H,H;E	H,H;A(O)(H),H;AQ$1,H;s	a1;C	Y,F;U	a2;a1:J	H<<2,F,F;J$396,F,F;E	F,F;A(O)(F),F;a2:P	F,a3;C	Y,G
A G,r0+24(FP)
L(M)
a3:J	I<<2,F,F;J$1388,F,F;E	F,F;A(O)(F),G
A G,r0+24(FP)
L(M)

TEXT ·Fn29111(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;R$0,H;Ac	a0;C$32768,T;U	a1;a0:J	H<<1,I,T;c$2,T,T;E	T,T;y(O)(T),T;a1:
A	H,l1+12(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
J$40,F,V;E	V,V;y(O)(V),V;J	H<<1,I,X;E	X,X;y(O)(X),X;J$32,F,g;E	g,g;AG$8,V,$24,d;C(O)(g),O;C$32767,g;R	g,T;AK	a2;c	H,K,g;AG$6,T,$26,T;AI	d,T,T;AG$1,T,$31,T;J	g<<2,T,T;c	K,H,g;J$1,g,g;Af$2,g,g;AG$6,X,$26,X;AI	X,d,X;E	X,X;c	X>>1,g,X;c	T,V,V;E	V,V;J	X,T,T;J	V,O,O;U	a3;a2:c	K,H,g;J$1,g,g;J	g<<2,V,V;AG$6,X,$26,X;AI	X,d,X;E	X,X;c	X>>1,V,T;a3:
C	G,m+0(FP)
A	F,l0+8(FP)
J$16,F,F;C	O,H;C	T,I;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn27470(SB)
C	m+0(FP),K
C	32(K),K
A	l0+8(FP),O
J$48,O,O;E	O,O;W(K)(O),O;Q	O,a4
A	l3+20(FP),G
c$1,G,F
A	l2+16(FP),I
J	G<<1,I,H;E	H,H;y(K)(H),O;E	O,T;R$1,F;C$1,V;n	LE,V,F,F;R$3,G;u	GT,G;J	T>>4,G,G;J$4,G,G
A	l1+12(FP),T
C	Y,V;U	a6;a4:
L(M)
a5:J$2,I,I;a6:E	I,X;y(K)(X),g;Z	T,d;R	d,V;BA	a7;C$32768,d;c	g,d,f;A	f,f;A	G,j;q$31,j,j;Ay	j,f,f;J	g,f,g;U	a8;a7:E	g,d;A	G,f;q$31,f,f;Aa	f,d,d;c	d,g,g;C$32768,d;a8:AC	g,(K)(X);J$1,V,V;R	V,F;s	a5;y(K)(H),G;R$32,O;u	LO,F;J	G,F,G;AC	G,(K)(H);U	a4

TEXT ·Fn29123(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;E	F,I;A(H)(I),K;Q	K,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
C	48a,I;a0:J$16,F,G;E	G,G;C	Y,(H)(G);J$8,F,G;E	G,G;C	Y,(H)(G);C	Y,(H)(I);a1:
L(M)

TEXT ·Fn29164(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),K;Q	K,a0
A	F,l0+8(FP)
C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),F
C	48a,I;a0:A	Y,(H)(I);E	F,I;A(H)(I),K;Q	K,a1;C	I,48a;c$4,K,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;a1:A	Y,(H)(I)
L(M)

TEXT ·Fn29165(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;E	F,F;A(I)(F),F;C	·_consts+2432(SB),O;J	H,O,H;E	H,H;W(I)(H),H;MVN	F,F;J	F,K,F;A	F,F;A	H,H;q$31,H,H;C$1,I;Af	H,I,I;A	I,I;J	I,F,F;A	F,F;Ay	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29166(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;A(I)(K),K;J$8,F,F;E	F,F;A(I)(F),F;C	·_consts+2440(SB),O;J	H,O,H;E	H,H;W(I)(H),H;MVN	F,F;J	F,K,F;A	F,F;A	H,H;q$31,H,H;C$1,I;Af	H,I,I;A	I,I;J	I,F,F;A	F,F;Ay	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29172(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	·_consts+2432(SB),K;J	K,F,K;E	K,K;W(I)(K),I;A	F,F;q$31,F,F;C$1,K;Af	F,K,F;C$1375872,K;AU	K,F;z	a0;A	H,F;c$2,I,H;A	H,H;q$31,H,H;Ay	H,F,F;U	a1;a0:C$2,K;c	I,K,I;A	I,I;q$31,I,I;Af	I,H,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29173(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	·_consts+2440(SB),K;J	K,F,K;E	K,K;W(I)(K),I;A	F,F;q$31,F,F;C$1,K;Af	F,K,F;C$2686720,K;AU	K,F;z	a0;A	H,F;c$2,I,H;A	H,H;q$31,H,H;Ay	H,F,F;U	a1;a0:C$2,K;c	I,K,I;A	I,I;q$31,I,I;Af	I,H,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29216(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+2448(SB),H;J	F,H,H;E	H,H;A(G)(H),H;P	H,a0;J$12,F,H;C	H,I;C	Y,K;U	a2;a0:J$8,F,F;E	F,F;A	Y,(G)(F)
L(M)
a1:AG$1,K,$31,O;q$1,K,T;C$-2097792136,V;w	V,O,X;E	H,g;J$1,K,K;J$4,H,H;R$0,T;n	NE,X,O,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,X;R$0,O;n	NE,X,T,O;AG$1,O,$31,T;q$1,O,O;w	V,T,V;R$0,O;n	NE,V,T,O;A	O,(G)(g);a2:R$256,K;s	a1;C	Y,H;U	a4;a3:J$4,I,I;J$1,H,H;a4:R$256,H;z	a7;J	H<<2,F,K;J$12,K,K;E	K,K;A(G)(K),K;C$1024,O;U	a6;a5:q$255,K,T;J	T<<2,F,T;J$12,T,T;E	T,T;A(G)(T),T;E	K,V;w	V>>8,T,K;J	O,I,T;E	T,T;A	K,(G)(T);J$1024,O,O;a6:R$8192,O;s	a5;U	a3;a7:C	·_consts+2448(SB),H;J	F,H,H;E	H,H;C$1,I;A	I,(G)(H);U	a0

TEXT ·Fn29236(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$11,F;AK	a0;C	32(G),H;C	·_consts+2456(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29260(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$112,F,I;E	I,I;A	H,(G)(I);C	·_consts+2464(SB),I;J	H,I,I;E	I,I;A(G)(I),I;J$116,F,K;E	K,K;A	I,(G)(K);J$92,F,I;E	I,I;C$1,K;A	K,(G)(I);C	·_consts+2472(SB),I;J	H,I,H;E	H,H;A(G)(H),H;J$120,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn29289(SB),$112-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
Z(G),l;C	T,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn29291(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a5;C	32(T),K
A	l6+32(FP),O
E	O,O;A	G,(K)(O);A	80(T),O;c$16,O,V;A	V,80(T)
A	l4+24(FP),V
J$8,V,X;E	X,X;W(K)(X),X;R$4,X;s	a0;C	Y,F;U	a4;a0:J$24,V,g;E	g,g;J$12,V,d;E	d,d
A	l2+16(FP),f
J$2,f,j;E	j,j;y(K)(j),j;E	V,k;A(K)(k),k;J$2,k,r;E	r,r;y(K)(r),r;c	r,j,j;c$2,O,r;E	r,r;E	f,f;E	k,k;c$4,O,v;E	v,v;AC	j,AA;w	AA->15,j,AD;A(K)(g),g;A(K)(d),H;AC	j,(K)(r);y(K)(f),d;y(K)(k),f;c	f,d,d;AC	d,f;w	f->15,d,j;AC	d,(K)(v);c	AA->15,AD,K;c	f->15,j,d;Q	X,a3;R$1,X;s	a1;AC	K,F;AC	d,H;J	F,H,F;Am$2,F,$30,F;U	a4;a1:R$3,X;s	a2;AC	K,H;AC	d,I;J	H,I,H;Am$3,H,$29,F;U	a4;a2:C	Y,F;U	a4;a3:A	G,96a;A	O,92a;A	g,100a;c$4,O,F;J$16,V,I;C	T,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn29264(SB);A 32a,G;A	100a,K;SMULL	K,G,K;J$8192,K,K;Aa$14,K,F;A	96a,G;A	92a,O
C	m+0(FP),T
a4:A	O,80(T);J	G,F,G
A G,r0+40(FP)
L(M)
a5:C	Y,G
A G,r0+40(FP)
L(M)

TEXT ·Fn29292(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;J$16,F,F;E	F,F;A(I)(F),F;E	H,O;AC(I)(O),O;J$2,H,H;E	H,H;AC(I)(H),H;Am$3,O,$29,I;AL	F,K,I,F;A	H,H;J	H->3,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29318(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$2,F,K;E	K,K;AC(I)(K),K;J$2,H,O;E	O,O;AC(I)(O),O;c	O,K,K;E	F,F;AC(I)(F),F;E	H,H;AC(I)(H),H;c	H,F,F;AI	K,K,H;AL	F,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29342(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;y(G)(H),I;J$2,F,F;E	F,F;y(G)(F),F;An$3,I,$16,I;q$65528,I,I;AF	F<<19,I,F;A	F,(G)(H)
L(M)

TEXT ·Fn29381(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2480(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;n	HI,I,F,F;R$7,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29391(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;AH	·_consts+2496(SB),(O,T);J	F,O,O;E	O,O;W(K)(O),O;J	F,T,T;E	T,T;W(K)(T),T;C	·_consts+2512(SB),V;J	F,V,F;E	F,F;W(K)(F),F;A	H,H;A	O,K;q$31,K,K;Ay	K,H,H;A	T,K;q$31,K,K;Af	K,H,H;A	H,H;A	I,I;A	F,F;q$31,F,F;Ay	F,I,F;A	F,F;J	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn29400(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),K;Q	K,a1;J$20,F,K;E	K,K;A(H)(K),O;Q	O,a0
C	G,m+0(FP)
C	I,40a;C	K,48a;c$4,O,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	40a,I;C	48a,K;a0:A	Y,(H)(I);A	Y,(H)(K);a1:
L(M)

TEXT ·Fn29431(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;E	F,O;A(K)(O),O;J$236,O,O;E	O,O;A(K)(O),O;A	O,80a;E	O,T;C	·_consts+2520(SB),V;J	F,V,V;E	V,V;W(K)(V),I;A(K)(T),K;A	K,76a;A	I,72a;C$-1,F;U	a1;a0:C	K,G;A	72a,I;A	76a,K;A	80a,O;A	84a,F;a1:C	K,T;AF	T->31,K,T;R	T,F;z	a2;J$1,F,H;A	H,84a;C	O,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn29253(SB);A 32a,G;Q	G,a2
C	m+0(FP),K
C	32(K),O;J$172,G,T;E	T,T;A(O)(T),O;R$1,O;s	a0;A	84a,G;U	a3;a2:C$-1,G;a3:
A G,r0+16(FP)
L(M)

TEXT ·Fn29438(SB),$128-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$204,H,T;E	T,T;A(O)(T),T;J$12,T,T;E	T,T;J$200,I,I;E	I,I;AH	·_consts+2528(SB),(V,X);J	H,V,V;E	V,V;J	H,X,X;E	X,X;A(O)(I),I;t(O)(V),F1;t(O)(X),F2;A(O)(T),T;P	T,a0;t	Y,F1;U	a6;a0:
C	G,m+0(FP)
A	K,l3+20(FP)
A	I,68a;t	F1,104a;t	F2,96a;J$32,T,I;E	I,I;t(O)(I),F0;J$8,T,I;E	I,I;t(O)(I),F1;J$184,T,I;E	I,I;t(O)(I),F2;t	F2,88a;BG	F2,F1,F1;AV	F0,F1,F0;t	F0,72a;C	K,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn29426(SB);t 24a,F0;t	72a,F1;t	88a,F2;BG	F2,F1,F1;t	·gcf64_fff0000000000000(SB),F2;Aj	F2,F0;s	a1;t	·gcf64_7ff0000000000000(SB),F2;U	a2;a1:FSQRTD	F0,F2;t	F2,F;q$9223372036854775807,F,F;t	F,F2;a2:t	F2,80a
C	m+0(FP),G
C	32(G),F
A	l3+20(FP),H
J$32,H,I;E	I,I;J$8,H,H;E	H,H;t(F)(I),F3;t(F)(H),F4;Aj$(0.0),F1;BPL	a3;t	·gcf64_beb0c6f7a0b5ed8d(SB),F0;U	a4;a3:t	·gcf64_3eb0c6f7a0b5ed8d(SB),F0;a4:t	F1,112a;AV	F3,F4,F2;AZ	F0,F1,F3;BG	F3,F2,F0;A	68a,F;Au	F,F2;t	·gcf64_4059000000000000(SB),F3;BG	F3,F2,F1;C G,8a;BK(F0,F1),16a;N ·gcasmFwdFn37887(SB);t 32a,F0;t	112a,F2;AV	F2,F0,F2;t	80a,F3;AV	F2,F3,F2;t	96a,F3;Aj	F2,F3;BMI	a5;t	F2,F3;a5:t	104a,F1;Aj	F1,F2;BMI	a6;t	F3,F1;a6:t	F1,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn29457(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$40,F,H;E	H,H;t(G)(H),F1;J$32,F,H;E	H,H;t(G)(H),F2;J$56,F,H;E	H,H;t(G)(H),F3;At	F2,F1,F1;t	·gcf64_3f847ae147ae147b(SB),F4;Aj	F2,F4;BPL	a1;J$16,F,H;E	H,H;t(G)(H),F5;t	·gcf64_3eb0c6f7a0b5ed8d(SB),F6;AZ	F2,F6,F2;BG	F2,F5,F2;t$(5.0),F5;Aj	F5,F2;BPL	a0;J$80,F,H;E	H,H;t(G)(H),F2;At	F2,F3,F2;U	a2;a0:t	F3,F2;U	a2;a1:t	F3,F2;a2:Aj	F1,F4;BPL	a3;J$16,F,H;E	H,H;t(G)(H),F4;t$(1.0),F5;At	F2,F5,F2;t	·gcf64_4059000000000000(SB),F6;AV	F2,F6,F2;t	·gcf64_bf747ae147ae147b(SB),F6;AV	F2,F6,F2;t$(-0.25),F6;AV	F1,F6,F1;BG	F4,F1,F1;AZ	F1,F5,F1;AZ	F1,F2,F1;U	a4;a3:t$(1.0),F1;a4:t$(0.75),F2;Aj	F1,F2;BMI	a5;t$(0.75),F1;a5:J$64,F,F;E	F,F;t(G)(F),F2;At	F2,F3,F2;Aj	F2,F1;BMI	a6;t	F2,F1;a6:t	F1,F0
t F0,r0+16(FP)
L(M)

TEXT ·Fn295(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$88,F,I;E	I,I;W(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;J$80,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:J$48,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn29501(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2544(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;E	F,O;A(H)(O),O;J	F,K,F;E	F,F;W(H)(F),F;J	F,O,F;J$256,F,F;E	F,F;W(H)(F),F;q$254,F,F;C$253,H;AU	H,I;u	EQ,H;R$2,F;u	EQ,F;AF	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29578(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2560(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;n	HI,I,F,F;R$7,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29608(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;C(I)(F),F;E	H,H;C(I)(H),H;AE	F,H;u	LT,F;u	GT,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29629(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;AH	·_consts+2576(SB),(I,K);J	F,I,I;E	I,I;W(H)(I),I;J	F,K,F;E	F,F;W(H)(F),F;R	I,F;n	HI,I,F,F;R$7,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29665(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$1,F,F;R$2,F;AK	a0;C	32(G),H;C	·_consts+2592(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29668(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J	H<<2,F,F;J$132,F,F;E	F,F;A(G)(F),H;q$31,I,I;NEG	I,I;C$-2,K;Ah	I,K,I;q	H,I,H;A	H,(G)(F)
L(M)

TEXT ·Fn29670(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	·_consts+2600(SB),O;J	F,O,O;E	O,O;Z	Y,(K)(O);C	·_consts+2608(SB),O;J	F,O,O;E	O,O;AC	Y,(K)(O);C$9796,K;J	K,F,F;C	Y,H;C$160,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
L(M)

TEXT ·Fn29694(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$496,F,H;E	H,H;C	Y,(G)(H);J$488,F,H;E	H,H;C	Y,(G)(H);J$480,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn29749(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;AH	·_consts+2616(SB),(O,T);J	F,O,O;E	O,O;W(K)(O),O;J	F,T,T;E	T,T;W(K)(T),T;C	·_consts+2632(SB),V;J	F,V,F;E	F,F;W(K)(F),F;A	H,H;A	O,K;q$31,K,K;Ay	K,H,H;A	T,K;q$31,K,K;Af	K,H,H;A	H,H;A	I,I;A	F,F;q$31,F,F;Ay	F,I,F;A	F,F;J	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn298(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$100,F,F;E	F,F;A(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;C	F,(G)(H)
L(M)

TEXT ·Fn29806(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;A(G)(H),H;J$4,F,I;E	I,I;A(G)(I),I;J$8,F,K;E	K,K;E(G)(K),K;Av	I,I,I;Aa	K,I,I;c	I,H,H;An$8,H,$32,H;Aa	K,H,H;J$12,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn29823(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$52,H,I;E	I,I;C$18810,K;A	K,(G)(I);J$48,H,I;E	I,I;C$18811,K;A	K,(G)(I);J$44,H,I;E	I,I;C$18812,K;A	K,(G)(I);J$40,H,H;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn29845(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;A(K)(O),T;P	T,a0;J$8,F,T;E	T,T;A	I,(K)(T);A	H,(K)(O);J$4,F,F;E	F,F;A	Y,(K)(F);a0:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn29851(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$12,F,I;E	I,I;A(H)(I),I;R$0,I;Ac	a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$80,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
a0:J$80,F,G;E	G,G;A	Y,(H)(G);a1:
L(M)

TEXT ·Fn29872(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;c$64,O,T;J$16,F,V;E	V,V;AC(K)(V),V;E	F,X;AC(K)(X),X;J	X,V,g;J$8,F,d;E	d,d;AC(K)(d),d;J$24,F,f;E	f,f;AC(K)(f),f;C$20091,j;AI	d,j,k;A	k,k;J	k->16,d,k;C$35468,r;AI	f,r,v;A	v,v;J	v->16,k,k;c$52,O,v;E	v,v;c	k,g,AA;A	AA,(K)(v);c	V,X,V;AI	d,r,X;Am$16,X,$16,X;AI	j,f,d;A	d,d;J	d->16,f,d;c	d,X,f;c$56,O,v;E	v,v;J	d,V,d;c	X,d,X;A	X,(K)(v);c$60,O,X;E	X,X;J	f,V,V;A	V,(K)(X);E	T,T;J	k,g,V;A	V,(K)(T);J$18,F,T;E	T,T;AC(K)(T),T;J$2,F,V;E	V,V;AC(K)(V),V;J	V,T,X;J$10,F,g;E	g,g;AC(K)(g),g;J$26,F,d;E	d,d;AC(K)(d),d;AI	j,g,f;A	f,f;J	f->16,g,f;AI	r,d,k;A	k,k;J	k->16,f,f;c$36,O,k;E	k,k;c	f,X,v;A	v,(K)(k);c	T,V,T;AI	r,g,V;Am$16,V,$16,V;AI	j,d,g;A	g,g;J	g->16,d,g;c	g,V,d;c$40,O,k;E	k,k;J	g,T,g;c	V,g,V;A	V,(K)(k);c$44,O,V;E	V,V;J	d,T,T;A	T,(K)(V);c$48,O,T;E	T,T;J	f,X,V;A	V,(K)(T);J$20,F,T;E	T,T;AC(K)(T),T;J$4,F,V;E	V,V;AC(K)(V),V;J	T,V,X;J$12,F,g;E	g,g;AC(K)(g),g;J$28,F,d;E	d,d;AC(K)(d),d;AI	j,g,f;A	f,f;J	f->16,g,f;AI	r,d,k;A	k,k;J	k->16,f,f;c$20,O,k;E	k,k;c	f,X,v;A	v,(K)(k);c	T,V,T;AI	r,g,V;Am$16,V,$16,V;AI	j,d,g;A	g,g;J	g->16,d,g;c	g,V,d;c$24,O,k;E	k,k;J	T,g,g;c	V,g,V;A	V,(K)(k);c$28,O,V;E	V,V;J	d,T,T;A	T,(K)(V);c$32,O,T;E	T,T;J	f,X,V;A	V,(K)(T);J$6,F,T;E	T,T;AC(K)(T),T;J$22,F,V;E	V,V;AC(K)(V),V;c	V,T,X;J$14,F,g;E	g,g;AC(K)(g),g;J$30,F,d;E	d,d;AC(K)(d),d;AI	r,g,f;Am$16,f,$16,f;AI	j,d,k;A	k,k;J	k->16,d,k;c	k,f,v;c$8,O,AA;E	AA,AA;J	X,k,k;c	f,k,f;A	f,(K)(AA);c$12,O,f;E	f,f;J	v,X,X;A	X,(K)(f);J	T,V,T;AI	j,g,V;A	V,V;J	V->16,g,V;AI	r,d,X;A	X,X;J	X->16,V,V;c$4,O,X;E	X,X;c	V,T,g;A	g,(K)(X);c$16,O,X;E	X,X;J	V,T,T;A	T,(K)(X);C	H,T;C	Y,V;U	a1;a0:J$4,V,V;J$32,H,H;a1:E	H,X;W(K)(X),g;J	V,O,d;c$64,d,f;c$48,d,k;E	k,k;A(K)(k),k;c$16,d,v;E	v,v;A(K)(v),v;AI	j,k,AA;A	AA,AA;J	AA->16,k,AA;AI	r,v,AD;A	AD,AD;J	AD->16,AA,AA;E	f,f;A(K)(f),f;c$32,d,d;E	d,d;A(K)(d),d;J	f,d,AD;J	AA,AD,AT;J$4,AT,AT;A	AT,AT;J	AT->3,g,g;J$1,H,AT;E	AT,AT;AI	r,k,k;Am$16,k,$16,k;AI	j,v,AM;A	AM,AM;J	AM->16,v,v;c	v,k,AM;c	d,f,d;J	AM,d,f;J$4,f,f;A	f,f;J$2,H,AM;E	AM,AM;J	v,d,d;c	k,d,d;J$4,d,d;A	d,d;J$3,H,k;E	k,k;c	AA,AD,v;J$4,v,v;A	v,v;R$0,g;n	GT,g,Y,g;R$255,g;C$255,AA;n	GE,AA,g,g;Z	g,(K)(X);W(K)(AT),X;J	f->3,X,X;R$0,X;n	GT,X,Y,X;R$255,X;n	GE,AA,X,X;Z	X,(K)(AT);W(K)(AM),X;J	d->3,X,X;R$0,X;n	GT,X,Y,X;R$255,X;n	GE,AA,X,X;Z	X,(K)(AM);W(K)(k),X;J	v->3,X,X;R$0,X;n	GT,X,Y,X;R$255,X;n	GE,AA,X,X;Z	X,(K)(k);R$12,V;s	a0;Q	I,a2;J$32,F,H;A	80(G),G;c$64,G,I;J$48,F,O;E	O,O;AC(K)(O),O;E	H,H;AC(K)(H),H;J	O,H,V;J$40,F,X;E	X,X;AC(K)(X),X;J$56,F,g;E	g,g;AC(K)(g),g;AI	j,X,d;A	d,d;J	d->16,X,d;AI	r,g,f;A	f,f;J	f->16,d,d;c$52,G,f;E	f,f;c	d,V,k;A	k,(K)(f);c	O,H,H;AI	r,X,O;Am$16,O,$16,O;AI	j,g,X;A	X,X;J	X->16,g,X;c	X,O,g;c$56,G,f;E	f,f;J	H,X,X;c	O,X,O;A	O,(K)(f);c$60,G,O;E	O,O;J	g,H,H;A	H,(K)(O);E	I,H;J	d,V,I;A	I,(K)(H);J$50,F,H;E	H,H;AC(K)(H),H;J$34,F,I;E	I,I;AC(K)(I),I;J	H,I,O;J$42,F,V;E	V,V;AC(K)(V),V;J$58,F,X;E	X,X;AC(K)(X),X;AI	j,V,g;A	g,g;J	g->16,V,g;AI	r,X,d;A	d,d;J	d->16,g,g;c$36,G,d;E	d,d;c	g,O,f;A	f,(K)(d);c	H,I,H;AI	r,V,I;Am$16,I,$16,I;AI	j,X,V;A	V,V;J	V->16,X,V;c	V,I,X;c$40,G,d;E	d,d;J	H,V,V;c	I,V,I;A	I,(K)(d);c$44,G,I;E	I,I;J	X,H,H;A	H,(K)(I);c$48,G,H;E	H,H;J	g,O,I;A	I,(K)(H);J$52,F,H;E	H,H;AC(K)(H),H;J$36,F,I;E	I,I;AC(K)(I),I;J	H,I,O;J$44,F,V;E	V,V;AC(K)(V),V;J$60,F,X;E	X,X;AC(K)(X),X;AI	j,V,g;A	g,g;J	g->16,V,g;AI	r,X,d;A	d,d;J	d->16,g,g;c$20,G,d;E	d,d;c	g,O,f;A	f,(K)(d);c	H,I,H;AI	r,V,I;Am$16,I,$16,I;AI	j,X,V;A	V,V;J	V->16,X,V;c	V,I,X;c$24,G,d;E	d,d;J	H,V,V;c	I,V,I;A	I,(K)(d);c$28,G,I;E	I,I;J	X,H,H;A	H,(K)(I);c$32,G,H;E	H,H;J	g,O,I;A	I,(K)(H);J$38,F,H;E	H,H;AC(K)(H),H;J$54,F,I;E	I,I;AC(K)(I),I;c	I,H,O;J$46,F,V;E	V,V;AC(K)(V),V;J$62,F,F;E	F,F;AC(K)(F),F;AI	r,V,X;Am$16,X,$16,X;AI	j,F,g;A	g,g;J	g->16,F,g;c	g,X,d;c$8,G,f;E	f,f;J	O,g,g;c	X,g,X;A	X,(K)(f);c$12,G,X;E	X,X;J	d,O,O;A	O,(K)(X);J	H,I,H;AI	j,V,I;A	I,I;J	I->16,V,I;AI	r,F,F;A	F,F;J	F->16,I,F;c$4,G,I;E	I,I;c	F,H,O;A	O,(K)(I);c$16,G,I;E	I,I;J	F,H,F;A	F,(K)(I);J$4,T,F;C	Y,H;U	a4;a2:
L(M)
a3:J$4,H,H;J$32,F,F;a4:E	F,I;W(K)(I),O;J	H,G,T;c$64,T,V;c$48,T,X;E	X,X;A(K)(X),X;c$16,T,g;E	g,g;A(K)(g),g;AI	j,X,d;A	d,d;J	d->16,X,d;AI	r,g,f;A	f,f;J	f->16,d,d;E	V,V;A(K)(V),V;c$32,T,T;E	T,T;A(K)(T),T;J	T,V,f;J	d,f,k;J$4,k,k;A	k,k;J	k->3,O,O;J$1,F,k;E	k,k;AI	r,X,X;Am$16,X,$16,X;AI	j,g,v;A	v,v;J	v->16,g,g;c	g,X,v;c	T,V,T;J	v,T,V;J$4,V,V;A	V,V;J$2,F,v;E	v,v;J	g,T,T;c	X,T,T;J$4,T,T;A	T,T;J$3,F,X;E	X,X;c	d,f,g;J$4,g,g;A	g,g;R$0,O;n	GT,O,Y,O;R$255,O;n	GE,AA,O,O;Z	O,(K)(I);W(K)(k),I;J	V->3,I,I;R$0,I;n	GT,I,Y,I;R$255,I;n	GE,AA,I,I;Z	I,(K)(k);W(K)(v),I;J	T->3,I,I;R$0,I;n	GT,I,Y,I;R$255,I;n	GE,AA,I,I;Z	I,(K)(v);W(K)(X),I;J	g->3,I,I;R$0,I;n	GT,I,Y,I;R$255,I;n	GE,AA,I,I;Z	I,(K)(X);R$12,H;s	a3;U	a2

TEXT ·Fn29881(SB),$32-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),G;AH	·_consts+2640(SB),(V,X);AH	·_consts+2656(SB),(g,d);A(G)(V),V;A(G)(X),X;A(G)(g),g;A(G)(d),d;C$9,f;U	a1;a0:J$1,F,F;a1:c	I<<1,F,j;E	j,j;W(G)(j),k;J	F,I,r;E	r,r;W(G)(r),v;c	v,k,AA;J	d,AA,AD;E	AD,AD;W(G)(AD),AD;c	I,F,AT;E	AT,AT;W(G)(AT),AM;E	F,AJ;W(G)(AJ),AO;c	AO,AM,AN;J	d,AN,AN;E	AN,AN;W(G)(AN),AN;J	K,K,AW;AF$1,AW,AW;J	AN<<2,AD,AD;R	AW,AD;Ac	a5;c	I<<2,F,AD;E	AD,AD;W(G)(AD),AD;c	I<<2,I,AN;J	F,AN,AN;E	AN,AN;W(G)(AN),Ad;c	Ad,AD,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;BB	a5;c	k,Ad,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;Ag	a5;c	AM,k,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;Ag	a5;A	AW,20a;J	I<<1,I,AB;J	F,AB,AB;E	AB,AB;W(G)(AB),AB;J	I<<1,F,AW;E	AW,AW;W(G)(AW),H;c	H,AB,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	v,H,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	AO,v,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	AM,AO,O;J	g,AA,AA;E	AA,AA;Z(G)(AA),AA;J	O<<1,O,O;R	AD,T;u	GE,AD;R	AB,T;u	HS,AB;AU	AD,AB;s	a2;J	AA,O,H;J$4,H,O;A	O,O;J	O->3,V,O;E	O,O;Z(G)(O),O;J$3,H,H;A	H,H;J	H->3,V,H;E	H,H;Z(G)(H),H;J	AM,X,j;J	H,j,H;E	H,H;W(G)(H),H;Z	H,(G)(AT);c	O,AO,H;J	H,X,H;E	H,H;W(G)(H),H;Z	H,(G)(AJ);U	a3;a2:J	g,O,O;J	AA,O,O;E	O,O;Z(G)(O),O;C	O,AA;J	AA<<3,AA,AD;J$63,AD,AD;A	AD,AD;J	AD->7,X,AB;J	Ad,AB,Ad;E	Ad,Ad;W(G)(Ad),Ad;Z	Ad,(G)(AN);Az$1,O,$8,O;J	O<<3,O,O;J$62,O,O;A	O,O;J	O->7,X,AN;J	k,AN,k;E	k,k;W(G)(k),k;Z	k,(G)(j);C$27,j;AI	AA,j,k;J$63,k,k;A	k,k;J	k->7,X,AA;J	AM,AA,AA;E	AA,AA;W(G)(AA),AA;Z	AA,(G)(AT);c	k->7,AO,k;J	X,k,k;E	k,k;W(G)(k),k;Z	k,(G)(AJ);c	O->7,v,O;J	X,O,O;E	O,O;W(G)(O),O;Z	O,(G)(r);c	AD->7,H,H;J	X,H,H;E	H,H;W(G)(H),H;Z	H,(G)(AW);a3:
A	l4+24(FP),O
a4:
A	l1+12(FP),H
A	20a,AW;a5:c$1,f,f;R$1,f;AK	a0;AH	·_consts+2640(SB),(F,K);AH	·_consts+2656(SB),(V,X);A(G)(F),F;A(G)(K),K;A(G)(V),V;A(G)(X),X;C$9,g;U	a7;a6:J$1,H,H;a7:c	I<<1,H,d;E	d,d;W(G)(d),f;J	H,I,j;E	j,j;W(G)(j),k;c	k,f,r;J	X,r,v;E	v,v;W(G)(v),v;c	I,H,AA;E	AA,AA;W(G)(AA),AD;E	H,AT;W(G)(AT),AM;c	AM,AD,AJ;J	X,AJ,AJ;E	AJ,AJ;W(G)(AJ),AJ;J	AJ<<2,v,v;R	AW,v;Ac	aa;c	I<<2,H,v;E	v,v;W(G)(v),v;c	I<<2,I,AJ;J	H,AJ,AJ;E	AJ,AJ;W(G)(AJ),AO;c	AO,v,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;BB	aa;c	f,AO,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;Ag	aa;c	AD,f,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;Ag	aa;J	I<<1,I,AN;J	H,AN,AN;E	AN,AN;W(G)(AN),AN;J	I<<1,H,Ad;E	Ad,Ad;W(G)(Ad),AB;c	AB,AN,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	k,AB,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	AM,k,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	AD,AM,O;J	V,r,r;E	r,r;Z(G)(r),r;J	O<<1,O,O;R	v,T;u	GE,v;R	AN,T;u	HS,AN;AU	v,AN;s	a8;J	r,O,O;J$4,O,d;A	d,d;J	d->3,F,d;E	d,d;Z(G)(d),d;J$3,O,O;A	O,O;J	O->3,F,O;E	O,O;Z(G)(O),O;J	AD,K,f;J	O,f,O;E	O,O;W(G)(O),O;Z	O,(G)(AA);c	d,AM,O;J	O,K,O;E	O,O;W(G)(O),O;Z	O,(G)(AT);U	a9;a8:J	V,O,O;J	r,O,O;E	O,O;Z(G)(O),O;C	O,r;J	r<<3,r,v;J$63,v,v;A	v,v;J	v->7,K,AN;J	AO,AN,AO;E	AO,AO;W(G)(AO),AO;Z	AO,(G)(AJ);Az$1,O,$8,O;J	O<<3,O,O;J$62,O,O;A	O,O;J	O->7,K,AJ;J	f,AJ,f;E	f,f;W(G)(f),f;Z	f,(G)(d);C$27,d;AI	d,r,f;J$63,f,f;A	f,f;J	f->7,K,r;J	AD,r,r;E	r,r;W(G)(r),r;Z	r,(G)(AA);c	f->7,AM,f;J	K,f,f;E	f,f;W(G)(f),f;Z	f,(G)(AT);c	O->7,k,O;J	K,O,O;E	O,O;W(G)(O),O;Z	O,(G)(j);c	v->7,AB,O;J	K,O,O;E	O,O;W(G)(O),O;Z	O,(G)(Ad);a9:
A	l4+24(FP),O
aa:c$1,g,g;R$1,g;AK	a6;J$24,RSP,R29
L(M)

TEXT ·Fn29888(SB),$32-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),G;AH	·_consts+2640(SB),(V,X);AH	·_consts+2656(SB),(g,d);A(G)(V),V;A(G)(X),X;A(G)(g),g;A(G)(d),d;C$9,f;U	a1;a0:J	F,I,F;a1:c$2,F,j;E	j,j;W(G)(j),k;J$1,F,r;E	r,r;W(G)(r),v;c	v,k,AA;J	d,AA,AD;E	AD,AD;W(G)(AD),AD;c$1,F,AT;E	AT,AT;W(G)(AT),AM;E	F,AJ;W(G)(AJ),AO;c	AO,AM,AN;J	d,AN,AN;E	AN,AN;W(G)(AN),AN;J	K,K,AW;AF$1,AW,AW;J	AN<<2,AD,AD;R	AW,AD;Ac	a5;c$4,F,AD;E	AD,AD;W(G)(AD),AD;c$3,F,AN;E	AN,AN;W(G)(AN),Ad;c	Ad,AD,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;BB	a5;c	k,Ad,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;Ag	a5;c	AM,k,AD;J	d,AD,AD;E	AD,AD;W(G)(AD),AD;R	AD,O;Ag	a5;A	AW,20a;J$3,F,AB;E	AB,AB;W(G)(AB),AB;J$2,F,AW;E	AW,AW;W(G)(AW),H;c	H,AB,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	v,H,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	AO,v,AB;J	d,AB,AB;E	AB,AB;W(G)(AB),AB;R	AB,O;Ag	a4;c	AM,AO,O;J	g,AA,AA;E	AA,AA;Z(G)(AA),AA;J	O<<1,O,O;R	AD,T;u	GE,AD;R	AB,T;u	HS,AB;AU	AD,AB;s	a2;J	AA,O,H;J$4,H,O;A	O,O;J	O->3,V,O;E	O,O;Z(G)(O),O;J$3,H,H;A	H,H;J	H->3,V,H;E	H,H;Z(G)(H),H;J	AM,X,j;J	H,j,H;E	H,H;W(G)(H),H;Z	H,(G)(AT);c	O,AO,H;J	H,X,H;E	H,H;W(G)(H),H;Z	H,(G)(AJ);U	a3;a2:J	g,O,O;J	AA,O,O;E	O,O;Z(G)(O),O;C	O,AA;J	AA<<3,AA,AD;J$63,AD,AD;A	AD,AD;J	AD->7,X,AB;J	Ad,AB,Ad;E	Ad,Ad;W(G)(Ad),Ad;Z	Ad,(G)(AN);Az$1,O,$8,O;J	O<<3,O,O;J$62,O,O;A	O,O;J	O->7,X,AN;J	k,AN,k;E	k,k;W(G)(k),k;Z	k,(G)(j);C$27,j;AI	AA,j,k;J$63,k,k;A	k,k;J	k->7,X,AA;J	AM,AA,AA;E	AA,AA;W(G)(AA),AA;Z	AA,(G)(AT);c	k->7,AO,k;J	X,k,k;E	k,k;W(G)(k),k;Z	k,(G)(AJ);c	O->7,v,O;J	X,O,O;E	O,O;W(G)(O),O;Z	O,(G)(r);c	AD->7,H,H;J	X,H,H;E	H,H;W(G)(H),H;Z	H,(G)(AW);a3:
A	l4+24(FP),O
a4:
A	l1+12(FP),H
A	20a,AW;a5:c$1,f,f;R$1,f;AK	a0;AH	·_consts+2640(SB),(F,K);AH	·_consts+2656(SB),(V,X);A(G)(F),F;A(G)(K),K;A(G)(V),V;A(G)(X),X;C$9,g;U	a7;a6:J	H,I,H;a7:c$2,H,d;E	d,d;W(G)(d),f;J$1,H,j;E	j,j;W(G)(j),k;c	k,f,r;J	X,r,v;E	v,v;W(G)(v),v;c$1,H,AA;E	AA,AA;W(G)(AA),AD;E	H,AT;W(G)(AT),AM;c	AM,AD,AJ;J	X,AJ,AJ;E	AJ,AJ;W(G)(AJ),AJ;J	AJ<<2,v,v;R	AW,v;Ac	aa;c$4,H,v;E	v,v;W(G)(v),v;c$3,H,AJ;E	AJ,AJ;W(G)(AJ),AO;c	AO,v,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;BB	aa;c	f,AO,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;Ag	aa;c	AD,f,v;J	X,v,v;E	v,v;W(G)(v),v;R	v,O;Ag	aa;J$3,H,AN;E	AN,AN;W(G)(AN),AN;J$2,H,Ad;E	Ad,Ad;W(G)(Ad),AB;c	AB,AN,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	k,AB,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	AM,k,AN;J	X,AN,AN;E	AN,AN;W(G)(AN),AN;R	AN,O;Ag	aa;c	AD,AM,O;J	V,r,r;E	r,r;Z(G)(r),r;J	O<<1,O,O;R	v,T;u	GE,v;R	AN,T;u	HS,AN;AU	v,AN;s	a8;J	r,O,O;J$4,O,d;A	d,d;J	d->3,F,d;E	d,d;Z(G)(d),d;J$3,O,O;A	O,O;J	O->3,F,O;E	O,O;Z(G)(O),O;J	AD,K,f;J	O,f,O;E	O,O;W(G)(O),O;Z	O,(G)(AA);c	d,AM,O;J	O,K,O;E	O,O;W(G)(O),O;Z	O,(G)(AT);U	a9;a8:J	V,O,O;J	r,O,O;E	O,O;Z(G)(O),O;C	O,r;J	r<<3,r,v;J$63,v,v;A	v,v;J	v->7,K,AN;J	AO,AN,AO;E	AO,AO;W(G)(AO),AO;Z	AO,(G)(AJ);Az$1,O,$8,O;J	O<<3,O,O;J$62,O,O;A	O,O;J	O->7,K,AJ;J	f,AJ,f;E	f,f;W(G)(f),f;Z	f,(G)(d);C$27,d;AI	d,r,f;J$63,f,f;A	f,f;J	f->7,K,r;J	AD,r,r;E	r,r;W(G)(r),r;Z	r,(G)(AA);c	f->7,AM,f;J	K,f,f;E	f,f;W(G)(f),f;Z	f,(G)(AT);c	O->7,k,O;J	K,O,O;E	O,O;W(G)(O),O;Z	O,(G)(j);c	v->7,AB,O;J	K,O,O;E	O,O;W(G)(O),O;Z	O,(G)(Ad);a9:
A	l4+24(FP),O
aa:c$1,g,g;R$1,g;AK	a6;J$24,RSP,R29
L(M)

TEXT ·Fn29922(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
R	H,I;z	a0;Q	K,a0;C	I,F;C	K,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);a0:
L(M)

TEXT ·Fn29929(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;c$4,H,H;E	H,H;A(I)(H),H;E	F,F;A(I)(F),F;w	F,H,I;AG$1,I,$31,I;C$2139062143,K;q	K,I,I;q	H,F,F;J	F,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29930(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;E	F,F;A(I)(F),F;w	F,H,I;AG$1,I,$31,I;C$2139062143,K;q	K,I,I;q	H,F,F;J	F,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29931(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;E	H,I;A(F)(I),I;c$4,H,H;E	H,H;A(F)(H),F;w	F,I,H;AG$1,H,$31,H;C$2139062143,K;q	K,H,H;q	F,I,F;J	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn29932(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;J$4,H,I;E	I,I;A(F)(I),I;E	H,H;A(F)(H),F;w	F,I,H;AG$1,H,$31,H;C$2139062143,K;q	K,H,H;q	F,I,F;J	F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn30015(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$63,H;BB	a0;C$63,H;a0:C	32(G),I;J	F<<6,H,F;C	·_consts+2672(SB),H;J	H,F,F;E	F,F;W(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn3002(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;A(K)(O),O;J$28,O,O;E	O,O;A(K)(O),O;Q	O,a1
C	G,m+0(FP)
E	H,T;C$2,V;C	V,(K)(T);C	I,H;C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn2999(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C$-1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn30020(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;A	80(G),T;c$64,T,V;J$16,H,X;E	X,X;AC(O)(X),X;E	H,g;AC(O)(g),g;J	g,X,d;J$8,H,f;E	f,f;AC(O)(f),f;J$24,H,j;E	j,j;AC(O)(j),j;C$20091,k;AI	f,k,r;A	r,r;J	r->16,f,r;C$35468,v;AI	j,v,AA;A	AA,AA;J	AA->16,r,r;c$52,T,AA;E	AA,AA;c	r,d,AD;A	AD,(O)(AA);c	X,g,X;AI	f,v,g;Am$16,g,$16,g;AI	k,j,f;A	f,f;J	f->16,j,f;c	f,g,j;c$56,T,AA;E	AA,AA;J	f,X,f;c	g,f,g;A	g,(O)(AA);c$60,T,g;E	g,g;J	j,X,X;A	X,(O)(g);E	V,X;J	r,d,g;A	g,(O)(X);J$18,H,X;E	X,X;AC(O)(X),X;J$2,H,g;E	g,g;AC(O)(g),g;J	g,X,d;J$10,H,f;E	f,f;AC(O)(f),f;J$26,H,j;E	j,j;AC(O)(j),j;AI	k,f,r;A	r,r;J	r->16,f,r;AI	v,j,AA;A	AA,AA;J	AA->16,r,r;c$36,T,AA;E	AA,AA;c	r,d,AD;A	AD,(O)(AA);c	X,g,X;AI	v,f,g;Am$16,g,$16,g;AI	k,j,f;A	f,f;J	f->16,j,f;c	f,g,j;c$40,T,AA;E	AA,AA;J	f,X,f;c	g,f,g;A	g,(O)(AA);c$44,T,g;E	g,g;J	j,X,X;A	X,(O)(g);c$48,T,X;E	X,X;J	r,d,g;A	g,(O)(X);J$20,H,X;E	X,X;AC(O)(X),X;J$4,H,g;E	g,g;AC(O)(g),g;J	X,g,d;J$12,H,f;E	f,f;AC(O)(f),f;J$28,H,j;E	j,j;AC(O)(j),j;AI	k,f,r;A	r,r;J	r->16,f,r;AI	v,j,AA;A	AA,AA;J	AA->16,r,r;c$20,T,AA;E	AA,AA;c	r,d,AD;A	AD,(O)(AA);c	X,g,X;AI	v,f,g;Am$16,g,$16,g;AI	k,j,f;A	f,f;J	f->16,j,f;c	f,g,j;c$24,T,AA;E	AA,AA;J	X,f,f;c	g,f,g;A	g,(O)(AA);c$28,T,g;E	g,g;J	j,X,X;A	X,(O)(g);c$32,T,X;E	X,X;J	r,d,g;A	g,(O)(X);J$6,H,X;E	X,X;AC(O)(X),X;J$22,H,g;E	g,g;AC(O)(g),g;c	g,X,d;J$14,H,f;E	f,f;AC(O)(f),f;J$30,H,j;E	j,j;AC(O)(j),j;AI	v,f,r;Am$16,r,$16,r;AI	k,j,AA;A	AA,AA;J	AA->16,j,AA;c	AA,r,AD;c$8,T,AT;E	AT,AT;J	d,AA,AA;c	r,AA,r;A	r,(O)(AT);c$12,T,r;E	r,r;J	AD,d,d;A	d,(O)(r);J	X,g,X;AI	k,f,g;A	g,g;J	g->16,f,g;AI	v,j,d;A	d,d;J	d->16,g,g;c$4,T,d;E	d,d;c	g,X,f;A	f,(O)(d);c$16,T,T;E	T,T;J	g,X,X;A	X,(O)(T);C	Y,T;U	a1;a0:J$32,T,T;J$4,V,V;a1:J	T,I,X;J	T,F,g;E	g,d;W(O)(d),d;J$16,V,f;E	f,f;A(O)(f),f;J$48,V,j;E	j,j;A(O)(j),j;AI	k,f,r;A	r,r;J	r->16,f,r;AI	v,j,AA;A	AA,AA;J	AA->16,r,r;E	V,AA;A(O)(AA),AA;J$32,V,AD;E	AD,AD;A(O)(AD),AD;J	AA,AD,AT;J	r,AT,AM;J$4,AM,AM;A	AM,AM;J	AM->3,d,d;E	X,AM;J$1,g,AJ;E	AJ,AJ;AI	v,f,f;Am$16,f,$16,f;AI	k,j,AO;A	AO,AO;J	AO->16,j,j;c	j,f,AO;c	AD,AA,AA;J	AO,AA,AD;J$4,AD,AD;A	AD,AD;J$1,X,AO;E	AO,AO;J$2,g,AN;E	AN,AN;J	j,AA,j;c	f,j,f;J$4,f,f;A	f,f;J$2,X,j;E	j,j;J$3,g,g;E	g,g;c	r,AT,r;J$4,r,r;A	r,r;J$3,X,X;E	X,X;R$0,d;n	GT,d,Y,d;R$255,d;C$255,AA;n	GE,AA,d,d;Z	d,(O)(AM);W(O)(AJ),d;J	AD->3,d,d;R$0,d;n	GT,d,Y,d;R$255,d;n	GE,AA,d,d;Z	d,(O)(AO);W(O)(AN),d;J	f->3,d,d;R$0,d;n	GT,d,Y,d;R$255,d;n	GE,AA,d,d;Z	d,(O)(j);W(O)(g),g;J	r->3,g,g;R$0,g;n	GT,g,Y,g;R$255,g;n	GE,AA,g,g;Z	g,(O)(X);R$96,T;s	a0;Q	K,a2;J$32,H,K;A	80(G),G;c$64,G,T;J$48,H,V;E	V,V;AC(O)(V),V;E	K,K;AC(O)(K),K;J	V,K,X;J$40,H,g;E	g,g;AC(O)(g),g;J$56,H,d;E	d,d;AC(O)(d),d;AI	k,g,f;A	f,f;J	f->16,g,f;AI	v,d,j;A	j,j;J	j->16,f,f;c$52,G,j;E	j,j;c	f,X,r;A	r,(O)(j);c	V,K,K;AI	v,g,V;Am$16,V,$16,V;AI	k,d,g;A	g,g;J	g->16,d,g;c	g,V,d;c$56,G,j;E	j,j;J	K,g,g;c	V,g,V;A	V,(O)(j);c$60,G,V;E	V,V;J	d,K,K;A	K,(O)(V);E	T,K;J	f,X,V;A	V,(O)(K);J$50,H,K;E	K,K;AC(O)(K),K;J$34,H,V;E	V,V;AC(O)(V),V;J	K,V,X;J$42,H,g;E	g,g;AC(O)(g),g;J$58,H,d;E	d,d;AC(O)(d),d;AI	k,g,f;A	f,f;J	f->16,g,f;AI	v,d,j;A	j,j;J	j->16,f,f;c$36,G,j;E	j,j;c	f,X,r;A	r,(O)(j);c	K,V,K;AI	v,g,V;Am$16,V,$16,V;AI	k,d,g;A	g,g;J	g->16,d,g;c	g,V,d;c$40,G,j;E	j,j;J	K,g,g;c	V,g,V;A	V,(O)(j);c$44,G,V;E	V,V;J	d,K,K;A	K,(O)(V);c$48,G,K;E	K,K;J	f,X,V;A	V,(O)(K);J$52,H,K;E	K,K;AC(O)(K),K;J$36,H,V;E	V,V;AC(O)(V),V;J	K,V,X;J$44,H,g;E	g,g;AC(O)(g),g;J$60,H,d;E	d,d;AC(O)(d),d;AI	k,g,f;A	f,f;J	f->16,g,f;AI	v,d,j;A	j,j;J	j->16,f,f;c$20,G,j;E	j,j;c	f,X,r;A	r,(O)(j);c	K,V,K;AI	v,g,V;Am$16,V,$16,V;AI	k,d,g;A	g,g;J	g->16,d,g;c	g,V,d;c$24,G,j;E	j,j;J	K,g,g;c	V,g,V;A	V,(O)(j);c$28,G,V;E	V,V;J	d,K,K;A	K,(O)(V);c$32,G,K;E	K,K;J	f,X,V;A	V,(O)(K);J$38,H,K;E	K,K;AC(O)(K),K;J$54,H,V;E	V,V;AC(O)(V),V;c	V,K,X;J$46,H,g;E	g,g;AC(O)(g),g;J$62,H,H;E	H,H;AC(O)(H),H;AI	v,g,d;Am$16,d,$16,d;AI	k,H,f;A	f,f;J	f->16,H,f;c	f,d,j;c$8,G,r;E	r,r;J	X,f,f;c	d,f,d;A	d,(O)(r);c$12,G,d;E	d,d;J	j,X,X;A	X,(O)(d);J	K,V,K;AI	k,g,V;A	V,V;J	V->16,g,V;AI	v,H,H;A	H,H;J	H->16,V,H;c$4,G,V;E	V,V;c	H,K,X;A	X,(O)(V);c$16,G,G;E	G,G;J	H,K,H;A	H,(O)(G);C	Y,G;U	a4;a2:
L(M)
a3:J$32,G,G;J$4,T,T;a4:J	G,I,H;J$4,H,K;J	G,F,V;J$4,V,X;E	X,X;W(O)(X),X;J$16,T,g;E	g,g;A(O)(g),g;J$48,T,d;E	d,d;A(O)(d),d;AI	k,g,f;A	f,f;J	f->16,g,f;AI	v,d,j;A	j,j;J	j->16,f,f;E	T,j;A(O)(j),j;J$32,T,r;E	r,r;A(O)(r),r;J	r,j,AD;J	f,AD,AT;J$4,AT,AT;A	AT,AT;J	AT->3,X,X;E	K,K;J$5,V,AT;E	AT,AT;AI	v,g,g;Am$16,g,$16,g;AI	k,d,AM;A	AM,AM;J	AM->16,d,d;c	d,g,AM;c	r,j,j;J	AM,j,r;J$4,r,r;A	r,r;J$5,H,AM;E	AM,AM;J$6,V,AJ;E	AJ,AJ;J	d,j,d;c	g,d,g;J$4,g,g;A	g,g;J$6,H,d;E	d,d;J$7,V,V;E	V,V;c	f,AD,f;J$4,f,f;A	f,f;J$7,H,H;E	H,H;R$0,X;n	GT,X,Y,X;R$255,X;n	GE,AA,X,X;Z	X,(O)(K);W(O)(AT),K;J	r->3,K,K;R$0,K;n	GT,K,Y,K;R$255,K;n	GE,AA,K,K;Z	K,(O)(AM);W(O)(AJ),K;J	g->3,K,K;R$0,K;n	GT,K,Y,K;R$255,K;n	GE,AA,K,K;Z	K,(O)(d);W(O)(V),K;J	f->3,K,K;R$0,K;n	GT,K,Y,K;R$255,K;n	GE,AA,K,K;Z	K,(O)(H);R$96,G;s	a3;U	a2

TEXT ·Fn30022(SB),$416-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;C	K,400a;J$6,I,O;E	O,O;y(K)(O),O;A	O,28a;J$98,F,T;E	T,T;W(K)(T),T;J$96,F,V;E	V,V;W(K)(V),V;J	T,V,X;J$99,F,g;E	g,g;W(K)(g),g;J$97,F,d;E	d,d;W(K)(d),d;J	g,d,f;c	f,X,j;J$34,F,k;E	k,k;W(K)(k),k;J$32,F,r;E	r,r;W(K)(r),r;J	k,r,v;J$35,F,AA;E	AA,AA;W(K)(AA),AA;J$33,F,AD;E	AD,AD;W(K)(AD),AD;J	AA,AD,AT;c	AT,v,AM;A	AM,24a;J	j,AM,j;A	j,20a;J$66,F,AJ;E	AJ,AJ;W(K)(AJ),AJ;J$64,F,AO;E	AO,AO;W(K)(AO),AO;J	AJ,AO,AN;A	AN,16a;J$67,F,AW;E	AW,AW;W(K)(AW),AW;J$65,F,Ad;E	Ad,Ad;W(K)(Ad),Ad;J	AW,Ad,AB;c	AB,AN,G;J$2,F,O;E	O,O;W(K)(O),O;E	F,H;W(K)(H),H;J	O,H,AM;J$3,F,AN;E	AN,AN;W(K)(AN),AN;J$1,F,F;E	F,F;W(K)(F),F;J	AN,F,K;A	K,208a;c	K,AM,K;J	G,K,G;A	G,204a;J	j,G,G;A	G,200a;A	G,G;C	G,392a;J$4,I,G;A	G,220a;c	T,V,T;c	g,d,V;J	g,T,g;c	d,g,G;c	k,r,k;c	AA,AD,r;J	k,AA,AA;c	AD,AA,AA;J	G,AA,AD;c	AJ,AO,AJ;c	AW,Ad,AO;J	AJ,AW,AW;c	Ad,AW,G;c	O,H,H;c	AN,F,O;J	H,AN,AN;c	F,AN,F;J	G,F,AN;J	AD,AN,G;A	G,196a;A	G,G;C	G,384a;J	T,V,T;J	k,r,V;J	T,V,k;J	AJ,AO,r;J	H,O,H;J	r,H,O;J	k,O,AJ;A	AJ,152a;A	AJ,AO;C	AO,376a;E	I,AJ;C	AJ,368a;J	X,f,AO;J	v,AT,v;J	AO,v,AT;A	AT,148a;A	16a,AJ;J	AJ,AB,G;A	208a,j;J	AM,j,j;J	G,j,AM;A	AM,144a;c	AO,v,AJ;c	G,j,j;J	AJ,j,AJ;A	AJ,140a;A	AJ,G;C	G,360a;J	j,AO,j;c	v,j,j;A	j,136a;A	j,v;C	v,352a;c	AT,AM,AO;A	AO,132a;A	AO,AO;C	AO,344a;c	T,V,AO;c	r,H,H;J	AO,H,r;A	r,128a;A	r,AO;C	AO,336a;J	H,T,H;c	V,H,H;A	H,184a;A	H,T;C	T,328a;J$26,I,V;A	V,216a;c	k,O,O;A	O,180a;A	O,k;C	k,320a;J$12,I,O;E	O,O;C	400a,k;y(k)(O),O;A	O,80a;J	AA,d,d;c	g,d,AA;J	F,Ad,F;c	AW,F,F;J	AA,F,AA;A	AA,176a;A	AA,AW;C	AW,312a;J	F,g,F;c	d,F,F;A	F,172a;A	F,g;C	g,304a;c	AD,AN,d;A	d,168a;A	d,AD;C	AD,296a;J$14,I,AN;A	AN,212a;A	24a,Ad;J	Ad,f,f;c	X,f,Ad;J	K,AB,K;A	16a,AB;c	AB,K,K;J	Ad,K,Ad;A	Ad,164a;A	Ad,AB;C	AB,288a;J	K,X,K;c	f,K,K;A	K,160a;A	K,X;C	X,280a;A	204a,f;A	20a,K;c	K,f,K;A	K,156a;A	K,f;C	f,272a
A	l1+12(FP),K
J$98,K,f;E	f,f;W(k)(f),f;J$96,K,X;E	X,X;W(k)(X),X;J	f,X,Ad;J$99,K,AB;E	AB,AB;W(k)(AB),AB;J$97,K,d;E	d,d;W(k)(d),d;J	AB,d,AD;c	AD,Ad,F;J$34,K,g;E	g,g;W(k)(g),g;J$32,K,AA;E	AA,AA;W(k)(AA),AA;J	g,AA,AW;J$35,K,H;E	H,H;W(k)(H),H;J$33,K,T;E	T,T;W(k)(T),T;J	H,T,r;c	r,AW,AO;A	AO,192a;J	F,AO,F;A	F,188a;J$66,K,j;E	j,j;W(k)(j),j;J$64,K,v;E	v,v;W(k)(v),v;J	j,v,G;A	G,108a;J$67,K,AJ;E	AJ,AJ;W(k)(AJ),AJ;J$65,K,AT;E	AT,AT;W(k)(AT),AT;J	AJ,AT,AM;A	AM,104a;c	AM,G,O;J$2,K,AO;E	AO,AO;W(k)(AO),AO;E	K,AN;W(k)(AN),AN;J	AO,AN,V;A	V,100a;J$3,K,G;E	G,G;W(k)(G),G;J$1,K,K;E	K,K;W(k)(K),K;J	G,K,AM;c	AM,V,V;A	V,96a;J	O,V,O;A	O,92a;J	F,O,F;A	F,88a;A	F,F;C	F,264a;E	220a,F;y(k)(F),F;A	F,72a;c	f,X,X;c	AB,d,f;J	AB,X,AB;c	d,AB,F;c	g,AA,g;c	H,T,AA;J	g,H,H;c	T,H,H;J	F,H,F;c	j,v,T;c	AJ,AT,j;J	T,AJ,v;c	AT,v,AJ;c	AO,AN,AO;c	G,K,AN;J	AO,G,G;c	K,G,K;J	AJ,K,AJ;J	F,AJ,G;A	G,120a;A	G,G;C	G,256a;J$2,I,G;E	G,G;y(k)(G),G;A	G,68a;J	X,f,X;J	g,AA,g;J	X,g,f;J	T,j,T;J	AO,AN,j;J	T,j,AA;J	f,AA,AO;A	AO,116a;A	AO,AN;C	AN,248a;C	368a,AO;y(k)(AO),AO;A	AO,64a;J	Ad,AD,G;J	AW,r,r;J	G,r,AW;A	104a,AO;A	108a,AN;J	AN,AO,O;A	100a,AN;J	AN,AM,AM;J	O,AM,AN;J$8,I,V;E	V,V;y(k)(V),V;A	V,60a;c	G,r,V;c	O,AM,O;J	V,O,V;A	V,112a;A	V,AM;J$16,I,V;E	V,V;y(k)(V),V;J	O,G,O;c	r,O,O;A	O,r;J$24,I,G;E	G,G;y(k)(G),G;A	G,56a;c	AW,AN,G;A	G,124a;A	G,G;C	G,240a;J$10,I,G;E	G,G;y(k)(G),G;A	G,84a;c	X,g,G;c	T,j,T;J	G,T,j;A	j,G;C	G,232a;J$18,I,G;E	G,G;y(k)(G),G;J	T,X,T;c	g,T,T;A	T,X;E	216a,g;y(k)(g),g;c	f,AA,f;A	f,AA;J	H,d,H;c	AB,H,d;J	K,AT,K;c	v,K,K;J	d,K,d;A	d,v;J$20,I,AT;E	AT,AT;y(k)(AT),AT;J	AB,K,K;c	H,K,H;A	H,K;J$28,I,AB;E	AB,AB;y(k)(AB),AB;A	AB,76a;c	F,AJ,F;A	F,40a;A	F,AJ;E	212a,AB;y(k)(AB),AB;A	AB,52a;A	192a,AB;J	AB,AD,AD;c	Ad,AD,AB;A	96a,F;J	F,AO,F;A	108a,AO;c	AO,F,F;J	AB,F,AO;A	AO,36a;A	AO,AB;J$22,I,AO;E	AO,AO;y(k)(AO),AO;A	AO,48a;J	F,Ad,F;c	AD,F,F;A	F,AD;J$30,I,I;E	I,I;y(k)(I),I;A	I,44a;A	92a,k;A	188a,Ad;c	Ad,k,k;A	k,32a;A	k,Ad;C	Ad,224a;A	88a,I;C	264a,k;w	k->31,I,I;c	k->31,I,I;A	120a,k;C	256a,Ad;w	Ad->31,k,k;c	Ad->31,k,k;A	116a,Ad;C	248a,AO;w	AO->31,Ad,Ad;c	AO->31,Ad,AO;J	AW,AN,AN;A	112a,AW;w	AM->31,AW,AW;c	AM->31,AW,AM;A	60a,AW;AI	AW,AM,AM;A	64a,Ad;AL	AN,AM,Ad,AM;w	r->31,O,O;c	r->31,O,O;AL	O,AM,V,O;A	124a,r;C	240a,AM;w	AM->31,r,r;c	AM->31,r,r;A	56a,AM;AL	r,O,AM,O;A	68a,r;AL	AO,O,r,O;C	232a,AO;w	AO->31,j,j;c	AO->31,j,j;A	84a,AO;AL	j,O,AO,O;w	X->31,T,T;c	X->31,T,T;AL	T,O,G,O;w	AA->31,f,T;c	AA->31,T,T;AL	T,O,g,O;A	72a,T;AL	k,O,T,O;w	v->31,d,X;c	v->31,X,X;A	80a,d;AL	X,O,d,O;w	K->31,H,H;c	K->31,H,H;AL	H,O,AT,H;A	40a,K;w	AJ->31,K,K;c	AJ->31,K,K;A	76a,O;AL	K,H,O,H;A	28a,K;AL	I,H,K,H;A	36a,I;w	AB->31,I,I;c	AB->31,I,I;A	52a,X;AL	I,H,X,H;w	AD->31,F,F;c	AD->31,F,F;A	48a,I;AL	F,H,I,F;A	144a,H;A	148a,f;J	f,H,H;A	32a,f;C	224a,j;w	j->31,f,f;c	j->31,f,f;A	44a,j;AL	f,F,j,F;A	200a,f;C	392a,k;w	k->31,f,f;c	k->31,f,f;A	196a,k;C	384a,v;w	v->31,k,k;c	v->31,k,k;A	152a,v;C	376a,AA;w	AA->31,v,v;c	AA->31,v,v;A	140a,AA;C	360a,AD;w	AD->31,AA,AA;c	AD->31,AA,AA;AI	AW,AA,AA;AL	H,AA,Ad,H;A	136a,AA;C	352a,AD;w	AD->31,AA,AA;c	AD->31,AA,AA;AL	AA,H,V,H;A	132a,V;C	344a,AA;w	AA->31,V,V;c	AA->31,V,V;AL	V,H,AM,H;AL	v,H,r,H;A	128a,V;C	336a,r;w	r->31,V,V;c	r->31,V,V;AL	V,H,AO,H;A	184a,V;C	328a,r;w	r->31,V,V;c	r->31,V,V;AL	V,H,G,H;A	180a,V;C	320a,r;w	r->31,V,V;c	r->31,V,V;AL	V,H,g,H;AL	k,H,T,H;A	176a,T;C	312a,V;w	V->31,T,T;c	V->31,T,T;AL	T,H,d,H;A	172a,T;C	304a,V;w	V->31,T,T;c	V->31,T,T;AL	T,H,AT,H;A	168a,T;C	296a,V;w	V->31,T,T;c	V->31,T,T;AL	T,H,O,H;AL	f,H,K,H;A	164a,K;C	288a,O;w	O->31,K,K;c	O->31,K,K;AL	K,H,X,H;A	160a,K;C	280a,O;w	O->31,K,K;c	O->31,K,K;AL	K,H,I,H;A	156a,I;C	272a,K;w	K->31,I,I;c	K->31,I,I;AL	I,H,j,H;c	H,F,F;A	F,H;w	H->31,F,F;c	H->31,F,F;AG$5,F,$27,G;J$408,RSP,R29
A G,r0+24(FP)
L(M)

TEXT ·Fn30062(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$28,F,F;E	F,F;A(G)(F),F;E	F,F;W(G)(F),I;C$243,K;q	K,I,I;An$2,H,$2,H;AF	H,I,H;Z	H,(G)(F)
L(M)

TEXT ·Fn30063(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$28,F,F;E	F,F;A(G)(F),F;E	F,F;W(G)(F),I;C$239,K;q	K,I,I;An$4,H,$1,H;AF	H,I,H;Z	H,(G)(F)
L(M)

TEXT ·Fn301(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$88,F,I;E	I,I;W(H)(I),H;Q	H,a0
C	G,m+0(FP)
C	I,48a;J$80,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn30106(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;A	H,I;Aw	I,a1;Az$2,H,$32,K;C	32(G),O;C$2147418112,T;BD	I,T,I;C$4294967295,T;AE	T,K;As	a0;C	Y,G;U	a2;a0:AE$4,I;AP	a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
A	H,l1+12(FP)
Af$2,H,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),O
A	l0+8(FP),F
A	l1+12(FP),H
a2:E	F,I;A	G,(O)(I);P	G,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:J$4,F,F;E	F,F;A	H,(O)(F);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn30152(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;R$0,H;Aq	a0;E	F,K;J$12,F,O;E	O,O;J$8,F,T;E	T,T;C(I)(K),V;A(I)(O),X;A(I)(T),g;J$1,H,H;C	Y,G;U	aa;a0:C	Y,G;a1:E	F,H;J$12,F,K;E	K,K;J$8,F,O;E	O,O;C(I)(H),T;A(I)(O),V;A(I)(K),X;AS$31,X,a6;J$16,F,g;E	g,g;A(I)(g),d;J$24,F,f;E	f,f;A(I)(f),f;R	d,f;As	a2;J$7,d,F;A	F,(I)(g);E	d,F;C(I)(F),F;q$65280,F,g;Af$40,g,g;AF	F<<56,g,g;q$16711680,F,d;q$4278190080,F,f;Af$8,f,f;AF	d<<24,f,d;AF	g,d,g;Aa$40,F,d;q$65280,d,d;Aa$8,F,f;q$4278190080,f,f;Aa$24,F,F;q$16711680,F,F;AF	f,F,F;AF	F,d,F;AF	g,F,F;EXTR$8,F,T,T;C	T,(I)(H);J$56,X,X;U	a6;a2:J$20,F,f;E	f,f;A(I)(f),f;R	d,f;As	a3;J$1,d,F;A	F,(I)(g);E	d,F;W(I)(F),F;AF	T<<8,F,F;U	a5;a3:J$28,F,F;E	F,F;A(I)(F),g;Q	g,a4;C	Y,X;U	a6;a4:C$1,g;A	g,(I)(F);Af$8,T,F;a5:C	F,(I)(H);J$8,X,X;C	F,T;a6:AG$1,V,$24,F;E	X,g;Aa	g,T,d;R	d,F;AP	a7;J$1,F,d;E	d,d;Af	g,d,g;c	g,T,T;C	T,(I)(H);c	F,V,F;U	a8;a7:J$1,F,F;a8:u	LO,H;Az$0,H,$32,H;C	Y,T;c	G,T,T;CLZW	F,V;w$24,V,V;c	V,X,X;A	V,V;q$31,V,V;Af	V,F,F;c$1,F,F;A	X,(I)(K);A	F,(I)(O);R$0,H;n	NE,T,G,G
A G,r0+16(FP)
L(M)
a9:C	d,G;aa:AS$31,X,af;J$16,F,d;E	d,d;A(I)(d),f;J$24,F,j;E	j,j;A(I)(j),j;R	f,j;As	ab;J$7,f,j;A	j,(I)(d);E	f,d;C(I)(d),d;q$65280,d,f;Af$40,f,f;AF	d<<56,f,f;q$16711680,d,j;q$4278190080,d,k;Af$8,k,k;AF	j<<24,k,j;AF	f,j,f;Aa$40,d,j;q$65280,j,j;Aa$8,d,k;q$4278190080,k,k;Aa$24,d,d;q$16711680,d,d;AF	k,d,d;AF	d,j,d;AF	f,d,d;EXTR$8,d,V,V;C	V,(I)(K);J$56,X,X;U	af;ab:J$20,F,j;E	j,j;A(I)(j),j;R	f,j;As	ac;J$1,f,j;A	j,(I)(d);E	f,d;W(I)(d),d;AF	V<<8,d,V;U	ae;ac:J$28,F,d;E	d,d;A(I)(d),f;Q	f,ad;C	Y,X;U	af;ad:C$1,f;A	f,(I)(d);Af$8,V,V;ae:C	V,(I)(K);J$8,X,X;af:AG$1,g,$24,d;E	X,f;Aa	f,V,j;R	j,d;AP	ag;J$1,d,j;E	j,j;Af	f,j,f;c	f,V,V;C	V,(I)(K);c	d,g,g;U	ah;ag:J$1,d,g;ah:u	LO,d;c$2,H,f;A	f,f;q$31,f,f;Af	f,d,d;A	d,d;A	G,f;c$1,H,H;CLZW	g,j;w$24,j,j;A	j,k;q$31,k,k;Af	k,g,g;AF	d,f,d;c	j,X,X;c$1,g,g;R$1,H;AK	a9;A	X,(I)(O);A	g,(I)(T);C	d,G;U	a1

TEXT ·Fn30167(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$8,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),I
J$16,I,K;E	K,K;C	Y,(H)(K);C	48a,K;C	Y,(H)(K);E	I,I;C	Y,(H)(I);a0:
L(M)

TEXT ·Fn30174(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$8,H,O;E	O,O;A(K)(O),O;q$31,O,O;C$4,T;Af	O,T,I;Q	I,a0;E	H,O;A(K)(O),O;E	F,T;A(K)(T),H;C	O,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);a0:
L(M)

TEXT ·Fn30186(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$24,F,I;E	I,I;A(H)(I),I;J$32,F,K;E	K,K;A(H)(K),F;J	F,I,H;c$1,H,G;Q F,gcasmdivs64;AQ$1,F;z gcasmdivs64;Ak F,G,G;B gcasmdivd64;gcasmdivs64:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd64:
A	l1+12(FP),H
R	H,G;n	LT,G,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn30190(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A	Y,(H)(I);J$4,F,F;E	F,F;A(H)(F),I;P	I,a0;C$1,G;A	G,(H)(F);U	a1;a0:C$1,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn30196(SB),$16-8
D
C m+0(FP),G
C	32(G),G;C	·_consts+2680(SB),F;C$19024,H;A	H,(G)(F);C	·_consts+2688(SB),F;C$19025,H;A	H,(G)(F);C	·_consts+2696(SB),F;C$19026,H;A	H,(G)(F)
L(M)

TEXT ·Fn30210(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:R$5,H;As	a1;C	Y,F;U	a2;a1:C	32(G),I;J	H<<2,F,F;J$28,F,F;E	F,F;A(I)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn30352(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),O;Q	O,a1;J$40,O,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a3;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a2
C	G,m+0(FP)
A	F,l0+8(FP)
C	K,32a;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I
A	l0+8(FP),F
C	32a,K;U	a1;a0:
L(M)
a1:J$20,F,G;E	G,G;A	Y,(I)(G);A	Y,(I)(K)
L(M)
a2:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn30353(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),O;E	O,O;A(K)(O),K;AH	56(G),(O,T);AE	T,K;AP	a2;J	K<<4,O,K;AH(K),(K,AB);C	Ty11(SB),O;AE	O,K;s	a1
C	G,m+0(FP)
C(AB),K;C	Y,H;C$132,I;N(K)
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(K),F;J$128,G,H;E	H,H;A	Y,(F)(H)
A G,r0+16(FP)
L(M)
a1:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn30539(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$452,F,H;E	H,H;A(G)(H),H;J$60,H,I;E	I,I;A	Y,(G)(I);J$116,F,F;E	F,F;A(G)(F),F;J$68,H,H;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn30590(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$452,F,H;E	H,H;A(G)(H),H;J$312,F,I;E	I,I;A(G)(I),I;J$116,H,K;E	K,K;A	I,(G)(K);J$116,F,F;E	F,F;A(G)(F),F;J$120,H,H;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn30657(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn30658(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0
A	l0+8(FP),F
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn30658(SB)
C	m+0(FP),G
A	40(G),I;Q	I,a1;a0:
L(M)
a1:C	32(G),H
A	l0+8(FP),I
J$4,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;A	Y,(H)(I)
L(M)

TEXT ·Fn30669(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),K;J$20,K,O;E	O,O;C$49,T;A	T,(I)(O);E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a2;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a1
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn3071(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C	F,K;C	H,F;C	I,H;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3066(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2;C	K,G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C	32(H),F
A	l0+8(FP),H
J$8,H,H;E	H,H;C$1,I;A	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)
a2:C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn30723(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;C	I,64a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn37923(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0
L(M)
a0:C	32(H),G;C	64a,F;A	Y,(G)(F)
A	l0+8(FP),F
E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn30748(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$32,F,K;E	K,K;A	Y,(G)(K);J$8,F,K;E	K,K;A	Y,(G)(K);J$4,F,K;E	K,K;A	I,(G)(K);E	F,I;A	H,(G)(I);J$20,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn30789(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),G;E	F,H;A(G)(H),H;Q	H,a0;J$96,H,I;E	I,I;A(G)(I),I;Q	I,a0;J$88,H,H;E	H,H;A	F,(G)(H);a0:
L(M)
a1:
L(M)

TEXT ·Fn30807(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;E	K,K;A	Y,(T)(K);Q	H,a1
C	G,m+0(FP)
C	H,F;C$333319,H;C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn30846(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C$81,G
A G,r0+32(FP)
L(M)

TEXT ·Fn30808(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;E	K,K;A	Y,(T)(K);Q	H,a1
C	G,m+0(FP)
C	H,F;C$333312,H;C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn30846(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C$81,G
A G,r0+32(FP)
L(M)

TEXT ·Fn30818(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn30819(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$32,H,H;E	H,H;A(F)(H),I
A	l2+16(FP),K
E	K,K;A	I,(F)(K);C	Y,(F)(H);a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3082(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A	Y,(I)(K);E	F,K;C$15,O;A	O,(I)(K);C$16,F;C$12,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),F
A	l0+8(FP),H
J$8,H,H;E	H,H;A	G,(F)(H)
L(M)

TEXT ·Fn30822(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$32,F,I;E	I,I;A(H)(I),K;J$36,F,F;E	F,F;A(H)(F),F;R	K,F;As	a0;J$1,K,F;A	F,(H)(I);E	K,F;W(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn30848(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),G;J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C	Y,(G)(H);E	F,F;C	Y,(G)(F);a0:
L(M)

TEXT ·Fn30853(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$20,F,O;E	O,O;C(K)(O),O;J$20,H,T;E	T,T;C	O,(K)(T);E	F,O;A(K)(O),K;J$28,F,O;J$28,H,I;C	K,F;C	O,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn30849(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn30862(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),K;E	K,K;A(I)(K),K;J$20,F,O;E	O,O;C	O,48a;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn30730(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G;C	48a,F;A	Y,(G)(F)
L(M)

TEXT ·Fn30904(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
AY$31,H,a0;J	I,H,F;R$0,F;n	GT,F,Y,G
A G,r0+24(FP)
L(M)
a0:c	I,H,F;A	F,H;q	H->31,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn30939(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$936,F,F;E	F,F;A(I)(F),F;Q	F,af;J$24,F,K;E	K,K;A(I)(K),K;Q	K,ae;J$48,F,O;E	O,O;A(I)(O),O;R	K,O;AK	ad;J$4,K,T;J$52,F,F;E	F,F;A(I)(F),F;J	F,O,F;R	F,T;AK	ac;J$1,K,V;E	V,V;W(I)(V),V;E	K,X;W(I)(X),X;AF	X<<8,V,V;R$1,V;z	a0;R$3,V;s	a5;R$1,V;a0:s	a1;C$2,G;U	a2;a1:C$3,G;a2:J	K,G,X;J$2,X,X;R	F,X;AK	ah;R$1,V;s	a3;J$2,K,X;E	X,X;W(I)(X),X;J$3,K,K;An$8,X,$8,X;U	a4;a3:J$3,K,g;E	g,g;W(I)(g),g;J$2,K,d;E	d,d;W(I)(d),d;An$8,g,$8,g;J$5,K,K;AF	d<<16,g,X;C	T,g;C	K,T;C	g,K;a4:R	O,T;Ag	ah;E	K,K;W(I)(K),K;AF	K,X,K;AL	G,T,K,O;R	F,O;AK	ah;C	Y,F;U	aq;a5:R$2,V;z	a6;R$4,V;s	ab;R$2,V;a6:s	a7;C$2,G;U	a8;a7:C$3,G;a8:J	K,G,X;J$2,X,X;R	F,X;AK	ah;R$2,V;s	a9;J$2,K,X;E	X,X;W(I)(X),X;J$3,K,K;An$8,X,$8,X;U	aa;a9:J$3,K,g;E	g,g;W(I)(g),g;J$2,K,d;E	d,d;W(I)(d),d;An$8,g,$8,g;J$5,K,K;AF	d<<16,g,X;C	T,g;C	K,T;C	g,K;aa:R	O,T;Ag	ah;E	K,K;W(I)(K),K;AF	K,X,K;AI	K,G,O;J	O<<1,O,O;J	O,T,O;R	F,O;AK	ah;R$2,V;Q	K,ah;C	Y,F;U	aj;ab:C$-1,G;U	ag;ac:C$-1,G;U	ag;ad:C$-1,G;U	ag;ae:C$-1,G;U	ag;af:C	Y,G
A G,r0+16(FP)
L(M)
ag:MVN	G,F;AG$31,F,$1,G
A G,r0+16(FP)
L(M)
ah:C$-1,G;U	ag;ai:R$2,V;C	O,K;aj:J	K,F,O;AG$1,O,$31,O;AI	O,G,X;J	X<<1,X,X;J	T,X,X;J$1,X,g;E	g,g;W(I)(g),g;E	X,d;W(I)(d),d;z	ak;J$2,X,f;E	f,f;W(I)(f),f;J$4,X,j;E	j,j;W(I)(j),j;J$3,X,k;E	k,k;W(I)(k),k;An$16,d,$8,d;AF	g<<8,d,g;An$16,k,$8,d;AF	g,f,g;AF	j<<8,d,d;C$5,f;U	al;ak:C	d,f;J$2,X,j;E	j,j;W(I)(j),j;AF	f<<8,g,g;An$8,j,$8,d;C$3,f;al:R	g,H;Ag	am;J	f,X,F;E	F,F;W(I)(F),F;AF	F,d,F;R	F,H;As	an;J$1,O,F;C	K,O;am:R	F,O;AK	ai;U	ah;an:J	G<<1,X,F;J$1,F,K;E	K,K;W(I)(K),K;E	F,O;W(I)(O),O;R$2,V;s	ao;C	O,F;AF	F<<8,K,F;U	ap;ao:J$2,F,T;E	T,T;W(I)(T),I;An$16,O,$8,O;AF	K<<8,O,K;AF	K,I,F;ap:c	g,H,H;J	F,H,G;U	ag;aq:R	K,F;AP	ah;J	F,K,O;AG$1,O,$31,O;AL	G,T,O,X;J$1,X,g;E	g,g;W(I)(g),g;E	X,d;W(I)(d),d;R$1,V;s	ar;C	d,X;AF	X<<8,g,X;U	as;ar:J$2,X,f;E	f,f;W(I)(f),f;An$16,d,$8,d;AF	g<<8,d,g;AF	g,f,X;as:R	X,H;As	at;J$1,O,F;at:AK	au;C	O,K;au:s	aq;C	O,G;U	ag

TEXT ·Fn30945(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C$8740818,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;Q	G,a0;C$12,G;U	a1;a0:
C	m+0(FP),F
C	32(F),F
A	l0+8(FP),H
J$56,H,H;E	H,H;A(F)(H),H
A	l2+16(FP),I
E	I,I;A	H,(F)(I);C	Y,G;a1:
A G,r0+24(FP)
L(M)

TEXT ·Fn30955(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$4,H,F;E	F,F;A(G)(F),F;J	I<<3,F,F;E	F,F;A(G)(F),H;J	H,K,H;A	H,(G)(F)
L(M)

TEXT ·Fn30957(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),G;J$4,H,F;E	F,F;A(G)(F),F;J	I<<3,F,F;J$4,F,F;E	F,F;A(G)(F),H;J	H,K,H;A	H,(G)(F)
L(M)

TEXT ·Fn30961(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$250,F,O;E	O,O;AC(K)(O),O;J$248,F,F;E	F,F;AC(K)(F),F;A	I,I;Av	O,I,I;A	H,H;MADD	H,I,F,F;J	F->63,F,F;J$8192,F,F;Aa$14,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn30962(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$246,F,O;E	O,O;AC(K)(O),O;J$244,F,F;E	F,F;AC(K)(F),F;A	I,I;Av	O,I,I;A	H,H;MADD	H,I,F,F;J	F->63,F,F;J$8192,F,F;Aa$14,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn30986(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$424,F,F;E	F,F;A(O)(F),F;J	H<<2,F,F;E	F,F;A(O)(F),F;R$2,K;AP	a2;a0:E	I,F;Z	Y,(O)(F);C	Y,G
A G,r0+24(FP)
L(M)
a1:J$1,F,F;C	H,K;a2:E	F,H;W(O)(H),H;C	H,T;Q	T,a0;E	I,T;Z	H,(O)(T);c$1,K,H;J$1,I,I;R$1,H;AK	a1;U	a0

TEXT ·Fn31004(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;E	F,F;A(I)(F),F;AF	F<<16,K,F;J$4,H,K;E	K,K;A(I)(K),K;E	H,H;A(I)(H),H;AF	H<<16,K,H;R	F,H;u	LO,F;u	HI,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31018(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,H;AK	a0;C	32(G),I;J$16,F,F;E	F,F;A(I)(F),F;J	H<<1,F,F;E	F,F;y(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31022(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),K;J$100,K,K;E	K,K;A(I)(K),K;J$20,F,O;E	O,O;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn30730(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G
A	l0+8(FP),F
J$16,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn31077(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$255,F;AK	a0;C	32(G),H;C	·_consts+2704(SB),I;J	F<<1,I,F;E	F,F;y(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31091(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$32,F,T;E	T,T;A(O)(T),T;Q	T,a4;J$16,F,V;E	V,V;A(O)(V),V;E	V,V;A(O)(V),V;E	V,X;W(O)(X),X;R$255,X;z	a3;R$30,X;z	a2;J$8,F,F;E	F,F;J$1,V,H;A(O)(F),F;R$28,X;s	a0;J$3,V,I;R	I,F;AP	a3;R	H,F;Ag	a3;U	a3;a0:R$29,X;s	a1;J$5,V,I;R	I,F;AP	a3;R	H,F;Ag	a3;U	a3;a1:R$246,X;As	a3;U	a3;a2:
C	G,m+0(FP)
A	T,68a;J$8,F,T;E	T,T;A(O)(T),H;C	V,F;C	Y,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31085(SB);A 32a,G
C	m+0(FP),O
C	32(O),O;A	68a,T;a3:J$180,T,F;E	F,F;C$513,H;A	H,(O)(F);C	Y,G
A G,r0+16(FP)
L(M)
a4:C$3,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31106(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$140,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:E	F,I;W(H)(I),H;R$47,H;u	EQ,H;J	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31111(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	Y,I;C	Y,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn31112(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;Q	V,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(T),F
A	l2+16(FP),H
E	H,H;R$0,G
A	l1+12(FP),I
n	EQ,I,Y,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn31137(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;P	K,a0;C	Y,G;U	a5;a0:J$16,K,O;E	O,O;A(I)(O),O;P	O,a1;C	Y,G;U	a5;a1:
C	G,m+0(FP)
A	F,l0+8(FP)
A	K,68a;A	O,60a;J$20,K,T;U	a3;a2:C	I,G;C	K,I;C	O,T;a3:A	T,64a;E	T,K;A(I)(K),K;A	K,56a;E	K,K;A(I)(K),K;J$8,K,K;E	K,K;A(I)(K),F;C$8914679,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;Q	G,a4;A	64a,O;J$4,O,O;A	68a,T;A	60a,V;J	V<<2,T,X;J$20,X,X;R	O,X;AK	a2
A	l0+8(FP),F
C	Y,G;C	K,I;U	a5;a4:
A	l0+8(FP),F
A	56a,G;C	K,I;a5:P	G,a6;C$11,G
A G,r0+16(FP)
L(M)
a6:E	G,H;A(I)(H),H;J$28,F,F;E	F,F;A	H,(I)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31162(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),K;c	K,H,H;J$20,F,F;E	F,F;A(I)(F),F;J$1,H,I;R	H,F;n	HI,I,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31171(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$176,F,O;E	O,O;A(K)(O),O;E	H,H;A	O,(K)(H);J$180,F,F;E	F,F;A(K)(F),F;E	I,H;A	F,(K)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn31190(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$132,F,O;E	O,O;A(K)(O),O;E	H,H;A	O,(K)(H);J$136,F,F;E	F,F;A(K)(F),F;E	I,H;A	F,(K)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn31199(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;E	F,I;A(H)(I),I;J$144,I,K;E	K,K;A(H)(K),K;J$20,F,O;E	O,O;A	K,(H)(O);J$140,I,I;E	I,I;A(H)(I),I;J$48,I,I;E	I,I;A(H)(I),I;J$16,F,F;E	F,F;A	I,(H)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31204(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,H;AK	a0;C	32(G),I;J$16,F,F;E	F,F;A(I)(F),F;J	H,F,F;J$6,F,F;E	F,F;W(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31207(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;A	Y,(I)(K);J$16,F,F;E	F,F;A(I)(F),F;J$4,F,K;E	K,K;W(I)(K),K;J$5,F,F;E	F,F;W(I)(F),F;E	H,H;AF	K<<8,F,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31211(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;C$2,O;A	O,(I)(K);J$16,F,F;E	F,F;A(I)(F),F;J$4,F,K;E	K,K;W(I)(K),K;J$5,F,F;E	F,F;W(I)(F),F;E	H,H;AF	K<<8,F,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31219(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;C$4,O;A	O,(I)(K);J$16,F,F;E	F,F;A(I)(F),F;J$4,F,K;E	K,K;W(I)(K),K;J$5,F,F;E	F,F;W(I)(F),F;E	H,H;AF	K<<8,F,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31223(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;C$6,O;A	O,(I)(K);J$16,F,F;E	F,F;A(I)(F),F;J$4,F,K;E	K,K;W(I)(K),K;J$5,F,F;E	F,F;W(I)(F),F;E	H,H;AF	K<<8,F,F;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31256(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$24,F,K;E	K,K;A(I)(K),K;P	K,a0;J$12,F,F;E	F,F;A(I)(F),K;a0:E	H,F;C$-1,O;A	O,(I)(F);J$40,K,F;E	F,F;A(I)(F),F;J$4,H,H;E	H,H;A	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31274(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;J$4,F,F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;J$4,H,H;E	H,H;A(I)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31275(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;E	F,O;C	O,48a;A(I)(O),H;C	K,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn30730(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G
A	l0+8(FP),F
J$24,F,F;E	F,F;A	Y,(G)(F);C	48a,F;C	Y,(G)(F)
L(M)

TEXT ·Fn31304(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$104,F,K;E	K,K;A(I)(K),I;J$844,F,H;C	I,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn30820(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a0
L(M)
a0:C	32(I),G
A	l0+8(FP),F
J$856,F,H;E	H,H;A	Y,(G)(H);J$848,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn31337(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;P	F,a0;C	Y,I;U	a1;a0:J$184,F,I;E	I,I;A(H)(I),I;a1:
C	G,m+0(FP)
E	I,I;C$64,K;A	K,(H)(I);C G,8a;A F,16a;N ·gcasmFwdFn25818(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a2;C	32(H),F;J$12,G,I;E	I,I;J$8,G,K;E	K,K;J$8,G,O;E	O,O;C$1,T;A	T,(F)(I);A	G,(F)(K);C	O,48(H);S(T,Y),40(H);a2:
L(M)

TEXT ·Fn31347(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;E	F,I;C	·_consts+2712(SB),K;J	I>>3,K,I;E	I,I;W(H)(I),H;q$7,F,F;C$1,I;Af	F,I,F;q	H,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31359(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$708,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$256,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn31381(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;Q	H,a0;J$772,F,K;E	K,K;A(G)(K),K;E	H,H;A	K,(G)(H);a0:Q	I,a1;J$256,F,F;E	F,F;A(G)(F),F;E	I,H;A	F,(G)(H);a1:
L(M)

TEXT ·Fn3143(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	F,F;C(G)(F),I;E	H,H;C(G)(H),K;C	K,(G)(F);C	I,(G)(H)
L(M)

TEXT ·Fn31434(SB),$176-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;J$4,F,O;E	O,O;A(I)(O),O;Af$2,O,T;J$44,H,V;E	V,V;A(I)(V),X;Am$8,X,$24,g;J$12,H,d;E	d,d;A(I)(d),d;Am$8,T,$24,f;Af$2,K,j;R	g,d;u	LE,k;R	f,d;u	LE,r;AU	r,k;s	aa;J$4,H,k;E	k,k;A(I)(k),k;R	g,k;u	GT,r;R	f,k;u	GT,v;AU	v,r;s	aa;J$40,H,r;E	r,r;A(I)(r),r;q$255,X,v;Am$8,j,$24,AA;q$255,r,AD;Am$8,r,$24,AT;R	g,f;s	a0;R	AA,AT;z	a9;a0:R	T,X;s	a2;R	f,k;Ac	a1;R	f,d;Aq	a1;J$8,H,F;E	F,F;A(I)(F),F;R	AA,F;Aq	a1;J$36,H,F;E	F,F;A(I)(F),F;c	k,f,K;J	K<<2,F,F;E	F,K;A(I)(K),K;E	K,O;A(I)(O),O;E	H,X;A(I)(X),X;c$1,X,g;R	AA,X;n	GT,g,AA,X;R	O,X;BA	bf;U	bb;a1:J$24,H,F;E	F,F;A(I)(F),F;J$28,H,K;E	K,K;A	F,(I)(K);U	aa;a2:c	X,T,AM;R	j,r;s	a4;R$0,AM;Aq	a3;J$28,H,F;E	F,F;A(I)(F),X;C$256,AA;c	v,AA,v;U	b3;a3:J$28,H,F;E	F,F;A(I)(F),X;U	au;a4:
A	H,l1+12(FP)
C	I,160a;A	K,96a;A	j,64a;A	O,92a;A	T,124a;C	V,152a;A	X,116a;A	g,80a;A	d,72a;A	f,100a;A	k,88a;A	v,120a;A	AA,68a;A	r,112a;A	AD,76a;A	AT,84a;A	AM,104a;c	r,j,AJ;A	AJ,108a;A	AJ,F;C	F,136a;R	AA,AT;s	a5;R	g,f;C	Y,G;U	a6;a5:C$4294967295,G;Aw F,gcasmdivs516;BC$1,F;z gcasmdivs516;BF F,G,G;B gcasmdivd516;gcasmdivs516:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd516:A	100a,H;A	80a,I;R	I,H;C	136a,F
A	l1+12(FP),H
C	160a,I;A	96a,K;A	92a,O;A	124a,T;C	152a,V;A	116a,X;A	80a,g;A	72a,d;A	100a,f;A	64a,j;A	88a,k;A	112a,r;A	120a,v;A	68a,AA;A	76a,AD;A	84a,AT;A	104a,AM;A	108a,AJ;a6:A	AM,AO;s	a7;C	Y,AN;U	a8;a7:C	AO,144a;C	G,128a;C$4294967295,G;C	AO,F;Aw F,gcasmdivs644;BC$1,F;z gcasmdivs644;BF F,G,G;B gcasmdivd644;gcasmdivs644:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd644:C	136a,F
A	l1+12(FP),H
C	160a,I;A	96a,K;A	92a,O;A	124a,T;C	152a,V;A	116a,X;A	80a,g;A	72a,d;A	100a,f;A	64a,j;A	88a,k;A	112a,r;A	120a,v;A	68a,AA;A	76a,AD;A	84a,AT;A	104a,AM;A	108a,AJ;C	144a,AO;C	G,AN;C	128a,G;a8:q$255,X,X;Av	F,X,F;q$255,r,X;MSUB	AO,F,X,F;Az$8,AM,$24,X;Az$8,AJ,$24,r;U	ad;a9:J$28,H,F;E	F,F;A(I)(F),F;U	ab;aa:A	T,(I)(V);J$40,H,F;E	F,F;A	j,(I)(F);J$16,H,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)
ab:An$2,O,$6,O;c	v,O,O;J$4,F,X;E	X,X;A(I)(X),g;J	O,g,g;A	g,(I)(X);J$8,F,F;E	F,F;A(I)(F),X;An$2,K,$6,K;J	AD,K,K;AL	K,X,O,K;A	K,(I)(F);U	aa;ac:C	AM,F;C	v,AD;C	AO,v;ad:c	r,F,AM;AE$0,F;Ac	ae;AE$0,AM;Ac	aj;ae:J	X,AM,AJ;AE$0,AM;Ac	af;AE$0,AJ;Ac	ai;af:J	X,F,AM;AY$63,AM,ag;AE$0,AJ;Aq	ah;ag:J$28,H,AJ;E	AJ,AJ;A(I)(AJ),AJ;J$4,AJ,AO;E	AO,AO;A(I)(AO),AW;c	v,AW,AW;A	AW,(I)(AO);MNEG	F,AN,AO;J$8,AJ,AJ;E	AJ,AJ;A(I)(AJ),AW;J	AO>>32,AD,AD;MSUBW	v,AW,AD,v;A	v,(I)(AJ);Aa$32,AO,v;c$1,g,g;J	r,F,AM;C$256,AO;U	ak;ah:J$28,H,F;E	F,F;A(I)(F),F;Av	AM,G,AJ;Aa$32,AJ,AJ;c	v,AJ,v;J$4,F,AO;E	AO,AO;A(I)(AO),AW;J	AW,v,AW;A	AW,(I)(AO);J$8,F,F;E	F,F;A(I)(F),AO;J$256,AD,AD;AL	AD,AO,v,v;A	v,(I)(F);J$1,AT,AT;C	Y,v;C	AJ,AO;U	ak;ai:J$28,H,F;E	F,F;A(I)(F),F;C$256,AJ;c	v,AJ,AO;J$4,F,AW;E	AW,AW;A(I)(AW),Ad;c	v,Ad,v;J$256,v,v;A	v,(I)(AW);MNEG	AM,AN,v;J$8,F,F;E	F,F;A(I)(F),AW;J	v>>32,AD,AD;AL	AO,AW,AD,AD;A	AD,(I)(F);Aa$32,v,F;J$1,g,g;C	F,v;C	Y,AO;U	ak;aj:J$28,H,AJ;E	AJ,AJ;A(I)(AJ),AJ;Av	F,G,AO;Aa$32,AO,AO;c	v,AO,v;J$4,AJ,AW;E	AW,AW;A(I)(AW),Ad;J	Ad,v,Ad;A	Ad,(I)(AW);J$8,AJ,AJ;E	AJ,AJ;A(I)(AJ),AW;AL	AD,AW,v,v;A	v,(I)(AJ);c$1,AT,AT;c	X,F,AM;C$256,v;ak:R	k,g;BB	al;R	d,g;BA	al;J$8,H,F;E	F,F;A(I)(F),F;R	F,AT;BA	al;J$36,H,F;E	F,F;A(I)(F),F;c	k,g,AD;J	AD<<2,F,F;E	F,AD;A(I)(AD),AD;E	AD,AJ;A(I)(AJ),AJ;E	H,AW;A(I)(AW),AW;c$1,AW,Ad;R	AW,AT;n	LT,Ad,AT,AW;R	AJ,AW;BA	ar;U	ao;al:J$24,H,F;E	F,F;A(I)(F),F;am:J$28,H,AD;E	AD,AD;A	F,(I)(AD);R	AA,AT;z	an;C	AM,F;C	v,AD;C	AO,v;U	ad;an:R	f,g;s	ac;C	v,AD;C	AO,v;U	ab;ao:J$32,H,AD;E	AD,AD;A(I)(AD),AJ;J$24,H,Ad;E	Ad,Ad;A(I)(Ad),Ad;R	AJ,Ad;s	ap;J$16,H,AD;E	AD,AD;C$98,AW;A	AW,(I)(AD);C	AJ,F;U	am;ap:J$16,AJ,Ad;A	Ad,(I)(AD);E	F,AD;A(I)(AD),Ad;J$12,AJ,AB;E	AB,AB;A	Ad,(I)(AB);E	AJ,Ad;A	AW,(I)(Ad);J$4,AJ,AW;E	AW,AW;C	Y,(I)(AW);A	AJ,(I)(AD);C	AJ,F;U	am;aq:C	F,AD;ar:R	AW,AJ;z	as;J$12,AD,F;E	F,F;A(I)(F),F;E	F,AJ;A(I)(AJ),AJ;R	AJ,AW;BA	aq;J$12,AD,F;U	ao;as:C	AD,F;U	am;at:C$256,v;au:J$4,X,r;E	r,r;A(I)(r),AA;c	v,AA,AA;A	AA,(I)(r);J$8,X,X;E	X,X;A(I)(X),r;C	Y,AA;c	AD<<1,AA,AM;AL	AM,r,v,r;A	r,(I)(X);R	k,g;Aq	av;R	d,g;Ac	av;J$8,H,X;E	X,X;A(I)(X),X;R	AT,X;Aq	av;J$36,H,X;E	X,X;A(I)(X),X;c	k,g,r;c$1,r,r;J	r<<2,X,X;E	X,r;A(I)(r),r;E	r,v;A(I)(v),v;E	H,AM;A(I)(AM),AM;c$1,AM,AJ;R	AT,AM;n	GT,AJ,AT,AM;R	v,AM;BA	b0;U	ax;av:J$24,H,X;E	X,X;A(I)(X),X;aw:A	X,(I)(F);c$1,g,g;R	g,f;s	at;C	X,F;C$256,v;U	ab;ax:J$32,H,r;E	r,r;A(I)(r),v;J$24,H,AJ;E	AJ,AJ;A(I)(AJ),AJ;R	v,AJ;s	ay;J$16,H,r;E	r,r;C$98,AM;A	AM,(I)(r);C	v,X;U	aw;ay:J$16,v,AJ;A	AJ,(I)(r);J$12,v,r;E	r,r;E	v,AJ;J$4,v,AO;E	AO,AO;E	X,AN;A(I)(AN),AW;A	AW,(I)(r);A	AM,(I)(AJ);C	Y,(I)(AO);A	v,(I)(AN);C	v,X;U	aw;az:C	X,r;b0:R	AM,v;z	b1;J$12,r,X;E	X,X;A(I)(X),X;E	X,v;A(I)(v),v;R	v,AM;BA	az;J$12,r,X;U	ax;b1:C	r,X;U	aw;b2:C$256,v;C	X,G;C	g,X;C	G,g;b3:J$4,X,AA;E	AA,AA;A(I)(AA),AM;J	v,AM,AM;A	AM,(I)(AA);J$8,X,X;E	X,X;A(I)(X),AA;An$1,r,$8,AM;AL	AM,AA,v,v;A	v,(I)(X);J$1,g,X;R	X,k;Ac	b4;R	X,d;Aq	b4;J$8,H,v;E	v,v;A(I)(v),v;R	AT,v;Aq	b4;J$36,H,v;E	v,v;A(I)(v),v;c	k,g,g;J$1,g,g;J	g<<2,v,g;E	g,v;A(I)(v),v;E	v,AA;A(I)(AA),AA;E	H,AM;A(I)(AM),AM;c$1,AM,AJ;R	AT,AM;n	GT,AJ,AT,AM;R	AA,AM;BA	b9;U	b6;b4:J$24,H,g;E	g,g;A(I)(g),g;b5:A	g,(I)(F);R	X,f;s	b2;C	g,F;C	Y,v;U	ab;b6:J$32,H,v;E	v,v;A(I)(v),AA;J$24,H,AJ;E	AJ,AJ;A(I)(AJ),AJ;R	AA,AJ;s	b7;J$16,H,v;E	v,v;C$98,AM;A	AM,(I)(v);C	AA,g;U	b5;b7:J$16,AA,AJ;A	AJ,(I)(v);J$12,AA,v;E	v,v;E	AA,AJ;J$4,AA,AO;E	AO,AO;E	g,AN;A(I)(AN),AW;A	AW,(I)(v);A	AM,(I)(AJ);C	Y,(I)(AO);A	AA,(I)(AN);C	AA,g;U	b5;b8:C	g,v;b9:R	AM,AA;z	ba;J$12,v,g;E	g,g;A(I)(g),g;E	g,AA;A(I)(AA),AA;R	AA,AM;BA	b8;J$12,v,g;U	b6;ba:C	v,g;U	b5;bb:J$32,H,K;E	K,K;A(I)(K),O;J$24,H,g;E	g,g;A(I)(g),g;R	O,g;s	bc;J$16,H,F;E	F,F;C$98,K;A	K,(I)(F);J$28,H,F;E	F,F;A	O,(I)(F);U	aa;bc:J$16,O,g;A	g,(I)(K);J$12,O,K;E	K,K;E	O,g;J$4,O,d;E	d,d;E	F,F;A(I)(F),f;A	f,(I)(K);A	X,(I)(g);C	Y,(I)(d);A	O,(I)(F);bd:J$28,H,F;E	F,F;A	O,(I)(F);U	aa;be:C	F,K;bf:R	X,O;z	bg;J$12,K,F;E	F,F;A(I)(F),F;E	F,O;A(I)(O),O;R	O,X;BA	be;J$12,K,F;U	bb;bg:C	K,O;U	bd

TEXT ·Fn31484(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);AI	I,H,H;c$4,K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn30728(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+24(FP)
L(M)

TEXT ·Fn31507(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$8,F,O;E	O,O;A(K)(O),T;E	F,V;A(K)(V),X;R	T,X;Ag	a1;a0:A	X,(K)(V);A(K)(O),K;C	H,I;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn31508(SB);A 32a,G
A G,r0+16(FP)
L(M)
a1:E	X,g;W(K)(g),g;R$10,g;Ac	a2;Q	g,a6;R$9,g;BA	a6;U	a0;a2:c$12,g,d;R$1,d;As	a6;R$32,g;z	a6;R$37,g;s	a0;J$1,X,X;C$37,I;U	a4;a3:E	X,g;W(K)(g),I;J$1,X,X;a4:R$10,I;z	a5;R$13,I;z	a5;R	T,X;s	a3;C	T,X;U	a6;a5:c$1,X,X;a6:J$1,X,X;R	X,T;AK	a1;U	a0

TEXT ·Fn31549(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;E	F,I;A(H)(I),I;J$420,I,K;E	K,K;C(H)(K),K;J$24,F,O;E	O,O;C	K,(H)(O);J$488,I,I;E	I,I;A(H)(I),I;J$20,I,I;E	I,I;C(H)(I),I;J$16,F,F;E	F,F;ROR$32,I,I;C	I,(H)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31563(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
w	F<<13,F,F;E	F,H;w	H>>17,F,F;w	F<<5,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31593(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$257,F;As	a0;C	Y,F;a0:C	32(G),H;C	·_consts+2720(SB),I;J	F<<1,I,F;E	F,F;AC(H)(F),F;C$25766768,H;J	H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31594(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$390,F;AK	a0;C	32(G),H;C	·_consts+2728(SB),I;J	F<<1,I,F;E	F,F;AC(H)(F),F;C$25766768,H;J	H,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31643(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$256,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32116(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25829096,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31646(SB),$144-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;c$16,O,T;A	T,80(G);E	I,I;A(K)(I),I;R$0,I;Ac	a9
C	G,m+0(FP)
A	F,l0+8(FP)
A	O,68a;J$240,F,I;E	I,I;A(K)(I),T;R	T,H;BB	a0;J$152,F,T;E	T,T;J$157,F,V;E	V,V;Z(K)(V),V;J$156,F,X;E	X,X;Z(K)(X),X;J$158,F,g;E	g,g;AC(K)(g),g;A(K)(T),T;U	a7;a0:
A	H,l1+12(FP)
C	I,120a;C$1721424,I;c	I,H,I;c$4,O,H;Au	I,F1;t$(4.0),F2;AV	F2,F1,F1;t	·gcf64_4096e00000000000(SB),F2;AZ	F2,F1,F0;C$1461,F;C G,8a;t F0,16a;S(F,H),24a;N ·Fn32142(SB);t 32a,F0;Aj	F0,F0;z	a1;C	Y,I;U	a4;a1:t	·gcf64_c1e0000000000000(SB),F1;Aj	F1,F0;AK	a2;C$-2147483648,I;U	a4;a2:t	·gcf64_41e0000000000000(SB),F1;Aj	F0,F1;AK	a3;C$2147483647,I;U	a4;a3:FCVTZSDW	F0,I;a4:A	I,84a;c$1,I,F
C	m+0(FP),G
C$4,H;C G,8a;S(F,H),16a;N ·Fn32139(SB);A 24a,G
A	l1+12(FP),I
c	G,I,K;C$-365,O;A	84a,T;AL	O,K,T,K;C$1721059,O;c	O,K,O;AU$3,T;z	a5;C$25842960,G;U	a6;a5:C$25842928,G;a6:A	K,100a;A	G,76a
C	m+0(FP),H
C	32(H),H;C	H,128a;q$3,T,H;C$1721058,I;c	I,K,I;A	I,88a;R$0,H;C$2,H;C$1,I;n	NE,H,I,H;C$59,I;C$60,T;n	NE,I,T,I;R	O,I;n	LE,H,Y,H;J	H,K,H;Af$2,H,H;J	H<<1,H,H;C$20652702,I;c	I,H,G;C$367,F;Q F,gcasmdivs448;AQ$1,F;z gcasmdivs448;Ak F,G,G;B gcasmdivd448;gcasmdivs448:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd448:A	76a,H;J	G<<1,H,H;E	H,H;C	128a,K;AC(K)(H),H;A	100a,I;c	H,I,H;C$1721058,I;c	I,H,V
A	l0+8(FP),F
A	l1+12(FP),H
C	120a,I;A	68a,O;A	84a,T;C	G,X;A	88a,g
C	m+0(FP),G
a7:J$244,F,d;E	d,d;A(K)(d),d;R	d,T;s	a8;A(K)(I),I;R	I,H;BB	a8;A	T,92a;A	g,96a;A	V,72a;A	X,80a;A	T,I;c$1,I,F;C	F,104a;C$400,H;BI(G,F),8a;C H,24a;N ·Fn32140(SB);C 32a,G;C	G,112a
C	m+0(FP),G
C	104a,F;C$100,H;BI(G,F),8a;C H,24a;N ·Fn32140(SB);C 32a,G;C	112a,I;c	G,I,I;A	96a,K;J	K,I,I
C	m+0(FP),K
C	32(K),O;J$2,I,g;C	K,G
A	l0+8(FP),F
A	92a,T;A	72a,V;A	80a,X;C	O,K;A	68a,O;a8:J$102,F,H;E	H,H;C$1,I;Z	I,(K)(H);J$12,F,H;E	H,H;A	X,(K)(H);J$123,F,H;E	H,H;Z	I,(K)(H);J$96,F,H;E	H,H;A	X,(K)(H);J$24,F,H;E	H,H;A	V,(K)(H);J$105,F,H;E	H,H;C$257,V;AC	V,(K)(H);J$28,F,H;E	H,H;A	g,(K)(H);J$119,F,H;E	H,H;Z	I,(K)(H);J$80,F,H;E	H,H;A	T,(K)(H);J$100,F,H;E	H,H;AC	V,(K)(H);J$4,F,H;E	H,H;C$1,I;c	T,I,I;J$8,F,X;E	X,X;R$0,T;u	GT,g;A	g,(K)(H);n	GT,T,I,H;A	H,(K)(X);U	aa;a9:C$257,V;aa:A	O,80(G);J$4,F,G;E	G,G;A	Y,(K)(G);J$100,F,G;E	G,G;AC	V,(K)(G);J$80,F,G;E	G,G;A(K)(G),G;J$8,F,F;E	F,F;J$543,G,G;A	G,(K)(F)
L(M)

TEXT ·Fn31665(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	K,64a;J$4,F,F;C	Y,H;C$120,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),K
J$124,K,O;E	O,O;C$2,T;C	64a,V;Z	T,(V)(O);J$140,K,K;E	K,K;W(V)(K),O;q$240,O,O;Z	O,(V)(K)
L(M)

TEXT ·Fn3167(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+360(SB),G;A(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn31695(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$23,H;As	a0;C	Y,F;U	a2;a0:C	32(G),I;J$140,F,K;E	K,K;W(I)(K),K;AS$3,K,a1;C$1,F;U	a2;a1:J	H,F,F;J$100,F,F;E	F,F;W(I)(F),F;R$0,F;u	NE,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31705(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$140,F,F;E	F,F;W(G)(F),I;C$239,K;q	K,I,I;R$0,H;C$16,H;n	NE,H,Y,H;AF	H,I,H;Z	H,(G)(F)
L(M)

TEXT ·Fn31724(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J	F,I,O;J$100,O,O;E	O,O;Z(K)(O),O;J	F,H,F;J$100,F,F;E	F,F;Z(K)(F),F;R	O,F;n	LT,I,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn31735(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
J$160,H,F;J$196,H,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn34359(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a0
A	l0+8(FP),F
C	G,H;C	O,G;C G,8a;S(F,H),16a;N ·gcasmFwdFn34402(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn31745(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25833332,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn31746(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,64a;C$-7,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	64a,H;C$25832840,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25832865,T;R	T,K;Ag	a0;A	I,56a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,K;E	K,K;A(H)(K),K;J$4,K,K;E	K,K;A(H)(K),H;R$0,H;C$9844351,K;n	NE,H,K,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,60a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	60a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	56a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn31748(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$16,F,O;E	O,O;W(K)(O),O;P	O,a0;C$9844351,O;U	a2;a0:R$1,O;s	a1;J$31,F,O;U	a2;a1:R$2,O;s	ae;J$40,F,O;E	O,O;A(K)(O),O;J$4,O,O;E	O,O;A(K)(O),O;P	O,a2;C$9844351,O;a2:w	O,H,T;AU$3,T;z	a3;C	I,F;C	H,T;U	al;a3:R$0,I;u	NE,T;AU$3,O;s	a4;C	H,V;C	I,X;C	T,g;C	O,T;U	ac;a4:P	I,a5;C	H,V;C	I,X;C	T,g;C	O,T;U	ac;a5:E	O,T;W(K)(T),T;E	H,V;Z	T,(K)(V);Q	T,ad;J$1,O,T;J$1,H,V;c$1,I,X;AU$3,T;z	a6;R$1,I;s	a7;a6:R$1,I;u	NE,g;U	ac;a7:E	T,T;W(K)(T),T;E	V,g;Z	T,(K)(g);Q	T,ag;J$2,O,T;J$2,H,V;c$2,I,X;AU$3,T;z	a8;R$2,I;s	a9;a8:R$2,I;u	NE,g;U	ac;a9:E	T,T;W(K)(T),T;E	V,g;Z	T,(K)(g);Q	T,ag;J$3,O,T;J$3,H,V;c$3,I,X;AU$3,T;z	aa;R$3,I;s	ab;aa:R$3,I;u	NE,g;U	ac;ab:E	T,T;W(K)(T),T;E	V,g;Z	T,(K)(g);Q	T,ag;c$4,I,V;J$4,H,X;J$4,O,O;R$4,I;u	NE,T;C	T,g;C	O,T;C	V,F;C	X,V;C	F,X;ac:Q	g,ai;E	T,O;W(K)(O),O;Q	O,ag;R$4,X;AP	ak;C	I,F;C	X,I;C	T,O;C	H,T;C	V,H;U	al;ad:C	I,X;C	H,V;U	ag;ae:N Hp14(SB);af:AR$0;U	af;ag:Q	X,ah
A	H,l1+12(FP)
A	I,l2+16(FP)
C	K,64a;C	V,F;C	Y,H;C	X,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l1+12(FP),H
A	l2+16(FP),I
C	64a,K;ah:J	H,I,F;c$1,F,F;E	F,F;Z	Y,(K)(F);C	H,G
A G,r0+24(FP)
L(M)
ai:C	Y,X;U	ag;aj:C	O,X;ak:E	T,O;A(K)(O),O;C$16843008,g;c	O,g,d;AF	O,d,d;C$-2139062144,f;q	f,d,d;C$2139062144,f;AQ	f,d;s	am;E	V,d;A	O,(K)(d);c$4,X,O;J$4,V,V;J$4,T,T;R$3,O;AK	aj;C	I,F;C	O,I;C	T,O;C	H,T;C	V,H;al:P	I,ao;C	F,I;C	H,V;C	T,H;U	ai;am:C	I,F;C	T,O;C	X,I;C	H,T;C	V,H;U	ao;an:c$1,I,I;J$1,O,O;C	V,H;ao:E	O,V;W(K)(V),V;E	H,X;Z	V,(K)(X);Q	V,ap;J$1,H,V;R$1,I;s	an;C	T,H;C	F,I;U	ai;ap:C	I,X;C	H,V;C	T,H;C	F,I;U	ag

TEXT ·Fn31758(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25833504,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31759(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25833504,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn31762(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$240,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn31764(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31763(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn33573(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),I
A	l2+16(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31666(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C	32(O),F;J$232,G,H;E	H,H;Z	Y,(F)(H);E	G,H;C$25833764,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn31764(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;E	G,H;C$25833764,I;A	I,(F)(H)
A	l1+12(FP),H
J$232,H,H;E	H,H;W(F)(H),H;J$232,G,I;E	I,I;Z	H,(F)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn31775(SB),$96-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;J$92,F,V;E	V,V;A(T)(V),T;R$0,K;u	NE,V;R$0,T;u	NE,T;q	T,V,K;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn31770(SB);C 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
C G,r0+32(FP)
L(M)
a0:
C G,r0+32(FP)
L(M)

TEXT ·Fn31801(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$116,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31919(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25835660,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31804(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn33573(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),I
A	l2+16(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31666(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C	32(O),F;E	G,H;C$25836012,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn31809(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	H,I;C$2,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn31686(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;R$12,G;s	a0;C$9401236,G;U	a2;a0:C	K,G
A	l0+8(FP),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31720(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31812(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31805(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25836684,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn3182(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;c$56,T,T;E	T,V;A(O)(V),O;C	F,I;C	H,K;C	T,F;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn3183(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn31823(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$112,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32306(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25836972,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31828(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·Fn32289(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;C	32(I),F;E	G,H;C$25837036,I;A	I,(F)(H)
A	l1+12(FP),H
C	Y,I;U	a2;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:J$2,I,I;a2:J	H,I,K;J$12,K,K;E	K,K;y(F)(K),K;J	G,I,O;J$12,O,O;E	O,O;AC	K,(F)(O);P	K,a1
A G,r0+16(FP)
L(M)

TEXT ·Fn31832(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$20,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn31828(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn31836(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$240,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn31764(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25837108,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn3184(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;c$52,T,V;E	V,V;A(O)(V),O;c$56,T,T;C	F,I;C	H,K;C	T,F;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn3183(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn31842(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25837508,K;A	K,(H)(I);J$16,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn31846(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn32060(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;J$84,G,H;E	H,H;C$1099511627776,I;C	I,(F)(H);J$76,G,H;E	H,H;C	Y,(F)(H);E	G,H;C$25837568,I;A	I,(F)(H)
A G,r0+16(FP)
L(M)

TEXT ·Fn31873(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;E	I,I;A(G)(I),K;R$0,K;Ac	a1;q$-256,H,K;R$256,K;z	a0;C$1,F;A	F,(G)(I);U	a1;a0:J$88,F,F;E	F,F;A	H,(G)(F)
L(M)
a1:
L(M)

TEXT ·Fn31874(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	I,I;A(K)(I),O;R$0,O;Ac	a1;R$1,H;s	a0;J$88,F,F;E	F,F;A(K)(F),F;U	a2;a0:C$1,F;A	F,(K)(I);C	Y,G
A G,r0+24(FP)
L(M)
a1:C	Y,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn31877(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,80a;C$-3,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	80a,H;C$25837696,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25837725,T;R	T,K;Ag	a0;A	I,68a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,O;E	O,O;A(H)(O),O;J$4,O,O;E	O,O;A(H)(O),H;R$0,H;C$9844351,O;n	NE,H,O,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,72a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	72a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G
A	l0+8(FP),H
J$64,H,I;E	I,I;J$52,H,K;E	K,K;J$56,H,O;E	O,O;A	68a,T;C$37,V;AL	T,G,V,T;A	T,76a
C	m+0(FP),G
C	32(G),T;A(T)(I),I;AC(T)(K),K;q$2,K,V;A(T)(O),O;AG$5,K,$27,T;J$54,H,H;R$0,V;n	NE,H,I,F;R$0,K;n	LT,O,T,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn35782(SB);A 24a,G;R$1,G;C$1,H;n	LS,H,G,H;A	76a,I;C$37,K;AL	I,H,K,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn31882(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25837944,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn31883(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,64a;C$-3,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	64a,H;C$25837696,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25837725,T;R	T,K;Ag	a0;A	I,56a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,K;E	K,K;A(H)(K),K;J$4,K,K;E	K,K;A(H)(K),H;R$0,H;C$9844351,K;n	NE,H,K,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,60a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	60a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	56a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn31898(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;C	Y,(I)(K);J$12,F,K;E	K,K;C	Y,(I)(K);E	F,K;C$25838504,O;A	O,(I)(K);C G,8a;S(F,H),16a;N ·gcasmFwdFn31899(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a0
L(M)
a0:
L(M)

TEXT ·Fn31939(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;Q	F,a1;J$744,F,I;E	I,I;A(H)(I),I;P	I,a0;J$868,F,F;E	F,F;A(H)(F),I;a0:C	I,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31952(SB),$48-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0;t	Y,F0
t F0,r0+16(FP)
L(M)
a0:C	32(F),F;J$712,G,G;E	G,G;t(F)(G),F0
t F0,r0+16(FP)
L(M)
a1:C	·_consts+1640(SB),G;J	F,G,G;E	G,G;t(H)(G),F0
t F0,r0+16(FP)
L(M)

TEXT ·Fn31954(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(F),F;J$724,G,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)
a1:C	·_consts+2736(SB),I;J	F,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn31956(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(F),F;J$52,G,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)
a1:J$60,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn31960(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,F;U	a2;a0:J$372,F,I;E	I,I;W(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$376,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31962(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;Q	F,a0;J$88,F,F;U	a1;a0:
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a2;C	32(F),H;J$80,G,F;a1:E	F,F;A(H)(F),F;AQ$1,F;u	NE,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn31964(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(F),F;J$80,G,H;E	H,H;Z(F)(H),G
A G,r0+16(FP)
L(M)
a1:J$88,F,F;E	F,F;Z(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn31966(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$112,F,F;E	F,F;A(H)(F),F;P	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn32441(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(F),F;J$46,G,H;E	H,H;Z(F)(H),G
A G,r0+16(FP)
L(M)
a1:J$54,F,F;E	F,F;Z(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32001(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25839108,K;A	K,(H)(I);J$8,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32021(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31805(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25841560,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32030(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31805(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25841808,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32046(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,F;E	F,F;E(H)(F),F;C	F,H;AE$6,H;AP	a0;An$3,F,$32,F;C$1099511693568,H;Aa	F,H,F;U	a1;a0:C	Y,F;a1:q$1,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32061(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25842204,K;A	K,(H)(I);J$40,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32063(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
R	F,H;z	a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
J$4,F,F;J$4,H,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34404(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),I
J$40,I,F
A	l1+12(FP),I
J$40,I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34404(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32065(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;c$4,F,F;E	F,F;A(I)(F),F;J$4,F,F;E	F,F;A(I)(F),F;E	H,H;A(I)(H),H;c$4,H,H;E	H,H;A(I)(H),H;J$4,H,H;E	H,H;A(I)(H),H;R	F,H;u	EQ,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32069(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;W(H)(I),I;R$1,I;s	a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$84,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32072(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$124,F,I;E	I,I;J$4,F,K;E	K,K;E	F,O;W(H)(O),O;A(H)(I),I;A(H)(K),K;P	O,a0;J$4,F,K;a0:J$128,F,F;E	F,F;A(H)(F),F;J	I<<1,K,I;Q	I,a5;AQ$1,F;BB	a4;AS$31,F,a2;E	I,F;y(H)(F),F;Q	F,a1;C	Y,G;U	ad;a1:C	Y,G;U	a6;a2:Q	F,a3;C	Y,G;U	a8;a3:C	Y,G;U	a6;a4:C	Y,G;U	a6;a5:C	Y,G;a6:
A G,r0+16(FP)
L(M)
a7:J	O,I,I;C	T,G;a8:R$1,F;z	a9;E	I,K;y(H)(K),K;q$64512,K,K;C$55296,O;R	O,K;s	a9;J$2,I,K;E	K,K;y(H)(K),K;q$64512,K,K;C$56320,O;R	O,K;z	aa;a9:C$-1,K;C$2,O;U	ab;aa:C$-2,K;C$4,O;ab:J$1,G,T;J	F,K,F;P	F,a7;C	T,G;U	a6;ac:C	I,G;C	K,I;ad:q$64512,F,F;J$2,I,K;C$55296,O;R	O,F;s	ae;J$2,I,F;E	F,F;y(H)(F),F;q$64512,F,F;C$56320,O;R	O,F;s	ae;J$4,I,K;ae:E	K,F;y(H)(F),F;J$1,G,I;P	F,ac;C	I,G;U	a6

TEXT ·Fn32082(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$124,H,O;E	O,O;A(K)(O),O;J$4,H,T;E	T,T;A(K)(T),T;E	H,V;W(K)(V),V;J$4,H,X;J$128,H,g;E	g,g;A(K)(g),I;R$0,V;n	NE,T,X,K;J	O<<1,K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn35508(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)

TEXT ·Fn32097(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,I;E	I,I;Z	Y,(H)(I);J$16,F,I;E	I,I;C	Y,(H)(I);J$8,F,I;E	I,I;C	Y,(H)(I);E	F,I;C	Y,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32099(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),G;J$16,F,T;E	T,T;A	O,(G)(T);J$12,F,O;E	O,O;A	K,(G)(O);J$8,F,K;E	K,K;A	I,(G)(K);J$20,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn32100(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;AC	Y,(I)(K);J$8,F,K;E	K,K;A	H,(I)(K);E	F,H;C$25842484,K;A	K,(I)(H);J$4,F,H;E	H,H;A	Y,(I)(H);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32115(SB),$112-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
C	X,V;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn32114(SB);A 48a,G
C	m+0(FP),X
A	40(X),g;P	g,a0;A	G,100a;C	G,F;C$13,H
A	l6+32(FP),I
C	X,G;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn31688(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:C	Y,G
A G,r0+40(FP)
L(M)
a1:A	100a,G
A G,r0+40(FP)
L(M)

TEXT ·Fn32117(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$256,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32116(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32118(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn31682(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F
A	l0+8(FP),H
J$232,H,H;E	H,H;t(F)(H),F0
A	l1+12(FP),H
J$232,H,H;E	H,H;t(F)(H),F1;Aj	F1,F0;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32139(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
AY$31,F,a0;C	F,G;C	H,F;Q F,gcasmdivs36;AQ$1,F;z gcasmdivs36;Ak F,G,G;B gcasmdivd36;gcasmdivs36:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd36:
A G,r0+16(FP)
L(M)
a0:J$1,F,G;C	H,F;Q F,gcasmdivs60;AQ$1,F;z gcasmdivs60;Ak F,G,G;B gcasmdivd60;gcasmdivs60:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd60:c$1,G,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32140(SB),$64-32
D
C m+0(FP),G
C l0+8(FP),F
C l1+16(FP),H
AY$63,F,a0;C	F,G;C	H,F;Aw F,gcasmdivs36;BC$1,F;z gcasmdivs36;BF F,G,G;B gcasmdivd36;gcasmdivs36:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd36:
C G,r0+24(FP)
L(M)
a0:J$1,F,G;C	H,F;Aw F,gcasmdivs60;BC$1,F;z gcasmdivs60;BF F,G,G;B gcasmdivd60;gcasmdivs60:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd60:c$1,G,G
C G,r0+24(FP)
L(M)

TEXT ·Fn32142(SB),$16-32
D
C m+0(FP),G
t l0+8(FP),F0
A l1+16(FP),F
A l2+20(FP),H
Z(G),l;Au	F,F1;BG	F1,F0,F2;FRINTMD	F2,F2;Q	H,a4;FRINTMD	F0,F3;AV	F1,F2,F1;At	F1,F3,F1;Aj	F1,F1;z	a0;C	Y,F;U	a3;a0:t	·gcf64_c1e0000000000000(SB),F3;Aj	F3,F1;AK	a1;C$-2147483648,F;U	a3;a1:t	·gcf64_41e0000000000000(SB),F3;Aj	F1,F3;AK	a2;C$2147483647,F;U	a3;a2:FCVTZSDW	F1,F;a3:C	32(G),G;E	H,H;A	F,(G)(H);a4:t	F2,F0
t F0,r0+24(FP)
L(M)

TEXT ·Fn32149(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn33573(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),I
A	l2+16(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31666(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a1;a0:
L(M)
a1:C	32(O),F;E	G,G;C$25843520,H;A	H,(F)(G)
L(M)

TEXT ·Fn32151(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25843520,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32153(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Az$2,F,$32,F;J	F<<1,F,F;J$17,F,H;C$-2912643801112034465,I;SMULH	I,H,I;J	I,F,I;J$17,I,I;Ay$4,I,I;c	H->63,I,H;C$19,I;MSUB	I,F,H,F;J$17,F,F;AE$0,F;C$-7,H;C$12,I;n	LT,H,I,H;AE	F,H;u	LE,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32158(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	I,O;A(K)(O),K;R$0,K;Aq	a0;C	Y,F;U	a1;a0:
C	G,m+0(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
J$1,H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn32157(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a2;A	G,68a;C	I,G
A	l1+12(FP),F
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32157(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;A	68a,F;c	G,F,F;a1:C	F,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32172(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25844488,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32173(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn33573(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),I
A	l2+16(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31666(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a1;a0:
L(M)
a1:C	32(O),F;E	G,G;C$25844488,H;A	H,(F)(G)
L(M)

TEXT ·Fn32186(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25845152,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32187(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn33573(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),I
A	l2+16(FP),K
C	G,O;C	H,G;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn31666(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a1;a0:
L(M)
a1:C	32(O),F;E	G,G;C$25845152,H;A	H,(F)(G)
L(M)

TEXT ·Fn32194(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Af$2,H,K;J	K<<1,K,F;A	F,68a;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn32190(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;A	G,64a;A	68a,K;c$12,K,F;C	I,G
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32190(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C	32(I),F
A	l2+16(FP),H
E	H,H;A(F)(H),F;A	64a,H;c	G,H,H;R$0,F;n	LE,H,Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32206(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25845784,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32207(SB),$80-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A	H,H;C	H,64a;C$11,I;Av	H,I,I;J$3,I,G;AY$63,G,a0;C$30,F;Aw F,gcasmdivs56;BC$1,F;z gcasmdivs56;BF F,G,G;B gcasmdivd56;gcasmdivs56:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd56:U	a1;a0:J$4,I,G;C$30,F;Aw F,gcasmdivs72;BC$1,F;z gcasmdivs72;BF F,G,G;B gcasmdivd72;gcasmdivs72:BI(G,F),8a;N Hp395(SB);C 24a,G;gcasmdivd72:c$1,G,G;a1:C$354,F;C	64a,H;MADD	F,G,H,F;c$354,F,G
C G,r0+24(FP)
L(M)

TEXT ·Fn32210(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,I;A(F)(I),F;R$0,F;Ac	a0;C$11,F;AI	H,F,F;J$14,F,H;A	H,H;C$2290649225,I;Av	I,H,I;Ay$36,I,I;c	H->63,I,H;Af$5,H,I;c	H<<1,I,H;c	H,F,F;J$14,F,F;R$11,F;C$355,F;C$354,H;n	LT,F,H,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32213(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25846032,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32216(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25846280,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32224(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25848044,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32231(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$256,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32116(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25848512,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32280(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25849596,K;A	K,(H)(I);J$72,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34827(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34827(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32281(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25849596,K;A	K,(H)(I);J$72,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34827(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34827(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32287(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$10,F,I;E	I,I;C$17,K;Z	K,(H)(I);J$8,F,I;E	I,I;AC	Y,(H)(I);J$4,F,I;E	I,I;A	Y,(H)(I);E	F,I;C$25849780,K;A	K,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32288(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$10,F,K;E	K,K;Z	H,(G)(K);J$8,F,H;E	H,H;AC	I,(G)(H);J$4,F,H;E	H,H;A	Y,(G)(H);E	F,F;C$25849780,H;A	H,(G)(F)
L(M)

TEXT ·Fn32289(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A	Y,(I)(K);E	F,K;C$25849780,O;A	O,(I)(K);C G,8a;S(F,H),16a;N ·gcasmFwdFn32290(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn32297(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$12,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn32289(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32299(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$10,F,F;E	F,F;Z(H)(F),F;AQ$1,F;s	a0;C$9844351,G
A G,r0+16(FP)
L(M)
a0:C	·_consts+2744(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32307(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$112,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32306(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32342(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$76,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C$76,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
C	m+0(FP),G
A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn32060(SB);A 24a,G
C	m+0(FP),K
A	40(K),O;Q	O,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(K),F;E	G,H;C$25852716,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn32349(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$12,F,K;E	K,K;A	I,(G)(K);J$8,F,I;E	I,I;A	Y,(G)(I);J$4,F,I;E	I,I;A	H,(G)(I);E	F,F;C$25852656,H;A	H,(G)(F)
L(M)

TEXT ·Fn32363(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25853212,K;A	K,(H)(I);J$320,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$80,H,F;C G,8a;A F,16a;N ·gcasmFwdFn32448(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·Fn32061(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn32421(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$36,F,I;E	I,I;A(H)(I),I;J$12,F,K;E	K,K;A(H)(K),K;J$8,F,F;E	F,F;A(H)(F),F;J	F,K,F;R	F,I;n	GT,I,F,F;c$1,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32487(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;AY$31,H,a1;C	32(G),I;J$697,F,K;E	K,K;Z(I)(K),K;R	K,H;BB	a0;C	K,H;a0:J	F,H,F;J$676,F,F;E	F,F;Z(I)(F),F;U	a2;a1:C	Y,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32502(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$4,F,T;E	T,T;Z	K,(O)(T);J$2,F,K;E	K,K;AC	I,(O)(K);E	F,I;AC	H,(O)(I);J$8,F,H;E	H,H;Z	Y,(O)(H);C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32521(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$72,F,I;E	I,I;W(H)(I),I;Q	I,a0
A	F,l0+8(FP)
J$64,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a2;C	32(G),H
A	l0+8(FP),F
a0:J$16,F,I;E	I,I;W(H)(I),I;Q	I,a1;J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn32589(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$132,F,K;E	K,K;A(I)(K),K;R$0,K;Ac	a0;C	Y,K;U	a5;a0:J$4,F,O;J$128,F,T;E	T,T;J$88,F,V;E	V,V;E	O,O;W(I)(O),O;A(I)(T),T;A(I)(V),V;P	O,a1;J$88,F,V;a1:J	T,V,O;c$1,K,K;U	a3;a2:J$1,O,O;c$1,K,K;a3:E	O,T;W(I)(T),T;q$255,H,V;R	V,T;z	a4;P	K,a2;a4:u	EQ,K;a5:P	K,a8;J$264,F,K;E	K,K;A(I)(K),K;R$0,K;Aq	a7;J$136,F,O;J$260,F,T;E	T,T;J$220,F,V;E	V,V;E	O,O;W(I)(O),O;A(I)(T),T;A(I)(V),V;P	O,a6;J$220,F,V;a6:J	T,V,F;c$1,K,K;U	ab;a7:C	Y,G;U	a9;a8:C$1,G;a9:
A G,r0+16(FP)
L(M)
aa:J$1,F,F;c$1,K,K;ab:E	F,O;W(I)(O),O;q$255,H,T;R	T,O;z	ac;P	K,aa;ac:u	EQ,G;U	a9

TEXT ·Fn32596(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25857664,K;A	K,(H)(I);J$136,F,F;C G,8a;A F,16a;N ·Fn32069(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·Fn32069(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32597(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25857664,K;A	K,(H)(I);J$136,F,F;C G,8a;A F,16a;N ·Fn32069(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·Fn32069(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32599(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25857368,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32605(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,I;C(G)(I),I;E	F,K;C	I,(G)(K);J$8,H,I;E	I,I;A(G)(I),I;J$8,F,F;E	F,F;A	I,(G)(F);J$4,H,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn32607(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;Q	F,a2
C	G,m+0(FP)
J$8,F,I;E	I,I;W(H)(I),I;Q	I,a0;A	F,52a;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn3261(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	Y,I;U	a1;a0:
A	l0+8(FP),F
C	G,I;C	H,G;a1:A	I,68a;C G,8a;A F,16a;N ·gcasmFwdFn34897(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a3;AQ$1,G;z	a2
A	l1+12(FP),I
R	I,G;Aq	a0;a2:A	68a,G
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32614(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25857888,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·Fn32607(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32620(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;E	F,K;A	Y,(G)(K);J$4,H,H;E	H,H;E(G)(H),H;J$4,F,F;E	F,F;E	I,I;AF	I<<32,H,H;C	H,(G)(F)
L(M)

TEXT ·Fn32623(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25858020,K;A	K,(H)(I);J$352,F,F;C G,8a;A F,16a;N ·gcasmFwdFn32298(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$288,H,F;C G,8a;A F,16a;N ·gcasmFwdFn32393(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn32087(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn32627(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25858084,K;A	K,(H)(I);J$352,F,F;C G,8a;A F,16a;N ·gcasmFwdFn32393(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$288,H,F;C G,8a;A F,16a;N ·gcasmFwdFn32393(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn32087(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn32637(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$12,F,K;E	K,K;A	Y,(G)(K);J$8,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;A	H,(G)(I);E	F,F;C$25858528,H;A	H,(G)(F)
L(M)

TEXT ·Fn32673(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$202,F,I;E	I,I;W(H)(I),I;Q	I,a0;C$1,F;U	a2;a0:J$404,F,I;E	I,I;W(H)(I),I;R$1,I;z	a1;C	Y,F;U	a2;a1:J$362,F,F;E	F,F;W(H)(F),F;a2:q$1,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32687(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$24,F,H;E	H,H;A	Y,(G)(H);E	F,H;C$1,I;A	I,(G)(H);J$8,F,H;E	H,H;C	Y,(G)(H);J$13,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn32688(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$24,F,H;E	H,H;A	Y,(G)(H);J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C$-4294967296,I;C	I,(G)(H);E	F,F;C$2,H;A	H,(G)(F)
L(M)

TEXT ·Fn32692(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$12,F,I;E	I,I;C	Y,(G)(I);J$20,F,I;E	I,I;C	Y,(G)(I);J$8,F,I;E	I,I;A	H,(G)(I);E	F,F;C$8,H;A	H,(G)(F)
L(M)

TEXT ·Fn32700(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C$25857320,H;C$25859188,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn15043(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a2;Q	G,a0;C	32(O),F
A	l0+8(FP),H
J$4,H,H;E	H,H;A(F)(H),H;J$4,G,I;E	I,I;A(F)(I),F;R	H,F;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32709(SB),$48-12
D
C m+0(FP),G
C	32(G),H;C	·_consts+2752(SB),I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:C	32(H),F;C	·_consts+2760(SB),H;A	Y,(F)(H);C	·_consts+2752(SB),H;A	Y,(F)(H);C$1,G
A G,r0+8(FP)
L(M)

TEXT ·Fn3272(SB),$48-8
D
C m+0(FP),G
C	32(G),I;A	80(G),K;c$16,K,H;A	H,80(G);E	H,K;C$8639659,O;A	O,(I)(K);C$9593330,F;C G,8a;S(F,H),16a;N ·Fn15039(SB)
C	m+0(FP),I
A	40(I),I;P	I,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn32722(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,I;A(G)(I),K;E	F,O;A	K,(G)(O);J$4,H,K;E	K,K;y(G)(K),K;J$4,F,O;E	O,O;AC	K,(G)(O);J$8,H,H;E	H,H;A(G)(H),H;J$8,F,F;E	F,F;A	H,(G)(F);A	Y,(G)(I)
L(M)

TEXT ·Fn32734(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25861596,K;A	K,(H)(I);J$16,F,F;C G,8a;A F,16a;N ·gcasmFwdFn32735(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn32298(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32736(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25861596,K;A	K,(H)(I);J$16,F,F;C G,8a;A F,16a;N ·gcasmFwdFn32735(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn32298(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32763(SB),$48-44
D
C m+0(FP),G
A l0+8(FP),F
t l1+16(FP),F0
A l2+24(FP),H
A l3+28(FP),I
A l4+32(FP),K
C	32(G),O;E	K,K;A(O)(K),K;R$0,K;Ac	a0;E	F,K;A(O)(K),K;J$32,K,K;E	K,K;A(O)(K),K;AH	56(G),(O,T);AE	T,K;AP	a3;J	K<<4,O,K;AH(K),(K,AB);C	Ty19(SB),O;AE	O,K;s	a2
C	G,m+0(FP)
C(AB),K;N(K)
C	m+0(FP),K
A	40(K),K;Q	K,a1;C	Y,G
A G,r0+40(FP)
L(M)
a0:C	H,G;a1:
A G,r0+40(FP)
L(M)
a2:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn32765(SB),$48-44
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
A l3+28(FP),K
A l4+32(FP),O
C	32(G),T;E	O,O;A(T)(O),O;R$0,O;Ac	a0;E	F,O;A(T)(O),O;J$56,O,O;E	O,O;A(T)(O),O;AH	56(G),(T,V);AE	V,O;AP	a3;J	O<<4,T,O;AH(O),(O,AB);C	Ty20(SB),T;AE	T,O;s	a2
C	G,m+0(FP)
C(AB),O;N(O)
C	m+0(FP),O
A	40(O),O;Q	O,a1;C	Y,G
A G,r0+40(FP)
L(M)
a0:C	I,G;a1:
A G,r0+40(FP)
L(M)
a2:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn32767(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;E	O,V;A(T)(V),T;R$0,T;Ac	a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
A	O,l4+24(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn32416(SB);t 24a,F0
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),O
A	l0+8(FP),F
E	F,T;A(O)(T),T;J$40,T,T;E	T,T;A(O)(T),O;AH	56(G),(T,V);AE	V,O;AP	a3;J	O<<4,T,O;AH(O),(O,AB);C	Ty21(SB),T;AE	T,O;s	a2;C(AB),O
A	l2+16(FP),H
A	l3+20(FP),I
A	l4+24(FP),K
N(O)
C	m+0(FP),O
A	40(O),O;P	O,a1
A	l2+16(FP),I
a0:C	I,G
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn32768(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),T;E	O,V;A(T)(V),T;R$0,T;Ac	a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
A	O,l4+24(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn32416(SB);t 24a,F0
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),O
A	l0+8(FP),F
E	F,T;A(O)(T),T;J$36,T,T;E	T,T;A(O)(T),O;AH	56(G),(T,V);AE	V,O;AP	a3;J	O<<4,T,O;AH(O),(O,AB);C	Ty21(SB),T;AE	T,O;s	a2;C(AB),O
A	l2+16(FP),H
A	l3+20(FP),I
A	l4+24(FP),K
N(O)
C	m+0(FP),O
A	40(O),O;P	O,a1
A	l2+16(FP),I
a0:C	I,G
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn32791(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;E	I,I;A(G)(I),K;R$0,K;Ac	a1;q$-256,H,K;R$256,K;z	a0;C$1,F;A	F,(G)(I);U	a1;a0:J$108,F,F;E	F,F;A	H,(G)(F)
L(M)
a1:
L(M)

TEXT ·Fn32792(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	I,I;A(K)(I),O;R$0,O;Ac	a1;R$1,H;s	a0;J$108,F,F;E	F,F;A(K)(F),F;U	a2;a0:C$1,F;A	F,(K)(I);C	Y,G
A G,r0+24(FP)
L(M)
a1:C	Y,F;a2:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32803(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25862596,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32804(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,64a;C$-3,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	64a,H;C$25862248,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25862277,T;R	T,K;Ag	a0;A	I,56a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,K;E	K,K;A(H)(K),K;J$4,K,K;E	K,K;A(H)(K),H;R$0,H;C$9844351,K;n	NE,H,K,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,60a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	60a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	56a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn32816(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25862932,K;A	K,(H)(I);J$12,F,I;E	I,I;W(H)(I),I;Q	I,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32817(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25862932,K;A	K,(H)(I);J$12,F,I;E	I,I;W(H)(I),I;Q	I,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)
a1:
L(M)

TEXT ·Fn32821(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),K;J$4,F,O;E	O,O;J$4,H,T;E	T,T;C	T,80a;A(K)(T),V;E	H,X;C	X,72a;A(K)(X),F;J$8,F,g;E	g,g;A(K)(g),g;J$4,F,d;E	d,d;AC(K)(d),d;AG$5,d,$27,f;A(K)(O),O;A	O,64a;R$0,d;n	LT,g,f,g;R	V,g;AK	a0;C$65535,g;U	a2;a0:J$16,F,g;E	g,g;A(K)(g),g;AS$1,d,a1;J$6,F,g;a1:J	V<<1,g,g;E	g,g;y(K)(g),g;q$64512,g,d;C$55296,f;R	f,d;s	a2;J$8,H,d;E	d,d;A(K)(d),d;J$1,V,f;R	f,d;Ac	a3;a2:q$63488,g,V;C$55296,d;R	d,V;C$-1,V;n	EQ,V,g,g;U	a4;a3:C	V,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn35538(SB);A 24a,G
C	m+0(FP),I
C	32(I),K
A	l1+12(FP),H
A	l2+16(FP),I
A	64a,O;C	80a,T;C$-1,V;C	72a,X;C	G,g
C	m+0(FP),G
a4:R	O,g;u	EQ,d;z	a5;J$12,H,f;E	f,f;W(K)(f),f;AS$0,f,a5;C	g,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34913(SB);A 24a,G;A	G,68a
C	m+0(FP),G
A	64a,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34913(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;A	68a,O;R	O,G;u	EQ,d;C	I,G
A	l1+12(FP),H
A	l2+16(FP),I
C	80a,T;C$-1,V;C	72a,X;a5:Q	d,ab;A(K)(T),O;A(K)(X),F;J$8,F,X;E	X,X;A(K)(X),X;J$4,F,g;E	g,g;AC(K)(g),g;AG$5,g,$27,d;R$0,g;n	LT,X,d,X;R	O,X;AK	a6;C$65535,X;U	a8;a6:J$16,F,X;E	X,X;A(K)(X),X;AS$1,g,a7;J$6,F,X;a7:J	O<<1,X,X;E	X,X;y(K)(X),X;q$64512,X,g;C$55296,d;R	d,g;s	a8;J$8,H,g;E	g,g;A(K)(g),g;J$1,O,d;R	d,g;Ac	a9;a8:q$63488,X,F;C$55296,H;R	H,F;n	EQ,V,X,F;U	aa;a9:C	O,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn35538(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;C	80a,I;A(K)(I),O;C	I,T;C	G,F
A	l2+16(FP),I
aa:J$64,I,H;E	H,H;R$65536,F;C$1,F;C$2,I;n	LO,F,I,F;J	O,F,F;A	F,(K)(T);A	F,(K)(H);ab:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn32825(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;C$25863196,K;A	K,(H)(I);E	F,I;C$25863172,K;A	K,(H)(I);J$16,F,I;E	I,I;W(H)(I),I;Q	I,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32864(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$68,F,K;E	K,K;A(I)(K),I;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn33548(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,aa;Q	G,a0;C$1,I;U	a9;a0:C	32(I),K
A	l0+8(FP),O
J$8,O,T;E	T,T;y(K)(T),T;C	T,V;AS$0,V,a1;C	Y,I;U	a9;a1:J$12,O,V;E	V,V;A(K)(V),V;AC	T,T;AG$5,T,$27,X;R$0,T;n	LT,V,X,T;P	T,a2;C	Y,I;U	a9;a2:
A	l1+12(FP),T
J$8,T,V;E	V,V;A(K)(V),V;J$4,T,X;E	X,X;A(K)(X),H;R	V,H;s	a3;C	Y,I;U	a9;a3:E	T,X;A(K)(X),F;J$8,F,X;E	X,X;A(K)(X),X;J$4,F,g;E	g,g;AC(K)(g),g;AG$5,g,$27,d;R$0,g;n	LT,X,d,X;R	H,X;AK	a4;C$65535,K;U	a6;a4:J$16,F,X;E	X,X;A(K)(X),X;AS$1,g,a5;J$6,F,X;a5:J	H<<1,X,X;E	X,X;y(K)(X),K;q$64512,K,X;C$55296,g;R	g,X;s	a6;J$1,H,X;R	X,V;Ac	a7;a6:q$63488,K,V;C$55296,X;R	X,V;C$-1,V;n	EQ,V,K,K;U	a8;a7:C	I,G;C G,8a;S(F,H),16a;N ·gcasmFwdFn35538(SB);A 24a,G
C	m+0(FP),I
A	l0+8(FP),O
C	G,K;a8:A	K,64a;J$4,O,F;C	I,G;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn35538(SB);A 24a,G;A	64a,F;R	F,G;u	EQ,I;z	a9
C	m+0(FP),K
C	32(K),O
A	l1+12(FP),T
J$12,T,T;E	T,T;W(O)(T),O;AS$0,O,a9;A	G,60a;C	K,G;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34913(SB);A 24a,G;A	G,68a
C	m+0(FP),G
A	60a,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34913(SB);A 24a,G;A	68a,I;R	I,G;u	EQ,I;a9:C	I,G
A G,r0+16(FP)
L(M)
aa:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn32884(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25864188,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32888(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$200,H,F;E	F,F;y(G)(F),F;P	F,a0;J$68,H,F;E	F,F;A(G)(F),H;AF$256,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn32892(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$4,H,F;E	F,F;W(G)(F),F;R$1,F;z	a0;C$1,F;U	a2;a0:J$68,H,F;E	F,F;A(G)(F),F;AS$6,F,a1;C$1,F;U	a2;a1:q$128,F,F;AG$7,F,$25,F;a2:P	F,a3;J$68,H,F;E	F,F;A(G)(F),H;AF$256,H,H;A	H,(G)(F);a3:
L(M)

TEXT ·Fn32897(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25865380,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·Fn32607(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn32917(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;C	K,64a;C$25885200,O;A	O,(I)(K);J$4,F,F;C G,8a;S(F,H),16a;N ·Fn35514(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;C	64a,H;C$25866316,I;A	I,(F)(H)
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn32918(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;C	K,64a;C$25885200,O;A	O,(I)(K);J$4,F,F;J$4,H,H;C G,8a;S(F,H),16a;N ·Fn35514(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;C	64a,H;C$25866316,I;A	I,(F)(H)
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn3294(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn3096(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),F
A	l0+8(FP),H
J$28,H,H;E	H,H;A(F)(H),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C G,8a;N ·gcasmFwdFn33572(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1
A	l1+12(FP),H
C$1,I;C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3282(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn32946(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$232,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn31669(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25866612,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn3295(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn3096(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),F
A	l0+8(FP),H
J$28,H,H;E	H,H;A(F)(H),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C G,8a;N ·gcasmFwdFn33563(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1
A	l1+12(FP),H
C	Y,I;C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3282(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn3296(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn3096(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),F
A	l0+8(FP),H
J$28,H,H;E	H,H;A(F)(H),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C G,8a;N ·gcasmFwdFn33561(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1
A	l1+12(FP),H
C	Y,I;C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3282(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn32978(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$12,F,K;E	K,K;A(I)(K),F;Q	F,a0;E	F,K;A(I)(K),K;J$164,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a2;J	I<<4,K,I;AH(I),(I,AB);C	Ty16(SB),K;AE	K,I;s	a1
C	G,m+0(FP)
C(AB),I;N(I)
C	m+0(FP),I
A	40(I),I;Q	I,a0
L(M)
a0:
L(M)
a1:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn33008(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;Q	H,a0;q$65535,I,O;q$1,I,I;E	H,H;R$0,I;C$1,I;n	NE,H,I,T;AG$1,O,$31,O;P	O,a4;U	a3;a0:C	Y,H;a1:C	32(G),G;J$16,F,F;E	F,F;C	H,(G)(F);BE	H,a2;E	K,F;C$9,H;A	H,(G)(F);a2:
L(M)
a3:C	T,H;U	a1;a4:Av	H,H,H;q$1,O,V;R$0,V;n	NE,H,I,V;Av	T,V,T;AG$1,O,$15,O;P	O,a4;U	a3

TEXT ·Fn33069(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,F,O;E	O,O;A(K)(O),O;J$4,F,T;E	T,T;AC(K)(T),V;AG$5,V,$27,X;E	H,H;y(K)(T),T;A(K)(H),H;R$0,V;n	LT,O,X,V;C	T,X;AY$0,X,a4;AC	T,T;AY$31,T,a0;AG$5,T,$27,O;a0:R$0,O;Aq	a1;C	Y,G;U	a2;a1:C	O,G;a2:c	G,O,O;R	O,V;n	LT,V,O,O;R$0,V;n	GE,O,Y,O;Q	H,a3;J$16,F,V;E	V,V;A(K)(V),V;AS$31,I,a7;C	Y,I;U	af;a3:R$0,O;u	NE,F;Z	F,F;U	a6;a4:C$255,G;a5:Z	G,F;a6:C	F,G
A G,r0+24(FP)
L(M)
a7:R	O,I;u	GT,X;u	LT,g;n	GT,O,I,I;c	X,g,O;R$0,I;Aq	aa;AS$1,T,a8;J$6,F,V;a8:J	G<<1,V,F;R	F,H;z	a9;J$1,I,I;U	ac;a9:C	O,G;U	a5;aa:C	O,G;U	a5;ab:J$2,F,F;J$2,H,H;ac:E	F,T;y(K)(T),T;E	H,V;y(K)(V),V;R	T,V;s	ad;c$1,I,I;R$1,I;Ac	ab;C	O,G;U	a5;ad:c	V,T,F;AG$15,F,$17,F;AF$1,F,G;U	a5;ae:J$2,I,I;af:J	H,I,X;E	X,X;y(K)(X),X;P	X,ae;Am$1,I,$31,I;U	a7

TEXT ·Fn33086(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$80,F,K;E	K,K;A(I)(K),K;Q	K,a0
A	F,l0+8(FP)
A	H,l1+12(FP)
C	K,F;C G,8a;S(F,H),16a;N ·Fn32978(SB)
C	m+0(FP),G
A	40(G),I;P	I,a2;C	32(G),I
A	l0+8(FP),F
A	l1+12(FP),H
a0:J$84,F,K;E	K,K;A(I)(K),F;Q	F,a1;C G,8a;S(F,H),16a;N ·Fn32978(SB)
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn33131(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25874376,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33134(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25874520,K;A	K,(H)(I);J$112,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35874(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn33135(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25874520,K;A	K,(H)(I);J$112,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35874(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33141(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25874956,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33142(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,64a;C$-4,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	64a,H;C$25874628,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25874656,T;R	T,K;Ag	a0;A	I,56a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,K;E	K,K;A(H)(K),K;J$4,K,K;E	K,K;A(H)(K),H;R$0,H;C$9844351,K;n	NE,H,K,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,60a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	60a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	56a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn33146(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25875116,K;A	K,(H)(I);J$48,F,I;E	I,I;A(H)(I),I;Q	I,a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$40,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33219(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$732,F,I;E	I,I;A(G)(I),I;J$736,F,F;E	F,F;J$8,I,K;E	K,K;J$4,I,O;E	O,O;y(G)(O),O;A(G)(F),T;A(G)(K),K;AC	O,V;AY$31,V,a0;AG$5,V,$27,K;a0:R	T,K;Aq	a1;C	T,V;U	a2;a1:C	T,V;C	K,T;a2:AY$31,V,a3;C	T,V;U	a4;a3:C	T,V;C	Y,T;a4:J$16,I,X;E	X,X;A(G)(X),X;AS$1,O,a5;J$6,I,X;a5:R$0,H;Aq	a6;J$1,H,H;U	ad;a6:Q	H,a7;R$0,T;Aq	a7;C	Y,I;c	H,I,H;U	a9;a7:A	T,(G)(F)
L(M)
a8:c$1,H,H;C	I,V;a9:c$1,V,I;J	I<<1,X,K;E	K,K;y(G)(K),K;q$64512,K,K;C$56320,O;R	O,K;s	aa;R$2,V;Ag	aa;J	V<<1,X,K;c$4,K,K;E	K,K;y(G)(K),K;q$64512,K,K;C$55296,O;R	O,K;s	aa;c$2,V,I;aa:R$2,H;BB	ab;R$0,I;Ac	a8;C	I,T;U	a7;ab:C	I,T;U	a7;ac:C	O,T;ad:R	K,T;BA	ae;J	T<<1,X,I;E	I,I;y(G)(I),I;U	af;ae:AS$31,K,a7;J	T<<1,X,I;E	I,I;y(G)(I),I;Q	I,a7;af:q$64512,I,I;J$1,T,O;C$55296,V;R	V,I;s	ag;R	O,K;z	ag;J	O<<1,X,I;E	I,I;y(G)(I),I;q$64512,I,I;C$56320,V;R	V,I;s	ag;J$2,T,O;ag:c$1,H,H;R$1,H;Ac	ac;C	O,T;U	a7

TEXT ·Fn33220(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$732,F,I;E	I,I;A(G)(I),I;J$736,F,F;E	F,F;J$8,I,K;E	K,K;J$4,I,O;E	O,O;y(G)(O),O;A(G)(F),T;C	Y,V;c	H,V,X;A(G)(K),K;AC	O,g;AY$31,g,a0;AG$5,g,$27,K;a0:R	T,K;Aq	a1;C	T,g;U	a2;a1:C	T,g;C	K,T;a2:AY$31,g,a3;C	T,V;U	a4;a3:C	T,V;C	Y,T;a4:J$16,I,g;E	g,g;A(G)(g),g;AS$1,O,a5;J$6,I,g;a5:R$0,X;Aq	a6;C$1,I;c	H,I,H;U	ad;a6:Q	X,a7;R$0,T;Ac	a9;a7:A	T,(G)(F)
L(M)
a8:c$1,H,H;C	I,V;a9:c$1,V,I;J	I<<1,g,K;E	K,K;y(G)(K),K;q$64512,K,K;C$56320,O;R	O,K;s	aa;R$2,V;Ag	aa;J	V<<1,g,K;c$4,K,K;E	K,K;y(G)(K),K;q$64512,K,K;C$55296,O;R	O,K;s	aa;c$2,V,I;aa:R$2,H;BB	ab;R$0,I;Ac	a8;C	I,T;U	a7;ab:C	I,T;U	a7;ac:C	O,T;ad:R	K,T;BA	ae;J	T<<1,g,I;E	I,I;y(G)(I),I;U	af;ae:AS$31,K,a7;J	T<<1,g,I;E	I,I;y(G)(I),I;Q	I,a7;af:q$64512,I,I;J$1,T,O;C$55296,V;R	V,I;s	ag;R	O,K;z	ag;J	O<<1,g,I;E	I,I;y(G)(I),I;q$64512,I,I;C$56320,V;R	V,I;s	ag;J$2,T,O;ag:c$1,H,H;R$1,H;Ac	ac;C	O,T;U	a7

TEXT ·Fn33294(SB),$64-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),V;E	F,X;A(V)(X),X;J$180,X,X;E	X,X;A(V)(X),V;AH	56(G),(X,g);AE	g,V;AP	a2;J	V<<4,X,V;AH(V),(V,AB);C	Ty22(SB),X;AE	X,V;s	a1
C	G,m+0(FP)
C(AB),V;A	H,H;N(V)
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn33373(SB),$64-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$12,F,T;E	T,T;A(O)(T),T;J$92,T,V;E	V,V;W(O)(V),V;P	V,a0;C$9844351,T;U	a2;a0:R$1,V;s	a1;J$107,T,T;U	a2;a1:R$2,V;s	a7;J$116,T,V;E	V,V;A(O)(V),V;J$4,V,V;E	V,V;A(O)(V),V;R$0,V;C$9844351,X;n	NE,V,X,T;a2:
A	F,l0+8(FP)
A	I,l2+16(FP)
J$4,K,V;E	V,V;W(O)(V),V;Q	V,a4;R$1,V;z	a3;R$2,V;s	a7;J$28,K,K;E	K,K;A(O)(K),K;J$4,K,K;E	K,K;A(O)(K),K;R$0,K;C$9844351,O;n	NE,K,O,K;U	a5;a3:J$19,K,K;U	a5;a4:C$9844351,K;a5:
C	G,m+0(FP)
C	T,F;C	K,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
A	l0+8(FP),I
J$60,I,K;E	K,K;J$20,I,F
C	m+0(FP),I
C	32(I),O;R$0,G;u	EQ,T;w$1,T,T;Z	T,(O)(K);C	I,G
A	l2+16(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn34404(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a6
L(M)
a6:
L(M)
a7:N Hp14(SB);a8:AR$0;U	a8

TEXT ·Fn33375(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$12,F,F;E	F,F;A(G)(F),F;J$124,F,F;E	F,F;A(G)(F),F;E	H,H;A	F,(G)(H);c$112,F,F;Z	F,(G)(H)
L(M)

TEXT ·Fn33407(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),O;J$8,F,T;E	T,T;A(K)(T),T;J$16,T,T;E	T,T;W(K)(T),K;AG$1,K,$1,I;C	O,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn33043(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn33410(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25881312,K;A	K,(H)(I);J$32,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33412(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25881476,K;A	K,(H)(I);J$24,F,F;C G,8a;A F,16a;N ·Fn33949(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33415(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25881636,K;A	K,(H)(I);J$24,F,F;C G,8a;A F,16a;N ·Fn33831(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33417(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$8,F,T;E	T,T;A(O)(T),T;c	K,T,I;R$0,I;Aq	a0;J$4,F,T;E	T,T;A(O)(T),O;J	K,O,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);a0:
L(M)

TEXT ·Fn33464(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$127,F;AK	a0;C	32(G),H;C	·_consts+2768(SB),I;J	I,F,F;E	F,F;W(H)(F),F;R$255,F;C$38,H;n	EQ,H,F,F;Z	F,F;U	a1;a0:C$38,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33473(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25883376,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33474(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	H,64a;C$2,G;C$32,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:C	64a,H;C$25882972,F;C	Y,I;U	a1;a0:C	K,F;a1:E	F,K;W(H)(K),K;C$37,O;AL	O,K,I,I;J	G,F,K;J$1,K,K;C$25883006,T;R	T,K;Ag	a0;A	I,56a
A	l0+8(FP),K
J$16,K,O;E	O,O;W(H)(O),O;Q	O,a4;R$1,O;z	a3;R$2,O;z	a2;N Hp14(SB);U	a6;a2:J$40,K,K;E	K,K;A(H)(K),K;J$4,K,K;E	K,K;A(H)(K),H;R$0,H;C$9844351,K;n	NE,H,K,H;U	a5;a3:J$31,K,H;U	a5;a4:C$9844351,H;a5:A	H,60a
C	m+0(FP),G
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	60a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	56a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a6:U	a6

TEXT ·Fn33476(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),F;Q	F,a1;E	F,O;A(I)(O),O;J$4,O,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a3;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a2
C	G,m+0(FP)
C	K,32a;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I;C	32a,K;U	a1;a0:
L(M)
a1:A	Y,(I)(K)
L(M)
a2:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn33523(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$320,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C	K,64a;C G,8a;A F,16a;N ·gcasmFwdFn33454(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),I
A	l1+12(FP),H
C	64a,K;a0:A	H,(I)(K)
L(M)
a1:
L(M)

TEXT ·Fn33531(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;C$2,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),K;q$-2147483648,K,K;A	K,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33542(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;E	F,H;A(G)(H),H;J$8,H,I;E	I,I;A(G)(I),I;J$4,H,H;E	H,H;AC(G)(H),H;AG$5,H,$27,K;J$8,F,F;E	F,F;R$0,H;n	LT,I,K,H;A	H,(G)(F)
L(M)

TEXT ·Fn33553(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$256,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn32116(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25884908,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn33575(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25885296,K;A	K,(H)(I);J$112,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a1
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33576(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25885296,K;A	K,(H)(I);J$112,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn33594(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25885436,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33595(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25885436,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn33607(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$840,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn33603(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn33616(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),V;J$676,F,X;E	X,X;E	F,g;A(V)(g),g;J$36,g,g;E	g,g;A(V)(g),g;AH	56(G),(d,f);A(V)(X),V;AE	f,g;AP	a2;J	g<<4,d,X;AH(X),(X,AB);C	Ty15(SB),g;AE	g,X;s	a1
C	G,m+0(FP)
C(AB),X;C	O,T;C	V,O;N(X)
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C	X,G;C	g,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn33680(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;AS$31,H,a0;C	Y,F;U	a2;a0:J$4,F,K;E	K,K;A(I)(K),K;R	K,H;BB	a1;C	Y,F;U	a2;a1:J$12,F,F;E	F,F;A(I)(F),F;J	H<<2,F,F;E	F,F;A(I)(F),F;a2:P	F,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn33681(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,F;E	F,F;A(I)(F),F;AS$31,H,a0;C	Y,F;U	a2;a0:J$4,F,K;E	K,K;A(I)(K),K;R	K,H;BB	a1;C	Y,F;U	a2;a1:J$12,F,F;E	F,F;A(I)(F),F;J	H<<2,F,F;E	F,F;A(I)(F),F;a2:P	F,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:J$68,F,F;E	F,F;A(I)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn33725(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25886740,K;A	K,(H)(I);J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33726(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;A(I)(K),I;R$0,I;Ac	a2
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
C$28249164,F;C G,8a;A F,16a;N ·gcasmFwdFn35368(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn33721(SB)
C	m+0(FP),G
A	40(G),I;Q	I,a1;a0:
L(M)
a1:C	32(G),H;C	·_consts+2776(SB),I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn37808(SB);a2:
L(M)

TEXT ·Fn33733(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25886844,K;A	K,(H)(I);J$40,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn33734(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25886844,K;A	K,(H)(I);J$40,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33735(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$44,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a
A	l0+8(FP),I
J$4,I,I;C	G,F;C	H,G;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn33732(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn33766(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$84,F,T;E	T,T;A(O)(T),T;C$2147483647,V;R	V,T;z	an;J$80,F,V;E	V,V;A(O)(V),V;R	T,V;Aq	a0;C	Y,G;U	ao;a0:
C	G,m+0(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
A	K,l3+20(FP)
J$76,F,V;E	V,V;C	V,80a;A(O)(V),X;J$24,X,g;E	g,g;A(O)(g),g;Q	g,aj;R$1,g;s	a6;J$16,X,g;E	g,g;A(O)(g),g;A	g,72a;J$4,X,X;E	X,X;A(O)(X),X;R$0,g;Ac	a5;AU$3,T;z	a1;C	Y,F;U	a4;a1:C	T,d;C$2748779070,f;Av	d,f,f;Ay$38,f,j;c	d->63,j,j;C$100,k;AI	j,k,j;R	j,T;z	a2;C$12,F;U	a4;a2:Ay$40,f,f;c	d->63,f,d;C$400,f;AI	d,f,d;R	d,T;z	a3;C	Y,F;U	a4;a3:C$12,F;a4:J	X,F,K;C$25843488,V;J	K,V,K;E	K,K;Z(O)(K),I;C	T,F;C	X,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn32143(SB);C 32a,G;A	72a,K;Af$3,K,O;c	K,O,K;J$7,K,K;Au	K,F0;BJ	G,F1;AZ	F0,F1,F0
C	m+0(FP),K
C	32(K),K;C$1,G;U	aa;a5:C	T,F;C	X,H;C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn32143(SB);C 32a,G;A	72a,K;Af$3,K,O;c	K,O,K;c$7,K,K;E	K,K;BJ	K,F0;BJ	G,F1;AZ	F0,F1,F0
C	m+0(FP),K
C	32(K),K;C	Y,G;U	aa;a6:A	g,76a;J$4,X,d;E	d,d;J$8,X,X;E	X,X;A(O)(d),d;A(O)(X),O;R$3,g;s	a9;R$1,d;s	a9;R$29,O;s	a9;AU$3,T;z	a7;C$28,O;U	a9;a7:C	T,O;C$2748779070,X;Av	O,X,X;Ay$38,X,f;c	O->63,f,f;C$100,j;AI	f,j,f;R	f,T;z	a8;C$29,O;U	a9;a8:Ay$40,X,X;c	O->63,X,X;C$400,f;AI	X,f,X;R	X,T;C$28,X;C$29,f;n	NE,X,f,O;a9:C	T,F;C	d,H;C	O,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn32143(SB);C 32a,G;A	76a,K;R$3,K;u	EQ,K
C	m+0(FP),O
C	32(O),O;BJ	G,F0;C	K,G;C	O,K;aa:C	80a,F;A(K)(F),H;J$12,H,H;E	H,H;A(K)(H),H;Aj	F0,F0;z	ab;C	Y,I;U	ae;ab:t	·gcf64_c1e0000000000000(SB),F1;Aj	F1,F0;AK	ac;C$-2147483648,I;U	ae;ac:t	·gcf64_41e0000000000000(SB),F1;Aj	F0,F1;AK	ad;C$2147483647,I;U	ae;ad:FCVTZSDW	F0,I;ae:AQ$5,I;BB	af;J$5,I,O;E	O,T;An$32,O,$32,O;C$613566757,V;Av	V,T,T;c	T,O,O;J	O>>1,T,O;Aa$34,O,O;U	ag;af:C$-6,T;c	I,T,T;E	T,V;An$32,T,$32,T;C$613566757,X;Av	X,V,V;c	V,T,T;J	T>>1,V,T;MVN	T>>34,O;ag:c	O<<3,O,O;J	I,O,I;J$5,I,O;AQ$5,I;C$7,I;n	NE,O,I,O;c	O,H,H;R$0,G;C$-7,O;n	NE,O,I,I;Q	G,ah;R$0,H;u	GT,O;U	ai;ah:R$0,H;u	LT,O;ai:R$0,O;n	NE,I,Y,I;J	H,I,H;Au	H,F1;AZ	F0,F1,F0;U	ak;aj:J$4,X,K;E	K,K;A(O)(K),H;J$8,X,K;E	K,K;A(O)(K),I;C	T,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn32143(SB);C 32a,G
C	m+0(FP),K
C	32(K),K;BJ	G,F0;C	80a,F;ak:A(K)(F),H;J$20,H,H;E	H,H;A(K)(H),H
A	l3+20(FP),I
E	I,I;t	·gcf64_4194997000000000(SB),F1;AV	F1,F0,F0;Au	H,F1;AZ	F0,F1,F0;t	F0,(K)(I);A(K)(F),H;J$28,H,H;E	H,H;A(K)(H),H;R$2,H;z	al
A	l1+12(FP),H
Au	H,F1;At	F1,F0,F0;t	F0,(K)(I);al:A(K)(F),F;J$28,F,F;E	F,F;A(K)(F),F;Q	F,am;C$1,G;U	ao;am:t(K)(I),F0
A	l2+16(FP),F
Au	F,F1;At	F1,F0,F0;t	F0,(K)(I);C$1,G;U	ao;an:C	Y,G;ao:
A G,r0+24(FP)
L(M)

TEXT ·Fn33772(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	H,H;t(F)(H),F0;E	I,H;t(F)(H),F1;Aj	F1,F0;BPL	a0;C$-1,F;U	a1;a0:u	NE,F;a1:C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn33784(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;C	Y,(H)(I);J$16,F,I;E	I,I;C	Y,(H)(I);E	F,I;C$25887940,K;A	K,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33790(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$16,F,K;E	K,K;A(I)(K),F;Q	F,a1;E	F,O;A(I)(O),O;J$4,O,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a3;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a2
C	G,m+0(FP)
A	H,l1+12(FP)
C	K,32a;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I
A	l1+12(FP),H
C	32a,K;U	a1;a0:
L(M)
a1:A	H,(I)(K)
L(M)
a2:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn33791(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$20,F,K;E	K,K;A(I)(K),F;Q	F,a1;E	F,O;A(I)(O),O;J$4,O,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a3;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a2
C	G,m+0(FP)
A	H,l1+12(FP)
C	K,32a;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I
A	l1+12(FP),H
C	32a,K;U	a1;a0:
L(M)
a1:A	H,(I)(K)
L(M)
a2:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn33792(SB),$64-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;A(I)(K),I;R$0,I;Aq	a0;t	Y,F0;U	a1;a0:
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn31681(SB);t 24a,F0
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
t F0,r0+16(FP)
L(M)
a2:t	Y,F0
t F0,r0+16(FP)
L(M)

TEXT ·Fn33797(SB),$48-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;Q	F,a0;C	32(G),O;E	K,T;A(O)(T),T;R$0,T;Ac	a0;E	F,T;A(O)(T),T;J$92,T,T;E	T,T;A(O)(T),O;AH	56(G),(T,V);AE	V,O;AP	a3;J	O<<4,T,O;AH(O),(O,AB);C	Ty23(SB),T;AE	T,O;s	a2
C	G,m+0(FP)
C(AB),O;N(O)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)
a2:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn33810(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25888124,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33811(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+2784(SB),I;A(H)(I),F;A	F,76a;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;A	76a,F;P	F,a0;C	Y,O;U	a3;a0:R$0,G;Ac	a1;C	Y,O;U	a3;a1:A	G,68a;C	I,80a;c$32,G,G;C$32,F;Q F,gcasmdivs112;AQ$1,F;z gcasmdivs112;Ak F,G,G;B gcasmdivd112;gcasmdivs112:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd112:A	68a,H;C	80a,I;A	76a,K;C	K,F;C	Y,O;a2:E	K,T;W(I)(T),T;C$37,V;AL	V,T,O,O;J	G,K,K;J$1,K,K;J	H,F,T;R	T,K;Ag	a2
C	m+0(FP),H
a3:A	O,64a
A	l0+8(FP),K
J$16,K,T;E	T,T;W(I)(T),T;Q	T,a6;R$1,T;z	a5;R$2,T;z	a4;N Hp14(SB);U	a8;a4:J$40,K,K;E	K,K;A(I)(K),K;J$4,K,K;E	K,K;A(I)(K),I;R$0,I;C$9844351,K;n	NE,I,K,I;U	a7;a5:J$31,K,I;U	a7;a6:C$9844351,I;a7:A	I,72a;C	H,G;C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;A	72a,F;C	G,H
C	m+0(FP),G
C G,8a;S(F,H),16a;N ·gcasmFwdFn35783(SB);A 24a,G;A	64a,H;C$37,I;AL	H,G,I,G
A G,r0+16(FP)
L(M)
a8:U	a8

TEXT ·Fn33831(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25888292,K;A	K,(H)(I);J$400,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33034(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn33872(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$256,F,I;E	I,I;A(H)(I),H;R	H,F;z	a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
A	l0+8(FP),F
a0:C	F,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33875(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,K;A(I)(K),I;R$0,I;Aq	a0;C$-1,G;U	a1;a0:
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn33061(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33892(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$24,F,I;E	I,I;A	Y,(H)(I);J$16,F,I;E	I,I;C	Y,(H)(I);J$8,F,I;E	I,I;C	Y,(H)(I);E	F,I;C	Y,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn33896(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$24,F,H;E	H,H;C$-1,I;A	I,(G)(H);J$16,F,H;E	H,H;C$-1,I;C	I,(G)(H);J$8,F,H;E	H,H;C	I,(G)(H);E	F,F;C	I,(G)(F)
L(M)

TEXT ·Fn33918(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25889192,K;A	K,(H)(I);J$12,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35414(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn33920(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$360,F,I;E	I,I;A	Y,(G)(I);J$16,F,I;E	I,I;A	Y,(G)(I);J$364,F,I;E	I,I;A(G)(I),I;Q	I,a0;J$132,I,K;E	K,K;A	Y,(G)(K);J$8,I,I;E	I,I;y(G)(I),K;q$1,K,O;q$30,K,K;R$0,O;C$2,O;n	NE,O,K,K;AC	K,(G)(I);a0:J$376,F,I;E	I,I;A(G)(I),I;J$380,F,F;E	F,F;J	H<<1,I,H;A	H,(G)(F)
L(M)

TEXT ·Fn33929(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25889552,K;A	K,(H)(I);J$408,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33034(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn33949(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25889740,K;A	K,(H)(I);J$404,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33034(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn33951(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$360,F,I;E	I,I;A	Y,(G)(I);J$16,F,I;E	I,I;A	Y,(G)(I);J$364,F,I;E	I,I;A(G)(I),I;Q	I,a0;J$132,I,K;E	K,K;A	Y,(G)(K);J$8,I,I;E	I,I;y(G)(I),K;q$1,K,O;q$30,K,K;R$0,O;C$2,O;n	NE,O,K,K;AC	K,(G)(I);a0:J$392,F,I;E	I,I;A	H,(G)(I);J$380,F,I;E	I,I;A	H,(G)(I);J$388,F,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn33999(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;C$25890396,K;A	K,(H)(I);E	F,I;C$25890348,K;A	K,(H)(I);J$8,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34000(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25890396,K;A	K,(H)(I);c$4,F,I;A	I,68a;E	I,I;C$25890348,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34001(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;C$25890396,K;A	K,(H)(I);E	F,I;C$25890348,K;A	K,(H)(I);J$8,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn3405(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;J$24,F,I;E	I,I;C	Y,(H)(I);J$8,F,I;E	I,I;C	Y,(H)(I);C G,8a;A F,16a;N ·gcasmFwdFn3096(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34103(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn34166(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(K),F;J$76,G,H;E	H,H
A	l2+16(FP),I
A	I,(F)(H);E	G,H;C$25891808,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn34104(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn34168(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;E	G,H;C$25891808,I;A	I,(F)(H)
A	l1+12(FP),H
J$76,H,H;E	H,H;A(F)(H),H;J$76,G,I;E	I,I;A	H,(F)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn34107(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$80,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn34104(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25891952,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34109(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$80,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn34104(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25892096,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34111(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$80,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·Fn34104(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25892240,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34114(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$76,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn34168(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	32(I),F;E	G,H;C$25892384,I;A	I,(F)(H);A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34118(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25892536,K;A	K,(H)(I);J$76,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35414(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34167(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34119(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25892536,K;A	K,(H)(I);J$76,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35414(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34167(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34143(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$220,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn34140(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34153(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25893512,K;A	K,(H)(I);J$76,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34167(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34154(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25893512,K;A	K,(H)(I);J$76,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34167(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34162(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25894216,K;A	K,(H)(I);J$76,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$80,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34167(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34169(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$68,F,K;E	K,K;A(I)(K),F;Q	F,a1;E	F,O;A(I)(O),O;J$4,O,O;E	O,O;A(I)(O),I;AH	56(G),(O,T);AE	T,I;AP	a3;J	I<<4,O,I;AH(I),(I,AB);C	Ty4(SB),O;AE	O,I;s	a2
C	G,m+0(FP)
A	H,l1+12(FP)
C	K,32a;C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I
A	l1+12(FP),H
C	32a,K;U	a1;a0:
L(M)
a1:A	H,(I)(K)
L(M)
a2:C	I,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn34180(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),K;A	K,68a;c$80,K,K;A	K,80(G);C	H,I;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn34179(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+16(FP)
L(M)

TEXT ·Fn34191(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a2;C	32(G),I;E	H,H;A(I)(H),H;R$0,H;Ac	a0;J$32,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34193(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a0;C	32(G),I;E	H,H;A(I)(H),H;R$0,H;Ac	a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$28,F,F;E	F,F;A	Y,(I)(F);C G,8a;N ·gcasmFwdFn34189(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1;C	32(F),F
A	l0+8(FP),H
J$32,H,H;E	H,H;A	G,(F)(H);a0:
L(M)
a1:
L(M)

TEXT ·Fn34260(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34259(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$92,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$4,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34291(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),H;J$24,F,I;R	I,H;z	a0
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34294(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,H;A(G)(H),I;R$0,I;Ac	a0;J$20,F,F;E	F,F;A(G)(F),F;R$0,F;Aq	a0;A	F,(G)(H);a0:
L(M)

TEXT ·Fn34314(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25895944,K;A	K,(H)(I);J$4,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35874(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34317(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	I,I;A(K)(I),I;R$0,I;Aq	a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
J$4,F,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn35886(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn34329(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25896260,K;A	K,(H)(I);J$56,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35230(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$60,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34551(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34330(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25896260,K;A	K,(H)(I);J$56,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35230(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$60,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34551(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34352(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;J$8,H,K;E	K,K;A(F)(K),K;J$8,I,O;E	O,O;A(F)(O),O;J$4,I,I;E	I,I;A(F)(I),I;J$4,H,H;E	H,H;A(F)(H),F;c	O,K,H;c	F,I,K;R	I,F;n	EQ,H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn34372(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$3,H;AK	a0;C	32(G),I;C	·_consts+2792(SB),K;J	H<<1,K,H;E	H,H;y(I)(H),H;J	H,F,F;E	F,F;A(I)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34406(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$36,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn34402(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34413(SB),$96-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$9844351,H;C	Y,I;C	Y,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn34401(SB);A 40a,G
C	m+0(FP),G
A	40(G),T;P	T,a0
A	l0+8(FP),F
A	l1+12(FP),H
C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn34390(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34417(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25897764,K;A	K,(H)(I);J$108,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34418(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25897764,K;A	K,(H)(I);J$108,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34433(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,H;A(G)(H),H;R$0,H;Ac	a0;J$108,F,H;E	H,H;A(G)(H),H;J$116,F,F;E	F,F;R$0,H;C$9844351,I;n	NE,H,I,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn34437(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2
C	G,m+0(FP)
C	32(G),H;J$8,F,I;E	I,I;W(H)(I),I;Q	I,a0
A	F,l0+8(FP)
E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn34440(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a2
C	G,m+0(FP)
J$8,F,I;E	I,I;W(H)(I),I;Q	I,a0;A	F,52a;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn34441(SB),$48-12
D
C m+0(FP),G
C	32(G),H;C	·_consts+2800(SB),I;A	Y,(H)(I);C	·_consts+2808(SB),I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:C$1,G
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn34530(SB),$112-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),X;J$4,F,g;E	g,g;A(X)(g),g;J$8,F,d;E	d,d;Z(X)(d),X;C	g,F;C	K,T;C	O,V;C	X,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn34569(SB);A 48a,G
C	m+0(FP),X
A	40(X),X;Q	X,a0
L(M)
a0:
L(M)

TEXT ·Fn34592(SB),$16-20
D
C m+0(FP),G
t l0+8(FP),F0
t	F0,F;q$9223372036854775807,F,F;C$9218868437227405312,H;AE	H,F;u	HI,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34595(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J	H,F,O;E	I,I;A	O,(K)(I);R$0,H;u	LT,H;R	O,F;u	GT,F;w	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn34596(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;SMULL	F,H,F;E	I,H;A	F,(K)(H);C$2147483648,H;c	H,F,F;C$4294967296,H;BC	H,F;u	LO,G
A G,r0+24(FP)
L(M)

TEXT ·Fn34622(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25984444,K;A	K,(H)(I);J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a0
L(M)
a0:
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn34631(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$4,F,K;E	K,K;A(G)(K),K;J$12,F,F;E	F,F;A(G)(F),F;AI	H,F,F;J	F<<2,K,F;J	I<<2,F,F;E	F,F;BH(G)(F),F0
BH F0,r0+24(FP)
L(M)

TEXT ·Fn34642(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;Q	F,a1
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn35425(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:R$0,G;u	NE,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn34660(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$304,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;A	G,68a;C	G,F;C	H,G;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn34656(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a0;C	G,F
A	l0+8(FP),H
C	I,G;C G,8a;S(F,H),16a;N ·gcasmFwdFn34657(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn34680(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$224,F,I;E	I,I;A(H)(I),I;J$16,I,I;E	I,I;A(H)(I),I;J$236,F,F;E	F,F;A(H)(F),F;J	F<<2,I,F;E	F,I;A(H)(I),I;J	I<<2,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34682(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A	Y,(I)(H);J$224,F,F;E	F,F;A(I)(F),F;Q	F,a0;E	F,F;A(I)(F),F;J$8,F,K;E	K,K;A(I)(K),K;A	K,(I)(H);U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34687(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$28,F,H;E	H,H;C	Y,(G)(H);J$24,F,H;E	H,H;C$-1,I;A	I,(G)(H);J$36,F,H;E	H,H;C	Y,(G)(H);J$8,F,F;E	F,F;A	Y,(G)(F)
L(M)

TEXT ·Fn34689(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;J$536,F,K;E	K,K;AC	I,(G)(K);J$24,F,I;E	I,I;A	H,(G)(I);J$20,F,I;E	I,I;A	Y,(G)(I);J$16,F,I;E	I,I;A	H,(G)(I);J$8,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn34719(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25987240,K;A	K,(H)(I);J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$16,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34720(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25987240,K;A	K,(H)(I);J$8,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$16,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34722(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$65535,I;R	I,H;s	a0;C	32(G),H;J$80,F,F;E	F,F;A(H)(F),I;A	Y,(H)(F);U	a1;a0:C	Y,I;a1:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34723(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$8,F,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn35250(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;J$68,G,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34736(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$8,F,T;E	T,T;A	Y,(O)(T);E	F,T;C$25987336,V;A	V,(O)(T);J$4,I,T;E	T,T;W(O)(T),T;Q	T,a2;R$1,T;z	a1;R$2,T;z	a0;N Hp14(SB);U	a5;a0:J$28,I,T;E	T,T;A(O)(T),T;J$4,T,T;E	T,T;A(O)(T),O;R$0,O;C$9844351,T;n	NE,O,T,O;U	a3;a1:J$19,I,O;U	a3;a2:C$9844351,O;a3:
C	G,m+0(FP)
C	H,F;C	O,H;C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn35658(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a4;C	Y,G
A G,r0+24(FP)
L(M)
a4:C	32(K),F
A	l0+8(FP),H
J$4,H,I;E	I,I;A	G,(F)(I);C	H,G
A G,r0+24(FP)
L(M)
a5:U	a5

TEXT ·Fn34740(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;C$25987476,O;A	O,(I)(K);J$4,F,F;C G,8a;S(F,H),16a;N ·Fn35514(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34743(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$12,F,T;E	T,T;A(O)(T),T;J$8,F,V;E	V,V;AC(O)(V),O;AG$5,O,$27,V;J$4,F,X;R$0,O;n	LT,T,V,K;C	H,F;C	X,H;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35560(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn34775(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$80,F,T;E	T,T;A(O)(T),T;J$76,F,V;E	V,V;AC(O)(V),O;AG$5,O,$27,V;J$72,F,X;R$0,O;n	LT,T,V,K;C	H,F;C	X,H;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35560(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn34783(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$68,F,K;E	K,K;A	H,(I)(K);J$8,F,H;E	H,H;C$2,K;AC	K,(I)(H);J$4,F,H;E	H,H;C$26254004,K;A	K,(I)(H);E	F,H;C$25987932,K;A	K,(I)(H);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34792(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25988016,K;A	K,(H)(I);J$128,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),H
J$92,H,F;C G,8a;A F,16a;N ·gcasmFwdFn34397(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34755(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34798(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25988120,K;A	K,(H)(I);J$116,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35874(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34799(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25988120,K;A	K,(H)(I);J$116,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35874(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn35751(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn3480(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$112,F,K;E	K,K;C	K,80a;A(I)(K),F;A	H,H;C	H,72a;C G,8a;A F,16a;C H,24a;N ·gcasmFwdFn35793(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),H;C	80a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35792(SB);C 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	72a,F;AE	F,G;u	EQ,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34813(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$68,F,I;E	I,I;A	Y,(H)(I);J$8,F,I;E	I,I;C$2,K;AC	K,(H)(I);J$4,F,I;E	I,I;C$26254004,O;A	O,(H)(I);E	F,I;J$76,F,T;E	T,T;AC	K,(H)(T);J$72,F,K;E	K,K;A	O,(H)(K);C$25988368,K;A	K,(H)(I);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34814(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25988368,K;A	K,(H)(I);J$72,F,F;C G,8a;A F,16a;N ·gcasmFwdFn35521(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34784(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn34826(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$12,F,K;E	K,K;A(I)(K),K;P	K,a0;J$8,F,K;E	K,K;A(I)(K),K;P	K,a0;E	F,K;A(I)(K),K;J$4,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn34840(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C$152,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	32(H),F;U	a3;a0:A	G,68a;C	G,F
A	l2+16(FP),I
C	H,G
A	l1+12(FP),H
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn35481(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a2;a1:
L(M)
a2:C	32(K),F;A	68a,G;a3:C	·_consts+2816(SB),H
A	l0+8(FP),I
J	I<<2,H,H;E	H,H;A	G,(F)(H)
L(M)

TEXT ·Fn34841(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A	H,(I)(K);P	H,a0;J$4,F,H;E	H,H;A	Y,(I)(H);C	F,G
A G,r0+16(FP)
L(M)
a0:
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),I
J$4,I,K;E	K,K;A	G,(H)(K);C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34843(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A	H,(I)(K);P	H,a0;J$4,F,G;E	G,G;A	Y,(I)(G)
L(M)
a0:
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),I
J$4,I,I;E	I,I;A	G,(H)(I)
L(M)

TEXT ·Fn34847(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$25989008,K;A	K,(H)(I);J$4,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;C	48a,H;A	Y,(F)(H)
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn34902(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;E	H,T;A(O)(T),O;R$0,O;Ac	a0
C	G,m+0(FP)
C	Y,H;C$22634,I;C	F,K;C$26019936,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35848(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34930(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$12,F;AK	a0;C	32(G),H;C	·_consts+2824(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34934(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$1114112,F;AP	a0;AG$4,F,$28,F;a0:C	32(G),H;R$128,F;Ag	a8;C	·_consts+2832(SB),I;W(H)(I),I;R$0,I;C$4095,K;C$65535,O;n	NE,K,O,K;R	K,F;AK	a1;C	·_consts+2840(SB),I;A(H)(I),I;AG$5,F,$27,K;q$134217726,K,K;J	I,K,I;E	I,I;y(H)(I),I;q$63,F,K;J	I,K,F;U	a8;a1:C$1114111,K;R	K,F;AK	a7;C	·_consts+2848(SB),K;A(H)(K),K;R	K,F;BB	a2;C	·_consts+2856(SB),I;A(H)(I),I;c$2,I,F;U	a8;a2:C	·_consts+2840(SB),K;A(H)(K),K;Q	I,a3;C$128,G;U	a4;a3:C$2040,G;a4:AG$13,F,$19,I;q$524286,I,I;J	K,I,I;J	I,G,I;E	I,I;y(H)(I),I;AG$8,F,$24,O;q$62,O,O;J	K,O,O;J	I<<1,O,I;E	I,I;AC(H)(I),I;AY$31,I,a5;q$65535,I,I;AG$3,F,$29,O;q$62,O,O;J	K,O,K;J	I<<1,K,I;E	I,I;y(H)(I),I;U	a6;a5:AG$4,F,$5,O;q$32767,I,T;J	T<<1,K,K;AG$2,O,$30,O;q$6,O,O;AG$3,F,$29,T;q$48,T,V;J	K,V,K;J	K,O,K;E	K,O;y(H)(O),O;q$14,T,T;J	K,T,K;J$2,K,K;E	K,K;y(H)(K),K;J$2,T,T;A	T,T;q$31,T,T;Af	T,O,O;q$196608,O,O;AF	K,O,I;a6:q$15,F,K;J	I,K,F;U	a8;a7:C	·_consts+2856(SB),I;A(H)(I),I;c$1,I,F;a8:AH	·_consts+2864(SB),(I,K);W(H)(K),K;A(H)(I),I;P	K,a9;J	F<<1,I,F;E	F,F;y(H)(F),F;U	ac;a9:R$1,K;s	aa;J	F<<2,I,I;E	I,I;A(H)(I),F;U	ac;aa:R$2,K;s	ab;J	I,F,F;E	F,F;W(H)(F),F;U	ac;ab:C$-1,F;ac:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn34936(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;E	H,T;A(O)(T),O;R$0,O;Ac	a0
C	G,m+0(FP)
C	Y,H;C$22637,I;C	F,K;C$26053168,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35848(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn34975(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;J$4,F,K;E	K,K;A(H)(K),K;A(H)(I),I;P	I,a0;C	Y,G;U	a3;a0:
A	F,l0+8(FP)
C	H,48a;A	I,44a;A	K,40a;c$32,K,G;C$32,F;Q F,gcasmdivs88;AQ$1,F;z gcasmdivs88;Ak F,G,G;B gcasmdivd88;gcasmdivs88:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd88:A	40a,H;R$0,H;Aq	a1;C	48a,F;A	44a,I;C	I,K;C	Y,O;U	a4;a1:C	Y,G;a2:
A	l0+8(FP),F
C	48a,H;a3:J$8,F,I;E	I,I;A(H)(I),I;J$12,F,K;E	K,K;A(H)(K),K;J$16,F,F;E	F,F;A(H)(F),F;w	I,G,H;w	K,H,H;w	H,F,G
A G,r0+16(FP)
L(M)
a4:E	I,T;y(F)(T),T;C$37,V;AL	O,T,V,O;J	G<<1,I,I;J$2,I,I;J	H<<1,K,T;R	I,T;AK	a4;C	O,G;U	a2

TEXT ·Fn35099(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;R$1,H;Ac	a0;J$48,F,H;E	H,H;A	Y,(G)(H);z	a1;a0:J$52,F,F;E	F,F;C$1,H;A	H,(G)(F);a1:
L(M)

TEXT ·Fn35101(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;q$15,F,F;R$1,F;C$9420891,H;C$9405563,I;n	EQ,H,I,H;R$0,F;C$9383275,F;n	NE,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35119(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$52,F,F;E	F,F;A(H)(F),F;q$-268435456,F,F;C$268435456,H;R	H,F;C$9420875,F;C$9374018,H;n	EQ,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35142(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),K;Q	K,a2;J$34,F,O;E	O,O;W(H)(O),O;P	O,a0
C	G,m+0(FP)
C	I,48a;C	K,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),H;C	48a,I;a0:A	Y,(H)(I);U	a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn35225(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn35230(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn35227(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;C	Y,(G)(H);E	F,H;C	Y,(G)(H);J$24,F,F;E	F,F;C$-1,H;A	H,(G)(F)
L(M)

TEXT ·Fn35231(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a3;a0:C	32(G),H;J$4,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a3;a1:E	F,I;y(H)(I),I;J$8,F,K;E	K,K;W(H)(K),H;C	I,K;Q	H,a2;q$65280,I,H;AG$8,H,$24,H;AF	K<<8,H,K;a2:q$65535,K,H;J	F,H,F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35264(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;Q	I,a0;C	Y,G;U	a2;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:J$2,G,G;a2:J	I,G,K;E	K,K;y(H)(K),K;P	K,a1;C	H,48a;A	I,44a;Am$1,G,$31,H;A	H,40a;c$32,H,G;C$32,F;Q F,gcasmdivs108;AQ$1,F;z gcasmdivs108;Ak F,G,G;B gcasmdivd108;gcasmdivs108:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd108:A	40a,H;R$0,H;Aq	a3;A	44a,I;C	48a,F;C	I,K;C	Y,O;U	a5;a3:C	Y,G;a4:
A G,r0+16(FP)
L(M)
a5:E	I,T;y(F)(T),T;C$37,V;AL	O,T,V,O;J	G<<1,I,I;J$2,I,I;J	H<<1,K,T;R	I,T;AK	a5;C	O,G;U	a4

TEXT ·Fn35265(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a1
C	G,m+0(FP)
A	F,60a;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;R$0,G;Aq	a0;A	G,56a;c$32,G,G
C	m+0(FP),H
C	32(H),H;C	H,64a;C$32,F;Q F,gcasmdivs84;AQ$1,F;z gcasmdivs84;Ak F,G,G;B gcasmdivd84;gcasmdivs84:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd84:A	56a,H;A	60a,I;C	64a,K;C	I,F;C	Y,O;U	a3;a0:C	Y,G;U	a2;a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:
A G,r0+16(FP)
L(M)
a3:E	I,T;W(K)(T),T;C$37,V;AL	O,T,V,O;J	G,I,I;J$1,I,I;J	H,F,T;R	T,I;Ag	a3;C	O,G;U	a2

TEXT ·Fn35270(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2
C	G,m+0(FP)
C	32(G),H;E	F,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn35245(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn35281(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),I;J$16,F,K;E	K,K;A(H)(K),K;R	I,K;Ac	a0;J$20,F,F;E	F,F;A(H)(F),F;R$0,F;u	NE,F;U	a1;a0:C$1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35291(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;A(I)(H),H;R$0,H;Aq	a0;C$-1,F;U	a2;a0:J$4,F,F;E	F,F;A(I)(F),F;P	F,a1;C$-1,F;U	a2;a1:J$12,F,F;E	F,F;A(I)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35293(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,H;A(G)(H),H;R$0,H;Ac	a0;J$4,F,F;E	F,F;A(G)(F),F;Q	F,a0;J$4,F,H;E	H,H;A(G)(H),H;E	F,F;A	H,(G)(F);a0:
L(M)

TEXT ·Fn35324(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;C	I,48a;A(H)(I),I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;C	48a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn35353(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$12,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),I
J$48,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn33742(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn35361(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;A	80(G),K;c$16,K,O;A	O,80(G);c$12,K,K;E	K,K;A	H,(I)(K);E	O,K;A	F,(I)(K);C$9593396,F;C	O,H;C G,8a;S(F,H),16a;N ·Fn15039(SB)
C	m+0(FP),I
A	40(I),I;P	I,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn35411(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$64,F;C G,8a;A F,16a;N ·gcasmFwdFn34278(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),I;Q	G,a2;A	G,68a
A	l1+12(FP),K
E	K,K;A(I)(K),I;C	G,F;C	H,G;C	I,H;C G,8a;S(F,H),16a;N ·Fn35514(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:
L(M)
a1:C	32(I),I;A	68a,G;a2:
A	l0+8(FP),F
E	F,F;A	G,(I)(F)
L(M)

TEXT ·Fn35424(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;A(H)(I),I;R$1,I;z	a0;C	Y,F;U	a2;a0:J$44,F,F;E	F,F;A(H)(F),F;P	F,a1;C$1,F;U	a2;a1:J$4,F,F;E	F,F;A(H)(F),F;R$0,F;u	EQ,F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35459(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$12,F,T;E	T,T;C	Y,(O)(T);J$8,F,T;E	T,T;A	I,(O)(T);J$4,F,I;E	I,I;A	K,(O)(I);E	F,I;A	H,(O)(I);C	F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn35462(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$12,F,I;E	I,I;A(G)(I),I;E	H,K;A	I,(G)(K);J$16,F,I;E	I,I;A(G)(I),I;J$8,H,K;E	K,K;A	I,(G)(K);J$4,F,F;E	F,F;A(G)(F),F;J$4,F,F;E	F,F;A(G)(F),F;J$4,H,H;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn35463(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,I;A(G)(I),I;J$12,F,K;E	K,K;A	I,(G)(K);J$4,F,I;E	I,I;A(G)(I),I;J$4,H,K;E	K,K;A(G)(K),K;J$4,I,I;E	I,I;A	K,(G)(I);J$8,H,H;E	H,H;A(G)(H),H;J$16,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn35506(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$6,F,K;E	K,K;AC	H,(I)(K);J$4,F,H;E	H,H;C$34,K;AC	K,(I)(H);E	F,H;C$26254004,K;A	K,(I)(H);C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35514(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$4,F,O;E	O,O;C$2,T;AC	T,(K)(O);E	F,O;C$26254004,T;A	T,(K)(O);C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn35515(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn35531(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$8,F,T;E	T,T;A(O)(T),T;J$4,F,V;E	V,V;AC(O)(V),O;AG$5,O,$27,V;R$0,O;n	LT,T,V,I;C	F,K;C$22913,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35778(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn35578(SB),$96-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;W(I)(K),K;Q	K,a3;R$1,K;z	a2;R$2,K;z	a0;N Hp14(SB);U	a8;a0:J$28,H,H;E	H,H;A(I)(H),H;J$8,H,K;E	K,K;A(I)(K),K;P	K,a4;J$4,H,H;E	H,H;A(I)(H),H;P	H,a1;C$9844351,H;a1:E	H,K;W(I)(K),I;R$64,I;C$9844351,I;n	EQ,I,H,H;U	a5;a2:J$19,H,K;U	a4;a3:C$9844351,K;a4:C	K,H;a5:
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·Fn35748(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a6
A	l0+8(FP),F
C	Y,I;C	Y,K;C$22933,O;C	G,T;C	H,G;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn35574(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a7;a6:
L(M)
a7:
L(M)
a8:U	a8

TEXT ·Fn35579(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,H,K;E	K,K;W(I)(K),K;Q	K,a3;R$1,K;z	a2;R$2,K;z	a0;N Hp14(SB);U	a8;a0:J$28,H,H;E	H,H;A(I)(H),H;J$8,H,K;E	K,K;A(I)(K),K;P	K,a4;J$4,H,H;E	H,H;A(I)(H),H;P	H,a1;C$9844351,H;a1:E	H,K;W(I)(K),I;R$64,I;C$9844351,I;n	EQ,I,H,H;U	a5;a2:J$19,H,K;U	a4;a3:C$9844351,K;a4:C	K,H;a5:
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·Fn35748(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a6
A	l0+8(FP),F
C	Y,I;C	Y,K;C$22934,O;C	G,T;C	H,G;C	T,H;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn35574(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a7;a6:C	Y,G
A G,r0+16(FP)
L(M)
a7:
A G,r0+16(FP)
L(M)
a8:U	a8

TEXT ·Fn35593(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$4,F,T;E	T,T;W(O)(T),V;AS$0,V,a0;C$2,V;AC	V,(O)(T);a0:
C	G,m+0(FP)
J$8,F,V;E	V,V;A(O)(V),V;AC(O)(T),O;AG$5,O,$27,T;R$0,O;n	LT,V,T,I;C	H,K;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35557(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1
L(M)
a1:
L(M)

TEXT ·Fn35616(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;c$4096,H,F;R$21,F;AK	a0;C	32(G),H;C	·_consts+2880(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35627(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;A	80(G),I;c$16,I,K;A	K,80(G);c$4,I,K;E	K,K;A	Y,(F)(K);R$4,I;s	a0;C$-1,H;U	aa;a0:c$4,I,K;E	K,K;A(F)(K),O;R$0,O;Aq	a1;C$-1,H;U	aa;a1:R$1114112,H;Ag	a2;C$1,H;A	H,(F)(K);C$-1,H;U	aa;a2:C$55295,K;R	K,H;AK	a3;AG$4,H,$28,K;q$268435454,K,K;C$26129888,O;J	O,K,K;U	a7;a3:C$56320,K;R	K,H;AP	a4;C$640,K;U	a5;a4:C	Y,K;a5:C$65535,O;R	O,H;AK	a6;AG$4,H,$28,O;q$268435454,O,O;J	O,K,O;C$26129888,T;J	T,O,K;U	a7;a6:AG$10,H,$22,O;q$4194302,O,O;C	·_consts+2888(SB),T;J	O,T,O;E	O,O;y(F)(O),O;AG$4,H,$28,T;q$126,T,T;J	O<<1,T,O;C$26129888,T;J	T,O,K;a7:E	K,K;y(F)(K),K;An$3,K,$16,K;q$31,H,H;J	H<<1,K,H;AH	·_consts+2896(SB),(K,O);J	H,K,H;E	H,H;y(F)(H),H;J	H<<2,O,H;E	H,H;A(F)(H),H;q$4095,H,K;q$1023,H,H;R$1024,K;Ag	aa;R$2048,K;AP	a8;C	Y,H;U	aa;a8:R$3072,K;AP	a9;C$1,H;U	aa;a9:C	·_consts+2912(SB),K;J	H<<1,K,K;E	K,K;y(F)(K),H;aa:A	I,80(G);C	H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn35648(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$88,F,F;E	F,F;A(H)(F),F;E	F,F;C	·_consts+2920(SB),I;J	F>>28,I,F;E	F,F;Z(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn35688(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),H;A	H,52a;J$112,H,F;C G,8a;A F,16a;N ·gcasmFwdFn35641(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;A	52a,F;C G,8a;A F,16a;N ·gcasmFwdFn35641(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;A	52a,F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn35693(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn35230(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn35729(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	I,K;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn35873(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	32(O),F;E	G,H;C$26273432,I;A	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn35736(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$8,H,I;E	I,I;A(G)(I),I;J$4,H,H;E	H,H;AC(G)(H),H;AG$5,H,$27,K;J$112,F,F;E	F,F;R$0,H;n	LT,I,K,H;A	H,(G)(F)
L(M)

TEXT ·Fn35748(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0;C	32(G),H;U	a1;a0:
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn34392(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,bt;C	32(F),H;C	G,F;a1:E	F,I;W(H)(I),I;C	I,K;Q	K,bs;R$122,K;s	a2;C$1,G;U	br;a2:R$101,K;s	a7;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$76,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$76,K;s	a3;J$3,F,F;E	F,F;W(H)(F),F;U	a4;a3:C	I,F;a4:q$255,F,F;P	F,a5;C$4,G;U	br;a5:R$45,F;s	a6;C$4,G;U	br;a6:R$95,F;s	bq;C$4,G;U	br;a7:Z	I,I;R$97,I;BB	aw;c$97,K,I;R$7,I;Ac	ah;R$97,K;s	ac;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$90,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$69,K;s	a8;J$3,F,F;E	F,F;W(H)(F),F;U	a9;a8:C	I,F;a9:q$255,F,F;P	F,aa;C$2,G;U	br;aa:R$45,F;s	ab;C$2,G;U	br;ab:R$95,F;s	bq;C$2,G;U	br;ac:R$104,K;s	bq;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$89,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$69,K;s	ad;J$3,F,F;E	F,F;W(H)(F),F;U	ae;ad:C	I,F;ae:q$255,F,F;P	F,af;C$6,G;U	br;af:R$45,F;s	ag;C$6,G;U	br;ag:R$95,F;s	bq;C$6,G;U	br;ah:R$108,K;s	am;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,O;R$73,O;z	ai;J$2,F,F;U	aj;ai:J$2,F,O;E	O,O;W(H)(O),I;J$3,F,F;aj:q	I,K,I;R$84,I;s	bq;E	F,F;W(H)(F),F;P	F,ak;C$3,G;U	br;ak:R$45,F;s	al;C$3,G;U	br;al:R$95,F;s	bq;C$3,G;U	br;am:R$110,K;s	ar;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$76,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$68,K;s	an;J$3,F,F;E	F,F;W(H)(F),F;U	ao;an:C	I,F;ao:q$255,F,F;P	F,ap;C$5,G;U	br;ap:R$45,F;s	aq;C$5,G;U	br;aq:R$95,F;s	bq;C$5,G;U	br;ar:R$116,K;s	bq;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,O;R$85,O;z	as;J$2,F,F;U	at;as:J$2,F,O;E	O,O;W(H)(O),I;J$3,F,F;at:q	I,K,I;R$82,I;s	bq;E	F,F;W(H)(F),F;P	F,au;C$2,G;U	br;au:R$45,F;s	av;C$2,G;U	br;av:R$95,F;s	bq;C$2,G;U	br;aw:c$65,K,I;R$7,I;Ac	bb;R$65,K;s	b1;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$90,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$69,K;s	ax;J$3,F,F;E	F,F;W(H)(F),F;U	ay;ax:C	I,F;ay:q$255,F,F;P	F,az;C$2,G;U	br;az:R$45,F;s	b0;C$2,G;U	br;b0:R$95,F;s	bq;C$2,G;U	br;b1:R$69,K;s	b6;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$76,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$76,K;s	b2;J$3,F,F;E	F,F;W(H)(F),F;U	b3;b2:C	I,F;b3:q$255,F,F;P	F,b4;C$4,G;U	br;b4:R$45,F;s	b5;C$4,G;U	br;b5:R$95,F;s	bq;C$4,G;U	br;b6:R$72,K;s	bq;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$89,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$69,K;s	b7;J$3,F,F;E	F,F;W(H)(F),F;U	b8;b7:C	I,F;b8:q$255,F,F;P	F,b9;C$6,G;U	br;b9:R$45,F;s	ba;C$6,G;U	br;ba:R$95,F;s	bq;C$6,G;U	br;bb:R$76,K;s	bg;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,O;R$73,O;z	bc;J$2,F,F;U	bd;bc:J$2,F,O;E	O,O;W(H)(O),I;J$3,F,F;bd:q	I,K,I;R$84,I;s	bq;E	F,F;W(H)(F),F;P	F,be;C$3,G;U	br;be:R$45,F;s	bf;C$3,G;U	br;bf:R$95,F;s	bq;C$3,G;U	br;bg:R$78,K;s	bl;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,I;R$76,I;s	bq;J$2,F,I;E	I,I;W(H)(I),I;q	I,K,K;R$68,K;s	bh;J$3,F,F;E	F,F;W(H)(F),F;U	bi;bh:C	I,F;bi:q$255,F,F;P	F,bj;C$5,G;U	br;bj:R$45,F;s	bk;C$5,G;U	br;bk:R$95,F;s	bq;C$5,G;U	br;bl:R$84,K;s	bq;J$1,F,I;E	I,I;W(H)(I),I;C$223,K;q	I,K,O;R$85,O;z	bm;J$2,F,F;U	bn;bm:J$2,F,O;E	O,O;W(H)(O),I;J$3,F,F;bn:q	I,K,I;R$82,I;s	bq;E	F,F;W(H)(F),F;P	F,bo;C$2,G;U	br;bo:R$45,F;s	bp;C$2,G;U	br;bp:R$95,F;s	bq;C$2,G;U	br;bq:C$1,G;br:
A G,r0+16(FP)
L(M)
bs:C$1,G
A G,r0+16(FP)
L(M)
bt:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35766(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	Y,G;U	a1;a0:J$2,G,G;a1:J	F,G,I;E	I,I;y(H)(I),I;P	I,a0;Am$1,G,$31,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35773(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;C	Y,I;U	a1;a0:J$2,I,I;a1:J	H,I,K;E	K,K;y(G)(K),K;J	F,I,O;E	O,O;AC	K,(G)(O);P	K,a0
L(M)

TEXT ·Fn35776(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
R$0,I;Aq	a0;J	I,I,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);a0:
L(M)

TEXT ·Fn35779(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
c$97,F,H;q$65535,H,H;c$32,F,I;R$26,H;n	LO,I,F,F;q$65535,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35797(SB),$64-40
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C l2+24(FP),I
A l3+32(FP),K
A l4+36(FP),O
C	32(G),V;J$52,F,X;E	X,X;A(V)(X),X;J$28,X,X;E	X,X;A(V)(X),V;AH	56(G),(X,g);AE	g,V;AP	a2;J	V<<4,X,V;AH(V),(V,AB);C	Ty24(SB),X;AE	X,V;s	a1
C	G,m+0(FP)
C(AB),V;C	O,T;C$10,O;N(V)
C	m+0(FP),V
A	40(V),V;Q	V,a0
L(M)
a0:
L(M)
a1:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a2:N	Tbnd(SB);AR$0

TEXT ·Fn35811(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$64,F,I;E	I,I;A(H)(I),I;J$20,I,K;E	K,K;A(H)(K),K;J$8,I,O;E	O,O;A(H)(O),O;J$40,F,F;E	F,F;A(H)(F),F;J	F,I,F;J	O,F,F;J$96,F,F;E	F,F;W(H)(F),F;J	K,F,F;A	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn35812(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),I;J$64,F,F;E	F,F;A(I)(F),F;J$20,F,K;E	K,K;A(I)(K),K;c	K,H,H;J	F,H,H;J$132,H,H;E	H,H;W(I)(H),H;J$8,F,F;E	F,F;A(I)(F),F;c	F,H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn35813(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;W(H)(I),I;AS$5,I,a0
C	G,m+0(FP)
J$60,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn35815(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$60,F,F;E	F,F;A(H)(F),F;J$8,F,I;E	I,I;A(H)(I),I;J$4,F,F;E	F,F;AC(H)(F),F;AG$5,F,$27,H;R$0,F;n	LT,I,H,F;A	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn35896(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$26276456,K;A	K,(H)(I);J$16,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;C	48a,H;A	Y,(F)(H)
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn35899(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;AY$31,I,a0;C	32(G),G;J$4,F,K;E	K,K;A(G)(K),K;R	K,I;BA	a0;J$16,F,F;E	F,F;A(G)(F),F;J	I<<2,F,F;E	F,F;A	H,(G)(F);a0:
L(M)

TEXT ·Fn35905(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C$26276508,K;A	K,(H)(I);J$16,F,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn34280(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(H),F;C	48a,H;A	Y,(F)(H)
A	l0+8(FP),G
A G,r0+16(FP)
L(M)

TEXT ·Fn35907(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
Z(G),l;AY$31,I,a0;C	32(G),G;J$4,F,K;E	K,K;A(G)(K),K;R	K,I;BA	a0;J$16,F,F;E	F,F;A(G)(F),F;J	I<<3,F,F;E	F,F;C	H,(G)(F);a0:
L(M)

TEXT ·Fn35964(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;J$4,I,I;E	I,I;y(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn36072(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;P	G,a0;C	32(H),F
A	l0+8(FP),H
J$4,H,H;E	H,H;C$-10,I;A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn35991(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:C	32(G),H;a2:E	F,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn35987(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn36019(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;C$1,G;A	G,(H)(I);J$40,F,I;E	I,I;A	Y,(H)(I);J$28,F,F;E	F,F;A	Y,(H)(F)
A G,r0+16(FP)
L(M)

TEXT ·Fn36020(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$40,F,I;E	I,I;A	Y,(H)(I);J$20,F,I;E	I,I;A	Y,(H)(I);J$28,F,F;E	F,F;A	Y,(H)(F);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36031(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Q	I,a0;C	H,F;C$55,H;C	I,K;C	Y,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn16434(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;P	T,a1;Q	G,a3;C	O,G;a0:C G,8a;N ·gcasmFwdFn17914(SB)
C	m+0(FP),G
A	40(G),F;P	F,a1
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn16451(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:c$1,G,G
A G,r0+24(FP)
L(M)
a3:C$-1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn36077(SB),$48-12
D
C m+0(FP),G
C	32(G),I;C	·_consts+2928(SB),K;A(I)(K),I;Q	I,a1;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty18(SB),F;AE	F,I;s	a2
C	G,m+0(FP)
C(AB),F;N(F)
C	m+0(FP),F
A	40(F),F;Q	F,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:
A G,r0+8(FP)
L(M)
a1:C$28252984,G
A G,r0+8(FP)
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn36086(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G;U	a1;a0:
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;P	G,a1
C	m+0(FP),G
C G,8a;N ·Fn36077(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a2;C	32(F),F;E	G,H;C$2,I;A	I,(F)(H);C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36088(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G;U	a3;a0:
C	G,m+0(FP)
A	F,l0+8(FP)
C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;P	G,a1
C	m+0(FP),K
U	a2;a1:
C	m+0(FP),K
C	32(K),O;c$4,G,T;E	T,T;W(O)(T),O;AU$3,O;z	a2
A	l0+8(FP),F
Q	F,a2;A	G,68a;C	Y,H;C	F,I;C	G,F;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	68a,G
C	m+0(FP),K
a2:P	G,a3;C	K,G;C G,8a;N ·Fn36077(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a4;C	32(F),F;E	G,H;C$2,I;A	I,(F)(H);C	Y,G;a3:
A G,r0+16(FP)
L(M)
a4:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36091(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn36123(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l1+12(FP),I
J$20,I,K;E	K,K;A(H)(K),F;Q	F,a0;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
a0:
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);C$2,G
A G,r0+24(FP)
L(M)

TEXT ·Fn36133(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	H,a0
A	F,l0+8(FP)
C	32(G),I;E	H,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l1+12(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);C$2,G
A G,r0+24(FP)
L(M)

TEXT ·Fn36139(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$56,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;Q	G,a0;c$4,G,K;E	K,K;W(I)(K),K;AU$3,K;z	a0;A	G,76a;C	I,80a;C	G,F;C$56,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	76a,G;C	80a,I;a0:Q	G,a1;J$16,G,F;E	F,F;A	Y,(I)(F);J$12,G,F;E	F,F
A	l0+8(FP),H
A	H,(I)(F);E	G,F;C$7,H;A	H,(I)(F);a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn36140(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$56,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),I;Q	G,a0;c$4,G,K;E	K,K;W(I)(K),K;AU$3,K;z	a0;A	G,76a;C	I,80a;C	G,F;C$56,I;C	H,G;C	Y,H;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	76a,G;C	80a,I;a0:Q	G,a1;J$16,G,F;E	F,F;A	Y,(I)(F);J$12,G,F;E	F,F
A	l0+8(FP),H
A	H,(I)(F);E	G,F;C$8,H;A	H,(I)(F);a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn36147(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;J$20,I,I;E	I,I;A(F)(I),I;C$92,K;AL	H,I,K,H;c$92,H,H;E	H,H;A(F)(H),I;AF$1,I,I;A	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn36222(SB),$64-12
D
C m+0(FP),G
Z(G),l;C$20,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;Q	G,a0
C	m+0(FP),F
C	32(F),F;J$16,G,H;E	H,H;A	Y,(F)(H);J$8,G,H;E	H,H;C	Y,(F)(H);E	G,H;C	Y,(F)(H);a0:
A G,r0+8(FP)
L(M)

TEXT ·Fn36226(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$28,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn36234(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$32,F,I;E	I,I;A(H)(I),I;J$40,F,F;E	F,F;A(H)(F),F;J$56,F,F;E	F,F;A(H)(F),K;R	I,K;AP	a0;A	I,(H)(F);a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36241(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$56,F,O;E	O,O;A(K)(O),K;AH	56(G),(O,T);AE	T,K;AP	a6;J	K<<4,O,K;AH(K),(K,AB);C	Ty10(SB),O;AE	O,K;s	a5
C	G,m+0(FP)
A	F,l0+8(FP)
A	I,l2+16(FP)
C(AB),K;C	H,F;C	I,H;N(K)
C	m+0(FP),I
A	40(I),K;P	K,a0
A	l2+16(FP),K
R	K,G;AP	a2;C	32(I),K
A	l0+8(FP),O
E	O,O;A(K)(O),K;AH	56(I),(O,T);AE	T,K;AP	a4;J	K<<4,O,K;AH(K),(K,AB);C	Ty6(SB),F;AE	F,K;s	a3;A	G,36a;C(AB),H;C	G,F;C	I,G;N(H)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:A	36a,F;J	F,G,G;a2:
A G,r0+24(FP)
L(M)
a3:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a4:N	Tbnd(SB);a5:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a6:N	Tbnd(SB);AR$0

TEXT ·Fn36242(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;R	H,I;As	a0;C	32(G),K;J$56,F,O;E	O,O;A(K)(O),K;AH	56(G),(O,T);AE	T,K;AP	a3;J	K<<4,O,K;AH(K),(K,AB);C	Ty10(SB),F;AE	F,K;s	a2
C	G,m+0(FP)
C(AB),K;c$1,I,I;C	H,F;C	I,H;N(K)
C	m+0(FP),I
A	40(I),I;Q	I,a1;C	Y,G
A G,r0+24(FP)
L(M)
a0:C	Y,G;a1:
A G,r0+24(FP)
L(M)
a2:C	K,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn36250(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R	F,H;As	a0;C	32(G),H;E	F,F;W(H)(F),F;R$10,F;s	a0;C$1,G;U	a1;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)

TEXT ·Fn36251(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),F;E	H,H;A(F)(H),I;E	I,I;W(F)(I),I;C	·_consts+2936(SB),O;J	O,I,I;E	I,I;W(F)(I),I;E	K,K;Z	I,(F)(K);A(F)(H),I;J$1,I,I;A	I,(F)(H);C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn36255(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;R	H,I;As	a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	I,l2+16(FP)
C	32(G),K;U	a2;a0:R	H,I;u	EQ,G
A G,r0+24(FP)
L(M)
a1:C	32(H),O;C	H,G
A	l0+8(FP),F
C	O,K;C	I,H
A	l2+16(FP),I
a2:E	F,O;A(K)(O),K;AH	56(G),(O,T);AE	T,K;AP	a5;J	K<<4,O,K;AH(K),(K,AB);C	Ty6(SB),O;AE	O,K;s	a4;A	H,36a;C(AB),I;C	H,F;N(I)
C	m+0(FP),H
A	40(H),I;P	I,a3;A	36a,I;J	I,G,I
A	l2+16(FP),K
R	I,K;AK	a1;C	I,H;C	K,I;U	a0;a3:C	Y,G
A G,r0+24(FP)
L(M)
a4:C	K,G;C	O,F;C	Ty1(SB),H;N	Tsig(SB);a5:N	Tbnd(SB);AR$0

TEXT ·Fn36264(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	I,32a;C	H,G;C$3,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:
A	l0+8(FP),H
J	G<<2,H,H;E	H,H;C	32a,I;A(I)(H),H;E	H,H;J	G<<1,G,I
A	l1+12(FP),K
c	I,K,I;C$16,K;c	I<<3,K,I;A	I,I;q$31,I,I;Aa	I,H,H;q$255,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36265(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;AQ$500,F;Ag	a0;C	32(G),H;C	·_consts+2944(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8984311,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36285(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$127,F;AK	a0;C	32(G),I;C	·_consts+2952(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36297(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$1,F,I;R	I,H;As	a0;C	32(G),H;E	I,I;W(H)(I),I;R$10,I;s	a0;E	F,F;W(H)(F),F;Q	F,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36299(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C$1114111,H;R	H,F;C$-400,H;C$4,I;n	HI,H,I,H;C$65535,I;R	I,F;C$2,F;n	LS,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36307(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$1,F,I;R	I,H;As	a0;C	32(G),H;E	F,F;W(H)(F),F;R$10,F;s	a0;E	I,F;W(H)(F),F;Q	F,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36317(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$3,F,I;E	I,I;W(H)(I),I;J$2,F,K;E	K,K;W(H)(K),K;E	F,O;W(H)(O),O;J$1,F,F;E	F,F;W(H)(F),F;An$16,O,$7,H;AF	F<<8,H,F;AF	K,F,F;AF	F<<8,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36318(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	H,H;Ah$16,F,K;w	K,F,K;C$4278255360,O;q	O,K,K;Ah$8,F,F;w	K>>8,F,F;A	F,(I)(H);C$4,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36324(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;E	F,I;W(H)(I),I;J$1,F,K;E	K,K;W(H)(K),K;J$3,F,O;E	O,O;W(H)(O),O;J$2,F,F;E	F,F;W(H)(F),F;An$16,O,$7,H;AF	F<<8,H,F;AF	K,F,F;AF	F<<8,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36354(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+2960(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36358(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+2968(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36362(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+2976(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36366(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+2984(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36370(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+2992(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36371(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3000(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36375(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3008(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36376(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3016(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36380(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3024(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36384(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3032(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36385(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3040(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36389(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3048(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36393(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3056(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36397(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3064(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36401(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3072(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3641(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;N ·gcasmFwdFn13255(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a1;C	32(F),F;P	G,a0
A	l1+12(FP),H
J$8,H,H;E	H,H;C$1,I;A	I,(F)(H);C$-1,G
A G,r0+16(FP)
L(M)
a0:
A	l1+12(FP),H
E	H,I;A	G,(F)(I);J$8,H,H;E	H,H;C$775,I;A	I,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36430(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$255,F;AK	a0;C	32(G),I;C	·_consts+3080(SB),K;J	F<<1,K,F;E	F,F;y(I)(F),F;E	F,F;A	H,H;q$31,H,H;Aa	H,F,F;q$1,F,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36434(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),K;J$500,F,O;E	O,O;A(K)(O),K;C$23344,O;R	O,K;s	a3;P	H,a0;C	Y,H;U	a1;a0:AF	H,I,K;UMULL	I,H,H;R$65536,K;Ag	a1;Aa$32,H,I;R$0,I;C$-1,I;n	NE,I,H,H;a1:A	H,84a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;Q	G,a2
C	m+0(FP),K
C	32(K),O;c$4,G,T;E	T,T;W(O)(T),O;AU$3,O;z	a2;A	84a,F;Q	F,a2;A	G,76a;C	Y,H;C	F,I;C	G,F;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	76a,G;a2:
A G,r0+24(FP)
L(M)
a3:AI	I,H,F;A	F,72a;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;Q	G,a4
C	m+0(FP),K
C	32(K),O;c$4,G,T;E	T,T;W(O)(T),O;AU$3,O;z	a4;A	72a,F;Q	F,a4;A	G,80a;C	Y,H;C	F,I;C	G,F;C	K,G;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	80a,G;a4:
A G,r0+24(FP)
L(M)

TEXT ·Fn36472(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$540,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$20,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a1:C$38,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36473(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$540,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$24,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36474(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$144,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$20,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a1:C$38,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36482(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$16540,I;J	I,F,F;J	I,H,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;P	G,a0
C	m+0(FP),F
C	32(F),F
A	l0+8(FP),H
J$16,H,H;E	H,H;y(F)(H),H
A	l1+12(FP),I
J$16,I,I;E	I,I;y(F)(I),F;c	F,H,G;a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn36489(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$6,F,F;E	F,F;y(G)(F),I;AF	H,I,H;q$65535,H,K;R	K,I;z	a0;AC	H,(G)(F);a0:
L(M)

TEXT ·Fn36494(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$28,F,F;E	F,F;A(G)(F),I;J$1,I,I;A	I,(G)(F);E	H,I;C$-128,K;Z	K,(G)(I);y(G)(F),F;J$12,H,H;E	H,H;AG$8,F,$24,I;AF	F<<8,I,F;q$65535,F,F;A	F,(G)(H)
L(M)

TEXT ·Fn36496(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),F;AQ$1,F;z	a0
C	G,m+0(FP)
C	I,64a;C G,8a;A F,16a;N ·gcasmFwdFn14042(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;C	64a,I;C$-1,K;A	K,(H)(I);a0:
L(M)

TEXT ·Fn3651(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;C	·_consts+368(SB),H;C	Y,(F)(H);C	·_consts+376(SB),H;A	Y,(F)(H);C	·_consts+384(SB),H;C	Y,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3653(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$16,F,H;E	H,H;C	Y,(G)(H);J$8,F,H;E	H,H;A	Y,(G)(H);E	F,H;C$2199023255552,I;C	I,(G)(H);J$24,F,F;E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn36534(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),O;A	O,68a;c$1024,O,O;A	O,80(G);C$1024,I;C	H,K;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn36535(SB);A 32a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(O)
A G,r0+16(FP)
L(M)

TEXT ·Fn36551(SB),$176-52
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C l5+32(FP),T
A l6+40(FP),V
C	T,X;C	V,g;C	Y,d;C	Y,f;C	K,T;C	O,V;C	H,K;C	I,O;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;C X,48a;A g,56a;C d,64a;A f,72a;N ·gcasmFwdFn36552(SB);A 80a,G
C	m+0(FP),j
A	40(j),j;Q	j,a0;C	Y,G
A G,r0+48(FP)
L(M)
a0:
A G,r0+48(FP)
L(M)

TEXT ·Fn36553(SB),$176-52
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C l5+32(FP),T
A l6+40(FP),V
C	T,X;C	V,g;C	Y,d;C$2,f;C	K,T;C	O,V;C	H,K;C	I,O;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;C X,48a;A g,56a;C d,64a;A f,72a;N ·gcasmFwdFn36552(SB);A 80a,G
C	m+0(FP),j
A	40(j),j;Q	j,a0;C	Y,G
A G,r0+48(FP)
L(M)
a0:
A G,r0+48(FP)
L(M)

TEXT ·Fn36554(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$48,F;As	a0;C$8527166,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;C	·_consts+3088(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn36577(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A	80(G),K;A	K,64a;c$16,K,I;A	I,68a;A	I,80(G);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn36575(SB)
C	m+0(FP),K
C	32(K),O;A	68a,T;E	T,T;A(O)(T),G;A	64a,O;A	O,80(K)
A G,r0+24(FP)
L(M)

TEXT ·Fn36583(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn36592(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,I;U	a2;a0:C	32(G),I;E	F,K;A(I)(K),K;R$3,K;z	a1;C	Y,I;U	a2;a1:J$12,F,K;E	K,K;A(I)(K),F;C$9205723,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G;R$0,G;u	EQ,I;a2:C	I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3660(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+376(SB),G;E(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn36602(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn36603(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;Q	G,a2;C	32(H),I;J$256,G,K;E	K,K;A(I)(K),I;R$1,I;z	a2;A	G,68a;C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn36595(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:A	68a,G;a2:
A G,r0+16(FP)
L(M)

TEXT ·Fn36620(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$256,F,I;E	I,I;A(H)(I),I;R$1,I;s	a1;C	Y,F;U	a2;a1:J$628,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36622(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$672,F,I;E	I,I;A(H)(I),I;AQ$1,I;s	a0;J$332,F,F;E	F,F;A(H)(F),I;a0:C	I,G
A G,r0+16(FP)
L(M)
a1:C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36623(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$256,F,I;E	I,I;A(H)(I),I;Q	I,a1;C	Y,F;U	a2;a1:J$728,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36629(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l0+8(FP),F
P	F,a0
C	m+0(FP),I
C	Y,K;U	a8;a0:AQ$1,G;s	a1;J$140,F,I;C	I,K
C	m+0(FP),I
U	a8;a1:
C	m+0(FP),I
C	32(I),K;J$1,G,O;J$152,F,T;E	T,T;A(K)(T),V;R	O,V;Ag	a2;c	G,V,O;c$1,O,O;A	O,(K)(T);J$148,F,O;E	O,O;A(K)(O),T;J	G,T,V;J$1,V,V;A	V,(K)(O);J$144,F,O;E	O,O;A(K)(O),K;J	K,T,K;U	a8;a2:A	G,56a;C	T,64a;R$1024,O;Ag	a6;AQ$9,O;As	a3;C	Y,K;U	a8;a3:J$9,G,F;C	I,G;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;P	G,a4
C	m+0(FP),I
C	Y,K;U	a8;a4:
C	m+0(FP),I
C	32(I),K
A	l0+8(FP),O
J$156,O,T;E	T,T;A(K)(T),V;A	56a,X;J	X,V,V;J$9,V,V;A	V,(K)(T);J$144,O,O;E	O,O;J$8,G,T;A(K)(O),V;P	V,a5;C	64a,V;A	Y,(K)(V);A	G,(K)(O);E	G,O;A	Y,(K)(O);C	T,K;U	a8;a5:E	V,O;A(K)(O),V;E	G,X;A	V,(K)(X);A	G,(K)(O);C	T,K;U	a8;a6:C	I,G;C$2048,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;P	G,a7
C	m+0(FP),I
C	Y,K;U	a8;a7:
C	m+0(FP),I
C	32(I),K
A	l0+8(FP),O
J$144,O,T;E	T,T;A(K)(T),V;A	G,(K)(T);E	G,T;A	V,(K)(T);J$156,O,T;E	T,T;A(K)(T),V;J$2048,V,V;A	V,(K)(T);C$2043,T;A	56a,V;c	V,T,T;C	64a,X;A	T,(K)(X);J$148,O,O;E	O,O;J$5,V,T;A	T,(K)(O);J$4,G,K;a8:Q	K,a9;A	K,60a;C	I,G;C	K,F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37985(SB);A 24a,G;A	60a,K;a9:C	K,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3664(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$24,F,I;E	I,K;A(H)(K),H;Q	H,a0
A	F,l0+8(FP)
C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn3669(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn3666(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn35911(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn36664(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$9844351,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$128,F,F;E	F,F;A(H)(F),F;R$0,F;C$9844351,H;n	NE,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36677(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$256,F,I;E	I,I;A(H)(I),I;R$1,I;s	a1;C	Y,F;U	a2;a1:J$275,F,F;E	F,F;W(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36678(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G;U	a2;a0:C	32(G),H;J$256,F,I;E	I,I;A(H)(I),H;R$1,H;s	a1;C$-1,G;U	a2;a1:
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn36714(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a3;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn367(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$17,F;AK	a0;C	32(G),H;C	·_consts+16(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C$8984268,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36707(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$220,F,O;E	O,O;A(K)(O),O;Q	O,a0
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
J$792,F,O;E	O,O;A(K)(O),O;J$800,F,T;E	T,T;A(K)(T),K;J	K,O,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn36734(SB)
C	m+0(FP),K
A	40(K),O;P	O,a1;C	32(K),K
A	l0+8(FP),F
A	l1+12(FP),H
a0:J$800,F,G;E	G,G;A	H,(K)(G)
L(M)
a1:
L(M)

TEXT ·Fn36725(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn36633(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),I
A	l0+8(FP),F
J$260,F,K;E	K,K;C$2,O;A	O,(I)(K);C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn36594(SB)
C	m+0(FP),I
A	40(I),K;Q	K,a1;a0:
L(M)
a1:C	32(I),G
A	l0+8(FP),F
J$256,F,F;E	F,F;C$1,H;A	H,(G)(F)
L(M)

TEXT ·Fn36740(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;E	F,I;A(H)(I),H;C$26626304,I;R	I,H;z	a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn36754(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$869,H,K;E	K,K;C$1,O;Z	O,(I)(K);P	F,a0;C	Y,F;U	a3;a0:E	F,K;A(I)(K),K;Q	K,a1;C	Y,F;U	a3;a1:J$1784,F,F;E	F,F;A(I)(F),F;P	F,a2;C	Y,F;U	a3;a2:E	F,F;A(I)(F),F;E	F,F;A(I)(F),F;a3:Q	F,a4;J$870,H,F;E	F,F;Z	O,(I)(F);a4:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36775(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$41,F;As	a0;C$9844351,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;C	·_consts+3096(SB),I;J	F<<3,I,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn36789(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;E	H,K;A(I)(K),K;R	F,K;AK	a0;J$4,H,H;E	H,H;A(I)(H),H;R	F,H;u	LO,F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36802(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;W(H)(F),F;R$127,F;C$-1,H;C$1,I;n	EQ,H,I,I;R$32,F;n	LO,H,I,H;R$0,F;n	NE,H,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36811(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;Z(H)(F),F;q$254,F,H;R$0,F;C$1,F;C$2,I;n	GE,F,I,F;R$142,H;C$3,H;n	EQ,H,F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36829(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;Z(H)(F),F;J$95,F,H;q$255,H,H;R$63,H;C$1,H;C$2,I;n	LO,H,I,I;R$0,F;n	GE,H,I,G
A G,r0+16(FP)
L(M)

TEXT ·Fn36841(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;R$41,F;AK	a0;C	32(G),I;Af$5,F,K;c	F<<2,K,K;C	·_consts+3104(SB),O;J	O,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty6(SB),F;AE	F,I;s	a2
C	G,m+0(FP)
C(AB),I;C	H,F;N(I)
C	m+0(FP),H
A	40(H),H;Q	H,a1;C	Y,G
A G,r0+16(FP)
L(M)
a0:C$1,G;a1:
A G,r0+16(FP)
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn36849(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn17985(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C	Y,H;C$16,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a0:
L(M)
a1:
L(M)

TEXT ·Fn36855(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn18694(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C	Y,H;C$16,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a0:
L(M)
a1:
L(M)

TEXT ·Fn369(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$60,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn37002(SB),$64-36
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
A l3+28(FP),K
Z(G),l;C$4294967296,O;AE	O,H;AP	a0;C	32(G),O;C	·_consts+3112(SB),T;A(O)(T),O;AH	56(G),(T,V);AE	V,O;AP	a4;J	O<<4,T,O;AH(O),(O,AB);C	Ty20(SB),T;AE	T,O;s	a3;C(AB),O;N(O)
C	m+0(FP),O
A	40(O),O;P	O,a1
A G,r0+32(FP)
L(M)
a0:C G,8a;N ·gcasmFwdFn37036(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1;N Hp14(SB);U	a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:U	a2;a3:C	O,G;C	T,F;C	Ty1(SB),H;N	Tsig(SB);a4:N	Tbnd(SB);AR$0

TEXT ·Fn37007(SB),$64-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),V;C	·_consts+3120(SB),X;A(V)(X),V;AH	56(G),(X,g);AE	g,V;AP	a1;J	V<<4,X,V;AH(V),(V,AB);C	Ty25(SB),X;AE	X,V;s	a0;C(AB),V;C	Y,O;C	K,T;C	I,K;C$40,I;N(V)
L(M)
a0:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a1:N	Tbnd(SB);AR$0

TEXT ·Fn37015(SB),$64-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C l2+16(FP),I
A l3+24(FP),K
A l4+28(FP),O
C	32(G),V;C	·_consts+3128(SB),X;A(V)(X),V;AH	56(G),(X,g);AE	g,V;AP	a1;J	V<<4,X,V;AH(V),(V,AB);C	Ty26(SB),X;AE	X,V;s	a0;C(AB),V;C	O,T;C	Y,O;N(V)
L(M)
a0:C	V,G;C	X,F;C	Ty1(SB),H;N	Tsig(SB);a1:N	Tbnd(SB);AR$0

TEXT ·Fn37020(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	K,64a;C	Y,H;C$200,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB)
A	l0+8(FP),K
J$228,K,O;E	O,O;C$7936,T;C	64a,V;AC	T,(V)(O);J$224,K,K;E	K,K;A	Y,(V)(K);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37046(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),K;Q	K,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,48a;C	K,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),F
C	48a,I;a0:C	Y,(H)(I);J$8,F,F;E	F,F;A	Y,(H)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37068(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),I;C	·_consts+3136(SB),K;A(I)(K),I;Q	I,a0
C	G,m+0(FP)
C G,8a;S(F,H),16a;N ·gcasmFwdFn37067(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn37102(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+896(SB),H;A	Y,(G)(H);C	·_consts+904(SB),H;R$0,F;C$23486,I;n	NE,F,I,F;A	F,(G)(H)
L(M)

TEXT ·Fn37118(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:C	32(G),H;a2:E	F,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn37119(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn37132(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:C	32(G),H;a2:E	F,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn37119(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn37144(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:C	32(G),H;a2:E	F,I;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn37145(SB)
C	m+0(FP),G
A	40(G),H;P	H,a3;A	52a,F;P	F,a1;U	a0;a3:
L(M)

TEXT ·Fn37174(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,F;U	a2;a0:C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;P	F,a1;C	Y,F;U	a2;a1:J$100,F,F;E	F,F;A(H)(F),F;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37180(SB),$64-8
D
C m+0(FP),G
C	32(G),H;C	·_consts+3144(SB),I;A(H)(I),H;P	H,a0
C	G,m+0(FP)
C$4,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;C	·_consts+3144(SB),I;A	G,(H)(I);a0:
L(M)

TEXT ·Fn37235(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
R$0,K;C$9769113,T;C$9767671,V;n	NE,T,V,K;C	Y,H;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn37099(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a0
L(M)
a0:
L(M)

TEXT ·Fn37353(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a1;C	32(G),H;J$1,F,I;E	I,I;W(H)(I),I;R$1,I;s	a0
C	G,m+0(FP)
A	F,l0+8(FP)
J$4,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn37354(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;W(H)(I),I;R$1,I;s	a0;J$16,F,I;E	I,I;C(H)(I),I;J$8,F,F;E	F,F;C(H)(F),F;AE	I,F;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37360(SB),$16-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;W(H)(I),I;R$1,I;s	a0;J$8,F,I;E	I,I;C(H)(I),I;J$16,F,F;E	F,F;C(H)(F),F;c	F,I,F;U	a1;a0:C	Y,F;a1:C	F,G
C G,r0+16(FP)
L(M)

TEXT ·Fn37370(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
C	32(G),I;J$8,F,K;E	K,K;C(I)(K),K;AE	K,H;As	a0;E	F,F;Z	Y,(I)(F);C$-1,G
A G,r0+24(FP)
L(M)
a0:J$16,F,K;E	K,K;C	H,(I)(K);E	F,F;C$1,H;Z	H,(I)(F);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn37392(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn37524(SB)
C	m+0(FP),G
A	40(G),H;P	H,a2;C	32(G),H
A	l0+8(FP),I
E	I,K;A(H)(K),F;Q	F,a0;A	F,52a;C G,8a;A F,16a;N ·gcasmFwdFn37382(SB)
C	m+0(FP),G
A	52a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
a0:J$4,I,I;E	I,I;A(H)(I),F;Q	F,a1;A	F,48a;C G,8a;A F,16a;N ·gcasmFwdFn37382(SB)
C	m+0(FP),G
A	48a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)
a2:
L(M)

TEXT ·Fn374(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C$1,F;C$104,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	G,68a;C	G,F
A	l0+8(FP),H
C	I,G;C$104,I;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);A	68a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37404(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
C	32(G),H;U	a2;a0:
L(M)
a1:
C	m+0(FP),I
C	32(I),H;C	I,G;A	52a,F;a2:A	F,48a;E	F,I;J$12,F,K;E	K,K;A(H)(K),F;A(H)(I),H;A	H,52a;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	48a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);A	52a,G;P	G,a1;U	a0

TEXT ·Fn37422(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37439(SB);C 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;AY$63,G,a2;C	32(K),O
A	l0+8(FP),F
J$28,F,T;E	T,T;A(O)(T),O;C	G,H
A	l2+16(FP),I
C	K,G;C	O,K;C G,8a;A F,16a;C H,24a;S(I,K),32a;N ·gcasmFwdFn37424(SB);A 40a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn37426(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C$-1,G
A G,r0+16(FP)
L(M)
a0:C	32(G),H;J$12,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;J$24,F,F;E	F,F;A(H)(F),F;AG$6,F,$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37430(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
A l3+28(FP),K
C	32(G),O;J$48,F,T;E	T,T;C(O)(T),T;AE	T,H;Ag	a0;C$18,H;U	a3;a0:J$64,F,T;E	T,T;A(O)(T),T;AY$3,I,a1;J	H<<4,T,V;J$4,V,V;E	V,V;A(O)(V),V;P	V,a4;a1:J	H<<4,T,T;E	T,V;A(O)(V),V;P	V,a2;C$18,H;U	a3;a2:AY$3,I,a4;J$12,T,T;E	T,T;W(O)(T),T;AS$0,T,a4;C$23,H;a3:
C	G,m+0(FP)
A	K,l3+28(FP)
J$8,F,O;R$0,K;n	NE,K,O,F;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37398(SB)
C	m+0(FP),G
C	32(G),O
A	l2+24(FP),I
A	l3+28(FP),K
C	Y,V;a4:P	V,a5;C	Y,G
A G,r0+32(FP)
L(M)
a5:J$48,V,T;E	T,T;A(O)(T),F;C	Y,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn37517(SB);A 32a,G
A G,r0+32(FP)
L(M)

TEXT ·Fn37457(SB),$16-24
D
C m+0(FP),G
C l0+8(FP),F
C$16383,H;J	F,H,H;Aa$14,H,H;J	H<<2,H,H;J	F,H,H;J$6,H,H;AE	H,F;C$-1,F;n	HI,F,H,G
C G,r0+16(FP)
L(M)

TEXT ·Fn37478(SB),$64-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37949(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;AS$31,G,a0;C	32(H),F;C	·_consts+832(SB),H;A(F)(H),H
A	l0+8(FP),I
Q	I,a0;J$4,I,K;E	K,K;A	H,(F)(K);E	I,H;C$4,I;A	I,(F)(H);a0:A	G,G
C G,r0+16(FP)
L(M)
a1:C	Y,G
C G,r0+16(FP)
L(M)

TEXT ·Fn37490(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;C$878082192,I;A	I,(G)(H);E	F,F;C$2541551403134113400,H;C	H,(G)(F)
L(M)

TEXT ·Fn37509(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37439(SB);C 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;AY$63,G,a2
A	l0+8(FP),F
C	G,H
A	l2+16(FP),I
C	K,G
A	l3+20(FP),K
C G,8a;A F,16a;C H,24a;S(I,K),32a;N ·gcasmFwdFn37510(SB);A 40a,G
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:
A G,r0+24(FP)
L(M)
a2:C$-1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn37514(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a8;C	32(G),H;E	F,I;J$4,F,F;E	F,F;y(H)(F),F;A(H)(I),I;Q	I,a7;R$23,F;Ag	a6;AU$3,I;s	a0;C$-1,V;U	a4;a0:E	I,K;W(H)(K),K;MVN	K,K;q$255,K,K;C	·_consts+3152(SB),O;J	K<<2,O,K;E	K,K;A(H)(K),K;J$1,I,T;w$16777215,K,V;AU$3,T;s	a1;c$1,F,F;C	T,I;U	a4;a1:J$1,I,T;E	T,T;W(H)(T),T;w	K,T,K;w$16777215,K,K;q$255,K,K;J	K<<2,O,K;E	K,K;A(H)(K),K;E	V,T;J$2,I,V;w	T>>8,K,K;AU$3,V;s	a2;c$2,F,F;C	V,I;C	K,V;U	a4;a2:J$2,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;J$3,I,V;w	K>>8,T,K;AU$3,V;s	a3;c$3,F,F;C	V,I;C	K,V;U	a4;a3:J$3,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,O;E	O,O;A(H)(O),O;E	K,K;J$4,I,I;c$4,F,F;w	K>>8,O,V;a4:E	F,K;C$3435973837,O;Av	O,K,K;Aa$36,K,K;R$1,K;s	a5;C	Y,d;C	Y,g;C	Y,X;C	Y,T;U	an;a5:c$1,K,O;C	I,G;C	Y,T;C	Y,X;C	Y,g;C	Y,d;U	am;a6:C$-1,G;U	aa;a7:C	Y,G;U	a9;a8:C	Y,G;a9:
A G,r0+16(FP)
L(M)
aa:R$8,F;AP	ak;ab:Q	F,ai;E	I,K;W(H)(K),K;w	K,G,K;q$255,K,K;C	·_consts+3152(SB),O;J	K<<2,O,K;E	K,K;A(H)(K),K;E	G,T;w	T>>8,K,K;R$1,F;s	ac;C	K,G;U	ai;ac:J$1,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;w	K>>8,T,K;R$2,F;s	ad;C	K,G;U	ai;ad:J$2,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;w	K>>8,T,K;R$3,F;s	ae;C	K,G;U	ai;ae:J$3,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;w	K>>8,T,K;R$4,F;s	af;C	K,G;U	ai;af:J$4,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;w	K>>8,T,K;R$5,F;s	ag;C	K,G;U	ai;ag:J$5,I,T;E	T,T;W(H)(T),T;w	K,T,T;q$255,T,T;J	T<<2,O,T;E	T,T;A(H)(T),T;E	K,K;w	K>>8,T,K;R$6,F;s	ah;C	K,G;U	ai;ah:J$6,I,F;E	F,F;W(H)(F),F;w	K,F,F;q$255,F,F;J	F<<2,O,F;E	F,F;A(H)(F),F;E	K,H;w	H>>8,F,G;ai:MVN	G,G;U	a9;aj:C	K,G;ak:E	I,K;W(H)(K),K;w	K,G,K;q$255,K,K;E	G,O;J$1,I,T;E	T,T;W(H)(T),T;J$2,I,V;E	V,V;W(H)(V),V;J$3,I,X;E	X,X;W(H)(X),X;J$4,I,g;E	g,g;W(H)(g),g;C	·_consts+3152(SB),d;J	K<<2,d,K;E	K,K;A(H)(K),K;w	O>>8,K,K;w	K,T,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;w	K,V,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;w	K,X,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;w	K,g,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;J$5,I,O;E	O,O;W(H)(O),O;w	K,O,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;J$6,I,O;E	O,O;W(H)(O),O;w	K,O,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;J$7,I,O;E	O,O;W(H)(O),O;w	K,O,O;q$255,O,O;J	O<<2,d,O;E	O,O;A(H)(O),O;E	K,K;w	K>>8,O,K;J$8,I,I;c$8,F,F;R$7,F;AK	aj;C	K,G;U	ab;al:c$1,O,O;J$20,I,I;am:E	I,f;A(H)(f),f;w	f,V,V;AG$22,V,$10,f;q$1020,f,f;AG$14,V,$18,j;q$1020,j,j;AG$6,V,$26,k;q$1020,k,k;q$255,V,V;J$16,I,r;E	r,r;A(H)(r),r;w	T,r,T;AG$22,T,$10,r;q$1020,r,r;AG$14,T,$18,v;q$1020,v,v;AG$6,T,$26,AA;q$1020,AA,AA;q$255,T,T;J$12,I,AD;E	AD,AD;A(H)(AD),AD;w	X,AD,X;AG$22,X,$10,AD;q$1020,AD,AD;AG$14,X,$18,AT;q$1020,AT,AT;AG$6,X,$26,AM;q$1020,AM,AM;AH	·_consts+3176(SB),(AJ,AO);J	k,AJ,k;E	k,k;A(H)(k),k;J	V<<2,AO,V;E	V,V;A(H)(V),V;w	k,V,V;J	AA,AJ,k;E	k,k;A(H)(k),k;J	T<<2,AO,T;E	T,T;A(H)(T),T;w	k,T,T;J	AM,AJ,k;E	k,k;A(H)(k),k;q$255,X,X;J	X<<2,AO,X;E	X,X;A(H)(X),X;w	k,X,X;J$8,I,k;E	k,k;A(H)(k),k;w	g,k,g;AG$22,g,$10,k;q$1020,k,k;AG$14,g,$18,AA;q$1020,AA,AA;AG$6,g,$26,AM;q$1020,AM,AM;J	AJ,AM,AM;E	AM,AM;A(H)(AM),AM;q$255,g,g;J	g<<2,AO,g;E	g,g;A(H)(g),g;w	AM,g,g;J$4,I,AM;E	AM,AM;A(H)(AM),AM;w	d,AM,d;AG$22,d,$10,AM;q$1020,AM,AM;AH	·_consts+3160(SB),(AN,AW);J	f,AN,f;E	f,f;A(H)(f),f;J	j,AW,j;E	j,j;A(H)(j),j;w	j,V,V;w	f,V,V;J	r,AN,f;E	f,f;A(H)(f),f;J	v,AW,j;E	j,j;A(H)(j),j;w	j,T,T;w	f,T,T;J	AD,AN,f;E	f,f;A(H)(f),f;J	AT,AW,j;E	j,j;A(H)(j),j;w	j,X,X;w	f,X,X;J	k,AN,f;E	f,f;A(H)(f),f;J	AA,AW,j;E	j,j;A(H)(j),j;w	j,g,g;w	f,g,g;J	AM,AN,f;E	f,f;A(H)(f),f;AG$14,d,$18,j;q$1020,j,j;J	j,AW,j;E	j,j;A(H)(j),j;AG$6,d,$26,k;q$1020,k,k;J	AJ,k,k;E	k,k;A(H)(k),k;q$255,d,d;J	d<<2,AO,d;E	d,d;A(H)(d),d;w	k,d,d;w	j,d,d;w	f,d,d;R$1,O;s	al;Af$2,K,O;J	O<<2,O,O;J	O,G,O;c$20,O,I;an:J$16,I,O;E	O,O;A(H)(O),O;J$12,I,f;E	f,f;A(H)(f),f;J$8,I,j;E	j,j;A(H)(j),j;J$4,I,k;E	k,k;A(H)(k),k;E	I,r;A(H)(r),r;w	r,V,V;q$255,V,r;E	V,V;C	·_consts+3152(SB),v;J	r<<2,v,r;E	r,r;A(H)(r),r;w	V>>8,r,V;q$255,V,r;J	r<<2,v,r;E	r,r;A(H)(r),r;E	V,V;w	V>>8,r,V;q$255,V,r;J	r<<2,v,r;E	r,r;A(H)(r),r;E	V,V;w	V>>8,r,V;q$255,V,r;J	r<<2,v,r;E	r,r;A(H)(r),r;w	r,d,d;w	d,k,d;E	V,V;w	V>>8,d,V;q$255,V,d;J	d<<2,v,d;E	d,d;A(H)(d),d;E	V,V;w	V>>8,d,V;q$255,V,d;J	d<<2,v,d;E	d,d;A(H)(d),d;E	V,V;w	V>>8,d,V;q$255,V,d;J	d<<2,v,d;E	d,d;A(H)(d),d;E	V,V;w	V>>8,d,V;q$255,V,d;J	d<<2,v,d;E	d,d;A(H)(d),d;w	d,g,g;w	g,j,g;E	V,V;w	V>>8,g,V;q$255,V,g;J	g<<2,v,g;E	g,g;A(H)(g),g;E	V,V;w	V>>8,g,V;q$255,V,g;J	g<<2,v,g;E	g,g;A(H)(g),g;E	V,V;w	V>>8,g,V;q$255,V,g;J	g<<2,v,g;E	g,g;A(H)(g),g;E	V,V;w	V>>8,g,V;q$255,V,g;J	g<<2,v,g;E	g,g;A(H)(g),g;w	g,X,X;w	X,f,X;E	V,V;w	V>>8,X,V;q$255,V,X;J	X<<2,v,X;E	X,X;A(H)(X),X;E	V,V;w	V>>8,X,V;q$255,V,X;J	X<<2,v,X;E	X,X;A(H)(X),X;E	V,V;w	V>>8,X,V;q$255,V,X;J	X<<2,v,X;E	X,X;A(H)(X),X;E	V,V;w	V>>8,X,V;q$255,V,X;J	X<<2,v,X;E	X,X;A(H)(X),X;w	X,T,T;w	T,O,O;E	V,T;w	T>>8,O,O;q$255,O,T;J	T<<2,v,T;E	T,T;A(H)(T),T;E	O,O;w	O>>8,T,O;q$255,O,T;J	T<<2,v,T;E	T,T;A(H)(T),T;E	O,O;w	O>>8,T,O;q$255,O,T;J	T<<2,v,T;E	T,T;A(H)(T),T;E	O,O;w	O>>8,T,O;q$255,O,T;J	T<<2,v,T;E	T,T;A(H)(T),T;E	O,O;J$20,I,I;C$-20,V;AL	V,F,K,F;w	O>>8,T,G;U	aa

TEXT ·Fn37516(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
J$12,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a0:
L(M)

TEXT ·Fn37520(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a1
C	G,m+0(FP)
C	32(G),K;E	H,O;A(K)(O),O;J$4,H,T;E	T,T;y(K)(T),I;C	O,H;C G,8a;S(F,H),16a;C I,24a;N ·gcasmFwdFn37437(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37529(SB),$112-24
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),T;J$24,F,V;E	V,V;A(T)(V),F;A	80(G),T;A	T,92a;c$16,T,V;A	V,80(G);c$4,T,H;C$28254700,I;C$28254704,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn14097(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;AQ$1,G;s	a0;C$-1,G;U	a5;a0:A	G,100a;C	·_consts+3192(SB),I;A(V)(I),H;A	H,96a;C	G,F;C	T,G;C G,8a;S(F,H),16a;N ·Fn37760(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;P	G,a1;C	I,T;C	K,V;C	Y,G;U	a6;a1:C	·_consts+832(SB),O;A(K)(O),O;R$44,O;z	a3;c$45,O,T;R$17,T;AK	a2;C	I,T;C	K,V;U	a6;a2:R$63,O;z	a3;R$31,O;z	a3;R$2,O;z	a3;C	I,T;C	K,V;U	a6;a3:C	I,G;A	100a,F;A	96a,H;C G,8a;S(F,H),16a;N ·Fn37761(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;C	·_consts+832(SB),O;A(K)(O),O;R$54,O;z	a4;C	I,T;C	K,V;U	a6;a4:C	I,T;C	K,V;a5:C$44,F;A	F,28254668(V);a6:A	92a,F;A	F,80(T);AS$31,G,a8;C	·_consts+832(SB),F;A(V)(F),F
A	l0+8(FP),G
Q	G,a7;J$4,G,H;E	H,H;A	F,(V)(H);E	G,F;C$22,H;A	H,(V)(F);a7:C$-1,G;U	a9;a8:C	Y,G;a9:
C G,r0+16(FP)
L(M)

TEXT ·Fn37530(SB),$112-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),T;J$164,F,V;E	V,V;A(T)(V),V;Q	V,a0
A	F,l0+8(FP)
C	V,F;C G,8a;A F,16a;N ·gcasmFwdFn37923(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a7;C	32(G),T
A	l0+8(FP),F
a0:J$160,F,V;E	V,V;A(T)(V),F;A	80(G),T;A	T,92a;c$16,T,V;A	V,80(G);c$4,T,H;C$28254700,I;C$28254704,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn14097(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;AQ$1,G;z	a5;A	G,100a;C	·_consts+3192(SB),I;A(V)(I),H;A	H,96a;C	G,F;C	T,G;C G,8a;S(F,H),16a;N ·Fn37760(SB);A 24a,G;P	G,a1
C	m+0(FP),T
U	a6;a1:
C	m+0(FP),G
C	32(G),I;C	·_consts+832(SB),K;A(I)(K),I;R$44,I;z	a3;c$45,I,K;R$17,K;AK	a2;C	G,T;U	a6;a2:R$63,I;z	a3;R$31,I;z	a3;R$2,I;z	a3;C	G,T;U	a6;a3:A	100a,F;A	96a,H;C G,8a;S(F,H),16a;N ·Fn37761(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;C	·_consts+832(SB),O;A(K)(O),O;R$54,O;z	a4;C	I,T;U	a6;a4:C	I,T;C	K,V;a5:C$44,G;A	G,28254668(V);a6:A	92a,G;A	G,80(T)
L(M)
a7:
L(M)

TEXT ·Fn37533(SB),$16-24
D
C m+0(FP),G
C l0+8(FP),F
UCVTFD	F,F0;t	·gcf64_3ff0189374bc6a7f(SB),F1;AV	F1,F0,F0;Aj$(0.0),F0;Aq	a1;t	·gcf64_43f0000000000000(SB),F1;Aj	F0,F1;AK	a0;C$-1,H;U	a2;a0:FCVTZUD	F0,H;U	a2;a1:C	Y,H;a2:AE	H,F;C$-1,F;n	HI,F,H,G
C G,r0+16(FP)
L(M)

TEXT ·Fn37580(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	32(G),V;J$80,H,X;E	X,X;A(V)(X),V;R$1,V;z	a1
C	G,m+0(FP)
C$-1,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn37570(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:
A G,r0+32(FP)
L(M)
a1:C$8,G
A G,r0+32(FP)
L(M)

TEXT ·Fn37587(SB),$16-20
D
C m+0(FP),G
C l0+8(FP),F
AY$63,F,a0;C	Y,G;U	a3;a0:C	Y,G;a1:
A G,r0+16(FP)
L(M)
a2:C	H,G;a3:J$1,G,H;Aa$7,F,F;BE	F,a2;C	H,G;U	a1

TEXT ·Fn37588(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a2
C	G,m+0(FP)
C	32(G),K;E	F,O;A(K)(O),K;Q	K,a0
A	F,l0+8(FP)
A	H,l1+12(FP)
C	K,F;C$23685,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37590(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
A	l1+12(FP),H
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn37589(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$48,F,O;E	O,O;A(K)(O),K;Q	K,a0
A	F,l0+8(FP)
A	H,l1+12(FP)
C	K,F;C$23686,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37590(SB)
C	m+0(FP),G
A	40(G),K;P	K,a1
A	l0+8(FP),F
A	l1+12(FP),H
a0:C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1
L(M)
a1:
L(M)

TEXT ·Fn3759(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),H;J$8,F,I;E	I,I;A	Y,(H)(I);E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3774(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G
A	l0+8(FP),F
J$4,F,F;E	F,F;A(G)(F),F;Q	F,a0;J$8,F,F;E	F,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn37608(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn37545(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),I
A	l0+8(FP),K
J$56,K,K;E	K,K;A(I)(K),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn37613(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;Q	H,a0;E	H,H;A(I)(H),H;R$0,H;C$4,H;n	NE,H,Y,H;U	a1;a0:C	Y,H;a1:E	F,F;A	H,(I)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37614(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),I;E	F,F;A(I)(F),F;Q	F,a0;E	H,H;A	F,(I)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3762(SB),$64-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn3749(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),G
A	l0+8(FP),F
J$8,F,F;E	F,F;A(G)(F),H;c$1,H,H;A	H,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn37639(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$40,F,O;E	O,O;C$23707,T;A	T,(K)(O);J$20,F,O;E	O,O;C$23708,T;A	T,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37637(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn37641(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;P	F,a0;C$-1,K;U	a2;a0:E	F,K;A(I)(K),K;Q	K,a1;C$-1,K;U	a2;a1:J$4,F,K;E	K,K;A(I)(K),K;c$257,K,K;AQ$256,K;C$-1,K;C$312,O;n	LO,K,O,K;a2:BC$1,K;s	a3;C$11,G
A G,r0+16(FP)
L(M)
a3:J$4,F,F;E	F,F;W(I)(F),F;c$1,F,F;E	H,H;Z	F,(I)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37648(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$15,F;AK	a0;C	32(G),H;C	·_consts+3200(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$-1,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37655(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),O;J$52,F,T;E	T,T;A(O)(T),O;Q	O,a0;C$11,G;U	a1;a0:
C	G,m+0(FP)
C	K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn37546(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a2;a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn37665(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
C	32(G),G;C	·_consts+3208(SB),K;J	F,K,K;E	K,K;Z	I,(G)(K);C	·_consts+3216(SB),I;J	F,I,I;E	I,I;C	H,(G)(I);C	·_consts+3224(SB),I;J	F,I,F;E	F,F;BC$1,H;u	EQ,H;Z	H,(G)(F)
L(M)

TEXT ·Fn37696(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;J$8,F,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn37545(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0;C	32(G),I
A	l0+8(FP),K
J$304,K,K;E	K,K;A(I)(K),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),I;P	I,a0
A	l0+8(FP),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37542(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn37698(SB),$16-24
D
C m+0(FP),G
C l0+8(FP),F
UCVTFD	F,F0;t	·gcf64_3ff199999999999a(SB),F1;AV	F1,F0,F0;Aj$(0.0),F0;Aq	a1;t	·gcf64_43f0000000000000(SB),F1;Aj	F0,F1;AK	a0;C$-1,H;U	a2;a0:FCVTZUD	F0,H;U	a2;a1:C	Y,H;a2:C$65549,I;J	I,H,H;AE	H,F;C$-1,F;n	HI,F,H,G
C G,r0+16(FP)
L(M)

TEXT ·Fn377(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$12,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn37700(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;W(H)(I),I;R$1,I;s	a0;J$104,F,F;E	F,F;y(H)(F),F;R$14,F;C$2,F;n	EQ,F,Y,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37709(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$64,F;AK	a0;C	32(G),H;C	·_consts+3232(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C$20,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37725(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),I;A	I,68a;J$16,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H
A	l0+8(FP),I
J$32,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn14042(SB);A 24a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37729(SB),$32-8
D
C m+0(FP),G
AH	104(G),(H,I);C	296(H),H;C	G,F;C	I,G;N(H);q$65535,G,H;P	H,a0
L(M)
a0:
C	m+0(FP),G
C	32(G),G;C	·_consts+832(SB),F;A	H,(G)(F)
L(M)

TEXT ·Fn37736(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;A	80(G),T;c$112,T,V;A	V,80(G);c$16,T,X;E	X,X;c$24,T,g;E	g,g;c$40,T,d;E	d,d;c$48,T,f;E	f,f;c$8,T,j;E	j,j;C	Y,(O)(j);c$32,T,k;E	k,k;C	Y,(O)(k);C	Y,(O)(X);C	Y,(O)(g);C	Y,(O)(d);C	Y,(O)(f);AC	Y,(O)(j);C	·_consts+3240(SB),X;A(O)(X),X;A	X,(O)(k);J$8,F,X;E	X,X;A(O)(X),X;C$999999999,d;R	d,X;As	a0;C	T,V;C$28,X;C	O,T;C	G,O;U	a6;a0:
C	G,m+0(FP)
A	T,76a;E	F,d;C(O)(d),H;AS$63,H,a1;C	Y,F;U	a5;a1:A	V,84a;C	g,96a;A	X,80a;c$92,T,I;c$92,T,K;E	K,K;C	K,88a;A	Y,(O)(K);C	V,F;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn37734(SB)
C	m+0(FP),G
C	32(G),K;C	88a,O;A(K)(O),O;A	76a,T;c$104,T,V;E	V,V;C(K)(V),V;q$1,V,X;C	Y,g;c	X,g,d;w	d,V,V;AE$0,V;u	NE,V;AF	O,V,O;Q	O,a2;C$-1,O;U	a4;a2:AS$63,d,a3;C$-1,O;U	a4;a3:A	84a,O;E	O,O;C(K)(O),O;A	80a,V;E	V,V;J	V,O,V;AE	V,O;u	HI,O;E	O,O;c	X,O,O;q$1,O,X;c	X,g,X;w	X,O,O;AE$0,X;C$-1,X;n	LT,X,V,V;AE$0,O;n	NE,X,V,O;a4:C	96a,g;C	O,F;C	K,O;a5:C	F,(O)(g);c$48,T,F;c$88,T,H;c$52,T,K;C$1,I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn37752(SB);A 32a,G
C	m+0(FP),O
C	32(O),T;A	76a,V;c$80,V,X;E	X,X;y(T)(X),X;AF	G,X,X;q$65535,X,X;R$0,X;C$58,X;n	NE,X,Y,X;a6:A	V,80(O);Q	X,a7;C	·_consts+832(SB),F;A	X,(T)(F);C$-1,G;U	a8;a7:C	Y,G;a8:
A G,r0+16(FP)
L(M)

TEXT ·Fn37744(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn37780(SB)
C	m+0(FP),F
AH	104(F),(H,G);C	64(H),H;C	H,I
A	l0+8(FP),H
N(I);q$65535,G,F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
C	m+0(FP),H
C	32(H),H;C	·_consts+832(SB),I;A	F,(H)(I);C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37760(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),F
AH	104(F),(H,I);C	264(H),H;C	G,K;C	I,G
A	l1+12(FP),I
C	H,O
A	l0+8(FP),H
N(O);q$65535,G,H;P	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),I;A	H,(F)(I);C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37761(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
C	m+0(FP),F
AH	104(F),(H,I);C	240(H),H;C	G,K;C	I,G
A	l1+12(FP),I
C	H,O
A	l0+8(FP),H
N(O);q$65535,G,H;P	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;C	·_consts+832(SB),I;A	H,(F)(I);C$-1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37800(SB),$16-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+3248(SB),H;A(F)(H),I;C$28255056,K;R	K,I;z	a0;C$28255056,G;A	G,(F)(H);C	·_consts+3256(SB),H;A	Y,(F)(H);C	·_consts+3264(SB),H;C$8388608,I;A	I,(F)(H);C	·_consts+3272(SB),H;A	I,(F)(H);AH	·_consts+3280(SB),(H,K);A(F)(H),H;A	H,(F)(K);C	·_consts+3296(SB),H;A	I,(F)(H);C	·_consts+3304(SB),H;A	G,(F)(H);C	·_consts+3312(SB),H;A	G,(F)(H);U	a1;a0:C$28255056,G;a1:
A G,r0+8(FP)
L(M)

TEXT ·Fn37804(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),I;c$16,I,K;C	32(G),O;A	K,80(G);AU$3,F;s	a1;E	F,F;A(O)(F),F;R	F,H;s	a0;N Hp14(SB);U	a3;a0:C$-6,F;U	a2;a1:C$-28,F;a2:A	I,80(G);C	Y,H;c	F,H,H;q$-17,F,F;AQ$27,F;n	EQ,H,Y,G
A G,r0+16(FP)
L(M)
a3:U	a3

TEXT ·Fn37825(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;R$21,F;Ag	a0;C	·_consts+832(SB),F;C$28,I;A	I,(H)(F);C$-1,G
A G,r0+16(FP)
L(M)
a0:C	·_consts+3320(SB),I;J	F<<1,I,F;E	F,F;AC(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn37833(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
c$33,F,H;R$93,H;AK	a0;c$48,F,H;AF$32,F,F;c$97,F,F;R$10,H;u	LO,H;R$26,F;u	LO,F;AF	F,H,F;R$0,F;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37835(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$48,F,H;R$10,H;Ag	a2;C$131071,H;R	H,F;AK	a0;C	32(G),H;E	F,I;C	·_consts+3328(SB),K;J	I>>8,K,I;E	I,I;W(H)(I),I;AG$3,F,$5,O;AF	I<<5,O,I;J	K,I,I;E	I,I;W(H)(I),H;E	H,H;q$7,F,F;Aa	F,H,F;q$1,F,F;U	a1;a0:C$196606,H;R	H,F;u	LO,F;a1:R$0,F;u	NE,F;U	a3;a2:C$1,F;a3:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn37855(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l2+16(FP),H
R	H,G;AP	a0;A	G,68a
C	m+0(FP),G
A	l0+8(FP),F
A	l1+12(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn37985(SB);A 24a,G;A	68a,G;a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn37867(SB),$64-24
D
C m+0(FP),G
t l0+8(FP),F0
Z(G),l;t	·gcf64_c0962066151add8b(SB),F1;AZ	F0,F1,F1;t	F1,H;AG$52,H,$11,I;c$969,I,K;R$63,K;Ag	a1;R$969,I;AP	a0;t$(1.0),F1;U	a9;a0:R$1033,I;AP	a5;C	Y,I;a1:C	32(G),G;AH	·_consts+240(SB),(F,H);t(G)(F),F2;t(G)(H),F3;AH	·_consts+256(SB),(F,H);t(G)(F),F4;t(G)(H),F5;AH	·_consts+272(SB),(F,H);t(G)(F),F6;t(G)(H),F7;AH	·_consts+288(SB),(F,H);t(G)(F),F8;t(G)(H),F9;AH	·_consts+304(SB),(F,H);AV	F2,F1,F2;AZ	F3,F2,F2;At	F3,F2,F3;AV	F3,F4,F4;AV	F3,F5,F3;AZ	F3,F1,F1;AZ	F4,F1,F1;AV	F1,F1,F3;AV	F3,F3,F4;AV	F1,F6,F5;AZ	F5,F7,F5;AV	F5,F4,F4;AV	F1,F8,F5;AZ	F5,F9,F5;AV	F5,F3,F3;t	F2,K;An$4,K,$7,O;J	F,O,F;E	F,F;t(G)(F),F2;J	H,O,F;E	F,F;C(G)(F),G;AZ	F1,F2,F1;AZ	F1,F3,F1;AZ	F1,F4,F1;J	K<<45,G,G;P	I,a4;AY$31,K,a2;C$4544132024016830464,F;c	F,G,G;t	G,F2;AV	F1,F2,F1;AZ	F1,F2,F1;t	·gcf64_7f00000000000000(SB),F2;AV	F1,F2,F1;U	a9;a2:C$4602678819172646912,F;J	F,G,G;t	G,F2;AV	F1,F2,F1;AZ	F1,F2,F3;t$(1.0),F4;Aj	F4,F3;BPL	a3;AZ	F4,F3,F5;At	F3,F2,F2;AZ	F1,F2,F1;At	F5,F4,F2;AZ	F3,F2,F2;AZ	F1,F2,F1;AZ	F1,F5,F1;t$(-1.0),F2;AZ	F1,F2,F3;a3:t	·gcf64_0010000000000000(SB),F2;AV	F3,F2,F1;U	a9;a4:t	G,F2;AV	F1,F2,F3;AZ	F3,F2,F1;U	a9;a5:C$4503599627370496,K;BC	K,H;s	a6;t	Y,F1;U	a9;a6:R$2047,I;s	a7;t$(1.0),F2;AZ	F1,F2,F1;U	a9;a7:AS$63,H,a8;C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn37870(SB);t 24a,F0;t	F0,F1;U	a9;a8:C	Y,F;C G,8a;A F,16a;N ·gcasmFwdFn37871(SB);t 24a,F0;t	F0,F1;a9:t	·gcf64_7fc0000000000000(SB),F2;AV	F2,F1,F1;AV	F1,F2,F0
t F0,r0+16(FP)
L(M)

TEXT ·Fn3790(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a2;C	32(G),I;E	F,K;A(I)(K),O;Q	O,a0
C	G,m+0(FP)
C	K,64a;J$4,F,K;E	K,K;A	Y,(I)(K);C	H,F;C	O,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3782(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;C	32(I),F;C	64a,H;A	G,(F)(H);a0:
L(M)
a1:
L(M)
a2:
L(M)

TEXT ·Fn3791(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;C	O,64a;A(K)(O),K;C	H,F;C	K,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3781(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a0;C	32(K),F;C	64a,H;A	G,(F)(H);a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn37945(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,O;E	O,O;A	I,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn38018(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+24(FP)
L(M)

TEXT ·Fn37971(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	I,32a;C	H,G;C$10,F;Q F,gcasmdivs48;AQ$1,F;z gcasmdivs48;Ak F,G,G;B gcasmdivd48;gcasmdivs48:S(G,F),8a;N Hp210(SB);A 16a,G;gcasmdivd48:
A	l0+8(FP),H
E	H,I;C	32a,K;A	G,(K)(I);J$4,H,H;E	H,H;J	G,G,I;J	I<<2,I,I
A	l1+12(FP),O
c	I,O,I;A	I,(K)(H)
L(M)

TEXT ·Fn38009(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	Y,G;U	a1;a0:J$4,G,G;a1:J	F,G,I;E	I,I;A(H)(I),I;P	I,a0;Am$2,G,$30,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3814(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,F;E	F,F;A(H)(F),F;J$51,F,I;E	I,I;C$1,K;Z	K,(H)(I);J$28,F,I;E	I,I;A(H)(I),I;E	I,I;A(H)(I),I;J$4,F,F;E	F,F;A	I,(H)(F);C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3825(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),H;J$4,I,I;E	I,I;A(H)(I),I;J$28,I,I;E	I,I;A(H)(I),I;J$4,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),K;J$8,I,I;E	I,I;A	K,(H)(I);A	Y,(H)(F);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3826(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3761(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C	32(H),F;J$48,G,H;E	H,H
A	l0+8(FP),I
A	I,(F)(H);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3833(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;Q	K,a4;C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;J$4,I,K;E	K,K;A(H)(K),F;Q	F,a4;J$16,F,O;E	O,O;J$12,F,T;E	T,T;A(H)(O),V;A(H)(T),X;Q	X,a0;J$16,X,g;E	g,g;A	V,(H)(g);a0:Q	V,a1;J$12,V,V;E	V,V;A	X,(H)(V);a1:E	I,I;A(H)(I),V;R	F,V;s	a2;A(H)(T),T;A	T,(H)(I);a2:A(H)(K),I;R	F,I;s	a3;A(H)(O),I;A	I,(H)(K);a3:
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn3830(SB)
C	m+0(FP),H
A	40(H),H;P	H,a5;a4:C	Y,G
A G,r0+24(FP)
L(M)
a5:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3834(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C$2708,H;C	I,K;C$1,O;C$2709,I;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn3808(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;P	G,a0;C	32(T),F
A	l0+8(FP),H
J$160,H,I;E	I,I;Z	Y,(F)(I);J$164,H,H;E	H,H;C$2,I;A	I,(F)(H);a0:R$0,G;u	EQ,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3835(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C$2710,H;C	I,K;C	Y,O;C$2711,I;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn3808(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;P	G,a0;C	32(T),F
A	l0+8(FP),H
J$160,H,I;E	I,I;Z	Y,(F)(I);J$164,H,H;E	H,H;C$2,I;A	I,(F)(H);a0:R$0,G;u	EQ,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3840(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C$2713,H;C	I,K;C$1,O;C$2714,I;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn3808(SB);A 40a,G
C	m+0(FP),T
A	40(T),V;P	V,a1;P	G,a0;C	32(T),F
A	l0+8(FP),H
J$160,H,I;E	I,I;Z	Y,(F)(I);J$164,H,H;E	H,H;C$2,I;A	I,(F)(H);a0:R$0,G;u	EQ,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3860(SB),$48-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$56,H,H;E	H,H;A(I)(H),H;R$28,H;z	a1
C	G,m+0(FP)
E	F,H;A(I)(H),F;C G,8a;A F,16a;N ·gcasmFwdFn3908(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C$1,G
A G,r0+24(FP)
L(M)
a1:J$20,F,F;E	F,F;A(I)(F),F;J$4,F,F;E	F,F;C$2682,H;A	H,(I)(F);C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3869(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,K;C$2720,O;A	O,(F)(K);J$49,I,K;E	K,K;Z	Y,(F)(K);J$12,I,K;E	K,K;A(F)(K),K;J$4,I,I;E	I,I;A	K,(F)(I);C	H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3871(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	I,K;C$2723,O;A	O,(F)(K);J$49,I,K;E	K,K;Z	Y,(F)(K);J$12,I,K;E	K,K;A(F)(K),K;J$4,I,I;E	I,I;A	K,(F)(I);C	H,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3873(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),F;E	I,K;W(F)(K),K;J$12,H,O;E	O,O;A	K,(F)(O);J$56,H,K;E	K,K;C$12,O;A	O,(F)(K);J$4,H,H;E	H,H;C$1,K;A	K,(F)(H);J$1,I,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3912(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;Q	F,a0
C	G,m+0(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
C G,8a;A F,16a;N ·gcasmFwdFn3744(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C	32(H),F;E	G,H
A	l1+12(FP),I
A	I,(F)(H);J$4,G,G;E	G,G
A	l2+16(FP),H
A	H,(F)(G);a0:
L(M)
a1:
L(M)

TEXT ·Fn3913(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;A F,16a;N ·Fn3934(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;Q	G,a0;C	32(H),F;J$12,G,H;E	H,H
A	l2+16(FP),I
A	I,(F)(H);J$4,G,H;E	H,H
A	l1+12(FP),I
A	I,(F)(H);a0:
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn3916(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$84,F,K;E	K,K;A(I)(K),F;C$76,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3780(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F;J$44,G,H;E	H,H;C$2,I;A	I,(F)(H)
A	l0+8(FP),H
J$16,H,H;E	H,H;A(F)(H),H;J$16,G,I;E	I,I;A	H,(F)(I);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3918(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
R$36,F;As	a0;R$37,F;n	NE,F,Y,F;U	a1;a0:Af$3,F,H;J	H<<2,H,H;C$21376448,I;J	I,H,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3934(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$84,F,K;E	K,K;A(I)(K),F;C$92,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3780(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F;J$44,G,H;E	H,H;C$1,I;A	I,(F)(H)
A	l0+8(FP),H
J$16,H,H;E	H,H;A(F)(H),H;J$16,G,I;E	I,I;A	H,(F)(I);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn3938(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$64,F,F;E	F,F;A(I)(F),F;P	F,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:J$4,F,K;E	K,K;A(I)(K),K;R	K,H;z	a2;J$68,F,F;E	F,F;A(I)(F),F;P	F,a1;U	a0;a2:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4112(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	H,a1
C	G,m+0(FP)
A	F,l0+8(FP)
A	H,l1+12(FP)
C	32(G),K;J	F,H,O;c$1,O,O;E	O,O;W(K)(O),O;AH	·_consts+392(SB),(T,V);J	O,T,O;E	O,O;W(K)(O),O;E	F,X;W(K)(X),X;J	T,X,T;E	T,T;W(K)(T),T;AI	T,T,T;AL	T,H,O,O;A(K)(V),T;P	T,a0;C	K,80a;A	T,72a;A	O,68a;N Hp141(SB)
C	m+0(FP),G
A	l0+8(FP),F
A	l1+12(FP),H
C	80a,K;A	68a,O;A	72a,T;a0:Q	T,ab;C	·_consts+408(SB),V;UDIVW	T,O,X;MSUBW	T,O,X,O;J	O<<4,V,T;E	T,T;A(K)(T),T;Q	T,a3;Af$4,O,O;C$21380672,V;J	O,V,O;U	a7;a1:C	Y,G;a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G;a4:P	G,a5;C	Y,G;U	a2;a5:J$4,G,F;E	F,F;A(K)(F),G;U	a2;a6:Af$4,O,V;C$21380656,X;J	V,X,O;a7:J$8,O,V;E	V,V;A(K)(V),V;R	V,H;z	a8;AP	a9;U	a3;a8:A	O,76a;C	H,I;C	F,H;C	T,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn3799(SB);A 32a,G
C	m+0(FP),K
C	32(K),O;P	G,aa;C	K,G
A	l0+8(FP),F
A	l1+12(FP),H
C	O,K;A	76a,O;a9:J$12,O,O;E	O,O;A(K)(O),O;C	·_consts+416(SB),T;J	O<<4,T,T;E	T,T;A(K)(T),T;P	T,a6;U	a3;aa:A	76a,G;C	O,K;U	a4;ab:N	Tdiv(SB);AR$0

TEXT ·Fn4113(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a2
C	G,m+0(FP)
A	F,l0+8(FP)
C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3743(SB);A 24a,G
C	m+0(FP),G
A	40(G),I;P	I,a0
A	l0+8(FP),I
J$16,I,F;C	Y,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3743(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:
L(M)
a1:
L(M)
a2:
L(M)

TEXT ·Fn4120(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$84,F,K;E	K,K;A(I)(K),F;C$60,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3780(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F;J$44,G,H;E	H,H;C$3,I;A	I,(F)(H)
A	l0+8(FP),H
J$16,H,H;E	H,H;A(F)(H),H;J$16,G,I;E	I,I;A	H,(F)(I);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4123(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$84,F,K;E	K,K;A(I)(K),F;C$60,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn3780(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;Q	G,a0;C	32(I),F;J$44,G,H;E	H,H;C$8,I;A	I,(F)(H)
A	l0+8(FP),H
J$16,H,H;E	H,H;A(F)(H),H;J$16,G,I;E	I,I;A	H,(F)(I);a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4146(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,I;E	I,I;C	Y,(H)(I);J$8,F,I;E	I,I;C	Y,(H)(I);E	F,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn4158(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a0
L(M)
a0:C	32(G),H
A	l0+8(FP),I
J$4,I,I;E	I,I;A(H)(I),I;A	I,52a;J$16,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3742(SB)
C	m+0(FP),G
C	32(G),H;A	52a,I;J$20,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3742(SB)
C	m+0(FP),G
C	32(G),H;A	52a,I;J$24,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3742(SB)
C	m+0(FP),G
C	32(G),H;A	52a,I;J$28,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3742(SB)
C	m+0(FP),G
C	32(G),H;A	52a,I;J$36,I,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn3742(SB)
C	m+0(FP),H
C	32(H),H;A	52a,I;J$56,I,K;E	K,K;C	Y,(H)(K);J$48,I,K;E	K,K;C$3181,O;A	O,(H)(K);J$40,I,K;E	K,K;C$256,O;AC	O,(H)(K);J$12,I,K;E	K,K;A	Y,(H)(K);J$4,I,I;E	I,I;C	Y,(H)(I)
L(M)

TEXT ·Fn4172(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;W(I)(K),K;E	F,F;R$45,K;u	EQ,K;C$3100,O;C$3093,T;n	EQ,O,T,O;A	O,(I)(F);J	H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4173(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;W(I)(K),K;E	F,F;R$45,K;u	EQ,K;C$3101,O;C$3096,T;n	EQ,O,T,O;A	O,(I)(F);J	H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4195(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;W(I)(K),K;E	F,F;R$47,K;u	EQ,K;C$3121,O;C$3119,T;n	EQ,O,T,O;A	O,(I)(F);J	H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4200(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;W(I)(K),K;E	F,F;R$47,K;u	EQ,K;C$3128,O;C$3125,T;n	EQ,O,T,O;A	O,(I)(F);J	H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4219(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;E	H,K;W(I)(K),K;E	F,F;R$47,K;u	EQ,K;C$3147,O;C$3143,T;n	EQ,O,T,O;A	O,(I)(F);J	H,K,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4299(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn4274(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	32(K),F
A	l0+8(FP),H
J$60,H,I;E	I,I;C$2,K;A	K,(F)(I);J$16,H,I;E	I,I;A(F)(I),I;J$8,I,I;E	I,I;A	Y,(F)(I);J$4,H,H;E	H,H;A(F)(H),H;J$144,H,H;E	H,H;C$3,I;A	I,(F)(H);a0:C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4334(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
R$197,F;As	a0;R$198,F;n	NE,F,Y,F;U	a1;a0:Af$3,F,H;J	H<<2,H,H;C$21704512,I;J	I,H,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4336(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$8,F,H;E	H,H;A	Y,(G)(H);J$32,F,H;E	H,H;AC	Y,(G)(H);J$12,F,H;E	H,H;A(G)(H),H;J$24,F,I;E	I,I;A	H,(G)(I);J$20,F,F;E	F,F;A	H,(G)(F)
L(M)

TEXT ·Fn436(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C G,8a;N ·gcasmFwdFn15148(SB)
C	m+0(FP),G
A	40(G),F;P	F,a1;C	32(G),H;C	·_consts+24(SB),I;A(H)(I),F;Q	F,a2;C G,8a;A F,16a;N ·gcasmFwdFn13518(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn437(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+32(SB),I;W(H)(I),G;Z	F,(H)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn4388(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;C	·_consts+424(SB),I;A(G)(I),I;E	F,F;A	I,(G)(F);C	·_consts+432(SB),F;A(G)(F),F;E	H,H;A	F,(G)(H)
L(M)

TEXT ·Fn446(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;P	F,a0;C	Y,G;U	a2;a0:C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;P	F,a1;C	Y,G;U	a2;a1:
C	G,m+0(FP)
C	I,64a;C G,8a;A F,16a;N ·gcasmFwdFn416(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a3;C	32(H),F;C	64a,H;A	Y,(F)(H);a2:
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn455(SB),$96-40
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C	Y,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn15558(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a0;Q	G,a2;A	G,84a;C	G,F
A	l1+12(FP),H
A	l2+16(FP),I
A	l4+24(FP),O
C	K,G
A	l3+20(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn15683(SB)
C	m+0(FP),G
A	40(G),T;P	T,a0;A	84a,F;C G,8a;A F,16a;N ·gcasmFwdFn15550(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
C G,r0+32(FP)
L(M)
a1:A	G,G
C G,r0+32(FP)
L(M)
a2:C$-1,G
C G,r0+32(FP)
L(M)

TEXT ·Fn463(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;W(H)(I),I;R$8,I;s	a0;E	F,F;A(H)(F),F;J$16,F,F;E	F,F;A(H)(F),F;C	·_consts+40(SB),I;A(H)(I),H;R	F,H;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4633(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$28,F,I;E	I,I;A	Y,(H)(I);J$56,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),H;C	48a,I;a0:A	Y,(H)(I)
L(M)
a1:
L(M)

TEXT ·Fn467(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;W(H)(I),I;R$8,I;s	a0;E	F,F;A(H)(F),F;J$16,F,F;E	F,F;A(H)(F),F;C	·_consts+48(SB),I;A(H)(I),H;R	F,H;u	EQ,F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4750(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),I;Q	I,a0;AH	56(G),(K,O);AE	O,I;AP	a4;J	I<<4,K,I;AH(I),(I,AB);C	Ty4(SB),K;AE	K,I;s	a3
A	F,l0+8(FP)
C(AB),H;N(H)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)
a3:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a4:N	Tbnd(SB);AR$0

TEXT ·Fn4763(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,F;E	F,F;A(H)(F),F;Q	F,a0;E	F,I;W(H)(I),H;P	H,a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn4865(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;P	F,a0;C	Y,K;U	a1;a0:J$104,F,K;E	K,K;A(I)(K),K;a1:
C	G,m+0(FP)
E	K,K;W(I)(K),I;R$1,I;s	a2;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11413(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;P	H,a3
A G,r0+24(FP)
L(M)
a2:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11462(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a4;a3:C	Y,G
A G,r0+24(FP)
L(M)
a4:
A G,r0+24(FP)
L(M)

TEXT ·Fn4866(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;P	F,a0;C	Y,K;U	a1;a0:J$104,F,K;E	K,K;A(I)(K),K;a1:E	K,K;W(I)(K),I;R$1,I;z	a3
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2
L(M)
a2:
L(M)
a3:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn4867(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),K;P	F,a0;C	Y,O;U	a1;a0:J$104,F,O;E	O,O;A(K)(O),O;a1:
C	G,m+0(FP)
E	O,O;W(K)(O),K;R$1,K;s	a2;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·Fn11469(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a3
A G,r0+24(FP)
L(M)
a2:C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11463(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a4;a3:C	Y,G
A G,r0+24(FP)
L(M)
a4:
A G,r0+24(FP)
L(M)

TEXT ·Fn4868(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C	32(G),K;P	F,a0;C	Y,O;U	a1;a0:J$104,F,O;E	O,O;A(K)(O),O;a1:
C	G,m+0(FP)
E	O,O;W(K)(O),K;R$1,K;s	a2;C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11492(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a3
A G,r0+24(FP)
L(M)
a2:C	H,F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a4;a3:C	Y,G
A G,r0+24(FP)
L(M)
a4:
A G,r0+24(FP)
L(M)

TEXT ·Fn487(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn16556(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn4882(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Q	I,a0
C	G,m+0(FP)
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn4886(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a2;Q	G,a1;a0:C	Y,G
A G,r0+24(FP)
L(M)
a1:C$1,G
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn4966(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$4,F;A	F,(I)(G);E	H,G;C$80600,F;C	F,(I)(G)
L(M)

TEXT ·Fn5022(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;C	·_consts+440(SB),I;C(F)(I),I;J$8,H,K;E	K,K;C$4,O;A	O,(F)(K);E	H,H;C	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn5030(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+448(SB),G;C(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn5058(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;C	·_consts+448(SB),I;C(F)(I),I;J$8,H,K;E	K,K;C$4,O;A	O,(F)(K);E	H,H;C	I,(F)(H);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn5100(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C	Y,F;C$8852225,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn5105(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;J$20,F,O;E	O,O;A(K)(O),F;Q	F,a2
C	G,m+0(FP)
A	F,68a;C$3720,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13742(SB)
C	m+0(FP),G
A	40(G),K;P	K,a0;A	68a,F;C G,8a;A F,16a;N ·Fn13741(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a1;a0:
L(M)
a1:A	68a,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a2:
L(M)

TEXT ·Fn5115(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn5121(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),F;C	·_consts+440(SB),H;C$3,I;C	I,(F)(H);C	·_consts+448(SB),H;C	Y,(F)(H);C	·_consts+456(SB),H;A	Y,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn5134(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,O;E	O,O;A	I,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn5135(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn5136(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;c$16,O,T;A	T,80(G);c$4,O,O;E	O,O;A	I,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn5135(SB)
C	m+0(FP),K
A	40(K),K;P	K,a0;N Hp14(SB);U	a1;a0:
L(M)
a1:U	a1

TEXT ·Fn5161(SB),$16-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),F;Q	H,a0;J$16,H,O;E	O,O;A(F)(O),O;R$0,O;n	NE,H,Y,H;U	a1;a0:C	Y,H;a1:J$20,H,O;J	I,K,I;E	I,I;R$0,H;n	NE,O,Y,H;A	H,(F)(I);C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn5180(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;E	F,O;A(K)(O),T;J	T,I,F;A	F,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn5181(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)

TEXT ·Fn5227(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+464(SB),I;W(H)(I),I;E	F,F;ROR$3,F,K;AY$2,I,a0;AH	·_consts+472(SB),(I,O);A(H)(I),I;A(H)(O),O;AF	F@>3,O,F;J	F<<2,I,F;E	F,F;A(H)(F),F;AQ$1,F;s	a5;C	Y,F;U	a4;a0:C	·_consts+488(SB),F;E(H)(F),F;AE	K,F;As	a1;C	·_consts+472(SB),F;A(H)(F),F;J	K<<4,F,F;J$8,F,I;E	I,I;W(H)(I),I;P	I,a4;a1:C	Y,G;a2:P	G,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:E	G,F;A(H)(F),G
A G,r0+16(FP)
L(M)
a4:C	F,G;U	a2;a5:J	I,F,F;J$16,F,O;E	O,O;C(H)(O),O;AE	K,O;s	a6;J$24,F,O;E	O,O;A(H)(O),O;Q	O,a7;a6:J$12,F,F;E	F,F;A(H)(F),F;AQ$1,F;s	a5;C	Y,F;U	a4;a7:C	F,G;U	a2

TEXT ·Fn530(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),I;A	96(G),K;c	K,I,K;R$65536,K;BA	a0;N Hp14(SB);U	a4;a0:c$32,I,I;A	I,80(G);AH	56(G),(I,K);A	F,O;AE	K,O;AP	a3;J	O<<4,I,I;AH(I),(I,AB);C	Ty4(SB),F;AE	F,I;s	a2
C	G,m+0(FP)
C(AB),I;C	H,F;N(I)
C	m+0(FP),H
A	40(H),I;Q	I,a1
L(M)
a1:A	80(H),G;J$32,G,G;A	G,80(H)
L(M)
a2:C	I,G;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);a4:AR$0;U	a4

TEXT ·Fn5310(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+496(SB),G;A(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn5335(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$27991232,F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C$27991288,F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C$27991664,F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn5372(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;J$20,F,K;E	K,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
C	K,48a;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn5371(SB)
C	m+0(FP),I
A	40(I),K;P	K,a1;C	32(I),G;C	48a,F;A	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn5425(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;J$48,F,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H
A	l0+8(FP),I
J$96,I,K;E	K,K;W(H)(K),H;Q	H,a2;C	K,48a;J$88,I,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a1;a0:
L(M)
a1:C	32(H),G;C	48a,F;A	Y,(G)(F);a2:
L(M)

TEXT ·Fn5428(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$80,F,F;E	F,F;C(G)(F),F;BC$1,F;s	a0;J$8,H,F;E	F,F;C$1,H;A	H,(G)(F)
L(M)
a0:E	H,I;C	F,(G)(I);J$8,H,F;E	F,F;C$4,H;A	H,(G)(F)
L(M)

TEXT ·Fn5433(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C	F,H;C$5,I;C$27991664,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13251(SB);A 32a,G;P	G,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;E	G,H;A(F)(H),H;J$8,H,H;E	H,H;A(F)(H),G
A G,r0+16(FP)
L(M)

TEXT ·Fn5450(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$4,F,K;E	K,K;A(I)(K),K;E	K,K;A(I)(K),K;E	K,K;A(I)(K),F;J$864,F,K;E	K,K;A(I)(K),K;J$120,K,K;E	K,K;A(I)(K),I;AH	56(G),(K,O);AE	O,I;AP	a3;J	I<<4,K,I;AH(I),(I,AB);C	Ty7(SB),K;AE	K,I;s	a2
C	G,m+0(FP)
C(AB),H;N(H)
C	m+0(FP),H
A	40(H),I;P	I,a0;C	G,F;C	H,G;BI(G,F),8a;N ·gcasmFwdFn13718(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:
A G,r0+16(FP)
L(M)
a2:C	I,G;C	K,F;C	Ty1(SB),H;N	Tsig(SB);a3:N	Tbnd(SB);AR$0

TEXT ·Fn5487(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
A l3+28(FP),K
C	32(G),O;J$4,F,T;E	T,T;A(O)(T),T;J$16,T,V;E	V,V;A(O)(V),F;J$20,T,T;E	T,T;A(O)(T),O;C	I,K;C	H,I;C	O,H;C G,8a;S(F,H),16a;C I,24a;A K,32a;N ·gcasmFwdFn36692(SB);C 40a,G
C	m+0(FP),O
A	40(O),T;Q	T,a0;C	Y,G
A G,r0+32(FP)
L(M)
a0:C	32(O),F
A	l3+28(FP),H
E	H,H;C	G,(F)(H);Ay$63,G,G
A G,r0+32(FP)
L(M)

TEXT ·Fn5549(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),O;J$12,O,T;E	T,T;A(K)(T),K;Q	K,a0
C	G,m+0(FP)
A	I,l2+16(FP)
A	O,68a;E	K,H;C	I,F;C G,8a;A F,16a;C H,24a;N ·gcasmFwdFn11565(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1;C	32(G),I;A	68a,K;J$16,K,K;E	K,K;A(I)(K),H
A	l2+16(FP),F
C G,8a;S(F,H),16a;N ·gcasmFwdFn11571(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn5555(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;J$4,F,I;E	I,I;A(H)(I),H;Q	H,a0;A	F,60a;C	I,64a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn22907(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	64a,I;A	Y,(H)(I);A	60a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;C$1,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn5569(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$16,F,I;E	I,K;A(H)(K),H;Q	H,a0
A	F,l0+8(FP)
C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn5579(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn5571(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$12,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn36628(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn561(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,I,O;E	O,O;A(K)(O),O;A	O,84a;E	I,I;A(K)(I),I;A	I,80a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l0+8(FP),F
A	l1+12(FP),H
C	G,I;A	84a,K;A	80a,O
C	m+0(FP),G
C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn11556(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)

TEXT ·Fn567(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;P	F,a1
C	G,m+0(FP)
C	H,F;C	I,H;C	Y,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn566(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)
a1:C	32(G),H;c$8,F,F;E	F,F;A(H)(F),G
A G,r0+24(FP)
L(M)

TEXT ·Fn5703(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;R$1,H;z	a0;C$-1,G;U	a1;a0:
C	G,m+0(FP)
C	32(G),K;J$4,F,O;E	O,O;A(K)(O),F;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn36676(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a2;a1:
A G,r0+24(FP)
L(M)
a2:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn5710(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;A	F,44a;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;A	44a,F;C G,8a;A F,16a;N ·gcasmFwdFn11459(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	48a,H;A	Y,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn573(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;U	a1;a0:C	32(G),H
A	l0+8(FP),F
a1:P	F,a2;C	Y,H;U	a4;a2:E	F,I;A(H)(I),K;P	K,a3;C	Y,H;U	a4;a3:c$1,K,O;A	O,(H)(I);J$8,F,I;E	I,I;A(H)(I),T;J$4,F,V;E	V,V;R$0,T;u	NE,T;R$3,K;u	LT,K;AF	K,T,K;A	K,(H)(I);A(H)(V),I;J	O<<2,I,I;E	I,I;A(H)(I),H;a4:Q	H,a5;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn20024(SB)
C	m+0(FP),G
A	40(G),H;Q	H,a0;U	a6;a5:C G,8a;A F,16a;N ·Fn19439(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a7;a6:
L(M)
a7:
L(M)

TEXT ·Fn5748(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+504(SB),G;W(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$2,G;C$3,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn5818(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;J$269,F,K;E	K,K;W(H)(K),K;AY$0,K,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn5828(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),H;C	48a,I;a0:A	Y,(H)(I)
L(M)
a1:
L(M)

TEXT ·Fn5819(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	H,F;A(G)(F),F;J$269,F,H;E	H,H;W(G)(H),H;AY$0,H,a0;J$216,F,F;E	F,F;A(G)(F),H;J$1,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn5830(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;A	F,52a;C G,8a;A F,16a;N ·gcasmFwdFn5829(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C	32(G),H;A	52a,F;J$123,F,I;E	I,I;W(H)(I),H;AY$0,H,a2;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1;a0:
L(M)
a1:
L(M)
a2:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn5855(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,F;A(H)(F),F;J$122,F,I;E	I,I;W(H)(I),I;AS$2,I,a0;J$92,F,I;E	I,I;A(H)(I),I;P	I,a0;J$96,F,F;E	F,F;A(H)(F),F;Q	F,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C$1,G
A G,r0+16(FP)
L(M)

TEXT ·Fn5899(SB),$96-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;N ·gcasmFwdFn11445(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a0
L(M)
a0:A	G,68a;C	32(F),K;C	K,80a
A	l0+8(FP),O
E	O,O;C	O,72a;A(K)(O),H;C$128,I;C	G,K;C	F,G;C	K,F;C G,8a;S(F,H),16a;A I,24a;N Hp331(SB);C	72a,K;A	68a,O;C	80a,T;A	O,(T)(K)
L(M)

TEXT ·Fn5906(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$16,F,F;E	F,F;y(H)(F),F;q$61440,F,F;R$8192,F;C$8544340,H;n	EQ,H,Y,H;R$4096,F;C$8894536,F;n	EQ,F,H,G
A G,r0+16(FP)
L(M)

TEXT ·Fn5914(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn14000(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;A	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5915(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn14001(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;A	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5916(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn14085(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;E	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5917(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn14086(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;E	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5922(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·Fn14003(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;A	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5923(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:
A	H,l1+12(FP)
C G,8a;N ·Fn14006(SB);A 16a,G
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),H
J$8,H,I;E	I,I;C$4,K;A	K,(F)(I);E	H,H;A	G,I;C	I,(F)(H)
L(M)

TEXT ·Fn5945(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$4,F;A	F,(I)(G);C	·_consts+512(SB),G;A(I)(G),G;E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn5950(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
C G,8a;S(F,H),16a;N ·gcasmFwdFn37754(SB);A 24a,G;Q	G,a1
C	m+0(FP),G
A	l2+16(FP),F
A	l3+20(FP),H
C$9516204,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn11088(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:C$-1,G
A G,r0+24(FP)
L(M)
a1:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn596(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$36,F,T;E	T,T;A(O)(T),T;Q	T,a0
C	G,m+0(FP)
J$24,F,V;E	V,V;A(O)(V),O;C	T,F;C$311,I;C	H,K;C	O,H;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn18059(SB);A 32a,G
C	m+0(FP),O
A	40(O),O;P	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn5979(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,I;E	I,I;A(H)(I),I;P	I,a0;J$16,F,G;E	G,G;A(H)(G),G;c$4,G,G;E	G,G;A(H)(G),G;J$24,G,F;E	F,F;J$16,G,I;E	I,I;J$8,G,K;E	K,K;E	G,G;C(H)(F),O;C(H)(I),T;C(H)(K),V;C(H)(G),X;C	Y,g;C	Y,d;C	Y,f;C	Y,j;C	Y,k;U	a3;a0:
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a1
L(M)
a1:
L(M)
a2:J$1,g,g;C	T,V;C	r,T;a3:C	·_consts+520(SB),r;C(H)(r),r;Aa	g,r,r;AS$0,r,a4;w	k,O,k;w	j,T,j;w	f,V,f;w	d,X,d;a4:w	V,O,O;w	X,T,T;w	V<<17,T,r;w	X,O,X;w	V,T,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,g;s	a2;C	Y,V;U	a6;a5:J$1,V,V;a6:C	·_consts+528(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,a7;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;a7:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	O,X,X;w	g,T,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	a5;C	Y,V;U	a9;a8:J$1,V,V;a9:C	·_consts+536(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,aa;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;aa:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	X,O,X;w	T,g,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	a8;C	Y,V;U	ac;ab:J$1,V,V;ac:C	·_consts+544(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,ad;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;ad:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	X,O,X;w	T,g,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	ab;C	k,(H)(F);C	j,(H)(I);C	f,(H)(K);C	d,(H)(G)
L(M)

TEXT ·Fn5980(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,I;E	I,I;A(H)(I),I;P	I,a0;J$16,F,G;E	G,G;A(H)(G),G;c$4,G,G;E	G,G;A(H)(G),G;J$24,G,F;E	F,F;J$16,G,I;E	I,I;J$8,G,K;E	K,K;E	G,G;C(H)(F),O;C(H)(I),T;C(H)(K),V;C(H)(G),X;C	Y,g;C	Y,d;C	Y,f;C	Y,j;C	Y,k;U	a3;a0:
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a1
L(M)
a1:
L(M)
a2:J$1,g,g;C	T,V;C	r,T;a3:C	·_consts+552(SB),r;C(H)(r),r;Aa	g,r,r;AS$0,r,a4;w	k,O,k;w	j,T,j;w	f,V,f;w	d,X,d;a4:w	V,O,O;w	X,T,T;w	V<<17,T,r;w	X,O,X;w	V,T,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,g;s	a2;C	Y,V;U	a6;a5:J$1,V,V;a6:C	·_consts+560(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,a7;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;a7:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	O,X,X;w	g,T,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	a5;C	Y,V;U	a9;a8:J$1,V,V;a9:C	·_consts+568(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,aa;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;aa:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	X,O,X;w	T,g,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	a8;C	Y,V;U	ac;ab:J$1,V,V;ac:C	·_consts+576(SB),g;C(H)(g),g;Aa	V,g,g;AS$0,g,ad;w	k,O,k;w	j,r,j;w	f,T,f;w	d,X,d;ad:w	T,O,O;w	X,r,g;w	T<<17,g,r;w	X,O,X;w	T,g,T;ROR$19,O,O;C	O,(H)(F);C	r,(H)(I);C	X,(H)(G);C	T,(H)(K);AE$63,V;s	ab;C	k,(H)(F);C	j,(H)(I);C	f,(H)(K);C	d,(H)(G)
L(M)

TEXT ·Fn5983(SB),$64-12
D
C m+0(FP),G
C	32(G),I;C	·_consts+584(SB),K;A(I)(K),H;Q	H,a1
C	G,m+0(FP)
C$1,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn11470(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:
A G,r0+8(FP)
L(M)
a1:C	Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn5993(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn5990(SB);t 16a,F0
C	m+0(FP),F
A	40(F),H;Q	H,a2;a1:
L(M)
a2:C	32(F),G
A	l1+12(FP),F
J$8,F,H;E	H,H;C$5,I;A	I,(G)(H);E	F,F;t	F0,(G)(F)
L(M)

TEXT ·Fn5996(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$4,F;A	F,(I)(G);E	H,G;C$2147483647,F;C	F,(I)(G)
L(M)

TEXT ·Fn6005(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;W(H)(I),I;R$1,I;s	a0
A	F,l0+8(FP)
c$12,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn6006(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;C	·_consts+592(SB),I;A(H)(I),F;C$-1,K;A	K,(H)(I);AQ$1,F;z	a0;C G,8a;A F,16a;N ·gcasmFwdFn14042(SB);A 24a,G;a0:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn602(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),V;AH	·_consts+56(SB),(X,g);A(V)(X),K;A(V)(g),O;C	Y,H;C	Y,I;C$134,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn19134(SB);A 40a,G
C	m+0(FP),V
A	40(V),V;Q	V,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn603(SB),$96-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),T;AH	·_consts+56(SB),(V,X);A(T)(V),K;A(T)(X),O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn19136(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn6041(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,F;E	F,F;A(H)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+600(SB),G;Z	Y,(H)(G);C	·_consts+608(SB),G;Z	Y,(H)(G)
L(M)

TEXT ·Fn6052(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$20,F,I;E	I,I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C	I,48a;C G,8a;A F,16a;N ·gcasmFwdFn13518(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a0:
L(M)
a1:
L(M)

TEXT ·Fn6349(SB),$96-44
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A l6+32(FP),V
A l7+36(FP),X
Z(G),l;C	I,F;C	V,H;C	O,I;C$9844351,O;C	Y,T;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;N ·gcasmFwdFn6514(SB);A 40a,G
C	m+0(FP),V
A	40(V),X;Q	X,a0;C	Y,G
A G,r0+40(FP)
L(M)
a0:C	32(V),F
A	l5+28(FP),H
E	H,H;A	G,(F)(H);C	Y,G
A G,r0+40(FP)
L(M)

TEXT ·Fn6541(SB),$96-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
P	O,a0;C	K,F;C	F,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn6496(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;P	T,a1
A G,r0+32(FP)
L(M)
a0:C	H,F;C	I,H;C	K,I;C$1,K;C$2,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn6498(SB);A 40a,G
C	m+0(FP),T
A	40(T),T;Q	T,a2;a1:C	Y,G
A G,r0+32(FP)
L(M)
a2:
A G,r0+32(FP)
L(M)

TEXT ·Fn6591(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$152,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),G
A	l0+8(FP),F
J$160,F,F;E	F,F;A	Y,(G)(F);C	48a,F;C	Y,(G)(F);a0:
L(M)
a1:
L(M)

TEXT ·Fn6602(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13251(SB);A 32a,G;P	G,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
C	m+0(FP),F
C	32(F),F;J$8,G,H;E	H,H;W(F)(H),F;R$7,F;n	EQ,G,Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn6606(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
Z(G),l;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13251(SB);A 32a,G;Q	G,a0;C	G,F
C	m+0(FP),G
C G,8a;A F,16a;N ·gcasmFwdFn13668(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F
A	l3+20(FP),H
E	H,H;Z	G,(F)(H);a0:
L(M)
a1:
L(M)

TEXT ·Fn6610(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13251(SB);A 32a,G;Q	G,a0;C	G,F
A	l3+20(FP),H
A	l4+24(FP),I
C	m+0(FP),G
C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn6482(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn6625(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),I;E	F,K;A(I)(K),F;Q	F,a0
C	G,m+0(FP)
C	K,48a;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn6967(SB)
C	m+0(FP),I
A	40(I),K;P	K,a1;C	32(I),F;C	48a,H;A	Y,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn684(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;W(H)(I),H;P	H,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$1,F,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;J$1,G,G
A G,r0+16(FP)
L(M)

TEXT ·Fn6862(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$16,F,F;E	F,F;A(G)(F),F;C$83320,I;c	I,F,F;E	F,F;A(G)(F),F;J$148,F,F;E	F,F;AC(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;C	F,(G)(H)
L(M)

TEXT ·Fn6867(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;C$83320,V;c	V,T,K;E	K,T;A(O)(T),I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn6470(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn6868(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;C$83320,V;c	V,T,K;E	K,T;A(O)(T),I;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn6471(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn6871(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;C$83320,V;c	V,T,T;E	T,T;A(O)(T),I;C	·_consts+616(SB),T;A(O)(T),K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn6474(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn6873(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;J$16,F,T;E	T,T;A(O)(T),T;C$83320,V;c	V,T,T;E	T,T;A(O)(T),I;C	·_consts+616(SB),T;A(O)(T),K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn6476(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn692(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,F;A(I)(F),F;J$24,F,F;E	F,F;A(I)(F),F;Q	F,a0;C	Y,F;U	a1;a0:E	H,F;A(I)(F),H;c$1,H,K;A	K,(I)(F);R$1,H;C$1,F;C$3,H;n	NE,F,H,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn6953(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;AH	·_consts+624(SB),(T,V);J	F,T,T;E	T,T;A(O)(T),T;J	F,V,V;E	V,V;A(O)(V),V;C$82006,X;J	X,F,X;C	·_consts+640(SB),g;J	F,g,g;E	g,g;C(O)(g),K;R$0,H;n	NE,X,Y,I;C	T,F;C	V,H;C G,8a;S(F,H),16a;A I,24a;C K,32a;N ·gcasmFwdFn6954(SB);A 40a,G
C	m+0(FP),O
A	40(O),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:
A G,r0+16(FP)
L(M)

TEXT ·Fn696(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;C	·_consts+72(SB),I;A(H)(I),I;R	I,F;z	a1
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn673(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C	·_consts+80(SB),G;Z	Y,(H)(G)
L(M)

TEXT ·Fn6964(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$8,F,O;E	O,O;A(K)(O),T;J$1,T,T;A	T,(K)(O);J$24,F,F;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn6484(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a0
L(M)
a0:
L(M)

TEXT ·Fn6986(SB),$80-24
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
P	K,a0;C	I,F;C	F,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn6976(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1
L(M)
a0:C	H,F;C	I,H;C$1,I;C$5284,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn6982(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn7033(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	F,F;A(G)(F),I;E	H,H;A(G)(H),K;A	K,(G)(F);A	I,(G)(H)
L(M)

TEXT ·Fn7090(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$32,G,G;E	G,G;A(I)(G),G;J$48,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$2,G;C$3,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn720(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+88(SB),G;E(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn724(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;C	·_consts+88(SB),K;A	Y,(I)(K);C$335,F;C$336,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn667(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;Q	K,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:C	32(I),F;C	·_consts+96(SB),H;A	G,(F)(H);R$0,G;CSETM	EQ,G
A G,r0+16(FP)
L(M)

TEXT ·Fn729(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;R$15,F;AK	a0;A	F,H;q$31,H,H;C$1,I;Af	H,I,H;C$62459,I;AU	I,H;s	a3;R$10,F;z	a2;R$11,F;z	a1;a0:C$-34,H;U	a4;a1:C$17,H;U	a4;a2:C	32(G),H;C	·_consts+104(SB),I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;J$1,G,H
C	m+0(FP),G
U	a4;a3:C$4,H;a4:J$1,H,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G;A	G,68a
C	m+0(FP),H
C	32(H),I
A	l0+8(FP),K
R$15,K;Q	G,aj;AE$15,K;AK	ai;C$·Fn729_jt180(SB),F;E K,l;C(F)(l<<3),l;U(l);Al$0xD28E273B;Al$0xF2ADBD1B;Al$0xF2CE049B;U a5;Al$0xD283BC9B;Al$0xF2B0D0FB;Al$0xF2D9649B;U af;Al$0xD287C95B;Al$0xF2B0CD5B;Al$0xF2D9E49B;U ai;Al$0xD29D9B1B;Al$0xF2AD169B;Al$0xF2CAA49B;U a6;Al$0xD294F55B;Al$0xF2AD15FB;Al$0xF2DAA49B;U a7;Al$0xD281A8BB;Al$0xF2AD17DB;Al$0xF2D9A49B;U a8;Al$0xD285B57B;Al$0xF2AD143B;Al$0xF2DA249B;U a9;Al$0xD288291B;Al$0xF2AC9CBB;Al$0xF2D4C49B;U aa;Al$0xD28DB1DB;Al$0xF2AC9D7B;Al$0xF2D5C49B;U ab;Al$0xD292181B;Al$0xF2AC9E1B;Al$0xF2C3449B;U ac;Al$0xD29C183B;Al$0xF2AC9F3B;Al$0xF2D5C49B;U ad;Al$0xD2988A5B;Al$0xF2B0D03B;Al$0xF2C7E49B;U ae;Al$0xD28DC1DB;Al$0xF2B0CEDB;Al$0xF2D8E49B;U ag;Al$0xD2981A9B;Al$0xF2B0CF7B;Al$0xF2C9E49B;U ah;a5:E	G,K;C$1,O;A	O,(I)(K);C	Y,I;U	ap;a6:E	G,K;C$2,O;A	O,(I)(K);C	Y,I;U	ap;a7:E	G,K;C$10000000,O;A	O,(I)(K);C	Y,I;U	ap;a8:E	G,K;C$2,O;A	O,(I)(K);C	Y,I;U	ap;a9:E	G,K;C$250,O;A	O,(I)(K);C	Y,I;U	ap;aa:E	G,K;C$10000000,O;A	O,(I)(K);C	Y,I;U	ap;ab:E	G,K;C$1,O;A	O,(I)(K);C	Y,I;U	ap;ac:C	·_consts+104(SB),K;A(I)(K),I;C	G,F;C	H,G;C	I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn685(SB);A 24a,G;U	ao;ad:C	G,F;C	H,G;C$9373674,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn685(SB);A 24a,G;J$1,G,I;A	68a,G
C	m+0(FP),H
U	ap;ae:E	G,K;C$20000000,O;A	O,(I)(K);C	Y,I;U	ap;af:E	G,K;A	Y,(I)(K);C	Y,I;U	ap;ag:E	G,K;C$1,O;A	O,(I)(K);C	Y,I;U	ap;ah:E	G,K;C$1088,O;A	O,(I)(K);C	Y,I;U	ap;ai:C$-34,I;U	ap;aj:As	ak;C$-34,I;U	ap;ak:C	K,O;q$31,O,O;C$1,T;Af	O,T,O;C$62459,T;AU	T,O;z	al;C$4,I;U	ap;al:R$10,K;z	an;R$11,K;z	am;C$-34,I;U	ap;am:C$17,I;U	ap;an:C	·_consts+104(SB),K;A(I)(K),F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G;ao:J$1,G,I;A	68a,G
C	m+0(FP),H
ap:Q	I,aq
A G,r0+16(FP)
L(M)
aq:C	G,F;C	H,G;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn7387(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn7350(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a2;a1:
L(M)
a2:C	32(F),F
A	l1+12(FP),H
J$8,H,H;E	H,H;R$0,G;C$2,G;C$3,I;n	NE,G,I,G;A	G,(F)(H)
L(M)

TEXT ·Fn7390(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:
A	H,l1+12(FP)
C G,8a;N ·gcasmFwdFn7371(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;Q	H,a2;a1:
L(M)
a2:C	32(F),F
A	l1+12(FP),H
J$8,H,H;E	H,H;R$0,G;C$3,G;C$2,I;n	NE,G,I,G;A	G,(F)(H)
L(M)

TEXT ·Fn7393(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+648(SB),G;E(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn7434(SB),$96-40
D
C m+0(FP),G
A l0+8(FP),F
C l1+16(FP),H
A l2+24(FP),I
C	32(G),K;E	F,O;A(K)(O),O;J$4,O,T;E	T,T;A(K)(T),F;J$8,O,O;E	O,O;A(K)(O),I;C G,8a;A F,16a;C H,24a;A I,32a;N ·gcasmFwdFn7435(SB);A 40a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
C G,r0+32(FP)
L(M)
a0:C	32(K),F
A	l2+24(FP),H
E	H,H;A	G,G;C	G,(F)(H)
C G,r0+32(FP)
L(M)

TEXT ·Fn7482(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$32,G,G;E	G,G;W(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn7512(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
R$6,I;s	a0
A	F,l0+8(FP)
A	H,l1+12(FP)
A	I,l2+16(FP)
C$6,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13564(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;Q	G,a3;C	K,G
A	l0+8(FP),F
A	l1+12(FP),H
A	l2+16(FP),I
a0:C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn7479(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)
a3:C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn7528(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),K;C	·_consts+656(SB),O;W(K)(O),O;A	F,T;AY$2,O,a0;AH	·_consts+664(SB),(O,V);A(K)(O),O;A(K)(V),V;AF	F,V,V;J	V<<2,O,V;E	V,V;A(K)(V),V;AQ$1,V;s	a6;C	Y,O;U	a5;a0:C	·_consts+680(SB),O;E(K)(O),O;AE	T,O;As	a1;C	·_consts+664(SB),O;A(K)(O),O;J	F<<4,O,O;J$8,O,T;E	T,T;W(K)(T),T;P	T,a5;a1:C	Y,F;a2:P	F,a4
C	G,m+0(FP)
C$1,F;C$8857045,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a3;C	Y,G
A G,r0+16(FP)
L(M)
a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:E	F,F;A(K)(F),G
A G,r0+16(FP)
L(M)
a5:C	O,F;U	a2;a6:J	O,V,V;J$16,V,X;E	X,X;C(K)(X),X;AE	X,T;s	a7;J$24,V,X;E	X,X;A(K)(X),X;Q	X,a8;a7:J$12,V,V;E	V,V;A(K)(V),V;AQ$1,V;s	a6;C	Y,O;U	a5;a8:C	V,F;U	a2

TEXT ·Fn7631(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a2
C	G,m+0(FP)
E	F,I;A(H)(I),H;Q	H,a0;A	F,52a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn7632(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;Q	F,a1;E	F,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,52a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB);a1:
L(M)

TEXT ·Fn764(SB),$96-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$4,F,I;E	I,I;A(H)(I),I;J$8,I,I;E	I,I;A(H)(I),H;A	H,84a;C G,8a;A F,16a;N ·Fn23011(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a0;C	32(H),T;J$16,G,V;E	V,V;C	Y,(T)(V);A	84a,T;J$52,T,F;C	H,G;C	Y,H;C	Y,I
A	l0+8(FP),K
C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn761(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn7670(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;J$12,F,I;E	I,I;A(H)(I),H;Q	H,a0;A	F,52a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7679(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;A(H)(I),F;J$12,F,I;E	I,I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
A	F,52a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	52a,F;a0:C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn7694(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11459(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7695(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn7705(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7697(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn9589(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7699(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	I,48a;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn7666(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7755(SB),$112-32
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
A	80(G),X;A	X,100a;c$16,X,X;A	X,80(G);C	T,V;C	O,T;C	K,O;C	I,K;C	H,I;C	F,H;C	X,F;C G,8a;S(F,H),16a;S(I,K),24a;S(O,T),32a;A V,40a;N ·gcasmFwdFn7728(SB)
C	m+0(FP),X
A	40(X),g;Q	g,a0
L(M)
a0:A	100a,G;A	G,80(X)
L(M)

TEXT ·Fn7765(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),I;Q	I,a0;C	I,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1;C	32(G),H
A	l0+8(FP),F
a0:c$12,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn7766(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;C	·_consts+688(SB),I;A(H)(I),H;Q	H,a0
C	G,m+0(FP)
C$27998536,F;C G,8a;A F,16a;N ·gcasmFwdFn13313(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	·_consts+688(SB),H;A	Y,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn7767(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;C	·_consts+696(SB),I;A(H)(I),F;Q	F,a0
C	G,m+0(FP)
C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),I;P	I,a1;C	32(H),F;C	·_consts+696(SB),H;A	Y,(F)(H);a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn7831(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;N ·gcasmFwdFn13254(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;C	32(F),O
A	l1+12(FP),H
J$8,H,T;E	T,T;C$775,V;A	V,(O)(T);E	H,T;A	G,(O)(T);C	F,G
A	l0+8(FP),F
C$23386208,I
A	l2+16(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn7832(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn7838(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;N ·gcasmFwdFn13254(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;C	32(F),O
A	l1+12(FP),H
J$8,H,T;E	T,T;C$775,V;A	V,(O)(T);E	H,T;A	G,(O)(T);C	F,G
A	l0+8(FP),F
C$23386896,I
A	l2+16(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn7832(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn7840(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C G,8a;N ·gcasmFwdFn13254(SB);A 16a,G
C	m+0(FP),F
A	40(F),H;P	H,a0;C	32(F),O
A	l1+12(FP),H
J$8,H,T;E	T,T;C$775,V;A	V,(O)(T);E	H,T;A	G,(O)(T);C	F,G
A	l0+8(FP),F
C$23386976,I
A	l2+16(FP),K
C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn7832(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn7852(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),G;E	F,F;y(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;AG$8,F,$24,I;AF	F<<8,I,F;q$65535,F,F;C	F,(G)(H)
L(M)

TEXT ·Fn8069(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;J$28,F,V;E	V,V;A(T)(V),V;Q	V,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,V;E	V,V;A(T)(V),T;c$56,T,T;C	H,F;C	T,H;C$8465773,I;C$7,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn8065(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8070(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;J$28,F,V;E	V,V;A(T)(V),V;Q	V,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,V;E	V,V;A(T)(V),T;c$56,T,T;C	H,F;C	T,H;C$8465818,I;C$11,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn8065(SB)
C	m+0(FP),T
A	40(T),T;Q	T,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8156(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C	Y,F;C$8892423,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8170(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),I;J$16,F,F;C$4168,K;c	K,I,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn8171(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8212(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$96,F,F;E	F,F;A(G)(F),F;J$48,F,F;E	F,F;C(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;C	F,(G)(H)
L(M)

TEXT ·Fn8238(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$20,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn8255(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$80,F,F;E	F,F;A(H)(F),F;P	F,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:J$16,F,I;E	I,I;W(H)(I),H;J$8,F,F;R$0,H;n	NE,F,Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8257(SB),$80-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),O;J$48,F,T;E	T,T;A(O)(T),T;c$24,T,T;E	T,T;A(O)(T),I;J$88,F,T;E	T,T;A(O)(T),K;J$80,F,O;J$84,F,H;C	O,F;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn8236(SB)
C	m+0(FP),O
A	40(O),O;Q	O,a0
L(M)
a0:
L(M)

TEXT ·Fn8293(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$16,G,G;E	G,G;A(I)(G),G;J$16,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$2,G;C$3,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn8300(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$16,F,F;E	F,F;C(I)(F),F;J$16,H,H;E	H,H;C(I)(H),H;AE	F,H;u	LT,F;u	GT,H;c	H,F,G
A G,r0+24(FP)
L(M)

TEXT ·Fn8301(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),I;J$16,F,F;E	F,F;t(I)(F),F0;J$16,H,F;E	F,F;t(I)(F),F1;Aj	F1,F0;C$-1,F;C$1,H;n	MI,F,H,F;n	NE,F,Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn8308(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$16,G,G;E	G,G;A(I)(G),G;J$20,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;q$1,G,G;AF$2,G,G;A	G,(I)(F)
L(M)

TEXT ·Fn8316(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$16,G,G;E	G,G;A(I)(G),G;J$16,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn8330(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;c$16,F,O;E	O,O;A(K)(O),O;E	O,T;A(K)(T),T;E	H,H;A	T,(K)(H);J$16,O,H;E	H,H;A(K)(H),H;E	I,I;A	H,(K)(I);C G,8a;A F,16a;N ·gcasmFwdFn13540(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn8335(SB),$64-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;c$16,F,O;E	O,O;A(K)(O),O;E	O,T;A(K)(T),T;E	H,H;A	T,(K)(H);J$16,O,H;E	H,H;A(K)(H),H;E	I,I;J	H,H,H;A	H,(K)(I);C G,8a;A F,16a;N ·gcasmFwdFn13540(SB);A 24a,G
C	m+0(FP),H
A	40(H),H;Q	H,a0;C	Y,G
A G,r0+24(FP)
L(M)
a0:
A G,r0+24(FP)
L(M)

TEXT ·Fn8337(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$9,F,H;E	H,H;W(G)(H),H;Q	H,a0;E	F,F;A(G)(F),F;E	F,F;A(G)(F),H;J$1,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn8342(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$48,F,F;E	F,F;A(G)(F),F;c$16,F,F;E	F,F;A(G)(F),F;J$16,F,F;E	F,F;A(G)(F),F;J$8,H,I;E	I,I;C$4,K;A	K,(G)(I);E	H,H;c$1,F,F;E	F,F;C	F,(G)(H)
L(M)

TEXT ·Fn8348(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),I;c$88,I,I;J$16,F,H;C	I,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn8349(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8354(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),I;c$88,I,I;J$16,F,H;C	I,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn8350(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn843(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$32,F,I;E	I,I;A(H)(I),H;Q	H,a0;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:c$88,F,F;C G,8a;A F,16a;N ·gcasmFwdFn15010(SB);A 24a,G
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1
L(M)
a1:
L(M)

TEXT ·Fn8435(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),O;Q	O,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C	·_consts+704(SB),O;A(K)(O),F;C$8640822,H;C	Y,I;C G,8a;S(F,H),16a;C I,24a;N ·gcasmFwdFn11970(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8436(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),O;Q	O,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C	·_consts+704(SB),O;A(K)(O),F;C$8640860,H;C	Y,I;C G,8a;S(F,H),16a;C I,24a;N ·gcasmFwdFn11970(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn846(SB),$48-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C$9138593,F;C G,8a;A F,16a;N ·gcasmFwdFn11233(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0;C$9511208,F;C G,8a;A F,16a;N ·gcasmFwdFn11120(SB)
C	m+0(FP),G
A	40(G),H;P	H,a0
A	l1+12(FP),F
A	l0+8(FP),H
C G,8a;S(F,H),16a;N ·gcasmFwdFn13408(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a1;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8505(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),O;Q	O,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,O;E	O,O;A(K)(O),K;c$88,K,F;C	H,I;C$1,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn8506(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8507(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;J$28,F,O;E	O,O;A(K)(O),O;Q	O,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,O;E	O,O;A(K)(O),K;c$88,K,F;C	H,I;C$2,H;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn8506(SB)
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn852(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;Q	F,a2
C	G,m+0(FP)
C	32(G),H;J$68,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),G
A	40(G),H;P	H,a1
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn8524(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn8526(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	32(K),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8529(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C$1,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn8526(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;P	O,a1;P	G,a0;C	32(K),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8531(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn13683(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8532(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn13680(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8533(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn13681(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8534(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn13682(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8537(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8654(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8538(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8656(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8539(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8655(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8540(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8658(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8541(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8657(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8542(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8659(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8543(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8660(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8548(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),O;A	80(G),T;c$64,T,V;A	V,80(G);J$24,F,V;E	V,V;A(O)(V),V;Q	V,a0;J$16,V,X;E	X,X;A(O)(X),X;J$20,V,V;C	X,g;C	V,X;U	a5;a0:J$16,F,V;E	V,V;C(O)(V),V;AS$63,V,a1;c$12,T,X;E	X,X;Z	Y,(O)(X);c$13,T,X;C	Y,g;c	V,g,V;U	ag;a1:c$12,T,X;E	X,X;Z	Y,(O)(X);c$12,T,X;U	a3;a2:C	d,V;a3:c$1,X,X;E	X,g;C$-3689348814741910323,d;Ar	d,V,d;Aa$3,d,d;J	d,d,f;J	f<<2,f,f;c	f,V,f;AF$48,f,f;Z	f,(O)(g);AE$9,V;AK	a2;a4:c	X,T,g;c$12,g,g;a5:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	T,68a;J$24,H,V;E	V,V;A(O)(V),V;P	V,a7;J$16,H,V;E	V,V;C(O)(V),V;AS$63,V,a6;c$44,T,d;E	d,d;Z	Y,(O)(d);C	Y,d;c	V,d,V;c$45,T,d;U	ae;a6:c$44,T,d;E	d,d;Z	Y,(O)(d);c$44,T,d;U	ab;a7:J$16,V,d;E	d,d;A(O)(d),O;J$20,V,V;a8:
C	G,m+0(FP)
C	X,F;C	g,H;C	V,I;C	O,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13679(SB);A 32a,G
C	m+0(FP),O
C	32(O),T;A	68a,V;A	V,80(O);C	Y,O;c	G,O,O;P	O,a9
A	l0+8(FP),F
J$12,F,F;E	F,F;A(T)(F),F
A	l1+12(FP),H
J$12,H,H;E	H,H;A(T)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,O;a9:C	O,G
A G,r0+16(FP)
L(M)
aa:C	j,V;ab:c$1,d,d;E	d,f;C$-3689348814741910323,j;Ar	j,V,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,V,k;AF$48,k,k;Z	k,(O)(f);AE$9,V;AK	aa;ac:c	d,T,f;c$44,f,O;C	d,V;U	a8;ad:C	j,V;ae:E	d,f;c$1,d,d;C$-3689348814741910323,j;Ar	j,V,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,V,k;AF$48,k,k;Z	k,(O)(f);AE$9,V;AK	ad;E	d,V;C$45,f;Z	f,(O)(V);U	ac;af:C	f,V;ag:E	X,d;c$1,X,X;C$-3689348814741910323,f;Ar	f,V,f;Aa$3,f,f;J	f,f,j;J	j<<2,j,j;c	j,V,j;AF$48,j,j;Z	j,(O)(d);AE$9,V;AK	af;E	X,V;C$45,d;Z	d,(O)(V);U	a4

TEXT ·Fn8550(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;A	80(G),V;c$64,V,X;A	X,80(G);J$24,H,X;E	X,X;A(T)(X),X;Q	X,a0;J$16,X,g;E	g,g;A(T)(g),g;J$20,X,X;C	g,d;C	X,g;U	a5;a0:J$16,H,X;E	X,X;C(T)(X),X;AS$63,X,a1;c$12,V,g;E	g,g;Z	Y,(T)(g);c$13,V,g;C	Y,d;c	X,d,X;U	ag;a1:c$12,V,g;E	g,g;Z	Y,(T)(g);c$12,V,g;U	a3;a2:C	f,X;a3:c$1,g,g;E	g,d;C$-3689348814741910323,f;Ar	f,X,f;Aa$3,f,f;J	f,f,j;J	j<<2,j,j;c	j,X,j;AF$48,j,j;Z	j,(T)(d);AE$9,X;AK	a2;a4:c	g,V,d;c$12,d,d;a5:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	V,100a;J$24,F,X;E	X,X;A(T)(X),X;P	X,a7;J$16,F,X;E	X,X;C(T)(X),X;AS$63,X,a6;c$44,V,f;E	f,f;Z	Y,(T)(f);C	Y,f;c	X,f,X;c$45,V,f;U	ae;a6:c$44,V,f;E	f,f;Z	Y,(T)(f);c$44,V,f;U	ab;a7:J$16,X,f;E	f,f;A(T)(f),T;J$20,X,X;a8:
C	G,m+0(FP)
C	g,F;C	d,H;C	X,I;C	T,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn9360(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;A	100a,X;A	X,80(T);P	G,a9
A	l0+8(FP),F
J$12,F,F;E	F,F;A(V)(F),F
A	l1+12(FP),H
J$12,H,H;E	H,H;A(V)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G;a9:
A G,r0+16(FP)
L(M)
aa:C	k,X;ab:c$1,f,f;E	f,j;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	aa;ac:c	f,V,j;c$44,j,T;C	f,X;U	a8;ad:C	k,X;ae:E	f,j;c$1,f,f;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	ad;E	f,X;C$45,j;Z	j,(T)(X);U	ac;af:C	j,X;ag:E	g,f;c$1,g,g;C$-3689348814741910323,j;Ar	j,X,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,X,k;AF$48,k,k;Z	k,(T)(f);AE$9,X;AK	af;E	g,X;C$45,f;Z	f,(T)(X);U	a4

TEXT ·Fn8551(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;A	80(G),V;c$64,V,X;A	X,80(G);J$24,H,X;E	X,X;A(T)(X),X;Q	X,a0;J$16,X,g;E	g,g;A(T)(g),g;J$20,X,X;C	g,d;C	X,g;U	a5;a0:J$16,H,X;E	X,X;C(T)(X),X;AS$63,X,a1;c$12,V,g;E	g,g;Z	Y,(T)(g);c$13,V,g;C	Y,d;c	X,d,X;U	ag;a1:c$12,V,g;E	g,g;Z	Y,(T)(g);c$12,V,g;U	a3;a2:C	f,X;a3:c$1,g,g;E	g,d;C$-3689348814741910323,f;Ar	f,X,f;Aa$3,f,f;J	f,f,j;J	j<<2,j,j;c	j,X,j;AF$48,j,j;Z	j,(T)(d);AE$9,X;AK	a2;a4:c	g,V,d;c$12,d,d;a5:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	V,100a;J$24,F,X;E	X,X;A(T)(X),X;P	X,a7;J$16,F,X;E	X,X;C(T)(X),X;AS$63,X,a6;c$44,V,f;E	f,f;Z	Y,(T)(f);C	Y,f;c	X,f,X;c$45,V,f;U	ae;a6:c$44,V,f;E	f,f;Z	Y,(T)(f);c$44,V,f;U	ab;a7:J$16,X,f;E	f,f;A(T)(f),T;J$20,X,X;a8:
C	G,m+0(FP)
C	g,F;C	d,H;C	X,I;C	T,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn9360(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;A	100a,X;A	X,80(T);P	G,a9
A	l0+8(FP),F
J$12,F,F;E	F,F;A(V)(F),F
A	l1+12(FP),H
J$12,H,H;E	H,H;A(V)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G;a9:
A G,r0+16(FP)
L(M)
aa:C	k,X;ab:c$1,f,f;E	f,j;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	aa;ac:c	f,V,j;c$44,j,T;C	f,X;U	a8;ad:C	k,X;ae:E	f,j;c$1,f,f;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	ad;E	f,X;C$45,j;Z	j,(T)(X);U	ac;af:C	j,X;ag:E	g,f;c$1,g,g;C$-3689348814741910323,j;Ar	j,X,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,X,k;AF$48,k,k;Z	k,(T)(f);AE$9,X;AK	af;E	g,X;C$45,f;Z	f,(T)(X);U	a4

TEXT ·Fn8558(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;A	80(G),V;c$64,V,X;A	X,80(G);J$24,F,X;E	X,X;A(T)(X),X;Q	X,a0;J$16,X,g;E	g,g;A(T)(g),g;J$20,X,X;C	g,d;C	X,g;U	a5;a0:J$16,F,X;E	X,X;C(T)(X),X;AS$63,X,a1;c$12,V,g;E	g,g;Z	Y,(T)(g);c$13,V,g;C	Y,d;c	X,d,X;U	ag;a1:c$12,V,g;E	g,g;Z	Y,(T)(g);c$12,V,g;U	a3;a2:C	f,X;a3:c$1,g,g;E	g,d;C$-3689348814741910323,f;Ar	f,X,f;Aa$3,f,f;J	f,f,j;J	j<<2,j,j;c	j,X,j;AF$48,j,j;Z	j,(T)(d);AE$9,X;AK	a2;a4:c	g,V,d;c$12,d,d;a5:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	V,100a;J$24,H,X;E	X,X;A(T)(X),X;P	X,a7;J$16,H,X;E	X,X;C(T)(X),X;AS$63,X,a6;c$44,V,f;E	f,f;Z	Y,(T)(f);C	Y,f;c	X,f,X;c$45,V,f;U	ae;a6:c$44,V,f;E	f,f;Z	Y,(T)(f);c$44,V,f;U	ab;a7:J$16,X,f;E	f,f;A(T)(f),T;J$20,X,X;a8:
C	G,m+0(FP)
C	g,F;C	d,H;C	X,I;C	T,K;C	Y,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn9360(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;A	100a,X;A	X,80(T);P	G,a9
A	l0+8(FP),F
J$12,F,F;E	F,F;A(V)(F),F
A	l1+12(FP),H
J$12,H,H;E	H,H;A(V)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G;a9:
A G,r0+16(FP)
L(M)
aa:C	k,X;ab:c$1,f,f;E	f,j;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	aa;ac:c	f,V,j;c$44,j,T;C	f,X;U	a8;ad:C	k,X;ae:E	f,j;c$1,f,f;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	ad;E	f,X;C$45,j;Z	j,(T)(X);U	ac;af:C	j,X;ag:E	g,f;c$1,g,g;C$-3689348814741910323,j;Ar	j,X,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,X,k;AF$48,k,k;Z	k,(T)(f);AE$9,X;AK	af;E	g,X;C$45,f;Z	f,(T)(X);U	a4

TEXT ·Fn8559(SB),$112-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),T;A	80(G),V;c$64,V,X;A	X,80(G);J$24,F,X;E	X,X;A(T)(X),X;Q	X,a0;J$16,X,g;E	g,g;A(T)(g),g;J$20,X,X;C	g,d;C	X,g;U	a5;a0:J$16,F,X;E	X,X;C(T)(X),X;AS$63,X,a1;c$12,V,g;E	g,g;Z	Y,(T)(g);c$13,V,g;C	Y,d;c	X,d,X;U	ag;a1:c$12,V,g;E	g,g;Z	Y,(T)(g);c$12,V,g;U	a3;a2:C	f,X;a3:c$1,g,g;E	g,d;C$-3689348814741910323,f;Ar	f,X,f;Aa$3,f,f;J	f,f,j;J	j<<2,j,j;c	j,X,j;AF$48,j,j;Z	j,(T)(d);AE$9,X;AK	a2;a4:c	g,V,d;c$12,d,d;a5:
A	F,l0+8(FP)
A	H,l1+12(FP)
A	V,100a;J$24,H,X;E	X,X;A(T)(X),X;P	X,a7;J$16,H,X;E	X,X;C(T)(X),X;AS$63,X,a6;c$44,V,f;E	f,f;Z	Y,(T)(f);C	Y,f;c	X,f,X;c$45,V,f;U	ae;a6:c$44,V,f;E	f,f;Z	Y,(T)(f);c$44,V,f;U	ab;a7:J$16,X,f;E	f,f;A(T)(f),T;J$20,X,X;a8:
C	G,m+0(FP)
C	g,F;C	d,H;C	X,I;C	T,K;C$1,O;C G,8a;S(F,H),16a;S(I,K),24a;A O,32a;N ·gcasmFwdFn9360(SB);A 40a,G
C	m+0(FP),T
C	32(T),V;A	100a,X;A	X,80(T);P	G,a9
A	l0+8(FP),F
J$12,F,F;E	F,F;A(V)(F),F
A	l1+12(FP),H
J$12,H,H;E	H,H;A(V)(H),H;R	F,H;u	LO,F;u	HI,H;c	H,F,G;a9:
A G,r0+16(FP)
L(M)
aa:C	k,X;ab:c$1,f,f;E	f,j;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	aa;ac:c	f,V,j;c$44,j,T;C	f,X;U	a8;ad:C	k,X;ae:E	f,j;c$1,f,f;C$-3689348814741910323,k;Ar	k,X,k;Aa$3,k,k;J	k,k,r;J	r<<2,r,r;c	r,X,r;AF$48,r,r;Z	r,(T)(j);AE$9,X;AK	ad;E	f,X;C$45,j;Z	j,(T)(X);U	ac;af:C	j,X;ag:E	g,f;c$1,g,g;C$-3689348814741910323,j;Ar	j,X,j;Aa$3,j,j;J	j,j,k;J	k<<2,k,k;c	k,X,k;AF$48,k,k;Z	k,(T)(f);AE$9,X;AK	af;E	g,X;C$45,f;Z	f,(T)(X);U	a4

TEXT ·Fn8563(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8565(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn8568(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;C G,8a;S(F,H),16a;N ·gcasmFwdFn8569(SB);A 24a,G
C	m+0(FP),I
A	40(I),K;P	K,a1;P	G,a0;C	32(I),F
A	l0+8(FP),H
J$12,H,H;E	H,H;A(F)(H),H
A	l1+12(FP),I
J$12,I,I;E	I,I;A(F)(I),F;R	H,F;u	LO,F;u	HI,H;c	H,F,G;a0:
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn865(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$76,F,K;E	K,K;W(I)(K),I;R$1,I;z	a1
C	G,m+0(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a0
L(M)
a0:
L(M)
a1:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn866(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;J$76,F,O;E	O,O;W(K)(O),K;R$1,K;s	a0;C	H,F;C	I,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn11466(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1
A G,r0+24(FP)
L(M)
a0:C	H,F;C	I,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn11465(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;Q	K,a2;a1:C	Y,G
A G,r0+24(FP)
L(M)
a2:
A G,r0+24(FP)
L(M)

TEXT ·Fn8724(SB),$80-8
D
C m+0(FP),G
C	32(G),K;C	·_consts+712(SB),O;A(K)(O),F;Q	F,a0
C	G,m+0(FP)
C$8708152,H;C$16,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13311(SB);A 32a,G
C	m+0(FP),K
A	40(K),K;P	K,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn8738(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+720(SB),G;AC(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn876(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn37806(SB);A 24a,G;Q	G,a0;A	G,68a
C	m+0(FP),G
C	Y,F;C$2,H;C$8809800,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn10898(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;A	68a,G;a0:R$0,G;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn877(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn37806(SB);A 24a,G;Q	G,a0;A	G,68a
C	m+0(FP),G
C	Y,F;C$2,H;C$8809875,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn10898(SB)
C	m+0(FP),O
A	40(O),O;P	O,a1;A	68a,G;a0:R$0,G;u	EQ,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn882(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+112(SB),G;W(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn8851(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
Z(G),l;P	H,a0;C	Y,F;U	a7;a0:C	32(G),O;J$16,H,T;E	T,T;C	T,64a;A(O)(T),O;R$4,O;s	a1;J$20,H,F;C$4,H;C$8879606,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G;Q	G,a6
C	m+0(FP),G
C	32(G),T;C	64a,V;A(T)(V),O
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
C	V,T;a1:R$3,O;s	a2;J$20,H,F;C$3,H;C$8578816,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G;Q	G,a5
C	m+0(FP),G
C	32(G),T;C	64a,V;A(T)(V),O
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
a2:R$2,O;s	a3;J$20,H,F;C$2,H;C$8746113,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G;Q	G,a4
C	m+0(FP),G
A	l1+12(FP),H
a3:J$20,H,F;C G,8a;A F,16a;N ·gcasmFwdFn37968(SB);A 24a,G;R$0,G;u	NE,H
C	m+0(FP),G
A	l2+16(FP),I
A	l3+20(FP),K
C	H,F
A	l1+12(FP),H
U	a7;a4:
C	m+0(FP),G
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
C$1,F;U	a7;a5:
C	m+0(FP),G
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
C$1,F;U	a7;a6:
C	m+0(FP),G
A	l1+12(FP),H
A	l2+16(FP),I
A	l3+20(FP),K
C$1,F;a7:Q	F,a8;C$8192,F;C$9042072,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13870(SB)
C	m+0(FP),G
A	40(G),K;P	K,a9
A	l1+12(FP),H
a8:C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn13417(SB);A 24a,G
C	m+0(FP),H
C	32(H),H
A	l3+20(FP),I
A	l2+16(FP),K
J	K,I,I;E	I,I;Z	G,(H)(I);C	Y,G
A G,r0+32(FP)
L(M)
a9:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn887(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;E	H,H;C(F)(H),K;E	I,O;C(F)(O),O;J	O,K,K;C	K,(F)(H);J$8,I,H;E	H,H;C	K,(F)(H);C$1,G
A G,r0+24(FP)
L(M)

TEXT ·Fn8883(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:C	·_consts+728(SB),G;C(I)(G),G;J$8,H,F;E	F,F;C$4,K;A	K,(I)(F);E	H,F;C	G,(I)(F)
L(M)

TEXT ·Fn890(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),F;J$8,I,K;E	K,K;C(F)(K),K;E	H,H;C(F)(H),O;E	I,I;C(F)(I),I;AE	O,I;u	EQ,G;n	EQ,K,O,I;C	I,(F)(H)
A G,r0+24(FP)
L(M)

TEXT ·Fn8977(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),H;J$28,F,I;E	I,I;A(H)(I),H;Q	H,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:C$28000880,F;C G,8a;A F,16a;N ·gcasmFwdFn13803(SB)
C	m+0(FP),H
A	40(H),I;Q	I,a2;a1:
L(M)
a2:C	32(H),G;C	·_consts+736(SB),F;A	Y,(G)(F)
L(M)

TEXT ·Fn8994(SB),$48-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn8999(SB)
C	m+0(FP),H
A	40(H),I;P	I,a2
A	l2+16(FP),F
c$1,F,F;R$1,F;AK	a0;C	32(H),F
A	l4+24(FP),O
J$8,O,H;E	H,H;C$15,I;A	I,(F)(H);U	a1;a0:C$28089048,O;a1:C	O,G
A G,r0+32(FP)
L(M)
a2:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn8998(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C G,8a;A F,16a;N ·gcasmFwdFn13602(SB);A 24a,G
C	m+0(FP),H
A	40(H),I;P	I,a3;C	32(H),F;J$20,G,H;E	H,H;C$28010152,I;A	I,(F)(H);J$24,G,H;E	H,H;A	Y,(F)(H)
A	l0+8(FP),H
J$24,H,I;E	I,I;A(F)(I),I;Q	I,a4;J$19,H,K;E	K,K;W(F)(K),K;AS$1,K,a0;J$216,H,K;E	K,K;A(F)(K),K;P	K,a1;a0:J$32,H,K;U	a2;a1:C	·_consts+744(SB),O;A(F)(O),O;J	K,O,O;E	O,O;A(F)(O),K;a2:E	K,K;A(F)(K),K;E	H,H;W(F)(H),H;J$32,G,O;J	I<<4,K,T;R$1,H;s	ab;q$3,I,H;P	H,a9;U	a5;a3:C	Y,G
A G,r0+16(FP)
L(M)
a4:
A G,r0+16(FP)
L(M)
a5:c$1,I,H;q$268435455,H,H;R$3,H;AP	a7;U	a4;a6:J$64,O,O;C	H,K;a7:J$8,K,H;E	H,H;C(F)(H),H;J$8,O,I;E	I,I;C	H,(F)(I);E	K,H;C(F)(H),H;E	O,I;C	H,(F)(I);J$24,K,H;E	H,H;C(F)(H),H;J$24,O,I;E	I,I;C	H,(F)(I);J$16,K,H;E	H,H;C(F)(H),H;J$16,O,I;E	I,I;C	H,(F)(I);J$40,K,H;E	H,H;C(F)(H),H;J$40,O,I;E	I,I;C	H,(F)(I);J$32,K,H;E	H,H;C(F)(H),H;J$32,O,I;E	I,I;C	H,(F)(I);J$48,K,H;E	H,H;C(F)(H),H;J$48,O,I;E	I,I;C	H,(F)(I);J$56,K,H;E	H,H;C(F)(H),H;J$56,O,I;E	I,I;C	H,(F)(I);J$64,K,H;R	H,T;s	a6;U	a4;a8:c$1,H,H;a9:J$8,K,V;E	V,V;C(F)(V),V;J$8,O,X;E	X,X;C	V,(F)(X);E	K,V;C(F)(V),V;E	O,X;C	V,(F)(X);J$16,O,O;J$16,K,K;R$1,H;s	a8;U	a5;aa:J$16,O,O;C	H,K;ab:J$4,K,H;E	H,H;A(F)(H),H;E	K,I;A(F)(I),I;J$8,K,V;E	V,V;A(F)(V),V;J$8,O,X;E	X,X;A	V,(F)(X);J$4,O,X;E	X,X;A	H,(F)(X);E	O,H;A	I,(F)(H);AU$65280,V;z	ac;E	I,H;A(F)(H),I;J$1,I,I;A	I,(F)(H);ac:J$12,K,H;E	H,H;A(F)(H),H;J$12,O,I;E	I,I;A	H,(F)(I);J$16,K,H;R	H,T;s	aa;U	a4

TEXT ·Fn9005(SB),$64-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+752(SB),K;A(I)(K),I;P	I,a0;C$9783789,F;C$8,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
L(M)
a0:C$9843598,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn9008(SB),$64-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+752(SB),K;A(I)(K),I;P	I,a0
C	G,m+0(FP)
C$9783798,F;C$9,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn9015(SB),$64-8
D
C m+0(FP),G
C	32(G),I;C	·_consts+752(SB),K;A(I)(K),I;P	I,a0;C$9790392,F;C$7,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;P	I,a1
L(M)
a0:C$9836849,F;C$76,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn10962(SB);A 24a,G
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn9037(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),K;c$52,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn9038(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn9039(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a0;C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;P	F,a1
L(M)
a0:J$16,F,K;E	K,K;A(I)(K),K;c$48,K,K;E	K,K;A(I)(K),F;C G,8a;S(F,H),16a;N ·gcasmFwdFn9038(SB)
C	m+0(FP),I
A	40(I),I;Q	I,a2;a1:
L(M)
a2:
L(M)

TEXT ·Fn9042(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$24,G,G;E	G,G;W(I)(G),G;J$8,H,F;E	F,F;R$0,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn9052(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;E	H,O;W(K)(O),K;R$2,K;s	a1
C	G,m+0(FP)
C$1,F;C$8586985,H;C	Y,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13872(SB)
C	m+0(FP),K
A	40(K),K;P	K,a0;N Hp14(SB);U	a2;a0:C	Y,G
A G,r0+16(FP)
L(M)
a1:C	Y,G
A G,r0+16(FP)
L(M)
a2:U	a2

TEXT ·Fn9103(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,F;E	F,F;A(I)(F),F;Q	F,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$8,H,G;E	G,G;C$5,F;A	F,(I)(G);E	H,G;C$4614256656552045848,F;C	F,(I)(G)
L(M)

TEXT ·Fn9137(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;J$16,F,H;E	H,H;C$1167088121787636990,I;C	I,(G)(H);J$8,F,H;E	H,H;C$-1167088121787636991,I;C	I,(G)(H);E	F,F;C	Y,(G)(F)
L(M)

TEXT ·Fn920(SB),$80-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
Z(G),l;Q	F,a0;C	32(G),I;J$12,F,K;E	K,K;A(I)(K),O;P	O,a0
C	G,m+0(FP)
A	H,l1+12(FP)
C	K,64a;C	Y,F;U	a2;a0:
L(M)
a1:J$16,F,F;a2:C	·_consts+120(SB),O;J	F,O,O;E	O,O;A(I)(O),O;Q	O,a3;A	F,60a;C	O,F;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
C	m+0(FP),I
C	32(I),K;Q	G,a4;C	I,G;A	60a,F
A	l1+12(FP),H
C	K,I;C	64a,K;a3:R$240,F;s	a1;C	Y,G;U	a5;a4:A	60a,G;C$27969728,F;J	F,G,G;C	K,I;C	64a,K;a5:A	G,(I)(K);U	a0

TEXT ·Fn929(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A(H)(I),K;c$1,K,K;A	K,(H)(I);E	F,F;A(H)(F),F;J	K<<2,F,F;E	F,F;A(H)(F),G
A G,r0+16(FP)
L(M)

TEXT ·Fn9396(SB),$80-36
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
A l3+20(FP),K
A l4+24(FP),O
A l5+28(FP),T
C	32(G),O;J$16,H,T;E	T,T;A(O)(T),O;Q	O,a0
A	H,l1+12(FP)
C$8729643,F;C$8192,H;C$9043226,I;C	Y,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn10898(SB)
C	m+0(FP),G
A	40(G),O;P	O,a1
A	l1+12(FP),H
a0:C	H,F;C$1,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn9397(SB)
C	m+0(FP),I
A	40(I),I;P	I,a1;C	Y,G
A G,r0+32(FP)
L(M)
a1:C	Y,G
A G,r0+32(FP)
L(M)

TEXT ·Fn9402(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A	80(G),K;A	K,68a;c$16,K,O;A	O,80(G);c$1,K,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn9401(SB);A 32a,G
C	m+0(FP),K
A	40(K),O;Q	O,a0;C	Y,G
A G,r0+16(FP)
L(M)
a0:A	68a,F;A	F,80(K)
A G,r0+16(FP)
L(M)

TEXT ·Fn9474(SB),$80-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
Z(G),l;C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn37997(SB);A 24a,G
A	l0+8(FP),H
A	l1+12(FP),I
w	I,H,K
C	m+0(FP),O
C	32(O),T;AU$3,K;z	a0
A	l2+16(FP),K
C	K,g;C	H,X;C	I,V;U	af;a0:
A	l2+16(FP),K
R$0,K;u	NE,V;AU$3,I;s	a1;C	H,X;C	K,g;C	V,d;C	I,V;U	a9;a1:P	K,a2;C	H,X;C	K,g;C	V,d;C	I,V;U	a9;a2:E	I,V;W(T)(V),V;E	H,X;Z	V,(T)(X);Q	V,aa;J$1,I,V;J$1,H,X;c$1,K,g;AU$3,V;z	a3;R$1,K;s	a4;a3:R$1,K;u	NE,d;U	a9;a4:E	V,V;W(T)(V),V;E	X,d;Z	V,(T)(d);Q	V,ab;J$2,I,V;J$2,H,X;c$2,K,g;AU$3,V;z	a5;R$2,K;s	a6;a5:R$2,K;u	NE,d;U	a9;a6:E	V,V;W(T)(V),V;E	X,d;Z	V,(T)(d);Q	V,ab;J$3,I,V;J$3,H,X;c$3,K,g;AU$3,V;z	a7;R$3,K;s	a8;a7:R$3,K;u	NE,d;U	a9;a8:E	V,V;W(T)(V),V;E	X,d;Z	V,(T)(d);Q	V,ab;c$4,K,X;J$4,H,F;J$4,I,g;R$4,K;u	NE,V;C	V,d;C	g,V;C	X,g;C	F,X;a9:Q	d,ad;E	V,d;W(T)(d),d;Q	d,ab;R$4,g;Ag	af;U	ae;aa:C	K,g;C	H,X;ab:Q	g,ac;A	G,68a;C	O,G;C	X,F;C	Y,H;C	g,I;C G,8a;S(F,H),16a;A I,24a;N Hp36(SB);A	68a,G
A	l0+8(FP),H
A	l2+16(FP),K
ac:R	K,G;n	LO,G,K,F;J	H,F,G
A G,r0+24(FP)
L(M)
ad:C	Y,g;U	ab;ae:E	V,d;A(T)(d),d;C$16843008,f;c	d,f,j;AF	d,j,j;C$-2139062144,k;q	k,j,j;C$2139062144,k;AQ	k,j;s	ah;E	X,j;A	d,(T)(j);c$4,g,g;J$4,X,X;J$4,V,V;R$3,g;AK	ae;af:P	g,ah;U	ad;ag:c$1,g,g;J$1,V,V;ah:E	V,d;W(T)(d),d;E	X,f;Z	d,(T)(f);Q	d,ab;J$1,X,X;R$1,g;s	ag;U	ad

TEXT ·Fn9502(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;c$8,F,I;E	I,I;A(H)(I),H;Q	H,a0
A	F,l0+8(FP)
C	H,F;C G,8a;A F,16a;N ·gcasmFwdFn14136(SB)
C	m+0(FP),G
A	l0+8(FP),F
a0:C G,8a;A F,16a;N ·gcasmFwdFn13600(SB)
C	m+0(FP),H
A	40(H),H;Q	H,a1
L(M)
a1:
L(M)

TEXT ·Fn9524(SB),$96-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),K;C	·_consts+760(SB),O;A(K)(O),F;C$8451976,H;C$17,I;C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn13251(SB);A 32a,G
C	m+0(FP),K
C	32(K),O;P	G,a0;C	Y,T;U	a3;a0:E	G,T;A(O)(T),T;J$38,T,V;E	V,V;W(O)(V),V;Q	V,a1;C$24,G;U	a2;a1:C$20,G;a2:J	T,G,T;E	T,T;C	·_consts+768(SB),V;A(O)(V),V;A(O)(T),T;P	T,a3;C	V,T;a3:P	T,a4;C	Y,H;U	ab;a4:A	T,76a;J$16,T,V;E	V,V;C	V,80a;A(O)(V),O;R$4,O;s	a5;J$20,T,F;C	K,G;C$4,H;C$8879606,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G
C	m+0(FP),O
C	32(O),T;Q	G,aa;C	80a,V;A(T)(V),T;C	O,K;C	T,O;A	76a,T;a5:R$3,O;s	a6;J$20,T,F;C	K,G;C$3,H;C$8578816,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G
C	m+0(FP),O
C	32(O),T;Q	G,a9;C	80a,V;A(T)(V),T;C	O,K;C	T,O;A	76a,T;a6:R$2,O;s	a7;J$20,T,F;C	K,G;C$2,H;C$8746113,I;C	H,K;C G,8a;S(F,H),16a;S(I,K),24a;N ·gcasmFwdFn13678(SB);A 32a,G;Q	G,a8
C	m+0(FP),K
A	76a,T;a7:J$20,T,F;C	K,G;C G,8a;A F,16a;N ·gcasmFwdFn37968(SB);A 24a,G
C	m+0(FP),H
C	32(H),O;R$0,G;u	NE,H;U	ab;a8:
C	m+0(FP),F
C	32(F),O;C$1,H;U	ab;a9:C$1,H;C	T,O;U	ab;aa:C$1,H;C	T,O;ab:C	·_consts+776(SB),F;Z	H,(O)(F);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9586(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$260,F,F;R$151,F;AK	a0;C	32(G),H;C	·_consts+784(SB),I;J	F<<2,I,F;E	F,F;A(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9635(SB),$48-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;J$28,F,K;E	K,K;A(I)(K),K;Q	K,a1
C	G,m+0(FP)
C G,8a;N ·gcasmFwdFn11501(SB)
C	m+0(FP),F
A	40(F),F;Q	F,a0
L(M)
a0:
L(M)
a1:J$16,F,G;E	G,G;A(I)(G),G;c$4,G,G;E	G,G;A(I)(G),G;J$8,G,G;E	G,G;A(I)(G),G;J$8,H,F;E	F,F;R$1,G;C$3,G;C$2,H;n	NE,G,H,G;A	G,(I)(F)
L(M)

TEXT ·Fn9688(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
Q	F,a0
C	G,m+0(FP)
A	F,l0+8(FP)
C$23633176,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),I
J$84,I,F;C$23633176,H;C G,8a;S(F,H),16a;N ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),I;P	I,a1
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn11415(SB)
C	m+0(FP),H
A	40(H),H;P	H,a1;a0:
L(M)
a1:
L(M)

TEXT ·Fn9723(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),H;J$50,F,K;E	K,K;W(H)(K),K;R$1,K;s	a0;J$48,F,F;E	F,F;y(H)(F),F;E	I,K;C	F,(H)(K);C$4,G;U	a1;a0:C$1,G;a1:J$8,I,F;E	F,F;A	G,(H)(F);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn9734(SB),$16-28
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),H;J$16,F,F;E	F,F;y(H)(F),F;BE	F,a0;C$1,G;U	a1;a0:E	I,K;C	F,(H)(K);C$4,G;a1:J$8,I,F;E	F,F;A	G,(H)(F);C	Y,G
A G,r0+24(FP)
L(M)

TEXT ·Fn9745(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$48,F,F;q$255,F,F;R$54,F;AK	a0;C	32(G),H;C	·_consts+792(SB),I;J	I,F,F;E	F,F;W(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9757(SB),$16-16
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),G;E	F,I;W(G)(I),K;R$2,K;AK	a0;J$1,K,O;Z	O,(G)(I);J	F,K,F;J$1,F,F;E	F,F;Z	H,(G)(F);a0:
L(M)

TEXT ·Fn9772(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;c$45,F,H;R$81,H;AK	a0;C	32(G),H;C	·_consts+800(SB),I;J	F,I,F;c$45,F,F;E	F,F;W(H)(F),F;U	a1;a0:C	Y,F;a1:C	F,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9817(SB),$64-12
D
C m+0(FP),G
C	32(G),H;C	·_consts+808(SB),I;A(H)(I),I;AQ$1,I;s	a5;C	·_consts+816(SB),I;A(H)(I),I;R$1,I;Ac	a0;C$1,K;U	a2;a0:C	·_consts+824(SB),I;A(H)(I),I;P	I,a1;C$1,K;U	a2;a1:J$20,I,K;E	K,K;A(H)(K),K;AS$31,K,a2;J$28,I,I;E	I,I;W(H)(I),I;R$1,I;z	a3;C$1,K;a2:
C	G,m+0(FP)
C	K,F;C G,8a;A F,16a;N ·gcasmFwdFn37767(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;U	a4;a3:C	·_consts+832(SB),F;C$8,I;A	I,(H)(F);C	Y,G;a4:C	·_consts+808(SB),F;A	G,(H)(F);U	a6;a5:C	I,G;a6:
A G,r0+8(FP)
L(M)

TEXT ·Fn9819(SB),$16-20
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),F;AH	·_consts+840(SB),(H,I);A(F)(H),H;A	H,(F)(I);C	·_consts+840(SB),H;C$7588,I;A	I,(F)(H);C	Y,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9875(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$4,F,F;E	F,F;A(G)(F),H;AU$96,H;s	a0;AF$32,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn9876(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;J$4,F,F;E	F,F;A(G)(F),H;q$96,H,I;R$32,I;s	a0;q$-97,H,H;A	H,(G)(F);a0:
L(M)

TEXT ·Fn9878(SB),$64-12
D
C m+0(FP),G
Z(G),l;C$16,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;J$8,G,I;E	I,I;C	Y,(H)(I);E	G,I;C	Y,(H)(I)
A G,r0+8(FP)
L(M)

TEXT ·Fn9879(SB),$48-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;J$8,F,I;E	I,I;A	Y,(H)(I);E	F,I;C	Y,(H)(I);J$12,F,I;E	I,I;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
A	l0+8(FP),F
C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
L(M)

TEXT ·Fn9910(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
C	32(G),I;E	F,K;A(I)(K),K;E	K,K;A(I)(K),K;J$8,K,K;E	K,K;A(I)(K),F;E	H,K;A(I)(K),K;E	K,K;A(I)(K),K;J$8,K,K;E	K,K;A(I)(K),H;C G,8a;S(F,H),16a;N ·gcasmFwdFn37990(SB);A 24a,G
A G,r0+16(FP)
L(M)

TEXT ·Fn9911(SB),$16-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),G;C	·_consts+856(SB),H;A	F,(G)(H);J$16,F,H;C	·_consts+864(SB),I;R$0,F;n	NE,H,Y,F;A	F,(G)(I)
L(M)

TEXT ·Fn9917(SB),$16-12
D
C m+0(FP),G
C	32(G),F;C	·_consts+872(SB),H;A(F)(H),H;P	H,a0;C	Y,G
A G,r0+8(FP)
L(M)
a0:E	H,I;W(F)(I),F;R$0,F;n	NE,H,Y,G
A G,r0+8(FP)
L(M)

TEXT ·Fn992(SB),$64-12
D
C m+0(FP),G
A l0+8(FP),F
C	32(G),H;E	F,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$4,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),G
C	32(G),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$8,I,I;E	I,I;C	I,48a;A(H)(I),F;C G,8a;A F,16a;N ·gcasmFwdFn38023(SB)
C	m+0(FP),H
C	32(H),H;C	48a,I;A	Y,(H)(I)
A	l0+8(FP),I
J$16,I,I;E	I,I;C	Y,(H)(I)
L(M)

TEXT ·Fn9921(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$16,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;J$8,G,I;E	I,I
A	l0+8(FP),K
A	K,(H)(I);J$12,G,I;E	I,I;A	Y,(H)(I);E	G,I;C	Y,(H)(I)
A G,r0+16(FP)
L(M)

TEXT ·Fn9948(SB),$80-20
D
C m+0(FP),G
A l0+8(FP),F
A l1+12(FP),H
A l2+16(FP),I
C	32(G),K;A	80(G),O;A	O,68a;c$16,O,T;A	T,80(G);c$4,O,O;E	O,O;A	I,(K)(O);C G,8a;S(F,H),16a;A I,24a;N ·gcasmFwdFn9947(SB)
C	m+0(FP),K
A	40(K),O;Q	O,a0
L(M)
a0:A	68a,G;A	G,80(K)
L(M)

TEXT ·Fn9951(SB),$64-12
D
C m+0(FP),G
Z(G),l;C$20,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;J$16,G,I;E	I,I;Z	Y,(H)(I);J$8,G,I;E	I,I;C$4294967296,K;C	K,(H)(I);E	G,I;C	Y,(H)(I)
A G,r0+8(FP)
L(M)

TEXT ·Fn9992(SB),$64-20
D
C m+0(FP),G
A l0+8(FP),F
Z(G),l;C$24,F;C G,8a;A F,16a;N ·gcasmFwdFn38022(SB);A 24a,G
C	m+0(FP),H
C	32(H),H;J$4,G,I;E	I,I;C	Y,(H)(I);E	G,I
A	l0+8(FP),K
A	K,(H)(I);J$12,G,I;E	I,I;C	Y,(H)(I);J$20,G,I;E	I,I;A	Y,(H)(I)
A G,r0+16(FP)
L(M)

DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7f00000000000000+0(SB)/8,$0x7f00000000000000
GLOBL ·gcf64_7f00000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0010000000000000+0(SB)/8,$0x0010000000000000
GLOBL ·gcf64_0010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe9884540000000+0(SB)/8,$0x3fe9884540000000
GLOBL ·gcf64_3fe9884540000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf32_461c4000+0(SB)/4,$0x461c4000
GLOBL ·gcf32_461c4000(SB),RODATA|NOPTR,$4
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
DATA ·gcf64_bf747ae147ae147b+0(SB)/8,$0xbf747ae147ae147b
GLOBL ·gcf64_bf747ae147ae147b(SB),RODATA|NOPTR,$8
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
DATA ·gcf64_3ff199999999999a+0(SB)/8,$0x3ff199999999999a
GLOBL ·gcf64_3ff199999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_c0962066151add8b+0(SB)/8,$0xc0962066151add8b
GLOBL ·gcf64_c0962066151add8b(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fc0000000000000+0(SB)/8,$0x7fc0000000000000
GLOBL ·gcf64_7fc0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn729_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn729(SB),G
C G,ret+0(FP)
L
