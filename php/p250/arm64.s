//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp2 ·gcasmH2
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

#define A MOVW
#define C MOVD
#define a (RSP)
#define D MOVWU
#define E R0
#define F R4
#define G R3
#define H ADD
#define I R1
#define J R5
#define K R2
#define L R6
#define M CBNZW
#define N NO_LOCAL_POINTERS
#define O CALL
#define P R7
#define Q CMPW
#define R JMP
#define S STPW
#define T R8
#define U R10
#define V CBZW
#define W R9
#define X SUB
#define Y R11
#define Z R30
#define c MOVBU
#define d RET
#define f ZR
#define g BNE
#define j R12
#define k MOVB
#define l BEQ
#define n R13
#define q R26
#define r R14
#define s AND
#define t CSEL
#define u MOVHU
#define v CMP
#define w LDP
#define y EOR
#define z WORD
#define AA CSET
#define AB R24
#define AC R16
#define AD MOVH
#define AE RORW
#define AF ORR
#define AG BHS
#define AH UBFX
#define AI TBZ
#define AJ FMOVD
#define AK R15
#define AL BGT
#define AM TSTW
#define AN R19
#define AO TBNZ
#define AP R17
#define AQ BHI
#define AR LSL
#define AS BGE
#define AT BLE
#define AU R27
#define AV CMNW
#define AW BLS
#define AY R20
#define AZ BLO
#define Aa HINT
#define Ac R25
#define Ad MULW
#define Af R21
#define Ag LSR
#define Ah BLT
#define Aj MADDW
#define Ak R22
#define Al R23
#define Am SBFX
#define An FMULD
#define Aq FADDD
#define Ar UBFIZ
#define As UMULH
TEXT ·Fn10326(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	a5;a0:
C	E,m+0(FP)
A	F,72a;C	32(E),J;C	J,80a;X$384,F,F;A	F,80(E);C$28085460,I;C$23768808,K;C$104,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);C	·_consts+872(SB),F;C$7929,J;C	80a,L;A	J,(L)(F);C	·_consts+880(SB),F;C$8,J;A	J,(L)(F);C	·_consts+888(SB),F;A	f,(L)(F);A	72a,F;X$376,F,I;A	I,76a
C	m+0(FP),E
C	f,K;C$376,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);C	·_consts+896(SB),F;C	80a,J;A(J)(F),F
C	m+0(FP),E
w	56(E),(J,L);v	L,F;AG	a4;H	F<<4,J,F;w(F),(F,q);C	Ty0(SB),I;v	I,F;g	a3;C(q),F;C$8658477,I;C$9,K;C$1,G;O(F)
C	m+0(FP),F
A	40(F),J;M	J,a1;C	32(F),J;A	72a,L;X$16,L,P;D	P,P;C$23647520,T;A	T,(J)(P);X$96,L,P;D	P,P;C$23768808,T;A	T,(J)(P);X$372,L,L;D	L,L;A	E,(J)(L);C	F,E;A	76a,I;C	f,K;C$536870912,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11597(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(F),I;C	·_consts+904(SB),K;A	E,(I)(K);H$292,E,K;D	K,K;C$7930,G;A	G,(I)(K);H$280,E,K;D	K,K;C$28085460,G;A	G,(I)(K);A	72a,I;A	I,80(F);C	f,E
A E,r0+16(FP)
d(Z)
a3:C	F,E;C	Ty1(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);a5:R	a5

TEXT ·Fn10404(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,68a;X$16,J,G;A	G,80(E);X$4,J,L;D	L,L;C	L,80a;A	f,(F)(L);H$28,I,L;D	L,L;A(F)(L),I;D	G,L;X$4,J,J;A	J,(F)(L);C$9602941,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;l	a5;C	32(F),K
A	l0+8(FP),G
H$16,G,G;D	G,G;A(K)(G),G;X$8,G,G;D	G,G;A(K)(G),I;V	I,a3;H$4,I,J;D	J,J;A(K)(J),J;AO$6,J,a3;D	I,L;A(K)(L),P;X$1,P,T;A	T,(K)(L);Q$1,P;g	a3;C	G,72a;AI$7,J,a0;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;C	K,F;C	G,K;C	72a,G;R	a3;a0:C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a2;a1:
d(Z)
a2:C	32(K),E;C	72a,G;C	K,F;C	E,K;a3:C	80a,E;A(K)(E),E;V	E,a4;H$4,E,I;D	I,I;c(K)(I),I;AO$6,I,a4;D	E,I;A(K)(I),J;H$1,J,J;A	J,(K)(I);a4:A	E,(K)(G)
A	l1+12(FP),E
H$8,E,E;D	E,E;C$3,I;A	I,(K)(E);a5:A	68a,E;A	E,80(F)
d(Z)

TEXT ·Fn10531(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;C	·_consts+912(SB),F;c(G)(F),G;A	G,68a;H$8,I,F;Q$0,G;t	NE,F,I,F;V	K,a0;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn11413(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;A	68a,F;Q$0,F;M	G,a1;C	32(K),I;R	a3;a0:C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;A	68a,F;Q$0,F;V	G,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(K),I;a3:V	F,ab;D	E,K
A	l0+8(FP),G
A	G,(I)(K);C	·_consts+920(SB),K;c(I)(K),K;Q$1,K;l	a4;Q$0,F;R	ab;a4:C	·_consts+928(SB),K;A(I)(K),K;Q$0,F;V	K,ab
A	l1+12(FP),J
V	J,a5;C$74,L;R	a6;a5:C$66,L;a6:V	J,a7;C$73,J;R	a8;a7:C$65,J;a8:D	K,P;A(I)(P),P;Q	P,J;l	a9;H	J<<3,K,J;H$8,J,J;D	J,J;C(I)(J),T;H$1,T,T;C	T,(I)(J);a9:Q	P,L;g	aa;Q$0,F;R	ab;aa:H	L<<3,K,K;H$8,K,K;D	K,K;C(I)(K),J;D	G,G;H	J,G,G;C	G,(I)(K);Q$0,F;ab:C$8,I;t	NE,I,f,I;Q$0,E;t	NE,I,f,I;H	I,E,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn10533(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;C	·_consts+912(SB),J;c(F)(J),F;A	F,68a;H$8,K,J;Q$0,F;t	NE,J,K,J;V	G,a0;C	J,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11492(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;A	68a,J;Q$0,J;M	F,a1;C	32(G),I;R	a3;a0:C	J,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;A	68a,J;Q$0,J;V	F,a2;a1:C	f,E
A E,r0+24(FP)
d(Z)
a2:C	32(G),I;a3:V	J,ab;D	E,K
A	l1+12(FP),G
A	G,(I)(K);C	·_consts+920(SB),K;c(I)(K),K;Q$1,K;l	a4;Q$0,J;R	ab;a4:C	·_consts+928(SB),K;A(I)(K),K;Q$0,J;V	K,ab
A	l2+16(FP),F
V	F,a5;C$76,L;R	a6;a5:C$68,L;a6:V	F,a7;C$75,F;R	a8;a7:C$67,F;a8:D	K,P;A(I)(P),P;Q	P,F;l	a9;H	F<<3,K,F;H$8,F,F;D	F,F;C(I)(F),T;H$1,T,T;C	T,(I)(F);a9:Q	P,L;g	aa;Q$0,J;R	ab;aa:H	L<<3,K,K;H$8,K,K;D	K,K;C(I)(K),F;D	G,G;H	F,G,G;C	G,(I)(K);Q$0,J;ab:C$8,I;t	NE,I,f,I;Q$0,E;t	NE,I,f,I;H	I,E,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn10537(SB),$64-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;C	·_consts+912(SB),F;c(G)(F),F;M	I,a0;C	f,E;R	a4;a0:AI$0,F,a1;X$4,I,J;D	J,J;A(G)(J),G;C$-8,J;R	a2;a1:C	f,J;C	f,G;a2:
C	E,m+0(FP)
A	K,l1+12(FP)
k	F,51a;A	G,52a;H	J,I,I;V	K,a3;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G
A	l1+12(FP),K
c	51a,F;A	52a,E;R	a4;a3:C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;M	G,ab;C	32(K),G
A	l1+12(FP),K
c	51a,F;A	52a,E;a4:AI$0,F,aa;C	·_consts+920(SB),I;c(G)(I),I;Q$1,I;g	aa;C	·_consts+928(SB),I;A(G)(I),I;V	I,aa;V	K,a5;C$80,F;R	a6;a5:C$72,F;a6:V	K,a7;C$79,K;R	a8;a7:C$71,K;a8:D	I,J;A(G)(J),J;Q	J,K;l	a9;H	K<<3,I,K;H$8,K,K;D	K,K;C(G)(K),L;H$1,L,L;C	L,(G)(K);a9:Q	J,F;l	aa;H	F<<3,I,I;H$8,I,I;D	I,I;C(G)(I),K;D	E,E;H	K,E,E;C	E,(G)(I);aa:
d(Z)
ab:
d(Z)

TEXT ·Fn10806(SB),$80-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),L;A	96(E),P;X	P,L,P;Q$65536,P;AS	a0;O Hp0(SB);R	ah;a0:C	32(E),P;X$32,L,T;A	T,80(E);D	I,T;A(P)(T),W;H$68,W,W;D	W,W;A(P)(W),P;w	56(E),(W,U);v	U,P;AG	ag;H	P<<4,W,P;w(P),(P,q);C	Ty2(SB),W;v	W,P;g	af
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	J,l4+24(FP)
A	L,52a;C	T,64a;C(q),L;C	F,K;C	J,G;O(L)
C	m+0(FP),E
A	40(E),F;M	F,a4;C	32(E),F;C	64a,J;A(F)(J),L;H$92,L,L;D	L,L;A(F)(L),L
A	l1+12(FP),P
D	P,P;C(F)(P),T;A	52a,W;X$8,W,U;D	U,U;C	T,(F)(U);w	56(E),(F,T);v	T,L;AG	ae;H	L<<4,F,F;w(F),(F,q);C	Ty0(SB),I;v	I,F;g	ad;C	P,56a;C(q),F;X$8,W,K
A	l0+8(FP),I
A	l4+24(FP),G
O(F)
C	m+0(FP),F
A	40(F),J;M	J,a4;M	E,a1;C$1,E;R	a6;a1:C	32(F),L;C	56a,P;C(L)(P),T;A	52a,W;X$16,W,U;D	U,U;C	T,(L)(U);w	56(F),(L,T);A	E,U;v	T,U;AG	ac;H	U<<4,L,L;w(L),(E,q);C	Ty3(SB),I;v	I,E;g	ab;C(q),L;X$16,W,K;C	F,E
A	l0+8(FP),I
A	l2+16(FP),G
A	l3+20(FP),F
A	l4+24(FP),J
O(L)
C	m+0(FP),L
A	40(L),P;M	P,a4;M	E,a2;C	L,F;C$1,E;R	a6;a2:C	32(L),G;C	64a,F;A(G)(F),J;H$84,J,J;D	J,J;A(G)(J),G;w	56(L),(J,P);v	P,G;AG	aa;H	G<<4,J,G;w(G),(G,q);C	Ty4(SB),I;v	I,G;g	a9;C(q),G
A	l0+8(FP),I
C	E,K;C	L,E;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a4;V	E,a3;C	G,F;C$1,E;R	a6;a3:C	32(G),J;C	64a,L;A(J)(L),L;H$100,L,L;D	L,L;A(J)(L),L;C	56a,P;C(J)(P),P;A	52a,T;X$24,T,W;D	W,W;C	P,(J)(W);w	56(G),(J,P);v	P,L;AG	a8;H	L<<4,J,J;w(J),(E,q);C	Ty5(SB),I;v	I,E;g	a7;C(q),J;X$24,T,K;C	G,E
A	l0+8(FP),I
A	l3+20(FP),G
A	l4+24(FP),F
O(J)
C	m+0(FP),J
A	40(J),L;V	L,a5;a4:C	f,E
A E,r0+32(FP)
d(Z)
a5:C	J,F;C	f,E;a6:A	52a,I;A	I,80(F)
A E,r0+32(FP)
d(Z)
a7:C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	G,E;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:C	F,E;C	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:C	P,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);ah:Aa$0;R	ah

TEXT ·Fn10871(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;D	I,J;A(F)(J),J;H$4,J,J;D	J,J;A(F)(J),I;V	I,a8
C	E,m+0(FP)
A	K,l1+12(FP)
D	K,L;C	L,120a;A(F)(L),P;V	P,a2;H$16,P,T;D	T,T;A(F)(T),T;A	T,68a;H$1,T,W;A	W,100a;H$4,K,U;D	U,U;C	U,112a;A(F)(U),Y;Q	W,Y;AQ	a0;C	J,104a;C	K,I;C	W,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13743(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a4;C	32(E),F;C	120a,K;A(F)(K),P;C	104a,J;C	K,L;A	68a,T;A	100a,W;a0:H	T,P,K;H$20,K,K;D	K,K;C$44,G;k	G,(F)(K);A(F)(L),K;A	K,84a;H$16,K,K;D	K,K;A	W,(F)(K);A(F)(J),I;A	I,92a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	68a,F;H	E,F,F;H$1,F,F;C	112a,J;A(G)(J),J;Q	F,J;AW	a1;C	120a,J;C	E,I;A	92a,L;A	100a,W;C	K,E;A	84a,K;R	a6;a1:A	92a,I;R	a3;a2:A	I,96a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	E,F;A	96a,I;a3:A	F,88a;A	I,76a;A	E,80a;C	K,E
A	l1+12(FP),I
C	F,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13743(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;V	F,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	32(E),G;C	120a,J;A(G)(J),K;H$16,K,L;D	L,L;A(G)(L),W;A	80a,I;A	88a,F;A	76a,L;a6:V	I,a7;A	F,72a;C	G,128a;H	K,W,F;H$20,F,F;C	L,K;C	I,G;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);C	128a,G;A	72a,F;C	120a,J;a7:A(G)(J),I;H$16,I,I;D	I,I;A	F,(G)(I);a8:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn10933(SB),$80-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A	80(E),J;X$16,J,P;C	32(E),T;A	P,80(E);V	K,a2;H$16,K,W;D	W,W;A(T)(W),W;Q$2,W;AL	a0;V	W,a2;g	a3;H$20,K,W;D	W,W;u(T)(W),W;C$26220,U;Q	U,W;l	a2;C$29551,U;Q	U,W;l	a2;R	a3;a0:Q$4,W;g	a1;H$20,K,W;D	W,W;A(T)(W),W;C$1718383203,U;Q	U,W;g	a3;R	a2;a1:Q$5,W;g	a3;H$20,K,W;D	W,W;A(T)(W),W;H$24,K,U;D	U,U;c(T)(U),U;C$1702390125,Y;y	W,Y,W;C$100,Y;y	U,Y,U;AF	U,W,W;M	W,a3;a2:H	G,F,I;D	I,I;A	K,(T)(I);C	f,I;R	a5;a3:Q$8,L;g	a4;C$-1,I;R	a5;a4:
C	E,m+0(FP)
A	J,68a;D	P,J;H$20,K,W;A	W,(T)(J);Q$16,L;C$2,J;C$1,L;t	EQ,J,L,K;C	f,I;C$9583843,G;C	P,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),J
A	40(J),L;M	L,a6;C	J,E;A	68a,J;C$-1,I;a5:A	J,80(E);C	I,E
A E,r0+32(FP)
d(Z)
a6:C	f,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn11246(SB),$112-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$8,I,G;D	G,G;C	G,96a;A(K)(G),K;A	K,68a;C$8785150,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	68a,I;C$8785150,K;C	E,G
C	m+0(FP),E
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13251(SB);A 32a,E;V	E,a5;A	E,80a
C	m+0(FP),K
C	32(K),G;C	96a,F;A(G)(F),I;D	I,J;A(G)(J),L;Q$2,L;AZ	a1;A	I,76a;C	J,88a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn13279(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G
A	l0+8(FP),F
H$16,F,F;D	F,F;C$775,J;A	J,(G)(F);C	96a,F;A	E,(G)(F);A	76a,F;H$4,F,F;D	F,F;c(G)(F),F;AI$6,F,a0;A	80a,E;R	a1;a0:C	88a,F;A(G)(F),J;X$1,J,J;A	J,(G)(F);A	80a,E;a1:D	E,F;A(G)(F),I;D	I,J;A(G)(J),G;Q$2,G;AZ	a3;C	F,96a;A	I,84a;C	J,88a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn13279(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G;A	80a,F;H$8,F,F;D	F,F;C$775,J;A	J,(G)(F);C	96a,F;A	E,(G)(F);A	84a,J;H$4,J,J;D	J,J;c(G)(J),J;AI$6,J,a2;C	E,I;R	a3;a2:C	88a,J;A(G)(J),L;X$1,L,L;A	L,(G)(J);A(G)(F),E;C	E,I;a3:A	I,72a;C	K,E;C$8935680,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	72a,I;C$8935680,K;C	E,G
C	m+0(FP),E
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13311(SB);A 32a,E
C	m+0(FP),K
A	40(K),K;V	K,a5;a4:
d(Z)
a5:
d(Z)

TEXT ·Fn11370(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),J;H$8,I,L;D	L,L;A(J)(L),P;M	P,a2
A	K,l1+12(FP)
C	L,80a;D	I,P;A(J)(P),T;H$4,T,W;D	W,W;A(J)(W),W;D	T,U;A(J)(U),Y;X	Y,W,j;Q$56,j;AZ	a0;H$56,Y,P;A	P,(J)(U);R	a1;a0:C	P,72a;A	T,68a;X	T,W,K;Q$72,K;C$72,G;t	LS,G,K,I;A	I,64a;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),J;H$8,E,L;D	L,L;A	68a,P;A	P,(J)(L);C	72a,L;A	E,(J)(L);H$4,E,L;D	L,L;A	64a,P;H	E,P,P;A	P,(J)(L);D	E,L;H$72,E,P;A	P,(J)(L);H$16,E,Y;C	K,E;C	80a,L;a1:A	Y,(J)(L);C	Y,I;C$16,K;C$8632,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3;C	32(E),J;C	80a,F;A(J)(F),P
A	l1+12(FP),K
A	l2+16(FP),G
a2:D	K,F;A(J)(F),K;C	P,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13284(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:
d(Z)
a4:V	E,a5;C	32(F),E
A	l2+16(FP),I
H$9,I,K;D	K,K;c(E)(K),K;V	K,a5;D	I,I;A(E)(I),I;D	I,I;A(E)(I),K;H$1,K,K;A	K,(E)(I);a5:
d(Z)

TEXT ·Fn11502(SB),$64-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),I;A	80(E),K;A	K,40a;X$32,K,K;A	K,52a;A	K,80(E);C	·_consts+640(SB),K;A(I)(K),K;H$28,K,K;D	K,K;A(I)(K),I;A	I,44a;C E,8a;O ·Fn12010(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a1;A	E,48a;C	32(I),G;A	40a,F;X$16,F,J;D	J,J;A	44a,L;A	L,(G)(J);A	52a,K;D	K,J;A	E,(G)(J);X$28,F,J;D	J,J;X$24,F,P;D	P,P;X$20,F,F;D	F,F
A	l0+8(FP),T
Q	L,T;C$8465638,L;C$8454802,W;t	HI,L,W,L
A	l1+12(FP),W
t	HI,T,W,U;Q	T,W;C$8406670,T;t	EQ,T,L,L;A	L,(G)(J);A	U,(G)(P);Q$1,U;C$9844351,J;C$8635180,L;t	EQ,J,L,J;A	J,(G)(F);C	I,E;C$8758899,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn13879(SB)
C	m+0(FP),E
A	40(E),G;M	G,a1;C	32(E),K;A	48a,I;H$4,I,G;D	G,G;A(K)(G),G;AO$6,G,a3;D	I,F;A(K)(F),J;X$1,J,L;A	L,(K)(F);Q$1,J;g	a3;AI$7,G,a0;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
R	a3;a0:C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a2;a1:
d(Z)
a2:C	K,E;a3:A	40a,I;A	I,80(E)
d(Z)

TEXT ·Fn11631(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),L;A	96(E),P;X	P,L,P;Q$65536,P;AS	a0;O Hp0(SB);R	a7;a0:
C	E,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	J,l4+24(FP)
C	32(E),K;X$32,L,G;A	G,80(E);C	·_consts+936(SB),G;H$28,F,F;s$-8,F,F;A(K)(G),J;A	J,64a;A	I,(K)(G);C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;A	E,68a;C	32(K),J;H$16,E,L;D	L,L
A	l3+20(FP),G
A	G,(J)(L);H$8,E,L;D	L,L;C	f,(J)(L);D	E,L;C	L,72a;C$94489280513,P;C	P,(J)(L);V	G,a1;C	J,80a;H$20,E,I;C	K,E
A	l2+16(FP),K
C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	68a,E
C	m+0(FP),K
A	l3+20(FP),G
C	80a,J;C	72a,L;a1:H	G,E,P;H$20,P,P;D	P,P;k	f,(J)(P)
A	l1+12(FP),I
H$20,I,P;D	P,P;A(J)(P),P;H$24,P,P;D	P,P;A(J)(P),J;w	56(K),(P,T);v	T,J;AG	a6;H	J<<4,P,J;w(J),(J,q);C	Ty6(SB),P;v	P,J;g	a5;C(q),J
A	l4+24(FP),G
C	f,F;C	E,L;C	K,E;C	L,K;O(J)
C	m+0(FP),E
A	40(E),J;M	J,a2;C	32(E),K;A	68a,I;H$4,I,G;D	G,G;c(K)(G),G;AO$6,G,a4;C	72a,G;A(K)(G),F;X$1,F,J;A	J,(K)(G);Q$1,F;g	a4;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	32(K),E;C	E,I;C	K,E;C	I,K;a4:C	·_consts+936(SB),I;A	64a,G;A	G,(K)(I);A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a5:C	J,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn1169(SB),$16-20
N
C m+0(FP),E
C l0+8(FP),I
C	32(E),K;V	I,a0;C$24595216,E;R	ag;a0:C	f,E;a1:M	E,a3;C	·_consts+408(SB),G;A(K)(G),G;H$20,G,F;D	F,F;A(K)(F),F;V	F,a2;H$8,G,J;D	J,J;H$16,G,G;D	G,G;A(K)(J),J;A(K)(G),G;C	f,E;R	a6;a2:C$9244252,E;R	a4;a3:D	E,I;A(K)(I),E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)
a5:X$1,F,F;C	L,G;a6:AI$2,J,a7;H$16,G,L;R	a8;a7:H$24,G,P;D	P,P;A(K)(P),E;H$32,G,L;a8:H$8,G,P;D	P,P;c(K)(P),P;V	P,ad;V	E,ad;D	G,G;A(K)(G),G;H$8,G,P;D	P,P;c(K)(P),P;Q$4,P;g	ad;H$20,E,P;D	P,P;c(K)(P),P;M	P,a9;C$9155547,W;C	f,P;R	ac;a9:H$21,E,T;C$9155547,W;C$7,U;R	ab;aa:H$1,T,T;X$1,U,U;ab:D	W,Y;c(K)(Y),Y;Q	Y,P;g	ac;V	Y,ac;V	U,ac;D	T,P;c(K)(P),P;H$1,W,W;M	P,aa;C	f,P;ac:D	W,T;c(K)(T),T;Q	T,P;g	ad;D	G,G;C(K)(G),G;v	G,I;l	ae;ad:Q$1,F;g	a5;C$9244252,E;R	a4;ae:H$28,E,E;R	a4;af:C	G,E;ag:H$4,E,G;D	G,G;A(K)(G),G;Q	G,I;g	ah;H$12,E,G;D	G,G;c(K)(G),G;AI$0,G,a1;ah:H$16,E,G;D	G,F;A(K)(F),F;M	F,af;R	a0

TEXT ·Fn11690(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),J;H$8,I,L;D	L,L;A(J)(L),L;D	L,P;u(J)(P),P;Q$515,P;g	af;H$2,L,P;D	P,P;c(J)(P),P;AO$0,P,ae;H$8,L,P;D	P,P;A(J)(P),P;D	P,T;u(J)(T),T;Q$64,T;g	ad;H$16,P,T;D	T,T;c(J)(T),T;Q$6,T;g	ac
C	E,m+0(FP)
A	L,72a;H$12,I,T;D	T,T;H$8,P,P;D	P,P;A(J)(P),P;A	P,76a;H$16,P,W;D	W,W;C	W,80a;A(J)(W),U;C	·_consts+944(SB),Y;A(J)(Y),Y;H$260,Y,j;D	j,j;A(J)(j),j;H$16,j,n;D	n,n;A(J)(n),F;A(J)(T),T;A	T,68a;Q	U,F;g	a0;H$20,P,I;H$20,j,G;C	F,K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);A 32a,E
C	m+0(FP),J
C	32(J),L;V	E,a4;C	·_consts+944(SB),P;A(L)(P),Y;C	80a,P;A(L)(P),U;C	J,E;A	76a,P;A	68a,T;C	80a,W;C	L,J;A	72a,L;a0:H$264,Y,j;D	j,j;A(J)(j),j;H$16,j,n;D	n,n;A(J)(n),n;Q	n,U;g	a1;H$20,P,I;H$20,j,G;C	U,K;C	K,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);A 32a,E
C	m+0(FP),J
C	32(J),L;V	E,a3;C	·_consts+944(SB),P;A(L)(P),Y;C	80a,P;A(L)(P),U;C	J,E;A	76a,P;A	68a,T;C	L,J;A	72a,L;a1:H$84,Y,W;D	W,W;A(J)(W),W;H$16,W,Y;D	Y,Y;A(J)(Y),Y;Q	Y,U;l	a2;C	f,E;R	a5;a2:H$20,P,I;H$20,W,G;C	U,K;C	K,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);A 32a,E
C	m+0(FP),J
C	32(J),L;Q$0,E;C$3,J;t	EQ,J,f,J;A	68a,T;C	J,E;C	L,J;A	72a,L;R	a5;a3:A	68a,T;C$2,E;C	L,J;A	72a,L;R	a5;a4:A	68a,T;C$1,E;C	L,J;A	72a,L;a5:Q$2,E;g	ab;H$12,L,I;D	I,I;A(J)(I),I;D	I,I;u(J)(I),I;Q$64,I;g	aa;D	T,I;u(J)(I),I;Q$64,I;g	a9;H$16,T,I;D	I,I;c(J)(I),I;Q$6,I;g	a8;H$8,T,I;D	I,I;A(J)(I),I;H$16,I,K;D	K,K;A(J)(K),K;Q$3,K;g	a7;H$20,I,K;C$8515668,G;Q	G,I;g	a6;C	f,E;R	ak;a6:C	K,E;C$8515688,G;C$3,F;R	ai;a7:C	f,E;R	ag;a8:C	f,E;R	ag;a9:C	f,E;R	ag;aa:C	f,E;R	ag;ab:C	f,E;R	ag;ac:C	f,E;R	ag;ad:C	f,E;R	ag;ae:C	f,E;R	ag;af:C	f,E;ag:
A E,r0+16(FP)
d(Z)
ah:X$1,F,F;H$1,K,K;H$1,G,G;ai:D	K,L;c(J)(L),L;C	·_consts+952(SB),P;H	P,L,L;D	L,L;c(J)(L),L;D	G,T;c(J)(T),T;H	P,T,P;D	P,P;c(J)(P),P;Q	L,P;g	aj;Q$1,F;g	ah;C	E,K;C	f,E;R	ak;aj:X	P,L,K;C	K,G;C	E,K;C	G,E;ak:V	E,am;C$8510361,G;Q	G,I;l	al;C$8510381,E;C$3,I;R	ap;al:C	f,E;R	an;am:C$1,E
A E,r0+16(FP)
d(Z)
an:Q$0,E;AA	EQ,E;R	ag;ao:X$1,I,I;H$1,K,K;H$1,E,E;ap:D	K,G;c(J)(G),G;C	·_consts+952(SB),F;H	F,G,G;D	G,G;c(J)(G),G;D	E,L;c(J)(L),L;H	F,L,F;D	F,F;c(J)(F),F;Q	G,F;g	aq;Q$1,I;g	ao;C	f,E;R	an;aq:X	F,G,E;R	an

TEXT ·Fn11755(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;A	J,64a;X$16,J,L;A	L,68a;A	L,80(E);D	G,P;H$8,G,T;D	T,T;c(F)(T),W;A(F)(P),P;Q$6,W;l	a4;D	L,W;A	P,(F)(W);A(F)(T),T;X$8,J,U;D	U,U;A	T,(F)(U);H$4,G,Y;D	Y,Y;A(F)(Y),Y;X$12,J,j;D	j,j;A	Y,(F)(j);AM$65280,T;l	a0;D	P,P;A(F)(P),Y;H$1,Y,Y;A	Y,(F)(P);c(F)(U),T;a0:s$255,T,P;Q$6,P;g	a1;A(F)(W),F;R	a2;a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
C	L,I;C$2,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11532(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;V	E,a3
A	l0+8(FP),I
A	l1+12(FP),K
C	E,F;C	G,E;a2:C	F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11754(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6;A	68a,K;R	a5;a3:C	G,E;C$2,I;C$4,K;A	68a,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11508(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6;A	68a,K;R	a5;a4:
A	G,l2+16(FP)
C	P,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11754(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6
A	l2+16(FP),K
A	68a,G;Q	G,K;g	a8;a5:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:
d(Z)
a7:C	K,E;a8:A	64a,I;A	I,80(E)
d(Z)

TEXT ·Fn1179(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+416(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$52,T,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn11844(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	K,a0;C	32(E),G;H	I,K,F;C	f,E;R	a2;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:C	L,E;a2:H	F,E,J;X$1,J,J;Q	J,I;AQ	a3;D	J,J;c(G)(J),J;X$1,E,L;Q$47,J;l	a1;R	a4;a3:D	I,I;C$47,K;AD	K,(G)(I);C$1,E
A E,r0+16(FP)
d(Z)
a4:H	F,L,J;X$1,J,J;Q	J,I;AQ	a5;D	J,J;c(G)(J),J;X$1,L,L;Q$47,J;g	a4;R	a7;a5:D	I,I;C$46,K;AD	K,(G)(I);C$1,E
A E,r0+16(FP)
d(Z)
a6:X$1,L,L;a7:H	F,L,J;D	J,P;c(G)(P),P;Q$47,P;g	a8;X$1,J,J;Q	J,I;AW	a6;D	I,I;C$47,K;AD	K,(G)(I);C$1,E
A E,r0+16(FP)
d(Z)
a8:H	K,L,K;H	K,I,I;H$1,I,I;D	I,I;k	f,(G)(I);H$1,K,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn11852(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;A	J,88a;X$32,J,L;A	L,80(E);X$1,J,J;D	J,J;k	G,(F)(J);C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn11853(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;A	88a,G;X$1,G,K
A	l1+12(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn11854(SB)
C	m+0(FP),E
A	40(E),G;M	G,a1;C	32(E),K
A	l1+12(FP),G
D	G,G;A(K)(G),F;D	F,J;u(K)(J),J;Q$64,J;l	a2;A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;Ah	a0;X$32,J,J;A	J,80(E);C	F,I;C	f,J;R	a6;a0:O Hp0(SB);R	a4;a1:
d(Z)
a2:H$8,F,I;D	I,I;A(K)(I),I;H$12,F,G;D	G,G;A(K)(G),G;H$16,F,F;D	F,F;A(K)(F),F
A	l0+8(FP),J
H$8,J,L;D	L,L;A	F,(K)(L);H$4,J,L;D	L,L;A	G,(K)(L);D	J,G;A	I,(K)(G);AM$65280,F;l	a3;D	I,I;A(K)(I),G;H$1,G,G;A	G,(K)(I);a3:A	88a,I;A	I,80(E)
d(Z)
a4:R	a4;a5:H$16,F,L;D	L,L;A(K)(L),F;H$24,J,J;a6:D	F,L;u(K)(L),L;Q$3,L;l	a5;C	G,96a;A	I,92a;X$64,L,P;Q$1,P;AW	a9;Q$66,L;l	a8;A	J,84a;AI$7,L,a7;H$8,F,L;D	L,L;A(K)(L),L;AR$2,L,P;H$12,P,P;V	L,ab;H$12,F,F;R	ag;a7:AH$8,L,$24,L;AR$2,L,P;H$8,P,P;V	L,ab;H$8,F,F;R	ad;a8:C$12,P;R	ab;a9:H$24,J,K;aa:H$8,K,I;A	80(E),K;H$32,K,K;A	K,80(E);C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a1;A	E,64a;H$8,E,G;C	K,E;A	92a,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11669(SB);A 24a,E
C	m+0(FP),E
C	32(E),G;A	64a,F;D	F,J;C$115964116993,L;C	L,(G)(J);A	88a,J;X$16,J,L;D	L,L;C$267,P;A	P,(G)(L);X$24,J,J;D	J,J;A	F,(G)(J);C	96a,F;A(G)(F),I;C E,8a;A I,16a;O ·gcasmFwdFn11670(SB)
C	m+0(FP),E
A	40(E),G;M	G,a1;A	88a,K;X$24,K,I;C E,8a;A I,16a;O ·gcasmFwdFn11648(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),I;C	96a,G;A	E,(I)(G);C	E,F;C	K,E;C	I,K;R	a2;ab:H	J,P,K;R	aa;ac:X$1,L,L;H$4,F,F;ad:D	F,T;A(K)(T),T;V	T,ae;A	F,72a;A	L,56a;A	P,68a;C	T,I;C E,8a;A I,16a;O ·gcasmFwdFn11668(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	68a,F;H	E,F,P;C	K,E;A	92a,I;A	72a,F;A	84a,J;A	56a,L;C	G,K;C	96a,G;ae:Q$1,L;g	ac;R	ab;af:X$1,L,L;H$4,F,F;ag:D	F,T;A(K)(T),T;V	T,ah;A	F,80a;A	L,60a;A	P,76a;C	T,I;C E,8a;A I,16a;O ·gcasmFwdFn11668(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	76a,F;H	E,F,P;C	K,E;A	92a,I;A	80a,F;A	84a,J;A	60a,L;C	G,K;C	96a,G;ah:Q$1,L;g	af;R	ab

TEXT ·Fn12006(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;C	·_consts+640(SB),G;A(K)(G),G;M	G,a0;M	I,a2;C$9844351,E
A E,r0+16(FP)
d(Z)
a0:H$12,G,F;D	F,F;A(K)(F),F;D	F,J;c(K)(J),J;Q$1,J;l	a4;D	G,G;A(K)(G),G;H$24,G,L;D	L,L;c(K)(L),L;s$252,L,L;Q$204,L;g	a1;C	·_consts+960(SB),L;A(K)(L),L;H$16,G,G;D	G,G;A(K)(G),G;H	G<<2,L,G;D	G,G;A(K)(G),F;D	F,G;c(K)(G),J;a1:X$1,J,G;s$255,G,G;Q$1,G;AW	a4;V	I,a3;a2:D	I,I;C$9844351,E;A	E,(K)(I)
A E,r0+16(FP)
d(Z)
a3:C$9844351,E
A E,r0+16(FP)
d(Z)
a4:H$12,F,G;D	G,G;A(K)(G),G;V	I,a5;D	I,I;Q$0,G;C$9362338,F;C$9844351,E;t	NE,F,E,F;A	F,(K)(I);R	a6;a5:C$9844351,E;a6:M	G,a7
A E,r0+16(FP)
d(Z)
a7:H$4,G,I;D	I,I;A(K)(I),I;H$20,I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn12010(SB),$64-12
N
C m+0(FP),E
C	32(E),G;C	·_consts+640(SB),F;A(G)(F),F;H$12,F,J;D	J,J;A(G)(J),J;D	J,L;c(G)(L),L;Q$1,L;l	a0;D	F,F;A(G)(F),F;H$24,F,L;D	L,L;c(G)(L),L;s$252,L,L;Q$204,L;g	a0;C	·_consts+960(SB),L;A(G)(L),L;H$16,F,F;D	F,F;A(G)(F),F;H	F<<2,L,F;D	F,F;A(G)(F),J;a0:
C	E,m+0(FP)
H$8,J,F;D	F,F;H$12,J,J;D	J,J;A(G)(F),K;A(G)(J),F;V	F,a1;V	K,a2;H$4,F,F;D	F,F;A(G)(F),I;C E,8a;S(I,K),16a;O ·gcasmFwdFn11828(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+8(FP)
d(Z)
a1:M	K,a5;a2:C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;V	K,a4;a3:C	f,E
A E,r0+8(FP)
d(Z)
a4:C	32(I),I;H$24,E,G;D	G,G;k	f,(I)(G);H$16,E,G;D	G,G;C$7955997337506021380,F;C	F,(I)(G);H$8,E,G;D	G,G;C	f,(I)(G);D	E,G;C$94489280513,F;C	F,(I)(G);R	a6;a5:H$4,K,I;D	I,I;c(G)(I),I;AI$6,I,a7;C	K,E;a6:
A E,r0+8(FP)
d(Z)
a7:D	K,I;A(G)(I),F;H$1,F,F;A	F,(G)(I);C	K,E
A E,r0+8(FP)
d(Z)

TEXT ·Fn1203(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+424(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$4,T,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn12074(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;c(G)(F),J;AO$6,J,a0;D	I,J;A(G)(J),L;H$1,L,L;A	L,(G)(J);a0:
A	I,l0+8(FP)
C	F,80a;H$4,K,J;D	J,J;C	J,72a;c(G)(J),L;AO$6,L,a1;D	K,L;A(G)(L),P;H$1,P,P;A	P,(G)(L);a1:
C	E,m+0(FP)
A	K,l1+12(FP)
C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn12075(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8;C	32(E),F;C	80a,J;c(F)(J),J;AI$6,J,a2
A	l0+8(FP),I
R	a3;a2:
A	l0+8(FP),I
D	I,J;A(F)(J),L;X$1,L,P;A	P,(F)(J);Q$1,L;l	a6;Q$2,L;g	a5;a3:C	·_consts+776(SB),J;A(F)(J),J;V	J,a4;C	f,I;R	a7;a4:
A	l1+12(FP),K
C$28089048,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13285(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;C	32(F),K;C	K,F;C	E,I
C	m+0(FP),E
R	a7;a5:C	f,I;R	a7;a6:C E,8a;A I,16a;O ·gcasmFwdFn13315(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8;C	32(E),F;C	f,I;a7:C	72a,K;A(F)(K),K;AO$6,K,aa
A	l1+12(FP),G
D	G,J;A(F)(J),L;X$1,L,P;A	P,(F)(J);Q$1,L;g	aa;A	I,68a;AO$7,K,ab;C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;V	K,a9;a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:A	68a,I;aa:C	I,E
A E,r0+16(FP)
d(Z)
ab:C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB);A	68a,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn12102(SB),$112-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),F;H$56,I,J;D	J,J;A(F)(J),L;H$7,L,P;s$-8,P,P;C	·_consts+968(SB),T;A(F)(T),T;H$4,T,W;D	W,W;A(F)(W),W;D	T,U;A(F)(U),Y;X	Y,W,j;Q	j,P;AQ	a0;H	Y,P,J;A	J,(F)(U);R	a1;a0:
C	E,m+0(FP)
C	J,88a;A	P,80a;A	T,84a;H$16,P,K;X	T,W,G;Q	K,G;t	LO,K,G,I;A	I,72a;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),F;H$8,E,J;D	J,J;A	84a,P;A	P,(F)(J);C	·_consts+968(SB),J;A	E,(F)(J);H$4,E,J;D	J,J;A	72a,P;H	P,E,P;A	P,(F)(J);D	E,J;A	80a,P;H	P,E,P;H$16,P,P;A	P,(F)(J);H$16,E,Y;C	88a,J;A(F)(J),L;C	K,E
A	l0+8(FP),I
a1:V	L,a2;A	Y,76a;C	F,96a;C	Y,I;C	f,K;C	L,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
A	l0+8(FP),I
C	96a,F;A	76a,Y;a2:H$36,I,E;D	E,E;A(F)(E),I;AI$0,I,a3;C	·_consts(SB),E;A(F)(E),E;H	I,E,E;D	E,E;A	Y,(F)(E)
d(Z)
a3:A	Y,(F)(E)
d(Z)
a4:
d(Z)

TEXT ·Fn1214(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+432(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$4,T,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn12449(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$8,K,F;D	F,F;A(G)(F),F;D	F,F;A(G)(F),F;A	F,88a;H$4,F,J;D	J,J;H$4,K,K;D	K,K;A(G)(K),K;D	K,K;A(G)(K),K;A	K,84a;H$4,K,L;D	L,L;H$16,F,F;D	F,F;C	F,104a;A(G)(F),F;H$16,K,K;D	K,K;C	K,96a;A(G)(K),K;H	K,F,K;A	K,76a;H$28,K,K;s$-8,K,I;A(G)(J),K;A	K,72a;A(G)(L),K;A	K,68a;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;A	E,92a;C	32(K),F;C	F,112a;H$16,E,J;D	J,J;A	76a,L;A	L,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$1,L;A	L,(F)(J);C	96a,J;A(F)(J),G;V	G,a0;A	G,80a;H$20,E,I;A	84a,F;H$20,F,F;C	K,E;C	F,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	92a,E
C	m+0(FP),K
A	80a,G;C	112a,F;a0:C	104a,J;A(F)(J),J;AV$1,J;l	a1;H$1,J,F;H	G,E,J;H$20,J,I;A	88a,J;H$20,J,J;C	K,E;C	J,K;C	F,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	92a,E;C	112a,F;a1:H$4,E,I;D	I,I;A	72a,K;A	68a,G;s	G,K,K;s$512,K,K;C$22,G;AF	G,K,K;A	K,(F)(I)
A	l1+12(FP),I
H$12,I,K;D	K,K;A(F)(K),K
A	l0+8(FP),G
H	K,G,K;D	K,G;A	E,(F)(G);H$8,K,K;D	K,K;C$262,G;A	G,(F)(K);H$28,I,E
A E,r0+16(FP)
d(Z)
a2:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn12496(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	I,F;A	K,(G)(F);H$4,I,F;D	F,F;H$12,K,J;D	J,J;H$4,K,L;D	L,L;A(G)(L),L;H	L,I,I;A	I,44a;H$8,I,L;D	L,L;C	L,48a;c(G)(L),P;A(G)(F),F;A	F,40a;A(G)(J),J;A	J,36a;M	P,a0;C$1,P;A	P,(G)(L);R	a1;a0:Q$10,P;g	a1;D	I,I;A(G)(I),L;D	L,L;A(G)(L),P;H$1,P,P;A	P,(G)(L);A(G)(I),I;R	a2;a1:
C	E,m+0(FP)
C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a3;C	32(I),G;D	E,I;C$111669149698,K;C	K,(G)(I);H$24,E,I;D	I,I;A	f,(G)(I);C	48a,I;A(G)(I),K;C$778,F;A	F,(G)(I);A	44a,I;D	I,I;C(G)(I),J;A	E,(G)(I);H$16,E,I;D	I,I;A	K,(G)(I);H$8,E,I;D	I,I;C	J,(G)(I)
A	l1+12(FP),K
A	40a,F;A	36a,J;C	E,I;a2:H	J,F,F;H$8,F,J;D	J,J;C$778,L;A	L,(G)(J);D	F,F;A	I,(G)(F);H$28,K,E
A E,r0+16(FP)
d(Z)
a3:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn12673(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12575(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12575(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12597(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn12674(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12577(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12577(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12599(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn12676(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12578(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12578(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12601(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn12687(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12585(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12585(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12606(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn12688(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12586(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12586(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12607(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn12689(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),F;H$24,F,F;D	F,F;A(G)(F),F;AO$31,F,a2;H$4,K,F;D	F,F;A(G)(F),F;H	F,I,F;H$8,F,J;D	J,J;c(G)(J),L;Q$10,L;g	a0;D	F,L;A(G)(L),P;D	P,T;A(G)(T),W;Q$1,W;l	a1;X$1,W,P;A	P,(G)(T);A(G)(L),P;H$8,P,T;D	T,T;A(G)(T),T;H$12,P,W;D	W,W;A(G)(W),W;H$16,P,P;D	P,P;A(G)(P),P;A	P,(G)(J);H$4,F,F;D	F,F;A	W,(G)(F);A	T,(G)(L);AM$65280,P;l	a0;D	T,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);a0:C E,8a;S(I,K),16a;O ·gcasmFwdFn12587(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,P,K;D	K,K;C(G)(K),K;H$16,P,F;D	F,F;A(G)(F),F;A	F,(G)(J);C	K,(G)(L);C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn11458(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn12587(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a3
A E,r0+16(FP)
d(Z)
a2:C E,8a;S(I,K),16a;O ·gcasmFwdFn12608(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)

TEXT ·Fn1285(SB),$208-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
C	32(E),J;A	80(E),L;X$16,L,P;A	P,80(E);H$16,K,T;D	T,T;A(J)(T),T;V	T,a1
C	E,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	L,176a;A	P,104a;C	·_consts+472(SB),T;c(J)(T),T;H$20,K,W;A	W,140a;V	T,a0;C	W,I;C$9139581,U;R	ax;a0:C	f,I;R	a4;a1:C	·_consts+440(SB),I;A	f,(J)(I);a2:H	G,F,I;D	I,I;H$20,K,G;Q$0,K;t	NE,G,f,K;A	K,(J)(I);C	f,I;a3:A	L,80(E);C	I,E
A E,r0+32(FP)
d(Z)
a4:A	W,100a;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,168a
C	m+0(FP),E
C	32(E),K;A	100a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	168a,F;Q	F,E;l	a6;C	·_consts+448(SB),F;c(G)(F),F;V	F,a5;A	140a,W;C	W,E;C$8956940,I;R	as;a5:C	f,E;A	140a,I;R	a8;a6:C$10398128,E;a7:C	·_consts+440(SB),I;A	E,(G)(I);C	K,E
A	l1+12(FP),K
A	l3+20(FP),F
A	176a,L;C	G,J
A	l2+16(FP),G
R	a2;a8:A	I,96a;C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,160a
C	m+0(FP),E
C	32(E),K;A	96a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	160a,F;Q	F,E;l	aa;C	·_consts+456(SB),F;c(G)(F),F;V	F,a9;A	140a,W;C	W,E;C$8942907,I;R	an;a9:C	f,E;A	140a,I;R	ab;aa:C$10398180,E;R	a7;ab:A	I,92a;C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,152a
C	m+0(FP),E
C	32(E),K;A	92a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	152a,F;Q	F,E;l	ad;C	·_consts+464(SB),F;c(G)(F),F;V	F,ac;A	140a,W;C$8942378,E;R	ai;ac:C	f,E;A	140a,I;R	ae;ad:C$10398232,E;R	a7;ae:A	I,88a;C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,144a
C	m+0(FP),E
C	32(E),K;A	88a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	144a,F;Q	F,E;g	af;C$10398284,E;R	a7;af:A	104a,F;D	F,J
A	l1+12(FP),L
A	L,(G)(J);C	K,E;C	f,I;C$2,K;C$9204888,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),J
A	40(J),L;M	L,ag;C	J,E;A	176a,L;C$-1,I;R	a3;ag:C	f,E
A E,r0+32(FP)
d(Z)
ah:H$1,E,E;C	J,W;ai:D	W,J;c(G)(J),J;V	J,al;Q	J,F;l	aj;A	W,112a;A	J,180a;A	E,184a;A	F,108a;C	K,E;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,148a
C	m+0(FP),E
A	180a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	148a,K;Q	K,E;g	ak
C	m+0(FP),E
C	32(E),G;A	184a,E
C	m+0(FP),K
A	112a,W;aj:D	E,F;c(G)(F),F;H$1,W,J;M	F,ah;C	f,E;C	J,I;R	ae;ak:
C	m+0(FP),K
A	108a,E;A	112a,I;R	ae;al:C	F,E;C	W,I;R	ae;am:H$1,I,I;C	J,W;an:D	W,J;c(G)(J),J;V	J,aq;Q	J,F;l	ao;A	W,120a;A	J,188a;A	I,192a;A	F,116a;C	K,E;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,156a
C	m+0(FP),E
A	188a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	156a,K;Q	K,E;g	ap
C	m+0(FP),E
C	32(E),G;A	140a,E;A	192a,I
C	m+0(FP),K
A	120a,W;ao:D	I,F;c(G)(F),F;H$1,W,J;M	F,am;C	f,E;C	J,I;R	ab;ap:
C	m+0(FP),K
A	116a,E;A	120a,I;R	ab;aq:C	F,E;C	W,I;R	ab;ar:H$1,I,I;C	J,W;as:D	W,J;c(G)(J),J;V	J,av;Q	J,F;l	at;A	W,128a;A	J,196a;A	I,76a;A	F,124a;C	K,E;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,164a
C	m+0(FP),E
A	196a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	164a,K;Q	K,E;g	au
C	m+0(FP),E
C	32(E),G;A	140a,E;A	76a,I
C	m+0(FP),K
A	128a,W;at:D	I,F;c(G)(F),F;H$1,W,J;M	F,ar;C	f,E;C	J,I;R	a8;au:
C	m+0(FP),K
A	124a,E;A	128a,I;R	a8;av:C	F,E;C	W,I;R	a8;aw:H$1,U,U;ax:D	W,Y;c(J)(Y),Y;V	Y,b0;Q	Y,T;l	ay;A	W,136a;A	Y,80a;A	U,84a;A	T,132a;C	T,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,172a
C	m+0(FP),E
A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	172a,K;Q	K,E;g	az
C	m+0(FP),E
C	32(E),J;A	140a,I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
A	176a,L;A	104a,P;A	136a,W;A	84a,U;ay:D	U,T;c(J)(T),T;H$1,W,W;M	T,aw;C	f,I;R	a4;az:
C	m+0(FP),E
A	132a,I;A	136a,W;R	a4;b0:C	T,I;R	a4

TEXT ·Fn12858(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	a9;a0:C	32(E),L;X$32,J,J;A	J,80(E);D	I,J;A	K,(L)(J);H$16,I,P;D	P,P;A(L)(P),P;H$8,K,T;D	T,T;A(L)(T),T;D	T,T;H$40,I,W;D	W,W;A(L)(W),W;H$16,K,U;D	U,U;A(L)(U),U;H$20,P,Y;D	Y,Y;A(L)(Y),Y;H$36,Y,Y;D	Y,Y;A(L)(Y),Y;w	56(E),(j,n);A(L)(T),L;H	U,W,F;v	n,Y;AG	a8;H	Y<<4,j,T;w(T),(T,q);C	Ty6(SB),W;v	W,T;g	a7
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	J,96a;A	P,92a;A	L,84a;A	F,88a;C(q),J;C	P,I;C	L,K;C$2,G;O(J)
C	m+0(FP),J
A	40(J),L;M	L,a4;V	E,a3;C	32(J),L;H$8,E,P;D	P,P;c(L)(P),P;Q$15,P;g	a1
A	l1+12(FP),I
H$12,I,I;D	I,I;A(L)(I),I
A	l0+8(FP),K
H	I,K,I;H$8,I,I;D	I,I;C$1,K;A	K,(L)(I);R	a6;a1:A	88a,P;H$8,P,P;D	P,P;A(L)(P),P;M	P,a2;C	E,I;C	f,K
A	l1+12(FP),G
A	l0+8(FP),F
C	J,E;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn12421(SB)
C	m+0(FP),J
A	40(J),L;M	L,a4;C	32(J),L;R	a6;a2:H$28,P,T;D	T,T;A(L)(T),L;s$33554431,L,L;Q$0,L;t	NE,P,f,K;C	E,I
A	l1+12(FP),G
A	l0+8(FP),F
C	J,E;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn12421(SB)
C	m+0(FP),J
A	40(J),L;M	L,a4;C	32(J),L;R	a6;a3:C	J,E;A	92a,I;A	84a,K;A	88a,G
A	l1+12(FP),F
A	l0+8(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn12855(SB)
C	m+0(FP),L
A	40(L),P;V	P,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	32(L),I;C	L,J;C	I,L;a6:C	96a,I;A(L)(I),I;A	80(J),K;H$32,K,K;A	K,80(J);H$28,I,E
A E,r0+16(FP)
d(Z)
a7:C	T,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Aa$0;R	a9

TEXT ·Fn12866(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	ad;a0:
C	E,m+0(FP)
C	32(E),F;X$32,G,G;A	G,80(E);D	I,G;C	G,80a;A	K,(F)(G);H$4,K,J;D	J,J;A(F)(J),J;H	J,I,J;H$8,J,L;D	L,L;c(F)(L),P;Q$6,P;g	a1;D	J,J;A(F)(J),J;H$16,J,L;D	L,L;A(F)(L),K;V	K,a8;C	·_consts+976(SB),L;A(F)(L),F;w	56(E),(L,P);v	P,F;AG	ac;H	F<<4,L,F;w(F),(F,q);C	Ty4(SB),I;v	I,F;g	ab;C(q),G;H$20,J,I;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),F;C	G,E;C	80a,G;R	a8;a1:
A	I,l0+8(FP)
C	L,72a;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn13655(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;A	E,68a;C	32(K),G;H$16,E,F;D	F,F;A(G)(F),F;V	F,a2;C	·_consts+976(SB),J;A(G)(J),G;w	56(K),(J,L);v	L,G;AG	aa;H	G<<4,J,G;w(G),(G,q);C	Ty4(SB),I;v	I,G;g	a9;C(q),G;H$20,E,I;C	K,E;C	F,K;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G;A	68a,E
C	m+0(FP),K
R	a3;a2:C	72a,F;c(G)(F),F;M	F,a3;C	K,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn12084(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),G;A	68a,E
C	m+0(FP),K
a3:H$4,E,F;D	F,F;c(G)(F),F;AI$6,F,a4;C	K,E;C	G,F;C	80a,G;R	a8;a4:D	E,F;A(G)(F),J;X$1,J,L;A	L,(G)(F);Q$1,J;l	a5;C	K,E;C	G,F;C	80a,G;R	a8;a5:C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	32(K),G;C	K,E;C	G,F;C	80a,G;a8:A(F)(G),I;A	80(E),K;H$32,K,K;A	K,80(E);H$28,I,E
A E,r0+16(FP)
d(Z)
a9:C	G,E;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	F,E;C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn12907(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;D	I,P;C	P,96a;A	K,(L)(P);H$4,K,T;D	T,T;A(L)(T),T;H	I,T,T;H$8,T,W;D	W,W;c(L)(W),W;Q$12,W;g	a0;H$8,K,W;D	W,W;A(L)(W),W;D	T,U;A(L)(U),T;H	W,I,L;H$8,K,W;R	a1;a0:H$8,K,U;D	U,U;A(L)(U),L;H$8,K,U;H	L,I,L;Q$10,W;g	a2;C	U,W;a1:A	W,80a;C$2,G;C	K,F;C	I,J;C	T,I;C	L,K;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn12598(SB)
C	m+0(FP),E
A	40(E),L;M	L,a4;C	32(E),K;A	80a,I;R	a3;a2:
A	K,l1+12(FP)
A	T,92a;A	U,88a;A	L,84a;C$8,I;C$8884338,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13870(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;A	92a,I;A	84a,K;C$2,G
A	l1+12(FP),F
A	l0+8(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn12716(SB)
C	m+0(FP),E
A	40(E),L;M	L,a4;C	32(E),K;A	88a,I;a3:D	I,G;A(K)(G),G
A	l0+8(FP),F
H	F,G,G;H$9,G,F;D	F,F;c(K)(F),F;V	F,a6;D	G,G;A(K)(G),F;D	F,F;A(K)(F),J;X$1,J,L;A	L,(K)(F);Q$1,J;g	a6;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	32(K),K;a6:C	96a,I;A(K)(I),I;H$28,I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn12988(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$4,K,J;D	J,J;A(F)(J),J;H$8,J,L;D	L,L;c(F)(L),L;Q$6,L;g	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
H$8,K,L;D	L,L;A(F)(L),L;D	L,L;A(F)(L),L;D	J,J;A(F)(J),J;H$16,L,P;D	P,P;A(F)(P),P;H$12,L,L;D	L,L;A(F)(L),L;H$8,J,T;D	T,T;C(F)(T),T;AF	T,L,L;H	L<<2,P,L;D	L,L;A(F)(L),L;AV$1,L;l	a0;H	P,L,L;H$24,L,W;D	W,W;A(F)(W),W;Q	J,W;l	a9;A	J,84a;A	P,76a;C	T,96a;R	aa;a0:C	f,G;R	a2;a1:H$28,K,E
A E,r0+16(FP)
d(Z)
a2:C	·_consts+984(SB),J;A(F)(J),L;X$1,L,P;V	G,a4;A	P,(F)(J);D	G,G;A(F)(G),G;Q$1,L;g	a3;A	G,92a;C	·_consts+984(SB),K;C$65536,G;A	G,(F)(K);w	120(E),(K,G);C	712(K),K;C	E,I;C	G,E;O(K)
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),I
A	l1+12(FP),K
A	92a,G;a3:C	·_consts+992(SB),J;c(F)(J),F;H	K,G,G;Q$1,F;l	a6;R	a7;a4:A	P,(F)(J);H$16,K,G;D	G,G;A(F)(G),G;Q$1,L;g	a5;A	G,88a;C	·_consts+984(SB),K;C$65536,G;A	G,(F)(K);w	120(E),(K,G);C	712(K),K;C	E,I;C	G,E;O(K)
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),I
A	l1+12(FP),K
A	88a,G;a5:C	·_consts+992(SB),J;c(F)(J),F;H	K,G,G;Q$1,F;g	a7;a6:C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn12112(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a8;C	E,G;a7:C	G,E
A E,r0+16(FP)
d(Z)
a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:C	L,G;R	a2;aa:H$16,L,U;D	U,U;C(F)(U),U;v	T,U;g	ab;V	W,ab;H$16,W,U;D	U,U;A(F)(U),G;H$16,J,U;D	U,U;A(F)(U),U;Q	G,U;g	ab;A	L,80a;H$20,W,I;H$20,J,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E
C	m+0(FP),I
C	32(I),F;V	E,ad;C	I,E
A	l0+8(FP),I
A	l1+12(FP),K
A	84a,J;A	80a,L;A	76a,P;C	96a,T;ab:H$12,L,L;D	L,L;A(F)(L),L;AV$1,L;l	ac;H	P,L,L;H$24,L,W;D	W,W;A(F)(W),W;Q	J,W;g	aa;R	a9;ac:C	f,G;R	a2;ad:C	I,E
A	l0+8(FP),I
A	l1+12(FP),K
A	80a,L;R	a9

TEXT ·Fn13003(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	I,F;C	F,64a;A	K,(G)(F);H$4,K,J;D	J,J;A(G)(J),J;H	I,J,L;H$8,L,P;D	P,P;c(G)(P),P;V	P,a0;Q$10,P;g	a1;D	L,J;A(G)(J),J;H$8,J,L;R	a1;a0:C	I,K;C	J,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn12090(SB)
C	m+0(FP),E
A	40(E),G;M	G,af;C	32(E),G
A	l0+8(FP),I
A	l1+12(FP),K
C	64a,F;C$28089048,L;a1:H$8,L,J;D	J,J;c(G)(J),J;X$1,J,J;A	J,J;v$8,J;AQ	ab;C$·Fn13003_jt184(SB),P;D J,AU;C(P)(AU<<3),AU;R(AU);z$0xD29DAA5B;z$0xF2AEC5DB;z$0xF2C604BB;R a2;z$0xD298FB1B;z$0xF2AEC51B;z$0xF2C584BB;R a3;z$0xD28B373B;z$0xF2AEC7BB;z$0xF2C584BB;R a4;z$0xD2992DDB;z$0xF2AEC8BB;z$0xF2C784BB;R a5;z$0xD2875F5B;z$0xF2AF6E1B;z$0xF2DCE4BB;R a6;z$0xD2988F3B;z$0xF2AF6CFB;z$0xF2DA64BB;R a7;z$0xD2820E7B;z$0xF2AF6DBB;z$0xF2CAE4BB;R a8;z$0xD29746DB;z$0xF2AF70FB;z$0xF2CA64BB;R a9;a2:C	·_consts+944(SB),J;A(G)(J),J;H$168,J,J;D	J,J;A(G)(J),J;R	ac;a3:C	·_consts+944(SB),L;A(G)(L),L;H$172,L,L;D	L,L;A(G)(L),J;R	ac;a4:C	·_consts+944(SB),L;A(G)(L),L;H$176,L,L;D	L,L;A(G)(L),J;R	ac;a5:C	·_consts+944(SB),L;A(G)(L),L;H$180,L,L;D	L,L;A(G)(L),J;R	ac;a6:C	·_consts+944(SB),L;A(G)(L),L;H$120,L,L;D	L,L;A(G)(L),J;R	ac;a7:C	·_consts+944(SB),L;A(G)(L),L;H$184,L,L;D	L,L;A(G)(L),J;R	ac;a8:C	·_consts+944(SB),L;A(G)(L),L;H$16,L,L;D	L,L;A(G)(L),J;R	ac;a9:D	L,K;A(G)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn13513(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;C	·_consts+944(SB),F;A(G)(F),F;V	E,aa;H$188,F,I;D	I,I;A(G)(I),J;C	K,E
A	l0+8(FP),I
A	l1+12(FP),K
C	64a,F;R	ac;aa:H$192,F,I;D	I,I;A(G)(I),I;C	K,E
A	l1+12(FP),K
C	64a,F;C	I,J
A	l0+8(FP),I
R	ac;ab:C	f,J;ac:H$12,K,K;D	K,K;A(G)(K),K;V	J,ad;C$6,E;R	ae;ad:A	K,60a;C E,8a;O ·gcasmFwdFn11438(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,af;C	32(I),G;H$16,E,I;D	I,I;C$12,K;A	K,(G)(I);H$8,E,I;D	I,I;C	f,(G)(I);D	E,I;C$94489280513,K;C	K,(G)(I);H$32,E,I;D	I,I;k	f,(G)(I);C	·_consts+1000(SB),I;C(G)(I),I;H$20,E,K;D	K,K;C	I,(G)(K);C	·_consts+1008(SB),I;A(G)(I),I;H$28,E,K;D	K,K;A	I,(G)(K)
A	l0+8(FP),I
A	60a,K;C	64a,F;C	E,J;C$262,E;ae:H	I,K,I;H$8,I,K;D	K,K;A	E,(G)(K);D	I,I;A	J,(G)(I);A(G)(F),I;H$28,I,E
A E,r0+16(FP)
d(Z)
af:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn13046(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$40,I,F;D	F,F;A(G)(F),F;H$12,K,J;D	J,J;A(G)(J),J;H	J,F,F;D	F,F;A(G)(F),J;M	J,a0;C	·_consts+1016(SB),L;A(G)(L),L;H$16,L,L;D	L,L;A(G)(L),L;H$8,K,P;D	P,P;A(G)(P),P;H$12,P,P;D	P,P;A(G)(P),P;H	P<<5,L,L;D	L,L;A(G)(L),J;A	J,(G)(F);a0:H$16,K,F;D	F,F;H$4,K,L;D	L,L;A(G)(L),L;w	·_consts+1024(SB),(P,T);A(G)(P),P;A(G)(T),W;X	W,P,P;A(G)(F),F;Q	P,L;AQ	a1;H	L,W,L;A	L,(G)(T);C	f,E;R	a2;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	F,64a;A	J,68a;D	I,F;A	K,(G)(F);C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn12045(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G
A	l0+8(FP),I
A	l1+12(FP),K
A	64a,F;A	68a,J;C	E,W;C$262144,E;a2:H$28,W,L;D	L,L;A	F,(G)(L);H$24,W,F;D	F,F;A	E,(G)(F);H$16,W,F;D	F,F;A	f,(G)(F);H$12,W,F;D	F,F;A	J,(G)(F);H$4,I,I;D	I,I;A(G)(I),F;A	W,(G)(I);H$32,W,I;D	I,I;A	F,(G)(I);H$28,K,E
A E,r0+16(FP)
d(Z)
a3:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn13216(SB),$128-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),F;A	80(E),J;A	J,100a;X$16,J,L;A	L,80(E);C	·_consts+1040(SB),P;c(F)(P),P;D	I,T;k	P,(F)(T);C	·_consts+1048(SB),P;u(F)(P),P;H$1,I,T;D	T,T;AD	P,(F)(T);C	·_consts+1056(SB),P;C(F)(P),P;H$4,I,T;D	T,T;C	P,(F)(T);C	·_consts+1064(SB),P;A(F)(P),P;H$12,I,T;D	T,T;A	P,(F)(T);C	·_consts+1072(SB),P;C(F)(P),P;H$16,I,T;D	T,T;C	P,(F)(T);X$8,J,J;D	J,J;C	J,112a;C	f,(F)(J);D	L,J;C	J,104a;C	f,(F)(J);A	80(E),J;A	J,96a;X$16,J,L;A	L,80(E);C	·_consts+1080(SB),L;A(F)(L),I;X$8,J,G;C$1,K;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn37745(SB);A 40a,E
C	m+0(FP),F
C	32(F),J;V	E,a0;C	·_consts+40(SB),I;A	E,(J)(I);A	100a,E;A	96a,I;C	112a,G;C$1000000000,L;C	104a,P;R	a1;a0:A	100a,E;X$4,E,I;D	I,I;A	f,(J)(I);A	96a,I;X$8,I,K;D	K,K;C(J)(K),K;Ag$1,K,G;C$-8543223759426509416,L;As	L,G,G;Ag$28,G,G;C$1000000000,L;MSUB	G,K,L,K;C	104a,P;C	G,(J)(P);C	112a,G;A	K,(J)(G);a1:A	I,80(F);A(J)(G),I;C(J)(P),K;C	·_consts+1088(SB),G;C(J)(G),G
A	l0+8(FP),P
H$32,P,T;D	T,T;C	G,(J)(T);C	·_consts+1096(SB),G;C(J)(G),G;H$40,P,T;D	T,T;C	G,(J)(T);C	·_consts+1104(SB),G;C(J)(G),G;H$48,P,T;D	T,T;C	G,(J)(T);C	·_consts+1112(SB),G;C(J)(G),G;H$24,P,P;D	P,P;MADD	L,I,K,I;X	G,I,I;C	I,(J)(P);A	E,80(F)
d(Z)

TEXT ·Fn13244(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),K;A	96(E),G;X	G,K,G;Q$65536,G;Ah	a1;C	32(E),G;X$32,K,K;A	K,80(E);H$204,I,K;D	K,K;c(G)(K),K;AO$4,K,a0;R	a5;a0:C$1,I;R	a3;a1:O Hp0(SB);a2:Aa$0;R	a2;a3:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a4:C	K,I;a5:H$140,I,K;D	K,K;A(G)(K),K;V	K,a8;Q$1,K;g	a6;H$144,I,K;D	K,K;A(G)(K),K;H$204,K,F;D	F,F;c(G)(F),F;AI$4,F,a4;C$1,I;R	a3;a6:H$144,I,K;D	K,K;A(G)(K),K;H$20,K,F;D	F,F;A(G)(F),F;V	F,a7
C	E,m+0(FP)
H$8,K,J;D	J,J;H$16,K,K;D	K,K;A(G)(J),J;A	J,84a;A(G)(K),K;R	aa;a7:C	f,I;R	a3;a8:C	f,I;R	a3;a9:AR$2,J,L;s$16,L,L;X	L,K,L;H$32,L,K;X$1,F,F;aa:H$8,K,L;D	L,L;c(G)(L),L;V	L,ag;D	K,L;A	80(E),P;A	96(E),T;X	T,P,T;A(G)(L),L;Q$65536,T;Ah	ah;X$32,P,P;A	P,80(E);H$204,L,P;D	P,P;c(G)(P),P;AI$4,P,ab;C$1,I;R	af;ab:H$140,L,P;D	P,P;A(G)(P),P;V	P,ae;Q$1,P;g	ac;H$144,L,L;D	L,L;A(G)(L),L;H$204,L,P;D	P,P;c(G)(P),P;AI$4,P,ab;C$1,I;R	af;ac:H$144,L,L;D	L,L;A(G)(L),L;H$20,L,P;D	P,P;A(G)(P),P;M	P,ad;C	f,I;R	af;ad:A	K,76a;A	F,68a;H$8,L,T;D	T,T;H$16,L,L;D	L,L;A(G)(T),T;A	T,80a;A(G)(L),L;R	am;ae:C	f,I;af:A	80(E),L;H$32,L,L;A	L,80(E);M	I,ak;ag:Q$1,F;g	a9;R	aj;ah:O Hp0(SB);ai:Aa$0;R	ai;aj:C	f,I;R	a3;ak:C$1,I;R	a3;al:AR$2,T,W;s$16,W,W;X	W,L,W;H$32,W,L;X$1,P,P;am:H$8,L,W;D	W,W;c(G)(W),W;V	W,an;A	L,72a;A	P,64a;D	L,K;A(G)(K),I;C E,8a;A I,16a;O ·Fn13244(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;M	E,ao;C	K,E;A	76a,K;A	68a,F;A	84a,J;A	72a,L;A	64a,P;A	80a,T;an:Q$1,P;g	al;C	f,I;R	af;ao:C	K,E;A	76a,K;A	68a,F;A	84a,J;C$1,I;R	af

TEXT ·Fn13273(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$24,I,G;D	G,G;H$20,I,F;D	F,F;A(K)(G),G;A(K)(F),F;V	F,a3;H$16,I,I;D	I,I;AR$5,F,J;A(K)(I),I;X$32,J,L;AI$5,L,a0;C	I,L;R	a2;a0:H$8,I,L;D	L,L;c(K)(L),L;Q$12,L;g	a1;D	I,L;A(K)(L),L;H$8,L,L;D	L,L;c(K)(L),L;X$1,G,P;Q$0,L;t	NE,G,P,G;a1:H$32,I,L;a2:Q$32,J;g	a5;a3:C	G,E
A E,r0+16(FP)
d(Z)
a4:C	J,L;a5:H$8,L,J;D	J,J;c(K)(J),J;Q$12,J;g	a6;D	L,J;A(K)(J),J;H$8,J,J;D	J,J;c(K)(J),J;X$1,G,P;Q$0,J;t	NE,G,P,G;a6:H$40,L,J;D	J,J;c(K)(J),J;Q$12,J;g	a7;H$32,L,J;D	J,J;A(K)(J),J;H$8,J,J;D	J,J;c(K)(J),J;X$1,G,P;Q$0,J;t	NE,G,P,G;a7:H$64,L,J;H	F<<5,I,L;Q	J,L;g	a4;R	a3

TEXT ·Fn13336(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$20,I,F;D	F,F;D	K,K;H$8,I,J;D	J,J;A(G)(F),F;A(G)(K),K;A(G)(J),J;AI$2,J,a1;Q	F,K;AG	a0;H$16,I,L;D	L,L;A(G)(L),L;H	K<<4,L,L;H$8,L,L;R	aa;a0:C	f,E;R	a3;a1:Q	F,K;AG	a2;H$16,I,L;D	L,L;A(G)(L),L;H	K<<5,L,L;H$8,L,L;R	a5;a2:C	f,E;a3:
A E,r0+16(FP)
d(Z)
a4:H$32,L,L;a5:D	L,P;c(G)(P),P;M	P,a6;H$1,K,K;Q	K,F;g	a4;C	f,E;R	a3;a6:Q	F,K;AZ	a7;C	f,E;R	a3;a7:H$16,I,I;D	I,I;A(G)(I),I;AO$2,J,a8;H	K<<5,I,E;R	a3;a8:H	K<<4,I,E
A E,r0+16(FP)
d(Z)
a9:H$16,L,L;aa:D	L,P;c(G)(P),P;M	P,a6;H$1,K,K;Q	K,F;g	a9;C	f,E;R	a3

TEXT ·Fn13574(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),P;C	·_consts+1120(SB),T;A(P)(T),T;M	T,a0;C$28090144,F;R	a1;a0:C$1,I;C$92,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),P
A	l1+12(FP),K
A	l2+16(FP),G
C	E,F
C	m+0(FP),E
a1:A	F,100a;D	F,T;C$1125899906842625,W;C	W,(P)(T);H$44,F,T;D	T,T;C	f,(P)(T);H$16,G,T;D	T,T;A(P)(T),F;H$20,G,G;Q$0,K;C$8508462,P;C$8515686,T;t	NE,P,T,J;C$9582906,I;C$1,K;C$5,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn13786(SB);A 40a,E
C	m+0(FP),P
A	40(P),T
A	l1+12(FP),W
Q$0,W;M	T,a2;AA	NE,I;C$9897,K;C$9898,G;t	NE,K,G,K;C	32(P),G;A	100a,F;H$24,F,J;D	J,J;A	I,(G)(J);H$20,F,J;D	J,J;A	I,(G)(J);H$8,F,I;D	I,I;A	E,(G)(I)
A	l0+8(FP),I
H$20,I,J;D	J,J;A(G)(J),J;H$52,F,L;D	L,L;A	I,(G)(L);H$16,F,I;D	I,I;A	f,(G)(I);H$12,F,I;D	I,I;A	J,(G)(I);H$72,F,I;D	I,I;A	f,(G)(I);H$68,F,I;D	I,I
A	l2+16(FP),J
A	J,(G)(I);H$60,F,I;D	I,I;A	f,(G)(I);H$56,F,I;D	I,I;A	K,(G)(I);H$28,F,I;D	I,I;C$28094288,K;A	K,(G)(I);C	F,E
A E,r0+24(FP)
d(Z)
a2:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn13599(SB),$64-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$9,K,F;D	F,F;c(G)(F),J;V	J,a0
C	E,m+0(FP)
H$8,K,J;D	J,J;c(G)(J),J;Q$10,J;g	a1;D	K,J;A(G)(J),J;H$24,J,L;D	L,L;A(G)(L),L;V	L,a1;H$16,I,L;D	L,L;A(G)(L),L;H$224,L,P;D	P,P;A(G)(P),P;X	I,K,T;X$32,T,W;A	W,W;H	W->2,P,P;D	P,P;A(G)(P),P;M	P,a5;H$124,L,P;D	P,P;A(G)(P),P;V	P,a6;H$120,L,L;D	L,L;A(G)(L),L;AR$5,P,P;R	a9;a0:
d(Z)
a1:c(G)(F),F;V	F,a0;D	K,K;A(G)(K),I;D	I,K;A(G)(K),F;X$1,F,J;A	J,(G)(K);Q$1,F;l	a3;H$4,I,K;D	K,K;A(G)(K),K;Q$26,K;g	a2;H$17,I,K;D	K,K;c(G)(K),K;AI$1,K,a0;H$8,I,F;D	F,F;A(G)(F),I;H$4,I,F;D	F,F;A(G)(F),K;a2:C$-1008,G;AM	G,K;g	a0;C E,8a;A I,16a;O ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),K;M	K,a4;R	a0;a3:C E,8a;A I,16a;O ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),K;M	K,a4
d(Z)
a4:
d(Z)
a5:H$28,P,L;D	L,L;A(G)(L),L;AM$33554431,L;l	a1
A	K,l1+12(FP)
C	F,48a;H$24,J,I;C	P,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn12097(SB)
C	m+0(FP),E
A	40(E),G;M	G,a4;C	32(E),G
A	l1+12(FP),K
C	48a,F;R	a1;a6:C	f,I;a7:C	I,P;R	a5;a8:X$32,P,P;H$32,L,L;a9:H$8,L,W;D	W,W;c(G)(W),W;V	W,aa;D	L,W;A(G)(W),W;D	W,U;A(G)(U),U;Q	T,U;l	ab;aa:Q$32,P;g	a8;R	a6;ab:C	W,I;R	a7

TEXT ·Fn13980(SB),$96-12
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	ab;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),F;X$32,G,G;A	G,80(E);C	·_consts+1128(SB),G;A(F)(G),G;V	G,a4;A	G,76a;C	G,I;C$69,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;D	E,J;c(F)(J),J;Q$69,J;t	EQ,E,f,J;M	J,a1;C	G,E;A	76a,I;C$101,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;D	E,J;c(F)(J),J;Q$101,J;t	EQ,E,f,J;M	J,a1;C	G,E
A	l0+8(FP),I
R	a4;a1:C	·_consts+1144(SB),J;c(F)(J),J;Q$7,J;l	a3;C	·_consts+944(SB),K;A(F)(K),K;H$296,K,K;D	K,K;A(F)(K),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn11840(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),G;C	·_consts+1144(SB),F;c(G)(F),F;Q$7,F;l	a2
A	l0+8(FP),I
C	G,F;R	a4;a2:C	G,F;C	E,G;a3:
A	l0+8(FP),I
D	I,J;A(F)(J),L;C	·_consts+1152(SB),P;A(F)(P),P;Q	L,P;g	a5;C	G,E;a4:C	·_consts+1136(SB),G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	aa;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	a9;C(q),K;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a6;C E,8a;O ·gcasmFwdFn13957(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a6;V	E,a8;C	32(I),F;C	·_consts+1160(SB),J;A(F)(J),F;C	I,E;C	F,I;C$10066,K
A	l0+8(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13968(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;C	F,I;R	a8;a5:C	J,80a;C	G,E;C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn13315(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),K;C	·_consts+1152(SB),G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn13279(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:
d(Z)
a7:C	32(K),I;C	80a,G;A	E,(I)(G);C	K,I;a8:A	80(I),E;H$32,E,E;A	E,80(I)
d(Z)
a9:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn13997(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),I;A	I,68a;X$176,I,I;A	I,100a;A	I,80(E);C E,8a;O ·gcasmFwdFn37763(SB)
C	m+0(FP),E
A	l0+8(FP),I
C$61,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);A 24a,E
C	m+0(FP),I
C	32(I),K
A	l0+8(FP),G
Q	G,E;l	a3;D	E,F;c(K)(F),F;X	G,E,J;M	F,a2;C	·_consts+1168(SB),F;A(K)(F),F;V	F,a1;D	F,L;A(K)(L),L;V	L,a0;A	J,88a;H$4,F,F;R	af;a0:C	f,E;R	a4;a1:C	f,E;R	a4;a2:C	f,E;R	a4;a3:C	f,E;a4:M	E,a5;C$-1,E;R	ab;a5:D	E,F;c(K)(F),F;M	F,a6;C$-1,E;R	ab;a6:A	E,96a
A	l1+12(FP),F
AF$4,F,K;C	f,G;C	E,F;C	I,E;C	F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14064(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a9;AI$31,E,a7;C	32(F),J;A	100a,G;D	G,L;A	96a,P;A	P,(J)(L);C	·_consts+1176(SB),L;A(J)(L),I;A	I,76a;C	F,E;C$9736677,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37939(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a9;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn37926(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a9;C E,8a;O ·gcasmFwdFn13860(SB)
C	m+0(FP),I
A	40(I),I;M	I,a9;O Hp0(SB);R	ad;a7:A	E,92a;A	68a,G;X$144,G,K;C	E,I;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn14066(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a9;M	E,a8;C	32(G),K;A	68a,F;X$120,F,J;D	J,J;A(K)(J),K;s$61440,K,K;Q$4096,K;l	aa;a8:C	G,E;A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn14042(SB);A 24a,E
C	m+0(FP),E
C	32(E),K;A	68a,G;X$160,G,F;D	F,F;A	96a,J;A	J,(K)(F);C	·_consts+1176(SB),F;A(K)(F),I;A	I,72a;X$160,G,G;C$9744120,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37939(SB);A 32a,E
C	m+0(FP),E
A	40(E),K;M	K,a9;A	72a,I;C E,8a;A I,16a;O ·gcasmFwdFn37926(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a9;C E,8a;O ·gcasmFwdFn13860(SB)
C	m+0(FP),I
A	40(I),I;M	I,a9;O Hp0(SB);R	ac;a9:C	f,E
A E,r0+16(FP)
d(Z)
aa:C	G,I;A	92a,E;ab:A	68a,K;A	K,80(I)
A E,r0+16(FP)
d(Z)
ac:R	ac;ad:R	ad;ae:H$4,L,T;C	F,I
A	l0+8(FP),G
A	88a,J;C	P,L;C	T,F;af:A	L,84a;A	F,80a;C	I,E;C	G,I;C	L,K;C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn38000(SB);A 32a,E
C	m+0(FP),F
C	32(F),J;M	E,ag;A	88a,G;A	84a,L;H	L,G,L;D	L,P;c(J)(P),P;Q$61,P;g	ah;R	ai;ag:A	88a,G;ah:A	80a,L;D	L,P;A(J)(P),P;M	P,ae;R	aj;ai:H$1,L,E;C	F,I;C	J,K;R	a4;aj:C	F,I;C	J,K;C	f,E;R	a4

TEXT ·Fn14050(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),K;A	K,72a;X$32,K,G;A	G,80(E);C$4096,G;R	a1;a0:
C	m+0(FP),E
A	80a,G;a1:A	G,80a;H$1,G,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E;V	E,a3;A	E,84a
C	m+0(FP),I
w	120(I),(F,J);C	264(F),F;C	E,K;A	80a,G;C	J,E;O(F);A	80a,F;Q	F,E;AW	a2;A	E,80a
C	m+0(FP),E
A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB);A	80a,E;AI$31,E,a0
C	m+0(FP),I
C	32(I),K;C	·_consts+40(SB),G;C	f,F;X	E,F,J;A	J,(K)(G);R	a4;a2:
C	m+0(FP),G
C	32(G),F;A	84a,J;H	J,E,L;D	L,L;k	f,(F)(L);A	72a,L;X$4,L,P;D	P,P;A	J,(F)(P);R	a6;a3:
C	m+0(FP),I
C	f,F;a4:A	72a,K;A	K,80(I);C	F,E
A E,r0+16(FP)
d(Z)
a5:C	E,G;C	F,L;a6:X$4,L,I;X$24,L,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn14045(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a9;V	E,a8;C	32(G),F;A	72a,J;X$12,J,J;D	J,J;A(F)(J),I;C	G,E
A	l0+8(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);A 24a,E;V	E,a7
C	m+0(FP),G
A	72a,L;R	a6;a7:
C	m+0(FP),E
C	32(E),G;A	72a,F;X$24,F,J;D	J,J;A(G)(J),G;V	G,a5;A	G,76a;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),I
A	76a,F;R	a4;a8:C	G,E;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),I
C	32(I),K;C	·_consts+40(SB),G;C$43,F;A	F,(K)(G);C	f,F;R	a4;a9:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn14242(SB),$96-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;C	·_consts+1184(SB),G;A(K)(G),K;A	K,72a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a
C	m+0(FP),K
C	32(K),G;w	·_consts+1192(SB),(F,J);A(G)(F),F;H	E,F,L;H$1,L,L;A(G)(J),P;Q	L,P;AZ	a0;A	72a,I;R	a1;a0:H	L,L,F;A	F,(G)(J);Q$1,F;C$1,G;t	LS,G,F,G;C	K,E;A	72a,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn38025(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,a3;C	·_consts+1184(SB),J;A	E,(F)(J);C	·_consts+1192(SB),J;A(F)(J),J;C	G,K;C	F,G;C	E,I;C	J,F;A	76a,E;a1:V	E,a2;C	G,80a;H	I,F,I;C	E,G;C	K,E
A	l0+8(FP),K
C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	76a,E;C	80a,G;a2:C	·_consts+1192(SB),I;A(G)(I),K;H	E,K,E;A	E,(G)(I);C	·_consts+1184(SB),I;A(G)(I),I;H	I,E,E;D	E,E;k	f,(G)(E)
d(Z)
a3:C	·_consts+1176(SB),J;A(F)(J),F;C	G,E;C$9722571,I;C$24,K;C$1,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37951(SB);A 32a,E
C	m+0(FP),J
A	40(J),J;M	J,a4;O Hp0(SB);R	a5;a4:
d(Z)
a5:R	a5

TEXT ·Fn14253(SB),$80-8
N
C m+0(FP),E
C	32(E),G;C	·_consts+1208(SB),F;A(G)(F),F;V	F,a2
C	E,m+0(FP)
w	·_consts+1216(SB),(F,J);A(G)(F),I;A(G)(J),G;AR$2,G,G;H	G<<1,G,G;H$12,G,G;Q$1,G;C$1,F;t	LS,F,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn38025(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,a3;C	·_consts+1216(SB),I;A	E,(F)(I);C	·_consts+1224(SB),I;A(F)(I),K;H$1,K,G;A	G,(F)(I);AR$2,K,I;H	I<<1,I,I;w	·_consts+1232(SB),(K,G);A(F)(K),K;A(F)(G),G;H	I,E,E;Q	K,G;AT	a0;C	·_consts+1248(SB),I;A(F)(I),I;H	K<<2,I,I;D	I,I;A(F)(I),I;R	a1;a0:C	f,I;a1:D	E,K;A	I,(F)(K);C	·_consts+1256(SB),I;C(F)(I),I;H$4,E,E;D	E,E;C	I,(F)(E);C	·_consts+1256(SB),E;C	f,(F)(E);a2:
d(Z)
a3:C	·_consts+1176(SB),J;A(F)(J),F;C	G,E;C$9722571,I;C$24,K;C$1,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37951(SB);A 32a,E
C	m+0(FP),J
A	40(J),J;M	J,a4;O Hp0(SB);R	a5;a4:
d(Z)
a5:R	a5

TEXT ·Fn14266(SB),$96-8
N
C m+0(FP),E
C	32(E),J;C	·_consts+1208(SB),L;A(J)(L),L;Q$0,L;AL	a4;a0:C	·_consts+1264(SB),L;C	·_consts+1192(SB),P;A(J)(L),I;A(J)(P),G;V	G,a1;A	I,76a;C	·_consts+1184(SB),L;A(J)(L),J;C$1,K;C	I,F;C	J,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37951(SB);A 32a,E
C	m+0(FP),E
A	40(E),J;M	J,a2;C	32(E),K;C	·_consts+1192(SB),G;A	f,(K)(G);A	76a,I;a1:C E,8a;A I,16a;O ·gcasmFwdFn37926(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),G;C	·_consts+1176(SB),F;A(G)(F),K;A	K,72a;C$7,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn37942(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a2;A	72a,I;C E,8a;A I,16a;O ·gcasmFwdFn37926(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,a2
d(Z)
a2:
d(Z)
a3:C	G,L;C	K,J;a4:X$1,L,G;C	·_consts+1208(SB),F;A	G,(J)(F);C	·_consts+1256(SB),F;A(J)(F),F;H	G<<4,F,G;A	G,80a;D	G,G;A(J)(G),I;A	I,84a;C	·_consts+1272(SB),G;A(J)(G),K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);A 24a,E;M	E,a5
C	m+0(FP),E
A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),K;C	·_consts+1208(SB),G;A(K)(G),G;Q$0,G;AL	a3;C	K,J;R	a0;a5:
C	m+0(FP),E
C	32(E),G;A	80a,F;H$4,F,F;D	F,F;A(G)(F),K;A	84a,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn14251(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
d(Z)

TEXT ·Fn14290(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,76a;X$32,L,P;A	P,84a;A	P,80(E);C	·_consts+1280(SB),T;c(J)(T),W;M	W,a0;C$1,L;k	L,(J)(T);C$28158952,I;C$8,K;C	f,G;C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3
A	l1+12(FP),K
a0:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;C$28158952,I
A	l1+12(FP),K
C	E,G
C	m+0(FP),E
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),K
C	32(K),G;V	E,a1;D	E,E;A(G)(E),E;R	a2;a1:A	84a,F;D	F,F;C$8884994,J;A	J,(G)(F);C	K,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn11493(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;A	76a,F;X$28,F,I;C	f,G;C	E,F;C	K,E;C	F,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14291(SB)
C	m+0(FP),E
A	40(E),F;M	F,a3;C	32(E),G;A	76a,F;X$20,F,F;D	F,F;A	f,(G)(F);C$1,I;C$20,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11492(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;A	E,80a;C	E,I;A	84a,K;C$1,F;C	G,E;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11585(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	76a,F;X$8,F,J;D	J,J;C$13,L;A	L,(G)(J);X$16,F,J;D	J,J;A	80a,L;A	L,(G)(J);X$16,F,F;C$28158952,I;C	E,G;C	K,E
A	l1+12(FP),K
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13292(SB)
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G;A	80a,E;a2:H$4,E,E;D	E,E;C(G)(E),E
A	l0+8(FP),I
D	I,I;C	E,(G)(I);A	76a,E;A	E,80(K)
d(Z)
a3:
d(Z)

TEXT ·Fn143(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$16,I,G;D	G,G;A(K)(G),G;A	G,72a;H$24,G,F;D	F,F;C	F,80a;A(K)(F),F;H$16,G,G;D	G,G;A(K)(G),K;MVN	K,K;AH$30,K,$1,K;X	K,F,K;AR$4,K,K;H$64,K,I;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;A	E,76a;C	32(K),G;H$8,E,F;D	F,F;C	F,96a;C	f,(G)(F);D	E,F;C	F,88a;C	f,(G)(F);H$16,E,I;A	I,68a;C	K,E;A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),G;A	76a,F;H$40,F,J;D	J,J;A	f,(G)(J);C	80a,J;A(G)(J),J;V	J,a4;A	72a,L;H$19,L,P;D	P,P;c(G)(P),P;AI$1,P,a0;H$216,L,P;D	P,P;A(G)(P),P;M	P,a1;a0:H$32,L,P;R	a2;a1:C	·_consts(SB),T;A(G)(T),T;H	P,T,T;D	T,T;A(G)(T),P;a2:D	P,P;A(G)(P),P;D	L,L;c(G)(L),L;H$48,F,T;H	J<<4,P,W;Q$1,L;g	ae;s$3,J,L;M	L,ac;R	a8;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:A	68a,I
A	l0+8(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn13604(SB)
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),K
A	l0+8(FP),G
X$12,G,F;D	F,F;A(K)(F),F;A	76a,J;H$4,J,L;D	L,L;A	F,(K)(L);X$7,G,F;D	F,F;c(K)(F),F;H$9,J,L;D	L,L;k	F,(K)(L);X$4,G,F;D	F,F;A(K)(F),F;V	F,a6;H$4,F,L;D	L,L;c(K)(L),L;AO$6,L,a5;D	F,L;A(K)(L),P;H$1,P,P;A	P,(K)(L);a5:H$12,J,J;D	J,J;A	F,(K)(J);a6:X$8,G,F;D	F,F;c(K)(F),F;C	96a,J;k	F,(K)(J);X$16,G,G;D	G,G;A(K)(G),I;V	I,a7;C E,8a;A I,16a;O ·gcasmFwdFn374(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),I;C	88a,K;A	E,(I)(K);a7:A	68a,E
A E,r0+16(FP)
d(Z)
a8:X$1,J,J;s$268435455,J,J;Q$3,J;AG	aa;R	a4;a9:H$64,T,T;C	J,P;aa:H$8,P,J;D	J,J;C(G)(J),J;H$8,T,L;D	L,L;C	J,(G)(L);D	P,J;C(G)(J),J;D	T,L;C	J,(G)(L);H$24,P,J;D	J,J;C(G)(J),J;H$24,T,L;D	L,L;C	J,(G)(L);H$16,P,J;D	J,J;C(G)(J),J;H$16,T,L;D	L,L;C	J,(G)(L);H$40,P,J;D	J,J;C(G)(J),J;H$40,T,L;D	L,L;C	J,(G)(L);H$32,P,J;D	J,J;C(G)(J),J;H$32,T,L;D	L,L;C	J,(G)(L);H$48,P,J;D	J,J;C(G)(J),J;H$48,T,L;D	L,L;C	J,(G)(L);H$56,P,J;D	J,J;C(G)(J),J;H$56,T,L;D	L,L;C	J,(G)(L);H$64,P,J;Q	J,W;g	a9;R	a4;ab:X$1,L,L;ac:H$8,P,U;D	U,U;C(G)(U),U;H$8,T,Y;D	Y,Y;C	U,(G)(Y);D	P,U;C(G)(U),U;D	T,Y;C	U,(G)(Y);H$16,T,T;H$16,P,P;Q$1,L;g	ab;R	a8;ad:H$16,T,T;C	J,P;ae:H$4,P,J;D	J,J;A(G)(J),J;D	P,L;A(G)(L),L;H$8,P,U;D	U,U;A(G)(U),U;H$8,T,Y;D	Y,Y;A	U,(G)(Y);H$4,T,Y;D	Y,Y;A	J,(G)(Y);D	T,J;A	L,(G)(J);AM$65280,U;l	af;D	L,J;A(G)(J),L;H$1,L,L;A	L,(G)(J);af:H$12,P,J;D	J,J;A(G)(J),J;H$12,T,L;D	L,L;A	J,(G)(L);H$16,P,J;Q	J,W;g	ad;R	a4

TEXT ·Fn14302(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;X$16,J,G;A	G,80(E);C	·_consts+1288(SB),L;A(F)(L),L;M	L,a0;C	f,P;R	a3;a0:C	·_consts+1296(SB),P;A(F)(P),P;R	a2;a1:X$1,L,L;H$176,P,P;a2:H$68,P,T;D	T,T;A(F)(T),T;Q	T,I;l	a3;Q$1,L;g	a1;C	f,P;a3:D	K,L;c(F)(L),L;Q$2,L;g	a5;H$16,K,L;D	L,L;c(F)(L),L;AO$0,L,a5;H$24,P,L;D	L,L;c(F)(L),L;AO$3,L,a5;H$8,K,L;D	L,L;A(F)(L),L;V	L,a6;Q	L,I;l	a5;H$16,I,P;D	P,P;c(F)(P),P;AI$0,P,a9;H$312,L,P;D	P,P;A(F)(P),P;V	P,a4;H$328,L,L;D	L,L;A(F)(L),L;X$1,P,P;R	ac;a4:C	f,P;R	aa;a5:A	J,80(E);C	f,E
A E,r0+16(FP)
d(Z)
a6:
C	E,m+0(FP)
H$4,K,L;D	L,L;A(F)(L),L;H$4,I,P;D	P,P;A(F)(P),P;X$12,J,J;D	J,J;H$20,P,P;A	P,(F)(J);D	G,J;H$20,L,L;A	L,(F)(J);C$1,I;C$8767672,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13872(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7;O Hp0(SB);R	a8;a7:C	f,E
A E,r0+16(FP)
d(Z)
a8:R	a8;a9:H$8,L,L;D	L,L;A(F)(L),L;Q	L,I;AA	EQ,P;l	aa;M	L,a9;aa:M	P,a5;R	a6;ab:H$4,L,L;X$1,P,P;ac:D	L,T;A(F)(T),T;Q	T,I;AA	EQ,T;l	ad;M	P,ab;C	T,P;R	aa;ad:C	T,P;R	aa

TEXT ·Fn14479(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),G;H$68,I,F;D	F,F;A(G)(F),K;H$96,K,F;D	F,F;H$100,K,J;D	J,J;A(G)(F),L;A(G)(J),P;V	P,a5;C	J,80a;M	L,a0;C	·_consts+1304(SB),F;H	I,F,F;D	F,F;A(G)(F),F;H$288,F,F;D	F,F;C(G)(F),F;D	K,L;ROR$32,F,F;C	F,(G)(L);a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,76a;C	·_consts+1312(SB),F;H	I,F,F;D	F,F;A(G)(F),I;C E,8a;S(I,K),16a;O ·gcasmFwdFn14718(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a1;A	E,72a;C	32(G),F;H$60,E,J;D	J,J;C$1,L;A	L,(F)(J);H$44,E,J;D	J,J;C$5,L;A	L,(F)(J);A	76a,J;H$48,J,J;D	J,J;C(F)(J),J;H$36,E,L;D	L,L;C	J,(F)(L);C	·_consts+1312(SB),J
A	l0+8(FP),L
H	L,J,J;D	J,J;A(F)(J),I;C	80a,J;A(F)(J),J;A	J,68a;H$8,J,J;D	J,J;A(F)(J),K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn14437(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a1;C	32(G),F;A	72a,J;H$32,J,L;D	L,L;A	E,(F)(L);A	68a,L;H$4,L,P;D	P,P;A(F)(P),P;H$28,J,J;D	J,J;A	P,(F)(J);H$12,L,J;D	J,J;A(F)(J),K;C	G,E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn14474(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(G),I;A	72a,K;H$20,K,G;D	G,G;A	E,(I)(G);A	76a,G;H$104,G,F;D	F,F;A(I)(F),F;C	80a,J;A(I)(J),L;X	F,L,L;Am$4,L,$28,L;H$1,L,L;H$112,G,G;D	G,G;A(I)(G),G;Q	L,G;AW	a3;H	L<<4,F,G;R	a4;a3:C	f,G;a4:A	G,(I)(J);C	K,E
A E,r0+16(FP)
d(Z)
a5:A	f,(G)(F);C	L,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn14541(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$12,K,J;D	J,J;H$28,K,L;D	L,L;A(F)(J),G;A(F)(L),J;V	J,a0;D	J,J;A(F)(J),J;Q$84,J;l	aa;a0:D	K,J;A(F)(J),J;M	J,ab;a1:M	G,a2;C	f,J;R	a3;a2:H$44,G,J;D	J,J;A(F)(J),J;Q$4,J;AA	EQ,J;a3:V	J,a4
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	L,64a;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14543(SB)
C	m+0(FP),F
A	40(F),J;M	J,a9;C	32(F),F
A	l0+8(FP),I
A	l1+12(FP),K
C	64a,L;a4:H$16,K,E;D	E,E;A(F)(E),E;M	E,a5;C	f,K;R	a6;a5:H$44,E,K;D	K,K;A(F)(K),K;Q$4,K;AA	EQ,K;a6:V	K,aa;H$68,I,I;D	I,I;A(F)(I),I;M	E,a7;C	f,K;R	a8;a7:H$44,E,K;D	K,K;A(F)(K),K;Q$4,K;AA	EQ,K;a8:V	K,aa;H$40,E,K;D	K,K;A(F)(K),G;H$36,E,E;D	E,E;A(F)(E),E;Q	G,E;AG	aa;H$84,I,E;D	E,E;A(F)(E),E;H	E,G,E;X$1,E,E;D	E,E;c(F)(E),E;Q$32,E;g	aa;X$1,G,E;A	E,(F)(K);A(F)(L),E;H$16,E,E;D	E,E;A(F)(E),E;C$1040,K;s	K,E,E;Q$16,E;g	aa;H$16,I,E;D	E,E;C$1,I;A	I,(F)(E);R	aa;a9:
d(Z)
aa:
d(Z)
ab:H$28,J,P;D	P,P;A(F)(P),P;V	P,ac;H$20,P,P;D	P,P;A(F)(P),P;C$10135,T;Q	T,P;l	aa;ac:D	J,J;A(F)(J),J;M	J,ab;R	a1

TEXT ·Fn14569(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$20,K,J;D	J,J;A(F)(J),J;M	J,ae;a0:H$32,K,J;D	J,J;A(F)(J),G;V	G,a8;C	J,128a;H$28,K,L;D	L,L;A(F)(L),L;V	L,a1;D	L,L;A(F)(L),F;X$84,F,F;Q$19,F;AQ	a1;A	F,F;s$31,F,F;C$1,L;AR	F,L,F;C$525313,P;AM	P,F;g	a7;a1:H$924,I,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14573(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;C	32(F),K;V	E,a2;H$20,E,G;D	G,G;A(K)(G),G;R	a3;a2:C	f,G;a3:C$10135,J;Q	J,G;l	a5;C	128a,G;A(K)(G),G;A	G,88a;D	G,G;k(K)(G),I;A	I,124a;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E;A	E,100a
C	m+0(FP),E
C	32(E),K;C	·_consts+1328(SB),G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	100a,F;Q	F,E;g	a4;A	124a,E;C$8450764,I;A	88a,F;R	ac;a4:A	88a,E;C$8450764,I;R	a9;a5:C$1,E
A E,r0+16(FP)
d(Z)
a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	L,E
A E,r0+16(FP)
d(Z)
a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:D	E,K;k(G)(K),K;D	I,I;k(G)(I),I;Q	K,I;C$1,I;C$-1,K;t	LT,I,K,I;aa:Q$0,I;AA	EQ,E
A E,r0+16(FP)
d(Z)
ab:A	112a,E;A	116a,I;A	120a,F;ac:AM$255,E;l	ad;A	I,116a;H$1,F,F;A	F,120a;D	F,F;k(G)(F),I;A	I,112a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E;A	E,96a
C	m+0(FP),E
C	32(E),K;A	116a,G;H$1,G,G;A	G,116a;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	96a,F;Q	F,E;l	ab;A	120a,E;A	116a,I;R	a9;ad:C	f,I;R	aa;ae:H$4,J,L;D	L,L;A(F)(L),L;V	L,af;D	L,L;A(F)(L),L;Q$164,L;l	ag;af:D	J,J;A(F)(J),J;M	J,ae;R	a0;ag:H$24,J,K;D	K,K;A(F)(K),K;V	K,ai;A	K,92a;D	K,K;k(F)(K),I;A	I,84a;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E;A	E,108a
C	m+0(FP),E
C	32(E),K;C	·_consts+1320(SB),G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	108a,F;Q	F,E;g	ah;A	84a,E;C$8873963,I;A	92a,F;R	am;ah:A	92a,E;C$8873963,I;R	aj;ai:C	f,E
A E,r0+16(FP)
d(Z)
aj:D	E,K;k(G)(K),K;D	I,I;k(G)(I),I;Q	K,I;C$1,E;C$-1,I;t	LT,E,I,I;ak:M	I,ai
A E,r0+16(FP)
d(Z)
al:A	72a,E;A	76a,I;A	80a,F;am:AM$255,E;l	an;A	I,76a;H$1,F,F;A	F,80a;D	F,F;k(G)(F),I;A	I,72a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E;A	E,104a
C	m+0(FP),E
C	32(E),K;A	76a,G;H$1,G,G;A	G,76a;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn14713(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	104a,F;Q	F,E;l	al;A	80a,E;A	76a,I;R	aj;an:C$1,E;C	f,I;R	ak

TEXT ·Fn14722(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;Ah	a0;X$32,F,F;C	32(E),J;A	F,80(E);H$20,K,F;C	F,K;C	f,L;R	a3;a0:O Hp0(SB);a1:Aa$0;R	a1;a2:C	F,L;a3:D	F,F;A(J)(F),F;V	F,a5;Q	F,G;g	a2;D	G,F;A(J)(F),F;V	L,a4;D	L,L;A	F,(J)(L);R	a5;a4:D	K,L;A	F,(J)(L);a5:
C	E,m+0(FP)
A	I,l0+8(FP)
A	G,l2+16(FP)
H$8,G,G;D	G,G;A(J)(G),K;C E,8a;S(I,K),16a;O ·gcasmFwdFn14716(SB)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G
A	l2+16(FP),F
H$12,F,F;D	F,F;A(G)(F),K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn14716(SB)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G;C	·_consts+1312(SB),F
A	l0+8(FP),J
H	J,F,F;D	F,F;A(G)(F),I
A	l2+16(FP),F
H$20,F,L;D	L,L;D	I,P;A(G)(P),P;H$8,P,P;D	P,P;A(G)(P),P;w	56(E),(T,W);A(G)(L),K;v	W,P;AG	ad;H	P<<4,T,G;w(G),(G,q);C	Ty8(SB),L;v	L,G;g	ac;C(q),G;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G;C	·_consts+1312(SB),F
A	l0+8(FP),J
H	J,F,F;D	F,F;A(G)(F),I
A	l2+16(FP),F
H$24,F,L;D	L,L;D	I,P;A(G)(P),P;H$8,P,P;D	P,P;A(G)(P),P;w	56(E),(T,W);A(G)(L),K;v	W,P;AG	ab;H	P<<4,T,G;w(G),(G,q);C	Ty8(SB),L;v	L,G;g	aa;C(q),G;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G;C	·_consts+1312(SB),F
A	l0+8(FP),J
H	J,F,F;D	F,F;A(G)(F),I;D	I,F;A(G)(F),F;H$8,F,F;D	F,F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty8(SB),F;v	F,G;g	a8;C(q),G
A	l2+16(FP),K
O(G)
C	m+0(FP),G
A	40(G),F;V	F,a7;a6:
d(Z)
a7:A	80(G),E;H$32,E,E;A	E,80(G)
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	G,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	G,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);Aa$0

TEXT ·Fn14989(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),E;C	·_consts+1336(SB),F;H	I,F,F;D	F,F;A(E)(F),F;V	G,a0;Q	F,K;g	a1;a0:V	G,a3;R	a2;a1:C	·_consts+1384(SB),G;H	I,G,G;D	G,G;A	F,(E)(G);C	·_consts+1336(SB),G;H	I,G,G;D	G,G;A	K,(E)(G);C	·_consts+1368(SB),G;H	I,G,G;D	G,G;A(E)(G),J;A	K,(E)(G);C	·_consts+1376(SB),G;H	I,G,G;D	G,G;X	F,J,F;H	F,K,F;A	F,(E)(G);C	K,F;a2:C	·_consts+1344(SB),K;H	I,K,K;D	K,K;A(E)(K),K;V	K,a3;C	·_consts+1352(SB),K;H	I,K,K;D	K,K;C(E)(K),K;CBZ	K,a3;C	·_consts+1360(SB),G;H	I,G,G;D	G,G;C(E)(G),G;v	K,G;AQ	a3;w	·_consts+1368(SB),(K,J);H	I,K,K;D	K,K;A(E)(K),K;X	K,F,F;H	I,J,I;D	I,I;A(E)(I),J;X	J,K,J;D	F,F;X	F,G,F;D	J,J;v	F,G;t	HS,F,f,G;v	J,G;t	LO,G,J,G;X	G,K,K;A	K,(E)(I);a3:
d(Z)

TEXT ·Fn15045(SB),$48-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	a9;a0:C	32(E),L;X$32,J,J;A	J,80(E);H$4,I,J;D	J,J;A(L)(J),J;H$8,K,P;D	P,P;A(L)(P),P;H$4,P,P;D	P,P;A(L)(P),P;Q	J,P;g	a4;H$36,K,I;D	I,I;A(L)(I),J;M	J,a1;H$24,K,J;D	J,J;A	F,(L)(J);H$16,K,F;D	F,F;A	G,(L)(F);C$1,G;A	G,(L)(I);H$56,K,I;D	I,I;A(L)(I),I;H$20,K,K;D	K,K;A	I,(L)(K);R	a5;a1:H$20,K,P;D	P,P;A(L)(P),P;H$56,K,T;D	T,T;A(L)(T),T;Q	P,T;g	a2;H$16,K,P;D	P,P;A(L)(P),P;Q	P,G;l	a3;a2:H$54,K,G;D	G,G;C$1,F;k	F,(L)(G);H$24,K,K;D	K,K;C$2,G;A	G,(L)(K);H$1,J,K;A	K,(L)(I);R	a5;a3:H$24,K,I;D	I,I;A(L)(I),K;Q$2,K;g	a5;A	F,(L)(I);R	a5;a4:H$8,I,J;D	J,J;A(L)(J),I;D	I,J;A(L)(J),J;H$28,J,J;D	J,J;A(L)(J),J;w	56(E),(L,P);v	P,J;AG	a8;H	J<<4,L,J;w(J),(J,q);C	Ty5(SB),L;v	L,J;g	a7
C	E,m+0(FP)
C(q),J;O(J)
C	m+0(FP),J
A	40(J),L;M	L,a6;C	J,E;a5:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a6:
d(Z)
a7:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Aa$0;R	a9

TEXT ·Fn15268(SB),$64-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;V	I,a7
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C E,8a;A I,16a;O ·gcasmFwdFn15260(SB)
C	m+0(FP),E
A	40(E),K;M	K,a5;C	32(E),G
A	l0+8(FP),I
H$32,I,F;D	F,F;A(G)(F),F;V	F,a2;H$288,I,F;D	F,F;C$1,J;A	J,(G)(F)
A	l2+16(FP),F
s$256,F,J;H$208,I,L;D	L,L;AH$8,J,$24,J;H$360,I,P;D	P,P;C$74000869,T;s	F,T,T;Q$0,J;AA	EQ,J;A	J,(G)(L);A(G)(P),J;C$6889572,L;s	J,L,J;AF	J,T,J;A	J,(G)(P);AI$8,F,a0;D	I,J;A(G)(J),J;H$72,J,J;D	J,J;C$10349,L;A	L,(G)(J);a0:AI$19,F,a1;H$296,I,F;D	F,F;A(G)(F),F;V	F,a1;C	F,I;C	f,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15099(SB)
C	m+0(FP),E
C	32(E),G
A	l0+8(FP),I
a1:H$364,I,F;D	F,F;A	f,(G)(F);R	a3;a2:H$288,I,F;D	F,F
A	l2+16(FP),J
s$1,J,L;A	L,(G)(F);AH$1,J,$31,F;H$16,I,L;D	L,L;AH$1,J,$1,P;A	P,(G)(L);H$268,I,L;D	L,L;AH$7,J,$1,P;A	P,(G)(L);H$104,I,L;D	L,L;AH$4,J,$1,P;A	P,(G)(L);H$360,I,L;D	L,L;A(G)(L),P;C$8087648,T;s	P,T,P;C$133921791,T;s	J,T,T;AF	P,T,P;A	P,(G)(L);H$276,I,L;D	L,L;s$6,F,F;AH$24,J,$8,P;s$8,P,P;AF	F,P,F;A	F,(G)(L);MVN	J,F;H$364,I,J;D	J,J;AH$12,F,$1,L;A	L,(G)(J);H$208,I,J;D	J,J;AH$8,F,$1,F;A	F,(G)(J);a3:
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn15293(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;M	E,a4;C	f,E;R	a6;a4:
A	l0+8(FP),I
C	E,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn15264(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:
A E,r0+24(FP)
d(Z)
a7:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn15337(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	I,a5
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),G;H$8,I,F;D	F,F;C	F,64a;A(G)(F),I;C E,8a;S(I,K),16a;O ·gcasmFwdFn15384(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;V	E,a6;C	32(G),I
A	l0+8(FP),K
H$216,K,G;D	G,G;A(I)(G),G;Q$1,G;g	a0;C	64a,G;A(I)(G),G;H$44,G,G;D	G,G;A(I)(G),G;R	a2;a0:Q$2,G;g	a1;C	64a,F;A(I)(F),F;H$48,F,F;D	F,F;A(I)(F),G;R	a2;a1:H$52,K,G;D	G,G;A(I)(G),G;M	G,a2;C	64a,F;A(I)(F),G;a2:H$16,G,F;D	F,F;A(I)(F),J;M	J,a3;H$12,G,J;D	J,J;A	E,(I)(J);R	a4;a3:H$28,E,L;D	L,L;A	J,(I)(L);H$24,J,J;D	J,J;A	E,(I)(J);a4:H$20,E,J;D	J,J;A	G,(I)(J);A	E,(I)(F);H$4,E,G;D	G,G;A(I)(G),G;Q$3,G;l	a5;H$36,K,K;D	K,K;A(I)(K),K;V	K,a5;H$28,K,K;D	K,K;A(I)(K),K;H$56,E,E;D	E,E;C$65535,G;Q	G,K;C$65535,G;t	HS,G,K,K;AD	K,(I)(E);a5:
d(Z)
a6:C	G,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),K;V	K,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn15340(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;V	I,a5
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),F;H$8,I,J;D	J,J;C	J,64a;A(F)(J),I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15377(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;V	E,a6;C	32(F),I
A	l0+8(FP),K
H$216,K,G;D	G,G;A(I)(G),G;Q$1,G;g	a0;C	64a,G;A(I)(G),G;H$44,G,G;D	G,G;A(I)(G),G;R	a2;a0:Q$2,G;g	a1;C	64a,F;A(I)(F),F;H$48,F,F;D	F,F;A(I)(F),G;R	a2;a1:H$52,K,G;D	G,G;A(I)(G),G;M	G,a2;C	64a,F;A(I)(F),G;a2:H$16,G,F;D	F,F;A(I)(F),J;M	J,a3;H$12,G,J;D	J,J;A	E,(I)(J);R	a4;a3:H$28,E,L;D	L,L;A	J,(I)(L);H$24,J,J;D	J,J;A	E,(I)(J);a4:H$20,E,J;D	J,J;A	G,(I)(J);A	E,(I)(F);H$4,E,G;D	G,G;A(I)(G),G;Q$3,G;l	a5;H$36,K,K;D	K,K;A(I)(K),K;V	K,a5;H$28,K,K;D	K,K;A(I)(K),K;H$56,E,E;D	E,E;C$65535,G;Q	G,K;C$65535,G;t	HS,G,K,K;AD	K,(I)(E);a5:
d(Z)
a6:C	F,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),K;V	K,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn15341(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	I,a5
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),G;H$8,I,F;D	F,F;C	F,64a;A(G)(F),I;C E,8a;S(I,K),16a;O ·gcasmFwdFn15389(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;V	E,a6;C	32(G),I
A	l0+8(FP),K
H$216,K,G;D	G,G;A(I)(G),G;Q$1,G;g	a0;C	64a,G;A(I)(G),G;H$44,G,G;D	G,G;A(I)(G),G;R	a2;a0:Q$2,G;g	a1;C	64a,F;A(I)(F),F;H$48,F,F;D	F,F;A(I)(F),G;R	a2;a1:H$52,K,G;D	G,G;A(I)(G),G;M	G,a2;C	64a,F;A(I)(F),G;a2:H$16,G,F;D	F,F;A(I)(F),J;M	J,a3;H$12,G,J;D	J,J;A	E,(I)(J);R	a4;a3:H$28,E,L;D	L,L;A	J,(I)(L);H$24,J,J;D	J,J;A	E,(I)(J);a4:H$20,E,J;D	J,J;A	G,(I)(J);A	E,(I)(F);H$4,E,G;D	G,G;A(I)(G),G;Q$3,G;l	a5;H$36,K,K;D	K,K;A(I)(K),K;V	K,a5;H$28,K,K;D	K,K;A(I)(K),K;H$56,E,E;D	E,E;C$65535,G;Q	G,K;C$65535,G;t	HS,G,K,K;AD	K,(I)(E);a5:
d(Z)
a6:C	G,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),K;V	K,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn15375(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	K,a7;C	32(E),G;C	·_consts+1392(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	ab;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	aa
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C(q),K;C$52,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a6;V	E,a7;A	E,68a;C	32(K),F;D	E,J;C	f,(F)(J);H$48,E,J;D	J,J;A	f,(F)(J);H$40,E,J;D	J,J;C	f,(F)(J);H$32,E,J;D	J,J;C	J,80a;C	f,(F)(J);H$24,E,L;D	L,L;C	f,(F)(L);H$16,E,L;D	L,L;C	f,(F)(L);H$8,E,L;D	L,L;C	L,72a;C	f,(F)(L);H$4,E,P;D	P,P;C$2,T;A	T,(F)(P)
A	l0+8(FP),I
V	I,a0;H$80,I,P;D	P,P;A(F)(P),F;M	F,a1;a0:C	K,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;C	32(K),G;R	a2;a1:C	K,E;C	F,I
A	l1+12(FP),K
C$-1,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15102(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;C	32(F),G;C	F,K;a2:C	72a,F;A	E,(G)(F);V	E,a5;C	80a,F
A	l0+8(FP),J
A	J,(G)(F);C	·_consts+1400(SB),F;A(G)(F),F;V	F,a4;C	·_consts+1408(SB),F;A(G)(F),G;V	G,a3;w	56(K),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(E,q);C	Ty7(SB),I;v	I,E;g	a8;C(q),G;C	K,E;A	68a,I;O(G)
C	m+0(FP),K
A	40(K),K;M	K,a6;A	68a,E
A E,r0+16(FP)
d(Z)
a3:A	68a,E
A E,r0+16(FP)
d(Z)
a4:A	68a,E
A E,r0+16(FP)
d(Z)
a5:C	K,E;A	68a,I;C E,8a;A I,16a;O ·gcasmFwdFn15363(SB)
C	m+0(FP),K
A	40(K),K;V	K,a7;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	f,E
A E,r0+16(FP)
d(Z)
a8:C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Aa$0

TEXT ·Fn15413(SB),$96-12
N
C m+0(FP),E
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	ae;a0:C	32(E),F;X$32,G,G;A	G,80(E);C	·_consts+1392(SB),G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	ad;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),I;v	I,G;g	ac
C	E,m+0(FP)
C(q),K;C$24,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a3;V	E,a4;A	E,76a;C	32(K),G;D	E,F;C	f,(G)(F);H$16,E,F;D	F,F;C	f,(G)(F);H$8,E,F;D	F,F;C	F,80a;C	f,(G)(F);H$4,E,F;D	F,F;C$18,J;A	J,(G)(F);C	K,E;C$8994066,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G;C	80a,F;A	E,(G)(F);V	E,a1;C	K,E;C$8792038,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G;A	76a,I;H$12,I,F;D	F,F;A	E,(G)(F);M	E,a5;C	80a,F;A(G)(F),F;V	F,a2;C	·_consts+496(SB),J;A(G)(J),G;w	56(K),(J,L);v	L,G;AG	ab;H	G<<4,J,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	aa;C(q),G;C	K,E;C	F,I;O(G)
C	m+0(FP),E
A	40(E),K;M	K,a3;C	32(E),G;C	E,K;a1:A	76a,I;H$12,I,F;D	F,F;A(G)(F),F;V	F,a2;C	·_consts+496(SB),J;A(G)(J),G;w	56(K),(J,L);v	L,G;AG	a9;H	G<<4,J,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	a8;C(q),G;C	K,E;C	F,I;O(G)
C	m+0(FP),E
A	40(E),K;M	K,a3;C	32(E),G;A	76a,I;C	E,K;a2:C	·_consts+496(SB),F;A(G)(F),G;w	56(K),(F,J);v	J,G;AG	a7;H	G<<4,F,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	a6;C(q),G;C	K,E;O(G)
C	m+0(FP),K
A	40(K),G;V	G,a4;a3:C	f,E
A E,r0+8(FP)
d(Z)
a4:C	f,I;a5:A	80(K),G;H$32,G,G;A	G,80(K);C	I,E
A E,r0+8(FP)
d(Z)
a6:C	G,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	G,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	G,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	G,E;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Aa$0;R	ae

TEXT ·Fn1543(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;M	I,a0;C	f,J;R	a2;a0:D	I,J;A(F)(J),J;M	J,a1;C	f,J;R	a2;a1:D	J,J;A(F)(J),J;a2:
C	E,m+0(FP)
V	J,a3;H$12,J,J;D	J,J;A(F)(J),J;V	J,a6;R	a5;a3:C$11,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;M	G,a4;C$-1,E
A E,r0+16(FP)
d(Z)
a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:H$4,J,L;D	L,L;A(F)(L),L;Q$1,L;l	a7;H$24,J,J;D	J,J;A(F)(J),J;M	J,a5;a6:C	f,J;a7:V	J,ag
A	I,l0+8(FP)
A	K,l1+12(FP)
C	·_consts+480(SB),L;H$36,J,P;D	P,P;A(F)(L),L;A(F)(P),P;M	P,a8;C	f,G;R	ad;a8:H$16,P,T;D	T,T;A(F)(T),W;Q	L,W;g	a9;C$1,G;R	ad;a9:s$1,W,U;Q$0,U;t	EQ,W,f,W;V	W,aa;C	f,G;R	ad;aa:A	J,72a;A	L,68a;C	T,80a;H$8,P,G;D	G,G;A(F)(G),I;C	L,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15581(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;M	E,ab;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;C	f,G;R	ad;ab:C	80a,J;A(F)(J),L;V	L,ac;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;C$1,G;R	ad;ac:A	68a,L;A	L,(F)(J);C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;C$1,G;ad:V	G,ag;H$8,J,L;D	L,L;A(F)(L),L;C$8792282,P;Q	P,L;g	ae;C$1,G;R	ak;ae:M	L,af;C	f,G;R	ak;af:C$8792282,G;R	ai;ag:C	I,G;C	f,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1768(SB)
C	m+0(FP),F
A	40(F),F;M	F,a4;C	f,E
A E,r0+16(FP)
d(Z)
ah:H$1,L,L;H$1,G,G;ai:D	L,P;c(F)(P),P;D	G,T;c(F)(T),T;Q	P,T;g	aj;M	P,ah;C$1,G;R	ak;aj:C	f,G;ak:V	G,ag;H$12,J,J;D	J,J;A(F)(J),J;V	J,ag;al:H$4,J,L;D	L,L;A(F)(L),L;Q$1,L;g	b4;C	·_consts+480(SB),L;H$36,J,P;D	P,P;A(F)(L),L;A(F)(P),P;M	P,am;C	f,G;R	ar;am:H$16,P,T;D	T,T;A(F)(T),W;Q	L,W;g	an;C$1,G;R	ar;an:s$1,W,U;Q$0,U;t	EQ,W,f,W;V	W,ao;C	f,G;R	ar;ao:A	J,76a;A	L,64a;C	T,80a;H$8,P,G;D	G,G;A(F)(G),I;C	L,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15581(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;M	E,ap;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	76a,J;C	f,G;R	ar;ap:C	80a,J;A(F)(J),L;V	L,aq;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	76a,J;C$1,G;R	ar;aq:A	64a,L;A	L,(F)(J);C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	76a,J;C$1,G;ar:V	G,b4;H$8,J,L;D	L,L;A(F)(L),L;C$8419902,P;Q	P,L;g	as;C$1,G;R	ax;as:M	L,at;C	f,G;R	ax;at:C	L,G;C$8419902,P;R	av;au:H$1,L,L;H$1,P,P;av:D	L,T;c(F)(T),T;D	P,W;c(F)(W),W;Q	T,W;g	aw;M	T,au;C	G,L;C$1,G;R	ax;aw:C	G,L;C	f,G;ax:M	G,b5;C$8507682,P;Q	P,L;g	ay;C$1,G;R	b3;ay:M	L,az;C	f,G;R	b3;az:C$8507682,G;R	b1;b0:H$1,L,L;H$1,G,G;b1:D	L,P;c(F)(P),P;D	G,T;c(F)(T),T;Q	P,T;g	b2;M	P,b0;C$1,G;R	b3;b2:C	f,G;b3:M	G,b6;b4:H$24,J,J;D	J,J;A(F)(J),J;M	J,al;R	ag;b5:C	I,G;C	J,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1768(SB)
C	m+0(FP),F
A	40(F),F;M	F,a4;C	f,E
A E,r0+16(FP)
d(Z)
b6:C	I,G;C	J,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1768(SB)
C	m+0(FP),F
A	40(F),F;M	F,a4;C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn15456(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;M	I,a0;C	f,I;R	ab;a0:C	32(E),G;D	K,K;c(G)(K),K;C	K,F;X$48,F,J;s$255,J,J;Q$10,J;AG	a1;C$1,I;R	ab;a1:C$223,J;s	J,K,J;X$65,J,J;s$255,J,J;Q$26,J;AG	a2;C$1,I;R	ab;a2:X$45,F,J;Q$2,J;AG	a3;C$1,I;R	ab;a3:Q$95,F;g	a4;C$1,I;R	ab;a4:Q$126,F;g	a5;C$1,I;R	ab;a5:H$36,I,I;D	I,I;k	K,K;A(G)(I),I;AI$0,I,a7;X$91,K,I;s$255,I,I;Q$35,I;AZ	a6;C	f,I;R	ab;a6:C	·_consts+1416(SB),K;H	I,K,I;D	I,I;c(G)(I),I;R	ab;a7:AO$2,I,a8;C	f,I;R	ab;a8:Q$33,K;AS	a9;C$1,I;R	ab;a9:g	aa;C	f,I;R	ab;aa:C	·_consts+1424(SB),I;H	F,I,I;D	I,I;c(G)(I),I;ab:s$255,I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn15505(SB),$144-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;X$16,J,L;C	32(E),P;A	L,80(E);M	F,a0;C	f,G;R	aa;a0:H$32,F,T;D	T,T;A(P)(T),P;Q	P,K;l	a1;C	f,G;R	aa;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	J,128a;A	L,132a;X$4,J,J;C	F,I;C	G,K;C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15503(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;C	32(F),Y;AI$31,E,a4
A	l0+8(FP),E
V	E,a3;H$28,E,L;D	L,L;c(Y)(L),L;AI$1,L,a2;D	E,K;A(Y)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),G;M	G,a7;C	32(K),Y;R	a9;a2:H$4,E,L;D	L,L;A(Y)(L),K;D	E,L;A(Y)(L),G;C	F,E;C	f,I;C$23,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),P;M	P,a7;C	32(L),Y;C	L,K;R	a9;a3:C	F,E;C	f,I;C	f,K;C	f,G;C$23,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),P;M	P,a7;C	32(L),Y;C	L,K;R	a9;a4:
A	l0+8(FP),I
M	I,a5;C	F,K;R	a9;a5:V	E,a6;C	F,K;R	a9;a6:
A	l3+20(FP),j
H$20,j,j;D	j,j;A(Y)(j),K;A	128a,j;X$12,j,j;D	j,j;C	f,(Y)(j);A	132a,U;D	U,j
A	l2+16(FP),J
A	J,(Y)(j);C	F,E;C$513,G;C$2,F;C	f,L;C	f,P;C	f,T;C$9766579,W;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;S(W,U),48a;O ·gcasmFwdFn15486(SB);A 56a,E
C	m+0(FP),Y
A	40(Y),j;V	j,a8;a7:C	f,E
A E,r0+24(FP)
d(Z)
a8:C	32(Y),I;C	Y,K;C	I,Y;a9:A	128a,I;X$4,I,G;D	G,G;A(Y)(G),G;C	K,E;C	I,J;aa:A	J,80(E);C	G,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn15534(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;M	I,a0;C	f,I;R	a9;a0:M	K,a1;C	f,I;R	a9;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),F;H$44,K,J;D	J,J;A(F)(J),J;M	J,a3;H$48,K,J;D	J,J;A(F)(J),J;M	J,a2;C	f,I;R	a9;a2:H$36,I,J;D	J,J;C$1,L;A	L,(F)(J);H$32,I,J;D	J,J;A	K,(F)(J);H$36,I,J;R	a6;a3:
A	K,l1+12(FP)
H$36,I,L;D	L,L;C$1,P;A	P,(F)(L);H$32,I,L;D	L,L;A	K,(F)(L);H$44,J,L;D	L,L;A(F)(L),L;V	L,a4;A	J,84a;C$10368,K;C	I,G;C	L,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15180(SB)
C	m+0(FP),E
A	40(E),F;M	F,aa;C	32(E),F
A	l0+8(FP),I
A	l1+12(FP),K
A	84a,J;a4:H$48,J,J;D	J,J;H$36,I,L;A(F)(J),J;M	J,a5;C	L,J;R	a6;a5:A	L,72a;C$10369,K;C	I,G;C	J,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15180(SB)
C	m+0(FP),E
A	40(E),F;M	F,aa;C	32(E),F
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;a6:H$48,K,L;D	L,L;A(F)(L),L;V	L,a8;A	J,80a;H$44,L,P;D	P,P;A(F)(P),P;V	P,a7;A	L,76a;C$10368,K;C	I,G;C	P,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15180(SB)
C	m+0(FP),E
A	40(E),F;M	F,aa;C	32(E),F
A	l0+8(FP),I
A	80a,J;A	76a,L;a7:H$48,L,L;D	L,L;A(F)(L),L;V	L,a8;C$10369,K;C	I,G;C	L,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15180(SB)
C	m+0(FP),F
A	40(F),J;M	J,aa;C	32(F),F;A	80a,J;a8:D	J,I;A(F)(I),I;a9:C	I,E
A E,r0+16(FP)
d(Z)
aa:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn15736(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;M	I,a0;C$-1,E;R	ad;a0:AF	G,K,F;M	F,a1;C$-1,E;R	ad;a1:C	32(E),F;V	K,a2;D	K,J;A	f,(F)(J);a2:V	G,a3;D	G,J;A	f,(F)(J);a3:H$20,I,J;D	J,J;A(F)(J),J;V	J,a4;H$36,J,J;D	J,J;A(F)(J),J;M	J,ab;a4:H$64,I,J;D	J,J;A(F)(J),I;M	I,a5;C$-1,E;R	ad;a5:M	G,a6;C	f,E;R	a8;a6:
C	E,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	J,64a;C	f,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15417(SB);A 24a,E
C	m+0(FP),G
C	32(G),G;Q$0,E;AL	a7
A	l1+12(FP),K
C	64a,J;C	G,F;C$-1,E;R	a8;a7:
A	l2+16(FP),I
D	I,I;A	E,(G)(I)
A	l1+12(FP),K
C	64a,J;C	G,F;C	f,E;a8:V	K,ad;A(F)(J),I;H$32,I,I;D	I,I;A(F)(I),I;M	I,a9;C$-1,E;R	ad;a9:H$72,I,I;D	I,I;A(F)(I),I;M	I,aa;C$-1,E;R	ad;aa:D	K,K;A	I,(F)(K);R	ad;ab:V	K,ac;H$4,J,I;D	I,I;A(F)(I),I;D	K,K;A	I,(F)(K);ac:M	G,ae;C	f,E;ad:
A E,r0+24(FP)
d(Z)
ae:H$28,J,I;D	I,I;A(F)(I),I;D	G,K;A	I,(F)(K);C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn15771(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),L;H$64,I,P;D	P,P;A(L)(P),T;H$60,I,W;D	W,W;A(L)(W),U;Q	T,U;AT	a0;H$68,I,I;D	I,I;A(L)(I),I;R	a3;a0:
C	E,m+0(FP)
Q$0,U;AL	a1;C$4,G;R	a2;a1:C$268435455,T;Q	T,U;AQ	a5;H$1,U,G;D	G,G;H	G>>1,U,G;a2:H$68,I,F;D	F,F;C	·_consts+1432(SB),J;A(L)(J),J;w	56(E),(T,U);A(L)(F),L;v	U,J;AG	a9;H	J<<4,T,J;w(J),(J,q);C	Ty4(SB),T;v	T,J;g	a8
A	I,l0+8(FP)
C	P,96a;C	W,88a;C	F,80a;A	G,76a;C(q),F;AR$3,G,K;C	L,I;O(F)
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),L;V	E,a4;C	88a,I;A	76a,K;A	K,(L)(I);C	80a,I;A	E,(L)(I);C	96a,I;A(L)(I),T;C	I,P;C	E,I;a3:H$1,T,K;A	K,(L)(P);H	T<<3,I,I;D	I,I;C$-1,K;C	K,(L)(I);C	T,E
A E,r0+16(FP)
d(Z)
a4:
A	l0+8(FP),P
H$12,P,P;D	P,P;C$2,T;A	T,(L)(P);C	G,E;C	f,I;C	f,K;C	f,G;C$14,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),L;M	L,a6;C$-1,E
A E,r0+16(FP)
d(Z)
a5:H$12,I,P;D	P,P;C$2,T;A	T,(L)(P);C	f,I;C	f,K;C	f,G;C$14,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),L;V	L,a7;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C$-1,E
A E,r0+16(FP)
d(Z)
a8:C	J,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Aa$0

TEXT ·Fn15919(SB),$144-40
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
A l7+36(FP),T
C	32(E),J;A	80(E),L;A	L,116a;X$32,L,P;A	P,124a;A	P,80(E);X$4,L,P;D	P,P;C	P,128a;A	f,(J)(P);X$4,L,I;C	G,K;C	F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15902(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,ag;C$9612762,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ag;C	E,I;C	K,E
A	l4+24(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn15592(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ag;C	E,I;C$9822789,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn15592(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ag;C	32(G),U
A	l2+16(FP),I
V	I,ab
A	l3+20(FP),K
M	K,aa;D	I,Y;A(U)(Y),Y;X$2,Y,j;A	j,j;v$24,j;AQ	a7;C$·Fn15919_jt256(SB),K;D j,AU;C(K)(AU<<3),AU;R(AU);z$0xD29E305B;z$0xF2AFA5BB;z$0xF2DDC7DB;R a5;z$0xD284EB3B;z$0xF2AFA61B;z$0xF2DDC7DB;R a4;z$0xD283BA5B;z$0xF2AEFABB;z$0xF2D8E7DB;R a1;z$0xD28271FB;z$0xF2AEFEBB;z$0xF2C8E7DB;R a0;z$0xD2856D5B;z$0xF2AEFABB;z$0xF2D9E7DB;R a2;z$0xD28831BB;z$0xF2AEFB1B;z$0xF2CA67DB;R a3;z$0xD28C26FB;z$0xF2AFA6DB;z$0xF2DFC7DB;R a6;z$0xD29BD5BB;z$0xF2AFA49B;z$0xF2CFC7DB;R a8;a0:C$16,K;R	a9;a1:C$36,K;R	a9;a2:C$52,K;R	a9;a3:C$32,K;R	a9;a4:C	f,Y;R	ac;a5:C$12,K;R	a9;a6:C$24,K;R	a9;a7:Q$2000,Y;l	a8;C	f,Y;R	ac;a8:C$20,K;a9:H	I,K,Y;D	Y,Y;A(U)(Y),Y;R	ac;aa:C	K,Y;R	ac;ab:
A	l3+20(FP),Y
ac:A	E,120a;A	116a,j;X$16,j,n;D	n,n;A	f,(U)(n);C	128a,n;A(U)(n),n;A	124a,W;D	W,r;A	n,(U)(r);X$28,j,n;D	n,n
A	l5+28(FP),r
A	r,(U)(n);X$24,j,n;D	n,n
A	l6+32(FP),r
A	r,(U)(n);X$20,j,j;D	j,j
A	l7+36(FP),n
A	n,(U)(j)
A	l0+8(FP),I
C	Y,K;C$2,F;C	f,J;C	f,L;C	f,P;C	E,T;C	G,E
A	l1+12(FP),G
C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;A W,48a;O ·gcasmFwdFn15910(SB)
C	m+0(FP),E
A	40(E),U;M	U,ag;C	32(E),G;C	128a,F;A(G)(F),I;V	I,ad;C	·_consts+496(SB),J;A(G)(J),G;w	56(E),(J,L);v	L,G;AG	ak;H	G<<4,J,G;w(G),(G,q);C	Ty7(SB),J;v	J,G;g	aj;C(q),K;O(K)
C	m+0(FP),E
A	40(E),K;M	K,ag;C	32(E),G;C	128a,F;A	f,(G)(F);ad:A	120a,I;V	I,ae;C	·_consts+496(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	ai;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	ah;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,ag;R	af;ae:C	E,K;af:A	116a,E;A	E,80(K)
d(Z)
ag:
d(Z)
ah:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);ai:O	Tbnd(SB);aj:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);ak:O	Tbnd(SB);Aa$0

TEXT ·Fn16009(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
k(E),AU;V	I,a4;C	32(E),J;C	·_consts+1392(SB),L;A(J)(L),J;w	56(E),(L,P);v	P,J;AG	a8;H	J<<4,L,J;w(J),(J,q);C	Ty9(SB),L;v	L,J;g	a7
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
C(q),K;C$28,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),L;M	E,a0
A	l0+8(FP),P
H$16,P,T;D	T,T;C$2,W;A	W,(L)(T);H$20,P,T;D	T,T;A(L)(T),W;H$1,W,W;A	W,(L)(T);H$24,P,T;D	T,T;A(L)(T),I;H$8,P,T;D	T,T;A(L)(T),T;H$4,P,P;D	P,P;A(L)(P),G;C	K,E;C	T,K;C$16,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),L;M	L,a1;C	f,E
A E,r0+24(FP)
d(Z)
a0:A	E,84a;H$24,E,F;D	F,F
A	l1+12(FP),J
A	J,(L)(F);D	E,F;C$25,J;C	J,(L)(F);H$20,E,F;D	F,F
A	l3+20(FP),J
A	J,(L)(F);H$16,E,F;D	F,F
A	l2+16(FP),J
A	J,(L)(F);H$8,E,F;D	F,F;C	f,(L)(F)
A	l0+8(FP),F
H$28,F,F;D	F,F;A(L)(F),F;H$16,F,F;D	F,F;A(L)(F),F;H$48,F,I;C	E,G;C	K,E;C$10,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15932(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AI$31,E,a3;C	32(F),L
A	l0+8(FP),P
H$16,P,T;D	T,T;C$2,W;A	W,(L)(T);H$20,P,T;D	T,T;A(L)(T),W;H$1,W,W;A	W,(L)(T);H$24,P,T;D	T,T;A(L)(T),I;H$8,P,T;D	T,T;A(L)(T),K;H$4,P,P;D	P,P;A(L)(P),G;C	F,E;C$16,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),E
A	40(E),L;M	L,a1;C	32(E),G;C	·_consts+496(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a6;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),I;v	I,G;g	a5;C(q),K;A	84a,I;O(K)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	f,E
A E,r0+24(FP)
d(Z)
a2:C	f,E
A E,r0+24(FP)
d(Z)
a3:A	84a,E
A E,r0+24(FP)
d(Z)
a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	G,E;C	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);Aa$0

TEXT ·Fn16016(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;C	·_consts+1392(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a7;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a6
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C(q),K;C$36,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),L;M	E,a0
A	l0+8(FP),P
H$16,P,T;D	T,T;C$2,W;A	W,(L)(T);H$20,P,T;D	T,T;A(L)(T),W;H$1,W,W;A	W,(L)(T);H$24,P,T;D	T,T;A(L)(T),I;H$8,P,T;D	T,T;A(L)(T),T;H$4,P,P;D	P,P;A(L)(P),G;C	K,E;C	T,K;C$16,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),L
A	40(L),L;M	L,a1;C	f,E
A E,r0+16(FP)
d(Z)
a0:A	E,84a;H$28,E,F;D	F,F;H$12,E,J;D	J,J;H$4,E,P;D	P,P;D	E,T;H$20,E,W;D	W,W;C	f,(L)(W);C	f,(L)(F);C	f,(L)(J);C	f,(L)(P);C$26,F;A	F,(L)(T)
A	l1+12(FP),F
A	F,(L)(W)
A	l0+8(FP),F
H$28,F,F;D	F,F;A(L)(F),F;H$16,F,F;D	F,F;A(L)(F),F;H$48,F,I;C	E,G;C	K,E;C$10,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15932(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AI$31,E,a3;C	32(F),L
A	l0+8(FP),P
H$16,P,T;D	T,T;C$2,W;A	W,(L)(T);H$20,P,T;D	T,T;A(L)(T),W;H$1,W,W;A	W,(L)(T);H$24,P,T;D	T,T;A(L)(T),I;H$8,P,T;D	T,T;A(L)(T),K;H$4,P,P;D	P,P;A(L)(P),G;C	F,E;C$16,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),E
A	40(E),L;M	L,a1;C	32(E),G;C	·_consts+496(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a5;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),I;v	I,G;g	a4;C(q),K;A	84a,I;O(K)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	f,E
A E,r0+16(FP)
d(Z)
a3:A	84a,E
A E,r0+16(FP)
d(Z)
a4:C	G,E;C	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Aa$0

TEXT ·Fn16070(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;V	I,a0;C	32(E),K;C	f,G;R	a2;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:H$1,G,G;a2:H	I,G,F;D	F,J;c(K)(J),J;X$9,J,J;A	J,L;s$31,L,L;C$1,P;AR	L,P,L;C$8388627,T;AM	T,L;l	a3;Q$23,J;AA	LS,J;R	a4;a3:C	f,J;a4:M	J,a1
C	E,m+0(FP)
A	G,64a;A	F,68a;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	68a,I;H	E,I,K;X$1,K,G;Q	I,G;AW	a5
C	m+0(FP),E
C	32(E),F;R	aa;a5:C	K,E;a6:A	64a,G;M	G,a7;Q	E,K;l	a9;a7:X	I,K,K
C	m+0(FP),E
C E,8a;S(I,K),16a;O ·gcasmFwdFn15577(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;M	G,a8
A E,r0+16(FP)
d(Z)
a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:C	f,E
A E,r0+16(FP)
d(Z)
aa:D	G,J;c(F)(J),J;X$9,J,J;Q$23,J;AQ	ab;A	J,J;s$31,J,J;C$1,L;AR	J,L,J;C$8388627,P;AM	P,J;l	ab;X$1,G,G;Q	I,G;AQ	aa;H$1,I,G;C	K,E;C	G,K;R	a6;ab:H$1,G,G;C	K,E;C	G,K;R	a6

TEXT ·Fn1608(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;M	I,a0;C	f,F;R	a2;a0:D	I,F;A(G)(F),F;M	F,a1;C	f,F;R	a2;a1:D	F,F;A(G)(F),F;a2:
C	E,m+0(FP)
V	F,a6;H$4,F,J;D	J,J;A(G)(J),J;Q$18,J;AQ	a3;s$31,J,J;C$1,L;AR	J,L,J;C$262150,L;AM	L,J;l	a3;H$36,F,F;D	F,F;A(G)(F),F;V	F,a3;H$12,F,F;D	F,F;A(G)(F),I;M	I,a4;a3:H$8,K,I;D	I,I;C$6,F;A	F,(G)(I);C	·_consts+488(SB),I;A(G)(I),I;D	K,K;A	I,(G)(K);C	f,E
A E,r0+16(FP)
d(Z)
a4:
A	K,l1+12(FP)
A	I,68a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a;H$28,E,K;s$-8,K,I
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;C	32(K),F;H$16,E,J;D	J,J;A	76a,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);V	G,a5;A	E,72a;C	F,80a;H$20,E,I;C	K,E;A	68a,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	72a,E;A	76a,G;C	80a,F;a5:
A	l1+12(FP),I
H$8,I,K;D	K,K;C$262,J;A	J,(F)(K);D	I,I;A	E,(F)(I);H	G,E,I;H$20,I,I;D	I,I;k	f,(F)(I);C	f,E
A E,r0+16(FP)
d(Z)
a6:C$11,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;V	G,a8;a7:C	f,E
A E,r0+16(FP)
d(Z)
a8:C$-1,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn1612(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	ac;a0:X$32,G,G;C	32(E),F;A	G,80(E);M	I,a1;C	f,G;R	a3;a1:D	I,G;A(F)(G),G;M	G,a2;C	f,G;R	a3;a2:D	G,G;A(F)(G),G;a3:
C	E,m+0(FP)
M	G,a4;C$11,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),F;M	F,a7;C$-1,E;R	a9;a4:
A	K,l1+12(FP)
H$32,G,J;D	J,J;A(F)(J),I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15426(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;M	E,a5;C	32(G),I
A	l1+12(FP),K
H$8,K,K;D	K,K;C$1,F;A	F,(I)(K);C	f,E;R	a9;a5:A	E,68a;C	E,I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a;H$28,E,K;s$-8,K,I
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;C	32(K),F;H$16,E,J;D	J,J;A	76a,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);V	G,a6;A	E,72a;C	F,80a;H$20,E,I;C	K,E;A	68a,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	72a,E
C	m+0(FP),K
A	76a,G;C	80a,F;a6:
A	l1+12(FP),J
D	J,L;A	E,(F)(L);H	G,E,G;H$20,G,G;D	G,G;k	f,(F)(G);H$8,J,G;D	G,G;C$262,J;A	J,(F)(G);C	·_consts+496(SB),G;A(F)(G),G;w	56(K),(F,J);v	J,G;AG	ab;H	G<<4,F,G;w(G),(E,q);C	Ty7(SB),I;v	I,E;g	aa;C(q),G;C	K,E;A	68a,I;O(G)
C	m+0(FP),K
A	40(K),G;V	G,a8;a7:C	f,E
A E,r0+16(FP)
d(Z)
a8:C	K,G;C	f,E;a9:A	80(G),I;H$32,I,I;A	I,80(G)
A E,r0+16(FP)
d(Z)
aa:C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn16151(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;V	I,aa;C	32(E),G;D	I,F;A(G)(F),F;Q$2,F;AL	a1;V	F,a0;Q$1,F;l	a4;Q$2,F;g	a7;H$8,I,K;D	K,K;A(G)(K),K;Q$0,K;C$8879606,K;C$8905609,G;t	NE,K,G,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab
A E,r0+16(FP)
d(Z)
a0:C$9844351,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab
A E,r0+16(FP)
d(Z)
a1:Q$4,F;AL	a3;Q$3,F;g	a2;H$16,I,I;D	I,I;AJ(G)(I),F0;C E,8a;AJ F0,16a;O ·gcasmFwdFn16152(SB);A 24a,E
C	m+0(FP),I
A	40(I),I;M	I,ab
A E,r0+16(FP)
d(Z)
a2:H$24,I,K;D	K,K;A(G)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab
A E,r0+16(FP)
d(Z)
a3:Q$8,F;l	a8;Q$9,F;g	a7;a4:H$4,I,F;D	F,F;A(G)(F),F;V	F,a6;D	F,J;A(G)(J),K;V	K,a6;H$8,F,F;D	F,F;A(G)(F),I;V	I,a6;Q$2,K;Ah	a5;C	F,64a;C E,8a;S(I,K),16a;O ·gcasmFwdFn16135(SB)
C	m+0(FP),E
A	40(E),G;M	G,ab;C	32(E),G;C	64a,K;A(G)(K),I;a5:D	I,K;A(G)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn15408(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab
A E,r0+16(FP)
d(Z)
a6:C$9844351,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab
A E,r0+16(FP)
d(Z)
a7:C	f,E;R	a9;a8:C$9844351,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;M	K,ab;a9:
A E,r0+16(FP)
d(Z)
aa:C$9844351,I;C E,8a;A I,16a;O ·gcasmFwdFn15578(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;V	K,ac;ab:C	f,E
A E,r0+16(FP)
d(Z)
ac:
A E,r0+16(FP)
d(Z)

TEXT ·Fn1616(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;M	I,a0;C	f,F;R	a2;a0:D	I,F;A(G)(F),F;M	F,a1;C	f,F;R	a2;a1:H$8,F,F;D	F,F;A(G)(F),F;a2:V	F,a4;H$4,F,F;D	F,F;A(G)(F),J;M	J,a3;A	K,(G)(F);H$20,K,F;D	F,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);R	a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:H$4,I,F;D	F,F;A(G)(F),F;Q$1,F;g	a5;H$44,I,I;D	I,I;A(G)(I),I;M	I,a6;a5:C$1,E
A E,r0+16(FP)
d(Z)
a6:M	I,a7;C	f,F;R	a9;a7:D	I,F;A(G)(F),F;M	F,a8;C	f,F;R	a9;a8:H$8,F,F;D	F,F;A(G)(F),F;a9:V	F,aa;H$4,F,F;D	F,F;A(G)(F),J;M	J,aa;A	K,(G)(F);H$20,K,F;D	F,F;A(G)(F),J;H$1,J,J;A	J,(G)(F);aa:H$12,I,F;D	F,F;A(G)(F),F;M	F,ac;ab:H$24,I,I;D	I,I;A(G)(I),I;M	I,a6;R	a5;ac:M	F,ad;C	f,J;R	af;ad:D	F,J;A(G)(J),J;M	J,ae;C	f,J;R	af;ae:H$8,J,J;D	J,J;A(G)(J),J;af:V	J,ag;H$4,J,J;D	J,J;A(G)(J),L;M	L,ag;A	K,(G)(J);H$20,K,J;D	J,J;A(G)(J),L;H$1,L,L;A	L,(G)(J);ag:H$24,F,F;D	F,F;A(G)(F),F;M	F,ac;R	ab

TEXT ·Fn16228(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;X$48,J,F;C	32(E),L;A	F,80(E);V	I,a6
C	E,m+0(FP)
A	J,76a;Q$1,K;g	a5;H$20,I,P;D	P,P;A(L)(P),P;Q$0,P;AT	a4;H$16,I,P;D	P,P;A(L)(P),T;V	T,a3;D	T,G;A(L)(G),G;Q$2,G;l	a1
A	I,l0+8(FP)
C	P,80a;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16193(SB)
C	m+0(FP),E
A	40(E),G;M	G,a7;C	32(E),J;C	80a,L;A(J)(L),L;M	L,a0
A	l0+8(FP),I
C	J,L;A	76a,J;R	a3;a0:D	L,P;A(J)(P),P;Q$2,P;g	a2;C	L,T;C	J,L;A	76a,J;a1:H$8,T,I;D	I,I;A(L)(I),K;Q$0,K;AA	EQ,K;A	K,(L)(I);R	a6;a2:
A	l0+8(FP),I
C	J,L;A	76a,J;a3:X$32,J,P;D	P,P;C$8922361,T;A	T,(L)(P);X$32,J,F;C$11,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a4:D	F,J;C$8648501,P;A	P,(L)(J);C$23,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a5:X$16,J,P;D	P,P;C$8536904,T;A	T,(L)(P);X$16,J,F;C$12,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;a6:A	J,80(E)
d(Z)
a7:
d(Z)

TEXT ·Fn16233(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;X$48,J,F;C	32(E),L;A	F,80(E);V	I,a6
C	E,m+0(FP)
A	J,76a;Q$1,K;g	a5;H$20,I,P;D	P,P;A(L)(P),P;Q$0,P;AT	a4;H$16,I,P;D	P,P;A(L)(P),T;V	T,a3;D	T,G;A(L)(G),G;Q$3,G;l	a1
A	I,l0+8(FP)
C	P,80a;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16188(SB)
C	m+0(FP),E
A	40(E),G;M	G,a7;C	32(E),J;C	80a,L;A(J)(L),L;M	L,a0
A	l0+8(FP),I
C	J,L;A	76a,J;R	a3;a0:D	L,P;A(J)(P),P;Q$3,P;g	a2;C	L,T;C	J,L;A	76a,J;a1:H$16,T,I;D	I,I;AJ(L)(I),F0;FRINTMD	F0,F0;AJ	F0,(L)(I);R	a6;a2:
A	l0+8(FP),I
C	J,L;A	76a,J;a3:X$32,J,P;D	P,P;C$8922361,T;A	T,(L)(P);X$32,J,F;C$11,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a4:D	F,J;C$8648501,P;A	P,(L)(J);C$23,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a5:X$16,J,P;D	P,P;C$8536904,T;A	T,(L)(P);X$16,J,F;C$12,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;a6:A	J,80(E)
d(Z)
a7:
d(Z)

TEXT ·Fn16234(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;X$48,J,F;C	32(E),L;A	F,80(E);V	I,a6
C	E,m+0(FP)
A	J,76a;Q$1,K;g	a5;H$20,I,P;D	P,P;A(L)(P),P;Q$0,P;AT	a4;H$16,I,P;D	P,P;A(L)(P),T;V	T,a3;D	T,G;A(L)(G),G;Q$3,G;l	a1
A	I,l0+8(FP)
C	P,80a;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16188(SB)
C	m+0(FP),E
A	40(E),G;M	G,a7;C	32(E),J;C	80a,L;A(J)(L),L;M	L,a0
A	l0+8(FP),I
C	J,L;A	76a,J;R	a3;a0:D	L,P;A(J)(P),P;Q$3,P;g	a2;C	L,T;C	J,L;A	76a,J;a1:H$16,T,I;D	I,I;AJ(L)(I),F0;FRINTPD	F0,F0;AJ	F0,(L)(I);R	a6;a2:
A	l0+8(FP),I
C	J,L;A	76a,J;a3:X$32,J,P;D	P,P;C$8922361,T;A	T,(L)(P);X$32,J,F;C$11,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a4:D	F,J;C$8648501,P;A	P,(L)(J);C$23,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;R	a6;a5:X$16,J,P;D	P,P;C$8536904,T;A	T,(L)(P);X$16,J,F;C$12,K;C$9742251,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,E;A	76a,J;a6:A	J,80(E)
d(Z)
a7:
d(Z)

TEXT ·Fn16266(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),G;D	I,F;A(G)(F),J;Q$2,J;Ah	a0
C	E,m+0(FP)
A	I,l0+8(FP)
C	F,64a;C	f,K;C	f,L;R	a2;a0:
d(Z)
a1:H$4,K,K;a2:H$8,I,P;D	P,P;A(G)(P),T;H	T,K,T;D	T,T;A(G)(T),T;V	T,a5;H$4,T,W;D	W,W;A(G)(W),W;Q$18,W;g	a5;D	T,W;A(G)(W),W;V	W,a5;H$4,W,W;D	W,W;A(G)(W),W;Q$18,W;l	a5;C	P,56a;A	K,48a;A	T,52a;A	L,44a;H$8,T,J;D	J,J;A(G)(J),J;V	J,a3;C	·_consts+496(SB),W;A(G)(W),G;w	56(E),(W,U);v	U,G;AG	ac;H	G<<4,W,G;w(G),(G,q);C	Ty7(SB),W;v	W,G;g	ab;C(q),K;C	J,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),G
A	l0+8(FP),I
A	48a,K;C	64a,F;A	44a,L;C	56a,P;A	52a,T;a3:H$12,T,J;D	J,J;A(G)(J),J;V	J,a4;C	·_consts+496(SB),W;A(G)(W),G;w	56(E),(W,U);v	U,G;AG	aa;H	G<<4,W,G;w(G),(G,q);C	Ty7(SB),W;v	W,G;g	a9;C(q),K;C	J,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),G
A	l0+8(FP),I
A	48a,K;C	64a,F;A	44a,L;C	56a,P;A	52a,T;a4:C	·_consts+496(SB),J;A(G)(J),G;w	56(E),(J,W);v	W,G;AG	a8;H	G<<4,J,G;w(G),(G,q);C	Ty7(SB),J;v	J,G;g	a7;C(q),K;C	T,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),G;C	64a,F;A(G)(F),J
A	l0+8(FP),I
A	48a,K;A	44a,L;C	56a,P;a5:H$1,L,L;X$1,J,T;Q	L,T;AL	a1;C$1,E;A	E,(G)(F);A(G)(P),E;H	T<<2,E,I;D	I,I;A(G)(I),I;D	E,E;A	I,(G)(E);R	a0;a6:
d(Z)
a7:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	G,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	G,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Aa$0

TEXT ·Fn16282(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	af;a0:C	32(E),F;X$32,G,G;A	G,80(E);H$940,I,G;D	G,G;A(F)(G),J;H$272,J,J;D	J,J;A(F)(J),J;D	J,J;A(F)(J),L;V	L,a1;H$12,L,P;D	P,P;A(F)(P),P;A	P,(F)(J);a1:
C	E,m+0(FP)
A	I,l0+8(FP)
C	G,64a;M	L,ad;a2:A(F)(G),J;H$276,J,J;D	J,J;A(F)(J),J;D	J,J;A(F)(J),L;V	L,a3;H$12,L,P;D	P,P;A(F)(P),P;A	P,(F)(J);a3:V	L,a4;R	a6;a4:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a5:
A	l0+8(FP),I
C	G,F;C	64a,G;a6:A	L,52a;H$8,L,J;D	J,J;A(F)(J),J;H$20,J,P;D	P,P;A(F)(P),P;V	P,a7;H$24,J,P;D	P,P;A(F)(P),P;V	P,a7;H$28,J,T;D	T,T;A(F)(T),T;H$2732,I,W;D	W,W;A(F)(W),W;Q	T,W;l	a7;H$4,P,P;D	P,P;A(F)(P),F;w	56(E),(P,W);v	W,F;AG	ab;H	F<<4,P,F;w(F),(F,q);C	Ty9(SB),P;v	P,F;g	aa;A	J,60a;C(q),K;C	T,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a9;A	60a,J;a7:C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn16928(SB)
C	m+0(FP),E
A	40(E),K;M	K,a9;A	52a,I;C E,8a;A I,16a;O ·gcasmFwdFn16305(SB)
C	m+0(FP),E
A	40(E),K;M	K,a9;C	32(E),G;C	64a,F;A(G)(F),J;H$276,J,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),L;V	L,a8;H$12,L,P;D	P,P;A(G)(P),P;A	P,(G)(J);a8:M	L,a5;R	a4;a9:
d(Z)
aa:C	F,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	G,F;ad:A	L,56a;H$8,L,K;D	K,K;A(F)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn16928(SB)
C	m+0(FP),E
A	40(E),K;M	K,a9;A	56a,I;C E,8a;A I,16a;O ·gcasmFwdFn16305(SB)
C	m+0(FP),E
A	40(E),K;M	K,a9;C	32(E),G;C	64a,F;A(G)(F),J;H$272,J,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),L;V	L,ae;H$12,L,P;D	P,P;A(G)(P),P;A	P,(G)(J);ae:M	L,ac
A	l0+8(FP),I
C	G,F;C	64a,G;R	a2;af:R	af

TEXT ·Fn16508(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	aa;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,68a;X$80,F,I;A	I,80(E);C E,8a;O ·gcasmFwdFn17932(SB);A 16a,E
C	m+0(FP),E
A	40(E),I;M	I,a6
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18049(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;V	E,a3;C	32(F),G;A	68a,J;X$52,J,L;D	L,L;A	f,(G)(L);X$48,J,I;X$36,J,P;D	P,P;C$-4294967292,T;C	T,(G)(P);X$40,J,P;D	P,P;X$52,J,T;A	T,(G)(P);X$44,J,P;D	P,P;C$1,T;A	T,(G)(P);D	I,P;C$8407762,T;A	T,(G)(P);X$72,J,P;X$56,J,T;X$64,J,W;D	W,W;D	P,P;D	T,T;A	f,(G)(T);C	f,(G)(W);C	f,(G)(P);A(G)(T),P;X$12,J,T;D	T,T;A	P,(G)(T);C(G)(W),P;X$20,J,T;D	T,T;C	P,(G)(T);X$72,J,P;D	P,P;C(G)(P),P;X$28,J,T;D	T,T;C	P,(G)(T);H$92,E,P;D	P,P;A(G)(P),P;M	P,a1;C	f,I;R	a2;a1:w	56(F),(G,T);v	T,P;AG	a9;H	P<<4,G,G;w(G),(G,q);C	Ty9(SB),P;v	P,G;g	a8;A	E,76a;C	L,80a;C(q),K;C	F,E;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a6;C	32(K),G;C	K,F;A	68a,J;C	80a,L;C	E,I;A	76a,E;a2:V	I,a5;A(G)(L),K;V	K,a5;C	E,I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn18028(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;R	a4;a3:C	F,E;a4:C	E,F;C	f,E;a5:A	E,72a;C	F,E;C E,8a;O ·gcasmFwdFn17933(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;V	K,a7;a6:C	f,E
A E,r0+24(FP)
d(Z)
a7:A	68a,K;A	K,80(I);A	72a,E
A E,r0+24(FP)
d(Z)
a8:C	G,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn16541(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	F,68a;X$16,F,J;A	J,80(E);X$4,F,F;C	K,I;C	F,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn16385(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4;V	E,a3;C	32(F),G
A	l0+8(FP),J
H$20,J,L;D	L,L;C	L,80a;A(G)(L),P;A	68a,T;X$4,T,W;D	W,W;C	W,72a;A(G)(W),U;AR$2,U,U;H	U<<2,U,U;H	P,U,P;D	P,P;A(G)(P),I;V	I,a0;C	F,E
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn19830(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a4;V	E,a2;C	32(G),K;C	G,F
A	l0+8(FP),J
C	80a,L;A	68a,T;C	72a,W;C	K,G;a0:
A	l1+12(FP),K
H$20,K,P;D	P,P;A(G)(P),U;H$1,U,Y;A	Y,(G)(P);Q$0,U;AL	a1;C	f,E;R	a6;a1:A(G)(L),K;A(G)(W),J;AR$2,J,J;H	J<<2,J,J;H	J,K,K;H$4,K,K;D	K,K;A(G)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),I;C	80a,G;A(I)(G),G;C	72a,F;A(I)(F),F;AR$2,F,F;H	F<<2,F,F;H	F,G,G;H$4,G,F;D	F,F
A	l1+12(FP),J
A	J,(I)(F)
A	l0+8(FP),F
D	F,F;A	G,(I)(F);C	K,F;A	68a,T;C$1,E;R	a6;a2:C	G,F;A	68a,T;C	f,E;R	a6;a3:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9134436,I;C$138,K;C$8412209,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$20,I;C$247,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;V	L,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	J,F;A	68a,T;C	f,E;a6:A	T,80(F)
A E,r0+24(FP)
d(Z)

TEXT ·Fn16593(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;V	I,a0;C	32(E),K;C	f,E;R	a2;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:H$40,E,E;a2:C	·_consts+1440(SB),G;H	E,G,G;D	G,G;u(K)(G),G;Q	G,I;l	a7;C	·_consts+1488(SB),G;H	E,G,G;D	G,G;u(K)(G),G;Q	G,I;l	a6;C	·_consts+1496(SB),G;H	E,G,G;D	G,G;u(K)(G),G;Q	G,I;l	a5;C	·_consts+1504(SB),G;H	E,G,G;D	G,G;u(K)(G),G;Q	G,I;l	a4;C	·_consts+1512(SB),G;H	E,G,G;D	G,G;u(K)(G),G;Q	G,I;l	a3;Q$320,E;g	a1;AF$16777216,I,E
A E,r0+16(FP)
d(Z)
a3:C	·_consts+1480(SB),I;H	E,I,I;D	I,I;A(K)(I),E
A E,r0+16(FP)
d(Z)
a4:C	·_consts+1472(SB),I;H	E,I,I;D	I,I;A(K)(I),E
A E,r0+16(FP)
d(Z)
a5:C	·_consts+1464(SB),I;H	E,I,I;D	I,I;A(K)(I),E
A E,r0+16(FP)
d(Z)
a6:C	·_consts+1456(SB),I;H	E,I,I;D	I,I;A(K)(I),E
A E,r0+16(FP)
d(Z)
a7:C	·_consts+1448(SB),I;H	E,I,I;D	I,I;A(K)(I),E
A E,r0+16(FP)
d(Z)

TEXT ·Fn166(SB),$112-12
N
C m+0(FP),E
C	32(E),F;C	·_consts+8(SB),J;A(F)(J),J;M	J,a0;C$10236884,J;a0:
C	E,m+0(FP)
C	·_consts+16(SB),L;A(F)(L),L;V	L,a1;D	L,P;c(F)(P),P;M	P,a7;a1:C	·_consts+24(SB),L;A(F)(L),L;V	L,a2;D	L,G;c(F)(G),G;M	G,a7;R	a6;a2:A	J,88a;C$28086840,I;C$8926003,K;C$14,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),F
C	32(F),J;V	E,a5;H$8,E,G;D	G,G;c(J)(G),G;Q$6,G;g	a4;D	E,G;A(J)(G),L;H$16,L,P;D	P,P;A(J)(P),P;V	P,a3;A	88a,P;H$4,P,T;D	T,T;A(J)(T),T;V	T,ab;C	G,96a;A	L,76a;X$1,T,T;C	f,E;R	af;a3:C	F,E;C	J,F;R	a6;a4:C	F,E;C	J,F;R	a6;a5:C	F,E;C	J,F;a6:C$9320635,L;a7:C	·_consts+8(SB),G;A(F)(G),G;Q$0,G;C$10236884,F;t	NE,G,F,K;C	L,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn167(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8;M	E,aa;A	E,72a;C	32(G),F;C	·_consts+32(SB),J;A(F)(J),I;C	G,E;C$8761314,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),F;V	F,a9;a8:C	f,E
A E,r0+8(FP)
d(Z)
a9:A	72a,E;aa:
A E,r0+8(FP)
d(Z)
ab:C	f,E;ac:M	E,ad;C	F,E;C	J,F;R	a6;ad:A(J)(G),G;H$20,G,L;C	F,E;C	J,F;R	a7;ae:A	76a,L;A	88a,P;C	F,J;C	G,F;af:A	E,84a;A	T,80a;H$8,P,G;D	G,G;A(J)(G),G;H	T,E,P;AH$1,P,$31,P;A	P,92a;H	P<<3,G,G;D	G,G;A(J)(G),K;H$20,L,I;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn382(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;AI$31,E,ag;D	92a,J;X$1,J,T;A	84a,E;R	ah;ag:V	E,ai;D	92a,J;H$1,J,E;A	80a,T;ah:Q	E,T;AS	ae;C	96a,G;C	F,J
C	m+0(FP),F
R	ab;ai:C	96a,G;C	F,J;C$1,E
C	m+0(FP),F
R	ac

TEXT ·Fn1680(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
C l1+16(FP),K
A l2+24(FP),G
C	32(E),J;A	80(E),L;X$32,L,P;A	P,80(E);D	I,P;A(J)(P),T;M	T,a0;C	f,T;R	a2;a0:D	T,T;A(J)(T),T;M	T,a1;C	f,T;R	a2;a1:D	T,T;A(J)(T),T;a2:AO$63,K,a8;V	T,a8
C	E,m+0(FP)
A	I,l0+8(FP)
C	K,l1+16(FP)
A	G,l2+24(FP)
A	L,100a;C	P,112a;A	T,108a;X$8,L,P;D	P,P;C	f,(J)(P);X$24,L,J;C	T,G;C	K,F;C	I,K;C	J,I;C E,8a;S(I,K),16a;A G,24a;C F,32a;O ·gcasmFwdFn1681(SB)
C	m+0(FP),E
A	40(E),J;M	J,a6;C	32(E),T;A	100a,W;X$24,W,U;D	U,U;A(T)(U),U;M	U,a5;A	108a,I;H$4,I,U;D	U,U;A(T)(U),U;Q$9,U;l	a3;Q$13,U;g	a4;a3:H$12,I,U;D	U,U;A(T)(U),U;M	U,ad;R	ab;a4:H$12,I,Y;D	Y,Y;A(T)(Y),U;R	a7;a5:A	108a,I;R	a7;a6:
d(Z)
a7:
A	l0+8(FP),Y
H$24,Y,j;D	j,j;A(T)(j),G;H$16,Y,j;D	j,j;A(T)(j),F;H$20,Y,Y;D	Y,Y;A(T)(Y),J;X$16,W,Y;D	Y,Y;C(T)(Y),P;X$8,W,L;C	U,K;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;C P,40a;O ·gcasmFwdFn1772(SB);A 48a,E
C	m+0(FP),T
A	40(T),W;M	W,a6;C	32(T),F;M	E,a9;C	T,E
A	l2+24(FP),G
A	100a,L;C	F,J;a8:H$8,G,I;D	I,I;C$1,K;A	K,(J)(I);R	aa;a9:A	E,104a;C	112a,J;A(F)(J),G;C	E,I
A	l2+24(FP),K
C	T,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1735(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6
A	l0+8(FP),I
A	104a,K
C	l1+16(FP),G
A	l2+24(FP),F
C E,8a;S(I,K),16a;C G,24a;A F,32a;O ·gcasmFwdFn1682(SB)
C	m+0(FP),J
A	40(J),L;M	L,a6;C	J,E;A	100a,L;aa:A	L,80(E)
d(Z)
ab:C	f,K;ac:C	K,U;R	a7;ad:H$4,U,Y;D	Y,Y;A(T)(Y),Y;Q$1,Y;l	ae;H$24,U,U;D	U,U;A(T)(U),U;M	U,ad;R	ab;ae:C	U,K;R	ac

TEXT ·Fn16833(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;H$2281,I,J;D	J,J;k	f,(F)(J);C	·_consts+1520(SB),L;H	I,L,L;D	L,L;A(F)(L),L;V	L,a8
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	J,96a;Q$128,G;g	a0;H$60,I,L;D	L,L;A(F)(L),L;M	L,a0;H$2284,I,L;D	L,L;A(F)(L),L;V	L,a0;H$2436,I,L;D	L,L;A(F)(L),F;M	F,a0;C E,8a;S(I,K),16a;O ·gcasmFwdFn16749(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;Q$2,E;AZ	a3;C	G,E
A	l1+12(FP),K
a0:C	K,I;C$19,K;C$2,G;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn18870(SB);A 40a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;V	E,a5;C	F,E
A	l1+12(FP),I
C$2,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;M	E,a1;C	G,F;R	a5;a1:C	32(G),J;w	·_consts+1520(SB),(L,P)
A	l0+8(FP),T
H	T,L,L;D	L,L;A(J)(L),K;H	T,P,L;D	L,L;A(J)(L),J;C	G,E
A	l1+12(FP),I
C	J,G;C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18873(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a6;M	E,a2;C	J,F;R	a5;a2:C	J,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn18860(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;V	E,a4;C	32(K),I;C	96a,K;C$1,G;k	G,(I)(K);C$1,E;a3:
A E,r0+32(FP)
d(Z)
a4:C	K,F;a5:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a6;C$9121362,I;C$2466,K;C$8915563,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6
A	l0+8(FP),I
C$80,K;C$786691,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn16899(SB)
C	m+0(FP),L
A	40(L),L;V	L,a7;a6:C	f,E
A E,r0+32(FP)
d(Z)
a7:C	f,E
A E,r0+32(FP)
d(Z)
a8:C$2,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn16835(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;H$2283,I,J;D	J,J;k	f,(F)(J);C	·_consts+1536(SB),L;H	I,L,L;D	L,L;A(F)(L),L;V	L,a8
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	J,96a;Q$128,G;g	a0;H$60,I,L;D	L,L;A(F)(L),L;M	L,a0;H$2284,I,L;D	L,L;A(F)(L),L;V	L,a0;H$2436,I,L;D	L,L;A(F)(L),F;M	F,a0;C E,8a;S(I,K),16a;O ·gcasmFwdFn16749(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;Q$2,E;AZ	a3;C	G,E
A	l1+12(FP),K
a0:C	K,I;C$20,K;C$2,G;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn18870(SB);A 40a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;V	E,a5;C	F,E
A	l1+12(FP),I
C$2,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;M	E,a1;C	G,F;R	a5;a1:C	32(G),J;w	·_consts+1536(SB),(L,P)
A	l0+8(FP),T
H	T,L,L;D	L,L;A(J)(L),K;H	T,P,L;D	L,L;A(J)(L),J;C	G,E
A	l1+12(FP),I
C	J,G;C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18873(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a6;M	E,a2;C	J,F;R	a5;a2:C	J,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn18860(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;V	E,a4;C	32(K),I;C	96a,K;C$1,G;k	G,(I)(K);C$1,E;a3:
A E,r0+32(FP)
d(Z)
a4:C	K,F;a5:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a6;C$9121362,I;C$2521,K;C$8915699,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6
A	l0+8(FP),I
C$80,K;C$786691,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn16899(SB)
C	m+0(FP),L
A	40(L),L;V	L,a7;a6:C	f,E
A E,r0+32(FP)
d(Z)
a7:C	f,E
A E,r0+32(FP)
d(Z)
a8:C$2,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn16934(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	F,100a;X$16,F,J;C	32(E),L;A	J,80(E);Q$257,G;g	a0;H$940,I,F;D	F,F;A(L)(F),F;H$300,F,J;D	J,J;C	f,(L)(J);H$292,F,J;D	J,J;A	f,(L)(J);H$288,F,J;D	J,J;C$1,P;k	P,(L)(J);H$266,F,J;D	J,J;u(L)(J),J;H$296,F,P;D	P,P;AD	J,(L)(P);H$264,F,F;D	F,F;AD	J,(L)(F);C	K,I;C$1,K;C$1,G;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn18870(SB);A 40a,E
C	m+0(FP),F
A	40(F),J;M	J,a2;M	E,a5;C	f,E;R	a6;a0:
A	K,l1+12(FP)
H$940,I,J;D	J,J;A(L)(J),J;H$300,J,P;D	P,P;C	f,(L)(P);H$292,J,P;D	P,P;A	f,(L)(P);H$288,J,P;D	P,P;k	G,(L)(P);H$296,J,P;D	P,P;H$264,J,T;D	T,T;H$266,J,J;D	J,J;u(L)(J),W;AD	W,(L)(P);AD	W,(L)(T);C	W,P;H$1,P,P;AD	P,(L)(J);X$4,F,G;C	K,I;C$12,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18855(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a2;M	E,a1;C	f,E;R	a6;a1:C	F,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn18869(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:C	f,E
A E,r0+24(FP)
d(Z)
a3:M	E,a4;C	K,F;C	f,E;R	a6;a4:C	K,F;a5:C$1,E;a6:A	100a,I;A	I,80(F)
A E,r0+24(FP)
d(Z)

TEXT ·Fn17049(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;AI$31,G,a1;V	K,a0
A	I,l0+8(FP)
C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),G
A	l0+8(FP),I
A	l1+12(FP),K
C	G,J;C	E,G
C	m+0(FP),E
R	a2;a0:C	f,E
A E,r0+24(FP)
d(Z)
a1:C	32(E),J;a2:C$2147483647,L;Q	L,G;AG	a8;A	G,76a;H$8,I,L;D	L,L;C	L,88a;D	I,P;C	P,80a;A(J)(P),T;A(J)(L),W;Q	T,G;AG	a3;M	W,a4;C	f,W;a3:A	W,72a;H$1,G,K;C	W,I;C$9134288,G;C$314,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18828(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a9;C	32(J),F;C	88a,L;A	E,(F)(L);V	E,a7
A	l1+12(FP),K
A	76a,G;C	80a,P;C	E,W;C	J,E;C	F,J;a4:A	G,(J)(P);V	K,a6;V	G,a5;C	J,96a;C	W,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	76a,G;C	96a,J;C	88a,L;a5:A(J)(L),I;H	I,G,I;D	I,I;k	f,(J)(I);a6:C$1,E
A E,r0+24(FP)
d(Z)
a7:A	72a,I;A	I,(F)(L);C	f,E
A E,r0+24(FP)
d(Z)
a8:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a9;C$9134288,I;C$305,K;C$8508433,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a9;C$13,I;C$223,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,aa;a9:C	f,E
A E,r0+24(FP)
d(Z)
aa:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn17147(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	K,a6
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	K,I;C$9420218,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18072(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;M	E,a6;C	G,E;C$24126696,I;C E,8a;A I,16a;O ·gcasmFwdFn17099(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;V	E,a7;A	E,84a;C	32(K),G
A	l1+12(FP),F
H$12,F,J;D	J,J;D	F,F;A(G)(F),I;A(G)(J),G;A	G,76a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn19055(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;A	E,80a;C	32(K),G;A	76a,I;AO$3,I,a2;A	84a,F;H$4,F,J;D	J,J;C	J,96a;A(G)(J),L;M	L,a0;C	K,E;C$24126376,I;C E,8a;A I,16a;O ·gcasmFwdFn17099(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G;C	96a,F;A	E,(G)(F);V	E,a1;A	84a,F;a0:D	F,F;C	F,88a;A(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn17014(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3;C	32(E),F;C	88a,J;A	80a,L;A	L,(F)(J);C	96a,J;A(F)(J),I;C$5,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17036(SB)
C	m+0(FP),F
A	40(F),J;M	J,a3;C	32(F),I;R	a5;a1:C	K,E;A	84a,I;C$24126696,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17094(SB)
C	m+0(FP),G
A	40(G),G;M	G,a3;C	f,E
A E,r0+16(FP)
d(Z)
a2:A	84a,F;D	F,F;C	F,96a;A(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn17014(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3;C	32(E),K;C	96a,G;A	80a,F;A	F,(K)(G);A	84a,G;H$4,G,G;D	G,G;C	G,96a;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn17124(SB)
C	m+0(FP),K
A	40(K),G;V	G,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:C	32(K),I;C	96a,K;A	f,(I)(K);a5:
A	l0+8(FP),K
D	K,K;A	84a,G;A	G,(I)(K);a6:C$1,E
A E,r0+16(FP)
d(Z)
a7:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn17189(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
k(E),AU;M	I,a0;C$-1,E;R	a5;a0:C	32(E),J;H$40,I,L;D	L,L;A(J)(L),L;M	L,a1;C$-1,E;R	a5;a1:
C	E,m+0(FP)
Q$79,K;l	a8;Q$80,K;g	a3;AI$31,G,a2;C	f,E;R	a5;a2:H$4,L,I;D	I,I;A	G,(J)(I);C$1,E
A E,r0+24(FP)
d(Z)
a3:Q$81,K;l	a7;Q$1,K;AA	NE,P;Q$128,K;AA	NE,T;AM	T,P;g	a4;H$8,L,L;D	L,L;C$1,P;A	P,(J)(L);a4:H$44,I,L;D	L,L;A(J)(L),I;V	I,a6;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17205(SB);A 32a,E
C	m+0(FP),J
A	40(J),J;M	J,a9;a5:
A E,r0+24(FP)
d(Z)
a6:C	f,E
A E,r0+24(FP)
d(Z)
a7:H$4,L,I;D	I,I;A(J)(I),E
A E,r0+24(FP)
d(Z)
a8:
A	F,l3+20(FP)
D	L,F;C	F,64a;A(J)(F),I;C$9119336,K;C$161,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),F;M	F,a9
A	l3+20(FP),I
V	I,ab;C$9119336,K;C$166,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18840(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,aa;a9:C	f,E
A E,r0+24(FP)
d(Z)
aa:C	32(F),I;C	64a,K;A	E,(I)(K);Q$0,E;AA	NE,E
A E,r0+24(FP)
d(Z)
ab:C	32(E),I;C	64a,K;A	f,(I)(K);C$1,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn17249(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;C$48,I;C$9124117,K;C$279,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4;M	E,a0;C	f,F;R	a2;a0:A	E,68a;C	32(F),I;H$24,E,K;D	K,K;C$6322191875120,G;C	G,(I)(K);C	F,E;C E,8a;O ·gcasmFwdFn19029(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a4;C	32(I),F;A	68a,J;H$40,J,L;D	L,L;A	E,(F)(L);M	E,a1;C	I,E;C	J,I;C$9124117,K;C$290,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),F;M	F,a4;C	f,E
A E,r0+16(FP)
d(Z)
a1:
A	l0+8(FP),L
H$40,L,L;D	L,L;A	J,(F)(L);C	I,E;C$15408,I;C$9124117,K;C$37,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18826(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4;C	32(F),K;A	68a,G;H$4,G,J;D	J,J;A	E,(K)(J);V	E,a3;H$8,G,I;D	I,I;C$15408,F;C	F,(K)(I);H$16,G,I;D	I,I;C	f,(K)(I)
A	l0+8(FP),I
H$20,I,I;D	I,I;C$1,F;A	F,(K)(I);H$44,G,I;D	I,I;c(K)(I),G;AF$8,G,G;k	G,(K)(I);a2:C	F,E
A E,r0+16(FP)
d(Z)
a3:C	F,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn17244(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a4;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9124117,I;C$309,K;C$8499196,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$32,I;C$524320,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn17450(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;A	J,76a;X$16,J,L;A	L,80(E);X$4,J,L;D	L,L;C	L,96a;A	f,(F)(L);X$4,J,K;C	I,F;C	G,I;C	F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17089(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;AO$31,E,a0;C	32(F),J;C	96a,L;A(J)(L),K;M	K,a1;a0:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9124952,I;C$92,K;C$8700917,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$13,I;C$524301,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a5;C	f,E;R	a4;a1:A	E,92a
A	l1+12(FP),I
C	E,G;C	F,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17210(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;C	32(F),J;A	92a,L;Q	L,E;l	a2;C	f,I;R	a7;a2:C$1,E;a3:A	E,80a;C	96a,L;A(J)(L),I;C	F,E;C$9124952,K;C$107,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;M	J,a5;C	F,J;A	80a,E;a4:A	76a,I;A	I,80(J)
A E,r0+24(FP)
d(Z)
a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:A	84a,I;a7:Q$0,E;AT	a8;H	I,E,P;A	P,84a;C	96a,T;A(J)(T),J;X	E,L,G;A	G,88a;H	J,P,K;C	F,E
A	l1+12(FP),I
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17210(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;C	32(F),J;A	88a,L;Q	L,E;g	a6;R	a2;a8:C	f,E;R	a3

TEXT ·Fn17553(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$4,I,G;D	G,G;C	G,80a;A(K)(G),F;M	F,a1
A	I,l0+8(FP)
C$24142792,I;C E,8a;A I,16a;O ·gcasmFwdFn17099(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G;C	80a,F;A	E,(G)(F);V	E,a0;D	E,F;C$1,J;A	J,(G)(F);C	K,E;C$21,I;C E,8a;A I,16a;O ·gcasmFwdFn19055(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G;C	80a,F;A(G)(F),J;H$8,J,J;D	J,J;A(G)(J),J;D	J,J;A	E,(G)(J);A(G)(F),F;H$8,F,F;D	F,F;A(G)(F),F;H$8,F,F;D	F,F;C$1,J;A	J,(G)(F)
A	l0+8(FP),F
D	F,F;C	F,72a;A(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn17014(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;C$22,I;C E,8a;A I,16a;O ·gcasmFwdFn19055(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),I;C	72a,K;A	E,(I)(K);R	a2;a0:C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9132289,I;C$41,K;C$8499822,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$46,I;C$524301,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a4;C	f,E
A E,r0+16(FP)
d(Z)
a1:D	I,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn19065(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;Q$22,E;g	a3;C	32(K),I;a2:C	80a,K;A(I)(K),E
A E,r0+16(FP)
d(Z)
a3:C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9132289,I;C$30,K;C$9056823,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$46,I;C$108,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn17721(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;A	80(E),F;A	F,108a;X$16,F,J;A	J,80(E);X$4,F,J;D	J,J;A	f,(G)(J);H$4,I,L;D	L,L;A(G)(L),L;Q$4,L;g	a0;H$8,I,L;D	L,L;A(G)(L),L;A	L,(G)(J);M	L,a3;C	f,I;R	a7;a0:Q$6,L;l	a1;C	f,I;R	a7;a1:C	J,112a;X$4,F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18920(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;M	E,a2;C	G,E;A	108a,F;C	f,I;R	a7;a2:C	32(G),K;C	112a,F;A(K)(F),F;V	F,a4;C	G,E;C	K,G;C	F,L
A	l1+12(FP),K
A	108a,F;a3:A	L,104a;C$9046385,I;R	a9;a4:C$4,E;R	a6;a5:C	f,E
A E,r0+16(FP)
d(Z)
a6:
A	l1+12(FP),I
D	I,I;A	E,(K)(I);C	G,E;A	108a,F;C$1,I;a7:A	F,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a8:A	100a,F;H$1,F,L;A	88a,F;H$1,F,I;C	K,E;a9:A	L,100a;A	I,88a;D	L,K;C	K,112a;k(G)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,84a
C	m+0(FP),E
C	32(E),K;A	88a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	84a,F;Q	F,E;g	aa;C	112a,J;c(G)(J),J;M	J,a8;C	F,E;R	ab;aa:C	E,I;C	F,E;C	I,F;ab:Q	F,E;g	ac;C$24168144,E;R	an;ac:A	104a,E;C$9046869,I;R	ae;ad:A	96a,F;H$1,F,E;A	80a,F;H$1,F,I;ae:A	E,96a;A	I,80a;D	E,F;C	F,112a;k(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,76a
C	m+0(FP),E
C	32(E),K;A	80a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	76a,F;Q	F,E;g	af;C	112a,J;c(G)(J),J;M	J,ad;C	F,E;R	ag;af:C	E,I;C	F,E;C	I,F;ag:Q	F,E;g	ah;C$24168152,E;R	an;ah:A	104a,E;C$9017062,I;R	aj;ai:A	92a,F;H$1,F,E;A	72a,F;H$1,F,I;aj:A	E,92a;A	I,72a;D	E,F;C	F,112a;k(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,68a
C	m+0(FP),E
C	32(E),K;A	72a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	68a,F;Q	F,E;g	ak;C	112a,J;c(G)(J),J;M	J,ai;C	F,E;R	al;ak:C	E,I;C	F,E;C	I,F;al:Q	F,E;l	am;C	K,E;A	108a,F;C	f,I;R	a7;am:C$24168160,E;an:D	E,I;A(G)(I),I;AI$31,I,ao;C	K,E;A	108a,F;C	f,I;R	a7;ao:C	I,E;C	G,F;C	K,G;C	F,K;R	a6

TEXT ·Fn17760(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	a9;a0:
C	E,m+0(FP)
C	32(E),F;X$32,G,G;A	G,80(E);D	I,G;A(F)(G),G;H$56,G,J;D	J,J;A(F)(J),J;V	J,a4;D	K,L;A(F)(L),L;Q	G,L;g	a3;H$4,K,G;D	G,G;A(F)(G),G;V	G,a1;H$4,I,L;D	L,L;A(F)(L),F;V	F,a1;Q	G,F;g	a3;a1:Q	I,K;g	a2;C$1,I;R	a5;a2:w	56(E),(G,F);v	F,J;AG	a8;H	J<<4,G,G;w(G),(G,q);C	Ty4(SB),F;v	F,G;g	a7;C(q),G;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a6;C	E,I;C	G,E;R	a5;a3:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a6;C$9134136,I;C$806,K;C$8406055,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6;C$16,I;C$101,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a6;C	J,E;C	f,I;R	a5;a4:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a6;C$9134136,I;C$799,K;C$8406055,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6;C$16,I;C$786689,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a6;C	J,E;C	f,I;a5:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn17779(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;D	I,L;A(J)(L),L;H$88,L,P;D	P,P;A(J)(P),P;V	P,a3;D	K,T;A(J)(T),T;Q	L,T;g	a1;H$16,I,T;D	T,T;A(J)(T),T;V	T,a0;H$4,K,W;D	W,W;A(J)(W),W;Q	T,W;t	NE,W,f,W;M	W,a1;D	G,W;A(J)(W),W;Q	L,W;g	a1;H$4,G,L;D	L,L;A(J)(L),J;V	J,a2;Q	T,J;l	a2;R	a1;a0:D	G,T;A(J)(T),J;Q	L,J;l	a2;a1:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9134136,I;C$989,K;C$8800410,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$16,I;C$101,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a4;C	f,E
A E,r0+24(FP)
d(Z)
a2:w	56(E),(J,L);v	L,P;AG	a7;H	P<<4,J,J;w(J),(J,q);C	Ty6(SB),L;v	L,J;g	a6;C(q),J;O(J)
C	m+0(FP),J
A	40(J),J;M	J,a4
A E,r0+24(FP)
d(Z)
a3:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9134136,I;C$985,K;C$8800410,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$16,I;C$786689,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Aa$0

TEXT ·Fn17783(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ap;a0:
C	E,m+0(FP)
C	32(E),L;X$32,J,J;A	J,80(E);D	I,J;A(L)(J),J;H$204,J,J;D	J,J;A(L)(J),J;V	J,a1;w	56(E),(L,P);v	P,J;AG	ao;H	J<<4,L,J;w(J),(J,q);C	Ty6(SB),L;v	L,J;g	an;C(q),J;O(J)
C	m+0(FP),J
A	40(J),L;V	L,ad;R	ae;a1:H$92,I,J;D	J,J;A(L)(J),L;M	L,a2;C	E,J;C	f,E;R	ad;a2:
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	J,112a;V	F,a3;C	f,L;R	a4;a3:C E,8a;O ·gcasmFwdFn17284(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,ae;V	E,ac;C	E,F;C	F,L;C	I,E;a4:A	F,100a;A	L,88a;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn17286(SB)
C	m+0(FP),E
A	40(E),K;M	K,ae;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn17288(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ae;M	E,a5;C	32(K),G;C	f,E;R	a8;a5:A	E,96a;C	E,I;C	K,E;C$2,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17316(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ae;C	32(G),F;M	E,a6;C	G,K;C	F,G;C	f,E;R	a8;a6:
A	l0+8(FP),J
H$8,J,J;D	J,J;C	J,104a;A(F)(J),K;C	G,E;A	96a,I;C	I,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17351(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,ae;C	32(F),P;M	E,a7;C	F,K;C	P,G;C	f,E;R	a8;a7:C	104a,T;A(P)(T),T;C	112a,W;A(P)(W),L;C	F,E
A	l1+12(FP),I
A	l2+16(FP),K
A	96a,G;C	T,F;A	100a,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn17300(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,ae;C	32(P),G;Q$0,E;AA	NE,K;C	K,E;C	P,K;a8:A	E,92a;A	100a,I;V	I,af;H$36,I,F;D	F,F;A(G)(F),J;M	J,ab;H$24,I,F;D	F,F;A(G)(F),J;X$1,J,J;A	J,(G)(F);H$32,I,F;D	F,F;A(G)(F),L;H$20,I,P;D	P,P;A(G)(P),P;H	J<<2,P,J;D	J,J;A(G)(J),J;Q	L,J;AG	ag;H$12,I,P;D	P,P;A(G)(P),T;H	J,T,W;X	L,W,W;A	W,(G)(P);X$1,T,P;s$15,P,P;X	J,L,T;AI$0,T,aa;X$1,T,T;V	P,a9;X$1,P,P;R	aa;a9:H$4,I,W;D	W,W;A(G)(W),U;H$320,U,U;D	U,U;A(G)(U),U;A	U,(G)(W);C$15,P;aa:H$1,J,W;Q	W,L;g	ai;R	ag;ab:X$1,J,J;A	J,(G)(F);R	af;ac:C	I,J;C	f,E;ad:A	80(J),I;H$32,I,I;A	I,80(J)
A E,r0+24(FP)
d(Z)
ae:C	f,E
A E,r0+24(FP)
d(Z)
af:C	K,E;A	88a,I;C E,8a;A I,16a;O ·gcasmFwdFn17285(SB)
C	m+0(FP),K
A	40(K),G;M	G,ae;C	K,J;A	92a,E;R	ad;ag:H$40,I,L;D	L,L;A	f,(G)(L);A	J,(G)(F);R	af;ah:X$2,T,T;C	L,P;ai:M	P,aj;H$4,I,L;D	L,L;A(G)(L),P;H$320,P,P;D	P,P;A(G)(P),P;A	P,(G)(L);C$15,L;R	ak;aj:X$1,P,L;ak:V	L,al;X$1,L,L;R	am;al:H$4,I,P;D	P,P;A(G)(P),W;H$320,W,W;D	W,W;A(G)(W),W;A	W,(G)(P);C$15,L;am:Q$2,T;g	ah;R	ag;an:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);ao:O	Tbnd(SB);ap:R	ap

TEXT ·Fn18238(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);X$4,J,L;D	L,L;A	f,(F)(L);X$8,J,P;D	P,P;A	f,(F)(P);M	I,a0;C	f,I;R	ah;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	J,72a;C	L,96a;C	P,88a;V	G,a1;V	K,ak;D	K,T;A(F)(T),T;V	T,ak
A	K,l1+12(FP)
R	aj;a1:C	f,G;a2:A	G,84a;V	K,a5;D	K,T;A(F)(T),T;V	T,a5;R	a4;a3:C	G,E;C	L,T;C	J,K;a4:A	K,76a;C$9137268,I;C	T,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,a6;A	76a,J;H$20,J,J;D	J,L;A(F)(L),L;M	L,a3;C	G,E
A	l0+8(FP),I
A	84a,G;A	72a,J;C	96a,L;C	88a,P;a5:C	f,K;R	a7;a6:C	G,E
A	l0+8(FP),I
A	84a,G;A	72a,J;C	96a,L;C	88a,P;A	76a,K;a7:AF	K,G,T;M	T,a8;C$1,I;R	ah;a8:V	K,a9;X$8,J,G;C	K,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18909(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,af;V	E,ad;C	32(G),F;C	G,E
A	l0+8(FP),I
A	84a,G;A	72a,J;C	96a,L;C	88a,P;a9:M	G,aa;C	f,K;R	ab;aa:X$4,J,K;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn18909(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,af;C	32(G),F;C	96a,J;A(F)(J),L;V	E,ae;C	G,E
A	l0+8(FP),I
C	88a,P;C	L,K;ab:A(F)(P),F;C	K,G;C	F,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18229(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,af;V	E,ac;C	F,E;A	72a,J;C$1,I;R	ah;ac:C	32(F),K;C	96a,G;A(K)(G),K;C	F,G;C	K,L;R	ae;ad:C	f,L;ae:C	G,E;C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn17305(SB)
C	m+0(FP),E
A	40(E),K;M	K,af;C	32(E),K;C	88a,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),K
A	40(K),G;V	G,ag;af:C	f,E
A E,r0+24(FP)
d(Z)
ag:C	K,E;A	72a,J;C	f,I;ah:A	J,80(E);C	I,E
A E,r0+24(FP)
d(Z)
ai:C	G,E;C	L,T;C	J,K;aj:A	K,80a;C$8438167,I;C	T,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,al;A	80a,J;H$20,J,J;D	J,L;A(F)(L),L;M	L,ai;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;C	96a,L;C	88a,P;ak:C	f,G;R	a2;al:C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
A	72a,J;C	96a,L;C	88a,P;A	80a,G;R	a2

TEXT ·Fn18346(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),J;H$76,I,L;D	L,L;A(J)(L),L;Q$1,L;AL	a1;V	L,a0;g	a2;H$68,I,G;D	G,G;A(J)(G),K;H$9,I,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn18338(SB)
C	m+0(FP),G
A	40(G),G;M	G,a8;C$1,E
A E,r0+16(FP)
d(Z)
a0:H$68,I,G;D	G,G;A(J)(G),K;H$9,I,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn18311(SB)
C	m+0(FP),G
A	40(G),G;M	G,a8;C$1,E
A E,r0+16(FP)
d(Z)
a1:Q$2,L;l	a5;Q$3,L;l	a3;a2:C$1,E;R	a6;a3:D	I,L;A(J)(L),L;H$68,I,P;D	P,P;A(J)(P),G;H$4,I,P;D	P,P;A(J)(P),F;H$9,I,K;C	L,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18341(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;V	E,a4;C$1,E;R	a6;a4:C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a8;C$9132372,I;C$47,K;C$8890833,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C$16,I;C$166,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a8;C	f,E;R	a6;a5:D	I,L;A(J)(L),L;H$68,I,P;D	P,P;A(J)(P),G;H$4,I,P;D	P,P;A(J)(P),F;H$9,I,K;C	L,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18310(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;V	E,a7;C$1,E;a6:
A E,r0+16(FP)
d(Z)
a7:C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a8;C$9132372,I;C$37,K;C$8890833,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C$16,I;C$166,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,a9;a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn1848(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;D	I,G;C	G,64a;A(K)(G),F;H$20,F,J;D	J,J;A(K)(J),J;V	J,a0;A	J,48a;H$16,F,F;D	F,F;A(K)(F),F;A	F,44a;C	F,I;R	a2;a0:C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn13313(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;C	32(E),K;C	64a,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),E;C	64a,I;A	f,(E)(I)
d(Z)
a1:
d(Z)
a2:H$8,F,L;D	L,L;c(K)(L),L;V	L,a4;D	F,L;A(K)(L),L;D	L,P;A(K)(P),T;X$1,T,W;A	W,(K)(P);Q$1,T;g	a4;A	F,56a;A	L,60a;H$20,L,P;D	P,P;A(K)(P),P;V	P,a3;H$16,L,T;D	T,T;A(K)(T),T;AR$4,P,P;R	a6;a3:C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn13313(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;A	60a,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;C	32(E),K;A	44a,I;C	64a,G;A	56a,F;A	48a,J;a4:H$32,F,F;H	J<<5,I,L;Q	F,L;g	a2;A(K)(G),F;R	a0;a5:X$16,P,P;H$16,T,T;a6:H$8,T,W;D	W,W;c(K)(W),W;Q$13,W;g	a7;A	T,52a;A	P,40a;D	T,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;C	32(E),K;A	44a,I;C	64a,G;A	56a,F;A	48a,J;A	60a,L;A	40a,P;A	52a,T;a7:Q$16,P;g	a5;R	a3

TEXT ·Fn18508(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),G;A	80(E),F;A	F,64a;X$16,F,J;A	J,80(E);X$4,F,F;D	F,F;C	F,80a;A	f,(G)(F);C E,8a;S(I,K),16a;O ·gcasmFwdFn18496(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a4;Q$0,E;AL	a0;C	G,F;R	a6;a0:C	32(G),F
A	l2+16(FP),J
H$4,J,L;D	L,L;A(F)(L),L;Q$2,L;l	a1;C	G,F;C	f,E;R	a6;a1:
A	l0+8(FP),I
Q$1,I;l	a2;Q$7,I;g	a3;H$28,J,L;D	L,L;C$50,P;A	P,(F)(L);H$24,J,L;D	L,L;A	64a,P;X$4,P,T;A	T,(F)(L);H$40,J,L;C	80a,T;A	L,(F)(T);R	a3;a2:H$20,J,K;D	K,K;C	K,72a;A(F)(K),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn19057(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),F;C	72a,J;A	f,(F)(J)
A	l2+16(FP),G
H$24,G,J;D	J,J;A	E,(F)(J)
A	l0+8(FP),I
C	K,G
A	l2+16(FP),J
a3:C	G,E
A	l1+12(FP),K
C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18495(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4
A	l0+8(FP),K
Q$7,K;g	a6;Q$0,E;AT	a6;A	E,68a;C	32(F),K;C	80a,G;A(K)(G),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn19060(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	32(K),I
A	l2+16(FP),G
H$24,G,F;D	F,F;A	f,(I)(F);H$20,G,G;D	G,G;A	E,(I)(G);C	K,F;A	68a,E;a6:A	64a,I;A	I,80(F)
A E,r0+24(FP)
d(Z)

TEXT ·Fn18515(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);X$4,J,L;D	L,L;A	f,(F)(L);Q$7,I;g	a1;D	G,I;A(F)(I),I;D	I,I;c(F)(I),I;AM$6,I;l	a0;C$4,I;C	f,K;C$1,L;R	aa;a0:C	f,L;R	ab;a1:Q$8,I;l	a2;C	f,L;R	ab;a2:
C	E,m+0(FP)
A	G,l2+16(FP)
A	J,64a;C	L,80a;H$32,G,G;D	G,G;A(F)(G),I;X$4,J,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn18929(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8;V	E,a7;C	32(G),K
A	l2+16(FP),F
D	F,J;A(K)(J),J;H$12,J,J;D	J,J;A(K)(J),J;C	80a,L;A(K)(L),L;R	a4;a3:A	76a,F;H$1,F,J;A	72a,F;H$1,F,L;C	G,K
C	m+0(FP),G
a4:A	J,76a;A	L,72a;D	J,F;C	F,80a;k(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,68a
C	m+0(FP),E
C	32(E),K;A	72a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	68a,F;Q	F,E;g	a5;C	80a,J;c(G)(J),J;M	J,a3;C	F,E;R	a6;a5:C	E,I;C	F,E;C	I,F;a6:Q	F,E;l	a9;C	K,G;a7:C	G,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a8;C$9131175,I;C$2071,K;C$8431118,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C$6,I;C$524550,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a8;C	32(J),G;C	J,E;A	64a,J;C$20,I;C	f,K;C	G,F;C	f,L
A	l2+16(FP),G
R	aa;a8:C	f,E
A E,r0+24(FP)
d(Z)
a9:C	K,E;A	64a,J;C$20,I;C$1,K;C	G,F;C$1,L
A	l2+16(FP),G
aa:H	I,G,I;D	I,I;A	K,(F)(I);ab:A	J,80(E);C	L,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn18516(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),K;H$24,G,G;D	G,G;C	G,80a;A(K)(G),I;A	I,76a;A	f,(K)(G);C E,8a;A I,16a;O ·gcasmFwdFn18585(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ao;Q$408,E;l	al;Q$28,E;l	a0;C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,ao;C$9131175,I;C$1547,K;C$8935739,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,ao;C$6,I;C$224,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,ao;C	f,E
A E,r0+24(FP)
d(Z)
a0:C	K,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn18583(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ao;C	32(K),G;M	E,a1;C	f,F;R	a2;a1:H$36,E,F;D	F,F;A(G)(F),F;a2:V	F,an;X$1126,F,J;Q$85,J;AL	a8;Q$2,J;AL	a5;Q$1126,F;g	a3;C$24243360,E;R	ai;a3:Q$1127,F;g	a4;C$24243388,E;R	ai;a4:Q$1128,F;g	ae;C$24243416,E;R	ai;a5:Q$1129,F;g	a6;C$24243444,E;R	ai;a6:Q$1130,F;g	a7;C$24243472,E;R	ai;a7:Q$5,J;AS	ah;R	ae;a8:Q$88,J;AL	ab;Q$1212,F;g	a9;C$24243500,E;R	ai;a9:Q$1213,F;g	aa;C$24243528,E;R	ai;aa:Q$1214,F;g	ae;C$24243556,E;R	ai;ab:Q$1215,F;g	ac;C$24243584,E;R	ai;ac:Q$1216,F;g	ad;C$24243612,E;R	ai;ad:Q$1217,F;g	ae;C$24243640,E;R	ai;ae:Q$1,F;g	af;C$24243668,E;R	ai;af:Q$2,F;g	ag;C$24243696,E;R	ai;ag:Q$3,F;g	ah;C$24243724,E;R	ai;ah:C	f,E;ai:M	E,aj;C	f,F;R	ak;aj:D	E,F;A(G)(F),F;ak:C	80a,J;A	F,(G)(J);R	ap;al:C	K,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn18493(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ao;C	32(K),G;H$8,E,F;D	F,F;A(G)(F),F;V	F,an;H$16,F,F;D	F,F;A(G)(F),F;V	F,an;Q$0,F;AT	am;C	f,E;R	at;am:C	f,E;R	ar;an:C	80a,J;A(G)(J),F;R	ap;ao:C	f,E
A E,r0+24(FP)
d(Z)
ap:V	F,aq;C	K,E;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),G
A	l2+16(FP),F
H$20,F,J;D	J,J;A	E,(G)(J);C	K,E
A	l0+8(FP),I
A	l1+12(FP),K
C	F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18495(SB);A 32a,E
C	m+0(FP),K
A	40(K),K;M	K,ao
A E,r0+24(FP)
d(Z)
aq:C$1,E
A E,r0+24(FP)
d(Z)
ar:C	80a,J;A	E,(G)(J);C	E,F;R	ap;as:H$16,E,E;at:C	·_consts+1552(SB),J;H	E,J,J;D	J,J;A(G)(J),J;Q	F,J;l	av;C	·_consts+1560(SB),J;H	E,J,J;D	J,J;A(G)(J),J;Q	F,J;l	au;Q$640,E;g	as;C	f,E;R	ar;au:C	·_consts+1568(SB),F;H	E,F,F;D	F,F;A(G)(F),E;R	ar;av:C	·_consts+1576(SB),F;H	E,F,F;D	F,F;A(G)(F),E;R	ar

TEXT ·Fn1866(SB),$144-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;C	K,I;C	G,K;C$1,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn1864(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a2;A	E,120a;C	32(L),K
A	l0+8(FP),G
H$4,G,G;D	G,G;A(K)(G),G;A	G,104a
A	l1+12(FP),G
H$12,G,G;D	G,G;C	G,128a;A(K)(G),G;H$108,G,G;D	G,G;A(K)(G),I;A	I,116a;C	L,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	104a,I;A	116a,K;C	E,G
C	m+0(FP),E
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),K
C	32(K),G;D	E,F;A(G)(F),F;A	F,100a;C	128a,F;A(G)(F),F;H$104,F,F;D	F,F;A(G)(F),I;A	I,112a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
A	l0+8(FP),I
A	100a,K
A	l1+12(FP),G
A	120a,F
A	l2+16(FP),J
A	112a,L;C	E,P
C	m+0(FP),E
C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn1865(SB);A 48a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;A	120a,I;V	I,a0;A	E,96a
A	l2+16(FP),G
V	G,a3;C	32(K),F;C	I,J;R	a5;a0:V	E,a1;C	K,E;C$9844351,I;C E,8a;A I,16a;O ·gcasmFwdFn16175(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2
A	l1+12(FP),I
C	E,G;C	K,E;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;M	G,a2;a1:
d(Z)
a2:
d(Z)
a3:C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;A	96a,E
C	m+0(FP),K
R	a0;a4:X$1,F,L;A	124a,P;H$16,P,I;A	96a,E
C	m+0(FP),K
A	120a,J;C	G,F;C	L,G;a5:A	I,124a;A	G,108a;H$8,I,L;D	L,L;c(F)(L),L;X$7,L,L;s$255,L,L;Q$1,L;AQ	a7
A	l0+8(FP),L
H$8,L,P;D	P,P;A(F)(P),F;M	F,a6;C	P,128a;C	K,E;C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a2;C	32(I),G;C	128a,J;A	E,(G)(J);A	124a,I
C	m+0(FP),K
C	E,F;a6:C	K,E;C	I,K;C	F,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn13302(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a2;C	32(E),G;R	a8;a7:C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),G;a8:A	108a,F;Q$1,F;g	a4;A	120a,I;C	E,K;R	a3

TEXT ·Fn18927(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;A	80(E),L;X$16,L,P;A	P,80(E);X$4,L,P;D	P,P;A	f,(J)(P);V	I,a5
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	L,64a;C	P,96a;X$4,L,F;A	F,76a;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18928(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;M	E,a0;C	J,E;A	64a,L;C	f,I;R	a7;a0:C	32(J),F;C	96a,L;A(F)(L),I;M	I,a2;C	J,E;C$1,I;C$9123201,K;C$1641,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;M	E,a1;C	F,E;A	64a,L;C	f,I;R	a7;a1:C	32(F),J;R	a4;a2:C	J,E;C$9123201,K;C$1647,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18826(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;M	E,a3;C	F,E;A	64a,L;C	f,I;R	a7;a3:A	E,72a
A	l0+8(FP),I
A	l1+12(FP),K
C	E,G;C	F,E;A	76a,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18928(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;C	32(J),L;V	E,a6;C	J,F;C	L,J;A	72a,E;a4:A	E,68a
A	l2+16(FP),L
D	L,L;C	L,88a;A(J)(L),I
A	l3+20(FP),L
D	L,L;C	L,80a;A(J)(L),K;C	F,E;C$9123201,G;C$1658,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
C	m+0(FP),J
A	40(J),L;M	L,a8;C	32(J),I;C	88a,K;A	68a,G;A	G,(I)(K);C	96a,K;A(I)(K),K;C	80a,G;A	K,(I)(G);C	J,E;A	64a,L;a5:C$1,I;R	a7;a6:C	96a,P;A(L)(P),K;C	J,E;A	72a,I;C$9123201,G;C$1653,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
C	m+0(FP),J
A	40(J),L;M	L,a8;C	J,E;A	64a,L;C	f,I;a7:A	L,80(E);C	I,E
A E,r0+24(FP)
d(Z)
a8:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn18995(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),L;A	96(E),P;X	P,L,P;Q$65536,P;AS	a0;O Hp0(SB);R	ae;a0:
C	E,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	J,l4+24(FP)
C	32(E),K;X$32,L,G;A	G,80(E);H$40,I,G;D	G,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn19286(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;V	E,a5;C	32(K),W;D	E,U;A(W)(U),Y;H$92,Y,j;D	j,j;A(W)(j),j;V	j,a5;A	E,92a;C	U,96a;H$56,Y,j;D	j,j;A(W)(j),j;V	j,a2;H$4,E,G;D	G,G;w	56(K),(F,J);C	j,L;A(W)(G),I;v	J,L;AG	ad;H	L<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	ac;C(q),G;C	K,E;O(G)
C	m+0(FP),K
A	40(K),G;M	G,a7;M	E,a1;C	f,I;R	a6;a1:C	32(K),W;C	96a,U;A(W)(U),Y;A	92a,E;a2:H$92,Y,j;D	j,j;A(W)(j),j;M	j,a3;C	f,I;R	a4;a3:H$4,E,Y;D	Y,Y;w	56(K),(n,r);A(W)(Y),I;v	r,j;AG	ab;H	j<<4,n,W;w(W),(W,q);C	Ty10(SB),Y;v	Y,W;g	aa;C(q),W;C	K,E
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
A	l4+24(FP),J
C	f,L;C	f,P;C	f,T;O(W)
C	m+0(FP),W
A	40(W),U;M	U,a7;C	32(W),G;C	96a,F;A(G)(F),Y;C	W,K;C	G,W;C	E,I;A	92a,E;a4:H$60,Y,G;D	G,G;A(W)(G),G;V	G,a6;H$4,E,F;D	F,F;w	56(K),(J,L);A(W)(F),F;v	L,G;AG	a9;H	G<<4,J,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	a8;A	I,88a;C(q),G;C	K,E;C	F,I;O(G)
C	m+0(FP),K
A	40(K),G;M	G,a7;A	88a,I;R	a6;a5:C	K,E
A	l1+12(FP),I
A	l2+16(FP),K
A	l3+20(FP),G
A	l4+24(FP),F
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn19270(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a7;C	J,K;C	E,I;a6:A	80(K),G;H$32,G,G;A	G,80(K);C	I,E
A E,r0+32(FP)
d(Z)
a7:C	f,E
A E,r0+32(FP)
d(Z)
a8:C	G,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	W,E;C	Y,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn1927(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
C l1+16(FP),K
A l2+24(FP),G
C	32(E),F;A	80(E),J;A	J,64a;X$16,J,L;A	L,80(E);H$32,I,P;D	P,P;C(F)(P),P;v	P,K;AA	LT,T;v$0,K;AA	GE,W;AM	W,T;g	a0;D	L,T;C	K,(F)(T);X$8,J,J;D	J,J;X$1,P,T;C	T,(F)(J);C	·_consts+504(SB),J;A(F)(J),I;v$0,P;C$9012897,F;C$9012659,J;t	EQ,F,J,K;C	L,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1920(SB)
C	m+0(FP),F
A	40(F),J;M	J,a1;R	a4;a0:
A	G,l2+24(FP)
D	I,G;A(F)(G),G;H$8,I,J;D	J,J;C(F)(J),J;H$16,I,L;D	L,L;C(F)(L),F;X$1,J,J;H	F,K,K;s	K,J,K;H	K<<4,G,I;A	I,68a;C E,8a;A I,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;V	G,a2;a1:
d(Z)
a2:C	32(K),E
A	l2+24(FP),I
D	I,G;A(E)(G),G;H$4,I,F;D	F,F;A(E)(F),F;H$8,I,I;D	I,I;A(E)(I),I;A	68a,J;H$8,J,L;D	L,L;A	I,(E)(L);H$4,J,L;D	L,L;A	F,(E)(L);D	J,F;A	G,(E)(F);AM$65280,I;g	a3;C	K,F;R	a4;a3:D	G,I;A(E)(I),G;H$1,G,G;A	G,(E)(I);C	K,F;a4:A	64a,E;A	E,80(F)
d(Z)

TEXT ·Fn19310(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,100a;X$16,J,L;A	L,80(E);X$4,J,L;D	L,L;C	L,128a;A	f,(F)(L);X$8,J,P;D	P,P;C	P,120a;A	f,(F)(P);H$12,K,T;D	T,T;A(F)(T),W;H$88,W,U;D	U,U;A(F)(U),U;s$61440,U,U;Q$4096,U;l	a0;C$5,G;R	a2;a0:H$68,W,W;D	W,W;A(F)(W),W;M	W,a1;C$-1,G;R	a2;a1:C	T,112a;X$8,J,G;C	W,I;C$24342612,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17060(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;V	E,a7;C	32(F),G;C	F,E;A	100a,J;C	112a,T;C	G,F;C$16,G;a2:A	G,108a;A(F)(T),I;X$4,J,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn19342(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;C	32(G),K;Q$0,E;AT	a4;A	E,104a
A	l1+12(FP),F
H$8,F,F;D	F,F;A(K)(F),F;D	F,F;A(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn19055(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;C	32(K),P;C	120a,T;A(P)(T),F;C	128a,T;A(P)(T),J
A	l0+8(FP),I
A	108a,G;A	104a,L;C	E,P;C	K,E;C	P,K;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn20006(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a5;V	E,a3;C$1,E;R	a8;a3:C	32(P),F;C	128a,J;A(F)(J),I;C	P,E;C$9128779,K;C$71,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),K;C	E,G;a4:C	120a,F;A(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn17052(SB)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+16(FP)
d(Z)
a6:C	K,F;a7:C	F,P;C	f,E;a8:A	100a,I;A	I,80(P)
A E,r0+16(FP)
d(Z)

TEXT ·Fn1934(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	a7;a0:C	32(E),F;X$32,G,G;A	G,80(E);H$64,I,G;D	G,G;A(F)(G),G;H$8,G,G;D	G,G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	a6;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a5
C	E,m+0(FP)
A	K,l1+12(FP)
C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),G
A	l1+12(FP),I
H$32,I,F;D	F,F;C(G)(F),J;H$8,I,L;D	L,L;C(G)(L),P;v	J,P;g	a3;A	E,68a;C	F,80a;C	L,72a;H	J,J,G;C	K,E;C	G,K;C E,8a;A I,16a;C K,24a;O ·gcasmFwdFn1925(SB)
C	m+0(FP),G
A	40(G),F;V	F,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(G),I;A	68a,E;C	G,K;C	80a,F;C	72a,L;C	I,G
A	l1+12(FP),I
a3:D	E,J;A(G)(J),J;H$4,E,P;D	P,P;A(G)(P),P;D	I,T;A(G)(T),T;H$24,I,I;D	I,I;A(G)(I),W;H	W<<4,T,T;H$8,E,W;D	W,W;A(G)(W),W;H$8,T,U;D	U,U;A	W,(G)(U);H$4,T,U;D	U,U;A	P,(G)(U);D	T,P;A	J,(G)(P);AM$65280,W;l	a4;D	J,J;A(G)(J),P;H$1,P,P;A	P,(G)(J);a4:C(G)(F),J;H$1,J,J;C	J,(G)(F);C(G)(L),F;C(G)(I),J;X$1,F,F;H$1,J,J;s	J,F,F;C	F,(G)(I);A	80(K),I;H$32,I,I;A	I,80(K);C	f,E
A E,r0+16(FP)
d(Z)
a5:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Aa$0;R	a7

TEXT ·Fn19355(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),F;X$16,F,J;C	32(E),L;A	J,80(E);X$4,F,K;Q$4,F;l	a0;H$8,I,J;D	J,J;A(L)(J),P;H$8,P,P;D	P,P;A(L)(P),P;D	K,T;A	P,(L)(T);A(L)(J),J;D	J,J;A(L)(J),J;X$8,F,P;D	P,P;A	J,(L)(P);a0:Q$12,F;l	a1;X$12,F,J;H$4,I,P;D	P,P;A(L)(P),P;D	J,J;A	P,(L)(J);a1:
C	E,m+0(FP)
A	F,64a;X$8,F,F;D	F,F;A(L)(F),G;C	f,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn19339(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4;M	E,a2;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a4;C$9132442,I;C$690,K;C$9365965,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C$4,I;C$524292,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a4;C	f,E;R	a7;a2:A	E,68a;C	32(F),G;A	64a,J;X$12,J,J;D	J,J;C	J,80a;A(G)(J),K;C	E,I;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn19354(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a4;M	E,a3;C	G,E;A	68a,I;C E,8a;A I,16a;O ·gcasmFwdFn19369(SB)
C	m+0(FP),K
A	40(K),G;M	G,a4;C	K,J;C	f,E;R	a7;a3:C	32(G),K;A	68a,F;H$88,F,F;D	F,F;C	F,72a;A(K)(F),J;s$-61441,J,J;A	J,(K)(F);C	80a,F;A(K)(F),F;D	F,F;A(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn19065(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:Q$912,E;g	a6;C	32(K),I;C	72a,G;A(I)(G),F;AF$4096,F,F;A	F,(I)(G);a6:C	K,J;A	68a,E;a7:A	64a,I;A	I,80(J)
A E,r0+16(FP)
d(Z)

TEXT ·Fn19459(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),F;A	96(E),J;X	J,F,J;C	32(E),L;Q$65536,J;AS	a0;O Hp0(SB);R	ab;a0:X$32,F,F;A	F,80(E);V	I,a9
C	E,m+0(FP)
A	I,l0+8(FP)
D	I,F;A(L)(F),F;X$1,F,J;Q$2,J;AL	a3;Q$1,F;l	a2;Q$2,F;l	a1;Q$3,F;g	a7;H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
R	a7;a1:H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
R	a7;a2:H$4,I,F;D	F,F;A(L)(F),I;C$9134088,K;C$867,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C	32(E),F
A	l0+8(FP),J
H$8,J,J;D	J,J;A(F)(J),I;C$9134088,K;C$868,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8
A	l0+8(FP),I
R	a7;a3:Q$4,J;AL	a5;Q$4,F;l	a4;Q$5,F;g	a7;H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn20024(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
R	a7;a4:H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
R	a7;a5:Q$6,F;l	a6;Q$7,F;g	a7;H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn18643(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
R	a7;a6:H$4,I,K;D	K,K;A(L)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn19968(SB)
C	m+0(FP),E
A	40(E),K;M	K,a8
A	l0+8(FP),I
a7:C$9134088,K;C$889,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;V	J,aa;a8:
d(Z)
a9:C	E,F;aa:A	80(F),E;H$32,E,E;A	E,80(F)
d(Z)
ab:R	ab

TEXT ·Fn1968(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	I,F;D	K,J;A(G)(F),F;A	F,76a;A(G)(J),G;A	G,64a;C$1,I;C$28,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;A	E,84a;C	G,E;C$8,I;C$32,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;C	32(G),I;A	84a,K;D	K,K;A	E,(I)(K);C	G,E;C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a0;C	32(I),G;A	84a,F;H$16,F,J;D	J,J;C$34359738376,L;C	L,(G)(J);H$4,F,J;D	J,J;A	E,(G)(J);H$8,F,J;D	J,J;C	f,(G)(J);D	E,J;C$-1,L;C	L,(G)(J);H$8,E,J;D	J,J;C	L,(G)(J);H$16,E,J;D	J,J;C	L,(G)(J);H$24,E,J;D	J,J;C	L,(G)(J);A	76a,J;H$8,J,L;D	L,L;A(G)(L),L;V	L,a1;A	L,72a;D	J,J;A(G)(J),J;A	J,68a;C	J,E;R	a2;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:C	I,E;C$1,I;C$4,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;C	32(G),I;D	E,K;A	84a,G;A	G,(I)(K)
A E,r0+16(FP)
d(Z)
a2:H$8,J,P;D	P,P;c(G)(P),P;V	P,a4;A	J,80a;C	I,E;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn1942(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a0;A	64a,I;C	E,G;C	K,E;A	80a,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1943(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a0;V	E,a3;C	32(F),G;A	68a,E;C	F,I;A	84a,F;A	80a,J;A	72a,L;R	a4;a3:C	F,E;A	84a,I;A	80a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn1957(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0;C	32(E),G;A	68a,E
C	m+0(FP),I
A	84a,F;A	80a,J;A	72a,L;a4:H$32,J,J;H	L<<5,E,P;Q	J,P;AQ	a2;R	a1

TEXT ·Fn1969(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	I,F;D	K,J;A(G)(F),F;A	F,76a;A(G)(J),G;A	G,64a;C$1,I;C$28,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;A	E,84a;C	G,E;C$8,I;C$32,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;C	32(G),I;A	84a,K;D	K,K;A	E,(I)(K);C	G,E;C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a0;C	32(I),G;A	84a,F;H$16,F,J;D	J,J;C$34359738376,L;C	L,(G)(J);H$4,F,J;D	J,J;A	E,(G)(J);H$8,F,J;D	J,J;C	f,(G)(J);D	E,J;C$-1,L;C	L,(G)(J);H$8,E,J;D	J,J;C	L,(G)(J);H$16,E,J;D	J,J;C	L,(G)(J);H$24,E,J;D	J,J;C	L,(G)(J);A	76a,J;H$8,J,L;D	L,L;A(G)(L),L;V	L,a1;A	L,72a;D	J,J;A(G)(J),J;A	J,68a;C	J,E;R	a2;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:C	I,E;C$1,I;C$4,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;C	32(G),I;D	E,K;A	84a,G;A	G,(I)(K)
A E,r0+16(FP)
d(Z)
a2:H$8,J,P;D	P,P;c(G)(P),P;V	P,a4;A	J,80a;C	I,E;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn1942(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a0;A	64a,I;C	E,G;C	K,E;A	80a,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1943(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a0;M	E,a3;C	32(F),G;A	68a,E;C	F,I;A	84a,F;A	80a,J;A	72a,L;R	a4;a3:C	F,E;A	84a,I;A	80a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn1957(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0;C	32(E),G;A	68a,E
C	m+0(FP),I
A	84a,F;A	80a,J;A	72a,L;a4:H$32,J,J;H	L<<5,E,P;Q	J,P;AQ	a2;R	a1

TEXT ·Fn19802(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	I,a3;C	32(E),L;M	K,a0;C$-1,P;R	a1;a0:D	K,P;A(L)(P),P;a1:Q$0,P;AT	a2
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	f,G;R	a6;a2:C$1,E;R	a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)
a5:C	L,E
A	l0+8(FP),I
A	l1+12(FP),K
C	P,L;C	W,G;a6:M	K,a7;C	f,P;R	aa;a7:AI$31,G,a8;C	f,P;R	aa;a8:D	K,P;A(L)(P),P;Q	P,G;Ah	a9;C	f,P;R	aa;a9:H$4,K,P;D	P,P;A(L)(P),P;H	G<<2,P,P;D	P,P;A(L)(P),P;aa:A	G,100a;H$4,P,T;D	T,T;A(L)(T),T;H$1,T,W;R	ac;ab:H$1,W,W;ac:X$1,W,U;D	U,U;c(L)(U),U;X$44,U,Y;Q$14,Y;AW	ad;C$1,j;R	ae;ad:A	Y,Y;s$31,Y,Y;C$1,j;AR	Y,j,Y;C$16389,n;AM	n,Y;g	af;ae:M	U,ab;R	ah;af:D	W,U;c(L)(U),U;M	U,ag;C	T,W;ag:C	W,T;ah:D	T,W;c(L)(W),W;H$8,P,P;D	P,P;A(L)(P),F;Q$43,W;AA	EQ,L;CSETM	EQ,J;H	T,L,K;C$4097,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn19951(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,al;V	E,ak;C	32(L),P
A	l1+12(FP),E
M	E,ai;C$-1,T;R	aj;ai:D	E,T;A(P)(T),T;aj:A	100a,W;H$1,W,W;Q	W,T;AL	a5;C$1,E;R	a4;ak:C	f,E;R	a4;al:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn20028(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),J;A	80(E),L;X$16,L,P;A	P,80(E);D	K,P;C	P,96a;A(J)(P),T;X$4,L,W;D	W,W;C	W,88a;A	T,(J)(W);V	I,a0;D	I,T;A(J)(T),J;V	J,a0;C$1,K;R	a1;a0:C	f,K;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
A	G,l2+16(FP)
A	L,72a;A	K,76a;X$4,L,K;A	K,84a;C$24363748,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17080(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a4;M	E,a2;C	f,E;R	a9;a2:C	32(J),L;C	96a,P;A(L)(P),T;C	88a,W;A(L)(W),U;X	U,T,T
A	l2+16(FP),Y
H	Y,T,G;Q$0,G;AT	a8;A	E,80a;H$200,E,I;C	J,E;A	84a,K;C$24363864,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17080(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a4;M	E,a7;A	76a,E;V	E,a3;C	f,E;R	a9;a3:C	J,E;A	80a,I;C$24363748,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17094(SB)
C	m+0(FP),G
A	40(G),F;V	F,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:
A	l0+8(FP),E
M	E,a6;C	G,J;C	f,E;R	a9;a6:C	32(G),I;D	E,K;A	f,(I)(K);C	G,J;C	f,E;R	a9;a7:C	32(J),L;C	88a,I;A(L)(I),U;A	80a,E;C	96a,P;a8:A	U,(L)(P);a9:A	72a,I;A	I,80(J)
A E,r0+24(FP)
d(Z)

TEXT ·Fn20418(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),P;A	80(E),T;A	T,92a;X$16,T,F;A	F,80(E);H$664,I,W;D	W,W;C	f,(P)(W);H$672,I,W;D	W,W;C	f,(P)(W);H$688,I,W;D	W,W;C$-1,U;A	U,(P)(W);H$680,I,W;D	W,W;c(P)(W),U;s$252,U,U;k	U,(P)(W);X$8,T,W;D	W,W;C	f,(P)(W);D	F,W;C	f,(P)(W);D	I,W;C(P)(W),W;X$12,T,U;D	U,U;C	W,(P)(U);H$8,I,W;D	W,W;A(P)(W),W;X$4,T,U;D	U,U;A	W,(P)(U);H$80,I,W;D	W,W;C	W,96a;c(P)(W),P;H$128,I,U;AI$1,P,a0;C	U,I;C	f,K;C	f,G;C$16,J;C	f,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn20385(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a1;C	32(P),I;R	a3;a0:C	U,I;C	f,K;C	f,G;C$16,J;C	f,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn20387(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(P),I;a3:
A	l0+8(FP),K
H$292,K,G;D	G,G;A(I)(G),G;H$616,K,F;D	F,F;A	G,(I)(F);H$296,K,G;D	G,G;C(I)(G),G;H$620,K,K;D	K,K;C	G,(I)(K);C	96a,K;c(I)(K),G;AF$4,G,G;k	G,(I)(K);A	92a,I;A	I,80(P)
A E,r0+16(FP)
d(Z)

TEXT ·Fn20509(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),U;C$1073741824,Y;Q	Y,F;AZ	a0
C	E,m+0(FP)
A	I,l0+8(FP)
R	a3;a0:V	F,a1;H$80,I,Y;D	Y,Y;c(U)(Y),U;H$128,I,J;H$256,I,L;H$384,I,P;H$32,I,T;AH$1,U,$1,W;C	G,I;C$8,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;A W,48a;O ·gcasmFwdFn20505(SB);a1:C$1,E
A E,r0+24(FP)
d(Z)
a2:
A	l0+8(FP),I
C	AK,F;C	Y,K;C	n,G;a3:A	F,108a;A	K,116a;A	G,112a;H$80,I,Y;D	Y,Y;c(U)(Y),U;H$128,I,J;H$256,I,L;H$384,I,P;H$32,I,T;AH$1,U,$1,W;C	G,I;C$8,G;C$1073741824,F;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;A W,48a;O ·gcasmFwdFn20505(SB)
C	m+0(FP),E
C	32(E),U;A	116a,Y;C$1073741824,j;H	j,Y,Y;A	112a,n;H	j,n,n;A	108a,r;X	j,r,AK;Q	j,r;Ah	a2
A	l0+8(FP),I
C	AK,F;C	Y,K;C	n,G;R	a0

TEXT ·Fn20598(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$112,I,J;D	J,J;C	J,88a;A(F)(J),L;C$64,P;X	L,P,T;Q	T,G;AW	a3
C	E,m+0(FP)
A	I,l0+8(FP)
V	L,a1
A	K,l1+12(FP)
A	G,l2+16(FP)
A	L,80a;V	T,a0;H	L,I,F;H$48,F,I;C	T,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
C$64,P;a0:H$48,I,K;C	P,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn20599(SB)
C	m+0(FP),E
C	32(E),F;C	88a,J;A	f,(F)(J)
A	l1+12(FP),L
A	80a,P;X	P,L,L
A	l2+16(FP),T
H	P,T,P;H$64,L,K;X$64,P,G
A	l0+8(FP),I
C$64,P;a1:Q$65,G;AG	a2;C	f,L;R	a3;a2:A	K,76a;s$63,G,F;Q$0,F;t	NE,F,P,F;A	F,72a;X	F,G,G;A	G,68a;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn20599(SB)
C	m+0(FP),E
C	32(E),F;C	88a,J;A(F)(J),L;A	68a,P;A	76a,T;H	T,P,K
A	l0+8(FP),I
A	72a,G;a3:V	G,a4;A	G,84a;C	F,96a;H	L,I,F;H$48,F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	84a,G;C	96a,F;C	88a,J;a4:A(F)(J),I;H	G,I,I;A	I,(F)(J);C$1,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn2101(SB),$128-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,80a;X$16,J,G;A	G,80(E);X$4,J,L;D	L,L;C	L,112a;A	f,(F)(L);H$28,I,L;D	L,L;A(F)(L),I;D	G,L;X$4,J,J;A	J,(F)(L);C$8391991,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;AV$1,E;l	a1;C	32(F),G
A	l0+8(FP),J
H$16,J,J;D	J,J;A(G)(J),J;X$8,J,J;D	J,J;A(G)(J),J;H$32,J,L;D	L,L;C(G)(L),P;C	112a,T;A(G)(T),I;v$0,P;AL	a0
A	l1+12(FP),E
C$2,I;C	G,K;C	F,G;C	K,F;R	a5;a0:A	I,76a;A	J,84a;C	L,112a;H$8,J,P;D	P,P;H$16,J,T;D	T,T;C(G)(P),P;C	P,96a;C(G)(T),T;C	T,88a;C	f,E;R	a3;a1:A	80a,E;A	E,80(F)
d(Z)
a2:A	76a,I;C	96a,P;C	88a,T;C	J,E;C	F,G
C	m+0(FP),F
A	84a,J;a3:C	E,104a;D	J,J;A(G)(J),G;H	T,E,J;C$4294967295,L;H	P,L,L;s	L,J,J;H	J<<4,G,K;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn13691(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),F;M	E,a4;C	104a,J;H$1,J,J;C	112a,L;C(F)(L),P;v	J,P;AL	a2
A	l1+12(FP),E
C$2,I;R	a5;a4:
A	l1+12(FP),E
D	E,I;C	104a,K;C	K,(F)(I);C$4,I;a5:H$8,E,E;D	E,E;A	I,(F)(E);C	G,F;R	a1;a6:
d(Z)

TEXT ·Fn21023(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),L;A	80(E),P;A	P,92a;X$16,P,T;A	T,80(E);D	I,T;C	T,112a;A(L)(T),T;X$4,P,W;D	W,W;C	W,104a;A	T,(L)(W);X$4,P,I;C	f,G;C	f,F;C$1,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn20003(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a5;M	E,a0;C	f,E;R	a8;a0:C	32(L),K;D	E,G;A(K)(G),K;Q$1034,K;l	a1;C	E,I;C	L,E;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;M	G,a5;C	K,L;C	f,E;R	a8;a1:A	E,100a;C	L,E;C$1034,I;C E,8a;A I,16a;O ·gcasmFwdFn18392(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;Q$1034,E;l	a2;C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9133819,I;C$876,K;C$9170248,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$6,I;C$219,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	f,G;R	a4;a2:C	K,E;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18580(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;M	E,a3;C	K,E;C	f,G;R	a4;a3:C	32(K),G;H$80,E,F;D	F,F;A(G)(F),J;H$1,J,L;A	L,(G)(F);Q$0,J;t	GT,E,f,G;C	K,E;a4:A	G,96a;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:A	96a,E;M	E,a7;C	K,L;C	f,E;R	a8;a7:C	32(K),I;C	104a,G;A(I)(G),G;C	112a,F;A	G,(I)(F);C	K,L;a8:A	92a,I;A	I,80(L)
A E,r0+24(FP)
d(Z)

TEXT ·Fn21024(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),L;A	80(E),P;A	P,92a;X$16,P,T;A	T,80(E);D	I,T;C	T,112a;A(L)(T),T;X$4,P,W;D	W,W;C	W,104a;A	T,(L)(W);X$4,P,I;C	f,G;C	f,F;C$1,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn20003(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a5;M	E,a0;C	f,E;R	a8;a0:C	32(L),K;D	E,G;A(K)(G),K;Q$1035,K;l	a1;C	E,I;C	L,E;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;M	G,a5;C	K,L;C	f,E;R	a8;a1:A	E,100a;C	L,E;C$1035,I;C E,8a;A I,16a;O ·gcasmFwdFn18392(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;Q$1035,E;l	a2;C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9133819,I;C$876,K;C$9170248,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$6,I;C$219,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	f,G;R	a4;a2:C	K,E;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18580(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;M	E,a3;C	K,E;C	f,G;R	a4;a3:C	32(K),G;H$80,E,F;D	F,F;A(G)(F),J;H$1,J,L;A	L,(G)(F);Q$0,J;t	GT,E,f,G;C	K,E;a4:A	G,96a;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:A	96a,E;M	E,a7;C	K,L;C	f,E;R	a8;a7:C	32(K),I;C	104a,G;A(I)(G),G;C	112a,F;A	G,(I)(F);C	K,L;a8:A	92a,I;A	I,80(L)
A E,r0+24(FP)
d(Z)

TEXT ·Fn21026(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),L;A	80(E),P;A	P,92a;X$16,P,T;A	T,80(E);D	I,T;C	T,112a;A(L)(T),T;X$4,P,W;D	W,W;C	W,104a;A	T,(L)(W);X$4,P,I;C	f,G;C	f,F;C$1,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn20003(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a5;M	E,a0;C	f,E;R	a8;a0:C	32(L),K;D	E,G;A(K)(G),K;Q$1088,K;l	a1;C	E,I;C	L,E;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;M	G,a5;C	K,L;C	f,E;R	a8;a1:A	E,100a;C	L,E;C$1088,I;C E,8a;A I,16a;O ·gcasmFwdFn18392(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;Q$1088,E;l	a2;C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9133819,I;C$876,K;C$9170248,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$6,I;C$219,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	f,G;R	a4;a2:C	K,E;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18580(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;M	E,a3;C	K,E;C	f,G;R	a4;a3:C	32(K),G;H$80,E,F;D	F,F;A(G)(F),J;H$1,J,L;A	L,(G)(F);Q$0,J;t	GT,E,f,G;C	K,E;a4:A	G,96a;A	100a,I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:A	96a,E;M	E,a7;C	K,L;C	f,E;R	a8;a7:C	32(K),I;C	104a,G;A(I)(G),G;C	112a,F;A	G,(I)(F);C	K,L;a8:A	92a,I;A	I,80(L)
A E,r0+24(FP)
d(Z)

TEXT ·Fn2127(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,84a;X$16,J,G;A	G,80(E);X$4,J,L;D	L,L;C	L,96a;A	f,(F)(L);H$28,I,L;D	L,L;A(F)(L),I;D	G,L;X$4,J,J;A	J,(F)(L);C$8391991,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;AV$1,E;l	aa;C	32(F),J
A	l0+8(FP),L
H$16,L,L;D	L,L;A(J)(L),L;X$8,L,L;D	L,L;A(J)(L),L;C	96a,P;A(J)(P),P;V	P,a3;A	P,92a;H$8,P,T;D	T,T;c(J)(T),T;Q$7,T;l	a4;Q$8,T;l	a0;C	f,E;R	a2;a0:D	P,T;A(J)(T),T;H$16,T,T;D	T,T;A(J)(T),I;C	·_consts+520(SB),T;A(J)(T),K;Q	I,K;g	a1;C$1,E;R	a2;a1:A	L,80a;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn13700(SB);A 24a,E
C	m+0(FP),G
C	32(G),J;C	G,F;A	80a,L;A	92a,P;a2:M	E,a4;a3:C	·_consts+512(SB),L;A(J)(L),I;C	F,E;C$8522245,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn1920(SB)
C	m+0(FP),E
A	40(E),F;M	F,a7;C	32(E),K;C	f,I;R	a5;a4:D	L,K;A(J)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn1939(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;A	E,76a;C	K,E;C$1,I;C$4,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;A	E,88a;C	32(G),F;D	E,J;A	76a,L;A	L,(F)(J);C	E,I;A	92a,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn1963(SB)
C	m+0(FP),E
A	40(E),G;M	G,a7;C	32(E),K;A	88a,I;a5:M	I,a6
A	l1+12(FP),G
C	K,I;C	E,K;C$1,E;R	a9;a6:C E,8a;A I,16a;O ·gcasmFwdFn2014(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a8;a7:
d(Z)
a8:C	32(K),I
A	l1+12(FP),G
D	G,F;A	E,(I)(F);C$776,E;a9:H$8,G,G;D	G,G;A	E,(I)(G);R	ab;aa:C	F,K;ab:A	84a,E;A	E,80(K)
d(Z)

TEXT ·Fn21499(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;C$12,I;C$9129375,K;C$163,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;V	E,a6;A	E,76a;C	32(F),I
A	l0+8(FP),K
D	K,G;C(I)(G),G;D	E,J;C	G,(I)(J);H$8,K,K;D	K,K;A(I)(K),K;H$8,E,G;D	G,G;A	K,(I)(G);H$4,E,K;D	K,K;A(I)(K),J;V	J,a0;H$80,J,J;D	J,J;A(I)(J),L;H$1,L,P;A	P,(I)(J);Q$0,L;AT	a3;a0:A(I)(G),G;V	G,a2;H$80,G,G;D	G,G;A(I)(G),J;H$1,J,L;A	L,(I)(G);Q$0,J;AL	a1;C	K,80a;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9129375,I;C$175,K;C$8425268,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$57,I;C$786691,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	32(E),K;C	80a,G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18343(SB)
C	m+0(FP),E
A	40(E),K;M	K,a5;C$177,I;R	a4;a1:
A E,r0+16(FP)
d(Z)
a2:
A E,r0+16(FP)
d(Z)
a3:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9129375,I;C$169,K;C$8425268,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$57,I;C$786691,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C$170,I;a4:C$9129375,K;C	I,G;A	76a,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),F;V	F,a6;a5:C	f,E
A E,r0+16(FP)
d(Z)
a6:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn21648(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
k(E),AU;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn21649(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;V	E,a5;C	32(G),W
A	l0+8(FP),U
H$16,U,Y;D	Y,Y;A(W)(Y),K;V	K,a2;H$4,U,Y;D	Y,Y;A(W)(Y),Y;M	Y,a1;H$8,U,Y;D	Y,Y;A(W)(Y),I;M	I,a0;C	G,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a3;C$9130650,I;C$591,K;C$8877702,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a3;C$57,I;C$129,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a3;C	f,E
A E,r0+24(FP)
d(Z)
a0:H$20,U,Y;D	Y,Y;A(W)(Y),Y;H$24,U,j;D	j,j;A(W)(j),F;H$28,U,U;D	U,U;A(W)(U),J;C	G,E;C	Y,G;C$1,L
A	l1+12(FP),P
A	l2+16(FP),T
C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;O ·gcasmFwdFn21643(SB);A 48a,E
C	m+0(FP),W
A	40(W),W;M	W,a3;R	a6;a1:C	G,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a3;C$9130650,I;C$584,K;C$8877702,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a3;C$57,I;C$136,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a3;C	f,E
A E,r0+24(FP)
d(Z)
a2:C	G,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a3;C$9130650,I;C$579,K;C$8877702,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a3;C$57,I;C$132,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;V	J,a4;a3:C	f,E
A E,r0+24(FP)
d(Z)
a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	f,E;a6:
A E,r0+24(FP)
d(Z)

TEXT ·Fn2181(SB),$128-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),P;H$28,I,T;D	T,T;A(P)(T),T;V	T,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;M	I,a1
d(Z)
a0:
A	K,l1+12(FP)
H$16,I,T;D	T,T;A(P)(T),K;A	K,104a;A	80(E),T;A	T,100a;X$16,T,L;A	L,116a;A	L,80(E);C	·_consts+528(SB),T;A(P)(T),I;C$8418371,G;C$3,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn11640(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a1;A	E,112a;C	32(P),T;C	·_consts+528(SB),W;A(T)(W),I;C	P,E;A	104a,K;C$8884994,G;C$5,F;C	f,J;A	116a,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn11640(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a1;A	E,108a;C	P,E;C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a1;C	32(I),J
A	l1+12(FP),L
H$8,L,P;D	P,P;C$775,T;A	T,(J)(P);D	L,P;A	E,(J)(P);C	I,E;C	L,I;C$8418371,K;C$3,G;A	112a,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11557(SB)
C	m+0(FP),E
A	40(E),J;M	J,a1
A	l1+12(FP),I
C$8884994,K;C$5,G;A	108a,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11557(SB)
C	m+0(FP),J
A	40(J),L;V	L,a2;a1:
d(Z)
a2:C	32(J),E;A	112a,I;H$9,I,K;D	K,K;c(E)(K),K;V	K,a3;D	I,I;A(E)(I),I;D	I,I;A(E)(I),K;H$1,K,K;A	K,(E)(I);a3:A	108a,I;H$9,I,K;D	K,K;c(E)(K),K;V	K,a4;D	I,I;A(E)(I),I;D	I,I;A(E)(I),K;H$1,K,K;A	K,(E)(I);a4:A	100a,E;A	E,80(J)
d(Z)

TEXT ·Fn21914(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;M	I,a0;C	f,F;R	a1;a0:C	32(E),F;H$4,I,J;D	J,J;A(F)(J),F;a1:
C	E,m+0(FP)
C	F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn20906(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a3;M	E,a2;C	f,E;R	ag;a2:A	E,100a;C	F,E
A	l0+8(FP),I
C$8915922,K;C$8773743,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn22821(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a3;A	E,72a;C	F,E
A	l0+8(FP),I
C$9072221,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22822(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;C	32(G),F;A	100a,J;H$52,J,J;D	J,J;C	J,112a;A(F)(J),L;s$-9,L,L;Q$0,E;C$8,P;t	NE,P,f,P;AF	P,L,L;A	L,(F)(J);C	G,E
A	l0+8(FP),I
C$9072183,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22822(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a4;a3:C	f,E
A E,r0+24(FP)
d(Z)
a4:C	32(G),K;C	112a,F;A(K)(F),J;s$-5,J,J;Q$0,E;C$4,L;t	NE,L,f,L;AF	L,J,J;A	J,(K)(F);A	72a,E;C$8773743,I;R	a6;a5:A	96a,F;H$1,F,E;A	88a,F;H$1,F,I;C	G,K
C	m+0(FP),G
a6:A	E,96a;A	I,88a;D	E,F;C	F,104a;k(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,84a
C	m+0(FP),E
C	32(E),K;A	88a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	84a,F;Q	F,E;g	a7;C	104a,J;c(G)(J),J;M	J,a5;C	F,E;R	a8;a7:C	E,I;C	F,E;C	I,F;a8:Q	F,E;g	a9;C	112a,I;A(G)(I),K;AF$1,K,K;A	K,(G)(I);R	af;a9:A	72a,E;C$9023392,I;R	ab;aa:A	92a,F;H$1,F,E;A	80a,F;H$1,F,I;ab:A	E,92a;A	I,80a;D	E,F;C	F,104a;k(G)(F),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,76a
C	m+0(FP),E
C	32(E),K;A	80a,G;D	G,G;k(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	76a,F;Q	F,E;g	ac;C	104a,J;c(G)(J),J;M	J,aa;C	F,E;R	ad;ac:C	E,I;C	F,E;C	I,F;ad:C	112a,I;A(G)(I),K;Q	F,E;g	ae;AF$2,K,K;A	K,(G)(I);R	af;ae:s$-4,K,K;A	K,(G)(I);af:A	100a,E;ag:
A E,r0+24(FP)
d(Z)

TEXT ·Fn22005(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ag;a0:X$32,J,J;A	J,80(E);AM$3,K;g	a1;C	f,I;R	ad;a1:M	I,a2;C	f,I;R	ad;a2:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
C E,8a;O ·gcasmFwdFn18877(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,ab;M	E,a3;C	I,E;C	f,I;R	ad;a3:C	32(I),L
A	l0+8(FP),P
H$128,P,T;D	T,T;A(L)(T),W;M	W,a4;C	f,K;R	aa;a4:A	E,104a
A	l1+12(FP),K
AI$0,K,a6;H$140,P,W;D	W,W;A(L)(W),W;Q$0,W;t	NE,P,f,F;V	F,a6;C	T,112a;H$144,P,P;D	P,P;A(L)(P),P;H$12,P,P;D	P,P;A(L)(P),L;AR$2,L,J;C	f,K;C$8438167,G;C	E,L;C	I,E;C	L,I;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn18890(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,ab;Q$1,E;l	a5;A	104a,E;C	L,I;C	f,K;R	aa;a5:C	32(L),P;A	104a,E;C	L,I
A	l1+12(FP),K
C	112a,T;C	P,L
A	l0+8(FP),P
a6:AI$1,K,a8;A(L)(T),F;H$144,P,P;D	P,P;A(L)(P),P;H$12,P,P;D	P,P;A(L)(P),L;H	L,L,J;C	f,K;C$9137268,G;C	E,L;C	I,E;C	L,I;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn18890(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,ab;M	E,a7;A	104a,E;C	L,I;C	f,K;R	aa;a7:A	104a,E;C	L,I;a8:C	E,K;C	I,E;C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn18887(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ab;M	E,a9;A	104a,E;C	K,I;C	f,K;R	aa;a9:w	56(K),(G,F)
A	l2+16(FP),J
v	F,J;AG	af;H	J<<4,G,G;w(G),(G,q);C	Ty4(SB),I;v	I,G;g	ae;A	E,96a;C(q),G;C	E,I;C	K,E
A	l3+20(FP),K
O(G)
C	m+0(FP),G
A	40(G),F;M	F,ab;A	E,108a;C	G,E;A	96a,I;C E,8a;A I,16a;O ·gcasmFwdFn18936(SB)
C	m+0(FP),E
A	40(E),K;M	K,ab;A	104a,E
C	m+0(FP),I
A	108a,K;aa:A	K,100a;C	E,K;C	I,E;C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn18878(SB)
C	m+0(FP),K
A	40(K),G;V	G,ac;ab:C	f,E
A E,r0+24(FP)
d(Z)
ac:C	K,E;A	100a,I;ad:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+24(FP)
d(Z)
ae:C	G,E;C	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn22134(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$24,I,J;D	J,J;A(F)(J),L;M	L,a5;H$4,I,J;D	J,J;A(F)(J),J;M	J,a0;C	f,J;R	a1;a0:D	J,J;A(F)(J),J;a1:C	·_consts+1584(SB),L;A(F)(L),L;M	L,a2;C	·_consts+1592(SB),L;A(F)(L),F;V	F,a4;R	a3;a2:C	L,F;a3:w	56(E),(L,P);A	F,F;v	P,F;AG	ah;H	F<<4,L,F;w(F),(F,q);C	Ty2(SB),I;v	I,F;g	ag;C(q),F;C	J,I;O(F)
C	m+0(FP),F
A	40(F),F;M	F,a8;a4:
d(Z)
a5:H$52,I,P;D	P,P;A(F)(P),T;V	T,a9
A	I,l0+8(FP)
C	J,80a;H$32,I,W;D	W,W;A(F)(W),F;V	F,a7;w	56(E),(T,W);v	W,F;AG	af;H	F<<4,T,F;w(F),(F,q);C	Ty9(SB),T;v	T,F;g	ae
A	K,l1+12(FP)
A	G,l2+16(FP)
C	P,72a;C(q),K;C	L,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a8;V	E,a6;C	32(K),F;C	72a,J;A(F)(J),T;C	80a,J;A(F)(J),L;C	K,E
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
R	a7;a6:C	K,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a8;C$9130260,I;C$70,K;C$8485764,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C$57,I;C$182,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a8
d(Z)
a7:w	56(E),(F,P);A	T,T;v	P,T;AG	ad;H	T<<4,F,F;w(F),(F,q);C	Ty2(SB),P;v	P,F;g	ac;C(q),F;C	L,I;O(F)
C	m+0(FP),E
A	40(E),F;M	F,a8;C	32(E),G;C	80a,F;A(G)(F),I;V	I,a9
A	l0+8(FP),F
H$36,F,F;D	F,F;A(G)(F),G;V	G,a9;w	56(E),(F,J);v	J,G;AG	ab;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	aa;C(q),K;O(K)
C	m+0(FP),K
A	40(K),K;V	K,a9;a8:
d(Z)
a9:
d(Z)
aa:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	F,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	F,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:C	F,E;C	Ty1(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);Aa$0

TEXT ·Fn22205(SB),$96-44
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
C	32(E),J;H$4,I,T;D	T,T;A(J)(T),J;Q$1,J;l	a0;C	T,80a;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9132964,I;C$103,K;C$8892912,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),J;C	80a,L;A(J)(L),J;Q$2,J;C$192,J;C$193,L;t	EQ,J,L,K;C$57,I;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a5;C	f,E
A E,r0+40(FP)
d(Z)
a0:
A	K,l1+12(FP)
A	L,l5+28(FP)
A	P,l6+32(FP)
C	F,I;C$1,K;C	G,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn19292(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a5;M	E,a1;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;C$9132964,I;C$109,K;C$8892912,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C$57,I;C$524324,K;C	f,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),J;M	J,a5;C	f,E
A E,r0+40(FP)
d(Z)
a1:A	E,76a;C	E,I;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn22225(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;A	E,72a;V	E,a3;C	K,E;A	76a,I
A	l5+28(FP),K
A	l6+32(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn19301(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;V	E,a4;C	32(F),J;A	76a,I;D	I,L;H$4,I,P;D	P,P;A(J)(L),K;A(J)(P),G;M	G,a2;C	F,K;R	a3;a2:C	F,E
A	l1+12(FP),I
C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),K
a3:C	K,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn19293(SB)
C	m+0(FP),K
A	40(K),K;M	K,a5;A	72a,I;Q$0,I;AA	NE,E
A E,r0+40(FP)
d(Z)
a4:C	F,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn19293(SB)
C	m+0(FP),K
A	40(K),K;V	K,a6;a5:C	f,E
A E,r0+40(FP)
d(Z)
a6:C	f,E
A E,r0+40(FP)
d(Z)

TEXT ·Fn22380(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;X$16,G,F;C	32(E),J;A	F,80(E);V	I,a0
C	E,m+0(FP)
A	G,76a;X$8,G,L;D	L,L;C	f,(J)(L);V	K,a2;D	K,P;A(J)(P),J;V	J,a2
A	I,l0+8(FP)
A	F,92a;C	L,96a;C	f,P;R	a5;a0:C	f,I;a1:A	G,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a2:X$8,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22376(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;C	E,I;C	G,E;A	76a,G;R	a1;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:C	J,K;C	E,P;C	G,E;C	L,J;a5:A	J,84a;A	K,88a;A	P,80a;C$8847667,I;C	J,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);A 24a,E;V	E,a6;A	80a,E;R	a7;a6:A	80a,E;M	E,a8;A	88a,E;a7:
C	m+0(FP),G
C	32(G),F;A	88a,J;H$20,J,J;D	J,L;A(F)(L),L;M	L,a4;C	96a,J;A	E,(F)(J);C	G,E
A	l0+8(FP),I
A	76a,G;R	a2;a8:
C	m+0(FP),E
C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),I;M	I,a3;C$9111368,I;C$148,K;C$8672193,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),F;M	F,a3;C	32(E),J;A	92a,F;D	F,L;A	84a,P;A	P,(J)(L);C$57,I;C$252,K;C$9040380,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),J
A	40(J),L;M	L,a3;C	J,E;A	76a,G;C	f,I;R	a1

TEXT ·Fn2243(SB),$64-12
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;V	I,a0
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),K;H$12,I,G;D	G,G;A(K)(G),G;Q	G,I;g	a8;R	a1;a0:
d(Z)
a1:H$8,I,G;D	G,G;A(K)(G),G;V	G,a6;D	G,F;A(K)(F),F;C$10438120,J;Q	J,F;l	a5;A	G,44a;M	F,a3;H$12,G,F;D	F,F;A(K)(F),F;V	F,a2;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),K
A	l0+8(FP),I
A	44a,G;a2:H$16,G,F;D	F,F;A(K)(F),K;V	K,a5;R	a4;a3:C	F,K;a4:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;A	44a,G;a5:C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7
A	l0+8(FP),I
a6:C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;V	K,a0;a7:
d(Z)
a8:H$12,G,F;D	F,F;A(K)(F),F;A	F,40a;H$8,G,J;D	J,J;A(K)(J),J;V	J,ad;A	G,52a;D	J,L;A(K)(L),L;C$10438120,P;Q	P,L;l	ac;A	J,48a;M	L,aa;H$12,J,L;D	L,L;A(K)(L),L;V	L,a9;C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),K
A	l0+8(FP),I
A	52a,G;A	40a,F;A	48a,J;a9:H$16,J,L;D	L,L;A(K)(L),K;V	K,ac;R	ab;aa:C	L,K;ab:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;A	48a,J;ac:C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;A	52a,G;ad:C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),K
A	l0+8(FP),I
A	40a,G;Q	G,I;g	a8;R	a1

TEXT ·Fn23018(SB),$80-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;M	I,a0;C$24564760,F;R	a3;a0:H$120,I,F;D	F,F;A(G)(F),F;V	F,a1;H$144,I,J;D	J,J;u(G)(J),J;Q	J,K;AZ	a2;a1:D	I,F;A(G)(F),I;H$64,I,F;D	F,F;C$25,K;A	K,(G)(F);C E,8a;S(I,K),16a;O ·gcasmFwdFn22921(SB)
C	m+0(FP),E
A	40(E),G;M	G,a9;C	32(E),G
A	l0+8(FP),I
C$24564760,F;R	a3;a2:AR$3,K,J;H	J<<2,J,J;H	J,F,F;a3:H$16,F,J;D	J,J;u(G)(J),J;AI$3,J,a4;D	F,F;AJ(G)(F),F1;R	a7;a4:C$36,L;AM	J,L;l	a5;D	F,F;C(G)(F),F;SCVTFD	F,F1;R	a7;a5:C$18,L;AM	J,L;g	a6;AJ	f,F1;R	a7;a6:C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn22865(SB);AJ 24a,F0
C	m+0(FP),E
A	40(E),K;M	K,a9;C	32(E),G
A	l0+8(FP),I
AJ	F0,F1;a7:V	I,ac;AJ	F1,56a;D	I,F;H$36,I,J;D	J,J;C	J,64a;A(G)(F),I;A(G)(J),K;M	K,a8;H$87,I,F;D	F,F;c(G)(F),F;M	F,a8;C	f,E;R	ab;a8:C E,8a;S(I,K),16a;O ·gcasmFwdFn22912(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,aa;a9:AJ	f,F0
AJ F0,r0+16(FP)
d(Z)
aa:C	32(G),G;C	64a,J;AJ	56a,F1;ab:A	E,(G)(J);ac:AJ	F1,F0
AJ F0,r0+16(FP)
d(Z)

TEXT ·Fn23222(SB),$96-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;A	80(E),L;X$48,L,P;A	P,80(E);D	F,T;A(J)(T),W;M	W,a5;H$80,I,W;D	W,W;A(J)(W),J;w	56(E),(W,U);v	U,J;AG	a7;H	J<<4,W,J;w(J),(J,q);C	Ty2(SB),W;v	W,J;g	a6
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	L,72a;A	P,76a;C	T,80a;C(q),F;X$24,L,J;C	G,K;C	J,G;O(F)
C	m+0(FP),E
A	40(E),F;M	F,a3;C	32(E),L;A	72a,P;X$8,P,T;D	T,T;u(L)(T),T;X$12,P,W;D	W,W;A(L)(W),W;Q	W,T;AZ	a0;C	P,L;R	a5;a0:
A	l1+12(FP),W
H$60,W,W;D	W,W;A(L)(W),W
A	l2+16(FP),U
Q	W,U;AG	a1;H	U,T,T;Q	T,W;AZ	a2;a1:
A	l0+8(FP),T
H$52,T,W;D	W,W;A(L)(W),I;X$6,P,P;D	P,P;u(L)(P),P;H	U,P,P;X$4,P,P;D	P,P;A(L)(P),P;H$4,T,T;D	T,T;A(L)(T),F;AE$16,P,L;y	P,L,L;C$4278255360,T;s	T,L,L;AE$8,P,P;y	L>>8,P,K;C$3,G
A	l3+20(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn23220(SB)
C	m+0(FP),L
A	40(L),P;M	P,a3;C	L,E;A	72a,L;R	a5;a2:X$40,P,F;D	F,F;C$9116851,J;A	J,(L)(F);X$44,P,F;D	F,F;C$74816,J;A	J,(L)(F);A	76a,G;D	G,F;C$8713303,J;A	J,(L)(F);C$11,I;C$9158234,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn22847(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:
d(Z)
a4:C	32(F),E;C	80a,I;C$11,K;A	K,(E)(I);C	F,E;A	72a,L;a5:A	L,80(E)
d(Z)
a6:C	J,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Aa$0

TEXT ·Fn23328(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;D	G,J;A(F)(J),L;M	L,a7
C	E,m+0(FP)
A	K,l1+12(FP)
C	F,96a;C	J,88a;H$56,K,L;D	L,L;H$4,K,P;D	P,P;H$52,I,T;D	T,T;A(F)(T),T;A	T,76a;H$40,T,W;D	W,W;A(F)(W),W;H$56,I,U;D	U,U;A(F)(U),U;H$9,I,Y;D	Y,Y;c(F)(Y),Y;H	Y,U,Y;H$5,Y,j;D	j,j;c(F)(j),j;H$6,Y,n;D	n,n;c(F)(n),n;AF	j<<8,n,j;A(F)(L),L;A(F)(P),P;X	j,W,G;V	G,a0
A	I,l0+8(FP)
A	L,80a;A	P,72a;A	Y,84a;H	L,j,I;H	U,j,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	l1+12(FP),K
C	96a,F;C	88a,J;A	80a,L;A	72a,P;A	76a,T;A	84a,Y;a0:H$18,I,W;D	W,W;u(F)(W),W;H$24,I,U;D	U,U;u(F)(U),U;H	U<<1,W,G;V	G,a1;Q$1,P;C$100,F;t	EQ,F,f,F;H	L,F,I;C	Y,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l1+12(FP),K
C	96a,F;a1:D	K,G;k	f,(F)(G);C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn23221(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;V	E,a2;C	32(K),I;R	a6;a2:C	K,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn23301(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G;V	E,a3;C	G,I;R	a6;a3:A	76a,F;H$17,F,F;D	F,F;c(G)(F),G;V	G,a7;C	K,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn23219(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:
d(Z)
a5:C	32(K),I;a6:C	88a,K;A	E,(I)(K);a7:
d(Z)

TEXT ·Fn23441(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;M	K,a0;C	f,E;R	a5;a0:C	32(E),G;D	K,F;A(G)(F),F;M	F,a1;C	f,E;R	a5;a1:
C	E,m+0(FP)
A	F,68a;H$4,K,F;D	F,F;A(G)(F),G;A	G,72a;D	G,G;H$1,G,K;C E,8a;A I,16a;C K,24a;O ·gcasmFwdFn22872(SB);A 32a,E
C	m+0(FP),G
C	32(G),F;A	40(G),J;M	J,a4;V	E,a3;A	72a,I;V	I,a2;A	E,76a;C	F,80a;A	68a,K;C	E,F;C	G,E;C	I,J;C	F,I;C	J,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	76a,E;A	72a,I;C	80a,F;a2:H	I,E,I;D	I,I;k	f,(F)(I);D	E,I;c(F)(I),I;C	·_consts+1600(SB),K;H	I,K,K;D	K,K;k(F)(K),K;AI$31,K,a5;Q$91,I;C$93,K;t	EQ,K,I,I;C	E,K;C$1,G;R	a7;a3:C	f,E;R	a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:
A E,r0+16(FP)
d(Z)
a6:D	E,L;k	I,(F)(L);H$1,G,G;H$1,E,E;C	J,I;a7:H	G,K,J;D	J,L;c(F)(L),L;Q	L,I;g	a8;H$1,J,J;D	J,J;c(F)(J),J;Q	J,I;g	a9;H$1,G,G;C	I,J;R	a6;a8:C	I,J;C	L,I;R	a6;a9:D	E,I;k	f,(F)(I);C	K,E;R	a5

TEXT ·Fn23509(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$4,K,J;D	J,J;A(F)(J),L;H	L,L,P;A	P,(F)(J);AR$5,L,J;H$356,I,L;D	L,L;A(F)(L),L;AF$8,J,J;Q	L,K;AG	a1;H$348,I,L;D	L,L;A(F)(L),L;Q	L,K;AZ	a0;Q$129,J;AG	a1;R	a2;a0:H$352,I,L;D	L,L;A(F)(L),L;Q	L,K;AZ	a1;H$310,I,L;D	L,L;u(F)(L),L;Q	J,L;AG	a2;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
D	J,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn22873(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a4;V	E,a3;C	32(F),F
A	l2+16(FP),G
C	E,K;a2:D	K,I;A(F)(I),J;H$1,J,L;A	L,(F)(I);H	J<<4,K,I;H$20,I,J;D	J,J;A	f,(F)(J);H$12,I,J;D	J,J;C	f,(F)(J);H$8,I,I;D	I,I;A	G,(F)(I);C	K,E
A E,r0+24(FP)
d(Z)
a3:C	F,E
A	l0+8(FP),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn23061(SB)
C	m+0(FP),E
A	40(E),G;M	G,a4
A	l2+16(FP),I
V	I,a5;C	I,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn22853(SB)
C	m+0(FP),G
A	40(G),G;V	G,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn23654(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),K;A	96(E),G;X	G,K,G;Q$65536,G;Ah	ag;C	32(E),G;X$32,K,F;A	F,80(E);D	I,F;c(G)(F),F;X$43,F,J;s$255,J,J;Q$1,J;AQ	af;H$16,I,J;D	J,J;A	96(E),L;X	L,K,L;X$32,L,L;A(G)(J),J;Q$65536,L;Ah	ae
C	E,m+0(FP)
A	I,l0+8(FP)
A	F,72a;X$64,K,K;A	K,80(E);D	J,K;c(G)(K),K;X$43,K,L;s$255,L,L;Q$1,L;AQ	a5;A	J,84a;A	K,68a;H$16,J,K;D	K,K;A(G)(K),I;C E,8a;A I,16a;O ·Fn23654(SB);A 24a,E;A	E,64a
C	m+0(FP),E
C	32(E),K;A	84a,G;H$12,G,G;D	G,G;A(K)(G),I;C E,8a;A I,16a;O ·Fn23654(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;H$4,E,F;D	F,F;A(G)(F),F;C$268435457,J;s	J,F,L;C$268435456,P;Q	P,L;l	a2;A	64a,L;H$4,L,T;D	T,T;A(G)(T),T;C$536870913,W;s	W,T,U;C$536870912,Y;Q	Y,U;l	a3;s	W,F,F;s	J,T,J;Q	Y,F;AA	NE,F;Q	P,J;AA	NE,J;AM	F,J;l	a0;C	K,E
A	l0+8(FP),I
A	72a,F;A	84a,J;R	a5;a0:A	68a,F;Q$44,F;l	a1;C	L,E;a1:
A	l0+8(FP),I
A	72a,F;C	E,J;C	K,E;R	a5;a2:A	64a,L;a3:A	68a,F;Q$44,F;l	a4;C	E,L;a4:C	K,E
A	l0+8(FP),I
A	72a,F;C	L,J;a5:A	80(E),K;H$32,K,L;A	L,80(E);H$12,I,L;D	L,L;A	96(E),P;X	P,K,P;H$32,P,P;A(G)(L),L;Q$65536,P;AS	a6;O Hp0(SB);R	aj;a6:A	K,80(E);D	L,K;c(G)(K),K;X$43,K,P;s$255,P,P;Q$1,P;AQ	ac;A	L,80a;A	K,60a;A	J,76a;H$16,L,K;D	K,K;A(G)(K),I;C E,8a;A I,16a;O ·Fn23654(SB);A 24a,E;A	E,56a
C	m+0(FP),E
C	32(E),K;A	80a,G;H$12,G,G;D	G,G;A(K)(G),I;C E,8a;A I,16a;O ·Fn23654(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;H$4,E,F;D	F,F;A(G)(F),F;C$268435457,J;s	J,F,L;C$268435456,P;Q	P,L;l	a9;A	56a,I;H$4,I,L;D	L,L;A(G)(L),L;C$536870913,T;s	T,L,W;C$536870912,U;Q	U,W;l	aa;s	T,F,F;s	J,L,J;Q	U,F;AA	NE,F;Q	P,J;AA	NE,J;AM	F,J;l	a7;C	K,E
A	l0+8(FP),I
A	72a,F;A	76a,J;A	80a,L;R	ac;a7:A	60a,F;Q$44,F;l	a8;C	I,E;a8:
A	l0+8(FP),I
A	72a,F;A	76a,J;C	E,L;C	K,E;R	ac;a9:A	56a,I;aa:A	60a,F;Q$44,F;l	ab;C	E,I;ab:C	K,E;A	72a,F;A	76a,J;C	I,L
A	l0+8(FP),I
ac:A	80(E),K;H$32,K,K;A	K,80(E);H$4,L,K;D	K,K;A(G)(K),K;C$268435457,P;s	P,K,T;C$268435456,W;Q	W,T;l	ad;H$4,J,T;D	T,T;A(G)(T),G;C$536870913,T;s	T,G,U;C$536870912,Y;Q	Y,U;l	ad;s	T,K,K;s	P,G,G;Q	Y,K;AA	NE,K;Q	W,G;AA	NE,G;AM	K,G;g	af;Q$44,F;t	EQ,L,J,I;R	af;ad:Q$44,F;t	EQ,J,L,I;R	af;ae:O Hp0(SB);R	ai;af:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+16(FP)
d(Z)
ag:O Hp0(SB);ah:Aa$0;R	ah;ai:R	ai;aj:R	aj

TEXT ·Fn23673(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;M	K,a0;C	f,E;R	a3;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	32(E),G;D	K,F;C	F,104a;A(G)(F),G;AR$2,G,G;H$4,G,G;D	G,K;C E,8a;A I,16a;C K,24a;O ·gcasmFwdFn22872(SB);A 32a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;V	E,a1;C	32(G),K;C	104a,F;A(K)(F),J;D	E,L;A	J,(K)(L);Q$0,J;AT	a3;A	E,100a
A	l1+12(FP),J
C$4,I;C	f,L;R	a5;a1:C	f,E;R	a3;a2:C	f,E
A E,r0+16(FP)
d(Z)
a3:
A E,r0+16(FP)
d(Z)
a4:H$4,I,I;a5:H	I,J,P;D	P,P;A(K)(P),P;M	P,a6;C	f,P;R	ab;a6:A	I,96a;A	P,88a;A	L,80a;C	G,E;C	P,I;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a;H$1,E,K;A	K,84a;D	K,I
A	l0+8(FP),G
V	G,a7
C	m+0(FP),E
C	I,K;C	G,I;C E,8a;A I,16a;C K,24a;O ·gcasmFwdFn22872(SB);A 32a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),F;R	a8;a7:
C	m+0(FP),E
STP(E,I),8a;O ·gcasmFwdFn22859(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),F;C	K,G;a8:M	E,a9;A	100a,E;A	96a,I
A	l1+12(FP),J
A	80a,L;C	F,K;C	f,P;C	104a,F;R	ab;a9:A	76a,J;AV$1,J;l	aa;A	E,92a;C	F,112a;C	E,I;A	88a,K;C	G,E;A	84a,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	92a,E
C	m+0(FP),G
C	112a,F;aa:A	96a,I
A	l1+12(FP),J
A	80a,L;C	F,K;C	E,P;A	100a,E;C	104a,F;ab:H	E,I,T;D	T,T;A	P,(K)(T);H$1,L,L;A(K)(F),P;Q	L,P;AL	a4;R	a3

TEXT ·Fn23681(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	K,F;c(G)(F),F;Q$168,F;l	a0;Q$170,F;g	a1;a0:H$24,I,F;D	F,F;A(G)(F),F;H$4,F,J;D	J,J;A(G)(J),J;V	J,a4;D	J,L;A(G)(L),L;Q$0,L;AT	a4;H$28,K,P;D	P,P;A(G)(P),P;H$24,J,J;R	a3;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:X$1,L,L;H$48,J,J;a3:D	J,T;A(G)(T),T;Q	P,T;l	a6;Q$1,L;g	a2;a4:H$8,F,J;D	J,J;C(G)(J),J;v$0,J;AT	a5;H$28,K,K;D	K,K;H$16,F,F;D	F,F;A(G)(K),K;A(G)(F),F;R	a9;a5:C$2,E;R	a7;a6:C$1,E;a7:H$20,I,I;D	I,I;u(G)(I),K;AF	E,K,K;AD	K,(G)(I);R	a1;a8:X$1,J,J;H$4,F,F;a9:D	F,L;A(G)(L),L;Q	K,L;l	a1;v$1,J;g	a8;C$2,E;R	a7

TEXT ·Fn23705(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;Ah	a0;X$32,F,F;C	32(E),J;A	F,80(E);V	K,a2
C	E,m+0(FP)
A	I,l0+8(FP)
A	G,l2+16(FP)
R	a5;a0:O Hp0(SB);a1:Aa$0;R	a1;a2:H$8,I,I;D	I,I;k	G,(J)(I);a3:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a4:
A	l0+8(FP),I
A	l2+16(FP),G
C	J,K;C	F,J;a5:C	K,F;R	a7;a6:C	L,K;a7:H$4,K,L;D	L,L;A(J)(L),L;C$532480,P;AM	P,L;l	aa;AI$19,L,a8;H$20,K,L;D	L,L;A(J)(L),L;H$8,L,L;R	a9;a8:D	K,L;c(J)(L),L;Q$114,L;g	ab;H$12,K,L;a9:D	L,L;A(J)(L),L;M	L,a6;R	a2;aa:D	K,P;c(J)(P),L;ab:H$8,I,P;D	P,P;k	G,(J)(P);s$255,L,L;Q	L,G;g	ac;A	K,68a;H$12,K,F;D	F,F;A(J)(F),K;C E,8a;S(I,K),16a;A G,24a;O ·Fn23705(SB)
C	m+0(FP),E
A	40(E),F;M	F,ad;C	32(E),F;A	68a,J;H$16,J,J;D	J,J;A(F)(J),J;M	J,a4
A	l0+8(FP),I
A	l2+16(FP),G
C	F,J;R	a2;ac:C	F,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn23706(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,ad;C	F,E;R	a3;ad:
d(Z)

TEXT ·Fn23791(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$20,K,P;D	P,P;c(L)(P),P;V	P,a5;H$20,I,T;D	T,T;A	P,(L)(T);D	I,T;A(L)(T),T;H$16,T,T;D	T,T;c(L)(T),T;AI$0,T,a7;Q$100,P;g	a0;C$8953370,L;R	a4;a0:Q$101,P;g	a1;C$8953956,L;R	a4;a1:Q$28,P;AW	a2;C$8646069,L;R	a4;a2:A	P,T;s$31,T,T;C$1,F;AR	T,F,T;C$21037060,W;AM	W,T;l	a3;C$8646069,L;R	a4;a3:C	·_consts+1608(SB),T;H	P<<2,T,P;D	P,P;A(L)(P),L;a4:C	L,K;C$-1,G;C$1,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn22991(SB)
C	m+0(FP),E
A	40(E),L;M	L,a8
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn22869(SB)
C	m+0(FP),K
A	40(K),K;M	K,a8
d(Z)
a5:H$21,K,P;D	P,P;c(L)(P),P;AI$2,P,a6;H$4,K,P;D	P,P;A(L)(P),P;H$16,K,T;D	T,T;A(L)(T),G;C	P,K;C$1,F;C$15567,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn22991(SB)
C	m+0(FP),L
A	40(L),L;M	L,a8
d(Z)
a6:C$9844351,K;C	f,G;C$1,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn22991(SB)
C	m+0(FP),E
A	40(E),L;M	L,a8
A	l1+12(FP),K
a7:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn22869(SB)
C	m+0(FP),K
A	40(K),K;V	K,a9;a8:
d(Z)
a9:
d(Z)

TEXT ·Fn23816(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),L;D	G,P;A(L)(P),T;H$16,T,W;D	W,W;u(L)(W),W;AI$1,W,a0;H$18,T,U;D	U,U;c(L)(U),U;Q$1,U;l	a3;a0:AI$4,W,a1;H$12,T,P;D	P,P;A(L)(P),P;AI$10,W,a4;D	T,W;A(L)(W),W;H	P,W,P;R	a4;a1:AI$0,W,a2;C	f,P;R	a4;a2:C	P,80a;C	T,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22983(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8;C	32(G),L;C	80a,P;A(L)(P),P;V	P,a9
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
C	P,T;C	E,P
C	m+0(FP),E
R	a4;a3:H$12,T,P;D	P,P;A(L)(P),P;a4:H$16,T,W;D	W,W;u(L)(W),W;C$514,U;s	U,W,U;Q$514,U;g	a5;H$18,T,U;D	U,U;c(L)(U),U;Q$1,U;l	a6;a5:C	W,F;AO$0,F,a9;A	P,76a;C	T,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22866(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	76a,P;C	E,L
C	m+0(FP),E
R	a7;a6:H$8,T,T;D	T,T;A(L)(T),L;a7:V	L,a9;X$1,K,K;H$4,G,G;C	P,F;C	L,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn23815(SB)
C	m+0(FP),L
A	40(L),L;V	L,a9;a8:
d(Z)
a9:
d(Z)

TEXT ·Fn23930(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),J;A	96(E),L;X	L,J,L;C	32(E),P;Q$65536,L;AS	a0;O Hp0(SB);R	ab;a0:X$16,J,L;A	L,80(E);Q$0,K;AT	a6
C	E,m+0(FP)
A	J,96a;AO$0,K,a3
A	I,l0+8(FP)
D	L,G;C$8995438,F;A	F,(P)(G);C$8536932,I;C	L,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn22877(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a4;A	E,100a;C	32(G),L
A	l0+8(FP),P
H$20,P,T;D	T,T;C$1,F;A	F,(L)(T);D	P,P;A(L)(P),I;C	E,K;C$-1,J;C	G,E;C$-1,G;C E,8a;S(I,K),16a;C G,24a;S(F,J),32a;O ·gcasmFwdFn22917(SB);A 40a,E
C	m+0(FP),E
A	40(E),L;M	L,a4;A	100a,I;M	I,a1;A	96a,J;R	a6;a1:C	32(E),G;C	·_consts+1616(SB),F;A(G)(F),F;V	F,a2;C	·_consts+1632(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	aa;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a9;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G;C	·_consts+1640(SB),F;A(G)(F),J;X	E,J,J;A	J,(G)(F);C	·_consts+1648(SB),F;A(G)(F),J;X$1,J,J;A	J,(G)(F);C	K,E;A	100a,I;a2:C	·_consts+1624(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a8;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	a7;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a4;C	K,E;A	96a,J;R	a6;a3:C$2,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn23920(SB)
C	m+0(FP),J
A	40(J),L;V	L,a5;a4:
d(Z)
a5:C	J,E;A	96a,J;a6:A	J,80(E)
d(Z)
a7:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn23960(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;V	K,a0;H$44,I,I;D	I,I;A(J)(I),I;V	I,a4;R	a5;a0:H$48,I,I;D	I,I;A(J)(I),I;V	I,a4;a1:H$8,I,K;D	K,K;A(J)(K),K;V	K,a2;H$4,I,K;D	K,K;A(J)(K),K;R	a3;a2:C	I,K;a3:D	G,G;A	K,(J)(G);D	F,K;H$24,I,I;A	I,(J)(K);C	f,E
A E,r0+24(FP)
d(Z)
a4:D	F,I;A	f,(J)(I);D	G,I;A	f,(J)(I);C$1,E
A E,r0+24(FP)
d(Z)
a5:D	I,L;A(J)(L),L;V	L,a9;C	K,E;R	a7;a6:H$1,L,L;H$1,K,K;a7:D	K,P;c(J)(P),P;D	L,T;c(J)(T),T;Q	P,T;g	a8;M	P,a6;R	a1;a8:C	·_consts+1656(SB),W;H	P,W,P;D	P,P;c(J)(P),P;H	T,W,T;D	T,T;c(J)(T),T;Q	P,T;l	a6;C	E,K;a9:H$44,I,I;D	I,I;A(J)(I),I;M	I,a5;R	a4

TEXT ·Fn24062(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;X$112,J,L;A	L,80(E);X$108,J,L;D	L,L;A	G,(F)(L);H$8,I,L;D	L,L;A(F)(L),F;M	F,a7
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,72a;C	L,96a;C E,8a;O ·gcasmFwdFn22857(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a4;C	32(I),F;V	E,a0;C	I,E;C	F,K;C	f,I;A	72a,F;R	a6;a0:A	72a,J;X$84,J,L;D	L,L;AD	f,(F)(L);X$88,J,L;D	L,L;C	L,88a;A	f,(F)(L);X$96,J,L;D	L,L;C$4294967296000000070,P;C	P,(F)(L);X$104,J,L;D	L,L;A	f,(F)(L);X$100,J,L;D	L,L;C	L,80a;X$80,J,P;A	P,(F)(L);X$104,J,F;A	F,76a;C	I,E;C	F,I
A	l1+12(FP),K
A	l2+16(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn22862(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C	32(E),K;C	80a,G;A(K)(G),F;M	F,a1;A	72a,F;R	a2;a1:C	88a,J;A(K)(J),J;H	J,F,F;D	F,F;k	f,(K)(F);A	72a,F;X$92,F,J;D	J,J;A(K)(J),J;V	J,a2;X$83,F,J;D	J,J;c(K)(J),J;AI$2,J,a3;a2:A(K)(G),I;R	a6;a3:A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn22875(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:
d(Z)
a5:C	32(K),F;C	E,I;C	K,E;C	F,K;A	72a,F;a6:C	96a,G;C$1,J;A	J,(K)(G)
A	l0+8(FP),G
H$4,G,G;D	G,G;A	I,(K)(G);C	F,J;a7:A	J,80(E)
d(Z)

TEXT ·Fn24353(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),J;A	80(E),L;X$1040,L,F;A	F,80(E);H$17,I,P;D	P,P;c(J)(P),P;AI$0,P,a5
C	E,m+0(FP)
A	G,l2+16(FP)
A	L,72a;H$8,I,P;D	P,P;A(J)(P),P;V	K,a1;H$1075,K,T;D	T,T;c(J)(T),T;AI$6,T,a1;H$2064,K,T;D	T,T;A(J)(T),T;V	T,a0;H$4,T,T;D	T,T;A(J)(T),T;Q$0,T;AT	a1;a0:D	I,T;A(J)(T),T;H$8,T,T;D	T,T;A(J)(T),T;Q$0,T;AT	a1;A	P,76a;H$160,P,L;D	L,L;A(J)(L),L;D	F,P;A	L,(J)(P);C$9094107,G;C	I,J;C	K,I;C	J,K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24491(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3;C	32(E),J
A	l2+16(FP),G
A	72a,L;A	76a,P;a1:H$160,P,K;D	K,K;A(J)(K),I;AV$1,I;l	a5;H$316,P,F;D	F,F;c(J)(F),F;Q$3,F;g	a5;C	K,80a;C E,8a;A I,16a;O ·gcasmFwdFn25402(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),J;AI$31,E,a2;C	K,E
A	l2+16(FP),G
A	72a,L;R	a5;a2:C	80a,L;A(J)(L),I;A	72a,J;X$1024,J,J;C	K,E;C	J,K;C$1024,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn14031(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;V	L,a4;a3:C	f,E
A E,r0+24(FP)
d(Z)
a4:C	32(J),I;C	J,E
A	l2+16(FP),G
A	72a,L;C	I,J;a5:D	G,I;C$1,K;k	K,(J)(I);A	L,80(E);C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn24365(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;A	80(E),L;A	L,68a;X$16,L,P;A	P,80(E);D	I,T;u(J)(T),T;Q$1,T;l	a4;Q$2,T;l	a2;Q$3,T;g	a1;Q$3,K;AG	a0;D	G,I;k	f,(J)(I);C	f,K;C	f,I;R	a9;a0:D	P,L;H$2,I,T;A	T,(J)(L);C	G,I;C$46,K;C$8635152,G;C	P,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24725(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a5;C	32(J),I;C	J,E
A	l3+20(FP),F
A	68a,L;C	f,K;C	I,J;C	f,I;R	a9;a1:C$1,I;R	a7;a2:H$8,I,K;C$2,I;C$46,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn25400(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a5;C	32(J),I;V	E,a3
A	l2+16(FP),G
A	l3+20(FP),F
A	68a,L;C	E,K;C	J,E;C	I,J;C	K,I;R	a7;a3:
A	l0+8(FP),K
H$2,K,K;D	K,K;u(I)(K),K;AH$8,K,$24,G;AF	K<<8,G,K;s$65535,K,K;C	J,E
A	l3+20(FP),F
A	68a,L;C	I,J;C	f,I;R	a9;a4:H$4,I,K;C$1,I;C$46,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn25400(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;V	L,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:C	32(J),I;V	E,a8
A	l2+16(FP),G
A	l3+20(FP),F
A	68a,L;C	E,K;C	J,E;C	I,J;C	K,I;a7:D	G,K;k	f,(J)(K);C	f,K;R	a9;a8:
A	l0+8(FP),K
H$2,K,K;D	K,K;u(I)(K),K;AH$8,K,$24,G;AF	K<<8,G,K;s$65535,K,K;C	J,E
A	l3+20(FP),F
A	68a,L;C	I,J;C	f,I;a9:D	F,G;AD	K,(J)(G);A	L,80(E);C	I,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn24608(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),P;A	80(E),T;A	T,92a;X$16,T,W;A	W,80(E);H$8,J,W;D	W,W;A(P)(W),W;A	W,100a;H$4,W,U;D	U,U;H$17,J,Y;D	Y,Y;c(P)(Y),Y;A(P)(U),U;A	U,96a;AO$0,Y,a0;H$40,W,I;X$4,T,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24281(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a3;C	32(J),F;R	a1;a0:H$4,J,Y;D	Y,Y;A(P)(Y),I;H$40,W,P;X$4,T,L;C	K,F;C	G,J;C	U,K;C	P,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn24306(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a3;C	32(P),F;C	P,J;a1:V	E,a5;Q$81,E;g	a2;A	100a,I;H$144,I,I;D	I,I;c(F)(I),K;AF$64,K,K;k	K,(F)(I);A	92a,I;C$-504,K;R	a7;a2:C	J,E;A	96a,I;C$9147739,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn24486(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:C	f,E
A E,r0+32(FP)
d(Z)
a4:A	92a,I;C	F,J;C$-902,K;R	a7;a5:A	92a,I;X$4,I,K;D	K,K;A(F)(K),K;M	K,a6;A	100a,K;H$144,K,K;D	K,K;c(F)(K),G;AF$64,G,G;k	G,(F)(K);C$-504,K;R	a7;a6:Q$0,K;C$-902,G;t	LT,G,K,K;a7:A	I,80(J);C	K,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn24860(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;A	80(E),F;A	F,100a;X$16,F,F;A	F,108a;A	F,80(E);H$16,I,F;D	F,F;C	F,112a;A(G)(F),I;C$8746198,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn25192(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;M	E,a0;C	f,E;R	a7;a0:C	32(G),L
A	l0+8(FP),I
H$1075,I,P;D	P,P;c(L)(P),P;AI$6,P,a3;H$2064,I,P;D	P,P;A(L)(P),P;V	P,a1;H$4,P,P;D	P,P;A(L)(P),P;Q$0,P;AT	a3;C	·_consts+1664(SB),P;A(L)(P),P;Q$0,P;AL	a2;R	a3;a1:C	·_consts+1664(SB),P;A(L)(P),P;Q$0,P;AT	a3;a2:A	E,104a;H$152,E,F;D	F,F;c(L)(F),F;C	·_consts+1672(SB),J;H	F<<2,J,F;D	F,F;A(L)(F),F;A	108a,J;D	J,P;A	F,(L)(P);C	G,E;C$9551950,K;C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn24498(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),L;A	104a,E
A	l0+8(FP),I
C	m+0(FP),G
a3:H$152,E,P;D	P,P;c(L)(P),P;M	P,a4;C	112a,P;A(L)(P),P;H$216,P,P;D	P,P;A(L)(P),L;C	G,E
A	l1+12(FP),K
C	L,G;C$1,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn24996(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a5;C	L,G;R	a7;a4:C	E,K;C	G,E
A	l1+12(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn24835(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a6;a5:C	f,E
A E,r0+16(FP)
d(Z)
a6:C	F,G;a7:A	100a,I;A	I,80(G)
A E,r0+16(FP)
d(Z)

TEXT ·Fn24876(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,76a;X$32,L,P;A	P,84a;A	P,80(E);X$16,L,P;D	P,P;C$9310080,T;A	T,(J)(P);X$16,L,F;C$8635152,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24833(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a3;M	E,a6;C	32(J),F
A	l0+8(FP),I
M	I,a0
A	l1+12(FP),L
R	a5;a0:
A	l1+12(FP),L
H$152,L,P;D	P,P;c(F)(P),P;Q$9,P;l	a5;H$1075,I,T;D	T,T;c(F)(T),T;AI$6,T,a5;A	E,80a;H$2064,I,T;D	T,T;A(F)(T),T;V	T,a1;H$4,T,T;D	T,T;A(F)(T),T;Q$0,T;AT	a5;C	·_consts+1664(SB),T;A(F)(T),T;Q$0,T;AL	a2;R	a5;a1:C	·_consts+1664(SB),T;A(F)(T),T;Q$0,T;AT	a5;a2:A	76a,L;X$28,L,L;D	L,L;C$9310080,T;A	T,(F)(L);C	·_consts+1672(SB),L;H	P<<2,L,L;D	L,L;A(F)(L),L;A	84a,G;D	G,P;A	L,(F)(P);C	J,E;C$9158798,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn24498(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:C	32(F),I;A	80a,E;C	F,J
A	l1+12(FP),L
C	I,F;a5:H$152,L,I;D	I,I;C$9,K;k	K,(F)(I);a6:A	76a,I;A	I,80(J)
A E,r0+16(FP)
d(Z)

TEXT ·Fn24936(SB),$64-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;C	K,I;C$8746280,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn25192(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ac;V	E,ab;C	32(G),I
A	l3+20(FP),K
Q$4,K;AG	a0
A	l2+16(FP),G
R	a1;a0:
A	l2+16(FP),G
D	G,F;A(I)(F),F;C$1381123373,J;Q	J,F;l	a9;a1:H$88,E,F;D	F,F;A(I)(F),F;Q$2,F;g	a3;Q$2,K;g	a2;D	G,K;c(I)(K),K;Q$46,K;g	a6;H$1,G,K;D	K,K;c(I)(K),K;Q$10,K;g	a6;C$43,E;R	aa;a2:Q$3,K;g	a6;D	G,K;c(I)(K),K;Q$46,K;g	a6;H$1,G,K;D	K,K;c(I)(K),K;Q$13,K;g	a6;C$43,E;R	aa;a3:Q$3,K;AZ	a4;D	G,K;u(I)(K),K;H$2,G,F;D	F,F;c(I)(F),F;C$20267,J;y	K,J,K;C$75,J;y	F,J,F;AF	F,K,K;M	K,a5;C$43,E;R	aa;a4:V	K,a8;a5:D	G,K;c(I)(K),K;Q$43,K;g	a7;a6:C$42,E;R	aa;a7:C	f,E
A E,r0+32(FP)
d(Z)
a8:C	f,E
A E,r0+32(FP)
d(Z)
a9:C$45,E;aa:
A	l4+24(FP),K
D	K,K;A	E,(I)(K);ab:C$1,E
A E,r0+32(FP)
d(Z)
ac:C	f,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn25159(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$1,K,J;AH$6,J,$26,L;H$4,I,P;D	P,P;A(F)(P),P;Q	L,P;AW	a2;D	I,I;A(F)(I),I;H	L<<3,I,I;D	I,T;C(F)(T),T;D	J,W;Ag	W,T,T;CBNZ	T,a1;X$1,P,K;Q	K,L;l	a0;D	J,K;MVN	K>>6,K;H$8,I,I;AR$6,K,J;H	P,K,K;R	a6;a0:C$-1,E;C	f,I;R	a3;a1:RBIT	T,I;CLZ	I,I;H	I,K,I;H$1,I,I;R	a4;a2:C$-1,E;C	f,I;a3:D	G,K;A	E,(F)(K);C	I,E
A E,r0+24(FP)
d(Z)
a4:C	I,E;C$1,I;R	a3;a5:X$1,K,K;H$8,I,I;X$64,J,J;a6:D	I,L;C(F)(L),L;CBNZ	L,a7;Q$1,K;g	a5;C$-1,E;C	f,I;R	a3;a7:RBIT	L,K;CLZ	K,K;X	J,K,I;R	a4

TEXT ·Fn2518(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+536(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$8,T,E;D	E,E;A(L)(E),E;H$12,E,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn25353(SB),$96-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),F;A	80(E),J;A	J,84a;X$16,J,G;A	G,80(E);H$40,I,L;D	L,L;A(F)(L),L;V	L,a0;H$160,L,P;D	P,P;A(F)(P),P;V	P,a0;D	P,T;A(F)(T),T;C$922961,W;Q	W,T;l	a3;R	a1;a0:H$20,I,P;D	P,P;A(F)(P),P;V	P,ag;H$188,P,P;D	P,P;A(F)(P),P;V	P,ag;D	P,T;A(F)(T),T;C$922961,W;Q	W,T;l	a2;a1:D	G,J;A	P,(F)(J);C$9067878,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn24486(SB)
C	m+0(FP),F
A	40(F),J;M	J,a4;C	F,E;A	84a,J;R	ag;a2:V	L,a6;a3:H$4,L,G;D	G,G;c(F)(G),G;AI$4,G,a6;A	P,68a;C$4,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn24447(SB)
C	m+0(FP),E
A	40(E),G;V	G,a5;a4:
d(Z)
a5:A	68a,P;a6:A	P,80a;H$20,P,I;A	I,76a;C E,8a;A I,16a;O ·gcasmFwdFn37806(SB);A 24a,E
C	m+0(FP),E
C	32(E),K;C	·_consts+1680(SB),G;A(K)(G),G;C$28255056,F;Q	F,G;l	a7;C E,8a;O ·gcasmFwdFn37797(SB)
C	m+0(FP),E
C	32(E),K;C$28255056,F;a7:A	80a,I;H$44,I,G;D	G,G;C$28255056,J;A	J,(K)(G);H$48,I,G;D	G,G;c(K)(G),J;AF$1,J,J;k	J,(K)(G);A	76a,G;D	G,G;A(K)(G),G;AM$15,G;g	a8;C	f,F;C	f,J;R	ad;a8:C	·_consts+1680(SB),J;A(K)(J),J;Q	F,J;l	a9;A	G,72a;C E,8a;O ·gcasmFwdFn37797(SB)
C	m+0(FP),I
C	32(I),K;C	I,E;A	80a,I;A	72a,G;a9:C	·_consts+1688(SB),F;A(K)(F),F;H$24,I,J;D	J,J;A(K)(J),J;s$1073741823,J,L;Q	L,F;g	ae;s$3,G,F;Q$1,F;g	aa;H$40,I,F;D	F,F;A(K)(F),L;M	L,af;aa:AI$7,G,ab;C	·_consts+1696(SB),F;H$36,I,L;A	L,(K)(F);ab:H	J,J,F;s	G<<29,F,F;Am$31,F,$1,F;H$32,I,J;D	J,J;A(K)(J),J;H$36,I,L;D	L,L;A(K)(L),L;D	J,P;A	L,(K)(P);s$2147483647,F,F;C$28255128,P;Q	P,L;g	ac;AM$15,G;C$28255056,J;R	ad;ac:X$4,L,L;D	L,L;A	J,(K)(L);AM$15,G;C$28255056,J;ad:H$24,I,I;D	I,I;A	F,(K)(I);l	ae;AI$7,G,ae;H$80,J,I;D	I,I;A	f,(K)(I);ae:A	84a,J;R	ag;af:X$1,L,I;A	I,(K)(F);A	84a,J;ag:A	J,80(E)
d(Z)

TEXT ·Fn2537(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+536(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$8,T,E;D	E,E;A(L)(E),E;H$4,E,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn2538(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+536(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$8,T,E;D	E,E;A(L)(E),E;H$8,E,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn25489(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$1624,I,G;D	G,G;c(K)(G),G;AI$1,G,a0;C	f,I;R	a7;a0:H$328,I,G;D	G,G;A(K)(G),G;V	G,a1;C$1,I;R	a7;a1:H$32,I,G;D	G,G;A(K)(G),G;V	G,a2;C$1,I;R	a7;a2:H$44,I,G;D	G,G;A(K)(G),G;V	G,a3;C$1,I;R	a7;a3:H$80,I,G;D	G,G;A(K)(G),G;M	G,a4;H$112,I,G;D	G,G;A(K)(G),G;M	G,a4;H$144,I,G;D	G,G;A(K)(G),G;M	G,a4;H$176,I,G;D	G,G;A(K)(G),G;M	G,a4;H$208,I,G;D	G,G;A(K)(G),G;M	G,a4;H$240,I,G;D	G,G;A(K)(G),G;M	G,a4;H$272,I,G;D	G,G;A(K)(G),G;M	G,a4;H$304,I,G;D	G,G;A(K)(G),G;V	G,a5;a4:H$1516,I,G;D	G,G;A(K)(G),G;Q$0,G;AT	a5;C$1,I;R	a7;a5:H$56,I,G;D	G,G;A(K)(G),G;M	G,a6;C	f,I;R	a7;a6:H$1548,I,G;D	G,G;A(K)(G),G;H$1432,I,I;D	I,I;A(K)(I),I;Q	G,I;AA	LO,I;a7:C	I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn25520(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$24,I,J;D	J,J;A(F)(J),J;V	J,a2;H$4,I,J;D	J,J;A(F)(J),J;H$16,I,L;D	L,L;C(F)(L),L;H$28,I,P;D	P,P;A(F)(P),P;C$64,T;X	P,T,T;A	K,W;y	W,L,L;y	L>>33,L,L;C$-49064778989728563,U;MUL	L,U,L;y	L>>33,L,L;C$-4265267296055464877,U;MUL	L,U,L;y	L>>33,L,L;D	T,T;Ag	T,L,L;H	L<<2,J,T;D	T,T;A(F)(T),T;V	T,a2;D	I,T;A(F)(T),T;C$1,E;R	a1;a0:C	U,E;a1:H	L<<3,T,U;D	U,U;C(F)(U),U;v	U,W;l	a3;H$1,E,U;H$1,L,L;C	P,Y;s$31,Y,Y;C$-1,j;AR	Y,j,Y;A	Y,Y;BIC	Y,L,L;H	L<<2,J,Y;D	Y,Y;A(F)(Y),Y;Q	U,Y;AG	a0;a2:C	f,J;R	a4;a3:H$8,I,J;D	J,J;A(F)(J),J;H	L<<2,J,J;D	J,J;A(F)(J),J;a4:V	J,a5;H$92,J,L;D	L,L;c(F)(L),L;AI$1,L,a6;a5:AI$0,K,a7;H$1623,I,J;D	J,J;c(F)(J),J;M	J,a7;H$1488,I,J;D	J,J;A(F)(J),J;Q	J,K;AG	a7;H$56,I,J;D	J,J;A(F)(J),J;V	J,aa;R	a8;a6:H$44,J,I;D	I,I;A	G,(F)(I);C	f,E
A E,r0+24(FP)
d(Z)
a7:C$-501,E
A E,r0+24(FP)
d(Z)
a8:H$4,J,L;D	L,L;A(F)(L),L;Q	L,K;AT	a9;H$88,J,J;D	J,J;A(F)(J),J;M	J,a8;R	aa;a9:AS	ab;aa:H$44,I,I;D	I,I;A(F)(I),I;M	I,ac;R	a7;ab:H$68,J,I;D	I,I;A	G,(F)(I);C	f,E
A E,r0+24(FP)
d(Z)
ac:H$8,I,J;D	J,J;c(F)(J),J;Q$1,J;g	ad;H$36,I,J;D	J,J;A(F)(J),J;M	J,ad;H$4,I,J;D	J,J;A(F)(J),J;Q	J,K;l	ae;ad:H$88,I,I;D	I,I;A(F)(I),I;M	I,ac;R	a7;ae:H$68,I,I;D	I,I;A	G,(F)(I);C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn25669(SB),$128-44
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
A l7+36(FP),T
A	80(E),W;A	96(E),U;X	U,W,U;Q$65536,U;AS	a0;O Hp0(SB);R	ab;a0:C	32(E),U;X$16,W,Y;A	Y,80(E);H$4,I,Y;D	Y,Y;A(U)(Y),U;w	56(E),(Y,j);v	j,U;AG	aa;H	U<<4,Y,U;w(U),(U,q);C	Ty4(SB),Y;v	Y,U;g	a9
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	J,l4+24(FP)
A	L,l5+28(FP)
A	P,l6+32(FP)
A	T,l7+36(FP)
A	W,88a;C(q),G;C	I,K;C$140,I;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a6;M	E,a1;C$-6,E;R	a5;a1:A	E,100a;C	32(G),L;D	E,P;C	P,112a
A	l6+32(FP),J
A	J,(L)(P)
A	l1+12(FP),P
H$44,P,P;D	P,P;A(L)(P),K;H$4,E,P;D	P,P;C	P,104a;A	K,(L)(P);H$8,E,I;A	I,96a;C	G,E
A	l2+16(FP),G
A	l4+24(FP),F
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn25614(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a6;C	32(L),P;V	E,a2
A	l0+8(FP),K
H$12,K,G;D	G,G;A(P)(G),G;w	56(L),(F,J);v	J,G;AG	a8;H	G<<4,F,G;w(G),(E,q);C	Ty8(SB),I;v	I,E;g	a7;C(q),G;C	L,E;A	100a,I;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a6;C$-1,E;R	a5;a2:
A	l3+20(FP),T
D	T,T;C$1,W;A	W,(P)(T)
A	l7+36(FP),T
D	T,T;A	100a,U;A	U,(P)(T)
A	l5+28(FP),T
D	T,T;A	W,(P)(T);C$-1536,E;R	a4;a3:C	32(E),T;H$8,P,W;C	E,L;C	T,P;C	W,E;a4:A	E,92a;C	104a,T;A(P)(T),K;C	112a,T;A(P)(T),G
A	l1+12(FP),T
H$8,T,T;D	T,T;A(P)(T),J;A	88a,P;X$8,P,F;C	L,E;A	96a,I;C	f,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn25615(SB);A 40a,E
C	m+0(FP),E
A	40(E),P;M	P,a6;A	92a,P;AV$8,P;g	a3;C	E,G;C	f,E;a5:A	88a,I;A	I,80(G)
A E,r0+40(FP)
d(Z)
a6:C	f,E
A E,r0+40(FP)
d(Z)
a7:C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	U,E;C	Y,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Aa$0;R	ab

TEXT ·Fn2567(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a1;C	·_consts+536(SB),P;H$56,I,T;D	T,T;c(L)(T),T;H$48,I,J;A(L)(P),P;Q$8,T;g	a3;D	J,T;A(L)(T),T;V	P,a5;H$16,T,W;D	W,W;A(L)(W),W;Q	P,W;l	a5;H$16,P,U;D	U,U;c(L)(U),U;AI$0,U,a6;H$312,W,U;D	U,U;A(L)(U),U;V	U,a0;H$328,W,W;D	W,W;A(L)(W),W;X$1,U,U;R	a9;a0:C	f,U;R	a7;a1:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a2:
d(Z)
a3:M	P,a4;C$9,I;C$1,K;C	f,G;C$18,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a4:H$4,P,P;D	P,P;A(L)(P),L;H$20,L,G;C$3,I;C$1,K;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a2
d(Z)
a5:X$8,T,E;D	E,E;A(L)(E),E;C	·_consts+544(SB),I;H	E,I,E;D	E,E;A(L)(E),E;H$8,K,I;D	I,I;C$4,G;A	G,(L)(I);D	K,I;D	E,E;C	E,(L)(I)
d(Z)
a6:H$8,W,W;D	W,W;A(L)(W),W;Q	P,W;AA	EQ,U;l	a7;M	W,a6;a7:V	U,a3;R	a5;a8:H$4,W,W;X$1,U,U;a9:D	W,Y;A(L)(Y),Y;Q	P,Y;AA	EQ,Y;l	aa;M	U,a8;C	Y,U;R	a7;aa:C	Y,U;R	a7

TEXT ·Fn25688(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	af;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	32(E),F;X$32,G,G;A	G,80(E);H$472,K,G;D	G,G;A(F)(G),J;V	J,a1;H$12,I,L;D	L,L;A(F)(L),F;w	56(E),(L,P);v	P,F;AG	ae;H	F<<4,L,F;w(F),(F,q);C	Ty8(SB),L;v	L,F;g	ad;C	G,64a;C(q),G;C	I,K;C	J,I;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a4;C	32(E),F;C	64a,G;A	f,(F)(G)
A	l0+8(FP),I
A	l1+12(FP),K
a1:H$468,K,G;D	G,G;A(F)(G),J;V	J,a2;C	G,64a;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;C	32(E),F;C	64a,G;A	f,(F)(G)
A	l0+8(FP),I
A	l1+12(FP),K
a2:H$456,K,G;D	G,G;A(F)(G),J;V	J,a3;H$12,I,L;D	L,L;A(F)(L),F;w	56(E),(L,P);v	P,F;AG	ac;H	F<<4,L,F;w(F),(F,q);C	Ty8(SB),L;v	L,F;g	ab;C	G,64a;C(q),G;C	I,K;C	J,I;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a4;C	32(E),F;C	64a,K;A	f,(F)(K)
A	l0+8(FP),I
A	l1+12(FP),K
a3:D	K,G;A	f,(F)(G);H$24,K,G;D	G,G;A(F)(G),J;V	J,a8;C	G,64a;H$136,K,K;D	K,K;C	K,56a;A(F)(K),I;C E,8a;A I,16a;O ·gcasmFwdFn17305(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;C	32(E),G;C	56a,F;A	f,(G)(F)
A	l1+12(FP),F
H$144,F,F;D	F,F;A(G)(F),I;V	I,a6
A	l0+8(FP),K
H$12,K,J;D	J,J;A(G)(J),G;w	56(E),(J,L);v	L,G;AG	aa;H	G<<4,J,G;w(G),(G,q);C	Ty8(SB),J;v	J,G;g	a9;C	F,56a;C(q),G;O(G)
C	m+0(FP),G
A	40(G),F;V	F,a5;a4:
d(Z)
a5:C	32(G),E;C	56a,I;A	f,(E)(I);R	a7;a6:C	G,I;C	E,G;C	I,E;a7:C	64a,I;A	f,(E)(I);C	G,E;a8:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a9:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	F,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:C	F,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn2572(SB),$96-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C l2+16(FP),G
A l3+24(FP),F
A l4+28(FP),J
A	80(E),L;A	96(E),P;X	P,L,P;C	32(E),T;Q$65536,P;AS	a0;O Hp0(SB);R	af;a0:X$32,L,L;A	L,80(E);V	K,a1;C$22,I;R	aa;a1:C$2147483647,L;v	L,G;AW	a2;C$22,I;R	aa;a2:AI$31,F,a3;C$22,I;R	aa;a3:H$28,I,L;D	L,L;A(T)(L),L;H$16,L,P;D	P,P;A(T)(P),P;w	56(E),(T,W);v	W,P;AG	ae;H	P<<4,T,P;w(P),(P,q);C	Ty4(SB),T;v	T,P;g	ad
C	E,m+0(FP)
A	I,l0+8(FP)
A	F,l3+24(FP)
A	J,l4+28(FP)
A	L,68a;C(q),F;C	L,I;C	G,K;O(F)
C	m+0(FP),G
A	40(G),F;M	F,a8;M	E,a4;C	G,E;C$22,I;R	aa;a4:C	32(G),J
A	l0+8(FP),L
H$32,L,P;D	P,P;C	P,80a;H$36,L,L;D	L,L;A(J)(L),T;A(J)(P),I
A	l3+24(FP),W
Q	T,W;AW	a5;C	L,72a;C	G,E;C$1,K;C	W,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11479(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;C	32(J),F;C	72a,L
A	l3+24(FP),G
A	G,(F)(L);C	80a,L;A	E,(F)(L);C	L,P;C	G,W;C	E,I;C	F,J
C	m+0(FP),G
a5:V	I,a7;A	68a,F;H$4,F,L;D	L,L;A(J)(L),J;w	56(G),(L,T);v	T,J;AG	ac;H	J<<4,L,J;w(J),(E,q);C	Ty0(SB),J;v	J,E;g	ab;C(q),J;C	G,E;C	I,K;C	W,G;C	F,I;O(J)
C	m+0(FP),F
A	40(F),J;M	J,a8;AI$31,E,a6;C	F,E;C$22,I;R	aa;a6:C	32(F),I
A	l4+28(FP),K
H$4,K,G;D	G,G;A	E,(I)(G);C	80a,G;A(I)(G),G;D	K,K;A	G,(I)(K);C	F,E;C	f,I;R	aa;a7:C	G,E;C$8402445,I;C	f,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2708(SB)
C	m+0(FP),G
A	40(G),F;V	F,a9;a8:C	f,E
A E,r0+32(FP)
d(Z)
a9:C	G,E;C$1,I;aa:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+32(FP)
d(Z)
ab:C	J,I;C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:C	P,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:Aa$0;R	af

TEXT ·Fn25731(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$8,I,J;D	J,J;A(F)(J),J;D	I,L;A(F)(L),L;H	L,J,L;H$4,I,I;D	I,I;A(F)(I),P;X	P,L,L;Q$4,L;AZ	a3;Q	L,J;AZ	a2;D	P,T;H$4,P,P;X$4,L,L;A(F)(T),T;A	P,(F)(I);Q	L,J;AZ	a1;AE$16,T,J;y	T,J,J;C$4278255360,W;s	W,J,J;AE$8,T,T;y	J>>8,T,J;Q	L,J;AQ	a0;V	J,a5;C	J,E;R	a9;a0:C$-1,E;R	a4;a1:C$-1,E;R	a4;a2:C$-1,E;R	a4;a3:C$-1,E;a4:
A E,r0+24(FP)
d(Z)
a5:C	f,E;a6:D	K,K;A	P,(F)(K);A(F)(I),K;H	K,J,K;A	K,(F)(I);M	G,a7;C	f,E;R	a4;a7:D	G,I;A	E,(F)(I);C	f,E;R	a4;a8:X$1,J,J;C	L,P;a9:D	P,L;c(F)(L),L;M	L,aa;H$1,P,L;Q$1,J;g	a8;C	E,J;C	L,P;R	a5;aa:C	J,L;C	E,J;C	L,E;R	a6

TEXT ·Fn25854(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),E;H$4,I,I;D	I,I;A(E)(I),I;D	G,F;c(E)(F),F;D	K,J;c(E)(J),L;H	L,F,L;k	L,(E)(J);Q$2,I;AZ	a0;H$1,K,J;H$1,G,G;R	a2;a0:
d(Z)
a1:H$1,G,G;C	F,L;C	W,F;a2:D	J,P;c(E)(P),T;D	G,W;c(E)(W),W;s$255,L,L;X	F,L,U;A	U,Y;y	Y->31,U,j;X	Y->31,j,Y;X	F,W,j;A	j,n;y	n->31,j,r;X	n->31,r,n;H	U,j,U;A	U,j;y	j->31,U,U;X	j->31,U,U;H$1,J,J;H	K,I,j;Q	Y,n;t	HI,W,L,L;t	HI,Y,n,Y;Q	U,Y;t	HI,F,L,F;H	F,T,F;k	F,(E)(P);Q	j,J;AZ	a1;R	a0

TEXT ·Fn25919(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,68a;X$16,L,P;A	P,80(E);H$2,K,P;D	P,P;c(J)(P),P;C	P,T;X$13,T,T;s$255,T,T;Q$244,T;AZ	a0;H$3,K,T;D	T,T;c(J)(T),T;C	T,W;X$32,W,W;s$255,W,W;Q$225,W;AZ	a0;H$4,K,W;D	W,W;c(J)(W),W;C	W,U;Q$23,U;AQ	a0;H$6,K,U;D	U,U;c(J)(U),U;C	U,Y;Q$61,Y;AZ	a1;a0:C$8807542,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn25808(SB)
C	m+0(FP),G
A	40(G),F;M	F,a3;R	a2;a1:X$3,L,Y;D	Y,Y;k	W,(J)(Y);X$4,L,W;D	W,W;k	T,(J)(W);X$5,L,T;D	T,T;k	P,(J)(T);X$1,L,P;D	P,P;k	U,(J)(P);D	K,P;u(J)(P),P;X$6,L,T;D	T,T;k	P,(J)(T);H$5,K,T;D	T,T;c(J)(T),T;X$2,L,W;D	W,W;k	T,(J)(W);AH$8,P,$8,P;X$7,L,T;D	T,T;k	P,(J)(T);X$7,L,G;C$1950960965,K;C$7,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn25910(SB)
C	m+0(FP),J
A	40(J),L;M	L,a3;C	J,G;a2:A	68a,E;A	E,80(G)
d(Z)
a3:
d(Z)

TEXT ·Fn25934(SB),$96-12
N
C m+0(FP),E
k(E),AU;C$176,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E;V	E,a0;A	E,76a
C	m+0(FP),F
C	32(F),J;C	J,80a;C	E,I;C	f,K;C$176,G;C	F,E;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);A	76a,E;H$160,E,F;D	F,F;C$1,J;C	80a,L;A	J,(L)(F);H$156,E,F;D	F,F;C$2,P;AD	P,(L)(F);H$152,E,F;D	F,F;C$131074,P;A	P,(L)(F);H$104,E,F;D	F,F;A	J,(L)(F);H$80,E,F;D	F,F;A	J,(L)(F);H$56,E,F;D	F,F;A	J,(L)(F);H$32,E,F;D	F,F;A	J,(L)(F);H$8,E,F;D	F,F;A	J,(L)(F);H$112,E,F;D	F,F;A	J,(L)(F);H$88,E,F;D	F,F;A	J,(L)(F);H$60,E,F;D	F,F;C$4294967297,P;C	P,(L)(F);H$40,E,F;D	F,F;A	J,(L)(F);H$16,E,F;D	F,F;A	J,(L)(F);H$136,E,F;D	F,F;C	P,(L)(F);H$128,E,F;D	F,F;A	J,(L)(F);H$120,E,F;D	F,F;A	J,(L)(F);H$96,E,F;D	F,F;A	J,(L)(F);H$68,E,F;D	F,F;C	P,(L)(F);H$48,E,F;D	F,F;C	P,(L)(F);H$24,E,F;D	F,F;A	J,(L)(F);a0:
A E,r0+8(FP)
d(Z)

TEXT ·Fn26012(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);D	I,P;A(F)(P),P;H$4,P,T;D	T,T;A(F)(T),T;H$4,I,W;D	W,W;A(F)(W),U;X	U,T,T;Q$3,T;AW	a2;D	P,I;A(F)(I),I;H	U,I,I;H$3,I,L;D	L,L;H$2,I,P;D	P,P;H$1,I,T;D	T,T;D	I,I;H$4,U,U;c(F)(L),L;c(F)(P),P;c(F)(T),T;c(F)(I),I;A	U,(F)(W);V	K,a0;D	K,K;k	I,(F)(K);a0:M	G,a1;C$1,I;R	a3;a1:D	G,I;Ar$8,P,$8,K;AF	T<<16,K,K;AF	L,K,K;A	K,(F)(I);C$1,I;R	a3;a2:
C	E,m+0(FP)
A	J,68a;H$12,I,P;D	P,P;A(F)(P),P;H$16,I,T;D	T,T;A(F)(T),T;X$12,J,J;D	J,J;C$4,W;A	W,(F)(J);D	L,J;A	T,(F)(J);C	P,I;C$9334741,K;C	L,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn25952(SB)
C	m+0(FP),F
A	40(F),J;M	J,a4;C	F,E;A	68a,J;C	f,I;a3:A	J,80(E);C	I,E
A E,r0+24(FP)
d(Z)
a4:C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn26129(SB),$176-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H$84,I,L;D	L,L;A(J)(L),L;H$96,I,P;D	P,P;A(J)(P),P;Q$0,K;AA	GT,T;t	GT,P,f,P;A	P,P;s$31,P,P;H	T<<2,I,T;H$8,T,W;D	W,W;H$24,T,U;D	U,U;A(J)(U),U;ASR	P,L,P;A(J)(W),W;Q	U,F;g	a0;H	P,W,W;X	U,W,W;Q$0,K;R	a1;a0:Q$0,K;C	f,W;a1:
C	E,m+0(FP)
A	U,100a;A	W,96a;H$92,I,Y;D	Y,Y;A(J)(Y),Y;t	GT,Y,f,Y;A	Y,Y;s$31,Y,Y;ASR	Y,L,L;A	L,108a;D	T,Y;A(J)(Y),Y;H$16,T,j;D	j,j;A(J)(j),j;H	L,Y,Y;H$32,T,T;D	T,T;H	K<<2,I,n;H$40,n,n;D	n,n;H$140,I,r;D	r,r;c(J)(r),r;X	j,Y,AK;A(J)(T),T;A	T,112a;A(J)(n),n;A	n,80a;Q$0,G;t	EQ,P,f,P;AI$3,r,a2;Ad	T,G,r;H	r,r,r;H	n<<1,r,r;H	j<<1,r,j;X	L<<1,r,AC;X$2,j,AP;Q	G,F;t	GT,F,G,F;R	ae;a2:C	J,160a;A	j,92a;A	Y,156a;A	AK,88a;A	P,104a;Aj	T,n,G,r;Q	G,F;t	GT,F,G,F;X	G,F,F;R	a4;a3:H	T,r,r;X$1,F,F;a4:V	F,a6;A	r,84a;A	F,132a;V	L,a5;D	r,F;c(J)(F),K;X	L,r,I;C	L,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
C	m+0(FP),E
A	132a,F;C	160a,J;A	108a,L;A	104a,P;A	112a,T;A	96a,W;A	100a,U;A	156a,Y;A	92a,j;A	80a,n;A	84a,r;A	88a,AK;a5:V	AK,a3;H	j,r,I;X$1,I,F;D	F,F;c(J)(F),K;C	AK,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
C	m+0(FP),E
A	132a,F;C	160a,J;A	108a,L;A	104a,P;A	112a,T;A	96a,W;A	100a,U;A	156a,Y;A	92a,j;A	80a,n;A	84a,r;A	88a,AK;R	a3;a6:X	L,n,K;A	K,156a;H	L,Y,G;A	G,72a;MSUBW	P,K,T,F;Q$0,P;t	GT,P,f,J;R	a8;a7:H	F,T,F;X$1,J,J;a8:V	J,a9;V	G,a7;A	F,128a;A	J,124a;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	156a,K;A	72a,G;A	128a,F;A	124a,J;A	108a,L;A	112a,T;A	96a,W;A	100a,U;A	80a,n;R	a7;a9:Ad	U,T,F;X	L,F,F;H	n,F,F;Q$0,W;t	GT,W,f,J;R	ab;aa:H	F,T,F;X$1,J,J;ab:V	J,ac;V	G,aa;A	F,120a;A	J,116a;X$1,U,J;Aj	T,K,J,K;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	156a,K;A	72a,G;A	120a,F;A	116a,J;A	112a,T;A	100a,U;R	aa;ac:
d(Z)
ad:H	T<<1,r,r;H	T<<1,I,AY;H	T<<1,AC,j;H	T<<1,AP,AP;H$1,G,G;C	K,L;C	AN,AK;C	AY,AC;ae:Q	F,G;l	aj;D	r,AN;u(J)(AN),AN;C	AC,I;C	L,K;R	ag;af:D	AC,AY;AD	AN,(J)(AY);H$2,AC,AC;X$1,L,L;ag:M	L,af;D	AP,L;u(J)(L),L;C	j,AC;C	AK,AN;R	ai;ah:D	j,AY;AD	L,(J)(AY);H$2,j,j;X$1,AK,AK;ai:M	AK,ah;R	ad;aj:C	f,F;X	L,F,F;H	F,F,F;H	n<<1,F,K;A	K,152a;H	L,Y,F;Ad	T,P,J;H	F,F,G;A	G,76a;X	J<<1,K,F;Q$0,P;t	GT,P,f,J;R	al;ak:H	T<<1,F,F;X$1,J,J;al:V	J,am;V	G,ak;A	F,144a;A	J,148a;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	152a,K;A	76a,G;A	144a,F;A	148a,J;A	108a,L;A	112a,T;A	96a,W;A	100a,U;A	80a,n;R	ak;am:Ad	U,T,F;H	F,F,F;X	L<<1,F,F;H	n<<1,F,F;Q$0,W;t	GT,W,f,J;R	ao;an:H	T<<1,F,F;X$1,J,J;ao:V	J,ap;V	G,an;A	F,136a;A	J,140a;X$1,U,J;Ad	J,T,J;H	J<<1,K,K;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	152a,K;A	76a,G;A	136a,F;A	140a,J;A	112a,T;A	100a,U;R	an;ap:
d(Z)

TEXT ·Fn26206(SB),$16-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),E;H	K<<1,I,J;C	f,L;R	a1;a0:H	G,I,I;H	G,J,J;H$1,L,L;a1:Q$2,L;l	a3;V	F,a2;D	I,P;u(E)(P),P;C$-8,T;R	a5;a2:D	I,P;c(E)(P),P;X$4,I,T;D	T,T;C$16843009,W;Ad	P,W,P;A	P,(E)(T);H	I,K,P;X$1,P,T;D	T,T;c(E)(T),T;D	P,P;Ad	W,T,T;A	T,(E)(P);R	a0;a3:
d(Z)
a4:H	I,T,W;D	W,W;AD	P,(E)(W);H$2,T,T;a5:M	T,a4;H	K<<1,I,P;X$2,P,P;D	P,P;u(E)(P),P;C	f,T;R	a7;a6:H	J,T,W;D	W,W;AD	P,(E)(W);H$2,T,T;a7:Q$8,T;g	a6;C$16843009,W;R	a0

TEXT ·Fn26263(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
C	32(E),E;C	f,T;R	a1;a0:H	G<<1,K,K;H$64,I,I;H$1,T,T;a1:Q	T,P;l	a8;C	f,W;R	a3;a2:AD	U,(E)(n);H$2,W,W;a3:H	L,L,U;Q	U,W;l	a0;H	I,W,U;D	U,U;AD(E)(U),U;Ad	U,F,U;AI$31,U,a4;C$32,Y;X	U,Y,U;D	U,U;C	f,j;X	U>>6,j,U;R	a5;a4:H$32,U,Y;AH$6,Y,$26,U;C$32,Y;C	f,j;a5:H	K,W,n;D	n,n;u(E)(n),r;H	r,U,U;Q$0,U;t	GT,U,f,U;Q$10,J;g	a6;Q$1023,U;C$1023,r;t	HS,r,U,U;R	a2;a6:Q$12,J;g	a7;Q$4095,U;C$4095,r;t	HS,r,U,U;C$1023,r;R	a2;a7:Q$255,U;C$255,r;t	HS,r,U,U;C$1023,r;R	a2;a8:
d(Z)

TEXT ·Fn26851(SB),$144-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
C	32(E),T;X$6,I,W;C$4,I;R	a1;a0:A	124a,Y
A	l1+12(FP),K
H	K<<1,Y,W;A	104a,Y;X$1,Y,I
C	m+0(FP),E
A	l2+16(FP),G
A	l3+20(FP),F
A	l5+28(FP),L
a1:V	I,a3;A	I,104a;A	W,124a;D	F,U;c(T)(U),U;D	G,Y;c(T)(Y),Y;D	W,j;u(T)(j),j;C	j,n;H$2,W,r;A	r,120a;D	r,AK;u(T)(AK),AC;H$4,W,AP;A	AP,116a;D	AP,AN;u(T)(AN),AY;H$6,W,Af;A	Af,112a;D	Af,Ak;u(T)(Ak),Al;H$8,W,AB;A	AB,108a;D	AB,Ac;C	Ac,128a;u(T)(Ac),q;H$10,W,Z;D	Z,Z;u(T)(Z),Z;AD	Z,102a;C	Z,P;X$8,L,E;X	q,AC,r;A	r,AP;X	Al,AY,Af;A	Af,AB;A	E,E;s$31,E,E;AR	E,U,U;X	q,P,L;A	L,G;X	Al,q,F;A	F,I;X	AC,n,K;A	K,W;X	AY,AC,Ac;A	Ac,Z;y	AP->31,r,r;X	AP->31,r,r;AH$1,r,$31,r;y	AB->31,Af,AP;X	AB->31,AP,AP;H	AP<<1,r,r;AR	E,Y,Y;y	G->31,L,AP;X	G->31,AP,AP;y	I->31,F,Af;X	I->31,Af,Af;y	W->31,K,AB;X	W->31,AB,W;y	Z->31,Ac,AB;X	Z->31,AB,AB;D	J,Ac;AD	U,U;AD	Y,Y;c(T)(Ac),K;C$65536,Ac;AR	E,Ac,Z;X	Al,P,E;X	AY,n,I;Q	r,Y;AA	GE,Y;Q	AP,U;AA	GE,r;Q	Af,U;AA	GE,AP;Q	W,U;AA	GE,W;Q	AB,U;AA	GE,U;s	U,W,W;s	AP,W,W;s	r,W,W;s	W,Y,W;C	f,U;X	W,U,W;V	W,a2;Am$16,Z,$16,Y;A	E,r;A	I,AP;y	r->31,E,Z;X	r->31,Z,r;y	AP->31,I,Z;X	AP->31,Z,AP;Q	r,Y;AA	GE,r;Q	AP,Y;AA	GE,AP;Q	AB,Y;AA	GE,AB;Q	Af,Y;AA	GE,Y;s	Y,AB,Y;s	AP,Y,Y;AM	Y,r;l	a2;Ar$1,j,$16,W;H	W,n,W;H	AY<<1,W,W;H	AC<<1,W,W;H	Al,W,W;H$4,W,W;AH$3,W,$29,W;AD	W,(T)(AK);H	AY<<1,n,W;H	AC<<1,W,W;H	Al<<1,W,W;H	q,W,W;H$4,W,W;AH$3,W,$29,W;AD	W,(T)(AN);H	AY<<1,AC,W;H	Al<<1,W,W;H	q<<1,W,W;H	P,W,W;H$4,W,W;AH$3,W,$29,W;AD	W,(T)(Ak);H	Al<<1,AY,W;H	q<<1,W,W;u	102a,Y;Ar$1,Y,$16,Y;H	Y,P,Y;H	W,Y,W;H$4,W,W;AH$3,W,$29,W;C	128a,Y;AD	W,(T)(Y);R	a0;a2:
C	m+0(FP),E
C	W,I;A	120a,G;A	116a,F;A	112a,J;A	108a,L
A	l5+28(FP),P
C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn26836(SB)
C	m+0(FP),E
C	32(E),T
A	l4+24(FP),J
C	f,U;C$65536,Ac;R	a0;a3:
d(Z)

TEXT ·Fn27086(SB),$176-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),r;H$216,I,AK;D	AK,AK;C	AK,160a;A(r)(AK),AK;H$48,I,AC;D	AC,AC;A(r)(AC),K;H$52,I,AC;D	AC,AC;A(r)(AC),G;w	·_consts+1704(SB),(AC,AP);H	I,AC,AC;D	AC,AC;A(r)(AC),AC;A	AC,156a;H$96,AC,AN;D	AN,AN;A(r)(AN),F;H$100,AC,AN;D	AN,AN;A(r)(AN),J;H$76,AC,AC;D	AC,AC;c(r)(AC),L;H$460,I,AC;D	AC,AC;A(r)(AC),T;H	I,AP,AC;D	AC,AC;A(r)(AC),AC;H$4,AC,AP;D	AP,AP;A(r)(AP),U;D	AC,AC;A(r)(AC),Y;H$1228,AK,I;H$1216,AK,W;C$64,P;C	f,j;C	f,n;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;S(W,U),48a;S(Y,j),56a;A n,64a;O ·gcasmFwdFn26183(SB);A 72a,E
C	m+0(FP),r
A	40(r),AK;M	AK,a0;C	32(r),J;V	E,a2
A	l0+8(FP),L
H$44,L,L;D	L,L;A(J)(L),I;C	r,E;C$2,K;C$8670781,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
C	m+0(FP),J
A	40(J),L;V	L,a1;a0:
d(Z)
a1:C	32(J),J;a2:C	160a,E;A(J)(E),E;A	156a,I;H$72,I,K;D	K,K;A(J)(K),K;H$1328,E,G;D	G,G;A	K,(J)(G);H$80,I,K;D	K,K;A(J)(K),K;H$1332,E,G;D	G,G;A	K,(J)(G);H$84,I,K;D	K,K;C(J)(K),K;H$1336,E,G;D	G,G;C	K,(J)(G);H$77,I,K;D	K,K;c(J)(K),K;H$1344,E,G;D	G,G;k	K,(J)(G);H$104,I,K;D	K,K;A(J)(K),K;H$1348,E,G;D	G,G;A	K,(J)(G);H$92,I,I;D	I,I;A(J)(I),I;H$1352,E,K;D	K,K;A	I,(J)(K)
A	l0+8(FP),I
H$56,I,I;D	I,I;C(J)(I),I;H$1356,E,E;D	E,E;C	I,(J)(E)
d(Z)

TEXT ·Fn27116(SB),$128-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
C	32(E),T;H$4048,K,W;D	W,W;C	W,112a;A(T)(W),W;D	W,W;A(T)(W),T;A	T,108a;C	F,G;C	L,F;C	P,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn26779(SB)
C	m+0(FP),E
A	40(E),P;M	P,aj;C	32(E),T;A	108a,W;H$132,W,U;D	U,U;c(T)(U),U;V	U,a0
A	l1+12(FP),I
A	l3+20(FP),K
R	ad;a0:
A	l1+12(FP),I
A	l3+20(FP),K
H	K<<2,I,U;w	·_consts+1720(SB),(Y,j);H	Y,U,U;D	U,U;A(T)(U),U;H	K<<1,I,Y;H	j,Y,Y;D	Y,Y;u(T)(Y),Y;H	Y<<2,U,U;D	U,U;u(T)(U),U;V	U,ad
A	l0+8(FP),U
H$449,U,Y;D	Y,Y;c(T)(Y),P;C	112a,Y;A(T)(Y),j;D	j,j;A(T)(j),j;H$155,j,n;D	n,n;u(T)(n),n;s$7,n,r;H	r<<2,I,r;C	·_consts+1736(SB),AK;H	r,AK,r;D	r,r;A(T)(r),r;V	r,a1
A	l6+32(FP),F
A	l5+28(FP),AN
A	l4+24(FP),Af
C	f,j;R	ac;a1:
A	l6+32(FP),F
C	F,r;s$31,r,r;C$1,AK;AR	r,AK,AK;C$399376,AC;AM	AK,AC;l	a2
A	l5+28(FP),AN
A	l4+24(FP),Af
C	f,j;R	ac;a2:V	K,ab;AO$7,n,a3;H$16,j,AC;D	AC,AC;k(T)(AC),AC;Q$0,AC;AT	a5;a3:H$4072,I,AC;D	AC,AC;A(T)(AC),AC;H$4076,I,AP;D	AP,AP;A(T)(AP),AP;H$1360,I,AN;D	AN,AN;A(T)(AN),AN;H$1356,I,AY;D	AY,AY;A(T)(AY),AY;s$31,AN,AN
A	l4+24(FP),Af
AR	AN,Af,AN;Aj	AN,AC,AP,AC;A	AC,AC;s$31,AY,AP
A	l5+28(FP),AN
AR	AP,AN,AP;A	AP,AP;H	AP,AC,AC;D	AC,AC;c(T)(AC),AC;AI$7,n,a4;C$1,j;R	a6;a4:H$16,j,j;D	j,j;k(T)(j),j;Q$0,j;AA	GT,j;R	a6;a5:H$3,j,j;D	j,j;c(T)(j),j;w	·_consts+1744(SB),(n,AP);H	n,j,j;D	j,j;c(T)(j),j;H	AP,j,j;D	j,j;c(T)(j),AC
A	l5+28(FP),AN
A	l4+24(FP),Af
C	f,j;a6:C$99848,n;AM	AK,n;l	a7;C	j,G;R	aa;a7:V	P,a9;V	j,a8;C$1,G;R	aa;a8:C$2,G;R	aa;a9:C$394756,n;Ag	r,n,n;s$1,n,n;AF	j<<1,n,n;C	·_consts+1760(SB),r;H	n,r,n;D	n,n;c(T)(n),j;C	j,G;aa:Ar$6,G,$8,j;s$255,AC,n;H	n<<2,j,j;C	·_consts+1768(SB),n;H	j,n,j;D	j,j;A(T)(j),j;Q$0,j;t	NE,AC,f,j;R	ac;ab:H$4072,I,j;D	j,j;A(T)(j),j;H$4076,I,n;D	n,n;A(T)(n),n
A	l4+24(FP),r
Aj	r,j,n,j
A	l5+28(FP),n
H	j,n,j;D	j,j;c(T)(j),j;C	n,AN;C	r,Af;ac:C$1336,W;Aj	W,I,K,W;H$28,W,U;D	U,U;A(T)(U),U;H$44,W,W;D	W,W;A(T)(W),L;s$255,j,G;Aj	L,AN,Af,T;H	T<<2,U,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn27118(SB)
C	m+0(FP),E
A	40(E),T;M	T,aj;C	32(E),T
A	l1+12(FP),I
A	l3+20(FP),K
A	108a,W;ad:M	K,ak;C	·_consts+1704(SB),L
A	l0+8(FP),P
H	P,L,L;D	L,L;A(T)(L),L;H$77,L,L;D	L,L;c(T)(L),L;V	L,ae;C	f,L;R	ai;ae:H$12,I,L;D	L,L;c(T)(L),L;Q$1,L;l	af;C$1,L;R	ai;af:C	112a,L;A(T)(L),L;D	L,L;A(T)(L),L;H$155,L,P;D	P,P;c(T)(P),P;AI$7,P,ag;C	f,L;R	ai;ag:H$16,L,P;D	P,P;k(T)(P),P;Q$0,P;AT	ah;C	f,L;R	ai;ah:H$3,L,L;D	L,L;c(T)(L),L;Q$13,L;AA	EQ,L;ai:V	L,ak;D	W,L;c(T)(L),J
A	l4+24(FP),K
A	l5+28(FP),G
A	l6+32(FP),F
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn26367(SB)
C	m+0(FP),L
A	40(L),L;V	L,ak;aj:
d(Z)
ak:
d(Z)

TEXT ·Fn27222(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),L;C	·_consts+1776(SB),P;H	I,P,P;D	P,P;A(L)(P),P;M	P,a1;C$1,I;C$8,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn38024(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;C	·_consts+1776(SB),J
A	l0+8(FP),L
H	L,J,J;D	J,J;Q$0,E;t	NE,E,f,P;A	P,(F)(J);V	P,a0;C	G,E;C	L,I
A	l1+12(FP),K
A	l2+16(FP),G
A	l4+24(FP),J
C	F,L
A	l3+20(FP),F
R	a1;a0:C$334644,J;H	J,L,I;C	G,E;C$2,K;C$8423558,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
C	m+0(FP),E
A	40(E),J;M	J,a8;C	32(E),L
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
A	l4+24(FP),J
a1:V	G,a3;V	F,a3;C$16,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;M	E,a2;C	K,E
A	l0+8(FP),I
C	G,L;R	a3;a2:A	E,84a;D	E,F
A	l1+12(FP),J
A	J,(G)(F);H$4,E,G;D	G,G;C	G,88a;C	K,E
A	l3+20(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;C	88a,F;A	E,(G)(F);M	E,a4;C	K,E;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),L
A	l0+8(FP),I
a3:C	f,K;R	a5;a4:C	G,96a;C	E,I
A	l3+20(FP),G
C	K,E
A	l2+16(FP),K
C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	84a,E;H$12,E,F;D	F,F
A	l4+24(FP),J
C	96a,G;A	J,(G)(F);H$8,E,F;D	F,F
A	l3+20(FP),J
A	J,(G)(F)
C	m+0(FP),E
A	l0+8(FP),I
A	84a,K;C	G,L;a5:A	K,80a;M	K,a6;C$334644,J;H	J,I,I;C$2,K;C$9142593,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
C	m+0(FP),E
A	40(E),J;M	J,a8;C	32(E),L
A	l0+8(FP),I
a6:C	·_consts+1776(SB),G;H	I,G,G;D	G,G;A(L)(G),G;H$4,G,F;D	F,F;A(L)(F),I;D	G,G;A(L)(G),G;AR$2,G,G;H$4,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn38025(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;M	E,aa;A	E,76a;A	80a,I;V	I,a7;H$4,I,K;D	K,K;A(F)(K),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),G
a7:
A	l0+8(FP),J
C$334644,L;H	L,J,I;C	G,E;C$2,K;C$8423529,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
C	m+0(FP),J
A	40(J),L;V	L,a9;a8:
d(Z)
a9:C	32(J),F;A	76a,E;aa:C	·_consts+1776(SB),I
A	l0+8(FP),K
H	K,I,I;D	I,I;A(F)(I),I;H$4,I,K;D	K,K;A	E,(F)(K);D	I,I;A(F)(I),K;H$1,K,G;A	G,(F)(I);H	K<<2,E,E;D	E,E;A	80a,I;A	I,(F)(E)
d(Z)

TEXT ·Fn27522(SB),$64-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H$447,I,L;D	L,L;c(J)(L),L;M	L,a3;H$444,I,L;D	L,L;c(J)(L),L;M	L,a3;D	K,L;A(J)(L),L;C	·_consts+1704(SB),P;H	I,P,P;D	P,P;A(J)(P),P;H$32,P,T;D	T,T;A(J)(T),T;X$1,T,T;H$4,K,W;D	W,W;A(J)(W),W;s	L,T,U;s	T,W,T;AF	T,U,T;M	T,a0;C	·_consts+1784(SB),T;H	T,K,T;D	T,T;A	f,(J)(T);a0:M	F,a3;H$28,P,F;D	F,F;c(J)(F),F;Q$15,F;g	a1;AH$4,W,$1,F;AH$3,L,$29,P;s$2,P,P;AF	F,P,F;R	a2;a1:C	f,F;a2:H	K,F,F;C	·_consts+1784(SB),P;H	F,P,P;D	P,P;c(J)(P),P;AO$0,P,a3
C	E,m+0(FP)
A	G,l2+16(FP)
A	F,48a;H$504,I,P;D	P,P;A(J)(P),P;H$512,I,T;D	T,T;A(J)(T),T;s$1073741808,L,L;Ad	L,T,L;H	L<<2,P,L;s$1073741808,W,P;H	P<<2,L,L;D	L,L;A(J)(L),L;H$155,L,L;D	L,L;u(J)(L),L;C	·_consts+1792(SB),P;H	I,P,P;D	P,P;A	L,44a;A(J)(P),P;R	a5;a3:
d(Z)
a4:SBFIZ$1,L,$15,F;Am$12,F,$20,F;D	F,F;X$1,P,J;A	J,52a;A	J,J;s$31,J,J;Ag	J,F,F;s$1,F,K;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn27487(SB)
C	m+0(FP),E
C	32(E),J
A	l2+16(FP),G
A	48a,F;A	44a,L;A	52a,P;a5:Q$0,P;AL	a4;C	·_consts+1784(SB),E;H	F,E,E;D	E,E;C$1,I;k	I,(J)(E);R	a3

TEXT ·Fn27577(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),L;H$12,I,P;D	P,P;A(L)(P),P;X	F,P,P;w	·_consts+1800(SB),(T,W);H	G,T,T;D	T,T;c(L)(T),T;H$16,I,I;D	I,I;A(L)(I),I;X	J,I,U;H	G,W,G;D	G,G;c(L)(G),G;Aj	F,K,I,K;H	J,K,K;Q	P,T;t	GT,P,T,F;Q$0,F;t	GT,F,f,F;Q	U,G;t	GT,U,G,G;Q$0,G;t	GT,G,f,G;C	f,E;C$8,J;R	a1;a0:H	P,I,K;H$1,E,E;C	T,G;a1:Q	F,E;l	a4;C	K,P;C	G,T;R	a3;a2:s$255,J,W;D	K,U;c(L)(U),U;X$1,G,G;H$1,K,K;Q	W,U;t	HI,W,U,J;a3:M	G,a2;R	a0;a4:s$255,J,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn2775(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),K;A	K,64a;X$16,K,K;A	K,80a;A	K,80(E);C E,8a;A I,16a;O ·gcasmFwdFn13540(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;C	32(K),G
A	l1+12(FP),F
D	F,F;C$1,J;A	J,(G)(F);C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn13279(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;A	E,72a
A	l0+8(FP),G
X$16,G,I;A	I,76a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn31602(SB);A 24a,E;M	E,a0
C	m+0(FP),E
C	32(E),K;C$1,F;R	a4;a0:SCVTFWD	E,F1;AJ	F1,88a
C	m+0(FP),E
AJ$(10.0),F0;C E,8a;AJ F0,16a;O ·gcasmFwdFn37884(SB);AJ 24a,F0;AJ	88a,F1;FDIVD	F0,F1,F1;AJ	·gcf64_3eb0c6f7a0b5ed8d(SB),F2;Aq	F2,F1,F1;FCMPD$(0.0),F1;AT	a2;AJ	·gcf64_41f0000000000000(SB),F0;FCMPD	F1,F0;AQ	a1;C$-1,K;R	a3;a1:FCVTZSD	F1,K;R	a3;a2:C	f,K;a3:
C	m+0(FP),E
C	32(E),G;H$1,K,F;C	G,K;a4:A	76a,G;D	G,J;A(K)(J),J;M	J,a5;C	f,K;R	a6;a5:
A	l0+8(FP),J
X$8,J,J;D	J,J;A(K)(J),K;Q$1,K;C$-1,K;C$1,J;t	EQ,K,J,K;a6:D	K,K;H	K>>31,F,K;A	K,68a;H$28,K,K;s$-8,K,I;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;A	E,84a;C	32(K),F;H$16,E,J;D	J,J;C	J,96a;A	68a,L;A	L,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);H$20,E,I;C	K,E;C$10,K;A	76a,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14169(SB)
C	m+0(FP),E
A	40(E),F;M	F,a9;C	32(E),J;C	96a,L;A(J)(L),P;A	84a,T;H	T,P,W;H$19,W,U;D	U,U;c(J)(U),U;M	U,a7;X$1,P,P;A	P,(J)(L);R	a8;a7:H$20,W,L;D	L,L;k	f,(J)(L);a8:A	64a,L;X$8,L,L;D	L,L;C$262,P;A	P,(J)(L);A	80a,F;D	F,L;A	T,(J)(L);A	72a,I;C$8771525,K;C$3,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13293(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;V	L,aa;a9:C	f,E
A E,r0+16(FP)
d(Z)
aa:A	64a,I;A	I,80(J);A	72a,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn28617(SB),$16-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),E;C	·_consts+1816(SB),K;H	I,K,K;D	K,K;A(E)(K),K;V	K,a0;C	f,K;C	f,G;R	a3;a0:C	·_consts+1840(SB),K;H	I,K,K;D	K,K;A	f,(E)(K);C	f,K;a1:C	·_consts+1848(SB),G;H	I,G,I;D	I,I;k	K,(E)(I)
d(Z)
a2:X	L,G,G;H$1,K,K;a3:C	·_consts+1824(SB),F;H	I,F,F;D	F,F;A(E)(F),F;Q	F,K;AG	a6;H	G<<2,I,F;C$49924,J;H	F,J,F;C	f,J;C	f,L;R	a5;a4:C	·_consts+1824(SB),T;H	I,T,T;D	T,T;A(E)(T),T;D	F,W;H	L,P,P;A	P,P;s$31,P,P;C$-1,U;AR	P,U,P;A	P,P;X	K,T,T;A	T,T;s$31,T,T;AR	T,U,T;A	T,T;MVN	T,T;AR$8,T,T;ORN	P,T,P;A	P,(E)(W);X$1,L,L;H$4,F,F;H$1,J,J;a5:C	·_consts+1832(SB),P;H	I,P,P;D	P,P;A(E)(P),P;Q	P,J;AZ	a4;R	a2;a6:C$1,K;R	a1

TEXT ·Fn2902(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$16,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$20,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	F,128a;A	U,84a;A	Y,88a;H$24,I,F;A	F,72a;H	I,U,F;H$24,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
A	l0+8(FP),F
H$36,F,J;D	J,J;C	128a,L;A(L)(J),J;H$28,F,P;D	P,P;A(L)(P),P;H$32,F,T;D	T,T;A(L)(T),T;A	72a,W;D	W,W;A(L)(W),W;D	F,U;C	U,120a;A(L)(U),Y;H$4,F,j;D	j,j;C	j,112a;A(L)(j),n;A	n,64a;H$12,F,r;D	r,r;C	r,104a;A(L)(r),AK;H	W,Y,AC;H$40,F,AP;D	AP,AP;A(L)(AP),AP;H	P,AK,AN;H	J,n,AY;H$56,F,Af;D	Af,Af;A(L)(Af),Af;H$52,F,Ak;D	Ak,Ak;A(L)(Ak),Ak;H$48,F,Al;D	Al,Al;A(L)(Al),Al;H$44,F,AB;D	AB,AB;A(L)(AB),AB;H$72,F,Ac;D	Ac,Ac;A(L)(Ac),Ac;H$68,F,q;D	q,q;A(L)(q),q;H$64,F,Z;D	Z,Z;A(L)(Z),Z;H$60,F,E;D	E,E;A(L)(E),E;H$84,F,I;D	I,I;A(L)(I),I;H$80,F,K;D	K,K;A(L)(K),K;H$76,F,G;D	G,G;A(L)(G),G;H$8,F,F;D	F,F;C	F,96a;A(L)(F),j;y	AK,j,F;s	F,n,F;y	AK,F,F;H	F,AC,F;y	n,j,AC;H	T,j,r;A	84a,L;y$127,L,L;A	L,92a;AE$29,F,F;s	F,AC,AC;y	AC,j,AC;H	AN,AC,AC;y	F,n,AN;H	F,AP,L;AE$25,AC,AC;s	AC,AN,AN;y	AN,n,AN;H	r,AN,r;y	F,AC,AN;H	AC,AB,U;AE$21,r,r;s	AN,r,AN;y	F,AN,F;H	F,AY,F;y	AC,r,AN;H	r,Al,AY;AE$13,F,F;s	AN,F,AN;y	AC,AN,AC;H	AC,L,L;y	r,F,AC;H	F,Ak,AN;AE$29,L,L;s	L,AC,AC;y	AC,r,r;H	r,U,U;y	L,F,r;H	L,Af,AC;AE$25,U,U;s	U,r,r;y	r,F,F;H	F,AY,F;y	L,U,r;H	U,E,AY;AE$21,F,F;s	F,r,r;y	L,r,L;H	L,AN,L;y	U,F,r;H	F,Z,AN;AE$13,L,L;s	L,r,r;y	r,U,U;H	U,AC,U;y	F,L,r;H	L,q,AC;AE$29,U,U;s	U,r,r;y	r,F,F;H	F,AY,F;y	U,L,r;H	U,Ac,AY;AE$25,F,F;s	r,F,r;y	L,r,L;H	L,AN,L;y	U,F,r;H	F,G,AN;AE$21,L,L;s	L,r,r;y	U,r,U;H	U,AC,U;y	F,L,r;H	L,K,AC;AE$13,U,U;s	U,r,r;y	r,F,F;H	F,AY,F;y	L,U,r;H	U,I,AY;AE$29,F,F;s	F,r,r;y	r,L,L;H	L,AN,L;y	F,U,r;H	F,W,AN;AE$25,L,L;s	r,L,r;y	U,r,U;H	U,AC,U;y	F,L,r;H	L,AP,AC;AE$21,U,U;s	U,r,r;y	F,r,F;H	F,AY,F;AF	L,U,r;s	L,U,L;H	U,Af,AY;AE$13,F,F;s	F,r,r;AF	r,L,L;H	L,AN,L;C$1518500249,r;H	r,L,L;AF	U,F,AN;s	U,F,U;H	F,Ac,n;AE$29,L,L;s	L,AN,AN;AF	AN,U,U;H	U,AC,U;H	r,U,U;AF	L,F,AC;s	L,F,F;H	L,P,AN;AE$27,U,U;s	U,AC,AC;AF	AC,F,F;H	F,AY,F;H	r,F,F;AF	L,U,AC;s	L,U,L;H	U,AB,AY;AE$23,F,F;s	F,AC,AC;AF	L,AC,L;H	L,n,L;H	r,L,L;AF	U,F,n;s	F,U,U;H	F,E,AC;AE$19,L,L;s	n,L,n;AF	n,U,U;H	U,AN,U;H	r,U,U;AF	F,L,n;s	F,L,F;H	L,G,AN;AE$29,U,U;s	n,U,n;AF	n,F,F;H	F,AY,F;H	r,F,F;AF	U,L,n;s	U,L,L;H	U,T,AY;AE$27,F,F;s	F,n,n;AF	n,L,L;H	L,AC,L;H	r,L,L;AF	U,F,n;s	U,F,U;H	F,Al,AC;AE$23,L,L;s	L,n,n;AF	U,n,U;H	U,AN,U;H	r,U,U;AF	L,F,n;s	L,F,F;H	L,Z,AN;AE$19,U,U;s	U,n,n;AF	n,F,F;H	F,AY,F;H	r,F,F;AF	L,U,n;s	L,U,L;H	U,K,AY;AE$29,F,F;s	F,n,n;AF	n,L,L;H	L,AC,L;H	r,L,L;AF	F,U,n;s	F,U,U;H	F,J,AC;AE$27,L,L;s	L,n,n;AF	n,U,U;H	U,AN,U;H	r,U,U;AF	F,L,n;s	F,L,F;H	L,Ak,AN;AE$23,U,U;s	U,n,n;AF	F,n,F;H	F,AY,F;H	r,F,F;AF	U,L,n;s	U,L,L;H	U,q,AY;AE$19,F,F;s	F,n,n;AF	n,L,L;H	L,AC,L;H	r,L,L;AF	U,F,n;s	U,F,U;H	F,I,AC;AE$29,L,L;s	L,n,n;AF	n,U,U;H	U,AN,U;H	r,U,U;AF	L,F,n;s	L,F,F;H	L,W,W;AE$27,U,U;s	U,n,n;AF	n,F,F;H	F,AY,F;H	r,F,F;AF	L,U,n;s	L,U,L;H	U,Af,AN;AE$23,F,F;s	F,n,n;AF	L,n,L;H	L,AC,L;H	r,L,L;H	F,AP,n;AE$19,L,L;y	F,L,F;y	F,U,U;H	U,W,W;C$1859775393,U;H	U,W,W;H	L,Ac,AC;AE$29,W,W;y	F,W,F;H	F,AN,F;H	U,F,F;y	L,W,L;H	W,T,T;AE$23,F,F;y	L,F,L;H	L,n,L;H	U,L,L;y	F,W,W;H	F,Z,n;AE$21,L,L;y	L,W,W;H	W,AC,W;H	U,W,W;y	F,L,F;H	L,Al,AC;AE$17,W,W;y	F,W,F;H	F,T,F;H	U,F,F;y	L,W,L;H	W,K,T;AE$29,F,F;y	F,L,L;H	L,n,L;H	U,L,L;y	W,F,W;H	F,P,P;AE$23,L,L;y	W,L,W;H	W,AC,W;H	U,W,W;y	F,L,F;H	L,E,n;AE$21,W,W;y	W,F,F;H	F,T,F;H	U,F,F;y	L,W,L;H	W,AB,T;AE$17,F,F;y	L,F,L;H	L,P,L;H	U,L,L;y	W,F,P;H	F,G,W;AE$29,L,L;y	L,P,P;H	P,n,P;H	U,P,P;y	F,L,F;H	L,J,J;AE$23,P,P;y	P,F,F;H	F,T,F;H	U,F,F;y	L,P,L;H	P,q,T;AE$21,F,F;y	F,L,L;H	L,W,L;H	U,L,L;y	P,F,P;H	F,Ak,W;AE$17,L,L;y	P,L,P;H	P,J,J;H	U,J,J;y	F,L,F;H	L,I,P;AE$29,J,J;H	J,Y,Y;y	J,F,F;H	F,T,F;H	U,F,F;y	L,J,L;AE$23,F,F;H	F,AK,T;y	F,L,L;H	L,W,L;H	U,L,L;y	J,F,F;AE$21,L,J;H	J,j,L;y	J,F,F;H	F,P,F;H	U,F,F;AE$17,F,F;A	64a,J;H	F,J,F;C	120a,J;C	128a,P;A	Y,(P)(J);C	104a,W;A	T,(P)(W);C	96a,T;A	L,(P)(T);C	112a,L;A	F,(P)(L)
A	l2+16(FP),F
A	92a,Y;Q	Y,F;AW	a0
A	l1+12(FP),j
A	88a,Y;R	a6;a0:A	88a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$24,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	F,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	T,P;C	96a,T
A	l1+12(FP),j
A	80a,Y;a6:H	j,Y,n;H$12,n,AK;D	AK,AK;A(P)(AK),AK;H$4,n,AC;D	AC,AC;A(P)(AC),AC;H$8,n,AP;D	AP,AP;A(P)(AP),AP;D	n,AN;A(P)(AN),AN;A(P)(J),AY;A	AY,68a;A(P)(L),Af;A(P)(W),Ak;A	Ak,76a;A(P)(T),Al;H	AN,AY,AB;y	Ak,Al,Ac;s	Ac,Af,Ac;y	Ak,Ac,Ac;H	Ac,AB,AB;H$16,n,Ac;D	Ac,Ac;A(P)(Ac),Ac;H	AC,Ak,q;y	Af,Al,Z;H	AP,Al,E;H	AK,Af,I;H$32,n,K;D	K,K;A(P)(K),K;H$28,n,G;D	G,G;A(P)(G),G;H$24,n,j;D	j,j;A(P)(j),j;H$20,n,F;D	F,F;A(P)(F),F;H$48,n,L;D	L,L;A(P)(L),L;H$44,n,T;D	T,T;A(P)(T),T;H$40,n,W;D	W,W;A(P)(W),W;H$36,n,J;D	J,J;A(P)(J),J;H$60,n,Ak;D	Ak,Ak;A(P)(Ak),Ak;H$56,n,AY;D	AY,AY;A(P)(AY),AY;H$52,n,n;D	n,n;A(P)(n),n;H$64,Y,P;A	P,80a;H$127,Y,Y;A	Y,92a;AE$29,AB,AB;s	AB,Z,Z;y	Z,Al,Z;H	q,Z,q;y	AB,Af,Z;H	AB,Ac,P;AE$25,q,q;s	q,Z,Z;y	Z,Af,Z;H	E,Z,Z;y	AB,q,E;H	q,F,Y;AE$21,Z,Z;s	E,Z,E;y	AB,E,AB;H	AB,I,AB;y	q,Z,E;H	Z,j,I;AE$13,AB,AB;s	E,AB,E;y	q,E,q;H	q,P,P;y	Z,AB,q;H	AB,G,E;AE$29,P,P;s	P,q,q;y	q,Z,q;H	q,Y,Y;y	P,AB,q;H	P,K,Z;AE$25,Y,Y;s	Y,q,q;y	q,AB,AB;H	AB,I,AB;y	P,Y,q;H	Y,J,I;AE$21,AB,AB;s	AB,q,q;y	P,q,P;H	P,E,P;y	Y,AB,q;H	AB,W,E;AE$13,P,P;s	P,q,q;y	q,Y,Y;H	Y,Z,Y;y	AB,P,q;H	P,T,Z;AE$29,Y,Y;s	Y,q,q;y	q,AB,AB;H	AB,I,AB;y	Y,P,q;H	Y,L,I;AE$25,AB,AB;s	q,AB,q;y	P,q,P;H	P,E,P;y	Y,AB,q;H	AB,n,E;AE$21,P,P;s	P,q,q;y	Y,q,Y;H	Y,Z,Y;y	AB,P,q;H	P,AY,Z;AE$13,Y,Y;s	Y,q,q;y	q,AB,AB;H	AB,I,AB;y	P,Y,q;H	Y,Ak,I;AE$29,AB,AB;s	AB,q,q;y	q,P,P;H	P,E,P;y	AB,Y,q;H	AB,AN,E;AE$25,P,P;s	q,P,q;y	Y,q,Y;H	Y,Z,Y;y	AB,P,q;H	P,Ac,Z;AE$21,Y,Y;s	Y,q,q;y	AB,q,AB;H	AB,I,AB;AF	P,Y,q;s	P,Y,P;H	Y,K,I;AE$13,AB,AB;s	AB,q,q;AF	q,P,P;H	P,E,P;H	r,P,P;AF	Y,AB,q;s	Y,AB,Y;H	AB,L,E;AE$29,P,P;s	P,q,q;AF	q,Y,Y;H	Y,Z,Y;H	r,Y,Y;AF	P,AB,q;s	P,AB,AB;H	P,AC,Z;AE$27,Y,Y;s	Y,q,q;AF	q,AB,AB;H	AB,I,AB;H	r,AB,AB;AF	P,Y,q;s	P,Y,P;H	Y,F,I;AE$23,AB,AB;s	AB,q,q;AF	P,q,P;H	P,E,P;H	r,P,P;AF	Y,AB,q;s	AB,Y,Y;H	AB,J,E;AE$19,P,P;s	q,P,q;AF	q,Y,Y;H	Y,Z,Y;H	r,Y,Y;AF	AB,P,q;s	AB,P,AB;H	P,n,Z;AE$29,Y,Y;s	q,Y,q;AF	q,AB,AB;H	AB,I,AB;H	r,AB,AB;AF	Y,P,q;s	Y,P,P;H	Y,AP,I;AE$27,AB,AB;s	AB,q,q;AF	q,P,P;H	P,E,P;H	r,P,P;AF	Y,AB,q;s	Y,AB,Y;H	AB,j,E;AE$23,P,P;s	P,q,q;AF	Y,q,Y;H	Y,Z,Y;H	r,Y,Y;AF	P,AB,q;s	P,AB,AB;H	P,W,Z;AE$19,Y,Y;s	Y,q,q;AF	q,AB,AB;H	AB,I,AB;H	r,AB,AB;AF	P,Y,q;s	P,Y,P;H	Y,AY,I;AE$29,AB,AB;s	AB,q,q;AF	q,P,P;H	P,E,P;H	r,P,P;AF	AB,Y,q;s	AB,Y,Y;H	AB,AK,E;AE$27,P,P;s	P,q,q;AF	q,Y,Y;H	Y,Z,Y;H	r,Y,Y;AF	AB,P,q;s	AB,P,AB;H	P,G,Z;AE$23,Y,Y;s	Y,q,q;AF	AB,q,AB;H	AB,I,AB;H	r,AB,AB;AF	Y,P,q;s	Y,P,P;H	Y,T,I;AE$19,AB,AB;s	AB,q,q;AF	q,P,P;H	P,E,P;H	r,P,P;AF	Y,AB,q;s	Y,AB,Y;H	AB,Ak,E;AE$29,P,P;s	P,q,q;AF	q,Y,Y;H	Y,Z,Y;H	r,Y,Y;AF	P,AB,q;s	P,AB,AB;H	P,AN,AN;AE$27,Y,Y;s	Y,q,q;AF	q,AB,AB;H	AB,I,AB;H	r,AB,AB;AF	P,Y,q;s	P,Y,P;H	Y,K,Z;AE$23,AB,AB;s	AB,q,q;AF	P,q,P;H	P,E,P;H	r,P,P;H	AB,Ac,Ac;AE$19,P,P;y	AB,P,AB;y	AB,Y,Y;H	Y,AN,Y;H	U,Y,Y;H	P,L,L;AE$29,Y,Y;y	AB,Y,AN;H	AN,Z,AN;H	U,AN,AN;y	P,Y,P;H	Y,AP,AP;AE$23,AN,AN;y	P,AN,P;H	P,Ac,P;H	U,P,P;y	AN,Y,Y;H	AN,W,W;AE$21,P,P;y	P,Y,Y;H	Y,L,L;H	U,L,L;y	AN,P,Y;H	P,j,j;AE$17,L,L;y	Y,L,Y;H	Y,AP,Y;H	U,Y,Y;y	P,L,P;H	L,AY,AP;AE$29,Y,Y;y	Y,P,P;H	P,W,P;H	U,P,P;y	L,Y,L;H	Y,AC,W;AE$23,P,P;y	L,P,L;H	L,j,L;H	U,L,L;y	Y,P,Y;H	P,J,J;AE$21,L,L;y	L,Y,Y;H	Y,AP,Y;H	U,Y,Y;y	P,L,P;H	L,F,F;AE$17,Y,Y;y	P,Y,P;H	P,W,P;H	U,P,P;y	L,Y,L;H	Y,n,W;AE$29,P,P;y	P,L,L;H	L,J,J;H	U,J,J;y	Y,P,L;H	P,AK,Y;AE$23,J,J;y	J,L,L;H	L,F,F;H	U,F,F;y	P,J,L;H	J,T,P;AE$21,F,F;y	F,L,L;H	L,W,L;H	U,L,L;y	J,F,J;H	F,G,T;AE$17,L,L;y	J,L,J;H	J,Y,J;H	U,J,J;y	F,L,F;H	L,Ak,W;AE$29,J,J;A	68a,Y;H	J,Y,Y;y	J,F,F;H	F,P,F;H	U,F,F;y	L,J,L;AE$23,F,F;A	76a,P;H	F,P,P;y	F,L,L;H	L,T,L;H	U,L,L;y	J,F,F;AE$21,L,J;H	J,Al,L;y	J,F,F;H	F,W,F;H	U,F,F;AE$17,F,F;H	F,Af,F;C	120a,J;C	128a,T;A	Y,(T)(J);C	104a,W;A	P,(T)(W);C	96a,P;A	L,(T)(P);C	112a,L;A	F,(T)(L)
A	l2+16(FP),F
A	92a,Y;Q	Y,F;AQ	a5;A	80a,E;R	a4

TEXT ·Fn29198(SB),$16-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H$24,G,L;D	L,L;H$16,G,P;D	P,P;H$8,G,T;D	T,T;D	G,G;X	K<<3,I,I;A	80(E),E;AJ(J)(L),F1;AJ(J)(P),F2;AJ(J)(T),F3;AJ(J)(G),F4;H$16,I,I;C	f,G;R	a1;a0:D	I,L;AJ(J)(L),F5;X$8,I,L;D	L,L;AJ(J)(L),F6;X$24,I,L;D	L,L;AJ(J)(L),F7;X$16,I,L;D	L,L;AJ(J)(L),F8;H	G,E,L;X$32,L,L;D	L,L;An	F1,F5,F5;An	F2,F6,F6;An	F4,F7,F7;An	F3,F8,F8;Aq	F7,F8,F7;Aq	F7,F6,F6;Aq	F6,F5,F5;AJ	F5,(J)(L);H	K<<3,I,I;H$8,G,G;a1:Q$32,G;g	a0;X$32,E,I;H$24,F,K;D	K,K;AJ(J)(K),F1;X$8,E,K;D	K,K;AJ(J)(K),F2;H$16,F,K;D	K,K;AJ(J)(K),F3;X$16,E,K;D	K,K;AJ(J)(K),F4;D	F,K;AJ(J)(K),F5;D	I,I;AJ(J)(I),F6;H$8,F,I;D	I,I;AJ(J)(I),F7;X$24,E,E;D	E,E;AJ(J)(E),F8;An	F1,F2,F1;An	F3,F4,F2;An	F5,F6,F3;An	F7,F8,F4;Aq	F3,F4,F3;Aq	F3,F2,F2;Aq	F2,F1,F0
AJ F0,r0+24(FP)
d(Z)

TEXT ·Fn2922(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$16,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$20,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$24,I,F;A	F,72a;H	I,U,F;H$24,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2923(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$24,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn2923(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn2926(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$20,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$24,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$28,I,F;A	F,72a;H	I,U,F;H$28,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2927(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$28,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn2927(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn2930(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$32,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$36,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$40,I,F;A	F,72a;H	I,U,F;H$40,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2931(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$40,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn2931(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn29313(SB),$16-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),E;H$155,K,J;D	J,J;u(E)(J),J;H$2,K,L;D	L,L;c(E)(L),L;AH$4,J,$2,J;X$21,L,L;s$255,L,L;H$16,K,P;D	P,P;k(E)(P),P;H$17,K,K;D	K,K;k(E)(K),K;Q$2,L;AA	LO,L;H	L,J,J;Q$0,K;AT	a0;Q$5,P;AA	LT,L;Q$5,K;AA	HS,T;AM	T,L;g	a3;C$-9,L;R	a7;a0:H$40,G,K;D	K,K;c(E)(K),K;Q	J,K;AW	a1;H	J<<3,G,K;R	a2;a1:H	P<<2,G,G;H$44,G,K;a2:D	K,K;A(E)(K),K;D	I,I;A	K,(E)(I)
d(Z)
a3:V	F,a4;C$4,K;R	a5;a4:C	f,K;a5:H	J<<3,G,G;H	G,K,K;R	a2;a6:H$1,L,L;a7:V	L,a3;C	·_consts+1856(SB),T;H	L,T,T;D	T,T;c(E)(T),T;s$255,P,W;Q	W,T;g	a6;C	·_consts+1864(SB),T;H	L,T,T;D	T,T;c(E)(T),T;s$255,K,W;Q	W,T;g	a6;R	a3

TEXT ·Fn29317(SB),$16-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
C	32(E),E;V	F,a0;D	F,P;C	f,(E)(P);a0:Q$0,J;t	GT,J,f,J;Q$1,L;C$1,P;t	LE,P,L,L;C	f,P;R	a2;a1:H$1,P,P;a2:Q	J,P;l	a7;H	P<<2,I,T;H$2,T,W;D	W,W;AD(E)(W),U;H$2,K,Y;D	Y,Y;AD(E)(Y),Y;X	Y,U,U;D	T,T;AD(E)(T),Y;D	K,j;AD(E)(j),j;X	j,Y,Y;H	G,P,j;D	j,j;k	f,(E)(j);Ad	U,U,U;H$4,K,n;Aj	Y,U,Y,U;C$1,Y;R	a4;a3:H$4,n,n;H$1,Y,Y;C	r,U;a4:Q	L,Y;l	a6;AD(E)(W),r;H$2,n,AK;D	AK,AK;AD(E)(AK),AK;X	AK,r,r;AD(E)(T),AK;D	n,AC;AD(E)(AC),AC;X	AC,AK,AK;Ad	r,r,r;Aj	AK,r,AK,r;Q	r,U;AT	a5;k	Y,(E)(j);R	a3;a5:C	U,r;R	a3;a6:V	F,a1;D	F,T;C(E)(T),W;A	U,U;H	U,W,W;C	W,(E)(T);R	a1;a7:
d(Z)

TEXT ·Fn29320(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H$49,I,L;D	L,L;c(J)(L),L;D	F,F;X$4,K,P;A	P,(J)(F);D	G,G;A	f,(J)(G);H$32,I,I;Q$1,L;C$1,P;t	LS,P,L,L;X$1,L,L;C	f,E;C	f,T;R	a1;a0:X$1,L,L;Q	I,E;t	LT,I,E,E;C	W,I;a1:V	L,a2;H$2,I,W;D	W,U;u(J)(U),U;D	I,I;u(J)(I),I;X	I,U,I;A	I,U;y	U->31,I,I;X	U->31,I,I;A	K,U;s$31,U,U;AR	U,P,U;X	I,U,U;Q	U,I;t	LT,I,U,I;M	I,a0;H$1,T,T;A	T,(J)(G);R	a0;a2:Q$0,E;AT	a3;CLZW	E,I;H$32,I,I;C$64,K;X	I,K,I;R	a4;a3:C	f,I;a4:A(J)(F),K;Q	K,I;t	GT,I,K,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn29325(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A l6+32(FP),P
C	32(E),E;C$1336,T;Aj	K,G,T,T;H$24,T,W;D	W,W;A(E)(W),U;H$4092,G,Y;D	Y,Y;H$4084,G,G;D	G,G;C	·_consts+1872(SB),j;H	I,j,j;D	j,j;c(E)(j),j;H$20,T,T;D	T,T;A(E)(T),n;D	j,r;s$31,n,n;Ag	n,r,n;D	F,F;s$31,U,U;D	J,J;A(E)(Y),Y;A(E)(G),G;Q$4,n;C$2,r;t	LO,r,f,AK;Q$0,K;t	NE,AK,f,AK;H	AK,n,n;A	n,(E)(F);C	·_consts+1880(SB),F;H	I,F,I;D	I,I;c(E)(I),I;D	I,F;Ag	U,F,F;Q$4,F;t	LO,r,f,U;Q$0,K;t	NE,U,f,K;H	K,F,F;A	F,(E)(J);V	L,a0;A(E)(W),F;D	L,J;C	Y,L;s	L->31,Y,L;A	L,L;H	L->3,I,I;A	I,I;s$31,F,F;ASR	F,I,I;H	K,I,I;A	I,(E)(J);a0:V	P,a1;A(E)(T),I;D	P,K;C	G,F;s	F->31,G,G;A	G,G;H	G->3,j,G;A	G,G;s$31,I,I;ASR	I,G,I;H	AK,I,I;A	I,(E)(K);a1:
d(Z)

TEXT ·Fn2934(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$40,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$44,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$48,I,F;A	F,72a;H	I,U,F;H$48,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2935(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$48,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn2935(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn2938(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$32,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$36,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$40,I,F;A	F,72a;H	I,U,F;H$40,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn2939(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$40,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn2939(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn29407(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),L;X$288,L,P;C	32(E),T;A	P,80(E);V	K,a7
C	E,m+0(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
A	L,64a;A	P,80a;X$272,L,P;D	P,P;A	I,(T)(P);C	·_consts+1888(SB),P;H	J<<2,P,J;D	J,J;A(T)(J),J;X$268,L,P;D	P,P;A	J,(T)(P);X$256,L,I;A	I,84a;X$272,L,F;C$256,K;C$8609615,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37958(SB);A 32a,E
C	m+0(FP),E
A	40(E),J;M	J,a5;A	84a,I;C$9154951,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37934(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;M	E,a0;C	G,E;A	64a,L;R	a7;a0:A	E,76a;C	32(G),F;C	f,I
A	l2+16(FP),K
R	a2;a1:H$1,L,I;A	68a,L;H$4,L,K;A	76a,E
C	m+0(FP),G
C	J,F;a2:
A	l3+20(FP),J
Q	I,J;l	a4;A	I,72a;A	K,68a;D	K,J;FMOVS(F)(J),F0;A	80a,J;D	J,L;FCVTSD	F0,F0;AJ	F0,(F)(L);C	E,I;C$8868883,K;C	G,E;C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37939(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a5
A	l3+20(FP),F
X$1,F,J;A	72a,L;Q	J,L;AZ	a3;C	32(E),J;R	a1;a3:C$44,I;A	76a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37942(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a5;C	32(E),J
A	l3+20(FP),F
A	72a,L;R	a1;a4:C$10,I;C	E,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn37942(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a5;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn37923(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:
d(Z)
a6:C	K,E;A	64a,L;a7:A	L,80(E)
d(Z)

TEXT ·Fn29709(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),P;A	80(E),T;X$16,T,W;A	W,80(E);C	·_consts+1896(SB),W;H	I,W,W;D	W,W;A(P)(W),W;M	W,a2
C	E,m+0(FP)
A	I,l0+8(FP)
A	T,88a;D	I,W;H$4,K,U;D	U,U;c(P)(U),U;C	·_consts+1904(SB),Y;H	I,Y,Y;D	Y,Y;A(P)(W),W;A	W,96a;k	U,(P)(Y);C	·_consts+1912(SB),U;H	I,U,U;D	U,U;c(P)(U),U;Ar$2,U,$8,Y;H$3016,Y,Y;R	a1;a0:C	32(P),j;A	92a,n;A	96a,W;H	W,n,r;D	r,r;A	E,(j)(r);A	100a,r;H$1,r,U;H$4,n,Y;C	P,E
A	l0+8(FP),I
A	88a,T;C	j,P;a1:C	·_consts+1920(SB),j;H	W,j,j;D	j,j;A(P)(j),j;Q	j,U;AS	a2;A	U,100a;A	Y,92a;H	W,U,W;C	·_consts+1928(SB),Y;H	W,Y,Y;D	Y,Y;c(P)(Y),Y;C	·_consts+1904(SB),j;H	I,j,j;D	j,j;k	Y,(P)(j);H$256,W,W;D	W,W;c(P)(W),W;C	·_consts+1936(SB),Y;H	I,Y,Y;D	Y,Y;X$4,T,J;X$8,T,L;Q$3,W;AA	NE,T;Q$6,W;AA	NE,W;s	W,T,T;A	T,(P)(Y);w	·_consts+1944(SB),(T,W);H	I,T,T;D	T,T;A(P)(T),K;H	I,W,T;D	T,T;A(P)(T),G;C	U,F;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn29495(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a0
d(Z)
a2:A	T,80(E)
d(Z)

TEXT ·Fn29970(SB),$48-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),G;H$24,I,F;D	F,F;A(G)(F),J;Q$0,J;AL	a4;H$4,I,J;D	J,J;A(G)(J),J;M	J,a1;H$20,I,J;D	J,J;A(G)(J),J;M	J,a0;H$52,I,E;D	E,E;A(G)(E),K;H$8,I,J;D	J,J;A(G)(J),L;Ad	K,L,K;Q$0,K;AT	a5;H$76,I,K;D	K,K;A(G)(K),L;C	f,P;C	f,T;R	a9;a0:C$28238756,K;R	a2;a1:C$28238752,K;a2:D	K,J;A(G)(J),G;w	56(E),(J,L);v	L,G;AG	a7;H	G<<4,J,G;w(G),(G,q);C	Ty7(SB),J;v	J,G;g	a6
C	E,m+0(FP)
A	I,l0+8(FP)
C	F,32a;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),G
A	l0+8(FP),I
C	32a,F;R	a5;a3:
d(Z)
a4:
d(Z)
a5:A(G)(F),E;H$28,I,K;D	K,K;A(G)(K),K;H	E,K,E;A	E,(G)(F);H$72,I,E;D	E,E;A(G)(E),E;H$68,I,K;D	K,K;A(G)(K),F;H	F,E,E;A	E,(G)(K);H$64,I,E;D	E,E;A(G)(E),I;H$1,I,I;A	I,(G)(E);R	a4;a6:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:H$4,P,P;a9:H$68,I,W;D	W,W;A(G)(W),W;H	L,P,L;D	L,L;A(G)(L),L;H	W,T,W;D	W,W;k	L,(G)(W);A(G)(K),L;H	P,L,W;D	W,W;A	f,(G)(W);H$1,T,T;A(G)(E),W;A(G)(J),U;Ad	W,U,W;Q	T,W;AL	a8;R	a5

TEXT ·Fn30197(SB),$16-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
k(E),AU;Q$0,F;AT	a1;C	32(E),E;Q$1,F;l	a0;C	G,J;C	I,L;C	K,P;C	f,T;R	a4;a0:C	f,F;R	a2;a1:
d(Z)
a2:H	F<<1,G,G;D	G,G;u(E)(G),J;H	F<<1,I,I;D	I,I;u(E)(I),I;H	F<<1,K,K;D	K,K;u(E)(K),K;X	K,I,I;H	J,I,I;AD	I,(E)(G);R	a1;a3:H$4,G,G;H$4,K,K;H$4,I,I;a4:D	G,W;u(E)(W),U;D	I,Y;u(E)(Y),Y;D	K,j;u(E)(j),j;X	j,Y,Y;H	U,Y,U;AD	U,(E)(W);H$2,G,W;D	W,W;u(E)(W),U;H$2,I,Y;D	Y,Y;u(E)(Y),Y;H$2,K,j;D	j,j;u(E)(j),j;X	j,Y,Y;H	U,Y,U;AD	U,(E)(W);H$2,T,T;s$2147483646,F,W;Q	T,W;g	a3;AI$0,F,a1;C	L,I;C	P,K;C	J,G;C	T,F;R	a2

TEXT ·Fn30221(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;Q$0,J;AT	a0;C	32(E),E;H$28,I,L;D	L,L;A(E)(L),L;V	L,a0;H$352,I,I;D	I,I;A(E)(I),I;H$20,I,I;D	I,I;A(E)(I),I;R	a2;a0:
d(Z)
a1:H$4,K,K;H$1,F,F;X$1,J,J;C	W,L;a2:D	K,P;A(E)(P),P;D	G,T;A(E)(T),T;H	F<<2,T,T;D	T,T;A(E)(T),T;H$3,P,P;C	L,W;R	a4;a3:X$1,L,L;H$1,T,T;H$4,P,P;a4:X$2,P,U;D	U,U;c(E)(U),U;H	U<<2,I,U;H$2048,U,U;D	U,U;A(E)(U),U;X$1,P,Y;D	Y,Y;c(E)(Y),Y;H	Y<<2,I,Y;H$1024,Y,Y;D	Y,Y;A(E)(Y),Y;D	P,j;c(E)(j),j;H	j<<2,I,j;D	j,j;A(E)(j),j;H	j,Y,Y;H	U,Y,U;AH$16,U,$16,U;D	T,Y;k	U,(E)(Y);Q$1,L;g	a3;Q$2,J;AS	a1;R	a0

TEXT ·Fn30222(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;Q$0,J;AT	a0;C	32(E),E;H$28,I,L;D	L,L;A(E)(L),L;V	L,a0;H$352,I,I;D	I,I;A(E)(I),I;H$20,I,I;D	I,I;A(E)(I),I;R	a2;a0:
d(Z)
a1:H$4,K,K;H$1,F,F;X$1,J,J;C	W,L;a2:D	K,P;A(E)(P),P;D	G,T;A(E)(T),T;H	F<<2,T,T;D	T,T;A(E)(T),T;H$1,P,P;C	L,W;R	a4;a3:X$1,L,L;H$1,T,T;H$4,P,P;a4:H$2,P,U;D	U,U;c(E)(U),U;H	U<<2,I,U;H$2048,U,U;D	U,U;A(E)(U),U;H$1,P,Y;D	Y,Y;c(E)(Y),Y;H	Y<<2,I,Y;H$1024,Y,Y;D	Y,Y;A(E)(Y),Y;D	P,j;c(E)(j),j;H	j<<2,I,j;D	j,j;A(E)(j),j;H	j,Y,Y;H	U,Y,U;AH$16,U,$16,U;D	T,Y;k	U,(E)(Y);Q$1,L;g	a3;Q$2,J;AS	a1;R	a0

TEXT ·Fn30299(SB),$16-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),E;s$3,F,J;M	J,a5;C	F,J;a0:X$1,J,J;Q$3,J;AG	a3;a1:
d(Z)
a2:X$4,F,F;H$4,K,K;H$4,G,G;a3:D	K,J;c(E)(J),J;H$328,I,L;D	L,L;A(E)(L),P;D	J,J;s$31,P,P;Ag	P,J,J;D	G,P;k	J,(E)(P);H$1,K,J;D	J,J;c(E)(J),J;A(E)(L),P;D	J,J;s$31,P,P;Ag	P,J,J;H$1,G,P;D	P,P;k	J,(E)(P);H$2,K,J;D	J,J;c(E)(J),J;A(E)(L),P;D	J,J;s$31,P,P;Ag	P,J,J;H$2,G,P;D	P,P;k	J,(E)(P);H$3,K,J;D	J,J;c(E)(J),J;A(E)(L),L;D	J,J;s$31,L,L;Ag	L,J,J;H$3,G,L;D	L,L;k	J,(E)(L);Q$4,F;g	a2;R	a1;a4:X$1,J,J;a5:D	K,L;c(E)(L),L;H$328,I,P;D	P,P;A(E)(P),P;D	L,L;s$31,P,P;Ag	P,L,L;D	G,P;k	L,(E)(P);H$1,G,G;H$1,K,K;Q$1,J;g	a4;s$-4,F,L;C	F,J;C	L,F;R	a0

TEXT ·Fn30482(SB),$16-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),E;s$3,F,J;M	J,a5;C	F,J;a0:X$1,J,J;Q$3,J;AG	a3;a1:
d(Z)
a2:X$4,F,F;H$16,K,K;H$4,G,G;a3:D	K,J;A(E)(J),J;H$412,I,L;D	G,P;H$4,K,T;D	T,T;D	L,L;A(E)(L),W;s$31,W,W;AR	W,J,J;k	J,(E)(P);A(E)(T),J;A(E)(L),P;s$31,P,P;AR	P,J,J;H$1,G,P;D	P,P;k	J,(E)(P);H$8,K,J;D	J,J;A(E)(J),J;A(E)(L),P;s$31,P,P;AR	P,J,J;H$2,G,P;D	P,P;k	J,(E)(P);H$12,K,J;D	J,J;A(E)(J),J;A(E)(L),L;s$31,L,L;AR	L,J,J;H$3,G,L;D	L,L;k	J,(E)(L);Q$4,F;g	a2;R	a1;a4:X$1,J,J;a5:D	K,L;A(E)(L),L;H$412,I,P;D	P,P;A(E)(P),P;s$31,P,P;AR	P,L,L;D	G,P;k	L,(E)(P);H$1,G,G;H$4,K,K;Q$1,J;g	a4;s$-4,F,L;C	F,J;C	L,F;R	a0

TEXT ·Fn30806(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ab;a0:C	32(E),L;X$16,J,P;A	P,80(E);H$4,I,P;D	P,P;A(L)(P),P;H$8,I,T;D	T,T;A(L)(T),W;H$3,W,U;Q	U,P;AQ	a1;C$85,G;C	f,I;R	a8;a1:H$20,I,P;D	P,P;A(L)(P),P;V	P,a4;w	56(E),(L,U);v	U,P;AG	aa;H	P<<4,L,L;w(L),(L,q);C	Ty6(SB),P;v	P,L;g	a9
C	E,m+0(FP)
A	K,l1+12(FP)
A	J,40a;C	T,48a;C(q),L;X$4,J,G;A	G,44a;C	W,K;C$4,F;O(L)
C	m+0(FP),J
A	40(J),L;M	L,a3;C	32(J),I;Q$4,E;l	a2;C	J,E
A	l1+12(FP),K
A	40a,J;C$85,G;C	I,L;C	f,I;R	a8;a2:C	48a,K;A(I)(K),W;C	J,E;A	40a,J;C	K,T;C	I,L;A	44a,G
A	l1+12(FP),K
R	a6;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:D	I,I;A(L)(I),I;M	I,a5;C	f,I;R	a7;a5:H	W,I,G;a6:D	G,I;A(L)(I),I;AE$16,I,G;y	I,G,G;C$4278255360,F;s	F,G,G;AE$8,I,I;y	G>>8,I,I;a7:H$4,W,G;A	G,(L)(T);C	f,G;a8:D	K,K;A	G,(L)(K);A	J,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a9:C	L,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Aa$0;R	ab

TEXT ·Fn30865(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,76a;X$16,J,L;A	L,80(E);X$4,J,L;D	L,L;C	L,80a;A	f,(F)(L);D	I,L;A(F)(L),L;D	L,L;A(F)(L),I;X$4,J,G;C$68,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn30728(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;C	32(F),I;C	80a,K;A(I)(K),K;M	K,a0
A	l0+8(FP),G
H$20,G,J;D	J,J;C(I)(J),J;D	E,L;C	J,(I)(L);H$32,G,J;D	J,J;C(I)(J),J;H$8,E,L;D	L,L;C	J,(I)(L);H$40,G,J;D	J,J;C(I)(J),J;H$16,E,L;D	L,L;C	J,(I)(L);H$48,G,J;D	J,J;C(I)(J),J;H$24,E,L;D	L,L;C	J,(I)(L);H$56,G,J;D	J,J;A(I)(J),J;H$32,E,L;D	L,L;A	J,(I)(L);H$62,G,J;D	J,J;A(I)(J),J;H$38,E,L;D	L,L;A	J,(I)(L);H$60,G,J;D	J,J;u(I)(J),J;H$36,E,L;D	L,L;AD	J,(I)(L);H$68,G,J;D	J,J;C(I)(J),J;H$44,E,L;D	L,L;C	J,(I)(L);H$76,G,J;D	J,J;C(I)(J),J;H$52,E,L;D	L,L;C	J,(I)(L);H$84,G,J;D	J,J;C(I)(J),J;H$60,E,L;D	L,L;C	J,(I)(L)
A	l1+12(FP),J
H$72,J,L;D	L,L;C$1398163232,P;A	P,(I)(L);H$152,J,L;D	L,L;A	E,(I)(L);H$28,G,G;D	G,G;A(I)(G),G;H$12,J,J;D	J,J;A	G,(I)(J);a0:A	76a,I;A	I,80(F);C	K,E
A E,r0+16(FP)
d(Z)
a1:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn3090(SB),$144-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),T;A	80(E),W;A	W,108a;X$16,W,U;A	U,80(E);D	G,U;C	U,128a;A	f,(T)(U);X$4,W,T;C	I,F;C	K,J;C$-1,L;C	G,P;C	f,I;C	f,K;C	T,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn35786(SB)
C	m+0(FP),E
C	32(E),T;C	128a,W;A(T)(W),U;Q$15,U;AA	NE,Y;AV$124,U;AA	NE,U;AM	U,Y;l	a0;C	f,K;R	a4;a0:A	108a,K;X$4,K,K;D	K,K;C	K,120a;A(T)(K),K;A	K,112a;H$28,K,K;s$-8,K,I;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;A	E,116a;C	32(K),T;H$16,E,W;D	W,W;A	112a,U;A	U,(T)(W);H$8,E,W;D	W,W;C	f,(T)(W);D	E,W;C$94489280513,U;C	U,(T)(W);C	128a,W;A	f,(T)(W);H$20,E,I;C	120a,W;A(T)(W),T;C	K,E;C	T,K;C	f,G
A	l0+8(FP),F
A	l1+12(FP),J
C$-1,L
A	l2+16(FP),P
C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn35786(SB)
C	m+0(FP),E
C	32(E),T;C	128a,W;A(T)(W),U;Q$0,U;AL	a1;A	f,(T)(W);C	120a,I;A(T)(I),I;A	116a,K;H	I,K,I;H$20,I,I;D	I,I;k	f,(T)(I);R	a4;a1:A	116a,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:C	f,E
A E,r0+24(FP)
d(Z)
a3:C	K,E;C	f,K;a4:A	108a,I;A	I,80(E);C	K,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn30951(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),P;A	80(E),T;X$16,T,W;A	W,80(E);H$308,I,W;D	W,W;A(P)(W),W;Q$3,W;g	a2;H$348,I,W;D	W,W;A(P)(W),J;H$340,I,U;D	U,U;A(P)(U),Y;Q	J,Y;l	a2
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	T,92a;C	W,120a;C	U,112a;H$8,I,W;D	W,W;A(P)(W),W;H$344,I,U;D	U,U;C	U,104a;A(P)(U),G;H$336,I,U;D	U,U;C	U,96a;A(P)(U),F;X$4,T,L;C	W,I;C$4,K;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn30786(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;M	T,a4;C	32(P),F;C	120a,J;A	E,(F)(J);A	92a,L;X$4,L,T;D	T,T
A	l0+8(FP),W
H$16,W,U;D	U,U;A(F)(T),T;A	T,(F)(U);V	T,a0;C	P,E;C	W,I
A	l1+12(FP),K
A	l2+16(FP),G
C	L,T;C	F,P;R	a2;a0:C	96a,T;A(F)(T),T;C	104a,U;A	T,(F)(U);AR$2,T,G;V	G,a1;C	F,128a;C	112a,J;A(F)(J),K;C	E,I;C	P,E;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);C	128a,F;C	120a,J;A	92a,L
C	m+0(FP),P
A	l0+8(FP),W
a1:A(F)(J),E;C	112a,I;A	E,(F)(I);C	P,E;C	W,I
A	l1+12(FP),K
A	l2+16(FP),G
C	L,T;C	F,P;a2:H$16,I,F;D	F,F;A(P)(F),F;M	F,a3;H$340,I,I;D	I,I;A(P)(I),I;H	K<<2,I,I;D	I,I;A(P)(I),K;H	K,G,K;A	K,(P)(I);a3:A	T,80(E)
d(Z)
a4:
d(Z)

TEXT ·Fn30992(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H$496,I,I;D	I,I;A(J)(I),I;V	I,a0;H$32,I,L;D	L,L;A(J)(L),P;V	P,a1;C$8,E;C	f,T;R	a3;a0:C$6,E
A E,r0+24(FP)
d(Z)
a1:C	f,E
A E,r0+24(FP)
d(Z)
a2:H$20,E,E;a3:H$28,I,W;D	W,W;A(J)(W),W;H	E,W,W;X$8,W,U;D	U,U;A(J)(U),U;Q	U,G;l	a4;C	f,n;C	f,r;R	a9;a4:X$4,W,U;D	U,U;A(J)(U),U;Q	U,K;AS	a5;D	W,W;A(J)(W),W;D	F,U;A	W,(J)(U);C	f,n;C	f,r;R	a9;a5:H$4,W,Y;D	Y,Y;A(J)(Y),Y;Q	Y,K;AT	a6;H$8,W,W;D	W,W;A(J)(W),W;D	F,U;A	W,(J)(U);C	f,n;C	f,r;R	a9;a6:H$8,W,P;D	P,P;A(J)(P),P;D	W,W;A(J)(W),W;X	U,Y,Y;A	Y,j;C	f,n;X	j,n,r;X	U,K,U;X	W,P,P;Q$0,Y;t	LT,r,j,j;CBNZ	j,a7;C$2147483647,j;R	a8;a7:Ag$1,j,r;A	P,AK;X	AK,n,AC;A	U,AP;X	AP,n,AN;Q$0,P;t	LT,AC,AK,AK;Q$0,U;t	LT,AN,AP,AC;MADD	AK,r,AC,r;UDIV	j,r,j;a8:Am$31,U,$1,U;AF$1,U,U;C	f,r;X	U,r,AK;X	j,r,AC;D	F,AP;Q$0,P;t	LT,AK,U,U;X	U,r,AK;Q$0,Y;t	LT,AK,U,U;Q$0,U;t	LT,AC,j,U;H	U,W,W;A	W,(J)(AP);A(J)(L),P;a9:H$1,T,T;Q	T,P;AQ	a2;R	a1

TEXT ·Fn31188(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$8,K,F;D	F,F;D	I,J;A(G)(J),J;H$140,J,L;D	L,L;H$32,J,P;D	P,P;H$16,K,T;D	T,T;A(G)(F),F;A(G)(L),L;A(G)(P),W;A(G)(T),T;V	T,a0
A	I,l0+8(FP)
A	K,l1+12(FP)
C	G,64a;A	J,48a;A	L,44a;C	P,56a;A	W,52a;Ad	T,F,K;H$36,K,E;C$72,I;V I,gcasmdivs128;AV$1,I;l gcasmdivs128;SDIVW I,E,E;B gcasmdivd128;gcasmdivs128:S(E,I),8a;O ·gcasmH336(SB);A 16a,E;gcasmdivd128:
A	l0+8(FP),I
A	l1+12(FP),K
C	64a,G;A	48a,J;A	44a,L;C	56a,P;A	52a,W;C	E,F;a0:H$32,F,F;D	K,K;Am$6,F,$26,F;A(G)(K),K;M	K,a1;H$12,W,K;D	K,K;A(G)(K),K;H$32,K,K;Am$6,K,$26,K;Q	F,K;l	a2;C$23,E
A E,r0+16(FP)
d(Z)
a1:Q$1,K;g	a8;H$40,L,K;D	K,K;A(G)(K),K;H$36,L,T;D	T,T;A(G)(T),T;H	T,K,K;Q	K,F;g	a7;a2:H$88,J,K;D	K,K;A(G)(K),K;A(G)(P),F;H$8,F,P;D	P,P;A(G)(P),P;H$32,P,T;AH$6,T,$26,T;H$12,K,W;D	W,W;AD	T,(G)(W);H$12,F,T;D	T,T;A(G)(T),T;H$32,T,W;AH$6,W,$26,W;H$14,K,U;D	U,U;AD	W,(G)(U);H$8,J,W;D	W,W;c(G)(W),W;AI$0,W,a5;H$68,J,F;D	F,F;u(G)(F),F;C	F,W;CBNZ	W,a3;AH$31,T,$1,F;Q$0,P;C$-2147483647,P;C$2147483647,T;t	LT,P,T,P;R	a4;a3:AH$1,F,$15,U;C	P,Y;C	f,j;X	Y,j,n;C	T,r;X	r,j,j;AH$31,T,$1,F;Q$0,P;t	LT,n,Y,Y;AF	Y<<16,U,Y;UDIV	W,Y,Y;C	f,n;X	Y,n,AK;t	LT,AK,Y,P;Q$0,T;t	LT,j,r,T;AF	T<<16,U,T;UDIV	W,T,T;a4:H$16,K,W;D	W,W;A	P,(G)(W);H$20,K,W;D	W,W;H$72,J,U;D	U,U;H$28,K,Y;D	Y,Y;H$70,J,j;D	j,j;H$24,K,n;D	n,n;H$74,J,r;D	r,r;H$32,K,AK;D	AK,AK;H$76,J,J;D	J,J;H$36,K,K;D	K,K;C	f,AC;X	T,AC,AP;A	P,P;Q$0,F;t	NE,AP,T,F;A	F,(G)(W);AD(G)(U),T;A	F,F;MUL	F,T,T;H	T->63,T,T;H$32768,T,T;Ag$16,T,T;s$-64,T,T;A	T,(G)(Y);AD(G)(j),T;MUL	F,T,T;H	T->63,T,T;H$32768,T,T;Ag$16,T,T;H$63,T,T;s$-64,T,T;A	T,(G)(n);AD(G)(r),T;MUL	F,T,F;H	F->63,F,F;H$32768,F,F;Ag$16,F,F;H$32,F,F;s$-64,F,F;A	F,(G)(AK);AD(G)(J),F;MUL	F,P,F;H	F->63,F,F;H$32768,F,F;Ag$16,F,F;H$32,F,F;s$-64,F,F;A	F,(G)(K);R	a6;a5:H$28,K,J;D	J,J;A	f,(G)(J);H$24,K,J;D	J,J;A	T,(G)(J);H$16,K,J;D	J,J;C$281474976776192,T;C	T,(G)(J);D	F,F;AD(G)(F),F;H$32,K,J;D	J,J;SBFIZ$6,F,$16,F;A	F,(G)(J);H$36,K,K;D	K,K;A	P,(G)(K);C	f,AC;a6:H$36,L,K;D	K,K;A(G)(K),K;H$24,I,F;D	F,F;AR$6,K,K;A	K,(G)(F);H$4,L,K;D	K,K;u(G)(K),K;H$36,I,F;D	F,F;Ar$6,K,$16,K;A	K,(G)(F);H$40,L,K;D	K,K;A(G)(K),K;H$28,I,I;D	I,I;X	K<<6,AC,K;A	K,(G)(I);R	a9;a7:C$23,E
A E,r0+16(FP)
d(Z)
a8:C$7,AC;a9:C	AC,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn3119(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),K;A	80(E),G;A	G,64a;X$16,G,F;A	F,76a;A	F,80(E);X$4,G,G;D	G,G;C	G,80a;A	f,(K)(G);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;C	32(E),J
A	l0+8(FP),L
H$28,L,P;D	P,P;A(J)(P),I;H$24,L,P;D	P,P;c(J)(P),P;C	·_consts+552(SB),T;A(J)(T),T;A	64a,W;X$12,W,U;D	U,U;A	T,(J)(U);A	76a,F;D	F,T;X$4,W,W;A	W,(J)(T);H$16,L,J;Q$8,P;t	EQ,J,f,K;C$9242667,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a1;AV$1,E;l	a3;C	32(J),K;C	80a,G;A(K)(G),G;D	G,G;A(K)(G),K;A	K,72a;X$16,K,I;A	I,68a;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a1;C	32(E),G;A	72a,F;X$8,F,J;D	J,J;A(G)(J),I;M	I,a0;X$12,F,F;D	F,F;A(G)(F),F;C	·_consts+560(SB),J;A	F,(G)(J);A	68a,I;C$9022530,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn3104(SB)
C	m+0(FP),E
A	40(E),G;M	G,a1;C	f,I;C$9022530,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a1;C	F,J;R	a3;a0:C E,8a;A I,16a;O ·gcasmFwdFn33799(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a2;a1:
d(Z)
a2:C	32(K),I
A	l1+12(FP),G
H$8,G,F;D	F,F;C$4,J;A	J,(I)(F);D	G,G;A	E,E;C	E,(I)(G);C	K,J;a3:A	64a,E;A	E,80(J)
d(Z)

TEXT ·Fn31198(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),G;H$8,F,L;D	L,L;H$32,F,F;D	F,F;A(G)(F),F;H$28,F,P;D	P,P;A(G)(P),P;H	P,P,T;A(G)(L),W;Q	T,K;t	HI,T,K,K;V	K,a0;H$24,F,T;D	T,T;A(G)(T),T;Aj	P,T,W,P;C	f,E;R	a3;a0:H$1,W,I;A	I,(G)(L);H$14,F,K;D	K,K;u(G)(K),K;Q	I,K;AQ	a1;D	J,I;C$19947,K;A	K,(G)(I);a1:C	f,E
A E,r0+32(FP)
d(Z)
a2:C	P,E;C	W,P;a3:H	E,I,T;D	T,T;c(G)(T),T;C	T,W;s$64,T,T;H	T<<3,T,T;D	T,T;H	T>>6,W,T;AI$0,E,a4;D	P,W;c(G)(W),W;s$15,T,T;AF	T,W,T;H$1,P,W;R	a5;a4:AR$4,T,T;C	P,W;a5:D	P,P;k	T,(G)(P);H$1,E,P;Q	P,K;g	a2;A(G)(L),W;R	a0

TEXT ·Fn312(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,80a;X$16,J,L;A	L,80(E);H$28,I,L;D	L,L;A(F)(L),L;Q$1,L;g	a5;H$56,I,L;D	L,L;c(F)(L),L;H$48,I,I;A	I,84a;Q$4,L;g	a0;D	I,L;C(F)(L),L;X$8,J,P;D	P,P;C	L,(F)(P);R	a2;a0:
A	K,l1+12(FP)
X$8,J,K;C$1,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11526(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;M	E,a1;C$9,E;R	a4;a1:C	32(F),J;A	80a,P;X$8,P,T;D	T,T;C(J)(T),L;C	F,E;A	84a,I
A	l1+12(FP),K
C	P,J;a2:AO$63,L,a3;Ag$1,L,F;C$-9002011107970261188,J;As	J,F,F;Ag$8,F,F;C$1000,J;MSUB	F,L,J,J;C$1000000,L;MUL	J,L,G;C	K,I;C	F,K;C E,8a;A I,16a;STP(K,G),24a;O ·gcasmFwdFn309(SB)
C	m+0(FP),F
A	40(F),J;M	J,a8;R	a7;a3:C$1,I;C$9434711,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11511(SB)
C	m+0(FP),E
A	40(E),F;M	F,a8;C	E,F;C$1,E;a4:C	E,I;C$1,K;A	84a,G;C	F,E;R	a6;a5:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a8;C$1,I;C	f,K;C	f,G;a6:C	f,F;C	G,J;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),P;M	P,a8;C	L,F;a7:A	80a,E;A	E,80(F)
d(Z)
a8:
d(Z)

TEXT ·Fn31221(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	K,K;A(G)(K),F;H$1,F,F;C$65535,J;Q	J,F;AQ	a1;H$16,I,I;D	I,I;A(G)(I),I;H$6,I,J;D	J,J;c(G)(J),J;H$7,I,L;D	L,L;c(G)(L),L;AF	J<<8,L,P;Q	F,P;AZ	a0;C	P,F;a0:X	P,F,P;H$9,I,T;D	T,T;c(G)(T),T;H$8,I,W;D	W,W;c(G)(W),W;AF	W<<8,T,T;Q	P,T;AW	a2;H	P<<1,I,I;H$10,I,I;R	a5;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	f,E;C	f,I;a3:A	E,(G)(K);C	I,E
A E,r0+16(FP)
d(Z)
a4:H$1,F,F;H$2,I,I;a5:H$1,I,P;D	P,P;c(G)(P),P;D	I,W;c(G)(W),W;AF	W<<8,P,P;M	P,a7;C$65534,P;Q	P,F;AQ	a6;H	J<<8,L,P;X	P,F,P;H$1,P,P;Q	P,T;AQ	a4;R	a2;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	F,E;C	P,I;R	a3

TEXT ·Fn31284(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ab;a0:C	32(E),L;X$32,J,J;A	J,80(E);H$556,I,J;D	J,J;A(L)(J),L;w	56(E),(P,T);v	T,L;AG	aa;H	L<<4,P,L;w(L),(L,q);C	Ty6(SB),P;v	P,L;g	a9
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	J,80a;H$528,I,F;A	F,72a;C(q),J;C	K,G;C$1668112752,K;O(J)
C	m+0(FP),J
A	40(J),L;M	L,a3;M	E,a6;C	32(J),F
A	l0+8(FP),L
H$528,L,P;D	P,P;A(F)(P),K;H$524,L,G;C	J,E
A	l1+12(FP),I
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn30818(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a3;C	32(F),J;V	E,a1;A	72a,I;D	I,I;A	f,(J)(I);C	F,J;R	a6;a1:C	80a,L;A(J)(L),J;w	56(F),(L,P);v	P,J;AG	a8;H	J<<4,L,J;w(J),(E,q);C	Ty6(SB),I;v	I,E;g	a7
A	l0+8(FP),I
H$536,I,J;A	J,76a;C(q),L;C	F,E;C$1145913680,K
A	l1+12(FP),G
C	J,F;O(L)
C	m+0(FP),J
A	40(J),L;M	L,a3;C	32(J),F;V	E,a2;A	76a,I;D	I,I;A	f,(F)(I);s$255,E,I;Q$142,I;t	NE,E,f,E;R	a6;a2:
A	l0+8(FP),L
H$536,L,P;D	P,P;A(F)(P),K;H$532,L,G;C	J,E
A	l1+12(FP),I
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn30818(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:M	E,a5;C	F,J;C	f,E;R	a6;a5:C	32(F),I;A	76a,K;D	K,K;A	f,(I)(K);C	F,J;a6:A	80(J),I;H$32,I,I;A	I,80(J)
A E,r0+16(FP)
d(Z)
a7:C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	L,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Aa$0;R	ab

TEXT ·Fn31402(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),F;C	F,80a;H$8,I,J;D	J,J;A(F)(J),F;A	F,76a;H$16,I,I;C	f,K;C$84,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
A	l0+8(FP),F
H$136,F,J;D	J,J;C$20122,L;C	80a,P;A	L,(P)(J);H$132,F,J;D	J,J;C$20123,L;A	L,(P)(J);H$128,F,J;D	J,J;C$20124,L;A	L,(P)(J);H$124,F,J;D	J,J;C$20125,L;A	L,(P)(J);H$120,F,J;D	J,J;C$20126,L;A	L,(P)(J);H$116,F,J;D	J,J;C$20127,L;A	L,(P)(J);H$108,F,J;D	J,J;C$20128,L;A	L,(P)(J);H$104,F,J;D	J,J;C$20129,L;A	L,(P)(J);H$100,F,J;D	J,J;C$20130,L;A	L,(P)(J);H$12,F,J;D	J,J;A	76a,L;A	L,(P)(J);H$164,F,J;D	J,J;C$20131,L;A	L,(P)(J);H$160,F,J;D	J,J;C$20132,L;A	L,(P)(J);H$156,F,J;D	J,J;C$20133,L;A	L,(P)(J);H$152,F,J;D	J,J;C$20134,L;A	L,(P)(J);H$148,F,J;D	J,J;C$20135,L;A	L,(P)(J);H$144,F,J;D	J,J;C$20136,L;A	L,(P)(J);H$12,F,J;H$112,F,L;D	L,L;A	J,(P)(L);H$140,F,F;D	F,F;A	J,(P)(F);C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn31509(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),L;A	80(E),P;X$16,P,T;A	T,80(E);H$8,I,T;D	T,T;A(L)(T),W;D	I,I;A(L)(I),U;Q	W,U;AG	a6;a0:D	U,Y;c(L)(Y),Y;Q$10,Y;AL	a1;V	Y,a5;Q$9,Y;AS	a5;R	a6;a1:X$12,Y,j;Q$1,j;AW	a5;Q$32,Y;l	a5;Q$37,Y;g	a6;H$1,U,U;C$37,Y;R	a3;a2:D	U,j;c(L)(j),Y;H$1,U,U;a3:Q$10,Y;l	a4;Q$13,Y;l	a4;Q	W,U;g	a2;C	W,U;R	a5;a4:X$1,U,U;a5:H$1,U,U;Q	U,W;AQ	a0;a6:A	U,(L)(I);X$4,P,W;D	W,W;A	U,(L)(W);A(L)(T),Y;Q	Y,U;AG	ad;V	J,aa;D	U,J;c(L)(J),J;Q$60,J;g	a9;H$1,U,J;A	J,(L)(W);X$4,P,J;D	J,J;A(L)(J),U;Q	Y,U;AG	a8;H	G,G,G;X	U,Y,Y;Q	Y,G;t	LO,G,Y,G;V	G,a7;C	f,Y;C	f,j;C$1,n;R	au;a7:C	f,K;C	f,G;R	at;a8:C	f,K;R	ar;a9:C$3,I;R	ae;aa:X$4,P,J;D	J,J;A(L)(J),T;Q	Y,T;AG	ac;H	G,G,G;X	T,Y,U;Q	U,G;t	LO,G,U,G;V	G,ab;C	f,U;C	f,Y;C$1,j;R	ai;ab:C	f,K;C	f,G;R	ah;ac:C	f,K;R	af;ad:C	f,I;ae:A	P,80(E);C	I,E
A E,r0+32(FP)
d(Z)
af:D	F,G;A	K,(L)(G);A(L)(W),K;ag:A	K,(L)(I);C	f,I;R	ae;ah:H	K,T,T;A	T,(L)(J);C	G,K;R	af;ai:H	U,T,n;D	n,n;c(L)(n),n;C	n,r;Q$10,r;AL	aj;V	r,am;Q$9,r;AS	am;R	ak;aj:X$12,r,AK;Q$1,AK;AW	am;Q$32,r;l	am;ak:k	n,n;AO$31,n,ao;C	·_consts+1960(SB),n;H	r,n,n;D	n,n;c(L)(n),n;Q$15,n;AQ	an;AF	j<<4,n,n;AO$4,j,al;C	n,j;R	am;al:H	Y,K,r;D	r,r;k	n,(L)(r);H$1,Y,Y;C$1,j;am:H$1,U,U;Q	U,G;g	ai;R	ap;an:C	U,G;R	ap;ao:C	U,G;ap:Q$1,j;g	aq;C	G,K;C	Y,G;R	ah;aq:AR$4,j,U;H	Y,K,j;D	j,j;k	U,(L)(j);H$1,Y,U;C	G,K;C	U,G;R	ah;ar:D	F,G;A	K,(L)(G);A(L)(W),K;A	K,(L)(I);A(L)(T),G;Q	K,G;AW	as;D	K,G;c(L)(G),G;Q$62,G;l	as;C$3,I;R	ae;as:H$1,K,K;R	ag;at:H	K,U,U;A	U,(L)(J);C	G,K;R	ar;au:H	Y,U,r;D	r,r;c(L)(r),r;C	r,AK;Q$10,AK;AL	av;V	AK,ay;Q$9,AK;AS	ay;R	aw;av:X$12,AK,AC;Q$1,AC;AW	ay;Q$32,AK;l	ay;aw:k	r,r;AO$31,r,b0;C	·_consts+1960(SB),r;H	AK,r,r;D	r,r;c(L)(r),r;Q$15,r;AQ	az;AF	n<<4,r,r;AO$4,n,ax;C	r,n;R	ay;ax:H	j,K,AK;D	AK,AK;k	r,(L)(AK);H$1,j,j;C$1,n;ay:H$1,Y,Y;Q	Y,G;g	au;R	b1;az:C	Y,G;R	b1;b0:C	Y,G;b1:Q$1,n;g	b2;C	G,K;C	j,G;R	at;b2:AR$4,n,Y;H	j,K,n;D	n,n;k	Y,(L)(n);H$1,j,Y;C	G,K;C	Y,G;R	at

TEXT ·Fn31562(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;H	I,K,F;Q$0,I;t	NE,F,f,F;Q	F,I;AG	a1;X	I,F,F;Q	F,K;t	LO,K,F,K;V	K,a1;C	32(E),E;Q$1,K;l	a0;C	f,F;R	a3;a0:C	f,K;R	a2;a1:
d(Z)
a2:H	K,I,I;D	I,I;c(E)(I),K;D	G,G;y	G>>8,K,K;k	K,(E)(I);R	a1;a3:H	F,I,J;D	J,L;c(E)(L),P;D	G,T;y	T>>8,P,T;k	T,(E)(L);H$1,J,J;D	J,J;c(E)(J),L;H	G,P,G;C$52845,P;Ad	P,G,G;C$22719,T;H	G,T,T;D	T,T;y	T>>8,L,T;k	T,(E)(J);H	L,G,G;Ad	P,G,G;C$1200608274,J;H	G,J,G;H$2,F,F;s$-2,K,J;Q	F,J;g	a3;AI$0,K,a1;C	F,K;R	a2

TEXT ·Fn31601(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;Q	I,K;l	a3
A	I,l0+8(FP)
A	K,l1+12(FP)
C	32(E),F;D	I,J;C	J,72a;A(F)(J),L;H$4,K,P;D	P,P;A(F)(P),P;Q	L,P;AS	a0
C	E,m+0(FP)
C	K,I;C	L,K;C E,8a;S(I,K),16a;O ·Fn31607(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;M	E,a4;C	32(G),F;C	72a,J;A(F)(J),L;C	G,E
A	l0+8(FP),I
A	l1+12(FP),K
a0:H$12,K,P;D	P,P;A(F)(P),P;Q$0,L;AT	a1;H$12,I,L;D	L,L;A(F)(L),L;C	f,G;R	a9;a1:C	f,G;R	a5;a2:C	f,E
A E,r0+16(FP)
d(Z)
a3:C	f,E;a4:
A E,r0+16(FP)
d(Z)
a5:D	K,T;A(F)(T),W;X	G,W,W;Q$0,W;AT	a7;AR$2,W,G;V	G,a6;C	F,80a;C	T,64a;C	P,I;C	f,K;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
A	l0+8(FP),I
A	l1+12(FP),K
C	80a,F;C	72a,J;C	64a,T;a6:A(F)(J),L;a7:A	L,(F)(T);H$8,I,I;D	I,I;A(F)(I),I;H$8,K,K;D	K,K;A	I,(F)(K);R	a3;a8:H$4,L,L;C	T,G;a9:D	L,T;A(F)(T),T;D	P,W;A	T,(F)(W);H$4,P,P;H$1,G,T;A(F)(J),W;Q	T,W;AL	a8;C	T,G;C	W,L;R	a5

TEXT ·Fn31607(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),F;A	96(E),J;X	J,F,J;C	32(E),L;Q$65536,J;AS	a0;O Hp0(SB);R	ae;a0:X$32,F,F;A	F,80(E);AI$31,K,a1;C$-3,I;R	a9;a1:H$4,I,F;D	F,F;A(L)(F),J;Q	J,K;AL	a2;C	E,F;R	a8;a2:
C	E,m+0(FP)
A	K,l1+12(FP)
C	F,80a;H$12,I,P;D	P,P;C	P,72a;AR$2,K,I;A(L)(P),T;V	T,a3;C	·_consts+1976(SB),W;A(L)(W),L;w	56(E),(W,U);v	U,L;AG	ad;H	L<<4,W,L;w(L),(L,q);C	Ty0(SB),W;v	W,L;g	ac;C(q),F;AR$2,J,K;C	I,G;C	T,I;O(F)
C	m+0(FP),F
A	40(F),J;M	J,a4;C	32(F),J;R	a6;a3:C	·_consts+1968(SB),G;A(L)(G),G;w	56(E),(J,L);v	L,G;AG	ab;H	G<<4,J,G;w(G),(G,q);C	Ty9(SB),J;v	J,G;g	aa;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:C	f,E
A E,r0+16(FP)
d(Z)
a5:C	32(K),J;C	K,F;a6:M	E,a7;C	F,E;C$-2,I;R	a9;a7:C	72a,L;A	E,(J)(L);C	80a,L;A(J)(L),P
A	l1+12(FP),T
A	T,(J)(L);X	P,T,J;Q$0,J;AT	a8;AR$2,J,G;V	G,a8;H	P<<2,E,I;C	F,E;C	f,K;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
C	m+0(FP),F
a8:C	F,E;C	f,I;a9:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+16(FP)
d(Z)
aa:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	L,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn31679(SB),$128-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),K;A	80(E),G;A	G,76a;X$64,G,J;A	J,80(E);X$52,G,G;D	G,G;C	G,104a;A	f,(K)(G);C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn35390(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ac;C	32(K),G
A	l3+20(FP),F
D	F,J;A(G)(J),L;Q$0,L;AL	af;A	E,84a;C	J,96a;A	76a,F;X$40,F,J;D	J,J;k	f,(G)(J);X$44,F,J;D	J,J;A	f,(G)(J);X$48,F,J;D	J,J;C	J,88a;C$25833332,L;A	L,(G)(J);X$36,F,I;C	K,E
A	l0+8(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn34402(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ac;A	E,80a;A	76a,L;X$48,L,K;X$52,L,F;C	G,E;A	84a,I;C	f,G
A	l3+20(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn31671(SB)
C	m+0(FP),E
A	40(E),L;M	L,ac;C	32(E),K;C	88a,G;C$25833332,F;A	F,(K)(G);A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn34397(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,ac;C	32(E),G;C	96a,F;A(G)(F),J;Q$0,J;AT	a0;C	E,K;R	af;a0:C	104a,J;A(G)(J),L;H$16,L,L;D	L,L;A(G)(L),I;D	I,L;A(G)(L),L;H$92,L,L;D	L,L;A(G)(L),G;w	56(E),(L,P);v	P,G;AG	am;H	G<<4,L,G;w(G),(G,q);C	Ty9(SB),L;v	L,G;g	al;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,ac
A	l1+12(FP),F
y	E,F,J;C	32(K),L;AM$3,J;l	a1
A	l2+16(FP),J
C	J,W;C	F,T;C	E,P;R	ai;a1:
A	l2+16(FP),J
Q$0,J;AA	NE,P;AM$3,E;g	a2;C	F,T;C	J,W;C	P,U;C	E,P;R	aa;a2:M	J,a3;C	F,T;C	J,W;C	P,U;C	E,P;R	aa;a3:D	E,P;c(L)(P),P;D	F,T;k	P,(L)(T);V	P,ab;H$1,E,P;H$1,F,T;X$1,J,W;AM$3,P;l	a4;Q$1,J;g	a5;a4:Q$1,J;AA	NE,U;R	aa;a5:D	P,P;c(L)(P),P;D	T,U;k	P,(L)(U);V	P,ad;H$2,E,P;H$2,F,T;X$2,J,W;AM$3,P;l	a6;Q$2,J;g	a7;a6:Q$2,J;AA	NE,U;R	aa;a7:D	P,P;c(L)(P),P;D	T,U;k	P,(L)(U);V	P,ad;H$3,E,P;H$3,F,T;X$3,J,W;AM$3,P;l	a8;Q$3,J;g	a9;a8:Q$3,J;AA	NE,U;R	aa;a9:D	P,P;c(L)(P),P;D	T,U;k	P,(L)(U);V	P,ad;X$4,J,G;H$4,F,T;H$4,E,E;Q$4,J;AA	NE,P;C	G,W;C	P,U;C	E,P;aa:V	U,ag;D	P,U;c(L)(U),U;V	U,ad;Q$4,W;AZ	ai;R	ah;ab:C	J,W;C	F,T;R	ad;ac:
d(Z)
ad:V	W,ae;C	L,112a;C	K,E;C	T,I;C	f,K;C	W,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
C	m+0(FP),K
C	112a,L;ae:C	104a,G;A(L)(G),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn34825(SB)
C	m+0(FP),K
A	40(K),G;M	G,ac;C	32(K),E
A	l2+16(FP),I
A	l1+12(FP),G
H	G,I,I;X$1,I,I;D	I,I;c(E)(I),I;V	I,af;C	96a,I;C$15,G;A	G,(E)(I);af:A	76a,E;A	E,80(K)
d(Z)
ag:C	f,W;R	ad;ah:D	P,U;A(L)(U),U;C$16843008,Y;X	U,Y,j;AF	U,j,j;C$-2139062144,n;s	n,j,j;C$2139062144,n;AV	n,j;g	ak;D	T,j;A	U,(L)(j);X$4,W,W;H$4,T,T;H$4,P,P;Q$3,W;AQ	ah;ai:M	W,ak;R	ag;aj:X$1,W,W;H$1,P,P;ak:D	P,U;c(L)(U),U;D	T,Y;k	U,(L)(Y);V	U,ad;H$1,T,T;Q$1,W;g	aj;R	ag;al:C	G,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);am:O	Tbnd(SB);Aa$0

TEXT ·Fn31756(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	ab;a0:C	32(E),J;X$32,F,F;A	F,80(E);D	G,F;A(J)(F),J;Q$0,J;AT	a1;C	f,I;R	a8;a1:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	F,112a;C$28246928,I;C E,8a;A I,16a;O ·Fn35368(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;C	32(E),G
A	l0+8(FP),F
D	F,F;A(G)(F),J;M	J,a2;C	F,104a;C$11,I;C$20422,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn33793(SB)
C	m+0(FP),E
A	40(E),G;M	G,a4;C$8,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),L;V	E,a6;A	E,92a;D	E,P;C	P,96a;C$25833504,T;A	T,(L)(P);C	K,E;C$20423,I;C$20424,K;C	f,G;C$32,F
A	l2+16(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn35242(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a4;C	32(L),G;C	104a,F;A	92a,I;A	I,(G)(F);H$4,I,J;D	J,J;A	E,(G)(J);C	112a,J;A(G)(J),J;Q$0,J;AL	a3;C	L,E;C	I,J;a2:H$4,J,F;D	F,F;A(G)(F),I
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn35250(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a4;C	32(G),K;R	a7;a3:C	96a,J;A(G)(J),J;H$4,J,J;D	J,J;A(G)(J),G;w	56(L),(J,P);v	P,G;AG	aa;H	G<<4,J,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	a9;C(q),K;C	L,E;O(K)
C	m+0(FP),E
A	40(E),K;V	K,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:C	32(E),L;C	E,K;a6:C	104a,G;A	f,(L)(G);C	K,G;C	L,K;C	f,E;a7:A	E,88a;C	·_consts+1984(SB),F;A(K)(F),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn37808(SB)
C	m+0(FP),E
A	88a,I;a8:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+24(FP)
d(Z)
a9:C	G,I;C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn31757(SB),$128-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	aa;a0:C	32(E),L;X$32,J,J;A	J,80(E);D	F,J;A(L)(J),L;Q$0,L;AL	a7
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
C	J,112a;C$28246928,I;C E,8a;A I,16a;O ·Fn35368(SB)
C	m+0(FP),E
A	40(E),K;M	K,a3;C	32(E),J
A	l0+8(FP),L
D	L,L;A(J)(L),P;M	P,a1;C	L,104a;C$11,I;C$20422,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn33793(SB)
C	m+0(FP),E
A	40(E),G;M	G,a3;C$8,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),L;V	E,a5;A	E,92a;D	E,P;C	P,96a;C$25833504,T;A	T,(L)(P);C	K,E;C$20423,I;C$20424,K;C	f,G;C$32,F
A	l3+20(FP),J
C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn35242(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a3;C	32(L),J;C	104a,P;A	92a,I;A	I,(J)(P);H$4,I,T;D	T,T;A	E,(J)(T);C	112a,T;A(J)(T),T;Q$0,T;AL	a2;C	L,E;C	I,P;a1:H$4,P,L;D	L,L;A(J)(L),I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35257(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3;C	32(E),K;R	a6;a2:C	96a,G;A(J)(G),G;H$4,G,G;D	G,G;A(J)(G),G;w	56(L),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(E,q);C	Ty7(SB),G;v	G,E;g	a8;C(q),K;C	L,E;O(K)
C	m+0(FP),E
A	40(E),K;V	K,a4;a3:
d(Z)
a4:C	32(E),L;C	E,K;a5:C	104a,G;A	f,(L)(G);C	K,E;C	L,K;a6:C	·_consts+1984(SB),G;A(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37808(SB)
C	m+0(FP),E
a7:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a8:C	G,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn31793(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),K;A	80(E),G;X$80,G,F;A	F,80(E);C	·_consts+1992(SB),F;A(K)(F),F;Q$2,F;l	a9
C	E,m+0(FP)
A	I,l0+8(FP)
A	G,72a;C$28246984,I;C E,8a;A I,16a;O ·gcasmFwdFn35370(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;M	E,a0;C	32(K),E
A	l0+8(FP),I
A	72a,G;C	E,F;C	K,E;C	F,K;R	a9;a0:C	K,E;C$136,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a7;C	32(K),F;M	E,a1;C	·_consts+2000(SB),G;A	f,(F)(G);C	K,E;R	a6;a1:A	72a,J;X$68,J,L;D	L,L;C	L,96a;C$25835628,P;A	P,(F)(L);X$64,J,G;A	G,84a;X$60,J,P;D	P,P;C$8,T;AD	T,(F)(P);D	G,T;C$26254004,W;A	W,(F)(T);X$68,J,T;D	T,T;A(F)(T),I;M	I,a2;C$2,T;AD	T,(F)(P);R	a5;a2:A	E,76a;C	P,88a;A	I,80a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn35766(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;C	88a,F;u(G)(F),J;Q$1023,E;AL	a3;s$31,J,J;AF	E<<5,J,J;A	72a,P;R	a4;a3:C	J,L;A	72a,P;X$56,P,T;D	T,T;A	E,(G)(T);AF$-32,L,J;a4:X$48,P,L;D	L,L;A	80a,T;A	T,(G)(L);AD	J,(G)(F);X$52,P,F;D	F,F;H$1,E,J;A	J,(G)(F);A	76a,E;A	84a,G;a5:C	E,I;C	K,E;C$28800000,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn33420(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;C	32(F),K;C	·_consts+2000(SB),G;A	E,(K)(G);C	F,E;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G;C	96a,F;A(G)(F),F;A	72a,J;X$72,J,L;D	L,L;A	F,(G)(L);a6:C$9,I;C$20432,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn33793(SB)
C	m+0(FP),E
A	40(E),G;M	G,a7;C$28246984,I;C E,8a;A I,16a;O ·gcasmFwdFn35371(SB)
C	m+0(FP),K
A	40(K),G;V	G,a8;a7:
d(Z)
a8:C	32(K),E
A	l0+8(FP),I
A	72a,G;C	E,F;C	K,E;C	F,K;a9:H$8,I,F;D	F,F;C$28246968,J;A	J,(K)(F);H$4,I,F;D	F,F;C$28246964,J;A	J,(K)(F);C	·_consts+2000(SB),F;A(K)(F),F;D	I,I;A	F,(K)(I);A	G,80(E)
d(Z)

TEXT ·Fn31855(SB),$144-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ae;a0:
C	E,m+0(FP)
A	J,76a;C	32(E),L;X$16,J,P;A	P,80(E);H$76,I,P;D	P,P;A(L)(P),P;M	P,a1;AJ	f,F0;R	a5;a1:D	P,T;A(L)(T),T;H$12,T,T;D	T,T;A(L)(T),L;w	56(E),(T,W);v	W,L;AG	ad;H	L<<4,T,L;w(L),(L,q);C	Ty9(SB),T;v	T,L;g	ac
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	F,l3+20(FP)
C(q),K;C	P,I;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a6;M	E,a2;C	K,E
A	l2+16(FP),G
AJ	f,F0;R	a5;a2:A	E,84a;C	32(K),F;C	F,128a
A	l3+20(FP),J
H$4,J,J;D	J,J;C	J,120a;H$4,E,I;H$124,E,L;D	L,L;C	L,112a;H$140,E,L;D	L,L;C	L,104a
A	l0+8(FP),L
D	L,L;C	L,96a;A(F)(J),F;A	F,80a;C	K,E;C	f,K;C$120,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);C	112a,F;C$2,J;C	128a,L;k	J,(L)(F);C	104a,F;c(L)(F),J;s$240,J,J;k	J,(L)(F);C	96a,F;A(L)(F),F;H$44,F,F;D	F,F;A(L)(F),F
C	m+0(FP),E
w	56(E),(J,L);v	L,F;AG	ab;H	F<<4,J,J;w(J),(J,q);C	Ty5(SB),I;v	I,J;g	aa;C(q),J
A	l0+8(FP),I
A	l1+12(FP),K
A	84a,G
A	l3+20(FP),F
O(J)
C	m+0(FP),E
A	40(E),J;M	J,a6;C	32(E),G;C	120a,F;A(G)(F),J;A	80a,L;Q	L,J;g	a3;AJ	f,F0;R	a4;a3:A	76a,F;X$4,F,J;D	J,J;C	J,112a;A	f,(G)(J);X$4,F,K;A	84a,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn31681(SB);AJ 24a,F0
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),G;C	112a,F;A(G)(F),F;Q$0,F;AT	a4
A	l3+20(FP),F
H$8,F,F;D	F,F;A	80a,J;A	J,(G)(F);C	120a,F;A	J,(G)(F);AJ	f,F0;a4:A	84a,I;D	I,F;A(G)(F),F;H$4,F,F;D	F,F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	a8;AJ	F0,88a;C(q),K;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a6
A	l2+16(FP),G
AJ	88a,F0;a5:C	G,I;C E,8a;A I,16a;AJ F0,24a;O ·gcasmFwdFn32053(SB)
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:
d(Z)
a7:A	76a,E;A	E,80(K)
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	J,E;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	L,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn31945(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);H$112,I,L;D	L,L;A(F)(L),P;V	P,a5
C	E,m+0(FP)
A	I,l0+8(FP)
A	J,76a;H$4,K,T;D	T,T;u(F)(T),T;C	T,W;AI$0,W,a0;H$468,P,G;D	G,G;u(F)(G),G;AI$0,G,a2;R	a5;a0:H$468,P,W;D	W,W;u(F)(W),W;AO$0,W,a2;H$8,K,U;D	U,U;A(F)(U),U;H$472,P,Y;D	Y,Y;A(F)(Y),Y;AD	T,j;AH$5,j,$27,n;AD	W,W;AH$5,W,$27,r;Q$0,j;t	LT,U,n,U;Q$0,W;t	LT,Y,r,Y;Q	U,Y;g	a2
A	K,l1+12(FP)
C	L,80a;H$480,P,J;D	J,J;A(F)(J),J;s$2,W,L;H$16,K,W;D	W,W;A(F)(W),F;s$2,T,T;H	U,U,G;H$470,P,P;H$6,K,W;Q$0,L;t	NE,P,J,K;Q$0,T;t	NE,W,F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E;M	E,a1
C	m+0(FP),E
A	76a,J;R	a5;a1:
C	m+0(FP),E
C	32(E),G;C	80a,F;A(G)(F),P
A	l1+12(FP),K
a2:H$464,P,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),G;A	76a,F;X$4,F,J;D	J,J;A	f,(G)(J);X$4,F,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),F;V	F,a4;a3:
d(Z)
a4:C	G,E;A	76a,J;a5:A	J,80(E)
d(Z)

TEXT ·Fn31948(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);H$112,I,L;D	L,L;A(F)(L),P;V	P,a5
C	E,m+0(FP)
A	I,l0+8(FP)
A	J,76a;H$4,K,T;D	T,T;u(F)(T),T;C	T,W;AI$0,W,a0;H$596,P,G;D	G,G;u(F)(G),G;AI$0,G,a2;R	a5;a0:H$596,P,W;D	W,W;u(F)(W),W;AO$0,W,a2;H$8,K,U;D	U,U;A(F)(U),U;H$600,P,Y;D	Y,Y;A(F)(Y),Y;AD	T,j;AH$5,j,$27,n;AD	W,W;AH$5,W,$27,r;Q$0,j;t	LT,U,n,U;Q$0,W;t	LT,Y,r,Y;Q	U,Y;g	a2
A	K,l1+12(FP)
C	L,80a;H$608,P,J;D	J,J;A(F)(J),J;s$2,W,L;H$16,K,W;D	W,W;A(F)(W),F;s$2,T,T;H	U,U,G;H$598,P,P;H$6,K,W;Q$0,L;t	NE,P,J,K;Q$0,T;t	NE,W,F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E;M	E,a1
C	m+0(FP),E
A	76a,J;R	a5;a1:
C	m+0(FP),E
C	32(E),G;C	80a,F;A(G)(F),P
A	l1+12(FP),K
a2:H$592,P,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),G;A	76a,F;X$4,F,J;D	J,J;A	f,(G)(J);X$4,F,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),F;V	F,a4;a3:
d(Z)
a4:C	G,E;A	76a,J;a5:A	J,80(E)
d(Z)

TEXT ·Fn31950(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;X$16,J,L;A	L,80(E);H$112,I,L;D	L,L;A(F)(L),P;V	P,a5
C	E,m+0(FP)
A	I,l0+8(FP)
A	J,76a;H$4,K,T;D	T,T;u(F)(T),T;C	T,W;AI$0,W,a0;H$248,P,G;D	G,G;u(F)(G),G;AI$0,G,a2;R	a5;a0:H$248,P,W;D	W,W;u(F)(W),W;AO$0,W,a2;H$8,K,U;D	U,U;A(F)(U),U;H$252,P,Y;D	Y,Y;A(F)(Y),Y;AD	T,j;AH$5,j,$27,n;AD	W,W;AH$5,W,$27,r;Q$0,j;t	LT,U,n,U;Q$0,W;t	LT,Y,r,Y;Q	U,Y;g	a2
A	K,l1+12(FP)
C	L,80a;H$260,P,J;D	J,J;A(F)(J),J;s$2,W,L;H$16,K,W;D	W,W;A(F)(W),F;s$2,T,T;H	U,U,G;H$250,P,P;H$6,K,W;Q$0,L;t	NE,P,J,K;Q$0,T;t	NE,W,F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E;M	E,a1
C	m+0(FP),E
A	76a,J;R	a5;a1:
C	m+0(FP),E
C	32(E),G;C	80a,F;A(G)(F),P
A	l1+12(FP),K
a2:H$244,P,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),G;A	76a,F;X$4,F,J;D	J,J;A	f,(G)(J);X$4,F,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),F;V	F,a4;a3:
d(Z)
a4:C	G,E;A	76a,J;a5:A	J,80(E)
d(Z)

TEXT ·Fn31994(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),J;A	80(E),L;A	L,68a;X$80,L,P;A	P,80(E);X$4,L,P;D	P,P;A	f,(J)(P);X$52,L,P;D	P,P;C$40,T;A	T,(J)(P);X$48,L,P;D	P,P;C	P,96a;AD	f,(J)(P);X$56,L,T;D	T,T;C	T,88a;X$47,L,W;A	W,(J)(T);X$64,L,W;D	W,W;A	I,(J)(W);M	I,a0;X$60,L,U;D	U,U;A	f,(J)(U);R	a1;a0:C	W,80a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),J;A	68a,G;X$60,G,F;D	F,F;A	E,(J)(F);C	K,E
A	l2+16(FP),G
A	68a,L;C	80a,W;a1:A(J)(W),K;X$60,L,P;D	P,P;A(J)(P),J;X$56,L,I;A	I,76a;C	G,F;C	J,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn34270(SB);A 32a,E
C	m+0(FP),E
A	40(E),J;M	J,a5;A	76a,I;C$95,K
A	l2+16(FP),G
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn34273(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),J;A	68a,L;X$72,L,P;D	P,P
A	l1+12(FP),I
A	I,(J)(P);M	I,a2;X$68,L,T;D	T,T;A	f,(J)(T);R	a3;a2:C	P,80a;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),K
C	32(K),J;A	68a,G;X$68,G,F;D	F,F;A	E,(J)(F);C	K,E;C	G,L;C	80a,P;a3:A(J)(P),K;X$68,L,L;D	L,L;A(J)(L),G;A	76a,I
A	l2+16(FP),F
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn34270(SB);A 32a,E
C	m+0(FP),E
A	40(E),J;M	J,a5;C	32(E),G;C	·_consts+2008(SB),F;A(G)(F),I;C	88a,F;A(G)(F),K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35250(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;C	32(G),F;M	E,a4;C	·_consts+2008(SB),J;A(F)(J),I;C	G,E
A	l1+12(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn35250(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;C	32(G),F;a4:C	96a,K;c(F)(K),K;V	K,a7;A	E,72a;C	88a,K;A(F)(K),I;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+24(FP)
d(Z)
a6:A	72a,E;C	K,G;a7:A	68a,I;A	I,80(G)
A E,r0+24(FP)
d(Z)

TEXT ·Fn32164(SB),$160-8
N
C m+0(FP),E
C	32(E),L;A	80(E),P;A	P,92a;X$288,P,T;A	T,80(E);X$4,P,T;D	T,T;C	T,136a;A	f,(L)(T);X$276,P,I;C$8436105,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn34401(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,aa;A	E,96a;A	92a,F;X$240,F,I;A	I,108a;X$4,F,G;A	G,104a;C	E,K;C	L,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn32149(SB)
C	m+0(FP),E
A	40(E),F;M	F,aa;A	96a,I;C E,8a;A I,16a;O ·gcasmFwdFn34397(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,aa;C	32(E),K;C	136a,G;A(K)(G),K;Q$0,K;AL	a9;A	80(E),K;A	K,88a;X$16,K,I;A	I,100a;A	I,80(E);C E,8a;A I,16a;O ·gcasmFwdFn37732(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;C	G,144a;A	100a,F;D	F,F;C(G)(F),F;C	F,120a;A	88a,F;X$8,F,J;D	J,J;C(G)(J),E;A	F,80(K);C$1000,I;CBZ I,gcasmdivs268;CMN$1,I;l gcasmdivs268;SDIV I,E,E;B gcasmdivd268;gcasmdivs268:STP(E,I),8a;O ·gcasmH371(SB);C 24a,E;gcasmdivd268:A	104a,K;D	K,G;C	144a,F;A(F)(G),J;C	120a,L;C$1000,P;MADD	L,E,P,L;Q$0,J;AL	a6;SCVTFD	L,F0;AJ	·gcf64_43846a3eddf8cd80(SB),F1;FCMPD	F0,F1;BPL	a1;A	92a,J;X$100,J,L;D	L,L;c(F)(L),L;AI$4,L,a0;AJ	·gcf64_43846a3eddf8cd80(SB),F0;R	a5;a0:C$1,L;A	L,(F)(G);R	a7;a1:AJ	·gcf64_c384763b62073280(SB),F1;FCMPD	F1,F0;BPL	a3;A	92a,J;X$100,J,L;D	L,L;c(F)(L),L;AI$4,L,a2;AJ	·gcf64_c384763b62073280(SB),F0;R	a5;a2:C$1,L;A	L,(F)(G);R	a7;a3:AJ	F0,112a;C	G,128a
C	m+0(FP),E
C E,8a;AJ F0,16a;O ·gcasmFwdFn34592(SB);A 24a,E
C	m+0(FP),I
C	32(I),K;V	E,a4;C	128a,J;C$1,L;A	L,(K)(J);A	92a,J;C	K,F;A	104a,K;R	a7;a4:A	92a,F;X$100,F,J;D	J,J;c(K)(J),L;C	F,J;C	K,F;AJ	112a,F0;a5:C	F,144a;X$112,J,P;D	P,P;AJ	F0,(F)(P);s$240,L,L;C$9,P;AF	P,L,L;X$100,J,P;D	P,P;k	L,(F)(P);X$236,J,I
C	m+0(FP),E
C	f,K;C$120,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);A	92a,F;X$116,F,J;D	J,J;C$2,L;C	144a,G;k	L,(G)(J);A	104a,K;C	F,J;C$1,L;C	G,F;R	a7;a6:A	92a,J;C$1,L;a7:C	136a,P;A(F)(P),P;Q$0,P;AL	a8
C	m+0(FP),E
A	108a,I;C$-80,G;C	K,F;C	L,K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn31703(SB)
C	m+0(FP),E
A	40(E),J;M	J,aa;A	104a,K;a8:
C	m+0(FP),E
A	108a,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn31681(SB);AJ 24a,F0
C	m+0(FP),E
A	40(E),G;M	G,aa;C	32(E),F;C	·_consts+2016(SB),J;AJ	F0,(F)(J);A	108a,I;C$1,K;A	104a,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn31686(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,aa;C	32(F),K;C	·_consts+2024(SB),G;A	E,(K)(G);C	F,E;a9:A	108a,I;C E,8a;A I,16a;O ·gcasmFwdFn31667(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,ab;aa:
d(Z)
ab:A	92a,E;A	E,80(K)
d(Z)

TEXT ·Fn32272(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$8,I,G;D	G,G;A(K)(G),G;H$4,I,F;D	F,F;AD(K)(F),F;AH$5,F,$27,J;Q$0,F;t	LT,G,J,G;M	G,a0;C	f,I;R	a8;a0:H$16,I,J;D	J,J;A(K)(J),J;AI$1,F,a1;H$6,I,J;a1:D	J,I;u(K)(I),I;Q$104,I;l	a2;Q$72,I;AA	EQ,F;Q$2,G;AA	GE,L;AM	L,F;g	a3;Q$105,I;g	a6;C$1,I;R	a8;a2:Q$2,G;Ah	a6;a3:H$2,J,F;D	F,F;u(K)(F),F;AF$32,F,F;Q$105,F;g	a6;Q$2,G;g	a4;C$1,I;R	a8;a4:H$4,J,G;D	G,G;u(K)(G),K;X$65,K,G;Q$4,G;AL	a5;Q$65,K;l	a6;Q$69,K;l	a6;R	a7;a5:Q$97,K;l	a6;Q$101,K;g	a7;a6:Q$73,I;AA	EQ,I;R	a8;a7:C$1,I;a8:C	I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn32273(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$8,I,G;D	G,G;A(K)(G),G;H$4,I,F;D	F,F;AD(K)(F),F;AH$5,F,$27,J;Q$0,F;t	LT,G,J,G;M	G,a0;C	f,I;R	a9;a0:H$16,I,J;D	J,J;A(K)(J),J;AI$1,F,a1;H$6,I,J;a1:D	J,I;u(K)(I),I;Q$104,I;g	a2;Q$2,G;Ah	aa;R	a6;a2:X$105,I,F;Q$5,F;AW	a5;Q$111,I;g	a3;C$1,I;R	a9;a3:Q$56,I;g	a4;C$1,I;R	a9;a4:Q$79,I;g	a5;C$1,I;R	a9;a5:Q$72,I;AA	EQ,F;Q$2,G;AA	GE,L;AM	F,L;l	a7;a6:H$2,J,I;D	I,I;u(K)(I),I;X$79,I,I;C$65503,K;AM	K,I;AA	EQ,I;R	a9;a7:Q$2,G;Ah	aa;Q$49,I;g	aa;H$2,J,I;D	I,I;u(K)(I),I;Q$49,I;g	aa;Q$2,G;g	a8;C$1,I;R	a9;a8:H$4,J,I;D	I,I;u(K)(I),I;Q$32,I;g	aa;C$1,I;a9:C	I,E
A E,r0+16(FP)
d(Z)
aa:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn32277(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),K;A	K,72a;X$144,K,K;A	K,80(E);C$280,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a0;V	E,a2;A	E,76a;C	32(K),G
A	l0+8(FP),F
H$140,F,J;D	J,J;A	72a,L;X$64,L,I;H$8,F,F;A(G)(J),G;A	G,68a;C	K,E;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;A	E,64a;A	72a,F;X$132,F,I
A	l0+8(FP),F
H$76,F,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a0;A	E,60a;C	32(G),F;A	76a,J;D	J,L;C	L,80a;C$25849596,P;A	P,(F)(L);H$8,J,I;C	G,E;A	64a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a0;A	76a,G;H$76,G,I;A	60a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a0;C	32(E),G;A	76a,F;H$140,F,J;D	J,J;A	68a,L;A	L,(G)(J);C	80a,J;C$25849456,L;A	L,(G)(J);H$148,F,I
A	l0+8(FP),G
H$148,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a0;A	76a,G;H$216,G,I
A	l0+8(FP),G
H$216,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a0;A	72a,K;X$136,K,I;C E,8a;A I,16a;O ·gcasmFwdFn34827(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;A	72a,K;X$68,K,I;C E,8a;A I,16a;O ·gcasmFwdFn34827(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a1;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:A	76a,E;a2:A	72a,I;A	I,80(K)
A E,r0+16(FP)
d(Z)

TEXT ·Fn32442(SB),$64-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$8,I,G;D	G,G;C	f,(K)(G);H$4,I,G;D	G,G;C$2,F;A	F,(K)(G);H$16,I,G;H$26,I,J;D	J,J;C$17,L;k	L,(K)(J);H$24,I,J;D	J,J;AD	f,(K)(J);H$20,I,J;D	J,J;A	f,(K)(J);D	G,G;C$25849780,J;A	J,(K)(G);H$28,I,G;H$38,I,P;D	P,P;k	L,(K)(P);H$36,I,L;D	L,L;AD	f,(K)(L);H$32,I,L;D	L,L;A	f,(K)(L);D	G,G;A	J,(K)(G);H$108,I,G;D	G,G;k	f,(K)(G);H$88,I,G;D	G,G;C$-2,J;A	J,(K)(G);H$76,I,G;D	G,G;C$-3,J;AD	J,(K)(G);H$72,I,G;D	G,G;C$4,J;A	J,(K)(G);H$64,I,G;D	G,G;A	f,(K)(G);H$40,I,G;D	G,G;A	f,(K)(G);H$168,I,G;D	G,G;C	f,(K)(G);H$164,I,G;D	G,G;AD	f,(K)(G);H$156,I,G;D	G,G;C	f,(K)(G);H$132,I,G;D	G,G;A	F,(K)(G);H$128,I,G;D	G,G;k	f,(K)(G);H$120,I,G;D	G,G;C$38654705671,F;C	F,(K)(G);H$112,I,G;D	G,G;C	f,(K)(G);H$100,I,G;D	G,G;C$-1,F;AD	F,(K)(G);H$136,I,G;D	G,G;C	f,(K)(G);H$144,I,G;D	G,G;C	f,(K)(G);H$152,I,G;D	G,G;AD	f,(K)(G);H$176,I,G;D	G,G;C$12884901888,F;C	F,(K)(G);H$184,I,I;C E,8a;A I,16a;O ·gcasmFwdFn34399(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;V	K,a0
d(Z)
a0:
d(Z)

TEXT ·Fn32444(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$12,K,F;D	F,F;A(G)(F),F;H$12,I,J;D	J,J;A	F,(G)(J);H$4,K,F;D	F,F;C(G)(F),F;H$4,I,J;D	J,J;C	F,(G)(J);H$16,I,I;H$16,K,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn32292(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0
A	l0+8(FP),G
H$28,G,I
A	l1+12(FP),G
H$28,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn32292(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0
A	l0+8(FP),F
H$40,F,I
A	l1+12(FP),F
H$40,F,K;C$69,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
A	l0+8(FP),F
H$112,F,I
A	l1+12(FP),F
H$112,F,K
C	m+0(FP),E
C E,8a;S(I,K),16a;O ·gcasmFwdFn32716(SB)
C	m+0(FP),E
A	40(E),F;M	F,a0;C	32(E),G
A	l1+12(FP),F
H$128,F,J;D	J,J;C(G)(J),J
A	l0+8(FP),L
H$128,L,P;D	P,P;C	J,(G)(P);H$120,F,J;D	J,J;C(G)(J),J;H$120,L,P;D	P,P;C	J,(G)(P);H$136,L,I;H$136,F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn32606(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0
A	l0+8(FP),G
H$148,G,I
A	l1+12(FP),G
H$148,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn32723(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0
A	l0+8(FP),G
H$160,G,I
A	l1+12(FP),G
H$160,G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn32723(SB)
C	m+0(FP),E
A	40(E),G;M	G,a0;C	32(E),G
A	l1+12(FP),F
H$180,F,J;D	J,J;A(G)(J),J
A	l0+8(FP),L
H$180,L,P;D	P,P;A	J,(G)(P);H$172,F,J;D	J,J;C(G)(J),J;H$172,L,P;D	P,P;C	J,(G)(P);H$184,L,I;H$184,F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn34405(SB);A 24a,E
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:
d(Z)
a1:
d(Z)

TEXT ·Fn32519(SB),$96-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A	80(E),G;A	G,76a;X$112,G,F;A	F,80(E);X$100,G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn34402(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;A	E,80a;A	76a,J;X$64,J,I;A	I,84a;C	E,K
A	l5+28(FP),F
C	G,E
A	l2+16(FP),G
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn32513(SB)
C	m+0(FP),E
A	40(E),J;M	J,a7;A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn34397(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),F;A	76a,J;X$56,J,L;D	L,L;A(F)(L),P;X$60,J,T;D	T,T;AD(F)(T),W;AH$5,W,$27,U;Q$0,W;t	LT,P,U,P;Q$1,P;g	a2;X$48,J,P;D	P,P;A(F)(P),P;AI$1,W,a0;X$58,J,P;a0:D	P,P;u(F)(P),P;Q$48,P;l	a5;Q$49,P;g	a2
A	l4+24(FP),I
M	I,a1
A	l0+8(FP),K
H$4,K,G;D	G,G;C$2,L;AD	L,(F)(G);D	K,K;C$26254004,G;A	G,(F)(K);A	84a,I;R	a6;a1:H$640,I,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a7;A	84a,I;R	a6;a2:
A	l0+8(FP),P
D	P,W;C$26254004,U;A	U,(F)(W);AD(F)(T),W;H$4,P,U;D	U,U;AD	W,(F)(U);AI$1,W,a3;A	84a,I;Q	I,P;l	a6;Am$5,W,$27,F;H	F,F,G;V	G,a6;H$6,P,I;X$58,J,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	84a,I;R	a6;a3:X$48,J,K;D	K,K;A(F)(K),K;H$16,P,G;D	G,G;A	K,(F)(G);X$52,J,K;D	K,K;A(F)(K),G;H$12,P,U;D	U,U;A	G,(F)(U);AI$31,W,a4;A(F)(L),G;H$8,P,L;D	L,L;A	G,(F)(L);a4:C$1,G;AD	G,(F)(T);C	f,(F)(K);A	84a,I;R	a6;a5:
A	l3+20(FP),G
H$640,G,K
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,a7;A	84a,I;a6:C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a8;a7:
d(Z)
a8:A	76a,E;A	E,80(K)
d(Z)

TEXT ·Fn32529(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;H$4,I,G;D	G,G;C$25856488,F;A	F,(K)(G);D	I,G;C$25856464,F;A	F,(K)(G);H$680,I,G;D	G,G;C$25857368,F;A	F,(K)(G);H$684,I,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$584,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$588,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$488,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$492,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$392,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$396,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$296,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$300,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$200,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$204,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$104,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$108,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a0;C	32(E),K
A	l0+8(FP),G
H$8,G,F;D	F,F;C$25857368,J;A	J,(K)(F);H$12,G,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:C	f,E
A E,r0+16(FP)
d(Z)
a1:
A	l0+8(FP),E
A E,r0+16(FP)
d(Z)

TEXT ·Fn32797(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;AD(G)(F),J;H$4,K,L;D	L,L;u(G)(L),L;C	L,P;AO$0,P,a8;H$8,I,P;D	P,P;A(G)(P),P;AH$5,J,$27,T;H$16,K,W;D	W,W;A(G)(W),W;Q$0,J;t	LT,P,T,J;AD	L,L;AI$1,L,a0;H$6,K,W;a0:H$8,K,K;D	K,K;A(G)(K),K;AO$31,L,a1;AH$5,L,$27,K;a1:u(G)(F),F;C	F,L;AO$0,L,a7;AD	F,F;AO$31,F,a2;AH$5,F,$27,P;a2:Q$0,P;AT	a3;C	f,E;R	a4;a3:C	P,E;a4:X	E,P,L;Q	L,J;t	LT,J,L,L;Q$0,J;t	GE,L,f,J;V	W,a6;H$16,I,L;D	L,L;A	K,P;s	P->31,K,P;A(G)(L),L;H	P<<1,W,P;Q$0,K;t	GT,K,f,K;Q	K,J;AA	LT,T;AA	GT,W;t	LT,J,K,K;X	T,W,J;Q$0,K;AT	a9;AI$1,F,a5;H$6,I,L;a5:H	E<<1,L,I;Q	P,I;l	a9;H$1,K,K;R	ac;a6:Q$0,J;AA	NE,I;k	I,I;R	aa;a7:C$255,J;R	a9;a8:MVN	J,I;s$1,I,E
A E,r0+16(FP)
d(Z)
a9:k	J,I;aa:C	I,E
A E,r0+16(FP)
d(Z)
ab:H$2,I,I;H$2,P,P;ac:D	I,F;u(G)(F),F;D	P,L;u(G)(L),L;Q	F,L;g	ad;X$1,K,K;Q$1,K;AL	ab;R	a9;ad:X	L,F,I;AH$15,I,$17,I;AF$1,I,J;R	a9

TEXT ·Fn3302(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),K;A	K,72a;X$16,K,K;A	K,80(E);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),K
A	l0+8(FP),G
H$28,G,G;D	G,G;A(K)(G),G;V	G,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),K;M	K,a2;R	a6;a0:A	72a,G;X$4,G,F;D	F,F;C	F,88a;A	f,(K)(F);X$4,G,I;C E,8a;A I,16a;O ·gcasmFwdFn33588(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),G;C	88a,F;A(G)(F),J;C	·_consts+560(SB),L;A	J,(G)(L);A(G)(F),G;Q$0,G;AT	a1;C	K,E;C	f,I;C$8742171,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn3097(SB)
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),E
A	l1+12(FP),I
C	G,K;C	E,F;C$2,E;R	a5;a1:A	E,76a;C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,84a;H$28,E,K;s$-8,K,I
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	32(K),F;H$16,E,J;D	J,J;A	84a,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);V	G,a4;A	E,80a;C	F,96a;H$20,E,I;C	K,E;A	76a,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	80a,E
C	m+0(FP),K
A	84a,G;C	96a,F;a4:
A	l1+12(FP),I
D	I,J;A	E,(F)(J);H	G,E,E;H$20,E,E;D	E,E;k	f,(F)(E);C$262,E;a5:H$8,I,I;D	I,I;A	E,(F)(I);C	K,I;a6:A	72a,E;A	E,80(I)
d(Z)

TEXT ·Fn3308(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	a7;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,68a;C	32(E),K;X$16,G,F;A	F,76a;A	F,80(E);X$4,G,G;D	G,G;C	G,80a;A	f,(K)(G);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),J
A	l0+8(FP),L
H$28,L,P;D	P,P;A(J)(P),I;H$24,L,P;D	P,P;c(J)(P),P;C	·_consts+568(SB),T;A(J)(T),T;A	68a,W;X$12,W,U;D	U,U;A	T,(J)(U);A	76a,F;D	F,T;X$4,W,W;A	W,(J)(T);H$16,L,J;Q$8,P;t	EQ,J,f,K;C$9242667,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a2;AV$1,E;l	a4;C	32(J),K;C	80a,G;A(K)(G),G;D	G,G;A(K)(G),K;A	K,72a;X$16,K,I;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),F;A	72a,J;X$8,J,J;D	J,J;A(F)(J),I;V	I,a1;D	I,G;A(F)(G),G;H$32,G,G;D	G,G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	a6;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a5;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),I
A	l1+12(FP),G
H$8,G,F;D	F,F;C$4,J;A	J,(I)(F);D	G,G;A	E,E;C	E,(I)(G);C	K,J;R	a4;a1:C	f,I;C$8927173,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;V	J,a3;a2:
d(Z)
a3:C	F,J;a4:A	68a,E;A	E,80(J)
d(Z)
a5:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn3311(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	a7;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,68a;C	32(E),K;X$16,G,F;A	F,76a;A	F,80(E);X$4,G,G;D	G,G;C	G,80a;A	f,(K)(G);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),J
A	l0+8(FP),L
H$28,L,P;D	P,P;A(J)(P),I;H$24,L,P;D	P,P;c(J)(P),P;C	·_consts+568(SB),T;A(J)(T),T;A	68a,W;X$12,W,U;D	U,U;A	T,(J)(U);A	76a,F;D	F,T;X$4,W,W;A	W,(J)(T);H$16,L,J;Q$8,P;t	EQ,J,f,K;C$9242667,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a2;AV$1,E;l	a4;C	32(J),K;C	80a,G;A(K)(G),G;D	G,G;A(K)(G),K;A	K,72a;X$16,K,I;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),F;A	72a,J;X$8,J,J;D	J,J;A(F)(J),I;V	I,a1;D	I,G;A(F)(G),G;H$52,G,G;D	G,G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	a6;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a5;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),I
A	l1+12(FP),G
H$8,G,F;D	F,F;C$4,J;A	J,(I)(F);D	G,G;A	E,E;C	E,(I)(G);C	K,J;R	a4;a1:C	f,I;C$8927173,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;V	J,a3;a2:
d(Z)
a3:C	F,J;a4:A	68a,E;A	E,80(J)
d(Z)
a5:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn33158(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	K,F;A(G)(F),J;Q$0,J;AT	a0;C	f,E;R	a5;a0:H$128,I,J;D	J,J;A(G)(J),L;M	L,a4
C	E,m+0(FP)
A	I,l0+8(FP)
C	F,80a;C	J,72a;C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn34499(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),G;C	80a,F;A(G)(F),G;Q$0,G;AT	a1;C	f,E;R	a5;a1:A	E,68a;C	K,E;C$84,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:C	f,E
A E,r0+16(FP)
d(Z)
a3:C	32(K),I;V	E,a6;H$16,E,K;D	K,K;C	f,(I)(K);H$8,E,K;D	K,K;C	f,(I)(K);D	E,K;C	f,(I)(K);H$32,E,K;D	K,K;C	f,(I)(K);H$40,E,K;D	K,K;C	f,(I)(K);H$48,E,K;D	K,K;C	f,(I)(K);H$56,E,K;D	K,K;C	f,(I)(K);H$64,E,K;D	K,K;C	f,(I)(K);H$72,E,K;D	K,K;C	f,(I)(K);H$80,E,K;D	K,K;A	f,(I)(K);H$28,E,K;D	K,K;C$301989888,F;A	F,(I)(K);H$24,E,K;D	K,K;A	68a,F;A	F,(I)(K);C	72a,K;A	E,(I)(K);C	E,L;C	I,G
A	l0+8(FP),I
a4:H$16,I,I;D	I,I;A	L,(G)(I);C$1,E;a5:
A E,r0+16(FP)
d(Z)
a6:C	80a,K;C$7,G;A	G,(I)(K);C	72a,K;A	f,(I)(K);C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn33746(SB),$80-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;Q	I,K;l	a8;C	32(E),F;D	I,J;A(F)(J),J;X$4,J,J;D	J,J;A(F)(J),J;H$4,J,J;D	J,J;A(F)(J),J;D	K,L;A(F)(L),L;X$4,L,L;D	L,L;A(F)(L),L;H$4,L,L;D	L,L;A(F)(L),L;Q	J,L;l	a0;C	f,I;R	a7;a0:H$8,I,J;D	J,J;u(F)(J),J;C	J,L;AI$0,L,a1;H$8,K,G;D	G,G;u(F)(G),G;AO$0,G,a4;C	f,I;R	a7;a1:H$8,K,L;D	L,L;u(F)(L),L;AI$0,L,a2;C	f,I;R	a7;a2:H$12,I,P;D	P,P;A(F)(P),P;H$12,K,T;D	T,T;A(F)(T),T;AD	J,W;AH$5,W,$27,U;AD	L,L;AH$5,L,$27,Y;Q$0,W;t	LT,P,U,P;Q$0,L;t	LT,T,Y,T;Q	P,T;l	a3;C	f,I;R	a7;a3:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
H$20,K,T;D	T,T;A(F)(T),T;s$2,L,L;H$20,I,W;D	W,W;A(F)(W),F;s$2,J,J;H	P,P,G;H$10,K,P;H$10,I,W;Q$0,L;t	NE,P,T,K;Q$0,J;t	NE,W,F,I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E;M	E,a6
C	m+0(FP),I
C	32(I),F
A	l0+8(FP),I
A	l1+12(FP),K
a4:H$68,I,G;D	G,G;A(F)(G),G;H$68,K,J;D	J,J;A(F)(J),J;Q	G,J;l	a5;C	f,I;R	a7;a5:H$72,I,I;D	I,I;A(F)(I),I;H$72,K,K;D	K,K;A(F)(K),K;Q	I,K;AA	EQ,I;R	a7;a6:C	f,I;a7:C	I,E
A E,r0+16(FP)
d(Z)
a8:C$1,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn34175(SB),$64-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A	80(E),J;A	96(E),L;X	L,J,L;Q$65536,L;AS	a0;O Hp0(SB);R	ad;a0:C	32(E),L;X$32,J,J;A	J,80(E);D	F,F;A(L)(F),J;Q$0,J;AL	a6;D	K,J;A(L)(J),P;H$32,P,P;D	P,P;A(L)(P),L;w	56(E),(P,T);v	T,L;AG	ac;H	L<<4,P,L;w(L),(L,q);C	Ty9(SB),P;v	P,L;g	ab
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	F,48a;C	J,40a;C(q),G;C	K,I;O(G)
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),L
A	l2+16(FP),G
D	G,P;A(L)(P),P;AO$31,P,a5;H$8,G,T;D	T,T;A(L)(T),T;Q	P,T;Ah	a5;H$12,G,P;D	P,P;A(L)(P),P;Q	T,P;Ah	a5;H$4,G,T;D	T,T;A(L)(T),T;Q	P,T;Ah	a5;Q	T,E;Ah	a5;V	P,a2;C	40a,F;A(L)(F),F;H$36,F,F;D	F,F;A(L)(F),F;w	56(K),(J,L);v	L,F;AG	aa;H	F<<4,J,F;w(F),(E,q);C	Ty4(SB),I;v	I,E;g	a9;C(q),G;X$1,P,F;C	K,E
A	l1+12(FP),I
C	F,K;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a3;s$64512,E,L;C$55296,P;Q	P,L;g	a1;C	G,E;R	a6;a1:C	32(G),L;C	G,K
A	l2+16(FP),G
a2:
A	l0+8(FP),I
D	I,P;A(L)(P),P;H$48,P,P;D	P,P;A(L)(P),L;w	56(K),(P,T);v	T,L;AG	a8;H	L<<4,P,L;w(L),(E,q);C	Ty11(SB),L;v	L,E;g	a7;C(q),L;C	K,E
A	l1+12(FP),K
C$1,F;C	F,J;O(L)
C	m+0(FP),L
A	40(L),P;V	P,a4;a3:
d(Z)
a4:C	L,E;R	a6;a5:C	48a,E;C$1,I;A	I,(L)(E);C	K,E;a6:A	80(E),I;H$32,I,I;A	I,80(E)
d(Z)
a7:C	L,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	L,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Aa$0;R	ad

TEXT ·Fn34432(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	at;a0:C	32(E),J;X$16,F,L;A	L,80(E);D	K,L;A(J)(L),P;Q$0,P;AL	a7;X$4,F,P;D	P,P;A	f,(J)(P);D	I,T;A(J)(T),T;H$20,T,T;D	T,T;A(J)(T),J;w	56(E),(T,W);v	W,J;AG	as;H	J<<4,T,J;w(J),(J,q);C	Ty0(SB),T;v	T,J;g	ar
C	E,m+0(FP)
A	I,l0+8(FP)
A	F,84a;C	L,96a;C	P,88a;C(q),J;X$4,F,F;C	K,G;C	F,K;O(J)
C	m+0(FP),F
A	40(F),J;M	J,a6;C	32(F),G;C	88a,J;A(G)(J),J;M	E,a1;C	f,E;R	al;a1:C	96a,L;A(G)(L),G;Q$0,G;AT	a2;C	f,E;R	al;a2:A	E,72a;AI$31,J,a3;C	E,I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),F
C	E,J;a3:A	J,80a
A	l0+8(FP),G
H$4,G,I;A	I,76a;H$1,J,K;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn35525(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),I;V	E,a5;A	80a,K;Q$0,K;AT	ag;s$7,K,F;M	F,a4;C	E,L;C	K,F;C	L,P;A	72a,J;R	ac;a4:A	72a,J;C	E,L;R	ab;a5:C	96a,K;C$7,F;A	F,(I)(K);C	f,E;R	a9;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	f,I;a8:A	F,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a9:A	84a,F;C	E,I;C	G,E;R	a8;aa:X$1,F,F;C	P,E;ab:D	J,P;c(I)(P),P;D	E,T;AD	P,(I)(T);H$2,E,P;H$1,J,J;Q$1,F;g	aa;s$-8,K,F;ac:Q$8,K;AG	ad;C	L,E;R	ag;ad:H$8,F,F;R	af;ae:H$8,J,J;H$16,P,P;af:D	J,T;c(I)(T),T;D	P,W;AD	T,(I)(W);H$1,J,T;D	T,T;c(I)(T),T;H$2,P,W;D	W,W;AD	T,(I)(W);H$2,J,T;D	T,T;c(I)(T),T;H$4,P,W;D	W,W;AD	T,(I)(W);H$3,J,T;D	T,T;c(I)(T),T;H$6,P,W;D	W,W;AD	T,(I)(W);H$4,J,T;D	T,T;c(I)(T),T;H$8,P,W;D	W,W;AD	T,(I)(W);H$5,J,T;D	T,T;c(I)(T),T;H$10,P,W;D	W,W;AD	T,(I)(W);H$6,J,T;D	T,T;c(I)(T),T;H$12,P,W;D	W,W;AD	T,(I)(W);H$7,J,T;D	T,T;c(I)(T),T;H$14,P,W;D	W,W;AD	T,(I)(W);X$8,F,F;Q$8,F;AL	ae;C	L,E;ag:H	K<<1,E,F;D	F,F;AD	f,(I)(F);AV$1,K;Ah	ak
A	l0+8(FP),F
H$8,F,J;D	J,J;u(I)(J),L;C	L,P;AI$4,P,ak;H$16,F,T;D	T,T;A(I)(T),T;s$2,L,W;Q$0,W;C$29,W;t	NE,W,T,T;AV$1,K;g	aj;H$20,F,K;D	K,K;A(I)(K),K;AI$1,P,ah;H$10,F,K;ah:Q$0,T;AT	ai;C	K,E;R	aq;ai:C	K,E;R	ap;aj:Q	T,K;t	LT,K,T,K;R	am;ak:C	G,F;A	76a,E;al:C	F,G;R	a9;am:Q$1023,K;AL	an;s$31,L,F;AF	K<<5,F,K;R	ao;an:H$12,F,F;D	F,F;A	K,(I)(F);AF$-32,P,K;ao:C$65519,F;s	F,K,K;AD	K,(I)(J);R	ak;ap:X	E,K,T;Am$1,T,$31,K;R	am;aq:D	K,W;u(I)(W),W;V	W,ap;H$2,K,K;H	T<<1,E,W;Q	K,W;AQ	aq;R	ap;ar:C	J,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);as:O	Tbnd(SB);at:Aa$0;R	at

TEXT ·Fn3459(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	aa;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,64a;X$64,G,K;A	K,84a;A	K,80(E);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a5;C	32(E),K
A	l0+8(FP),G
H$28,G,F;D	F,F;A(K)(F),F;V	F,a1;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),K;M	K,a5;R	a7;a1:H$16,G,G;D	G,G;A(K)(G),K;A	K,80a;X$40,K,I;A	I,76a;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a5;C	32(E),F;A	80a,J;X$32,J,L;D	L,L;A(F)(L),I;V	I,a4;D	I,G;A(F)(G),G;H$96,G,G;D	G,G;A(F)(G),G;w	56(E),(F,L);v	L,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a8;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a5;A	84a,I;C	E,G;C	K,E;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;A	E,72a;A	80a,F;X$36,F,K;A	K,68a;C	E,I;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn3116(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;C	32(G),F;V	E,a2
A	l1+12(FP),K
D	K,J;A	E,(F)(J);H$4,E,J;D	J,J;c(F)(J),J;s$64,J,J;Q$0,J;C$6,J;C$262,L;t	NE,J,L,J;R	a3;a2:A	68a,J;D	J,J;A(F)(J),K;C	G,E;A	76a,I;C$8850456,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn3102(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),F
A	l1+12(FP),K
C	E,G;C$2,J;a3:H$8,K,K;D	K,K;A	J,(F)(K);C	G,E;A	72a,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;C	K,I;R	a7;a4:C	f,I;C$8641601,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;V	J,a6;a5:
d(Z)
a6:C	F,I;a7:A	64a,E;A	E,80(I)
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn34711(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$4,I,F;D	F,F;A(G)(F),J;H$8,J,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),P;Q$0,P;AL	a1;H$712,I,P;D	P,P;A(G)(P),T;Q$99,T;Ah	a0;C$66051,K;A	K,(G)(L);H$12,J,K;D	K,K;A(G)(K),K;V	K,a1;H$40,K,F;D	F,F;AD	f,(G)(F);H$8,K,F;D	F,F;AD	f,(G)(F);H$20,I,I;D	I,I;C(G)(I),I;D	K,K;C	I,(G)(K);C	f,E
A E,r0+16(FP)
d(Z)
a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	F,80a;C	P,72a;H$1,T,K;A	K,(G)(P);C$120,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a3;C	32(K),F;M	E,a2;C	80a,I;A(F)(I),I;H$8,I,I;D	I,I;A(F)(I),I;D	I,I;C$7,K;A	K,(F)(I);C	72a,I;A(F)(I),I
A	l0+8(FP),K
H	I<<2,K,I;H$312,I,I;D	I,I;A	f,(F)(I);a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	80a,J;A(F)(J),J;H$8,J,J;D	J,J;A(F)(J),G;C	E,I;C	K,E
A	l1+12(FP),K
C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn34699(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:C	32(F),I;C	72a,K;A(I)(K),K
A	l0+8(FP),G
H	K<<2,G,K;H$312,K,K;D	K,K;A	E,(I)(K)
A E,r0+16(FP)
d(Z)

TEXT ·Fn34760(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),L;A	96(E),P;X	P,L,P;Q$65536,P;AS	a0;O Hp0(SB);R	ak;a0:C	32(E),P;X$64,L,T;A	T,80(E);D	I,W;A(P)(W),U;H$52,U,U;D	U,U;A(P)(U),P;w	56(E),(U,Y);v	Y,P;AG	aj;H	P<<4,U,P;w(P),(P,q);C	Ty0(SB),U;v	U,P;g	ai
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	F,l3+20(FP)
A	J,l4+24(FP)
A	L,72a;A	T,80a;C	W,96a;C(q),F;C	G,K;C	J,G;O(F)
C	m+0(FP),F
A	40(F),J;M	J,a5;C	32(F),G;V	E,a2;A	80a,K;D	K,J;C$26254004,L;A	L,(G)(J);A	72a,J;X$60,J,L;D	L,L;C$2,P;AD	P,(G)(L);D	E,L;A(G)(L),P;H$16,P,P;D	P,P;A(G)(P),G;w	56(F),(P,T);v	T,G;AG	ah;H	G<<4,P,G;w(G),(G,q);C	Ty4(SB),I;v	I,G;g	ag;A	E,76a;C	L,88a;C(q),G;C	E,I;C	F,E;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a5;C	32(E),G;C	88a,F;A(G)(F),F;H$4,F,F;D	F,F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	af;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),I;v	I,G;g	ae;C(q),K;A	76a,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a5;C	32(E),L;C	96a,P;A(L)(P),T;H$60,T,T;D	T,T;A(L)(T),L;w	56(E),(T,W);v	W,L;AG	ad;H	L<<4,T,L;w(L),(L,q);C	Ty3(SB),I;v	I,L;g	ac;C(q),L
A	l0+8(FP),I
A	l1+12(FP),K
A	80a,G
A	l3+20(FP),F
A	l4+24(FP),J
O(L)
C	m+0(FP),L
A	40(L),P;M	P,a5;V	E,a1;w	56(L),(F,J);C	32(L),P;C	96a,T;A(P)(T),T;H$36,T,T;D	T,T;A(P)(T),P;v	J,P;AG	ab;H	P<<4,F,F;w(F),(F,q);C	Ty0(SB),I;v	I,F;g	aa;C(q),F
A	l0+8(FP),I
C	E,K
A	l4+24(FP),G
C	L,E;O(F)
C	m+0(FP),F
A	40(F),J;M	J,a5;A	E,84a;C	F,E;A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;C	K,E;A	84a,I;R	a7;a1:C	L,E;A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a5;C	32(E),G;R	a3;a2:C	F,E;a3:
A	l1+12(FP),I
M	I,a4;C	f,I;R	a7;a4:D	I,F;A(G)(F),F;H$4,F,F;D	F,F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	a8;C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;V	G,a6;a5:C	f,E
A E,r0+32(FP)
d(Z)
a6:C	K,E;C	f,I;a7:A	72a,K;A	K,80(E);C	I,E
A E,r0+32(FP)
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	F,E;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	L,E;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	G,E;C	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:C	G,E;C	Ty1(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:C	P,E;C	U,I;C	Ty1(SB),K;O	Tsig(SB);aj:O	Tbnd(SB);ak:Aa$0;R	ak

TEXT ·Fn34829(SB),$112-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),T;A	80(E),W;X$16,W,U;A	U,80(E);X$4,W,U;D	U,U;A	K,(T)(U);D	F,U;A(T)(U),Y;Q$0,Y;AL	a9;H$8,I,Y;D	Y,Y;u(T)(Y),Y;C	Y,j;AD	Y,Y;C$17,n;AM	n,j;l	a0;C	f,r;R	a2;a0:AI$1,Y,a1;H$10,I,r;R	a2;a1:H$20,I,r;D	r,r;A(T)(r),r;a2:H$12,I,AK;D	AK,AK;A(T)(AK),AK;AH$5,Y,$27,AC;Q$0,Y;t	LT,AK,AC,K;AM	n,j;V	K,a3;D	r,r;u(T)(r),r;Q$2,r;AG	a8;AM	n,j;a3:l	a4;C	f,T;R	a6;a4:AI$1,Y,a5;H$10,I,T;R	a6;a5:H$20,I,U;D	U,U;A(T)(U),T;a6:
C	E,m+0(FP)
A	W,100a;X$4,W,W;C	T,I;C	f,J;C$1,L;C	F,P;C	G,F;C	W,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn34830(SB)
C	m+0(FP),T
A	40(T),W;M	W,a7;C	T,E;A	100a,W;R	a9;a7:
d(Z)
a8:C$1,I;A	I,(T)(U);a9:A	W,80(E)
d(Z)

TEXT ·Fn34861(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;Q	I,K;l	a3;C	32(E),G;D	I,F;A(G)(F),F;X$4,F,F;D	F,F;A(G)(F),F;H$4,F,F;D	F,F;A(G)(F),F;D	K,J;A(G)(J),J;X$4,J,J;D	J,J;A(G)(J),J;H$4,J,J;D	J,J;A(G)(J),J;Q	F,J;g	a2;H$4,I,F;D	F,F;A(G)(F),F;H$4,K,J;D	J,J;A(G)(J),J;Q	F,J;g	a1;H$36,I,F;D	F,F;A(G)(F),F;Q$0,F;AT	a0;C$60,E;C	f,J;R	a6;a0:C$1,E;R	a4;a1:C	f,E;R	a4;a2:C	f,E;R	a4;a3:C$1,E
A E,r0+16(FP)
d(Z)
a4:
A E,r0+16(FP)
d(Z)
a5:X$1,F,F;H$2,E,E;H$4,J,J;a6:H	I,E,L;D	L,L;u(G)(L),L;H	K,E,P;D	P,P;u(G)(P),P;Q	L,P;g	a7;H	I,J,L;H$40,L,P;D	P,P;A(G)(P),P;H	K,J,T;H$40,T,W;D	W,W;A(G)(W),W;Q	P,W;g	a7;H$16,L,L;D	L,L;A(G)(L),L;H$16,T,P;D	P,P;A(G)(P),P;Q	L,P;g	a7;Q$1,F;g	a5;C$1,E;R	a4;a7:C	f,E;R	a4

TEXT ·Fn34875(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$328,I,J;D	J,J;C	J,80a;A(F)(J),L;M	L,a0;C$80,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a1;C	32(K),G
A	l0+8(FP),F
H$344,F,J;D	J,J;A	E,(G)(J);V	E,a5;C	80a,J;C$10,L;A	L,(G)(J);C	K,E;C	F,I
A	l1+12(FP),K
C	G,F
A	l2+16(FP),G
a0:H$344,I,P;D	P,P;H$332,I,T;D	T,T;A(F)(T),W;A(F)(P),U;Q	W,L;AL	a3;C	P,72a;A	U,60a;C	T,64a;AR$4,L,K;C	U,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn34279(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a2;a1:
d(Z)
a2:C	32(G),I;C	72a,K;A	E,(I)(K);V	E,a4;C	80a,K;A(I)(K),G;H	G,G,G;A	G,(I)(K);C	64a,K;A(I)(K),W
A	l2+16(FP),G
C	K,T;C	I,F;C	E,U
A	l1+12(FP),K
a3:H	W<<3,U,E;H$4,E,I;D	I,I;A	G,(F)(I);D	E,E;A	K,(F)(E);A(F)(T),E;H$1,E,E;A	E,(F)(T)
d(Z)
a4:
A	l0+8(FP),E
H$340,E,E;D	E,E;C$7,G;A	G,(I)(E);A	60a,E;A	E,(I)(K)
d(Z)
a5:H$340,F,E;D	E,E;C$7,I;A	I,(G)(E)
d(Z)

TEXT ·Fn34921(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;Q$2,K;AL	a6;C	32(E),G;C$55295,F;Q	F,I;AQ	a0;AH$4,I,$28,F;s$268435454,F,F;C	·_consts+2032(SB),J;H	J,F,F;D	F,F;u(G)(F),F;s$31,I,I;H	F<<2,I,I;R	a5;a0:C$65535,F;Q	F,I;AQ	a3;C$56320,F;Q	F,I;AG	a1;C$640,E;R	a2;a1:C	f,E;a2:AH$4,I,$28,F;s$268435454,F,F;H	F,E,F;C	·_consts+2032(SB),J;H	J,F,F;D	F,F;u(G)(F),F;s$31,I,I;H	F<<2,I,I;R	a5;a3:C$1114111,F;Q	F,I;AW	a4;C$6052,I;R	a5;a4:AH$10,I,$22,F;s$4194302,F,F;AH$4,I,$28,J;s$126,J,J;w	·_consts+2032(SB),(L,P);H	F,P,F;D	F,F;u(G)(F),F;H	F<<1,J,F;H	F,L,F;D	F,F;u(G)(F),F;s$31,I,I;H	F<<2,I,I;a5:C	·_consts+2032(SB),F;H	I<<1,F,I;D	I,I;u(G)(I),I;AR$2,K,K;H	I<<2,K,I;C	·_consts+2048(SB),K;H	I,K,I;D	I,I;A(G)(I),I;R	a7;a6:C	f,I;a7:C	I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn34925(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;Q$159,I;AW	a6;C	32(E),K;C$55295,G;Q	G,I;AQ	a0;AH$4,I,$28,G;s$268435454,G,G;C	·_consts+2056(SB),F;H	F,G,G;D	G,G;u(K)(G),G;s$31,I,I;H	G<<2,I,I;R	a5;a0:C$65535,G;Q	G,I;AQ	a3;C$56320,G;Q	G,I;AG	a1;C$640,E;R	a2;a1:C	f,E;a2:AH$4,I,$28,G;s$268435454,G,G;H	G,E,G;C	·_consts+2056(SB),F;H	F,G,G;D	G,G;u(K)(G),G;s$31,I,I;H	G<<2,I,I;R	a5;a3:C$1114111,G;Q	G,I;AW	a4;C$4756,I;R	a5;a4:AH$10,I,$22,G;s$4194302,G,G;AH$4,I,$28,F;s$126,F,F;w	·_consts+2056(SB),(J,L);H	G,L,G;D	G,G;u(K)(G),G;H	G<<1,F,G;H	G,J,G;D	G,G;u(K)(G),G;s$31,I,I;H	G<<2,I,I;a5:C	·_consts+2056(SB),G;H	I<<1,G,I;D	I,I;u(K)(I),I;s$31,I,I;Q$12,I;AA	EQ,E
A E,r0+16(FP)
d(Z)
a6:Q$9,I;AA	EQ,K;Q$32,I;AA	EQ,I;AF	I,K,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn34960(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$92,I,F;D	F,F;H$84,I,J;D	J,J;A(G)(F),L;A(G)(J),P;V	P,a0;H$88,I,T;D	T,T;A(G)(T),W;H$1,L,U;Q	L,W;AT	a3;R	a1;a0:C	L,E
A E,r0+16(FP)
d(Z)
a1:A	U,(G)(F);X	L,W,I;X$1,I,I;H	I<<1,P,I;D	I,I;AD	K,(G)(I);C	U,E
A E,r0+16(FP)
d(Z)
a2:C	G,W;a3:H	W,W,G;Q	U,G;AT	a2
C	E,m+0(FP)
A	K,l1+12(FP)
C	F,104a;A	L,76a;C	J,96a;A	U,84a;C	T,88a;A	G,72a;AR$2,W,I;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;C	32(K),F;V	E,a5;A	E,80a;C	104a,J;A(F)(J),L;C	96a,P;A(F)(P),T;C	88a,W;A(F)(W),U;Q$0,L;AT	a4;C	F,112a;H	L,L,G;A	72a,F;X	L,F,F;H	F<<1,E,I;X	L,U,F;H	F<<1,T,F;C	K,E;C	F,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),K
C	112a,F;C	96a,P;a4:A(F)(P),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),G;M	G,a6;C	32(K),G;C	88a,I;A	72a,W;A	W,(G)(I);C	96a,I;A	80a,P;A	P,(G)(I)
A	l1+12(FP),K
C	104a,F;A	76a,L;A	84a,U;R	a1;a5:C	96a,G;A(F)(G),I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:C	f,E
A E,r0+16(FP)
d(Z)
a7:C	32(K),I;C	96a,K;C	f,(I)(K);C	104a,K;A(I)(K),E
A E,r0+16(FP)
d(Z)

TEXT ·Fn35133(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	ac;a0:
C	E,m+0(FP)
C	32(E),J;X$32,F,F;A	F,80(E);H$8,K,F;D	F,F;c(J)(F),F;V	F,a1;C$9269271,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35036(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a9;R	a7;a1:
A	I,l0+8(FP)
A	G,l2+16(FP)
C$9269271,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn35000(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;C	32(G),F
A	l2+16(FP),J
D	J,J;A(F)(J),L;Q$0,L;AL	a9;A	E,76a;C	J,80a
A	l0+8(FP),L
H$52,L,P;D	P,P;C	f,(F)(P);H$44,L,P;D	P,P;C	f,(F)(P);C	·_consts+2072(SB),P;A(F)(P),P;V	P,a2;C	·_consts+2080(SB),T;w	56(G),(W,U);A(F)(T),I;v	U,P;AG	ab;H	P<<4,W,F;w(F),(F,q);C	Ty4(SB),P;v	P,F;g	aa;C(q),F;C	G,E;C$16,K;O(F)
C	m+0(FP),G
A	40(G),F;M	F,a7;C	32(G),K;R	a3;a2:C	G,E;C$16,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;C	G,K
C	m+0(FP),G
a3:V	E,a4;D	E,F;C	f,(K)(F);H$8,E,F;D	F,F;C	f,(K)(F);R	a5;a4:C	f,E;a5:
A	l0+8(FP),F
H$8,F,F;D	F,F;A	E,(K)(F);V	E,a6;D	E,E;A	76a,I;A	I,(K)(E);R	a9;a6:C	G,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn35002(SB)
C	m+0(FP),K
A	40(K),G;V	G,a8;a7:
d(Z)
a8:C	32(K),E;C	80a,I;C$7,G;A	G,(E)(I);C	K,G;a9:A	80(G),E;H$32,E,E;A	E,80(G)
d(Z)
aa:C	F,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn35194(SB),$96-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A	80(E),P;A	P,76a;X$16,P,T;A	T,80(E);V	G,a7
A	G,l2+16(FP)
A	F,l3+20(FP)
M	L,a0;X$4,P,L;a0:
A	I,l0+8(FP)
A	K,l1+12(FP)
A	J,l4+24(FP)
A	L,80a;C	J,G;C	L,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35195(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a9
A	l2+16(FP),L
Q$2,L;C$57343,L;C$56319,P;t	EQ,L,P,L
A	l1+12(FP),P
Q	L,P;AT	a1;A	76a,K;R	a8;a1:C$55295,T;Q	T,E;AS	a2;A	76a,K;R	a8;a2:C	32(J),T;A	80a,W;D	W,W;A(T)(W),U
A	l3+20(FP),Y
Q	U,Y;g	a3;Q	L,E;AZ	a5;A	76a,K;R	a8;a3:C$55296,U;Q	U,P;AS	a4;A	76a,K;C$55295,E;R	a8;a4:A	Y,(T)(W);Q	L,E;AQ	a6;a5:A	L,84a;H$1,L,K;A	76a,L;X$8,L,F;C	J,E
A	l0+8(FP),I
A	l4+24(FP),G
C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35195(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a9;C	32(J),I;A	76a,K;X$8,K,G;D	G,G;A(I)(G),I
A	l3+20(FP),G
Q	I,G;A	84a,I;t	EQ,E,I,E;R	a8;a6:A	76a,K;C	L,E;R	a8;a7:C	J,G;C	L,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35195(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a9;A	76a,K;a8:A	K,80(J)
A E,r0+32(FP)
d(Z)
a9:C	f,E
A E,r0+32(FP)
d(Z)

TEXT ·Fn35236(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	am;a0:C	32(E),J;X$32,F,F;A	F,80(E);H$16,I,F;D	F,F;A(J)(F),F;V	F,aa;w	56(E),(J,L);v	L,F;AG	al;H	F<<4,J,F;w(F),(F,q);C	Ty0(SB),J;v	J,F;g	ak
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(q),F;O(F)
C	m+0(FP),F
A	40(F),J;M	J,a9;V	E,ab;A	E,64a;C	32(F),G
A	l1+12(FP),J
D	J,J;C	J,80a
A	l0+8(FP),L
D	L,L;C	L,72a;A(G)(J),P;A	P,68a;A(G)(L),I;V	I,a1;D	I,T;A(G)(T),T;Q	P,T;AL	a3;H$13,P,K;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn34279(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a9;C	32(G),I;R	a2;a1:H$13,P,I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;C	32(K),I;C	K,G;a2:C	72a,K;A	E,(I)(K);V	E,a8;D	E,K;A	68a,F;H$9,F,F;A	F,(I)(K);C	80a,K;A(I)(K),P;C	G,F;C	I,G;C	E,I;A	64a,E;a3:H$1,P,K;H$4,I,J;Q$0,K;AT	ad;AI$0,K,a6;D	E,K;u(G)(K),K;Q$127,K;AQ	a4;AH$3,K,$29,L;s$8188,L,L;C	·_consts+2088(SB),T;H	L,T,L;D	L,L;A(G)(L),L;D	L,L;A	K,T;s$31,T,T;Ag	T,L,L;AO$0,L,a5;a4:C	f,K;a5:D	J,L;k	K,(G)(L);H$2,E,E;H$5,I,I;C	P,K;R	a7;a6:C	J,I;C	K,L;C	P,K;C	L,P;a7:V	K,ad;H$2,P,K;R	af;a8:
A	l2+16(FP),K
D	K,K;C$7,F;A	F,(I)(K);C	f,E;R	ac;a9:C	f,E
A E,r0+24(FP)
d(Z)
aa:D	G,I;C$16,K;A	K,(J)(I);C	E,F;ab:C	F,G;C	f,E;ac:A	80(G),I;H$32,I,I;A	I,80(G)
A E,r0+24(FP)
d(Z)
ad:C	F,G;C	J,E;R	ac;ae:H$4,E,E;H$2,I,I;af:D	E,L;u(G)(L),L;Q$127,L;AQ	ag;AH$3,L,$29,P;s$8188,P,P;C	·_consts+2088(SB),T;H	P,T,P;D	P,P;A(G)(P),P;D	P,P;A	L,T;s$31,T,T;Ag	T,P,P;AO$0,P,ah;ag:C	f,L;ah:D	I,P;k	L,(G)(P);H$2,E,L;D	L,L;u(G)(L),L;Q$127,L;AQ	ai;AH$3,L,$29,P;s$8188,P,P;C	·_consts+2088(SB),T;H	P,T,P;D	P,P;A(G)(P),P;D	P,P;A	L,T;s$31,T,T;Ag	T,P,P;AO$0,P,aj;ai:C	f,L;aj:H$1,I,P;D	P,P;k	L,(G)(P);X$2,K,K;Q$2,K;AL	ae;R	ad;ak:C	F,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);al:O	Tbnd(SB);am:Aa$0;R	am

TEXT ·Fn35368(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),K;X$16,K,G;C	32(E),F;A	G,80(E);M	I,a0;C$28251604,I;a0:
C	E,m+0(FP)
A	K,60a;H$24,I,G;D	G,G;A(F)(G),J;M	J,ab;A	I,56a;C	G,64a;C	·_consts+2096(SB),J;A(F)(J),J;AV$1,J;l	a1;X$4,K,G;D	G,G;C$22867,J;A	J,(F)(G);X$8,K,G;D	G,G;X$4,K,J;A	J,(F)(G);X$8,K,I;C E,8a;A I,16a;O ·gcasmFwdFn35360(SB)
C	m+0(FP),E
A	40(E),K;M	K,ac;C	32(E),F;a1:C	·_consts+2104(SB),K;A(F)(K),I;A	I,52a;C E,8a;A I,16a;O ·gcasmFwdFn35364(SB)
C	m+0(FP),E
A	40(E),K;M	K,ac;C	32(E),K;C	64a,G;A(K)(G),F;M	F,a2;A	56a,F;H$16,F,J;D	J,J;C	f,(K)(J);H$8,F,J;D	J,J;C	f,(K)(J);D	F,J;C	f,(K)(J);C	·_consts+2112(SB),J;A(K)(J),L;A	F,(K)(J);H$28,F,J;D	J,J;A	L,(K)(J);A	F,(K)(G);a2:A	52a,G;D	G,J;A(K)(J),J;AM$15,J;g	a3;C	f,L;C	f,I;R	a8;a3:C	·_consts+1680(SB),L;A(K)(L),L;C$28255056,P;Q	P,L;l	a4;A	J,48a;A	F,44a;C E,8a;O ·gcasmFwdFn37797(SB)
C	m+0(FP),E
C	32(E),K;A	52a,G;A	44a,F;A	48a,J;a4:C	·_consts+1688(SB),L;A(K)(L),L;H$4,G,P;D	P,P;A(K)(P),P;s$1073741823,P,T;Q	T,L;g	aa;s$3,J,L;Q$1,L;g	a5;H$20,G,L;D	L,L;A(K)(L),T;M	T,a9;a5:AI$7,J,a6;C	·_consts+1696(SB),L;H$16,G,T;A	T,(K)(L);a6:H	P,P,L;s	J<<29,L,L;Am$31,L,$1,L;H$12,G,P;D	P,P;A(K)(P),P;H$16,G,T;D	T,T;A(K)(T),T;D	P,W;A	T,(K)(W);s$2147483647,L,L;C$28255128,W;Q	W,T;g	a7;AM$15,J;C$28255056,I;R	a8;a7:X$4,T,T;D	T,T;A	P,(K)(T);AM$15,J;C$28255056,I;a8:H$4,G,G;D	G,G;A	L,(K)(G);l	aa;AI$7,J,aa;H$80,I,G;D	G,G;A	f,(K)(G);R	aa;a9:X$1,T,G;A	G,(K)(L);aa:C	F,J;ab:C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn35364(SB)
C	m+0(FP),K
A	40(K),G;M	G,ac;A	60a,E;A	E,80(K)
d(Z)
ac:
d(Z)

TEXT ·Fn35485(SB),$144-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,64a;X$32,L,P;A	P,80(E);X$8,L,P;D	P,P;C	P,128a;A	f,(J)(P);X$20,L,P;H$12,I,T;D	T,T;C	T,120a;A(J)(T),T;D	P,P;C	P,112a;A	T,(J)(P);H$16,I,P;D	P,P;C	P,104a;A(J)(P),P;X$12,L,T;D	T,T;C	T,96a;A	P,(J)(T);H$4,I,P;D	P,P;C	P,88a;A(J)(P),P;H$4,P,P;D	P,P;A(J)(P),P;X$16,L,T;D	T,T;C	T,80a;A	P,(J)(T);s$-3,K,K;X$1,L,G;A	G,76a;X$8,L,F;A	F,72a;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35461(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a1;X$91,E,L;Q$1,L;AW	a0;C	32(J),I;C	112a,K;A(I)(K),K;C	120a,G;A	K,(I)(G);C	88a,K;A(I)(K),K;C	80a,G;A(I)(G),G;H$4,K,K;D	K,K;A	G,(I)(K);C	96a,K;A(I)(K),K;C	104a,G;A	K,(I)(G);C	f,I;R	a6;a0:A	E,68a
A	l1+12(FP),L
s$-7,L,K;C	J,E
A	l0+8(FP),I
A	76a,G;A	72a,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35461(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;V	L,a2;a1:C	f,E
A E,r0+16(FP)
d(Z)
a2:C	32(J),I;A	68a,K;Q$91,K;l	a4;C	112a,K;A(I)(K),K;C	120a,G;A	K,(I)(G);C	88a,K;A(I)(K),K;C	80a,G;A(I)(G),G;H$4,K,K;D	K,K;A	G,(I)(K);C	96a,K;A(I)(K),K;C	104a,G;A	K,(I)(G);Q$78,E;l	a5;Q$79,E;g	a3;C	f,I;R	a6;a3:Q$80,E;l	a5;Q$112,E;l	a5;C	f,I;R	a6;a4:C	112a,K;A(I)(K),K;C	120a,G;A	K,(I)(G);C	88a,K;A(I)(K),K;C	80a,G;A(I)(G),G;H$4,K,K;D	K,K;A	G,(I)(K);C	96a,K;A(I)(K),K;C	104a,G;A	K,(I)(G);Q$58,E;l	a5;C	f,I;R	a6;a5:C	128a,K;A(I)(K),I;Q$0,I;AA	LE,I;a6:A	64a,K;A	K,80(J);C	I,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn3580(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),K;A	K,84a;X$80,K,K;A	K,80(E);C	f,I;C E,8a;A I,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),K;M	K,a2;C	32(E),J
A	l0+8(FP),L
H$28,L,P;D	P,P;A(J)(P),P;A	84a,T;X$72,T,W;D	W,W;A	f,(J)(W);Q$1,P;l	a0;C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C$1,I;C	f,K;C	f,G;C	f,F;C	f,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),P;M	P,a2;R	a4;a0:C	W,96a;H$48,L,I;A	I,88a;X$48,T,K;X$68,T,G;A	G,92a;X$72,T,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11608(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a2;C	32(J),L;V	E,a1;C	96a,P;A(L)(P),G;Q$0,G;C$2,L;C$9,P;t	NE,L,P,I;C$12,L;t	EQ,L,f,F;C	J,E;C$1,K;A	88a,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),P;M	P,a2;R	a4;a1:A	80(J),P;A	P,80a;X$16,P,T;A	T,80(J);X$4,P,T;D	T,T;A	92a,W;A	W,(L)(T);X$8,P,T;D	T,T;C$2522,W;A	W,(L)(T);X$8,P,F;C	J,E;C$26053112,I;C$22635,K;C$22636,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35848(SB)
C	m+0(FP),E
A	40(E),J;M	J,a2;A	80a,K;A	K,80(E);A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn11603(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	K,L;a4:A	84a,E;A	E,80(L)
d(Z)

TEXT ·Fn35838(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$4,I,J;D	J,J;u(F)(J),L;C	L,P;AD	L,L;C$17,T;AM	T,P;l	a0;C	f,P;R	a2;a0:AI$1,L,a1;H$6,I,P;R	a2;a1:H$16,I,P;D	P,P;A(F)(P),P;a2:D	K,K;A(F)(K),T;H$8,I,W;D	W,W;H	T<<1,P,U;A(F)(W),Y;AO$31,L,a3;AH$5,L,$27,Y;a3:X	T,Y,L;Q$0,L;AT	a4;H$1,L,Y;C	U,E;R	ab;a4:X	P,U,L;Am$1,L,$31,P;A	P,(F)(K);A(F)(W),W;AD(F)(J),J;AH$5,J,$27,U;Q$0,J;t	LT,W,U,W;Q	P,W;l	a8;AW	a6;H$16,I,W;D	W,W;A(F)(W),W;AI$1,J,a5;H$6,I,W;a5:H	L,W,I;D	I,I;u(F)(I),I;R	a7;a6:C$65535,I;a7:Q	I,G;AA	EQ,I;CSINC	NE,T,P,T;R	a9;a8:C	f,I;a9:A	T,(F)(K);C	I,E
A E,r0+24(FP)
d(Z)
aa:H$2,U,U;ab:D	U,j;u(F)(j),j;Q$256,j;AZ	ac;C$8234,n;X	n,j,n;s$65535,n,n;C$65508,r;Q	r,n;AZ	a4;C$8208,n;X	n,j,j;s$65535,j,j;Q$24,j;AG	ad;R	a4;ac:C	·_consts+2120(SB),n;H	j,n,j;D	j,j;c(F)(j),j;AI$2,j,a4;ad:X$1,Y,Y;Q$1,Y;AL	aa;H	L<<1,E,U;R	a4

TEXT ·Fn35839(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	K,K;A(G)(K),F;H$8,I,J;D	J,J;A(G)(J),L;H$4,I,P;D	P,P;AD(G)(P),T;AH$5,T,$27,W;Q$0,T;t	LT,L,W,L;Q	F,L;AA	LE,L;AA	LS,W;AF	W,L,L;M	L,a0;H	F,F,L;H$1,F,F;C	f,E;R	a3;a0:C	f,E;a1:
A E,r0+16(FP)
d(Z)
a2:H$2,L,L;H$1,F,F;C	T,E;C	U,T;a3:H$16,I,W;D	W,W;A(G)(W),W;AI$1,T,a4;H$6,I,W;a4:H	L,W,T;D	T,T;u(G)(T),T;X$48,T,W;s$65535,W,W;Q$9,W;AQ	a1;A	F,(G)(K);A(G)(J),W;AD(G)(P),U;AH$5,U,$27,Y;H	E,E,j;H	j<<2,j,j;H	T,j,T;X$48,T,T;Q$0,U;t	LT,W,Y,W;Q	W,F;AA	LT,W;AA	LO,Y;AM	Y,W;g	a2;C	T,E;R	a1

TEXT ·Fn35859(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;C	F,L;C	J,P;C$1,F;C	G,J;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn35856(SB);A 48a,E
C	m+0(FP),T
A	40(T),W;M	W,a3;C	32(T),I;H$8,E,K;D	K,K;A(I)(K),K;H$4,E,G;D	G,G;AD(I)(G),G;AH$5,G,$27,F;Q$0,G;t	LT,K,F,K;Q$254,K;Ah	a4
A	l3+20(FP),F
D	F,F;A(I)(F),J;AO$2,J,a4;C$17,L;AM	L,G;l	a0;C	f,L;R	a2;a0:AI$1,G,a1;H$6,E,L;R	a2;a1:H$16,E,L;D	L,L;A(I)(L),L;a2:C	L,P;R	a6;a3:C	f,E
A E,r0+32(FP)
d(Z)
a4:
A E,r0+32(FP)
d(Z)
a5:H$2,L,L;a6:H	K<<1,P,T;Q	T,L;AG	a7;D	L,T;u(I)(T),T;Q$127,T;AW	a5;R	a4;a7:Q$254,K;g	a9;H$16,E,K;D	K,K;A(I)(K),K;AI$1,G,a8;H$6,E,K;a8:H$506,K,K;D	K,K;u(I)(K),K;Q$46,K;l	a4;a9:AF$4,J,K;A	K,(I)(F);R	a4

TEXT ·Fn35982(SB),$272-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;D	I,J;c(F)(J),J;D	K,K;Q$60,J;AA	EQ,J;A	J,(F)(K);H	I,J,K;A	K,248a;D	K,J;c(F)(J),J;V	J,a0;H$1,K,L;C$9362219,I;C$3,P;R	bm;a0:C$9362219,I;a1:C	f,F;a2:A	I,72a;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,160a
C	m+0(FP),E
C	32(E),K;A	72a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	160a,K;Q	K,E;l	a3;C	f,E;R	a4;a3:C$4,E;a4:
C	m+0(FP),K
C	32(K),G;A	248a,F;H	F,E,F;A	F,132a;D	F,J;C	J,256a;c(G)(J),L;V	L,a5;H$1,F,P;C$9439262,E;C$6,I;R	bg;a5:C$9439262,E;a6:C	f,I;a7:A	E,68a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,152a
C	m+0(FP),E
C	32(E),K;A	68a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	152a,F;Q	F,E;l	a9;C	256a,F;c(G)(F),J;V	J,a8;A	132a,L;H$1,L,P;C$9439261,E;C$7,I;R	ba;a8:C$9439261,E;R	ac;a9:C$8695704,E;C$7,I;aa:
A	l2+16(FP),K
D	K,K;A	E,(G)(K);A	132a,K;H	I,K,I;ab:C	I,E
A E,r0+24(FP)
d(Z)
ac:C	f,I;ad:A	E,64a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,144a
C	m+0(FP),E
C	32(E),K;A	64a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	144a,F;Q	F,E;l	af;C	256a,F;c(G)(F),J;V	J,ae;A	132a,L;H$1,L,P;C$9439077,E;C$7,I;R	b4;ae:C$9439077,E;R	ag;af:C$8695686,E;C$8,I;R	aa;ag:C	f,I;ah:A	E,60a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,176a
C	m+0(FP),E
C	32(E),K;A	60a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	176a,F;Q	F,E;l	aj;C	256a,F;c(G)(F),J;V	J,ai;A	132a,L;H$1,L,P;C$9439076,E;C$8,I;R	ay;ai:C$9439076,E;R	ak;aj:C$8559708,E;C$8,I;R	aa;ak:C	f,I;al:A	E,56a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,168a
C	m+0(FP),E
C	32(E),K;A	56a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;A	168a,F;Q	F,E;l	an;C	256a,F;c(G)(F),F;V	F,am;A	132a,J;H$1,J,L;C$9439270,E;C$7,I;R	as;am:C$9439270,E;R	ao;an:C$8559707,E;C$9,I;R	aa;ao:C	f,I;ap:A	E,252a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,124a
C	m+0(FP),E
C	32(E),K;A	252a,G;D	G,G;c(K)(G),I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	124a,K;Q	K,E;l	aq;C	f,I;R	ab;aq:
C	m+0(FP),K
C	32(K),G;C$8814902,E;C$8,I;R	aa;ar:H$1,L,L;X$1,I,I;C	P,E;as:D	E,P;c(G)(P),P;V	P,aw;V	I,av;Q	P,F;l	at;A	E,80a;A	P,136a;A	L,184a;A	F,76a;A	I,140a;C	K,E;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,128a
C	m+0(FP),E
A	136a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	128a,K;Q	K,E;g	au
C	m+0(FP),E
C	32(E),G;A	80a,E;A	140a,I
C	m+0(FP),K
A	132a,J;A	184a,L;at:D	L,F;c(G)(F),F;H$1,E,P;M	F,ar;C	P,E;R	ao;au:
C	m+0(FP),K
A	76a,I;A	80a,E;R	ap;av:C	F,I;R	ap;aw:C	F,I;R	ap;ax:H$1,P,P;X$1,I,I;C	T,E;ay:D	E,T;c(G)(T),T;V	T,b2;V	I,b1;Q	T,J;l	az;A	E,88a;A	T,188a;A	P,196a;A	J,84a;A	I,192a;C	K,E;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,172a
C	m+0(FP),E
A	188a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	172a,K;Q	K,E;g	b0
C	m+0(FP),E
C	32(E),G;A	88a,E;A	192a,I
C	m+0(FP),K
C	256a,F;A	132a,L;A	196a,P;az:D	P,J;c(G)(J),J;H$1,E,T;M	J,ax;C	T,E;R	ak;b0:
C	m+0(FP),K
A	84a,I;A	88a,E;R	al;b1:C	J,I;R	al;b2:C	J,I;R	al;b3:H$1,P,P;X$1,I,I;C	T,E;b4:D	E,T;c(G)(T),T;V	T,b8;V	I,b7;Q	T,J;l	b5;A	E,96a;A	T,200a;A	P,208a;A	J,92a;A	I,204a;C	K,E;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,180a
C	m+0(FP),E
A	200a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	180a,K;Q	K,E;g	b6
C	m+0(FP),E
C	32(E),G;A	96a,E;A	204a,I
C	m+0(FP),K
C	256a,F;A	132a,L;A	208a,P;b5:D	P,J;c(G)(J),J;H$1,E,T;M	J,b3;C	T,E;R	ag;b6:
C	m+0(FP),K
A	92a,I;A	96a,E;R	ah;b7:C	J,I;R	ah;b8:C	J,I;R	ah;b9:H$1,P,P;X$1,I,I;C	T,E;ba:D	E,T;c(G)(T),T;V	T,be;V	I,bd;Q	T,J;l	bb;A	E,104a;A	T,212a;A	P,220a;A	J,100a;A	I,216a;C	K,E;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,148a
C	m+0(FP),E
A	212a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	148a,K;Q	K,E;g	bc
C	m+0(FP),E
C	32(E),G;A	104a,E;A	216a,I
C	m+0(FP),K
C	256a,F;A	132a,L;A	220a,P;bb:D	P,J;c(G)(J),J;H$1,E,T;M	J,b9;C	T,E;R	ac;bc:
C	m+0(FP),K
A	100a,I;A	104a,E;R	ad;bd:C	J,I;R	ad;be:C	J,I;R	ad;bf:H$1,P,P;X$1,I,I;C	T,E;bg:D	E,T;c(G)(T),T;V	T,bk;V	I,bj;Q	T,L;l	bh;A	E,112a;A	T,224a;A	P,232a;A	L,108a;A	I,228a;C	K,E;C	L,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,156a
C	m+0(FP),E
A	224a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	156a,K;Q	K,E;g	bi
C	m+0(FP),E
C	32(E),G;A	112a,E;A	228a,I
C	m+0(FP),K
A	132a,F;C	256a,J;A	232a,P;bh:D	P,L;c(G)(L),L;H$1,E,T;M	L,bf;C	T,E;R	a6;bi:
C	m+0(FP),K
A	108a,I;A	112a,E;R	a7;bj:C	L,I;R	a7;bk:C	L,I;R	a7;bl:H$1,L,L;X$1,P,P;C	T,I;bm:D	I,T;c(F)(T),T;V	T,bq;V	P,bp;Q	T,J;l	bn;A	I,120a;A	T,236a;A	L,244a;A	J,116a;A	P,240a;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	E,164a
C	m+0(FP),E
A	236a,I;C E,8a;A I,16a;O ·gcasmFwdFn37838(SB);A 24a,E;A	164a,K;Q	K,E;g	bo
C	m+0(FP),E
C	32(E),F;A	120a,I;A	248a,K
A	l2+16(FP),G
A	244a,L;A	240a,P;bn:D	L,J;c(F)(J),J;H$1,I,T;M	J,bl;C	T,I;R	a1;bo:
C	m+0(FP),E
A	116a,F;A	120a,I;R	a2;bp:C	J,F;R	a2;bq:C	J,F;R	a2

TEXT ·Fn36061(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),J;X$16,J,L;A	L,80(E);V	G,a5
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;X$8,J,K;A	K,68a;C E,8a;S(I,K),16a;O ·gcasmFwdFn36056(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),F;AV$1,E;g	a0;A	64a,I;X$8,I,K;D	K,K;A(F)(K),K
A	l1+12(FP),J
D	J,J;A	K,(F)(J)
A	l2+16(FP),K
D	K,K;A	f,(F)(K);C$-1,E;R	a4;a0:A	64a,J;X$4,J,L;D	L,L;A(F)(L),L
A	l0+8(FP),I
H$24,I,P;D	P,P;A	L,(F)(P);H$28,I,P;D	P,P;A(F)(P),P;Q	L,P;AW	a1;D	L,P;c(F)(P),P;R	a2;a1:C$-1,P;a2:H$8,I,T;D	T,T;A	P,(F)(T);X$8,J,P;D	P,P
A	l1+12(FP),T
D	T,T
A	l2+16(FP),W
D	W,W;A(F)(P),U;A	U,(F)(T);H	L,U,L;A	L,(F)(W);M	U,a3;C	J,I;C$-1,E;R	a4;a3:C	P,80a;C	T,72a;C	G,E;A	68a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn36056(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;C	32(G),I;C	80a,K;A(I)(K),K;C	72a,F;A	K,(I)(F);A	64a,I;a4:A	I,80(G)
A E,r0+24(FP)
d(Z)
a5:C$9260364,I;C$9132116,K;C$696,G;C$8491789,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),J
A	40(J),J;M	J,a6;O Hp0(SB);R	a7;a6:C	f,E
A E,r0+24(FP)
d(Z)
a7:R	a7

TEXT ·Fn36076(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;V	K,a8;C	32(E),F;M	I,a0;H$4,K,I;D	I,I;A	f,(F)(I);C	f,T;R	a6;a0:H$32,I,J;D	J,J;A(F)(J),J;V	J,a1;C$-1,E;R	a7;a1:H$24,I,J;D	J,J;A(F)(J),J;H$20,I,L;D	L,L;A(F)(L),P;X	P,J,T;M	G,a3;V	P,a2;H$4,K,I;D	I,I;A	P,(F)(I);D	J,I;k	f,(F)(I);R	a6;a2:H$4,K,I;D	I,I;C$9844351,G;A	G,(F)(I);R	a6;a3:
A	K,l1+12(FP)
C	L,88a;A	T,76a;H$40,I,G;D	G,G;A(F)(G),K;H$1,T,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn36085(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a9;C	32(G),F
A	l1+12(FP),J
H$4,J,L;D	L,L;A	E,(F)(L);M	E,a4;C$-1,E;R	a7;a4:A	76a,I;V	I,a5;C	F,96a;C	L,80a;C	88a,J;A(F)(J),K;C	E,F;C	G,E;C	I,J;C	F,I;C	J,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	76a,I;C	96a,F
A	l1+12(FP),J
C	80a,L;a5:A(F)(L),K;H	K,I,K;D	K,K;k	f,(F)(K);C	J,K;C	I,T;a6:D	K,I;A	T,(F)(I);C	f,E;a7:
A E,r0+24(FP)
d(Z)
a8:C$9260270,I;C$9125207,K;C$392,G;C$9404006,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),J
A	40(J),J;M	J,a9;O Hp0(SB);R	aa;a9:C	f,E
A E,r0+24(FP)
d(Z)
aa:R	aa

TEXT ·Fn36290(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;Q$127,I;AW	a5;Q$2047,I;AQ	a0;AH$6,I,$26,F;AF$192,F,F;D	K,J;k	F,(G)(J);H$1,K,F;R	a3;a0:C$65535,F;Q	F,I;AQ	a1;AH$12,I,$20,J;AF$224,J,J;D	K,L;k	J,(G)(L);AH$6,I,$6,J;AF$128,J,J;H$1,K,L;D	L,L;k	J,(G)(L);H$2,K,F;R	a3;a1:C$2097151,F;Q	F,I;AW	a2;C$-401,I;R	a4;a2:AH$18,I,$14,J;AF$240,J,J;D	K,L;k	J,(G)(L);AH$6,I,$6,J;AF$128,J,J;H$2,K,L;D	L,L;k	J,(G)(L);AH$12,I,$6,J;AF$128,J,J;H$1,K,L;D	L,L;k	J,(G)(L);H$3,K,F;a3:s$63,I,I;AF$128,I,I;D	F,J;k	I,(G)(J);X	K,F,I;H$1,I,I;a4:C	I,E
A E,r0+16(FP)
d(Z)
a5:D	K,K;k	I,(G)(K);C$1,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn3638(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;AI$7,K,a3
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),F;D	G,J;C	J,80a;D	I,L;C	L,72a;A(F)(J),P;A(F)(L),T;V	T,a0;H$16,T,T;D	T,T;A(F)(T),T;H	P<<2,T,T;H$4,I,W;D	W,W;A(F)(W),W;Q	T,W;AQ	a2;R	a1;a0:AR$2,P,T;a1:C	T,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13743(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a4;C	32(E),F;C	80a,J;A(F)(J),P
A	l0+8(FP),I
C	72a,L;a2:Q$0,P;AT	a3;A(F)(L),P;C	f,K;R	a6;a3:
d(Z)
a4:
d(Z)
a5:C	W,K;a6:A	K,64a;V	P,a7;H$16,P,T;D	T,T;A(F)(T),T;H$4,T,W;H$4,I,U;D	U,U;A(F)(U),U;Q	W,U;AQ	a9;R	a8;a7:C$4,W;a8:A	W,68a;C	W,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13743(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a4;C	32(E),F;C	72a,J;A(F)(J),P;H$16,P,L;D	L,L;A(F)(L),T
A	l0+8(FP),I
A	64a,K;C	80a,J;C	72a,L;A	68a,W;a9:H	T,P,P;H$20,P,P;D	P,P;C$538976288,T;A	T,(F)(P);A(F)(L),P;H$16,P,U;D	U,U;A	W,(F)(U);H$1,K,W;A(F)(J),U;Q	W,U;AL	a5;R	a3

TEXT ·Fn36569(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
k(E),AU;V	K,a1;C	32(E),G;s$3,K,F;Q$4,K;AG	a0;C	f,L;C$-2128831035,J;R	a4;a0:C	f,E;C$-2128831035,J;R	a3;a1:C$-2128831035,E
A E,r0+24(FP)
d(Z)
a2:C	L,E;a3:H	E,I,L;D	L,P;k(G)(P),P;H$1,L,T;D	T,T;k(G)(T),T;H$2,L,W;D	W,W;k(G)(W),W;H$3,L,L;D	L,L;k(G)(L),L;y	P,J,J;C$16777619,P;Ad	P,J,J;y	T,J,J;Ad	P,J,J;y	W,J,J;Ad	P,J,J;y	J,L,J;Ad	P,J,J;H$4,E,L;s$-4,K,T;Q	L,T;g	a2;V	F,a5;a4:H	L,I,I;R	a7;a5:C	J,E
A E,r0+24(FP)
d(Z)
a6:X$1,F,F;H$1,I,I;C	K,J;a7:D	I,K;k(G)(K),K;y	K,J,K;C$16777619,J;Ad	J,K,K;Q$1,F;g	a6;C	K,J;R	a5

TEXT ·Fn36654(SB),$128-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
A	80(E),K;A	K,104a;X$16,K,K;A	K,112a;A	K,80(E);C E,8a;A I,16a;O ·gcasmFwdFn36650(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;M	E,a0;C	f,E;R	a5;a0:C	K,E
A	l0+8(FP),I
C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn36637(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;M	E,a1;C	G,K;C	f,E;R	a5;a1:
A	l1+12(FP),E
V	E,a4
A	l2+16(FP),F
Q$65536,F;AZ	a2;C	32(G),F;A	112a,J;D	J,L;C$65535,P;A	P,(F)(L);C	G,E
A	l0+8(FP),I
C$9101901,K;C	J,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36713(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;C	F,K;C	f,E;R	a5;a2:
A	l0+8(FP),I
C	f,K;C	f,J
A	l3+20(FP),L
A	l4+24(FP),P
A	l5+28(FP),T
C	E,W;C	G,E;C	W,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;O ·gcasmFwdFn36641(SB);A 48a,E
C	m+0(FP),W
A	40(W),U;M	U,a6;M	E,a3;C	W,K;C	f,E;R	a5;a3:C	f,E;R	a8;a4:C	G,E
A	l0+8(FP),I
C$8657391,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36713(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;C	F,K;C	f,E;a5:A	104a,I;A	I,80(K)
A E,r0+32(FP)
d(Z)
a6:C	f,E
A E,r0+32(FP)
d(Z)
a7:C	E,W;C	G,E;a8:A	E,108a;C	W,E
A	l0+8(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn36648(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a6;V	E,ac;A	E,116a;C	K,E;A	108a,I;C E,8a;A I,16a;O ·gcasmFwdFn36628(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),K;A	116a,G;H$28,G,F;D	F,F;A(K)(F),F;C	F,J;s$31,J,J;C$1,L;AR	J,L,J;C$280,L;AM	L,J;l	a9;Q$8,F;AA	LS,F;R	aa;a9:C	f,F;aa:M	F,ab
A	l0+8(FP),I
H$256,I,F;D	F,F;A(K)(F),K;Q$1,K;g	a7;C	E,K;C	G,E;R	a5;ab:C	E,K;C	G,E;R	a5;ac:A	108a,E;R	a5

TEXT ·Fn36744(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),J;H$8,I,L;D	L,L;C	L,96a;A(J)(L),P;H$4,I,T;D	T,T;C	T,88a;A(J)(T),W;H$16,W,U;Q	U,P;AQ	a0;C$32,F;R	a1;a0:
A	I,l0+8(FP)
D	I,L;C	L,80a;A(J)(L),J;X	W,P,L;A	L,72a;H	W,J,I;C	G,F;C	K,G;C	L,K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36862(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,ab;C	32(J),G;AO$31,E,a9;A	72a,F;Q	F,E;AZ	a8;C$2147483647,F;Q	F,E;l	a6;H$1,E,F;C	J,E
A	l0+8(FP),I
C	96a,L;C	88a,T;C	G,J;a1:V	I,a5;A(J)(L),G;V	G,a4;A(J)(T),P;y$2147483647,P,W;Q	W,F;AG	a2;H	P,F,F;H$1,F,F;Q	F,G;AZ	af;C$1,E;R	ac;a2:D	I,K;A(J)(K),I;C$26626304,G;Q	G,I;l	a3;C	K,80a;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),J;C	80a,K;C	96a,L;C	88a,T;a3:A	f,(J)(T);C$26626304,I;A	I,(J)(K);R	ad;a4:C	f,E;R	ac;a5:C	f,E;R	ac;a6:C	80a,K;A(G)(K),I;C$26626304,F;Q	F,I;l	a7;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;C	80a,K;a7:C	88a,I;C	f,(G)(I);C$26626304,I;A	I,(G)(K);C$1,E
A E,r0+24(FP)
d(Z)
a8:C	88a,I;A(G)(I),K;H	E,K,K;A	K,(G)(I);C$1,E
A E,r0+24(FP)
d(Z)
a9:C	80a,K;A(G)(K),I;C$26626304,F;Q	F,I;l	aa;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;C	80a,K;aa:C	88a,I;C	f,(G)(I);C$26626304,I;A	I,(G)(K);C$1,E
A E,r0+24(FP)
d(Z)
ab:C	f,E
A E,r0+24(FP)
d(Z)
ac:Q$0,E;AA	EQ,E
A E,r0+24(FP)
d(Z)
ad:C	f,E;C	f,I;ae:A	E,(J)(L);C	I,E;R	ac;af:H	G,G,G;Q	F,G;AZ	af;D	I,F;C	F,80a;A(J)(F),I;C$2147483647,F;Q	F,G;C$2147483647,F;t	HS,F,G,K;A	K,76a;C E,8a;S(I,K),16a;O ·gcasmFwdFn38025(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,ag;C	80a,K;A	E,(F)(K);C	96a,L;A	76a,E;C	F,J;C$1,I;R	ae;ag:C	80a,K;A(F)(K),I;C$26626304,J;Q	J,I;l	ah;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),F;C	80a,K;ah:C	88a,I;A	f,(F)(I);C$26626304,I;A	I,(F)(K);C	96a,L;C	F,J;R	ad

TEXT ·Fn36749(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;A	80(E),P;A	P,92a;X$1088,P,T;A	T,108a;A	T,80(E);X$32,P,T;D	T,T;C	T,112a;A	f,(L)(T);X$28,P,K;X$1056,P,G;X$32,P,J;C$1024,F;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn14088(SB);A 40a,E
C	m+0(FP),L
A	40(L),P;M	P,a8;C	32(L),F;V	E,a1;C	·_consts+40(SB),J;A	E,(F)(J)
A	l1+12(FP),E
M	E,a0;C	f,E;R	aa;a0:A	92a,J;X$1072,J,P;D	P,P
A	l0+8(FP),T
A	T,(F)(P);X$1072,J,G;C	E,I;C$8784201,K;C	L,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36718(SB)
C	m+0(FP),F
A	40(F),J;M	J,a8;C	F,L;C	f,E;R	aa;a1:C	112a,J;A(F)(J),J;M	J,a3
A	l1+12(FP),E
M	E,a2;C	f,E;R	aa;a2:A	108a,G;D	G,J
A	l0+8(FP),P
A	P,(F)(J);C	E,I;C$8456874,K;C	L,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36718(SB)
C	m+0(FP),F
A	40(F),J;M	J,a8;C	F,L;C	f,E;R	aa;a3:D	J,K;A(F)(K),I;M	I,a4;C	f,E;R	aa;a4:A	I,100a;C	L,E;C E,8a;A I,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,88a;H$1,E,I;A	I,96a
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E;V	E,a5;A	88a,F;AV$1,F;l	a5;A	E,104a;C	E,I;A	100a,K;A	96a,G
C	m+0(FP),E
C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	104a,E;a5:
A	l1+12(FP),I
M	I,a6
C	m+0(FP),L
R	aa;a6:V	E,a7
C	m+0(FP),L
R	aa;a7:
C	m+0(FP),E
C$8402340,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36718(SB)
C	m+0(FP),F
A	40(F),J;V	J,a9;a8:C	f,E
A E,r0+16(FP)
d(Z)
a9:C	F,L;C	f,E;aa:A	92a,I;A	I,80(L)
A E,r0+16(FP)
d(Z)

TEXT ·Fn36846(SB),$64-20
N
C m+0(FP),E
A l0+8(FP),I
k(E),AU;M	I,a0;C$-1,E;R	ad;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
C	32(E),G;D	I,F;A(G)(F),F;Q$2,F;AL	a3;V	F,a2;Q$1,F;l	a1;Q$2,F;g	a8;H$12,I,F;D	F,F;A(G)(F),I;C$24236332,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;R	a6;a1:H$12,I,F;D	F,F;A(G)(F),I;C$24236220,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;R	a6;a2:H$12,I,F;D	F,F;A(G)(F),I;C$24267732,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a6;R	ab;a3:Q$3,F;l	a5;Q$4,F;l	a4;Q$5,F;g	a8;H$12,I,F;D	F,F;A(G)(F),I;C$24236892,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;R	a6;a4:H$12,I,F;D	F,F;A(G)(F),I;C$24236780,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;R	a6;a5:H$12,I,F;D	F,F;A(G)(F),I;C$24236444,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;a6:Q$0,E;AT	a7;C	f,E;R	ad;a7:C	G,E;a8:C E,8a;O ·gcasmFwdFn17917(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,ab;M	E,a9;C	32(I),K;C	f,E;R	aa;a9:C	E,K;C	I,E;C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn17923(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ab;C	32(K),I;C	I,K
C	m+0(FP),I
aa:
A	l0+8(FP),G
H$4,G,F;D	F,F;C$2,J;A	J,(K)(F);H$8,G,G;D	G,G;A	E,(K)(G);C	I,E;C E,8a;O ·gcasmFwdFn17914(SB)
C	m+0(FP),I
A	40(I),I;V	I,ac;ab:C	f,E
A E,r0+16(FP)
d(Z)
ac:C$-1,E;ad:
A E,r0+16(FP)
d(Z)

TEXT ·Fn36930(SB),$128-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C l2+16(FP),G
C	32(E),F;C	F,112a;A	80(E),F;A	F,84a;X$256,F,I;A	I,76a;A	I,80(E);C	f,K;C$200,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);A	84a,F;X$20,F,J;D	J,J;C	112a,L;k	f,(L)(J);X$24,F,J;D	J,J;C$64,P;A	P,(L)(J);X$32,F,J;D	J,J;C$309237645312,P;C	P,(L)(J)
C	l2+16(FP),E
V	E,a0;C	J,104a
A	l1+12(FP),P
C	f,I;C	f,K;R	a9;a0:
C	m+0(FP),E
A	80(E),J;A	J,80a;X$16,J,P;A	P,80(E);X$20,F,P;D	P,P;C	P,104a;c(L)(P),T;M	T,a4;X$32,F,T;D	T,T;A(L)(T),W;X$28,F,U;D	U,U;C	U,96a;A(L)(U),Y;Q	W,Y;g	a1;C	T,88a;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn36922(SB)
C	m+0(FP),E
C	32(E),L;C	88a,K;A	f,(L)(K);C	96a,K;A(L)(K),Y;A	84a,F;A	80a,J;C	104a,P;C	K,U;C	f,W;a1:X$1,Y,T;Q	T,W;g	a2;X$1,J,T;D	T,T;C$-122,U;k	U,(L)(T);R	a3;a2:X$1,J,K;X$1,J,J;D	J,J;C	J,88a;C$6,P;k	P,(L)(J);A	76a,I;C	W,G;C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36923(SB)
C	m+0(FP),E
C	32(E),J;C	88a,L;C$-128,P;k	P,(J)(L);C	96a,L;A(J)(L),J;X$1,J,W;A	80a,J;a3:X$1,J,K;A	76a,I;C	W,G;C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36923(SB)
C	m+0(FP),E
A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn36922(SB)
C	m+0(FP),E
C	32(E),J;R	a5;a4:A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn36922(SB)
C	m+0(FP),E
C	32(E),J;a5:A	84a,L;X$24,L,L;D	L,L;A(J)(L),F;A	76a,I
A	l0+8(FP),K
C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36924(SB)
C	m+0(FP),J
C	32(J),L;C	104a,P;C$1,T;k	T,(L)(P);A	84a,P;X$32,P,T;D	T,T;A	f,(L)(T);A	80a,T;A	T,80(J);X$4,T,T;D	T,T;A	76a,W;A	W,(L)(T);C	f,E;R	a7;a6:H$4,E,E;a7:A(L)(T),I;H	I,E,I;D	I,I;k	f,(L)(I);A(L)(T),I;H	E,I,I;H$1,I,I;D	I,I;k	f,(L)(I);A(L)(T),I;H	E,I,I;H$2,I,I;D	I,I;k	f,(L)(I);A(L)(T),I;H	E,I,I;H$3,I,I;D	I,I;k	f,(L)(I);Q$252,E;g	a6;A	P,80(J)
d(Z)
a8:C	W,I;C	T,K;a9:X$28,F,T;D	T,T;A(L)(T),W;Q	W,I;g	aa;C	T,96a;A	K,72a
C	m+0(FP),E
A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn36922(SB)
C	m+0(FP),E
C	32(E),L;C	104a,K;A	f,(L)(K);C	96a,G;A(L)(G),W
C	l2+16(FP),E
A	72a,K;A	84a,F;C	104a,J
A	l1+12(FP),P
C	f,I;aa:X	I,W,T;X	K,E,W;H	K,P,U;Q	T,W;AQ	ab;C	W,T;ab:V	T,ag;s$3,T,W;Q$4,T;AZ	ac;C	f,G;R	ai;ac:C	f,G;ad:H	I,G,Y;H	F,Y,Y;X$256,Y,Y;H	U,G,U;R	af;ae:X$1,W,W;H$1,Y,Y;H$1,U,U;af:D	Y,j;c(L)(j),n;D	U,r;c(L)(r),r;y	n,r,n;k	n,(L)(j);Q$1,W;g	ae;ag:A(L)(J),W;H	W,T,W;A	W,(L)(J);H	K,T,T;Q	T,E;AQ	a8;R	a0;ah:C	Y,G;ai:H	I,F,Y;H	G,Y,Y;X$256,Y,j;D	j,j;c(L)(j),n;H	U,G,r;D	r,AK;c(L)(AK),AK;y	n,AK,n;k	n,(L)(j);X$255,Y,j;H$1,r,n;D	n,n;c(L)(n),n;D	j,j;c(L)(j),AK;y	AK,n,n;k	n,(L)(j);X$254,Y,j;H$2,r,n;D	n,n;c(L)(n),n;D	j,j;c(L)(j),AK;y	AK,n,n;k	n,(L)(j);X$253,Y,Y;H$3,r,j;D	j,j;c(L)(j),j;D	Y,Y;c(L)(Y),n;y	n,j,j;k	j,(L)(Y);H$4,G,Y;s$-4,T,j;Q	Y,j;g	ah;V	W,ag;C	Y,G;R	ad

TEXT ·Fn36961(SB),$144-68
N
C m+0(FP),E
A l0+8(FP),I
C l1+16(FP),K
A l2+24(FP),G
C l3+32(FP),F
A l4+40(FP),J
C l5+48(FP),L
A l6+56(FP),P
C	32(E),n;V	K,a0
A	I,l0+8(FP)
C	K,l1+16(FP)
A	G,l2+24(FP)
C	F,l3+32(FP)
A	J,l4+40(FP)
C	L,l5+48(FP)
A	P,l6+56(FP)
C	n,128a;C	K,G;C	f,K;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB)
C	m+0(FP),E
A	l0+8(FP),I
C	l1+16(FP),K
A	l2+24(FP),G
C	l3+32(FP),F
A	l4+40(FP),J
C	l5+48(FP),L
A	l6+56(FP),P
C	128a,n;a0:C$4294967296,r;v	r,K;AG	a6;v$15,K;AW	a5;AF	L,F,r;C$2147483647,AK;AV	AK,P;AA	LO,AK;C$4294967295,AC;v	AC,r;AA	LS,r;AM	AK,r;l	a4;C$8191,r;Q	r,P;AA	HI,r;v$0,L;AA	NE,AK;AM	r,AK;l	a3;Q	I,G;l	a2;AH$10,P,$22,n;C$16,P;C	I,T;C	K,W;C	f,U;C	f,Y;C$2,j;C	L,I;C	n,K;C	J,L;C	F,J;C	G,F;C$1,G;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;S(P,T),40a;S(W,U),48a;S(Y,j),56a;O ·gcasmFwdFn36959(SB);A 64a,E
C	m+0(FP),n
A	40(n),n;V	n,a1;C	f,E
A E,r0+64(FP)
d(Z)
a1:Q$0,E;CSETM	NE,E
A E,r0+64(FP)
d(Z)
a2:C	·_consts+40(SB),I;C$28,K;A	K,(n)(I);C$-1,E
A E,r0+64(FP)
d(Z)
a3:C	·_consts+40(SB),I;C$28,K;A	K,(n)(I);C$-1,E
A E,r0+64(FP)
d(Z)
a4:C	·_consts+40(SB),I;C$22,K;A	K,(n)(I);C$-1,E
A E,r0+64(FP)
d(Z)
a5:C	·_consts+40(SB),I;C$28,K;A	K,(n)(I);C$-1,E
A E,r0+64(FP)
d(Z)
a6:C	·_consts+40(SB),I;C$22,K;A	K,(n)(I);C$-1,E
A E,r0+64(FP)
d(Z)

TEXT ·Fn36964(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C l2+16(FP),G
C	32(E),J;D	I,L;c(J)(L),L;M	L,a0;C$9582552,T;C	f,F;R	a4;a0:H$1,I,P;C	L,F;C$9582552,T;C$9,W;R	a2;a1:H$1,P,P;X$1,W,W;a2:D	T,U;c(J)(U),U;Q	U,L;g	a3;V	U,a3;V	W,a3;D	P,L;c(J)(L),L;H$1,T,T;M	L,a1;C	f,L;a3:C	L,P;C	F,L;C	P,F;a4:
C	E,m+0(FP)
D	T,P;c(J)(P),P;Q	P,F;l	a6;V	L,a5;H$1,I,P;C$9582512,F;C$8,T;R	ah;a5:C$9582512,F;C	f,L;R	ab;a6:C$4294967296,L;v	L,G;AZ	a7;C	·_consts+40(SB),I;C$22,K;A	K,(J)(I);R	a8;a7:C$2,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36960(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,aa;V	E,a9;AV$35,E;g	a8;C	32(J),I;C	·_consts+40(SB),K;C$28,G;A	G,(I)(K);a8:C$-1,E;a9:
A E,r0+24(FP)
d(Z)
aa:C	f,E
A E,r0+24(FP)
d(Z)
ab:D	F,P;c(J)(P),P;Q	P,L;g	af;C$4294967296,L;v	L,G;AZ	ac;C	·_consts+40(SB),I;C$22,K;A	K,(J)(I);R	ad;ac:C$1,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36960(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,aa;V	E,ae;AV$35,E;g	ad;C	32(J),I;C	·_consts+40(SB),K;C$28,G;A	G,(I)(K);ad:C$-1,E;ae:
A E,r0+24(FP)
d(Z)
af:C	·_consts+40(SB),I;C$28,K;A	K,(J)(I);C$-1,E
A E,r0+24(FP)
d(Z)
ag:H$1,P,P;X$1,T,T;C	W,F;ah:D	F,W;c(J)(W),W;Q	W,L;g	ak;V	W,aj;V	T,ai;D	P,L;c(J)(L),L;H$1,F,W;M	L,ag;C	f,L;R	al;ai:C	F,W;R	al;aj:C	F,W;R	al;ak:C	F,W;al:C	W,F;R	ab

TEXT ·Fn37154(SB),$96-12
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),G;H$24,I,F;D	F,F;C	F,80a;A(G)(F),J;V	J,a0;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn16141(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;a0:H$28,I,J;D	J,J;A(G)(J),J;V	J,a1;C	J,I;C E,8a;A I,16a;O ·gcasmFwdFn16141(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;a1:H$8,I,J;D	J,J;C	J,72a;A(G)(J),L;V	L,a2;C	·_consts+496(SB),P;A(G)(P),G;w	56(E),(P,T);v	T,G;AG	aj;H	G<<4,P,G;w(G),(G,q);C	Ty7(SB),P;v	P,G;g	ai;C(q),K;C	L,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;C	72a,J;a2:H$12,I,L;D	L,L;A(G)(L),L;V	L,a3;C	·_consts+496(SB),P;A(G)(P),G;w	56(E),(P,T);v	T,G;AG	ah;H	G<<4,P,G;w(G),(G,q);C	Ty7(SB),P;v	P,G;g	ag;C(q),K;C	L,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;C	72a,J;a3:H$16,I,L;D	L,L;C	L,64a;A(G)(L),P;V	P,a4;C	·_consts+496(SB),T;A(G)(T),G;w	56(E),(T,W);v	W,G;AG	af;H	G<<4,T,G;w(G),(G,q);C	Ty7(SB),T;v	T,G;g	ae;C(q),K;C	P,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;C	72a,J;C	64a,L;a4:H$20,I,P;D	P,P;A(G)(P),P;V	P,a5;C	·_consts+496(SB),T;A(G)(T),G;w	56(E),(T,W);v	W,G;AG	ad;H	G<<4,T,G;w(G),(G,q);C	Ty7(SB),T;v	T,G;g	ac;C(q),K;C	P,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;C	72a,J;C	64a,L;a5:H$32,I,P;D	P,P;A(G)(P),T;V	T,a6;C	·_consts+496(SB),W;A(G)(W),G;w	56(E),(W,U);v	U,G;AG	ab;H	G<<4,W,G;w(G),(G,q);C	Ty7(SB),W;v	W,G;g	aa;C	P,56a;C(q),K;C	T,I;O(K)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G
A	l0+8(FP),I
C	80a,F;C	72a,J;C	64a,L;C	56a,P;a6:C$-1,T;C	T,(G)(P);C	T,(G)(F);C	T,(G)(L);C	T,(G)(J);D	I,F;C	T,(G)(F);C	·_consts+496(SB),F;A(G)(F),G;w	56(E),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty7(SB),F;v	F,G;g	a8;C(q),K;O(K)
C	m+0(FP),K
A	40(K),K;M	K,a7
d(Z)
a7:
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	G,E;C	W,I;C	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	G,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	G,E;C	T,I;C	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:C	G,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:C	G,E;C	P,I;C	Ty1(SB),K;O	Tsig(SB);aj:O	Tbnd(SB);Aa$0

TEXT ·Fn37212(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	am;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
X$32,F,F;C	32(E),J;A	F,80(E);Q$1,K;g	ag;H$16,I,F;D	F,F;A(J)(F),L;V	L,ag;M	I,a1;C	f,F;R	a5;a1:H$20,I,G;D	G,G;A(J)(G),L;Q$0,L;AL	a2;C	f,F;R	a5;a2:X$1,L,P;A	P,(J)(G);H$28,I,G;D	G,G;A(J)(G),G;Q$1,L;l	a3;H	L<<2,G,L;X$8,L,L;D	L,L;A(J)(L),L;R	a4;a3:C	f,L;a4:A	L,(J)(F);H	P<<2,G,G;D	G,G;A(J)(G),F;A	f,(J)(G);a5:D	F,G;A(J)(G),G;Q$4,G;l	a6;C	F,I;C E,8a;A I,16a;O ·gcasmFwdFn16177(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ah;V	E,af;C	32(K),J
A	l0+8(FP),I
C	E,F;C	K,E;a6:A	F,76a;H$24,F,G;D	G,G;A(J)(G),K;M	K,a7;C$9844351,G;R	ae;a7:H$12,I,G;D	G,G;A(J)(G),G;D	G,G;A(J)(G),G;V	G,ab;A	K,84a;H$44,G,L;D	L,L;A(J)(L),L;V	L,a9;H$48,L,L;D	L,L;A(J)(L),L;V	L,a9;A	G,80a;C	L,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn15177(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;V	E,a8;C	G,K;R	ac;a8:C	G,E
A	l0+8(FP),I
A	84a,K;A	80a,G;C	F,J;A	76a,F;a9:H$40,G,L;D	L,L;A(J)(L),L;Q$1,L;l	ab;H$48,G,G;D	G,G;A(J)(G),G;V	G,ab;H$48,G,G;D	G,G;A(J)(G),G;V	G,ab;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn15177(SB);A 24a,E;V	E,aa
C	m+0(FP),K
C	32(K),F;R	ac;aa:
C	m+0(FP),E
A	84a,K;ab:C	K,I;C E,8a;A I,16a;O ·gcasmFwdFn15111(SB);A 24a,E
C	m+0(FP),K
C	32(K),F;ac:M	E,ad;C	K,E;C$9844351,G;R	ae;ad:H$64,E,G;D	G,G;A(F)(G),G;Q$0,G;C$9844351,F;t	NE,G,F,G;C	K,E;ae:C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn16175(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ah
A	l0+8(FP),I
C	E,G;C	K,E;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16145(SB)
C	m+0(FP),E
A	40(E),G;M	G,ah;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn16142(SB)
C	m+0(FP),K
A	40(K),G;M	G,ah;R	aj;af:C	K,E
A	l0+8(FP),I
C$15,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),F;M	F,ah;C	G,K;R	aj;ag:w	·_consts+2128(SB),(F,L);A(J)(L),L;w	56(E),(P,T);A(J)(F),F;v	T,L;AG	al;H	L<<4,P,J;w(J),(J,q);C	Ty2(SB),L;v	L,J;g	ak;C(q),J;C	F,I;C$9755502,K;C	f,G;O(J)
C	m+0(FP),F
A	40(F),J;V	J,ai;ah:
d(Z)
ai:C	32(F),E
A	l0+8(FP),I
H$8,I,I;D	I,I;C$12,K;A	K,(E)(I);C	F,K;aj:A	80(K),E;H$32,E,E;A	E,80(K)
d(Z)
ak:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);al:O	Tbnd(SB);am:R	am

TEXT ·Fn37251(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$4,I,J;D	J,J;A(F)(J),J;A	J,76a;Q$1,J;t	EQ,I,f,L;A	L,72a;C	f,G;R	a1;a0:C	F,E;C	J,F;C	L,K;C	I,G
A	l0+8(FP),I
A	76a,J;A	72a,L;a1:H$4,K,P;D	P,P;A(F)(P),P;Q$18,P;g	a7;A	K,84a;A	G,80a;Q$1,J;g	a4;H$36,I,P;D	P,P;A(F)(P),P;V	P,a9;H$12,P,T;D	T,T;A(F)(T),T;H$12,K,W;D	W,W;A(F)(W),W;Q	T,W;g	a2;C$1,T;R	al;a2:M	T,a3;C	f,T;R	al;a3:M	W,aj;C	f,T;R	al;a4:H$8,K,J;D	J,J;A(F)(J),J;H$12,K,P;D	P,P;A(F)(P),G;C	L,I;C	J,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn15353(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;C	32(F),J;A	80a,I;V	I,a5;V	E,a6;D	I,L;A	E,(J)(L);a5:C	E,I;a6:A	84a,L;D	L,L;A(J)(L),L;M	L,a0;a7:
d(Z)
a8:
d(Z)
a9:H$12,K,G;D	G,G;A(F)(G),K;C E,8a;S(I,K),16a;O ·gcasmFwdFn15433(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8;C	32(G),F;V	E,ac;H$8,E,J;D	J,J;A(F)(J),J;A	84a,L;H$8,L,P;D	P,P;A(F)(P),P;Q	J,P;g	aa;C$1,E;R	ag;aa:M	J,ab;C	f,E;R	ag;ab:M	P,ae;C	f,E;R	ag;ac:C	G,E;A	84a,K;A	72a,L;R	a4;ad:H$1,J,J;H$1,P,P;ae:D	J,T;c(F)(T),T;D	P,W;c(F)(W),W;Q	T,W;g	af;M	T,ad;C$1,E;R	ag;af:C	f,E;ag:V	E,ah;C	F,J;A	80a,I;C	G,F;R	a6;ah:C	G,E;C	L,K;A	72a,L;R	a4;ai:H$1,T,T;H$1,W,W;aj:D	T,U;c(F)(U),U;D	W,Y;c(F)(Y),Y;Q	U,Y;g	ak;M	U,ai;C$1,T;R	al;ak:C	f,T;al:V	T,a9;H$8,P,P;D	P,P;A(F)(P),P;H$8,K,T;D	T,T;A(F)(T),T;Q	P,T;g	am;C$1,P;R	ar;am:M	P,an;C	f,P;R	ar;an:M	T,ap;C	f,P;R	ar;ao:H$1,P,P;H$1,T,T;ap:D	P,W;c(F)(W),W;D	T,U;c(F)(U),U;Q	W,U;g	aq;M	W,ao;C$1,P;R	ar;aq:C	f,P;ar:V	P,a9;C	F,J;C	G,I;C	E,F;R	a6

TEXT ·Fn37380(SB),$144-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),J;A	J,96a;X$16,J,L;A	L,80(E);X$4,J,J;C	K,I;C	J,K;C$64,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37517(SB);A 32a,E;M	E,a0
C	m+0(FP),K
A	96a,F;C	f,E;R	aq;a0:
C	m+0(FP),K
C	32(K),G;A	96a,F;X$4,F,J;D	J,J;A(G)(J),L;H$5,L,I;Q$65536,I;AZ	a2
A	l2+16(FP),E
V	E,a1;H$4,E,I;D	I,I;A	f,(G)(I);D	E,I;C$18,J;A	J,(G)(I);a1:C	f,E;R	aq;a2:A	E,76a;C	J,120a;A	I,72a;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E;M	E,a3
C	m+0(FP),E
C	32(E),F;C	f,I;R	a5;a3:A	E,80a
C	m+0(FP),E
C$24,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E;V	E,a4
C	m+0(FP),J
C	32(J),F;H$16,E,L;D	L,L;C	f,(F)(L);H$8,E,L;D	L,L;H$4,E,P;D	P,P;D	E,T;H$1,E,W;D	W,W;A	72a,U;D	U,U;C	U,(F)(L);A	80a,L;A	L,(F)(P);C$1,L;k	L,(F)(T);k	L,(F)(W);C	E,I;C	J,E;R	a5;a4:
C	m+0(FP),E
A	80a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),F;C	f,I;a5:M	I,a7
A	l2+16(FP),I
V	I,a6;H$4,I,K;D	K,K;A	f,(F)(K);D	I,I;C$14,K;A	K,(F)(I);a6:C	E,K;A	96a,F;C	f,E;R	aq;a7:A	I,88a;D	I,J;C	J,112a;c(F)(J),L;Q$1,L;g	a8;H$16,I,L;D	L,L;C(F)(L),P;CMN$1,P;l	a8;H$1,P,T;H$8,I,W;D	W,W;C(F)(W),W;v	T,W;AZ	a8;H$4,I,W;D	W,W;A(F)(W),W;V	W,a9;C	T,(F)(L);H	P,W,L;D	L,L;C$1,P;k	P,(F)(L);R	a9;a8:k	f,(F)(J);a9:C	f,I;C	f,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14991(SB);A 32a,E
C	m+0(FP),F
C	32(F),J
A	l1+12(FP),I
V	I,aa;D	I,L;A(J)(L),K;H$4,I,L;D	L,L;u(J)(L),G;C	E,I;C	F,E;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn14991(SB);A 32a,E
C	m+0(FP),F
C	32(F),J;aa:C	112a,L;c(J)(L),P;Q$1,P;l	ab;A	88a,I;R	ac;ab:A	88a,I;H$16,I,P;D	P,P;C(J)(P),T;CMN$5,T;AQ	ac;H$4,T,W;H$8,I,U;D	U,U;C(J)(U),U;v	W,U;AZ	ac;H$4,I,U;D	U,U;A(J)(U),U;V	U,ad;C	W,(J)(P);H	T,U,P;D	P,P;A	E,(J)(P);R	ad;ac:k	f,(J)(L);ad:c(J)(L),P;C	120a,T;A(J)(T),G;Q$1,P;g	ae;H$16,I,P;D	P,P;C(J)(P),T;D	G,W;H	W,T,W;v	W,T;AQ	ae;H$8,I,U;D	U,U;C(J)(U),U;v	W,U;AZ	ae;H$4,I,U;D	U,U;A(J)(U),U;V	U,af;C	W,(J)(P);V	G,af;C	J,128a;H	T,U,I;C	F,E;A	76a,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	88a,I
C	m+0(FP),F
C	128a,J;C	112a,L;R	af;ae:k	f,(J)(L);af:c(J)(L),K;M	K,ah
A	l2+16(FP),E
V	E,ag;H$4,E,K;D	K,K;A	f,(J)(K);D	E,K;C$20,G;A	G,(J)(K);ag:C	f,E;R	ao;ah:Q$1,K;g	ai;H$16,I,K;D	K,K;C(J)(K),K;R	aj;ai:C	f,K;aj:C	K,104a;H$4,I,K;D	K,K;A(J)(K),K;A	K,92a;C	F,E;C$16,I;C E,8a;A I,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),K
C	32(K),G;M	E,ak;C	f,E;R	an;ak:H$10,E,F;D	F,F;C	104a,J;AD	J,(G)(F);H$8,E,F;D	F,F
A	l0+8(FP),L
AD	L,(G)(F);H$4,E,F;D	F,F;C$768,L;A	L,(G)(F);D	E,F;A	f,(G)(F);s$65535,J,F;M	F,al;H$12,E,F;D	F,F;A	f,(G)(F);R	an;al:A	E,84a;H$12,E,G;D	G,G;C	G,120a;C	K,E;A	92a,I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn37438(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;C	120a,J;A	E,(F)(J);V	E,am;A	84a,E;C	G,K;C	F,G;R	an;am:C	G,E;A	84a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),G;C	E,K;C	f,E;an:A	88a,I;C	K,F;C	G,J;ao:A	E,100a;H$1,I,K;D	K,K;c(J)(K),K;Q$1,K;g	ap;H$4,I,K;D	K,K;A(J)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB);A	88a,I
C	m+0(FP),F
ap:C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),K
A	96a,F;A	100a,E;aq:A	F,80(K)
A E,r0+24(FP)
d(Z)

TEXT ·Fn37497(SB),$128-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C l2+16(FP),G
C	32(E),J;H$40,I,L;D	L,L;c(J)(L),L;V	L,a0;C$-1,P;R	ab;a0:AO$63,G,a5;H$32,I,L;D	L,L;A(J)(L),L;V	L,a5;M	K,a1;CBNZ	G,a5;a1:H$53,I,L;D	L,L;c(J)(L),P;V	P,a2;C$-1,P;R	ab;a2:CBNZ	G,a3;C	f,P;R	ab;a3:H$52,I,P;D	P,P;c(J)(P),J;AI$0,J,a4;C	f,P;R	ab;a4:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
C	G,l2+16(FP)
C	L,112a;C	P,104a;C	f,F;R	a8;a5:AV$12,I;l	a6;H$12,I,K;H$16,I,I;D	I,I;A	f,(J)(I);D	K,I;C$18,K;A	K,(J)(I);a6:C$-1,E
C E,r0+24(FP)
d(Z)
a7:C	J,E
A	l0+8(FP),I
A	l1+12(FP),K
C	T,G;C	P,F;a8:C	F,96a;H	K,F,K;X	F,G,G;C$1,F;C E,8a;S(I,K),16a;C G,24a;A F,32a;O ·gcasmFwdFn37455(SB);C 40a,E
C	m+0(FP),J
A	40(J),L;M	L,ad;C	32(J),L;AO$63,E,ac;CBZ	E,a9;C	96a,P;H	P,E,P
C	l2+16(FP),T
v	P,T;AQ	a7;R	aa;a9:C	104a,I;C$1,K;k	K,(L)(I);C	96a,P;aa:
A	l0+8(FP),I
H$56,I,I;D	I,I;C(L)(I),K;H	K,P,G;v	G,K;C$-1,K;t	HI,K,G,K;C	K,(L)(I);ab:C	P,E
C E,r0+24(FP)
d(Z)
ac:C	112a,I;C$1,K;k	K,(L)(I);C	96a,I;v$0,I;C$-1,K;t	EQ,K,I,E
C E,r0+24(FP)
d(Z)
ad:C	f,E
C E,r0+24(FP)
d(Z)

TEXT ·Fn37512(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;D	K,F;C(G)(F),F;AI$1,F,a0;H$16,K,J;D	J,J;C(G)(J),J;H$16,I,L;D	L,L;C	J,(G)(L);a0:AI$2,F,a1;H$24,K,J;D	J,J;C(G)(J),J;H$24,I,L;D	L,L;C	J,(G)(L);a1:AI$3,F,a2;H$32,K,J;D	J,J;C(G)(J),J;H$32,I,L;D	L,L;C	J,(G)(L);a2:AI$4,F,a3;H$40,K,J;D	J,J;C(G)(J),J;H$40,I,L;D	L,L;C	J,(G)(L);a3:AI$5,F,a4;H$48,K,J;D	J,J;A(G)(J),J;H$48,I,L;D	L,L;A	J,(G)(L);a4:AI$6,F,a5;H$52,K,J;D	J,J;u(G)(J),J;H$52,I,L;D	L,L;AD	J,(G)(L);a5:AI$7,F,a6;H$54,K,J;D	J,J;u(G)(J),J;H$54,I,L;D	L,L;AD	J,(G)(L);a6:AI$8,F,a7;H$56,K,K;D	K,K;A(G)(K),K;H$56,I,J;D	J,J;A	K,(G)(J);a7:D	I,I;C(G)(I),K;AF	F,K,K;C	K,(G)(I);C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn37622(SB),$16-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
k(E),AU;s$-4,J,I;V	I,a0;C	32(E),J;C$-8,L;X	K,L,L;C	f,E;R	a2;a0:C	f,E
A E,r0+32(FP)
d(Z)
a1:X$4,L,L;a2:H	E,F,P;H$3,P,T;D	T,T;c(J)(T),T;Q$235,T;g	a5;H$2,P,T;D	T,T;c(J)(T),W;H$1,P,U;D	U,U;c(J)(U),Y;D	P,P;c(J)(P),j;Ar$16,W,$8,W;V	G,a3;H	E,K,n;AF	Y<<8,W,W;AF	j,W,W;H	W<<2,n,W;H$8,W,W;R	a4;a3:H	Y<<8,W,Y;H	j,Y,Y;H	Y<<2,L,W;a4:AH$10,W,$22,Y;k	Y,(J)(U);AH$18,W,$14,U;k	U,(J)(T);AH$2,W,$30,T;k	T,(J)(P);a5:H$4,E,E;Q	E,I;AQ	a1
A E,r0+32(FP)
d(Z)

TEXT ·Fn37642(SB),$16-20
N
C m+0(FP),E
C l0+8(FP),I
X$3,I,K;v$30,K;AQ	aa;X$4,I,I;A	I,I;v$29,I;AQ	a9;C$·Fn37642_jt28(SB),E;D I,AU;C(E)(AU<<3),AU;R(AU);z$0xD2883C5B;z$0xF2A2D7DB;z$0xF2C5069B;R a0;z$0xD28A273B;z$0xF2A2D83B;z$0xF2D5069B;R a1;z$0xD286199B;z$0xF2A2D71B;z$0xF2C6069B;R a2;z$0xD298F75B;z$0xF2A2D93B;z$0xF2D7869B;R a3;z$0xD295C93B;z$0xF2A2D99B;z$0xF2C4869B;R a4;z$0xD28AD3BB;z$0xF2B2E7FB;z$0xF2D7B05B;R a5;z$0xD2880F5B;z$0xF2B2E79B;z$0xF2C7305B;R a6;z$0xD28B437B;z$0xF2B2E8BB;z$0xF2D5B05B;R a7;z$0xD28E76BB;z$0xF2B2E51B;z$0xF2D5B05B;R ab;z$0xD294C2BB;z$0xF2B2E95B;z$0xF2C6305B;R a8;a0:C$26772640,E
A E,r0+16(FP)
d(Z)
a1:C$26772672,E
A E,r0+16(FP)
d(Z)
a2:C$26772704,E
A E,r0+16(FP)
d(Z)
a3:C$26772736,E
A E,r0+16(FP)
d(Z)
a4:C$26772768,E
A E,r0+16(FP)
d(Z)
a5:C$26772832,E
A E,r0+16(FP)
d(Z)
a6:C$26772800,E
A E,r0+16(FP)
d(Z)
a7:C$26772864,E
A E,r0+16(FP)
d(Z)
a8:C$26772608,E
A E,r0+16(FP)
d(Z)
a9:C$26772896,E;R	ad;aa:C$4611686018427387905,K;X	K,I,I;v$1,I;AW	ac;ab:C	f,E
A E,r0+16(FP)
d(Z)
ac:Q$1,I;l	ae;C$26772544,E;ad:
A E,r0+16(FP)
d(Z)
ae:C$26772576,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn37689(SB),$16-20
N
C m+0(FP),E
C l0+8(FP),I
X$3,I,K;v$30,K;AQ	aa;X$4,I,I;A	I,I;v$29,I;AQ	a9;C$·Fn37689_jt28(SB),E;D I,AU;C(E)(AU<<3),AU;R(AU);z$0xD28608FB;z$0xF2BF31FB;z$0xF2D1B71B;R a0;z$0xD280B81B;z$0xF2BF319B;z$0xF2DFB71B;R a1;z$0xD29BB03B;z$0xF2BF313B;z$0xF2C0B71B;R a2;z$0xD28784FB;z$0xF2BF365B;z$0xF2D2371B;R a3;z$0xD283E71B;z$0xF2BF35FB;z$0xF2C1371B;R a4;z$0xD29D3CDB;z$0xF2A3B67B;z$0xF2C7AA1B;R a5;z$0xD2828DBB;z$0xF2A3B6FB;z$0xF2D9AA1B;R a6;z$0xD294971B;z$0xF2A3B5DB;z$0xF2D7AA1B;R a7;z$0xD294C9DB;z$0xF2A3B97B;z$0xF2D9AA1B;R ab;z$0xD2840EDB;z$0xF2A3B81B;z$0xF2C72A1B;R a8;a0:C$26781560,E
A E,r0+16(FP)
d(Z)
a1:C$26781584,E
A E,r0+16(FP)
d(Z)
a2:C$26781608,E
A E,r0+16(FP)
d(Z)
a3:C$26781632,E
A E,r0+16(FP)
d(Z)
a4:C$26781656,E
A E,r0+16(FP)
d(Z)
a5:C$26781704,E
A E,r0+16(FP)
d(Z)
a6:C$26781680,E
A E,r0+16(FP)
d(Z)
a7:C$26781728,E
A E,r0+16(FP)
d(Z)
a8:C$26781536,E
A E,r0+16(FP)
d(Z)
a9:C$26781752,E;R	ad;aa:C$4611686018427387905,K;X	K,I,I;v$1,I;AW	ac;ab:C	f,E
A E,r0+16(FP)
d(Z)
ac:Q$1,I;l	ae;C$26781488,E;ad:
A E,r0+16(FP)
d(Z)
ae:C$26781512,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn4094(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),I;D	K,K;A(I)(K),J;H$2,J,L;Q	L,G;AG	a0;C$254,E;R	a4;a0:C$65535,L;Q	L,F;AQ	a1;H$1,J,G;A	G,(I)(K);AH$8,F,$24,G;D	J,J;k	G,(I)(J);C$2,E;R	a3;a1:H$4,J,L;Q	L,G;AG	a2;C$254,E;R	a4;a2:H$1,J,G;A	G,(I)(K);X$65536,F,G;AH$18,G,$14,L;C$216,P;AF	L,P,L;D	J,J;k	L,(I)(J);A(I)(K),J;H$1,J,L;A	L,(I)(K);AH$10,G,$22,G;D	J,J;k	G,(I)(J);A(I)(K),G;H$1,G,J;A	J,(I)(K);s$1023,F,J;C$56320,L;AF	J,L,F;AH$8,F,$24,J;D	G,G;k	J,(I)(G);C$4,E;a3:A(I)(K),G;H$1,G,J;A	J,(I)(K);D	G,K;k	F,(I)(K);a4:k	E,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn4141(SB),$112-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$108,I,J;D	J,J;A(F)(J),J;H$20,J,L;D	L,L;A(F)(L),P;Q$3,P;l	a0;C$10,I;R	a9;a0:
C	E,m+0(FP)
A	J,68a;C	L,96a;H$4,J,J;D	J,J;C	J,88a;A(F)(J),J;D	J,J;A(F)(J),I;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn4160(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a6;C	32(F),K;A	68a,G;H$24,G,J;D	J,J;A	E,(K)(J);V	E,a8;C	J,80a;H$12,G,G;D	G,G;C	G,72a;A(K)(G),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn3928(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),K;C	72a,G;A	f,(K)(G);C	96a,F;C$4,J;A	J,(K)(F);A	68a,F;H$16,F,F;D	F,F;A(K)(F),I;V	I,a1;C	F,96a;C E,8a;A I,16a;O ·gcasmFwdFn3928(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),K;C	96a,G;A	f,(K)(G);C	72a,G;a1:C	88a,F;A(K)(F),J;H$8,J,L;D	L,L;A(K)(L),I;V	I,a2;C E,8a;A I,16a;O ·gcasmFwdFn4117(SB);A 24a,E
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),K;C	88a,G;A(K)(G),J;H$8,J,F;D	F,F;A	f,(K)(F);C	72a,G;C	88a,F;a2:H$4,J,J;D	J,J;A(K)(J),I;M	I,a3;C	80a,J;R	a8;a3:H$16,I,J;D	J,J;A(K)(J),J;Q	I,J;g	a4;C	80a,J;R	a8;a4:A(K)(G),G;V	G,a5;H$28,G,G;D	G,G;A	J,(K)(G);a5:C E,8a;A I,16a;O ·gcasmFwdFn4137(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:C	f,E
A E,r0+24(FP)
d(Z)
a7:C	32(K),K;C	88a,I;A(K)(I),I;H$4,I,I;D	I,I;A	f,(K)(I);C	80a,J;a8:A(K)(J),I;a9:C	I,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn4332(SB),$96-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;H	G,F,L;X$1,L,L;D	L,L;c(J)(L),L;D	G,P;c(J)(P),P;C	·_consts+576(SB),T;Ad	P,P,P;Aj	P,F,L,L;A(J)(T),P;M	P,a0;C	J,80a;A	P,72a;A	L,68a;O ·gcasmH442(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
C	80a,J;A	68a,L;A	72a,P;a0:V	P,ad;C	·_consts+584(SB),T;UDIVW	P,L,W;MSUBW	P,L,W,L;H	L<<4,T,P;D	P,P;A(J)(P),P;V	P,a1;AR$4,L,L;C$21700320,T;H	L,T,L;R	a9;a1:C	f,L;a2:M	L,a7;C	·_consts+600(SB),L;A(J)(L),K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn3771(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a6;V	E,a4;C	32(J),I
A	l1+12(FP),K
M	K,a3;H$28,E,K;D	K,K;A	E,(I)(K);R	a5;a3:H$28,E,G;D	G,G;A	K,(I)(G);R	a5;a4:C	f,E;a5:
A E,r0+24(FP)
d(Z)
a6:C	f,E
A E,r0+24(FP)
d(Z)
a7:H$4,L,I;D	I,I;A(J)(I),E
A E,r0+24(FP)
d(Z)
a8:AR$4,L,T;C$21700304,W;H	T,W,L;a9:H$8,L,T;D	T,T;A(J)(T),T;Q	T,F;l	aa;AG	ab;R	a1;aa:A	L,76a;C	P,I;C	G,K;C	F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn37983(SB);A 32a,E
C	m+0(FP),F
C	32(F),J;V	E,ac;C	F,E
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
A	76a,L;ab:H$12,L,L;D	L,L;A(J)(L),L;C	·_consts+592(SB),P;H	L<<4,P,P;D	P,P;A(J)(P),P;M	P,a8;R	a1;ac:C	F,E
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),F
A	76a,L;R	a2;ad:O	Tdiv(SB);Aa$0

TEXT ·Fn4376(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),G;A	80(E),F;A	F,100a;X$32,F,F;A	F,80(E);H$68,I,F;A	F,104a;H$84,I,J;D	J,J;C	J,112a;A(G)(J),K;C	F,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C	32(E),T
A	l0+8(FP),K
H$72,K,W;D	W,W;A	f,(T)(W)
A	l2+16(FP),W
Q$0,W
A	l1+12(FP),U
t	NE,U,f,Y;M	Y,a0;C	112a,G;A(T)(G),K;A	104a,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
C	m+0(FP),G
A	40(G),F;M	F,a2;A	100a,K;C	G,T;C	f,E;R	a4;a0:D	U,Y;c(T)(Y),T;Q$63,T;AA	EQ,T;H	U,T,F;X	T,W,J;C$28081424,I;C	f,G;C$20,L;C$1,P;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn4355(SB);A 48a,E
C	m+0(FP),T
A	40(T),W;M	W,a2;A	100a,K;C$28081444,G;Q	G,K;g	a4;A	E,108a;C	32(T),K;C	·_consts+608(SB),G;A(K)(G),I;C	T,E;C E,8a;A I,16a;O ·gcasmFwdFn3784(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),G;C	·_consts+608(SB),F;A	E,(G)(F);C	·_consts+616(SB),F;A(G)(F),I;C	K,E;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn4337(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),K;C	·_consts+616(SB),F;A	E,(K)(F);C	·_consts+624(SB),F;A(K)(F),I;M	I,a1;A	100a,K;C	G,T;A	108a,E;R	a4;a1:C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn4330(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:C	f,E
A E,r0+24(FP)
d(Z)
a3:C	32(K),I;C	·_consts+624(SB),G;A	E,(I)(G);C	K,T;A	108a,E;A	100a,K;a4:A	K,80(T)
A E,r0+24(FP)
d(Z)

TEXT ·Fn4377(SB),$128-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),G;A	80(E),F;A	F,100a;X$32,F,F;A	F,80(E);H$76,I,F;A	F,104a;H$84,I,J;D	J,J;C	J,112a;A(G)(J),K;C	F,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
C	m+0(FP),E
A	40(E),G;M	G,a2;C	32(E),T
A	l0+8(FP),K
H$80,K,W;D	W,W;A	f,(T)(W)
A	l2+16(FP),W
Q$0,W
A	l1+12(FP),U
t	NE,U,f,Y;M	Y,a0;C	112a,G;A(T)(G),K;A	104a,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
C	m+0(FP),G
A	40(G),F;M	F,a2;A	100a,K;C	G,T;C	f,E;R	a4;a0:D	U,Y;c(T)(Y),T;Q$35,T;AA	EQ,T;H	U,T,F;X	T,W,J;C$28081424,I;C	f,G;C$21,L;C$1,P;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn4355(SB);A 48a,E
C	m+0(FP),T
A	40(T),W;M	W,a2;A	100a,K;C$28081444,G;Q	G,K;g	a4;A	E,108a;C	32(T),K;C	·_consts+608(SB),G;A(K)(G),I;C	T,E;C E,8a;A I,16a;O ·gcasmFwdFn3784(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a2;C	32(K),G;C	·_consts+608(SB),F;A	E,(G)(F);C	·_consts+616(SB),F;A(G)(F),I;C	K,E;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn4337(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),K;C	·_consts+616(SB),F;A	E,(K)(F);C	·_consts+624(SB),F;A(K)(F),I;M	I,a1;A	100a,K;C	G,T;A	108a,E;R	a4;a1:C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn4330(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:C	f,E
A E,r0+24(FP)
d(Z)
a3:C	32(K),I;C	·_consts+624(SB),G;A	E,(I)(G);C	K,T;A	108a,E;A	100a,K;a4:A	K,80(T)
A E,r0+24(FP)
d(Z)

TEXT ·Fn4452(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$28,I,F;D	F,F;A(G)(F),F;Q$1,F;g	a3
A	K,l1+12(FP)
H$56,I,F;D	F,F;c(G)(F),F;H$48,I,I;Q$6,F;g	a0;D	I,F;A(G)(F),G;R	a1;a0:A	I,84a;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11520(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;V	E,a2;C	E,G
C	m+0(FP),E
a1:C	G,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn4414(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;V	E,a6;A	E,76a;C	G,E;C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a5;C	32(I),G
A	l1+12(FP),F
H$8,F,J;D	J,J;C$775,L;A	L,(G)(J);D	F,J;A	E,(G)(J);A	76a,J;H$12,J,J;D	J,J;A(G)(J),J;V	J,a6;D	J,L;A(G)(L),G;V	G,a6;H$4,J,J;R	a8;a2:C	G,E;C$9,I;C$1,K;C$4,G;A	84a,F;R	a4;a3:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a5;C$1,I;C	f,K;C	f,G;C	f,F;a4:C	F,J;C	G,F;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;V	L,a6;a5:
d(Z)
a6:
d(Z)
a7:H$4,F,J;C	E,I
A	l1+12(FP),F
a8:A	J,80a;C	I,E;C	F,I;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11571(SB)
C	m+0(FP),E
A	40(E),G;M	G,a5;C	32(E),G;A	80a,F;D	F,J;A(G)(J),G;M	G,a7;R	a6

TEXT ·Fn4783(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a7;H$16,I,J;D	J,J;A(F)(J),J;X$16,J,L;D	L,P;A(F)(P),T;M	T,a0;C	f,I;C$9058008,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),F;M	F,a8
d(Z)
a0:
A	K,l1+12(FP)
A	J,76a;A	L,72a;C	P,96a;X$8,J,I;D	I,I;C	I,88a;C	f,(F)(I);C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a8;C	32(I),J
A	l1+12(FP),F
H$8,F,L;D	L,L;C	L,80a;C$775,P;A	P,(J)(L);D	F,L;A	E,(J)(L);C	I,E;A	72a,I;C$3553,K;C$1,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn4785(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a8;C	32(J),K;A	76a,G;X$4,G,G;D	G,G;A	f,(K)(G);C	88a,F;A	E,(K)(F);Q$15,E;AL	a1;V	E,a6;l	a6;R	a2;a1:X$21,E,F;Q$1,F;AW	a6;Q$24,E;l	a6;Q$32,E;l	a6;a2:C	96a,F;A(K)(F),F;M	F,a3;C	f,F;R	a5;a3:H$540,F,F;D	F,F;A(K)(F),F;M	F,a4;C	f,F;R	a5;a4:H$24,F,F;D	F,F;A(K)(F),F;a5:A	F,(K)(G);C	J,E
A	l1+12(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;M	G,a8;C	32(K),E;C	80a,I;C$2,K;A	K,(E)(I);a6:
d(Z)
a7:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a9;a8:
d(Z)
a9:
d(Z)

TEXT ·Fn5097(SB),$80-12
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	a9;a0:
C	E,m+0(FP)
A	F,68a;C	32(E),J;X$32,F,G;A	G,80(E);H$80,I,L;D	L,L;A(J)(L),L;D	L,P;A(J)(P),P;V	P,a4;H$8,P,T;D	T,T;A(J)(T),T;Q$1,T;AW	a3;D	P,L;A(J)(L),L;H$28,L,P;D	P,P;A(J)(P),P;V	P,a1;H$56,P,L;D	L,L;c(J)(L),L;Q$1,L;g	a2;C$2,I;C$8988115,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13870(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;R	a5;a1:H$68,L,G;D	G,G;A(J)(G),G;w	56(E),(J,P);v	P,G;AG	a8;H	G<<4,J,G;w(G),(G,q);C	Ty12(SB),J;v	J,G;g	a7
A	I,l0+8(FP)
C(q),G;C	L,I;C	f,K;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a6;C	32(E),J
A	l0+8(FP),I
a2:H$104,I,K;D	K,K;C$-1,G;C	G,(J)(K);C E,8a;A I,16a;O ·gcasmFwdFn5096(SB)
C	m+0(FP),K
A	40(K),G;M	G,a6;C	K,F;R	a5;a3:H$24,L,L;D	L,L;A(J)(L),L;H$4,L,L;D	L,L;A(J)(L),L;X$16,F,P;D	P,P;A	L,(J)(P);X$16,F,G;C	f,I;C$9022407,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;R	a5;a4:H$24,L,F;D	F,F;A(J)(F),F;H$4,F,F;D	F,F;A(J)(F),F;D	G,L;A	F,(J)(L);C	f,I;C$9048228,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;a5:A	68a,E;A	E,80(F)
d(Z)
a6:
d(Z)
a7:C	G,E;C	J,I;C	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn5257(SB),$48-20
N
C m+0(FP),E
A l0+8(FP),I
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	aa;a0:C	32(E),F;X$32,G,G;A	G,80(E);C	·_consts+632(SB),G;A(F)(G),G;V	G,a5;C	·_consts+640(SB),J;A(F)(J),J;M	J,a1;H$29,I,J;D	J,J;c(F)(J),J;Q$1,J;g	a2;C	·_consts+648(SB),J;A(F)(J),J;V	J,a3;R	a2;a1:H$12,J,L;D	L,L;A(F)(L),L;V	L,a2;D	L,L;c(F)(L),L;Q$1,L;l	a2;C	·_consts+648(SB),L;A(F)(L),L;D	J,J;A(F)(J),J;Q	L,J;l	a3;a2:C	·_consts+648(SB),G;C	f,(F)(G);R	a5;a3:D	G,K;A(F)(K),K;H$4,K,G;D	G,G;c(F)(G),G;AO$6,G,a4;D	K,G;A(F)(G),J;H$1,J,J;A	J,(F)(G);a4:H$24,I,I;D	I,I;A	K,(F)(I);C	f,I;R	a6;a5:C	·_consts+656(SB),G;A(F)(G),G;w	56(E),(F,J);v	J,G;AG	a9;H	G<<4,F,G;w(G),(G,q);C	Ty9(SB),F;v	F,G;g	a8
C	E,m+0(FP)
C(q),K;O(K)
C	m+0(FP),K
A	40(K),G;M	G,a7;C	E,I;C	K,E;a6:A	80(E),K;H$32,K,K;A	K,80(E);C	I,E
A E,r0+16(FP)
d(Z)
a7:C	f,E
A E,r0+16(FP)
d(Z)
a8:C	G,E;C	F,I;C	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Aa$0;R	aa

TEXT ·Fn5272(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),G;A	96(E),F;X	F,G,F;Q$65536,F;AS	a0;O Hp0(SB);R	a8;a0:C	32(E),F;X$16,G,J;A	J,80(E);C	·_consts+664(SB),L;A(F)(L),F;w	56(E),(L,P);v	P,F;AG	a7;H	F<<4,L,F;w(F),(F,q);C	Ty4(SB),L;v	L,F;g	a6
C	E,m+0(FP)
A	G,68a;A	J,80a;C(q),G;O(G)
C	m+0(FP),G
A	40(G),F;M	F,a3;V	E,a5;C	32(G),I;H$84,E,K;D	K,K;A(I)(K),I;V	I,a5;A	E,84a;C	K,104a;C	G,E;C E,8a;O ·gcasmFwdFn5162(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a3;C	32(I),F;A	84a,K;H$104,K,J;D	J,J;A(F)(J),J;H$4,J,L;D	L,L;c(F)(L),L;AO$6,L,a1;D	J,L;A(F)(L),P;H$1,P,P;A	P,(F)(L);a1:A	E,76a;D	E,L;A	J,(F)(L);H$8,J,P;D	P,P;C(F)(P),T;CBNZ	T,a2;C	L,96a;C	P,88a;H$16,J,G;D	G,G;A(F)(G),K;H$20,J,G;C	I,E;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn13773(SB);C 24a,E
C	m+0(FP),G
C	32(G),F;C	88a,J;C	E,(F)(J);C	96a,J;A(F)(J),J;A	76a,E;C	G,I;A	84a,K;a2:C	F,112a;A	J,72a;H$4,E,F;C	I,E;C	F,I;C$156,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);C	104a,F;C	112a,J;A	f,(J)(F);C	·_consts+672(SB),F;A(J)(F),I;A	68a,F;X$8,F,F;D	F,F;C$13,L;A	L,(J)(F);A	80a,G;D	G,F;A	76a,L;A	L,(J)(F)
C	m+0(FP),E
A	72a,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13284(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:A	84a,E;C	F,G;a5:A	68a,I;A	I,80(G)
A E,r0+16(FP)
d(Z)
a6:C	F,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Aa$0;R	a8

TEXT ·Fn5312(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$28,I,F;D	F,F;A(G)(F),F;Q$2,F;AG	a6;V	F,a1;H$56,I,F;D	F,F;c(G)(F),F;Q$3,F;g	a0;C$1,E;R	a4;a0:Q$1,F;g	a2;a1:C	·_consts+680(SB),E;c(G)(E),E;H$8,K,I;D	I,I;Q$0,E;C$3,E;C$2,K;t	NE,E,K,E;A	E,(G)(I)
d(Z)
a2:Q$2,F;g	a3;C	f,E;R	a4;a3:
A	K,l1+12(FP)
H$48,I,I;A	I,84a;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11523(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a8;Q$2,E;l	a5;C	32(G),G;Q$0,E;AA	NE,E
A	l1+12(FP),K
a4:C	·_consts+680(SB),I;c(G)(I),I;H$8,K,K;D	K,K;Q$0,I;C$3,I;C$2,F;t	NE,I,F,I;A	I,(G)(K);C	·_consts+680(SB),I;k	E,(G)(I)
d(Z)
a5:C	G,E;C$9,I;C$1,K;C$3,G;A	84a,F;R	a7;a6:C	f,I;C$1,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a8;C$1,I;C	f,K;C	f,G;C	f,F;a7:C	F,J;C	G,F;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a8
d(Z)
a8:
d(Z)

TEXT ·Fn5370(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A	80(E),F;A	96(E),J;X	J,F,J;Q$65536,J;AS	a0;O Hp0(SB);R	a8;a0:
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	32(E),J;X$32,F,F;A	F,80(E);X$8,I,F;D	F,F;A(J)(F),F;w	·_consts+688(SB),(L,P);A(J)(L),L;A	L,(J)(P);H$81,F,L;D	L,L;c(J)(L),L;V	L,a2;w	·_consts+696(SB),(L,P);A(J)(L),L;A(J)(P),P;Q	L,P;g	a1;A	F,68a;C$28090392,I;C E,8a;A I,16a;O ·gcasmFwdFn13218(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;C	32(E),J;C	·_consts+696(SB),G;A(J)(G),L
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
A	68a,F;a1:H$72,F,P;D	P,P;C(J)(P),P;H$80,F,T;D	T,T;A(J)(T),T;H$8,L,W;D	W,W;A	T,(J)(W);D	L,L;C	P,(J)(L);C	·_consts+696(SB),L;A(J)(L),P;H$16,P,P;A	P,(J)(L);a2:D	F,L;A(J)(L),L;V	L,a3;H$60,L,L;D	L,L;A(J)(L),L;V	L,a3;w	56(E),(J,P);v	P,L;AG	a7;H	L<<4,J,J;w(J),(J,q);C	Ty8(SB),L;v	L,J;g	a6;C(q),G;C	F,I;C$28090392,K;O(G)
C	m+0(FP),E
A	40(E),G;M	G,a4;C	32(E),J
A	l0+8(FP),I
A	l1+12(FP),K
A	l2+16(FP),G
a3:C	·_consts+688(SB),F;A(J)(F),F;D	K,K;A	F,(J)(K);C	·_consts+696(SB),K;A(J)(K),K;D	G,G;X	F,K,K;Am$4,K,$28,K;A	K,(J)(G);C E,8a;A I,16a;O ·gcasmFwdFn13540(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a5;a4:C	f,E
A E,r0+24(FP)
d(Z)
a5:A	80(K),I;H$32,I,I;A	I,80(K)
A E,r0+24(FP)
d(Z)
a6:C	J,E;C	L,I;C	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn5462(SB),$16-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),F;H$4,I,J;D	J,J;A(F)(J),J;H$4,J,L;D	L,L;A(F)(L),L;M	L,a0;C	f,E;R	a4;a0:H$32,I,I;D	I,I;A(F)(I),I;Q	I,K;Ah	a1;C	f,E;R	a4;a1:H$28,J,I;D	I,I;A(F)(I),I;V	I,a2;D	I,I;A(F)(I),I;H$48,I,I;D	I,I;A(F)(I),I;AR$3,K,K;H	K<<1,K,K;H	I,K,I;D	I,K;A(F)(K),K;H$4,I,J;D	J,J;A(F)(J),J;H$8,I,I;D	I,I;A(F)(I),I;H$8,G,L;D	L,L;A	I,(F)(L);H$4,G,L;D	L,L;A	J,(F)(L);D	G,G;A	K,(F)(G);AM$65280,I;g	a3;C$1,E
A E,r0+24(FP)
d(Z)
a2:H$40,J,I;D	I,I;A(F)(I),I;H	K<<4,I,I;D	I,K;A(F)(K),K;H$4,I,J;D	J,J;A(F)(J),J;H$8,I,I;D	I,I;A(F)(I),I;H$8,G,L;D	L,L;A	I,(F)(L);H$4,G,L;D	L,L;A	J,(F)(L);D	G,G;A	K,(F)(G);AM$65280,I;l	a5;a3:D	K,I;A(F)(I),K;H$1,K,K;A	K,(F)(I);C$1,E;a4:
A E,r0+24(FP)
d(Z)
a5:C$1,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn5879(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
k(E),AU;V	K,a3
A	K,l1+12(FP)
C	32(E),F;C	F,80a;H$4,I,J;D	J,J;A(F)(J),J;D	J,L;H$24,J,J;D	J,J;A(F)(J),J;A	J,68a;H$122,J,J;D	J,J;C	J,72a;A(F)(L),F;A	F,64a;C	K,I;C	f,K;C$144,G;C E,8a;S(I,K),16a;A G,24a;O Hp2(SB);C	72a,F;C	80a,J;c(J)(F),F;AI$3,F,a0;A	68a,I
A	l1+12(FP),G
C$16384,E;R	a1;a0:A	68a,I;D	I,K;D(J)(K),K
A	l1+12(FP),G
H$48,G,F;D	F,F;C	K,(J)(F);C$32768,E;a1:H$16,I,K;D	K,K;A(J)(K),K;s$511,K,K;AF	K,E,K;H$24,G,F;D	F,F;A	K,(J)(F);H$4,I,L;D	L,L;D(J)(L),L;H$88,G,P;D	P,P;C	L,(J)(P);H$104,G,P;D	P,P;C	L,(J)(P);H$72,G,P;D	P,P;C	L,(J)(P);A	64a,L;H$268,L,L;D	L,L;c(J)(L),L;AO$2,L,a2;C$49517,L;s	L,K,K;A	K,(J)(F);a2:H$40,G,K;D	K,K;C$-1,F;C	F,(J)(K);H$16,G,K;D	K,K;C$1,L;C	L,(J)(K);D	G,K;C$12,L;C	L,(J)(K);H$64,G,K;D	K,K;C	F,(J)(K);H$56,G,K;D	K,K;C$-1,F;A	F,(J)(K);H$120,I,I;D	I,I;u(J)(I),I;H$8,G,K;D	K,K;C	I,(J)(K);C	f,E
A E,r0+16(FP)
d(Z)
a3:C$-1,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn5920(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$28,I,F;D	F,F;A(G)(F),G;V	G,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;M	I,a4
d(Z)
a0:
A	K,l1+12(FP)
C	f,I;C	f,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn14087(SB);A 24a,E;AO$31,E,a2;A	E,84a;AR$2,E,I
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;A	E,92a;A	84a,I;C	E,G;C	K,E;C	G,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn14087(SB);A 24a,E;AI$31,E,a1
C	m+0(FP),E
C	32(E),K;C	·_consts+40(SB),G;A(K)(G),G;C	·_consts+712(SB),F;A	G,(K)(F);A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),E
A	l1+12(FP),I
H$8,I,I;D	I,I;C$2,K;A	K,(E)(I)
d(Z)
a1:A	E,88a;C	E,I
C	m+0(FP),E
C E,8a;A I,16a;O ·gcasmFwdFn13257(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a4;C	32(K),G
A	l1+12(FP),F
H$8,F,J;D	J,J;C$775,L;A	L,(G)(J);D	F,F;A	E,(G)(F);C	E,I;C	K,E;C E,8a;A I,16a;O ·gcasmFwdFn13263(SB)
C	m+0(FP),E
A	40(E),K;M	K,a4;A	88a,I;V	I,a3;C	32(E),F;C	f,K;A	92a,G;R	a6;a2:
C	m+0(FP),E
C	32(E),E
A	l1+12(FP),I
H$8,I,I;D	I,I;C$2,K;A	K,(E)(I);C	·_consts+40(SB),I;A(E)(I),I;C	·_consts+712(SB),K;A	I,(E)(K)
d(Z)
a3:A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;M	K,a4
d(Z)
a4:
d(Z)
a5:C	32(E),L;A	80a,P;H$4,P,G;C	F,K;C	L,F;a6:A	G,80a;C	K,96a;D	G,J;D(F)(J),G
A	l1+12(FP),I
C E,8a;A I,16a;STP(K,G),24a;O ·gcasmFwdFn11558(SB)
C	m+0(FP),E
A	40(E),F;M	F,a4;C	96a,F;H$1,F,F;A	88a,J;D	J,L;v	F,L;g	a5;R	a3

TEXT ·Fn6353(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;A	80(E),J;A	J,96a;X$80,J,L;A	L,100a;A	L,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$32,J,L;D	L,L;X$16,J,P;A	P,(F)(L);X$36,J,L;D	L,L;X$8,J,P;A	P,(F)(L);X$40,J,L;D	L,L;X$24,J,P;A	P,(F)(L);X$44,J,L;D	L,L;X$12,J,P;A	P,(F)(L);X$48,J,L;D	L,L;X$4,J,P;A	P,(F)(L);X$48,J,G;C$8570544,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;g	a0;C$-1,E;R	a3;a0:C	32(F),P;A	96a,T;X$16,T,W;D	W,W;A(P)(W),W;X$64,T,U;D	U,U;A	W,(P)(U);X$4,T,W;D	W,W;A(P)(W),W;A	100a,L;D	L,U;A	W,(P)(U);X$12,T,W;D	W,W;A(P)(W),W;X$76,T,U;D	U,U;A	W,(P)(U);X$24,T,W;D	W,W;C(P)(W),W;X$72,T,U;D	U,U;A	W,(P)(U);X$8,T,W;D	W,W;A(P)(W),W;X$68,T,T;D	T,T;A	W,(P)(T);C	F,E
A	l1+12(FP),I
A	l4+24(FP),K
A	l2+16(FP),G
C$9305513,F;C$8600108,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn6514(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a2;a1:C	f,E
A E,r0+32(FP)
d(Z)
a2:C	32(P),I
A	l3+20(FP),K
D	K,K;A	E,(I)(K);C	P,F;C	f,E;a3:A	96a,I;A	I,80(F)
A E,r0+32(FP)
d(Z)

TEXT ·Fn6396(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;A	80(E),J;A	J,96a;X$80,J,L;A	L,100a;A	L,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$32,J,L;D	L,L;X$24,J,P;A	P,(F)(L);X$36,J,L;D	L,L;X$16,J,P;A	P,(F)(L);X$40,J,L;D	L,L;X$8,J,P;A	P,(F)(L);X$44,J,L;D	L,L;X$12,J,P;A	P,(F)(L);X$48,J,L;D	L,L;X$4,J,P;A	P,(F)(L);X$48,J,G;C$8785150,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;g	a0;C$-1,E;R	a3;a0:C	32(F),P;A	96a,T;X$24,T,W;D	W,W;C(P)(W),W;X$64,T,U;D	U,U;C	W,(P)(U);X$4,T,W;D	W,W;A(P)(W),W;A	100a,L;D	L,U;A	W,(P)(U);X$12,T,W;D	W,W;A(P)(W),W;X$76,T,U;D	U,U;A	W,(P)(U);X$8,T,W;D	W,W;A(P)(W),W;X$72,T,U;D	U,U;A	W,(P)(U);X$16,T,W;D	W,W;A(P)(W),W;X$68,T,T;D	T,T;A	W,(P)(T);C	F,E
A	l1+12(FP),I
A	l4+24(FP),K
A	l2+16(FP),G
C$9172839,F;C$8785210,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn6514(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a2;a1:C	f,E
A E,r0+32(FP)
d(Z)
a2:C	32(P),I
A	l3+20(FP),K
D	K,K;A	E,(I)(K);C	P,F;C	f,E;a3:A	96a,I;A	I,80(F)
A E,r0+32(FP)
d(Z)

TEXT ·Fn6397(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;A	80(E),J;A	J,96a;X$80,J,L;A	L,100a;A	L,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$32,J,L;D	L,L;X$24,J,P;A	P,(F)(L);X$36,J,L;D	L,L;X$16,J,P;A	P,(F)(L);X$40,J,L;D	L,L;X$8,J,P;A	P,(F)(L);X$44,J,L;D	L,L;X$12,J,P;A	P,(F)(L);X$48,J,L;D	L,L;X$4,J,P;A	P,(F)(L);X$48,J,G;C$8997804,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;g	a0;C$-1,E;R	a3;a0:C	32(F),P;A	96a,T;X$24,T,W;D	W,W;AJ(P)(W),F0;X$64,T,W;D	W,W;AJ	F0,(P)(W);X$4,T,W;D	W,W;A(P)(W),W;A	100a,L;D	L,U;A	W,(P)(U);X$12,T,W;D	W,W;A(P)(W),W;X$76,T,U;D	U,U;A	W,(P)(U);X$8,T,W;D	W,W;A(P)(W),W;X$72,T,U;D	U,U;A	W,(P)(U);X$16,T,W;D	W,W;A(P)(W),W;X$68,T,T;D	T,T;A	W,(P)(T);C	F,E
A	l1+12(FP),I
A	l4+24(FP),K
A	l2+16(FP),G
C$9197791,F;C$8864175,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn6514(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a2;a1:C	f,E
A E,r0+32(FP)
d(Z)
a2:C	32(P),I
A	l3+20(FP),K
D	K,K;A	E,(I)(K);C	P,F;C	f,E;a3:A	96a,I;A	I,80(F)
A E,r0+32(FP)
d(Z)

TEXT ·Fn6418(SB),$112-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
C	32(E),F;A	80(E),J;A	J,96a;X$80,J,L;A	L,100a;A	L,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$32,J,L;D	L,L;X$20,J,P;A	P,(F)(L);X$36,J,L;D	L,L;X$16,J,P;A	P,(F)(L);X$40,J,L;D	L,L;X$8,J,P;A	P,(F)(L);X$44,J,L;D	L,L;X$12,J,P;A	P,(F)(L);X$48,J,L;D	L,L;X$4,J,P;A	P,(F)(L);X$48,J,G;C$8391515,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;g	a0;C$-1,E;R	a3;a0:C	32(F),P;A	96a,T;X$20,T,W;D	W,W;A(P)(W),W;X$64,T,U;D	U,U;A	W,(P)(U);X$4,T,W;D	W,W;A(P)(W),W;A	100a,L;D	L,U;A	W,(P)(U);X$12,T,W;D	W,W;A(P)(W),W;X$76,T,U;D	U,U;A	W,(P)(U);X$8,T,W;D	W,W;A(P)(W),W;X$72,T,U;D	U,U;A	W,(P)(U);X$16,T,W;D	W,W;A(P)(W),W;X$68,T,T;D	T,T;A	W,(P)(T);C	F,E
A	l1+12(FP),I
A	l4+24(FP),K
A	l2+16(FP),G
C$9174075,F;C$8437258,J;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;O ·gcasmFwdFn6514(SB);A 40a,E
C	m+0(FP),P
A	40(P),T;V	T,a2;a1:C	f,E
A E,r0+32(FP)
d(Z)
a2:C	32(P),I
A	l3+20(FP),K
D	K,K;A	E,(I)(K);C	P,F;C	f,E;a3:A	96a,I;A	I,80(F)
A E,r0+32(FP)
d(Z)

TEXT ·Fn6496(SB),$80-36
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A	80(E),F;A	F,64a;X$32,F,J;A	J,80(E);X$4,F,K;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn6499(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;C	32(G),F;AI$31,E,a1
A	l2+16(FP),J
H$148,J,J;D	J,J;u(F)(J),J;M	J,a0
A	l1+12(FP),I
H$8,I,I;D	I,I;C$2,K;A	K,(F)(I);A	64a,J;C$-1,E;R	a8;a0:C	G,E
A	l3+20(FP),I
C	f,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11567(SB)
C	m+0(FP),G
A	40(G),F;M	F,a5;A	64a,J;C$-1,E;R	a8;a1:A	64a,J;X$4,J,L;D	L,L;A(F)(L),I;Q$0,I;AL	a2;X$16,J,L;D	L,L;C$7,P;A	P,(F)(L);X$24,J,L;D	L,L;C$23707240,P;A	P,(F)(L);R	a3;a2:A	I,68a;C	G,E;C E,8a;A I,16a;O ·gcasmFwdFn13257(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;C	32(K),J;A	64a,L;X$16,L,P;D	P,P;C$775,T;A	T,(J)(P);X$24,L,P;D	P,P;A	E,(J)(P);X$24,L,J;C	K,E
A	l2+16(FP),I
C	J,K;A	68a,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn6500(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	32(E),F;C	E,G;A	64a,J;a3:
A	l2+16(FP),L
H$148,L,L;D	L,L;u(F)(L),L;M	L,a4;X$16,J,I;D	I,I;A(F)(I),I
A	l1+12(FP),K
H$8,K,L;D	L,L;A	I,(F)(L);X$24,J,I;D	I,I;C(F)(I),I;D	K,K;C	I,(F)(K);R	a7;a4:
A	l3+20(FP),L
D	L,L;A(F)(L),I;X$24,J,K;C	G,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn13302(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;V	F,a6;a5:C	f,E
A E,r0+32(FP)
d(Z)
a6:A	64a,J;a7:C	f,E;a8:A	J,80(G)
A E,r0+32(FP)
d(Z)

TEXT ·Fn6520(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A	80(E),F;X$32,F,J;C	32(E),L;A	J,80(E);A	K,J;AI$31,K,a0;X$1,F,P;D	P,P;k	f,(L)(P);X$2,F,P;C	f,T;X	J,T,J;R	a6;a0:X$1,F,P;D	P,P;k	f,(L)(P);X$1,F,P;R	a2;a1:C	W,J;a2:X$1,P,P;D	P,T;C$-3689348814741910323,W;As	W,J,W;Ag$3,W,W;H	W,W,U;H	U<<2,U,U;X	U,J,U;AF$48,U,U;k	U,(L)(T);v$9,J;AQ	a1;a3:
C	E,m+0(FP)
A	F,68a;X	P,F,F;X$1,F,G;C	P,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn6484(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4
d(Z)
a4:A	68a,E;A	E,80(F)
d(Z)
a5:C	W,J;a6:D	P,T;X$1,P,P;C$-3689348814741910323,W;As	W,J,W;Ag$3,W,W;H	W,W,U;H	U<<2,U,U;X	U,J,U;AF$48,U,U;k	U,(L)(T);v$9,J;AQ	a5;D	P,J;C$45,T;k	T,(L)(J);R	a3

TEXT ·Fn6521(SB),$80-24
N
C m+0(FP),E
A l0+8(FP),I
C l1+16(FP),K
A	80(E),F;X$32,F,J;C	32(E),L;A	J,80(E);AI$63,K,a0;X$1,F,J;D	J,J;k	f,(L)(J);C	f,J;X	K,J,J;X$2,F,P;R	a6;a0:X$1,F,J;D	J,J;k	f,(L)(J);X$1,F,J;R	a2;a1:C	T,K;a2:X$1,J,J;D	J,P;C$-3689348814741910323,T;As	T,K,T;Ag$3,T,T;H	T,T,W;H	W<<2,W,W;X	W,K,W;AF$48,W,W;k	W,(L)(P);v$9,K;AQ	a1;a3:
C	E,m+0(FP)
A	F,68a;X	J,F,F;X$1,F,G;C	J,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn6484(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4
d(Z)
a4:A	68a,E;A	E,80(F)
d(Z)
a5:C	W,J;a6:D	P,T;X$1,P,P;C$-3689348814741910323,W;As	W,J,W;Ag$3,W,W;H	W,W,U;H	U<<2,U,U;X	U,J,U;AF$48,U,U;k	U,(L)(T);v$9,J;AQ	a5;D	P,T;C$45,W;k	W,(L)(T);C	P,J;R	a3

TEXT ·Fn6683(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),G;H$24,I,F;D	F,F;C	F,72a;A(G)(F),F;H$16,I,J;D	J,J;A(G)(J),G;MVN	G,G;AH$30,G,$1,G;X	G,F,G;AR$4,G,G;C$83368,F;H	G,F,K;C$1,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;A	E,68a;C	32(G),F;C	·_consts+720(SB),J;H	E,J,J;D	J,J;C$-1,L;AD	L,(F)(J);C	G,E;C$1,I;C$208,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;C	32(G),I;A	68a,K;D	K,K;A	E,(I)(K);C	G,E;C E,8a;O ·gcasmFwdFn11440(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a3;C	32(I),J;A	68a,L;H$20,L,L;D	L,L;A	E,(J)(L);C	f,K;C$4974,G;C	f,F;C	E,J;C	I,E;C	J,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3;C E,8a;O ·gcasmFwdFn11440(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a3;C	32(I),J;C	·_consts+728(SB),L;A	68a,P;H	P,L,L;D	L,L;A	E,(J)(L);C	f,K;C$4975,G;C	f,F;C	E,J;C	I,E;C	J,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),E
A	40(E),J;M	J,a3;C$83320,G;A	68a,F;H	F,G,I;A	I,64a
A	l0+8(FP),K
C E,8a;S(I,K),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),E
A	40(E),G;M	G,a3;C	32(E),F;C	F,80a;C	·_consts+736(SB),J;A	68a,L;H	L,J,J;D	J,J;A	f,(F)(J);C	72a,J;A(F)(J),J;V	J,a4
A	l0+8(FP),P
H$19,P,T;D	T,T;c(F)(T),T;C$83352,W;H	L,W,W;AI$1,T,a0;H$216,P,T;D	T,T;A(F)(T),T;M	T,a1;a0:H$32,P,T;R	a2;a1:C	·_consts(SB),U;A(F)(U),U;H	T,U,U;D	U,U;A(F)(U),T;a2:D	T,T;A(F)(T),T;D	P,P;c(F)(P),P;H	J<<4,T,U;Q$1,P;g	ab;s$3,J,P;M	P,a9;R	a5;a3:C	f,E
A E,r0+16(FP)
d(Z)
a4:C$27996444,I;C$23768808,K;C$104,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);C	·_consts+744(SB),F;C$4976,J;C	80a,L;A	J,(L)(F);C	·_consts+752(SB),F;C$83320,J;A	J,(L)(F);C	·_consts+760(SB),F;A	68a,J;H	J,F,F;D	F,F;C$27996444,J;A	J,(L)(F);C	·_consts+768(SB),F;A	f,(L)(F);A	64a,E
A E,r0+16(FP)
d(Z)
a5:X$1,J,J;s$268435455,J,J;Q$3,J;AG	a7;R	a4;a6:H$64,W,W;C	J,T;a7:H$8,T,J;D	J,J;C(F)(J),J;H$8,W,P;D	P,P;C	J,(F)(P);D	T,J;C(F)(J),J;D	W,P;C	J,(F)(P);H$24,T,J;D	J,J;C(F)(J),J;H$24,W,P;D	P,P;C	J,(F)(P);H$16,T,J;D	J,J;C(F)(J),J;H$16,W,P;D	P,P;C	J,(F)(P);H$40,T,J;D	J,J;C(F)(J),J;H$40,W,P;D	P,P;C	J,(F)(P);H$32,T,J;D	J,J;C(F)(J),J;H$32,W,P;D	P,P;C	J,(F)(P);H$48,T,J;D	J,J;C(F)(J),J;H$48,W,P;D	P,P;C	J,(F)(P);H$56,T,J;D	J,J;C(F)(J),J;H$56,W,P;D	P,P;C	J,(F)(P);H$64,T,J;Q	J,U;g	a6;R	a4;a8:X$1,P,P;a9:H$8,T,Y;D	Y,Y;C(F)(Y),Y;H$8,W,j;D	j,j;C	Y,(F)(j);D	T,Y;C(F)(Y),Y;D	W,j;C	Y,(F)(j);H$16,W,W;H$16,T,T;Q$1,P;g	a8;R	a5;aa:H$16,W,W;C	J,T;ab:H$4,T,J;D	J,J;A(F)(J),J;D	T,P;A(F)(P),P;H$8,T,Y;D	Y,Y;A(F)(Y),Y;H$8,W,j;D	j,j;A	Y,(F)(j);H$4,W,j;D	j,j;A	J,(F)(j);D	W,J;A	P,(F)(J);AM$65280,Y;l	ac;D	P,J;A(F)(J),P;H$1,P,P;A	P,(F)(J);ac:H$12,T,J;D	J,J;A(F)(J),J;H$12,W,P;D	P,P;A	J,(F)(P);H$16,T,J;Q	J,U;g	aa;R	a4

TEXT ·Fn6877(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,72a;X$272,L,F;A	F,80(E);H$16,I,P;D	P,P;A(J)(P),P;A	P,80a;X$6,P,T;D	T,T;u(J)(T),T;X$268,L,W;D	W,W;A	T,(J)(W);X$268,P,P;A	P,76a;D	F,T;A	P,(J)(T);X$256,L,I;A	I,92a;C$255,K;C$9094969,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11088(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a2;C	32(J),K;A	76a,G;D	G,G;c(K)(G),G;M	G,a0
A	l1+12(FP),I
C$1,E;C	K,F;C	J,K;R	a5;a0:A	80a,G;X$12,G,G;D	G,G;A(K)(G),G;M	G,a1
A	l1+12(FP),I
C$1,E;C	K,F;C	J,K;R	a5;a1:A	E,88a;H$28,E,K;s$-8,K,I;C	J,E;C E,8a;A I,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	32(K),F;H$16,E,J;D	J,J;A	88a,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);V	G,a4;A	E,84a;C	F,96a;H$20,E,I;C	K,E;A	92a,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);A	84a,E
C	m+0(FP),K
A	88a,G;C	96a,F;a4:
A	l1+12(FP),I
D	I,J;A	E,(F)(J);H	G,E,E;H$20,E,E;D	E,E;k	f,(F)(E);C$262,E;a5:H$8,I,I;D	I,I;A	E,(F)(I);A	72a,E;A	E,80(K)
d(Z)

TEXT ·Fn6968(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;C	·_consts+728(SB),J;H	I,J,J;D	J,J;A(F)(J),J;H$20,J,L;D	L,L;A(F)(L),L;V	L,a0
C	E,m+0(FP)
A	K,l1+12(FP)
H$8,J,P;D	P,P;H$16,J,J;D	J,J;A(F)(P),P;A	P,80a;A(F)(J),J;R	a2;a0:
d(Z)
a1:AR$2,P,T;s$16,T,T;X	T,J,T;H$32,T,J;X$1,L,L;a2:H$8,J,T;D	T,T;c(F)(T),T;V	T,a8;D	J,T;A(F)(T),T;V	T,a8;A	J,100a;A	T,92a;A	L,88a;D	T,J;A(F)(J),I;C$1,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn6490(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a9;C	32(E),F;A	92a,J;H$40,J,J;D	J,J;A(F)(J),J;M	J,a3
A	l1+12(FP),K
A	100a,J;A	88a,L;A	80a,P;R	a8;a3:H$20,J,L;D	L,L;A(F)(L),L;M	L,a4
A	l1+12(FP),K
A	100a,J;A	88a,L;A	80a,P;R	a8;a4:H$8,J,P;D	P,P;H$16,J,J;D	J,J;A(F)(P),P;A	P,76a;A(F)(J),J;R	a6;a5:AR$2,P,T;s$16,T,T;X	T,J,T;H$32,T,J;X$1,L,L;a6:H$8,J,T;D	T,T;c(F)(T),T;V	T,a7;A	J,96a;A	L,84a;D	J,J;A(F)(J),J;D	J,J;A(F)(J),I
A	l1+12(FP),K
C$1,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn6490(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,a9;C	32(E),F;A	96a,J;A	84a,L;A	76a,P;a7:Q$1,L;g	a5
A	l1+12(FP),K
A	100a,J;A	88a,L;A	80a,P;a8:Q$1,L;g	a1;R	a0;a9:
d(Z)

TEXT ·Fn7238(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a6;H$16,I,J;D	J,J;A(F)(J),J;X$16,J,J;D	J,J;A(F)(J),J;M	J,a1;C	·_consts+776(SB),J;A(F)(J),J;V	J,a0;H$16,J,J;D	J,J;A(F)(J),J;C	·_consts+784(SB),L;A(F)(L),F;Q	J,F;l	a4;a0:C	f,I;C$8521472,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a1:D	J,E;A(F)(E),E;M	E,a3;H$4,J,E;D	E,E;A(F)(E),E;D	K,I;A	E,(F)(I);H$4,E,I;D	I,I;c(F)(I),I;AO$6,I,a2;D	E,E;A(F)(E),I;H$1,I,I;A	I,(F)(E);H$8,K,E;D	E,E;C$262,I;A	I,(F)(E)
d(Z)
a2:H$8,K,E;D	E,E;C$6,I;A	I,(F)(E)
d(Z)
a3:H$8,E,E;D	E,E;A(F)(E),E;D	K,I;A	E,(F)(I);H$4,E,I;D	I,I;c(F)(I),I;AO$6,I,a5;D	E,E;A(F)(E),I;H$1,I,I;A	I,(F)(E);H$8,K,E;D	E,E;C$262,I;A	I,(F)(E);a4:
d(Z)
a5:H$8,K,E;D	E,E;C$6,I;A	I,(F)(E)
d(Z)
a6:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn774(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,80a;X$16,J,L;A	L,80(E);H$28,I,P;D	P,P;A(F)(P),P;M	P,a7;H$16,I,P;D	P,P;A(F)(P),P;X$12,P,T;D	T,T;A(F)(T),W;V	W,a6;X$8,P,W;D	W,W;c(F)(W),W;V	W,a6;X$16,P,P;D	P,P;A(F)(P),I;M	I,a0;C	f,I;C$9048257,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a9;R	a8;a0:
A	K,l1+12(FP)
A	L,84a;C	T,96a;C	P,88a;C E,8a;A I,16a;O ·gcasmFwdFn22903(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;C	32(K),G;V	E,a5;C	96a,F;A(G)(F),F;A	F,76a;C	88a,J;A(G)(J),L;M	L,a1;C	f,G;R	a2;a1:D	L,L;A(G)(L),G;a2:C	K,E;C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn23098(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;A	E,72a;C	32(K),G;C	88a,F;A(G)(F),F;M	F,a3;C	f,G;R	a4;a3:D	F,F;A(G)(F),G;a4:C	K,E;C	G,I;C E,8a;A I,16a;O ·gcasmFwdFn22924(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a9;C	32(K),J;A	84a,F;D	F,L;A	E,(J)(L);C	K,E;A	76a,I;A	72a,K;C$8621614,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn743(SB)
C	m+0(FP),J
A	40(J),L;M	L,a9;C	32(J),E
A	l1+12(FP),I
H$8,I,I;D	I,I;C$2,K;A	K,(E)(I);C	J,F;R	a8;a5:
A	l1+12(FP),E
H$8,E,E;D	E,E;C$3,I;A	I,(G)(E);C	K,F;R	a8;a6:C	f,I;C$9048417,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a9;R	a8;a7:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),K;M	K,a9;C	I,F;a8:A	80a,E;A	E,80(F)
d(Z)
a9:
d(Z)

TEXT ·Fn7843(SB),$80-24
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;D	G,L;H$8,I,P;D	P,P;c(J)(P),P;A(J)(L),L;Q$8,P;g	a1;D	I,P;A(J)(P),P;H$16,P,T;D	T,T;A(J)(T),T;C	·_consts+792(SB),W;A(J)(W),W;Q	T,W;g	a2;X$32,P,P;D	P,P;A(J)(P),P;AI$31,P,a0;C	F,I;C$9048203,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn7818(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a0:H	K<<2,L,E;X$4,E,E;D	E,E;A	P,(J)(E)
d(Z)
a1:Q$9,P;l	a3;a2:C	F,I;C$8987169,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn7818(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7;R	a5;a3:
A	K,l1+12(FP)
A	F,l3+20(FP)
A	L,68a;w	·_consts+800(SB),(L,P);A(J)(L),G;A(J)(P),F;C	f,K;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13506(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a7;M	E,a4;C	J,E
A	l3+20(FP),I
C$8783371,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn7818(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a4:A	68a,L
A	l1+12(FP),P
H	P<<2,L,L;X$4,L,G;C	E,I;C$1,K;C$8,F;C	J,E;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11115(SB);A 32a,E
C	m+0(FP),J
A	40(J),L;M	L,a7;AV$1,E;l	a6;a5:
d(Z)
a6:C	J,E
A	l3+20(FP),I
C$9059566,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn7818(SB)
C	m+0(FP),F
A	40(F),F;V	F,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn7897(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,64a;X$16,J,G;A	G,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$12,J,L;D	L,L;X$8,J,P;A	P,(F)(L);D	G,L;X$4,J,J;A	J,(F)(L);C$8635180,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a2;C	32(F),J;AV$1,E;l	a1;A	64a,L;X$8,L,P;D	P,P;A(J)(P),P;Q$32,P;l	a0;C	·_consts+816(SB),L;A(J)(L),I;C	F,E;C$1,K;C$8838641,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11514(SB)
C	m+0(FP),J
A	40(J),L;M	L,a2;R	a4;a0:C	F,E;C E,8a;O ·gcasmFwdFn11440(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a2;A	E,68a;C	32(I),G;H$16,E,F;D	F,F;C$32,J;A	J,(G)(F);H$8,E,F;D	F,F;C	f,(G)(F);D	E,F;C$94489280513,J;C	J,(G)(F);A	64a,F;X$4,F,F;D	F,F;A(G)(F),K;H$20,E,G;C	I,E;C	G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn36997(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a2;C	32(G),E
A	l1+12(FP),I
D	I,K;A	68a,F;A	F,(E)(K);H$52,F,K;D	K,K;k	f,(E)(K);H$4,F,K;D	K,K;A(E)(K),K;s$64,K,K;H$8,I,I;D	I,I;Q$0,K;C$6,K;C$262,F;t	NE,K,F,K;A	K,(E)(I);C	G,J;R	a4;a1:C	·_consts+776(SB),K;A(J)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn7880(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	K,J;a4:A	64a,E;A	E,80(J)
d(Z)

TEXT ·Fn8004(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,72a;X$16,J,G;A	G,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$12,J,L;D	L,L;X$8,J,P;A	P,(F)(L);D	G,L;X$4,J,J;A	J,(F)(L);C$8635180,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a2;C	32(F),J;AV$1,E;l	a1;A	72a,L;X$8,L,P;D	P,P;A(J)(P),P;Q$1248,P;l	a0;C	·_consts+816(SB),L;A(J)(L),I;C	F,E;C$1,K;C$8839564,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11514(SB)
C	m+0(FP),J
A	40(J),L;M	L,a2;R	a4;a0:X$4,L,I;D	I,I;A(J)(I),I;A	I,68a;C	F,E;C E,8a;O ·gcasmFwdFn11453(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a2;A	E,76a;C	32(I),F;C	F,80a;H$16,E,J;D	J,J;C$1216,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);H$20,E,F;A	68a,J;H$32,J,K;C	I,E;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
A	l1+12(FP),F
H$8,F,J;D	J,J;C$262,L;C	80a,P;A	L,(P)(J);D	F,F;A	76a,J;A	J,(P)(F);H$1236,J,F;D	F,F;k	f,(P)(F)
C	m+0(FP),J
R	a4;a1:C	·_consts+776(SB),K;A(J)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn7880(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	K,J;a4:A	72a,E;A	E,80(J)
d(Z)

TEXT ·Fn8010(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,72a;X$16,J,G;A	G,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$12,J,L;D	L,L;X$8,J,P;A	P,(F)(L);D	G,L;X$4,J,J;A	J,(F)(L);C$8635180,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a2;C	32(F),J;AV$1,E;l	a1;A	72a,L;X$8,L,P;D	P,P;A(J)(P),P;Q$3584,P;l	a0;C	·_consts+816(SB),L;A(J)(L),I;C	F,E;C$1,K;C$8839614,G;C	f,F;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11514(SB)
C	m+0(FP),J
A	40(J),L;M	L,a2;R	a4;a0:X$4,L,I;D	I,I;A(J)(I),I;A	I,68a;C	F,E;C E,8a;O ·gcasmFwdFn11453(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a2;A	E,76a;C	32(I),F;C	F,80a;H$16,E,J;D	J,J;C$1184,G;A	G,(F)(J);H$8,E,J;D	J,J;C	f,(F)(J);D	E,J;C$94489280513,L;C	L,(F)(J);H$20,E,F;A	68a,J;H$2400,J,K;C	I,E;C	F,I;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
A	l1+12(FP),F
H$8,F,J;D	J,J;C$262,L;C	80a,P;A	L,(P)(J);D	F,F;A	76a,J;A	J,(P)(F);H$1204,J,F;D	F,F;k	f,(P)(F)
C	m+0(FP),J
R	a4;a1:C	·_consts+776(SB),K;A(J)(K),I;C	F,E;C E,8a;A I,16a;O ·gcasmFwdFn7880(SB)
C	m+0(FP),K
A	40(K),G;V	G,a3;a2:
d(Z)
a3:C	K,J;a4:A	72a,E;A	E,80(J)
d(Z)

TEXT ·Fn8111(SB),$128-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a6;H$16,I,J;D	J,J;A(F)(J),J;C$4128,L;X	L,J,L;D	L,L;A(F)(L),I;M	I,a0;C	f,I;C$9022530,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a0:A	J,100a;C	L,112a;C$4120,L;X	L,J,J;D	J,J;C	f,(F)(J);C	f,K;C	f,G;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn11225(SB);A 40a,E
C	m+0(FP),E
A	40(E),F;M	F,a7;C	32(E),G;A	100a,F;C$4152,J;X	J,F,J;D	J,J;A(G)(J),I;V	I,a3;H$4,I,L;D	L,L;A(G)(L),L;AO$6,L,a2;D	I,P;A(G)(P),T;X$1,T,W;A	W,(G)(P);Q$1,T;g	a2;C	J,104a;AI$7,L,a1;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),G;A	100a,F;C	104a,J;R	a2;a1:C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a7;C	32(E),G;A	100a,F;C	104a,J;a2:A	f,(G)(J);a3:C	112a,J;A(G)(J),I;V	I,a4;C$4100,G;X	G,F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11240(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a7;M	E,a5;C	32(G),G;A	100a,F;a4:C$4100,E;X	E,F,E;D	E,E;k	f,(G)(E);a5:
d(Z)
a6:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn8199(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,76a;X$16,J,G;A	G,80(E);H$16,I,L;D	L,L;X$8,J,P;D	P,P;C	P,80a;H$28,I,T;D	T,T;D	G,W;X$8,J,J;A(F)(L),L;A	L,72a;C	f,(F)(P);A(F)(T),I;A	J,(F)(W);C$8805266,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a3;AV$1,E;l	a4;C	32(F),J;A	72a,L;C$4128,P;X	P,L,L;D	L,L;A(J)(L),I;V	I,a2;C	80a,L;C(J)(L),J;v$0,J;AL	a0;C	F,E;C$1,I;C$9435437,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11511(SB)
C	m+0(FP),F
A	40(F),J;M	J,a3;R	a4;a0:C$4026531840,G;v	G,J;C$4026531840,G;t	HS,G,J,K;C	F,E;C E,8a;S(I,K),16a;O ·gcasmFwdFn11212(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a3;C	32(G),I;M	E,a1
A	l1+12(FP),E
H$8,E,E;D	E,E;C$2,K;A	K,(I)(E);C	G,F;R	a4;a1:
A	l1+12(FP),K
D	K,F;A	E,(I)(F);H$4,E,E;D	E,E;A(I)(E),E;s$64,E,E;H$8,K,K;D	K,K;Q$0,E;C$6,E;C$262,F;t	NE,E,F,E;A	E,(I)(K);C	G,F;R	a4;a2:C	F,E;C	f,I;C$9022530,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;V	J,a4;a3:
d(Z)
a4:A	76a,E;A	E,80(F)
d(Z)

TEXT ·Fn8221(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a5;H$16,I,J;D	J,J;A(F)(J),J;X$24,J,J;D	J,J;A(F)(J),J;H$4,J,L;D	L,L;A(F)(L),I;M	I,a0;H$8,K,J;D	J,J;A	f,(F)(J);R	a3;a0:D	I,P;A(F)(P),T;V	T,a1;H$4,T,W;D	W,W;A	f,(F)(W);R	a2;a1:D	J,W;A	f,(F)(W);a2:A	T,(F)(L);H$8,J,J;D	J,J;A(F)(J),L;X$1,L,L;A	L,(F)(J);H$8,I,J;D	J,J;C(F)(J),J;H$8,K,L;D	L,L;D	K,T;H$16,I,W;D	W,W;A(F)(W),U;A	U,(F)(L);C	J,(F)(T);A	f,(F)(P);A	f,(F)(W);H$20,I,J;D	J,J;A(F)(J),L;X$1,L,P;A	P,(F)(J);Q$1,L;g	a3
A	K,l1+12(FP)
C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),F
A	l1+12(FP),K
a3:H$8,K,J;D	J,J;c(F)(J),J;M	J,a4;C	·_consts+824(SB),J;A(F)(J),I;C$8908413,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a6;a4:
d(Z)
a5:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a7;a6:
d(Z)
a7:
d(Z)

TEXT ·Fn8222(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a5;H$16,I,J;D	J,J;A(F)(J),J;X$24,J,J;D	J,J;A(F)(J),J;D	J,L;A(F)(L),I;M	I,a0;H$8,K,J;D	J,J;A	f,(F)(J);R	a3;a0:H$4,I,P;D	P,P;A(F)(P),T;V	T,a1;D	T,W;A	f,(F)(W);R	a2;a1:H$4,J,W;D	W,W;A	f,(F)(W);a2:A	T,(F)(L);H$8,J,J;D	J,J;A(F)(J),L;X$1,L,L;A	L,(F)(J);H$8,I,J;D	J,J;C(F)(J),J;H$8,K,L;D	L,L;D	K,T;H$16,I,W;D	W,W;A(F)(W),U;A	U,(F)(L);C	J,(F)(T);A	f,(F)(P);A	f,(F)(W);H$20,I,J;D	J,J;A(F)(J),L;X$1,L,P;A	P,(F)(J);Q$1,L;g	a3
A	K,l1+12(FP)
C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),K;M	K,a6;C	32(E),F
A	l1+12(FP),K
a3:H$8,K,J;D	J,J;c(F)(J),J;M	J,a4;C	·_consts+824(SB),J;A(F)(J),I;C$8908373,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a6;a4:
d(Z)
a5:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a7;a6:
d(Z)
a7:
d(Z)

TEXT ·Fn8311(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;H$28,I,J;D	J,J;A(F)(J),J;M	J,a6;H$16,I,J;D	J,J;A(F)(J),J;X$16,J,J;D	J,J;A(F)(J),J;H$20,J,L;D	L,L;c(F)(L),L;AO$0,L,a5;H$16,J,L;D	L,L;A(F)(L),L;V	L,a4;D	J,J;A(F)(J),J;V	J,a4;H$8,J,E;D	E,E;A(F)(E),E;AM$65280,E;g	a0;C	J,E;R	a3;a0:s$255,E,E;Q$10,E;g	a1;D	J,E;A(F)(E),E;H$17,E,I;D	I,I;c(F)(I),I;H$8,E,E;V	I,a3;R	a2;a1:C	J,E;a2:D	E,I;A(F)(I),I;D	I,I;A(F)(I),G;H$1,G,G;A	G,(F)(I);a3:D	E,I;C(F)(I),I;H$8,E,E;D	E,E;A(F)(E),E;H$8,K,G;D	G,G;A	E,(F)(G);D	K,E;C	I,(F)(E)
d(Z)
a4:C	·_consts+824(SB),J;A(F)(J),I;C$8695587,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a5:C	·_consts+824(SB),J;A(F)(J),I;C$9477748,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a7
d(Z)
a6:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;V	I,a8;a7:
d(Z)
a8:
d(Z)

TEXT ·Fn8421(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,100a;X$16,L,F;A	F,80(E);H$28,I,P;D	P,P;A(J)(P),P;M	P,a2;H$16,I,P;D	P,P;A(J)(P),P;X$56,P,T;D	T,T;A(J)(T),T;AV$1,T;l	a1;X$47,P,T;D	T,T;c(J)(T),T;AI$0,T,a0;X$16,P,I;D	I,I;A(J)(I),I;X$12,P,G;D	G,G;A(J)(G),G;X$8,P,F;D	F,F;A(J)(F),F;H$8,K,P;D	P,P;A	F,(J)(P);H$4,K,P;D	P,P;A	G,(J)(P);D	K,K;A	I,(J)(K);AM$65280,F;l	a3;D	I,I;A(J)(I),K;H$1,K,K;A	K,(J)(I);R	a3;a0:H$16,P,L;D	L,L;A(J)(L),L;H$4,L,L;D	L,L;A(J)(L),L;D	F,P;A	L,(J)(P);C	·_consts+832(SB),L;A(J)(L),I;C	f,K;C$9516328,G;C E,8a;A I,16a;C K,24a;S(G,F),32a;O ·gcasmFwdFn11991(SB);A 40a,E
C	m+0(FP),J
A	40(J),L;M	L,a4;C	J,E;A	100a,L;R	a3;a1:C	f,I;C$9057933,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a4;C	F,E;A	100a,L;R	a3;a2:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),K;M	K,a4;C	I,E;A	100a,L;a3:A	L,80(E)
d(Z)
a4:
d(Z)

TEXT ·Fn8451(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,72a;X$112,J,G;A	G,80(E);H$28,I,L;D	L,L;A(F)(L),I;X$96,J,L;D	L,L;X$80,J,P;A	P,(F)(L);X$64,J,L;D	L,L;C	f,(F)(L);X$72,J,L;D	L,L;C	f,(F)(L);X$80,J,L;D	L,L;C	f,(F)(L);X$88,J,L;D	L,L;C	L,80a;C	f,(F)(L);X$76,J,L;A	L,76a;X$100,J,P;D	P,P;A	L,(F)(P);C	·_consts+520(SB),L;A(F)(L),L;X$108,J,P;D	P,P;A	L,(F)(P);X$104,J,L;D	L,L;X$56,J,P;A	P,(F)(L);D	G,L;X$4,J,J;A	J,(F)(L);C$9600789,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;AV$1,E;g	a0;C	F,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn11603(SB)
C	m+0(FP),K
A	40(K),G;M	G,a1;R	a3;a0:C	32(F),J;A	72a,L;X$4,L,P;D	P,P;A(J)(P),I;X$88,L,G;C	F,E;C$6426,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn8446(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a1;A	E,68a;C	F,E;A	76a,I;C E,8a;A I,16a;O ·gcasmFwdFn11603(SB)
C	m+0(FP),K
A	40(K),G;V	G,a2;a1:
d(Z)
a2:A	68a,E;AV$1,E;l	a3;C	32(K),E
A	l1+12(FP),I
H$8,I,G;D	G,G;C$4,F;A	F,(E)(G);C	80a,G;C(E)(G),G;D	I,I;C	G,(E)(I);a3:A	72a,E;A	E,80(K)
d(Z)

TEXT ·Fn857(SB),$128-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;A	80(E),J;X$32,J,L;A	L,80(E);H$101,I,P;D	P,P;c(F)(P),P;AO$0,P,a3;H$4,I,P;D	P,P;A(F)(P),P;X$4,J,T;D	T,T;A	f,(F)(T);D	P,P;A(F)(P),P;V	P,a0;H$16,P,W;D	W,W;A(F)(W),W;C$31153,U;Q	U,W;AA	NE,U;C$7247,Y;Q	Y,W;AA	NE,W;AM	W,U;g	a0;H$104,P,P;D	P,P;A(F)(P),P;Q$4,J;l	a0;X$4,J,W;D	W,W;A	P,(F)(W);a0:A(F)(T),P;AV$1,P;g	a3;w	·_consts+40(SB),(P,T);A(F)(P),P;A(F)(T),W;M	W,a1;C$28255024,W;A	W,(F)(T);a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,108a;A	L,116a;A	P,112a;Q$76,P;AW	a2;C	f,P;a2:
C	E,m+0(FP)
C	·_consts+56(SB),G;H	P<<1,G,G;D	G,G;u(F)(G),G;H$20,W,J;D	J,J;A(F)(J),K;C$26781896,F;H	F,G,I;C E,8a;S(I,K),16a;O ·gcasmFwdFn37851(SB);A 24a,E
C	m+0(FP),G
C	32(G),F;A	108a,J;X$20,J,L;D	L,L;A	E,(F)(L);X$24,J,L;D	L,L;A	112a,P;A	P,(F)(L);X$28,J,J;D	J,J
A	l1+12(FP),L
A	L,(F)(J);A	116a,P;D	P,J
A	l2+16(FP),L
A	L,(F)(J);C	G,E
A	l0+8(FP),I
C	f,K;C$8,G;C	f,F;C$3,J;C$8619239,L;C E,8a;S(I,K),16a;S(G,F),24a;S(J,L),32a;A P,40a;O ·gcasmFwdFn11193(SB)
C	m+0(FP),G
A	40(G),F;M	F,a4;C	G,E;A	108a,J;a3:A	J,80(E)
d(Z)
a4:
d(Z)

TEXT ·Fn8722(SB),$112-20
N
C m+0(FP),E
A l0+8(FP),I
C	32(E),K;A	80(E),G;A	G,76a;X$16,G,F;A	F,88a;A	F,80(E);C	·_consts+840(SB),J;A(K)(J),J;M	J,a0;C E,8a;O ·gcasmFwdFn11440(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a5;C	32(I),J;C	·_consts+840(SB),L;A	E,(J)(L);C	f,K;C$6649,G;C	f,F;C	E,J;C	I,E;C	J,I;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),E
A	40(E),J;M	J,a5;C	32(E),K;C	·_consts+840(SB),G;A(K)(G),J
A	l0+8(FP),I
A	76a,G;A	88a,F;a0:A	J,84a;H$4,J,L;D	L,L;C	L,96a;c(K)(L),K;AI$7,K,a1;C$28,I;C E,8a;A I,16a;O ·gcasmFwdFn11413(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,a5;C	32(K),G;R	a2;a1:C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),I
A	40(I),K;M	K,a5;C	32(I),G;C	I,K;a2:A	E,92a
A	l0+8(FP),F
H$24,F,J;D	J,J;A(G)(J),J;H$24,E,L;D	L,L;A	J,(G)(L);H$16,F,J;D	J,J;C(G)(J),J;H$16,E,L;D	L,L;C	J,(G)(L);H$8,F,J;D	J,J;C(G)(J),J;H$8,E,L;D	L,L;C	J,(G)(L);D	F,F;C(G)(F),F;D	E,J;C	F,(G)(J);A	76a,F;X$8,F,F;D	F,F;C$13,J;A	J,(G)(F);A	88a,F;D	F,J;A	E,(G)(J);C	K,E;A	84a,I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn13301(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a5;M	E,a4;A	E,80a;C	32(G),K;C	96a,F;c(K)(F),K;AI$7,K,a3;C	G,E;A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn38023(SB);A	80a,E
C	m+0(FP),G
R	a4;a3:C	G,E;A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;M	G,a5;A	80a,E;C	K,G;a4:A	76a,I;A	I,80(G);Q$0,E;AA	NE,E
A E,r0+16(FP)
d(Z)
a5:C	f,E
A E,r0+16(FP)
d(Z)

TEXT ·Fn8824(SB),$112-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a3;H$56,I,P;D	P,P;c(L)(P),P;H$48,I,T;Q$9,P;g	a2
A	K,l1+12(FP)
C	·_consts+800(SB),F;A(L)(F),F;D	T,J;A(L)(J),J;H$16,J,P;D	P,P;A(L)(P),P;Q	F,P;l	a0;C	·_consts+808(SB),F;A(L)(F),F;Q	P,F;g	a1;a0:H$20,J,I;D	I,I;A(L)(I),I;A	I,92a;C E,8a;O ·gcasmFwdFn11185(SB)
C	m+0(FP),E
A	40(E),I;M	I,a5;A	92a,I;C	f,K;C	f,G;C E,8a;A I,16a;C K,24a;A G,32a;O ·gcasmFwdFn11225(SB);A 40a,E
C	m+0(FP),F
A	40(F),J;M	J,a5;A	E,100a;C	F,E;A	92a,I;C E,8a;A I,16a;O ·gcasmFwdFn11188(SB)
C	m+0(FP),K
A	40(K),G;M	G,a5;C	32(K),E
A	l1+12(FP),I
H$8,I,I;D	I,I;A	100a,K;AV$1,K;C$2,K;C$3,G;t	EQ,K,G,K;A	K,(E)(I)
d(Z)
a1:A	T,96a;C$1,I;C$8987137,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11510(SB)
C	m+0(FP),E
A	40(E),F;M	F,a5;C	32(E),L;A	96a,T;a2:C	·_consts+776(SB),P;A(L)(P),L;Q$0,L;C$1,L;C$9,P;t	NE,L,P,L;C$14,P;t	EQ,P,f,P;C$1,I;R	a4;a3:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a5;C$1,L;C	f,I;C	f,P;C	f,T;a4:C	I,K;C	f,G;C	P,F;C	T,J;C	L,I;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a5
d(Z)
a5:
d(Z)

TEXT ·Fn9000(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),F;A	80(E),J;A	J,68a;X$32,J,G;A	G,80(E);H$24,I,L;D	L,L;A(F)(L),I;V	I,a1
A	K,l1+12(FP)
A	G,76a;C$8940735,K;C$27,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),F
C	32(F),J;M	E,a0;C	F,E
A	l1+12(FP),K
A	76a,G;C	J,F;A	68a,J;R	a1;a0:H$8,E,L;D	L,L;c(J)(L),L;Q$6,L;l	a2;C	F,E
A	l1+12(FP),K
A	76a,G;C	J,F;A	68a,J;a1:X$28,J,J;D	J,J;C$8707918,L;A	L,(F)(J);D	G,J;A	K,(F)(J);C	f,I;C$8718192,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;M	J,a6;R	a8;a2:D	E,L;A(J)(L),L;H$4,L,P;D	P,P;C	P,80a;c(J)(P),T;AO$6,T,a3;D	L,T;A(J)(T),W;H$1,W,W;A	W,(J)(T);a3:A	L,72a;A	68a,P;X$16,P,T;D	T,T
A	l1+12(FP),W
A	W,(J)(T);X$12,P,T;D	T,T;H$20,L,L;A	L,(J)(T);X$16,P,G;C	F,E;C	f,I;C$8718192,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),E
A	40(E),F;M	F,a6;C	32(E),K;C	80a,G;c(K)(G),G;AI$6,G,a4;C	E,F;R	a8;a4:A	72a,I;D	I,G;A(K)(G),F;X$1,F,J;A	J,(K)(G);Q$1,F;l	a5;C	E,F;R	a8;a5:C E,8a;A I,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;V	G,a7;a6:
d(Z)
a7:C	K,F;a8:A	68a,E;A	E,80(F)
d(Z)

TEXT ·Fn9193(SB),$96-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$20,I,J;D	J,J;A(F)(J),L;H	G<<3,L,P;A	P,(F)(J);H$24,I,J;D	J,J;A(F)(J),T;D	G,W;AH$3,L,$6,U;C$64,Y;X	U,Y,Y;Q	P,L;AA	HI,L;H	T,L,L;H	W>>29,L,L;A	L,(F)(J);Q	Y,G;AZ	a1
C	E,m+0(FP)
A	I,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,80a;A	Y,84a;H$28,I,F;A	F,72a;H	I,U,F;H$28,F,I;C	Y,G;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB)
C	m+0(FP),E
A	l0+8(FP),I
A	72a,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn9191(SB);A	80a,F;y$127,F,F
A	l2+16(FP),J
Q	F,J;AW	a0;A	84a,E;R	a6;a0:A	84a,E;R	a4;a1:C	f,F;a2:X	F,G,G;V	G,a3;H	U,I,J;H$28,J,I;H	F,K,K;C E,8a;S(I,K),16a;A G,24a;O Hp1(SB);a3:
d(Z)
a4:
A	l0+8(FP),I
A	l1+12(FP),K
C	J,G;C	E,F;C	f,U
C	m+0(FP),E
R	a2;a5:C	F,E;a6:A	E,76a
A	l1+12(FP),G
H	G,E,K
C	m+0(FP),E
A	l0+8(FP),I
C E,8a;S(I,K),16a;O ·gcasmFwdFn9191(SB);A	76a,G;H$64,G,F;H$127,G,G
A	l2+16(FP),J
Q	G,J;AQ	a5;C	F,E;R	a4

TEXT ·Fn9287(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$28,I,F;D	F,F;A(G)(F),F;Q$2,F;g	a9
A	K,l1+12(FP)
H$56,I,F;D	F,F;c(G)(F),F;H$48,I,J;Q$6,F;g	a0;D	J,F;A(G)(F),F;R	a1;a0:
A	I,l0+8(FP)
A	J,84a;C	J,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11520(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;V	E,a7;C	32(G),F
A	l0+8(FP),I
A	l1+12(FP),K
C	F,G;C	E,F
C	m+0(FP),E
a1:H$72,I,J;D	J,J;c(G)(J),J;H$64,I,I;Q$6,J;g	a2;D	I,E;A(G)(E),E;R	a3;a2:A	I,76a;A	F,80a;C$2,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11520(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,ab;V	E,a6;C	32(G),G
A	l1+12(FP),K
A	80a,F;a3:H$16,E,I;D	I,I;A(G)(I),I;H$16,F,J;D	J,J;A(G)(J),J;Q	I,J;AZ	a5;V	I,a4;H$20,F,F;H$20,E,E;R	af;a4:C	f,E;R	ad;a5:C$2,E;R	ac;a6:C$2,E;A	76a,I;R	a8;a7:C$1,E;A	84a,I;a8:C$9,K;C$4,F;R	aa;a9:C$2,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,ab;C	E,G;C$1,K;C	f,E;C	f,F;C	f,I;aa:C	I,J;C	K,I;C	E,K;C	G,E;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,ab
d(Z)
ab:
d(Z)
ac:H$8,K,I;D	I,I;A	E,(G)(I)
d(Z)
ad:Q$0,E;C$2,I;C$3,F;t	NE,I,F,E;R	ac;ae:X$1,I,I;H$1,F,F;H$1,E,E;af:D	F,J;c(G)(J),J;D	E,L;c(G)(L),L;Q	J,L;g	ag;Q$1,I;g	ae;C	f,E;R	ad;ag:X	L,J,E;R	ad

TEXT ·Fn9407(SB),$16-20
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;V	K,a0;C	I,E;C	E,F;R	a3;a0:C	I,E;a1:D	I,K;k	f,(G)(K);X	E,I,E
A E,r0+16(FP)
d(Z)
a2:H$1,I,I;C	K,F;C	P,K;a3:D	I,J;c(G)(J),J;C	J,L;X$1,K,P;Q$43,L;g	a4;D	F,K;C$32,J;k	J,(G)(K);R	a7;a4:Q$2,P;AZ	a5;Q$37,L;g	a5;H$1,I,L;D	L,L;c(G)(L),L;X$48,L,T;AF$32,L,W;X$97,W,W;Q$10,T;AA	LO,T;Q$6,W;AA	LO,W;AF	W,T,T;V	T,a5;H$2,I,T;D	T,T;c(G)(T),T;C	T,W;X$48,W,U;AF$32,W,Y;X$97,Y,Y;Q$10,U;AA	LO,U;Q$6,Y;AA	LO,Y;AF	Y,U,U;M	U,a6;a5:D	F,K;k	J,(G)(K);R	a7;a6:AH$6,W,$26,J;H	J<<3,J,J;s$15,T,T;AH$6,L,$26,W;H	W<<3,W,W;H	W,L,L;AF	L<<4,T,L;H	J,L,J;D	F,L;k	J,(G)(L);X$3,K,P;H$2,I,I;a7:H$1,F,K;M	P,a2;C	K,I;R	a1

TEXT ·Fn961(SB),$96-32
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
A l4+24(FP),J
A l5+28(FP),L
C	32(E),G;A	80(E),F;A	F,64a;X$16,F,F;A	F,80(E);C	·_consts+64(SB),F;A(G)(F),K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11547(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,ep;C	32(E),K
A	l0+8(FP),G
D	G,G;A(K)(G),G;A	G,72a;H$72,G,F;D	F,F;C$4,J;A	J,(K)(F);H$64,G,F;D	F,F;H$56,G,L;D	L,L;H$48,G,P;D	P,P;H$40,G,T;D	T,T;H$32,G,G;D	G,G
A	l3+20(FP),W
D	W,W
A	l2+16(FP),U
D	U,U
A	l1+12(FP),Y
D	Y,Y;C	W,(K)(F);A	J,(K)(L);C	U,(K)(P);A	J,(K)(T);C	Y,(K)(G)
A	l4+24(FP),I
C E,8a;A I,16a;O ·gcasmFwdFn13257(SB);A 24a,E
C	m+0(FP),K
A	40(K),G;M	G,ep;C	32(K),F;A	72a,J;H$88,J,L;D	L,L;C$775,P;A	P,(F)(L);H$80,J,J;D	J,J;A	E,(F)(J);A	64a,J;X$4,J,L;D	L,L
A	l5+28(FP),P
A	P,(F)(L)
A	l4+24(FP),I
V	I,a0;A	E,68a;C	L,80a;C	f,G;R	a2;a0:A	J,80(K)
d(Z)
a1:A	68a,E;C	L,I
C	m+0(FP),K
C	80a,L;C	J,G;A	64a,J;a2:A(F)(L),P;H$4,P,T;A	T,(F)(L);D	P,P;A(F)(P),P
A	l1+12(FP),T
Q$1023,T;AL	dr;X$68,T,W;Q$452,W;AL	ba;Q$210,W;AL	ak;Q$195,W;AL	ah;Q$5,W;AL	af;Q$2,W;AW	a9;Q$71,T;g	a8;Q$1,G;AL	a4;M	G,a3;C	·_consts+208(SB),W;A(F)(W),F;R	em;a3:g	a7;C	·_consts+200(SB),W;A(F)(W),F;R	em;a4:Q$2,G;g	a5;C	·_consts+176(SB),W;A(F)(W),F;R	em;a5:Q$3,G;g	a6;C	·_consts+88(SB),W;A(F)(W),F;R	em;a6:Q$4,G;g	a7;C	·_consts+112(SB),W;A(F)(W),F;R	em;a7:C	f,F;R	em;a8:Q$4,W;Ah	dq;a9:Q$1,G;AL	ab;M	G,aa;C	·_consts+192(SB),W;A(F)(W),F;R	em;aa:g	ae;C	·_consts+184(SB),W;A(F)(W),F;R	em;ab:Q$2,G;g	ac;C	·_consts+176(SB),W;A(F)(W),F;R	em;ac:Q$3,G;g	ad;C	·_consts+168(SB),W;A(F)(W),F;R	em;ad:Q$4,G;g	ae;C	·_consts+88(SB),W;A(F)(W),F;R	em;ae:C	f,F;R	em;af:Q$190,W;AL	ag;X$256,T,W;Q$1,W;AW	ec;Q$258,T;l	ar;R	dq;ag:Q$261,T;l	ar;Q$263,T;l	ar;R	dq;ah:Q$205,W;AL	ai;Q$264,T;l	al;X$266,T,U;Q$3,U;AW	ar;Q$202,W;AS	al;R	dq;ai:Q$207,W;AL	aj;Q$274,T;l	ar;Q$275,T;g	dq;C	·_consts+120(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;aj:Q$209,W;AT	al;Q$278,T;l	ar;R	dq;ak:Q$219,W;AL	aq;Q$213,W;AL	an;Q$279,T;l	ec;Q$280,T;g	am;al:C	·_consts+152(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;am:Q$281,T;g	dq;C	·_consts+144(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;an:Q$216,W;AL	ao;Q$215,W;AT	ar;Q$284,T;g	dq;C	·_consts+136(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;ao:Q$218,W;AL	ap;C	·_consts+128(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;ap:Q$287,T;l	ar;R	dq;aq:Q$446,W;AL	ay;X$508,T,U;Q$1,U;AQ	as;ar:C	·_consts+160(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;as:Q$512,T;g	av;M	G,at;C	·_consts+160(SB),W;A(F)(W),F;R	em;at:Q$1,G;g	au;C	·_consts+224(SB),W;A(F)(W),F;R	em;au:C	f,F;R	em;av:Q$445,W;Ah	dq;M	G,aw;C	·_consts+160(SB),W;A(F)(W),F;R	em;aw:Q$1,G;g	ax;C	·_consts+232(SB),W;A(F)(W),F;R	em;ax:C	f,F;R	em;ay:Q$448,W;AL	b4;Q$515,T;g	b1;M	G,az;C	·_consts+120(SB),W;A(F)(W),F;R	em;az:Q$1,G;g	b0;C	·_consts+232(SB),W;A(F)(W),F;R	em;b0:C	f,F;R	em;b1:Q$516,T;g	dq;M	G,b2;C	·_consts+160(SB),W;A(F)(W),F;R	em;b2:Q$1,G;g	b3;C	·_consts+240(SB),W;A(F)(W),F;R	em;b3:C	f,F;R	em;b4:Q$517,T;g	b7;M	G,b5;C	·_consts+120(SB),W;A(F)(W),F;R	em;b5:Q$1,G;g	b6;C	·_consts+216(SB),W;A(F)(W),F;R	em;b6:C	f,F;R	em;b7:Q$450,W;Ah	dq;M	G,b8;C	·_consts+152(SB),W;A(F)(W),F;R	em;b8:Q$1,G;g	b9;C	·_consts+160(SB),W;A(F)(W),F;R	em;b9:C	f,F;R	em;ba:Q$474,W;AL	c7;Q$465,W;AL	bp;Q$459,W;AL	be;Q$521,T;g	bd;M	G,bb;C	·_consts+256(SB),W;A(F)(W),F;R	em;bb:Q$1,G;g	bc;C	·_consts+248(SB),W;A(F)(W),F;R	em;bc:C	f,F;R	em;bd:Q$526,T;l	bi;Q$527,T;l	ch;R	dq;be:Q$461,W;AL	bl;Q$528,T;g	bh;M	G,bf;C	·_consts+160(SB),W;A(F)(W),F;R	em;bf:Q$1,G;g	bg;C	·_consts+120(SB),W;A(F)(W),F;R	em;bg:C	f,F;R	em;bh:Q$529,T;g	dq;bi:M	G,bj;C	·_consts+272(SB),W;A(F)(W),F;R	em;bj:Q$1,G;g	bk;C	·_consts+264(SB),W;A(F)(W),F;R	em;bk:C	f,F;R	em;bl:Q$532,T;g	bo;M	G,bm;C	·_consts+152(SB),W;A(F)(W),F;R	em;bm:Q$1,G;g	bn;C	·_consts+96(SB),W;A(F)(W),F;R	em;bn:C	f,F;R	em;bo:Q$533,T;l	cl;R	dq;bp:Q$470,W;AL	bv;Q$534,T;g	bs;M	G,bq;C	·_consts+176(SB),W;A(F)(W),F;R	em;bq:Q$1,G;g	br;C	·_consts+280(SB),W;A(F)(W),F;R	em;br:C	f,F;R	em;bs:X$535,T,W;Q$2,W;AW	cl;Q$538,T;g	dq;M	G,bt;C	·_consts+288(SB),W;A(F)(W),F;R	em;bt:Q$1,G;g	bu;C	·_consts+176(SB),W;A(F)(W),F;R	em;bu:C	f,F;R	em;bv:Q$472,W;AL	c1;Q$539,T;g	by;M	G,bw;C	·_consts+312(SB),W;A(F)(W),F;R	em;bw:Q$1,G;g	bx;C	·_consts+304(SB),W;A(F)(W),F;R	em;bx:C	f,F;R	em;by:Q$540,T;g	dq;M	G,bz;C	·_consts+328(SB),W;A(F)(W),F;R	em;bz:Q$1,G;g	c0;C	·_consts+320(SB),W;A(F)(W),F;R	em;c0:C	f,F;R	em;c1:Q$541,T;g	c4;M	G,c2;C	·_consts+120(SB),W;A(F)(W),F;R	em;c2:Q$1,G;g	c3;C	·_consts+328(SB),W;A(F)(W),F;R	em;c3:C	f,F;R	em;c4:Q$542,T;g	dq;M	G,c5;C	·_consts+104(SB),W;A(F)(W),F;R	em;c5:Q$1,G;g	c6;C	·_consts+176(SB),W;A(F)(W),F;R	em;c6:C	f,F;R	em;c7:Q$481,W;AL	cu;Q$477,W;AL	cg;Q$543,T;g	ca;M	G,c8;C	·_consts+104(SB),W;A(F)(W),F;R	em;c8:Q$1,G;g	c9;C	·_consts+336(SB),W;A(F)(W),F;R	em;c9:C	f,F;R	em;ca:Q$544,T;g	cd;M	G,cb;C	·_consts+328(SB),W;A(F)(W),F;R	em;cb:Q$1,G;g	cc;C	·_consts+336(SB),W;A(F)(W),F;R	em;cc:C	f,F;R	em;cd:Q$545,T;g	dq;M	G,ce;C	·_consts+344(SB),W;A(F)(W),F;R	em;ce:Q$1,G;g	cf;C	·_consts+184(SB),W;A(F)(W),F;R	em;cf:C	f,F;R	em;cg:Q$479,W;AL	co;Q$546,T;g	ck;ch:M	G,ci;C	·_consts+120(SB),W;A(F)(W),F;R	em;ci:Q$1,G;g	cj;C	·_consts+240(SB),W;A(F)(W),F;R	em;cj:C	f,F;R	em;ck:Q$547,T;g	dq;cl:M	G,cm;C	·_consts+280(SB),W;A(F)(W),F;R	em;cm:Q$1,G;g	cn;C	·_consts+176(SB),W;A(F)(W),F;R	em;cn:C	f,F;R	em;co:Q$548,T;g	cr;M	G,cp;C	·_consts+280(SB),W;A(F)(W),F;R	em;cp:Q$1,G;g	cq;C	·_consts+160(SB),W;A(F)(W),F;R	em;cq:C	f,F;R	em;cr:Q$549,T;g	dq;M	G,cs;C	·_consts+104(SB),W;A(F)(W),F;R	em;cs:Q$1,G;g	ct;C	·_consts+160(SB),W;A(F)(W),F;R	em;ct:C	f,F;R	em;cu:Q$704,W;AL	da;Q$702,W;AL	d2;X$768,T,W;Q$1,W;AQ	cy;M	G,cv;C	·_consts+160(SB),W;A(F)(W),F;R	em;cv:Q$1,G;g	cw;C	·_consts+328(SB),W;A(F)(W),F;R	em;cw:Q$2,G;g	cx;C	·_consts+240(SB),W;A(F)(W),F;R	em;cx:C	f,F;R	em;cy:Q$770,T;g	dq;M	G,cz;C	·_consts+120(SB),W;A(F)(W),F;R	em;cz:Q$1,G;g	d0;C	·_consts+328(SB),W;A(F)(W),F;R	em;d0:Q$2,G;g	d1;C	·_consts+240(SB),W;A(F)(W),F;R	em;d1:C	f,F;R	em;d2:Q$771,T;g	d6;M	G,d3;C	·_consts+280(SB),W;A(F)(W),F;R	em;d3:Q$1,G;g	d4;C	·_consts+360(SB),W;A(F)(W),F;R	em;d4:Q$2,G;g	d5;C	·_consts+352(SB),W;A(F)(W),F;R	em;d5:C	f,F;R	em;d6:Q$772,T;g	dq;M	G,d7;C	·_consts+384(SB),W;A(F)(W),F;R	em;d7:Q$1,G;g	d8;C	·_consts+376(SB),W;A(F)(W),F;R	em;d8:Q$2,G;g	d9;C	·_consts+368(SB),W;A(F)(W),F;R	em;d9:C	f,F;R	em;da:Q$706,W;AL	di;Q$773,T;g	de;M	G,db;C	·_consts+120(SB),W;A(F)(W),F;R	em;db:Q$1,G;g	dc;C	·_consts+152(SB),W;A(F)(W),F;R	em;dc:Q$2,G;g	dd;C	·_consts+176(SB),W;A(F)(W),F;R	em;dd:C	f,F;R	em;de:Q$774,T;g	dq;M	G,df;C	·_consts+112(SB),W;A(F)(W),F;R	em;df:Q$1,G;g	dg;C	·_consts+296(SB),W;A(F)(W),F;R	em;dg:Q$2,G;g	dh;C	·_consts+88(SB),W;A(F)(W),F;R	em;dh:C	f,F;R	em;di:Q$775,T;g	dm;M	G,dj;C	·_consts+104(SB),W;A(F)(W),F;R	em;dj:Q$1,G;g	dk;C	·_consts+272(SB),W;A(F)(W),F;R	em;dk:Q$2,G;g	dl;C	·_consts+80(SB),W;A(F)(W),F;R	em;dl:C	f,F;R	em;dm:Q$776,T;g	dq;M	G,dn;C	·_consts+216(SB),W;A(F)(W),F;R	em;dn:Q$1,G;g	do;C	·_consts+88(SB),W;A(F)(W),F;R	em;do:Q$2,G;g	dp;C	·_consts+112(SB),W;A(F)(W),F;R	em;dp:C	f,F;R	em;dq:C	f,F;R	em;dr:X$1024,T,W;Q$1,W;AL	e1;Q$1024,T;g	dw;Q$1,G;AL	dt;M	G,ds;C	·_consts+400(SB),W;A(F)(W),F;R	em;ds:g	dv;C	·_consts+280(SB),W;A(F)(W),F;R	em;dt:Q$2,G;g	du;C	·_consts+392(SB),W;A(F)(W),F;R	em;du:Q$3,G;g	dv;C	·_consts+176(SB),W;A(F)(W),F;R	em;dv:C	f,F;R	em;dw:Q$1025,T;g	eb;Q$1,G;AL	dy;M	G,dx;C	·_consts+160(SB),W;A(F)(W),F;R	em;dx:g	e0;C	·_consts+272(SB),W;A(F)(W),F;R	em;dy:Q$2,G;g	dz;C	·_consts+264(SB),W;A(F)(W),F;R	em;dz:Q$3,G;g	e0;C	·_consts+176(SB),W;A(F)(W),F;R	em;e0:C	f,F;R	em;e1:Q$1026,T;g	e6;Q$1,G;AL	e3;M	G,e2;C	·_consts+104(SB),W;A(F)(W),F;R	em;e2:g	e5;C	·_consts+160(SB),W;A(F)(W),F;R	em;e3:Q$2,G;g	e4;C	·_consts+80(SB),W;A(F)(W),F;R	em;e4:Q$3,G;g	e5;C	·_consts+88(SB),W;A(F)(W),F;R	em;e5:C	f,F;R	em;e6:Q$1027,T;g	eb;Q$1,G;AL	e8;M	G,e7;C	·_consts+104(SB),W;A(F)(W),F;R	em;e7:g	ea;C	·_consts+96(SB),W;A(F)(W),F;R	em;e8:Q$2,G;g	e9;C	·_consts+80(SB),W;A(F)(W),F;R	em;e9:Q$3,G;g	ea;C	·_consts+72(SB),W;A(F)(W),F;R	em;ea:C	f,F;R	em;eb:X$2048,T,W;Q$1,W;AQ	ed;ec:C	·_consts+104(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;ed:Q$2050,T;g	ee;C	·_consts+112(SB),W;A(F)(W),W;Q$0,G;t	EQ,W,f,F;R	em;ee:Q$1536,T;l	ef;C	f,F;R	em;ef:Q$2,G;AL	ei;M	G,eg;C	·_consts+112(SB),W;A(F)(W),F;R	em;eg:Q$1,G;g	eh;C	·_consts+104(SB),W;A(F)(W),F;R	em;eh:Q$2,G;g	el;C	·_consts+96(SB),W;A(F)(W),F;R	em;ei:Q$3,G;g	ej;C	·_consts+88(SB),W;A(F)(W),F;R	em;ej:Q$4,G;g	ek;C	·_consts+80(SB),W;A(F)(W),F;R	em;ek:Q$5,G;g	el;C	·_consts+72(SB),W;A(F)(W),F;R	em;el:C	f,F;em:A	G,76a;V	F,en;C	E,I;C	P,G;C	K,E;C	F,K;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn13285(SB);A 32a,E
C	m+0(FP),E
A	40(E),F;M	F,ep;C	32(E),F;R	eo;en:C	E,I;C	K,E;C	P,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn13301(SB);A 24a,E
C	m+0(FP),E
A	40(E),G;M	G,ep;C	32(E),F;eo:A	76a,J;H$1,J,J
A	l4+24(FP),L
Q	J,L;g	a1;C	E,K;A	64a,J;R	a0;ep:
d(Z)

TEXT ·Fn9616(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),J;A	80(E),L;A	L,80a;X$32,L,P;A	P,80(E);H$28,I,P;D	P,P;A(J)(P),P;Q$1,P;g	a5;H$56,I,P;D	P,P;c(J)(P),P;H$48,I,T;Q$4,P;g	a0;D	T,P;C(J)(P),P;X$8,L,T;D	T,T;C	P,(J)(T);R	a2;a0:Q$1,P;g	a1;X$8,L,P;D	P,P;C	f,(J)(P);C$1,G;R	a3;a1:
A	I,l0+8(FP)
A	K,l1+12(FP)
A	T,84a;X$8,L,K;C	T,I;C$1,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11526(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a8;V	E,a4;C	32(F),J;A	80a,L;X$8,L,T;D	T,T;C(J)(T),P;C	F,E
A	l0+8(FP),I
A	l1+12(FP),K
a2:X$24,L,T;D	T,T;C	P,(J)(T);C$4,G;a3:X$16,L,P;D	P,P;A	G,(J)(P);X$24,L,F;C$4,G;C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn9675(SB)
C	m+0(FP),J
A	40(J),L;M	L,a8;R	a7;a4:C	F,E;C$1,I;C$9,K;A	84a,G;R	a6;a5:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a8;C	f,I;C$1,K;C	f,G;a6:C	I,F;C	G,J;C	K,I;C	F,K;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),P;M	P,a8;C	L,J;a7:A	80a,E;A	E,80(J)
d(Z)
a8:
d(Z)

TEXT ·Fn9653(SB),$80-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),G;H$28,I,F;D	F,F;A(G)(F),F;M	F,a0;H$16,I,F;D	F,F;A(G)(F),J;H$16,J,L;D	L,L;A(G)(L),L;H$24,L,L;D	L,L;A(G)(L),L;V	L,a2
A	I,l0+8(FP)
A	K,l1+12(FP)
C	F,64a;A	J,60a;A	L,52a;H$32,J,G;R	a5;a0:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),I
A	40(I),I;M	I,a1
d(Z)
a1:
d(Z)
a2:H$40,J,E;D	E,E;C$6,L;A	L,(G)(E);C	·_consts+488(SB),E;A(G)(E),E;H$32,J,J;D	J,J;A	E,(G)(J);A(G)(F),J;H$112,J,P;D	P,P;A	E,(G)(P);H$120,J,E;D	E,E;A	L,(G)(E);A(G)(F),E;H$24,I,F;D	F,F;A(G)(F),F;H$20,I,I;D	I,I;A(G)(I),I;H$4,K,J;D	J,J;A	I,(G)(J);H$8,K,I;D	I,I;A	F,(G)(I);D	K,I;A	E,(G)(I);AM$65280,F;l	a3;D	E,E;A(G)(E),I;H$1,I,I;A	I,(G)(E);a3:
d(Z)
a4:C	I,J;C	F,G;a5:A	G,56a;C	J,I;C	G,K;C E,8a;S(I,K),16a;O ·Fn13599(SB)
C	m+0(FP),E
A	40(E),G;M	G,a1;C	32(E),G;A	56a,F;H$8,F,J;D	J,J;C$1,L;A	L,(G)(J);H$16,F,F;A	60a,I;A	52a,J;H	J<<4,I,L;H$32,L,L;Q	F,L;g	a4;C	64a,F;A(G)(F),J
A	l0+8(FP),I
A	l1+12(FP),K
R	a2

TEXT ·Fn9659(SB),$96-16
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
C	32(E),L;H$28,I,P;D	P,P;A(L)(P),P;Q$1,P;g	a3
A	I,l0+8(FP)
A	K,l1+12(FP)
H$56,I,P;D	P,P;c(L)(P),P;H$48,I,T;Q$6,P;g	a0;D	T,P;A(L)(P),P;R	a1;a0:A	T,76a;C	T,I;C$1,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn11520(SB);A 24a,E
C	m+0(FP),G
A	40(G),F;M	F,a6;V	E,a2;C	32(G),L
A	l0+8(FP),I
C	E,P;C	G,E;a1:H$16,I,T;D	T,T;C	T,80a;A(L)(T),K;H$16,K,T;D	T,T;A(L)(T),I;C$8827907,G;C$4,F;C	P,J;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11636(SB)
C	m+0(FP),L
A	40(L),P;M	P,a6;C	32(L),E;C	80a,I;A(E)(I),I
A	l0+8(FP),K
H$20,K,G;D	G,G;A(E)(G),G;H$24,K,K;D	K,K;A(E)(K),K
A	l1+12(FP),F
H$8,F,J;D	J,J;A	K,(E)(J);H$4,F,J;D	J,J;A	G,(E)(J);D	F,G;A	I,(E)(G);AM$65280,K;l	a5;D	I,I;A(E)(I),K;H$1,K,K;A	K,(E)(I);R	a5;a2:C	G,E;C$9,I;C$1,K;C$4,G;A	76a,F;R	a4;a3:C$1,I;C	I,K;C E,8a;S(I,K),16a;O ·Fn11502(SB)
C	m+0(FP),E
A	40(E),G;M	G,a6;C$1,I;C	f,K;C	f,G;C	f,F;a4:C	F,J;C	G,F;C	f,G;C E,8a;S(I,K),16a;S(G,F),24a;A J,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),L
A	40(L),L;M	L,a6;a5:
d(Z)
a6:
d(Z)

TEXT ·Fn9680(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
C	32(E),F;H$8,K,J;D	J,J;c(F)(J),J;Q$1,J;g	a0;C	f,K;C	f,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn9794(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;C	32(F),J;R	a1;a0:D	K,J;A(F)(J),J;H$20,J,K;H$16,J,L;D	L,L;A(F)(L),F;H	F,J,F;H$20,F,G;C E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn9794(SB);A 32a,E
C	m+0(FP),F
A	40(F),J;M	J,a7;C	32(F),J;a1:Q$1,E;AL	a2;V	E,a9;g	a3;C	·_consts+848(SB),L;A(J)(L),I;C	F,E;C$9057110,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a7;R	a8;a2:Q$14,E;l	a6;Q$15,E;l	a5;a3:C	·_consts+856(SB),L;A(J)(L),L;V	L,a4;C	F,E;C E,8a;O ·gcasmFwdFn11491(SB)
C	m+0(FP),I
A	40(I),I;M	I,a7;R	a8;a4:C	·_consts+864(SB),L;A(J)(L),I;C	F,E;C$8455381,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a7;R	a8;a5:C	·_consts+848(SB),L;A(J)(L),I;C	F,E;C$8468522,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;M	F,a7;R	a8;a6:C	·_consts+848(SB),L;A(J)(L),I;C	F,E;C$8701571,K;C	f,G;C E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),F
A	40(F),F;V	F,a8;a7:C	f,E
A E,r0+24(FP)
d(Z)
a8:C$-1,E;a9:
A E,r0+24(FP)
d(Z)

TEXT ·Fn9783(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;Q	K,G;AW	a6
A	K,l1+12(FP)
D	K,L;c(J)(L),L;X$33,L,P;Q$24,P;AL	a2;Q$3,P;AL	a0;Q$33,L;l	a4;Q$36,L;l	a4;R	a5;a0:Q$37,L;l	a1;X$38,L,G;Q$8,G;AW	a4;Q$15,P;AS	a4;R	a5;a1:C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn9773(SB);A 32a,E
C	m+0(FP),J
A	40(J),J;M	J,a7
A E,r0+24(FP)
d(Z)
a2:Q$57,P;AL	a3;Q$59,L;l	a4;Q$61,L;l	a4;Q$32,P;AS	a4;R	a5;a3:Q$95,L;l	a4;X$97,L,G;Q$25,G;AW	a4;Q$126,L;g	a5;a4:H$1,K,E
A E,r0+24(FP)
d(Z)
a5:D	I,G;A(J)(G),I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),F;M	F,a7;C	32(G),I
A	l0+8(FP),K
H$4,K,G;D	G,G;C$1,F;A	F,(I)(G);H$8,K,K;D	K,K
A	l1+12(FP),G
A	G,(I)(K);C	f,E
A E,r0+24(FP)
d(Z)
a6:
A	G,l2+16(FP)
D	I,G;A(J)(G),I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),F;V	F,a8;a7:C	f,E
A E,r0+24(FP)
d(Z)
a8:C	32(G),I
A	l0+8(FP),K
H$4,K,G;D	G,G;C$1,F;A	F,(I)(G);H$8,K,K;D	K,K
A	l2+16(FP),G
A	G,(I)(K);C	f,E
A E,r0+24(FP)
d(Z)

TEXT ·Fn9785(SB),$80-28
N
C m+0(FP),E
A l0+8(FP),I
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),F
C	32(E),J;Q	K,G;AW	a6
A	K,l1+12(FP)
D	K,L;c(J)(L),L;X$33,L,P;Q$26,P;AL	a2;Q$3,P;AL	a0;Q$33,L;l	a4;Q$36,L;l	a4;R	a5;a0:Q$37,L;l	a1;X$38,L,G;Q$8,G;AW	a4;Q$15,P;AS	a4;R	a5;a1:C E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn9773(SB);A 32a,E
C	m+0(FP),J
A	40(J),J;M	J,a7
A E,r0+24(FP)
d(Z)
a2:Q$57,P;AL	a3;Q$61,L;l	a4;Q$31,P;AS	a4;R	a5;a3:Q$95,L;l	a4;X$97,L,G;Q$25,G;AW	a4;Q$126,L;g	a5;a4:H$1,K,E
A E,r0+24(FP)
d(Z)
a5:D	I,G;A(J)(G),I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),F;M	F,a7;C	32(G),I
A	l0+8(FP),K
H$4,K,G;D	G,G;C$1,F;A	F,(I)(G);H$8,K,K;D	K,K
A	l1+12(FP),G
A	G,(I)(K);C	f,E
A E,r0+24(FP)
d(Z)
a6:
A	G,l2+16(FP)
D	I,G;A(J)(G),I;C	F,K;C E,8a;S(I,K),16a;O ·gcasmFwdFn9780(SB)
C	m+0(FP),G
A	40(G),F;V	F,a8;a7:C	f,E
A E,r0+24(FP)
d(Z)
a8:C	32(G),I
A	l0+8(FP),K
H$4,K,G;D	G,G;C$1,F;A	F,(I)(G);H$8,K,K;D	K,K
A	l2+16(FP),G
A	G,(I)(K);C	f,E
A E,r0+24(FP)
d(Z)

DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
TEXT ·Fn13003_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn13003(SB),E
C E,ret+0(FP)
d
TEXT ·Fn15919_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn15919(SB),E
C E,ret+0(FP)
d
TEXT ·Fn37642_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn37642(SB),E
C E,ret+0(FP)
d
TEXT ·Fn37689_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn37689(SB),E
C E,ret+0(FP)
d
