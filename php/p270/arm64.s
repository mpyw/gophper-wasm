//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp3 ·gcasmH3
#define Hp347 ·gcasmH347
#define Hp35 ·gcasmH35
#define Hp400 ·gcasmH400
#define Hp5 ·gcasmH5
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

#define A MOVW
#define C MOVD
#define a (RSP)
#define D NO_LOCAL_POINTERS
#define E MOVWU
#define F R0
#define G R1
#define H R3
#define I R2
#define J R4
#define K ADD
#define L CALL
#define M R5
#define N CBNZW
#define O RET
#define P R30
#define Q CMPW
#define R CBZW
#define S STPW
#define T R6
#define U JMP
#define V SUB
#define W R7
#define X MOVBU
#define Y ZR
#define Z MOVB
#define c R10
#define d R8
#define f BNE
#define g R12
#define j R9
#define k R11
#define l CMP
#define n LDP
#define q R27
#define r R26
#define s FMOVD
#define t CSEL
#define u R15
#define v HINT
#define w BEQ
#define y AND
#define z R13
#define AA CSET
#define AB BHS
#define AC BHI
#define AD R17
#define AE BGE
#define AF R14
#define AG R21
#define AH R23
#define AI WORD
#define AJ CMNW
#define AK R16
#define AL MOVHU
#define AM BLO
#define AN UBFX
#define AO MADDW
#define AP FCMPD
#define AQ MOVH
#define AR ORR
#define AS EOR
#define AT RORW
#define AU LSL
#define AV R22
#define AW TBZ
#define AY BGT
#define AZ TBNZ
#define Aa TSTW
#define Ac BLE
#define Ad R25
#define Af R19
#define Ag BLS
#define Ah R20
#define Aj SDIVW
#define Ak LSR
#define Al R24
#define Am FDIVD
#define An BLT
#define Aq FADDD
#define Ar MULW
#define As SBFX
#define At MUL
#define Au SCVTFWD
#define Av FCVTZSDW
#define Aw ASR
#define Ay UBFIZ
#define Az SCVTFD
#define BA CLZW
#define BB VUADDLV
TEXT ·Fn10013(SB),$112-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;C$16,M;A	M,(H)(J);K$32,G,J;E	J,J;A(H)(J),J;K$4,G,M;E	M,M;A	J,(H)(M);K$8,G,J;E	J,J;C	J,88a;A(H)(J),G;R	G,a0;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l1+12(FP),I
a0:C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;K$1,F,G;A	G,84a
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;R	F,a1;A	76a,J;AJ$1,J;w	a1;A	F,80a;C	H,96a;C	F,G;A	84a,H;C	I,F
A	l1+12(FP),I
C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	80a,F;C	96a,H;a1:C	88a,G;A	F,(H)(G)
O(P)

TEXT ·Fn10021(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),H;R	H,a0;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn9893(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),G
a0:K$12,G,H;E	H,H;A(I)(H),H;A	H,52a;K$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)
a1:
O(P)

TEXT ·Fn10029(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;E	I,M;A(J)(M),M;K$12,M,T;E	T,T;A(J)(T),T;E	T,W;A(J)(W),H;R	H,a0;C	J,80a;A	M,76a;K$4,T,M;E	M,M;A(J)(M),G;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
C	m+0(FP),F
C	80a,J;A	76a,M;a0:K$16,M,I;E	I,I;A(J)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn9892(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1
O(P)
a1:
O(P)

TEXT ·Fn10031(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;C	32(G),J
A	l1+12(FP),I
K$8,I,M;E	M,M;C$775,T;A	T,(J)(M);E	I,M;A	F,(J)(M);C	·_consts+672(SB),M;A(J)(M),J;R	J,a1;C	G,F;C	J,G;C$7691,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9890(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn10039(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;C	·_consts+680(SB),M;X(H)(M),M;A(H)(J),T;N	M,a1
C	F,m+0(FP)
K$24,T,J;E	J,J;X(H)(J),H;C	G,I;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9916(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:K$28,T,G;A	G,(H)(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn10044(SB),$64-8
D
C m+0(FP),F
C	32(F),I;C	·_consts+688(SB),H;X(I)(H),H;Q$1,H;f	a0
C	F,m+0(FP)
C	·_consts+696(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;a0:C	·_consts+704(SB),F;C	Y,(I)(F);C	·_consts+688(SB),F;Z	Y,(I)(F)
O(P)

TEXT ·Fn10047(SB),$48-8
D
C m+0(FP),F
C	32(F),G;C	·_consts+712(SB),I;X(G)(I),I;AW$2,I,a0;C	·_consts+720(SB),I;A(G)(I),I;Q$2,I;f	a0;C	·_consts+688(SB),I;X(G)(I),G;AZ$0,G,a0
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn10045(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn10061(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;C	·_consts+712(SB),G;X(F)(G),G;AW$2,G,a0;C	·_consts+728(SB),G;C$1,H;Z	H,(F)(G);C	·_consts+736(SB),G;C$1,H;A	H,(F)(G);C$3,G;U	a1;a0:C$2,G;a1:K$8,I,I;E	I,I;A	G,(F)(I)
O(P)

TEXT ·Fn10092(SB),$128-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;E	I,I;A(H)(I),I;A	I,80a;C$24,G;C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F;A	F,100a
C	m+0(FP),I
C	32(I),H;K$4,F,J;E	J,J;C	Y,(H)(J);E	F,J;C$8479533,M;A	M,(H)(J);K$12,F,J;E	J,J;C	Y,(H)(J);K$20,F,J;E	J,J;A	Y,(H)(J);A	80a,J;K$4,J,M;E	M,M;A(H)(M),M;K$8,J,J;E	J,J;A	80(I),T;V$16,T,W;V$4,T,d;E	d,d;E	M,j;s	j,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;s	F0,j;A(H)(J),G;A	W,80(I);A	Y,(H)(d);Q$1,j;f	a4;A	G,96a;A	T,68a;C	d,112a;RBITW	M,J;BA	J,J;Q$1,J;Ac	a1;V$2,J,M;Q$1,M;Ag	a0;Q$4,J;f	a4;C	·_consts+744(SB),J;A(H)(J),H;A	H,104a;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	68a,I;V$4,I,J;A	104a,G;A	96a,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn9889(SB);A 32a,F
C	m+0(FP),F
C	32(F),H;A	100a,F
C	m+0(FP),I
A	68a,T;C	112a,d;U	a4;a0:C	·_consts+752(SB),J;A(H)(J),H;A	H,108a;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	68a,I;V$4,I,J;A	108a,G;A	96a,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn9889(SB);A 32a,F
C	m+0(FP),F
C	32(F),H;A	100a,F
C	m+0(FP),I
A	68a,T;C	112a,d;U	a4;a1:C	I,F;C F,8a;L ·gcasmFwdFn9867(SB);A 16a,F;A	F,88a;C$9582906,G;A	96a,I;C	F,H;C$-1,J
C	m+0(FP),F
C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn9870(SB)
C	m+0(FP),F
C	32(F),G;C	·_consts+760(SB),I;A(G)(I),I;E	I,I;A(G)(I),I;R	I,a2;A	I,76a;A	88a,I;K$4,I,I;E	I,I;A(G)(I),I;A	I,72a;K$4,I,I;E	I,I;A(G)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn37968(SB);A 24a,F;A	F,64a
C	m+0(FP),I
C	32(I),H;A	76a,J;U	a8;a2:C	Y,I;a3:C	112a,H;A	I,(G)(H);A	88a,G;C F,8a;A G,16a;L ·gcasmFwdFn9868(SB)
C	m+0(FP),F
C	32(F),H;A	100a,F
C	m+0(FP),I
A	68a,T;C	112a,d;a4:A(H)(d),H;A	T,80(I);C	F,G;C	I,F;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn10076(SB)
C	m+0(FP),H
A	40(H),J;N	J,a5;C	32(H),F
A	l0+8(FP),G
K$12,G,G;U	a7;a5:
O(P)
a6:K$16,I,G;a7:E	G,G;A(F)(G),I;N	I,a6;A	100a,I;A	I,(F)(G)
O(P)
a8:E	J,M;A(H)(M),M;K$32,M,T;E	T,T;A(H)(T),T;Q	T,F;f	a9;A	J,84a;A	M,92a;K$28,M,J;E	J,J;A(H)(J),J;A	72a,M;E	M,M;A(H)(M),M;K$16,J,T;E	T,T;A(H)(T),H;K$20,J,G;C	I,F;C	M,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),M;R	F,aa;A	64a,F;C	J,I;A	84a,J;C	M,H;A	92a,M;a9:K$8,J,J;E	J,J;A(H)(J),J;N	J,a8;C	I,F;C	M,I;C	H,G;U	a3;aa:C	J,F;A	92a,I;C	M,G;U	a3

TEXT ·Fn10172(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,56a;V$64,J,M;A	M,60a;V$56,J,M;V$80,J,I;A	I,80(F);C	·_consts+768(SB),T;X(H)(T),T;E	M,M;Z	T,(H)(M);C	·_consts+776(SB),M;AL(H)(M),M;V$55,J,T;E	T,T;AQ	M,(H)(T);C	·_consts+784(SB),M;C(H)(M),M;V$52,J,T;E	T,T;C	T,80a;C	M,(H)(T);C	·_consts+792(SB),M;A(H)(M),M;V$44,J,T;E	T,T;A	M,(H)(T);C	·_consts+800(SB),M;C(H)(M),M;V$40,J,T;E	T,T;C	M,(H)(T);V$72,J,J;E	J,J;C	J,72a;C	Y,(H)(J);E	I,J;C	J,64a;C	Y,(H)(J);C$26781864,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn37733(SB);A 24a,F
C	m+0(FP),H
C	32(H),J;C	72a,M;A(J)(M),M;C	64a,T;C(J)(T),T;C	·_consts+808(SB),W;C(J)(W),W;A	56a,d;V$24,d,j;E	j,j;C	W,(J)(j);C	·_consts+816(SB),W;C(J)(W),W;V$16,d,j;E	j,j;C	W,(J)(j);C	·_consts+824(SB),W;C(J)(W),W;V$8,d,j;E	j,j;C	W,(J)(j);C	·_consts+832(SB),W;C(J)(W),W;V$32,d,j;E	j,j;C$1000000000,c;MADD	T,M,c,M;V	W,M,M;C	M,(J)(j);A	60a,M;A	M,80(H)
A	l1+12(FP),M
K$8,M,T;E	T,T;C$4,W;A	W,(J)(T);C	80a,T;E(J)(T),T;E	M,M;C	T,(J)(M);A	d,80(H)
O(P)

TEXT ·Fn10173(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,64a;V$64,J,M;A	M,68a;V$56,J,M;V$80,J,I;A	I,80(F);C	·_consts+768(SB),T;X(H)(T),T;E	M,M;Z	T,(H)(M);C	·_consts+776(SB),M;AL(H)(M),M;V$55,J,T;E	T,T;AQ	M,(H)(T);C	·_consts+784(SB),M;C(H)(M),M;V$52,J,T;E	T,T;C	M,(H)(T);C	·_consts+792(SB),M;A(H)(M),M;V$44,J,T;E	T,T;A	M,(H)(T);C	·_consts+800(SB),M;C(H)(M),M;V$40,J,T;E	T,T;C	M,(H)(T);V$72,J,J;E	J,J;C	J,80a;C	Y,(H)(J);E	I,J;C	J,72a;C	Y,(H)(J);C$26781864,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn37733(SB);A 24a,F
C	m+0(FP),H
C	32(H),J;C	80a,M;A(J)(M),M;C	72a,T;C(J)(T),T;C	·_consts+808(SB),W;C(J)(W),W;A	64a,d;V$24,d,j;E	j,j;C	W,(J)(j);C	·_consts+816(SB),W;C(J)(W),W;V$16,d,j;E	j,j;C	W,(J)(j);C	·_consts+824(SB),W;C(J)(W),W;V$8,d,j;E	j,j;C	W,(J)(j);C	·_consts+832(SB),W;C(J)(W),W;V$32,d,j;E	j,j;C$1000000000,c;MADD	T,M,c,M;V	W,M,M;C	M,(J)(j);A	68a,M;A	M,80(H)
A	l1+12(FP),M
K$8,M,T;E	T,T;C$4,W;A	W,(J)(T);V$48,d,T;E	T,T;E(J)(T),T;E	M,M;C	T,(J)(M);A	d,80(H)
O(P)

TEXT ·Fn10184(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C$4,G;C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F;A	F,68a
C	m+0(FP),F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn10209(SB);A 32a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),H;A	68a,G;E	G,J;A	F,(H)(J);N	F,a0;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);C	Y,G;a0:C	G,F
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn10196(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn9883(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;C	48a,H;A(I)(H),H;A	H,44a;K$8,H,J;E	J,J;A	Y,(I)(J);E	H,J;C	Y,(I)(J);K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	44a,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),G
K$8,G,H;E	H,H;A(I)(H),I;R	I,a2;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn9893(SB)
C	m+0(FP),F
A	40(F),I;R	I,a1;a0:
O(P)
a1:
A	l0+8(FP),G
a2:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn10217(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;A(H)(J),J;K$16,J,J;E	J,J;A(H)(J),J;V$1,J,J;Q$11,J;AC	a0;C	·_consts+840(SB),M;K	J<<2,M,J;E	J,J;A(H)(J),H;U	a1;a0:C$9844351,H;a1:
C	F,m+0(FP)
C	G,I;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn10215(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a2;C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn10287(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;K$8,I,T;E	T,T;C(M)(T),W;CBNZ	W,a0;C	T,80a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),M;C	80a,I;C(M)(I),W
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
a0:n	·_consts+848(SB),(T,d);A(M)(T),T;A(M)(d),d;AR	W,d,d;K	d<<2,T,d;E	d,d;A(M)(d),d;AJ$1,d;w	a1;K	T,d,d;K$24,d,j;E	j,j;A(M)(j),j;Q	j,I;w	a6;A	T,64a;C	W,72a;U	a7;a1:C	Y,T;a2:R	T,a4;R	J,a3;K$8,J,G;E	G,G;A	Y,(M)(G);E	J,G;C	Y,(M)(G);a3:C	Y,F
A F,r0+24(FP)
O(P)
a4:C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13568(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a5
A F,r0+24(FP)
O(P)
a5:C	Y,F
A F,r0+24(FP)
O(P)
a6:C	d,T;U	a2;a7:K$16,d,c;E	c,c;C(M)(c),c;l	c,W;f	a8;R	j,a8;K$16,j,c;E	c,c;A(M)(c),c;K$16,I,k;E	k,k;A(M)(k),k;Q	c,k;f	a8;A	d,68a;K$20,j,G;K$20,I,I;C	c,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),M;R	F,aa;C	J,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
A	64a,T;C	72a,W;A	68a,d;a8:K$12,d,d;E	d,d;A(M)(d),d;AJ$1,d;w	a9;K	T,d,d;K$24,d,j;E	j,j;A(M)(j),j;Q	j,I;f	a7;U	a6;a9:C	Y,T;U	a2;aa:C	J,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
A	68a,d;U	a6

TEXT ·Fn10291(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8678770,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn10327(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;V$8,G,H;E	H,H;A(I)(H),I;R	I,a0
A	G,l0+8(FP)
C	H,48a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn16088(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),G
V$4,G,H;E	H,H;A	Y,(I)(H);C	48a,H;A	Y,(I)(H);a0:C F,8a;A G,16a;L ·gcasmFwdFn13601(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)

TEXT ·Fn10328(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8658477,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn1034(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;AN$8,G,$24,I;C$983055,H;y	H,I,I;y	H,G,G;K	G,G,G;K	G<<2,G,G;K	I,G,G;y$255,G,I;AN$16,G,$16,G;C$100,H;AO	H,G,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn10390(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;K$32,G,T;E	T,T;A(M)(T),T;K$12,J,J;E	J,J;A(M)(J),J;K$100,J,J;E	J,J;A(M)(J),J;K$68,J,J;E	J,J;A(M)(J),J;K$8,J,J;E	J,J;A(M)(J),J;Q	T,J;w	a0
A	I,l1+12(FP)
A	H,l2+16(FP)
K$4,H,J;E	J,J;A(M)(J),J;E	J,J;A(M)(J),I;C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15415(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1
A	l1+12(FP),I
A	l2+16(FP),H
C	F,G;C	J,F;a0:C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1735(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1
O(P)
a1:
O(P)

TEXT ·Fn10449(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;E	G,T;A(M)(T),T;N	T,a0;C	Y,F;U	a6;a0:E	T,T;A(M)(T),T;N	T,a1;C	Y,F;U	a6;a1:
A	I,l1+12(FP)
A	80(F),W;V$16,W,d;A	d,80(F);K$36,T,d;E	d,d;A(M)(d),d;N	d,a2;K$32,T,j;E	j,j;A(M)(j),d;a2:
C	F,m+0(FP)
A	W,68a;V$4,W,I;K$8,T,J;C	d,G;C	Y,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37517(SB);A 32a,F
A	l1+12(FP),G
N	G,a3
C	m+0(FP),I
A	68a,J;U	a5;a3:N	F,a4
C	m+0(FP),I
A	68a,J;U	a5;a4:
C	m+0(FP),I
C	32(I),H;A	68a,J;V$4,J,M;E	M,M;A(H)(M),M;E	G,G;A	M,(H)(G);a5:A	J,80(I);a6:
A F,r0+16(FP)
O(P)

TEXT ·Fn1045(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;R	G,a2;K$12,G,J;E	J,J;A(I)(J),M;V$1,M,T;A	T,(I)(J);Q$1,M;f	a0
C	F,m+0(FP)
C	H,48a;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	48a,H;a0:A	Y,(I)(H);U	a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn10552(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C$1,F;C$23656528,H;U	a1;a0:C	J,F;a1:Q	F,G;w	a2;K$28,H,H;E	H,J;A(I)(J),J;N	J,a0;C	Y,H;a2:C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn10577(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$513,G,H;E	H,H;A	Y,(I)(H);E	G,H;Z	Y,(I)(H);K$520,G,H;E	H,H;A	Y,(I)(H);K$517,G,H;E	H,H;AQ	Y,(I)(H);K$524,G,G;C F,8a;A G,16a;L ·gcasmFwdFn13518(SB)
C	m+0(FP),I
A	40(I),I;R	I,a0
O(P)
a0:
O(P)

TEXT ·Fn10583(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$844,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10589(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;K$40,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10594(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;K$24,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10595(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10598(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;K$4,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10606(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10616(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$860,G,H;E	H,H;A(J)(H),H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10645(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$840,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn10666(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;C(F)(I),I;C	·_consts+864(SB),H;C	I,(F)(H);K$8,G,I;E	I,I;C(F)(I),I;C	·_consts+872(SB),H;C	I,(F)(H);E	G,G;C(F)(G),G;C	·_consts+880(SB),I;C	G,(F)(I)
O(P)

TEXT ·Fn10674(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;A(F)(I),I;C	·_consts+888(SB),H;A	I,(F)(H);K$8,G,I;E	I,I;C(F)(I),I;C	·_consts+896(SB),H;C	I,(F)(H);E	G,G;C(F)(G),G;C	·_consts+904(SB),I;C	G,(F)(I)
O(P)

TEXT ·Fn10676(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;C(F)(I),I;C	·_consts+912(SB),H;C	I,(F)(H);K$8,G,I;E	I,I;C(F)(I),I;C	·_consts+920(SB),H;C	I,(F)(H);E	G,G;C(F)(G),G;C	·_consts+928(SB),I;C	G,(F)(I)
O(P)

TEXT ·Fn10699(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	I,(M)(W);V$4,T,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn15024(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M);Q$0,F;AA	NE,F
A F,r0+24(FP)
O(P)

TEXT ·Fn10766(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),J;K$12,G,M;E	M,M;A(I)(M),M;Q	J,M;Ag	a0;K$1,J,M;A	M,(I)(H);E	G,G;A(I)(G),G;AU$7,J,I;V	J<<4,I,I;K	G,I,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn10875(SB),$16-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),G;K$20,I,I;U	a1;a0:C	H,I;a1:K$1,I,H;E	I,J;Z(G)(J),J;y$255,J,M;Q$32,M;f	a2;C	H,I;U	a1;a2:V$14,J,T;AJ$6,T;AC	a0;Q$43,M;f	a3;C$1,F;U	a4;a3:Q$45,M;f	a5;C	Y,F;a4:E	H,M;Z(G)(M),J;U	a6;a5:C	I,H;C$1,F;a6:V$48,J,I;Q$9,I;AC	a7;K$1,H,H;C	Y,J;U	ac;a7:C	Y,I;a8:C	Y,H;V	I,H,H;Q$0,F;t	NE,H,I,I;l$4096,I;An	a9;C	·_consts+936(SB),H;C	I,(G)(H);C	Y,F;U	aa;a9:C$-1,F;aa:
A F,r0+32(FP)
O(P)
ab:K$1,H,H;C	I,J;C	M,I;ac:K	J,J,J;K	J<<2,J,J;E	H,M;Z(G)(M),M;V$48,M,M;E	I,I;V	I,J,I;Q$10,M;AM	ab;U	a8

TEXT ·Fn1091(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466440,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn10926(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),M;N	I,a0;C	Y,G;U	a7;a0:
A	I,l1+12(FP)
K$16,I,T;E	T,T;C	T,80a;A(M)(T),M;Q$4,M;f	a1;K$20,I,G;C$4,I;C$8879606,H;C	I,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),M
C	32(M),T;R	F,a6;C	80a,W;A(T)(W),T;C	M,F
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	T,M;C	W,T;a1:Q$3,M;f	a2;K$20,I,G;C$3,I;C$8578816,H;C	I,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),M
C	32(M),T;R	F,a5;C	80a,W;A(T)(W),T;C	M,F
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	T,M;a2:Q$2,M;f	a3;K$20,I,G;C$2,I;C$8746113,H;C	I,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13678(SB);A 32a,F;R	F,a4
C	m+0(FP),F
A	l1+12(FP),I
a3:K$20,I,G;C F,8a;A G,16a;L ·gcasmFwdFn37968(SB);A 24a,F
C	m+0(FP),I
C	32(I),M;Q$0,F;AA	NE,H;C	I,F
A	l3+20(FP),J
C	H,G
A	l2+16(FP),H
U	a7;a4:
C	m+0(FP),F
C	32(F),M
A	l2+16(FP),H
A	l3+20(FP),J
C$1,G;U	a7;a5:C	M,F
A	l2+16(FP),H
A	l3+20(FP),J
C$1,G;C	T,M;U	a7;a6:C	M,F
A	l2+16(FP),H
A	l3+20(FP),J
C$1,G;C	T,M;a7:N	G,a8;A	G,76a;C	Y,G;C$8192,I;C$9045354,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn10898(SB)
C	m+0(FP),M
A	40(M),T;N	T,a9;C	32(M),M;A	76a,G
A	l2+16(FP),H
A	l3+20(FP),J
a8:K	H,J,I;E	I,I;Z	G,(M)(I);C	Y,F
A F,r0+32(FP)
O(P)
a9:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn10939(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;R	I,a1
A	T,l5+28(FP)
C	32(F),H;K$16,I,J;E	J,J;A(H)(J),H;A	H,68a;K$20,I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	68a,I;Q	I,F;w	a0;C$-1,G;U	a2;a0:
A	l5+28(FP),T
a1:Q$32,T;CSETM	EQ,G;a2:C	G,F
A F,r0+32(FP)
O(P)

TEXT ·Fn10997(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),J;E	J,J;A(H)(J),J;K$4,J,M;E	M,M;X(H)(M),M;AZ$6,M,a0;E	J,M;A(H)(M),T;K$1,T,T;A	T,(H)(M);a0:
C	F,m+0(FP)
C	I,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11570(SB)
C	m+0(FP),H
A	40(H),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn10999(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,I;A	I,80(F);E	G,J;A(H)(J),G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11000(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;C	32(H),J
A	l1+12(FP),M
E	M,M;A(J)(M),G;C	F,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	68a,G;A	G,80(H);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn11029(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,52a;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	Y,(H)(M);V$8,J,M;E	M,M;A	G,(H)(M);V$8,J,I;C$28086332,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn13516(SB)
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	52a,F;A	F,80(H)
O(P)

TEXT ·Fn11030(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,T;E	T,T;A	G,(J)(T);V$4,M,H;C$28086332,G;C$8512,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn11031(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	I,H;K$4,G,M;E	M,M;E	G,T;A(J)(T),T;n	56(F),(W,d);A(J)(H),G;A(J)(M),I;l	d,T;AB	a3;K	T<<4,W,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn11033(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+944(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn11054(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;K$4,G,H;E	H,H;X(I)(H),H;AZ$6,H,a0;E	G,H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn11062(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	Y,J;U	a1;a0:K$1,J,J;a1:K	G,J,M;E	M,T;X(H)(T),T;Q$32,T;w	a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
R	J,a3;A	M,84a;C	M,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;AJ$1,F;f	a2;C	I,F
A	l0+8(FP),G
A	l1+12(FP),I
U	a3;a2:C	H,88a;K$1,F,H;C	I,F
A	l0+8(FP),G
A	84a,I;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
C	m+0(FP),F
A	l0+8(FP),G
A	l1+12(FP),I
C	88a,H;a3:C	G,J;U	a5;a4:K$1,G,G;a5:E	G,M;X(H)(M),T;Q$32,T;w	a7;V$33,T,W;Q$12,W;AC	a6;C$95,T;U	a4;a6:Q$46,T;f	a8;a7:C$95,T;Z	T,(H)(M);U	a4;a8:Q$91,T;t	NE,T,Y,M;R	M,a9;C$95,T;U	a4;a9:C	J,G;C$91,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37988(SB);A 24a,F;R	F,aa
C	m+0(FP),H
C	32(H),J;U	af;aa:
C	m+0(FP),F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;C$28086272,G
A	l0+8(FP),I
C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,ab
C	m+0(FP),G
C	32(G),G;U	ac;ab:
C	m+0(FP),F
A	l0+8(FP),G
A	l1+12(FP),I
C$28086440,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn11035(SB)
C	m+0(FP),J
A	40(J),M;N	M,ad;C	32(J),G;ac:C	·_consts+952(SB),I;A(G)(I),G;Q$0,G;AA	EQ,F
A F,r0+16(FP)
O(P)
ad:C	Y,F
A F,r0+16(FP)
O(P)
ae:C	H,F;C	M,J
C	m+0(FP),H
af:A	F,68a;C	Y,G;U	ah;ag:K$1,G,G;ah:A	G,80a;K	F,G,M;K$1,M,M;E	M,T;X(J)(T),T;V$9,T,T;Q$23,T;AC	ai;A	T,T;y$31,T,T;C$1,W;AU	T,W,T;C$8388627,d;Aa	d,T;f	ag;ai:A	M,76a;C	H,F;C	M,G;C$93,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37988(SB);A 24a,F;R	F,aj
C	m+0(FP),H
C	32(H),J;K$1,F,M;C	H,F;A	68a,I;C	M,H;C	J,M;A	80a,J;U	ak;aj:
C	m+0(FP),F
A	76a,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	68a,I;K	F,I,H;A	80a,J;K	H,J,H
C	m+0(FP),F
C	32(F),M;K$1,H,H;ak:R	J,am;A	H,72a;A	76a,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;AJ$1,F;w	al;C	H,96a;A	68a,J;K$1,J,G;K$1,F,H;C	I,F;A	76a,I;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
C	m+0(FP),I
C	96a,H;al:A	72a,J;A	80a,T;V	T,J,J;C	I,F;C	H,M;C	J,H;am:E	H,J;X(M)(J),T;Q$91,T;w	ae;Z	Y,(M)(J);U	aa

TEXT ·Fn11077(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;C	·_consts+960(SB),H;X(F)(H),H;Q$1,H;f	a0;C	·_consts+968(SB),H;A(F)(H),H;N	H,a1;a0:C	·_consts+976(SB),H;A	I,(F)(H);C	·_consts+984(SB),I;A	G,(F)(I);a1:
O(P)

TEXT ·Fn11088(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	J,(M)(T);C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11087(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn11101(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$20,G,G;E	G,G;A(I)(G),G;N	G,a0;C$-1,G;U	a2;a0:E	G,G;A(I)(G),G;N	G,a1;C$-1,G;U	a2;a1:K$24,G,G;E	G,G;A(I)(G),G;Q$1,G;C$1,I;t	LS,I,G,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn11106(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;AZ$31,I,a1;K$16,G,J;E	J,J;X(H)(J),J;AW$0,J,a1;E	G,J;A(H)(J),J;K$24,J,J;E	J,J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),H;R	H,a0
O(P)
a0:
O(P)
a1:K$8,G,F;E	F,F;C$3,G;A	G,(H)(F)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn11114(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C$-1,F;U	a3;a0:C	32(F),H;E	G,J;A(H)(J),J;N	J,a1;C$-1,F;U	a3;a1:E	J,J;A(H)(J),H;N	H,a2;C$-1,F;U	a3;a2:n	56(F),(J,M);l	M,H;AB	a6;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a5
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),I;N	I,a4;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)
a5:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a6:L	Tbnd(SB);v$0

TEXT ·Fn11138(SB),$64-36
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
A l3+28(FP),J
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),H;R	H,a0;K$48,H,J;E	J,J;A	Y,(I)(J);K$56,H,H;E	H,H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C	H,48a;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G;C	48a,I;A	Y,(G)(I);a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn11154(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,G,J;E	J,J;A(H)(J),J;N	J,a0;C$-1,F;U	a2;a0:E	J,J;A(H)(J),G;N	G,a1;C$-1,F;U	a2;a1:
C	F,m+0(FP)
C F,8a;S(G,I),16a;L ·gcasmFwdFn11219(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a3;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn11202(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$156,I,H;E	H,H;A	G,(F)(H);K$80,I,G;E	G,G;AL(F)(G),H;AR$16,H,H;AQ	H,(F)(G);K$100,I,G;E	G,G;A(F)(G),I;AR$128,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn11210(SB),$64-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
A l6+32(FP),W
Z(F),q;R	G,a0;C	32(F),j;E	G,c;A(j)(c),c;R	c,a0;E	c,c;A(j)(c),j;n	56(F),(c,k);l	k,j;AB	a3;K	j<<4,c,j;n(j),(j,r);C	Ty5(SB),c;l	c,j;f	a2
C	F,m+0(FP)
C(r),j;C	Y,d;L(j)
C	m+0(FP),j
A	40(j),j;N	j,a1;a0:
O(P)
a1:
O(P)
a2:C	j,F;C	c,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn11226(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;E	G,T;A(M)(T),T;K$32,T,T;E	T,T;A(M)(T),M;R	M,a1;n	56(F),(T,W);Q$0,I;C$2,d;C$1,j;t	NE,d,j,H;l	W,M;AB	a4;K	M<<4,T,M;n(M),(M,r);C	Ty6(SB),T;l	T,M;f	a3
C	F,m+0(FP)
C(r),M;C$14,I;C	Y,J;L(M)
C	m+0(FP),M
A	40(M),M;N	M,a0;AJ$2,F;f	a2;U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C$-2,F;a2:
A F,r0+16(FP)
O(P)
a3:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn1123(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8562609,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn11244(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),H;A	H,68a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	68a,G
A	l1+12(FP),I
C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;N	F,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:
C	m+0(FP),I
C	32(I),H;E	F,J;A(H)(J),H;A	H,64a;C	I,F
A	l2+16(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	64a,G
A	l2+16(FP),I
C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F
A F,r0+24(FP)
O(P)

TEXT ·Fn11371(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$9,G,H;E	H,H;X(I)(H),H;R	H,a0;E	G,H;A(I)(H),J;E	J,J;A(I)(J),M;V$1,M,T;A	T,(I)(J);Q$1,M;f	a0
C	F,m+0(FP)
A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn13802(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn11375(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,I,J;E	J,J;X(H)(J),J;Q$6,J;f	a0;E	I,I;A(H)(I),I;K$16,I,I;E	I,I;E(H)(I),I;K$8,G,J;E	J,J;C$4,M;A	M,(H)(J);E	G,G;C	I,(H)(G);C	Y,F;U	a1;a0:C$-1,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn1142(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q$4,H;w	a1
C	F,m+0(FP)
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13564(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:
A F,r0+24(FP)
O(P)
a1:C	32(F),H;K$8,G,G;E	G,G;E(H)(G),G;K$8,I,J;E	J,J;C$4,M;A	M,(H)(J);E	I,I;C	G,(H)(I);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn11515(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,d;A	d,80(F);V$4,W,W;E	W,W;A	J,(T)(W);C	·_consts+992(SB),W;A(T)(W),T;C	J,M;C	H,J;C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn11512(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn11534(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	H,(M)(W);V$4,T,H;C$2,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11535(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn11538(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	H,(M)(W);V$4,T,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11535(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn11558(SB),$112-32
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
C l2+24(FP),H
C	32(F),J;A	80(F),M;A	M,100a;V$16,M,T;A	T,80(F);V$8,M,M;E	M,M;C$4,W;A	W,(J)(M);E	T,M;C	H,(J)(M);E	G,M;A(J)(M),G;C	T,H;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn13303(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	100a,F;A	F,80(J)
O(P)

TEXT ·Fn11560(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
C	32(F),J;A	80(F),M;A	M,100a;V$16,M,T;A	T,80(F);V$8,M,M;E	M,M;E	G,W;Q$0,H;C$3,d;C$2,j;t	NE,d,j,d;A	d,(J)(M);A(J)(W),G;C	T,H;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn13303(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	100a,F;A	F,80(J)
O(P)

TEXT ·Fn11561(SB),$112-32
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
s l2+24(FP),F0
C	32(F),J;A	80(F),M;A	M,100a;V$16,M,H;A	H,80(F);V$8,M,M;E	M,M;C$5,T;A	T,(J)(M);E	H,M;s	F0,(J)(M);E	G,M;A(J)(M),G;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn13303(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	100a,F;A	F,80(J)
O(P)

TEXT ·Fn11565(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$8,J,J;E	J,J;C$4,T;A	T,(H)(J);E	M,J;C	I,(H)(J);E	G,J;A(H)(J),G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	68a,F;A	F,80(H)
O(P)

TEXT ·Fn11567(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$8,J,J;E	J,J;E	G,T;Q$0,I;C$3,W;C$2,d;t	NE,W,d,W;A	W,(H)(J);A(H)(T),G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	68a,F;A	F,80(H)
O(P)

TEXT ·Fn11568(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$8,J,J;E	J,J;C$265,T;A	T,(H)(J);E	M,J;A	I,(H)(J);E	G,J;A(H)(J),G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	68a,F;A	F,80(H)
O(P)

TEXT ·Fn11569(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
s l1+16(FP),F0
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,I;A	I,80(F);V$8,J,J;E	J,J;C$5,M;A	M,(H)(J);E	I,J;s	F0,(H)(J);E	G,J;A(H)(J),G;C F,8a;S(G,I),16a;L ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	68a,F;A	F,80(H)
O(P)

TEXT ·Fn11593(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A(H)(G),G;E	G,J;X(H)(J),J;Q$1,J;f	a0;K$60,G,G;E	G,G;A(H)(G),G;Q	G,I;f	a0;C$1,F;U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn11623(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);K$8,I,W;E	W,W;A(J)(W),W;V$8,M,M;E	M,M;A	W,(J)(M);E	I,M;C(J)(M),M;E	T,W;C	M,(J)(W);C	T,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn11612(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn11624(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),W;A	80(F),d;A	d,100a;V$16,d,T;A	T,80(F);E	T,j;C	Y,(W)(j);V$8,d,d;E	d,d;C	Y,(W)(d);C$1,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn11611(SB);A 40a,F
C	m+0(FP),W
A	40(W),d;R	d,a0
O(P)
a0:A	100a,F;A	F,80(W)
O(P)

TEXT ·Fn11628(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$8,T,T;E	T,T;C$4,d;A	d,(M)(T);E	W,T;C	J,(M)(T);C	W,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11627(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn11629(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$8,T,T;E	T,T;Q$0,J;C$3,d;C$2,j;t	NE,d,j,d;A	d,(M)(T);C	W,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11627(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn11642(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;R	I,a0;C	·_consts+1000(SB),H;C(F)(H),H;E	I,I;ROR$32,H,H;C	H,(F)(I);a0:C	·_consts+1000(SB),I;A	G,(F)(I);C	·_consts+1008(SB),G;C$1,I;A	I,(F)(G)
O(P)

TEXT ·Fn11659(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	I,(H)(M);y$65535,G,G;V$4,J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11658(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn11722(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	·_consts+608(SB),I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn11416(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;E	F,F;C	F,(G)(I)
O(P)

TEXT ·Fn11723(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;N	J,a0;C	·_consts+1016(SB),J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty7(SB),G;l	G,H;f	a3
A	I,l1+12(FP)
C(r),G;L(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;A	F,F;C	F,(G)(I)
O(P)
a0:C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a2;a1:
O(P)
a2:
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn11823(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;C	·_consts+1024(SB),M;A(H)(M),M;n	56(F),(T,W);A(H)(J),H;l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty0(SB),T;l	T,M;f	a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	J,32a;C(r),I;C	H,G;L(I)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G;C	32a,I;A	F,(G)(I);K$4,F,F;E	F,F;X(G)(F),F;AW$6,F,a0
A	l0+8(FP),F
K$9,F,F;E	F,F;Z	Y,(G)(F);a0:
O(P)
a1:
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn11835(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);E	G,M;C(H)(M),M;V$8,J,T;E	T,T;C	M,(H)(T);V$8,J,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11832(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn1196(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,G,J;E	J,J;X(H)(J),J;Q$8,J;w	a0;C	Y,G;U	a2;a0:K$8,I,J;E	J,J;X(H)(J),J;Q$8,J;w	a1;C	Y,G;U	a2;a1:E	G,G;A(H)(G),G;E	I,I;A(H)(I),I;Q	G,I;AA	EQ,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn11997(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$28,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty8(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),G;L(G)
C	m+0(FP),G
A	40(G),I;R	I,a2
O(P)
a1:C	F,G;a2:A	80(G),F;K$32,F,F;A	F,80(G)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn12004(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$32,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty8(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),G;L(G)
C	m+0(FP),G
A	40(G),I;R	I,a2
O(P)
a1:C	F,G;a2:A	80(G),F;K$32,F,F;A	F,80(G)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn12013(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:N	I,a1;C	Y,G;U	a3;a1:C	32(F),H;K$20,G,J;E	J,J;A(H)(J),J;Q	J,I;Ag	a2;C	Y,G;U	a3;a2:K$28,G,G;E	G,G;A(H)(G),G;AU$2,I,I;K	I<<2,I,I;K	G,I,G;V$20,G,G;E	G,G;A(H)(G),G;K$20,G,G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12019(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$1,M,T;E	T,T;Z	Y,(J)(T);V$1,M,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn12018(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn12032(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),G
C	F,I;C	Y,H
A	l1+12(FP),J
C	m+0(FP),F
C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn12031(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),H;C	·_consts+1032(SB),J;A(H)(J),G;R	G,a1;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11966(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn12033(SB),$48-16
D
C m+0(FP),F
C l0+8(FP),G
C	32(F),H;C	·_consts+1040(SB),J;C	G,(H)(J);l$0,G;Ac	a0
C	F,m+0(FP)
n	120(F),(H,J);C	416(H),H;C$2147483647,M;l	M,G;C$2147483647,M;t	HS,M,G,I;C	F,G;C	J,F;L(H)
C	m+0(FP),H
C	32(H),H;a0:C	·_consts+1048(SB),F;Z	Y,(H)(F)
O(P)

TEXT ·Fn12053(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);V$12,M,M;E	M,M;A	I,(J)(M);E	H,M;A	G,(J)(M);C	Y,G;C$8610604,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn12065(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;E	G,J;s	J,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;s	F0,J;Q$1,J;w	a0;C	Y,G;U	a2;a0:RBITW	G,G;C	32(F),J;BA	G,G;R	G,a3;Q$3,G;AY	a1;E	I,G;A(J)(G),G;K	G,H,G;U	a2;a1:C	Y,G;a2:C	G,F
A F,r0+24(FP)
O(P)
a3:E	I,G;A(J)(G),F
A F,r0+24(FP)
O(P)

TEXT ·Fn12107(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),H;AZ$6,H,a0;E	G,H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn13315(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn1211(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	·_consts+176(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),G
A	l1+12(FP),I
E	I,I;A(G)(I),G;A	G,68a;C F,8a;L ·gcasmFwdFn24442(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;R	I,a2;a1:
O(P)
a2:C	32(G),G;A	68a,I;V$8,I,I;E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn12142(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;E	G,T;C	T,96a;A	I,(M)(T);C	·_consts+1056(SB),T;A(M)(T),G;C	Y,I;C$8698476,H;C	Y,J;C F,8a;A G,16a;C I,24a;S(H,J),32a;L ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(M),G
A	l1+12(FP),I
K$12,I,I;E	I,I;A(G)(I),I
A	l0+8(FP),H
K	I,H,I;K$8,I,I;E	I,I;A	Y,(G)(I);C	96a,I;A(G)(I),F
A F,r0+16(FP)
O(P)

TEXT ·Fn1234(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;E	G,M;A(J)(M),G;C	·_consts+184(SB),M;K	G,M,M;E	M,M;A(J)(M),M;R	M,a0;C$-1,G;U	a1;a0:
C	F,m+0(FP)
K$16,I,M;E	M,M;A(J)(M),H;K$20,I,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1288(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a2;Q$1,F;CSETM	NE,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12347(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;K$8,G,T;E	T,T;X(M)(T),T;Q$6,T;f	a1;K$26,H,T;E	T,T;X(M)(T),M;N	M,a0;C F,8a;L ·gcasmFwdFn12288(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2
O(P)
a0:C	I,G;C$2,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13168(SB);C 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a2;C F,8a;L ·gcasmFwdFn12066(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2
O(P)
a1:C F,8a;L ·gcasmFwdFn12279(SB)
C	m+0(FP),G
A	40(G),G;R	G,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn12375(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;K	G,J,J;E	J,M;C(H)(M),M;K$12,I,T;E	T,T;A(H)(T),T;K	G,T,G;K$8,J,J;E	J,J;A(H)(J),J;K$8,G,T;E	T,T;A	J,(H)(T);E	G,G;C	M,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1240(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),H;K$16,H,J;E	J,J;A(I)(J),J;R	J,a0
A	G,l0+8(FP)
A	H,52a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
A	l0+8(FP),G
A	52a,H;a0:K$40,G,J;E	J,J;X(I)(J),I;AZ$5,I,a1;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
O(P)
a1:C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)
a2:
O(P)

TEXT ·Fn12524(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A	I,(H)(G);K$12,I,G;E	G,G;A(H)(G),G;A	G,36a;C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(G),G
A	l0+8(FP),I
A	36a,H;K	H,I,I;K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
A	l1+12(FP),G
K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12582(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;C	J,48a;A	I,(H)(J);K$4,I,J;E	J,J;A(H)(J),G;K$8,I,J;E	J,J;A(H)(J),I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11496(SB)
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(H),G
A	l1+12(FP),I
K$12,I,I;E	I,I;A(G)(I),I
A	l0+8(FP),H
K	I,H,I;K$8,I,I;E	I,I;C$1,H;A	H,(G)(I);C	48a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12605(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;E	G,W;C	W,80a;A	I,(T)(W);K$4,I,W;E	W,W;A(T)(W),W;K$8,I,d;E	d,d;A(T)(d),T;K	G,W,W;K	G,T,T;C$8,H;C	I,J;C	G,M;C	W,G;C	T,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn12598(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(T),G;C	80a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12626(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;E	G,W;C	W,80a;A	I,(T)(W);K$4,I,W;E	W,W;A(T)(W),W;K$8,I,d;E	d,d;A(T)(d),T;K	G,W,W;K	G,T,T;C$8,H;C	I,J;C	G,M;C	W,G;C	T,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn12619(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(T),G;C	80a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12648(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;E	G,W;C	W,80a;A	I,(T)(W);K$4,I,W;E	W,W;A(T)(W),W;K$8,I,d;E	d,d;A(T)(d),T;K	G,W,W;K	G,T,T;C$8,H;C	I,J;C	G,M;C	W,G;C	T,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn12640(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(T),G;C	80a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12651(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A	I,(H)(J);K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;K$8,M,M;E	M,M;X(H)(M),M;N	M,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C	J,48a;C F,8a;A G,16a;L ·gcasmFwdFn12086(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),H
A	l0+8(FP),G
A	l1+12(FP),I
C	48a,J;a0:K$12,I,I;E	I,I;A(H)(I),I;K	G,I,G;K$8,G,G;E	G,G;C$1,I;A	I,(H)(G);A(H)(J),G;K$28,G,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12705(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;E	G,W;C	W,80a;A	I,(T)(W);K$4,I,W;E	W,W;A(T)(W),W;K$8,I,d;E	d,d;A(T)(d),T;K	G,W,W;K	G,T,T;C$8,H;C	I,J;C	G,M;C	W,G;C	T,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn12700(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(T),G;C	80a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12721(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;E	G,W;C	W,80a;A	I,(T)(W);K$4,I,W;E	W,W;A(T)(W),W;K$8,I,d;E	d,d;A(T)(d),T;K	G,W,W;K	G,T,T;C$8,H;C	I,J;C	G,M;C	W,G;C	T,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn12716(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(T),G;C	80a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12726(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1064(SB),M;X(J)(M),M;N	M,a0
C	F,m+0(FP)
E	G,M;C	M,64a;A	I,(J)(M);C$8791,I;C	G,H;C$28093036,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),M;N	M,a1;C	32(J),G;C	64a,H;A(G)(H),I;a0:K$28,I,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12727(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$44,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn12728(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1064(SB),M;X(J)(M),M;N	M,a0
C	F,m+0(FP)
E	G,M;C	M,64a;A	I,(J)(M);C$8792,I;C	G,H;C$28093036,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),M;N	M,a1;C	32(J),G;C	64a,H;A(G)(H),I;a0:K$28,I,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12729(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$48,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn12730(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1064(SB),M;X(J)(M),M;N	M,a0
C	F,m+0(FP)
E	G,M;C	M,64a;A	I,(J)(M);C$8793,I;C	G,H;C$28093036,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),M;N	M,a1;C	32(J),G;C	64a,H;A(G)(H),I;a0:K$28,I,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn12731(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$52,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn12741(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;C	J,64a;A	I,(H)(J);K$4,I,J;E	J,J;A(H)(J),I;C	Y,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn12035(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(H),G
A	l1+12(FP),I
K$12,I,I;E	I,I;A(G)(I),I
A	l0+8(FP),H
K	I,H,I;E	I,I;A	F,(G)(I);C	64a,I;A(G)(I),G;K$28,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1293(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,48a;A(I)(H),J;R	J,a0
A	G,l0+8(FP)
C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
A	l0+8(FP),G
C	48a,H;a0:K$4,G,J;E	J,J;A(I)(J),G;R	G,a1;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a2;C	32(I),I;C	48a,H;a1:C	Y,(I)(H)
O(P)
a2:
O(P)

TEXT ·Fn13025(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,G,J;E	J,J;A(H)(J),J;K$27,J,M;E	M,M;X(H)(M),M;AW$2,M,a0
C	F,m+0(FP)
E	G,M;C	M,64a;A	I,(H)(M);C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn12110(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G;C	64a,H;A(G)(H),I;a0:K$28,I,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13026(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C$28089216,G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13345(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(H),G
A	l1+12(FP),I
K$12,I,H;E	H,H;A(G)(H),H
A	l0+8(FP),J
K	H,J,H;K$8,H,J;E	J,J;C$775,M;A	M,(G)(J);E	H,H;A	F,(G)(H);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13049(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;K	G,J,J;E	J,J;A(H)(J),J;K$24,J,J;E	J,J;E(H)(J),J;K$12,I,M;E	M,M;A(H)(M),M;K	G,M,G;K$8,G,M;E	M,M;C$4,T;A	T,(H)(M);E	G,G;C	J,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13072(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$3,I;C$2,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13075(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$3,I;C$2,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13078(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13081(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13084(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$2,I;C$3,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13085(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$2,I;C$3,J;t	EQ,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13086(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	NE,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13087(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	NE,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13098(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$3,I;C$2,J;t	GT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13101(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$3,I;C$2,J;t	GT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13104(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$3,I;C$2,J;t	GT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13107(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	MI,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13110(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	MI,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13113(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	MI,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13116(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$2,I;C$3,J;t	LT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13119(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$2,I;C$3,J;t	LT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13122(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;C(H)(M),M;K$8,I,T;E	T,T;A(H)(T),T;K	G,T,T;E	T,T;C(H)(T),T;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;l	M,T;C$2,I;C$3,J;t	LT,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13125(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	LS,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13128(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	LS,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn1313(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;N	G,a0;C	Y,M;U	a2;a0:E	G,M;A(J)(M),M;N	M,a1;C	Y,M;U	a2;a1:E	M,M;A(J)(M),M;a2:
C	F,m+0(FP)
N	M,a3;C$11,G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn1428(SB)
C	m+0(FP),H
A	40(H),H;N	H,a4;C$-1,F
A F,r0+16(FP)
O(P)
a3:E	I,T;A(J)(T),T;K$16,T,W;E	W,W;A(J)(W),H;K$20,T,I;C	M,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15428(SB)
C	m+0(FP),J
A	40(J),J;R	J,a5;a4:C	Y,F
A F,r0+16(FP)
O(P)
a5:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13131(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,I,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F0;K$8,I,M;E	M,M;A(H)(M),M;K	G,M,M;E	M,M;s(H)(M),F1;K	G,J,G;K$8,G,G;E	G,G;K$28,I,F;AP	F1,F0;C$3,I;C$2,J;t	LS,I,J,I;A	I,(H)(G)
A F,r0+16(FP)
O(P)

TEXT ·Fn13146(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;E	J,J;C(H)(J),J;K$12,I,M;E	M,M;A(H)(M),M;K	M,G,G;K$8,G,M;E	M,M;C$4,T;A	T,(H)(M);E	G,G;C	J,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13147(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;K	G,J,J;E	J,J;C(H)(J),J;K$12,I,M;E	M,M;A(H)(M),M;K	G,M,G;K$8,G,M;E	M,M;C$4,T;A	T,(H)(M);E	G,G;C	J,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13148(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;E	J,J;s(H)(J),F0;K$12,I,J;E	J,J;A(H)(J),J;K	J,G,G;K$8,G,J;E	J,J;C$5,M;A	M,(H)(J);E	G,G;s	F0,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13149(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;K	G,J,J;E	J,J;s(H)(J),F0;K$12,I,J;E	J,J;A(H)(J),J;K	G,J,G;K$8,G,J;E	J,J;C$5,M;A	M,(H)(J);E	G,G;s	F0,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13150(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;E	J,M;C(H)(M),M;K$12,I,T;E	T,T;A(H)(T),T;K	T,G,G;K$8,J,J;E	J,J;A(H)(J),J;K$8,G,T;E	T,T;A	J,(H)(T);E	G,G;C	M,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13159(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;A(H)(J),J;E	J,M;C(H)(M),M;K$4,G,G;E	G,G;A(H)(G),G;K$12,I,T;E	T,T;A(H)(T),T;K	T,G,G;K$8,J,J;E	J,J;A(H)(J),J;K$8,G,T;E	T,T;A	J,(H)(T);E	G,G;C	M,(H)(G);K$28,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13165(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$150,G;w	a0;C	32(F),F;C	·_consts+1072(SB),H;K	G<<2,H,H;E	H,H;A	I,(F)(H);C	·_consts+1080(SB),H;K	H,G,H;E	H,H;Q$0,I;C$-106,I;t	NE,I,G,G;Z	G,(F)(H);a0:
O(P)

TEXT ·Fn13174(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;C$28093036,I;U	a1;a0:
C	m+0(FP),F
C	32(F),H
A	l0+8(FP),G
A	68a,I;a1:E	I,J;A(H)(J),J;R	J,a2;A	J,68a;K$8,J,J;E	J,J;A(H)(J),H;C	G,I;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;N	F,a0;A	68a,G;K$8,G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13201(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$16,M,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;A	M,(J)(T);C	Y,G;C$9040018,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13212(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),I;N	I,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,64a;C$4096,G;C F,8a;A G,16a;L ·gcasmFwdFn11454(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G;K$4,F,H;E	H,H;A	Y,(G)(H);E	F,H
A	l0+8(FP),J
A	J,(G)(H);C	64a,H;A	F,(G)(H);C	F,I;a0:C	I,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13239(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;L ·gcasmFwdFn11448(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,76a;C	32(G),J;C	J,80a;C	Y,I;C$208,H;C	F,J;C	G,F;C	J,G;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);A	76a,G;K$140,G,J;E	J,J;C	80a,M;A	Y,(M)(J);K$128,G,J;E	J,J;A	Y,(M)(J);K$112,G,J;E	J,J;C$-1,T;C	T,(M)(J)
C	m+0(FP),F
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	76a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1334(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;N	G,a0;C	Y,J;U	a2;a0:E	G,J;A(H)(J),J;N	J,a1;C	Y,J;U	a2;a1:E	J,J;A(H)(J),J;a2:N	J,a4
C	F,m+0(FP)
C$11,G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn1428(SB)
C	m+0(FP),H
A	40(H),H;R	H,a3;C	Y,F
A F,r0+16(FP)
O(P)
a3:C$-1,F
A F,r0+16(FP)
O(P)
a4:K$40,J,G;E	G,G;A(H)(G),G;K$8,I,I;E	I,I;Q$0,G;C$3,G;C$2,J;t	GT,G,J,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13413(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1088(SB),M;A(J)(M),J;C	I,H;C	G,I;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,a0
C	m+0(FP),G
C	32(G),G;E	F,I;A(G)(I),I;K$20,I,I;E	I,I;A(G)(I),G;U	a1;a0:C	Y,G;a1:K$20,G,I;Q$0,G;t	NE,I,Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13416(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;C	·_consts+1088(SB),M;K$8,G,T;E	T,T;A(J)(M),M;C(J)(T),W;CBNZ	W,a0;A	M,76a;C	T,96a;C F,8a;A G,16a;L ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),J;C	96a,I;C(J)(I),W
A	l0+8(FP),G
A	76a,M;a0:K$16,M,T;E	T,T;A(J)(T),T;K$12,M,M;E	M,M;A(J)(M),M;AR	W,M,M;K	M<<2,T,M;E	M,M;A(J)(M),M;AJ$1,M;w	a1;K	T,M,M;K$24,M,d;E	d,d;A(J)(d),d;Q	d,G;w	a4;A	T,80a;C	W,88a;U	a5;a1:C	Y,F;a2:N	F,a3;C	Y,F
A F,r0+16(FP)
O(P)
a3:E	F,G;A(J)(G),G;K$20,G,G;E	G,G;A(J)(G),G;C	·_consts+1096(SB),I;A(J)(I),I;Q$0,G;t	NE,G,I,F
A F,r0+16(FP)
O(P)
a4:C	M,F;U	a2;a5:K$16,M,j;E	j,j;C(J)(j),j;l	j,W;f	a6;R	d,a6;K$16,d,j;E	j,j;A(J)(j),H;K$16,G,j;E	j,j;A(J)(j),j;Q	H,j;f	a6;A	M,84a;K$20,d,J;K$20,G,I;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),M;R	F,a8;C	J,F
A	l0+8(FP),G
A	80a,T;C	88a,W;C	M,J;A	84a,M;a6:K$12,M,M;E	M,M;A(J)(M),M;AJ$1,M;w	a7;K	T,M,M;K$24,M,d;E	d,d;A(J)(d),d;Q	d,G;f	a5;U	a4;a7:C	Y,F;U	a2;a8:C	M,J;A	84a,M;U	a4

TEXT ·Fn13462(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$64,G,H;E	H,H;A(J)(H),H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn13491(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$15,G,H;E	H,H;X(I)(H),H;AW$6,H,a2;K$8,G,G;E	G,G;E(I)(G),G;C	·_consts+1104(SB),H;X(I)(H),H;C	G,J;AZ$2,H,a0;n	·_consts+1112(SB),(H,M);A(I)(H),H;A(I)(M),M;AR	G,M,G;K	G<<2,H,G;E	G,G;A(I)(G),G;AJ$1,G;f	a5;C	Y,G;U	a4;a0:C	·_consts+1128(SB),H;E(I)(H),H;l	J,H;Ag	a1;C	·_consts+1112(SB),H;A(I)(H),H;K	G<<4,H,G;K$8,G,H;E	H,H;X(I)(H),H;N	H,a4;a1:C	Y,F;U	a3;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:E	F,H;A(I)(H),H;E	H,H;A(I)(H),G;U	a2;a4:C	G,F;U	a3;a5:K	H,G,G;K$16,G,M;E	M,M;C(I)(M),M;l	M,J;f	a6;K$24,G,M;E	M,M;A(I)(M),M;R	M,a7;a6:K$12,G,G;E	G,G;A(I)(G),G;AJ$1,G;f	a5;C	Y,G;U	a4;a7:C	G,F;U	a3

TEXT ·Fn13499(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;A(H)(J),M;V$1,M,T;A	T,(H)(J);Q$1,M;f	a0
C	F,m+0(FP)
K$8,G,J;E	J,J;C(H)(J),I;C$28089512,G;C F,8a;A G,16a;C I,24a;L ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),H
A	40(H),H;N	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn13510(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;E	G,M;A(J)(M),M;K$12,M,T;E	T,T;A(J)(T),T;E	I,W;A(J)(W),J;Q	T,J;w	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
K$16,M,H;C$28089568,G;C$9885,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13319(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;C$1,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13527(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;K$24,G,I;a0:C	32(F),G;E	I,I;A(G)(I),H;N	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:E	H,H;A(G)(H),H;A	H,(G)(I);K$8,H,G;Q$0,H;t	NE,G,Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13540(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$12,G,H;E	H,H;A(I)(H),H;C$1073741824,J;Q	J,H;AB	a1;K$24,G,H;E	H,H;A(I)(H),I;N	I,a0;C F,8a;A G,16a;L ·gcasmFwdFn13538(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a2;C	F,I;a0:C	I,F
A F,r0+16(FP)
O(P)
a1:C F,8a;A G,16a;L ·gcasmFwdFn13497(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn13565(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$4,G,M;E	M,M;A(J)(M),M;E	H,T;A	M,(J)(T);C	Y,G;C$8422468,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13617(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$56,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn13622(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$60,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn13632(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$40,G,H;E	H,H;A(J)(H),H;R	H,a1;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a3
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn13643(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;C	H,48a;X(I)(H),J;Q$5,J;f	a0;E	G,J;s(I)(J),F0;AP	F0,F0;w	a0
A	G,l0+8(FP)
C$1,G;C F,8a;A G,16a;L ·Fn13644(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),F;C	48a,G;C$1,I;A	I,(F)(G)
O(P)

TEXT ·Fn13644(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);C	·_consts+1136(SB),M;K	G<<2,M,M;E	M,M;A(J)(M),M;E	H,T;A	M,(J)(T);C$2,G;C$8614774,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13870(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13648(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn13649(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;R	F,a2;A	F,68a;C	I,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(I),G
A	l0+8(FP),I
E	I,H;A	68a,J;A	J,(G)(H);K$4,J,H;E	H,H;A(G)(H),H;y$64,H,H;K$8,I,I;E	I,I;Q$0,H;C$6,H;C$262,M;t	NE,H,M,H;A	H,(G)(I);C	J,F;a2:Q$0,F;AA	NE,F
A F,r0+16(FP)
O(P)

TEXT ·Fn13652(SB),$80-16
D
C m+0(FP),F
s l0+8(FP),F0
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);V$8,M,M;E	M,M;s	F0,(J)(M);E	H,M;C$-1,T;A	T,(J)(M);C$8192,G;C$8745268,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13870(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13653(SB),$80-16
D
C m+0(FP),F
s l0+8(FP),F0
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);V$8,M,M;E	M,M;s	F0,(J)(M);E	H,M;C$-1,T;A	T,(J)(M);C$2,G;C$9049688,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13870(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13679(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;Q	G,H;w	a1;Q	I,J;t	HI,I,J,M;R	M,a0;C	32(F),T;U	a5;a0:C	Y,F;U	a2;a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:N	F,a3;AA	HI,G;AA	LO,I;V	G,I,F;a3:
A F,r0+24(FP)
O(P)
a4:V$1,M,M;K$1,G,G;K$1,H,H;a5:E	G,W;X(T)(W),W;E	H,d;X(T)(d),d;Q	W,d;f	a6;Q$1,M;f	a4;Q	I,J;C	Y,F;U	a2;a6:V	d,W,F;Q	I,J;U	a2

TEXT ·Fn13703(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),d;K$20,G,j;E	j,j;Z(d)(j),j;Q$57,j;Ac	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
K$16,G,j;E	j,j;A(d)(j),d;K$20,G,G;C	H,J;C	Y,M;C	Y,T;C	Y,W;C	I,H;C	d,I;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;A W,40a;L ·gcasmFwdFn13637(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;N	d,a2;a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn13710(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	I,a0;C	32(F),F;C	G,H;U	a1;a0:
O(P)
a1:E	G,J;X(F)(J),M;C	·_consts+1144(SB),T;K	T,M,M;E	M,M;X(F)(M),M;Z	M,(F)(J);K$1,G,G;K	H,I,J;Q	J,G;AM	a1;U	a0

TEXT ·Fn13747(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;A	80(F),M;V$16,M,T;A	T,80(F);V$4,M,T;E	T,T;A	H,(J)(T);C	·_consts+1152(SB),T;A(J)(T),J;n	56(F),(T,W);l	W,J;AB	a2;K	J<<4,T,J;n(J),(J,r);C	Ty9(SB),T;l	T,J;f	a1
C	F,m+0(FP)
A	M,36a;C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	36a,F;A	F,80(J)
O(P)
a1:C	J,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a2:L	Tbnd(SB);v$0

TEXT ·Fn13805(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$9,G,H;E	H,H;X(I)(H),H;R	H,a0;E	G,H;A(I)(H),G;E	G,H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a0;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);a0:
O(P)

TEXT ·Fn13833(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$32,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn13844(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$48,G,H;E	H,H;A(I)(H),H;C	·_consts+1160(SB),J;A(I)(J),J;K$80,G,G;E	G,G;A(I)(G),G;V$36,H,M;E	M,M;AU$2,G,G;K	G<<1,G,G;K	J,G,G;K$4,G,G;E	G,G;V$48,H,J;E	J,J;A(I)(M),M;A(I)(G),G;A(I)(J),J;AZ$2,J,a0;Q	M,G;AB	a5;V$40,H,T;E	T,T;A(I)(T),T;K	G<<5,T,T;K$8,T,T;U	a9;a0:Q	M,G;AB	a1;V$40,H,T;E	T,T;A(I)(T),T;K	G<<4,T,T;K$8,T,T;U	a4;a1:C$3,F;a2:Q$3,F;CSETM	EQ,F
A F,r0+16(FP)
O(P)
a3:K$16,T,T;a4:E	T,W;X(I)(W),W;N	W,a5;K$1,G,G;Q	G,M;f	a3;C$3,F;U	a2;a5:Q	M,G;C$3,M;C$2,T;t	HS,M,T,M;AW$2,J,a6;C	M,F;U	a2;a6:AM	a7;C	M,F;U	a2;a7:V$40,H,H;E	H,H;A(I)(H),H;K	G<<5,H,G;K$24,G,G;E	G,G;A(I)(G),G;Q$0,G;C$1,G;t	NE,G,T,F;U	a2;a8:K$32,T,T;a9:E	T,W;X(I)(W),W;N	W,a5;K$1,G,G;Q	G,M;f	a8;C$3,F;U	a2

TEXT ·Fn13892(SB),$16-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),G;K$20,I,I;U	a1;a0:C	H,I;a1:K$1,I,H;E	I,J;Z(G)(J),J;y$255,J,M;Q$32,M;f	a2;C	H,I;U	a1;a2:V$14,J,T;AJ$6,T;AC	a0;Q$43,M;f	a3;C$1,F;U	a4;a3:Q$45,M;f	a5;C	Y,F;a4:E	H,M;Z(G)(M),J;U	a6;a5:C	I,H;C$1,F;a6:V$48,J,I;Q$9,I;AC	a7;K$1,H,H;C	Y,J;U	ac;a7:C	Y,I;a8:C	Y,H;V	I,H,H;Q$0,F;t	NE,H,I,I;C$1000000,H;l	H,I;AC	a9;C	·_consts+1168(SB),H;C	I,(G)(H);C	Y,F;U	aa;a9:C$-1,F;aa:
A F,r0+32(FP)
O(P)
ab:K$1,H,H;C	I,J;C	M,I;ac:K	J,J,J;K	J<<2,J,J;E	H,M;Z(G)(M),M;V$48,M,M;E	I,I;V	I,J,I;Q$10,M;AM	ab;U	a8

TEXT ·Fn13902(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,I;A	I,80(F);E	G,J;A(H)(J),J;E	I,M;A	J,(H)(M);C$9742251,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn10895(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:A	68a,F;A	F,80(H)
O(P)

TEXT ·Fn13904(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;K$20,G,J;K$16,G,G;E	G,G;E	I,I;A(H)(I),I;E	I,I;A(H)(I),I;K$20,I,M;K$16,I,I;E	I,I;A(H)(G),G;A(H)(I),I;Q	J,M;w	a0;Q	G,I;t	HI,G,I,T;R	T,a2;U	a4;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:AA	HI,G;AA	LO,I;V	G,I,F;U	a1;a3:V$1,T,T;K$1,J,J;K$1,M,M;a4:E	J,W;X(H)(W),W;C	·_consts+1176(SB),d;K	W,d,W;E	W,W;X(H)(W),W;E	M,j;X(H)(j),j;K	d,j,d;E	d,d;X(H)(d),d;Q	W,d;f	a5;Q$1,T;f	a3;Q	G,I;U	a2;a5:V	d,W,F;U	a1

TEXT ·Fn13906(SB),$64-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+1184(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37926(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+1192(SB),H;A(I)(H),G;R	G,a0;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I;C	·_consts+1192(SB),H;A	Y,(I)(H);a0:C	Y,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn13910(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);E	H,M;A	G,(J)(M);C	·_consts+1200(SB),M;A(J)(M),G;C$9742251,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37939(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13912(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	·_consts+1208(SB),I;A(H)(I),I;K$168,I,G;C F,8a;A G,16a;L ·gcasmFwdFn13279(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn13913(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),J
A	l1+12(FP),H
K$8,H,M;E	M,M;C$775,T;A	T,(J)(M);E	H,M;A	F,(J)(M);C	G,F;C$28087216,G;C$10021,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn13917(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
C	32(F),I;K$4,G,G;E	G,G;A(I)(G),G;AZ$31,G,a1;C	·_consts+1216(SB),G;X(I)(G),G;N	G,a0;C F,8a;L ·gcasmFwdFn11074(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),F;C	·_consts+1216(SB),G;C$1,I;Z	I,(F)(G);a0:
O(P)
a1:C F,8a;L ·gcasmFwdFn10920(SB)
C	m+0(FP),G
A	40(G),G;R	G,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn13922(SB),$80-12
D
C m+0(FP),F
C	32(F),J;C	·_consts+1208(SB),M;A(J)(M),J;K$112,J,G;C$8957663,I;C$6,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,a0
C	m+0(FP),G
C	32(G),G;E	F,I;A(G)(I),G;K$20,G,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+8(FP)
O(P)

TEXT ·Fn13940(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;K$4,G,H;E	H,H;X(I)(H),H;AZ$6,H,a0;E	G,H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a0;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);a0:
O(P)

TEXT ·Fn13953(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,M;E	M,M;A	I,(J)(M);C	·_consts+1200(SB),M;A(J)(M),J;C	I,H;C	G,I;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn13971(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),J
A	l1+12(FP),H
K$8,H,M;E	M,M;C$775,T;A	T,(J)(M);E	H,M;A	F,(J)(M);C	G,F;C$28087216,G;C$10057,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn14093(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,J;C	Y,I;C	G,H;C$4,G;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn14090(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(M),G;C	·_consts+160(SB),I;A	F,(G)(I);A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(M)
A F,r0+16(FP)
O(P)

TEXT ·Fn14112(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),G
n	120(G),(I,H);C	48(I),I;C$1,J
A	l1+12(FP),M
A	l2+16(FP),T
C$65536,W;C	F,d;C	H,F;C	I,j
A	l0+8(FP),I
C	d,H;L(j);AZ$31,F,a0
A F,r0+24(FP)
O(P)
a0:
C	m+0(FP),G
C	32(G),G;C	·_consts+1224(SB),I;C	Y,H;V	F,H,H;A	H,(G)(I);C$-1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn14134(SB),$64-36
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
n	120(F),(M,T);C	440(M),M;AR	I->63,I,W;C	G,I;C	H,J;C	F,G;C	W,H;C	T,F;L(M);AZ$31,F,a0
A F,r0+32(FP)
O(P)
a0:
C	m+0(FP),G
C	32(G),G;C	·_consts+160(SB),I;C	Y,H;V	F,H,H;A	H,(G)(I);C$-1,F
A F,r0+32(FP)
O(P)

TEXT ·Fn1420(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;E	I,H;A(F)(H),J;K$4,I,M;E	M,M;A(F)(M),M;Q	J,M;AY	a1;K$8,I,I;E	I,I;A(F)(I),H;N	H,a0;A	G,(F)(I);a0:
O(P)
a1:K$1,J,G;A	G,(F)(H)
O(P)

TEXT ·Fn14375(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$60,G,J;E	J,J;A	I,(F)(J);K$52,G,J;E	J,J;A	I,(F)(J);K$44,G,J;E	J,J;C$10120,M;A	M,(F)(J);K$56,G,J;E	J,J;K	H,I,I;A	I,(F)(J);K$48,G,I;E	I,I;A	G,(F)(I)
O(P)

TEXT ·Fn14430(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$16,G,H;E	H,H;A(I)(H),J;K$8,G,M;E	M,M;A(I)(M),M;Q	J,M;Ag	a0;K$1,J,M;A	M,(I)(H);K$4,G,G;E	G,G;A(I)(G),G;K	J,G,G;E	G,G;X(I)(G),G;U	a1;a0:C$-1,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14435(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$12,G,J;E	J,J;A	H,(F)(J);K$4,G,J;E	J,J;A	I,(F)(J);K$16,G,I;E	I,I;A	Y,(F)(I);K$8,G,I;E	I,I;A	H,(F)(I);E	G,G;A(F)(G),I;N	I,a0;C$27832196,I;A	I,(F)(G);a0:
O(P)

TEXT ·Fn14448(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;X(I)(H),H;R	H,a0;C	G,F;U	a1;a0:C	G,F
A F,r0+16(FP)
O(P)
a1:Z	H,H;Q$127,H;AC	a2;C	·_consts+1232(SB),J;K	H<<2,J,J;E	J,J;A(I)(J),J;y$64,J,J;K$32,H,M;Q$0,J;t	EQ,H,M,H;a2:E	G,J;Z	H,(I)(J);K$1,G,G;E	G,H;X(I)(H),H;N	H,a1;C	F,G;U	a0

TEXT ·Fn14472(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;V$1,G,G;Q$12,G;Ag	a0;C	Y,G;U	a2;a0:A	G,I;y$31,I,I;C$8175,H;Ak	I,H,I;AZ$0,I,a1;C	Y,G;U	a2;a1:C	32(F),I;C	·_consts+1240(SB),H;K	G<<2,H,G;E	G,G;A(I)(G),G;K$4,G,G;E	G,G;A(I)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14578(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$20,I,M;E	M,M;A(J)(M),M;R	M,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
U	a2;a0:
O(P)
a1:C	32(F),J
A	l0+8(FP),G
A	l1+12(FP),I
A	68a,M;a2:E	M,T;A(J)(T),J;A	J,68a;C	M,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn14639(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;A	68a,G;N	G,a1;U	a0;a3:
O(P)

TEXT ·Fn14585(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a2;a0:C	32(F),I;K$28,G,G;E	G,G;A(I)(G),G;N	G,a1;C	Y,G;U	a2;a1:E	G,G;A(I)(G),G;V$40,G,I;V$39,G,G;Q$6,I;t	LO,G,Y,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14612(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,M;A	M,80(F);E	M,W;A	I,(T)(W);C	Y,I;C	Y,H;C$633,J;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn14607(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn14613(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,M;A	M,80(F);V$12,W,W;E	W,W;A	J,(T)(W);E	M,W;A	H,(T)(W);C	Y,H;C	I,J;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn14607(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn14614(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,M;A	M,80(F);V$12,W,W;E	W,W;A	Y,(T)(W);E	M,W;A	I,(T)(W);C	Y,I;C	Y,H;C$571,J;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn14607(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn14616(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,M;A	M,80(F);E	M,W;A	I,(T)(W);C	Y,I;C	Y,H;C$636,J;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn14607(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn14635(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:C	32(F),I;K$28,G,G;E	G,G;A(I)(G),G;N	G,a1;C	Y,G;U	a3;a1:E	G,G;A(I)(G),G;V$1,G,H;Q$63,H;Ag	a2;C	Y,G;U	a3;a2:C	·_consts+1248(SB),H;K	G,H,G;V$1,G,G;E	G,G;X(I)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14726(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$12,G,G;E	G,G;A(I)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$44,G,H;E	H,H;A(I)(H),H;Q$1,H;w	a2;K$8,G,G;E	G,G;A(I)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14728(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$12,G,G;E	G,G;A(I)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$44,G,H;E	H,H;A(I)(H),H;Q$13,H;w	a2;K$8,G,G;E	G,G;A(I)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn14743(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$20,G,H;E	H,H;A(F)(H),H;N	H,a0;K$20,G,G;E	G,G;A	I,(F)(G)
O(P)
a0:E	H,G;A(F)(G),H;N	H,a0;A	I,(F)(G)
O(P)

TEXT ·Fn14778(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),d;A	80(F),j;A	j,100a;V$16,j,c;A	c,80(F);V$4,j,j;E	j,j;A	J,(d)(j);C	Y,M;C	H,T;C	J,W;C	I,H;C	Y,J;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;A W,40a;L ·gcasmFwdFn14779(SB);A 48a,F
C	m+0(FP),d
A	40(d),j;R	j,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	100a,G;A	G,80(d)
A F,r0+24(FP)
O(P)

TEXT ·Fn15085(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a0;R	I,a0;C	32(F),F;E	G,H;A(F)(H),H;K$16,I,J;E	J,J;A	H,(F)(J);K$12,I,J;E	J,J;A	H,(F)(J);K$8,G,G;E	G,G;A(F)(G),G;K$20,I,I;E	I,I;K	G,H,G;A	G,(F)(I);a0:
O(P)

TEXT ·Fn15166(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1256(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn15182(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,I,J;E	J,J;E	I,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),I;l	d,T;AB	a3;K	T<<4,W,J;n(J),(J,r);C	Ty9(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn15258(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),F;K$212,G,I;E	I,I;C$2,H;A	H,(F)(I);K$84,G,I;E	I,I;A(F)(I),H;N	H,a0;K$388,G,H;E	H,H;C$111,J;A	J,(F)(H);A	J,(F)(I);K$12,G,G;E	G,G;A	Y,(F)(G);a0:
O(P)

TEXT ·Fn15311(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+1264(SB),H;A(I)(H),F;A	G,(I)(H);N	G,a0;C	·_consts+1272(SB),G;C$1,H;A	H,(I)(G);a0:
A F,r0+16(FP)
O(P)

TEXT ·Fn15418(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$12,G,G;E	G,G;A(I)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$4,G,H;E	H,H;A(I)(H),H;Q$1,H;w	a2;K$24,G,G;E	G,G;A(I)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn15426(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15425(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G;A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn15433(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G;A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn15434(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15414(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G;A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn15468(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15467(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G;A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn15509(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a0;R	I,a0;C	32(F),J;K$48,I,M;E	M,M;A(J)(M),M;R	M,a0;K$64,G,T;E	T,T;A(J)(T),G;R	G,a0
C	F,m+0(FP)
K$4,M,M;E	M,M;A(J)(M),I;C$10361,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn15185(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn15554(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,J;C	Y,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn15552(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(M),G;A	68a,I;V$4,I,H;E	H,H;A(G)(H),F;A	I,80(M)
A F,r0+16(FP)
O(P)

TEXT ·Fn15561(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn15549(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;N	F,a1;C	Y,F;U	a2;a1:C	32(I),G;K$8,F,I;E	I,I
A	l1+12(FP),H
A	H,(G)(I);K$4,F,I;E	I,I
A	l0+8(FP),H
A	H,(G)(I);E	F,I
A	l2+16(FP),H
A	H,(G)(I);a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn15564(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1256(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I);C	Y,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn15567(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn15547(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;N	F,a1;C	Y,F;U	a2;a1:C	32(I),G;K$8,F,I;E	I,I
A	l1+12(FP),H
A	H,(G)(I);K$4,F,I;E	I,I
A	l0+8(FP),H
A	H,(G)(I);E	F,I
A	l2+16(FP),H
A	H,(G)(I);a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn15607(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q	G,I;w	a3;R	G,a2;R	I,a1;C	32(F),H;K$12,G,G;E	G,G;A(H)(G),G;K$12,I,I;E	I,I;A(H)(I),I;Q	G,I;w	a4;R	G,a0;N	I,a7;C$1,F;U	a5;a0:C$-1,F;U	a5;a1:C$1,F
A F,r0+16(FP)
O(P)
a2:C$-1,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:C	Y,F;a5:
A F,r0+16(FP)
O(P)
a6:K$1,G,G;K$1,I,I;a7:E	G,J;X(H)(J),J;E	I,M;X(H)(M),M;V	M,J,J;N	J,a8;N	M,a6;U	a4;a8:C	J,F;U	a5

TEXT ·Fn1574(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,H;C$9844351,J;t	NE,H,J,H;A	H,100a;Q$0,I;t	NE,I,J,G;A	G,96a;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	F,92a
C	m+0(FP),F
A	100a,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),G
A	96a,I;A	92a,H;A	100a,J;C	F,M
C	m+0(FP),F
C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn1575(SB);A 40a,F
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:
A F,r0+24(FP)
O(P)

TEXT ·Fn16059(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;L ·gcasmFwdFn16049(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a4
A	l0+8(FP),I
R	I,a3;AZ$31,F,a2;C	32(G),W;C	·_consts+1280(SB),d;A	80(G),j;V$16,j,c;A(W)(d),d;A	c,80(G);R	d,a1;K$4,d,c;E	c,c;A(W)(c),c;R	c,a0;K$16,d,c;E	c,c;A(W)(c),c;E	I,k;X(W)(k),k;C$15104,g;AS	c,g,g;AT$17,c,c;R	k,a7;K$1,I,z;U	ae;a0:C	Y,F;U	a6;a1:C	Y,F;U	a6;a2:C	Y,F;U	a5;a3:C	Y,F;U	a5;a4:C	Y,F
A F,r0+16(FP)
O(P)
a5:
A F,r0+16(FP)
O(P)
a6:A	j,80(G);U	a5;a7:K	g<<3,g,k;K	c,k,c;AT$25,c,c;K	c<<2,c,c
A	l1+12(FP),F
R	F,a8;E	F,g;X(W)(g),g;R	g,a8;K$1,F,z;U	ac;a8:A	j,92a;K	k<<3,k,W;K	c,W,c;V$4,j,T;V$4,j,j;E	j,j;C	j,96a;AT$25,c,j;K	j<<2,j,j;AS	j,W,W;AT$18,j,c;K	W,c,W;AS	j,W,j;AT$6,W,c;K	j,c,j;AS	W,j,W;AT$27,j,c;K	W,c,W;AS	j,W,j;AT$8,W,W;K	j,W,M;C	F,H;C	Y,J;C	G,F;C	d,G;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn15170(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;C	96a,j;A(d)(j),j;N	j,a9;C	Y,G;U	aa;a9:K$16,F,G;E	G,G;A(d)(G),G;aa:A	92a,j;C	G,F;C	W,G;U	a6;ab:K$1,z,z;ac:y$255,g,g;K	k,g,k;K	k<<3,k,k;K	c,k,c;E	z,g;X(W)(g),g;AT$25,c,c;K	c<<2,c,c;N	g,ab;U	a8;ad:K$1,z,z;C	k,F;C	g,k;C	F,g;ae:y$255,k,k;K	g,k,k;K	k<<3,k,k;K	c,k,c;E	z,g;X(W)(g),g;AT$25,c,c;K	c<<2,c,c;N	g,ad;C	k,g;U	a7

TEXT ·Fn16083(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q	G,I;w	a3;R	G,a2;R	I,a1;C	32(F),H;E	G,G;A(H)(G),G;E	I,I;A(H)(I),I;Q	G,I;w	a4;R	G,a0;N	I,a7;C$1,F;U	a5;a0:C$-1,F;U	a5;a1:C$1,F
A F,r0+16(FP)
O(P)
a2:C$-1,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:C	Y,F;a5:
A F,r0+16(FP)
O(P)
a6:K$1,G,G;K$1,I,I;a7:E	G,J;X(H)(J),J;E	I,M;X(H)(M),M;V	M,J,J;N	J,a8;N	M,a6;U	a4;a8:C	J,F;U	a5

TEXT ·Fn161(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;C	·_consts(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;a0:C	·_consts+8(SB),G;A	Y,(I)(G);C	·_consts(SB),G;C	Y,(I)(G);C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16117(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),T;K$44,G,W;E	W,W;C$8589934593,d;C	d,(T)(W);K$40,G,W;E	W,W;A(T)(W),d;K$1,d,d;A	d,(T)(W);K$76,G,W;E	W,W;A(T)(W),W;K$80,G,d;E	d,d;A(T)(d),H;C	W,G;C	Y,I;C$11,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn15147(SB)
C	m+0(FP),T
A	40(T),T;R	T,a0
O(P)
a0:
O(P)

TEXT ·Fn16244(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;A	80(F),T;A	T,76a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;C	W,80a;A	Y,(M)(W);V$4,T,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16245(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(M),G;C	80a,I;A(G)(I),F;A	76a,G;A	G,80(M)
A F,r0+16(FP)
O(P)

TEXT ·Fn16304(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C$16,G;C$9131120,I;C$20,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$12,F,I;E	I,I;A	Y,(G)(I);K$8,F,I;E	I,I
A	l1+12(FP),H
A	H,(G)(I)
A	l0+8(FP),I
E	I,I;C(G)(I),I;E	F,H;C	I,(G)(H);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16312(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;R	G,a0;C	Y,F;U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$1,F,F;K$12,G,G;E	G,G;A(I)(G),G;N	G,a1
A F,r0+16(FP)
O(P)

TEXT ·Fn16320(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$257,H;w	a3
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,J;C	I,G;C	J,I;C$1,H;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;N	M,a0;R	F,a2;C	J,F
A	l1+12(FP),G
C$3,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18859(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:Q$0,F;AA	NE,F
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn16328(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:C	32(F),J;E	G,M;A(J)(M),M;R	M,a1;C	Y,F;U	a2;a1:
C	F,m+0(FP)
K$2692,G,M;E	M,M;A(J)(M),G;C$9134262,I;C$3947,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18840(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a3;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16339(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C	Y,F;U	a2;a1:K$56,G,H;E	H,H;A(I)(H),H;R	H,a3;K$320,G,G;E	G,G;C$1,H;A	H,(I)(G);C$1,F;a2:
A F,r0+16(FP)
O(P)
a3:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16354(SB),$64-12
D
C m+0(FP),F
Z(F),q;C$28160816,G;C$10570,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19032(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a0;C$-1,G;U	a2;a0:C	32(H),G;C	·_consts+1288(SB),I;A(G)(I),I;N	I,a1;C$-1,G;U	a2;a1:C	·_consts+1296(SB),I;A(G)(I),G;a2:C	G,F
A F,r0+8(FP)
O(P)
a3:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn16355(SB),$96-8
D
C m+0(FP),F
Z(F),q;C$5,G;C$8811605,I;C	Y,H;C	Y,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn18783(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:C	32(T),G;C	·_consts+1296(SB),I;A	F,(G)(I);n	·_consts+1288(SB),(F,I);A(G)(I),I;MVN	I,I;AN$31,I,$1,I;A	I,(G)(F)
O(P)

TEXT ·Fn16362(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$112,H,M;E	M,M;A(J)(M),T;K$1,T,W;A	W,(J)(M);Q$0,T;AY	a0;C	Y,F;U	a4;a0:
C	F,m+0(FP)
A	H,l2+16(FP)
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn16361(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a1;C$1,F;U	a4;a1:C	J,F
A	l2+16(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn20024(SB)
C	m+0(FP),I
A	40(I),I;R	I,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:C	Y,F;a4:
A F,r0+24(FP)
O(P)

TEXT ·Fn16372(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:V$32,J,J;A	J,80(F);n	56(F),(J,M);A	H,H;l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn16374(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:V$32,J,J;A	J,80(F);n	56(F),(J,M);A	H,H;l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn16392(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;K$608,G,J;E	J,J;A(I)(H),H;A(I)(J),J;N	J,a0;C$-1,M;U	a2;a0:K$52,J,M;E	M,M;K$12,G,G;E	G,G;A(I)(G),G;K$116,G,G;E	G,G;A(I)(G),G;K$40,G,G;E	G,G;X(I)(G),G;A(I)(M),M;AW$2,G,a1;Q$2313,M;f	a2;C$1028,M;U	a2;a1:K$16,J,G;E	G,G;AL(I)(G),G;C$456,J;Aa	J,G;w	a2;Q$1285,M;f	a2;C$2313,M;a2:y$255,M,G;Q$14,G;AC	a3;K	G<<2,H,G;K$840,G,G;E	G,G;A(I)(G),G;U	a4;a3:C	Y,G;a4:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16404(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$12,G,M;E	M,M;A(J)(M),M;K$92,M,M;E	M,M;A(J)(M),J;n	56(F),(M,T);l	T,J;AB	a4;K	J<<4,M,J;n(J),(J,r);C	Ty0(SB),G;l	G,J;f	a3
C	F,m+0(FP)
A	H,l2+16(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;N	H,a2;N	F,a0;C	Y,F;U	a1;a0:
A	l2+16(FP),G
N	G,a1;C	32(I),G;E	F,I;A(G)(I),G;N	G,a1;C	Y,F;a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn16407(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$8,I;AC	a3;C	32(F),H;K$992,G,J;E	J,J;A(H)(J),J;K$9,J,J;Q	J,I;AB	a0;AU$3,I,I;C$24110704,J;K	J,I,I;U	a1;a0:C	Y,I;a1:N	I,a2;C$1,F
A F,r0+16(FP)
O(P)
a2:K$1012,G,G;E	G,G;A(H)(G),G;K$4,I,I;E	I,I;A(H)(I),I;Aa	I,G;AA	NE,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16435(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),J;K$4,G,M;E	M,M;A(J)(M),G;C$9133944,I;C$163,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),I
A	l0+8(FP),H
K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C$9133944,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn16440(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a2;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C	Y,G;U	a2;a1:K$48,G,H;E	H,H;A(I)(H),H;N	H,a3;K$44,G,G;E	G,G;A(I)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:K$44,H,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn1648(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q	G,I;w	a0;R	H,a2;C	32(F),I;U	a3;a0:C$1,F;a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F;U	a1;a3:Q	H,G;w	a4;K$20,H,H;E	H,H;A(I)(H),H;N	H,a3;U	a2;a4:C$1,F;U	a1

TEXT ·Fn16482(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C	Y,G;U	a3;a1:K$1784,G,G;E	G,G;A(I)(G),G;N	G,a2;C	Y,G;U	a3;a2:E	G,G;A(I)(G),G;E	G,G;A(I)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16483(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C	Y,G;U	a3;a1:K$1784,G,G;E	G,G;A(I)(G),G;N	G,a2;C	Y,G;U	a3;a2:E	G,G;A(I)(G),G;K$4,G,G;E	G,G;A(I)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16484(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C	Y,G;U	a3;a1:K$1896,G,G;E	G,G;A(I)(G),G;R	G,a2;K$716,G,G;E	G,G;A(I)(G),G;N	G,a3;a2:C	Y,G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16491(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;Q$512,H;AC	a1;R	H,a0
A	G,l0+8(FP)
A	H,l2+16(FP)
C	J,64a;K$72,G,G;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
A	l0+8(FP),G
A	l2+16(FP),H
C	64a,J;a0:K$4,G,G;E	G,G;A	H,(J)(G);C$1,F;U	a2;a1:C	Y,F;a2:
A F,r0+24(FP)
O(P)

TEXT ·Fn16507(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$1896,G,H;E	H,H;A(I)(H),H;R	H,a0;K$768,H,H;E	H,H;X(I)(H),H;V$1,H,J;y$255,J,J;Q$3,J;Ag	a1;a0:K$2044,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)
a1:A	H,G;y$31,G,G;C$256,I;AU	G,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16512(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$16,G,T;E	T,T;A(M)(T),T;R	T,a0;C	T,G;C	Y,H;C	I,J;C$98,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16434(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;U	a1;a0:K$12,G,T;E	T,T;A(M)(T),G;C	Y,H;C	I,J;C$98,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16463(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:Q$0,F;AA	GT,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16513(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$16,G,T;E	T,T;A(M)(T),T;R	T,a0;C	T,G;C	Y,H;C	I,J;C$102,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16434(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;U	a1;a0:K$12,G,T;E	T,T;A(M)(T),G;C	Y,H;C	I,J;C$102,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16463(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:Q$0,F;AA	GT,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16514(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$16,G,T;E	T,T;A(M)(T),T;R	T,a0;C	T,G;C	Y,H;C	I,J;C$92,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16434(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;U	a1;a0:K$12,G,T;E	T,T;A(M)(T),G;C	Y,H;C	I,J;C$92,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn16463(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:Q$0,F;AA	GT,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16516(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,G,J;E	J,J;A(H)(J),J;N	J,a0;C$1,J;U	a1;a0:
A	G,l0+8(FP)
A	I,l1+12(FP)
C	J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn16466(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),J
A	l0+8(FP),G
A	l1+12(FP),I
C	J,H;C	F,J
C	m+0(FP),F
a1:K$16,G,M;E	M,M;A(H)(M),G;R	G,a2;C F,8a;S(G,I),16a;L ·gcasmFwdFn16467(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a3;C	F,J;a2:Q$0,J;AA	GT,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16517(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,G,J;E	J,J;A(H)(J),J;N	J,a0;C$1,J;U	a1;a0:
A	G,l0+8(FP)
A	I,l1+12(FP)
C	J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn16393(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),J
A	l0+8(FP),G
A	l1+12(FP),I
C	J,H;C	F,J
C	m+0(FP),F
a1:K$16,G,M;E	M,M;A(H)(M),G;R	G,a2;C F,8a;S(G,I),16a;L ·gcasmFwdFn16397(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a3;C	F,J;a2:Q$0,J;AA	GT,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16523(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	I,a1
C	F,m+0(FP)
C	32(F),T;K$52,G,W;E	W,W;C$27,d;A	d,(T)(W);K$48,G,W;E	W,W;C$24117616,d;A	d,(T)(W);C$1,H;C$10609,J;C	G,M;C	I,G;C$44,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn17613(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:C$-3,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16524(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	I,a1
C	F,m+0(FP)
C	32(F),T;K$52,G,W;E	W,W;C$6,d;A	d,(T)(W);K$48,G,W;E	W,W;C$24118272,d;A	d,(T)(W);C$1,H;C$10609,J;C	G,M;C	I,G;C$44,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn17613(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:C$-3,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16533(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$56,G,J;E	J,J;A(H)(J),H;N	H,a1
A	I,l1+12(FP)
C	J,64a;C F,8a;L ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),H;R	F,a0;K$24,F,J;E	J,J;C$10610,M;A	M,(H)(J);a0:C	64a,J;A	F,(H)(J);R	F,a4
A	l1+12(FP),I
C	F,H;C	G,F;a1:C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn16375(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16534(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$56,G,J;E	J,J;A(H)(J),H;N	H,a1
A	I,l1+12(FP)
C	J,64a;C F,8a;L ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),H;R	F,a0;K$24,F,J;E	J,J;C$10610,M;A	M,(H)(J);a0:C	64a,J;A	F,(H)(J);R	F,a4
A	l1+12(FP),I
C	F,H;C	G,F;a1:C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn16377(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1661(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$16,M,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;A	M,(J)(T);C	Y,G;C$9080080,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn16613(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),M;A	M,64a;V$64,M,I;A	I,68a;A	I,80(F);C$50,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18592(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;Q$0,F;AY	a0;C	Y,F;U	a3;a0:C	M,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn19066(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	I,M;a3:A	64a,G;A	G,80(M)
A F,r0+16(FP)
O(P)

TEXT ·Fn16623(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;E	G,M;A(J)(M),M;N	M,a1;K$4,G,M;E	M,M;A(J)(M),G;R	G,a0;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18690(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a2
A F,r0+24(FP)
O(P)
a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:C	M,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18463(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:
A F,r0+24(FP)
O(P)

TEXT ·Fn1666(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$16,I,G;C F,8a;A G,16a;L ·gcasmFwdFn1671(SB);C 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;C	F,(G)(I)
O(P)

TEXT ·Fn16670(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$92,G,J;E	J,J;A(H)(J),J;K$88,G,M;E	M,M;A(H)(M),M;Q	J,M;AC	a1;K$20,G,J;E	J,J;K$12,G,M;E	M,M;A(H)(M),M;K$12,M,M;E	M,M;A(H)(M),M;n	56(F),(T,W);A(H)(J),G;l	W,M;AB	a4;K	M<<4,T,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a3
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),I;N	I,a0;Q$0,F;AA	NE,G;U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C$1,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn16699(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	Y,(M)(T);C$20,G;C	H,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17931(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:C	32(M),F
A	l0+8(FP),G
K$2460,G,G;E	G,G
A	l1+12(FP),I
A	I,(F)(G);A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn16729(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$2684,G,H;E	H,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn1675(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;N	G,a0;C	Y,G;U	a2;a0:E	G,G;A(I)(G),G;N	G,a1;C	Y,G;U	a2;a1:E	G,G;A(I)(G),G;a2:R	G,a4;K$44,G,G;E	G,G;A(I)(G),G;R	G,a3;C	Y,F;U	a7;a3:C	Y,F;U	a5;a4:C	Y,F;a5:
C F,r0+16(FP)
O(P)
a6:C	H,F;a7:K$1,F,H;K$24,G,G;E	G,G;A(I)(G),G;N	G,a6;C	H,F;U	a5

TEXT ·Fn16756(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$60,G,M;E	M,M;A(J)(M),M;R	M,a0
C	F,m+0(FP)
K$2576,G,M;E	M,M;A	Y,(J)(M);K$2092,G,M;E	M,M;C	M,64a;A(J)(M),G;C$9123030,I;C$1216,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),M;N	M,a1;C	32(J),G;C	64a,I;A	Y,(G)(I);a0:C$1,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1688(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;A(H)(J),J;N	J,a0;C	Y,J;U	a2;a0:E	J,J;A(H)(J),J;N	J,a1;C	Y,J;U	a2;a1:E	J,J;A(H)(J),J;a2:R	J,a7;K$4,J,M;E	M,M;A(H)(M),M;Q$5,M;f	a5
C	F,m+0(FP)
A	J,68a;K$32,J,M;E	M,M;A(H)(M),G;K$8,J,M;E	M,M;A(H)(M),I;K$16,J,H;E	H,H;C	H,80a;K$12,J,H;E	H,H;C	H,72a;C F,8a;S(G,I),16a;L ·gcasmFwdFn15112(SB);A 24a,F
C	m+0(FP),H
C	32(H),H;C	80a,J;A	F,(H)(J);C	72a,J;A	F,(H)(J);N	F,a3;A	68a,G;K$40,G,I;E	I,I;A	Y,(H)(I);U	a4;a3:K$40,F,G;E	G,G;A(H)(G),G;A	68a,I;K$40,I,J;E	J,J;A	G,(H)(J);C	I,G;a4:C	G,J;a5:K$12,J,G;E	G,G;A(H)(G),G;R	G,a6;C	Y,F;U	aa;a6:C	Y,F;U	a8;a7:C	Y,F;a8:
C F,r0+16(FP)
O(P)
a9:C	I,F;aa:K$1,F,I;K$24,G,G;E	G,G;A(H)(G),G;N	G,a9;C	I,F;U	a8

TEXT ·Fn16902(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$2232,G,H;E	H,H;A(I)(H),H;Q$1,H;w	a0;C	Y,G;U	a3;a0:K$60,G,H;E	H,H;A(I)(H),H;N	H,a1;C	Y,G;U	a3;a1:K$116,G,H;E	H,H;A(I)(H),H;Q$50,H;w	a2;C	Y,G;U	a3;a2:K$1856,G,G;E	G,G;A(I)(G),G;Q$2,G;AA	NE,G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn16907(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;K$52,G,T;E	T,T;C	T,64a;C$2,W;A	W,(M)(T);K$44,G,T;E	T,T;A(M)(T),G;C$11,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17205(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;Q$0,F;Ac	a0;C	32(M),G;C	64a,I;C$1,H;A	H,(G)(I);a0:AA	GT,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1693(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
C	32(F),J;K$16,G,M;E	M,M;A(J)(M),M;R	M,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+24(FP)
C	M,G;C F,8a;A G,16a;C I,24a;L ·gcasmFwdFn1419(SB);A 32a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),J;N	F,a1
A	l2+24(FP),H
a0:K$8,H,F;E	F,F;C$1,G;A	G,(J)(F)
O(P)
a1:
A	l0+8(FP),M
E	M,M;A(J)(M),J;C	F,G
A	l2+24(FP),I
C	H,F;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1735(SB)
C	m+0(FP),J
A	40(J),J;R	J,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn16945(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$1896,G,H;E	H,H;A(I)(H),H;K$668,H,J;E	J,J;A(I)(J),J;N	J,a0;K$672,H,H;E	H,H;A(I)(H),G;R	G,a2
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn19828(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a1;C	F,J;a0:C	J,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1697(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;K$16,G,T;E	T,T;A(M)(T),T;R	T,a2;AJ$20,I;w	a1;K$4,T,W;E	W,W;A(M)(W),W;R	W,a0;K$20,I,d;K$16,T,j;E	j,j;A(M)(j),j;E	d,c;X(M)(c),c;C$15104,k;AS	j,k,k;AT$17,j,j;R	c,a9;K$21,I,g;U	an;a0:C	Y,I;U	a3;a1:C	Y,I;U	a3;a2:C	Y,I;a3:R	I,a8;E	G,T;A(M)(T),T;N	T,a4;C	Y,T;U	a6;a4:E	T,T;A(M)(T),T;N	T,a5;C	Y,T;U	a6;a5:E	T,T;A(M)(T),T;a6:E	I,W;A(M)(W),W;K$4,I,d;E	d,d;A(M)(d),H;K$8,I,d;E	d,d;A(M)(d),J;C	T,G;C	W,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn1418(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a7;C	Y,F
A F,r0+24(FP)
O(P)
a7:
A F,r0+24(FP)
O(P)
a8:C	Y,F
A F,r0+24(FP)
O(P)
a9:E	T,c;A(M)(c),c;C$81,g;Ar	k,g,g;K	k<<3,k,k;K	j,k,j;V$1,W,W;AT$25,j,j;K	j<<2,j,j;K	j,g,j;AT$25,j,j;K	j<<2,j,j;AS	j,g,k;AT$18,j,g;K	k,g,k;AS	j,k,j;AT$6,k,g;K	j,g,j;AS	k,j,k;AT$27,j,g;K	k,g,k;AS	j,k,j;AT$8,k,k;K	j,k,j;y	j,W,k;AU$2,k,g;K	g<<2,g,g;K	c,g,g;E	g,z;A(M)(z),z;R	z,aa
A	G,l0+8(FP)
A	T,84a;A	d,80a;A	c,100a;A	j,96a;A	W,76a;A	k,92a;C	Y,I;U	ac;aa:C	Y,I;U	a3;ab:C	AF,z;C	u,I;ac:AR$-2147483648,j,AF;Q	AF,z;f	ag;A	g,88a;A	I,72a;K$4,g,z;E	z,z;K$12,T,AF;E	AF,AF;A(M)(z),z;A(M)(AF),AF;R	AF,ad;Q	d,z;f	ad;K$8,g,AF;E	AF,AF;A(M)(AF),AF;N	AF,ad;K$12,g,AF;E	AF,AF;A(M)(AF),AF;R	AF,al;ad:C	z,G;C	d,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),H
C	32(H),J;R	F,ae;C	H,F
A	l0+8(FP),G
A	72a,I;A	84a,T;A	76a,W;A	80a,d;A	96a,j;A	100a,c;A	92a,k;A	88a,g;C	J,M;U	ag;ae:A	88a,M;K$8,M,T;E	T,T;A(J)(T),T;R	T,af;C	H,F
A	l0+8(FP),G
A	72a,I;A	84a,T;A	76a,W;A	80a,d;A	96a,j;A	100a,c;A	92a,k;C	M,g;C	J,M;U	ag;af:K$12,M,T;E	T,T;A(J)(T),T;R	T,ak;C	H,F
A	l0+8(FP),G
A	72a,I;A	84a,T;A	76a,W;A	80a,d;A	96a,j;A	100a,c;A	92a,k;C	M,g;C	J,M;ag:K	I,k,z;K$1,z,AF;Aa	W,AF;w	ah;K$20,g,g;U	ai;ah:C	c,g;ai:E	g,AF;A(M)(AF),AF;R	AF,aj;K$1,I,u;V	AF,z,z;K$1,z,z;y	W,z,z;Q	u,z;AB	ab;C	Y,I;U	a3;aj:C	Y,I;U	a3;ak:C	H,F
A	l0+8(FP),G
C	M,g;C	J,M;al:K$16,g,T;E	T,T;A(M)(T),I;U	a3;am:K$1,g,g;C	k,I;C	c,k;C	I,c;an:y$255,c,c;K	k,c,c;K	c<<3,c,c;K	j,c,j;E	g,k;X(M)(k),k;AT$25,j,j;K	j<<2,j,j;N	k,am;C	c,k;U	a9

TEXT ·Fn17021(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),J;E	J,J;AT$16,G,M;AS	M,G,M;C$4278255360,T;y	T,M,M;AT$8,G,G;AS	M>>8,G,G;A	G,(H)(J);A(H)(I),G;K$4,G,G;A	G,(H)(I);C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17023(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),J;R	J,a0;Q$127,G;AC	a1;E	J,J;Z	G,(H)(J);C$1,F;U	aa;a0:Q$128,G;AM	a9;a1:Q$2047,G;AC	a3;N	J,a2;C$2,F;U	aa;a2:y$63,G,M;AR$128,M,M;K$1,J,T;E	T,T;Z	M,(H)(T);AN$6,G,$26,G;AR$192,G,G;E	J,J;Z	G,(H)(J);C$2,F;U	aa;a3:C$65535,M;Q	M,G;AC	a6;y$63488,G,M;C$55296,T;Q	T,M;f	a4;C$-2,F;U	aa;a4:N	J,a5;C$3,F;U	aa;a5:y$63,G,M;AR$128,M,M;K$2,J,T;E	T,T;Z	M,(H)(T);AN$12,G,$20,M;AR$224,M,M;E	J,T;Z	M,(H)(T);AN$6,G,$6,G;AR$128,G,G;K$1,J,J;E	J,J;Z	G,(H)(J);C$3,F;U	aa;a6:C$1114111,M;Q	M,G;Ag	a7;C$-2,F;U	aa;a7:N	J,a8;C$4,F;U	aa;a8:y$63,G,M;AR$128,M,M;K$3,J,T;E	T,T;Z	M,(H)(T);AN$18,G,$14,M;AR$240,M,M;E	J,T;Z	M,(H)(T);AN$6,G,$6,M;AR$128,M,M;K$2,J,T;E	T,T;Z	M,(H)(T);AN$12,G,$6,G;AR$128,G,G;K$1,J,J;E	J,J;Z	G,(H)(J);C$4,F;U	aa;a9:C$1,F;aa:AZ$31,F,ab;A(H)(I),G;K	F,G,G;A	G,(H)(I);C$1,F;ab:
A F,r0+16(FP)
O(P)

TEXT ·Fn17035(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),H;Q$1,H;w	a0;Q$5,H;w	a0;K$4,G,G;E	G,G;A(I)(G),G;Q$0,G;t	NE,H,Y,H;a0:C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17040(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,F;U	a3;a0:C	32(F),H;E	I,J;A(H)(J),J;Q$16,J;w	a1;C	Y,F;U	a3;a1:K$4,I,J;E	J,J;A(H)(J),H;N	H,a2;C	Y,F;U	a3;a2:
C	F,m+0(FP)
C	G,I;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn17061(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a4;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1705(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;A	80(F),M;A	M,64a;V$16,M,I;A	I,68a;A	I,80(F);K$4,H,M;E	M,M;A(J)(M),H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1735(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),H
A	l2+16(FP),J
E	J,J;A(H)(J),G;A	68a,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13302(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:A	64a,G;A	G,80(H);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17059(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;y$-9,G,I;Q$258,I;f	a0;C$10,I;y	I,G,G;a0:Q$30,G;AC	a1;C	32(F),I;C	·_consts+1304(SB),H;K	G<<2,H,G;E	G,G;A(I)(G),G;U	a2;a1:C$9524458,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17092(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;E	I,M;K$4,G,G;E	G,G;A(H)(G),G;K$4,I,I;E	I,I;A(H)(I),I;A(H)(J),J;A(H)(M),M;Q	G,I;t	GT,G,I,T;N	T,a2;C	Y,F;a0:V	I,G,G;Q$0,F;t	NE,F,G,F
A F,r0+16(FP)
O(P)
a1:V$1,T,T;K$1,J,J;K$1,M,M;a2:E	J,W;X(H)(W),W;E	M,d;X(H)(d),d;Q	W,d;f	a3;Q$1,T;f	a1;C	Y,F;U	a0;a3:V	d,W,F;U	a0

TEXT ·Fn17176(SB),$64-12
D
C m+0(FP),F
Z(F),q;C$256,G;STP(F,G),8a;L ·gcasmFwdFn18804(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	Y,G;U	a4;a0:C	I,F;C$4,G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19019(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:C	Y,F
A F,r0+8(FP)
O(P)
a2:N	F,a3;C	Y,G;U	a4;a3:C	32(H),G;K$4,F,I;E	I,I;A(G)(I),G;a4:C	G,F
A F,r0+8(FP)
O(P)

TEXT ·Fn17218(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	J,(M)(W);V$4,T,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17205(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn17223(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2
C	F,m+0(FP)
C	32(F),I;U	a1;a0:C	32(F),I;a1:K$44,G,H;E	H,H;A(I)(H),H;A	H,68a;K$52,G,H;E	H,H;A(I)(H),I;A	I,64a;C F,8a;A G,16a;L ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a3;A	64a,I;Q$1,I;AY	a2;A	68a,G;N	G,a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn1723(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),H;V$5,H,H;Q$13,H;AC	a0;A	H,H;y$31,H,H;C$16035,J;Ak	H,J,H;AW$0,H,a0;C$1,G;U	a1;a0:K$32,G,G;E	G,G;A(I)(G),G;Q$0,G;AA	EQ,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17237(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,M;E	M,M;A	H,(J)(M);C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17238(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(J)
A F,r0+24(FP)
O(P)

TEXT ·Fn17239(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	J,(M)(T);C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A	l1+12(FP),G
Q	G,F;C$-1,G;t	HS,G,F,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17251(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	I,a0;C	Y,G;U	a2;a0:C	32(F),M;K$20,G,T;E	T,T;A(M)(T),T;N	T,a1;C	Y,G;U	a2;a1:
C	F,m+0(FP)
A	H,l2+16(FP)
K$40,G,T;E	T,T;A(M)(T),J;C	I,G;C	H,I;C$1,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a3;Q$0,F
A	l2+16(FP),G
t	NE,G,Y,G;a2:C	G,F
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17254(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;E	I,M;C	M,64a;Z	Y,(J)(M);K$40,G,M;E	M,M;A(J)(M),J;C	I,G;C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37931(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a0;C	Y,F;U	a2;a0:C	32(J),I;C	64a,H;X(I)(H),I;N	I,a1;C	Y,F;U	a2;a1:C	J,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17275(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$36,G,M;E	M,M;A	Y,(J)(M);K$20,G,M;E	M,M;A	Y,(J)(M);K$28,G,M;E	M,M;A	Y,(J)(M);C$128,G;C$9128018,I;C$84,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G
A	l0+8(FP),I
K$40,I,I;E	I,I;A	F,(G)(I);Q$0,F;AA	NE,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17314(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2;C	32(F),H;E	G,J;A(H)(J),J;R	J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$8,G,M;E	M,M;A(H)(M),H;AU$2,H,I;C	J,G;C F,8a;S(G,I),16a;L ·Fn18832(SB)
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),H
A	l0+8(FP),G
a0:K$4,G,F;E	F,F;A	Y,(H)(F);K$12,G,F;E	F,F;A	Y,(H)(F);U	a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn17343(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	I,H;C(F)(H),H;E	G,J;C	H,(F)(J);K$8,I,H;E	H,H;C(F)(H),H;K$8,G,J;E	J,J;C	H,(F)(J);K$16,I,I;E	I,I;A(F)(I),I;K$16,G,G;E	G,G;A(F)(G),H;y$-4,I,I;y$1,H,H;AR	I,H,I;AR$6,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn17361(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C F,8a;S(G,I),16a;L ·gcasmFwdFn17385(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a5;R	F,a4
A	l2+16(FP),J
Q$0,J
A	l0+8(FP),I
t	NE,I,Y,M;R	M,a1;C	32(H),M;K$12,I,T;E	T,T;A(M)(T),T;K$12,J,W;E	W,W;A(M)(W),W;Q$0,T;C$-1,d;C$1,F;t	NE,d,F,j;Q	T,W;f	a8;K$4,I,W;E	W,W;A(M)(W),W;K$4,J,c;E	c,c;A(M)(c),c;Q	W,c;An	a8;Q$0,T;t	NE,F,d,T;Q	W,c;AY	a9;Q$0,W;Ac	a0;E	I,d;A(M)(d),d;E	J,c;A(M)(c),c;K	W<<2,d,d;K	W<<2,c,c;V$4,d,d;V$4,c,c;K$1,W,W;U	ab;a0:C	Y,M;U	a6;a1:R	I,a2;C$-1,M;U	a3;a2:AA	NE,M;a3:C$1,F;U	a6;a4:C	Y,F
A F,r0+24(FP)
O(P)
a5:C	Y,F
A F,r0+24(FP)
O(P)
a6:AZ$31,M,a7;C	H,F;C	I,G;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17351(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a5
A F,r0+24(FP)
O(P)
a7:
A F,r0+24(FP)
O(P)
a8:C	j,M;U	a6;a9:C	T,j;U	a8;aa:V$4,d,d;V$4,c,c;ab:E	d,k;A(M)(k),k;E	c,g;A(M)(g),g;Q	k,g;AM	a8;AC	a9;V$1,W,W;Q$2,W;AE	aa;C	Y,M;U	a6

TEXT ·Fn17453(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	Y,J;U	a1;a0:C	32(F),J;K$44,G,M;E	M,M;A(J)(M),J;a1:R	J,a3
C	F,m+0(FP)
A	G,l0+8(FP)
C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17207(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a2;C	Y,F
A F,r0+24(FP)
O(P)
a2:C	32(J),G
A	l0+8(FP),I
K$28,I,H;E	H,H;A(G)(H),J;y$-16,J,J;A	J,(G)(H);K$44,I,J;E	J,J;A(G)(J),J;K$32,J,M;E	M,M;A(G)(M),M;K$32,I,I;E	I,I;A	M,(G)(I);A(G)(H),I;K$28,J,J;E	J,J;A(G)(J),J;y$15,J,J;AR	J,I,I;A	I,(G)(H)
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17455(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	Y,J;U	a1;a0:C	32(F),J;K$44,G,M;E	M,M;A(J)(M),J;a1:R	J,a3
C	F,m+0(FP)
A	G,l0+8(FP)
C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17214(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a2;C	Y,F
A F,r0+24(FP)
O(P)
a2:C	32(J),G
A	l0+8(FP),I
K$28,I,H;E	H,H;A(G)(H),J;y$-16,J,J;A	J,(G)(H);K$44,I,J;E	J,J;A(G)(J),J;K$32,J,M;E	M,M;A(G)(M),M;K$32,I,I;E	I,I;A	M,(G)(I);A(G)(H),I;K$28,J,J;E	J,J;A(G)(J),J;y$15,J,J;AR	J,I,I;A	I,(G)(H)
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17471(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),J;E	J,J;A(H)(J),G;E	I,J;A(H)(J),J;E	J,J;A(H)(J),I;Q$0,I;t	NE,G,Y,H;N	H,a0;AA	NE,I;Q$0,G;AA	NE,G;V	I,G,F
A F,r0+16(FP)
O(P)
a0:C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17475(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;E	G,M;A(J)(M),G;C$9131723,I;C$1009,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),M
K$4,M,M;E	M,M;A(J)(M),G;C$9131723,I;C$1010,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),G
C$9131723,I;C$1011,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn17536(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),G;K$28,I,J;E	J,J;A(H)(J),I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19817(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;R	F,a0;C	F,G;U	a2;a0:C	32(H),J
A	l0+8(FP),M
K$4,M,M;E	M,M;A(J)(M),G;K$4,G,M;E	M,M;A(J)(M),M;y$256,M,M
A	l1+12(FP),T
K$8,T,W;E	W,W;A(J)(W),J;y$256,J,J;Q	M,J;w	a1;Q$0,M;C$-1,G;C$1,I;t	NE,G,I,G;U	a2;a1:A	M,68a;K$4,T,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn17056(SB);A 24a,F;C	Y,H;V	F,H,H;A	68a,J;Q$0,J;t	NE,H,F,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1758(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn1764(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;A	F,68a;C	I,F;C$1,G;C$64,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(H),G;K$52,F,I;E	I,I;C$10399848,H;A	H,(G)(I);K$8,F,I;E	I,I;C$-1,H;C	H,(G)(I);A	68a,I;E	I,H;A	F,(G)(H);K$16,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17611(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17629(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),M
K$4,M,M;E	M,M;A(J)(M),G;C$9132328,I;C$527,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),G
C$9132328,I;C$528,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn17626(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$60,G,J;E	J,J;A	Y,(H)(J);K$56,G,J;E	J,J;A	I,(H)(J);V$1,I,J;Q$2,J;AC	a0;C	·_consts+1312(SB),J;K	I,J,I;V$1,I,I;E	I,I;X(H)(I),I;K$52,G,G;E	G,G;A	I,(H)(G);a0:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn1769(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),J
A	l0+8(FP),M
E	M,M;A(J)(M),M
A	l2+16(FP),I
K$32,I,T;E	T,T;V$16,M,H;A	H,68a;A(J)(T),J;R	J,a0;C	H,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn445(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1
A	l2+16(FP),I
A	68a,H;a0:C	H,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn443(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:A	68a,F
A F,r0+24(FP)
O(P)

TEXT ·Fn17709(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	I,a2;R	H,a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
C	32(F),I;E	G,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$4,H,H;E	H,H;C	H,40a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F;C	40a,G
A	l2+16(FP),I
A	I,(F)(G);C	48a,G
A	l1+12(FP),I
A	I,(F)(G);a2:
O(P)

TEXT ·Fn17719(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),H;K$44,G,J;E	J,J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn17788(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,68a
A	l0+8(FP),G
C	F,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn17742(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	H,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn17755(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	64a,G;Q$0,G;AA	NE,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17751(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,G;E	G,G;A(I)(G),G;N	G,a0;C	Y,G;U	a2;a0:E	G,G;A(I)(G),G;N	G,a1;C	Y,G;U	a2;a1:E	G,G;A(I)(G),G;MVN	G,G;AN$2,G,$1,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17763(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$36,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn17837(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C F,8a;S(G,I),16a;L ·gcasmFwdFn17777(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;R	F,a0;C$1,F;U	a3;a0:C	32(H),J
A	l1+12(FP),M
K$12,M,M;E	M,M;A(J)(M),G;K$4,G,M;E	M,M;A(J)(M),M;N	M,a1;C$1,F;U	a3;a1:
A	l0+8(FP),M
K$40,M,M;E	M,M;A(J)(M),I;C	H,F;C	G,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17349(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:
A F,r0+24(FP)
O(P)

TEXT ·Fn17875(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A(H)(G),G;K$24,G,J;E	J,J;A(H)(J),J;E	I,I;A(H)(I),I;K$24,I,M;E	M,M;A(H)(M),M;Q	J,M;f	a0;K$20,G,G;E	G,G;A(H)(G),G;K$20,I,I;E	I,I;A(H)(I),I;V	I,G,F
A F,r0+16(FP)
O(P)
a0:V	M,J,F
A F,r0+16(FP)
O(P)

TEXT ·Fn17883(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9128999,G;C$463,I;C$8676911,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$60,G;C$786690,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn17884(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9128999,G;C$484,I;C$8593673,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$60,G;C$786690,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;K$16,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn17888(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,H,J;E	J,J;E	H,H;A(M)(H),H;n	56(F),(T,W);A(M)(J),J;l	W,H;AB	a3;K	H<<4,T,H;n(H),(H,r);C	Ty3(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;C	J,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn1800(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$72,G,G;E	G,G;A(H)(G),G;R	G,a2;K$8,G,J;E	J,J;X(H)(J),J;E	I,I;ROR$4,I,M;AZ$2,J,a0;K$16,G,J;E	J,J;A(H)(J),J;K$12,G,G;E	G,G;A(H)(G),G;AR	I@>4,G,G;K	G<<2,J,G;E	G,G;A(H)(G),G;AJ$1,G;f	a7;C	Y,G;U	a6;a0:K$20,G,I;E	I,I;E(H)(I),I;l	M,I;Ag	a1;K$16,G,G;E	G,G;A(H)(G),G;K	M<<4,G,G;K$8,G,I;E	I,I;X(H)(I),I;N	I,a6;a1:C	Y,F;U	a4;a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)
a4:N	F,a5;C	Y,F;U	a3;a5:E	F,G;A(H)(G),F;U	a3;a6:C	G,F;U	a4;a7:K	J,G,G;K$16,G,I;E	I,I;C(H)(I),I;l	M,I;f	a8;K$24,G,I;E	I,I;A(H)(I),I;R	I,a9;a8:K$12,G,G;E	G,G;A(H)(G),G;AJ$1,G;f	a7;C	Y,G;U	a6;a9:C	G,F;U	a4

TEXT ·Fn18058(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;C	Y,M;U	a1;a0:C	32(F),M;K$40,G,T;E	T,T;A(M)(T),M;a1:
C	F,m+0(FP)
C	M,G;C F,8a;A G,16a;L ·gcasmFwdFn18764(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a4
A	l0+8(FP),G
R	G,a2
A	l1+12(FP),G
U	a3;a2:A	F,68a;C	F,G;C	I,F
A	l2+16(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn18763(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a4;C	H,I;C	F,G;A	68a,F;a3:A	G,64a;C	F,G;C	I,F
A	l3+20(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn18763(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a5;a4:C	Y,F
A F,r0+24(FP)
O(P)
a5:A	64a,G;Q	G,F;AA	EQ,F
A F,r0+24(FP)
O(P)

TEXT ·Fn18065(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$36,I,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn18081(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9133708,G;C$787,I;C$8870195,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$6,G;C$159,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C$-1,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;K$20,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn18082(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9133708,G;C$796,I;C$8869861,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$6,G;C$159,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C$-1,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;K$8,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn18107(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9128963,G;C$469,I;C$8676884,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$59,G;C$786690,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn18168(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),G;R	G,a4
C	F,m+0(FP)
C	J,48a;K$20,I,I;E	I,I;X(H)(I),I;AW$0,I,a0;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;U	a3;a0:C F,8a;A G,16a;L ·gcasmFwdFn17307(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),F;a3:C	48a,G;A	Y,(F)(G);a4:
O(P)

TEXT ·Fn18198(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$12,G,J;E	J,J;K$8,G,M;E	M,M;A(H)(M),M;A(H)(J),G;C$24179644,H;Q	H,M;f	a0;C F,8a;S(G,I),16a;L ·gcasmFwdFn18177(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
A F,r0+16(FP)
O(P)
a0:C F,8a;S(G,I),16a;L ·gcasmFwdFn18175(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn18251(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C	Y,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18234(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a0;C	Y,F;U	a3;a0:C	32(J),M;K$104,F,T;E	T,T;A(M)(T),W;K$1,W,W;A	W,(M)(T)
A	l0+8(FP),G
C$116,I;C	F,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C$1,F;a3:
A F,r0+24(FP)
O(P)

TEXT ·Fn18253(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$12,G,G;E	G,G;A(I)(G),G;N	G,a0;C$1,G;U	a3;a0:K$8,G,H;E	H,H;A(I)(H),H;N	H,a1;C$1,G;U	a3;a1:K$12,G,H;E	H,H;A(I)(H),H;N	H,a2;C$1,G;U	a3;a2:K$16,G,G;E	G,G;A(I)(G),G;Q$0,G;AA	EQ,G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn18376(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C$1087,G;C F,8a;A G,16a;L ·gcasmFwdFn19055(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0
A	l3+20(FP),G
C$-1,H;C	Y,J;C	F,M;C	I,F;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),F
A	40(F),M;N	M,a0
A	l4+24(FP),G
R	G,a1;C$1087,G;C F,8a;A G,16a;L ·gcasmFwdFn19055(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0
A	l4+24(FP),G
C$-1,H;C	Y,J;C	F,M;C	I,F;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C$3,F
A F,r0+32(FP)
O(P)

TEXT ·Fn18380(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C$1088,G;C F,8a;A G,16a;L ·gcasmFwdFn19055(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0
A	l3+20(FP),G
C$-1,H;C	Y,J;C	F,M;C	I,F;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),F
A	40(F),M;N	M,a0
A	l4+24(FP),G
R	G,a1;C$1088,G;C F,8a;A G,16a;L ·gcasmFwdFn19055(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0
A	l4+24(FP),G
C$-1,H;C	Y,J;C	F,M;C	I,F;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C$3,F
A F,r0+32(FP)
O(P)

TEXT ·Fn18429(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a3;C	32(F),H;K$92,G,J;E	J,J;A(H)(J),J;R	J,a1;n	56(F),(H,M);l	M,J;AB	a5;K	J<<4,H,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a4
C	F,m+0(FP)
A	G,l0+8(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;N	H,a0;N	F,a2;C	32(I),H
A	l0+8(FP),G
U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$12,G,G;E	G,G;A(H)(G),F;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a5:L	Tbnd(SB);v$0

TEXT ·Fn18439(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$36,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn18472(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a1
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn19057(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	F,G
A	l0+8(FP),H
C	I,F;C$2,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a0;R	F,a1;C	32(J),I;C	64a,H;A(I)(H),G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn19058(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	F,G
A	l0+8(FP),H
C	I,F;C$2,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn18490(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$84,I,M;E	M,M;A(J)(M),T;K$1,T,W;A	W,(J)(M);Q$0,T;AY	a0;C	Y,F;U	a3;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
C	I,H;C$6,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a3;C	J,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn19369(SB)
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn18582(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$80,I,M;E	M,M;A(J)(M),T;K$1,T,W;A	W,(J)(M);Q$0,T;AY	a0;C	Y,F;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
C	I,H;C$116,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a1;C$1,F;U	a4;a1:C	J,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn18226(SB)
C	m+0(FP),I
A	40(I),I;R	I,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:C	Y,F;a4:
A F,r0+16(FP)
O(P)

TEXT ·Fn18588(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a3
C	F,m+0(FP)
C	32(F),H;K$48,G,J;E	J,J;A(H)(J),J;N	J,a0;E	G,J;A(H)(J),H;A	H,68a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn18586(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a1;A	68a,G;Q	G,F;AA	EQ,F
A F,r0+16(FP)
O(P)
a0:C	J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn18436(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn18603(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),H;N	H,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	I,64a;C F,8a;A G,16a;L ·gcasmFwdFn19060(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H;C	64a,J;A	F,(H)(J);N	F,a2;C	I,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn19061(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),G;C	64a,I;A	F,(G)(I);a2:
O(P)

TEXT ·Fn18618(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,G,J;E	J,J;E	G,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),I;l	d,T;AB	a3;K	T<<4,W,J;n(J),(J,r);C	Ty2(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),J;C	H,G;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn1867(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
V$16,H,J;E	J,M;A(I)(M),G;R	G,a0;A	J,68a;C F,8a;A G,16a;L ·gcasmFwdFn16180(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn446(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
a0:V$40,H,G;C F,8a;A G,16a;L ·gcasmFwdFn1857(SB)
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn18670(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;R	I,a0;E	G,M;A(F)(M),M;E	I,I;A	M,(F)(I);a0:R	H,a1;K$4,G,I;E	I,I;A(F)(I),I;E	H,H;A	I,(F)(H);a1:R	J,a2;K$8,G,G;E	G,G;A(F)(G),G;E	J,I;A	G,(F)(I);a2:
O(P)

TEXT ·Fn18676(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;R	I,a0;K$16,G,M;E	M,M;A(F)(M),M;E	I,I;A	M,(F)(I);a0:R	H,a1;K$20,G,I;E	I,I;A(F)(I),I;E	H,H;A	I,(F)(H);a1:R	J,a2;K$24,G,G;E	G,G;A(F)(G),G;E	J,I;A	G,(F)(I);a2:
O(P)

TEXT ·Fn1874(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;E	G,M;A(J)(M),M;R	M,a0;E	M,M;A(J)(M),J;R	J,a0;C	G,H;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1735(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a0:C$11,G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn1428(SB)
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C$-1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn18785(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,G,G;E	G,G;A(H)(G),G;N	G,a0;C	Y,G;U	a4;a0:E	G,J;A(H)(J),J;Q	J,I;An	a1;C	Y,G;U	a4;a1:AW$31,I,a2;C	Y,G;U	a4;a2:An	a3;C	Y,G;U	a4;a3:K$4,G,G;E	G,G;A(H)(G),G;K	I<<2,G,G;E	G,G;A(H)(G),G;a4:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn18832(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);C	·_consts+1320(SB),J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	I,H;C	Y,I;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn18855(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18856(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:C	32(J),G
A	l0+8(FP),I
K$12,I,H;E	H,H;A(G)(H),J
A	l1+12(FP),M
K	M,J,J;A	J,(G)(H);K$8,I,I;E	I,I;A(G)(I),H;K	M,H,H;A	H,(G)(I);C$1,F
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn18875(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,G;U	a2;a0:C	32(F),H;K$20,G,J;E	J,J;A(H)(J),J;R	J,a1;K$12,G,G;E	G,G;A(H)(G),G;K$12,J,M;E	M,M;A(H)(M),M;E	I,I;V	M,G,G;A	G,(H)(I);a1:Q$0,J;AA	NE,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn18888(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;R	I,a4;R	H,a4;C	32(F),M;E	I,T;A(M)(T),M;R	M,a4
A	H,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18879(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C	H,M;C	J,I
A	l2+16(FP),H
a3:A	I,68a;C	H,G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a5
C	m+0(FP),F
C	32(F),H;A	68a,J;K$20,J,J;E	J,M;A(H)(M),H;N	H,a2
A	l3+20(FP),J
a4:C	Y,G;U	a6;a5:
C	m+0(FP),F
A	l3+20(FP),J
A	68a,G;a6:R	G,a7;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18897(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
A F,r0+24(FP)
O(P)
a7:C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn18889(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;R	I,a4;R	H,a4;C	32(F),M;E	I,T;A(M)(T),M;R	M,a4
A	H,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:C	H,I;C	J,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18885(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a1
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C	H,M;C	J,I
A	l2+16(FP),H
a3:A	I,68a;C	H,G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a5
C	m+0(FP),F
C	32(F),H;A	68a,J;K$20,J,J;E	J,M;A(H)(M),H;N	H,a2
A	l3+20(FP),J
a4:C	Y,G;U	a6;a5:
C	m+0(FP),F
A	l3+20(FP),J
A	68a,G;a6:R	G,a7;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18915(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
A F,r0+24(FP)
O(P)
a7:C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn18890(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
Z(F),q;N	G,a0;R	I,a4;R	H,a4;C	32(F),T;E	I,W;A(T)(W),T;R	T,a4
A	H,l2+16(FP)
A	J,l3+20(FP)
A	M,l4+24(FP)
U	a3;a0:C	H,I;C	J,H;C	M,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18886(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a1
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)
a2:
A	l2+16(FP),H
C	J,T;C	M,I;a3:A	I,68a;C	H,G;C	T,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a5
C	m+0(FP),F
C	32(F),J;A	68a,M;K$20,M,M;E	M,T;A(J)(T),J;N	J,a2
A	l3+20(FP),J
A	l4+24(FP),M
a4:C	Y,G;U	a6;a5:
C	m+0(FP),F
A	l3+20(FP),J
A	l4+24(FP),M
A	68a,G;a6:R	G,a7;C	J,I;C	M,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18917(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1
A F,r0+32(FP)
O(P)
a7:C$1,F
A F,r0+32(FP)
O(P)

TEXT ·Fn18891(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;R	I,a4;R	H,a4;C	32(F),M;E	I,T;A(M)(T),M;R	M,a4
A	H,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18882(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C	H,M;C	J,I
A	l2+16(FP),H
a3:A	I,68a;C	H,G;C	M,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a5
C	m+0(FP),F
C	32(F),H;A	68a,J;K$20,J,J;E	J,M;A(H)(M),H;N	H,a2
A	l3+20(FP),J
a4:C	Y,G;U	a6;a5:
C	m+0(FP),F
A	l3+20(FP),J
A	68a,G;a6:R	G,a7;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18910(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1;Q$0,F;AA	GT,F
A F,r0+24(FP)
O(P)
a7:C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn18914(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),T;A	80(F),W;A	W,100a;V$16,W,d;A	d,80(F);V$4,W,d;E	d,d;A	H,(T)(d);V$4,W,H;C$5,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn18913(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;R	W,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	100a,G;A	G,80(T)
A F,r0+24(FP)
O(P)

TEXT ·Fn18957(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;E	G,M;A(J)(M),G;C$9131519,I;C$252,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),M
K$4,M,M;E	M,M;A(J)(M),G;C$9131519,I;C$253,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),G
C$9131519,I;C$254,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn18972(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
R	G,a4
C	F,m+0(FP)
A	G,l0+8(FP)
C	I,H;C$1,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18961(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;AW$31,F,a0;C	Y,F;U	a3;a0:R	F,a1;C$1,F;U	a3;a1:C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn18962(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn19047(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	G,H;A(F)(H),H;E	I,J;A(F)(J),J;Q	H,J;f	a0;K$4,I,H;E	H,H;A(F)(H),J;K$1,J,M;A	M,(F)(H);K$8,I,I;E	I,I;A(F)(I),I;K	J<<2,I,I;E	I,I;A	G,(F)(I);a0:
O(P)

TEXT ·Fn19168(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$8,G,M;E	M,M;A(J)(M),G;A	G,68a;C$-1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn19807(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;AW$31,F,a0;C	Y,F;U	a2;a0:A	68a,G;C	F,I;C	J,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn19808(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;C	F,G;C	Y,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn19816(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn19227(SB),$96-24
D
C m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A l2+20(FP),H
Z(F),q;C	I,G;C$12,I;C$9118368,H;C$627,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a0;R	F,a1;A	F,76a;C	32(M),I;K$4,F,H;E	H,H;C	H,80a;A(I)(H),G;C	M,F;C F,8a;A G,16a;L ·gcasmFwdFn19434(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H;C	80a,J;A	F,(H)(J);C	I,F
A	l2+20(FP),G
A	76a,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19448(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn19286(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$5,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a0;C	Y,G;U	a2;a0:C	32(H),G;E	F,I;A(G)(I),I;E	I,I;A(G)(I),I;Q$1,I;f	a1;K$4,F,I;E	I,I;A(G)(I),G;U	a2;a1:C	Y,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn19295(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$28,G,H;E	H,H;A(I)(H),H;K$32,G,J;E	J,J;A(I)(J),J;Q	H,J;AC	a0;K$4,G,J;E	J,J;A(I)(J),J;K$16,G,G;E	G,G;A(I)(G),G;Q	J,G;t	LS,H,Y,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn19378(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;R	I,a0;K$36,G,M;E	M,M;A(F)(M),M;E	I,I;A	M,(F)(I);a0:R	H,a1;K$40,G,I;E	I,I;A(F)(I),I;E	H,H;A	I,(F)(H);a1:R	J,a2;K$44,G,G;E	G,G;A(F)(G),G;E	J,I;A	G,(F)(I);a2:
O(P)

TEXT ·Fn19393(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$8,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C$9124828,I;C$19,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn19432(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$16,G,J;E	J,J;A(H)(J),F;Q	F,I;w	a0;E	G,M;A(H)(M),M;Q$2,M;An	a0;K$8,G,G;E	G,G;A	Y,(H)(G);a0:A	I,(H)(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn19453(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:AW$31,I,a1;C	Y,G;U	a3;a1:C	32(F),H;E	G,J;A(H)(J),J;Q	J,I;An	a2;C	Y,G;U	a3;a2:K$4,G,G;E	G,G;A(H)(G),G;K	I<<2,G,G;E	G,G;A(H)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn19475(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9129079,G;C$413,I;C$8676938,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$44,G;C$786690,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;K$44,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn19496(SB),$96-8
D
C m+0(FP),F
Z(F),q;C$14,G;C	Y,I;C$11949,H;C$11950,J;C$11951,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn18783(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:C	32(T),G;C	·_consts+1328(SB),I;C$1,H;Z	H,(G)(I);C	·_consts+1336(SB),I;A	F,(G)(I)
O(P)

TEXT ·Fn19498(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),M;E	H,T;A(M)(T),G;R	G,a0
C	F,m+0(FP)
C	T,64a;C$8,I;C$9127807,H;C$74,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a2;C	32(M),G;C	64a,I;A	F,(G)(I);R	F,a0;C$1,F;U	a1;a0:C	Y,F;a1:
A F,r0+32(FP)
O(P)
a2:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn19591(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),H;E	I,I;A(H)(I),I;Q$1,G;w	a2;Q$3,G;f	a0
C	F,m+0(FP)
K$8,I,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn19982(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:C$1,F
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:K$8,I,G;E	G,G;A	Y,(H)(G);C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn1962(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
Z(F),q;CBZ	I,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),J;U	a2;a0:
O(P)
a1:C	32(F),M;V$1,J,I;A	76a,T;K$16,T,H
A	l0+8(FP),G
C	M,J;a2:A	H,76a;C	I,80a;E	G,M;A(J)(M),G;C	H,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1955(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	80a,J;l$1,J;f	a1;U	a0;a3:
O(P)

TEXT ·Fn19625(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	I,T;A(M)(T),I;C	H,G;C	J,H;C$8557655,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn19626(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a0;R	F,a2;C	32(M),T
A	l1+12(FP),W
K$4,W,W;E	W,W;A(T)(W),I;C	M,F
A	l2+16(FP),G
A	l3+20(FP),H
C$8555279,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn19626(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn1973(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;K$24,G,J;E	J,J;A(I)(J),M;R	M,a0
C	F,m+0(FP)
C	H,64a;V$1,M,H;A	H,(I)(J);C F,8a;A G,16a;L ·gcasmFwdFn1939(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G;C	64a,I;A	F,(G)(I);a0:
O(P)
a1:
O(P)

TEXT ·Fn19791(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;R	F,a1
A	l0+8(FP),G
E	G,H;X(I)(H),H;R	H,a0;K$1,G,J;V$1,F,M
A	l1+12(FP),T
U	a6;a0:C	Y,H
A	l1+12(FP),J
U	a4;a1:C	Y,G;a2:N	G,a3
A	l0+8(FP),H
K	H,F,H;E	H,H;X(I)(H),I;Q$46,I;AA	NE,H;Q$0,I;AA	NE,I;y	I,H,G;a3:C	G,F
A F,r0+16(FP)
O(P)
a4:E	J,J;X(I)(J),J;V	J,H,H;C	H,G;U	a2;a5:K$1,J,J;V$1,M,M;a6:E	T,W;X(I)(W),W;Q	W,H;f	a7;R	W,a7;R	M,a7;E	J,H;X(I)(H),H;K$1,T,T;N	H,a5;C	Y,H;a7:C	T,J;U	a4

TEXT ·Fn19815(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a2
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C$9120913,G;C$417,I;C$8520313,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$11,G;C$786690,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(F),I;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn19834(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
N	I,a0;C	Y,G;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,l3+20(FP)
C$27911152,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19854(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;N	F,a1;C	Y,G;U	a4;a1:C	F,G;C$1,I;C	I,J
A	l2+16(FP),M
A	l3+20(FP),T
C	H,F
A	l1+12(FP),H
C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn19845(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:Q$0,F;AA	GT,G;a4:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn19835(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
N	I,a0;C	Y,G;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
C$27911104,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19854(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;N	F,a1;C	Y,G;U	a4;a1:C	F,G;C$2,I;C$1,J;C	H,F
A	l1+12(FP),H
C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn19846(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:Q$0,F;AA	GT,G;a4:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn19836(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
N	I,a0;C	Y,G;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,l3+20(FP)
C$27911200,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19854(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;N	F,a1;C	Y,G;U	a4;a1:C	F,G;C$3,I;C	Y,J
A	l2+16(FP),M
A	l3+20(FP),T
C	H,F
A	l1+12(FP),H
C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn19845(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:Q$0,F;AA	NE,G;a4:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn19891(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a1
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn19889(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),H
A	l0+8(FP),J
K$4,J,M;E	M,M;A(H)(M),G;R	G,a0;K$24,G,M;E	M,M;C$12236,T;A	T,(H)(M);a0:C$12237,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2
A	l0+8(FP),G
C$9131921,I;C$186,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn19895(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;E	G,M;A(J)(M),M;R	M,a0;E	M,M;X(J)(M),J;AW$3,J,a0
C	F,m+0(FP)
C$9132025,I;C$625,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn19935(SB),$80-12
D
C m+0(FP),F
Z(F),q;C$88,G;C$9126223,I;C$356,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$36,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$28,F,I;E	I,I;C$-4294967296,H;C	H,(G)(I);a0:
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn19970(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;Q$5,G;f	a1;K$24,I,G;E	G,G;A(H)(G),G;R	G,a1;K$16,G,I;E	I,I;A(H)(I),J;C$12263,M;Q	M,J;w	a0;E	G,J;A(H)(J),J;Q$2,J;An	a0;K$8,G,G;E	G,G;A	Y,(H)(G);a0:C$12263,G;A	G,(H)(I);a1:C$1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn20018(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;Q$1,G;w	a0;C$1,F;U	a3;a0:
C	F,m+0(FP)
C	32(F),G;E	I,I;A(G)(I),G;A	G,36a;C F,8a;L ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;C	32(G),G;R	F,a1;K$24,F,I;E	I,I;C$12288,H;A	H,(G)(I);a1:A	36a,I;K$24,I,I;E	I,I;A	F,(G)(I);R	F,a2;C$1,F;U	a3;a2:C	Y,F;a3:
A F,r0+24(FP)
O(P)
a4:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn20146(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$376,G;C$9126805,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24403520,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$16,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20148(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:
C	F,m+0(FP)
C$376,I;C$9126805,H;C$44,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a3;N	F,a1;C	Y,F;U	a2;a1:C	32(M),G;K$100,F,I;E	I,I;K$128,F,H;A	H,(G)(I);a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20150(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$376,G;C$9126805,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24403520,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$24,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20152(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$376,G;C$9126805,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24403520,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$32,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20160(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;E	G,M;X(J)(M),J;AN$2,J,$6,J;y$14,J,J;K$2,J,J;Q	J,H;w	a0;C	Y,F;U	a1;a0:
A	H,l2+16(FP)
K$16,G,J;C	I,G;C	J,I;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
A	l2+16(FP),F
a1:
A F,r0+24(FP)
O(P)

TEXT ·Fn20164(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$904,G;C$9126598,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24404032,M;A	M,(I)(H);K$4,F,H;E	H,H;C$16,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20168(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$904,G;C$9126598,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24404032,M;A	M,(I)(H);K$4,F,H;E	H,H;C$24,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20170(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$904,G;C$9126598,I;C$28,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24404032,M;A	M,(I)(H);K$4,F,H;E	H,H;C$32,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20208(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
R	T,a0;C$12432,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20206(SB)
C	m+0(FP),W
A	40(W),W;N	W,a1
O(P)
a0:C$12492,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20207(SB)
C	m+0(FP),W
A	40(W),W;R	W,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn20336(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$392,G;C$9126909,I;C$25,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24415200,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$16,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20339(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$392,G;C$9126909,I;C$25,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24415200,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$24,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20340(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$392,G;C$9126909,I;C$25,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24415200,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$32,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20344(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$928,G;C$9126702,I;C$23,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24415608,M;A	M,(I)(H);K$4,F,H;E	H,H;C$16,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20347(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$928,G;C$9126702,I;C$23,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24415608,M;A	M,(I)(H);K$4,F,H;E	H,H;C$24,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20348(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$928,G;C$9126702,I;C$23,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24415608,M;A	M,(I)(H);K$4,F,H;E	H,H;C$32,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20383(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
R	T,a0;C$12720,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20206(SB)
C	m+0(FP),W
A	40(W),W;N	W,a1
O(P)
a0:C$12721,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20207(SB)
C	m+0(FP),W
A	40(W),W;R	W,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn20398(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$80,G,H;E	H,H;X(I)(H),H;AW$2,H,a0;E	G,H;C(I)(H),H;K$160,G,J;E	J,J;C	H,(I)(J);K$8,G,H;E	H,H;C(I)(H),H;K$168,G,J;E	J,J;C	H,(I)(J);a0:K$240,G,G;E	G,G;A	Y,(I)(G);C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20441(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$240,G;C$9126961,I;C$25,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$108,F,I;E	I,I;C$24430032,H;A	H,(G)(I);K$16,F,I;E	I,I;C$-1,H;A	H,(G)(I);K$4,F,I;E	I,I;C$51539607560,H;C	H,(G)(I);K$12,F,I;E	I,I;C$16,H;A	H,(G)(I);E	F,I;X(G)(I),H;C$225,J;y	J,H,H;Z	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20448(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$776,G;C$9126754,I;C$25,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,H;U	a1;a0:A	F,68a;C	32(J),I;K$20,F,H;E	H,H;C$-1,M;A	M,(I)(H);E	F,H;C$6,M;A	M,(I)(H);K$8,F,H;E	H,H;C$-4294967284,M;C	M,(I)(H);K$204,F,H;E	H,H;C$24430184,M;A	M,(I)(H);K$4,F,H;E	H,H;C$16,M;A	M,(I)(H);K$52,F,H;E	H,H;X(I)(H),M;AR$2,M,M;Z	M,(I)(H);C	J,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$200,H,J;E	J,J;A	F,(I)(J);a1:C	H,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20454(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$416,G;C$9122646,I;C$80,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$112,F,I;E	I,I;C$24430440,H;A	H,(G)(I);K$56,F,I;E	I,I;C$65537,H;A	H,(G)(I);K$64,F,I;E	I,I;C$16,H;A	H,(G)(I);K$60,F,I;E	I,I;C$32,H;A	H,(G)(I);K$68,F,I;E	I,I;C$1,H;A	H,(G)(I);K$80,F,I;E	I,I;X(G)(I),H;AR$1,H,H;Z	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2046(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;V$8,G,G;E	G,G;A(J)(G),G;E	G,M;A(J)(M),M;E	I,I;A	M,(J)(I);K$16,G,I;E	I,I;C(J)(I),I;CBNZ	I,a0;C$32,F;U	a1;a0:C$8,F;a1:K	G,F,G;E	G,G;C(J)(G),G;E	H,I;A	G,(J)(I);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn20472(SB),$80-52
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C l5+32(FP),T
A l6+40(FP),W
Z(F),q;C$520,G;C$9125554,I;C$30,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;R	F,a1;C	32(J),I
C	l5+32(FP),G
AW$9,G,a0;K$80,F,H;E	H,H;X(I)(H),M;AR$64,M,M;Z	M,(I)(H);a0:K$112,F,H;E	H,H
A	l6+40(FP),M
A	M,(I)(H);K$56,F,H;E	H,H
A	l1+12(FP),M
A	M,(I)(H);K$64,F,H;E	H,H
A	l4+24(FP),M
AN$3,M,$29,M;A	M,(I)(H);K$60,F,H;E	H,H
A	l2+16(FP),M
AN$3,M,$29,M;A	M,(I)(H);K$68,F,H;E	H,H
A	l3+20(FP),M
AN$3,M,$29,M;A	M,(I)(H);K$80,F,H;E	H,H;X(I)(H),M;AN$3,G,$29,T;y$32,T,T;AR	M,T,M;AR$1,M,M;Z	M,(I)(H)
A	l0+8(FP),G
R	G,a2;A	F,68a;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;A	68a,H;K$120,H,J;E	J,J;A	F,(I)(J);C	H,F;U	a2;a1:C	Y,F;a2:
A F,r0+48(FP)
O(P)
a3:C	Y,F
A F,r0+48(FP)
O(P)

TEXT ·Fn20533(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),J;K$92,G,M;E	M,M;A(J)(M),M;R	M,a0
C	F,m+0(FP)
K$88,G,M;E	M,M;C	M,64a;A(J)(M),G;C$9125473,I;C$145,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),M;N	M,a1;C	32(J),F;C	64a,G;C	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn20577(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$152,G;C$9120355,I;C$192,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$152,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20588(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$296,G;C$9120355,I;C$193,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$296,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2060(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;N	I,a0
A	H,l2+16(FP)
V$8,G,I;E	I,I;C	I,64a;A(J)(I),G;C F,8a;A G,16a;L ·Fn1973(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),H;C	64a,J;A(H)(J),G
A	l2+16(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn1961(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
O(P)
a0:C	·_consts+192(SB),M;A(J)(M),G;C$9029339,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1920(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn20625(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;C	J,64a;K$16,G,G;C	Y,I;C$76,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l0+8(FP),J
K$8,J,M;E	M,M;C$1167088121787636990,T;C	64a,W;C	T,(W)(M);E	J,J;C$-1167088121787636991,M;C	M,(W)(J);C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2064(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;V$8,G,H;E	H,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·Fn1973(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),J;C	64a,M;A(J)(M),M;E	M,M
A	l1+12(FP),T
K$8,T,W;E	W,W;X(J)(W),W;A(J)(M),G;Q$10,W;f	a0;E	T,M;A(J)(M),J;K$8,J,I;U	a1;a0:C	T,I;a1:C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1956(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn2065(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;V$8,G,M;E	M,M;A(J)(M),M;E	M,M;K$8,I,T;E	T,T;X(J)(T),T;A(J)(M),G;Q$10,T;f	a0;E	I,M;A(J)(M),J;K$8,J,I;a0:
C	F,m+0(FP)
Q$0,H;AA	NE,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1945(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:
A F,r0+24(FP)
O(P)

TEXT ·Fn20671(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn20670(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C$9118877,I;C$144,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn20672(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Aa$3,I;f	a0;C	Y,F;U	a3;a0:C	32(F),H;K$144,G,J;E	J,J;A(H)(J),J;N	J,a1;C	Y,F;U	a3;a1:AW$0,I,a2;K$148,G,G;E	G,G;A(H)(G),G;N	G,a2;C	Y,F;U	a3;a2:C$1,F;a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn20719(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Aa$7,I;w	a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$80,G,G;A	G,68a;C$128,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
C	m+0(FP),F
A	l0+8(FP),G
A	68a,I;a0:C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn20716(SB)
O(P)

TEXT ·Fn20723(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$96,G;C$9120449,I;C$287,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$96,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20731(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$112,G;C$9120449,I;C$294,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$112,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20740(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$112,G;C$9120449,I;C$301,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$112,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20746(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$112,G;C$9120449,I;C$307,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$112,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20752(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$216,G;C$9120449,I;C$313,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$216,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20761(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$216,G;C$9120449,I;C$320,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$216,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20767(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$216,G;C$9120449,I;C$327,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$216,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20773(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$216,G;C$9120449,I;C$334,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$216,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20792(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$400,G;C$9120309,I;C$528,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$400,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2080(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$8,F,F;E	F,F;A(H)(F),F;K$8,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn20828(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;K$392,G,T;E	T,T;A(M)(T),T;N	T,a0;C	Y,F;U	a3;a0:N	J,a1;C$1,F;U	a2;a1:
C	F,m+0(FP)
A	H,l2+16(FP)
A	J,l3+20(FP)
C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn20784(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a4;C	32(J),M
A	l2+16(FP),H
A	l3+20(FP),J
a2:R	H,a3;E	H,G;A	J,(M)(G);a3:
A F,r0+24(FP)
O(P)
a4:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn20862(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$24,I,H;E	H,H;C(F)(H),H;K$24,G,J;E	J,J;C	H,(F)(J);K$16,I,H;E	H,H;C(F)(H),H;K$16,G,J;E	J,J;C	H,(F)(J);K$8,I,H;E	H,H;C(F)(H),H;K$8,G,J;E	J,J;C	H,(F)(J);E	I,I;C(F)(I),I;E	G,G;C	I,(F)(G)
O(P)

TEXT ·Fn20897(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Aa$3,I;f	a0;C	Y,F;U	a3;a0:C	32(F),H;K$128,G,J;E	J,J;A(H)(J),J;N	J,a1;C	Y,F;U	a3;a1:AW$0,I,a2;K$140,G,G;E	G,G;A(H)(G),G;N	G,a2;C	Y,F;U	a3;a2:C$1,F;a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn20930(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24450784,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20937(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24450888,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20939(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24450940,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2094(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$8,F,F;E	F,F;A(H)(F),F;K$32,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn20941(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24450992,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20942(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451044,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20943(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451096,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20944(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451148,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20945(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451200,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20946(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451252,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20947(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451304,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20948(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451356,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20950(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451408,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20951(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451460,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20952(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451512,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20953(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451564,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20955(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451616,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20956(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451668,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20957(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451720,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20958(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451772,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20959(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451824,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20960(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451876,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20961(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451928,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20962(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24451980,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20963(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452032,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20964(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452084,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20965(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452136,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20966(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452188,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20967(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452240,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20968(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452292,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20969(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452344,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20970(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452396,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20971(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452448,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20972(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452500,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20973(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452552,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20974(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452604,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20975(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452656,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20976(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452708,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20977(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452760,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20978(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452812,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20979(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452864,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20980(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452916,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20981(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24452968,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20982(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453020,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20983(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453072,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20984(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453124,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20985(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453176,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20986(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453364,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20987(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453416,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20988(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453468,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20989(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453520,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20990(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453572,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20991(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453624,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20992(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453676,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20993(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453728,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20994(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453780,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20995(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453832,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20996(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453884,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20997(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453936,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20998(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24453988,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn20999(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454040,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21001(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454092,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21002(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454144,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21003(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454196,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21004(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454248,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21005(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454300,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21006(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454352,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21007(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454404,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21008(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454456,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21009(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$272,G;C$9118978,I;C$165,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24454508,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21018(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$32,G,G;E	G,G;K$260,I,I;E	I,I;A(H)(I),I;K$12,I,I;E	I,I;A(H)(I),I;A(H)(G),G;AW$2,G,a0;Q$1172,I;AA	EQ,G;Q$408,I;AA	EQ,I;AR	I,G,F
A F,r0+16(FP)
O(P)
a0:Q$1172,I;AA	NE,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21057(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$12,G;C$9119092,I;C$66,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$4,F,I;E	I,I;C$24454752,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21061(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$12,G;C$9119092,I;C$66,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$4,F,I;E	I,I;C$24454780,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21068(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$268,G;C$9119035,I;C$73,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24455344,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21075(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$268,G;C$9119035,I;C$73,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$260,F,I;E	I,I;C$24455416,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2108(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$8,I,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn1994(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$776,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn21083(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;K$16,G,G;C F,8a;A G,16a;L ·gcasmFwdFn18937(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn18028(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),M
K$40,M,M;E	M,M;A(J)(M),G;C$9118415,I;C$1147,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),G
C$9118415,I;C$1148,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn2116(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$8,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;K$16,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn2131(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$8,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;K$12,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn2132(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$8,F,F;E	F,F;A(H)(F),F;E	F,F;A(H)(F),F;K$12,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;Q$0,F;C$2,F;C$3,I;t	NE,F,I,F;A	F,(H)(G)
O(P)

TEXT ·Fn2135(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$8,I,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn2016(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$776,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn21463(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;U	a1;a0:K$8,G,G;a1:E	G,H;A(I)(H),H;R	H,a2;Q$42,H;f	a0;K$4,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21471(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$40,G;C$9129468,I;C$98,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a4;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:K$16,F,H;E	H,H;A	Y,(G)(H);E	F,H;A	I,(G)(H);U	a3;a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21504(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	I,a0;C	Y,F;U	a2;a0:N	G,a1;C	Y,F;U	a2;a1:
C	F,m+0(FP)
C	32(F),J;K$4,I,M;E	M,M;A(J)(M),T;K$1,T,T;A	T,(J)(M);K$8,G,M;E	M,M;A	I,(J)(M);K$4,G,M;E	M,M;A(J)(M),G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn18404(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a3;a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn21510(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9284550,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18409(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn21511(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9284550,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18408(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn21513(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9286569,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18409(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn21514(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9286569,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18408(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn21516(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9186290,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18409(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn21517(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9186290,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18405(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18408(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18407(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn2162(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$8,I,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn1999(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$776,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn21670(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$76,G;C$9131015,I;C$351,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$72,F,I;E	I,I;C$1,H;A	H,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21680(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$40,G;C$9126502,I;C$197,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:K$16,F,H;E	H,H;C$1,J;A	J,(G)(H);K$8,F,H;E	H,H;A	I,(G)(H);a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21696(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$40,G;C$9126375,I;C$161,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:K$16,F,H;E	H,H;C$1,J;A	J,(G)(H);K$8,F,H;E	H,H;A	I,(G)(H);a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21709(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$48,G;C$9126436,I;C$52,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$44,F,I;E	I,I;A	Y,(G)(I);K$36,F,I;E	I,I;C	Y,(G)(I);E	F,I;A	Y,(G)(I);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21717(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$12,G;C$9126335,I;C$51,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:K$4,F,H;E	H,H;C	Y,(G)(H);E	F,H;A	I,(G)(H);a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn21724(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$12,G;C$9126541,I;C$100,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a4;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:K$8,F,H;E	H,H;A	Y,(G)(H);E	F,H;A	I,(G)(H);U	a3;a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2185(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$80,F,F;E	F,F;A(H)(F),F;K$4,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;E	F,F;C	F,(H)(G)
O(P)

TEXT ·Fn21863(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),J;K$4,G,M;E	M,M;A(J)(M),T;V$1,T,W;A	W,(J)(M);Q$1,T;AY	a0
C	F,m+0(FP)
C$9121610,I;C$61,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn21865(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$8,G;C$9121610,I;C$36,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a4;R	F,a2;C	32(J),G;K$4,F,I;E	I,I;C$1,H;A	H,(G)(I)
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:E	F,H;A	I,(G)(H);U	a3;a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2187(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;A	I,64a;V$80,I,G;A	G,68a;C F,8a;A G,16a;L ·gcasmFwdFn1984(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3;C	32(F),J;A	68a,M;E	M,M;A	64a,T;V$4,T,W;E	W,W;X(J)(W),W;A(J)(M),G;Q$1,W;f	a1;V$32,T,M;E	M,M;C(J)(M),M;C	·_consts+200(SB),W;C	M,(J)(W);V$40,T,M;E	M,M;C(J)(M),M;C	·_consts+208(SB),W;C	M,(J)(W);V$48,T,M;E	M,M;C(J)(M),M;C	·_consts+216(SB),W;C	M,(J)(W);V$56,T,M;E	M,M;C(J)(M),M;C	·_consts+224(SB),W;C	M,(J)(W);V$64,T,M;E	M,M;C(J)(M),M;C	·_consts+232(SB),W;C	M,(J)(W);V$72,T,M;E	M,M;C(J)(M),M;C	·_consts+240(SB),W;C	M,(J)(W);V$24,T,M;E	M,M;C(J)(M),M;C	·_consts+248(SB),W;C	M,(J)(W);V$16,T,M;E	M,M;C(J)(M),M;C	·_consts+256(SB),W;C	M,(J)(W);V$8,T,M;E	M,M;A(J)(M),M;C	·_consts+264(SB),T;A	M,(J)(T);C$1263,I;U	a2;a1:C$1262,I;a2:C	I,H
A	l1+12(FP),I
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn1988(SB)
C	m+0(FP),J
A	40(J),J;R	J,a4;a3:
O(P)
a4:
O(P)

TEXT ·Fn2189(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$80,F,F;E	F,F;A(H)(F),F;K$8,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn21907(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$8,G,G;C$32,I;C F,8a;S(G,I),16a;L ·Fn18832(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),J
A	l0+8(FP),M
K$4,M,M;E	M,M;A(J)(M),G;C$9121993,I;C$548,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),G
C$9121993,I;C$549,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn2192(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$80,I,G;C F,8a;A G,16a;L ·gcasmFwdFn2011(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$776,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn21996(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$4,I;w	a0;C	Y,H;U	a2;a0:C	32(F),I;E	G,G;A(I)(G),H;K$88,H,J;E	J,J;A(I)(J),J;y$61440,J,J;Q$4096,J;w	a1;C	Y,H;U	a2;a1:A	Y,(I)(G);a2:C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22013(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$12,G,G;C$96,I;C F,8a;S(G,I),16a;L ·Fn18832(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),J
A	l0+8(FP),M
K$8,M,M;E	M,M;A(J)(M),G;C$9122042,I;C$430,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),G
C$9122042,I;C$431,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn22037(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$360,G;C$9127607,I;C$51,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$232,F,I;K$236,F,H;E	H,H;C	Y,(G)(H);E	I,I;C$16842816,H;A	H,(G)(I);K$244,F,I;E	I,I;C	Y,(G)(I);K$252,F,I;E	I,I;C	Y,(G)(I);K$260,F,I;E	I,I;C	Y,(G)(I);K$268,F,I;E	I,I;C	Y,(G)(I);K$276,F,I;E	I,I;C	Y,(G)(I);K$284,F,I;E	I,I;C	Y,(G)(I);K$292,F,I;E	I,I;A	Y,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22038(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$360,G;C$9127607,I;C$67,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$360,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22047(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$184,G;C$9127607,I;C$51,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;R	F,a0;C	32(J),G;K$120,F,I;K$124,F,H;E	H,H;C	Y,(G)(H);E	I,I;C$16842784,H;A	H,(G)(I);K$132,F,I;E	I,I;C	Y,(G)(I);K$140,F,I;E	I,I;C	Y,(G)(I);K$148,F,I;E	I,I;A	Y,(G)(I);U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22048(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$184,G;C$9127607,I;C$67,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$184,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2206(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	G,H;C$10429760,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13406(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$28088176,G;C$8846784,I;C$8,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;Q$0,F;AA	NE,J;E	J,H
C	m+0(FP),F
C$9280733,G;C$17,I;C$1,J
A	l1+12(FP),M
C F,8a;S(G,I),16a;C H,24a;S(J,M),32a;L ·gcasmFwdFn11936(SB);A 40a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2207(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	G,H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13408(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),I;C	·_consts+272(SB),H;A(I)(H),G;R	G,a2;C F,8a;A G,16a;L ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(F),I;C	·_consts+272(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22106(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$256,G;C$9120172,I;C$73,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$256,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22118(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C$144,G;C$9119813,I;C$82,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;N	F,a0;C	Y,F;U	a1;a0:A	F,68a;C	F,G
A	l0+8(FP),I
C$144,H;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22143(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a1;a0:C	32(F),I;K$12,G,G;E	G,G;A(I)(G),G;AN$1,G,$1,G;a1:R	G,a4
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C$9130260,G;C$1021,I;C$8464291,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C$57,G;C$183,I;C	Y,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn17930(SB)
C	m+0(FP),M
A	40(M),M;R	M,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22211(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C$48,G;C$9129765,I;C$62,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),G;K$8,F,I;E	I,I;A	Y,(G)(I);E	F,I
A	l0+8(FP),H
A	H,(G)(I);K$16,F,I;E	I,I;C$2147483647,H;A	H,(G)(I);a0:
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn22306(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	Y,F;U	a3;a0:C	32(F),J;K$336,G,M;E	M,M;A(J)(M),M;N	M,a1;C	Y,F;U	a3;a1:K$16,G,T;E	T,T;X(J)(T),J;AW$0,J,a2;C	Y,F;U	a3;a2:
C	F,m+0(FP)
C	M,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a4;a3:
A F,r0+24(FP)
O(P)
a4:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn22361(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C$532,G;C$9129973,I;C$176,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a4;R	F,a2;C	32(J),G
A	l0+8(FP),I
N	I,a0;C	Y,I;U	a1;a0:K$4,I,I;E	I,I;A(G)(I),I;a1:E	F,H;A	I,(G)(H);U	a3;a2:C	Y,F;a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn22399(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$4,G,M;E	M,M;A(J)(M),G;C$9129874,I;C$198,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),I
A	l0+8(FP),H
K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn18459(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$8,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn21866(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C$9129874,I;C$201,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn22402(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9324027,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18468(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18471(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18470(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn22405(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9274984,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18468(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18471(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18470(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn22407(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9388296,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18468(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18471(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18470(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn22409(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	Y,J;U	a1;a0:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),J;a1:
C	F,m+0(FP)
C	J,G;C$9324086,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18468(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	J,F;C F,8a;A G,16a;L ·gcasmFwdFn18471(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;A	F,64a;C	I,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn18470(SB)
C	m+0(FP),I
A	40(I),I;R	I,a4;a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:A	64a,F;a5:
A F,r0+16(FP)
O(P)

TEXT ·Fn22418(SB),$128-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),c;E	G,k;A(c)(k),k;K$576,G,g;E	g,g;A(c)(g),g;K$264,G,z;E	z,z;A(c)(z),T;K$304,G,z;E	z,z;A(c)(z),W;K$8,G,c;C	k,G;C	I,d;C	H,j;C	g,I;C	J,H;C	M,J;C	c,M;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;A j,48a;L ·gcasmFwdFn20680(SB);A 56a,F
C	m+0(FP),c
A	40(c),c;R	c,a0;C	Y,F
A F,r0+32(FP)
O(P)
a0:
A F,r0+32(FP)
O(P)

TEXT ·Fn22449(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:C	32(F),M;K$16,G,T;E	T,T;X(M)(T),M;AW$0,M,a1;C	Y,F;U	a2;a1:
C	F,m+0(FP)
C	T,64a;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn22437(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a3;C	32(M),G;C	64a,I;X(G)(I),H;AR$2,H,H;Z	H,(G)(I);a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn22569(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),T;K$332,G,W;E	W,W;A(T)(W),W;R	W,a0;Q	W,M;w	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
K$8,G,W;E	W,W;A(T)(W),T;C	J,G;C	H,J;C	I,H;C	M,I;C	T,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn22564(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;N	T,a2;a1:
A F,r0+32(FP)
O(P)
a2:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn22572(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	Y,G;U	a5;a0:C	32(F),J;K$328,G,M;E	M,M;A(J)(M),J;N	J,a1;C	Y,G;U	a5;a1:
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
C	M,64a;C F,8a;A G,16a;L ·gcasmFwdFn22573(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;N	F,a2;C	Y,G;U	a5;a2:C	32(I),J;C	64a,M;A(J)(M),G;C	I,F
A	l1+12(FP),I
A	l2+16(FP),H
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a4;a3:C	Y,F
A F,r0+24(FP)
O(P)
a4:Q$0,F;AA	NE,G;a5:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn22598(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,H,J;E	J,J;E	H,H;A(M)(H),H;n	56(F),(T,W);A(M)(J),J;l	W,H;AB	a3;K	H<<4,T,H;n(H),(H,r);C	Ty2(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;C	J,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn2273(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,J;A	J,80(F);E	J,T;A	I,(M)(T);C	·_consts+160(SB),T;A(M)(T),I;C$8581527,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn2270(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn22756(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
R	T,a0;C$15512,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20206(SB)
C	m+0(FP),W
A	40(W),W;N	W,a1
O(P)
a0:C$15513,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn20207(SB)
C	m+0(FP),W
A	40(W),W;R	W,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn22779(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$24,I,H;E	H,H;C(F)(H),H;K$24,G,J;E	J,J;C	H,(F)(J);K$16,I,H;E	H,H;C(F)(H),H;K$16,G,J;E	J,J;C	H,(F)(J);K$8,I,H;E	H,H;C(F)(H),H;K$8,G,J;E	J,J;C	H,(F)(J);E	I,I;C(F)(I),I;E	G,G;C	I,(F)(G)
O(P)

TEXT ·Fn22997(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
C	32(F),H;E	G,J;A(H)(J),G;K$17,G,J;E	J,J;X(H)(J),J;C$144,M;Aa	M,J;w	a1
C	F,m+0(FP)
C F,8a;A G,16a;C I,24a;L ·gcasmFwdFn22916(SB)
C	m+0(FP),H
A	40(H),H;R	H,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;C$4,J;AQ	J,(H)(F);E	G,F;C	I,(H)(F)
O(P)

TEXT ·Fn23042(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,M;E	M,M;A	H,(J)(M);C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn22929(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(J)
A F,r0+24(FP)
O(P)

TEXT ·Fn23107(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C	J,M;C	H,J;C$1,H;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn23101(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;N	W,a2;N	F,a0;C	32(T),H
A	l0+8(FP),G
K$87,G,J;E	J,J;X(H)(J),H;N	H,a1;C	Y,F;U	a3;a0:
A	l0+8(FP),G
a1:C	F,I;C	T,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn22912(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a3;a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:
A F,r0+24(FP)
O(P)

TEXT ·Fn23167(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$72,G,H;E	H,H;A(I)(H),G;K$20,G,H;E	H,H;A(I)(H),I;A	I,52a;C F,8a;A G,16a;L ·gcasmFwdFn22906(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;A	52a,G;K$228,G,H;E	H,H;A(I)(H),H;K$16,H,H;E	H,H;C(I)(H),I;CBNZ	I,a1;C F,8a;A G,16a;L ·gcasmFwdFn22970(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn23229(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$148,G,M;E	M,M;C$2,T;Z	T,(J)(M);K$36,G,M;E	M,M;C$787,T;A	T,(J)(M);C$9058580,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn22915(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G
A	l0+8(FP),I
K$150,I,I;E	I,I;Z(G)(I),G;Q$0,G;C$1,G;C$787,I;t	GE,G,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn23289(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn23008(SB)
C	m+0(FP),I
A	40(I),H;R	H,a0;C	Y,F
C F,r0+16(FP)
O(P)
a0:C	32(I),G
A	l0+8(FP),I
K$20,I,H;E	H,H;A(G)(H),H;K$36,H,H;E	H,H;E(G)(H),H;K$116,I,J;E	J,J;A(G)(J),J;K$4,J,M;E	M,M;E(G)(M),M;K$40,I,I;E	I,I;A(G)(I),I;K$56,J,J;E	J,J;A(G)(J),G;V$1,M,J;V	G,I,G;A	G,G;MADD	H,G,J,F
C F,r0+16(FP)
O(P)

TEXT ·Fn23293(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),H;E	H,J;X(I)(J),M;R	M,a0;Z	Y,(I)(J);K$32,G,J;E	J,J;A(I)(J),I;Q$2,I;An	a0
C	F,m+0(FP)
C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn23221(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn23320(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$4,G,J;E	J,J;A(H)(J),J;E	G,M;A(H)(M),M;K$4,J,J;E	J,J;A	M,(H)(J);C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn22948(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;N	F,a1;C	H,F
A	l0+8(FP),G
C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn22947(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn23335(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),W;K$16,G,d;E	d,d;E	I,j;A(W)(d),d;A(W)(j),W;N	W,a0
A	H,l2+16(FP)
A	J,l3+20(FP)
A	d,76a;C	j,80a;C	T,G;C	M,I;C	d,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn23281(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),M;C	80a,T;C$1,W;A	W,(M)(T)
A	l2+16(FP),H
A	l3+20(FP),J
A	76a,d;a0:C	J,G;C	H,I;C	d,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn23267(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a1
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn23345(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,T;A	T,80(F);E	T,W;A	I,(M)(W);C	H,G;C	J,I;C$8635152,H;C	T,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn22878(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn23346(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$20,G,H;E	H,H;A(J)(H),G;K$40,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn23349(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$20,G,H;E	H,H;A(J)(H),G;K$52,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn23351(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$20,G,H;E	H,H;A(J)(H),G;K$60,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn23353(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$20,G,H;E	H,H;A(J)(H),G;K$72,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn23405(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn23400(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;N	F,a0;C	32(H),F
A	l0+8(FP),G
K$16,G,I;E	I,I;C(F)(I),H;K$1,H,J;C	J,(F)(I);K$4,G,G;E	G,G;A(F)(G),G;K	H,G,G;E	G,G
A	l1+12(FP),I
Z	I,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn23529(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,J;X(H)(J),J;Q$169,J;f	a0;K$16,G,G;E	G,G;A(H)(G),G;K$2,I,I;E	I,I;X(H)(I),J;Q	G,J;An	a0;K$1,J,G;Z	G,(H)(I);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2353(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
A l3+28(FP),J
C	32(F),I;E	G,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn9324(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;A	F,60a;C	I,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C	32(I),G;C	64a,I;A	60a,H;A	H,(G)(I);K$4,H,I;E	I,I;A(G)(I),I;y$64,I,I
A	l0+8(FP),H
K$8,H,H;E	H,H;Q$0,I;C$6,I;C$262,J;t	NE,I,J,I;A	I,(G)(H);C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn23558(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
Z(F),q;Q$1,I;w	a0;C	32(F),T;E	G,W;A(T)(W),W;K$16,W,W;E	W,W;A(T)(W),W;K	I<<4,W,W;K$4,W,W;E	W,W;A(T)(W),W;K$9,W,W;E	W,W;X(T)(W),T;R	T,a0
C	F,m+0(FP)
C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn23638(SB)
C	m+0(FP),T
A	40(T),T;N	T,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn23562(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	I,a1;C	32(F),H;K$528,G,J;E	J,J;A(H)(J),J;N	J,a0;K$24,I,J;E	J,J;A(H)(J),M;V$1,M,T;A	T,(H)(J);Q$1,M;f	a1;a0:
C	F,m+0(FP)
C F,8a;S(G,I),16a;L ·gcasmFwdFn22849(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn23672(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,J;X(H)(J),J;Q$172,J;f	a0;K$7,I,J;E	J,J;X(H)(J),J;AW$0,J,a0
C	F,m+0(FP)
K$24,G,J;E	J,J;A(H)(J),G;K$44,I,J;E	J,J;A(H)(J),I;C F,8a;S(G,I),16a;L ·gcasmFwdFn23674(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn23778(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),G;K$4,I,H;E	H,H;A(G)(H),J;AW$12,J,a0;K$20,I,I;E	I,I;A(G)(I),I;K$7,I,I;E	I,I;X(G)(I),I;AW$5,I,a0;AR$64,J,I;A	I,(G)(H);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn23800(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),T;E	H,W;A(T)(W),W;K$16,W,W;E	W,W;AL(T)(W),W;y$63,W,W;n	·_consts+1344(SB),(d,j);K	d,W,W;E	W,W;X(T)(W),W;K	W<<2,j,W;E	W,W;A(T)(W),I;C$-1,H;C$1,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn22991(SB)
C	m+0(FP),T
A	40(T),T;R	T,a0
O(P)
a0:
O(P)

TEXT ·Fn23851(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),I;E	G,H;A(I)(H),G;K$17,G,H;E	H,H;X(I)(H),H;C$144,J;Aa	J,H;w	a0
C	F,m+0(FP)
A	G,52a;C F,8a;A G,16a;L ·gcasmFwdFn22918(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;A	52a,G;a0:K$16,G,F;E	F,F;C$8,H;AQ	H,(I)(F);E	G,F;C$4614256656552045848,G;C	G,(I)(F)
O(P)
a1:
O(P)

TEXT ·Fn23878(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),J;K$16,J,M;E	M,M;AQ(H)(M),M;AW$31,M,a0;K$8,J,F;E	F,F;A(H)(F),F;U	a1;a0:
C	F,m+0(FP)
C$24,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),H;a1:R	F,a2;K$8,F,F;E	F,F;C$1,G;C	G,(H)(F);a2:
O(P)
a3:
O(P)

TEXT ·Fn23884(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),J;K$16,J,M;E	M,M;AQ(H)(M),M;AW$31,M,a0;K$8,J,F;E	F,F;A(H)(F),F;U	a1;a0:
C	F,m+0(FP)
C$24,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),H;a1:K$8,F,F;E	F,F;C(H)(F),G;K$1,G,G;C	G,(H)(F)
O(P)
a2:
O(P)

TEXT ·Fn23888(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),J;K$16,J,M;E	M,M;AQ(H)(M),M;AW$31,M,a0;K$8,J,F;E	F,F;A(H)(F),F;U	a1;a0:
C	F,m+0(FP)
C$24,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),H;a1:K$16,F,F;E	F,F;C(H)(F),G;K$1,G,G;C	G,(H)(F)
O(P)
a2:
O(P)

TEXT ·Fn23958(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$20,G,H;E	H,H;A(I)(H),H;R	H,a0
C	F,m+0(FP)
E	G,H;A(I)(H),H;K$4,H,H;E	H,H;C	H,48a;A(I)(H),J;A	J,44a;A	Y,(I)(H);C F,8a;A G,16a;L ·gcasmFwdFn23952(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	48a,G;A	44a,I;A	I,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn24043(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$32,G,J;E	J,J;A(H)(J),H;K$1,I,M;Q	M,H;AY	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
C	J,64a;C F,8a;A G,16a;L ·gcasmFwdFn24012(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a2;N	F,a1;C	32(I),G;C	64a,I
A	l1+12(FP),H
A	H,(G)(I);C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24124(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$36,G,T;E	T,T;A	Y,(M)(T);K$28,G,T;E	T,T;A(M)(T),T;K$44,G,W;E	W,W;A(M)(W),H;K$32,G,J;C	T,G;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn24141(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:C	32(M),F
A	l1+12(FP),G
K$88,G,G;E	G,G;C(F)(G),G
A	l0+8(FP),I
E	I,H;C	G,(F)(H);K$32,I,G;E	G,G;C(F)(G),G;K$8,I,I;E	I,I;C	G,(F)(I)
O(P)

TEXT ·Fn24140(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;Q$0,J;Ac	a0
A	J,l3+20(FP)
C	32(F),M;C	M,80a;E	I,T;A(M)(T),T;K$4,I,W;E	W,W;C	W,72a;A(M)(W),M;K	M,T,G;C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	72a,J;C	80a,M;A(M)(J),T
A	l3+20(FP),W
K	T,W,T;A	T,(M)(J);a0:
O(P)

TEXT ·Fn24150(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;AW$31,I,a0;C	Y,G;U	a2;a0:C	32(F),H;K$52,G,G;E	G,G;A(H)(G),G;K$16,G,J;E	J,J;A(H)(J),J;Q	J,I;An	a1;C	Y,G;U	a2;a1:K$20,G,G;E	G,G;A(H)(G),G;K	I<<2,G,G;E	G,G;A(H)(G),G;K$16,G,G;E	G,G;A(H)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24151(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$60,G,J;E	J,J;X(H)(J),J;AW$3,J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C F,8a;A G,16a;L ·gcasmFwdFn24152(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a2;N	F,a1;C	32(I),H
A	l0+8(FP),G
A	l1+12(FP),I
a0:K$112,G,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24246(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$24,G,H;E	H,H;C	H,64a;K$72,G,J;E	J,J;X(I)(H),M;Z	M,63a;Z	Y,(I)(H);A(I)(J),G;A	Y,(I)(J);C F,8a;A G,16a;L ·gcasmFwdFn23062(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(I),G;C	64a,I;X	63a,H;Z	H,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24273(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;K$16,G,M;E	M,M;A	Y,(F)(M);K$8,G,M;E	M,M;C	Y,(F)(M);E	G,M;C	Y,(F)(M);K$24,G,M;E	M,M;A	I,(F)(M);K$28,G,I;E	I,I;A	J,(F)(I);K$20,G,G;E	G,G;A	H,(F)(G)
O(P)

TEXT ·Fn24274(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$16,G,J;E	J,J;A	Y,(F)(J);K$8,G,J;E	J,J;C	Y,(F)(J);E	G,J;C	Y,(F)(J);K$24,G,J;E	J,J;A	I,(F)(J);K$28,G,I;E	I,I;A	Y,(F)(I);K$20,G,G;E	G,G;A	H,(F)(G)
O(P)

TEXT ·Fn24278(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;R	G,a0;C	Y,F;U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$12,G,H;E	H,H;A(I)(H),H;K$8,G,J;E	J,J;A(I)(J),J;K	F,H,H;V	J,H,F;E	G,G;A(I)(G),G;N	G,a1
A F,r0+16(FP)
O(P)

TEXT ·Fn24339(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a0;AJ$1,I;w	a0;C	32(F),H;K$16,G,G;E	G,G;A(H)(G),G;R	G,a0;K$220,G,G;E	G,G;A(H)(G),G;Q	G,I;f	a0;C$1,F;U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn24399(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K	I<<4,G,G;K$224,G,I;E	I,I;C(H)(I),I;l$0,I;AY	a0;K$232,G,G;E	G,G;A(H)(G),G;Q$0,G;AA	GT,G;U	a1;a0:C$1,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24404(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;Q$1,I;f	a0;K$24,G,I;E	I,I;A(H)(I),I;N	I,a2;C$20,F;U	a1;a0:K$16,G,I;E	I,I;A(H)(I),I;N	I,a2;C$12,F;a1:K	G,F,G;E	G,G;A(H)(G),I;a2:C	I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24406(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$440,G,I;E	I,I;A(F)(I),H;AZ$14,H,a0;AR$16384,H,H;A	H,(F)(I);K$8,G,G;E	G,G;A(F)(G),G;R	G,a0;K$488,G,G;E	G,G;AL(F)(G),I;AR$4,I,I;AQ	I,(F)(G);a0:
O(P)

TEXT ·Fn24416(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$20,G,J;E	J,J;A	Y,(F)(J);K$12,G,J;E	J,J;C$16150,M;A	M,(F)(J);K$8,G,J;E	J,J;C$16149,M;A	M,(F)(J);K$4,G,J;E	J,J;C$16148,M;A	M,(F)(J);E	G,J;A	Y,(F)(J);K$16,G,J;E	J,J;A	H,(F)(J);K$64,G,H;E	H,H;A	I,(F)(H);K$68,G,G;E	G,G;X(F)(G),I;AR$2,I,I;Z	I,(F)(G)
O(P)

TEXT ·Fn24417(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1360(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24503(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;A	Y,(F)(I);E	G,I;C	Y,(F)(I);K$8,G,I;E	I,I;A	Y,(F)(I);K$24,G,I;E	I,I;A	Y,(F)(I);K$20,G,I;E	I,I;C$1048576,H;A	H,(F)(I);K$12,G,G;E	G,G;A	Y,(F)(G)
O(P)

TEXT ·Fn24512(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$4,G,J;E	J,J;A(H)(J),J;R	J,a0;E	G,M;A(H)(M),M;R	M,a0;n	56(F),(H,T);l	T,M;AB	a3;K	M<<4,H,H;n(H),(H,r);C	Ty4(SB),M;l	M,H;f	a2
C	F,m+0(FP)
A	G,l0+8(FP)
C(r),I;C	J,G;L(I)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),H
A	l0+8(FP),G
a0:K$8,G,F;E	F,F;A	Y,(H)(F);E	G,F;C	Y,(H)(F)
O(P)
a1:
O(P)
a2:C	H,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24515(SB),$48-12
D
C m+0(FP),F
C	32(F),H;C	·_consts+1368(SB),J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C$1,G;C$24,I;L(H)
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a0;C	32(H),G;K$4,F,I;K$12,F,H;E	H,H;A	Y,(G)(H);K$16,F,H;E	H,H;A	Y,(G)(H);E	I,I;C	Y,(G)(I);K$20,F,I;E	I,I;C$24,H;A	H,(G)(I);a0:
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24531(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;K$20,G,T;E	T,T;A	Y,(F)(T);K$12,G,T;E	T,T;A	M,(F)(T);K$8,G,M;E	M,M;A	J,(F)(M);K$4,G,J;E	J,J;A	H,(F)(J);E	G,H;A	Y,(F)(H);K$16,G,G;E	G,G;A	I,(F)(G)
O(P)

TEXT ·Fn24555(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1360(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24556(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);C	·_consts+1368(SB),J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty2(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),J;C	I,G;C	H,I;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24602(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn24597(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn25153(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	48a,G;A	Y,(F)(G)
A	l0+8(FP),G
K$36,G,G;E	G,G;X(F)(G),I;y$254,I,I;Z	I,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn24639(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1376(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24640(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1360(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24641(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1368(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24642(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1384(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24645(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;A	J,52a;V$16,J,M;A	M,80(F);V$4,J,J;E	J,J;A	I,(H)(J);C F,8a;S(G,I),16a;L ·gcasmFwdFn24631(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;A	52a,I;V$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn25180(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:A	52a,F;A	F,80(I)
O(P)

TEXT ·Fn24652(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$8,G,I;E	I,I;C	Y,(F)(I);K$32,G,I;E	I,I;Z	Y,(F)(I);K$16,G,I;K$28,G,H;E	H,H;C$4096,J;A	J,(F)(H);K$24,G,H;E	H,H;A	Y,(F)(H);E	I,I;C	Y,(F)(I);K$50,G,G;E	G,G;X(F)(G),I;y$252,I,I;AR$3,I,I;Z	I,(F)(G)
O(P)

TEXT ·Fn24653(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$8,G,I;E	I,I;C	Y,(F)(I);K$32,G,I;E	I,I;Z	Y,(F)(I);K$20,G,I;E	I,I;A(F)(I),H;R	H,a0;K$16,G,H;E	H,H;A(F)(H),H;E	H,H;Z	Y,(F)(H);a0:A	Y,(F)(I);K$50,G,G;E	G,G;X(F)(G),I;y$254,I,I;AR$1,I,I;Z	I,(F)(G)
O(P)

TEXT ·Fn24731(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	H,(M)(T);C	H,J;C	I,H;C$16283,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn24723(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn24733(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
N	I,a0;C$2,T;U	a2;a0:N	H,a1;C$2,T;U	a2;a1:
C	F,m+0(FP)
A	80(F),T;A	T,100a;V$16,T,T;A	T,80(F);C	I,G;C$-1,I;C	I,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn37913(SB);A 40a,F;A	100a,T
C	m+0(FP),W
A	T,80(W);Q$1,F;C$1,T;C$2,W;t	EQ,T,W,T;Q$0,F;t	NE,T,Y,T;a2:C	T,F
A F,r0+24(FP)
O(P)

TEXT ·Fn24736(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;C	J,64a;A(H)(J),G;R	G,a0;A	G,60a;K$16,G,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn24732(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),H;A	60a,G;C	64a,J;a0:C	·_consts+1360(SB),M;A(H)(M),H;n	56(F),(M,T);l	T,H;AB	a3;K	H<<4,M,H;n(H),(H,r);C	Ty4(SB),M;l	M,H;f	a2;C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	64a,G;A	Y,(F)(G)
O(P)
a1:
O(P)
a2:C	H,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24771(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$277,G,J;E	J,J;AL(H)(J),M;C$61439,T;y	T,M,M;AQ	M,(H)(J);C$7,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn24812(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),H
A	l0+8(FP),G
K$199,G,J;E	J,J;X(H)(J),H;AZ$1,H,a1;C$9,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn24812(SB)
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn24786(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;L ·gcasmFwdFn37763(SB)
C	m+0(FP),F
A	l0+8(FP),G
C$61,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),G
C	32(G),I
A	l0+8(FP),H
Q	H,F;w	a3;E	F,J;X(I)(J),J;V	H,F,M;N	J,a2;C	·_consts+1392(SB),J;A(I)(J),J;R	J,a1;E	J,T;A(I)(T),T;R	T,a0;A	M,84a;K$4,J,J;U	ac;a0:C	Y,F;U	a4;a1:C	Y,F;U	a4;a2:C	Y,F;U	a4;a3:C	Y,F;a4:N	F,a5;C	Y,F;U	a7;a5:E	F,H;X(I)(H),H;N	H,a6;C	Y,F;U	a7;a6:C	·_consts+1400(SB),H;A(I)(H),H;n	56(G),(J,M);l	M,H;AB	aa;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a9;C(r),I;C	F,H;C	G,F;C	H,G;L(I)
C	m+0(FP),I
A	40(I),I;N	I,a8;a7:
A F,r0+16(FP)
O(P)
a8:C	Y,F
A F,r0+16(FP)
O(P)
a9:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);aa:L	Tbnd(SB);ab:K$4,T,d;C	J,G
A	l0+8(FP),H
A	84a,M;C	W,T;C	d,J;ac:A	T,80a;A	J,76a;C	G,F;C	H,G;C	T,I;C	M,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn38000(SB);A 32a,F
C	m+0(FP),J
C	32(J),M;N	F,ad;A	84a,H;A	80a,T;K	T,H,T;E	T,W;X(M)(W),W;Q$61,W;f	ae;U	af;ad:A	84a,H;ae:A	76a,T;E	T,W;A(M)(W),W;N	W,ab;U	ag;af:K$1,T,F;C	J,G;C	M,I;U	a4;ag:C	J,G;C	M,I;C	Y,F;U	a4

TEXT ·Fn24790(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn25153(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),H
A	l0+8(FP),J
K$16,J,M;E	M,M;C	·_consts+1360(SB),T;A(H)(T),T;n	56(F),(W,d);A(H)(M),G;l	d,T;AB	a3;K	T<<4,W,H;n(H),(H,r);C	Ty4(SB),T;l	T,H;f	a2;C	M,48a;C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F;C	48a,G;A	Y,(F)(G)
A	l0+8(FP),G
K$20,G,G;E	G,G;X(F)(G),I;y$254,I,I;Z	I,(F)(G)
O(P)
a2:C	H,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24833(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	J,(M)(T);C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn24832(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn24880(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$16,G,T;E	T,T;A(M)(T),M;A	M,68a;C$1,H;C	I,J;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn24405(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;C	32(M),G;R	F,a0;A	68a,I;R	I,a0;K$440,I,I;E	I,I;A(G)(I),H;AR$4,H,H;A	H,(G)(I);a0:
A	l1+12(FP),I
E	I,I;C$1,H;Z	H,(G)(I)
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn24913(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);C	·_consts+1360(SB),J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty4(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),I;C	H,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn24948(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;X(I)(H),H;C	·_consts+1408(SB),J;K	H,J,H;E	H,H;X(I)(H),H;Q$119,H;f	a0;K$1,G,G;E	G,G;X(I)(G),G;K	J,G,G;E	G,G;X(I)(G),G;Q$115,G;f	a0;C$24604600,F;U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn24954(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;V$8,F,I;AJ$6,I;AM	a0
C	m+0(FP),H
C	32(H),J;C	·_consts+1416(SB),M;K	F<<2,M,M;E	M,M;A(J)(M),J;n	56(H),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(F,r);C	Ty0(SB),G;l	G,F;f	a2;C(r),I;C	H,F
A	l0+8(FP),G
L(I)
C	m+0(FP),I
A	40(I),I;R	I,a1;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24988(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$8,G,J;E	J,J;C	Y,(F)(J);E	G,G;C	Y,(F)(G);R	I,a0;R	H,a0;A	H,(F)(J);A	I,(F)(G);a0:
O(P)

TEXT ·Fn24990(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$12,G,J;E	J,J;X(H)(J),J;AW$0,J,a1;E	G,J;C	·_consts+1360(SB),M;A(H)(M),M;n	56(F),(T,W);A(H)(J),H;l	W,M;AB	a3;K	M<<4,T,J;n(J),(J,r);C	Ty4(SB),M;l	M,J;f	a2
C	F,m+0(FP)
A	G,l0+8(FP)
C(r),I;C	H,G;L(I)
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H
A	l0+8(FP),G
U	a1;a0:
O(P)
a1:K$8,G,F;E	F,F;C	Y,(H)(F);E	G,F;C	Y,(H)(F)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn24993(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$24,G,I;E	I,I;AQ	Y,(F)(I);K$16,G,I;E	I,I;C$-1,H;C	H,(F)(I);K$8,G,I;E	I,I;C$8589934592,H;C	H,(F)(I);K$4,G,I;E	I,I;K$24,G,H;A	H,(F)(I);E	G,I;K$16,G,G;A	G,(F)(I)
O(P)

TEXT ·Fn25023(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$200,G,G;E	G,G;A(H)(G),G;R	G,a0;C	Y,F;U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$12,G,J;E	J,J;A(H)(J),J;K$4,G,G;E	G,G;Q	J,I;AA	EQ,J;K	J,F,F;A(H)(G),G;N	G,a1
A F,r0+16(FP)
O(P)

TEXT ·Fn25025(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$200,G,J;E	J,J;A(H)(J),J;R	J,a0
C	F,m+0(FP)
A	I,l1+12(FP)
U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A	l1+12(FP),I
a2:A	J,68a;E	J,J;A(H)(J),J;E	J,J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a3
C	m+0(FP),F
C	32(F),H;A	68a,J;K$4,J,J;E	J,J;A(H)(J),J;N	J,a1;U	a0;a3:A	68a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25026(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$200,G,G;E	G,G;A(H)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:E	G,J;A(H)(J),J;Q	J,I;w	a2;K$4,G,G;E	G,G;A(H)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25040(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$208,G,G;E	G,G;A(I)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:E	G,H;A(I)(H),H;C$24600860,J;Q	J,H;w	a2;K$4,G,G;E	G,G;A(I)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25093(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),H;AJ$1,H;w	a0
A	G,l0+8(FP)
C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),G
a0:E	G,H;A(I)(H),G;AJ$1,G;w	a1;C	H,64a;C F,8a;A G,16a;L ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),I
C	32(I),I;C	64a,H;a1:C$-1,F;C	F,(I)(H)
O(P)

TEXT ·Fn25126(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),H;K$16,G,J;E	J,J;A(H)(J),G;C$8746177,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,68a;C	H,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn24803(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:N	F,a5;A	68a,F;R	F,a4;C	32(I),G;K$272,F,I;E	I,I;A(G)(I),I;K$100,I,H;Q$107,H;AC	a2;C	·_consts+1424(SB),H;K	I,H,I;E	I,I;X(G)(I),G;U	a3;a2:C$42,G;a3:C	G,F
A F,r0+24(FP)
O(P)
a4:C	Y,F
A F,r0+24(FP)
O(P)
a5:C$42,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25146(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),T;K$16,G,W;E	W,W;A(T)(W),W;K$456,W,W;E	W,W;Z(T)(W),W;K$736,G,d;E	d,d;A(T)(d),T;Q	T,H;t	HI,T,H,T;C	I,H;C	J,M;C	W,I;C	T,J;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn24340(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:
A F,r0+24(FP)
O(P)

TEXT ·Fn25151(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$16,G,H;E	H,H;A(I)(H),H;R	H,a0;K$440,H,H;E	H,H;X(I)(H),H;AW$1,H,a0;C	Y,G;U	a1;a0:K$1580,G,G;E	G,G;A(I)(G),G;E	G,G;A(I)(G),G;K$24,G,G;E	G,G;A(I)(G),G;a1:y$1,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25154(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$4,G,M;E	M,M;A(J)(M),M;R	M,a1;AU$3,M,H;R	H,a0
A	G,l0+8(FP)
C	J,64a;E	G,M;A(J)(M),G;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l0+8(FP),G
C	64a,J;a0:K$8,G,F;E	F,F;C$-1,G;A	G,(J)(F);a1:
O(P)

TEXT ·Fn25156(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;AN$6,I,$26,H;K$4,G,J;E	J,J;A(F)(J),J;Q	H,J;Ag	a0;E	G,G;A(F)(G),G;K	H<<3,G,G;E	G,G;C(F)(G),H;E	I,I;NEG	I,I;C$-2,J;ROR	I,J,I;y	I,H,I;C	I,(F)(G);a0:
O(P)

TEXT ·Fn25157(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;AN$6,I,$26,J;K$4,G,M;E	M,M;A(H)(M),M;Q	J,M;Ag	a0;E	G,G;A(H)(G),G;K	J<<3,G,G;E	G,G;C(H)(G),G;E	I,I;Ak	I,G,G;y$1,G,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25168(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
N	H,a0;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn25165(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a0:
A	G,l0+8(FP)
A	I,l1+12(FP)
C	H,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25405(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a3
A	l0+8(FP),G
A	l1+12(FP),I
C	F,J;C	H,F;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn25164(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:
A F,r0+24(FP)
O(P)
a3:C$27,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25255(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	J,G;C$8696367,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn24524(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;R	F,a2
A	l1+12(FP),J
A	l2+16(FP),M
Ar	M,J,J;A	J,68a;K$276,F,G;C	H,F
A	l0+8(FP),I
C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn25394(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:Q$0,F;A	68a,G;t	EQ,G,Y,F
A F,r0+24(FP)
O(P)
a2:C$-1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25262(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;V$1,I,H;y$255,H,H;Q$2,H;AM	a1;R	G,a0;C	32(F),H;K$20,G,G;E	G,G;A(H)(G),G;K$488,G,G;E	G,G;AL(H)(G),G;y$1,G,G;Q$0,G;C$3,G;C$1,H;t	NE,G,H,I;U	a1;a0:C$1,F
A F,r0+16(FP)
O(P)
a1:C	I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25271(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;y$255,G,I;Q$121,I;AC	a0;C	32(F),I;y$127,G,G;C	·_consts+1432(SB),H;K	G<<2,H,G;E	G,G;A(I)(G),G;U	a1;a0:C$8707918,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25368(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;C	32(F),M;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:V$32,H,H;A	H,80(F);R	G,a1;C	·_consts+1360(SB),H;A(M)(H),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a3
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn25403(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;Q	I,J;AB	a1;R	J,a0
A	G,l0+8(FP)
A	J,l3+20(FP)
C	M,64a;C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
A	l0+8(FP),G
A	l3+20(FP),J
C	64a,M;a0:K	J,G,F;E	F,F;Z	Y,(M)(F)
O(P)
a1:R	I,a2;E	G,F;Z	Y,(M)(F);a2:
O(P)

TEXT ·Fn25404(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+1376(SB),J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;N	H,a1;R	F,a0
A	l1+12(FP),G
R	G,a0;A	F,68a;C	G,H;C	F,G;C	I,F
A	l0+8(FP),I
C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,F;a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn25413(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A(H)(G),J;E	J,M;X(H)(M),M;y$255,I,I;Q	I,M;f	a0;K$1,J,I;A	I,(H)(G);C	Y,F;U	a1;a0:C$5,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn25414(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),H;E	H,J;X(I)(J),J;Q$32,J;f	a0;K$1,H,H;A	H,(I)(G);C	Y,F;U	a1;a0:C$5,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn25419(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;E	G,G;A(F)(G),I;U	a1;a0:K$1,I,I;A	I,(F)(G);a1:E	I,H;X(F)(H),H;Q$32,H;AA	NE,J;Q$9,H;AA	NE,H;Aa	H,J;w	a0
O(P)

TEXT ·Fn25421(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	I,a0;C	32(F),H;C	Y,F;U	a1;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H
A	l0+8(FP),G
A	l1+12(FP),I
a1:K$4,G,J;E	J,J;A(H)(J),J;Q	J,F;f	a3;E	G,G;A(H)(G),G;R	G,a2;R	I,a2;E	G,J;X(H)(J),J;R	F,a6;R	J,a6;K$1,G,G;U	a9;a2:AR	I,G,G;Q$0,G;AA	EQ,G;Q$0,F;AA	NE,I;y	I,G,G;U	a5;a3:C	Y,F;a4:
A F,r0+16(FP)
O(P)
a5:Q$0,G;AA	NE,F;U	a4;a6:N	F,a7;C$1,G;U	a5;a7:C	·_consts+1440(SB),M;K	J,M,J;E	J,J;X(H)(J),J;E	I,I;X(H)(I),I;K	M,I,I;E	I,I;X(H)(I),I;Q	J,I;AA	EQ,G;U	a5;a8:K$1,G,G;C	M,F;a9:C	·_consts+1440(SB),M;K	J,M,J;E	J,J;X(H)(J),J;E	I,T;X(H)(T),T;K	M,T,M;E	M,M;X(H)(M),M;Q	J,M;f	ab;E	G,J;X(H)(J),J;K$1,I,I;V$1,F,M;R	J,aa;Q$1,F;f	a8;C	M,F;U	a6;aa:C	M,F;U	a6;ab:C	Y,G;U	a5

TEXT ·Fn25428(SB),$80-28
D
C m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$8,J,M;E	M,M;C	G,(H)(M);V$8,J,J;E	J,J;C(H)(J),G;STP(F,G),8a;A I,24a;L ·gcasmFwdFn37813(SB);A 32a,F
C	m+0(FP),H
C	32(H),J;AW$31,F,a0;C	·_consts+160(SB),G;C$61,M;A	M,(J)(G);C	Y,G;U	a1;a0:
A	l1+16(FP),G
K$40,G,I;E	I,I;C$26783640,M;A	M,(J)(I);K$32,G,I;E	I,I;C	Y,(J)(I);a1:A	68a,I;A	I,80(H);Q$0,G;C$43,G;t	EQ,G,Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25432(SB),$16-28
D
C m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
AZ$63,G,a1;C$4294967295,H;l	H,G;AC	a0;Q	G,I;t	HI,G,I,G;U	a2;a0:C	I,F
A F,r0+24(FP)
O(P)
a1:C	Y,G;a2:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25439(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;R	G,a0;C	Y,F;U	a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$16,G,H;E	H,H;A(I)(H),H;K$12,G,J;E	J,J;A(I)(J),J;K	H,F,H;V	J,H,F;E	G,G;A(I)(G),G;N	G,a1
A F,r0+16(FP)
O(P)

TEXT ·Fn25445(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;AU$8,I,G;C F,8a;A G,16a;L ·gcasmFwdFn2322(SB);A 24a,F
C	m+0(FP),I
C	32(I),H
A	l0+8(FP),J
E	J,M;A	F,(H)(M)
A	l1+12(FP),M
K$8,M,T;E	T,T;X(H)(T),T;K$3,J,W;E	W,W;Z	T,(H)(W);K$9,M,T;E	T,T;X(H)(T),T;K$4,J,J;E	J,J;Z	T,(H)(J);K$4,M,J;E	J,J;A(H)(J),G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn2322(SB);A 24a,F
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),H
K$5,H,H;E	H,H;A	F,(I)(H)
O(P)

TEXT ·Fn25451(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$16,G,J;E	J,J;Z	Y,(F)(J);K$12,G,J;E	J,J;A	H,(F)(J);K$10,G,H;E	H,H;AQ	Y,(F)(H);K$9,G,H;E	H,H;Z	Y,(F)(H);K$8,G,H;E	H,H;C$8,J;Z	J,(F)(H);K$4,G,H;E	H,H;A	I,(F)(H);E	G,G;C$4,I;A	I,(F)(G)
O(P)

TEXT ·Fn25457(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
AU$3,I,I;N	I,a0;C	Y,F;U	a2;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,68a;C	H,G;C F,8a;S(G,I),16a;L ·Fn25565(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a1;C	Y,F;U	a2;a1:A	F,64a;C	F,G
A	l0+8(FP),I
C	H,F;A	68a,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	64a,F;a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25466(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;K$8,G,T;E	T,T;A(M)(T),T;N	T,a1
C	F,m+0(FP)
C$8823940,G;C$9124524,I;C$118,H;C$8689699,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37790(SB)
C	m+0(FP),M
A	40(M),M;N	M,a0;L Hp35(SB);U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:E	G,G;A(M)(G),G;E	G,G;A(M)(G),F
A F,r0+16(FP)
O(P)
a2:U	a2

TEXT ·Fn25471(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$48,G,T;E	T,T;A(M)(T),T;N	T,a1
C	F,m+0(FP)
C$8778601,G;C$9127041,I;C$89,H;C$8778565,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37790(SB)
C	m+0(FP),M
A	40(M),M;N	M,a0;L Hp35(SB);U	a2;a0:
O(P)
a1:K$92,G,F;E	F,F;X(M)(F),G;BIC	I,G,G;Z	G,(M)(F)
O(P)
a2:U	a2

TEXT ·Fn25479(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$20,I,J;E	J,J;C(H)(J),J;K$20,G,M;E	M,M;C(H)(M),M;l	J,M;f	a0;K$28,G,G;E	G,G;C(H)(G),G;K$28,I,I;E	I,I;C(H)(I),I;l	G,I;AA	HI,F
A F,r0+16(FP)
O(P)
a0:V	M,J,G;C$16777216,I;l	I,G;AA	LO,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25496(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),j;K$1528,G,c;E	c,c;A(j)(c),J;K$1625,G,c;E	c,c;X(j)(c),M;K$1532,G,c;E	c,c;A(j)(c),d;K$1524,G,j;K$1520,G,H;C	Y,T;C	I,W;C	j,I;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;L ·gcasmFwdFn25517(SB);A 48a,F
C	m+0(FP),j
A	40(j),j;R	j,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)

TEXT ·Fn25523(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$24,G,J;E	J,J;A(H)(J),J;R	J,a0;K$4,G,J;E	J,J;A(H)(J),J;K$16,G,M;E	M,M;C(H)(M),M;K$28,G,T;E	T,T;A(H)(T),T;C$64,W;V	T,W,W;A	I,I;AS	M,I,M;AS	M>>33,M,M;C$-49064778989728563,d;At	M,d,M;AS	M>>33,M,M;C$-4265267296055464877,d;At	M,d,M;AS	M>>33,M,M;E	W,W;Ak	W,M,M;K	M<<2,J,W;E	W,W;A(H)(W),W;R	W,a0;E	G,W;A(H)(W),W;C$1,F;U	a6;a0:C	Y,F;a1:N	F,a2;C$-1,G;U	a4;a2:K$92,F,G;E	G,G;X(H)(G),G;AW$1,G,a3;C$-1,G;U	a4;a3:K$76,F,G;E	G,G;A(H)(G),G;a4:C	G,F
A F,r0+16(FP)
O(P)
a5:C	d,F;a6:K	M<<3,W,d;E	d,d;C(H)(d),d;l	d,I;w	a7;K$1,F,d;K$1,M,M;C	T,j;y$31,j,j;C$-1,c;AU	j,c,j;A	j,j;BIC	j,M,M;K	M<<2,J,j;E	j,j;A(H)(j),j;Q	d,j;AB	a5;U	a0;a7:K$8,G,G;E	G,G;A(H)(G),G;K	M<<2,G,G;E	G,G;A(H)(G),F;U	a1

TEXT ·Fn25565(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;K$4,G,M;E	M,M;A(J)(M),M;n	56(F),(T,W);A(J)(H),H;l	W,M;AB	a3;K	M<<4,T,J;n(J),(J,r);C	Ty2(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),J;C	I,G;C	H,I;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn25566(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;K$8,G,M;E	M,M;A(J)(M),M;n	56(F),(T,W);A(J)(H),H;l	W,M;AB	a3;K	M<<4,T,J;n(J),(J,r);C	Ty3(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),J;C	I,G;C	H,I;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn25567(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;K$12,G,T;E	T,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),J;l	d,T;AB	a3;K	T<<4,W,M;n(M),(M,r);C	Ty10(SB),G;l	G,M;f	a2
C	F,m+0(FP)
C(r),M;C	I,G;C	H,I;C	J,H;L(M)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	M,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn25592(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;AJ$1,F;f	a1
A	l0+8(FP),J
E	J,J;A(H)(J),G;C	I,F;C$-13,I;C$8511428,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn25714(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:C	64a,G;C$-1,I;A	I,(H)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25616(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
A	l1+12(FP),I
V$1,I,I
C	m+0(FP),H
C	32(H),J;Q	I,F;t	LT,F,I,F;R	F,a0;C	J,80a;A	F,76a
A	l0+8(FP),G
A	l3+20(FP),I
C	F,J;C	H,F;C	J,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	76a,F;C	80a,J;a0:
A	l0+8(FP),G
K	G,F,G;E	G,G;Z	Y,(J)(G)
A F,r0+24(FP)
O(P)

TEXT ·Fn25651(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;Q$20,H;AB	a0;C$-1,F;U	a1;a0:
C	F,m+0(FP)
C	32(F),W;E	T,d;A(W)(d),G;K$20,I,W;V$20,H,d;C$64,I;C	W,H;C	M,T;C	J,M;C	d,J;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn25612(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;N	W,a2;a1:
A F,r0+32(FP)
O(P)
a2:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn25654(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;Q$20,H;AB	a0;C$-1,F;U	a1;a0:
C	F,m+0(FP)
C	32(F),W;E	T,d;A(W)(d),G;K$20,I,W;V$20,H,d;C$32,I;C	W,H;C	M,T;C	J,M;C	d,J;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn25612(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;N	W,a2;a1:
A F,r0+32(FP)
O(P)
a2:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn25672(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$12,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;C	G,J;C	I,G;C	J,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn25673(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,G,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty2(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;Ar	H,I,H;C	G,I;C	H,G;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn25718(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	G,G;A(F)(G),H;E	H,H;AT$16,I,J;AS	J,I,J;C$4278255360,M;y	M,J,J;AT$8,I,I;AS	J>>8,I,I;A	I,(F)(H);A(F)(G),I;K$4,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn2575(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
y$255,I,H;C	G,I;C	H,G;C F,8a;S(G,I),16a;L ·Fn2645(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),H
AN$8,H,$8,G
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·Fn2645(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),H
AN$16,H,$8,G
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·Fn2645(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),H
AN$24,H,$8,G
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·Fn2645(SB)
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn25789(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
N	G,a0;C	Y,F;U	a2;a0:
C	F,m+0(FP)
C$276,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25827(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a1;C	Y,F;U	a2;a1:A	F,68a;C	F,G;C	Y,I;C	H,F;C$276,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);A	68a,F;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn25812(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;V$224,H,J;C	32(F),M;A	J,80(F);R	G,ac;K$388,G,T;E	T,T;A(M)(T),T;AN$24,T,$8,W;V$123,W,d;V$91,W,j;AJ$58,d;AA	HS,d;Q$5,j;AA	HI,j;Aa	j,d;f	a0;V$221,H,d;E	d,d;C$93,j;Z	j,(M)(d);AN$24,T,$4,d;C	·_consts+1448(SB),c;K	c,d,d;E	d,d;X(M)(d),d;V$222,H,c;E	c,c;Z	d,(M)(c);E	T,d;C	·_consts+1448(SB),c;K	d>>28,c,d;E	d,d;X(M)(d),d;V$223,H,c;E	c,c;Z	d,(M)(c);C$91,W;C$4,d;U	a1;a0:C$93,j;C$1,d;a1:E	J,c;Z	W,(M)(c);AN$16,T,$8,W;V$123,W,c;AJ$58,c;AM	a2;V$91,W,W;Q$6,W;AB	a3;a2:K	H,d,W;V$224,W,c;E	c,c;C$91,k;Z	k,(M)(c);V$221,W,c;E	c,c;Z	j,(M)(c);AN$16,T,$4,c;C	·_consts+1448(SB),g;K	g,c,c;E	c,c;X(M)(c),c;V$222,W,g;E	g,g;Z	c,(M)(g);AN$20,T,$4,c;C	·_consts+1448(SB),g;K	g,c,c;E	c,c;X(M)(c),c;V$223,W,W;E	W,W;Z	c,(M)(W);K$4,d,W;U	a4;a3:AN$16,T,$16,c;K	H,d,k;V$224,k,k;E	k,k;Z	c,(M)(k);K$1,d,W;C$91,k;a4:AN$8,T,$8,d;V$123,d,c;AJ$58,c;AM	a5;V$91,d,d;Q$6,d;AB	a6;a5:K	H,W,d;V$224,d,c;E	c,c;Z	k,(M)(c);V$221,d,c;E	c,c;Z	j,(M)(c);AN$8,T,$4,c;C	·_consts+1448(SB),g;K	g,c,c;E	c,c;X(M)(c),c;V$222,d,g;E	g,g;Z	c,(M)(g);AN$12,T,$4,c;C	·_consts+1448(SB),g;K	g,c,c;E	c,c;X(M)(c),c;V$223,d,d;E	d,d;Z	c,(M)(d);K$4,W,W;U	a7;a6:AN$8,T,$24,d;K	H,W,c;V$224,c,c;E	c,c;Z	d,(M)(c);K$1,W,W;a7:y$255,T,d;V$123,d,c;AJ$58,c;AM	a8;V$91,d,d;Q$6,d;AB	a9;a8:K	H,W,d;V$224,d,c;E	c,c;Z	k,(M)(c);V$221,d,c;E	c,c;Z	j,(M)(c);y$15,T,j;C	·_consts+1448(SB),c;K	c,j,j;E	j,j;X(M)(j),j;V$222,d,c;E	c,c;Z	j,(M)(c);AN$4,T,$4,T;C	·_consts+1448(SB),j;K	j,T,T;E	T,T;X(M)(T),T;V$223,d,d;E	d,d;Z	T,(M)(d);K$4,W,T;U	aa;a9:K	H,W,d;V$224,d,d;E	d,d;Z	T,(M)(d);K$1,W,T;aa:K	H,T,W;V$224,W,d;R	I,ab;E	d,d;C$8250,j;AQ	j,(M)(d);C$-195,d;U	ai;ab:E	d,H;Z	Y,(M)(H);U	af;ac:C	Y,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn25806(SB)
C	m+0(FP),H
A	40(H),H;N	H,ad;L Hp35(SB);U	ae;ad:
O(P)
ae:U	ae;af:C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25806(SB)
C	m+0(FP),H
A	40(H),H;N	H,ad;L Hp35(SB);ag:v$0;U	ag;ah:K$3,d,d;ai:K	I,d,j;K$195,j,c;E	c,c;X(M)(c),c;C	c,k;R	k,al;K	W,d,k;V$27,k,g;E	g,g;Z	c,(M)(g);K$196,j,c;E	c,c;X(M)(c),c;C	c,g;R	g,ak;V$26,k,g;E	g,g;Z	c,(M)(g);K$197,j,j;E	j,j;X(M)(j),j;C	j,c;R	c,aj;V$25,k,c;E	c,c;Z	j,(M)(c);AJ$3,d;f	ah;K$197,T,T;U	am;aj:K	T,d,W;K$199,W,T;U	am;ak:K	T,d,W;K$198,W,T;U	am;al:K	T,d,W;K$197,W,T;am:K	H,T,H;V$224,H,H;E	H,H;Z	Y,(M)(H);U	af

TEXT ·Fn25820(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:N	I,a1;C	Y,G;U	a3;a1:C	32(F),J;Q$16,H;f	a2;K$432,G,G;E	G,G;AL(J)(G),G;N	G,a2;C	Y,G;U	a3;a2:K$8,I,G;E	G,G;A(J)(G),G;y	H,G,G;a3:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25837(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
C	32(F),M;K$196,G,T;E	T,T;A(M)(T),J;C	I,G;C$1,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37944(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a2
A	l2+16(FP),H
Q	H,F;f	a1;a0:
O(P)
a1:C	M,F
A	l0+8(FP),G
C$8650411,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25806(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2;L Hp35(SB);U	a3;a2:
O(P)
a3:U	a3

TEXT ·Fn25862(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$216,G,M;E	M,M;A(J)(M),T;AR$24,T,T;A	T,(J)(M);R	H,a0
A	G,l0+8(FP)
A	H,l2+16(FP)
C$9018971,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25816(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1
A	l0+8(FP),G
A	l2+16(FP),H
a0:C	H,I;C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn25846(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1;C$3,F
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn25894(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),F;K$440,G,I;E	I,I;X(F)(I),I;Q$7,I;AC	a0;K$441,G,I;E	I,I;C$8,H;Z	H,(F)(I);K$224,G,G;E	G,G;A(F)(G),I;AR$4,I,I;A	I,(F)(G);a0:
O(P)

TEXT ·Fn25895(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C$1,F;U	a2;a0:C	32(F),I;K$436,G,H;E	H,H;X(I)(H),H;N	H,a1;C$1,F;U	a2;a1:K$224,G,G;E	G,G;A(I)(G),H;AR$2,H,H;A	H,(I)(G);C$7,F;a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn25903(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
C	32(F),M;K$196,G,T;E	T,T;A(M)(T),J;C	I,G;C$1,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a2
A	l2+16(FP),H
Q	H,F;f	a1;a0:
O(P)
a1:C	M,F
A	l0+8(FP),G
C$8650259,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn25806(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2;L Hp35(SB);U	a3;a2:
O(P)
a3:U	a3

TEXT ·Fn25940(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
N	I,a0
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,l3+20(FP)
L ·gcasmH331(SB)
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
a0:R	I,a5;UDIVW	I,H,H;Q	H,G;Ag	a1;C$1,F;U	a4;a1:R	J,a3;Q	G,J;AB	a2;C$1,F;U	a4;a2:Q	I,J;AB	a3;C$1,F;U	a4;a3:C	Y,F;a4:
A F,r0+24(FP)
O(P)
a5:L	Tdiv(SB);v$0

TEXT ·Fn26016(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),H;K$4,H,J;E	J,J;A(I)(J),M;K$4,G,T;E	T,T;A(I)(T),T;Q	M,T;w	a1;N	T,a0
C	F,m+0(FP)
E	H,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I;C	48a,H;C	Y,(I)(H);U	a1;a0:A	T,(I)(J)
O(P)
a1:
O(P)

TEXT ·Fn26030(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$8,G,M;E	M,M;A(J)(M),T;V$1,T,T;A	T,(J)(M);K$4,G,M;E	M,M;A(J)(M),H;R	H,a0;E	G,M;A(J)(M),J;AO	H,J,T,G;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);a0:
O(P)

TEXT ·Fn2608(SB),$16-32
D
C m+0(FP),F
s l0+8(FP),F0
s l1+16(FP),F1
AP	F1,F0;BPL	a0;s$(1.0),F2;U	a1;a0:s	Y,F2;a1:s	F1,F;AS$-9223372036854775808,F,F;s	F,F1;AP	F1,F0;BPL	a2;s	Y,F2;a2:s	F2,F0
s F0,r0+24(FP)
O(P)

TEXT ·Fn26093(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a3;a0:C	32(F),I;K$8,G,H;E	H,H;A(I)(H),H;N	H,a1;C	Y,G;U	a3;a1:K$24,G,H;E	H,H;A(I)(H),H;N	H,a2;K$12,G,H;a2:E	H,G;A(I)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26124(SB),$96-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
U	a1;a0:K	G,I,G;K	H,J,H;V$1,T,T;a1:Q$0,T;Ac	a2;R	M,a0;A	G,84a;A	H,80a;A	T,76a;C	G,I;C	H,G;C	M,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
C	m+0(FP),F
A	84a,G
A	l1+12(FP),I
A	80a,H
A	l3+20(FP),J
A	l4+24(FP),M
A	76a,T;U	a0;a2:
O(P)

TEXT ·Fn26221(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn26218(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I;C	·_consts+1456(SB),H
A	l0+8(FP),J
K	J,H,H;E	H,H;A(I)(H),H;R	H,a0;V$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),J
a0:C	·_consts+1456(SB),H;K	J,H,H;E	H,H;A	Y,(I)(H);C	·_consts+1464(SB),H;K	J,H,H;E	H,H;A(I)(H),H;R	H,a1;V$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),J
a1:C	·_consts+1464(SB),F;K	J,F,F;E	F,F;A	Y,(I)(F)
O(P)
a2:
O(P)

TEXT ·Fn2630(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$1,M,T;E	T,T;Z	I,(J)(T);K$32,G,T;E	T,T;A(J)(T),G;V$1,M,I;C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn2637(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn26403(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$16,J;U	a1;a0:K$8,H,M;E	M,M;C(F)(M),M;K$8,G,T;E	T,T;C	M,(F)(T);E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	G,I,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26405(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C$64,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
A	l1+12(FP),I
A	68a,J;K	J,I,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26406(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;C$4,J;U	a1;a0:E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	I<<1,G,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26409(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$32,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26410(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$64,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$128,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26414(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$8,J;U	a1;a0:K$8,H,M;E	M,M;C(F)(M),M;K$8,G,T;E	T,T;C	M,(F)(T);E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	G,I,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26415(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$32,J;U	a1;a0:K$8,H,M;E	M,M;C(F)(M),M;K$8,G,T;E	T,T;C	M,(F)(T);E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	G,I,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26420(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$4,J;U	a1;a0:K$8,H,M;E	M,M;C(F)(M),M;K$8,G,T;E	T,T;C	M,(F)(T);E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	G,I,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26423(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$64,J;U	a1;a0:K$8,H,M;E	M,M;C(F)(M),M;K$8,G,T;E	T,T;C	M,(F)(T);E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	G,I,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26425(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;C$8,J;U	a1;a0:E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	I<<1,G,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26430(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$16,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26431(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$64,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26432(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$32,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$128,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26433(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;C$16,J;U	a1;a0:E	H,M;C(F)(M),M;E	G,T;C	M,(F)(T);K	I<<1,G,G;V$1,J,J;a1:N	J,a0
O(P)

TEXT ·Fn26436(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$8,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26438(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C$16,J;U	a1;a0:A	G,68a;A	J,64a;C	H,I;C$128,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,J
A	l1+12(FP),I
K	I<<1,J,G;A	64a,J;V$1,J,J
C	m+0(FP),F
A	l2+16(FP),H
a1:N	J,a0
O(P)

TEXT ·Fn26443(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;C	M,80a;C	Y,H;U	a1;a0:A	G,72a;A	H,76a;K	H,J,J;E	J,J;X(M)(J),I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l1+12(FP),I
A	72a,J;K	J,I,G;A	76a,J;K$1,J,H
C	m+0(FP),F
A	l3+20(FP),J
C	80a,M;a1:Q$64,H;f	a0
O(P)

TEXT ·Fn2645(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$8,I,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;C	G,J;C	I,G;C	J,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn26457(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;C	M,80a;C	Y,H;U	a1;a0:A	G,72a;A	H,76a;K	H,J,J;E	J,J;X(M)(J),I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l1+12(FP),I
A	72a,J;K	J,I,G;A	76a,J;K$1,J,H
C	m+0(FP),F
A	l3+20(FP),J
C	80a,M;a1:Q$32,H;f	a0
O(P)

TEXT ·Fn26463(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;C	M,80a;C	Y,H;U	a1;a0:A	G,72a;A	H,76a;K	H,J,J;E	J,J;X(M)(J),I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l1+12(FP),I
A	72a,J;K	J,I,G;A	76a,J;K$1,J,H
C	m+0(FP),F
A	l3+20(FP),J
C	80a,M;a1:Q$16,H;f	a0
O(P)

TEXT ·Fn2648(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn2654(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$12,H,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	G,M;C	H,G;C	I,T;C	M,I;C	T,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn2655(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,H,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	G,M;C	H,G;C	I,T;C	M,I;C	T,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn26640(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$8,H;U	a1;a0:E	G,J;C$-9187201950435737472,M;C	M,(F)(J);K	G,I,G;V$1,H,H;a1:N	H,a0
O(P)

TEXT ·Fn26643(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C$64,H;U	a1;a0:A	G,68a;A	H,64a;C$128,I;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l1+12(FP),I
A	68a,J;K	J,I,G;A	64a,J;V$1,J,H
C	m+0(FP),F
a1:N	H,a0
O(P)

TEXT ·Fn26651(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$4,H;U	a1;a0:E	G,J;C$-9187201950435737472,M;C	M,(F)(J);K	G,I,G;V$1,H,H;a1:N	H,a0
O(P)

TEXT ·Fn26652(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$16,H;U	a1;a0:E	G,J;C$-9187201950435737472,M;C	M,(F)(J);K	G,I,G;V$1,H,H;a1:N	H,a0
O(P)

TEXT ·Fn26660(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C$32,H;U	a1;a0:E	G,J;C$-9187201950435737472,M;C	M,(F)(J);K	G,I,G;V$1,H,H;a1:N	H,a0
O(P)

TEXT ·Fn26777(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;V$1,G,I;Q$89,I;AM	a1;V$91,G,I;Q$88,I;Ag	a0;C$1,G;U	a2;a0:C$180,I;V	G,I,G;a1:C	32(F),I;C	·_consts+1472(SB),H;K	G<<1,H,G;E	G,G;AQ(I)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2692(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q$3,I;w	a0;AC	a0;C	32(F),F;C	·_consts+280(SB),J;K	G,J,J;E	J,J;A	I,(F)(J);C	·_consts+288(SB),I;K	G,I,G;E	G,G;Q$10,H;t	LS,H,Y,I;A	I,(F)(G);a0:
O(P)

TEXT ·Fn26923(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;C	·_consts+1480(SB),H;K	G,H,G;E	G,G;A(F)(G),H;Q$1,H;f	a0;C	·_consts+1488(SB),H;K	I,H,H;E	H,H;A(F)(H),H;N	H,a0;C	·_consts+1496(SB),H;K	I,H,I;E	I,I;X(F)(I),I;C$253,H;Aa	H,I;f	a0;A	Y,(F)(G);a0:
O(P)

TEXT ·Fn26933(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;K$380,G,J;E	J,J;A	I,(H)(J);C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;R	G,a0;K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1512(SB),J;K	G,J,G;E	G,G;A	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26944(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;K$384,G,J;E	J,J;A	I,(H)(J);C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;R	G,a0;K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1520(SB),J;K	G,J,G;E	G,G;A	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26947(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;N	G,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1528(SB),J;K	G,J,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C$8,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26948(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;N	G,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1536(SB),J;K	G,J,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C$8,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26967(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;N	G,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1544(SB),J;K	G,J,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C$8,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26969(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;N	G,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1552(SB),J;K	G,J,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C$8,F
A F,r0+16(FP)
O(P)

TEXT ·Fn26970(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;R	I,a1;C	·_consts+1504(SB),J;K	G,J,G;E	G,G;A(H)(G),G;N	G,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:K$16,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;C	·_consts+1560(SB),J;K	G,J,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C$8,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27022(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;C	J,64a;C	·_consts+1456(SB),M;K	G,M,M;E	M,M;A(J)(M),J;C$11912,M;K	J,M,G;C$25060224,I;C$286,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	·_consts+1456(SB),J
A	l0+8(FP),M
K	M,J,J;E	J,J;C	64a,M;A(M)(J),J;C$12198,M;K	J,M,G
C	m+0(FP),F
C$25060224,I;C$286,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
O(P)

TEXT ·Fn27052(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C	Y,H;U	a1;a0:K	G,H,J;E	J,J;A(F)(J),J;K	I,H,M;E	M,M;K	J,J,J;A	J,(F)(M);K$4,H,H;a1:Q$32,H;f	a0
O(P)

TEXT ·Fn27054(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C	Y,H;U	a1;a0:K	G,H,J;E	J,J;A(F)(J),J;K	I,H,M;E	M,M;AU$2,J,J;A	J,(F)(M);K$4,H,H;a1:Q$128,H;f	a0
O(P)

TEXT ·Fn27067(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,I,J;E	J,J;A(H)(J),H;A	H,68a;y$7,H,H;C$8,J;V	H,J,H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn26910(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;A	68a,G;y$7,G,G;C$128,I;Ak	G,I,G;Q	G,F;w	a0;C	32(H),G;C	·_consts+1568(SB),I
A	l0+8(FP),H
K	H,I,I;E	I,I;C$7,H;A	H,(G)(I);C$-1,F;U	a1;a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27071(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;K$16,I,M;E	M,M;C$17311,T;A	T,(F)(M);K$8,I,M;E	M,M;A	Y,(F)(M);K$4,I,M;E	M,M;A	J,(F)(M);E	I,J;A	H,(F)(J);K$12,I,I;E	I,I;C$11232,H;K	H,G,G;A	G,(F)(I)
O(P)

TEXT ·Fn27154(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;n	·_consts+1576(SB),(H,J);K	G,H,H;E	H,H;X(I)(H),H;K	G,J,J;E	J,J;X(I)(J),J;K	H,J,H;n	·_consts+1592(SB),(J,M);K	G,J,J;E	J,J;X(I)(J),J;K	G,M,G;E	G,G;X(I)(G),G;K	J,G,G;Q	H,G;C$2,G;t	LS,G,Y,G;C$1,I;t	EQ,I,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27168(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C$390,M;AO	M,G,H,M;AU$5,J,T;V	J<<1,T,J;K	M,J,J;A	J,84a;C$12838,M;K	M,J,J;A	J,76a;AS$1,H,M;C$14,T;V	M,T,M;y$255,M,H;A	H,80a;K$8,I,G;C	J,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27039(SB);A 32a,F
C	m+0(FP),J
C	32(J),J
A	l1+12(FP),M
K$32,M,M;E	M,M;X(J)(M),M;R	M,a0;A	80a,G;V$1,G,I;A	84a,H;K	G<<1,H,H;C$12838,M;K	M,H,H;E	H,H;AL(J)(H),M;E	M,T;Q$1,I;C$1,W;t	LE,W,I,I;Q$3,G;AA	GT,G;K	T>>4,G,G;K$4,G,G;A	76a,T;C	Y,W;U	a2;a0:y$255,F,F
A F,r0+24(FP)
O(P)
a1:K$2,T,T;a2:E	T,d;AL(J)(d),j;Z	F,c;Q	c,W;AE	a3;C$32768,c;V	j,c,k;A	k,k;A	G,g;y$31,g,g;Aw	g,k,k;K	j,k,j;U	a4;a3:E	j,c;A	G,k;y$31,k,k;Ak	k,c,c;V	c,j,j;C$32768,c;a4:AQ	j,(J)(d);K$1,W,W;Q	W,I;f	a1;AL(J)(H),G;Q$32,M;AA	LO,I;K	G,I,G;AQ	G,(J)(H);U	a0

TEXT ·Fn27191(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$20,G,H;E	H,H;A(I)(H),J;R	J,a0;C	H,48a;V$4,J,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),G
C	48a,H;a0:C	Y,(I)(H);K$36,G,H;E	H,H;A(I)(H),J;R	J,a1;C	H,48a;V$4,J,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),G
C	48a,H;a1:C	Y,(I)(H);K$48,G,H;E	H,H;A(I)(H),J;R	J,a2;C	H,48a;V$4,J,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I;C	48a,H;a2:A	Y,(I)(H)
O(P)

TEXT ·Fn27192(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;K$44,G,M;E	M,M;A(J)(M),M;K$12,G,T;E	T,T;A(J)(T),T;K$31,T,T;y$1073741792,T,T;Ar	T,M,M;AU$2,M,H;R	H,a0;K$36,G,M;E	M,M;A(J)(M),G;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);a0:
O(P)

TEXT ·Fn27202(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1608(SB),M;K	G,M,M;E	M,M;A(J)(M),M;N	M,a0;C$-1,F
A F,r0+16(FP)
O(P)
a0:K	M<<2,G,M;C	·_consts+1616(SB),T;K	M,T,M;E	M,M;A(J)(M),J;K$1228,J,J;C	I,G;C	J,I;C$148,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27207(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$8,G,M;A	M,84a;C	Y,H;U	a1;a0:AA	LO,J;Z	J,75a;t	HS,d,Y,J;V	J,T,I;C	M,G;C	W,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27038(SB);A	80a,J
C	m+0(FP),F
C	32(F),M;A	76a,T;V$1,T,I;A	I,T;y$31,T,T;X	75a,W;AU	T,W,T;A	T,T;AR	J,T,H
A	l0+8(FP),G
C	M,J;A	84a,M;a1:Q$0,I;Ac	a2;A	H,80a;A	I,76a;K$24,G,T;E	T,T;A(J)(T),T;K$28,G,W;E	W,W;AL(J)(W),J;y$65280,J,W;AN$1,W,$31,W;K$4,W,W;AU$16,W,d;Q	d,T;AM	a0;C	J,j;y$65280,J,J;V	J>>1,j,J;V$4,J,W;U	a0;a2:C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27215(SB),$16-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;C	·_consts+1624(SB),M;K	G<<2,M,G;E	G,G;A(J)(G),G;R	H,a0;C$25341648,F;U	a1;a0:C$25341808,F;a1:K	I<<2,F,I;E	I,I;A(J)(I),I;Ar	I,G,G;A	G,G;C$1000,I;At	I,G,F
C F,r0+24(FP)
O(P)

TEXT ·Fn27221(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;U	a1;a0:V$1,I,I;a1:R	I,a2;K	G,I,J;V$1,J,J;E	J,J;X(H)(J),F;R	F,a0
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27223(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;U	a1;a0:C	32(F),H
A	l0+8(FP),G
A	l1+12(FP),I
a1:K$8,I,J;E	J,J;X(H)(J),H;Aa$7,H;w	a4;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn26909(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;N	F,a2;C	32(I),H;C	I,F
A	l0+8(FP),G
A	l1+12(FP),I
U	a1;a2:C	I,F
A	l0+8(FP),G
C$7,I;C$8541521,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn26098(SB)
C	m+0(FP),F
A	40(F),M;R	M,a0;a3:
O(P)
a4:
O(P)

TEXT ·Fn27249(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$204,G,M;E	M,M;A(J)(M),M;V$1,M,T;C$65535,W;Q	W,T;AC	dl;K$208,G,T;E	T,T;A(J)(T),T;V$1,T,d;Q	W,d;AC	dk;K$216,G,W;E	W,W;A(J)(W),W;Q$65536,W;AC	dj;K$220,G,d;E	d,d;A(J)(d),d;Q$65536,d;AC	di;R	W,a0;Q	M,W;AM	dh;a0:R	d,a1;Q	T,d;AM	dg;a1:Q$0,d;t	NE,d,T,T;Q$0,W;t	NE,W,M,M;UMULL	M,T,M;C$1073741824,T;l	T,M;AC	df;K$236,G,M;E	M,M;A(J)(M),M;V$1,M,M;C$999999999,T;Q	T,M;AC	de;K$232,G,M;E	M,M;A(J)(M),M;V$1,M,M;Q	T,M;AC	dd;K$200,G,M;E	M,M;A(J)(M),M;Q$2,M;AC	dc;K$308,G,T;E	T,T;A(J)(T),T;C$2000000,W;Q	W,T;AC	db;K$316,G,T;E	T,T;A(J)(T),T;Q$63,T;AC	da;K$312,G,W;E	W,W;A(J)(W),W;Q	T,W;AC	d9;K$120,I,T;E	T,T;A(J)(T),T;Q$1,T;AC	d8;K$192,I,W;E	W,W;X(J)(W),W;Q$3,W;AC	d7;K$193,I,d;E	d,d;X(J)(d),d;Q$6,d;AC	d6;K$200,I,d;E	d,d;A(J)(d),d;Q$1,d;AY	d5;K$204,I,d;E	d,d;A(J)(d),d;Q$1,d;AC	d4;K$192,G,d;E	d,d;A(J)(d),d;Q$2,d;AC	d3;K$196,G,j;E	j,j;A(J)(j),j;Q$64,j;AC	d2;K$288,G,j;E	j,j;A(J)(j),j;Q$3,j;AC	d1;K$320,G,c;E	c,c;A(J)(c),c;Q$100,c;AC	d0;K$324,G,c;E	c,c;A(J)(c),c;Q$100,c;AC	cz;K$340,G,c;E	c,c;A(J)(c),c;Q$100,c;AC	cy;K$356,G,c;E	c,c;A(J)(c),c;Q$1,c;AC	cx;K$252,G,c;E	c,c;A(J)(c),c;Q$100,c;AC	cw;K$244,G,c;E	c,c;A(J)(c),c;Q$3,c;AC	cv;K$248,G,k;E	k,k;A(J)(k),k;Q$48,k;AC	cu;Q$2,d;f	a2;N	k,ct;K$364,G,k;E	k,k;A(J)(k),k;N	k,cs;a2:K$64,I,k;E	k,k;A(J)(k),k;Q$47,k;AC	cr;K$68,I,g;E	g,g;A(J)(g),g;Q$47,g;AC	cq;R	g,a3;Q$2,k;C$2,z;t	LS,z,k,k;Q	g,k;AC	cp;a3:K$72,I,k;E	k,k;A(J)(k),k;Q$5,k;AC	co;K$76,I,g;E	g,g;A(J)(g),g;Q$5,g;AC	cn;Q	k,g;AM	cm;K$256,G,g;E	g,g;A(J)(g),g;Q$3,g;AC	cl;K$260,G,g;E	g,g;A(J)(g),g;V$8,g,g;Q$8,g;AC	ck;K$264,G,g;E	g,g;A(J)(g),g;V$8,g,g;Q$8,g;AC	cj;K$268,G,g;E	g,g;A(J)(g),g;Q$4,g;AC	ci;K$272,G,g;E	g,g;A(J)(g),g;V$8,g,g;Q$8,g;AC	ch;K$276,G,g;E	g,g;A(J)(g),g;V$8,g,g;Q$8,g;AC	cg;K$280,G,g;E	g,g;A(J)(g),g;V$1,g,g;Q$62,g;AC	cf;K$284,G,g;E	g,g;A(J)(g),g;V$1,g,g;Q$62,g;AC	ce;K$268,I,g;E	g,g;A(J)(g),g;Q$2,g;AC	cd;K$264,I,g;E	g,g;A(J)(g),g;Q$2,g;AC	cc;K$528,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	cb;K$524,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	ca;K$4,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	c9;K$8,I,g;E	g,g;A(J)(g),g;Q$2,g;AC	c8;E	I,g;A(J)(g),g;AZ$31,g,c7;Q$1,d;C$12,d;C$9,z;t	EQ,d,z,d;Q	g,d;AM	c6;K$12,I,d;E	d,d;A(J)(d),d;Q$6,d;AC	c5;K$240,I,d;E	d,d;A(J)(d),d;Q$2,d;AC	c4;K$376,G,d;E	d,d;A(J)(d),d;Q$1,d;AC	c3;K$244,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	c2;K$92,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	c1;K$28,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	c0;K$32,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	bz;K$36,I,g;E	g,g;A(J)(g),g;Q$6,g;AC	by;K$40,I,g;E	g,g;A(J)(g),g;Q$6,g;AC	bx;K$44,I,g;E	g,g;A(J)(g),g;Q$1,g;AC	bw;K$380,G,g;E	g,g;A(J)(g),g;Q$1,g;AC	bv;R	W,a4;N	d,bu;a4:K$16,I,d;E	d,d;A(J)(d),d;Q$7,d;AC	bt;K$20,I,d;E	d,d;A(J)(d),d;Q$1,d;AC	bs;K$56,I,d;E	d,d;A(J)(d),d;Q$15,d;AC	br;K$60,I,d;E	d,d;A(J)(d),d;Q$6,d;AC	bq;K$104,I,d;E	d,d;A(J)(d),d;Q$63,d;AC	bp;K$224,G,d;E	d,d;A(J)(d),d;V$8,d,z;Q$4,z;AC	bo;K$228,G,z;E	z,z;A(J)(z),z;V$8,z,AF;Q$4,AF;AC	bn;Q	d,z;AC	bm;K$208,I,z;E	z,z;A(J)(z),z;Q$2,z;AC	bl;Q$2,c;AM	a9;K$296,G,z;E	z,z;A(J)(z),z;K$292,G,AF;E	AF,AF;E	z,u;C$2290649225,AK;At	AK,u,u;A(J)(AF),AF;R	AF,bk;Ak$39,u,u;AU$8,u,AK;V	u<<4,AK,AK;Q	AK,z;f	bj;Q$480,z;AM	bi;K	AF,AK,z;V$56,z,z;E	z,z;s(J)(z),F0;s$(0.5),F1;Aq	F1,F0,F0;AP	F0,F0;w	a5;C	Y,z;U	a8;a5:s	·gcf64_c1e0000000000000(SB),F1;AP	F1,F0;AC	a6;C$-2147483648,z;U	a8;a6:s	·gcf64_41e0000000000000(SB),F1;AP	F0,F1;AC	a7;C$2147483647,z;U	a8;a7:Av	F0,z;a8:V$1,u,AF;Q	AF,z;f	bh;a9:K$532,I,z;E	z,z;A(J)(z),z;AJ$1,z;w	ab;N	c,aa;Q$1,z;f	bg;aa:Q	c,z;An	bf;ab:Q$1,M;f	ad;N	g,ac;Q$10,d;AC	be;Q$3,j;U	af;ac:C$9426267,H;U	dm;ad:Q$2,M;f	ae;Q$3,j;U	af;ae:Q$10,d;AC	be;Q$3,j;af:K$912,G,M;E	M,M;A(J)(M),M;f	ag;Q$3,M;AM	ah;C$9163431,H;U	dm;ag:N	M,bd;ah:K$212,I,M;E	M,M;A(J)(M),M;V$1,M,M;Q$21,M;AC	bc;K$216,I,M;E	M,M;A(J)(M),M;V$1,M,M;Q$17,M;AC	bb;K$220,I,M;E	M,M;A(J)(M),M;Q$17,M;AC	ba;K$228,I,d;E	d,d;A(J)(d),d;Q$1,d;AC	b9;K$464,I,d;E	d,d;A(J)(d),d;AR	j,c,j;N	j,ai;C$10001,j;Q	j,d;AM	aj;C$9161164,H;U	dm;ai:N	d,b8;aj:K$80,I,d;E	d,d;A(J)(d),d;Q$8,d;w	b7;y$-4,d,j;Q$4,j;w	b6;Q$11,d;AC	b5;K$100,I,d;E	d,d;A(J)(d),d;Q$1,d;AC	b4;K$176,I,d;E	d,d;A(J)(d),d;Q$2,d;AC	b3;K$256,I,d;E	d,d;A(J)(d),d;Q$16,d;AC	b2;R	T,ak;N	W,b1;K$188,I,T;E	T,T;A(J)(T),T;N	T,b0;ak:K$316,I,T;E	T,T;A(J)(T),T;V$3,T,T;Q$4,T;AC	az;K$320,I,T;E	T,T;A(J)(T),T;Q$1,T;AC	ay;K$428,I,T;E	T,T;A(J)(T),T;Q$1,T;AC	ax;K$432,I,T;E	T,T;A(J)(T),T;Q$1,T;AC	aw;K$436,I,W;E	W,W;A(J)(W),W;Q$1,W;AC	av;N	M,al;AR	T,W,M;N	M,au;al:K$140,I,M;E	M,M;A(J)(M),M;Q$3,M;AC	at;K$508,I,M;E	M,M;A(J)(M),M;Q$3,M;AC	as;K$512,I,M;E	M,M;A(J)(M),M;Q$3,M;AC	ar;K$516,I,M;E	M,M;A(J)(M),M;Q$3,M;AC	aq;K$520,I,M;E	M,M;A(J)(M),M;Q$3,M;AC	ap;K$284,I,M;E	M,M;A(J)(M),M;V$4,M,T;Q$124,T;AC	ao;K$288,I,T;E	T,T;A(J)(T),T;V$4,T,W;Q$124,W;AC	an;Q	M,T;AM	am;C	Y,H;U	dr;am:C$9160137,H;U	dm;an:C$9162115,H;U	dm;ao:C$9162156,H;U	dm;ap:C$9163124,H;U	dm;aq:C$9163087,H;U	dm;ar:C$9163201,H;U	dm;as:C$9163161,H;U	dm;at:C$9162977,H;U	dm;au:C$9480299,H;U	dm;av:C$9163686,H;U	dm;aw:C$9163726,H;U	dm;ax:C$9164229,H;U	dm;ay:C$9164277,H;U	dm;az:C$9162226,H;U	dm;b0:C$9489142,H;U	dm;b1:C$9489203,H;U	dm;b2:C$9162420,H;U	dm;b3:C$9161720,H;U	dm;b4:C$9161422,H;U	dm;b5:C$9163240,H;U	dm;b6:C$9457555,H;U	dm;b7:C$9457428,H;U	dm;b8:C$9475399,H;U	dm;b9:C$9164326,H;U	dm;ba:C$9161642,H;U	dm;bb:C$9161797,H;U	dm;bc:C$9162905,H;U	dm;bd:C$8686526,H;U	dm;be:C$9413262,H;U	dm;bf:C$9451091,H;U	dm;bg:C$9489493,H;U	dm;bh:C$8513686,H;U	dm;bi:C$9448833,H;U	dm;bj:C$9448184,H;U	dm;bk:C$9448101,H;U	dm;bl:C$9164962,H;U	dm;bm:C$8822483,H;U	dm;bn:C$9163349,H;U	dm;bo:C$9163298,H;U	dm;bp:C$9162791,H;U	dm;bq:C$9162562,H;U	dm;br:C$9162595,H;U	dm;bs:C$9163899,H;U	dm;bt:C$9162197,H;U	dm;bu:C$9467908,H;U	dm;bv:C$9164131,H;U	dm;bw:C$9163944,H;U	dm;bx:C$9162501,H;U	dm;by:C$9162530,H;U	dm;bz:C$9163874,H;U	dm;c0:C$9163848,H;U	dm;c1:C$9163974,H;U	dm;c2:C$9164052,H;U	dm;c3:C$9164161,H;U	dm;c4:C$9161890,H;U	dm;c5:C$9162464,H;U	dm;c6:C$9162042,H;U	dm;c7:C$9162042,H;U	dm;c8:C$9163471,H;U	dm;c9:C$9164092,H;U	dm;ca:C$9164018,H;U	dm;cb:C$9163806,H;U	dm;cc:C$9163388,H;U	dm;cd:C$9163510,H;U	dm;ce:C$9162861,H;U	dm;cf:C$9162820,H;U	dm;cg:C$9164435,H;U	dm;ch:C$9164358,H;U	dm;ci:C$9161538,H;U	dm;cj:C$9164515,H;U	dm;ck:C$9164593,H;U	dm;cl:C$9164913,H;U	dm;cm:C$8504267,H;U	dm;cn:C$9162631,H;U	dm;co:C$9162668,H;U	dm;cp:C$9165682,H;U	dm;cq:C$9164763,H;U	dm;cr:C$9164816,H;U	dm;cs:C$9165563,H;U	dm;ct:C$9165594,H;U	dm;cu:C$9161330,H;U	dm;cv:C$9161273,H;U	dm;cw:C$9165353,H;U	dm;cx:C$9161590,H;U	dm;cy:C$9165310,H;U	dm;cz:C$9165233,H;U	dm;d0:C$9165271,H;U	dm;d1:C$9161495,H;U	dm;d2:C$9161379,H;U	dm;d3:C$9161976,H;U	dm;d4:C$9163766,H;U	dm;d5:C$9164197,H;U	dm;d6:C$9164668,H;U	dm;d7:C$9164720,H;U	dm;d8:C$8767191,H;U	dm;d9:C$9159059,H;U	dm;da:C$9162754,H;U	dm;db:C$9165432,H;U	dm;dc:C$9164869,H;U	dm;dd:C$9165519,H;U	dm;de:C$9165475,H;U	dm;df:C$9165196,H;U	dm;dg:C$9158142,H;U	dm;dh:C$9159946,H;U	dm;di:C$9162267,H;U	dm;dj:C$9162316,H;U	dm;dk:C$9162392,H;U	dm;dl:C$9162364,H;dm:E	G,M;A	H,(J)(M);C$8,H;dn:N	H,do
C	F,m+0(FP)
A	G,l0+8(FP)
K$1076,G,G;C$588,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
C	m+0(FP),F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn27256(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,dp;C	F,H;do:C	H,F
A F,r0+16(FP)
O(P)
dp:C	Y,F
A F,r0+16(FP)
O(P)
dq:K$1,H,H;dr:Q$32,H;w	ds;K	I,H,M;K$468,M,M;E	M,M;X(J)(M),M;C	M,T;Q$31,T;w	dq;Q$32,T;w	dq;V$12,T,W;y$255,W,W;C$250,d;y	M,d,M;V$28,T,d;y$255,d,d;Q$28,T;AA	LO,T;Q$254,W;AA	LO,W;y	T,W,T;Q$2,M;AA	NE,M;y	T,M,M;Q$248,d;AA	LO,T;Aa	M,T;f	dq;C$9017900,H;U	dm;ds:K$196,I,M;E	M,M;A(J)(M),M;Q$1000,M;Ag	dt;C$9165394,H;U	dm;dt:K$540,I,M;E	M,M;A(J)(M),M;Q$3,M;Ag	du;C$9163018,H;U	dm;du:K$544,I,M;E	M,M;A(J)(M),M;Q$1,M;Ag	dv;C$8767246,H;U	dm;dv:K$548,I,M;E	M,M;A(J)(M),M;Q$1,M;Ag	dw;C$8767367,H;U	dm;dw:K$124,I,M;E	M,M;A(J)(M),M;Q$3,M;Ag	dx;C$9163056,H;U	dm;dx:K$560,I,M;E	M,M;A(J)(M),M;Q$1,M;Ag	dy;C$8767287,H;U	dm;dy:K$564,I,M;E	M,M;A(J)(M),M;Q$1,M;Ag	dz;C$8767325,H;U	dm;dz:K$572,I,M;E	M,M;A(J)(M),M;Q$1,M;Ag	e0;C$8767217,H;U	dm;e0:K$568,I,M;E	M,M;A(J)(M),M;K$1,M,T;Q$6,T;Ag	e1;C$9162705,H;U	dm;e1:AJ$1,M;w	e2;Q	k,M;An	e4;e2:K$576,I,M;E	M,M;A(J)(M),M;V$1,M,M;Q$2,M;AB	e3;C	Y,H;U	dn;e3:C$9163545,H;U	dm;e4:C$8504418,H;U	dm

TEXT ·Fn27251(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$2824,G,G;E	G,G;A(H)(G),G;K$228,G,G;E	G,G;E	I,I;A(H)(I),I;A(H)(G),G;Q$127,I;AY	a0;C	·_consts+1632(SB),J;K	G,J,G;E	G,G;A	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27394(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;AW$31,I,a0;C$8,F
A F,r0+16(FP)
O(P)
a0:K$2824,G,G;E	G,G;A(H)(G),G;K$228,G,G;E	G,G;A(H)(G),G;C	·_consts+1640(SB),J;K	G,J,J;E	J,J;A	I,(H)(J);C	·_consts+1648(SB),I;K	G,I,G;E	G,G;A	Y,(H)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27397(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;Q$1,I;AC	a0;K$2824,G,G;E	G,G;A(H)(G),G;K$228,G,G;E	G,G;A(H)(G),G;C	·_consts+1656(SB),J;K	G,J,G;E	G,G;A	I,(H)(G);C	Y,F;U	a1;a0:C$8,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn27398(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;AW$31,I,a0;C$8,F
A F,r0+16(FP)
O(P)
a0:K$1908,G,J;E	J,J;A	I,(H)(J);K$2824,G,G;E	G,G;A(H)(G),G;K$228,G,G;E	G,G;A(H)(G),G;C	·_consts+1648(SB),I;K	G,I,G;E	G,G;A	Y,(H)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27417(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;E	I,M;A(J)(M),M;N	M,a0;C$8,F
A F,r0+16(FP)
O(P)
a0:K$2824,G,T;E	T,T;A(J)(T),T;K$228,T,T;E	T,T;A(J)(T),J;C$257952,T;K	T,J,I;C	M,G;C$64,H;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2744(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;C	·_consts+296(SB),T;K	G,T,T;E	T,T;A(F)(T),T;E	I,I;A	T,(F)(I);C	·_consts+304(SB),I;K	G,I,I;E	I,I;A(F)(I),I;E	H,H;A	I,(F)(H);C	·_consts+312(SB),I;K	G,I,I;E	I,I;A(F)(I),I;E	J,H;A	I,(F)(H);C	·_consts+320(SB),I;K	G,I,G;E	G,G;A(F)(G),G;E	M,I;A	G,(F)(I)
O(P)

TEXT ·Fn27463(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;C	·_consts+1664(SB),T;K	G,T,T;E	T,T;C$-1,W;A	W,(M)(T);C	·_consts+1672(SB),T;K	G,T,T;E	T,T;A(M)(T),T;E	T,T;A(M)(T),T;K$155,T,T;E	T,T;AL(M)(T),M;C$86064,T;K	T,G,I;y$7,M,H;C$1,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn27462(SB)
O(P)

TEXT ·Fn2747(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C$24,G;C F,8a;A G,16a;L ·gcasmFwdFn11474(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;R	F,a0;C	32(I),G;K$20,F,I;E	I,I
A	l3+20(FP),H
A	H,(G)(I);K$16,F,I;E	I,I
A	l2+16(FP),H
A	H,(G)(I);K$12,F,I;E	I,I
A	l1+12(FP),H
A	H,(G)(I);K$4,F,I;E	I,I
A	l0+8(FP),H
A	H,(G)(I);E	F,I;A	Y,(G)(I);a0:
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn27471(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K	G,I,G;U	a1;a0:V$1,G,G;a1:E	G,I;X(F)(I),H;K$1,H,H;Z	H,(F)(I);y$255,H,I;Q	H,I;f	a0
O(P)

TEXT ·Fn27485(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
K	I,I,J;Q	J,G;AM	a3;Q	J,H;Ag	a0;C	H,G;U	a2;a0:Q	I,H;AM	a1;V	I,H,G;K	G,G,G;U	a2;a1:V	H,I,I;K	I,I,I;V$1,I,G;a2:y$65535,G,F
A F,r0+24(FP)
O(P)
a3:V	I,G,I;V$1,I,I;V	H,G,G;V$1,G,G;y$65535,G,G;Ay$1,I,$16,H;Q	G,H;AM	a5;y$65535,I,I;Q	I,G;AM	a4;V	I,G,G;K	G,G,G;U	a5;a4:V	G,I,I;K	I,I,I;V$1,I,G;a5:y$65535,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn27489(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
K	G,G,J;V$1,J,J;y$65535,J,J;A	J,68a;K	G,I,M;V$1,M,M;y$65535,M,I;K	G,H,M;V$1,M,M;y$65535,M,H;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·Fn27485(SB);A 32a,F;A	68a,J;C	Y,G;C	Y,I;C$-1,H;U	a1;a0:K$1,G,G;C	M,I;C	T,H;a1:A	I,M;K$2,G,T;Q$0,G;C$3,W;t	NE,T,W,T;A	T,T;y$31,T,T;AU	T,W,d;A	d,d;K	d,M,d;Q	d,J;Ac	a2;C$1,I;AU	T,I,T;A	T,T;K	M,T,M;K$1,H,T;Q	M,F;AE	a0;Q$1,T;CSINC	LS,I,H,I;K	G,I,G;K$3,G,G;U	a5;a2:V	I,J,H;y$65535,H,H;Q$2,H;AM	a3;V	I,F,I;y$65535,I,I;BA	H,J;AS$31,J,J;A	J,M;y$31,M,M;C$2,T;AU	M,T,M;V	H,M,H;Q	H,I;AA	GE,I;K	J,I,I;U	a4;a3:C	Y,I;a4:K	G,I,G;a5:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn27499(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$436,G,H;E	H,H;A(I)(H),H;R	H,a2;K$450,G,H;E	H,H;X(I)(H),H;Q$1,H;f	a0;E	G,G;X(I)(G),G;Q$0,G;AA	EQ,G;U	a1;a0:C$1,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27510(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;A	80(F),H;A	H,60a;V$16,H,J;A	J,80(F);V$4,H,H;E	H,H;A	Y,(I)(H);E	G,G;C	G,64a;STP(F,G),8a;L ·gcasmFwdFn26906(SB);A 24a,F;Q$8,F;AC	a3;A	60a,G;Q$4,G;w	a2
A	l1+12(FP),I
R	I,a1;Q$4,F;AC	a0
C	m+0(FP),H
C	32(H),J;C	64a,M;C	Y,T;U	a6;a0:C$-1,F;U	a4;a1:C$-1,F;U	a4;a2:C$-1,F;U	a4;a3:C$-1,F;a4:A	60a,G
C	m+0(FP),I
A	G,80(I);Q$0,F;AA	NE,F
A F,r0+16(FP)
O(P)
a5:y$127,M,W;K	I,T,d;E	d,d;Ak$7,M,M;K$1,T,T;l$0,M;C$-128,j;t	NE,j,Y,c;AR	c,W,W;Z	W,(J)(d);a6:Q	T,F;f	a5;V$4,G,I;E	I,I;A	F,(J)(I);C	Y,F;U	a4

TEXT ·Fn27563(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+1680(SB),H;K	G,H,H;E	H,H;A(I)(H),H;Q$1,H;Ag	a0;C	Y,G;U	a2;a0:C	·_consts+1688(SB),H;K	G,H,H;E	H,H;A(I)(H),H;Q$1,H;Ag	a1;C	Y,G;U	a2;a1:C	·_consts+1696(SB),H;K	G,H,G;E	G,G;A(I)(G),G;Q$2,G;AA	LO,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27567(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
E	G,I;s	I,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;s	F0,I;Q$1,I;w	a0;C	Y,G;U	a2;a0:RBITW	G,G;BA	G,G;Q$7,G;Ag	a1;C	Y,G;U	a2;a1:Ay$3,G,$29,G;C$1084251531714232320,I;Ak	G,I,G;a2:y$255,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn27568(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+1704(SB),H;K	G,H,H;E	H,H;A(I)(H),H;N	H,a1;E	G,H;A(I)(H),H;C	·_consts+1712(SB),J;K	H,J,H;E	H,H;A(I)(H),H;N	H,a0;C$1,F
A F,r0+16(FP)
O(P)
a0:C	·_consts+1720(SB),H;K	G,H,G;E	G,G;X(I)(G),G;Q$1,G;AA	EQ,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2761(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8467207,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn27628(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;C	H,T;C	Y,W;C	Y,d;U	a1;a0:K$2,H,H;K$1,d,d;C	k,W;a1:E	H,j;AL(M)(j),j;C$-32768,c;V	j,c,k;K	j,W,W;V	W,c,W;y$65535,W,W;Q$4,W;AC	a2;C$4,W;a2:C$32767,g;Q	g,W;AM	a3;C$32767,W;a3:C	·_consts+1728(SB),g;K	d<<2,G,z;E	z,z;BA	W,AF;AS$31,AF,AF;C$14,u;V	AF,u,AF;A	AF,AK;y$31,AK,AK;AU	AK,W,W;AU$8,W,W;K$16384,W,W;E	W,W;C$255,AK;V	W>>15,AK,AD;AN$23,AD,$9,AD;AR	W>>15,AD,W;y$255,W,W;K	W<<1,g,W;E	W,W;AL(M)(W),W;K	AF<<9,W,W;A	W,(M)(z);N	j,a0
C	F,m+0(FP)
A	I,l1+12(FP)
A	T,68a
A	J,l3+20(FP)
E	I,W;A(M)(W),G;K$10,T,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27624(SB)
C	m+0(FP),F
C	32(F),J
A	l1+12(FP),M
K$4,M,M;E	M,M;A(J)(M),G;A	68a,J;K$148,J,I
A	l3+20(FP),H
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27624(SB)
O(P)

TEXT ·Fn27924(SB),$128-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),j;A	80(F),c;A	c,96a;V$16,c,k;A	k,100a;V$32,c,d;A	d,80(F);V$24,c,k;E	k,k;C	k,112a;C	Y,(j)(k);E	d,k;C	k,104a;C	Y,(j)(k);V$24,c,W;C$8,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;L ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),c;C	112a,k;C(c)(k),k;K$8,k,k;Ak$4,k,k
A	l4+24(FP),g
E	g,g;A	k,(c)(g);C	104a,k;C(c)(k),k;K$2,k,k;Ak$2,k,k;A	96a,z;V$4,z,AF;E	AF,AF;A	k,(c)(AF);A	100a,k;A	k,80(j);A(c)(g),F;A	z,80(j)
A F,r0+32(FP)
O(P)

TEXT ·Fn27925(SB),$128-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),j;A	80(F),c;A	c,96a;V$16,c,k;A	k,100a;V$32,c,d;A	d,80(F);V$24,c,k;E	k,k;C	k,112a;C	Y,(j)(k);E	d,k;C	k,104a;C	Y,(j)(k);V$24,c,W;C$8,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;L ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),c;C	112a,k;C(c)(k),k;K$128,k,k;Ak$8,k,k
A	l4+24(FP),g
E	g,g;A	k,(c)(g);C	104a,k;C(c)(k),k;K$8,k,k;Ak$4,k,k;A	96a,z;V$4,z,AF;E	AF,AF;A	k,(c)(AF);A	100a,k;A	k,80(j);A(c)(g),F;A	z,80(j)
A F,r0+32(FP)
O(P)

TEXT ·Fn28204(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$128,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28210(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$128,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28216(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$128,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28222(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28228(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28234(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28240(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28246(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28252(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28258(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28263(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28268(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28273(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28276(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$4,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28279(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28282(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28286(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28289(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$4,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28293(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28297(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28301(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28306(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28201(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28318(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$128,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28324(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$128,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28330(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$128,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28336(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28342(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28348(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28354(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28360(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28366(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28372(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28377(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28382(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28387(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28390(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$4,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28393(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28396(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28400(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$4,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28403(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$4,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28407(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$8,M;C$32,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28411(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$32,M;C$8,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28415(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$16,M;C$64,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28420(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),W;C	Y,T;U	a1;a0:A	T,100a;K	H,T,d;E	d,d;A(W)(d),H;C$64,M;C$16,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),d;A	100a,j
A	l4+24(FP),M
K	M,j,c;E	c,c;A	F,(d)(c);K$4,j,T;C	W,F
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
C	d,W;a1:Q$16,T;f	a0
O(P)

TEXT ·Fn28521(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;E	G,J;FMOVS(F)(J),F0;K	H<<2,G,G;E	G,G;FMOVS(F)(G),F1;E	I,G;K	H<<2,I,I;E	I,I;FADDS	F1,F0,F2;FSUBS	F1,F0,F0;FMOVS	F2,(F)(G);FMOVS	F0,(F)(I)
O(P)

TEXT ·Fn28551(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,48a;A(I)(H),J;R	J,a0;V$4,J,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),G
C	48a,H;a0:K$4,G,J;E	J,J;A(I)(J),J;R	J,a1;V$4,J,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),G
C	48a,H;a1:K$8,G,J;E	J,J;A(I)(J),M;R	M,a2;C	J,40a;V$4,M,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I;C	48a,H;C	40a,J;a2:C	Y,(I)(J);C	Y,(I)(H)
O(P)

TEXT ·Fn28570(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,48a;A(I)(H),J;U	a1;a0:K$664,J,H;E	H,H;V$4,J,J;E	J,J;A(I)(J),G;A(I)(H),I;A	I,44a;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;C	48a,H;A	44a,J;a1:N	J,a0;C	Y,(I)(H)
O(P)

TEXT ·Fn28571(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	Y,F;U	a1;a0:V$1,I,I;K$2,G,G;a1:E	G,J;AQ(H)(J),J;Ar	J,J,J;E	J,J;K	J,F,F;Q$1,I;f	a0
C F,r0+16(FP)
O(P)

TEXT ·Fn28579(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$40,G,J;E	J,J;A(H)(J),J;K$32,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$40,I,J;E	J,J;A(H)(J),J;A	J,140a;K$32,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28582(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$44,G,J;E	J,J;A(H)(J),J;K$36,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$44,I,J;E	J,J;A(H)(J),J;A	J,140a;K$36,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28583(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$48,G,J;E	J,J;A(H)(J),J;K$36,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$48,I,J;E	J,J;A(H)(J),J;A	J,140a;K$36,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28574(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28587(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$40,G,J;E	J,J;A(H)(J),J;K$32,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$40,I,J;E	J,J;A(H)(J),J;A	J,140a;K$32,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28575(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28591(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$44,G,J;E	J,J;A(H)(J),J;K$36,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$44,I,J;E	J,J;A(H)(J),J;A	J,140a;K$36,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28575(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28592(SB),$176-40
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$48,G,J;E	J,J;A(H)(J),J;K$36,G,W;E	W,W;A(H)(W),W;A	W,136a;AO	W,J,M,J;A	J,148a;K$48,I,J;E	J,J;A(H)(J),J;A	J,140a;K$36,I,I;E	I,I;A(H)(I),I;A	I,132a;C	T,F;C$16,G;R G,gcasmdivs124;AJ$1,G;w gcasmdivs124;Aj G,F,F;B gcasmdivd124;gcasmdivs124:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd124:A	F,112a
A	l3+20(FP),F
C$16,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,104a;A	140a,I;A	132a,J
A	l4+24(FP),H
AO	J,I,H,I
A	l3+20(FP),H
V	F<<4,H,M;A	148a,T
A	l2+16(FP),W
K	W,T,T;A	T,120a;K	W,I,I;A	I,116a
A	l5+28(FP),W
A	112a,d;V	d<<4,W,j;Q$0,M;AY	a0;C	Y,G;U	a1;a0:A	j,108a;A	M,124a;V	M,H,d;K	d,T,G;K	d,I,H
C	m+0(FP),F
A	136a,I;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;A	116a,I
A	l3+20(FP),H
A	132a,J;A	124a,M;A	120a,T
A	l5+28(FP),W
A	112a,d;A	108a,j;C	F,G;A	104a,F;a1:Q$0,j;Ac	a2;C	G,160a;V	j,W,W;A	136a,d;AO	W,T,d,G;AO	W,I,J,W;V	M,H,M
C	m+0(FP),F
C	d,I;C	W,H;C	j,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28589(SB);C 40a,F;C	160a,W;K	F,W,G;A	104a,F;A	116a,I;A	132a,J;A	120a,T;A	112a,d;a2:Q$0,d;t	GT,d,Y,W;A	W,88a;Q$0,F;t	GT,F,Y,d;A	d,144a
C	m+0(FP),F
A	136a,j;C	Y,H;U	a4;a3:K	j<<4,T,T;K	J<<4,I,I;K$1,H,H;a4:Q	W,H;w	a7;A	I,96a;A	T,100a;A	H,92a;C	Y,M;U	a6;a5:C	G,152a;A	M,128a;K	T,M,G;K	I,M,H;C	j,I;C$16,M;C	M,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn28575(SB);C 40a,F;C	152a,W;K	F,W,G;A	128a,W;K$16,W,M
C	m+0(FP),F
A	96a,I;A	92a,H;A	132a,J;A	100a,T;A	88a,W;A	144a,d;A	136a,j;a6:AU$4,d,c;Q	c,M;f	a5;U	a3;a7:C	G,F
C F,r0+32(FP)
O(P)

TEXT ·Fn28598(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	Y,F;U	a1;a0:K$1,F,F;a1:Q$8,F;w	a2;E	G,I;A	F,H;y$31,H,H;Ak	H,I,I;AW$0,I,a0;U	a3;a2:C$-1,F;a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn28608(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+1704(SB),H;K	G,H,H;E	H,H;A(I)(H),H;R	H,a0;C	Y,G;U	a2;a0:C	·_consts+1736(SB),H;K	G,H,H;E	H,H;A(I)(H),H;Q$0,H;AY	a1;C	Y,G;U	a2;a1:C	·_consts+1720(SB),H;K	G,H,G;E	G,G;X(I)(G),G;Q$1,G;AA	EQ,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn2862(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$3,I,H;E	H,H;X(F)(H),H;E	G,J;Z	H,(F)(J);K$2,I,H;E	H,H;X(F)(H),H;K$1,G,J;E	J,J;Z	H,(F)(J);K$1,I,H;E	H,H;X(F)(H),H;K$2,G,J;E	J,J;Z	H,(F)(J);E	I,I;X(F)(I),I;K$3,G,G;E	G,G;Z	I,(F)(G)
O(P)

TEXT ·Fn29148(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
E	G,I;s	I,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;s	F0,I;Q$1,I;w	a0;C$6,G;U	a2;a0:RBITW	G,G;BA	G,G;Q$6,G;Ag	a1;C$6,G;U	a2;a1:Ay$3,G,$29,G;C$3387621145314822,I;Ak	G,I,G;a2:y$255,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29162(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;E	G,J;A(H)(J),J;C	·_consts+1744(SB),M;K	J,M,M;E	M,M;A(H)(M),M;K$12,M,M;E	M,M;A(H)(M),M;R	M,a1;C	·_consts+1712(SB),T;K	J,T,T;E	T,T;A(H)(T),T;N	T,a1;K$244,J,J;E	J,J;A	80(F),T;V$176,T,W;V$156,T,d;E	d,d;V$160,T,j;E	j,j;V$168,T,c;E	c,c;A(H)(J),G;A	W,80(F);C$240,J;A	J,(H)(d);A	M,(H)(j);C$1,J;A	J,(H)(c);R	G,a0
C	F,m+0(FP)
A	T,52a;V$168,T,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn26103(SB)
C	m+0(FP),F
A	52a,T;a0:A	T,80(F);a1:
O(P)

TEXT ·Fn29179(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	G,G;A(F)(G),H;R	H,a0;E	H,H;A(F)(H),J;V$1,J,J;A	J,(F)(H);a0:A	I,(F)(G);E	I,G;A(F)(G),I;K$1,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn29230(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;C	Y,H;U	a1;a0:K	G,H,J;E	J,J;A(F)(J),J;K	I,H,M;E	M,M;K	J,J,J;A	J,(F)(M);K$4,H,H;a1:Q$32,H;f	a0
O(P)

TEXT ·Fn2925(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$24,G,I;E	I,I;A	Y,(F)(I);K$16,G,I;E	I,I;C$3285377520,H;C	H,(F)(I);K$8,G,I;E	I,I;C$1167088121787636990,H;C	H,(F)(I);E	G,G;C$-1167088121787636991,I;C	I,(F)(G)
O(P)

TEXT ·Fn29251(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),J;K$1,J,M;E	G,T;A(H)(T),T;K$40,G,G;E	G,G;Q	M,T;t	LE,T,Y,M;V	M,J,M;K$1,M,M;A	M,(H)(I);A(H)(G),G;C$176,I;AO	J,G,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29262(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Q$16,G;C$16,I;t	LE,I,G,G;C$-1,F;U	a1;a0:C	I,F;a1:K$1,F,I;A	I,H;y$31,H,H;AU	H,G,H;Q$1023,H;An	a0;Q$9,I;C$9,G;CSINC	HS,G,F,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29276(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;K$8,G,T;E	T,T;A(M)(T),T;E	G,W;A(M)(W),W;K$12,G,d;E	d,d;A(M)(d),d;K$4,G,G;E	G,G;A(M)(G),G;V	J,I,M;V	J,H,j;K	I,J,I;K	H,J,H;Q	M,T;AA	LE,J;Q	j,W;AA	LE,M;y	M,J,J;Q	I,d;AA	GE,I;y	I,J,I;Q	H,G;AA	GE,G;y	I,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn29286(SB),$112-44
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
A l6+32(FP),W
A l7+36(FP),d
R	d,a0;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;A W,40a;L ·gcasmFwdFn29289(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;N	d,a1
A F,r0+40(FP)
O(P)
a0:C	H,I;C	J,H;C	M,J;C	T,M;C	W,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn29290(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a2;a1:C	Y,F
A F,r0+40(FP)
O(P)
a2:
A F,r0+40(FP)
O(P)

TEXT ·Fn29335(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
N	G,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:BA	G,H;K$32,H,H;C$64,J;V	H,J,H;AU$9,H,J;A	H,H;y$31,H,H;C$1,M;AU	H,M,H;V	G,H,G;V$512,J,H;Q	G,I;t	LT,H,J,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29353(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$255,I;f	a0;C$255,G;U	a8;a0:Q$3,G;AY	a1;R	G,a6;V$1,G,H;Q$1,H;Ag	a5;Q$3,G;f	a3;C$1,G;U	a6;a1:Q$6,G;AY	a2;Q$5,G;Ac	a5;Q$6,G;f	a3;C$2,G;U	a6;a2:Q$8,G;Ac	a5;Q$9,G;f	a3;C$3,G;U	a6;a3:Q$12,G;f	a4;C$4,G;U	a6;a4:Q$15,G;f	a5;C$5,G;U	a6;a5:C$6,G;a6:Q$5,G;Ag	a7;C$255,G;U	a8;a7:C	32(F),H;K	I,I,I;K	I<<1,I,I;K	G,I,G;C	·_consts+1752(SB),I;K	I,G,G;E	G,G;X(H)(G),G;a8:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29363(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;Q$1,H;AY	a0;C$1,H;a0:V$1,H,M;y$255,M,M;C	32(F),F;Q$7,M;AC	a1;K	H<<2,G,H;K$216,H,H;E	H,H;A(F)(H),H;AJ$1,H;f	a2;a1:C	Y,H;U	a3;a2:K	H<<4,G,H;K$268,H,H;a3:C	·_consts+1760(SB),M;K	I,M,M;E	M,M;A	H,(F)(M);Q$1,J;AY	a4;C$1,J;a4:V$1,J,H;y$255,H,H;Q$7,H;AC	a5;K	J<<2,G,H;K$216,H,H;E	H,H;A(F)(H),H;AJ$1,H;f	a6;a5:C	Y,G;U	a7;a6:K	H<<4,G,G;K$268,G,G;a7:C	·_consts+1768(SB),H;K	I,H,I;E	I,I;A	G,(F)(I)
O(P)

TEXT ·Fn29364(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4048,G,J;E	J,J;A(H)(J),J;E	J,J;A(H)(J),J;K$155,J,J;E	J,J;AL(H)(J),J;y$7,J,J;K	J<<2,G,G;C	·_consts+1776(SB),J;K	G,J,G;E	G,G;A(H)(G),G;R	G,a0;C	Y,G;U	a1;a0:C	·_consts+1784(SB),G;K	I,G,G;E	G,G;X(H)(G),G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29367(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(F),H;n	·_consts+1784(SB),(J,M);K	I,M,I;E	I,I;X(H)(I),I;K	G,J,G;E	G,G;X(H)(G),G;C	·_consts+1800(SB),J;K	G,J,J;E	J,J;X(H)(J),H;Q	I,H;t	HI,I,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29389(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+1808(SB),J;K	I,J,I;E	I,I;X(H)(I),I;K$4092,G,J;E	J,J;A(H)(J),J;AW$31,J,a0;K$24,G,G;E	G,G;A(H)(G),G;C	J,H;K$3,G,G;A	G,G;y$31,G,G;Aw	G,H,G;K	I,G,I;a0:As$2,I,$30,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29390(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+1816(SB),J;K	I,J,I;E	I,I;X(H)(I),I;K$4084,G,J;E	J,J;A(H)(J),J;AW$31,J,a0;K$20,G,G;E	G,G;A(H)(G),G;C	J,H;K$3,G,G;A	G,G;y$31,G,G;Aw	G,H,G;K	I,G,I;a0:As$2,I,$30,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29405(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
E	I,J;K	J>>31,I,J;y$-2,J,J;V	J,I,J;N	H,a0
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,44a;L ·gcasmH331(SB)
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	44a,J;a0:AJ$1,H;f	a1;C	Y,M;U	a2;a1:R	H,a3;REMW	H,G,M;a2:V$1,I,I;A	I,52a;Q$0,M;t	NE,M,H,I;K	J,I,I;V$1,I,F;C$2,G;R G,gcasmdivs140;AJ$1,G;w gcasmdivs140;Aj G,F,F;B gcasmdivd140;gcasmdivs140:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd140:A	F,48a;A	52a,F;C$2,G;R G,gcasmdivs156;AJ$1,G;w gcasmdivs156;Aj G,F,F;B gcasmdivd156;gcasmdivs156:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd156:A	48a,I;Q	I,F;t	GT,I,F,F
A F,r0+24(FP)
O(P)
a3:L	Tdiv(SB);v$0

TEXT ·Fn29450(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;Q$0,H;t	GT,H,Y,H;C	Y,J;U	a1;a0:K$1,J,J;a1:Q	H,J;w	ab;AU$6,J,M;V	J<<3,M,M;K	I,M,M;K$40,M,T;E	T,T;C	Y,(F)(T);K$32,M,W;E	W,W;C	Y,(F)(W);K$24,M,d;E	d,d;C	Y,(F)(d);K$16,M,j;E	j,j;C	Y,(F)(j);K$4,M,c;E	c,c;A(F)(c),c;E	M,k;A(F)(k),k;V	k,c,g;K$1,g,g;AU$8,k,z;V	k<<4,z,z;K	G,z,z;V$208,z,z;Au	g,F0;C	k,g;s	Y,F1;s	Y,F2;s	Y,F3;s	Y,F4;U	a3;a2:Am	F0,F5,F5;Aq	F6,F5,F5;s	F5,(F)(u);K$1,k,k;C	AF,z;a3:Q	c,k;AY	a0;K$240,z,AF;E	AF,u;s(F)(u),F5;Q$0,J;AA	EQ,u;Q	g,k;AA	LE,AK;Aa	AK,u;f	a8;K$248,z,u;E	u,u;E	z,AK;s(F)(AK),F6;s(F)(u),F7;AP	F5,F6;BPL	a4;s	F5,F6;U	a5;a4:s	F6,F8;s	F5,F6;s	F8,F5;a5:s	·gcf64_3f50624dd2f1a9fc(SB),F8;AP	F5,F8;BPL	a6;Q$0,J;U	a7;a6:Q$0,J;s	·gcf64_3f50624dd2f1a9fc(SB),F5;a7:AA	NE,u;V	g,u,u;K	c,u,u;Am	F5,F7,F5;Au	u,F7;Am	F7,F5,F5;Aq	F5,F1,F1;s	F1,(F)(d);U	a9;a8:s	F5,F6;s	·gcf64_3f50624dd2f1a9fc(SB),F8;a9:K$224,z,u;E	u,u;K$424,z,AK;E	AK,AK;Am	F0,F6,F5;Aq	F4,F5,F4;s	F4,(F)(T);s(F)(u),F5;Am	F0,F5,F5;Aq	F3,F5,F3;s	F3,(F)(W);s(F)(AK),F5;AP	F5,F8;BMI	aa;s	·gcf64_3f50624dd2f1a9fc(SB),F5;aa:K$8,M,u;E	u,u;K$416,z,z;E	z,z;Am	F0,F5,F5;Aq	F2,F5,F2;s	F2,(F)(j);s(F)(z),F5;s(F)(u),F6;AP	F5,F8;BMI	a2;s	·gcf64_3f50624dd2f1a9fc(SB),F5;U	a2;ab:
O(P)

TEXT ·Fn29487(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
s l2+16(FP),F0
C	32(F),H;n	·_consts+1824(SB),(J,M);K	G,J,J;E	J,J;K	G,M,M;E	M,M;X(H)(M),M;Z	M,71a;n	·_consts+1840(SB),(M,T);K	G,M,M;E	M,M;K	G,T,T;E	T,T;A(H)(T),T;A	T,72a;C	·_consts+1856(SB),T;K	G,T,T;E	T,T;A(H)(T),T;K$72,T,T;E	T,T;A(H)(T),T;A	T,84a;A(H)(J),J;A	J,80a;A(H)(M),H;A	H,76a;C	I,G;C	T,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn29485(SB);s 24a,F0
C	m+0(FP),H
C	32(H),H;C	·_consts+1864(SB),J
A	l0+8(FP),M
K	M,J,J;E	J,J;A(H)(J),J;A	72a,T;Q$0,T;X	71a,W;Q$0,W;C$750000,d;C$1000000,j;t	NE,d,j,d;C$1500000,j;C$2000000,c;t	NE,j,c,j;Q$0,T;t	NE,d,j,T;R	W,a0;A	76a,F;R	F,a0;Q$1,J;w	a9;a0:N	W,am;Q$1,J;f	am;A	84a,G;Q$8,G;f	am;C	·_consts+1872(SB),G;K	M,G,G;E	G,G;A(H)(G),G;R	G,am;C	·_consts+1880(SB),G;K	M,G,G;E	G,G;A(H)(G),G;R	G,am;C	·_consts+1888(SB),G;K	M,G,G;E	G,G;A(H)(G),G;N	G,am;C	·_consts+1896(SB),G;K	M,G,G;E	G,G;A(H)(G),G;Q$70,G;AY	am;C	·_consts+1904(SB),I;K	M,I,I;E	I,I;A(H)(I),I;R	I,a5;n	·_consts+1912(SB),(J,W);K	M,J,J;E	J,J;A(H)(J),J;K	M,W,W;E	W,W;A(H)(W),W;Q	J,W;AY	a5;C	·_consts+1928(SB),G;K	M,G,G;E	G,G;A(H)(G),G;AU$2,G,J;Q	J,I;Ac	a1;C	·_consts+1936(SB),J;K	J,M,J;E	J,J;C(H)(J),J;l$501,J;AB	a4;a1:K	G,G,J;Q	J,I;Ac	a2;C	·_consts+1936(SB),J;K	J,M,J;E	J,J;C(H)(J),H;l$201,H;AB	a3;a2:Q	I,G;AA	LT,G;A	G,G;y$31,G,G;AU	G,T,T;U	am;a3:AU$2,T,T;U	am;a4:AU$3,T,T;U	am;a5:C	·_consts+1936(SB),I;K	I,M,I;E	I,I;C(H)(I),I;l$1000,I;AC	a8;l$501,I;AM	a6;R	G,a8;Q$9,G;Ac	a7;a6:l$400,I;AA	HI,G;A	G,G;y$31,G,G;AU	G,T,T;U	am;a7:AU$2,T,T;U	am;a8:AU$3,T,T;U	am;a9:C	·_consts+1944(SB),G;K	M,G,G;E	G,G;C(H)(G),G;CMN$1,G;w	am;C	·_consts+1824(SB),I;K	M,I,I;E	I,I;UCVTFD	G,F1;FSQRTD	F1,F1;A(H)(I),G;AP	F1,F1;w	aa;C	Y,I;U	ad;aa:s	·gcf64_c1e0000000000000(SB),F2;AP	F2,F1;AC	ab;C$-2147483648,I;U	ad;ab:s	·gcf64_41e0000000000000(SB),F3;AP	F1,F3;AC	ac;C$2147483647,I;U	ad;ac:Av	F1,I;ad:AU$9,I,I;C	·_consts+1952(SB),J;K	M,J,J;E	J,J;Au	I,F1;Au	G,F2;Am	F2,F1,F1;A(H)(J),G;N	G,ah;s	·gcf64_41124f8000000000(SB),F2;Am	F1,F2,F2;AP	F2,F2;w	ae;C	Y,G;U	ah;ae:s	·gcf64_c1e0000000000000(SB),F3;AP	F3,F2;AC	af;C$-2147483648,G;U	ah;af:s	·gcf64_41e0000000000000(SB),F4;AP	F2,F4;AC	ag;C$2147483647,G;U	ah;ag:Av	F2,G;ah:Au	G,F2;FMULD	F2,F1,F1;AP	F1,F1;w	ai;C	Y,G;U	al;ai:s	·gcf64_c1e0000000000000(SB),F2;AP	F2,F1;AC	aj;C$-2147483648,G;U	al;aj:s	·gcf64_41e0000000000000(SB),F3;AP	F1,F3;AC	ak;C$2147483647,G;U	al;ak:Av	F1,G;al:C$20000,I;Q	I,G;C$20000,I;t	LE,I,G,G;C$170000,I;Q	I,G;C$170000,I;t	GE,I,G,T;am:E	T,G;Az	G,F1
s	l2+16(FP),F2
FMULD	F2,F1,F1;Am	F0,F1,F0;AP	F0,F0;w	an;C	Y,G;U	aq;an:s	·gcf64_c1e0000000000000(SB),F1;AP	F1,F0;AC	ao;C$-2147483648,G;U	aq;ao:s	·gcf64_41e0000000000000(SB),F1;AP	F0,F1;AC	ap;C$2147483647,G;U	aq;ap:Av	F0,G;aq:A	80a,I;Ar	G,I,G;As$9,G,$23,G;Q$200,G;C$200,I;t	LE,I,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn29494(SB),$112-44
D
C m+0(FP),F
A l0+8(FP),G
s l1+16(FP),F0
s l2+24(FP),F1
A l3+32(FP),I
C	32(F),H;K$584,G,J;E	J,J;C	J,96a;K$580,G,M;E	M,M;C	M,88a;A(H)(J),T;A(H)(M),W;U	a1;a0:A	W,76a;K	W,T,H;As$1,H,$31,G;A	G,68a;C F,8a;S(G,I),16a;L ·gcasmFwdFn29485(SB);s 24a,F0
C	m+0(FP),F
C	32(F),H
s	l1+16(FP),F1
AP	F1,F0;A	84a,J;A	68a,M;CSINC	PL,J,M,T;A	76a,J;t	MI,J,M,W
A	l3+32(FP),I
C	96a,J;C	88a,M;s	F1,F0
s	l2+24(FP),F1
a1:A	T,84a;Q	W,T;An	a0;A(H)(J),J;A(H)(M),H;U	a3;a2:A	H,72a;A	J,80a;K	H,J,H;As$1,H,$31,G;A	G,64a;C F,8a;S(G,I),16a;L ·gcasmFwdFn29485(SB);s 24a,F0;v$0
s	l2+24(FP),F1
AP	F1,F0;A	80a,H;A	64a,J;CSINC	PL,H,J,H;A	72a,M;t	MI,M,J,J
C	m+0(FP),F
A	l3+32(FP),I
A	84a,T;C	J,G;C	H,J;C	G,H;a3:Q	H,J;An	a2;V	T,J,F
A F,r0+40(FP)
O(P)

TEXT ·Fn29529(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+1960(SB),M;K	I,M,M;E	M,M;C$196616,T;K	I,T,T;A	T,(J)(M);C	·_consts+1968(SB),M;K	I,M,M;E	M,M;C$65548,T;K	I,T,T;A	T,(J)(M);C	Y,H;C	G,J;C	I,G;C	J,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27620(SB)
C	m+0(FP),F
C	32(F),J;C	·_consts+1968(SB),M
A	l1+12(FP),T
K	T,M,M;E	M,M;A(J)(M),G
A	l0+8(FP),J
K$10,J,I;C$-1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27624(SB)
C	m+0(FP),F
C	32(F),J;C	·_consts+1960(SB),M
A	l1+12(FP),T
K	T,M,M;E	M,M;A(J)(M),G
A	l0+8(FP),J
K$148,J,I;C$-1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn27624(SB)
O(P)

TEXT ·Fn29531(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;Q$13,G;AB	a2;Q$9,G;AC	a0;C	32(F),I;C	·_consts+1976(SB),H;K	G<<2,H,G;E	G,G;A(I)(G),G;U	a1;a0:C$-1,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:V$13,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29549(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$75,G,H;E	H,H;Z	I,(F)(H);K$155,G,G;E	G,G;AL(F)(G),H;C$64767,J;y	J,H,H;Q$1,I;C$512,I;t	NE,I,Y,I;C$256,J;t	HI,J,Y,J;AR	J,I,I;AR	I,H,I;AQ	I,(F)(G)
O(P)

TEXT ·Fn29583(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;C	Y,H;U	a1;a0:K	G<<3,G,J;K	I,J,J;K	J,H,J;E	J,J;C$1,M;Z	M,(F)(J);K$1,H,H;a1:Q$9,H;f	a0
O(P)

TEXT ·Fn29584(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;C	Y,I;U	a1;a0:K	G,I,H;K$9,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;a1:Q$9,I;f	a0;C	Y,I;U	a3;a2:K	G,I,H;K$18,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;a3:Q$9,I;f	a2;C	Y,I;U	a5;a4:K	G,I,H;K$27,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;a5:Q$9,I;f	a4;C	Y,I;U	a7;a6:K	G,I,H;K$36,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;a7:Q$9,I;f	a6;C	Y,I;U	a9;a8:K	G,I,H;K$45,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;a9:Q$9,I;f	a8;C	Y,I;U	ab;aa:K	G,I,H;K$54,H,H;E	H,H;C$1,J;Z	J,(F)(H);K$1,I,I;ab:Q$9,I;f	aa
O(P)

TEXT ·Fn29642(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;Q$13,G;AB	a2;Q$9,G;AC	a0;C	32(F),I;C	·_consts+1984(SB),H;K	G<<2,H,G;E	G,G;A(I)(G),G;U	a1;a0:C$-1,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:V$13,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29675(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+1992(SB),H;K	G,H,H;E	H,H;A(I)(H),H;Q$4,H;w	a0;C	Y,G;U	a2;a0:C	·_consts+2000(SB),H;K	G,H,H;E	H,H;X(I)(H),H;Q$2,H;f	a1;C	Y,G;U	a2;a1:C	·_consts+2008(SB),H;K	G,H,G;E	G,G;A(I)(G),G;Q$1,G;AA	GT,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29697(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;A	80(F),M;V$32,M,T;A	T,80(F);V$8,M,W;E	W,W;C	Y,(J)(W);V$16,M,d;E	d,d;C	Y,(J)(d);V$24,M,d;E	d,d;C	Y,(J)(d);E	T,T;C	Y,(J)(T);V$4,M,j;E	j,j;C$1336,c;AO	c,G,I,c;K$352,c,k;E	k,k;V$12,M,g;E	g,g;K$248,c,z;E	z,z;K$244,c,c;E	c,c;Q$0,I;C$26992,AF;C$25872,u;t	NE,AF,u,AF;C$10574,u;C$9944,AK;t	NE,u,AK,u;K	AF,G,AF;A	AF,(J)(j);C	·_consts+2016(SB),AF;K	G,AF,AF;E	AF,AF;A(J)(AF),AF;K	u,AF,AF;A	AF,(J)(W);A(J)(k),W;A	W,(J)(g);n	·_consts+2024(SB),(W,k);K	G,W,W;E	W,W;A(J)(W),W;E	W,W;A(J)(W),W;K	W,I,W;K$130,W,W;E	W,W;K	G,k,k;E	k,k;n	·_consts+2040(SB),(AF,u);K	G,AF,G;E	G,G;K	H,u,AF;E	AF,AF;X(J)(AF),AF;A(J)(c),u;E	AF,AK;y$31,u,u;Ak	u,AK,u;X(J)(W),W;A(J)(z),AK;A(J)(k),k;A(J)(G),G;Q$4,u;AB	a0;Q$0,I;C$2,AD;U	a1;a0:Q$0,I;C	Y,AD;a1:AY	a2;C	Y,AD;a2:V$20,M,Af;E	Af,Af;K	u,AD,u;A	u,(J)(Af);C	·_consts+2056(SB),u;K	H,u,H;E	H,H;X(J)(H),H;E	H,u;y$31,AK,AK;Ak	AK,u,u;A(J)(z),z;C	G,AK;y	AK->31,G,G;A	G,G;K	G->3,H,G;A	G,G;y$31,z,H;Aw	H,G,G;C	k,H;y	H->31,k,H;A	H,H;K	H->3,AF,H;A	H,H;V$28,M,k;E	k,k;Q$4,u;C$2,z;t	LO,z,Y,z;Q$0,I;t	GT,z,Y,I;K	G,I,G;A	G,(J)(T);A	W,(J)(d);A(J)(c),G;y$31,G,G;Aw	G,H,G;K	G,AD,G;A	G,(J)(k);A(J)(T),I;K	I,G,H;V$1,H,H;A	80(F),T;A(J)(d),W;V$1,G,G;A(J)(j),d;A(J)(Af),j;A(J)(g),c;Q$1,H;C$1,k;t	LE,k,H,H;C	Y,g;U	a4;a3:K$1,AF,k;a4:Q	H,k;w	av;V	I,k,z;Q	G,k;AE	a5;C	k,AF;U	a7;a5:C	k,AF;C	G,k;U	a7;a6:AU$5,W,AD;K	AD<<2,AD,AD;K	d,AD,AD;K	AK<<5,AD,AK;K	u<<2,AK,u;V$320,u,u;E	u,u;A(J)(u),u;K	g,u,g;V$1,k,k;a7:A	z,u;AR	u->31,z,u;Q	u,k;Ac	a3;V	k,AF,u;Q$0,k;AA	NE,AK;Q$0,u;AA	GT,AD;Q	AD,AK;w	ac;Q$0,u;Ac	a8;V$1,u,AK;AO	j,c,AK,AK;Ar	j,u,u;K	AK,k,AK;U	a9;a8:Ar	j,u,u;K	c,u,AD;K	k,AD,AD;V$1,AD,AK;a9:E	AK,AK;X(J)(AK),AK;K	u,c,u;K	k,u,u;E	u,u;X(J)(u),u;Q	AK,u;AM	ab;f	aa;C	Y,u;aa:C	Y,AK;U	a6;ab:K$1,u,u;C	Y,AK;U	a6;ac:AO	u,c,j,AK;K	k,AK,AK;V$1,AK,AD;E	AD,AD;X(J)(AD),AD;C	AD,Af;V$3,T,Ah;E	Ah,Ah;Z	AD,(J)(Ah);V$1,u,u;AO	j,c,u,u;V$2,T,AG;E	AG,AG;K	u,k,u;E	u,AV;X(J)(AV),AV;Z	AV,(J)(AG);C	AV,AH;V$1,u,u;E	u,u;X(J)(u),u;V$1,T,Al;E	Al,Al;Z	u,(J)(Al);C	·_consts+2064(SB),Al;X(J)(Al),Al;V$4,T,Ad;E	Ad,Ad;Z	Al,(J)(Ad);C	·_consts+2072(SB),Al;AL(J)(Al),Al;V$6,T,Ad;E	Ad,Ad;AQ	Al,(J)(Ad);Q	Af,AH;f	ae;C$4,AD;Z	AD,(J)(Ad);C$-1,Ah;Z	Ah,(J)(AG);y$255,u,AV;Q	AV,Af;f	ad;C$5,u;Z	u,(J)(Ad);C$1,r;U	an;ad:Z	u,(J)(AG);V$5,T,u;E	u,u;C$1,Af;Z	Af,(J)(u);C$5,u;C$2,r;U	an;ae:y$255,u,Al;Q	Al,Af;w	ah;Q	Al,AH;f	ag;Q$255,AH;f	af;C$2,r;U	am;af:C$3,u;C$2,r;U	al;ag:C$3,r;U	ai;ah:C$3,r;Z	r,(J)(Ad);C$2,r;ai:Q$255,AH;w	am;Q	Af,AH;AM	aj;C$5,u;C$4,AD;C$-1,Ah;U	an;aj:Q	Al,Af;f	ak;C$5,u;C$4,AD;C$-1,Ah;U	an;ak:C$2,u;al:Z	AV,(J)(Ah);Z	u,(J)(Ad);V$5,T,u;E	u,u;C$2,Af;Z	Af,(J)(u);Z	AD,(J)(AG);C$5,u;C$4,AD;C$-1,Ah;U	an;am:Z	u,(J)(AG);V$5,T,u;E	u,u;C$1,AD;Z	AD,(J)(u);C$5,u;C$4,AD;C$-1,Ah;an:E	AK,AK;X(J)(AK),AK;C	AK,Af;C	Y,AG;U	ap;ao:K$1,AG,AG;ap:Q	r,AG;w	ar;K	AG,T,AV;V$3,AV,AV;E	AV,AV;X(J)(AV),AV;Q	Af,AV;Ag	aq;K$1,AK,AK;U	ao;aq:f	ao;U	as;ar:C	AK,AG;as:C	Y,AK;C	Y,Af;U	au;at:C	·_consts+2080(SB),AV;K	AK,AV,AV;E	AV,AV;X(J)(AV),AV;K	AK,T,AH;V$6,AH,AH;E	AH,AH;X(J)(AH),AH;AO	AV,Af,AH,Af;K$1,AK,AK;au:Q	r,AK;f	at;y$255,Af,AK;C$9,Af;V	AK,Af,AK;C	AG,u;U	a6;av:A	M,80(F);C	g,F
A F,r0+24(FP)
O(P)

TEXT ·Fn29708(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$95,I;Ac	a0;C	Y,G;U	a2;a0:C	32(F),H;E	G,J;A(H)(J),J;N	J,a1;C	Y,G;U	a2;a1:C	·_consts+2088(SB),J;K	J,G,G;E	G,G;A(H)(G),G;AU$4,I,I;K	I<<2,I,I;K	I,G,G;E	G,G;X(H)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29712(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
R	I,a0;Q$6,G;w	a2;Q$7,G;f	a1;a0:C$1,F
A F,r0+24(FP)
O(P)
a1:Q$1,G;C$1,I;t	LE,I,G,H;a2:C	H,F
A F,r0+24(FP)
O(P)

TEXT ·Fn29723(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+2096(SB),J;K	I,J,I;E	I,I;X(H)(I),I;K$4084,G,J;E	J,J;A(H)(J),J;AW$31,J,a0;K$20,G,G;E	G,G;A(H)(G),G;C	J,H;K$3,G,G;A	G,G;y$31,G,G;Aw	G,H,G;K	I,G,I;a0:As$2,I,$30,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29724(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+2104(SB),J;K	I,J,I;E	I,I;X(H)(I),I;K$4092,G,J;E	J,J;A(H)(J),J;AW$31,J,a0;K$24,G,G;E	G,G;A(H)(G),G;C	J,H;K$3,G,G;A	G,G;y$31,G,G;Aw	G,H,G;K	I,G,I;a0:As$2,I,$30,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29730(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+2112(SB),J;K	G,J,J;E	J,J;E	G,G;n	·_consts+2096(SB),(M,T);K	I,T,T;E	T,T;X(H)(T),T;K	I,M,M;E	M,M;X(H)(M),M;Ar	M,T,M;A(H)(J),J;A(H)(G),G;K	M,M,M;C$4294967295,F;U	a1;a0:E	G,T;X(H)(T),T;y$255,F,W;AS	T,W,T;K	T<<2,J,T;C$16968,W;K	W,T,T;E	T,T;E(H)(T),T;AS	F>>8,T,F;V$1,M,M;K$1,G,G;a1:y$7,G,T;Q$0,T;t	NE,M,Y,T;N	T,a0;U	a3;a2:E	G,T;C(H)(T),T;AS	T,F,T;AN$6,T,$26,W;y$1020,W,W;K	J,W,W;C$23112,d;K	W,d,W;E	W,W;A(H)(W),W;y$255,T,d;K	d<<2,J,d;C$24136,j;K	d,j,d;E	d,d;A(H)(d),d;AN$14,T,$18,j;y$1020,j,j;K	J,j,j;C$22088,c;K	j,c,j;E	j,j;A(H)(j),j;AN$22,T,$10,c;y$1020,c,c;K	J,c,c;C$21064,k;K	c,k,c;E	c,c;A(H)(c),c;AN$32,T,$8,k;K	k<<2,J,k;C$20040,g;K	k,g,k;E	k,k;A(H)(k),k;AN$40,T,$8,g;K	g<<2,J,g;C$19016,z;K	g,z,g;E	g,g;A(H)(g),g;AN$48,T,$8,z;K	z<<2,J,z;C$17992,AF;K	z,AF,z;E	z,z;A(H)(z),z;Ak$56,T,T;K	T<<2,J,T;C$16968,AF;K	AF,T,T;E	T,T;A(H)(T),T;AS	d,W,W;AS	j,W,W;AS	c,W,W;AS	W,k,W;AS	W,g,W;AS	W,z,W;AS	W,T,T;E	T,F;K$8,G,G;V$8,M,M;a3:Q$7,M;AC	a2;C	Y,T;U	a5;a4:K	G,T,W;E	W,W;X(H)(W),W;y$255,F,d;AS	W,d,W;K	W<<2,J,W;C$16968,d;K	d,W,W;E	W,W;E(H)(W),W;AS	F>>8,W,F;K$1,T,T;a5:Q	T,M;f	a4;MVN	F,G;K	G<<5,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29742(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(F),H;n	·_consts+2120(SB),(J,M);K	I,J,I;E	I,I;X(H)(I),I;K	G,M,G;E	G,G;X(H)(G),G;C	·_consts+2136(SB),J;K	G,J,J;E	J,J;X(H)(J),H;Q	I,H;t	HI,I,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29763(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;Q$0,I;AA	NE,M;K	M<<1,G,G;E	G,G;AQ(J)(G),G;R	H,a0;K	I,H,I;E	I,I;X(J)(I),I;Ar	G,I,I;K$16,I,I;As$5,I,$27,G;a0:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn29767(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$15,G;AM	a0;C$15,H;U	a1;a0:C	G,H;a1:C	32(F),J;K	H<<2,I,I;V$12,I,I;E	I,I;A(J)(I),I;Q$14,G;Ag	a2;V$14,G,G;BA	G,G;AU$10,G,G;AS$32256,G,G;U	a3;a2:C	Y,G;a3:K	I,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29810(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$8,G,J;E	J,J;A(F)(J),J;K$8,H,M;E	M,M;K$1,J,J;A	J,(F)(M);K$4,I,J;E	J,J;A(F)(J),J;K$4,G,M;E	M,M;A(F)(M),M;K$4,H,T;E	T,T;K	J,M,J;A	J,(F)(T);E	I,I;A(F)(I),I;E	G,G;A(F)(G),G;E	H,H;K	I,G,G;A	G,(F)(H)
O(P)

TEXT ·Fn29813(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),H;K$12,G,G;E	G,G;A(I)(G),G;K	G,G,I;Q	I,H;AY	a1;Q	H,G;AE	a0;C$2,F
A F,r0+16(FP)
O(P)
a0:As$1,G,$31,G;Q	G,H;AA	GT,F
A F,r0+16(FP)
O(P)
a1:C$3,F
A F,r0+16(FP)
O(P)

TEXT ·Fn29882(SB),$16-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),F;n	·_consts+2144(SB),(W,d);n	·_consts+2160(SB),(j,c);A(F)(W),W;A(F)(d),d;A(F)(j),j;A(F)(c),c;K	H<<2,G,G;C$9,k;U	a1;a0:K$1,G,G;a1:V	H<<1,G,g;E	g,g;X(F)(g),z;K	G,H,AF;E	AF,AF;X(F)(AF),u;V	u,z,AK;K	c,AK,AD;E	AD,AD;X(F)(AD),AD;V	H,G,Af;E	Af,Af;X(F)(Af),Ah;E	G,AG;X(F)(AG),AV;V	AV,Ah,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;K	J,J,Al;AR$1,Al,Al;K	AH<<2,AD,AD;Q	Al,AD;AY	a3;V	H<<2,G,AD;E	AD,AD;X(F)(AD),AD;V	H<<2,H,AH;K	G,AH,AH;E	AH,AH;X(F)(AH),AH;V	AH,AD,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;An	a3;V	z,AH,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;AM	a3;V	Ah,z,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;AM	a3;K	H<<1,H,AH;K	G,AH,AH;E	AH,AH;X(F)(AH),AH;K	H<<1,G,Ad;E	Ad,Ad;X(F)(Ad),Ad;V	Ad,AH,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	u,Ad,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	AV,u,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	Ah,AV,Ad;K	Ad<<1,Ad,Ad;Q	AD,T;AA	GE,AD;Q	AH,T;AA	HS,AH;Aa	AD,AH;f	a2;K	W,AK,g;E	g,g;Z(F)(g),g;K	g,Ad,g;K$4,g,z;A	z,z;K	z->3,j,z;E	z,z;Z(F)(z),z;K$3,g,g;A	g,g;K	g->3,j,g;E	g,g;Z(F)(g),g;K	d,Ah,AF;K	AF,g,g;E	g,g;X(F)(g),g;Z	g,(F)(Af);V	z,AV,g;K	d,g,g;E	g,g;X(F)(g),g;Z	g,(F)(AG);U	a3;a2:K$3,Ad,AK;A	AK,AK;K	AK->3,j,AK;E	AK,AK;Z(F)(AK),AK;K$4,Ad,AD;A	AD,AD;K	AD->3,j,AD;E	AD,AD;Z(F)(AD),AD;K$1,AD,AH;A	AH,AH;K	AH->1,d,Ad;K	z,Ad,z;E	z,z;X(F)(z),z;Z	z,(F)(g);K	d,Ah,g;K	g,AK,g;E	g,g;X(F)(g),g;Z	g,(F)(Af);V	AD,AV,g;K	d,g,g;E	g,g;X(F)(g),g;Z	g,(F)(AG);V	AH->1,u,g;K	g,d,g;E	g,g;X(F)(g),g;Z	g,(F)(AF);a3:V$1,k,k;Q$1,k;AC	a0;n	·_consts+2144(SB),(G,J);n	·_consts+2160(SB),(W,d);A(F)(G),G;A(F)(J),J;A(F)(W),W;A(F)(d),d;K	H<<2,I,I;C$9,j;U	a5;a4:K$1,I,I;a5:V	H<<1,I,c;E	c,c;X(F)(c),k;K	I,H,g;E	g,g;X(F)(g),z;V	z,k,AF;K	d,AF,u;E	u,u;X(F)(u),u;V	H,I,AK;E	AK,AK;X(F)(AK),AD;E	I,Af;X(F)(Af),Ah;V	Ah,AD,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;K	AG<<2,u,u;Q	Al,u;AY	a7;V	H<<2,I,u;E	u,u;X(F)(u),u;V	H<<2,H,AG;K	I,AG,AG;E	AG,AG;X(F)(AG),AG;V	AG,u,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;An	a7;V	k,AG,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;AM	a7;V	AD,k,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;AM	a7;K	H<<1,H,AG;K	I,AG,AG;E	AG,AG;X(F)(AG),AG;K	H<<1,I,AV;E	AV,AV;X(F)(AV),AV;V	AV,AG,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	z,AV,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	Ah,z,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	AD,Ah,AV;K	AV<<1,AV,AV;Q	u,T;AA	GE,u;Q	AG,T;AA	HS,AG;Aa	u,AG;f	a6;K	G,AF,c;E	c,c;Z(F)(c),c;K	c,AV,c;K$4,c,k;A	k,k;K	k->3,W,k;E	k,k;Z(F)(k),k;K$3,c,c;A	c,c;K	c->3,W,c;E	c,c;Z(F)(c),c;K	J,AD,g;K	g,c,c;E	c,c;X(F)(c),c;Z	c,(F)(AK);V	k,Ah,c;K	J,c,c;E	c,c;X(F)(c),c;Z	c,(F)(Af);U	a7;a6:K$3,AV,AF;A	AF,AF;K	AF->3,W,AF;E	AF,AF;Z(F)(AF),AF;K$4,AV,u;A	u,u;K	u->3,W,u;E	u,u;Z(F)(u),u;K$1,u,AG;A	AG,AG;K	AG->1,J,AV;K	k,AV,k;E	k,k;X(F)(k),k;Z	k,(F)(c);K	J,AD,c;K	c,AF,c;E	c,c;X(F)(c),c;Z	c,(F)(AK);V	u,Ah,c;K	J,c,c;E	c,c;X(F)(c),c;Z	c,(F)(Af);V	AG->1,z,c;K	c,J,c;E	c,c;X(F)(c),c;Z	c,(F)(g);a7:V$1,j,j;Q$1,j;AC	a4
O(P)

TEXT ·Fn29889(SB),$16-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),F;n	·_consts+2144(SB),(W,d);n	·_consts+2160(SB),(j,c);A(F)(W),W;A(F)(d),d;A(F)(j),j;A(F)(c),c;K$4,G,G;C$9,k;U	a1;a0:K	G,H,G;a1:V$2,G,g;E	g,g;X(F)(g),z;K$1,G,AF;E	AF,AF;X(F)(AF),u;V	u,z,AK;K	c,AK,AD;E	AD,AD;X(F)(AD),AD;V$1,G,Af;E	Af,Af;X(F)(Af),Ah;E	G,AG;X(F)(AG),AV;V	AV,Ah,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;K	J,J,Al;AR$1,Al,Al;K	AH<<2,AD,AD;Q	Al,AD;AY	a3;V$4,G,AD;E	AD,AD;X(F)(AD),AD;V$3,G,AH;E	AH,AH;X(F)(AH),AH;V	AH,AD,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;An	a3;V	z,AH,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;AM	a3;V	Ah,z,AD;K	c,AD,AD;E	AD,AD;X(F)(AD),AD;Q	AD,M;AM	a3;K$3,G,AH;E	AH,AH;X(F)(AH),AH;K$2,G,Ad;E	Ad,Ad;X(F)(Ad),Ad;V	Ad,AH,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	u,Ad,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	AV,u,AH;K	c,AH,AH;E	AH,AH;X(F)(AH),AH;Q	AH,M;AM	a3;V	Ah,AV,Ad;K	Ad<<1,Ad,Ad;Q	AD,T;AA	GE,AD;Q	AH,T;AA	HS,AH;Aa	AD,AH;f	a2;K	W,AK,g;E	g,g;Z(F)(g),g;K	g,Ad,g;K$4,g,z;A	z,z;K	z->3,j,z;E	z,z;Z(F)(z),z;K$3,g,g;A	g,g;K	g->3,j,g;E	g,g;Z(F)(g),g;K	d,Ah,AF;K	AF,g,g;E	g,g;X(F)(g),g;Z	g,(F)(Af);V	z,AV,g;K	d,g,g;E	g,g;X(F)(g),g;Z	g,(F)(AG);U	a3;a2:K$3,Ad,AK;A	AK,AK;K	AK->3,j,AK;E	AK,AK;Z(F)(AK),AK;K$4,Ad,AD;A	AD,AD;K	AD->3,j,AD;E	AD,AD;Z(F)(AD),AD;K$1,AD,AH;A	AH,AH;K	AH->1,d,Ad;K	z,Ad,z;E	z,z;X(F)(z),z;Z	z,(F)(g);K	d,Ah,g;K	g,AK,g;E	g,g;X(F)(g),g;Z	g,(F)(Af);V	AD,AV,g;K	d,g,g;E	g,g;X(F)(g),g;Z	g,(F)(AG);V	AH->1,u,g;K	g,d,g;E	g,g;X(F)(g),g;Z	g,(F)(AF);a3:V$1,k,k;Q$1,k;AC	a0;n	·_consts+2144(SB),(G,J);n	·_consts+2160(SB),(W,d);A(F)(G),G;A(F)(J),J;A(F)(W),W;A(F)(d),d;K$4,I,I;C$9,j;U	a5;a4:K	I,H,I;a5:V$2,I,c;E	c,c;X(F)(c),k;K$1,I,g;E	g,g;X(F)(g),z;V	z,k,AF;K	d,AF,u;E	u,u;X(F)(u),u;V$1,I,AK;E	AK,AK;X(F)(AK),AD;E	I,Af;X(F)(Af),Ah;V	Ah,AD,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;K	AG<<2,u,u;Q	Al,u;AY	a7;V$4,I,u;E	u,u;X(F)(u),u;V$3,I,AG;E	AG,AG;X(F)(AG),AG;V	AG,u,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;An	a7;V	k,AG,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;AM	a7;V	AD,k,u;K	d,u,u;E	u,u;X(F)(u),u;Q	u,M;AM	a7;K$3,I,AG;E	AG,AG;X(F)(AG),AG;K$2,I,AV;E	AV,AV;X(F)(AV),AV;V	AV,AG,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	z,AV,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	Ah,z,AG;K	d,AG,AG;E	AG,AG;X(F)(AG),AG;Q	AG,M;AM	a7;V	AD,Ah,AV;K	AV<<1,AV,AV;Q	u,T;AA	GE,u;Q	AG,T;AA	HS,AG;Aa	u,AG;f	a6;K	G,AF,c;E	c,c;Z(F)(c),c;K	c,AV,c;K$4,c,k;A	k,k;K	k->3,W,k;E	k,k;Z(F)(k),k;K$3,c,c;A	c,c;K	c->3,W,c;E	c,c;Z(F)(c),c;K	J,AD,g;K	g,c,c;E	c,c;X(F)(c),c;Z	c,(F)(AK);V	k,Ah,c;K	J,c,c;E	c,c;X(F)(c),c;Z	c,(F)(Af);U	a7;a6:K$3,AV,AF;A	AF,AF;K	AF->3,W,AF;E	AF,AF;Z(F)(AF),AF;K$4,AV,u;A	u,u;K	u->3,W,u;E	u,u;Z(F)(u),u;K$1,u,AG;A	AG,AG;K	AG->1,J,AV;K	k,AV,k;E	k,k;X(F)(k),k;Z	k,(F)(c);K	J,AD,c;K	c,AF,c;E	c,c;X(F)(c),c;Z	c,(F)(AK);V	u,Ah,c;K	J,c,c;E	c,c;X(F)(c),c;Z	c,(F)(Af);V	AG->1,z,c;K	c,J,c;E	c,c;X(F)(c),c;Z	c,(F)(g);a7:V$1,j,j;Q$1,j;AC	a4
O(P)

TEXT ·Fn30007(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
A	G,l0+8(FP)
C	32(F),J;C	J,64a;C	Y,I;C$172,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l0+8(FP),J
K$72,J,M;E	M,M;C$18957,T;C	64a,W;A	T,(W)(M);K$92,J,J;E	J,J;A(W)(J),M;N	M,a0;A	Y,(W)(J);a0:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3003(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
Z(F),q;l$2,I;w	a0;C$-1,F;U	a2;a0:C	32(F),J;E	G,M;A(J)(M),M;K$28,M,M;E	M,M;A(J)(M),J;N	J,a1;C$-1,F;U	a2;a1:C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3001(SB);A 32a,F;a2:
A F,r0+32(FP)
O(P)

TEXT ·Fn30036(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	G,H;A(F)(H),H;E	I,J;A	H,(F)(J);K$32,G,H;E	H,H;A(F)(H),H;K$32,I,J;E	J,J;A	H,(F)(J);K$64,G,H;E	H,H;A(F)(H),H;K$64,I,J;E	J,J;A	H,(F)(J);K$96,G,G;E	G,G;A(F)(G),G;K$96,I,I;E	I,I;A	G,(F)(I)
O(P)

TEXT ·Fn30102(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$12,G,H;E	H,H;C	Y,(F)(H);K$20,G,J;E	J,J;A	Y,(F)(J);K$4,G,J;E	J,J;C	Y,(F)(J);K$8,G,J;A	J,(F)(H);E	G,G;Q$256,I;C$256,H;t	LE,H,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn30164(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;K$16,G,H;E	H,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),H
K$24,H,J;E	J,J;C	Y,(I)(J);C	48a,J;C	Y,(I)(J);K$8,H,J;E	J,J;C	Y,(I)(J);E	H,H;C	Y,(I)(H);a0:
O(P)

TEXT ·Fn30168(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;E	G,H;C(F)(H),H;E	I,J;C	H,(F)(J);K$20,G,H;E	H,H;A(F)(H),H;K$20,I,J;E	J,J;A	H,(F)(J);K$8,I,H;E	H,H;A(F)(H),H;K$12,G,J;E	J,J;A(F)(J),J;K$8,G,G;E	G,G;A(F)(G),G;K$12,I,I;E	I,I;V	G,J,G;K	G,H,G;A	G,(F)(I)
O(P)

TEXT ·Fn30172(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	I,H;y$31,H,H;C$1,J;AU	H,J,H;SBFIZ$2,H,$32,M;A	H,T;C	32(F),W;C$2147418112,d;UDIV	T,d,T;C$4294967295,d;l	d,M;Ag	a0;C	Y,F;U	a2;a0:l$4,T;AB	a1;C	Y,F;U	a2;a1:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C	H,G;C$4,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38024(SB);A 24a,F
C	m+0(FP),H
C	32(H),W
A	l0+8(FP),G
A	l1+12(FP),I
C$1,J;a2:E	G,H;A	F,(W)(H);N	F,a3;C	Y,F
A F,r0+16(FP)
O(P)
a3:K$8,G,H;E	H,H;A	I,(W)(H);K$4,G,G;E	G,G;C$32,H;V	I,H,I;A	I,(W)(G);C	J,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30652(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;E	J,J;A(F)(J),J;K$324,G,G;E	G,G;A(F)(G),G;K$80,I,I;E	I,I;A(F)(I),I;E	I,I;A(F)(I),I;E	H,H;AL(F)(H),H;Ar	H,I,I;K$4,I,I;AN$3,I,$10,I;K	G,I,G;K$128,G,G;E	G,G;X(F)(G),G;K	J,M,I;E	I,I;Z	G,(F)(I)
O(P)

TEXT ·Fn30730(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;C	32(F),M;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:V$32,H,H;A	H,80(F);R	I,a1;K$8,G,H;E	H,H;A(M)(H),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a3
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a2
O(P)
a1:C	F,H;a2:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a3:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn30737(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),G;E	G,J;X(H)(J),J;E	I,M;A(H)(M),I;E	I,M;X(H)(M),H;Q	J,H;f	a0;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30741(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;y$255,G,I;Ay$5,G,$8,H;V	I,H,I;AN$8,G,$8,H;K	I,H,I;AU$5,I,H;V	I,H,I;AN$16,G,$8,H;K	I,H,I;AU$5,I,H;V	I,H,I;E	G,G;K	G>>24,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30774(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a0;C	32(F),H;E	G,G;A(H)(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$8,G,J;E	J,J;A(H)(J),J;Q	J,I;w	a2;K$4,G,G;E	G,G;A(H)(G),G;N	G,a1;U	a0;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30812(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),J;E	G,M;A(J)(M),G;C	H,I;C$9437387,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn30847(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a0;C$64,F
A F,r0+32(FP)
O(P)
a0:C	32(J),G
A	l4+24(FP),I
E	I,I;A	Y,(G)(I)
A	l3+20(FP),I
E	I,I;A	F,(G)(I);C	Y,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn30813(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),J;E	G,M;A(J)(M),G;C	H,I;C$9437534,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn30847(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a0;C$64,F
A F,r0+32(FP)
O(P)
a0:C	32(J),G
A	l4+24(FP),I
E	I,I;A	Y,(G)(I)
A	l3+20(FP),I
E	I,I;A	F,(G)(I);C	Y,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn30824(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$36,G,H;E	H,H;A(I)(H),H;K$32,G,G;E	G,G;A(I)(G),J;K$1,J,M;Q	M,H;AC	a0;C	Y,H;U	a1;a0:E	J,H;AL(I)(H),H;K$2,J,J;a1:A	J,(I)(G);C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30835(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	I,(H)(M);V$8,J,I;E	I,I;A	G,(H)(I);Q$8,J;w	a5;V$8,J,G;E	G,G;C(H)(G),G;Ak$32,G,I;R	G,a4;A	G,H;AS	H->31,G,M;V	H->31,M,M;CBZ	I,a7;A	I,T;As$31,I,$1,W;AS	G>>32,W,W;V	T->31,W,W;AR	M,W,M;BA	M,W;V$2,W,d;K$32,W,j;C$1073741823,c;Q	c,M;AC	a0;A	d,H;y$31,H,H;AU	H,I,I;AU	H,G,G;U	a1;a0:C$34,c;V	j,c,c;A	c,c;y$31,c,c;Aw	c,T,I;Aw	c,H,G;a1:C	Y,H;V	I,H,T;V	G,H,c;Q	I,G;AE	a2;Q	c,I;t	GT,c,T,G;t	GT,I,c,I;U	a3;a2:Q	c,I;t	LT,G,I,c;t	LT,T,G,I;C	c,G;a3:C$1,T;C$1,c;U	a9;a4:A	I,H;As$31,I,$1,I;AS	G>>32,I,G;V	H->31,G,G;U	a6;a5:C	Y,G;a6:A	J,80(F);C	G,F
A F,r0+16(FP)
O(P)
a7:C	M,G;U	a6;a8:K	G,k,G;K$2,c,c;AU$2,T,T;a9:K	T,I,k;A	k,k;A	c,g;y$31,g,g;Aw	g,k,k;K	T,G,z;A	z,z;Aw	g,z,g;V	g,H,z;K$1,c,AF;A	AF,AF;y$31,AF,AF;V	k,H,u;Q$0,G;t	GT,u,k,k;t	GT,g,z,g;K	G,k,G;K	I,g,I;K	T<<1,I,k;A	k,k;Aw	AF,k,k;K	T<<1,G,g;A	g,g;Aw	AF,g,g;V	g,H,z;V	k,H,AF;Q$0,G;t	GT,g,z,g;t	GT,AF,k,k;K	I,g,I;Q$21,c;f	a8;A	I,G;AS	G->31,I,T;V	G->31,T,G;E	G,G;C$3688454934,T;At	T,G,G;C$1073741824,T;K	G,T,G;Ak$32,G,T;V	G>>32,H,G;Q$0,I;t	LT,G,T,G;C$536870911,I;Q	I,M;AC	aa;A	G,I;V$3,W,H;A	H,H;y$31,H,H;C$1,M;AU	H,M,H;A	H,H;K	H,I,I;A	I,I;A	d,H;y$31,H,H;Aw	H,I,G;U	a6;aa:C$34,I;V	j,I,I;A	I,I;y$31,I,I;AU	I,G,M;U	a7

TEXT ·Fn30850(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a2;R	I,a1
C	F,m+0(FP)
A	I,l1+12(FP)
C	32(F),H;E	G,J;A(H)(J),G;K$12,I,J;E	J,J;A(H)(J),I;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),J;R	J,a0
O(P)
a0:C	32(H),F
A	l1+12(FP),G
K$16,G,I;E	I,I;C	Y,(F)(I);K$8,G,I;E	I,I;C	Y,(F)(I);E	G,G;C	Y,(F)(G)
O(P)
a1:
O(P)
a2:
O(P)

TEXT ·Fn30857(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;E	G,T;A(M)(T),T;K$22,G,W;E	W,W;C	W,88a;AL(M)(W),W;K$20,G,d;E	d,d;AL(M)(d),H;K$20,I,J;A	J,76a;C	T,G;C	W,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn30795(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a4;N	F,a3
A	l0+8(FP),J
AJ$20,J;w	a3
A	l1+12(FP),T
AJ$20,T;w	a3;C	32(M),W;C	88a,d;AL(W)(d),j;C	j,c;K$22,T,k;E	k,k;AL(W)(k),k;Q	c,k;f	a3;K$20,J,k;E	k,g;AL(W)(g),z;A	76a,AF;E	AF,u;AL(W)(u),u;Q	z,u;f	a3;Q	AF,k;w	a3;A	F,72a;C	W,96a;R	c,a1;C	g,80a;Ay$3,j,$16,H;K$24,T,T;E	T,T;A(W)(T),G;K$24,J,J;E	J,J;A(W)(J),I;C	M,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	88a,J;C	96a,M;AL(M)(J),H;R	H,a0
A	l1+12(FP),J
K$28,J,J;E	J,J;A(M)(J),G
A	l0+8(FP),J
K$28,J,J;E	J,J;A(M)(J),I
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);C	96a,M;a0:C	80a,J;AL(M)(J),z;A	72a,F
A	l0+8(FP),J
C	m+0(FP),M
A	l1+12(FP),T
C	96a,W;a1:R	z,a2;K	z,z,H;K$32,T,T;E	T,T;A(W)(T),G;K$32,J,J;E	J,J;A(W)(J),I;C	M,F;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	72a,F
A	l0+8(FP),J
A	l1+12(FP),T
C	96a,W;a2:K$36,J,G;E	G,G;A(W)(G),G;K$36,T,I;E	I,I;A(W)(I),H;y$-2,G,G;y$1,H,H;AR	H,G,G;A	G,(W)(I);a3:
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30858(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;R	I,a0;AJ$20,G;w	a0;K$24,G,J;E	J,J;A(F)(J),J;R	J,a0;K$22,G,M;E	M,M;AL(F)(M),M;R	M,a0;K$12,I,T;E	T,T;A(F)(T),T;K$8,I,W;E	W,W;A(F)(W),W;K$4,I,d;E	d,d;A(F)(d),d;E	I,I;A(F)(I),I;C	J,j;U	a6;a0:R	H,a1;E	H,I;K$4,H,H;E	H,H;A(F)(I),I;A(F)(H),H;AJ$20,G;w	a1;K$22,G,J;E	J,J;AL(F)(J),J;C	J,M;R	M,a1;K$24,G,G;E	G,G;y$3,J,T;A(F)(G),G;Q$4,M;AM	a2;C	Y,M;U	a5;a1:
O(P)
a2:C	Y,J;U	a4;a3:K$8,G,G;a4:E	G,M;A(F)(M),W;K	I,W,W;A	W,(F)(M);K$4,G,M;E	M,M;A(F)(M),W;K	H,W,W;A	W,(F)(M);K$1,J,J;y$65535,J,M;Q	T,M;f	a3;U	a1;a5:E	G,W;A(F)(W),d;K	I,d,d;A	d,(F)(W);K$4,G,W;E	W,W;A(F)(W),d;K	H,d,d;A	d,(F)(W);K$8,G,W;E	W,W;A(F)(W),d;K	I,d,d;A	d,(F)(W);K$12,G,W;E	W,W;A(F)(W),d;K	H,d,d;A	d,(F)(W);K$16,G,W;E	W,W;A(F)(W),d;K	I,d,d;A	d,(F)(W);K$20,G,W;E	W,W;A(F)(W),d;K	H,d,d;A	d,(F)(W);K$24,G,W;E	W,W;A(F)(W),d;K	I,d,d;A	d,(F)(W);K$28,G,W;E	W,W;A(F)(W),d;K	H,d,d;A	d,(F)(W);K$32,G,G;K$4,M,M;y$65535,M,W;y$65532,J,d;Q	W,d;f	a5;N	T,a2;U	a1;a6:K$4,J,c;E	c,c;A(F)(c),k;At	T,k,g;E	J,z;A(F)(z),AF;At	W,AF,u;K	g->63,g,g;K$32768,g,g;K	u->63,u,u;K$32768,u,u;Ak$16,u,u;K	g>>16,u,g;A	g,(F)(c);At	d,k,c;At	I,AF,k;K	c->63,c,c;K$32768,c,c;K	k->63,k,k;K$32768,k,k;Ak$16,k,k;K	c>>16,k,c;A	c,(F)(z);K$8,J,J;K	M<<3,j,c;Q	J,c;AC	a6;U	a0

TEXT ·Fn30866(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2
C	F,m+0(FP)
C	32(F),H;E	G,J;A(H)(J),J;E	J,J;K$4,G,M;E	M,M;A(H)(M),M;K$12,M,M;E	M,M;A(H)(J),J;A(H)(M),H;R	H,a0;n	56(F),(M,T);l	T,H;AB	a4;K	H<<4,M,H;n(H),(H,r);C	Ty4(SB),M;l	M,H;f	a3
A	G,l0+8(FP)
A	J,52a;C(r),I;L(I)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
A	52a,J;a0:C	G,I;C	J,G;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:
O(P)
a2:
O(P)
a3:C	H,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn30875(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),J;K$24,G,M;E	M,M;A(J)(M),G;A	G,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn30803(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;N	F,a2;C	H,F;A	68a,G
A	l3+20(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn30819(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:N	F,a2;C	32(H),G;A	68a,I;K$32,I,I;E	I,I;C(G)(I),I
A	l0+8(FP),H
K$176,H,H;E	H,H;C	I,(G)(H);C	Y,F;a2:
A F,r0+24(FP)
O(P)

TEXT ·Fn30902(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
AZ$31,I,a0;K	H,I,G;Q$0,G;t	GT,G,Y,G;y$2147483584,G,F
A F,r0+24(FP)
O(P)
a0:V	I,H,G;y$-64,G,G;C	Y,I;V	G,I,G;A	G,I;y	I->31,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn30917(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$784,G,J;E	J,J;A(H)(J),J;N	J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn30911(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;N	F,a1;C	32(H),H
A	l0+8(FP),G
A	l1+12(FP),I
a0:K$800,G,G;E	G,G;A(H)(G),G;E	I,I;A	G,(H)(I);C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn30922(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$100,G,J;E	J,J;A(H)(J),G;A	G,44a;K$8,I,J;E	J,J;C	J,48a;A(H)(J),I;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),H;C	48a,J;A	Y,(H)(J)
A	l1+12(FP),J
K$4,J,J;E	J,J;C	J,48a;A(H)(J),I;A	44a,G;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:
O(P)
a1:C	32(H),F;C	48a,G;A	Y,(F)(G)
O(P)

TEXT ·Fn30935(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$8,G,H;E	H,H;K$32,I,M;E	M,M;A(J)(M),M;n	56(F),(T,W);A(J)(H),G;l	W,M;AB	a3;K	M<<4,T,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I);C	Y,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn30988(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$156,G,J;E	J,J;C(H)(J),J;K$24,I,M;E	M,M;C	J,(H)(M);K$148,G,J;E	J,J;C(H)(J),J;K$16,I,M;E	M,M;C	J,(H)(M);K$140,G,J;E	J,J;C(H)(J),J;K$8,I,M;E	M,M;C	J,(H)(M);K$132,G,G;E	G,G;C(H)(G),G;E	I,I;C	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31043(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$8,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31044(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$12,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31045(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31046(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$20,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31047(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$24,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31048(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$28,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31049(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$32,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31050(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$36,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31051(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$40,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31052(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$44,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31054(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$588,G,J;E	J,J;A(M)(J),J;K$52,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31056(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$60,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31057(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$588,G,H;E	H,H;A(J)(H),H;K$64,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31060(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$592,G,J;E	J,J;A(M)(J),J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31061(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$592,G,H;E	H,H;A(J)(H),H;K$28,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31075(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$760,G,G;E	G,G;E	I,I;A(H)(G),G;Z	Y,(H)(I);R	G,a0;K$1500,G,G;E	G,G;A(H)(G),G;C$65535,J;Q	J,G;w	a0;C$1,G;Z	G,(H)(I);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31107(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$188,G,J;E	J,J;C(H)(J),J;K$24,I,M;E	M,M;C	J,(H)(M);K$180,G,J;E	J,J;C(H)(J),J;K$16,I,M;E	M,M;C	J,(H)(M);K$172,G,J;E	J,J;C(H)(J),J;K$8,I,M;E	M,M;C	J,(H)(M);K$164,G,G;E	G,G;C(H)(G),G;E	I,I;C	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31109(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;R	I,a0;K$152,G,T;E	T,T;A(M)(T),T;E	I,I;A	T,(M)(I);a0:R	H,a1;K$156,G,I;E	I,I;A(M)(I),I;E	H,H;A	I,(M)(H);a1:R	J,a2;K$160,G,G;E	G,G;A(M)(G),G;E	J,I;A	G,(M)(I);a2:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn3113(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$40,G,I;E	I,I;C	Y,(F)(I);K$32,G,I;E	I,I;C	Y,(F)(I);K$24,G,I;E	I,I;C	Y,(F)(I);K$16,G,I;E	I,I;C	Y,(F)(I);K$8,G,I;E	I,I;C	Y,(F)(I);E	G,G;C	Y,(F)(G)
O(P)

TEXT ·Fn31142(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),H;K$504,H,H;E	H,H;A(I)(H),H;K$44,G,J;E	J,J;A(I)(J),G;AJ$108,H;w	a0;K$108,H,H;E	H,H;A(I)(H),H;N	H,a4;a0:C	Y,I;a1:R	I,a2
C	F,m+0(FP)
C	J,48a;C F,8a;A G,16a;L ·gcasmFwdFn30776(SB)
C	m+0(FP),I
A	40(I),H;N	H,a3;C	32(I),F;C	48a,G;A	Y,(F)(G);a2:
O(P)
a3:
O(P)
a4:K$8,H,M;E	M,M;A(I)(M),M;Q	G,M;w	a5;K$4,H,H;E	H,H;A(I)(H),H;N	H,a4;U	a0;a5:C	H,I;U	a1

TEXT ·Fn31161(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;E	G,H;A(I)(H),H;K$132,H,H;E	H,H;A(I)(H),H;K$104,H,J;E	J,J;X(I)(J),J;K$16,G,M;E	M,M;A	J,(I)(M);K$105,H,H;E	H,H;X(I)(H),H;K$20,G,G;E	G,G;V	J,H,H;K$1,H,H;A	H,(I)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3121(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
V$8,H,J;E	J,J;A(I)(J),G;R	G,a0;C	J,48a;C F,8a;A G,16a;L ·Fn32794(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),H
a0:V$16,H,G;C F,8a;A G,16a;L ·gcasmFwdFn3096(SB)
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn31227(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;C$8,M;A	M,(H)(J);K$16,G,G;E	G,G;A(H)(G),G;K$8,G,G;E	G,G;A(H)(G),G;E	I,I;AT$16,G,J;AS	G,J,J;C$4278255360,M;y	M,J,J;AT$8,G,G;AS	J>>8,G,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31231(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;C$10,M;A	M,(H)(J);K$16,G,G;E	G,G;A(H)(G),G;K$8,G,G;E	G,G;A(H)(G),G;E	I,I;AT$16,G,J;AS	G,J,J;C$4278255360,M;y	M,J,J;AT$8,G,G;AS	J>>8,G,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31233(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	I,(H)(M);K$16,G,G;E	G,G;A(H)(G),G;K$12,G,I;E	I,I;A(H)(I),I;AT$16,I,M;AS	M,I,M;C$4278255360,T;y	T,M,M;AT$8,I,I;AS	M>>8,I,I;R	I,a0;V$4,J,M;E	M,M;A(H)(M),M;C	Y,W;U	a2;a0:C	Y,G;a1:A	J,80(F);C	G,F
A F,r0+16(FP)
O(P)
a2:K	I,W,d;AN$1,d,$31,d;AU$2,d,j;K	j<<1,j,j;K	G,j,j;K$20,j,c;E	c,c;K$16,j,k;E	k,k;A(H)(k),k;AT$16,k,g;AS	k,g,g;y	T,g,g;AT$8,k,k;AS	g>>8,k,k;A(H)(c),c;Q	k,M;AM	a3;AT$16,c,W;AS	W,c,W;y	T,W,W;AT$8,c,c;AS	W>>8,c,W;Q	W,M;Ag	a5;K$1,d,W;U	a4;a3:C	d,I;a4:Q	W,I;AC	a2;U	a6;a5:K$24,j,G;E	G,G;A(H)(G),G;V	k,M,I;MVN	I,H;AT$16,G,M;AS	M,G,M;y	T,M,M;AT$8,G,G;AS	M>>8,G,G;K	G,I,I;Q	H,G;t	LS,I,Y,G;U	a1;a6:C	Y,G;U	a1

TEXT ·Fn31238(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;C$12,M;A	M,(H)(J);K$16,G,G;E	G,G;A(H)(G),G;K$8,G,G;E	G,G;A(H)(G),G;E	I,I;AT$16,G,J;AS	G,J,J;C$4278255360,M;y	M,J,J;AT$8,G,G;AS	J>>8,G,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31239(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;A	80(F),J;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	I,(H)(M);K$16,G,G;E	G,G;A(H)(G),G;K$12,G,I;E	I,I;A(H)(I),I;AT$16,I,M;AS	M,I,M;C$4278255360,T;y	T,M,M;AT$8,I,I;AS	M>>8,I,I;R	I,a0;V$4,J,M;E	M,M;A(H)(M),M;C	Y,W;U	a2;a0:C	Y,G;a1:A	J,80(F);C	G,F
A F,r0+16(FP)
O(P)
a2:K	I,W,d;AN$1,d,$31,d;AU$2,d,j;K	j<<1,j,j;K	G,j,j;K$20,j,c;E	c,c;K$16,j,k;E	k,k;A(H)(k),k;AT$16,k,g;AS	k,g,g;y	T,g,g;AT$8,k,k;AS	g>>8,k,k;A(H)(c),c;Q	k,M;AM	a3;AT$16,c,W;AS	W,c,W;y	T,W,W;AT$8,c,c;AS	W>>8,c,W;Q	W,M;Ag	a5;K$1,d,W;U	a4;a3:C	d,I;a4:Q	W,I;AC	a2;U	a6;a5:K$24,j,G;E	G,G;A(H)(G),G;AT$16,G,I;AS	I,G,I;y	T,I,I;AT$8,G,G;AS	I>>8,G,G;U	a1;a6:C	Y,G;U	a1

TEXT ·Fn31244(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,I,J;E	J,J;C$13,M;A	M,(H)(J);K$16,G,G;E	G,G;A(H)(G),G;K$8,G,G;E	G,G;A(H)(G),G;E	I,I;AT$16,G,J;AS	G,J,J;C$4278255360,M;y	M,J,J;AT$8,G,G;AS	J>>8,G,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31246(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$36,G,J;E	J,J;A	Y,(H)(J);K$44,G,J;E	J,J;A(H)(J),J;R	J,a0;K$40,G,M;E	M,M;A(H)(M),I;R	I,a0
C	F,m+0(FP)
C	M,48a;C	J,G;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),F;C	48a,G;A	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn31259(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,76a;V$16,M,T;A	T,80(F);V$4,M,T;E	T,T;C	T,80a;A	Y,(J)(T);V$4,M,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn31298(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(J),G;C	80a,I;A(G)(I),F;A	76a,G;A	G,80(J)
A F,r0+16(FP)
O(P)

TEXT ·Fn31260(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$584,H,H;E	H,H;A(J)(H),H;K$8,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31261(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$584,H,H;E	H,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3129(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+328(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3130(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn31310(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$924,G,J;E	J,J;A(H)(J),J;R	J,a0
C	F,m+0(FP)
A	J,52a;K$100,G,M;E	M,M;K$104,G,T;E	T,T;A(H)(T),G;K$12,J,I;A(H)(M),H;A	H,48a;C F,8a;S(G,I),16a;L ·gcasmFwdFn30820(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;A	48a,G;A	52a,I;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn31326(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$932,G,J;E	J,J;A(H)(J),J;R	J,a0
C	F,m+0(FP)
A	J,52a;K$100,G,M;E	M,M;K$104,G,T;E	T,T;A(H)(T),G;K$8,J,I;A(H)(M),H;A	H,48a;C F,8a;S(G,I),16a;L ·gcasmFwdFn30820(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;A	48a,G;A	52a,I;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn31378(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$20,I,M;E	M,M;C(J)(M),M;K$24,G,T;E	T,T;C	M,(J)(T);E	I,M;A(J)(M),M;K$4,G,T;E	T,T;A	M,(J)(T);C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn31379(SB)
C	m+0(FP),F
A	l0+8(FP),G
A	l1+12(FP),I
C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn31379(SB)
O(P)

TEXT ·Fn31380(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$36,G,J;E	J,J;A(H)(J),J;E	J,J;A(H)(J),J;K$100,J,J;E	J,J;K$40,G,M;E	M,M;A(H)(J),G;A(H)(M),I;R	I,a0;A	G,48a;A	I,52a;C	G,H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn30742(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;A	48a,G;A	52a,I;a0:C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
O(P)
a1:
O(P)

TEXT ·Fn31408(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$76,G,I;E	I,I;A	Y,(F)(I);K$64,G,I;E	I,I;A	Y,(F)(I);K$52,G,I;E	I,I;A	Y,(F)(I);K$40,G,I;E	I,I;A	Y,(F)(I);K$28,G,I;E	I,I;A	Y,(F)(I);K$12,G,I;E	I,I;C$1,H;C	H,(F)(I);K$4,G,G;E	G,G;A	Y,(F)(G)
O(P)

TEXT ·Fn31414(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$76,G,I;E	I,I;A	Y,(F)(I);K$64,G,I;E	I,I;A	Y,(F)(I);K$52,G,I;E	I,I;A	Y,(F)(I);K$40,G,I;E	I,I;A	Y,(F)(I);K$28,G,I;E	I,I;A	Y,(F)(I);K$12,G,I;E	I,I;C$2,H;C	H,(F)(I);K$4,G,G;E	G,G;A	Y,(F)(G)
O(P)

TEXT ·Fn31431(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$8,H,J;E	J,J;C	Y,(F)(J);E	H,M;C	Y,(F)(M);K$72,I,T;E	T,T;A(F)(T),T;K$16,G,G;E	G,G;A(F)(G),G;Q	T,G;f	a2;AJ$108,I;w	a2;R	H,a2;K$110,I,G;E	G,G;AL(F)(G),G;R	G,a1;K$112,I,I;E	I,I;A(F)(I),I;K$4,I,T;E	T,T;E	I,W;A(F)(T),T;A(F)(W),W;Q$1,G;w	a0;K$8,I,d;C	W,j;C	T,c;U	a5;a0:C	T,G;C	W,I;U	a4;a1:C	Y,G;C	Y,I;C	Y,T;C	Y,W;U	a3;a2:
O(P)
a3:A	G,(F)(J);A	I,(F)(M);K$12,H,G;E	G,G;A	T,(F)(G);K$4,H,G;E	G,G;A	W,(F)(G);U	a2;a4:C	G,d;C	I,G;C	W,I;C	T,W;C	d,T;U	a3;a5:K$4,d,k;E	k,k;A(F)(k),k;E	d,g;A(F)(g),g;K$8,d,d;K	G<<3,I,z;Q	k,c;t	LT,k,c,c;Q	k,T;t	GT,k,T,T;Q	g,j;t	LT,g,j,j;Q	g,W;t	GT,g,W,W;Q	d,z;AC	a5;C	c,G;C	j,I;U	a4

TEXT ·Fn31466(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C	I,G;C$8572267,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a0;C$12,F;U	a1;a0:
C	m+0(FP),G
C	32(G),G
A	l0+8(FP),I
K$76,I,H;E	H,H;C(G)(H),H
A	l2+16(FP),J
K$8,J,M;E	M,M;C	H,(G)(M);K$68,I,I;E	I,I;C(G)(I),I;E	J,H;C	I,(G)(H);C	Y,F;a1:
A F,r0+24(FP)
O(P)

TEXT ·Fn31518(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$8,G,I;E	I,I;A(F)(I),I;R	I,a0;K$16,G,G;E	G,G;A(F)(G),G;K$16,G,H;E	H,H;A(F)(H),H;K$124,I,J;E	J,J;A	H,(F)(J);K$8,G,H;E	H,H;C(F)(H),H;K$116,I,J;E	J,J;C	H,(F)(J);E	G,G;C(F)(G),G;K$108,I,I;E	I,I;C	G,(F)(I);a0:
O(P)

TEXT ·Fn31530(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),H;E	G,J;A(H)(J),J;A	J,44a;K$108,G,M;E	M,M;C	M,48a;A(H)(M),I;C	J,G;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),H;C	48a,J;A	Y,(H)(J)
A	l0+8(FP),J
K$116,J,J;E	J,J;C	J,48a;A(H)(J),I;A	44a,G;C F,8a;S(G,I),16a;L ·Fn30730(SB)
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),F;C	48a,G;A	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn31554(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;E	G,H;A(I)(H),H;K$376,H,J;E	J,J;A(I)(J),J;K$16,G,M;E	M,M;A	J,(I)(M);K$384,H,M;E	M,M;A(I)(M),M;K$24,G,T;E	T,T;A	M,(I)(T);K$380,H,H;E	H,H;A(I)(H),H;K$20,G,G;E	G,G;V	J,H,H;A	H,(I)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31556(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$16,G,J;E	J,J;A(H)(J),J;Q	J,I;AB	a0;C	Y,G;U	a2;a0:K$20,G,M;E	M,M;A(H)(M),M;K	J,M,J;Q	J,I;AM	a1;C	Y,G;U	a2;a1:K$24,G,G;E	G,G;A(H)(G),G;K	I<<1,G,G;E	G,G;AL(H)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31560(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$488,H,H;E	H,H;A(J)(H),H;K$8,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31561(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$488,H,H;E	H,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31567(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$12,G,M;E	M,M;A(J)(M),G;K$22,G,M;E	M,M;AL(J)(M),M;K$58,G,T;E	T,T;AL(J)(T),T;K$4,G,W;E	W,W;A(J)(W),J;K	M,I,M;K	T,M,M;Q	M,J;AM	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn30733(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a2;a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31608(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$32,G;C F,8a;A G,16a;L ·gcasmFwdFn14150(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),G
A	l0+8(FP),I
K$12,I,H;E	H,H;A	F,(G)(H);N	F,a0;C$-2,F
A F,r0+16(FP)
O(P)
a0:K$8,I,H;E	H,H;A	Y,(G)(H);E	I,I;C$137438953472,H;C	H,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31612(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,J;A(H)(J),I;C F,8a;S(G,I),16a;L ·gcasmFwdFn31610(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;N	F,a2;C	H,F
A	l1+12(FP),G
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn31601(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;R	F,a3;A	F,68a;C	H,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn31597(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	68a,F;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn31648(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2176(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246908,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31649(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246908,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2184(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn31650(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2176(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246908,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31649(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246908,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2192(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn3168(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),H;R	H,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	Y,G;C F,8a;A G,16a;L ·gcasmFwdFn3098(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
E	I,H;A	F,(G)(H);K$4,F,F;E	F,F;A(G)(F),F;y$64,F,F;K$8,I,I;E	I,I;Q$0,F;C$6,F;C$262,H;t	NE,F,H,F;A	F,(G)(I)
O(P)

TEXT ·Fn31700(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),M;A	96(F),T;V	T,M,T;Q$65536,T;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),T;V$32,M,M;A	M,80(F);E	G,M;A(T)(M),M;K$36,M,M;E	M,M;A(T)(M),M;n	56(F),(T,W);l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty11(SB),T;l	T,M;f	a2
C	F,m+0(FP)
C(r),M;L(M)
C	m+0(FP),M
A	40(M),T;R	T,a1
O(P)
a1:A	80(M),F;K$32,F,F;A	F,80(M)
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31706(SB),$48-36
D
C m+0(FP),F
A l0+8(FP),G
s l1+16(FP),F0
A l2+24(FP),I
A l3+28(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$44,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty12(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+32(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+32(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31712(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$156,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	Y,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+16(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31713(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$156,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C$3,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+16(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31714(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$156,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C$1,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+16(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31715(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$156,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C$2,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+16(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31755(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn31754(SB)
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),H
K$32,H,J;E	J,J;s(I)(J),F0;K$16,H,H;E	H,H;s(I)(H),F1;FSUBD	F1,F0,F0;s	·gcf64_401921fb54442d18(SB),F1;Am	F1,F0,F1;FRINTMD	F1,F1;s	·gcf64_c01921fb54442d18(SB),F2;FMULD	F2,F1,F1;Aq	F0,F1,F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn31761(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn31754(SB)
C	m+0(FP),I
C	32(I),I
A	l1+12(FP),H
K$32,H,J;E	J,J;s(I)(J),F0;K$16,H,H;E	H,H;s(I)(H),F1;FSUBD	F1,F0,F0;s	·gcf64_401921fb54442d18(SB),F1;Am	F1,F0,F1;FRINTMD	F1,F1;s	·gcf64_c01921fb54442d18(SB),F2;FMULD	F2,F1,F1;Aq	F0,F1,F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn31780(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),M;A	96(F),T;V	T,M,T;Q$65536,T;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),T;V$32,M,M;A	M,80(F);E	G,M;A(T)(M),M;K$28,M,M;E	M,M;A(T)(M),M;n	56(F),(T,W);l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty11(SB),T;l	T,M;f	a2
C	F,m+0(FP)
C(r),M;L(M)
C	m+0(FP),M
A	40(M),T;R	T,a1
O(P)
a1:A	80(M),F;K$32,F,F;A	F,80(M)
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31784(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2200(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246972,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31785(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246972,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2208(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn31786(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2200(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246972,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31785(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246972,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2216(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn31815(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2224(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246996,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31816(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246996,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2232(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn31817(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2224(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28246996,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn31816(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28246996,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2240(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn31844(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,64a;C$25837528,J;A	J,(I)(H);K$48,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;C	64a,H;C$25837944,J;A	J,(I)(H)
A	l0+8(FP),I
K$12,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn31845(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C	H,64a;C$25837528,J;A	J,(I)(H);K$48,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;C	64a,H;C$25837944,J;A	J,(I)(H)
A	l0+8(FP),I
K$12,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn31875(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;Q$2,H;AB	a2;K$84,G,J;E	J,J;A(M)(J),T;R	H,a0;A	I,H;y$31,H,H;C$1,W;AU	H,W,H;U	a1;a0:C	Y,H;a1:y$31,I,I;NEG	I,I;C$-2,W;AT	I,W,I;y	T,I,I;AR	H,I,I;A	I,(M)(J);C	G,F
A F,r0+24(FP)
O(P)
a2:E	J,I;C$1,H;A	H,(M)(I);C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn31893(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	J,J;A(M)(J),J;Q$0,J;AY	a1;R	H,a0;K	I<<6,G,G;K$2040,G,F
A F,r0+24(FP)
O(P)
a0:K	I<<6,G,G;K$2232,G,F
A F,r0+24(FP)
O(P)
a1:K$1860,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn31904(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),I;E	G,H;A(I)(H),I;A	I,64a;C$64,G;C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;R	F,a0;A	F,68a;C	F,G;C	I,F
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a1;A	68a,F
C	m+0(FP),I
a0:A	64a,G
A	l2+16(FP),H
A	l3+20(FP),J
C	F,M;C	I,F;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn35252(SB)
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn3195(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;N	J,a2;K$16,G,F;E	F,F;A(H)(F),F;Q$8,F;w	a0;V$8,F,F;U	a1;a0:C$27981276,F;a1:K$4,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)
a2:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a3
O(P)
a3:
O(P)

TEXT ·Fn31974(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),M;A	96(F),T;V	T,M,T;Q$65536,T;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),T;V$32,M,M;A	M,80(F);E	G,M;A(T)(M),M;K$284,M,M;E	M,M;A(T)(M),M;n	56(F),(T,W);l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty9(SB),T;l	T,M;f	a2
C	F,m+0(FP)
C(r),M;C	J,H;L(M)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn31976(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),M;A	96(F),T;V	T,M,T;Q$65536,T;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),T;V$32,M,M;A	M,80(F);E	G,M;A(T)(M),M;K$292,M,M;E	M,M;A(T)(M),M;n	56(F),(T,W);l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty9(SB),T;l	T,M;f	a2
C	F,m+0(FP)
C(r),M;C	J,H;L(M)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32009(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25840696,J;A	J,(I)(H);C$3140,I;U	a1;a0:V$64,I,I
A	l0+8(FP),G
a1:A	I,68a;K	G,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a2;A	68a,I;Q$4,I;f	a0
A	l0+8(FP),F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32010(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25840696,J;A	J,(I)(H);C$3140,I;U	a1;a0:V$64,I,I
A	l0+8(FP),G
a1:A	I,68a;K	G,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a2;A	68a,I;Q$4,I;f	a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
O(P)
a2:
O(P)

TEXT ·Fn32024(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2248(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247120,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32025(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247120,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2256(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32026(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2248(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247120,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32025(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247120,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2264(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32054(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn32040(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
K$24,H,H;E	H,H;C$3,J;A	J,(I)(H);C$64,G;C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),G;U	a3;a0:A	F,68a;C	F,G;C	I,F
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:
O(P)
a2:C	32(H),G;A	68a,F;a3:
A	l0+8(FP),I
K$8,I,I;E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn32060(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;C$25842204,H;A	H,(I)(G);C F,8a;L ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0
A	l0+8(FP),H
K$4,H,H;C	F,I;C	G,F;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0
A	l0+8(FP),H
K$40,H,H;C	F,I;C	G,F;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32087(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25842336,J;A	J,(I)(H);K$148,G,H;E	H,H;X(I)(H),H;R	H,a0;K$140,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:K$4,G,G;C F,8a;A G,16a;L ·gcasmFwdFn32069(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
A	l0+8(FP),F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32129(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$56,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32133(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	J,T;A(M)(T),T;Q$0,T;Ac	a0;C	Y,F;U	a1;a0:
C	F,m+0(FP)
K$4,G,T;E	T,T;A(M)(T),T;C$1,W;V	I,W,W;K$100,G,d;E	d,d;Z(M)(d),M;Q$0,T;t	NE,I,W,T;Q$0,M;t	GT,T,I,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn31730(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a2;a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn32136(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2272(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247132,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32137(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247132,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2280(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32138(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2272(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247132,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32137(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247132,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2288(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32163(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2296(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247148,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32164(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247148,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2304(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32165(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2296(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247148,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32164(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247148,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2312(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32167(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	I,H;C$2,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a2;C	32(J),G
A	l1+12(FP),I
E	I,I;A(G)(I),I;Q$0,I;AY	a0;C	·_consts+2320(SB),I;K	F<<2,I,I;E	I,I;A(G)(I),G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32180(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2328(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247160,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32181(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247160,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2336(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32182(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2328(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247160,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32181(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247160,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2344(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32193(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;AU$2,I,M;K	M<<1,M,M;K	H,M,H;A	H,68a;V$11,H,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn32190(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;A	68a,J;V$12,J,G;C	H,F
A	l3+20(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn32190(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+24(FP)
O(P)
a1:C	32(H),G
A	l3+20(FP),I
E	I,I;A(G)(I),G;A	64a,I;V	F,I,I;Q$0,G;t	LE,I,Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn32201(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2352(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247188,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32202(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247188,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2360(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32203(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2352(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28247188,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32202(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28247188,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2368(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32208(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	I,I;C	I,64a;C$11,J;At	I,J,J;K$3,J,F;AZ$63,F,a0;C$30,G;CBZ G,gcasmdivs60;CMN$1,G;w gcasmdivs60;SDIV G,F,F;B gcasmdivd60;gcasmdivs60:STP(F,G),8a;L Hp400(SB);C 24a,F;gcasmdivd60:U	a1;a0:K$4,J,F;C$30,G;CBZ G,gcasmdivs76;CMN$1,G;w gcasmdivs76;SDIV G,F,F;B gcasmdivd76;gcasmdivs76:STP(F,G),8a;L Hp400(SB);C 24a,F;gcasmdivd76:V$1,F,F;a1:C$354,G;C	64a,I;At	I,G,G;V$354,G,G
A	l2+16(FP),I
Au	I,F0;s	·gcf64_403d800000000000(SB),F1;FMULD	F1,F0,F0;FRINTPD	F0,F0;Az	G,F1;Aq	F0,F1,F0;Az	F,F1;Aq	F0,F1,F0;AP	F0,F0;w	a2;C	Y,G;U	a5;a2:s	·gcf64_c3e0000000000000(SB),F1;AP	F1,F0;AC	a3;C$-9223372036854775808,G;U	a5;a3:s	·gcf64_43e0000000000000(SB),F1;AP	F0,F1;AC	a4;C$9223372036854775807,G;U	a5;a4:FCVTZSD	F0,G;a5:C	G,F
C F,r0+24(FP)
O(P)

TEXT ·Fn32209(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
K$1,H,G;E	G,G;K	G>>31,H,G;K$1,G,G;y$-2,G,G;V	G,H,G;K$30,G,G;Q$11,H;f	a0;C$11,H;Ar	I,H,I;K$14,I,H;A	H,H;C$2290649225,J;At	J,H,J;Aw$36,J,J;V	H->63,J,H;AU$5,H,J;V	H<<1,J,H;V	H,I,I;K$14,I,I;Q$11,I;C$30,I;t	LT,I,G,G;a0:C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn32221(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	G,J;A(M)(J),J;K$240,J,J;E	J,J;A(M)(J),J;n	56(F),(M,T);l	T,J;AB	a3;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3223(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+336(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3224(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn32259(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$140,G,J;E	J,J;A(H)(J),J;R	J,a0;E	J,M;A(H)(M),M;K$4,M,M;E	M,M;A(H)(M),H;n	56(F),(M,T);l	T,H;AB	a4;K	H<<4,M,H;n(H),(H,r);C	Ty4(SB),M;l	M,H;f	a3;C(r),I;C	J,G;L(I)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:K$72,G,G;C F,8a;A G,16a;L ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)
a3:C	H,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn32293(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$4,I,H;E	H,H;A(F)(H),J;K$4,G,M;E	M,M;A	J,(F)(M);E	G,J;C$25849780,M;A	M,(F)(J);K$8,I,J;E	J,J;AL(F)(J),J;K$8,G,M;E	M,M;AQ	J,(F)(M);K$10,I,I;E	I,I;X(F)(I),I;K$10,G,G;E	G,G;Z	I,(F)(G);A	Y,(F)(H)
O(P)

TEXT ·Fn3238(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+344(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3239(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn32395(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$56,G,J;E	J,J;AQ	Y,(H)(J);K$44,G,J;E	J,J;A	Y,(H)(J);K$36,G,J;E	J,J;C	Y,(H)(J);K$4,G,J;E	J,J;Z	Y,(H)(J);E	G,J;C$25855028,M;A	M,(H)(J);C F,8a;S(G,I),16a;L ·gcasmFwdFn32396(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)

TEXT ·Fn32498(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	I,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I);Q$0,F;AA	EQ,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32503(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;Q$999,I;AC	a0;K$4,G,H;E	H,H;Z	Y,(F)(H);K$2,G,H;E	H,H;C$-1,J;AQ	J,(F)(H);E	G,H;AQ	I,(F)(H);K$8,G,G;E	G,G;Z	Y,(F)(G)
O(P)
a0:K$8,G,I;E	I,I;C$1,H;Z	H,(F)(I);E	G,G;C$65810,I;A	I,(F)(G)
O(P)

TEXT ·Fn32544(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$148,I,M;E	M,M;X(J)(M),J;AZ$0,J,a0;K$144,I,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
O(P)
a0:K$16,I,I;C$3,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn35508(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn32551(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
y$512,H,J;y$256,H,M;y$768,H,H;Q$0,J;C$196,J;C$68,T;t	NE,J,T,J;Q$0,M;C$4,M;t	NE,M,J,J;Q$768,H;C$132,H;t	EQ,H,J,H;K	H,I,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a0
O(P)
a0:
O(P)

TEXT ·Fn32561(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$24,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32562(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$28,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32563(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$32,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32564(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$20,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32566(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$40,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32567(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$1324,G,H;E	H,H;A(J)(H),H;K$44,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;K$1324,G,G;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32628(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25858084,J;A	J,(I)(H);K$352,G,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$288,I,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·Fn32087(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn3266(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;C	·_consts+352(SB),T;A(M)(T),M;N	M,a0
A	G,l0+8(FP)
C	Y,I;C	Y,H;C	G,J;C	Y,G;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn34893(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;C	32(M),H;C	·_consts+352(SB),J;A	F,(H)(J)
A	l0+8(FP),G
C	F,M
C	m+0(FP),F
a0:C	G,I;C	M,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn33843(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32662(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;AU$2,H,M;K	M<<2,M,M;K	G,M,M;K	I<<2,M,M;K$8,M,M;E	M,M;A(J)(M),M;Q$5,H;w	a0;N	M,a0;K	I<<2,G,G;K$108,G,G;E	G,G;A(J)(G),M;a0:C	M,F
A F,r0+24(FP)
O(P)

TEXT ·Fn32680(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25858952,J;A	J,(I)(H);K$288,G,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$128,I,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32685(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25858952,J;A	J,(I)(H);K$288,G,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$128,I,G;C F,8a;A G,16a;L ·gcasmFwdFn32393(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn32689(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$24,G,J;E	J,J;A	Y,(F)(J);K$16,G,J;E	J,J;C	Y,(F)(J);K$12,G,J;E	J,J;C$-1,M;A	M,(F)(J);K$10,G,J;E	J,J;AQ	H,(F)(J);K$8,G,H;E	H,H;AQ	I,(F)(H);E	G,G;C$2,I;A	I,(F)(G)
O(P)

TEXT ·Fn32690(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$24,G,J;E	J,J;A	Y,(F)(J);K$16,G,J;E	J,J;C	Y,(F)(J);K$14,G,J;E	J,J;AQ	H,(F)(J);K$12,G,H;E	H,H;AQ	I,(F)(H);K$8,G,I;E	I,I;C$-1,H;A	H,(F)(I);E	G,G;C$3,I;A	I,(F)(G)
O(P)

TEXT ·Fn32694(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$32,G,I;E	I,I;C	Y,(F)(I);K$24,G,I;E	I,I;C	Y,(F)(I);K$16,G,I;E	I,I;C	Y,(F)(I);K$8,G,I;E	I,I;C	Y,(F)(I);E	G,I;C	Y,(F)(I);K$36,G,G;E	G,G;C$1,I;Z	I,(F)(G)
O(P)

TEXT ·Fn32772(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),M;A	96(F),T;V	T,M,T;Q$65536,T;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),T;V$32,M,M;A	M,80(F);E	G,M;A(T)(M),M;K$80,M,M;E	M,M;A(T)(M),M;n	56(F),(T,W);l	W,M;AB	a3;K	M<<4,T,M;n(M),(M,r);C	Ty11(SB),T;l	T,M;f	a2
C	F,m+0(FP)
C(r),M;L(M)
C	m+0(FP),M
A	40(M),T;R	T,a1
O(P)
a1:A	80(M),F;K$32,F,F;A	F,80(M)
O(P)
a2:C	M,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn32785(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$80,G,H;E	H,H;K$84,G,G;E	G,G;C$2000000000,J;Q	J,I;C$2000000000,J;t	LT,I,J,I;Q$0,I;t	GE,I,Y,I;A	I,(F)(H);A(F)(G),H;Q	H,I;AE	a0;A	I,(F)(G);a0:
O(P)

TEXT ·Fn32786(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$84,G,H;E	H,H;K$80,G,G;E	G,G;Q$127,I;C$127,J;t	LT,I,J,I;Q$0,I;t	GE,I,Y,I;A	I,(F)(H);A(F)(G),H;Q	H,I;Ac	a0;A	I,(F)(G);a0:
O(P)

TEXT ·Fn32787(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$88,G,H;E	H,H;K$92,G,G;E	G,G;C$2000000000,J;Q	J,I;C$2000000000,J;t	LT,I,J,I;Q$0,I;t	GE,I,Y,I;A	I,(F)(H);A(F)(G),H;Q	H,I;AE	a0;A	I,(F)(G);a0:
O(P)

TEXT ·Fn32788(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$92,G,H;E	H,H;K$88,G,G;E	G,G;Q$127,I;C$127,J;t	LT,I,J,I;Q$0,I;t	GE,I,Y,I;A	I,(F)(H);A(F)(G),H;Q	H,I;Ac	a0;A	I,(F)(G);a0:
O(P)

TEXT ·Fn32789(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;E	H,H;A(F)(H),H;Q$0,H;AY	a1;K$98,G,H;R	I,a0;C$3,J;U	a3;a0:E	H,G;AQ	Y,(F)(G);a1:
O(P)
a2:K$2,H,H;K$2,I,I;V$1,J,J;a3:E	I,M;AL(F)(M),M;E	H,T;AQ	M,(F)(T);R	M,a4;Q$1,J;AC	a2;a4:K$104,G,G;E	G,G;AQ	Y,(F)(G)
O(P)

TEXT ·Fn3279(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;N	J,a2;K$16,G,F;E	F,F;A(H)(F),F;Q$16,F;w	a0;V$16,F,F;U	a1;a0:C$27981276,F;a1:K$4,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)
a2:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a3
O(P)
a3:
O(P)

TEXT ·Fn32794(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;C	32(F),M;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:V$32,H,H;A	H,80(F);R	G,a1;E	G,H;A(M)(H),H;K$4,H,H;E	H,H;A(M)(H),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a3
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn32795(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),W;K$4,G,d;E	d,d;X(W)(d),j;AW$0,j,a0;C$2,j;AQ	j,(W)(d);a0:
C	F,m+0(FP)
K$8,G,j;E	j,j;A(W)(j),j;AQ(W)(d),W;AN$5,W,$27,d;Q$0,W;t	LT,j,d,W;C	I,J;C	Y,M;C	H,T;C	Y,I;C	W,H;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a1
O(P)
a1:
O(P)

TEXT ·Fn32796(SB),$96-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),W;K$4,G,d;E	d,d;X(W)(d),j;AW$0,j,a0;C$2,j;AQ	j,(W)(d);a0:
C	F,m+0(FP)
K$8,G,j;E	j,j;A(W)(j),j;AQ(W)(d),W;AN$5,W,$27,d;Q$0,W;t	LT,j,d,W;C	H,M;C	J,T;C	W,H;C	I,J;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn35558(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a1
O(P)
a1:
O(P)

TEXT ·Fn32800(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	I,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3281(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;V$8,G,H;E	H,H;A(I)(H),I;R	I,a0;C	H,64a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn32900(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	64a,H;A	Y,(I)(H)
A	l0+8(FP),G
a0:V$16,G,G;C F,8a;A G,16a;L ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)

TEXT ·Fn32813(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$28,G,H;E	H,H;A	Y,(I)(H);K$12,G,H;E	H,H;Z	Y,(I)(H);K$8,G,H;E	H,H;C$3,J;A	J,(I)(H);K$4,G,H;E	H,H;K$16,G,J;A	J,(I)(H);E	G,H;C$25862932,J;A	J,(I)(H);C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32832(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;C$25863196,J;A	J,(I)(H);E	G,H;C$25863172,J;A	J,(I)(H);K$16,G,H;E	H,H;X(I)(H),H;R	H,a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$8,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)
a1:
O(P)

TEXT ·Fn32833(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25863196,J;A	J,(I)(H);V$4,G,H;E	H,J;C$25863172,M;A	M,(I)(J);K$12,G,J;E	J,J;X(I)(J),J;R	J,a0
C	F,m+0(FP)
A	H,52a;K$4,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;A	52a,H;a0:C	H,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32834(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25863196,J;A	J,(I)(H);V$4,G,H;E	H,J;C$25863172,M;A	M,(I)(J);K$12,G,J;E	J,J;X(I)(J),J;R	J,a0
C	F,m+0(FP)
A	H,52a;K$4,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;A	52a,H;a0:C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)
a1:
O(P)

TEXT ·Fn32856(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),H;Q$1,H;w	a0;C$1,G;U	a2;a0:K$68,G,G;E	G,G;A(I)(G),G;AW$6,G,a1;C$1,G;U	a2;a1:y$128,G,G;AN$7,G,$25,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn32886(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$76,I,G;E	G,G;X(F)(G),G;AZ$0,G,a0;K$140,I,G;E	G,G;X(F)(G),G;AW$0,G,a1;a0:K$68,I,G;E	G,G;A(F)(G),I;AR$256,I,I;A	I,(F)(G);a1:
O(P)

TEXT ·Fn32890(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$68,I,I;E	I,I;A(F)(I),H;Aa$192,H;f	a0;K$4,G,G;E	G,G;X(F)(G),G;AN$5,H,$1,J;Q	J,G;w	a0;AR$256,H,G;A	G,(F)(I);a0:
O(P)

TEXT ·Fn32949(SB),$64-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+2376(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	·_consts+2376(SB),G;A	Y,(I)(G);a0:C	·_consts+2384(SB),G;A	Y,(I)(G);C$1,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn32954(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2392(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28248156,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32955(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28248156,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2400(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn32956(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2392(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28248156,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn32955(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28248156,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2408(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn32966(SB),$112-40
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
A l3+28(FP),J
A l4+32(FP),M
A l5+36(FP),T
Z(F),q;Q$64,M;AE	a2
C	F,m+0(FP)
C	I,l1+16(FP)
A	H,l2+24(FP)
A	J,l3+28(FP)
A	M,l4+32(FP)
A	T,l5+36(FP)
C F,8a;A G,16a;C I,24a;L ·gcasmFwdFn32967(SB);A 32a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;R	F,a1
A	l4+32(FP),W
K$1,W,M;C	F,G
C	l1+16(FP),I
A	l3+28(FP),J
A	l5+36(FP),T
C	H,F
A	l2+24(FP),H
C F,8a;A G,16a;C I,24a;S(H,J),32a;S(M,T),40a;L ·gcasmFwdFn33079(SB)
C	m+0(FP),W
A	40(W),W;R	W,a1;a0:
O(P)
a1:
O(P)
a2:C	32(F),F;E	T,G;C$27,I;A	I,(F)(G)
O(P)

TEXT ·Fn32969(SB),$112-40
D
C m+0(FP),F
A l0+8(FP),G
s l1+16(FP),F0
A l2+24(FP),I
A l3+28(FP),H
A l4+32(FP),J
A l5+36(FP),M
Z(F),q;Q$64,J;AE	a2
C	F,m+0(FP)
s	F0,l1+16(FP)
A	I,l2+24(FP)
A	H,l3+28(FP)
A	J,l4+32(FP)
A	M,l5+36(FP)
C F,8a;A G,16a;s F0,24a;L ·gcasmFwdFn32970(SB);A 32a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;R	F,a1
A	l4+32(FP),T
K$1,T,J;C	F,G
s	l1+16(FP),F0
A	l3+28(FP),H
A	l5+36(FP),M
C	I,F
A	l2+24(FP),I
C F,8a;A G,16a;s F0,24a;S(I,H),32a;S(J,M),40a;L ·gcasmFwdFn33080(SB)
C	m+0(FP),T
A	40(T),T;R	T,a1;a0:
O(P)
a1:
O(P)
a2:C	32(F),F;E	M,G;C$27,I;A	I,(F)(G)
O(P)

TEXT ·Fn33090(SB),$112-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),T;E	M,W;A(T)(W),d;Q$0,d;AY	a4;K$24,I,d;E	d,d;E(T)(d),d;C	d,j;l$6,j;AB	a0;Ay$3,d,$32,d;C$1099511693568,j;Ak	d,j,d;U	a1;a0:C	Y,d;a1:AZ$0,d,a2;C$1,G;A	G,(T)(W);U	a4;a2:
C	F,m+0(FP)
K$8,I,W;E	W,W;s(T)(W),F0;C F,8a;S(G,I),16a;s F0,24a;S(H,J),32a;A M,40a;L ·gcasmFwdFn33091(SB);A 48a,F
C	m+0(FP),T
A	40(T),T;N	T,a3
A F,r0+32(FP)
O(P)
a3:C	Y,F
A F,r0+32(FP)
O(P)
a4:C	H,F
A F,r0+32(FP)
O(P)

TEXT ·Fn33096(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H);AS$1,F,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33160(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25875200,J;A	J,(I)(H);K$52,G,H;E	H,H;A(I)(H),I;R	I,a0;C	H,64a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn34825(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	64a,H;A	Y,(I)(H)
A	l0+8(FP),G
a0:K$16,G,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a1
A	l0+8(FP),F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33170(SB),$48-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+2416(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn34825(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	·_consts+2416(SB),G;A	Y,(I)(G);a0:C	·_consts+2424(SB),G;A	Y,(I)(G);C$1,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn33176(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$20,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33183(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),I;Q$0,I;Ac	a0;C	Y,F;U	a3;a0:
C	F,m+0(FP)
C$152,G;C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a2;N	F,a1;C	Y,F;U	a3;a1:C	F,G;C$1114111,H;C	I,F;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn35403(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:
A F,r0+16(FP)
O(P)

TEXT ·Fn33193(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	I,H;A(J)(H),H;K$20,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),H;C	I,G;L(H)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3323(SB),$96-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	Y,G;C F,8a;A G,16a;L ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$28,H,H;E	H,H;A(I)(H),I;R	I,a2;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a1;a0:
O(P)
a1:
O(P)
a2:A	80(F),I;A	I,64a;V$16,I,G;A	G,68a;A	G,80(F);C F,8a;A G,16a;L ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;C	H,80a;A	68a,J;E	J,J;C(H)(J),J;C	J,72a;A	64a,J;V$8,J,M;E	M,M;C(H)(M),F;A	J,80(I);C$1000,G;CBZ G,gcasmdivs200;CMN$1,G;w gcasmdivs200;SDIV G,F,F;B gcasmdivd200;gcasmdivs200:STP(F,G),8a;L Hp400(SB);C 24a,F;gcasmdivd200:
A	l1+12(FP),I
K$8,I,H;E	H,H;C$5,J;C	80a,M;A	J,(M)(H);E	I,I;C	72a,H;C$1000,J;MADD	H,F,J,H;Az	H,F0;s	F0,(M)(I)
O(P)

TEXT ·Fn33277(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25879640,J;A	J,(I)(H);C F,8a;A G,16a;L ·gcasmFwdFn33276(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$196,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$128,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn32061(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn33298(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$184,G,J;E	J,J;Z	I,(H)(J);N	I,a2;K$164,G,I;E	I,I;A(H)(I),G;R	G,a2
C	F,m+0(FP)
C	I,64a;C F,8a;A G,16a;L ·gcasmFwdFn33366(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F;C	64a,G;A	Y,(F)(G);a2:
O(P)

TEXT ·Fn33330(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$72,G,H;E	H,H;A(I)(H),H;R	H,a0;K$4,H,H;E	H,H;A(I)(H),H;U	a1;a0:C	Y,H;a1:K$76,G,G;E	G,G;A(I)(G),G;R	G,a2;K$4,G,G;E	G,G;A(I)(G),G;K	H,G,H;a2:C	H,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33352(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	J,J;A(M)(J),J;Q$0,J;AY	a0
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
K$96,G,G;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),J
K$160,J,G
A	l2+16(FP),I
C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn33353(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$92,G,H;E	H,H;A(J)(H),G;E	G,H;A(J)(H),H;K$136,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3341(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967384,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3326(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn33413(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	Y,(H)(M);K$24,G,G;V$4,J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33958(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn33416(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,68a;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;A	Y,(H)(M);K$24,G,G;V$4,J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33838(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn3342(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967380,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3326(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3345(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967368,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3346(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3347(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967376,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3346(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3349(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967360,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3346(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3351(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967352,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3346(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn33535(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,J;A(H)(J),M;Q$0,M;Ac	a0;C$5,F;U	ah;a0:E	G,M;X(H)(M),M;V$48,M,T;K$1,G,W;Q$54,T;AY	a5;Q$1,T;AY	a2;Q$48,M;f	a1;E	W,G;X(H)(G),G;N	G,ae;C$6,F;U	ag;a1:Q$49,M;f	ae;E	W,G;X(H)(G),G;N	G,ae;C$7,F;U	ag;a2:Q$61,M;f	a4;E	W,I;X(H)(I),I;Q$48,I;f	a3;K$2,G,G;E	G,G;X(H)(G),G;N	G,ae;C$6,F;U	ag;a3:Q$49,I;f	ae;K$2,G,G;E	G,G;X(H)(G),G;N	G,ae;C$7,F;U	ag;a4:Q$102,M;f	ae;E	W,I;X(H)(I),I;Q$101,I;f	ae;K$2,G,I;E	I,I;X(H)(I),I;Q$119,I;f	ae;K$3,G,G;E	G,G;X(H)(G),G;N	G,ae;C$3,F;U	ag;a5:
C	F,m+0(FP)
C	J,64a;Q$63,T;AY	ac;Q$109,M;w	aa;Q$111,M;f	ae
A	G,l0+8(FP)
A	W,60a;C	W,G;C$8666875,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),H
C	32(H),H;N	F,a6;C	64a,J;C$5,F;U	ag;a6:A	60a,G;E	G,G;X(H)(G),G;Q$110,G;w	a7;C	64a,J;U	ae;a7:
A	l0+8(FP),G
K$2,G,I;E	I,I;X(H)(I),I;Q$101,I;w	a8;C	64a,J;U	ae;a8:K$3,G,G;E	G,G;X(H)(G),G;R	G,a9;C	64a,J;U	ae;a9:C	64a,J;C$1,F;U	ag;aa:C	W,G;C$8406301,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),H
C	32(H),H;R	F,ab;C	64a,J;U	ae;ab:C	64a,J;C$4,F;U	ag;ac:Q$116,M;f	ad;E	W,I;X(H)(I),I;Q$119,I;f	ae;K$2,G,I;E	I,I;X(H)(I),I;Q$111,I;f	ae;K$3,G,G;E	G,G;X(H)(G),G;N	G,ae;C$2,F;U	ag;ad:Q$122,M;f	ae;C	W,G;C$8698945,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),H
C	32(H),H;R	F,af;C	64a,J;ae:C$-1,F;U	ag;af:C	64a,J;C	Y,F;ag:AW$31,F,ah;C$1,G;A	G,(H)(J);C$5,F;ah:
A F,r0+16(FP)
O(P)

TEXT ·Fn33536(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),H;Q$0,H;Ac	a0;C$5,F;U	a1;a0:
C	F,m+0(FP)
C	I,64a;C F,8a;A G,16a;L ·gcasmFwdFn33534(SB);A 24a,F;AW$31,F,a1
C	m+0(FP),G
C	32(G),G;C	64a,I;C$1,H;A	H,(G)(I);C$5,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn33558(SB),$64-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2432(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28248492,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn33559(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28248492,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:s	Y,F0
s F0,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2440(SB),F;s(I)(F),F0
s F0,r0+16(FP)
O(P)

TEXT ·Fn33560(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2432(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28248492,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn33559(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28248492,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2448(SB),G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn33646(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25886168,J;A	J,(I)(H);C$28249012,G;C F,8a;A G,16a;L ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(F),I
A	l0+8(FP),H
K$4,H,H;E	H,H;A(I)(H),H;K$4,H,H;E	H,H;A(I)(H),J;V$1,J,J;A	J,(I)(H);C	·_consts+2456(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37808(SB)
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn33650(SB),$48-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+2464(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn35245(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	·_consts+2464(SB),G;A	Y,(I)(G);a0:C	·_consts+2472(SB),G;Z	Y,(I)(G);C$1,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn33655(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$8,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H);AS$1,F,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33657(SB),$48-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+2480(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn35245(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	·_consts+2480(SB),G;A	Y,(I)(G);a0:C	·_consts+2488(SB),G;Z	Y,(I)(G);C$1,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn33660(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q	G,I;w	a3
C	F,m+0(FP)
A	G,l0+8(FP)
C	I,G;C$25886384,I;C$25886424,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn15043(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;N	T,a2;R	F,a0;C	32(M),G
A	l0+8(FP),I
K$4,I,I;E	I,I;A(G)(I),I;K$4,F,H;E	H,H;A(G)(H),G;Q	I,G;AA	EQ,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33684(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,G,J;E	J,J;C	Y,(H)(J);K$4,G,J;E	J,J;C$1,M;Z	M,(H)(J);K$16,G,J;E	J,J;C	Y,(H)(J);K$28,G,J;E	J,J;A	I,(H)(J);K$24,G,I;E	I,I;Z	M,(H)(I);E	G,I;C$25886556,J;A	J,(H)(I);C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33702(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$25886724,I;Q	I,G;w	a1;R	G,a1
C	F,m+0(FP)
C	32(F),I;K$29,G,H;E	H,H;X(I)(H),H;R	H,a0
A	G,l0+8(FP)
E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn33747(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H);AS$1,F,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33751(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),H;E	G,J;C	J,64a;C$25887556,M;A	M,(H)(J);K$4,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:C	32(H),G
A	l0+8(FP),F
K$72,F,I;E	I,I
A	l3+20(FP),H
A	H,(G)(I);K$68,F,I;E	I,I
A	l2+16(FP),H
A	H,(G)(I);C	64a,I;C$25887608,H;A	H,(G)(I)
A F,r0+24(FP)
O(P)

TEXT ·Fn33793(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	Y,G;C F,8a;A G,16a;L ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+2496(SB),H;C$21916,J;A	J,(I)(H)
A	l0+8(FP),H
Q$38,H;AC	a0;C	·_consts+2504(SB),J;K	H<<2,J,H;E	H,H
A	l1+12(FP),J
A	J,(I)(H);a0:C	·_consts+2512(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37808(SB)
O(P)
a1:
O(P)

TEXT ·Fn33796(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,F;U	a2;a0:C	32(F),H;E	I,J;A(H)(J),J;Q$0,J;Ac	a1;C	Y,F;U	a2;a1:E	G,J;A(H)(J),J;K$120,J,J;E	J,J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a5;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a4
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),H;N	H,a3;a2:
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)
a4:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a5:L	Tbnd(SB);v$0

TEXT ·Fn33798(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C$-1,F;U	a2;a0:C	32(F),J;E	H,M;A(J)(M),M;Q$0,M;Ac	a1;C$-1,F;U	a2;a1:E	G,M;A(J)(M),M;K$96,M,M;E	M,M;A(J)(M),J;n	56(F),(M,T);l	T,J;AB	a5;K	J<<4,M,J;n(J),(J,r);C	Ty10(SB),M;l	M,J;f	a4
C	F,m+0(FP)
C(r),J;L(J)
C	m+0(FP),J
A	40(J),J;N	J,a3;a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)
a4:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a5:L	Tbnd(SB);v$0

TEXT ·Fn33816(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$48,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33821(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a1;C	32(F),G;E	H,I;A(G)(I),H;Q$0,H;Ac	a0;C	Y,F;U	a2;a0:C$1,H;A	H,(G)(I);C	Y,F
A F,r0+24(FP)
O(P)
a1:
C	F,m+0(FP)
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn32066(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a3;a2:
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn33824(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$376,G,H;E	H,H;A(J)(H),G;K$24,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;C$1,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn33829(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),H;U	a1;a0:C	32(I),J;V$1,H,M;C	I,F
A	l0+8(FP),G
C	J,H;C	M,I;a1:A	I,68a;K$376,G,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn35276(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;AZ$31,F,a2;A	68a,H;Q$1,H;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33830(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),H;U	a1;a0:C	32(I),J;V$1,H,M;C	I,F
A	l0+8(FP),G
C	J,H;C	M,I;a1:A	I,68a;K$376,G,I;E	I,I;A(H)(I),G;C F,8a;A G,16a;L ·gcasmFwdFn35277(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;AZ$31,F,a2;A	68a,H;Q$1,H;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33840(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33838(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33841(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33839(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33897(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$24,G,H;E	H,H;A(I)(H),H;K$20,G,J;E	J,J;A(I)(J),J;K$16,G,M;E	M,M;A(I)(M),M;K$12,G,T;E	T,T;A(I)(T),T;K$8,G,W;E	W,W;A(I)(W),W;E	G,d;A(I)(d),d;K$4,G,G;E	G,G;A(I)(G),G;AR	G,d,G;AR	W,G,G;AR	T,G,G;AR	G,M,G;AR	G,J,G;AR	G,H,G;Q$0,G;AA	EQ,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33916(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),J;Q$0,J;AY	a2;R	G,a0;K$4,G,J;E	J,J;A(H)(J),J;C$657779934,M;Q	M,J;w	a3;C$3,F;U	a1;a0:C$1,F;a1:A	F,(H)(I);a2:C	Y,G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33919(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),J;V$4,J,J;E	J,J;A(H)(J),J;K$4,J,J;E	J,J;A(H)(J),J;E	I,M;A(H)(M),M;V$4,M,M;E	M,M;A(H)(M),M;K$4,M,M;E	M,M;A(H)(M),M;Q	J,M;f	a5;K$16,G,J;E	J,J;A(H)(J),J;K$16,I,M;E	M,M;A(H)(M),M;Q	J,M;f	a4;K$360,G,M;E	M,M;A(H)(M),M;K$360,I,T;E	T,T;A(H)(T),T;Q	M,T;f	a3;K$368,G,M;E	M,M;A(H)(M),M;K$368,I,T;E	T,T;A(H)(T),T;Q	M,T;f	a2;K$372,G,M;E	M,M;X(H)(M),M;K$372,I,T;E	T,T;X(H)(T),T;Q	M,T;f	a1;Q$0,J;Ac	a0;K$24,I,M;E	M,M;K$24,G,T;E	T,T;A(H)(M),M;A(H)(T),T;V$1,J,J;U	aa;a0:C$1,F;U	a6;a1:C	Y,F;U	a6;a2:C	Y,F;U	a6;a3:C	Y,F;U	a6;a4:C	Y,F;U	a6;a5:C	Y,F;a6:R	F,a7;K$380,G,J;E	J,J;A(H)(J),J;K$376,G,G;E	G,G;A(H)(G),G;K$380,I,M;E	M,M;A(H)(M),M;K$376,I,I;E	I,I;A(H)(I),I;V	G,J,G;V	I,M,I;Q	G,I;AA	EQ,G;U	a8;a7:C	Y,G;a8:C	G,F
A F,r0+16(FP)
O(P)
a9:K$8,T,T;K$8,M,M;V$1,J,J;aa:E	T,W;C(H)(W),W;E	M,d;C(H)(d),d;l	W,d;AA	EQ,W;f	ab;N	J,a9;C	W,F;U	a6;ab:C	W,F;U	a6

TEXT ·Fn3392(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+360(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3393(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn33924(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$384,G,H;E	H,H;A(I)(H),J;N	J,a0;K$380,G,G;E	G,G;A(I)(G),M;V$2,M,M;A	M,(I)(H);A	M,(I)(G);a0:Q$0,J;AA	EQ,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33936(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$384,G,H;E	H,H;A(I)(H),J;N	J,a0;K$380,G,M;E	M,M;A(I)(M),T;V$2,T,T;K$400,G,G;E	G,G;A	T,(I)(G);A	T,(I)(M);A	T,(I)(H);a0:Q$0,J;AA	EQ,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33939(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33937(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33940(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33938(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33944(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$384,G,H;E	H,H;A(I)(H),J;AW$31,J,a0;K$380,G,G;E	G,G;A(I)(G),M;V$1,M,M;A	M,(I)(H);A	M,(I)(G);a0:Q$0,J;AA	LT,F
A F,r0+16(FP)
O(P)

TEXT ·Fn33960(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33958(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33961(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Q$0,I;Ac	a2
C	F,m+0(FP)
A	G,l0+8(FP)
A	H,l2+16(FP)
U	a1;a0:V$1,J,I;C	H,F
A	l0+8(FP),G
A	l2+16(FP),H
a1:A	I,68a;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn33959(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;AZ$31,F,a2;A	68a,J;Q$1,J;AY	a0;a2:
O(P)
a3:
O(P)

TEXT ·Fn33968(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
R	G,a0
C	F,m+0(FP)
A	G,l0+8(FP)
K$132,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),I
K$68,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn34002(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25890396,J;A	J,(I)(H);V$4,G,H;A	H,68a;E	H,H;C$25890348,J;A	J,(I)(H);K$4,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn34013(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;C$25890616,J;A	J,(I)(H);K$4,G,H;E	H,H;C$25890584,J;A	J,(I)(H);E	G,H;C$25890520,J;A	J,(I)(H);K$12,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn34014(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;C$25890616,J;A	J,(I)(H);E	G,H;C$25890584,J;A	J,(I)(H);V$4,G,H;A	H,68a;E	H,H;C$25890520,J;A	J,(I)(H);K$8,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34016(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;C$25890616,J;A	J,(I)(H);K$4,G,H;E	H,H;C$25890584,J;A	J,(I)(H);E	G,H;C$25890520,J;A	J,(I)(H);K$12,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn34076(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25891384,J;A	J,(I)(H);K$80,G,H;E	H,H;X(I)(H),H;R	H,a0;K$76,G,H;E	H,H;A(I)(H),I;R	I,a0
A	G,l0+8(FP)
C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn33994(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn34167(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn34083(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$132,G,J;E	J,J;A(H)(J),J;R	J,a0;E	J,M;A(H)(M),M;K$4,M,M;E	M,M;A(H)(M),H;n	56(F),(M,T);l	T,H;AB	a4;K	H<<4,M,H;n(H),(H,r);C	Ty4(SB),M;l	M,H;f	a3;C(r),I;C	J,G;L(I)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:K$68,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)
a3:C	H,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn3413(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+368(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3414(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn34159(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$80,G;C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;R	F,a2;A	F,68a;C	F,G;C	I,F
A	l0+8(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn34168(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(H),G;E	F,I;C$25894088,H;A	H,(G)(I)
A	l0+8(FP),I
K$76,I,I;E	I,I;A(G)(I),I;K$76,F,H;E	H,H;A	I,(G)(H);A	68a,F;a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn34163(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25894216,J;A	J,(I)(H);K$76,G,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$80,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn34167(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn34174(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),T;A	80(F),W;A	W,80a;V$64,W,d;A	d,80(F);V$60,W,j;E	j,j;C$2,c;AQ	c,(T)(j);E	d,c;C$26254004,k;A	k,(T)(c);C$65535,c;Q	c,J;AC	a0;C$6,c;C$34,k;U	a1;a0:C$1114111,c;Q	c,J;AC	a2;AN$10,J,$22,c;C$10304,k;V	k,c,c;V$58,W,k;E	k,k;AQ	c,(T)(k);y$1023,J,c;C$-9216,k;AR	k,c,J;C$8,c;C$66,k;a1:K	W,c,c;V$64,c,c;E	c,c;AQ	J,(T)(c);AQ	k,(T)(j);a2:
C	F,m+0(FP)
A	d,84a;C	d,J;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn34173(SB)
C	m+0(FP),F
A	40(F),T;N	T,a3;A	84a,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a4;a3:
O(P)
a4:A	80a,F;A	F,80(I)
O(P)

TEXT ·Fn34188(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	Y,(M)(W);V$4,T,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn33971(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn34201(SB),$64-12
D
C m+0(FP),F
C	32(F),I;C	·_consts+2520(SB),H;A(I)(H),H;Q$2,H;w	a3
C	F,m+0(FP)
C$28249700,G;C F,8a;A G,16a;L ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C	32(I),I;U	a3;a0:C	I,F;C F,8a;L ·gcasmFwdFn34202(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28249700,G;C F,8a;A G,16a;L ·Fn35371(SB)
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:C	Y,F
A F,r0+8(FP)
O(P)
a2:C	32(I),I;a3:C	·_consts+2528(SB),G;A(I)(G),F
A F,r0+8(FP)
O(P)

TEXT ·Fn34215(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25894868,J;A	J,(I)(H);K$76,G,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$40,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$4,I,G;C F,8a;A G,16a;L ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
O(P)

TEXT ·Fn34217(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),G;E	J,J;A(G)(J),M;Q$0,M;AY	a2;Q$0,H;AY	a0;C$15,I;A	I,(G)(J);U	a1;a0:E	I,I;A	Y,(G)(I);a1:C$1,F;U	a3;a2:C	Y,F;a3:
A F,r0+24(FP)
O(P)

TEXT ·Fn34224(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,W;E	W,W;A	Y,(M)(W);K$4,G,W;E	W,W;A(M)(W),G;V$4,T,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn34270(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn34226(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$12,G,M;E	M,M;C	Y,(J)(M);K$4,G,M;E	M,M;A	I,(J)(M);K$20,G,I;E	I,I;Z	Y,(J)(I);E	G,I;C$25895356,M;A	M,(J)(I);K$8,G,I;E	I,I;Q$0,H;t	GT,H,Y,H;A	H,(J)(I);C	G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn34241(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$8,G,M;E	M,M;A(J)(M),M;E	M,M;A(J)(M),M;K$12,G,G;E	G,G;A(J)(G),G;K	I<<3,G,G;E	G,G;A(J)(G),G;C	G,I;AS	I->31,G,G;V	I->31,G,G;K	M,G,G;K	G,H,G;K$1,G,G;E	G,G;X(J)(G),F
A F,r0+24(FP)
O(P)

TEXT ·Fn34247(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q	G,I;w	a7;C	32(F),H;E	G,J;A(H)(J),J;V$4,J,J;E	J,J;A(H)(J),J;K$4,J,J;E	J,J;A(H)(J),J;E	I,M;A(H)(M),M;V$4,M,M;E	M,M;A(H)(M),M;K$4,M,M;E	M,M;A(H)(M),M;Q	J,M;w	a0;C	Y,J;U	a5;a0:K$4,G,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a1;C	Y,J;U	a5;a1:K$12,G,J;E	J,J;X(H)(J),J;K$12,I,M;E	M,M;X(H)(M),M;Q	J,M;w	a2;C	Y,J;U	a5;a2:R	J,a3;K$16,G,J;E	J,J;A(H)(J),J;K$16,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a3;C	Y,J;U	a5;a3:K$20,G,J;E	J,J;A(H)(J),J;K$20,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a4;C	Y,J;U	a5;a4:K$24,G,J;E	J,J;A(H)(J),J;K$24,I,M;E	M,M;A(H)(M),M;Q	J,M;AA	EQ,J;a5:R	J,a6;K$28,G,J;E	J,J;K$28,I,I;E	I,I;K$20,G,G;E	G,G;A(H)(J),J;A(H)(I),I;A(H)(G),G;N	G,aa;C	Y,F;U	a8;a6:C	Y,F
A F,r0+16(FP)
O(P)
a7:C$1,F
A F,r0+16(FP)
O(P)
a8:Q$0,F;AA	EQ,F
A F,r0+16(FP)
O(P)
a9:V$1,G,G;K$1,J,J;K$1,I,I;aa:E	J,M;X(H)(M),M;E	I,T;X(H)(T),T;Q	M,T;f	ab;Q$1,G;f	a9;C	Y,F;U	a8;ab:V	T,M,F;U	a8

TEXT ·Fn34272(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$52,G,J;E	J,J;A(H)(J),M;Q$0,I;t	GT,I,Y,I;Q	M,I;AE	a0;A	I,(H)(J);E	G,J;A(H)(J),J;K	I,J,I;E	I,I;Z	Y,(H)(I);a0:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34289(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;K$1,F,G;A	G,84a
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;R	F,a0;A	76a,J;AJ$1,J;w	a0;A	F,80a;C	F,G;A	84a,H;C	I,F
A	l0+8(FP),I
C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	80a,F;a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34306(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$116,G,H;E	H,H;A(J)(H),G;E	G,H;A(J)(H),H;K$40,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn3431(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$112,G,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34312(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$116,G,H;E	H,H;A(J)(H),G;E	G,H;A(J)(H),H;K$44,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34320(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$116,G,H;E	H,H;A(J)(H),G;E	G,H;A(J)(H),H;K$20,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34325(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$116,G,H;E	H,H;A(J)(H),G;E	G,H;A(J)(H),H;K$56,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34359(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	J,J;A(M)(J),T;Q$0,T;AY	a1;R	H,a0;Q$1,H;w	a2;C$1,G;A	G,(M)(J);U	a1;a0:C	I,F
A F,r0+24(FP)
O(P)
a1:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),G
A	40(G),G;N	G,a3;C	F,G;a2:C	G,F
A F,r0+24(FP)
O(P)
a3:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn34395(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;X(I)(H),H;Q$2,H;f	a1;K$24,G,H;E	H,H;A(I)(H),H;R	H,a1
C	F,m+0(FP)
A	H,52a;K$8,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;A	52a,H;K$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;A	52a,G;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn34423(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),I;R	I,a2;Q$1,I;w	a1;Q$2,I;w	a0;L Hp35(SB);U	a4;a0:K$23,G,F
A F,r0+16(FP)
O(P)
a1:K$14,G,G;U	a3;a2:C$9844351,G;a3:C	G,F
A F,r0+16(FP)
O(P)
a4:U	a4

TEXT ·Fn34424(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),I;R	I,a2;Q$1,I;w	a1;Q$2,I;w	a0;L Hp35(SB);U	a4;a0:K$5,G,F
A F,r0+16(FP)
O(P)
a1:K$5,G,G;U	a3;a2:C$9844351,G;a3:C	G,F
A F,r0+16(FP)
O(P)
a4:U	a4

TEXT ·Fn34425(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),I;R	I,a2;Q$1,I;w	a1;Q$2,I;w	a0;L Hp35(SB);U	a4;a0:K$17,G,F
A F,r0+16(FP)
O(P)
a1:K$9,G,G;U	a3;a2:C$9844351,G;a3:C	G,F
A F,r0+16(FP)
O(P)
a4:U	a4

TEXT ·Fn34475(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$92,G,I;E	I,I;A	Y,(F)(I);K$80,G,I;E	I,I;A	Y,(F)(I);K$95,G,I;E	I,I;A	Y,(F)(I);K$12,G,G;E	G,G;AL(F)(G),I;y$1,I,H;y$30,I,I;Q$0,H;C$2,H;t	NE,H,I,I;AQ	I,(F)(G)
O(P)

TEXT ·Fn3451(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967356,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3449(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3452(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);E	T,W;C$4294967360,d;C	d,(J)(W);V$8,M,M;E	M,M;C	d,(J)(M);C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3449(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn34538(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;E	J,J;A(M)(J),T;Q$0,T;AY	a2;Q	I,H;f	a0;C$1,G;A	G,(M)(J);U	a2;a0:
C	F,m+0(FP)
A	H,l2+16(FP)
C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn35527(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;N	H,a1
A	l2+16(FP),F
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C	H,F
A F,r0+24(FP)
O(P)

TEXT ·Fn3456(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C	Y,G;C F,8a;A G,16a;L ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),G
A	l0+8(FP),I
K$28,I,H;E	H,H;A(G)(H),H;R	H,a2;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a1;a0:
O(P)
a1:
O(P)
a2:K$16,I,F;E	F,F;A(G)(F),F;V$36,F,F;E	F,F;A(G)(F),F
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;C	F,(G)(I)
O(P)

TEXT ·Fn34640(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25985324,J;A	J,(I)(H);K$4,G,H;E	H,H;A(I)(H),J;R	J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,64a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I
A	l0+8(FP),G
C	64a,H;a0:A	Y,(I)(H);C	G,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34641(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25985324,J;A	J,(I)(H);K$4,G,H;E	H,H;A(I)(H),J;R	J,a0
A	G,l0+8(FP)
C	H,64a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),G
C	64a,H;a0:A	Y,(I)(H);C F,8a;A G,16a;L ·gcasmFwdFn33742(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)

TEXT ·Fn34744(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$16,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34767(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	I,a0;C	Y,F;U	a5;a0:C	32(F),J;E	H,H;A(J)(H),H;Q$0,H;Ac	a1;C	Y,F;U	a5;a1:
C	F,m+0(FP)
A	I,l1+12(FP)
C$68,G;C F,8a;A G,16a;L ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a3;N	F,a2;C	Y,F;U	a5;a2:A	F,68a;C	F,G;C	I,F
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn34740(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a4;a3:C	Y,F
A F,r0+24(FP)
O(P)
a4:A	68a,F;a5:
A F,r0+24(FP)
O(P)

TEXT ·Fn3477(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$112,G,J;E	J,J;A(H)(J),G;K$40,G,J;E	J,J;A(H)(J),J;K$28,G,M;E	M,M;A(H)(M),M;Q	J,M;AE	a1;K$52,G,J;E	J,J;A(H)(J),J;K$40,J,J;E	J,J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty13(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:K$32,G,G;E	G,G;C(H)(G),G;E	J,I;K	I,G,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn34770(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	I,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;C	G,J;C	I,G;C	J,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34772(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;C$25987840,J;A	J,(I)(H);K$200,G,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$136,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),I
K$72,I,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn34741(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn34806(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	I,I;A(H)(I),J;Q$0,J;AY	a1;K$108,G,J;E	J,J;A(H)(J),J;K$72,J,J;E	J,J;A(H)(J),J;K$112,G,M;E	M,M;A(H)(M),M;Q	J,M;f	a0;K$120,G,G;E	G,G;A(H)(G),G;U	a2;a0:C$25,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34881(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;K$4,G,M;E	M,M;A(J)(M),M;n	56(F),(T,W);A(J)(H),G;l	W,M;AB	a3;K	M<<4,T,H;n(H),(H,r);C	Ty3(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H);C$1,F
A F,r0+24(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34897(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$52,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34900(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$60,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34901(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$68,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn34956(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q	G,I;w	a7;C	32(F),H;E	G,J;A(H)(J),J;V$4,J,J;E	J,J;A(H)(J),J;K$4,J,J;E	J,J;A(H)(J),J;E	I,M;A(H)(M),M;V$4,M,M;E	M,M;A(H)(M),M;K$4,M,M;E	M,M;A(H)(M),M;Q	J,M;w	a0;C	Y,J;U	a5;a0:K$4,G,J;E	J,J;A(H)(J),J;K$4,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a1;C	Y,J;U	a5;a1:K$12,G,J;E	J,J;X(H)(J),J;K$12,I,M;E	M,M;X(H)(M),M;Q	J,M;w	a2;C	Y,J;U	a5;a2:R	J,a3;K$16,G,J;E	J,J;A(H)(J),J;K$16,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a3;C	Y,J;U	a5;a3:K$20,G,J;E	J,J;A(H)(J),J;K$20,I,M;E	M,M;A(H)(M),M;Q	J,M;w	a4;C	Y,J;U	a5;a4:K$24,G,J;E	J,J;A(H)(J),J;K$24,I,M;E	M,M;A(H)(M),M;Q	J,M;AA	EQ,J;a5:R	J,a6;K$28,G,J;E	J,J;K$28,I,I;E	I,I;K$20,G,G;E	G,G;A(H)(G),G;A(H)(J),J;A(H)(I),I;Q$0,G;Ac	a8;C	J,F;U	ab;a6:C	Y,F
A F,r0+16(FP)
O(P)
a7:C$1,F
A F,r0+16(FP)
O(P)
a8:C	Y,F;a9:Q$0,F;AA	EQ,F
A F,r0+16(FP)
O(P)
aa:K$2,I,I;ab:E	J,M;AL(H)(M),M;E	I,T;AL(H)(T),T;V	T,M,M;N	M,ac;K$2,J,J;K	G<<1,F,M;Q	J,M;AC	aa;U	a8;ac:C	M,F;U	a9

TEXT ·Fn34977(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$12,G,H;E	H,H;A(I)(H),H;K$8,G,J;E	J,J;A	H,(I)(J);K$16,G,J;E	J,J;A(I)(J),J;Q	H,J;Ac	a0;K$20,G,G;E	G,G;A(I)(G),G;K	H<<1,G,G;E	G,G;AL(I)(G),G;U	a1;a0:C$65535,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn34997(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),F;K$8,G,J;E	J,J;C	Y,(F)(J);E	I,I;A(F)(I),I;K$20,G,J;E	J,J;A	I,(F)(J);K$16,G,J;E	J,J;K$4,G,G;E	G,G;Q$0,H;t	GT,H,Y,H;Q$0,I;t	NE,H,Y,I;A	I,(F)(J);A	I,(F)(G)
O(P)

TEXT ·Fn34998(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,64a;V$64,M,M;A	M,80(F);K$20,G,T;E	T,T;A(J)(T),I;K$4,G,T;E	T,T;A(J)(T),H;C	M,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn35508(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a0;A	F,68a
A	l1+12(FP),G
C	F,I;C	J,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn35529(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:A	64a,F;A	F,80(I)
O(P)

TEXT ·Fn35032(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$17,G,H;E	H,H;X(I)(H),I;R	I,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C$28251048,G;C F,8a;A G,16a;L ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
K$4,H,H;E	H,H;A(I)(H),J;K$1,J,J;A	J,(I)(H);C	·_consts+2536(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37808(SB);a0:
O(P)
a1:
O(P)

TEXT ·Fn35038(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
C	32(F),F;E	M,M;A(F)(M),T;Q$0,T;AY	a2;K$4,G,T;E	T,T;K$16,G,W;K$20,G,d;E	d,d;E	W,W;A(F)(T),T;A(F)(d),d;A(F)(W),j;AJ$24,G;w	a0;K$24,G,G;E	G,G;A(F)(G),c;N	c,a1;a0:Q$0,H;Ac	a4;Q	d,j;AB	a4;U	af;a1:Q$0,H;Ac	a3;Q	d,j;AM	ac;U	a3;a2:
O(P)
a3:A	c,(F)(G);a4:A	j,(F)(W);Q$0,H;Ac	a2;R	T,a5;K$63,T,G;E	G,G;Z	H,(F)(G);K$76,T,G;y$7,H,J;N	J,a7;C	H,J;U	a8;a5:C$15,G;A	G,(F)(M);U	a2;a6:V$1,J,J;a7:E	I,T;X(F)(T),T;E	G,W;Z	T,(F)(W);K$1,G,G;K$1,I,I;Q$1,J;f	a6;y$-8,H,J;C	J,T;C	H,J;C	T,H;a8:Q$8,J;AM	a5;K$8,H,H;U	aa;a9:K$8,I,I;K$8,G,G;aa:E	I,J;X(F)(J),J;E	G,T;Z	J,(F)(T);K$1,I,J;E	J,J;X(F)(J),J;K$1,G,T;E	T,T;Z	J,(F)(T);K$2,I,J;E	J,J;X(F)(J),J;K$2,G,T;E	T,T;Z	J,(F)(T);K$3,I,J;E	J,J;X(F)(J),J;K$3,G,T;E	T,T;Z	J,(F)(T);K$4,I,J;E	J,J;X(F)(J),J;K$4,G,T;E	T,T;Z	J,(F)(T);K$5,I,J;E	J,J;X(F)(J),J;K$5,G,T;E	T,T;Z	J,(F)(T);K$6,I,J;E	J,J;X(F)(J),J;K$6,G,T;E	T,T;Z	J,(F)(T);K$7,I,J;E	J,J;X(F)(J),J;K$7,G,T;E	T,T;Z	J,(F)(T);V$8,H,H;Q$8,H;AY	a9;U	a5;ab:C	k,H;ac:E	I,k;X(F)(k),k;E	j,g;Z	k,(F)(g);E	c,k;A	J,(F)(k);V$1,H,k;K$4,c,c;K$1,j,j;K$1,I,I;Q$2,H;AM	ad;Q	j,d;AC	ab;C	k,H;U	a3;ad:C	k,H;U	a3;ae:C	J,j;C	G,H;af:E	I,G;X(F)(G),G;E	j,J;Z	G,(F)(J);V$1,H,G;K$1,j,J;K$1,I,I;Q$2,H;AM	ag;Q	J,d;AC	ae;C	G,H;C	J,j;U	a4;ag:C	G,H;C	J,j;U	a4

TEXT ·Fn35134(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),J;R	J,a3
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,48a;E	J,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn35002(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$34,H,H;E	H,H;X(I)(H),H;N	H,a2;C	48a,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn34280(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),I;a2:C	48a,F;A	Y,(I)(F);a3:
O(P)

TEXT ·Fn35151(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),M;K$12,G,G;E	G,G;A(H)(G),G;Q	M,G;Ag	a0;K$1,M,G;A	G,(H)(J);E	M,G;X(H)(G),F
A F,r0+16(FP)
O(P)
a0:E	I,G;C$8,I;A	I,(H)(G);C$65535,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35152(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	I,J;K$8,I,T;E	T,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),G;l	d,T;AB	a3;K	T<<4,W,J;n(J),(J,r);C	Ty9(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	Y,I;C$255,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn35156(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);E	I,J;K$8,I,T;E	T,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),G;l	d,T;AB	a3;K	T<<4,W,J;n(J),(J,r);C	Ty9(SB),M;l	M,J;f	a2
C	F,m+0(FP)
C(r),J;C	Y,I;C$127,H;L(J)
C	m+0(FP),J
A	40(J),M;R	M,a1
O(P)
a1:A	80(J),F;K$32,F,F;A	F,80(J)
O(P)
a2:C	J,F;C	M,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn35173(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$24,G,H;E	H,H;K$28,G,G;E	G,G;X(I)(G),G;A(I)(H),H;AW$4,G,a0;K$216,H,G;E	G,G;A(I)(G),G;N	G,a1;a0:K$12,H,H;E	H,H;A(I)(H),I;K$4,I,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35294(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;E	G,M;A(J)(M),M;A	M,68a;K$4,G,T;E	T,T;A(J)(T),H;C	M,G;C$64,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37982(SB);A 32a,F;A	68a,J;V	J,F,M;Q$0,F;C$-1,T;t	NE,M,T,M;K	J,M,J;AJ$1,M;t	NE,J,Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35366(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty8(SB),G;l	G,H;f	a2
C	F,m+0(FP)
C(r),G;L(G)
C	m+0(FP),G
A	40(G),I;R	I,a1
O(P)
a1:A	80(G),F;K$32,F,F;A	F,80(G)
O(P)
a2:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn35371(SB),$96-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2544(SB),H;A(I)(H),G;A	G,64a;C F,8a;A G,16a;L ·gcasmFwdFn35364(SB)
C	m+0(FP),F
A	40(F),I;N	I,a9;C	32(F),H
A	l0+8(FP),J
E	J,J;C$2,I;A	I,(H)(J);A	64a,J;E	J,M;A(H)(M),M;Aa$15,M;f	a0;C	Y,T;C	Y,G;U	a5;a0:C	·_consts+2552(SB),T;A(H)(T),T;C$28255056,W;Q	W,T;w	a1;A	M,52a;C F,8a;L ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),H;C$2,I;A	64a,J;A	52a,M;a1:C	·_consts+2560(SB),T;A(H)(T),T;K$4,J,W;E	W,W;A(H)(W),W;y$1073741823,W,d;Q	d,T;f	a7;y$3,M,T;Q$1,T;f	a2;K$20,J,T;E	T,T;A(H)(T),d;N	d,a6;a2:AW$7,M,a3;C	·_consts+2576(SB),T;K$16,J,d;A	d,(H)(T);a3:K	W,W,T;y	M<<29,T,T;As$31,T,$1,T;K$12,J,W;E	W,W;A(H)(W),W;K$16,J,d;E	d,d;A(H)(d),d;E	W,j;A	d,(H)(j);y$2147483647,T,T;C$28255128,j;Q	j,d;f	a4;Aa$15,M;C$28255056,G;U	a5;a4:V$4,d,d;E	d,d;A	W,(H)(d);Aa$15,M;C$28255056,G;a5:K$4,J,J;E	J,J;A	T,(H)(J);w	a7;AW$7,M,a7;K$80,G,J;E	J,J;A	Y,(H)(J);U	a7;a6:V$1,d,J;A	J,(H)(T);a7:C	·_consts+2568(SB),J;A(H)(J),J;E	J,M;A(H)(M),M;N	M,a8;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);K$32,J,T;E	T,T;V$4,M,W;E	W,W;C	W,80a;K$32,J,G;A(H)(T),d;Q$0,d;C$1,j;t	NE,d,j,c;A	c,(H)(T);A	Y,(H)(W);R	d,ad;A	J,60a;A	G,56a;E	G,T;C	T,72a;A(H)(T),d;Q$1,d;t	EQ,I,d,d;A	d,(H)(T);U	ac;a8:K$12,J,F;E	F,F;A(H)(F),F;R	F,aa;K$8,J,F;E	F,F;A(H)(F),G;K$1,G,G;A	G,(H)(F);U	aa;a9:
O(P)
aa:
O(P)
ab:A	56a,G;ac:C F,8a;S(G,I),16a;L ·gcasmFwdFn37801(SB)
C	m+0(FP),F
C	32(F),H;C	72a,J;A(H)(J),M;Q$0,M;C$2,I;t	NE,M,I,T;A	T,(H)(J);N	M,ab;A	56a,G;A	60a,J;A	68a,M;C	80a,W;C$1,j;ad:K$20,J,T;E	T,T;A(H)(T),d;R	d,ae;C	Y,I;C$-1,c;U	an;ae:C	Y,I;C	Y,j;af:R	j,ah;K$4,d,J;E	J,J;A(H)(J),j;R	j,ag;E	j,j;A	Y,(H)(j);ag:A	Y,(H)(J);U	ai;ah:K$4,J,J;E	J,J;A	Y,(H)(J);ai:A	d,(H)(T);E	G,J;A	Y,(H)(J);A(H)(W),J;R	J,aj;A	I,48a;U	am;aj:R	I,ak;K$12,I,G;E	G,G;A	Y,(H)(G);ak:A	M,80(F);U	aa;al:C	M,J;A	68a,M;am:V$4,M,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37801(SB)
C	m+0(FP),F
C	32(F),H;C	80a,J;A(H)(J),M;N	M,al;A	48a,I;A	68a,M;U	aj;an:K$8,d,k;E	k,k;A(H)(k),g;Q$0,g;t	NE,g,j,z;A	z,(H)(k);R	g,ao;K$16,d,k;E	k,k;V$4,M,g;A	g,(H)(k);A(H)(W),k;K$1,k,k;A	k,(H)(W);U	ap;ao:V$1,c,c;Q$0,I;t	NE,I,d,I;ap:E	d,d;A(H)(d),d;Q$0,d;AA	NE,k;R	c,aq;N	d,an;C	k,j;U	af;aq:C	k,j;U	af

TEXT ·Fn3538(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;C	·_consts+376(SB),J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;L ·gcasmFwdFn3537(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;AJ$1,F;f	a2;C	H,F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$1,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn35388(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),G;E	G,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn35393(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2584(SB),H;A(I)(H),G;A	G,52a;C F,8a;A G,16a;L ·gcasmFwdFn35364(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),G
K$16,G,H;E	H,H;A(I)(H),J;V$1,J,J;A	J,(I)(H);C F,8a;A G,16a;L ·gcasmFwdFn35394(SB)
C	m+0(FP),F
A	40(F),I;R	I,a1;a0:
O(P)
a1:C	32(F),G;A	52a,I;E	I,H;A(G)(H),H;Aa$15,H;f	a2;C	Y,F;C	Y,J;U	a7;a2:C	·_consts+2552(SB),J;A(G)(J),J;C$28255056,M;Q	M,J;w	a3;A	H,48a;C F,8a;L ·gcasmFwdFn37797(SB)
C	m+0(FP),G
C	32(G),G;A	52a,I;A	48a,H;a3:C	·_consts+2560(SB),F;A(G)(F),F;K$4,I,J;E	J,J;A(G)(J),J;y$1073741823,J,M;Q	M,F;f	a9;y$3,H,F;Q$1,F;f	a4;K$20,I,F;E	F,F;A(G)(F),M;N	M,a8;a4:AW$7,H,a5;C	·_consts+2576(SB),F;K$16,I,M;A	M,(G)(F);a5:K	J,J,F;y	H<<29,F,F;As$31,F,$1,F;K$12,I,J;E	J,J;A(G)(J),J;K$16,I,M;E	M,M;A(G)(M),M;E	J,T;A	M,(G)(T);y$2147483647,F,F;C$28255128,T;Q	T,M;f	a6;Aa$15,H;C$28255056,J;U	a7;a6:V$4,M,M;E	M,M;A	J,(G)(M);Aa$15,H;C$28255056,J;a7:K$4,I,I;E	I,I;A	F,(G)(I);w	a9;AW$7,H,a9;K$80,J,F;E	F,F;A	Y,(G)(F);U	a9;a8:V$1,M,I;A	I,(G)(F);a9:
O(P)

TEXT ·Fn35460(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$12,G,H;E	H,H;A(I)(H),H;R	H,a0;C	Y,G;U	a1;a0:K$4,G,H;E	H,H;A(I)(H),H;K$4,H,H;E	H,H;A(I)(H),H;E	G,G;A(I)(G),G;K$8,G,J;E	J,J;A(I)(J),J;K$4,G,G;E	G,G;AQ(I)(G),G;AN$5,G,$27,I;Q$0,G;t	LT,J,I,G;Q	H,G;AA	EQ,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3548(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;V$8,G,M;E	M,M;A(J)(M),M;N	M,a1
C	F,m+0(FP)
V$16,G,G;C$1,I;C$8948204,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3102(SB)
C	m+0(FP),J
A	40(J),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C$-1,F
A F,r0+16(FP)
O(P)
a1:K$108,M,G;E	G,G;A(J)(G),G;E	I,I;C	G,(J)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35569(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),W;K$4,G,d;E	d,d;A(W)(d),G;K$8,G,d;E	d,d;A(W)(d),d;K$4,G,j;E	j,j;AQ(W)(j),W;AN$5,W,$27,j;Q$0,W;t	LT,d,j,W;K	I,W,I;C$-1,H;C$1,J;C	Y,M;C	Y,T;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn35509(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;R	W,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)

TEXT ·Fn3557(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$104,G,H;E	H,H;X(I)(H),J;R	J,a0
A	G,l0+8(FP)
C	H,48a;K$96,G,G;C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),G
a0:K$112,G,H;E	H,H;A(I)(H),G;R	G,a1;C	H,48a;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a2;C	32(I),F;C	48a,G;A	Y,(F)(G);a1:
O(P)
a2:
O(P)

TEXT ·Fn35583(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$75,I;AC	a0;C	32(F),J;AU$2,I,M;K	M<<1,M,M;C	·_consts+2592(SB),T;K	T,M,T;E	T,T;A(J)(T),J;n	56(F),(T,W);l	W,J;AB	a3;K	J<<4,T,J;n(J),(J,r);C	Ty10(SB),T;l	T,J;f	a2
C	F,m+0(FP)
C(r),J;C$26254256,T;K	T,M,M;C	I,H;C	G,I;C	M,G;L(J)
C	m+0(FP),J
A	40(J),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	Y,F;a1:
A F,r0+16(FP)
O(P)
a2:C	J,F;C	T,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn35669(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	I,a3;C	32(F),H;E	I,I;A(H)(I),J;Q$0,J;AY	a1;R	G,a0;K$4,G,G;E	G,G;A(H)(G),G;E	G,G;A(H)(G),G;U	a2;a0:C$1,G;A	G,(H)(I);C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35680(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;N	G,a0;C	32(F),T;E	H,W;A(T)(W),d;Q$0,d;Ac	a2;a0:
C	F,m+0(FP)
C$2,J;C	H,M;C	I,H;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn35657(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;N	T,a1
O(P)
a1:
O(P)
a2:C$1,F;A	F,(T)(W)
O(P)

TEXT ·Fn35737(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;E	H,H;A(J)(H),J;Q$0,J;AY	a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,64a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn35791(SB);C 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a2;C	32(I),G;C$2147483647,I;l	I,F;Ac	a1;C	64a,F;C$8,I;A	I,(G)(F);a0:
O(P)
a1:
A	l0+8(FP),I
K$112,I,I;E	I,I;A	F,(G)(I)
O(P)
a2:
O(P)

TEXT ·Fn35749(SB),$112-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;R	M,a0;C	32(F),d;U	a1;a0:
A	G,l0+8(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,l3+20(FP)
A	T,l5+28(FP)
C F,8a;L ·gcasmFwdFn34392(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,bt;C	32(G),d
A	l0+8(FP),G
A	l1+12(FP),I
A	l2+16(FP),H
A	l3+20(FP),J
A	l5+28(FP),T
C	F,M
C	m+0(FP),F
a1:E	M,j;X(d)(j),j;C	j,c;R	c,br;Q$122,c;f	a2;C$1,M;U	bs;a2:Q$101,c;f	a7;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$76,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$76,c;f	a3;K$3,M,j;E	j,j;X(d)(j),d;U	a4;a3:C	j,d;a4:y$255,d,d;N	d,a5;C$4,M;U	bs;a5:Q$45,d;f	a6;C$4,M;U	bs;a6:Q$95,d;f	bq;C$4,M;U	bs;a7:Z	j,j;Q$97,j;An	aw;V$97,c,j;Q$7,j;AY	ah;Q$97,c;f	ac;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$90,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$69,c;f	a8;K$3,M,j;E	j,j;X(d)(j),d;U	a9;a8:C	j,d;a9:y$255,d,d;N	d,aa;C$2,M;U	bs;aa:Q$45,d;f	ab;C$2,M;U	bs;ab:Q$95,d;f	bq;C$2,M;U	bs;ac:Q$104,c;f	bq;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$89,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$69,c;f	ad;K$3,M,j;E	j,j;X(d)(j),d;U	ae;ad:C	j,d;ae:y$255,d,d;N	d,af;C$6,M;U	bs;af:Q$45,d;f	ag;C$6,M;U	bs;ag:Q$95,d;f	bq;C$6,M;U	bs;ah:Q$108,c;f	am;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,k;Q$73,k;w	ai;K$2,M,k;U	aj;ai:K$2,M,g;E	g,g;X(d)(g),j;K$3,M,k;aj:y	j,c,j;Q$84,j;f	bq;E	k,j;X(d)(j),d;N	d,ak;C$3,M;U	bs;ak:Q$45,d;f	al;C$3,M;U	bs;al:Q$95,d;f	bq;C$3,M;U	bs;am:Q$110,c;f	ar;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$76,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$68,c;f	an;K$3,M,j;E	j,j;X(d)(j),d;U	ao;an:C	j,d;ao:y$255,d,d;N	d,ap;C$5,M;U	bs;ap:Q$45,d;f	aq;C$5,M;U	bs;aq:Q$95,d;f	bq;C$5,M;U	bs;ar:Q$116,c;f	bq;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,k;Q$85,k;w	as;K$2,M,k;U	at;as:K$2,M,g;E	g,g;X(d)(g),j;K$3,M,k;at:y	j,c,j;Q$82,j;f	bq;E	k,j;X(d)(j),d;N	d,au;C$2,M;U	bs;au:Q$45,d;f	av;C$2,M;U	bs;av:Q$95,d;f	bq;C$2,M;U	bs;aw:V$65,c,j;Q$7,j;AY	bb;Q$65,c;f	b1;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$90,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$69,c;f	ax;K$3,M,j;E	j,j;X(d)(j),d;U	ay;ax:C	j,d;ay:y$255,d,d;N	d,az;C$2,M;U	bs;az:Q$45,d;f	b0;C$2,M;U	bs;b0:Q$95,d;f	bq;C$2,M;U	bs;b1:Q$69,c;f	b6;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$76,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$76,c;f	b2;K$3,M,j;E	j,j;X(d)(j),d;U	b3;b2:C	j,d;b3:y$255,d,d;N	d,b4;C$4,M;U	bs;b4:Q$45,d;f	b5;C$4,M;U	bs;b5:Q$95,d;f	bq;C$4,M;U	bs;b6:Q$72,c;f	bq;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$89,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$69,c;f	b7;K$3,M,j;E	j,j;X(d)(j),d;U	b8;b7:C	j,d;b8:y$255,d,d;N	d,b9;C$6,M;U	bs;b9:Q$45,d;f	ba;C$6,M;U	bs;ba:Q$95,d;f	bq;C$6,M;U	bs;bb:Q$76,c;f	bg;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,k;Q$73,k;w	bc;K$2,M,k;U	bd;bc:K$2,M,g;E	g,g;X(d)(g),j;K$3,M,k;bd:y	j,c,j;Q$84,j;f	bq;E	k,j;X(d)(j),d;N	d,be;C$3,M;U	bs;be:Q$45,d;f	bf;C$3,M;U	bs;bf:Q$95,d;f	bq;C$3,M;U	bs;bg:Q$78,c;f	bl;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,j;Q$76,j;f	bq;K$2,M,j;E	j,j;X(d)(j),j;y	j,c,c;Q$68,c;f	bh;K$3,M,j;E	j,j;X(d)(j),d;U	bi;bh:C	j,d;bi:y$255,d,d;N	d,bj;C$5,M;U	bs;bj:Q$45,d;f	bk;C$5,M;U	bs;bk:Q$95,d;f	bq;C$5,M;U	bs;bl:Q$84,c;f	bq;K$1,M,j;E	j,j;X(d)(j),j;C$223,c;y	j,c,k;Q$85,k;w	bm;K$2,M,k;U	bn;bm:K$2,M,g;E	g,g;X(d)(g),j;K$3,M,k;bn:y	j,c,j;Q$82,j;f	bq;E	k,j;X(d)(j),d;N	d,bo;C$2,M;U	bs;bo:Q$45,d;f	bp;C$2,M;U	bs;bp:Q$95,d;f	bq;C$2,M;U	bs;bq:C$1,M;U	bs;br:C$1,M;bs:C	T,W;C$22934,T;C	G,d;C	M,G;C	I,j;C	d,I;C	H,c;C	j,H;C	J,k;C	c,J;C	k,M;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;A W,40a;L ·gcasmFwdFn35746(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;N	d,bt
A F,r0+32(FP)
O(P)
bt:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn35750(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$104,G,H;E	H,H;C$32,J;A	J,(I)(H);K$8,G,H;E	H,H;C$2,J;AQ	J,(I)(H);K$100,G,H;E	H,H;K$68,G,J;A	J,(I)(H);K$4,G,H;E	H,H;C$26254004,J;A	J,(I)(H);E	G,H;C$26274720,J;A	J,(I)(H);C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn35755(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);E	G,H;A(J)(H),H;K$36,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H);AS$1,F,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn35792(SB),$48-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$40,G,J;E	J,J;A(H)(J),J;K$28,G,M;E	M,M;A(H)(M),M;Q	J,M;AE	a1;K$52,G,J;E	J,J;A(H)(J),J;K$40,J,J;E	J,J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty13(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
C F,r0+16(FP)
O(P)
a0:
C F,r0+16(FP)
O(P)
a1:K$32,G,G;E	G,G;C(H)(G),G;C	J,I;K	I,G,F
C F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);v$0

TEXT ·Fn35962(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;C$-1,F;U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:K$4,G,G;a2:K$1,F,F;E	G,H;A(I)(H),H;N	H,a1
A F,r0+16(FP)
O(P)

TEXT ·Fn36021(SB),$48-8
D
C m+0(FP),F
C	32(F),I;C	·_consts+2600(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn17227(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),H;C	·_consts+2608(SB),J;A(H)(J),G;R	G,a2;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn36083(SB)
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:
O(P)
a1:C	32(H),F;C	·_consts+2608(SB),G;A	Y,(F)(G);a2:
O(P)

TEXT ·Fn36057(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	H,68a;V$16,H,J;A	J,80(F);V$8,H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn36056(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(H),G;A	68a,I;V$8,I,J;E	J,J;A(G)(J),J
A	l1+12(FP),M
E	M,M;A	J,(G)(M);A	I,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn36072(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$44,G;C F,8a;A G,16a;L ·gcasmFwdFn36088(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;R	F,a0;C	32(I),G;K$8,F,I;E	I,I;C$-1,H;A	H,(G)(I);E	F,I;C$2,H;AQ	H,(G)(I);K$2,F,I;E	I,I
A	l0+8(FP),H
AQ	H,(G)(I);C	·_consts+2616(SB),I;A(G)(I),I;K$4,F,H;E	H,H;A	I,(G)(H);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36080(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
R	H,a1;Aa	I,G;w	a0;C	H,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn36081(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
O(P)
a0:
O(P)
a1:C$9260908,G;C$9121416,I;C$169,H;C$8479259,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37790(SB)
C	m+0(FP),M
A	40(M),M;N	M,a2;L Hp35(SB);U	a3;a2:
O(P)
a3:U	a3

TEXT ·Fn36087(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;N	G,a0;C	Y,F;U	a5;a0:N	I,a1;C	Y,F;U	a5;a1:AR	I,G,H;UMULL	I,G,I;Q$65536,H;AM	a2;Ak$32,I,H;Q$0,H;C$-1,H;t	NE,H,I,I;a2:
C	F,m+0(FP)
A	I,68a;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F;N	F,a3
C	m+0(FP),J
U	a4;a3:
C	m+0(FP),J
C	32(J),M;V$4,F,T;E	T,T;X(M)(T),M;Aa$3,M;w	a4;A	68a,G;R	G,a4;A	F,64a;C	Y,I;C	G,H;C	F,G;C	J,F;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);A	64a,F
C	m+0(FP),J
a4:N	F,a5;C	J,F;C F,8a;L ·gcasmFwdFn36077(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a6;C	32(G),G;E	F,I;C$2,H;A	H,(G)(I);C	Y,F;a5:
A F,r0+16(FP)
O(P)
a6:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36106(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a1;R	I,a0;C	32(F),H;K$4,G,G;E	G,G;A(H)(G),G;E	I,I;A(H)(I),I;K$12,G,G;E	G,G;A	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
C	F,m+0(FP)
C$9260818,G;C$9130324,I;C$552,H;C$8687120,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37790(SB)
C	m+0(FP),M
A	40(M),M;N	M,a2;L Hp35(SB);U	a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:U	a3

TEXT ·Fn36110(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a1;R	I,a0;C	32(F),H;K$4,G,G;E	G,G;A(H)(G),G;E	I,I;A(H)(I),I;K$12,G,G;E	G,G;A	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
C	F,m+0(FP)
C$9260818,G;C$9130324,I;C$766,H;C$8687151,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37790(SB)
C	m+0(FP),M
A	40(M),M;N	M,a2;L Hp35(SB);U	a3;a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:U	a3

TEXT ·Fn36261(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$20,G,M;E	M,M;A(J)(M),J;n	56(F),(M,T);l	T,J;AB	a4;K	J<<4,M,J;n(J),(J,r);C	Ty2(SB),G;l	G,J;f	a3
C	F,m+0(FP)
C(r),J;C	I,G;C	H,I;L(J)
C	m+0(FP),H
A	40(H),J;N	J,a2;Q$127,F;AC	a0;C	32(H),G;C	·_consts+2624(SB),I;K	F<<1,I,I;E	I,I;AL(G)(I),G;AN$12,G,$1,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)
a3:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn36343(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;Aa$65280,G;w	a0;AN$8,G,$24,J;E	I,M;Z	J,(H)(M);K$1,I,J;U	a1;a0:C	I,J;a1:E	J,M;Z	G,(H)(M);V	I,J,G;K$1,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36445(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,ao
C	F,m+0(FP)
AJ$8,G;w	ak;A	I,T;C	32(F),W;l$12,T;AC	aj
A	G,l0+8(FP)
K$8,G,d;A	d,100a;C$·Fn36445_jt72(SB),I;E T,q;C(I)(q<<3),q;U(q);AI$0xD29E043B;AI$0xF2B5779B;AI$0xF2DD03BB;U a0;AI$0xD29A665B;AI$0xF2B5773B;AI$0xF2CC03BB;U a1;AI$0xD2936A9B;AI$0xF2BEA0BB;AI$0xF2C58D5B;U a2;AI$0xD295557B;AI$0xF2BEA11B;AI$0xF2D58D5B;U a3;AI$0xD284955B;AI$0xF2BEA2FB;AI$0xF2D60D5B;U a5;AI$0xD296DE5B;AI$0xF2A0603B;AI$0xF2D32D7B;U a7;AI$0xD28004FB;AI$0xF2A0617B;AI$0xF2C52D7B;U a8;AI$0xD29B8D9B;AI$0xF2A060FB;AI$0xF2D3AD7B;U a9;AI$0xD295FFBB;AI$0xF2A0637B;AI$0xF2C5AD7B;U ab;AI$0xD288E07B;AI$0xF2BFC35B;AI$0xF2CE4D5B;U ad;AI$0xD28685DB;AI$0xF2BFC23B;AI$0xF2C04D5B;U ae;AI$0xD28A167B;AI$0xF2A1B1BB;AI$0xF2CD6D7B;U ah;AI$0xD282821B;AI$0xF2A1B17B;AI$0xF2CCED7B;U ai;a0:C$23360,I;U	af;a1:C$23351,I;U	af;a2:C$23361,I;U	af;a3:C$3,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,a4
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23352,I;U	af;a4:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;a5:C$3,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,a6
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23353,I;U	af;a6:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;a7:C$23354,I;U	af;a8:C$23355,I;U	af;a9:C$7,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,aa
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23356,I;U	af;aa:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ab:C$8,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,ac
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23358,I;U	af;ac:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ad:C$23359,I;U	af;ae:C$10,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,ag
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23357,I;af:E	d,T;A	I,(W)(T);U	aj;ag:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ah:C$4,I;U	al;ai:E	d,T;C$23360,d;A	d,(W)(T);C$3,I;U	al;aj:K$12,G,T;E	T,T;A	Y,(W)(T);C	Y,I;U	al;ak:C$4,I;al:R	I,an;C$38,I;C$9429548,H;C$9552413,J;C$26,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn36456(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,am;C	Y,F
A F,r0+16(FP)
O(P)
am:
A F,r0+16(FP)
O(P)
an:C	Y,F
A F,r0+16(FP)
O(P)
ao:C$38,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36446(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,ao
C	F,m+0(FP)
AJ$16,G;w	ak;A	I,T;C	32(F),W;l$12,T;AC	aj
A	G,l0+8(FP)
K$16,G,d;A	d,100a;C$·Fn36446_jt72(SB),I;E T,q;C(I)(q<<3),q;U(q);AI$0xD285F51B;AI$0xF2ACA89B;AI$0xF2C78ABB;U a0;AI$0xD28CAFFB;AI$0xF2ACA8DB;AI$0xF2C78ABB;U a1;AI$0xD285B1FB;AI$0xF2A7DDDB;AI$0xF2D0837B;U a2;AI$0xD288069B;AI$0xF2A7DD7B;AI$0xF2C3037B;U a3;AI$0xD28F313B;AI$0xF2A7DE7B;AI$0xF2C1037B;U a5;AI$0xD286563B;AI$0xF2A8587B;AI$0xF2D7E37B;U a7;AI$0xD297861B;AI$0xF2A8575B;AI$0xF2D5637B;U a8;AI$0xD29B23FB;AI$0xF2A857BB;AI$0xF2C6637B;U a9;AI$0xD2880E5B;AI$0xF2A8553B;AI$0xF2C5E37B;U ab;AI$0xD28C1E1B;AI$0xF2A8F57B;AI$0xF2CAC37B;U ad;AI$0xD29AEE3B;AI$0xF2A8F67B;AI$0xF2CD437B;U ae;AI$0xD295D31B;AI$0xF2A99D9B;AI$0xF2C1A37B;U ah;AI$0xD29970FB;AI$0xF2A99DFB;AI$0xF2D2A37B;U ai;a0:C$23360,I;U	af;a1:C$23351,I;U	af;a2:C$23361,I;U	af;a3:C$3,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,a4
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23352,I;U	af;a4:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;a5:C$3,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,a6
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23353,I;U	af;a6:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;a7:C$23354,I;U	af;a8:C$23355,I;U	af;a9:C$7,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,aa
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23356,I;U	af;aa:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ab:C$8,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,ac
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23358,I;U	af;ac:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ad:C$23359,I;U	af;ae:C$10,G;C F,8a;A G,16a;L ·gcasmFwdFn36571(SB);A 24a,F;R	F,ag
C	m+0(FP),F
C	32(F),W
A	l0+8(FP),G
A	100a,d;C$23357,I;af:E	d,T;A	I,(W)(T);U	aj;ag:
C	m+0(FP),F
A	l0+8(FP),G
C$4,I;U	al;ah:C$4,I;U	al;ai:E	d,T;C$23360,d;A	d,(W)(T);C$3,I;U	al;aj:K$20,G,T;E	T,T;A	Y,(W)(T);C	Y,I;U	al;ak:C$4,I;al:R	I,an;C$38,I;C$9375539,H;C$9552413,J;C$26,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn36456(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,am;C	Y,F
A F,r0+16(FP)
O(P)
am:
A F,r0+16(FP)
O(P)
an:C	Y,F
A F,r0+16(FP)
O(P)
ao:C$38,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36450(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
R	G,a3
C	F,m+0(FP)
N	I,a0;C	Y,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36515(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1
A F,r0+16(FP)
O(P)
a0:
A	G,l0+8(FP)
A	I,l1+12(FP)
C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),G
A	l1+12(FP),I
C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36515(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)
a3:C$38,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3646(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),F;K$64,G,M;E	M,M;A	J,(F)(M);E	G,J;A	I,(F)(J);K$32,G,J;E	J,J;C$1,M;C	M,(F)(J);K$60,G,J;E	J,J;A	Y,(F)(J);K$28,G,J;E	J,J;A	I,(F)(J);K$8,G,G;E	G,G;K	H,I,I;A	I,(F)(G)
O(P)

TEXT ·Fn36497(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn36529(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;N	F,a0;C$1,F;U	a2;a0:C	32(I),J
A	l0+8(FP),G
K$80,G,M;E	M,M;A(J)(M),T;K$1,T,T;A	T,(J)(M);C	I,F;C$2,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36495(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn3652(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466500,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn36531(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;N	G,a0;C	Y,J;U	a1;a0:K$36,G,J;E	J,J;A(H)(J),J;a1:R	J,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	Y,I;U	a4;a2:
O(P)
a3:C	M,I;a4:A	I,52a;N	G,a5;C	Y,H;U	a6;a5:K$40,G,J;E	J,J;A(H)(J),H;C$16800,J;AO	I,H,J,H;a6:C	H,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn36530(SB)
C	m+0(FP),F
A	40(F),H;N	H,a9;C	32(F),H
A	l0+8(FP),G
N	G,a7;C	Y,J;U	a8;a7:K$36,G,J;E	J,J;A(H)(J),J;a8:A	52a,M;K$1,M,M;Q	M,J;AC	a3;U	a2;a9:
O(P)

TEXT ·Fn36537(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;A	Y,(F)(I);K$36,G,I;K$40,G,H;E	H,H;A(F)(H),H;E	I,I;A	H,(F)(I);K$24,G,I;E	I,I;C	Y,(F)(I);E	G,I;A	Y,(F)(I);K$56,G,I;E	I,I;C$-1,H;C	H,(F)(I);K$8,G,G;E	G,G;C	Y,(F)(G)
O(P)

TEXT ·Fn36567(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),M;V$32,J,J;A	J,80(F);K$4,G,J;E	J,J;E	G,T;A(M)(T),T;n	56(F),(W,d);A(M)(J),J;l	d,T;AB	a3;K	T<<4,W,M;n(M),(M,r);C	Ty10(SB),G;l	G,M;f	a2
C	F,m+0(FP)
C(r),M;C	I,G;C	H,I;C	J,H;L(M)
C	m+0(FP),J
A	40(J),M;R	M,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(J),G;K$32,G,G;A	G,80(J)
A F,r0+24(FP)
O(P)
a2:C	M,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn36572(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;R	G,a0;K$20,G,H;E	H,H;A(I)(H),J;R	J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,48a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),G
a0:K$17,G,H;E	H,H;X(I)(H),I;AW$0,I,a1;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);a1:
O(P)

TEXT ·Fn36604(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);E	H,M;A	I,(J)(M);C	·_consts+1200(SB),M;A(J)(M),G;C$8635152,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36870(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn3661(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),H;R	H,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C$27982960,G;C F,8a;A G,16a;L ·gcasmFwdFn3656(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
E	I,H;A	F,(G)(H);K$4,F,F;E	F,F;A(G)(F),F;y$64,F,F;K$8,I,I;E	I,I;Q$0,F;C$6,F;C$262,H;t	NE,F,H,F;A	F,(G)(I)
O(P)

TEXT ·Fn36618(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C$4,G;U	a3;a0:C	32(F),I;K$256,G,H;E	H,H;A(I)(H),H;R	H,a1;C$4,G;U	a3;a1:K$260,G,H;E	H,H;A(I)(H),H;R	H,a2;C$1,G;U	a3;a2:K$264,G,G;E	G,G;A(I)(G),G;a3:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36621(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a1;C	32(F),I;K$892,G,H;E	H,H;A(I)(H),H;N	H,a0;C$9722635,F
A F,r0+16(FP)
O(P)
a0:K$884,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)
a1:C$9775526,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36624(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	G,a1;C	32(F),J;K$236,G,M;E	M,M;A(J)(M),F;R	I,a0;K$240,G,G;E	G,G;A	H,(J)(G);A	I,(J)(M);a0:
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn36632(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$840,G,H;E	H,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn36628(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$844,H,J;E	J,J;Z	Y,(I)(J);C	48a,J;A	Y,(I)(J);K$848,H,H;E	H,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn36628(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F;C	48a,G;A	Y,(F)(G)
O(P)

TEXT ·Fn36647(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C	Y,G;U	a2;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
C F,8a;A G,16a;L ·gcasmFwdFn36719(SB)
C	m+0(FP),I
A	40(I),H;N	H,a3;C	32(I),G
A	l0+8(FP),I
K$260,I,H;E	H,H;A(G)(H),H;Q$1,H;w	a1;C	Y,G;U	a2;a1:K$256,I,I;E	I,I;A(G)(I),G;Q$1,G;AA	NE,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3668(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;V$20,G,J;E	J,J;A(H)(J),H;R	H,a0;C	J,48a;C	H,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn36070(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),G
a0:V$16,G,G;C F,8a;A G,16a;L ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)

TEXT ·Fn36715(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C$-1,J;C	G,M;C	H,G;C	I,T;C	M,I;C	T,H;C F,8a;S(G,I),16a;A H,24a;C J,32a;L ·gcasmFwdFn36712(SB);A 40a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;AZ$31,F,a4;R	F,a0;C	Y,F;U	a3;a0:C	M,F
A	l2+16(FP),G
C$9051967,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36713(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+24(FP)
O(P)
a2:C$1,F;a3:
A F,r0+24(FP)
O(P)
a4:C$-1,F
A F,r0+24(FP)
O(P)

TEXT ·Fn36716(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C	G,M;C	H,G;C	I,T;C	M,I;C	T,H;C F,8a;S(G,I),16a;A H,24a;C J,32a;L ·gcasmFwdFn36712(SB);A 40a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;AZ$31,F,a4;R	F,a0;C	Y,F;U	a3;a0:C	M,F
A	l2+16(FP),G
C$9051967,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn36713(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:C	Y,F
A F,r0+32(FP)
O(P)
a2:C$1,F;a3:
A F,r0+32(FP)
O(P)
a4:C$-1,F
A F,r0+32(FP)
O(P)

TEXT ·Fn36733(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2;C	32(F),I;K$220,G,H;E	H,H;A(I)(H),J;R	J,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,64a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn37926(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),I;C	64a,F;A	Y,(I)(F)
A	l0+8(FP),G
a0:K$224,G,F;E	F,F;A	Y,(I)(F);U	a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn36741(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),J;C$26626304,M;Q	M,J;w	a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,48a;C	J,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),G
C	48a,H;a0:K$4,G,F;E	F,F;C	Y,(I)(F);C$26626304,F;A	F,(I)(H)
O(P)

TEXT ·Fn36768(SB),$96-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$212,G,H;E	H,H;A(I)(H),G;R	G,a1
C	F,m+0(FP)
C	H,72a;A	G,68a;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;R	F,a0;C	H,80a;A	68a,G;C	F,H;C	I,F;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
C	m+0(FP),I
C	80a,H;a0:C	72a,J;A(H)(J),G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I;C	72a,H;A	Y,(I)(H);a1:
O(P)

TEXT ·Fn36806(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;X(I)(G),G;C	G,I;Q$142,I;f	a0;C$2,G;U	a1;a0:Q$143,I;w	a2;Z	G,G;Q$0,G;C$1,G;C$2,I;t	GE,G,I,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C$3,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36812(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;Z(I)(G),G;AW$31,G,a0;C$2,F
A F,r0+16(FP)
O(P)
a0:Q$127,G;C$-1,I;C$1,H;t	EQ,I,H,H;Q$32,G;t	LO,I,H,I;Q$0,G;t	NE,I,Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36816(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;X(I)(G),G;C	G,I;Q$142,I;f	a0;C$4,G;U	a1;a0:Q$143,I;w	a2;Z	G,G;Q$0,G;C$1,G;C$2,I;t	GE,G,I,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C$3,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36836(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;Z(I)(H),H;AW$31,H,a0;K$1,G,G;E	G,G;X(I)(G),G;V$48,G,G;y$255,G,G;Q$10,G;C$4,G;C$2,I;t	LO,G,I,G;U	a1;a0:C$1,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn36926(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;C	J,64a;C	Y,I;C$200,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l0+8(FP),J
K$236,J,M;E	M,M;C	64a,T;Z	Y,(T)(M);K$232,J,M;E	M,M;C$32,W;A	W,(T)(M);K$224,J,J;E	J,J;C$584115552256,M;C	M,(T)(J)
O(P)

TEXT ·Fn36941(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+2632(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn36943(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+2640(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn36997(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+2648(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn37003(SB),$80-52
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),J
C l4+32(FP),M
A l5+40(FP),T
Z(F),q;C$4294967296,W;l	W,H;AB	a0;C	32(F),W;C	·_consts+2656(SB),d;A(W)(d),W;n	56(F),(d,j);l	j,W;AB	a4;K	W<<4,d,W;n(W),(W,r);C	Ty14(SB),d;l	d,W;f	a3;C(r),W;L(W)
A F,r0+48(FP)
O(P)
a0:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn37036(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;L Hp35(SB);U	a2;a1:C	Y,F
A F,r0+48(FP)
O(P)
a2:U	a2;a3:C	W,F;C	d,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn37005(SB),$80-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),J
A l4+28(FP),M
Z(F),q;C$4294967296,W;l	W,H;AB	a0;C	32(F),W;C	·_consts+2664(SB),d;A(W)(d),W;n	56(F),(d,j);l	j,W;AB	a4;K	W<<4,d,W;n(W),(W,r);C	Ty15(SB),d;l	d,W;f	a3;C(r),W;C	M,T;C$1,M;L(W)
O(P)
a0:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn37036(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;L Hp35(SB);U	a2;a1:
O(P)
a2:U	a2;a3:C	W,F;C	d,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);v$0

TEXT ·Fn37019(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	J,64a;C	Y,I;C$200,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB)
A	l0+8(FP),J
K$229,J,M;E	M,M
A	l1+12(FP),T
C	64a,W;Z	T,(W)(M);K$228,J,M;E	M,M;Z	Y,(W)(M);K$224,J,J;E	J,J;A	Y,(W)(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37059(SB),$80-12
D
C m+0(FP),F
A	80(F),H;A	H,68a;V$16,H,J;A	J,80(F);V$4,H,G;C$4,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37754(SB);A 24a,F;R	F,a0;L Hp35(SB);U	a1;a0:
C	m+0(FP),G
C	32(G),I;A	68a,H;V$4,H,J;E	J,J;A(I)(J),F;A	H,80(G)
A F,r0+8(FP)
O(P)
a1:U	a1

TEXT ·Fn37061(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
R	G,a1;Q$1,G;f	a0;C$8821380,F
A F,r0+16(FP)
O(P)
a0:Q$2,G;C$9021124,G;t	EQ,G,Y,F
A F,r0+16(FP)
O(P)
a1:C$9091247,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37078(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Q$10,G;AM	a0;C$1,F;U	a3;a0:C$1,F;a1:
A F,r0+16(FP)
O(P)
a2:Ak$35,H,G;C	I,F;a3:K$1,F,I;E	G,H;C$3435973837,J;At	J,H,H;Q$99,G;AC	a2;C	I,F;U	a1

TEXT ·Fn37170(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;C	32(F),M;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:V$32,H,H;A	H,80(F);R	G,a1;C	·_consts+1256(SB),H;A(M)(H),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a3
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a2
O(P)
a1:C	F,I;a2:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a3:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:v$0;U	a5

TEXT ·Fn37177(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+1256(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1
O(P)
a1:A	80(I),F;K$32,F,F;A	F,80(I)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn37186(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$8,G,H;E	H,H;A(I)(H),H;R	H,a2;U	a1;a0:C	Y,H;a1:C	H,F
A F,r0+16(FP)
O(P)
a2:K$4,G,H;E	H,H;A(I)(H),H;N	H,a1;E	G,G;A(I)(G),G;N	G,a2;U	a0

TEXT ·Fn37208(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;N	G,a0;C	Y,J;U	a5;a0:E	G,J;X(H)(J),J;C	J,M;N	M,a1;C	G,T;U	a4;a1:K$1,G,T;Z	J,J;AW$31,J,a4;AW$6,M,a4;U	a3;a2:K	M,M,M;C	J,T;a3:E	T,J;X(H)(J),J;R	J,a4;K$1,T,J;AZ$5,M,a2;C	J,T;a4:V	G,T,J;Q$0,J;t	GT,J,Y,J;a5:Q$0,J;Ac	a8;R	G,a7;Q	G,I;w	a9;R	I,a6;V$1,J,J;U	ac;a6:C$1,F;U	aa;a7:Q$0,I;CSETM	NE,F
A F,r0+16(FP)
O(P)
a8:C$-1,F
A F,r0+16(FP)
O(P)
a9:C	Y,F;aa:
A F,r0+16(FP)
O(P)
ab:K$1,G,G;K$1,I,I;V$1,J,J;ac:E	G,M;X(H)(M),M;E	I,T;X(H)(T),T;V	T,M,M;N	M,ad;R	J,a9;N	T,ab;U	a9;ad:C	M,F;U	aa

TEXT ·Fn37347(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$1,I;w	a0;C$12,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn16139(SB)
C	m+0(FP),H
A	40(H),J;N	J,a1
A	l0+8(FP),F
R	F,a2;C	32(H),G;K$8,F,F;E	F,F;C$12,I;A	I,(G)(F)
O(P)
a0:C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37345(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1
A	l0+8(FP),G
C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37346(SB)
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn3735(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),G;C	·_consts+384(SB),I;C$2671,H;A	H,(G)(I);C	·_consts+392(SB),I;C$2670,H;A	H,(G)(I);C	·_consts+400(SB),I;C$2672,H;A	H,(G)(I);C	·_consts+408(SB),I;C$2673,H;A	H,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37373(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,I,I;E	I,I;K$8,G,J;E	J,J;A(H)(I),I;A(H)(J),J;R	J,a2;R	I,a1
C	F,m+0(FP)
E	J,M;X(H)(M),M;R	M,a0;K$1,J,J;U	a5;a0:C	Y,G;U	a3;a1:C$1,F
A F,r0+16(FP)
O(P)
a2:Q$0,I;CSETM	NE,F
A F,r0+16(FP)
O(P)
a3:A	I,76a;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,60a
C	m+0(FP),F
C	32(F),I;A	76a,H;E	H,H;X(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	60a,I;V	F,I,F
A F,r0+16(FP)
O(P)
a4:K$1,J,J;a5:E	I,T;X(H)(T),T;R	T,a8;Q	T,M;w	a6;A	I,84a;A	T,68a;A	J,72a;A	M,80a;C	M,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,64a
C	m+0(FP),F
A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	64a,I;Q	I,F;f	a7
C	m+0(FP),F
C	32(F),H;A	84a,I;A	72a,J;a6:E	J,M;X(H)(M),M;K$1,I,I;N	M,a4;C	Y,G;U	a3;a7:
C	m+0(FP),F
A	80a,G;A	84a,I;U	a3;a8:C	M,G;U	a3

TEXT ·Fn37384(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$40,G,H;E	H,H;C(I)(H),H;C$4294967294,J;l	J,H;Ag	a0;C$1,G;U	a1;a0:K$32,G,G;E	G,G;C(I)(G),G;l	J,G;AA	HI,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37395(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;AW$31,G,a0;C	Y,G;U	a2;a0:C	·_consts+2672(SB),H;A(I)(H),H;Q	G,H;AY	a1;C	Y,G;U	a2;a1:C	·_consts+2680(SB),H;K	G<<3,H,G;E	G,G;A(I)(G),G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37400(SB),$16-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
Z(F),q;l$8,H;AM	a0;C	32(F),H;E	G,J;A(H)(J),J;E	I,M;A	J,(H)(M);K$4,G,G;E	G,G;A(H)(G),G;K$4,I,I;E	I,I;A	G,(H)(I);C$8,F;U	a1;a0:C$-1,F;a1:
C F,r0+24(FP)
O(P)

TEXT ·Fn37412(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;K$12,G,H;E	H,H;A(I)(H),H;R	H,a0;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn37479(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),G
a0:E	G,H;A(I)(H),H;A	H,44a;K$8,G,H;E	H,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;C	48a,H;A	Y,(I)(H)
A	l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);A	44a,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C$18,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37413(SB),$112-32
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;Q$0,H;t	NE,I,Y,T;N	T,a1;AJ$8,G;w	a0;C	32(F),I;K$8,G,H;K$12,G,G;E	G,G;A	Y,(I)(G);E	H,G;C$18,H;A	H,(I)(G);a0:C$-1,F
C F,r0+24(FP)
O(P)
a1:
C	F,m+0(FP)
C	J,M;C	H,J;C	I,H;C$-1,I;C F,8a;A G,16a;C I,24a;S(H,J),32a;A M,40a;L ·gcasmFwdFn37418(SB);C 48a,F
C	m+0(FP),T
A	40(T),T;R	T,a2;C	Y,F
C F,r0+24(FP)
O(P)
a2:
C F,r0+24(FP)
O(P)

TEXT ·Fn37428(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
V$257,G,H;Q$3,H;AM	a1;Q$1,G;w	a0;C	Y,G;U	a2;a0:Q$0,I;C$23620,G;C$23621,I;t	NE,G,I,F
A F,r0+16(FP)
O(P)
a1:Q$0,I;C$23622,G;C$23623,I;t	NE,G,I,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37429(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
A l2+24(FP),H
C	32(F),M;K$48,G,T;E	T,T;C(M)(T),T;K$8,G,J;l	T,I;AM	a0;C$18,G;U	a3;a0:K$64,G,T;E	T,T;A(M)(T),T;AZ$3,H,a1;K	I<<4,T,W;K$4,W,W;E	W,W;A(M)(W),W;N	W,a4;a1:K	I<<4,T,T;E	T,W;A(M)(W),W;N	W,a2;C$18,G;U	a3;a2:AZ$3,H,a4;K$12,T,T;E	T,T;X(M)(T),T;AW$0,T,a4;C$23,G;a3:
C	F,m+0(FP)
A	J,68a;C	G,I;C	Y,H;C	J,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37398(SB)
C	m+0(FP),F
C	32(F),M
A	l2+24(FP),H
A	68a,J;C	Y,W;a4:N	W,a5;C	Y,F
A F,r0+32(FP)
O(P)
a5:K$48,W,T;E	T,T;A(M)(T),G;C	Y,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37517(SB);A 32a,F
A F,r0+32(FP)
O(P)

TEXT ·Fn37436(SB),$128-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
Z(F),q;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn37435(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;N	W,a5;R	F,a4
A	l2+16(FP),G
N	G,a0;C	Y,J;U	a3;a0:A	F,88a;C	T,F;C$20,G;C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F;N	F,a1
C	m+0(FP),F
A	l4+24(FP),G
C$14,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37398(SB);A	88a,F
C	m+0(FP),T
C	Y,J;U	a3;a1:A	F,100a
A	l2+16(FP),I
K$1,I,G;E	F,I;C	I,104a
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;C	104a,J;A	F,(H)(J);N	F,a2;C	I,F;A	100a,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);A	88a,F
C	m+0(FP),T
C	Y,J;U	a3;a2:A	F,92a;C	H,112a;C	F,G
A	l2+16(FP),H
C	I,F;A	88a,I;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	100a,J;K$16,J,M;E	M,M;C	112a,T;A	Y,(T)(M);K$8,J,M;E	M,M;C	Y,(T)(M);K$4,J,M;E	M,M
A	l2+16(FP),W
AQ	W,(T)(M);A	92a,M;K	M,W,M;E	M,M;Z	Y,(T)(M);A	88a,F
C	m+0(FP),T
a3:A	J,96a;C	F,G;C	T,F;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);A	96a,F
A F,r0+32(FP)
O(P)
a4:C	Y,F
A F,r0+32(FP)
O(P)
a5:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn37459(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;X(I)(H),H;Q$1,H;f	a1;K$8,G,G;E	G,G;A(I)(G),G;Q$3,G;AE	a0;C$4,F
A F,r0+16(FP)
O(P)
a0:Q$7,G;C$2,G;t	HI,G,Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3746(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),J;N	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:V$1,J,J;A	J,(I)(H);E	G,H;A(I)(H),H;K$12,G,G;E	G,G;A(I)(G),G;AO	G,H,J,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37476(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),J
Z(F),q;C	I,G;C	H,I;C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37948(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;AW$31,F,a0;C	32(J),G;C	·_consts+160(SB),I;A(G)(I),I
A	l0+8(FP),H
R	H,a0;K$4,H,J;E	J,J;A	I,(G)(J);E	H,I;C$4,H;A	H,(G)(I);a0:MVN	F,G;AN$31,G,$1,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn37498(SB),$112-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;E	G,T;A(M)(T),T;N	T,a0;K$36,G,T;E	T,T;A(M)(T),M;V$1,M,M;Q$1,M;AC	a0
C	F,m+0(FP)
C	T,96a;C	Y,I;C	Y,H;C$10,J;C F,8a;S(G,I),16a;C H,24a;A J,32a;L ·gcasmFwdFn37455(SB);C 40a,F
C	m+0(FP),M
A	40(M),T;N	T,a1;C	32(M),F;C	96a,G;A	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn3750(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$8,G,H;E	H,H;A(I)(H),J;N	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:V$1,J,J;A	J,(I)(H);E	G,G;A(I)(G),G;K	J<<2,G,G;E	G,G;A(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn37511(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$16,G,I;E	I,I;C$-1,H;C	H,(F)(I);K$8,G,I;E	I,I;A	Y,(F)(I);E	G,I;C	Y,(F)(I);K$48,G,I;E	I,I;C	Y,(F)(I);K$40,G,I;E	I,I;C	H,(F)(I);K$24,G,I;E	I,I;C	Y,(F)(I);K$32,G,G;E	G,G;C	Y,(F)(G)
O(P)

TEXT ·Fn37523(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$40,G,H;E	H,H;X(I)(H),J;Q$1,J;f	a1;K$36,G,J;E	J,J;A(I)(J),M;R	M,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	H,64a;C	J,56a;A	M,52a;E	M,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;A	52a,H;K$12,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),I
A	l0+8(FP),G
C	64a,H;C	56a,J;a0:Z	Y,(I)(H);A	Y,(I)(J);a1:K$20,G,H;E	H,H;A(I)(H),H;K$24,G,G;E	G,G;A	H,(I)(G);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37578(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),J
A l4+28(FP),M
Z(F),q;R	J,a1
C	F,m+0(FP)
C	32(F),T;K$16,G,W;E	W,W;C$23679,d;A	d,(T)(W);K$4,G,W;E	W,W;C$23680,d;A	d,(T)(W);C F,8a;S(G,I),16a;C H,24a;S(J,M),32a;L ·gcasmFwdFn37576(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,a0;C	Y,F
A F,r0+32(FP)
O(P)
a0:
A F,r0+32(FP)
O(P)
a1:C$11,F
A F,r0+32(FP)
O(P)

TEXT ·Fn37579(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C l2+16(FP),H
Z(F),q;l$6,H;AM	a0;C	32(F),J;K$2707,G,M;E	M,M;Z	Y,(J)(M);K$480,G,M;E	M,M;A	I,(J)(M);K$472,G,G;E	G,G;C	H,(J)(G);C	Y,F;U	a1;a0:C$10,F;a1:
A F,r0+24(FP)
O(P)

TEXT ·Fn3760(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn3775(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H;C	64a,J;A	F,(H)(J)
A	l0+8(FP),J
K$4,J,J;E	J,J;C	J,64a;A(H)(J),G;C	I,F;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn3743(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;C	32(H),I;C	64a,J;A	F,(I)(J);C	H,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·Fn4330(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37605(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,G;A(I)(G),G;C$349525,I;Q	I,G;AC	a0;C$1048576,I;U	a1;a0:Ay$1,G,$32,I;E	G,H;K	I,H,I;a1:V$4096,G,G;C$1610608641,H;Q	H,G;C$-1,G;t	HS,G,I,F
C F,r0+16(FP)
O(P)

TEXT ·Fn37610(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C$23697,J;C$4,M;C$5,T;C$1,W;C	W,d;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;L ·gcasmFwdFn37606(SB);A 48a,F
C	m+0(FP),j
A	40(j),c;N	c,a1;N	F,a0;C	32(j),G
A	l0+8(FP),I
E	I,I;A(G)(I),I;K$56,I,I;E	I,I;A(G)(I),I;E	I,I;A	Y,(G)(I);a0:
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn37612(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C$23697,J;C$4,M;C$5,T;C$1,W;C	Y,d;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;S(W,d),40a;L ·gcasmFwdFn37606(SB);A 48a,F
C	m+0(FP),j
A	40(j),c;N	c,a1;N	F,a0;C	32(j),G
A	l0+8(FP),I
E	I,I;A(G)(I),I;K$56,I,I;E	I,I;A(G)(I),I;E	I,I;A	Y,(G)(I);a0:
A F,r0+24(FP)
O(P)
a1:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn37638(SB),$16-24
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;N	G,a0;C$-1,G;U	a2;a0:C	32(F),I;E	G,H;A(I)(H),H;R	H,a1;C$-1,G;U	a2;a1:K$4,G,G;E	G,G;A(I)(G),G;V$257,G,G;AJ$256,G;C$-1,G;C$312,I;t	LO,G,I,G;a2:C	G,F
C F,r0+16(FP)
O(P)

TEXT ·Fn3769(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn3759(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$4,H,H;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·Fn3777(SB)
C	m+0(FP),F
A	40(F),I;R	I,a1;a0:
O(P)
a1:C	32(F),J
A	l0+8(FP),M
K$12,M,T;E	T,T;A(J)(T),T;AU$2,T,H;R	H,a2;K$8,M,M;E	M,M;A(J)(M),G;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);a2:
O(P)

TEXT ·Fn37766(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;Q$256,I;Ag	a0;C	32(F),G;C$29,F;U	a1;a0:
C	F,m+0(FP)
C F,8a;S(G,I),16a;L ·gcasmFwdFn37754(SB);A 24a,F;R	F,a2
C	m+0(FP),I
C	32(I),G;a1:C	·_consts+160(SB),I;A	F,(G)(I);C$-1,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3777(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a3
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn3774(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
K$4,H,J;E	J,J;A(I)(J),J;R	J,a2;A	J,52a;E	J,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn3759(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),I;A	52a,F;K$4,F,F;E	F,F;C	Y,(I)(F)
A	l0+8(FP),H
a2:K$8,H,F;E	F,F;A	Y,(I)(F);a3:
O(P)

TEXT ·Fn37781(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;AN$30,I,$2,H;CBZ	H,a0;C	32(F),G;C	·_consts+160(SB),I;C$48,H;A	H,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)
a0:Ay$2,I,$32,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38025(SB);A 24a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn3780(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;S(G,I),16a;L ·gcasmFwdFn3779(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a0;C	32(H),J;V$4,F,M;E	M,M;A(J)(M),J;R	J,a0;A	F,68a;C	F,G;C	Y,I;C	H,F;C	J,H;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);A	68a,F;a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37814(SB),$144-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;C(H)(J),J;C$67908586878892801,M;V	M,J,M;C$135817173789408001,T;CMN	M,T;AM	a6
A	I,l1+12(FP)
C	H,128a;C	J,72a;C$951868800,I;V	I,J,F;C$86400,G;CBZ G,gcasmdivs112;CMN$1,G;w gcasmdivs112;SDIV G,F,F;B gcasmdivd112;gcasmdivs112:STP(F,G),8a;L Hp400(SB);C 24a,F;gcasmdivd112:C	72a,I;C$86400,H;MSUB	F,I,H,I;C	I,120a;C$951868800,H;V	H,I,I;C	I,96a;K	I->63,F,F;C	F,88a;C$146097,G;CBZ G,gcasmdivs168;CMN$1,G;w gcasmdivs168;SDIV G,F,F;B gcasmdivd168;gcasmdivs168:STP(F,G),8a;L Hp400(SB);C 24a,F;gcasmdivd168:C	F,80a;C	88a,I;K$3,I,H;C$5270498306774157605,J;SMULH	J,H,J;Aw$1,J,J;V	H->63,J,H;K	I,H,J;V	H<<3,J,H;C	H,112a;C$146097,H;MSUB	F,I,H,I;C	I,104a;C$146097,H;K	I,H,H;l$0,I;t	LT,H,I,I;C$146096,H;V	H,I,H;AN$1,I,$31,J;C$3853287931,M;At	M,J,J;Ak$46,J,J;C$36524,M;Q	M,H;C$3,H;t	LO,H,J,H;A	H,68a;C$-36524,J;AO	J,I,H,F;A	F,60a;C$1461,G;R G,gcasmdivs336;AJ$1,G;w gcasmdivs336;Aj G,F,F;B gcasmdivd336;gcasmdivs336:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd336:A	60a,I;C$36525,H;V	H,I,H;Q$1461,H;C$24,H;t	LO,H,F,H;A	H,64a;C$-1461,J;AO	J,I,H,F;A	F,56a;C$365,G;R G,gcasmdivs384;AJ$1,G;w gcasmdivs384;Aj G,F,F;B gcasmdivd384;gcasmdivs384:S(F,G),8a;L Hp347(SB);A 16a,F;gcasmdivd384:A	56a,I;V$1460,I,H;Q$365,H;C$3,H;t	LO,H,F,H;C$-365,J;AO	J,I,H,I;C	104a,F;AW$63,F,a0;C	80a,G;AU$32,G,G;C$4294967296,J;V	J,G,G;Aw$32,G,F;U	a1;a0:C	80a,F;a1:R	H,a2;A	64a,G;A	68a,J;C	Y,M;U	a4;a2:A	64a,G;R	G,a3;A	68a,J;C$1,M;U	a4;a3:A	68a,J;Q$0,J;AA	EQ,M;a4:Q$31,I;An	a5;C	128a,T;C	I,W;C	Y,d;C$31,j;U	af;a5:C	I,T;C	Y,W;U	a9;a6:C$-1,F;a7:AW$31,F,a8;C	·_consts+160(SB),G;C$61,I;A	I,(H)(G);C	Y,F
A F,r0+16(FP)
O(P)
a8:K$40,I,G;E	G,G;C$26783640,J;A	J,(H)(G);K$32,I,G;E	G,G;C	Y,(H)(G);C	I,F
A F,r0+16(FP)
O(P)
a9:AU$2,G,G;C$100,d;AO	d,G,J,G;K	H,G,G;A	G,G;C$400,H;MADD	F,G,H,G;Q$9,W;AA	HI,H;E	H,H;K	H,G,G;C$2147483548,H;V	H,G,H;C$4294967296,J;CMN	J,H;AB	aa
A	l1+12(FP),F
C	128a,T;C$-1,G;U	ad;aa:Q$306,T;AE	ab;K	T,M,H;K$59,H,H;Q$9,W;U	ac;ab:V$306,T,H;Q$9,W;ac:C$-10,J;C$2,M;t	HI,J,M,J
A	l1+12(FP),F
K$28,F,M;E	M,M;C	128a,T;A	H,(T)(M);C	112a,H;K$10,H,M;K$24,F,d;E	d,d;K$12,F,j;E	j,j;K$1,I,I;C	120a,c;C$951782400,k;V	k,c,c;K$8,F,k;E	k,k;K$20,F,g;E	g,g;K$100,G,G;K$4,F,z;E	z,z;K$16,F,AF;E	AF,AF;K	W,J,J;E	F,W;K$3,H,H;l$0,H;t	LT,M,H,H;A	H,(T)(d);A	I,(T)(j);C	96a,I;l$0,I;t	LT,c,I,I;E	I,H;C$2443359173,M;At	H,M,M;Ak$43,M,M;A	M,(T)(k);A	G,(T)(g);C$2290649225,G;At	H,G,H;Ak$37,H,H;AU$6,H,M;V	H<<2,M,M;V	M,I,I;At	G,H,G;Ak$37,G,G;AU$6,G,M;V	G<<2,M,G;V	G,H,G;A	G,(T)(z);A	J,(T)(AF);A	I,(T)(W);C	Y,G;ad:C	F,I;C	T,H;C	G,F;U	a7;ae:C	d,j;C	c,d;af:K$1,d,c;V	j,I,I;C	·_consts+2688(SB),j;K	d,j,d;E	d,d;Z(T)(d),d;Q	I,d;Ac	ae;C	W,T;C	c,W;U	a9

TEXT ·Fn3782(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$4,G,T;E	T,T;A(M)(T),G;V$4,I,T;E	T,T;A(M)(T),H;K$4,G,M;C	I,J;C	M,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn3753(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(M),G
A	l0+8(FP),I
K$8,I,I;E	I,I;A(G)(I),H;V$1,H,H;A	H,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37822(SB),$96-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),T;C	·_consts+560(SB),W;A(T)(W),d;N	d,a0;C$28255024,d;A	d,(T)(W);a0:
C	F,m+0(FP)
C	d,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn37821(SB);A 40a,F
C	m+0(FP),T
A	40(T),T;R	T,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:
A F,r0+24(FP)
O(P)

TEXT ·Fn3786(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;R	I,a0
A	I,l1+12(FP)
A	H,l2+16(FP)
C	J,64a;E	H,M;A(J)(M),M;K$4,H,T;E	T,T;A(J)(T),J;K	J,M,J;C	I,H;C	G,I;C	J,G;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB)
A	l1+12(FP),I
A	l2+16(FP),H
C	64a,J;a0:K$4,H,G;E	G,G;A(J)(G),H;K	H,I,I;A	I,(J)(G);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn37904(SB),$16-12
D
C m+0(FP),F
C	32(F),G;C	·_consts+2696(SB),I;C(G)(I),H;C$6364136223846793005,J;At	J,H,H;K$1,H,H;C	H,(G)(I);Ak$33,H,F
A F,r0+8(FP)
O(P)

TEXT ·Fn37921(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$68,G,G;E	G,G;A	Y,(F)(G)
O(P)

TEXT ·Fn37930(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),J;K$8,G,M;E	M,M;A(I)(M),M;Q	J,M;f	a1
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn37929(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:
A F,r0+16(FP)
O(P)
a1:K$1,J,G;A	G,(I)(H);E	J,G;X(I)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn37952(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+2704(SB),H;K$52,G,J;E	J,J;A(I)(H),H;A	H,(I)(J);R	H,a0;K$48,H,H;E	H,H;A	G,(I)(H);a0:C	·_consts+2704(SB),H;A	G,(I)(H);C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn37954(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,T;A	T,80(F);V$4,M,M;E	M,M;A	I,(J)(M);C	I,H;C	G,I;C$27963360,G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn37958(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	J,(M)(T);C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn37959(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,W;A	W,80(F);V$4,T,T;E	T,T;A	H,(M)(T);C	H,J;C	I,H;C$2147483647,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),M
A	40(M),T;R	T,a0;C	Y,F
A F,r0+24(FP)
O(P)
a0:A	68a,G;A	G,80(M)
A F,r0+24(FP)
O(P)

TEXT ·Fn37993(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;K$1,F,G;A	G,84a
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn38022(SB);A 24a,F;R	F,a0;A	76a,J;AJ$1,J;w	a0;A	F,80a;C	F,G
A	l0+8(FP),I
A	84a,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	80a,F;a0:
A F,r0+16(FP)
O(P)

TEXT ·Fn37995(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37982(SB);A 32a,F
A	l0+8(FP),J
V	J,F,M;Q$0,F
A	l2+16(FP),T
t	NE,M,T,M;Q	M,T;w	ad;K	J,M,I;V	M,T,H;R	H,ac
A	l1+12(FP),J
AS	J,I,M
C	m+0(FP),F
C	32(F),T;V$1,H,W;Aa$3,M;f	ai;Aa$3,J;w	a0;Q$1,H;f	a1;a0:Q$1,H;AA	NE,H;U	ab;a1:E	J,M;X(T)(M),M;E	I,d;Z	M,(T)(d);R	M,ak;K$1,J,M;K$1,I,W;V$2,H,d;Q$2,H;AA	NE,j;Aa$3,M;f	a2;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a2:Q$2,H;f	a3;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a3:E	M,j;X(T)(j),j;E	W,c;Z	j,(T)(c);N	j,a4;C	M,J;C	W,I;C	d,W;U	ak;a4:K$2,J,M;K$2,I,W;V$3,H,d;Q$3,H;AA	NE,j;Aa$3,M;f	a5;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a5:Q$3,H;f	a6;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a6:E	M,j;X(T)(j),j;E	W,c;Z	j,(T)(c);N	j,a7;C	M,J;C	W,I;C	d,W;U	ak;a7:K$3,J,M;K$3,I,W;V$4,H,d;Q$4,H;AA	NE,j;Aa$3,M;f	a8;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a8:Q$4,H;f	a9;C	M,J;C	W,I;C	d,W;C	j,H;U	ab;a9:E	M,j;X(T)(j),j;E	W,c;Z	j,(T)(c);N	j,aa;C	M,J;C	W,I;C	d,W;U	ak;aa:V$5,H,d;K$4,I,W;K$4,J,M;Q$5,H;AA	NE,j;C	M,J;C	W,I;C	d,W;C	j,H;ab:R	H,af;E	J,H;X(T)(H),H;R	H,ai;Q$4,W;AM	ai;U	ah;ac:
A	l1+12(FP),F
U	ae;ad:
C	m+0(FP),F
A	l1+12(FP),G
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
O(P)
ae:C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
O(P)
af:E	I,I;Z	Y,(T)(I);C	J,F;U	ae;ag:C	H,W;ah:E	J,H;A(T)(H),H;C$16843008,M;V	H,M,d;AR	H,d,d;C$-2139062144,j;y	j,d,d;C$2139062144,j;AJ	j,d;f	ak;E	I,d;A	H,(T)(d);V$4,W,H;K$4,I,I;K$4,J,J;Q$3,H;AC	ag;C	H,W;ai:N	W,ak;U	af;aj:V$1,W,W;C	H,J;ak:E	J,H;X(T)(H),H;E	I,M;Z	H,(T)(M);R	H,af;K$1,I,I;K$1,J,H;Q$1,W;f	aj;C	H,J;U	af

TEXT ·Fn3815(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$164,G,M;E	M,M;C	M,64a;C$12,T;A	T,(J)(M);C$21370726,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn3910(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;N	F,a0;C	32(J),F
A	l0+8(FP),G
K$160,G,G;E	G,G;Z	Y,(F)(G);C	64a,G;C$2,I;A	I,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn3832(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$40,G,H;E	H,H;A(F)(H),J;R	J,a0;K$44,J,M;E	M,M;A	I,(F)(M);a0:K$40,I,M;E	M,M;A	J,(F)(M);K$44,I,J;E	J,J;A	G,(F)(J);A	I,(F)(H)
O(P)

TEXT ·Fn3936(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$64,G,H;E	H,H;A(I)(H),I;A	I,64a;C F,8a;A G,16a;L ·gcasmFwdFn3941(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3;A	64a,G;R	G,a0;C	32(F),H;U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(F),H;a2:K$68,G,I;E	I,I;A(H)(I),I;A	I,68a;C F,8a;A G,16a;L ·gcasmFwdFn3920(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a3;A	68a,G;N	G,a1;U	a0;a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4029(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),G;E	I,I;A(G)(I),H;E	H,J;Z(G)(J),M;K$1,H,H;A	H,(G)(I);X(G)(J),G;C$63232,I;AR	I,G,I;Q$0,M;t	LT,I,G,F
A F,r0+24(FP)
O(P)

TEXT ·Fn405(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),W;A	80(F),d;A	d,84a;V$16,d,j;A	j,80(F);V$4,d,d;E	d,d;A	H,(W)(d);C	H,J;C	Y,M;C	Y,T;C	I,H;C	G,I;C	Y,G;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn421(SB)
C	m+0(FP),W
A	40(W),d;R	d,a0
O(P)
a0:A	84a,F;A	F,80(W)
O(P)

TEXT ·Fn409(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),G;C	·_consts+16(SB),I;X(G)(I),I;N	I,a0;C	·_consts+24(SB),I;A	Y,(G)(I);C	·_consts+32(SB),I;C$172,H;A	H,(G)(I);C	·_consts+40(SB),I;C$173,H;A	H,(G)(I);C	·_consts+48(SB),I;C$174,H;A	H,(G)(I);a0:C	·_consts+56(SB),I;Z	Y,(G)(I);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn412(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;K$28,G,I;E	I,I;C	Y,(F)(I);K$24,G,I;E	I,I;A	Y,(F)(I);K$16,G,I;E	I,I;A	Y,(F)(I);K$8,G,I;E	I,I;A	Y,(F)(I);K$36,G,I;E	I,I;C	Y,(F)(I);K$44,G,G;E	G,G;A	Y,(F)(G)
O(P)

TEXT ·Fn4121(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$84,G,J;E	J,J;A(H)(J),G;C$124,I;C F,8a;S(G,I),16a;L ·Fn3780(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;R	F,a2;A	F,100a;C	F,G
A	l0+8(FP),I
C$2751,J;C$2752,M;C	Y,T;C	Y,W;C	H,F;C$2750,H;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;A W,40a;L ·gcasmFwdFn3931(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;R	d,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	100a,F;a2:
A F,r0+16(FP)
O(P)

TEXT ·Fn4124(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$84,G,J;E	J,J;A(H)(J),G;C$72,I;C F,8a;S(G,I),16a;L ·Fn3780(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a0;C	32(H),G;K$52,F,I;E	I,I;C$16,H;A	H,(G)(I);K$44,F,I;E	I,I;C$10,H;A	H,(G)(I)
A	l0+8(FP),I
K$16,I,I;E	I,I;A(G)(I),I;K$16,F,H;E	H,H;A	I,(G)(H);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4125(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$84,G,J;E	J,J;A(H)(J),G;C$96,I;C F,8a;S(G,I),16a;L ·Fn3780(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a0;C	32(H),G;K$44,F,I;E	I,I;C$1,H;A	H,(G)(I)
A	l0+8(FP),I
K$16,I,H;E	H,H;A(G)(H),H;K$16,F,J;E	J,J;Q	H,I;t	EQ,I,H,I;A	I,(G)(J);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4134(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$84,G,J;E	J,J;A(H)(J),G;C$92,I;C F,8a;S(G,I),16a;L ·Fn3780(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;R	F,a0;C	32(H),G;K$44,F,I;E	I,I;C$1,H;A	H,(G)(I)
A	l0+8(FP),I
K$16,I,H;E	H,H;A(G)(H),H;K$16,F,J;E	J,J;Q	H,I;t	EQ,I,H,I;A	I,(G)(J);a0:
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4142(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$4,G,J;E	J,J;A(H)(J),J;Q$165,J;w	a0;C	Y,G;U	a2;a0:K$12,G,J;E	J,J;A(H)(J),J;Q$2,J;f	a1;E	I,I;A	G,(H)(I);a1:AA	EQ,G;a2:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4147(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a2
C	F,m+0(FP)
A	G,l0+8(FP)
C	32(F),I;E	G,H;C	H,64a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn4157(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H;C	64a,J;A	F,(H)(J)
A	l0+8(FP),J
K$4,J,J;E	J,J;C	J,64a;A(H)(J),G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn4261(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),H;C	64a,J;A	F,(H)(J);C	I,F
A	l0+8(FP),G
C F,8a;A G,16a;L ·Fn4330(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)
a2:
O(P)

TEXT ·Fn4264(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$60,G,H;E	H,H;A(I)(H),J;N	J,a0;C$16,J;A	J,(I)(H);a0:K$16,G,H;E	H,H;A(I)(H),H;K$8,H,H;E	H,H;A	Y,(I)(H);K$4,G,G;E	G,G;A(I)(G),G;K$144,G,G;E	G,G;C$3,H;A	H,(I)(G);C$1,F
A F,r0+16(FP)
O(P)

TEXT ·Fn4327(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+392(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn4328(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+384(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn4329(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+400(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn4330(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+408(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty4(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I);C	Y,F
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn4337(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a3
C	F,m+0(FP)
C	32(F),H;K$12,G,J;E	J,J;A(H)(J),H;R	H,a0
A	G,l0+8(FP)
A	I,l1+12(FP)
C	J,64a;C	H,G;C F,8a;A G,16a;L ·Fn4330(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a2;C	32(I),H;C	64a,J;A	F,(H)(J);C	I,F
A	l0+8(FP),G
A	l1+12(FP),I
a0:R	I,a1;C F,8a;A G,16a;L ·Fn4330(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;N	I,a2;C	F,G;a1:C	G,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn440(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;N	J,a1;C	·_consts+64(SB),J;A(H)(J),J;R	J,a0;C$27964156,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11609(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
O(P)
a0:K$8,I,F;E	F,F;C$1,G;A	G,(H)(F)
O(P)
a1:C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn4451(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$9,G,H;E	H,H;X(I)(H),H;R	H,a0;E	G,H;A(I)(H),J;E	J,J;A(I)(J),M;V$1,M,T;A	T,(I)(J);Q$1,M;f	a0
C	F,m+0(FP)
A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn4518(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:C	·_consts+416(SB),F;A(H)(F),F;K$92,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn462(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;A	80(F),J;A	J,60a;V$16,J,M;A	M,80(F);V$4,J,M;E	M,M;C	M,64a;A	Y,(H)(M);V$4,J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn459(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:C	32(H),G;C	64a,I;A(G)(I),F;A	60a,G;A	G,80(H)
A F,r0+16(FP)
O(P)

TEXT ·Fn4747(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$24,I,H;E	H,H;K$16,I,M;E	M,M;A(J)(M),M;n	56(F),(T,W);A(J)(H),I;l	W,M;AB	a3;K	M<<4,T,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn4860(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;K$16,I,J;E	J,J;A(H)(J),H;R	H,a0
C	F,m+0(FP)
K$20,I,G;C$8508919,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;R	F,a0
C	m+0(FP),F
C	Y,G;C$8192,I;C$8595235,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn10898(SB)
C	m+0(FP),M
A	40(M),M;N	M,a1;a0:C$-1,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn4885(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),I;A	I,64a;V$16,I,H;A	H,80(F);V$4,I,G;A	G,68a;C F,8a;A G,16a;L ·gcasmFwdFn4889(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J;A	64a,M;V$4,M,M;E	M,M;A(J)(M),H
A	l0+8(FP),G
A	l1+12(FP),I
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn4891(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;A	68a,G;C F,8a;A G,16a;L ·Fn4890(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:A	64a,F;A	F,80(I)
O(P)

TEXT ·Fn4890(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;C	·_consts+424(SB),H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a0
C	F,m+0(FP)
E	G,H;C	H,48a;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	48a,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn11459(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn5021(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	H,a0;C$-1,F;U	a1;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
C$8192,G;C$9041281,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13870(SB)
C	m+0(FP),J
A	40(J),M;N	M,a2;C	32(J),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;C$101009,H;C	H,(G)(I);C	Y,F;a1:
A F,r0+24(FP)
O(P)
a2:C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn5089(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,J;A	J,80(F);E	J,T;A	H,(M)(T);C$8635152,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn5024(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn5104(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);K$8,G,H;E	H,H;A(J)(H),H;K$12,H,H;E	H,H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;C$1,I;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1
O(P)
a1:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn5129(SB),$16-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),G;K$20,I,I;U	a1;a0:C	H,I;a1:K$1,I,H;E	I,J;Z(G)(J),J;y$255,J,M;Q$32,M;f	a2;C	H,I;U	a1;a2:V$14,J,T;AJ$6,T;AC	a0;Q$43,M;f	a3;C$1,F;U	a4;a3:Q$45,M;f	a5;C	Y,F;a4:E	H,M;Z(G)(M),J;U	a6;a5:C	I,H;C$1,F;a6:V$48,J,I;Q$9,I;AC	a7;K$1,H,H;C	Y,J;U	ac;a7:C	Y,I;a8:C	Y,H;V	I,H,H;Q$0,F;t	NE,H,I,I;C$65535,H;l	H,I;AC	a9;C	·_consts+432(SB),H;AQ	I,(G)(H);C	Y,F;U	aa;a9:C$-1,F;aa:
A F,r0+32(FP)
O(P)
ab:K$1,H,H;C	I,J;C	M,I;ac:K	J,J,J;K	J<<2,J,J;E	H,M;Z(G)(M),M;V$48,M,M;E	I,I;V	I,J,I;Q$10,M;AM	ab;U	a8

TEXT ·Fn5162(SB),$80-12
D
C m+0(FP),F
C F,8a;L ·gcasmFwdFn11451(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,68a;C	Y,I;C$360,H;C	F,J;C	G,F;C	J,G;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);A	68a,J;K$160,J,G
C	m+0(FP),F
C	Y,I;C$3882,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13253(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;A	68a,M;K$216,M,G;C	Y,I;C$3883,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn13253(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+8(FP)
O(P)
a1:A	68a,F
A F,r0+8(FP)
O(P)

TEXT ·Fn5203(SB),$48-8
D
C m+0(FP),F
C	32(F),I;C	·_consts+440(SB),H;A(I)(H),G;R	G,a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+440(SB),H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	·_consts+440(SB),G;A	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn5222(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;C	·_consts+448(SB),M;A(J)(M),T;K$7,I,W;y$-8,W,W;K	T,W,W;A	W,(J)(M);R	I,a0;A	T,68a;C	I,H;C	G,I;C	T,G;C F,8a;S(G,I),16a;A H,24a;L Hp3(SB);A	68a,T;a0:C	T,F
A F,r0+16(FP)
O(P)

TEXT ·Fn5226(SB),$112-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,100a;V$16,M,H;A	H,80(F);V$8,M,M;E	M,M;C$13,T;A	T,(J)(M);E	H,M;A	I,(J)(M);E	G,J;ROR$3,J,I;C$27990280,G;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn13300(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	100a,F;A	F,80(J)
O(P)

TEXT ·Fn5231(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;n	·_consts+456(SB),(H,J);s(I)(H),F0;A(I)(J),H;K$12,H,H;E	H,H;A(I)(H),H;C	·_consts+472(SB),J;C(I)(J),I;E	H,H;Az	H,F1;Az	I,F2;Am	F2,F1,F1;AP	F1,F0;AC	a0
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn5232(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn5252(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),G;C$8958481,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F;N	F,a0
C	m+0(FP),G
C	32(G),G
A	l0+8(FP),I
K$40,I,H;E	H,H;A	Y,(G)(H);K$28,I,H;E	H,H;C	Y,(G)(H);K$20,I,I;E	I,I;A	Y,(G)(I);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn5254(SB),$80-8
D
C m+0(FP),F
C	32(F),J;C	·_consts+480(SB),M;A(J)(M),G;R	G,a0;C	·_consts+488(SB),M;A(J)(M),H;R	H,a0;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L Hp5(SB);a0:
O(P)

TEXT ·Fn5286(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466630,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn5451(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;R	I,a0;C	I,G;U	a1;a0:C	G,J;C	I,G;C	J,I;a1:C	32(F),J;K$4,I,M;E	M,M;A(J)(M),M;R	G,a2;C$12,G;U	a3;a2:C$8,G;a3:K	G,M,M;K$8,M,T;E	T,T;A(J)(T),J;R	J,a4
C	F,m+0(FP)
A	H,l2+16(FP)
A	M,68a;E	J,I;C	H,G;C F,8a;A G,16a;C I,24a;L ·Fn11565(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C	32(F),H;A	68a,J;K$12,J,J;E	J,J;A(H)(J),I
A	l2+16(FP),G
C F,8a;S(G,I),16a;L ·gcasmFwdFn11571(SB)
C	m+0(FP),H
A	40(H),H;N	H,a5;a4:
O(P)
a5:
O(P)

TEXT ·Fn5545(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),T;K$4,G,W;E	W,W;A(T)(W),W;E	W,W;A(T)(W),G;C$9192587,I;C	Y,H;C	Y,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn22904(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;N	W,a0;R	F,a2;A	F,100a;C	T,F
A	l0+8(FP),G
C	Y,I;C$9124219,H;C$277,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn5529(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	100a,F;a2:Q$0,F;AA	EQ,F
A F,r0+16(FP)
O(P)

TEXT ·Fn5546(SB),$112-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),T;K$4,G,W;E	W,W;A(T)(W),W;E	W,W;A(T)(W),G;C$9269103,I;C	Y,H;C	Y,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn22904(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;N	W,a0;R	F,a2;A	F,100a;C	T,F
A	l0+8(FP),G
C	Y,I;C$9124219,H;C$288,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn5529(SB)
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:A	100a,F;a2:Q$0,F;AA	EQ,F
A F,r0+16(FP)
O(P)

TEXT ·Fn5706(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$24,G,M;E	M,M;A(J)(M),M;K$20,M,G;K$16,M,M;E	M,M;K$24,I,T;E	T,T;A(J)(T),T;K$20,T,I;K$16,T,T;E	T,T;A(J)(M),M;A(J)(T),J;Q	G,I;f	a0;C	Y,F;U	a1;a0:A	M,68a;A	J,64a;Q	M,J;t	HI,M,J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn37983(SB);A 32a,F;A	64a,J;A	68a,M;Q	M,J;N	F,a1;AA	HI,G;AA	LO,I;V	G,I,F;a1:Q$0,F;AA	GT,G;AA	LT,I;V	I,G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn571(SB),$48-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A	80(F),J;A	96(F),M;V	M,J,M;Q$65536,M;AE	a0;L Hp35(SB);U	a4;a0:V$32,J,J;A	J,80(F);n	56(F),(J,M);A	G,T;l	M,T;AB	a3;K	T<<4,J,J;n(J),(J,r);C	Ty2(SB),G;l	G,J;f	a2
C	F,m+0(FP)
C(r),J;C	I,G;C	H,I;L(J)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+24(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+24(FP)
O(P)
a2:C	J,F;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn5742(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$28,G,G;E	G,G;A(I)(G),G;N	G,a1;C	·_consts+496(SB),F;X(I)(F),F;N	F,a0;C	·_consts+504(SB),F;C	Y,(I)(F);a0:C	·_consts+512(SB),F;C$1,G;Z	G,(I)(F)
O(P)
a1:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a2
O(P)
a2:
O(P)

TEXT ·Fn5822(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,G;A(H)(G),G;K$268,G,G;E	G,G;AL(H)(G),J;C	J,M;AZ$7,M,a0;E	I,I;X(H)(I),I;C$65403,M;y	M,J,J;Q$0,I;C$4,I;t	EQ,I,Y,I;AR	I,J,I;AQ	I,(H)(G);a0:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn5861(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$269,G,M;E	M,M;X(J)(M),M;AW$0,M,a0;C	·_consts+520(SB),M;A(J)(M),M;K$264,G,T;E	T,T;A(J)(T),T;AU$2,T,T;K	T<<1,T,T;K	M,T,M;U	a1;a0:K$220,G,M;a1:
C	F,m+0(FP)
E	M,M;A(J)(M),G;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;C	Y,F
A F,r0+24(FP)
O(P)
a2:
A F,r0+24(FP)
O(P)

TEXT ·Fn590(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;N	F,a1;C	32(H),J;n	·_consts+72(SB),(M,T);A(J)(M),G;A(J)(T),J;C	H,F
A	l0+8(FP),I
C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18003(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn5912(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466854,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn593(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$2,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;N	F,a1;C	32(H),J;n	·_consts+72(SB),(M,T);A(J)(M),G;A(J)(T),J;C	H,F
A	l0+8(FP),I
C	J,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn18049(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn5971(SB),$112-40
D
C m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
C l2+24(FP),H
C	32(F),J;A	80(F),M;A	M,92a;V$16,M,T;A	T,80(F);V$8,M,T;E	T,T;C	T,96a;C	Y,(J)(T);V$8,M,J;C	I,G;C	H,I;C	J,H;STP(F,G),8a;C I,24a;A H,32a;L ·gcasmFwdFn5952(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
C F,r0+32(FP)
O(P)
a0:C	32(J),G;C	96a,I;C(G)(I),F;A	92a,G;A	G,80(J)
C F,r0+32(FP)
O(P)

TEXT ·Fn5987(SB),$48-12
D
C m+0(FP),F
C	32(F),G;C	·_consts+528(SB),I;X(G)(I),I;N	I,a0
C	F,m+0(FP)
C	·_consts+536(SB),I;A	Y,(G)(I);C F,8a;L ·gcasmFwdFn5958(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),G;C	·_consts+528(SB),I;C$1,H;Z	H,(G)(I);a0:C$27992992,F
A F,r0+8(FP)
O(P)
a1:C	Y,F
A F,r0+8(FP)
O(P)

TEXT ·Fn6054(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),M
V$8,M,M;E	M,M;A(J)(M),G;R	G,a1;C	M,64a;C	Y,I;C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn6490(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),I;C	64a,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn6596(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn612(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+88(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty0(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),I;L(I)
C	m+0(FP),I
A	40(I),H;R	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(I),G;K$32,G,G;A	G,80(I)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn614(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a4;a0:C	32(F),J;V$32,H,H;A	H,80(F);C	·_consts+96(SB),H;A(J)(H),H;n	56(F),(J,M);l	M,H;AB	a3;K	H<<4,J,H;n(H),(H,r);C	Ty2(SB),J;l	J,H;f	a2
C	F,m+0(FP)
C(r),H;L(H)
C	m+0(FP),H
A	40(H),J;R	J,a1;C	Y,F
A F,r0+16(FP)
O(P)
a1:A	80(H),G;K$32,G,G;A	G,80(H)
A F,r0+16(FP)
O(P)
a2:C	H,F;C	J,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn640(SB),$16-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;SMULL	I,H,I;C$4294967295,H;l	H,I;AY	a0;C	32(F),H;E	G,G;A	I,(H)(G);a0:AA	GT,F
A F,r0+24(FP)
O(P)

TEXT ·Fn6530(SB),$48-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A	80(F),T;A	96(F),W;V	W,T,W;Q$65536,W;AE	a0;L Hp35(SB);U	a4;a0:V$32,T,T;A	T,80(F);n	56(F),(T,W);A	M,d;l	W,d;AB	a3;K	d<<4,T,T;n(T),(T,r);C	Ty16(SB),W;l	W,T;f	a2
C	F,m+0(FP)
C(r),T;L(T)
C	m+0(FP),T
A	40(T),W;R	W,a1;C	Y,F
A F,r0+32(FP)
O(P)
a1:A	80(T),G;K$32,G,G;A	G,80(T)
A F,r0+32(FP)
O(P)
a2:C	T,F;C	W,G;C	Ty1(SB),I;L	Tsig(SB);a3:L	Tbnd(SB);a4:v$0;U	a4

TEXT ·Fn6555(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;K$8,G,J;E	J,J;X(H)(J),J;Q$6,J;w	a0;Q$7,J;f	a2;E	G,J;A(H)(J),G;C$4918,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13318(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1;C	Y,F
A F,r0+16(FP)
O(P)
a0:C F,8a;A G,16a;L ·gcasmFwdFn13642(SB)
C	m+0(FP),I
A	40(I),I;R	I,a2;a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn6603(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,a3
C	m+0(FP),I
C	32(I),H;K$8,F,J;E	J,J;X(H)(J),J;Q$5,J;f	a0;E	F,F;s(H)(F),F0;U	a1;a0:C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn13654(SB);s 24a,F0
C	m+0(FP),I
A	40(I),H;N	H,a2;C	32(I),H;a1:
A	l3+20(FP),F
E	F,F;s	F0,(H)(F);U	a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn6607(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,a3
C	m+0(FP),H
C	32(H),J;K$8,F,M;E	M,M;X(J)(M),M;Q$4,M;f	a0;E	F,F;C(J)(F),F;U	a1;a0:C	F,G;C	Y,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn13641(SB);C 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),J;a1:
A	l3+20(FP),G
E	G,G;C	F,(J)(G);U	a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn6608(SB),$80-24
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13251(SB);A 32a,F;R	F,a3
C	m+0(FP),H
C	32(H),J;K$8,F,M;E	M,M;X(J)(M),M;Q$4,M;f	a0;E	F,F;C(J)(F),F;U	a1;a0:C	F,G;C	Y,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn13641(SB);C 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),J;a1:
A	l3+20(FP),G
E	G,G;A	F,(J)(G);U	a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn6701(SB),$112-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C F,8a;L ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,100a;C	32(G),W;K$8,F,d;E	d,d;C$3,j;A	j,(W)(d)
A	l1+12(FP),I
C$9194607,H;C$4,J;C	F,M;C$4983,T;C	G,F
A	l0+8(FP),G
C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn6702(SB);A 40a,F
C	m+0(FP),W
A	40(W),d;N	d,a0;AJ$1,F;f	a2;C	W,F;A	100a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:
O(P)
a1:C	32(I),F
A	l1+12(FP),G
K$8,G,G;E	G,G;C$2,I;A	I,(F)(G);a2:
O(P)

TEXT ·Fn694(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn691(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),G
A	l1+12(FP),I
R	I,a2;R	F,a0;K$16,F,H;E	H,H;A(G)(H),H;U	a1;a0:C	Y,H;a1:E	I,I;A	H,(G)(I);a2:N	F,a3;C	Y,F
A F,r0+16(FP)
O(P)
a3:E	F,I;A(G)(I),F
A F,r0+16(FP)
O(P)
a4:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn7049(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;V$8,G,M;E	M,M;A(J)(M),J;R	J,a0
A	G,l0+8(FP)
C	M,64a;C	J,G;C	Y,I;C$1,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn6490(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),I;C	64a,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn6596(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn13600(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)

TEXT ·Fn7151(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$28,G,T;E	T,T;A(J)(T),G;E	H,T;V$1,M,M;A	M,(J)(T);C$9140555,I;C F,8a;S(G,I),16a;A H,24a;L ·Fn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a0
O(P)
a0:A	68a,F;A	F,80(J)
O(P)

TEXT ·Fn7341(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8724577,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn739(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn13426(SB);A 40a,F
C	m+0(FP),W
A	40(W),d;N	d,a1;C	32(W),G;C	·_consts+104(SB),I;A(G)(I),I;R	I,a0;C	·_consts+112(SB),H;A(G)(H),H;K$36,I,I;E	I,I;A	H,(G)(I);a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn7392(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;N	G,a2;C	·_consts+544(SB),G;A(H)(G),G;Q$2,G;w	a0;C$2,F;U	a1;a0:
A	I,l1+12(FP)
C F,8a;L ·gcasmFwdFn7368(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;Q$0,F;C$2,F;C$3,G;t	NE,F,G,F
A	l1+12(FP),I
a1:K$8,I,G;E	G,G;A	F,(H)(G)
O(P)
a2:C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a4;a3:
O(P)
a4:
O(P)

TEXT ·Fn740(SB),$96-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C F,8a;S(G,I),16a;S(H,J),24a;S(M,T),32a;L ·gcasmFwdFn13426(SB);A 40a,F
C	m+0(FP),W
A	40(W),d;N	d,a1;C	32(W),G;C	·_consts+104(SB),I;A(G)(I),I;R	I,a0;C	·_consts+120(SB),H;A(G)(H),H;K$40,I,I;E	I,I;A	H,(G)(I);a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn7408(SB),$80-8
D
C m+0(FP),F
C$9190769,G;C$38,I;C$1,H;C	H,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11072(SB);A 32a,F
C	m+0(FP),F
A	40(F),M;N	M,a0;C$8896590,G;C$50,I;C$1,H;C	H,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11072(SB);A 32a,F
C	m+0(FP),F
A	40(F),M;N	M,a0;C$8958494,G;C$16,I;C$1,H;C	H,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn11072(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;R	M,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn7452(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466457,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn7459(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,J;E	J,J;A(H)(J),G;C$1,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn7460(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:
O(P)
a2:C	32(H),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn7620(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;A	G,52a;E	G,H;A(I)(H),H;R	H,a0;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I;A	52a,G;a0:K$4,G,H;E	H,H;A(I)(H),I;R	I,a1;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;A	52a,G;a1:C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
O(P)
a2:
O(P)

TEXT ·Fn7629(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),G;A	G,52a;E	G,H;A(I)(H),H;R	H,a0;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;A	52a,G;a0:K$4,G,H;E	H,H;A(I)(H),I;R	I,a1;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,G;a1:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn763(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),H;K$8,H,H;E	H,H;A(I)(H),I;A	I,84a;C F,8a;A G,16a;L ·gcasmFwdFn23011(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a0;C	32(I),T;K$16,F,W;E	W,W;C(T)(W),d;K$1,d,d;C	d,(T)(W);A	84a,T;K$32,T,G;C	I,F
A	l1+12(FP),I
A	l2+16(FP),H
A	l0+8(FP),J
C$1,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn761(SB)
C	m+0(FP),T
A	40(T),T;R	T,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn7768(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8467272,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn7769(SB),$64-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),H;C$10001,J;AJ	J,G;AY	a1;C$-10001,I;V	G,I,G;Q$3,G;AC	a0;C	·_consts+552(SB),I;K	G<<2,I,G;E	G,G;A(H)(G),G;U	a4;a0:C$8646096,G;U	a4;a1:C	·_consts+560(SB),J;A(H)(J),M;N	M,a2;C$28255024,M;A	M,(H)(J);a2:Q$76,G;Ag	a3;C	Y,G;a3:C	·_consts+568(SB),J;K	G<<1,J,J;E	J,J;AL(H)(J),J;K$20,M,M;E	M,M;A(H)(M),I;C$26781896,H;K	H,J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn37851(SB);A 24a,F;C	F,G;a4:Q$0,G;C$9844351,I;t	NE,G,I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn7818(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,d;A	d,80(F);V$4,W,W;E	W,W;A	H,(T)(W);K$56,G,T;K$72,G,W;C	T,G;C	I,J;C	H,M;C	W,I;C$8661596,H;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn7819(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn7834(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),T;A	80(F),W;A	W,84a;V$16,W,d;A	d,80(F);V$4,W,W;E	W,W;A	H,(T)(W);K$56,G,T;K$72,G,W;C	T,G;C	I,J;C	H,M;C	W,I;C$8876484,H;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn7819(SB)
C	m+0(FP),T
A	40(T),W;R	W,a0
O(P)
a0:A	84a,F;A	F,80(T)
O(P)

TEXT ·Fn7873(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;K$20,M,M;A	M,(J)(T);C	Y,G;C$9085315,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn7875(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;K$20,M,M;A	M,(J)(T);C	Y,G;C$9085472,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn7876(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;K$20,M,M;A	M,(J)(T);C	Y,G;C$9085234,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn7877(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),J;A	80(F),M;A	M,68a;V$16,M,H;A	H,80(F);K$16,G,M;E	M,M;A(J)(M),M;K$4,M,M;E	M,M;A(J)(M),M;E	H,T;K$20,M,M;A	M,(J)(T);C	Y,G;C$9085391,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),M;R	M,a0;C	Y,F
A F,r0+16(FP)
O(P)
a0:A	68a,G;A	G,80(J);C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn800(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;E	G,H;A(I)(H),H;R	H,a0;K$8,H,J;E	J,J;X(I)(J),M;Q$1,M;f	a0
C	F,m+0(FP)
C	J,64a;E	H,H;A(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn22907(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	64a,G;Z	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn8052(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$56,I,G;C F,8a;A G,16a;L ·gcasmFwdFn8039(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),H;E	F,J;A(H)(J),G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn13279(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn8057(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$32,F,F;E	F,F;AL(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8060(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$28,G,M;E	M,M;A(J)(M),M;R	M,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,M;E	M,M;A(J)(M),I;V$4,I,M;E	M,M;A(J)(M),G;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn8061(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;R	M,a2;a1:
O(P)
a2:C	32(J),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$776,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn8062(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$56,I,G;C F,8a;A G,16a;L ·gcasmFwdFn8063(SB);C 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;C	F,(G)(I)
O(P)

TEXT ·Fn8082(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$16,G,H;E	H,H;A(I)(H),I;V$56,I,G;A	G,68a;C F,8a;A G,16a;L ·gcasmFwdFn8039(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),H
A	l0+8(FP),J
K$28,J,J;E	J,J;A(H)(J),J;R	J,a0;C	I,F;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:E	F,J;A(H)(J),H;C	I,F;A	68a,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn8079(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn8159(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;C$4144,G;V	G,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;y$32752,F,F;C	F,(H)(G)
O(P)

TEXT ·Fn8179(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$4088,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8182(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;C$4144,G;V	G,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;y$15,F,F;C	F,(H)(G)
O(P)

TEXT ·Fn8184(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$4092,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8225(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$24,F,F;E	F,F;A(H)(F),F;K$8,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8229(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$12,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8234(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$16,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8235(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$28,G,T;E	T,T;A(M)(T),T;R	T,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:K$16,G,T;E	T,T;A(M)(T),T;V$24,T,W;E	W,W;A(M)(W),H;V$12,T,W;E	W,W;A(M)(W),M;V$20,T,G;V$16,T,I;AS$2,M,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn8236(SB)
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn8237(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;K$28,G,T;E	T,T;A(M)(T),T;R	T,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:K$16,G,T;E	T,T;A(M)(T),T;V$24,T,W;E	W,W;A(M)(W),H;V$12,T,W;E	W,W;A(M)(W),J;V$20,T,G;V$16,T,I;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn8236(SB)
C	m+0(FP),M
A	40(M),M;R	M,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn8263(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$32,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8286(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$80,G,H;E	H,H;C(I)(H),H;AZ$63,H,a0;K$48,G,G;E	G,G;A(I)(G),G;V$32,G,G;E	G,G;C(I)(G),G;l	H,G;Ac	a0;C	Y,F;U	a1;a0:C$-1,F;a1:
A F,r0+16(FP)
O(P)

TEXT ·Fn8292(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$16,F,F;E	F,F;A(H)(F),F;K$16,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8307(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$16,F,F;E	F,F;A(H)(F),F;K$20,F,F;E	F,F;A(H)(F),G;y$-2,G,G;A	G,(H)(F);K$8,I,F;E	F,F;C$3,G;A	G,(H)(F)
O(P)

TEXT ·Fn8314(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$16,F,F;E	F,F;A(H)(F),F;K$16,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;V$1,F,F;E	F,F;C	F,(H)(G)
O(P)

TEXT ·Fn8319(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	·_consts+576(SB),J;A(H)(J),J;K$16,G,M;E	M,M;A(H)(M),I;C	J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn8320(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:
O(P)
a2:C	32(H),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn8321(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C	·_consts+584(SB),J;A(H)(J),J;K$16,G,M;E	M,M;A(H)(M),I;C	J,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn8320(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:
O(P)
a2:C	32(H),G
A	l1+12(FP),I
K$8,I,H;E	H,H;C$775,J;A	J,(G)(H);E	I,I;A	F,(G)(I)
O(P)

TEXT ·Fn8355(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$84,F,F;E	F,F;A(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn847(SB),$48-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),G;C	·_consts+128(SB),I;A	Y,(G)(I);C	·_consts+136(SB),I;X(G)(I),I;N	I,a0
C	F,m+0(FP)
n	·_consts+144(SB),(I,H);C(G)(I),I;C	I,(G)(H);C F,8a;L ·gcasmFwdFn848(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn8483(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$28,G,H;E	H,H;A(I)(H),H;N	H,a3;K$16,G,F;E	F,F;A(I)(F),F;V$68,F,G;E	G,G;V$80,F,H;E	H,H;X(I)(H),H;V$24,F,J;A(I)(G),G;AW$2,H,a1;R	G,a0;V$72,F,H;E	H,H;A(I)(H),H;K$8,H,H;C	Y,M;U	ab;a0:E	J,G;A	Y,(I)(G);U	a5;a1:R	G,a2;V$72,F,H;E	H,H;A(I)(H),H;K$8,H,H;C	Y,M;U	a7;a2:E	J,G;A	Y,(I)(G);U	a5;a3:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4
O(P)
a4:
O(P)
a5:V$32,F,F;E	F,F;C	Y,(I)(F)
O(P)
a6:K$32,H,H;a7:E	H,T;X(I)(T),T;N	T,a8;K$1,M,M;Q	M,G;f	a6;U	a9;a8:E	J,G;A	M,(I)(G);U	a5;a9:C	G,M;U	a8;aa:K$16,H,H;ab:E	H,T;X(I)(T),T;N	T,a8;K$1,M,M;Q	M,G;f	aa;U	a9

TEXT ·Fn8484(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;N	J,a2;K$16,G,F;E	F,F;A(H)(F),F;V$68,F,G;E	G,G;V$24,F,J;E	J,J;V$80,F,M;E	M,M;A(H)(G),G;A(H)(J),J;A(H)(M),M;AZ$2,M,a0;Q	G,J;AB	a7;V$72,F,T;E	T,T;A(H)(T),T;K	J<<5,T,T;K$8,T,T;U	ab;a0:Q	G,J;AB	a1;V$72,F,T;E	T,T;A(H)(T),T;K	J<<4,T,T;K$8,T,T;U	a6;a1:C$3,F;U	a4;a2:
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3
O(P)
a3:
O(P)
a4:K$8,I,G;E	G,G;Q$3,F;C$2,F;C$3,I;t	EQ,F,I,F;A	F,(H)(G)
O(P)
a5:K$16,T,T;a6:E	T,W;X(H)(W),W;N	W,a7;K$1,J,J;Q	J,G;f	a5;C$3,F;U	a4;a7:Q	G,J;C$3,G;C$2,T;t	HS,G,T,W;AW$2,M,a8;C	W,F;U	a4;a8:AM	a9;C	W,F;U	a4;a9:V$72,F,M;E	M,M;A(H)(M),M;K	J<<5,M,J;K$24,J,J;E	J,J;A(H)(J),J;Q$0,J;C$1,J;t	NE,J,T,F;U	a4;aa:K$32,T,T;ab:E	T,W;X(H)(W),W;N	W,a7;K$1,J,J;Q	J,G;f	aa;C$3,F;U	a4

TEXT ·Fn8496(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$16,F,F;E	F,F;C(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8501(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:K$16,G,F;E	F,F;A(H)(F),F;V$64,F,F;E	F,F;E(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;C	F,(H)(G)
O(P)

TEXT ·Fn8737(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:C	·_consts+592(SB),F;AL(H)(F),F;K$8,I,G;E	G,G;C$4,J;A	J,(H)(G);E	I,G;y$1,F,F;C	F,(H)(G)
O(P)

TEXT ·Fn8847(SB),$80-12
D
C m+0(FP),F
A	80(F),G;A	G,60a;V$16,G,G;A	G,68a;A	G,80(F);C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,64a;C	32(G),H;A	60a,J;V$8,J,J;E	J,J;C$1,M;A	M,(H)(J);A	68a,I;C	F,H;C	G,F;C	H,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn13302(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;R	J,a1;a0:C	Y,F
A F,r0+8(FP)
O(P)
a1:A	60a,G;A	G,80(H);A	64a,F
A F,r0+8(FP)
O(P)

TEXT ·Fn8897(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$32,G,H;E	H,H;A(I)(H),H;R	H,a0;K$12,G,H;E	H,H;A(I)(H),H;R	H,a0;K$36,G,J;E	J,J;X(I)(J),I;Q$1,I;w	a2
C	F,m+0(FP)
C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)
a2:C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn8904(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$28,G,H;E	H,H;A(I)(H),H;R	H,a0;K$12,G,H;E	H,H;A(I)(H),H;R	H,a0;K$32,G,J;E	J,J;X(I)(J),I;Q$1,I;w	a2
C	F,m+0(FP)
C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)
a2:C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn8908(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$8,G,H;E	H,H;A(I)(H),G;R	G,a0;K$16,G,H;E	H,H;X(I)(H),I;Q$1,I;w	a2
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)
a2:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn8912(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a0;C	32(F),I;K$8,G,H;E	H,H;A(I)(H),G;R	G,a0;K$8,G,H;E	H,H;X(I)(H),I;Q$1,I;w	a2
C	F,m+0(FP)
C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
O(P)
a1:
O(P)
a2:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
O(P)

TEXT ·Fn8946(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
C F,8a;L ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),J
A	l1+12(FP),H
K$8,H,M;E	M,M;C$775,T;A	T,(J)(M);E	H,M;A	F,(J)(M);C	G,F;C$28087216,G;C$7257,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13523(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn8979(SB),$112-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
Z(F),q;R	G,a0;C	32(F),J;E	G,M;A(J)(M),G;R	G,a0
C	F,m+0(FP)
C	M,96a;E	I,I;C$1,H;C F,8a;A G,16a;C I,24a;A H,32a;L ·gcasmFwdFn11225(SB);A 40a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;R	F,a0;C	32(J),F;C	96a,G;A	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn9013(SB),$64-8
D
C m+0(FP),F
C	32(F),H;C	·_consts+600(SB),J;A(H)(J),H;N	H,a1
C	F,m+0(FP)
C$9782698,G;C$11,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),H;C	·_consts+600(SB),J;A(H)(J),H;N	H,a1;C$9783798,G;C$9,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),H
A	40(H),H;R	H,a1;a0:
O(P)
a1:
O(P)

TEXT ·Fn9030(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,J;E	J,J;A(H)(J),J;R	J,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:
A	I,l1+12(FP)
K$16,G,I;E	I,I;A(H)(I),I;V$8,I,I;E	I,I;A(H)(I),I;V$2,I,G;C F,8a;A G,16a;L ·gcasmFwdFn11102(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a2;a1:
O(P)
a2:C	32(I),G
A	l1+12(FP),I
K$8,I,I;E	I,I;Q$0,F;C$3,F;C$2,H;t	NE,F,H,F;A	F,(G)(I)
O(P)

TEXT ·Fn9062(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),G;R	G,a2
C	F,m+0(FP)
C	H,48a;E	G,J;A(I)(J),I;R	I,a0;A	G,44a;C	I,G;C F,8a;A G,16a;L ·Fn13499(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;A	44a,G;a0:C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),H;N	H,a1;C	32(I),F;C	48a,G;A	Y,(F)(G);U	a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn9107(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$28,G,M;E	M,M;A(J)(M),J;Q$2,J;w	a0;C$2,G;C	G,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$1,G;C	Y,I;C	Y,H;C	Y,J;C	Y,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn11503(SB)
C	m+0(FP),T
A	40(T),T;N	T,a1
O(P)
a0:K$48,G,J;K$64,G,H;C	I,G;C	J,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13662(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn9152(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$28,G,G;E	G,G;A(H)(G),G;R	G,a1;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:
A	I,l1+12(FP)
C F,8a;L ·gcasmFwdFn14000(SB);A 16a,F
C	m+0(FP),G
C	32(G),G;AW$31,F,a2
A	l1+12(FP),F
K$8,F,F;E	F,F;C$2,I;A	I,(G)(F)
O(P)
a2:
A	l1+12(FP),I
K$8,I,H;E	H,H;C$4,J;A	J,(G)(H);E	I,I;E	F,F;C	F,(G)(I)
O(P)

TEXT ·Fn922(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;E	G,T;Z	Y,(M)(T);K$20,G,T;E	T,T;A(M)(T),T;K$12,G,W;E	W,W;A(M)(W),W;V$8,T,d;E	d,d;A(M)(d),d;Q	W,d;w	a0;C	·_consts+160(SB),T;C$28,W;A	W,(M)(T);C$-1,G;U	a1;a0:V$24,T,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	Y,G;a1:AW$31,G,a2;C	Y,G;C$2,I;C$9060049,H;C	Y,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn10898(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3;a2:
O(P)
a3:
O(P)

TEXT ·Fn925(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$4,G,H;E	H,H;A(I)(H),H;R	H,a0
A	G,l0+8(FP)
U	a3;a0:C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
O(P)
a1:
O(P)
a2:C	32(F),I;C	G,H;a3:K$16,H,J;E	J,J;A(I)(J),I;A	I,52a;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;A	52a,G;N	G,a2
A	l0+8(FP),G
U	a0

TEXT ·Fn926(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C F,8a;L ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,68a;C	32(G),I;K$8,F,H;E	H,H;A	Y,(I)(H);K$4,F,H;E	H,H
A	l0+8(FP),J
Q$0,J;C$10,M;t	NE,J,M,J;A	J,(I)(H);AU$2,J,I;C	G,F;C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),I
A	40(I),H;R	H,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	32(I),G;A	68a,I;E	I,H;A	F,(G)(H);C	I,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9452(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),T;E	H,W;A(T)(W),H;C	Y,J;C$1,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn9453(SB)
C	m+0(FP),T
A	40(T),W;N	W,a1;C	32(T),F
A	l0+8(FP),G
E	G,G;A(F)(G),G;R	G,a0;K$16,G,I;E	I,I;A(F)(I),I;K	I,G,G;K$20,G,G;E	G,G;Z	Y,(F)(G);a0:
O(P)
a1:
O(P)

TEXT ·Fn9465(SB),$48-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),I;K$28,G,G;E	G,G;A(I)(G),G;R	G,a1
C	F,m+0(FP)
C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;R	G,a0
O(P)
a0:
O(P)
a1:C	·_consts+608(SB),F;A(I)(F),F;K$140,F,G;E	G,G;A(I)(G),G;K$144,F,H;E	H,H;A	G,(I)(H);K$8,F,G;E	G,G;A(I)(G),G;K$12,F,F;E	F,F;A	G,(I)(F)
O(P)

TEXT ·Fn9483(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466748,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn9494(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466614,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn9503(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8466598,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn9515(SB),$80-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),M;A	80(F),T;A	T,68a;V$16,T,J;A	J,80(F);E	J,T;A	G,(M)(T);C	Y,G;C$1,I;C$9523011,H;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn10898(SB)
C	m+0(FP),M
A	40(M),T;R	T,a0
O(P)
a0:A	68a,F;A	F,80(M)
O(P)

TEXT ·Fn9522(SB),$96-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),T;C	·_consts+616(SB),W;X(T)(W),T;Q$1,T;f	a1
C	F,m+0(FP)
C$8663296,G;C$14,I;C$7388,H;C	Y,J;C$112,M;C F,8a;S(G,I),16a;S(H,J),24a;A M,32a;L ·gcasmFwdFn10974(SB);A 40a,F
C	m+0(FP),T
A	40(T),W;N	W,a0;R	F,a1;C	F,G;C	T,F;C F,8a;A G,16a;L ·gcasmFwdFn10975(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9573(SB),$64-12
D
C m+0(FP),F
A l0+8(FP),G
A	80(F),G;A	G,48a;V$16,G,G;A	G,52a;A	G,80(F);C F,8a;L ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	48a,J;V$12,J,J;E	J,J;C$9066992,M;A	M,(H)(J);A	52a,I;E	I,J;C$8467302,M;A	M,(H)(J);C$2,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C F,8a;L ·gcasmFwdFn9008(SB)
C	m+0(FP),G
A	40(G),I;R	I,a1;a0:
O(P)
a1:A	48a,F;A	F,80(G)
O(P)

TEXT ·Fn9604(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$28,G,M;E	M,M;A(J)(M),M;R	M,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:K$16,G,M;E	M,M;A(J)(M),M;V$4,M,M;E	M,M;A(J)(M),G;C	I,H;C$1,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9677(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;AJ$1,F;f	a2;C	J,F;C	Y,G;C$9027041,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn9605(SB),$80-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),J;K$28,G,M;E	M,M;A(J)(M),M;R	M,a0;C F,8a;L ·gcasmFwdFn11501(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
O(P)
a0:K$16,G,M;E	M,M;A(J)(M),M;V$4,M,M;E	M,M;A(J)(M),G;C	I,H;C	Y,I;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9677(SB);A 32a,F
C	m+0(FP),J
A	40(J),M;N	M,a1;AJ$1,F;f	a2;C	J,F;C	Y,G;C$9027041,I;C	Y,H;C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;R	J,a2;a1:
O(P)
a2:
O(P)

TEXT ·Fn9686(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;C$1,G;C$176,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,68a;C	32(H),J;K$172,F,M;E	M,M;Z	Y,(J)(M);C	F,G
A	l0+8(FP),I
C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn9752(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;R	F,a2;C	H,F;A	68a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;R	I,a1;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	Y,F
A F,r0+16(FP)
O(P)
a2:A	68a,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9743(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
Z(F),q;R	G,a3;C	32(F),I;K$16,G,H;E	H,H;A(I)(H),H;R	H,a0;C$1,G;U	a2;a0:K$24,G,H;E	H,H;A(I)(H),H;R	H,a1;C$1,G;U	a2;a1:K$28,G,G;E	G,G;A(I)(G),G;Q$0,G;AA	NE,G;a2:C	G,F
A F,r0+16(FP)
O(P)
a3:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9762(SB),$64-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
Z(F),q;UMULL	J,H,J;R	H,a0;Ak$32,J,H;CBNZ	H,a1;a0:C	I,G;C	J,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38025(SB);A 24a,F
A F,r0+24(FP)
O(P)
a1:C	32(F),G;C	·_consts+160(SB),I;C$48,H;A	H,(G)(I);C	Y,F
A F,r0+24(FP)
O(P)

TEXT ·Fn9770(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),M;C	·_consts+624(SB),T;A(M)(T),T;N	T,a0;C	Y,M;U	a4;a0:C	·_consts+632(SB),T;A(M)(T),T;N	T,a1;C	Y,M;U	a4;a1:C	·_consts+640(SB),T;A(M)(T),T;N	T,a2;C	Y,M;U	a4;a2:C	·_consts+648(SB),T;A(M)(T),T;N	T,a3;C	Y,M;U	a4;a3:C	·_consts+656(SB),T;A(M)(T),M;Q$0,M;AA	NE,M;a4:Q$1,M;w	a5;C$10,F;U	a6;a5:
C	F,m+0(FP)
C	Y,H;C$23633176,J;C F,8a;S(G,I),16a;S(H,J),24a;L ·gcasmFwdFn9765(SB);A 32a,F
C	m+0(FP),M
A	40(M),M;N	M,a7;a6:
A F,r0+16(FP)
O(P)
a7:C	Y,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9825(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082236,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082236,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9826(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082268,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082268,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9827(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082252,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082252,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9828(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082204,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082204,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9829(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082220,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082220,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9830(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082284,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082284,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9831(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082188,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082188,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9832(SB),$80-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
Z(F),q;C$28082300,G;C	Y,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0
A	l1+12(FP),G
R	G,a2;C	32(F),H;K$16,G,J;E	J,J;A(H)(J),I;K$20,G,G;C F,8a;S(G,I),16a;L ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a0;A	F,64a;C	F,G;C$9510910,I;C	H,F;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;R	F,a1;U	a3;a0:C	Y,F
A F,r0+32(FP)
O(P)
a1:
C	m+0(FP),F
A	64a,G;C F,8a;A G,16a;L ·gcasmFwdFn11415(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;a2:C	Y,F
A F,r0+32(FP)
O(P)
a3:A	F,68a;C	F,G
C	m+0(FP),F
C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,G;C	G,J;U	a5;a4:C	M,G;a5:K$1,G,M;E	G,T;X(H)(T),T;Q$9,T;f	a6;C	M,G;U	a5;a6:Q$32,T;w	a4;K	F,J,J;V$1,J,T;Q	T,G;AM	a9;a7:E	J,J;Z	Y,(H)(J);C	I,F;C F,8a;A G,16a;L ·Fn37993(SB);A 24a,F;C$28082300,G;C	Y,I;C	F,H
C	m+0(FP),F
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn9923(SB);A 32a,F
C	m+0(FP),F
C	Y,G;C$9510910,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn38007(SB);A 24a,F;N	F,a3;U	a1;a8:C	J,T;a9:E	T,J;X(H)(J),J;Q$32,J;AA	NE,W;Q$9,J;AA	NE,J;Aa	J,W;f	aa;V$1,T,J;Q	J,G;AM	a8;C	M,J;U	a7;aa:K$1,T,J;U	a7

TEXT ·Fn9843(SB),$64-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A	80(F),H;A	96(F),J;V	J,H,J;Q$65536,J;AE	a0;L Hp35(SB);U	a5;a0:
C	F,m+0(FP)
A	G,l0+8(FP)
A	I,l1+12(FP)
V$32,H,G;A	G,80(F);C F,8a;L ·gcasmFwdFn10175(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),H;C	·_consts+664(SB),J;A(H)(J),H;n	56(F),(J,M);l	M,H;AB	a4;K	H<<4,J,H;n(H),(H,r);C	Ty3(SB),G;l	G,H;f	a3;C(r),H
A	l0+8(FP),G
A	l1+12(FP),I
L(H)
C	m+0(FP),H
A	40(H),J;R	J,a2;a1:
O(P)
a2:A	80(H),F;K$32,F,F;A	F,80(H)
O(P)
a3:C	H,F;C	Ty1(SB),I;L	Tsig(SB);a4:L	Tbnd(SB);a5:U	a5

TEXT ·Fn9855(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$72,G,M;E	M,M;A(J)(M),J;N	J,a0;C	Y,F;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,76a;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;R	F,a1
A	l2+16(FP),J
E	J,M;X(H)(M),M;A	76a,T;K$20,T,T;R	M,a5;K$1,J,J;V$1,F,W;U	a8;a1:C	Y,F;a2:R	F,a3;C	Y,F;U	a4;a3:
A	l1+12(FP),G
E	G,G;Z	Y,(H)(G);C$1,F;a4:
A F,r0+24(FP)
O(P)
a5:C	Y,F;a6:A	T,92a;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),I;A	92a,H;E	H,H;X(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,I;V	F,I,F;U	a2;a7:K$1,J,J;V$1,W,W;a8:E	T,d;X(H)(d),d;R	d,ac;R	W,ab;Q	d,M;w	a9;A	T,100a;A	d,80a;A	J,88a;A	M,96a;A	W,84a;C	I,F;C	M,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,72a
C	m+0(FP),F
A	80a,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	72a,I;Q	I,F;f	aa
C	m+0(FP),F
C	32(F),H;C	F,I;A	88a,J;A	100a,T;A	84a,W;a9:E	J,M;X(H)(M),M;K$1,T,T;N	M,a7;U	a5;aa:
C	m+0(FP),I
A	96a,F;A	100a,T;U	a6;ab:C	M,F;U	a6;ac:C	M,F;U	a6

TEXT ·Fn9856(SB),$112-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
C	32(F),J;K$72,G,M;E	M,M;A(J)(M),J;N	J,a0;C	Y,F;U	a4;a0:
C	F,m+0(FP)
A	I,l1+12(FP)
A	H,l2+16(FP)
A	J,76a;C	H,G;C F,8a;A G,16a;L ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;R	F,a1
A	l2+16(FP),J
E	J,M;X(H)(M),M;A	76a,T;K$20,T,T;R	M,a5;K$1,J,J;V$1,F,W;U	a8;a1:C	Y,F;a2:R	F,a3;C	Y,F;U	a4;a3:
A	l1+12(FP),G
E	G,G;C$1,I;Z	I,(H)(G);C$1,F;a4:
A F,r0+24(FP)
O(P)
a5:C	Y,F;a6:A	T,92a;C	F,G;C	I,F;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),I;A	92a,H;E	H,H;X(I)(H),G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F
C	m+0(FP),I
C	32(I),H;A	68a,I;V	F,I,F;U	a2;a7:K$1,J,J;V$1,W,W;a8:E	T,d;X(H)(d),d;R	d,ac;R	W,ab;Q	d,M;w	a9;A	T,100a;A	d,80a;A	J,88a;A	M,96a;A	W,84a;C	I,F;C	M,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	F,72a
C	m+0(FP),F
A	80a,G;C F,8a;A G,16a;L ·gcasmFwdFn37838(SB);A 24a,F;A	72a,I;Q	I,F;f	aa
C	m+0(FP),F
C	32(F),H;C	F,I;A	88a,J;A	100a,T;A	84a,W;a9:E	J,M;X(H)(M),M;K$1,T,T;N	M,a7;U	a5;aa:
C	m+0(FP),I
A	96a,F;A	100a,T;U	a6;ab:C	M,F;U	a6;ac:C	M,F;U	a6

TEXT ·Fn989(SB),$80-28
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
Z(F),q;Q$18,H;f	a2;C	32(F),H;V$8,G,G;E	G,G;A(H)(G),G;C	·_consts+168(SB),J;A(H)(J),J;Q	G,J;w	a1;E	G,J;A(H)(J),J;K$4,G,M;E	M,M;A(H)(M),M;K	M,J,J;R	J,a0;K$8,G,G;E	G,G;A(H)(G),G;V$1,J,J;U	a6;a0:C$1,F;U	a4;a1:C$1,F;U	a4;a2:
C	F,m+0(FP)
C F,8a;S(G,I),16a;A H,24a;L ·gcasmFwdFn13564(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;R	J,a3;C	Y,F
A F,r0+24(FP)
O(P)
a3:
A F,r0+24(FP)
O(P)
a4:K$8,I,G;E	G,G;Q$0,F;C$2,I;C$3,J;t	NE,I,J,I;A	I,(H)(G);C	Y,F
A F,r0+24(FP)
O(P)
a5:K$1,G,G;V$1,J,J;a6:E	G,M;X(H)(M),M;Q$0,M;AA	EQ,T;N	M,a7;N	J,a5;C	T,F;U	a4;a7:C	T,F;U	a4

TEXT ·Fn993(SB),$64-36
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
A l2+16(FP),H
A l3+20(FP),J
A l4+24(FP),M
A l5+28(FP),T
C	32(F),H;E	G,J;A(H)(J),H;C	I,G;C	H,I;C F,8a;S(G,I),16a;L ·gcasmFwdFn13420(SB);C 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C$2147483647,G;l	G,F;AC	a0;C	32(H),G
A	l2+16(FP),I
A	l3+20(FP),H
K	H,I,I;E	I,I;A	F,(G)(I);C	Y,F;U	a1;a0:C$-1,F;a1:
A F,r0+32(FP)
O(P)
a2:C	Y,F
A F,r0+32(FP)
O(P)

TEXT ·Fn9938(SB),$16-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;E	G,J;A(H)(J),J;Q	J,I;AB	a0;K$4,G,G;E	G,G;A(H)(G),G;E	I,J;K	J>>3,G,G;E	G,G;X(H)(G),G;y$7,I,I;C$1,H;AU	I,H,I;y	G,I,G;U	a1;a0:C	Y,G;a1:C	G,F
A F,r0+16(FP)
O(P)

TEXT ·Fn9950(SB),$16-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),F;E	G,I;A(F)(I),H;Q$2,H;AM	a0;V$2,H,J;A	J,(F)(I);K$8,G,G;E	G,G;A(F)(G),G;K	G,H,G;V$2,G,G;E	G,G;Z	Y,(F)(G);a0:
O(P)

TEXT ·Fn9957(SB),$48-12
D
C m+0(FP),F
A l0+8(FP),G
C	32(F),I;K$12,G,H;E	H,H;A(I)(H),J;V$1,J,M;A	M,(I)(H);Q$1,J;f	a1;K$8,G,H;E	H,H;A(I)(H),I;R	I,a0
C	F,m+0(FP)
A	G,l0+8(FP)
C	I,G;C F,8a;A G,16a;L ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),G
a0:C F,8a;A G,16a;L ·gcasmFwdFn38023(SB);a1:
O(P)

TEXT ·Fn9993(SB),$80-20
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),H;K$8,G,J;E	J,J;A(H)(J),J;R	J,a0
C	F,m+0(FP)
A	I,l1+12(FP)
U	a2;a0:C	Y,F
A F,r0+16(FP)
O(P)
a1:C	H,F
A	l1+12(FP),I
C	J,H;C	M,J;a2:A	J,68a;E	J,J;A(H)(J),G;C F,8a;S(G,I),16a;L ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),H
C	32(H),J;R	F,a3;A	68a,M;K$12,M,M;E	M,M;A(J)(M),M;N	M,a1;U	a0;a3:A	68a,G;K$8,G,G;E	G,G;A(J)(G),F
A F,r0+16(FP)
O(P)

TEXT ·Fn9994(SB),$16-16
D
C m+0(FP),F
A l0+8(FP),G
A l1+12(FP),I
C	32(F),F;K$12,G,G;U	a1;a0:K$16,H,G;a1:E	G,G;A(F)(G),H;N	H,a0;A	I,(F)(G)
O(P)

DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f50624dd2f1a9fc+0(SB)/8,$0x3f50624dd2f1a9fc
GLOBL ·gcf64_3f50624dd2f1a9fc(SB),RODATA|NOPTR,$8
DATA ·gcf64_41124f8000000000+0(SB)/8,$0x41124f8000000000
GLOBL ·gcf64_41124f8000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_c01921fb54442d18+0(SB)/8,$0xc01921fb54442d18
GLOBL ·gcf64_c01921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_403d800000000000+0(SB)/8,$0x403d800000000000
GLOBL ·gcf64_403d800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn36445_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn36445(SB),F
C F,ret+0(FP)
O
TEXT ·Fn36446_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn36446(SB),F
C F,ret+0(FP)
O
