//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp4 ·gcasmH4
#define Hp49 ·gcasmH49
#define Hp75 ·gcasmH75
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
#define F R4
#define G R3
#define H R5
#define I R1
#define J ADD
#define K R2
#define L R6
#define M NO_LOCAL_POINTERS
#define N CBNZW
#define O CALL
#define P R7
#define Q JMP
#define R CMPW
#define S STPW
#define T R8
#define U CBZW
#define V SUB
#define W R10
#define X MOVBU
#define Y R9
#define Z RET
#define c R30
#define d R11
#define f ZR
#define g WORD
#define j R12
#define k BNE
#define l R13
#define n MOVB
#define q LDP
#define r AND
#define s CMP
#define t R14
#define u BEQ
#define v R15
#define w CSEL
#define y R26
#define z R16
#define AA MOVHU
#define AB BHS
#define AC ORR
#define AD MOVH
#define AE R17
#define AF CSET
#define AG TBZ
#define AH FMOVD
#define AI CMNW
#define AJ EOR
#define AK TBNZ
#define AL BHI
#define AM UBFX
#define AN R20
#define AO R19
#define AP TSTW
#define AQ BGE
#define AR R27
#define AS HINT
#define AT BGT
#define AU CSETM
#define AV RORW
#define AW BLE
#define AY BLO
#define AZ BLS
#define Aa R22
#define Ac R21
#define Ad FMULD
#define Af LSL
#define Ag SBFX
#define Ah MVN
#define Aj R23
#define Ak FADDD
#define Al BLT
#define Am LSR
#define An R24
#define Aq MULW
#define Ar UBFIZ
#define As FCMPD
#define At FSUBD
#define Au MADDW
#define Av SBFIZ
#define Aw SDIVW
#define Ay MADD
TEXT ·Fn10000(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,72a;V$192,F,H;C	H,84a;C	H,80(E);V$160,F,H;D	H,H;C	I,(G)(H);V$156,F,H;D	H,H;C	K,(G)(H);V$160,F,K;A$8606821,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9949(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;C	E,80a;C	72a,F;V$144,F,K;A	E,I;A	G,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn14104(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),L;AI$1,E;u	a1;C	72a,P;V$120,P,T;D	T,T;C(L)(T),T;r$61440,T,T;R$16384,T;k	a0;A$1,E;Q	a4;a0:V$176,P,T;D	T,T;C	80a,Y;C	Y,(L)(T);V$176,P,H;A	G,E;A$8,I;A$3,K;A$9229618,G;A$8400957,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn9927(SB)
A	m+0(FP),E
C	40(E),L;N	L,a2;Q	a3;a1:C	84a,H;D	H,P;C	80a,T;C	T,(L)(P);A	G,E;A$8,I;A$10,K;A$9229396,G;A$8457163,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn9927(SB)
A	m+0(FP),E
C	40(E),L;U	L,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	E,G;A	f,E;a4:C	E,76a;A	G,E;C	80a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB);C	72a,K
A	m+0(FP),G
C	K,80(G);C	76a,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn10063(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	ad;a0:A	32(E),H;V$16,F,G;C	G,80(E);A	·_consts+760(SB),L;X(H)(L),L;AK$2,L,a1;A$2,I;Q	a9;a1:A	·_consts+768(SB),L;X(H)(L),L;AK$0,L,a2;A$2,I;Q	a9;a2:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,68a;J$28,I,L;D	L,L;C(H)(L),I;D	G,L;V$4,F,F;C	F,(H)(L);A$8391991,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a7;AI$1,E;k	a3;A	F,E;C	68a,F;Q	aa;a3:A	32(F),H;A	·_consts+776(SB),L;C(H)(L),L;N	L,a4;A	f,L;Q	a6;a4:J$4,L,P;D	P,P;C(H)(P),P;N	P,a5;A	f,L;Q	a6;a5:V$1,P,P;J$12,L,T;D	T,T;C(H)(T),T;J$8,L,L;D	L,L;C(H)(L),L;Au	L,T,P,L;a6:J$72,L,P;D	P,P;J$68,L,L;D	L,L;C	68a,T;V$4,T,Y;D	Y,Y;A	·_consts+784(SB),W;C(H)(W),W;J$36,W,W;D	W,W;C(H)(W),W;q	56(F),(d,j);C(H)(P),K;C(H)(L),G;C(H)(Y),H;s	j,W;AB	ac;J	W<<4,d,L;q(L),(E,y);A	Ty0(SB),I;s	I,E;k	ab;A(y),L;A	F,E;A$28082012,I;A	H,F;O(L)
A	m+0(FP),H
C	40(H),L;U	L,a8;a7:
Z(c)
a8:A	32(H),E
C	l1+12(FP),K
C	68a,F;A$3,I;A	E,G;A	H,E;A	G,H;a9:J$8,K,K;D	K,K;C	I,(H)(K);aa:C	F,80(E)
Z(c)
ab:A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn10177(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$144,I,G;D	G,G;C(K)(G),F;U	F,a2;J$4,F,H;D	H,H;C(K)(H),H;AK$6,H,a1;D	F,L;C(K)(L),P;V$1,P,T;C	T,(K)(L);R$1,P;k	a1
C	I,l0+8(FP)
A	G,48a;AG$7,H,a0;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),I
A	48a,G;Q	a1;a0:A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),I
A	48a,G;a1:C	f,(K)(G);a2:J$140,I,G;D	G,G;C(K)(G),I;U	I,a7;J$4,I,F;D	F,F;C(K)(F),F;AK$6,F,a6;D	I,H;C(K)(H),L;V$1,L,P;C	P,(K)(H);R$1,L;k	a6;A	G,48a;AG$7,F,a3;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	48a,G;Q	a6;a3:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:
Z(c)
a5:A	32(K),K;A	48a,G;a6:C	f,(K)(G);a7:
Z(c)

TEXT ·Fn10276(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	a9;a0:A	32(E),F;V$32,G,G;C	G,80(E);J$36,I,G;D	G,G;C(F)(G),F;U	F,a5
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	G,72a;N	K,a1;A	f,F;Q	a2;a1:A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;R$0,E;w	GT,E,f,K
A	m+0(FP),E
A	K,F;a2:C	F,68a;J$8,F,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;C	E,64a;A	32(K),F;D	E,H;A$757932348,L;C	L,(F)(H);C	68a,I;U	I,a3;A	F,80a;J$4,E,F;A	K,E
C	l1+12(FP),K
A	I,G;A	F,I;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	64a,E;C	68a,I
A	m+0(FP),K
A	80a,F;a3:J	I,E,H;J$7,H,L;D	L,L;n	f,(F)(L);J$4,H,L;A	·_consts+792(SB),P;X(F)(P),P;J$6,H,H;D	H,H;n	P,(F)(H);A	·_consts+800(SB),H;AA(F)(H),H;D	L,L;AD	H,(F)(L)
C	l0+8(FP),H
J$8,H,H;D	H,H;A	72a,L;C(F)(L),L;q	56(K),(P,T);C(F)(H),F;s	T,L;AB	a8;J	L<<4,P,H;q(H),(H,y);A	Ty2(SB),L;s	L,H;k	a7;J$7,I,G;A(y),H;A	F,I;A	E,F;A	K,E;A	F,K;O(H)
A	m+0(FP),E
C	40(E),F;N	F,a4;C	64a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a6;a4:
Z(c)
a5:A	E,K;a6:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a7:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn10453(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),I;C	I,64a;V$64,I,I;C	I,68a;C	I,80(E);A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),G;C	64a,F;V$12,F,H;D	H,H;A$9066992,L;C	L,(G)(H);V$16,F,H;D	H,H;A$8693309,L;C	L,(G)(H);V$16,F,K;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$9396249,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a0;C	64a,H;V$28,H,L;D	L,L;A$9396249,P;C	P,(F)(L);V$32,H,L;D	L,L;A$8741084,P;C	P,(F)(L);V$32,H,K;A	G,E;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;C	64a,F;V$44,F,H;D	H,H;A$9396249,L;C	L,(G)(H);V$48,F,H;D	H,H;A$8740912,L;C	L,(G)(H);V$48,F,K;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;Q	a1;a0:C	64a,H;V$60,H,H;D	H,H;A$9396249,L;C	L,(F)(H);C	68a,K;D	K,H;A$8741318,L;C	L,(F)(H);A	G,E;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;a1:A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),I
C	40(I),K;U	K,a3;a2:
Z(c)
a3:C	64a,E;C	E,80(I)
Z(c)

TEXT ·Fn10491(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$32,H,G;C	G,80(E);V$16,H,L;D	L,L;A	L,80a;A	f,(F)(L);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$8,H,P;C	P,(F)(L);V$28,H,L;D	L,L;V$16,H,H;C	H,(F)(L);A$8784366,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;AI$1,E;k	a0;C	76a,E;Q	a6;a0:A	32(F),G
C	l0+8(FP),H
J$16,H,H;D	H,H;C(G)(H),H;V$32,H,H;D	H,H;C(G)(H),H;U	H,a3;D	H,H;C(G)(H),H;U	H,a3;C	76a,E;V$8,E,I;D	I,I;C(G)(I),I;A	80a,K;C(G)(K),K;AG$3,K,a1;A$20,K;Q	a2;a1:A$24,K;a2:J	H,K,K;D	K,K;C(G)(K),K
C	l1+12(FP),H
J$8,H,L;D	L,L;A$4,P;C	P,(G)(L);D	H,H;AP	K,I;AF	NE,I;C	I,I;A	I,(G)(H);Q	a6;a3:A	F,E;A$8521288,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:
Z(c)
a5:C	76a,E;A	G,F;a6:C	E,80(F)
Z(c)

TEXT ·Fn10538(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;A	·_consts+808(SB),H;X(F)(H),F;C	F,72a;R$0,F;A$9,H;A$1,L;w	NE,H,L,H;J	K,H,H;U	G,a0;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a1;A	32(K),F;Q	a3;a0:A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(K),F;a3:R$0,E;A$8,H;w	NE,H,f,H;C	72a,L;R$0,L;w	NE,H,f,H;J	H,E,I
C	l1+12(FP),G
U	G,a4;C	E,76a;C	I,68a;A	F,80a;A	K,E
C	l0+8(FP),K
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	76a,E;C	68a,I
C	l1+12(FP),G
A	80a,F;C	72a,L;a4:U	L,a7;D	E,K;C	G,(F)(K);A	·_consts+816(SB),K;X(F)(K),K;R$1,K;k	a7;A	·_consts+824(SB),K;C(F)(K),K;U	K,a7
C	l2+16(FP),E
U	E,a5;A$86,E;Q	a6;a5:A$85,E;a6:D	K,G;C(F)(G),G;R	G,E;u	a7;J	E<<3,K,K;J$8,K,K;D	K,K;A(F)(K),G;J$1,G,G;A	G,(F)(K);a7:A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn10555(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),j;C	96(E),l;V	l,j,l;R$65536,l;AQ	a0;O Hp4(SB);Q	a8;a0:A	32(E),l;V$16,j,t;C	t,80(E);J$8,I,t;D	t,t;C(l)(t),v;J$76,v,z;D	z,z;J$72,v,AE;D	AE,AE;C(l)(AE),AE;V$2,j,AO;D	AO,AO;J$136,I,AN;D	AN,AN;J$88,I,Ac;D	Ac,Ac;J$788,I,Aa;D	Aa,Aa;J$864,I,Aj;D	Aj,Aj;C(l)(z),z;AD	K,(l)(AO);C(l)(Aj),AO;J$180,AO,AO;D	AO,AO;q	56(E),(Aj,An);C(l)(AN),P;C(l)(Ac),T;C(l)(Aa),Y;C(l)(AO),W;s	An,AE;AB	a7;J	AE<<4,Aj,l;q(l),(l,y);A	Ty3(SB),AE;s	AE,l;k	a6
A	E,m+0(FP)
C	I,l0+8(FP)
C	j,76a;A	t,96a;C	z,72a;A	AN,88a;A	Ac,80a;A(y),l;V$2,j,G;J$700,I,L;A$27,K;A$2,F;A	f,H;A	I,d;A	v,I;O(l)
A	m+0(FP),j
C	40(j),l;N	l,a1;N	E,a2;A	32(j),Y;q	56(j),(W,d);C	72a,l;A	96a,t;C(Y)(t),I;A	88a,t;C(Y)(t),L;A	80a,t;C(Y)(t),P;s	d,l;AB	a5;J	l<<4,W,Y;q(Y),(E,y);A	Ty4(SB),Y;s	Y,E;k	a4;A(y),Y
C	l0+8(FP),W
J$128,W,T;A	j,E;A$5,K;A	f,G;A$27,F;A$1,H;O(Y)
A	m+0(FP),Y
C	40(Y),W;U	W,a3;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	j,Y;a3:C	76a,I;C	I,80(Y)
C E,r0+16(FP)
Z(c)
a4:A	Y,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	l,E;A	AE,I;A	Ty1(SB),K;O	Tsig(SB);a7:A	AE,E;A	An,I;O	Tbnd(SB);a8:AS$0;Q	a8

TEXT ·Fn10561(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),j;C	96(E),l;V	l,j,l;R$65536,l;AQ	a0;O Hp4(SB);Q	a8;a0:A	32(E),l;V$16,j,t;C	t,80(E);J$8,I,t;D	t,t;C(l)(t),v;J$76,v,z;D	z,z;J$72,v,AE;D	AE,AE;C(l)(AE),AE;V$1,j,AO;D	AO,AO;J$136,I,AN;D	AN,AN;J$88,I,Ac;D	Ac,Ac;J$788,I,Aa;D	Aa,Aa;J$864,I,Aj;D	Aj,Aj;C(l)(z),z;n	K,(l)(AO);C(l)(Aj),AO;J$180,AO,AO;D	AO,AO;q	56(E),(Aj,An);C(l)(AN),P;C(l)(Ac),T;C(l)(Aa),Y;C(l)(AO),W;s	An,AE;AB	a7;J	AE<<4,Aj,l;q(l),(l,y);A	Ty3(SB),AE;s	AE,l;k	a6
A	E,m+0(FP)
C	I,l0+8(FP)
C	j,76a;A	t,96a;C	z,72a;A	AN,88a;A	Ac,80a;A(y),l;V$1,j,G;J$700,I,L;A$7,K;A$1,F;A	f,H;A	I,d;A	v,I;O(l)
A	m+0(FP),j
C	40(j),l;N	l,a1;N	E,a2;A	32(j),Y;q	56(j),(W,d);C	72a,l;A	96a,t;C(Y)(t),I;A	88a,t;C(Y)(t),L;A	80a,t;C(Y)(t),P;s	d,l;AB	a5;J	l<<4,W,Y;q(Y),(E,y);A	Ty4(SB),Y;s	Y,E;k	a4;A(y),Y
C	l0+8(FP),W
J$128,W,T;A	j,E;A$4,K;A	f,G;A$7,F;A$1,H;O(Y)
A	m+0(FP),Y
C	40(Y),W;U	W,a3;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	j,Y;a3:C	76a,I;C	I,80(Y)
C E,r0+16(FP)
Z(c)
a4:A	Y,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	l,E;A	AE,I;A	Ty1(SB),K;O	Tsig(SB);a7:A	AE,E;A	An,I;O	Tbnd(SB);a8:AS$0;Q	a8

TEXT ·Fn10603(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;J$788,I,G;D	G,G;C(K)(G),G;C	G,80a;C	80(E),F;C	F,72a;V$48,F,F;C	F,88a;C	F,80(E);D	G,G;A	G,96a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),H
C	l1+12(FP),L
J$8,L,P;D	P,P;A$775,T;C	T,(H)(P);D	L,P;C	E,(H)(P);A	96a,P;C(H)(P),T;U	T,a0;A	f,E;A	f,I;Q	a2;a0:C	72a,E;C	E,80(K)
Z(c)
a1:C	84a,T;J$8,T,T;A	E,K;A	T,E;A	L,I;a2:C	E,84a;C	I,76a;C	80a,L;J	L,E,L;J$8,L,L;D	L,L;A(H)(L),L;C	88a,F;D	F,P;A	L,(H)(P);C	72a,H;V$32,H,I;C	I,92a;A	K,E;A$25,K;A$8442292,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11088(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H;q	·_consts+832(SB),(L,P);C	84a,T;J	T,L,L;D	L,L;C(H)(L),K;J	T,P,L;D	L,L;C(H)(L),G
C	l1+12(FP),I
C	92a,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H;C	76a,L;J$1,L,L;A	96a,P;C(H)(P),T;R	L,T;AL	a1;A	E,K;Q	a0;a3:
Z(c)

TEXT ·Fn10637(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$724,I,F;D	F,F;C(G)(F),F;D	F,H;C(G)(H),H;AC	H,K,K;J$4,I,H;D	H,H;D	I,I;A$696965,L;AC	K,L,L;C(G)(H),H;C(G)(I),I;U	I,a0;J$8,I,I;D	I,I;C(G)(I),I;J$8,I,I;D	I,I;X(G)(I),I;r$1,I,I;A$696997,P;AC	K,P,K;R$0,I;w	NE,K,L,L;a0:U	H,a2;D	H,I;C(G)(I),I;J$24,I,K;D	K,K;C(G)(K),K;N	K,a1;J$28,I,K;D	K,K;C(G)(K),K;N	K,a1;J$32,I,K;D	K,K;C(G)(K),K;N	K,a1;J$36,I,K;D	K,K;C(G)(K),K;N	K,a1;J$40,I,I;D	I,I;C(G)(I),I;U	I,a2;a1:AC$2048,L,L;a2:J$24,F,I;D	I,I;C(G)(I),I;U	I,a3;J$24,I,I;D	I,I;C(G)(I),I;AC$1048576,L,K;R$0,I;w	NE,K,L,L;a3:A	L,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn10660(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	ac;a0:A	32(E),H;V$32,F,F;C	F,80(E);A	·_consts+848(SB),F;D	I,L;C(H)(F),F;C(H)(L),P;U	P,a4;J$4,I,P;D	P,P;A	·_consts+856(SB),T;C(H)(T),T;q	56(E),(Y,W);X(H)(P),G;s	W,T;AB	ab;J	T<<4,Y,H;q(H),(H,y);A	Ty5(SB),T;s	T,H;k	aa
A	E,m+0(FP)
C	I,l0+8(FP)
A	L,48a;A	P,40a;A(y),H;Af$2,F,F;J$12,F,K;A$1,I;O(H)
A	m+0(FP),F
C	40(F),H;N	H,a2;N	E,a1;A	F,E;Q	a4;a1:A	32(F),G;A	40a,H;X(G)(H),H;J$4,E,L;D	L,L;n	H,(G)(L)
C	l0+8(FP),H
J$8,H,H;D	H,H;C(G)(H),H;J$8,E,L;D	L,L;C	H,(G)(L);A	48a,H;C(G)(H),I;J$864,I,H;D	H,H;C(G)(H),H;J$164,H,H;D	H,H;C(G)(H),G;q	56(F),(H,P);s	P,G;AB	a9;J	G<<4,H,G;q(G),(G,y);A	Ty6(SB),H;s	H,G;k	a8;C	E,36a;A	L,48a;A(y),K;A	F,E;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),G;C	36a,I;D	I,F;C	E,(G)(F);N	E,a5;A	48a,F;C(G)(F),F;J$8,F,F;D	F,F;C(G)(F),G;q	56(K),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(E,y);A	Ty7(SB),G;s	G,E;k	a6;A(y),G;A	K,E;O(G)
A	m+0(FP),K
C	40(K),G;U	G,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	K,E;a4:A	E,K;A	f,I;a5:C	80(K),G;J$32,G,G;C	G,80(K);A	I,E
C E,r0+16(FP)
Z(c)
a6:A	G,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	H,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:AS$0;Q	ac

TEXT ·Fn10663(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:A	32(E),H;V$32,F,F;C	F,80(E);q	·_consts+848(SB),(F,L);C(H)(L),L;q	56(E),(P,T);C(H)(F),F;s	T,L;AB	a9;J	L<<4,P,H;q(H),(H,y);A	Ty5(SB),L;s	L,H;k	a8
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
Af$2,F,H;J$12,H,H;r$-8,H,H;C	H,76a;A(y),L;J	F<<2,H,F;J$128,F,K;A	I,G;A$1,I;O(L)
A	m+0(FP),F
C	40(F),H;N	H,a1;U	E,a3;A	32(F),G;J$4,E,H;D	H,H
C	l0+8(FP),L
n	L,(G)(H);C	76a,H;J	E,H,H;J$53,H,P;D	P,P;n	L,(G)(P);D	E,L;C	H,(G)(L);A	·_consts+864(SB),P;C(G)(P),G;q	56(F),(P,T);s	T,G;AB	a7;J	G<<4,P,G;q(G),(G,y);A	Ty8(SB),I;s	I,G;k	a6;C	E,84a;C	H,80a;A	L,88a;A(y),I;A	F,E;O(I)
A	m+0(FP),I
C	40(I),K;N	K,a1;A	32(I),F;A	F,96a;C	80a,F;J$56,F,F;A	E,K;A$72,G;A	I,E;A	F,I;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	88a,F;A	96a,H;C(H)(F),F;J$56,F,F;D	F,F;C(H)(F),F
A	m+0(FP),E
q	56(E),(H,L);s	L,F;AB	a5;J	F<<4,H,F;q(F),(F,y);A	Ty2(SB),I;s	I,F;k	a4;A(y),F;C	84a,I
C	l1+12(FP),K
C	l2+16(FP),G
O(F)
A	m+0(FP),F
C	40(F),H;U	H,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:C	84a,E;a3:C	80(F),I;J$32,I,I;C	I,80(F)
C E,r0+24(FP)
Z(c)
a4:A	F,E;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:AS$0;Q	aa

TEXT ·Fn10758(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;AQ	a0;O Hp4(SB);Q	ab;a0:V$32,G,G;C	G,80(E);U	I,a2;D	I,G;C(H)(G),G;U	G,a2
A	E,m+0(FP)
J$44,G,F;D	F,F;C(H)(F),L;U	L,a1
C	I,l0+8(FP)
A	F,64a;J$36,G,G;D	G,G;C(H)(G),P;U	P,a6;A	G,56a;A	f,K;A	f,L;Q	aa;a1:J$4,I,G;D	G,G;C(H)(G),G;J$164,G,G;D	G,G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a5;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a4;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a3;A	K,E;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:
Z(c)
a4:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:J$4,I,G;D	G,G;C(H)(G),G;J$136,G,G;D	G,G;C(H)(G),G;q	56(E),(H,P);s	P,G;AB	a8;J	G<<4,H,G;q(G),(G,y);A	Ty9(SB),H;s	H,G;k	a7;A(y),G;A	L,K;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),H;A	64a,G;C	f,(H)(G)
C	l0+8(FP),I
Q	a1;a7:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	52a,P;J$24,P,K;A	G,H;A	F,L;A	64a,F;aa:C	K,52a;C	L,48a;C(H)(F),G;J	G,K,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),G;C	48a,F;J$1,F,F;A	56a,H;C(G)(H),L;R	F,L;AL	a9;A	64a,F;C(G)(F),L
C	l0+8(FP),I
A	G,H;Q	a6;ab:Q	ab

TEXT ·Fn10914(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;D	K,P;A	P,112a;C	I,(L)(P);C	80(E),P;C	P,96a;V$16,P,T;C	T,80(E);V$4,P,P;D	P,P;A	P,104a;C	f,(L)(P);J$20,I,I;A$65705,G;A	K,F;A	f,H;A$9137603,K;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11241(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;N	E,a0;A	f,I;Q	a8;a0:C	E,100a;C	96a,H;V$4,H,G;A	E,I;A$-1073741824,K;A$8,F;A	L,E;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11115(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a6;AI$1,E;u	a1;A	32(H),I;A	104a,K;C(I)(K),I;A	H,L;Q	a8;a1:A	H,E;C	100a,I;A$3,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11207(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a6
C	l1+12(FP),I
N	I,a2;A	E,L;A	f,I;Q	a8;a2:A	32(E),K;A	112a,G;C(K)(G),I;N	I,a3;A	E,L;A	f,I;Q	a8;a3:J$4,I,G;D	G,G;X(K)(G),G;AG$6,G,a4;A	E,L;A	f,I;Q	a8;a4:D	I,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;u	a5;A	E,L;A	f,I;Q	a8;a5:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	K,L;A	f,I;a8:C	96a,K;C	K,80(L);A	I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn10993(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$28,I,F;D	F,F;C(G)(F),F;N	F,a3;A	·_consts+872(SB),F;C(G)(F),F;U	F,a2;J$24,F,H;D	H,H;C(G)(H),H;N	H,a0;A	·_consts+488(SB),E;C(G)(E),E;A$6,I;Q	a1;a0:
C	K,l1+12(FP)
C	H,76a;J$16,F,K;D	K,K;J$28,H,F;r$-8,F,I;C(G)(K),K;C	K,68a;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;C	E,72a;A	32(K),F;A	F,80a;J$16,E,H;D	H,H;C	76a,G;C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);J$20,E,I;A	K,E;C	68a,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	72a,E;C	76a,F;J	F,E,F;J$20,F,F;D	F,F;A	80a,G;n	f,(G)(F)
C	l1+12(FP),K
A$262,I;a1:J$8,K,F;D	F,F;C	I,(G)(F);D	K,I;C	E,(G)(I)
Z(c)
a2:J$8,K,E;D	E,E;A$2,I;C	I,(G)(E)
Z(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn11157(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;A$1,I;A$40,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;C	E,84a;A	32(G),H;J$24,E,L;D	L,L;C	f,(H)(L);J$8,E,L;D	L,L
C	l0+8(FP),P
C	P,(H)(L);J$4,E,L;D	L,L
C	l1+12(FP),T
C	T,(H)(L);R$4,P;A$9140529,H;A$9140521,L;w	EQ,H,L,H;R$1,P;A$9137603,L;w	EQ,L,H,F;C	F,76a;A$23672896,I;A	E,K;A	G,E;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11205(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a0;C	E,80a;A	32(H),I;J$100,E,K;D	K,K;C(I)(K),G;AC$2,G,G;C	G,(I)(K);A	H,E;A E,8a;O ·gcasmFwdFn11435(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a0;A	32(I),H;J$8,E,L;D	L,L
C	l0+8(FP),P
C	P,(H)(L);J$4,E,L;D	L,L;C	f,(H)(L);A	·_consts+488(SB),L;C(H)(L),L;D	E,P;C	L,(H)(P);A	E,K;A	f,G;C	76a,F;A	I,E;A$23672860,I;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11205(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;U	L,a1;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	32(H),I;C	84a,K;D	K,K;C	E,(I)(K);J$100,E,K;D	K,K;C(I)(K),G;AC$2,G,F;C	F,(I)(K);J$156,E,F;D	F,F;C	80a,H;C	H,(I)(F);J$80,E,F;D	F,F;AA(I)(F),L;AC$16,L,L;AD	L,(I)(F);A$130,F;AC	F,G,G;C	G,(I)(K);A	H,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn11159(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;D	I,F;X(G)(F),G;V$97,G,F;R$2,F;AT	a1;R$97,G;k	a0;A$4097,G;Q	a4;a0:R$99,G;k	a6;A$4096,G;Q	a4;a1:R$114,G;k	a2;A	f,G;A$1,F;Q	a5;a2:R$119,G;k	a3;A$36864,G;Q	a4;a3:R$120,G;k	a6;A$20480,G;a4:A	f,F;a5:
A	E,m+0(FP)
C	I,l0+8(FP)
C	F,80a;C	G,84a;A$43,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E;C	E,72a;C	84a,G;AC$268435456,G,G;C	G,76a
A	m+0(FP),G
A	32(G),F;D	E,H;X(F)(H),F;n	F,71a;A	G,E
C	l0+8(FP),I
A$110,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E;X	71a,G
A	m+0(FP),F
A	32(F),F;D	E,H;X(F)(H),H
C	l1+12(FP),L
D	L,L;C	84a,P;A$335544320,T;AC	T,P,P;C	80a,T;R$0,T;A$67108864,T;C	76a,Y;w	NE,T,Y,T;R$43,G;C	72a,G;w	EQ,G,f,G;R$0,G;w	NE,P,T,G;AC$4,G,P;R$110,H;w	EQ,E,f,H;R$0,H;w	NE,P,G,G;C	G,(F)(L);A	f,E;Q	a7;a6:A$-1,E;a7:
C E,r0+16(FP)
Z(c)

TEXT ·Fn1126(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$662,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;AC$32,F,F;V$97,F,F;r$255,F,F;R$26,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn1128(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$664,G;A$1,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$48,F,F;r$255,F,F;R$10,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn1129(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$665,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$97,F,F;r$255,F,F;R$26,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn1130(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$666,G;A$1,F;A	F,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$33,F,F;r$255,F,F;R$94,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn1131(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$667,G;A$1,F;A	F,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$32,F,F;r$255,F,F;R$95,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn1133(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$669,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$9,F,H;R$5,H;AF	HS,H;R$32,F;AF	NE,F;AP	F,H;k	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn11338(SB),$144-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;Al	a0;A	32(E),L;V$32,H,H;C	H,80(E);J	F<<2,I,H;D	H,H;C(L)(H),P;AI$1,P;k	a2;J$8,G,P;D	P,P;C(L)(P),T;A$-2,Y;C	Y,(L)(H);Af$6,F,W;V	F<<3,W,W;J	T,W,T;J$16,T,W;D	W,W;C(L)(W),d;U	d,a3
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	H,128a;A	P,120a;C	T,92a;A	W,112a;A	f,F;A	f,d;Q	a5;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:D	K,I;C(L)(I),K;J$1,K,G;C	G,(L)(I);C	K,(L)(H);Q	a2;a4:J$4,F,F;a5:D	T,j;C(L)(j),j;J	F,j,j;D	j,j;C	80(E),l;C	96(E),t;V	t,l,t;C(L)(j),j;R$65536,t;Al	a7;V$32,l,l;C	l,80(E);J	j<<2,I,l;D	l,l;C(L)(l),t;AI$1,t;k	a6;C(L)(P),t;C	Y,(L)(l);Af$6,j,v;V	j<<3,v,j;J	j,t,j;J$16,j,t;D	t,t;C(L)(t),v;U	v,ab;C	F,88a;A	l,104a;C	j,84a;A	t,96a;C	d,76a;A	f,v;A	f,z;Q	aa;a6:C	80(E),j;J$32,j,j;C	j,80(E);J$1,d,d;C(L)(W),j;R	d,j;AL	a4;Q	a3;a7:O Hp4(SB);a8:AS$0;Q	a8;a9:C	80a,T;J$4,T,v
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	84a,j;A	L,z;A	H,L;aa:C	v,80a;C	z,72a;D	j,H;C(L)(H),H;J	v,H,H;D	H,H;C(L)(H),F;A E,8a;S(I,K),16a;S(G,F),24a;O ·Fn11338(SB)
A	m+0(FP),E
A	32(E),H;C	72a,L;J$1,L,L;A	96a,P;C(H)(P),T;R	L,T;AL	a9
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	88a,F;A	120a,P;C	92a,T;A$-2,Y;A	112a,W;C	76a,d;A	104a,l;A	H,L;A	128a,H;ab:D	K,j;C(L)(j),t;J$1,t,v;C	v,(L)(j);C	t,(L)(l);Q	a6

TEXT ·Fn1134(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a2;J$56,I,P;D	P,P;X(L)(P),P;R$6,P;k	a1;J$48,I,E;D	E,E;C(L)(E),E;J$16,E,I;D	I,I;C(L)(I),I;U	I,a0;J$20,E,G;Q	a5;a0:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)
a1:J$48,I,I;A$670,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3
Z(c)
a2:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:
Z(c)
a4:
Z(c)
a5:D	G,F;X(L)(F),F;V$65,F,F;r$255,F,F;R$26,F;AB	a6;J$1,G,G;J	I,E,F;J$20,F,F;R	G,F;AL	a5;J$8,K,E;D	E,E;A$3,I;C	I,(L)(E)
Z(c)
a6:J$8,K,E;D	E,E;A$2,I;C	I,(L)(E)
Z(c)

TEXT ·Fn11488(SB),$96-12
M
A m+0(FP),E
A	32(E),K;A	·_consts+688(SB),G;C(K)(G),I;D	I,G;C(K)(G),F;U	F,a0;J$232,I,F;D	F,F;J$228,I,H;D	H,H;J$224,I,L;D	L,L;J$216,I,P;D	P,P;J$220,I,T;D	T,T;C(K)(F),F;C(K)(H),H;C(K)(L),L;C(K)(P),P;C(K)(T),T;Q	a1;a0:A	f,P;A	f,T;A	f,L;A	f,H;A	f,F;a1:
A	E,m+0(FP)
C	I,76a;A	G,80a;C	P,64a;C	T,72a;C	H,60a;C	F,56a;C	L,68a;C	f,(K)(G);A E,8a;C I,16a;O ·gcasmFwdFn11416(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),I;C	68a,K;U	K,a2;C	72a,G;C	64a,F;Q	a4;a2:C	72a,G;U	G,a3;C	64a,F;Q	a4;a3:C	64a,F;N	F,a4;A	f,K;Q	a5;a4:C	76a,H;J$232,H,L;D	L,L;C	56a,P;C	P,(I)(L);J$228,H,L;D	L,L;C	60a,P;C	P,(I)(L);J$224,H,L;D	L,L;C	K,(I)(L);J$220,H,K;D	K,K;C	G,(I)(K);J$216,H,K;D	K,K;C	F,(I)(K);A$1,K;a5:A	80a,G;C	K,(I)(G)
C E,r0+8(FP)
Z(c)
a6:A	f,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn11575(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),K;C	80(E),F;C	F,76a;V$16,F,H;C	H,80a;C	H,80(E);V$8,F,F;D	F,F;A$1,H;C	H,(K)(F);J$28,G,K;r$-8,K,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a1;C	E,84a;A	32(K),H;J$16,E,L;D	L,L
C	l2+16(FP),G
C	G,(H)(L);J$8,E,L;D	L,L;A	f,(H)(L);D	E,L;A	L,88a;A$94489280513,P;A	P,(H)(L);U	G,a0;A	H,96a;J$20,E,I;A	K,E
C	l1+12(FP),K
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	84a,E
A	m+0(FP),K
C	l2+16(FP),G
A	96a,H;A	88a,L;a0:J	G,E,P;J$20,P,P;D	P,P;n	f,(H)(P)
C	l0+8(FP),P
D	P,P;C(H)(P),I;J$20,I,P;D	P,P;C(H)(P),P;J$24,P,P;D	P,P;C(H)(P),H;q	56(K),(P,T);s	T,H;AB	a5;J	H<<4,P,H;q(H),(H,y);A	Ty0(SB),P;s	P,H;k	a4;A(y),H;C	80a,G;A	f,F;A	E,L;A	K,E;A	L,K;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a1;A	32(E),K;C	84a,I;J$4,I,G;D	G,G;X(K)(G),G;AK$6,G,a3;A	88a,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;k	a3;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:
Z(c)
a2:A	K,E;a3:C	76a,I;C	I,80(E)
Z(c)
a4:A	H,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);AS$0

TEXT ·Fn11621(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),K;C	K,68a;V$16,K,K;C	K,76a;C	K,80(E);J$28,G,K;r$-8,K,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	32(K),F;J$16,E,H;D	H,H
C	l2+16(FP),G
C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);U	G,a0;C	E,72a;A	F,80a;J$20,E,I;A	K,E
C	l1+12(FP),K
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	72a,E
A	m+0(FP),K
C	l2+16(FP),G
A	80a,F;a0:J	G,E,H;J$20,H,H;D	H,H;n	f,(F)(H);C	68a,H;V$8,H,L;D	L,L;A$262,P;C	P,(F)(L);C	76a,L;D	L,P;C	E,(F)(P);A	·_consts+880(SB),P;C(F)(P),P;J$32,P,P;D	P,P;C(F)(P),P;N	P,a1;A	f,F;Q	a3;a1:J$12,P,P;D	P,P;C(F)(P),P;N	P,a2;A	f,F;Q	a3;a2:J$4,P,P;D	P,P;C(F)(P),F;AM$31,F,$1,F;a3:A	K,E
C	l0+8(FP),I
A	L,K;A	F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11612(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a5;a4:
Z(c)
a5:C	68a,E;C	E,80(F)
Z(c)

TEXT ·Fn11633(SB),$96-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;A	·_consts+888(SB),G;J$28,F,F;r$-8,F,F;C(K)(G),H;C	H,64a;C	I,(K)(G);A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a1;C	E,68a;A	32(K),F;J$16,E,H;D	H,H
C	l3+20(FP),G
C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A	H,72a;A$94489280513,L;A	L,(F)(H);U	G,a0;A	F,80a;J$20,E,I;A	K,E
C	l2+16(FP),K
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	68a,E
A	m+0(FP),K
C	l3+20(FP),G
A	80a,F;A	72a,H;a0:J	G,E,L;J$20,L,L;D	L,L;n	f,(F)(L)
C	l1+12(FP),I
J$20,I,L;D	L,L;C(F)(L),L;J$44,L,L;D	L,L;C(F)(L),F;q	56(K),(L,P);s	P,F;AB	a5;J	F<<4,L,F;q(F),(F,y);A	Ty2(SB),L;s	L,F;k	a4;A(y),F;A	f,G;A	E,H;A	K,E;A	H,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;C	68a,I;J$4,I,G;D	G,G;X(K)(G),G;AK$6,G,a3;A	72a,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;k	a3;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:
Z(c)
a2:A	32(K),K;a3:A	·_consts+888(SB),E;C	64a,I;C	I,(K)(E)
Z(c)
a4:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);AS$0

TEXT ·Fn11707(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$20,I,F;D	F,F;C(G)(F),F;U	F,a0;J$16,I,I;D	I,I;C(G)(I),I;Af$4,F,F;Q	a3;a0:A	f,E;a1:
C E,r0+16(FP)
Z(c)
a2:V$16,F,F;J$16,I,I;a3:J$8,I,H;D	H,H;X(G)(H),H;U	H,a9;D	I,H;C(G)(H),H;R	H,K;u	a9;J$20,H,L;D	L,L;C(G)(L),L;J$20,K,P;D	P,P;C(G)(P),P;R	L,P;k	a9;J$4,H,H;D	H,H;C(G)(H),H;J$4,K,L;D	L,L;C(G)(L),L;R	H,L;u	aa;J$16,H,P;D	P,P;C(G)(P),P;J$16,L,T;D	T,T;C(G)(T),T;R	P,T;k	a9;N	P,a4;A	f,H;Q	a8;a4:J$20,H,H;J$20,L,L;Q	a6;a5:V$1,P,P;J$1,H,H;J$1,L,L;a6:D	H,T;X(G)(T),T;D	L,Y;X(G)(Y),Y;R	T,Y;k	a7;R$1,P;k	a5;A	f,H;Q	a8;a7:V	Y,T,H;a8:U	H,ab;a9:R$16,F;k	a2;Q	a0;aa:A$1,E;Q	a1;ab:A$1,E;Q	a1

TEXT ·Fn11971(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,68a;V$32,F,H;C	H,76a;C	H,80(E);A	·_consts+896(SB),H;C(G)(H),G;V$16,F,F;R$0,I;w	NE,I,G,K;C	K,72a;A	F,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),H
C	l1+12(FP),I
U	I,a0;C	76a,F;D	F,L;C	I,(H)(L);J$4,I,L;D	L,L;C(H)(L),L;r$64,L,L;C	68a,P;V$24,P,T;D	T,T;V$16,P,P;D	P,P;R$0,L;A$6,L;A$262,Y;w	NE,L,Y,L;C	L,(H)(T);C(H)(P),K;A	·_consts+720(SB),L;C(H)(L),L;J$112,L,L;D	L,L;C(H)(L),G;C	72a,I;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11630(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),H;a0:
A	l2+16(FP),I
CBZ	I,a1;C	68a,L;V$24,L,P;D	P,P;A$4,T;C	T,(H)(P);C	76a,F;D	F,P;A	I,(H)(P);V$16,L,L;D	L,L;C(H)(L),K;A	·_consts+720(SB),L;C(H)(L),L;J$108,L,L;D	L,L;C(H)(L),G;C	72a,I;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11630(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),H;a1:C	68a,K;V$16,K,K;D	K,K;A	K,80a;C(H)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn11965(SB)
A	m+0(FP),K
C	40(K),G;U	G,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	32(K),I;A	80a,G;C(I)(G),E;C	68a,I;C	I,80(K)
C E,r0+24(FP)
Z(c)

TEXT ·Fn12016(SB),$16-12
M
A m+0(FP),E
A	32(E),I;A	·_consts+904(SB),K;A(I)(K),E;CMN$1,E;k	a0;A	·_consts+880(SB),K;C(I)(K),K;N	K,a2;A	f,E;Q	a1;a0:
C E,r0+8(FP)
Z(c)
a1:
C E,r0+8(FP)
Z(c)
a2:J$12,K,G;D	G,G;C(I)(G),G;U	G,a3;D	G,F;X(I)(F),F;R$1,F;k	a4;a3:J$32,K,K;D	K,K;C(I)(K),K;N	K,a2;Q	a8;a4:D	K,K;C(I)(K),K;U	K,a7;A	·_consts+192(SB),G;C(I)(G),G;U	G,a5;J$24,K,G;D	G,G;X(I)(G),G;R$149,G;k	a5;J$20,K,G;D	G,G;C(I)(G),G;N	G,a5;A	·_consts+912(SB),G;C(I)(G),G;N	G,a6;a5:J$20,K,K;D	K,K;C(I)(K),E;Q	a1;a6:J$20,G,K;D	K,K;C(I)(K),E
C E,r0+8(FP)
Z(c)
a7:J$68,G,K;D	K,K;C(I)(K),K;J$20,K,K;D	K,K;C(I)(K),E
C E,r0+8(FP)
Z(c)
a8:A	f,E;Q	a1

TEXT ·Fn12071(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$16,H,L;C	L,84a;C	L,80(E);J$24,I,L;D	L,L;C(F)(L),I;V$4,H,G;A	f,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn12068(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;AI$1,E;u	a5;A	32(F),H
C	l0+8(FP),L
J$12,L,L;D	L,L;C(H)(L),L;C	84a,G;D	G,P
C	l1+12(FP),T
C	T,(H)(P);C	76a,P;V$4,P,T;D	T,T;C(H)(T),T;C	T,80a;V$12,P,P;D	P,P;C	T,(H)(P);r$-256,L,H;A$2147483392,L;R	L,H;A$16384,H;A$8192,L;w	EQ,H,L,I;A	F,E;A$9198612,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),K;C	80a,I;J$4,I,G;D	G,G;C(K)(G),G;AG$6,G,a0;A	E,F;Q	a5;a0:D	I,F;C(K)(F),H;V$1,H,L;C	L,(K)(F);R$1,H;u	a1;A	E,F;Q	a5;a1:AG$7,G,a2;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),F
Q	a5;a2:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a4;a3:
Z(c)
a4:A	K,F;a5:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn1224(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),P;C	80(E),T;C	T,100a;V$16,T,L;C	L,80(E);J$28,I,Y;D	Y,Y;C(P)(Y),Y;U	Y,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;U	K,a5;Q	a1;a0:
C	K,l1+12(FP)
A	·_consts+96(SB),T;C(P)(T),T;J$16,I,Y;D	Y,Y;C(P)(Y),K;A	T,I;A$8939413,G;A$4,F;A$1,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn11640(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;U	T,a2;a1:
Z(c)
a2:A	32(P),I;J$8,E,K;D	K,K;C(I)(K),K;AP$65280,K;u	a4;r$255,K,K;R$10,K;k	a3;D	E,E;C(I)(E),E;J$17,E,K;D	K,K;X(I)(K),K;J$8,E,E;U	K,a4;a3:D	E,K;C(I)(K),K;D	K,K;C(I)(K),G;J$1,G,G;C	G,(I)(K);a4:D	E,K;A(I)(K),K;J$8,E,E;D	E,E;C(I)(E),E
C	l1+12(FP),G
J$8,G,F;D	F,F;C	E,(I)(F);D	G,E;A	K,(I)(E);A	P,I;a5:C	100a,E;C	E,80(I)
Z(c)

TEXT ·Fn1225(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),P;C	80(E),T;C	T,100a;V$16,T,L;C	L,80(E);J$28,I,Y;D	Y,Y;C(P)(Y),Y;U	Y,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;U	K,a5;Q	a1;a0:
C	K,l1+12(FP)
A	·_consts+96(SB),T;C(P)(T),T;J$16,I,Y;D	Y,Y;C(P)(Y),K;A	T,I;A$8931317,G;A$4,F;A$1,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn11640(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;U	T,a2;a1:
Z(c)
a2:A	32(P),I;J$8,E,K;D	K,K;C(I)(K),K;AP$65280,K;u	a4;r$255,K,K;R$10,K;k	a3;D	E,E;C(I)(E),E;J$17,E,K;D	K,K;X(I)(K),K;J$8,E,E;U	K,a4;a3:D	E,K;C(I)(K),K;D	K,K;C(I)(K),G;J$1,G,G;C	G,(I)(K);a4:D	E,K;A(I)(K),K;J$8,E,E;D	E,E;C(I)(E),E
C	l1+12(FP),G
J$8,G,F;D	F,F;C	E,(I)(F);D	G,E;A	K,(I)(E);A	P,I;a5:C	100a,E;C	E,80(I)
Z(c)

TEXT ·Fn1226(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),P;C	80(E),T;C	T,100a;V$16,T,L;C	L,80(E);J$28,I,Y;D	Y,Y;C(P)(Y),Y;U	Y,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;U	K,a5;Q	a1;a0:
C	K,l1+12(FP)
A	·_consts+96(SB),T;C(P)(T),T;J$16,I,Y;D	Y,Y;C(P)(Y),K;A	T,I;A$8933533,G;A$8,F;A$1,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn11640(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;U	T,a2;a1:
Z(c)
a2:A	32(P),I;J$8,E,K;D	K,K;C(I)(K),K;AP$65280,K;u	a4;r$255,K,K;R$10,K;k	a3;D	E,E;C(I)(E),E;J$17,E,K;D	K,K;X(I)(K),K;J$8,E,E;U	K,a4;a3:D	E,K;C(I)(K),K;D	K,K;C(I)(K),G;J$1,G,G;C	G,(I)(K);a4:D	E,K;A(I)(K),K;J$8,E,E;D	E,E;C(I)(E),E
C	l1+12(FP),G
J$8,G,F;D	F,F;C	E,(I)(F);D	G,E;A	K,(I)(E);A	P,I;a5:C	100a,E;C	E,80(I)
Z(c)

TEXT ·Fn12377(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$12,K,F;D	F,F;C(G)(F),F;J$4,K,H;D	H,H;C(G)(H),H;J	I,H,H;J$8,H,L;D	L,L;X(G)(L),P;J	I,F,F;U	P,a4;C(G)(L),I;AP$65280,I;k	a0;A	H,I;Q	a3;a0:r$255,I,I;R$10,I;k	a1;D	H,I;C(G)(I),I;J$17,I,H;D	H,H;X(G)(H),H;J$8,I,I;U	H,a3;Q	a2;a1:A	H,I;a2:D	I,L;C(G)(L),L;D	L,L;C(G)(L),P;J$1,P,P;C	P,(G)(L);a3:D	I,H;A(G)(H),H;J$8,I,I;D	I,I;C(G)(I),I;J$8,F,L;D	L,L;C	I,(G)(L);D	F,I;A	H,(G)(I);Q	a5;a4:
A	E,m+0(FP)
C	F,44a;D	I,F;A	F,48a;C	K,(G)(F);A E,8a;C I,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),I;C	44a,G;J$8,G,G;D	G,G;A$1,F;C	F,(I)(G);A	48a,G;C(I)(G),K;a5:J$28,K,E
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12404(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$4,K,F;D	F,F;C(G)(F),F;J	I,F,F;J$8,F,H;D	H,H;X(G)(H),H;R$12,H;k	a0;D	F,L;C(G)(L),F;J$8,F,L;D	L,L;X(G)(L),H;a0:r$255,H,H;R$4,H;k	a3;D	F,H;A(G)(H),L;J$1,L,P;s	P,L;AW	a1;J$8,F,F;D	F,F;A$5,L;C	L,(G)(F);A$4890909195324358656,P;Q	a2;a1:J$8,F,F;D	F,F;C(G)(F),F;A	F,L;a2:A	P,(G)(H);J$12,K,F;D	F,F;C(G)(F),F;J	I,F,I;J$8,I,F;D	F,F;C	L,(G)(F);Am$32,P,F;J$4,I,H;D	H,H;C	F,(G)(H);D	I,I;C	P,(G)(I);J$28,K,E
C E,r0+16(FP)
Z(c)
a3:
A	E,m+0(FP)
A E,8a;S(I,K),16a;O ·gcasmFwdFn12403(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a4;A	f,E
C E,r0+16(FP)
Z(c)
a4:
C E,r0+16(FP)
Z(c)

TEXT ·Fn1248(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),H;J$12,I,L;D	L,L;J$40,I,P;D	P,P;J$8,I,T;D	T,T;C(H)(T),T;C	T,80a;C(H)(L),L;C	L,84a;C(H)(P),H;R$1,T;u	a0;C	H,76a;A	L,I;A$10,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11214(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a4;N	E,a3;A	H,E
C	l0+8(FP),I
C	76a,H;C	84a,L;C	80a,T;a0:AG$5,H,a1;A$48,I;A E,8a;C I,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;C	80a,F;R$1,F;N	G,a4;A	32(K),I;Q	a2;a1:A E,8a;O ·gcasmFwdFn11439(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;C	80a,G;R$1,G;N	K,a4;A	32(I),I;a2:AF	EQ,K;J$8,E,G;D	G,G;A	f,(I)(G);J$40,E,F;D	F,F;A	f,(I)(F);J$32,E,F;D	F,F;A	f,(I)(F);J$24,E,F;D	F,F;A	f,(I)(F);J$16,E,F;D	F,F;A	f,(I)(F);D	E,F;A	f,(I)(F);J$12,E,F;D	F,F;C	K,(I)(F);C	84a,K;C	K,(I)(G);Q	a6;a3:A	H,E;A	f,I;A$2,K;A$8782241,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;U	L,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	32(H),I;A	f,E;a6:
C	l0+8(FP),K
D	K,K;C	E,(I)(K);R$0,E;AU	EQ,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12483(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),H;C	80(E),L;C	L,76a;V$16,L,P;C	P,80(E);D	I,P;A	P,80a;C	K,(H)(P);J$8,K,P;D	P,P;C(H)(P),P;D	P,P;C(H)(P),P;J$40,I,T;D	T,T;C(H)(T),T;J$12,K,Y;D	Y,Y;C(H)(Y),H;J$4,I,I;V$4,L,G;J	H,T,F;A	P,K;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn12109(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a3;A	32(H),I;N	E,a0;A	80a,K;C(I)(K),I;Q	a2;a0:
C	l1+12(FP),K
J$4,K,G;D	G,G;C(I)(G),G;D	G,F;C(I)(F),F;J$4,G,L;D	L,L;C(I)(L),L;J$8,G,G;D	G,G;C(I)(G),G;J$8,E,P;D	P,P;C	G,(I)(P);J$4,E,P;D	P,P;C	L,(I)(P);D	E,L;C	F,(I)(L);AP$65280,G;u	a1;D	F,G;C(I)(G),F;J$1,F,F;C	F,(I)(G);a1:J$28,K,I;a2:C	76a,K;C	K,80(H);A	I,E
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12747(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;D	I,H;C	K,(F)(H);J$8,I,H;D	H,H;C(F)(H),F;C	F,68a;A$8,I;A$8990128,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;C	68a,I;U	I,a1;A	32(E),I
C	l1+12(FP),K
J$4,K,K;D	K,K;C(I)(K),I;C	I,64a;A E,8a;O ·gcasmFwdFn11437(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a2;A	32(I),G;D	E,F;A$111669149697,H;A	H,(G)(F);C	64a,F;D	F,H;A(G)(H),L;J$8,F,P;D	P,P;C(G)(P),P;J$24,E,T;D	T,T;C	f,(G)(T);J$16,E,T;D	T,T;C	P,(G)(T);J$8,E,P;D	P,P;A	L,(G)(P);C	68a,K;J$8,K,L;D	L,L;A$778,P;C	P,(G)(L);D	K,L;C	E,(G)(L);J$9,F,F;D	F,F;X(G)(F),F;N	F,a0;A	I,E;A	K,I;Q	a1;a0:C(G)(H),F;D	F,F;C(G)(F),H;J$1,H,H;C	H,(G)(F);A	I,E;A	K,I;a1:A	I,K
C	l0+8(FP),I
A E,8a;S(I,K),16a;O ·gcasmFwdFn12748(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2
C	l0+8(FP),I
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn12476(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:
C E,r0+16(FP)
Z(c)

TEXT ·Fn12943(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$4,K,F;D	F,F;C(G)(F),F;J	F,I,F;J$12,F,H;D	H,H;C(G)(H),H;AI$1,H;u	a2;A	·_consts+920(SB),F;C(G)(F),L;V$1,L,P;C	P,(G)(F);J$12,I,F;D	F,F;C(G)(F),F;J$68,F,F;D	F,F;C(G)(F),F;R$1,L;k	a0;C	H,84a;C	F,80a;A	·_consts+920(SB),K;A$65536,F;C	F,(G)(K);q	120(E),(K,G);A	712(K),K;A	E,I;A	G,E;O(K)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),I
C	l1+12(FP),K
C	80a,F;C	84a,H;a0:A	·_consts+928(SB),L;X(G)(L),G;R$1,G;k	a1;A E,8a;S(I,K),16a;O ·gcasmFwdFn12112(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a3
C E,r0+16(FP)
Z(c)
a1:Af$5,H,I;V	H<<2,I,I;J	F,I,I;J$28,I,E
C E,r0+16(FP)
Z(c)
a2:D	F,F;C(G)(F),H;A	·_consts+192(SB),L;C	H,(G)(L);C	f,(G)(F);J$8,K,F;D	F,F;C(G)(F),F;C	F,76a;J$12,I,F;D	F,F;C(G)(F),F;J$68,F,F;D	F,F;C(G)(F),G;V	G,K,E;A$28,I;U I,gcasmdivs344;AI$1,I;u gcasmdivs344;Aw I,E,E;B gcasmdivd344;gcasmdivs344:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd344:
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,G;A	E,F
A	m+0(FP),E
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn12896(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;U	K,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:
C E,r0+16(FP)
Z(c)

TEXT ·Fn12996(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;V$16,F,H;C	H,80(E);D	I,L;C	K,(G)(L);J$4,K,P;D	P,P;C(G)(P),P;J$8,P,T;D	T,T;X(G)(T),T;R$8,T;u	aj;R$10,T;k	a0;D	P,Y;C(G)(Y),Y;J$16,Y,W;D	W,W;X(G)(W),T;J$8,Y,P;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	F,44a;A	L,48a;r$255,T,T;V$2,T,T;C	T,T;s$17,T;AL	ag;A$·Fn12996_jt148(SB),Y;D T,AR;A(Y)(AR<<3),AR;Q(AR);g$0xD29109BB;g$0xF2BE483B;g$0xF2CED05B;Q a1;g$0xD28E455B;g$0xF2BE47DB;g$0xF2DE505B;Q a2;g$0xD28B80FB;g$0xF2BE477B;g$0xF2CDD05B;Q a3;g$0xD28CCC5B;g$0xF2BEE75B;g$0xF2C2305B;Q a4;g$0xD2906A3B;g$0xF2BEE7BB;g$0xF2D3305B;Q a5;g$0xD282739B;g$0xF2BEE6BB;g$0xF2D1305B;Q a6;g$0xD28A07FB;g$0xF2BEE6FB;g$0xF2D1B05B;Q a7;g$0xD299E97B;g$0xF2BEE85B;g$0xF2C3B05B;Q a8;g$0xD296179B;g$0xF2BF903B;g$0xF2D6905B;Q ad;g$0xD287765B;g$0xF2BEEA3B;g$0xF2C3305B;Q a9;g$0xD29945BB;g$0xF2BF8FDB;g$0xF2C9905B;Q aa;g$0xD296815B;g$0xF2BF8F7B;g$0xF2D9105B;Q ab;g$0xD298027B;g$0xF2BF909B;g$0xF2C6905B;Q ac;g$0xD2888ABB;g$0xF2BF8E7B;g$0xF2D7105B;Q ae;g$0xD285C65B;g$0xF2BF8E1B;g$0xF2C6905B;Q af;a1:A$8905609,P;Q	ah;a2:A$8879606,P;Q	ah;a3:A$8482294,P;Q	ah;a4:A$8524692,P;Q	ah;a5:A$8850815,P;Q	ah;a6:A$8423666,P;Q	ah;a7:D	P,P;C(G)(P),P;J$16,P,P;D	P,P;C(G)(P),P;J$4,P,P;D	P,P;C(G)(P),P;J$20,P,P;Q	ah;a8:A$8987399,P;Q	ah;a9:A$8952984,P;Q	ah;aa:A$8952703,P;Q	ah;ab:A$9017202,P;Q	ah;ac:A$9023364,P;Q	ah;ad:O Hp4(SB);Q	am;ae:A$8787396,P;Q	ah;af:A$8524527,P;Q	ah;ag:A$8793884,P;ah:
A	E,m+0(FP)
D	H,F;C	P,(G)(F);A$8753820,I;A	H,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;N	F,ai;A	32(G),I
C	l1+12(FP),K
J$12,K,K;D	K,K;C(I)(K),K
C	l0+8(FP),F
J	F,K,K;A	G,E;C	44a,F;A	48a,L;A	I,G;A	K,I;A	f,K;Q	al;ai:A	f,E
C E,r0+16(FP)
Z(c)
aj:J$12,K,K;D	K,K;C(G)(K),K;J	I,K,I;D	P,K;C(G)(K),K;J$16,K,K;D	K,K;C(G)(K),K;J$4,K,K;D	K,K;C(G)(K),K;D	I,H;C	K,(G)(H);J$4,K,H;D	H,H;X(G)(H),H;AG$6,H,ak;A$6,K;Q	al;ak:D	K,H;C(G)(H),P;J$1,P,P;C	P,(G)(H);A$262,K;al:J$8,I,I;D	I,I;C	K,(G)(I);C(G)(L),I;C	F,80(E);J$28,I,E
C E,r0+16(FP)
Z(c)
am:Q	am

TEXT ·Fn12998(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;D	I,H;A	H,80a;C	K,(F)(H);J$12,I,L;D	L,L;C(F)(L),P;J$12,P,P;D	P,P;C(F)(P),F;N	F,a0;A	f,I;A$8548889,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),I
C	l1+12(FP),K
J$12,K,K;D	K,K;C(I)(K),K
C	l0+8(FP),G
J	G,K,K;J$8,K,K;D	K,K;C	f,(I)(K);A	80a,K;C(I)(K),E
C E,r0+16(FP)
Z(c)
a0:A	L,72a;A$8192,I;A$9041897,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),H;U	H,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	32(F),I
C	l1+12(FP),K
J$12,K,G;D	G,G;C(I)(G),G
C	l0+8(FP),F
J	F,G,G;A	72a,F;C(I)(F),F;J$12,F,F;D	F,F;C(I)(F),F;J$4,F,F;D	F,F;C(I)(F),F;D	G,H;C	F,(I)(H);J$4,F,H;D	H,H;X(I)(H),H;AG$6,H,a3;A$6,E;Q	a4;a3:D	F,F;C(I)(F),H;J$1,H,H;C	H,(I)(F);A$262,E;a4:J$8,G,G;D	G,G;C	E,(I)(G);A	·_consts+192(SB),G;C(I)(G),G;U	G,a5;A	80a,K;C(I)(K),E
C E,r0+16(FP)
Z(c)
a5:J$28,K,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn13242(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13221(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),K
C	l0+8(FP),G
J$200,G,F;D	F,F;C(K)(F),F;U	F,a1;J$6,F,H;D	H,H;X(K)(H),H;AG$6,H,a1;V$48,F,I;D	I,H;C(K)(H),L;V$1,L,P;C	P,(K)(H);R$1,L;u	a0;V$44,F,F;D	F,F;C(K)(F),K;A$-1008,F;AP	F,K;k	a1;A E,8a;C I,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),G
Q	a1;a0:A E,8a;C I,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),G
a1:J$56,G,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),K
J$72,K,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),I
J$96,I,G;D	G,G;X(K)(G),G;U	G,a2;J$88,I,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),I
a2:J$140,I,G;D	G,G;C(K)(G),G;R$2,G;AY	a3;J$144,I,G;D	G,G;A	G,48a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;A	48a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),I
a3:A E,8a;C I,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn13245(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$48,I,G;D	G,G;C(K)(G),I;C	I,68a;J$64,I,G;D	G,G;X(K)(G),G;N	G,a0;J$48,I,G;D	G,G;C(K)(G),G;U	G,a0;J$136,I,G;D	G,G;C(K)(G),G;N	G,a0;A E,8a;C I,16a;O ·gcasmFwdFn13228(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;C	68a,I;J$204,I,G;D	G,G;X(K)(G),F;AC$4,F,F;n	F,(K)(G);a0:J$136,I,G;D	G,G;C(K)(G),G;U	G,a2;J$148,I,F;D	F,F;C(K)(F),H;U	H,a5;Q	a3;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:J$48,I,I;D	I,I;C(K)(I),I;R$0,I;AU	EQ,E
C E,r0+16(FP)
Z(c)
a3:J$48,H,G;D	G,G;C(K)(G),G;N	G,a2;A E,8a;C I,16a;O ·gcasmFwdFn13227(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a1;A	32(K),K;C	68a,I;Q	a2;a4:A	H,G;a5:J$136,G,H;D	H,H;C(K)(H),H;N	H,a4;J$148,G,H;D	H,H;C(K)(H),L;U	L,a6;J$148,L,L;D	L,L;C	f,(K)(L);C	f,(K)(H);a6:C	I,(K)(H);C	G,(K)(F);A	G,H;Q	a3

TEXT ·Fn13280(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;A	·_consts+936(SB),F;C(G)(F),F;U	F,a0
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	·_consts+648(SB),H;C(G)(H),H;A$8,L;Q	a2;a0:
Z(c)
a1:V$1,F,F;J$12,L,L;a2:J	H,L,P;V$8,P,T;D	T,T;C(G)(T),T;R	T,I;k	a3;C	L,68a;C	F,64a;V$4,P,F;D	F,F;C(G)(F),G;A	K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13275(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F;A	·_consts+648(SB),L;C(F)(L),H;C	68a,L;J	L,H,P;D	P,P;C(F)(P),T;Af$2,E,Y;J	Y<<1,Y,Y;J	H,Y,Y;J$8,Y,Y;D	Y,Y;C	T,(F)(Y);C	E,(F)(P);A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
A	F,G;C	64a,F;a3:R$1,F;k	a1;Q	a0;a4:
Z(c)

TEXT ·Fn13329(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),E;J$20,I,G;D	G,G;J$8,I,F;D	F,F;X(E)(F),F;C(E)(G),G;AG$2,F,a1;U	G,a0;J$16,I,I;D	I,I;C(E)(I),I;J$8,I,I;A	f,F;Q	a8;a0:D	K,I;C	f,(E)(I)
Z(c)
a1:U	G,a2;J$16,I,I;D	I,I;C(E)(I),I;J$8,I,I;A	f,F;Q	a4;a2:D	K,I;C	f,(E)(I)
Z(c)
a3:J$32,I,I;a4:D	I,H;X(E)(H),H;N	H,a5;J$1,F,F;R	F,G;k	a3;Q	a6;a5:D	K,I;C	F,(E)(I)
Z(c)
a6:A	G,F;Q	a5;a7:J$16,I,I;a8:D	I,H;X(E)(H),H;N	H,a5;J$1,F,F;R	F,G;k	a7;Q	a6

TEXT ·Fn13427(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,L;C	L,76a;C	L,80(E);D	I,L;V$4,H,G;C(F)(L),F;C	F,64a;A	K,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13419(SB);A 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;A	32(F),H;C	68a,L;V$4,L,P;D	P,P;C(H)(P),P;U	P,a5;A	E,80a;C	P,72a;C	76a,G;D	G,T;C	64a,Y;C	Y,(H)(T);V$12,L,L;D	L,L;C	P,(H)(L);A	F,E;A$2,I;A$9204944,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),K;C	72a,I;J$4,I,G;D	G,G;C(K)(G),G;AG$6,G,a0;A	E,F;C	68a,L;A	K,H;A	80a,E;Q	a5;a0:D	I,F;C(K)(F),H;V$1,H,L;C	L,(K)(F);R$1,H;u	a1;A	E,F;C	68a,L;A	K,H;A	80a,E;Q	a5;a1:AG$7,G,a2;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),H;A	80a,E;A	K,F;C	68a,L;Q	a5;a2:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	32(K),H;A	80a,E;A	K,F;C	68a,L;a5:AG$63,E,a6;A$-1,E;Q	a7;a6:
C	l3+20(FP),I
C	l2+16(FP),K
J	K,I,I;D	I,I;A	E,(H)(I);A	f,E;a7:C	L,80(F)
C E,r0+32(FP)
Z(c)

TEXT ·Fn13448(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),H;V$32,F,F;C	F,80(E);J$28,I,F;D	F,F;C(H)(F),F;N	F,a3;J$16,I,F;D	F,F;C(H)(F),F;J$48,F,L;D	L,L;C(H)(L),I;U	I,a2;J$52,F,G;D	G,G;X(H)(G),F;N	F,a1;A$1,F;n	F,(H)(G);J$64,I,G;D	G,G;C(H)(G),G;J$20,G,G;D	G,G;C(H)(G),G;U	G,a1;q	56(E),(F,H);s	H,G;AB	a9;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a8;A	L,64a;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G;A	·_consts+192(SB),F;C(G)(F),F;N	F,a4;A	64a,F;C(G)(F),I;A	G,H;a1:J$72,I,G;D	G,G;A(H)(G),F;J$1,F,F;A	F,(H)(G);J$64,I,G;D	G,G;C(H)(G),G;J$16,G,G;D	G,G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a6;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	K,E;Q	a4;a2:A	f,I;A$9022345,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a5;A	I,E;a4:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a5:
Z(c)
a6:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn13449(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),H;V$32,F,F;C	F,80(E);J$28,I,F;D	F,F;C(H)(F),F;N	F,a3;J$16,I,F;D	F,F;C(H)(F),F;J$48,F,L;D	L,L;C(H)(L),I;U	I,a2
C	K,l1+12(FP)
J$52,F,G;D	G,G;X(H)(G),F;N	F,a1;A$1,F;n	F,(H)(G);J$64,I,G;D	G,G;C(H)(G),G;J$20,G,G;D	G,G;C(H)(G),G;U	G,a1;q	56(E),(F,H);s	H,G;AB	a9;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a8;A	L,64a;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G;A	·_consts+192(SB),F;C(G)(F),F;N	F,a4;A	64a,F;C(G)(F),I
C	l1+12(FP),K
A	G,H;a1:J$64,I,G;D	G,G;C(H)(G),G;J$4,G,G;D	G,G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a6;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),I
C	l1+12(FP),G
J$8,G,G;D	G,G;R$0,E;A$2,E;A$3,F;w	NE,E,F,E;C	E,(I)(G);A	K,E;Q	a4;a2:A	f,I;A$9022345,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a5;A	I,E;a4:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a5:
Z(c)
a6:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn13484(SB),$96-12
M
A m+0(FP),E
A	32(E),H;C	80(E),L;V$288,L,P;C	P,80(E);A	·_consts+944(SB),T;C(H)(T),T;N	T,a0;A	f,I;Q	a6;a0:C	P,80a;R$0,T;AT	a1;A	f,T;Q	a2;a1:q	·_consts+952(SB),(Y,W);C(H)(Y),Y;C(H)(W),W;V$1,T,T;Au	W,Y,T,T;a2:
A	E,m+0(FP)
C	L,72a;J$4,T,P;D	P,P;D	T,T;n(H)(T),T;V$272,L,Y;D	Y,Y;V$256,L,I;C	I,84a;V$272,L,F;C(H)(P),L;C	L,76a;C	T,(H)(Y);A$256,K;A$9575499,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a4;A	32(H),L;A	·_consts+968(SB),P;C(L)(P),P;C	76a,T;R	T,P;u	a3;C	80a,F;D	F,P;C	T,(L)(P);C	72a,L;J	L,E,L;V$256,L,I;A$256,L;V	E,L,K;A	H,E;A$9100818,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),L;A	E,H;a3:A	·_consts+976(SB),F;C(L)(F),I;A	H,E;C	84a,K;A	f,G;A E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a5;a4:A	f,E
C E,r0+8(FP)
Z(c)
a5:A	F,E;C	72a,L;A$-1,I;a6:C	L,80(E);A	I,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn13517(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	ad;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
V$32,F,F;A	32(E),H;C	F,80(E);A	I,F;Q	a2;a1:A	G,E
C	l1+12(FP),K
C	l2+16(FP),G
A	F,H;C	52a,I
C	l0+8(FP),F
a2:D	I,L;C(H)(L),H;U	H,a7;q	56(E),(L,P);C	G,T;s	P,T;AB	ac;J	T<<4,L,L;q(L),(L,y);A	Ty10(SB),I;s	I,L;k	ab;C	H,52a;J$8,H,I;C	I,48a;A(y),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a6;A	32(G),F;U	E,a1;C	52a,I;J$4,I,H;D	H,H;C(F)(H),H;D	I,L;C(F)(L),L
C	l0+8(FP),P
J$16,P,T;D	T,T;R$0,H;w	NE,H,P,Y;D	Y,Y;C	L,(F)(Y);R$0,L;w	NE,L,P,L;J$4,L,L;D	L,L;C	H,(F)(L);C(F)(T),H;U	H,a3;q	56(G),(F,L);s	L,H;AB	aa;J	H<<4,F,F;q(F),(E,y);A	Ty7(SB),F;s	F,E;k	a9;A(y),K;A	G,E;C	48a,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;C	52a,I;A	E,G
C	l0+8(FP),P
a3:J$20,P,K;D	K,K;X(F)(K),K;U	K,a4;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),G;Q	a5;a4:A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),G;a5:
C	l0+8(FP),E
J$8,E,E;D	E,E;C(G)(E),I;V$1,I,I;C	I,(G)(E);Q	a8;a6:
Z(c)
a7:A	E,K;a8:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a9:A	F,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	L,E;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn13562(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,80a;V$32,H,L;C	L,84a;C	L,80(E);D	I,L;A	L,96a;C(F)(L),P;J$1,P,P;C	P,(F)(L);J$16,I,L;D	L,L;A	L,88a;C(F)(L),L;J$4,L,L;D	L,L;C(F)(L),L;V$12,H,P;D	P,P;C	K,(F)(P);V$16,H,P;D	P,P;C	L,(F)(P);V$16,H,G;A$8192,I;A$9045022,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a0;A	32(E),K;A	96a,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;k	a2;C	F,76a;A	88a,G;C(K)(G),K;C	K,72a
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;C	76a,G;R$1,G;N	K,a0;A	32(E),F;A	·_consts+192(SB),H;C(F)(H),H;N	H,a2;C	72a,H;J$4,H,H;D	H,H;C(F)(H),H;C	80a,L;V$28,L,L;D	L,L
C	l1+12(FP),P
C	P,(F)(L);C	84a,G;D	G,L;C	H,(F)(L);A	f,I;A$9200340,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;C	76a,L;R$1,L;U	H,a1;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	F,E;a2:C	80a,I;C	I,80(E);AF	NE,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn1359(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$32,H,L;C	L,84a;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$12,H,L;D	L,L;V$4,H,P;C	P,(F)(L);V$16,H,L;D	L,L;V$8,H,P;C	P,(F)(L);V$16,H,G;A$8635180,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;AI$1,E;u	a3;A	32(F),H
C	l0+8(FP),L
J$16,L,L;D	L,L;C(H)(L),L;V$16,L,P;D	P,T;C(H)(T),T;N	T,a0;J$16,L,L;D	L,L;C(H)(L),L;J$4,L,L;D	L,L;C(H)(L),L;C	84a,G;D	G,P;C	L,(H)(P);A	F,E;A	f,I;A$9202913,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;Q	a3;a0:C	P,80a;D	T,G;C(H)(G),I;C	76a,G;V$8,G,G;D	G,G;C(H)(G),K;A	F,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn15389(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;N	E,a1;A	G,E;A$11,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;N	F,a2;A	G,F;Q	a3;a1:A	E,I
C	l1+12(FP),K
A	G,E;C	80a,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1735(SB)
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn13758(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;N	I,a0;A	·_consts+1000(SB),H;C(F)(H),H;R$0,H;AW	a1;J$1,H,H;Q	a8;a0:R$1,I;k	a1;A	·_consts+1000(SB),H;C(F)(H),H;R$0,H;AW	a1;A	f,I;Q	a3;a1:
Z(c)
a2:A	G,E
C	l1+12(FP),K
C	l2+16(FP),G
A	H,I;a3:q	·_consts+984(SB),(H,L);q	56(E),(P,T);C	K,Y;C(F)(H),H;C(F)(L),F;s	T,Y;AB	a6;J	Y<<4,P,L;q(L),(L,y);A	Ty10(SB),P;s	P,L;k	a5;C	I,32a;A(y),L;Au	I,H,F,I;A	G,K;O(L)
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a1;A	32(G),F;C	32a,H;J$1,H,H;A	·_consts+1000(SB),L;C(F)(L),L;R	H,L;AT	a2;Q	a1;a4:
Z(c)
a5:A	L,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	32(G),L;A	G,E
C	l1+12(FP),K
C	l2+16(FP),G
A	F,H;A	L,F;a8:q	·_consts+984(SB),(L,P);q	56(E),(T,Y);C	K,W;C(F)(L),L;C(F)(P),F;s	Y,W;AB	aa;J	W<<4,T,P;q(P),(P,y);A	Ty10(SB),I;s	I,P;k	a9;C	H,36a;A(y),P;V$2,H,H;Au	H,L,F,I;A	G,K;O(P)
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a1;C	36a,F;V$1,F,F;R$2,F;AQ	a7;Q	a1;a9:A	P,E;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);AS$0

TEXT ·Fn13822(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;q	·_consts+104(SB),(H,L);C(F)(H),H;C	H,(F)(L);V$36,I,H;D	H,H;C(F)(H),H;U	H,a0
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
V$40,I,L;D	L,L;C(F)(L),L;Af$5,H,H;Q	a2;a0:A	·_consts+104(SB),E;C(F)(E),E;D	K,I;C	E,(F)(I);A	·_consts+112(SB),I;C(F)(I),I;D	G,K;V	E,I,E;Ag$4,E,$28,E;C	E,(F)(K)
Z(c)
a1:V$32,H,H;J$32,L,L;a2:J$8,L,P;D	P,P;X(F)(P),P;U	P,a4;q	·_consts+112(SB),(P,T);C(F)(P),P;C(F)(T),T;R	P,T;k	a3;C	L,52a;C	H,48a;A$28090392,I;A E,8a;C I,16a;O ·gcasmFwdFn13218(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;A	·_consts+112(SB),K;C(F)(K),P
C	l1+12(FP),K
C	l2+16(FP),G
C	48a,H;C	52a,L;a3:D	P,P;C	L,(F)(P);A	·_consts+112(SB),P;C(F)(P),P;J$8,P,P;D	P,P;A$13,T;C	T,(F)(P);A	·_consts+112(SB),P;C(F)(P),Y;J$16,Y,Y;C	Y,(F)(P);Q	a5;a4:A$13,T;a5:R$32,H;k	a1;Q	a0;a6:
Z(c)

TEXT ·Fn13831(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$4,H,H;C	H,(F)(L);A$8391991,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;AI$1,E;u	a4;A	32(F),H;C	68a,L;V$4,L,P;D	P,P;C(H)(P),P;J$8,P,T;D	T,T;X(H)(T),T;R$10,T;k	a0;D	P,Y;C(H)(Y),Y;J$16,Y,W;D	W,W;X(H)(W),T;J$8,Y,P;a0:r$255,T,T;R$8,T;k	a3
C	l0+8(FP),T
J$16,T,T;D	T,T;C(H)(T),T;D	P,P;C(H)(P),I;D	I,P;V$48,T,Y;D	Y,Y;X(H)(Y),Y;AM$3,P,$32,W;AK$2,Y,a1;V$40,T,Y;D	Y,Y;C(H)(Y),Y;V$44,T,d;D	d,d;C(H)(d),d;AC	P>>3,d,P;J	P<<2,Y,P;D	P,P;C(H)(P),P;AI$1,P;k	aa;A	f,P;Q	a9;a1:V$36,T,P;D	P,P;D(H)(P),P;s	W,P;AZ	a2;AM$3,I,$29,P;V$40,T,Y;D	Y,Y;C(H)(Y),Y;J	P<<4,Y,P;J$8,P,Y;D	Y,Y;X(H)(Y),H;N	H,a9;a2:A	f,E;Q	a7;a3:A	F,E;A$8521776,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;N	F,a5;Q	a6;a4:A	F,G;Q	a6;a5:
Z(c)
a6:C	68a,E;C	E,80(G)
Z(c)
a7:N	E,a8;A	F,G;Q	a6;a8:V$56,T,H;AC$1,H,K;A	F,E;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13817(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,G;Q	a6;a9:A	P,E;Q	a7;aa:J	Y,P,P;J$16,P,d;D	d,d;A(H)(d),d;s	W,d;k	ab;J$24,P,d;D	d,d;C(H)(d),d;U	d,ac;ab:J$12,P,P;D	P,P;C(H)(P),P;AI$1,P;k	aa;A	f,P;Q	a9;ac:A	P,E;Q	a7

TEXT ·Fn14010(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$16,H,L;C	L,80(E);V$4,H,L;D	L,L;C	K,(F)(L);C	80(E),L;V$16,L,L;C	L,80(E);q	·_consts+1008(SB),(P,T);C(F)(P),P;C	P,84a;C(F)(T),F;U	F,a1
C	I,l0+8(FP)
C	K,l1+12(FP)
C	L,80a;A	F,I;A	P,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37943(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),H;A	·_consts+1024(SB),L;X(H)(L),H;AG$0,H,a0;q	120(E),(H,L);A	376(H),H;A	E,I;A	f,K;A	f,G;A	f,F;A	L,E;O(H)
A	m+0(FP),H
A	32(H),L;C	80a,G;D	G,P;C	E,(L)(P);A	H,E;C	84a,I;A$9160673,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a2;a0:A$9614983,I;A$2,K;A$1,G;C	84a,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l0+8(FP),I
C	l1+12(FP),K
C	84a,P;a1:A	K,G;A	I,K;A	P,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38011(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a2;A$10,I;C	84a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37942(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;C	76a,E;C	E,80(G)
Z(c)
a2:
Z(c)

TEXT ·Fn14046(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	I,H;A	H,120a;C(F)(H),I;U	I,a2;C	I,68a;A$9718121,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37992(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	68a,H;J	H,E,L;D	L,P;X(F)(P),T;U	T,a0;n	f,(F)(P);J$1,L,L;Q	a1;a0:A	f,L;a1:A	120a,P;C	L,(F)(P);A	G,E;A	H,I
C	l1+12(FP),K
C	l2+16(FP),G
A	P,H;a2:U	I,a3;J$8,K,F;C	F,84a;J$4,K,L;C	L,76a;Q	a5;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:A	G,E;a5:C	I,88a;A$47,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;D	E,H;X(F)(H),H;R$47,H;u	a6;A	f,E;a6:U	E,a7;D	E,H;n	f,(F)(H);J$1,E,H;Q	ac;a7:A	120a,H;C(F)(H),I;U	I,aa;C	I,108a;A	G,E;A$9718121,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37992(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	108a,H;J	H,E,L;D	L,P;X(F)(P),T;U	T,a8;n	f,(F)(P);J$1,L,L;Q	a9;a8:A	f,L;a9:A	120a,P;C	L,(F)(P);A	H,I;A	P,H;aa:N	I,a4;Q	a3;ab:A	L,H;ac:J$1,H,L;D	H,P;n(F)(P),P;r$255,P,T;R$32,T;k	ad;A	L,H;Q	ac;ad:V$14,P,Y;AI$6,Y;AL	ab;R$43,T;k	ae;A$1,E;Q	af;ae:R$45,T;k	ag;A	f,E;af:D	L,T;n(F)(T),P;Q	ah;ag:A	H,L;A$1,E;ah:V$48,P,H;R$9,H;AL	ai;J$1,L,L;A	f,I;Q	df;ai:A	f,I;aj:A	F,128a
C	l2+16(FP),H
D	H,H;A	f,K;V	I,K,L;C	88a,P;D	P,P;A	P,112a;R$0,E;w	NE,L,I,L;C	L,(F)(H);A	G,E
C	l1+12(FP),I
A$128,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);A	112a,F;A	128a,H;n(H)(F),L;A	L,P;V$48,P,T;R$9,T;AZ	ak;C	76a,L
C	l1+12(FP),T
C	88a,Y;Q	bb;ak:C	88a,Y;J$1,Y,W;D	W,W;n(H)(W),W;V$48,W,d;R$9,d;AZ	al;A$1,E;Q	as;al:R$48,P;k	am;C	76a,L
C	l1+12(FP),T
Q	bb;am:J$2,Y,P;D	P,P;n(H)(P),P;V$48,P,T;Av$1,L,$8,L;J	L<<2,L,L;J	L,W,L;R$10,T;AB	an;J	L,L,L;J	L<<2,L,L;J	L,P,L;A$5328,P;V	P,L,L;Q	ao;an:V$528,L,L;ao:R$255,L;AZ	ap;C	76a,L
C	l1+12(FP),T
Q	bb;ap:R$10,T;AB	aq;A$3,E;Q	ar;aq:A$2,E;ar:A	L,T;as:C	76a,L;D	L,P;n	T,(H)(P);J	E,Y,P;D	P,T;X(H)(T),T;R$46,T;u	at
C	l1+12(FP),T
Q	bb;at:J$1,P,T;D	T,T;n(H)(T),T;A	T,W;V$48,W,d;R$9,d;AZ	au
C	l1+12(FP),T
Q	bb;au:J$2,P,j;D	j,j;n(H)(j),j;V$48,j,l;R$9,l;AZ	av;A$1,E;Q	b2;av:R$48,W;k	aw
C	l1+12(FP),T
Q	bb;aw:J$3,P,W;D	W,W;n(H)(W),W;V$48,W,d;Av$1,T,$8,T;J	T<<2,T,T;J	T,j,T;R$10,d;AB	ax;J	T,T,T;J	T<<2,T,T;J	T,W,T;A$5328,W;V	W,T,T;Q	ay;ax:V$528,T,T;ay:R$255,T;AZ	az
C	l1+12(FP),T
Q	bb;az:R$10,d;AB	b0;A$3,E;Q	b1;b0:A$2,E;b1:A	T,d;b2:
C	l1+12(FP),T
J$5,T,W;D	W,W;n	d,(H)(W);J	E,P,P;J$1,P,W;D	W,W;X(H)(W),W;R$46,W;k	bb;J$2,P,W;D	W,W;n(H)(W),W;A	W,d;V$48,d,j;R$9,j;AL	bb;J$3,P,l;D	l,l;n(H)(l),l;V$48,l,t;R$9,t;AZ	b3;A$1,E;Q	b8;b3:R$48,d;u	bb;J$4,P,d;D	d,d;n(H)(d),d;V$48,d,j;Av$1,W,$8,W;J	W<<2,W,W;J	W,l,W;R$10,j;AB	b4;J	W,W,W;J	W<<2,W,W;J	W,d,W;A$5328,d;V	d,W,W;Q	b5;b4:V$528,W,W;b5:R$255,W;AL	bb;R$10,j;AB	b6;A$3,E;Q	b7;b6:A$2,E;b7:A	W,j;b8:J$6,T,W;D	W,W;n	j,(H)(W);J	E,P,P;J$2,P,W;D	W,W;X(H)(W),W;R$46,W;k	bb;J$3,P,W;D	W,W;n(H)(W),W;A	W,d;V$48,d,j;R$9,j;AL	bb;J$4,P,l;D	l,l;n(H)(l),l;V$48,l,t;R$9,t;AL	be;R$48,d;u	bb;J$5,P,d;D	d,d;n(H)(d),d;V$48,d,j;Av$1,W,$8,W;J	W<<2,W,W;J	W,l,W;R$10,j;AB	b9;J	W,W,W;J	W<<2,W,W;J	W,d,W;A$5328,d;V	d,W,W;Q	ba;b9:V$528,W,W;ba:R$255,W;AZ	bc;bb:A	f,P;Q	bg;bc:R$10,j;AB	bd;A$3,E;Q	bf;bd:A$2,E;Q	bf;be:A	j,W;A$1,E;bf:J$7,T,d;D	d,d;n	W,(H)(d);J	E,P,P;J$3,P,P;D	P,P;X(H)(P),P;R$0,P;AF	EQ,P;bg:R$1,P;u	bk;X(H)(F),F;R$58,F;k	bi;J$1,Y,P;D	P,P;X(H)(P),P;R$58,P;k	bh;J$1,Y,I;Q	bj;bh:
A	m+0(FP),E
C	84a,Y;A	f,G;Q	dc;bi:A	Y,I;bj:
A	m+0(FP),E
C	80(E),P;V$16,P,Y;A$-1,K;A	f,G;Q	bn;bk:A$1,E;bl:D	T,I;AD	E,(H)(I);A$1,E
C E,r0+24(FP)
Z(c)
bm:J$1,G,G;A	F,I;A	W,F;bn:r$255,F,W;R$58,W;AF	EQ,W;R$0,K;AF	LT,d;AP	W,d;k	bw;n	F,F;V$48,F,W;R$10,W;AY	bo;AC$32,F,F;V$97,F,W;R$5,W;AL	c4;V$87,F,W;bo:J$1,I,F;D	F,F;n(H)(F),F;V$48,F,j;R$10,j;AY	bp;AC$32,F,F;V$97,F,j;R$5,j;AL	bu;V$87,F,j;bp:J$2,I,F;D	F,F;n(H)(F),F;V$48,F,l;J	W<<4,j,W;R$10,l;AY	br;AC$32,F,F;V$97,F,j;R$5,j;AZ	bq;A$2,F;Q	bv;bq:V$87,F,l;br:J$3,I,F;D	F,F;n(H)(F),F;V$48,F,j;J	W<<4,l,W;R$10,j;AY	bt;AC$32,F,F;V$97,F,j;R$5,j;AZ	bs;A$3,F;Q	bv;bs:V$87,F,j;bt:J	W<<4,j,W;A$4,F;Q	bv;bu:A$1,F;bv:r$7,G,j;AC	j<<1,Y,j;D	j,j;AD	W,(H)(j);J	F,I,F;D	F,W;X(H)(W),W;U	W,c1;R$7,G;u	c0;R$58,W;k	bx;J$1,F,W;D	W,W;X(H)(W),W;J$1,F,F;Q	bm;bw:r$7,G,F;AC	F<<1,Y,F;D	F,F;AD	f,(H)(F);J$1,I,F;D	F,F;X(H)(F),F;J$1,I,W;U	F,c5;R$7,G;u	c4;A	G,K;A	F,I;A	W,F;A	I,W;Q	bm;bx:R$46,W;u	by;C	84a,Y;A	f,G;Q	dc;by:R$5,G;AF	LS,F;AP	d,F;u	bz;C	84a,Y;A	f,G;Q	dc;bz:J$1,G,G;r$7,G,F;AC	F<<1,Y,F;D	F,F;AD	f,(H)(F);Q	c2;c0:C	84a,Y;A	f,G;Q	dc;c1:AG$31,K,c2;R$7,G;k	c3;c2:R$0,W;AF	EQ,F;AK$31,K,c8;Q	c6;c3:C	84a,Y;A	f,G;Q	dc;c4:C	84a,Y;A	f,G;Q	dc;c5:A	G,K;A	W,I;A$1,F;c6:C	P,80a;C	Y,72a;C	I,100a;C	F,96a;J	K<<1,P,W;V	K,G,d;J	d,d,d;V$16,W,K;AI$2,d;u	c7;C	K,92a;C	G,104a;J$2,d,F;V	G<<1,W,H;V$2,H,I;A	F,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB)
A	m+0(FP),E
C	100a,I;C	92a,K;C	104a,G;C	96a,F;A	128a,H;C	76a,L;C	80a,P
C	l1+12(FP),T
C	72a,Y;c7:R$6,G;AT	c8;A$7,F;V	G,F,F;R$1,F;A$1,H;w	LE,H,F,F;J	F,F,G;A	K,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
A	128a,H;C	76a,L;C	80a,P
C	l1+12(FP),T
C	72a,Y;C	100a,I;C	96a,F;c8:D	Y,G;AA(H)(G),G;AM$8,G,$24,Y;AC	G<<8,Y,G;C	84a,Y;D	Y,W;AD	G,(H)(W);V$14,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$10,T,W;D	W,W;AD	G,(H)(W);V$12,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$12,T,W;D	W,W;AD	G,(H)(W);V$10,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$14,T,W;D	W,W;AD	G,(H)(W);V$8,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$16,T,W;D	W,W;AD	G,(H)(W);V$6,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$18,T,W;D	W,W;AD	G,(H)(W);V$4,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,W;AC	G<<8,W,G;J$20,T,W;D	W,W;AD	G,(H)(W);V$2,P,G;D	G,G;AA(H)(G),G;AM$8,G,$24,P;AC	G<<8,P,G;J$22,T,P;D	P,P;AD	G,(H)(P);N	F,db;D	I,G;n(H)(G),G;A	G,F;V$48,F,d;R$9,d;AZ	c9;A	f,G;Q	dc;c9:J$1,I,j;D	j,j;n(H)(j),j;V$48,j,l;R$9,l;AZ	ca;A$1,K;Q	ch;ca:R$48,F;k	cb;A	f,G;Q	dc;cb:J$2,I,F;D	F,F;n(H)(F),F;V$48,F,d;Av$1,G,$8,G;J	G<<2,G,G;J	G,j,G;R$10,d;AB	cc;J	G,G,G;J	G<<2,G,G;J	G,F,G;A$5328,F;V	F,G,G;Q	cd;cc:V$528,G,G;cd:R$255,G;AZ	ce;A	f,G;Q	dc;ce:R$10,d;AB	cf;A$3,K;Q	cg;cf:A$2,K;cg:A	G,d;ch:n	d,(H)(W);J	I,K,G;D	G,F;X(H)(F),F;R$46,F;u	ci;A	f,G;Q	dc;ci:J$1,G,F;D	F,F;n(H)(F),F;A	F,W;V$48,W,d;R$9,d;AZ	cj;A	f,G;Q	dc;cj:J$2,G,j;D	j,j;n(H)(j),j;V$48,j,l;R$9,l;AZ	ck;A$1,I;Q	cr;ck:R$48,W;k	cl;A	f,G;Q	dc;cl:J$3,G,W;D	W,W;n(H)(W),W;V$48,W,d;Av$1,F,$8,F;J	F<<2,F,F;J	F,j,F;R$10,d;AB	cm;J	F,F,F;J	F<<2,F,F;J	F,W,F;A$5328,W;V	W,F,F;Q	cn;cm:V$528,F,F;cn:R$255,F;AZ	co;A	f,G;Q	dc;co:R$10,d;AB	cp;A$3,I;Q	cq;cp:A$2,I;cq:A	F,d;cr:J$21,T,F;D	F,F;n	d,(H)(F);J	I,G,G;J$1,G,F;D	F,F;X(H)(F),F;R$46,F;u	cs;A	f,G;Q	dc;cs:J$2,G,F;D	F,F;n(H)(F),F;A	F,W;V$48,W,d;R$9,d;AZ	ct;A	f,G;Q	dc;ct:J$3,G,j;D	j,j;n(H)(j),j;V$48,j,l;R$9,l;AZ	cu;A$1,I;Q	d1;cu:R$48,W;k	cv;A	f,G;Q	dc;cv:J$4,G,W;D	W,W;n(H)(W),W;V$48,W,d;Av$1,F,$8,F;J	F<<2,F,F;J	F,j,F;R$10,d;AB	cw;J	F,F,F;J	F<<2,F,F;J	F,W,F;A$5328,W;V	W,F,F;Q	cx;cw:V$528,F,F;cx:R$255,F;AZ	cy;A	f,G;Q	dc;cy:R$10,d;AB	cz;A$3,I;Q	d0;cz:A$2,I;d0:A	F,d;d1:n	d,(H)(P);J	I,G,G;J$2,G,F;D	F,F;X(H)(F),F;R$46,F;u	d2;A	f,G;Q	dc;d2:J$3,G,F;D	F,F;n(H)(F),F;A	F,P;V$48,P,W;R$9,W;AZ	d3;A	f,G;Q	dc;d3:J$4,G,d;D	d,d;n(H)(d),d;V$48,d,j;R$9,j;AL	d9;R$48,P;k	d4;A	f,G;Q	dc;d4:J$5,G,P;D	P,P;n(H)(P),P;V$48,P,W;Av$1,F,$8,F;J	F<<2,F,F;J	F,d,F;R$10,W;AB	d5;J	F,F,F;J	F<<2,F,F;J	F,P,F;A$5328,P;V	P,F,F;Q	d6;d5:V$528,F,F;d6:R$255,F;AZ	d7;A	f,G;Q	dc;d7:R$10,W;AB	d8;A$3,I;Q	da;d8:A$2,I;Q	da;d9:A	W,F;A$1,I;da:J$23,T,P;D	P,P;n	F,(H)(P);J	I,G,G;J$3,G,G;D	G,G;X(H)(G),G;R$0,G;AF	EQ,G;Q	dc;db:A$1,G;dc:R$1,G;u	dd;A	E,G;A	H,F;Q	a7;dd:A$2,E;Q	bl;de:J$1,L,L;A	H,I;A	P,H;df:J	I,I,P;J	P<<2,P,P;V	H,P,H;D	L,P;n(F)(P),P;V$48,P,P;R$10,P;AY	de;A	H,I;Q	aj

TEXT ·Fn14226(SB),$112-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$144,I,G;D	G,G;C(K)(G),F;U	F,a0;A	G,96a;J$100,I,H;D	H,H;C(K)(H),L;J$76,I,P;D	P,P;C(K)(P),T;A	f,Y;V	T,Y,T;R	T,L;u	a5;A	H,88a;A	P,80a;A	f,F;Q	a7;a0:J$140,I,G;D	G,G;C(K)(G),F;AI$1,F;u	a1;A	G,96a;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn14353(SB);C 24a,E
A	m+0(FP),E
A	32(E),K;A	96a,G;A$-1,F;C	F,(K)(G)
C	l0+8(FP),I
a1:J$136,I,G;D	G,G;A	G,96a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	96a,G;C	f,(K)(G)
C	l0+8(FP),G
J$100,G,F;D	F,F;C(K)(F),H;U	H,a2;A	F,96a;A$4,I;A	f,H;Q	a4;a2:J$96,G,G;D	G,G;A	G,96a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	96a,G;A	f,(K)(G)
C	l0+8(FP),G
J$104,G,G;D	G,G;A	G,96a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	96a,G;C	f,(K)(G)
C	l0+8(FP),G
J$112,G,F;J$128,G,H;D	H,H;A	H,96a;J$120,G,G;D	G,G;A	G,88a;D	F,G;A	G,80a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	96a,G;A	f,(K)(G);A	88a,G;A	f,(K)(G);A	80a,G;A	f,(K)(G)
C	l0+8(FP),G
J$64,G,G;D	G,G;A	G,96a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	96a,G;A	f,(K)(G)
Z(c)
a3:C	76a,L;J$12,L,I;A	G,H
C	l0+8(FP),G
a4:C	H,64a;C	I,76a;J$96,G,G;D	G,G;A	G,88a;C(K)(G),G;J	G,I,G;V$4,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	88a,G;C(K)(G),G;C	76a,F;J	G,F,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	64a,G;J$1,G,G;A	96a,F;C(K)(F),H;R	G,H;AL	a3
C	l0+8(FP),G
Q	a2;a5:A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	96a,G;C	f,(K)(G)
C	l0+8(FP),I
Q	a0;a6:C	72a,H;J$12,H,Y;A	G,F;A	96a,G;a7:C	F,68a;C	Y,72a;C(K)(G),G;J	Y,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	68a,G;J$1,G,G;A	88a,F;C(K)(F),H;A	80a,L;C(K)(L),P;J	P,H,H;R	H,G;AY	a6;A	96a,G;C(K)(G),F;Q	a5

TEXT ·Fn1451(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,72a;V$32,H,L;C	L,84a;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$12,H,L;D	L,L;V$4,H,P;C	P,(F)(L);V$16,H,L;D	L,L;V$8,H,P;C	P,(F)(L);V$16,H,G;A$8635180,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;AI$1,E;u	a3;A	32(F),H
C	l0+8(FP),L
J$16,L,L;D	L,L;C(H)(L),L;V$16,L,I;D	I,P;C(H)(P),P;N	P,a0;J$16,L,L;D	L,L;C(H)(L),L;J$4,L,L;D	L,L;C(H)(L),L;C	84a,G;D	G,P;C	L,(H)(P);A	F,E;A	f,I;A$9202913,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;Q	a3;a0:C	L,80a;D	P,L;C(H)(L),K;C	K,76a;C	72a,L;V$8,L,P;D	P,P;C(H)(P),G;V$4,L,L;D	L,L;C(H)(L),H;A	F,E;A	H,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn1446(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a2;N	E,a1;A	H,F;Q	a3;a1:A	32(H),F;C	80a,L;V$12,L,L;D	L,L;C(F)(L),G;C	76a,I;A	E,K;A	H,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1450(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:C	72a,E;C	E,80(F)
Z(c)

TEXT ·Fn14511(SB),$64-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Al	a3;V$32,G,G;A	32(E),F;C	G,80(E);U	K,a2;J$28,K,G;D	G,G;C(F)(G),G;U	G,a2;D	G,G;C(F)(G),G;R$61,G;k	a0;A	·_consts+1040(SB),G;J	I,G,G;D	G,G;C(F)(G),H;J$1,H,H;C	H,(F)(G);Q	a2;a0:V$62,G,H;R$14,H;AZ	a2;R$77,G;u	a1;R$118,G;k	a2;a1:A	·_consts+1048(SB),G;J	I,G,G;D	G,G;C(F)(G),H;J$1,H,H;C	H,(F)(G);a2:J$12,K,G;D	G,G;C(F)(G),G;U	G,a5
A	E,m+0(FP)
C	I,l0+8(FP)
Q	a6;a3:O Hp4(SB);a4:AS$0;Q	a4;a5:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a6:C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;Al	ad;V$32,H,H;C	H,80(E);U	G,a9;J$28,G,H;D	H,H;C(F)(H),H;U	H,a9;D	H,H;C(F)(H),H;R$61,H;k	a7;A	·_consts+1040(SB),H;J	I,H,H;D	H,H;C(F)(H),L;J$1,L,L;C	L,(F)(H);Q	a9;a7:V$62,H,L;R$14,L;AZ	a9;R$77,H;u	a8;R$118,H;k	a9;a8:A	·_consts+1048(SB),H;J	I,H,H;D	H,H;C(F)(H),L;J$1,L,L;C	L,(F)(H);a9:J$12,G,H;D	H,H;C(F)(H),H;U	H,ac;C	G,52a;Q	ab;aa:
C	l0+8(FP),I
A	F,H;ab:C	H,48a;A	H,K;A E,8a;S(I,K),16a;O ·Fn14511(SB)
A	m+0(FP),E
A	32(E),G;C	48a,F;J$8,F,F;D	F,F;C(G)(F),F;N	F,aa
C	l0+8(FP),I
A	G,F;C	52a,G;ac:C	80(E),H;J$32,H,H;C	H,80(E);J$8,G,G;D	G,G;C(F)(G),G;N	G,a6;Q	a5;ad:O Hp4(SB);ae:AS$0;Q	ae

TEXT ·Fn14559(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	I,a0;A	32(E),L;J$12,I,P;D	P,P;C(L)(P),P;N	P,a8;a0:A	f,F;a1:
A	E,m+0(FP)
C	G,l2+16(FP)
U	F,a2
C	I,l0+8(FP)
A$565,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),E
C	40(E),L;N	L,a3
C	l0+8(FP),I
C	l2+16(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn14716(SB)
A	m+0(FP),G
C	40(G),G;N	G,a3
Z(c)
a2:
C	K,l1+12(FP)
A$566,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),L
C	40(L),P;N	P,a3;A	32(L),E
C	l1+12(FP),K
Q	a5;a3:
Z(c)
a4:D	K,I;C(E)(I),K;a5:U	K,a4;J$28,K,I;D	I,I;C(E)(I),I;U	I,a4;D	I,I;C(E)(I),I;R$48,I;k	a4;J$4,K,I;D	I,I;C(E)(I),G
C	l2+16(FP),F
J$4,F,H;J$8,F,L;D	L,L;D	K,P;D	F,T;D	H,H;C	G,(E)(H);C	F,(E)(I);C	K,(E)(L);C(E)(P),I;C	I,(E)(T);C(E)(H),G;U	G,a6;J$8,G,G;D	G,G;C	F,(E)(G);a6:J$12,I,I;D	I,I;C(E)(I),G;R	G,K;k	a7;C	F,(E)(I);a7:
Z(c)
a8:J$44,P,T;D	T,T;C(L)(T),T;R$1,T;u	a9;J$8,P,P;D	P,P;C(L)(P),P;N	P,a8;Q	a0;a9:A	P,F;Q	a1

TEXT ·Fn14571(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	K,H;C(F)(H),H;V$5,H,H;AV$1,H,H;R$3,H;AT	a2;U	H,a1;k	a5;J$416,I,H;D	H,H;C(F)(H),H;V$1,H,L;R$4,L;AB	a0;A	·_consts+1056(SB),L;J	H,L,H;V$1,H,H;D	H,H;X(F)(H),F;Q	a3;a0:J$8,K,G;D	G,G;C(F)(G),K;A E,8a;S(I,K),16a;O ·gcasmFwdFn14616(SB)
A	m+0(FP),G
C	40(G),G;N	G,a8
Z(c)
a1:A$4,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14572(SB)
A	m+0(FP),F
C	40(F),F;N	F,a8
Z(c)
a2:R$8,H;u	a7;R$17,H;k	a4;A$2,F;a3:A	F,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14572(SB)
A	m+0(FP),F
C	40(F),F;N	F,a8
Z(c)
a4:R$30,H;u	a6;a5:J$8,K,G;D	G,G;C(F)(G),K;A E,8a;S(I,K),16a;O ·gcasmFwdFn14616(SB)
A	m+0(FP),G
C	40(G),G;N	G,a8
Z(c)
a6:A$8,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14572(SB)
A	m+0(FP),F
C	40(F),F;N	F,a8
Z(c)
a7:A$1,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14572(SB)
A	m+0(FP),F
C	40(F),F;U	F,a9;a8:
Z(c)
a9:
Z(c)

TEXT ·Fn14574(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$484,I,H;D	H,H;C(F)(H),H;U	H,a0;J$924,I,E;D	E,E;C(F)(E),E;J$28,K,I;D	I,I;C	E,(F)(I);Q	a3;a0:J$32,K,H;D	H,H;C(F)(H),G;U	G,a3
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	H,80a;J$924,I,K;C	K,72a;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14573(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),G;U	E,a1
C	l1+12(FP),I
J$28,I,I;D	I,I;C	E,(G)(I);Q	a3;a1:A	80a,H;C(G)(H),I;U	I,a3;C	I,76a;A	F,E;A$45,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;D	E,H;X(F)(H),H;R$45,H;w	EQ,E,f,H;U	H,a3;C	76a,L;V	L,H,H;R$0,H;AW	a3
C	l0+8(FP),I
J$416,I,H;D	H,H;C(F)(H),H;U	H,a3;A	80a,H;C(F)(H),F;A	G,E;A$24002656,K;A	F,G;A E,8a;S(I,K),16a;C G,24a;O ·Fn14571(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),F;A	80a,H;C(F)(H),G
C	l0+8(FP),I
C	72a,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14573(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),L
C	l1+12(FP),G
J$28,G,P;D	P,P;C	E,(L)(P);A	F,E
C	l0+8(FP),I
A	G,K;A$564,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),L
C	40(L),L;U	L,a3;a2:
Z(c)
a3:
Z(c)

TEXT ·Fn14700(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;C	96(E),P;V	P,L,P;R$65536,P;Al	a0
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
V$32,L,L;A	32(E),P;C	L,80(E);Q	a3;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:A	T,G;a3:J$8,G,L;D	L,L;C(P)(L),T;C	T,84a;J$28,G,Y;D	Y,Y;C(P)(Y),Y;U	Y,a4;D	Y,Y;C(P)(Y),Y;R$103,Y;u	a5;a4:J$12,G,L;D	L,L;C(P)(L),G;U	G,ad;J$1,H,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·Fn14700(SB)
A	m+0(FP),E
C	40(E),L;N	L,ae;A	32(E),P
C	l0+8(FP),I
C	l1+12(FP),K
C	l3+20(FP),F
C	l4+24(FP),H
C	84a,T;Q	ad;a5:U	F,ac;J$4,G,Y;D	Y,Y;C(P)(Y),W;U	W,a6;J$8,W,d;D	d,d;C	T,(P)(d);a6:U	T,a7;J$4,T,d;D	d,d;C	W,(P)(d);a7:D	G,W;C(P)(W),d;U	d,a9;J$12,d,j;D	j,j;C(P)(j),l;R	l,G;k	a8;C	T,(P)(j);a8:J$16,d,d;D	d,d;C(P)(d),j;R	j,G;k	a9;C(P)(Y),j;C	j,(P)(d);a9:C	f,(P)(L);A	f,(P)(W);C	K,(P)(W);J$16,K,L;D	L,L;C(P)(L),W;C	W,(P)(Y);U	W,aa;J$8,W,Y;D	Y,Y;C	G,(P)(Y);C	G,(P)(L);Q	ab;aa:J$12,K,Y;D	Y,Y;C	G,(P)(Y);C	G,(P)(L);ab:A$611,F;A	f,H;A	K,L;A	G,K;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),E
C	40(E),L;N	L,ae;A	32(E),P
C	l0+8(FP),I
C	l1+12(FP),K
C	l3+20(FP),F
C	l4+24(FP),H
C	84a,T;Q	ad;ac:A$577,F;A	f,H;A	K,L;A	G,K;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),E
C	40(E),L;N	L,ae;A	32(E),P
C	l0+8(FP),I
C	l1+12(FP),K
C	l3+20(FP),F
C	l4+24(FP),H
C	84a,T;ad:N	T,a2;C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
ae:
Z(c)

TEXT ·Fn14799(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;AK$31,G,a1;A	32(E),F;U	G,a0;J$8,I,H;A	K,E;A	f,L;A	f,P;Q	a6;a0:A	f,E;A	f,G;Q	a3;a1:A	f,E;a2:
C E,r0+24(FP)
Z(c)
a3:J	E<<2,I,I;J$4,I,I;D	I,I;X(F)(I),I;J	E<<2,K,K;D	K,K;C(F)(K),K;Au	K,G,I,I;a4:AM$3,I,$29,E;Q	a2;a5:J$8,H,H;J$8,K,K;a6:V$4,H,T;D	T,T;X(F)(T),T;D	K,Y;C(F)(Y),Y;D	H,W;X(F)(W),W;J$4,K,d;D	d,d;C(F)(d),d;Au	Y,L,T,L;Au	d,L,W,L;J$2,P,P;J$1,G,T;r$-2,T,T;R	P,T;k	a5;AG$0,G,a7;A	L,I;Q	a4;a7:A	E,K;A	P,E;A	L,G;Q	a3

TEXT ·Fn149(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;J$16,K,L;D	L,L;C(H)(L),L;R$1,L;k	a0;J$20,K,L;D	L,L;X(H)(L),L;V$100,L,L;R$21,L;AL	a4;C	L,L;r$31,L,L;A$1,P;Af	L,P,L;A$2130485,P;AP	P,L;k	a2;Q	a4;a0:R$4,L;k	a1;J$20,K,L;D	L,L;C(H)(L),L;A$1937334628,P;R	P,L;u	a2;Q	a4;a1:R$6,L;k	a4;J$20,K,L;D	L,L;C(H)(L),L;J$24,K,P;D	P,P;AA(H)(P),P;A$1702260329,T;AJ	L,T,L;A$29810,T;AJ	P,T,P;AC	P,L,L;N	L,a4;a2:N	F,a3;A	f,E;Q	a5;a3:J$8,F,I;D	I,I;C	f,(H)(I);D	F,I;A	f,(H)(I);A	f,E
C E,r0+24(FP)
Z(c)
a4:
A	E,m+0(FP)
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13568(SB);C 32a,E
A	m+0(FP),H
C	40(H),H;N	H,a6;a5:
C E,r0+24(FP)
Z(c)
a6:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn1490(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$48,H,L;C	L,76a;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$28,H,L;D	L,L;V$8,H,P;C	P,(F)(L);V$32,H,L;D	L,L;V$4,H,P;C	P,(F)(L);V$32,H,G;A$9208792,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,ae;AI$1,E;u	af;A	32(F),H;C	68a,L;V$4,L,P;D	P,P;C(H)(P),P;C	P,72a;J$16,P,T;D	T,T;A	T,80a;C(H)(T),Y;R$11,Y;k	a1;J$20,P,I;A	F,E;A$11,K;A$8747646,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;N	E,a0;A$1,E;Q	a8;a0:A	80a,P;C(L)(P),Y;A	H,F;C	72a,P;A	80a,T;A	L,H;C	68a,L;a1:R$10,Y;k	a3;J$20,P,I;A	F,E;A$10,K;A$8747635,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;N	E,a2;A$2,E;Q	a8;a2:A	80a,P;C(L)(P),Y;A	H,F;C	72a,P;A	80a,T;A	L,H;C	68a,L;a3:R$9,Y;k	a5;J$20,P,I;A	F,E;A$9,K;A$9006939,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;N	E,a4;A$3,E;Q	a8;a4:A	80a,P;C(L)(P),Y;A	H,F;C	72a,P;A	L,H;C	68a,L;a5:R$8,Y;u	a6;A$-1,E;Q	a9;a6:J$20,P,I;A	F,E;A$8,K;A$9006521,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,a7;A	H,F;A	L,H;A$-1,E;C	68a,L;Q	a9;a7:A$4,E;a8:C	68a,F;V$12,F,P;D	P,P;C	E,(L)(P);A	H,F;A	L,H;A	f,E;C	68a,L;a9:U	E,ad
C	l0+8(FP),P
J$16,P,P;D	P,P;C(H)(P),P;V$16,P,T;D	T,T;C(H)(T),T;U	T,ac;V$12,P,G;D	G,G;C(H)(G),G;U	G,aa;J$4,G,G;D	G,G;C(H)(G),G;N	G,ab;aa:A$10401464,G;ab:J$9,G,G;D	G,G;X(H)(G),K;A	F,E;A$12,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;N	F,ae;A	G,F;Q	af;ac:J$16,P,L;D	L,L;C(H)(L),L;J$4,L,L;D	L,L;C(H)(L),L;C	76a,G;D	G,P;C	L,(H)(P);A	F,E;A	f,I;A$9202913,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,ae;Q	af;ad:V$12,L,P;D	P,P;C(H)(P),K;V$8,L,L;D	L,L;C(H)(L),G;A	F,E
C	l0+8(FP),I
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1491(SB)
A	m+0(FP),F
C	40(F),H;U	H,af;ae:
Z(c)
af:C	68a,E;C	E,80(F)
Z(c)

TEXT ·Fn15097(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;AQ	a0;O Hp4(SB);Q	ae;a0:V$32,G,G;C	G,80(E);U	I,a5;D	I,G;C(H)(G),F;V$1,F,L;C	L,(H)(G);R$1,F;AT	a5
A	E,m+0(FP)
C	I,l0+8(FP)
J$20,I,G;D	G,G;C(H)(G),G;U	G,a1;A	G,I;A E,8a;C I,16a;O ·Fn15097(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),H
C	l0+8(FP),I
a1:J$4,I,G;D	G,G;C(H)(G),G;U	G,a2;A	·_consts+1064(SB),F;C(H)(F),F;q	56(E),(H,L);s	L,F;AB	ad;J	F<<4,H,F;q(F),(F,y);A	Ty7(SB),H;s	H,F;k	ac;A(y),K;A	G,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),H
C	l0+8(FP),I
a2:J$16,I,G;D	G,G;C(H)(G),G;N	G,a9;Q	a4;a3:
Z(c)
a4:A	·_consts+1064(SB),G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a6;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a3;A	K,E;a5:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a6:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:
C	l0+8(FP),I
A	G,H;C	52a,G;a9:D	G,F;C(H)(F),F;A	·_consts+1064(SB),L;C(H)(L),H;q	56(E),(L,P);s	P,H;AB	ab;J	H<<4,L,H;q(H),(H,y);A	Ty7(SB),L;s	L,H;k	aa;C	F,52a;A(y),K;A	G,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),G;C	52a,I;N	I,a8
C	l0+8(FP),I
A	G,H;Q	a4;aa:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn1521(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;V$16,I,H;D	H,H;C(F)(H),H;D	H,H;C(F)(H),L;U	L,a3;q	·_consts+104(SB),(L,P);C(F)(L),L;C	L,(F)(P);q	·_consts+112(SB),(L,P);C(F)(L),L;C(F)(P),P;C(F)(H),H;R	L,P;k	a0
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	H,68a;A$28090392,I;A E,8a;C I,16a;O ·gcasmFwdFn13218(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	·_consts+112(SB),K;C(F)(K),L
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	68a,H;a0:J$8,L,P;D	P,P;A$776,T;C	T,(F)(P);D	L,L;J$16,H,H;C	H,(F)(L);A	·_consts+112(SB),H;C(F)(H),L;J$16,L,L;C	L,(F)(H);A	·_consts+104(SB),H;C(F)(H),H;D	K,K;C	H,(F)(K);A	·_consts+112(SB),K;C(F)(K),K;D	G,G;V	H,K,K;Ag$4,K,$28,K;C	K,(F)(G);J$24,I,K;D	K,K;C(F)(K),K;N	K,a1;J$16,I,K;D	K,K;C(F)(K),K;J$24,K,K;D	K,K;C(F)(K),K;U	K,a2;a1:A E,8a;C I,16a;O ·gcasmFwdFn13540(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,a4
C E,r0+24(FP)
Z(c)
a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13542(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:
C E,r0+24(FP)
Z(c)

TEXT ·Fn15262(SB),$48-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	I,a3;A	32(E),G;J$32,I,F;D	F,F;C(G)(F),F;U	F,a2;J$288,I,F;D	F,F;A$1,H;C	H,(G)(F);r$256,K,F;J$208,I,H;D	H,H;AM$8,F,$24,F;J$360,I,L;D	L,L;A$74000869,P;r	K,P,P;R$0,F;AF	EQ,F;C	F,(G)(H);C(G)(L),F;A$6889572,H;r	F,H,F;AC	F,P,F;C	F,(G)(L);AG$8,K,a0;D	I,F;C(G)(F),F;J$72,F,F;D	F,F;A$10349,H;C	H,(G)(F);a0:AG$19,K,a1;J$296,I,F;D	F,F;C(G)(F),F;U	F,a1
A	E,m+0(FP)
C	I,l0+8(FP)
A	F,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15099(SB)
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),I
a1:J$364,I,E;D	E,E;C	f,(G)(E)
Z(c)
a2:J$288,I,E;D	E,E;r$1,K,F;C	F,(G)(E);AM$1,K,$31,E;J$16,I,F;D	F,F;AM$1,K,$1,H;C	H,(G)(F);J$268,I,F;D	F,F;AM$7,K,$1,H;C	H,(G)(F);J$104,I,F;D	F,F;AM$4,K,$1,H;C	H,(G)(F);J$360,I,F;D	F,F;C(G)(F),H;A$8087648,L;r	H,L,H;A$133921791,L;r	K,L,L;AC	H,L,H;C	H,(G)(F);J$276,I,F;D	F,F;r$6,E,E;AM$24,K,$8,H;r$8,H,H;AC	E,H,E;C	E,(G)(F);Ah	K,E;J$364,I,K;D	K,K;AM$12,E,$1,F;C	F,(G)(K);J$208,I,I;D	I,I;AM$8,E,$1,E;C	E,(G)(I)
Z(c)
a3:
Z(c)

TEXT ·Fn15278(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),d;V$32,d,W;V$1,K,j;C	j,j;A	32(E),l;C	W,80(E);s$117,j;AL	br;A$·Fn15278_jt56(SB),F;D j,AR;A(F)(AR<<3),AR;Q(AR);g$0xD29ACB3B;g$0xF2B132FB;g$0xF2C33C9B;Q a0;g$0xD28935BB;g$0xF2A3B53B;g$0xF2DE7BBB;Q de;g$0xD287251B;g$0xF2B1309B;g$0xF2D53C9B;Q a1;g$0xD28EB97B;g$0xF2B130DB;g$0xF2D5BC9B;Q a2;g$0xD29334FB;g$0xF2BAF09B;g$0xF2C74ABB;Q a3;g$0xD291EBBB;g$0xF2BAEFDB;g$0xF2C8CABB;Q a4;g$0xD28F275B;g$0xF2BAEF7B;g$0xF2D84ABB;Q a5;g$0xD28C62FB;g$0xF2BAEF1B;g$0xF2C7CABB;Q a6;g$0xD282421B;g$0xF2BAEEDB;g$0xF2C5CABB;Q a7;g$0xD2820A3B;g$0xF2BAEE7B;g$0xF2D6CABB;Q a8;g$0xD28DDEFB;g$0xF2BAF37B;g$0xF2C84ABB;Q a9;g$0xD28A411B;g$0xF2BAF31B;g$0xF2D74ABB;Q aa;g$0xD29D21DB;g$0xF2BB991B;g$0xF2CD2ABB;Q ab;g$0xD29BA6BB;g$0xF2BB997B;g$0xF2DB2ABB;Q ac;g$0xD295E61B;g$0xF2BB985B;g$0xF2CB2ABB;Q ad;g$0xD288C3DB;g$0xF2BB9A9B;g$0xF2DCAABB;Q ae;g$0xD28C61BB;g$0xF2BB9AFB;g$0xF2CDAABB;Q af;g$0xD281881B;g$0xF2BB99DB;g$0xF2DAAABB;Q ag;g$0xD2844C7B;g$0xF2BB9A3B;g$0xF2CB2ABB;Q ah;g$0xD288215B;g$0xF2BB963B;g$0xF2DCAABB;Q ai;g$0xD29118BB;g$0xF2BC137B;g$0xF2D10ABB;Q aj;g$0xD28E545B;g$0xF2BC131B;g$0xF2C08ABB;Q ak;g$0xD29B717B;g$0xF2BC141B;g$0xF2C20ABB;Q al;g$0xD294B69B;g$0xF2BC13DB;g$0xF2C20ABB;Q am;g$0xD2849D3B;g$0xF2BC121B;g$0xF2C10ABB;Q an;g$0xD28AB67B;g$0xF2BC12BB;g$0xF2CF8ABB;Q ao;g$0xD28DE49B;g$0xF2BC125B;g$0xF2C28ABB;Q ap;g$0xD29F7E3B;g$0xF2BC107B;g$0xF2C28ABB;Q aq;g$0xD297E9DB;g$0xF2BC103B;g$0xF2C20ABB;Q ar;g$0xD29C401B;g$0xF2B7DF7B;g$0xF2CC6ABB;Q as;g$0xD284555B;g$0xF2B7E05B;g$0xF2CEEABB;Q at;g$0xD281273B;g$0xF2B7E0BB;g$0xF2DBEABB;Q au;g$0xD283121B;g$0xF2B7E11B;g$0xF2CBEABB;Q av;g$0xD28AA67B;g$0xF2B7E15B;g$0xF2CC6ABB;Q aw;g$0xD28D6ADB;g$0xF2B7E1BB;g$0xF2DCEABB;Q ax;g$0xD281961B;g$0xF2B7DCBB;g$0xF2CB6ABB;Q ay;g$0xD2845A7B;g$0xF2B7DD1B;g$0xF2DBEABB;Q az;g$0xD29FA9FB;g$0xF2B8881B;g$0xF2C14ABB;Q b0;g$0xD281251B;g$0xF2B887DB;g$0xF2D34ABB;Q b1;g$0xD29D873B;g$0xF2B8875B;g$0xF2C24ABB;Q b2;g$0xD29064FB;g$0xF2B8899B;g$0xF2D3CABB;Q b3;g$0xD28CC71B;g$0xF2B8893B;g$0xF2C2CABB;Q b4;g$0xD289293B;g$0xF2B888DB;g$0xF2D1CABB;Q b5;g$0xD28664DB;g$0xF2B8887B;g$0xF2C14ABB;Q b6;g$0xD28C5C7B;g$0xF2B8853B;g$0xF2D1CABB;Q b7;g$0xD298B9DB;g$0xF2B9027B;g$0xF2C82ABB;Q b8;g$0xD28127BB;g$0xF2B902DB;g$0xF2C92ABB;Q b9;g$0xD2917E1B;g$0xF2B901BB;g$0xF2C62ABB;Q ba;g$0xD294427B;g$0xF2B9021B;g$0xF2D6AABB;Q bb;g$0xD2910E5B;g$0xF2B900FB;g$0xF2C82ABB;Q bc;g$0xD2878F1B;g$0xF2B9005B;g$0xF2D7AABB;Q bd;g$0xD28A537B;g$0xF2B900BB;g$0xF2C82ABB;Q be;g$0xD282065B;g$0xF2B8FF9B;g$0xF2D6AABB;Q bf;g$0xD283F13B;g$0xF2B8FFFB;g$0xF2C6AABB;Q bg;g$0xD285DE3B;g$0xF2B99F7B;g$0xF2CC8ABB;Q bh;g$0xD28A8D7B;g$0xF2B9A03B;g$0xF2CD0ABB;Q bi;g$0xD286EF9B;g$0xF2B99FDB;g$0xF2DC0ABB;Q bj;g$0xD294E63B;g$0xF2B9A0DB;g$0xF2DE0ABB;Q bk;g$0xD28D51DB;g$0xF2B9A09B;g$0xF2DD8ABB;Q bl;g$0xD29708FB;g$0xF2B9A19B;g$0xF2DD0ABB;Q bm;g$0xD29BB83B;g$0xF2B9A25B;g$0xF2DD8ABB;Q bn;g$0xD2984D3B;g$0xF2A6C5DB;g$0xF2C5DBBB;Q c7;g$0xD298F3DB;g$0xF2B9A1FB;g$0xF2CD0ABB;Q bo;g$0xD28A681B;g$0xF2B5771B;g$0xF2C76ABB;Q bp;g$0xD28D2C7B;g$0xF2B5777B;g$0xF2D7EABB;Q bq;a0:A$8647430,F;Q	df;a1:A$8394469,F;Q	df;a2:A$8488001,F;Q	df;a3:A$8883099,F;Q	df;a4:A$8883134,F;Q	df;a5:A$8884539,F;Q	df;a6:A$8661031,F;Q	df;a7:A$8487946,F;Q	df;a8:A$8836601,F;Q	df;a9:A$8836639,F;Q	df;aa:A$8507920,F;Q	df;ab:A$9577189,F;Q	df;ac:A$8938179,F;Q	df;ad:A$9577214,F;Q	df;ae:A$8857146,F;Q	df;af:A$9599145,F;Q	df;ag:A$9581444,F;Q	df;ah:A$9039009,F;Q	df;ai:A$8580054,F;Q	df;aj:A$9039038,F;Q	df;ak:A$9038932,F;Q	df;al:A$9038962,F;Q	df;am:A$8937370,F;Q	df;an:A$8913724,F;Q	df;ao:A$8731552,F;Q	df;ap:A$8730778,F;Q	df;aq:A$8730860,F;Q	df;ar:A$9038819,F;Q	df;as:A$9038897,F;Q	df;at:A$9038859,F;Q	df;au:A$9051539,F;Q	df;av:A$9038780,F;Q	df;aw:A$9048598,F;Q	df;ax:A$8507841,F;Q	df;ay:A$9039574,F;Q	df;az:A$8482982,F;Q	df;b0:A$8939402,F;Q	df;b1:A$8730820,F;Q	df;b2:A$9038742,F;Q	df;b3:A$8845402,F;Q	df;b4:A$8845089,F;Q	df;b5:A$9576873,F;Q	df;b6:A$9002826,F;Q	df;b7:A$9576886,F;Q	df;b8:A$9572346,F;Q	df;b9:A$8938641,F;Q	df;ba:A$9525911,F;Q	df;bb:A$8856671,F;Q	df;bc:A$8926623,F;Q	df;bd:A$9038705,F;Q	df;be:A$9051353,F;Q	df;bf:A$9076110,F;Q	df;bg:A$8807405,F;Q	df;bh:A$8507878,F;Q	df;bi:A$8690002,F;Q	df;bj:A$9023870,F;Q	df;bk:A$9038396,F;Q	df;bl:A$8741849,F;Q	df;bm:A$8842295,F;Q	df;bn:A$9074777,F;Q	df;bo:A$8597662,F;Q	df;bp:A$8396496,F;Q	df;bq:A$8507981,F;Q	df;br:V$1500,K,j;C	j,j;s$57,j;AL	de;A$·Fn15278_jt844(SB),F;D j,AR;A(F)(AR<<3),AR;Q(AR);g$0xD28B4DFB;g$0xF2B263DB;g$0xF2D7EC1B;Q bs;g$0xD287B01B;g$0xF2B2637B;g$0xF2C6EC1B;Q bt;g$0xD29289BB;g$0xF2B2649B;g$0xF2D9EC1B;Q bu;g$0xD28FC55B;g$0xF2B2643B;g$0xF2C96C1B;Q bv;g$0xD28CFEDB;g$0xF2B1C4BB;g$0xF2C30C1B;Q bw;g$0xD2884F9B;g$0xF2B1C3FB;g$0xF2C28C1B;Q bx;g$0xD28B13FB;g$0xF2B1C45B;g$0xF2D30C1B;Q by;g$0xD287DFDB;g$0xF2B1C33B;g$0xF2C48C1B;Q bz;g$0xD28664BB;g$0xF2B1C39B;g$0xF2D28C1B;Q c0;g$0xD29BD41B;g$0xF2B1C27B;g$0xF2D28C1B;Q c1;g$0xD29724DB;g$0xF2B1C1BB;g$0xF2D20C1B;Q c2;g$0xD29AC2BB;g$0xF2B1C21B;g$0xF2C30C1B;Q c3;g$0xD29F68DB;g$0xF2AE87FB;g$0xF2C3B9FB;Q c4;g$0xD284B9BB;g$0xF2AE887B;g$0xF2D5B9FB;Q c5;g$0xD29B931B;g$0xF2AE873B;g$0xF2C3B9FB;Q c6;g$0xD28B0ADB;g$0xF2AE897B;g$0xF2D339FB;Q c7;g$0xD28EA8BB;g$0xF2AE89DB;g$0xF2C439FB;Q c8;g$0xD28A9B1B;g$0xF2AE88BB;g$0xF2D539FB;Q c9;g$0xD28D5F7B;g$0xF2AE891B;g$0xF2C5B9FB;Q ca;g$0xD29AEC5B;g$0xF2AE8ADB;g$0xF2C539FB;Q cb;g$0xD28CBBBB;g$0xF2AF309B;g$0xF2CB99FB;Q cc;g$0xD289F75B;g$0xF2AF303B;g$0xF2DB19FB;Q cd;g$0xD28B787B;g$0xF2AF315B;g$0xF2C899FB;Q ce;g$0xD2898D9B;g$0xF2AF30FB;g$0xF2D899FB;Q cf;g$0xD29CDA3B;g$0xF2AF2F1B;g$0xF2D999FB;Q cg;g$0xD286597B;g$0xF2AF2FDB;g$0xF2CA19FB;Q ch;g$0xD29DEB9B;g$0xF2AF2F7B;g$0xF2C919FB;Q ci;g$0xD281733B;g$0xF2AF337B;g$0xF2C919FB;Q cj;g$0xD299DEDB;g$0xF2AF331B;g$0xF2C899FB;Q ck;g$0xD28EDA9B;g$0xF2AD427B;g$0xF2CA79FB;Q cl;g$0xD29389DB;g$0xF2AD433B;g$0xF2CAF9FB;Q cm;g$0xD29BF7BB;g$0xF2AD437B;g$0xF2CBF9FB;Q cn;g$0xD283389B;g$0xF2AD411B;g$0xF2DAF9FB;Q co;g$0xD285FCFB;g$0xF2AD417B;g$0xF2CB79FB;Q cp;g$0xD28BDE5B;g$0xF2AD41BB;g$0xF2CAF9FB;Q cq;g$0xD297969B;g$0xF2AD3F9B;g$0xF2CB79FB;Q cr;g$0xD29F2AFB;g$0xF2AD3FDB;g$0xF2CBF9FB;Q cs;g$0xD298C77B;g$0xF2ADEAFB;g$0xF2D059FB;Q ct;g$0xD296DC9B;g$0xF2ADEA9B;g$0xF2C059FB;Q cu;g$0xD29021BB;g$0xF2ADEA5B;g$0xF2C059FB;Q cv;g$0xD2880C7B;g$0xF2ADE99B;g$0xF2DDD9FB;Q cw;g$0xD28B3A9B;g$0xF2ADE93B;g$0xF2D0D9FB;Q cx;g$0xD2894FBB;g$0xF2ADE8DB;g$0xF2C0D9FB;Q cy;g$0xD281BB5B;g$0xF2ADE89B;g$0xF2C059FB;Q cz;g$0xD29EF6FB;g$0xF2ADE81B;g$0xF2CFD9FB;Q d0;g$0xD28D90DB;g$0xF2AC1F9B;g$0xF2DEB9FB;Q d1;g$0xD2912EBB;g$0xF2AC1FFB;g$0xF2CFB9FB;Q d2;g$0xD28D211B;g$0xF2AC1EDB;g$0xF2C0B9FB;Q d3;g$0xD28FE57B;g$0xF2AC1F3B;g$0xF2D139FB;Q d4;g$0xD2847B5B;g$0xF2AC1E3B;g$0xF2D0B9FB;Q d5;g$0xD29C661B;g$0xF2AC1D5B;g$0xF2CE39FB;Q d6;g$0xD29F2A7B;g$0xF2AC1DBB;g$0xF2DEB9FB;Q d7;g$0xD28AC75B;g$0xF2AC227B;g$0xF2C139FB;Q d8;g$0xD28CB23B;g$0xF2AC22DB;g$0xF2D139FB;Q d9;g$0xD298573B;g$0xF2ACC81B;g$0xF2C519FB;Q da;g$0xD299A07B;g$0xF2ACC8DB;g$0xF2C399FB;Q db;g$0xD29CCE9B;g$0xF2ACC87B;g$0xF2D699FB;Q dc;g$0xD283F93B;g$0xF2ACC99B;g$0xF2D499FB;Q dd;bs:A$8649245,F;Q	df;bt:A$9067831,F;Q	df;bu:A$8953029,F;Q	df;bv:A$8638062,F;Q	df;bw:A$8965354,F;Q	df;bx:A$8398486,F;Q	df;by:A$9065352,F;Q	df;bz:A$8586881,F;Q	df;c0:A$9074315,F;Q	df;c1:A$8646801,F;Q	df;c2:A$8533453,F;Q	df;c3:A$8545393,F;Q	df;c4:A$8959873,F;Q	df;c5:A$8544986,F;Q	df;c6:A$8796114,F;Q	df;c7:A$8487519,F;Q	df;c8:A$8644837,F;Q	df;c9:A$8401125,F;Q	df;ca:A$8592207,F;Q	df;cb:A$8572677,F;Q	df;cc:A$8825046,F;Q	df;cd:A$8842196,F;Q	df;ce:A$8778210,F;Q	df;cf:A$8992791,F;Q	df;cg:A$8400506,F;Q	df;ch:A$8645244,F;Q	df;ci:A$8954023,F;Q	df;cj:A$8994910,F;Q	df;ck:A$8992767,F;Q	df;cl:A$9035292,F;Q	df;cm:A$8400999,F;Q	df;cn:A$8394202,F;Q	df;co:A$9032687,F;Q	df;cp:A$8730351,F;Q	df;cq:A$8545182,F;Q	df;cr:A$9027454,F;Q	df;cs:A$8925436,F;Q	df;ct:A$8959337,F;Q	df;cu:A$8778283,F;Q	df;cv:A$8808976,F;Q	df;cw:A$8546509,F;Q	df;cx:A$8453898,F;Q	df;cy:A$8807967,F;Q	df;cz:A$8396465,F;Q	df;d0:A$8645848,F;Q	df;d1:A$8647644,F;Q	df;d2:A$8647964,F;Q	df;d3:A$8452425,F;Q	df;d4:A$8794115,F;Q	df;d5:A$8647886,F;Q	df;d6:A$8512433,F;Q	df;d7:A$9039155,F;Q	df;d8:A$9045684,F;Q	df;d9:A$8806164,F;Q	df;da:A$8901802,F;Q	df;db:A$8901728,F;Q	df;dc:A$8409473,F;Q	df;dd:A$8787806,F;Q	df;de:A$8965022,F;df:N	I,dg;A$3,j;A$1,H;Q	di;dg:J$32,I,j;D	j,j;C(l)(j),j;N	j,dh;A$3,j;A$1,H;Q	di;dh:R$32,K;A$2,j;A$3,t;w	EQ,j,t,j;A$5,H;di:
A	E,m+0(FP)
C	d,116a;N	G,dj;D	W,d;C	F,(l)(d);A	K,G;A	j,F;A	f,L;A	f,P;A	f,T;A$9742251,Y;A	H,K;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;S(Y,W),48a;O ·gcasmFwdFn15275(SB)
A	m+0(FP),d
C	40(d),j;U	j,dl;Q	dk;dj:V$12,d,t;D	t,t;C	G,(l)(t);V$16,d,t;D	t,t;C	F,(l)(t);V$16,d,W;A	j,F;A	f,L;A	f,P;A	f,T;A$9740193,Y;A	K,d;A	H,K;A	G,j;A	d,G;A	j,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;S(Y,W),48a;O ·gcasmFwdFn15275(SB)
A	m+0(FP),d
C	40(d),j;U	j,dl;dk:
Z(c)
dl:C	116a,E;C	E,80(d)
Z(c)

TEXT ·Fn15381(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	a8;a0:A	32(E),F;V$32,G,G;C	G,80(E);A	·_consts+1072(SB),G;C(F)(G),G;q	56(E),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a6
A	E,m+0(FP)
C	I,l0+8(FP)
A(y),K;A$60,I;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a1;U	E,a3;A	32(K),G;J$32,E,F;D	F,F;A	f,(G)(F);D	E,H;A	f,(G)(H);J$56,E,H;D	H,H;C	f,(G)(H);J$48,E,H;D	H,H;A	f,(G)(H);J$40,E,H;D	H,H;A	f,(G)(H);J$24,E,H;D	H,H;A	f,(G)(H);J$16,E,H;D	H,H;A	f,(G)(H);J$8,E,H;D	H,H;A	f,(G)(H)
C	l0+8(FP),H
C	H,(G)(F);J$4,E,F;D	F,F;A$11,H;C	H,(G)(F);A	·_consts+1080(SB),F;C(G)(F),F;U	F,a3;A	·_consts+1088(SB),F;C(G)(F),G;U	G,a3;q	56(K),(F,H);s	H,G;AB	a5;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),I;s	I,G;k	a4;C	E,36a;A(y),G;A	E,I;A	K,E;O(G)
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:C	36a,E;a3:C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a4:A	G,E;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:AS$0;Q	a8

TEXT ·Fn1544(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;N	I,a0;A	f,H;Q	a2;a0:D	I,H;C(F)(H),H;N	H,a1;A	f,H;Q	a2;a1:D	H,H;C(F)(H),H;a2:
A	E,m+0(FP)
U	H,a3;J$12,H,H;D	H,H;C(F)(H),H;U	H,a6;Q	a5;a3:A$11,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4;A$-1,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:J$4,H,L;D	L,L;C(F)(L),L;R$1,L;u	a7;J$24,H,H;D	H,H;C(F)(H),H;N	H,a5;a6:A	f,H;a7:U	H,ag
C	I,l0+8(FP)
C	K,l1+12(FP)
A	·_consts+128(SB),L;J$36,H,P;D	P,P;C(F)(L),L;C(F)(P),P;N	P,a8;A	f,G;Q	ad;a8:J$16,P,T;D	T,T;C(F)(T),Y;R	L,Y;k	a9;A$1,G;Q	ad;a9:r$1,Y,W;R$0,W;w	EQ,Y,f,Y;U	Y,aa;A	f,G;Q	ad;aa:C	H,72a;C	L,68a;A	T,80a;J$8,P,G;D	G,G;C(F)(G),I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15581(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;N	E,ab;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	72a,H;A	f,G;Q	ad;ab:A	80a,H;C(F)(H),L;U	L,ac;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	72a,H;A$1,G;Q	ad;ac:C	68a,L;C	L,(F)(H);A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	72a,H;A$1,G;ad:U	G,ag;J$8,H,L;D	L,L;C(F)(L),L;A$8792282,P;R	P,L;k	ae;A$1,G;Q	ak;ae:N	L,af;A	f,G;Q	ak;af:A$8792282,G;Q	ai;ag:A	I,G;A	f,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1768(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4;A	f,E
C E,r0+16(FP)
Z(c)
ah:J$1,L,L;J$1,G,G;ai:D	L,P;X(F)(P),P;D	G,T;X(F)(T),T;R	P,T;k	aj;N	P,ah;A$1,G;Q	ak;aj:A	f,G;ak:U	G,ag;J$12,H,H;D	H,H;C(F)(H),H;U	H,ag;al:J$4,H,L;D	L,L;C(F)(L),L;R$1,L;k	ay;A	·_consts+128(SB),L;J$36,H,P;D	P,P;C(F)(L),L;C(F)(P),P;N	P,am;A	f,G;Q	ar;am:J$16,P,T;D	T,T;C(F)(T),Y;R	L,Y;k	an;A$1,G;Q	ar;an:r$1,Y,W;R$0,W;w	EQ,Y,f,Y;U	Y,ao;A	f,G;Q	ar;ao:C	H,76a;C	L,64a;A	T,80a;J$8,P,G;D	G,G;C(F)(G),I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15581(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;N	E,ap;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,H;A	f,G;Q	ar;ap:A	80a,H;C(F)(H),L;U	L,aq;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,H;A$1,G;Q	ar;aq:C	64a,L;C	L,(F)(H);A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,H;A$1,G;ar:U	G,ay;J$8,H,L;D	L,L;C(F)(L),L;A$9090332,P;R	P,L;k	as;A$1,G;Q	ax;as:N	L,at;A	f,G;Q	ax;at:A$9090332,G;Q	av;au:J$1,L,L;J$1,G,G;av:D	L,P;X(F)(P),P;D	G,T;X(F)(T),T;R	P,T;k	aw;N	P,au;A$1,G;Q	ax;aw:A	f,G;ax:N	G,az;ay:J$24,H,H;D	H,H;C(F)(H),H;N	H,al;Q	ag;az:A	I,G;A	H,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1768(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4;A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn15471(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;D	I,I;C(K)(I),G;D	G,F;X(K)(F),F;V$48,F,H;r$255,H,H;R$9,H;AZ	a0;A$1,E;Q	a9;a0:J$1,G,H;D	H,H;X(K)(H),H;V$48,H,L;r$255,L,L;R$9,L;AZ	a1;J$1,G,G;Q	a7;a1:R$48,F;k	a2;A$1,E;Q	a9;a2:J$2,G,L;D	L,L;X(K)(L),L;V$48,L,L;r$255,L,L;R$9,L;AZ	a3;J$2,G,G;Q	a7;a3:R$49,F;k	a4;J$3,G,G;Q	a7;a4:R$50,F;k	a8;R$52,H;AL	a5;J$3,G,G;Q	a7;a5:R$53,H;u	a6;A$1,E;Q	a9;a6:J$3,G,G;a7:C	G,(K)(I);A	f,E;Q	a9;a8:A$1,E;a9:
C E,r0+16(FP)
Z(c)

TEXT ·Fn15575(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;V$1024,F,H;A	32(E),L;C	H,80(E);U	I,aa;AJ	I,H,P;AP$3,P;u	a0;A	H,K;A$1023,P;Q	ao;a0:AP$3,I;k	a1;A	H,K;A$1023,G;Q	a5;a1:D	I,P;X(L)(P),P;D	H,T;n	P,(L)(T);U	P,a9;J$1,I,P;V$1023,F,T;AP$3,P;k	a2;A	H,K;A	P,I;A	T,H;A$1022,G;Q	a5;a2:D	P,P;X(L)(P),P;D	T,Y;n	P,(L)(Y);U	P,a8;J$2,I,P;V$1022,F,T;AP$3,P;k	a3;A	H,K;A	P,I;A	T,H;A$1021,G;Q	a5;a3:D	P,P;X(L)(P),P;D	T,Y;n	P,(L)(Y);U	P,a7;J$3,I,P;V$1021,F,T;AP$3,P;k	a4;A	H,K;A	P,I;A	T,H;A$1020,G;Q	a5;a4:D	P,P;X(L)(P),P;D	T,Y;n	P,(L)(Y);U	P,a6;V$1020,F,P;J$4,I,I;A	H,K;A	P,H;A$1019,G;a5:D	I,P;X(L)(P),P;N	P,an;Q	ac;a6:A	H,K;A$1020,G;A	T,H;Q	ac;a7:A	H,K;A$1021,G;A	T,H;Q	ac;a8:A	H,K;A$1022,G;A	T,H;Q	ac;a9:A	H,K;A$1023,G;Q	ac;aa:A	f,I;ab:C	F,80(E);A	I,E
C E,r0+16(FP)
Z(c)
ac:
A	E,m+0(FP)
C	F,72a;C	K,76a;U	G,ad;A	L,80a;A	H,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	76a,K;C	72a,F;A	80a,L;ad:V$1,F,G;D	G,G;n	f,(L)(G);A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	72a,K;J	E,K,G
A	m+0(FP),F
A	32(F),H;V$1024,G,G;U	E,ae;C	76a,L;Q	al;ae:D	G,L;X(H)(L),L;R$47,L;u	af;A$9510092,L;Q	ah;af:C	76a,L;R	L,G;k	ag;V$1023,K,G;D	G,G;n	f,(H)(G);Q	ah;ag:D	G,G;n	f,(H)(G);ah:A	·_consts+1096(SB),G;C(H)(G),G;q	56(F),(H,P);s	P,G;AB	ak;J	G<<4,H,G;q(G),(E,y);A	Ty6(SB),I;s	I,E;k	aj;A(y),K;A	F,E;A	L,I;O(K)
A	m+0(FP),K
C	40(K),G;N	G,ai;C	72a,F;A	E,I;A	K,E;Q	ab;ai:A	f,E
C E,r0+16(FP)
Z(c)
aj:A	Ty1(SB),K;O	Tsig(SB);ak:O	Tbnd(SB);al:D	G,P;X(H)(P),P;R$47,P;u	af;V$1,G,G;R	L,G;AL	al;Q	ae;am:A	Y,I;A	P,G;an:D	I,P;C(L)(P),P;A$16843008,T;V	P,T,Y;AC	P,Y,Y;A$-2139062144,W;r	W,Y,Y;A$2139062144,W;AI	W,Y;k	ap;D	H,Y;C	P,(L)(Y);V$4,G,P;J$4,H,H;J$4,I,Y;R$3,P;AL	am;A	Y,I;ao:N	P,ar;Q	as;ap:A	G,P;Q	ar;aq:V$1,P,P;J$1,I,I;ar:D	I,T;X(L)(T),T;D	H,Y;n	T,(L)(Y);U	T,at;J$1,H,H;R$1,P;k	aq;as:A	f,G;Q	ac;at:A	P,G;Q	ac

TEXT ·Fn15606(SB),$112-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;U	H,a4
C	I,l0+8(FP)
C	H,68a;J$16,H,L;D	L,L;A	L,80a;C(F)(L),P;U	P,a1;J$12,H,T;D	T,T;C(F)(T),T;Af$2,T,G;U	G,a0;A	F,88a;A	P,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	l0+8(FP),I
A	88a,F;C	68a,H;A	80a,L;a0:A	·_consts+1064(SB),G;C(F)(G),G;q	56(E),(P,T);C(F)(L),F;s	T,G;AB	ae;J	G<<4,P,G;q(G),(G,y);A	Ty7(SB),P;s	P,G;k	ad;A(y),K;A	F,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F
C	l0+8(FP),I
C	68a,H;A	80a,L;a1:J$20,H,P;D	P,P;C(F)(P),T;U	T,a3;J$12,H,Y;D	Y,Y;C(F)(Y),Y;Af$2,Y,G;U	G,a2;A	F,96a;A	P,72a;A	T,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	l0+8(FP),I
A	96a,F;C	68a,H;A	80a,L;A	72a,P;a2:A	·_consts+1064(SB),G;C(F)(G),G;q	56(E),(T,Y);C(F)(P),F;s	Y,G;AB	ac;J	G<<4,T,G;q(G),(G,y);A	Ty7(SB),P;s	P,G;k	ab;A(y),K;A	F,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F
C	l0+8(FP),I
C	68a,H;A	80a,L;a3:A	f,(F)(L);J$8,H,G;D	G,G;A	f,(F)(G);D	H,G;A	f,(F)(G);A	·_consts+1064(SB),G;C(F)(G),G;q	56(E),(F,L);s	L,G;AB	aa;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a9;A(y),K;A	H,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F
C	l0+8(FP),I
a4:A	·_consts+1064(SB),G;C(F)(G),G;q	56(E),(F,H);s	H,G;AB	a8;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a7;A(y),K;O(K)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:
Z(c)
a6:
Z(c)
a7:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);AS$0

TEXT ·Fn15698(SB),$48-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	ad;a0:
A	E,m+0(FP)
A	32(E),L;V$32,H,H;C	H,80(E);J$188,I,H;D	H,H;C(L)(H),H;U	H,a1;J$112,I,G;D	G,G;q	56(E),(F,P);C(L)(G),I;s	P,H;AB	ac;J	H<<4,F,G;q(G),(G,y);A	Ty9(SB),F;s	F,G;k	ab;A(y),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a8;Q	a5;a1:J$108,I,H;D	H,H;C(L)(H),H;U	H,a7;J$12,K,P;D	P,P;J$112,I,T;D	T,T;J$8,K,Y;D	Y,Y;D	K,W;C(L)(W),W;C(L)(P),P;C(L)(T),T;C(L)(Y),K;R$4,W;u	a2;R$23,W;k	a3;a2:R$1,P;A$1,P;A$2,Y;w	EQ,P,Y,P;Q	a4;a3:R$1,P;A$3,Y;A$4,W;w	EQ,Y,W,P;a4:J$20,I,Y;D	Y,Y;q	56(E),(W,d);C(L)(Y),F;s	d,H;AB	aa;J	H<<4,W,H;q(H),(H,y);A	Ty11(SB),I;s	I,H;k	a9;A(y),H;A	T,I;A	P,G;O(H)
A	m+0(FP),H
C	40(H),L;U	L,a6;a5:
Z(c)
a6:A	H,G;Q	a8;a7:A	E,G;a8:C	80(G),E;J$32,E,E;C	E,80(G)
Z(c)
a9:A	H,E;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn16022(SB),$144-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),F;C	80(E),H;C	H,112a;V$16,H,L;C	L,116a;C	L,80(E);V$4,H,L;D	L,L;A	L,128a;C	f,(F)(L);J$36,G,L;D	L,L;A	L,120a;C(F)(L),F;V$4,H,I;A	G,K;A	F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn15902(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),W
C	l3+20(FP),d
D	d,d;C(W)(d),d;V$1000,d,d;A	120a,j;C(W)(j),K;A	128a,j;C(W)(j),H;R$11,d;AL	a0;A	·_consts+1104(SB),l;J	d<<2,l,d;D	d,d;C(W)(d),d;Q	a1;a0:A$8650182,d;a1:C	112a,j;V$12,j,j;D	j,j;C	d,(W)(j);C	116a,Y;D	Y,j;C	H,(W)(j)
C	l0+8(FP),I
C	l1+12(FP),G
A$2,F;A	d,L;A	f,P;A$9814548,T;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn15910(SB)
A	m+0(FP),E
C	40(E),W;N	W,a2;A	32(E),G;A	128a,F;C(G)(F),I;U	I,a3;A	·_consts+1064(SB),F;C(G)(F),G;q	56(E),(F,H);s	H,G;AB	a6;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a5;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;U	G,a4;a2:
Z(c)
a3:A	E,K;a4:C	112a,E;C	E,80(K)
Z(c)
a5:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);AS$0

TEXT ·Fn16060(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0;A	32(E),K;A	f,G;Q	a3;a0:A	f,E;a1:
C E,r0+16(FP)
Z(c)
a2:J$1,G,G;a3:J	I,G,F;D	F,F;X(K)(F),F;U	F,a0;C	G,68a;V$9,F,H;R$1,H;AZ	a4;R$13,F;k	a2;a4:
A	E,m+0(FP)
A E,8a;C I,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;U	E,a0;A	32(K),I;C	68a,K;J	K,E,K;D	K,G;X(I)(G),G;J$1,K,K;Q	a7;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:J$1,K,K;a7:R$13,G;AL	a8;C	G,G;r$31,G,G;A$1,F;Af	G,F,G;A$9728,H;AP	H,G;u	a8;V$1,K,G;D	G,G;A$32,H;n	H,(I)(G);a8:D	K,G;X(I)(G),G;N	G,a6;Q	a1

TEXT ·Fn16096(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;N	I,a0;A$-1,E;Q	af;a0:A	32(E),F;J$4,I,H;D	H,H;C(F)(H),L;N	L,a1;A	f,L;Q	a2;a1:D	L,L;C(F)(L),L;D	L,L;C(F)(L),L;a2:N	L,a3;A$-1,E;Q	af;a3:J$8,L,L;D	L,L;C(F)(L),L;N	L,a4;A$-1,E;Q	af;a4:
A	E,m+0(FP)
C	I,l0+8(FP)
A	H,96a;J$4,L,L;D	L,L;C(F)(L),L;R$13,L;u	a5;R$14,L;u	a7;R$15,L;k	a6;a5:A	f,K;Q	a9;a6:A$-1,E;Q	af;a7:D	I,H;C(F)(H),F;J$28,I,G;A	F,I;A$1,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn15539(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,ad;AG$31,E,a8;A$-1,E;Q	af;a8:A	32(F),G
C	l0+8(FP),I
A	G,F;A	E,K
A	m+0(FP),E
a9:C	K,84a;D	I,G;A	G,88a;C(F)(G),I;A$9358281,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15573(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ad;AG$31,E,aa;A$-1,E;Q	af;aa:A	32(G),F
C	l0+8(FP),H
J$16,H,H;D	H,H;C	84a,L;J	E,L,L;C(F)(H),H;U	H,ac;C	L,80a;A	88a,H;C(F)(H),I;A	G,E;A$9843598,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15573(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ad;AG$31,E,ab;A$-1,E;Q	af;ab:A	32(G),F;C	80a,K;J	E,K,L;ac:C	L,76a;A	96a,K;C(F)(K),I;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn15479(SB)
A	m+0(FP),K
C	40(K),K;U	K,ae;ad:A	f,E
C E,r0+16(FP)
Z(c)
ae:C	76a,E;af:
C E,r0+16(FP)
Z(c)

TEXT ·Fn16113(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	I,a0;A	32(E),G;J$12,I,F;D	F,F;C(G)(F),F;N	F,af;Q	a2;a0:A$-1,E;a1:
C E,r0+16(FP)
Z(c)
a2:A	f,I;a3:N	I,a4;A$-1,E;Q	a1;a4:J$4,I,F;D	F,F;C(G)(F),H;R$18,H;k	a5;A$-1,E;Q	a1;a5:J$32,I,H;D	H,H;C(G)(H),H;N	H,a6;A$-1,E;Q	a1;a6:A	·_consts+1072(SB),L;C(G)(L),G;q	56(E),(L,P);s	P,G;AB	ae;J	G<<4,L,G;q(G),(G,y);A	Ty6(SB),L;s	L,G;k	ad
A	E,m+0(FP)
C	K,l1+12(FP)
C	I,80a;A	F,88a;C	H,72a;A(y),K;A$92,I;O(K)
A	m+0(FP),K
C	40(K),G;N	G,ab;N	E,a7;A$-1,E;Q	a1;a7:C	E,84a;A	32(K),F;A	F,96a;J$16,E,I;A	K,E;A	f,K;A$76,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);C	84a,I;J$56,I,F;D	F,F
C	l1+12(FP),H
A	96a,L;C	H,(L)(F);J$12,I,F;D	F,F;C	f,(L)(F);J$4,I,F;D	F,F;A	f,(L)(F);D	I,F;C	72a,H;C	H,(L)(F);A	88a,F;C(L)(F),F;R$18,F;k	a8
A	m+0(FP),G
A$-1,E;Q	aa;a8:
A	m+0(FP),E
C	80a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn16112(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ab;AG$31,E,a9;C	84a,I;Q	aa;a9:A	32(G),K;C	84a,I;J$40,I,F;D	F,F;C(K)(F),K;R$0,K;A$-1,K;w	GT,K,E,E;aa:C	E,76a;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn16111(SB)
A	m+0(FP),K
C	40(K),K;U	K,ac;ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:C	76a,E;Q	a1;ad:A	G,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:J$4,F,H;D	H,H;C(G)(H),H;R$1,H;u	ag;J$24,F,F;D	F,F;C(G)(F),F;N	F,af;Q	a2;ag:A	F,I;Q	a3

TEXT ·Fn16172(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	I,a2;U	K,a1;A	32(E),G;A$8792038,F;R	F,K;k	a0;A$1,F;Q	a7;a0:A	K,F;A$8792038,H;Q	a5;a1:A	f,E;Q	a3;a2:A	f,E;a3:
C E,r0+16(FP)
Z(c)
a4:J$1,K,K;J$1,H,H;a5:D	K,L;X(G)(L),L;D	H,P;X(G)(P),P;R	L,P;k	a6;N	L,a4;A	F,K;A$1,F;Q	a7;a6:A	F,K;A	f,F;a7:N	F,a8;J$56,I,F;D	F,F;C(G)(F),F;U	F,ae;J$60,I,H;D	H,H;C(G)(H),H;R$0,H;AW	ae;A	H,L;A	f,P;A	f,T;Q	aa;a8:A$8994066,E;Q	a3;a9:J$4,P,P;aa:J	P,F,Y;D	Y,Y;C(G)(Y),Y;U	Y,ad;J$12,Y,H;D	H,H;C(G)(H),H;R	H,K;k	ab;A$1,H;Q	az;ab:N	H,ac;A	f,H;Q	az;ac:A	K,W;Q	ax;ad:J$1,T,T;R	T,H;AT	a9;ae:J$88,I,F;D	F,F;C(G)(F),F;U	F,ag;J$4,F,H;D	H,H;C(G)(H),H;U	H,af;J$16,F,L;D	L,L;C(G)(L),L;D	K,P;X(G)(P),P;A$15104,T;AJ	L,T,T;AV$17,L,L;U	P,ah;J$1,K,Y;Q	av;af:A	f,E;Q	a3;ag:A	f,E;Q	a3;ah:D	F,P;C(G)(P),P;A$81,Y;Aq	T,Y,Y;J	T<<3,T,T;J	L,T,L;V$1,H,H;AV$25,L,L;J	L<<2,L,L;J	L,Y,L;AV$25,L,L;J	L<<2,L,L;AJ	L,Y,T;AV$18,L,Y;J	T,Y,T;AJ	L,T,L;AV$6,T,Y;J	L,Y,L;AJ	T,L,T;AV$27,L,Y;J	T,Y,T;AJ	L,T,L;AV$8,T,T;J	L,T,L;r	L,H,T;Af$2,T,Y;J	Y<<2,Y,Y;J	P,Y,Y;D	Y,W;C(G)(W),W;U	W,ai
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,68a;C	P,84a;C	L,80a;C	H,64a;C	T,76a;A	f,I;Q	ak;ai:A	f,E;Q	a3;aj:A	d,W;A	j,I;ak:AC$-2147483648,L,d;R	d,W;k	ao;C	Y,72a;C	I,60a;J$4,Y,W;D	W,W;J$12,F,d;D	d,d;C(G)(W),W;C(G)(d),d;U	d,al;R	W,K;k	al;J$8,Y,d;D	d,d;C(G)(d),d;N	d,al;J$12,Y,d;D	d,d;C(G)(d),d;U	d,as;al:A	W,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,am;A	G,E;C	60a,I
C	l1+12(FP),K
C	64a,H;C	80a,L;C	84a,P;C	76a,T;C	72a,Y;A	F,G;C	68a,F;Q	ao;am:C	72a,H;J$8,H,L;D	L,L;C(F)(L),L;U	L,an;A	G,E;C	60a,I
C	l1+12(FP),K
C	80a,L;C	84a,P;C	76a,T;A	H,Y;A	F,G;C	68a,F;C	64a,H;Q	ao;an:J$12,H,L;D	L,L;C(F)(L),L;U	L,at;A	G,E;C	60a,I
C	l1+12(FP),K
C	80a,L;C	84a,P;C	76a,T;A	H,Y;A	F,G;C	68a,F;C	64a,H;ao:J	I,T,W;J$1,W,d;AP	H,d;u	ap;J$20,Y,Y;Q	aq;ap:A	P,Y;aq:D	Y,d;C(G)(d),d;U	d,ar;J$1,I,j;V	d,W,W;J$1,W,W;r	H,W,W;R	j,W;AB	aj;A	f,E;Q	a3;ar:A	f,E;Q	a3;as:A	Y,H;A	G,F;at:J$16,H,I;D	I,I;C(F)(I),E;Q	a3;au:J$1,Y,Y;A	T,I;A	P,T;A	I,P;av:r$255,P,P;J	T,P,P;J	P<<3,P,P;J	L,P,L;D	Y,T;X(G)(T),T;AV$25,L,L;J	L<<2,L,L;N	T,au;A	P,T;Q	ah;aw:J$1,H,H;J$1,K,K;ax:D	H,d;X(G)(d),d;D	K,j;X(G)(j),j;R	d,j;k	ay;N	d,aw;A	W,K;A$1,H;Q	az;ay:A	W,K;A	f,H;az:N	H,b0;A	L,H;Q	ad;b0:J$8,Y,I;D	I,I;C(G)(I),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn16286(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),H;J$940,I,L;D	L,L;C(H)(L),P;J$352,P,T;D	T,T;C(H)(T),Y;J$1,Y,Y;C	Y,(H)(T);R$3,Y;AY	a9;N	I,a0;A	f,P;Q	a2;a0:D	I,P;C(H)(P),P;U	P,a1;A	f,P;Q	a2;a1:J$2008,I,P;D	P,P;A(H)(P),P;a2:AG$12,P,a3;C(H)(L),P;Q	a9;a3:A	L,80a;N	I,a4;A	f,H;Q	a7;a4:D	I,P;C(H)(P),P;U	P,a5;A	f,H;Q	a7;a5:J$48,I,P;D	P,P;C(H)(P),P;N	P,a6;J$44,I,P;D	P,P;C(H)(P),H;Q	a7;a6:A	P,I;A E,8a;C I,16a;O ·gcasmFwdFn14761(SB);C 24a,E;A	E,H
A	m+0(FP),E
a7:A	H,I;A$47,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17205(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,ab;A	32(H),I;A	80a,K;C(I)(K),K;J$284,K,G;D	G,G;C(I)(G),F;R	F,E;AY	a8;A	H,E;A	K,P;A	I,H
C	l0+8(FP),I
Q	a9;a8:C	E,(I)(G);A	H,E;A	K,P;A	I,H
C	l0+8(FP),I
a9:J$352,P,K;D	K,K;C(H)(K),K;R$13,K;AB	aa;A	f,E;Q	ad;aa:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,ab;A$9134311,I;A$372,K;A$8769419,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ab
C	l0+8(FP),I
A$-1,K;A$312,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,ac;ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:A$-1,E;ad:
C E,r0+16(FP)
Z(c)

TEXT ·Fn16316(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$296,I,H;D	H,H;C(F)(H),H;N	H,a3;AG$31,G,a0;A$59,K;A$237,G;Q	a5;a0:
C	G,l2+16(FP)
J$292,I,H;D	H,H;C(F)(H),I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;R$0,E;AT	a1;A	F,E;A$64,K;A$786691,G;Q	a5;a1:
C	l2+16(FP),I
R	I,E;u	a2;A	F,E;A$64,K;A$786691,G;Q	a5;a2:A$1,E;Q	a8;a3:A	H,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;U	E,a4;A$1,E;Q	a8;a4:A	F,E;A$70,K;A$786691,G;a5:C	G,84a;C	K,80a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A$9133198,I;C	80a,K;A$9117916,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6
C	l0+8(FP),I
A$80,K;C	84a,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a7;a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	f,E;a8:
C E,r0+24(FP)
Z(c)

TEXT ·Fn16341(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;J$2016,I,L;D	L,L;C(H)(L),L;R$0,K;A$64,P;A$32,T;w	NE,P,T,P;AP	L,P;u	a0
C	I,l0+8(FP)
C	80(E),F;C	F,92a;V$16,F,L;C	L,80(E);V$8,F,L;D	L,L;A	L,96a;A	f,(H)(L);V$8,F,G;A	f,I;A$1000000000,K;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),E
A	32(E),F;A	96a,H;A(F)(H),H
C	l2+16(FP),L
D	L,P
C	l0+8(FP),T
J$4,T,T;D	T,T;J$4,L,K;Am$1,H,H;A$-8543223759426509416,L;UMULH	L,H,H;Am$28,H,L;AV$16,L,Y;AJ	H>>28,Y,H;A$4278255360,Y;r	Y,H,H;AV$8,L,L;AJ	H>>8,L,H;C	92a,L;C	L,80(E);C	H,(F)(P);C(F)(T),H;D	H,H;C(F)(H),I;A$28,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn19282(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),I;Q	a3;a0:J$4,I,L;D	L,L;C(H)(L),L;D	L,L;C(H)(L),I;A	G,K;A	T,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn19282(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;U	L,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(H),I;a3:R$0,E;AW	a6
C	l3+20(FP),K
R$1,K;k	a4;A$91288358664752964,K;Q	a5;a4:R$2,K;k	a6;A$19230764626825028,K;a5:
C	l2+16(FP),G
J$24,G,G;D	G,G;A	K,(I)(G);a6:
C E,r0+24(FP)
Z(c)

TEXT ·Fn16387(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$24,K,H;D	H,H;C(F)(H),H;D	H,L;AH	L,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;AH	F0,L;R$1,L;u	a0;A	f,I;Q	a5;a0:RBITW	H,H;CLZW	H,H;V$6,H,L;R$20,L;AY	a1;R$4,H;AT	a4;a1:J	H<<2,I,I;J$736,I,K;D	K,K;C(F)(K),K;N	K,a2;A	f,E;Q	a8;a2:J$36,K,H;D	H,H;C(F)(H),H;U	H,a3;J$20,K,H;D	H,H;C(F)(H),H;N	H,a3;J$40,K,K;D	K,K;C(F)(K),H;J$1,H,H;C	H,(F)(K);a3:J$736,I,I;D	I,I;C(F)(I),I;Q	a5;a4:R$5,H;u	a6;A	f,I;a5:D	G,K;C	I,(F)(K);Q	a7;a6:
A	E,m+0(FP)
C	G,l2+16(FP)
D	I,H;C(F)(H),H;J$672,I,L;D	L,L;C(F)(L),G;A	H,I;A$9260975,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18049(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,aa;A	32(F),I
C	l2+16(FP),K
D	K,K;C	E,(I)(K);U	E,a9;a7:A$1,E;a8:
C E,r0+24(FP)
Z(c)
a9:A	f,E
C E,r0+24(FP)
Z(c)
aa:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn16468(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	I,a4;A	32(E),H;D	I,L;C(H)(L),L;N	L,a3
A	E,m+0(FP)
C	I,l0+8(FP)
U	K,a2;U	G,a1;R$2,G;AY	a0;A	f,F;Q	a9;a0:A$1,E;Q	a5;a1:A$3939,K;A	f,G;A	f,F;Q	a6;a2:A$3939,K;A	f,G;A	f,F;Q	a6;a3:A$1,E;Q	a5;a4:A$1,E;a5:
C E,r0+24(FP)
Z(c)
a6:C	F,76a;C	G,72a;J$2208,I,F;D	F,F;A	F,80a;C(H)(F),I;A	K,G;A$9133944,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a7;A	32(F),I
C	l0+8(FP),K
J$2212,K,K;D	K,K;C	72a,G;C	G,(I)(K);A	80a,K;C	76a,G;C	G,(I)(K);A	f,E;Q	a5;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	L,F;a9:J	K,F,L;D	L,L;X(H)(L),L;U	L,ac;J	F,L,L;J$1,L,L;R	L,G;AL	a8;u	aa;A$1,E;Q	a5;aa:
C	G,l2+16(FP)
A	K,I;A	G,K;A$9133944,G;A$3948,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a7;N	E,ab;A$1,E;Q	a5;ab:A	32(H),L
C	l0+8(FP),I
A$3951,K;A	L,H
C	l2+16(FP),G
A	E,F
A	m+0(FP),E
Q	a6;ac:A$1,E;Q	a5

TEXT ·Fn16515(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;D	I,F;C(G)(F),H;AG$1,H,a0;A	F,96a;A$9113661,H;Q	aa;a0:AG$0,H,a2;A	K,I;A$8696961,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a1;A$1,I;Q	a8;a1:
A	m+0(FP),E
C	l1+12(FP),K
a2:A	K,I;A$58,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;D	E,H;X(F)(H),H;R$58,H;w	EQ,E,f,H;U	H,a3;A	f,I;Q	a8;a3:
C	l0+8(FP),H
J$12,H,L;D	L,L;C(F)(L),I;N	I,a5;J$16,H,H;D	H,H;C(F)(H),I;N	I,a4;A$1,E;Q	a6;a4:A	G,E;A$92,K;A	f,G
C	l1+12(FP),F
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16434(SB);C 32a,E
A	m+0(FP),H
C	40(H),H;N	H,a7;Q	a6;a5:A	G,E;A$92,K;A	f,G
C	l1+12(FP),F
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn16463(SB);C 32a,E
A	m+0(FP),H
C	40(H),H;N	H,a7;a6:R$0,E;AF	GT,I;Q	a8;a7:A	f,E
C E,r0+16(FP)
Z(c)
a8:A	I,E
C E,r0+16(FP)
Z(c)
a9:C	84a,F;J$1,F,F;C	76a,L;J$1,L,H;A	K,E;A	F,K;aa:C	K,84a;C	H,76a;D	K,K;A	K,88a;n(G)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,72a
A	m+0(FP),E
A	32(E),K;C	76a,G;D	G,G;n(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	72a,F;R	F,E;k	ab;A	88a,H;X(G)(H),H;N	H,a9;A	F,E;Q	ac;ab:A	E,I;A	F,E;A	I,F;ac:R	F,E;k	ad;A$1,I;Q	a8;ad:
C	l1+12(FP),E
A$9113662,I;Q	af;ae:C	80a,F;J$1,F,E;C	68a,F;J$1,F,I;af:C	E,80a;C	I,68a;D	E,F;A	F,88a;n(G)(F),I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,64a
A	m+0(FP),E
A	32(E),K;C	68a,G;D	G,G;n(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	64a,F;R	F,E;k	ag;A	88a,H;X(G)(H),H;N	H,ae;A	F,E;Q	ah;ag:A	E,I;A	F,E;A	I,F;ah:R	F,E;k	ai;A$1,I;Q	a8;ai:A	96a,F;C(G)(F),H;A	K,E
C	l0+8(FP),I
C	l1+12(FP),K
Q	a0

TEXT ·Fn16555(SB),$80-12
M
A m+0(FP),E
n(E),AR;A$2097152,I;STP(E,I),8a;O ·gcasmFwdFn16409(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a0;U	E,a1;A	K,E;A$808,I;A$9122809,K;A$108,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a0;U	E,a1;C	E,68a;A	32(F),I;J$688,E,K;D	K,K;A$304000000000,G;A	G,(I)(K);J$680,E,K;D	K,K;A$1,G;C	G,(I)(K);J$768,E,K;D	K,K;A$-1,G;n	G,(I)(K);A	F,E;A E,8a;O ·gcasmFwdFn19039(SB);A 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a0;A	32(I),F;C	68a,K;J$800,K,H;D	H,H;A$1,L;C	L,(F)(H);J$696,K,H;D	H,H;A	E,(F)(H);A$304000000000,H;J	H,E,H;J$704,K,L;D	L,L;J$728,K,G;s	H,E;A$-1,P;w	HI,P,H,H;A	H,(F)(L);A	I,E;A$2,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18786(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a0;N	E,a2;A	F,E;C	68a,I;A$9122809,K;A$125,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a1;a0:A	f,E
C E,r0+8(FP)
Z(c)
a1:A	f,E
C E,r0+8(FP)
Z(c)
a2:C	68a,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn16610(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$1784,I,F;D	F,F;C(G)(F),F;J$18,F,H;D	H,H;AA(G)(H),H;r$3,H,H;R$1,H;u	a5;R$2,H;u	a4;R$3,H;u	a3;J$60,I,H;D	H,H;C(G)(H),H;R$1,H;k	a0;J$44,F,H;D	H,H;C(G)(H),H;N	H,a2;a0:J$36,F,H;D	H,H;C(G)(H),H;N	H,a1;J$4,I,I;D	I,I;C(G)(I),I;J$972,I,F;D	F,F;C(G)(F),F;D	K,K;C	F,(G)(K);J$964,I,I;D	I,I;C(G)(I),E
C E,r0+16(FP)
Z(c)
a1:D	K,I;C	H,(G)(I);J$40,F,I;D	I,I;C(G)(I),E
C E,r0+16(FP)
Z(c)
a2:D	K,I;C	H,(G)(I);J$48,F,I;D	I,I;C(G)(I),E
C E,r0+16(FP)
Z(c)
a3:D	K,I;A$24119700,K;C	K,(G)(I);A$2,E
C E,r0+16(FP)
Z(c)
a4:D	K,I;A$24119702,K;C	K,(G)(I);A$1,E
C E,r0+16(FP)
Z(c)
a5:D	K,I;A$24119700,K;C	K,(G)(I);A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn1667(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,80a;V$16,H,L;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),L;R$1,L;k	a3;J$56,I,L;D	L,L;X(F)(L),L;J$48,I,P;R$4,L;k	a0;D	P,L;A(F)(L),L;V$8,H,P;D	P,P;A	L,(F)(P);Q	a1;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	P,84a;V$8,H,K;A	P,I;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;U	E,a2;A	32(F),H;C	80a,P;V$8,P,T;D	T,T;A(H)(T),L;A	F,E
C	l0+8(FP),I
C	l1+12(FP),K
A	H,F;a1:J$16,I,H;D	H,H;C(F)(H),H;V$16,H,H;D	H,H;C(F)(H),I;A	K,G;A	L,K;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn1673(SB)
A	m+0(FP),F
C	40(F),H;N	H,a6;Q	a5;a2:A	F,E;A$9,I;A$1,K;C	84a,G;Q	a4;a3:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A$1,I;A	f,K;A	f,G;a4:A	f,F;A	G,H;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,F;a5:C	80a,E;C	E,80(F)
Z(c)
a6:
Z(c)

TEXT ·Fn16752(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),P;J$1784,I,T;D	T,T;C(P)(T),T;J$72,T,T;D	T,T;C(P)(T),T;AI$31,T;u	a2
C	G,l2+16(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	L,l5+28(FP)
J$31,T,P;C	P,88a;A	f,T;Q	a1;a0:A	P,E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),H
a1:C	T,96a;A	H,L;A	F,H;A	G,F;A	K,G;A	T,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn16751(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a5;U	E,a4;C	96a,T;J$1,T,T;C	88a,Y;R	Y,T;k	a0;A	32(P),F;A	P,E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l5+28(FP),L
A	F,P;a2:U	L,a3;J$12,G,F;A$-1116,G;Q	a8;a3:A$1,E;Q	a6;a4:A	f,E;Q	a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:
C E,r0+32(FP)
Z(c)
a7:J$36,G,G;J$28,F,F;a8:A	·_consts+1112(SB),H;J	G,H,H;D	H,H;C(P)(H),H;U	H,a9;A	·_consts+1120(SB),L;J	G,L,L;D	L,L;C(P)(L),L;AP	K,L;u	a9;D	F,L;q	56(E),(T,Y);C(P)(L),L;s	Y,H;AB	ac;J	H<<4,T,H;q(H),(H,y);A	Ty5(SB),P;s	P,H;k	ab;C	G,100a;C	F,92a;A(y),F;A	L,G;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a5;U	E,aa;A	32(F),P;A	F,E
C	l0+8(FP),I
C	l1+12(FP),K
C	100a,G;C	92a,F;a9:AI$36,G;k	a7;A$1,E;Q	a6;aa:A	f,E
C E,r0+32(FP)
Z(c)
ab:A	H,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);AS$0

TEXT ·Fn16761(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),K;J$60,I,G;D	G,G;C(K)(G),G;N	G,a5;J$2144,I,G;D	G,G;C(K)(G),G;U	G,a4;J$2140,I,G;D	G,G;C(K)(G),G;U	G,a3;J$2152,I,G;D	G,G;C(K)(G),G;U	G,a2;J$2148,I,F;D	F,F;C(K)(F),F;U	F,a1;J$608,I,H;D	H,H;C(K)(H),H;J$16,H,L;D	L,L;C(K)(L),L;J$20,H,H;D	H,H;C(K)(H),H;r$4,L,L;r$8,H,H;AC	H,L,H;U	H,a0
C	I,l0+8(FP)
Q	a8;a0:A$1,E;Q	a6;a1:A$1,E;Q	a6;a2:A$1,E;Q	a6;a3:A$1,E;Q	a6;a4:A$1,E;Q	a6;a5:A$1,E;a6:
C E,r0+24(FP)
Z(c)
a7:V$1,F,F;J$1,G,G;a8:D	G,H;X(K)(H),H;U	H,a9;R$1,F;k	a7;Q	aa;a9:U	F,aa;A$1,E;Q	a6;aa:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,ab;A$9123030,I;A$1385,K;A$8543315,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ab
C	l0+8(FP),I
A$47,K;A$157,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,ac;ab:A	f,E
C E,r0+24(FP)
Z(c)
ac:A	f,E;Q	a6

TEXT ·Fn16801(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),F;J$4,I,H;D	H,H;C(F)(H),H;J$444,H,H;D	H,H;C(F)(H),H;N	H,a0;A$2,E;Q	a6;a0:J$464,I,H;D	H,H;C(F)(H),H;U	H,a1;J$596,I,H;D	H,H;C(F)(H),H;U	H,a1;A$2,E;Q	a6;a1:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
R$128,G;k	a2;J$60,I,H;D	H,H;C(F)(H),H;N	H,a2;J$2284,I,H;D	H,H;C(F)(H),H;U	H,a2;J$2436,I,H;D	H,H;C(F)(H),F;N	F,a2;A E,8a;S(I,K),16a;O ·gcasmFwdFn16749(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;R$2,E;AY	a6;A	G,E
C	l1+12(FP),K
a2:A	K,I;A$13172,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A	F,E
C	l1+12(FP),I
A	f,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A$1,E;Q	a6;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A$9121362,I;A$551,K;A$8710083,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4
C	l0+8(FP),I
A$80,K;A$786691,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	f,E;a6:
C E,r0+32(FP)
Z(c)

TEXT ·Fn16815(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),F;J$2620,I,H;D	H,H;C(F)(H),H;U	H,a7
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
R$128,G;k	a0;J$60,I,H;D	H,H;C(F)(H),H;N	H,a0;J$2284,I,H;D	H,H;C(F)(H),H;U	H,a0;J$2436,I,H;D	H,H;C(F)(H),F;N	F,a0;A E,8a;S(I,K),16a;O ·gcasmFwdFn16749(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;R$2,E;AY	a2;A	G,E
C	l1+12(FP),K
a0:A	K,I;A$49,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;U	E,a4;A	F,E
C	l1+12(FP),I
A$2,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a1;A	G,F;Q	a4;a1:A	G,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;U	E,a3;A	32(K),I
C	l0+8(FP),K
J$2616,K,K;D	K,K;A$1,E;C	E,(I)(K);a2:
C E,r0+32(FP)
Z(c)
a3:A	K,F;a4:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a5;A$9121362,I;A$1569,K;A$8821783,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5
C	l0+8(FP),I
A$80,K;A$786691,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A	f,E
C E,r0+32(FP)
Z(c)
a7:A$2,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn16847(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),G;J$8,K,F;D	F,F;C(G)(F),H;R$1,H;k	a2;D	K,K;C(G)(K),H;D	H,L;X(G)(L),L;C	f,(G)(F);A	L,F;J$1,H,H;C	H,(G)(K);V$1,F,K;r$255,K,K;R$4,K;AB	a1;J$1896,I,I;D	I,I;C(G)(I),I;J$768,I,I;D	I,I;X(G)(I),K;R$255,K;k	a0;n	L,(G)(I);a0:A$1,E
C E,r0+32(FP)
Z(c)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9123752,I;A$198,K;A$8762510,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),I
A$47,K;A$232,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3;A	f,E
C E,r0+32(FP)
Z(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9123752,I;A$191,K;A$8762510,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),I
A$50,K;A$110,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn16860(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),G;J$936,I,F;D	F,F;AD	K,(G)(F);J$930,I,F;D	F,F;AD	K,(G)(F);J$1896,I,F;D	F,F;C(G)(F),F;J$724,F,F;D	F,F;C	K,(G)(F);A E,8a;S(I,K),16a;O ·gcasmFwdFn16345(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),F
C	l0+8(FP),H
J$932,H,L;D	L,L;C	E,(F)(L);N	E,a0;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9123752,I;A$637,K;A$8687268,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2
C	l0+8(FP),I
A$80,K;A$314,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;N	L,a2;A	f,E
C E,r0+24(FP)
Z(c)
a0:
C	l2+16(FP),H
D	H,L;C(F)(L),K;J$8,H,H;D	H,H;C(F)(H),F;A	E,I;A	G,E;A	F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn16641(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;R$0,E;AW	a1;A$1,E;Q	a4;a1:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9123752,I;A$644,K;A$8687268,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2
C	l0+8(FP),I
A$47,K;A$108,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	f,E;a4:
C E,r0+24(FP)
Z(c)

TEXT ·Fn16867(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),F;J$900,I,H;D	H,H;C(F)(H),F;U	F,a7
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	K,I;A$65281,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A	F,E
C	l1+12(FP),I
A$2,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a0;A	G,F;Q	a3;a0:A	G,E
C	l1+12(FP),I
A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a1;A	G,F;Q	a3;a1:A	32(G),F
C	l0+8(FP),H
J$828,H,L;D	L,L;C(F)(L),F;J$764,H,K;A	G,E
C	l1+12(FP),I
A	F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18872(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A	32(F),H
C	l0+8(FP),L
J$896,L,P;D	P,P;C(H)(P),G;J$832,L,K;A	F,E
C	l1+12(FP),I
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18872(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A	F,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;N	E,a2;A	K,F;Q	a3;a2:A	K,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;N	E,a6;A	K,F;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A$9123752,I;A$1598,K;A$8894681,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4
C	l0+8(FP),I
A$80,K;A$786691,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A$1,E
C E,r0+32(FP)
Z(c)
a7:A$2,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn16877(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),F;J$2228,I,H;D	H,H;C(F)(H),L;N	L,a0;A$2,E;Q	a5;a0:J$608,I,L;D	L,L;C(F)(L),L;J$28,L,P;D	P,P;C(F)(P),P;R$64,P;u	a6
C	I,l0+8(FP)
J$24,L,L;D	L,L;C(F)(L),L;D	L,P;AH	P,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;AH	F0,P;R$1,P;k	a1;RBITW	L,L;CLZW	L,L;R$23,L;AL	a1;C	L,L;r$31,L,L;A$1,P;Af	L,P,L;A$12846084,P;AP	P,L;k	a6;a1:
A	E,m+0(FP)
C	K,l1+12(FP)
A	K,I;A$22,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;U	E,a2;A	F,E
C	l1+12(FP),I
A	f,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;U	E,a2;A$1,E;Q	a5;a2:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9123752,I;A$1898,K;A$8772056,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),I
A$80,K;A$786691,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	f,E;a5:
C E,r0+32(FP)
Z(c)
a6:C	f,(F)(H);A$2,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn16887(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),F;J$2282,I,H;D	H,H;X(F)(H),L;U	L,a7;J$2283,I,L;D	L,L;X(F)(L),L;R$1,L;k	a6;A	·_consts+1128(SB),L;J	I,L,L;D	L,L;C(F)(L),L;U	L,a6
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	H,96a;A	K,I;A$20,K;A$2,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;U	E,a2;A	F,E
C	l1+12(FP),I
A$2,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;N	E,a0;A	G,F;Q	a2;a0:A	32(G),F;A	96a,H;X(F)(H),K;A	G,E
C	l1+12(FP),I
A$1,G;A E,8a;C I,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;U	E,a2;A	F,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;U	E,a1;A$1,E;Q	a5;a1:A	K,F;a2:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9123752,I;A$2404,K;A$8915767,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),I
A$80,K;A$786691,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;U	L,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	f,E;a5:
C E,r0+32(FP)
Z(c)
a6:AD	f,(F)(H);A$2,E
C E,r0+32(FP)
Z(c)
a7:J$2283,I,I;D	I,I;n	f,(F)(I);A$2,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn17087(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),L;C	80(E),P;C	P,96a;V$16,P,T;C	T,80(E);V$4,P,T;D	T,T;C	I,(L)(T);U	K,a0;D	K,T;C(L)(T),L;U	L,a1;a0:V$4,P,I;A	F,H;A$-1,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17088(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a3;A	L,F;Q	a6;a1:
C	G,l2+16(FP)
C	F,l3+20(FP)
A	T,112a;V$4,P,I;C	I,108a;A	f,K;A	F,H;A$-1,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17088(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a3;R$0,E;AW	a5;C	E,104a;A	E,I;A$9133127,K;A$65,G;A	L,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;N	E,a2;A$-1,E;Q	a6;a2:C	E,100a;A	32(F),L;C	96a,P;V$8,P,T;D	T,T;C	E,(L)(T);V$8,P,K;A	F,E;C	108a,I
C	l2+16(FP),G
A$-1,F
C	l3+20(FP),H
A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17088(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;U	P,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:A	32(L),I;A	112a,K;C	100a,G;C	G,(I)(K);C	104a,E;a5:A	L,F;a6:C	96a,I;C	I,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn17146(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;N	I,a0;A	f,E;Q	a7;a0:N	K,a1;A	f,E;Q	a7;a1:
A	E,m+0(FP)
C	K,l1+12(FP)
A	32(E),G;D	I,F;A	F,80a;C(G)(F),H;U	H,a2
C	I,l0+8(FP)
A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn17014(SB)
A	m+0(FP),E
C	40(E),K;N	K,a9;A	32(E),G
C	l0+8(FP),I
C	l1+12(FP),K
A	80a,F;a2:C	f,(G)(F);J$4,I,H;D	H,H;A	H,72a;C(G)(H),I;U	I,a3;A E,8a;C I,16a;O ·gcasmFwdFn17124(SB)
A	m+0(FP),E
C	40(E),K;N	K,a9;A	32(E),G
C	l1+12(FP),K
A	80a,F;A	72a,H;a3:C	f,(G)(H);D	K,L;C(G)(L),I;U	I,a4;A E,8a;C I,16a;O ·gcasmFwdFn19072(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a9;A	32(K),G;A	80a,F;C	E,(G)(F);U	E,a8;A	K,E
C	l1+12(FP),K
A	72a,H;a4:J$4,K,K;D	K,K;C(G)(K),G;U	G,a6;A	K,80a;A$24126376,I;A E,8a;C I,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a9;A	32(K),F;A	72a,H;C	E,(F)(H);N	E,a5;A	f,E;Q	a7;a5:A	80a,H;C(F)(H),H;D	H,L;C(F)(L),L;J$4,H,H;D	H,H;C(F)(H),G;A	E,I;A	K,E;A	L,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17037(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a9;N	E,a6;A	f,E;Q	a7;a6:A$1,E;a7:
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn17174(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;A$5,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn19019(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;U	E,a2;C	E,72a;A	32(G),F;D	E,H;C(F)(H),L;U	L,aa;D	L,P;C(F)(P),T;N	T,a0;A	f,L;Q	a1;a0:V$1,T,Y;C	Y,(F)(P);J$8,L,P;D	P,P;C(F)(P),W;J$4,L,L;D	L,L;R$0,W;AF	NE,W;R$3,T;AF	LT,T;AC	W,T,T;C	T,(F)(P);C(F)(L),L;J	Y<<2,L,L;D	L,L;C(F)(L),L;a1:U	L,aa;A	H,80a;Q	a6;a2:A	G,E;A$4,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn19019(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;C	E,76a;A	G,E;A$4,I;A$1,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19022(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a3;A	F,E;C	76a,I;A$9133043,K;A$74,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4;a3:
Z(c)
a4:
Z(c)
a5:A	E,G;a6:C	L,68a;J$8,L,H;D	H,H;C(F)(H),I;A	G,E;A$9133043,K;A$95,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;C	68a,I;A$9133043,K;A$97,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;A	80a,H;C(F)(H),L;N	L,a7;A	f,L;Q	a9;a7:D	L,P;C(F)(P),T;N	T,a8;A	f,L;Q	a9;a8:V$1,T,Y;C	Y,(F)(P);J$8,L,P;D	P,P;C(F)(P),W;J$4,L,L;D	L,L;R$0,W;AF	NE,W;R$3,T;AF	LT,T;AC	W,T,T;C	T,(F)(P);C(F)(L),L;J	Y<<2,L,L;D	L,L;C(F)(L),L;a9:N	L,a5;A	E,G;aa:C(F)(H),I;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	72a,I;A$9133043,K;A$413,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$5,I;A$1,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19022(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a4;A	E,G;Q	a2

TEXT ·Fn17238(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;C	80(E),L;C	L,80a;V$528,L,I;C	I,92a;C	I,80(E);V$4,L,P;D	P,P;C	G,(H)(P);V$8,L,L;D	L,L;A	L,96a;C	G,(H)(L);A	G,F;A	K,G;A$512,K;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37964(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a3;AG$31,E,a0;A	H,F;A$-1,E;Q	a4;a0:R$512,E;AY	a2;J$1,E,I;C	I,84a;A	H,E;A$9121425,K;A$218,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;N	E,a1;A$-1,E;Q	a4;a1:C	E,88a;A	32(F),H;A	96a,L;C(H)(L),H;A	E,I;C	84a,K
C	l1+12(FP),G
A	F,E;A	H,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37964(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a3
C	l0+8(FP),I
C	88a,K;A	E,G;A	H,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;C	E,76a;A	F,E;C	88a,I;A$9121425,K;A$224,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;C	76a,E;Q	a4;a2:
C	l0+8(FP),I
C	92a,K;A	E,G;A	H,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:C	80a,I;C	I,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn17504(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$8,I,H;D	H,H;C(F)(H),H;R$1,H;k	a8;J$4,I,I;D	I,I;C(F)(I),I;J$4,I,I;D	I,I;C(F)(I),I;U	K,a0;D	K,H;C	f,(F)(H);a0:U	G,a1;D	G,H;C	f,(F)(H);a1:D	I,H;C(F)(H),H;N	H,a2;A$1,E;Q	a7;a2:R$1,H;k	a3;A$1,E;Q	a7;a3:R$2,H;k	a6;U	K,a4;J$4,I,H;D	H,H;C(F)(H),H;D	H,H;C(F)(H),H;D	K,K;C	H,(F)(K);a4:N	G,a5;A$1,E;Q	a7;a5:J$4,I,I;D	I,I;C(F)(I),I;J$4,I,I;D	I,I;C(F)(I),I;D	G,K;C	I,(F)(K);A$1,E;Q	a7;a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)
a8:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A$9128476,I;A$59,K;A$9020663,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$46,I;A$181,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,aa;a9:A	f,E
C E,r0+24(FP)
Z(c)
aa:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn17547(SB),$144-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),L;J$12,I,P;D	P,P;C(L)(P),T;N	T,a0;A$-1,T;Q	a1;a0:D	T,T;C(L)(T),T;a1:J$24,I,Y;D	Y,Y;C(L)(Y),W;N	W,a2;A$-1,W;Q	a3;a2:D	W,W;C(L)(W),W;a3:
A	E,m+0(FP)
A	P,128a;A	Y,120a;C	W,108a;C	T,112a;A$-56,I;Q	a5;a4:A	32(L),Y;J$8,P,I;A	L,E;A	128a,P;C	112a,T;A	Y,L;a5:C	I,116a;q	·_consts+1136(SB),(Y,W);J	I,Y,Y;D	Y,Y;C(L)(Y),Y;C	Y,104a;J	I,W,W;D	W,W;C(L)(W),K;C	K,100a;C(L)(P),F;R$0,T;AF	GT,H;A	Y,I;A$1,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17548(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a7;U	E,a6;A	32(L),P;A	120a,T;C(P)(T),F;C	108a,P;R$0,P;AF	GT,H;A	L,E;C	104a,I;C	100a,K;A$2,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17548(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a7;U	E,a6;C	116a,P;AI$8,P;k	a4;A$1,E
C E,r0+16(FP)
Z(c)
a6:A	L,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A$9120892,I;A$268,K;A$8584043,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$46,I;A$161,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;N	H,a7;A	f,E
C E,r0+16(FP)
Z(c)
a7:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn17602(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;V$16,F,H;C	H,80(E);N	I,a0;A	f,I;Q	a7;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,76a;V$4,F,K;A$10,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37980(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;A	32(F),G;C	76a,H;V$4,H,L;D	L,L;C(G)(L),L;U	L,a1;D	L,P;X(G)(P),G;U	G,a1
C	l1+12(FP),G
C	l0+8(FP),P
J	P,G,G;R	G,L;u	a1;A	F,E;A	H,F;A	f,I;Q	a7;a1:AG$31,E,a2;A$760,E;A$187,I;Q	a4;a2:
C	l2+16(FP),I
A	E,K;A	F,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn17075(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a3;A	G,E;C	76a,F;A$1,I;Q	a7;a3:A	G,F;A$764,E;A$524301,I;a4:C	I,80a;C	E,84a;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a5;A$9126126,I;C	84a,K;A$9140011,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$13,I;C	80a,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;U	L,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	H,E;C	76a,F;A	f,I;a7:C	F,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn1764(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$24,I,G;D	G,G;A	G,112a;C(K)(G),G;J$16,I,F;D	F,F;C(K)(F),K;Ah	K,K;AM$30,K,$1,K;V	K,G,K;Af$4,K,K;J$64,K,I;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a0;A	32(K),F;J$8,E,H;D	H,H;A	f,(F)(H);D	E,L;A	f,(F)(L);A	·_consts+136(SB),L;C(F)(L),L
C	l0+8(FP),I
A	I,G;Q	a2;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	P,I;a2:D	I,P;X(F)(P),P;R$1,P;k	a3;J$364,I,P;D	P,P;C(F)(P),P;J$84,P,P;D	P,P;C(F)(P),P;R	L,P;u	a4;a3:J$8,I,P;D	P,P;C(F)(P),P;N	P,a1;a4:C	E,80a;A	H,104a;J$4,I,L;D	L,L;C(F)(L),I;C	I,84a;J$8,I,L;D	L,L;A(F)(L),P;CBNZ	P,a5;A	L,96a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),F;A	96a,K;A(F)(K),P;C	80a,E;C	84a,I
A	m+0(FP),K
C	l0+8(FP),G
A	104a,H;a5:q	·_consts+144(SB),(L,T);C(F)(L),L;C(F)(T),T;AC	P,T,T;J	T<<2,L,T;D	T,T;C(F)(T),T;AI$1,T;u	a6;J	L,T,T;J$24,T,Y;D	Y,Y;C(F)(Y),Y;R	I,Y;u	am;C	L,72a;A	P,88a;Q	an;a6:A	f,I;a7:U	I,a8;D	I,L;C(F)(L),L;Q	a9;a8:A	f,L;a9:C	L,(F)(H);J$16,E,I;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),G
C	40(G),F;N	F,a0;A	32(G),I;C	80a,E;J$40,E,K;D	K,K;C	f,(I)(K);A	112a,K;C(I)(K),K;U	K,ad
C	l0+8(FP),G
J$19,G,F;D	F,F;X(I)(F),F;AG$1,F,aa;J$216,G,F;D	F,F;C(I)(F),F;N	F,ab;aa:J$32,G,F;Q	ac;ab:A	·_consts+160(SB),H;C(I)(H),H;J	F,H,H;D	H,H;C(I)(H),F;ac:D	F,F;C(I)(F),F;D	G,G;X(I)(G),G;J$48,E,H;J	K<<4,F,L;R$1,G;k	ak;r$3,K,G;N	G,ai;Q	ae;ad:
C E,r0+16(FP)
Z(c)
ae:V$1,K,K;r$268435455,K,K;R$3,K;AB	ag;Q	ad;af:J$64,H,H;A	K,F;ag:J$8,F,K;D	K,K;A(I)(K),K;J$8,H,G;D	G,G;A	K,(I)(G);D	F,K;A(I)(K),K;D	H,G;A	K,(I)(G);J$24,F,K;D	K,K;A(I)(K),K;J$24,H,G;D	G,G;A	K,(I)(G);J$16,F,K;D	K,K;A(I)(K),K;J$16,H,G;D	G,G;A	K,(I)(G);J$40,F,K;D	K,K;A(I)(K),K;J$40,H,G;D	G,G;A	K,(I)(G);J$32,F,K;D	K,K;A(I)(K),K;J$32,H,G;D	G,G;A	K,(I)(G);J$48,F,K;D	K,K;A(I)(K),K;J$48,H,G;D	G,G;A	K,(I)(G);J$56,F,K;D	K,K;A(I)(K),K;J$56,H,G;D	G,G;A	K,(I)(G);J$64,F,K;R	K,L;k	af;Q	ad;ah:V$1,G,G;ai:J$8,F,P;D	P,P;A(I)(P),P;J$8,H,T;D	T,T;A	P,(I)(T);D	F,P;A(I)(P),P;D	H,T;A	P,(I)(T);J$16,H,H;J$16,F,F;R$1,G;k	ah;Q	ae;aj:J$16,H,H;A	K,F;ak:J$4,F,K;D	K,K;C(I)(K),K;D	F,G;C(I)(G),G;J$8,F,P;D	P,P;C(I)(P),P;J$8,H,T;D	T,T;C	P,(I)(T);J$4,H,T;D	T,T;C	K,(I)(T);D	H,K;C	G,(I)(K);AP$65280,P;u	al;D	G,K;C(I)(K),G;J$1,G,G;C	G,(I)(K);al:J$12,F,K;D	K,K;C(I)(K),K;J$12,H,G;D	G,G;C	K,(I)(G);J$16,F,K;R	K,L;k	aj;Q	ad;am:A	T,I;Q	a7;an:J$16,T,W;D	W,W;A(F)(W),W;s	W,P;k	ao;U	Y,ao;J$16,Y,W;D	W,W;C(F)(W),W;J$16,I,d;D	d,d;C(F)(d),d;R	W,d;k	ao;C	T,76a;J$20,Y,F;J$20,I,H;A	K,E;A	F,I;A	H,K;A	W,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;U	E,aq;C	80a,E;C	84a,I;A	F,K
C	l0+8(FP),G
C	72a,L;A	88a,P;C	76a,T;A	H,F;A	104a,H;ao:J$12,T,T;D	T,T;C(F)(T),T;AI$1,T;u	ap;J	L,T,T;J$24,T,Y;D	Y,Y;C(F)(Y),Y;R	I,Y;k	an;Q	am;ap:A	f,I;Q	a7;aq:C	80a,E;A	F,K
C	l0+8(FP),G
A	H,F;C	76a,T;A	104a,H;Q	am

TEXT ·Fn17690(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;R$0,I;A$24165648,L;w	NE,L,f,L;N	L,a0;AF	EQ,L;Q	al;a0:D	I,L;q	·_consts+1152(SB),(P,T);X(H)(T),T;C(H)(L),L;C(H)(P),P;AK$2,T,a2;J$16,I,T;D	T,T;X(H)(T),T;AK$2,T,a2;A	·_consts+1168(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;V	Y,T,Y;N	Y,ak;R$0,T;AT	a1;R$0,I;A	f,Y;Q	ak;a1:J	T<<2,L,L;J	T<<2,P,P;V$4,L,L;J$1,T,T;V$4,P,P;Q	do;a2:A	·_consts+1168(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;R	T,Y;AW	a3;A	T,W;Q	a4;a3:A	T,W;A	Y,T;a4:C	80(E),d;R$0,T;AT	a5;R	W,Y;A	f,v;Q	a8;a5:A	P,j;A	L,l;A	T,t;A	f,v;Q	a7;a6:V$1,T,T;J$4,P,P;J$4,L,L;a7:D	P,z;C(H)(z),z;D	L,AE;C(H)(AE),AE;AJ	AE,z,AO;V	AE,z,AN;AJ	AN,AE,AN;AC	AO,AN,AN;AJ	z,AN,AN;C	AN,AN;Ah	AN->31,Ac;V	z,AE,Aa;AJ	Aa,z,z;AC	AO,z,z;AJ	AE,z,z;C	z,AE;Ag$31,z,$1,z;Ah	AE->31,AE;V$4,d,AO;D	AO,AO;C	AE,(H)(AO);r	v,Ac,v;AC	AN->31,v,v;r	AE,v,v;r$1,z,z;AC	z,v,v;R$1,T;k	a6;R	W,Y;A	l,L;A	j,P;A	t,T;a8:AQ	ae;V	T,W,j;AG$0,j,a9;J	T<<2,P,l;D	l,l;C(H)(l),l;V$4,d,t;D	t,t;J$1,T,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);r$1,AE,t;r	l,v,l;AC	t,l,v;Q	aa;a9:A	T,z;aa:R$1,j;k	ab;R	W,Y;Q	ae;ab:J	z<<2,P,P;V	z,W,j;Q	ad;ac:V$2,j,j;J$8,P,P;A	l,v;ad:D	P,l;C(H)(l),l;V$4,d,t;D	t,t;J$4,P,z;D	z,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);C(H)(z),z;r$1,AE,AE;r	v,l,l;AC	AE,l,l;R$0,z;AU	EQ,v;Ah	v,z;C	z,(H)(t);r$1,z,t;r	v,l,l;AC	t,l,l;R$2,j;k	ac;R	W,Y;A	l,v;ae:AT	af;R$0,I;A	v,Y;Q	ak;af:V	T,Y,P;AG$0,P,ag;J	T<<2,L,W;D	W,W;C(H)(W),W;V$4,d,j;D	j,j;J$1,T,T;R$0,W;AU	EQ,W;Ah	W,l;C	l,(H)(j);r	W,v,j;ORN	W,j,v;ag:R$1,P;k	ah;R$0,I;A	v,Y;Q	ak;ah:J	T<<2,L,L;V	T,Y,P;Q	aj;ai:V$2,P,P;J$8,L,L;A	T,v;aj:D	L,T;C(H)(T),T;V$4,d,Y;D	Y,Y;J$4,L,W;D	W,W;R$0,T;AU	EQ,T;Ah	T,j;C	j,(H)(Y);C(H)(W),W;r	v,T,j;ORN	T,j,T;R$0,W;AU	EQ,W;Ah	W,j;C	j,(H)(Y);r	W,T,T;ORN	W,T,T;R$2,P;k	ai;R$0,I;A	T,Y;ak:A	Y,L;al:U	L,as;A$24165668,L;w	NE,L,f,L;N	L,am;AF	EQ,L;Q	be;am:D	I,L;q	·_consts+1176(SB),(P,T);X(H)(T),T;C(H)(L),L;C(H)(P),P;AK$2,T,ao;J$16,I,T;D	T,T;X(H)(T),T;AK$2,T,ao;A	·_consts+1192(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;V	Y,T,Y;N	Y,bd;R$0,T;AT	an;R$0,I;A	f,Y;Q	bd;an:J	T<<2,L,L;J	T<<2,P,P;V$4,L,L;J$1,T,T;V$4,P,P;Q	dl;ao:A	·_consts+1192(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;R	T,Y;AW	ap;A	T,W;Q	aq;ap:A	T,W;A	Y,T;aq:C	80(E),d;R$0,T;AT	ar;R	W,Y;A	f,v;Q	b1;ar:A	P,j;A	L,l;A	T,t;A	f,v;Q	b0;as:A$11137,L;at:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
R$0,L;A$24168456,L;A$24168228,P;w	NE,L,P,L;N	F,au;A	f,H;Q	av;au:J$48,F,P;D	P,P;C(H)(P),H;av:
A	E,m+0(FP)
A	H,I;A	f,K;A	L,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17754(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,aw;U	E,ax;C	E,100a;A	E,I
C	l0+8(FP),K
C	l1+12(FP),G
C	l3+20(FP),H
A	F,E
C	l2+16(FP),F
A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn17768(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,aw;N	E,ay;A	L,E;C	100a,I;A E,8a;C I,16a;O ·gcasmFwdFn17755(SB)
A	m+0(FP),K
C	40(K),K;U	K,ax;aw:A	f,E
C E,r0+24(FP)
Z(c)
ax:A	f,E
C E,r0+24(FP)
Z(c)
ay:C	100a,E
C E,r0+24(FP)
Z(c)
az:V$1,T,T;J$4,P,P;J$4,L,L;b0:D	P,z;C(H)(z),z;D	L,AE;C(H)(AE),AE;AJ	AE,z,AO;V	AE,z,AN;AJ	AN,AE,AN;AC	AO,AN,AN;AJ	AN,z,AN;C	AN,AN;Ah	AN->31,Ac;V	z,AE,Aa;AJ	Aa,z,z;AC	AO,z,z;AJ	z,AE,z;C	z,AE;Ag$31,z,$1,z;Ah	AE->31,AE;V$4,d,AO;D	AO,AO;C	AE,(H)(AO);r	v,Ac,v;AC	AN->31,v,v;r	AE,v,v;r$1,z,z;AC	z,v,v;R$1,T;k	az;R	W,Y;A	l,L;A	j,P;A	t,T;b1:AQ	b7;V	T,W,j;AG$0,j,b2;J	T<<2,P,l;D	l,l;C(H)(l),l;V$4,d,t;D	t,t;J$1,T,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);r$1,AE,t;r	l,v,l;AC	t,l,v;Q	b3;b2:A	T,z;b3:R$1,j;k	b4;R	W,Y;Q	b7;b4:J	z<<2,P,P;V	z,W,j;Q	b6;b5:V$2,j,j;J$8,P,P;A	l,v;b6:D	P,l;C(H)(l),l;V$4,d,t;D	t,t;J$4,P,z;D	z,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);C(H)(z),z;r$1,AE,AE;r	v,l,l;AC	AE,l,l;R$0,z;AU	EQ,v;Ah	v,z;C	z,(H)(t);r$1,z,t;r	v,l,l;AC	t,l,l;R$2,j;k	b5;R	W,Y;A	l,v;b7:AT	b8;R$0,I;A	v,Y;Q	bd;b8:V	T,Y,P;AG$0,P,b9;J	T<<2,L,W;D	W,W;C(H)(W),W;V$4,d,j;D	j,j;J$1,T,T;R$0,W;AU	EQ,W;Ah	W,l;C	l,(H)(j);r	W,v,j;ORN	W,j,v;b9:R$1,P;k	ba;R$0,I;A	v,Y;Q	bd;ba:J	T<<2,L,L;V	T,Y,P;Q	bc;bb:V$2,P,P;J$8,L,L;A	T,v;bc:D	L,T;C(H)(T),T;V$4,d,Y;D	Y,Y;J$4,L,W;D	W,W;R$0,T;AU	EQ,T;Ah	T,j;C	j,(H)(Y);C(H)(W),W;r	v,T,j;ORN	T,j,T;R$0,W;AU	EQ,W;Ah	W,j;C	j,(H)(Y);r	W,T,T;ORN	W,T,T;R$2,P;k	bb;R$0,I;A	T,Y;bd:A	Y,L;be:U	L,bl;A$24165688,L;w	NE,L,f,L;N	L,bf;AF	EQ,L;Q	c1;bf:D	I,L;q	·_consts+1200(SB),(P,T);X(H)(T),T;C(H)(L),L;C(H)(P),P;AK$2,T,bh;J$16,I,T;D	T,T;X(H)(T),T;AK$2,T,bh;A	·_consts+1216(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;V	Y,T,Y;N	Y,c0;R$0,T;AT	bg;R$0,I;A	f,Y;Q	c0;bg:J	T<<2,L,L;J	T<<2,P,P;V$4,L,L;J$1,T,T;V$4,P,P;Q	di;bh:A	·_consts+1216(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;R	T,Y;AW	bi;A	T,W;Q	bj;bi:A	T,W;A	Y,T;bj:C	80(E),d;R$0,T;AT	bk;R	W,Y;A	f,v;Q	bo;bk:A	P,j;A	L,l;A	T,t;A	f,v;Q	bn;bl:A$11138,L;Q	at;bm:V$1,T,T;J$4,P,P;J$4,L,L;bn:D	P,z;C(H)(z),z;D	L,AE;C(H)(AE),AE;AJ	AE,z,AO;V	AE,z,AN;AJ	AN,AE,AN;AC	AO,AN,AN;AJ	z,AN,AN;C	AN,AN;Ah	AN->31,Ac;V	z,AE,Aa;AJ	Aa,z,z;AC	AO,z,z;AJ	AE,z,z;C	z,AE;Ag$31,z,$1,z;Ah	AE->31,AE;V$4,d,AO;D	AO,AO;C	AE,(H)(AO);r	v,Ac,v;AC	AN->31,v,v;r	AE,v,v;r$1,z,z;AC	z,v,v;R$1,T;k	bm;R	W,Y;A	l,L;A	j,P;A	t,T;bo:AQ	bu;V	T,W,j;AG$0,j,bp;J	T<<2,P,l;D	l,l;C(H)(l),l;V$4,d,t;D	t,t;J$1,T,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);r$1,AE,t;r	l,v,l;AC	t,l,v;Q	bq;bp:A	T,z;bq:R$1,j;k	br;R	W,Y;Q	bu;br:J	z<<2,P,P;V	z,W,j;Q	bt;bs:V$2,j,j;J$8,P,P;A	l,v;bt:D	P,l;C(H)(l),l;V$4,d,t;D	t,t;J$4,P,z;D	z,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);C(H)(z),z;r$1,AE,AE;r	v,l,l;AC	AE,l,l;R$0,z;AU	EQ,v;Ah	v,z;C	z,(H)(t);r$1,z,t;r	v,l,l;AC	t,l,l;R$2,j;k	bs;R	W,Y;A	l,v;bu:AT	bv;R$0,I;A	v,Y;Q	c0;bv:V	T,Y,P;AG$0,P,bw;J	T<<2,L,W;D	W,W;C(H)(W),W;V$4,d,j;D	j,j;J$1,T,T;R$0,W;AU	EQ,W;Ah	W,l;C	l,(H)(j);r	W,v,j;ORN	W,j,v;bw:R$1,P;k	bx;R$0,I;A	v,Y;Q	c0;bx:J	T<<2,L,L;V	T,Y,P;Q	bz;by:V$2,P,P;J$8,L,L;A	T,v;bz:D	L,T;C(H)(T),T;V$4,d,Y;D	Y,Y;J$4,L,W;D	W,W;R$0,T;AU	EQ,T;Ah	T,j;C	j,(H)(Y);C(H)(W),W;r	v,T,j;ORN	T,j,T;R$0,W;AU	EQ,W;Ah	W,j;C	j,(H)(Y);r	W,T,T;ORN	W,T,T;R$2,P;k	by;R$0,I;A	T,Y;c0:A	Y,L;c1:U	L,c8;A$24165708,L;w	NE,L,f,L;N	L,c2;AF	EQ,L;Q	co;c2:D	I,L;q	·_consts+1224(SB),(P,T);X(H)(T),T;C(H)(L),L;C(H)(P),P;AK$2,T,c4;J$16,I,T;D	T,T;X(H)(T),T;AK$2,T,c4;A	·_consts+1240(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;V	Y,T,Y;N	Y,cn;R$0,T;AT	c3;R$0,I;A	f,Y;Q	cn;c3:J	T<<2,L,L;J	T<<2,P,P;V$4,L,L;J$1,T,T;V$4,P,P;Q	df;c4:A	·_consts+1240(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;R	T,Y;AW	c5;A	T,W;Q	c6;c5:A	T,W;A	Y,T;c6:C	80(E),d;R$0,T;AT	c7;R	W,Y;A	f,v;Q	cb;c7:A	P,j;A	L,l;A	T,t;A	f,v;Q	ca;c8:A$11139,L;Q	at;c9:V$1,T,T;J$4,P,P;J$4,L,L;ca:D	P,z;C(H)(z),z;D	L,AE;C(H)(AE),AE;AJ	AE,z,AO;V	AE,z,AN;AJ	AE,AN,AN;AC	AO,AN,AN;AJ	z,AN,AN;C	AN,AN;Ah	AN->31,Ac;V	z,AE,Aa;AJ	z,Aa,z;AC	AO,z,z;AJ	AE,z,z;C	z,AE;Ag$31,z,$1,z;Ah	AE->31,AE;V$4,d,AO;D	AO,AO;C	AE,(H)(AO);r	v,Ac,v;AC	AN->31,v,v;r	AE,v,v;r$1,z,z;AC	z,v,v;R$1,T;k	c9;R	W,Y;A	l,L;A	j,P;A	t,T;cb:AQ	ch;V	T,W,j;AG$0,j,cc;J	T<<2,P,l;D	l,l;C(H)(l),l;V$4,d,t;D	t,t;J$1,T,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);r$1,AE,t;r	l,v,l;AC	t,l,v;Q	cd;cc:A	T,z;cd:R$1,j;k	ce;R	W,Y;Q	ch;ce:J	z<<2,P,P;V	z,W,j;Q	cg;cf:V$2,j,j;J$8,P,P;A	l,v;cg:D	P,l;C(H)(l),l;V$4,d,t;D	t,t;J$4,P,z;D	z,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);C(H)(z),z;r$1,AE,AE;r	v,l,l;AC	AE,l,l;R$0,z;AU	EQ,v;Ah	v,z;C	z,(H)(t);r$1,z,t;r	v,l,l;AC	t,l,l;R$2,j;k	cf;R	W,Y;A	l,v;ch:AT	ci;R$0,I;A	v,Y;Q	cn;ci:V	T,Y,P;AG$0,P,cj;J	T<<2,L,W;D	W,W;C(H)(W),W;V$4,d,j;D	j,j;J$1,T,T;R$0,W;AU	EQ,W;Ah	W,l;C	l,(H)(j);r	W,v,j;ORN	W,j,v;cj:R$1,P;k	ck;R$0,I;A	v,Y;Q	cn;ck:J	T<<2,L,L;V	T,Y,P;Q	cm;cl:V$2,P,P;J$8,L,L;A	T,v;cm:D	L,T;C(H)(T),T;V$4,d,Y;D	Y,Y;J$4,L,W;D	W,W;R$0,T;AU	EQ,T;Ah	T,j;C	j,(H)(Y);C(H)(W),W;r	v,T,j;ORN	T,j,T;R$0,W;AU	EQ,W;Ah	W,j;C	j,(H)(Y);r	W,T,T;ORN	W,T,T;R$2,P;k	cl;R$0,I;A	T,Y;cn:A	Y,L;co:U	L,cw;A$24165728,L;w	NE,L,f,L;U	L,cv;D	I,L;q	·_consts+1248(SB),(P,T);X(H)(T),T;C(H)(L),L;C(H)(P),P;AK$2,T,cr;J$16,I,T;D	T,T;X(H)(T),T;AK$2,T,cr;A	·_consts+1264(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;V	Y,T,Y;N	Y,cq;R$0,T;AW	cp;J	T<<2,L,L;J	T<<2,P,P;V$4,L,L;J$1,T,T;V$4,P,P;Q	dc;cp:A	f,v;Q	d8;cq:A	Y,v;Q	d8;cr:A	·_consts+1264(SB),T;C(H)(T),T;J$4,I,Y;D	Y,Y;C(H)(Y),Y;R	T,Y;AW	cs;A	T,W;Q	ct;cs:A	T,W;A	Y,T;ct:C	80(E),d;R$0,T;AT	cu;R	W,Y;A	f,v;Q	d0;cu:A	P,j;A	L,l;A	T,t;A	f,v;Q	cz;cv:AF	EQ,L;Q	cx;cw:A$11140,L;Q	at;cx:R$0,L;A$11141,P;w	EQ,P,f,L;Q	at;cy:V$1,T,T;J$4,P,P;J$4,L,L;cz:D	P,z;C(H)(z),z;D	L,AE;C(H)(AE),AE;AJ	AE,z,AO;V	AE,z,AN;AJ	AE,AN,AN;AC	AO,AN,AN;AJ	z,AN,AN;C	AN,AN;Ah	AN->31,Ac;V$4,d,Aa;D	Aa,Aa;V	z,AE,Aj;AJ	z,Aj,z;AC	AO,z,z;AJ	AE,z,z;C	z,AE;Ag$31,z,$1,z;Ah	AE->31,AE;C	AE,(H)(Aa);r	v,Ac,v;AC	AN->31,v,v;r	AE,v,v;r$1,z,z;AC	z,v,v;R$1,T;k	cy;R	W,Y;A	l,L;A	j,P;A	t,T;d0:AQ	d6;V	T,W,j;AG$0,j,d1;J	T<<2,P,l;D	l,l;C(H)(l),l;V$4,d,t;D	t,t;J$1,T,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);r$1,AE,t;r	l,v,l;AC	t,l,v;Q	d2;d1:A	T,z;d2:R$1,j;k	d3;R	W,Y;Q	d6;d3:J	z<<2,P,P;V	z,W,j;Q	d5;d4:V$2,j,j;J$8,P,P;A	l,v;d5:D	P,l;C(H)(l),l;V$4,d,t;D	t,t;J$4,P,z;D	z,z;R$0,l;AU	EQ,l;Ah	l,AE;C	AE,(H)(t);C(H)(z),z;r$1,AE,AE;r	v,l,l;AC	AE,l,l;R$0,z;AU	EQ,v;Ah	v,z;C	z,(H)(t);r$1,z,t;r	v,l,l;AC	t,l,l;R$2,j;k	d4;R	W,Y;A	l,v;d6:AW	d8;V	T,Y,P;AG$0,P,d7;J	T<<2,L,W;D	W,W;C(H)(W),W;V$4,d,j;D	j,j;J$1,T,T;R$0,W;AU	EQ,W;Ah	W,l;C	l,(H)(j);r	W,v,j;ORN	W,j,v;d7:R$1,P;u	d8;J	T<<2,L,L;V	T,Y,P;Q	da;d8:A	v,L;Q	cx;d9:V$2,P,P;J$8,L,L;A	T,v;da:D	L,T;C(H)(T),T;V$4,d,Y;D	Y,Y;J$4,L,W;D	W,W;R$0,T;AU	EQ,T;Ah	T,j;C	j,(H)(Y);C(H)(W),W;r	v,T,j;ORN	T,j,T;R$0,W;AU	EQ,W;Ah	W,j;C	j,(H)(Y);r	W,T,T;ORN	W,T,T;R$2,P;k	d9;A	T,v;Q	d8;db:V$4,L,L;V$4,P,P;dc:D	P,Y;C(H)(Y),Y;D	L,W;C(H)(W),W;R	Y,W;k	dd;V$1,T,T;R$2,T;AQ	db;A	f,v;Q	d8;dd:A$1,L;A$-1,P;w	LO,L,P,v;Q	d8;de:V$4,L,L;V$4,P,P;df:D	P,Y;C(H)(Y),Y;D	L,W;C(H)(W),W;R	Y,W;k	dg;V$1,T,T;R$2,T;AQ	de;R$0,I;A	f,Y;Q	cn;dg:A$1,L;A$-1,P;w	LO,L,P,Y;R$0,I;Q	cn;dh:V$4,L,L;V$4,P,P;di:D	P,Y;C(H)(Y),Y;D	L,W;C(H)(W),W;R	Y,W;k	dj;V$1,T,T;R$2,T;AQ	dh;R$0,I;A	f,Y;Q	c0;dj:A$1,L;A$-1,P;w	LO,L,P,Y;R$0,I;Q	c0;dk:V$4,L,L;V$4,P,P;dl:D	P,Y;C(H)(Y),Y;D	L,W;C(H)(W),W;R	Y,W;k	dm;V$1,T,T;R$2,T;AQ	dk;R$0,I;A	f,Y;Q	bd;dm:A$1,L;A$-1,P;w	LO,L,P,Y;R$0,I;Q	bd;dn:V$4,L,L;V$4,P,P;do:D	P,Y;C(H)(Y),Y;D	L,W;C(H)(W),W;R	Y,W;k	dp;V$1,T,T;R$2,T;AQ	dn;R$0,I;A	f,Y;Q	ak;dp:A$1,L;A$-1,P;w	LO,L,P,Y;R$0,I;Q	ak

TEXT ·Fn17734(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;AQ	a0;O Hp4(SB);Q	a8;a0:
A	E,m+0(FP)
V$32,G,G;C	G,80(E);U	I,a2;J$8,I,G;D	G,G;C(H)(G),G;U	G,a2;J$12,I,F;D	F,F;C(H)(F),F;U	F,a2;D	G,G;C(H)(G),G;J$172,G,G;D	G,G;C(H)(G),G;U	G,a1;q	56(E),(F,H);s	H,G;AB	a7;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a6;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;U	G,a5;Q	a3;a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9118823,I;A$402,K;A$8413471,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,I;A$786689,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a3;A	H,K;A	f,E;Q	a5;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9118823,I;A$397,K;A$8413471,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,I;A$786690,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;U	L,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	H,K;A	f,E;a5:C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a6:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn18063(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
n(E),AR;N	F,a0;A	32(E),P;A	f,T;Q	a2;a0:A	F,I;A$58,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;D	E,H;X(F)(H),H;R$58,H;w	EQ,E,f,H;U	H,a1
C	l3+20(FP),K
V	K,H,H;A	G,E
C	l5+28(FP),L
A	F,P;A	H,T;Q	a2;a1:A	G,E
C	l3+20(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),P
C	l5+28(FP),L
A	E,T;A	K,E;a2:C	T,108a;D	L,K;A	K,112a;C(P)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn18764(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a9;N	E,a3;A	f,E;Q	aa;a3:A	E,I;C	108a,G;A	K,E
C	l3+20(FP),K
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18769(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a9;N	E,a4;A	f,E;Q	aa;a4:A$8388607,T;R	T,E;AZ	a5;A	f,E;Q	aa;a5:A	32(F),T
C	l5+28(FP),Y
J$4,Y,W;D	W,W;C(T)(W),W;V$256,W,d;AI$255,d;AB	a6;A	f,E;Q	aa;a6:
C	l0+8(FP),I
N	I,a8;C	E,104a;C	W,100a;A	112a,G;C(T)(G),I;A	F,E;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18739(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;N	E,a7;A	f,E;Q	aa;a7:A	32(G),T;A	G,F
C	l5+28(FP),Y
C	100a,W;A	E,I;C	104a,E;a8:J$32,Y,d;D	d,d;C(T)(d),L;J$36,Y,Y;D	Y,Y;C(T)(Y),P;J	E<<8,W,G;A	F,E
C	l2+16(FP),K
C	l4+24(FP),F
C	l1+12(FP),H
A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;C P,40a;O ·gcasmFwdFn19219(SB);C 48a,E
A	m+0(FP),T
C	40(T),T;U	T,aa;a9:A	f,E
C E,r0+32(FP)
Z(c)
aa:
C E,r0+32(FP)
Z(c)

TEXT ·Fn18078(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;C	80(E),H;V$64,H,L;C	L,80(E);D	I,L;C(F)(L),P;N	P,a0;A	f,T;Q	a5;a0:J$84,I,T;D	T,T;C(F)(T),T;R$0,T;AT	a5;J$36,P,P;D	P,P;C(F)(P),P;U	P,a5
A	E,m+0(FP)
C	I,l0+8(FP)
C	H,84a;V$48,H,G;C	G,80a;V$36,H,P;D	P,P;A$-4294967292,T;A	T,(F)(P);V$40,H,P;D	P,P;V$52,H,T;C	T,(F)(P);V$44,H,P;D	P,P;A$2,T;C	T,(F)(P);D	G,P;A$8762350,T;C	T,(F)(P);V$12,H,P;D	P,P;C	f,(F)(P);V$20,H,P;D	P,P;A	f,(F)(P);V$28,H,H;D	H,H;A	f,(F)(H);C(F)(L),H;J$144,I,L;D	L,L;C(F)(L),K;A	H,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18393(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;R$0,E;AT	a1;A	F,E;C	84a,H;A$-1,T;Q	a5;a1:
C	l0+8(FP),G
J$84,G,K;C	K,76a;A	F,E;C	80a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn18895(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:N	E,a4;A	G,E;C	84a,H;A$-1,T;Q	a5;a4:A	32(G),I;C	84a,K;V$52,K,F;D	F,F;C(I)(F),F;C	76a,H;D	H,H;C	F,(I)(H);A	G,E;A	K,H;A	F,T;a5:C	H,80(E);A	T,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn18109(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	I,a2;A	32(E),G;J$12,I,F;D	F,F;C(G)(F),I;U	I,a1
C	K,l1+12(FP)
A	F,80a;A E,8a;C I,16a;O ·gcasmFwdFn19452(SB);C 24a,E;R$0,E;AW	a0;C	E,68a
A	m+0(FP),G
A	32(G),F;A	80a,H;A	f,I;A$1,K;Q	a6;a0:A$1,E;Q	a4;a1:A$1,E
C E,r0+16(FP)
Z(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A$9128963,I;A$625,K;A$8569386,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$59,I;A$786690,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;N	H,a3;A	f,E
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:
C E,r0+16(FP)
Z(c)
a5:A	L,I;a6:C(F)(H),L;N	L,a7;A	f,L;Q	aa;a7:AG$31,I,a8;A	f,L;Q	aa;a8:D	L,P;C(F)(P),P;R	P,I;Al	a9;A	f,L;Q	aa;a9:J$4,L,L;D	L,L;C(F)(L),L;J	I<<2,L,L;D	L,L;C(F)(L),L;aa:N	L,ab;A	f,P;Q	ac;ab:D	L,P;C(F)(P),P;ac:N	L,ad;A	f,L;Q	ae;ad:J$4,L,L;D	L,L;C(F)(L),L;ae:U	L,af;J$40,P,P;D	P,P;C(F)(P),P;U	P,af;q	56(G),(F,T);s	T,P;AB	ah;J	P<<4,F,F;q(F),(F,y);A	Ty10(SB),P;s	P,F;k	ag;C	K,72a;C	I,76a;A(y),F;A	G,E;A	L,I
C	l1+12(FP),K
O(F)
A	m+0(FP),G
C	40(G),F;N	F,a3;A	32(G),F;R$0,E;C	72a,H;w	NE,H,f,K;C	68a,E;C	76a,I;A	80a,H;af:J$1,I,L;R	L,E;k	a5;A	K,E;Q	a4;ag:A	F,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);AS$0

TEXT ·Fn18147(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;C	96(E),H;V	H,F,H;A	32(E),L;R$65536,H;AQ	a0;O Hp4(SB);Q	a7;a0:V$32,F,F;C	F,80(E);U	I,a4;J$84,I,F;D	F,F;C(L)(F),H;V$1,H,P;C	P,(L)(F);R$1,H;AT	a4
A	E,m+0(FP)
C	I,l0+8(FP)
J$100,I,F;D	F,F;C(L)(F),F;U	F,a1;J$20,F,F;D	F,F;C(L)(F),F;U	F,a1;q	56(E),(G,H);s	H,F;AB	a6;J	F<<4,G,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a5;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),I
a1:J$88,I,G;A	I,K;A$6,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18789(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),K
C	l0+8(FP),G
J$104,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),K
J$8,K,I;A E,8a;C I,16a;O ·gcasmFwdFn18668(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
J$68,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
J$72,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),I
A$9134025,K;A$138,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:A	F,E;a4:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a5:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn18226(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;C	96(E),H;V	H,F,H;A	32(E),L;R$65536,H;AQ	a0;O Hp4(SB);Q	a7;a0:V$32,F,F;C	F,80(E);U	I,a4;J$80,I,F;D	F,F;C(L)(F),H;V$1,H,P;C	P,(L)(F);R$1,H;AT	a4
A	E,m+0(FP)
C	I,l0+8(FP)
J$92,I,F;D	F,F;C(L)(F),F;U	F,a1;J$28,F,F;D	F,F;C(L)(F),F;U	F,a1;q	56(E),(G,H);s	H,F;AB	a6;J	F<<4,G,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a5;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),I
a1:J$84,I,G;A	I,K;A$7,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18789(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),K
C	l0+8(FP),G
J$96,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),K
J$8,K,I;A E,8a;C I,16a;O ·gcasmFwdFn18668(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
J$64,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
J$68,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2
C	l0+8(FP),I
A$9134197,K;A$211,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:A	F,E;a4:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a5:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn1832(SB),$64-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;C	80(E),G;C	G,52a;V$16,G,G;C	G,80(E);J$48,I,G;D	G,G;C(K)(G),K;C	K,48a;V$80,K,I;A E,8a;C I,16a;O ·gcasmFwdFn1813(SB)
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),E;C	48a,I;V$20,I,G;D	G,G;C(E)(G),G
C	l0+8(FP),F
J$84,F,H;D	H,H;C(E)(H),H;R	G,H;AF	EQ,H;AI$1,G;AF	NE,G;AP	G,H;k	a4;J$72,F,G;D	G,G;A	f,(E)(G);V$60,I,H;D	H,H;V$72,I,L;D	L,L;X(E)(L),P;C	52a,T;V$4,T,Y;C(E)(H),W;AG$2,P,a1;U	W,a0;V$64,I,P;D	P,P;C(E)(P),P;J$8,P,P;A	f,d;Q	ar;a0:D	Y,P;C	f,(E)(P);Q	a5;a1:U	W,a2;V$64,I,P;D	P,P;C(E)(P),P;J$8,P,P;A	f,d;Q	an;a2:D	Y,P;C	f,(E)(P);Q	a5;a3:
Z(c)
a4:J$72,F,I;D	I,I;A(E)(I),I
C	l1+12(FP),G
J$8,G,F;D	F,F;A$4,H;C	H,(E)(F);D	G,G;A	I,(E)(G);C	52a,E;C	E,80(K)
Z(c)
a5:V$4,T,P;D	P,P;C(E)(P),W;J$80,F,d;D	d,d;C(E)(d),j;R	W,j;u	a4;a6:A(E)(G),W;J$1,W,W;A	W,(E)(G);D	Y,W;C(E)(H),j;C(E)(W),l;C(E)(L),t;AG$2,t,a7;R	j,l;AB	ag;V$64,I,v;D	v,v;C(E)(v),v;J	l<<4,v,v;J$8,v,v;Q	al;a7:R	j,l;AB	ag;V$64,I,v;D	v,v;C(E)(v),v;J	l<<5,v,v;J$8,v,v;Q	a9;a8:J$32,v,v;a9:D	v,z;X(E)(z),z;N	z,aa;J$1,l,l;R	l,j;k	a8;Q	ag;aa:R	j,l;AB	ag;V$1,j,v;AG$2,t,ab;R	v,l;u	af;V$64,I,t;D	t,t;C(E)(t),t;J	l<<4,t,t;J$24,t,t;J$1,l,l;Q	ai;ab:R	v,l;u	af;V$64,I,t;D	t,t;C(E)(t),t;J	l<<5,t,t;J$40,t,t;J$1,l,l;Q	ad;ac:J$32,t,t;ad:D	t,v;X(E)(v),v;N	v,ae;J$1,l,l;R	l,j;k	ac;Q	af;ae:A	l,j;af:C	j,(E)(W);ag:C(E)(P),W;C(E)(d),j;R	W,j;k	a6;Q	a4;ah:J$16,t,t;ai:D	t,v;X(E)(v),v;N	v,aj;J$1,l,l;R	l,j;k	ah;Q	af;aj:A	l,j;Q	af;ak:J$16,v,v;al:D	v,z;X(E)(z),z;N	z,aa;J$1,l,l;R	l,j;k	ak;Q	ag;am:J$32,P,P;an:D	P,j;X(E)(j),j;N	j,ao;J$1,d,d;R	d,W;k	am;Q	ap;ao:D	Y,P;C	d,(E)(P);Q	a5;ap:A	W,d;Q	ao;aq:J$16,P,P;ar:D	P,j;X(E)(j),j;N	j,ao;J$1,d,d;R	d,W;k	aq;Q	ap

TEXT ·Fn1845(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C	80(E),I;C	I,104a;V$32,I,I;C	I,80(E);A E,8a;O ·gcasmFwdFn11440(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a0;A	32(I),H;C	104a,L;V$4,L,L;D	L,L;A	L,112a;C	E,(H)(L);A$8,K;A	f,G;A	f,F;A	E,H;A	I,E;A	H,I;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),H;N	H,a0;C	104a,L;V$4,L,I;C	I,108a;A$8792038,K;A	f,G;A$8994066,F;A$36,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn1846(SB)
A	m+0(FP),E
C	40(E),L;N	L,a0;A	32(E),T;C	104a,Y;V$8,Y,W;D	W,W;A$1,d;C	d,(T)(W);V$12,Y,W;D	W,W
C	l5+28(FP),d
C	d,(T)(W);V$20,Y,W;D	W,W
C	l0+8(FP),d
C	d,(T)(W);V$16,Y,W;D	W,W
C	l1+12(FP),d
C	d,(T)(W);V$20,Y,I;V$8,Y,H
C	l3+20(FP),T
V$1,T,L;C	108a,K
C	l2+16(FP),G
A	f,F
C	l4+24(FP),P
A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;C P,40a;O ·gcasmFwdFn1847(SB);C 48a,E
A	m+0(FP),T
C	40(T),Y;N	Y,a0;A	32(T),K;A	112a,G;C(K)(G),G;D	G,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;k	a2;C	E,100a;A	T,E;C	108a,I;A E,8a;C I,16a;O ·gcasmFwdFn1848(SB)
A	m+0(FP),K
C	40(K),G;U	G,a1;a0:A	f,E
C E,r0+32(FP)
Z(c)
a1:C	100a,E;A	K,T;a2:C	104a,I;C	I,80(T)
C E,r0+32(FP)
Z(c)

TEXT ·Fn18461(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ae;a0:A	32(E),F;V$48,G,K;C	K,80(E);V$4,G,H;D	H,H;C	f,(F)(H);J$4,I,L;D	L,L;C(F)(L),P;N	P,a1;A	f,I;Q	a9;a1:
A	E,m+0(FP)
C	G,44a;A	H,48a;V$36,G,P;D	P,P;A$-4294967292,T;A	T,(F)(P);V$40,G,P;D	P,P;V$4,G,T;C	T,(F)(P);V$44,G,P;D	P,P;A$2,T;C	T,(F)(P);D	K,P;A$8872313,T;C	T,(F)(P);V$12,G,P;D	P,P;C	f,(F)(P);V$20,G,P;D	P,P;A	f,(F)(P);V$28,G,P;D	P,P;A	f,(F)(P);D	I,P;C(F)(P),P;J$60,P,T;D	T,T;C(F)(T),T;N	T,a4;J$56,P,L;D	L,L;C(F)(L),F;N	F,a2;A	f,I;Q	a9;a2:q	56(E),(L,P);s	P,F;AB	ad;J	F<<4,L,F;q(F),(F,y);A	Ty6(SB),I;s	I,F;k	ac;A(y),G;A	K,I;O(G)
A	m+0(FP),K
C	40(K),G;N	G,a5;U	E,a3;A	32(K),I;Q	a8;a3:A	K,E;C	44a,G;A	f,I;Q	a9;a4:q	56(E),(P,Y);C(F)(L),I;s	Y,T;AB	ab;J	T<<4,P,F;q(F),(F,y);A	Ty10(SB),L;s	L,F;k	aa;A(y),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:N	E,a7;A	G,E;C	44a,G;A	f,I;Q	a9;a7:A	32(G),I;A	G,K;a8:A	48a,G;C(I)(G),I;A	K,E;C	44a,G;a9:C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
aa:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn18555(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),K;J$24,G,G;D	G,G;A	G,80a;C(K)(G),I;C	I,76a;A E,8a;C I,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a7;R$408,E;k	a6;A	K,E;C	76a,I;A E,8a;C I,16a;O ·gcasmFwdFn18493(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a7;A	32(K),F;N	E,a0;A$-1,H;Q	a2;a0:J$8,E,H;D	H,H;C(F)(H),H;N	H,a1;A$-1,H;Q	a2;a1:J$24,H,H;D	H,H;C(F)(H),H;a2:AK$31,H,a5
C	l2+16(FP),G
J$32,G,L;D	L,L;C(F)(L),L;J$4,L,L;D	L,L;C(F)(L),L;R$1,L;u	a3;A	f,E;Q	a4;a3:A	80a,L;C	f,(F)(L);J$20,G,L;D	L,L;C	H,(F)(L);A	K,E
C	l0+8(FP),I
C	l1+12(FP),K
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a7;a4:
C E,r0+24(FP)
Z(c)
a5:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A$9131175,I;A$1823,K;A$8569091,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$6,I;A$163,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;N	H,a7;A	f,E
C E,r0+24(FP)
Z(c)
a6:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A$9131175,I;A$1829,K;A$8569091,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$6,I;A$224,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,a8;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn1857(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;D	I,G;C(K)(G),F;U	F,a0;C	F,60a;C	f,(K)(G);A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;C	60a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),I
a0:J$4,I,G;D	G,G;C(K)(G),F;U	F,a2;C	F,68a;C	f,(K)(G);J$20,F,G;D	G,G;C(K)(G),G;U	G,a4;J$16,F,H;D	H,H;C(K)(H),H;Af$5,G,G;Q	a6;a1:
Z(c)
a2:J$8,I,G;D	G,G;C(K)(G),I;U	I,a3;C	I,56a;C	f,(K)(G);A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;C	56a,I;A E,8a;C I,16a;O ·gcasmFwdFn11459(SB)
A	m+0(FP),K
C	40(K),K;N	K,a1;a3:
Z(c)
a4:A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;C	68a,I;A E,8a;C I,16a;O ·gcasmFwdFn11459(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),I
Q	a2;a5:V$32,G,G;J$32,H,H;a6:J$8,H,L;D	L,L;X(K)(L),L;U	L,a7;C	H,64a;C	G,52a;D	H,G;C(K)(G),I;C	I,48a;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;C	48a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),I
C	52a,G;C	68a,F;C	64a,H;a7:R$32,G;k	a5;Q	a4

TEXT ·Fn18597(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;V$80,L,P;A	32(E),T;C	P,80(E);N	K,a0;A	f,I;Q	a5;a0:
A	E,m+0(FP)
C	H,l4+24(FP)
C	L,60a;V$48,L,H;V$32,L,P;D	P,P;A	P,64a;A$-1,Y;C	Y,(T)(P);V$36,L,P;D	P,P;C	F,(T)(P);V$40,L,F;D	F,F;C	G,(T)(F);V$44,L,G;D	G,G;A$5,F;C	F,(T)(G);D	H,G;C	K,(T)(G);V$68,L,G;V$52,L,F;V$60,L,P;D	G,G;D	F,F;C	f,(T)(F);V$12,L,Y;D	Y,Y;D	P,P;A	f,(T)(P);A	f,(T)(G);C(T)(F),G;C	G,(T)(Y);A(T)(P),G;V$20,L,F;D	F,F;A	G,(T)(F);V$68,L,G;D	G,G;A(T)(G),G;V$28,L,F;D	F,F;A	G,(T)(F);A	H,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18593(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;N	E,a1;C	60a,K;A	f,L;Q	a4;a1:A	32(G),I;C	60a,K;R$48,K;k	a2;A	64a,F;A	f,H;Q	a3;a2:A	64a,F;C(I)(F),H;AI$1,H;AF	NE,H;a3:R$0,H;AF	NE,L
C	l4+24(FP),P
U	P,a4;U	H,a4;C(I)(F),F;D	P,H;C	F,(I)(H);A$1,L;a4:r	E,L,I;A	G,E;A	K,L;a5:C	L,80(E);A	I,E
C E,r0+32(FP)
Z(c)
a6:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn18712(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),F;D	I,H;J$28,I,L;D	L,L;C(F)(H),P;C(F)(L),T;U	T,a1;A	H,80a;A	L,72a;A	f,K;Q	a4;a0:
Z(c)
a1:J$52,I,H;D	H,H;C	f,(F)(H);A	P,I;A$9129249,K;A$92,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2
C	l0+8(FP),I
A$9129249,K;A$93,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a0;a2:
Z(c)
a3:A	Y,K;a4:J	K<<2,P,Y;D	Y,Y;C(F)(Y),Y;U	Y,a7;C	K,68a;Q	a6;a5:A	I,Y;a6:J$4,Y,H;D	H,H;C(F)(H),F;C	F,64a;A	Y,I;A$9129249,K;A$108,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),F;C	64a,I;N	I,a5;A	72a,H;C(F)(H),T;A	80a,L;C(F)(L),P
C	l0+8(FP),I
C	68a,K;A	L,H;A	72a,L;a7:J	K<<2,P,Y;D	Y,Y;C	f,(F)(Y);J$1,K,Y;R	Y,T;AL	a3;Q	a1

TEXT ·Fn18880(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
n(E),AR;A$40,I;A$9132556,K;A$55,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;U	E,a0;C	E,68a;A	32(F),G;J$12,E,H;D	H,H;A$4,L;C	L,(G)(H);J$4,E,H;D	H,H
C	l3+20(FP),L
C	L,(G)(H);D	E,H
C	l1+12(FP),L
C	L,(G)(H);J$8,E,H;D	H,H;C	f,(G)(H);J$16,E,H;D	H,H;A$1,L;C	L,(G)(H)
C	l0+8(FP),H
D	H,L;C(G)(L),P;J$1,P,P;C	P,(G)(L);J$8,H,H;D	H,H;C(G)(H),I;A	E,K;A	F,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;R$0,E;AT	a3;A	G,E;C	68a,I;A$9132556,K;A$68,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	E,F;a0:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A$9132556,I;A$80,K;A$8769491,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$15,I;A$786690,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:
C	l2+16(FP),I
D	I,I;C	68a,K;J$32,K,K;D	K,K;A	32(G),G;C(G)(I),I;C	I,(G)(K);A$1,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn19040(SB),$64-8
M
A m+0(FP),E
A	32(E),I;A	·_consts+1272(SB),K;C	f,(I)(K);A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a4;A	32(I),G;A	·_consts+1280(SB),F;C	E,(G)(F);N	E,a0;A	·_consts+1272(SB),K;C(G)(K),K;A	f,F;Q	a2;a0:A	I,E;A$11722,I;A$11723,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18710(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),K;U	E,a1;J$24,E,F;D	F,F;A$11727,H;C	H,(K)(F);J$20,E,F;D	F,F;A$11726,H;C	H,(K)(F);J$12,E,F;D	F,F;A$11724,H;C	H,(K)(F);J$16,E,F;D	F,F;A$11725,H;C	H,(K)(F);a1:A	·_consts+1272(SB),F;C	E,(K)(F);A	·_consts+1280(SB),F;C(K)(F),F;A	G,I;A	K,G;A	E,K;a2:U	K,a3;A$1,E;Q	a6;a3:A	I,E;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:
Z(c)
a5:A	32(K),G;A	·_consts+1280(SB),E;C	f,(G)(E);A	·_consts+1272(SB),E;C(G)(E),E;R$0,E;AF	NE,E;A	f,F;a6:A	·_consts+1288(SB),I;R$0,F;AF	NE,K;r	E,K,E;C	E,(G)(I)
Z(c)

TEXT ·Fn19048(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),G;A	·_consts+1272(SB),F;C(G)(F),F;U	F,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	·_consts+1296(SB),H;C	I,(G)(H);J$48,F,F;D	F,F;A	·_consts+1272(SB),H;C(G)(H),H;J$48,H,H;D	H,H;C(G)(F),F;C	F,52a;C	f,(G)(H);A	·_consts+1272(SB),F;C(G)(F),I;A$11733,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn18717(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K;A	·_consts+1272(SB),G;C(K)(G),I
C	l0+8(FP),G
AK$31,G,a1;J$48,I,E;D	E,E;C	52a,I;C	I,(K)(E);a0:
Z(c)
a1:A E,8a;C I,16a;O ·Fn18712(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),G;A	·_consts+1304(SB),F;C(G)(F),I;U	I,a2;J$24,I,F;D	F,F;A$11734,H;C	H,(G)(F);a2:A$11735,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K;A	·_consts+1280(SB),G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),K
C	40(K),G;U	G,a4;a3:
Z(c)
a4:A	32(K),E;A	·_consts+1304(SB),I;C	f,(E)(I);A	·_consts+1272(SB),I;C	f,(E)(I);A	·_consts+1280(SB),I;C	f,(E)(I)
Z(c)

TEXT ·Fn19215(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),F;D	I,H;A	H,64a;C(F)(H),F;A$11822,K;A	I,G;A	F,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19016(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;A	64a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),G
J$4,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),F
C	l0+8(FP),H
J$16,H,L;D	L,L;A	L,64a;C(F)(L),I;J$16,H,G;A$11822,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19016(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;A	64a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),G
J$20,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),F
C	l0+8(FP),H
J$32,H,L;D	L,L;A	L,64a;C(F)(L),I;J$32,H,G;A$11822,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19016(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;A	64a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),G
J$36,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),F
C	l0+8(FP),H
J$48,H,L;D	L,L;A	L,64a;C(F)(L),I;J$48,H,G;A$11822,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19016(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;A	64a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),G
J$52,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),I
A$9118368,K;A$267,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a1;a0:
Z(c)
a1:
Z(c)

TEXT ·Fn19305(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9303019,I;A$61,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A$9303019,G;R	G,E;u	a3;A	·_consts+1312(SB),F;J	E,F,F;V	G,F,F;D	F,F;X(K)(F),F;V	G,E,G;N	F,a2;A	·_consts+472(SB),F;C(K)(F),F;U	F,a1;D	F,H;C(K)(H),H;U	H,a0;C	E,68a;C	G,92a;J$4,F,F;Q	an;a0:A	f,E;Q	a4;a1:A	f,E;Q	a4;a2:A	f,E;Q	a4;a3:A	f,E;a4:U	E,a6;D	E,G;X(K)(G),K;U	K,a6;C	E,100a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$1,E,K;R$4096,K;AY	a5;A	f,E;Q	ae;a5:
A	m+0(FP),E
C	l0+8(FP),I
C	100a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E
C	l0+8(FP),E
Q	ae;a6:A	I,E;A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9298737,I;A$61,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A$9298737,G;R	G,E;u	aa;A	·_consts+1320(SB),F;J	E,F,F;V	G,F,F;D	F,F;X(K)(F),F;V	G,E,G;N	F,a9;A	·_consts+472(SB),F;C(K)(F),F;U	F,a8;D	F,H;C(K)(H),H;U	H,a7;C	E,64a;C	G,80a;J$4,F,F;Q	ah;a7:A	f,E;Q	ab;a8:A	f,E;Q	ab;a9:A	f,E;Q	ab;aa:A	f,E;ab:N	E,ac;A	f,E;Q	ae;ac:D	E,G;X(K)(G),K;N	K,ad;A	f,E;Q	ae;ad:C	E,96a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$6,E,K;R$4096,K;AY	af;A	f,E;ae:
C E,r0+16(FP)
Z(c)
af:
A	m+0(FP),E
C	l0+8(FP),I
C	96a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E
A	m+0(FP),E
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),G
A	32(G),F
C	l0+8(FP),I
J	I,E,H;D	H,H;A$47,L;AD	L,(F)(H);A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),F
J	F,E,H;A	·_consts+1328(SB),L;X(G)(L),L;J$4,H,P;D	P,P;n	L,(G)(P);A	·_consts+1336(SB),L;C(G)(L),L;D	H,H;C	L,(G)(H);A	F,E
C E,r0+16(FP)
Z(c)
ag:J$4,L,L;A	F,I;C	80a,G;A	T,H;A	L,F;ah:C	H,76a;C	F,72a;A	I,E;A$9298737,I;A	H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,ai;C	76a,L;C	64a,P;J	P,L,L;A$9298737,T;V	T,L,T;D	T,T;X(H)(T),T;R$61,T;k	aj;Q	ak;ai:C	64a,P;aj:C	72a,L;D	L,T;C(H)(T),T;N	T,ag;Q	al;ak:A$9298736,G;V	G,L,E;A	F,I;A	H,K;Q	ab;al:A	F,I;A	H,K;A	f,E;Q	ab;am:J$4,L,L;A	F,I;C	92a,G;A	T,H;A	L,F;an:C	H,88a;C	F,84a;A	I,E;A$9303019,I;A	H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,ao;C	88a,L;C	68a,P;J	P,L,L;A$9303019,T;V	T,L,T;D	T,T;X(H)(T),T;R$61,T;k	ap;Q	aq;ao:C	68a,P;ap:C	84a,L;D	L,T;C(H)(T),T;N	T,am;Q	ar;aq:A$9303018,G;V	G,L,E;A	F,I;A	H,K;Q	a4;ar:A	F,I;A	H,K;A	f,E;Q	a4

TEXT ·Fn19353(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;V$32,L,P;A	32(E),T;C	P,80(E);R$20,L;u	a0;V$20,L,P;A	·_consts+1344(SB),Y;C(T)(Y),Y;V$4,L,W;D	W,W;C	Y,(T)(W);A	·_consts+1352(SB),Y;A(T)(Y),Y;V$12,L,W;D	W,W;A	Y,(T)(W);A	·_consts+1360(SB),Y;A(T)(Y),Y;D	P,P;A	Y,(T)(P);a0:N	I,a1;A	f,I;Q	ac;a1:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	L,68a;D	I,K;C(T)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn17148(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a9;A	32(K),G
C	l1+12(FP),F
D	F,F;C	E,(G)(F);N	E,a2;A	K,E;C	68a,L;A	f,I;Q	ac;a2:
C	l0+8(FP),F
J$16,F,F;D	F,F;C(G)(F),I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn17148(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;C	68a,F;R$20,F;N	G,a9;A	32(K),G
C	l2+16(FP),H
D	H,H;C	E,(G)(H);N	E,a3;A	K,E;A	F,L;A	f,I;Q	ac;a3:
C	l0+8(FP),H
J$8,H,L;D	L,L;C(G)(L),I;N	I,a5;k	a4;A$20,L;Q	a6;a4:V$8,F,L;D	L,L;C(G)(L),L;Q	a6;a5:A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn17001(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;C	68a,F;R$20,F;N	G,a9;A	32(K),G
C	l0+8(FP),H
A	E,L;a6:
C	l3+20(FP),P
D	P,P;C	L,(G)(P);J$12,H,H;D	H,H;C(G)(H),I;N	I,a8;k	a7;A$1,I;Q	ab;a7:V$4,F,I;D	I,I;C(G)(I),I;Q	ab;a8:A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn17001(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,aa;a9:A	f,E
C E,r0+32(FP)
Z(c)
aa:A	32(K),G;C	68a,F;A	E,I;ab:
C	l4+24(FP),H
D	H,H;C	I,(G)(H);A	K,E;A	F,L;A$1,I;ac:C	L,80(E);A	I,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn19451(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;A	32(E),L;R$65536,H;Al	a0;V$32,F,F;C	F,80(E);U	I,a2
A	E,m+0(FP)
C	I,l0+8(FP)
D	I,F;C(L)(F),H;R$0,H;AW	a3
C	K,l1+12(FP)
A	F,80a;A	f,G;A	f,H;Q	a6;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:J$4,I,F;D	F,F;C(L)(F),I;A$9128290,K;A$478,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4
C	l0+8(FP),I
A$9128290,K;A$479,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	F,E;Q	a2;a4:
Z(c)
a5:J$4,G,G;a6:J$4,I,P;D	P,P;C(L)(P),P;J	P,G,P;D	P,P;C(L)(P),P;U	P,a8;C	G,76a;C	H,72a;J$24,I,T;D	T,T;C(L)(T),L;U	L,a7;q	56(E),(T,Y);s	Y,L;AB	ac;J	L<<4,T,L;q(L),(L,y);A	Ty9(SB),T;s	T,L;k	ab;A(y),G;A	K,I;A	P,K;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),L
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,G;A	80a,F;C	72a,H;Q	a8;a7:q	56(E),(L,T);C	K,Y;s	T,Y;AB	aa;J	Y<<4,L,L;q(L),(L,y);A	Ty7(SB),T;s	T,L;k	a9;A(y),K;A	P,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),L
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,G;A	80a,F;C	72a,H;a8:J$1,H,H;C(L)(F),P;R	H,P;AT	a5;Q	a3;a9:A	L,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	L,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);AS$0

TEXT ·Fn19490(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
n(E),AR;U	I,a3
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
R$3,K;AL	a0;U	F,a2;a0:A$36,I;A$9133983,K;A$108,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a1;A	32(F),I;J$32,E,K;D	K,K;C	f,(I)(K);J$4,E,K;D	K,K
C	l0+8(FP),G
C	G,(I)(K);J$8,E,K;D	K,K
C	l2+16(FP),G
C	G,(I)(K);J$12,E,K;D	K,K
C	l3+20(FP),G
C	G,(I)(K);D	E,K
C	l1+12(FP),G
C	G,(I)(K)
C E,r0+24(FP)
Z(c)
a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A$9133983,I;A$107,K;A$8474582,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$40,I;A$105,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;A	f,E
C E,r0+24(FP)
Z(c)
a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A$9133983,I;A$103,K;A$8474582,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$40,I;A$786690,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn19500(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;A$12,I;A$9124096,K;A$110,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;U	E,a5;C	E,76a;A	F,E;A E,8a;O ·gcasmFwdFn17400(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a2;A	32(I),K;C	76a,G;D	G,F;C	E,(K)(F);N	E,a0;A$524291,E;A$116,K;Q	a1;a0:A	F,80a;J$4,G,G;D	G,G;C	f,(K)(G);A	I,E;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a2;A	32(I),K;C	76a,G;J$8,G,F;D	F,F;C	E,(K)(F);N	E,a4;A	80a,G;C(K)(G),K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn17401(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	E,I;A$524303,E;A$123,K;a1:C	E,72a;C	K,68a;A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9124096,I;C	68a,K;A$8651630,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$11,I;C	72a,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;C	76a,I;A$9124096,K;A$130,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:
C	l0+8(FP),I
J$12,I,I;D	I,I;C	G,(K)(I);A$1,E
C E,r0+16(FP)
Z(c)
a5:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19621(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;D	K,F;D	I,H;C(G)(H),H;D	H,L;C(G)(F),F;C(G)(L),L;N	L,a5;J$4,F,L;D	L,L;J$4,H,H;D	H,H;D	F,F;C(G)(L),K;C(G)(H),I;C(G)(F),F;U	F,a2;D	K,F;C(G)(F),K;J$4,I,F;D	F,F;C(G)(F),F;r$256,F,F;J$4,K,H;D	H,H;C(G)(H),G;r$256,G,G;R	F,G;u	a0;R$0,F;A$-1,I;A$1,K;w	NE,I,K,I;Q	a1;a0:C	F,72a;A E,8a;S(I,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,G;V	E,G,G;C	72a,F;R$0,F;w	NE,G,E,I;a1:A	I,E
C E,r0+16(FP)
Z(c)
a2:J$4,I,F;D	F,F;C(G)(F),F;r$256,F,F;J$4,K,H;D	H,H;C(G)(H),G;r$256,G,G;R	F,G;u	a3;R$0,F;A$-1,I;A$1,K;w	NE,I,K,I;Q	a4;a3:C	F,84a;A E,8a;S(I,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,G;V	E,G,G;C	84a,F;R$0,F;w	NE,G,E,I;a4:A	I,E
C E,r0+16(FP)
Z(c)
a5:R$1,L;k	aa;D	F,L;C(G)(L),L;R$1,L;k	aa;J$4,H,H;D	H,H;C(G)(H),L;D	L,L;C(G)(L),I;J$4,F,F;D	F,F;C(G)(F),L;D	L,L;C(G)(L),K;J$4,I,L;D	L,L;C(G)(L),L;r$256,L,L;J$4,K,P;D	P,P;C(G)(P),P;r$256,P,P;R	L,P;u	a6;R$0,L;A$-1,L;A$1,P;w	NE,L,P,T;Q	a7;a6:
A	E,m+0(FP)
A	H,96a;A	F,88a;C	L,80a;A E,8a;S(I,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,G;V	E,G,F
A	m+0(FP),H
A	32(H),L;C	80a,P;R$0,P;w	NE,F,E,T;A	H,E;A	88a,F;A	96a,H;A$1,P;A	L,G;A$-1,L;a7:N	T,ad;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),I;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),K;J$4,I,F;D	F,F;C(G)(F),F;r$256,F,F;J$4,K,H;D	H,H;C(G)(H),G;r$256,G,G;R	F,G;u	a8;R$0,F;w	NE,L,P,I;Q	a9;a8:C	F,76a;A E,8a;S(I,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,G;V	E,G,G;C	76a,F;R$0,F;w	NE,G,E,I;a9:A	I,E
C E,r0+16(FP)
Z(c)
aa:J$4,H,H;D	H,H;C(G)(H),H;D	H,H;C(G)(H),I;J$4,F,F;D	F,F;C(G)(F),K;J$4,I,F;D	F,F;C(G)(F),F;r$256,F,F;J$4,K,H;D	H,H;C(G)(H),G;r$256,G,G;R	F,G;u	ab;R$0,F;A$-1,I;A$1,K;w	NE,I,K,I;Q	ac;ab:C	F,68a;A E,8a;S(I,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,G;V	E,G,G;C	68a,F;R$0,F;w	NE,G,E,I;ac:A	I,T;ad:A	T,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19680(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),K;C	K,96a;V$64,K,G;A	32(E),F;C	G,80(E);N	I,a0;A	f,G;Q	a1;a0:D	I,G;C(F)(G),G;a1:
A	E,m+0(FP)
A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn19065(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a6;N	E,a2;C	96a,P;A	f,I;Q	ac;a2:A	32(K),L;C	96a,P;V$60,P,T;D	T,T;V$56,P,Y;C	Y,(L)(T);AG$31,E,a3;A	f,I;Q	ac;a3:C	Y,100a;V$56,P,T;D	T,T;C	E,(L)(T);V$60,P,I;A	K,E;A$24356064,K;A$73,G;A$4,F;A$12124,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn19067(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;A	32(L),K;U	E,a4;D	E,I;C(K)(I),I;A	L,K;C	96a,P;Q	ac;a4:A	·_consts+1368(SB),G;C(K)(G),I;N	I,a5;A	L,K;C	96a,P;A	f,I;Q	ac;a5:A	L,E;A E,8a;C I,16a;O ·gcasmFwdFn19455(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;A	·_consts+1368(SB),F;C(G)(F),I;C	100a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn19446(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	32(G),I;A	·_consts+1368(SB),K;C(I)(K),K;N	K,a8;A	f,I;Q	ab;a8:AG$31,E,a9;A	f,I;Q	ab;a9:D	K,F;C(I)(F),F;R	F,E;Al	aa;A	f,I;Q	ab;aa:J$4,K,K;D	K,K;C(I)(K),K;J	E<<2,K,K;D	K,K;C(I)(K),I;ab:A	G,K;C	96a,P;ac:C	P,80(K);A	I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19774(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),H;V$16,H,L;C	L,80(E);V$4,H,L;D	L,L;C	G,(F)(L);N	K,a0;A$-1,P;Q	a1;a0:D	K,P;C(F)(P),P;a1:R$0,P;AW	a2
A	E,m+0(FP)
C	K,l1+12(FP)
C	H,68a;A	L,80a;A	f,I;Q	a4;a2:C	H,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a3:C	68a,H;A	80a,L;A	F,I;A	K,F
C	l1+12(FP),K
a4:C	I,76a;N	K,a5;A	f,G;Q	a8;a5:AG$31,I,a6;A	f,G;Q	a8;a6:D	K,G;C(F)(G),G;R	G,I;Al	a7;A	f,G;Q	a8;a7:J$4,K,G;D	G,G;C(F)(G),G;J	I<<2,G,G;D	G,G;C(F)(G),G;a8:C	G,72a;A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn17001(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,af;R$5,E;k	a9;A$24359824,E;Q	aa;a9:R$17,E;k	ab;A$24359832,E;aa:A	32(K),F;J$4,E,H;D	H,H;C(F)(H),F;C	68a,H;V$4,H,G;A	K,E;A	f,I;A	F,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19780(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,af;A	32(E),K;Q	ac;ab:C	68a,F;V$4,F,G;A	K,E;A	f,I;C	72a,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19787(SB)
A	m+0(FP),E
C	40(E),F;N	F,af;A	32(E),K;ac:
C	l1+12(FP),I
N	I,ad;A$-1,G;Q	ae;ad:D	I,G;C(K)(G),G;ae:C	76a,F;J$1,F,F;R	F,G;AT	a3;A	80a,I;C(K)(I),G;C	68a,H;Q	a2;af:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn19784(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$4,I,G;D	G,G;C(K)(G),G;J$16,I,F;D	F,F;X(K)(F),F;V$1,G,H;AG$2,F,a1;J$8,I,F;D	F,F;C(K)(F),F;R$0,F;AW	a0;D	I,L;C(K)(L),L;A	f,P;A	f,T;Q	ax;a0:A	f,K;Q	av;a1:N	G,a2;A	f,K;Q	a3;a2:D	I,G;C(K)(G),G;J	H<<2,G,G;D	G,G;C(K)(G),K;AM$16,K,$16,G;R$0,G;A$16,F;w	NE,F,f,F;w	NE,G,K,G;AM$8,G,$24,L;R$0,L;A$8,P;w	NE,P,f,P;w	NE,L,G,G;AM$4,G,$28,L;R$0,L;A$4,T;w	NE,T,f,T;w	NE,L,G,G;AM$2,G,$30,L;R$0,L;A$2,Y;w	NE,Y,f,Y;w	NE,L,G,G;R$0,K;AF	NE,K;AC	H<<5,K,K;AC	F,K,K;AC	P,K,K;AC	T,K,K;AC	Y,K,K;R$1,G;AF	HI,G;J	G,K,K;a3:
A	E,m+0(FP)
R$127,K;AT	a4;A E,8a;C I,16a;O ·gcasmFwdFn17278(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,ac
C E,r0+16(FP)
Z(c)
a4:A E,8a;C I,16a;O ·gcasmFwdFn17277(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,ac;N	E,a5;A	f,E;Q	ah;a5:C	E,72a;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,84a;J$3,E,I;C	I,80a
A	m+0(FP),E
A$9127126,K;A$148,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),K
C	40(K),G;N	G,ac;U	E,ab;C	E,76a;A	32(K),G;C	72a,F;D	F,H;X(G)(H),H;R$45,H;k	a8;C	80a,H;R$2,H;AY	a6;C	84a,L;A	f,I;Q	at;a6:C	84a,L;AI$3,L;k	a7;A$8432629,P;Q	ar;a7:A	E,I;A$8432629,P;Q	aq;a8:C	80a,H;R$2,H;AY	a9;C	84a,L;A	f,I;Q	ao;a9:C	84a,L;AI$3,L;k	aa;A$8432686,P;Q	ae;aa:A	E,I;A$8432686,P;Q	ad;ab:A	K,E;C	72a,I;A$9127126,K;A$150,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,ac;A	f,E
C E,r0+16(FP)
Z(c)
ac:A	f,E
C E,r0+16(FP)
Z(c)
ad:D	E,T;n	f,(G)(T);ae:A	K,E;A	P,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),E
A	32(E),K;C	72a,I;af:C	84a,G;AI$3,G;u	ag;C	76a,F;C	80a,H;A	f,L;Q	ai;ag:A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),E
C	72a,I;A$9127126,K;A$162,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),K
C	40(K),K;N	K,ac;C	76a,E;ah:
C E,r0+16(FP)
Z(c)
ai:J	F,L,P;D	P,T;X(K)(T),T;U	T,aj;J$1,L,L;R	H,L;k	ai;Q	ag;aj:J$2,G,H;R	H,L;u	ak;A	f,H;Q	al;ak:D	P,G;n	f,(K)(G);Q	ag;al:J	H,I,T;D	T,Y;X(K)(Y),Y;J	P,H,W;A	Y,d;U	d,am;D	W,d;n	Y,(K)(d);J$1,H,H;Ah	L,Y;J	G,Y,Y;J$3,Y,Y;R	H,Y;k	al;J$1,T,I;J$1,W,P;Q	ak;am:A	W,P;A	T,I;Q	ak;an:A	P,I;ao:A	·_consts+1384(SB),P;J	I,P,P;D	P,P;X(G)(P),P;J	E,I,T;A	P,Y;U	Y,ap;D	T,Y;n	P,(G)(Y);J$1,I,P;J$2,L,Y;R	P,Y;k	an;J$1,T,T;A$8432687,Y;J	I,Y,P;A	E,I;A	T,E;Q	ad;ap:A$8432686,Y;J	I,Y,P;A	E,I;A	T,E;Q	ad;aq:D	E,T;n	f,(G)(T);ar:A	K,E;A	P,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),E
A	32(E),K;C	72a,G;J$1,G,I;Q	af;as:A	P,I;at:A	·_consts+1376(SB),P;J	I,P,P;D	P,P;X(G)(P),P;J	E,I,T;A	P,Y;U	Y,au;D	T,Y;n	P,(G)(Y);J$1,I,P;J$2,L,Y;R	P,Y;k	as;J$1,T,T;A$8432630,Y;J	I,Y,P;A	E,I;A	T,E;Q	aq;au:A$8432629,Y;J	I,Y,P;A	E,I;A	T,E;Q	aq;av:R$0,G;w	NE,K,f,K;Q	a3;aw:V$1,F,F;J$4,L,L;V$1,H,H;ax:D	L,Y;C(K)(Y),Y;AM$16,Y,$16,W;R$0,H;A$-1,d;w	NE,P,d,P;R$0,W;w	NE,W,Y,j;AM$8,j,$24,l;R$0,l;w	NE,l,j,j;AM$4,j,$28,t;R$0,t;w	NE,t,j,j;AM$2,j,$30,v;R$0,v;w	NE,v,j,j;R$0,W;U	H,ay;A	f,Y;Q	az;ay:A$16,W;w	NE,W,f,z;R$0,l;A$8,l;w	NE,l,f,AE;R$0,t;A$4,t;w	NE,t,f,AO;R$0,v;A$2,v;w	NE,v,f,AN;R$0,Y;AF	NE,Y;AC	z,Y,Y;AC	AE,Y,Y;AC	AO,Y,Y;AC	AN,Y,Y;R$1,j;AF	HI,j;J	j,Y,Y;az:Ah	P,W;r$32,W,W;J	T,W,T;J	T,Y,T;R$1,F;k	aw;A	T,K;Q	av

TEXT ·Fn19909(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;V$48,F,H;C	H,80(E);J$4,I,L;D	L,L;C(G)(L),L;R$23,L;k	a0;D	I,L;C(G)(L),L;R$13,L;u	a1;A	f,I;Q	a4;a0:R$24,L;k	a3;D	I,L;C(G)(L),L;R$15,L;k	a2;a1:A	f,L;Q	a5;a2:A	f,I;Q	a4;a3:A	f,I;a4:C	F,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a5:J$8,I,P;D	P,P;C(G)(P),P;J	P,L,T;D	T,T;X(G)(T),T;V$48,T,T;R$10,T;AB	an;J$1,L,L;D	I,T;C(G)(T),T;V$1,T,Y;R	L,Y;AT	a5;J	P,T,L;V$1,L,L;D	L,L;X(G)(L),G;R$90,G;u	a6;A	f,I;Q	a4;a6:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,72a;C	H,64a;V$64,F,G;C	G,80(E);N	I,a7;V$56,F,I;C	I,60a;A E,8a;C I,16a;O ·gcasmFwdFn37737(SB);A 24a,E
A	m+0(FP),E
A	32(E),K;C	72a,G;V$8,G,F;D	F,F;A	f,(K)(F);V$16,G,F;D	F,F;A	f,(K)(F);V$24,G,F;D	F,F;A	f,(K)(F);V$32,G,F;D	F,F;A	f,(K)(F);V$40,G,G;D	G,G;A	f,(K)(G);C	64a,G;D	G,F;A	f,(K)(F);C	60a,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn17483(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;R$0,E;AF	NE,F;Q	a8;a7:A	I,K;A	H,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn17490(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	G,K;A	F,G;A	E,F;a8:C	64a,H;C	H,80(K);N	F,a9;A	K,E;C	72a,F;A	f,I;Q	a4;a9:C	72a,F;V$28,F,L;D	L,L;C(G)(L),L;A	L,P;J$1900,P,T;A$9999,Y;s	Y,T;AZ	aa;A	f,E;Q	am;aa:V$36,F,Y;D	Y,Y;C(G)(Y),Y;R$0,Y;AT	ab;A	f,E;Q	am;ab:V$32,F,W;D	W,W;C(G)(W),W;A	W,d;J$1,d,j;s$12,j;AZ	ac;A	f,E;Q	am;ac:D	H,H;V$44,F,l;D	l,l;V$40,F,t;D	t,t;A$1,v;Af	j,v,j;C(G)(H),H;C(G)(l),l;C(G)(t),t;A$5546,v;TST	v,j;u	ad;A$31,L;Q	ag;ad:A$2640,v;TST	v,j;k	af;s$1,d;u	ae;A	f,E;Q	am;ae:r$65535,T,T;A$-1030792151,j;Aq	j,T,T;AV$2,T,j;r$3,L,L;AV$4,T,T;A$42949672,v;R	v,j;A$29,j;A$28,v;w	HI,j,v,z;R$0,L;w	NE,v,z,L;A$10737418,v;R	v,T;w	HI,L,j,L;Q	ag;af:A$30,L;ag:A	Y,T;s	T,L;AB	ah;A	f,E;Q	am;ah:R$59,H;AW	ai;A	f,E;Q	am;ai:R$59,l;AW	aj;A	f,E;Q	am;aj:R$23,t;AW	ak;A	f,E;Q	am;ak:A	l,L;A	t,Y;AC	Y,L,j;AC	H,j,j;AG$63,j,al;A	f,E;Q	am;al:A	G,112a
C	l1+12(FP),K
D	K,K;A	K,104a;Av$6,l,$32,K;V	L<<2,K,K;A$3600,G;Ay	G,K,Y,K;J	H,K,K;A	K,96a;R$1,W;A$65533,K;A$9,G;w	GT,K,G,K;J	d,K,K;J$1,K,K;A$153,G;Aq	G,K,K;J$2,K,K;r$65535,K,K;A$3435973837,G;MUL	G,K,K;J	K>>34,T,K;A	K,88a;R$2,W;AF	LT,K;D	K,K;V	K,P,K;A	K,80a;J$1900,K,G;A$67037,F;J	K,F,K;s$0,G;w	LT,K,G,K;AD	K,E;A$400,I;U I,gcasmdivs1004;AI$1,I;u gcasmdivs1004;Aw I,E,E;B gcasmdivd1004;gcasmdivs1004:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd1004:D	E,K;AD	K,K;A	80a,G;A$-400,F;Ay	F,G,K,G;J$1900,G,F;A	88a,H;A$146097,L;Ay	L,H,K,K;A$365,H;Ay	G,K,H,K;A	K,88a;AD	F,E;C	E,76a;A$4,I;U I,gcasmdivs1084;AI$1,I;u gcasmdivs1084;Aw I,E,E;B gcasmdivd1084;gcasmdivs1084:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd1084:C	E,68a;C	76a,E;A$-100,I;U I,gcasmdivs1100;AI$1,I;u gcasmdivs1100;Aw I,E,E;B gcasmdivd1100;gcasmdivs1100:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd1100:C	68a,K;D	K,K;AD	K,K;A	88a,G;J	K,G,K;D	E,G;AD	G,G;J	G,K,K;A	96a,G;A$86400,F;Ay	K,G,F,K;A$2243721600,G;V	G,K,K;A	104a,G;A	112a,F;A	K,(F)(G)
A	m+0(FP),K
C	72a,F;A$1,E;am:R$0,E;AF	NE,I;A	K,E;Q	a4;an:A	f,I;Q	a4

TEXT ·Fn19936(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a4
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),G;J$40,I,F;D	F,F;C(G)(F),I;A$12028,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G
C	l0+8(FP),F
J$44,F,H;D	H,H;A	H,64a;C(G)(H),I;U	I,a0;J$24,I,L;D	L,L;A$12255,P;C	P,(G)(L);a0:A$12256,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G;A	64a,F;C	f,(G)(F)
C	l0+8(FP),F
J$52,F,H;D	H,H;A	H,64a;C(G)(H),I;U	I,a1;J$24,I,L;D	L,L;A$12255,P;C	P,(G)(L);a1:A$12256,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G;A	64a,F;C	f,(G)(F)
C	l0+8(FP),F
J$60,F,H;D	H,H;A	H,64a;C(G)(H),I;U	I,a2;J$24,I,L;D	L,L;A$12255,P;C	P,(G)(L);a2:A$12256,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G;A	64a,F;C	f,(G)(F)
C	l0+8(FP),F
J$68,F,H;D	H,H;A	H,64a;C(G)(H),I;U	I,a3;J$24,I,L;D	L,L;A$12255,P;C	P,(G)(L);a3:A$12256,K;A E,8a;S(I,K),16a;O ·Fn19451(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),F;A	64a,H;C	f,(F)(H)
C	l0+8(FP),H
J$80,H,H;D	H,H;C(F)(H),I;A$9126223,K;A$375,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5
C	l0+8(FP),I
A$9126223,K;A$376,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn20078(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;C	80(E),L;V$16,L,P;C	P,80(E);V$4,L,P;D	P,P;C	f,(H)(P);N	K,a0;A	f,I;Q	a7;a0:N	I,a1;A	f,I;Q	a7;a1:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	L,76a;V$4,L,G;A	K,I;A	F,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn20075(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;N	E,a2;A	F,E;C	76a,L;A	f,I;Q	a7;a2:A	32(F),K
C	l1+12(FP),G
J$84,G,H;D	H,H;C(K)(H),L;J$1,L,P;C	P,(K)(H);R$0,L;AT	a3;A	F,E;C	76a,L;A	f,I;Q	a7;a3:
C	l0+8(FP),G
J$4,G,G;D	G,G;A	G,80a;C(K)(G),I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn19369(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),I
J$40,I,F;D	F,F;A$1,H;C	H,(G)(F);J$12,I,F;D	F,F
C	l3+20(FP),L
C	L,(G)(F);A	80a,F
C	l1+12(FP),L
C	L,(G)(F);J$88,L,F;D	F,F;C(G)(F),F;AP$61440,F;k	a4;J$8,I,F;D	F,F;C	H,(G)(F)
C	l2+16(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn20086(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;C	76a,L;A	E,I;A	G,E;Q	a7;a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a5;A$9133150,I;A$130,K;A$8499843,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$57,I;A$786691,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;U	L,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	H,E;C	76a,L;A	f,I;a7:C	L,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn20456(SB),$80-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C	80(E),T;C	96(E),Y;V	Y,T,Y;R$65536,Y;AQ	a0;O Hp4(SB);Q	ac;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	L,l5+28(FP)
A	32(E),Y;V$32,T,T;C	T,80(E);J$80,I,T;D	T,T;X(Y)(T),W;A$253,d;r	d,W,W;AC	P<<1,W,P;n	P,(Y)(T);U	F,a2
C	K,l1+12(FP)
C	G,l2+16(FP)
A	F,K;A	H,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn20546(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;N	E,a1;A	f,E;Q	a8;a1:A	32(F),Y;A	F,E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l5+28(FP),L
a2:U	K,a5;J$60,I,F;D	F,F;C(Y)(F),F;R	F,G;k	a4;J$112,I,F;D	F,F;C(Y)(F),F;D	F,F;C(Y)(F),F;q	56(E),(H,P);s	P,F;AB	ab;J	F<<4,H,F;q(F),(F,y);A	Ty5(SB),H;s	H,F;k	aa;A(y),F;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a6;N	E,a3;A	f,E;Q	a8;a3:A	F,E
C	l0+8(FP),I
C	l5+28(FP),L
Q	a5;a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A$9122646,I;A$54,K;A$8498965,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A$57,I;A$105,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a6;A	f,E;Q	a9;a5:A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn20462(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a7;a6:A	f,E
C E,r0+40(FP)
Z(c)
a7:A	G,F;a8:A	F,H;a9:C	80(H),I;J$32,I,I;C	I,80(H)
C E,r0+40(FP)
Z(c)
aa:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn20904(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),H;J$120,I,L;D	L,L;A	L,80a;C(H)(L),P;U	P,a0;A	P,I;A$64,K;A$9126479,G;A$1630,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18836(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H
C	l0+8(FP),I
A	80a,L;a0:J$124,I,P;D	P,P;C(H)(P),P;U	P,a1;D	I,L;C(H)(L),L;J$4,L,L;D	L,L;C(H)(L),K;A	P,I;A$9126479,G;A$1632,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18836(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H
C	l0+8(FP),I
A	80a,L;a1:J$32,I,P;D	P,P;C(H)(P),T;U	T,a3;J$40,I,Y;D	Y,Y;C(H)(Y),Y;U	Y,a2;A	P,72a;D	I,L;C(H)(L),L;J$8,L,L;D	L,L;C(H)(L),K;A	Y,I;A$9126479,G;A$1641,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18836(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),F;A	72a,H;C(F)(H),T;a2:A	T,I;A$9126479,K;A$1642,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H
C	l0+8(FP),I
A	80a,L;a3:A	f,(H)(L);J$32,I,E;D	E,E;A	f,(H)(E);J$40,I,E;D	E,E;A	f,(H)(E);J$48,I,E;D	E,E;C	f,(H)(E)
Z(c)
a4:
Z(c)

TEXT ·Fn2093(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;N	H,a3;J$16,I,H;D	H,H;C(F)(H),H;V$8,H,H;D	H,H;C(F)(H),H;J$32,H,L;D	L,L;A(F)(L),L;CBZ	L,a0;D	H,E;C(F)(E),E;J$8,H,I;D	I,I;A(F)(I),I;J$24,H,G;D	G,G;A(F)(G),G;V$1,I,I;V$1,G,G;r	G,I,I;J	I<<4,E,E;Q	a1;a0:
C	K,l1+12(FP)
A	·_consts+168(SB),H;C(F)(H),I;A$8891695,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),F
C	l1+12(FP),K
A	f,E;a1:U	E,a2;D	E,I;C(F)(I),I;J$4,E,G;D	G,G;C(F)(G),G;J$8,E,E;D	E,E;C(F)(E),E;J$8,K,H;D	H,H;C	E,(F)(H);J$4,K,H;D	H,H;C	G,(F)(H);D	K,K;C	I,(F)(K);AP$65280,E;u	a2;D	I,E;C(F)(E),I;J$1,I,I;C	I,(F)(E);a2:
Z(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn2118(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,80a;V$16,H,G;C	G,80(E);V$4,H,L;D	L,L;A	L,112a;C	f,(F)(L);V$8,H,L;D	L,L;A	L,104a;C	f,(F)(L);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$4,H,P;C	P,(F)(L);V$12,H,L;D	L,L;V$8,H,H;C	H,(F)(L);A$9511338,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;AI$1,E;u	a1;A	32(F),K
C	l0+8(FP),G
J$16,G,G;D	G,G;A	G,96a;C(K)(G),G;V$8,G,G;D	G,G;C(K)(G),I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn1973(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	96a,H;C(F)(H),H;V$8,H,H;D	H,H;A	104a,L;C(F)(L),L;C(F)(H),H;A	112a,P;C(F)(P),P;CBZ	L,a0;C	H,76a;Q	a3;a0:A	E,F;a1:C	80a,E;C	E,80(F)
Z(c)
a2:A	32(E),T;V$1,F,L;C	84a,Y;J$16,Y,P;C	76a,H;A	T,F;a3:C	P,84a;A	L,88a;D	H,H;C(F)(H),I;A	P,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1956(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a4;A	88a,F;s$1,F;k	a2;Q	a0;a4:
Z(c)

TEXT ·Fn21185(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),G;C	G,68a;V$16,G,F;A	32(E),H;C	F,80(E);U	I,a0;J$68,I,L;D	L,L;C(H)(L),L;U	L,a0;V$8,G,P;D	P,P;C	L,(H)(P);V$4,G,G;D	G,G;C	f,(H)(G);J$72,I,G;D	G,G;C(H)(G),G;D	F,L;C	G,(H)(L);A	F,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn17107(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;AG$31,E,a3;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A$9118415,I;A$826,K;A$8678867,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$57,I;A$524301,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a1;A	H,G;A	f,E;Q	a3;a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A$9118415,I;A$816,K;A$8678867,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$57,I;A$786690,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;U	L,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	H,G;A	f,E;a3:C	68a,I;C	I,80(G)
C E,r0+24(FP)
Z(c)

TEXT ·Fn21387(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),K;C	80(E),G;C	G,100a;V$16,G,F;C	F,80(E);V$4,G,G;D	G,G;A	G,112a;C	f,(K)(G);A$24125804,I;A E,8a;C I,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;C	E,108a;U	E,a1;q	56(K),(F,H)
C	l4+24(FP),L
s	H,L;AB	a6;J	L<<4,F,F;q(F),(F,y);A	Ty5(SB),I;s	I,F;k	a5;A(y),F;C	100a,H;V$4,H,H;A	K,E
C	l0+8(FP),I
A	H,K
C	l5+28(FP),G
O(F)
A	m+0(FP),F
C	40(F),H;N	H,a2;R$0,E;AT	a0;A	F,K;Q	a1;a0:C	E,104a;A	F,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn19055(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),P;A	112a,T;C(P)(T),H;C	108a,I
C	l3+20(FP),G
C	l2+16(FP),F
C	104a,L;A	E,P;A	K,E;A	P,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn17072(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a2;N	E,a3;A	P,K;a1:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9118415,I;A$107,K;A$8702519,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$57,I;A$524301,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;C	108a,I;A E,8a;C I,16a;O ·gcasmFwdFn17071(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),F;A	112a,H;C(F)(H),I;A$9118415,K;A$109,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	f,E;Q	a4;a2:A	f,E
C E,r0+32(FP)
Z(c)
a3:A	P,F;C	108a,E;a4:C	100a,I;C	I,80(F)
C E,r0+32(FP)
Z(c)
a5:A	F,E;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);AS$0

TEXT ·Fn21388(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),K;C	80(E),G;C	G,100a;V$16,G,F;C	F,80(E);V$4,G,G;D	G,G;A	G,112a;C	f,(K)(G);A$24363064,I;A E,8a;C I,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;C	E,108a;U	E,a1;q	56(K),(F,H)
C	l4+24(FP),L
s	H,L;AB	a6;J	L<<4,F,F;q(F),(F,y);A	Ty5(SB),I;s	I,F;k	a5;A(y),F;C	100a,H;V$4,H,H;A	K,E
C	l0+8(FP),I
A	H,K
C	l5+28(FP),G
O(F)
A	m+0(FP),F
C	40(F),H;N	H,a2;R$0,E;AT	a0;A	F,K;Q	a1;a0:C	E,104a;A	F,E
C	l1+12(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn19055(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),P;A	112a,T;C(P)(T),H;C	108a,I
C	l3+20(FP),G
C	l2+16(FP),F
C	104a,L;A	E,P;A	K,E;A	P,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn20006(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a2;N	E,a3;A	P,K;a1:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9118415,I;A$171,K;A$8413080,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$57,I;A$524299,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;C	108a,I;A E,8a;C I,16a;O ·gcasmFwdFn19998(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),F;A	112a,H;C(F)(H),I;A$9118415,K;A$173,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	f,E;Q	a4;a2:A	f,E
C E,r0+32(FP)
Z(c)
a3:A	P,F;C	108a,E;a4:C	100a,I;C	I,80(F)
C E,r0+32(FP)
Z(c)
a5:A	F,E;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);AS$0

TEXT ·Fn21391(SB),$112-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C	80(E),H;C	H,76a;V$16,H,L;A	32(E),P;C	L,80(E);U	F,a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a5;A$9133494,I;A$175,K;A$8982988,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$57,I;A$524550,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a5;A	f,E;Q	a7;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
V$4,H,F;D	F,F;A	F,96a;C	f,(P)(F);V$4,H,K;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn17703(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),F;R$0,E;AT	a1;A	96a,H;A	f,E;Q	a4;a1:A	96a,H;C(F)(H),L;N	L,a2;A	f,E;Q	a4;a2:C	E,84a;C	L,80a;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a3;A	32(G),F;A	96a,H;A	f,E;Q	a4;a3:C	E,88a;A	E,I;C	80a,K;A	G,E;C	84a,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;C	E,72a;A	F,E;C	88a,I;A E,8a;C I,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;A	E,G;A	96a,H;C	72a,E;a4:C	E,92a;C(F)(H),I;A	G,E;A$9133494,K;A$97,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;U	H,a6;a5:A	f,E
C E,r0+40(FP)
Z(c)
a6:A	F,H;C	92a,E;a7:C	76a,I;C	I,80(H)
C E,r0+40(FP)
Z(c)

TEXT ·Fn21393(SB),$112-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C	80(E),H;C	H,76a;V$16,H,L;A	32(E),P;C	L,80(E);U	F,a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a5;A$9133494,I;A$177,K;A$8983003,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$57,I;A$524550,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a5;A	f,E;Q	a7;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
V$4,H,F;D	F,F;A	F,96a;C	f,(P)(F);V$4,H,K;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn17703(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),F;R$0,E;AT	a1;A	96a,H;A	f,E;Q	a4;a1:A	96a,H;C(F)(H),L;N	L,a2;A	f,E;Q	a4;a2:C	E,84a;C	L,80a;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a3;A	32(G),F;A	96a,H;A	f,E;Q	a4;a3:C	E,88a;A	E,I;C	80a,K;A	G,E;C	84a,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;C	E,72a;A	F,E;C	88a,I;A E,8a;C I,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;A	E,G;A	96a,H;C	72a,E;a4:C	E,92a;C(F)(H),I;A	G,E;A$9133494,K;A$97,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),H;U	H,a6;a5:A	f,E
C E,r0+40(FP)
Z(c)
a6:A	F,H;C	92a,E;a7:C	76a,I;C	I,80(H)
C E,r0+40(FP)
Z(c)

TEXT ·Fn21400(SB),$128-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
n(E),AR;N	F,ab;AK$0,H,a0;A	f,E;Q	aa;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
A E,8a;O ·gcasmFwdFn18566(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,ac;N	E,a1;A	f,K;Q	a9;a1:C	E,112a
C	l2+16(FP),K
A	E,G;A	I,E;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn18582(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ac;N	E,a2;C	112a,E;A	G,I;A	f,K;Q	a9;a2:
C	l5+28(FP),E
N	E,a3;A	32(G),F;Q	a5;a3:
C	l0+8(FP),F
J$8,F,I;A	E,K;A	G,E
C	l6+32(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18940(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,ac;N	E,a4;C	112a,E;A	F,I;A	f,K;Q	a9;a4:A	32(F),G;A	G,F
A	m+0(FP),G
a5:
C	l0+8(FP),H
D	H,L;C(F)(L),I;N	I,a6;A	f,F;Q	a7;a6:J$4,I,L;D	L,L;C(F)(L),F;a7:C	F,104a;A	G,E
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ac;N	E,a8;C	112a,E;A	G,I;A	f,K;Q	a9;a8:C	E,108a;A	32(G),L
C	l0+8(FP),P
J$4,P,T;D	T,T;C(L)(T),L;J$8,P,F;A	E,I;C	112a,K;C	104a,H;A	G,E;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn21056(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,ac;C	E,100a;A	L,E;C	108a,I;A E,8a;C I,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,ac;C	112a,E
A	m+0(FP),I
C	100a,K;a9:C	K,116a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),K
C	40(K),K;N	K,ac;C	116a,E;aa:
C E,r0+40(FP)
Z(c)
ab:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,ac;A$9123217,I;A$229,K;A$8982773,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ac;A$57,I;A$524550,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,ad;ac:A	f,E
C E,r0+40(FP)
Z(c)
ad:A	f,E
C E,r0+40(FP)
Z(c)

TEXT ·Fn21403(SB),$128-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
n(E),AR;N	F,ab;AK$0,H,a0;A	f,E;Q	aa;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
A E,8a;O ·gcasmFwdFn18566(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,ac;N	E,a1;A	f,K;Q	a9;a1:C	E,112a
C	l2+16(FP),K
A	E,G;A	I,E;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn18490(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ac;N	E,a2;C	112a,E;A	G,I;A	f,K;Q	a9;a2:
C	l5+28(FP),E
N	E,a3;A	32(G),F;Q	a5;a3:
C	l0+8(FP),F
J$8,F,I;A	E,K;A	G,E
C	l6+32(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18940(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,ac;N	E,a4;C	112a,E;A	F,I;A	f,K;Q	a9;a4:A	32(F),G;A	G,F
A	m+0(FP),G
a5:
C	l0+8(FP),H
D	H,L;C(F)(L),I;N	I,a6;A	f,F;Q	a7;a6:J$4,I,L;D	L,L;C(F)(L),F;a7:C	F,104a;A	G,E
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ac;N	E,a8;C	112a,E;A	G,I;A	f,K;Q	a9;a8:C	E,108a;A	32(G),L
C	l0+8(FP),P
J$4,P,T;D	T,T;C(L)(T),L;J$8,P,F;A	E,I;C	112a,K;C	104a,H;A	G,E;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn21056(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,ac;C	E,100a;A	L,E;C	108a,I;A E,8a;C I,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,ac;C	112a,E
A	m+0(FP),I
C	100a,K;a9:C	K,116a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),K
C	40(K),K;N	K,ac;C	116a,E;aa:
C E,r0+40(FP)
Z(c)
ab:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,ac;A$9123217,I;A$233,K;A$8982758,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ac;A$57,I;A$524550,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,ad;ac:A	f,E
C E,r0+40(FP)
Z(c)
ad:A	f,E
C E,r0+40(FP)
Z(c)

TEXT ·Fn21639(SB),$128-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),K;D	I,G;A	G,112a;J$4,I,F;D	F,F;A	F,104a;C(K)(F),I;C(K)(G),K;C	K,76a;A E,8a;C I,16a;O ·gcasmFwdFn18459(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$8,K,I;A E,8a;C I,16a;O ·gcasmFwdFn20067(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),H
C	l0+8(FP),L
J$16,L,P;D	P,P;C(H)(P),I;J$20,L,L;D	L,L;A	L,96a;C(H)(L),K;A$9130650,G;A$374,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),H;N	H,a1;A	32(E),H
C	l0+8(FP),L
J$24,L,P;D	P,P;C(H)(P),I;J$28,L,L;D	L,L;A	L,88a;C(H)(L),K;A$9130650,G;A$375,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),H;N	H,a1;A	32(E),H
C	l0+8(FP),L
J$32,L,P;D	P,P;C(H)(P),I;J$36,L,L;D	L,L;A	L,80a;C(H)(L),K;A$9130650,G;A$376,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),H;N	H,a1;A	32(E),F
C	l0+8(FP),I
J$44,I,H;D	H,H;C	f,(F)(H);A	80a,H;A	f,(F)(H);A	88a,H;A	f,(F)(H);A	96a,H;A	f,(F)(H);J$12,I,H;D	H,H;A	f,(F)(H);A	104a,H;A	f,(F)(H);A	112a,H;C	76a,L;C	L,(F)(H);A$9130650,K;A$387,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a1;a0:
Z(c)
a1:
Z(c)

TEXT ·Fn21754(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;N	I,a0;A	f,F;Q	a6;a0:AP$7,K;u	a7;A	32(E),G;AG$1,K,a1;J$68,I,F;D	F,F;C(G)(F),F;AP$1,K;AF	EQ,H;R$0,F;AF	NE,L;r	L,H,H;AG$0,K,a3;N	F,a2;Q	a3;a1:AK$0,K,a2;AK$2,K,a4;A$1,F;Q	a6;a2:J$72,I,F;D	F,F;C(G)(F),F;R$0,F;AF	NE,H;a3:AP$4,K;AF	EQ,F;r	F,H,F;AG$2,K,a6;U	H,a6;a4:J$8,I,K;D	K,K;C(G)(K),K;N	K,a5;A	f,F;Q	a6;a5:J$16,I,I;D	I,I;C(G)(I),I;R$0,I;AF	NE,I;A	I,F;a6:A	F,E
C E,r0+16(FP)
Z(c)
a7:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn2178(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$16,H,G;C	G,80(E);V$4,H,L;D	L,L;A	L,80a;C	f,(F)(L);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$4,H,H;C	H,(F)(L);A$8391991,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a0;AI$1,E;u	a2;A	32(F),H
C	l0+8(FP),L
J$16,L,L;D	L,L;C(H)(L),L;V$8,L,L;D	L,L;C(H)(L),I;A	80a,L;C(H)(L),K;A	F,E;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn1977(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a1;a0:
Z(c)
a1:U	E,a2;A	32(F),I;D	E,K;C(I)(K),K;J$4,E,G;D	G,G;C(I)(G),G;J$8,E,E;D	E,E;C(I)(E),E
C	l1+12(FP),H
J$8,H,L;D	L,L;C	E,(I)(L);J$4,H,L;D	L,L;C	G,(I)(L);D	H,G;C	K,(I)(G);AP$65280,E;u	a2;D	K,E;C(I)(E),K;J$1,K,K;C	K,(I)(E);a2:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn21780(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;N	I,a0;A	f,F;Q	a6;a0:AP$7,K;u	a7;A	32(E),G;AG$1,K,a1;J$64,I,F;D	F,F;C(G)(F),F;AP$1,K;AF	EQ,H;R$0,F;AF	NE,L;r	L,H,H;AG$0,K,a3;N	F,a2;Q	a3;a1:AK$0,K,a2;AK$2,K,a4;A$1,F;Q	a6;a2:J$68,I,F;D	F,F;C(G)(F),F;R$0,F;AF	NE,H;a3:AP$4,K;AF	EQ,F;r	F,H,F;AG$2,K,a6;U	H,a6;a4:J$8,I,K;D	K,K;C(G)(K),K;N	K,a5;A	f,F;Q	a6;a5:J$16,I,I;D	I,I;C(G)(I),I;R$0,I;AF	NE,I;A	I,F;a6:A	F,E
C E,r0+16(FP)
Z(c)
a7:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn21895(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	I,a6;U	K,a5;A	32(E),F;J$4,I,H;D	H,H;C(F)(H),H;J$4,K,L;D	L,L;C(F)(L),L;R	H,L;k	a8;AP$3,G;u	a4;AG$1,G,a0;J$144,I,L;D	L,L;C(F)(L),L;U	L,a0;J$144,K,P;D	P,P;C(F)(P),P;N	P,a3;a0:AG$0,G,a8;J$148,I,I;D	I,I;C(F)(I),I;U	I,a8;J$148,K,K;D	K,K;C(F)(K),K;U	K,a8;J$48,H,G;D	G,G;C(F)(G),G;U	G,a2;R$1,G;u	a1;A	f,E;A	f,H;Q	ai;a1:A	f,E;A	f,G;Q	af;a2:A	f,E;Q	ae;a3:J$52,H,I;D	I,I;C(F)(I),I;N	I,ac;A	f,E;Q	a9;a4:A$1,E;Q	a7;a5:A	f,E;Q	a7;a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)
a8:A	f,E;Q	a7;a9:N	E,a8;aa:A$1,E;Q	a7;ab:V$1,I,I;J$1,L,L;J$1,P,P;ac:D	L,K;X(F)(K),K;D	P,G;X(F)(G),G;R	K,G;k	ad;R$1,I;k	ab;A	f,E;Q	a9;ad:V	G,K,E;Q	a9;ae:U	E,aa;Q	a8;af:J	I,E,I;D	I,I;X(F)(I),I;J	K,E,K;D	K,K;X(F)(K),K;AJ	K,I,I;AC	I,G,I;ag:A	I,E;Q	ae;ah:A	L,E;ai:J	I,E,L;D	L,P;X(F)(P),P;J	K,E,T;D	T,Y;X(F)(Y),Y;J$1,L,L;D	L,L;X(F)(L),L;J$1,T,T;D	T,T;X(F)(T),T;AJ	Y,P,P;AC	P,H,H;AJ	L,T,L;AC	L,H,H;J$2,E,L;r$-2,G,P;R	L,P;k	ah;AK$0,G,aj;A	H,I;Q	ag;aj:A	L,E;A	H,G;Q	af

TEXT ·Fn22002(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	I,a6;U	K,a5;A	32(E),F;J$144,I,H;D	H,H;C(F)(H),H;J$144,K,L;D	L,L;C(F)(L),L;R	H,L;k	a8;AP$3,G;u	a4;AG$1,G,a0;J$128,I,L;D	L,L;C(F)(L),L;U	L,a0;J$128,K,P;D	P,P;C(F)(P),P;N	P,a3;a0:AG$0,G,a8;J$140,I,G;D	G,G;C(F)(G),G;U	G,a8;J$140,K,G;D	G,G;C(F)(G),G;U	G,a8;J$44,H,G;D	G,G;C(F)(G),G;U	G,a2;R$1,G;u	a1;A	f,E;A	f,H;Q	ai;a1:A	f,E;A	f,G;Q	af;a2:A	f,E;Q	ae;a3:J$44,H,I;D	I,I;C(F)(I),I;N	I,ac;A	f,E;Q	a9;a4:A$1,E;Q	a7;a5:A	f,E;Q	a7;a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)
a8:A	f,E;Q	a7;a9:N	E,a8;aa:A$1,E;Q	a7;ab:V$1,I,I;J$1,L,L;J$1,P,P;ac:D	L,K;X(F)(K),K;D	P,G;X(F)(G),G;R	K,G;k	ad;R$1,I;k	ab;A	f,E;Q	a9;ad:V	G,K,E;Q	a9;ae:U	E,aa;Q	a8;af:J	E,I,I;D	I,I;X(F)(I),I;J	E,K,K;D	K,K;X(F)(K),K;AJ	I,K,I;AC	I,G,I;ag:A	I,E;Q	ae;ah:A	L,E;ai:J	E,I,L;D	L,P;X(F)(P),P;J	E,K,T;D	T,Y;X(F)(Y),Y;J$1,L,L;D	L,L;X(F)(L),L;J$1,T,T;D	T,T;X(F)(T),T;AJ	P,Y,P;AC	P,H,H;AJ	L,T,L;AC	L,H,H;J$2,E,L;r$-2,G,P;R	L,P;k	ah;AK$0,G,aj;A	H,I;Q	ag;aj:A	L,E;A	H,G;Q	af

TEXT ·Fn22182(SB),$112-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
A	32(E),Y;D	I,W;C(Y)(W),W;U	W,a5
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
J$12,I,W;D	W,W;C(Y)(W),Y;U	Y,a0;C	Y,100a;J$16,I,I;A	f,K;A	Y,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),H
C	l5+28(FP),L
C	l6+32(FP),P
C	100a,Y;a0:U	Y,a1;J$80,I,I;A$1,K;A	Y,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),H
C	l5+28(FP),L
C	l6+32(FP),P
a1:A	P,T;A	L,P;A	H,L;A	F,H;A	G,F;A	K,G;A	f,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn22183(SB);C 48a,E
A	m+0(FP),Y
C	40(Y),W;N	W,a6;U	E,a3
C	l4+24(FP),L
C	l2+16(FP),F
AC	F,L,W
C	l6+32(FP),T
AC	W,T,W;U	W,a2;A	Y,E
C	l0+8(FP),I
A$1,K
C	l1+12(FP),G
C	l3+20(FP),H
C	l5+28(FP),P
A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn22183(SB);C 48a,E
A	m+0(FP),Y
C	40(Y),Y;N	Y,a6;Q	a4;a2:A$1,E
C E,r0+40(FP)
Z(c)
a3:A	f,E;a4:
C E,r0+40(FP)
Z(c)
a5:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A$9133386,I;A$131,K;A$8499706,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A$57,I;A$150,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:A	f,E
C E,r0+40(FP)
Z(c)
a7:A	f,E
C E,r0+40(FP)
Z(c)

TEXT ·Fn22238(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
n(E),AR;A	G,K;A$15017,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn22230(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a8;N	E,a0;A	f,E;Q	aa;a0:A	32(L),F
C	l1+12(FP),E
U	E,a3;D	E,H;X(F)(H),H;U	H,a1
C	l0+8(FP),G
J$284,G,H;Q	ac;a1:
C	l0+8(FP),I
A	E,K;A	f,G;A	L,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn22247(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a2;A	f,E;Q	aa;a2:A	32(F),H;A	F,L;A	H,F;a3:
C	l0+8(FP),H
J$16,H,P;D	P,P;X(F)(P),T;A$253,Y;r	Y,T,T;n	T,(F)(P);J$340,H,P;D	P,P;A	P,112a;C(F)(P),T;N	T,a4;A	L,E;A E,8a;O ·gcasmFwdFn17984(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a8;A	32(I),F;A	112a,H;C	E,(F)(H);U	E,a6
C	l0+8(FP),H
A	I,L;A	E,T;a4:J$336,H,H;D	H,H;C(F)(H),K;A	L,E;A	T,I
C	l3+20(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17987(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;U	E,a5;A$1,E;Q	aa;a5:A	32(F),K;A	112a,G;C(K)(G),K;Q	a7;a6:A	I,F;A	f,K;a7:A	F,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),K
C	40(K),G;U	G,a9;a8:A	f,E
C E,r0+32(FP)
Z(c)
a9:A	32(K),I;A	112a,K;C	f,(I)(K);A	f,E;aa:
C E,r0+32(FP)
Z(c)
ab:C	108a,P;J$1,P,H;C	104a,P;J$1,P,E;A	K,L;A	G,F;ac:C	H,108a;C	E,104a;D	H,K;A	K,112a;n(F)(K),I;A	L,E;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),K;C	104a,G;D	G,G;n(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	100a,F;R	F,E;k	ad;A	112a,H;X(G)(H),H;N	H,ab;A	F,E;Q	ae;ad:A	E,I;A	F,E;A	I,F;ae:R	F,E;k	af;A	K,L;A	G,F;Q	a3;af:
C	l1+12(FP),E
A	K,L;Q	a1

TEXT ·Fn22305(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
n(E),AR;A	G,K;A$15079,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn22297(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a8;N	E,a0;A	f,E;Q	aa;a0:A	32(L),F
C	l1+12(FP),E
U	E,a3;D	E,H;X(F)(H),H;U	H,a1
C	l0+8(FP),G
J$280,G,H;Q	ac;a1:
C	l0+8(FP),I
A	E,K;A	f,G;A	L,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn22314(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a2;A	f,E;Q	aa;a2:A	32(F),H;A	F,L;A	H,F;a3:
C	l0+8(FP),H
J$16,H,P;D	P,P;X(F)(P),T;A$253,Y;r	Y,T,T;n	T,(F)(P);J$336,H,P;D	P,P;A	P,112a;C(F)(P),T;N	T,a4;A	L,E;A E,8a;O ·gcasmFwdFn17984(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a8;A	32(I),F;A	112a,H;C	E,(F)(H);U	E,a6
C	l0+8(FP),H
A	I,L;A	E,T;a4:J$332,H,H;D	H,H;C(F)(H),K;A	L,E;A	T,I
C	l3+20(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17987(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;U	E,a5;A$1,E;Q	aa;a5:A	32(F),K;A	112a,G;C(K)(G),K;Q	a7;a6:A	I,F;A	f,K;a7:A	F,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),K
C	40(K),G;U	G,a9;a8:A	f,E
C E,r0+32(FP)
Z(c)
a9:A	32(K),I;A	112a,K;C	f,(I)(K);A	f,E;aa:
C E,r0+32(FP)
Z(c)
ab:C	108a,P;J$1,P,H;C	104a,P;J$1,P,E;A	K,L;A	G,F;ac:C	H,108a;C	E,104a;D	H,K;A	K,112a;n(F)(K),I;A	L,E;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),K;C	104a,G;D	G,G;n(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	100a,F;R	F,E;k	ad;A	112a,H;X(G)(H),H;N	H,ab;A	F,E;Q	ae;ad:A	E,I;A	F,E;A	I,F;ae:R	F,E;k	af;A	K,L;A	G,F;Q	a3;af:
C	l1+12(FP),E
A	K,L;Q	a1

TEXT ·Fn22395(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;A$16,I;A$9129874,K;A$66,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;U	E,aa;A	32(F),H
C	l0+8(FP),I
N	I,a0;A	f,L;Q	a1;a0:J$4,I,L;D	L,L;C(H)(L),L;a1:C	E,84a;D	E,P;C	L,(H)(P)
C	l1+12(FP),I
U	I,a2;C	L,76a;A	F,E;A$9129874,K;A$71,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18840(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;A	32(F),H;C	84a,L;J$4,L,P;D	P,P;C	E,(H)(P);U	E,a3
C	l1+12(FP),I
C	76a,L;a2:A	F,E
C	l2+16(FP),K
A	I,G;A	L,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18468(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a4;A	32(F),H;C	84a,L;a3:A	f,E;Q	a5;a4:C	E,80a;A	E,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn18458(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a8;A	32(K),F;C	84a,H;J$12,H,L;D	L,L;C	E,(F)(L);N	E,a6;A	H,L;A	F,H;C	80a,E;A	K,F;a5:C	E,72a;J$4,L,L;D	L,L;C(H)(L),I;A	F,E;A$9129874,K;A$91,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;C	84a,I;A$9129874,K;A$92,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;C	72a,I;A	f,H;Q	a7;a6:A	K,E;C	80a,I;a7:C	H,68a;A E,8a;C I,16a;O ·gcasmFwdFn18470(SB)
A	m+0(FP),K
C	40(K),K;U	K,a9;a8:A	f,E
C E,r0+24(FP)
Z(c)
a9:C	68a,E;Q	ab;aa:A	f,E;ab:
C E,r0+24(FP)
Z(c)

TEXT ·Fn22442(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;C	80(E),H;V$80,H,L;C	L,80(E);V$68,H,L;D	L,L;C	f,(F)(L);N	I,a0;A	f,I;Q	a6;a0:J$24,I,P;D	P,P;C(F)(P),P;N	P,a1;A	f,I;Q	a6;a1:
A	E,m+0(FP)
C	H,96a;J$16,I,T;D	T,T;X(F)(T),F;AK$4,F,a2;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A$9129927,I;A$1171,K;A$8803106,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,I;A$237,K;A	f,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),H
C	40(H),L;N	L,a4;A	H,E;C	96a,H;A	f,I;Q	a6;a2:
C	I,l0+8(FP)
A	L,112a;A	T,104a;V$64,H,K;C	K,100a;V$68,H,G;A	P,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;N	E,a3;A	F,E;C	96a,H;A	f,I;Q	a6;a3:A	32(F),L;A	104a,P;X(L)(P),T;A$199,Y;r	Y,T,T;n	T,(L)(P)
C	l0+8(FP),I
J$156,I,P;D	P,P;C(L)(P),K;J$160,I,P;D	P,P;C(L)(P),G;A	112a,P;C(L)(P),H;A	F,E;C	100a,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn22443(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;U	P,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	96a,H;A	E,I;A	L,E;a6:C	H,80(E);A	I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn22447(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
n(E),AR;A	G,K;A$15207,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn22435(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a8;N	E,a0;A	f,E;Q	aa;a0:A	32(L),F
C	l1+12(FP),E
U	E,a3;D	E,H;X(F)(H),H;U	H,a1
C	l0+8(FP),G
J$32,G,H;Q	ac;a1:
C	l0+8(FP),I
J$4,I,H;D	H,H;C(F)(H),G;A	E,K;A	L,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn22457(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a2;A	f,E;Q	aa;a2:A	32(F),H;A	F,L;A	H,F;a3:
C	l0+8(FP),H
J$16,H,P;D	P,P;X(F)(P),T;A$253,Y;r	Y,T,T;n	T,(F)(P);J$24,H,P;D	P,P;A	P,112a;C(F)(P),T;N	T,a4;A	L,E;A E,8a;O ·gcasmFwdFn17984(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a8;A	32(I),F;A	112a,H;C	E,(F)(H);U	E,a6
C	l0+8(FP),H
A	I,L;A	E,T;a4:J$20,H,H;D	H,H;C(F)(H),K;A	L,E;A	T,I
C	l3+20(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17987(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;U	E,a5;A$1,E;Q	aa;a5:A	32(F),K;A	112a,G;C(K)(G),K;Q	a7;a6:A	I,F;A	f,K;a7:A	F,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),K
C	40(K),G;U	G,a9;a8:A	f,E
C E,r0+32(FP)
Z(c)
a9:A	32(K),I;A	112a,K;C	f,(I)(K);A	f,E;aa:
C E,r0+32(FP)
Z(c)
ab:C	108a,P;J$1,P,H;C	104a,P;J$1,P,E;A	K,L;A	G,F;ac:C	H,108a;C	E,104a;D	H,K;A	K,112a;n(F)(K),I;A	L,E;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),K;C	104a,G;D	G,G;n(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	100a,F;R	F,E;k	ad;A	112a,H;X(G)(H),H;N	H,ab;A	F,E;Q	ae;ad:A	E,I;A	F,E;A	I,F;ae:R	F,E;k	af;A	K,L;A	G,F;Q	a3;af:
C	l1+12(FP),E
A	K,L;A	G,F;Q	a1

TEXT ·Fn22761(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C	80(E),T;C	96(E),Y;V	Y,T,Y;A	32(E),W;R$65536,Y;AQ	a0;O Hp4(SB);Q	a7;a0:V$16,T,Y;C	Y,80(E);U	G,a1
A	E,m+0(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
C	T,40a;C	Y,60a;AC$1,Y,d;C	d,48a;Q	a3;a1:C	T,80(E)
Z(c)
a2:V$1,L,G;J$1,H,I;J$1,Y,j;A	K,H;A	d,L
C	l6+32(FP),P
C	40a,T;C	60a,Y;A	W,d;A	F,W;A	j,K
C	l3+20(FP),F
a3:J$8,H,j;D	j,j;A(W)(j),j;V$8,T,l;D	l,l;A	j,(W)(l);D	H,j;A(W)(j),l;D	Y,t;A	l,(W)(t);q	56(E),(W,l);C	P,t;s	l,t;AB	a6;J	t<<4,W,W;q(W),(W,y);A	Ty2(SB),l;s	l,W;k	a5;A	j,64a;C	G,44a;C	K,52a;C	I,56a;A(y),L;A	H,I;A	I,K;A	F,G;O(L)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;C	56a,H;D	H,L;X(F)(L),L;A	64a,P;X(F)(P),T;AJ	T,L,T;C	52a,Y;D	Y,W;n	T,(F)(W);C	48a,W;J$7,W,d;D	d,d;A(F)(d),d
C	l4+24(FP),K
J$7,K,j;D	j,j;A	d,(F)(j);D	W,d;A(F)(d),d;A	d,(F)(P);J$15,K,P;D	P,P
C	l5+28(FP),d
R$0,d;w	NE,T,L,L;n	L,(F)(P);C	44a,L;R$1,L;k	a2;C	40a,T;Q	a1;a4:
Z(c)
a5:A	W,E;A	l,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn22844(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),Y;V$16,Y,W;A	32(E),d;C	W,80(E);U	F,a0
A	E,m+0(FP)
C	I,l0+8(FP)
C	Y,100a;J$108,I,W;D	W,W;A	W,128a;C(d)(W),j;A$1073741824,l;R	l,F;A$1073741824,l;w	HS,l,F,l;Q	a2;a0:C	Y,80(E);A$1,E
C E,r0+24(FP)
Z(c)
a1:C	112a,v;J	v,l,K;C	108a,v;J	v,l,G
C	l0+8(FP),I
A	Y,d;A	j,F;A	W,j;A	t,l;C	100a,Y;a2:C	G,108a;C	K,112a;C	F,104a;C	l,116a;V$4,Y,W;D	W,W;A	W,120a;C	j,(d)(W);J$116,I,W;D	W,W;C(d)(W),W;J$80,I,j;D	j,j;X(d)(j),j;J$48,I,l;D	l,l;C(d)(l),T;J$32,I,H;V$4,Y,L;AM$1,j,$1,P;A	G,I;A	F,G;A	W,F;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn22759(SB)
A	m+0(FP),E
C	40(E),Y;N	Y,a3;A	32(E),Y;A	120a,W;C(Y)(W),W;A	128a,d;C	W,(Y)(d);C	104a,j;C	116a,l;V	l,j,j;R	j,l;w	HI,j,l,t;N	j,a1;C	100a,Y;Q	a0;a3:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn22962(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;AQ	a0;O Hp4(SB);Q	ab;a0:V$32,G,G;C	G,80(E);U	I,a1
A	E,m+0(FP)
C	I,l0+8(FP)
J$8,I,G;D	G,G;C(H)(G),G;U	G,a2;A$12,K;Q	aa;a1:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a2:A	·_consts+1392(SB),G;C(H)(G),G;U	G,a3;A	·_consts+1408(SB),G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a8;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a7;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a4;A	32(K),H;A	·_consts+1416(SB),G;C(H)(G),F;V	E,F,F;C	F,(H)(G);A	·_consts+1424(SB),G;C(H)(G),F;V$1,F,F;C	F,(H)(G);A	K,E
C	l0+8(FP),I
a3:A	·_consts+1400(SB),G;C(H)(G),G;q	56(E),(F,H);s	H,G;AB	a6;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),F;s	F,G;k	a5;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a4;A	K,E;Q	a1;a4:
Z(c)
a5:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:J$4,F,K
C	l0+8(FP),I
A	G,H;aa:C	K,52a;J	I,K,K;D	K,K;C(H)(K),I;A E,8a;C I,16a;O ·Fn22962(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;C	52a,F;R$508,F;k	a9
C	l0+8(FP),I
A	G,H;Q	a2;ab:Q	ab

TEXT ·Fn23007(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;A E,8a;C I,16a;O ·gcasmFwdFn23274(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),G;N	E,a0
C	l1+12(FP),F
D	F,F;C	f,(G)(F);Q	a4;a0:R$16,E;k	a1
C	l1+12(FP),I
D	I,I;A$1,K;C	K,(G)(I);Q	a2;a1:
C E,r0+16(FP)
Z(c)
a2:A	f,E;Q	a1;a3:A	32(G),F;A	G,K;A	F,G;a4:
C	l0+8(FP),I
J$116,I,F;D	F,F;C(G)(F),F;J$8,F,H;D	H,H;X(G)(H),H;N	H,a2;J$56,F,H;D	H,H;C(G)(H),H;J$26,F,L;D	L,L;AA(G)(L),L;J$64,F,F;D	F,F;C(G)(F),F;J$70,I,P;D	P,P;AA(G)(P),P;J	P<<1,F,F;D	F,P;X(G)(P),P;J$1,F,F;D	F,F;X(G)(F),F;AC	P<<8,F,F;r	L,F,F;J	H,F,F;D	F,F;C(G)(F),G;AV$16,G,F;AJ	G,F,F;A$4278255360,H;r	H,F,F;AV$8,G,G;AJ	F>>8,G,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn23290(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a3;Q	a1;a5:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn23102(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
n(E),AR;U	G,a1;U	H,a0;R	K,F;w	GT,K,F,I;R$0,I;AW	a3;A	32(E),L;J$1,I,I;Q	a5;a0:A$1,E
C E,r0+32(FP)
Z(c)
a1:R$0,H;AU	NE,I;a2:V	F,K,K;R$0,I;w	NE,I,K,E
C E,r0+32(FP)
Z(c)
a3:V	F,K,E
C E,r0+32(FP)
Z(c)
a4:J$1,G,G;J$1,H,H;a5:D	G,P;X(L)(P),P;U	P,a6;A	·_consts+1432(SB),T;J	T,P,P;D	P,P;X(L)(P),P;D	H,Y;X(L)(Y),Y;J	Y,T,T;D	T,T;X(L)(T),T;R	P,T;k	a7;V$1,I,I;R$1,I;AL	a4;Q	a3;a6:D	H,I;X(L)(I),I;A	·_consts+1432(SB),G;J	I,G,I;D	I,I;X(L)(I),T;A	f,P;a7:V	T,P,I;Q	a2

TEXT ·Fn23117(SB),$16-20
M
A m+0(FP),E
A l0+8(FP),I
n(E),AR;s$8,I;AY	a1;s$256,I;AY	a0;A$40,K;Q	ab;a0:A$40,K;Q	a7;a1:s$2,I;AY	a2;A$40,K;Q	a5;a2:A	f,E;a3:AD	E,E
C E,r0+16(FP)
Z(c)
a4:A	G,I;a5:J	I,I,G;V$10,K,K;s$4,I;AY	a4;a6:A	32(E),I;r$7,G,G;A	·_consts+1440(SB),F;J	G<<1,F,G;D	G,G;AA(I)(G),I;J	I,K,I;V$10,I,E;Q	a3;a7:s$16,I;AB	a9;A	I,G;Q	a6;a8:A	G,I;a9:Am$1,I,G;J$10,K,K;s$31,I;AL	a8;Q	a6;aa:A	G,I;ab:Am$4,I,G;J$40,K,K;s$4095,I;AL	aa;A	G,I;Q	a7

TEXT ·Fn23162(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),H;V$16,H,L;C	L,80(E);J$4,I,P;D	P,P;C(F)(P),P;R$36,K;u	a2;R$12,K;u	a0;A$12,I;Q	a6;a0:
A	E,m+0(FP)
C	G,l2+16(FP)
C	H,68a;J$24,P,G;D	G,G;C(F)(G),G;D	P,P;A(F)(P),P;V$8,H,H;D	H,H;A	P,(F)(H);D	L,H;C	G,(F)(H);A$9531655,I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn22877(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),I
C	l2+16(FP),K
D	K,K;C	E,(I)(K);A	G,E;C	68a,H;Q	a5;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:D	G,I;A(F)(I),K;D	P,G;A(F)(G),G;s	K,G;AW	a4;AK$63,K,a3;A	G,K;Q	a4;a3:J$16,P,K;D	K,K;A(F)(K),G;A	G,K;a4:J$16,P,G;D	G,G;A	K,(F)(G);A	K,(F)(I);a5:A	f,I;a6:C	H,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn23528(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;Al	a0;V$32,G,G;C	G,80(E);U	K,a2;D	K,G;C(H)(G),F;R$0,F;AW	a2
A	E,m+0(FP)
C	I,l0+8(FP)
A	G,80a;J$52,K,F;A	f,K;Q	a4;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:J$48,F,F;A	L,K;a4:V$28,F,L;D	L,L;C(H)(L),P;AG$31,P,a9;J$44,I,P;D	P,P;C(H)(P),T;J$1,T,Y;C	Y,(H)(P);C	T,(H)(L);V$31,F,L;D	L,L;X(H)(L),L;AG$2,L,a9;D	F,L;C(H)(L),L;D	L,L;C(H)(L),L;J$24,L,L;D	L,L;C	80(E),T;C	96(E),Y;V	Y,T,Y;C(H)(L),L;R$65536,Y;Al	aa;V$32,T,T;C	T,80(E);U	L,a8;D	L,T;C(H)(T),Y;R$0,Y;AW	a8;C	F,60a;A	P,72a;A	T,64a;C	K,52a;J$52,L,L;A	f,Y;Q	a6;a5:J$48,L,L;a6:V$28,L,W;D	W,W;C(H)(W),d;AG$31,d,a7;C(H)(P),d;J$1,d,j;C	j,(H)(P);C	d,(H)(W);V$31,L,W;D	W,W;X(H)(W),W;AG$2,W,a7;C	L,56a;C	Y,48a;D	L,G;C(H)(G),G;D	G,G;C(H)(G),G;J$24,G,G;D	G,G;C(H)(G),K;A E,8a;S(I,K),16a;O ·Fn23528(SB)
A	m+0(FP),E
A	32(E),H
C	l0+8(FP),I
C	52a,K;A	80a,G;C	60a,F;C	56a,L;A	72a,P;A	64a,T;C	48a,Y;a7:J$1,Y,Y;C(H)(T),W;R	Y,W;AT	a5;a8:C	80(E),L;J$32,L,L;C	L,80(E);a9:J$1,K,L;C(H)(G),P;R	L,P;AT	a3;Q	a2;aa:O Hp4(SB);ab:AS$0;Q	ab

TEXT ·Fn23680(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),K;C	96(E),G;V	G,K,G;A	32(E),F;R$65536,G;Al	a0;V$32,K,K;C	K,80(E);U	I,a2;D	I,K;C(F)(K),K;R$0,K;AW	a2
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,56a;A	f,G;Q	a3;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:J	G<<4,I,H;J$8,H,H;Q	a5;a4:J$12,H,H;a5:D	H,H;C(F)(H),H;J$4,H,L;D	L,L;C(F)(L),P;AC$-2147483648,P,P;C	P,(F)(L);D	H,L;X(F)(L),L;R$173,L;u	a4;R$139,L;k	a6;J$20,H,H;D	H,H;C(F)(H),H;J$20,H,H;D	H,H;C	80(E),L;C	96(E),P;V	P,L,P;C(F)(H),H;R$65536,P;Al	a7;V$32,L,L;C	L,80(E);U	H,ad;D	H,L;C(F)(L),L;R$0,L;AW	ad;C	G,68a;C	H,64a;C	L,52a;A	f,P;Q	a9;a6:J$1,G,G;R	G,K;k	a3;Q	a2;a7:O Hp4(SB);a8:AS$0;Q	a8;a9:J	P<<4,H,T;J$8,T,T;Q	ab;aa:J$12,T,T;ab:D	T,T;C(F)(T),T;J$4,T,Y;D	Y,Y;C(F)(Y),W;AC$-2147483648,W,W;C	W,(F)(Y);D	T,Y;X(F)(Y),Y;R$173,Y;u	aa;R$139,Y;k	ac;C	P,60a;J$20,T,K;D	K,K;C(F)(K),K;J$20,K,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·Fn23680(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),I
C	56a,K;C	68a,G;C	64a,H;C	52a,L;C	60a,P;ac:J$1,P,P;R	P,L;k	a9;ad:C	80(E),H;J$32,H,H;C	H,80(E);Q	a6

TEXT ·Fn23704(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),H;J$24,I,L;D	L,L;C(H)(L),L;D	L,P;C(H)(P),T;R$0,T;AW	a0
C	I,l0+8(FP)
C	K,l1+12(FP)
A	P,80a;J$8,L,L;A	f,G;Q	a4;a0:J$5,K,G;D	G,G;X(H)(G),G;AK$4,G,a1;A E,8a;S(I,K),16a;O ·gcasmFwdFn23461(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a2
C E,r0+16(FP)
Z(c)
a1:J$20,I,I;D	I,I;AD	f,(H)(I);A$2,E
C E,r0+16(FP)
Z(c)
a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:C	76a,Y;J$16,Y,Y;A	H,E
C	l1+12(FP),K
A	L,H;A	Y,L;A	P,G;a4:C	L,76a;C	G,72a;D	L,L;C(H)(L),G;C	G,68a;A	f,I;A$-1,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn23652(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a2;A	32(H),L;R$1,E;AL	a7
C	l0+8(FP),G
D	G,G;C(L)(G),I;C	I,64a;A	H,E;C	68a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn23081(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),H;U	E,a5;A	E,L;Q	a6;a5:C	64a,L;D	L,L;C(H)(L),L;J$8,L,L;D	L,L;C(H)(L),L;U	L,a9;a6:J$12,L,L;D	L,L;C(H)(L),L;A$15583,P;R	P,L;u	a8;A	H,L;A	G,H;a7:C	72a,P;J$1,P,P;A	80a,T;C(L)(T),Y;R	P,Y;AT	a3;A	H,E
C	l0+8(FP),I
C	l1+12(FP),K
A	L,H;Q	a0;a8:A$1,E
C E,r0+16(FP)
Z(c)
a9:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn23847(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),K;D	G,G;A	G,80a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn23035(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;V$3,E,G;AI$2,G;AY	a8;A	32(K),G;A	80a,F;C(G)(F),I;J$16,I,F;D	F,F;AA(G)(F),F;AG$3,F,a0;D	I,F;AH(G)(F),F1;Q	a3;a0:A$36,H;AP	F,H;u	a1;D	I,F;A(G)(F),F;SCVTFD	F,F1;Q	a3;a1:A$18,H;AP	F,H;k	a2;AH	f,F1;Q	a3;a2:A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn22865(SB);AH 24a,F0
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G;A	E,K;AH	F0,F1;a3:
C	l0+8(FP),F
J$4,F,H;D	H,H;C(G)(H),H;J$8,H,H;D	H,H;C(G)(H),G;q	56(K),(H,L);s	L,G;AB	aa;J	G<<4,H,G;q(G),(E,y);A	Ty12(SB),I;s	I,E;k	a9;A(y),I;A	K,E;AH	F1,F0;O(I)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),K
D	K,K;C(I)(K),K;J$17,K,G;D	G,G;X(I)(G),G;A$144,F;AP	G,F;k	a4;J$16,K,E;D	E,E;A$1,G;AD	G,(I)(E);Q	a7;a4:AH	F0,72a;C	K,68a;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn22918(SB)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:
Z(c)
a6:A	32(K),I;C	68a,K;AH	72a,F0;a7:As	F0,F0;k	a8;J$16,K,E;D	E,E;A$8,G;AD	G,(I)(E);D	K,E;AH	F0,(I)(E);a8:
Z(c)
a9:A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);AS$0

TEXT ·Fn23852(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),K;D	G,G;A	G,64a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn23035(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a7;V$3,E,G;AI$2,G;AY	a9;A	32(K),G;A	64a,F;C(G)(F),I;J$16,I,F;D	F,F;AA(G)(F),F;AG$3,F,a0;D	I,F;AH(G)(F),F0;Q	a3;a0:A$36,H;AP	F,H;u	a1;D	I,F;A(G)(F),F;SCVTFD	F,F0;Q	a3;a1:A$18,H;AP	F,H;k	a2;AH	f,F0;Q	a3;a2:A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn22865(SB);AH 24a,F0
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),G;A	E,K;a3:As$(0.0),F0;BPL	a4;A$-1,F;Q	a5;a4:AF	GT,F;D	F,F;a5:
C	l0+8(FP),H
D	H,H;C(G)(H),I;J$17,I,H;D	H,H;X(G)(H),H;A$144,L;AP	H,L;k	a6;J$16,I,E;D	E,E;A$4,K;AD	K,(G)(E);D	I,E;A	F,(G)(E);Q	a9;a6:A	K,E;A	F,K;A E,8a;C I,16a;A K,24a;O ·gcasmFwdFn22916(SB)
A	m+0(FP),G
C	40(G),G;U	G,a8;a7:
Z(c)
a8:
Z(c)
a9:
Z(c)

TEXT ·Fn23925(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	G,H;C(F)(H),K;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn23915(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;U	E,a6;C	E,100a;A	32(F),H
C	l2+16(FP),L
J$4,L,L;D	L,L;C(H)(L),K;A	F,E
C	l0+8(FP),I
A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn23915(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;U	E,a4;C	E,96a;C	100a,I;A	f,K;A	E,G;A	f,H;A	F,E;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn23926(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a5;U	E,a2;R$3,E;u	a1;A	32(L),P;R$4,E;k	a0
C	l0+8(FP),T
J$20,T,Y;D	Y,Y;A$1,F;C	F,(P)(Y);D	T,T;C(P)(T),I;A	L,E;A$8693949,K;A$-1,G;A$-1,H;A E,8a;S(I,K),16a;A G,24a;S(F,H),32a;O ·gcasmFwdFn22917(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a5;Q	a3;a0:
C	l0+8(FP),T
J$20,T,Y;D	Y,Y;A$1,F;C	F,(P)(Y);D	T,T;C(P)(T),I;A	L,E;A$9243949,K;A$-1,G;A$-1,H;A E,8a;S(I,K),16a;A G,24a;S(F,H),32a;O ·gcasmFwdFn22917(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a5;Q	a3;a1:A	L,E
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn22993(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;Q	a3;a2:A	L,E
C	l0+8(FP),I
C	100a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn23916(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;a3:C	96a,I;A E,8a;C I,16a;O ·gcasmFwdFn23411(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	E,F;a4:A	F,E;C	100a,I;A E,8a;C I,16a;O ·gcasmFwdFn23411(SB)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn23954(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;N	G,a0;D	I,G;C(F)(G),G;J$16,G,H;D	H,H;C(F)(H),H;J$4,G,L;D	L,L;C(F)(L),L;R	H,L;AY	a0;J$28,K,E;D	E,E;J$20,G,H;C	H,(F)(E);J$44,G,E;D	E,E;C(F)(E),G;J$28,G,H;D	H,H;C	K,(F)(H);J$24,K,H;D	H,H;C	G,(F)(H);J$44,I,I;D	I,I;C(F)(I),G;J$1,G,G;C	G,(F)(I);C	K,(F)(E)
Z(c)
a0:
A	E,m+0(FP)
J$20,K,G;D	G,G;C(F)(G),G;J$56,G,H;D	H,H;J$8,K,L;D	L,L;J$52,G,P;D	P,P;C(F)(H),H;C(F)(L),L;C(F)(P),P;N	P,a1
C	K,l1+12(FP)
A	F,64a;C	G,60a;C	H,56a;C	L,52a;C	P,48a;O ·gcasmH259(SB)
A	m+0(FP),E
C	l1+12(FP),K
C	60a,G;A	64a,F;C	56a,H;C	52a,L;C	48a,P;a1:U	P,a5;UDIVW	P,L,T;MSUBW	P,L,T,L;J	L<<2,H,H;Q	a3;a2:A	P,H;a3:D	H,H;C(F)(H),L;J$16,L,P;R	L,K;k	a2;D	P,L;C(F)(L),L;C	L,(F)(H);J$48,G,G;D	G,G;C(F)(G),H;V$1,H,H;C	H,(F)(G);A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn23955(SB)
A	m+0(FP),K
C	40(K),K;U	K,a4
Z(c)
a4:
Z(c)
a5:O	Tdiv(SB);AS$0

TEXT ·Fn23986(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;J$12,I,G;D	G,G;C(K)(G),K;C	K,76a;A E,8a;C I,16a;O ·gcasmFwdFn23987(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),I;U	E,a0;A	f,K;Q	a6;a0:C	76a,G;J$16,G,G;D	G,G;C(I)(G),I;C	I,72a;A	K,E;A E,8a;O ·gcasmFwdFn22857(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a2;U	E,a1;A	32(I),I;A	f,K;A$7,E;Q	a6;a1:C	72a,K;Af$2,K,K;C	K,92a;J$120,K,K;C	K,80a;D	K,K;A	I,E;A	K,I;STP(E,I),8a;O ·gcasmFwdFn22859(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	32(K),F;N	E,a4;A	f,K;A$7,E;A	F,I;Q	a6;a4:
C	l0+8(FP),H
J$24,H,H;D	H,H;C(F)(H),H;C	92a,L;AI$120,L;u	a5;C	E,88a;A	F,96a;C	H,84a;A	E,I;C	80a,G;A	K,E;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);C	88a,E;A	96a,F;C	84a,H;a5:J$8,E,K;D	K,K;J$120,E,G;C	G,(F)(K);J$52,H,K;D	K,K;C(F)(K),G;C	E,(F)(K);J$4,E,K;D	K,K;C	G,(F)(K);J$32,H,K;D	K,K;A(F)(K),G;J$1,G,G;A	G,(F)(K);J$16,E,K;D	K,K;A	G,(F)(K);A	E,K;A	f,E;A	F,I;a6:
C	l1+12(FP),G
D	G,G;C	K,(I)(G)
C E,r0+16(FP)
Z(c)

TEXT ·Fn24039(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),K;J$24,I,I;D	I,I;C(K)(I),I;J$40,I,I;D	I,I;C(K)(I),I;U	I,a0;Q	a2;a0:A	f,E;a1:
C E,r0+32(FP)
Z(c)
a2:J$4,I,L;D	L,L;C(K)(L),L;N	G,a3;N	L,a7;Q	a8;a3:U	L,a7;A	G,E;Q	a5;a4:J$1,L,L;J$1,G,G;a5:D	G,P;X(K)(P),P;D	L,T;X(K)(T),T;R	P,T;k	a6;N	P,a4;Q	a8;a6:A	·_consts+1432(SB),Y;J	P,Y,P;D	P,P;X(K)(P),P;J	T,Y,T;D	T,T;X(K)(T),T;R	P,T;u	a4;A	E,G;a7:J$20,I,I;D	I,I;C(K)(I),I;N	I,a2;Q	a9;a8:D	F,G;A$15698,F;C	F,(K)(G);D	H,G;C	I,(K)(G);A$1,E;Q	a1;a9:A	f,E;Q	a1

TEXT ·Fn24101(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,76a;V$16,F,H;C	H,80(E);J$56,K,H;D	H,H;C(G)(H),L;R$0,L;AW	am;J$12,K,P;D	P,P;C(G)(P),T;D	T,T;V$1,L,L;J$64,K,Y;D	Y,Y;J$24,K,W;D	W,W;J$44,I,d;D	d,d;C(G)(T),T;C	L,(G)(H);C(G)(Y),H;J	L<<2,H,H;D	H,H;C(G)(H),H;A	H,(G)(W);C	80(E),H;V$16,H,L;C	L,80(E);C(G)(d),L;N	L,ab;D	I,L;C(G)(L),L;J$68,L,L;D	L,L;C(G)(L),L;C(G)(W),Y;R$1,L;k	a4;J$100,K,L;D	L,L;n	f,(G)(L);J$96,K,d;D	d,d;A$1,j;C	j,(G)(d);J$52,K,l;D	l,l;C(G)(l),l;C(G)(P),P;J$8,P,t;D	t,t;C(G)(t),t;R	l,t;w	GT,l,t,l;R	Y,l;AT	a0;A	Y,L;Q	aa;a0:D	P,P;C(G)(P),P;J	Y,P,P;D	P,t;X(G)(t),t;U	t,a1;A	Y,L;Q	aa;a1:A$1,t;n	t,(G)(L);J$1,Y,L;R	L,l;AW	a2;J$1,P,P;D	P,P;X(G)(P),P;U	P,a3;a2:C	f,(G)(d);Q	aa;a3:C	j,(G)(d);J$2,Y,Y;A	Y,L;Q	aa;a4:C(G)(P),L;D	L,L;C(G)(L),L;J	Y,L,L;D	L,P;n(G)(P),P;AK$31,P,a5;r$255,P,L;J$1,Y,P;Q	a9;a5:J$1,L,d;D	d,d;n(G)(d),d;AK$31,d,a6;r$255,d,L;Ar$7,P,$8,P;r$16256,P,P;AC	P,L,L;A$2,P;Q	a8;a6:J$2,L,j;D	j,j;n(G)(j),j;AK$31,j,a7;Ar$7,d,$8,d;r$16256,d,d;Ar$14,P,$8,P;r$2080768,P,P;AC	d,P,P;AC	j,P,L;A$3,P;Q	a8;a7:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	T,72a;A	W,80a;C	H,68a;C	Y,64a;V$8,H,K;A	L,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn24086(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	68a,H;V$8,H,L;D	L,L;C(F)(L),L;r$2147483647,L,L
C	l0+8(FP),I
C	l1+12(FP),K
C	72a,T;C	64a,Y;A	80a,W;A	E,P;A	G,E;A	F,G;C	76a,F;a8:J	P,Y,P;a9:J$96,K,Y;D	Y,Y;AM$1,L,$31,d;C	d,(G)(Y);r$1,L,L;J$100,K,Y;D	Y,Y;n	L,(G)(Y);A	P,L;aa:C	L,L;A	L,(G)(W);ab:C	H,80(E);D	I,I;C(G)(I),I;J$68,I,I;D	I,I;C(G)(I),I;C(G)(W),H;R$1,I;u	ac;J$96,K,I;D	I,I;C(G)(I),I;J	H,I,H;ac:J	T,H,I;D	I,H;n(G)(H),H;V$8,F,L;AK$31,H,ad;D	L,I;r$255,H,H;A	H,(G)(I);Q	al;ad:J$1,I,P;D	P,P;n(G)(P),P;r$255,P,T;AK$31,P,ae;D	L,I;Ar$7,H,$8,H;r$16256,H,H;AC	H,T,H;D	H,H;A	H,(G)(I);Q	al;ae:r$255,H,H;J$2,I,Y;D	Y,Y;n(G)(Y),Y;r$127,Y,W;AC	H<<14,W,H;A$2080895,W;r	W,H,H;AK$31,Y,af;D	L,I;Ar$7,P,$8,L;r$16256,L,L;AC	H,L,H;D	H,H;A	H,(G)(I);Q	al;af:J$3,I,P;D	P,P;n(G)(P),P;r$127,P,Y;AC	T<<14,Y,T;r	W,T,T;AK$31,P,ag;D	L,I;AC	H<<7,T,H;D	H,H;A	H,(G)(I);Q	al;ag:J$4,I,P;D	P,P;X(G)(P),P;A	P,Y;AC	H<<14,Y,Y;n	P,P;AK$31,P,ah;D	L,I;AC	T<<7,Y,L;D	L,L;AM$18,H,$14,H;AC	H<<32,L,H;A	H,(G)(I);Q	al;ah:J$5,I,d;D	d,d;n(G)(d),d;AC	H<<7,T,H;r$255,d,j;AC	T<<14,j,T;AK$31,d,ai;D	L,I;Af$7,Y,L;A$266354560,P;r	P,L,L;AC	L,T,L;D	L,L;AM$18,H,$14,H;AC	H<<32,L,H;A	H,(G)(I);Q	al;ai:J$6,I,d;D	d,d;n(G)(d),d;r$255,d,j;AC	Y<<14,j,Y;AK$31,d,aj;D	L,I;A$-266354561,L;r	L,Y,L;Af$7,T,P;A$266354560,T;r	T,P,P;AC	L,P,L;D	L,L;AM$11,H,$21,H;AC	H<<32,L,H;A	H,(G)(I);Q	al;aj:J$7,I,d;D	d,d;n(G)(d),d;r	W,Y,Y;r$255,d,W;AC	T<<14,W,T;AK$31,d,ak;D	L,I;A$-266354561,L;r	L,T,L;AC	Y<<7,L,L;D	L,L;AM$4,H,$28,H;AC	H<<32,L,H;A	H,(G)(I);Q	al;ak:J$8,I,I;D	I,I;X(G)(I),I;D	L,L;Af$8,T,T;A$532709120,W;r	T,W,T;AC	Y<<15,I,I;AC	T,I,I;AM$3,P,$4,P;AC	H<<4,P,H;D	I,I;D	H,H;AC	H<<32,I,I;A	I,(G)(L);al:V$8,F,I;D	I,I;A(G)(I),I;J$88,K,K;D	K,K;A(G)(K),H;V	I,H,I;A	I,(G)(K);Q	an;am:A E,8a;S(I,K),16a;O ·gcasmFwdFn24089(SB)
A	m+0(FP),G
C	40(G),F;N	F,ao;A	G,E;C	76a,F;an:C	F,80(E)
Z(c)
ao:
Z(c)

TEXT ·Fn24233(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),G;J$6,I,F;D	F,F;X(G)(F),H;U	H,a3;n	f,(G)(F);J$36,I,F;D	F,F;C(G)(F),K;U	K,a3;C	K,68a;D	K,F;J$136,K,H;D	H,H;A(G)(H),H;C(G)(F),G;C	G,64a;s$0,H;AW	a0;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn22910(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;C	68a,K;a0:A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn22911(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	32(K),G;C	68a,F;J$36,F,H;D	H,H;C	f,(G)(H);J$151,F,H;D	H,H;A$1,L;n	L,(G)(H);J$40,F,H;D	H,H;A	f,(G)(H);J$148,F,H;D	H,H;A$-254,L;AD	L,(G)(H);J$28,F,H;D	H,H;A$-4294967295,L;A	L,(G)(H);J$64,F,H;D	H,H;A	f,(G)(H);J$48,F,F;D	F,F;C	f,(G)(F);N	E,a1;C	64a,I;J$87,I,F;D	F,F;X(G)(F),G;N	G,a2;A	K,E
C	l0+8(FP),I
Q	a3;a1:C	64a,I;a2:A	E,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn22912(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a4
C	l0+8(FP),I
a3:A E,8a;C I,16a;O ·gcasmFwdFn24234(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn24231(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,a4
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn24347(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),E;J$4,I,H;D	H,H;AD	f,(E)(H);N	G,a0;U	K,a2;J$20,K,K;D	K,K;C(E)(K),G;a0:A$16410,K;V	K,F,K;AI$26,K;AY	a2;U	G,a2;J$84,G,K;D	K,K;AA(E)(K),L;A	L,P;U	P,a1;Ar$1,L,$16,L;Q	a5;a1:A	f,L;Q	a3;a2:
Z(c)
a3:J	L<<1,G,L;J$86,L,L;D	L,L;AD	F,(E)(L);D	I,I;C	G,(E)(I);J$1,P,I;AD	I,(E)(K);AD	I,(E)(H);Q	a2;a4:V$2,L,L;a5:J	L,G,T;J$84,T,T;D	T,T;AA(E)(T),T;R	T,F;u	a2;R$2,L;k	a4;R$14,P;AL	a2;A	P,L;Q	a3

TEXT ·Fn24438(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),K;A	f,G;Q	a2;a0:
Z(c)
a1:J$1,G,G;a2:J	G<<4,I,F;D	F,F;C(K)(F),F;U	F,a5;C	G,60a;Q	a4;a3:A	I,F;a4:J$4,F,G;D	G,G;J$12,F,H;D	H,H;C(K)(H),H;C	H,64a;C(K)(G),K;C	K,68a;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn24677(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	68a,F;J$44,F,H;D	H,H;A	·_consts+1448(SB),L;C(G)(L),L;q	56(E),(P,T);C(G)(H),I;s	T,L;AB	ag;J	L<<4,P,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	af;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	68a,F;J$40,F,H;D	H,H;A	·_consts+1448(SB),L;C(G)(L),L;q	56(E),(P,T);C(G)(H),I;s	T,L;AB	ae;J	L<<4,P,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ad;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	68a,F;J$32,F,H;D	H,H;A	·_consts+1448(SB),L;C(G)(L),L;q	56(E),(P,T);C(G)(H),I;s	T,L;AB	ac;J	L<<4,P,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ab;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	68a,F;J$36,F,H;D	H,H;A	·_consts+1448(SB),L;C(G)(L),L;q	56(E),(P,T);C(G)(H),I;s	T,L;AB	aa;J	L<<4,P,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a9;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;A	·_consts+1448(SB),F;C(G)(F),G;q	56(E),(F,H);s	H,G;AB	a8;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),I;s	I,G;k	a7;A(y),K;C	68a,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K;C	64a,I;N	I,a3
C	l0+8(FP),I
C	60a,G;a5:R$62,G;k	a1;J$1016,I,E;D	E,E;C	f,(K)(E);Q	a0;a6:
Z(c)
a7:A	G,E;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);AS$0

TEXT ·Fn24460(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	a9;a0:
A	E,m+0(FP)
A	32(E),H;V$32,F,F;C	F,80(E);J$17,I,F;D	F,F;X(H)(F),F;AG$0,F,a2;J$4,I,F;D	F,F;C(H)(F),I;N	I,a1;A	f,I;Q	a5;a1:D	I,F;C(H)(F),F;J$24,F,F;D	F,F;C(H)(F),F;q	56(E),(H,L);s	L,F;AB	a8;J	F<<4,H,F;q(F),(F,y);A	Ty5(SB),H;s	H,F;k	a7;A(y),F;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a6;A	E,I;A	F,E;Q	a5;a2:
C	K,l1+12(FP)
C	G,l2+16(FP)
J$8,I,G;D	G,G;C(H)(G),G;D	G,G;C(H)(G),G;C	G,100a;A E,8a;S(I,K),16a;O ·gcasmFwdFn24334(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;C	100a,I;U	I,a4;A	32(G),L;J$120,I,P;D	P,P;C(L)(P),L;R$1,L;k	a3
C	l1+12(FP),I
C	l2+16(FP),K
A$2,F;A$1,H;A	E,L;A	G,E;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn24996(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;A	E,I;A	L,E;Q	a5;a3:
C	l1+12(FP),I
C	l2+16(FP),K
A$1,F;A$2,H;A	E,L;A	G,E;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn24996(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;A	E,I;A	L,E;Q	a5;a4:
C	l1+12(FP),I
C	l2+16(FP),K
A$2,F;A$1,H;A	E,L;A	G,E;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn24996(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;A	E,I;A	L,E;a5:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn24461(SB),$48-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;C	96(E),P;V	P,L,P;R$65536,P;AQ	a0;O Hp4(SB);Q	aa;a0:A	32(E),P;V$32,L,L;C	L,80(E);J$8,I,L;D	L,L;C(P)(L),L;U	L,a1;D	L,L;C(P)(L),L;Q	a2;a1:A	f,L;a2:R$11,G;k	a3;U	L,a4;D	L,L;C(P)(L),L;U	L,a4;J$20,L,I;D	I,I;AA(P)(I),I;D	F,K;C	I,(P)(K);J$4,L,I;D	I,I;C(P)(I),I;D	H,K;C	I,(P)(K);A	f,I;Q	a6;a3:R$15,G;k	a4;D	H,I;C	f,(P)(I);A	f,I;Q	a6;a4:J$4,I,L;D	L,L;C(P)(L),I;N	I,a5;A$48,I;Q	a6;a5:D	I,L;C(P)(L),L;J$52,L,L;D	L,L;C(P)(L),L;q	56(E),(P,T);s	T,L;AB	a9;J	L<<4,P,L;q(L),(L,y);A	Ty13(SB),P;s	P,L;k	a8
A	E,m+0(FP)
A(y),L;O(L)
A	m+0(FP),L
C	40(L),P;N	P,a7;A	E,I;A	L,E;a6:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+32(FP)
Z(c)
a7:A	f,E
C E,r0+32(FP)
Z(c)
a8:A	L,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:AS$0;Q	aa

TEXT ·Fn24518(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$4,I,H;D	H,H;C(F)(H),H;U	H,a0
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
Q	a2;a0:
Z(c)
a1:A	P,H;a2:J$4,H,L;D	L,L;C(F)(L),L;J$12,H,P;D	P,P;C(F)(P),P;J$8,L,T;D	T,T;C(F)(T),T;R	T,G;k	ah;J$20,K,T;D	T,T;AA(F)(T),T;J$4,L,Y;D	Y,Y;AA(F)(Y),Y;R	T,Y;k	ah;C	H,80a;C	L,76a;C	P,92a;J$4,K,K;D	K,K;C(F)(K),I;C	I,88a;D	L,K;A	K,96a;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a
A	m+0(FP),E
A	32(E),K;A	96a,G;C(K)(G),I;C	I,84a;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	72a,I;U	I,a3;C	88a,F;J	I,F,H;V$1,H,H;D	H,H;X(G)(H),H;R$46,H;AF	EQ,H;V	H,I,H;Q	a4;a3:C	88a,F;A	f,H;a4:R	H,E;u	a5;A	K,E
C	l1+12(FP),K
C	92a,P;A	G,F
C	l2+16(FP),G
Q	ah;a5:N	F,a6;C	84a,I;Q	a7;a6:C	84a,I;N	I,a8;a7:AC	I,F,F;R$0,F;AF	EQ,F;R$0,E;AF	NE,H;r	H,F,F;Q	af;a8:D	F,H;X(G)(H),H;U	E,ac;U	H,ac;J$1,F,F;Q	aa;a9:J$1,F,F;A	L,I;A	P,E;aa:A	·_consts+1456(SB),L;J	H,L,H;D	H,H;X(G)(H),H;D	I,P;X(G)(P),P;J	L,P,L;D	L,L;X(G)(L),L;R	H,L;k	ae;D	F,H;X(G)(H),H;J$1,I,L;V$1,E,P;U	H,ab;R$1,E;k	a9;A	P,E;A	L,I;Q	ac;ab:A	P,E;A	L,I;ac:N	E,ad;A$1,F;Q	af;ad:A	·_consts+1456(SB),L;J	H,L,H;D	H,H;X(G)(H),H;D	I,P;X(G)(P),P;J	L,P,L;D	L,L;X(G)(L),L;R	H,L;AF	EQ,F;Q	af;ae:A	f,F;af:N	F,ag;A	K,E
C	l1+12(FP),K
C	92a,P;A	G,F
C	l2+16(FP),G
Q	ah;ag:A	K,E;C	80a,I;A E,8a;C I,16a;O ·gcasmFwdFn24677(SB)
A	m+0(FP),E
C	40(E),K;N	K,ai;A	32(E),G;A	·_consts+1448(SB),F;C(G)(F),G;q	56(E),(F,H);s	H,G;AB	ak;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),I;s	I,G;k	aj;A(y),K;C	76a,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,ai;A	32(E),F
C	l1+12(FP),K
C	l2+16(FP),G
C	92a,P;ah:N	P,a1;Q	a0;ai:
Z(c)
aj:A	G,E;A	Ty1(SB),K;O	Tsig(SB);ak:O	Tbnd(SB);AS$0

TEXT ·Fn24561(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;C	96(E),P;V	P,L,P;R$65536,P;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
V$32,L,L;r$1,G,P;A	32(E),T;C	L,80(E);R$0,P;w	NE,H,f,L;N	L,a2;J$4,K,L;D	L,L;C(T)(L),K;N	K,a1;A$23,I;Q	a7;a1:D	K,L;C(T)(L),L;J$16,L,L;D	L,L;C(T)(L),L;q	56(E),(P,T);s	T,L;AB	a9;J	L<<4,P,L;q(L),(L,y);A	Ty13(SB),P;s	P,L;k	a8;A(y),L;O(L)
A	m+0(FP),L
C	40(L),P;N	P,a4;A	E,I;A	L,E;Q	a7;a2:J$16,K,L;D	L,L;C(T)(L),P;U	P,a6;R$4,P;k	a3;A	·_consts+1464(SB),L;J	K,L,L;D	L,L;C	H,(T)(L);A	·_consts+1472(SB),H;J	K,H,H;D	H,H;C	F,(T)(H);A$4,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24558(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a4;A	E,I;A	H,E;Q	a7;a3:A	L,80a;A$16408,G;J	G,K,I;A E,8a;C I,16a;O ·gcasmFwdFn15010(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	32(K),I;A	80a,G;C	f,(I)(G);A	K,E;a6:A$23,I;a7:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+32(FP)
Z(c)
a8:A	L,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn24593(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;J$36,K,K;D	K,K;C(H)(K),K;J$10,K,K;D	K,K;X(H)(K),K;AG$2,K,a1;R$5,F;A$5,I;w	HS,I,F,I;U	G,a0;A	·_consts+1488(SB),K;X(H)(K),K;U	I,aw;U	K,aw;A$9437754,E;Q	az;a0:A	f,E;Q	at;a1:J$748,I,K;D	K,K;C(H)(K),K;N	K,a2;A$2,E;Q	ai;a2:
A	E,m+0(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
Q	a4;a3:A	K,E;A	H,K;A	G,H;a4:C	K,68a;D	K,K;C(H)(K),I;C	I,64a;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G
C	l3+20(FP),F
R	F,E;w	LO,E,F,H;C	64a,E;N	E,a5
C	l2+16(FP),I
Q	a6;a5:
C	l2+16(FP),I
N	I,a7;a6:AC	E,I,L;R$0,L;AF	EQ,L;R$0,H;AF	NE,H;r	H,L,H;Q	ag;a7:D	E,L;X(G)(L),L;N	H,a8;A	I,E;Q	ad;a8:N	L,a9;A	I,E;Q	ad;a9:J$1,E,P;A	I,E;Q	ab;aa:J$1,P,P;A	T,I;A	Y,H;ab:A	·_consts+1456(SB),T;J	L,T,L;D	L,L;X(G)(L),L;D	I,Y;X(G)(Y),Y;J	T,Y,T;D	T,T;X(G)(T),T;R	L,T;k	af;D	P,L;X(G)(L),L;J$1,I,T;V$1,H,Y;U	L,ac;R$1,H;k	aa;A	Y,H;A	T,I;Q	ad;ac:A	Y,H;A	T,I;ad:N	H,ae;A	E,I;A$1,H;Q	ag;ae:D	I,P;X(G)(P),P;A	·_consts+1456(SB),T;J	L,T,L;D	L,L;X(G)(L),L;J	T,P,P;D	P,P;X(G)(P),P;R	L,P;AF	EQ,H;A	E,I;Q	ag;af:A	E,I;A	f,H;ag:N	H,ah;C	68a,H;J$4,H,H;D	H,H;C(G)(H),H;N	H,a3;A	G,H;A$2,E;A	I,G;Q	ai;ah:R$4,F;AL	ak;A	G,H;A	f,E;A	I,G;ai:R$5,F;A$5,I;w	HS,I,F,I;U	G,aj;A	·_consts+1480(SB),K;X(H)(K),K;U	I,an;U	K,an;A$9437748,L;Q	aq;aj:A	f,I;Q	am;ak:A$1,E;al:
C E,r0+24(FP)
Z(c)
am:U	I,al;R$4,F;AF	HI,E;Q	al;an:N	I,ao;A$1,I;Q	am;ao:A	·_consts+1456(SB),L;J	K,L,K;D	K,K;X(H)(K),K;D	G,G;X(H)(G),G;J	L,G,G;D	G,G;X(H)(G),G;R	K,G;AF	EQ,I;Q	am;ap:J$1,L,L;A	P,I;aq:D	G,P;X(H)(P),P;A	·_consts+1456(SB),T;J	K,T,K;D	K,K;X(H)(K),K;J	T,P,P;D	P,P;X(H)(P),P;R	K,P;k	as;D	L,K;X(H)(K),K;J$1,G,G;V$1,I,P;U	K,ar;R$1,I;k	ap;A	P,I;Q	an;ar:A	P,I;Q	an;as:A	f,I;Q	am;at:U	E,au;R$4,F;AF	HI,I;Q	av;au:A$2,I;av:A	I,E
C E,r0+24(FP)
Z(c)
aw:N	I,ax;A$1,E;Q	at;ax:A	·_consts+1456(SB),I;J	K,I,K;D	K,K;X(H)(K),K;D	G,G;X(H)(G),G;J	I,G,I;D	I,I;X(H)(I),I;R	K,I;AF	EQ,E;Q	at;ay:J$1,E,E;A	L,I;az:A	·_consts+1456(SB),L;J	K,L,K;D	K,K;X(H)(K),K;D	G,P;X(H)(P),P;J	L,P,L;D	L,L;X(H)(L),L;R	K,L;k	b1;D	E,K;X(H)(K),K;J$1,G,G;V$1,I,L;U	K,b0;R$1,I;k	ay;A	L,I;Q	aw;b0:A	L,I;Q	aw;b1:A	f,E;Q	at

TEXT ·Fn24822(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;C	80(E),H;V$16,H,L;C	L,80(E);V$4,H,P;D	P,P;A$10000,T;C	T,(F)(P);V$8,H,P;D	P,P;C	f,(F)(P);D	L,P;A	f,(F)(P);D	I,T;X(F)(T),T;U	T,a4
A	E,m+0(FP)
C	H,68a;C	L,76a;A	P,80a;Q	a1;a0:A	F,E;C	68a,H;A	P,T;A	L,I;C	76a,L;A	80a,P;a1:C	I,72a;V$127,T,F;r$255,F,F;R$162,F;AY	a2;R$34,T;u	a2;V$35,T,F;R$3,F;AZ	a3;R$39,T;u	a2;R$92,T;k	a3;a2:A	L,I;A$9165863,K;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a6;A	F,E;C	72a,I;C	76a,L;a3:A	I,K;A$1,G;A	L,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a8;N	E,a5;A	32(F),H;C	72a,L;J$1,L,L;D	L,P;X(H)(P),P;N	P,a0;A	F,E;A	80a,P;A	H,F;C	68a,H;a4:C(F)(P),I;Q	a7;a5:A	F,E;C	68a,H;A	f,I;Q	a7;a6:A	F,E;C	68a,H;A	f,I;a7:C	H,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn24864(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;V$16,F,H;A	32(E),L;C	H,80(E);U	I,a2;J$152,K,P;D	P,P;X(L)(P),P;R	P,G;u	a2;J$1075,I,T;D	T,T;X(L)(T),T;AG$6,T,a2
C	K,l1+12(FP)
J$2064,I,T;D	T,T;C(L)(T),T;U	T,a0;J$4,T,T;D	T,T;C(L)(T),T;R$0,T;AW	a2;A	·_consts+1496(SB),T;C(L)(T),T;R$0,T;AT	a1;Q	a2;a0:A	·_consts+1496(SB),T;C(L)(T),T;R$0,T;AW	a2;a1:
A	E,m+0(FP)
C	G,l2+16(FP)
C	F,68a;A	·_consts+1504(SB),T;J	G<<2,T,T;D	T,T;C(L)(T),T;V$12,F,F;D	F,F;C	T,(L)(F);A	·_consts+1504(SB),F;J	P<<2,F,F;D	F,F;C(L)(F),F;D	H,P;C	F,(L)(P);A$9158798,K;A	H,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn24498(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A	32(F),L;A	F,E
C	l1+12(FP),K
C	l2+16(FP),G
C	68a,F;a2:J$152,K,I;D	I,I;n	G,(L)(I);C	F,80(E)
Z(c)
a3:
Z(c)

TEXT ·Fn24920(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	G,68a;V$1040,G,G;C	G,80(E);A$8398516,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn24524(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a0;A	G,H;C	68a,L;A$2,E;Q	a7;a0:A	32(G),H;J$20,E,L;D	L,L;C(H)(L),H
C	l1+12(FP),P
R	H,P;AL	a1;A	G,H;C	68a,L;A	f,E;Q	a7;a1:C	E,72a;A	L,80a;C	68a,L;V$1024,L,K;C	K,76a;V	H,P,H;V$1028,L,F;A	G,E
C	l0+8(FP),I
A	H,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn25146(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a4;U	E,a2;C	68a,L;Q	a7;a2:A	32(H),F;C	68a,L;V$1028,L,P;D	P,P;C(F)(P),G;N	G,a3;A$56,E;Q	a7;a3:C	72a,F;J$16,F,I;A	H,E;C	76a,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:U	E,a6;A	F,H;C	68a,L;A$27,E;Q	a7;a6:A	32(F),I;A	80a,K;C(I)(K),I
C	l1+12(FP),K
R	I,K;A$81,I;w	HI,I,f,E;A	F,H;C	68a,L;a7:C	L,80(H)
C E,r0+16(FP)
Z(c)

TEXT ·Fn25121(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$16,I,F;D	F,F;A	F,80a;C(G)(F),I;C	I,64a;A$8746177,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),F
C	l1+12(FP),K
D	K,H;A	H,72a;n	f,(F)(H);N	E,a0;A	G,E
C	l0+8(FP),I
A E,8a;S(I,K),16a;O ·gcasmFwdFn25122(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;N	E,a6;A	G,E;C	64a,I;A$8746177,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;U	E,a8;A	32(G),F;a0:C	E,60a;A	80a,H;C(F)(H),I;A	G,E;A$8746177,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),F;A	72a,H;n	f,(F)(H);U	E,a7;C	E,68a;A	E,I;A	f,K;A	G,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn25123(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),F;C	68a,H;J$264,H,H;D	H,H;C(F)(H),H;R$3,H;u	a3;N	E,a3;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn25124(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	32(G),F;a3:N	E,a6;C	60a,I;J$272,I,I;D	I,I;C(F)(I),I;J$100,I,K;R$107,K;AL	a4;A	·_consts+1512(SB),K;J	I,K,I;D	I,I;X(F)(I),I;Q	a5;a4:A$42,I;a5:A	I,E;a6:
C E,r0+16(FP)
Z(c)
a7:A$2,E
C E,r0+16(FP)
Z(c)
a8:A$71,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn25277(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,76a;V$16,F,F;C	F,88a;C	F,80(E);D	K,K;n	f,(G)(K);A$6,I;A E,8a;C I,16a;O ·gcasmFwdFn18779(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),H;C	76a,L;V$12,L,L;D	L,L;C	E,(H)(L);C	88a,F;D	F,L;A$9256246,P;C	P,(H)(L);A	K,E
C	l1+12(FP),I
C	l2+16(FP),K
A$8609615,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn24725(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a2
C	l2+16(FP),F
V$2,F,L;R	L,E;AB	a0;A	32(H),L
C	l1+12(FP),P
J	E,P,P;J$2,P,T;D	T,T;n	f,(L)(T);D	P,T;A$8250,Y;AD	Y,(L)(T);V	E,F,F;J$2,P,K;V$2,F,G;Q	a1;a0:
C	l1+12(FP),K
A	F,G;a1:C	K,92a;C	G,80a;A	H,E
C	l0+8(FP),I
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn17924(SB)
A	m+0(FP),E
C	40(E),F;U	F,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	32(E),F;C	92a,I;D	I,H;X(F)(H),L;N	L,a5
C	l0+8(FP),L
R$0,L;A$13,L;A$8,P;w	NE,L,P,G;A$8646096,L;A$8645983,P;w	NE,L,P,K;C	80a,L;R	G,L;AL	a4;U	L,a5;n	f,(F)(H);Q	a5;a4:A	F,96a;C	G,84a;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	84a,F;C	92a,E;J	E,F,F;D	F,F;A	96a,H;n	f,(H)(F);A	E,I
A	m+0(FP),E
a5:C	76a,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn2544(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	a6;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	F,76a;A	32(E),H;V$32,F,G;C	G,80(E);V$16,F,L;D	L,L;A	L,80a;A	f,(H)(L);J$28,I,L;D	L,L;C(H)(L),L;A	·_consts+176(SB),P;C(H)(P),P;V$28,F,T;D	T,T;C	P,(H)(T);V$24,F,P;D	P,P;V$16,F,T;C	T,(H)(P);D	G,P;V$4,F,F;C	F,(H)(P);R$2,L;A$2,F;w	HS,F,L,I;A$9510999,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;AI$1,E;u	a3;A	32(F),H;A	80a,L;A(H)(L),L;s$13,L;AB	a1;A	·_consts+184(SB),G;J	L<<2,G,G;D	G,G;C(H)(G),G;q	56(F),(H,L);s	L,G;AB	a5;J	G<<4,H,G;q(G),(E,y);A	Ty9(SB),I;s	I,E;k	a4;A(y),G;A	F,E
C	l0+8(FP),I
C	l1+12(FP),K
O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;A	G,F;Q	a3;a1:A	F,E;A$2,I;A$8539128,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:C	76a,E;C	E,80(F)
Z(c)
a4:A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:Q	a6

TEXT ·Fn25493(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;J$48,K,L;D	L,L;C(H)(L),L;U	L,a3;J$92,K,L;D	L,L;X(H)(L),P;AC	G,P,P;n	P,(H)(L);J$94,K,L;D	L,L;X(H)(L),P;U	P,a1;R$1,P;k	a2;J$96,K,P;D	P,P;X(H)(P),H;r$127,H,H;R$8,H;AY	a0;A$9214071,I;A$9125777,K;A$915,G;A$8874198,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;O Hp4(SB);Q	a7;a0:A	L,64a;J	H<<5,I,G;J$72,G,I;J$4,K,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25467(SB)
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),E;A	64a,I;n	f,(E)(I);a1:
Z(c)
a2:A$9426600,I;A$9125777,K;A$911,G;A$8874198,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;O Hp4(SB);Q	a6;a3:A$8778601,I;A$9127041,K;A$79,G;A$8778466,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;O Hp4(SB);Q	a5;a4:
Z(c)
a5:Q	a5;a6:Q	a6;a7:Q	a7

TEXT ·Fn25510(SB),$160-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),H;J$1624,I,L;D	L,L;X(H)(L),P;AK$0,P,a9
C	I,l0+8(FP)
C	K,l1+12(FP)
A	L,144a;C	80(E),G;C	G,112a;V$16,G,K;C	K,116a;C	K,80(E);A$26781864,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E;AI$1,E;u	a0
A	m+0(FP),E
A	32(E),P;C	112a,T;V$8,T,Y;D	Y,Y;C(P)(Y),Y;C	116a,I;D	I,W;A(P)(W),W;A$1000000000,d;Ay	d,Y,W,Y;Q	a1;a0:
A	m+0(FP),E
A	f,I;A E,8a;C I,16a;O ·gcasmFwdFn37737(SB);A 24a,E;A$1000000000,K;MUL	E,K,K
A	m+0(FP),G
A	32(G),P;CMN$1,E;w	NE,K,f,Y;A	G,E;C	116a,I;C	112a,T;a1:
C	l0+8(FP),W
J$1416,W,d;D	d,d;Am$1,Y,Y;A$-8543223759426509416,j;UMULH	j,Y,Y;C	I,80(E);A(P)(d),j;s	Y>>28,j;u	a4;J$1400,W,L;D	L,L;V$8,T,T;D	T,T;A	T,136a;Am$28,Y,T;A	T,(P)(d);V	j,T,T;A$1,Y;w	HS,Y,T,K;A	K,128a;A(P)(L),F;A	F,120a;A	f,G;A	f,H;A E,8a;C I,16a;STP(K,G),24a;STP(F,H),40a;O ·gcasmFwdFn38032(SB)
A	m+0(FP),E
A	32(E),L
C	l0+8(FP),I
J$1392,I,P;A	136a,T;A(L)(T),T;CBZ	T,a2;D	P,T;A(L)(T),T;J$1408,I,Y;D	Y,Y;A	T,(L)(Y);C	112a,T;A	I,W;A	L,P;Q	a4;a2:J$1408,I,T;D	T,T;A(L)(T),Y;A	128a,W;A	120a,d;MUL	d,W,W;Ah	W,d;s	d,Y;AZ	a3;D	P,Y;A(L)(Y),Y;A	Y,(L)(T);C	112a,T;A	I,W;A	L,P;Q	a4;a3:J	Y,W,Y;D	P,W;A(L)(W),W;s	Y,W;w	HI,Y,W,Y;A	Y,(L)(T);C	112a,T;A	I,W;A	L,P;a4:C	T,80(E);J$1408,W,T;D	T,T;A(P)(T),Y;CBZ	Y,a5;V$1,Y,Y;A	Y,(P)(T);A	f,I;Q	a6;a5:A$-1,I;a6:N	I,a7;A	W,I
C	l1+12(FP),K
A	P,H;Q	a9;a7:A	144a,T;X(P)(T),Y;AG$0,Y,a8;A	W,I
C	l1+12(FP),K
A	P,H;Q	a9;a8:J$492,W,T;D	T,T;A$15,Y;C	Y,(P)(T);J$1500,W,T;D	T,T;C(P)(T),K;A	W,I;A$11,G;A	f,F;A	f,H;A$1,L;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn25474(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,ab;N	E,ae;A	32(P),H;A	144a,L;X(H)(L),T;AC$1,T,T;n	T,(H)(L);A	P,E
C	l0+8(FP),I
C	l1+12(FP),K
a9:J$492,I,L;D	L,L;C(H)(L),L;R$15,L;k	aa;A	f,E;Q	ae;aa:J$1236,I,L;D	L,L;C(H)(L),L;U	L,ad;J$1352,I,P;D	P,P;q	56(E),(T,Y);C(H)(P),F;s	Y,L;AB	ag;J	L<<4,T,H;q(H),(H,y);A	Ty0(SB),L;s	L,H;k	af;A(y),H;A$-505,G;O(H)
A	m+0(FP),H
C	40(H),H;U	H,ac;ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:U	E,ad;A$-902,E;Q	ae;ad:A	f,E;ae:
C E,r0+16(FP)
Z(c)
af:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);AS$0

TEXT ·Fn25531(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	K,a5
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
J$1332,I,I;C	I,64a;A$96,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25565(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;U	E,a4;C	E,68a;A	32(G),F;J$85,E,H;D	H,H;A	f,(F)(H);J$80,E,H;D	H,H;A	f,(F)(H);J$72,E,H;D	H,H;A	f,(F)(H)
C	l2+16(FP),H
D	H,L;J$8,H,H;D	H,H;J$64,E,P;D	P,P;A	f,(F)(P);J$56,E,T;D	T,T;A	f,(F)(T);A(F)(L),L;C(F)(H),H;C	H,(F)(P);A	L,(F)(T);J$71,E,H;D	H,H;n	f,(F)(H);J$69,E,H;D	H,H;AD	f,(F)(H);J$68,E,H;D	H,H;A$1,L;n	L,(F)(H);J$12,E,H;D	H,H;C	f,(F)(H);J$10,E,H;D	H,H;AD	f,(F)(H);J$9,E,H;D	H,H;n	f,(F)(H);J$8,E,H;D	H,H;n	f,(F)(H);J$4,E,H;D	H,H
C	l1+12(FP),L
C	L,(F)(H);D	E,H;C	f,(F)(H)
C	l0+8(FP),I
A	E,K;A	G,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn25482(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;N	E,a0;A	f,E;Q	a3;a0:C	E,60a;A	G,E;C	64a,I;C	68a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn25566(SB)
A	m+0(FP),G
C	40(G),G;U	G,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:C	60a,E;a3:
C E,r0+24(FP)
Z(c)
a4:A$-901,E
C E,r0+24(FP)
Z(c)
a5:A$-501,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn25538(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;D	F,L;C(H)(L),P;AK$31,P,a3;D	I,I;C(H)(I),F;AJ$2147483647,P,T;R	T,F;AW	a0;A$-524,E;Q	a2;a0:D	K,K;C(H)(K),T;D	G,G;C(H)(G),Y;R	P,Y;w	LT,Y,P,Y;AJ$2147483647,Y,W;R	W,T;AW	a1;A$-524,E;Q	a2;a1:J	F,P,F;C	F,(H)(I);C(H)(G),I;V	Y,I,I;C	I,(H)(G);C(H)(K),I;J	I,Y,I;C	I,(H)(K);C(H)(L),I;V	Y,I,I;C	I,(H)(L);A	f,E;a2:
C E,r0+24(FP)
Z(c)
a3:
A	E,m+0(FP)
A$9436171,I;A$9124310,K;A$228,G;A$8869742,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;O Hp4(SB);Q	a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:Q	a5

TEXT ·Fn25582(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),I
A l1+16(FP),K
A	32(E),G;C	80(E),F;V$16,F,H;C	H,80(E);J$24,I,L;D	L,L;A(G)(L),P;s	P,K;u	a2;A	K,(G)(L);V	P,K,K;A$1,L;w	LS,L,K,K;J$8,I,L;D	L,L;A(G)(L),L;Am$32,L,P;Am$32,K,T;r$4294967295,L,Y;r$4294967295,K,W;MUL	W,Y,d;Am$32,d,j;Ay	Y,j,T,Y;r$4294967295,Y,j;Ay	W,j,P,W;V$8,F,j;D	j,j;Am$32,Y,Y;Ay	P,Y,T,P;J	W>>32,P,P;A	P,(G)(j);D	H,H;r$4294967295,d,P;AC	W<<32,P,P;A	P,(G)(H);A(G)(j),H;CBZ	H,a0;D	I,K;A(G)(K),K;J$16,I,I;D	I,I;A	K,(G)(I);Q	a2;a0:J$16,I,H;D	H,H;A(G)(H),P;MUL	L,K,K;Ah	K,L;s	L,P;AZ	a1;D	I,I;A(G)(I),I;A	I,(G)(H);Q	a2;a1:J	P,K,K;D	I,I;A(G)(I),I;s	K,I;w	HI,K,I,I;A	I,(G)(H);a2:C	F,80(E)
Z(c)

TEXT ·Fn25650(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),L;C	80(E),P;C	P,92a;V$16,P,T;C	T,80(E);D	H,H;A	H,112a;C(L)(H),T;U	T,a0;A	T,I;A E,8a;C I,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),L;A	112a,G;C	f,(L)(G)
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
A	112a,H;C	92a,P;a0:A	·_consts+1520(SB),T;C(L)(T),Y;N	Y,a1;A$1,Y;C	Y,(L)(T);a1:V$4,P,F;C	F,100a;D	F,F;A	F,104a;C	f,(L)(F);A	K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn17258(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;U	E,a3;C	E,96a;A	E,I;A$16573,K;A	G,E
C	l3+20(FP),G
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn19137(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a7;A	32(F),K;A	104a,G;C	E,(K)(G);A	F,E;C	96a,I;A E,8a;C I,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),P;A	104a,T;C(P)(T),T;U	T,a2;A	f,I;Q	a4;a2:A	E,G;a3:A	G,E
C	l0+8(FP),I
C	100a,K;A$9149530,G
C	l1+12(FP),F
C	l2+16(FP),H
C	l3+20(FP),L
A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn25617(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a7;A	32(P),I;A	E,K;A	P,E;A	I,P;A	K,I;a4:N	I,a5;C	92a,I;V$4,I,K;D	K,K;C(P)(K),K;A	112a,G;C	K,(P)(G);A	f,K;Q	a6;a5:C	92a,I;A$-1,K;a6:C	I,80(E);A	K,E
C E,r0+32(FP)
Z(c)
a7:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn25662(SB),$48-44
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C l7+36(FP),T
C	80(E),G;C	96(E),Y;V	Y,G,Y;R$65536,Y;AQ	a0;O Hp4(SB);Q	ac;a0:A	32(E),Y;V$32,G,G;C	G,80(E);J$4,I,G;D	G,G;C(Y)(G),G;q	56(E),(Y,W);s	W,G;AB	ab;J	G<<4,Y,G;q(G),(G,y);A	Ty10(SB),Y;s	Y,G;k	aa
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
C	T,l7+36(FP)
A(y),G;A	I,K;A$140,I;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a1;A$-6,E;Q	a7;a1:A	32(G),F;D	E,H
C	l6+32(FP),L
C	L,(F)(H)
C	l1+12(FP),H
J$44,H,L;D	L,L;C(F)(L),L;J$4,E,P;D	P,P;C	L,(F)(P);J$16,H,H;D	H,H;C(F)(H),H;R$64,H;k	a2;J$12,E,H
C	l4+24(FP),L
D	L,P;C(F)(P),P;J$28,E,T;D	T,T;C	P,(F)(T);J$4,L,P;D	P,P;C(F)(P),P;J$32,E,T;D	T,T;C	P,(F)(T);J$8,L,P;D	P,P;C(F)(P),P;J$36,E,T;D	T,T;C	P,(F)(T);J$12,L,P;D	P,P;C(F)(P),P;J$40,E,T;D	T,T;C	P,(F)(T);J$16,L,P;D	P,P;C(F)(P),P;J$44,E,T;D	T,T;C	P,(F)(T);J$20,L,P;D	P,P;C(F)(P),P;J$48,E,T;D	T,T;C	P,(F)(T);J$24,L,P;D	P,P;C(F)(P),P;J$52,E,T;D	T,T;C	P,(F)(T);J$28,L,P;D	P,P;C(F)(P),P;J$24,E,T;D	T,T;A$1797285236,Y;C	Y,(F)(T);J$20,E,T;D	T,T;A$2036477234,W;C	W,(F)(T);J$16,E,T;D	T,T;A$857760878,d;C	d,(F)(T);D	H,H;A$1634760805,T;C	T,(F)(H);J$56,E,H;D	H,H;C	P,(F)(H);J$76,E,H;J$32,L,P;D	P,P;C(F)(P),P;J$92,E,j;D	j,j;C	P,(F)(j);J$36,L,P;D	P,P;C(F)(P),P;J$96,E,j;D	j,j;C	P,(F)(j);J$40,L,P;D	P,P;C(F)(P),P;J$100,E,j;D	j,j;C	P,(F)(j);J$44,L,P;D	P,P;C(F)(P),P;J$104,E,j;D	j,j;C	P,(F)(j);J$48,L,P;D	P,P;C(F)(P),P;J$108,E,j;D	j,j;C	P,(F)(j);J$52,L,P;D	P,P;C(F)(P),P;J$112,E,j;D	j,j;C	P,(F)(j);J$56,L,P;D	P,P;C(F)(P),P;J$116,E,j;D	j,j;C	P,(F)(j);J$60,L,L;D	L,L;C(F)(L),L;J$88,E,P;D	P,P;C	Y,(F)(P);J$84,E,P;D	P,P;C	W,(F)(P);J$80,E,P;D	P,P;C	d,(F)(P);D	H,H;C	T,(F)(H);J$120,E,H;D	H,H;C	L,(F)(H);A	f,I;Q	a3;a2:A$-34,I;a3:U	I,a6
C	l0+8(FP),K
J$12,K,H;D	H,H;C(F)(H),F;q	56(G),(H,L);s	L,F;AB	a9;J	F<<4,H,F;q(F),(F,y);A	Ty9(SB),I;s	I,F;k	a8;A(y),F;A	E,I;A	G,E;O(F)
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	f,E
C E,r0+40(FP)
Z(c)
a5:A$-1,E;Q	a7;a6:
C	l3+20(FP),I
D	I,I;A$1,K;C	K,(F)(I)
C	l7+36(FP),I
D	I,I;C	E,(F)(I)
C	l5+28(FP),I
D	I,I;C	K,(F)(I);A	f,E;a7:C	80(G),I;J$32,I,I;C	I,80(G)
C E,r0+40(FP)
Z(c)
a8:A	F,E;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	G,E;A	Y,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:AS$0;Q	ac

TEXT ·Fn25729(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;N	I,a0;A$-1,E;Q	a6;a0:A	32(E),F;J$8,I,H;D	H,H;C(F)(H),H;D	I,L;C(F)(L),L;J	L,H,L;J$4,I,I;D	I,I;C(F)(I),P;V	P,L,L;R$4,L;AB	a1;A$-1,E;Q	a6;a1:R	L,H;AB	a2;A$-1,E;Q	a6;a2:D	P,T;J$4,P,P;V$4,L,L;C(F)(T),T;C	P,(F)(I);R	L,H;AB	a3;A$-1,E;Q	a6;a3:AV$16,T,H;AJ	T,H,H;A$4278255360,Y;r	Y,H,H;AV$8,T,T;AJ	H>>8,T,H;R	L,H;AZ	a4;A$-1,E;Q	a6;a4:D	K,K;C	P,(F)(K);C(F)(I),K;J	K,H,K;C	K,(F)(I);U	G,a5;D	G,I;C	H,(F)(I);a5:A	f,E;a6:
C E,r0+24(FP)
Z(c)

TEXT ·Fn25768(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$4,I,G;D	G,G;C(K)(G),F;U	F,a0;J$8,I,H;D	H,H;C(K)(H),H;Q	a2;a0:D	I,F;C	f,(K)(F);J$8,I,H;D	H,H;C(K)(H),L;J$16,I,P;D	P,P;C(K)(P),P;R	L,P;k	a1;A	f,E;Q	a5;a1:D	L,P;X(K)(P),P;J$1,L,L;C	L,(K)(H);A$8,T;C	T,(K)(G);C	P,(K)(F);A	L,H;A$8,F;a2:AK$0,H,a3;A$1,E;Q	a5;a3:J$16,I,L;D	L,L;C(K)(L),L;R	L,H;k	a4;A$1,E;Q	a5;a4:D	H,L;X(K)(L),L;J$8,I,P;D	P,P;J$1,H,H;C	H,(K)(P);J$8,F,H;C	H,(K)(G);D	I,I;C(K)(I),G;C	F,F;r$31,F,F;Af	F,L,F;C	F,F;AC	F,G,G;C	G,(K)(I);A$1,E;a5:
C E,r0+16(FP)
Z(c)

TEXT ·Fn25806(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	a9;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
V$32,F,F;A	32(E),H;C	F,80(E);U	I,a1;J$176,I,F;D	F,F;C(H)(F),F;U	F,a1;q	56(E),(G,H);s	H,F;AB	a8;J	F<<4,G,G;q(G),(G,y);A	Ty9(SB),F;s	F,G;k	a7
C	K,l1+12(FP)
A(y),G;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),H
C	l1+12(FP),K
a1:C	80(E),F;V$16,F,G;C	G,80(E);D	G,F;R$0,K;A$9055252,L;w	NE,K,L,L;C	L,(H)(F);A	·_consts+1008(SB),F;C(H)(F),I;C	I,68a;A$8623538,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;A$10,I;C	68a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37942(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a3
C	l0+8(FP),I
U	I,a2;A	32(E),G;J$164,I,F;D	F,F;C(G)(F),F;U	F,a2;J$168,I,H;D	H,H;C(G)(H),I;U	I,a2;q	56(E),(G,H);s	H,F;AB	a6;J	F<<4,G,G;q(G),(G,y);A	Ty9(SB),F;s	F,G;k	a5;A(y),G;A$1,K;O(G)
A	m+0(FP),G
C	40(G),G;N	G,a3;a2:O Hp4(SB);Q	a4;a3:
Z(c)
a4:Q	a4;a5:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn26017(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;N	G,a0;A	f,I;Q	aa;a0:A	32(E),F;J$4,I,H;D	H,H;C(F)(H),L;Ah	L,P;R	P,G;AZ	a1;A$26,I;Q	aa;a1:
C	G,l2+16(FP)
A	H,120a;J	G,L,P;D	I,T;C(F)(T),Y;J$4,Y,W;D	W,W;C(F)(W),d;R	P,d;AB	a9;r$1048575,P,L;A$1048576,j;V	L,j,j;R$0,L;w	NE,j,f,L;Ah	L,j;R	P,j;AB	a2;A$26,I;Q	aa;a2:J	P,L,I;R	I,d;u	a7
A	E,m+0(FP)
C	K,l1+12(FP)
A	T,112a;A	W,104a;N	I,a3;A	f,I;A	f,L;Q	a6;a3:C	Y,92a;C	I,88a;A E,8a;C I,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;N	E,a4;A	K,E
C	l1+12(FP),K
A	120a,H;A	112a,T;A	G,F;A$26,I
C	l2+16(FP),G
Q	a8;a4:A	104a,F;C(G)(F),H;N	H,a5;C	92a,Y;A	G,F;C	88a,I;A	E,L;A	K,E;Q	a6;a5:C	E,84a;A	G,128a;C	92a,F;D	F,F;C(G)(F),F;C	88a,L;R	L,H;w	LO,H,L,G;A	E,I;A	K,E;A	F,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB)
A	m+0(FP),E
C	92a,Y;A	128a,F;C	88a,I;C	84a,L;a6:C	I,80a;C	L,76a;D	Y,K;A	K,96a;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F;A	104a,K;C	80a,G;C	G,(F)(K);A	96a,K;C	76a,G;C	G,(F)(K)
C	l1+12(FP),K
C	l2+16(FP),G
A	120a,H;A	112a,T;a7:A	f,I;a8:N	I,aa;C(F)(T),Y;C(F)(H),L;a9:A	F,128a;D	Y,H;C(F)(H),F;J	L,F,I;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	120a,F;A	128a,H;C(H)(F),L
C	l2+16(FP),P
J	P,L,L;C	L,(H)(F);A	f,I;aa:A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn26565(SB),$16-32
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),E;J	G<<1,H,H;V$2,H,H;D	H,H;AA(E)(H),H;J	G,G,P;A	f,T;Q	a1;a0:J	K<<1,I,I;J$1,T,T;a1:R	T,F;u	a4;A$24792236,Y;J	G,Y,Y;A	f,W;Q	a3;a2:D	Y,d;X(E)(d),d;J	T<<1,L,j;D	j,j;AA(E)(j),j;A	f,l;V	d,l,t;r$255,t,t;Aq	H,t,t;Au	d,t,j,d;J$128,d,d;AM$8,d,$24,d;J	W,I,j;D	j,j;AD	d,(E)(j);J$1,Y,Y;J$2,W,W;a3:R	P,W;k	a2;Q	a0;a4:
Z(c)

TEXT ·Fn26885(SB),$16-40
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C l6+32(FP),P
C l7+36(FP),T
J	G,G,G;Aq	L,F,F;J	F<<1,G,G;A	32(E),E;J	H<<1,G,G;R$0,P;w	GT,P,f,F;R$0,T;w	GT,T,f,H;A	f,P;Q	a1;a0:J	K<<1,T,I;J	L<<1,Y,G;J$1,P,P;A	W,H;a1:R	F,P;u	a4;A	I,T;A	G,Y;A	H,W;Q	a3;a2:D	G,d;AA(E)(d),d;D	I,j;AD	d,(E)(j);J$2,G,G;V$1,H,H;J$2,I,I;a3:N	H,a2;Q	a0;a4:
Z(c)

TEXT ·Fn26896(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),F;A	f,K;Q	a2;a0:
Z(c)
a1:J$4,K,K;a2:R$12,K;u	a3;J	I,K,H;D	H,H;C(F)(H),H;U	H,a1;C	K,76a;V$4,H,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),I
C	76a,K;Q	a1;a3:J$32,I,H;D	H,H;C(F)(H),H;U	H,a4;V$4,H,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),I
a4:J$28,I,H;D	H,H;C(F)(H),L;U	L,a5;A	H,80a;A	f,K;A$4,G;Q	a7;a5:A	f,K;A$48,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);Q	a0;a6:J$1,K,K;J$392,G,G;a7:J$24,I,L;D	L,L;C(F)(L),L;V$1,L,L;C(F)(H),P;R	L,K;AQ	a9;C	G,68a;C	K,72a;J	G,P,L;V$4,L,P;D	P,P;C(F)(P),P;U	P,a8;C	L,64a;V$4,P,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),I
C	72a,K;C	68a,G;A	80a,H;C	64a,L;a8:D	L,L;C(F)(L),L;U	L,a6;V$4,L,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),I
C	72a,K;C	68a,G;A	80a,H;Q	a6;a9:U	P,a5;V$4,P,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l0+8(FP),I
Q	a5

TEXT ·Fn26962(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;D	K,K;C(G)(K),K;U	K,a6;A	·_consts+1528(SB),F;J	I,F,I;D	I,I;C(G)(I),I;U	I,a5;D	K,K;C	f,(G)(K);J$16,I,I;D	I,I;C(G)(I),I;D	I,I;C(G)(I),I;A	·_consts+1536(SB),F;J	I,F,F;D	F,F;X(G)(F),F;N	F,a0;A$17,F;C	F,(G)(K);A	·_consts+1544(SB),H;J	I,H,H;D	H,H;C(G)(H),H;R$0,H;A$145,H;w	NE,F,H,F;C	F,(G)(K);AC$64,F,F;Q	a3;a0:R$2,F;k	a1;A$16,H;C	H,(G)(K);A$80,F;Q	a3;a1:R$3,F;k	a2;A$32,H;C	H,(G)(K);A$96,F;Q	a3;a2:A$64,F;a3:A	·_consts+1552(SB),H;J	I,H,I;D	I,I;X(G)(I),I;R$1,I;k	a4;C	F,(G)(K);a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A$1,E
C E,r0+16(FP)
Z(c)
a6:A$8,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn27010(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),E;R$0,K;w	GT,K,f,K;A	f,G;A	f,F;Q	a1;a0:J	I,F,H;A	·_consts+1560(SB),L;J	H,L,L;D	L,L;A$3,P;AD	P,(E)(L);A	·_consts+1568(SB),L;J	H,L,L;D	L,L;A$-458749,T;C	T,(E)(L);A	·_consts+1576(SB),L;J	H,L,L;D	L,L;A$15,Y;AD	Y,(E)(L);A	·_consts+1584(SB),L;J	H,L,L;D	L,L;A$1048569,W;C	W,(E)(L);A	·_consts+1592(SB),L;J	H,L,L;D	L,L;A$1125869843120106,d;A	d,(E)(L);A	·_consts+1600(SB),L;J	H,L,H;D	H,H;A	d,(E)(H);J	I,G,H;A	·_consts+1608(SB),L;J	H,L,H;D	H,H;A$137438953440,L;A	L,(E)(H);J$12,G,G;V$1,K,K;J$32,F,F;a1:N	K,a0
Z(c)

TEXT ·Fn27011(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),E;J$24,I,H;R$0,F;w	GT,F,f,L;A	f,P;Q	a1;a0:D	H,T;V$4,H,Y;D	Y,Y;V$8,H,W;D	W,W;J$1,P,d;J$1336,H,H;R$0,P;AF	NE,j;w	NE,G,f,l;C	l,(E)(T);w	NE,K,f,T;C	T,(E)(Y);n	j,(E)(W);A	d,P;a1:R	L,P;k	a0;A$1336,K;Au	F,I,K,I;J$24,I,I;R$3,F;A$3,K;w	LE,K,F,K;V	F,K,K;Q	a3;a2:V$4,I,G;D	G,G;A$4294967297,F;A	F,(E)(G);V$1,K,K;J$1336,I,I;a3:N	K,a2
Z(c)

TEXT ·Fn27027(SB),$128-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;A	F,112a;A$9796,F;J	I,F,I;A	f,K;A$160,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
C	l0+8(FP),F
J$216,F,H;D	H,H;A	112a,L;C(L)(H),P;J$80,P,T;D	T,T;C(L)(T),I;U	I,a1;J$260,P,T;D	T,T;C(L)(T),T;J$256,P,P;D	P,P;C(L)(P),P;Aq	T,P,G;U	G,a0;A	H,104a
A	m+0(FP),E
A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
C	l0+8(FP),F
A	104a,H;A	112a,L;a0:C(L)(H),P;a1:J$1404,P,P;D	P,P;A$-280379760050175,T;A	T,(L)(P);C(L)(H),H;J$1412,H,H;D	H,H;AD	f,(L)(H);A	·_consts+1616(SB),H;J	F,H,H;D	H,H;A$257,P;AD	P,(L)(H);A	·_consts+1624(SB),H;J	F,H,H;D	H,H;A	T,(L)(H);A	·_consts+1632(SB),H;J	F,H,H;D	H,H;AD	f,(L)(H);A	·_consts+1640(SB),H;J	F,H,H;D	H,H;J$532,F,P;D	P,P;C(L)(P),P;C(L)(H),I;R$21,P;AQ	a2;A	f,H;Q	a4;a2:R$61,P;AB	a3;A$1,H;Q	a4;a3:R$121,P;A$2,H;A$3,P;w	LO,H,P,H;a4:C	H,84a;A$390,G;Aq	G,H,F;A$25027856,H;J	F,H,K
A	m+0(FP),E
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$390,F,I;A$540,G;C	84a,F;Aq	F,G,F;A$25029424,H;J	F,H,K
A	m+0(FP),E
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$930,F,I;C	84a,F;Af$2,F,F;J	F<<3,F,F;A$25031584,H;J	F,H,K
A	m+0(FP),E
A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;A$5990,H;J	F,H,I;A$2100,G;C	84a,F;Aq	F,G,F;A$25031728,H;J	F,H,K
A	m+0(FP),E
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1790,F,I;A$4200,G;C	84a,F;Aq	F,G,F;A$25040128,H;J	F,H,K
A	m+0(FP),E
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1470,F,I;C	84a,F;Af$4,F,H;C	H,100a;J	H<<1,H,H;A$25058208,L;J	H,L,H;C	H,96a;Af$6,F,F;C	F,92a;J	F<<2,F,F;A$25056928,H;J	F,H,K
A	m+0(FP),E
A$320,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$966,F,I
A	m+0(FP),E
C	96a,K;A$48,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1014,F,I;C	92a,F;C	84a,H;V	H<<3,F,F;A$25058400,H;J	F,H,K
A	m+0(FP),E
A$56,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1070,F,I;A$25058624,F;C	92a,H;J	H,F,K
A	m+0(FP),E
A$64,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1134,F,I;C	84a,F;Af$3,F,F;J	F<<3,F,F;A$25058880,H;J	F,H,K
A	m+0(FP),E
A$72,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1206,F,I;C	100a,F;J	F<<2,F,F;A$25059168,H;J	F,H,K
A	m+0(FP),E
A$80,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1286,F,I;A$88,G;C	84a,F;Aq	F,G,F;A$25059488,H;J	F,H,K
A	m+0(FP),E
A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;J$1374,F,I;C	84a,F;Af$5,F,F;J	F<<1,F,F;A$25059840,H;J	F,H,K
A	m+0(FP),E
A$96,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;C	F,88a;A$9720,H;J	F,H,I
A	m+0(FP),E
A$25060560,K;A$112,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$9832,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25060672,K;A$112,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$9944,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25065840,K;A$630,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$10574,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25066480,K;A$630,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$14186,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25060784,K;A$700,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$14886,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25061488,K;A$128,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1648(SB),(F,H);A	112a,L;A(L)(F),F;C	88a,P;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1664(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1680(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1696(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1712(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1728(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1744(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1760(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$11510,F;J	P,F,I
A	m+0(FP),E
A$25061680,K;A$54,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11204,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25061744,K;A$126,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1776(SB),(F,H);A	112a,L;C(L)(F),F;C	88a,P;J	P,H,H;D	H,H;C	F,(L)(H);q	·_consts+1792(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$11564,F;J	P,F,I
A	m+0(FP),E
A$25061888,K;A$54,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11618,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25061952,K;A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11372,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062000,K;A$108,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11654,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062112,K;A$126,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11780,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062240,K;A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$11816,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062288,K;A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$8090,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062336,K;A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1808(SB),(F,H);A	112a,L;C(L)(F),F;C	88a,P;J	P,H,H;D	H,H;C	F,(L)(H);q	·_consts+1824(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$8138,F;J	P,F,I
A	m+0(FP),E
A$25062384,K;A$36,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1840(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+1856(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1872(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$9412,F;J	P,F,I
A	m+0(FP),E
A$25062464,K;A$176,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$9588,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062640,K;A$132,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	88a,F;J$8192,F,I
A	m+0(FP),E
A$25062784,K;A$144,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$8336,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25062928,K;A$132,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$8468,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25063072,K;A$748,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1888(SB),(F,H);A	112a,L;A(L)(F),F;C	88a,P;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1904(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1920(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$9240,F;J	P,F,I
A	m+0(FP),E
A$25063856,K;A$132,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$9372,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25064000,K;A$40,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+1936(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+1952(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+1968(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$12562,F;J	P,F,I
A	m+0(FP),E
A$25064080,K;A$132,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1984(SB),F;C	88a,H;J	H,F,F;D	F,F;A$667638587,L;A	112a,P;A	L,(P)(F);q	·_consts+1992(SB),(F,L);C(P)(F),F;J	H,L,L;D	L,L;C	F,(P)(L);q	·_consts+2008(SB),(F,L);A(P)(F),F;J	H,L,L;D	L,L;A	F,(P)(L);q	·_consts+2024(SB),(F,L);C(P)(F),F;J	H,L,L;D	L,L;C	F,(P)(L);q	·_consts+2040(SB),(F,L);AA(P)(F),F;J	H,L,L;D	L,L;AD	F,(P)(L);q	·_consts+2056(SB),(F,L);C(P)(F),F;J	H,L,L;D	L,L;C	F,(P)(L);q	·_consts+2072(SB),(F,L);AA(P)(F),F;J	H,L,L;D	L,L;AD	F,(P)(L);A$12726,F;J	H,F,I
A	m+0(FP),E
A$25064240,K;A$112,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$12838,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25064352,K;A$780,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$14058,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25065136,K;A$128,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$13618,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25067120,K;A$440,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$15170,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25067568,K;A$5304,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$20474,F;C	88a,H;J	H,F,I
A	m+0(FP),E
A$25072880,K;A$544,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+2088(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+2104(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2120(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2136(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2152(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2168(SB),(F,H);AA(L)(F),F;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+2184(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2200(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2216(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A	f,E;Q	a6;a5:J	P,E,F;A$12508,H;J	F,H,H;A	·_consts+2232(SB),T;J	T,E,T;D	T,T;AA(L)(T),T;A$12524,Y;J	F,Y,Y;D	Y,Y;AD	T,(L)(Y);A	·_consts+2240(SB),T;J	T,E,T;D	T,T;A(L)(T),T;A$12516,Y;J	F,Y,F;D	F,F;A	T,(L)(F);A	·_consts+2248(SB),F;J	F,E,F;D	F,F;A(L)(F),F;D	H,H;A	F,(L)(H);J$18,E,E;a6:R$54,E;k	a5;A$15014,F;J	P,F,I
A	m+0(FP),E
A$25065424,K;A$96,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+2256(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+2272(SB),(H,T);A(L)(H),H;J	P,T,T;D	T,T;A	H,(L)(T);A	·_consts+2288(SB),T;J	P,T,T;D	T,T;A	H,(L)(T);A	·_consts+2296(SB),H;J	P,H,H;D	H,H;AD	F,(L)(H);A$15120,F;J	P,F,I
A	m+0(FP),E
A$25065536,K;A$40,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+2304(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+2320(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);q	·_consts+2336(SB),(F,H);A(L)(F),F;J	P,H,H;D	H,H;A	F,(L)(H);A$21036,F;J	P,F,I
A	m+0(FP),E
A$25065616,K;A$204,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);q	·_consts+2352(SB),(F,H);A	112a,L;AA(L)(F),F;C	88a,P;J	P,H,H;D	H,H;AD	F,(L)(H);q	·_consts+2368(SB),(F,H);C(L)(F),F;J	P,H,H;D	H,H;C	F,(L)(H);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;C(L)(F),F;A$11912,H;J	F,H,I
A	m+0(FP),E
A$25060224,K;A$286,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,H;C(H)(F),F;A$12198,H;J	F,H,I
A	m+0(FP),E
A$25060224,K;A$286,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+1640(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,L;C(L)(F),F;A	·_consts+2384(SB),P;J	F,P,F;D	F,F;A$1,P;C	P,(L)(F);A	·_consts+2392(SB),F;J	H,F,F;D	F,F;C(L)(F),I;A	·_consts+1640(SB),F;J	H,F,F;D	F,F;C(L)(F),K
A	m+0(FP),E
A$21244,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	·_consts+2400(SB),F
C	l0+8(FP),H
J	H,F,F;D	F,F;A	112a,L;C(L)(F),F;U	F,a7;A	f,E;Q	a9;a7:
Z(c)
a8:J$4,E,E;a9:R$28,E;u	aa;J	H,E,F;J$220,F,F;D	F,F;C(L)(F),F;AI$1,F;u	a8;J	F<<2,H,F;J$396,F,F;D	F,F;C(L)(F),F;U	F,a8;C	E,80a;A	·_consts+1640(SB),P;J	H,P,H;D	H,H;C(L)(H),K;J$1416,F,I
A	m+0(FP),E
A$21244,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	80a,E
C	l0+8(FP),H
A	112a,L;Q	a8;aa:A	f,E;A$1416,I;Q	ac;ab:C	I,72a;C	E,76a;J$12,F,F;D	F,F;C(L)(F),F;A	·_consts+1640(SB),P;J	H,P,H;D	H,H;C(L)(H),K;J	I,F,I
A	m+0(FP),E
A$21244,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A$22668,F;C	72a,H;J	H,F,I;C	76a,F;J$1,F,E
C	l0+8(FP),H
A	112a,L;ac:A	·_consts+2408(SB),F;J	H,F,F;D	F,F;C(L)(F),F;J$16,F,P;D	P,P;X(L)(P),P;R	P,E;AY	ab;Q	a7

TEXT ·Fn27039(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$20,I,H;D	H,H;AA(F)(H),L;J$16,I,P;D	P,P;AM$8,L,$24,T;C(F)(P),Y;Af$2,G,W;A$-1,d;Q	a1;a0:AM$1,j,$31,j;V	d,G,l;J	l<<2,j,j;V$8,j,L;V$4,W,W;J$2,K,K;A	t,d;a1:D	K,j;AA(F)(j),j;AM$6,j,$10,j;Aq	j,T,j;D	j,l;J$1,d,t;AM$16,Y,$16,v;J	l>>1,W,z;V$4,z,z;R	z,v;AY	a0;V	l>>1,L,K;V	W,K,K;J$4,K,K;J$22,I,G;D	G,G;V	z<<16,Y,L;J$1,L,L;CLZW	K,T;AJ$31,T,T;A$15,Y;V	T,Y,Y;C	Y,Y;r$31,Y,Y;Af	Y,K,K;Af	Y,L,L;V$1,L,L;AD	K,(F)(H);AA(F)(G),K;J	K,T,K;V$15,K,K;AD	K,(F)(G);C	L,(F)(P);AD	K,K;AG$31,K,a2;C	t,52a;A E,8a;C I,16a;O ·gcasmFwdFn27036(SB);C	52a,t;a2:A	t,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn27172(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$4048,K,H;D	H,H;C(F)(H),H;D	H,H;C(F)(H),H;J$2,H,L;D	L,L;X(F)(L),L;N	L,a0;J$130,H,L;D	L,L;X(F)(L),L;N	L,a0;D	H,L;X(F)(L),L;A	L,P;R$255,P;u	a0;A	·_consts+2432(SB),T;J	I,T,T;D	T,T;C(F)(T),T;J$60,T,T;D	T,T;X(F)(T),T;U	T,a0;C	P,P;r$31,P,P;A$1,T;Af	P,T,P;A$2033663,T;AP	P,T;u	a0;A$3083263,T;AP	P,T;u	a0
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	H,88a;A	·_consts+2440(SB),H;J	K,H,H;D	H,H;C(F)(H),F;Ar$1,L,$8,H;J	H<<1,H,H;J	F,H,F;C	F,84a;A$12562,H;J	F,H,K;C	K,76a;J$8,G,I;C	I,92a;A$2,G;A E,8a;S(I,K),16a;C G,24a;O ·Fn27039(SB);C 32a,E
A	m+0(FP),F
A	32(F),H
C	l2+16(FP),L
J$32,L,L;D	L,L;X(H)(L),P;U	P,a2;A	·_consts+2448(SB),P;C	84a,T;J	T,P,P;D	P,P;AA(H)(P),P;AM$4,P,$28,Y;J$4,Y,Y;C	76a,K;A	f,I;Q	a9;a0:J$79,H,E;D	E,E;n	f,(F)(E);a1:
Z(c)
a2:C	88a,P;J$79,P,T;D	T,T;n	E,(H)(T);AP$255,E;u	a1;A	L,96a;A	·_consts+2440(SB),L
C	l1+12(FP),P
J	P,L,L;D	L,L;C(H)(L),H;C	H,80a;A$12694,L;J	H,L,K;C	K,72a;A	F,E;C	92a,I;A$5,G;A E,8a;S(I,K),16a;C G,24a;O ·Fn27039(SB);C 32a,E
A	m+0(FP),F
A	32(F),F;A	96a,H;X(F)(H),H;U	H,a3;A	·_consts+2456(SB),I;C	80a,G;J	G,I,I;D	I,I;AA(F)(I),I;AM$4,I,$28,H;J$5,H,H;C	72a,K;A	f,L;Q	a5;a3:C	88a,I;J$78,I,I;D	I,I;n	E,(F)(I)
Z(c)
a4:J$1,L,L;J$2,K,K;a5:D	K,P;AA(F)(P),T;n	E,Y;R	Y,L;AQ	a6;A$32768,Y;V	T,Y,W;C	W,W;C	H,d;r$31,d,d;ASR	d,W,W;J	W,T,T;Q	a7;a6:D	T,Y;C	H,W;r$31,W,W;Am	W,Y,Y;V	Y,T,T;A$32768,Y;a7:AD	T,(F)(P);R$3,L;k	a4;A	·_consts+2456(SB),K;J	G,K,K;D	K,K;AA(F)(K),G;R$32,I;AF	LO,I;J	I,G,I;AD	I,(F)(K);Q	a3;a8:J$1,I,I;J$2,K,K;a9:D	K,W;AA(H)(W),d;n	E,j;R	j,I;AQ	aa;A$32768,j;V	d,j,l;C	l,l;C	Y,t;r$31,t,t;ASR	t,l,l;J	l,d,d;Q	ab;aa:D	d,j;C	Y,l;r$31,l,l;Am	l,j,j;V	j,d,d;A$32768,j;ab:AD	d,(H)(W);N	I,a8;A	·_consts+2448(SB),Y;J	T,Y,T;D	T,T;AA(H)(T),Y;R$32,P;AF	LO,P;J	P,Y,P;AD	P,(H)(T);Q	a2

TEXT ·Fn27182(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
n(E),AR;U	F,a0;A	32(E),E;A	F,H;A	G,L;A	I,P;A	f,T;Q	a2;a0:
Z(c)
a1:D	I,W;AD	Y,(E)(W);V$1,G,G;J$2,I,I;a2:U	G,a0;R	T,H;AT	a3;J	F<<1,P,Y;D	Y,Y;AA(E)(Y),Y;Q	a4;a3:J	T<<1,K,Y;D	Y,Y;AA(E)(Y),Y;R	F,L;AW	a5;J	F<<1,P,W;D	W,W;AA(E)(W),W;r$65535,Y,d;R	d,W;AB	a5;A	W,Y;a4:J$1,F,F;Q	a1;a5:J$1,T,T;Q	a1

TEXT ·Fn27204(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$28,I,H;D	H,H;AA(F)(H),H;J$24,I,L;D	L,L;AM$8,H,$24,P;C(F)(L),L;Af$2,G,T;A	K,Y;A$-1,W;Q	a1;a0:AM$1,d,$31,d;V	W,G,j;J	j<<2,d,d;V$8,d,H;V$4,T,T;J$2,K,K;A	l,W;a1:D	K,d;AA(F)(d),d;AM$6,d,$10,d;Aq	d,P,d;D	d,j;J$1,W,l;AM$16,L,$16,t;J	j>>1,T,v;V$4,v,v;R	v,t;AY	a0
A	E,m+0(FP)
C	I,l0+8(FP)
C	Y,68a
C	G,l2+16(FP)
C	l,64a;J$8,I,I;V	v<<16,L,K;V	j>>1,H,F;V	T,F,F;J$4,F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn27038(SB)
A	m+0(FP),F
A	32(F),F
C	l0+8(FP),H
J$32,H,H;D	H,H;X(F)(H),H;U	H,a2;C	68a,K
C	l2+16(FP),I
J	I<<1,K,G;D	G,G;AA(F)(G),H;D	H,L;R$3,I;AF	HI,P;J	L>>4,P,L;J$4,L,L;C	64a,E;A	f,P;Q	a4;a2:C	64a,E
C E,r0+24(FP)
Z(c)
a3:J$2,K,K;a4:D	K,T;AA(F)(T),Y;n	E,W;R	W,P;AQ	a5;A$32768,W;V	Y,W,d;C	d,d;C	L,j;r$31,j,j;ASR	j,d,d;J	Y,d,Y;Q	a6;a5:D	Y,W;C	L,d;r$31,d,d;Am	d,W,W;V	W,Y,Y;A$32768,W;a6:AD	Y,(F)(T);J$1,P,P;V$1,I,T;R	P,T;k	a3;AA(F)(G),I;R$32,H;AF	LO,K;J	I,K,I;AD	I,(F)(G);Q	a2

TEXT ·Fn27271(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;A	F,80a;C	80(E),F;C	F,72a;V$592,F,H;C	H,80(E);V$588,F,F;C	F,76a;J$1076,I,K;A	F,I;A$588,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB)
C	l1+12(FP),F
D	F,F;A	80a,H;C(H)(F),F;C	72a,L;V$508,L,P;D	P,P;C	F,(H)(P);r$-2,F,P;R$10,P;k	a0;V$428,L,G;D	G,G;A$42949672962,P;A	P,(H)(G);V$444,L,G;D	G,G;A$1,P;C	P,(H)(G);V$12,L,G;D	G,G;A$2,T;C	T,(H)(G);V$395,L,G;D	G,G;A$6,T;n	T,(H)(G);V$400,L,G;D	G,G;C	P,(H)(G);V$464,L,G;D	G,G;A$3,T;C	T,(H)(G);V$488,L,G;D	G,G;C	P,(H)(G);V$572,L,G;D	G,G;A$7,T;C	T,(H)(G);R$10,F;k	a0;V$568,L,G;D	G,G;C	P,(H)(G);a0:
A	m+0(FP),E
C	l0+8(FP),I
C	76a,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn27249(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a1;A	f,E
C E,r0+16(FP)
Z(c)
a1:C	72a,I;C	I,80(G)
C E,r0+16(FP)
Z(c)

TEXT ·Fn2778(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),H;C	H,64a;V$32,H,L;C	L,68a;C	L,80(E);V$4,H,K;A$1,G;A	G,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn2785(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,ba;N	E,ak;A	32(H),G;A	·_consts+192(SB),F;C(G)(F),F;N	F,aj
C	l0+8(FP),F
J$8,F,L;D	L,L;X(G)(L),L;R$10,L;k	a0;D	F,F;C(G)(F),F;J$16,F,P;D	P,P;X(G)(P),L;J$8,F,I;Q	a1;a0:A	F,I;a1:r$255,L,F;V$2,F,F;C	F,F;s$17,F;AL	ah;A$·Fn2778_jt184(SB),E;D F,AR;A(E)(AR<<3),AR;Q(AR);g$0xD299A6BB;g$0xF2ACD49B;g$0xF2DCFEFB;Q a2;g$0xD296E25B;g$0xF2ACD43B;g$0xF2CC7EFB;Q a3;g$0xD283FF7B;g$0xF2ACD55B;g$0xF2CDFEFB;Q a4;g$0xD282149B;g$0xF2ACD4FB;g$0xF2DDFEFB;Q a5;g$0xD291FB3B;g$0xF2ACD31B;g$0xF2DCFEFB;Q a6;g$0xD293447B;g$0xF2ACD3DB;g$0xF2DB7EFB;Q a7;g$0xD296729B;g$0xF2ACD37B;g$0xF2CE7EFB;Q a8;g$0xD29674BB;g$0xF2AC2C5B;g$0xF2D71EFB;Q a9;g$0xD29A4A7B;g$0xF2AC2D1B;g$0xF2D71EFB;Q ae;g$0xD28BE41B;g$0xF2AC2B5B;g$0xF2D71EFB;Q aa;g$0xD29EC1DB;g$0xF2AC2D7B;g$0xF2C89EFB;Q ab;g$0xD2872FBB;g$0xF2AC2DDB;g$0xF2C99EFB;Q ac;g$0xD297861B;g$0xF2AC2CBB;g$0xF2C69EFB;Q ad;g$0xD29B92DB;g$0xF2AC291B;g$0xF2C71EFB;Q af;g$0xD280E3BB;g$0xF2AC299B;g$0xF2D91EFB;Q ag;a2:A$8905609,E;Q	ai;a3:A$8879606,E;Q	ai;a4:A$8482294,E;Q	ai;a5:A$8524692,E;Q	ai;a6:A$8850815,E;Q	ai;a7:A$8423666,E;Q	ai;a8:D	I,F;C(G)(F),F;J$16,F,F;D	F,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;J$20,F,F;A	F,E;Q	ai;a9:A$8987399,E;Q	ai;aa:A$8952984,E;Q	ai;ab:A$8952703,E;Q	ai;ac:A$9017202,E;Q	ai;ad:A$9023364,E;Q	ai;ae:O Hp4(SB);Q	bc;af:A$8787396,E;Q	ai;ag:A$8524527,E;Q	ai;ah:A$8793884,E;ai:C	64a,F;V$16,F,L;D	L,L;C	E,(G)(L);V$16,F,K;A	H,E;A$8752148,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;N	F,ba;C	64a,F;A	G,H;A$1,I;Q	b9;aj:C	64a,F;A$1,I;Q	b9;ak:C	64a,L;V$8,L,K;A	H,E
C	l1+12(FP),I
A$2,G;A$1,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn2785(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,ba;A	32(H),G;N	E,b5;A	·_consts+192(SB),F;C(G)(F),F;N	F,b4
C	l1+12(FP),F
J$8,F,L;D	L,L;X(G)(L),L;R$10,L;k	al;D	F,F;C(G)(F),F;J$16,F,P;D	P,P;X(G)(P),L;J$8,F,K;Q	am;al:A	F,K;am:r$255,L,F;V$2,F,F;C	F,F;s$17,F;AL	b2;A$·Fn2778_jt632(SB),E;D F,AR;A(E)(AR<<3),AR;Q(AR);g$0xD2886BBB;g$0xF2A9233B;g$0xF2CE669B;Q an;g$0xD291EAFB;g$0xF2A923DB;g$0xF2DEE69B;Q ao;g$0xD2897D1B;g$0xF2A9239B;g$0xF2DDE69B;Q ap;g$0xD2853CBB;g$0xF2A91EDB;g$0xF2CCE69B;Q aq;g$0xD29DA85B;g$0xF2A91E7B;g$0xF2CC669B;Q ar;g$0xD283B9DB;g$0xF2A8A77B;g$0xF2D8069B;Q as;g$0xD282709B;g$0xF2A8A6BB;g$0xF2D9869B;Q at;g$0xD291B59B;g$0xF2A8A53B;g$0xF2C7069B;Q au;g$0xD28C3E3B;g$0xF2AF42FB;g$0xF2D2269B;Q az;g$0xD29479FB;g$0xF2A8A59B;g$0xF2D7869B;Q av;g$0xD29CB0DB;g$0xF2A8AA3B;g$0xF2D8069B;Q aw;g$0xD28CADFB;g$0xF2AF43BB;g$0xF2D0269B;Q ax;g$0xD289101B;g$0xF2AF435B;g$0xF2DF269B;Q ay;g$0xD285835B;g$0xF2AF42BB;g$0xF2D2269B;Q b0;g$0xD282BEFB;g$0xF2AF425B;g$0xF2C1A69B;Q b1;an:A$8905609,E;Q	b3;ao:A$8879606,E;Q	b3;ap:A$8482294,E;Q	b3;aq:A$8524692,E;Q	b3;ar:A$8850815,E;Q	b3;as:A$8423666,E;Q	b3;at:D	K,F;C(G)(F),F;J$16,F,F;D	F,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;J$20,F,F;A	F,E;Q	b3;au:A$8987399,E;Q	b3;av:A$8952984,E;Q	b3;aw:A$8952703,E;Q	b3;ax:A$9017202,E;Q	b3;ay:A$9023364,E;Q	b3;az:O Hp4(SB);Q	bb;b0:A$8787396,E;Q	b3;b1:A$8524527,E;Q	b3;b2:A$8793884,E;b3:C	68a,K;D	K,F;C	E,(G)(F);A	H,E;A$8752148,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;N	F,ba;C	64a,F;A	G,H;A$1,I;Q	b9;b4:C	64a,F;A$1,I;Q	b9;b5:C	64a,F;V$4,F,L;D	L,L;C(G)(L),I;V$8,F,L;D	L,L;C(G)(L),K;J$8,I,L;D	L,L;C(G)(L),L;J$8,K,P;D	P,P;C(G)(P),G;R	L,G;u	b6;R$1,L;A$-1,I;A$1,K;w	EQ,I,K,I;Q	b8;b6:R$1,L;k	b7;A	H,E;A	I,G;A	K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn31599(SB);C 24a,E;C	64a,F
A	m+0(FP),H
A	E,I;Q	b8;b7:A	H,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn31599(SB);C 24a,E;C	64a,F
A	m+0(FP),H
A	E,I;b8:R$0,I;AF	GT,I;AF	LT,K;V	K,I,I;b9:C	F,80(H);A	I,E
C E,r0+16(FP)
Z(c)
ba:A	f,E
C E,r0+16(FP)
Z(c)
bb:Q	bb;bc:Q	bc

TEXT ·Fn28498(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),P;Af$2,H,T;J	I,I,I;A	f,E;A	f,Y;Q	a1;a0:J	H<<2,G,G;J	H<<2,F,F;J	K<<1,W,I;J$1,E,E;a1:R	E,L;u	a4;A	I,W;A	f,d;Q	a3;a2:J	G,d,j;D	j,j;C(P)(j),j;J	F,d,l;D	l,l;C(P)(l),l;D	I,t;AA(P)(t),t;MSUBW	l,j,t,j;C	j,l;AJ	l->31,j,j;V	l->31,j,j;J$2048,j,j;D	j,j;J	j>>12,Y,Y;J$4,d,d;J$2,I,I;a3:R	T,d;k	a2;Q	a0;a4:A	Y,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn28575(SB),$16-40
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),P;J	G,G,G;J	I,I,I;R$0,L;w	GT,L,f,L;R$0,H;w	GT,H,f,H;A	f,E;A	f,T;Q	a1;a0:J	F<<1,G,G;J	K<<1,I,I;J$1,E,E;A	Y,H;a1:R	L,E;u	a4;A	H,Y;A	f,W;Q	a3;a2:J	W,I,d;D	d,d;AA(P)(d),d;J	G,W,j;D	j,j;AA(P)(j),j;V	j,d,d;Aq	d,d,d;D	d,d;J	d,T,T;V$1,H,H;J$2,W,W;a3:N	H,a2;Q	a0;a4:A	T,E
A E,r0+32(FP)
Z(c)

TEXT ·Fn29202(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),P;R$0,L;w	GT,L,f,L;R$0,H;w	GT,H,f,H;A	f,E;A	f,T;Q	a1;a0:J	K<<1,Y,I;J	F<<1,W,G;J$1,E,E;A	d,H;a1:R	L,E;u	a4;A	I,Y;A	G,W;A	H,d;Q	a3;a2:D	G,j;AA(P)(j),j;D	I,l;AA(P)(l),l;V	l,j,j;C	j,l;AJ	l->31,j,j;V	l->31,j,j;J	T,j,T;J$2,G,G;J$2,I,I;V$1,H,H;a3:N	H,a2;Q	a0;a4:A	T,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn29524(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
AH l2+16(FP),F0
A	32(E),G;R$8,I;k	a0;A$25073424,E;Q	a2;a0:R$10,I;k	a1;A$25073936,E;Q	a2;a1:R$12,I;k	a6;A$25074448,E;a2:R$0,K;AW	a3;A	K,F;Q	a4;a3:A	K,F;A	f,K;a4:R$255,K;Al	a5;A$255,K;a5:J	K<<1,E,K;D	K,K;AA(G)(K),K;Q	a7;a6:A	K,F;A$65535,K;a7:AD	K,K;SCVTFWD	K,F1;FSQRTD	F0,F0;FDIVD	F0,F1,F0;FRINTND	F0,F0;As	F0,F0;u	a8;A	f,H;Q	ab;a8:AH	·gcf64_c1e0000000000000(SB),F1;As	F1,F0;AL	a9;A$-2147483648,H;Q	ab;a9:AH	·gcf64_41e0000000000000(SB),F1;As	F0,F1;AL	aa;A$2147483647,H;Q	ab;aa:FCVTZSDW	F0,H;ab:R	K,H;u	af;AQ	ad;R$0,F;AW	ac;R$8,I;A	F,E;Q	au;ac:A	F,E;Q	ah;ad:R$254,F;AT	ae;R$8,I;A	F,E;Q	aj;ae:A	F,E;Q	ah;af:A	f,E;ag:
C E,r0+24(FP)
Z(c)
ah:V	E,F,E;Q	ag;ai:R$8,I;A	P,F;aj:J$1,F,K;k	ak;A$25073424,L;Q	am;ak:R$10,I;k	al;A$25073936,L;Q	am;al:R$12,I;k	aq;A$25074448,L;am:R$0,K;AW	an;A	K,P;Q	ao;an:A	K,P;A	f,K;ao:R$255,K;Al	ap;A$255,K;ap:J	K<<1,L,K;D	K,K;AA(G)(K),K;Q	ar;aq:A	K,P;A$65535,K;ar:R$253,F;AT	as;AD	K,K;R	K,H;AT	ai;A	P,F;Q	ah;as:A	P,F;Q	ah;at:R$8,I;A	P,F;au:V$1,F,K;k	av;A$25073424,L;Q	ax;av:R$10,I;k	aw;A$25073936,L;Q	ax;aw:R$12,I;k	b1;A$25074448,L;ax:R$0,K;AW	ay;A	K,P;Q	az;ay:A	K,P;A	f,K;az:R$255,K;Al	b0;A$255,K;b0:J	K<<1,L,K;D	K,K;AA(G)(K),K;Q	b2;b1:A	K,P;A$65535,K;b2:R$2,F;AY	b3;AD	K,K;R	K,H;Al	at;A	P,F;Q	ah;b3:A	P,F;Q	ah

TEXT ·Fn29535(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
AH l1+16(FP),F0
AH l2+24(FP),F1
C l3+32(FP),K
A	32(E),E;A	·_consts+2464(SB),G;J	G,I,I;D	I,I;X(E)(I),I;AH	·gcf64_c02dffffde7210bf(SB),F2;As	F1,F2;BMI	a0;AH	·gcf64_c02dffffde7210bf(SB),F1;a0:AH	·gcf64_402fffffde7210bf(SB),F2;As	F2,F1;BMI	a1;AH	·gcf64_402fffffde7210bf(SB),F1;a1:AH$(15.5),F2;Ak	F1,F2,F1;Ak	F1,F1,F1;FRINTMD	F1,F2;As	F2,F2;u	a2;A	f,G;Q	a5;a2:AH	·gcf64_c1e0000000000000(SB),F3;As	F3,F2;AL	a3;A$-2147483648,G;Q	a5;a3:AH	·gcf64_41e0000000000000(SB),F3;As	F2,F3;AL	a4;A$2147483647,G;Q	a5;a4:FCVTZSDW	F2,G;a5:A	I,F;Ar$9,I,$8,I;J	F<<3,I,I;J	G<<3,I,I;q	·_consts+2472(SB),(F,H);J	F,I,F;V$8,F,F;D	F,F;AH(E)(F),F2;J	I,H,F;V$8,F,F;D	F,F;AH(E)(F),F3;q	·_consts+2488(SB),(F,H);J	F,I,F;V$8,F,F;D	F,F;AH(E)(F),F4;J	I,H,I;V$8,I,I;D	I,I;AH(E)(I),F5;D	K,I;J$8,K,K;D	K,K;SCVTFWD	G,F6;At	F6,F1,F1;AH$(0.5),F6;Ad	F1,F6,F6;At	F3,F2,F7;AH$(3.0),F8;Ad	F7,F8,F7;Ak	F4,F7,F7;At	F5,F7,F7;Ad	F1,F7,F7;AH$(4.0),F9;Ad	F3,F9,F10;Ak	F5,F5,F11;AH$(-5.0),F12;Ad	F2,F12,F13;Ak	F11,F13,F11;Ak	F11,F10,F10;At	F4,F10,F4;Ak	F7,F4,F4;Ad	F1,F4,F4;At	F5,F3,F3;Ak	F4,F3,F3;Ad	F3,F6,F3;Ak	F2,F3,F2;AH	F2,(E)(I);q	·_consts+2504(SB),(I,F);q	·_consts+2520(SB),(H,L);AH$(16.0),F2;As	F0,F2;A$520,P;w	MI,P,f,P;J	G<<3,P,G;J	I,G,I;V$8,I,I;D	I,I;AH(E)(I),F0;J	G,F,I;V$8,I,I;D	I,I;AH(E)(I),F2;J	H,G,I;V$8,I,I;D	I,I;AH(E)(I),F3;J	G,L,I;V$8,I,I;D	I,I;AH(E)(I),F4;At	F2,F0,F5;Ad	F8,F5,F5;Ak	F3,F5,F5;At	F4,F5,F5;Ad	F1,F5,F5;Ad	F9,F2,F7;Ak	F4,F4,F8;Ad	F0,F12,F9;Ak	F8,F9,F8;Ak	F8,F7,F7;At	F3,F7,F3;Ak	F5,F3,F3;Ad	F1,F3,F1;At	F4,F2,F2;Ak	F1,F2,F1;Ad	F6,F1,F1;Ak	F0,F1,F0;AH	F0,(E)(K)
Z(c)

TEXT ·Fn29597(SB),$112-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;C	80(E),L;V$16,L,P;C	P,80(E);A	·_consts+2536(SB),T;J	I,T,T;D	T,T;C(H)(T),T;R$10,T;u	a0;U	F,a1;R$11,T;u	a5;Q	a1;a0:N	F,a5;a1:A	·_consts+2544(SB),T;J	I,T,T;D	T,T;C(H)(T),T;R$3,T;k	a6;q	·_consts+2552(SB),(T,Y);J	T,I,T;D	T,T;X(H)(T),T;D	I,W;C(H)(W),W;J	Y,I,Y;D	Y,Y;X(H)(Y),Y;J	Y,W,Y;J$256,Y,Y;D	Y,Y;X(H)(Y),Y;r$254,Y,Y;A$253,W;AP	W,T;AF	EQ,T;R$2,Y;AF	EQ,Y;AC	Y,T,T;N	T,a6
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	L,64a;C	P,84a;q	·_consts+2568(SB),(T,Y);J	T,K,T;D	T,T;C(H)(T),T;D	T,T;C(H)(T),T;D	T,T;X(H)(T),T;J	Y,T,Y;D	Y,Y;X(H)(Y),F;q	·_consts+2584(SB),(Y,W);J	Y,T,T;D	T,T;X(H)(T),T;J	W,K,Y;D	Y,Y;C(H)(Y),Y;J$140,Y,Y;D	Y,Y;X(H)(Y),Y;V$8,L,W;C	W,72a;C	F,80a;C	T,76a;AG$3,Y,a2;A	·_consts+2600(SB),L;J	K,L,L;D	L,L;C(H)(L),L;C	L,88a;J$252,K,L;D	L,L;C(H)(L),L;J$268,K,P;D	P,P;C(H)(P),K;J	L,L,I;A	T,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn28199(SB);A 32a,E
A	m+0(FP),H
A	32(H),L
C	l1+12(FP),P
J$24,P,T;D	T,T;J$40,P,P;D	P,P;C	88a,Y;J	Y,Y,Y;V$16,Y,Y;C	Y,68a;C	Y,Y;r$31,Y,Y;A$1,W;Af	Y,W,Y;C	Y,92a;C	84a,Y;D	Y,Y;A	Y,96a;A	E,(L)(Y);C(L)(T),T;C(L)(P),K;J	T,T,I;A	H,E;C	76a,G;C	80a,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn28199(SB);A 32a,E
A	m+0(FP),H
A	32(H),L;C	72a,P;D	P,T;A	E,(L)(T);A	96a,Y;A(L)(Y),W;C	92a,d;AM$1,d,$31,d;J	d,W,W;C	68a,j;D	j,j;ASR	j,W,W;A	W,(L)(Y);A(L)(T),T;J	d,T,T;ASR	j,T,T;Q	a3;a2:J$252,K,L;D	L,L;C(H)(L),I;J$268,K,L;D	L,L;C(H)(L),K;A	T,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn28198(SB);A 32a,E
A	m+0(FP),H
A	32(H),L;C	84a,P;D	P,P;A	E,(L)(P)
C	l1+12(FP),P
J$24,P,T;D	T,T;C(L)(T),I;J$40,P,P;D	P,P;C(L)(P),K;A	H,E;C	76a,G;C	80a,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn28198(SB);A 32a,E
A	m+0(FP),H
A	32(H),L;C	72a,P;A	E,T;a3:D	P,E;A	T,(L)(E);C	64a,E;V$8,E,I;D	I,I;A(L)(I),I;C	84a,K;D	K,K;A(L)(K),K;s	I,K;Al	a4;A	E,L;A	H,E;Q	a6;a4:
C	l2+16(FP),G
D	G,G;A(L)(G),F;V	K,I,I;J	I<<7,F,I;A	I,(L)(G);A	E,L;A	H,E;Q	a6;a5:D	G,I;A(H)(I),K;J	K->3,K,K;A	K,(H)(I);a6:C	L,80(E)
Z(c)

TEXT ·Fn29606(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
V$17,K,F;r$255,F,F;A	32(E),H;R$7,F;AZ	a2;r$7,G,F;R$16,K;u	a1;J	F<<3,I,F;A	·_consts+2624(SB),L;J	F,L,F;D	F,F;C(H)(F),F;R$15,K;k	a0;r$8,G,K;J	K,I,I;A	·_consts+2632(SB),K;J	I,K,I;D	I,I;C(H)(I),I;J	F,I,E
C E,r0+24(FP)
Z(c)
a0:AM$1,G,$31,L;r$120,L,L;J	I,L,L;q	·_consts+2640(SB),(P,T);r$8,G,G;J	G,I,I;J	I,T,I;D	I,I;C(H)(I),I;J	F,I,I;R$13,K;AF	NE,K;J	K<<2,L,K;J	K,P,K;D	K,K;C(H)(K),K;J	K,I,E
C E,r0+24(FP)
Z(c)
a1:J	F<<3,I,I;A	·_consts+2616(SB),K;J	I,K,I;D	I,I;C(H)(I),E
C E,r0+24(FP)
Z(c)
a2:J	G<<5,I,I;J	F<<2,I,I;A	·_consts+2608(SB),K;J	I,K,I;D	I,I;C(H)(I),E
C E,r0+24(FP)
Z(c)

TEXT ·Fn29707(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;J$4,I,H;D	H,H;A$4098,L;AD	L,(F)(H);D	I,H;C	f,(F)(H);A$8,K;Q	a1;a0:J	I,K,H;D	H,H;n	f,(F)(H);J$80,K,K;a1:A$8408,H;R	H,K;k	a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	F,80a;J	H,I,H;A	f,K;Q	a3;a2:J$80,K,K;J$4,H,H;a3:R$3840,K;u	a5;D	H,L;C(F)(L),L;N	L,a4;A$200,T;Q	a2;a4:J	K,I,P;J$64,P,T;D	T,T;C(F)(T),T;J$60,P,P;D	P,P;C(F)(P),P;Aq	T,P,P;A$200,T;Aq	P,T,G;U	G,a2;C	H,72a;C	K,76a;A	L,I;A	f,K;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
C	l0+8(FP),I
C	76a,K;A	80a,F;C	72a,H;A$200,T;Q	a2;a5:
Z(c)

TEXT ·Fn29828(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	a7;a0:A	32(E),L;V$32,H,H;C	H,80(E);J$104,I,H;D	H,H;C(L)(H),P;U	P,a3;R$0,G;AW	a3
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	H,80a;J$16,K,P;D	P,P;J$36,K,T;D	T,T;C(L)(P),P;C	P,68a;C(L)(T),T;C	T,72a;Q	a2;a1:A	32(F),L;A	F,E
C	l0+8(FP),I
C	72a,T;A	H,G;A	80a,H;a2:C	G,76a;J$16,I,P;D	P,P;C(L)(P),P;J$8,I,Y;D	Y,Y;C(L)(Y),Y;J$60,T,W;D	W,W;C(L)(W),W;C(L)(H),H;D	I,d;C(L)(d),F;V	W,Y,L;J	P,L,K;V	Y,W,L;Au	F,H,L,G;A	T,I;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn30187(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),F
C	l1+12(FP),I
J$52,I,H;D	H,H;C(F)(H),F;q	56(E),(H,L);s	L,F;AB	a6;J	F<<4,H,F;q(F),(F,y);A	Ty5(SB),H;s	H,F;k	a5;A(y),F
C	l2+16(FP),H
C	68a,L;J	L,H,H;C	76a,G;V	G,H,K;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a4;C	76a,H;V	E,H,H;R$0,H;AT	a1;A	F,E;a3:C	80(E),I;J$32,I,I;C	I,80(E);A	f,E
C E,r0+24(FP)
Z(c)
a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn29912(SB),$16-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),E;V$25,I,K;D	K,K;X(E)(K),K;V$26,I,G;D	G,G;X(E)(G),G;V$27,I,F;D	F,F;X(E)(F),F;V$28,I,H;D	H,H;X(E)(H),H;V$29,I,L;D	L,L;X(E)(L),L;V$30,I,P;D	P,P;X(E)(P),P;V$32,I,T;D	T,T;X(E)(T),T;V$31,I,Y;D	Y,Y;X(E)(Y),Y;J	Y,T,T;J	P,T,P;J	L,P,L;J	H,L,H;J	F,H,F;J	G,F,G;J	G,K,K;J$4,K,K;r$65528,K,K;J$224,I,G;D	G,G;J$192,I,F;D	F,F;J$160,I,H;D	H,H;J$128,I,L;D	L,L;J$96,I,P;D	P,P;J$64,I,T;D	T,T;J$32,I,Y;D	Y,Y;D	I,I;AM$3,K,$29,K;A$72340172838076673,W;MUL	W,K,K;A	K,(E)(G);A	K,(E)(F);A	K,(E)(H);A	K,(E)(L);A	K,(E)(P);A	K,(E)(T);A	K,(E)(Y);A	K,(E)(I)
Z(c)

TEXT ·Fn30008(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$12,I,G;D	G,G;J$8,I,F;D	F,F;C(K)(F),F;C(K)(G),G;R$0,F;AT	a0;A$5,E;Q	a9;a0:R$0,G;AT	a1;A$5,E;Q	a9;a1:C	G,64a;C	F,68a;J$4,I,H;D	H,H;C(K)(H),H;U	H,a2;R$4,H;k	a8;a2:
A	E,m+0(FP)
C	I,l0+8(FP)
J$52,I,G;D	G,G;A	G,80a;J$160,I,G;D	G,G;A	G,72a;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	80a,G;A	f,(K)(G);A	72a,F;C	f,(K)(F);C	64a,H;C	68a,L;SMULL	L,H,H;J$31,H,H;Af$2,H,P;A$2147418112,T;UDIV	H,T,T;A$4294967295,Y;s	Y,P;AZ	a3;A	f,E;Q	a5;a3:s$4,T;AB	a4;A	f,E;Q	a5;a4:Af$2,H,I;A E,8a;C I,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),K;A	80a,G;A	72a,F;C	68a,L;a5:N	E,a7
C	l0+8(FP),I
J$92,I,I;D	I,I;C(K)(I),G;N	G,a6;A$1,G;C	G,(K)(I);a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:
C	l0+8(FP),I
J$56,I,I;D	I,I;C	L,(K)(I);C	E,(K)(F);J$31,E,I;r$-32,I,I;C	I,(K)(G);A$1,E
C E,r0+16(FP)
Z(c)
a8:A$4,E;a9:J$92,I,I;D	I,I;C(K)(I),G;N	G,aa;C	E,(K)(I);aa:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn30185(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;D	F,F;D	G,G;C(H)(F),L;C(H)(G),P;R$0,K;AW	a0;N	P,a0;SMULL	I,L,T;D	K,Y;J	Y,T,T;V$1,T,T;UDIV	Y,T,P;a0:R$0,I;AW	a1;N	L,a1;SMULL	K,P,K;D	I,I;J	I,K,K;V$1,K,K;UDIV	I,K,L;a1:A$1073741824,I;V	I,P,K;A$1073741823,T;AI	T,K;AB	a2;A	f,I;Q	a4;a2:V	I,L,I;AI	T,I;AY	a3;C	P,(H)(G);C	L,(H)(F);a3:AF	HS,I;a4:A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn30346(SB),$48-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	a8;a0:A	32(E),F;V$32,G,G;C	G,80(E);J$332,I,G;D	G,G;J$364,I,H;D	H,H;C(F)(H),H;J$16,H,H;D	H,H;C(F)(H),H;q	56(E),(L,P);C(F)(G),G;s	P,H;AB	a7;J	H<<4,L,F;q(F),(F,y);A	Ty7(SB),H;s	H,F;k	a6
A	E,m+0(FP)
C	I,l0+8(FP)
C	G,36a;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),E;C	36a,I;J$32,I,G;D	G,G;C(E)(G),F;N	F,a1;A$2,F;C	F,(E)(G)
C	l0+8(FP),G
J$184,G,G;D	G,G;C(E)(G),G;N	G,a4;J$44,I,G;D	G,G;C(E)(G),F;J$1,F,F;C	F,(E)(G);Q	a4;a1:R$1,F;k	a2;A$2,F;C	F,(E)(G);Q	a4;a2:R$2,F;k	a4
C	l0+8(FP),F
J$184,F,F;D	F,F;C(E)(F),F;U	F,a3;A$1,F;C	F,(E)(G);a3:J$44,I,G;D	G,G;C(E)(G),F;J$1,F,F;C	F,(E)(G);a4:J$36,I,I;D	I,I;C(E)(I),G;J$1,G,G;C	G,(E)(I);C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a5:
Z(c)
a6:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:AS$0;Q	a8

TEXT ·Fn3035(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	G,64a;V$48,G,G;C	G,68a;C	G,80(E);A$9257369,I;A$10,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11941(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;C	E,60a;A	G,E;A$9247308,I;A$13,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11941(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;C	E,56a;A	G,E;A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),I;N	I,a0;A	32(E),G;C	64a,F;V$12,F,H;D	H,H;A$9066992,L;C	L,(G)(H);V$16,F,H;D	H,H;A$8466208,L;C	L,(G)(H);V$16,F,K;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G;C	60a,F;D	F,F;C(G)(F),F;C	64a,H;V$32,H,L;D	L,L;A$8727565,P;C	P,(G)(L);V$28,H,L;D	L,L;J$20,F,F;C	F,(G)(L);V$32,H,K;A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G;C	56a,F;D	F,F;C(G)(F),F;C	68a,K;D	K,H;A$8740890,L;C	L,(G)(H);C	64a,H;V$44,H,H;D	H,H;J$20,F,F;C	F,(G)(H);A$2,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),E
C	40(E),I;N	I,a0
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn11006(SB)
A	m+0(FP),K
C	40(K),G;U	G,a1;a0:
Z(c)
a1:C	64a,E;C	E,80(K)
Z(c)

TEXT ·Fn30377(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C	80(E),L;C	96(E),P;V	P,L,P;R$65536,P;AQ	a0;O Hp4(SB);Q	a7;a0:A	32(E),P;V$32,L,L;C	L,80(E);J$60,I,L;D	L,L;C(P)(L),T;R$0,T;AW	a1
A	E,m+0(FP)
C	I,l0+8(FP)
C	G,l2+16(FP)
C	H,l4+24(FP)
A	L,64a;J$356,I,T;D	T,T;C(P)(T),T;J$68,I,Y;D	Y,Y;C(P)(Y),Y;J$28,T,T;A	f,W;Q	a3;a1:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a2:C	56a,d;J$4,d,K;C	52a,d;J$4,d,F;C	60a,d;J$84,d,Y;C	48a,d;J$4,d,T
C	l0+8(FP),I
C	l2+16(FP),G
A	H,P;A	L,W
C	l4+24(FP),H
A	64a,L;a3:D	K,d;D	F,j;J$12,Y,l;D	l,l;D	T,t;C(P)(t),t;q	56(E),(v,z);C(P)(d),d;C(P)(j),j;C(P)(l),P;s	z,t;AB	a6;J	t<<4,v,l;q(l),(l,y);A	Ty11(SB),t;s	t,l;k	a5;C	K,56a;C	F,52a;C	Y,60a;C	T,48a;C	W,44a;A(y),L;J	G<<2,d,G;Aq	H,P,H;J	H<<2,j,F;A	Y,K;O(L)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H;C	44a,L;J$1,L,L;A	64a,P;C(H)(P),T;R	L,T;AT	a2;Q	a1;a4:
Z(c)
a5:A	l,E;A	t,I;A	Ty1(SB),K;O	Tsig(SB);a6:A	z,E;O	Tbnd(SB);a7:Q	a7

TEXT ·Fn30711(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$364,I,H;D	H,H;J$200,I,L;D	L,L;C(F)(H),H;C	H,76a;C(F)(L),P;U	P,a1;J$76,H,P;D	P,P;C(F)(P),T;N	T,a0
C	K,l1+12(FP)
A	L,96a;A	P,88a;J$80,H,G;D	G,G;A	G,80a;C(F)(G),K;A E,8a;S(I,K),16a;O ·gcasmFwdFn30714(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),F;A	80a,H;C(F)(H),L;J$1,L,L;r$7,L,L;C	L,(F)(H);A	96a,H;C(F)(H),T
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,H;A	88a,P;a0:V$1,T,L;C	L,(F)(P);a1:J$272,I,L;D	L,L;C(F)(L),P;R$0,P;AW	a2;A	L,96a;J$328,I,P;D	P,P;C(F)(P),P;C	P,64a;A	f,G;Q	a4;a2:A$1,E
C E,r0+16(FP)
Z(c)
a3:C	72a,T;J$4,T,K
C	l0+8(FP),I
C	64a,P;A	H,G;C	76a,H;a4:C	K,72a;C	G,68a;D	K,L;C(F)(L),L;D	L,L;AD(F)(L),F;J$212,H,K;D	F,F;r$31,P,H;Am	H,F,F;r$1,F,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn30715(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F;C	68a,H;J$1,H,H;A	96a,L;C(F)(L),P;R	H,P;AT	a3;Q	a2;a5:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn30744(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ae;a0:A	32(E),F;V$16,G,H;C	H,80(E);V$8,G,H;D	H,H;C	I,(F)(H);J$20,K,H;D	H,H;J$12,K,L;D	L,L;C(F)(L),L;q	56(E),(P,T);C(F)(H),F;s	T,L;AB	ad;J	L<<4,P,H;q(H),(H,y);A	Ty6(SB),I;s	I,H;k	ac
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,40a;C	F,48a;A(y),K;V$8,G,I;C	I,52a;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a8;A	32(K),G
C	l1+12(FP),F
J$4,F,H;D	H,H;A	H,56a;C(G)(H),L;N	L,a1;C	E,36a;A	G,64a;C	L,32a;O ·gcasmH259(SB);C	36a,E
A	m+0(FP),K
A	64a,G
C	l1+12(FP),F
A	56a,H;C	32a,L;a1:U	L,ab;UDIVW	L,E,P;MSUBW	L,E,P,L;C	48a,P;J	L<<2,P,L;D	L,T;C(G)(T),T;U	T,a7;Q	a3;a2:A	G,K;A	L,P;A	F,G;A	H,L
C	l1+12(FP),F
A	56a,H;a3:J$16,F,Y;D	Y,Y;C(G)(Y),G;q	56(K),(Y,W);s	W,G;AB	aa;J	G<<4,Y,G;q(G),(E,y);A	Ty10(SB),I;s	I,E;k	a9;C	L,44a;A(y),G;A	K,E;A	T,I;C	52a,K;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a8;A	32(G),F;N	E,a6;C	44a,H;V$4,H,H;C	48a,L;R	H,L;AZ	a4;A	56a,P;C(F)(P),T;J	T<<2,L,T;V$4,T,H;Q	a5;a4:A	56a,P;a5:D	H,T;C(F)(T),T;N	T,a2;A	G,K;A	F,G;A	H,L;Q	a7;a6:A	G,K;A	F,G;C	44a,L;a7:D	L,I;C(G)(I),I;C	40a,G;C	G,80(K);J$4,I,K;R$0,I;w	NE,K,f,E
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:O	Tdiv(SB);ac:A	H,E;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:AS$0;Q	ae

TEXT ·Fn30801(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	a8;a0:A	32(E),L;V$32,H,H;C	H,80(E);J$4,I,H;D	H,H;C(L)(H),H;J$8,I,P;D	P,P;C(L)(P),T;R	H,T;AB	a4
A	E,m+0(FP)
C	G,l2+16(FP)
A	P,72a;C	T,64a;J$20,I,Y;D	Y,Y;C(L)(Y),Y;U	Y,a2;q	56(E),(H,L);s	L,Y;AB	a7;J	Y<<4,H,H;q(H),(H,y);A	Ty0(SB),L;s	L,H;k	a6;A(y),H;A	G,F;A	K,G;A	T,K;O(H)
A	m+0(FP),H
C	40(H),L;N	L,a1;A	32(H),L
C	l2+16(FP),G
A	72a,P;C	64a,T;A	E,F;A	H,E;Q	a3;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:V	T,H,F;R	F,G;w	HI,F,G,F;U	G,a3;U	F,a3;A	L,80a;C	F,68a;D	I,H;C(L)(H),H;J	T,H,H;A	K,I;A	H,K;A	F,G;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB)
A	m+0(FP),E
C	l2+16(FP),G
A	72a,P;C	64a,T;C	68a,F;A	80a,L;a3:J	T,F,I;C	I,(L)(P);R	F,G;A$85,I;w	HI,I,f,I;Q	a5;a4:A$85,I;a5:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a6:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn30827(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	a9;a0:A	32(E),L;V$16,H,P;C	P,80(E);V$1,H,P;D	P,P;n	f,(L)(P);J$8,I,T;D	T,T;C(L)(T),Y;J$4,I,W;D	W,W;C(L)(W),W;R	Y,W;AL	a1;A$85,I;Q	a6;a1:J$20,I,W;D	W,W;C(L)(W),W;U	W,a4;q	56(E),(L,d);s	d,W;AB	a8;J	W<<4,L,L;q(L),(L,y);A	Ty0(SB),W;s	W,L;k	a7
A	E,m+0(FP)
C	K,l1+12(FP)
C	H,36a;A	P,48a;A	T,40a;A(y),L;V$1,H,G;A	Y,K;A$1,F;O(L)
A	m+0(FP),H
C	40(H),L;N	L,a3;A	32(H),I;R$1,E;u	a2;A	H,E
C	l1+12(FP),K
C	36a,H;A	48a,P;A	I,L;A$85,I;Q	a6;a2:A	40a,K;C(I)(K),Y;A	H,E;C	36a,H;A	48a,P;A	K,T;A	I,L
C	l1+12(FP),K
Q	a5;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:D	I,I;C(L)(I),I;J	Y,I,I;D	I,I;X(L)(I),I;n	I,(L)(P);a5:J$1,Y,I;C	I,(L)(T);A	f,I;a6:D	K,K;C	I,(L)(K);X(L)(P),I;C	H,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a7:A	L,E;A	W,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:AS$0;Q	a9

TEXT ·Fn30874(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$176,I,G;D	G,G;C(K)(G),F;J$10,F,H;J$180,I,L;D	L,L;C(K)(L),L;R	H,L;AY	a0;D	F,L;AA(K)(L),L;AM$8,L,$24,P;AC	L<<8,P,L;J$32,I,P;D	P,P;AD	L,(K)(P);J$2,F,L;D	L,L;AA(K)(L),L;J$36,I,P;D	P,P;AM$8,L,$24,T;AC	L<<8,T,L;J$4,F,T;D	T,T;J$40,I,Y;D	Y,Y;J$6,F,W;D	W,W;J$44,I,d;D	d,d;J$8,F,F;D	F,F;J$48,I,I;D	I,I;AD	L,L;C	L,(K)(P);AA(K)(T),L;AM$8,L,$24,P;AC	L<<8,P,L;AD	L,L;C	L,(K)(Y);AA(K)(W),L;AM$8,L,$24,P;AC	L<<8,P,L;AD	L,L;C	L,(K)(d);AA(K)(F),F;C	H,(K)(G);AM$8,F,$24,G;AC	F<<8,G,G;AD	G,G;C	G,(K)(I);A	f,E;Q	a1;a0:A$20,E;a1:
C E,r0+16(FP)
Z(c)

TEXT ·Fn30950(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$228,I,G;D	G,G;J$220,I,F;D	F,F;AA(K)(G),G;C(K)(F),H;N	H,a3;J$250,I,H;D	H,H;AD(K)(H),H;CBNZ	H,a0;J$212,I,I;D	I,I;C(K)(I),I;Q	a2;a0:J$248,I,L;D	L,L;AD(K)(L),L;CBNZ	L,a1;J$216,I,I;D	I,I;C(K)(I),I;Q	a2;a1:
A	E,m+0(FP)
AD	G,58a;A	F,64a;J$212,I,G;D	G,G;C(K)(G),G;MUL	L,G,G;J$216,I,F;D	F,F;C(K)(F),F;MUL	H,F,F;C	80(E),H;C	H,60a;V$16,H,L;C	L,80(E);V$4,H,L;D	L,L;J	F->63,F,F;J$8192,F,F;Am$14,F,F;C	F,(K)(L);V$8,H,F;D	F,F;J	G->63,G,G;J$8192,G,G;Am$14,G,G;C	G,(K)(F);V$8,H,I;A E,8a;C I,16a;O ·gcasmFwdFn30833(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	60a,F;C	F,80(K);A	64a,F;A	E,I;A	G,K;AA	58a,G;a2:C	I,(K)(F);Q	a4;a3:A	H,I;a4:C	I,I;MUL	G,I,I;J	I->63,I,I;J$32768,I,I;Am$16,I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn31100(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	aj;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	G,72a;A	32(E),F;V$16,G,H;C	H,80(E);D	I,H;A	H,96a;C(F)(H),L;J$320,L,P;D	P,P;J$96,L,L;D	L,L;C(F)(L),L;J$4,L,L;D	L,L;C(F)(P),P;C(F)(L),L;N	L,a1;A	f,K;Q	a6;a1:J$16,L,T;D	T,T;C(F)(T),T;N	T,a2;A	f,K;Q	a6;a2:C	P,84a;C	L,92a;C	T,80a;J$20,L,Y;Q	a4;a3:A	G,E;A	H,Y;a4:C	Y,88a;D	Y,G;C(F)(G),G;C	G,76a;D	G,G;C(F)(G),G;J$8,G,G;D	G,G;C(F)(G),I;A$8657792,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a5;C	88a,H;J$4,H,H;C	92a,L;C	80a,P;J	P<<2,L,T;J$20,T,T;R	H,T;AL	a3;A	G,E
C	l0+8(FP),I
C	72a,G;A	96a,H;C	84a,P;A	f,K;Q	a6;a5:A	G,E
C	l0+8(FP),I
C	72a,G;A	96a,H;C	84a,P;C	76a,K;a6:N	K,a7;A	f,I;Q	ae;a7:N	P,a8;A	f,I;Q	ae;a8:D	P,L;C(F)(L),F;N	F,a9;A	f,I;Q	ae;a9:q	56(E),(L,P);s	P,F;AB	ai;J	F<<4,L,F;q(F),(F,y);A	Ty6(SB),L;s	L,F;k	ah;A(y),G;A	K,I;O(G)
A	m+0(FP),K
C	40(K),G;N	G,ab;N	E,aa;A	K,E;C	72a,G;A	f,I;Q	ae;aa:A	32(K),F;A	96a,H;C(F)(H),H;J$100,H,L;D	L,L;J$304,H,P;D	P,P;J$4,H,H;D	H,H;D	E,T;C(F)(T),T;q	56(K),(Y,W);C(F)(L),I;C(F)(P),L;C(F)(H),F;s	W,T;AB	ag;J	T<<4,Y,H;q(H),(E,y);A	Ty5(SB),H;s	H,E;k	af;A(y),H;Af$8,F,P;V	F<<2,P,F;J	L,F,F;C	72a,L;V$4,L,G;A	K,E;A	F,K;O(H)
A	m+0(FP),F
C	40(F),H;U	H,ac;ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:U	E,ad;C	72a,G;A	E,I;A	F,E;Q	ae;ad:A	32(F),I
C	l0+8(FP),K
J$40,K,K;D	K,K;C(I)(K),K;C	72a,G;V$4,G,H;D	H,H;C(I)(H),H;D	K,K;C	H,(I)(K);A	E,I;A	F,E;ae:C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
af:A	H,I;A	Ty1(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);ah:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);ai:O	Tbnd(SB);aj:Q	aj

TEXT ·Fn31172(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$280,I,H;D	H,H;C(F)(H),H;R$0,H;AT	a0;A$6,E;Q	a7;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	H,56a;J$284,I,L;D	L,L;C(F)(L),L;V$8,L,L;A$1,I;Q	a2;a1:J$1,H,I;A	G,E
C	l1+12(FP),K
C	68a,L;a2:C	L,64a;C	I,60a;J$12,L,G;C	G,68a;J$8,L,G;D	G,G;C(F)(G),I;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	60a,H;C	56a,L;R	L,H;AQ	a3;N	E,a1;a3:U	E,a4;A$6,E;Q	a7;a4:C	68a,I;D	I,I;X(F)(I),I;U	I,a5
C	l2+16(FP),I
D	I,K;A$1,G;C	G,(F)(K);C	64a,K;J$16,K,K;D	K,K;C(F)(K),K;J$4,I,I;D	I,I;C	K,(F)(I);Q	a6;a5:
C	l2+16(FP),I
D	I,K;A$2,G;C	G,(F)(K);C	64a,K;J$16,K,K;D	K,K;C(F)(K),K;J$4,I,I;D	I,I;C	K,(F)(I);a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)

TEXT ·Fn31177(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	F,68a;V$16,F,H;C	H,80(E);R$255,K;AL	a0;r$4,K,F;R$0,F;A$25737760,F;A$25737792,H;w	NE,F,H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn30831(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;C	68a,G;Q	a4;a0:
C	G,l2+16(FP)
V$5,F,G;A$25737824,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn30831(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:U	E,a3;C	68a,G;Q	a4;a3:A	32(F),I
C	l2+16(FP),K
J$10,K,G;D	G,G;AD	f,(I)(G);C	68a,G;V$5,G,H;D	H,H;X(I)(H),H;V$128,H,H;D	K,L;AD	H,(I)(L);V$4,G,H;D	H,H;X(I)(H),H;V$128,H,H;J$2,K,L;D	L,L;AD	H,(I)(L);V$3,G,H;D	H,H;X(I)(H),H;V$128,H,H;J$4,K,L;D	L,L;AD	H,(I)(L);V$2,G,H;D	H,H;X(I)(H),H;V$128,H,H;J$6,K,L;D	L,L;AD	H,(I)(L);V$1,G,H;D	H,H;X(I)(H),H;V$128,H,H;J$8,K,K;D	K,K;AD	H,(I)(K);a4:C	G,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn31185(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),K;J$100,I,G;D	G,G;J$140,I,F;D	F,F;A	F,64a;C(K)(F),I;C(K)(G),K;C	K,52a;A E,8a;C I,16a;O ·gcasmFwdFn31184(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G
C	l0+8(FP),F
J$144,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),F
J$132,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),F
J$136,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),F
J$20,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),F
J$24,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),F
J$32,F,F;D	F,F;A	F,56a;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	56a,F;C	f,(G)(F);A	64a,F;C(G)(F),K;C	52a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),E;A	64a,I;C	f,(E)(I);a0:
Z(c)
a1:
Z(c)

TEXT ·Fn31196(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;D	I,G;X(K)(G),G;A	·_consts+2656(SB),F;R$45,G;AF	EQ,H;J	I,H,I;D	I,H;n(K)(H),H;r$248,H,L;J	L>>3,F,L;D	L,L;X(K)(L),L;D	L,L;r$7,H,P;Am	P,L,L;AG$0,L,a0;J$1,I,I;A	f,E;Q	a3;a0:A	f,E;a1:A	f,I;V	E,I,I;w	EQ,I,E,I;AD	I,E
C E,r0+16(FP)
Z(c)
a2:J$1,I,I;A	H,E;A	P,H;a3:AD	E,L;R$3274,L;AT	a4;A	·_consts+2664(SB),L;J	L,H,H;D	H,H;X(K)(H),H;J	E,E,L;J	L<<2,L,L;D	I,P;n(K)(P),P;r$248,P,T;J	T>>3,F,T;D	T,T;X(K)(T),T;D	T,T;r$7,P,Y;J	H,L,H;Am	Y,T,L;R$45,G;AK$0,L,a2;A	H,E;Q	a1;a4:R$45,G;A$32767,E;Q	a1

TEXT ·Fn31264(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	aa;a0:A	32(E),F;V$16,G,H;C	H,80(E);D	K,H;C(F)(H),L;V$4,G,P;D	P,P;C	L,(F)(P);V$8,G,T;D	T,T;C	L,(F)(T);J$28,I,L;D	L,L;C(F)(L),L;J$12,L,Y;D	Y,Y;C(F)(Y),Y;J$16,Y,Y;D	Y,Y;C(F)(Y),F;q	56(E),(Y,W);s	W,F;AB	a9;J	F<<4,Y,F;q(F),(F,y);A	Ty10(SB),Y;s	Y,F;k	a8
A	E,m+0(FP)
C	I,l0+8(FP)
C	G,32a;A	H,64a;A	P,56a;A	T,48a;A(y),F;V$4,G,K;C	K,44a;A	L,I;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),F
C	l0+8(FP),I
J$24,I,H;D	H,H;C(F)(H),H;J$16,H,H;D	H,H;C(F)(H),F;q	56(G),(H,L);s	L,F;AB	a7;J	F<<4,H,F;q(F),(F,y);A	Ty10(SB),H;s	H,F;k	a6;C	E,36a;A(y),F;C	32a,H;V$8,H,K;C	K,40a;A	G,E;O(F)
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	32(G),I;C	36a,K;U	K,a4;N	E,a3;C	44a,E;Q	a5;a3:A	56a,F;C(I)(F),F;A	48a,H;C(I)(H),H;R	F,H;AY	a4;C	44a,E;Q	a5;a4:A	E,K;C	40a,E;a5:D	E,F;C(I)(F),F;A	64a,H;C	F,(I)(H);C	32a,I;C	I,80(G);A	K,E
C E,r0+16(FP)
Z(c)
a6:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	Y,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:AS$0;Q	aa

TEXT ·Fn31302(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	a8;a0:V$16,H,L;A	32(E),P;C	L,80(E);U	G,a1;J$356,I,L;D	L,L;X(P)(L),L;R$0,L;A$1447908440,L;A$1986884728,T;w	NE,L,T,L;A$812,G;A$912,F;Q	a2;a1:J$264,I,T;D	T,T;X(P)(T),T;R$0,T;A$1213027416,T;A$1752003704,Y;w	NE,T,Y,L;A$808,G;A$908,F;a2:J$556,I,T;D	T,T;C(P)(T),P;q	56(E),(T,Y);s	Y,P;AB	a7;J	P<<4,T,P;q(P),(P,y);A	Ty0(SB),T;s	T,P;k	a6
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	H,44a;C	F,48a;C	G,52a;A(y),P;V$4,H,F;A	K,G;A	L,K;O(P)
A	m+0(FP),H
C	40(H),L;N	L,a5;N	E,a3;A	32(H),I;C	44a,K;V$4,K,G;D	G,G;C(I)(G),G;C	52a,F
C	l0+8(FP),L
J	L,F,F;D	F,F;C	G,(I)(F)
C	l1+12(FP),G
J$8,G,G;D	G,G;C(I)(G),G;C	48a,F;J	L,F,F;D	F,F;C	G,(I)(F);Q	a4;a3:C	44a,K;a4:C	K,80(H)
C E,r0+24(FP)
Z(c)
a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	P,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:AS$0;Q	a8

TEXT ·Fn31382(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$2756,I,F;D	F,F;C	K,(G)(F);J$48,K,F;D	F,F;A(G)(F),F;J$4,I,H;D	H,H;A	F,(G)(H);J$564,K,F;D	F,F;A(G)(F),F;J$12,I,H;D	H,H;A	F,(G)(H);J$28,K,F;D	F,F;J$24,K,H;D	H,H;C(G)(H),H;r$-3,H,L;C(G)(F),F;R$1,L;u	a0;J$4,K,K;D	K,K;C(G)(K),K;J$12,K,K;D	K,K;X(G)(K),K;AG$0,K,a1;a0:AC$1,F,F;a1:J$2748,I,K;D	K,K;C	F,(G)(K);r$-2,H,K;J$2752,I,I;D	I,I;R$2,K;AF	EQ,K;AC$2,K,F;R$4,H;w	EQ,F,K,K;R$2,H;w	EQ,F,K,K;AC$4,K,F;R$1,L;w	EQ,K,F,K;AC$8,K,F;R$2,H;w	EQ,F,K,K;C	K,(G)(I);A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn31389(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),H;R$65536,F;Al	a0;V$32,G,G;C	G,80(E);U	I,a2
A	E,m+0(FP)
C	I,l0+8(FP)
D	I,G;C(H)(G),G;J$100,G,G;D	G,G;C(H)(G),G;C	G,56a;A$16,K;Q	a4;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:C	80(E),I;J$32,I,I;C	I,80(E)
Z(c)
a3:J$4,K,K;a4:J	I,K,F;D	F,F;C(H)(F),L;U	L,a6;C	K,60a;A	F,64a;q	·_consts+2672(SB),(P,T);J	P,K,P;D	P,P;C(H)(P),P;J$4,P,P;D	P,P;C(H)(P),P;J	P<<2,T,P;D	P,P;C(H)(P),P;J$16,P,P;D	P,P;C(H)(P),H;U	H,a5;q	56(E),(P,T);s	T,H;AB	a9;J	H<<4,P,H;q(H),(H,y);A	Ty7(SB),P;s	P,H;k	a8;A(y),K;A	L,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),G;A	64a,F;C(G)(F),L;C	56a,G;a5:A	G,I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),H;A	64a,G;C	f,(H)(G)
C	l0+8(FP),I
C	60a,K;C	56a,G;a6:R$360,K;k	a3;A	I,K;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),G
C	40(G),F;N	F,a7;A	G,E;Q	a2;a7:
Z(c)
a8:A	H,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);AS$0

TEXT ·Fn31500(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),E;D	I,I;C(E)(I),G;R	G,K;AL	a1;a0:C	G,(E)(I)
Z(c)
a1:D	G,F;X(E)(F),F;R$10,F;AT	a2;U	F,a6;R$9,F;AQ	a6;Q	a0;a2:V$12,F,H;R$1,H;AZ	a6;R$32,F;u	a6;R$37,F;k	a0;J$1,G,G;A$37,F;Q	a4;a3:D	G,H;X(E)(H),F;J$1,G,G;a4:R$10,F;u	a5;R$13,F;u	a5;R	G,K;k	a3;A	K,G;Q	a6;a5:V$1,G,G;a6:J$1,G,G;R	G,K;AL	a1;Q	a0

TEXT ·Fn31505(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;C	80(E),G;V$16,G,F;C	F,80(E);J$8,I,F;D	F,F;C(K)(F),H;D	I,I;C(K)(I),L;R	H,L;AB	a6;a0:D	L,P;X(K)(P),P;R$10,P;AT	a1;U	P,a5;R$9,P;AQ	a5;Q	a6;a1:V$12,P,T;R$1,T;AZ	a5;R$32,P;u	a5;R$37,P;k	a6;J$1,L,L;A$37,P;Q	a3;a2:D	L,T;X(K)(T),P;J$1,L,L;a3:R$10,P;u	a4;R$13,P;u	a4;R	H,L;k	a2;A	H,L;Q	a5;a4:V$1,L,L;a5:J$1,L,L;R	L,H;AL	a0;a6:C	L,(K)(I);C(K)(F),F;V$4,G,H;D	H,H;C	L,(K)(H);V$4,G,P;D	P,P;C(K)(P),T;R	F,T;AY	a7;A	f,Y;Q	aq;a7:D	T,Y;X(K)(Y),Y;R$43,Y;u	a8;R$45,Y;k	ac;a8:J$1,T,T;R	T,F;k	a9;A	f,Y;Q	aq;a9:D	T,W;X(K)(W),W;R$43,W;u	aa;R$45,W;k	ab;aa:A	f,Y;Q	aq;ab:R$45,Y;AF	NE,Y;Q	ad;ac:A$1,Y;ad:R	F,T;AY	ae;A	f,W;Q	ap;ae:A	f,W;A	f,d;af:D	T,j;X(K)(j),j;A	j,l;R$10,l;AT	ag;U	l,an;R$9,l;Al	ah;Q	an;ag:V$12,l,t;R$1,t;AZ	an;R$32,l;u	an;ah:n	j,j;AK$31,j,am;A	·_consts+2688(SB),j;J	l,j,j;D	j,j;n(K)(j),j;R$10,j;AB	al;A$214748364,l;R	l,W;AW	ai;A$1,d;Q	ak;ai:k	aj;R$7,j;AW	aj;A$214748364,W;A$1,d;Q	ak;aj:J	W,W,l;J	l<<2,l,l;J	j,l,W;ak:J$1,T,T;R	T,F;k	af;A	F,T;Q	ao;al:A	T,j;A	F,T;A	j,F;Q	ao;am:A	T,j;A	F,T;A	j,F;Q	ao;an:A	T,j;A	F,T;A	j,F;ao:r$255,d,d;R$0,d;A$2147483647,d;w	NE,d,W,W;A	F,j;A	T,F;A	j,T;ap:C	T,(K)(P);A	f,T;V	W,T,d;R$0,Y;w	NE,W,d,Y;aq:C(K)(H),T;R	T,L;u	b0;R	F,T;AB	b2;D	T,L;X(K)(L),L;R$35,L;k	b2;J$1,T,L;C	L,(K)(H);V$37,Y,T;AI$35,T;AY	az;C(K)(P),T;R	F,T;AB	ay;D	T,W;X(K)(W),W;R$43,W;u	ar;R$45,W;k	au;ar:J$1,T,T;R	T,F;u	at;D	T,d;X(K)(d),d;R$43,d;u	as;R$45,d;u	as;R$45,W;AF	NE,W;Q	av;as:A	f,F;Q	b3;at:A	f,F;Q	b3;au:A$1,W;av:N	Y,aw
A	E,m+0(FP)
A	K,64a;C	G,24a;A	I,56a;C	F,20a;A	H,48a;A	P,40a;C	L,32a;C	W,28a;C	T,36a;C	Y,16a;O ·gcasmH259(SB)
A	m+0(FP),E
A	56a,I;A	64a,K;C	24a,G;C	20a,F;A	48a,H;C	32a,L;A	40a,P;C	36a,T;C	16a,Y;C	28a,W;aw:U	Y,bh;A$2147483647,d;UDIVW	Y,d,j;R	F,T;AB	ax;A	f,l;A	f,t;Q	b7;ax:A	f,F;Q	b5;ay:A	f,F;Q	b3;az:A	f,F;Q	b3;b0:A	f,I;b1:C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
b2:C	T,(K)(I);A	Y,I;Q	b1;b3:C(K)(H),H;R	L,H;k	b4;A	f,I;Q	b1;b4:A	H,T;A	F,Y;Q	b2;b5:C	T,(K)(P);A	f,P;V	F,P,T;R$0,W;w	NE,F,T,F;Q	b3;b6:A	j,v;A	l,j;A	v,l;b7:D	T,v;X(K)(v),v;A	v,z;R$10,z;AT	b8;U	z,bf;R$9,z;Al	b9;Q	bf;b8:V$12,z,AE;R$1,AE;AZ	bf;R$32,z;u	bf;b9:n	v,v;AK$31,v,be;A	·_consts+2688(SB),v;J	z,v,v;D	v,v;n(K)(v),v;R	v,Y;AZ	bd;R	j,l;AW	ba;A$1,t;A	l,v;A	j,l;A	v,j;Q	bc;ba:k	bb;Aq	j,Y,z;AJ$2147483647,z,z;R	z,v;AW	bb;A	j,l;A$1,t;Q	bc;bb:Au	Y,v,l,l;A	l,v;A	j,l;A	v,j;bc:J$1,T,T;R	T,F;k	b6;Q	bg;bd:A	l,j;A	T,F;Q	bg;be:A	l,j;A	T,F;Q	bg;bf:A	l,j;A	T,F;bg:r$255,t,Y;R$0,Y;w	NE,d,j,Y;A	F,T;A	Y,F;Q	b5;bh:O	Tdiv(SB);AS$0

TEXT ·Fn31539(SB),$16-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),E;J$12,I,K;D	K,K;C(E)(K),G;R$0,G;AT	a0;D	I,G;C(E)(G),F;J$8,I,I;D	I,I;C(E)(I),I;R	F,I;AL	a3;A$3,I;Q	a1;a0:
Z(c)
a1:C	I,(E)(K);Q	a0;a2:A	H,F;a3:J$1,F,H;C	H,(E)(G);D	F,F;X(E)(F),F;V$9,F,L;R$4,L;AT	a4;R$9,F;u	a5;Q	a6;a4:R$26,F;u	aa;R$32,F;k	a9;a5:R	H,I;k	a2;Q	a8;a6:R$10,F;u	a7;R$13,F;k	a0;a7:A$2,I;Q	a1;a8:A$3,I;Q	a1;a9:R$59,F;k	a0;A$1,I;Q	a1;aa:A$3,I;Q	a1

TEXT ·Fn31582(SB),$48-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),H;V$16,H,L;C	L,80(E);J$4,I,L;D	L,L;C(F)(L),L;J$128,L,P;D	P,P;C(F)(P),P;J$52,P,P;D	P,P;C(F)(P),P;N	P,a0;J$428,L,I;D	I,I;C(F)(I),I;J$432,L,L;D	L,L;C(F)(L),L;J	K<<2,L,L;D	L,L;C(F)(L),L;J	K<<2,I,I;Q	a2;a0:J$4,P,L;D	L,L;D	P,P;C(F)(P),P;D	P,P;C(F)(P),P;q	56(E),(T,Y);C(F)(L),I;s	Y,P;AB	a6;J	P<<4,T,F;q(F),(F,y);A	Ty5(SB),L;s	L,F;k	a5
A	E,m+0(FP)
C	G,l2+16(FP)
C	H,32a;A(y),F;V$8,H,G;C	G,36a;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a4;U	E,a1;C	32a,H;A	E,I;A	F,E;Q	a3;a1:A	32(F),I;C	32a,K;V$4,K,H;D	H,H;C(I)(H),L;A	F,E
C	l2+16(FP),G
A	K,H;A	I,F;C	36a,I;a2:D	I,I;C(F)(I),I;J$12,G,K;D	K,K;C	I,(F)(K);D	G,K;C	f,(F)(K);J$4,G,K;D	K,K;C	I,(F)(K);J$8,G,K;D	K,K;J	I,L,I;C	I,(F)(K);A	f,I;a3:C	H,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);AS$0

TEXT ·Fn3160(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;V$8,I,H;D	H,H;C(F)(H),L;U	L,a1;q	·_consts+104(SB),(L,P);C(F)(L),L;C	L,(F)(P);q	·_consts+112(SB),(L,P);C(F)(L),L;C(F)(P),P;C(F)(H),H;R	L,P;k	a0
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	H,68a;A$28090392,I;A E,8a;C I,16a;O ·gcasmFwdFn13218(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	·_consts+112(SB),K;C(F)(K),L
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	68a,H;a0:J$8,L,P;D	P,P;A$776,T;C	T,(F)(P);D	L,L;C	H,(F)(L);A	·_consts+112(SB),H;C(F)(H),L;J$16,L,L;C	L,(F)(H);A	·_consts+104(SB),H;C(F)(H),H;D	K,K;C	H,(F)(K);A	·_consts+112(SB),K;C(F)(K),K;V	H,K,K;Ag$4,K,$28,K;Q	a2;a1:D	K,K;C	f,(F)(K);A	f,K;a2:D	G,G;C	K,(F)(G);J$24,I,K;D	K,K;C(F)(K),K;N	K,a3;J$16,I,K;D	K,K;C(F)(K),K;J$24,K,K;D	K,K;C(F)(K),K;U	K,a6;a3:A E,8a;C I,16a;O ·gcasmFwdFn13540(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:
C E,r0+24(FP)
Z(c)
a6:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn3185(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,68a;V$16,F,H;C	H,80(E);J$28,I,L;D	L,L;C(G)(L),L;U	L,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;U	K,aj;Q	ag;a0:
C	K,l1+12(FP)
C	H,84a;J$16,I,K;D	K,K;C(G)(K),K;C	K,80a;V$56,K,F;C	F,72a;D	F,F;V$8,K,I;C(G)(F),K;C	K,76a;A E,8a;C I,16a;O ·gcasmFwdFn3105(SB)
A	m+0(FP),E
C	40(E),K;N	K,ag;A	32(E),H;C	76a,I;N	I,a1
C	l1+12(FP),I
J$8,I,I;D	I,I;A$1,K;C	K,(H)(I);A	E,I;Q	aj;a1:J$24,I,L;D	L,L;C(H)(L),L;J$12,L,P;D	P,P;C(H)(P),P;J$69,P,T;D	T,T;n(H)(T),T;R$2,T;k	a6;J$28,L,T;D	T,T;X(H)(T),T;R$1,T;k	a2;A	f,I;Q	a7;a2:J$200,L,L;D	L,L;X(H)(L),L;R$12,L;k	a3;A$9,I;Q	a7;a3:J$70,P,L;D	L,L;X(H)(L),L;R$2,L;u	a4;A$2,I;Q	a7;a4:J$71,P,L;D	L,L;X(H)(L),L;R$2,L;u	a5;A$2,I;Q	a7;a5:A$1,I;Q	a7;a6:A	T,I;a7:C	80a,L;V$4,L,L;D	L,L;C(H)(L),K;R$0,K;AW	ai;R$31,K;AL	a8;A	·_consts+200(SB),L;J	K<<2,L,L;D	L,L;C(H)(L),L;Q	af;a8:V$65536,K,L;R$34,L;AL	a9;A	·_consts+216(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),L;Q	af;a9:A$65792,L;V	L,K,L;R$32,L;AL	aa;A	·_consts+224(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),L;Q	af;aa:A$66048,L;V	L,K,L;R$13,L;AL	ab;A	·_consts+232(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),L;Q	af;ab:A$66304,L;V	L,K,L;R$21,L;AL	ac;A	·_consts+240(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),L;Q	af;ac:A$66560,L;V	L,K,L;R$8,L;AL	ad;A	·_consts+248(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),L;Q	af;ad:r$-2,K,L;A$66816,P;R	P,L;k	ae;A	·_consts+256(SB),L;J	K<<2,L,L;D	L,L;C(H)(L),L;Q	af;ae:A$9160398,L;af:C	68a,P;V$8,P,P;D	P,P;C	L,(H)(P);C	84a,F;D	F,L;D	K,P;A	P,(H)(L);C	72a,I;A$8628445,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn3176(SB)
A	m+0(FP),H
C	40(H),L;U	L,ah;ag:
Z(c)
ah:A	32(H),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,K;C	K,(E)(I);A	H,I;Q	aj;ai:
C	l1+12(FP),K
J$8,K,G;D	G,G;A$4,F;C	F,(H)(G);D	K,K;C	I,I;A	I,(H)(K);A	E,I;aj:C	68a,E;C	E,80(I)
Z(c)

TEXT ·Fn3186(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,72a;V$16,F,H;C	H,80(E);J$28,I,L;D	L,L;C(G)(L),L;U	L,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;U	K,aj;Q	ag;a0:
C	K,l1+12(FP)
C	H,84a;J$16,I,K;D	K,K;C(G)(K),K;C	K,80a;V$52,K,F;D	F,F;V$8,K,I;C(G)(F),K;C	K,76a;A E,8a;C I,16a;O ·gcasmFwdFn3105(SB)
A	m+0(FP),E
C	40(E),K;N	K,ag;A	32(E),H;C	76a,I;N	I,a1
C	l1+12(FP),I
J$8,I,I;D	I,I;A$1,K;C	K,(H)(I);A	E,I;Q	aj;a1:J$24,I,L;D	L,L;C(H)(L),L;J$12,L,P;D	P,P;C(H)(P),P;J$69,P,T;D	T,T;n(H)(T),T;R$2,T;k	a6;J$28,L,T;D	T,T;X(H)(T),T;R$1,T;k	a2;A	f,I;Q	a7;a2:J$200,L,L;D	L,L;X(H)(L),L;R$12,L;k	a3;A$9,I;Q	a7;a3:J$70,P,L;D	L,L;X(H)(L),L;R$2,L;u	a4;A$2,I;Q	a7;a4:J$71,P,L;D	L,L;X(H)(L),L;R$2,L;u	a5;A$2,I;Q	a7;a5:A$1,I;Q	a7;a6:A	T,I;a7:C	80a,L;V$4,L,P;D	P,P;C(H)(P),K;R$0,K;AW	ai;R$31,K;AL	a8;A	·_consts+200(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),P;Q	af;a8:V$65536,K,P;R$34,P;AL	a9;A	·_consts+216(SB),T;J	K<<2,T,T;D	T,T;C(H)(T),P;Q	af;a9:A$65792,P;V	P,K,P;R$32,P;AL	aa;A	·_consts+224(SB),T;J	K<<2,T,T;D	T,T;C(H)(T),P;Q	af;aa:A$66048,P;V	P,K,P;R$13,P;AL	ab;A	·_consts+232(SB),T;J	K<<2,T,T;D	T,T;C(H)(T),P;Q	af;ab:A$66304,P;V	P,K,P;R$21,P;AL	ac;A	·_consts+240(SB),T;J	K<<2,T,T;D	T,T;C(H)(T),P;Q	af;ac:A$66560,P;V	P,K,P;R$8,P;AL	ad;A	·_consts+248(SB),T;J	K<<2,T,T;D	T,T;C(H)(T),P;Q	af;ad:r$-2,K,P;A$66816,T;R	T,P;k	ae;A	·_consts+256(SB),P;J	K<<2,P,P;D	P,P;C(H)(P),P;Q	af;ae:A$9160398,P;af:C	72a,T;V$8,T,T;D	T,T;C	P,(H)(T);C	84a,F;D	F,P;V$56,L,I;D	K,L;A	L,(H)(P);A$8628445,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn3176(SB)
A	m+0(FP),H
C	40(H),L;U	L,ah;ag:
Z(c)
ah:A	32(H),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,K;C	K,(E)(I);A	H,I;Q	aj;ai:
C	l1+12(FP),K
J$8,K,G;D	G,G;A$4,F;C	F,(H)(G);D	K,K;C	I,I;A	I,(H)(K);A	E,I;aj:C	72a,E;C	E,80(I)
Z(c)

TEXT ·Fn31921(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;A$25838692,H;C	H,(F)(G);J$112,I,G;D	G,G;C(F)(G),H;U	H,a3
C	I,l0+8(FP)
A	G,64a;J$992,H,H;D	H,H;C(F)(H),L;C	f,(F)(H);U	L,a1;D	L,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),F;q	56(E),(H,P);s	P,F;AB	a9;J	F<<4,H,F;q(F),(F,y);A	Ty7(SB),H;s	H,F;k	a8;A(y),K;A	L,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F
C	l0+8(FP),I
A	64a,G;a1:C(F)(G),H;J$996,H,H;D	H,H;C(F)(H),L;C	f,(F)(H);U	L,a2;D	L,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),F;q	56(E),(H,P);s	P,F;AB	a7;J	F<<4,H,F;q(F),(F,y);A	Ty7(SB),H;s	H,F;k	a6;A(y),K;A	L,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F
C	l0+8(FP),I
A	64a,G;a2:C(F)(G),K;U	K,a3;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn31909(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),I
a3:A E,8a;C I,16a;O ·gcasmFwdFn32061(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a6:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn32292(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;R	I,K;u	a0;A	32(E),G;J$4,I,F;D	F,F;C(G)(F),H;U	H,a4
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A	F,64a;C	H,52a;J$52,H,K;D	K,K;C(G)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;C	52a,I;J$4,I,G;D	G,G;C(K)(G),F;R$0,F;AW	a2;A	G,56a;A	f,H;A	f,L;Q	a6;a0:
Z(c)
a1:
Z(c)
a2:J$16,I,G;D	G,G;X(K)(G),G;U	G,a3;J$8,I,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;C	52a,I;a3:A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),K
C	40(K),G;N	G,a1;A	32(K),G
C	l0+8(FP),I
C	l1+12(FP),K
A	64a,F;a4:J$10,K,E;D	E,E;J$10,I,H;D	H,H;J$8,K,L;D	L,L;J$8,I,I;D	I,I;J$4,K,K;D	K,K;C(G)(K),P;C	P,(G)(F);X(G)(E),E;n	E,(G)(H);AA(G)(L),E;AD	E,(G)(I);C	f,(G)(K);Q	a0;a5:J$4,H,H;a6:J$8,I,P;D	P,P;C(K)(P),P;J	P,H,P;D	P,P;C(K)(P),P;U	P,a7;C	H,48a;C	L,44a;A	P,I;A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;A	56a,G;C(K)(G),F;C	52a,I;C	48a,H;C	44a,L;a7:J$1,L,L;R	L,F;AT	a5;Q	a2

TEXT ·Fn32693(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;D	K,F;C(E)(F),H;R$9,H;u	a1;V$1,G,F;R$998,F;AL	a0;J$24,I,F;D	F,F;C	f,(E)(F);J$20,I,F;D	F,F;A$1,H;n	H,(E)(F);J$16,I,F;D	F,F;C	f,(E)(F);J$14,I,F;D	F,F;AD	G,(E)(F);J$12,I,G;D	G,G;A$1,F;AD	F,(E)(G);D	I,G;A$4,F;C	F,(E)(G);J$21,K,G;D	G,G;AA(E)(G),G;J$21,I,F;D	F,F;AD	G,(E)(F);J$23,K,G;D	G,G;X(E)(G),G;J$23,I,F;D	F,F;n	G,(E)(F);J$8,K,K;D	K,K;C(E)(K),K;J$8,I,I;D	I,I;C	K,(E)(I)
Z(c)
a0:J$24,I,K;D	K,K;C	f,(E)(K);D	I,K;A$9,G;C	G,(E)(K);J$8,I,I;D	I,I;A$65810,K;C	K,(E)(I)
Z(c)
a1:J$24,K,G;D	G,G;A(E)(G),G;J$24,I,H;D	H,H;A	G,(E)(H);J$16,K,G;D	G,G;A(E)(G),G;J$16,I,H;D	H,H;A	G,(E)(H);J$8,K,K;D	K,K;A(E)(K),K;J$8,I,G;D	G,G;A	K,(E)(G);A(E)(F),K;D	I,I;A	K,(E)(I)
Z(c)

TEXT ·Fn3277(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
J$484,I,I;A E,8a;C I,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$424,K,I;A E,8a;C I,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$400,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32724(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$388,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32724(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$376,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32607(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$352,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32717(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$268,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32298(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$256,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32298(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$192,K,I;A E,8a;C I,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$168,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32724(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$156,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32724(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$144,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32607(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$120,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32717(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$36,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32298(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),K
J$24,K,I;A E,8a;C I,16a;O ·gcasmFwdFn32298(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;U	K,a1;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:
C	l0+8(FP),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn32845(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;D	I,G;A$25862760,F;C	F,(K)(G);J$792,I,G;D	G,G;X(K)(G),G;U	G,a0;J$784,I,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),I
a0:J$720,I,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$656,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$592,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$528,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$464,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$400,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$336,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$272,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$208,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$144,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$76,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),K
J$12,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,a1
C	l0+8(FP),E
C E,r0+16(FP)
Z(c)
a1:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn32857(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$68,I,H;D	H,H;C(F)(H),H;AK$6,H,a4;AG$7,H,a1;AG$0,H,a0;A	K,I;AH	·gcf64_fff0000000000000(SB),F0;A E,8a;C I,16a;AH F0,24a;O ·gcasmFwdFn32050(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5
Z(c)
a0:A	K,I;AH	·gcf64_7ff0000000000000(SB),F0;A E,8a;C I,16a;AH F0,24a;O ·gcasmFwdFn32050(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5
Z(c)
a1:
C	I,l0+8(FP)
C	K,l1+12(FP)
J$12,I,H;D	H,H;C(F)(H),H;N	H,a2;J$16,I,H;D	H,H;X(F)(H),F;AK$4,G,a2;AG$0,F,a2;A	K,I;AH	·gcf64_8000000000000000(SB),F0;A E,8a;C I,16a;AH F0,24a;O ·gcasmFwdFn32050(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5
Z(c)
a2:A$64,I;A E,8a;C I,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;U	E,a3;C	E,68a;A	E,I;A	K,E
C	l0+8(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn32395(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a5;C	68a,E
A	m+0(FP),K
a3:
C	l1+12(FP),I
A	E,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn32058(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5
Z(c)
a4:A$9221120237041090560,G;AH	G,F0;A	K,I;A E,8a;C I,16a;AH F0,24a;O ·gcasmFwdFn32050(SB)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn329(SB),$16-40
M
A m+0(FP),E
A l0+8(FP),I
A l1+16(FP),K
A l2+24(FP),G
n(E),AR;A$-6640827866535438581,F;SMULH	F,I,F;J	F,I,F;ASR$6,F,H;V	I->63,H,H;ASR$8,F,F;V	I->63,F,F;A$100,L;MSUB	L,I,H,H;A$400,L;MSUB	L,I,F,F;TST$3,I;k	a1;CBZ	H,a0;A$9854368,I;Q	a2;a0:CBNZ	F,a1;A$9854368,I;Q	a2;a1:A$9854432,I;a2:A	32(E),L;J$4,I,I;D	I,I;C(L)(I),I;ASR$63,H,L;A$100,P;r	L,P,L;J	H,L,H;ASR$63,F,L;A$400,P;r	L,P,L;J	F,L,F;J	H>>2,H,H;Af$3,K,L;V	K,L,K;J	K,G,K;AM$1,F,$15,G;A$2748779070,F;MUL	F,G,G;Am$37,G,G;Ar$1,G,$31,G;V	G,H,G;J	G,I,I;J$7,I,G;A$5270498306774157605,F;SMULH	F,G,F;ASR$1,F,F;V	G->63,F,G;J	G,I,I;V	G<<3,I,I;J$7,I,G;ASR$63,G,G;r$7,G,G;J	I,G,I;J$7,I,G;s$4,G;w	GT,I,G,I;V	I,K,I;V$7,I,E
A E,r0+32(FP)
Z(c)

TEXT ·Fn32987(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ab;a0:A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;C(F)(G),G;V$4,G,G;D	G,G;C(F)(G),G;J$4,G,G;D	G,G;C(F)(G),G;D	K,H;C(F)(H),H;V$4,H,H;D	H,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),H;R	G,H;u	a1;A	E,G;A	f,I;Q	a8;a1:J$4,I,G;D	G,G;C(F)(G),G;J$4,K,H;D	H,H;C(F)(H),H;R	G,H;u	a2;A	E,G;A	f,I;Q	a8;a2:J$8,I,G;D	G,G;C(F)(G),G;J$8,K,H;D	H,H;C(F)(H),H;R$0,G;AF	EQ,G;R$0,H;AF	NE,H;R	H,G;k	a3;A	E,G;A	f,I;Q	a8;a3:J$12,K,G;D	G,G;J$12,I,H;D	H,H;C(F)(G),G;C(F)(H),H;U	H,a6;D	H,L;C(F)(L),L;J$12,L,L;D	L,L;C(F)(L),F;q	56(E),(L,P);s	P,F;AB	aa;J	F<<4,L,F;q(F),(F,y);A	Ty10(SB),L;s	L,F;k	a9
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A(y),F;A	H,I;A	G,K;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a4;A	32(G),F;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
Q	a7;a4:A	f,I;Q	a8;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:U	G,a7;A	E,G;A	f,I;Q	a8;a7:J$16,I,I;D	I,I;A(F)(I),I;J$16,K,K;D	K,K;A(F)(K),K;s	I,K;AF	EQ,I;A	E,G;a8:C	80(G),K;J$32,K,K;C	K,80(G);A	I,E
C E,r0+16(FP)
Z(c)
a9:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:AS$0;Q	ab

TEXT ·Fn32997(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ab;a0:A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;C(F)(G),G;V$4,G,G;D	G,G;C(F)(G),G;J$4,G,G;D	G,G;C(F)(G),G;D	K,H;C(F)(H),H;V$4,H,H;D	H,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),H;R	G,H;u	a1;A	E,G;A	f,I;Q	a8;a1:J$4,I,G;D	G,G;C(F)(G),G;J$4,K,H;D	H,H;C(F)(H),H;R	G,H;u	a2;A	E,G;A	f,I;Q	a8;a2:J$8,I,G;D	G,G;C(F)(G),G;J$8,K,H;D	H,H;C(F)(H),H;R$0,G;AF	EQ,G;R$0,H;AF	NE,H;R	H,G;k	a3;A	E,G;A	f,I;Q	a8;a3:J$12,K,G;D	G,G;J$12,I,H;D	H,H;C(F)(G),G;C(F)(H),H;U	H,a6;D	H,L;C(F)(L),L;J$12,L,L;D	L,L;C(F)(L),F;q	56(E),(L,P);s	P,F;AB	aa;J	F<<4,L,F;q(F),(F,y);A	Ty10(SB),L;s	L,F;k	a9
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A(y),F;A	H,I;A	G,K;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a4;A	32(G),F;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
Q	a7;a4:A	f,I;Q	a8;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:U	G,a7;A	E,G;A	f,I;Q	a8;a7:J$16,K,K;D	K,K;X(F)(K),K;J$16,I,I;D	I,I;X(F)(I),I;R	K,I;AF	EQ,I;A	E,G;a8:C	80(G),K;J$32,K,K;C	K,80(G);A	I,E
C E,r0+16(FP)
Z(c)
a9:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:AS$0;Q	ab

TEXT ·Fn33002(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ab;a0:A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;C(F)(G),G;V$4,G,G;D	G,G;C(F)(G),G;J$4,G,G;D	G,G;C(F)(G),G;D	K,H;C(F)(H),H;V$4,H,H;D	H,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),H;R	G,H;u	a1;A	E,G;A	f,I;Q	a8;a1:J$4,I,G;D	G,G;C(F)(G),G;J$4,K,H;D	H,H;C(F)(H),H;R	G,H;u	a2;A	E,G;A	f,I;Q	a8;a2:J$8,I,G;D	G,G;C(F)(G),G;J$8,K,H;D	H,H;C(F)(H),H;R$0,G;AF	EQ,G;R$0,H;AF	NE,H;R	H,G;k	a3;A	E,G;A	f,I;Q	a8;a3:J$12,K,G;D	G,G;J$12,I,H;D	H,H;C(F)(G),G;C(F)(H),H;U	H,a6;D	H,L;C(F)(L),L;J$12,L,L;D	L,L;C(F)(L),F;q	56(E),(L,P);s	P,F;AB	aa;J	F<<4,L,F;q(F),(F,y);A	Ty10(SB),L;s	L,F;k	a9
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
A(y),F;A	H,I;A	G,K;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a4;A	32(G),F;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
Q	a7;a4:A	f,I;Q	a8;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:U	G,a7;A	E,G;A	f,I;Q	a8;a7:J$16,I,I;D	I,I;AH(F)(I),F0;J$16,K,I;D	I,I;AH(F)(I),F1;As	F1,F0;AF	EQ,I;A	E,G;a8:C	80(G),K;J$32,K,K;C	K,80(G);A	I,E
C E,r0+16(FP)
Z(c)
a9:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:AS$0;Q	ab

TEXT ·Fn33190(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C	80(E),P;C	96(E),T;V	T,P,T;R$65536,T;AQ	a0;O Hp4(SB);Q	aa;a0:A	32(E),T;V$16,P,Y;C	Y,80(E);D	L,W;C(T)(W),d;R$0,d;AW	a1;A	f,I;Q	a7;a1:R$0,G;A$1,d;w	NE,K,d,j;U	j,a6;N	F,a2;N	H,a6;a2:
A	E,m+0(FP)
C	I,l0+8(FP)
C	F,l3+20(FP)
C	L,l5+28(FP)
C	P,64a;C	Y,68a;AG$31,G,a3
C	K,l1+12(FP)
C	H,l4+24(FP)
A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),T
C	l0+8(FP),I
C	l1+12(FP),K
C	l3+20(FP),F
C	l4+24(FP),H
C	l5+28(FP),L
C	64a,P;C	68a,Y;A	E,G
A	m+0(FP),E
a3:V$4,P,W;D	W,W;C	G,(T)(W);V$8,P,W;D	W,W;C	K,(T)(W);AG$31,H,a4;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),T
C	l0+8(FP),I
C	l3+20(FP),F
C	l5+28(FP),L
C	64a,P;C	68a,Y;A	E,H;A	K,E;a4:V$12,P,W;D	W,W;C	H,(T)(W);D	Y,H;C	F,(T)(H);D	I,H;C(T)(H),H;J$52,H,H;D	H,H;C(T)(H),H;q	56(E),(T,W);s	W,H;AB	a9;J	H<<4,T,H;q(H),(H,y);A	Ty0(SB),T;s	T,H;k	a8;A(y),H;V$8,P,K;A	Y,G;A	L,F;O(H)
A	m+0(FP),H
C	40(H),L;N	L,a5;C	64a,P;A	E,I;A	H,E;Q	a7;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:C	d,(T)(W);A	f,I;a7:C	P,80(E);A	I,E
C E,r0+32(FP)
Z(c)
a8:A	H,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn33342(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;A$25880400,H;C	H,(F)(G);J$92,I,G;D	G,G;C(F)(G),G;U	G,a1;D	G,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),F;q	56(E),(H,L);s	L,F;AB	a9;J	F<<4,H,F;q(F),(F,y);A	Ty7(SB),H;s	H,F;k	a8;A(y),K;A	G,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F
C	l0+8(FP),I
a1:J$224,I,K;D	K,K;C(F)(K),K;U	K,a2;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn34827(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F
C	l0+8(FP),I
a2:J$272,I,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G
C	l0+8(FP),F
J$280,F,H;D	H,H;C(G)(H),I;U	I,a3;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	a7;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a6;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),F
a3:J$232,F,I;A E,8a;C I,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),K
J$160,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),K
J$96,K,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn31848(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a6:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn33386(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),P;D	F,T;C(P)(T),T;R$0,T;AT	a6;J$4,K,T;D	T,T;AA(P)(T),T;A	T,Y;AD	T,T;A$17,W;AP	W,Y;u	a0;A	f,Y;Q	a2;a0:AG$1,T,a1;J$6,K,Y;Q	a2;a1:J$16,K,Y;D	Y,Y;C(P)(Y),Y;a2:J$8,K,d;D	d,d;C(P)(d),d;AM$5,T,$27,j;J$4,G,l;D	l,l;AA(P)(l),l;A	l,t;AD	l,l;R$0,T;w	LT,d,j,T;AP	W,t;u	a3;A	f,W;Q	a5;a3:AG$1,l,a4;J$6,G,W;Q	a5;a4:J$16,G,W;D	W,W;C(P)(W),W;a5:
A	E,m+0(FP)
J$8,G,d;D	d,d;C(P)(d),P;AM$5,l,$27,d;R$0,l;w	LT,P,d,H;A	Y,K;A	T,G;A	F,L;A	W,F;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn33387(SB);C 40a,E
A	m+0(FP),P
C	40(P),P;U	P,a7;A	f,E
C E,r0+24(FP)
Z(c)
a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)

TEXT ·Fn33512(SB),$176-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),Y;C	80(E),W;C	W,124a;V$64,W,d;C	d,80(E);V$60,W,j;D	j,j;A$2,l;AD	l,(Y)(j);D	d,j;A$26254004,l;C	l,(Y)(j);R$0,F;AW	a0
C	I,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	d,112a;A	f,L;A	f,P;A$-1,T;Q	a4;a0:A	f,G;V	K,G,K;a1:C	K,128a;A	d,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;C	124a,I;C	I,80(K);C	128a,E
C E,r0+32(FP)
Z(c)
a2:A	f,E
C E,r0+32(FP)
Z(c)
a3:J$64,d,G
C	l0+8(FP),I
C	l1+12(FP),K
A	t,F
C	l4+24(FP),H
C	112a,d;A	l,L;A	W,P;A	j,T;C	124a,W;a4:C	80(E),j;V$16,j,l;C	l,80(E);V$4,j,l;D	l,l;C	f,(Y)(l);V$8,j,l;D	l,l;C	f,(Y)(l);V$12,j,t;D	t,t;C	f,(Y)(t);J$4,I,v;D	v,v;AD(Y)(v),v;A$17,z;AP	v,z;u	a5;A	f,AE;Q	a7;a5:AG$1,v,a6;J$6,I,AE;Q	a7;a6:J$16,I,AE;D	AE,AE;C(Y)(AE),AE;a7:A	l,160a;A	t,152a;C	L,104a;C	T,100a;C	P,108a;J$8,I,AO;D	AO,AO;C(Y)(AO),AO;AM$5,v,$27,AN;J$4,G,Ac;D	Ac,Ac;A	Ac,144a;AA(Y)(Ac),Aa;A	Aa,Aj;AD	Aa,Aa;R$0,v;w	LT,AO,AN,v;AP	z,Aj;u	a8;A	f,z;Q	aa;a8:AG$1,Aa,a9;J$6,G,z;Q	aa;a9:J$16,G,z;D	z,z;C(Y)(z),z;aa:C	j,120a;C	G,116a;J$8,G,W;D	W,W;A	W,136a;C(Y)(W),Y;AM$5,Aa,$27,W;J	K<<1,AE,I;V	K,v,K;V$8,j,L;V$12,j,P;V$4,j,T;R$0,Aa;w	LT,Y,W,F;A	z,G;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn35747(SB);C 48a,E
A	m+0(FP),E
A	32(E),Y;A	144a,W;AD(Y)(W),W;A	152a,d;C(Y)(d),d;A	136a,j;C(Y)(j),j;AK$31,W,ab;AM$5,W,$27,j;ab:R	d,j;u	af;N	j,ac;C	116a,d;A	f,W;Q	ah;ac:V$1,j,j;R	j,d;u	ad;C	116a,d;A	f,W;Q	ah;ad:C	116a,d;J$16,d,l;D	l,l;C(Y)(l),l;AG$1,W,ae;J$6,d,l;ae:J	j<<1,l,W;D	W,W;AA(Y)(W),W;R$46,W;u	ag;A	f,W;Q	ah;af:C	116a,d;ag:A	160a,W;C(Y)(W),W;ah:C	120a,j;C	j,80(E);C	104a,j;J$1,j,l;C	108a,t;R	t,W;w	GT,W,t,W;C	100a,t;w	GT,j,t,j
C	l3+20(FP),t
R	l,t;k	a3;AG$31,j,ai
C	l1+12(FP),K
C	124a,W;C	112a,d;Q	a0;ai:C	W,132a;J	j<<1,j,G
C	l4+24(FP),I
A$2,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn31688(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;C	132a,G
C	l1+12(FP),F
J	F,G,K;C	112a,d;Q	a1

TEXT ·Fn33566(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;D	I,H;C(F)(H),H;V$4,H,H;D	H,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),H;D	K,L;C(F)(L),L;V$4,L,L;D	L,L;C(F)(L),L;J$4,L,L;D	L,L;C(F)(L),L;R	H,L;u	a0;A	f,F;Q	a4;a0:J$8,I,H;D	H,H;AA(F)(H),H;A	H,L;AG$0,L,a1;J$8,K,I;D	I,I;AA(F)(I),I;A	I,F;Q	a4;a1:J$8,K,L;D	L,L;AA(F)(L),L;A	L,P;AG$0,P,a2;A	f,F;Q	a4;a2:J$12,I,P;D	P,P;C(F)(P),P;J$12,K,T;D	T,T;C(F)(T),T;AD	H,Y;AM$5,Y,$27,W;AD	L,L;AM$5,L,$27,d;R$0,Y;w	LT,P,W,P;R$0,L;w	LT,T,d,T;R	P,T;u	a3;A	f,F;Q	a4;a3:J$20,K,T;D	T,T;C(F)(T),T;r$2,L,L;J$10,K,Y;J$20,I,W;D	W,W;C(F)(W),F;r$2,H,H;J$10,I,W;J	P,P,G;R$0,L;w	NE,Y,T,K;R$0,H;w	NE,W,F,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E;R$0,E;AF	EQ,F;a4:r$1,F,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn33736(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	K,76a;V$16,K,K;C	K,80(E);A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G
C	l1+12(FP),I
J$4,I,F;D	F,F;AA(G)(F),F;R$32,F;AB	a0;C	76a,G;A	E,H;Q	a9;a0:C	76a,F;V$4,F,H;D	H,H;A	H,80a;C	f,(G)(H);V$4,F,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn33737(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;N	E,a1;A	G,H;C	76a,G;Q	a9;a1:A	32(G),H;A	80a,L;C(H)(L),L;R$0,L;AW	a2;A	G,H;C	76a,G;Q	a9;a2:J$4,E,L;D	L,L;C(H)(L),L;N	L,a3;A	G,H;C	76a,G;Q	a9;a3:
C	l2+16(FP),P
R$16,P;u	a4;R$32,P;k	a8;J$4,L,L;a4:D	L,L;C(H)(L),L;N	L,a5;A	G,H;C	76a,G;Q	a9;a5:C	76a,P;V$8,P,T;D	T,T;A	T,80a;C	L,(H)(T);V$8,P,H;A	G,E
C	l3+20(FP),I
A$1,K;A	H,G;A$-1,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35513(SB)
A	m+0(FP),H
C	40(H),L;U	L,a7;a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	32(H),I;A	80a,K;C(I)(K),K;C	76a,G;V$12,G,F;D	F,F;C	K,(I)(F);Q	a9;a8:A	G,H;C	76a,G;a9:C	G,80(H)
C	l3+20(FP),E
C E,r0+24(FP)
Z(c)

TEXT ·Fn33819(SB),$112-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	ai;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	H,76a;A	32(E),L;V$80,H,P;C	P,80(E);V$68,H,P;D	P,P;C	G,(L)(P);V$64,H,T;C	T,84a;V$60,H,Y;D	Y,Y;A$8,W;AD	W,(L)(Y);D	T,W;A$26254004,d;C	d,(L)(W);V$68,H,W;D	W,W;C(L)(W),W;N	W,a1;A$2,W;AD	W,(L)(Y);Q	a8;a1:AI$1,F;Al	a2;AF	EQ,d;AF	NE,j;AP	d,j;u	a3;a2:A$1,W;AD	W,(L)(Y);V$52,H,Y;D	Y,Y;A	f,(L)(Y);Q	a8;a3:AI$1,F;u	a4;A$8,G;Q	a5;a4:A	P,96a;n	d,75a;A	Y,88a;C	W,80a;A	W,I;A E,8a;C I,16a;O ·gcasmFwdFn35766(SB);C 24a,E
A	m+0(FP),K
A	32(K),L;A	88a,G;AA(L)(G),F
C	l0+8(FP),I
C	l1+12(FP),K
C	76a,H;A	96a,P;C	84a,T;A	G,Y;C	80a,W;X	75a,d;A	F,G;A	E,F
A	m+0(FP),E
a5:R$1023,F;AT	a6;r$31,G,j;AC	F<<5,j,j;Q	a7;a6:V$56,H,l;D	l,l;C	F,(L)(l);AC$-32,G,j;a7:V$48,H,l;D	l,l;C	W,(L)(l);AD	j,(L)(Y);V$52,H,Y;D	Y,Y;J	F,d,W;C	W,(L)(Y);a8:C(L)(P),P;V$76,H,Y;D	Y,Y;C	P,(L)(Y);V$72,H,P;D	P,P;C	f,(L)(P);U	I,ab;A$25837900,K;A$25884568,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn15043(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,ac;N	E,a9;A	H,E;C	84a,T;Q	ab;a9:A	32(H),F
C	l0+8(FP),I
D	I,L;C(F)(L),L
C	l1+12(FP),E
U	E,aa;J$132,L,L;D	L,L;C(F)(L),F;q	56(H),(L,P);s	P,F;AB	ah;J	F<<4,L,F;q(F),(E,y);A	Ty2(SB),F;s	F,E;k	ag;A(y),F;C	76a,L;V$72,L,G;A	H,E;C	84a,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,ac;C	84a,T;Q	ab;aa:J$128,L,G;D	G,G;C(F)(G),G;q	56(H),(F,L);s	L,G;AB	af;J	G<<4,F,G;q(G),(E,y);A	Ty9(SB),G;s	G,E;k	ae;A(y),G;A	H,E;C	84a,K;O(G)
A	m+0(FP),E
C	40(E),G;N	G,ac;C	84a,T;ab:A	T,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,ad;ac:
Z(c)
ad:C	76a,E;C	E,80(K)
Z(c)
ae:A	G,I;A	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:A	F,I;A	Ty1(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:Q	ai

TEXT ·Fn33927(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;R$0,K;AW	a0;A	32(E),E;J$380,I,G;D	G,G;J$384,I,I;D	I,I;C(E)(G),F;C(E)(I),H;J$1,K,K;Q	a2;a0:
Z(c)
a1:A	P,F;a2:R	H,F;u	a0;D	F,L;AA(E)(L),L;N	H,a3;A	L,P;U	P,a5;a3:J$2,F,P;C	P,(E)(G);r$64512,L,L;A$55296,T;R	T,L;k	a4;R	P,H;u	a4;D	P,L;AA(E)(L),L;r$64512,L,L;A$56320,T;R	T,L;k	a4;J$4,F,P;C	P,(E)(G);a4:V$1,K,K;R$1,K;AL	a1;Q	a0;a5:C	F,(E)(I)
Z(c)

TEXT ·Fn33974(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Al	a0
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	I,G;A$25890032,H;C	H,(F)(G);J$76,I,G;D	G,G;C(F)(G),H;U	H,a2
C	I,l0+8(FP)
A	G,80a;J$80,I,L;D	L,L;C(F)(L),P;R$0,P;AW	a4;A	L,72a;A	f,K;A	f,H;Q	a6;a0:O Hp4(SB);a1:AS$0;Q	a1;a2:A	f,(F)(G);A E,8a;C I,16a;O ·gcasmFwdFn34167(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F
C	l0+8(FP),I
A	80a,G;Q	a2;a5:J$4,K,K;a6:C(F)(G),T;J	T,K,T;D	T,T;C(F)(T),T;U	T,a7;D	T,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),F;q	56(E),(P,Y);s	Y,F;AB	a9;J	F<<4,P,F;q(F),(F,y);A	Ty7(SB),P;s	P,F;k	a8;C	K,68a;C	H,64a;A(y),K;A	T,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F;A	72a,G;C(F)(G),P
C	l0+8(FP),I
C	68a,K;A	80a,G;C	64a,H;A	72a,L;a7:J$1,H,H;R	H,P;AT	a5;C(F)(G),H;Q	a4;a8:A	F,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);AS$0

TEXT ·Fn33982(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),K;C	96(E),G;V	G,K,G;R$65536,G;AQ	a0;O Hp4(SB);Q	af;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),G;V$32,K,K;C	K,80(E);D	I,K;A$25890188,F;C	F,(G)(K);J$84,I,K;D	K,K;C(G)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
J$4,F,H;D	H,H;C(G)(H),I;U	I,a1;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	ae;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ad;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a1:J$8,F,H;D	H,H;C(G)(H),I;U	I,a2;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	ac;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ab;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a2:J$12,F,H;D	H,H;C(G)(H),I;U	I,a3;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	aa;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a9;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a3:J$16,F,H;D	H,H;C(G)(H),I;U	I,a4;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	a8;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a7;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5
C	l0+8(FP),F
a4:J$20,F,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:C	80(K),I;J$32,I,I;C	I,80(K)
C	l0+8(FP),E
C E,r0+16(FP)
Z(c)
a7:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn33983(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),K;C	96(E),G;V	G,K,G;R$65536,G;AQ	a0;O Hp4(SB);Q	af;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),G;V$32,K,K;C	K,80(E);D	I,K;A$25890188,F;C	F,(G)(K);J$84,I,K;D	K,K;C(G)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
J$4,F,H;D	H,H;C(G)(H),I;U	I,a1;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	ae;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ad;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a1:J$8,F,H;D	H,H;C(G)(H),I;U	I,a2;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	ac;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	ab;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a2:J$12,F,H;D	H,H;C(G)(H),I;U	I,a3;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	aa;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a9;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),F
a3:J$16,F,H;D	H,H;C(G)(H),I;U	I,a4;D	I,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	a8;J	G<<4,H,G;q(G),(G,y);A	Ty7(SB),H;s	H,G;k	a7;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5
C	l0+8(FP),F
a4:J$20,F,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a5
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:
Z(c)
a6:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a7:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn34085(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),F;J$72,I,H;D	H,H;AA(F)(H),H;A	H,L;AG$0,L,a0;J$8,I,G;D	G,G;AA(F)(G),G;AG$0,G,a1;Q	a3;a0:J$8,I,L;D	L,L;AA(F)(L),L;AK$0,L,a1;J$76,I,P;D	P,P;C(F)(P),P;J$12,I,T;D	T,T;C(F)(T),T;AD	H,Y;AM$5,Y,$27,W;AD	L,L;AM$5,L,$27,d;R$0,Y;w	LT,P,W,P;R$0,L;w	LT,T,d,T;R	P,T;k	a1;J$20,I,T;D	T,T;C(F)(T),T;r$2,L,L;J$84,I,Y;D	Y,Y;C(F)(Y),F;r$2,H,H;J	P,P,G;J$10,I,P;J$74,I,Y;R$0,L;w	NE,P,T,K;R$0,H;w	NE,Y,F,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E;U	E,a3
A	m+0(FP),E
C	l0+8(FP),I
a1:J$68,I,G;J$4,I,K;A	G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn35527(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),K
C	l0+8(FP),I
J$264,I,G;D	G,G;C(K)(G),G;J$260,I,F;D	F,F;R$0,G;AF	NE,G;n	G,(K)(F);A E,8a;C I,16a;O ·gcasmFwdFn34086(SB)
A	m+0(FP),K
C	40(K),K;U	K,a3;a2:
Z(c)
a3:
Z(c)

TEXT ·Fn34131(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),K;C	96(E),G;V	G,K,G;R$65536,G;AQ	a0;O Hp4(SB);Q	ab;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,68a;V$80,K,K;C	K,80(E);A$76,I;A E,8a;C I,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a6;U	E,a8;C	E,80a;A	32(K),F;C	68a,H;V$68,H,L;D	L,L;A	L,96a;A$25892832,P;C	P,(F)(L);V$64,H,P;C	P,84a;V$60,H,T;D	T,T;A$8,Y;AD	Y,(F)(T);D	P,Y;A$26254004,W;C	W,(F)(Y);V$68,H,Y;D	Y,Y;C(F)(Y),I;N	I,a1;A$2,Y;AD	Y,(F)(T);Q	a4;a1:A	T,88a;C	I,76a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn35766(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	88a,F;AA(G)(F),H;R$1023,E;AT	a2;r$31,H,H;AC	E<<5,H,H;C	68a,P;Q	a3;a2:A	H,L;C	68a,P;V$56,P,T;D	T,T;C	E,(G)(T);AC$-32,L,H;a3:V$48,P,L;D	L,L;C	76a,T;C	T,(G)(L);AD	H,(G)(F);V$52,P,F;D	F,F;J$1,E,H;C	H,(G)(F);C	80a,E;C	84a,P;a4:A	E,I;A	f,G;A	K,E;A	P,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn34166(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;C	E,72a;A	F,E;C	84a,I;A E,8a;C I,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;A	96a,F;C(G)(F),F;C	68a,H;V$72,H,L;D	L,L;C	F,(G)(L);C	72a,F;D	F,L;A$25892888,P;C	P,(G)(L)
C	l0+8(FP),L
J$68,L,L;D	L,L;C(G)(L),I;N	I,a5;A	E,K;C	80a,E;Q	a8;a5:D	I,L;C(G)(L),L;J$12,L,L;D	L,L;C(G)(L),G;q	56(E),(L,P);s	P,G;AB	aa;J	G<<4,L,G;q(G),(G,y);A	Ty6(SB),L;s	L,G;k	a9;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a6;C	72a,I;A	E,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn34169(SB)
A	m+0(FP),G
C	40(G),F;U	F,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:C	80a,E;A	G,K;a8:C	68a,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a9:A	G,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn34140(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	a6;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
V$32,G,G;C	G,80(E);A E,8a;S(I,K),16a;O ·gcasmFwdFn34168(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;C	E,60a;A	32(G),F;D	E,H;A$25893180,L;C	L,(F)(H);J$76,E,I
C	l1+12(FP),F
J$76,F,K;A	G,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a3;C	60a,G;J$140,G,I
C	l1+12(FP),G
J$140,G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K
C	l1+12(FP),G
J$204,G,F;D	F,F;A(K)(F),F;C	60a,H;J$204,H,L;D	L,L;A	F,(K)(L);J$212,G,F;D	F,F;X(K)(F),F;J$212,H,L;D	L,L;n	F,(K)(L);J$216,G,G;D	G,G;C(K)(G),F;N	F,a1;A	f,I;Q	a5;a1:A	G,64a;A$220,I;A E,8a;C I,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),G;N	E,a2;A	K,E;C	60a,H;A	f,I;A	G,K;Q	a5;a2:A	64a,F;C(G)(F),G;A	E,I;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·Fn34140(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	32(G),K;C	60a,H;A	E,I;A	G,E;a5:J$216,H,G;D	G,G;C	I,(K)(G);C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+16(FP)
Z(c)
a6:Q	a6

TEXT ·Fn3424(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	a9;a0:
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);J$8,I,G;D	G,G;X(F)(G),G;R$8,G;k	a3;J$8,K,G;D	G,G;X(F)(G),G;R$8,G;k	a3;D	I,G;C(F)(G),G;J$20,G,H;D	H,H;C(F)(H),H;J$96,H,H;D	H,H;C(F)(H),H;D	K,L;C(F)(L),L;J$20,L,P;D	P,P;C(F)(P),P;J$96,P,P;D	P,P;C(F)(P),P;R	H,P;k	a3;V$32,L,H;D	H,H;V$32,G,G;D	G,G;C(F)(H),K;C(F)(G),I;N	I,a1;R$0,K;AF	NE,I;Q	a6;a1:N	K,a2;A$1,I;Q	a6;a2:D	I,G;C(F)(G),G;J$12,G,G;D	G,G;C(F)(G),G;q	56(E),(F,H);s	H,G;AB	a8;J	G<<4,F,G;q(G),(G,y);A	Ty10(SB),F;s	F,G;k	a7;A(y),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;AJ$1,E,I;A	G,E;Q	a6;a3:A E,8a;S(I,K),16a;O ·gcasmFwdFn13586(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	E,I;A	G,E;a6:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a7:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn34245(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;J$12,I,L;D	L,L;C(H)(L),L;J	K<<3,L,P;D	P,P;J$8,I,I;D	I,I;C(H)(I),I;D	I,I;C(H)(P),P;C(H)(I),I;Q	a1;a0:V$1,F,F;A	E,K;A	Y,P;a1:C	P,T;AJ	T->31,P,P;V	T->31,P,P;J	I,P,P;J	G,P,P;J$1,P,P;D	P,P;X(H)(P),P;J	K<<3,L,T;J$8,T,T;Q	a3;a2:J$8,T,T;A	E,K;a3:D	T,Y;C(H)(Y),Y;J$1,K,E;A	Y,K;AJ	K->31,Y,W;V	K->31,W,K;J	I,K,K;J	G,K,K;J$1,K,K;D	K,K;X(H)(K),K;R	P,K;u	a2;R$1,F;AT	a0
C E,r0+24(FP)
Z(c)

TEXT ·Fn34286(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;V$32,G,F;A	32(E),H;C	F,80(E);AK$31,K,a0;A	K,F;Q	a1;a0:D	I,F;A$45,L;n	L,(H)(F);A	f,F;V	K,F,F;A	F,L;A	K,F;A	L,K;a1:V$3,G,L;D	L,L;n	f,(H)(L);V$3,G,L;R$0,F;AF	LT,F;A	F,P;Q	a3;a2:A	Y,K;a3:V$1,L,L;D	L,T;J$1,F,F;D	K,Y;A$3435973837,W;MUL	W,Y,Y;Am$35,Y,Y;J	Y,Y,W;J	W<<2,W,W;V	W,K,W;AC$48,W,W;n	W,(H)(T);R$10,K;AB	a2
A	E,m+0(FP)
C	G,64a;C	F,68a;J	I,P,I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E;C	64a,G
A	m+0(FP),F
C	G,80(F);C	68a,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34288(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	I,a1;U	K,a0;U	G,a2;A	32(E),F;Q	a5;a0:A$1,E
C E,r0+24(FP)
Z(c)
a1:R$0,K;AU	NE,E
C E,r0+24(FP)
Z(c)
a2:A	f,E;a3:
C E,r0+24(FP)
Z(c)
a4:V$1,G,G;J$1,I,I;J$1,K,K;a5:D	K,H;D	I,L;X(F)(L),L;X(F)(H),H;U	L,a8;AP$255,H;u	a7;V$65,L,P;r$255,P,P;V$65,H,T;r$255,T,T;AC$32,L,Y;AC$32,H,W;R$26,P;w	LO,Y,L,L;R$26,T;w	LO,W,H,H;r$255,H,H;V	H,L,H;N	H,a6;R$1,G;k	a4;Q	a2;a6:A	H,E;Q	a3;a7:A$1,E
C E,r0+24(FP)
Z(c)
a8:r$255,H,I;R$0,I;AU	NE,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn3429(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;A	f,I;A E,8a;C I,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K
C	l0+8(FP),G
J$28,G,F;D	F,F;C(K)(F),F;U	F,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;N	I,a6
Z(c)
a0:J$16,G,G;D	G,G;C(K)(G),K;C	K,68a;V$16,K,I;A E,8a;C I,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;C	68a,H;V$8,H,H;D	H,H;C(F)(H),H;U	H,a5;J$56,H,E;D	E,E;C(F)(E),E;J$48,H,I;AP$65280,E;k	a1;A	I,E;Q	a4;a1:r$255,E,E;R$10,E;k	a2;D	I,E;C(F)(E),E;J$17,E,I;D	I,I;X(F)(I),I;J$8,E,E;U	I,a4;Q	a3;a2:A	I,E;a3:D	E,K;C(F)(K),K;D	K,K;C(F)(K),G;J$1,G,G;C	G,(F)(K);a4:D	E,I;A(F)(I),I;J$8,E,E;D	E,E;C(F)(E),E
C	l1+12(FP),K
J$8,K,G;D	G,G;C	E,(F)(G);D	K,E;A	I,(F)(E)
Z(c)
a5:A	f,I;A$8641336,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;U	F,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn34457(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),H;A	·_consts+2696(SB),L;X(H)(L),L;U	L,a0
C	I,l0+8(FP)
A$9844352,K;Q	ar;a0:A$42,K;a1:J$8,I,L;D	L,L;C(H)(L),P;U	P,a5;AM$23,K,$9,T;r$256,T,T;D	P,Y;X(H)(Y),Y;J$12,I,W;D	W,W;J$1,P,d;J	T,K,F;C(H)(W),T;AG$31,T,a2;A	L,80a;R$16,Y;AB	aj;Q	ah;a2:R	F,Y;k	ag;C	d,(H)(L);V$1,T,I;C	I,(H)(W);U	T,a3;A$1,E;Q	af;a3:D	d,I;X(H)(I),I;A	I,K;R$32,K;AB	a4;A$1,E;Q	af;a4:r$1,I,I;AJ$3,I,I;Q	a6;a5:A	f,I;a6:R$1,I;k	a7;A	f,I;Q	ac;a7:R$2,I;k	ad;C(H)(L),I;D	I,K;X(H)(K),K;AM$1,K,$7,K;R$80,K;AT	a8;V$16,K,I;Q	ac;a8:J$1,I,G;R$107,K;AL	a9;D	G,G;X(H)(G),G;AC	K<<8,G,K;A$20736,G;V	G,K,I;Q	ac;a9:R$125,K;AL	aa;J$2,I,F;D	F,F;X(H)(F),F;D	G,G;X(H)(G),G;Af$16,K,K;AC	G<<8,K,K;AC	F,K,K;V$7077888,K,I;Q	ac;aa:J$3,I,F;D	F,F;X(H)(F),F;J$2,I,L;D	L,L;D	G,G;X(H)(L),L;X(H)(G),G;R$126,K;k	ab;A	G,K;Ar$8,L,$8,G;AC	K<<16,G,K;AC	F,K,I;Q	ac;ab:A	L,K;J$4,I,L;D	L,L;X(H)(L),H;Ar$24,G,$8,G;AC	K<<16,G,K;AC	F<<8,K,K;AC	H,K,I;ac:A	I,E
C E,r0+16(FP)
Z(c)
ad:R$3,I;k	ae;A$1,E
C E,r0+16(FP)
Z(c)
ae:A$-1,E
C E,r0+16(FP)
Z(c)
af:A	E,I;Q	a6;ag:C	f,(H)(L);A	f,E;Q	af;ah:A	d,K;A	Y,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn34231(SB);C 32a,E
A	m+0(FP),H
A	32(H),H;A	80a,L;A	E,I;Q	a6;ai:A	P,Y;A	d,P;A	T,d;aj:r$255,Y,T;R$31,T;AZ	an;AK$0,Y,ag;R$162,T;AY	am;R$215,T;AL	ak;J$2,P,d;Q	am;ak:R$251,T;AL	al;J$3,P,d;Q	am;al:AM$1,Y,$1,P;J	d,P,P;J$3,P,d;am:D	d,P;X(H)(P),P;J$1,d,T;R$16,P;AB	ai;A	T,d;A	P,Y;Q	ah;an:D	d,I;X(H)(I),I;R	F,I;k	ag;J$2,P,I;C	I,(H)(L);V$17,Y,K;C	K,(H)(W);R$16,T;u	ao;A$1,E;Q	af;ao:D	I,I;X(H)(I),I;A	I,K;R$32,K;AB	ap;A$1,E;Q	af;ap:r$1,I,K;AJ$3,K,I;Q	a6;aq:J$1,K,K;A	P,L;ar:D	K,P;X(H)(P),P;U	P,ay;J$8,I,T;D	T,T;C(H)(T),Y;N	Y,as;A	f,L;Q	ax;as:D	Y,W;X(H)(W),W;J$12,I,d;D	d,d;r$255,L,F;J$1,Y,L;C(H)(d),j;AK$31,j,av;R	F,W;k	b5;C	L,(H)(T);V$1,j,T;C	T,(H)(d);U	j,at;A$1,G;Q	b8;at:D	L,L;X(H)(L),L;A	L,T;R$32,T;AB	au;A$1,G;Q	b8;au:r$1,L,L;AJ$3,L,L;Q	ax;av:C	K,72a;C	P,76a;R$16,W;AB	b0;aw:A	L,K;A	W,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn34231(SB);C 32a,E
A	m+0(FP),H
A	32(H),L
C	l0+8(FP),I
C	72a,K;C	76a,P;A	L,H;A	E,L
A	m+0(FP),E
ax:AK$0,L,aq;Q	ae;ay:AC$128,L,L;r$255,L,K;Q	a1;az:A	W,G;A	Y,W;A	L,Y;A	G,L;b0:r$255,W,j;R$31,j;AZ	b4;AK$0,W,b5;R$162,j;AY	b3;R$215,j;AL	b1;J$2,Y,L;Q	b3;b1:R$251,j;AL	b2;J$3,Y,L;Q	b3;b2:AM$1,W,$1,Y;J	L,Y,Y;J$3,Y,L;b3:D	L,Y;X(H)(Y),Y;J$1,L,W;R$16,Y;AB	az;A	W,L;A	Y,W;Q	aw;b4:D	L,L;X(H)(L),L;R	F,L;u	b6;b5:C	f,(H)(T);A	f,G;Q	b8;b6:J$2,Y,L;C	L,(H)(T);V$17,W,T;C	T,(H)(d);R$16,j;u	b7;A$1,G;Q	b8;b7:D	L,L;X(H)(L),L;A	L,T;R$32,T;AB	b9;A$1,G;b8:A	G,L;Q	ax;b9:r$1,L,T;AJ$3,T,L;Q	ax

TEXT ·Fn34472(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$72,I,F;D	F,F;A	f,(G)(F);J$12,I,H;D	H,H;A$2,L;AD	L,(G)(H);J$80,I,H;D	H,H;A	f,(G)(H);J$88,I,H;D	H,H;A	f,(G)(H);J$95,I,H;D	H,H;C	f,(G)(H);J$4,I,H;D	H,H;C	f,(G)(H);J$8,I,H;D	H,H;A$26254004,L;C	L,(G)(H);D	I,H;A$25898480,L;C	L,(G)(H);D	K,K;C(G)(K),G;R$0,G;AT	a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	F,88a;A	K,80a;A$524,I;A E,8a;C I,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),F;U	E,a1;C	E,76a;A	F,96a;J$8,E,I;A	K,E;A	f,K;A$516,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);C	76a,F;J$4,F,H;D	H,H;A$32,L;A	96a,P;C	L,(P)(H);J$12,F,H;D	F,L;C	H,(P)(L)
C	l0+8(FP),E
J$76,E,L;D	L,L;C	H,(P)(L);A	88a,H;C	F,(P)(H);A	E,I;a0:A	I,E
C E,r0+16(FP)
Z(c)
a1:A	80a,I;A$7,K;C	K,(F)(I)
C	l0+8(FP),E
J$72,E,I;D	I,I;C	f,(F)(I)
C E,r0+16(FP)
Z(c)
a2:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34507(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;C	80(E),L;C	L,88a;V$32,L,P;C	P,80(E);J$4,I,P;D	P,P;C(H)(P),I;V$8,L,G;C	G,92a;V$12,L,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn34566(SB);C 32a,E;U	E,a5
A	m+0(FP),P
A	32(P),T;C	92a,F;R	F,E;k	a1;C	88a,Y;V$12,Y,W;D	W,W
C	l2+16(FP),I
J$4,I,d;D	d,d;X(T)(d),j;C(T)(W),L;AG$0,j,a0;A$2,W;AD	W,(T)(d);a0:J$8,I,Y;D	Y,Y;C(T)(Y),Y;AD(T)(d),T;AM$5,T,$27,W;R$0,T;w	LT,Y,W,G;A	P,E;A	f,K;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn35518(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a2;C	88a,G;A	P,H;Q	a4;a1:C	88a,H;V$16,H,L;D	L,L;A	L,96a;C	E,(T)(L);V$12,H,L;D	L,L;C(T)(L),F;V$16,H,G;A	P,E
C	l2+16(FP),I
A	f,K;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35513(SB)
A	m+0(FP),H
C	40(H),L;U	L,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	32(H),I;A	96a,K;C(I)(K),K;C	88a,G;V$20,G,F;D	F,F;C	K,(I)(F);a4:A$1,E;Q	a6;a5:C	88a,G
A	m+0(FP),H
A	f,E;a6:C	G,80(H)
C E,r0+24(FP)
Z(c)

TEXT ·Fn34525(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),L;C	80(E),P;V$16,P,T;C	T,80(E);D	G,T;C(L)(T),Y;R$0,Y;AW	a0;A$2,I;Q	a4;a0:J$4,K,Y;D	Y,Y;AA(L)(Y),Y;A	Y,W;A$17,d;AP	d,W;k	a3;AD	Y,Y;AG$1,Y,a1;J$6,K,T;Q	a2;a1:J$16,K,W;D	W,W;C(L)(W),W;U	W,a3;A	W,T;a2:
A	E,m+0(FP)
C	P,92a;J$8,K,W;D	W,W;C(L)(W),W;V$4,P,d;D	d,d;A	d,96a;A$1,j;C	j,(L)(d);J$4,I,d;D	d,d;C(L)(d),d;AM$5,Y,$27,j;J$8,I,l;D	l,l;n(L)(l),F;V$4,P,H;R$0,Y;w	LT,W,j,L;J	L<<1,T,G;A	d,I;A	T,K;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn34571(SB);C 40a,E
A	m+0(FP),L
A	32(L),P;A	96a,T;C(P)(T),P;A	L,E;A	P,I;C	92a,P;Q	a4;a3:A$1,I;C	I,(L)(T);A$2,I;a4:C	P,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn34561(SB),$128-32
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),P;C	80(E),T;V$48,T,Y;C	Y,80(E);J$4,F,Y;D	Y,Y;AA(P)(Y),W;r$1,W,d;r$30,W,W;V$28,T,j;D	j,j;A	j,112a;V$32,T,l;D	l,l;A	l,104a;V$36,T,t;D	t,t;V$20,T,v;D	v,v;A	v,96a;V$12,T,z;D	z,z;R$0,d;A$2,d;w	NE,d,W,W;AD	W,(P)(Y);A	f,(P)(j);C	F,(P)(l);C	I,(P)(t);A	f,(P)(v);n	f,(P)(z);AG$31,H,a0;V	K,G,F;Ag$1,F,$31,F;Q	a1;a0:A	H,F;a1:
A	E,m+0(FP)
C	G,l2+16(FP)
C	L,l5+28(FP)
C	T,88a;V$36,T,I;C	I,92a;R$0,G;w	NE,F,H,K;A	L,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn34544(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a7;N	E,a2;A	32(F),E;Q	a3;a2:A	F,E
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	92a,F
C	l5+28(FP),H
A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn34560(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a7;A	32(L),E;A	L,F;a3:A	112a,I;C(E)(I),I;U	I,a8;A	96a,K;C(E)(K),K;V	I,K,I;Ag$1,I,$31,I;A	104a,K;C(E)(K),K;AI$1,I;Al	a8;J$4,K,G;D	G,G;AA(E)(G),H;A	H,L;AG$4,L,a8;J$12,K,P;D	P,P;C(E)(P),P;r$2,H,T;R$0,T;A$29,T;w	NE,T,P,P;AI$1,I;k	a6;J$16,K,I;D	I,I;C(E)(I),I;AG$1,L,a4;J$6,K,I;a4:R$0,P;AW	a5;A	I,T;Q	ad;a5:A	I,P;Q	ac;a6:R	I,P;w	GT,I,P,I;Q	a9;a7:
Z(c)
a8:C	88a,E;C	E,80(F)
Z(c)
a9:R$1023,I;AT	aa;r$31,H,K;AC	I<<5,K,I;Q	ab;aa:J$8,K,K;D	K,K;C	I,(E)(K);AC$-32,L,I;ab:A$65519,K;r	K,I,I;AD	I,(E)(G);Q	a8;ac:V	P,I,P;Ag$1,P,$31,I;Q	a9;ad:D	I,Y;AA(E)(Y),Y;U	Y,ae;J$2,I,I;J	P<<1,T,Y;R	I,Y;AL	ad;A	T,P;Q	ac;ae:A	T,P;Q	ac

TEXT ·Fn34582(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;J$8,I,G;D	G,G;C(K)(G),G;J$4,I,F;D	F,F;AD(K)(F),F;AM$5,F,$27,H;R$0,F;w	LT,G,H,G;R$0,G;AF	LE,H;AF	EQ,L;AC	L,H,H;N	H,a1;J$16,I,H;D	H,H;C(K)(H),H;AG$1,F,a0;J$6,I,H;a0:A	f,E;Q	a4;a1:A	f,E;a2:
C E,r0+16(FP)
Z(c)
a3:J$2,H,H;A	I,E;a4:D	H,I;AA(K)(I),I;R$256,I;AY	a5;A$8234,F;V	F,I,F;r$65535,F,F;A$65508,L;R	L,F;AY	a2;A$8208,F;V	F,I,I;r$65535,I,I;R$24,I;AB	a6;Q	a2;a5:A	·_consts+2704(SB),F;J	I,F,I;D	I,I;X(K)(I),I;AG$2,I,a2;a6:J$1,E,I;R	I,G;AF	GT,F;AF	HI,L;AP	L,F;k	a3;A	G,E;Q	a2

TEXT ·Fn34671(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ae;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
V$32,G,G;A	32(E),F;C	G,80(E);R$0,K;AT	ab;AG$31,K,a1;J$1,K,G;Q	a7;a1:D	I,G;C(F)(G),G;J$56,G,G;D	G,G;C(F)(G),G;q	56(E),(F,H);s	H,G;AB	a5;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	a4;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a3;a2:C	80(K),I;J$32,I,I;C	I,80(K)
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	32(K),F;J$1,I,G;A	K,E
C	l0+8(FP),I
a7:D	I,H;C(F)(H),H;J$48,H,H;D	H,H;C(F)(H),F;q	56(E),(H,L);s	L,F;AB	a9;J	F<<4,H,F;q(F),(F,y);A	Ty6(SB),H;s	H,F;k	a8;C	G,32a;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a3;C	32a,I;U	I,a2;AI$1,E;k	a6;Q	a2;a8:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	32(K),F;V$1,G,G;A	K,E
C	l0+8(FP),I
A	G,K;ab:D	I,G;C(F)(G),G;J$52,G,G;D	G,G;C(F)(G),G;q	56(E),(F,H);s	H,G;AB	ad;J	G<<4,F,G;q(G),(G,y);A	Ty6(SB),F;s	F,G;k	ac;C	K,36a;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a3;C	36a,G;R$2,G;AY	a2;AI$1,E;k	aa;Q	a2;ac:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn34844(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$4,K,F;D	F,F;J$4,I,H;D	H,H;C(G)(H),H;C(G)(F),F;R$0,H;AW	a0;D	K,K;D	I,I;C(G)(K),K;C(G)(I),I;A	F,E;A	H,L;A	f,P;Q	a4;a0:A	f,E;a1:R	F,E;AU	LT,I;a2:A	I,E
C E,r0+16(FP)
Z(c)
a3:V$1,H,H;V$1,F,F;J$1,K,K;J$1,I,I;a4:U	F,a6;D	I,T;X(G)(T),T;A	T,Y;D	K,W;X(G)(W),W;A	W,d;n	T,T;n	W,W;R	T,W;A$1,T;w	LT,T,P,P;A$-1,W;w	GT,W,P,P;R	Y,d;k	a5;R$1,H;k	a3;A	E,F;A	L,E;Q	a1;a5:A	P,I;Q	a2;a6:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn35313(SB),$160-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	H,100a;V$48,H,L;A	32(E),P;C	L,80(E);N	I,a0;A E,8a;O ·gcasmFwdFn34392(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a8;A	32(I),P
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	100a,H;A	E,I
A	m+0(FP),E
a0:D	F,L;C(P)(L),T;R$0,T;AW	a1;A	f,I;Q	a7;a1:A	L,144a;V$32,H,F;C	F,104a;V$20,H,L;D	L,L;A	f,(P)(L);V$28,H,L;D	L,L;C	K,(P)(L);V$12,H,K;D	K,K;A	K,136a;n	f,(P)(K);D	F,K;A$25895356,F;C	F,(P)(K);V$24,H,K;D	K,K;V$8,H,F;V$4,H,L;D	L,L;A	L,128a;D	F,F;A	F,120a;V$40,H,L;D	L,L;A	L,112a;V$40,H,H;C	H,108a;R$0,G;w	GT,G,f,G;C	G,(P)(K);C	I,(P)(F);A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	128a,F;C	E,(G)(F);A	120a,F;A(G)(F),F;A	112a,H;A	F,(G)(H);A	K,E;C	108a,I;A	f,K;A	f,G;C	104a,F;A	f,H;A	f,L
C	l3+20(FP),P
A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;C P,40a;O ·gcasmFwdFn35303(SB)
A	m+0(FP),K
C	40(K),G;N	G,a8;A	32(K),I;A	144a,G;C(I)(G),F;R$0,F;AW	a2;C	100a,F;A	f,H;Q	a6;a2:C	100a,F;V$16,F,H;D	H,H;A	136a,L;X(I)(L),L;C(I)(H),H;U	L,a3;A$15,L;C	L,(I)(G);Q	a6;a3:
C	l3+20(FP),E
U	E,a6;AK$31,H,a6
C	l2+16(FP),L
R	H,L;AW	a4
C	l1+12(FP),L
J	H,L,L;D	L,L;n	f,(I)(L);C(I)(G),L;AI$124,L;k	a6;A	f,L;Q	a5;a4:A$-124,L;A$15,P;w	EQ,L,P,L;a5:C	L,(I)(G);a6:A	K,E;A	H,I;A	F,H;a7:C	H,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a8:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35318(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	H,64a;V$48,H,L;A	32(E),P;C	L,80(E);N	I,a0;A E,8a;O ·gcasmFwdFn34392(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a8;A	32(I),P
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	64a,H;A	E,I
A	m+0(FP),E
a0:D	F,L;C(P)(L),T;R$0,T;AW	a1;A	f,I;Q	a7;a1:A	L,112a;C	I,68a;V$32,H,F;C	F,72a;V$20,H,L;D	L,L;A	f,(P)(L);V$28,H,L;D	L,L;C	K,(P)(L);V$12,H,K;D	K,K;A	K,104a;n	f,(P)(K);D	F,K;A$25895356,F;C	F,(P)(K);V$24,H,K;D	K,K;V$4,H,F;D	F,F;A	F,96a;V$8,H,F;D	F,F;A	F,88a;V$40,H,F;D	F,F;A	F,80a;V$40,H,F;C	F,76a;R$0,G;w	GT,G,f,G;C	G,(P)(K);A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	96a,F;C	E,(G)(F);A	88a,F;C	68a,H;C	H,(G)(F);A(G)(F),F;A	80a,H;A	F,(G)(H);A	K,E;C	76a,I;C	72a,K;A$1,G
C	l3+20(FP),F
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn35314(SB)
A	m+0(FP),K
C	40(K),G;N	G,a8;A	32(K),I;A	112a,G;C(I)(G),F;R$0,F;AW	a2;C	64a,F;A	f,H;Q	a6;a2:C	64a,F;V$16,F,H;D	H,H;A	104a,L;X(I)(L),L;C(I)(H),H;U	L,a3;A$15,L;C	L,(I)(G);Q	a6;a3:
C	l3+20(FP),E
U	E,a6;AK$31,H,a6
C	l2+16(FP),L
R	H,L;AW	a4
C	l1+12(FP),L
J	H,L,L;D	L,L;n	f,(I)(L);C(I)(G),L;AI$124,L;k	a6;A	f,L;Q	a5;a4:A$-124,L;A$15,P;w	EQ,L,P,L;a5:C	L,(I)(G);a6:A	K,E;A	H,I;A	F,H;a7:C	H,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a8:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35428(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$8,I,H;D	H,H;C(F)(H),H;D	H,L;C(F)(L),L;R	L,K;Al	a0;J$16,I,I;D	I,I;C(F)(I),I;V$1,I,L;R$2,I;Al	a2;J	I<<2,H,I;V$8,I,I;D	I,I;C(F)(I),I;R	I,K;AQ	a2;AM$1,L,$31,I;U	I,a2;A	f,E;Q	a5;a0:R	L,G;AF	LT,I;a1:A	I,E
C E,r0+24(FP)
Z(c)
a2:AG$0,L,a3;A	f,I;Q	a1;a3:J	L<<2,H,I;D	I,I;C(F)(I),L;Q	a0;a4:A	I,P;A	L,I;A	P,L;a5:J	I<<2,H,P;D	P,P;C(F)(P),P;R	P,K;Al	a6;A	I,E;a6:Al	a7;A	L,I;a7:J	I,E,L;AM$1,L,$31,L;R	L,E;k	a4;A	I,L;Q	a2

TEXT ·Fn3550(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	G,a0;A	f,I;A$8989971,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a1;A	f,E
C E,r0+24(FP)
Z(c)
a0:A	32(E),I;D	K,K;A	K,80a;C(I)(K),I;C	I,72a;A E,8a;O ·gcasmFwdFn11445(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a1;C	E,76a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn13459(SB)
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(K),I;A	80a,K;C(I)(K),G;D	G,G;C(I)(G),F;J$1,F,F;C	F,(I)(G);C	76a,E;J$56,E,G;D	G,G;A$776,F;C	F,(I)(G);C(I)(K),K;J$48,E,G;D	G,G;C	K,(I)(G);J$80,E,K;D	K,K;C	72a,G;V$16,G,F;C	F,(I)(K);J$64,E,K;D	K,K;A$21355392,F;C	F,(I)(K);V$8,G,K;D	K,K;C(I)(K),G;N	G,a3;A$-1,G;Q	a4;a3:J$88,G,G;D	G,G;C(I)(G),G;D	G,G;A	·_consts+264(SB),F;J	G>>28,F,G;D	G,G;n(I)(G),G;a4:J$84,E,F;D	F,F;R$2,G;AF	EQ,G;n	G,(I)(F);C(I)(K),K;N	K,a5;A	f,K;Q	a6;a5:J$108,K,K;D	K,K;C(I)(K),K;a6:J$120,E,G;D	G,G;A	f,(I)(G);J$112,E,G;D	G,G;C	f,(I)(G);J$104,E,G;D	G,G;C	f,(I)(G);J$88,E,G;D	G,G;C	K,K;A	K,(I)(G)
C E,r0+24(FP)
Z(c)

TEXT ·Fn35715(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;AG$31,G,a0;A$-1,I;Q	a7;a0:AM$28,K,$4,F;A	32(E),H;r$268435455,K,K;R$8,F;k	a3;N	K,a1;A$-1,I;Q	a7;a1:J$4,I,I;D	I,I;C(H)(I),I;J	K<<2,I,I;D	I,K;C(H)(K),K;R	K,G;Al	a2;A$-1,I;Q	a7;a2:J	G<<2,I,I;J$4,I,I;D	I,I;C(H)(I),E
C E,r0+24(FP)
Z(c)
a3:R$9,F;k	a6;J$8,I,F;D	F,F;C(H)(F),F;J	K<<1,F,K;D	K,F;AA(H)(F),F;R	F,G;AY	a4;A$-1,I;Q	a7;a4:J	G<<1,K,K;J$2,K,K;D	K,K;AA(H)(K),K;J$32,I,G;D	G,G;C(H)(G),G;R	G,K;Al	a5;J$28,I,I;D	I,I;C(H)(I),I;V	G,K,G;J	I,G,K;a5:AC$1610612736,K,I;Q	a7;a6:A$-1,I;a7:A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35798(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;N	I,a0;A	f,I;Q	ac;a0:N	K,a1;A	f,I;Q	ac;a1:A	32(E),G;D	I,F;C(G)(F),F;A$878368812,H;R	H,F;u	a2;A	f,I;Q	ac;a2:D	K,F;C(G)(F),F;R	H,F;u	a3;A	f,I;Q	ac;a3:J$52,I,F;D	F,F;C(G)(F),F;J$52,K,H;D	H,H;C(G)(H),L;R	F,L;u	a4;A	f,I;Q	ac;a4:J$60,I,L;D	L,L;C(G)(L),L;J$60,K,P;D	P,P;C(G)(P),P;R	L,P;u	a5;A	f,I;Q	ac;a5:
A	E,m+0(FP)
J$40,I,L;D	L,L;C(G)(L),L;J$28,I,P;D	P,P;C(G)(P),P;R	L,P;Al	a6;J$32,I,F;D	F,F;A(G)(F),F;J	L,F,F;Q	a7;a6:J$40,F,F;D	F,F;C(G)(F),G;q	56(E),(F,L);s	L,G;AB	ag;J	G<<4,F,G;q(G),(G,y);A	Ty14(SB),F;s	F,G;k	af
C	K,l1+12(FP)
A	H,48a;A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a9;A	32(K),G
C	l1+12(FP),K
A	48a,H;A	E,F
A	m+0(FP),E
a7:J$40,K,L;D	L,L;C(G)(L),L;J$28,K,P;D	P,P;C(G)(P),P;R	L,P;Al	a8;J$32,K,I;D	I,I;A(G)(I),I;A	L,K;J	K,I,I;Q	ab;a8:C(G)(H),H;J$40,H,H;D	H,H;C(G)(H),G;q	56(E),(H,L);s	L,G;AB	ae;J	G<<4,H,G;q(G),(G,y);A	Ty14(SB),I;s	I,G;k	ad;A	F,40a;A(y),G;A	K,I;O(G)
A	m+0(FP),K
C	40(K),K;U	K,aa;a9:A	f,E
C E,r0+16(FP)
Z(c)
aa:A	40a,F;A	E,I;ab:s	F,I;AF	EQ,I;ac:A	I,E
C E,r0+16(FP)
Z(c)
ad:A	G,E;A	Ty1(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:A	G,E;A	F,I;A	Ty1(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);AS$0

TEXT ·Fn35801(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a7;A	32(E),G;D	I,F;C(G)(F),H;A$878368812,L;R	L,H;k	a6;J$4,I,H;D	H,H;C(G)(H),L;AG$2,L,a5
A	E,m+0(FP)
C	I,l0+8(FP)
A	F,80a;A	H,72a;J$52,I,P;D	P,P;A	P,64a;C(G)(P),T;J$48,T,T;D	T,T;C(G)(T),T;U	T,a0;q	56(E),(G,L);s	L,T;AB	a9;J	T<<4,G,G;q(G),(G,y);A	Ty7(SB),L;s	L,G;k	a8;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),G;A	72a,K;C(G)(K),L
C	l0+8(FP),I
A	80a,F;A	K,H;A	64a,P;a0:r$-5,L,K;C	K,(G)(H);AG$1,L,a1;J$56,I,K;D	K,K;A	K,56a;C(G)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),G;A	56a,F;C	f,(G)(F)
C	l0+8(FP),I
J$24,I,F;D	F,F;C	f,(G)(F);A	72a,F;C(G)(F),H;r$-3,H,K;C	K,(G)(F);A	80a,F;A	64a,P;a1:C	f,(G)(P);AG$0,K,a4;C	f,(G)(F);A E,8a;C I,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),K;U	K,a3;a2:
Z(c)
a3:
Z(c)
a4:
Z(c)
a5:
Z(c)
a6:
Z(c)
a7:
Z(c)
a8:A	G,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);AS$0

TEXT ·Fn35805(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	G,H;C(F)(H),L;R$0,L;AW	a0;A	f,E;Q	a1;a0:J$12,K,L;D	L,L;C(F)(L),L;R$0,L;AT	a3
A	E,m+0(FP)
C	K,l1+12(FP)
A	H,64a;A$64,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn35800(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),I;A	64a,K;C(I)(K),K;R$0,K;AT	a1;J$60,E,K;D	K,K
C	l1+12(FP),G
C	G,(I)(K);J$52,E,K;D	K,K;A$26275256,F;C	F,(I)(K);J$8,E,K;D	K,K;C	f,(I)(K);J$88,E,K;D	K,K;A$-1,F;A	F,(I)(K);J$32,E,K;D	K,K;A	F,(I)(K);J$40,E,K;D	K,K;A$1,F;A	F,(I)(K);J$16,E,K;D	K,K;A	f,(I)(K);J$28,E,K;D	K,K;A$1,F;C	F,(I)(K);J$16,G,K;D	K,K;C(I)(K),K;J$80,E,G;D	G,G;A	K,(I)(G);J$56,E,K;D	K,K;C(I)(K),K;J$64,E,G;D	G,G;C	K,(I)(G);J$48,E,G;D	G,G;C	K,(I)(G);J$68,E,G;D	G,G;J$32,K,K;C	K,(I)(G);a1:
C E,r0+24(FP)
Z(c)
a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A$16,I;C	I,(F)(H);A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36062(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;V$16,H,L;A	32(E),P;C	L,80(E);U	I,a4;U	G,a3;D	I,L;AA(P)(L),L;R$2,L;k	a2;J$24,I,F;D	F,F;C(P)(F),F;R	F,G;AL	a0;A$-1,I;Q	a1;a0:
C	K,l1+12(FP)
C	H,68a;V$8,H,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn36056(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),I;C	68a,K;V$8,K,F;D	F,F;C(I)(F),F
C	l1+12(FP),H
D	H,H;C	F,(I)(H);A	K,H;A	E,I;A	G,E;a1:C	H,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a2:A$9560245,I;A$9132116,K;A$721,G;A$8491772,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5;O Hp4(SB);Q	a8;a3:A$9260364,I;A$9132116,K;A$720,G;A$8491772,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5;O Hp4(SB);Q	a7;a4:A$9260470,I;A$9132116,K;A$719,G;A$8491772,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5;O Hp4(SB);Q	a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:Q	a6;a7:Q	a7;a8:Q	a8

TEXT ·Fn36151(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),L;D	I,P;C(L)(P),T;R	T,K;AL	a0;A	f,E;Q	a8;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
A	P,64a;A	f,I;A	f,Y;Q	a2;a1:A	G,E;A	T,G;A	L,T;A	H,I;A	P,Y
C	l4+24(FP),H
A	64a,P;A	F,L
C	l3+20(FP),F
a2:J$20,F,W;D	W,W;C(L)(W),L;q	56(E),(W,d);s	d,L;AB	af;J	L<<4,W,L;q(L),(L,y);A	Ty10(SB),W;s	W,L;k	ae;C	Y,48a;C	I,56a;C	T,60a;A(y),G;A	T,I;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a9;A	32(G),F
C	l3+20(FP),H
D	H,L;C(F)(L),F;q	56(G),(L,P);s	P,F;AB	ad;J	F<<4,L,F;q(F),(F,y);A	Ty6(SB),I;s	I,F;k	ac;C	E,52a;A(y),K;A	G,E;C	60a,I;O(K)
A	m+0(FP),K
C	40(K),G;N	G,a9;A	32(K),G;C	52a,I;R$127,I;AL	a7
C	l3+20(FP),F
J$48,F,H;D	H,H;C(G)(H),G;q	56(K),(H,L);s	L,G;AB	ab;J	G<<4,H,G;q(G),(G,y);A	Ty10(SB),H;s	H,G;k	aa;C	E,44a;A(y),G;A	K,E;A$4,K;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a9;A	32(G),F;U	E,a6;C	52a,H;R$55,H;AL	a5;A$47,L;V	H,L,L;AM$3,L,$29,L;C	56a,P;R	L,P;AL	a4;J	P<<3,H,H;C	60a,L;C	44a,P;J	P,L,L;V$48,H,H
C	l1+12(FP),K
R	L,K;AZ	a3;C	48a,P;J$1,P,P
C	l2+16(FP),T
R	P,T;AL	a1;A	64a,P;A	L,T;A	H,E
C	l4+24(FP),H
A	F,L;Q	a8;a3:A	64a,P;A	L,T;A	H,E
C	l4+24(FP),H
A	F,L;Q	a8;a4:A$-200,E
C E,r0+32(FP)
Z(c)
a5:
C	l4+24(FP),H
A	64a,P;A	F,L;C	60a,T;C	56a,E;Q	a8;a6:
C	l4+24(FP),H
A	64a,P;A	F,L;C	60a,T;C	56a,E;Q	a8;a7:
C	l4+24(FP),H
A	64a,P;A	G,L;C	60a,T;C	56a,E;a8:C	T,(L)(P);D	H,I;C	E,(L)(I);A	f,E
C E,r0+32(FP)
Z(c)
a9:A	f,E
C E,r0+32(FP)
Z(c)
aa:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	L,E;A	W,I;A	Ty1(SB),K;O	Tsig(SB);af:O	Tbnd(SB);AS$0

TEXT ·Fn36157(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;C	80(E),L;V$16,L,P;C	P,80(E);J$44,I,P;D	P,P;C(H)(P),P;V$12,L,T;D	T,T;C	f,(H)(T);J$84,P,P;D	P,P;C(H)(P),P;U	P,a3
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	L,76a;A	T,80a;V$4,L,F;D	F,F;C	G,(H)(F);V$8,L,F;D	F,F;C	K,(H)(F);V$8,L,K;V$12,L,G;A	P,I;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn36271(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;A	32(F),I;A	80a,K;C(I)(K),K;U	K,a2;J$8,K,G;D	G,G;C(I)(G),G;N	G,a0;A	F,E;C	76a,L;Q	a4;a0:R$1,G;k	a1
C	l3+20(FP),H
D	H,H;J$16,K,K;C	K,(I)(H);A	F,E;C	76a,L;A$1,G;Q	a4;a1:J$20,K,K;D	K,K;C(I)(K),K
C	l3+20(FP),H
D	H,H;C	K,(I)(H);A	F,E;C	76a,L;Q	a4;a2:A	F,E
C	l1+12(FP),K
C	l2+16(FP),G
C	76a,L;A	I,H
C	l0+8(FP),I
a3:J$40,I,F;D	F,F;C	G,(H)(F);J$36,I,I;D	I,I;C	K,(H)(I);A$-217,G;a4:C	L,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a5:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36164(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$160,K,F;D	F,F;C(G)(F),H;AK$1,H,a4;AC$2,H,H;C	H,(G)(F);AG$7,I,a0;J$44,K,F;D	F,F;C(G)(F),F;J$72,F,F;D	F,F;C(G)(F),H;AC$128,H,H;C	H,(G)(F);r$384,I,F;R$384,F;u	a3;a0:AG$15,I,a1;J$44,K,F;D	F,F;C(G)(F),F;J$72,F,H;D	H,H;C(G)(H),L;AC$32768,L,L;C	L,(G)(H);J$80,F,F;D	F,F;C(G)(F),H;A$-1074790402,L;r	L,H,H;AC$1,H,H;C	H,(G)(F);a1:AG$4,I,a2;J$44,K,I;D	I,I;C(G)(I),I;J$72,I,I;D	I,I;C(G)(I),K;AC$16,K,K;C	K,(G)(I);a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A$-403,E
C E,r0+16(FP)
Z(c)
a4:A$-120,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn36283(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),K;A	K,64a;C	80(E),G;C	G,52a;V$16,G,F;C	F,80(E);V$4,G,G;D	G,G;A	G,56a;C	I,(K)(G);A$2,E;A$3,I;U I,gcasmdivs76;AI$1,I;u gcasmdivs76;Aw I,E,E;B gcasmdivd76;gcasmdivs76:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd76:C	52a,K;J	E<<2,K,K;V$4,K,K;D	K,K;A	64a,G;C(G)(K),K;D	K,K;J	E<<1,E,F;A$2,H;V	F,H,F;A$16,H;V	F<<3,H,F;C	F,F;r$31,F,F;Am	F,K,K;r$255,K,K;A	·_consts+2712(SB),F;J	K<<1,F,K;D	K,K;AA(G)(K),K;AD	K,46a;A$1,E;A$3,I;U I,gcasmdivs176;AI$1,I;u gcasmdivs176;Aw I,E,E;B gcasmdivd176;gcasmdivs176:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd176:AA	46a,K;C	K,48a;C	52a,K;J	E<<2,K,K;V$4,K,K;D	K,K;A	64a,G;C(G)(K),K;D	K,K;J	E<<1,E,F;A$1,H;V	F,H,F;A$16,H;V	F<<3,H,F;C	F,F;r$31,F,F;Am	F,K,K;r$255,K,K;A	·_consts+2720(SB),F;J	K<<1,F,K;D	K,K;AA(G)(K),K;AD	K,46a;A	f,E;A$3,I;U I,gcasmdivs284;AI$1,I;u gcasmdivs284;Aw I,E,E;B gcasmdivd284;gcasmdivs284:S(E,I),8a;O Hp49(SB);C 16a,E;gcasmdivd284:AA	46a,K;C	52a,G;J	E<<2,G,F;V$4,F,F;D	F,F;A	64a,H;C(H)(F),F;D	F,F;J	E<<1,E,L;A	f,P;V	L,P,L;A$16,T;V	L<<3,T,L;C	L,L;r$31,L,L;Am	L,F,F;r$255,F,F;A	·_consts+2728(SB),L;J	F<<1,L,F;D	F,F;AA(H)(F),F;C	48a,L;J	K,L,K;J	F,K,K;R$2248,K;AZ	a0;A	f,I;Q	a2;a0:A	56a,I;C(H)(I),I;A	·_consts+2736(SB),F;J	K<<3,F,F;D	F,F;C(H)(F),F;R	I,F;k	a1;A	·_consts+2744(SB),I;J	K<<3,I,I;D	I,I;AD(H)(I),I;AK$31,I,a1;Af$3,K,I;A$26554112,K;J	K,I,I;Q	a2;a1:A	f,I;a2:
A	m+0(FP),K
C	G,80(K);A	I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn36548(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
A	32(E),F;J$4,I,H;D	H,H;C(F)(H),L;U	L,a1
C	I,l0+8(FP)
A	H,64a;A	f,K;Q	a7;a0:
Z(c)
a1:J$104,I,H;D	H,H;C(F)(H),H;U	H,a2;J$508,H,L;D	L,L;J$496,H,P;D	P,P;C(F)(P),P;q	56(E),(T,Y);C(F)(L),G;s	Y,P;AB	a5;J	P<<4,T,F;q(F),(F,y);A	Ty2(SB),L;s	L,F;k	a4;A(y),F;A	I,K;A	H,I;O(F)
A	m+0(FP),F
C	40(F),F;N	F,a3
Z(c)
a2:A E,8a;C I,16a;O ·gcasmFwdFn38023(SB);Q	a0;a3:
Z(c)
a4:A	F,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:J$384,K,I;A	H,K;a7:C	I,60a;C	K,56a;A E,8a;C I,16a;O ·gcasmFwdFn36468(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F;C	60a,K;D	K,H;X(F)(H),L;A	L,P;AK$0,P,a8;r$252,L,L;n	L,(F)(H);Q	aa;a8:J$104,K,H;D	H,H;C(F)(H),I;N	I,a9;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F;C	60a,K;Q	aa;a9:J$508,I,H;D	H,H;J$496,I,L;D	L,L;C(F)(L),L;q	56(E),(P,T);C(F)(H),G;s	T,L;AB	ac;J	L<<4,P,F;q(F),(F,y);A	Ty2(SB),H;s	H,F;k	ab;A(y),F;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	60a,K;aa:C	56a,H;J$1,H,H;A	64a,L;C(F)(L),P;R	H,P;AL	a6
C	l0+8(FP),I
Q	a1;ab:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);AS$0

TEXT ·Fn36690(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	K,96a;V$48,K,K;C	K,80(E);A E,8a;C I,16a;O ·gcasmFwdFn36688(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;AG$31,E,a0;C	96a,G;A$-1,I;Q	a6;a0:
C	l3+20(FP),E
AG$31,E,a1;A	K,E
C	l0+8(FP),I
A$8960644,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	F,K;C	96a,G;A$-1,I;Q	a6;a1:A	32(K),Y;C	96a,W;V$24,W,d;D	d,d
C	l1+12(FP),j
C	j,(Y)(d);V$32,W,d;D	d,d;A$4294967300,j;A	j,(Y)(d);V$12,W,d;D	d,d;C	E,(Y)(d);V$20,W,d;D	d,d;A	j,(Y)(d)
C	l0+8(FP),I
J$768,I,d;D	d,d;C(Y)(d),d;J$44,d,d;D	d,d;C(Y)(d),Y;V$36,W,H;V$32,W,P
C	l2+16(FP),G
A	E,F;A	f,L;A$2,T;A	K,E;A	Y,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn36662(SB);C 48a,E
A	m+0(FP),Y
C	40(Y),W;N	W,a4;N	E,a2;A$7,K;Q	a3;a2:A	32(Y),K;J$28,E,G;D	G,G;C(K)(G),K;a3:C	K,100a;A	E,I;A	Y,E;A E,8a;C I,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	32(K),I;C	96a,G;V$36,G,F;D	F,F;C(I)(F),I;C	100a,F;R$1,F;A$-1,F;w	NE,F,I,I;a6:C	G,80(K);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36753(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	au;a0:
A	E,m+0(FP)
A	32(E),L;V$32,H,H;C	H,80(E);A	·_consts+2752(SB),H;C(L)(H),H;U	H,a1;q	56(E),(L,P);s	P,H;AB	at;J	H<<4,L,H;q(H),(H,y);A	Ty5(SB),L;s	L,H;k	as;A(y),H;A	F,G;O(H)
A	m+0(FP),F
C	40(F),H;N	H,ah;A	E,I;A	F,E;Q	ak;a1:U	F,a2;J$100,F,G;D	G,G;C(L)(G),F;N	F,a3;a2:D	I,I;n	f,(L)(I);A	f,I;Q	ak;a3:
C	I,l0+8(FP)
C	K,l1+12(FP)
A	G,72a;C	F,68a;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$1,E,K
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),F
R	K,F;AY	a4;C	68a,I;Q	a5;a4:A	·_consts+1008(SB),F;C(G)(F),I;A$9765956,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn36870(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,ah;A	32(E),G;A	72a,H;C(G)(H),F;A	F,I
C	l1+12(FP),F
a5:
C	l0+8(FP),H
AJ	I,H,L;AP$3,L;u	a6;A	F,K;A	H,L;Q	an;a6:R$0,F;AF	NE,L;AP$3,I;k	a7;A	H,P;A	F,T;A	L,Y;A	I,L;Q	af;a7:N	F,a8;A	H,P;A	F,T;A	L,Y;A	I,L;Q	af;a8:D	I,L;X(G)(L),L;D	H,P;n	L,(G)(P);U	L,ag;J$1,I,L;J$1,H,P;V$1,F,T;AP$3,L;u	a9;R$1,F;k	aa;a9:R$1,F;AF	NE,Y;Q	af;aa:D	L,L;X(G)(L),L;D	P,Y;n	L,(G)(Y);U	L,ai;J$2,I,L;J$2,H,P;V$2,F,T;AP$3,L;u	ab;R$2,F;k	ac;ab:R$2,F;AF	NE,Y;Q	af;ac:D	L,L;X(G)(L),L;D	P,Y;n	L,(G)(Y);U	L,ai;J$3,I,L;J$3,H,P;V$3,F,T;AP$3,L;u	ad;R$3,F;k	ae;ad:R$3,F;AF	NE,Y;Q	af;ae:D	L,L;X(G)(L),L;D	P,Y;n	L,(G)(Y);U	L,ai;V$4,F,K;J$4,H,P;J$4,I,I;R$4,F;AF	NE,L;A	K,T;A	L,Y;A	I,L;af:U	Y,al;D	L,Y;X(G)(Y),Y;U	Y,ai;R$4,T;AB	am;A	F,K;A	T,F;A	P,H;A	L,I
C	l0+8(FP),L
Q	an;ag:A	F,T;A	H,P;Q	ai;ah:A	f,E
C E,r0+24(FP)
Z(c)
ai:U	T,aj;A	G,80a;A	P,I;A	f,K;A	T,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB)
A	m+0(FP),E
A	80a,G
C	l1+12(FP),F
C	l0+8(FP),H
aj:J	H,F,K;V$1,K,K;D	K,K;n	f,(G)(K);A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;A	E,I
A	m+0(FP),E
ak:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)
al:A	f,T;Q	ai;am:D	L,Y;C(G)(Y),Y;A$16843008,W;V	Y,W,d;AC	Y,d,d;A$-2139062144,j;r	j,d,d;A$2139062144,j;AI	j,d;k	ao;D	P,d;C	Y,(G)(d);V$4,T,T;J$4,P,P;J$4,L,L;R$3,T;AL	am;A	F,K;A	T,F;A	P,H;A	L,I
C	l0+8(FP),L
an:N	F,aq;A	K,F;A	H,P;A	L,H;Q	al;ao:A	F,K;A	P,H;A	L,I;A	T,F
C	l0+8(FP),L
Q	aq;ap:V$1,F,F;J$1,I,I;aq:D	I,P;X(G)(P),P;D	H,T;n	P,(G)(T);U	P,ar;J$1,H,H;R$1,F;k	ap;A	K,F;A	H,P;A	L,H;Q	al;ar:A	F,T;A	H,P;A	K,F;A	L,H;Q	ai;as:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);at:O	Tbnd(SB);au:Q	au

TEXT ·Fn36817(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;D	I,F;X(G)(F),F;A	F,H;R$142,H;k	a4;R$4,K;AQ	a0;A$-1,E;Q	a9;a0:J$1,I,K;D	K,K;X(G)(K),K;J$88,K,K;r$255,K,K;R$249,K;AB	a1;A$-1,E;Q	a9;a1:J$2,I,K;D	K,K;X(G)(K),K;J$95,K,K;r$255,K,K;R$93,K;AZ	a2;A$-1,E;Q	a9;a2:J$3,I,I;D	I,I;X(G)(I),I;J$95,I,I;r$255,I,I;R$94,I;AY	a3;A$-1,E;Q	a9;a3:A$4,E;Q	a9;a4:R$143,H;k	a5;A$-1,E;Q	a9;a5:n	F,F;AK$31,F,a6;A$1,E;Q	a9;a6:R$2,K;AQ	a7;A$-1,E;Q	a9;a7:J$1,I,I;D	I,I;X(G)(I),I;J$95,I,I;r$255,I,I;R$93,I;AZ	a8;A$-1,E;Q	a9;a8:A$2,E;a9:
C E,r0+16(FP)
Z(c)

TEXT ·Fn36912(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,84a;V$208,H,I;C	I,76a;C	I,80(E);V$136,H,L;D	L,L;A	f,(F)(L);V$144,H,L;D	L,L;A	f,(F)(L);A	·_consts+2760(SB),L;A(F)(L),L;D	I,P;A	L,(F)(P);A	·_consts+2768(SB),L;A(F)(L),L;V$200,H,P;D	P,P;A	L,(F)(P);A	·_consts+2776(SB),L;A(F)(L),L;V$192,H,P;D	P,P;A	L,(F)(P);A	·_consts+2784(SB),L;A(F)(L),L;V$184,H,P;D	P,P;A	L,(F)(P);A	·_consts+2792(SB),L;A(F)(L),L;V$176,H,P;D	P,P;A	L,(F)(P);A	·_consts+2800(SB),L;A(F)(L),L;V$168,H,P;D	P,P;A	L,(F)(P);A	·_consts+2808(SB),L;A(F)(L),L;V$160,H,P;D	P,P;A	L,(F)(P);A	·_consts+2816(SB),L;A(F)(L),L;V$152,H,H;D	H,H;A	L,(F)(H);A$32,G;A E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn36909(SB)
A	m+0(FP),E
A	32(E),F;C	80(E),H;C	H,80a;V$704,H,L;C	L,72a;C	L,80(E);C	84a,P;V$136,P,T;D	T,T;A	T,88a;C(F)(T),Y;AM$3,Y,$7,Y;J	P,Y,W;V$128,P,d;C	d,68a;V$128,W,I;R$112,Y;AY	a0;A$128,F;V	Y,F,G;A$26718608,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	80a,F;V$64,F,F
A	m+0(FP),E
C	76a,I;C	68a,K;C	72a,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36910(SB)
A	m+0(FP),E
A	32(E),F;A	F,96a;C	68a,I;A	f,K;A$112,G;A E,8a;S(I,K),16a;C G,24a;O Hp75(SB);A	96a,E;Q	a1;a0:A	F,96a;A$112,F;V	Y,F,G;A$26718608,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);A	96a,E;a1:C	84a,H;V$144,H,L;D	L,L;A(E)(L),L;V$16,H,P;D	P,P;Af$56,L,T;r$65280,L,Y;AC	Y<<40,T,T;r$16711680,L,Y;r$4278190080,L,W;Af$8,W,W;AC	Y<<24,W,Y;AC	T,Y,T;Am$8,L,Y;r$4278190080,Y,Y;Am$24,L,W;r$16711680,W,W;AC	Y,W,Y;Am$40,L,W;r$65280,W,W;AC	L>>56,W,L;AC	Y,L,L;AC	T,L,L;A	L,(E)(P);A	88a,L;A(E)(L),L;V$8,H,H;D	H,H;Af$56,L,P;r$65280,L,T;AC	T<<40,P,P;r$16711680,L,T;r$4278190080,L,Y;Af$8,Y,Y;AC	T<<24,Y,T;AC	P,T,P;Am$8,L,T;r$4278190080,T,T;Am$24,L,Y;r$16711680,Y,Y;AC	T,Y,T;Am$40,L,Y;r$65280,Y,Y;AC	L>>56,Y,L;AC	T,L,L;AC	P,L,L;A	L,(E)(H);C	80a,H;V$64,H,F
A	m+0(FP),E
C	76a,I;C	68a,K;C	72a,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn36910(SB)
A	m+0(FP),E
A	32(E),H
C	l0+8(FP),L
C	84a,P;A	f,I;Q	a3;a2:J$8,I,I;a3:J	P,I,G;V$208,G,G;D	G,G;A(H)(G),G;J	L,I,F;D	F,F;Af$56,G,T;r$65280,G,Y;AC	Y<<40,T,T;r$16711680,G,Y;r$4278190080,G,W;Af$8,W,W;AC	Y<<24,W,Y;AC	T,Y,T;Am$8,G,Y;r$4278190080,Y,Y;Am$24,G,W;r$16711680,W,W;AC	Y,W,Y;Am$40,G,W;r$65280,W,W;AC	G>>56,W,G;AC	Y,G,G;AC	T,G,G;A	G,(H)(F);R$56,I;k	a2;C	72a,I;A$704,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37037(SB)
A	m+0(FP),E
C	76a,I;A$208,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37037(SB);C	84a,G
A	m+0(FP),F
C	G,80(F)
Z(c)

TEXT ·Fn37011(SB),$192-52
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A l2+16(FP),G
C l3+24(FP),F
A l4+32(FP),H
C l5+40(FP),L
C	80(E),P;V$64,P,T;A	32(E),Y;C	T,80(E);CBZ	G,a0
A	E,m+0(FP)
C	P,40a;C	T,32a;V$56,P,W;D	W,W;A$7719281312240119090,d;A	d,(Y)(W);D	T,W;A$3684054920433006693,d;A	d,(Y)(W);V$16,P,d;D	d,d;A	H,(Y)(d);D	L,H;C(Y)(H),H;V$48,P,d;D	d,d;C	H,(Y)(d);D	F,F;A(Y)(F),F;V$8,P,H;D	H,H;A	F,(Y)(H);J$4,L,F;D	F,F;A(Y)(F),F;V$44,P,H;D	H,H;A	F,(Y)(H);J$12,L,F;D	F,F;A(Y)(F),F;V$36,P,H;D	H,H;A	F,(Y)(H);J$20,L,F;D	F,F;A(Y)(F),F;V$28,P,H;D	H,H;A	F,(Y)(H);J$28,L,F;D	F,F;C(Y)(F),F;V$20,P,H;D	H,H;C	F,(Y)(H);C	80(E),F;C	F,64a;V$4,P,H;D	H,H;V$8,P,L;D	L,L;V$12,P,d;D	d,d;A	d,168a;V$16,P,j;D	j,j;A	j,160a;V$20,P,l;D	l,l;V$24,P,t;D	t,t;V$28,P,v;D	v,v;V$32,P,z;D	z,z;V$36,P,AE;D	AE,AE;V$40,P,AO;D	AO,AO;V$44,P,AN;D	AN,AN;V$48,P,Ac;D	Ac,Ac;V$52,P,Aa;D	Aa,Aa;V$56,P,Aj;D	Aj,Aj;V$60,P,An;D	An,An;V$64,F,R25;C	R25,28a;C(Y)(H),H;C	H,140a;C(Y)(L),L;C	L,136a;C(Y)(d),y;C(Y)(j),P;C(Y)(l),l;C	l,132a;C(Y)(t),t;C	t,128a;C(Y)(v),v;C	v,124a;C(Y)(z),z;C	z,120a;C(Y)(AE),AE;C	AE,116a;C(Y)(AO),AO;C	AO,112a;C(Y)(AN),AN;C	AN,108a;C(Y)(Ac),Ac;C	Ac,104a;C(Y)(Aa),Aa;C	Aa,100a;C(Y)(Aj),Aj;C	Aj,96a;C(Y)(An),An;C	An,92a;C(Y)(W),W;C	W,88a;C	f,84a;Q	a2;a0:C	P,80(E);A	f,E;J$184,RSP,R29
C E,r0+48(FP)
Z(c)
a1:C	36a,E;J$64,E,E;J$64,I,I;V$64,d,d;C	64a,F;A	W,H;C	136a,L;A	v,W;A	160a,j;A	P,l;C	128a,t;C	124a,v;C	120a,z;C	116a,AE;A	G,AO;C	108a,AN;C	104a,Ac;C	100a,Aa;C	96a,Aj;C	92a,An;C	28a,R25;A	d,G;A	K,P;A	T,y;A	E,K
A	m+0(FP),E
C	32a,T;A	168a,d;a2:s$63,G;AL	a5;V$8,F,T;D	T,T;A	f,(Y)(T);V$16,F,T;D	T,T;A	f,(Y)(T);V$24,F,T;D	T,T;A	f,(Y)(T);V$32,F,T;D	T,T;A	f,(Y)(T);V$40,F,T;D	T,T;A	f,(Y)(T);V$48,F,T;D	T,T;A	f,(Y)(T);V$56,F,T;D	T,T;A	f,(Y)(T);D	R25,T;A	f,(Y)(T);A	f,T;Q	a4;a3:A	160a,j;a4:J	K,T,E;D	E,E;X(Y)(E),E;J	F,T,j;V$64,j,j;D	j,j;n	E,(Y)(j);J$1,T,T;D	T,j;s	j,G;AL	a3
A	m+0(FP),E
C	32a,T;A	160a,j;C	I,84a;A	R25,K;A	K,I;a5:C	P,20a;C	y,24a;A	E,176a;A$-20,E;C	E,68a;A	176a,E;Q	a7;a6:J$2,y,y;C	y,68a;A	Aj,y;A	Aa,Aj;A	T,Aa;C	32a,T;A	AN,T;A	v,AN;A	Ac,v;A	T,Ac;C	32a,T;A	AO,T;A	t,AO;A	L,t;A	T,L;C	32a,T;a7:J	W,Ac,W;AJ	W,P,P;J	Aa,AE,Aa;AJ	Aa,H,H;J	Aj,AO,Aj;AJ	Aj,L,L;J	An,AN,An;AJ	An,y,y;AV$16,P,P;J	z,P,z;AJ	Ac,z,Ac;AV$20,Ac,Ac;J	W,Ac,W;AJ	W,P,P;AV$24,P,P;J	P,z,z;AJ	Ac,z,Ac;AV$25,Ac,Ac;AV$16,H,H;J	H,l,l;AJ	l,AE,AE;AV$20,AE,AE;J	AE,Aa,Aa;J	Ac,Aa,T;AJ	H,Aa,H;AV$16,L,L;J	L,t,t;AJ	t,AO,AO;AV$20,AO,AO;J	AO,Aj,Aa;AJ	L,Aa,L;AV$24,L,L;AJ	T,L,Aj;J	L,t,L;AJ	AO,L,t;AV$16,Aj,AO;AV$16,y,Aj;J	v,Aj,v;AJ	AN,v,AN;AV$20,AN,AN;J	An,AN,An;AJ	An,Aj,Aj;AV$24,Aj,Aj;J	Aj,v,v;J	AO,v,y;AJ	Ac,y,Ac;AJ	AN,v,v;AV$20,Ac,AN;J	T,AN,T;AJ	AO,T,AO;AV$24,AO,AO;J	AO,y,Ac;AJ	AN,Ac,AN;AV$25,AN,AN;AV$24,H,H;J	H,l,l;AJ	AE,l,AE;AV$25,AE,AE;J	AE,Aa,Aa;AJ	Aa,Aj,Aj;AV$16,Aj,Aj;J	Aj,z,z;AJ	AE,z,AE;AV$20,AE,AE;J	Aa,AE,Aa;AJ	Aj,Aa,Aj;AV$24,Aj,Aj;J	Aj,z,z;AJ	AE,z,AE;AV$25,AE,AE;AV$25,t,t;J	t,An,An;AJ	An,P,P;AV$16,P,P;J	l,P,l;AJ	t,l,t;AV$20,t,t;J	An,t,An;AJ	P,An,P;AV$24,P,P;J	l,P,l;AJ	l,t,t;AV$25,t,t;AV$25,v,v;J	W,v,W;AJ	W,H,H;AV$16,H,H;J	L,H,L;AJ	L,v,v;AV$20,v,v;J	W,v,W;AJ	H,W,H;AV$24,H,H;J	L,H,L;AJ	L,v,v;AV$25,v,v;C	68a,y;AI$2,y;k	a6;C	T,72a;C	AN,148a;C	Aa,76a;C	An,80a;C	v,144a;C	K,36a;A	G,152a;J$4,K,y;D	y,y;C(Y)(y),y;C	y,60a;J$8,K,E;D	E,E;C(Y)(E),E;C	E,56a;J$12,K,j;D	j,j;C(Y)(j),j;C	j,52a;J$16,K,d;D	d,d;C(Y)(d),d;C	d,48a;J$20,K,R25;D	R25,R25;C(Y)(R25),R25;C	R25,44a;J$24,K,F;D	F,F;C(Y)(F),F;J$28,K,G;D	G,G;C(Y)(G),G;J$32,K,y;D	y,y;C(Y)(y),y;J$36,K,An;D	An,An;C(Y)(An),An;J$40,K,E;D	E,E;C(Y)(E),E;J$44,K,Aa;D	Aa,Aa;C(Y)(Aa),Aa;J$48,K,j;D	j,j;C(Y)(j),j;J$52,K,T;D	T,T;C(Y)(T),T;J$56,K,d;D	d,d;C(Y)(d),d;J$60,K,AN;D	AN,AN;C(Y)(AN),AN;D	K,K;C(Y)(K),K;D	I,R25;C	88a,v;J	W,v,W;AJ	W,K,K;C	K,(Y)(R25);J$60,I,K;D	K,K;C	140a,W;J	H,W,H;AJ	H,AN,H;C	H,(Y)(K);J$56,I,K;D	K,K;C	136a,H;J	AO,H,AO;AJ	AO,d,d;C	d,(Y)(K);J$52,I,K;D	K,K;C	24a,d;J	Aj,d,AO;AJ	T,AO,T;C	T,(Y)(K);J$48,I,K;D	K,K;C	20a,T;J	P,T,P;AJ	j,P,P;C	P,(Y)(K);J$44,I,K;D	K,K;C	132a,P;J	l,P,j;AJ	j,Aa,j;C	j,(Y)(K);J$40,I,K;D	K,K;C	128a,j;J	L,j,L;AJ	L,E,L;C	L,(Y)(K);J$36,I,K;D	K,K;C	124a,L;J	Ac,L,l;AJ	l,An,l;C	l,(Y)(K);J$32,I,K;D	K,K;C	120a,l;J	z,l,z;AJ	z,y,z;C	z,(Y)(K);J$28,I,K;D	K,K;C	116a,z;J	AE,z,AE;AJ	AE,G,G;C	G,(Y)(K);J$24,I,K;D	K,K;C	112a,G;J	t,G,t;AJ	t,F,F;C	F,(Y)(K);J$20,I,K;D	K,K;C	108a,F;D	144a,t;J	t,F,t;C	44a,AE;AJ	t,AE,t;C	t,(Y)(K);J$16,I,K;D	K,K;C	104a,t;D	148a,AE;J	AE,t,AE;C	48a,AO;AJ	AE,AO,AE;C	AE,(Y)(K);J$12,I,K;D	K,K;C	100a,AE;C	72a,AO;J	AO,AE,AO;C	52a,AN;AJ	AO,AN,AO;C	AO,(Y)(K);J$8,I,K;D	K,K;C	96a,AO;C	76a,AN;J	AN,AO,AN;C	56a,Ac;AJ	AN,Ac,AN;C	AN,(Y)(K);J$4,I,K;D	K,K;C	92a,AN;C	80a,Ac;J	Ac,AN,Ac;C	60a,Aa;AJ	Ac,Aa,Ac;C	Ac,(Y)(K);J$1,T,K;AI$1,T;AF	EQ,T;J	d,T,T;A	152a,d;s$64,d;AL	a1;s$63,d;AL	a8;C	84a,G;A	f,E;Q	ac;a8:A	168a,I;C	T,(Y)(I);A	160a,I;C	K,(Y)(I)
A	m+0(FP),I
C	80(I),K;V$4,K,K;D	K,K;C	32a,G;C	G,(Y)(K);A	f,E;Q	aa;a9:J$4,E,E;aa:C(Y)(K),G;J	G,E,G;D	G,G;n	f,(Y)(G);C(Y)(K),G;J	G,E,G;J$1,G,G;D	G,G;n	f,(Y)(G);C(Y)(K),G;J	G,E,G;J$2,G,G;D	G,G;n	f,(Y)(G);C(Y)(K),G;J	G,E,G;J$3,G,G;D	G,G;n	f,(Y)(G);R$60,E;k	a9;A	I,E;C	40a,P;Q	a0;ab:A	F,E;ac:J	E,I,F;D	F,F;X(Y)(F),F;J	G,E,H;D	H,H;n	F,(Y)(H);J$1,E,F;R	F,d;AL	ab;Q	a8

TEXT ·Fn37041(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
n(E),AR;U	G,a1;A	32(E),E;R$1,G;u	a0;A	f,F;A	f,H;Q	a3;a0:A	f,G;A	f,F;Q	a2;a1:
Z(c)
a2:J	G,I,I;J	G,K,K;D	K,K;X(E)(K),K;D	I,I;X(E)(I),G;J	F,G,G;J	K,G,K;n	K,(E)(I);Q	a1;a3:J	F,I,L;D	L,P;X(E)(P),T;J	F,K,Y;D	Y,W;X(E)(W),W;J	H,T,H;J	W,H,H;n	H,(E)(P);J$1,L,L;J$1,Y,P;D	P,P;X(E)(P),P;D	L,L;X(E)(L),T;D	H,H;J	H>>8,T,H;J	P,H,H;n	H,(E)(L);AM$8,H,$24,H;J$2,F,F;r$-2,G,L;R	F,L;k	a3;AG$0,G,a1;A	F,G;A	H,F;Q	a2

TEXT ·Fn3708(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,64a;V$16,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$8,H,H;C	H,(F)(L);A$8805266,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a0;N	E,a3;A	32(F),K;C	64a,G;V$8,G,G;D	G,G;C(K)(G),I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn35913(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a0;C	E,68a;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,K;r$-8,K,I
A	m+0(FP),E
A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;U	G,a1;a0:
Z(c)
a1:A	32(K),F;J$16,E,H;D	H,H;C	76a,G;C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);U	G,a2;C	E,72a;A	F,80a;J$20,E,I;A	K,E;C	68a,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	72a,E
A	m+0(FP),K
C	76a,G;A	80a,F;a2:
C	l1+12(FP),I
J$8,I,H;D	H,H;A$262,L;C	L,(F)(H);D	I,I;C	E,(F)(I);J	G,E,E;J$20,E,E;D	E,E;n	f,(F)(E);A	K,F;a3:C	64a,E;C	E,80(F)
Z(c)

TEXT ·Fn37228(SB),$96-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aq;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	G,l2+16(FP)
V$32,F,F;C	F,80(E);A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37137(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,aa;C	E,84a;N	E,a1;A	32(F),L;A	f,I;Q	a3;a1:A	E,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;R$0,E;AT	a2;A	f,E;a2:
A	m+0(FP),P
A	32(P),L;A	P,F;A	E,I;C	84a,E;a3:R$0,I;AW	a7;J	E,I,P;V$1,P,P;D	P,P;X(L)(P),L;R$45,L;u	a6;U	E,ag;A	F,E;A$9510588,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;R$0,E;AW	a5
A	m+0(FP),L
A	32(L),P;C	84a,I;D	I,T;X(P)(T),T;U	T,a4;A	·_consts+2824(SB),Y;X(P)(Y),W;A	I,K;Q	ai;a4:A	I,E;A	L,F;Q	ag;a5:C	84a,E;Q	ae;a6:A	F,E
C	l0+8(FP),I
A	f,K
C	l2+16(FP),G
A$9726474,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),E
C	40(E),L;N	L,aa;C	84a,E
A	m+0(FP),F
a7:A	E,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn15387(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,aa;A	32(K),G;U	E,a9
C	l0+8(FP),F
J$84,F,F;D	F,F;C(G)(F),I;N	I,a8;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn15359(SB)
A	m+0(FP),E
C	40(E),K;N	K,aa;A	32(E),G;A	E,K;Q	a9;a8:A	E,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15399(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,aa;A	32(E),G;A	E,K;a9:C	84a,E;U	E,ab;A	·_consts+1064(SB),F;C(G)(F),G;q	56(K),(F,H);s	H,G;AB	ad;J	G<<4,F,G;q(G),(G,y);A	Ty7(SB),I;s	I,G;k	ac;A(y),G;A	E,I;A	K,E;O(G)
A	m+0(FP),K
C	40(K),G;U	G,ab;aa:
Z(c)
ab:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
ac:A	G,E;A	Ty1(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:N	E,af;C	84a,E
A	m+0(FP),F
Q	a7;af:
A	m+0(FP),F
Q	a6;ag:A	f,E;Q	ae;ah:J$1,I,I;ai:r$255,T,T;R	T,W;k	al;A$9510588,T;R	T,I;u	am;A	f,G;Q	ak;aj:J$1,G,G;ak:J	I,G,T;D	T,T;X(P)(T),T;J	G,Y,d;D	d,d;X(P)(d),d;R	T,d;k	al;V$1,E,d;R	d,G;u	ao;N	T,aj;Q	an;al:J$1,I,T;D	T,T;X(P)(T),T;N	T,ah;Q	ap;am:A	I,E;Q	ae;an:A	I,E;Q	ae;ao:A	I,E;Q	ae;ap:A	K,E;A	L,F;Q	ag;aq:Q	aq

TEXT ·Fn37408(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a0
A	E,m+0(FP)
A	32(E),K;A	f,G;A	I,F;Q	a2;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	I,G;A	L,I;a2:C	F,44a;C	G,40a;D	I,H;C(K)(H),L;C	L,48a;J$8,I,P;D	P,P;AA(K)(P),P;A$28788,T;R	T,P;AL	a3;R$1,P;u	a4;A$25461,T;R	T,P;k	a6;Q	a4;a3:A$39169,T;R	T,P;u	a4;A$28789,T;R	T,P;k	a6;a4:C	I,52a;C	f,(K)(H);J$12,I,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	52a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	44a,G;C	52a,F;R	F,G;C	48a,F;w	EQ,F,G,G;C	40a,I;N	I,a5;A	F,L;A	G,F;A	f,I;Q	a6;a5:D	I,H;C	F,(K)(H);A	F,L;A	G,F;a6:N	L,a1;A	F,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn37454(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a3;A	32(E),K;J$40,I,G;D	G,G;C(K)(G),F;N	F,a0;J$24,I,G;D	G,G;A(K)(G),G;A	G,F;Q	a2;a0:J$40,F,F;D	F,F;C	f,(K)(F);C(K)(G),G;J$32,G,G;D	G,G;A	f,(K)(G);J$24,I,G;D	G,G;A(K)(G),F;J$32,I,H;D	H,H;A(K)(H),H;s	F,H;AY	a1;A	H,F;a1:A	F,(K)(G);a2:
A	E,m+0(FP)
C	I,l0+8(FP)
J$8,I,G;D	G,G;A(K)(G),H;s	H,F;AB	a4;A	G,64a;Af$4,F,H;Q	a6;a3:
Z(c)
a4:D	I,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),G
J$4,G,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn38023(SB);Q	a3;a5:C	52a,L;J$16,L,H
C	l0+8(FP),I
A	G,F;a6:A	F,56a;C	H,52a;D	I,G;C(K)(G),G;J	G,H,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	56a,G;J$1,G,G;A	64a,F;A(K)(F),H;s	G,H;AL	a5
C	l0+8(FP),I
Q	a4

TEXT ·Fn37464(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$32,I,H;D	H,H;C	K,(F)(H);D	G,G;A	G,80a;A(F)(G),H;J$36,I,L;D	L,L;A	L,72a;J$4,I,P;D	P,P;J$20,I,T;A$4294967295,Y;s	Y,H;A$4294967295,Y;w	HS,Y,H,H;A	H,64a;C	H,(F)(L);X(F)(P),P;R$1,P;k	a0;J$16,I,G;D	G,G;X(F)(G),G;Ar$2,G,$8,G;r$4,G,K;A	T,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn14998(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),I;Q	a3;a0:A	T,I;A$2,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn15008(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(G),I;a3:A	72a,K;C(I)(K),K;A	64a,G;V	K,G,K;D	K,K;A	80a,G;A	K,(I)(G);AI$5,E;k	a4
C	l0+8(FP),K
J$24,K,G;D	G,G;C(I)(G),G;N	G,a5;A$3,E
C E,r0+24(FP)
Z(c)
a4:R$1,E;AZ	a7
C	l0+8(FP),K
a5:D	K,K;C(I)(K),K;U	K,a6;J$4,K,G;D	G,G;C	E,(I)(G);D	K,K;A$13,G;C	G,(I)(K);a6:A$2,E;a7:
C E,r0+24(FP)
Z(c)

TEXT ·Fn37502(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	ad;a0:A	32(E),L;V$32,H,H;C	H,80(E);J$40,I,H;D	H,H;X(L)(H),H;U	H,a1;A$-1,I;Q	ac;a1:N	K,a3;AI$12,I;u	a2;J$12,I,K;J$16,I,I;D	I,I;C	f,(L)(I);D	K,I;A$18,K;C	K,(L)(I);a2:A$-1,I;Q	ac;a3:J$36,I,H;D	H,H;C(L)(H),H;R$3,H;k	a4;AI$12,I;u	a4;J$12,I,H;J$16,I,P;D	P,P;A$44,T;C	T,(L)(P);D	H,H;A$5,P;C	P,(L)(H);a4:
A	E,m+0(FP)
J$16,K,H;D	H,H;A$-1,P;A	P,(L)(H);J$8,K,H;D	H,H;C	f,(L)(H);D	K,H;A	f,(L)(H);J$48,K,H;D	H,H;A	f,(L)(H);J$40,K,H;D	H,H;A	P,(L)(H);J$24,K,H;D	H,H;A	f,(L)(H);J$32,K,H;D	H,H;A	f,(L)(H);D	I,H;C(L)(H),L;U	L,a5
C	I,l0+8(FP)
C	K,l1+12(FP)
A	H,96a;A	L,I;A E,8a;S(I,K),16a;O ·Fn37502(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;AK$31,E,a7;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
a5:A$64,G;A$3,F;A E,8a;S(I,K),16a;A G,24a;C F,32a;O ·gcasmFwdFn37455(SB);A 40a,E
A	m+0(FP),H
C	40(H),L;N	L,a6;ASR$63,E,I;A	H,E;Q	ac;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	32(G),K
C	l0+8(FP),F
J$12,F,H;A	96a,L;C(K)(L),I;N	I,a8;AI$12,F;u	ab;D	H,I;A$18,H;C	H,(K)(I);A	f,E;Q	aa;a8:C	H,92a;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn37471(SB);C 24a,E
C	l0+8(FP),K
AI$12,K;k	a9
A	m+0(FP),G
Q	ab;a9:
A	m+0(FP),I
A	32(I),G;D	E,F;C(G)(F),F;C	92a,H;D	H,H;C	F,(G)(H);J$4,E,F;D	F,F;C(G)(F),F;A	F,E;A	K,F;A	G,K;A	I,G;aa:J$16,F,I;D	I,I;C	E,(K)(I);ab:A	G,E;A$-1,I;ac:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+16(FP)
Z(c)
ad:Q	ad

TEXT ·Fn37600(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$8,K,K;D	K,K;C(G)(K),K;N	K,a0;A$11,E;Q	a7;a0:D	I,F;C(G)(F),F;U	F,a1;A$11,E;Q	a7;a1:J$12,K,F;D	F,F;C(G)(F),F;J$20,I,H;D	H,H;C(G)(H),L;R	F,L;k	a2;J$24,I,L;D	L,L;C(G)(L),L;J$16,K,P;D	P,P;C(G)(P),P;R	L,P;k	a2;J$28,I,L;D	L,L;C(G)(L),L;J$20,K,P;D	P,P;C(G)(P),P;R	L,P;k	a2;A	f,E;Q	a7;a2:R$4,F;AZ	a3;A$8,E;Q	a7;a3:J$16,K,L;D	L,L;C(G)(L),L;R$4,L;AZ	a4;A$8,E;Q	a7;a4:J	L,F,P;R$4,P;AZ	a5;A$8,E;Q	a7;a5:J$20,K,K;D	K,K;C(G)(K),K;R$4,K;AZ	a6;A$8,E;Q	a7;a6:J$104,I,P;D	P,P;A$257,T;AD	T,(G)(P);J$28,I,P;D	P,P;C	K,(G)(P);J$24,I,I;D	I,I;C	L,(G)(I);C	F,(G)(H);A	f,E;a7:
C E,r0+16(FP)
Z(c)

TEXT ·Fn37604(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	I,a6;A	32(E),G;D	I,I;C(G)(I),I;R$4096,I;AL	a0;A$4096,I;a0:V$1,I,I;D	I,F;AC	F>>2,I,I;D	I,F;AC	F>>3,I,I;D	I,F;AC	F>>4,I,I;D	I,F;AC	F>>8,I,I;D	I,F;AC	F>>16,I,I;AI$1,I;k	a1;A$40,I;Q	a5;a1:A$8190,F;R	F,I;AL	a2;A	·_consts+2832(SB),F;J	F,I,I;D	I,I;X(G)(I),I;Q	a4;a2:J$1,I,F;A$33554430,H;R	H,I;AL	a3;D	F,I;A	·_consts+2840(SB),F;J	I>>12,F,I;D	I,I;X(G)(I),I;J$24,I,I;Q	a4;a3:D	F,F;A	·_consts+2840(SB),H;J	F>>24,H,F;D	F,F;X(G)(F),F;J$48,F,I;a4:V$24,I,I;a5:D	K,K;n	I,(G)(K);A	f,E
C E,r0+16(FP)
Z(c)
a6:A$11,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn37801(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C	80(E),G;V$16,G,F;A	32(E),H;C	F,80(E);A$-100,F;Q	a1;a0:J$2,F,F;a1:D	I,L;C(H)(L),P;R	P,K;k	a2;V$4,G,P;D	P,P;C	f,(H)(P);C(H)(L),T;R	T,K;k	a2;C	f,(H)(P);AI$2,F;k	a0;C(H)(L),F;R	F,K;u	a3;a2:C	G,80(E)
Z(c)
a3:C	80(E),F;V$16,F,P;C	P,80(E);AP$3,I;k	a4;C(H)(L),P;R	P,K;u	a5;a4:C	F,80(E);C(H)(L),F;R	F,K;u	a3;Q	a2;a5:O Hp4(SB);a6:AS$0;Q	a6

TEXT ·Fn37810(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,80a;V$32,F,F;C	F,84a;C	F,80(E);J$24,I,F;D	F,F;C(G)(F),G;J$131072,G,I;A$26797160,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn14218(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;C	E,76a;A	32(G),F
C	l0+8(FP),H
J$16,H,H;D	H,H;C(F)(H),F;A$131086,H;J	H,F,I;A	G,E;A$26797160,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn14218(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),H
C	l0+8(FP),L
J$8,L,P;D	P,P;A(H)(P),P;D	L,T;A(H)(T),T;J$20,L,L;D	L,L;C(H)(L),L;C	80a,Y;V$8,Y,W;D	W,W;J$1900,L,L;C	L,(H)(W);V$16,Y,L;D	L,L;V$28,Y,W;D	W,W;C	84a,F;D	F,d;V$24,Y,Y;D	Y,Y;ROR$32,T,T;ROR$32,P,P;A	T,(H)(L);C	E,(H)(W);C	76a,L;C	L,(H)(d);A	P,(H)(Y);A	G,E
C	l1+12(FP),I
A$26,K;A$9772524,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a1;R$26,E;Al	a0;O Hp4(SB);Q	a2;a0:C	80a,I;C	I,80(H)
C	l1+12(FP),E
C E,r0+16(FP)
Z(c)
a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:Q	a2

TEXT ·Fn37865(SB),$16-40
M
A m+0(FP),E
AH l0+8(FP),F0
AH l1+16(FP),F1
C l2+24(FP),I
Ad	F0,F0,F2;Ad	F2,F2,F3;Ad	F3,F2,F3;AH	·gcf64_3de5d93a5acfd57c(SB),F4;Ad	F2,F4,F4;AH	·gcf64_be5ae5e68a2b9ceb(SB),F5;Ak	F4,F5,F4;Ad	F3,F4,F3;AH	·gcf64_3ec71de357b1fe7d(SB),F4;Ad	F2,F4,F4;AH	·gcf64_bf2a01a019c161d5(SB),F5;Ak	F4,F5,F4;Ad	F2,F4,F4;AH	·gcf64_3f8111111110f8a6(SB),F5;Ak	F4,F5,F4;Ak	F3,F4,F3;Ad	F2,F0,F4;N	I,a0;Ad	F2,F3,F1;AH	·gcf64_bfc5555555555549(SB),F2;Ak	F1,F2,F1;Ad	F4,F1,F1;Ak	F1,F0,F0
AH F0,r0+32(FP)
Z(c)
a0:AH$(0.5),F5;Ad	F1,F5,F5;Ad	F3,F4,F3;At	F3,F5,F3;Ad	F2,F3,F2;At	F1,F2,F1;AH	·gcf64_3fc5555555555549(SB),F2;Ad	F4,F2,F2;Ak	F2,F1,F1;At	F1,F0,F0
AH F0,r0+32(FP)
Z(c)

TEXT ·Fn37928(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	a7;a0:A	32(E),H;V$32,F,F;C	F,80(E);J$64,I,F;D	F,F;C(H)(F),L;V$1,L,P;AC	L,P,L;C	L,(H)(F);J$20,I,F;D	F,F;C(H)(F),F;J$24,I,L;D	L,L;C(H)(L),P;R	F,P;u	a2;J$32,I,F;D	F,F;C(H)(F),F;q	56(E),(H,P);s	P,F;AB	a6;J	F<<4,H,F;q(F),(F,y);A	Ty5(SB),H;s	H,F;k	a5
A	E,m+0(FP)
C	I,l0+8(FP)
A	L,32a;A(y),F;A	f,K;A	f,G;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),H;A	F,E
C	l0+8(FP),I
A	32a,L;Q	a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:C	f,(H)(L);J$16,I,K;D	K,K;A	f,(H)(K);D	I,K;C(H)(K),G;AG$2,G,a3;AC$32,G,I;C	I,(H)(K);A$-1,I;Q	a4;a3:J$40,I,K;D	K,K;C(H)(K),K;J$44,I,F;D	F,F;C(H)(F),F;J	F,K,K;J$8,I,F;D	F,F;C	K,(H)(F);J$4,I,I;D	I,I;C	K,(H)(I);Ag$4,G,$1,I;a4:C	80(E),K;J$32,K,K;C	K,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a5:A	F,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:AS$0;Q	a7

TEXT ·Fn3868(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),L;J$16,I,P;D	P,P;C(L)(P),P;J$20,I,T;D	T,T;C(L)(T),Y;J$52,Y,W;R	W,P;AL	a1
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
A	T,64a;A E,8a;C I,16a;O ·gcasmFwdFn3906(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),I
C	l0+8(FP),K
J$164,K,K;D	K,K;C	E,(I)(K);U	E,a0;A	f,I;Q	a2;a0:A	64a,K;C(I)(K),Y
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),H
A	K,T;A	I,L
C	l1+12(FP),K
a1:J$52,Y,I;C	I,(L)(T);J$12,Y,P;D	P,P;C	G,(L)(P);J$96,Y,G;D	G,G;C	H,(L)(G);J$92,Y,G;D	G,G;C	f,(L)(G);J$84,Y,G;D	G,G;A	f,(L)(G);J$8,K,G;D	G,G;C(L)(G),G;J$72,Y,H;D	H,H;A	f,(L)(H);J$100,Y,H;D	H,H;C	f,(L)(H);J$80,Y,H;D	H,H;C	K,(L)(H);J$68,Y,K;D	K,K;C	F,(L)(K);J$64,Y,K;D	K,K;C	f,(L)(K);J$60,Y,K;D	K,K;A$2719,F;C	F,(L)(K);J$56,Y,K;D	K,K;C	G,(L)(K);J$52,Y,K;D	K,K;A$2720,G;C	G,(L)(K);a2:A	I,E
C E,r0+32(FP)
Z(c)
a3:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn413(SB),$48-12
M
A m+0(FP),E
A	32(E),K;A	·_consts(SB),G;X(K)(G),G;N	G,a0;A	·_consts+8(SB),G;C	f,(K)(G);A	·_consts+16(SB),G;A$10313,F;C	F,(K)(G);A	·_consts+24(SB),G;C	f,(K)(G);A	·_consts+32(SB),G;C	f,(K)(G);a0:
A	E,m+0(FP)
A	·_consts+40(SB),G;C	f,(K)(G);A	·_consts+48(SB),G;C	f,(K)(G);A	·_consts+56(SB),G;C	f,(K)(G);A	·_consts+64(SB),G;C(K)(G),I;U	I,a2;J$4,I,G;D	G,G;X(K)(G),G;AK$6,G,a1;D	I,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;k	a1;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;a1:A	·_consts+64(SB),G;C	f,(K)(G);a2:A	·_consts+72(SB),G;C	f,(K)(G);A	·_consts+80(SB),G;C(K)(G),I;U	I,a3;A E,8a;C I,16a;O ·gcasmFwdFn13518(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;A	·_consts+80(SB),G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),I;A	·_consts+80(SB),K;C	f,(I)(K);a3:A E,8a;O ·gcasmFwdFn15148(SB)
A	m+0(FP),I
C	40(I),I;U	I,a5;a4:A	f,E
C E,r0+8(FP)
Z(c)
a5:A	f,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn4244(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	K,H;X(F)(H),H;R$45,H;u	a4
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
J$72,I,H;D	H,H;C(F)(H),L;J$68,I,P;D	P,P;C(F)(P),T;J$1,T,Y;R	Y,L;AB	a0
C	G,l2+16(FP)
A	H,96a;A	P,88a;C	T,72a;J$64,I,G;D	G,G;A	G,80a;C(F)(G),I;C	I,68a;V	I,L,G;C	G,76a;A$4097,F;J	F,G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;A	32(G),F;A	80a,H;C	E,(F)(H);U	E,a3;C	76a,H;J	H,E,H;A$4097,L;J	L,H,H;A	96a,L;C	H,(F)(L);C	72a,H;C	68a,L;V	L,H,H;J	E,H,T;A	G,E
C	l0+8(FP),I
C	l1+12(FP),K
A	88a,P;a0:D	T,H;A$45,L;n	L,(F)(H);J$1,T,H;C	H,(F)(P);J$44,I,H;D	H,H;C(F)(H),I;A$18,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn3912(SB)
A	m+0(FP),F
C	40(F),H;U	H,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(F),I
C	l0+8(FP),K
D	K,K;A$3153,G;C	G,(I)(K)
C	l1+12(FP),E
C E,r0+24(FP)
Z(c)
a3:
C	l0+8(FP),I
J$124,I,I;D	I,I;A$2,K;C	K,(F)(I)
C	l2+16(FP),E
C E,r0+24(FP)
Z(c)
a4:D	I,I;A$3171,G;C	G,(F)(I);J$1,K,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn4285(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$16,K,H;D	H,H;C(F)(H),H;J$96,H,H;D	H,H;J$4,K,L;D	L,L;C(F)(L),L;C(F)(H),I;R$37,L;u	a0;A	L,G;Q	a1;a0:A	L,G;A	f,L;a1:R$36,G;AL	a2;Af$3,G,H;J	H<<2,H,H;A$21376448,P;J	P,H,L;a2:
A	E,m+0(FP)
A$-696,G;Q	a4;a3:J$12,G,G;a4:J$20,L,H;D	H,H;C(F)(H),H;A	·_consts+272(SB),P;J	G,P,P;D	P,P;C(F)(P),P;R	H,P;k	aa;R$17,H;AY	a5;D	L,P;C(F)(P),P;Q	a6;a5:A	L,P;a6:A	·_consts+280(SB),T;J	G,T,T;D	T,T;C(F)(T),T;D	P,Y;X(F)(Y),Y;D	T,W;X(F)(W),W;R	Y,W;AF	EQ,W;U	Y,a9;k	a9;J$1,T,T;J$1,P,P;Q	a8;a7:J$1,T,T;J$1,P,P;a8:D	P,Y;X(F)(Y),Y;D	T,W;X(F)(W),W;R	Y,W;AF	EQ,W;U	Y,a9;u	a7;a9:N	W,ab;aa:AI$12,G;k	a3;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn4271(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,ac
C E,r0+24(FP)
Z(c)
ab:
C	K,l1+12(FP)
A	·_consts+288(SB),L;J	G,L,L;D	L,L;C(F)(L),K;A	H,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn3919(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,ac;U	E,ae;A	32(F),K;J$28,E,G;D	G,G;C(K)(G),G
C	l1+12(FP),I
J$56,I,H;D	H,H;C	G,(K)(H);A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn4271(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;U	K,ad;ac:A	f,E
C E,r0+24(FP)
Z(c)
ad:
C E,r0+24(FP)
Z(c)
ae:A$1,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn4356(SB),$48-12
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;U	I,a6
A	E,m+0(FP)
C	I,l0+8(FP)
A	32(E),G;D	I,F;C(G)(F),F;U	F,a0;J$84,I,F;D	F,F;C(G)(F),K;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a0:J$12,I,F;D	F,F;C(G)(F),F;V$1,F,F;R$1,F;AL	a1;J$84,I,F;D	F,F;C(G)(F),K;J$16,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a1:J$32,I,F;D	F,F;C(G)(F),F;U	F,a2;J$84,I,F;D	F,F;C(G)(F),K;J$32,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a2:J$40,I,F;D	F,F;C(G)(F),F;U	F,a3;J$84,I,F;D	F,F;C(G)(F),K;J$40,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a3:J$52,I,F;D	F,F;C(G)(F),F;U	F,a4;J$84,I,F;D	F,F;C(G)(F),K;J$52,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a4:J$68,I,F;D	F,F;C(G)(F),F;U	F,a5;J$84,I,F;D	F,F;C(G)(F),K;J$68,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G
C	l0+8(FP),I
a5:J$76,I,F;D	F,F;C(G)(F),F;U	F,a6;J$84,I,F;D	F,F;C(G)(F),K;J$76,I,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn4646(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+296(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4648(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+304(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4650(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+312(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4652(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+320(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4654(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+328(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4656(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+336(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4658(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+344(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4660(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+352(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4662(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+360(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4664(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+368(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4666(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+376(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4668(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+384(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4670(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+392(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4686(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),H;D	I,I;C(H)(I),L;D	K,K;C(H)(K),P;J	P,L,T;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	L,(H)(I);V	L,T,I;C	I,(H)(K);V	E,G,I;Ag$2,I,$30,E
C E,r0+32(FP)
Z(c)
a3:D	L,P;X(H)(P),P;R$160,P;AY	a4;A	·_consts+400(SB),Y;J	P<<1,Y,Y;D	Y,Y;AA(H)(Y),Y;R$0,Y;A$-1,W;w	NE,Y,W,P;Q	a5;a4:A$-1,W;a5:D	G,Y;C	P,(H)(Y);J$1,L,L;J$4,G,G;R	T,L;AB	a2;J	F<<2,E,P;R	G,P;AL	a3;Q	a2

TEXT ·Fn4714(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	G,G;AA(F)(G),H;r$64512,I,L;A	H,P;U	P,a0;J$4,K,E;A$56320,P;R	P,L;u	a3;AD	f,(F)(G);D	K,K;A$-1,H;C	H,(F)(K);A	E,K;a0:A$56320,H;R	H,L;u	a2;A$55296,H;R	H,L;u	a1;D	K,G;C	I,(F)(G);J$4,K,E
C E,r0+24(FP)
Z(c)
a1:AD	I,(F)(G);A	K,E
C E,r0+24(FP)
Z(c)
a2:D	K,I;A$-1,G;C	G,(F)(I);J$4,K,E
C E,r0+24(FP)
Z(c)
a3:AD	f,(F)(G);D	K,K;r$1023,I,I;r$1023,H,G;AC	G<<10,I,I;J$65536,I,I;C	I,(F)(K)
C E,r0+24(FP)
Z(c)

TEXT ·Fn4715(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
V$65,I,K;r$255,K,G;R$26,G;AY	a9;V$97,I,K;r$255,K,K;R$25,K;AZ	ad;V$48,I,K;r$255,K,K;R$9,K;AZ	ac;R$43,I;k	a0;A$62,K;Q	a9;a0:R$45,I;u	ab;R$47,I;u	aa;D	I,K;A$-8935049847187167744,G;Am	K,G,K;R$64,I;AF	LO,G;AP	K,G;u	a1;A$253,K;Q	a9;a1:V$33,I,K;R$29,K;AT	a2;R$5,K;AZ	a4;R$42,I;u	a4;R$26,K;AQ	a4;Q	a5;a2:R$58,K;AT	a3;R$64,I;u	a4;R$91,I;u	a4;Q	a5;a3:V$93,I,K;R$3,K;AZ	a4;V$123,I,K;R$2,K;AL	a5;a4:A$1,E;Q	a6;a5:A	f,E;a6:N	I,a7;A$253,K;Q	a9;a7:U	E,a8;A$253,K;Q	a9;a8:n	I,I;R$0,I;A$-2,I;A$-1,G;w	GE,I,G,K;a9:r$255,K,E
C E,r0+16(FP)
Z(c)
aa:A$63,E
C E,r0+16(FP)
Z(c)
ab:A$252,E
C E,r0+16(FP)
Z(c)
ac:J$4,I,I;r$255,I,E
C E,r0+16(FP)
Z(c)
ad:V$71,I,I;r$255,I,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn4828(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;N	H,a5;J$16,I,H;D	H,H;C(F)(H),H;V$16,H,H;D	H,H;C(F)(H),H;U	H,a4
C	K,l1+12(FP)
J$540,H,G;D	G,G;C(F)(G),G;U	G,a1;J$28,G,H;D	H,H;C(F)(H),H;U	H,a0;J$32,G,H;D	H,H;X(F)(H),H;U	H,a0;J$32,G,G;Q	a2;a0:J$20,G,K;D	K,K;C(F)(K),I;A E,8a;C I,16a;O ·gcasmFwdFn36554(SB);C 24a,E;A	E,G
A	m+0(FP),E
Q	a2;a1:A	f,I;A E,8a;C I,16a;O ·gcasmFwdFn36554(SB);C 24a,E;A	E,G
A	m+0(FP),E
a2:C	G,76a;A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$28,E,K;r$-8,K,I
A	m+0(FP),E
A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),F;J$16,E,H;D	H,H;C	72a,G;C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);U	G,a3;C	E,68a;A	F,80a;J$20,E,I;A	K,E;C	76a,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	68a,E;C	72a,G;A	80a,F;a3:
C	l1+12(FP),I
J$8,I,K;D	K,K;A$262,H;C	H,(F)(K);D	I,I;C	E,(F)(I);J	G,E,E;J$20,E,E;D	E,E;n	f,(F)(E)
Z(c)
a4:A	f,I;A$9058008,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn4859(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
C	80(E),H;V$16,H,L;A	32(E),P;C	L,80(E);U	K,a1;J$16,K,T;D	T,T;C(P)(T),T;U	T,a1
A	E,m+0(FP)
C	H,68a;R$252,T;AB	a0;J$20,K,L;Q	a5;a0:D	L,H;A$250,T;C	T,(P)(H);A	f,I;A$2,K;A$9538333,G;A	L,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;N	L,a3;A	H,E;C	68a,H;A$-1,I;Q	a2;a1:J	G,F,I;D	I,I;J$20,K,G;R$0,K;w	NE,G,f,K;C	K,(P)(I);A	f,I;a2:C	H,80(E);A	I,E
C E,r0+32(FP)
Z(c)
a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:V$1,T,T;J$1,L,L;a5:D	L,Y;n(P)(Y),Y;V$33,Y,Y;R$94,Y;AB	a6;R$1,T;k	a4;Q	a1;a6:A	f,I;A$2,K;A$8553363,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;N	L,a3;A	H,E;C	68a,H;A$-1,I;Q	a2

TEXT ·Fn4925(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;C	80(E),G;C	G,92a;V$48,G,F;C	F,96a;C	F,80(E);J$16,I,I;D	I,I;C(K)(I),I;V$16,I,I;D	I,I;A(K)(I),I;V$8,G,G;D	G,G;s$0,I;A$2,I;A$3,F;w	EQ,I,F,I;C	I,(K)(G);A E,8a;O ·gcasmFwdFn11437(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a0;A	32(I),G;J$16,E,F;D	F,F;A$11,H;C	H,(G)(F);J$8,E,F;D	F,F;A	f,(G)(F);D	E,F;A$94489280513,H;A	H,(G)(F);J$31,E,F;D	F,F;n	f,(G)(F);A	·_consts+408(SB),F;A(G)(F),F;J$20,E,H;D	H,H;A	F,(G)(H);A	·_consts+416(SB),F;C(G)(F),F;J$27,E,H;D	H,H;C	F,(G)(H);C	92a,F;V$24,F,H;D	H,H;A$262,L;C	L,(G)(H);V$32,F,F;D	F,F;C	E,(G)(F);A	·_consts+424(SB),F;C(G)(F),K;A	I,E
C	l1+12(FP),I
A E,8a;S(I,K),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a0;C	92a,L;V$32,L,K;C	K,100a;V$16,L,H
C	l1+12(FP),I
C	96a,G;A$1,F;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn12020(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a0;C	100a,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;U	G,a1;a0:
Z(c)
a1:C	92a,E;C	E,80(K)
Z(c)

TEXT ·Fn5081(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
C	F,68a;A	32(E),H;V$16,F,L;C	L,80(E);D	I,P;C(H)(P),P;N	P,a2;U	G,a1;A$-1,I;Q	a7;a1:J$24,I,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),F;D	L,P;C	F,(H)(P);A	f,I;A$9048228,K;A	L,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a2:J$8,P,L;D	L,L;C(H)(L),L;R$1,L;AL	a4;U	G,a3;A$-1,I;Q	a7;a3:A	f,I;A$8505515,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a4:D	P,G;C(H)(G),G;D	G,G;C(H)(G),I;J$4,I,G;D	G,G;C(H)(G),G;J$96,G,G;D	G,G;C(H)(G),G;q	56(E),(H,L);s	L,G;AB	a9;J	G<<4,H,G;q(G),(G,y);A	Ty6(SB),H;s	H,G;k	a8
C	K,l1+12(FP)
A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	32(K),I
C	l1+12(FP),G
J$8,G,F;D	F,F;A$4,H;C	H,(I)(F);D	G,G;D	E,F;A	F,(I)(G);A	K,E;C	68a,F;A	f,I;a7:C	F,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a8:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn5082(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
C	F,68a;A	32(E),H;V$16,F,L;C	L,80(E);D	I,P;C(H)(P),P;N	P,a2;U	G,a1;A$-1,I;Q	a7;a1:J$24,I,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),F;D	L,P;C	F,(H)(P);A	f,I;A$9048228,K;A	L,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a2:J$8,P,L;D	L,L;C(H)(L),L;R$1,L;AL	a4;U	G,a3;A$-1,I;Q	a7;a3:A	f,I;A$8505515,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a4:D	P,G;C(H)(G),G;D	G,G;C(H)(G),I;J$4,I,G;D	G,G;C(H)(G),G;J$100,G,G;D	G,G;C(H)(G),G;q	56(E),(H,L);s	L,G;AB	a9;J	G<<4,H,G;q(G),(G,y);A	Ty6(SB),H;s	H,G;k	a8
C	K,l1+12(FP)
A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	32(K),I
C	l1+12(FP),G
J$8,G,F;D	F,F;A$4,H;C	H,(I)(F);D	G,G;D	E,F;A	F,(I)(G);A	K,E;C	68a,F;A	f,I;a7:C	F,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a8:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn5083(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
C	F,68a;A	32(E),H;V$16,F,L;C	L,80(E);D	I,P;C(H)(P),P;N	P,a2;U	G,a1;A$-1,I;Q	a7;a1:J$24,I,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),F;D	L,P;C	F,(H)(P);A	f,I;A$9048228,K;A	L,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a2:J$8,P,L;D	L,L;C(H)(L),L;N	L,a4;U	G,a3;A$-1,I;Q	a7;a3:A	f,I;A$8505515,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,F;A$-1,I;Q	a7;a4:D	P,G;C(H)(G),G;D	G,G;C(H)(G),I;J$4,I,G;D	G,G;C(H)(G),G;J$108,G,G;D	G,G;C(H)(G),G;q	56(E),(H,L);s	L,G;AB	a9;J	G<<4,H,G;q(G),(G,y);A	Ty6(SB),H;s	H,G;k	a8
C	K,l1+12(FP)
A(y),K;O(K)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	32(K),I
C	l1+12(FP),G
J$8,G,F;D	F,F;A$4,H;C	H,(I)(F);D	G,G;D	E,F;A	F,(I)(G);A	K,E;C	68a,F;A	f,I;a7:C	F,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a8:A	G,E;A	H,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn5109(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
A	32(E),L;C	80(E),P;V$16,P,T;C	T,80(E);A	·_consts+432(SB),Y;C(L)(Y),L;q	56(E),(Y,W);s	W,L;AB	a8;J	L<<4,Y,L;q(L),(L,y);A	Ty5(SB),Y;s	Y,L;k	a7
A	E,m+0(FP)
C	I,l0+8(FP)
C	F,l3+20(FP)
C	H,l4+24(FP)
C	P,68a;C	T,84a;A(y),F;A	K,I;A	G,K;A$1,G;O(F)
A	m+0(FP),F
C	40(F),H;N	H,a1;C	E,80a;A	32(F),H;C	68a,L;V$8,L,L;D	L,L;A$13,P;C	P,(H)(L);C	84a,G;D	G,L;C	f,(H)(L)
C	l0+8(FP),I
A	E,K;A	F,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13284(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),K;U	E,a4;C	E,76a
C	l0+8(FP),G
J$4,G,G;D	G,G;X(K)(G),K
C	l3+20(FP),G
R$0,G;A$3721,H;w	NE,G,H,G;C	G,72a;AG$7,K,a0;A	F,E;A$8,I;A E,8a;C I,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a1;A	32(K),G;Q	a3;a0:A	F,E;A E,8a;O ·gcasmFwdFn11434(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;U	K,a2;a1:
Z(c)
a2:A	32(I),G;A	I,K;a3:C	76a,F;D	F,F;C	E,(G)(F);J$4,E,F;D	F,F
C	l4+24(FP),H
C	H,(G)(F);D	E,F;C	72a,H;C	H,(G)(F);Q	a5;a4:A	K,G;A	F,K;a5:C	80a,I;J$4,I,F;D	F,F;X(G)(F),F;AK$6,F,a6;D	I,F;C(G)(F),H;V$1,H,L;C	L,(G)(F);R$1,H;k	a6;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
a6:C	68a,E;C	E,80(K)
Z(c)
a7:A	L,E;A	Y,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);AS$0

TEXT ·Fn5139(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$8,K,F;D	F,F;A(G)(F),H;CBNZ	H,a0
A	E,m+0(FP)
C	I,l0+8(FP)
A	F,88a;J$16,K,F;D	F,F;C(G)(F),G;J$20,K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13773(SB);A 24a,E
A	m+0(FP),G
A	32(G),G;A	88a,F;A	E,(G)(F)
C	l0+8(FP),I
C	l1+12(FP),K
A	E,H;a0:D	I,F;A	·_consts+440(SB),L;A(G)(L),L;J$12,I,I;D	I,I;D(G)(I),I;C(G)(F),F;AJ	H,L,H;CBNZ	I,a1;A	G,96a;C	F,68a;A	H,80a;A	I,72a;O ·gcasmH259(SB);A	72a,I
C	l1+12(FP),K
A	96a,G;C	68a,F;A	80a,H;a1:CBZ	I,ac;UDIV	I,H,L;MSUB	I,H,L,I;J	I<<2,F,I;D	I,I;C(G)(I),I;N	I,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:D	I,F;A(G)(F),F;s	H,F;k	a9;J$8,I,F;D	F,F;C(G)(F),F;R	F,K;u	aa;J$16,F,L;D	L,L;C(G)(L),L;J$16,K,P;D	P,P;C(G)(P),P;R	L,P;k	a9;N	L,a4;A	f,F;Q	a8;a4:J$20,F,F;J$20,K,P;Q	a6;a5:V$1,L,L;J$1,F,F;J$1,P,P;a6:D	F,T;X(G)(T),T;D	P,Y;X(G)(Y),Y;R	T,Y;k	a7;R$1,L;k	a5;A	f,F;Q	a8;a7:V	Y,T,F;a8:U	F,aa;a9:J$12,I,I;D	I,I;C(G)(I),I;N	I,a3;Q	a2;aa:J$20,I,K;D	K,K;X(G)(K),K;R$1,K;u	ab;A	I,E
C E,r0+16(FP)
Z(c)
ab:J$16,I,I;D	I,I;C(G)(I),E
C E,r0+16(FP)
Z(c)
ac:O	Tdiv(SB);AS$0

TEXT ·Fn5156(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
n(E),AR;R$8,L;AL	a0;C	L,H;r$31,H,H;A$1,P;Af	H,P,H;A$262,P;AP	P,H;k	af;a0:A	32(E),H;J	G,F,P;N	K,a1;A	f,G;Q	a8;a1:
C	K,l1+12(FP)
C	L,l5+28(FP)
C	P,76a;J$16,K,T;D	T,T;A	T,80a;C(H)(T),H;R$4,H;k	a2;J$20,K,I;A$4,K;A$8879606,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,a7;A	80a,P;C(L)(P),L;A	H,E
C	l1+12(FP),K
C	76a,P;A	80a,T;A	L,H
C	l5+28(FP),L
a2:R$3,H;k	a3;J$20,K,I;A$3,K;A$8578816,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,a6;A	80a,P;C(L)(P),L;A	H,E
C	l1+12(FP),K
C	76a,P;A	L,H
C	l5+28(FP),L
a3:R$2,H;k	a4;J$20,K,I;A$2,K;A$8746113,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E;U	E,a5
A	m+0(FP),E
C	l1+12(FP),K
a4:J$20,K,I;A E,8a;C I,16a;O ·gcasmFwdFn37968(SB);C 24a,E
A	m+0(FP),K
A	32(K),H;R$0,E;AF	NE,G;A	K,E
C	l5+28(FP),L
C	76a,P;Q	a8;a5:
A	m+0(FP),E
A	32(E),H
C	l5+28(FP),L
C	76a,P;A$1,G;Q	a8;a6:A	H,E;C	76a,P;A	L,H;A$1,G
C	l5+28(FP),L
Q	a8;a7:A	H,E;C	76a,P;A	L,H;A$1,G
C	l5+28(FP),L
a8:U	G,ad;D	P,F;X(H)(F),F;N	F,ae;R$4,L;k	aa;A	·_consts+456(SB),G;C(H)(G),I;A$8817738,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a9
A	m+0(FP),E
A$2,I;A$9333522,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),F;N	F,ab;A$-1,E
C E,r0+32(FP)
Z(c)
a9:
A	m+0(FP),E
A$2,I;A$9515049,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),F;N	F,ab;A$-1,E
C E,r0+32(FP)
Z(c)
aa:A$2,I;A$9515049,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),F;U	F,ac;ab:A	f,E
C E,r0+32(FP)
Z(c)
ac:A$-1,E
C E,r0+32(FP)
Z(c)
ad:D	P,I;n	f,(H)(I);A	·_consts+448(SB),I;n	f,(H)(I);ae:A	f,E
C E,r0+32(FP)
Z(c)
af:
C	G,l2+16(FP)
C	F,l3+20(FP)
A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn13417(SB);C 24a,E
A	m+0(FP),K
A	32(K),K
C	l3+20(FP),G
C	l2+16(FP),F
J	F,G,G;D	G,G;n	E,(K)(G);A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn5296(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$16,H,L;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),L;R$1,L;k	a3;J$56,I,L;D	L,L;X(F)(L),L;J$48,I,I;R$4,L;u	a0
C	K,l1+12(FP)
C	I,84a;V$8,H,K;C	K,80a;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;U	E,a2;A	32(F),E
C	l1+12(FP),K
C	76a,H;C	80a,I;A	E,G;A	F,E;A	G,F;a0:D	I,I;AA(F)(I),I;Ar$8,I,$16,I;J	I<<16,I,I;A$2130771968,G;R	G,I;Al	a1;J$8,K,I;D	I,I;A$3,K;C	K,(F)(I);Q	a5;a1:J$8,K,I;D	I,I;A$2,K;C	K,(F)(I);Q	a5;a2:A	F,E;A$9,I;A$1,K;C	84a,G;Q	a4;a3:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A$1,I;A	f,K;A	f,G;a4:A	f,F;A	G,H;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,E;C	76a,H;a5:C	H,80(E)
Z(c)
a6:
Z(c)

TEXT ·Fn5297(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,76a;V$16,H,L;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),L;R$1,L;k	a3;J$56,I,L;D	L,L;X(F)(L),L;J$48,I,I;R$4,L;u	a0
C	K,l1+12(FP)
C	I,84a;V$8,H,K;C	K,80a;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a6;U	E,a2;A	32(F),E
C	l1+12(FP),K
C	76a,H;C	80a,I;A	E,G;A	F,E;A	G,F;a0:D	I,I;AA(F)(I),I;V$1,I,I;R$254,I;AL	a1;J$8,K,I;D	I,I;A$3,K;C	K,(F)(I);Q	a5;a1:J$8,K,I;D	I,I;A$2,K;C	K,(F)(I);Q	a5;a2:A	F,E;A$9,I;A$1,K;C	84a,G;Q	a4;a3:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A$1,I;A	f,K;A	f,G;a4:A	f,F;A	G,H;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,E;C	76a,H;a5:C	H,80(E)
Z(c)
a6:
Z(c)

TEXT ·Fn5319(SB),$208-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9317794,I;A$61,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A$9317794,G;R	G,E;u	a3;A	·_consts+464(SB),F;J	E,F,F;V	G,F,F;D	F,F;X(K)(F),F;V	G,E,G;N	F,a2;A	·_consts+472(SB),F;C(K)(F),F;U	F,a1;D	F,H;C(K)(H),H;U	H,a0;C	E,160a;C	G,88a;J$4,F,F;Q	bg;a0:A	f,E;Q	a4;a1:A	f,E;Q	a4;a2:A	f,E;Q	a4;a3:A	f,E;a4:U	E,a9;C	E,132a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;R$1,E;u	a8;R$2,E;k	a6;C	132a,F;D	F,H;X(G)(H),H;U	H,a5;J$1,F,F;A$8746113,E;A$1,I;Q	ba;a5:A$8746113,E;Q	b6;a6:R$3,E;k	ak;C	132a,F;D	F,H;A	H,192a;X(G)(H),L;U	L,a7;J$1,F,P;A$8866974,E;A$2,I;Q	b1;a7:A$8866974,E;Q	an;a8:C	132a,F;D	F,F;X(G)(F),F;R$49,F;u	am;R$121,F;u	am;Q	ak;a9:A	·_consts+480(SB),F;C(K)(F),F;A	I,E;A	F,I;A$9066081,K;A$12,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,aa;A	f,L;Q	ab;aa:D	E,L;C(H)(L),L;J$20,L,L;D	L,L;A	·_consts+488(SB),P;C(H)(P),P;C(H)(L),L;N	L,ab;A	P,L;ab:N	L,ac;A	F,K;A	f,G;Q	aj;ac:C	L,128a;J$16,L,P;D	P,P;A	P,192a;C(H)(P),H;R$4,H;k	ad;J$20,L,I;A	F,E;A$4,K;A$8879606,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,ai;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;ad:R$3,H;k	ae;J$20,L,I;A	F,E;A$3,K;A$8578816,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,ah;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;ae:R$2,H;k	af;J$20,L,I;A	F,E;A$2,K;A$8746113,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E;U	E,ag
A	m+0(FP),F
C	128a,L;af:J$20,L,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn37968(SB);C 24a,E
A	m+0(FP),K
A	32(K),H;R$0,E;AF	NE,G;Q	aj;ag:
A	m+0(FP),E
A	32(E),H;A	E,K;A$1,G;Q	aj;ah:A	H,K;A$1,G;A	L,H;Q	aj;ai:A	H,K;A$1,G;A	L,H;aj:U	G,ak;A	H,G;Q	am;ak:A	K,E
C	l1+12(FP),I
C	l0+8(FP),K
A E,8a;S(I,K),16a;O ·gcasmFwdFn13408(SB)
A	m+0(FP),G
C	40(G),G;U	G,al;A	f,E
C E,r0+16(FP)
Z(c)
al:A	f,E
C E,r0+16(FP)
Z(c)
am:q	·_consts+496(SB),(F,H);C(G)(F),F;C	F,(G)(H);Q	ak;an:A	f,I;ao:C	E,100a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,140a
A	m+0(FP),E
A	32(E),K;C	100a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	140a,K;R	K,E;u	aq
A	m+0(FP),E
A	32(E),K;A	192a,G;X(K)(G),G;U	G,ap;C	132a,F;J$1,F,F;A$8578816,I;A$2,H;Q	av;ap:A$8578816,I;Q	ar;aq:
A	m+0(FP),K
Q	ak;ar:A	f,K;as:C	I,96a;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,156a
A	m+0(FP),E
A	32(E),K;C	96a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	156a,K;R	K,E;k	at
A	m+0(FP),K
A	32(K),G;Q	am;at:
A	m+0(FP),K
Q	ak;au:J$1,F,F;V$1,H,H;A	L,I;av:D	I,L;X(K)(L),L;U	L,az;U	H,ay;R	L,G;u	aw;C	I,116a;C	L,176a;C	F,184a;C	G,112a;C	H,180a;A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,136a
A	m+0(FP),E
C	176a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	136a,K;R	K,E;k	ax
A	m+0(FP),E
A	32(E),K;C	116a,I;C	184a,F;C	180a,H;aw:D	F,G;X(K)(G),G;J$1,I,L;N	G,au;A	L,I;Q	ar;ax:
A	m+0(FP),E
C	112a,K;C	116a,I;Q	as;ay:A	G,K;Q	as;az:A	G,K;Q	as;b0:J$1,P,P;V$1,I,I;A	T,E;b1:D	E,T;X(G)(T),T;U	T,b5;U	I,b4;R	T,L;u	b2;C	E,124a;C	T,188a;C	P,76a;C	L,120a;C	I,72a;A	K,E;A	L,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,144a
A	m+0(FP),E
C	188a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	144a,K;R	K,E;k	b3
A	m+0(FP),E
A	32(E),G;C	124a,E;C	72a,I
A	m+0(FP),K
C	132a,F;A	192a,H;C	76a,P;b2:D	P,L;X(G)(L),L;J$1,E,T;N	L,b0;A	T,E;Q	an;b3:
A	m+0(FP),K
C	120a,I;C	124a,E;Q	ao;b4:A	L,I;Q	ao;b5:A	L,I;Q	ao;b6:A	f,I;b7:C	E,92a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,148a
A	m+0(FP),E
A	32(E),K;C	92a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	148a,K;R	K,E;u	b8
A	m+0(FP),K
Q	ak;b8:
A	m+0(FP),K
A	32(K),G;Q	am;b9:J$1,F,F;V$1,I,I;A	L,E;ba:D	E,L;X(G)(L),L;U	L,be;U	I,bd;R	L,H;u	bb;C	E,108a;C	L,164a;C	F,172a;C	H,104a;C	I,168a;A	K,E;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,152a
A	m+0(FP),E
C	164a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	152a,K;R	K,E;k	bc
A	m+0(FP),E
A	32(E),G;C	108a,E;C	168a,I
A	m+0(FP),K
C	172a,F;bb:D	F,H;X(G)(H),H;J$1,E,L;N	H,b9;A	L,E;Q	b6;bc:
A	m+0(FP),K
C	104a,I;C	108a,E;Q	b7;bd:A	H,I;Q	b7;be:A	H,I;Q	b7;bf:J$4,L,L;A	F,I;C	88a,G;A	T,H;A	L,F;bg:C	H,84a;C	F,80a;A	I,E;A$9317794,I;A	H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,bh;C	84a,L;C	160a,P;J	P,L,L;A$9317794,T;V	T,L,T;D	T,T;X(H)(T),T;R$61,T;k	bi;Q	bj;bh:C	160a,P;bi:C	80a,L;D	L,T;C(H)(T),T;N	T,bf;Q	bk;bj:A$9317793,P;V	P,L,E;A	F,I;A	H,K;Q	a4;bk:A	F,I;A	H,K;A	f,E;Q	a4

TEXT ·Fn5326(SB),$208-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;J$28,I,I;D	I,I;C(K)(I),I;U	I,a1;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;N	I,a0
Z(c)
a0:
Z(c)
a1:A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9317794,I;A$61,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A$9317794,G;R	G,E;u	a5;A	·_consts+464(SB),F;J	E,F,F;V	G,F,F;D	F,F;X(K)(F),F;V	G,E,G;N	F,a4;A	·_consts+472(SB),F;C(K)(F),F;U	F,a3;D	F,H;C(K)(H),H;U	H,a2;C	E,160a;C	G,88a;J$4,F,F;Q	be;a2:A	f,E;Q	a6;a3:A	f,E;Q	a6;a4:A	f,E;Q	a6;a5:A	f,E;a6:U	E,ab;C	E,132a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;R$1,E;u	aa;R$2,E;k	a8;C	132a,F;D	F,H;X(G)(H),H;U	H,a7;J$1,F,F;A$8746113,E;A$1,I;Q	b8;a7:A$8746113,E;Q	b5;a8:R$3,E;k	am;C	132a,F;D	F,H;A	H,192a;X(G)(H),L;U	L,a9;J$1,F,P;A$8866974,E;A$2,I;Q	b0;a9:A$8866974,E;Q	ao;aa:C	132a,E;D	E,E;X(G)(E),E;R$49,E;u	an;R$121,E;u	an;Q	am;ab:A	·_consts+480(SB),F;C(K)(F),F;A	I,E;A	F,I;A$9066081,K;A$12,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,ac;A	f,L;Q	ad;ac:D	E,L;C(H)(L),L;J$20,L,L;D	L,L;A	·_consts+488(SB),P;C(H)(P),P;C(H)(L),L;N	L,ad;A	P,L;ad:N	L,ae;A	f,K;Q	al;ae:C	L,128a;J$16,L,P;D	P,P;A	P,192a;C(H)(P),H;R$4,H;k	af;J$20,L,I;A	F,E;A$4,K;A$8879606,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,ak;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;af:R$3,H;k	ag;J$20,L,I;A	F,E;A$3,K;A$8578816,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,aj;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;ag:R$2,H;k	ah;J$20,L,I;A	F,E;A$2,K;A$8746113,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E;U	E,ai
A	m+0(FP),F
C	128a,L;ah:J$20,L,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn37968(SB);C 24a,E
A	m+0(FP),K
A	32(K),H;R$0,E;AF	NE,K;Q	al;ai:
A	m+0(FP),E
A	32(E),H;A$1,K;Q	al;aj:A$1,K;A	L,H;Q	al;ak:A$1,K;A	L,H;al:U	K,am;A	H,G;Q	an;am:
Z(c)
an:A	·_consts+512(SB),E;A$1,I;n	I,(G)(E);Q	am;ao:A	f,I;ap:C	E,100a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,136a
A	m+0(FP),E
A	32(E),K;C	100a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	136a,K;R	K,E;u	am
A	m+0(FP),E
A	32(E),K;A	192a,G;X(K)(G),G;U	G,aq;C	132a,F;J$1,F,F;A$8578816,I;A$2,H;Q	au;aq:A$8578816,I;ar:A	f,K;as:C	I,96a;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,152a
A	m+0(FP),E
A	32(E),K;C	96a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	152a,K;R	K,E;k	am
A	m+0(FP),E
A	32(E),G;Q	an;at:J$1,F,F;V$1,H,H;A	L,I;au:D	I,L;X(K)(L),L;U	L,ay;U	H,ax;R	L,G;u	av;C	I,116a;C	L,176a;C	F,184a;C	G,112a;C	H,180a;A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,156a
A	m+0(FP),E
C	176a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	156a,K;R	K,E;k	aw
A	m+0(FP),E
A	32(E),K;C	116a,I;C	184a,F;C	180a,H;av:D	F,G;X(K)(G),G;J$1,I,L;N	G,at;A	L,I;Q	ar;aw:
A	m+0(FP),E
C	112a,K;C	116a,I;Q	as;ax:A	G,K;Q	as;ay:A	G,K;Q	as;az:J$1,P,P;V$1,I,I;A	T,E;b0:D	E,T;X(G)(T),T;U	T,b4;U	I,b3;R	T,L;u	b1;C	E,124a;C	T,188a;C	P,76a;C	L,120a;C	I,72a;A	K,E;A	L,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,140a
A	m+0(FP),E
C	188a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	140a,K;R	K,E;k	b2
A	m+0(FP),E
A	32(E),G;C	124a,E;C	72a,I
A	m+0(FP),K
C	132a,F;A	192a,H;C	76a,P;b1:D	P,L;X(G)(L),L;J$1,E,T;N	L,az;A	T,E;Q	ao;b2:
A	m+0(FP),K
C	120a,I;C	124a,E;Q	ap;b3:A	L,I;Q	ap;b4:A	L,I;Q	ap;b5:A	f,I;b6:C	E,92a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,144a
A	m+0(FP),E
A	32(E),K;C	92a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	144a,K;R	K,E;k	am
A	m+0(FP),E
A	32(E),G;Q	an;b7:J$1,F,F;V$1,I,I;A	L,E;b8:D	E,L;X(G)(L),L;U	L,bc;U	I,bb;R	L,H;u	b9;C	E,108a;C	L,164a;C	F,172a;C	H,104a;C	I,168a;A	K,E;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,148a
A	m+0(FP),E
C	164a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	148a,K;R	K,E;k	ba
A	m+0(FP),E
A	32(E),G;C	108a,E;C	168a,I
A	m+0(FP),K
C	172a,F;b9:D	F,H;X(G)(H),H;J$1,E,L;N	H,b7;A	L,E;Q	b5;ba:
A	m+0(FP),K
C	104a,I;C	108a,E;Q	b6;bb:A	H,I;Q	b6;bc:A	H,I;Q	b6;bd:J$4,L,L;A	F,I;C	88a,G;A	T,H;A	L,F;be:C	H,84a;C	F,80a;A	I,E;A$9317794,I;A	H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,bf;C	84a,L;C	160a,P;J	P,L,L;A$9317794,T;V	T,L,T;D	T,T;X(H)(T),T;R$61,T;k	bg;Q	bh;bf:C	160a,P;bg:C	80a,L;D	L,T;C(H)(T),T;N	T,bd;Q	bi;bh:A$9317793,P;V	P,L,E;A	F,I;A	H,K;Q	a6;bi:A	F,I;A	H,K;A	f,E;Q	a6

TEXT ·Fn5327(SB),$208-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;J$28,I,I;D	I,I;C(K)(I),I;U	I,a1;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;N	I,a0
Z(c)
a0:
Z(c)
a1:A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9317794,I;A$61,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A$9317794,G;R	G,E;u	a5;A	·_consts+464(SB),F;J	E,F,F;V	G,F,F;D	F,F;X(K)(F),F;V	G,E,G;N	F,a4;A	·_consts+472(SB),F;C(K)(F),F;U	F,a3;D	F,H;C(K)(H),H;U	H,a2;C	E,160a;C	G,88a;J$4,F,F;Q	be;a2:A	f,E;Q	a6;a3:A	f,E;Q	a6;a4:A	f,E;Q	a6;a5:A	f,E;a6:U	E,ab;C	E,132a;A	E,K;A	I,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;R$1,E;u	aa;R$2,E;k	a8;C	132a,F;D	F,H;X(G)(H),H;U	H,a7;J$1,F,F;A$8746113,E;A$1,I;Q	b8;a7:A$8746113,E;Q	b5;a8:R$3,E;k	am;C	132a,F;D	F,H;A	H,192a;X(G)(H),L;U	L,a9;J$1,F,P;A$8866974,E;A$2,I;Q	b0;a9:A$8866974,E;Q	ao;aa:C	132a,E;D	E,E;X(G)(E),E;R$49,E;u	an;R$121,E;u	an;Q	am;ab:A	·_consts+480(SB),F;C(K)(F),F;A	I,E;A	F,I;A$9066081,K;A$12,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,ac;A	f,L;Q	ad;ac:D	E,L;C(H)(L),L;J$20,L,L;D	L,L;A	·_consts+488(SB),P;C(H)(P),P;C(H)(L),L;N	L,ad;A	P,L;ad:N	L,ae;A	f,K;Q	al;ae:C	L,128a;J$16,L,P;D	P,P;A	P,192a;C(H)(P),H;R$4,H;k	af;J$20,L,I;A	F,E;A$4,K;A$8879606,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,ak;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;af:R$3,H;k	ag;J$20,L,I;A	F,E;A$3,K;A$8578816,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),H
A	32(H),L;U	E,aj;A	192a,P;C(L)(P),L;A	H,F;A	L,H;C	128a,L;ag:R$2,H;k	ah;J$20,L,I;A	F,E;A$2,K;A$8746113,G;A	K,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E;U	E,ai
A	m+0(FP),F
C	128a,L;ah:J$20,L,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn37968(SB);C 24a,E
A	m+0(FP),K
A	32(K),H;R$0,E;AF	NE,K;Q	al;ai:
A	m+0(FP),E
A	32(E),H;A$1,K;Q	al;aj:A$1,K;A	L,H;Q	al;ak:A$1,K;A	L,H;al:U	K,am;A	H,G;Q	an;am:
Z(c)
an:A	·_consts+512(SB),E;n	f,(G)(E);Q	am;ao:A	f,I;ap:C	E,100a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,136a
A	m+0(FP),E
A	32(E),K;C	100a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	136a,K;R	K,E;u	am
A	m+0(FP),E
A	32(E),K;A	192a,G;X(K)(G),G;U	G,aq;C	132a,F;J$1,F,F;A$8578816,I;A$2,H;Q	au;aq:A$8578816,I;ar:A	f,K;as:C	I,96a;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,152a
A	m+0(FP),E
A	32(E),K;C	96a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	152a,K;R	K,E;k	am
A	m+0(FP),E
A	32(E),G;Q	an;at:J$1,F,F;V$1,H,H;A	L,I;au:D	I,L;X(K)(L),L;U	L,ay;U	H,ax;R	L,G;u	av;C	I,116a;C	L,176a;C	F,184a;C	G,112a;C	H,180a;A	G,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,156a
A	m+0(FP),E
C	176a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	156a,K;R	K,E;k	aw
A	m+0(FP),E
A	32(E),K;C	116a,I;C	184a,F;C	180a,H;av:D	F,G;X(K)(G),G;J$1,I,L;N	G,at;A	L,I;Q	ar;aw:
A	m+0(FP),E
C	112a,K;C	116a,I;Q	as;ax:A	G,K;Q	as;ay:A	G,K;Q	as;az:J$1,P,P;V$1,I,I;A	T,E;b0:D	E,T;X(G)(T),T;U	T,b4;U	I,b3;R	T,L;u	b1;C	E,124a;C	T,188a;C	P,76a;C	L,120a;C	I,72a;A	K,E;A	L,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,140a
A	m+0(FP),E
C	188a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	140a,K;R	K,E;k	b2
A	m+0(FP),E
A	32(E),G;C	124a,E;C	72a,I
A	m+0(FP),K
C	132a,F;A	192a,H;C	76a,P;b1:D	P,L;X(G)(L),L;J$1,E,T;N	L,az;A	T,E;Q	ao;b2:
A	m+0(FP),K
C	120a,I;C	124a,E;Q	ap;b3:A	L,I;Q	ap;b4:A	L,I;Q	ap;b5:A	f,I;b6:C	E,92a;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,144a
A	m+0(FP),E
A	32(E),K;C	92a,G;D	G,G;X(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	144a,K;R	K,E;k	am
A	m+0(FP),E
A	32(E),G;Q	an;b7:J$1,F,F;V$1,I,I;A	L,E;b8:D	E,L;X(G)(L),L;U	L,bc;U	I,bb;R	L,H;u	b9;C	E,108a;C	L,164a;C	F,172a;C	H,104a;C	I,168a;A	K,E;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,148a
A	m+0(FP),E
C	164a,I;A E,8a;C I,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	148a,K;R	K,E;k	ba
A	m+0(FP),E
A	32(E),G;C	108a,E;C	168a,I
A	m+0(FP),K
C	172a,F;b9:D	F,H;X(G)(H),H;J$1,E,L;N	H,b7;A	L,E;Q	b5;ba:
A	m+0(FP),K
C	104a,I;C	108a,E;Q	b6;bb:A	H,I;Q	b6;bc:A	H,I;Q	b6;bd:J$4,L,L;A	F,I;C	88a,G;A	T,H;A	L,F;be:C	H,84a;C	F,80a;A	I,E;A$9317794,I;A	H,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;N	E,bf;C	84a,L;C	160a,P;J	P,L,L;A$9317794,T;V	T,L,T;D	T,T;X(H)(T),T;R$61,T;k	bg;Q	bh;bf:C	160a,P;bg:C	80a,L;D	L,T;C(H)(T),T;N	T,bd;Q	bi;bh:A$9317793,P;V	P,L,E;A	F,I;A	H,K;Q	a6;bi:A	F,I;A	H,K;A	f,E;Q	a6

TEXT ·Fn5365(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),G;D	I,F;C(G)(F),I;C	I,40a;J$8,I,F;D	F,F;C(G)(F),F;U	F,a0;J$4,F,H;D	H,H;X(G)(H),H;AK$6,H,a0;D	F,H;C(G)(H),L;V$1,L,P;C	P,(G)(H);R$1,L;k	a0;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;C	40a,I;a0:J$36,I,F;D	F,F;C(G)(F),F;U	F,a1;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;C	40a,I;a1:J$32,I,F;D	F,F;C(G)(F),F;U	F,a3;J$4,F,H;D	H,H;X(G)(H),L;AK$6,L,a3;D	F,L;C(G)(L),P;V$1,P,T;C	T,(G)(L);R$1,P;k	a3;C	F,44a;A	H,48a;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;A	48a,G;X(K)(G),K;AG$7,K,a2;C	44a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	40a,I;Q	a3;a2:C	44a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	40a,I;a3:A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13620(SB)
A	m+0(FP),E
C	40(E),G;U	G,a5;a4:
Z(c)
a5:C	40a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
Z(c)

TEXT ·Fn5366(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),G;D	I,F;C(G)(F),I;C	I,40a;J$8,I,F;D	F,F;C(G)(F),F;U	F,a0;J$4,F,H;D	H,H;X(G)(H),H;AK$6,H,a0;D	F,H;C(G)(H),L;V$1,L,P;C	P,(G)(H);R$1,L;k	a0;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;C	40a,I;a0:J$36,I,F;D	F,F;C(G)(F),F;U	F,a1;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;C	40a,I;a1:J$32,I,F;D	F,F;C(G)(F),F;U	F,a3;J$4,F,H;D	H,H;X(G)(H),L;AK$6,L,a3;D	F,L;C(G)(L),P;V$1,P,T;C	T,(G)(L);R$1,P;k	a3;C	F,44a;A	H,48a;A	F,I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;A	48a,G;X(K)(G),K;AG$7,K,a2;C	44a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	40a,I;Q	a3;a2:C	44a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	40a,I;a3:A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13620(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;C	40a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn5378(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	a9;a0:
A	E,m+0(FP)
A	32(E),H;V$32,F,F;C	F,80(E);D	I,F;C(H)(F),I;C	I,60a;J$60,I,F;D	F,F;C(H)(F),F;D	F,L;C(H)(L),L;J$20,L,L;D	L,L;C(H)(L),L;U	L,a1;q	56(E),(H,P);s	P,L;AB	a8;J	L<<4,H,H;q(H),(H,y);A	Ty5(SB),L;s	L,H;k	a7;A(y),H;A	I,K;A$1,G;A	F,I;O(H)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),H;C	60a,I;a1:J$40,I,K;D	K,K;C(H)(K),K;U	K,a2;J$4,K,G;D	G,G;X(H)(G),G;AK$6,G,a2;D	K,G;C(H)(G),F;V$1,F,L;C	L,(H)(G);R$1,F;k	a2;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),H;C	60a,I;a2:J$8,I,K;D	K,K;X(H)(K),G;U	G,a3;A	K,64a;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),H;A	64a,K;C	f,(H)(K);C	60a,I;a3:J$24,I,K;D	K,K;X(H)(K),K;U	K,a4;J$16,I,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;C	60a,I;a4:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a6;a5:
Z(c)
a6:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a7:A	H,E;A	L,I;A	Ty1(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn5442(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	ad;a0:A	32(E),F;V$32,G,G;C	G,80(E);J$4,I,G;D	G,G;C(F)(G),H;U	H,a9
A	E,m+0(FP)
C	I,l0+8(FP)
A	G,64a;C	H,52a;D	H,L;C(F)(L),P;U	P,a1;J$8,P,T;D	T,T;C(F)(T),T;J$12,T,T;D	T,T;C(F)(T),F;q	56(E),(T,Y);s	Y,F;AB	ac;J	F<<4,T,F;q(F),(F,y);A	Ty10(SB),T;s	T,F;k	ab;A	L,56a;A(y),G;A	P,I;A	f,K;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),F;A	56a,K;C	f,(F)(K)
C	l0+8(FP),I
A	64a,G;C	52a,H;a1:J$20,H,K;D	K,K;C(F)(K),L;U	L,a4;A	K,56a;J$16,I,P;D	P,P;X(F)(P),F;AG$0,F,a2;A	L,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;Q	a3;a2:A	L,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K;a3:A	56a,G;C	f,(K)(G)
C	l0+8(FP),I
A	64a,G;C	52a,H;A	K,F;a4:J$16,I,K;D	K,K;X(F)(K),K;AG$0,K,a5;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),G;Q	a8;a5:A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a7;a6:
Z(c)
a7:A	32(K),G;a8:A	64a,E;C	f,(G)(E);Q	aa;a9:A	E,K;aa:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
ab:A	F,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn557(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$4,H,H;C	H,(F)(L);A$9223099,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;AI$1,E;u	a6;A	32(F),K;C	68a,G;V$4,G,H;D	H,H;C(K)(H),H;J$16,H,L;D	L,L;C(K)(L),K;N	K,a0;A	F,E;A$1,I;A E,8a;C I,16a;O ·gcasmFwdFn11516(SB)
A	m+0(FP),K
C	40(K),G;N	G,a2;A	K,F;Q	a6;a0:J$20,H,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn593(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;N	E,a1;A	K,E;A	f,I;A$2,K;A$8776033,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;N	L,a2;A	32(H),E;A$-1,I;Q	a4;a1:A	32(K),G;J$8,E,F;D	F,F;C(G)(F),G;C	G,64a;A	E,I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn595(SB)
A	m+0(FP),K
C	40(K),G;U	G,a3;a2:
Z(c)
a3:A	32(K),E;C	64a,I;A	K,H;a4:CMN$1,I;k	a5
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,K;C	K,(E)(I);A	H,F;Q	a6;a5:
C	l1+12(FP),K
J$8,K,G;D	G,G;A$4,F;C	F,(E)(G);D	K,K;A	I,(E)(K);A	H,F;a6:C	68a,E;C	E,80(F)
Z(c)

TEXT ·Fn5739(SB),$160-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;C	H,132a;V$16,H,L;A	32(E),P;C	L,80(E);U	I,a0;U	G,a0;J$16,G,T;D	T,T;C(P)(T),Y;U	Y,a0
C	I,l0+8(FP)
C	K,l1+12(FP)
C	L,140a;A	T,144a;J$20,G,K;C	K,136a;A	Y,G;A$1,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn5898(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a2;A	32(H),W;N	E,a1;A	H,E;C	132a,H;C	140a,L;A	W,P;a0:V$12,H,G;D	G,G;A$22,F;C	F,(P)(G);V$8,H,G;D	G,G;A$404,F;A	F,(P)(G);D	L,G;A$9005746,F;C	F,(P)(G);A	f,I;A	L,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11073(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A E,8a;O ·gcasmFwdFn11074(SB);C 16a,E
A	m+0(FP),E
C	40(E),I;N	I,a2;A$9606521,I;A$81,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn10962(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A$9338806,I;A$31,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn10962(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a4;Q	a2;a1:A	144a,d;C(W)(d),L
C	l0+8(FP),I
A	E,K;A$8792238,G;A	f,F
C	l1+12(FP),P
A	f,T;A	f,Y;A	H,E;C	136a,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn5740(SB);C 56a,E
A	m+0(FP),W
C	40(W),d;U	d,a3;a2:
Z(c)
a3:A	W,G;a4:C	132a,E;C	E,80(G)
Z(c)

TEXT ·Fn5769(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),H;J$28,I,L;D	L,L;C(H)(L),L;N	L,a2;J$16,I,L;D	L,L;C(H)(L),L;J$20,L,P;D	P,P;C(H)(P),P;D	P,P;C(H)(P),P;V	P,L,L;D	L,L;C(H)(L),L;N	L,a0;A	·_consts+520(SB),L;C(H)(L),I;A	f,K;A$8520894,G;A	f,F;A E,8a;C I,16a;A K,24a;S(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),H
C	40(H),H;N	H,a3
Z(c)
a0:
C	K,l1+12(FP)
J$20,L,I;C	I,100a;A E,8a;C I,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,108a;J$28,E,K;r$-8,K,I
A	m+0(FP),E
A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),F;J$16,E,H;D	H,H;C	108a,G;C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);U	G,a1;C	E,104a;A	F,112a;J$20,E,I;A	K,E;C	100a,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	104a,E;C	108a,G;A	112a,F;a1:
C	l1+12(FP),I
J$8,I,K;D	K,K;A$262,H;C	H,(F)(K);D	I,I;C	E,(F)(I);J	G,E,E;J$20,E,E;D	E,E;n	f,(F)(E)
Z(c)
a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a4;a3:
Z(c)
a4:
Z(c)

TEXT ·Fn5804(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),K;J$28,I,G;D	G,G;C(K)(G),G;N	G,a4;J$16,I,G;D	G,G;C(K)(G),G;J$20,G,F;D	F,F;C(K)(F),F;D	F,F;C(K)(F),F;V	F,G,G;D	G,G;C(K)(G),I;U	I,a3;J$122,I,F;D	F,F;AA(K)(F),F;AG$5,F,a2;A	G,64a;J$48,I,F;D	F,F;C(K)(F),H;U	H,a1;J$4,H,L;D	L,L;X(K)(L),L;AK$6,L,a0;D	H,L;C(K)(L),P;V$1,P,T;C	T,(K)(L);R$1,P;k	a0;C	I,52a;A	F,56a;A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),K;C	52a,I;A	64a,G;A	56a,F;a0:C	f,(K)(F);a1:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),E;A	64a,I;C	f,(E)(I)
Z(c)
a2:AK$8,F,a3;J$96,I,F;D	F,F;C(K)(F),H;V$1,H,H;C	H,(K)(F);C	f,(K)(G);J$104,I,G;D	G,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn5828(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;a3:
Z(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn5967(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;C	80(E),F;V$16,F,H;C	H,80(E);J$24,K,L;D	L,L;C(G)(L),L;R$2,L;k	a2;J$8,K,L;D	L,L;X(G)(L),P;AG$2,P,a1;J$20,K,P;D	P,P;D(G)(P),P;CBZ	P,a0;J$16,K,P;D	P,P;C(G)(P),P;J$8,P,T;D	T,T;X(G)(T),T;N	T,a6;a0:A	f,T;Q	a7;a1:J$16,K,P;D	P,P;C(G)(P),P;J$12,K,T;D	T,T;C(G)(T),T;J	T<<2,P,T;D	T,T;C(G)(T),T;AI$1,T;k	a4;A	f,P;Q	a6;a2:A	f,I;a3:C	F,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a4:J	P,T,T;J$16,T,Y;D	Y,Y;A(G)(Y),Y;CBNZ	Y,a5;J$24,T,Y;D	Y,Y;C(G)(Y),Y;U	Y,a7;a5:J$12,T,T;D	T,T;C(G)(T),T;AI$1,T;k	a4;A	f,P;a6:A	P,T;a7:U	T,aa;J$8,T,P;D	P,P;X(G)(P),P;R$6,P;k	a9;D	T,P;C(G)(P),P;J$16,P,T;D	T,T;C(G)(T),T;R$16,T;k	a8;J$21,P,P;A	H,T;A$8,Y;Q	ac;a8:A	f,I;Q	a3;a9:A	f,I;Q	a3;aa:A	f,I;Q	a3;ab:V$1,Y,Y;J$2,P,P;J$1,H,H;ac:V$1,P,W;D	W,W;X(G)(W),W;A	W,d;A$223,j;r	j,W,W;V$65,W,l;V$71,W,W;AJ	l,W,W;D	W,l;AJ$48,d,t;V$10,t,t;Ag$31,t,$1,t;AC	l>>31,t,l;U	l,ae;D	P,l;X(G)(l),l;A	l,t;r	j,l,l;V$65,l,v;V$71,l,z;AJ	v,z,v;D	v,z;AJ$48,t,t;V$10,t,t;Ag$31,t,$1,t;AC	z>>31,t,t;U	t,ad;Ag$31,v,$1,t;A$217,v;r	v,t,t;J	t,l,l;V$16,l,l;Ag$31,W,$1,W;A$9,t;r	t,W,W;J	W,d,W;AC	W<<4,l,W;D	H,d;n	W,(G)(d);R$1,Y;k	ab;A$1,H;Q	af;ad:A	f,H;Q	af;ae:A	f,H;af:U	H,ai;X(G)(L),H;AG$2,H,ah;J$20,K,H;D	H,H;D(G)(H),H;s$1,H;AZ	ag;J$16,K,K;D	K,K;C(G)(K),K;J$24,K,H;D	H,H;X(G)(H),H;U	H,ag;J$16,K,K;Q	al;ag:A	f,K;Q	al;ah:J$16,K,H;D	H,H;C(G)(H),H;J$12,K,K;D	K,K;C(G)(K),K;AC$1,K,K;J	K<<2,H,K;D	K,K;C(G)(K),K;AI$1,K;k	aj;A	f,K;Q	al;ai:A	f,I;Q	a3;aj:J	H,K,K;J$16,K,L;D	L,L;A(G)(L),L;s$1,L;k	ak;J$24,K,L;D	L,L;C(G)(L),L;U	L,al;ak:J$12,K,K;D	K,K;C(G)(K),K;AI$1,K;k	aj;A	f,K;al:U	K,ao;J$8,K,H;D	H,H;X(G)(H),H;R$6,H;k	an;D	K,K;C(G)(K),K;J$16,K,H;D	H,H;C(G)(H),H;R$16,H;k	am;J$21,K,K;AC$8,T,H;A$8,L;Q	aq;am:A	f,I;Q	a3;an:A	f,I;Q	a3;ao:A	f,I;Q	a3;ap:V$1,L,L;J$2,K,K;J$1,H,H;aq:V$1,K,P;D	P,P;X(G)(P),P;A	P,Y;r	j,P,P;V$65,P,W;V$71,P,P;AJ	W,P,P;D	P,W;AJ$48,Y,d;V$10,d,d;Ag$31,d,$1,d;AC	W>>31,d,W;U	W,as;D	K,W;X(G)(W),W;A	W,d;r	j,W,W;V$65,W,l;V$71,W,t;AJ	l,t,l;D	l,t;AJ$48,d,d;V$10,d,d;Ag$31,d,$1,d;AC	t>>31,d,d;U	d,ar;Ag$31,l,$1,d;A$217,l;r	l,d,d;J	d,W,W;V$16,W,W;Ag$31,P,$1,P;A$9,d;r	d,P,P;J	P,Y,P;AC	P<<4,W,P;D	H,Y;n	P,(G)(Y);R$1,L;k	ap;A$1,K;Q	at;ar:A	f,K;Q	at;as:A	f,K;at:N	K,au;A	f,I;Q	a3;au:D	T,K;A(G)(K),K;J$8,I,H;D	H,H;A	K,(G)(H);V$8,F,K;D	K,K;A(G)(K),K;D	I,H;A	K,(G)(H);A$1,I;Q	a3

TEXT ·Fn6015(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;C	80(E),P;C	P,84a;V$16,P,T;C	T,80(E);J$28,I,T;D	T,T;C(L)(T),T;R$1,T;k	a1;J$56,I,T;D	T,T;X(L)(T),T;J$48,I,Y;R$7,T;u	a0;A$9,I;A$1,K;A$6,G;Q	a2;a0:
C	K,l1+12(FP)
J$16,I,K;D	K,K;D	Y,G;C(L)(G),I;C(L)(K),K;C	K,80a;A E,8a;C I,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	32(K),G
C	l1+12(FP),F
J$8,F,H;D	H,H;A$775,L;C	L,(G)(H);D	F,H;C	E,(G)(H);C	80a,H;V$16,H,H;D	H,H;A(G)(H),H;C	84a,L;V$8,L,P;D	P,P;A	H,(G)(P);V$8,L,I;A	K,E;A	F,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn8595(SB)
A	m+0(FP),G
C	40(G),F;N	F,a4;Q	a3;a1:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$1,I;A	f,K;A	f,G;A	f,Y;a2:A	G,F;A	Y,H;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a4;A	L,G;a3:C	84a,E;C	E,80(G)
Z(c)
a4:
Z(c)

TEXT ·Fn6035(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$80,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$76,H,L;D	L,L;V$68,H,P;C	P,(F)(L);D	G,L;V$48,H,H;C	H,(F)(L);A$8869253,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;AI$1,E;k	a0;C	68a,I;A	F,K;Q	a4;a0:A	F,E;A$27996056,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;U	G,a2;a1:
Z(c)
a2:A	32(K),E;C	68a,I;V$32,I,G;D	G,G;C(E)(G),G;A	·_consts+528(SB),F;C	G,(E)(F);V$36,I,F;D	F,F;C(E)(F),F;A	·_consts+536(SB),H;C	F,(E)(H);V$40,I,F;D	F,F;C(E)(F),F;A	·_consts+544(SB),H;C	F,(E)(H);AP$65280,G;u	a3;D	F,G;C(E)(G),F;J$1,F,F;C	F,(E)(G);a3:
C	l1+12(FP),G
J$8,G,G;D	G,G;A$3,F;C	F,(E)(G);A	·_consts+552(SB),G;A$4547,F;C	F,(E)(G);a4:C	I,80(K)
Z(c)

TEXT ·Fn6355(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),H
C l5+28(FP),L
A	32(E),F;C	80(E),H;C	H,96a;V$48,H,L;C	L,100a;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$20,H,L;D	L,L;V$16,H,P;C	P,(F)(L);V$24,H,L;D	L,L;V$8,H,P;C	P,(F)(L);V$28,H,L;D	L,L;V$12,H,P;C	P,(F)(L);V$32,H,L;D	L,L;V$4,H,P;C	P,(F)(L);V$32,H,G;A$8549570,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a1;AI$1,E;k	a0;A$-1,E;Q	a3;a0:A	32(F),P;C	96a,T;V$4,T,Y;D	Y,Y;C(P)(Y),Y;C	100a,L;D	L,W;C	Y,(P)(W);V$12,T,Y;D	Y,Y;C(P)(Y),Y;V$44,T,W;D	W,W;C	Y,(P)(W);V$8,T,Y;D	Y,Y;C(P)(Y),Y;V$40,T,W;D	W,W;C	Y,(P)(W);V$16,T,Y;D	Y,Y;C(P)(Y),Y;V$36,T,T;D	T,T;C	Y,(P)(T);A	F,E
C	l1+12(FP),I
C	l5+28(FP),K
C	l3+20(FP),G
C	l2+16(FP),F
A$8573340,H;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;U	T,a2;a1:A	f,E
C E,r0+32(FP)
Z(c)
a2:A	32(P),I
C	l4+24(FP),K
D	K,K;C	E,(I)(K);A	P,F;A	f,E;a3:C	96a,I;C	I,80(F)
C E,r0+32(FP)
Z(c)

TEXT ·Fn6523(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),H;C	H,76a;V$16,H,L;A	32(E),P;C	L,80(E);N	G,a3;J$8,K,F;D	F,F;X(P)(F),F;R$6,F;k	a0;D	K,F;C(P)(F),F;J$16,F,H;D	H,H;C(P)(H),G;J$20,F,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),F
C	40(F),H;N	H,a6;Q	a5;a0:A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a6;C	E,84a;A	32(K),F;J$16,E,H;D	H,H;C(F)(H),G;J$20,E,F;A	K,E
C	l0+8(FP),I
A	F,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A	32(E),K;C	84a,I;J$4,I,G;D	G,G;X(K)(G),G;AG$6,G,a1;A	E,F;Q	a5;a1:D	I,G;C(K)(G),F;V$1,F,H;C	H,(K)(G);R$1,F;u	a2;A	E,F;Q	a5;a2:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	K,F;Q	a5;a3:V$8,H,L;V$4,H,F;A	G,I;A	L,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn6515(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a6;C	E,72a;A	32(H),F;C	76a,L;V$8,L,P;D	P,P;C(F)(P),K;C	K,80a;V$4,L,L;D	L,L;C(F)(L),G;A	H,E
C	l0+8(FP),I
A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;C	72a,I;N	I,a4;A	E,F;Q	a5;a4:C	80a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	K,F;a5:C	76a,E;C	E,80(F)
Z(c)
a6:
Z(c)

TEXT ·Fn6609(SB),$80-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
n(E),AR;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13251(SB);C 32a,E;U	E,a1
A	m+0(FP),I
A	32(I),I;J$8,E,K;D	K,K;X(I)(K),G;R$10,G;u	a0;D	E,G;C(I)(G),G;J$4,E,E;D	E,E;C(I)(E),E;C(I)(K),K
C	l3+20(FP),F
J$8,F,H;D	H,H;C	K,(I)(H);J$4,F,H;D	H,H;C	E,(I)(H);D	F,E;C	G,(I)(E);AP$65280,K;u	a1;D	G,E;C(I)(E),K;J$1,K,K;C	K,(I)(E)
Z(c)
a0:D	E,E;C(I)(E),E;J$8,E,K;D	K,K;C(I)(K),K;J$12,E,G;D	G,G;C(I)(G),G;J$16,E,E;D	E,E;C(I)(E),E
C	l3+20(FP),F
J$8,F,H;D	H,H;C	E,(I)(H);J$4,F,H;D	H,H;C	G,(I)(H);D	F,G;C	K,(I)(G);AP$65280,E;u	a1;D	K,E;C(I)(E),K;J$1,K,K;C	K,(I)(E);a1:
Z(c)

TEXT ·Fn7142(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,L;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),L;N	L,a3;J$16,I,L;D	L,L;C(F)(L),L;V$16,L,L;D	L,L;C(F)(L),L;N	L,a1;A	·_consts+192(SB),L;C(F)(L),L;U	L,a0;J$16,L,L;D	L,L;C(F)(L),L;A	·_consts+560(SB),P;C(F)(P),F;R	L,F;u	a4;a0:A	f,I;A$8521472,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,H;Q	a4;a1:J$5,L,P;D	P,P;X(F)(P),P;AG$5,P,a2;J$28,L,L;D	L,L;C(F)(L),L;V$9,L,P;D	P,P;X(F)(P),P;AK$5,P,a2;V$16,L,L;D	L,L;A(F)(L),L;V$8,H,P;D	P,P;A	L,(F)(P);V$8,H,I;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7101(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,H;Q	a4;a2:J$8,K,I;D	I,I;A$1,K;C	K,(F)(I);Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a5;A	I,E;C	68a,H;a4:C	H,80(E)
Z(c)
a5:
Z(c)

TEXT ·Fn7144(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,L;C	L,80(E);J$28,I,L;D	L,L;C(F)(L),L;N	L,a3;J$16,I,L;D	L,L;C(F)(L),L;V$16,L,L;D	L,L;C(F)(L),L;N	L,a1;A	·_consts+192(SB),L;C(F)(L),L;U	L,a0;J$16,L,L;D	L,L;C(F)(L),L;A	·_consts+560(SB),P;C(F)(P),F;R	L,F;u	a4;a0:A	f,I;A$8521472,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,H;Q	a4;a1:J$5,L,P;D	P,P;X(F)(P),P;AG$5,P,a2;J$28,L,L;D	L,L;C(F)(L),L;V$9,L,P;D	P,P;X(F)(P),P;AG$5,P,a2;V$16,L,L;D	L,L;A(F)(L),L;V$8,H,P;D	P,P;A	L,(F)(P);V$8,H,I;A$1,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7101(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	F,E;C	68a,H;Q	a4;a2:J$8,K,I;D	I,I;A$1,K;C	K,(F)(I);Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a5;A	I,E;C	68a,H;a4:C	H,80(E)
Z(c)
a5:
Z(c)

TEXT ·Fn7322(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;N	H,a2;J$16,I,H;D	H,H;C(F)(H),H;V$32,H,H;D	H,H;C(F)(H),H;U	H,a1;J$72,H,L;D	L,L;C(F)(L),L;U	L,a1;R$3,L;u	a1;A	·_consts+568(SB),E;C(F)(E),E;R	H,E;u	a0;J$188,H,E;D	E,E;C(F)(E),I;a0:J$32,I,E;D	E,E;C(F)(E),E;N	E,a6;Q	a5;a1:A	f,I;A$9039604,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a3
Z(c)
a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a4;a3:
Z(c)
a4:
Z(c)
a5:J$8,K,E;D	E,E;A$1,I;C	I,(F)(E)
Z(c)
a6:J$12,E,I;D	I,I;C(F)(I),I;U	I,a7;D	I,I;X(F)(I),I;R$1,I;k	a8;a7:J$32,E,E;D	E,E;C(F)(E),E;N	E,a6;Q	a5;a8:D	E,E;C(F)(E),E;J$20,E,E;D	E,E;D(F)(E),E;J$8,K,I;D	I,I;A$4,G;C	G,(F)(I);D	K,I;A	E,(F)(I)
Z(c)

TEXT ·Fn7361(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;A$-384,F;Q	a1;a0:J$48,F,F;a1:A	·_consts+576(SB),H;J	F,H,H;D	H,H;C(E)(H),H;U	H,a5;A	·_consts+584(SB),H;J	F,H,H;D	H,H;C(E)(H),H;U	H,a4;A	·_consts+592(SB),H;J	F,H,H;D	H,H;C(E)(H),H;U	H,a3;A	·_consts+600(SB),H;J	F,H,H;D	H,H;C(E)(H),H;U	H,a2;AI$48,F;k	a0
Z(c)
a2:A$27822996,H;J	F,H,F;Q	a6;a3:A$27822984,H;J	F,H,F;Q	a6;a4:A$27822972,H;J	F,H,F;Q	a6;a5:A$27822960,H;J	F,H,F;a6:J$12,F,H;D	H,H;C	f,(E)(H);J$8,F,H;D	H,H;C	G,(E)(H);J$4,F,G;D	G,G;C	K,(E)(G);D	F,K;C	I,(E)(K)
Z(c)

TEXT ·Fn7388(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$28,I,F;D	F,F;C(G)(F),F;N	F,a4;A	·_consts+608(SB),F;C(G)(F),F;R$2,F;k	a3;A	·_consts+616(SB),F;X(G)(F),F;R$10,F;k	a2;A	·_consts+624(SB),F;C(G)(F),F;J$16,F,H;D	H,H;X(G)(H),L;R$7,L;k	a2
C	K,l1+12(FP)
J$8,F,F;D	F,F;C(G)(F),I;D	I,L;C(G)(L),G;R$2,G;AY	a1;A	H,80a;A	F,72a;C	I,60a;A	L,64a;A E,8a;C I,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),G;A	80a,F;A$775,H;C	H,(G)(F);A	72a,F;C	E,(G)(F);C	60a,H;J$4,H,H;D	H,H;X(G)(H),H;AG$6,H,a0;A	E,I;A	K,E;Q	a1;a0:A	64a,H;C(G)(H),L;V$1,L,L;C	L,(G)(H);C(G)(F),E;A	E,I;A	K,E;a1:A E,8a;C I,16a;O ·gcasmFwdFn13316(SB)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),G
C	l1+12(FP),K
a2:J$8,K,E;D	E,E;A$3,I;C	I,(G)(E)
Z(c)
a3:J$8,K,E;D	E,E;A$2,I;C	I,(G)(E)
Z(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn7480(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;N	H,a3
C	K,l1+12(FP)
J$16,I,H;D	H,H;C(F)(H),H;V$72,H,I;D	I,L;C(F)(L),L;U	L,a2;D	L,L;C(F)(L),L;U	L,a2;V$44,H,H;D	H,H;C(F)(H),H;R$3,H;AL	a0;A	·_consts+632(SB),P;J	H,P,H;D	H,H;X(F)(H),H;J	L,H,H;D	H,H;C(F)(H),L;a0:C	I,76a;A	L,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7461(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;N	E,a1;A	f,E;Q	a5;a1:A	f,I;Q	a7;a2:A	f,I;A$9022258,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;A	f,E;Q	a5;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;N	I,a4
Z(c)
a4:
Z(c)
a5:
C	l1+12(FP),I
J$8,I,K;D	K,K;A$4,G;C	G,(H)(K);D	I,I;A	E,(H)(I)
Z(c)
a6:A	H,I;A	L,H;a7:A	I,80a;J$24,E,L;D	L,L;C(H)(L),K;A	F,E;C	76a,I;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7461(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;A	80a,H;J$1,H,H;A	32(F),L;N	E,a6;A	H,E;A	L,H;Q	a5

TEXT ·Fn7830(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	F,64a;V$16,F,F;C	F,68a;C	F,80(E);A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn7817(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),F
C	l2+16(FP),I
J$56,I,H;D	H,H;C(F)(H),L;N	L,a5;A$4294967296,L;s	L,E;AB	a0;CBZ	E,a1;A	E,72a;A	E,I;A	G,E;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a2;A	32(K),G;C	64a,F;V$4,F,H;D	H,H;A	H,80a;C	E,(G)(H)
C	l2+16(FP),G
J$100,G,I;V$4,F,G;A	K,E;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),E;A	80a,I;C(E)(I),I
C	l1+12(FP),K
J$20,K,F;D	F,F;A	72a,H;C	H,(E)(F);J$16,K,K;D	K,K;C	I,(E)(K);Q	a5;a0:A	H,80a;C	68a,H;D	H,L;A$8668155,P;C	P,(F)(L);A	G,E;A$8635152,K;A	H,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7818(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),F;A	80a,H;C(F)(H),F;N	F,a4
C	l2+16(FP),I
A	E,G;a1:A	G,E;A$9435658,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7818(SB)
A	m+0(FP),F
C	40(F),H;U	H,a3;a2:
Z(c)
a3:A	F,G;Q	a5;a4:A	E,G;a5:C	64a,E;C	E,80(G)
Z(c)

TEXT ·Fn7849(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),H;C	H,72a;V$32,H,L;C	L,84a;C	L,80(E);V$8,H,P;D	P,P;A	f,(F)(P);V$16,H,P;D	P,P;A	f,(F)(P);J$8,I,P;D	P,P;X(F)(P),P;R$6,P;k	a0;D	I,P;C(F)(P),P;A	f,I;Q	a1;a0:A E,8a;C I,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a4;A	32(K),F
C	l2+16(FP),G
C	72a,H;A	E,P;A	P,I;A	K,E;a1:C	P,76a;C	I,80a;J$128,G,L;D	L,L;C(F)(L),G;V$16,H,I;A	P,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7864(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;U	E,a2;C	72a,K;V$12,K,G;D	G,G;C(H)(G),G
C	l1+12(FP),L
D	L,L;C	G,(H)(L);Q	a3;a2:C	84a,G;D	G,L;C	76a,P;J$20,P,P;C	P,(H)(L);A	F,E
C	l2+16(FP),I
A$8545405,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn7818(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),H;C	72a,K;A	E,F;a3:C	80a,E;U	E,a6;J$4,E,G;D	G,G;X(H)(G),G;AK$6,G,a6;D	E,G;C(H)(G),L;V$1,L,P;C	P,(H)(G);R$1,L;k	a6;A	E,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a5;a4:
Z(c)
a5:A	K,F;C	72a,K;a6:C	K,80(F)
Z(c)

TEXT ·Fn7964(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;V$12,H,L;D	L,L;V$8,H,P;C	P,(F)(L);D	G,L;V$4,H,H;C	H,(F)(L);A$8635180,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),H;AI$1,E;u	a1;C	68a,L;V$8,L,P;D	P,P;C(H)(P),P;R$32,P;u	a0;A	·_consts+640(SB),L;C(H)(L),I;A	F,E;A$1,K;A$8837679,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn11514(SB)
A	m+0(FP),H
C	40(H),L;N	L,a2;Q	a4;a0:V$4,L,G;D	G,G;C(H)(G),K;C	80(F),G;C	G,64a;V$160,G,I;C	I,80(F);A	F,E;A E,8a;S(I,K),16a;O ·gcasmFwdFn36989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	64a,H;C	H,80(G)
C	l1+12(FP),H
J$8,H,H;D	H,H;R$0,E;A$2,L;A$3,P;w	NE,L,P,L;C	L,(F)(H);A	G,H;Q	a4;a1:A	·_consts+192(SB),K;C(H)(K),I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn7880(SB)
A	m+0(FP),K
C	40(K),G;U	G,a3;a2:
Z(c)
a3:A	K,H;a4:C	68a,E;C	E,80(H)
Z(c)

TEXT ·Fn8079(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$20,I,F;D	F,F;C(G)(F),H;AI$1,H;k	a0
C	I,l0+8(FP)
C	K,l1+12(FP)
A	F,64a;A	I,G;A	K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn8050(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;A	64a,F;C(G)(F),H
C	l0+8(FP),I
C	l1+12(FP),K
a0:A	·_consts+648(SB),F;C(G)(F),F;Af$2,H,H;J	H<<1,H,H;J	F,H,F;J$4,F,F;J$20,K,H;D	H,H;D	F,F;J$8,K,L;D	L,L;C(G)(H),P;C(G)(F),T;C(G)(L),Y;AG$2,Y,a1;R	P,T;AB	ab;J$16,K,W;D	W,W;C(G)(W),W;J	T<<4,W,W;J$8,W,W;Q	av;a1:R	P,T;AB	ab;J$16,K,W;D	W,W;C(G)(W),W;J	T<<5,W,W;J$8,W,W;Q	a4;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:J$32,W,W;a4:D	W,d;X(G)(d),d;N	d,a5;J$1,T,T;R	T,P;k	a3;Q	ab;a5:R	P,T;AB	ab;V$1,P,W;AG$2,Y,a6;R	W,T;u	aa;J$16,K,Y;D	Y,Y;C(G)(Y),Y;J	T<<4,Y,Y;J$24,Y,Y;J$1,T,T;Q	as;a6:R	W,T;u	aa;J$16,K,Y;D	Y,Y;C(G)(Y),Y;J	T<<5,Y,Y;J$40,Y,Y;J$1,T,T;Q	a8;a7:J$32,Y,Y;a8:D	Y,W;X(G)(W),W;N	W,a9;J$1,T,T;R	T,P;k	a7;Q	aa;a9:A	T,P;aa:C	P,(G)(F);ab:J$24,I,P;D	P,P;C(G)(P),P;AG$25,P,ac;A	I,P;Q	aq;ac:A	I,T;ad:AK$24,P,ag;J$8,I,P;D	P,P;X(G)(P),P;R$8,P;u	ag;C(G)(H),I;C(G)(F),F;C(G)(L),H;AK$2,H,ae;R	I,F;AB	ak;J$16,K,L;D	L,L;C(G)(L),L;J	F<<5,L,L;J$8,L,L;Q	ao;ae:R	I,F;AB	af;J$16,K,L;D	L,L;C(G)(L),L;J	F<<4,L,L;J$8,L,L;Q	aj;af:A$3,E;Q	ah;ag:A	T,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn8051(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a2
C E,r0+16(FP)
Z(c)
ah:R$3,E;AU	EQ,E
C E,r0+16(FP)
Z(c)
ai:J$16,L,L;aj:D	L,P;X(G)(P),P;N	P,ak;J$1,F,F;R	F,I;k	ai;A$3,E;Q	ah;ak:R	I,F;A$3,I;A$2,L;w	HS,I,L,I;AG$2,H,al;A	I,E;Q	ah;al:AY	am;A	I,E;Q	ah;am:J$16,K,I;D	I,I;C(G)(I),I;J	F<<5,I,I;J$24,I,I;D	I,I;C(G)(I),I;R$0,I;A$1,I;w	NE,I,L,E;Q	ah;an:J$32,L,L;ao:D	L,P;X(G)(P),P;N	P,ak;J$1,F,F;R	F,I;k	an;A$3,E;Q	ah;ap:A	Y,I;aq:D	I,T;C(G)(T),T;V$56,T,Y;V$32,T,T;D	T,T;C(G)(T),T;AK$25,T,ap;A	Y,I;A	T,W;A	P,T;A	W,P;Q	ad;ar:J$16,Y,Y;as:D	Y,W;X(G)(W),W;N	W,at;J$1,T,T;R	T,P;k	ar;Q	aa;at:A	T,P;Q	aa;au:J$16,W,W;av:D	W,d;X(G)(d),d;N	d,a5;J$1,T,T;R	T,P;k	au;Q	ab

TEXT ·Fn8226(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),Y;C	80(E),W;C	W,96a;V$16,W,F;C	F,80(E);J$28,I,d;D	d,d;C(Y)(d),d;N	d,a4;J$16,I,d;D	d,d;C(Y)(d),d;V$8,d,j;D	j,j;C(Y)(j),I;N	I,a0;V$24,d,I;D	I,I;C(Y)(I),I;J$8,I,I;D	I,I;C(Y)(I),I;Q	a3;a0:
C	K,l1+12(FP)
C	F,100a;J$16,d,W;D	W,W;C(Y)(W),G;A	d,K;A	f,H;A	f,L;A	f,P;A	f,T;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),E
C	40(E),Y;N	Y,a6;A	32(E),G;C	96a,F;V$8,F,H;D	H,H;X(G)(H),H;N	H,a1
C	l1+12(FP),K
A	F,W;A	f,I;A	G,Y;Q	a3;a1:R$4,H;k	a2;C	100a,I;D	I,K;A(G)(K),K;A	K,112a;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),Y;A	K,E
C	l1+12(FP),K
C	96a,W;A	112a,I;Q	a3;a2:C	100a,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;A	E,104a;A	G,E;C	100a,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;N	G,a6;A	32(K),Y;A	K,E
C	l1+12(FP),K
C	96a,W;A	104a,I;a3:J$8,K,K;D	K,K;s$0,I;A$3,I;A$2,G;w	EQ,I,G,I;C	I,(Y)(K);Q	a5;a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a6;A	I,E;C	96a,W;a5:C	W,80(E)
Z(c)
a6:
Z(c)

TEXT ·Fn8228(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,68a;V$16,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;D	G,L;V$8,H,H;C	H,(F)(L);A$8805266,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a3;AI$1,E;k	a0;C	68a,L;Q	a5;a0:A	32(F),H;C	68a,L;V$8,L,P;D	P,P
C	l0+8(FP),T
J$16,T,T;D	T,T;C(H)(T),T;V$12,T,T;D	T,T;A(H)(P),P;C(H)(T),Y;AG$2,Y,a1;r$2,P,W;r$2,Y,d;s	W,d;k	a2;a1:r$4,Y,E;r$3,P,I;AC	E,I,E;C	E,(H)(T)
C	l1+12(FP),I
J$8,I,K;D	K,K;A$4,G;C	G,(H)(K);D	I,I;D	E,E;A	E,(H)(I);Q	a5;a2:A	·_consts+656(SB),L;C(H)(L),I;A	F,E;A$8751030,K;A	f,G;A E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;U	H,a4;a3:
Z(c)
a4:C	68a,L;a5:C	L,80(F)
Z(c)

TEXT ·Fn8294(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;J$28,I,H;D	H,H;C(F)(H),H;R$1,H;k	a4;J$16,I,H;D	H,H;C(F)(H),H;V$16,H,H;D	H,H;C(F)(H),H;J$20,H,L;D	L,L;C(F)(L),L;AG$0,L,a0;A$9477748,I;Q	a3;a0:AK$1,L,a2
C	K,l1+12(FP)
J$57,I,L;D	L,L;X(F)(L),L;J$48,I,P;U	L,a1;D	P,L;C(F)(L),L;D	L,L;C(F)(L),T;J$1,T,T;C	T,(F)(L);a1:J$16,I,G;A	H,I;A	P,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn8295(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	32(F),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$3,K;C	K,(E)(I)
Z(c)
a2:A$9478948,I;a3:A	·_consts+656(SB),H;C(F)(H),F;A	I,K;A	f,G;A	F,I;A E,8a;S(I,K),16a;A G,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a5
Z(c)
a4:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$1,I;A	f,K;A	f,G;A	f,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;U	L,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn8310(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),W;C	80(E),d;V$16,d,L;C	L,80(E);A	·_consts+192(SB),j;C(W)(j),j;U	j,a0;A	f,I;Q	a8;a0:
A	E,m+0(FP)
C	d,120a;U	G,a1;D	G,j;C(W)(j),j;V$8,j,G;D	G,l;C(W)(l),l;N	l,a2;a1:A E,8a;S(I,K),16a;O ·gcasmFwdFn13685(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;C	120a,d;A	E,I;A	G,E;Q	a8;a2:C	L,124a;J$16,j,d;D	d,d;C(W)(d),W;A$8914091,F;A$7,H;A$2,P;A	I,T;A	K,Y;A	j,I;A	W,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),W;N	W,a6;A	32(E),G;A	·_consts+192(SB),F;C(G)(F),F;U	F,a3;C	120a,d;A	f,I;Q	a8;a3:C	120a,F;V$8,F,H;D	H,H;X(G)(H),H;R$4,H;k	a4;C	124a,I;D	I,K;A(G)(K),K;Q	a5;a4:C	124a,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;C	124a,I;A	E,K;A	G,E;a5:A	K,128a;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;U	G,a7;a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	128a,I;s$0,I;AF	GT,I;AF	LT,G;V	G,I,I;A	K,E;C	120a,d;a8:C	d,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn8313(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),W;C	80(E),d;V$16,d,L;C	L,80(E);A	·_consts+192(SB),j;C(W)(j),j;U	j,a0;A	f,I;Q	a8;a0:
A	E,m+0(FP)
C	d,120a;U	G,a1;D	G,j;C(W)(j),j;V$8,j,G;D	G,l;C(W)(l),l;N	l,a2;a1:A	I,G;A	K,I;A	G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13685(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;C	120a,d;A	E,I;A	G,E;Q	a8;a2:C	L,124a;J$16,j,d;D	d,d;C(W)(d),W;A$8914091,F;A$7,H;A$2,P;A	I,T;A	K,Y;A	j,I;A	W,K;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),W;N	W,a6;A	32(E),G;A	·_consts+192(SB),F;C(G)(F),F;U	F,a3;C	120a,d;A	f,I;Q	a8;a3:C	120a,F;V$8,F,H;D	H,H;X(G)(H),H;R$4,H;k	a4;C	124a,I;D	I,K;A(G)(K),K;Q	a5;a4:C	124a,I;A	f,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;C	124a,I;A	E,K;A	G,E;a5:A	K,128a;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;U	G,a7;a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	128a,I;s$0,I;AF	GT,I;AF	LT,G;V	G,I,I;A	K,E;C	120a,d;a8:C	d,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn8347(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),W;C	80(E),d;C	d,128a;V$16,d,d;C	d,132a;C	d,80(E);J$284,K,d;D	d,d;C(W)(d),W;A$8640295,F;A$11,H;A	I,L;A	f,P;A	f,T;A	f,Y;A	G,I;A	W,G;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),W;N	W,a3;A	32(E),H;A	·_consts+192(SB),L;C(H)(L),L;N	L,a2
C	l0+8(FP),L
J$8,L,P;D	P,P;X(H)(P),P;R$8,P;k	a5;D	L,P;C(H)(P),P;J$16,P,P;D	P,P;C(H)(P),P;A	·_consts+672(SB),T;C(H)(T),T;R	P,T;u	a1;J$16,T,Y;D	Y,Y;X(H)(Y),Y;AG$0,Y,a6;J$312,P,Y;D	Y,Y;C(H)(Y),Y;U	Y,a0;J$328,P,P;D	P,P;C(H)(P),P;V$1,Y,Y;Q	a9;a0:A	f,Y;Q	a7;a1:A	f,I;Q	a4;a2:A$-1,I;Q	a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:C	128a,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)
a5:
C	l1+12(FP),L
J$4,L,L;D	L,L;C(H)(L),L;C	132a,F;D	F,P;C	L,(H)(P);A	·_consts+664(SB),L;C(H)(L),I;A	f,K;A$8952412,G;A E,8a;C I,16a;A K,24a;S(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),E
C	40(E),H;N	H,a3
C	l0+8(FP),I
A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;N	G,a3;A	K,E;A$-1,I;Q	a4;a6:J$8,P,P;D	P,P;C(H)(P),P;R	T,P;AF	EQ,Y;u	a7;N	P,a6;a7:U	Y,a5;A	f,I;Q	a4;a8:J$4,P,P;V$1,Y,Y;a9:D	P,W;C(H)(W),W;R	T,W;AF	EQ,W;u	aa;N	Y,a8;A	W,Y;Q	a7;aa:A	W,Y;Q	a7

TEXT ·Fn8388(SB),$160-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),W;C	80(E),d;C	d,128a;V$32,d,L;C	L,80(E);J$28,I,j;D	j,j;C(W)(j),j;N	j,a1;J$16,I,j;D	j,j;C(W)(j),l;V$56,l,t;D	t,t;C(W)(t),t;AI$1,t;k	a0;A	f,I;A$9057933,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A	F,E;C	128a,F;Q	a2;a0:
C	K,l1+12(FP)
C	L,140a;A	j,144a;C	l,136a;V$128,l,d;D	d,d;C(W)(d),I;V$112,l,d;D	d,d;C(W)(d),K;A	f,G;A$8761118,F;A$11,H;A	f,P;A	f,T;A	f,Y;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;S(P,T),40a;C Y,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),W;N	W,a3;A	32(E),G;C	128a,F;V$24,F,H;D	H,H;X(G)(H),G;U	G,a2;V$16,F,K;C	K,132a;C	136a,G;V$48,G,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn11609(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),L;A	144a,P;C(L)(P),P;J$16,P,P;D	P,P;C(L)(P),K
C	l1+12(FP),I
A$2,G;C	140a,F;A	f,H;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11548(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a3;C	140a,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;C	132a,I;A E,8a;C I,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;N	G,a3;A	K,E;C	128a,F;Q	a2;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a3;A	I,E;C	128a,F;a2:C	F,80(E)
Z(c)
a3:
Z(c)

TEXT ·Fn8457(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),H;V	H,F,H;R$65536,H;AQ	a0;O Hp4(SB);Q	ag;a0:
A	E,m+0(FP)
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	32(E),H;V$32,F,F;C	F,80(E);D	I,F;A	F,96a;C(H)(F),F;C	F,68a;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13579(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a4;N	E,a5;A	32(F),H;C	68a,L;V$112,L,P;D	P,P;C(H)(P),P;U	P,a3
C	l1+12(FP),K
J$8,K,T;D	T,T;A(H)(T),Y;CBNZ	Y,a1;C	P,64a;A	T,88a;A	F,E;A	K,I;A E,8a;C I,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),H;A	88a,K;A(H)(K),Y
C	l1+12(FP),K
A	E,F;C	68a,L;C	64a,P;a1:J$64,P,T;D	T,T;C(H)(T),T;J$60,P,P;D	P,P;C(H)(P),P;AC	Y,P,P;J	P<<2,T,P;D	P,P;C(H)(P),P;AI$1,P;u	a2;J	T,P,P;J$24,P,W;D	W,W;C(H)(W),W;R	W,K;u	ab;C	T,72a;A	Y,80a;Q	ac;a2:A	f,E;Q	a6;a3:A	f,E;Q	a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:C	80(F),I;J$32,I,I;C	I,80(F)
C E,r0+24(FP)
Z(c)
a6:V$128,L,L;N	E,a8;D	L,L;C(H)(L),L;J$20,L,P;D	P,P;C(H)(P),P;J$60,P,P;D	P,P;C(H)(P),P;N	P,a7;A	f,E;Q	a5;a7:A	96a,T;C	L,(H)(T);q	56(F),(H,L);s	L,P;AB	aa;J	P<<4,H,H;q(H),(E,y);A	Ty5(SB),I;s	I,E;k	a9;A(y),H;A	F,E
C	l0+8(FP),I
C	l2+16(FP),G
O(H)
A	m+0(FP),F
C	40(F),H;N	H,a4;Q	a5;a8:D	E,I;D	L,K;C(H)(K),K;C(H)(I),E;A	96a,I;C	K,(H)(I);Q	a5;a9:A	Ty1(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	P,E;Q	a6;ac:J$16,P,d;D	d,d;A(H)(d),d;s	d,Y;k	ad;U	W,ad;J$16,W,d;D	d,d;C(H)(d),G;J$16,K,d;D	d,d;C(H)(d),d;R	G,d;k	ad;C	P,76a;J$20,W,I;J$20,K,K;A	F,E;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),H;U	E,af
C	l1+12(FP),K
C	68a,L;C	76a,P;C	72a,T;A	80a,Y;ad:J$12,P,P;D	P,P;C(H)(P),P;AI$1,P;u	ae;J	T,P,P;J$24,P,W;D	W,W;C(H)(W),W;R	W,K;k	ac;Q	ab;ae:A	f,E;Q	a6;af:
C	l1+12(FP),K
C	68a,L;C	76a,P;Q	ab;ag:Q	ag

TEXT ·Fn8894(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),I
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AQ	a0;O Hp4(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);J$8,I,G;D	G,G;A	G,64a;C(F)(G),H;D	H,L;C(F)(L),I;U	I,a2;J$4,I,P;D	P,P;C(F)(P),F;q	56(E),(P,T);s	T,F;AB	a9;J	F<<4,P,F;q(F),(F,y);A	Ty7(SB),P;s	P,F;k	a8;C	H,52a;A	L,56a;A(y),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K;C	52a,G;J$4,G,F;D	F,F;X(K)(F),F;A	56a,H;C(K)(H),I;R$1,F;k	a1;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F;A	64a,G;C	52a,H;Q	a2;a1:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;A	64a,G;C	52a,H;a2:J$8,H,K;D	K,K;C(F)(K),I;U	I,a4;J$4,H,K;D	K,K;X(F)(K),K;R$1,K;k	a3;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F;A	64a,G;Q	a4;a3:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;A	64a,G;a4:C(F)(G),I;J$4,I,K;D	K,K;X(F)(K),K;R$1,K;k	a5;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
Q	a7;a5:A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;U	G,a7;a6:
Z(c)
a7:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a8:A	F,E;A	P,I;A	Ty1(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn9027(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),I
A	32(E),G;J$164,I,F;D	F,F;C(G)(F),H;C	H,52a;C	f,(G)(F);J$20,H,F;D	F,F;C(G)(F),F;U	F,a0;J$8,H,L;D	L,L;J$16,H,P;D	P,P;C(G)(L),L;C	L,40a;C(G)(P),P;Q	a4;a0:A	H,I;A E,8a;C I,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
J$80,G,G;D	G,G;X(K)(G),K;AK$0,K,a1;C	52a,I;A E,8a;C I,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;N	K,a2
Z(c)
a1:C	52a,I;A E,8a;C I,16a;O ·gcasmFwdFn38023(SB)
Z(c)
a2:
Z(c)
a3:Af$2,L,T;r$16,T,T;V	T,P,T;J$32,T,P;V$1,F,F;a4:J$8,P,T;D	T,T;X(G)(T),T;N	T,a5;A$1,Y;Q	a6;a5:D	P,T;C(G)(T),K;J$33,K,T;D	T,T;A$1,Y;n	Y,(G)(T);J$48,K,T;D	T,T;C	f,(G)(T);J$40,K,T;D	T,T;C(G)(T),T;U	T,a6;C	P,48a;C	F,44a;A	T,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn9028(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G
C	l0+8(FP),I
C	44a,F;C	52a,H;C	40a,L;C	48a,P;A$1,Y;a6:R$1,F;k	a3;Q	a0

TEXT ·Fn903(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),I;C	80(E),G;C	G,80a;V$16,G,F;C	F,84a;C	F,80(E);A	·_consts+88(SB),F;C(I)(F),H;J$1,H,H;C	H,(I)(F);V$4,G,G;D	G,G;A	G,96a;C	K,(I)(G);A E,8a;O ·gcasmFwdFn9432(SB);C 16a,E
A	m+0(FP),I
C	40(I),K;N	K,a1;A	32(I),H;C	80a,L;V$8,L,P;D	P,P;A	P,88a;C	E,(H)(P);V$4,L,K
C	l2+16(FP),H
C	l1+12(FP),P
J	P,H,G;V$8,L,F;A	I,E
C	l0+8(FP),I
A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn9440(SB);C 32a,E
A	m+0(FP),H
C	40(H),L;N	L,a1;C	E,76a;A	32(H),K;A	88a,G;C(K)(G),I;A	H,E;A E,8a;C I,16a;O ·gcasmFwdFn9433(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),H;A	·_consts+88(SB),L;C(H)(L),P;V$1,P,P;C	P,(H)(L);C	76a,I;U	I,a0;A$1,I;Q	a3;a0:C	80a,L;V$12,L,L;D	L,L
C	l2+16(FP),P
C	P,(H)(L);A	96a,L;C(H)(L),L;C	84a,F;D	F,P
C	l1+12(FP),T
V	T,L,L;C	L,(H)(P);A	f,I;A$8,K;A$8581494,G;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;U	L,a2;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	32(H),I
C	l0+8(FP),K
J$8,K,K;D	K,K;A$1,G;C	G,(I)(K);A	H,E;A	f,I;a3:C	80a,K;C	K,80(E);A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn9229(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),L;J$28,I,P;D	P,P;C(L)(P),P;R$1,P;k	a3;J$56,I,P;D	P,P;X(L)(P),P;J$48,I,T;R$9,P;u	a0;A$9,I;A$1,K;A$14,G;Q	a4;a0:
C	K,l1+12(FP)
D	T,F;A	F,80a;C(L)(F),I;A	·_consts+680(SB),F;C(L)(F),G;A$8658096,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a5;U	E,a2;C	E,76a;A	E,I;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn11133(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a5;AI$1,E;k	a1;A	K,E;A	f,I;A$2,K;A$8842732,G;A	f,F;A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),H
C	40(H),L;N	L,a5;A	32(H),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,K;C	K,(E)(I)
Z(c)
a1:A	32(K),G;A	80a,F;C(G)(F),I;A	K,E;A E,8a;C I,16a;O ·gcasmFwdFn13501(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;C	76a,I;A E,8a;C I,16a;O ·gcasmFwdFn11134(SB)
A	m+0(FP),K
C	40(K),G;N	G,a5;A	32(K),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$3,K;C	K,(E)(I);a2:
Z(c)
a3:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$1,I;A	f,K;A	f,G;A	f,T;a4:A	G,F;A	T,H;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a5
Z(c)
a5:
Z(c)

TEXT ·Fn9439(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),I
n(E),AR;N	I,a0;A	f,I;Q	a6;a0:A	32(E),K;D	I,G;C(K)(G),F;N	F,a1;A	f,I;Q	a6;a1:A	G,64a;J$8,F,F;D	F,F;C(K)(F),F;U	F,a2;D	F,H;A(K)(H),H;s$255,H;Al	a5;a2:
A	E,m+0(FP)
A$4096,I;A E,8a;C I,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a7;A	32(K),I;J$8,E,K;D	K,K;C	f,(I)(K);D	E,K;A	f,(I)(K);A	64a,K;C(I)(K),K;J$4,K,G;D	G,G;C(I)(G),F;N	F,a3;C	E,(I)(G);Q	a4;a3:J$8,K,G;D	G,G;C(I)(G),G;J$8,G,G;D	G,G;C	E,(I)(G);a4:J$8,K,K;D	K,K;C	E,(I)(K);A	E,F;A	f,H;A	I,K;a5:D	F,I;J$1,H,G;A	G,(K)(I);J	H<<4,F,I;J$24,I,G;D	G,G;A	f,(K)(G);J$16,I,I;a6:A	I,E
C E,r0+16(FP)
Z(c)
a7:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn9463(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$28,I,F;D	F,F;C(G)(F),F;R$2,F;AB	a7;N	F,a0;A	f,E;Q	a3;a0:J$56,I,F;D	F,F;X(G)(F),F;R$3,F;k	a1;A$1,E;Q	a3;a1:R$2,F;k	a2;A	f,E;Q	a3;a2:
C	K,l1+12(FP)
J$48,I,I;C	I,84a;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11523(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;R$2,E;u	a6;A	32(G),G;R$0,E;AF	NE,E
C	l1+12(FP),K
a3:A	·_consts+688(SB),I;C(G)(I),I;U	E,a4;A$140,E;Q	a5;a4:A$8,E;a5:J	I,E,E;D	E,E;C(G)(E),E;J$8,K,I;D	I,I;A$4,F;C	F,(G)(I);D	K,I;D	E,E;A	E,(G)(I)
Z(c)
a6:A	G,E;A$9,I;A$1,K;A$2,G;C	84a,F;Q	a8;a7:A	f,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a9;A$1,I;A	f,K;A	f,G;A	f,F;a8:A	F,H;A	G,F;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9
Z(c)
a9:
Z(c)

TEXT ·Fn9464(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$28,I,F;D	F,F;C(G)(F),F;R$2,F;AB	a7;N	F,a0;A	f,E;Q	a3;a0:J$56,I,F;D	F,F;X(G)(F),F;R$3,F;k	a1;A$1,E;Q	a3;a1:R$2,F;k	a2;A	f,E;Q	a3;a2:
C	K,l1+12(FP)
J$48,I,I;C	I,84a;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11523(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;R$2,E;u	a6;A	32(G),G;R$0,E;AF	NE,E
C	l1+12(FP),K
a3:A	·_consts+688(SB),I;C(G)(I),I;U	E,a4;A$144,E;Q	a5;a4:A$12,E;a5:J	I,E,E;D	E,E;C(G)(E),E;J$8,K,I;D	I,I;A$4,F;C	F,(G)(I);D	K,I;D	E,E;A	E,(G)(I)
Z(c)
a6:A	G,E;A$9,I;A$1,K;A$2,G;C	84a,F;Q	a8;a7:A	f,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a9;A$1,I;A	f,K;A	f,G;A	f,F;a8:A	F,H;A	G,F;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9
Z(c)
a9:
Z(c)

TEXT ·Fn9510(SB),$144-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),F;C	80(E),H;C	H,72a;V$32,H,G;C	G,80(E);J$28,I,L;D	L,L;C(F)(L),I;A	·_consts+696(SB),L;C(F)(L),L;V$28,H,P;D	P,P;C	L,(F)(P);D	G,L;V$4,H,P;C	P,(F)(L);V$24,H,L;D	L,L;V$16,H,H;C	H,(F)(L);A$8805101,K;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),H;N	H,a0;N	E,ad;A	32(F),H;C	72a,L;V$4,L,P;D	P,P;C(H)(P),P;D	P,P;C(H)(P),P;V$8,P,P;D	P,P;C(H)(P),I;N	I,a1;A	F,E;A	f,I;A$9023170,K;A	f,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),H;U	H,ad;a0:
Z(c)
a1:A	P,128a;A	F,E;A E,8a;C I,16a;O ·gcasmFwdFn14141(SB)
A	m+0(FP),E
A	32(E),K;A	128a,G;C(K)(G),I;C	I,76a;C	72a,G;V$16,G,G;D	G,G;J$8,I,F;D	F,F;A	F,120a;A(K)(G),K;A	K,104a;A	f,K;A$40,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14139(SB)
A	m+0(FP),E
A	32(E),K;A	120a,G;A(K)(G),F;s$40,F;AB	a2;A$-1,H;Q	ac;a2:C	76a,I;J$16,I,G;D	G,G;A	G,112a;A(K)(G),K;A	K,96a;A E,8a;C I,16a;O ·gcasmFwdFn14138(SB);A 24a,E
A	m+0(FP),K
A	32(K),G;A	96a,F;s	F,E;AB	a3;A	K,E;A	G,K;A$-1,H;Q	ac;a3:A	112a,F;A(G)(F),H;A	120a,L;A(G)(L),L;s	H,L;AY	a4;A	K,E;A	G,K;A$-1,H;Q	ac;a4:V	L,H,H;s$32,H;AB	a6;A	K,E;A	G,K;A$-1,H;Q	ac;a5:A	E,K;A	H,L;a6:A	L,80a;A	K,E;C	76a,I;A	L,K;A$24,G;A E,8a;S(I,K),16a;C G,24a;O ·gcasmFwdFn14139(SB)
A	m+0(FP),E
A	32(E),F;A	80a,H;C	76a,I;J	I,H,L;J$16,L,P;D	P,P;A(F)(P),P;s$32,P;AY	ab;A	112a,T;A(F)(T),Y;V	H,Y,W;s	W,P;AL	aa;J$8,L,W;D	W,W;A(F)(W),W;V$24,P,d;s	d,W;AL	a9;D	L,L;A(F)(L),L;A	104a,W;s	W,L;u	a8;J	P,H,H;s	H,Y;AZ	a7;V	H,Y,L;s$32,L;AB	a5;A	F,K;A$-1,H;Q	ac;a7:A	F,K;A$-1,H;Q	ac;a8:A	F,K;Q	ac;a9:A	F,K;A$-1,H;Q	ac;aa:A	F,K;A$-1,H;Q	ac;ab:A	F,K;A$-1,H;ac:A	H,88a;A	128a,G;C(K)(G),I;A E,8a;C I,16a;O ·gcasmFwdFn14142(SB)
A	m+0(FP),K
A	32(K),G
C	l1+12(FP),F
J$8,F,F;D	F,F;A	88a,H;s$0,H;A$3,H;A$2,L;w	GE,H,L,H;C	H,(G)(F);A	K,F;ad:C	72a,E;C	E,80(F)
Z(c)

TEXT ·Fn9600(SB),$64-16
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),G;J$28,I,F;D	F,F;C(G)(F),F;N	F,a6
C	K,l1+12(FP)
J$16,I,F;D	F,F;C(G)(F),F;V$4,F,F;D	F,F;C(G)(F),F;D	F,H;C(G)(H),H;U	H,a0;J$4,F,H;D	H,H;C(G)(H),H;N	H,a4;a0:J$16,F,H;D	H,H;C(G)(H),H;U	H,a1;J$20,F,H;D	H,H;C(G)(H),H;N	H,a3;a1:A	·_consts+704(SB),H;J$72,F,F;D	F,F;C(G)(H),I;C(G)(F),G;U	G,a2;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11960(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),I;Q	a5;a2:A$2,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11960(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),I;Q	a5;a3:A	·_consts+704(SB),F;C(G)(F),I;A$3,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11960(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),I;Q	a5;a4:A	·_consts+704(SB),F;C(G)(F),I;A$4,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11960(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),I;a5:D	E,K;C(I)(K),G;J$1,G,G;C	G,(I)(K)
C	l1+12(FP),K
J$8,K,G;D	G,G;A$776,F;C	F,(I)(G);D	K,K;C	E,(I)(K)
Z(c)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),I;U	I,a8;a7:
Z(c)
a8:
Z(c)

TEXT ·Fn9673(SB),$112-24
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),H;C	96(E),L;V	L,H,L;R$65536,L;AQ	a0;O Hp4(SB);Q	a7;a0:
A	E,m+0(FP)
C	H,96a;A	32(E),L;V$16,H,P;C	P,80(E);J$28,I,T;D	T,T;C(L)(T),T;N	T,a2;J$16,I,T;D	T,T;C(L)(T),T;V$4,T,Y;D	Y,Y;V$8,T,T;D	T,T;C(L)(T),T;J	G<<3,T,T;J$20,T,T;D	T,T;C(L)(T),T;q	56(E),(W,d);C(L)(Y),I;s	d,T;AB	a6;J	T<<4,W,L;q(L),(L,y);A	Ty5(SB),T;s	T,L;k	a5
C	G,l2+16(FP)
C	P,100a;A(y),H;A	K,G;A	F,K;O(H)
A	m+0(FP),F
C	40(F),H;N	H,a4;AI$1,E;k	a3;A	32(F),H;A	·_consts+712(SB),L;C(H)(L),L;U	L,a1;A	F,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),I
C	40(I),K;N	K,a4;A	I,F;Q	a3;a1:q	·_consts+720(SB),(L,P);C(H)(L),L
C	l2+16(FP),T
J	T,P,P;D	P,P;X(H)(P),P;J	L,P,L;D	L,L;C(H)(L),L;C	100a,P;D	P,T;C	L,(H)(T);A	·_consts+736(SB),L;C(H)(L),I;A	F,E;A	f,K;A$9027084,G;A	P,F;A E,8a;C I,16a;A K,24a;S(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),H
C	40(H),L;N	L,a4;A	H,F;Q	a3;a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),I
C	40(I),K;N	K,a4;A	I,F;a3:C	96a,E;C	E,80(F)
Z(c)
a4:
Z(c)
a5:A	L,E;A	T,I;A	Ty1(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn9674(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;C	80(E),L;C	L,76a;V$16,L,F;C	F,80(E);J$28,I,P;D	P,P;C(H)(P),P;R$1,P;k	a3;J$56,I,P;D	P,P;X(H)(P),P;J$48,I,T;R$6,P;k	a0;D	T,P;C(H)(P),P;Q	a1;a0:
C	I,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,84a;C	T,80a;A	T,I;A$1,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;U	E,a2;A	32(G),H
C	l0+8(FP),I
C	l1+12(FP),K
C	l2+16(FP),G
C	84a,F;C	76a,L;A	E,P
A	m+0(FP),E
a1:D	F,T;C	P,(H)(T);J$4,P,P;D	P,P;C(H)(P),P;r$64,P,P;V$8,L,L;D	L,L;R$0,P;A$6,P;A$262,T;w	NE,P,T,P;C	P,(H)(L);A E,8a;S(I,K),16a;S(G,F),24a;O ·gcasmFwdFn9675(SB)
A	m+0(FP),H
C	40(H),L;N	L,a6;Q	a5;a2:A	G,E;A$9,I;A$1,K;A$4,G;C	80a,F;Q	a4;a3:A$1,I;A	I,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A$1,I;A	f,K;A	f,G;A	f,F;a4:A	F,H;A	G,F;A	f,G;A E,8a;S(I,K),16a;S(G,F),24a;C H,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,H;a5:C	76a,E;C	E,80(H)
Z(c)
a6:
Z(c)

TEXT ·Fn9702(SB),$144-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
A	32(E),P;C	80(E),T;C	T,100a;V$16,T,Y;C	Y,80(E);V$8,T,Y;D	Y,Y;A	Y,120a;A	f,(P)(Y);A	·_consts+744(SB),Y;C(P)(Y),F;V$8,T,G;C	G,116a;A$1,H;A	f,L;A E,8a;S(I,K),16a;S(G,F),24a;S(H,L),32a;O ·gcasmFwdFn4369(SB);C 40a,E
A	m+0(FP),P
C	40(P),T;N	T,a3;A	32(P),G;U	E,a0;A	f,E;Q	a2;a0:C	100a,K;V$4,K,K;D	K,K;C(G)(K),K;C	K,112a;J$28,K,K;r$-8,K,I;A	120a,K;C(G)(K),K;C	K,96a;A	P,E;A E,8a;C I,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;N	G,a3;A	32(K),F;J$16,E,H;D	H,H;C	112a,G;C	G,(F)(H);J$8,E,H;D	H,H;A	f,(F)(H);D	E,H;A$94489280513,L;A	L,(F)(H);U	G,a1;C	E,108a;A	F,128a;J$20,E,I;A	K,E;C	96a,K;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB);C	108a,E
A	m+0(FP),K
C	112a,G;A	128a,F;a1:J	E,G,H;J$20,H,H;D	H,H;n	f,(F)(H);A	K,P;A	F,G;a2:C	E,104a;A	·_consts+744(SB),F;C(G)(F),K;A	P,E;C	116a,I;A E,8a;S(I,K),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),G
C	40(G),F;U	F,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:C	100a,I;C	I,80(G);C	104a,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn9877(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
n(E),AR;U	K,a1;A	32(E),G;R$1,K;u	a0;r$-2,K,F;A$-1,E;Q	a5;a0:A$-1,E;Q	a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:D	I,I;X(G)(I),I;AJ	E,I,I;r$255,I,I;A	·_consts+752(SB),K;J	I<<2,K,I;D	I,I;C(G)(I),I;D	E,K;AJ	K>>8,I,I;a3:Ah	I,E
C E,r0+16(FP)
Z(c)
a4:V$2,F,F;A	H,E;a5:D	I,H;X(G)(H),H;AJ	E,H,H;r$255,H,H;A	·_consts+752(SB),L;J	H<<2,L,H;D	H,H;C(G)(H),H;D	E,P;AJ	P>>8,H,H;J$1,I,P;D	P,P;X(G)(P),P;AJ	P,H,P;r$255,P,P;J	P<<2,L,L;D	L,L;C(G)(L),L;D	H,H;AJ	H>>8,L,H;J$2,I,I;R$2,F;k	a4;AK$0,K,a6;A	H,I;Q	a3;a6:A	H,E;Q	a2

TEXT ·Fn9942(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),I
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;J$4,I,H;D	H,H;A	H,72a;C(F)(H),L;U	L,a0;D	I,P;C(F)(P),P;U	P,a0;V$1,L,T;J	G,P,Y;R	Y,T;AB	a2;a0:
A	E,m+0(FP)
J$8,I,H;D	H,H;A	H,64a;C(F)(H),I;J	G,L,G;J$1024,G,K;A E,8a;S(I,K),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	64a,H;C	E,(F)(H);A	72a,H;C(F)(H),L
C	l2+16(FP),P
J	P,L,L;J$1024,L,L;C	L,(F)(H)
C	l0+8(FP),H
D	H,L;C(F)(L),L;U	L,a1;A	H,I
C	l1+12(FP),K
A	L,P;A	E,H;A	G,E
C	l2+16(FP),G
Q	a3;a1:D	E,L;n	f,(F)(L);A	H,I
C	l1+12(FP),K
A	f,P;A	E,H;A	G,E
C	l2+16(FP),G
Q	a3;a2:J$8,I,H;D	H,H;C(F)(H),H;a3:U	G,a4;A	F,80a;J	P,H,I;A E,8a;S(I,K),16a;C G,24a;O Hp9(SB)
C	l0+8(FP),I
C	l2+16(FP),G
A	80a,F;a4:J$8,I,E;D	E,E;C(F)(E),E;D	I,I;C(F)(I),K;J	K,E,E;J	E,G,E;D	E,E;n	f,(F)(E);C(F)(I),E;J	G,E,E;C	E,(F)(I)
Z(c)

DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c02dffffde7210bf+0(SB)/8,$0xc02dffffde7210bf
GLOBL ·gcf64_c02dffffde7210bf(SB),RODATA|NOPTR,$8
DATA ·gcf64_402fffffde7210bf+0(SB)/8,$0x402fffffde7210bf
GLOBL ·gcf64_402fffffde7210bf(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_8000000000000000+0(SB)/8,$0x8000000000000000
GLOBL ·gcf64_8000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3de5d93a5acfd57c+0(SB)/8,$0x3de5d93a5acfd57c
GLOBL ·gcf64_3de5d93a5acfd57c(SB),RODATA|NOPTR,$8
DATA ·gcf64_be5ae5e68a2b9ceb+0(SB)/8,$0xbe5ae5e68a2b9ceb
GLOBL ·gcf64_be5ae5e68a2b9ceb(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ec71de357b1fe7d+0(SB)/8,$0x3ec71de357b1fe7d
GLOBL ·gcf64_3ec71de357b1fe7d(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf2a01a019c161d5+0(SB)/8,$0xbf2a01a019c161d5
GLOBL ·gcf64_bf2a01a019c161d5(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f8111111110f8a6+0(SB)/8,$0x3f8111111110f8a6
GLOBL ·gcf64_3f8111111110f8a6(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfc5555555555549+0(SB)/8,$0xbfc5555555555549
GLOBL ·gcf64_bfc5555555555549(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc5555555555549+0(SB)/8,$0x3fc5555555555549
GLOBL ·gcf64_3fc5555555555549(SB),RODATA|NOPTR,$8
TEXT ·Fn12996_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn12996(SB),E
A E,ret+0(FP)
Z
TEXT ·Fn15278_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15278(SB),E
A E,ret+0(FP)
Z
TEXT ·Fn2778_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn2778(SB),E
A E,ret+0(FP)
Z
