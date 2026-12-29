//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp144 ·gcasmH144
#define Hp172 ·gcasmH172
#define Hp186 ·gcasmH186
#define Hp2 ·gcasmH2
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
#define I ADD
#define J R2
#define K R4
#define L R5
#define M CALL
#define N R6
#define O CBNZW
#define P CMPW
#define Q RET
#define R R30
#define S JMP
#define T R11
#define U STPW
#define V CBZW
#define W R7
#define X R12
#define Y MOVBU
#define Z R10
#define c ZR
#define d SUB
#define f R8
#define g R13
#define j MOVB
#define k R9
#define l BNE
#define n R14
#define q R15
#define r UBFX
#define s AND
#define t LDP
#define u CMP
#define v ORR
#define w MOVHU
#define y BEQ
#define z R27
#define AA R26
#define AB CSEL
#define AC R16
#define AD EOR
#define AE CSET
#define AF FMOVD
#define AG HINT
#define AH BHS
#define AI MADDW
#define AJ R17
#define AK MULW
#define AL BGE
#define AM TBZ
#define AN R19
#define AO LSL
#define AP UBFIZ
#define AQ MOVH
#define AR TSTW
#define AS TBNZ
#define AT R20
#define AU BHI
#define AV WORD
#define AW SBFX
#define AY CMNW
#define AZ R21
#define Aa RORW
#define Ac LSR
#define Ad R23
#define Af BLO
#define Ag BLS
#define Ah BGT
#define Aj BLE
#define Ak R22
#define Al R24
#define Am FCMPD
#define An SDIVW
#define Aq MUL
#define Ar BLT
#define As FDIVD
#define At FSUBD
#define Au SCVTFWD
TEXT ·Fn10005(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
C	32(F),F;I$8,H,f;D	f,f;A	K,(F)(f);I$4,H,K;D	K,K;A	G,(F)(K);D	H,G;A	J,(F)(G);V	L,a0;I$12,L,J;D	J,J;A(F)(J),G;I$1,G,G;A	G,(F)(J);S	a1;a0:C	c,L;a1:I$20,H,J;D	J,J;A	W,(F)(J);I$16,H,J;D	J,J;A	N,(F)(J);I$12,H,H;D	H,H;A	L,(F)(H)
Q(R)

TEXT ·Fn10060(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),H;C	·_consts+664(SB),G;Y(H)(G),G;AS$2,G,a0;C$2,F;S	a2;a0:
C	F,m+0(FP)
A	J,l1+12(FP)
C F,8a;M ·gcasmFwdFn10048(SB)
C	m+0(FP),H
A	40(H),J;O	J,a3;C	32(H),F;C	·_consts+672(SB),H;Y(F)(H),H;P$1,H;y	a1
A	l1+12(FP),J
C	F,H;C$2,F;S	a2;a1:C	·_consts+680(SB),J;C$1,G;C	G,(F)(J)
A	l1+12(FP),J
C	F,H;C$3,F;a2:I$8,J,J;D	J,J;A	F,(H)(J)
Q(R)
a3:
Q(R)

TEXT ·Fn10088(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+688(SB),K;A(G)(K),G;V	G,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C$27827472,J;S	a2;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),H
C	K,J;a2:A	J,68a;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F;V	F,a3
C	m+0(FP),F
C	32(F),G;A	68a,K;I$16,K,K;D	K,L;A(G)(L),G;O	G,a1;S	a0;a3:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn10200(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a3;a0:
C	F,m+0(FP)
C	32(F),L;d$32,K,K;A	K,80(F);D	H,K;C	K,64a;A(L)(K),H;C$9783798,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn9881(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	64a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn9882(SB)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:S	a3

TEXT ·Fn10409(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$40,H,J;D	J,J;C$80,G;C	G,(F)(J);I$32,H,J;D	J,J;C$2,G;C	G,(F)(J);I$24,H,J;D	J,J;j	c,(F)(J);I$20,H,J;D	J,J;A	c,(F)(J);I$16,H,J;D	J,J;j	c,(F)(J);I$8,H,J;D	J,J;C	c,(F)(J);D	H,H;j	c,(F)(H)
Q(R)

TEXT ·Fn10445(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;V	G,a1;D	G,G;A(J)(G),G;O	G,a0;I$24,H,H;D	H,H;A(J)(H),F
C F,r0+16(FP)
Q(R)
a0:
C	F,m+0(FP)
I$8,G,K;D	K,K;A(J)(K),K;A	K,44a;I$16,G,G;D	G,G;C	G,48a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	48a,G;A	c,(J)(G);A	44a,F
C F,r0+16(FP)
Q(R)
a1:I$24,H,H;D	H,H;A(J)(H),F
C F,r0+16(FP)
Q(R)

TEXT ·Fn10446(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;V	G,a1;D	G,G;A(J)(G),G;O	G,a0;I$28,H,H;D	H,H;A(J)(H),F
C F,r0+16(FP)
Q(R)
a0:
C	F,m+0(FP)
I$12,G,K;D	K,K;A(J)(K),K;A	K,44a;I$16,G,G;D	G,G;C	G,48a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	48a,G;A	c,(J)(G);A	44a,F
C F,r0+16(FP)
Q(R)
a1:I$28,H,H;D	H,H;A(J)(H),F
C F,r0+16(FP)
Q(R)

TEXT ·Fn10451(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$20,H,G;D	G,G;A(J)(G),H;V	H,a2
C	F,m+0(FP)
C	G,80a;D	H,K;A(J)(K),J;V	J,a0;A	H,68a;C	K,72a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37412(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	72a,G;A	c,(J)(G);A	68a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),F;C	80a,H;A	c,(F)(H);S	a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn10553(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;C$23656528,G;S	a2;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),H
a2:A	G,76a;I$4,G,K;D	K,K;A(J)(K),K;D	K,L;Y(J)(L),L;V	L,a3;I$1,K,K;C	H,N;S	a7;a3:C	c,J;a4:A	H,72a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,56a
C	m+0(FP),F
C	32(F),J;A	72a,G;D	G,G;Y(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	56a,J;P	J,F;y	a5
C	m+0(FP),F
C	32(F),J;A	76a,G;I$28,G,G;D	G,K;A(J)(K),K;O	K,a1;S	a0;a5:A	76a,F
A F,r0+16(FP)
Q(R)
a6:I$1,K,K;C	W,H;a7:D	H,W;Y(J)(W),W;V	W,aa;P	W,L;y	a8;A	H,84a;A	W,64a;A	K,68a;A	L,80a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,60a
C	m+0(FP),F
A	64a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	60a,J;P	J,F;l	a9
C	m+0(FP),F
C	32(F),J;A	84a,H;A	76a,G;A	68a,K
A	l0+8(FP),N
a8:D	K,L;Y(J)(L),L;I$1,H,W;O	L,a6;C	c,J;C	W,H;S	a4;a9:
C	m+0(FP),F
A	80a,J;A	84a,H;S	a4;aa:C	L,J;S	a4

TEXT ·Fn10579(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+696(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a5;I	G<<4,K,G;t(G),(G,AA);C	Ty0(SB),K;u	K,G;l	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(AA),H;M(H)
C	m+0(FP),H
A	40(H),J;O	J,a0;C	32(H),G
A	l0+8(FP),K
I$556,K,L;D	L,L;A	F,(G)(L);D	F,L;A(G)(L),G;t	56(H),(L,N);u	N,G;AH	a3;I	G<<4,L,G;t(G),(F,AA);C	Ty1(SB),G;u	G,F;l	a2;C(AA),J;C	H,F;C	K,H;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F
A	l0+8(FP),H
I$524,H,J;I$544,H,G;D	G,G
A	l1+12(FP),K
j	K,(F)(G);I$540,H,G;D	G,G;C$8149,L;A	L,(F)(G);I$536,H,G;D	G,G;C$16,L;A	L,(F)(G);I$532,H,G;D	G,G;A	c,(F)(G);D	J,J;C	c,(F)(J);I$552,H,H;D	H,H;j	K,(F)(H)
Q(R)
a2:C	G,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn10580(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),H;V	H,a1;C	·_consts+704(SB),G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),G;C$1,J;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a2
Q(R)
a1:C	F,G;a2:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn10596(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$24,H,K;D	K,K;I$860,H,N;D	N,N;A(L)(N),N;I$20,N,N;D	N,N;A(L)(N),N;t	56(F),(W,f);C(L)(K),K;u	f,N;AH	a3;I	N<<4,W,L;t(L),(L,AA);C	Ty4(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;D	J,N;u	K,N;AE	NE,G;M(L)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+16(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn10628(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$864,H,L;D	L,L;A(N)(L),L;I$208,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;C$1,J;C	c,G;C	c,K;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+16(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn10629(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$864,H,L;D	L,L;A(N)(L),L;I$208,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;C	c,J;C	c,G;C	c,K;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+16(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn10649(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+712(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a6;I	G<<4,K,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a5
C	F,m+0(FP)
C(AA),G;C	H,J;C$27829656,H;M(G)
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;C	32(G),K;D	F,L;A(K)(L),H;V	H,a2;I$864,H,L;D	L,L;A(K)(L),L;I$244,L,L;D	L,L;A(K)(L),K;t	56(G),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty6(SB),L;u	L,K;l	a3;A	F,36a;C(AA),K;C	G,F;C	c,J;M(K)
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	36a,F;a2:
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);AG$0

TEXT ·Fn10693(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),H;I$36,H,G;D	G,G;A(K)(G),G;V	G,a1;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2;C	c,F
A F,r0+16(FP)
Q(R)
a1:C	F,J;a2:A	80(J),H;I$32,H,H;A	H,80(J);C$1,F
A F,r0+16(FP)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn10751(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C$9432357,H;S	a2;a0:C	32(F),J;D	H,H;A(J)(H),H;O	H,a1;C$9432357,H;S	a2;a1:I$88,H,H;D	H,H;A(J)(H),H;I$513,H,G;D	G,G;Y(J)(G),J;I$513,H,H;P$0,J;C$9432357,J;AB	NE,H,J,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn10781(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a6;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$24,H,G;D	G,G;A(K)(G),H;O	H,a1;C$1,H;S	a2;a1:I$16,H,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a5;I	G<<4,K,G;t(G),(G,AA);C	Ty8(SB),K;u	K,G;l	a4
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;O	K,a3;C	F,H;C	G,F;a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AG$0;S	a6

TEXT ·Fn10818(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),L;d$32,K,K;A	K,80(F);D	H,K;A(L)(K),K;I$80,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty7(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	F,H
A	l2+16(FP),G
C	J,F
A	l1+12(FP),J
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a2;a1:C	c,F
A F,r0+32(FP)
Q(R)
a2:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+32(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn10891(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+720(SB),J;A(H)(J),J;V	J,a0;D	J,G;Y(H)(G),G;O	G,a2;a0:C	·_consts+728(SB),J;A(H)(J),J;V	J,a1;D	J,G;Y(H)(G),H;O	H,a2;a1:C$9370927,J;a2:C	J,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn10892(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+736(SB),J;A(H)(J),J;V	J,a0;D	J,G;Y(H)(G),G;O	G,a2;a0:C	·_consts+728(SB),J;A(H)(J),J;V	J,a1;D	J,G;Y(H)(G),H;O	H,a2;a1:C$9370927,J;a2:C	J,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn10893(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+744(SB),J;A(H)(J),J;V	J,a0;D	J,G;Y(H)(G),G;O	G,a2;a0:C	·_consts+728(SB),J;A(H)(J),J;V	J,a1;D	J,G;Y(H)(G),H;O	H,a2;a1:C$9370927,J;a2:C	J,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn10901(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),K;d$144,K,J;A	J,80(F);I$8,H,L;D	L,L;A(G)(L),G;V	G,a0;C	c,H;S	a2;a0:
C	F,m+0(FP)
A	K,68a;C F,8a;U(H,J),16a;M ·gcasmFwdFn11219(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a3;V	F,a1;C	G,F;A	68a,K;C	c,H;S	a2;a1:C	32(G),H;A	68a,J;d$96,J,K;D	K,K;A(H)(K),H;C	G,F;C	J,K;a2:A	K,80(F);C	H,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn10908(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;d$16,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C	32(F),G;A	48a,K;d$12,K,K;D	K,K;C$9432964,L;A	L,(G)(K);A	52a,J;D	J,K;C$8743583,L;A	L,(G)(K);C$2,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11006(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:A	48a,F;A	F,80(J)
Q(R)

TEXT ·Fn10972(SB),$112-12
E
C m+0(FP),F
C$23672256,H;C$22,J;C$8496,G;C	c,K;C$112,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn10974(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;O	W,a2;A	F,100a;C	F,H;C	N,F;C F,8a;A H,16a;M ·gcasmFwdFn10975(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;O	F,a0;C	c,F;S	a4;a0:A	100a,F;O	F,a1;C$-1,F;S	a4;a1:C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn10958(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:C	c,F
A F,r0+8(FP)
Q(R)
a3:C$-1,F;a4:
A F,r0+8(FP)
Q(R)

TEXT ·Fn10994(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,H;D	H,H;A(G)(H),H;O	H,a2;C	·_consts+8(SB),F;A(G)(F),F;V	F,a0;C	·_consts+152(SB),F;A(G)(F),F;S	a1;a0:C	c,F;a1:I$8,J,H;D	H,H;C$4,K;A	K,(G)(H);D	J,H;C	F,(G)(H)
Q(R)
a2:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3
Q(R)
a3:
Q(R)

TEXT ·Fn10995(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,H;D	H,H;A(G)(H),H;O	H,a1;C	·_consts+8(SB),F;A(G)(F),F;V	F,a0;I$24,F,F;D	F,F;D(G)(F),F;I$8,J,H;D	H,H;C$4,K;A	K,(G)(H);D	J,H;C	F,(G)(H)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a2
Q(R)
a2:
Q(R)

TEXT ·Fn10996(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,H;D	H,H;A(G)(H),H;V	H,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
Q(R)
a0:
A	J,l1+12(FP)
C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a1;C	32(H),K
A	l1+12(FP),G
I$8,G,L;D	L,L;C$775,N;A	N,(K)(L);D	G,L;A	F,(K)(L);C	·_consts+8(SB),L;A(K)(L),K;V	K,a2;C	H,F;C$1,H;C$8498,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13758(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn11105(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;AS$31,J,a1;I$16,H,N;D	N,N;Y(L)(N),N;AM$0,N,a1;D	H,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),L;V	L,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:P$0,F;CSETM	NE,F
A F,r0+24(FP)
Q(R)
a1:I$8,H,H;D	H,H;C$3,J;A	J,(L)(H);C$-1,F
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AG$0

TEXT ·Fn11125(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$4,H,G;D	G,G;A(F)(G),K;P	K,J;y	a0;D	J,L;A	c,(F)(L);I$4,J,L;D	L,L;A	K,(F)(L);I$8,J,L;D	L,L;P$0,K;AB	NE,K,H,K;D	K,K;A	J,(F)(K);A	H,(F)(L);A	J,(F)(G);a0:
Q(R)

TEXT ·Fn11166(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;D	L,L;A(K)(L),N;V	N,a2
C	F,m+0(FP)
C	·_consts+752(SB),W;Y(K)(W),K;P$1,K;l	a0;C	L,64a;C	c,H;C	c,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn8856(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	64a,G;A(J)(G),N;a0:C	N,H;C F,8a;A H,16a;M ·gcasmFwdFn37926(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn11189(SB),$112-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A	80(F),W;d$16,W,f;C	32(F),k;A	f,80(F);AM$3,G,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	K,l3+20(FP)
A	W,100a;d$4,W,K;D	K,K;A	N,(k)(K);C	c,H;C	L,J;C	N,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13851(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1
A	l0+8(FP),H
A	l1+12(FP),J
C	c,G;C$1,L
A	l3+20(FP),N
C	F,W;C	K,F;C$2,K;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn11190(SB)
C	m+0(FP),f
A	40(f),k;O	k,a1;C	f,F;A	100a,W;a0:A	W,80(F)
Q(R)
a1:
Q(R)

TEXT ·Fn11218(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	K,68a;d$16,K,L;A	L,80(F);d$1,K,J;C$1,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(K),H;A	68a,J;d$1,J,G;D	G,G;Y(H)(G),H;A	J,80(K);P$0,F;C$-1,J;AB	LE,J,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn11243(SB),$80-12
E
C m+0(FP),F
j(F),z;C$1,H;C$32,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;A	F,68a;C	G,F;C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0;C	32(H),G;A	68a,K;I$16,K,L;D	L,L;C$775,N;A	N,(G)(L);I$8,K,L;D	L,L;A	F,(G)(L);C	·_consts+760(SB),L;A(G)(L),J;C	H,F;C	K,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn13502(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:C	c,F
A F,r0+8(FP)
Q(R)
a1:C	32(G),H;A	68a,J;I$24,J,G;D	G,G;A	F,(H)(G);C	J,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn11474(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+768(SB),G;A(J)(G),G;I$172,G,G;D	G,G;Y(J)(G),K;j	K,71a;C$1,K;j	K,(J)(G);C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(J),H;C	·_consts+768(SB),J;A(H)(J),J;I$172,J,J;D	J,J;Y	71a,G;j	G,(H)(J)
A F,r0+16(FP)
Q(R)

TEXT ·Fn11477(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+768(SB),K;A(G)(K),K;I$172,K,K;D	K,K;Y(G)(K),L;j	L,71a;C$1,L;j	L,(G)(K);C F,8a;U(H,J),16a;M ·gcasmFwdFn11463(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;C	·_consts+768(SB),J;A(H)(J),J;I$172,J,J;D	J,J;Y	71a,G;j	G,(H)(J)
A F,r0+16(FP)
Q(R)

TEXT ·Fn11504(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);C	·_consts+32(SB),N;A(K)(N),N;O	N,a0
A	J,l1+12(FP)
D	G,L;A	J,(K)(L);C$8634010,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11510(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l1+12(FP),J
a0:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;A	68a,F;A	F,80(J)
Q(R)
a1:
Q(R)

TEXT ·Fn11505(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);C	·_consts+32(SB),N;A(K)(N),N;O	N,a0
A	J,l1+12(FP)
D	G,L;A	J,(K)(L);C$8633817,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11510(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l1+12(FP),J
a0:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;A	68a,F;A	F,80(J)
Q(R)
a1:
Q(R)

TEXT ·Fn11520(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+776(SB),K;A(G)(K),K;I$32,K,K;D	K,K;A(G)(K),K;V	K,a0;I$12,K,K;D	K,K;A(G)(K),K;V	K,a0;I$4,K,K;D	K,K;A(G)(K),G;AM$31,G,a0;C	c,F;S	a1;a0:
C	F,m+0(FP)
C F,8a;U(H,J),16a;M ·gcasmFwdFn11521(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a2;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn11526(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+776(SB),L;A(K)(L),L;I$32,L,L;D	L,L;A(K)(L),L;V	L,a0;I$12,L,L;D	L,L;A(K)(L),L;V	L,a0;I$4,L,L;D	L,L;A(K)(L),K;AM$31,K,a0;C	c,F;S	a1;a0:
C	F,m+0(FP)
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11525(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a2;a1:
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn11527(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+776(SB),L;A(K)(L),L;V	L,a0;I$12,L,L;D	L,L;A(K)(L),L;V	L,a0;I$4,L,L;D	L,L;A(K)(L),K;AM$31,K,a0;C	c,F;S	a1;a0:
C	F,m+0(FP)
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11525(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a2;a1:
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn11532(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+776(SB),K;A(G)(K),K;V	K,a0;I$12,K,K;D	K,K;A(G)(K),K;V	K,a0;I$4,K,K;D	K,K;A(G)(K),G;AM$31,G,a0;C	c,F;S	a1;a0:
C	F,m+0(FP)
C F,8a;U(H,J),16a;M ·gcasmFwdFn11521(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a2;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn11562(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),K;A	80(F),L;A	L,100a;d$16,L,N;A	N,80(F);D	N,W;A	G,(K)(W);I$4,G,W;D	W,W;A(K)(W),W;s$64,W,W;d$8,L,L;D	L,L;D	H,f;P$0,W;C$6,W;C$262,k;AB	NE,W,k,W;A	W,(K)(L);A(K)(f),H;C	N,G;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn13303(SB);A 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	100a,F;A	F,80(K)
Q(R)

TEXT ·Fn11570(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),K;A	K,68a;d$16,K,L;A	L,80(F);D	L,N;A	J,(G)(N);I$4,J,N;D	N,N;A(G)(N),N;s$64,N,N;d$8,K,K;D	K,K;D	H,W;P$0,N;C$6,N;C$262,f;AB	NE,N,f,N;A	N,(G)(K);A(G)(W),H;C	L,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a0
Q(R)
a0:A	68a,F;A	F,80(G)
Q(R)

TEXT ·Fn11613(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+776(SB),L;A(K)(L),L;I$32,L,L;D	L,L;A(K)(L),L;O	L,a0;C	c,K;S	a2;a0:I$12,L,L;D	L,L;A(K)(L),L;O	L,a1;C	c,K;S	a2;a1:I$4,L,L;D	L,L;A(K)(L),K;r$31,K,$1,K;a2:
C	F,m+0(FP)
C	K,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11612(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a3
Q(R)
a3:
Q(R)

TEXT ·Fn11626(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;A	80(F),f;A	f,100a;d$16,f,N;A	N,80(F);D	N,k;C	c,(W)(k);d$8,f,f;D	f,f;C	c,(W)(f);C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn11625(SB);A 40a,F
C	m+0(FP),W
A	40(W),f;V	f,a0;C	c,F
A F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(W)
A F,r0+32(FP)
Q(R)

TEXT ·Fn11641(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+784(SB),L;A(K)(L),N;A	N,68a;A	H,(K)(L);P$0,G;C$3,K;AB	NE,K,c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13583(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:C	32(K),H;C	·_consts+784(SB),J;A	68a,G;A	G,(H)(J)
A F,r0+24(FP)
Q(R)

TEXT ·Fn11645(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;Y(J)(G),G;P$7,G;y	a2;P$8,G;l	a1;D	H,H;A(J)(H),H;I$16,H,H;D	H,H;A(J)(H),H;C	·_consts+40(SB),G;I$312,H,K;D	K,K;A(J)(G),G;A(J)(K),K;V	K,a0;I$328,H,H;D	H,H;A(J)(H),H;d$1,K,K;S	a6;a0:C	c,F;S	a4;a1:C	c,F;S	a3;a2:C$1,F;a3:
A F,r0+16(FP)
Q(R)
a4:
A F,r0+16(FP)
Q(R)
a5:I$4,H,H;d$1,K,K;a6:D	H,L;A(J)(L),L;P	G,L;y	a7;O	K,a5;a7:AE	EQ,F;S	a4

TEXT ·Fn11839(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+792(SB),L;A(K)(L),K;C	J,G;C	H,J;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;V	F,a0
C	m+0(FP),G
C	32(G),K;D	F,L;A(K)(L),L;I$9,L,N;D	N,N;Y(K)(N),W;P$1,W;l	a0;D	L,W;I$4,L,L;D	L,L;A(K)(L),L;t	56(G),(f,k);A(K)(W),H;u	k,L;AH	a3;I	L<<4,f,K;t(K),(F,AA);C	Ty7(SB),K;u	K,F;l	a2;C	N,64a;C(AA),J;C	G,F;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H;C	64a,J;j	F,(H)(J);a0:
Q(R)
a1:
Q(R)
a2:C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AG$0

TEXT ·Fn11875(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),K;C	·_consts+800(SB),L;A(G)(L),L;P	K,L;Af	a0;C F,8a;M ·gcasmFwdFn11863(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1;M Hp2(SB);S	a3;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	K,68a;C	·_consts+808(SB),K;A(G)(K),G;A	G,64a;C F,8a;U(H,J),16a;M ·gcasmFwdFn11891(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;A	64a,H
A	l0+8(FP),J
A	l1+12(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11892(SB)
C	m+0(FP),K
A	40(K),L;V	L,a2;a1:
Q(R)
a2:A	68a,F;A	F,80(K)
Q(R)
a3:S	a3

TEXT ·Fn11940(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$12,H,K;D	K,K;A(G)(K),K;AS$0,K,a1;AS$2,K,a0;I$24,H,H;D	H,H;A(G)(H),H;V	H,a3;C	H,F;S	a6;a0:I$24,H,H;D	H,H;A(G)(H),H;P	H,J;AE	EQ,F
A F,r0+16(FP)
Q(R)
a1:C$1,F;a2:
A F,r0+16(FP)
Q(R)
a3:O	J,a4;C	c,F;S	a2;a4:P	H,J;y	a5;I$8,J,J;D	J,J;A(G)(J),J;O	J,a4;a5:AE	EQ,F;S	a2;a6:P	H,J;y	a7;I$8,H,H;D	H,H;A(G)(H),H;O	H,a6;C	F,H;S	a3;a7:C$1,F;S	a2

TEXT ·Fn11961(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$16,H,H;D	H,H;A(J)(H),H;C	·_consts+544(SB),G;A(J)(G),G;P	H,G;y	a1;I$16,G,K;D	K,K;Y(J)(K),K;AM$0,K,a2;I$312,H,K;D	K,K;A(J)(K),K;V	K,a0;I$328,H,H;D	H,H;A(J)(H),H;d$1,K,K;S	a7;a0:C	c,K;S	a3;a1:C	G,F
A F,r0+16(FP)
Q(R)
a2:I$8,H,H;D	H,H;A(J)(H),H;P	G,H;AE	EQ,K;y	a3;O	H,a2;a3:AM$0,K,a4;C$28091028,F;S	a5;a4:C$28091152,F;a5:D	F,H;A(J)(H),G;S	a1;a6:I$4,H,H;d$1,K,K;a7:D	H,L;A(J)(L),L;P	G,L;AE	EQ,L;y	a8;O	K,a6;C	L,K;S	a3;a8:C	L,K;S	a3

TEXT ·Fn11996(SB),$64-8
E
C m+0(FP),F
j(F),z;C$28091552,H;C F,8a;A H,16a;M ·gcasmFwdFn13602(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a0
Q(R)
a0:C	32(J),H;C	·_consts+32(SB),J;A	F,(H)(J);C	·_consts+776(SB),F;A(H)(F),F;D	F,F;A(H)(F),J;C$28089832,G;A	G,(H)(F);C	·_consts+816(SB),F;A	J,(H)(F)
Q(R)

TEXT ·Fn11999(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;Y(J)(G),G;P$12,G;l	a0;D	H,K;A(J)(K),H;I$8,H,K;D	K,K;Y(J)(K),G;a0:P$8,G;l	a1;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;P$1,H;l	a1;C$1,F;S	a2;a1:C	c,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn12076(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);I$4,H,N;D	N,N;A(K)(N),N;d$12,L,L;D	L,L;A	J,(K)(L);D	G,L;A	N,(K)(L);C	c,H;C$9557447,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn12080(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);D	H,N;A(K)(N),N;I$8,N,N;D	N,N;C(K)(N),N;d$8,L,L;D	L,L;C	N,(K)(L);D	G,L;C	N,(K)(L);C$2,H;C$9531794,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn12458(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$12,J,K;D	K,K;A(G)(K),K;I$8,J,L;D	L,L;A(G)(L),L;D	L,N;A(G)(N),N;I	K,H,H;D	H,H;A	N,(G)(H);I$9,L,H;D	H,H;Y(G)(H),H;V	H,a0;D	N,H;A(G)(H),K;I$1,K,K;A	K,(G)(H);a0:I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn12468(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+824(SB),K;A(G)(K),L;C$-4438,N;AR	N,L;l	a0;I$4,J,L;D	L,L;A(G)(L),L;I	L,H,H;D	H,H;C(G)(H),H;TST	N,H;y	a0;A	H,(G)(K);a0:I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn12486(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	K,H,K;D	K,L;C(G)(L),L;I$4,H,H;D	H,H;A(G)(H),H;I$12,J,N;D	N,N;A(G)(N),N;I	N,H,H;I$8,K,K;D	K,K;A(G)(K),K;I$8,H,N;D	N,N;A	K,(G)(N);D	H,H;C	L,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn12664(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),N;I$4,H,W;D	W,W;A(N)(W),W;I$24,W,W;D	W,W;A(N)(W),W;AM$31,W,a0;C F,8a;U(H,J),16a;M ·gcasmFwdFn12665(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a1
A F,r0+16(FP)
Q(R)
a0:D	H,W;C	W,80a;A	J,(N)(W);I$4,J,W;D	W,W;A(N)(W),W;I$8,J,f;D	f,f;A(N)(f),N;C$1,G;C	J,K;C	H,L;C	W,H;C	N,J;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn12572(SB)
C	m+0(FP),N
A	40(N),W;V	W,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	32(N),H;C	80a,J;A(H)(J),H;I$28,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn12679(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),N;I$4,H,W;D	W,W;A(N)(W),W;I$24,W,W;D	W,W;A(N)(W),W;AM$31,W,a0;D	H,W;C	W,80a;A	J,(N)(W);I$4,J,W;D	W,W;A(N)(W),N;I	N,H,N;C	c,G;C	J,K;C	H,L;C	N,H;C	c,J;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn12598(SB)
C	m+0(FP),N
A	40(N),W;O	W,a1;C	32(N),H;C	80a,J;A(H)(J),H;I$28,H,F
A F,r0+16(FP)
Q(R)
a0:C F,8a;U(H,J),16a;M ·gcasmFwdFn12668(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn12754(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;d$16,L,G;A	G,80(F);D	J,N;I$8,H,W;D	W,W;Y(K)(W),W;A(K)(N),N;P$10,W;l	a0;D	H,f;A(K)(f),f;I$16,f,k;D	k,k;Y(K)(k),W;I$8,f,H;a0:s$255,W,W;d$2,W,W;A	W,W;u$17,W;AU	ag;C$·Fn12754_jt112(SB),J;D W,z;C(J)(z<<3),z;S(z);AV$0xD28AC3DB;AV$0xF2A7471B;AV$0xF2D0C29B;S a1;AV$0xD297E61B;AV$0xF2A744DB;AV$0xF2DF429B;S a2;AV$0xD29AAA7B;AV$0xF2A7453B;AV$0xF2CFC29B;S a3;AV$0xD29D6EDB;AV$0xF2A7459B;AV$0xF2C0429B;S a4;AV$0xD2878FBB;AV$0xF2A745FB;AV$0xF2C2429B;S a5;AV$0xD29BEE9B;AV$0xF2A7493B;AV$0xF2C1429B;S a6;AV$0xD289EEBB;AV$0xF2A911DB;AV$0xF2D0629B;S a7;AV$0xD284CFBB;AV$0xF2A9105B;AV$0xF2D1E29B;S a8;AV$0xD28837DB;AV$0xF2A8693B;AV$0xF2DC829B;S ad;AV$0xD29D3B5B;AV$0xF2A90FFB;AV$0xF2D1629B;S a9;AV$0xD2853F7B;AV$0xF2A9111B;AV$0xF2CFE29B;S aa;AV$0xD2992DBB;AV$0xF2A90EDB;AV$0xF2C2629B;S ab;AV$0xD296695B;AV$0xF2A90E7B;AV$0xF2D1E29B;S ac;AV$0xD285E33B;AV$0xF2A8699B;AV$0xF2CA029B;S ae;AV$0xD29EB89B;AV$0xF2A8687B;AV$0xF2CC029B;S af;a1:C$8905609,H;S	ah;a2:C$8879606,H;S	ah;a3:C$8482294,H;S	ah;a4:C$8524692,H;S	ah;a5:C$8850815,H;S	ah;a6:C$8423666,H;S	ah;a7:D	H,W;A(K)(W),W;I$16,W,W;D	W,W;A(K)(W),W;I$4,W,W;D	W,W;A(K)(W),W;I$20,W,W;C	W,H;S	ah;a8:C$8987399,H;S	ah;a9:C$8952984,H;S	ah;aa:C$8952703,H;S	ah;ab:C$9017202,H;S	ah;ac:C$9023364,H;S	ah;ad:M Hp2(SB);S	aj;ae:C$8787396,H;S	ah;af:C$8524527,H;S	ah;ag:C$8793884,H;ah:
C	F,m+0(FP)
A	L,68a;d$12,L,L;D	L,L;A	H,(K)(L);D	G,L;A	N,(K)(L);C	c,H;C$8615619,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),L;V	L,ai
Q(R)
ai:A	68a,F;A	F,80(K)
Q(R)
aj:S	aj

TEXT ·Fn13051(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),K;I$8,J,L;D	L,L;A(G)(L),L;D	L,L;C(G)(L),L;I$12,J,N;D	N,N;A(G)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,W;A	W,(G)(N);D	H,H;I	L,K,K;C	K,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13055(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;AF(G)(K),F0;I$8,J,K;D	K,K;A(G)(K),K;D	K,K;AF(G)(K),F1;I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$5,L;A	L,(G)(K);D	H,H;I$28,J,F;FADDD	F1,F0,F0;AF	F0,(G)(H)
A F,r0+16(FP)
Q(R)

TEXT ·Fn13057(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),K;I$4,J,L;D	L,L;A(G)(L),L;D	L,L;C(G)(L),L;I$12,J,N;D	N,N;A(G)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,W;A	W,(G)(N);D	H,H;d	K,L,K;C	K,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13058(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),K;I$8,J,L;D	L,L;A(G)(L),L;D	L,L;C(G)(L),L;I$12,J,N;D	N,N;A(G)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,W;A	W,(G)(N);D	H,H;d	L,K,K;C	K,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13063(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;AF(G)(K),F0;I$4,J,K;D	K,K;A(G)(K),K;D	K,K;AF(G)(K),F1;I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$5,L;A	L,(G)(K);D	H,H;I$28,J,F;At	F0,F1,F0;AF	F0,(G)(H)
A F,r0+16(FP)
Q(R)

TEXT ·Fn13064(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;AF(G)(K),F0;I$8,J,K;D	K,K;A(G)(K),K;D	K,K;AF(G)(K),F1;I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$5,L;A	L,(G)(K);D	H,H;I$28,J,F;At	F1,F0,F0;AF	F0,(G)(H)
A F,r0+16(FP)
Q(R)

TEXT ·Fn13066(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),K;I$8,J,L;D	L,L;A(G)(L),L;D	L,L;C(G)(L),L;I$12,J,N;D	N,N;A(G)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,W;A	W,(G)(N);D	H,H;Aq	L,K,K;C	K,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13070(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;AF(G)(K),F0;I$8,J,K;D	K,K;A(G)(K),K;D	K,K;AF(G)(K),F1;I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$5,L;A	L,(G)(K);D	H,H;I$28,J,F;FMULD	F1,F0,F0;AF	F0,(G)(H)
A F,r0+16(FP)
Q(R)

TEXT ·Fn13135(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),L;I$1,L,L;C	L,(G)(K);I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$4,N;A	N,(G)(K);D	H,H;C	L,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13139(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),K;I	H,K,K;D	K,K;C(G)(K),L;d$1,L,L;C	L,(G)(K);I$12,J,K;D	K,K;A(G)(K),K;I	H,K,H;I$8,H,K;D	K,K;C$4,N;A	N,(G)(K);D	H,H;C	L,(G)(H);I$28,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13178(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$24,H,G;D	G,G;A(K)(G),G;V	G,a1;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2
Q(R)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn13189(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+832(SB),G;I$144,H,H;D	H,H;A(J)(H),H;A(J)(G),K;A	K,36a;A	H,(J)(G);C F,8a;M ·gcasmFwdFn12044(SB)
C	m+0(FP),H
A	40(H),J;V	J,a0
Q(R)
a0:C	32(H),F
A	l0+8(FP),H
I$136,H,J;D	J,J;C	c,(F)(J);C	·_consts+832(SB),J;A	36a,G;A	G,(F)(J);I$56,H,H;D	H,H;A	c,(F)(H)
Q(R)

TEXT ·Fn13196(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a2;I$16,H,F;D	F,F;A(G)(F),F;I$72,F,H;D	H,H;A(G)(H),H;P$2,H;l	a0;I$108,F,F;D	F,F;A(G)(F),F;P$0,F;C$2,F;C$3,H;AB	NE,F,H,F;S	a1;a0:C$2,F;a1:I$8,J,H;D	H,H;A	F,(G)(H)
Q(R)
a2:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3
Q(R)
a3:
Q(R)

TEXT ·Fn13197(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a2;I$16,H,F;D	F,F;A(G)(F),F;I$72,F,H;D	H,H;A(G)(H),H;P$1,H;y	a0;I$108,F,F;D	F,F;A(G)(F),F;P$0,F;C$3,F;C$2,H;AB	NE,F,H,F;S	a1;a0:C$3,F;a1:I$8,J,H;D	H,H;A	F,(G)(H)
Q(R)
a2:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3
Q(R)
a3:
Q(R)

TEXT ·Fn13248(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$48,H,G;D	G,G;A(J)(G),H;I$64,H,G;D	G,G;Y(J)(G),G;O	G,a0;I$48,H,G;D	G,G;A(J)(G),G;V	G,a0;I$136,H,G;D	G,G;A(J)(G),J;O	J,a0;A	H,52a;C F,8a;A H,16a;M ·gcasmFwdFn13228(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	52a,H;I$204,H,G;D	G,G;Y(J)(G),K;v$4,K,K;j	K,(J)(G);a0:C F,8a;A H,16a;M ·gcasmFwdFn13228(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn13338(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$8,H,G;D	G,G;C(F)(G),K;I$8,J,L;D	L,L;C(F)(L),N;C	N,(F)(G);D	H,H;C(F)(H),G;D	J,J;C(F)(J),N;C	N,(F)(H);C	G,(F)(J);C	K,(F)(L)
Q(R)

TEXT ·Fn13411(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+840(SB),L;A(K)(L),K;C	J,G;C	H,J;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;O	F,a0;C	c,F;S	a2;a0:
C	m+0(FP),K
C	32(K),L;D	F,N;A(L)(N),N;I$20,N,N;D	N,N;A(L)(N),L;O	L,a1;C	c,F;S	a2;a1:I$20,L,H;C	K,F;C	c,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37979(SB);C 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a3;a2:
C F,r0+16(FP)
Q(R)
a3:C	c,F
C F,r0+16(FP)
Q(R)

TEXT ·Fn13412(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+840(SB),L;A(K)(L),K;C	J,G;C	H,J;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;O	F,a0;AF	c,F0;S	a2;a0:
C	m+0(FP),G
C	32(G),K;D	F,L;A(K)(L),L;I$20,L,L;D	L,L;A(K)(L),K;O	K,a1;AF	c,F0;S	a2;a1:I$20,K,H;C	G,F;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn13787(SB);AF 24a,F0
C	m+0(FP),G
A	40(G),G;O	G,a3;a2:
AF F0,r0+16(FP)
Q(R)
a3:AF	c,F0
AF F0,r0+16(FP)
Q(R)

TEXT ·Fn13436(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),k;I$96,H,Z;D	Z,Z;Y(k)(Z),Z;I$88,H,K;O	Z,a0
C	F,m+0(FP)
A	K,100a;I$80,H,Z;D	Z,Z;A(k)(Z),Z;I$284,Z,Z;D	Z,Z;A(k)(Z),Z;I$8,Z,Z;D	Z,Z;A(k)(Z),Z;I$48,H,T;D	T,T;A(k)(T),J;I$16,J,T;D	T,T;A(k)(T),G;C	Z,H;C	c,L;C	c,N;C	c,W;C	c,f;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),k
A	40(k),k;O	k,a1;A	100a,K;a0:C	K,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13533(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A	80(F),W;A	96(F),f;d	f,W,f;P$65536,f;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),f;d$32,W,W;A	W,80(F);C	·_consts+848(SB),W;A(f)(W),W;t	56(F),(f,k);u	k,W;AH	a3;I	W<<4,f,W;t(W),(W,AA);C	Ty9(SB),f;u	f,W;l	a2
C	F,m+0(FP)
C(AA),W;M(W)
C	m+0(FP),W
A	40(W),f;V	f,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(W),H;I$32,H,H;A	H,80(W)
A F,r0+32(FP)
Q(R)
a2:C	W,F;C	f,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn13534(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);C	·_consts+856(SB),N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;C	c,L;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+24(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn1354(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+24(SB),L;Y(K)(L),L;O	L,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C$8192,H;C$9044266,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),H;C	·_consts+32(SB),J;A(H)(J),J;O	J,a1
A	l1+12(FP),J
C	H,K;a0:I$8,J,H;D	H,H;C$1,J;A	J,(K)(H);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn13561(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);I$4,H,N;D	N,N;A(K)(N),N;d$12,L,L;D	L,L;A	J,(K)(L);D	G,L;A	N,(K)(L);C	c,H;C$9200340,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn13584(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);I$4,H,N;D	N,N;A(K)(N),N;d$12,L,L;D	L,L;A	J,(K)(L);D	G,L;A	N,(K)(L);C	c,H;C$9200159,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn13782(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+864(SB),L;Y(K)(L),N;C$1,W;j	W,(K)(L);C	·_consts+872(SB),L;A(K)(L),K;t	56(F),(L,W);u	W,K;AH	a2;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a1
C	F,m+0(FP)
j	N,39a;C(AA),K;C	c,G;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(K),H;C	·_consts+864(SB),J;Y	39a,G;j	G,(H)(J)
A F,r0+16(FP)
Q(R)
a1:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AG$0

TEXT ·Fn13802(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$4,H,G;D	G,G;A(K)(G),G;s$15,G,G;C	·_consts+880(SB),L;I	G<<2,L,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1
Q(R)
a1:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn13820(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a1;I$16,H,F;D	F,F;A(G)(F),F;d$8,F,F;D	F,F;A(G)(F),F;V	F,a0;D	F,H;A(G)(H),K;I$1,K,K;A	K,(G)(H);I$8,J,H;D	H,H;C$776,K;A	K,(G)(H);D	J,H;A	F,(G)(H);a0:
Q(R)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a2
Q(R)
a2:
Q(R)

TEXT ·Fn13857(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	J,a1;C	32(F),G;I$4,H,K;D	K,K;Y(G)(K),K;AS$6,K,a0;D	H,K;A(G)(K),L;I$1,L,L;A	L,(G)(K);a0:D	J,K;A	H,(G)(K);a1:
C	F,m+0(FP)
I$20,H,H;C$9137603,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37934(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn13866(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a0
C	F,m+0(FP)
C	32(F),L;S	a2;a0:
Q(R)
a1:C	32(F),N;d$1,L,H;A	68a,W;I$4,W,J;C	N,L;a2:A	J,68a;A	H,64a;D	J,N;A(L)(N),N;D	N,W;A(L)(W),H;I$8,N,W;D	W,W;A(L)(W),J;I$4,N,W;D	W,W;A(L)(W),G;I$12,N,N;D	N,N;A(L)(N),K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn13865(SB)
C	m+0(FP),F
A	40(F),L;O	L,a3;A	64a,L;P$1,L;l	a1;S	a0;a3:
Q(R)

TEXT ·Fn13872(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),N;d$16,N,W;D	H,f;AF	f,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;AF	F0,f;C	32(F),k;A	W,80(F);d$4,N,W;d$8,N,Z;P$1,f;l	a1;RBITW	H,f;CLZW	f,f;P$14,f;AU	a1;A	f,f;s$31,f,f;C$1,T;AO	f,T,f;C$30671,T;AR	T,f;y	a1;C	·_consts+896(SB),f;Y(k)(f),f;V	f,a0;C	·_consts+904(SB),f;A(k)(f),f;D	W,T;A	f,(k)(T);C	·_consts+912(SB),f;A(k)(f),f;S	a3;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	N,76a;A	W,84a;A	Z,80a;C F,8a;M ·gcasmFwdFn12007(SB);A 16a,F;O	F,a2
C	m+0(FP),F
C	32(F),k
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,N;A	84a,W;A	80a,Z;a1:D	Z,f;A	c,(k)(f);D	W,f;A	c,(k)(f);S	a4;a2:
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn12015(SB);A 16a,F
C	m+0(FP),H
C	32(H),J;A	84a,G;D	G,G;A	F,(J)(G);C	H,F;C F,8a;M ·gcasmFwdFn12016(SB);A 16a,F
C	m+0(FP),H
C	32(H),k
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,N;A	84a,W;A	80a,Z;C	F,f
C	m+0(FP),F
a3:D	Z,Z;A	f,(k)(Z);D	W,f;A(k)(f),f;O	f,a5;a4:C	·_consts+888(SB),f;A(k)(f),f;I$44,f,f;D	f,f;A(k)(f),f;D	W,W;A	f,(k)(W);a5:d$12,N,W;D	W,W;A	G,(k)(W);d$4,N,W;D	W,W;A(k)(W),W;d$8,N,N;D	N,N;A(k)(N),N;C	J,K;C	G,L;C	W,J;C	N,G;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn13869(SB)
C	m+0(FP),N
A	40(N),N;O	N,a6;M Hp2(SB);S	a7;a6:
Q(R)
a7:S	a7

TEXT ·Fn13896(SB),$80-12
E
C m+0(FP),F
C	32(F),J;C$23773888,H;S	a1;a0:C	G,H;a1:D	H,G;A(J)(G),G;V	G,a2;A	H,68a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11588(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a5;V	F,a3;C	32(J),G;C	J,F;A	68a,H;C	G,J;a2:I$4,H,G;C$23774168,K;P	K,G;Af	a0;C	c,F;S	a4;a3:C$-1,F;a4:
A F,r0+8(FP)
Q(R)
a5:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn13958(SB),$48-8
E
C m+0(FP),F
C	32(F),J;C	·_consts+920(SB),G;Y(J)(G),G;V	G,a0
C	F,m+0(FP)
C$28117168,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;a0:C	·_consts+928(SB),G;j	c,(J)(G);C	·_consts+936(SB),G;A(J)(G),H;V	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a1:
Q(R)
a2:
Q(R)

TEXT ·Fn13965(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;AS$31,K,a3
C	F,m+0(FP)
I$24,H,K;D	K,K;A(G)(K),G;V	G,a0;C$1,G;S	a1;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,64a;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn13963(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2;C	32(G),K;C	64a,L;C$1,N;A	N,(K)(L)
A	l0+8(FP),H
A	l1+12(FP),J
C	F,G
C	m+0(FP),F
a1:A	G,60a;C F,8a;U(H,J),16a;M ·gcasmFwdFn13960(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;A	60a,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14120(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
d$1,H,J;C	32(F),G;P$63,J;AH	a1
C	F,m+0(FP)
C	·_consts+952(SB),J;C(G)(J),K;D	H,H;C$1,L;AO	H,L,H;v	H,K,H;C	H,(G)(J);C F,8a;M ·gcasmFwdFn14118(SB)
C	m+0(FP),H
A	40(H),H;V	H,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	·_consts+944(SB),H;C$28,J;A	J,(G)(H);C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14126(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
d$1025,J,G;C	32(F),K;AY$1025,G;AU	a0;C	·_consts+944(SB),H;C$28,J;A	J,(K)(H);C$-1,F
A F,r0+16(FP)
Q(R)
a0:d$1,J,J;D	J,G;I	G>>3,H,H;D	H,H;Y(K)(H),H;D	H,H;s$7,J,J;Ac	J,H,H;s$1,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14132(SB),$48-8
E
C m+0(FP),F
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$16,G,L;A	L,80(F);C	·_consts+960(SB),L;C(K)(L),L;d$8,G,N;D	N,N;C	L,(K)(N);C	·_consts+968(SB),L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty1(SB),H;u	H,K;l	a3
C	F,m+0(FP)
C(AA),J;d$8,G,H;M(J)
C	m+0(FP),J
A	40(J),J;O	J,a1;M Hp2(SB);S	a2;a1:
Q(R)
a2:S	a2;a3:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn14344(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a1;I$16,H,K;D	K,K;A(G)(K),K;d$40,K,L;D	L,L;Y(G)(L),L;O	L,a0
A	J,l1+12(FP)
A	K,52a;d$48,K,H;C F,8a;A H,16a;M ·gcasmFwdFn14341(SB)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),G
A	l1+12(FP),J
A	52a,K;a0:d$8,K,F;D	F,F;Y(G)(F),F;I$8,J,H;D	H,H;P$0,F;C$3,F;C$2,J;AB	NE,F,J,F;A	F,(G)(H)
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn14450(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);d$4,N,N;D	N,N;A	K,(L)(N);d$1,J,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a0
Q(R)
a0:C	32(L),F
A	l1+12(FP),H
A	l0+8(FP),J
I	J,H,H;d$1,H,H;D	H,H;j	c,(F)(H);A	68a,F;A	F,80(L)
Q(R)

TEXT ·Fn14477(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$68,H,H;D	H,H;A(G)(H),H;I$112,H,K;D	K,K;A(G)(K),K;I$116,H,L;D	L,L;A(G)(L),L;d	L,K,F;P$0,F;Aj	a0;I$96,H,K;D	K,K;A	J,(G)(K);I$104,H,J;D	J,J;A(G)(J),J;I$100,H,H;D	H,H;I	L<<4,J,J;A	J,(G)(H);a0:
A F,r0+16(FP)
Q(R)

TEXT ·Fn14481(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+976(SB),K;I	H,K,K;D	K,K;A(G)(K),K;V	K,a0;C F,8a;A H,16a;M ·gcasmFwdFn14482(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),G
A	l0+8(FP),H
a0:C	·_consts+984(SB),K;I	H,K,K;D	K,K;A(G)(K),J;C$10,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn14471(SB)
C	m+0(FP),G
A	40(G),K;O	K,a2;C	32(G),F;C	·_consts+992(SB),H
A	l0+8(FP),J
I	J,H,H;D	H,H;A(F)(H),G;I$1,G,G;A	G,(F)(H);C	·_consts+1000(SB),H;I	J,H,H;D	H,H;A(F)(H),J;V	J,a1;A	c,(F)(H);a1:
Q(R)
a2:
Q(R)

TEXT ·Fn14532(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	J,G;A	H,(F)(G);I$16,H,G;D	G,G;I$4,J,K;D	K,K;A(F)(G),L;A	L,(F)(K);V	L,a0;I$8,L,H;D	H,H;A	J,(F)(H);A	J,(F)(G)
Q(R)
a0:I$12,H,H;D	H,H;A	J,(F)(H);A	J,(F)(G)
Q(R)

TEXT ·Fn14584(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,H;S	a4;a0:C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;O	H,a1;C	c,H;S	a4;a1:D	H,H;A(J)(H),H;O	H,a2;C	c,H;S	a4;a2:d$40,H,J;P$5,J;AH	a3;C$1,H;S	a4;a3:P$45,H;AE	EQ,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14593(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C$-32,G;S	a1;a0:C	J,F
A	l0+8(FP),H
C	G,J;C	K,G;a1:A	G,84a;C	·_consts+1008(SB),K;I	K,G,G;D	G,G;A(J)(G),G;A	G,80a;D	H,G;j(J)(G),H;A	H,76a;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F;A	F,60a
C	m+0(FP),F
C	32(F),J;A	80a,G;D	G,G;j(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	60a,K;P	K,F;l	a2;A	76a,F;A	80a,H
A	l0+8(FP),K
S	a7;a2:
A	l0+8(FP),F
A	80a,H;a3:D	F,K;j(G)(K),K;D	H,L;j(G)(L),L;P	K,L;C$1,K;C$-1,L;AB	LT,K,L,K;a4:V	K,a5;A	84a,K;I$32,K,K;P$3295,K;Ag	a0;C	c,F
A F,r0+16(FP)
Q(R)
a5:A	84a,H;C$24002336,J;I	J,H,F
A F,r0+16(FP)
Q(R)
a6:A	64a,F;A	68a,H;A	72a,K;a7:AR$255,F;y	a8;A	H,68a;I$1,K,K;A	K,72a;D	K,K;j(G)(K),H;A	H,64a;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F;A	F,56a
C	m+0(FP),F
C	32(F),J;A	68a,G;I$1,G,G;A	G,68a;D	G,G;j(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	56a,K;P	K,F;y	a6;A	72a,F;A	68a,H;S	a3;a8:C	c,K;S	a4

TEXT ·Fn14626(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$20,H,H;D	H,H;A(G)(H),H;O	H,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:I$4,H,K;D	K,K;A(G)(K),K;V	K,a2;D	K,K;A(G)(K),K;P	K,J;y	a3;a2:D	H,H;A(G)(H),H;O	H,a1;S	a0;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14629(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$20,H,H;D	H,H;A(G)(H),H;O	H,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:I$20,H,K;D	K,K;A(G)(K),K;O	K,a2;C$1,K;C$-1,L;S	a5;a2:D	K,L;Y(G)(L),L;D	J,N;Y(G)(N),N;P	L,N;l	a3;I$1,K,K;I$1,J,N;S	a8;a3:j	N,K;j	L,L;P	K,L;C$1,K;C$-1,L;AB	GT,K,L,N;a4:V	N,a6;a5:D	H,H;A(G)(H),H;O	H,a1;S	a0;a6:C	H,F
A F,r0+16(FP)
Q(R)
a7:I$1,K,K;I$1,N,N;C	W,L;a8:V	L,a9;D	N,L;Y(G)(L),L;D	K,W;Y(G)(W),W;P	L,W;y	a7;C	L,N;C	W,L;S	a3;a9:C$1,K;C$-1,L;C	c,N;S	a4

TEXT ·Fn14732(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;D	H,J;AF	J,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;AF	F0,J;P$1,J;y	a0;C	c,H;S	a3;a0:RBITW	H,H;CLZW	H,H;P$18,H;Ag	a1;C	c,H;S	a3;a1:A	H,J;s$31,J,J;C$401407,G;Ac	J,G,J;AS$0,J,a2;C	c,H;S	a3;a2:C	32(F),J;C	·_consts+1016(SB),G;I	H<<2,G,H;D	H,H;A(J)(H),H;I$16,H,H;D	H,H;A(J)(H),H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn14741(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+1024(SB),K;I	H,K,K;D	K,K;A(G)(K),H;D	H,K;A(G)(K),K;D	K,K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a2;I	G<<4,K,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a1
C	F,m+0(FP)
C(AA),G;C$28,J;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;I$24,F,J;D	J,J;A	c,(H)(J);I$16,F,J;D	J,J;C	c,(H)(J);I$8,F,J;D	J,J;C	c,(H)(J);D	F,J;C	c,(H)(J)
A F,r0+16(FP)
Q(R)
a1:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AG$0

TEXT ·Fn14783(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;C	J,G;a0:D	J,K;Y(F)(K),K;I	K<<2,H,K;D	K,K;A(F)(K),L;I$1,L,L;A	L,(F)(K);I$1,J,J;I$512,G,K;P	J,K;AU	a0
Q(R)

TEXT ·Fn14811(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C$16711937,J;AY	J,H;AU	a2;P$131072,H;AH	a0;C$131072,J;d	H,J,J;r$11,J,$21,J;S	a1;a0:C	c,J;a1:D	H,G;I	G>>8,H,H;I	H,J,H;O	H,a3;a2:C$-72,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15023(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),N;A	80(F),W;A	W,100a;d$16,W,f;A	f,80(F);D	J,f;C	f,112a;A(N)(f),f;d$4,W,k;D	k,k;C	k,104a;A	f,(N)(k);d$4,W,J;C$-1,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn15022(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;V	W,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:C	32(N),H;C	104a,J;A(H)(J),J;C	112a,G;A	J,(H)(G);A	100a,H;A	H,80(N)
A F,r0+24(FP)
Q(R)

TEXT ·Fn15075(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a3;a0:C	32(F),G;I$20,H,K;D	K,K;Y(G)(K),K;AR$7,K;y	a1;C$-1,F;S	a3;a1:I$12,H,K;D	K,K;A(G)(K),K;I$8,H,L;D	L,L;A(G)(L),G;d	G,K,G;P	G,J;AU	a2;C	c,F;S	a3;a2:
C	F,m+0(FP)
C F,8a;U(H,J),16a;M ·gcasmFwdFn15076(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a4;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15086(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;V	H,a0;V	J,a0;C	32(F),F;D	H,K;A(F)(K),K;I$12,J,L;D	L,L;A	K,(F)(L);I$16,J,L;D	L,L;I	K,G,G;A	G,(F)(L);I$8,H,H;D	H,H;A(F)(H),H;I$20,J,J;D	J,J;I	H,K,H;A	H,(F)(J);a0:
Q(R)

TEXT ·Fn1509(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+24(SB),L;Y(K)(L),L;O	L,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C$8192,H;C$9044164,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),H;C	·_consts+32(SB),J;A(H)(J),J;O	J,a1
A	l1+12(FP),J
C	H,K;a0:I$8,J,H;D	H,H;C$1,J;A	J,(K)(H);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1510(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+24(SB),L;Y(K)(L),L;O	L,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C$8192,H;C$9044120,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),H;C	·_consts+32(SB),J;A(H)(J),J;O	J,a1
A	l1+12(FP),J
C	H,K;a0:I$8,J,H;D	H,H;C$1,J;A	J,(K)(H);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1511(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+24(SB),L;Y(K)(L),L;O	L,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C$8192,H;C$9042978,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),H;C	·_consts+32(SB),J;A(H)(J),J;O	J,a1
A	l1+12(FP),J
C	H,K;a0:I$8,J,H;D	H,H;C$1,J;A	J,(K)(H);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15142(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
P$3,H;y	a0;C	c,H;S	a3;a0:d$1,J,H;P$2,H;AH	a1;C$1,H;S	a3;a1:d$115,J,H;P$2,H;AH	a2;C$1,H;S	a3;a2:d$1500,J,H;P$100,H;AE	LO,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15189(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),T;A	80(F),X;A	X,116a;d$16,X,Z;A	Z,80(F);d$12,X,X;D	X,X;A	L,(T)(X);D	Z,X;A	K,(T)(X);C	L,N;C	c,W;C	c,f;C	G,k;C	J,G;C	K,L;C$1,J;C	J,K;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;U(k,Z),48a;M ·Fn15275(SB)
C	m+0(FP),T
A	40(T),X;V	X,a0
Q(R)
a0:A	116a,F;A	F,80(T)
Q(R)

TEXT ·Fn1522(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$72,H,K;D	K,K;Y(G)(K),K;I$64,H,H;O	K,a0
C	F,m+0(FP)
A	J,l1+12(FP)
A	H,52a;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1770(SB)
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),G;A	52a,H
A	l1+12(FP),J
a0:D	H,H;A(G)(H),H;D	H,K;A(G)(K),L;I$1,L,L;A	L,(G)(K);I$8,J,K;D	K,K;C$776,L;A	L,(G)(K);D	J,J;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15251(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$352,H,L;D	L,L;A(K)(L),K;V	K,a4
C	F,m+0(FP)
C	L,64a;C$10347,J;C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn15181(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),G;C	64a,K;A(G)(K),H;O	H,a0;C$-1,G;S	a1;a0:I$8,H,L;D	L,L;A(G)(L),G;a1:O	G,a4;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn15165(SB)
C	m+0(FP),G
A	40(G),K;V	K,a3;a2:
Q(R)
a3:C	32(G),F;C	64a,H;A	c,(F)(H);a4:
Q(R)

TEXT ·Fn15360(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),J;I$12,H,G;D	G,G;A(J)(G),G;O	G,a3;S	a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:I$44,H,H;D	H,H;A(J)(H),H;a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:I$4,G,K;D	K,K;A(J)(K),K;P$14,K;y	a4;I$24,G,G;D	G,G;A(J)(G),G;O	G,a3;S	a1;a4:C	G,H;S	a2

TEXT ·Fn15478(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),J;D	H,H;A(J)(H),H;C	H,F;C$-1,G;S	a1;a0:C$-1,F
A F,r0+16(FP)
Q(R)
a1:I$1,G,G;D	H,H;A(J)(H),H;P	F,H;l	a1;C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15483(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a1;C	32(F),N;I$28,H,W;D	W,W;Y(N)(W),W;AM$1,W,a0;D	H,J;A(N)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn15273(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a0:I$4,H,W;D	W,W;A(N)(W),J;D	H,W;A(N)(W),G;C	c,H;C$23,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;O	N,a2
Q(R)
a1:C	c,H;C	c,J;C	c,G;C$23,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn15494(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
C	32(F),G;S	a2;a0:
Q(R)
a1:C	32(F),G;a2:D	H,K;A(G)(K),K;I$4,H,L;D	L,L;C	·_consts+1032(SB),N;A(G)(N),N;t	56(F),(W,f);A(G)(L),G;u	f,N;AH	a7;I	N<<4,W,L;t(L),(L,AA);C	Ty1(SB),N;u	N,L;l	a6;A	H,32a;A	K,36a;C(AA),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a3;C	32(F),G;C	·_consts+1032(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a5;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),H;u	H,G;l	a4;C(AA),J;A	32a,H;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a3;A	36a,H;O	H,a1;S	a0;a3:
Q(R)
a4:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AG$0

TEXT ·Fn15510(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a3;V	J,a2;C	32(F),G;I$64,H,K;D	K,K;A(G)(K),K;V	K,a1;I$4,K,L;D	L,L;A(G)(L),L;V	L,a0;I$16,K,N;D	N,N;A(G)(N),N;D	J,W;Y(G)(W),W;C$15104,f;AD	N,f,f;Aa$17,N,N;V	W,a7;I$1,J,k;S	al;a0:C	c,F;S	a5;a1:C	c,F;S	a4;a2:C	c,F;S	a4;a3:C	c,F;a4:
A F,r0+16(FP)
Q(R)
a5:O	F,a6;C	c,F;S	a4;a6:I$8,F,J;D	J,J;A(G)(J),J;P$0,J;AB	NE,J,H,F;S	a4;a7:D	K,W;A(G)(W),W;C$81,k;AK	f,k,k;I	f<<3,f,f;I	N,f,N;d$1,L,L;Aa$25,N,N;I	N<<2,N,N;I	N,k,N;Aa$25,N,N;I	N<<2,N,N;AD	N,k,f;Aa$18,N,k;I	f,k,f;AD	N,f,N;Aa$6,f,k;I	N,k,N;AD	f,N,f;Aa$27,N,k;I	f,k,f;AD	N,f,N;Aa$8,f,f;I	N,f,N;s	N,L,f;AO$2,f,k;I	k<<2,k,k;I	W,k,k;D	k,Z;A(G)(Z),Z;V	Z,a8
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	K,68a;A	W,84a;A	N,80a;A	L,64a;A	f,76a;C	c,T;S	aa;a8:C	c,F;S	a5;a9:C	X,Z;aa:v$-2147483648,N,X;P	X,Z;l	ae;A	k,72a;A	T,60a;I$4,k,Z;D	Z,Z;I$12,K,X;D	X,X;A(G)(Z),Z;A(G)(X),X;V	X,ab;P	Z,J;l	ab;I$8,k,X;D	X,X;A(G)(X),X;O	X,ab;I$12,k,X;D	X,X;A(G)(X),X;V	X,aj;ab:C	Z,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,ac;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	64a,L;A	80a,N;A	84a,W;A	76a,f;A	72a,k;A	60a,T;C	K,G;A	68a,K;S	ae;ac:A	72a,L;I$8,L,N;D	N,N;A(K)(N),N;V	N,ad;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	80a,N;A	84a,W;A	76a,f;C	L,k;A	60a,T;C	K,G;A	68a,K;A	64a,L;S	ae;ad:I$12,L,N;D	N,N;A(K)(N),N;V	N,ai;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	80a,N;A	84a,W;A	76a,f;C	L,k;A	60a,T;C	K,G;A	68a,K;A	64a,L;ae:I	T,f,Z;I$1,Z,X;AR	L,X;y	af;I$20,k,k;S	ag;af:C	W,k;ag:D	k,X;A(G)(X),X;V	X,ah;I$1,T,T;d	X,Z,Z;I$1,Z,Z;s	L,Z,Z;P	T,Z;AH	a9;C	c,F;S	a5;ah:C	c,F;S	a5;ai:
A	l0+8(FP),H
C	L,k;C	K,G;aj:I$16,k,J;D	J,J;A(G)(J),F;S	a5;ak:I$1,k,k;C	f,Z;C	W,f;C	Z,W;al:s$255,W,W;I	f,W,W;I	W<<3,W,W;I	N,W,N;D	k,f;Y(G)(f),f;Aa$25,N,N;I	N<<2,N,N;O	f,ak;C	W,f;S	a7

TEXT ·Fn15532(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;d$16,K,L;C	32(F),N;A	L,80(F);V	H,a0
C	F,m+0(FP)
A	K,68a;d$4,K,L;D	L,L;A	G,(N)(L);d$8,K,L;D	L,L;A	J,(N)(L);d$8,K,G;C$10367,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn15481(SB)
C	m+0(FP),K
A	40(K),L;O	L,a1;C	K,F;A	68a,K;a0:A	K,80(F)
Q(R)
a1:
Q(R)

TEXT ·Fn15573(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a3;a0:O	J,a1;C$-1,F;S	a3;a1:C	32(F),G;I$28,H,K;D	K,K;A(G)(K),G;V	G,a2;C$-1,F;S	a3;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;P$0,F;Aj	a3
A	l0+8(FP),H
C	F,J
A	l1+12(FP),G
C	m+0(FP),F
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn15539(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a4;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn15586(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a0;C	32(F),G;D	H,K;Y(G)(K),K;O	K,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:P	K,J;y	a2;I$1,H,H;D	H,K;Y(G)(K),K;O	K,a1;S	a0;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1569(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a0;I$16,H,K;D	K,K;A(G)(K),K;d$16,K,K;D	K,K;A(G)(K),H;I$52,H,K;D	K,K;A(G)(K),K;D	K,K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty11(SB),K;u	K,G;l	a3
A	J,l1+12(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H
A	l1+12(FP),J
I$8,J,G;D	G,G;C$4,K;A	K,(H)(G);D	J,J;C	F,(H)(J)
Q(R)
a0:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a2;a1:
Q(R)
a2:
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn15911(SB),$80-12
E
C m+0(FP),F
C	32(F),G;C	·_consts+1040(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),H;u	H,G;l	a3
C	F,m+0(FP)
C(AA),J;C$12,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	J,F;C	c,H;C	c,J;C	c,G;C$16,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;V	N,a1;a0:C	c,F
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)
a2:C	32(J),H;I$8,F,J;D	J,J;A	c,(H)(J);D	F,J;C	c,(H)(J)
A F,r0+8(FP)
Q(R)
a3:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn1598(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;O	H,a0;C	c,L;S	a2;a0:D	H,L;A(K)(L),L;O	L,a1;C	c,L;S	a2;a1:D	L,L;A(K)(L),L;a2:
C	F,m+0(FP)
V	L,a5;I$4,L,N;D	N,N;A(K)(N),N;C	N,W;s$31,W,W;C$10855,f;Ac	W,f,W;P$14,N;AE	HI,N;v	W,N,N;AM$0,N,a3;I$12,L,L;D	L,L;A(K)(L),K;S	a4;a3:C	c,K;a4:C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn1768(SB)
C	m+0(FP),K
A	40(K),K;O	K,a6;C	c,F
A F,r0+16(FP)
Q(R)
a5:C$11,H;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;V	G,a7;a6:C	c,F
A F,r0+16(FP)
Q(R)
a7:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1599(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;O	H,a0;C	c,L;S	a2;a0:D	H,L;A(K)(L),L;O	L,a1;C	c,L;S	a2;a1:D	L,L;A(K)(L),L;a2:
C	F,m+0(FP)
V	L,a5;I$4,L,N;D	N,N;A(K)(N),N;C	N,W;s$31,W,W;C$10855,f;Ac	W,f,W;P$14,N;AE	HI,N;v	W,N,N;AM$0,N,a3;I$16,L,L;D	L,L;A(K)(L),K;S	a4;a3:C	c,K;a4:C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn1768(SB)
C	m+0(FP),K
A	40(K),K;O	K,a6;C	c,F
A F,r0+16(FP)
Q(R)
a5:C$11,H;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;V	G,a7;a6:C	c,F
A F,r0+16(FP)
Q(R)
a7:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1602(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;O	H,a0;C	c,L;S	a2;a0:D	H,L;A(K)(L),L;O	L,a1;C	c,L;S	a2;a1:D	L,L;A(K)(L),L;a2:
C	F,m+0(FP)
O	L,a4;C$11,H;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;O	G,a3;C$-1,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:I$28,L,L;D	L,L;A(K)(L),L;V	L,a5;I$4,L,N;D	N,N;A(K)(N),N;P$1,N;l	a4;a5:C	H,G;C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn1768(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3;C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1603(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;O	H,a0;C	c,L;S	a2;a0:D	H,L;A(K)(L),L;O	L,a1;C	c,L;S	a2;a1:D	L,L;A(K)(L),L;a2:
C	F,m+0(FP)
O	L,a4;C$11,H;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;O	G,a3;C$-1,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:I$24,L,L;D	L,L;A(K)(L),L;V	L,a5;I$4,L,N;D	N,N;A(K)(N),N;P$1,N;l	a4;a5:C	H,G;C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn1768(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3;C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16043(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),k;I$32,J,Z;D	Z,Z;Y(k)(Z),k;AM$4,k,a0;I$24,J,L;C	c,J;C$1,N;C	N,W;C	c,f;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn15892(SB);A 48a,F
C	m+0(FP),k
A	40(k),k;O	k,a1
A F,r0+24(FP)
Q(R)
a0:C	c,J;C	c,L;C$1,N;C	c,W;C	c,f;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn15892(SB);A 48a,F
C	m+0(FP),k
A	40(k),k;V	k,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn16138(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),N;I$8,H,W;D	W,W;C$15,f;A	f,(N)(W);I$12,H,W;D	W,W;A(N)(W),W;V	W,a0
C	F,m+0(FP)
I$132,W,f;D	f,f;A(N)(f),H;I$128,W,f;D	f,f;A(N)(f),G;I$136,W,L;C	c,J;C$12,K;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;O	N,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn16139(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,K;A	K,80(F);C	·_consts+1048(SB),N;I	J<<2,N,N;D	N,N;A(L)(N),N;D	K,W;A	N,(L)(W);C$9742251,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn16140(SB)
C	m+0(FP),L
A	40(L),N;V	N,a0
Q(R)
a0:A	68a,F;A	F,80(L)
Q(R)

TEXT ·Fn16279(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$940,H,G;D	G,G;A(J)(G),K;I$272,K,K;D	K,K;A(J)(K),K;D	K,K;A(J)(K),L;V	L,a0;I$12,L,N;D	N,N;A(J)(N),N;A	N,(J)(K);a0:V	L,a1
C	F,m+0(FP)
C	G,48a;S	a2;a1:
Q(R)
a2:A	L,44a;I$8,L,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn16928(SB)
C	m+0(FP),F
A	40(F),J;O	J,a4;A	44a,H;C F,8a;A H,16a;M ·gcasmFwdFn16305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a4;C	32(F),J;C	48a,G;A(J)(G),K;I$272,K,K;D	K,K;A(J)(K),K;D	K,K;A(J)(K),L;V	L,a3;I$12,L,N;D	N,N;A(J)(N),N;A	N,(J)(K);a3:O	L,a2;S	a1;a4:
Q(R)

TEXT ·Fn16381(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;V	J,a0;V	K,a0;I$76,J,K;D	K,K;A(L)(K),N;I$1,N,W;A	W,(L)(K);P$0,N;Aj	a4;a0:
A	J,l1+12(FP)
V	G,a1;C$60,G;S	a2;a1:C$64,G;a2:
C	F,m+0(FP)
I	H,G,J;D	J,J;C	J,48a;A(L)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn19852(SB)
C	m+0(FP),J
A	40(J),G;V	G,a3;C	c,F
A F,r0+24(FP)
Q(R)
a3:C	32(J),H;C	48a,J
A	l1+12(FP),G
A	G,(H)(J);C$1,F
A F,r0+24(FP)
Q(R)
a4:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn16386(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$992,J,K;D	K,K;A(G)(K),K;I$9,K,K;P	K,H;AH	a1;P$9,H;AH	a0;AO$3,H,H;C$24110704,J;I	J,H,H;S	a2;a0:I$220,J,J;D	J,J;A(G)(J),J;I	H<<3,J,H;d$72,H,F
A F,r0+16(FP)
Q(R)
a1:C	c,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16393(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;I$16,H,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn16394(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a3;C	32(G),L
A	l0+8(FP),H
I$8,H,N;D	N,N;A(L)(N),N;V	N,a2;I$16,H,N;D	N,N;A(L)(N),K;I$8,H,J;I$12,H,L;C	G,F;C	L,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn16395(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A F,r0+16(FP)
Q(R)
a2:C$1,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16409(SB),$64-20
E
C m+0(FP),F
C l0+8(FP),H
j(F),z;s$128,H,J;u$0,J;C$76,J;C$12,G;AB	EQ,J,G,J;v	H,J,H;STP(F,H),8a;M ·gcasmFwdFn18804(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;C	J,F;C$28160824,H;C$10584,J;C F,8a;U(H,J),16a;M ·Fn19032(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	32(G),H;C	·_consts+1056(SB),J;Y(H)(J),H;P$0,F;AE	NE,J;s	H,J,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16414(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
A	H,l0+8(FP)
C	32(F),G;D	H,K;A(G)(K),K;V	K,a0;I$24,K,L;D	L,L;C$10587,N;A	N,(G)(L);a0:
C	F,m+0(FP)
C	K,H;C$10588,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),K
A	l0+8(FP),L
I$8,L,L;D	L,L;A(K)(L),H;C$9131380,J;C$678,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9131380,J;C$679,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn16421(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;O	H,a0;C	c,H;S	a4;a0:O	J,a1;C	c,H;S	a4;a1:O	G,a2;C	c,H;S	a4;a2:C	32(F),K;I$2312,H,L;D	L,L;A(K)(L),L;V	L,a3;D	J,J;A	L,(K)(J);I$2316,H,H;D	H,H;A(K)(H),H;D	G,J;A	H,(K)(J);a3:P$0,L;AE	NE,H;a4:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn16443(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,H;S	a4;a0:C	32(F),J;D	H,G;A(J)(G),G;V	G,a1;C	c,H;S	a4;a1:I$1896,H,H;D	H,H;A(J)(H),H;O	H,a2;C	c,H;S	a4;a2:I$672,H,H;D	H,H;A(J)(H),H;O	H,a3;C	c,H;S	a4;a3:I$112,H,G;D	G,G;A(J)(G),K;I$1,K,L;A	L,(J)(G);P$0,K;AB	GT,H,c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16465(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),J;D	H,G;A(J)(G),G;O	G,a0;I$1000,H,G;D	G,G;A(J)(G),G;O	G,a1;I$4,H,H;D	H,H;A(J)(H),H;V	H,a0;I$8,H,H;D	H,H;A(J)(H),H;V	H,a0;C	H,G;S	a1;a0:C	c,G;a1:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16477(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	G,G;A	c,(K)(G);I$720,H,H;D	H,H;A(K)(H),H;O	H,a0;C	c,H;S	a2;a0:I$12,H,L;D	L,L;A(K)(L),L;V	L,a1;D	J,J;A	L,(K)(J);I$16,H,H;D	H,H;A(K)(H),H;A	H,(K)(G);a1:P$0,L;AE	NE,H;a2:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn16544(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9134436,H;C$387,J;C$8418754,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$20,H;C$786690,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(F),K;I$216,H,L;D	L,L;A(K)(L),K;C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn16541(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn16587(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a3;a0:C	32(F),J;D	H,G;A(J)(G),J;V	J,a1;C	c,F;S	a3;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn16324(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;O	F,a2;C	c,F;S	a3;a2:C	32(J),H
A	l0+8(FP),J
I$12,J,G;D	G,G;A(H)(G),G;D	G,G;A(H)(G),G;I$36,J,J;D	J,J;P$65536,G;C$772,K;AB	EQ,K,G,G;A	G,(H)(J);C$1,F;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16588(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);d$4,N,W;D	W,W;A	H,(L)(W);d$8,N,W;D	W,W;A	J,(L)(W);d$8,N,K;C$9237189,J;C$10650,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18980(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:A	68a,H;A	H,80(L)
A F,r0+16(FP)
Q(R)

TEXT ·Fn16590(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);d$4,N,W;D	W,W;A	H,(L)(W);d$8,N,W;D	W,W;A	J,(L)(W);d$8,N,K;C$9283068,J;C$10652,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18980(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:A	68a,H;A	H,80(L);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16649(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	G,68a;d$16,G,G;A	G,80(F);C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn16317(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;O	F,a0;C	c,H;S	a3;a0:
A	l0+8(FP),H
I$1464,H,J;A	68a,L;d$4,L,K;C	G,F;C$64,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn16497(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:P$0,F;AE	NE,H;C	L,G;a3:A	68a,J;A	J,80(G);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16650(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	G,68a;d$16,G,G;A	G,80(F);C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn16317(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;O	F,a0;C	c,H;S	a3;a0:
A	l0+8(FP),H
I$1400,H,J;A	68a,L;d$4,L,K;C	G,F;C$64,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn16497(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:P$0,F;AE	NE,H;C	L,G;a3:A	68a,J;A	J,80(G);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16679(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$32,H,L;D	L,L;I$2784,H,W;D	W,W;I$2780,H,f;D	f,f;A(N)(f),f;t	56(F),(k,Z);A(N)(L),H;A(N)(W),K;u	Z,f;AH	a3;I	f<<4,k,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn16718(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$2684,H,N;D	N,N;A(W)(N),N;I$32,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn16790(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),J;D	H,G;A(J)(G),G;O	G,a0;I$2600,H,G;D	G,G;A(J)(G),G;O	G,a1;I$4,H,H;D	H,H;A(J)(H),H;V	H,a0;I$596,H,H;D	H,H;A(J)(H),H;V	H,a0;C	H,G;S	a1;a0:C	c,G;a1:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn16844(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$8,L,N;D	N,N;A(W)(N),N;V	N,a1;D	L,L;t	56(F),(f,k);A(W)(L),L;u	k,N;AH	a4;I	N<<4,f,N;t(N),(N,AA);C	Ty12(SB),W;u	W,N;l	a3
C	F,m+0(FP)
C(AA),N;C	K,G;C	L,K;M(N)
C	m+0(FP),L
A	40(L),N;V	N,a2
Q(R)
a1:C	F,L;a2:A	80(L),F;I$32,F,F;A	F,80(L)
Q(R)
a3:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn16866(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),G;I$8,J,J;D	J,J;A(G)(J),J;V	J,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9123752,H;C$1569,J;C$8821822,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
C$50,J;C$278,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),N
A	40(N),N;V	N,a1;a0:C	c,F
A F,r0+32(FP)
Q(R)
a1:C	c,F
A F,r0+32(FP)
Q(R)
a2:I$2616,H,H;D	H,H;C$2,J;A	J,(G)(H);C$1,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn16928(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$32,H,L;D	L,L;A(K)(L),H;C$9123273,J;C$109,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),L
I$36,L,L;D	L,L;A(K)(L),H;C$9123273,J;C$110,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9123273,J;C$111,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn16958(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C$24124156,F;S	a1;a0:C	G,F;a1:I$8,F,G;I$4,F,K;D	K,K;A(J)(K),K;V	K,a2;P	K,H;l	a0;a2:D	G,H;A(J)(H),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1698(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,K;A(G)(K),K;O	K,a0;C	c,K;S	a2;a0:D	K,K;A(G)(K),K;O	K,a1;C	c,K;S	a2;a1:D	K,K;A(G)(K),K;a2:V	K,a7;I$4,K,L;D	L,L;A(G)(L),L;P$5,L;l	a5
C	F,m+0(FP)
A	K,68a;I$32,K,L;D	L,L;A(G)(L),H;I$8,K,L;D	L,L;A(G)(L),J;I$16,K,G;D	G,G;C	G,80a;I$12,K,G;D	G,G;C	G,72a;C F,8a;U(H,J),16a;M ·gcasmFwdFn15112(SB);A 24a,F
C	m+0(FP),G
C	32(G),G;C	80a,K;A	F,(G)(K);C	72a,K;A	F,(G)(K);O	F,a3;A	68a,H;I$40,H,J;D	J,J;A	c,(G)(J);S	a4;a3:I$40,F,H;D	H,H;A(G)(H),H;A	68a,J;I$40,J,K;D	K,K;A	H,(G)(K);C	J,H;a4:C	H,K;a5:I$12,K,H;D	H,H;A(G)(H),H;V	H,a6;C	c,F;S	aa;a6:C	c,F;S	a8;a7:C	c,F;a8:
C F,r0+16(FP)
Q(R)
a9:C	J,F;aa:I$4,H,J;D	J,J;A(G)(J),J;I$24,H,H;D	H,H;P$1,J;AE	EQ,J;D	J,J;I	J,F,J;A(G)(H),H;O	H,a9;C	J,F;S	a8

TEXT ·Fn16995(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),N;s$256,N,N;I$4,J,W;D	W,W;A(K)(W),f;s$256,f,f;P	N,f;l	a3;D	H,f;A(K)(f),G;D	J,f;A(K)(f),f;d	f,G,f;O	f,a2;V	G,a1
C	F,m+0(FP)
C	L,80a;A	N,68a;C	W,72a;I$8,H,L;D	L,L;A(K)(L),H;I$8,J,L;D	L,L;A(K)(L),J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F;V	F,a0;A	68a,N;C	F,f;S	a2;a0:
C	m+0(FP),H
C	32(H),K;C	80a,L;A	68a,N;C	72a,W;a1:A(K)(L),H;A(K)(W),J;d	J,H,f;a2:C	c,H;d	f,H,H;P$0,N;AB	NE,H,f,F
A F,r0+16(FP)
Q(R)
a3:P$0,N;C$-1,H;C$1,J;AB	NE,H,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17058(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);d$4,k,Z;D	Z,Z;A	J,(f)(Z);d$4,k,J;C	K,N;C	L,W;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn17057(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;V	k,a0;C	c,F
A F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(f)
A F,r0+32(FP)
Q(R)

TEXT ·Fn17101(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),N;A	80(F),W;A	W,92a;d$16,W,f;A	f,80(F);d$4,W,f;D	f,f;C	f,96a;A	c,(N)(f);d$4,W,N;C	J,K;C	G,L;C	H,J;C	c,G;C	N,H;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn17100(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;V	W,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:C	32(N),H;C	96a,J;A(H)(J),H;A	92a,J;A	J,80(N);P$0,F;AB	NE,H,c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn17145(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;D	H,L;A(K)(L),L;D	J,N;A(K)(N),N;I$12,L,W;D	W,W;A(K)(W),G;I$12,N,W;D	W,W;A(K)(W),W;d	W,G,W;O	W,a1;O	G,a0;C	c,W;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$16,L,L;D	L,L;A(K)(L),H;I$16,N,L;D	L,L;A(K)(L),J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),K
C	32(K),L
A	l0+8(FP),H
A	l1+12(FP),J
C	F,W;C	K,F;C	L,K;a1:V	W,a2;C	W,H;S	ab;a2:I$4,H,G;D	G,G;A(K)(G),G;I$4,J,L;D	L,L;A(K)(L),L;v	L,G,N;O	N,a3;C	c,H;S	ab;a3:O	G,a4;C$-1,F;S	aa;a4:O	L,a5;C$-1,F;S	aa;a5:D	G,N;A(K)(N),N;D	L,W;A(K)(W),W;P	N,W;y	a6;C$-1,F;S	aa;a6:P$1,N;l	a7;I$4,G,H;D	H,H;A(K)(H),H;I$4,L,J;D	J,J;A(K)(J),J;d	J,H,H;S	ab;a7:P$5,N;l	a8;C	c,F;S	aa;a8:P$6,N;l	a9;I$4,G,G;D	G,G;A(K)(G),H;I$4,L,G;D	G,G;A(K)(G),J;C F,8a;U(H,J),16a;M ·Fn19073(SB);A 24a,F;C	F,H;S	ab;a9:I$4,G,G;D	G,G;A(K)(G),H;I$4,L,G;D	G,G;A(K)(G),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn17056(SB);A 24a,F;aa:C	F,H;ab:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17190(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$12,H;C$9119336,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;O	F,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(K),H;I$8,F,J;D	J,J;C$1,G;A	G,(H)(J);D	F,J;C	c,(H)(J)
A	l0+8(FP),J
I$40,J,K;D	K,K;A	F,(H)(K);I$20,J,J;D	J,J;A	G,(H)(J);C	G,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17253(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;AS$31,F,a3
C	m+0(FP),L
C	32(L),N
A	l0+8(FP),W
I$20,W,f;D	f,f;A(N)(f),f;O	f,a0;C	c,H;S	a1;a0:A	F,68a;I$40,W,W;D	W,W;A(N)(W),K
A	l1+12(FP),H
C	F,J;C$1,G;C	L,F;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a2;P$0,F;A	68a,H;AB	NE,H,c,H;a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17281(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$52,H;C$9119283,J;C$126,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;V	F,a0;C	32(K),H;I$24,F,J;D	J,J;C	c,(H)(J);I$16,F,J;D	J,J;C	c,(H)(J);I$8,F,J;D	J,J;C	c,(H)(J);D	F,J;C	c,(H)(J);I$48,F,J;D	J,J
A	l0+8(FP),G
A	G,(H)(J);a0:
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17282(SB),$80-12
E
C m+0(FP),F
j(F),z;C$52,H;C$9119283,J;C$126,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;V	F,a0;C	32(K),H;I$24,F,J;D	J,J;C	c,(H)(J);I$16,F,J;D	J,J;C	c,(H)(J);I$8,F,J;D	J,J;C	c,(H)(J);D	F,J;C	c,(H)(J);I$48,F,J;D	J,J;A	c,(H)(J);a0:
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn17284(SB),$80-12
E
C m+0(FP),F
j(F),z;C$52,H;C$9119283,J;C$126,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;V	F,a0;C	32(K),H;I$24,F,J;D	J,J;C	c,(H)(J);I$16,F,J;D	J,J;C	c,(H)(J);I$8,F,J;D	J,J;C	c,(H)(J);D	F,J;C	c,(H)(J);I$44,F,J;D	J,J;C$8,G;C	G,(H)(J);a0:
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn17329(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;AM$31,J,a0;C	c,H;S	a2;a0:C	32(F),G;r$5,J,$27,K;I$4,H,L;D	L,L;A(G)(L),L;P	K,L;Ah	a1;C	c,H;S	a2;a1:D	H,H;A(G)(H),H;I	K<<2,H,H;D	H,H;A(G)(H),H;D	H,H;A	J,J;s$31,J,J;Ac	J,H,H;s$1,H,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17336(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;P$1,K;l	a0;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;P	H,J;l	a0;C$1,H;S	a2;a0:V	J,a1;C	c,H;S	a2;a1:P$0,K;AE	EQ,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17338(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;D	H,L;A(G)(L),L;D	L,L;A(G)(L),L;P	L,J;l	a1;O	J,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$12,H,H;D	H,H;A(G)(H),H;P$0,H;AE	EQ,F
A F,r0+16(FP)
Q(R)
a1:v	K,J,H;P$0,H;AE	EQ,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17370(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn17286(SB)
C	m+0(FP),F
A	40(F),J;O	J,a6
A	l3+20(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn17288(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a6;O	F,a0;C	32(J),H;C	c,F;S	a2;a0:A	F,68a;C	F,H;C	J,F
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a6;O	F,a1;C	32(G),H;C	c,F;S	a2;a1:C	G,F
A	l0+8(FP),H
A	68a,J
A	l2+16(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17368(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a6;C	32(K),H;a2:
A	l3+20(FP),J
V	J,a7;I$36,J,G;D	G,G;A(H)(G),K;O	K,a5;I$24,J,G;D	G,G;A(H)(G),K;d$1,K,K;A	K,(H)(G);I$32,J,G;D	G,G;A(H)(G),L;I$20,J,N;D	N,N;A(H)(N),N;I	K<<2,N,K;D	K,K;A(H)(K),K;P	L,K;AH	a8;I$12,J,N;D	N,N;A(H)(N),W;I	K,W,f;d	L,f,f;A	f,(H)(N);d$1,W,N;s$15,N,N;d	K,L,W;AM$0,W,a4;d$1,W,W;V	N,a3;d$1,N,N;S	a4;a3:I$4,J,f;D	f,f;A(H)(f),k;I$320,k,k;D	k,k;A(H)(k),k;A	k,(H)(f);C$15,N;a4:I$1,K,f;P	f,L;l	aa;S	a8;a5:d$1,K,J;A	J,(H)(G);S	a7;a6:C	c,F
A F,r0+24(FP)
Q(R)
a7:
A F,r0+24(FP)
Q(R)
a8:I$40,J,J;D	J,J;A	c,(H)(J);A	K,(H)(G);S	a7;a9:d$2,W,W;C	L,N;aa:O	N,ab;I$4,J,L;D	L,L;A(H)(L),N;I$320,N,N;D	N,N;A(H)(N),N;A	N,(H)(L);C$15,L;S	ac;ab:d$1,N,L;ac:V	L,ad;d$1,L,L;S	ae;ad:I$4,J,N;D	N,N;A(H)(N),f;I$320,f,f;D	f,f;A(H)(f),f;A	f,(H)(N);C$15,L;ae:P$2,W;l	a9;S	a8

TEXT ·Fn17373(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$20,J,H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$40,J,H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K
A	l0+8(FP),H
I$72,H,L;D	L,L;Y(K)(L),K;AM$0,K,a1;C$9121342,J;C$257,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn17430(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;P$3,H;l	a0
C	F,m+0(FP)
C	32(F),G;D	J,J;A(G)(J),J;A	J,52a;I$32,J,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	52a,G;I$28,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn20024(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	52a,G;I$36,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	52a,G;I$40,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;a0:C$1,F
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn17552(SB),$112-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
j(F),z;C	N,H;C	L,J;C	W,G;C	f,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17983(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;V	F,a2;A	F,100a
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	F,N;C	L,F;C	N,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn17551(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;O	W,a0;A	F,96a;C	32(N),J;A	100a,G;I$12,G,G;D	G,G;A(J)(G),H;C	N,F;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+40(FP)
Q(R)
a1:A	96a,F
A F,r0+40(FP)
Q(R)
a2:C$-1,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn17555(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),K;V	K,a2;P$1,K;y	a0;C$-1,F;S	a1;a0:I$4,H,K;D	K,K;A(G)(K),H;C F,8a;U(H,J),16a;M ·gcasmFwdFn17537(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a3;a1:
A F,r0+16(FP)
Q(R)
a2:I$4,H,K;D	K,K;A(G)(K),H;C F,8a;U(H,J),16a;M ·gcasmFwdFn17536(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:
A F,r0+16(FP)
Q(R)

TEXT ·Fn17577(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(F),J;I$24,H,G;D	G,G;A	c,(J)(G);I$16,H,G;D	G,G;C	c,(J)(G);I$8,H,G;D	G,G;C	c,(J)(G);I$4,H,G;D	G,G;C$24147664,K;A	K,(J)(G);D	H,H;C$27910572,G;A	G,(J)(H);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17621(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;D	H,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn20024(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn20024(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),K
A	l0+8(FP),L
I$28,L,L;D	L,L;A(K)(L),H;C$9119162,J;C$64,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9119162,J;C$65,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn17624(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;V	G,a0;C	c,H;S	a2;a0:I$40,H,G;D	G,G;Y(J)(G),G;P$4,G;y	a1;C	c,H;S	a2;a1:I$41,H,H;D	H,H;Y(J)(H),H;P$1,H;C$668,J;AB	EQ,J,c,J;P$3,H;C$794,H;AB	EQ,H,J,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17661(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$40,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$68,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$72,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F
A	l0+8(FP),H
I$52,H,J;D	J,J;C	c,(F)(J);I$44,H,J;D	J,J;C	c,(F)(J);I$60,H,H;D	H,H;C$-4294967296,J;C	J,(F)(H)
Q(R)

TEXT ·Fn17686(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;I$40,H,N;D	N,N;A(L)(N),L;C	J,H;C	G,J;C	L,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17658(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;O	F,a2;A	F,68a;C	L,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9127586,H;C$929,J;C$8437772,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C$16,H;C$165,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
A F,r0+24(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn17691(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;O	K,a0;C	c,L;S	a1;a0:C	32(F),L;I$48,K,N;D	N,N;A(L)(N),L;a1:
C	F,m+0(FP)
C	L,H;C	c,J;C$24166900,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17754(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a3;A	F,100a;C	F,H
A	l0+8(FP),J
A	l1+12(FP),G
A	l3+20(FP),L
C	K,F
A	l2+16(FP),K
C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn17768(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;O	W,a2;O	F,a4;C	N,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn17755(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:A	100a,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn17715(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;C$8501600,G;S	a2;a0:C$1,F
A F,r0+16(FP)
Q(R)
a1:A	76a,K;I$1,K,H;A	68a,K;I$1,K,K;C	J,F;C	G,J;C	K,G;a2:A	H,76a;A	G,68a;D	H,G;C	G,80a;j(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,64a
C	m+0(FP),F
C	32(F),J;A	68a,G;D	G,G;j(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	64a,K;P	K,F;l	a3;C	80a,L;Y(G)(L),L;O	L,a1;C	K,F;S	a4;a3:C	F,H;C	K,F;C	H,K;a4:P	K,F;y	a5
A	l0+8(FP),F
C$8873764,H;S	a7;a5:C	·_consts+1072(SB),H;A(G)(H),F
A F,r0+16(FP)
Q(R)
a6:A	72a,K;I$1,K,F;A	60a,K;I$1,K,H;a7:A	F,72a;A	H,60a;D	F,K;C	K,80a;j(G)(K),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,56a
C	m+0(FP),F
C	32(F),J;A	60a,G;D	G,G;j(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	56a,K;P	K,F;l	a8;C	80a,L;Y(G)(L),L;O	L,a6;C	K,F;S	a9;a8:C	F,H;C	K,F;C	H,K;a9:P	K,F;y	aa;C$-1,F
A F,r0+16(FP)
Q(R)
aa:C	·_consts+1064(SB),H;A(G)(H),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn17746(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;O	H,a0;C	c,F;S	a3;a0:C	32(F),N;I$12,H,W;D	W,W;A(N)(W),W;O	W,a1;C	c,F;S	a3;a1:I$8,H,f;D	f,f;A(N)(f),H;O	H,a2;C	c,F;S	a3;a2:
C	F,m+0(FP)
C	G,K;C	c,L;C	J,G;C	W,J;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn17795(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;O	N,a4;a3:
A F,r0+24(FP)
Q(R)
a4:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn1776(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),L;I$20,J,N;D	N,N;A(L)(N),K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn1777(SB)
C	m+0(FP),F
A	40(F),L;O	L,a3
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn15435(SB)
C	m+0(FP),F
A	40(F),G;O	G,a3
A	l2+16(FP),G
A	l1+12(FP),K
P	K,G;y	a0;C	32(F),L;S	a2;a0:
Q(R)
a1:C	32(F),L;a2:I$24,K,G;D	G,G;A(L)(G),J;A	J,68a
A	l0+8(FP),H
C F,8a;U(H,J),16a;M ·gcasmFwdFn15435(SB)
C	m+0(FP),F
A	40(F),G;O	G,a3
A	l2+16(FP),G
A	68a,K;P	K,G;l	a1;S	a0;a3:
Q(R)

TEXT ·Fn17761(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$104,H,L;D	L,L;A(K)(L),L;I$108,H,N;D	N,N;A(K)(N),J;D	H,N;A(K)(N),G;C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17754(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;V	F,a1;A	F,68a;C	F,H
A	l0+8(FP),J
C	K,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn17758(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;O	F,a2;C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17755(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1788(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$12,H,H;D	H,H;A(G)(H),H;O	H,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:I$4,H,K;D	K,K;A(G)(K),K;P	K,J;y	a1;I$24,H,H;D	H,H;A(G)(H),H;O	H,a0;a1:AE	EQ,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1795(SB),$80-12
E
C m+0(FP),F
j(F),z;C F,8a;M ·gcasmFwdFn11442(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0;A	F,68a;C	32(H),L;I$8,F,N;D	N,N;C	c,(L)(N);I$4,F,N;D	N,N;C$1220,W;A	W,(L)(N);D	F,N;C$1221,W;A	W,(L)(N);I$16,F,L;C	H,F;C	L,H;C	c,J;C$501,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),N;V	N,a1;a0:C	c,F
A F,r0+8(FP)
Q(R)
a1:C	32(L),H;A	68a,F;I$72,F,J;D	J,J;A	c,(H)(J)
A F,r0+8(FP)
Q(R)

TEXT ·Fn17982(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;AS$10,K,a0;I$12,H,J;D	J,J;C	J,48a;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G;C	48a,K;A	c,(G)(K)
A	l0+8(FP),H
a0:C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn17980(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1
A	l0+8(FP),H
C$24,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn18000(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a1
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;AS$10,K,a0;I$12,H,J;D	J,J;C	J,64a;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),G;C	64a,K;A	c,(G)(K)
A	l0+8(FP),H
a0:C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn17980(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l0+8(FP),H
C$24,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l0+8(FP),H
A	l1+12(FP),J
a1:C F,8a;U(H,J),16a;M ·gcasmFwdFn17999(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:
A F,r0+16(FP)
Q(R)

TEXT ·Fn18007(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),H
A	l1+12(FP),J
D	J,J;A(H)(J),G;AY$1,G;y	a0;V	F,a0;D	F,F;A(H)(F),F;P	G,F;C$-1,K;AB	NE,K,F,K;P$0,G;AB	NE,K,F,F;A	F,(H)(J);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn18050(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C$2,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),H
A	l1+12(FP),J
D	J,J;A(H)(J),G;AY$1,G;y	a0;V	F,a0;D	F,F;A(H)(F),F;P	G,F;C$-1,K;AB	NE,K,F,K;P$0,G;AB	NE,K,F,F;A	F,(H)(J);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn18119(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;Y(G)(K),L;AS$0,L,a0
C	F,m+0(FP)
C	K,64a;v$1,L,L;j	L,(G)(K);D	J,K;A(G)(K),G;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn19448(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;P$0,F;Aj	a0;C	32(G),F;C	64a,H;Y(F)(H),J;s$254,J,J;j	J,(F)(H);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn18156(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;V	J,a0
A	J,l1+12(FP)
I$68,H,J;D	J,J;C	J,48a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),K;C	48a,J
A	l1+12(FP),G
A	G,(K)(J)
A	l0+8(FP),H
A	l2+16(FP),G
a0:V	G,a1;I$72,H,J;D	J,J;C	J,48a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17305(SB)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),K;C	48a,H
A	l2+16(FP),J
A	J,(K)(H)
A	l0+8(FP),H
a1:I$108,H,H;D	H,H;A(K)(H),J;I$1,J,J;A	J,(K)(H);C$1,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn18229(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;V	J,a0
A	J,l1+12(FP)
I$64,H,J;D	J,J;C	J,48a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),K;C	48a,J
A	l1+12(FP),G
A	G,(K)(J)
A	l0+8(FP),H
A	l2+16(FP),G
a0:V	G,a1;I$68,H,J;D	J,J;C	J,48a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),K;C	48a,H
A	l2+16(FP),J
A	J,(K)(H)
A	l0+8(FP),H
a1:I$104,H,H;D	H,H;A(K)(H),J;I$1,J,J;A	J,(K)(H);C$1,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn18230(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;V	G,a4;I$12,H,H;D	H,H;A(J)(H),H;V	H,a3;I$4,G,K;D	K,K;A(J)(K),K;I$16,G,L;D	L,L;Y(J)(L),L;d$1,K,N;AM$2,L,a1;I$8,G,L;D	L,L;A(J)(L),L;P$0,L;Aj	a0;D	G,G;A(J)(G),G;C	c,F;C	c,W;S	ap;a0:C	c,F;S	an;a1:O	K,a2;C	c,G;S	a6;a2:D	G,G;A(J)(G),G;I	N<<2,G,G;D	G,G;A(J)(G),G;r$16,G,$16,K;P$0,K;C$16,L;AB	NE,L,c,W;AB	NE,K,G,K;r$8,K,$24,f;P$0,f;C$8,k;AB	NE,k,c,Z;AB	NE,f,K,K;r$4,K,$28,f;P$0,f;C$4,T;AB	NE,T,c,X;AB	NE,f,K,K;r$2,K,$30,f;P$0,f;C$2,g;AB	NE,g,c,n;AB	NE,f,K,K;P$0,G;AE	NE,G;v	N<<5,G,G;v	W,G,G;v	Z,G,G;v	X,G,G;v	n,G,G;P$1,K;AE	HI,K;I	K,G,G;S	a6;a3:C$-1,F;S	a5;a4:C$-1,F;a5:
A F,r0+16(FP)
Q(R)
a6:I$4,H,K;D	K,K;A(J)(K),K;I$16,H,L;D	L,L;Y(J)(L),L;d$1,K,N;AM$2,L,a8;I$8,H,L;D	L,L;A(J)(L),L;P$0,L;Aj	a7;D	H,H;A(J)(H),H;C	c,F;C	c,W;S	ak;a7:C	c,F;S	ai;a8:O	K,a9;C	c,H;S	aa;a9:D	H,H;A(J)(H),H;I	N<<2,H,H;D	H,H;A(J)(H),H;r$16,H,$16,J;P$0,J;C$16,K;AB	NE,K,c,K;AB	NE,J,H,J;r$8,J,$24,L;P$0,L;C$8,W;AB	NE,W,c,W;AB	NE,L,J,J;r$4,J,$28,L;P$0,L;C$4,f;AB	NE,f,c,f;AB	NE,L,J,J;r$2,J,$30,L;P$0,L;C$2,k;AB	NE,k,c,k;AB	NE,L,J,J;P$0,H;AE	NE,H;v	N<<5,H,H;v	K,H,H;v	W,H,H;v	f,H,H;v	k,H,H;P$1,J;AE	HI,J;I	J,H,H;aa:C$15359,J;P	J,G;Aj	ab;C$256,F;S	ag;ab:C$7679,J;P	J,G;Aj	ac;C$192,F;S	ag;ac:P$3071,G;Aj	ad;C$128,F;S	ag;ad:P$2047,G;Aj	ae;C$112,F;S	ag;ae:P$1024,G;AL	af;C	c,F;S	a5;af:C$80,F;ag:AY$1,H;y	a5;P$160,H;AL	ah;C	c,F;S	a5;ah:r$1,H,$31,H;P	H,F;AB	HI,H,F,F;S	a5;ai:P$0,K;AB	NE,F,c,H;S	aa;aj:d$1,L,L;I$4,H,H;d$1,N,N;C	T,F;ak:D	H,f;A(J)(f),f;r$16,f,$16,k;P$0,N;C$-1,Z;AB	NE,F,Z,T;P$0,k;AB	NE,k,f,X;r$8,X,$24,g;P$0,g;AB	NE,g,X,X;r$4,X,$28,n;P$0,n;AB	NE,n,X,X;r$2,X,$30,q;P$0,q;AB	NE,q,X,X;P$0,k;V	N,al;C	c,f;S	am;al:C$16,k;AB	NE,k,c,AC;P$0,g;C$8,g;AB	NE,g,c,AJ;P$0,n;C$4,n;AB	NE,n,c,AN;P$0,q;C$2,q;AB	NE,q,c,AT;P$0,f;AE	NE,f;v	f,AC,f;v	f,AJ,f;v	f,AN,f;v	f,AT,f;P$1,X;AE	HI,X;I	X,f,f;am:MVN	T,k;s$32,k,k;I	W,k,W;I	W,f,W;P$1,L;l	aj;C	W,F;S	ai;an:P$0,K;AB	NE,F,c,G;S	a6;ao:d$1,L,L;I$4,G,G;d$1,N,N;C	T,F;ap:D	G,f;A(J)(f),f;r$16,f,$16,k;P$0,N;C$-1,Z;AB	NE,F,Z,T;P$0,k;AB	NE,k,f,X;r$8,X,$24,g;P$0,g;AB	NE,g,X,X;r$4,X,$28,n;P$0,n;AB	NE,n,X,X;r$2,X,$30,q;P$0,q;AB	NE,q,X,X;P$0,k;V	N,aq;C	c,f;S	ar;aq:C$16,k;AB	NE,k,c,AC;P$0,g;C$8,g;AB	NE,g,c,AJ;P$0,n;C$4,n;AB	NE,n,c,AN;P$0,q;C$2,q;AB	NE,q,c,AT;P$0,f;AE	NE,f;v	f,AC,f;v	f,AJ,f;v	f,AN,f;v	f,AT,f;P$1,X;AE	HI,X;I	X,f,f;ar:MVN	T,k;s$32,k,k;I	W,k,W;I	W,f,W;P$1,L;l	ao;C	W,F;S	an

TEXT ·Fn1827(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;V	K,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
Q(R)
a0:
A	J,l1+12(FP)
I$16,H,J;D	J,J;A(G)(J),J;A	J,52a;d$80,J,H;C F,8a;A H,16a;M ·gcasmFwdFn1813(SB)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:C	32(J),F;A	52a,H;d$56,H,H;D	H,H;D(F)(H),H
A	l1+12(FP),J
I$8,J,G;D	G,G;C$4,K;A	K,(F)(G);D	J,J;C	H,(F)(J)
Q(R)

TEXT ·Fn18282(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$12,J,L;D	L,L;A(K)(L),L;I$8,L,L;D	L,L;I$12,H,N;D	N,N;A(K)(N),N;I$8,N,N;D	N,N;A(K)(L),J;A(K)(N),H;O	H,a0;C$-2,H;S	a2;a0:O	J,a1;C$-2,H;S	a2;a1:
C	F,m+0(FP)
C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17771(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a3;P$0,F;AE	EQ,H;a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn18288(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$12,H,G;D	G,G;A(J)(G),H;I$16,H,G;D	G,G;A(J)(G),J;O	J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9128758,H;C$418,J;C$8810106,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$16,H;C$125,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a0:C F,8a;A H,16a;M ·gcasmFwdFn17734(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn1830(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$48,H,G;D	G,G;A(J)(G),J;A	J,52a;d$80,J,H;C F,8a;A H,16a;M ·gcasmFwdFn1813(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H
A	l0+8(FP),J
I$80,J,J;D	J,J;A	52a,G;d$60,G,K;D	K,K;d$72,G,L;D	L,L;Y(H)(L),L;A(H)(J),N;A(H)(K),K;AM$2,L,a0;P	N,K;Ag	a2;d$64,G,L;D	L,L;A(H)(L),L;I	N<<4,L,L;I$8,L,L;S	a7;a0:P	N,K;Ag	a2;d$64,G,L;D	L,L;A(H)(L),L;I	N<<5,L,L;I$8,L,L;S	a4;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	N,(H)(J);d$60,G,J;D	J,J;A(H)(J),H;P	H,N;CSETM	HS,F
A F,r0+16(FP)
Q(R)
a3:I$32,L,L;a4:D	L,W;Y(H)(W),W;O	W,a2;I$1,N,N;P	N,K;l	a3;a5:C	K,N;S	a2;a6:I$16,L,L;a7:D	L,W;Y(H)(W),W;O	W,a2;I$1,N,N;P	N,K;l	a6;S	a5

TEXT ·Fn18358(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;P$1034,H;l	a0;C$32,F;S	a2;a0:P$1035,H;y	a3;P$1087,H;l	a1;C$32,F;S	a2;a1:C$57,F;a2:
A F,r0+16(FP)
Q(R)
a3:C$56,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn18359(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;P$1034,H;l	a0;C$253,F;S	a2;a0:P$1035,H;y	a3;P$1087,H;l	a1;C$253,F;S	a2;a1:C$456,F;a2:
A F,r0+16(FP)
Q(R)
a3:C$448,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn18442(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a6;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$40,H,K;D	K,K;A(L)(K),K;O	K,a1;C$1,H;S	a2;a1:t	56(F),(L,N);u	N,K;AH	a5;I	K<<4,L,K;t(K),(K,AA);C	Ty6(SB),H;u	H,K;l	a4
C	F,m+0(FP)
C(AA),K;C	J,H;C	G,J;M(K)
C	m+0(FP),G
A	40(G),K;O	K,a3;C	F,H;C	G,F;a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AG$0;S	a6

TEXT ·Fn18444(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a6;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$108,H,L;D	L,L;A(N)(L),L;O	L,a1;C	c,H;S	a2;a1:t	56(F),(N,W);u	W,L;AH	a5;I	L<<4,N,L;t(L),(L,AA);C	Ty4(SB),H;u	H,L;l	a4
C	F,m+0(FP)
C(AA),L;C	J,H;C	G,J;C	K,G;M(L)
C	m+0(FP),K
A	40(K),L;O	L,a3;C	F,H;C	K,F;a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	L,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AG$0;S	a6

TEXT ·Fn18463(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$4,H,K;D	K,K;D	H,N;A(L)(N),N;I$36,N,N;D	N,N;A(L)(N),N;t	56(F),(W,f);A(L)(K),H;u	f,N;AH	a3;I	N<<4,W,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn18493(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn18585(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;P$408,F;y	a0;C	J,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9119184,H;C$79,J;C$8481629,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$6,H;C$142,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn18580(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn18581(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),J;P$116,J;y	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9133819,H;C$836,J;C$8481697,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$6,H;C$129,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a0:C F,8a;A H,16a;M ·gcasmFwdFn18580(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn18614(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),G;P$2,G;y	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9126013,H;C$203,J;C$8764946,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$6,H;C$151,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C$-1,F
A F,r0+16(FP)
Q(R)
a0:C F,8a;U(H,J),16a;M ·gcasmFwdFn18612(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn18615(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),G;P$4,G;y	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9126013,H;C$212,J;C$8764677,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$6,H;C$151,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C$-1,F
A F,r0+16(FP)
Q(R)
a0:C F,8a;U(H,J),16a;M ·gcasmFwdFn18612(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn18749(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$4,H,G;D	G,G;I$20,H,L;D	L,L;I$16,H,N;D	N,N;A(K)(N),N;I$8,N,N;D	N,N;A(K)(N),N;t	56(F),(W,f);A(K)(G),H;A(K)(L),J;u	f,N;AH	a3;I	N<<4,W,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn18840(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;I$1,F,H;A	H,84a
C	m+0(FP),F
A	l1+12(FP),J
A	l2+16(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a1;C	c,F;S	a2;a1:A	76a,K;AY$1,K;y	a2;A	F,80a;C	F,H;A	84a,G;C	J,F
A	l0+8(FP),J
C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	80a,F;a2:
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn18843(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
O	H,a0;C	c,F;S	a3;a0:C$2147483646,L;P	L,J;Ag	a1;C	c,F;S	a3;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C	G,J;C	K,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a4;O	F,a2;C	c,F;S	a3;a2:
A	l1+12(FP),H
V	H,a3;A	F,68a
A	l0+8(FP),J
C	H,G;C	F,H;C	K,F;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	68a,F;a3:
A F,r0+24(FP)
Q(R)
a4:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn18876(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$20,H,L;D	L,L;A(K)(L),N;V	N,a0
C	F,m+0(FP)
C	L,80a;S	a2;a0:A	c,(K)(L)
Q(R)
a1:C	H,N;a2:D	N,L;A(K)(L),K;A	K,76a;C	N,H;C$9122434,J;C$533,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	76a,H;O	H,a1;C	80a,L;S	a0;a3:
Q(R)

TEXT ·Fn18918(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;V	G,a0;O	K,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
C	F,K;a0:I$16,H,F;D	F,F;C$-1,N;A	N,(L)(F);I$12,H,F;D	F,F;A	K,(L)(F);I$8,H,F;D	F,F;A	G,(L)(F);I$4,H,F;D	F,F;C$4,G;A	G,(L)(F);D	H,F;A	J,(L)(F)
Q(R)

TEXT ·Fn18953(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C	c,G;S	a1;a0:C	32(F),G;I$40,H,K;D	K,K;A(G)(K),G;a1:
C	F,m+0(FP)
C	G,H;C$18,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2;V	F,a5;C	32(G),K
A	l0+8(FP),L
I$100,L,L;D	L,L;A(K)(L),H;D	F,L;A(K)(L),L;P	H,L;y	a4;I$40,F,L;D	L,L;A(K)(L),K;t	56(G),(L,N);u	N,K;AH	a7;I	K<<4,L,K;t(K),(F,AA);C	Ty6(SB),K;u	K,F;l	a6;C(AA),K;C	G,F
A	l1+12(FP),J
M(K)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:
Q(R)
a3:
Q(R)
a4:
Q(R)
a5:
Q(R)
a6:C	K,H;C	Ty2(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AG$0

TEXT ·Fn18966(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),L;I$1,L,L;A	L,(G)(K);I$104,H,K;D	K,K;Y(G)(K),G;AM$0,G,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	L,68a;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18952(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;V	F,a0;A	68a,L;S	a3;a0:C	G,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	c,L;a3:C	L,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19011(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C$12,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a6;C	32(G),H
A	l1+12(FP),J
V	J,a2;V	F,a0;D	F,G;A(H)(G),G;S	a1;a0:C	c,G;a1:D	J,J;A	G,(H)(J);a2:
A	l2+16(FP),J
V	J,a5;V	F,a3;I$4,F,F;D	F,F;A(H)(F),F;S	a4;a3:C	c,F;a4:D	J,J;A	F,(H)(J);a5:
Q(R)
a6:
Q(R)

TEXT ·Fn19032(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a6;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),K;O	K,a2;t	56(F),(K,L);A	J,N;u	L,N;AH	a5;I	N<<4,K,K;t(K),(K,AA);C	Ty13(SB),H;u	H,K;l	a4
C	F,m+0(FP)
C	G,32a;C(AA),H;M(H)
C	m+0(FP),H
A	40(H),J;O	J,a1;C	32(H),J;C	32a,G;C$1,F;A	F,(J)(G);S	a3;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	F,H;C$1,F;a3:A	80(H),J;I$32,J,J;A	J,80(H)
A F,r0+16(FP)
Q(R)
a4:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AG$0;S	a6

TEXT ·Fn19036(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;D	H,H;A(F)(H),J;P$255,J;AU	a0;C$257,G;A	G,(F)(H);C	·_consts+1080(SB),H;I	J<<3,H,H;D	H,H;A	c,(F)(H);C	·_consts+1088(SB),H;I	J<<3,H,H;D	H,H;j	c,(F)(H);a0:
Q(R)

TEXT ·Fn19054(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;I$8,L,N;D	N,N;A(K)(N),W;d$1,W,f;A	f,(K)(N);P$1,W;l	a0
A	H,l0+8(FP)
C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn17014(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
a0:C$9122570,J;C$226,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1
Q(R)
a1:
Q(R)

TEXT ·Fn19073(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$12,H,K;D	K,K;A(G)(K),K;I$12,J,L;D	L,L;A(G)(L),L;d	L,K,L;O	L,a1;V	K,a0;I$16,H,H;D	H,H;I$16,J,J;D	J,J;A(G)(H),H;A(G)(J),J;S	a3;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	L,F
A F,r0+16(FP)
Q(R)
a2:d$1,K,K;I$1,H,H;I$1,J,J;a3:D	H,L;Y(G)(L),L;D	J,N;Y(G)(N),N;P	L,N;l	a4;P$1,K;l	a2;C	c,H;S	a5;a4:d	N,L,H;a5:C	H,L;S	a1

TEXT ·Fn19078(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;D	J,J;A(G)(J),J;I$4,J,K;D	K,K;A(G)(H),H;A(G)(K),K;V	K,a0;I$4,H,L;D	L,L;A(G)(L),L;d	K,L,K;O	K,a1;a0:I$8,H,H;D	H,H;A(G)(H),H;I$8,J,J;D	J,J;A(G)(J),J;d	J,H,K;a1:C	K,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19107(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;V	K,a3;C	32(F),F;V	J,a0;D	K,L;A(F)(L),L;D	J,J;A	L,(F)(J);a0:V	H,a1;D	H,H;I$8,K,J;A	J,(F)(H);a1:V	G,a2;D	G,H;I$40,K,J;A	J,(F)(H);a2:
Q(R)
a3:
Q(R)

TEXT ·Fn19143(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),K;I$8,H,L;D	L,L;A(K)(L),N;V	N,a0
A	H,l0+8(FP)
C	L,64a;I$28,N,L;D	L,L;A(K)(L),H;C$9125285,J;C$35,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),G;C	64a,K;A(G)(K),K;I$28,K,K;D	K,K;A	c,(G)(K)
A	l0+8(FP),H
a0:C$24338312,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn17094(SB)
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn1918(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;Y(J)(G),G;P$8,G;l	a2;D	H,H;A(J)(H),H;I$16,H,H;D	H,H;A(J)(H),H;C	·_consts+40(SB),G;A(J)(G),G;P	H,G;y	a1;I$16,G,K;D	K,K;Y(J)(K),K;AM$0,K,a3;I$312,H,K;D	K,K;A(J)(K),K;V	K,a0;I$328,H,H;D	H,H;A(J)(H),H;d$1,K,K;S	a6;a0:C	c,K;S	a4;a1:C$1,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:I$8,H,H;D	H,H;A(J)(H),H;P	G,H;AE	EQ,K;y	a4;O	H,a3;a4:C	K,F
A F,r0+16(FP)
Q(R)
a5:I$4,H,H;d$1,K,K;a6:D	H,L;A(J)(L),L;P	G,L;AE	EQ,L;y	a7;O	K,a5;C	L,K;S	a4;a7:C	L,K;S	a4

TEXT ·Fn19202(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$20,H,G;D	G,G;A(J)(G),K;O	K,a0;C	c,H;S	a5;a0:
C	F,m+0(FP)
C	G,64a;I$16,H,G;D	G,G;C	G,56a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),G;P$22,F;y	a4;C	56a,K;A(G)(K),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:P$24,F;y	a3;C	c,H;S	a5;a3:C	32(J),G;a4:C	64a,H;A(G)(H),H;I$8,H,H;D	H,H;A(G)(H),H;a5:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn1921(SB),$80-12
E
C m+0(FP),F
j(F),z;C$1,H;C$48,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;A	F,68a;C	G,F;C$8,H;STP(F,H),8a;M ·gcasmFwdFn1910(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:C	c,F
A F,r0+8(FP)
Q(R)
a1:C	32(J),H;A	68a,J;I$16,J,G;D	G,G;C	c,(H)(G);I$8,J,G;D	G,G;C$8,K;C	K,(H)(G);D	J,G;A	F,(H)(G);I$24,J,G;D	G,G;C	c,(H)(G);I$32,J,G;D	G,G;C	c,(H)(G);C	J,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn19289(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	c,H;C$5,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a3;O	F,a0;C	c,F;S	a1;a0:C	c,H;C	F,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn19283(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a3;a1:O	F,a2;C	c,F;S	a4;a2:C	F,H
A	l0+8(FP),J
C	c,K;C	c,L;C	c,N;C	G,F
A	l1+12(FP),G
C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn19266(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;V	W,a4;a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:
A F,r0+16(FP)
Q(R)

TEXT ·Fn19362(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$12,K,N;D	N,N;A(W)(N),N;I$4,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn19363(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$12,K,N;D	N,N;A(W)(N),N;I$12,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn19364(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$12,K,N;D	N,N;A(W)(N),N;I$16,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn19365(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$12,K,N;D	N,N;A(W)(N),N;I$8,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn19386(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a2;a0:C	32(F),W;I$60,H,f;D	f,f;A(W)(f),W;P$912,W;AE	NE,f;P$6,W;AE	NE,W;AR	W,f;y	a1;C$-1,F;S	a2;a1:
C	F,m+0(FP)
C$-1,G;C$4097,K;C	J,L;C	c,N;C	G,J;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn18636(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;O	W,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19387(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a2;a0:C	32(F),W;I$60,H,f;D	f,f;A(W)(f),W;P$912,W;AE	NE,f;P$6,W;AE	NE,W;AR	W,f;y	a1;C$-1,F;S	a2;a1:
C	F,m+0(FP)
C$-1,G;C$4102,K;C	c,L;C	J,N;C	G,J;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn18636(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;O	W,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19389(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a2;a0:C	32(F),W;I$60,H,f;D	f,f;A(W)(f),W;P$912,W;AE	NE,f;P$6,W;AE	NE,W;AR	W,f;y	a1;C$-1,F;S	a2;a1:
C	F,m+0(FP)
C$51184,G;C$4101,K;C	c,L;C	J,N;C$-1,J;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn18636(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;O	W,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19390(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a2;a0:C	32(F),W;I$60,H,f;D	f,f;A(W)(f),W;P$912,W;AE	NE,f;P$6,W;AE	NE,W;AR	W,f;y	a1;C$-1,F;S	a2;a1:
C	F,m+0(FP)
C$51184,G;C$4104,K;C	c,L;C	J,N;C$-1,J;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn18636(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;O	W,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19391(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C$-1,F;S	a2;a0:C	32(F),W;I$60,H,f;D	f,f;A(W)(f),W;P$912,W;AE	NE,f;P$6,W;AE	NE,W;AR	W,f;y	a1;C$-1,F;S	a2;a1:
C	F,m+0(FP)
C$49648,G;C$4098,K;C	J,L;C	c,N;C$-1,J;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn18636(SB);A 40a,F
C	m+0(FP),W
A	40(W),W;O	W,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19411(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(F),J;C	·_consts+1096(SB),G;A(J)(G),G;I$16,H,K;D	K,K;A	G,(J)(K);C	·_consts+1104(SB),G;C(J)(G),G;I$8,H,K;D	K,K;C	G,(J)(K);C	·_consts+1112(SB),G;C(J)(G),G;D	H,H;C	G,(J)(H);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19429(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
P$672,H;y	a2;P$673,H;y	a1;P$674,H;l	a0;C$53,F
A F,r0+16(FP)
Q(R)
a0:P$64,H;C$-1,H;C$51,J;AB	NE,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$54,F
A F,r0+16(FP)
Q(R)
a2:C$52,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19494(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
I$36,H,G;C	H,J;C$14,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18789(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),L
D	L,L;C	L,64a;A(K)(L),H;C$9133983,J;C$637,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;C	64a,L;A	c,(K)(L)
A	l0+8(FP),H
C$9133983,J;C$639,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn19501(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$12,H,K;D	K,K;A(G)(K),K;A	K,68a;I$4,K,L;D	L,L;A(G)(L),H;V	H,a0;I$24,H,L;D	L,L;C$11952,N;A	N,(G)(L);a0:
C	F,m+0(FP)
C$11953,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),J;A	68a,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17401(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	68a,G;I$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19031(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	68a,H;C$9124096,J;C$163,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn19502(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,L;A(K)(L),H;C$9124096,J;C$151,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),G
A	l0+8(FP),K
I$8,K,L;D	L,L;A(G)(L),H;V	H,a0;I$24,H,L;D	L,L;C$11954,N;A	N,(G)(L);a0:C$11955,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1
A	l0+8(FP),H
C$9124096,J;C$153,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn19515(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,L;A(K)(L),H;C$9131357,J;C$118,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),L
I$8,L,L;D	L,L;A(K)(L),H;C$9131357,J;C$119,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9131357,J;C$120,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn19527(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
j(F),z;V	H,a0;C	32(F),F;I$28,H,N;D	N,N;A	c,(F)(N);I$20,H,N;D	N,N;C	c,(F)(N);I$16,H,N;D	N,N;A	c,(F)(N);I$12,H,N;D	N,N;A	K,(F)(N);I$8,H,K;D	K,K;A	G,(F)(K);I$4,H,G;D	G,G;A	J,(F)(G);D	H,H;A	L,(F)(H);a0:
Q(R)

TEXT ·Fn19632(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;D	H,L;A(K)(L),G;V	J,a1;V	G,a0
A	J,l1+12(FP)
C	K,80a;C	L,72a;D	J,L;A(K)(L),L;I$8,H,N;D	N,N;A(K)(N),J;C	L,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
A	l1+12(FP),J
C	80a,K;C	72a,L;a0:A(K)(L),G;D	J,H;A(K)(H),J;I	J,G,J;A	J,(K)(H);a1:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19719(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;AS$31,H,a3;P$9,H;Ag	a2;C	32(F),J;C	·_consts+1120(SB),G;A(J)(G),G;O	G,a0;C	c,H;S	a4;a0:d$10,H,H;D	G,K;A(J)(K),K;P	H,K;Ah	a1;C	c,H;S	a4;a1:I$4,G,G;D	G,G;A(J)(G),G;I	H<<2,G,H;D	H,H;A(J)(H),H;S	a4;a2:AO$5,H,J;d	H<<2,J,H;C$27911664,J;I	J,H,F
A F,r0+16(FP)
Q(R)
a3:C	c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19804(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
V	G,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18851(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;A	F,68a
A	l0+8(FP),H
C	F,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn17213(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;A	F,64a;C	G,F;A	68a,H;C$9127126,J;C$1470,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:C	c,F
A F,r0+24(FP)
Q(R)
a1:A	64a,H;P$0,H;AE	GT,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C$1,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn19816(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a4;C	32(F),G;I$4,H,H;D	H,H;A(G)(H),H;O	H,a0;C	c,H;S	a3;a0:AM$31,J,a1;C	c,H;S	a3;a1:D	H,K;A(G)(K),K;P	K,J;Ar	a2;C	c,H;S	a3;a2:I$4,H,H;D	H,H;A(G)(H),H;I	J<<2,H,H;D	H,H;A(G)(H),H;a3:C	H,F
A F,r0+16(FP)
Q(R)
a4:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a5;C$9120913,H;C$442,J;C$8916533,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a5;C$11,H;C$786690,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;V	L,a6;a5:C	c,F
A F,r0+16(FP)
Q(R)
a6:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19877(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a4;C	32(F),G;D	H,K;A(G)(K),K;AM$31,J,a0;C	c,H;S	a3;a0:P	K,J;Ar	a1;C	c,H;S	a3;a1:Ar	a2;C	c,H;S	a3;a2:I$4,H,H;D	H,H;A(G)(H),H;I	J<<2,H,H;D	H,H;A(G)(H),H;a3:C	H,F
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19882(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C	J,H;C$-1,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn19714(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a3;P$1,F;y	a0;C$3,F;S	a2;a0:
A	l2+16(FP),F
AS$2,F,a1;C	32(K),H
A	l1+12(FP),J
I$133,J,J;D	J,J;Y(H)(J),H;AM$5,H,a1;C$1,F;S	a2;a1:C$3,F;a2:
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn19946(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a7;C	32(F),G;D	H,H;A(G)(H),H;O	H,a0;C$-1,K;S	a1;a0:D	H,K;A(G)(K),K;a1:AM$31,J,a2;C	c,H;S	a6;a2:P	K,J;Ar	a3;C	c,H;S	a6;a3:O	H,a4;C	c,H;S	a6;a4:D	H,K;A(G)(K),K;P	K,J;Ar	a5;C	c,H;S	a6;a5:I$4,H,H;D	H,H;A(G)(H),H;I	J<<2,H,H;D	H,H;A(G)(H),H;a6:C	H,F
A F,r0+16(FP)
Q(R)
a7:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn19985(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C	c,J;C$24362904,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17089(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a3;P$0,F;Aj	a2;C	32(K),F
A	l1+12(FP),H
V	H,a0
A	l0+8(FP),J
I$8,J,G;D	G,G;A(F)(G),G;I$4,G,G;D	G,G;A(F)(G),G;D	H,H;A	G,(F)(H);S	a1;a0:
A	l0+8(FP),J
a1:
A	l2+16(FP),H
V	H,a2;I$8,J,J;D	J,J;A(F)(J),J;D	J,J;A(F)(J),J;D	H,H;A	J,(F)(H);a2:
Q(R)
a3:
Q(R)

TEXT ·Fn20006(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;D	H,N;A(L)(N),H;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;V	F,a3
A	l4+24(FP),F
V	F,a2;C	32(L),K
A	l0+8(FP),N
I$4,N,N;D	N,N;C	N,64a;A(K)(N),H;C	F,J
A	l5+28(FP),G
C	L,F;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17053(SB)
C	m+0(FP),K
A	40(K),L;V	L,a1;a0:C	c,F
A F,r0+32(FP)
Q(R)
a1:C	32(K),H;C	64a,J;A(H)(J),J;I$12,J,J;D	J,J;A(H)(J),G;s$-16,G,G;v$8,G,G;A	G,(H)(J);a2:C$1,F
A F,r0+32(FP)
Q(R)
a3:C	c,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn2002(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$24,H,G;D	G,G;C	G,64a;A(J)(G),G;I$16,H,K;D	K,K;A(J)(K),J;MVN	J,J;r$30,J,$1,J;d	J,G,J;AO$4,J,J;I$48,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;A	F,60a;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),K;O	K,a3;C	32(G),H;A	60a,F;I$24,F,J;D	J,J;A	c,(H)(J);C	64a,J;A(H)(J),J;V	J,a4
A	l0+8(FP),G
I$19,G,K;D	K,K;Y(H)(K),K;AM$1,K,a0;I$216,G,K;D	K,K;A(H)(K),K;O	K,a1;a0:I$32,G,K;S	a2;a1:C	·_consts+48(SB),L;A(H)(L),L;I	K,L,L;D	L,L;A(H)(L),K;a2:D	K,K;A(H)(K),K;D	G,G;Y(H)(G),G;I$32,F,L;I	J<<4,K,N;P$1,G;l	ab;s$3,J,G;O	G,a9;S	a5;a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:I$20,F,J;D	J,J;C$27974944,G;A	G,(H)(J)
A F,r0+16(FP)
Q(R)
a5:d$1,J,J;s$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,L,L;C	J,K;a7:I$8,K,J;D	J,J;C(H)(J),J;I$8,L,G;D	G,G;C	J,(H)(G);D	K,J;C(H)(J),J;D	L,G;C	J,(H)(G);I$24,K,J;D	J,J;C(H)(J),J;I$24,L,G;D	G,G;C	J,(H)(G);I$16,K,J;D	J,J;C(H)(J),J;I$16,L,G;D	G,G;C	J,(H)(G);I$40,K,J;D	J,J;C(H)(J),J;I$40,L,G;D	G,G;C	J,(H)(G);I$32,K,J;D	J,J;C(H)(J),J;I$32,L,G;D	G,G;C	J,(H)(G);I$48,K,J;D	J,J;C(H)(J),J;I$48,L,G;D	G,G;C	J,(H)(G);I$56,K,J;D	J,J;C(H)(J),J;I$56,L,G;D	G,G;C	J,(H)(G);I$64,K,J;P	J,N;l	a6;S	a4;a8:d$1,G,G;a9:I$8,K,W;D	W,W;C(H)(W),W;I$8,L,f;D	f,f;C	W,(H)(f);D	K,W;C(H)(W),W;D	L,f;C	W,(H)(f);I$16,L,L;I$16,K,K;P$1,G;l	a8;S	a5;aa:I$16,L,L;C	J,K;ab:I$4,K,J;D	J,J;A(H)(J),J;D	K,G;A(H)(G),G;I$8,K,W;D	W,W;A(H)(W),W;I$8,L,f;D	f,f;A	W,(H)(f);I$4,L,f;D	f,f;A	J,(H)(f);D	L,J;A	G,(H)(J);AR$65280,W;y	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,K,J;D	J,J;A(H)(J),J;I$12,L,G;D	G,G;A	J,(H)(G);I$16,K,J;P	J,N;l	aa;S	a4

TEXT ·Fn20033(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$200,H,H;D	H,H;A(G)(H),H;O	H,a0;C	c,H;S	a3;a0:I$8,H,H;D	H,H;A(G)(H),H;O	H,a1;C	c,H;S	a3;a1:V	J,a2;D	H,K;A(G)(K),K;D	J,J;A	K,(G)(J);a2:I$8,H,H;D	H,H;A(G)(H),H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20034(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$200,H,H;D	H,H;A(G)(H),H;O	H,a0;C	c,H;S	a3;a0:I$12,H,H;D	H,H;A(G)(H),H;O	H,a1;C	c,H;S	a3;a1:V	J,a2;D	H,K;A(G)(K),K;D	J,J;A	K,(G)(J);a2:I$8,H,H;D	H,H;A(G)(H),H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20065(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),L;V	L,a1;I$20,L,N;D	N,N;A(G)(N),N;O	N,a0;I$40,L,L;D	L,L;A(G)(L),N;I$1,N,N;A	N,(G)(L);a0:A(G)(K),K;S	a2;a1:C	c,K;a2:I$4,H,L;D	L,L;A	K,(G)(L);D	J,J;A(G)(J),J;D	H,H;A	J,(G)(H);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20068(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;A(G)(K),L;V	L,a1;I$16,L,N;D	N,N;A(G)(N),N;O	N,a0;I$40,L,L;D	L,L;A(G)(L),N;I$1,N,N;A	N,(G)(L);a0:A(G)(K),K;S	a2;a1:C	c,K;a2:I$4,H,L;D	L,L;A	K,(G)(L);D	J,J;A(G)(J),J;D	H,H;A	J,(G)(H);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20074(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;O	H,a0;C	32(F),H;D	G,J;A	c,(H)(J);C	c,F;S	a1;a0:
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	K,l3+20(FP)
C$9127774,G;C$238,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;C	32(L),H
A	l2+16(FP),J
D	J,J;A	F,(H)(J);V	F,a2
A	l3+20(FP),K
A	l1+12(FP),F
a1:D	K,J;A	F,(H)(J);C$1,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn20082(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19369(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$20,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K
A	l0+8(FP),L
I$24,L,L;D	L,L;A(K)(L),H;C$9133150,J;C$336,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
C$9133150,J;C$338,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn20090(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;O	H,a0;C	c,F;S	a4;a0:O	J,a1;C	c,F;S	a4;a1:C	32(F),K;I$28,J,L;D	L,L;A(K)(L),N;I$1,N,W;A	W,(K)(L);P$0,N;Ah	a2;C	c,F;S	a4;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
I$4,H,J;D	J,J;C	J,64a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),J;O	J,a3;C	32(F),G;C	64a,K
A	l1+12(FP),L
A	L,(G)(K)
A	l0+8(FP),H
A	l2+16(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn20091(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a4;a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:
A F,r0+24(FP)
Q(R)

TEXT ·Fn20099(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404636,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20103(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404636,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20105(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404636,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20107(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$58,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404624,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20109(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$60,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404624,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20111(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$62,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404624,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20113(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$64,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404648,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20115(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$66,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404648,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20117(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$68,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404648,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20119(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$70,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20121(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$72,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20123(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$74,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20125(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$76,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403556,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20126(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$78,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403556,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20127(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$80,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403556,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20128(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$82,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403568,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20129(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$84,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403568,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20130(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$86,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24403568,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20131(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$88,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404660,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20133(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$90,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404660,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20135(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$384,H;C$9123506,J;C$92,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24404660,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20166(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
C$904,J;C$9126598,G;C$46,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	c,F;S	a2;a1:C	32(L),H;I$584,F,J;D	J,J;A(H)(J),G;V	G,a2;I$648,F,G;A	G,(H)(J);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20298(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$648,H;C$9122595,J;C$130,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24407596,G;A	G,(H)(J);I$56,F,J;D	J,J;C$65537,G;A	G,(H)(J);I$64,F,J;D	J,J;C$16,G;A	G,(H)(J);I$60,F,J;D	J,J;C$64,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;v$1,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20309(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$648,H;C$9122595,J;C$130,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24407596,G;A	G,(H)(J);I$56,F,J;D	J,J;C$65537,G;A	G,(H)(J);I$64,F,J;D	J,J;C$16,G;A	G,(H)(J);I$60,F,J;D	J,J;C$32,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;v$1,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20313(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$44,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415644,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20316(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$46,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415644,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20317(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$48,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415644,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20318(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$50,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415632,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20319(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415632,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20320(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415632,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20321(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415656,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20322(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$58,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415656,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20323(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$60,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415656,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20324(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$62,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415668,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20325(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$64,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415668,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20326(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$66,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415668,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20327(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$68,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415680,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20328(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$70,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415680,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20329(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$72,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415680,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20330(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$74,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415692,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20331(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$76,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415692,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20332(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$78,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415692,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20333(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$80,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415704,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20334(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$82,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415704,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20335(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134475,J;C$84,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24415704,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20338(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
C$392,J;C$9126909,G;C$39,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	c,F;S	a2;a1:C	32(L),H;I$100,F,J;D	J,J;A(H)(J),G;V	G,a2;I$112,F,G;A	G,(H)(J);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20346(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
C$928,J;C$9126702,G;C$38,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	c,F;S	a2;a1:C	32(L),H;I$584,F,J;D	J,J;A(H)(J),G;V	G,a2;I$648,F,G;A	G,(H)(J);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20352(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$50,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423484,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20355(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423484,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$16,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20356(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423484,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20357(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423472,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20358(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$58,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423472,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20359(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$60,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423472,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20360(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$62,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423496,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20361(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$64,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423496,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20362(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$66,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423496,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20363(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$68,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423508,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20364(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$70,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423508,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20365(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$72,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423508,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20366(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$74,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423520,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20367(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$76,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423520,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20368(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$78,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423520,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20369(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$80,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423532,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20370(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$82,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423532,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20371(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$84,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423532,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20372(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$86,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$32,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20373(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$88,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;C$24,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20374(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$408,H;C$9134523,J;C$90,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24423544,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20388(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$248,H;C$9135708,J;C$61,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24423836,G;A	G,(H)(J);I$56,F,J;D	J,J;A	c,(H)(J);I$64,F,J;D	J,J;C$16,G;A	G,(H)(J);I$60,F,J;D	J,J;C$32,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;v$1,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20434(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9134957,J;C$44,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24430220,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20437(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9134957,J;C$46,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24430208,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20438(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9134957,J;C$48,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24430256,L;A	L,(J)(G);I$56,F,G;D	G,G;C$5,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20439(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9134957,J;C$50,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24430232,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20440(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9134957,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24430244,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20443(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
C$240,J;C$9126961,G;C$39,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	c,F;S	a2;a1:C	32(L),H;I$100,F,J;D	J,J;A(H)(J),G;V	G,a2;I$112,F,G;A	G,(H)(J);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20450(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,F;S	a2;a0:
C	F,m+0(FP)
C$776,J;C$9126754,G;C$40,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·Fn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	c,F;S	a2;a1:C	32(L),H;I$584,F,J;D	J,J;A(H)(J),G;V	G,a2;I$648,F,G;A	G,(H)(J);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20451(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$12,J,L;D	L,L;A(K)(L),L;I$8,J,N;D	N,N;A(K)(N),N;I$4,J,W;D	W,W;A(K)(W),W;D	J,f;A(K)(f),f;Aa$16,L,k;AD	k,L,k;C$4278255360,Z;s	Z,k,k;Aa$8,L,L;AD	k>>8,L,L;Aa$16,N,k;AD	k,N,k;s	Z,k,k;Aa$8,N,N;AD	k>>8,N,N;Aa$16,W,k;AD	k,W,k;s	Z,k,k;Aa$8,W,W;AD	k>>8,W,W;Aa$16,f,k;AD	k,f,k;s	Z,k,k;Aa$8,f,f;AD	k>>8,f,f;C$-1301273892,k;AD	L,k,L;C$1736282519,k;AD	N,k,N;C$1453994832,k;AD	W,k,W;C$-1548633402,k;AD	f,k,f;C	c,J;C$-4,G;S	a1;a0:I$16,J,J;C	n,G;a1:I	J,H,k;I$648,k,Z;t	·_consts+1128(SB),(T,X);I	T,J,T;D	T,T;A(K)(T),T;AD	T,L,T;AD	T,N,T;AD	T,W,T;r$16,T,$8,g;I	X,g,g;D	g,g;Y(K)(g),g;D	T,n;I	n>>24,X,n;D	n,n;Y(K)(n),n;r$8,T,$8,q;I	X,q,q;D	q,q;Y(K)(q),q;s$255,T,T;I	X,T,T;D	T,T;Y(K)(T),T;AP$24,n,$8,X;v	g<<16,X,X;v	q<<8,X,X;v	X,T,T;D	Z,Z;I$652,k,X;D	X,X;I$656,k,g;D	g,g;I$660,k,k;D	k,k;I$4,G,n;Aa$19,T,q;AD	f,q,f;Aa$9,T,q;AD	q,f,f;AD	T,f,f;A	f,(K)(Z);t	·_consts+1136(SB),(Z,T);I	T,J,T;D	T,T;A(K)(T),T;AD	T,L,T;AD	T,N,T;AD	T,f,T;r$16,T,$8,q;I	Z,q,q;D	q,q;Y(K)(q),q;D	T,AC;I	AC>>24,Z,AC;D	AC,AC;Y(K)(AC),AC;r$8,T,$8,AJ;I	Z,AJ,AJ;D	AJ,AJ;Y(K)(AJ),AJ;s$255,T,T;I	Z,T,Z;D	Z,Z;Y(K)(Z),Z;AP$24,AC,$8,T;v	q<<16,T,T;v	AJ<<8,T,T;v	Z,T,Z;Aa$19,Z,T;Aa$9,Z,q;AD	T,q,T;AD	T,W,W;AD	Z,W,W;A	W,(K)(X);C	·_consts+1152(SB),Z;I	J,Z,Z;D	Z,Z;A(K)(Z),Z;AD	Z,L,Z;AD	Z,f,Z;AD	W,Z,Z;r$16,Z,$8,T;D	Z,X;r$8,Z,$8,q;s$255,Z,Z;C	·_consts+1136(SB),AC;I	T,AC,T;D	T,T;Y(K)(T),T;I	X>>24,AC,X;D	X,X;Y(K)(X),X;I	q,AC,q;D	q,q;Y(K)(q),q;I	Z,AC,Z;D	Z,Z;Y(K)(Z),Z;AP$24,X,$8,X;v	T<<16,X,T;v	q<<8,T,T;v	T,Z,Z;Aa$19,Z,T;Aa$9,Z,X;AD	T,X,T;AD	T,N,N;AD	Z,N,N;A	N,(K)(g);C	·_consts+1160(SB),Z;I	J,Z,Z;D	Z,Z;A(K)(Z),Z;AD	Z,f,Z;AD	W,Z,Z;AD	N,Z,Z;r$16,Z,$8,T;D	Z,X;r$8,Z,$8,g;s$255,Z,Z;C	·_consts+1136(SB),q;I	T,q,T;D	T,T;Y(K)(T),T;I	X>>24,q,X;D	X,X;Y(K)(X),X;I	g,q,g;D	g,g;Y(K)(g),g;I	Z,q,Z;D	Z,Z;Y(K)(Z),Z;AP$24,X,$8,X;v	T<<16,X,T;v	g<<8,T,T;v	T,Z,Z;Aa$19,Z,T;Aa$9,Z,X;AD	T,X,T;AD	T,L,L;AD	Z,L,L;A	L,(K)(k);P$28,n;Af	a0
C	F,m+0(FP)
A	H,l0+8(FP)
I$648,H,J;I$208,H,H;C$12783,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn20175(SB)
C	m+0(FP),K
A	40(K),L;V	L,a2;C	c,F
A F,r0+24(FP)
Q(R)
a2:C	32(K),H
A	l0+8(FP),J
I$640,J,G;D	G,G;A	c,(H)(G);I$52,J,J;D	J,J;Y(H)(J),G;v$4,G,G;j	G,(H)(J);C$1,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn2048(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),K;A	K,48a;d$16,K,K;A	K,52a;A	K,80(F);d$8,H,L;D	L,L;A(G)(L),H;D	J,L;C$1,N;A	N,(G)(L);C	K,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1931(SB)
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;A	52a,J;D	J,J;A(H)(J),F;A	48a,H;A	H,80(G)
A F,r0+16(FP)
Q(R)

TEXT ·Fn20510(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$512,H,L;D	L,L;A	c,(K)(L);D	J,L;A(K)(L),L;I$4,J,N;D	N,N;A(K)(N),N;D	N,W;AD	W>>4,L,W;C$252645135,f;s	f,W,W;AD	W<<4,N,N;AD	N<<18,N,k;AD	L,W,L;AD	L<<18,L,W;C$-859045888,Z;s	Z,k,T;s	Z,W,X;C$3435921408,g;s	g,k,k;v	k>>18,T,k;AD	k,N,N;s	g,W,W;v	W>>18,X,W;AD	W,L,L;D	N,W;AD	W>>1,L,W;C$1431655765,k;s	k,W,W;AD	W,L,L;AD	W<<1,N,N;D	L,W;AD	W>>8,N,W;C$16711935,T;s	T,W,W;AD	W,N,N;AD	W<<8,L,L;D	N,W;AD	W>>1,L,W;s	k,W,W;AD	W,L,L;AD	W<<1,N,N;r$4,L,$28,W;s$251658240,W,W;s$65280,N,X;v	W,X,W;AP$16,N,$8,X;v	W,X,W;r$16,N,$8,N;I$128,H,X;v	W,N,N;C	X,G;C	c,W;S	a1;a0:s$268435455,N,N;I$1,W,W;I$8,X,X;a1:A	W,n;s$31,n,n;C$1,q;AO	n,q,n;C$33027,AC;AR	AC,n;y	a2;C$1,n;S	a3;a2:C$2,n;a3:D	N,AJ;A	n,n;s$31,n,n;Ac	n,AJ,AJ;r$7,AJ,$2,AN;r$8,AJ,$24,AT;s$60,AT,AT;v	AN,AT,AN;t	·_consts+1168(SB),(AT,AZ);I	AN<<2,AT,AN;D	AN,AN;s$63,AJ,AT;I	AT<<2,AZ,AT;D	AT,AT;r$13,AJ,$19,AZ;s$252,AZ,AZ;C	·_consts+1184(SB),Ak;I	AZ,Ak,AZ;D	AZ,AZ;A(K)(AN),AN;A(K)(AT),AT;A(K)(AZ),AZ;y	a4;C$27,Ak;S	a5;a4:C$26,Ak;a5:A	AJ,Ad;A	Ak,Ak;s$31,Ak,Ak;AO	Ak,N,N;A	N,N;v	Ad,N,N;r$21,AJ,$4,AJ;r$22,N,$10,Ad;s$48,Ad,Ad;v	AJ,Ad,AJ;t	·_consts+1192(SB),(Ad,Al);I	AJ<<2,Ad,AJ;D	AJ,AJ;A(K)(AJ),AJ;v	AN,AT,AN;v	AZ,AN,AN;v	AN,AJ,AJ;s$268435455,L,AN;Ac	n,AN,n;r$6,n,$2,AN;r$7,n,$25,AT;s$60,AT,AT;v	AT,AN,AN;I	AN<<2,Al,AN;D	AN,AN;A(K)(AN),AN;s$63,n,AT;t	·_consts+1208(SB),(AZ,Ad);I	AT<<2,AZ,AT;D	AT,AT;A(K)(AT),AT;r$13,n,$4,AZ;r$14,n,$18,Al;s$48,Al,Al;v	AZ,Al,AZ;I	AZ<<2,Ad,AZ;D	AZ,AZ;A(K)(AZ),AZ;A	n,Ad;AO	Ak,L,L;A	L,L;v	L,Ad,L;r$20,L,$12,Ak;s$224,Ak,Ak;r$20,n,$1,Ad;r$21,n,$11,n;s$6,n,n;v	n,Ad,n;v	n<<2,Ak,n;C	·_consts+1224(SB),Ak;I	n,Ak,n;D	n,n;A(K)(n),n;v	AN,AT,AN;v	AZ,AN,AN;v	AN,n,n;D	X,AN;AO$16,AJ,AT;s$65535,n,AZ;I$4,X,Ak;D	Ak,Ak;s$67043328,AJ,Ad;D	n,n;v	n>>16,Ad,n;EXTRW$26,AJ,n,n;Aa$30,AT,AJ;v	AZ<<2,AJ,AJ;A	AJ,(K)(AN);A	n,(K)(Ak);P$15,W;l	a0;I$8,J,L;D	L,L;A(K)(L),L;I$12,J,N;D	N,N;A(K)(N),N;D	N,W;AD	W>>4,L,W;s	f,W,W;AD	W<<4,N,N;AD	N<<18,N,f;s	Z,f,X;s	g,f,f;v	f>>18,X,f;AD	f,N,N;AD	W,L,L;AD	L<<18,L,W;s	Z,W,f;s	g,W,W;v	W>>18,f,W;AD	W,L,L;D	N,W;AD	W>>1,L,W;s	k,W,W;AD	W,L,L;AD	W<<1,N,N;D	L,W;AD	W>>8,N,W;s	T,W,W;AD	W,N,N;AD	W<<8,L,L;D	N,W;AD	W>>1,L,W;s	k,W,W;AD	W,L,L;AD	W<<1,N,N;r$4,L,$28,W;s$251658240,W,W;s$65280,N,f;v	W,f,W;AP$16,N,$8,f;v	W,f,W;r$16,N,$8,N;I$256,H,f;v	W,N,N;C	c,J;S	a7;a6:s$268435455,N,N;I$1,J,J;I$8,f,f;a7:A	J,W;s$31,W,W;AO	W,q,W;AR	AC,W;y	a8;C$1,W;S	a9;a8:C$2,W;a9:D	N,k;A	W,W;s$31,W,W;Ac	W,k,k;r$7,k,$2,Z;r$8,k,$24,T;s$60,T,T;v	Z,T,Z;t	·_consts+1168(SB),(T,X);I	Z<<2,T,Z;D	Z,Z;s$63,k,T;I	T<<2,X,T;D	T,T;r$13,k,$19,X;s$252,X,X;C	·_consts+1184(SB),g;I	X,g,X;D	X,X;A(K)(Z),Z;A(K)(T),T;A(K)(X),X;y	aa;C$27,g;S	ab;aa:C$26,g;ab:A	k,n;A	g,g;s$31,g,g;AO	g,N,N;A	N,N;v	n,N,N;r$21,k,$4,k;r$22,N,$10,n;s$48,n,n;v	k,n,k;t	·_consts+1192(SB),(n,AJ);I	k<<2,n,k;D	k,k;A(K)(k),k;v	Z,T,Z;v	X,Z,Z;v	Z,k,k;s$268435455,L,Z;Ac	W,Z,W;r$6,W,$2,Z;r$7,W,$25,T;s$60,T,T;v	T,Z,Z;I	Z<<2,AJ,Z;D	Z,Z;A(K)(Z),Z;s$63,W,T;t	·_consts+1208(SB),(X,n);I	T<<2,X,T;D	T,T;A(K)(T),T;r$13,W,$4,X;r$14,W,$18,AJ;s$48,AJ,AJ;v	X,AJ,X;I	X<<2,n,X;D	X,X;A(K)(X),X;A	W,n;AO	g,L,L;A	L,L;v	L,n,L;r$20,L,$12,g;s$224,g,g;r$20,W,$1,n;r$21,W,$11,W;s$6,W,W;v	W,n,W;v	W<<2,g,W;C	·_consts+1224(SB),g;I	W,g,W;D	W,W;A(K)(W),W;v	Z,T,Z;v	X,Z,Z;v	Z,W,W;D	f,Z;AO$16,k,T;s$65535,W,X;I$4,f,g;D	g,g;s$67043328,k,n;D	W,W;v	W>>16,n,W;EXTRW$26,k,W,W;Aa$30,T,k;v	X<<2,k,k;A	k,(K)(Z);A	W,(K)(g);P$15,J;l	a6;I$384,H,H;C	G,J;C$128,G;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);C$1,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn20511(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$512,H,K;D	K,K;A	c,(G)(K);D	J,K;A(G)(K),K;I$4,J,L;D	L,L;A(G)(L),L;D	L,N;AD	N>>4,K,N;C$252645135,W;s	W,N,N;AD	N<<4,L,L;AD	L<<18,L,f;AD	K,N,K;AD	K<<18,K,N;C$-859045888,k;s	k,f,Z;s	k,N,T;C$3435921408,X;s	X,f,f;v	f>>18,Z,f;AD	f,L,L;s	X,N,N;v	N>>18,T,N;AD	N,K,K;D	L,N;AD	N>>1,K,N;C$1431655765,f;s	f,N,N;AD	N,K,K;AD	N<<1,L,L;D	K,N;AD	N>>8,L,N;C$16711935,Z;s	Z,N,N;AD	N,L,L;AD	N<<8,K,K;D	L,N;AD	N>>1,K,N;s	f,N,N;AD	K,N,K;AD	N<<1,L,L;r$4,K,$28,N;s$251658240,N,N;s$65280,L,T;v	N,T,N;AP$16,L,$8,T;v	N,T,N;r$16,L,$8,L;I$128,H,T;v	N,L,L;C	c,F;S	a1;a0:s$268435455,L,L;I$1,F,F;I$8,T,T;a1:A	F,N;s$31,N,N;C$1,g;AO	N,g,N;C$33027,n;AR	n,N;y	a2;C$1,N;S	a3;a2:C$2,N;a3:D	L,q;A	N,N;s$31,N,N;Ac	N,q,q;r$7,q,$2,AC;r$8,q,$24,AJ;s$60,AJ,AJ;v	AC,AJ,AC;t	·_consts+1168(SB),(AJ,AN);I	AC<<2,AJ,AC;D	AC,AC;s$63,q,AJ;I	AJ<<2,AN,AJ;D	AJ,AJ;r$13,q,$19,AN;s$252,AN,AN;C	·_consts+1184(SB),AT;I	AN,AT,AN;D	AN,AN;A(G)(AC),AC;A(G)(AJ),AJ;A(G)(AN),AN;y	a4;C$27,AT;S	a5;a4:C$26,AT;a5:A	q,AZ;r$21,q,$4,q;t	·_consts+1192(SB),(Ak,Ad);v	AC,AJ,AC;v	AC,AN,AC;s$268435455,K,AJ;Ac	N,AJ,N;r$6,N,$2,AJ;r$7,N,$25,AN;s$60,AN,AN;v	AN,AJ,AJ;I	AJ<<2,Ad,AJ;D	AJ,AJ;A(G)(AJ),AJ;s$63,N,AN;t	·_consts+1208(SB),(Ad,Al);I	AN<<2,Ad,AN;D	AN,AN;A(G)(AN),AN;r$13,N,$4,Ad;r$14,N,$18,R25;s$48,R25,R25;v	Ad,R25,Ad;I	Ad<<2,Al,Ad;D	Ad,Ad;A(G)(Ad),Ad;A	N,Al;A	AT,AT;s$31,AT,AT;AO	AT,L,L;A	L,L;v	AZ,L,L;r$22,L,$10,AZ;s$48,AZ,AZ;v	q,AZ,q;I	q<<2,Ak,q;D	q,q;A(G)(q),q;v	q,AC,q;AO	AT,K,K;A	K,K;v	K,Al,K;r$20,K,$12,AC;s$224,AC,AC;r$20,N,$1,AT;r$21,N,$11,N;s$6,N,N;v	N,AT,N;v	N<<2,AC,N;C	·_consts+1224(SB),AC;I	N,AC,N;D	N,N;A(G)(N),N;v	AJ,AN,AC;v	AC,Ad,AC;v	N,AC,N;D	T,AC;AO$16,q,AJ;s$65535,N,AN;I$4,T,AT;D	AT,AT;s$67043328,q,AZ;D	N,N;v	N>>16,AZ,N;EXTRW$26,q,N,N;Aa$30,AJ,q;v	AN<<2,q,q;A	q,(G)(AC);A	N,(G)(AT);P$15,F;l	a0;I$8,J,K;D	K,K;A(G)(K),K;I$12,J,L;D	L,L;A(G)(L),L;D	L,N;AD	N>>4,K,N;s	W,N,N;AD	N<<4,L,L;AD	L<<18,L,T;s	k,T,q;s	X,T,T;v	T>>18,q,T;AD	T,L,L;AD	N,K,K;AD	K<<18,K,N;s	k,N,T;s	X,N,N;v	N>>18,T,N;AD	N,K,K;D	L,N;AD	N>>1,K,N;s	f,N,N;AD	N,K,K;AD	N<<1,L,L;D	K,N;AD	N>>8,L,N;s	Z,N,N;AD	N,L,L;AD	N<<8,K,K;D	L,N;AD	N>>1,K,N;s	f,N,N;AD	K,N,K;AD	N<<1,L,L;r$4,K,$28,N;s$251658240,N,N;s$65280,L,T;v	N,T,N;AP$16,L,$8,T;v	N,T,N;r$16,L,$8,L;I$256,H,T;v	N,L,L;C	c,F;S	a7;a6:s$268435455,L,L;I$1,F,F;I$8,T,T;a7:A	F,N;s$31,N,N;AO	N,g,N;AR	n,N;y	a8;C$1,N;S	a9;a8:C$2,N;a9:D	L,q;A	N,N;s$31,N,N;Ac	N,q,q;r$7,q,$2,AC;r$8,q,$24,AJ;s$60,AJ,AJ;v	AC,AJ,AC;t	·_consts+1168(SB),(AJ,AN);I	AC<<2,AJ,AC;D	AC,AC;s$63,q,AJ;I	AJ<<2,AN,AJ;D	AJ,AJ;r$13,q,$19,AN;s$252,AN,AN;C	·_consts+1184(SB),AT;I	AN,AT,AN;D	AN,AN;A(G)(AC),AC;A(G)(AJ),AJ;A(G)(AN),AN;y	aa;C$27,AT;S	ab;aa:C$26,AT;ab:A	q,AZ;r$21,q,$4,q;t	·_consts+1192(SB),(Ak,Ad);v	AC,AJ,AC;v	AN,AC,AC;s$268435455,K,AJ;Ac	N,AJ,N;r$6,N,$2,AJ;r$7,N,$25,AN;s$60,AN,AN;v	AN,AJ,AJ;I	AJ<<2,Ad,AJ;D	AJ,AJ;A(G)(AJ),AJ;s$63,N,AN;t	·_consts+1208(SB),(Ad,Al);I	AN<<2,Ad,AN;D	AN,AN;A(G)(AN),AN;r$13,N,$4,Ad;r$14,N,$18,R25;s$48,R25,R25;v	Ad,R25,Ad;I	Ad<<2,Al,Ad;D	Ad,Ad;A(G)(Ad),Ad;A	N,Al;A	AT,AT;s$31,AT,AT;AO	AT,L,L;A	L,L;v	AZ,L,L;r$22,L,$10,AZ;s$48,AZ,AZ;v	q,AZ,q;I	q<<2,Ak,q;D	q,q;A(G)(q),q;v	AC,q,q;AO	AT,K,K;A	K,K;v	K,Al,K;r$20,K,$12,AC;s$224,AC,AC;r$20,N,$1,AT;r$21,N,$11,N;s$6,N,N;v	N,AT,N;v	N<<2,AC,N;C	·_consts+1224(SB),AC;I	N,AC,N;D	N,N;A(G)(N),N;v	AJ,AN,AC;v	Ad,AC,AC;v	AC,N,N;D	T,AC;AO$16,q,AJ;s$65535,N,AN;I$4,T,AT;D	AT,AT;s$67043328,q,AZ;D	N,N;v	N>>16,AZ,N;EXTRW$26,q,N,N;Aa$30,AJ,q;v	AN<<2,q,q;A	q,(G)(AC);A	N,(G)(AT);P$15,F;l	a6;I$16,J,K;D	K,K;A(G)(K),K;I$20,J,J;D	J,J;A(G)(J),J;D	J,L;AD	L>>4,K,L;s	W,L,L;AD	L<<4,J,J;AD	J<<18,J,N;s	k,N,W;s	X,N,N;v	N>>18,W,N;AD	N,J,J;AD	L,K,K;AD	K<<18,K,L;s	k,L,N;s	X,L,L;v	L>>18,N,L;AD	L,K,K;D	J,L;AD	L>>1,K,L;s	f,L,L;AD	L,K,K;AD	L<<1,J,J;D	K,L;AD	L>>8,J,L;s	Z,L,L;AD	L,J,J;AD	L<<8,K,K;D	J,L;AD	L>>1,K,L;s	f,L,L;AD	K,L,K;AD	L<<1,J,J;r$4,K,$28,L;s$251658240,L,L;s$65280,J,N;v	L,N,L;AP$16,J,$8,N;v	L,N,L;r$16,J,$8,J;I$384,H,H;v	L,J,J;C	c,F;S	ad;ac:s$268435455,J,J;I$1,F,F;I$8,H,H;ad:A	F,L;s$31,L,L;AO	L,g,L;AR	n,L;y	ae;C$1,L;S	af;ae:C$2,L;af:D	J,N;A	L,L;s$31,L,L;Ac	L,N,N;r$7,N,$2,W;r$8,N,$24,f;s$60,f,f;v	W,f,W;t	·_consts+1168(SB),(f,k);I	W<<2,f,W;D	W,W;s$63,N,f;I	f<<2,k,f;D	f,f;r$13,N,$19,k;s$252,k,k;C	·_consts+1184(SB),Z;I	k,Z,k;D	k,k;A(G)(W),W;A(G)(f),f;A(G)(k),k;y	ag;C$27,Z;S	ah;ag:C$26,Z;ah:A	N,T;r$21,N,$4,N;t	·_consts+1192(SB),(X,q);v	W,f,W;v	k,W,W;s$268435455,K,f;Ac	L,f,L;r$6,L,$2,f;r$7,L,$25,k;s$60,k,k;v	k,f,f;I	f<<2,q,f;D	f,f;A(G)(f),f;s$63,L,k;t	·_consts+1208(SB),(q,AC);I	k<<2,q,k;D	k,k;A(G)(k),k;r$13,L,$4,q;r$14,L,$18,AJ;s$48,AJ,AJ;v	q,AJ,q;I	q<<2,AC,q;D	q,q;A(G)(q),q;A	L,AC;A	Z,Z;s$31,Z,Z;AO	Z,J,J;A	J,J;v	T,J,J;r$22,J,$10,T;s$48,T,T;v	N,T,N;I	N<<2,X,N;D	N,N;A(G)(N),N;v	W,N,N;AO	Z,K,K;A	K,K;v	K,AC,K;r$20,K,$12,W;s$224,W,W;r$20,L,$1,Z;r$21,L,$11,L;s$6,L,L;v	L,Z,L;v	L<<2,W,L;C	·_consts+1224(SB),W;I	L,W,L;D	L,L;A(G)(L),L;v	f,k,W;v	q,W,W;v	W,L,L;D	H,W;AO$16,N,f;s$65535,L,k;I$4,H,Z;D	Z,Z;s$67043328,N,T;D	L,L;v	L>>16,T,L;EXTRW$26,N,L,L;Aa$30,f,N;v	k<<2,N,N;A	N,(G)(W);A	L,(G)(Z);P$15,F;l	ac;C	g,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn20520(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	K,64a;I$20,H,H;C	c,J;C$76,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB)
A	l0+8(FP),K
I$16,K,L;D	L,L;C$-1009589776,N;C	64a,W;A	N,(W)(L);I$8,K,L;D	L,L;C$1167088121787636990,N;C	N,(W)(L);D	K,K;C$-1167088121787636991,L;C	L,(W)(K);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn20543(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),J;I$80,H,H;D	H,H;Y(J)(H),H;AS$3,H,a2
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9125473,H;C$522,J;C$8802944,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C$57,H;C$114,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:D	G,H;A	c,(J)(H);C$1,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn20559(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$108,H,K;D	K,K;A	G,(F)(K);I$16,H,G;D	G,G;C$-1,K;A	K,(F)(G);I$4,H,G;D	G,G;C$51539607560,K;C	K,(F)(G);I$12,H,G;D	G,G;r$3,J,$29,J;A	J,(F)(G);D	H,H;Y(F)(H),J;C$225,G;s	G,J,J;j	J,(F)(H)
Q(R)

TEXT ·Fn2058(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),K;A	K,48a;d$16,K,K;A	K,52a;A	K,80(F);d$8,H,L;D	L,L;A(G)(L),H;D	J,L;C$1,N;A	N,(G)(L);C	K,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn1975(SB)
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;A	52a,J;D	J,J;A(H)(J),F;A	48a,H;A	H,80(G)
A F,r0+16(FP)
Q(R)

TEXT ·Fn20610(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),H;C$9119859,J;C$225,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),J
A	l0+8(FP),G
I$12,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),H
C$556,J;C$9119859,G;C$228,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn20636(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;P$36,K;AH	a0;C	c,F;S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	H,G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn20624(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2;O	F,a1;C	32(G),H;C	c,F;S	a4;a1:
A	l1+12(FP),K
I$16,K,H
A	l0+8(FP),K
I$92,K,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn20518(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	32(G),H;a4:O	F,a5;C	c,F;S	a6;a5:
A	l2+16(FP),J
D	J,J;C$36,G;A	G,(H)(J);C$1,F;a6:
A F,r0+24(FP)
Q(R)

TEXT ·Fn20682(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;V	K,a1
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,H;C F,8a;A H,16a;M ·Fn17982(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;O	F,a0;C	c,F;S	a3;a0:C	32(J),G;C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
a1:I$352,H,K;D	K,K;A(G)(K),K;I$356,H,L;D	L,L;A	K,(G)(L);C F,8a;U(H,J),16a;M ·gcasmFwdFn20683(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:
A F,r0+16(FP)
Q(R)

TEXT ·Fn20686(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),H;C$9119672,J;C$83,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),J
A	l0+8(FP),G
I$12,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),H
C$360,J;C$9119672,G;C$86,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn20856(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$20,H,G;D	G,G;C	c,(F)(G);I$19,H,G;D	G,G;j	J,(F)(G);I$28,H,G;D	G,G;A	c,(F)(G);r$8,J,$24,G;I$18,H,K;D	K,K;j	G,(F)(K);r$16,J,$16,G;I$17,H,K;D	K,K;j	G,(F)(K);r$24,J,$8,J;I$16,H,H;D	H,H;j	J,(F)(H)
Q(R)

TEXT ·Fn21174(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$12,H,K;D	K,K;A(G)(K),G;O	G,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9118415,H;C$730,J;C$8678969,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C$57,H;C$220,J;C	c,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a0:C F,8a;U(H,J),16a;M ·gcasmFwdFn17703(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn21482(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$36,H;C$9129421,J;C$100,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a4;V	F,a2;C	32(K),H
A	l0+8(FP),J
O	J,a0;C	c,J;S	a1;a0:I$4,J,J;D	J,J;A(H)(J),J;a1:I$12,F,G;D	G,G;C$4294967295,K;C	K,(H)(G);D	F,G;A	J,(H)(G);S	a3;a2:C	c,F;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21564(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$60,H;C$9130889,J;C$132,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$56,F,J;D	J,J;C$1,G;A	G,(H)(J);I$12,F,J;D	J,J;C$32,G;A	G,(H)(J);D	F,J
A	l0+8(FP),G
A	G,(H)(J);I$48,F,J;D	J,J;C$1,G;C	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21681(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C	J,H;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn21682(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;O	F,a0;C	c,F;S	a2;a0:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn21683(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;P$0,F;Aj	a2;C	32(G),K
A	l0+8(FP),H
I$20,H,L;D	L,L;C$4096,N;A	N,(K)(L);C	G,F
A	l2+16(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn21684(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn21687(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C	J,H;C$1,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn21682(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;O	F,a0;C	c,F;S	a2;a0:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn21683(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;P$0,F;Aj	a2;C	32(G),K
A	l0+8(FP),H
I$20,H,L;D	L,L;C$8192,N;A	N,(K)(L);C	G,F
A	l2+16(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn21684(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn21797(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$4,J;y	a0;C	c,G;S	a3;a0:C	32(F),J;D	H,H;A(J)(H),G;I$8,G,K;D	K,K;A(J)(K),K;O	K,a1;C	c,G;S	a3;a1:I$16,K,K;D	K,K;A(J)(K),K;P$1172,K;l	a2;C	c,G;S	a3;a2:A	c,(J)(H);a3:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21818(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$4,J;y	a0;C	c,G;S	a3;a0:C	32(F),J;D	H,H;A(J)(H),G;I$8,G,K;D	K,K;A(J)(K),K;O	K,a1;C	c,G;S	a3;a1:I$16,K,K;D	K,K;A(J)(K),K;P$1172,K;y	a2;C	c,G;S	a3;a2:A	c,(J)(H);a3:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21845(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;I$16,H,N;D	N,N;A(L)(N),N;I$20,H,W;D	W,W;A(L)(W),J;C	N,H;C$9121762,G;C$863,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1;C	32(F),K
A	l0+8(FP),L
I$4,L,L;D	L,L;A(K)(L),H;C$9121762,J;C$864,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9121762,J;C$865,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn21867(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,K;S	a1;a0:C	32(F),K;I$4,H,L;D	L,L;A(K)(L),K;a1:
C	F,m+0(FP)
A	K,68a;C$32,H;C$9121663,J;C$68,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a4;V	F,a2;C	32(K),H;I$28,F,J;D	J,J;A	c,(H)(J);D	F,J;A	68a,G;A	G,(H)(J);I$4,F,J;D	J,J;C$1,G;A	G,(H)(J);S	a3;a2:C	c,F;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21882(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;I$8,H,N;D	N,N;A(L)(N),N;I$12,H,W;D	W,W;A(L)(W),J;C	N,H;C$9121663,G;C$532,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn18836(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1
A	l0+8(FP),J
I$16,J,H;C F,8a;A H,16a;M ·gcasmFwdFn20064(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$9121663,J;C$534,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn21883(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,K;S	a1;a0:C	32(F),K;I$4,H,L;D	L,L;A(K)(L),K;a1:
C	F,m+0(FP)
A	K,68a;C$32,H;C$9121663,J;C$68,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a4;V	F,a2;C	32(K),H;I$28,F,J;D	J,J;C$1,G;A	G,(H)(J);D	F,J;A	68a,K;A	K,(H)(J);I$4,F,J;D	J,J;A	G,(H)(J);S	a3;a2:C	c,F;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21903(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C$44,H;C$9121993,J;C$469,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;V	F,a1;A	F,68a;C	32(K),G;D	F,L
A	l0+8(FP),N
A	N,(G)(L);C	F,H
A	l2+16(FP),J
C	K,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn21904(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;O	F,a2;C	G,F;A	68a,H;C$9121993,J;C$472,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:C	c,F
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:A	68a,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn21921(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C	c,H;S	a4;a0:s$3,J,J;O	J,a1;C$1,H;S	a4;a1:P$2,J;l	a2;C$32,J;S	a3;a2:C$40,J;a3:C	32(F),G;I	J,H,H;D	H,H;A(G)(H),H;P$0,H;AE	NE,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn21930(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$80,H,L;D	L,L;A(K)(L),L;V	L,a0;C	L,H;C$64,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),K
A	l0+8(FP),H
a0:I$4,H,L;D	L,L;A(K)(L),H;C$9121808,J;C$805,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9121808,J;C$806,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn21942(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),H;C$9121716,J;C$80,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J
A	l0+8(FP),G
I$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$20,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$9121716,J;C$83,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn21949(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C	c,H;S	a2;a0:s$3,J,J;O	J,a1;C$1,H;S	a2;a1:C	32(F),G;P$2,J;y	a3;I$24,H,H;D	H,H;A(G)(H),H;P$1,H;AE	HI,H;a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:I$24,H,H;D	H,H;A(G)(H),H;P$0,H;AE	NE,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22168(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$140,H,K;D	K,K;A(G)(K),G;A	G,52a;I$16,G,H;C$111,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;A	52a,G;I$127,G,H;C$111,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;A	52a,G;I$238,G,H;C$111,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	32(G),H
A	l0+8(FP),J
I$136,J,J;D	J,J;A	c,(H)(J);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22422(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$584,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),G
A	l0+8(FP),K
I$300,K,L;D	L,L;A(G)(L),J;I$268,K,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),K
A	l0+8(FP),L
I$588,L,L;D	L,L;A(K)(L),H;C$9130069,J;C$82,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
C$9130069,J;C$83,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn22533(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$164,H,G;D	G,G;A(J)(G),K;V	K,a0;C$1,H;S	a1;a0:
C	F,m+0(FP)
C	G,64a;I$8,H,G;D	G,G;A(J)(G),G;I$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17304(SB);A 24a,F;I$7,F,F;C$8,H;V H,gcasmdivs96;AY$1,H;y gcasmdivs96;An H,F,F;B gcasmdivd96;gcasmdivs96:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd96:C	F,H;C$9129927,J;C$625,G
C	m+0(FP),F
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),H;C	64a,J;A	F,(H)(J);P$0,F;AE	NE,H;a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22547(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn20891(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K
A	l0+8(FP),L
I$316,L,L;D	L,L;A(K)(L),H;C$9130118,J;C$83,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),G
I$268,G,H;C$32,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),H
C$9130118,J;C$85,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn22613(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$4296,H;C$9129197,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24523004,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$8,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22617(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$4296,H;C$9129197,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24522992,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22619(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$4296,H;C$9129197,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24523016,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22621(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$4296,H;C$9129197,J;C$58,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24523028,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22632(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9134741,J;C$53,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24531820,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$8,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22635(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9134741,J;C$55,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24531808,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22636(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9134741,J;C$57,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24531832,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22637(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9134741,J;C$59,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24531844,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;C$33,N;v	N,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22650(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532784,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$8,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22656(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532796,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22658(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532808,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22660(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532820,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22662(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532832,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22663(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$264,H;C$9123446,J;C$40,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24532844,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22678(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$344,H;C$9134575,J;C$51,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24533612,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$8,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22682(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$344,H;C$9134575,J;C$53,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24533576,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,N;A	N,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22684(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$344,H;C$9134575,J;C$55,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24533588,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22686(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$344,H;C$9134575,J;C$57,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24533600,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$8,L;A	L,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22722(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$392,H;C$9135004,J;C$117,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24535628,G;A	G,(H)(J);I$56,F,J;D	J,J;A	c,(H)(J);I$64,F,J;D	J,J;A	c,(H)(J);I$60,F,J;D	J,J;C$5,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;C$33,K;v	K,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22728(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$392,H;C$9135004,J;C$119,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24535628,G;A	G,(H)(J);I$56,F,J;D	J,J;A	c,(H)(J);I$64,F,J;D	J,J;A	c,(H)(J);I$60,F,J;D	J,J;C$16,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;C$33,K;v	K,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22730(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$680,H;C$9134790,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),H;I$112,F,J;D	J,J;C$24535608,G;A	G,(H)(J);I$56,F,J;D	J,J;A	c,(H)(J);I$64,F,J;D	J,J;A	c,(H)(J);I$60,F,J;D	J,J;C$16,G;A	G,(H)(J);I$68,F,J;D	J,J;C$1,G;A	G,(H)(J);I$80,F,J;D	J,J;Y(H)(J),G;C$33,K;v	K,G,G;j	G,(H)(J);S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22748(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9132774,J;C$50,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24540332,L;A	L,(J)(G);I$56,F,G;D	G,G;C$1,L;A	L,(J)(G);I$64,F,G;D	G,G;A	c,(J)(G);I$60,F,G;D	G,G;C$16,L;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22751(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9132774,J;C$52,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24540320,L;A	L,(J)(G);I$56,F,G;D	G,G;C$2,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22752(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9132774,J;C$54,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24540344,L;A	L,(J)(G);I$56,F,G;D	G,G;C$4,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22753(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$256,H;C$9132774,J;C$56,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a2;V	F,a0;C	32(K),J;I$112,F,G;D	G,G;C$24540356,L;A	L,(J)(G);I$56,F,G;D	G,G;C$3,L;A	L,(J)(G);I$64,F,G;D	G,G;C$16,L;A	L,(J)(G);I$60,F,G;D	G,G;A	L,(J)(G);I$68,F,G;D	G,G;C$1,L;A	L,(J)(G);I$80,F,G;D	G,G;Y(J)(G),L;v$1,L,L;j	L,(J)(G)
A	l0+8(FP),H
V	H,a1;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2675(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	68a,G;I$120,G,K;D	K,K;A	F,(J)(K);C	G,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22781(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;C$1,L;A	L,(G)(K);D	H,K;A	c,(G)(K);I$20,H,K;D	K,K;C$2676586395008836901,L;C	L,(G)(K);I$12,H,K;D	K,K;C$5931894172722287186,L;C	L,(G)(K);C F,8a;U(H,J),16a;M ·gcasmFwdFn22782(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:
A F,r0+16(FP)
Q(R)

TEXT ·Fn2287(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;D	H,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn2243(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn2243(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$24,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$12,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn22896(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	K,88a;d$32,K,L;C	32(F),N;A	L,80(F);d$16,K,L;P$16,K;y	a0;A	L,92a;d$24,K,L;D	L,L;C	L,104a;C	c,(N)(L);d$24,K,G;C	c,H;C$1000,J;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),K
C	32(K),N;C	104a,L;C(N)(L),L;A	92a,W;D	W,f;A	88a,k;d$8,k,Z;D	Z,Z;Ac$1,L,T;C$-8543223759426509416,X;UMULH	X,T,T;Ac$28,T,T;C$1000000000,X;MSUB	T,L,X,L;D	L,L;C$2199023256,X;Aq	X,L,L;Ac$41,L,L;C	T,(N)(f);C	L,(N)(Z);C	K,F;C	k,K;C	W,L;a0:C	N,112a;A	L,80(F);D	L,J;C(N)(J),J;C	J,96a;d$8,K,J;D	J,J;C(N)(J),F;C$1000,H;CBZ H,gcasmdivs264;CMN$1,H;y gcasmdivs264;SDIV H,F,F;B gcasmdivd264;gcasmdivs264:STP(F,H),8a;M ·gcasmH191(SB);C 24a,F;gcasmdivd264:
A	l1+12(FP),J
D	J,J;C$1000,G;C	96a,K;MADD	G,F,K,G;C$210866760000000,K;I	K,G,G;C	112a,K;C	G,(K)(J);A	88a,J
C	m+0(FP),G
A	J,80(G);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22898(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C$-348,H;S	a1;a0:I$12,L,H;C	G,F
A	l1+12(FP),J
C	K,G;a1:A	H,68a;C	·_consts+1232(SB),K;I	H,K,K;D	K,K;A(G)(K),G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a2;A	68a,L;AY$12,L;l	a0;C	c,F
A F,r0+16(FP)
Q(R)
a2:C	·_consts+1240(SB),H;A	68a,J;I	J,H,H;D	H,H;A(K)(H),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn22995(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
AF l1+16(FP),F0
C	32(F),J;D	H,G;A(J)(G),H;I$17,H,G;D	G,G;Y(J)(G),G;C$144,K;AR	K,G;l	a0;I$16,H,F;D	F,F;C$1,G;AQ	G,(J)(F);S	a1;a0:
C	F,m+0(FP)
AF	F0,l1+16(FP)
A	H,52a;C F,8a;A H,16a;M ·gcasmFwdFn22918(SB)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),J;A	52a,H
AF	l1+16(FP),F0
a1:Am	F0,F0;l	a2;I$16,H,F;D	F,F;C$8,G;AQ	G,(J)(F);D	H,F;AF	F0,(J)(F);a2:
Q(R)
a3:
Q(R)

TEXT ·Fn23013(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
V	H,a0;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn22872(SB);A 32a,F
C	m+0(FP),G
A	40(G),K;V	K,a3;S	a1;a0:C	J,H;STP(F,H),8a;M ·gcasmFwdFn22859(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:C	J,G;a3:V	F,a4
C	l1+16(FP),H
V	H,a4;A	F,68a;C	c,J;C	F,K;C	G,F;C	H,L;C	K,H;C	L,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	68a,F;a4:
A F,r0+24(FP)
Q(R)

TEXT ·Fn23071(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$368,H,K;D	K,K;A	G,(F)(K);I$364,H,G;D	G,G;A	J,(F)(G);I$4,H,H;D	H,H;A(F)(H),H;O	H,a1;a0:
Q(R)
a1:I$152,H,J;D	J,J;w(F)(J),G;s$65532,G,G;v$2,G,G;AQ	G,(F)(J);I$8,H,H;D	H,H;A(F)(H),H;O	H,a1;S	a0

TEXT ·Fn23088(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$456,H,G;D	G,G;A	c,(F)(G);I$500,H,G;D	G,G;I$452,H,K;D	K,K;I$448,H,L;D	L,L;P$0,J;AB	GT,J,c,J;A	J,(F)(G);AB	GT,H,c,H;A	H,(F)(K);C$15582,H;AB	GT,H,c,H;A	H,(F)(L)
Q(R)

TEXT ·Fn23090(SB),$144-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
j(F),z;C	c,k;C	c,Z;C	c,T;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;U(k,Z),48a;A T,56a;M ·gcasmFwdFn23091(SB);A 64a,F
C	m+0(FP),X
A	40(X),g;O	g,a2;O	F,a0;C	32(X),G
A	l0+8(FP),H
I$87,H,K;D	K,K;Y(G)(K),G;O	G,a1;C	c,F;S	a3;a0:
A	l0+8(FP),H
a1:C	F,J;C	X,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn22912(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:C	c,F
A F,r0+40(FP)
Q(R)
a3:
A F,r0+40(FP)
Q(R)

TEXT ·Fn23133(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$44,H,G;D	G,G;A(J)(G),K;O	K,a0;C$4096,K;A	K,(J)(G);I$48,H,G;D	G,G;A(J)(G),L;I$18,H,H;D	H,H;w(J)(H),H;AP$8,H,$16,H;s$4096,H,H;v	L,H,H;v$32768,H,H;A	H,(J)(G);a0:C	K,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn23134(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$44,H,G;D	G,G;A(J)(G),K;V	K,a0;I$48,H,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
Q(R)
a0:C$4096,K;A	K,(J)(G);I$48,H,G;D	G,G;A(J)(G),K;I$18,H,H;D	H,H;w(J)(H),H;AP$8,H,$16,H;s$4096,H,H;v	K,H,H;v$32768,H,F;A	F,(J)(G)
A F,r0+16(FP)
Q(R)

TEXT ·Fn23203(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),H;C$4,F;S	a1;a0:C	G,F;a1:I$1,F,G;I	J,F,K;D	K,K;j(H)(K),K;AM$31,K,a2;P$12,F;Af	a0;a2:C	G,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn2326(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+56(SB),J;A	c,(H)(J);C	·_consts+64(SB),J;A	c,(H)(J);C	·_consts+72(SB),J;A	c,(H)(J);C	·_consts+80(SB),J;A	c,(H)(J);C	·_consts+88(SB),J;A	c,(H)(J);C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn2328(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;d$16,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C	32(F),G;A	48a,K;d$12,K,K;D	K,K;C$9066992,L;A	L,(G)(K);A	52a,J;D	J,K;C$8851709,L;A	L,(G)(K);C$2,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11006(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:A	48a,F;A	F,80(J)
Q(R)

TEXT ·Fn23330(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;I$8,H,L;D	L,L;A(G)(L),L;I	J<<2,L,L;D	L,L;I$76,K,N;D	N,N;A(G)(N),N;t	56(F),(W,f);A(G)(L),G;u	f,N;AH	a2;I	N<<4,W,L;t(L),(L,AA);C	Ty6(SB),N;u	N,L;l	a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(AA),L;C	K,H;C	G,J;M(L)
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H
A	l0+8(FP),J
I$12,J,J;D	J,J;A(H)(J),J
A	l1+12(FP),G
I	G<<1,J,J;D	J,J;AQ	F,(H)(J)
A F,r0+16(FP)
Q(R)
a1:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AG$0

TEXT ·Fn23347(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$20,H,K;D	K,K;A(L)(K),H;I$44,H,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty14(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1
Q(R)
a1:A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn23348(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$20,H,K;D	K,K;A(L)(K),H;I$48,H,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn23350(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$20,H,K;D	K,K;A(L)(K),H;I$56,H,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn23352(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$20,H,K;D	K,K;A(L)(K),H;I$68,H,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn23379(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn23400(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2;O	F,a1;C	32(G),K
A	l2+16(FP),F
V	F,a0;C	K,64a
A	l0+8(FP),L
I$4,L,N;D	N,N;A(K)(N),N;I$16,L,L;D	L,L;A(K)(L),K;I	K,N,H
A	l1+12(FP),J
C	F,K;C	G,F;C	K,G;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
A	l2+16(FP),F
C	64a,K;a0:
A	l0+8(FP),H
I$16,H,H;D	H,H;C(K)(H),J;D	F,F;I	F,J,F;C	F,(K)(H);a1:
Q(R)
a2:
Q(R)

TEXT ·Fn23404(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;C(G)(K),L;I$8,H,N;D	N,N;C(G)(N),N;u	L,N;AU	a1
C	F,m+0(FP)
C F,8a;U(H,J),16a;M ·gcasmFwdFn23405(SB)
C	m+0(FP),G
A	40(G),G;V	G,a0
Q(R)
a0:
Q(R)
a1:I$1,L,F;C	F,(G)(K);I$4,H,F;D	F,F;A(G)(F),F;I	L,F,F;D	F,F;j	J,(G)(F)
Q(R)

TEXT ·Fn23463(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;O	J,a1;V	G,a0;D	H,L;A(K)(L),H;C	G,J;C$1,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn23322(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2;a0:
Q(R)
a1:I$20,J,L;D	L,L;A	G,(K)(L);I$4,J,G;D	G,G;A(K)(G),L;C$4198400,N;v	N,L,L;A	L,(K)(G);C F,8a;U(H,J),16a;M ·gcasmFwdFn23459(SB)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn23477(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;O	G,a1;I$120,H,G;D	G,G;A(J)(G),G;O	G,a0;D	H,G;A(J)(G),G;I$80,G,G;D	G,G;Y(J)(G),G;AS$3,G,a0;I$27,H,G;D	G,G;w(J)(G),K;v$128,K,K;AQ	K,(J)(G);a0:
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn23043(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a2;C	F,G;a1:C	G,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn23525(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$24,H,K;D	K,K;A(G)(K),K;I$16,K,K;D	K,K;A(G)(K),L;P	L,J;y	a1
C	F,m+0(FP)
C	K,64a;A	L,60a;A	J,(G)(K);C F,8a;U(H,J),16a;M ·gcasmFwdFn23505(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;C	64a,J;A	60a,G;A	G,(H)(J);C$1,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn23541(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;D	H,L;A(K)(L),L;I$87,L,N;D	N,N;Y(K)(N),N;O	N,a0
C	F,m+0(FP)
I$104,H,N;D	N,N;A(K)(N),N;AO$2,J,W;I	W<<2,W,W;I	W,N,N;A	N,76a;I$1,N,W;D	W,W;j(K)(W),J;I$16,N,N;D	N,N;C	N,80a;A(K)(N),G;C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn23059(SB)
C	m+0(FP),K
A	40(K),L;O	L,a1;C	32(K),F;C	80a,H;A	c,(F)(H);A	76a,H;D	H,H;C$189,J;AQ	J,(F)(H);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn23780(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,K;Y(G)(K),K;P$168,K;l	a0;I$32,J,J;D	J,J;AQ(G)(J),J;C	J,K;AS$31,K,a0;I$20,H,K;D	K,K;w(G)(K),L;I$24,H,H;D	H,H;A(G)(H),H;I$4,H,H;D	H,H;A(G)(H),H;SBFIZ$2,J,$16,J;I	J<<1,J,J;I	J,H,H;I$10,H,H;D	H,H;w(G)(H),H;v	H,L,H;AQ	H,(G)(K);a0:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn23819(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	G,L;C	L,64a;A(K)(L),L;I$4,G,N;D	N,N;A(K)(N),J;I$12,H,N;D	N,N;A(K)(N),N;I$104,N,N;D	N,N;A(K)(N),N;I$16,H,W;D	W,W;A(K)(W),W;AO$2,W,W;I	W<<2,W,W;I	N,W,N;d$4,N,N;D	N,N;A(K)(N),G;C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn23249(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;V	F,a1;C	32(K),G;C	64a,L;A(G)(L),J;C	K,F
A	l0+8(FP),H
C F,8a;U(H,J),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn23824(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;D	H,K;A(G)(K),H;I$20,H,K;D	K,K;A(G)(K),K;I$40,K,K;D	K,K;I$17,H,L;D	L,L;Y(G)(L),L;C(G)(K),J;C$144,K;AR	K,L;y	a1
C	F,m+0(FP)
C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn22916(SB)
C	m+0(FP),G
A	40(G),G;V	G,a0
Q(R)
a0:
Q(R)
a1:I$16,H,F;D	F,F;C$4,K;AQ	K,(G)(F);D	H,F;C	J,(G)(F)
Q(R)

TEXT ·Fn23825(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;D	H,K;A(G)(K),H;I$20,H,K;D	K,K;A(G)(K),K;I$104,K,K;D	K,K;I$17,H,L;D	L,L;Y(G)(L),L;C(G)(K),J;C$144,K;AR	K,L;y	a1
C	F,m+0(FP)
C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn22916(SB)
C	m+0(FP),G
A	40(G),G;V	G,a0
Q(R)
a0:
Q(R)
a1:I$16,H,F;D	F,F;C$4,K;AQ	K,(G)(F);D	H,F;C	J,(G)(F)
Q(R)

TEXT ·Fn23826(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;D	H,K;A(G)(K),H;I$20,H,K;D	K,K;A(G)(K),K;I$112,K,K;D	K,K;I$17,H,L;D	L,L;Y(G)(L),L;C(G)(K),J;C$144,K;AR	K,L;y	a1
C	F,m+0(FP)
C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn22916(SB)
C	m+0(FP),G
A	40(G),G;V	G,a0
Q(R)
a0:
Q(R)
a1:I$16,H,F;D	F,F;C$4,K;AQ	K,(G)(F);D	H,F;C	J,(G)(F)
Q(R)

TEXT ·Fn23876(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;I$16,K,L;D	L,L;AQ(G)(L),L;AM$31,L,a0;I$8,K,F;D	F,F;A(G)(F),F;S	a1;a0:
C	F,m+0(FP)
C$8,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a3;C	32(G),G;a1:V	F,a2;D	F,F;C(G)(F),H;I$1,H,H;C	H,(G)(F);a2:
Q(R)
a3:
Q(R)

TEXT ·Fn23882(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;I$16,K,L;D	L,L;AQ(G)(L),L;AM$31,L,a0;I$8,K,F;D	F,F;A(G)(F),F;S	a1;a0:
C	F,m+0(FP)
C$24,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a3;C	32(G),G;a1:V	F,a2;I$16,F,F;D	F,F;C(G)(F),H;I$1,H,H;C	H,(G)(F);a2:
Q(R)
a3:
Q(R)

TEXT ·Fn24030(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;D	H,N;A(L)(N),W;O	W,a3
C	F,m+0(FP)
A	G,l2+16(FP)
A	K,l3+20(FP)
C	N,80a;I$20,J,N;D	N,N;C	N,72a;A(L)(N),H;C	c,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn24028(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),K;V	F,a0;C	80a,N;C	F,W;C	K,L;S	a3;a0:C	72a,N;A(K)(N),H
A	l3+20(FP),N
D	N,N;C(K)(N),G;C	L,F
A	l2+16(FP),J
C F,8a;U(H,J),16a;C G,24a;M ·gcasmFwdFn24029(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a2;a1:
Q(R)
a2:C	32(K),L;C	80a,N;C	F,W;a3:A	W,(L)(N)
Q(R)

TEXT ·Fn24047(SB),$48-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
A	80(F),W;A	96(F),k;d	k,W,k;P$65536,k;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),k;d$32,W,W;A	W,80(F);I$32,H,W;D	W,W;I$12,H,Z;D	Z,Z;A(k)(Z),Z;t	56(F),(T,X);A(k)(W),H;u	X,Z;AH	a3;I	Z<<4,T,W;t(W),(W,AA);C	Ty9(SB),k;u	k,W;l	a2
C	F,m+0(FP)
C(AA),W;C	f,N;M(W)
C	m+0(FP),W
A	40(W),f;V	f,a1;C	c,F
A F,r0+40(FP)
Q(R)
a1:A	80(W),H;I$32,H,H;A	H,80(W)
A F,r0+40(FP)
Q(R)
a2:C	W,F;C	k,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn24050(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A	80(F),k;A	96(F),Z;d	Z,k,Z;P$65536,Z;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),Z;d$32,k,k;A	k,80(F);I$32,H,k;D	k,k;I$28,H,T;D	T,T;A(Z)(T),T;t	56(F),(X,g);A(Z)(k),H;u	g,T;AH	a3;I	T<<4,X,k;t(k),(k,AA);C	Ty15(SB),Z;u	Z,k;l	a2
C	F,m+0(FP)
C(AA),k;C	c,W;C	N,f;C	c,N;M(k)
C	m+0(FP),k
A	40(k),Z;V	Z,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(k),H;I$32,H,H;A	H,80(k)
A F,r0+32(FP)
Q(R)
a2:C	k,F;C	Z,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn24146(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),K;I$20,K,K;D	K,K;A(G)(K),H;A	H,68a;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn24021(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;O	F,a0;C	32(G),H;A	68a,J;I$16,J,J;D	J,J;C(H)(J),J
A	l1+12(FP),G
D	G,G;C	J,(H)(G);u$0,J;C$267,H;AB	LE,H,c,F;a0:
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn24154(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$56,H,K;D	K,K;A(G)(K),K;O	K,a2;I$24,H,K;D	K,K;A(G)(K),K;P$5,K;Ar	a1
C	F,m+0(FP)
I$48,H,K;D	K,K;A(G)(K),H;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn22902(SB);C 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a0;C	c,F
C F,r0+16(FP)
Q(R)
a0:
C F,r0+16(FP)
Q(R)
a1:I$52,H,H;D	H,H;A(G)(H),H;I$8,H,H;D	H,H;A(G)(H),H;I$24,H,H;D	H,H;C(G)(H),F
C F,r0+16(FP)
Q(R)
a2:I$8,K,H;D	H,H;C(G)(H),F
C F,r0+16(FP)
Q(R)

TEXT ·Fn24275(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$4,J,K;D	K,K;A(F)(K),K;I$8,H,L;D	L,L;C	c,(F)(L);I$20,H,L;D	L,L;A	G,(F)(L);I$28,H,G;D	G,G;A	c,(F)(G);I$16,H,G;D	G,G;A	c,(F)(G);D	H,G;C	c,(F)(G);I$24,H,G;D	G,G;A	K,(F)(G);I$12,H,H;D	H,H;A	J,(F)(H)
Q(R)

TEXT ·Fn24311(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;C	32(F),N;P$65536,L;AL	a0;M Hp2(SB);S	a6;a0:d$32,K,K;A	K,80(F);O	H,a1;C$2,H;S	a2;a1:D	H,K;A(N)(K),K;I$16,K,K;D	K,K;A(N)(K),K;t	56(F),(L,N);u	N,K;AH	a5;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a4
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;O	L,a3;C	F,H;C	K,F;a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AG$0;S	a6

TEXT ·Fn24318(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$1,J;AU	a1;C	32(F),G;I	J<<2,H,J;I$192,J,J;D	J,J;A(G)(J),J;O	J,a0;I$36,H,H;D	H,H;A(G)(H),H;I$24,H,H;D	H,H;Y(G)(H),H;s$16,H,H;r$4,H,$28,H;S	a2;a0:I$17,J,H;D	H,H;Y(G)(H),H;s$1,H,F
A F,r0+16(FP)
Q(R)
a1:C	c,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn24319(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),J;I$192,H,H;D	H,H;A(J)(H),H;O	H,a2;C	c,F;S	a1;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:D	H,G;A(J)(G),G;I$4,G,G;D	G,G;Y(J)(G),G;s$8,G,G;r$3,G,$29,G;O	G,a3;I$4,H,H;D	H,H;A(J)(H),H;O	H,a2;C	G,F;S	a1;a3:C	G,F;S	a1

TEXT ·Fn24337(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$192,J,L;D	L,L;A(K)(L),L;O	L,a0;C	c,F;S	a2;a0:I$12,L,N;D	N,N;A(K)(N),N;I$440,N,N;D	N,N;Y(K)(N),N;AM$2,N,a1;C	c,F;S	a2;a1:D	L,N;A(K)(N),N;I$44,N,N;D	N,N;A(K)(N),K;t	56(F),(N,W);u	W,K;AH	a5;I	K<<4,N,K;t(K),(K,AA);C	Ty4(SB),N;u	N,K;l	a4
C	F,m+0(FP)
C(AA),K;C	H,J;C	L,H;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a3;a2:
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	K,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn24346(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$4,H,J;D	J,J;w(F)(J),J;V	J,a0;D	H,H;A(F)(H),H;V	H,a0;D	H,G;A(F)(G),G;C$764702,K;P	K,G;l	a0;I$84,H,H;D	H,H;w(F)(H),G;P	J,G;Af	a0;d$1,J,J;AQ	J,(F)(H);a0:
Q(R)

TEXT ·Fn24374(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;V	H,a0;C	32(F),K;C	c,F;S	a2;a0:C	c,F;a1:
A F,r0+24(FP)
Q(R)
a2:I$4,H,L;D	L,L;A(K)(L),L;P	L,J;l	a3;P	F,G;y	a4;I$1,F,F;a3:I$28,H,H;D	H,H;A(K)(H),H;O	H,a2;S	a0;a4:C	H,F;S	a1

TEXT ·Fn24377(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;A	80(F),G;d$32,G,K;A	K,80(F);D	K,L;j	c,(J)(L);D	H,N;Y(J)(N),W;d$16,G,f;O	W,a0;C	c,W;S	ae;a0:I$1,H,k;C	K,Z;C	c,T;C	c,X;C	c,g;S	a2;a1:I$1,k,k;C	W,n;C	g,W;C	n,g;a2:d$48,W,n;s$255,n,n;P$9,n;AU	a4;AR$255,g;AE	EQ,n;P$0,X;AE	NE,q;AR	n,q;l	a8;AP$1,g,$8,g;I	g<<2,g,g;s$255,W,W;I	g,W,W;d$48,W,W;P$255,W;AU	a7;D	K,g;j	W,(J)(g);V	X,a3;C$1,X;S	a5;a3:P$3,T;Ah	a6;I$1,T,T;C$1,X;S	a5;a4:s$255,W,W;P$46,W;l	ad;V	X,ac;P$4,T;y	ab;I$1,K,W;D	W,W;j	c,(J)(W);I$1,K,K;C	c,W;C	c,X;a5:D	k,g;Y(J)(g),g;O	g,a1;S	a9;a6:C	Z,K;C	c,W;S	ae;a7:C	Z,K;C	c,W;S	ae;a8:C	Z,K;C	c,W;S	ae;a9:P$4,T;AL	aa;C	Z,K;C	c,W;S	ae;aa:A(J)(L),K;D	f,W;A	K,(J)(W);C	Z,K;C$1,W;S	ae;ab:C	Z,K;C	c,W;S	ae;ac:C	Z,K;C	c,W;S	ae;ad:C	Z,K;C	c,W;ae:A	f,80(F);P$0,W;Ah	ag;A	K,80(F);d$24,G,K;D	K,K;C	c,(J)(K);C	c,(J)(L);Y(J)(N),N;V	N,ai;P$58,N;l	af;I$1,H,W;D	W,W;Y(J)(W),W;P$58,W;l	c1;I$1,H,H;af:C	c,W;C	c,k;S	ak;ag:C$1,H;ah:A	G,80(F);C	H,F
A F,r0+16(FP)
Q(R)
ai:A	f,80(F);P$0,N;AE	GT,H;S	ah;aj:C	X,k;ak:I	W,G,Z;d$48,N,T;s$255,T,T;s$255,N,N;d$32,Z,X;P$10,T;Af	au;d$46,N,T;P$12,T;Ah	at;P$46,N;y	bi;P$58,N;l	c0;O	k,bh;I$1,H,N;D	N,N;Y(J)(N),N;C	N,k;V	k,c2;d$48,k,T;s$255,T,T;I$1,H,g;P$10,T;Af	al;s$255,N,N;P$46,N;y	bg;d$65,N,T;P$5,T;Ag	al;d$97,N,N;P$5,N;AU	bf;al:C	·_consts+1248(SB),N;I	k,N,k;D	k,k;Y(J)(k),k;I$2,H,T;D	T,T;Y(J)(T),T;s$15,k,k;C	T,n;V	n,bd;d$48,n,q;s$255,q,q;P$10,q;Af	an;s$255,T,T;d$46,T,q;P$12,q;Ah	am;P$46,T;y	b2;P$58,T;l	bc;I$3,H,H;S	as;am:d$65,T,q;P$5,q;Ag	an;d$97,T,T;P$5,T;AU	bc;an:I	n,N,T;D	T,T;Y(J)(T),T;s$15,T,T;I$3,H,n;D	n,n;Y(J)(n),n;v	k<<4,T,k;C	n,T;V	T,bb;d$48,T,q;s$255,q,q;P$10,q;Af	ap;s$255,n,n;d$46,n,q;P$12,q;Ah	ao;P$46,n;y	b3;P$58,n;l	ba;I$4,H,H;S	as;ao:d$65,n,q;P$5,q;Ag	ap;d$97,n,n;P$5,n;AU	ba;ap:I	T,N,T;D	T,T;Y(J)(T),T;s$15,T,T;I$4,H,n;D	n,n;Y(J)(n),n;v	k<<4,T,k;C	n,T;V	T,b9;d$48,T,q;s$255,q,q;P$10,q;Af	ar;s$255,n,n;d$46,n,q;P$12,q;Ah	aq;P$46,n;y	b4;P$58,n;l	b8;I$5,H,H;S	as;aq:d$65,n,q;P$5,q;Ag	ar;d$97,n,n;P$5,n;AU	b8;ar:I	T,N,N;D	N,N;Y(J)(N),N;s$15,N,N;I$5,H,T;D	T,T;Y(J)(T),T;v	k<<4,N,N;C	T,k;V	k,be;d$48,k,k;s$255,k,k;P$10,k;Af	b7;s$255,T,k;P$58,k;l	b5;I$6,H,H;C	N,k;as:C	X,N;S	b1;at:d$65,N,T;P$5,T;Ag	au;d$97,N,T;P$5,T;AU	c0;au:C	·_consts+1248(SB),T;I	T,N,N;D	N,N;Y(J)(N),N;I$1,H,g;D	g,g;Y(J)(g),g;s$15,N,N;C	g,n;V	n,by;d$48,n,q;s$255,q,q;P$10,q;Af	aw;s$255,g,g;d$46,g,q;P$12,q;Ah	av;P$46,g;y	bj;P$58,g;l	bx;I$2,H,H;C	N,T;C	X,N;C	k,X;C	T,k;S	b1;av:d$65,g,q;P$5,q;Ag	aw;d$97,g,g;P$5,g;AU	bx;aw:I	n,T,g;D	g,g;Y(J)(g),g;s$15,g,g;I$2,H,n;D	n,n;Y(J)(n),n;v	N<<4,g,N;C	n,g;V	g,bw;d$48,g,q;s$255,q,q;P$10,q;Af	ay;s$255,n,n;d$46,n,q;P$12,q;Ah	ax;P$46,n;y	bk;P$58,n;l	bv;I$3,H,H;C	N,T;C	X,N;C	k,X;C	T,k;S	b1;ax:d$65,n,q;P$5,q;Ag	ay;d$97,n,n;P$5,n;AU	bv;ay:I	g,T,g;D	g,g;Y(J)(g),g;s$15,g,g;I$3,H,n;D	n,n;Y(J)(n),n;v	N<<4,g,N;C	n,g;V	g,bu;d$48,g,q;s$255,q,q;P$10,q;Af	b0;s$255,n,n;d$46,n,q;P$12,q;Ah	az;P$46,n;y	bl;P$58,n;l	bt;I$4,H,H;C	N,T;C	X,N;C	k,X;C	T,k;S	b1;az:d$65,n,q;P$5,q;Ag	b0;d$97,n,n;P$5,n;AU	bt;b0:I	g,T,T;D	T,T;Y(J)(T),T;s$15,T,T;I$4,H,g;D	g,g;Y(J)(g),g;v	N<<4,T,N;C	g,T;V	T,bs;d$48,T,T;s$255,T,T;P$10,T;Af	br;s$255,g,T;P$58,T;l	bm;I$5,H,H;C	N,T;C	X,N;C	k,X;C	T,k;b1:P$14,W;AU	c1;r$8,k,$24,T;D	N,N;j	T,(J)(N);d$31,Z,N;D	N,N;j	k,(J)(N);D	H,N;Y(J)(N),N;I$2,W,W;O	N,aj;S	c2;b2:C	X,H;S	bn;b3:C	X,H;S	bn;b4:C	X,H;S	bn;b5:P$46,k;l	b6;C	X,H;S	bn;b6:C	c,N;S	ai;b7:C	c,N;S	ai;b8:C	c,N;S	ai;b9:C	k,N;S	be;ba:C	c,N;S	ai;bb:C	k,N;S	be;bc:C	c,N;S	ai;bd:C	k,N;be:C	X,H;S	bz;bf:C	c,N;S	ai;bg:C	X,H;S	bn;bh:C	c,N;S	ai;bi:C	H,g;C	X,H;C	k,X;S	bn;bj:C	H,g;C	X,H;C	k,X;S	bn;bk:C	H,g;C	X,H;C	k,X;S	bn;bl:C	H,g;C	X,H;C	k,X;S	bn;bm:P$46,T;l	bq;C	H,g;C	X,H;C	k,X;bn:P$12,W;AU	bp;A	80(F),N;d$4,N,k;D	k,k;j	c,(J)(k);D	g,Z;Y(J)(Z),Z;O	Z,bo;C	c,H;S	co;bo:I$1,g,T;d$4,N,N;C	c,g;C	c,n;C	c,q;S	cc;bp:C	c,N;S	ai;bq:C	c,N;S	ai;br:C	c,N;S	ai;bs:C	X,H;C	k,X;S	bz;bt:C	c,N;S	ai;bu:C	X,H;C	k,X;S	bz;bv:C	c,N;S	ai;bw:C	X,H;C	k,X;S	bz;bx:C	c,N;S	ai;by:C	X,H;C	k,X;bz:P$14,W;AU	c1;r$8,N,$24,k;D	H,H;j	k,(J)(H);d$31,Z,H;D	H,H;j	N,(J)(H);I$2,W,W;S	c2;c0:C	c,N;S	ai;c1:C	c,N;S	ai;c2:V	X,c4;P$16,W;y	c1;I	W,G,H;d	X,H,N;d$32,N,N;P$0,N;Aj	c5;d	H,X,W;I$32,W,W;s$3,N,k;AY$4,W;AU	c3;C$-1,W;S	ca;c3:C$1,N;S	c6;c4:P$16,W;l	c1;c5:C(J)(K),H;d$8,G,K;D	K,K;C	H,(J)(K);C(J)(L),H;D	f,K;C	H,(J)(K);C$1,N;S	ai;c6:d	N,G,W;d	N,H,H;d$16,W,N;d$32,H,H;S	c8;c7:d$1,k,k;d$1,N,N;d$1,H,H;c8:D	N,W;D	H,Z;Y(J)(Z),T;j	T,(J)(W);j	c,(J)(Z);P$1,k;l	c7;S	c5;c9:d$4,W,W;ca:I	G,W,Z;d$16,Z,T;I	H,W,X;d$32,X,g;D	T,T;D	g,g;Y(J)(g),n;j	n,(J)(T);j	c,(J)(g);d$33,X,T;D	T,T;Y(J)(T),g;d$17,Z,n;D	n,n;j	g,(J)(n);j	c,(J)(T);d$34,X,T;d$18,Z,g;D	g,g;D	T,T;Y(J)(T),n;j	n,(J)(g);j	c,(J)(T);d$35,X,T;D	T,T;Y(J)(T),X;d$19,Z,Z;D	Z,Z;j	X,(J)(Z);j	c,(J)(T);s$2147483644,N,Z;I	Z,W,Z;P$3,Z;l	c9;V	k,c5;C$4,Z;d	W,Z,N;S	c6;cb:I$1,T,T;C	Z,AC;C	q,Z;C	AC,q;cc:d$48,Z,AC;s$255,AC,AC;P$9,AC;AU	ce;AR$255,q;AE	EQ,AC;AR	AC,n;l	ci;AP$1,q,$8,q;I	q<<2,q,q;I	Z,q,Z;d$48,Z,Z;P$255,Z;AU	ch;D	N,q;j	Z,(J)(q);V	n,cd;C$1,n;S	cf;cd:P$3,g;Ah	cg;I$1,g,g;C$1,n;S	cf;ce:V	n,cn;P$46,Z;l	cm;P$4,g;y	cl;I$1,N,Z;D	Z,Z;j	c,(J)(Z);I$1,N,N;C	c,Z;C	c,n;cf:D	T,q;Y(J)(q),q;O	q,cb;S	cj;cg:C	c,H;S	co;ch:C	c,H;S	co;ci:C	c,H;S	co;cj:P$4,g;AL	ck;C	c,H;S	co;ck:A(J)(k),N;D	H,H;A	N,(J)(H);C$1,H;S	co;cl:C	c,H;S	co;cm:C	c,H;S	co;cn:C	c,H;co:V	H,cp;I$4,W,W;S	c2;cp:C	c,N;S	ai

TEXT ·Fn24381(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;I$17,L,L;D	L,L;Y(K)(L),L;AS$0,L,a0;C	c,F;S	a3;a0:I$17,H,L;D	L,L;Y(K)(L),K;AM$0,K,a1;C	c,F;S	a3;a1:
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C F,8a;U(H,J),16a;M ·gcasmFwdFn24334(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2
A	l1+12(FP),H
A	l2+16(FP),J
C$2,K;C$1,L;C	F,N;C	G,F;C	N,G;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn24996(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:
A F,r0+24(FP)
Q(R)

TEXT ·Fn24415(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a1;C	32(F),G;D	H,K;A(G)(K),K;V	K,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C	c,H;S	a4;a0:C	c,F;S	a2;a1:C	c,F;a2:
A F,r0+16(FP)
Q(R)
a3:C	G,F
A	l1+12(FP),J
C	K,G;C	N,H;C	L,K;a4:A	H,64a;A	K,68a;I$4,K,K;D	K,K;A(G)(K),K;I$100,K,K;D	K,K;A(G)(K),G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;A	68a,L;I$12,L,L;D	L,L;P$0,F;AE	EQ,N;A	64a,W;I	N,W,N;A(K)(L),L;O	L,a3;C	N,F;S	a2

TEXT ·Fn24446(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a2;C	32(F),L;I$4,H,N;D	N,N;A(L)(N),N;r$5,N,$27,N;AM$0,N,a0;I$40,H,N;D	N,N;A(L)(N),N;V	N,a0;I$48,H,W;D	W,W;t	56(F),(f,k);A(L)(W),K;u	k,N;AH	a4;I	N<<4,f,L;t(L),(L,AA);C	Ty12(SB),H;u	H,L;l	a3
C	F,m+0(FP)
C(AA),L;C	J,H;C$5,J;C$2,G;M(L)
C	m+0(FP),L
A	40(L),L;O	L,a1;a0:
Q(R)
a1:
Q(R)
a2:
Q(R)
a3:C	L,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn24448(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a2;C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;r$5,L,$27,L;AM$0,L,a0;I$44,H,L;D	L,L;A(K)(L),L;V	L,a0;I$48,H,N;D	N,N;t	56(F),(W,f);A(K)(N),G;u	f,L;AH	a4;I	L<<4,W,K;t(K),(K,AA);C	Ty14(SB),H;u	H,K;l	a3
C	F,m+0(FP)
C(AA),K;C	J,H;C$5,J;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)
a2:
Q(R)
a3:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn24449(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$40,H,L;D	L,L;A(K)(L),L;V	L,a2;I$4,L,N;D	N,N;A(K)(N),N;D	N,N;A	J,W;s$31,W,W;Ac	W,N,N;AM$0,N,a0;I$44,L,N;D	N,N;A(K)(N),N;V	N,a0;I$48,L,L;D	L,L;t	56(F),(W,f);A(K)(L),G;u	f,N;AH	a4;I	N<<4,W,K;t(K),(K,AA);C	Ty14(SB),L;u	L,K;l	a3
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)
a2:
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn24522(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),J
I$96,J,H;I$1,F,G
C	m+0(FP),F
A	l1+12(FP),J
A	l2+16(FP),K
A	l3+20(FP),L
C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn24532(SB);A 40a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;V	F,a0;C	c,F;S	a3;a0:C	J,F
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
t	56(J),(G,K)
A	l3+20(FP),L
u	K,L;AH	a5;I	L<<4,G,K;t(K),(K,AA);C	Ty14(SB),H;u	H,K;l	a4;C(AA),K;I$1,F,L;C	J,F
A	l1+12(FP),H
C	L,J
A	l2+16(FP),G
M(K)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:C$27,F;a3:
A F,r0+24(FP)
Q(R)
a4:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn24562(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C$5040,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;O	F,a0;C	c,H;S	a4;a0:A	F,76a;I$92,F,K;D	K,K;A	c,(G)(K);I$36,F,K;D	K,K;A	c,(G)(K);I$32,F,K;D	K,K;C$16653,L;A	L,(G)(K);I$28,F,K;D	K,K;C$16654,L;A	L,(G)(K);I$8,F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn803(SB)
C	m+0(FP),F
C	32(F),J;A	76a,G;D	G,K;C	c,(J)(K);I$260,G,K;D	K,K;C	c,(J)(K);I$48,G,K;D	K,K;C	c,(J)(K);I$100,G,K;D	K,K;A	c,(J)(K);I$596,G,K;D	K,K;C	c,(J)(K);I$64,G,K;D	K,K;C	c,(J)(K);I$252,G,K;D	K,K;A	c,(J)(K);I$140,G,K;D	K,K;C	c,(J)(K);I$156,G,K;D	K,K;C	c,(J)(K);I$116,G,K;D	K,K;C	c,(J)(K);I$124,G,K;D	K,K;C	c,(J)(K);I$584,G,K;D	K,K;A	c,(J)(K);I$576,G,K;D	K,K;C	c,(J)(K);I$568,G,K;D	K,K;C	c,(J)(K);I$560,G,K;D	K,K;C	c,(J)(K);I$60,G,K;D	K,K;A	c,(J)(K);I$76,G,K;D	K,K;C$64424509456,L;C	L,(J)(K);I$84,G,K;D	K,K;C$17179869195,L;C	L,(J)(K);I$588,G,K;D	K,K;A(J)(K),L;s$-4096,L,L;v$16,L,L;A	L,(J)(K);I$608,G,K;D	K,K;A	c,(J)(K);I$268,G,K;D	K,K;C$63,L;A	L,(J)(K);I$172,G,K;D	K,K;C	c,(J)(K);I$72,G,G;D	G,G;A	c,(J)(G);C$740,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;O	F,a1;C	c,F;S	a2;a1:A	F,72a;C	G,80a;C	F,H;C$740,G;C	J,F;C	c,J;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	72a,F;I$716,F,K;D	K,K;C	80a,L;j	c,(L)(K);I$192,F,K;D	K,K;C$1,N;j	N,(L)(K);I$196,F,K;D	K,K;C$24654496,N;A	N,(L)(K);I$736,F,K;D	K,K;A	c,(L)(K);I$732,F,K;D	K,K;C$16653,N;A	N,(L)(K);I$728,F,K;D	K,K;C$16654,N;A	N,(L)(K);I$452,F,K;D	K,K;C$24778156,N;A	N,(L)(K)
C	m+0(FP),J
C	L,G;a2:A	76a,H;I$604,H,K;D	K,K;A	F,(G)(K);V	F,a3;I$552,H,K;D	K,K;A	c,(G)(K);I$544,H,K;D	K,K;C	c,(G)(K);a3:O	F,a4;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),G;C	c,H;a4:C	·_consts+1256(SB),J
A	l1+12(FP),K
I	K,J,J;D	J,J;A	H,(G)(J);P$0,H;C$27,H;AB	EQ,H,c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn24614(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$8,G,G;D	G,G;I$4,J,L;D	L,L;A(K)(L),J;A(K)(G),G;A	G,68a;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn25435(SB);A 32a,F
C	m+0(FP),G
C	32(G),G;O	F,a0;C	c,H;S	a2;a0:I$92,F,H;D	H,H;Y(G)(H),H;AM$1,H,a1;C	c,H;S	a2;a1:I$44,F,H;D	H,H;A(G)(H),H;a2:V	H,a4
A	l1+12(FP),J
I$8,J,J;D	J,J;Y(G)(J),J;P$1,J;l	a4;A	68a,J;I$104,J,K;I$4,H,H;D	H,H;D	K,K;A(G)(H),H;A(G)(K),K;V	K,a4;I$112,J,J;D	J,J;A(G)(J),J;O	J,a3;C	G,80a;A	H,76a;A	K,72a;A	J,64a;M ·gcasmH218(SB);A	76a,H;A	64a,J;C	80a,G;A	72a,K;a3:V	J,a6;UDIVW	J,H,L;MSUBW	J,H,L,J;I	J<<2,K,J;S	a5;a4:C	c,F
A F,r0+24(FP)
Q(R)
a5:D	J,J;A(G)(J),J;V	J,a4;I$8,J,K;D	K,K;A(G)(K),K;P	H,K;l	a5;S	a4;a6:M	Tdiv(SB);AG$0

TEXT ·Fn24687(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$16,H,G;D	G,G;C	·_consts+1264(SB),L;A(K)(L),L;t	56(F),(N,W);A(K)(G),H;u	W,L;AH	a3;I	L<<4,N,K;t(K),(K,AA);C	Ty1(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C	G,32a;C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1
Q(R)
a1:C	32(J),F;C	32a,H;A	c,(F)(H);A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn24776(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),J;A	96(F),K;d	K,J,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:d$32,J,J;A	J,80(F);V	G,a1
C	F,m+0(FP)
A	G,l2+16(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn24995(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),G;C	·_consts+1264(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),H;u	H,G;l	a3;C(AA),J
A	l2+16(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	J,F;a1:A	80(F),H;I$32,H,H;A	H,80(F)
Q(R)
a2:
Q(R)
a3:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn24782(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;d	G,J,G;P$65536,G;AL	a0;M Hp2(SB);S	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
d$32,J,J;A	J,80(F);C F,8a;A H,16a;M ·gcasmFwdFn25170(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G;C	·_consts+1264(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),H;u	H,G;l	a3;C(AA),J
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn24798(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P	H,J;y	ad;O	H,a0;C	c,G;S	ac;a0:O	J,a1;C	c,G;S	ac;a1:C	32(F),G;D	H,K;A(G)(K),K;D	J,L;A(G)(L),L;P	K,L;y	a2;C	c,G;S	ac;a2:I$20,H,K;D	K,K;w(G)(K),K;I$20,J,L;D	L,L;w(G)(L),L;P	K,L;y	a3;C	c,G;S	ac;a3:I$22,H,K;D	K,K;Y(G)(K),K;s$1,K,L;I$22,J,N;D	N,N;Y(G)(N),N;s$1,N,W;P	L,W;y	a4;C	c,G;S	ac;a4:C	K,L;AD	N,L,L;AR$6,L;y	a5;C	c,G;S	ac;a5:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$4,J,L;D	L,L;I$4,H,N;D	N,N;A(G)(L),L;A(G)(N),G;AS$0,K,a7;C	G,H;C	L,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25109(SB);A 24a,F;V	F,a6
C	m+0(FP),F
C	32(F),G;S	a9;a6:C	c,G;S	ac;a7:C	G,H;C	L,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F;V	F,a8;C	c,G;S	ac;a8:
C	m+0(FP),F
C	32(F),G;a9:
A	l0+8(FP),K
I$16,K,L;D	L,L;A(G)(L),L
A	l1+12(FP),N
I$16,N,W;D	W,W;A(G)(W),W;P	L,W;y	aa;C	c,G;S	ac;aa:V	L,ab;C$1,G;S	ac;ab:I$8,K,K;D	K,K;A(G)(K),H;I$8,N,K;D	K,K;A(G)(K),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25109(SB);A 24a,F;P$0,F;AE	NE,G;ac:C	G,F
A F,r0+16(FP)
Q(R)
ad:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn2480(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$28,H,L;D	L,L;I$32,H,N;D	N,N;A(K)(L),L;A(K)(N),K;V	K,a0
A	J,l1+12(FP)
A	G,l2+16(FP)
A	L,76a;C	N,80a;I$36,H,J;C	L,H;C	K,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;C	80a,L;A	c,(K)(L)
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,L;a0:C	L,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a1
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn24807(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),F;AS$63,J,a0;I$1128,H,G;D	G,G;C	J,(F)(G);I$1564,H,H;D	H,H;Y(F)(H),J;v$2,J,J;j	J,(F)(H)
Q(R)
a0:I$1128,H,J;D	J,J;C	c,(F)(J);I$1564,H,H;D	H,H;Y(F)(H),J;C$253,G;s	G,J,J;j	J,(F)(H)
Q(R)

TEXT ·Fn24808(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),F;AS$63,J,a0;I$1232,H,G;D	G,G;C	J,(F)(G);I$1564,H,H;D	H,H;Y(F)(H),J;v$4,J,J;j	J,(F)(H)
Q(R)
a0:I$1232,H,J;D	J,J;C	c,(F)(J);I$1564,H,H;D	H,H;Y(F)(H),J;C$251,G;s	G,J,J;j	J,(F)(H)
Q(R)

TEXT ·Fn24857(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;A(G)(K),H;C$8746198,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;A	F,68a
A	l0+8(FP),H
C	F,J;C	c,K;C	G,F;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn24830(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	32(L),H;A	68a,J;I$152,J,J;D	J,J;Y(H)(J),J
A	l1+12(FP),G
D	G,G;P$0,J;AE	EQ,J;j	J,(H)(G)
A F,r0+16(FP)
Q(R)
a2:C$2,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn2486(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),N;V	N,a1;I$32,H,W;D	W,W;A(K)(W),G;V	G,a0
A	H,l0+8(FP)
C	L,80a;C	W,72a;I$36,H,J;C	N,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	72a,J;A	c,(K)(J)
A	l0+8(FP),H
C	80a,L;a0:A	c,(K)(L);a1:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn24921(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C$8398516,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn24524(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a4;V	F,a3;C	32(G),K;I$20,F,L;D	L,L;A(K)(L),N;I$16,F,W
A	l1+12(FP),f
P	N,f;Af	a1;V	N,a0;D	W,F;A(K)(F),F;D	F,F;j	c,(K)(F);a0:A	c,(K)(L)
Q(R)
a1:d	f,N,k;P	k,N;Af	a3;y	a3;O	k,a2;D	W,F;A(K)(F),F;D	F,F;j	c,(K)(F);A	c,(K)(L);S	a3;a2:C	K,96a;C	L,88a;A	k,76a;D	W,L;C	L,80a;A(K)(L),H;I	N,f,K;d	N,K,K;I	H,K,J;C	G,F;C	k,G;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);C	88a,K;A	76a,L;C	96a,N;A	L,(N)(K);C	80a,K;A(N)(K),K;I	L,K,K;D	K,K;j	c,(N)(K);a3:
Q(R)
a4:
Q(R)

TEXT ·Fn24938(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;A(G)(K),H;C$8746280,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;A	F,68a
A	l0+8(FP),H
C	F,J;C	c,K;C	G,F;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn24830(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	32(L),H;A	68a,J;I$88,J,J;D	J,J;A(H)(J),J
A	l1+12(FP),G
D	G,G;P$0,J;AE	EQ,J;j	J,(H)(G)
A F,r0+16(FP)
Q(R)
a2:C$2,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn24978(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),J;A	96(F),K;d	K,J,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
d$32,J,J;A	J,80(F);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn25153(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G;C	·_consts+1264(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),H;u	H,G;l	a3;C(AA),J
A	l2+16(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn25064(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a1;C	32(H),G
A	l0+8(FP),K
D	K,K;A	F,(G)(K);V	F,a4;C	K,64a;C$24236444,J;C	F,G;C	H,F;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn17991(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;V	F,a0;C	c,F;S	a3;a0:C	32(G),J;C	64a,K;A(J)(K),H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C$2,F;a3:
A F,r0+16(FP)
Q(R)
a4:C$27,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn25136(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$348,H,J;D	J,J;A(F)(J),J;I$1936,H,G;D	G,G;A	J,(F)(G);I$296,H,J;D	J,J;A(F)(J),J;I$1940,H,G;D	G,G;A	J,(F)(G);I$2164,H,J;D	J,J;A(F)(J),G;I$2163,H,H;D	H,H;Y(F)(H),H;s$-65537,G,G;P$4,H;C$65536,H;AB	EQ,H,c,H;v	H,G,H;A	H,(F)(J)
Q(R)

TEXT ·Fn25190(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),J
I$44,J,H;I$1,F,G
C	m+0(FP),F
A	l1+12(FP),J
A	l2+16(FP),K
A	l3+20(FP),L
C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn24532(SB);A 40a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;V	F,a0;C	c,F;S	a3;a0:C	J,F
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
t	56(J),(G,K)
A	l3+20(FP),L
u	K,L;AH	a5;I	L<<4,G,K;t(K),(K,AA);C	Ty14(SB),H;u	H,K;l	a4;C(AA),K;I$1,F,L;C	J,F
A	l1+12(FP),H
C	L,J
A	l2+16(FP),G
M(K)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:C$27,F;a3:
A F,r0+24(FP)
Q(R)
a4:C	K,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn25282(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),J;A	J,64a;d$16,J,J;A	J,68a;A	J,80(F);C$6,H;C F,8a;A H,16a;M ·gcasmFwdFn18779(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),L;A	64a,N;d$12,N,N;D	N,N;A	F,(L)(N);A	68a,K;D	K,N;C$9256246,W;A	W,(L)(N);C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
C$8609615,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn24725(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	64a,H;A	H,80(L)
A F,r0+16(FP)
Q(R)

TEXT ·Fn25305(SB),$48-12
E
C m+0(FP),F
C	32(F),G;C	·_consts+1272(SB),K;Y(G)(K),L;V	L,a0;C$1,F;S	a2;a0:C$1,L;j	L,(G)(K);C	·_consts+1280(SB),K;A(G)(K),K;I$16,K,K;D	K,K;A(G)(K),G;O	G,a1;C$1,F;S	a2;a1:t	56(F),(K,L);u	L,G;AH	a5;I	G<<4,K,G;t(G),(G,AA);C	Ty0(SB),H;u	H,G;l	a4
C	F,m+0(FP)
C(AA),H;M(H)
C	m+0(FP),H
A	40(H),H;O	H,a3;a2:
A F,r0+8(FP)
Q(R)
a3:C	c,F
A F,r0+8(FP)
Q(R)
a4:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn25359(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+1288(SB),J;A(H)(J),G;I$1,G,G;A	G,(H)(J);C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn25361(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a5;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
d$32,K,K;A	K,80(F);C	G,H;C	c,J;C$1,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn25378(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),G;C	·_consts+1264(SB),K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),H;u	H,G;l	a3;C(AA),J
A	l2+16(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn25379(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$36,J,K;D	K,K;A(G)(K),K;I$8,K,K;D	K,K;Y(G)(K),G;AR$48,G;y	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,H;C$8746260,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;V	F,a0;C	32(G),H;I$52,F,F;D	F,F;A(H)(F),F;V	F,a0;D	F,F
A	l0+8(FP),J
A	J,(H)(F);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn25396(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,N;A	N,80(F);d$4,L,L;D	L,L;A	G,(K)(L);C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn24726(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:A	68a,H;A	H,80(K);P$2,F;C$100,H;C$27,J;AB	EQ,H,J,H;P$0,F;AB	NE,H,c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn25406(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	96(F),L;d	L,K,L;C	32(F),N;P$65536,L;AL	a0;M Hp2(SB);S	a5;a0:d$32,K,K;A	K,80(F);V	H,a1;C	·_consts+1304(SB),K;A(N)(K),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a3
C	F,m+0(FP)
C(AA),K;C	J,G;C	c,J;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a2
Q(R)
a1:C	F,K;a2:A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn25420(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,H;A(J)(H),G;D	G,K;Y(J)(K),K;P$10,K;y	a0;P$13,K;l	a1;a0:I$1,G,G;A	G,(J)(H);C	c,F;S	a2;a1:C$6,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn25422(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;O	J,a0;I$4,H,H;D	H,H;A(G)(H),H;P$0,H;AE	NE,H;S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$4,H,K;D	K,K;A(G)(K),G;A	G,68a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	68a,J;P	J,F;l	a3
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),J
D	J,J;A(H)(J),J;V	F,a2;D	J,G;Y(H)(G),G;V	G,a1;I$1,J,K;d$1,F,L
A	l1+12(FP),J
S	a8;a1:
A	l1+12(FP),F
C	c,J;S	a6;a2:C	c,F;S	a5;a3:C	c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)
a5:P$0,F;AE	EQ,F
A F,r0+16(FP)
Q(R)
a6:D	F,G;Y(H)(G),H;d	H,J,F;S	a5;a7:I$1,K,K;d$1,L,L;a8:D	J,N;Y(H)(N),N;P	N,G;l	a9;V	N,a9;V	L,a9;D	K,G;Y(H)(G),G;I$1,J,J;O	G,a7;C	c,G;a9:C	J,F;C	G,J;S	a6

TEXT ·Fn25436(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$16,H,J;D	J,J;C$24610599,G;A	G,(F)(J);I$12,H,J;D	J,J;A	G,(F)(J);I$8,H,J;D	J,J;A	G,(F)(J);I$4,H,J;D	J,J;A	G,(F)(J);D	H,H;A	G,(F)(H)
Q(R)

TEXT ·Fn25438(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$16,H,K;D	K,K;A	J,(F)(K);I$4,H,K;D	K,K;A	J,(F)(K);I$12,H,L;D	L,L;A	J,(F)(L);I$8,H,L;D	L,L;A	J,(F)(L);D	H,H;A	J,(F)(H);V	G,a0;I	G,J,H;A	H,(F)(K);a0:
Q(R)

TEXT ·Fn25463(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$4,H,G;D	G,G;A(F)(G),K;V	K,a0;I$88,K,K;D	K,K;A	J,(F)(K);S	a1;a0:D	H,K;A	J,(F)(K);a1:A	J,(F)(G);I$8,H,H;D	H,H;A(F)(H),J;I$1,J,J;A	J,(F)(H)
Q(R)

TEXT ·Fn25522(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$24,H,K;D	K,K;A(G)(K),K;V	K,a0;I$4,H,K;D	K,K;A(G)(K),K;I$16,H,L;D	L,L;C(G)(L),L;I$28,H,N;D	N,N;A(G)(N),N;C$64,W;d	N,W,W;A	J,J;AD	L,J,L;AD	L>>33,L,L;C$-49064778989728563,f;Aq	L,f,L;AD	L>>33,L,L;C$-4265267296055464877,f;Aq	L,f,L;AD	L>>33,L,L;D	W,W;Ac	W,L,L;I	L<<2,K,W;D	W,W;A(G)(W),W;V	W,a0;D	H,W;A(G)(W),W;C$1,F;S	a6;a0:C	c,F;a1:O	F,a2;C$-1,H;S	a4;a2:I$92,F,H;D	H,H;Y(G)(H),H;AM$1,H,a3;C$-1,H;S	a4;a3:I$64,F,H;D	H,H;A(G)(H),H;P$0,H;AB	GT,H,c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)
a5:C	f,F;a6:I	L<<3,W,f;D	f,f;C(G)(f),f;u	f,J;y	a7;I$1,F,f;I$1,L,L;C	N,k;s$31,k,k;C$-1,Z;AO	k,Z,k;A	k,k;BIC	k,L,L;I	L<<2,K,k;D	k,k;A(G)(k),k;P	f,k;AH	a5;S	a0;a7:I$8,H,H;D	H,H;A(G)(H),H;I	L<<2,H,H;D	H,H;A(G)(H),F;S	a1

TEXT ·Fn25524(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$24,H,K;D	K,K;A(G)(K),K;V	K,a0;I$4,H,K;D	K,K;A(G)(K),K;I$16,H,L;D	L,L;C(G)(L),L;I$28,H,N;D	N,N;A(G)(N),N;C$64,W;d	N,W,W;A	J,J;AD	L,J,L;AD	L>>33,L,L;C$-49064778989728563,f;Aq	L,f,L;AD	L>>33,L,L;C$-4265267296055464877,f;Aq	L,f,L;AD	L>>33,L,L;D	W,W;Ac	W,L,L;I	L<<2,K,W;D	W,W;A(G)(W),W;V	W,a0;D	H,W;A(G)(W),W;C$1,F;S	a6;a0:C	c,F;a1:O	F,a2;C$-1,H;S	a4;a2:I$92,F,H;D	H,H;Y(G)(H),H;AM$1,H,a3;C$-1,H;S	a4;a3:I$60,F,H;D	H,H;A(G)(H),H;P$0,H;AB	GT,H,c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)
a5:C	f,F;a6:I	L<<3,W,f;D	f,f;C(G)(f),f;u	f,J;y	a7;I$1,F,f;I$1,L,L;C	N,k;s$31,k,k;C$-1,Z;AO	k,Z,k;A	k,k;BIC	k,L,L;I	L<<2,K,k;D	k,k;A(G)(k),k;P	f,k;AH	a5;S	a0;a7:I$8,H,H;D	H,H;A(G)(H),H;I	L<<2,H,H;D	H,H;A(G)(H),F;S	a1

TEXT ·Fn25573(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$89,H,G;D	G,G;Y(J)(G),G;AM$6,G,a0;C$-1,F;S	a2;a0:I$8,H,G;D	G,G;C(J)(G),G;CMN$1,G;y	a1;I$16,H,H;D	H,H;C(J)(H),H;u	G,H;y	a1;C$-1,F;S	a2;a1:C	c,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn25716(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
j(F),z;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn14035(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;AS$31,F,a0;C	F,H;S	a2;a0:C	32(L),H;C	·_consts+944(SB),J;A(H)(J),H;P$6,H;l	a1;C$-6,H;S	a2;a1:C	c,J;d	H,J,J;P$27,H;C$-6,H;AB	EQ,H,J,H;a2:C	H,F
A F,r0+32(FP)
Q(R)
a3:C	c,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn25723(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	J,G;A	c,(F)(G);I$8,J,G;D	G,G;A	H,(F)(G);D	H,G;I$4,J,K;D	K,K;A(F)(G),L;A	J,(F)(G);A	L,(F)(K);V	L,a0;D	L,H;A	J,(F)(H)
Q(R)
a0:I$4,H,H;D	H,H;A	J,(F)(H)
Q(R)

TEXT ·Fn25784(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
V	H,a4
C	F,m+0(FP)
V	G,a0;C$-1,K;UDIVW	G,K,K;P	K,J;AH	a1;a0:AK	G,J,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25829(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a5;S	a2;a1:C$9556752,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn25808(SB)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)
a4:C	c,F;a5:
A F,r0+24(FP)
Q(R)

TEXT ·Fn25794(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$256,H,H;D	H,H;A(F)(H),G;O	G,a2;I$7,J,J;P$9,J;AU	a0;C	·_consts+1312(SB),G;I	J<<2,G,J;D	J,J;A(F)(J),J;S	a1;a0:C$8984415,J;a1:A	J,(F)(H);a2:
Q(R)

TEXT ·Fn25809(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),L;A	L,64a;d$16,L,G;A	G,80(F);D	G,L;A	H,(K)(L);C	·_consts+1320(SB),L;A(K)(L),H;A	H,68a;C$8626059,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37939(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;O	K,a0;C$10,H;A	68a,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37942(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:
Q(R)
a1:A	64a,F;A	F,80(G)
Q(R)

TEXT ·Fn25814(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$222,H,K;D	K,K;Y(G)(K),K;AM$5,K,a1;I$180,H,K;D	K,K;A(G)(K),G;V	G,a0;t	56(F),(K,L);u	L,G;AH	a5;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a4;C(AA),G;M(G)
C	m+0(FP),G
A	40(G),G;O	G,a2
Q(R)
a0:C	J,H;C F,8a;A H,16a;M ·Fn25809(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a1:C F,8a;U(H,J),16a;M ·gcasmFwdFn25806(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;M Hp2(SB);S	a3;a2:
Q(R)
a3:S	a3;a4:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn25888(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
j(F),z;V	H,a0;V	J,a0;C	32(F),F;I$160,J,H;D	H,H;j	L,(F)(H);I$156,J,H;D	H,H;A	K,(F)(H);I$152,J,H;D	H,H;A	G,(F)(H);I$8,J,H;D	H,H;A(F)(H),J;v$128,J,J;A	J,(F)(H);a0:
Q(R)

TEXT ·Fn26020(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;d	J,K,K;P$8,K;Af	a0;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;I	J,H,H;D	H,H;Aa$16,K,J;AD	J,K,J;C$4278255360,L;s	L,J,J;Aa$8,K,K;AD	J>>8,K,J;A	J,(G)(H);C	c,F;S	a1;a0:C$29,F;a1:
A F,r0+16(FP)
Q(R)

TEXT ·Fn2603(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C	c,H;S	a2;a0:P$30,J;AU	a1;C	32(F),G;t	·_consts+96(SB),(K,L);I	K,J,K;D	K,K;Y(G)(K),K;I	H,L,L;D	L,L;A	K,(G)(L);t	·_consts+112(SB),(K,L);I	J<<2,K,J;D	J,J;A(G)(J),J;I	H,L,H;D	H,H;A	J,(G)(H);a1:AE	LS,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26036(SB),$144-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;I$8,H,N;D	N,N;C	N,112a;A(L)(N),W;I$12,H,f;D	f,f;A(L)(f),k;P	W,k;l	a4;I$4,H,k;D	k,k;A(L)(k),k;AK	W,k,k;v	W,k,W;AM$31,W,a0;C	c,W;S	a5;a0:C	f,104a;A	k,88a;D	H,J;C	J,96a;I	k,k,H;A(L)(J),J;A	J,76a;C F,8a;A H,16a;M ·gcasmFwdFn25953(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;O	F,a1;C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),K
C	112a,N;C	c,W;C	G,L
A	l2+16(FP),G
S	a5;a1:C	G,120a;C	96a,K;A	F,(G)(K);A	88a,H;V	H,a2;I	F,H,K;C	J,F;C	c,J;C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	88a,H
C	m+0(FP),J
C	120a,G;C	96a,K;a2:V	H,a3;A(G)(K),K;C	J,F;A	76a,J;C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),J
C	120a,G;a3:C	104a,K;A(G)(K),L;I	L,L,L;A	L,(G)(K);C	J,F;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),L;C	112a,J;A(L)(J),W
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	112a,N;a4:I$1,W,f;A	f,(L)(N);D	H,f;A(L)(f),f;I$4,H,k;D	k,k;A(L)(k),k;AI	W,f,k,W;a5:V	W,ae;A	W,92a;V	G,aa;I$4,W,f;D	f,f;A(L)(f),k;P	k,G;l	a6;D	W,f;A(L)(f),f;S	a9;a6:C	f,104a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn25953(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;O	F,a7;C$26,F;S	ab;a7:A	F,84a;C	104a,K;A(G)(K),L;V	L,a8;C	G,128a;A	92a,K;D	K,K;A(G)(K),K
A	l2+16(FP),N
P	L,N;AB	HI,L,N,G;C	F,H;C	J,F;C	K,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),J
C	128a,G;a8:A	92a,K;D	K,K;C	K,96a;A(G)(K),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),L;C	104a,J
A	l2+16(FP),G
A	G,(L)(J);C	96a,J;A	84a,K;A	K,(L)(J)
A	l1+12(FP),J
C	K,f;a9:C	L,120a;C	f,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),J
C	120a,G;C	c,F;S	ab;aa:D	W,J;C	J,104a;A(L)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),L;C	104a,J;C	c,(L)(J);C	F,J;C	L,G;C	c,F;ab:V	F,ad;C	112a,K;A(G)(K),L;d$1,L,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,N;D	N,N;A(G)(N),N;V	N,ac;A	F,80a;D	K,K;A(G)(K),K;AI	L,K,N,H;C	J,F;C	c,J;C	N,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	80a,F;ac:
A F,r0+24(FP)
Q(R)
ad:A	92a,H;I$8,H,H;D	H,H
A	l3+20(FP),J
A	J,(G)(H);C	c,F
A F,r0+24(FP)
Q(R)
ae:C$26,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn26097(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;I$4,H,N;D	N,N;A	c,(L)(N);D	H,W;A	J,(L)(W);V	G,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C$1,W;A	W,(L)(N);I$8,H,H;C$199,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),F
A	l0+8(FP),H
I$207,H,H;D	H,H;j	c,(F)(H);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn26103(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;D	H,L;A(K)(L),N;I$4,H,W;D	W,W;A(K)(W),W;P	N,W;Ag	a0;I$1,N,W;A	W,(K)(L);C$168,G;AI	N,H,G,K;I$8,K,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);a0:
Q(R)

TEXT ·Fn26105(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;I$120,H,G;D	G,G;A(J)(G),K;V	K,a0;C	G,48a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn26107(SB)
C	m+0(FP),F
C	32(F),J;C	48a,G;A	c,(J)(G)
A	l0+8(FP),H
a0:I$108,H,G;D	G,G;A(J)(G),G;V	G,a1;I$112,H,K;D	K,K;A(J)(K),K;V	K,a1;d$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a1:I$116,H,G;D	G,G;A(J)(G),J;V	J,a2;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a2:
Q(R)

TEXT ·Fn26113(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
V	H,a0;C$2147418101,G;UDIVW	H,G,G;P	G,J;AU	a1;a0:
C	F,m+0(FP)
AK	J,H,J;A	J,68a;C$8,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn26111(SB);A 24a,F;O	F,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	68a,H;V	H,a3;A	F,64a;C	c,J;C	H,G;C	F,H
C	m+0(FP),F
C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	64a,F;a3:
A F,r0+16(FP)
Q(R)

TEXT ·Fn26155(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	c,F;C	c,K;S	a1;a0:I	F,J,L;D	L,L;AQ(G)(L),L;D	H,N;w(G)(N),N;AI	L,K,N,K;I$256,H,H;I$2,F,F;a1:P$16,F;l	a0;C	K,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26157(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;P$0,G;AB	GT,G,c,G;S	a1;a0:D	H,L;Y(F)(L),L;D	K,N;j	L,(F)(N);I	H,J,H;d$1,G,G;I$1,K,K;a1:O	G,a0
Q(R)

TEXT ·Fn26158(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;P$0,G;AB	GT,G,c,G;S	a1;a0:D	K,L;Y(F)(L),L;D	H,N;j	L,(F)(N);I	H,J,H;d$1,G,G;I$1,K,K;a1:O	G,a0
Q(R)

TEXT ·Fn26170(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$8,J;y	a0
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(F),G;C	G,48a;C	J,F;C$2,H;V H,gcasmdivs60;AY$1,H;y gcasmdivs60;An H,F,F;B gcasmdivd60;gcasmdivs60:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd60:
A	l0+8(FP),J
D	J,J;C	J,40a;C	48a,G;A(G)(J),J;A	J,36a;I	J<<3,F,F
A	l1+12(FP),H
V H,gcasmdivs96;AY$1,H;y gcasmdivs96;An H,F,F;B gcasmdivd96;gcasmdivs96:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd96:A	36a,J;P$16,J;C$16,G;AB	GE,G,J,J;P	J,F;AB	GT,F,J,J;C	40a,G;C	48a,K;A	J,(K)(G);a0:
Q(R)

TEXT ·Fn2619(SB),$112-32
E
C m+0(FP),F
AF l0+8(FP),F0
AF l1+16(FP),F1
j(F),z;Am$(0.0),F0;y	a9
C	F,m+0(FP)
A	80(F),J;A	J,88a;d$16,J,H;AF	·gcf64_400921fb54442d18(SB),F2;FMULD	F2,F0,F0;AF	F0,96a;AF	F0,G;r$32,G,$31,G;A	H,80(F);C$1072243195,K;P	K,G;AU	a1;C$1045430272,K;P	K,G;AH	a0;AF	F0,F1;S	a8;a0:AF	c,F1;C	c,H;C F,8a;FSTPD(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AF 40a,F0
C	m+0(FP),F
A	88a,J;AF	96a,F1;S	a8;a1:C$2146435072,K;P	K,G;Af	a2;At	F0,F0,F1;S	a7;a2:A	H,92a;C F,8a;AF F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	88a,K;d$8,K,L;D	L,L;A	92a,N;D	N,N;s$3,F,W;AF(G)(L),F1;AF(G)(N),F0;P$1,W;y	a5;P$2,W;y	a4;P$3,W;l	a3;C	J,F;C F,8a;FSTPD(F0,F1),16a;M ·gcasmFwdFn37863(SB);AF 32a,F0;AF	F0,H;AD$-9223372036854775808,H,H;AF	H,F2;S	a6;a3:C	J,F;C$1,H;C F,8a;FSTPD(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AF 40a,F0;AF	F0,F2;S	a6;a4:C	J,F;C$1,H;C F,8a;FSTPD(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AF 40a,F0;AF	F0,J;AD$-9223372036854775808,J,J;AF	J,F2;S	a6;a5:C	J,F;C F,8a;FSTPD(F0,F1),16a;M ·gcasmFwdFn37863(SB);AF 32a,F0;AF	F0,F2;a6:
C	m+0(FP),F
A	88a,J;AF	96a,F0;AF	F2,F1;a7:AF	F1,F2;AF	F0,F1;AF	F2,F0;a8:A	J,80(F);As	F1,F0,F1;S	aa;a9:AF$(1.0),F1;aa:AF	F1,F0
AF F0,r0+24(FP)
Q(R)

TEXT ·Fn2620(SB),$16-32
E
C m+0(FP),F
AF l0+8(FP),F0
AF l1+16(FP),F1
Am$(0.0),F0;BPL	a0;AF	F0,F;AD$-9223372036854775808,F,F;AF	F,F0;a0:AF$(1.0),F1;Am	F1,F0;BPL	a1;At	F0,F1,F1;S	a2;a1:AF	c,F1;a2:AF	F1,F0
AF F0,r0+24(FP)
Q(R)

TEXT ·Fn26230(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	K,64a;C	c,J;C$4096,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);C	·_consts+1328(SB),K
A	l0+8(FP),L
I	L,K,K;D	K,K;C	64a,N;A	c,(N)(K);C	·_consts+1336(SB),K;I	L,K,K;D	K,K;A	c,(N)(K);C	·_consts+1344(SB),K;I	L,K,K;D	K,K;j	c,(N)(K);C	·_consts+1352(SB),K;I	L,K,K;D	K,K;AQ	c,(N)(K)
A	l1+12(FP),K
I$96,K,K;D	K,K;C(N)(K),K;C	·_consts+1360(SB),W;I	L,W,L;D	L,L;C	K,(N)(L)
Q(R)

TEXT ·Fn26407(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),F;C$8,K;S	a1;a0:I$8,G,L;D	L,L;C(F)(L),L;I$8,H,N;D	N,N;C	L,(F)(N);D	G,L;C(F)(L),L;D	H,N;C	L,(F)(N);I	J<<1,H,H;d$1,K,K;a1:O	K,a0
Q(R)

TEXT ·Fn26426(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),F;C$4,K;S	a1;a0:I$8,G,L;D	L,L;C(F)(L),L;I$8,H,N;D	N,N;C	L,(F)(N);D	G,L;C(F)(L),L;D	H,N;C	L,(F)(N);I	J<<1,H,H;d$1,K,K;a1:O	K,a0
Q(R)

TEXT ·Fn26427(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),F;C$16,K;S	a1;a0:I$8,G,L;D	L,L;C(F)(L),L;I$8,H,N;D	N,N;C	L,(F)(N);D	G,L;C(F)(L),L;D	H,N;C	L,(F)(N);I	J<<1,H,H;d$1,K,K;a1:O	K,a0
Q(R)

TEXT ·Fn26435(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),F;C$32,K;S	a1;a0:I$8,G,L;D	L,L;C(F)(L),L;I$8,H,N;D	N,N;C	L,(F)(N);D	G,L;C(F)(L),L;D	H,N;C	L,(F)(N);I	J<<1,H,H;d$1,K,K;a1:O	K,a0
Q(R)

TEXT ·Fn26439(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$16843009,W;AK	W,L,L;A	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$4,G;l	a0
Q(R)

TEXT ·Fn26440(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$72340172838076673,W;Aq	W,L,L;C	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$8,G;l	a0
Q(R)

TEXT ·Fn26450(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$16843009,W;AK	W,L,L;A	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$8,G;l	a0
Q(R)

TEXT ·Fn26451(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$72340172838076673,W;Aq	W,L,L;C	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$4,G;l	a0
Q(R)

TEXT ·Fn26452(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$72340172838076673,W;Aq	W,L,L;C	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$16,G;l	a0
Q(R)

TEXT ·Fn26458(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$16843009,W;AK	W,L,L;A	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$16,G;l	a0
Q(R)

TEXT ·Fn26460(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	G,K,L;D	L,L;Y(F)(L),L;D	H,N;C$72340172838076673,W;Aq	W,L,L;C	L,(F)(N);I	H,J,H;I$1,G,G;a1:P$32,G;l	a0
Q(R)

TEXT ·Fn26782(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;AY$1,G;l	a0;C	c,H;S	a3;a0:I$4,H,H;D	H,H;A(J)(H),H;AY$1,H;l	a1;C	c,H;S	a3;a1:P$16384,G;y	a2;C$1,H;S	a3;a2:P$16384,H;AE	NE,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26785(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$7,H,K;D	K,K;Y(G)(K),K;P$2,K;l	a0;C	·_consts+1368(SB),K;I	J<<4,K,J;D	J,J;A(G)(J),J;I$5,H,K;D	K,K;j(G)(K),K;I$4,H,H;D	H,H;j(G)(H),H;I	K<<6,J,J;I	H<<2,J,H;D	H,H;A(G)(H),H;C$24798208,J;I	J,H,F
A F,r0+16(FP)
Q(R)
a0:D	H,H;A(G)(H),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26805(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;d$1,J,G;s$255,G,G;P$7,G;AU	a0;C	32(F),G;I	J<<2,H,J;I$216,J,J;D	J,J;A(G)(J),J;AY$1,J;l	a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:I	J<<4,H,H;I$268,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26819(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
d	G,J,J;I$1,J,J;d	K,L,L;I$1,L,L;d	G,H,H;I$1,H,H;d	K,N,G;I$1,G,G;P$3,J;AE	LO,J;P$3,L;AE	LO,K;s	K,J,J;P$3,H;AE	LO,H;s	H,J,H;P$3,G;AE	LO,J;s	H,J,H;C	c,J;d	H,J,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn26882(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
AW$6,J,$26,G;V	G,a0;CLZW	G,G;AD$28,G,K;I$32,G,G;C$67,L;d	G,L,G;P$12,K;C$16,K;AB	HS,K,G,G;S	a1;a0:C$4,G;a1:V	J,a2;AK	G,H,H;I$8,H,H;AW$4,H,$28,H;S	a3;a2:C	c,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26902(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;Y(J)(G),G;C$253,K;AR	K,G;y	a0;C	c,H;S	a3;a0:I$443,H,G;D	G,G;Y(J)(G),G;P$1,G;y	a1;C	c,H;S	a3;a1:I$444,H,G;D	G,G;Y(J)(G),G;O	G,a2;C	c,H;S	a3;a2:C	·_consts+1376(SB),G;I	H,G,H;D	H,H;A(J)(H),H;I$28,H,H;D	H,H;Y(J)(H),H;P$15,H;C$2,H;C$4,J;AB	EQ,H,J,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26912(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	c,J;S	a1;a0:A	68a,G;I$1,G,G;C	J,F
A	l0+8(FP),H
C	G,J;a1:P$32,J;y	a3;A	J,68a;C F,8a;A H,16a;M ·gcasmFwdFn26909(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;V	F,a0;C	J,F
A	l0+8(FP),H
A	68a,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn26910(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a2;A	68a,H;s$31,H,H;C$-1,J;AO	H,J,H;A	H,H;MVN	H,H;I	F,H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26914(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
I	H,H,G;P	G,J;Ag	a0;C	J,H;S	a2;a0:AS$0,J,a1;D	J,J;I	J>>1,H,H;S	a2;a1:I$1,J,J;D	J,J;d	J>>1,H,H;a2:s$65535,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26949(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1392(SB),K;I	H,K,H;D	H,H;A(G)(H),H;I$72,H,H;D	H,H;A(G)(H),H;D	J,J;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26952(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1400(SB),K;I	H,K,H;D	H,H;A(G)(H),H;D	J,J;I$1,H,H;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26960(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1408(SB),K;I	H,K,H;D	H,H;A(G)(H),H;D	J,J;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26961(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1416(SB),K;I	H,K,H;D	H,H;A(G)(H),H;D	J,J;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26966(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1424(SB),K;I	H,K,H;D	H,H;Y(G)(H),H;D	J,J;P$15,H;AE	EQ,H;A	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26968(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;V	J,a1;C	·_consts+1384(SB),K;I	H,K,H;D	H,H;A(G)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1432(SB),K;I	H,K,H;D	H,H;C(G)(H),H;D	J,J;C	H,(G)(J);C	c,F
A F,r0+16(FP)
Q(R)
a1:C$8,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn26990(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:I$4,W,W;a1:P$8,W;y	a6;I	J,W,f;O	L,a5;V	H,a2;C$1,T;C$-1,X;S	a0;a2:D	f,k;w(N)(k),Z;AM$0,Z,a3;AQ	Z,Z;P$0,Z;C$1,T;C$-1,X;AB	LE,T,X,g;I	g,Z,Z;AQ	Z,(N)(k);S	a4;a3:C$1,T;C$-1,X;a4:I$2,f,f;D	f,f;w(N)(f),k;C	k,Z;AM$0,Z,a0;AQ	k,k;P$0,k;AB	LE,T,X,Z;I	Z,k,k;AQ	k,(N)(f);S	a0;a5:A	W,52a;C	f,H;C F,8a;A H,16a;M ·gcasmFwdFn26989(SB)
C	m+0(FP),F
C	32(F),N
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
A	l4+24(FP),L
A	52a,W;C$1,T;C$-1,X;S	a0;a6:D	J,F;A(N)(F),F;D	G,H;A	F,(N)(H);I$4,J,F;D	F,F;A(N)(F),F;D	K,H;A	F,(N)(H)
Q(R)

TEXT ·Fn27005(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$2,H,K;D	K,K;Y(G)(K),K;D	H,H;Y(G)(H),H;t	·_consts+1440(SB),(L,N);I	H,L,L;D	L,L;Y(G)(L),L;I	H,N,H;D	H,H;Y(G)(H),H;P	L,H;AB	HI,L,H,H;P$1,J;AE	HI,J;P$15,K;AE	EQ,G;P$23,K;AE	EQ,K;v	K,G,G;s	J,G,J;P$7,H;AE	HI,H;s	J,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27020(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;I	K<<1,H,H;S	a1;a0:D	H,K;AQ	c,(F)(K);I	G<<1,H,H;d$1,J,J;a1:O	J,a0
Q(R)

TEXT ·Fn27033(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
d$11,H,J;P$5,J;Ah	a1;P$1,J;AU	a0;C$3,H;S	a3;a0:P$2,J;AL	a3;S	a2;a1:P$17,H;y	a5;P$18,H;y	a4;a2:P$4,H;l	a3;C$3,H;a3:C	H,F
A F,r0+16(FP)
Q(R)
a4:C$10,F
A F,r0+16(FP)
Q(R)
a5:C$9,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27044(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
P$0,J;Aj	a0;D	J,J;d$1,J,J;C$1,G;AO	J,G,J;C	c,G;d	J,G,G;d$1,J,J;A	H,K;u	J,K;AB	LT,K,J,J;u	G,K;AB	LT,G,J,H;a0:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27051(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	H,G,K;D	K,K;A(F)(K),K;C$5793,L;Aq	L,K,K;I$2048,K,K;Ac$12,K,K;I	J,G,N;D	N,N;A	K,(F)(N);I$4,G,G;a1:P$16,G;l	a0
Q(R)

TEXT ·Fn27053(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	H,G,K;D	K,K;A(F)(K),K;C$11586,L;Aq	L,K,K;I$2048,K,K;Ac$12,K,K;I	J,G,N;D	N,N;A	K,(F)(N);I$4,G,G;a1:P$64,G;l	a0
Q(R)

TEXT ·Fn27087(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$450,H,G;D	G,G;Y(J)(G),G;V	G,a0;C	c,H;S	a3;a0:C	·_consts+1376(SB),G;I	H,G,G;D	G,G;A(J)(G),G;I$52,G,K;D	K,K;A(J)(K),K;O	K,a1;C	c,H;S	a3;a1:I$40,G,G;D	G,G;A(J)(G),G;O	G,a2;C	c,H;S	a3;a2:D	H,H;Y(J)(H),H;C$253,J;AR	J,H;AE	NE,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27088(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
CLZW	J,G;I$32,G,G;C	G,64a;C$63,K;d	G,K,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn26910(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;C$64,J;C	64a,K;d	K,J,J;A	J,J;s$31,J,J;C$1,K;AO	J,K,J
A	l1+12(FP),K
d	K,J,L;P	L,F;Ar	a2;A	F,56a;A	J,60a;C	G,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn26909(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l1+12(FP),H
A	56a,J;I	J<<1,H,H;A	60a,J;d	J,H,H;I	H,F,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn2709(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;A	80(F),L;d$16,L,N;A	N,80(F);d$4,L,N;D	N,N;A	G,(K)(N);C	·_consts+128(SB),N;A(K)(N),K;V	K,a1;t	56(F),(N,W);u	W,K;AH	a3;I	K<<4,N,K;t(K),(K,AA);C	Ty14(SB),N;u	N,K;l	a2
C	F,m+0(FP)
A	L,36a;C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;O	L,a0;C	K,F;A	36a,L;S	a1;a0:
Q(R)
a1:A	L,80(F)
Q(R)
a2:C	K,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AG$0

TEXT ·Fn27136(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1456(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4092,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$24,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27137(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1464(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4084,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$20,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27145(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;s$255,G,G;I$16,H,L;D	L,L;Y(K)(L),L;P	G,L;y	a0;I$17,H,L;D	L,L;Y(K)(L),L;P	G,L;y	a0;C$3,H;S	a3;a0:AM$0,J,a1;C$22,F;S	a2;a1:C$20,F;a2:I	F,H,H;D	H,H;w(K)(H),H;a3:s$255,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27164(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;w(J)(G),G;C$16383,K;I	K,G,G;s$65535,G,G;C$32766,L;P	L,G;Ag	a0;C	c,H;S	a2;a0:I$2,H,H;D	H,H;AQ(J)(H),H;AY	K,H;AL	a1;C	c,H;S	a2;a1:P$16384,H;AE	LT,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27178(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;t	·_consts+1472(SB),(K,L);I	J,K,K;D	K,K;Y(G)(K),K;I	J,L,L;D	L,L;Y(G)(L),L;P	K,L;AB	HI,K,L,K;P$7,K;P$1,H;AU	a0;P$7,K;S	a2;a0:P$2,H;l	a1;P$7,K;Ag	a3;C	·_consts+1488(SB),H;I	J<<4,H,H;D	H,H;A(G)(H),H;P$0,H;AE	GT,F
A F,r0+16(FP)
Q(R)
a1:P$3,H;l	a3;P$7,K;a2:AE	HI,H;S	a4;a3:C	c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27180(SB),$80-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
I	H,J,W;P$0,K;AB	GT,K,c,K;S	a1;a0:I	W,L,W;d$1,K,K;a1:V	K,a2;V	G,a0;A	W,68a;A	K,64a;C	W,H;C	N,J;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB)
C	m+0(FP),F
A	l2+16(FP),G
A	64a,K
A	l4+24(FP),L
A	l5+28(FP),N
A	68a,W;S	a0;a2:
Q(R)

TEXT ·Fn27257(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;AM$31,J,a0;C$8,F;S	a2;a0:I$2824,H,H;D	H,H;A(G)(H),H;C	·_consts+1496(SB),K;I	H,K,K;D	K,K;A(G)(K),K;P	J,K;Ah	a1;C$8,F;S	a2;a1:I$228,H,H;D	H,H;A(G)(H),H;C	·_consts+1504(SB),K;I	H,K,H;D	H,H;A	J,(G)(H);C	c,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn27380(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$2824,H,H;D	H,H;A(G)(H),H;I$228,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;D	J,J;A(G)(J),J;D	J,K;A(G)(K),K;C	·_consts+1512(SB),L;I	H,L,L;D	L,L;A	K,(G)(L);I$4,J,K;D	K,K;A(G)(K),K;C	·_consts+1520(SB),L;I	H,L,L;D	L,L;A	K,(G)(L);I$8,J,J;D	J,J;A(G)(J),J;C	·_consts+1528(SB),K;I	H,K,H;D	H,H;A	J,(G)(H);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn2748(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,K;A(G)(K),K;V	K,a0
A	H,l0+8(FP)
S	a3;a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
Q(R)
a1:
Q(R)
a2:C	32(F),G
A	l0+8(FP),H
A	52a,K;a3:I$4,K,L;D	L,L;I$20,H,N;D	N,N;A(G)(N),N;t	56(F),(W,f);A(G)(L),G;u	f,N;AH	a5;I	N<<4,W,L;t(L),(L,AA);C	Ty1(SB),N;u	N,L;l	a4;A	K,52a;C(AA),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	52a,H;D	H,G;A(J)(G),J;A	J,52a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	52a,H;O	H,a2
A	l0+8(FP),H
S	a0;a4:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn27480(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
I	H,H,G;P	G,J;Ag	a0;C	J,H;S	a2;a0:P	H,J;Af	a1;d	H,J,H;I	H,H,H;S	a2;a1:d	J,H,J;I	J,J,J;d$1,J,H;a2:s$65535,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27487(SB),$176-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$32,H,K;D	K,K;C(G)(K),L;I$40,H,N;D	N,N;w(G)(N),W;C	W,f;s$65280,W,k;r$1,k,$31,k;s$65280,W,W;I$4,k,k;d	W>>1,f,W;d$4,W,W;I$44,H,f;D	f,f;P$0,J;AB	NE,W,c,Z;AB	NE,k,W,W;D	Z,k;I	k,L,L;A(G)(f),k;O	k,a4;I$42,H,k;D	k,k;AQ(G)(k),Z;CLZW	W,T;AD$31,T,T;d	T,Z,X;I$15,X,X;C$15,g;d	T,g,g;P$40,X;Ar	a3
C	F,m+0(FP)
C	K,160a;C	N,152a;C	L,104a;A	T,92a;A	g,88a;C	k,144a;A	W,80a;I$16,H,n;D	n,n;I$20,H,q;D	q,q;A(G)(q),AC;I$24,H,AJ;D	AJ,AJ;C	AJ,136a;A(G)(AJ),AN;A	AN,84a;I$8,AN,AT;A(G)(n),H;P	AT,AC;AH	a0;C	f,128a;A	Z,72a;A	X,76a;C	n,120a;C	q,112a;I	AC,AC,G;I$8,G,J;A	J,68a;C F,8a;U(H,J),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a2;C	112a,L;A	68a,N;A	N,(K)(L);C	120a,L;A	F,(K)(L);C	104a,L;C	152a,N;A	80a,W;C	144a,k;A	72a,Z;A	92a,T;A	76a,X;A	88a,g;C	136a,AJ;A	84a,AN;C	K,G;C	F,H
C	m+0(FP),F
C	160a,K;a0:r$3,X,$29,f;I$1,f,f;s$255,f,f;d	f<<3,Z,Z;I$24,Z,X;I	AN,H,n;D	n,n;C$64,q;d	f<<3,q,q;D	X,X;Ac	X,L,AC;AP$3,f,$29,AT;C$1,AZ;AO	AT,AZ,AT;d$1,AT,AZ;s	AC,AZ,AZ;s$65280,AZ,Ak;AO$40,Ak,Ak;v	AZ<<56,Ak,Ak;s$16711680,AZ,Ad;s$4278190080,AZ,Al;AO$8,Al,Al;v	Ad<<24,Al,Ad;v	Ak,Ad,Ak;Ac$8,AZ,Ad;s$4278190080,Ad,Ad;Ac$24,AZ,Al;s$16711680,Al,Al;v	Ad,Al,Ad;Ac$40,AZ,Al;s$65280,Al,Al;v	AZ>>56,Al,AZ;v	Ad,AZ,AZ;v	AZ,Ak,AZ;D	q,q;Ac	q,AZ,q;C	q,(G)(n);TST	AC,AT;y	a1;A	f,64a;A	Z,60a;C	X,96a;d$1,AN,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn27471(SB)
C	m+0(FP),G
C	32(G),G;C	160a,K;C	104a,L;C	152a,N;A	80a,W;A	64a,f;C	144a,k;A	60a,Z;A	92a,T;C	96a,X;A	88a,g;C	136a,AJ;A	84a,AN;a1:I	AN,f,F;A	F,(G)(AJ);C$-1,F;AO	X,F,F;d	T,Z,H;BIC	F,L,L;I$15,H,X;S	a3;a2:C	128a,F;C$-1,H;A	H,(K)(F);S	a4;a3:AQ	X,(G)(k);A	g,F;s$31,F,F;AO	F,W,F;AQ	F,(G)(N);D	g,F;AO	F,L,F;C	F,(G)(K);a4:
Q(R)

TEXT ·Fn27502(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+1376(SB),K;I	H,K,K;D	K,K;A(G)(K),K;I$66,K,K;D	K,K;Y(G)(K),K;V	K,a5
A	J,l1+12(FP)
C	G,80a;I$72,H,K;D	K,K;Y(G)(K),L;P$8,L;y	a2
C	F,m+0(FP)
C	K,72a;I$4,J,J;D	J,J;C	J,64a;A(G)(J),F;A	F,52a;C$8,H;V H,gcasmdivs124;AY$1,H;y gcasmdivs124;An H,F,F;B gcasmdivd124;gcasmdivs124:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd124:
A	l1+12(FP),H
D	H,J;C	80a,G;A(G)(J),K;I	F,K,K;A	52a,L;d	F<<3,L,N;O	N,a0;D	K,K;C$-128,N;j	N,(G)(K);S	a1;a0:D	K,K;Y(G)(K),W;C$7,f;d	N,f,N;A	N,f;s$31,f,f;C$1,k;AO	f,k,f;A	f,f;s$31,N,N;NEG	N,N;C$-2,k;Aa	N,k,N;s	N,W,N;j	N,(G)(K);A(G)(J),K;I	F,K,K;D	K,K;Y(G)(K),N;A	N,N;v	f,N,N;j	N,(G)(K);a1:I$1,L,K;C	64a,L;A	K,(G)(L);C	72a,K;Y(G)(K),G;A	G,60a;C$3,F;S	a7;a2:I$4,J,J;D	J,J;C	J,72a;A(G)(J),F;A	F,56a;C$8,H;V H,gcasmdivs320;AY$1,H;y gcasmdivs320;An H,F,F;B gcasmdivd320;gcasmdivs320:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd320:
A	l1+12(FP),J
D	J,J;C	80a,G;A(G)(J),J;I	F,J,J;A	56a,K;d	F<<3,K,L;O	L,a3;D	J,F;j	c,(G)(F);S	a4;a3:C$7,F;d	L,F,F;D	J,H;Y(G)(H),J;s$31,F,F;NEG	F,F;C$-2,L;Aa	F,L,F;s	F,J,F;j	F,(G)(H);a4:I$1,K,F;C	72a,H;A	F,(G)(H)
Q(R)
a5:
Q(R)
a6:d$9,G,G;D	G,G;d$1,F,K;A	K,48a;A	K,K;s$31,K,K;Ac	K,G,G;s$1,G,J
C	m+0(FP),F
C F,8a;U(H,J),16a;M ·gcasmFwdFn27475(SB)
A	l1+12(FP),H
A	60a,G;A	48a,F;a7:P$0,F;Ah	a6;S	a5

TEXT ·Fn27528(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;t	·_consts+1536(SB),(K,L);I	J,K,K;D	K,K;Y(G)(K),K;I	J,L,L;D	L,L;Y(G)(L),L;P	K,L;AB	HI,K,L,K;P$7,K;P$1,H;AU	a0;P$7,K;S	a2;a0:P$2,H;l	a1;P$7,K;Ag	a3;C	·_consts+1488(SB),H;I	J<<4,H,H;D	H,H;A(G)(H),H;P$0,H;AE	GT,F
A F,r0+16(FP)
Q(R)
a1:P$3,H;l	a3;P$7,K;a2:AE	HI,H;S	a4;a3:C	c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27533(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1544(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4092,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$24,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27534(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1536(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4084,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$20,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27561(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
d$4,G,L;A	L,L;s$31,L,L;C$-1,N;AO	L,N,N;A	N,N;MVN	N,N;A	G,G;s$31,G,G;C$1,W;AO	G,W,W;AO	G,W,G;I	J,N,J;A	J,J;ASR	L,J,J;I	H,N,H;A	H,H;ASR	L,H,H;P$3,K;C$2,L;AB	EQ,L,K,K;AK	G,K,G;AK	G,J,J;AK	J,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27562(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1552(SB),G;I	H,G,G;D	G,G;Y(J)(G),G;P$1,G;l	a4;C	·_consts+1560(SB),G;I	G,H,G;D	G,G;A(J)(G),G;P$1,G;Ag	a0;C	c,G;S	a2;a0:C	·_consts+1568(SB),G;I	G,H,G;D	G,G;A(J)(G),G;P$1,G;Ag	a1;C	c,G;S	a2;a1:C	·_consts+1576(SB),G;I	G,H,G;D	G,G;A(J)(G),G;P$2,G;AE	LO,G;a2:O	G,a3;C	c,H;S	a9;a3:C	·_consts+1584(SB),G;I	H,G,H;D	H,H;A(J)(H),H;P$2,H;AE	LO,H;S	a9;a4:P$2,G;l	a8;C	·_consts+1560(SB),G;I	G,H,G;D	G,G;A(J)(G),G;P$1,G;Ag	a5;C	c,H;S	a7;a5:C	·_consts+1568(SB),G;I	G,H,G;D	G,G;A(J)(G),G;P$1,G;Ag	a6;C	c,H;S	a7;a6:C	·_consts+1576(SB),G;I	G,H,H;D	H,H;A(J)(H),H;P$2,H;AE	LO,H;a7:C	H,F
A F,r0+16(FP)
Q(R)
a8:C	c,H;a9:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27594(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;P$0,J;AB	GT,J,c,J;S	a1;a0:A	c,(G)(K);I$72,H,H;d$1,J,J;a1:V	J,a2;D	H,K;A(G)(K),L;V	L,a0;C	K,48a;A	H,44a;A	J,40a;d$4,L,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	44a,H;A	40a,J;C	48a,K;S	a0;a2:
Q(R)

TEXT ·Fn27602(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;P$12,H;AU	a0;A	H,J;s$31,J,J;C$1,G;AO	J,G,J;C$6160,G;AR	G,J;l	a2;a0:d$17,H,J;s$255,J,J;P$2,J;AH	a1;C$512,F
A F,r0+16(FP)
Q(R)
a1:C	32(F),J;C	·_consts+1592(SB),G;I	H<<2,G,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
Q(R)
a2:C$1024,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27604(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
C	32(F),f;AO$3,J,k;I	k<<3,k,k;I	k,H,k;D	k,Z;A(f)(Z),Z;C	·_consts+1600(SB),T;I	N,T,N;D	N,N;Y(f)(N),N;I$12,k,k;D	k,k;A(f)(k),f;AI	N,L,K,L;I	L<<3,Z,H;I	G<<6,f,J;C	N,G;C	W,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn29238(SB)
C	m+0(FP),L
A	40(L),L;V	L,a0
Q(R)
a0:
Q(R)

TEXT ·Fn27608(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),F;I$24,L,N;D	N,N;A	G,(F)(N);I$20,L,G;D	G,G;A	J,(F)(G);I$16,L,J;D	J,J;A	K,(F)(J);I$4,L,J;D	J,J;j	H,(F)(J);D	L,J;A	H,H;s$31,H,H;C$400920,G;Ac	H,G,G;s$1,G,G;C$6160,K;Ac	H,K,H;s$1,H,H;I	H,G,H;A	H,(F)(J);I$8,L,H;D	H,H;C	c,(F)(H)
Q(R)

TEXT ·Fn27611(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1600(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4084,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$20,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27612(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	·_consts+1608(SB),L;I	J,L,J;D	J,J;Y(K)(J),J;I$4092,H,L;D	L,L;A(K)(L),L;AM$31,L,a0;C$1336,N;AI	G,H,N,H;I$24,H,H;D	H,H;A(K)(H),H;C	L,G;I$3,H,H;A	H,H;s$31,H,H;ASR	H,G,H;I	J,H,J;a0:AW$2,J,$30,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn27630(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;C	·_consts+1616(SB),K;I	J,K,K;D	K,K;A(F)(K),K;D	K,K;A(F)(K),K;I$16,K,L;I$155,K,N;D	N,N;w(F)(N),N;I$2,K,W;D	W,W;Y(F)(W),W;r$4,N,$2,N;d$21,W,W;s$255,W,W;D	L,L;j(F)(L),L;I$17,K,K;D	K,K;j(F)(K),K;P$2,W;AE	LO,W;I	W,N,N;P$0,K;Aj	a0;P$5,L;AE	LT,W;P$5,K;AE	HS,f;AR	f,W;l	a3;C	c,W;S	a8;a0:I	L,J,G;C$12536,K;I	G,K,G;D	G,G;Y(F)(G),G;P	N,G;Aj	a1;I	L<<5,J,J;I	N<<3,J,J;C$11376,G;I	G,J,J;S	a2;a1:I	L<<2,J,G;C$12568,K;I	G,K,J;a2:D	J,J;A(F)(J),J;D	H,H;A	J,(F)(H)
Q(R)
a3:I	K<<2,L,K;d$13,K,K;a4:V	G,a5;C$4,G;S	a6;a5:C	c,G;a6:j	K,K;I	K<<5,J,K;I	N<<3,K,K;I	K,G,G;C$11376,K;I	K,G,J;S	a2;a7:I$1,W,W;a8:P$9,W;y	a3;C	·_consts+1624(SB),f;I	W,f,f;D	f,f;Y(F)(f),f;s$255,L,k;P	k,f;l	a7;C	·_consts+1632(SB),f;I	W,f,f;D	f,f;Y(F)(f),f;s$255,K,k;P	k,f;l	a7;I$20,W,K;S	a4

TEXT ·Fn27633(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A	80(F),W;d$16,W,f;C	32(F),k;A	f,80(F);P$0,N;AB	GT,N,c,N;P$0,L;AB	GT,L,c,L;C	c,f;C	c,Z;C	c,T;S	a1;a0:I	H,J,H;I	G,K,G;I$1,f,f;a1:P	N,f;y	a4;C	c,X;S	a3;a2:I	H,X,g;D	g,g;Y(k)(g),g;I	G,X,n;D	n,n;Y(k)(n),n;d	n,g,g;I	T,g,T;AI	g,Z,g,Z;I$1,X,X;a3:P	L,X;l	a2;S	a0;a4:d$8,W,H;D	H,H;A	T,(k)(H);d$4,W,H;D	H,H;A	Z,(k)(H);d$4,W,H;D	H,H;A(k)(H),H;A	W,80(F);C	H,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn27704(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$16,N,W;C	32(F),f;A	W,80(F);C	c,W;C	c,k;C	c,Z;S	a1;a0:I	H,J,H;I	G,K,G;I$1,W,W;a1:P$16,W;y	a4;C	c,T;S	a3;a2:I	H,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;d	g,X,X;I	Z,X,Z;AI	X,k,X,k;I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:d$4,N,H;D	H,H;A	Z,(f)(H);D	L,H;A	k,(f)(H);A	N,80(F);C	k,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn27705(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$16,N,W;C	32(F),f;A	W,80(F);C	c,W;C	c,k;C	c,Z;S	a1;a0:I	H,J,H;I	G,K,G;I$1,W,W;a1:P$8,W;y	a4;C	c,T;S	a3;a2:I	H,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;d	g,X,X;I	Z,X,Z;AI	X,k,X,k;I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:d$4,N,H;D	H,H;A	Z,(f)(H);D	L,H;A	k,(f)(H);A	N,80(F);C	k,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn27706(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$16,N,W;C	32(F),f;A	W,80(F);C	c,W;C	c,k;C	c,Z;S	a1;a0:I	H,J,H;I	G,K,G;I$1,W,W;a1:P$16,W;y	a4;C	c,T;S	a3;a2:I	H,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;d	g,X,X;I	Z,X,Z;AI	X,k,X,k;I$1,T,T;a3:P$8,T;l	a2;S	a0;a4:d$4,N,H;D	H,H;A	Z,(f)(H);D	L,H;A	k,(f)(H);A	N,80(F);C	k,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn27707(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$16,N,W;C	32(F),f;A	W,80(F);C	c,W;C	c,k;C	c,Z;S	a1;a0:I	H,J,H;I	G,K,G;I$1,W,W;a1:P$8,W;y	a4;C	c,T;S	a3;a2:I	H,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;d	g,X,X;I	Z,X,Z;AI	X,k,X,k;I$1,T,T;a3:P$8,T;l	a2;S	a0;a4:d$4,N,H;D	H,H;A	Z,(f)(H);D	L,H;A	k,(f)(H);A	N,80(F);C	k,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn27708(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A	80(F),W;d$16,W,f;C	32(F),k;A	f,80(F);I	H,H,H;I	G,G,G;P$0,N;AB	GT,N,c,N;P$0,L;AB	GT,L,c,L;C	c,Z;C	c,T;C	c,X;S	a1;a0:A	q,n;I	J<<1,H,H;I	K<<1,G,G;I	T,n,T;I$1,Z,Z;C	g,L;a1:P	N,Z;y	a4;C	L,g;C	c,n;C	c,q;S	a3;a2:I	n,H,AC;D	AC,AC;w(k)(AC),AC;I	G,n,AJ;D	AJ,AJ;w(k)(AJ),AJ;d	AJ,AC,AC;AK	AC,AC,AJ;D	AJ,AJ;I	q,AC,q;I	AJ,X,X;d$1,L,L;I$2,n,n;a3:O	L,a2;S	a0;a4:D	f,H;C	T,(k)(H);d$8,W,H;D	H,H;C	X,(k)(H);d$8,W,H;D	H,H;C(k)(H),H;A	W,80(F);C	H,F
C F,r0+32(FP)
Q(R)

TEXT ·Fn2781(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+136(SB),L;Y(K)(L),L;P$1,L;l	a0;C	K,64a;C$27978404,H;C	c,J;C$2496,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);C	·_consts+144(SB),K;C$624,L;C	64a,N;A	L,(N)(K);C	·_consts+136(SB),K;j	c,(N)(K);a0:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn27914(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27915(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$2,T,T;Ac$2,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27916(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$128,T,T;Ac$8,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27917(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27918(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$2,T,T;Ac$2,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27919(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$16,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$128,T,T;Ac$8,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27920(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$8,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27921(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$8,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$2,T,T;Ac$2,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27922(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$8,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T;I$128,T,T;Ac$8,T,T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;I$8,T,T;Ac$4,T,T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn27923(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),k;A	80(F),Z;A	Z,96a;d$16,Z,T;A	T,100a;d$32,Z,f;A	f,80(F);d$24,Z,T;D	T,T;C	T,112a;C	c,(k)(T);D	f,T;C	T,104a;C	c,(k)(T);d$24,Z,W;C$8,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),k
C	32(k),Z;C	112a,T;C(Z)(T),T
A	l4+24(FP),X
D	X,X;A	T,(Z)(X);C	104a,T;C(Z)(T),T;A	96a,g;d$4,g,n;D	n,n;A	T,(Z)(n);A	100a,T;A	T,80(k);A(Z)(X),F;A	g,80(k)
A F,r0+32(FP)
Q(R)

TEXT ·Fn28232(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$2048,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$32,W,W;I$32,L,L;I$1,Z,Z;a1:P$64,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$32,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$32,k,k;I$1,G,G;a6:P$64,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$32,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28238(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$1024,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$32,W,W;I$32,L,L;I$1,Z,Z;a1:P$32,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$32,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$32,k,k;I$1,G,G;a6:P$32,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$32,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28244(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$512,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$32,W,W;I$32,L,L;I$1,Z,Z;a1:P$16,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$32,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$32,k,k;I$1,G,G;a6:P$16,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$32,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28250(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$512,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$16,W,W;I$16,L,L;I$1,Z,Z;a1:P$32,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$16,k,k;I$1,G,G;a6:P$32,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$16,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28256(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$256,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$16,W,W;I$16,L,L;I$1,Z,Z;a1:P$16,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$16,k,k;I$1,G,G;a6:P$16,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$16,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28262(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$128,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$16,W,W;I$16,L,L;I$1,Z,Z;a1:P$8,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$16,k,k;I$1,G,G;a6:P$8,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$16,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28266(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$128,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$8,W,W;I$8,L,L;I$1,Z,Z;a1:P$16,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$8,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$8,k,k;I$1,G,G;a6:P$16,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$8,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28272(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$64,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$8,W,W;I$8,L,L;I$1,Z,Z;a1:P$8,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$8,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$8,k,k;I$1,G,G;a6:P$8,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$8,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28291(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$256,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$8,W,W;I$8,L,L;I$1,Z,Z;a1:P$32,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$8,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$8,k,k;I$1,G,G;a6:P$32,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$8,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28296(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$256,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$32,W,W;I$32,L,L;I$1,Z,Z;a1:P$8,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$32,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$32,k,k;I$1,G,G;a6:P$8,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$32,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28299(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;d$1024,N,W;C	32(F),f;A	W,80(F);C	W,k;C	c,Z;S	a1;a0:I	G,K,G;I$16,W,W;I$16,L,L;I$1,Z,Z;a1:P$64,Z;y	a4;C	c,T;S	a3;a2:I	L,T,X;D	X,X;Y(f)(X),X;I	G,T,g;D	g,g;Y(f)(g),g;I	g,X,X;I$1,X,X;r$1,X,$31,X;I	W,T,g;D	g,g;j	X,(f)(g);I$1,T,T;a3:P$16,T;l	a2;S	a0;a4:C	c,G;C	c,K;S	a6;a5:I	H,J,H;I$16,k,k;I$1,G,G;a6:P$64,G;y	a9;C	c,L;S	a8;a7:I	H,L,W;D	W,W;Y(f)(W),W;I	k,L,Z;D	Z,Z;Y(f)(Z),Z;d	Z,W,W;A	W,Z;AD	Z->31,W,W;d	Z->31,W,W;I	K,W,K;I$1,L,L;a8:P$16,L;l	a7;S	a5;a9:A	N,80(F);C	K,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn28434(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a2:P$64,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$32,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a7:P$64,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$32,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28435(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a2:P$32,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$32,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a7:P$32,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$32,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28436(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a2:P$16,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$32,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a7:P$16,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$32,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28437(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a2:P$32,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$16,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a7:P$32,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$16,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28438(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a2:P$16,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$16,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a7:P$16,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$16,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28439(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a2:P$8,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$16,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a7:P$8,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$16,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28440(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a2:P$16,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$8,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a7:P$16,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$8,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28441(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a2:P$8,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$8,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a7:P$8,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$8,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28442(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a2:P$4,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$8,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a7:P$4,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$8,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28443(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a2:P$8,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$4,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a7:P$8,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$4,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28444(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a2:P$4,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$4,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a7:P$4,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$4,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28445(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a2:P$16,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$4,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$4,L,L;I$1,F,F;a7:P$16,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$4,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28446(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a2:P$4,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$16,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a7:P$4,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$16,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28447(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a2:P$32,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$8,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$8,L,L;I$1,F,F;a7:P$32,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$8,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28448(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a2:P$8,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$32,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$32,L,L;I$1,F,F;a7:P$8,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$32,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28449(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;C	c,F;C	c,f;S	a7;a0:C	c,F;C	c,f;S	a2;a1:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a2:P$64,F;y	a5;C	c,Z;S	a4;a3:I	G,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	L,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a4:P$16,Z;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	H,J,H;I	G,K,G;I	N,W,N;I$16,L,L;I$1,F,F;a7:P$64,F;y	aa;C	c,Z;S	a9;a8:I	L,Z,T;D	T,T;Y(k)(T),T;I	N,Z,X;D	X,X;Y(k)(X),X;I	G,Z,g;D	g,g;Y(k)(g),g;I	H,Z,n;D	n,n;Y(k)(n),n;C$64,q;d	X,q,AC;AK	X,g,X;AI	AC,X,T,T;AO$10,T,T;I$32768,T,T;AW$16,T,$16,T;d	n,T,T;A	T,X;AD	X->31,T,T;d	X->31,T,T;I	f,T,f;I$1,Z,Z;a9:P$16,Z;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28457(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a2:P$64,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$64,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a7:P$64,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$64,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28458(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a2:P$32,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$64,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a7:P$32,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$64,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28459(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a2:P$16,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$64,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a7:P$16,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$64,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28460(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a2:P$32,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$32,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a7:P$32,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$32,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28461(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a2:P$16,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$32,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a7:P$16,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$32,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28462(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a2:P$8,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$32,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a7:P$8,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$32,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28463(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a2:P$16,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$16,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a7:P$16,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$16,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28464(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a2:P$8,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$16,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a7:P$8,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$16,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28465(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a2:P$4,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$16,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a7:P$4,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$16,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28466(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a2:P$8,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$8,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a7:P$8,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$8,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28467(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a2:P$4,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$8,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a7:P$4,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$8,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28468(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a2:P$16,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$8,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$8,L,L;I$1,F,F;a7:P$16,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$8,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28469(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a2:P$4,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$32,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a7:P$4,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$32,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28470(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a2:P$32,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$16,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$16,L,L;I$1,F,F;a7:P$32,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$16,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28471(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a2:P$8,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$64,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$64,L,L;I$1,F,F;a7:P$8,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$64,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn28472(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),W
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	G,G,G;I	L,L,L;C	c,F;C	c,f;S	a7;a0:I	H,H,H;I	L,L,L;I	G,G,G;C	c,F;C	c,f;S	a2;a1:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a2:P$64,F;y	a5;C	N,Z;C	c,T;S	a4;a3:D	N,X;Y(k)(X),X;I	L,T,g;D	g,g;w(k)(g),g;I	G,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	g,X,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a4:P$32,T;l	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
Q(R)
a6:I	J<<1,H,H;I	K<<1,G,G;I	Z,W,N;I$32,L,L;I$1,F,F;a7:P$64,F;y	aa;C	N,Z;C	c,T;S	a9;a8:D	N,X;Y(k)(X),X;I	G,T,g;D	g,g;w(k)(g),g;I	L,T,n;D	n,n;w(k)(n),n;I	H,T,q;D	q,q;w(k)(q),q;AK	X,g,g;C$64,AC;d	X,AC,X;AI	X,g,n,X;I$32,X,X;r$6,X,$16,X;d	q,X,X;A	X,g;AD	g->31,X,X;d	g->31,X,X;I	f,X,f;I$1,N,N;I$2,T,T;a9:P$32,T;l	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn2852(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$3,J,G;D	G,G;Y(F)(G),G;D	H,K;j	G,(F)(K);I$2,J,G;D	G,G;w(F)(G),G;I$1,H,K;D	K,K;j	G,(F)(K);D	J,J;A(F)(J),G;r$8,G,$24,G;I$2,H,K;D	K,K;j	G,(F)(K);A(F)(J),G;I$3,H,H;D	H,H;j	G,(F)(H);A	c,(F)(J)
Q(R)

TEXT ·Fn28546(SB),$16-32
E
C m+0(FP),F
A l0+8(FP),H
AF l1+16(FP),F0
C	32(F),F;I$16,H,J;D	J,J;I$24,H,G;D	G,G;AF(F)(G),F1;AF(F)(J),F2;Am	F0,F1;BPL	a0;AF	F1,F3;S	a1;a0:AF	F1,F3;AF	F0,F1;a1:Am	F2,F0;BPL	a2;AF	F2,F0;S	a3;a2:AF	F2,F0;AF	F1,F2;a3:I$32,H,H;D	H,H;A(F)(H),F;d$1,F,F;At	F0,F2,F1;Au	F,F2;FMULD	F2,F1,F1;At	F0,F3,F2;As	F2,F1,F0
AF F0,r0+24(FP)
Q(R)

TEXT ·Fn28556(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;V	G,a0;d$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a0:D	H,G;A(J)(G),K;V	K,a1;C	G,48a;d$4,K,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J
A	l0+8(FP),H
C	48a,G;a1:I$24,H,F;D	F,F;C	c,(J)(F);I$16,H,F;D	F,F;C	c,(J)(F);I$8,H,F;D	F,F;C	c,(J)(F);C	c,(J)(G);a2:
Q(R)

TEXT ·Fn28601(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1640(SB),G;I	H,G,G;D	G,G;A(J)(G),G;V	G,a0;C	c,G;S	a2;a0:D	H,G;A(J)(G),G;C	·_consts+1648(SB),K;I	G,K,G;D	G,G;A(J)(G),G;O	G,a1;C$1,G;S	a2;a1:C	·_consts+1552(SB),G;I	G,H,G;D	G,G;Y(J)(G),G;P$1,G;AE	EQ,G;a2:O	G,a3;C	c,H;S	a6;a3:C	·_consts+1656(SB),G;I	H,G,G;D	G,G;A(J)(G),G;V	G,a4;C	c,H;S	a6;a4:C	·_consts+1552(SB),G;I	G,H,G;D	G,G;Y(J)(G),G;P$1,G;l	a5;C$1,H;S	a6;a5:C	·_consts+1664(SB),G;I	H,G,H;D	H,H;A(J)(H),H;P$1,H;AE	GT,H;a6:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn28605(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C F,8a;A H,16a;M ·gcasmFwdFn27568(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;O	F,a0
A	l0+8(FP),G
C	c,H;S	a3;a0:C	·_consts+1656(SB),H
A	l0+8(FP),G
I	G,H,H;D	H,H;A(J)(H),H;V	H,a1;C	c,H;S	a3;a1:C	·_consts+1552(SB),H;I	G,H,H;D	H,H;Y(J)(H),H;P$1,H;l	a2;C$1,H;S	a3;a2:C	·_consts+1664(SB),H;I	G,H,H;D	H,H;A(J)(H),H;P$1,H;AE	GT,H;a3:O	H,a4;C	c,H;S	a7;a4:D	G,H;A(J)(H),H;C	·_consts+1496(SB),G;I	H,G,G;D	G,G;A(J)(G),G;P$1,G;y	a5;C	c,H;S	a7;a5:C	·_consts+1672(SB),G;I	H,G,G;D	G,G;A(J)(G),G;P$1,G;y	a6;C	c,H;S	a7;a6:C	·_consts+1680(SB),G;I	H,G,H;D	H,H;A(J)(H),H;P$0,H;AE	EQ,H;a7:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn28614(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$52,H,G;D	G,G;A(F)(G),G;I$64,H,K;D	K,K;A(F)(K),K;C	·_consts+1376(SB),L;I	H,L,H;D	H,H;A(F)(H),H;I$69,H,H;D	H,H;Y(F)(H),F;SMULL	K,G,H;P$1,F;C$30,G;C$36,K;AB	EQ,G,K,G;P$0,F;C$15,F;AB	NE,G,F,F;Aq	H,F,F;ASR$3,F,F;SCVTFD	F,F1;P$129,J;C$129,F;AB	LS,F,J,F;d$128,F,F;D	F,F;SCVTFD	F,F2;As	F2,F1,F0
AF F0,r0+16(FP)
Q(R)

TEXT ·Fn28733(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$4,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28735(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$8,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28737(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28739(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28741(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$8,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28743(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28745(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28747(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28749(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28751(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28753(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28755(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28757(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28759(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$128,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28761(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$128,L;C$64,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$2,J,$30,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28807(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28327(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28808(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28327(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28811(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28321(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28812(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28321(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28815(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28314(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28816(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28314(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28819(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28395(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28820(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28395(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28822(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28392(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28823(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28392(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28825(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28389(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28826(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28389(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28828(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28385(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28829(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28385(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28832(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28379(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28833(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28379(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28836(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28375(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28837(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28375(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28840(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28369(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28841(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28369(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28844(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28333(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28845(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28333(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28848(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28351(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28849(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28351(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28852(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28345(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28853(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28345(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28856(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28339(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28857(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28339(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28860(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28363(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28861(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28363(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28864(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28357(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28865(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28357(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28868(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28398(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28869(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28398(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28871(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28402(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28872(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28402(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28874(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28404(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28875(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28404(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28878(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28409(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28879(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28409(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28882(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28412(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28883(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28412(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28886(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28417(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28887(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28417(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$2,J,$30,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28890(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$4,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28892(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$8,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28894(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28896(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28898(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$8,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28900(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28902(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$16,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28904(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C$8,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28906(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28908(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$32,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28910(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$16,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28912(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28914(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$64,L;C	L,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28916(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$128,L;C$32,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28918(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;C	c,N;S	a1;a0:A	N,100a;I	G,N,f;D	f,f;A(W)(f),G;I	J,J,J;I	K,K,K;C$128,L;C$64,N;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn28315(SB);A 40a,F
C	m+0(FP),W
C	32(W),f;A	100a,k
A	l4+24(FP),L
I	L,k,Z;D	Z,Z;I	F,F,T;A	T,(f)(Z);I$4,k,N;C	W,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,W;a1:P$16,N;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(W)(H),J;r$4,J,$28,J;A	J,(W)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28964(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28327(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28965(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28327(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28968(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28321(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28969(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28321(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28972(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28314(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28973(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28314(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28976(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28395(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28977(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28395(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28979(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28392(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28980(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28392(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28982(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28389(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28983(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28389(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28985(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28385(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28986(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28385(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28989(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28379(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28990(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28379(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28993(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28375(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28994(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28375(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28997(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28369(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn28998(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28369(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn2900(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	J,J;A(F)(J),G;I	G<<3,G,G;D	G,K;AD	K>>11,G,G;I	G<<15,G,G;D	H,H;Aa$16,G,K;AD	K,G,K;C$4278255360,L;s	L,K,K;Aa$8,G,G;AD	K>>8,G,G;A	G,(F)(H);A	c,(F)(J)
Q(R)

TEXT ·Fn29001(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28333(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29002(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28333(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29005(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28351(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29006(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28351(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29009(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28345(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29010(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28345(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29013(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28339(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29014(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28339(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29017(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28363(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29018(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28363(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29021(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28357(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29022(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28357(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29025(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28398(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29026(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28398(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29028(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28402(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29029(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28402(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29031(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28404(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29032(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28404(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29035(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28409(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29036(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28409(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29039(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28412(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29040(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28412(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29043(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28417(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29044(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;C	c,W;S	a1;a0:A	W,68a;I	G,W,L;D	L,L;A(N)(L),G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn28417(SB);A 32a,F
C	m+0(FP),L
C	32(L),N;A	68a,W
A	l4+24(FP),f
I	f,W,k;D	k,k;A	F,(N)(k);I$4,W,W;C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),K
C	f,L;a1:P$16,W;l	a0;C	c,F;S	a3;a2:I	L,F,H;D	H,H;A(N)(H),J;r$4,J,$28,J;A	J,(N)(H);I$4,F,F;a3:P$16,F;l	a2
Q(R)

TEXT ·Fn29054(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;V	G,a0;d$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a0:I$8,H,G;D	G,G;C	G,48a;A(J)(G),K;V	K,a1;d$4,K,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a1:I$12,H,K;D	K,K;A(J)(K),K;V	K,a2;d$4,K,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a2:D	H,K;A(J)(K),L;V	L,a3;C	K,40a;d$4,L,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	48a,G;C	40a,K;a3:C	c,(J)(G);C	c,(J)(K)
Q(R)

TEXT ·Fn29080(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+1688(SB),L;I	H,L,L;D	L,L;A(K)(L),L;O	L,a0;C$-1,F;S	a2;a0:C	·_consts+1696(SB),N;I	H,N,N;D	N,N;Y(K)(N),K;V	K,a1;C$-1,F;S	a2;a1:I$1228,L,K;C	J,H;C	K,J;C$148,G;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);C	c,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn29142(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;AO$2,G,J;D	H,G;C	G,64a;C$8,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn26111(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;C	64a,L;A	F,(K)(L);O	F,a0
A	l1+12(FP),L
I$44,L,L;D	L,L;A(K)(L),H;C	G,F;C$2,J;C$8570745,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn26098(SB)
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),K;a0:
A	l0+8(FP),F
I$4,F,H;D	H,H;C$1,J;A	J,(K)(H);I$12,F,F;D	F,F
A	l2+16(FP),H
A	H,(K)(F)
Q(R)
a1:
Q(R)

TEXT ·Fn29154(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;C(G)(K),K;D	J,L;C(G)(L),L;u	K,L;Af	a1;y	a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$8,H,H;D	H,H;w(G)(H),H;I$8,J,J;D	J,J;w(G)(J),J;P	H,J;C$1,H;C$-1,J;AB	LO,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29163(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;d$176,L,N;A	N,80(F);d$156,L,N;D	N,N;C$240,W;A	W,(K)(N);d$160,L,N;D	N,N;A	H,(K)(N);d$168,L,N;D	N,N;C$1,W;A	W,(K)(N);V	J,a0;D	J,N;A(K)(N),W;I$4,J,f;D	f,f;A(K)(f),f;P	W,f;Ag	a0
C	F,m+0(FP)
A	L,68a;I$1,W,f;A	f,(K)(N);C$168,G;AI	W,J,G,K;I$8,K,H;d$168,L,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	68a,L;a0:A	L,80(F)
Q(R)

TEXT ·Fn2917(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;I$8,J,K;D	K,K;C(H)(K),K;I$8,G,L;D	L,L;C	K,(H)(L);D	J,K;C(H)(K),K;D	G,L;C	K,(H)(L);I$16,J,K;D	K,K;C(H)(K),K;I$16,G,L;D	L,L;C	K,(H)(L);I$24,J,K;D	K,K;C(H)(K),K;I$24,G,L;D	L,L;C	K,(H)(L);I$32,J,J;D	J,J;A(H)(J),J;I$32,G,G;D	G,G;A	J,(H)(G);C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn2921(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;I$8,J,K;D	K,K;C(H)(K),K;I$8,G,L;D	L,L;C	K,(H)(L);D	J,K;C(H)(K),K;D	G,L;C	K,(H)(L);I$16,J,K;D	K,K;C(H)(K),K;I$16,G,L;D	L,L;C	K,(H)(L);I$24,J,K;D	K,K;C(H)(K),K;I$24,G,L;D	L,L;C	K,(H)(L);I$32,J,J;D	J,J;A(H)(J),J;I$32,G,G;D	G,G;A	J,(H)(G);C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn29229(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	H,G,K;D	K,K;A(F)(K),K;C$5793,L;Aq	L,K,K;I$2048,K,K;Ac$12,K,K;I	J,G,N;D	N,N;A	K,(F)(N);I$4,G,G;a1:P$16,G;l	a0
Q(R)

TEXT ·Fn29232(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;C	c,G;S	a1;a0:I	H,G,K;D	K,K;A(F)(K),K;I	J,G,L;D	L,L;AO$2,K,K;A	K,(F)(L);I$4,G,G;a1:P$128,G;l	a0
Q(R)

TEXT ·Fn29237(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;A	80(F),f;d$320,f,k;A	k,80(F);d$308,f,k;D	k,Z;C$14,T;j	T,(W)(Z);d$4,K,Z;s$255,Z,Z;P$11,Z;AU	a0;t	·_consts+1704(SB),(T,X);I	T,Z,T;D	T,T;Y(W)(T),T;I	Z,X,Z;D	Z,Z;Y(W)(Z),Z;S	a1;a0:C	c,T;C	c,Z;a1:d$300,f,X;D	X,X;A	T,(W)(X);d$304,f,T;D	T,T;A	Z,(W)(T);C	·_consts+1720(SB),Z;A(W)(Z),Z;d$296,f,T;D	T,T;A	Z,(W)(T);d$274,f,Z;D	Z,Z;C	c,(W)(Z);d$282,f,Z;D	Z,Z;C	c,(W)(Z);d$290,f,Z;D	Z,Z;C	c,(W)(Z);t	·_consts+1728(SB),(Z,T);I	K,Z,Z;D	Z,Z;Y(W)(Z),Z;A(W)(T),T;d$2,T,X;I	X<<2,Z,Z;d$265,f,X;D	X,X;C$25278320,g;I	g,Z,Z;D	Z,Z;Y(W)(Z),Z;j	Z,(W)(X);t	·_consts+1744(SB),(n,q);I	K,n,n;D	n,n;Y(W)(n),n;A(W)(q),q;d$2,q,AC;I	AC<<2,n,n;I	g,n,g;D	g,g;Y(W)(g),g;C	g,n;d$266,f,AC;D	AC,AC;j	g,(W)(AC);I	T<<2,T,T;I	q,T,T;C	·_consts+1760(SB),g;I	T,g,g;d$12,g,g;D	g,g;Y(W)(g),g;d$291,f,q;D	q,q;j	g,(W)(q);C	·_consts+1768(SB),g;I	T,g,T;d$12,T,T;D	T,T;Y(W)(T),T;d$292,f,g;D	g,g;j	T,(W)(g);C	·_consts+1776(SB),T;I	Z,T,Z;D	Z,Z;j(W)(Z),Z;d$260,f,T;D	T,T;A	Z,(W)(T);C	·_consts+1776(SB),Z;I	n,Z,Z;D	Z,Z;j(W)(Z),Z;d$264,f,g;D	g,g;A	Z,(W)(g);C	·_consts+1784(SB),g;I	n<<2,g,g;D	g,g;A(W)(g),g;d$290,f,n;P$0,Z;AB	GT,Z,c,q;P$12,q;C$12,AC;AB	GE,AC,q,q;C	g,K;S	a3;a2:D	g,AJ;j(W)(AJ),AJ;I$1,AJ,AJ;r$1,AJ,$31,AJ;D	n,AN;j	AJ,(W)(AN);d$1,q,q;I$1,n,n;I$1,g,g;a3:O	q,a2;A(W)(T),T;Y(W)(X),X;C	·_consts+1784(SB),g;I	X<<2,g,X;D	X,X;A(W)(X),X;d$278,f,g;P$0,T;AB	GT,T,c,T;P$12,T;AB	GE,AC,T,T;S	a5;a4:I	Z,K,n;d$1,n,n;D	n,n;j(W)(n),n;D	X,q;j(W)(q),q;I	q,n,n;I$1,n,n;r$1,n,$31,n;D	g,q;j	n,(W)(q);d$1,T,T;I$1,g,g;I$1,X,X;a5:O	T,a4
C	F,m+0(FP)
A	f,84a;d$256,f,W;C	k,K;C	L,N;C	W,L;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn29235(SB)
C	m+0(FP),W
A	40(W),f;V	f,a6
Q(R)
a6:A	84a,F;A	F,80(W)
Q(R)

TEXT ·Fn29326(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;I$4,J,L;D	L,L;A(G)(L),L;P	K,L;Ar	a1;Aj	a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:D	H,H;A(G)(H),H;D	J,J;A(G)(J),J;P	H,J;C$-1,H;C$1,J;AB	GT,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29337(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	J,G;AQ(F)(G),G;MVN	G,K;D	K,K;I	K>>31,G,G;I$3,G,G;r$3,G,$29,G;D	H,K;AQ	G,(F)(K);I$2,J,J;D	J,J;AQ(F)(J),J;MVN	J,G;D	G,G;I	G>>31,J,J;I$3,J,J;r$3,J,$29,J;I$2,H,H;D	H,H;AQ	J,(F)(H)
Q(R)

TEXT ·Fn29341(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1792(SB),G;I	H,G,G;D	G,G;A(J)(G),G;O	G,a0;C	c,H;S	a2;a0:D	H,G;A(J)(G),G;C	·_consts+1800(SB),K;I	H,K,K;D	K,K;Y(J)(K),K;I	K,G,G;I$256,G,G;D	G,G;Y(J)(G),G;P$3,G;y	a1;C	c,H;S	a2;a1:C	·_consts+1808(SB),G;I	H,G,H;D	H,H;A(J)(H),H;P$3,H;AE	LT,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29351(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;t	·_consts+1816(SB),(N,W);I	H,N,N;D	N,N;A(L)(N),N;I	G,N,G;D	G,G;j(L)(G),G;I	K,W,K;D	K,K;Y(L)(K),K;d$1,K,K;s$31,J,J;I	H,J,H;C	·_consts+1832(SB),J;I	H,J,H;D	H,H;j(L)(H),H;D	G,J;A	K,G;s$31,G,G;Ac	G,J,J;s$1,J,J;D	H,H;Ac	G,H,H;AP$1,H,$1,H;v	J,H,H;v	K<<2,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn29388(SB),$16-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
AS$31,J,a0;A	H,H;D	J,J;Aq	H,J,H;I$256,H,H;ASR$9,H,H;I	G<<7,H,F
C F,r0+24(FP)
Q(R)
a0:AO$7,G,G;C	c,K;d	J,K,J;A	H,H;D	J,J;Aq	H,J,H;I$256,H,H;d	H->9,G,F
C F,r0+24(FP)
Q(R)

TEXT ·Fn29395(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;t	·_consts+1840(SB),(K,L);I	J,K,K;D	K,K;Y(G)(K),K;I	J,L,L;D	L,L;Y(G)(L),L;P	K,L;AB	HI,K,L,K;P$7,K;P$1,H;AU	a0;P$7,K;S	a2;a0:P$2,H;l	a1;P$7,K;Ag	a3;C	·_consts+1488(SB),H;I	J<<4,H,H;D	H,H;A(G)(H),H;P$0,H;AE	GT,F
A F,r0+16(FP)
Q(R)
a1:P$3,H;l	a3;P$7,K;a2:AE	HI,H;S	a4;a3:C	c,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29402(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),Z;D	H,T;A(Z)(T),T;I$4,H,X;D	X,X;A(Z)(X),J;I$8,H,X;D	X,X;A(Z)(X),G;I$12,H,X;D	X,X;A(Z)(X),K;I$16,H,X;D	X,X;A(Z)(X),L;I$20,H,X;D	X,X;A(Z)(X),N;I$24,H,X;D	X,X;A(Z)(X),W;I$28,H,X;D	X,X;A(Z)(X),f;I$32,H,X;D	X,X;A(Z)(X),k;C	T,H;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;A k,48a;M ·gcasmFwdFn29403(SB);C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29414(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$12,J,K;D	K,K;A(G)(K),K;I$4,H,L;D	L,L;A(G)(L),L;I$40,H,N;D	N,N;Y(G)(N),N;C	·_consts+1856(SB),W;I	N,W,W;D	W,W;Y(G)(W),W;I	W,L,L;P	L,K;Ar	a0;I$16,J,J;D	J,J;A(G)(J),J;I$8,H,H;D	H,H;A(G)(H),H;C	·_consts+1864(SB),K;I	N,K,K;D	K,K;Y(G)(K),G;I	G,H,H;P	H,J;AE	GE,H;S	a1;a0:C	c,H;a1:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29422(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	J,J;A(K)(J),J;AO$8,G,L;d	G<<4,L,L;I$204,H,H;D	H,H;I	L,J,J;A(K)(H),H;AS$31,G,a0;I$4,H,H;D	H,H;A(K)(H),H;P	J,H;AU	a1;C	c,J;S	a1;a0:D	H,H;A(K)(H),H;P	J,H;Ag	a1;C	c,J;a1:O	J,a2;C	c,H;S	a4;a2:I$72,J,H;D	H,H;AF(K)(H),F0;I$56,J,H;D	H,H;AF(K)(H),F1;Am	F0,F1;BPL	a3;AF$(0.5),F1;Am	F0,F1;AE	LS,H;S	a4;a3:C	c,H;a4:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn29468(SB),$176-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	K,160a;P$1,G;l	a1;I$12,H,L;D	L,L;I$4,H,N;D	N,N;I$44,J,W;D	W,W;I$44,H,f;D	f,f;I$140,H,k;D	k,k;A(K)(L),L;A(K)(N),G;A(K)(W),N;A(K)(f),W;Y(K)(k),f;AS$3,f,a0;A	G,100a;P$0,L;AB	GT,L,c,L;S	aj;a0:I	G,G,G;A	G,136a;I	N,N,N;I	W,W,W;P$0,L;AB	GT,L,c,L;S	ag;a1:P$2,G;l	a3;I$12,H,L;D	L,L;I$4,H,N;D	N,N;I$48,J,W;D	W,W;I$48,H,f;D	f,f;I$140,H,k;D	k,k;A(K)(L),L;A(K)(N),G;A(K)(W),N;A(K)(f),W;Y(K)(k),f;AS$3,f,a2;A	G,72a;P$0,L;AB	GT,L,c,L;S	ae;a2:I	G,G,G;A	G,132a;I	N,N,N;I	W,W,W;P$0,L;AB	GT,L,c,L;S	ab;a3:I$8,H,L;D	L,L;D	H,N;I$40,J,W;D	W,W;I$40,H,f;D	f,f;I$140,H,k;D	k,k;A(K)(L),L;A(K)(N),G;A(K)(W),N;A(K)(f),W;Y(K)(k),f;AS$3,f,a4;A	G,128a;P$0,L;AB	GT,L,c,L;S	a9;a4:I	G,G,G;A	G,140a;I	N,N,N;I	W,W,W;P$0,L;AB	GT,L,c,L;S	a6;a5:I$32,J,f;D	f,f;A(K)(f),f;I$32,H,k;D	k,k;A(K)(k),k;I	f<<1,N,N;I	k<<1,W,W;d$1,L,L;a6:V	L,a7;V	G,a5;A	W,104a;A	N,108a;A	L,112a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	140a,G;C	160a,K;A	112a,L;A	108a,N;A	104a,W;S	a5;a7:
Q(R)
a8:I$32,J,f;D	f,f;A(K)(f),f;I$32,H,k;D	k,k;A(K)(k),k;I	f,N,N;I	k,W,W;d$1,L,L;a9:V	L,a7;V	G,a8;A	W,116a;A	N,120a;A	L,124a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	128a,G;C	160a,K;A	124a,L;A	120a,N;A	116a,W;S	a8;aa:I$36,J,f;D	f,f;A(K)(f),f;I$36,H,k;D	k,k;A(K)(k),k;I	f<<1,N,N;I	k<<1,W,W;d$1,L,L;ab:V	L,ac;V	G,aa;A	W,144a;A	N,148a;A	L,152a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	132a,G;C	160a,K;A	152a,L;A	148a,N;A	144a,W;S	aa;ac:
Q(R)
ad:I$36,J,f;D	f,f;A(K)(f),f;I$36,H,k;D	k,k;A(K)(k),k;I	f,N,N;I	k,W,W;d$1,L,L;ae:V	L,ac;V	G,ad;A	W,156a;A	N,64a;A	L,68a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	72a,G;C	160a,K;A	68a,L;A	64a,N;A	156a,W;S	ad;af:I$36,J,f;D	f,f;A(K)(f),f;I$36,H,k;D	k,k;A(K)(k),k;I	f<<1,N,N;I	k<<1,W,W;d$1,L,L;ag:V	L,ah;V	G,af;A	W,76a;A	N,80a;A	L,84a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	136a,G;C	160a,K;A	84a,L;A	80a,N;A	76a,W;S	af;ah:
Q(R)
ai:I$36,J,f;D	f,f;A(K)(f),f;I$36,H,k;D	k,k;A(K)(k),k;I	f,N,N;I	k,W,W;d$1,L,L;aj:V	L,ah;V	G,ai;A	W,88a;A	N,92a;A	L,96a;C	N,H;C	W,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	100a,G;C	160a,K;A	96a,L;A	92a,N;A	88a,W;S	ai

TEXT ·Fn29472(SB),$48-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),W;D	H,f;I$4,H,k;D	k,k;I$8,H,Z;D	Z,Z;I$12,H,T;D	T,T;AO$2,L,X;I	X<<1,X,X;I	K<<2,X,X;C	·_consts+1872(SB),g;I	X,g,X;D	X,X;A(W)(X),X;t	56(F),(g,n);A(W)(f),f;A(W)(k),k;A(W)(Z),L;A(W)(T),W;u	n,X;AH	a1;I	X<<4,g,Z;t(Z),(Z,AA);C	Ty16(SB),H;u	H,Z;l	a0;C(AA),Z;d	f,k,K;d	L,W,N;C	J,H;C	G,J;C	f,G;M(Z)
C F,r0+32(FP)
Q(R)
a0:C	Z,F;C	Ty2(SB),J;M	Tsig(SB);a1:M	Tbnd(SB);AG$0

TEXT ·Fn29500(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$48,H,G;D	G,G;A(J)(G),G;I$64,H,K;D	K,K;A(J)(K),K;P	G,K;y	a0;C$1,H;S	a2;a0:I$56,H,K;D	K,K;A(J)(K),K;P	G,K;y	a1;C$1,H;S	a2;a1:I$68,H,G;D	G,G;A(J)(G),G;I$60,H,H;D	H,H;A(J)(H),H;P	G,H;AE	NE,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29547(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$2,H,K;D	K,K;Y(G)(K),K;D	H,H;Y(G)(H),H;t	·_consts+1880(SB),(L,N);I	H,L,L;D	L,L;Y(G)(L),L;I	H,N,H;D	H,H;Y(G)(H),H;P	L,H;AB	HI,L,H,H;P$1,J;AE	HI,J;P$15,K;AE	EQ,G;P$23,K;AE	EQ,K;v	K,G,G;s	J,G,J;P$7,H;AE	HI,H;s	J,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29574(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4056,H,G;D	G,G;I$4060,H,H;D	H,H;A(J)(G),G;A(J)(H),H;V	H,a0;I$132,H,H;D	H,H;Y(J)(H),H;S	a1;a0:C	c,H;a1:V	G,a2;I$132,G,G;D	G,G;Y(J)(G),J;S	a3;a2:C	c,J;a3:I	H,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29600(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4048,H,G;D	G,G;A(J)(G),G;D	G,G;A(J)(G),G;I$155,G,K;D	K,K;Y(J)(K),K;AS$6,K,a3;I$24,G,K;D	K,K;Y(J)(K),K;P$2,K;y	a2;I$2,G,K;D	K,K;Y(J)(K),K;P$23,K;AE	NE,L;P$15,K;AE	NE,K;AR	K,L;l	a1;D	G,K;Y(J)(K),K;t	·_consts+1896(SB),(L,N);I	K,L,L;D	L,L;Y(J)(L),L;I	K,N,K;D	K,K;Y(J)(K),K;P	L,K;AB	HI,L,K,K;P$2,K;Af	a0;I$17,G,K;D	K,K;j(J)(K),K;I$16,G,G;P$0,K;C$2,K;C$1,L;AB	GT,K,L,K;S	a7;a0:C	c,F;S	a5;a1:C	c,F;S	a5;a2:C	c,F;S	a4;a3:C	c,F;a4:
A F,r0+16(FP)
Q(R)
a5:AD$1,F,F;S	a4;a6:I$1,G,G;d$1,K,K;a7:V	K,a8;D	G,L;j(J)(L),L;C	·_consts+1912(SB),N;I	H,N,N;D	N,N;A(J)(N),N;SBFIZ$2,L,$8,L;I	L<<3,L,L;I	N,L,L;I$32,L,L;D	L,L;Y(J)(L),L;P$1,L;l	a6;C	c,F;S	a5;a8:C$1,F;S	a5

TEXT ·Fn29617(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$2,H,K;D	K,K;Y(G)(K),K;D	H,H;Y(G)(H),H;t	·_consts+1920(SB),(L,N);I	H,L,L;D	L,L;Y(G)(L),L;I	H,N,H;D	H,H;Y(G)(H),H;P	L,H;AB	HI,L,H,H;P$1,J;AE	HI,J;P$15,K;AE	EQ,G;P$23,K;AE	EQ,K;v	K,G,G;s	J,G,J;P$7,H;AE	HI,H;s	J,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn2965(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	K,64a;I$24,H,H;C	c,J;C$80,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB)
A	l0+8(FP),K
I$16,K,L;D	L,L;C$-1110518062304271993,N;C	64a,W;C	N,(W)(L);I$8,K,L;D	L,L;C$-81985529216486896,N;C	N,(W)(L);D	K,K;C$81985529216486895,L;C	L,(W)(K)
Q(R)

TEXT ·Fn29656(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$2,H,K;D	K,K;Y(G)(K),K;D	H,H;Y(G)(H),H;t	·_consts+1936(SB),(L,N);I	H,L,L;D	L,L;Y(G)(L),L;I	H,N,H;D	H,H;Y(G)(H),H;P	L,H;AB	HI,L,H,H;P$1,J;AE	HI,J;P$15,K;AE	EQ,G;P$23,K;AE	EQ,K;v	K,G,G;s	J,G,J;P$7,H;AE	HI,H;s	J,H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29672(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;C	·_consts+1952(SB),K;I	G<<2,K,G;D	G,G;A(F)(G),G;I$8,H,H;D	H,H;A	G,(F)(H);P$1,J;l	a0;C$18797,J;S	a1;a0:P$2,J;l	a2;C$18798,J;a1:A	J,(F)(H);a2:
Q(R)

TEXT ·Fn29727(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;P$12,H;AU	a0;A	H,J;s$31,J,J;C$1,G;AO	J,G,J;C$6160,G;AR	G,J;l	a2;a0:d$17,H,J;s$255,J,J;P$2,J;AH	a1;C$512,F
A F,r0+16(FP)
Q(R)
a1:C	32(F),J;C	·_consts+1960(SB),G;I	H<<2,G,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
Q(R)
a2:C$1024,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29770(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),N;d$16,N,W;A	W,80(F);t	56(F),(W,f);A	H,k;P$0,K;C$12809864,Z;C$25619984,T;AB	NE,Z,T,Z;u	f,k;AH	a2;I	k<<4,W,W;t(W),(W,AA);C	Ty10(SB),H;u	H,W;l	a1
C	F,m+0(FP)
A	N,52a;C(AA),W;d$4,N,L;C	J,H;C	G,J;C	Z,G;C	c,K;M(W)
C	m+0(FP),N
A	40(N),W;V	W,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:A	52a,H;A	H,80(N)
A F,r0+24(FP)
Q(R)
a1:C	W,F;C	Ty2(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AG$0

TEXT ·Fn29788(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$255,J;l	a0;C	c,H;S	a3;a0:C	32(F),G;C	·_consts+1376(SB),K;I	H,K,H;D	H,H;A(G)(H),H;I$60,H,H;D	H,H;Y(G)(H),H;O	H,a1;C	c,H;S	a3;a1:A	J,H;s$31,H,H;C$1,J;AO	H,J,J;C$2033663,G;AR	G,J;y	a2;C$3083263,J;Ac	H,J,H;s$1,H,H;S	a3;a2:C	c,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn29801(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),Z;C	·_consts+1968(SB),T;I	H,T,T;D	T,T;Y(Z)(T),Z;P$2,Z;l	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C$475672,Z;I	Z,H,Z;C	c,G;C	J,K;C	c,L;C	c,N;C	c,W;C	c,f;C	c,k;C	Z,J;C F,8a;U(H,J),16a;C G,24a;U(K,L),32a;U(N,W),40a;U(f,k),48a;M ·gcasmFwdFn29802(SB)
C	m+0(FP),Z
C	32(Z),Z;C	·_consts+1976(SB),T
A	l0+8(FP),X
I	X,T,T;D	T,T
A	l1+12(FP),X
AW$3,X,$29,X;I$15,X,X;A	X,X;C	X,(Z)(T);a0:
Q(R)

TEXT ·Fn29811(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;d$6,H,H;A	H,G;s$31,G,G;C$585,K;Ac	G,K,G;AM$0,G,a0;C	32(F),G;s$255,H,H;t	·_consts+1984(SB),(K,L);I	H,K,H;D	H,H;Y(G)(H),H;I	J,J,J;I	J<<1,J,J;I	H,J,H;I	H,L,H;D	H,H;Y(G)(H),H;S	a1;a0:C$255,H;a1:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn30103(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$8,J,J;D	J,J;I$4,H,G;D	G,G;A(F)(J),J;A	J,(F)(G);O	J,a0;C	c,J;C	c,G;S	a1;a0:I$4,J,G;D	G,G;A(F)(G),G;I$8,J,J;D	J,J;A(F)(J),J;I	J<<3,G,J;a1:I$8,H,K;D	K,K;A	J,(F)(K);D	H,H;A	G,(F)(H)
Q(R)

TEXT ·Fn30176(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),K;D	J,L;A(G)(L),L;P	K,L;Af	a1;Ag	a0;C$1,F
A F,r0+16(FP)
Q(R)
a0:I$4,H,H;D	H,H;A(G)(H),H;I$4,J,J;D	J,J;A(G)(J),J;P	H,J;C$-1,H;C$1,J;AB	GT,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn30180(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,J,K;D	K,K;A	c,(G)(K);I$16,J,K;D	K,K;A	J,(G)(K);A	H,K;CBZ	K,a1;SBFIZ$2,H,$32,L;C$2147418112,N;UDIV	K,N,K;C$4294967295,N;u	N,L;Ag	a0;C	c,F;S	a2;a0:u$4,K;AH	a1;C	c,F;S	a2;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
AO$2,H,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G
A	l0+8(FP),H
A	l1+12(FP),J
a2:D	J,K;A	F,(G)(K);V	F,a3;I$12,J,K;D	K,K;A	H,(G)(K);I$4,J,H;D	H,H;A	F,(G)(H);a3:P$0,F;AE	NE,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn30259(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$20,G,L;D	L,L;C$27,N;A	N,(K)(L);D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1
Q(R)
a1:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn30260(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$20,G,L;D	L,L;C$27,N;A	N,(K)(L);D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1
Q(R)
a1:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3033(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;C	·_consts+8(SB),N;A(L)(N),N;O	N,a0;C	c,L;S	a1;a0:C	·_consts+152(SB),N;A(L)(N),L;a1:V	L,a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C$8663311,G;C$16,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn10981(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;V	F,a2;C$-1,F;S	a6;a2:C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
C$8663328,G;C$17,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn10981(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;V	L,a4;a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:V	F,a5;C$-1,F;S	a6;a5:C	c,F;a6:
A F,r0+16(FP)
Q(R)

TEXT ·Fn30365(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$364,H,G;D	G,G;A(J)(G),G;A	G,68a;I$24,H,K;D	K,K;C	K,80a;A(J)(K),K;D	K,K;C(J)(K),K;I$32,G,L;D	L,L;C	L,72a;C	K,(J)(L);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn30369(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	68a,H;C$127,J;C$7,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn30368(SB)
C	m+0(FP),K
A	40(K),L;V	L,a1;a0:
Q(R)
a1:C	32(K),F;A	68a,H;I$40,H,H;D	H,H;C	c,(F)(H);C	80a,H;A(F)(H),H;C	72a,J;C(F)(J),J;D	H,H;C	J,(F)(H)
Q(R)

TEXT ·Fn30405(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$216,H,J;D	J,J;A	c,(F)(J);I$416,H,J;D	J,J;A	c,(F)(J);I$144,H,J;D	J,J;A	c,(F)(J);I$440,H,H;D	H,H;A(F)(H),H;I$164,H,J;D	J,J;A	c,(F)(J);I$24,H,J;D	J,J;A	c,(F)(J);I$12,H,H;D	H,H;C	c,(F)(H)
Q(R)

TEXT ·Fn30527(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),f;A	96(F),k;d	k,f,k;P$65536,k;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),k;d$32,f,f;A	f,80(F);I$432,H,f;D	f,f;A(k)(f),f;I$4,f,f;D	f,f;A(k)(f),f;t	56(F),(k,Z);u	Z,f;AH	a3;I	f<<4,k,f;t(f),(f,AA);C	Ty17(SB),k;u	k,f;l	a2
C	F,m+0(FP)
C(AA),f;C	J,L;C	G,N;C	K,W;C	c,J;C	c,G;C	c,K;M(f)
C	m+0(FP),f
A	40(f),k;V	k,a1
Q(R)
a1:A	80(f),F;I$32,F,F;A	F,80(f)
Q(R)
a2:C	f,F;C	k,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn30531(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),f;A	96(F),k;d	k,f,k;P$65536,k;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),k;d$32,f,f;A	f,80(F);I$432,H,f;D	f,f;A(k)(f),f;I$8,f,f;D	f,f;A(k)(f),f;t	56(F),(k,Z);u	Z,f;AH	a3;I	f<<4,k,f;t(f),(f,AA);C	Ty17(SB),k;u	k,f;l	a2
C	F,m+0(FP)
C(AA),f;C	J,L;C	G,N;C	K,W;C	c,J;C	c,G;C	c,K;M(f)
C	m+0(FP),f
A	40(f),k;V	k,a1
Q(R)
a1:A	80(f),F;I$32,F,F;A	F,80(f)
Q(R)
a2:C	f,F;C	k,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn30535(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),f;A	96(F),k;d	k,f,k;P$65536,k;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),k;d$32,f,f;A	f,80(F);I$432,H,f;D	f,f;A(k)(f),f;I$12,f,f;D	f,f;A(k)(f),f;t	56(F),(k,Z);u	Z,f;AH	a3;I	f<<4,k,f;t(f),(f,AA);C	Ty17(SB),k;u	k,f;l	a2
C	F,m+0(FP)
C(AA),f;C	J,L;C	G,N;C	K,W;C	c,J;C	c,G;C	c,K;M(f)
C	m+0(FP),f
A	40(f),k;V	k,a1
Q(R)
a1:A	80(f),F;I$32,F,F;A	F,80(f)
Q(R)
a2:C	f,F;C	k,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn30615(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$8,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),J;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn30352(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C$1,H;C F,8a;A H,16a;M ·gcasmFwdFn37793(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;M Hp2(SB);S	a2;a1:
Q(R)
a2:S	a2;a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn30670(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$20,G,L;D	L,L;C$46,N;A	N,(K)(L);D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1
Q(R)
a1:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn30749(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;C	32(F),L;P$65536,K;AL	a0;M Hp2(SB);S	a7;a0:d$32,G,G;A	G,80(F);O	H,a1;C	F,J;S	a3;a1:I$24,H,G;D	G,G;A(L)(G),G;O	G,a2;C	F,J;S	a3;a2:t	56(F),(K,L);u	L,G;AH	a6;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a5
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a4;a3:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a4:
Q(R)
a5:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AG$0;S	a7

TEXT ·Fn30750(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a2
C	F,m+0(FP)
C	32(F),G;I$28,H,K;D	K,K;I$24,H,L;D	L,L;A(G)(K),K;A(G)(L),L;V	L,a0;t	56(F),(G,N);u	N,L;AH	a6;I	L<<4,G,G;t(G),(G,AA);C	Ty1(SB),L;u	L,G;l	a5
A	H,l0+8(FP)
A	J,l1+12(FP)
A	K,36a;C(AA),J;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G
A	l0+8(FP),H
A	l1+12(FP),J
A	36a,K;a0:O	J,a2;I$8,K,L;D	L,L;A(G)(L),G;t	56(F),(L,N);u	N,G;AH	a4;I	G<<4,L,G;t(G),(G,AA);C	Ty3(SB),L;u	L,G;l	a3;C(AA),G;C	H,J;C	K,H;M(G)
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:
Q(R)
a2:
Q(R)
a3:C	G,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);AG$0

TEXT ·Fn30826(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$36,H,G;D	G,G;A(J)(G),G;I$32,H,H;D	H,H;A(J)(H),K;I$3,K,L;P	L,G;AU	a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:D	K,G;A(J)(G),F;I$4,K,G;A	G,(J)(H)
A F,r0+16(FP)
Q(R)

TEXT ·Fn3085(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$1,J;S	a1;a0:I	J,J,J;a1:P$16,J;Af	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$4,H,K;D	K,K;A	c,(G)(K);D	H,K;A	J,(G)(K);C	J,H;C$8,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a2
Q(R)
a2:C	32(G),H
A	l0+8(FP),J
I$8,J,J;D	J,J;A	F,(H)(J)
Q(R)

TEXT ·Fn30860(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$72,J,K;D	K,K;C$1869968492,L;A	L,(G)(K);I$36,H,K;D	K,K;A(G)(K),K;I$124,J,L;D	L,L;A	K,(G)(L);I$20,H,N;D	N,N;C(G)(N),N;I$108,J,W;D	W,W;C	N,(G)(W);I$28,H,H;D	H,H;C(G)(H),H;I$116,J,J;D	J,J;C	H,(G)(J);s$-2,K,H;A	H,(G)(L);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn30897(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
AS$31,J,a0;I	J,G,H;I$32,H,H;P$0,H;AB	GT,H,c,H;s$2147483584,H,F
A F,r0+24(FP)
Q(R)
a0:d	J,G,H;I$32,H,H;s$-64,H,H;C	c,J;d	H,J,H;A	H,J;s	J->31,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn30898(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
AS$31,J,a2;I	G,J,H;AM$31,H,a0;C$32,H;S	a1;a0:s$-64,H,H;v$32,H,H;a1:C	H,F
A F,r0+24(FP)
Q(R)
a2:d	J,G,H;s$-64,H,H;AD$-32,H,J;AY$32,H;C$-32,H;AB	LT,H,J,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn30900(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
AS$31,J,a0;I	J,G,H;I$16,H,H;P$0,H;AB	GT,H,c,H;s$2147483616,H,F
A F,r0+24(FP)
Q(R)
a0:d	J,G,H;I$16,H,H;s$-32,H,H;C	c,J;d	H,J,H;A	H,J;s	J->31,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn30903(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
AS$31,J,a0;I	J,G,H;I$63,H,H;P$0,H;AB	GT,H,c,H;s$2147483584,H,F
A F,r0+24(FP)
Q(R)
a0:d	J,G,H;I$63,H,H;s$-64,H,H;C	c,J;d	H,J,H;A	H,J;s	J->31,H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn30956(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;I$516,H,H;D	H,H;A(F)(H),H;O	H,a0;I$8,J,H;D	H,H;A(F)(H),H;I	G<<3,H,H;D	H,H;A(F)(H),L;I	L,K,K;A	K,(F)(H);a0:I$16,J,H;D	H,H;A(F)(H),H;I	H,G,H;D	H,H;Y(F)(H),J;v$8,J,J;j	J,(F)(H)
Q(R)

TEXT ·Fn30958(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;I$516,H,H;D	H,H;A(F)(H),H;P$7,H;y	a0;I$8,J,H;D	H,H;A(F)(H),H;I	G<<3,H,H;I$4,H,H;D	H,H;A(F)(H),L;I	L,K,K;A	K,(F)(H);a0:I$16,J,H;D	H,H;A(F)(H),H;I	H,G,H;D	H,H;Y(F)(H),J;v$16,J,J;j	J,(F)(H)
Q(R)

TEXT ·Fn31015(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$52,J,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),L;C	J,H;C	c,J;C	c,G;C	c,K;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1
Q(R)
a1:C	32(L),H
A	l0+8(FP),J
I$544,J,J;D	J,J;A	F,(H)(J);A	80(L),F;I$32,F,F;A	F,80(L)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3102(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;O	H,a0;C	·_consts+160(SB),L;A	J,(K)(L);S	a1;a0:
A	G,l2+16(FP)
I$4,H,L;D	L,L;A	J,(K)(L);C	·_consts+160(SB),L;A	J,(K)(L);C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3097(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l2+16(FP),G
a1:C	c,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3097(SB)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn31023(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$760,G,G;D	G,G;A(K)(G),G;I$3080,G,G;D	G,G;A(K)(G),G;I$8,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31024(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$760,G,G;D	G,G;A(K)(G),G;I$3080,G,G;D	G,G;A(K)(G),G;I$12,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31053(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$588,H,N;D	N,N;A(W)(N),N;I$48,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31055(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$588,H,L;D	L,L;A(N)(L),L;I$56,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31058(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	96(F),W;d	W,N,W;P$65536,W;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),W;d$32,N,N;A	N,80(F);I$588,H,N;D	N,N;A(W)(N),N;I$68,N,N;D	N,N;A(W)(N),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty10(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;M(N)
C	m+0(FP),N
A	40(N),W;V	W,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31059(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$588,H,G;D	G,G;A(K)(G),G;V	G,a1;I$72,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2
Q(R)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn31064(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$600,H,G;D	G,G;A(K)(G),G;V	G,a1;I$8,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2
Q(R)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn3111(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;C	·_consts+168(SB),G;C	c,(J)(G);C	·_consts+176(SB),G;A(J)(G),H;V	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn32794(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	·_consts+176(SB),J;C	32(F),G;A	c,(G)(J);a0:C	c,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3114(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
C	32(F),G;D	H,K;A(G)(K),G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn13420(SB);C 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;C	32(G),L
A	l2+16(FP),N
A	l3+20(FP),W
I	W,N,N;D	N,N;C	F,(L)(N);CBZ	F,a1;C	G,F;C$8729643,H;C$8192,J;C$8550760,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
A F,r0+32(FP)
Q(R)
a1:C	c,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn31212(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;A	J,(G)(K);I$7,J,K;D	K,K;Y(G)(K),K;I$6,J,J;D	J,J;Y(G)(J),J;I$32,H,L;D	L,L;C$4294967295,N;C	N,(G)(L);I$40,H,H;D	H,H;v	J<<8,K,J;r$1,J,$31,J;A	J,(G)(H);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31232(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;A	J,(G)(K);I$12,J,J;D	J,J;A(G)(J),J;I$32,H,K;D	K,K;j	c,(G)(K);I$48,H,H;D	H,H;Aa$16,J,K;AD	J,K,K;C$4278255360,L;s	L,K,K;Aa$8,J,J;AD	K>>8,J,J;A	J,(G)(H);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31245(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$16,H,K;D	K,K;A	J,(G)(K);I$6,J,J;D	J,J;A(G)(J),J;I$36,H,K;D	K,K;C	c,(G)(K);I$32,H,H;D	H,H;Aa$16,J,K;AD	J,K,K;C$4278255360,L;s	L,K,K;Aa$8,J,J;AD	K>>8,J,J;A	J,(G)(H);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31348(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),K;A	K,68a;d$16,K,L;A	L,80(F);d$4,K,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31298(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;O	F,a2;C	32(K),H;A	68a,J;d$4,J,G;D	G,G;A(H)(G),G
A	l3+20(FP),L
P$2,L;Af	a0
A	l2+16(FP),N
S	a5;a0:
A	l2+16(FP),G
S	a3;a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:A	68a,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a3:D	G,G;j	c,(H)(G);S	a2;a4:I$1,G,G;a5:D	G,W;Y(H)(W),W;C	W,f;V	f,a6;D	N,f;j	W,(H)(f);d$1,L,L;I$1,N,N;P$1,L;AU	a4;C	N,G;S	a3;a6:C	N,G;S	a3

TEXT ·Fn31407(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;O	L,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
D	H,L;A(K)(L),G;A	G,68a;I$16,H,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31421(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;V	F,a0;C	F,L;S	a3;a0:
A	l0+8(FP),L
I$52,L,H;C	K,F
A	l1+12(FP),J
A	68a,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31421(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	F,L;a3:C	L,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31415(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$140,H,K;D	K,K;A	c,(G)(K);I$112,H,K;D	K,K;A	c,(G)(K);I$12,H,K;D	K,K;C	K,48a;A(G)(K),J;A	J,44a;I$28,H,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn31416(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),G
I$64,G,H;A	44a,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn31416(SB)
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:
Q(R)
a1:C	32(G),F;C	48a,H;C	c,(F)(H)
Q(R)

TEXT ·Fn31432(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$52,H,K;D	K,K;I$12,H,N;D	N,N;A(L)(N),N;I$56,N,N;D	N,N;A(L)(N),N;I$12,N,N;D	N,N;A(L)(N),N;t	56(F),(W,f);A(L)(K),H;u	f,N;AH	a3;I	N<<4,W,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31442(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$52,H,K;D	K,K;I$12,H,N;D	N,N;A(L)(N),N;I$56,N,N;D	N,N;A(L)(N),N;I$8,N,N;D	N,N;A(L)(N),N;t	56(F),(W,f);A(L)(K),H;u	f,N;AH	a3;I	N<<4,W,K;t(K),(K,AA);C	Ty14(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;C	c,J;C	c,G;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K);C	c,F
A F,r0+16(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3151(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$48,H,G;D	G,G;A(K)(G),H;V	H,a1;D	H,G;A(K)(G),G;I$4,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2
Q(R)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn31520(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	J,a0;C	c,F;S	a2;a0:C	32(F),K;I$12,H,L;D	L,L;A(K)(L),H;I$22,H,L;D	L,L;w(K)(L),L;I$58,H,N;D	N,N;w(K)(N),N;I$4,H,W;D	W,W;A(K)(W),K;I	L,J,L;I	N,L,L;P	L,K;Af	a1;C	c,F;S	a2;a1:
C	F,m+0(FP)
C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn30733(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a3;a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31553(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;D	H,G;A(J)(G),G;I$420,G,K;D	K,K;A(J)(K),K;I$24,H,L;D	L,L;A	K,(J)(L);I$424,G,K;D	K,K;A(J)(K),K;I$28,H,L;D	L,L;A	K,(J)(L);I$488,G,G;D	G,G;A(J)(G),G;I$20,G,K;D	K,K;A(J)(K),K;I$20,H,L;D	L,L;A	K,(J)(L);I$28,G,G;D	G,G;A(J)(G),G;I$16,H,H;D	H,H;A	G,(J)(H);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31598(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;I$8,J,L;D	L,L;A(G)(L),L;P	K,L;l	a5;P$1,K;l	a2;D	J,K;A(G)(K),K;D	H,L;A(G)(L),L;P	K,L;Ar	a1;Ah	a0;P$0,K;Aj	ad;I$12,J,J;D	J,J;A(G)(J),J;I$12,H,H;D	H,H;A(G)(H),H;I	K<<2,J,J;I	K<<2,H,H;d$4,J,J;d$4,H,H;S	af;a0:C$-1,F;S	ac;a1:C$1,F;S	ac;a2:D	H,K;A(G)(K),K;D	J,L;A(G)(L),L;P	K,L;Ar	a4;Ah	a3;P$0,K;Aj	a7;I$12,H,H;D	H,H;A(G)(H),H;I$12,J,J;D	J,J;A(G)(J),J;I	K<<2,H,H;I	K<<2,J,J;d$4,H,H;d$4,J,J;S	a9;a3:C$-1,F;S	a6;a4:C$1,F;S	a6;a5:P$1,K;C$-1,H;C$1,J;AB	EQ,H,J,F
A F,r0+16(FP)
Q(R)
a6:
A F,r0+16(FP)
Q(R)
a7:C	c,F;S	a6;a8:d$1,K,K;d$4,H,H;d$4,J,J;a9:D	H,L;A(G)(L),L;D	J,N;A(G)(N),N;P	L,N;Af	ab;AU	aa;P$1,K;l	a8;S	a7;aa:C$-1,F;S	a6;ab:C$1,F;S	a6;ac:
A F,r0+16(FP)
Q(R)
ad:C	c,F;S	ac;ae:d$1,K,K;d$4,J,J;d$4,H,H;af:D	J,L;A(G)(L),L;D	H,N;A(G)(N),N;P	L,N;Af	ah;AU	ag;P$1,K;l	ae;S	ad;ag:C$-1,F;S	ac;ah:C$1,F;S	ac

TEXT ·Fn31604(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$8,H,G;D	G,G;C(F)(G),K;I$8,J,L;D	L,L;C(F)(L),N;C	N,(F)(G);D	H,H;C(F)(H),G;D	J,J;C(F)(J),N;C	N,(F)(H);C	G,(F)(J);C	K,(F)(L)
Q(R)

TEXT ·Fn31611(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,H,K;D	K,K;A(G)(K),K;P$1,K;l	a0;C$-1,H;S	a2;a0:D	H,K;A(G)(K),K;P$1,K;Ah	a3;I$12,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;P	H,J;AH	a1;C$1,H;S	a2;a1:CSETM	HI,H;a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn31624(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,L;A	c,(K)(L);I$8,H,L;D	L,L;A	c,(K)(L);I$4,H,L;D	L,L;A(K)(L),L;P$0,L;Aj	a0;AO$2,L,G;V	G,a0;I$12,H,L;D	L,L;A(K)(L),H;C	c,J;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);a0:
Q(R)

TEXT ·Fn31675(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$143,H,G;D	G,G;Y(F)(G),K;P$7,J;C$7,L;AB	HS,L,J,L;P$0,J;C$1,J;AB	NE,L,J,J;P	K,J;y	a0;j	J,(F)(G);I$140,H,H;D	H,H;Y(F)(H),J;C$253,G;s	G,J,J;j	J,(F)(H);a0:
Q(R)

TEXT ·Fn31676(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	J,a2;C	32(F),G;I$136,H,K;D	K,K;A(G)(K),L;V	L,a1;D	L,N;A(G)(N),N;I$4,N,N;D	N,N;A(G)(N),G;t	56(F),(N,W);u	W,G;AH	a4;I	G<<4,N,G;t(G),(G,AA);C	Ty1(SB),N;u	N,G;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,32a;C(AA),J;C	L,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),G
A	l0+8(FP),H
A	l1+12(FP),J
C	32a,K;S	a1;a0:
Q(R)
a1:A	J,(G)(K);I$140,H,F;D	F,F;Y(G)(F),H;C$253,J;s	J,H,H;j	H,(G)(F);a2:
Q(R)
a3:C	G,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn31719(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);D	H,K;A(L)(K),K;I$88,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;C	J,G;C$6,J;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K);P$366,F;AE	EQ,F
A F,r0+16(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31747(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25833332,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn31810(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	G,L;A(K)(L),K;P$0,K;Ah	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	J,H;C$9401236,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F;O	F,a0
C	m+0(FP),F
A	l0+8(FP),H
C$2,J;C$12,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31688(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$22,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31688(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1
Q(R)
a0:
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn31721(SB)
C	m+0(FP),K
A	40(K),K;V	K,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn31884(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25837944,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn31928(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);D	H,L;A(N)(L),L;I$56,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty18(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;A	J,J;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn31975(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),L;D	G,N;A(L)(N),W;P$0,W;Ah	a2;I$112,H,W;D	W,W;A(L)(W),W;V	W,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
I$8,W,L;C	J,H;C	L,J;C	G,K;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn32666(SB)
C	m+0(FP),F
A	40(F),L;O	L,a0
A	l0+8(FP),H
A	l2+16(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),G;V	G,a2;a0:
Q(R)
a1:C$7,F;A	F,(L)(N)
Q(R)
a2:
Q(R)

TEXT ·Fn3202(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;d$56,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn35002(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
a0:d$52,H,G;D	G,G;A(J)(G),J;V	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35002(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
a1:d$8,H,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a2:
Q(R)

TEXT ·Fn32116(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C F,8a;U(H,J),16a;M ·gcasmFwdFn31669(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(G),H;D	F,J;C$25842684,G;A	G,(H)(J)
A	l1+12(FP),J
I$232,J,G;D	G,G;AF(H)(G),F0;I$232,F,G;D	G,G;AF	F0,(H)(G);I$240,J,G;D	G,G;C(H)(G),G;I$240,F,K;D	K,K;C	G,(H)(K);I$248,J,J;D	J,J;w(H)(J),J;I$248,F,G;D	G,G;AQ	J,(H)(G)
A F,r0+16(FP)
Q(R)

TEXT ·Fn32125(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$80,H,L;D	L,L;D	H,W;A(N)(W),W;I$164,W,W;D	W,W;A(N)(W),W;t	56(F),(f,k);A(N)(L),L;u	k,W;AH	a3;I	W<<4,f,N;t(N),(N,AA);C	Ty5(SB),W;u	W,N;l	a2
C	F,m+0(FP)
C(AA),N;C	G,K;C	J,G;C	L,J;M(N)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32127(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C F,8a;U(H,J),16a;M ·gcasmFwdFn31687(SB)
C	m+0(FP),G
A	40(G),K;V	K,a0;AF	c,F0
AF F0,r0+16(FP)
Q(R)
a0:C	32(G),J
A	l0+8(FP),G
I$128,G,K;D	K,K;AF(J)(K),F0;AF	F0,48a;I$68,G,K;D	K,K;A(J)(K),K;I$64,G,G;D	G,G;A(J)(G),J;I	J,K,F;C$1000,H;V H,gcasmdivs124;AY$1,H;y gcasmdivs124;An H,F,F;B gcasmdivd124;gcasmdivs124:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd124:AF	48a,F0;AF	·gcf64_408f400000000000(SB),F1;As	F1,F0,F0;Au	F,F1;FADDD	F1,F0,F0;AF	·gcf64_40f5180000000000(SB),F1;As	F1,F0,F0;FRINTMD	F0,F0
AF F0,r0+16(FP)
Q(R)

TEXT ·Fn32141(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;C	K,32a;AS$31,H,a0;C	H,F;C	J,H;V H,gcasmdivs56;AY$1,H;y gcasmdivs56;An H,F,F;B gcasmdivd56;gcasmdivs56:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd56:S	a1;a0:I$1,H,F;C	J,H;V H,gcasmdivs72;AY$1,H;y gcasmdivs72;An H,F,F;B gcasmdivd72;gcasmdivs72:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd72:d$1,F,F;a1:
A	l2+16(FP),H
V	H,a2;D	H,H
A	l0+8(FP),J
A	l1+12(FP),G
MSUBW	G,J,F,J;C	32a,G;A	J,(G)(H);a2:
A F,r0+24(FP)
Q(R)

TEXT ·Fn32240(SB),$64-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+2000(SB),G;A(J)(G),H;V	H,a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),J;C	·_consts+2000(SB),H;A	c,(J)(H);a0:C	·_consts+2008(SB),H;A	c,(J)(H);C	·_consts+2016(SB),H;A	c,(J)(H);C$1,F
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn32261(SB),$64-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+2024(SB),G;A(J)(G),H;V	H,a2
C	F,m+0(FP)
D	H,G;A(J)(G),J;V	J,a0;A	H,52a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	52a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),J;S	a2;a1:C	c,F
A F,r0+8(FP)
Q(R)
a2:C	·_consts+2024(SB),H;A	c,(J)(H);C$1,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn32262(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25849160,K;A	K,(J)(G);I$196,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$132,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$68,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$4,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn32278(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$140,H,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),G;V	G,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(J),H;I$32,H,H;A	H,80(J);P$0,F;C$144,H;C$4,J;AB	NE,H,J,H
A	l0+8(FP),J
I	J,H,F
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32279(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$140,H,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),G;V	G,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(J),H;I$32,H,H;A	H,80(J);P$0,F;C$212,H;C$72,J;AB	NE,H,J,H
A	l0+8(FP),J
I	J,H,F
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32282(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$140,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;D	F,K;C$25849596,L;A	L,(G)(K);I$8,F,H
A	l0+8(FP),G
I$8,G,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;A	68a,G;I$76,G,H
A	l0+8(FP),G
I$76,G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn32312(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),H;D	J,G;D	H,L;A(K)(L),L;I$12,L,L;D	L,L;A(K)(L),L;t	56(F),(N,W);A(K)(G),J;u	W,L;AH	a3;I	L<<4,N,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32319(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$80,L,W;A	W,80(F);D	H,W;A(N)(W),W;I$44,W,W;D	W,W;A(N)(W),N;t	56(F),(W,f);u	f,N;AH	a3;I	N<<4,W,N;t(N),(N,AA);C	Ty12(SB),W;u	W,N;l	a2
C	F,m+0(FP)
A	L,36a;C(AA),N;d$72,L,L;C	G,K;C	L,G;M(N)
C	m+0(FP),L
A	40(L),N;V	N,a1
Q(R)
a1:A	36a,F;A	F,80(L)
Q(R)
a2:C	N,F;C	W,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32499(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$5,J;Af	a0;M Hp2(SB);S	a1;a0:C	32(F),F;I$8,H,G;D	G,G;A	J,(F)(G);C	·_consts+2032(SB),G;I	J<<1,G,G;D	G,G;w(F)(G),G;I$4,H,K;D	K,K;AQ	G,(F)(K);C	·_consts+2040(SB),G;I	J<<1,G,J;D	J,J;w(F)(J),J;I$2,H,G;D	G,G;AQ	J,(F)(G);D	H,H;AQ	J,(F)(H)
Q(R)
a1:S	a1

TEXT ·Fn32565(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$1324,H,K;D	K,K;A(L)(K),K;I$36,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;I$1324,H,H;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn32568(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25857024,K;A	K,(J)(G);I$196,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$132,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$68,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$4,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3260(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
O	J,a0;C	c,F;S	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn34897(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;AY$1,F;l	a1;C	c,F;S	a5;a1:
A	l1+12(FP),H
S	a3;a2:A	64a,G;d$1,G,H;a3:P$1,H;y	a5;A	H,64a;A	F,68a;C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn34897(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;AY$1,F;l	a2;A	68a,F;S	a5;a4:C	c,F
A F,r0+24(FP)
Q(R)
a5:
A F,r0+24(FP)
Q(R)

TEXT ·Fn32702(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$8,H,K;D	K,K;j(G)(K),K;I$9,H,H;D	H,H;Y(G)(H),H;V	H,a0;C	K,H;S	a2;a0:P$2,K;AL	a1;C$1,H;S	a2;a1:REMW	K,J,H;I	K,H,H;AQ	H,H;REMW	K,H,H;I$1,H,H;a2:MVN	J,J;I	H,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn32703(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;j(G)(K),K;I$5,H,H;D	H,H;Y(G)(H),H;V	H,a0;C	K,H;S	a2;a0:P$2,K;AL	a1;C$1,H;S	a2;a1:REMW	K,J,H;I	K,H,H;AQ	H,H;REMW	K,H,H;I$1,H,H;a2:MVN	J,J;I	H,J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn32718(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),L;d$1,L,L;P$1,L;AU	a1;I$4,H,L;D	L,L;A(G)(L),L;V	L,a1;D	L,N;A(G)(N),N;I$4,N,N;D	N,N;A(G)(N),G;t	56(F),(N,W);u	W,G;AH	a3;I	G<<4,N,G;t(G),(G,AA);C	Ty1(SB),N;u	N,G;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,32a;C(AA),J;C	L,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),G
A	l0+8(FP),H
A	l1+12(FP),J
C	32a,K;S	a1;a0:
Q(R)
a1:I$4,H,F;D	F,F;A	J,(G)(F);C$2,F;A	F,(G)(K)
Q(R)
a2:C	G,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AG$0

TEXT ·Fn32771(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);D	H,L;A(N)(L),L;I$44,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+32(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3280(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;V	K,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
Q(R)
a0:
A	J,l1+12(FP)
I$16,H,J;D	J,J;A(G)(J),J;d$16,J,H;C F,8a;A H,16a;M ·gcasmFwdFn3098(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:C	32(J),H
A	l1+12(FP),J
D	J,G;A	F,(H)(G);I$4,F,F;D	F,F;A(H)(F),F;s$64,F,F;I$8,J,J;D	J,J;P$0,F;C$6,F;C$262,G;AB	NE,F,G,F;A	F,(H)(J)
Q(R)

TEXT ·Fn32805(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25862596,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn3282(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;C	·_consts+184(SB),K;A(G)(K),G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),J
A	l1+12(FP),G
D	G,G;A(J)(G),J;A	J,68a;d$16,J,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F;A	68a,H;d$4,H,J;D	J,J;d$8,H,H;D	H,H
A	l2+16(FP),G
P$0,G;AE	NE,G;j	G,(F)(J)
A	l0+8(FP),J
A	J,(F)(H)
Q(R)

TEXT ·Fn32851(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25863940,K;A	K,(J)(G);I$40,H,K;D	K,K;Y(J)(K),K;V	K,a0;C	G,48a;I$32,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
C	48a,G;a0:C$25862932,K;A	K,(J)(G);I$12,H,G;D	G,G;Y(J)(G),G;V	G,a1;I$4,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
A	l0+8(FP),H
a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn32913(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),N;I$28,H,W;D	W,W;A	L,(N)(W);I$24,H,L;D	L,L;A	c,(N)(L);I$20,H,L;D	L,L;A	K,(N)(L);I$12,H,K;D	K,K;C	c,(N)(K);I$8,H,K;D	K,K;A	G,(N)(K);I$4,H,G;D	G,G;A	J,(N)(G);D	H,J;C$25866260,G;A	G,(N)(J);C	H,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn32939(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;v	J,H,K;V	K,a3;P$0,H;AE	NE,K;P$0,J;AE	NE,L;AD	L,K,K;O	K,a2;P	H,J;y	a1;V	G,a0;C	32(F),K;S	a7;a0:C	c,F;S	a5;a1:C$1,F;S	a4;a2:C	c,F;S	a4;a3:C$1,F;a4:
A F,r0+24(FP)
Q(R)
a5:P$0,F;AE	EQ,F;S	a4;a6:d$1,G,G;I$1,H,H;I$1,J,J;a7:D	H,L;Y(K)(L),L;D	J,N;Y(K)(N),N;P	L,N;l	a8;P$1,G;l	a6;C	c,F;S	a5;a8:d	N,L,F;S	a5

TEXT ·Fn33036(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$360,H,J;D	J,J;A	c,(F)(J);I$16,H,J;D	J,J;A	c,(F)(J);I$364,H,H;D	H,H;A(F)(H),H;V	H,a0;I$132,H,J;D	J,J;A	c,(F)(J);I$8,H,H;D	H,H;w(F)(H),J;s$1,J,G;s$30,J,J;P$0,G;C$2,G;AB	NE,G,J,J;AQ	J,(F)(H);a0:
Q(R)

TEXT ·Fn33109(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a1;A	F,68a;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn33103(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),G;A	68a,H;I$12,H,K;D	K,K;A(G)(K),K;P$0,K;Aj	a2;D	H,K;A(G)(K),K;I$4,K,K;D	K,K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty1(SB),K;u	K,G;l	a3;C(AA),J;M(J)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn33132(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;P$0,J;Aj	a0;C	c,H;S	a4;a0:I$108,H,J;D	J,J;A(G)(J),K;I$116,H,L;D	L,L;A(G)(L),N;P	K,N;Ah	a1;C	c,H;S	a4;a1:I$1,K,N;A	N,(G)(J);AM$31,K,a2;C	c,H;S	a4;a2:A(G)(L),J;P	K,J;Ah	a3;C	c,H;S	a4;a3:I$124,H,H;D	H,H;A(G)(H),H;I	K<<2,H,H;D	H,H;A(G)(H),H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33143(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25874956,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn33171(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$12,H,K;D	K,K;A	c,(G)(K);I$4,H,K;D	K,K;C	c,(G)(K);D	H,K;C$25875200,L;A	L,(G)(K);I$16,H,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),H
A	l0+8(FP),F
I$52,F,J;D	J,J
A	l2+16(FP),G
A	G,(H)(J);V	G,a0;I$8,G,J;D	J,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);a0:
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn33204(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25879052,K;A	K,(J)(G);C	·_consts+2048(SB),G;I	G,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$7272,J
A	l0+8(FP),G
I	G,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;C$7212,J
A	l0+8(FP),G
I	G,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35905(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;C$7192,J
A	l0+8(FP),G
I	G,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35905(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33218(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;I$736,H,G;D	G,G;A(J)(G),K;V	K,a5;I$732,H,H;D	H,H;A(J)(H),H;d$1,K,L;I$8,H,N;D	N,N;A(J)(N),N;I$4,H,W;D	W,W;AQ(J)(W),W;r$5,W,$27,f;P$0,W;AB	LT,N,f,N;P	L,N;AU	a0;C$65535,W;S	a3;a0:I$16,H,f;D	f,f;A(J)(f),f;AM$1,W,a1;I$6,H,f;a1:I	L<<1,f,H;D	H,W;w(J)(W),W;s$63488,W,k;C$55296,Z;P	Z,k;l	a3;AS$10,W,a2;P	K,N;y	a3;I	K<<1,f,H;D	H,H;w(J)(H),H;s$64512,H,L;C$56320,N;P	N,L;l	a3;I	W<<10,H,H;C$56613888,L;d	L,H,H;S	a4;a2:P$0,L;Aj	a3;d$2,H,H;D	H,H;w(J)(H),H;s$64512,H,L;P	Z,L;l	a3;I	H<<10,W,H;C$56613888,L;d	L,H,W;a3:C	W,H;a4:P$65536,H;C$-1,L;C$-2,N;AB	LO,L,N,L;I	K,L,K;A	K,(J)(G);C	H,F
A F,r0+16(FP)
Q(R)
a5:C$-1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33245(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C	c,(J)(G);I$156,H,G;D	G,G;C	c,(J)(G);I$8,H,G;D	G,G;C	c,(J)(G);I$16,H,G;D	G,G;C	c,(J)(G);I$24,H,G;D	G,G;C	c,(J)(G);I$32,H,G;D	G,G;C	c,(J)(G);I$40,H,G;D	G,G;A	c,(J)(G);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3325(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	c,(K)(W);d$8,L,L;D	L,L;C$2410,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	J,G;C	H,J;C	N,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3326(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn33289(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),K
C	32(F),N;A	80(F),W;d$16,W,f;A	f,80(F);I$124,H,f;D	f,f;A(N)(f),f;V	f,a0
C	F,m+0(FP)
A	G,l2+24(FP)
A	W,100a;d$4,W,k;D	k,k;A	c,(N)(k);d$4,W,L;C	G,K;C	f,G;C F,8a;A H,16a;C J,24a;U(G,K),32a;A L,40a;M ·gcasmFwdFn33290(SB)
C	m+0(FP),N
A	40(N),W;O	W,a1;C	N,F
A	l2+24(FP),G
A	100a,W;a0:A	W,80(F);C	G,F
A F,r0+32(FP)
Q(R)
a1:C	c,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn33292(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
AF l1+16(FP),F0
A l2+24(FP),J
A l3+28(FP),G
C	32(F),L;A	80(F),N;d$16,N,W;A	W,80(F);d$4,N,W;D	W,W;A	c,(L)(W);I$124,H,W;D	W,W;A(L)(W),L;V	L,a0
C	F,m+0(FP)
A	J,l2+24(FP)
A	N,100a;d$4,N,K;C	J,G;C	L,J;C F,8a;A H,16a;AF F0,24a;U(J,G),32a;A K,40a;M ·gcasmFwdFn33293(SB)
C	m+0(FP),L
A	40(L),N;O	N,a1;C	L,F
A	l2+24(FP),J
A	100a,N;a0:A	N,80(F);C	J,F
A F,r0+32(FP)
Q(R)
a1:C	c,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn3332(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	c,(K)(W);d$8,L,L;D	L,L;C$2411,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	J,G;C	H,J;C	N,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3333(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn33335(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$72,H,J;D	J,J;C$-1,G;A	G,(F)(J);I$12,H,J;D	J,J;C$2,G;AQ	G,(F)(J);I$76,H,J;D	J,J;C	c,(F)(J);I$4,H,J;D	J,J;j	c,(F)(J);I$84,H,J;D	J,J;C	c,(F)(J);I$8,H,J;D	J,J;C$26254004,G;A	G,(F)(J);D	H,H;C$25880248,J;A	J,(F)(H)
Q(R)

TEXT ·Fn3334(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	c,(K)(W);d$8,L,L;D	L,L;C$2412,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	J,G;C	H,J;C	N,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3333(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn33350(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	G,L;A(K)(L),L;P$0,L;Ah	a0
C	F,m+0(FP)
A	J,l1+12(FP)
I$4,J,L;D	L,L;w(K)(L),N;s$1,N,W;s$30,N,N;I$96,H,f;P$0,W;C$2,W;AB	NE,W,N,N;AQ	N,(K)(L);C	J,H;C	f,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a1
A	l1+12(FP),J
a0:C	J,F
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn33351(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	G,L;A(K)(L),L;P$0,L;Ah	a0
C	F,m+0(FP)
A	J,l1+12(FP)
I$4,J,L;D	L,L;w(K)(L),N;s$1,N,W;s$30,N,N;I$160,H,f;P$0,W;C$2,W;AB	NE,W,N,N;AQ	N,(K)(L);C	J,H;C	f,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a1
A	l1+12(FP),J
a0:C	J,F
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn33361(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$24,H,K;D	K,K;A(G)(K),K;D	J,L;I	L>>24,K,K;D	K,K;Y(G)(K),K;P$0,K;AE	EQ,L;P$2,J;AE	HS,N;AR	N,L;y	a0;I$28,H,K;D	K,K;A(G)(K),K;P	K,J;AH	a1;I$32,H,H;D	H,H;A(G)(H),H;S	a3;a0:s$16777215,J,H;v	K<<24,H,F
A F,r0+16(FP)
Q(R)
a1:C	J,F
A F,r0+16(FP)
Q(R)
a2:I$4,H,H;a3:D	H,K;A(G)(K),K;v$65535,J,L;P	L,K;Ag	a2;I	K<<24,J,J;S	a1

TEXT ·Fn33465(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
P$38,H;y	a0;D	H,H;C$1,G;AO	H,G,H;C$17187585530,G;TST	H,G;AE	NE,G;P$3,J;AE	LT,J;C$503840772,K;TST	H,K;AE	NE,H;s	H,J,H;v	H,G,H;S	a1;a0:C	c,H;a1:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33475(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25883376,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn33495(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),N;A	80(F),W;A	W,100a;d$32,W,f;A	f,80(F);d$4,W,f;D	f,f;A	c,(N)(f);d$20,W,f;d$8,W,k;D	k,k;AQ	c,(N)(k);d$12,W,k;D	k,k;A	K,(N)(k);D	f,k;C$25842484,Z;A	Z,(N)(k);d$16,W,k;D	k,k;A	c,(N)(k);d$4,W,L;C	f,K;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn33496(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;V	W,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:A	100a,H;A	H,80(N)
A F,r0+24(FP)
Q(R)

TEXT ·Fn33498(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),N;A	N,96a;d$32,N,W;A	W,80(F);d$24,N,H;C	K,J;C	L,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn32104(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;A	F,100a
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	l4+24(FP),L
C	F,N;C	K,F;C	N,K;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn33496(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;O	W,a0;A	F,92a;C	N,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn32105(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:C	c,F
A F,r0+32(FP)
Q(R)
a1:A	96a,H;A	H,80(J);A	92a,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn33501(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;AS$31,J,a0;P	J,K;Aj	a0
C	F,m+0(FP)
C	32(F),L;I	J<<6,G,J;I$8,J,N;D	N,N;A(L)(N),N;I$4,J,W;D	W,W;AQ(L)(W),L;r$5,L,$27,W;P$0,L;AB	LT,N,W,K;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn35560(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn33524(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$320,H,K;D	K,K;C	K,64a;A(G)(K),H;V	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn33454(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a3;a0:C$564,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a1;C	32(J),H;S	a2;a1:A	F,60a;C	F,H;C	J,F
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn33453(SB)
C	m+0(FP),G
A	40(G),K;O	K,a3;C	32(G),H;A	60a,F;a2:C	64a,J;A	F,(H)(J)
Q(R)
a3:
Q(R)

TEXT ·Fn33537(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$4,H,L;D	L,L;A	c,(K)(L);D	H,L;A	J,(K)(L);I$8,J,L;D	L,L;A(K)(L),L;I$4,J,J;D	J,J;AQ(K)(J),J;I$12,H,N;D	N,N;j	G,(K)(N);r$5,J,$27,G;I$8,H,N;D	N,N;P$0,J;AB	LT,L,G,J;A	J,(K)(N);C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn33556(SB),$144-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;A	80(F),L;d$16,L,N;A	N,80(F);D	G,G;A(K)(G),G;P$0,G;Ah	a9
C	F,m+0(FP)
A	H,l0+8(FP)
A	L,92a;I$240,H,G;D	G,G;A(K)(G),N;P	N,J;Ar	a0;I$152,H,N;D	N,N;I$157,H,W;D	W,W;j(K)(W),W;I$156,H,f;D	f,f;j(K)(f),f;I$158,H,k;D	k,k;AQ(K)(k),k;A(K)(N),N;S	a7;a0:
A	J,l1+12(FP)
C	G,120a;C$1721424,G;d	G,J,G;d$4,L,J;Au	G,F1;AF$(4.0),F2;FMULD	F2,F1,F1;AF	·gcf64_4096e00000000000(SB),F2;FADDD	F2,F1,F0;C$1461,H;C F,8a;AF F0,16a;U(H,J),24a;M ·gcasmFwdFn32142(SB);AF 32a,F0;Am	F0,F0;y	a1;C	c,G;S	a4;a1:AF	·gcf64_c1e0000000000000(SB),F1;Am	F1,F0;AU	a2;C$-2147483648,G;S	a4;a2:AF	·gcf64_41e0000000000000(SB),F1;Am	F0,F1;AU	a3;C$2147483647,G;S	a4;a3:FCVTZSDW	F0,G;a4:A	G,80a;d$1,G,H
C	m+0(FP),F
C$4,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn32139(SB);A 24a,F
A	l1+12(FP),G
d	F,G,K;C$-365,L;A	80a,N;AI	L,K,N,K;C$1721059,L;d	L,K,L;AR$3,N;y	a5;C$25842960,F;S	a6;a5:C$25842928,F;a6:A	K,100a;A	F,72a
C	m+0(FP),J
C	32(J),J;C	J,128a;s$3,N,J;C$1721058,G;d	G,K,G;A	G,84a;P$0,J;C$2,J;C$1,G;AB	NE,J,G,J;C$59,G;C$60,N;AB	NE,G,N,G;P	L,G;AB	LE,J,c,J;I	J,K,J;AO$2,J,J;I	J<<1,J,J;C$20652702,G;d	G,J,F;C$367,H;V H,gcasmdivs448;AY$1,H;y gcasmdivs448;An H,F,F;B gcasmdivd448;gcasmdivs448:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd448:A	72a,J;I	F<<1,J,J;D	J,J;C	128a,K;AQ(K)(J),J;A	100a,G;d	J,G,J;C$1721058,G;d	G,J,W
A	l0+8(FP),H
A	l1+12(FP),J
C	120a,G;A	92a,L;A	80a,N;C	F,f;A	84a,k
C	m+0(FP),F
a7:I$244,H,Z;D	Z,Z;A(K)(Z),Z;P	Z,N;l	a8;A(K)(G),G;P	G,J;Ar	a8;A	N,88a;A	k,96a;A	W,68a;A	f,76a;A	N,G;d$1,G,H;C	H,104a;C$400,J;STP(F,H),8a;C J,24a;M ·gcasmFwdFn32140(SB);C 32a,F;C	F,112a
C	m+0(FP),F
C	104a,H;C$100,J;STP(F,H),8a;C J,24a;M ·gcasmFwdFn32140(SB);C 32a,F;C	112a,G;d	F,G,G;A	96a,K;I	K,G,G
C	m+0(FP),K
C	32(K),L;I$2,G,k;C	K,F
A	l0+8(FP),H
A	88a,N;A	68a,W;A	76a,f;C	L,K;A	92a,L;a8:I$102,H,J;D	J,J;C$1,G;j	G,(K)(J);I$12,H,J;D	J,J;A	f,(K)(J);I$123,H,J;D	J,J;j	G,(K)(J);I$96,H,J;D	J,J;A	f,(K)(J);I$24,H,J;D	J,J;A	W,(K)(J);I$105,H,J;D	J,J;C$257,W;AQ	W,(K)(J);I$28,H,J;D	J,J;A	k,(K)(J);I$119,H,J;D	J,J;j	G,(K)(J);I$80,H,J;D	J,J;A	N,(K)(J);I$100,H,J;D	J,J;AQ	W,(K)(J);I$4,H,J;D	J,J;C$1,G;d	N,G,G;I$8,H,f;D	f,f;P$0,N;AE	GT,k;A	k,(K)(J);AB	GT,N,G,J;A	J,(K)(f);S	aa;a9:C$257,W;aa:A	L,80(F);I$100,H,F;D	F,F;AQ	W,(K)(F);I$80,H,F;D	F,F;A(K)(F),F;I$4,H,J;D	J,J;d$1911,F,G;C$1912,L;d	F,L,L;I$8,H,H;D	H,H;P$1911,F;AE	GT,F;A	F,(K)(J);AB	GT,G,L,F;A	F,(K)(H)
Q(R)

TEXT ·Fn33586(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;I$36,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(J),H;I$32,H,H;A	H,80(J);P$0,F;C$3600000,H;AB	NE,H,c,F
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33662(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$4,H,G;D	G,G;A(K)(G),G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$20,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33663(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$4,H,K;D	K,K;A(L)(K),K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$24,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33664(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
AF l2+16(FP),F0
A l3+24(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$4,H,K;D	K,K;A(L)(K),K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$28,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty19(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+32(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33665(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$4,H,L;D	L,L;A(N)(L),L;D	L,L;A(N)(L),H;D	H,L;A(N)(L),L;I$32,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33666(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$4,H,L;D	L,L;A(N)(L),L;D	L,L;A(N)(L),H;D	H,L;A(N)(L),L;I$36,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33667(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$4,H,L;D	L,L;A(N)(L),L;D	L,L;A(N)(L),H;D	H,L;A(N)(L),L;I$40,L,L;D	L,L;A(N)(L),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33668(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$4,H,K;D	K,K;A(L)(K),K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$44,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33669(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$4,H,G;D	G,G;A(K)(G),G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$52,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1
Q(R)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn33754(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P	H,J;y	a8;C	32(F),K;D	H,L;A(K)(L),L;d$4,L,L;D	L,L;A(K)(L),L;I$4,L,L;D	L,L;A(K)(L),L;D	J,N;A(K)(N),N;d$4,N,N;D	N,N;A(K)(N),N;I$4,N,N;D	N,N;A(K)(N),N;P	L,N;l	a7;I$8,H,L;D	L,L;w(K)(L),L;C	L,N;AM$0,N,a0;I$8,J,G;D	G,G;w(K)(G),G;AS$0,G,a4;C	c,H;S	a6;a0:I$8,J,N;D	N,N;w(K)(N),N;AM$0,N,a1;C	c,H;S	a6;a1:I$12,H,W;D	W,W;A(K)(W),W;I$12,J,f;D	f,f;A(K)(f),f;AQ	L,L;r$5,L,$27,k;AQ	N,N;r$5,N,$27,Z;P$0,L;AB	LT,W,k,G;P$0,N;AB	LT,f,Z,L;P	G,L;y	a2;C	c,H;S	a6;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$20,J,L;D	L,L;A(K)(L),K;s$2,N,L;I$4,H,H;I$10,J,N;P$0,L;AB	NE,N,K,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn35533(SB);A 32a,F;O	F,a3;C	c,H;S	a6;a3:
C	m+0(FP),H
C	32(H),K
A	l0+8(FP),H
A	l1+12(FP),J
a4:I$68,H,G;D	G,G;A(K)(G),G;I$68,J,L;D	L,L;A(K)(L),L;P	G,L;y	a5;C	c,H;S	a6;a5:I$72,H,H;D	H,H;A(K)(H),H;I$72,J,J;D	J,J;A(K)(J),J;P	H,J;AE	EQ,H;a6:C	H,F
A F,r0+16(FP)
Q(R)
a7:C	c,F
A F,r0+16(FP)
Q(R)
a8:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33783(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
AF l1+16(FP),F0
A l2+24(FP),J
A l3+28(FP),G
C	32(F),K;D	H,L;C$25887940,N;A	N,(K)(L);I$8,H,L;D	L,L;AF	F0,(K)(L);D	J,L;A(K)(L),L;I$12,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a5;I	K<<4,L,K;t(K),(K,AA);C	Ty7(SB),L;u	L,K;l	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l3+28(FP)
C(AA),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),G
A	l0+8(FP),K
I$16,K,L;D	L,L;A	F,(G)(L)
A	l3+28(FP),H
D	H,L;A(G)(L),L;I$12,L,L;D	L,L;A(G)(L),G;t	56(J),(L,N);u	N,G;AH	a3;I	G<<4,L,G;t(G),(F,AA);C	Ty7(SB),G;u	G,F;l	a2;C(AA),G;C	J,F;M(G)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:C	c,F
A F,r0+32(FP)
Q(R)
a1:C	32(J),H
A	l0+8(FP),J
I$20,J,G;D	G,G;A	F,(H)(G);C	J,F
A F,r0+32(FP)
Q(R)
a2:C	G,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AG$0

TEXT ·Fn33799(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),L;d$16,L,N;A	N,80(F);d$4,L,N;D	N,N;A	c,(K)(N);V	H,a1;D	H,N;A(K)(N),N;I$96,N,N;D	N,N;A(K)(N),K;t	56(F),(N,W);u	W,K;AH	a4;I	K<<4,N,K;t(K),(K,AA);C	Ty4(SB),N;u	N,K;l	a3
C	F,m+0(FP)
A	L,36a;C(AA),K;d$4,L,G;C$5,J;M(K)
C	m+0(FP),K
A	40(K),L;O	L,a0;A	36a,L;C	F,H;C	K,F;S	a2;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C$-1,H;a2:A	L,80(F);C	H,F
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AG$0

TEXT ·Fn33812(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$48,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	32(J),G;I$8,F,K;D	K,K;j	c,(G)(K);D	F,K;C$25888124,L;A	L,(G)(K)
A	l0+8(FP),K
I$4,K,L;D	L,L;A(G)(L),L;I$4,F,N;D	N,N;A	L,(G)(N);I$12,F,H;I$12,K,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn33823(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$360,H,K;D	K,K;A	c,(L)(K);I$16,H,K;D	K,K;A	c,(L)(K);I$364,H,K;D	K,K;A(L)(K),K;V	K,a1;I$132,K,N;D	N,N;A	c,(L)(N);I$8,K,K;D	K,K;w(L)(K),N;s$1,N,W;s$30,N,N;P$0,W;C$2,W;AB	NE,W,N,N;AQ	N,(L)(K);a1:I$376,H,K;D	K,K;A(L)(K),H;I$28,H,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a3
C	F,m+0(FP)
C(AA),K;C	c,G;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a2
Q(R)
a2:A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn33843(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	J,a4;C	32(F),G;D	J,K;A(G)(K),L;P$0,L;Aj	a0;C	c,F;S	a5;a0:V	H,a2;D	H,L;A(G)(L),L;I$16,L,L;D	L,L;A(G)(L),G;t	56(F),(L,N);u	N,G;AH	a7;I	G<<4,L,G;t(G),(G,AA);C	Ty7(SB),L;u	L,G;l	a6
C	F,m+0(FP)
C	K,32a;C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;O	F,a5;C	32(J),G;C	32a,K;C$7,F;S	a3;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C$1,F;a3:A	F,(G)(K);a4:C	c,F;a5:
A F,r0+16(FP)
Q(R)
a6:C	G,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AG$0

TEXT ·Fn33899(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),K;d$16,K,L;A	L,80(F);d$4,K,L;D	L,L;A	c,(G)(L);d$4,K,L;D	L,L;A(G)(L),N;P$0,N;Ah	a8;O	H,a0;C$1,H;S	a7;a0:I$4,H,N;D	N,N;A(G)(N),N;C$944111087,W;P	W,N;y	a1;C$3,H;S	a7;a1:I$12,H,N;D	N,N;A(G)(N),N;V	N,a9;D	N,N;A(G)(N),N;O	N,a2;C$3,H;S	a7;a2:D	N,f;A(G)(f),f;P	W,f;y	a3;C$3,H;S	a7;a3:I$4,N,W;D	W,W;Y(G)(W),W;P$2,W;y	a4;C$3,H;S	a7;a4:I$5,N,W;D	W,W;Y(G)(W),W;V	W,a5;C$3,H;S	a7;a5:I$6,N,W;D	W,W;Y(G)(W),W;V	W,a6;C$3,H;S	a7;a6:I$7,N,N;D	N,N;Y(G)(N),N;V	N,a9;C$3,H;a7:A	H,(G)(L);a8:C	c,H;a9:V	H,ab;D	H,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;t	56(F),(L,N);u	N,G;AH	ad;I	G<<4,L,G;t(G),(G,AA);C	Ty1(SB),L;u	L,G;l	ac
C	F,m+0(FP)
A	K,36a;C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,aa;C	J,F;A	36a,K;S	ab;aa:
Q(R)
ab:A	K,80(F)
Q(R)
ac:C	G,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);ad:M	Tbnd(SB);AG$0

TEXT ·Fn33915(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25889192,K;A	K,(J)(G);I$4,H,G;D	G,G;C$657779934,K;A	K,(J)(G);I$12,H,G;I$36,H,K;D	K,K;C	c,(J)(K);I$32,H,K;D	K,K;j	c,(J)(K);I$24,H,K;D	K,K;C$4294967321,L;C	L,(J)(K);I$44,H,K;D	K,K;C	c,(J)(K);I$52,H,K;D	K,K;C	c,(J)(K);I$60,H,K;D	K,K;C$4785074604081152,L;C	L,(J)(K);I$20,H,K;D	K,K;I$64,H,L;A	L,(J)(K);I$16,H,K;D	K,K;C$26253776,L;A	L,(J)(K);D	G,K;C$26253720,L;A	L,(J)(K);I$8,H,K;D	K,K;A	c,(J)(K);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn35438(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(J),H
A	l0+8(FP),F
I$164,F,J;D	J,J;C$-1,G;A	G,(H)(J)
A F,r0+16(FP)
Q(R)

TEXT ·Fn33923(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$380,H,G;D	G,G;A(J)(G),K;I$384,H,H;D	H,H;A(J)(H),H;P	K,H;y	a1;D	K,H;w(J)(H),H;s$64512,H,L;C$56320,N;P	N,L;l	a0;I$2,K,K;A	K,(J)(G);a0:C	H,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33952(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$388,H,G;D	G,G;A(J)(G),G;I$380,H,K;P$3,G;l	a1;D	K,G;A(J)(G),G;V	G,a0;I$396,H,K;S	a1;a0:I$392,H,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
Q(R)
a1:D	K,H;A(J)(H),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33957(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$388,H,G;D	G,G;A(J)(G),G;V	G,a0;C	c,H;S	a2;a0:I$384,H,G;D	G,G;A(J)(G),K;AM$31,K,a1;I$380,H,H;D	H,H;A(J)(H),L;d$1,L,L;A	L,(J)(G);A	L,(J)(H);a1:P$0,K;AE	LT,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn33995(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$1110,H,K;D	K,K;w(G)(K),K;d	K,J,J;AM$31,J,a0;C	c,H;S	a2;a0:I$1112,H,K;D	K,K;A(G)(K),K;P	J,K;Ah	a1;C	c,H;S	a2;a1:I$1104,H,H;D	H,H;A(G)(H),H;I	J<<2,H,H;D	H,H;A(G)(H),H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34015(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25890616,K;A	K,(J)(G);d$4,H,G;D	G,G;C$25890584,K;A	K,(J)(G);d$8,H,G;A	G,68a;D	G,G;C$25890520,K;A	K,(J)(G);I$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34017(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;C$25890616,K;A	K,(J)(G);D	H,G;C$25890584,K;A	K,(J)(G);d$4,H,G;A	G,68a;D	G,G;C$25890520,K;A	K,(J)(G);I$8,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn34018(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25890616,K;A	K,(J)(G);d$4,H,G;D	G,G;C$25890584,K;A	K,(J)(G);d$8,H,G;A	G,68a;D	G,G;C$25890520,K;A	K,(J)(G);I$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn34047(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$8,H,G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$24,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1
Q(R)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34060(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$12,H,G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$24,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1
Q(R)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34062(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),K;I$1110,K,K;D	K,K;w(G)(K),K;d	K,J,J;AM$31,J,a0;C	c,H;S	a2;a0:I$8,H,H;D	H,H;A(G)(H),H;I$4,H,K;D	K,K;A(G)(K),K;P	J,K;Ah	a1;C	c,H;S	a2;a1:I$12,H,H;D	H,H;A(G)(H),H;I	J<<2,H,H;D	H,H;A(G)(H),H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34075(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn34166(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:C	32(K),H;I$80,F,J;D	J,J
A	l3+20(FP),G
j	G,(H)(J);I$76,F,J;D	J,J
A	l2+16(FP),G
A	G,(H)(J);D	F,J;C$25891384,K;A	K,(H)(J);I$1044,G,J;D	J,J;A(H)(J),J;I$72,F,G;D	G,G;A	J,(H)(G)
A F,r0+24(FP)
Q(R)

TEXT ·Fn34077(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25891384,K;A	K,(J)(G);I$80,H,G;D	G,G;Y(J)(G),G;V	G,a0;I$76,H,G;D	G,G;A(J)(G),J;V	J,a0
A	H,l0+8(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn33994(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
a0:C F,8a;A H,16a;M ·gcasmFwdFn34167(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn341(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$16,H,K;D	K,K;C	K,80a;A(G)(K),K;I$20,H,L;D	L,L;C	L,72a;A(G)(L),G;d	G,K,G;I$1,G,J;C$1,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),K;C	80a,L;A(K)(L),L;C	72a,N;A(K)(N),J;d	J,L,K;V	K,a0;A	F,68a;C	F,H;C	G,F;C	K,G;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	68a,F;a0:
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34120(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$228,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;V	F,a2;A	F,68a;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn34168(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;C	32(G),K;D	F,L;C$25892536,N;A	N,(K)(L);I$76,F,H
A	l0+8(FP),K
I$76,K,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn35408(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn34213(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,H;C$25894868,G;A	G,(J)(H);C F,8a;M ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0
A	l0+8(FP),G
I$4,G,G;C	F,J;C	H,F;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;C F,8a;M ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0
A	l0+8(FP),G
I$40,G,G;C	F,J;C	H,F;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;C F,8a;M ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0
A	l0+8(FP),G
I$76,G,G;C	F,J;C	H,F;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34299(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25895828,K;A	K,(J)(G);I$8,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
a0:I$4,H,G;D	G,G;A(J)(G),J;V	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
A	l0+8(FP),H
a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34300(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25895828,K;A	K,(J)(G);I$8,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
a0:I$4,H,G;D	G,G;A(J)(G),J;V	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a2:
Q(R)

TEXT ·Fn34305(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$116,H,G;D	G,G;A(K)(G),G;D	G,L;A(K)(L),L;I$52,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty7(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),J;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1
A	l0+8(FP),H
C	F,G;C	J,F;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn34304(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn34310(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$116,H,G;D	G,G;A(K)(G),G;D	G,L;A(K)(L),L;I$72,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty6(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),K;C	G,H;M(K)
C	m+0(FP),G
A	40(G),K;O	K,a1
A	l0+8(FP),H
C	F,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn34304(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn34311(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$116,H,G;D	G,G;A(K)(G),G;D	G,L;A(K)(L),L;I$60,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty6(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),K;C	G,H;M(K)
C	m+0(FP),G
A	40(G),K;O	K,a1
A	l0+8(FP),H
C	F,J;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn34304(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;V	K,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn34321(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$116,H,K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$24,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34322(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$116,H,G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$28,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1
Q(R)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34323(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$116,H,K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$32,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty14(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1
Q(R)
a1:A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34324(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$116,H,G;D	G,G;A(K)(G),H;D	H,G;A(K)(G),G;I$36,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1
Q(R)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34326(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),G;A	96(F),L;d	L,G,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,G,G;A	G,80(F);D	K,G;C$-126,K;A	K,(L)(G);D	H,G;A(L)(G),G;I$16,G,G;D	G,G;A(L)(G),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(J),H;I$32,H,H;A	H,80(J)
A F,r0+24(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34327(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$116,H,K;D	K,K;A(L)(K),K;D	K,N;A(L)(N),N;I$88,N,N;D	N,N;A(L)(N),L;t	56(F),(N,W);u	W,L;AH	a3;I	L<<4,N,L;t(L),(L,AA);C	Ty4(SB),N;u	N,L;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),L;C	K,H;M(L)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A	l0+8(FP),F
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3434(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;I$72,H,G;D	G,G;I$120,H,K;D	K,K;A(F)(K),K;C(F)(G),G;P$2,K;l	a0;CBNZ	G,a0;I$128,H,H;D	H,H;C(F)(H),G;a0:I$8,J,H;D	H,H;C$4,K;A	K,(F)(H);D	J,H;C	G,(F)(H)
Q(R)

TEXT ·Fn34342(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$28,H,G;D	G,G;C	c,(J)(G);I$4,H,G;D	G,G;C	c,(J)(G);I$12,H,G;D	G,G;C	c,(J)(G);I$18,H,G;D	G,G;C	c,(J)(G);D	H,G;C$25896328,K;A	K,(J)(G);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34366(SB),$80-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+2056(SB),G;A(J)(G),G;V	G,a0
C	F,m+0(FP)
A	G,68a;I$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn32234(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),J;a0:C	·_consts+2064(SB),H;A	c,(J)(H);C	·_consts+2056(SB),H;A	c,(J)(H);C$1,F
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn34464(SB),$64-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+2072(SB),G;A(J)(G),H;V	H,a2
C	F,m+0(FP)
D	H,G;A(J)(G),J;V	J,a0;A	H,52a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	52a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H;C	·_consts+2072(SB),J;A	c,(H)(J);S	a2;a1:C	c,F
A F,r0+8(FP)
Q(R)
a2:C$1,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn34493(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),G;V	G,a2;D	G,L;A(K)(L),L;I$4,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty1(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),J;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	J,F
A	l0+8(FP),H
S	a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn34514(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),f;D	G,k;A(f)(k),k;P$0,k;Aj	a0;C	c,H;S	a1;a0:
C	F,m+0(FP)
D	J,k;A(f)(k),k;I$4,J,Z;D	Z,Z;A(f)(Z),Z;I	Z,k,K;A	K,100a;I$4,H,Z;D	Z,Z;A(f)(Z),H;C	c,J;C	c,L;C	c,N;C	G,W;C	k,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn34564(SB);A 48a,F
C	m+0(FP),f
A	40(f),f;O	f,a2;A	100a,H;P	H,F;AE	EQ,H;a1:C	H,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn34524(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),k;D	G,Z;A(k)(Z),Z;P$0,Z;Aj	a0;C	c,F;S	a1;a0:
C	F,m+0(FP)
I$4,H,Z;D	Z,Z;A(k)(Z),Z;I$8,H,T;D	T,T;j(k)(T),T;D	J,X;A(k)(X),K;I$4,J,X;D	X,X;A(k)(X),k;I	k,K,L;C	Z,H;C	c,J;C	c,N;C	c,W;C	G,f;C	T,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn34572(SB);A 48a,F
C	m+0(FP),k
A	40(k),k;O	k,a2;a1:
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn34551(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25935516,K;A	K,(J)(G);I$52,H,G;D	G,G;A(J)(G),G;V	G,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,68a;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn35353(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	68a,G;I$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	68a,J;I$8,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35874(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
A	l0+8(FP),H
a0:C	H,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3457(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C	c,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$28,G,K;D	K,K;A(J)(K),K;V	K,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
Q(R)
a0:I$16,G,G;D	G,G;A(J)(G),J;d$40,J,H;C F,8a;A H,16a;M ·gcasmFwdFn3098(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:C	32(J),H
A	l1+12(FP),J
D	J,G;A	F,(H)(G);I$4,F,F;D	F,F;A(H)(F),F;s$64,F,F;I$8,J,J;D	J,J;P$0,F;C$6,F;C$262,G;AB	NE,F,G,F;A	F,(H)(J)
Q(R)

TEXT ·Fn34591(SB),$128-16
E
C m+0(FP),F
A	80(F),K;d$32,K,L;C	32(F),N;A	L,80(F);d$16,K,L;P$16,K;y	a0
C	F,m+0(FP)
A	K,96a;A	L,100a;d$24,K,L;D	L,L;C	L,112a;C	c,(N)(L);d$24,K,G;C	c,H;C$1000,J;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),K
C	32(K),N;C	112a,L;C(N)(L),L;A	100a,W;D	W,f;A	96a,k;d$8,k,Z;D	Z,Z;Ac$1,L,T;C$-8543223759426509416,X;UMULH	X,T,T;Ac$28,T,T;C$1000000000,X;MSUB	T,L,X,L;D	L,L;C$2199023256,X;Aq	X,L,L;Ac$41,L,L;C	T,(N)(f);C	L,(N)(Z);C	K,F;C	k,K;C	W,L;a0:A	L,80(F);D	L,J;C(N)(J),J;C	J,104a;d$8,K,J;D	J,J;C(N)(J),J;A	K,80(F);C	J,F;C$1000,H;CBZ H,gcasmdivs264;CMN$1,H;y gcasmdivs264;SDIV H,F,F;B gcasmdivd264;gcasmdivs264:STP(F,H),8a;M ·gcasmH191(SB);C 24a,F;gcasmdivd264:C$1000,J;C	104a,G;MADD	J,F,G,J;SCVTFD	J,F0
AF F0,r0+8(FP)
Q(R)

TEXT ·Fn34653(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$4,H,K;D	K,K;A(L)(K),H;D	H,K;A(L)(K),K;I$12,K,K;D	K,K;A(L)(K),K;t	56(F),(L,N);u	N,K;AH	a3;I	K<<4,L,K;t(K),(K,AA);C	Ty4(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+24(FP)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3466(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),K;d$4,K,K;D	K,K;A(G)(K),K;I$4,K,K;D	K,K;A(G)(K),K;D	J,L;A(G)(L),L;d$4,L,L;D	L,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),L;P	K,L;y	a0;C	c,H;S	a1;a0:
C	F,m+0(FP)
I$112,H,K;D	K,K;A(G)(K),H;I$112,J,K;D	K,K;A(G)(K),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn35798(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a2;P$0,F;AE	NE,H;a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34692(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;I$16,H,K;D	K,K;A(J)(K),F;I$232,G,K;D	K,K;A	F,(J)(K);I$288,G,K;D	K,K;j	c,(J)(K);I$20,H,K;D	K,K;A(J)(K),K;I	K<<1,H,H;I$536,H,H;D	H,H;w(J)(H),H;I$236,G,G;D	G,G;A	H,(J)(G)
A F,r0+16(FP)
Q(R)

TEXT ·Fn34776(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;I$204,H,N;D	N,N;w(L)(N),N;C	N,W;AS$0,W,a0
C	F,m+0(FP)
A	J,l1+12(FP)
I$208,H,W;D	W,W;A(L)(W),L;I$200,H,W;AQ	N,N;r$5,N,$27,f;P$0,N;AB	LT,L,f,K;C	J,H;C	W,J;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn35560(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a1
A	l1+12(FP),J
a0:C	J,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34795(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),W;A	96(F),f;d	f,W,f;P$65536,f;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),f;d$32,W,W;A	W,80(F);D	H,W;A(f)(W),W;I$84,W,W;D	W,W;A(f)(W),W;t	56(F),(f,k);u	k,W;AH	a3;I	W<<4,f,W;t(W),(W,AA);C	Ty9(SB),f;u	f,W;l	a2
C	F,m+0(FP)
C(AA),W;C	c,L;C	K,N;C$-1,K;M(W)
C	m+0(FP),W
A	40(W),f;V	f,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(W),H;I$32,H,H;A	H,80(W)
A F,r0+24(FP)
Q(R)
a2:C	W,F;C	f,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34796(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A	80(F),W;A	96(F),f;d	f,W,f;P$65536,f;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),f;d$32,W,W;A	W,80(F);D	H,W;A(f)(W),W;I$84,W,W;D	W,W;A(f)(W),W;t	56(F),(f,k);u	k,W;AH	a3;I	W<<4,f,W;t(W),(W,AA);C	Ty9(SB),f;u	f,W;l	a2
C	F,m+0(FP)
C(AA),W;C	L,N;C	c,L;M(W)
C	m+0(FP),W
A	40(W),f;V	f,a1;C	c,F
A F,r0+32(FP)
Q(R)
a1:A	80(W),H;I$32,H,H;A	H,80(W)
A F,r0+32(FP)
Q(R)
a2:C	W,F;C	f,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34855(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);I$12,H,K;D	K,K;D	J,N;A(L)(N),N;I$68,N,N;D	N,N;A(L)(N),N;t	56(F),(W,f);A(L)(K),K;u	f,N;AH	a3;I	N<<4,W,L;t(L),(L,AA);C	Ty4(SB),N;u	N,L;l	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),L;C	J,H;C	K,J;C$1,G;M(L)
C	m+0(FP),K
A	40(K),L;V	L,a1
Q(R)
a1:C	32(K),H
A	l0+8(FP),J
I$8,J,J;D	J,J;A	F,(H)(J);A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34917(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),L;A	96(F),N;d	N,L,N;P$65536,N;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),N;d$32,L,L;A	L,80(F);I$4,H,L;D	L,L;D	H,W;A(N)(W),W;t	56(F),(f,k);A(N)(L),H;u	k,W;AH	a3;I	W<<4,f,L;t(L),(L,AA);C	Ty5(SB),N;u	N,L;l	a2
C	F,m+0(FP)
C(AA),L;I$1,G,G;M(L)
C	m+0(FP),L
A	40(L),N;V	N,a1;C	c,F
A F,r0+24(FP)
Q(R)
a1:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+24(FP)
Q(R)
a2:C	L,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn34941(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A	c,(J)(G);D	H,G;I$72,H,K;D	K,K;C	c,(J)(K);I$12,H,K;D	K,K;C$2,L;AQ	L,(J)(K);I$8,H,K;D	K,K;C$26254004,L;A	L,(J)(K);C$26224112,K;A	K,(J)(G);I$80,H,G;D	G,G;C	c,(J)(G);I$88,H,G;D	G,G;C	c,(J)(G);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34942(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$26224112,K;A	K,(J)(G);I$72,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),H
a0:I$84,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),J
I$8,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn34847(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34981(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;I$12,H,K;D	K,K;A(J)(K),K;P	G,K;Aj	a0;C$65535,H;S	a2;a0:I$16,H,K;D	K,K;A(J)(K),K;P	G,K;Ah	a1;C$65535,H;S	a2;a1:I$20,H,H;D	H,H;A(J)(H),H;I	G<<1,H,H;D	H,H;w(J)(H),H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn34983(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),K;I$16,H,L;D	L,L;A(J)(L),L;P	K,L;Aj	a0;I$1,K,L;A	L,(J)(G);I$20,H,H;D	H,H;A(J)(H),H;I	K<<1,H,H;D	H,H;w(J)(H),H;S	a1;a0:C$65535,H;a1:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35040(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A	80(F),K;A	96(F),L;d	L,K,L;P$65536,L;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),L;d$32,K,K;A	K,80(F);D	J,K;I$8,J,N;D	N,N;A(L)(N),N;t	56(F),(W,f);A(L)(K),H;u	f,N;AH	a3;I	N<<4,W,K;t(K),(K,AA);C	Ty14(SB),L;u	L,K;l	a2
C	F,m+0(FP)
C(AA),K;C	c,J;C$1114111,G;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a1
Q(R)
a1:A	80(K),F;I$32,F,F;A	F,80(K)
Q(R)
a2:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn35062(SB),$80-12
E
C m+0(FP),F
C	32(F),K;C	·_consts+2080(SB),L;A(K)(L),H;V	H,a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn35230(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),K;C	·_consts+2080(SB),L;A	c,(K)(L);a0:C	·_consts+2088(SB),L;A	c,(K)(L);C$28251080,H;C	c,J;C$72,G;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);C$1,F
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn35087(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$28,H,J;D	J,J;A(F)(J),J;AR$14,J;l	a0;I$48,H,G;D	G,G;AP$3,J,$1,K;AD$8,K,K;A	K,(F)(G);AM$0,J,a1;I$52,H,H;D	H,H;C$1,J;A	J,(F)(H)
Q(R)
a0:D	G,H;C$1,J;A	J,(F)(H);a1:
Q(R)

TEXT ·Fn35100(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,H,K;D	K,K;A(G)(K),L;I$48,L,N;D	N,N;A(G)(N),N;P$8,N;l	a6;I$8,H,N;D	N,N;A(G)(N),W;I$12,H,H;D	H,H;A(G)(H),H;P	W,H;Ag	a5;I$2,W,f;P	f,H;Af	a4;I$1,W,K;D	K,K;Y(G)(K),k;D	W,Z;Y(G)(Z),T;C	T,X;s$248,T,T;v	X<<8,k,k;P$216,T;l	a3;AS$2,X,a2;I$4,W,T;P	T,H;AH	a1;d	W,H,K;I$36,L,f;D	f,f;j	K,(G)(f);I$37,L,L;s$7,K,K;O	K,a0;C	W,F;S	aq;a0:C	W,F;S	ap;a1:D	f,H;Y(G)(H),H;s$252,H,X;P$220,X;l	a2;I$3,W,J;D	J,J;Y(G)(J),J;v	H<<8,J,H;I	k<<10,H,H;C$56613888,J;d	J,H,H;S	an;a2:I$36,L,H;D	H,H;C$2,W;j	W,(G)(H);Y(G)(Z),H;I$37,L,W;D	W,W;j	H,(G)(W);Y(G)(K),H;I$38,L,K;D	K,K;j	H,(G)(K);D	J,H;C$12,J;A	J,(G)(H);C$65535,k;a3:C	f,T;C	k,H;S	an;a4:D	W,H;Y(G)(H),H;I$37,L,L;D	L,L;j	H,(G)(L);I$1,W,H;A	H,(G)(N);D	J,H;C$11,J;A	J,(G)(H);A(G)(K),H;I$36,H,H;D	H,H;C$1,J;j	J,(G)(H);C$65535,F;S	am;a5:D	J,H;C$8,J;A	J,(G)(H);C$65535,F;S	am;a6:P$9,N;l	ad;I$8,H,N;D	N,N;A(G)(N),W;I$12,H,H;D	H,H;A(G)(H),H;P	W,H;Ag	ac;I$2,W,f;P	f,H;Af	ab;D	W,K;Y(G)(K),k;I$1,W,Z;D	Z,Z;Y(G)(Z),T;C	T,X;s$248,T,T;v	X<<8,k,k;P$216,T;l	aa;AS$2,X,a9;I$4,W,T;P	T,H;AH	a8;d	W,H,K;I$36,L,f;D	f,f;j	K,(G)(f);I$37,L,L;s$7,K,K;O	K,a7;C	W,F;S	ai;a7:C	W,F;S	ah;a8:I$3,W,H;D	H,H;Y(G)(H),H;s$252,H,W;P$220,W;l	a9;D	f,J;Y(G)(J),J;v	H<<8,J,H;I	k<<10,H,H;C$56613888,J;d	J,H,H;S	af;a9:I$36,L,H;D	H,H;C$2,W;j	W,(G)(H);Y(G)(K),H;I$37,L,K;D	K,K;j	H,(G)(K);Y(G)(Z),H;I$38,L,K;D	K,K;j	H,(G)(K);D	J,H;C$12,J;A	J,(G)(H);C$65535,k;aa:C	f,T;C	k,H;S	af;ab:D	W,H;Y(G)(H),H;I$37,L,L;D	L,L;j	H,(G)(L);I$1,W,H;A	H,(G)(N);D	J,H;C$11,J;A	J,(G)(H);A(G)(K),H;I$36,H,H;D	H,H;C$1,J;j	J,(G)(H);C$65535,F;S	ae;ac:D	J,H;C$8,J;A	J,(G)(H);C$65535,F;S	ae;ad:C$-9,F;ae:
A F,r0+16(FP)
Q(R)
af:A	T,(G)(N);C	H,F;S	ae;ag:d$1,K,K;ah:D	W,f;Y(G)(f),f;D	L,k;j	f,(G)(k);I$1,L,L;I$1,W,W;P$1,K;l	ag;ai:d	H,F,K;AY$8,K;Ag	al;aj:D	J,J;C$11,K;A	K,(G)(J);C	H,T;C$65535,H;S	af;ak:I$8,L,L;C	K,W;al:D	W,K;Y(G)(K),K;D	L,f;j	K,(G)(f);I$1,W,K;D	K,K;Y(G)(K),K;I$1,L,f;D	f,f;j	K,(G)(f);I$2,W,K;D	K,K;Y(G)(K),K;I$2,L,f;D	f,f;j	K,(G)(f);I$3,W,K;D	K,K;Y(G)(K),K;I$3,L,f;D	f,f;j	K,(G)(f);I$4,W,K;D	K,K;Y(G)(K),K;I$4,L,f;D	f,f;j	K,(G)(f);I$5,W,K;D	K,K;Y(G)(K),K;I$5,L,f;D	f,f;j	K,(G)(f);I$6,W,K;D	K,K;Y(G)(K),K;I$6,L,f;D	f,f;j	K,(G)(f);I$7,W,K;D	K,K;Y(G)(K),K;I$7,L,f;D	f,f;j	K,(G)(f);I$8,W,K;P	K,H;l	ak;S	aj;am:
A F,r0+16(FP)
Q(R)
an:A	T,(G)(N);C	H,F;S	am;ao:d$1,K,K;ap:D	W,f;Y(G)(f),f;D	L,k;j	f,(G)(k);I$1,L,L;I$1,W,W;P$1,K;l	ao;aq:d	H,F,K;AY$8,K;Ag	at;ar:D	J,J;C$11,K;A	K,(G)(J);C	H,T;C$65535,H;S	an;as:I$8,L,L;C	K,W;at:D	W,K;Y(G)(K),K;D	L,f;j	K,(G)(f);I$1,W,K;D	K,K;Y(G)(K),K;I$1,L,f;D	f,f;j	K,(G)(f);I$2,W,K;D	K,K;Y(G)(K),K;I$2,L,f;D	f,f;j	K,(G)(f);I$3,W,K;D	K,K;Y(G)(K),K;I$3,L,f;D	f,f;j	K,(G)(f);I$4,W,K;D	K,K;Y(G)(K),K;I$4,L,f;D	f,f;j	K,(G)(f);I$5,W,K;D	K,K;Y(G)(K),K;I$5,L,f;D	f,f;j	K,(G)(f);I$6,W,K;D	K,K;Y(G)(K),K;I$6,L,f;D	f,f;j	K,(G)(f);I$7,W,K;D	K,K;Y(G)(K),K;I$7,L,f;D	f,f;j	K,(G)(f);I$8,W,K;P	K,H;l	as;S	ar

TEXT ·Fn35115(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;I$28,H,J;D	J,J;A(F)(J),J;s$15,J,K;P$1,K;AU	a0;I$36,H,G;D	G,G;j	c,(F)(G);I$44,H,G;D	G,G;C$16777216,K;A	K,(F)(G);I$52,H,H;D	H,H;AP$28,J,$4,J;v$16777216,J,J;A	J,(F)(H)
Q(R)
a0:D	G,H;C$1,J;A	J,(F)(H)
Q(R)

TEXT ·Fn35116(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;P$1,J;Ah	a0;I$36,H,J;D	J,J;j	c,(F)(J);I$44,H,J;D	J,J;C$16777216,G;A	G,(F)(J);y	a1;a0:I$52,H,H;D	H,H;A(F)(H),J;s$-268435456,J,J;v$16777216,J,J;A	J,(F)(H);a1:
Q(R)

TEXT ·Fn35232(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C$-1,H;S	a4;a0:C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;O	G,a1;C$-1,H;S	a4;a1:I$24,H,H;D	H,H;A(J)(H),H;AM$31,H,a2;C$-1,H;S	a4;a2:D	G,K;w(J)(K),K;I$8,G,G;D	G,G;Y(J)(G),J;C	K,G;V	J,a3;s$65280,K,J;r$8,J,$24,J;v	G<<8,J,G;a3:s$65535,G,J;d	J,H,H;a4:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35325(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;D	G,G;A(J)(G),G;D	G,K;Y(J)(K),J;V	J,a0
C	F,m+0(FP)
C	c,H;S	a2;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	G,F;C	L,G;C	J,H;a2:A	G,68a;A	H,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	64a,J;I$1,J,J
C	m+0(FP),G
C	32(G),K;A	68a,L;I	L,F,L;I$1,L,L;D	L,N;Y(K)(N),K;O	K,a1;C	J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35363(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$4,J,K;D	K,K;Y(G)(K),K;V	K,a1;D	J,K;A(G)(K),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37805(SB);A 24a,F;V	F,a0;C	F,H;C$9058659,J
C	m+0(FP),F
C F,8a;U(H,J),16a;M ·gcasmFwdFn35361(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;M Hp2(SB);S	a4;a0:
Q(R)
a1:C$63,H;C$9067473,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn35361(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;M Hp2(SB);S	a3;a2:
Q(R)
a3:S	a3;a4:S	a4

TEXT ·Fn35385(SB),$80-12
E
C m+0(FP),F
C	32(F),J;A	80(F),G;A	G,68a;d$16,G,K;A	K,80(F);d$4,G,K;D	K,K;A	c,(J)(K);d$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35386(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a0;C	c,F
A F,r0+8(FP)
Q(R)
a0:C	32(J),H;C	·_consts+2096(SB),G;A(H)(G),H;A	68a,G;A	G,80(J);P$0,F;AB	NE,H,c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn35389(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);D	H,G;A(K)(G),H;D	J,G;D	H,L;A(K)(L),L;I$28,L,L;D	L,L;A(K)(L),L;t	56(F),(N,W);A(K)(G),J;u	W,L;AH	a3;I	L<<4,N,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn3549(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;d$16,H,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
d$8,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn35641(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),H
a0:d$4,H,G;D	G,G;A(J)(G),J;V	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35641(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn3551(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$104,H,G;D	G,G;Y(J)(G),K;V	K,a0;C	G,48a;I$96,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;C	48a,G;A	c,(J)(G)
A	l0+8(FP),H
a0:I$112,H,G;D	G,G;A(J)(G),J;V	J,a1;C	G,48a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;C	48a,G;A	c,(J)(G)
A	l0+8(FP),H
a1:I$48,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a2:
Q(R)

TEXT ·Fn3556(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$120,H,G;D	G,G;C	c,(J)(G);I$104,H,G;D	G,G;Y(J)(G),K;V	K,a0
A	H,l0+8(FP)
C	G,48a;I$96,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;C	48a,G;A	c,(J)(G)
A	l0+8(FP),H
a0:I$112,H,G;D	G,G;A(J)(G),H;V	H,a1;C	G,48a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),F;C	48a,H;A	c,(F)(H);a1:
Q(R)
a2:
Q(R)

TEXT ·Fn35565(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$16,H,G;D	G,G;I$4,H,K;D	K,K;AQ(J)(K),K;A(J)(G),G;AM$1,K,a0;I$6,H,G;a0:I$8,H,L;D	L,L;A(J)(L),L;r$5,K,$27,N;P$0,K;AB	LT,L,N,K;O	G,a1;C	c,F;S	a3;a1:C	J,48a;A	K,40a;A	G,44a;d$32,K,F;C$32,H;V H,gcasmdivs116;AY$1,H;y gcasmdivs116;An H,F,F;B gcasmdivd116;gcasmdivs116:U(F,H),8a;M Hp186(SB);A 16a,F;gcasmdivd116:A	40a,J;P$0,J;Aj	a2;A	44a,G;C	48a,H;C	G,K;C	c,L;S	a4;a2:C	c,F;a3:P$1,F;C$1,H;AB	LS,H,F,F
A F,r0+16(FP)
Q(R)
a4:D	G,N;w(H)(N),N;C$37,W;AI	L,N,W,L;I	F<<1,G,G;I$2,G,G;I	J<<1,K,N;P	G,N;AU	a4;C	L,F;S	a3

TEXT ·Fn35566(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);d$2,N,W;D	W,W;AQ	J,(L)(W);I$4,H,W;D	W,W;A(L)(W),H;d$2,N,J;C	c,G;C$1,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn35502(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(L),H;I$4,F,J;D	J,J;Y(H)(J),H;A	68a,J;A	J,80(L);C$17,J;AR	J,H;AE	EQ,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35629(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;C$65535,H;P	H,J;Aj	a0;C	c,H;S	a7;a0:C	32(F),G;C$55295,K;P	K,J;AU	a1;r$4,J,$28,H;s$268435454,H,H;C	·_consts+2104(SB),K;I	K,H,H;D	H,H;w(G)(H),H;s$31,J,J;I	H<<2,J,H;S	a5;a1:P	H,J;AU	a4;C$56320,H;P	H,J;AH	a2;C$640,F;S	a3;a2:C	c,F;a3:r$4,J,$28,H;s$268435454,H,H;I	H,F,H;C	·_consts+2104(SB),K;I	K,H,H;D	H,H;w(G)(H),H;s$31,J,J;I	H<<2,J,H;S	a5;a4:C$6052,H;a5:C	·_consts+2104(SB),J;I	H<<1,J,H;D	H,H;w(G)(H),H;C	·_consts+2120(SB),J;I	H<<2,J,H;D	H,H;A(G)(H),H;r$5,H,$5,J;P$9,J;Ag	a6;C	c,H;S	a7;a6:r$3,H,$29,H;s$124,H,H;C	·_consts+2128(SB),J;I	H,J,H;D	H,H;A(G)(H),H;a7:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn35699(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),K;P$0,K;Ah	a1;I$12,H,H;D	H,H;A(G)(H),H;s$-268435456,H,K;C$1879048192,L;P	L,K;y	a0;C$17,K;A	K,(G)(J);a0:AW$0,H,$28,H;S	a2;a1:C	c,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35700(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),K;P$0,K;Ah	a1;I$12,H,H;D	H,H;A(G)(H),H;s$-268435456,H,K;C$1879048192,L;P	L,K;y	a0;C$17,K;A	K,(G)(J);a0:s$268435455,H,H;S	a2;a1:C	c,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35712(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);d$4,N,W;D	W,W;A	J,(L)(W);I$16,H,W;D	W,W;A(L)(W),J;d$8,N,G;d$4,N,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn35710(SB);A 32a,F;A	68a,L
C	m+0(FP),N
A	L,80(N)
A F,r0+16(FP)
Q(R)

TEXT ·Fn35724(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$44,H,G;D	G,G;A(K)(G),G;V	G,a2;D	G,L;A(K)(L),L;I$4,L,L;D	L,L;A(K)(L),K;t	56(F),(L,N);u	N,K;AH	a4;I	K<<4,L,K;t(K),(K,AA);C	Ty1(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),J;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	J,F
A	l0+8(FP),H
S	a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(F),J;I$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn35751(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$26274720,K;A	K,(J)(G);I$100,H,G;D	G,G;A(J)(G),J;V	J,a0;I$68,H,G;P	G,J;y	a0;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
a0:I$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:
A	l0+8(FP),F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35770(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;S	a1;a0:I$2,H,H;I$2,J,J;a1:D	J,K;w(G)(K),K;D	H,L;w(G)(L),L;V	L,a2;P	K,L;y	a0;a2:d	K,L,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn35808(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$88,H,G;D	G,G;A(J)(G),K;AM$31,K,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,64a;I$92,H,G;D	G,G;A(J)(G),G;A	G,60a;I$60,H,K;D	K,K;A(J)(K),J;I	J,G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	60a,G;I	G,F,K;C	64a,G;A	K,(J)(G)
A	l0+8(FP),G
I$8,G,G;D	G,G;A(J)(G),L;s$-3,L,L;A	L,(J)(G);a0:A	K,F
C F,r0+16(FP)
Q(R)

TEXT ·Fn35816(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),K;I$44,H,L;D	L,L;A(K)(L),L;u	L,J;AB	LT,J,L,N;AM$63,J,a0;C	c,F;S	a1;a0:C	N,F;a1:I$40,H,H;D	H,H;A	F,(K)(H);u$0,J;AB	GE,N,c,H;V	G,a2;u	L,H;AE	LT,H;S	a3;a2:u$0,H;AE	GT,H;a3:C	H,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn35861(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);D	J,T;C(f)(T),T;d$8,k,k;D	k,k;C	T,(f)(k);D	Z,k;C	T,(f)(k);C	Z,J;C	K,N;C	L,W;C$1,K;C	G,L;C	K,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn35862(SB)
C	m+0(FP),f
A	40(f),k;V	k,a0
Q(R)
a0:A	100a,F;A	F,80(f)
Q(R)

TEXT ·Fn35863(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);D	J,T;C(f)(T),T;d$8,k,k;D	k,k;C	T,(f)(k);D	Z,k;C	T,(f)(k);C	Z,J;C	K,N;C	L,W;C	c,K;C	G,L;C$1,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn35862(SB)
C	m+0(FP),f
A	40(f),k;V	k,a0
Q(R)
a0:A	100a,F;A	F,80(f)
Q(R)

TEXT ·Fn35864(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);D	J,T;C(f)(T),T;d$8,k,k;D	k,k;C	T,(f)(k);D	Z,k;C	T,(f)(k);C	Z,J;C	K,N;C	L,W;C$1,K;C	G,L;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn35862(SB)
C	m+0(FP),f
A	40(f),k;V	k,a0
Q(R)
a0:A	100a,F;A	F,80(f)
Q(R)

TEXT ·Fn35865(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);D	J,T;C(f)(T),T;d$8,k,k;D	k,k;C	T,(f)(k);D	Z,k;C	T,(f)(k);C	Z,J;C	K,N;C	L,W;C	c,K;C	G,L;C	c,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn35862(SB)
C	m+0(FP),f
A	40(f),k;V	k,a0
Q(R)
a0:A	100a,F;A	F,80(f)
Q(R)

TEXT ·Fn35914(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),k;A	k,100a;d$16,k,Z;A	Z,80(F);d$4,k,k;C	c,K;C	c,L;C	c,N;C	c,W;C	G,f;C	k,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn35915(SB);A 48a,F
C	m+0(FP),k
A	40(k),Z;V	Z,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:C	32(k),H;A	100a,J;d$4,J,G;D	G,G;A(H)(G),H;A	J,80(k);P$0,H;AB	NE,H,F,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn35919(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;D	H,K;A(G)(K),K;V	K,a0;C	K,H;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C	32(F),G
A	l0+8(FP),H
a0:I$8,H,K;D	K,K;A(G)(K),G;V	G,a1;C	G,H;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l0+8(FP),H
a1:C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn36102(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;A	K,64a;d$16,K,K;A	K,68a;A	K,80(F);C$3,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn14043(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;C	32(K),L;A	68a,G;D	G,N;s$-5,F,W
A	l1+12(FP),f
P$0,f;C$4,J;AB	NE,J,c,f;v	f,W,W;A	W,(L)(N);C	K,F
A	l0+8(FP),H
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn14043(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	64a,H;A	H,80(K)
A F,r0+16(FP)
Q(R)

TEXT ·Fn36132(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$0,J;Ah	a0;C	c,H;S	a3;a0:C	32(F),G;I$388,H,H;D	H,H;A(G)(H),H;O	H,a1;C	c,H;S	a3;a1:I$12,H,K;D	K,K;A(G)(K),K;P	K,J;Aj	a2;C	c,H;S	a3;a2:I$20,H,H;D	H,H;A(G)(H),H;C$92,G;AI	J,H,G,H;d$92,H,H;a3:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36289(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
P$128,H;Af	a2;P$2048,H;Af	a1;P$65536,H;AH	a0;C$3,F
A F,r0+16(FP)
Q(R)
a0:P$2097152,H;C$4,H;C$-400,J;AB	LO,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$2,F
A F,r0+16(FP)
Q(R)
a2:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36294(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P	H,J;Ag	a0;C	32(F),G;S	a2;a0:C	J,F
A F,r0+16(FP)
Q(R)
a1:d$1,J,J;a2:P	J,H;AH	a0;D	J,K;j(G)(K),K;AY$64,K;Ar	a1;S	a0

TEXT ·Fn36316(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;I$3,H,G;P	G,J;Ag	a0;C	32(F),J;D	G,G;Y(J)(G),G;P$10,G;l	a0;I$2,H,G;D	G,G;Y(J)(G),G;O	G,a0;I$1,H,G;D	G,G;Y(J)(G),G;O	G,a0;D	H,H;Y(J)(H),H;V	H,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36323(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;I$3,H,G;P	G,J;Ag	a0;C	32(F),J;D	H,K;Y(J)(K),K;P$10,K;l	a0;I$1,H,K;D	K,K;Y(J)(K),K;O	K,a0;I$2,H,H;D	H,H;Y(J)(H),H;O	H,a0;D	G,H;Y(J)(H),H;V	H,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C$1,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36336(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;P$15,H;Af	a1;C	32(F),K;D	J,J;C$128,L;A	L,(K)(J);d$15,H,H;P$1,H;Ag	a0;C$-6,F
A F,r0+24(FP)
Q(R)
a0:C	·_consts+2136(SB),J;I	H<<2,J,H;D	H,H;A(K)(H),H;D	G,J;A	H,(K)(J);C	c,F
A F,r0+24(FP)
Q(R)
a1:C$-2,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn36347(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;P$15,H;Af	a1;C	32(F),K;D	J,J;C$128,L;A	L,(K)(J);d$15,H,H;P$1,H;Ag	a0;C$-6,F
A F,r0+24(FP)
Q(R)
a0:C	·_consts+2144(SB),J;I	H<<2,J,H;D	H,H;A(K)(H),H;D	G,J;A	H,(K)(J);C	c,F
A F,r0+24(FP)
Q(R)
a1:C$-2,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn36605(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a7;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$108,J,G;D	G,G;A(K)(G),G;V	G,a3;I$112,J,L;D	L,L;A(K)(L),H;O	J,a1;C$9844351,K;S	a2;a1:I$128,J,L;D	L,L;A(K)(L),K;P$0,K;C$9844351,L;AB	NE,K,L,K;a2:t	56(F),(L,N);u	N,G;AH	a6;I	G<<4,L,G;t(G),(G,AA);C	Ty3(SB),L;u	L,G;l	a5
C	F,m+0(FP)
C(AA),G;C	K,J;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a4
Q(R)
a3:C	F,G;a4:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a5:C	G,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AG$0;S	a7

TEXT ·Fn36611(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;I$820,H,N;D	N,N;A(L)(N),L;A	L,84a;O	J,a1;I$4,L,G;A	G,80a;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn36699(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;O	F,a0
A	l0+8(FP),J
A	80a,F;A	84a,L;S	a3;a0:
A	l0+8(FP),J
C$-1,F;S	a4;a1:
A	J,l1+12(FP)
C	N,88a;I$5,L,G;A	G,76a;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn36699(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a2
A	l0+8(FP),J
C$-1,F;S	a4;a2:
A	l0+8(FP),J
I$812,J,N;D	N,N;A(K)(N),N;C	88a,W;A(K)(W),W;I	N,W,N;D	N,N
A	l1+12(FP),W
j	W,(K)(N);A	84a,N;I$1,N,L;A	76a,F;a3:I$828,J,N;D	N,N;A	F,(K)(N);I$824,J,N;D	N,N;A	L,(K)(N);C	c,F;a4:V	F,a5;C$-1,H;S	ad;a5:I$828,J,L;D	L,L;C	L,88a;A(K)(L),K
A	l3+20(FP),L
I	L,K,H;C	G,F;C F,8a;U(H,J),16a;M ·gcasmFwdFn36699(SB);A 24a,F;V	F,a6
C	m+0(FP),F
C$-1,H;S	a8;a6:
C	m+0(FP),F
C	32(F),K
A	l3+20(FP),H
V	H,a7;C	K,96a
A	l0+8(FP),L
I$812,L,L;D	L,L;A(K)(L),L;C	88a,N;A(K)(N),K;I	L,K,K
A	l2+16(FP),J
C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l3+20(FP),H
C	96a,K;a7:C	88a,J;A(K)(J),G;I	H,G,G;A	G,(K)(J);C	c,H;a8:V	H,a9;C$-1,H;S	ad;a9:
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn36709(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,ab;V	F,aa;C$-1,H;S	ad;aa:C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·Fn36714(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,ac;ab:C	c,F
A F,r0+24(FP)
Q(R)
ac:P$0,F;CSETM	NE,H;ad:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn36619(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a1;V	J,a0
C	F,m+0(FP)
A	J,l1+12(FP)
C	32(F),G;I$740,H,K;S	a4;a0:C	c,F;S	a2;a1:C	c,F;a2:
A F,r0+16(FP)
Q(R)
a3:C	G,F
A	l1+12(FP),J
C	K,G;A	68a,K;a4:D	K,K;A(G)(K),K;V	K,a5;A	K,68a;I$4,K,K;D	K,K;A(G)(K),H;C F,8a;U(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;O	F,a3;A	68a,H;I$8,H,H;D	H,H;A(K)(H),F;S	a2;a5:C	c,F;S	a2

TEXT ·Fn36633(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$840,H,G;D	G,G;C	G,48a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn36628(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),J
A	l0+8(FP),G
I$844,G,K;D	K,K;C	K,40a;j	c,(J)(K);C	48a,K;A	c,(J)(K);I$848,G,G;D	G,G;C	G,48a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn36628(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F;C	40a,H;C$1,J;j	J,(F)(H);C	48a,H;A	c,(F)(H)
Q(R)

TEXT ·Fn36646(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a5
C	F,m+0(FP)
C	32(F),J;I$275,H,G;D	G,G;Y(J)(G),J;P$1,J;l	a1
A	H,l0+8(FP)
C F,8a;A H,16a;M ·Fn36714(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;AM$31,F,a0;C	c,H;S	a4;a0:C	J,F
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn36711(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:MVN	F,H;r$31,H,$1,H;a4:C	H,F
A F,r0+16(FP)
Q(R)
a5:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36665(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a0;C	32(F),G;I$132,H,H;S	a2;a0:C	c,F;a1:
A F,r0+16(FP)
Q(R)
a2:D	H,H;A(G)(H),H;V	H,a3;I$4,H,K;D	K,K;j(G)(K),K;P	K,J;l	a2;I$5,H,F;S	a1;a3:C	c,F;S	a1

TEXT ·Fn36714(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$820,H,K;D	K,K;A(G)(K),L;P$0,L;Aj	a2
C	F,m+0(FP)
I$220,H,N;D	N,N;A(G)(N),G;V	G,a0
A	H,l0+8(FP)
C	K,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37926(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G;C	64a,K;A(G)(K),L
A	l0+8(FP),H
a0:C	L,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn36710(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;O	G,a1
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36748(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;V	H,a3;I$8,H,K;D	K,K;A(G)(K),L;V	L,a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,80a;I$4,H,N;D	N,N;C	N,72a;A(G)(N),W;AD$2147483647,W,f;P$1,f;Ag	a0;I$2,W,W;P	W,L;Af	a8;C$1,F;S	a4;a0:D	H,L;A(G)(L),W;C$26626304,f;P	f,W;y	a1;C	L,64a;C	W,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),G
A	l0+8(FP),H
A	l1+12(FP),J
C	80a,K;C	64a,L;C	72a,N;a1:A	c,(G)(N);C$26626304,F;A	F,(G)(L);S	a6;a2:C	c,F;S	a4;a3:C	c,F;a4:V	F,a5;I$4,H,F;D	F,F;A(G)(F),K;D	H,H;A(G)(H),L;I	L,K,K;D	K,K;j	J,(G)(K);A(G)(F),J;I$1,J,K;A	K,(G)(F);A(G)(H),F;I	J,F,F;I$1,F,F;D	F,F;j	c,(G)(F);a5:
Q(R)
a6:C	c,F;C	c,L;a7:A	F,(G)(K);C	L,F;S	a4;a8:I	L,L,L;P	W,L;Af	a8;D	H,K;C	K,64a;A(G)(K),H;C$2147483647,G;P	G,L;C$2147483647,G;AB	HS,G,L,J;A	J,60a;C F,8a;U(H,J),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a9;C	64a,N;A	F,(K)(N)
A	l0+8(FP),H
A	l1+12(FP),J
C	K,G;A	60a,F;C$1,L;C	80a,K;S	a7;a9:C	64a,J;A(K)(J),H;C$26626304,L;P	L,H;y	aa;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),K;C	64a,J;aa:C	72a,F;A	c,(K)(F);C$26626304,F;A	F,(K)(J)
A	l0+8(FP),H
A	l1+12(FP),J
C	K,G;C	80a,K;S	a6

TEXT ·Fn36757(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),G;I$40,H,H;D	H,H;A(G)(H),H;P$2,J;l	a0;I$871,H,H;D	H,H;Y(G)(H),F
A F,r0+24(FP)
Q(R)
a0:P$11,J;AE	EQ,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn36798(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,H;Y(J)(H),H;C	H,J;I$127,J,G;s$255,G,G;P$13,G;Af	a1;I$112,J,J;s$255,J,J;P$12,J;AH	a0;C$3,F
A F,r0+16(FP)
Q(R)
a0:s$254,H,H;P$156,H;C$4,H;C$1,J;AB	EQ,H,J,F
A F,r0+16(FP)
Q(R)
a1:C$2,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn36843(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;P$41,H;AU	a1;AO$5,H,K;d	H<<2,K,K;C	·_consts+2152(SB),L;I	L,K,K;D	K,K;A(G)(K),G;t	56(F),(K,L);u	L,G;AH	a3;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),H;u	H,G;l	a2
C	F,m+0(FP)
C(AA),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),J;V	J,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:
A F,r0+16(FP)
Q(R)
a1:D	J,H;Y(G)(H),H;P$127,H;C$-1,J;C$1,G;AB	EQ,J,G,G;P$32,H;AB	LO,J,G,J;P$0,H;AB	NE,J,c,F
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AG$0

TEXT ·Fn37067(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;d$16,L,N;A	N,80(F);d$4,L,N;D	N,N;A	H,(K)(N);d$8,L,N;D	N,N;A	J,(K)(N);C	·_consts+2160(SB),N;A(K)(N),K;t	56(F),(N,W);u	W,K;AH	a2;I	K<<4,N,K;t(K),(K,AA);C	Ty4(SB),N;u	N,K;l	a1
C	F,m+0(FP)
A	L,36a;C(AA),K;C	J,G;C	c,J;M(K)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	36a,F;A	F,80(K)
Q(R)
a1:C	K,F;C	N,H;C	Ty2(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AG$0

TEXT ·Fn37077(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
D	H,J;C$2863311531,G;Aq	G,J,J;Ac$33,J,J;I	J<<1,J,G;MVN	G,G;AO$2,J,J;I	H,G,H;V	H,a0;P$1,H;l	a1;v$1,J,J;a0:I$2,J,J;a1:C	J,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37103(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;A	80(F),L;d$16,L,N;A	N,80(F);C	·_consts+2168(SB),N;A(K)(N),N;V	N,a0
C	F,m+0(FP)
A	L,68a;d$4,L,L;D	L,L;A	G,(K)(L);C	·_consts+2168(SB),L;A(K)(L),H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;C	K,F;A	68a,L;a0:A	L,80(F)
Q(R)
a1:
Q(R)

TEXT ·Fn37168(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2;C	32(F),K;I$52,H,L;D	L,L;A(K)(L),K;V	K,a2
C	F,m+0(FP)
C	L,64a;C$23494,J;C	H,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn15180(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),G;C	64a,K;A(G)(K),H;C$23495,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn15165(SB)
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:
Q(R)
a1:C	32(G),F;C	64a,H;A	c,(F)(H);a2:
Q(R)

TEXT ·Fn37176(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0;C	32(F),K;C	·_consts+2176(SB),L;A(K)(L),K;V	K,a0
C	F,m+0(FP)
C	H,J;C$8785027,G;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn15187(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn37264(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	J,a0;C$12,J;C F,8a;U(H,J),16a;M ·Fn16139(SB)
C	m+0(FP),G
A	40(G),K;O	K,a1
A	l0+8(FP),F
V	F,a2;C	32(G),H;I$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
Q(R)
a0:C	32(F),H;C	·_consts+2184(SB),J;C(H)(J),G;C$6364136223846793005,K;Aq	K,G,G;I$1,G,G;C	G,(H)(J);Ac$33,G,H;Au	H,F1;AF	·gcf64_41dfffffffc00000(SB),F2;As	F2,F1,F0;C F,8a;AF F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;O	J,a1;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;U(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;V	G,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn37371(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),F;I$16,H,G;D	G,G;C(F)(G),K;I	J,K,J;u	J,K;Ag	a0;C	c,J;S	a2;a0:I$8,H,K;D	K,K;C(F)(K),K;u	J,K;Af	a1;C	J,(F)(G);a1:AE	HS,J;a2:D	H,H;j	J,(F)(H)
Q(R)

TEXT ·Fn37415(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),K
A l4+32(FP),L
C	32(F),N;I$48,H,W;D	W,W;C(N)(W),W;u	W,J;Af	a0;C$18,J;S	a3;a0:I$64,H,W;D	W,W;A(N)(W),W;AS$3,G,a1;I	J<<4,W,f;I$4,f,f;D	f,f;A(N)(f),f;O	f,a4;a1:I	J<<4,W,W;D	W,f;A(N)(f),f;O	f,a2;C$18,J;S	a3;a2:AS$3,G,a4;I$12,W,W;D	W,W;Y(N)(W),W;AM$0,W,a4;C$23,J;a3:
C	F,m+0(FP)
I$8,H,H;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37398(SB)
C	m+0(FP),K
C	32(K),N
A	l3+28(FP),K
A	l4+32(FP),L
C	c,f;a4:V	f,a7;V	K,a5;I$9,f,H;D	H,H;Y(N)(H),H;D	K,J;j	H,(N)(J);a5:V	L,a6;I$68,f,H;D	H,H;A(N)(H),H;D	L,J;A	H,(N)(J);a6:C	c,F
A F,r0+40(FP)
Q(R)
a7:C$-1,F
A F,r0+40(FP)
Q(R)

TEXT ·Fn3743(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a3
C	F,m+0(FP)
C	32(F),G;D	H,K;A(G)(K),L;V	L,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
C	K,64a;I$4,H,J;D	J,J;C	c,(G)(J);C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),G;C	64a,K;A	F,(G)(K);C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
a0:V	J,a1;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a2;C	F,H;a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:C	c,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37438(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
V	J,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;O	F,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:A	F,68a;C	F,H
A	l0+8(FP),J
A	l1+12(FP),G
C	m+0(FP),F
C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	68a,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37461(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;Y(J)(G),J;I$20,H,G;P$1,J;l	a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn14995(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H;S	a3;a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn15010(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:C	32(J),H;a3:V	F,a4
A	l0+8(FP),J
D	J,J;A(H)(J),J;V	J,a4;I$4,J,G;D	G,G;A	F,(H)(G);D	J,J;C$13,G;A	G,(H)(J);a4:P$0,F;AE	EQ,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37462(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
C	32(F),K;C$4294967295,L;u	L,G;AU	a0;I$24,H,L;D	L,L;A(K)(L),N;O	N,a0;I$20,H,H;D	H,H;A	J,(K)(H);A	G,(K)(L);C$1,F
A F,r0+24(FP)
Q(R)
a0:D	H,H;A(K)(H),H;V	H,a1;I$4,H,J;D	J,J;A	c,(K)(J);D	H,H;C$18,J;A	J,(K)(H);a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn3748(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;V	H,a2;V	J,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$4,H,K;D	K,K;A	J,(G)(K);I$8,H,K;D	K,K;A	c,(G)(K);AO$2,J,H;C F,8a;A H,16a;M ·gcasmFwdFn4327(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:C	32(J),H
A	l0+8(FP),J
D	J,J;A	F,(H)(J);P$0,F;C$2,H;AB	EQ,H,c,F
A F,r0+16(FP)
Q(R)
a1:C$7,F
A F,r0+16(FP)
Q(R)
a2:C$3,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37515(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;P$0,J;AB	NE,H,c,G;V	G,a1;C	32(F),G;I$4,H,K;D	K,K;w(G)(K),K;I$4,J,L;D	L,L;w(G)(L),L;P	K,L;l	a0;D	H,H;D	J,J;A(G)(H),H;A(G)(J),J;O	K,a5;C	c,F;S	a3;a0:C	c,F;S	a2;a1:P	H,J;AE	EQ,F
A F,r0+16(FP)
Q(R)
a2:
A F,r0+16(FP)
Q(R)
a3:P$0,F;AE	EQ,F;S	a2;a4:d$1,K,K;I$1,H,H;I$1,J,J;a5:D	H,L;Y(G)(L),L;D	J,N;Y(G)(N),N;P	L,N;l	a6;P$1,K;l	a4;C	c,F;S	a3;a6:d	N,L,F;S	a3

TEXT ·Fn37537(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
C	32(F),K;C$4294967295,L;u	L,G;AU	a0;I$20,H,L;D	L,L;A(K)(L),N;O	N,a0;I$16,H,H;D	H,H;A	J,(K)(H);A	G,(K)(L);C$1,F
A F,r0+24(FP)
Q(R)
a0:D	H,H;A(K)(H),H;V	H,a1;I$4,H,J;D	J,J;A	c,(K)(J);D	H,H;C$18,J;A	J,(K)(H);a1:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn37659(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;I$8,H,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn37545(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),G
I$328,G,H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn37545(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),G
A	l0+8(FP),K
I$376,K,K;D	K,K;A(G)(K),H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn37588(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),G
I$248,G,H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn37595(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn37675(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C l3+24(FP),K
C	32(F),L;I$80,H,N;D	N,N;C(L)(N),W;D	J,J;C	W,(L)(J);I$72,H,H;D	H,H;C(L)(H),J;D	G,G;C	J,(L)(G);CBNZ	K,a0;C	c,F;S	a2;a0:C(L)(N),J;u	J,K;AH	a1;C$6,F;S	a2;a1:C	K,(L)(H);C	c,F;a2:
A F,r0+32(FP)
Q(R)

TEXT ·Fn37694(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C l3+24(FP),K
C	32(F),L;I$320,H,N;D	N,N;C(L)(N),W;D	J,J;C	W,(L)(J);I$312,H,H;D	H,H;C(L)(H),J;D	G,G;C	J,(L)(G);CBNZ	K,a0;C	c,F;S	a2;a0:C(L)(N),J;u	J,K;AH	a1;C$6,F;S	a2;a1:C	K,(L)(H);C	c,F;a2:
A F,r0+32(FP)
Q(R)

TEXT ·Fn37785(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;AR$3,H;l	a0;C	H,K;S	a1;a0:D	H,K;Y(G)(K),K;V	K,a3;P$61,K;y	a2;I$1,H,K;AR$3,K;y	a1;D	K,L;Y(G)(L),L;V	L,as;P$61,L;y	as;I$2,H,K;AR$3,K;y	a1;D	K,L;Y(G)(L),L;V	L,as;P$61,L;y	as;I$3,H,K;AR$3,K;y	a1;D	K,L;Y(G)(L),L;V	L,as;P$61,L;y	as;I$4,H,K;a1:D	K,L;A(G)(L),L;C$16843008,N;d	L,N,W;v	L,W,W;C$-2139062144,f;s	f,W,W;C$2139062144,k;AY	k,W;l	au;S	at;a2:C	H,J;S	a4;a3:C	H,J;a4:
C	F,m+0(FP)
A	J,116a;P	H,J;y	a7;D	H,K;Y(G)(K),G;d	J,H,K;V	G,a7;A	K,92a;C F,8a;M ·gcasmFwdFn37763(SB)
C	m+0(FP),F
C	32(F),H;C	·_consts+2192(SB),J;A(H)(J),J;A	J,76a;O	J,a5;C	c,f;S	ak;a5:D	J,K;A(H)(K),K;O	K,a6;C	c,f;S	ak;a6:C	c,H;S	aj;a7:C	J,H;C$61,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;A	116a,L;P	L,F;y	a8;D	F,H;Y(K)(H),H;d	L,F,J;O	H,a8;A	J,68a;C	G,F;C F,8a;M ·gcasmFwdFn37763(SB)
C	m+0(FP),F
C	32(F),H;C	·_consts+2192(SB),J;A(H)(J),J;V	J,aa;D	J,K;A(H)(K),K;V	K,aa;C	J,H;S	ac;a8:C	·_consts+944(SB),H;C$28,J;A	J,(K)(H);C$-1,F;a9:
A F,r0+16(FP)
Q(R)
aa:C	c,F;S	a9;ab:C	K,F;C	W,K;C	N,H;ac:A	K,80a;A	H,64a;A	J,84a;A	116a,H;C	K,J;A	68a,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn38000(SB);A 32a,F
C	m+0(FP),K
C	32(K),L;V	F,ad;A	80a,H;A	68a,G;S	ae;ad:A	68a,G;A	80a,H;I	H,G,N;D	N,N;Y(L)(N),N;P$61,N;y	ag;ae:A	84a,N;A	64a,W;P	W,N;y	af;D	N,f;A	H,(L)(f);af:I$4,N,J;S	ah;ag:C	K,F;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37786(SB)
C	m+0(FP),F
C	32(F),L;A	68a,G;C	F,K;A	64a,W;A	84a,J;ah:I$4,W,N;D	N,W;A(L)(W),W;O	W,ab;P	N,J;y	aa;D	J,H;A	c,(L)(H);S	aa;ai:C	K,F;C	W,K;C	f,H;C	N,J;aj:A	K,108a;A	J,112a;A	H,88a;A	92a,L;I$1,L,G;A	116a,H;C	K,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn38000(SB);A 32a,F
C	m+0(FP),K
C	32(K),L;V	F,aq;A	112a,N;I$4,N,N;D	N,W;A	88a,f;I$1,f,f;A(L)(W),W;O	W,ai;C	K,F;A	76a,J;C	L,H;ak:A	f,72a;AO$2,f,G;C	·_consts+2200(SB),K;A(H)(K),H;I$8,G,K;P	J,H;l	al;C	K,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn38025(SB);A 24a,F;V	F,am
C	m+0(FP),H
C	32(H),H;S	ap;al:A	G,104a;A	H,100a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;O	F,an;am:
C	m+0(FP),F
C	c,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C$-1,F;S	ar;an:A	F,96a;A	72a,H;V	H,ao;A	104a,J;V	J,ao;C	F,H;C	J,G
C	m+0(FP),F
A	76a,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);ao:
C	m+0(FP),F
A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),H;A	96a,F;ap:C	·_consts+2200(SB),J;A	F,(H)(J);C	·_consts+2192(SB),J;A	F,(H)(J);A	72a,J;I	J<<2,F,J;D	J,G;A	116a,K;A	K,(H)(G);I$4,J,J;D	J,J;A	c,(H)(J);C	c,F;S	ar;aq:A	112a,G;D	G,G;A	116a,N;A	N,(L)(G);C	K,F;A	108a,H;C	c,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37786(SB);C	c,F;ar:
A F,r0+16(FP)
Q(R)
as:C	H,J;C	K,H;S	a4;at:C$1027423549,W;AD	W,L,L;d	L,N,W;v	L,W,L;s	f,L,L;AY	k,L;l	au;I$4,K,K;D	K,L;A(G)(L),L;d	L,N,W;v	L,W,W;s	f,W,W;AY	k,W;y	at;au:d$1,K,K;av:I$1,K,K;D	K,L;Y(G)(L),L;V	L,as;P$61,L;l	av;S	as

TEXT ·Fn37790(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;A	80(F),N;d$16,N,W;A	W,80(F);d$4,N,f;D	f,f;A	G,(L)(f);d$8,N,f;D	f,f;A	K,(L)(f);d$12,N,K;D	K,K;A	J,(L)(K);D	W,K;A	H,(L)(K);C$27963088,H;C$9825166,J;C	W,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37939(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a0;M Hp2(SB);S	a1;a0:
Q(R)
a1:S	a1

TEXT ·Fn37816(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),F;V	H,a0;D	H,H;A	c,(F)(H);a0:V	J,a1;D	J,H;A	c,(F)(H);a1:V	G,a2;D	G,H;A	c,(F)(H);a2:V	K,a3;D	K,H;C$26783640,J;A	J,(F)(H);a3:
Q(R)

TEXT ·Fn37836(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$131071,J;P	J,H;AU	a0;C	32(F),J;D	H,G;C	·_consts+2208(SB),K;I	G>>8,K,G;D	G,G;Y(J)(G),G;r$3,H,$5,L;v	G<<5,L,G;I	K,G,G;D	G,G;Y(J)(G),J;D	J,J;s$7,H,H;Ac	H,J,H;s$1,H,F
A F,r0+16(FP)
Q(R)
a0:C$196606,J;P	J,H;AE	LO,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn37844(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
P$0,H;AE	NE,J;C$26797160,G;P	G,H;AE	NE,G;s	G,J,J;C$26797184,G;P	G,H;AE	NE,G;s	G,J,J;C$28255296,G;P	G,H;AE	NE,G;s	G,J,J;C$28255320,G;P	G,H;AE	NE,G;AR	J,G;y	a0;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a0:
Q(R)

TEXT ·Fn3788(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;V	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
I$1,G,G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3779(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a2;C	32(G),H
A	l0+8(FP),J
I$4,J,G;D	G,G;A	c,(H)(G);D	J,J;A	F,(H)(J);V	F,a0;D	F,G;j	c,(H)(G);A(H)(J),H;S	a1;a0:C	c,H;a1:C	H,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn37961(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$32,H,L;D	L,L;C$23801,N;A	N,(K)(L);D	H,L;Y(K)(L),L;AS$6,L,a6
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
I$56,H,G;D	G,G;A(K)(G),H;A	80(F),G;A	G,68a;d$32,G,K;A	K,80(F);d$24,G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37746(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a0;A	68a,L;S	a2;a0:A	68a,L;d$24,L,N;D	N,N;Y(K)(N),N;P$2,N;y	a1;C$59,F;S	a2;a1:d$16,L,N;D	N,N;Y(K)(N),N;C$36,W;AR	W,N;y	a3;C$59,F;a2:C	·_consts+944(SB),N;A	F,(K)(N);C	c,F;S	a4;a3:C$1,F;a4:A	L,80(G);V	F,a5;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
S	a6;a5:
A	l0+8(FP),H
I$72,H,L;D	L,L;C$-1,N;A	N,(K)(L);C	G,F
A	l1+12(FP),J
A	l2+16(FP),G
a6:C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37919(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a7;C	c,F
A F,r0+24(FP)
Q(R)
a7:
A F,r0+24(FP)
Q(R)

TEXT ·Fn38004(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,K;A(G)(K),H;V	H,a1;C	K,64a;A	H,60a;A	80(F),L;A	L,56a;d$32,L,N;A	N,80(F);D	J,W;Y(G)(W),W;C	W,f;V	f,a0;I$1,J,k;D	k,k;Y(G)(k),k;V	k,a0;d$8,L,W;D	W,W;C	c,(G)(W);d$16,L,W;D	W,W;C	c,(G)(W);d$24,L,W;D	W,W;C	c,(G)(W);D	N,N;C	c,(G)(N);I$1,J,J;S	a6;a0:
C	F,m+0(FP)
j	W,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;S	a2;a1:C	H,F
A F,r0+16(FP)
Q(R)
a2:A	56a,H;A	H,80(G);D	F,H;Y(K)(H),J;V	J,a3;j	c,(K)(H);I$1,F,H;S	a4;a3:C	c,H;a4:C	64a,J;A	H,(K)(J);A	60a,H;S	a1;a5:I$1,J,J;C	N,f;a6:r$3,f,$29,N;s$28,N,N;I	L,N,N;d$32,N,N;D	N,N;A(G)(N),W;A	f,f;s$31,f,f;C$1,k;AO	f,k,f;A	f,f;v	f,W,W;A	W,(G)(N);D	J,N;Y(G)(N),N;O	N,a5;D	H,J;Y(G)(J),J;V	J,a7;C	H,N;S	a8;a7:C	G,K;C	F,G;C	H,F;S	a2;a8:r$3,J,$29,W;s$28,W,W;I	L,W,W;d$32,W,W;D	W,W;A(G)(W),W;D	W,W;A	J,J;s$31,J,J;Ac	J,W,J;AS$0,J,a9;I$1,H,H;D	H,J;Y(G)(J),J;O	J,a8;C	G,K;C	F,G;C	H,F;S	a2;a9:C	G,K;C	F,G;C	H,F;S	a2

TEXT ·Fn3806(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);d$12,L,L;D	L,L;A	J,(K)(L);D	G,L;C$21374448,N;A	N,(K)(L);C$21370704,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3805(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+16(FP)
Q(R)
a0:A	68a,H;A	H,80(K)
A F,r0+16(FP)
Q(R)

TEXT ·Fn3830(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a0
C	F,m+0(FP)
C	32(F),G;D	H,K;A(G)(K),K;V	K,a1
A	H,l0+8(FP)
S	a4;a0:
Q(R)
a1:I$20,H,K;D	K,K;A(G)(K),K;D	K,K;A(G)(K),G;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn3762(SB)
C	m+0(FP),G
A	40(G),G;V	G,a0;a2:
Q(R)
a3:C	H,K;a4:I$40,K,J;D	J,J;A(G)(J),J;A	J,52a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn3827(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),G;A	52a,H;O	H,a3
A	l0+8(FP),H
S	a1

TEXT ·Fn3894(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;I$1,G,N;A	80(F),W;d$16,W,f;A	f,80(F);d$4,W,f;D	f,f;A	N,(L)(f);P	N,K;AU	a0;C	c,f;S	al;a0:D	N,f;Y(L)(f),f;j	f,k;AS$31,k,ac;P$92,f;y	a9;P$45,f;l	a8;I$2,G,f;P	f,K;AU	a1;C	c,f;S	al;a1:D	f,f;Y(L)(f),f;j	f,k;AS$31,k,a8;P$45,k;l	a2;C$1,f;S	al;a2:C	·_consts+192(SB),Z;I	f,Z,Z;D	Z,Z;Y(L)(Z),Z;P$1,Z;l	a3;C$1,f;S	al;a3:O	f,a4;C$1,f;S	al;a4:P$92,f;l	a8;I$3,G,f;P	f,K;AU	a5;C$1,f;S	al;a5:D	f,f;Y(L)(f),f;P$13,f;Ag	a6;C$1,f;S	al;a6:A	f,f;s$31,f,f;C$1,k;AO	f,k,f;C$13312,Z;AR	Z,f;l	a7;C$1,f;S	al;a7:C$92,k;a8:s$255,k,f;C	·_consts+192(SB),Z;I	Z,f,f;D	f,f;Y(L)(f),f;P$0,k;AE	EQ,k;P$1,f;AE	EQ,f;v	f,k,f;S	al;a9:I$2,G,f;P	f,K;AU	aa;C$1,f;S	al;aa:D	f,f;Y(L)(f),f;P$14,f;Af	ab;C$1,f;S	al;ab:A	f,f;s$31,f,f;C$3071,k;Ac	f,k,f;S	al;ac:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	K,l3+20(FP)
A	N,68a;A	W,64a;d$4,W,H;C	K,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3876(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;C$2097151,L;P	L,F;l	ad;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;ad:C$12271,L;P	L,F;AU	ag;C$8191,L;P	L,F;AU	af;P$894,F;Ag	ae;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;ae:d$248,F,L;P$645,L;AH	aj;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;af:C$8304,L;P	L,F;Af	aj;C$11264,L;d	L,F,L;AY$2672,L;AH	aj;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;ag:C$12289,L;P	L,F;Af	aj;C$64975,L;P	L,F;AU	ah;C$63744,L;d	L,F,L;C$6400,N;AY	N,L;AH	aj;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;ah:C$65008,L;P	L,F;Af	aj;C$65534,L;P	L,F;AH	ai;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;ai:d$65536,F,L;P$1048576,L;AH	aj;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C$1,f
A	l3+20(FP),K
S	al;aj:C$8204,L;d	L,F,L;P$53,L;Af	ak;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	K,L;C	c,f
A	l3+20(FP),K
S	al;ak:D	L,L;C$6755399441055747,N;Ac	L,N,L;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,N;A	64a,W;C	L,f;C	K,L
A	l3+20(FP),K
al:A	W,80(F);AM$0,f,an;I$56,J,W;D	W,W;C$3,f;A	f,(L)(W);C	N,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn3881(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,am
A F,r0+24(FP)
Q(R)
am:C	c,F
A F,r0+24(FP)
Q(R)
an:I$12,J,H;D	H,H;C$64,G;A	G,(L)(H);I$56,J,H;D	H,H;C$12,G;A	G,(L)(H);I$4,J,H;D	H,H;C$1,J;A	J,(L)(H);C	N,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn3919(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;O	J,a0;C	c,F;S	a3;a0:O	G,a1;C	c,F;S	a3;a1:
C	F,m+0(FP)
C	32(F),L;C	·_consts+200(SB),N;A(L)(N),L;C	G,K;C	J,G;C	L,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn3771(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a4;O	F,a2;C	c,F;S	a3;a2:C	32(L),H;I$28,F,J;D	J,J;A	F,(H)(J);a3:
A F,r0+24(FP)
Q(R)
a4:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn392(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),G;I$60,H,K;D	K,K;A(G)(K),L;V	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,l1+16(FP)
C	K,48a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),G
A	l0+8(FP),H
C	l1+16(FP),J
C	48a,K;a0:I$216,H,F;D	F,F;C$1,L;A	L,(G)(F);I$192,H,F;D	F,F;A	L,(G)(F);I$56,H,F;D	F,F;A	J,(G)(F);C	c,(G)(K);I$68,H,F;D	F,F;A	c,(G)(F)
Q(R)
a1:
Q(R)

TEXT ·Fn3924(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3940(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a0;O	F,a2;C	32(K),L
A	l0+8(FP),N
I$56,N,W;D	W,W;A	c,(L)(W);I$16,N,W;D	W,W;A(L)(W),W;I$88,W,W;D	W,W;A(L)(W),G;I$52,N,H
A	l1+12(FP),L
I$52,L,J;C	K,F;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3795(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:P$0,F;C$2,H;AB	EQ,H,c,F;a2:
A F,r0+16(FP)
Q(R)

TEXT ·Fn3925(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;A	80(F),G;A	G,52a;d$16,G,K;A	K,80(F);I$52,H,K;D	K,K;C(J)(K),K;d$8,G,G;D	G,G;C	K,(J)(G);I$16,H,G;D	G,G;A(J)(G),J;A	J,48a;C F,8a;A H,16a;M ·gcasmFwdFn3941(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),G;A	48a,K;I$88,K,K;D	K,K;A(G)(K),J;A	52a,G;d$8,G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn3790(SB)
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:
Q(R)
a1:A	52a,F;A	F,80(G)
Q(R)

TEXT ·Fn3926(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$84,H,K;D	K,K;A(G)(K),H;C$60,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3780(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a1;A	F,68a;C	32(G),K;I$44,F,L;D	L,L;C$8,N;A	N,(K)(L)
A	l0+8(FP),L
I$16,L,L;D	L,L;A(K)(L),L;I$16,F,N;D	N,N;A	L,(K)(N);C	F,H
A	l1+12(FP),J
C	G,F;C F,8a;U(H,J),16a;M ·Fn3924(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;C	G,F;A	68a,H;C F,8a;A H,16a;M ·Fn3925(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3946(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;A	80(F),G;A	G,52a;d$16,G,K;A	K,80(F);I$60,H,K;D	K,K;C(J)(K),K;d$8,G,G;D	G,G;C	K,(J)(G);I$16,H,G;D	G,G;A(J)(G),G;I$88,G,G;D	G,G;A(J)(G),J;A	J,48a;C F,8a;A H,16a;M ·Fn3925(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	52a,G;d$8,G,H;A	48a,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3790(SB)
C	m+0(FP),G
A	40(G),K;V	K,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:A	52a,H;A	H,80(G);C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3947(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$84,H,K;D	K,K;A(G)(K),H;C$60,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3780(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a1;A	F,68a;C	32(G),K;I$44,F,L;D	L,L;C$3,N;A	N,(K)(L)
A	l0+8(FP),L
I$16,L,L;D	L,L;A(K)(L),L;I$16,F,N;D	N,N;A	L,(K)(N);C	F,H
A	l1+12(FP),J
C	G,F;C F,8a;U(H,J),16a;M ·Fn3924(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a2;C	G,F;A	68a,H;C F,8a;A H,16a;M ·Fn3925(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn3997(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+208(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn3999(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+216(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4000(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+224(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4001(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+232(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4002(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+240(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4003(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+248(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4004(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+256(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4005(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+264(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4006(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+272(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4007(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+280(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4008(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+288(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4009(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+296(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4010(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+304(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4011(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+312(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4012(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+320(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4017(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+328(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4018(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+336(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4019(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+344(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4020(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+352(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4021(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+360(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4022(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+368(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4023(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+376(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4024(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+384(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4025(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+392(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4026(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+400(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4027(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+408(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4028(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),H;D	J,J;A(H)(J),G;D	G,K;j(H)(K),L;I$1,G,G;A	G,(H)(J);Y(H)(K),J;AM$31,L,a0;AP$2,J,$8,J;I	J<<1,J,J;C	·_consts+416(SB),G;I	G,J,J;D	J,J;A(H)(J),H;S	a1;a0:C	J,H;a1:C	H,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4110(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;P$128,K;Af	a0;s$-128,K,H;C$63360,G;P	G,H;y	a0;C$255,F;S	a1;a0:C	32(F),H;D	J,J;A(H)(J),G;I$1,G,L;A	L,(H)(J);D	G,J;j	K,(H)(J);C$1,F;a1:j	F,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4133(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$92,H,G;D	G,G;I$16,H,K;D	K,K;A(J)(G),G;A	G,68a;A(J)(K),J;A	J,64a;C F,8a;A H,16a;M ·gcasmFwdFn3941(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	68a,H;V	H,a1;C	32(F),G;A	64a,K;I$88,K,K;D	K,K;A(G)(K),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3790(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),G;A	64a,K;I$84,K,K;D	K,K;A(G)(K),H;A	68a,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn3782(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn4138(SB),$112-12
E
C m+0(FP),F
C$1,H;C$152,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn4329(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a0;V	F,a3;A	F,100a;C	F,H;C	c,J;C$3082,K;C$3083,L;C$1,N;C$2,W;C	G,F;C$3081,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;A W,40a;M ·gcasmFwdFn3931(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;O	k,a0;V	F,a2;C	f,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn3933(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;a0:C	c,F
A F,r0+8(FP)
Q(R)
a1:C	c,F
A F,r0+8(FP)
Q(R)
a2:A	100a,F
A F,r0+8(FP)
Q(R)
a3:C	c,F
A F,r0+8(FP)
Q(R)

TEXT ·Fn4148(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;P$197,H;AU	a0;P$7,J;AU	a0;C	32(F),K;AO$5,H,H;I	J<<2,H,H;C$27810752,J;I	J,H,H;D	H,H;A(K)(H),H;AR	G,H;AE	NE,G;a0:s$1,G,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4150(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn3761(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;V	F,a2;C	32(J),H
A	l0+8(FP),J
I$28,J,G;D	G,G;A(H)(G),K;O	K,a0;I$24,J,J;D	J,J;A	F,(H)(J);S	a1;a0:I$32,F,J;D	J,J;A	K,(H)(J);I$28,K,J;D	J,J;A	F,(H)(J);a1:A	F,(H)(G);a2:
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn4174(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	J,L;Y(K)(L),L;P$62,L;y	a1;O	L,a0;I$128,H,L;D	L,L;Y(K)(L),L;O	L,a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$44,H,L;D	L,L;A(K)(L),H;C$34,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3912(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),K
A	l0+8(FP),H
A	l1+12(FP),J
a1:D	H,H;C$3094,G;A	G,(K)(H);C	J,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4193(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$128,H,K;D	K,K;Y(G)(K),K;O	K,a0;I$64,H,K;D	K,K;A(G)(K),K;I$68,H,L;D	L,L;A	K,(G)(L);I$32,H,K;D	K,K;A(G)(K),K;D	K,L;A	J,(G)(L);I$84,H,L;D	L,L;C(G)(L),L;I$8,K,K;D	K,K;C	L,(G)(K);a0:D	H,H;C$3119,K;A	K,(G)(H);C	J,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4198(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$128,H,K;D	K,K;Y(G)(K),K;O	K,a0;I$64,H,K;D	K,K;A(G)(K),K;I$68,H,L;D	L,L;A	K,(G)(L);I$32,H,K;D	K,K;A(G)(K),K;D	K,L;A	J,(G)(L);I$84,H,L;D	L,L;C(G)(L),L;I$8,K,K;D	K,K;C	L,(G)(K);a0:D	H,H;C$3125,K;A	K,(G)(H);C	J,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4203(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$128,H,K;D	K,K;Y(G)(K),K;O	K,a0;I$64,H,K;D	K,K;A(G)(K),K;I$68,H,L;D	L,L;A	K,(G)(L);I$32,H,K;D	K,K;A(G)(K),K;D	K,L;A	J,(G)(L);I$84,H,L;D	L,L;C(G)(L),L;I$8,K,K;D	K,K;C	L,(G)(K);a0:D	H,H;C$3130,K;A	K,(G)(H);C	J,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4223(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;I$128,H,K;D	K,K;Y(G)(K),K;O	K,a0;I$64,H,K;D	K,K;A(G)(K),K;I$68,H,L;D	L,L;A	K,(G)(L);I$32,H,K;D	K,K;A(G)(K),K;D	K,L;A	J,(G)(L);I$84,H,L;D	L,L;C(G)(L),L;I$8,K,K;D	K,K;C	L,(G)(K);a0:D	H,H;C$3149,K;A	K,(G)(H);C	J,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4255(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	J,L;Y(K)(L),L;C	·_consts+424(SB),N;I	L,N,L;D	L,L;Y(K)(L),L;P$255,L;y	a0;C$3179,F;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$44,H,L;D	L,L;A(K)(L),H;C$3,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3912(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),K
A	l0+8(FP),H
I$4,H,J;D	J,J;A(K)(J),J;C	J,F
A	l1+12(FP),J
a1:D	H,H;A	F,(K)(H);C	J,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4256(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	J,L;Y(K)(L),L;C	·_consts+432(SB),N;I	L,N,L;D	L,L;Y(K)(L),L;P$255,L;y	a0;C$3180,F;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
I$44,H,L;D	L,L;A(K)(L),H;C$3,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn3912(SB)
C	m+0(FP),K
A	40(K),L;O	L,a2;C	32(K),K
A	l0+8(FP),H
I$4,H,J;D	J,J;A(K)(J),J;C	J,F
A	l1+12(FP),J
a1:D	H,H;A	F,(K)(H);C	J,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn4291(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
j(F),z;V	H,a0
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C F,8a;A H,16a;M ·gcasmFwdFn3744(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;V	F,a0;C	32(J),H;D	F,J
A	l2+16(FP),G
A	G,(H)(J)
A	l1+12(FP),J
I$8,J,G;D	G,G;C(H)(G),G;I$4,F,K;D	K,K;C	G,(H)(K);I$4,J,G;D	G,G;A(H)(G),G;D	J,J;A(H)(J),J;I$12,F,F;D	F,F;d	J,G,J;A	J,(H)(F);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn4352(SB),$64-8
E
C m+0(FP),F
C	32(F),J;C	·_consts+440(SB),G;A	c,(J)(G);C	·_consts+448(SB),G;A(J)(G),G;V	G,a0;I$8,G,G;D	G,G;A	c,(J)(G);a0:C	·_consts+456(SB),G;A(J)(G),H;V	H,a1
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),H;C	·_consts+456(SB),J;A	F,(H)(J);a1:
Q(R)
a2:
Q(R)

TEXT ·Fn4399(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$40,H,G;D	G,G;A(J)(G),G;V	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a0:I$48,H,G;D	G,G;A(J)(G),G;V	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a1:I$112,H,G;D	G,G;A(J)(G),G;V	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn641(SB)
C	m+0(FP),F
A	40(F),J;O	J,a4;C	32(F),J
A	l0+8(FP),H
a2:I$116,H,G;D	G,G;A(J)(G),H;V	H,a3;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a3:
Q(R)
a4:
Q(R)

TEXT ·Fn4521(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a4;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$24,J,G;D	G,G;I$16,J,L;D	L,L;A(K)(L),L;t	56(F),(N,W);A(K)(G),J;P$128,H;C$-1,G;AB	GE,G,H,H;u	W,L;AH	a3;I	L<<4,N,G;t(G),(G,AA);C	Ty6(SB),K;u	K,G;l	a2
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
Q(R)
a2:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AG$0;S	a4

TEXT ·Fn4755(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);I$20,H,G;D	G,G;A(K)(G),G;V	G,a1;I$24,H,L;D	L,L;t	56(F),(N,W);A(K)(L),H;u	W,G;AH	a4;I	G<<4,N,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;V	G,a2;C	c,F
A F,r0+16(FP)
Q(R)
a1:C	F,J;a2:A	80(J),H;I$32,H,H;A	H,80(J);C	c,F
A F,r0+16(FP)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn5120(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C$27985112,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$27985280,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$27985336,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$27985224,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$27985168,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C$27984408,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l1+12(FP),H
A	l0+8(FP),J
C F,8a;U(H,J),16a;M ·gcasmFwdFn13408(SB)
C	m+0(FP),G
A	40(G),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn5160(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;I$20,J,N;S	a1;a0:C	W,N;a1:I$1,N,W;D	N,f;j(L)(f),f;s$255,f,k;P$32,k;l	a2;C	W,N;S	a1;a2:d$14,f,Z;AY$6,Z;AU	a0;P$43,k;l	a3;C$1,H;S	a4;a3:P$45,k;l	a5;C	c,H;a4:D	W,k;j(L)(k),f;S	a6;a5:C	N,W;C$1,H;a6:d$48,f,N;P$9,N;AU	a7;I$1,W,W;C	c,J;S	ac;a7:C	c,J;a8:C	c,N;d	J,N,W;P$0,H;AB	NE,W,J,W;d$51,W,f;AY$51,f;AU	aa
C	F,m+0(FP)
C$2,H;C$9818814,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn5134(SB)
C	m+0(FP),K
A	40(K),K;O	K,a9;C$-1,F
A F,r0+32(FP)
Q(R)
a9:C	c,F
A F,r0+32(FP)
Q(R)
aa:I	G,K,H;D	H,H;D	W,J;SCVTFD	J,F0;AF	·gcf64_4059000000000000(SB),F1;As	F1,F0,F0;AF	F0,(L)(H);C	c,F
A F,r0+32(FP)
Q(R)
ab:I$1,W,W;C	N,J;C	f,N;ac:I	J,J,f;I	f<<2,f,f;d	N,f,N;D	W,f;j(L)(f),f;d$48,f,f;P$10,f;Af	ab;C	N,J;S	a8

TEXT ·Fn5174(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;D	H,N;A(L)(N),W;O	W,a0;C	c,W;S	a1;a0:I$316,J,f;D	f,f;A(L)(f),f;d	f,W,W;A	W,(L)(N);a1:
C	F,m+0(FP)
I	W,K,H;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn5175(SB)
C	m+0(FP),L
A	40(L),L;V	L,a2
Q(R)
a2:
Q(R)

TEXT ·Fn5220(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+464(SB),L;A(K)(L),N;A	N,68a;I$7,J,W;s$-8,W,W;I	N,W,W;A	W,(K)(L);V	J,a0
A	H,l0+8(FP)
C	J,G;C	H,J;C	N,H;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB)
C	m+0(FP),F
A	l0+8(FP),H
a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;V	J,a1;C	c,F
A F,r0+16(FP)
Q(R)
a1:A	68a,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn5338(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$28088176,H;C$8706570,J;C$3,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;V	F,a0
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),L
D	L,N;C	N,80a;A(K)(N),J;I$4,L,L;D	L,L;C	L,72a;A(K)(L),G;C$27991288,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13311(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;C	80a,L;A(K)(L),J;C	72a,L;A(K)(L),G;C$27991232,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13311(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn5341(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$68,H,H;D	H,H;A(J)(H),H;O	H,a0;C	c,H;S	a2;a0:C	·_consts+472(SB),G;A(J)(G),G;I$8,H,K;D	K,K;A(J)(K),K;I	K<<2,G,G;D	G,G;Y(J)(G),G;AM$0,G,a1;C	c,H;S	a2;a1:I$5,H,H;D	H,H;Y(J)(H),H;AR$2,H;AE	EQ,H;a2:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn5385(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),k;A	80(F),Z;A	Z,112a;d$16,Z,K;A	K,116a;A	K,80(F);I$16,G,Z;D	Z,Z;A(k)(Z),k;C	c,L;C	c,N;C	J,W;C	c,f;C	G,J;C	k,G;C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;U(W,f),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),F
A	40(F),k;O	k,a0;C	32(F),J;A	112a,G;d$8,G,G;D	G,G;Y(J)(G),J;j	J,111a;A	116a,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:C	c,F
A F,r0+24(FP)
Q(R)
a1:A	112a,H;A	H,80(J);Y	111a,H;P$0,H;AE	EQ,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn5502(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;I$4,H,L;D	L,L;A(K)(L),L;A	L,68a;I$16,L,N;D	N,N;A(K)(N),K;V	K,a0;D	K,J;C	G,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn11565(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C	32(F),G;S	a1;a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11566(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),G;a1:A	68a,K;I$20,K,K;D	K,K;A(G)(K),J;V	J,a3
A	l2+16(FP),H
C F,8a;U(H,J),16a;M ·gcasmFwdFn11571(SB)
C	m+0(FP),G
A	40(G),G;V	G,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn5504(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;D	G,G;C	G,64a;A(J)(G),H;C F,8a;A H,16a;M ·Fn36646(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;C	32(J),G;V	F,a2;C	64a,K;A(G)(K),L;O	L,a0;C$1,L;S	a1;a0:I$256,L,L;D	L,L;A(G)(L),L;a1:P$1,L;l	a6;S	a3;a2:C	64a,K;a3:A(G)(K),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn36614(SB)
C	m+0(FP),J
A	40(J),G;V	G,a5;a4:C	c,F
A F,r0+16(FP)
Q(R)
a5:C	32(J),G;C	64a,K;a6:A(G)(K),H;O	H,a7;C$1,H;S	a8;a7:I$256,H,H;D	H,H;A(G)(H),H;a8:P$0,H;CSETM	NE,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn5542(SB),$112-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),N;I$4,H,W;D	W,W;A(N)(W),W;D	W,W;C	W,96a;A(N)(W),H;I$20,J,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn22904(SB);A 40a,F
C	m+0(FP),N
A	40(N),W;O	W,a0;V	F,a2;C	N,F
A	l0+8(FP),H
C	c,J;C$9124219,G;C$206,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn5529(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
C F,r0+16(FP)
Q(R)
a1:C$-1,F
C F,r0+16(FP)
Q(R)
a2:C	32(N),H;C	96a,J;A(H)(J),J;I$104,J,J;D	J,J;A(H)(J),F
C F,r0+16(FP)
Q(R)

TEXT ·Fn5574(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;t	·_consts+480(SB),(N,W);C(L)(N),N;C	N,(L)(W);C	·_consts+496(SB),N;A	c,(L)(N);C$27991832,H;C	c,J;C$4190,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),F
A	40(F),L;O	L,a0;C$27991888,H;C	c,J;C$4190,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),L;V	L,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn578(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;O	K,a0;C$-1,G;S	a2;a0:C	32(F),L;D	K,N;A(L)(N),N;O	N,a1;C$-1,G;S	a2;a1:I$4,K,K;D	K,K;A(L)(K),K;P	K,J;AB	GT,K,J,G;V	G,a2;A	G,68a;C	N,J;C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	68a,G;a2:C	G,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn5864(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,K;A(G)(K),K;I$88,K,L;D	L,L;A(G)(L),L;P$3,L;l	a0;I$80,K,L;D	L,L;A(G)(L),H;V	H,a0;I$92,K,K;D	K,K;A(G)(K),G;O	G,a0
C	F,m+0(FP)
C	L,64a;C$3,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11207(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,a1;C	32(G),H;C	64a,J;A	c,(H)(J);a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn5955(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C l2+24(FP),G
C	32(F),K;A	80(F),L;A	L,100a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	H,(K)(W);d$8,L,L;D	L,L;C$23313120,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	N,H;C F,8a;A H,16a;STP(J,G),24a;M ·gcasmFwdFn5986(SB);C 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
C F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(K)
C F,r0+32(FP)
Q(R)

TEXT ·Fn5965(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C l2+24(FP),G
C	32(F),K;A	80(F),L;A	L,100a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	H,(K)(W);d$8,L,L;D	L,L;C$23313140,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	N,H;C F,8a;A H,16a;STP(J,G),24a;M ·gcasmFwdFn5986(SB);C 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
C F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(K)
C F,r0+32(FP)
Q(R)

TEXT ·Fn5970(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,76a;d$16,L,N;A	N,80(F);d$8,L,N;D	N,N;C	N,80a;C	c,(K)(N);d$8,L,H;C$8,J;C$1,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn5951(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:C	32(K),F
A	l0+8(FP),H
I$8,H,J;D	J,J;C$8,G;C	G,(F)(J);C	80a,J;C(F)(J),J;D	H,H;C	J,(F)(H);A	76a,F;A	F,80(K)
Q(R)

TEXT ·Fn5973(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C l2+24(FP),G
C	32(F),K;A	80(F),L;A	L,100a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	H,(K)(W);d$8,L,L;D	L,L;C$23313180,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	N,H;C F,8a;A H,16a;STP(J,G),24a;M ·gcasmFwdFn5986(SB);C 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
C F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(K)
C F,r0+32(FP)
Q(R)

TEXT ·Fn5975(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C l2+24(FP),G
C	32(F),K;A	80(F),L;A	L,100a;d$16,L,N;A	N,80(F);d$4,L,W;D	W,W;A	H,(K)(W);d$8,L,L;D	L,L;C$23313200,W;A	W,(K)(L);C(K)(L),L;D	N,W;C	L,(K)(W);C	N,H;C F,8a;A H,16a;STP(J,G),24a;M ·gcasmFwdFn5986(SB);C 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
C F,r0+32(FP)
Q(R)
a0:A	100a,H;A	H,80(K)
C F,r0+32(FP)
Q(R)

TEXT ·Fn6024(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C$27996056,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),H;C	·_consts+504(SB),J;A	c,(H)(J);C	·_consts+512(SB),J;Y(H)(J),H;V	H,a2;C F,8a;M ·gcasmFwdFn14260(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$27996072,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:C	c,F
A F,r0+16(FP)
Q(R)
a1:C	32(J),H;C	·_consts+512(SB),J;A	c,(H)(J);a2:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn6295(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$24,H,L;D	L,L;Y(K)(L),L;P$8,L;l	a0;I$16,H,L;D	L,L;A(K)(L),L;d$8,L,L;D	L,L;A(K)(L),L;V	L,a0;I$192,L,F;D	F,F;C	c,(K)(F)
Q(R)
a0:
C	F,m+0(FP)
C	·_consts+520(SB),L;A(K)(L),H;C$8421528,J;C	c,G;C F,8a;U(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;V	K,a1
Q(R)
a1:
Q(R)

TEXT ·Fn6522(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),L;A	80(F),N;A	N,64a;d$48,N,K;A	K,80(F);D	K,W;C	J,(L)(W);d$32,N,H;A	H,68a;C$21,J;C$8442292,G;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn11088(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0
A	l0+8(FP),H
A	68a,J;C	F,G;C	L,F;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn6484(SB)
C	m+0(FP),K
A	40(K),L;V	L,a1;a0:
Q(R)
a1:A	64a,F;A	F,80(K)
Q(R)

TEXT ·Fn6633(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;d$8,H,G;D	G,G;A(J)(G),K;V	K,a1
A	H,l0+8(FP)
I$84,K,L;D	L,L;A(J)(L),J;V	J,a0;C	G,48a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn6634(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;C	48a,G;A(J)(G),K;a0:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn6634(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn668(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;C	32(F),L;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:d$32,G,G;A	G,80(F);V	H,a1;I$8,H,G;D	G,G;I$4,H,K;D	K,K;A(L)(K),K;t	56(F),(N,W);A(L)(G),J;u	W,K;AH	a4;I	K<<4,N,G;t(G),(G,AA);C	Ty3(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),G;M(G)
C	m+0(FP),G
A	40(G),K;V	K,a2
Q(R)
a1:C	F,G;a2:A	80(G),F;I$32,F,F;A	F,80(G)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn6685(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;A	G,44a;I$40,G,K;D	K,K;A(J)(K),H;V	H,a0;C	K,48a;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	48a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	44a,G;a0:I$8,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13518(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	44a,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn6596(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	44a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
Q(R)
a1:
Q(R)

TEXT ·Fn6694(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C F,8a;M ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0;A	F,100a;C	32(H),W;I$8,F,f;D	f,f;C$4,k;A	k,(W)(f);D	F,f;C	c,(W)(f)
A	l1+12(FP),J
C$9263302,G;C$3,K;C	F,L;C$4980,N;C	H,F
A	l0+8(FP),H
C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn6695(SB);A 40a,F
C	m+0(FP),W
A	40(W),f;O	f,a0;AM$31,F,a2;C	W,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,J;A	J,(F)(H);a2:
Q(R)

TEXT ·Fn6697(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;C F,8a;M ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;O	J,a0;A	F,100a;C	32(H),W;I$8,F,f;D	f,f;C$4,k;A	k,(W)(f);D	F,f;C	c,(W)(f)
A	l1+12(FP),J
C$9267497,G;C$6,K;C	F,L;C$4980,N;C	H,F
A	l0+8(FP),H
C F,8a;U(H,J),16a;U(G,K),24a;U(L,N),32a;M ·gcasmFwdFn6695(SB);A 40a,F
C	m+0(FP),W
A	40(W),f;O	f,a0;AM$31,F,a2;C	W,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:C	32(J),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,J;A	J,(F)(H);a2:
Q(R)

TEXT ·Fn6966(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;V	G,a2
C	F,m+0(FP)
A	G,44a;I$40,G,K;D	K,K;A(J)(K),H;V	H,a0;C	K,48a;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	48a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	44a,G;a0:I$8,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13518(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	44a,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn6596(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	44a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn6999(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
V	K,a0;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn6985(SB)
C	m+0(FP),L
A	40(L),L;V	L,a2;S	a1;a0:C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn6988(SB)
C	m+0(FP),L
A	40(L),L;V	L,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn7320(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;V	K,a1
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a0
Q(R)
a0:
Q(R)
a1:I$16,H,F;D	F,F;A(G)(F),F;d$32,F,F;D	F,F;A(G)(F),F;D	F,H;A(G)(H),K;I$1,K,K;A	K,(G)(H);I$8,J,H;D	H,H;C$776,K;A	K,(G)(H);D	J,H;A	F,(G)(H)
Q(R)

TEXT ·Fn7478(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),L;V	L,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
Q(R)
a0:
A	J,l1+12(FP)
I$16,H,L;D	L,L;A(K)(L),H;C$6,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn7479(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a1;V	F,a3;C	K,F
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:C	32(J),F
A	l1+12(FP),H
I$8,H,J;D	J,J;C$6,G;A	G,(F)(J);C	·_consts+528(SB),J;A(F)(J),J;D	H,H;A	J,(F)(H);a3:
Q(R)

TEXT ·Fn7501(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,N;A	N,80(F);D	N,W;A	J,(K)(W);I$4,J,W;D	W,W;A(K)(W),W;s$64,W,W;d$8,L,L;D	L,L;P$0,W;C$6,W;C$262,f;AB	NE,W,f,W;A	W,(K)(L);C	N,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn7518(SB)
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn7502(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
C	32(F),L;A	80(F),N;A	N,68a;d$16,N,W;A	W,80(F);D	W,f;A	J,(L)(f);I$4,J,f;D	f,f;A(L)(f),f;s$64,f,f;d$8,N,N;D	N,N;P$0,f;C$6,f;C$262,k;AB	NE,f,k,f;A	f,(L)(N);C	W,J;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn7517(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;V	N,a0;C	c,F
A F,r0+24(FP)
Q(R)
a0:A	68a,H;A	H,80(L)
A F,r0+24(FP)
Q(R)

TEXT ·Fn7589(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;D	H,G;A(J)(G),G;A	G,84a;I$16,G,G;D	G,G;A(J)(G),J;A	J,80a;C$9155648,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	80a,H;A	84a,J;C$9155648,G;C	F,K
A	l1+12(FP),L
C	m+0(FP),F
C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11631(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),F
A	l1+12(FP),H
I$9,H,J;D	J,J;Y(F)(J),J;V	J,a0;D	H,H;A(F)(H),H;D	H,H;A(F)(H),J;d$1,J,J;A	J,(F)(H);a0:
Q(R)
a1:
Q(R)

TEXT ·Fn7590(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;C	·_consts+536(SB),L;A(K)(L),L;V	L,a1;I$9,H,N;D	N,N;Y(K)(N),N;V	N,a0;D	H,N;A(K)(N),N;D	N,N;A(K)(N),W;I$1,W,W;A	W,(K)(N);a0:
C	F,m+0(FP)
D	J,J;C	H,G;C	L,H;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn13303(SB);A 40a,F
C	m+0(FP),K
A	40(K),K;V	K,a1
Q(R)
a1:
Q(R)

TEXT ·Fn7600(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	G,68a;d$16,G,G;A	G,80(F);C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,72a
A	l0+8(FP),J
I$20,J,H;A	H,80a
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,64a;A	80a,H;S	a1;a0:I$1,F,H;a1:A	H,84a
C	m+0(FP),F
A	l1+12(FP),J
A	72a,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37998(SB);A 32a,F;V	F,a2
C	m+0(FP),F
A	84a,H;C$10,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37988(SB);A 24a,F;O	F,a0
C	m+0(FP),F
C	32(F),G;A	68a,N;C	c,L;C	G,K;C	F,G;S	a8;a2:A	84a,G;A	72a,K;I	K,G,G
C	m+0(FP),F
S	a4;a3:I$1,G,G;a4:C	32(F),K;D	G,L;Y(K)(L),K;P$32,K;AE	NE,L;P$9,K;AE	NE,K;AR	L,K;y	a3;A	G,76a;C	G,H;C$10,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn37988(SB);A 24a,F
C	m+0(FP),G
C	32(G),K;V	F,a6;A	76a,L;P	L,F;Ag	a7;d$1,F,N;D	N,W;Y(K)(W),W;P$13,W;y	a5;C	F,N;a5:P	L,N;AU	ae;S	ac;a6:
A	l0+8(FP),L
A	64a,N;I	N,L,L;I$20,L,F;A	76a,L;a7:A	68a,N;d$4,N,W;D	W,W;d	L,F,f;A	f,(K)(W);a8:O	L,a9;C	c,F;S	aa;a9:d$4,N,N;D	N,N;A(K)(N),J;C	G,F;C	L,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),G
A	40(G),K;O	K,ab;A	68a,N;aa:A	N,80(G)
A F,r0+16(FP)
Q(R)
ab:C	c,F
A F,r0+16(FP)
Q(R)
ac:C	N,F;S	a7;ad:C	W,N;ae:d$1,N,W;D	W,f;Y(K)(f),f;P$32,f;AE	NE,k;P$9,f;AE	NE,f;AR	k,f;l	ac;P	W,L;Af	ad;C	W,F;S	a7

TEXT ·Fn7762(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;d$8,H,G;D	G,G;Y(J)(G),G;O	G,a0;d$32,H,G;D	G,G;A(J)(G),J;AS$31,J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a0:d$16,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;V	J,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn7871(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);C	·_consts+544(SB),G;A(K)(G),G;I$292,G,G;D	G,G;A(K)(G),G;t	56(F),(K,L);u	L,G;AH	a4;I	G<<4,K,G;t(G),(G,AA);C	Ty7(SB),K;u	K,G;l	a3
C	F,m+0(FP)
C(AA),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;A	F,52a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn7880(SB)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:A	80(J),H;I$32,H,H;A	H,80(J);A	52a,F
A F,r0+16(FP)
Q(R)
a3:C	G,F;C	K,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn8015(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$16,H,L;D	L,L;A(K)(L),L;AY$1,L;l	a0;C	c,H;S	a2;a0:I$16,J,N;D	N,N;A(K)(N),K;AY$1,K;l	a1;C	c,H;S	a2;a1:
C	F,m+0(FP)
I$20,J,K;I$20,H,J;D	L,G;C	K,H;C F,8a;U(H,J),16a;C G,24a;M ·gcasmFwdFn36964(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a3;P$0,F;AE	EQ,H;a2:C	H,F
A F,r0+16(FP)
Q(R)
a3:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn8173(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),L;O	L,a1;I$16,H,L;D	L,L;A(K)(L),L;C$4128,N;d	N,L,L;D	L,L;A(K)(L),H;O	H,a0;C	c,H;C$9022530,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
Q(R)
a0:
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11213(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),H
A	l1+12(FP),J
I$8,J,J;D	J,J;P$0,F;C$3,F;C$2,G;AB	NE,F,G,F;A	F,(H)(J)
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn8181(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);I$28,H,L;D	L,L;A(K)(L),L;I$16,H,N;D	N,N;A(K)(N),N;D	G,W;C$4144,f;d	f,N,N;A	N,(K)(W);C	L,H;C$8805266,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn8192(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),L;O	L,a1;I$16,H,L;D	L,L;A(K)(L),L;C$4128,N;d	N,L,L;D	L,L;A(K)(L),H;O	H,a0;C	c,H;C$9022530,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
Q(R)
a0:
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11223(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),H
A	l1+12(FP),J
I$8,J,J;D	J,J;P$0,F;C$2,F;C$3,G;AB	NE,F,G,F;A	F,(H)(J)
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn8200(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),L;O	L,a1;I$16,H,L;D	L,L;A(K)(L),L;C$4128,N;d	N,L,L;D	L,L;A(K)(L),H;O	H,a0;C	c,H;C$9022530,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
Q(R)
a0:C F,8a;U(H,J),16a;M ·gcasmFwdFn8837(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn8210(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;D	H,L;A(K)(L),L;C$4128,N;d	N,L,N;D	N,N;A(K)(N),N;O	N,a0;C$4156,N;d	N,L,L;D	L,L;A(K)(L),K;V	K,a1;a0:C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13579(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;O	K,a2
A F,r0+24(FP)
Q(R)
a1:C	c,H;C$8892423,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;V	K,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn8253(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$80,H,G;D	G,G;A(J)(G),K;V	K,a0;I$20,K,K;D	K,K;A(J)(K),L;d$1,L,N;A	N,(J)(K);P$1,L;l	a0
A	H,l0+8(FP)
A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
a0:I$48,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn8283(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),K;d$24,H,L;D	L,L;A(K)(L),L;D	J,J;A	L,(K)(J);d$32,H,J;D	J,J;C(K)(J),J;D	G,G;A	J,(K)(G);I$24,H,J;D	J,J;A(K)(J),J;O	J,a0;I$16,H,J;D	J,J;A(K)(J),J;I$24,J,J;D	J,J;A(K)(J),J;V	J,a2;a0:
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn13540(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+24(FP)
Q(R)
a1:C	c,F
A F,r0+24(FP)
Q(R)
a2:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn8338(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$9,H,J;D	J,J;Y(F)(J),J;V	J,a0;D	H,J;A(F)(J),J;D	J,J;A(F)(J),G;I$1,G,G;A	G,(F)(J);a0:I$25,H,J;D	J,J;Y(F)(J),J;V	J,a1;I$16,H,H;D	H,H;A(F)(H),H;D	H,H;A(F)(H),J;I$1,J,J;A	J,(F)(H);a1:
Q(R)

TEXT ·Fn8361(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a1;I$16,H,F;D	F,F;A(G)(F),F;d$72,F,F;D	F,F;A(G)(F),F;AY$1,F;l	a0;I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a0:I$8,J,H;D	H,H;C$4,K;A	K,(G)(H);D	J,H;C	F,(G)(H)
Q(R)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a2
Q(R)
a2:
Q(R)

TEXT ·Fn8414(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;I$28,H,L;D	L,L;A(K)(L),L;O	L,a1;I$16,H,L;D	L,L;A(K)(L),L;d$56,L,N;D	N,N;A(K)(N),K;AY$1,K;l	a0;C	c,H;C$9057933,J;C	c,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
Q(R)
a0:d$128,L,H;C F,8a;A H,16a;M ·gcasmFwdFn8412(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn8472(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),H;V	H,a0;I$4,H,G;D	G,G;Y(J)(G),G;AS$6,G,a0;D	H,G;A(J)(G),K;d$1,K,L;A	L,(J)(G);P$1,K;l	a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;a0:
Q(R)
a1:
Q(R)

TEXT ·Fn8488(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;O	G,a1;I$16,H,F;D	F,F;A(J)(F),F;d$24,F,H;d$68,F,G;D	G,G;D	H,H;d$80,F,K;D	K,K;A(J)(G),G;A(J)(H),L;A(J)(K),K;AM$2,K,a0;P	G,L;AH	a3;d$72,F,N;D	N,N;A(J)(N),N;I	L<<4,N,N;I$8,N,N;S	ag;a0:P	G,L;AH	a3;d$72,F,N;D	N,N;A(J)(N),N;I	L<<5,N,N;I$8,N,N;S	a5;a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a2
Q(R)
a2:
Q(R)
a3:d$32,F,F;D	F,F;C(J)(F),H;I$1,H,H;C	H,(J)(F)
Q(R)
a4:I$32,N,N;a5:D	N,W;Y(J)(W),W;O	W,a6;I$1,L,L;P	L,G;l	a4;S	a3;a6:P	G,L;AH	a3;d$1,G,N;AM$2,K,a7;P	N,L;y	a8;d$72,F,K;D	K,K;A(J)(K),K;I	L<<4,K,K;I$24,K,K;I$1,L,L;S	ad;a7:P	N,L;y	a8;d$72,F,K;D	K,K;A(J)(K),K;I	L<<5,K,K;I$40,K,K;I$1,L,L;S	aa;a8:A	G,(J)(H);S	a3;a9:I$32,K,K;aa:D	K,N;Y(J)(N),N;O	N,ab;I$1,L,L;P	L,G;l	a9;S	a8;ab:C	L,G;S	a8;ac:I$16,K,K;ad:D	K,N;Y(J)(N),N;O	N,ae;I$1,L,L;P	L,G;l	ac;S	a8;ae:C	L,G;S	a8;af:I$16,N,N;ag:D	N,W;Y(J)(W),W;O	W,a6;I$1,L,L;P	L,G;l	af;S	a3

TEXT ·Fn8497(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),K;A	80(F),L;A	L,68a;d$16,L,G;A	G,80(F);I$28,H,L;D	L,L;A(K)(L),L;I$16,H,N;D	N,N;A(K)(N),N;D	G,W;d$16,N,N;A	N,(K)(W);C	L,H;C$8805266,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;V	L,a0
Q(R)
a0:A	68a,F;A	F,80(K)
Q(R)

TEXT ·Fn855(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;P$16,N;l	a0;t	·_consts(SB),(N,W);Y(L)(N),N;A(L)(W),W;C	·_consts+16(SB),f;A(L)(f),f;P$0,W;C$16,W;AB	NE,W,c,W;v	W,N,N;P$0,f;C$32,W;AB	NE,W,c,W;v	W,N,N;AS$3,N,a1;a0:I	G,K,H;D	H,H;I$20,J,G;P$0,J;AB	NE,G,c,J;A	J,(L)(H);C	c,F
A F,r0+32(FP)
Q(R)
a1:
C	F,m+0(FP)
C$8786758,H;C$2,J;C$8484470,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;V	L,a2;C	c,F
A F,r0+32(FP)
Q(R)
a2:C$-1,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn8978(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;O	H,a0;C	c,F;S	a3;a0:C	32(F),K;D	H,L;A(K)(L),K;O	K,a1;C	c,F;S	a3;a1:
C	F,m+0(FP)
A	J,l1+12(FP)
C	L,80a;I$4,H,L;A	L,76a;C	K,H;C	J,G;C	L,J;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),K
A	40(K),L;O	L,a4
A	l1+12(FP),H
P	H,F;l	a2;A	76a,F;S	a3;a2:C	32(K),H;C	80a,J;A	c,(H)(J);C	c,F;a3:
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn9061(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;I$4,H,N;D	N,N;A(L)(N),N;V	N,a4
C	F,m+0(FP)
D	N,N;A(L)(N),H;t	·_consts+552(SB),(N,W);A(L)(N),G;A(L)(W),K;C	c,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn13503(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;O	F,a0;C	c,H;S	a3;a0:C	F,H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn11213(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;V	J,a2;a1:C	c,F
A F,r0+16(FP)
Q(R)
a2:AD$1,F,H;a3:C	H,F
A F,r0+16(FP)
Q(R)
a4:C	c,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn9087(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;I$28,H,N;D	N,N;A(L)(N),L;P$3,L;y	a0;C$3,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;O	N,a1
Q(R)
a0:I$48,H,L;I$64,H,G;I$80,H,K;C	J,H;C	L,J;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn9088(SB)
C	m+0(FP),L
A	40(L),L;V	L,a2;a1:
Q(R)
a2:
Q(R)

TEXT ·Fn9181(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),K
C	32(F),L;I$4,H,N;D	N,N;A(L)(N),N;D	N,W;A(L)(W),H;V	H,a1
C	F,m+0(FP)
A	K,l3+28(FP)
A	N,92a;C	W,96a;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn11225(SB);A 40a,F
C	m+0(FP),K
A	40(K),L;V	L,a0;C	c,F
A F,r0+32(FP)
Q(R)
a0:C	32(K),H;C	96a,J;A(H)(J),J;I$120,J,J;D	J,J;C(H)(J),J;A	92a,G;I$8,G,G;D	G,G;C	J,(H)(G)
A	l3+28(FP),G
D	G,G;C	J,(H)(G)
A F,r0+32(FP)
Q(R)
a1:C$-1,F
A F,r0+32(FP)
Q(R)

TEXT ·Fn9208(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a2;C	·_consts+568(SB),K;A(G)(K),K;O	K,a0;I$8,J,F;D	F,F;C$7,H;A	H,(G)(F);D	J,F;C$23707240,H;A	H,(G)(F);S	a1;a0:D	K,K;A(G)(K),G;C	J,H;C	G,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11184(SB)
C	m+0(FP),G
A	40(G),G;O	G,a3;a1:
Q(R)
a2:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a4;a3:
Q(R)
a4:
Q(R)

TEXT ·Fn9362(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;O	K,a1;C	·_consts+576(SB),K;A	c,(G)(K);C	·_consts+584(SB),K;A	c,(G)(K);C	·_consts+592(SB),K;j	c,(G)(K);C	·_consts+600(SB),K;A(G)(K),H;V	H,a0
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),G;C	·_consts+600(SB),J;A	c,(G)(J)
A	l1+12(FP),J
a0:I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;V	H,a2
Q(R)
a2:
Q(R)

TEXT ·Fn9369(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),G;P$1,G;y	a0;C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;O	N,a1
Q(R)
a0:
A	J,l1+12(FP)
I$48,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13668(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:C	32(J),H
A	l1+12(FP),J
I$8,J,J;D	J,J;P$0,F;C$3,F;C$2,G;AB	NE,F,G,F;A	F,(H)(J)
Q(R)

TEXT ·Fn9371(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$1,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9373(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;y	a2
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a1;a0:
Q(R)
a1:
Q(R)
a2:I$56,H,F;D	F,F;Y(G)(F),F;s$254,F,F;I$8,J,H;D	H,H;P$2,F;C$3,F;C$2,J;AB	EQ,F,J,F;A	F,(G)(H)
Q(R)

TEXT ·Fn9374(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$4,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9375(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$5,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9376(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$6,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9377(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$7,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9379(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a1;I$56,H,F;D	F,F;Y(G)(F),F;P$8,F;l	a0;I$8,J,F;D	F,F;C$3,H;A	H,(G)(F)
Q(R)
a0:I$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
Q(R)
a1:
C	F,m+0(FP)
C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a3;a2:
Q(R)
a3:
Q(R)

TEXT ·Fn9384(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;I$28,H,K;D	K,K;A(G)(K),K;P$1,K;l	a3;I$56,H,K;D	K,K;Y(G)(K),K;P$7,K;l	a0;C$1,F;S	a2;a0:P$8,K;y	a1;C	c,F;S	a2;a1:
A	J,l1+12(FP)
I$48,H,K;D	K,K;A(G)(K),K;I$16,K,K;D	K,K;A(G)(K),H;C	·_consts+40(SB),K;A(G)(K),J;C F,8a;U(H,J),16a;M ·gcasmFwdFn13699(SB);A 24a,F
C	m+0(FP),G
C	32(G),G
A	l1+12(FP),J
a2:I$8,J,H;D	H,H;P$0,F;C$3,F;C$2,J;AB	NE,F,J,F;A	F,(G)(H)
Q(R)
a3:C$1,H;C	H,J;C F,8a;U(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;O	G,a4;C$1,H;C	c,J;C	c,G;C	c,K;C	c,L;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;V	N,a5;a4:
Q(R)
a5:
Q(R)

TEXT ·Fn9521(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),K
j(F),z;O	G,a1;C	32(F),N;C	·_consts+608(SB),W;Y(N)(W),f;O	f,a0;C$1,f;j	f,(N)(W);a0:C$7388,G;C	K,L;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;A L,32a;M ·gcasmFwdFn10974(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;O	N,a2
A F,r0+24(FP)
Q(R)
a1:C	c,H;C$2,J;C$8663268,G;C	c,K;C F,8a;U(H,J),16a;U(G,K),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;V	L,a3;a2:C	c,F
A F,r0+24(FP)
Q(R)
a3:C	c,F
A F,r0+24(FP)
Q(R)

TEXT ·Fn9587(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;V	H,a2
A	H,l0+8(FP)
C	32(F),K;I$8,H,L;D	L,L;C(K)(L),N;CBNZ	N,a0;C	L,80a;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),K;C	80a,J;C(K)(J),N
A	l0+8(FP),H
a0:t	·_consts+616(SB),(L,W);A(K)(L),L;A(K)(W),W;v	N,W,W;I	W<<2,L,W;D	W,W;A(K)(W),W;AY$1,W;y	a1;I	L,W,W;I$24,W,f;D	f,f;A(K)(f),f;P	f,H;y	a7;A	L,64a;C	N,72a;S	a8;a1:C	c,F;S	a5;a2:C$28081088,H;C$8785535,J;C$9,G;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;V	F,a3
C	m+0(FP),H
C	32(H),H;S	a4;a3:C	c,F
A F,r0+16(FP)
Q(R)
a4:D	F,J;A(H)(J),F
A F,r0+16(FP)
Q(R)
a5:V	F,a6;C	K,H;S	a4;a6:C	c,F
A F,r0+16(FP)
Q(R)
a7:C	W,F;S	a5;a8:I$16,W,k;D	k,k;C(K)(k),k;u	k,N;l	a9;V	f,a9;I$16,f,k;D	k,k;A(K)(k),G;I$16,H,k;D	k,k;A(K)(k),k;P	G,k;l	a9;A	W,68a;I$20,f,K;I$20,H,J;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),K
C	32(K),L;V	F,ab;C	K,F
A	l0+8(FP),H
C	72a,N;A	68a,W;C	L,K;A	64a,L;a9:I$12,W,W;D	W,W;A(K)(W),W;AY$1,W;y	aa;I	L,W,W;I$24,W,f;D	f,f;A(K)(f),f;P	f,H;l	a8;S	a7;aa:C	c,F;S	a5;ab:C	L,K;A	68a,W;S	a7

TEXT ·Fn9663(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),K;d	K,G,K;P$65536,K;AL	a0;M Hp2(SB);S	a5;a0:C	32(F),K;d$32,G,G;A	G,80(F);d$4,H,G;D	G,G;d$8,H,L;D	L,L;A(K)(L),L;I$16,L,L;D	L,L;A(K)(L),L;t	56(F),(N,W);A(K)(G),G;u	W,L;AH	a4;I	L<<4,N,K;t(K),(K,AA);C	Ty1(SB),L;u	L,K;l	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(AA),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),G;V	G,a2;a1:
Q(R)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
Q(R)
a3:C	K,F;C	L,H;C	Ty2(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AG$0;S	a5

TEXT ·Fn9758(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;O	H,a0;C	c,H;S	a5;a0:C	32(F),J;D	H,G;A(J)(G),G;O	G,a1;C	c,H;S	a5;a1:I$4,H,G;D	G,G;A(J)(G),G;O	G,a2;C	c,H;S	a5;a2:I$8,H,G;D	G,G;A(J)(G),G;O	G,a3;C	c,H;S	a5;a3:I$12,H,G;D	G,G;A(J)(G),G;O	G,a4;C	c,H;S	a5;a4:I$16,H,H;D	H,H;A(J)(H),H;P$0,H;AE	NE,H;a5:C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn9796(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),K;d$16,K,L;C	32(F),N;A	L,80(F);O	H,a0;C	c,H;S	ag;a0:O	J,a1;C	c,H;S	ag;a1:d$32,K,W;A	W,80(F);P$4,K;l	a2;C$1,H;S	af;a2:P	H,J;AU	a3;C$1,H;S	af;a3:
C	F,m+0(FP)
A	J,l1+12(FP)
A	K,80a;A	L,96a;d$20,K,L;D	L,L;j	c,(N)(L);d$20,K,K;A	K,100a;C	J,G;C	H,J;C	K,H;C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn9755(SB);A 32a,F;O	F,a4
C	m+0(FP),K
C$1,H;S	ae;a4:
A	l1+12(FP),G
P	G,F;Af	a5
C	m+0(FP),K
C$1,H;S	ae;a5:
C	m+0(FP),K
C	32(K),L;D	F,N;Y(L)(N),L;P$46,L;y	a6;C$1,H;S	ae;a6:A	F,92a;A	80a,G;d$4,G,J;C	K,F;A	100a,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9756(SB);A	92a,G;I$1,G,J
C	m+0(FP),F
A	100a,H
A	l1+12(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn9755(SB);A 32a,F;O	F,a7
C	m+0(FP),K
C$1,H;S	ae;a7:
A	l1+12(FP),G
P	G,F;Af	a8
C	m+0(FP),K
C$1,H;S	ae;a8:
C	m+0(FP),K
C	32(K),L;D	F,N;Y(L)(N),L;P$46,L;y	a9;C$1,H;S	ae;a9:A	F,88a;A	80a,G;d$3,G,J;C	K,F;A	100a,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9756(SB);A	88a,G;I$1,G,J
C	m+0(FP),F
A	100a,H
A	l1+12(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn9755(SB);A 32a,F;O	F,aa
C	m+0(FP),K
C$1,H;S	ae;aa:
A	l1+12(FP),G
P	G,F;Af	ab
C	m+0(FP),K
C$1,H;S	ae;ab:
C	m+0(FP),K
C	32(K),L;D	F,N;Y(L)(N),L;P$46,L;y	ac;C$1,H;S	ae;ac:A	F,84a;A	80a,G;d$2,G,J;C	K,F;A	100a,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9756(SB);A	84a,G;I$1,G,J
C	m+0(FP),F
A	100a,H
A	l1+12(FP),G
C F,8a;U(H,J),16a;A G,24a;M ·gcasmFwdFn9755(SB);A 32a,F
A	l1+12(FP),G
P	G,F;l	ad;A	F,76a;A	80a,G;d$1,G,J
C	m+0(FP),F
A	100a,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9756(SB);A	76a,G
A	l1+12(FP),K
P	K,G;ad:AE	NE,H
C	m+0(FP),K
ae:C	K,F;A	80a,K;A	96a,L;af:A	L,80(F);P$0,H;AE	EQ,H;ag:A	K,80(F);C	H,F
A F,r0+16(FP)
Q(R)

TEXT ·Fn9821(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;t	·_consts+632(SB),(H,J);A(F)(H),H;A	H,(F)(J);C	·_consts+632(SB),H;A	c,(F)(H);t	·_consts+648(SB),(H,J);A(F)(H),H;A	H,(F)(J);C	·_consts+648(SB),H;A	c,(F)(H)
Q(R)

TEXT ·Fn9892(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$12,H,K;D	K,K;A(G)(K),L;P$0,L;Aj	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,48a;C	c,J;C	c,L;S	a2;a0:
Q(R)
a1:A	44a,N;I$4,N,J
A	l0+8(FP),H
C	K,L;a2:A	J,44a;A	L,40a;D	H,K;A(G)(K),K;I	K,J,K;D	K,K;A(G)(K),G;C	H,J;C	G,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9925(SB)
C	m+0(FP),F
A	40(F),G;O	G,a3;C	32(F),G;A	40a,K;I$1,K,K;C	48a,L;A(G)(L),N;P	K,N;Ah	a1;S	a0;a3:
Q(R)

TEXT ·Fn9897(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;d	G,J,G;P$65536,G;Ar	a3
C	F,m+0(FP)
C	32(F),G;d$32,J,K;A	K,80(F);I$4,H,K;D	K,K;A(G)(K),K;V	K,a2;A	96(F),L;d	L,J,L;d$32,L,L;P$65536,L;AL	a0;M Hp2(SB);S	a5;a0:
A	H,l0+8(FP)
d$64,J,J;A	J,80(F);I$4,K,J;D	J,J;A(G)(J),J;V	J,a1;A	K,52a;C	J,H;C F,8a;A H,16a;M ·Fn9897(SB)
C	m+0(FP),F
A	52a,K;a1:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	80(F),J;I$32,J,J;A	J,80(F)
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
A	80(J),G;I$32,G,G;A	G,80(J)
Q(R)
a3:M Hp2(SB);a4:AG$0;S	a4;a5:S	a5

TEXT ·Fn990(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;d$16,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C	32(F),G;A	48a,K;d$12,K,K;D	K,K;C$9066992,L;A	L,(G)(K);A	52a,J;D	J,K;C$8466720,L;A	L,(G)(K);C$2,H;C F,8a;U(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11006(SB)
C	m+0(FP),J
A	40(J),G;V	G,a1;a0:
Q(R)
a1:A	48a,F;A	F,80(J)
Q(R)

TEXT ·Fn9934(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
j(F),z;C$12,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),J
C	32(J),G;V	F,a0;d$4,F,K;D	K,K;Y(G)(K),K;AR$3,K;y	a0;C	G,88a;C	F,H;C$12,G;C	J,F;C	c,J;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	84a,F
C	m+0(FP),J
C	88a,G;a0:
A	l0+8(FP),H
V	H,a2;D	H,G;AR$7,H;AE	NE,K;I	G>>3,K,H;A	H,76a;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;V	F,a1;d$4,F,K;D	K,K;Y(G)(K),K;AR$3,K;y	a1;A	76a,H;V	H,a1;A	F,80a;C	G,96a;C	H,G;C	F,H;C	J,F;C	c,J;C F,8a;U(H,J),16a;A G,24a;M Hp172(SB);A	80a,F;C	96a,G;a1:A	84a,H;I$4,H,J;D	J,J;A	F,(G)(J);C	H,F
A	l0+8(FP),H
a2:D	F,J;A	H,(G)(J)
A F,r0+16(FP)
Q(R)

TEXT ·Fn9988(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
j(F),z;I$1,J,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;V	F,a1
A	l1+12(FP),H
V	H,a0;A	F,76a;C	G,80a;C	H,G;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;U(H,J),16a;A G,24a;M Hp144(SB);A	76a,F
A	l1+12(FP),H
C	80a,G;a0:I	H,F,H;D	H,H;j	c,(G)(H);a1:
A F,r0+16(FP)
Q(R)

DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40f5180000000000+0(SB)/8,$0x40f5180000000000
GLOBL ·gcf64_40f5180000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4096e00000000000+0(SB)/8,$0x4096e00000000000
GLOBL ·gcf64_4096e00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12754_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn12754(SB),F
C F,ret+0(FP)
Q
