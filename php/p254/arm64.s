//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp111 ·gcasmH111
#define Hp2 ·gcasmH2
#define Hp273 ·gcasmH273
#define Hp294 ·gcasmH294
#define Hp5 ·gcasmH5
#define Hp77 ·gcasmH77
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

#define A MOVD
#define C MOVW
#define a (RSP)
#define D MOVWU
#define E R0
#define F R4
#define G R1
#define H R3
#define I R2
#define J ADD
#define K R5
#define L NO_LOCAL_POINTERS
#define M R6
#define N CBNZW
#define O CALL
#define P R7
#define Q JMP
#define R CMPW
#define S R8
#define T SUB
#define U CBZW
#define V STPW
#define W R10
#define X R9
#define Y MOVBU
#define Z RET
#define c R30
#define d R11
#define f ZR
#define g R12
#define j WORD
#define k BNE
#define l FMOVD
#define n R13
#define q MOVB
#define r AND
#define s BEQ
#define t CMP
#define u LDP
#define v CSEL
#define w R14
#define y R26
#define z BHS
#define AA MOVHU
#define AB CSET
#define AC R15
#define AD CMNW
#define AE UBFX
#define AF MOVH
#define AG TSTW
#define AH TBZ
#define AI BHI
#define AJ TBNZ
#define AK FADDD
#define AL R16
#define AM EOR
#define AN HINT
#define AO FMULD
#define AP BGE
#define AQ BLE
#define AR FCMPD
#define AS LSL
#define AT ORR
#define AU BGT
#define AV R27
#define AW BLO
#define AY R17
#define AZ BLS
#define Aa BLT
#define Ac FMOVS
#define Ad FDIVD
#define Af R20
#define Ag RORW
#define Ah CBNZ
#define Aj SCVTFWD
#define Ak LSR
#define Al SCVTFD
#define Am UBFIZ
#define An CBZ
#define Aq MUL
#define Ar MULW
#define As CMN
#define At MADDW
#define Au R19
#define Av SBFX
#define Aw SDIV
#define Ay FSUBD
#define Az STP
#define BA FCVTZSDW
#define BB CSINC
TEXT ·Fn10081(SB),$160-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;A	·_consts+600(SB),F;C(H)(F),F;U	I,a0;T$1,F,K;R$1,K;AI	a0;A	·_consts+608(SB),K;Y(H)(K),H;AH$0,H,a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A$24,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,104a
A	m+0(FP),I
A	32(I),H;J$4,E,F;D	F,F;A	F,136a;A	f,(H)(F);D	E,F;A	F,128a;A$8783558,K;C	K,(H)(F);J$12,E,F;D	F,F;A	F,120a;A	f,(H)(F);J$20,E,F;D	F,F;A	F,112a;C	f,(H)(F);A	I,E;A$20,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,100a
A	m+0(FP),I
A	32(I),H;J$4,E,F;D	F,F;A$5,K;C	K,(H)(F);D	E,F;A$8565601,K;C	K,(H)(F);A	I,E;A$9413470,G;A$24,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn9952(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	100a,F;J$16,F,K;D	K,K;C	f,(H)(K);J$12,F,K;D	K,K;C	f,(H)(K);J$8,F,K;D	K,K;C	E,(H)(K);C	104a,K;J$8,K,M;A	M,E;Q	a2;a0:R$1,F;CSETM	HI,E
C E,r0+16(FP)
Z(c)
a1:J$12,P,M;a2:D	M,M;C(H)(M),P;N	P,a1;C	E,108a;C	F,(H)(M);A	I,E;A$20,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,96a
A	m+0(FP),I
A	32(I),H;J$4,E,F;D	F,F;A$12,K;C	K,(H)(F);D	E,F;A$8835609,K;C	K,(H)(F);A	I,E;A$8835622,G;A$30,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn9952(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	96a,F;J$16,F,K;D	K,K;C	f,(H)(K);J$12,F,K;D	K,K;C	f,(H)(K);J$8,F,K;D	K,K;C	E,(H)(K);C	108a,K;A	K,E;Q	a4;a3:J$12,M,K;a4:D	K,K;C(H)(K),M;N	M,a3;C	F,(H)(K);A	I,E;A$20,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,92a
A	m+0(FP),I
A	32(I),H;J$4,E,F;D	F,F;A$4,K;C	K,(H)(F);D	E,F;A$8922776,K;C	K,(H)(F);A	I,E;A$8453718,G;A$6,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn9952(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	92a,F;J$16,F,K;D	K,K;C	f,(H)(K);J$12,F,K;D	K,K;C	f,(H)(K);J$8,F,K;D	K,K;C	E,(H)(K);C	108a,K;Q	a6;a5:J$12,M,K;a6:D	K,K;C(H)(K),M;N	M,a5;C	F,(H)(K)
C	l1+12(FP),H
J$1,H,G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,84a;U	E,a7
A	m+0(FP),F
A	32(F),K;A	K,144a;A	E,G
C	l0+8(FP),I
C	l1+12(FP),H
A	F,E;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
C	l1+12(FP),F
C	84a,K;J	K,F,M;D	M,M;A	144a,P;q	f,(P)(M);a7:
A	m+0(FP),E
A$16,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;J$8,E,F;D	F,F;A$1,K;C	K,(H)(F);J$4,E,F;D	F,F;C	K,(H)(F);A	136a,F;C(H)(F),G;U	G,a9;C	E,88a;J$4,G,K;D	K,K;C(H)(K),K;U	K,a8;D	G,K;C(H)(K),H;U	H,a8;C	G,80a;A	I,E;A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	80a,G
A	m+0(FP),I
a8:A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),H;C	88a,E
A	m+0(FP),I
A	136a,F;a9:J$12,E,K;D	K,K
C	l1+12(FP),M
C	M,(H)(K);D	E,K;C	84a,M;C	M,(H)(K);C	E,(H)(F);A	I,E;A$28082012,G;C	104a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn10068(SB)
A	m+0(FP),E
C	40(E),H;N	H,ah;C	80(E),I;C	96(E),H;T	H,I,H;R$65536,H;AP	aa;O Hp5(SB);Q	ai;aa:A	32(E),H;T$32,I,I;C	I,80(E);C	104a,G;J$16,G,I;D	I,I;C(H)(I),I;U	I,ab;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn9997(SB)
A	m+0(FP),E
A	32(E),H;C	104a,G;ab:A	120a,I;C(H)(I),I;U	I,ac;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn9997(SB)
A	m+0(FP),E
A	32(E),H;C	104a,G;ac:J$8,G,I;D	I,I;C(H)(I),I;U	I,ad;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn9998(SB)
A	m+0(FP),E
A	32(E),H;C	104a,G;ad:A	112a,I;C(H)(I),I;U	I,ae;A	128a,I;C(H)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),H;C	104a,G;ae:A	136a,I;C(H)(I),I;U	I,ag;J$4,I,F;D	F,F;C(H)(F),F;U	F,af;D	I,F;C(H)(F),H;U	H,af;C	I,76a;A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	76a,I;af:A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	104a,G;ag:A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),H;C	80(I),F;J$32,F,F;C	F,80(I);A	·_consts+600(SB),I;C(H)(I),F;Q	a0;ah:A	f,E
C E,r0+16(FP)
Z(c)
ai:Q	ai

TEXT ·Fn10229(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$240,G,F;D	F,F;Y(H)(F),F;U	F,a5;J$232,G,F;D	F,F;C(H)(F),K;J$16,K,M;D	M,M;Y(H)(M),P;R$7,P;k	a5
A	E,m+0(FP)
C	G,l0+8(FP)
J$8,K,K;D	K,K;C(H)(K),P;D	P,S;C(H)(S),X;R$2,X;AW	a1
C	I,l1+12(FP)
A	F,96a;A	M,88a;A	K,80a;C	P,68a;A	S,72a;A	P,G;A E,8a;C G,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H;A	88a,F;A$775,K;C	K,(H)(F);A	80a,F;C	E,(H)(F);C	68a,F;J$4,F,F;D	F,F;Y(H)(F),F;AH$6,F,a0;A	I,E
C	l1+12(FP),I
A	96a,F;Q	a1;a0:A	72a,F;C(H)(F),K;T$1,K,K;C	K,(H)(F);A	I,E
C	l1+12(FP),I
A	96a,F;a1:C(H)(F),F;J$8,F,F;D	F,F;C(H)(F),G;A E,8a;V(G,I),16a;O ·gcasmFwdFn13290(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;A	32(H),F;J$8,E,K;D	K,K;Y(F)(K),M;R$1,M;k	a2;C	E,64a;A	K,96a;A	H,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),F;A	96a,H;A$775,K;C	K,(F)(H);C	64a,H;D	H,K;C	E,(F)(K);A	H,E;A	G,H;a2:
C	l0+8(FP),K
J$256,K,K;D	K,K;A	K,96a;C(F)(K),I;A	E,G;A	H,E;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),H
C	40(H),F;U	F,a4;a3:
Z(c)
a4:A	32(H),E;A	96a,G;C(E)(G),I;J$1,I,I;C	I,(E)(G);a5:
Z(c)

TEXT ·Fn10349(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,68a;T$32,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+616(SB),X;C(K)(X),X;T$28,M,W;D	W,W;C	X,(K)(W);D	F,X;T$12,M,W;C	W,(K)(X);T$24,M,X;D	X,X;T$4,M,W;C	W,(K)(X);T$20,M,X;D	X,X;T$8,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$8603560,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;AD$1,E;s	a3;A	32(K),F;C	68a,M;T$12,M,P;D	P,P;C(F)(P),P;D	P,P;C(F)(P),P;T$8,P,P;D	P,P;C(F)(P),G;N	G,a0;A	K,E;A	f,G;A$8520852,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;A	F,K;Q	a3;a0:T$4,M,H;D	H,H;C(F)(H),I;A	K,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn16099(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a2;a1:
Z(c)
a2:A	32(H),G
C	l1+12(FP),I
J$8,I,I;D	I,I;AD$1,E;A$2,E;A$3,F;v	EQ,E,F,E;C	E,(G)(I);A	H,K;a3:C	68a,E;C	E,80(K)
Z(c)

TEXT ·Fn10385(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$24,G,H;D	H,H;A	H,80a;C(I)(H),H;J$16,G,F;D	F,F;C(I)(F),I;MVN	I,I;AE$30,I,$1,I;T	I,H,I;AS$4,I,I;J$104,I,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;C	E,68a;A	32(I),H;J$48,E,F;D	F,F;A	f,(H)(F);J$40,E,F;D	F,F;A	F,72a;A	f,(H)(F);J$32,E,F;D	F,F;A	f,(H)(F);J$16,E,F;D	F,F;A	f,(H)(F);J$8,E,F;D	F,F;A	f,(H)(F);D	E,F;A	f,(H)(F);J$24,E,F;D	F,F;A$44,K;A	K,(H)(F);J$56,E,G;C	G,64a;A	I,E
C	l0+8(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),G;C	68a,I;J$80,I,H;D	H,H;C	f,(G)(H);A	80a,H;C(G)(H),H;U	H,a4
C	l0+8(FP),F
J$19,F,K;D	K,K;Y(G)(K),K;AH$1,K,a0;J$216,F,K;D	K,K;C(G)(K),K;N	K,a1;a0:J$32,F,K;Q	a2;a1:A	·_consts+136(SB),M;C(G)(M),M;J	K,M,M;D	M,M;C(G)(M),K;a2:D	K,K;C(G)(K),K;D	F,F;Y(G)(F),F;J$88,I,M;J	H<<4,K,P;R$1,F;k	ab;r$3,H,F;N	F,a9;Q	a5;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),G;C	68a,I;J$4,I,H;D	H,H;C	E,(G)(H);A	72a,H;C	f,(G)(H);J$32,I,H;D	H,H;A	f,(G)(H);J$128,I,H;D	H,H;A$4,F;C	F,(G)(H);J$144,I,H;D	H,H;C	F,(G)(H);A	·_consts+624(SB),H;C(G)(H),H;J$120,I,F;D	F,F;A	H,(G)(F);A	·_consts+632(SB),H;C(G)(H),H;J$136,I,I;D	I,I;A	H,(G)(I);C	64a,E
C E,r0+16(FP)
Z(c)
a5:T$1,H,H;r$268435455,H,H;R$3,H;z	a7;Q	a4;a6:J$64,M,M;A	H,K;a7:J$8,K,H;D	H,H;A(G)(H),H;J$8,M,F;D	F,F;A	H,(G)(F);D	K,H;A(G)(H),H;D	M,F;A	H,(G)(F);J$24,K,H;D	H,H;A(G)(H),H;J$24,M,F;D	F,F;A	H,(G)(F);J$16,K,H;D	H,H;A(G)(H),H;J$16,M,F;D	F,F;A	H,(G)(F);J$40,K,H;D	H,H;A(G)(H),H;J$40,M,F;D	F,F;A	H,(G)(F);J$32,K,H;D	H,H;A(G)(H),H;J$32,M,F;D	F,F;A	H,(G)(F);J$48,K,H;D	H,H;A(G)(H),H;J$48,M,F;D	F,F;A	H,(G)(F);J$56,K,H;D	H,H;A(G)(H),H;J$56,M,F;D	F,F;A	H,(G)(F);J$64,K,H;R	H,P;k	a6;Q	a4;a8:T$1,F,F;a9:J$8,K,S;D	S,S;A(G)(S),S;J$8,M,X;D	X,X;A	S,(G)(X);D	K,S;A(G)(S),S;D	M,X;A	S,(G)(X);J$16,M,M;J$16,K,K;R$1,F;k	a8;Q	a5;aa:J$16,M,M;A	H,K;ab:J$4,K,H;D	H,H;C(G)(H),H;D	K,F;C(G)(F),F;J$8,K,S;D	S,S;C(G)(S),S;J$8,M,X;D	X,X;C	S,(G)(X);J$4,M,X;D	X,X;C	H,(G)(X);D	M,H;C	F,(G)(H);AG$65280,S;s	ac;D	F,H;C(G)(H),F;J$1,F,F;C	F,(G)(H);ac:J$12,K,H;D	H,H;C(G)(H),H;J$12,M,F;D	F,F;C	H,(G)(F);J$16,K,H;R	H,P;k	aa;Q	a4

TEXT ·Fn10396(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,80a;T$32,K,H;C	H,80(E);T$4,K,M;D	M,M;A	M,96a;C	f,(F)(M);J$16,G,M;D	M,M;C(F)(M),M;T$56,M,M;C	M,88a;D	M,M;J$28,G,P;D	P,P;C(F)(P),G;T$24,K,P;D	P,P;T$8,K,S;T$28,K,X;D	X,X;T$12,K,W;D	H,d;T$4,K,K;C(F)(M),M;C	M,84a;C	S,(F)(P);C	W,(F)(X);C	K,(F)(d);A$8690233,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a4;A	32(F),K;A	96a,M;C(K)(M),K
C	l0+8(FP),M
J$16,M,G;A	F,E;C	88a,I;C	84a,H;A	K,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn10394(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;A	32(K),F;N	E,a0;A$-1,E;Q	a3;a0:C	E,92a;C	80a,M;T$12,M,M;D	M,M;C(F)(M),G;A	E,I;C	84a,H;A	K,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37110(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;C	E,76a;A	F,E;C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn15366(SB)
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),F;C	76a,E;A	I,K;a3:
C	l1+12(FP),G
J$8,G,I;D	I,I;A$4,H;C	H,(F)(I);D	G,G;A	E,(F)(G);A	K,F;a4:C	80a,E;C	E,80(F)
Z(c)

TEXT ·Fn10444(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),I;C	I,72a;T$16,I,I;C	I,84a;C	I,80(E);A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;A	·_consts+640(SB),F;C(H)(F),H;u	56(I),(F,K);t	K,H;z	a8;J	H<<4,F,F;u(F),(F,y);A	Ty0(SB),G;t	G,F;k	a7;A(y),F
C	l0+8(FP),G
A$1,H;A	E,K;A	I,E;A	K,I;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a1;C	E,80a;A	32(F),K;C	72a,M;T$8,M,M;D	M,M;A$13,P;C	P,(K)(M);C	84a,H;D	H,M;C	f,(K)(M);A$28085840,G;A	E,I;A	F,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13284(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),I;U	E,a4;C	E,76a;A	·_consts+648(SB),H;Y(I)(H),I;AH$7,I,a0;A	F,E;A$12,G;A E,8a;C G,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;Q	a3;a0:A	F,E;A E,8a;O ·gcasmFwdFn11435(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;U	I,a2;a1:
Z(c)
a2:A	32(G),H;A	G,I;a3:C	76a,F;D	F,F;C	E,(H)(F);J$8,E,F;D	F,F
C	l3+20(FP),K
C	K,(H)(F);J$4,E,F;D	F,F
C	l2+16(FP),K
C	K,(H)(F);D	E,F
C	l1+12(FP),K
C	K,(H)(F);Q	a5;a4:A	I,H;A	F,I;a5:C	80a,G;J$4,G,F;D	F,F;Y(H)(F),F;AJ$6,F,a6;D	G,F;C(H)(F),K;T$1,K,M;C	M,(H)(F);R$1,K;k	a6;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
a6:C	72a,E;C	E,80(I)
Z(c)
a7:A	F,E;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AN$0

TEXT ·Fn10504(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$8,K,K;C	K,(F)(M);A$8805266,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;AD$1,E;k	a0;C	68a,H;Q	a6;a0:A	32(F),K
C	l0+8(FP),M
J$16,M,M;D	M,M;C(K)(M),M;T$32,M,M;D	M,M;C(K)(M),M;U	M,a3;D	M,P;C(K)(P),G;U	G,a3;J$14,M,M;D	M,M;Y(K)(M),M;R$1,M;s	a2;C	68a,H;T$8,H,M;D	M,M;A(K)(M),I;AH$63,I,a1
C	l1+12(FP),E
J$8,E,E;D	E,E;A$2,G;C	G,(K)(E);Q	a6;a1:A	F,E;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn37376(SB);C 32a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),G
C	l1+12(FP),I
J$8,I,I;D	I,I;R$0,E;A$2,E;A$3,F;v	NE,E,F,E;C	E,(G)(I);A	H,F;C	68a,H;Q	a6;a2:A	F,E;A	f,G;A$9049254,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;C	68a,H;Q	a6;a3:A	F,E;A$8521288,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),H
C	40(H),F;U	F,a5;a4:
Z(c)
a5:A	H,F;C	68a,H;a6:C	H,80(F)
Z(c)

TEXT ·Fn10508(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$8,K,K;C	K,(F)(M);A$8805266,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;AD$1,E;k	a0;C	68a,M;Q	a6;a0:A	32(F),K;C	68a,M;T$8,M,P;D	P,P;A(K)(P),I;AH$63,I,a1
C	l1+12(FP),E
J$8,E,E;D	E,E;A$2,G;C	G,(K)(E);Q	a6;a1:
C	l0+8(FP),P
J$16,P,P;D	P,P;C(K)(P),P;T$32,P,P;D	P,P;C(K)(P),P;U	P,a3;D	P,S;C(K)(S),G;U	G,a3;J$14,P,P;D	P,P;Y(K)(P),K;R$1,K;k	a2;A	F,E;A	f,G;A$9049254,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;C	68a,M;Q	a6;a2:A	F,E;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn37521(SB);C 32a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),G
C	l1+12(FP),I
J$8,I,I;D	I,I;R$0,E;A$2,E;A$3,F;v	NE,E,F,E;C	E,(G)(I);A	H,F;C	68a,M;Q	a6;a3:A	F,E;A$8521288,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),H
C	40(H),F;U	F,a5;a4:
Z(c)
a5:A	H,F;C	68a,M;a6:C	M,80(F)
Z(c)

TEXT ·Fn10525(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;C	80(E),K;T$16,K,M;C	M,80(E);J$4,G,P;D	P,P;C(F)(P),P;J$4,P,S;D	S,S;C(F)(S),F;N	F,a0;A	f,G;Q	a5;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	K,64a;C	M,76a;C	P,72a;A	S,80a;D	H,H;A	F,G;A E,8a;V(G,I),16a;A H,24a;O ·gcasmFwdFn37425(SB);A 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),I;AJ$31,E,a2
C	l2+16(FP),G
R	G,E;v	GE,E,f,G;N	G,a1
C	l0+8(FP),G
J$80,G,G;D	G,G;AA(I)(G),H;AT$8,H,H;AF	H,(I)(G);C	64a,K;A	E,G;A	F,E;Q	a5;a1:C	72a,G;J$8,G,G;D	G,G;C(I)(G),H;J	H,E,H;C	H,(I)(G);C	64a,K;A	E,G;A	F,E;Q	a5;a2:A	80a,H;C(I)(H),G;C	G,68a
C	l0+8(FP),H
J$80,H,H;D	H,H;AA(I)(H),K;AT$8,K,K;AF	K,(I)(H);A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn37402(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),K;C	76a,F;D	F,M;C	E,(K)(M);A	I,E;A	f,G;A$2,I;A$8623502,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;U	K,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:A	32(E),I;C	68a,H;J$8,H,H;D	H,H;A	H,80a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),H;A	80a,F;C	f,(H)(F);A	I,E;C	64a,K;A$-1,G;a5:C	K,80(E);A	G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn10557(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),g;C	96(E),n;T	n,g,n;R$65536,n;AP	a0;O Hp5(SB);Q	ab;a0:A	32(E),n;T$32,g,g;C	g,80(E);J$8,G,g;D	g,g;C(n)(g),w;J$76,w,AC;D	AC,AC;D	I,AL;J$4,I,AY;D	AY,AY;J$136,G,Au;D	Au,Au;J$88,G,Af;D	Af,Af;J$788,G,R21;D	R21,R21;J$864,G,R22;D	R22,R22;C(n)(R22),R22;J$180,R22,R22;D	R22,R22;J$72,w,R23;D	R23,R23;C(n)(R23),R23;u	56(E),(R24,R25);C(n)(AC),AC;C(n)(AL),H;C(n)(AY),F;C(n)(Au),P;C(n)(Af),S;C(n)(R21),X;C(n)(R22),W;t	R25,R23;z	aa;J	R23<<4,R24,n;u(n),(n,y);A	Ty2(SB),AL;t	AL,n;k	a9
A	E,m+0(FP)
C	G,l0+8(FP)
A	g,96a;C	AC,72a;A	Au,88a;A	Af,80a;A(y),g;J$700,G,M;A$2,I;A	f,K;A	G,d;A	w,G;O(g)
A	m+0(FP),g
C	40(g),n;N	n,a3;A	32(g),X;N	E,a1;u	56(g),(W,d);C	72a,n;A	96a,w;C(X)(w),G;A	88a,w;C(X)(w),M;A	80a,w;C(X)(w),P;t	d,n;z	a8;J	n<<4,W,X;u(X),(E,y);A	Ty3(SB),X;t	X,E;k	a7;A(y),X
C	l0+8(FP),W
J$128,W,S;A	g,E;A$4,I;A	f,H;A$2,F;A$1,K;O(X)
A	m+0(FP),X
C	40(X),W;N	W,a3;A	32(X),H;Q	a2;a1:A	X,H;A	g,X;a2:A	80a,F;C(H)(F),G;J$24,G,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),H;u	56(X),(F,K);t	K,H;z	a6;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a5;C	E,76a;A(y),I;A	X,E;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:C	80(I),G;J$32,G,G;C	G,80(I);C	76a,E
C E,r0+16(FP)
Z(c)
a5:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	X,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	n,E;A	AL,G;A	Ty1(SB),I;O	Tsig(SB);aa:A	R23,E;A	R25,G;O	Tbnd(SB);ab:AN$0;Q	ab

TEXT ·Fn10558(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),g;C	96(E),n;T	n,g,n;R$65536,n;AP	a0;O Hp5(SB);Q	ab;a0:A	32(E),n;T$32,g,g;C	g,80(E);J$8,G,g;D	g,g;C(n)(g),w;J$76,w,AC;D	AC,AC;J$136,G,AL;D	AL,AL;J$88,G,AY;D	AY,AY;J$788,G,Au;D	Au,Au;J$864,G,Af;D	Af,Af;C(n)(Af),Af;J$180,Af,Af;D	Af,Af;J$72,w,R21;D	R21,R21;C(n)(R21),R21;u	56(E),(R22,R23);C(n)(AC),AC;C(n)(AL),P;C(n)(AY),S;C(n)(Au),X;C(n)(Af),W;t	R23,R21;z	aa;J	R21<<4,R22,n;u(n),(n,y);A	Ty2(SB),Au;t	Au,n;k	a9
A	E,m+0(FP)
C	G,l0+8(FP)
A	g,96a;C	AC,72a;A	AL,88a;A	AY,80a;A(y),g;J$700,G,M;A$14,I;A	f,H;A	f,F;A$1,K;A	G,d;A	w,G;O(g)
A	m+0(FP),g
C	40(g),n;N	n,a3;A	32(g),X;N	E,a1;u	56(g),(W,d);C	72a,n;A	96a,w;C(X)(w),G;A	88a,w;C(X)(w),M;A	80a,w;C(X)(w),P;t	d,n;z	a8;J	n<<4,W,X;u(X),(E,y);A	Ty3(SB),X;t	X,E;k	a7;A(y),X
C	l0+8(FP),W
J$128,W,S;A	g,E;A$4,I;A$1,H;A$14,F;A	H,K;O(X)
A	m+0(FP),X
C	40(X),W;N	W,a3;A	32(X),H;Q	a2;a1:A	X,H;A	g,X;a2:A	80a,F;C(H)(F),G;J$24,G,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),H;u	56(X),(F,K);t	K,H;z	a6;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a5;C	E,76a;A(y),I;A	X,E;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:C	80(I),G;J$32,G,G;C	G,80(I);C	76a,E
C E,r0+16(FP)
Z(c)
a5:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	X,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	n,E;A	Au,G;A	Ty1(SB),I;O	Tsig(SB);aa:A	R21,E;A	R23,G;O	Tbnd(SB);ab:AN$0;Q	ab

TEXT ·Fn10578(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),K;C	96(E),M;T	M,K,M;R$65536,M;Aa	ab
A	E,m+0(FP)
C	K,76a;T$16,K,M;A	32(E),P;C	M,80(E);U	I,aa
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	M,72a;J$520,G,S;D	S,S;C	I,(P)(S);T$8,K,S;D	S,S;C	f,(P)(S);D	M,S;A	S,80a;A	f,(P)(S);J$513,G,X;AM	H,X,W;AG$3,W;s	a0;A	H,W;A$5,d;Q	ai;a0:AG$3,H;k	a1;A	H,W;A$5,d;Q	a9;a1:D	H,W;Y(P)(W),W;D	X,d;q	W,(P)(d);N	W,a2;A	H,W;A$5,d;Q	ak;a2:J$1,H,X;J$514,G,W;AG$3,X;k	a3;A	X,H;A$4,d;A	W,X
C	l2+16(FP),W
Q	a9;a3:D	X,d;Y(P)(d),d;D	W,g;q	d,(P)(g);N	d,a4;A	X,H;A$4,d;A	W,X
C	l2+16(FP),W
Q	ak;a4:J$2,H,X;J$515,G,W;AG$3,X;k	a5;A	X,H;A$3,d;A	W,X
C	l2+16(FP),W
Q	a9;a5:D	X,d;Y(P)(d),d;D	W,g;q	d,(P)(g);N	d,a6;A	X,H;A$3,d;A	W,X
C	l2+16(FP),W
Q	ak;a6:J$3,H,X;J$516,G,W;AG$3,X;k	a7;A	X,H;A$2,d;A	W,X
C	l2+16(FP),W
Q	a9;a7:D	X,d;Y(P)(d),d;D	W,g;q	d,(P)(g);N	d,a8;A	X,H;A$2,d;A	W,X
C	l2+16(FP),W
Q	ak;a8:J$517,G,W;J$4,H,X;A	X,H;A$1,d;A	W,X
C	l2+16(FP),W
a9:D	H,g;Y(P)(g),g;U	g,ai;R$4,d;AW	ai;Q	ah;aa:J$556,G,H;D	H,H;C(P)(H),H;D	H,H;C(P)(H),H;u	56(E),(F,M);t	M,H;z	ag;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	af;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,ae;Q	ad;ab:O Hp5(SB);ac:AN$0;Q	ac;ad:C	76a,E;C	E,80(I)
Z(c)
ae:
Z(c)
af:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);ag:O	Tbnd(SB);ah:D	H,g;C(P)(g),g;A$16843008,n;T	g,n,w;AT	g,w,w;A$-2139062144,AC;r	AC,w,w;A$2139062144,AC;AD	AC,w;k	ak;D	X,w;C	g,(P)(w);T$4,d,d;J$4,X,X;J$4,H,H;R$3,d;AI	ah;ai:N	d,ak;Q	al;aj:T$1,d,d;ak:D	H,g;Y(P)(g),g;D	X,n;q	g,(P)(n);U	g,al;J$1,X,X;J$1,H,H;R$1,d;k	aj;al:D	X,I;q	f,(P)(I);A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l3+20(FP),I
C	l0+8(FP),H
AM	H,I,F
A	m+0(FP),E
A	32(E),K;AG$3,F;s	am;A	I,G;A	H,F;A$512,M;Q	ax;am:AG$3,I;k	an;A	I,G;A	H,F;A$512,M;Q	av;an:D	I,F;Y(K)(F),F;D	H,M;q	F,(K)(M);N	F,ao;A	I,G;A	H,F;A$512,M;Q	az;ao:J$1,I,F;J$1,H,M;AG$3,F;k	ap;A	I,G;A	F,I;A	M,H;A$511,M
C	l0+8(FP),F
Q	av;ap:D	F,P;Y(K)(P),P;D	M,S;q	P,(K)(S);N	P,aq;A	I,G;A	F,I;A	M,H
C	l0+8(FP),F
A$511,M;Q	az;aq:J$2,I,F;J$2,H,M;AG$3,F;k	ar;A	I,G;A	F,I;A	M,H;A$510,M
C	l0+8(FP),F
Q	av;ar:D	F,P;Y(K)(P),P;D	M,S;q	P,(K)(S);N	P,as;A	I,G;A	F,I;A	M,H
C	l0+8(FP),F
A$510,M;Q	az;as:J$3,I,F;J$3,H,M;AG$3,F;k	at;A	I,G;A	F,I;A	M,H;A$509,M
C	l0+8(FP),F
Q	av;at:D	F,P;Y(K)(P),P;D	M,S;q	P,(K)(S);N	P,au;A	I,G;A	F,I;A	M,H
C	l0+8(FP),F
A$509,M;Q	az;au:J$4,H,M;J$4,I,F;A	I,G;A	F,I;A	M,H;A$508,M
C	l0+8(FP),F
av:D	I,P;Y(K)(P),P;U	P,ax;aw:D	I,P;C(K)(P),P;A$16843008,S;T	P,S,X;AT	P,X,X;A$-2139062144,W;r	W,X,X;A$2139062144,W;AD	W,X;k	az;D	H,X;C	P,(K)(X);T$4,M,M;J$4,H,H;J$4,I,I;R$3,M;AI	aw;ax:N	M,az;Q	b0;ay:T$1,M,M;az:D	I,P;Y(K)(P),P;D	H,S;q	P,(K)(S);U	P,b0;J$1,H,H;J$1,I,I;R$1,M;k	ay;b0:D	H,H;q	f,(K)(H);A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;C	76a,H;T$4,H,F;D	F,F
C	l1+12(FP),K
C	K,(I)(F);C	72a,F;AT$4,F,K
C	l2+16(FP),M
AM	M,K,P;AG$3,P;s	b1;A$5,G;Q	bd;b1:AG$3,M;k	b2;A$5,G;Q	ba;b2:D	M,P;Y(I)(P),P;D	K,S;q	P,(I)(S);N	P,b3;A$5,G;Q	bf;b3:J$1,M,P;J$1,K,S;AG$3,P;k	b4;A	P,M;A$4,G;A	S,K;Q	ba;b4:D	P,X;Y(I)(X),X;D	S,W;q	X,(I)(W);N	X,b5;A	P,M;A$4,G;A	S,K;Q	bf;b5:J$2,M,P;J$2,K,S;AG$3,P;k	b6;A	P,M;A$3,G;A	S,K;Q	ba;b6:D	P,X;Y(I)(X),X;D	S,W;q	X,(I)(W);N	X,b7;A	P,M;A$3,G;A	S,K;Q	bf;b7:J$3,M,P;J$3,K,S;AG$3,P;k	b8;A	P,M;A$2,G;A	S,K;Q	ba;b8:D	P,X;Y(I)(X),X;D	S,W;q	X,(I)(W);N	X,b9;A	P,M;A$2,G;A	S,K;Q	bf;b9:J$4,K,S;J$4,M,P;A	P,M;A$1,G;A	S,K;ba:D	M,P;Y(I)(P),P;U	P,bd;R$4,G;AW	bd;Q	bc;bb:A	P,G;bc:D	M,P;C(I)(P),P;A$16843008,S;T	P,S,X;AT	P,X,X;A$-2139062144,W;r	W,X,X;A$2139062144,W;AD	W,X;k	bf;D	K,X;C	P,(I)(X);T$4,G,P;J$4,K,K;J$4,M,M;R$3,P;AI	bb;A	P,G;bd:N	G,bf;Q	bg;be:T$1,G,G;bf:D	M,P;Y(I)(P),P;D	K,S;q	P,(I)(S);U	P,bg;J$1,K,K;J$1,M,M;R$1,G;k	be;bg:D	K,H;q	f,(I)(H);A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;A	·_consts+656(SB),H;C(I)(H),I;u	56(E),(H,F);t	F,I;z	bj;J	I<<4,H,H;u(H),(H,y);A	Ty5(SB),G;t	G,H;k	bi;A(y),H
C	l3+20(FP),G
A$1,I;O(H)
A	m+0(FP),H
C	40(H),F;N	F,ae;A	32(H),F;A	80a,K;C	E,(F)(K);N	E,bh;A	H,I;Q	ad;bh:
C	l0+8(FP),F
J$524,F,G;A	H,E;C	72a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),H
C	40(H),F;N	F,ae;A	H,I;Q	ad;bi:A	H,E;A	Ty1(SB),I;O	Tsig(SB);bj:O	Tbnd(SB);AN$0

TEXT ·Fn10759(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;AP	a0;O Hp5(SB);Q	ak;a0:T$32,H,H;C	H,80(E);N	G,a1;A$1,G;Q	aa;a1:D	G,H;C(K)(H),H;N	H,a2;A$1,G;Q	aa;a2:D	H,F;C(K)(F),F;N	F,a3;A$1,G;Q	aa;a3:J$8,H,F;D	F,F;A(K)(F),F;Ah	F,a4;A	f,G;Q	aa;a4:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,44a;Q	a6;a5:A	32(I),K;A	I,E
C	l0+8(FP),G
C	44a,H;a6:J$24,H,F;D	F,F;C(K)(F),M;R$3,M;k	a7;J$656,H,M;D	M,M;C(K)(M),K;u	56(E),(M,P);t	P,K;z	aj;J	K<<4,M,K;u(K),(K,y);A	Ty6(SB),M;t	M,K;k	ai;A	F,48a;A(y),I;O(I)
A	m+0(FP),E
C	40(E),I;N	I,ab;A	32(E),K;A	48a,H;A$5,F;C	F,(K)(H)
C	l0+8(FP),G
C	44a,H;a7:J$28,H,F;D	F,F;C(K)(F),F;U	F,a8;J$64,F,M;D	M,M;C(K)(M),K;u	56(E),(M,P);t	P,K;z	ah;J	K<<4,M,K;u(K),(K,y);A	Ty4(SB),M;t	M,K;k	ag;A(y),I;A	F,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,ab;A	32(E),K
C	l0+8(FP),G
C	44a,H;a8:J$4,G,F;D	F,F;C(K)(F),M;J$24,M,M;D	M,M;C(K)(M),K;u	56(E),(M,P);t	P,K;z	af;J	K<<4,M,K;u(K),(K,y);A	Ty6(SB),M;t	M,K;k	ae;A	F,48a;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,ab;U	E,a9;A	32(I),H;A	48a,F;C(H)(F),F;J$28,F,F;D	F,F;C(H)(F),H;u	56(I),(F,K);t	K,H;z	ad;J	H<<4,F,H;u(H),(E,y);A	Ty6(SB),G;t	G,E;k	ac;A(y),H;A	I,E
C	l0+8(FP),G
O(H)
A	m+0(FP),I
C	40(I),H;N	H,ab;U	E,a5;A	I,E;A	f,G;Q	aa;a9:A	I,E;A	f,G;aa:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+16(FP)
Z(c)
ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ah:O	Tbnd(SB);ai:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);aj:O	Tbnd(SB);ak:Q	ak

TEXT ·Fn10907(SB),$48-8
L
A m+0(FP),E
A	32(E),I;A	·_consts+664(SB),H;C(I)(H),G;U	G,a2;J$4,G,H;D	H,H;C(I)(H),H;AJ$6,H,a1;D	G,F;C(I)(F),K;T$1,K,M;C	M,(I)(F);R$1,K;k	a1;AH$7,H,a0;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;Q	a1;a0:A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I;a1:A	·_consts+664(SB),H;C	f,(I)(H);a2:A	·_consts+672(SB),H;C(I)(H),G;U	G,a7;J$4,G,H;D	H,H;C(I)(H),H;AJ$6,H,a6;D	G,F;C(I)(F),K;T$1,K,M;C	M,(I)(F);R$1,K;k	a6;AH$7,H,a3;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;Q	a6;a3:A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;U	H,a5;a4:
Z(c)
a5:A	32(I),I;a6:A	·_consts+672(SB),E;C	f,(I)(E);a7:
Z(c)

TEXT ·Fn1103(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,96a;T$64,K,M;C	M,100a;C	M,80(E);J$28,G,M;D	M,M;C(F)(M),G;T$40,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$44,K,M;D	M,M;T$24,K,P;C	P,(F)(M);T$48,K,M;D	M,M;T$16,K,P;C	P,(F)(M);T$48,K,H;A$8794555,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a0;AD$1,E;s	a2;A	32(F),K;C	96a,M;T$8,M,P;D	P,P;A(K)(P),G;A$2147483648,P;T	P,G,P;A$4294967297,S;As	S,P;AI	a1;C	100a,H;D	H,M;A$9223372034707292160,P;A	P,(K)(M);A	F,E;A$3,G;A$9101494,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),K;U	K,a2;a0:
Z(c)
a1:T$16,M,P;D	P,P;A(K)(P),I;T$24,M,M;D	M,M;A(K)(M),H;A	F,E;Az(E,G),8a;Az(I,H),24a;O ·gcasmFwdFn1114(SB);A 40a,E
A	m+0(FP),F
A	32(F),K
C	l1+12(FP),M
J$8,M,P;D	P,P;A$4,S;C	S,(K)(P);D	M,M;A	E,(K)(M);a2:C	96a,E;C	E,80(F)
Z(c)

TEXT ·Fn11063(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$16,G,F;D	F,F;C(H)(F),F;J$16,I,K;D	K,K;C(H)(K),K;R	F,K;k	a2;U	F,a1;R$1,F;s	a0;A	f,E;A	f,K;Q	a6;a0:A	f,E;A	f,F;Q	a3;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A$-1,E
C E,r0+16(FP)
Z(c)
a3:J	E,G,G;J$20,G,G;D	G,G;Y(H)(G),G;J	E,I,I;J$20,I,I;D	I,I;Y(H)(I),I;AM	G,I,G;AT	G,F,G;a4:A	G,E
C E,r0+16(FP)
Z(c)
a5:A	M,E;a6:J	E,G,M;J$20,M,P;D	P,P;Y(H)(P),P;J	E,I,S;J$20,S,X;D	X,X;Y(H)(X),X;J$21,M,M;D	M,M;Y(H)(M),M;J$21,S,S;D	S,S;Y(H)(S),S;AM	P,X,P;AT	P,K,K;AM	M,S,M;AT	M,K,K;J$2,E,M;r$-2,F,P;R	M,P;k	a5;AJ$0,F,a7;A	K,G;Q	a4;a7:A	M,E;A	K,F;Q	a3

TEXT ·Fn1116(SB),$16-28
L
A m+0(FP),E
A l0+8(FP),G
C l1+16(FP),I
C l2+20(FP),H
C l3+24(FP),F
q(E),AV;A$784368370350,K;T	K,G,K;A$784368370349,M;As	M,K;AW	a0;AS$2,G,G;A$128331,K;J	K,G,M;A$7411525510792270225,P;UMULH	P,M,P;T	P,M,M;J	M>>1,P,M;Ak$10,M,P;A$1461,S;MSUB	P,G,S,G;J	K,G,G;Ak$2,G,K;J	K<<2,K,K;J$2,K,P;Am$32,P,$16,S;r$65535,P,P;A$2891383213,X;Aq	P,X,P;T	P,S,S;J	S>>1,P,P;Ak$39,P,S;A$153,X;MSUBW	S,K,X,K;J$2,K,K;r$255,K,K;A$3435973837,S;Aq	S,K,K;Ak$34,K,K;J$1,K,K;t$1223,G;AB	HI,G;A$-9,S;A$3,X;v	HI,S,X,S;J	M>>10,G,G;J	P>>39,S,M;A$4801,P;R	P,G;A$-4801,P;A$-4800,S;v	LO,P,S,P;J	G,P,G;Q	a1;a0:A	f,G;A	f,M;A	f,K;a1:A	32(E),E;D	I,I;C	G,(E)(I);D	H,G;C	M,(E)(G);D	F,G;C	K,(E)(G)
Z(c)

TEXT ·Fn11362(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;C	80(E),M;T$16,M,P;C	P,80(E);J$5,G,P;D	P,P;Y(K)(P),P;AH$5,P,a0
C	G,l0+8(FP)
C	H,l2+16(FP)
J$28,G,P;D	P,P;C(K)(P),P;N	F,a1;T$9,P,F;D	F,F;Y(K)(F),F;AH$5,F,a1;a0:D	I,F;C	f,(K)(F);A	f,F;A$-520094722,P;Q	a2;a1:
A	E,m+0(FP)
C	I,l1+12(FP)
C	M,68a;T$16,P,F;D	F,F;A(K)(F),F;T$8,M,P;D	P,P;A	F,(K)(P);T$8,M,F;A	f,G;A	I,H;A	F,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11355(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),K
C	l1+12(FP),G
R$0,G;AB	NE,I
C	l2+16(FP),H
C	68a,M;A	E,P;A	F,E;A	I,F;A	G,I
C	l0+8(FP),G
a2:D	H,H;q	F,(K)(H);J$4,G,G;D	G,G;C(K)(G),G;A$16781312,F;r	F,G,G;R$4096,G;k	a3;q	f,(K)(H);D	I,G;C	f,(K)(G);AT$1024,P,P;a3:C	M,80(E);A	P,E
C E,r0+24(FP)
Z(c)
a4:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn11395(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$64,G,K;D	K,K;C(F)(K),K;U	K,a0
A	E,m+0(FP)
C	I,l1+12(FP)
C	K,80a;J$68,G,M;D	M,M;C(F)(M),M;C	M,76a;A	M,G;Q	a1;a0:
Z(c)
a1:J$24,M,P;D	P,P;Y(F)(P),P;R$61,P;k	ab;C	M,92a;J$4,I,P;D	P,P;J$8,M,S;D	S,S;C(F)(S),S;D	S,S;C(F)(S),S;C	S,96a;J$8,S,X;D	X,X;C(F)(P),P;A(F)(X),W;Ah	W,a2;C	P,100a;A	X,112a;A	S,G;A E,8a;C G,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),F;A	112a,I;A(F)(I),W;C	76a,G
C	l1+12(FP),I
C	80a,K;C	92a,M;C	100a,P;C	96a,S;a2:J$176,P,X;D	X,X;C(F)(X),X;J$172,P,P;D	P,P;C(F)(P),P;AT	W,P,P;J	P<<2,X,P;D	P,P;C(F)(P),P;AD$1,P;k	a3;A	f,P;Q	a8;a3:J	X,P,P;J$24,P,d;D	d,d;C(F)(d),d;R	S,d;s	a8;C	X,84a;A	W,104a;a4:J$16,P,g;D	g,g;A(F)(g),g;t	g,W;k	a5;U	d,a5;J$16,d,g;D	g,g;C(F)(g),H;J$16,S,g;D	g,g;C(F)(g),g;R	H,g;k	a5;C	P,88a;J$20,d,G;J$20,S,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,a7;A	F,E;C	76a,G
C	l1+12(FP),I
C	92a,M;C	88a,P;C	96a,S;C	84a,X;A	104a,W;A	K,F;C	80a,K;a5:J$12,P,P;D	P,P;C(F)(P),P;AD$1,P;s	a6;J	X,P,P;J$24,P,d;D	d,d;C(F)(d),d;R	S,d;k	a4;Q	a8;a6:A	f,P;Q	a8;a7:A	F,E;C	76a,G
C	l1+12(FP),I
C	92a,M;A	K,F;C	88a,P;C	80a,K;a8:U	P,ab;J$16,M,S;D	S,S;C(F)(S),S;D	P,P;C(F)(P),P;J$44,P,X;D	X,X;C(F)(X),X;D	P,W;Y(F)(W),W;J	S,X,X;R$1,W;s	a9;J$60,P,W;D	W,W;C(F)(W),W;J$20,P,P;D	P,P;C(F)(P),P;J	W,X,X;R	S,P;v	LO,P,S,P;T	P,X,P;J$3,P,P;Q	aa;a9:J$3,X,P;aa:J$4,M,S;D	S,S;AS$4,P,P;C	P,(F)(S);ab:J$28,M,M;AS$5,K,P;T	K<<2,P,P;J	G,P,P;R	P,M;AW	a1;Q	a0

TEXT ·Fn11574(SB),$112-32
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),F
A	32(E),I;C	80(E),K;C	K,76a;T$16,K,M;C	M,80a;C	M,80(E);T$8,K,K;D	K,K;A$4,P;C	P,(I)(K);D	M,K;A	F,(I)(K);J$28,H,I;r$-8,I,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a1;C	E,84a;A	32(I),K;J$16,E,M;D	M,M
C	l2+16(FP),H
C	H,(K)(M);J$8,E,M;D	M,M;A	f,(K)(M);D	E,M;A	M,88a;A$94489280513,P;A	P,(K)(M);U	H,a0;A	K,96a;J$20,E,G;A	I,E
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	84a,E
A	m+0(FP),I
C	l2+16(FP),H
A	96a,K;A	88a,M;a0:J	H,E,P;J$20,P,P;D	P,P;q	f,(K)(P)
C	l0+8(FP),P
D	P,P;C(K)(P),G;J$20,G,P;D	P,P;C(K)(P),P;J$24,P,P;D	P,P;C(K)(P),K;u	56(I),(P,S);t	S,K;z	a5;J	K<<4,P,K;u(K),(K,y);A	Ty7(SB),P;t	P,K;k	a4;A(y),K;C	80a,H;A	f,F;A	E,M;A	I,E;A	M,I;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),I;C	84a,G;J$4,G,H;D	H,H;Y(I)(H),H;AJ$6,H,a3;A	88a,H;C(I)(H),F;T$1,F,K;C	K,(I)(H);R$1,F;k	a3;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	I,E;a3:C	76a,G;C	G,80(E)
Z(c)
a4:A	K,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);AN$0

TEXT ·Fn11591(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;C	80(E),P;T$48,P,S;C	S,80(E);J$28,H,X;D	X,X;C(M)(X),X;AS$2,G,W;J	W<<2,W,W;J	X,W,X;J$8,X,W;D	W,W;C(M)(W),W;AG$33554431,W;s	a2;AG	W,K;k	a2
A	E,m+0(FP)
C	G,l0+8(FP)
C	F,l3+20(FP)
C	P,80a;C	S,84a;T$4,P,F;D	F,F;C	K,(M)(F);T$8,P,F;J$4,I,I;D	I,I;J$8,H,H;D	H,H;D	X,K;D	F,F;C	f,(M)(F);A(M)(F),F;T$16,P,S;D	S,S;T$16,P,G;C(M)(I),I;C	I,76a;C(M)(H),I;C	I,72a;C(M)(K),I;C	I,68a;A	F,(M)(S);A E,8a;C G,16a;O ·gcasmFwdFn11835(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),F;C	80a,K;T$32,K,M;D	M,M;C	E,(F)(M);T$36,K,M;D	M,M;C	68a,P;C	P,(F)(M);T$40,K,M;D	M,M
C	l0+8(FP),P
J$1,P,P;C	P,(F)(M);T$44,K,K;D	K,K;C	72a,M;C	M,(F)(K);C	84a,H;D	H,K;C	76a,M;C	M,(F)(K);A	I,E
C	l3+20(FP),G
A$9053051,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),K;U	K,a1;a0:
Z(c)
a1:A	F,E;C	80a,P;a2:C	P,80(E)
Z(c)

TEXT ·Fn11620(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	H,64a;T$16,H,H;C	H,76a;C	H,80(E);A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$28,E,I;r$-8,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),F;J$16,E,K;D	K,K;C	72a,H;C	H,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	H,a0;C	E,68a;A	F,80a;J$20,E,G;A	I,E
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	68a,E
A	m+0(FP),I
C	72a,H;A	80a,F;a0:J	H,E,K;J$20,K,K;D	K,K;q	f,(F)(K);C	64a,K;T$8,K,M;D	M,M;A$262,P;C	P,(F)(M);C	76a,M;D	M,P;C	E,(F)(P);A	·_consts+680(SB),P;C(F)(P),P;J$32,P,P;D	P,P;C(F)(P),P;N	P,a1;A	f,F;Q	a3;a1:J$12,P,P;D	P,P;C(F)(P),P;N	P,a2;A	f,F;Q	a3;a2:J$4,P,P;D	P,P;C(F)(P),F;AE$31,F,$1,F;a3:A	I,E
C	l0+8(FP),G
A	M,I;A	F,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11612(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:
Z(c)
a5:C	64a,E;C	E,80(F)
Z(c)

TEXT ·Fn11647(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A	·_consts+688(SB),H;C(I)(H),H;J$4,H,F;D	F,F;C(I)(F),F;D	H,K;C(I)(K),M;T	M,F,P;R$32,P;AW	a0;J$32,M,H;C	H,(I)(K);Q	a1;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,68a;T	H,F,I;R$48,I;A$48,H;v	LS,H,I,G;C	G,64a;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),I;J$8,E,G;D	G,G;C	68a,H;C	H,(I)(G);A	·_consts+688(SB),G;C	E,(I)(G);J$4,E,G;D	G,G;C	64a,H;J	H,E,H;C	H,(I)(G);D	E,G;J$48,E,H;C	H,(I)(G);J$16,E,M
C	l0+8(FP),G
a1:D	M,H;A$67,F;C	F,(I)(H);A	·_consts+696(SB),H;C(I)(H),H;J$4,M,F;D	F,F;C	H,(I)(F);J$16,G,H;D	H,H;A(I)(H),H;J$24,M,F;D	F,F;A	H,(I)(F);J$8,G,H;D	H,H;A(I)(H),H;J$16,M,F;D	F,F;A	H,(I)(F);D	G,G;A(I)(G),G;J$8,M,H;D	H,H;A	G,(I)(H);A	M,E
C E,r0+16(FP)
Z(c)
a2:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn11650(SB),$80-20
L
A m+0(FP),E
A l0+8(FP),G
A	32(E),I;u	·_consts+688(SB),(H,F);C(I)(H),H;J$4,H,K;D	K,K;C(I)(K),K;D	H,M;C(I)(M),P;T	P,K,S;C(I)(F),F;R$24,S;AW	a0;J$24,P,H;C	H,(I)(M);Q	a1;a0:
A	E,m+0(FP)
A	G,l0+8(FP)
C	F,60a;C	H,68a;T	H,K,I;R$40,I;A$40,H;v	LS,H,I,G;C	G,64a;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),I;J$8,E,G;D	G,G;C	68a,H;C	H,(I)(G);A	·_consts+688(SB),G;C	E,(I)(G);J$4,E,G;D	G,G;C	64a,H;J	H,E,H;C	H,(I)(G);D	E,G;J$40,E,H;C	H,(I)(G);J$16,E,P
A	l0+8(FP),G
C	60a,F;a1:J$20,P,H;D	H,H;C	F,(I)(H);J$16,P,H;D	H,H;A$4,F;C	F,(I)(H);J$8,P,H;D	H,H;C	G,(I)(H);D	P,H;A$64,F;C	F,(I)(H);Ak$32,G,G;J$12,P,H;D	H,H;C	G,(I)(H);A	P,E
C E,r0+16(FP)
Z(c)
a2:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn11683(SB),$128-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;J$8,I,M;D	M,M;C(K)(M),P;U	P,a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A	M,104a;J$12,I,P;A	f,I;Q	a2;a0:
Z(c)
a1:C	88a,S;J$4,S,S
C	l0+8(FP),G
C	l2+16(FP),H
C	l3+20(FP),F
A	M,I;A	S,P;A	104a,M;a2:C	I,84a;C	P,88a;U	I,a7;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,92a
A	m+0(FP),I
A	32(I),H
C	l0+8(FP),G
D	G,F;A	F,96a;C(H)(F),K;U	K,a3;J$16,K,M;D	M,M;C(H)(M),M;J	M,E,P;J$4,G,S;D	S,S;C(H)(S),S;R	P,S;AI	a5;Q	a4;a3:A	E,P;a4:C	P,80a;A	I,E;A	P,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13743(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a8;A	32(E),H;A	96a,S;C(H)(S),K;J$16,K,X;D	X,X;C(H)(X),M;C	92a,E
C	l0+8(FP),G
A	m+0(FP),I
A	S,F;C	80a,P;a5:U	E,a6;C	P,76a;A	H,112a;J	M,K,F;J$20,F,G;A	E,H;A	I,E
C	l3+20(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
C	l0+8(FP),G
A	m+0(FP),I
A	112a,H;A	96a,F;C	76a,P;a6:C(H)(F),M;J$16,M,M;D	M,M;C	P,(H)(M);A	I,E;C	88a,P;A	H,K
C	l2+16(FP),H
a7:D	P,M;C(K)(M),I;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11687(SB)
A	m+0(FP),E
C	40(E),K;N	K,a8;A	32(E),K;C	84a,M;J$1,M,M;A	104a,P;C(K)(P),S;R	M,S;AI	a1;Q	a0;a8:
Z(c)

TEXT ·Fn11715(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),G;A	·_consts+704(SB),I;C(G)(I),I;U	I,a1
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11442(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;U	I,a0;A	f,E
C E,r0+24(FP)
Z(c)
a0:A	32(G),G;J$16,E,I;D	I,I;A$49,H;C	H,(G)(I);J$8,E,I;D	I,I;A	f,(G)(I);D	E,I;A$94489280513,H;A	H,(G)(I);J$69,E,I;D	I,I;q	f,(G)(I);A	·_consts+712(SB),I;A(G)(I),I;J$20,E,H;D	H,H;A	I,(G)(H);A	·_consts+720(SB),I;A(G)(I),I;J$28,E,H;D	H,H;A	I,(G)(H);A	·_consts+728(SB),I;A(G)(I),I;J$36,E,H;D	H,H;A	I,(G)(H);A	·_consts+736(SB),I;A(G)(I),I;J$44,E,H;D	H,H;A	I,(G)(H);A	·_consts+744(SB),I;A(G)(I),I;J$52,E,H;D	H,H;A	I,(G)(H);A	·_consts+752(SB),I;A(G)(I),I;J$60,E,H;D	H,H;A	I,(G)(H);A	·_consts+760(SB),I;Y(G)(I),I;J$68,E,H;D	H,H;q	I,(G)(H)
C E,r0+24(FP)
Z(c)
a1:A	·_consts+768(SB),I;C(G)(I),I;J$4,I,I;D	I,I;C(G)(I),H;AT$536870912,H,H;C	H,(G)(I);A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn11763(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;R$1,K;k	a5
C	I,l1+12(FP)
J$56,G,K;D	K,K;Y(F)(K),K;J$48,G,G;R$6,K;k	a0;D	G,K;C(F)(K),K;Q	a1;a0:C	G,84a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;U	E,a4;A	32(H),F
C	l1+12(FP),I
A	E,K;A	H,E;a1:A	·_consts+776(SB),M;J$20,K,P;D	P,P;Y(F)(P),P;C(F)(M),G;R$92,P;k	a2;J$16,K,M;D	M,M;C(F)(M),F;J$21,K,I;T$1,F,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13250(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;A	32(F),G;Q	a3;a2:A	K,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13252(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;A	32(H),G;a3:
C	l1+12(FP),I
J$8,I,I;D	I,I;R$0,E;A$3,E;A$2,H;v	NE,E,H,E;C	E,(G)(I)
Z(c)
a4:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a6;a5:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a7;A$1,G;A	f,I;A	f,H;A	f,F;a6:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a7
Z(c)
a7:
Z(c)

TEXT ·Fn11880(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;Aa	a1;A	32(E),F;T$32,H,H;C	H,80(E);D	I,H;C(F)(H),K;J$24,G,M;D	M,M;C(F)(M),P;R	K,P;AI	a0;T	P,K,K;C	K,(F)(H);J$20,G,K;D	K,K;C(F)(K),P;U	P,a4
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,112a;A	M,104a;A	K,96a;J$8,G,S;D	S,S;A	S,88a;J$16,G,X;D	X,X;A	X,80a;C(F)(X),W;C(F)(S),d;C	d,56a;J$8,W,W;Q	a6;a0:A	f,G;Q	a3;a1:O Hp5(SB);a2:AN$0;Q	a2;a3:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+16(FP)
Z(c)
a4:A$1,G;Q	a3;a5:AS$2,d,g;r$16,g,g;T	g,W,g;J$32,g,W;T$1,P,P;a6:D	W,g;Y(F)(g),g;R$7,g;AW	a8;k	aa;C	80(E),g;C	96(E),n;T	n,g,n;R$65536,n;Aa	a9;T$32,g,g;C	g,80(E);C(F)(H),g;C(F)(M),n;R	g,n;AZ	a7;A	f,g;Q	ad;a7:T	n,g,g;C	g,(F)(H);C(F)(K),g;U	g,ac;C	W,72a;C	P,64a;C(F)(X),n;C(F)(S),w;C	w,76a;J$8,n,n;Q	af;a8:R$1,P;k	a5;Q	a4;a9:O Hp5(SB);Q	ab;aa:A	f,G;Q	a3;ab:Q	ab;ac:A$1,g;ad:C	80(E),n;J$32,n,n;C	n,80(E);N	g,a8;A	f,G;Q	a3;ae:AS$2,w,AC;r$16,AC,AC;T	AC,n,AC;J$32,AC,n;T$1,g,g;af:D	n,AC;Y(F)(AC),AC;R$7,AC;AW	ag;k	ai;C	n,68a;C	g,60a;A E,8a;V(G,I),16a;O ·Fn11880(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,ah;A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
A	112a,H;A	96a,K;A	104a,M;C	64a,P;A	88a,S;A	80a,X;C	72a,W;C	56a,d;C	60a,g;C	68a,n;C	76a,w;ag:R$1,g;k	ae;Q	ac;ah:A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
A	112a,H;A	96a,K;A	104a,M;C	64a,P;A	88a,S;A	80a,X;C	72a,W;C	56a,d;A	f,g;Q	ad;ai:A	f,g;Q	ad

TEXT ·Fn11970(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
q(E),AV;N	I,a0;A	f,I;A E,8a;V(G,I),16a;A H,24a;O ·gcasmFwdFn11971(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a2
C E,r0+24(FP)
Z(c)
a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,l2+16(FP)
A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,80a;J$28,E,I;r$-8,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;C	E,84a;A	32(I),F;J$16,E,K;D	K,K;C	80a,H;C	H,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A	K,88a;A$94489280513,M;A	M,(F)(K);U	H,a1;A	F,96a;J$20,E,G;A	I,E
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	84a,E
A	m+0(FP),I
C	80a,H;A	96a,F;a1:J	H,E,K;J$20,K,K;D	K,K;q	f,(F)(K)
C	l0+8(FP),G
A	l2+16(FP),H
A	E,F;A	I,E;A	F,I;A E,8a;V(G,I),16a;A H,24a;O ·gcasmFwdFn11971(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),I;C	84a,G;J$4,G,H;D	H,H;C(I)(H),H;AJ$6,H,a4;A	88a,K;C(I)(K),M;T$1,M,P;C	P,(I)(K);R$1,M;k	a4;C	E,76a;AJ$7,H,a5;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;U	I,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:C	76a,E;a4:
C E,r0+24(FP)
Z(c)
a5:A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	76a,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn11978(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,100a;T$16,P,K;C	K,80(E);J$28,G,S;D	S,S;C(M)(S),S;N	S,a1
C	I,l1+12(FP)
J$16,G,S;D	S,S;C(M)(S),S;J$16,S,X;D	X,X;C(M)(X),X;A	·_consts+784(SB),W;C(M)(W),W;R	X,W;s	a4;J$16,W,d;D	d,d;Y(M)(d),d;AH$0,d,a7;J$312,X,d;D	d,d;C(M)(d),d;U	d,a0;J$328,X,X;D	X,X;C(M)(X),X;T$1,d,d;Q	ac;a0:A	f,d;Q	a8;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;U	I,a3;a2:
Z(c)
a3:C	100a,E;C	E,80(G)
Z(c)
a4:A	·_consts+72(SB),P;C(M)(P),P;J$4,P,P;D	P,P;C(M)(P),H;A	W,G;A	S,I;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11639(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a2;A	32(M),H;J$8,E,F;D	F,F;Y(H)(F),F;R$4,F;k	a5;D	E,E;A(H)(E),E;Q	a6;a5:A	E,G;A	f,I;A	M,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a2;A	32(H),G;A	H,M;A	G,H;a6:
C	l1+12(FP),I
J$8,I,F;D	F,F;A$4,K;C	K,(H)(F);D	I,I;A	E,(H)(I);A	M,G;Q	a3;a7:J$8,X,X;D	X,X;C(M)(X),X;R	W,X;AB	EQ,d;s	a8;N	X,a7;a8:AH$0,d,a9;A$28091028,G;Q	aa;a9:A$28091152,G;aa:D	G,X;C(M)(X),W;Q	a4;ab:J$4,X,X;T$1,d,d;ac:D	X,g;C(M)(g),g;R	W,g;AB	EQ,g;s	ad;N	d,ab;A	g,d;Q	a8;ad:A	g,d;Q	a8

TEXT ·Fn12370(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;A$8,G;A$8990185,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),M;A	·_consts+304(SB),P;C(M)(P),P;N	P,a8
C	l1+12(FP),I
J$9,I,P;D	P,P;Y(M)(P),P;U	P,a0;D	I,P;C(M)(P),P;D	P,P;C(M)(P),S;J$1,S,S;C	S,(M)(P);a0:
C	l0+8(FP),G
J$9,G,P;D	P,P;Y(M)(P),P;N	P,a1;A	G,H;Q	a7;a1:J$8,G,P;D	P,P;Y(M)(P),P;R$10,P;k	a5;D	G,P;C(M)(P),P;J$24,P,S;D	S,S;C(M)(S),S;N	S,a2;J$17,P,G;D	G,G;Y(M)(G),G;J$8,P,H;U	G,a7;Q	a6;a2:
C	l3+20(FP),P
J$12,P,P;D	P,P;C(M)(P),P;J$4,P,P;D	P,P;C(M)(P),M;AE$31,M,$1,F;A$2,H
C	l2+16(FP),K
A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn12092(SB);C 40a,E
A	m+0(FP),M
C	40(M),M;U	M,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:
C E,r0+24(FP)
Z(c)
a5:A	G,H;a6:D	H,F;C(M)(F),F
C	l2+16(FP),K
D	K,K;C	F,(M)(K);a7:D	I,G;A(M)(G),G;J$8,I,I;D	I,I;C(M)(I),I;J$8,H,F;D	F,F;C	I,(M)(F);D	H,I;A	G,(M)(I);A	H,E
C E,r0+24(FP)
Z(c)
a8:A$28089048,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn12385(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;D	G,P;C	I,(M)(P);J$4,I,S;D	S,S;C(M)(S),X;J	G,X,X;J$8,X,W;D	W,W;Y(M)(W),W;R$12,W;k	a0;D	X,W;C(M)(W),X;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	P,96a;A	S,88a;J$8,I,W;D	W,W;C(M)(W),W;J	G,W,d;J$8,d,g;D	g,g;Y(M)(g),g;N	g,a1
C	I,l1+12(FP)
C	X,84a;A	G,I;A	W,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn12090(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),M
C	l0+8(FP),G
C	l1+12(FP),I
A	96a,P;A	88a,S;C	84a,X;A$28089048,d;a1:J$32,I,W;D	W,W;C(M)(W),W;J	G,W,H;J$8,H,W;D	W,W;Y(M)(W),g;N	g,a2;A$1,g;C	g,(M)(W);a2:A	I,F;A	G,K;A	X,G;A	d,I;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn12382(SB)
A	m+0(FP),E
C	40(E),M;N	M,a4;A	32(E),I;A	88a,H;C(I)(H),H
C	l0+8(FP),F
J	F,H,H;J$9,H,F;D	F,F;Y(I)(F),F;U	F,a3;D	H,H;C(I)(H),F;D	F,F;C(I)(F),K;T$1,K,M;C	M,(I)(F);R$1,K;k	a3;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),I;a3:A	96a,G;C(I)(G),G;J$56,G,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12389(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;D	G,P;A	P,96a;C	I,(M)(P);J$8,I,S;D	S,S;A	S,88a;J$32,I,X;D	X,X;A	X,80a;C(M)(X),W;J	G,W,W;J$8,W,d;D	d,d;Y(M)(d),d;C(M)(S),g;R$12,d;k	a0;D	W,d;C(M)(d),W;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
J$16,G,M;J	G,g,P;A	W,H;A	I,F;A	G,K;A	M,G;A	P,I;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn12390(SB)
A	m+0(FP),E
C	40(E),M;N	M,a2;A	32(E),I;A	88a,H;C(I)(H),H
C	l0+8(FP),F
J	F,H,H;J$9,H,K;D	K,K;Y(I)(K),K;U	K,a1;D	H,H;C(I)(H),K;D	K,K;C(I)(K),M;T$1,M,P;C	P,(I)(K);R$1,M;k	a1;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),I
C	l0+8(FP),F
a1:A	80a,H;C(I)(H),H;J	F,H,H;J$9,H,F;D	F,F;Y(I)(F),F;U	F,a4;D	H,H;C(I)(H),F;D	F,F;C(I)(F),K;T$1,K,M;C	M,(I)(F);R$1,K;k	a4;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	32(I),I;a4:A	96a,G;C(I)(G),G;J$56,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12485(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,76a;T$16,M,P;C	P,80(E);D	G,P;A	P,80a;C	I,(K)(P);J$8,I,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;J$40,G,S;D	S,S;C(K)(S),S;J$12,I,X;D	X,X;C(K)(X),K;J$4,G,G;T$4,M,H;J	K,S,F;A	P,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn12109(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;A	32(K),I;N	E,a3
C	l1+12(FP),H
J$4,H,H;D	H,H;C(I)(H),H
C	l0+8(FP),F
J	H,F,H;J$9,H,F;D	F,F;Y(I)(F),F;U	F,a2;D	H,H;C(I)(H),F;D	F,F;C(I)(F),M;T$1,M,P;C	P,(I)(F);R$1,M;k	a2;C(I)(H),G;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;U	H,a1;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	32(I),G;A	I,K;A	G,I;a2:A	80a,G;C(I)(G),G;Q	a4;a3:
C	l1+12(FP),H
J$4,H,F;D	F,F;C(I)(F),F
C	l0+8(FP),M
J	F,M,F;D	F,M;A(I)(M),M;J$8,F,F;D	F,F;C(I)(F),F;J$8,E,P;D	P,P;C	F,(I)(P);D	E,F;A	M,(I)(F);J$28,H,G;a4:C	76a,I;C	I,80(K);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12557(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a7;a0:
A	E,m+0(FP)
A	32(E),K;T$32,F,F;C	F,80(E);D	G,F;A	F,48a;C	I,(K)(F);J$8,I,M;D	M,M;J$4,I,P;D	P,P;C(K)(P),P;J	P,G,P;J$8,P,S;D	S,S;Y(K)(S),S;C(K)(M),M;R$8,S;s	a1;R$10,S;k	a3;D	P,P;C(K)(P),P;J$16,P,S;D	S,S;Y(K)(S),S;U	S,a2;R$8,S;k	a3;J$8,P,P;a1:D	P,P;C(K)(P),P;D	M,M;J$40,G,S;D	S,S;J$16,I,X;D	X,X;J$20,P,W;D	W,W;C(K)(W),W;J$44,W,W;D	W,W;C(K)(W),W;u	56(E),(d,g);C(K)(M),I;C(K)(S),M;C(K)(X),K;t	g,W;z	a6;J	W<<4,d,S;u(S),(S,y);A	Ty8(SB),G;t	G,S;k	a5;A(y),F;J	K,M,H;A	P,G;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),K;A	F,E;A	48a,F;Q	a3;a2:A E,8a;C G,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),K;A	I,E;A	48a,F;a3:C(K)(F),G;C	80(E),I;J$32,I,I;C	I,80(E);J$28,G,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	S,E;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn12665(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	G,K;A	K,64a;C	I,(F)(K);A	f,G;A$8449593,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),I
C	l1+12(FP),H
J$26,H,F;D	F,F;Y(I)(F),F;AG$6,F;k	a0
C	l0+8(FP),K
Q	a1;a0:J$8,H,F;D	F,F;C(I)(F),F
C	l0+8(FP),K
J	K,F,F;J$9,F,M;D	M,M;Y(I)(M),M;U	M,a1;D	F,F;C(I)(F),M;D	M,M;C(I)(M),P;T$1,P,S;C	S,(I)(M);R$1,P;k	a1;C(I)(F),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),I
C	l1+12(FP),H
C	l0+8(FP),K
a1:J$25,H,F;D	F,F;Y(I)(F),F;AG$6,F;s	a4;J$4,H,F;D	F,F;C(I)(F),F;J	K,F,F;J$9,F,M;D	M,M;Y(I)(M),M;U	M,a4;D	F,F;C(I)(F),M;D	M,M;C(I)(M),P;T$1,P,S;C	S,(I)(M);R$1,P;k	a4;C(I)(F),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	32(I),I
C	l1+12(FP),H
C	l0+8(FP),K
a4:J$12,H,G;D	G,G;C(I)(G),G;J	K,G,G;J$8,G,G;D	G,G;C	f,(I)(G);A	64a,G;C(I)(G),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12668(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	G,K;A	K,64a;C	I,(F)(K);A	f,G;A$8859304,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),I
C	l1+12(FP),H
J$26,H,F;D	F,F;Y(I)(F),F;AG$6,F;k	a0
C	l0+8(FP),K
Q	a1;a0:J$8,H,F;D	F,F;C(I)(F),F
C	l0+8(FP),K
J	K,F,F;J$9,F,M;D	M,M;Y(I)(M),M;U	M,a1;D	F,F;C(I)(F),M;D	M,M;C(I)(M),P;T$1,P,S;C	S,(I)(M);R$1,P;k	a1;C(I)(F),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),I
C	l1+12(FP),H
C	l0+8(FP),K
a1:J$25,H,F;D	F,F;Y(I)(F),F;AG$6,F;s	a4;J$4,H,F;D	F,F;C(I)(F),F;J	K,F,F;J$9,F,M;D	M,M;Y(I)(M),M;U	M,a4;D	F,F;C(I)(F),M;D	M,M;C(I)(M),P;T$1,P,S;C	S,(I)(M);R$1,P;k	a4;C(I)(F),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:A	32(I),I
C	l1+12(FP),H
C	l0+8(FP),K
a4:J$12,H,G;D	G,G;C(I)(G),G;J	K,G,G;J$8,G,G;D	G,G;C	f,(I)(G);A	64a,G;C(I)(G),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12740(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	G,K;A	K,80a;C	I,(F)(K);J$8,I,M;D	M,M;A	M,72a;C(F)(M),P;J	G,P,P;J$8,P,S;D	S,S;Y(F)(S),S;R$6,S;s	a1;R$8,S;k	a0;J$12,I,I;D	I,I;C(F)(I),I;D	P,H;C(F)(H),H;J$16,H,H;D	H,H;C(F)(H),H;J	G,I,I;D	I,I;C	H,(F)(I);Q	a2;a0:A	f,G;A$8849976,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F
C	l0+8(FP),G
A	80a,K;A	72a,M;Q	a2;a1:
C	I,l1+12(FP)
D	P,H;C(F)(H),G;J$4,I,H;D	H,H;C(F)(H),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn12035(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;A	32(H),F
C	l1+12(FP),I
J$12,I,I;D	I,I;C(F)(I),I
C	l0+8(FP),K
J	K,I,I;D	I,I;C	E,(F)(I);A	H,E;A	K,G;A	80a,K;A	72a,M;a2:C(F)(M),I;J	G,I,I;J$9,I,H;D	H,H;Y(F)(H),H;U	H,a5;D	I,I;C(F)(I),H;D	H,H;C(F)(H),M;T$1,M,P;C	P,(F)(H);R$1,M;k	a5;C(F)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	32(I),F;A	80a,K;a5:C(F)(K),G;J$28,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12742(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	G,K;A	K,64a;C	I,(F)(K);J$8,I,M;D	M,M;C(F)(M),M;J	G,M,M;Q	a1;a0:D	M,P;C(F)(P),P;J$8,P,M;a1:J$8,M,P;D	P,P;Y(F)(P),P;R$6,P;AQ	a3;R$8,P;s	a2;R$10,P;s	a0;Q	a5;a2:J$12,I,I;D	I,I;C(F)(I),I;D	M,H;C(F)(H),H;J$16,H,H;D	H,H;C(F)(H),H;J	G,I,G;D	G,G;C	H,(F)(G);Q	a8;a3:U	P,a4;k	a5
C	G,l0+8(FP)
C	I,l1+12(FP)
D	M,H;C(F)(H),G;J$4,I,H;D	H,H;C(F)(H),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn12035(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;A	32(H),F
C	l1+12(FP),G
J$12,G,G;D	G,G;C(F)(G),G
C	l0+8(FP),I
J	I,G,G;D	G,G;C	E,(F)(G);A	64a,K;Q	a8;a4:A E,8a;C G,16a;O ·gcasmFwdFn12086(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),F;A	·_consts+304(SB),K;C(F)(K),K;N	K,a9;a5:A	f,G;A$8849976,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	32(F),F;A	64a,K;a8:C(F)(K),G;J$28,G,E
C E,r0+16(FP)
Z(c)
a9:A	64a,G;C(F)(G),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn12750(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	G,K;C	I,(F)(K);J$8,G,K;D	K,K;C(F)(K),F;C	F,64a;A$8,G;A$8990128,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),H
C	l1+12(FP),F
J$4,F,K;D	K,K;C(H)(K),K
C	l0+8(FP),G
J	K,G,K;C	64a,I;N	I,a0;J$9,K,M;D	M,M;Y(H)(M),M;U	M,a1;D	K,K;C(H)(K),M;D	M,M;C(H)(M),P;T$1,P,S;C	S,(H)(M);R$1,P;k	a1;C(H)(K),G;A E,8a;C G,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2
C	l0+8(FP),G
C	64a,I;Q	a1;a0:C	K,68a;A E,8a;O ·gcasmFwdFn11437(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),H;D	E,F;A$111669149697,K;A	K,(H)(F);J$24,E,F;D	F,F;C	f,(H)(F);C	68a,F;J$8,F,K;D	K,K;C(H)(K),K;J$16,E,M;D	M,M;C	K,(H)(M);D	F,F;A(H)(F),F;J$8,E,K;D	K,K;A	F,(H)(K);C	64a,I;J$8,I,F;D	F,F;A$778,K;C	K,(H)(F);D	I,F;C	E,(H)(F);A	G,E
C	l0+8(FP),G
a1:A E,8a;V(G,I),16a;O ·gcasmFwdFn12748(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l0+8(FP),G
C	l1+12(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn12476(SB);C 24a,E
A	m+0(FP),H
C	40(H),H;U	H,a3;a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:
C E,r0+16(FP)
Z(c)

TEXT ·Fn12803(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$4,G,F;D	F,F;C(H)(F),F;J$12,I,K;D	K,K;C(H)(K),K;J$4,I,M;D	M,M;C(H)(M),M;J	M,G,M;J$8,M,P;D	P,P;J	K,F,F;C(H)(P),K;U	K,a4;AG$65280,K;k	a0;A	M,G;Q	a3;a0:r$255,K,G;R$10,G;k	a1;D	M,G;C(H)(G),G;J$17,G,K;D	K,K;Y(H)(K),K;J$8,G,G;U	K,a3;Q	a2;a1:A	M,G;a2:D	G,K;C(H)(K),K;D	K,K;C(H)(K),P;J$1,P,P;C	P,(H)(K);a3:D	G,K;A(H)(K),K;J$8,G,G;D	G,G;C(H)(G),G;J$8,F,M;D	M,M;C	G,(H)(M);D	F,G;A	K,(H)(G);Q	a5;a4:
A	E,m+0(FP)
C	F,44a;D	G,F;A	F,48a;C	I,(H)(F);A E,8a;C G,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),G;C	44a,H;J$8,H,H;D	H,H;A$1,F;C	F,(G)(H);A	48a,H;C(G)(H),I;a5:J$28,I,E
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn1284(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,G;D	G,G;C(H)(G),G;U	G,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a1
Z(c)
a0:
C	I,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),F
C	l1+12(FP),K
J$8,K,M;D	M,M;A$775,P;C	P,(F)(M);D	K,M;C	E,(F)(M);A	·_consts+80(SB),M;C(F)(M),M;U	M,a2;A	·_consts+88(SB),P;C(F)(P),P;AS$5,M,M;Q	a4;a1:
Z(c)
a2:
Z(c)
a3:T$32,M,M;J$32,P,P;a4:J$8,P,S;D	S,S;Y(F)(S),S;U	S,a6;D	P,S;C(F)(S),S;T$8,S,X;D	X,X;C(F)(X),X;U	X,a6;C	P,84a;C	M,80a;J$8,S,S;D	S,S;J$4,X,X;D	X,X;C(F)(X),H;J$4,H,X;D	X,X;Y(F)(X),X;D(F)(S),I;AJ$6,X,a5;D	H,S;C(F)(S),X;J$1,X,X;C	X,(F)(S);a5:A	G,E;A	K,G;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn11562(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F;A	E,G
C	l1+12(FP),K
C	80a,M;C	84a,P;a6:R$32,M;k	a3;Q	a2

TEXT ·Fn12941(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;D	G,F;C	I,(H)(F);J$8,G,F;D	F,F;J$4,I,K;D	K,K;C(H)(K),K;J	K,G,M;J$8,M,P;D	P,P;Y(H)(P),P;C(H)(F),F;N	P,a0
C	G,l0+8(FP)
C	F,52a;A	G,I;A	K,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn12090(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A	32(E),H
C	l0+8(FP),G
C	52a,F;A$28089048,M;a0:J$8,M,K;D	K,K;C(H)(K),K;AG$65280,K;k	a1;A	M,K;Q	a4;a1:r$255,K,K;R$10,K;k	a2;D	M,K;C(H)(K),K;J$17,K,M;D	M,M;Y(H)(M),M;J$8,K,K;U	M,a4;Q	a3;a2:A	M,K;a3:D	K,P;C(H)(P),P;D	P,P;C(H)(P),S;J$1,S,S;C	S,(H)(P);a4:D	K,M;A(H)(M),M;J$8,K,K;D	K,K;C(H)(K),K;J$96,F,P;D	P,P;C	K,(H)(P);J$88,F,K;D	K,K;A	M,(H)(K);J$32,G,K;D	K,K;C(H)(K),K;A	·_consts+680(SB),M;C	K,(H)(M);A	F,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13221(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5;A$1,E
C E,r0+16(FP)
Z(c)
a5:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn13236(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a3;J$16,G,K;D	K,K;C(F)(K),G;J$64,G,K;D	K,K;Y(F)(K),K;N	K,a0;J$48,G,K;D	K,K;C(F)(K),K;U	K,a0;J$136,G,K;D	K,K;C(F)(K),K;N	K,a0
C	I,l1+12(FP)
C	G,68a;A E,8a;C G,16a;O ·gcasmFwdFn13228(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),F;C	68a,K;J$204,K,M;D	M,M;Y(F)(M),P;AT$4,P,P;q	P,(F)(M);A	K,G
C	l1+12(FP),I
a0:A	·_consts+304(SB),K;C(F)(K),K;N	K,a1;J$96,G,K;D	K,K;Y(F)(K),M;U	M,a2;J$88,G,E;D	E,E;C(F)(E),E;J$92,G,G;D	G,G;C(F)(G),G;C(F)(K),H;J$8,I,K;D	K,K;C	H,(F)(K);J$4,I,K;D	K,K;C	G,(F)(K);D	I,G;C	E,(F)(G);AG$65280,H;s	a1;D	E,E;C(F)(E),G;J$1,G,G;C	G,(F)(E);a1:
Z(c)
a2:A	f,G;A$9054217,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a4
Z(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn13246(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$48,G,H;D	H,H;C(I)(H),G;J$64,G,H;D	H,H;Y(I)(H),H;N	H,a0;J$48,G,H;D	H,H;C(I)(H),H;U	H,a0;J$136,G,H;D	H,H;C(I)(H),H;N	H,a0;C	G,68a;A E,8a;C G,16a;O ·gcasmFwdFn13228(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I;C	68a,G;J$204,G,H;D	H,H;Y(I)(H),F;AT$4,F,F;q	F,(I)(H);a0:J$136,G,H;D	H,H;C(I)(H),H;U	H,a2;J$148,G,F;D	F,F;C(I)(F),K;U	K,a6;Q	a3;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:J$56,G,E
C E,r0+16(FP)
Z(c)
a3:J$48,K,H;D	H,H;C(I)(H),I;U	I,a4;A	K,G;Q	a2;a4:A E,8a;C G,16a;O ·gcasmFwdFn13227(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;N	I,a1;A	E,G;Q	a2;a5:A	K,H;a6:J$136,H,K;D	K,K;C(I)(K),K;N	K,a5;J$148,H,K;D	K,K;C(I)(K),M;U	M,a7;J$148,M,M;D	M,M;C	f,(I)(M);C	f,(I)(K);a7:C	G,(I)(K);C	H,(I)(F);A	H,K;Q	a3

TEXT ·Fn13372(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;C	80(E),H;C	H,100a;T$16,H,F;C	F,108a;C	F,80(E);A	·_consts+792(SB),K;C(I)(K),K;N	K,a0;A E,8a;O ·gcasmFwdFn11440(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),K;A	·_consts+792(SB),M;C	E,(K)(M);A	f,I;A$9841,H;A	f,F;A	E,K;A	G,E;A	K,G;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),I;A	·_consts+792(SB),G;C(I)(G),K
C	l0+8(FP),G
C	100a,H;C	108a,F;a0:J$8,K,M;D	M,M;Y(I)(M),M;D	G,P;AJ$2,M,a1;J$16,K,M;D	M,M;C(I)(M),M;J$12,K,K;D	K,K;C(I)(K),K;AT	K,G,K;J	K<<2,M,K;D	K,K;C(I)(K),K;AD$1,K;k	a7;A	f,K;Q	a4;a1:J$20,K,M;D	M,M;D(I)(M),M;t	M,P;z	a2;J$16,K,K;D	K,K;C(I)(K),K;J	G<<4,K,K;J$8,K,M;D	M,M;Y(I)(M),M;N	M,a4;a2:A	f,K;Q	a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:U	K,a5;D	K,G;C(I)(G),G;Q	a6;a5:A	P,112a;A E,8a;O ·gcasmFwdFn11440(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;C	E,104a;A	f,I;A$9842,H;A	f,F;A	E,K;A	G,E;A	K,G;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F;A	·_consts+792(SB),K;C(F)(K),G;C	100a,K;T$8,K,K;D	K,K;A$13,M;C	M,(F)(K);C	108a,H;D	H,K;C	104a,M;C	M,(F)(K);A	112a,I;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn13300(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),G
C	l0+8(FP),I
J$16,I,I;D	I,I;C(G)(I),H;AT$524288,H,H;C	H,(G)(I);A	F,E;C	100a,H;C	104a,G;a6:C	H,80(E);A	G,E
C E,r0+16(FP)
Z(c)
a7:J	M,K,K;J$16,K,S;D	S,S;A(I)(S),S;t	S,P;k	a8;J$24,K,S;D	S,S;C(I)(S),S;U	S,a4;a8:J$12,K,K;D	K,K;C(I)(K),K;AD$1,K;k	a7;A	f,K;Q	a4

TEXT ·Fn13670(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),K;C	96(E),M;T	M,K,M;R$65536,M;AP	a0;O Hp5(SB);Q	af;a0:A	32(E),M;T$32,K,K;C	K,80(E);J$8,I,K;D	K,K;Y(M)(K),K;R$3,K;z	a1;A$3,I;Q	ab;a1:k	a2;A$2,I;Q	ab;a2:R$10,K;k	a5;D	I,K;C(M)(K),K;J$16,K,P;D	P,P;Y(M)(P),P;R$3,P;z	a3;A$3,I;Q	ab;a3:k	a4;A$2,I;Q	ab;a4:J$8,K,I;Q	a6;a5:A	K,P;a6:
A	E,m+0(FP)
C	G,l0+8(FP)
R$8,P;k	a8;D	I,K;C(M)(K),K;J$20,K,K;D	K,K;C(M)(K),K;J$92,K,K;D	K,K;C(M)(K),K;U	K,a8;u	56(E),(M,P);t	P,K;z	ae;J	K<<4,M,K;u(K),(K,y);A	Ty7(SB),M;t	M,K;k	ad;C	I,68a;A(y),K;A	I,H;A	f,F;A	G,I;A$14,G;O(K)
A	m+0(FP),K
C	40(K),M;N	M,a9;N	E,a7;A	K,E;Q	ac;a7:A	K,E;C	68a,I;a8:A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn13668(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,aa;a9:A	f,E
C E,r0+16(FP)
Z(c)
aa:A	32(I),M;R$0,E;A$2,G;A$3,H;v	NE,G,H,G;A	I,E;A	G,I
C	l0+8(FP),G
ab:J$8,G,G;D	G,G;C	I,(M)(G);ac:C	80(E),G;J$32,G,G;C	G,80(E);A	f,E
C E,r0+16(FP)
Z(c)
ad:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn13999(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;A	·_consts+800(SB),F;C(H)(F),H;AH$31,H,a0
C	I,l1+12(FP)
u	120(E),(I,H);A	688(I),I;A	E,G;A	H,E;O(I)
A	m+0(FP),G
A	32(G),I;A	·_consts+800(SB),H;C	E,(I)(H)
C	l1+12(FP),I
A	E,H;A	G,E;a0:u	120(E),(F,K);A	32(F),F;BIC	H,I,H;r$4095,H,I;A	E,G;A	K,E;O(F)
A	m+0(FP),E
C	80(E),H;C	H,88a;T$16,H,F;C	F,80(E);T$4,H,I
C	l0+8(FP),G
A$28254700,H;A$28254704,F;A$1,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),G
A	32(G),H;AD$1,E;k	a1;A	·_consts+168(SB),F;A$44,K;C	K,(H)(F);A$-1,E;Q	a3;a1:C	E,100a;A	·_consts+808(SB),I;C(H)(I),I;C	I,96a;A	G,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),G
u	104(G),(I,H);A	192(I),I;A	E,F;A	H,E;C	96a,H;A	I,K;C	100a,I;O(K);r$65535,E,I;U	I,a2
A	m+0(FP),G
A	32(G),H;A	·_consts+168(SB),F;C	I,(H)(F);A$-1,E;Q	a3;a2:
A	m+0(FP),G
A	f,E;a3:C	E,92a;C	88a,H;C	H,80(G);u	120(G),(H,E);A	32(H),H;A$-1,I;O(H);C	92a,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn14069(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
A	32(E),F;AJ$31,G,a0;A	·_consts+816(SB),K;C(F)(K),K;R	K,G;Aa	a1;a0:AH$31,G,a3;A$-1,E
C E,r0+24(FP)
Z(c)
a1:A	·_consts+824(SB),K;C(F)(K),K;U	K,a3;AS$2,G,M;J	M<<2,M,M;J	M,K,K;D	K,M;C(F)(M),M;AJ$31,M,a2;A	M,G;Q	a3;a2:J$8,K,K;D	K,K;Y(F)(K),K;R$1,K;s	a8;a3:AH$63,I,a4;A$28,E;Q	a5;a4:
A	E,m+0(FP)
u	104(E),(F,K);A	104(F),F;A	I,H;A	G,I;A	E,G;A	K,E;O(F);r$65535,E,F;U	F,a6
A	m+0(FP),G
A	32(G),G;A	F,E;A	G,F;a5:A	·_consts+168(SB),G;C	E,(F)(G);A$-1,E;Q	a7;a6:A	f,E;a7:
C E,r0+24(FP)
Z(c)
a8:A	·_consts+168(SB),G;A$8,I;C	I,(F)(G);A$-1,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn14073(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;A$8511363,G;A$67108864,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn14064(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AH$31,E,a0;A$-1,E;Q	ae;a0:C	E,96a;A	F,E;A$8511363,G;A$67108864,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn14064(SB);C 32a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;AJ$31,E,a2;C	E,92a;A	32(G),F;A	·_consts+832(SB),K;C(F)(K),K;C	96a,I;R	K,I;AP	a1;A	·_consts+840(SB),K;C(F)(K),K;Q	a8;a1:R$0,K;A$64,H;v	NE,K,H,H;Q	a5;a2:A	G,E;C	96a,G;A E,8a;C G,16a;O ·gcasmFwdFn37744(SB);C 24a,E;A$-1,E
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:J	H,H,H;a5:R	H,I;AP	a4;C	H,88a;A	·_consts+840(SB),K;C(F)(K),F;AS$2,H,H;J	H<<1,H,I;A	G,E;A	F,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),G
A	32(G),H;N	E,a6;C	92a,E;C	96a,I;A$12884901888,P;A$1,S;A$6,X;A	H,F;A	f,H;Q	a9;a6:A	·_consts+832(SB),F;C(H)(F),F;C	88a,K;T	F,K,M;AS$2,M,M;J	M<<1,M,M;U	M,a7;C	E,80a;A	H,104a;AS$2,F,F;J	F<<1,F,F;J	F,E,F;A	G,E;A	F,G;A	f,I;A	M,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	80a,E
A	m+0(FP),G
A	104a,H;C	88a,K;a7:A	·_consts+832(SB),F;C	K,(H)(F);A	·_consts+840(SB),F;C	E,(H)(F);C	96a,I;A	H,F;A	E,K;C	92a,E;a8:AS$2,I,M;J	M<<1,M,M;J	M,K,K;D	K,M;A$12884901888,P;A	P,(F)(M);J$8,K,S;D	S,S;A$6,X;C	X,(F)(S);J$2,K,K;D	K,K;A$1,S;q	S,(F)(K);q	S,(F)(M);A$1,H;a9:U	H,ab;A	·_consts+832(SB),K;C(F)(K),K;R	K,E;Aa	aa;R$0,K;A$64,H;v	NE,K,H,H;Q	ah;aa:A	·_consts+840(SB),K;C(F)(K),K;Q	ac;ab:A	G,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),E
C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;A	·_consts+168(SB),H;A$48,F;C	F,(I)(H);A$-1,E
C E,r0+16(FP)
Z(c)
ac:AS$2,E,M;J	M<<1,M,M;J	M,K,K;D	K,M;A	P,(F)(M);J$8,K,P;D	P,P;C	X,(F)(P);J$2,K,K;D	K,K;q	S,(F)(K);q	S,(F)(M);A$1,H;ad:U	H,ab;u	120(G),(F,K);A	336(F),F;A	E,H;A	K,E;O(F);N	E,af
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),I
J$4,I,H;D	H,H;C	92a,F;C	F,(G)(H);D	I,I;C	96a,H;C	H,(G)(I);A	f,E;ae:
C E,r0+16(FP)
Z(c)
af:C	E,100a
A	m+0(FP),E
C	96a,G;A E,8a;C G,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),E
C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;A	·_consts+168(SB),H;C	100a,F;C	F,(I)(H);A$-1,E
C E,r0+16(FP)
Z(c)
ag:J	H,H,H;ah:R	H,E;AP	ag;C	H,84a;A	·_consts+840(SB),K;C(F)(K),F;AS$2,H,H;J	H<<1,H,I;A	G,E;A	F,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E;N	E,ai;C	92a,E
A	m+0(FP),G
C	96a,I;A	f,H;Q	ad;ai:
A	m+0(FP),G
A	32(G),F;A	·_consts+832(SB),K;C(F)(K),K;C	84a,M;T	K,M,P;AS$2,P,P;J	P<<1,P,H;U	H,aj;C	E,76a;A	F,112a;AS$2,K,F;J	F<<1,F,F;J	F,E,F;A	G,E;A	F,G;A	f,I;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	76a,E
A	m+0(FP),G
A	112a,F;C	84a,M;aj:A	·_consts+832(SB),W;C	M,(F)(W);A	·_consts+840(SB),M;C	E,(F)(M);C	96a,I;A$12884901888,P;A$1,S;A$6,X;A	E,K;C	92a,E;Q	ac

TEXT ·Fn14328(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;C	80(E),H;C	H,72a;T$32,H,H;C	H,68a;C	H,80(E);J$16,G,H;D	H,H;A	H,80a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn13602(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),F;A	80a,K;C(F)(K),M;J$24,E,P;D	P,P;C	f,(F)(P);J$24,M,P;D	P,P;C(F)(P),P;U	P,a7;J$19,M,S;D	S,S;Y(F)(S),S;AH$1,S,a0;J$216,M,S;D	S,S;C(F)(S),S;N	S,a1;a0:J$32,M,S;Q	a2;a1:A	·_consts+136(SB),X;C(F)(X),X;J	S,X,X;D	X,X;C(F)(X),S;a2:D	S,S;C(F)(S),S;D	M,M;Y(F)(M),M;J$32,E,X;J	P<<4,S,W;R$1,M;k	ak;r$3,P,M;N	M,ai;Q	a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:T$1,P,M;r$268435455,M,M;R$3,M;AW	a7;Q	a6;a5:J$64,X,X;A	M,S;a6:J$8,S,M;D	M,M;A(F)(M),M;J$8,X,P;D	P,P;A	M,(F)(P);D	S,M;A(F)(M),M;D	X,P;A	M,(F)(P);J$24,S,M;D	M,M;A(F)(M),M;J$24,X,P;D	P,P;A	M,(F)(P);J$16,S,M;D	M,M;A(F)(M),M;J$16,X,P;D	P,P;A	M,(F)(P);J$40,S,M;D	M,M;A(F)(M),M;J$40,X,P;D	P,P;A	M,(F)(P);J$32,S,M;D	M,M;A(F)(M),M;J$32,X,P;D	P,P;A	M,(F)(P);J$48,S,M;D	M,M;A(F)(M),M;J$48,X,P;D	P,P;A	M,(F)(P);J$56,S,M;D	M,M;A(F)(M),M;J$56,X,P;D	P,P;A	M,(F)(P);J$64,S,M;R	M,W;k	a5;a7:C	E,64a;A	·_consts+848(SB),M;C(F)(M),M;U	M,aa
C	l0+8(FP),P
J$8,P,S;D	S,S;D(F)(S),S;J$8,M,X;D	X,X;Y(F)(X),X;A	S,W;AJ$2,X,a8;J$16,M,X;D	X,X;C(F)(X),X;J$12,M,M;D	M,M;C(F)(M),M;AT	S,M,M;J	M<<2,X,M;D	M,M;C(F)(M),M;AD$1,M;k	ae;A	f,M;Q	ad;a8:J$20,M,X;D	X,X;D(F)(X),X;t	W,X;AZ	a9;J$16,M,M;D	M,M;C(F)(M),M;J	S<<4,M,M;J$8,M,S;D	S,S;Y(F)(S),S;N	S,ad;a9:A	f,G;Q	ac;aa:C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),K;C	68a,H;D	H,M;J$20,K,K;C	K,(F)(M);A	I,E;A	f,G;A$9037217,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;ab:C	72a,G;C	G,80(F);C	64a,E
C E,r0+16(FP)
Z(c)
ac:U	G,aa;D	G,H;A(F)(H),H;C	72a,K;T$8,K,M;D	M,M;A	f,(F)(M);T$8,K,G;C	G,76a;A	I,E;A	H,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn14317(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;C	72a,F;T$24,F,H;A$-1,G;C	76a,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn14307(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;U	E,ab;A	32(F),H;C	72a,K;T$24,K,K;D	K,K;A(H)(K),I;A	F,E;C	64a,G;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn14324(SB);C 32a,E
A	m+0(FP),E
C	40(E),H;N	H,a3;C	64a,G
C	l0+8(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),H
C	40(H),F;N	F,a3;A	H,F;Q	ab;ad:A	M,G;Q	ac;ae:J	X,M,M;J$16,M,S;D	S,S;A(F)(S),S;t	S,W;k	af;J$24,M,S;D	S,S;C(F)(S),S;U	S,ag;af:J$12,M,M;D	M,M;C(F)(M),M;AD$1,M;k	ae;A	f,M;Q	ad;ag:A	M,G;Q	ac;ah:T$1,M,M;ai:J$8,S,d;D	d,d;A(F)(d),d;J$8,X,g;D	g,g;A	d,(F)(g);D	S,d;A(F)(d),d;D	X,g;A	d,(F)(g);J$16,X,X;J$16,S,S;R$1,M;k	ah;Q	a4;aj:J$16,X,X;A	M,S;ak:J$4,S,M;D	M,M;C(F)(M),M;D	S,P;C(F)(P),P;J$8,S,d;D	d,d;C(F)(d),d;J$8,X,g;D	g,g;C	d,(F)(g);J$4,X,g;D	g,g;C	M,(F)(g);D	X,M;C	P,(F)(M);AG$65280,d;s	al;D	P,M;C(F)(M),P;J$1,P,P;C	P,(F)(M);al:J$12,S,M;D	M,M;C(F)(M),M;J$12,X,P;D	P,P;C	M,(F)(P);J$16,S,M;R	M,W;k	aj;Q	a7

TEXT ·Fn14334(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	I,K;C(F)(K),K;J$16,K,K;D	K,K;C(F)(K),K;C	K,108a;J$4,K,K;D	K,K;C(F)(K),K;J$16,K,M;D	M,M;C(F)(M),H;J$20,K,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn14319(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a1
C	l1+12(FP),G
A	f,I;A	f,H;A	f,F;A	f,K;A	f,M;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn11607(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a1;A	32(P),F;A	·_consts+480(SB),K;C(F)(K),K;C	108a,M;R	M,K;s	a2;J$16,K,S;D	S,S;Y(F)(S),S;AH$0,S,a7;J$312,M,S;D	S,S;C(F)(S),S;U	S,a0;J$328,M,M;D	M,M;C(F)(M),M;T$1,S,S;Q	aa;a0:A	f,S;Q	a8;a1:
Z(c)
a2:AT$2,E,E;a3:C	E,100a
C	l0+8(FP),G
D	G,K;A	K,112a;C(F)(K),M;N	M,a4;A$1,S;Q	a5;a4:J$16,M,S;D	S,S;C(F)(S),S;J$1,S,S;J$4,G,X;D	X,X;C(F)(X),X;R	S,X;AI	a6;a5:C	S,104a;A	P,E;A	S,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13743(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),F;A	112a,E;C(F)(E),M;A	E,K;C	104a,S;C	100a,E;a6:J	M,S,G;J$19,G,G;D	G,G;q	E,(F)(G);C(F)(K),E;J$16,E,E;D	E,E;C	S,(F)(E)
Z(c)
a7:J$8,M,M;D	M,M;C(F)(M),M;R	K,M;AB	EQ,S;s	a8;N	M,a7;a8:U	S,a3;Q	a2;a9:J$4,M,M;T$1,S,S;aa:D	M,X;C(F)(X),X;R	K,X;AB	EQ,X;s	ab;N	S,a9;A	X,S;Q	a8;ab:A	X,S;Q	a8

TEXT ·Fn14349(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;C	F,80a;T$32,F,K;C	K,80(E);J$4,G,K;D	K,K;C(H)(K),K;C	K,84a;T$8,F,M;D	M,M;A	f,(H)(M);D	K,K;A	K,96a;A(H)(K),I;T$8,F,G;C	G,92a;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn14317(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),K;C	84a,M;J$20,M,P;D	P,P;C(K)(P),S;U	S,a0;J$24,M,X;D	X,X;C(K)(X),X;J$24,S,W;D	W,W;C	X,(K)(W);Q	a1;a0:J$24,M,X;D	X,X;A	·_consts+856(SB),W;C(K)(W),d;C(K)(X),X;R	M,d;k	a1;C	X,(K)(W);a1:U	X,a2;J$20,X,X;D	X,X;C	S,(K)(X);a2:A	f,(K)(P);C	80a,K;T$24,K,F;C	F,88a
C	l0+8(FP),G
A$-6,I;C	92a,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn14347(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a3;C	E,76a;A	K,E;C	88a,G;A E,8a;C G,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),H;A	96a,F;A(H)(F),I;u	120(G),(H,E);A	272(H),H;O(H)
A	m+0(FP),E
C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),H
C	40(H),F;U	F,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:C	80a,G;C	G,80(H);C	76a,G;T$1,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn1438(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;N	G,a0;A	f,F;Q	a2;a0:A	32(E),F;D	G,K;C(F)(K),K;N	K,a1;A	f,F;Q	a2;a1:D	K,K;C(F)(K),F;a2:
A	E,m+0(FP)
N	F,a3;A$11,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5;A$-1,E
C E,r0+24(FP)
Z(c)
a3:
C	I,l1+12(FP)
A	F,G;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15439(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;U	E,a7;C	E,68a;A	E,G;A	H,E;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;r$-8,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),F;J$16,E,K;D	K,K;C	76a,H;C	H,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	H,a4;C	E,72a;A	F,80a;J$20,E,G;A	I,E;C	68a,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	72a,E
A	m+0(FP),I
C	76a,H;A	80a,F;a4:
C	l1+12(FP),K
D	K,M;C	E,(F)(M);J	H,E,H;J$20,H,H;D	H,H;q	f,(F)(H);J$8,K,H;D	H,H;A$262,K;C	K,(F)(H);A	·_consts+96(SB),H;C(F)(H),H;u	56(I),(F,K);t	K,H;z	a9;J	H<<4,F,H;u(H),(E,y);A	Ty4(SB),G;t	G,E;k	a8;A(y),H;A	I,E;C	68a,G;O(H)
A	m+0(FP),I
C	40(I),I;U	I,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	32(H),G
C	l1+12(FP),I
J$8,I,H;D	H,H;A$6,F;C	F,(G)(H);A	·_consts+104(SB),H;C(G)(H),H;D	I,I;C	H,(G)(I);A	f,E
C E,r0+24(FP)
Z(c)
a8:A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AN$0

TEXT ·Fn14528(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;A$27832384,P;Q	a1;a0:J$256,P,P;a1:T$96,P,S;D	S,X;C(M)(X),X;R	X,H;s	a2;T$64,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;T$32,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;D	P,S;C(M)(S),S;R	S,H;s	a3;J$32,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;J$64,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;J$96,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;J$128,P,S;D	S,X;C(M)(X),X;R	X,H;s	a4;J$160,P,S;A$27837152,X;R	X,S;AW	a0;A	f,S;Q	a4;a2:A	S,P;a3:A	P,S;a4:
A	E,m+0(FP)
C	G,l0+8(FP)
C	S,76a;D	S,H;C(M)(H),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn14731(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;C	E,72a
C	l4+24(FP),M
R$0,M;A$628,M;A$627,P;v	NE,M,P,M
C	l3+20(FP),P
R$0,P;A$617,P;v	NE,P,M,F
C	l0+8(FP),G
C	l1+12(FP),I
A	f,K;A	E,M;A	H,E;A	M,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),E
C	40(E),M;N	M,a5;A	32(E),H;A	·_consts+864(SB),F
C	l0+8(FP),K
J	K,F,F;D	F,F;C(H)(F),G;C	72a,F;J$32,F,M;D	M,M;D	G,P;C(H)(P),P;J$8,P,P;D	P,P;C(H)(P),P;u	56(E),(S,X);C(H)(M),I;t	X,P;z	ac;J	P<<4,S,H;u(H),(H,y);A	Ty9(SB),M;t	M,H;k	ab;A(y),H;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a5;A	32(E),H;A	·_consts+864(SB),F
C	l0+8(FP),K
J	K,F,F;D	F,F;C(H)(F),G;D	G,F;C(H)(F),F;J$8,F,F;D	F,F;C(H)(F),H;u	56(E),(F,M);t	M,H;z	aa;J	H<<4,F,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	a9;A(y),H;C	72a,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a5;A	32(E),H
C	l1+12(FP),F
J$60,F,K;D	K,K;A$1,M;C	M,(H)(K);J$44,F,K;D	K,K;A$5,M;C	M,(H)(K);J$28,F,K;D	K,K;C(H)(K),M;C	76a,P;C	P,(H)(K);J$24,F,K;D	K,K;C	M,(H)(K);A	·_consts+864(SB),K
C	l0+8(FP),M
J	M,K,K;D	K,K;C(H)(K),G;J$32,F,F;D	F,F;D	G,K;C(H)(K),K;J$8,K,K;D	K,K;C(H)(K),K;u	56(E),(S,X);C(H)(F),I;t	X,K;z	a8;J	K<<4,S,H;u(H),(H,y);A	Ty9(SB),K;t	K,H;k	a7;A	F,80a;A(y),H;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a5;A	32(E),H;A	·_consts+864(SB),F
C	l0+8(FP),K
J	K,F,F;D	F,F;C(H)(F),G;C	76a,F;J$4,F,F;D	F,F;C(H)(F),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn14437(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a6;a5:
Z(c)
a6:A	32(H),G;A	80a,I;C	E,(G)(I)
Z(c)
a7:A	H,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	H,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);AN$0

TEXT ·Fn14683(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a0;T$32,H,H;C	H,80(E);U	I,a2
A	E,m+0(FP)
C	G,l0+8(FP)
Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a3:A	H,I;a4:C	I,64a;J$28,I,H;D	H,H;C(K)(H),F;U	F,ac;D	F,F;C(K)(F),F;R$49,F;k	a5;A$33,F;Q	a6;a5:R$8,F;k	ac;A$102,F;a6:A$27832384,M;Q	a8;a7:J$256,M,M;a8:T$96,M,P;D	P,S;C(K)(S),S;R	S,F;s	a9;T$64,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;T$32,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;D	M,P;C(K)(P),P;R	P,F;s	aa;J$32,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;J$64,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;J$96,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;J$128,M,P;D	P,S;C(K)(S),S;R	S,F;s	ab;J$160,M,P;A$27837152,S;R	S,P;AW	a7;A	f,P;Q	ab;a9:A	P,M;aa:A	M,P;ab:A	·_consts+864(SB),F;J	G,F,F;D	F,F;C(K)(F),F;J$32,I,M;D	M,M;D	F,S;C(K)(S),S;J$8,S,S;D	S,S;C(K)(S),S;u	56(E),(X,W);C(K)(M),K;t	W,S;z	ag;J	S<<4,X,S;u(S),(S,y);A	Ty9(SB),X;t	X,S;k	af;A	H,80a;A	M,72a;C	P,68a;A(y),H;A	F,G;A	K,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,ae;A	32(E),H;A	·_consts+864(SB),F
C	l0+8(FP),K
J	K,F,F;D	F,F;C(H)(F),G;C	68a,F;J$4,F,F;D	F,F;C(H)(F),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn14437(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ae;A	32(H),K;A	80a,F;C	68a,M;C	M,(K)(F);A	72a,F;C	E,(K)(F);A	H,E
C	l0+8(FP),G
C	64a,I;ac:J$12,I,H;D	H,H;C(K)(H),H;U	H,ad;A	H,I;A E,8a;V(G,I),16a;O ·Fn14683(SB)
A	m+0(FP),E
C	40(E),H;N	H,ae;A	32(E),K
C	l0+8(FP),G
C	64a,I;ad:J$8,I,H;D	H,H;C(K)(H),H;N	H,a3;Q	a2;ae:
Z(c)
af:A	S,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);ag:O	Tbnd(SB);AN$0

TEXT ·Fn14686(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a0;T$32,H,H;C	H,80(E);U	I,a2
A	E,m+0(FP)
C	G,l0+8(FP)
J$68,G,H;D	H,H;C(K)(H),H;C	H,64a;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a3:A	32(H),K
C	l0+8(FP),G
C	64a,H;A	E,I
A	m+0(FP),E
a4:J$44,I,F;D	F,F;C(K)(F),F;R$9,F;k	a7;J$84,H,F;D	F,F;C(K)(F),F;J$36,I,M;D	M,M;C(K)(M),M;J	F,M,F;N	F,a5;A$-1,S;Q	ab;a5:D	F,M;Y(K)(M),M;A	·_consts+872(SB),P;Y(K)(P),P;R	M,P;k	a6;J$1,F,P;A$8866694,S;A$2,X;Q	ar;a6:A$2,S;Q	a9;a7:J$12,I,F;D	F,F;C(K)(F),F;U	F,a8;C	I,68a;A	F,I;A E,8a;V(G,I),16a;O ·Fn14686(SB)
A	m+0(FP),E
C	40(E),H;N	H,af;A	32(E),K
C	l0+8(FP),G
C	68a,I;C	64a,H;a8:J$8,I,F;D	F,F;C(K)(F),F;U	F,a2;A	F,I;Q	a4;a9:N	S,aa;A	f,S;Q	ab;aa:q	P,P;q	M,M;R	P,M;A$1,M;A$-1,P;v	GT,M,P,S;ab:N	S,ae;U	F,ad;D	F,M;Y(K)(M),M;A	·_consts+880(SB),P;Y(K)(P),P;R	M,P;k	ac;J$1,F,F;A$8792071,P;A$7,S;Q	an;ac:A$7,F;Q	aj;ad:A$-1,F;Q	ah;ae:A E,8a;V(G,I),16a;O ·gcasmFwdFn14530(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,af;N	E,a3;Q	ag;af:
Z(c)
ag:A	H,E;Q	a2;ah:U	F,ae;A E,8a;V(G,I),16a;O ·gcasmFwdFn14687(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,af;U	E,ai;A	32(H),K
C	l0+8(FP),G
C	64a,H;A	E,I
A	m+0(FP),E
Q	a4;ai:A	H,E;Q	a2;aj:N	F,ak;A	f,F;Q	ah;ak:q	P,F;q	M,K;R	F,K;A$1,F;A$-1,K;v	GT,F,K,M;al:A	M,F;Q	ah;am:J$1,F,F;J$1,P,P;A	X,M;an:U	M,ap;U	S,ao;D	P,M;Y(K)(M),M;D	F,X;Y(K)(X),X;T$1,S,S;R	M,X;s	am;A	S,F;A	M,P;A	X,M;Q	aj;ao:A$1,F;A$-1,K;A	f,M;Q	al;ap:A$1,F;A$-1,K;A	f,M;Q	al;aq:J$1,P,P;J$1,S,S;A	W,M;ar:U	M,at;U	X,as;D	S,M;Y(K)(M),M;D	P,W;Y(K)(W),W;T$1,X,X;R	M,W;s	aq;A	X,S;A	M,P;A	W,M;Q	a9;as:A$1,M;A$-1,P;A	f,S;Q	ab;at:A$1,M;A$-1,P;A	f,S;Q	ab

TEXT ·Fn14690(SB),$176-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;U	G,a2;J$12,G,F;D	F,F;C(H)(F),F;U	F,a2;a0:J$28,F,K;D	K,K;C(H)(K),K;U	K,a1;D	K,K;C(H)(K),K;R$48,K;s	a3;a1:J$8,F,F;D	F,F;C(H)(F),F;N	F,a0;a2:A	f,F;a3:
A	E,m+0(FP)
U	F,a6;J$20,F,F;D	F,F;C(H)(F),F;U	F,a4
C	G,l0+8(FP)
Q	bi;a4:A	f,I;a5:N	I,a7;a6:U	G,ab;J$12,G,I;D	I,I;C(H)(I),I;U	I,ab;Q	a8;a7:A$1,E
C E,r0+16(FP)
Z(c)
a8:J$28,I,F;D	F,F;C(H)(F),F;U	F,a9;D	F,F;C(H)(F),F;R$48,F;s	aa;a9:J$8,I,I;D	I,I;C(H)(I),I;N	I,a8;Q	ab;aa:J$12,I,I;D	I,I;C(H)(I),I;N	I,bf;ab:A	f,G;ac:U	G,ad;J$12,G,I;D	I,I;C(H)(I),I;U	I,ad;Q	ae;ad:A	f,E
C E,r0+16(FP)
Z(c)
ae:J$28,I,F;D	F,F;C(H)(F),F;U	F,b0;D	F,F;C(H)(F),F;R$68,F;k	b0;J$20,I,F;D	F,F;C(H)(F),K;N	K,bc;af:A	f,G;ag:U	G,b0;J$24,G,K;D	K,K;C(H)(K),K;U	K,b0;C	I,104a;A	F,160a;C	K,96a;D	K,I;q(H)(I),G;C	G,152a;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,136a
A	m+0(FP),E
A	32(E),I;A	·_consts+888(SB),H;q(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	136a,F;R	F,E;k	ah;C	152a,E;A$8642778,G;C	96a,F;Q	ba;ah:C	96a,E;A$8642778,G;ai:D	E,F;q(H)(F),F;D	G,K;q(H)(K),K;R	F,K;A$1,E;A$-1,F;v	LT,E,F,F;aj:U	F,ak;A	I,E;C	104a,I;Q	b0;ak:A	160a,F;C(H)(F),F;N	F,b6;al:A	f,G;am:N	G,an;A	I,E;C	104a,I;Q	b0;an:J$24,G,F;D	F,F;C(H)(F),F;N	F,ao;A	I,E;C	104a,I;Q	b0;ao:C	F,108a;D	F,K;Y(H)(K),K;N	K,ap;A	f,G;Q	aq;ap:J$1,F,G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;J$1,E,F;A$1,E;A	F,G;C	108a,F;aq:A	·_consts+896(SB),K;Y(H)(K),K;N	K,ar;A	f,K;Q	as;ar:C	G,84a;A	I,E;A$8504968,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;J$1,E,F;A$1,E;C	84a,G;A	F,K;C	108a,F;as:T	K,G,M;AH$31,M,at;A	f,G;Q	az;at:C	K,92a;C	M,120a;J$1,F,P;A	f,E;Q	av;au:C	80a,M;J$1,M,P;A	F,E;C	108a,F;av:C	E,76a;C	P,80a;J	F,E,F;C	F,88a;D	F,F;q(H)(F),G;C	G,116a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,128a
A	m+0(FP),E
A	32(E),I;A	·_consts+896(SB),H;q(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	128a,F;R	F,E;k	aw;C	116a,E;A$8504968,G;C	80a,F;C	92a,K;Q	b3;aw:C	92a,E;ax:U	E,ay;C	76a,F;J$1,F,F;C	120a,K;J$1,K,M;R	F,M;k	au;A$1,E;A	f,G;Q	az;ay:A$1,E;C	88a,G;az:N	G,b1;A	I,E;C	104a,I;b0:J$8,I,I;D	I,I;C(H)(I),I;N	I,ae;Q	ad;b1:
C E,r0+16(FP)
Z(c)
b2:C	68a,M;J$1,M,M;C	156a,P;J$1,P,G;C	112a,E;A	F,H;A	M,F;A	I,K
A	m+0(FP),I
b3:AG$255,E;s	b5;U	K,b4;C	G,156a;C	F,68a;C	K,72a;D	F,F;q(H)(F),G;C	G,112a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,124a
A	m+0(FP),E
A	32(E),I;C	156a,H;D	H,H;q(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	72a,I;T$1,I,I
A	m+0(FP),H
A	32(H),F;C	124a,K;R	K,E;s	b2;A	F,H;A	I,E
A	m+0(FP),I
Q	ax;b4:A$1,E;C	88a,G;Q	az;b5:A$1,E;C	88a,G;Q	az;b6:J$4,F,K;D	K,K;C(H)(K),K;U	K,b7;D	K,K;C(H)(K),K;R$36,K;s	b8;b7:D	F,F;C(H)(F),F;N	F,b6;Q	al;b8:A	F,G;Q	am;b9:C	140a,E;C	144a,G;C	148a,F;ba:AG$255,E;s	bb;C	G,144a;J$1,F,F;C	F,148a;D	F,F;q(H)(F),G;C	G,140a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,132a
A	m+0(FP),E
A	32(E),I;C	144a,H;J$1,H,H;C	H,144a;D	H,H;q(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	132a,F;R	F,E;s	b9;C	148a,E;C	144a,G;Q	ai;bb:A$1,E;A	f,F;Q	aj;bc:J$4,K,M;D	M,M;C(H)(M),M;U	M,bd;D	M,M;C(H)(M),M;R$87,M;s	be;bd:D	K,K;C(H)(K),K;N	K,bc;Q	af;be:A	K,G;Q	ag;bf:J$28,I,F;D	F,F;C(H)(F),F;U	F,bg;D	F,F;C(H)(F),F;R$46,F;s	bh;bg:J$8,I,I;D	I,I;C(H)(I),I;N	I,bf;Q	ab;bh:A	I,G;Q	ac;bi:J$20,F,K;D	K,K;C(H)(K),K;U	K,bj;C	F,100a;A	K,G;A$8707415,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn14443(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,bk;A	H,E
C	l0+8(FP),G
A	F,H;C	100a,F;bj:D	F,F;C(H)(F),F;N	F,bi;Q	a4;bk:A	H,E
C	l0+8(FP),G
C	100a,I;A	F,H;Q	a5

TEXT ·Fn14764(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),K;C	96(E),M;T	M,K,M;A	32(E),P;R$65536,M;AP	a0;O Hp5(SB);Q	ac;a0:T$32,K,K;C	K,80(E);N	G,a1;A	f,G;Q	a9;a1:N	I,a2;A	f,G;Q	a9;a2:N	H,a3;A	f,G;Q	a9;a3:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
J$312,G,K;D	K,K;C(P)(K),K;J$300,G,M;D	M,M;C(P)(M),F;A	H,I;A	K,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn14470(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;C	E,68a;A	32(K),M;A	·_consts+904(SB),P
C	l0+8(FP),G
J	G,P,P;D	P,P;C	E,(M)(P);J$472,G,P;D	P,P;C(M)(P),P;U	P,a4;J$464,G,P;D	P,P;C(M)(P),M;U	M,a5;a4:A	K,E;A	f,I;A	f,H
C	l1+12(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn14484(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;Q	a6;a5:A	K,E;A	f,I;A	f,H
C	l1+12(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn14503(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;a6:
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn14481(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A	32(E),H;A	·_consts+904(SB),F
C	l0+8(FP),K
J	K,F,F;D	F,F;C	f,(H)(F);A	·_consts+864(SB),F;J	K,F,F;D	F,F;C(H)(F),G;D	G,F;C(H)(F),F;J$8,F,F;D	F,F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	ab;J	H<<4,F,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	aa;A(y),H;C	68a,I;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a8;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	H,E;A$1,G;a9:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+24(FP)
Z(c)
aa:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn14800(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$1,G,K;D	K,K;Y(F)(K),K;R	K,H;AI	a1;U	H,a0;J$8,G,K;A	I,E;A	f,M;A	f,P;Q	a6;a0:A	f,E;A	f,H;Q	a3;a1:A	f,E;a2:
C E,r0+24(FP)
Z(c)
a3:J	E<<2,I,I;D	I,I;C(F)(I),I;J	E<<2,G,G;J$4,G,G;D	G,G;Y(F)(G),G;R$0,I;AB	NE,I;R$0,G;AB	EQ,G;r	G,I,G;AT	G,H,G;a4:R$0,G;AB	EQ,E;Q	a2;a5:J$8,K,K;J$8,I,I;a6:D	K,S;Y(F)(S),S;J$4,I,X;D	X,X;C(F)(X),X;T$4,K,W;D	W,W;Y(F)(W),W;D	I,d;C(F)(d),d;J$2,M,M;J$1,H,g;r$-2,g,g;R$0,S;AB	EQ,S;R$0,X;AB	NE,X;r	S,X,S;R$0,W;AB	EQ,X;R$0,d;AB	NE,W;r	X,W,X;AT	X,P,P;AT	P,S,P;R	M,g;k	a5;AH$0,H,a7;A	P,G;Q	a4;a7:A	E,I;A	M,E;A	P,H;Q	a3

TEXT ·Fn15010(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;AP	a0;O Hp5(SB);Q	af;a0:T$32,H,H;C	H,80(E);N	G,a1;A$-2,G;Q	aa;a1:J$32,G,H;D	H,H;C(K)(H),H;N	H,a2;A$-2,G;Q	aa;a2:J$36,G,H;D	H,H;C(K)(H),F;N	F,a3;A$-2,G;Q	aa;a3:J$28,G,M;D	M,M;C(K)(M),P;N	P,a4;A$-2,G;Q	aa;a4:D	P,S;C(K)(S),S;R	S,G;s	a5;A$-2,G;Q	aa;a5:J$4,P,S;D	S,S;C(K)(S),S;A$16180,X;T	X,S,S;R$31,S;AZ	a6;A$-2,G;Q	aa;a6:
A	E,m+0(FP)
A	M,48a;J$56,P,S;D	S,S;C(K)(S),I;U	I,a7;J$40,G,P;D	P,P;u	56(E),(S,X);C(K)(P),K;t	X,F;z	ae;J	F<<4,S,F;u(F),(F,y);A	Ty9(SB),P;t	P,F;k	ad
C	G,l0+8(FP)
A	H,40a;A(y),H;A	K,G;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a8;A	32(E),K;A	40a,H;C(K)(H),F;A	48a,H;C(K)(H),P
C	l0+8(FP),G
A	H,M;a7:J$40,G,H;D	H,H;u	56(E),(S,X);C	F,F;C(K)(H),G;t	X,F;z	ac;J	F<<4,S,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	ab;A(y),H;A	P,I;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a9;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	32(H),G;A	48a,I;C	f,(G)(I);A	H,E;A	f,G;aa:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+16(FP)
Z(c)
ab:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn15015(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),E;A	·_consts+912(SB),I;J	G,I,I;D	I,I;C(E)(I),I;R$16,I;k	a0;J$20,G,I;D	I,I;C(E)(I),H;J$1,H,F;C	F,(E)(I);A	·_consts+920(SB),F;J	G,F,F;D	F,F;Y(E)(F),F;J$8,G,K;D	K,K;C(E)(K),M;J	H,M,H;D	H,H;q	F,(E)(H);C(E)(I),H;J$1,H,F;C	F,(E)(I);C(E)(K),I;A	·_consts+928(SB),F;J	G,F,F;D	F,F;Y(E)(F),F;J	H,I,I;D	I,I;q	F,(E)(I);A	·_consts+920(SB),I;J	G,I,I;D	I,I;AF	f,(E)(I);A	f,I;Q	a1;a0:R$8,I;Aa	a2;J$20,G,I;D	I,I;C(E)(I),H;J$1,H,F;C	F,(E)(I);J$8,G,I;D	I,I;C(E)(I),I;A	·_consts+920(SB),F;J	G,F,F;D	F,F;Y(E)(F),F;J	H,I,I;D	I,I;q	F,(E)(I);u	·_consts+920(SB),(I,H);J	G,H,H;D	H,H;Y(E)(H),H;J	G,I,I;D	I,I;AF	H,(E)(I);A	·_consts+912(SB),I;J	G,I,I;D	I,I;C(E)(I),I;T$8,I,I;a1:A	·_consts+912(SB),H;J	G,H,G;D	G,G;C	I,(E)(G);a2:
Z(c)

TEXT ·Fn15107(SB),$128-8
L
A m+0(FP),E
C	80(E),H;C	H,104a;T$16,H,H;C	H,108a;C	H,80(E);A$28159900,G;A$8,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37754(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,a0;A	·_consts+168(SB),K;C	E,(F)(K);A$-1,E;Q	a1;a0:A	f,E;a1:N	E,a3;a2:C	104a,E;C	E,80(H)
Z(c)
a3:A	·_consts+168(SB),K;C(F)(K),K;R$27,K;k	a5;A	H,E;A$28159900,G;A$8,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37754(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,a4;A	·_consts+168(SB),K;C	E,(F)(K);a4:N	E,a3;Q	a2;a5:R$52,K;k	a6;C	80(H),K;C	K,100a;T$16,K,M;C	M,80(H);T$8,K,M;D	M,M;A	M,112a;A	f,(F)(M);T$8,K,F;A	H,E;A	f,G;A$1000000000,I;A	F,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),H
A	32(H),F;A	112a,K;A(F)(K),K;C	104a,M;T$4,M,P;Ag$8,P,P;A$-1348992595,S;AM	P,S,P;Ak$1,K,K;A$-8543223759426509416,S;UMULH	S,K,K;Ak$28,K,K;A$2635520,S;AM	S,K,K;C	100a,S;C	S,80(H);A	·_consts+936(SB),S;C	P,(F)(S);A	·_consts+944(SB),P;C	K,(F)(P);Q	a2;a6:C	108a,I;D	I,M;C	K,(F)(M);C	80(H),K;T$16,K,M;C	M,80(H);T$4,K,K;D	K,K;C	I,(F)(K);A	H,E;A$9771960,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15161(SB)
A	m+0(FP),H
C	40(H),H;N	H,a7;O Hp5(SB);Q	a8;a7:
Z(c)
a8:Q	a8

TEXT ·Fn15288(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;T$16,H,F;A	32(E),K;C	F,80(E);U	G,dl
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,112a;C	F,116a;J$36,G,H;D	H,H;C(K)(H),G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15287(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,dm;A	32(H),d;R$1524,E;s	a2;T$1525,E,g;R$17,g;AZ	a1;R$1543,E;k	a0
C	l0+8(FP),G
A$2,g;Q	a3;a0:U	E,dk;R$1500,E;s	a2;a1:
C	l0+8(FP),G
A$3,g;Q	a3;a2:
C	l0+8(FP),G
J$104,G,g;D	g,g;C(d)(g),g;R$0,g;A$2,g;A$1,n;v	NE,g,n,g;a3:T$1,E,n;C	n,n;t$117,n;AI	bv;A$·Fn15288_jt204(SB),I;D n,AV;A(I)(AV<<3),AV;Q(AV);j$0xD2930B1B;j$0xF2BDD41B;j$0xF2D91F5B;Q a4;j$0xD295539B;j$0xF2ADE4BB;j$0xF2D36B5B;Q di;j$0xD295CF7B;j$0xF2BDD47B;j$0xF2C99F5B;Q a5;j$0xD2850F5B;j$0xF2BDD65B;j$0xF2CA1F5B;Q a6;j$0xD286FA3B;j$0xF2BDD6BB;j$0xF2DA1F5B;Q a7;j$0xD29AB69B;j$0xF2BDD59B;j$0xF2D91F5B;Q a8;j$0xD29D105B;j$0xF2BDD1FB;j$0xF2D89F5B;Q a9;j$0xD2857E3B;j$0xF2BDD25B;j$0xF2D99F5B;Q aa;j$0xD29E413B;j$0xF2BE7D5B;j$0xF2DD7F5B;Q ab;j$0xD29B7CDB;j$0xF2BE7CFB;j$0xF2CCFF5B;Q ac;j$0xD283C9FB;j$0xF2BE7E3B;j$0xF2DE7F5B;Q ad;j$0xD294523B;j$0xF2BE7BFB;j$0xF2CEFF5B;Q ae;j$0xD2918DDB;j$0xF2BE7B9B;j$0xF2DE7F5B;Q af;j$0xD294C1FB;j$0xF2BE7CBB;j$0xF2CCFF5B;Q ag;j$0xD2963D1B;j$0xF2BE7C5B;j$0xF2DEFF5B;Q ah;j$0xD287D6BB;j$0xF2BE7A9B;j$0xF2DEFF5B;Q ai;j$0xD294951B;j$0xF2BA1B5B;j$0xF2CA5F5B;Q aj;j$0xD29C297B;j$0xF2BA1B9B;j$0xF2CADF5B;Q ak;j$0xD29EEDDB;j$0xF2BA1BFB;j$0xF2DB5F5B;Q al;j$0xD29D72BB;j$0xF2BA1C5B;j$0xF2C95F5B;Q am;j$0xD281109B;j$0xF2BA1CDB;j$0xF2DA5F5B;Q an;j$0xD28A8FDB;j$0xF2BA1D7B;j$0xF2CADF5B;Q ao;j$0xD28E2DBB;j$0xF2BA1DDB;j$0xF2DBDF5B;Q ap;j$0xD29DE19B;j$0xF2BA185B;j$0xF2D8DF5B;Q aq;j$0xD280A5FB;j$0xF2BA18DB;j$0xF2C95F5B;Q ar;j$0xD29BF57B;j$0xF2BAC3DB;j$0xF2CEBF5B;Q as;j$0xD29AAC3B;j$0xF2BAC31B;j$0xF2D03F5B;Q at;j$0xD297E7DB;j$0xF2BAC2BB;j$0xF2DFBF5B;Q au;j$0xD28AFD7B;j$0xF2BAC55B;j$0xF2C03F5B;Q av;j$0xD289129B;j$0xF2BAC4FB;j$0xF2D03F5B;Q aw;j$0xD28727BB;j$0xF2BAC49B;j$0xF2C03F5B;Q ax;j$0xD289817B;j$0xF2BAC0FB;j$0xF2DFBF5B;Q ay;j$0xD281139B;j$0xF2BAC0BB;j$0xF2DEBF5B;Q az;j$0xD287955B;j$0xF2BB6C7B;j$0xF2D59F5B;Q b0;j$0xD289803B;j$0xF2BB6CDB;j$0xF2C59F5B;Q b1;j$0xD2820C9B;j$0xF2BB6BBB;j$0xF2D49F5B;Q b2;j$0xD29BF35B;j$0xF2BB6AFB;j$0xF2C61F5B;Q b3;j$0xD298C53B;j$0xF2BB6B5B;j$0xF2D31F5B;Q b4;j$0xD2966A9B;j$0xF2BB6A3B;j$0xF2C51F5B;Q b5;j$0xD2992EFB;j$0xF2BB6A9B;j$0xF2D59F5B;Q b6;j$0xD28C11DB;j$0xF2BB699B;j$0xF2D41F5B;Q b7;j$0xD28D5D3B;j$0xF2BC097B;j$0xF2C87F5B;Q b8;j$0xD28A98DB;j$0xF2BC091B;j$0xF2D7FF5B;Q b9;j$0xD29968FB;j$0xF2BC0A1B;j$0xF2DA7F5B;Q ba;j$0xD294181B;j$0xF2BC09BB;j$0xF2C87F5B;Q bb;j$0xD29D3EBB;j$0xF2BC0ADB;j$0xF2DA7F5B;Q bc;j$0xD28357FB;j$0xF2BC0B9B;j$0xF2C8FF5B;Q bd;j$0xD29AEA1B;j$0xF2BC0B3B;j$0xF2C7FF5B;Q be;j$0xD28A93BB;j$0xF2BC0C5B;j$0xF2CAFF5B;Q bf;j$0xD287CF5B;j$0xF2BC0BFB;j$0xF2DA7F5B;Q bg;j$0xD283969B;j$0xF2B7B2FB;j$0xF2C5DF5B;Q bh;j$0xD28D15DB;j$0xF2B7B39B;j$0xF2D65F5B;Q bi;j$0xD290B3BB;j$0xF2B7B3FB;j$0xF2C75F5B;Q bj;j$0xD29CC49B;j$0xF2B7B15B;j$0xF2C65F5B;Q bk;j$0xD29F88FB;j$0xF2B7B1BB;j$0xF2D6DF5B;Q bl;j$0xD2809A5B;j$0xF2B7B23B;j$0xF2C65F5B;Q bm;j$0xD291229B;j$0xF2B7AFFB;j$0xF2D6DF5B;Q bn;j$0xD293E6FB;j$0xF2B7B05B;j$0xF2C75F5B;Q bo;j$0xD28D837B;j$0xF2B85B7B;j$0xF2CBBF5B;Q bp;j$0xD28B989B;j$0xF2B85B1B;j$0xF2DBBF5B;Q bq;j$0xD289ADBB;j$0xF2B85ABB;j$0xF2CBBF5B;Q br;j$0xD293FC5B;j$0xF2B1A11B;j$0xF2C42B5B;Q cb;j$0xD29CC87B;j$0xF2B859FB;j$0xF2D93F5B;Q bs;j$0xD29FF69B;j$0xF2B8599B;j$0xF2CC3F5B;Q bt;j$0xD29E0BBB;j$0xF2B8593B;j$0xF2DC3F5B;Q bu;a4:A$8647430,I;Q	dj;a5:A$8394469,I;Q	dj;a6:A$8488001,I;Q	dj;a7:A$8883099,I;Q	dj;a8:A$8883134,I;Q	dj;a9:A$8884539,I;Q	dj;aa:A$8661031,I;Q	dj;ab:A$8487946,I;Q	dj;ac:A$8836601,I;Q	dj;ad:A$8836639,I;Q	dj;ae:A$8507920,I;Q	dj;af:A$9577189,I;Q	dj;ag:A$8938179,I;Q	dj;ah:A$9577214,I;Q	dj;ai:A$8857146,I;Q	dj;aj:A$9599145,I;Q	dj;ak:A$9581444,I;Q	dj;al:A$9039009,I;Q	dj;am:A$8580054,I;Q	dj;an:A$9039038,I;Q	dj;ao:A$9038932,I;Q	dj;ap:A$9038962,I;Q	dj;aq:A$8937370,I;Q	dj;ar:A$8913724,I;Q	dj;as:A$8731552,I;Q	dj;at:A$8730778,I;Q	dj;au:A$8730860,I;Q	dj;av:A$9038819,I;Q	dj;aw:A$9038897,I;Q	dj;ax:A$9038859,I;Q	dj;ay:A$9051539,I;Q	dj;az:A$9038780,I;Q	dj;b0:A$9048598,I;Q	dj;b1:A$8507841,I;Q	dj;b2:A$9039574,I;Q	dj;b3:A$8482982,I;Q	dj;b4:A$8939402,I;Q	dj;b5:A$8730820,I;Q	dj;b6:A$9038742,I;Q	dj;b7:A$8845402,I;Q	dj;b8:A$8845089,I;Q	dj;b9:A$9576873,I;Q	dj;ba:A$9002826,I;Q	dj;bb:A$9576886,I;Q	dj;bc:A$9572346,I;Q	dj;bd:A$8938641,I;Q	dj;be:A$9525911,I;Q	dj;bf:A$8856671,I;Q	dj;bg:A$8926623,I;Q	dj;bh:A$9038705,I;Q	dj;bi:A$9051353,I;Q	dj;bj:A$9076110,I;Q	dj;bk:A$8807405,I;Q	dj;bl:A$8507878,I;Q	dj;bm:A$8690002,I;Q	dj;bn:A$9023870,I;Q	dj;bo:A$9038396,I;Q	dj;bp:A$8741849,I;Q	dj;bq:A$8842295,I;Q	dj;br:A$9074777,I;Q	dj;bs:A$8597662,I;Q	dj;bt:A$8396496,I;Q	dj;bu:A$8507981,I;Q	dj;bv:T$1500,E,n;C	n,n;t$57,n;AI	di;A$·Fn15288_jt992(SB),I;D n,AV;A(I)(AV<<3),AV;Q(AV);j$0xD295BEFB;j$0xF2B5C93B;j$0xF2D81D7B;Q bw;j$0xD29475BB;j$0xF2B5C87B;j$0xF2D99D7B;Q bx;j$0xD291B15B;j$0xF2B5C81B;j$0xF2C91D7B;Q by;j$0xD28A1CFB;j$0xF2B5C7DB;j$0xF2C89D7B;Q bz;j$0xD284CC1B;j$0xF2B5C77B;j$0xF2D69D7B;Q c0;j$0xD284943B;j$0xF2B5C71B;j$0xF2C79D7B;Q c1;j$0xD29068FB;j$0xF2B5CC1B;j$0xF2D91D7B;Q c2;j$0xD28CCB1B;j$0xF2B5CBBB;j$0xF2C81D7B;Q c3;j$0xD28D851B;j$0xF2B520BB;j$0xF2D33D7B;Q c4;j$0xD295197B;j$0xF2B520FB;j$0xF2D3BD7B;Q c5;j$0xD29477DB;j$0xF2B5215B;j$0xF2C23D7B;Q c6;j$0xD29CCA1B;j$0xF2B51F3B;j$0xF2C0BD7B;Q c7;j$0xD2845E7B;j$0xF2B51F9B;j$0xF2C13D7B;Q c8;j$0xD28722DB;j$0xF2B51FFB;j$0xF2D1BD7B;Q c9;j$0xD28C73BB;j$0xF2B5205B;j$0xF2C3BD7B;Q ca;j$0xD285A29B;j$0xF2B5239B;j$0xF2D2BD7B;Q cb;j$0xD28632BB;j$0xF2B71A5B;j$0xF2C1DD7B;Q cc;j$0xD2836E5B;j$0xF2B719FB;j$0xF2D15D7B;Q cd;j$0xD28BBB7B;j$0xF2B71B1B;j$0xF2C2DD7B;Q ce;j$0xD289D09B;j$0xF2B71ABB;j$0xF2D2DD7B;Q cf;j$0xD299B73B;j$0xF2B718DB;j$0xF2D1DD7B;Q cg;j$0xD29B007B;j$0xF2B7199B;j$0xF2D05D7B;Q ch;j$0xD29E2E9B;j$0xF2B7193B;j$0xF2C35D7B;Q ci;j$0xD28FC83B;j$0xF2B7177B;j$0xF2C35D7B;Q cj;j$0xD28D03DB;j$0xF2B7171B;j$0xF2D2DD7B;Q ck;j$0xD29ED25B;j$0xF2B671BB;j$0xF2DD7D7B;Q cl;j$0xD29A231B;j$0xF2B670FB;j$0xF2DCFD7B;Q cm;j$0xD29CE77B;j$0xF2B6715B;j$0xF2CD7D7B;Q cn;j$0xD28C275B;j$0xF2B6733B;j$0xF2CDFD7B;Q co;j$0xD28E123B;j$0xF2B6739B;j$0xF2DDFD7B;Q cp;j$0xD281CE9B;j$0xF2B6729B;j$0xF2DCFD7B;Q cq;j$0xD284285B;j$0xF2B66EFB;j$0xF2DC7D7B;Q cr;j$0xD28C963B;j$0xF2B66F3B;j$0xF2DD7D7B;Q cs;j$0xD28233FB;j$0xF2B360DB;j$0xF2D21D7B;Q ct;j$0xD283AF1B;j$0xF2B3607B;j$0xF2C41D7B;Q cu;j$0xD280113B;j$0xF2B3601B;j$0xF2D31D7B;Q cv;j$0xD292EEFB;j$0xF2B3623B;j$0xF2C49D7B;Q cw;j$0xD28F511B;j$0xF2B361DB;j$0xF2D39D7B;Q cx;j$0xD28BB33B;j$0xF2B3617B;j$0xF2C29D7B;Q cy;j$0xD2841EDB;j$0xF2B3613B;j$0xF2C21D7B;Q cz;j$0xD28EE67B;j$0xF2B35DDB;j$0xF2C29D7B;Q d0;j$0xD29BAD1B;j$0xF2B2B83B;j$0xF2CE3D7B;Q d1;j$0xD283417B;j$0xF2B2B89B;j$0xF2CEBD7B;Q d2;j$0xD28605DB;j$0xF2B2B8FB;j$0xF2DF3D7B;Q d3;j$0xD2848ABB;j$0xF2B2B95B;j$0xF2CD3D7B;Q d4;j$0xD288289B;j$0xF2B2B9BB;j$0xF2DE3D7B;Q d5;j$0xD291A7DB;j$0xF2B2BA5B;j$0xF2CEBD7B;Q d6;j$0xD29545BB;j$0xF2B2BABB;j$0xF2DFBD7B;Q d7;j$0xD284F99B;j$0xF2B2B55B;j$0xF2DCBD7B;Q d8;j$0xD287BDFB;j$0xF2B2B5BB;j$0xF2CD3D7B;Q d9;j$0xD296283B;j$0xF2B4A65B;j$0xF2CD5D7B;Q da;j$0xD29FA77B;j$0xF2B4A6FB;j$0xF2DDDD7B;Q db;j$0xD29C099B;j$0xF2B4A69B;j$0xF2CCDD7B;Q dc;j$0xD285303B;j$0xF2B4A7DB;j$0xF2DEDD7B;Q dd;j$0xD2826BDB;j$0xF2B4A77B;j$0xF2CE5D7B;Q de;j$0xD28C22FB;j$0xF2B4A87B;j$0xF2CDDD7B;Q df;j$0xD290D23B;j$0xF2B4A93B;j$0xF2CE5D7B;Q dg;j$0xD28E0DDB;j$0xF2B4A8DB;j$0xF2DDDD7B;Q dh;bw:A$8649245,I;Q	dj;bx:A$9067831,I;Q	dj;by:A$8953029,I;Q	dj;bz:A$8638062,I;Q	dj;c0:A$8965354,I;Q	dj;c1:A$8398486,I;Q	dj;c2:A$9065352,I;Q	dj;c3:A$8586881,I;Q	dj;c4:A$9074315,I;Q	dj;c5:A$8646801,I;Q	dj;c6:A$8533453,I;Q	dj;c7:A$8545393,I;Q	dj;c8:A$8959873,I;Q	dj;c9:A$8544986,I;Q	dj;ca:A$8796114,I;Q	dj;cb:A$8487519,I;Q	dj;cc:A$8644837,I;Q	dj;cd:A$8401125,I;Q	dj;ce:A$8592207,I;Q	dj;cf:A$8572677,I;Q	dj;cg:A$8825046,I;Q	dj;ch:A$8842196,I;Q	dj;ci:A$8778210,I;Q	dj;cj:A$8992791,I;Q	dj;ck:A$8400506,I;Q	dj;cl:A$8645244,I;Q	dj;cm:A$8954023,I;Q	dj;cn:A$8994910,I;Q	dj;co:A$8992767,I;Q	dj;cp:A$9035292,I;Q	dj;cq:A$8400999,I;Q	dj;cr:A$8394202,I;Q	dj;cs:A$9032687,I;Q	dj;ct:A$8730351,I;Q	dj;cu:A$8545182,I;Q	dj;cv:A$9027454,I;Q	dj;cw:A$8925436,I;Q	dj;cx:A$8959337,I;Q	dj;cy:A$8778283,I;Q	dj;cz:A$8808976,I;Q	dj;d0:A$8546509,I;Q	dj;d1:A$8453898,I;Q	dj;d2:A$8807967,I;Q	dj;d3:A$8396465,I;Q	dj;d4:A$8645848,I;Q	dj;d5:A$8647644,I;Q	dj;d6:A$8647964,I;Q	dj;d7:A$8452425,I;Q	dj;d8:A$8794115,I;Q	dj;d9:A$8647886,I;Q	dj;da:A$8512433,I;Q	dj;db:A$9039155,I;Q	dj;dc:A$9045684,I;Q	dj;dd:A$8806164,I;Q	dj;de:A$8901802,I;Q	dj;df:A$8901728,I;Q	dj;dg:A$8409473,I;Q	dj;dh:A$8787806,I;Q	dj;di:A$8965022,I;dj:C	112a,n;T$12,n,n;D	n,n;C	f,(d)(n);C	116a,W;D	W,n;C	I,(d)(n);A$8,I;A	g,F;A	f,K;A	f,M;A	f,P;A	f,S;A$9742251,X;A	E,d;A	H,E;A	d,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;V(X,W),48a;O ·gcasmFwdFn15275(SB)
A	m+0(FP),d
C	40(d),g;N	g,dm;A	d,E;C	112a,H;Q	dl;dk:A	H,E;C	112a,H;dl:C	H,80(E)
Z(c)
dm:
Z(c)

TEXT ·Fn15347(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	I,a2;A	32(E),H;D	I,F;C	f,(H)(F);U	G,a1;D	G,K;Y(H)(K),K;R$58,K;s	a0;A$1,I;Q	a5;a0:A	f,E;Q	a3;a1:A	f,E;Q	a3;a2:A	f,E;a3:
C E,r0+16(FP)
Z(c)
a4:J	G,I,M;D	M,M;Y(H)(M),K;J$1,I,I;a5:r$255,K,K;U	K,ab;R$58,K;k	a4;J	G,I,K;D	K,M;Y(H)(M),H;N	H,a6;A	f,E;Q	a3;a6:
A	E,m+0(FP)
A	F,80a;C	K,76a;T$1,I,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15577(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a9;A	32(H),I;A	80a,F;C	E,(I)(F);N	E,a7;A	f,E;Q	a3;a7:A	H,E;C	76a,G;A E,8a;C G,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a9;N	E,a3;A	32(I),H;A	80a,F;C(H)(F),G;N	G,a8;A	f,E;Q	a3;a8:A	·_consts+96(SB),K;C(H)(K),H;u	56(I),(K,M);t	M,H;z	ad;J	H<<4,K,H;u(H),(E,y);A	Ty4(SB),H;t	H,E;k	ac;A(y),H;A	I,E;O(H)
A	m+0(FP),I
C	40(I),H;U	H,aa;a9:A	f,E
C E,r0+16(FP)
Z(c)
aa:A	32(I),G;A	80a,I;C	f,(G)(I);A	f,E;Q	a3;ab:A	f,E;Q	a3;ac:A	H,G;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);AN$0

TEXT ·Fn15350(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a0;A	32(E),H;U	I,a3;Q	a2;a0:A$-1,E
C E,r0+16(FP)
Z(c)
a1:J$1,G,G;a2:D	G,F;Y(H)(F),F;T$9,F,F;R$23,F;AI	a3;C	F,F;r$31,F,F;A$1,K;AS	F,K,F;A$8388627,M;AG	M,F;k	a1;a3:
A	E,m+0(FP)
C	I,l1+12(FP)
C	G,72a;C	80(E),F;C	F,76a;T$16,F,K;C	K,80(E);D	G,K;q(H)(K),K;AJ$31,K,a5;r$255,K,K;R$58,K;k	a4;A	G,K;Q	ah;a4:T$4,F,M;D	M,M;A$1,P;C	P,(H)(M);Q	a7;a5:T$4,F,K;D	K,K;A$4,M;C	M,(H)(K);T$4,F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AH$31,E,a6
A	m+0(FP),I
A	32(I),H;A	I,E
C	l1+12(FP),I
C	76a,F;C	72a,K;A	K,G;Q	ah;a6:A	E,K
A	m+0(FP),E
a7:A	K,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a8;A	H,E
C	l1+12(FP),I
C	72a,K;A	K,G;A	F,H;C	76a,F;Q	ah;a8:C	76a,K;T$4,K,M;D	M,M;A	M,80a;C(F)(M),P;C	72a,S;J	P,S,X;A$-1,W;T	P,W,P;Q	aa;a9:C	68a,W;J	W,M,X;T	M,P,P;C	76a,K;A	80a,M;C	72a,S;aa:C	X,68a;C	P,64a;D	X,W;q(F)(W),W;AJ$31,W,ab;r$255,W,W;R$58,W;s	ad;A$1,d;C	d,(F)(M);Q	ac;ab:A$4,P;C	P,(F)(M);T$4,K,I;A	H,E;A	X,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,ag
A	m+0(FP),H
A	E,W;ac:A	H,E;A	W,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,af;A	80a,K;C(F)(K),M;C	64a,P;R	M,P;z	a9;Q	ae;ad:A	H,E
C	l1+12(FP),I
A	X,G;A	F,H;A	K,F;A	S,K;Q	ah;ae:A	H,E
C	l1+12(FP),I
C	72a,K;A	f,G;A	F,H;C	76a,F;Q	ah;af:A	H,E
C	l1+12(FP),I
C	72a,K;C	68a,G;A	F,H;C	76a,F;Q	ah;ag:
A	m+0(FP),I
A	32(I),H;A	I,E
C	l1+12(FP),I
C	76a,F;C	72a,K;C	68a,G;ah:C	F,80(E);U	G,aj;R	K,G;s	ai;N	I,an;D	G,G;Y(H)(G),G;Q	al;ai:A$1,E;Q	ak;aj:A$1,E;ak:
C E,r0+16(FP)
Z(c)
al:AG$255,G;AB	NE,E;Q	ak;am:J$1,G,G;an:D	G,I;Y(H)(I),I;T$9,I,F;R$23,F;AI	ao;C	F,F;r$31,F,F;A$1,K;AS	F,K,F;A$8388627,M;AG	M,F;k	am;A	I,G;Q	al;ao:A	I,G;Q	al

TEXT ·Fn15352(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a0;A	32(E),H;U	I,a3;Q	a2;a0:A$-1,E
C E,r0+16(FP)
Z(c)
a1:J$1,G,G;a2:D	G,F;Y(H)(F),F;T$9,F,F;R$23,F;AI	a3;C	F,F;r$31,F,F;A$1,K;AS	F,K,F;A$8388627,M;AG	M,F;k	a1;a3:
A	E,m+0(FP)
C	I,l1+12(FP)
C	G,72a;C	80(E),F;C	F,76a;T$16,F,K;C	K,80(E);D	G,K;q(H)(K),K;AJ$31,K,a5;r$255,K,K;N	K,a4;A	G,K;Q	ah;a4:T$4,F,M;D	M,M;A$1,P;C	P,(H)(M);Q	a7;a5:T$4,F,K;D	K,K;A$4,M;C	M,(H)(K);T$4,F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AH$31,E,a6
A	m+0(FP),I
A	32(I),H;A	I,E
C	l1+12(FP),I
C	76a,F;C	72a,K;A	K,G;Q	ah;a6:A	E,K
A	m+0(FP),E
a7:A	K,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a8;A	H,E
C	l1+12(FP),I
C	72a,K;A	K,G;A	F,H;C	76a,F;Q	ah;a8:C	76a,K;T$4,K,M;D	M,M;A	M,80a;C(F)(M),P;C	72a,S;J	P,S,X;A$-1,W;T	P,W,P;Q	aa;a9:C	68a,W;J	W,M,X;T	M,P,P;C	76a,K;A	80a,M;C	72a,S;aa:C	X,68a;C	P,64a;D	X,W;q(F)(W),W;AJ$31,W,ab;r$255,W,W;U	W,ad;A$1,d;C	d,(F)(M);Q	ac;ab:A$4,P;C	P,(F)(M);T$4,K,I;A	H,E;A	X,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,ag
A	m+0(FP),H
A	E,W;ac:A	H,E;A	W,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,af;A	80a,K;C(F)(K),M;C	64a,P;R	M,P;z	a9;Q	ae;ad:A	H,E
C	l1+12(FP),I
A	X,G;A	F,H;A	K,F;A	S,K;Q	ah;ae:A	H,E
C	l1+12(FP),I
C	72a,K;A	f,G;A	F,H;C	76a,F;Q	ah;af:A	H,E
C	l1+12(FP),I
C	72a,K;C	68a,G;A	F,H;C	76a,F;Q	ah;ag:
A	m+0(FP),I
A	32(I),H;A	I,E
C	l1+12(FP),I
C	76a,F;C	72a,K;C	68a,G;ah:C	F,80(E);U	G,aj;R	K,G;s	ai;N	I,an;D	G,G;Y(H)(G),G;Q	al;ai:A$1,E;Q	ak;aj:A$1,E;ak:
C E,r0+16(FP)
Z(c)
al:AG$255,G;AB	NE,E;Q	ak;am:J$1,G,G;an:D	G,I;Y(H)(I),I;T$9,I,F;R$23,F;AI	ao;C	F,F;r$31,F,F;A$1,K;AS	F,K,F;A$8388627,M;AG	M,F;k	am;A	I,G;Q	al;ao:A	I,G;Q	al

TEXT ·Fn15504(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a3;T$32,H,H;C	H,80(E);U	G,a5;J$20,G,H;D	H,H;C(K)(H),H;U	H,a0;J$80,H,H;D	H,H;C(K)(H),H;Q	a1;a0:A	f,H;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
J$4,G,F;D	F,F;C(K)(F),F;U	F,a2;A	·_consts+96(SB),M;C(K)(M),K;u	56(E),(M,P);t	P,K;z	an;J	K<<4,M,K;u(K),(K,y);A	Ty4(SB),M;t	M,K;k	am;C	H,36a;A(y),I;A	F,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),K
C	l0+8(FP),G
C	36a,H;a2:J$12,G,F;D	F,F;C(K)(F),F;U	F,a7;N	H,ae;Q	ab;a3:O Hp5(SB);a4:AN$0;Q	a4;a5:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a6:
Z(c)
a7:J$8,G,H;D	H,H;C(K)(H),H;U	H,a8;J$40,H,F;D	F,F;C	f,(K)(F);J$48,H,H;D	H,H;C	f,(K)(H);a8:A	·_consts+96(SB),H;C(K)(H),H;u	56(E),(F,K);t	K,H;z	aa;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a9;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a6;A	I,E;Q	a5;a9:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	·_consts+96(SB),H;C(K)(H),H;u	56(E),(K,M);t	M,H;z	ad;J	H<<4,K,H;u(H),(H,y);A	Ty4(SB),K;t	K,H;k	ac;A(y),I;A	F,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),K
C	l0+8(FP),G
Q	a7;ac:A	H,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	H,ag;J$16,H,M;D	M,M;C(K)(M),M;N	M,aj;af:J$20,H,H;D	H,H;C(K)(H),H;N	H,ae;Q	ai;ag:A$-1,I;ah:N	I,a7;Q	ab;ai:A	f,I;Q	ah;aj:J$20,M,P;R	P,F;AW	ak;J$4,M,P;D	P,P;C(K)(P),P;R	F,P;z	al;ak:D	M,M;C(K)(M),M;N	M,aj;Q	af;al:A$1,I;Q	ah;am:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);an:O	Tbnd(SB);AN$0

TEXT ·Fn15576(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),K;C	96(E),M;T	M,K,M;A	32(E),P;R$65536,M;AP	a0;O Hp5(SB);Q	ad;a0:T$32,K,K;C	K,80(E);N	H,a1;A	f,G;Q	a8;a1:
A	E,m+0(FP)
D	H,H;A	H,40a;C(P)(H),K;R$0,K;AQ	a5;A$1000000000,F;R	F,K;Aa	a2;A	f,G;Q	a8;a2:N	I,a3
C	G,l0+8(FP)
C	I,l1+12(FP)
A	P,48a;C	K,36a;O Hp111(SB)
A	m+0(FP),E
C	l0+8(FP),G
C	l1+12(FP),I
A	40a,H;C	36a,K;A	48a,P;a3:U	I,ac;A$2147483647,F;UDIVW	I,F,F;R	F,K;AZ	a4;A	f,G;Q	a8;a4:J$1,K,M;D	M,M;A$1000000000,S;T	M>>1,S,X;J	M>>1,K,M;R	X,K;v	GT,S,M,F;Q	a6;a5:AH$31,F,a6;A	f,G;Q	a8;a6:A	·_consts+952(SB),K;C(P)(K),K;u	56(E),(M,P);t	P,K;z	ab;J	K<<4,M,K;u(K),(K,y);A	Ty5(SB),M;t	M,K;k	aa;C	F,32a;A(y),H;Ar	F,I,I;O(H)
A	m+0(FP),H
C	40(H),F;N	F,a9;N	E,a7;A	H,E;A	f,G;Q	a8;a7:A	32(H),G;A	40a,I;C	32a,F;C	F,(G)(I);A	E,G;A	H,E;a8:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a9:A	f,E
C E,r0+24(FP)
Z(c)
aa:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:O	Tdiv(SB);ad:Q	ad

TEXT ·Fn1568(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,76a;T$32,K,H;C	H,80(E);T$4,K,M;D	M,M;A	M,80a;C	f,(F)(M);J$28,G,M;D	M,M;C(F)(M),G;T$24,K,M;D	M,M;T$12,K,P;C	P,(F)(M);T$28,K,M;D	M,M;T$4,K,P;C	P,(F)(M);D	H,M;T$8,K,K;C	K,(F)(M);A$9223057,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;AD$1,E;s	a7;A	32(F),K
C	l0+8(FP),M
J$16,M,M;D	M,M;C(K)(M),M;T$16,M,M;D	M,M;C(K)(M),G;U	G,a7;A	80a,M;C(K)(M),M;U	M,a0;C	76a,M;Q	a4;a0:D	G,M;C(K)(M),M;N	M,a1;C	76a,M;Q	a4;a1:J$4,M,M;D	M,M;C(K)(M),M;N	M,a2;C	76a,M;Q	a4;a2:J$24,M,M;D	M,M;Y(K)(M),M;R$2,M;s	a3;C	76a,M;Q	a4;a3:C	76a,M;T$8,M,P;D	P,P;C	f,(K)(P);a4:T$12,M,P;D	P,P;C(K)(P),I;T$8,M,M;D	M,M;C(K)(M),H;A	F,E
C	l1+12(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn1674(SB)
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:
Z(c)
a6:A	K,F;a7:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn15689(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;U	G,a0;A	32(E),I;Q	a1;a0:A$-1,E
C E,r0+16(FP)
Z(c)
a1:J$16,G,H;D	H,H;C(I)(H),F;J$28,G,K;D	K,K;C(I)(K),M;R	F,M;k	a2;A$-1,M;C	M,(I)(K);Q	a3;a2:A$-1,M;a3:N	F,a4;A	f,F;Q	a5;a4:T$1,F,F;C	F,(I)(H);a5:J$8,G,H;D	H,H;C(I)(H),K;R$0,K;AQ	a8;J$20,G,P;D	P,P;C(I)(P),P;J	K<<3,P,P;T$1,K,K;T$4,P,P;Q	a7;a6:T$1,K,K;T$8,P,P;a7:D	P,S;C(I)(S),S;R	S,F;AP	a8;C	K,(I)(H);J$1,K,S;R$1,S;AI	a6;a8:D	G,G;C(I)(G),G;N	G,a1;A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn15723(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;N	G,a0;A	f,K;Q	a4;a0:A	32(E),F;J$64,G,K;D	K,K;C(F)(K),K;N	K,a1;A	f,K;Q	a4;a1:J$68,G,M;D	M,M;C(F)(M),M;N	M,a2;A	K,M;a2:J$4,M,K;D	K,K;C(F)(K),K;T$1,K,P;R$1,P;AI	a3;J$8,M,G;D	G,G;C(F)(G),G;A	G,K;Q	a4;a3:
A	E,m+0(FP)
R$18,K;k	a8;J$12,M,K;D	K,K;C(F)(K),K;N	K,a4
C	G,l0+8(FP)
J$88,G,K;D	K,K;C(F)(K),G;A$8565601,I;A$-1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn15102(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a9;U	E,a5;A	E,K;a4:A	K,E
C E,r0+16(FP)
Z(c)
a5:A	32(F),M
C	l0+8(FP),P
J$20,P,S;D	S,S;C(M)(S),G;U	G,a6;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn15273(SB)
A	m+0(FP),I
C	40(I),H;N	H,a9;A	32(I),G;Q	a7;a6:A	F,E;A	f,G;A	f,I;A	f,H;A$1,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),P;N	P,a9;A	32(M),G;a7:
C	l0+8(FP),I
J$16,I,H;D	H,H;A$6,F;C	F,(G)(H);D	I,I;A$2,H;C	H,(G)(I);A	f,E
C E,r0+16(FP)
Z(c)
a8:A E,8a;C G,16a;O ·gcasmFwdFn15724(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;U	I,aa;a9:A	f,E
C E,r0+16(FP)
Z(c)
aa:
C E,r0+16(FP)
Z(c)

TEXT ·Fn15755(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;Aa	a0;A	32(E),F;T$32,H,H;C	H,80(E);J$56,G,H;D	H,H;C(F)(H),K;J	I<<2,K,K;D	K,K;C(F)(K),K;U	K,a2;J$4,K,M;D	M,M;C(F)(M),P;R$2,P;AW	a2;C	f,(F)(M);J$24,K,M;D	M,M;C(F)(M),P;R$0,P;AQ	a2
A	E,m+0(FP)
C	G,l0+8(FP)
A	H,80a;C	K,60a;A	M,72a;A$4,I;A	f,S;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a3:J$20,I,I;a4:J$28,K,X;D	X,X;C(F)(X),X;J	I,X,X;D	X,W;C(F)(W),W;AJ$31,W,a9;T$4,X,X;D	X,X;C(F)(X),X;N	X,a9;C	80(E),P;C	96(E),X;T	X,P,X;R$65536,X;Aa	aa;T$32,P,P;C	P,80(E);C(F)(H),P;J	W<<2,P,P;D	P,P;C(F)(P),P;U	P,a8;J$4,P,X;D	X,X;C(F)(X),W;R$2,W;AW	a8;C	f,(F)(X);J$24,P,X;D	X,X;C(F)(X),W;R$0,W;AQ	a8;C	I,52a;C	P,56a;A	X,64a;C	S,44a;A$4,d;A	f,g;Q	a6;a5:J$20,d,d;a6:J$28,P,n;D	n,n;C(F)(n),n;J	d,n,n;D	n,w;C(F)(w),w;AJ$31,w,a7;T$4,n,n;D	n,n;C(F)(n),n;N	n,a7;C	d,48a;C	g,40a;A	w,I;A E,8a;V(G,I),16a;O ·Fn15755(SB)
A	m+0(FP),E
A	32(E),F;A	64a,H;C(F)(H),W
C	l0+8(FP),G
C	52a,I;A	80a,H;C	60a,K;A	72a,M;C	56a,P;C	44a,S;A	64a,X;C	48a,d;C	40a,g;a7:J$1,g,g;R	g,W;AU	a5;a8:C	80(E),X;J$32,X,X;C	X,80(E);C(F)(M),P;a9:J$1,S,S;R	S,P;AU	a3;Q	a2;aa:O Hp5(SB);ab:AN$0;Q	ab

TEXT ·Fn15853(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),P;J$51,G,S;D	S,S;Y(P)(S),S;AJ$0,S,a5
A	E,m+0(FP)
J$24,I,S;D	S,S;C(P)(S),S;U	S,a4;J$24,G,X;D	X,X;C(P)(X),X;N	X,a3;J$24,S,S;D	S,S;C(P)(S),S;U	S,a2;N	H,a0;A	f,S;Q	ak;a0:J$4,S,X;D	X,X;C(P)(X),X;N	X,a1;A	f,S;Q	ak;a1:J$16,S,W;D	W,W;C(P)(W),W;D	H,d;Y(P)(d),d;A$15104,g;AM	W,g,g;Ag$17,W,W;U	d,a7;J$1,H,n;Q	ao;a2:J$4,G,S;D	S,S;C(P)(S),P;A	I,G;A	P,I;A$9744377,F;A	H,K;A	f,M;A$1101,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn15809(SB)
A	m+0(FP),P
C	40(P),P;N	P,a6;Q	a5;a3:J$4,G,S;D	S,S;C(P)(S),P;A	I,G;A	P,I;A$9738660,F;A	H,K;A	f,M;A$1,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn15809(SB)
A	m+0(FP),P
C	40(P),P;N	P,a6
Z(c)
a4:J$4,G,S;D	S,S;C(P)(S),P;A	I,G;A	P,I;A$9738720,F;A	H,K;A	f,M;A$1,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn15809(SB)
A	m+0(FP),P
C	40(P),P;N	P,a6
Z(c)
a5:
Z(c)
a6:
Z(c)
a7:D	S,d;C(P)(d),d;A$81,n;Ar	g,n,n;J	g<<3,g,g;J	W,g,W;T$1,X,X;Ag$25,W,W;J	W<<2,W,W;J	W,n,W;Ag$25,W,W;J	W<<2,W,W;AM	W,n,g;Ag$18,W,n;J	g,n,g;AM	W,g,W;Ag$6,g,n;J	W,n,W;AM	g,W,g;Ag$27,W,n;J	g,n,g;AM	W,g,W;Ag$8,g,g;J	W,g,W;r	W,X,g;AS$2,g,n;J	n<<2,n,n;J	d,n,n;D	n,w;C(P)(w),w;N	w,a8;A	f,S;Q	ak;a8:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	S,84a;C	d,100a;C	W,96a;C	X,80a;C	g,92a;A	f,F;Q	aa;a9:A	AC,w;A	AL,F;aa:AT$-2147483648,W,AC;R	AC,w;k	ae;C	n,88a;C	F,76a;J$4,n,w;D	w,w;J$12,S,AC;D	AC,AC;C(P)(w),w;C(P)(AC),AC;U	AC,ab;R	w,H;k	ab;J$8,n,AC;D	AC,AC;C(P)(AC),AC;N	AC,ab;J$12,n,AC;D	AC,AC;C(P)(AC),AC;U	AC,aj;ab:A	w,G;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,ac;A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	84a,S;C	80a,X;C	96a,W;C	100a,d;C	92a,g;C	88a,n;A	F,P;C	76a,F;Q	ae;ac:C	88a,P;J$8,P,S;D	S,S;C(F)(S),S;U	S,ad;A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	84a,S;C	80a,X;C	96a,W;C	100a,d;C	92a,g;A	P,n;A	F,P;C	76a,F;Q	ae;ad:J$12,P,S;D	S,S;C(F)(S),S;U	S,ai;A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	84a,S;C	80a,X;C	96a,W;C	100a,d;C	92a,g;A	P,n;A	F,P;C	76a,F;ae:J	F,g,w;J$1,w,AC;AG	X,AC;s	af;J$20,n,n;Q	ag;af:A	d,n;ag:D	n,AC;C(P)(AC),AC;U	AC,ah;J$1,F,AL;T	AC,w,w;J$1,w,w;r	X,w,w;R	AL,w;z	a9;A	f,S;Q	ak;ah:A	f,S;Q	ak;ai:A	H,E
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
A	P,n;A	F,P;aj:J$16,n,S;D	S,S;C(P)(S),S;ak:N	S,am;J$4,G,S;D	S,S;C(P)(S),P;A	I,G;A	P,I;A$9744377,F;A	H,K;A	f,M;A$1101,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn15809(SB)
A	m+0(FP),P
C	40(P),P;N	P,a6
Z(c)
al:A	E,G;am:J$24,G,E;D	E,E;C	S,(P)(E);J$44,G,E;D	E,E;C(P)(E),E;N	E,al;Q	a5;an:J$1,n,n;A	g,F;A	d,g;A	F,d;ao:r$255,d,d;J	g,d,d;J	d<<3,d,d;J	W,d,W;D	n,g;Y(P)(g),g;Ag$25,W,W;J	W<<2,W,W;N	g,an;A	d,g;Q	a7

TEXT ·Fn15952(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;A	·_consts+960(SB),F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	a8;J	H<<4,F,H;u(H),(H,y);A	Ty6(SB),F;t	F,H;k	a7
A	E,m+0(FP)
C	G,l0+8(FP)
A(y),I;A$204,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a3;N	E,a0;A	I,E;A	f,G;A	f,I;A	f,H;A$17,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),M;N	M,a3;A	f,E
C E,r0+16(FP)
Z(c)
a0:C	E,76a;A	32(I),F;A	F,80a;J$4,E,G;A	I,E;A	f,I;A$200,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	76a,F;D	F,F;A$2,K;A	80a,M;C	K,(M)(F)
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn15095(SB);C 16a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),H;C	76a,G;J$156,G,K;D	K,K;C	E,(H)(K);U	E,a2;A	·_consts+960(SB),K;C(H)(K),H;u	56(F),(K,M);t	M,H;z	a6;J	H<<4,K,H;u(H),(E,y);A	Ty6(SB),H;t	H,E;k	a5;A(y),I;A	F,E;A$12,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a3;N	E,a1;A	I,E;A	f,G;A	f,I;A	f,H;A$16,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),E
C	40(E),M;N	M,a3;A	32(E),I;C	76a,G;J$180,G,H;D	H,H;C	f,(I)(H);A E,8a;C G,16a;O ·gcasmFwdFn15886(SB)
A	m+0(FP),I
C	40(I),I;N	I,a3;A	f,E
C E,r0+16(FP)
Z(c)
a1:A	32(I),G;J$8,E,I;D	I,I;C	f,(G)(I);D	E,I;A	f,(G)(I);C	76a,I;J$20,I,H;D	H,H
C	l0+8(FP),F
C	F,(G)(H);J$180,I,H;D	H,H;C	E,(G)(H);A	I,E
C E,r0+16(FP)
Z(c)
a2:A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn15886(SB)
A	m+0(FP),I
C	40(I),I;U	I,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	H,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AN$0

TEXT ·Fn1605(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;N	G,a0;A	f,F;Q	a2;a0:D	G,F;C(H)(F),F;N	F,a1;A	f,F;Q	a2;a1:D	F,F;C(H)(F),F;a2:U	F,a5;J$4,F,K;D	K,K;C(H)(K),K;R$18,K;k	ac;T$8,G,G;D	G,G;C(H)(G),G;U	G,a7;D	G,G;C(H)(G),G;N	G,a3;A	f,G;Q	a4;a3:D	G,G;C(H)(G),G;a4:N	G,a9;Q	a7;a5:
A	E,m+0(FP)
A$11,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;N	H,a6;A$-1,E
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A$2,E;a8:J$8,I,G;D	G,G;C	E,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a9:J$4,G,F;D	F,F;C(H)(F),F;R$9,F;s	aa;R$13,F;s	aa;J$20,G,G;D	G,G;C(H)(G),G;N	G,a9;Q	a7;aa:A$3,E;Q	a8;ab:A	G,F;ac:J$4,F,G;D	G,G;C(H)(G),G;R$9,G;s	ad;R$13,G;s	ad;J$20,F,G;D	G,G;C(H)(G),G;N	G,ab;A$2,E;Q	ae;ad:A$3,E;ae:J$8,I,G;D	G,G;C	E,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn1615(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;N	G,a0;A	f,F;Q	a2;a0:D	G,F;C(H)(F),F;N	F,a1;A	f,F;Q	a2;a1:D	F,F;C(H)(F),F;a2:
A	E,m+0(FP)
U	F,a8;J$4,G,K;D	K,K;C(H)(K),K;U	K,a3;J$8,K,K;D	K,K;C(H)(K),M;AD$1,M;s	a3;J$1,M,M;C	M,(H)(K);a3:J$8,I,K;D	K,K;Y(H)(K),K;R$1,K;k	a4;A$9844351,K;A	f,M;Q	a5;a4:D	I,K;C(H)(K),K;J$16,K,M;D	M,M;C(H)(M),M;J$20,K,K;a5:J$4,F,P;D	P,P;C(H)(P),H;R$11,H;AI	a6;r$31,H,H;A$1,P;AS	H,P,H;A$2054,P;AG	P,H;k	a7;a6:A	F,G;A	K,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15427(SB)
A	m+0(FP),H
C	40(H),H;N	H,a9;A	f,E
C E,r0+16(FP)
Z(c)
a7:C	F,84a;C	M,76a;C	K,80a;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn1784(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F;C	84a,K;J$32,K,K;D	K,K;C(F)(K),G;C	80a,I;C	76a,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn15386(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a9;C	84a,G;A	E,I;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn15399(SB);C 24a,E
A	m+0(FP),H
C	40(H),H;N	H,a9;A	f,E
C E,r0+16(FP)
Z(c)
a8:A$11,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;U	H,aa;a9:A	f,E
C E,r0+16(FP)
Z(c)
aa:A$-1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn16236(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),K;T$16,K,F;A	32(E),M;C	F,80(E);N	G,a0;A	f,G;Q	aa;a0:D	G,P;C(M)(P),S;N	S,a1;A	f,G;Q	aa;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
C	K,100a;C	F,84a;A	P,112a;C	S,92a;T$32,K,X;C	X,80(E);D	S,X;q(M)(X),X;AJ$31,X,a2;r$255,X,X;R$58,X;s	a6;T$20,K,H;D	H,H;A$1,W;C	W,(M)(H);Q	a3;a2:T$20,K,H;D	H,H;A$4,F;C	F,(M)(H);T$20,K,I;A	S,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,a5;A	E,X
A	m+0(FP),E
a3:A	X,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a4;A	H,E
C	l0+8(FP),G
C	100a,K;A	112a,P;C	92a,S;A	F,M;C	84a,F;Q	a6;a4:C	100a,K;T$20,K,M;D	M,M;C(F)(M),P;A$50000,S;R	S,P;AI	ai;A	M,104a;C	92a,S;J	P,S,S;A$50000,X;T	P,X,P;Q	ad;a5:
A	m+0(FP),E
A	32(E),M
C	l0+8(FP),G
C	84a,F;C	100a,K;A	112a,P;C	92a,S;a6:C	F,80(E);U	S,a9;C(M)(P),H;R	H,S;k	a7;A	f,G;Q	aa;a7:C	S,96a;T	H,S,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15577(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ab;A	32(H),M;N	E,a8
C	l0+8(FP),P
J$8,P,S;D	S,S;A$15,X;C	X,(M)(S);J$12,P,P;D	P,P;C(M)(P),P;U	P,a8;C	E,76a;J$132,P,S;D	S,S;C(M)(S),G;J$128,P,S;D	S,S;C(M)(S),M;J$136,P,K;A	H,E;A	f,I;A	M,H;A$12,F;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),P;N	P,ab;A	32(M),G;C	76a,E;A	M,H;A	G,M;a8:A	112a,G;C	96a,I;C	I,(M)(G);C	100a,K;A	E,G;A	H,E;Q	aa;a9:D	F,K;A$8738576,P;C	P,(M)(K);A$7,I;A$9742251,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn16140(SB)
A	m+0(FP),K
C	40(K),M;N	M,ab;A	K,E;C	100a,K;A	f,G;aa:C	K,80(E);A	G,E
C E,r0+16(FP)
Z(c)
ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:C	88a,X;J	X,M,S;T	M,P,P;C	100a,K;A	104a,M;ad:C	S,88a;C	P,80a;D	S,X;q(F)(X),X;AJ$31,X,ae;r$255,X,X;R$58,X;s	ag;A$1,W;C	W,(F)(M);Q	af;ae:A$4,P;C	P,(F)(M);T$20,K,I;A	H,E;A	S,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,ak
A	m+0(FP),H
A	E,X;af:A	H,E;A	X,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,aj;A	104a,K;C(F)(K),M;C	80a,P;R	M,P;z	ac;Q	ah;ag:A	H,E
C	l0+8(FP),G
A	112a,P;A	F,M;C	84a,F;Q	a6;ah:C	100a,K;ai:A	H,E
C	l0+8(FP),G
A	112a,P;A	f,S;A	F,M;C	84a,F;Q	a6;aj:A	H,E
C	l0+8(FP),G
C	100a,K;A	112a,P;C	88a,S;A	F,M;C	84a,F;Q	a6;ak:
A	m+0(FP),E
A	32(E),M
C	l0+8(FP),G
C	84a,F;C	100a,K;A	112a,P;C	88a,S;Q	a6

TEXT ·Fn16237(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),K;T$16,K,F;A	32(E),M;C	F,80(E);N	G,a0;A	f,G;Q	aa;a0:D	G,P;C(M)(P),S;N	S,a1;A	f,G;Q	aa;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
C	K,100a;C	F,84a;A	P,112a;C	S,92a;T$32,K,X;C	X,80(E);D	S,X;q(M)(X),X;AJ$31,X,a2;r$255,X,X;U	X,a6;T$20,K,H;D	H,H;A$1,W;C	W,(M)(H);Q	a3;a2:T$20,K,H;D	H,H;A$4,F;C	F,(M)(H);T$20,K,I;A	S,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,a5;A	E,X
A	m+0(FP),E
a3:A	X,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a4;A	H,E
C	l0+8(FP),G
C	100a,K;A	112a,P;C	92a,S;A	F,M;C	84a,F;Q	a6;a4:C	100a,K;T$20,K,M;D	M,M;C(F)(M),P;A$50000,S;R	S,P;AI	ai;A	M,104a;C	92a,S;J	P,S,S;A$50000,X;T	P,X,P;Q	ad;a5:
A	m+0(FP),E
A	32(E),M
C	l0+8(FP),G
C	84a,F;C	100a,K;A	112a,P;C	92a,S;a6:C	F,80(E);U	S,a9;C(M)(P),H;R	H,S;k	a7;A	f,G;Q	aa;a7:C	S,96a;T	H,S,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15577(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ab;A	32(H),M;N	E,a8
C	l0+8(FP),P
J$8,P,S;D	S,S;A$15,X;C	X,(M)(S);J$12,P,P;D	P,P;C(M)(P),P;U	P,a8;C	E,76a;J$132,P,S;D	S,S;C(M)(S),G;J$128,P,S;D	S,S;C(M)(S),M;J$136,P,K;A	H,E;A	f,I;A	M,H;A$12,F;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),P;N	P,ab;A	32(M),G;C	76a,E;A	M,H;A	G,M;a8:A	112a,G;C	96a,I;C	I,(M)(G);C	100a,K;A	E,G;A	H,E;Q	aa;a9:D	F,K;A$8738576,P;C	P,(M)(K);A$7,I;A$9742251,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn16140(SB)
A	m+0(FP),K
C	40(K),M;N	M,ab;A	K,E;C	100a,K;A	f,G;aa:C	K,80(E);A	G,E
C E,r0+16(FP)
Z(c)
ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:C	88a,X;J	X,M,S;T	M,P,P;C	100a,K;A	104a,M;ad:C	S,88a;C	P,80a;D	S,X;q(F)(X),X;AJ$31,X,ae;r$255,X,X;U	X,ag;A$1,W;C	W,(F)(M);Q	af;ae:A$4,P;C	P,(F)(M);T$20,K,I;A	H,E;A	S,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AJ$31,E,ak
A	m+0(FP),H
A	E,X;af:A	H,E;A	X,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,aj;A	104a,K;C(F)(K),M;C	80a,P;R	M,P;z	ac;Q	ah;ag:A	H,E
C	l0+8(FP),G
A	112a,P;A	F,M;C	84a,F;Q	a6;ah:C	100a,K;ai:A	H,E
C	l0+8(FP),G
A	112a,P;A	f,S;A	F,M;C	84a,F;Q	a6;aj:A	H,E
C	l0+8(FP),G
C	100a,K;A	112a,P;C	88a,S;A	F,M;C	84a,F;Q	a6;ak:
A	m+0(FP),E
A	32(E),M
C	l0+8(FP),G
C	84a,F;C	100a,K;A	112a,P;C	88a,S;Q	a6

TEXT ·Fn16721(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;D	K,K;C	f,(M)(K);J$12,H,K;D	K,K;J$2492,G,P;D	P,P;D	F,F;C(M)(K),K;C	K,100a;C(M)(P),K;C	K,96a;A	I,G;A	F,I;A$1,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A	32(F),K
C	l2+16(FP),M
J$4,M,M;D	M,M;D(K)(M),I;A	F,E
C	l1+12(FP),G
A$2,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A	F,E
C	l1+12(FP),G
A$2,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a0;A	H,F;Q	a3;a0:A	32(H),F
C	l0+8(FP),K
J$2484,K,M;D	M,M;C(F)(M),I;U	I,a1;A	H,E
C	l1+12(FP),G
A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18855(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A	F,H
C	l0+8(FP),K
a1:C	100a,F;J$1024,F,M;C	96a,P;R$0,P;v	NE,M,F,I;N	I,a2;A$1,E;Q	a6;a2:A	H,E
C	l1+12(FP),G
C	l4+24(FP),H
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18856(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A$1,E;Q	a6;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9125522,G;A$1578,I;A$8496847,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4
C	l0+8(FP),G
A$80,I;A$786691,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn16699(SB)
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	f,E;a6:
C E,r0+32(FP)
Z(c)

TEXT ·Fn16793(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;J$2252,G,K;D	K,K;Y(F)(K),M;U	M,a7
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	K,96a;R$128,H;k	a0;J$60,G,M;D	M,M;C(F)(M),M;N	M,a0;J$2284,G,M;D	M,M;C(F)(M),M;U	M,a0;J$2436,G,M;D	M,M;C(F)(M),F;N	F,a0;A E,8a;V(G,I),16a;O ·gcasmFwdFn16749(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;R$2,E;AW	a6;A	H,E
C	l1+12(FP),I
a0:A	I,G;A$1,I;A$2,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A	F,E
C	l1+12(FP),G
A$2,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a1;A	H,F;Q	a3;a1:A	32(H),F;A	96a,K;Y(F)(K),I;A	H,E
C	l1+12(FP),G
A$1,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a3;A	F,E
C	l1+12(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;U	E,a2;A$1,E;Q	a6;a2:A	I,F;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9121362,G;A$148,I;A$8762476,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4
C	l0+8(FP),G
A$80,I;A$786691,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),M
C	40(M),M;U	M,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	f,E;a6:
C E,r0+32(FP)
Z(c)
a7:A$2,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn1689(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
A	32(E),K;C	80(E),M;T$16,M,P;C	P,80(E);D	G,S;C(K)(S),X;N	X,a0;A	f,X;Q	a2;a0:D	X,X;C(K)(X),X;N	X,a1;A	f,X;Q	a2;a1:D	X,X;C(K)(X),X;a2:AJ$63,I,a9;U	X,a9
A	E,m+0(FP)
C	G,l0+8(FP)
A	I,l1+16(FP)
C	H,l2+24(FP)
C	M,80a;C	P,84a;A	S,112a;C	X,92a;A	X,H;A	I,F;A	G,I;A	P,G;A E,8a;V(G,I),16a;C H,24a;A F,32a;O ·gcasmFwdFn1681(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),F;C	84a,K;D	K,K;C(F)(K),K;N	K,a6;C	92a,K;J$4,K,M;D	M,M;C(F)(M),M;R$5,M;k	a5;J$32,K,H;D	H,H;C(F)(H),G;J$8,K,H;D	H,H;C(F)(H),I;J$16,K,H;D	H,H;A	H,104a;J$12,K,H;D	H,H;A	H,96a;A E,8a;V(G,I),16a;O ·gcasmFwdFn15112(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;A	104a,K;C	E,(F)(K);A	96a,K;C	E,(F)(K);N	E,a3;C	92a,K;J$40,K,M;D	M,M;C	f,(F)(M);Q	a4;a3:J$40,E,K;D	K,K;C(F)(K),K;C	92a,M;J$40,M,P;D	P,P;C	K,(F)(P);A	M,K;a4:A	H,E;a5:J$12,K,M;D	M,M;C(F)(M),K;a6:C	80a,M;T$8,M,P;D	P,P;A(F)(P),P;t$0,P;AQ	a8;N	K,ad;Q	a8;a7:
Z(c)
a8:N	K,aa
C	l2+24(FP),H
A	F,K;a9:J$8,H,G;D	G,G;A$1,I;C	I,(K)(G);Q	ab;aa:C	K,88a;A	112a,M;C(F)(M),H;A	K,G
C	l2+24(FP),I
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn1735(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7
C	l0+8(FP),G
C	88a,I
A	l1+16(FP),H
C	l2+24(FP),F
A E,8a;V(G,I),16a;A H,24a;C F,32a;O ·gcasmFwdFn1682(SB)
A	m+0(FP),K
C	40(K),M;N	M,a7;A	K,E;C	80a,M;ab:C	M,80(E)
Z(c)
ac:T$1,P,P;ad:J$24,K,K;D	K,K;C(F)(K),K;t$2,P;AW	a8;N	K,ac;Q	a8

TEXT ·Fn16951(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;J$2636,G,F;D	F,F;C(H)(F),H;N	H,a5
A	E,m+0(FP)
C	G,l0+8(FP)
A	F,80a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn16317(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;U	E,a4;A	H,E;A E,8a;O ·gcasmFwdFn17984(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),H;A	80a,F;C	E,(H)(F);N	E,a0;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A$9133899,G;A$2823,I;A$9153441,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1
C	l0+8(FP),G
A$80,I;A$786691,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),M
C	40(M),M;N	M,a1;A	f,E
C E,r0+16(FP)
Z(c)
a0:
C	l0+8(FP),F
J$296,F,F;D	F,F;C(H)(F),I;A	E,H;A	G,E;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn17999(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;N	E,a3;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A$9133899,G;A$2828,I;A$9153441,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1
C	l0+8(FP),G
A$80,I;A$786691,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),E
C	40(E),M;N	M,a1;A	32(E),I;A	80a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	32(I),G;A	80a,I;C	f,(G)(I);A	f,E
C E,r0+16(FP)
Z(c)
a3:A$1,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn17012(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),M;C	80(E),P;C	P,92a;T$16,P,F;C	F,80(E);D	I,S;A	S,112a;C(M)(S),S;T$4,P,X;D	X,X;A	X,104a;C	S,(M)(X);T$4,P,G;C	G,100a;T$8,P,I;T$12,P,M;A	H,K;A	M,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn17043(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a3;AH$7,E,a0;A$102,E;Q	a1;a0:A	32(M),F;C	92a,K;T$12,K,P;D	P,P;C(F)(P),P;R$6,P;s	a2;A$116,E;a1:C	E,96a;A	M,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$9122547,G;A$242,I;A$9197158,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$13,G;C	96a,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a3;A	f,E;Q	a6;a2:T$8,K,K;D	K,K;C(F)(K),H;A	M,E
C	l0+8(FP),G
C	100a,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17013(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:N	E,a5;A	F,K;A	f,E;Q	a6;a5:A	32(F),G;A	104a,I;C(G)(I),I;A	112a,H;C	I,(G)(H);A	F,K;a6:C	92a,G;C	G,80(K)
C E,r0+24(FP)
Z(c)

TEXT ·Fn17142(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;A E,8a;C G,16a;O ·gcasmFwdFn19055(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;U	E,a7;C	E,64a;A	I,E;A$24126696,G;A E,8a;C G,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;U	E,a4;C	E,68a;A	32(I),H
C	l1+12(FP),F
AD$1,F;s	a3;J$4,E,K;D	K,K;A	K,80a;C(H)(K),M;N	M,a1;A	I,E;A$24126376,G;A E,8a;C G,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),H;A	80a,F;C	E,(H)(F);N	E,a0;C	68a,G;D	G,F;C	f,(H)(F);Q	a5;a0:C	68a,E;a1:D	E,F;A	F,72a;C(H)(F),G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn17014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),F;A	72a,K;C	64a,M;C	M,(F)(K)
C	l1+12(FP),G
U	G,a2;A	80a,K;C(F)(K),F;A	G,I
C	l2+16(FP),H
A	F,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17036(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6;C	68a,E
C E,r0+24(FP)
Z(c)
a2:C	68a,E
C E,r0+24(FP)
Z(c)
a3:D	E,F;A	F,80a;C(H)(F),G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn17014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),I;A	80a,H;C	64a,F;C	F,(I)(H);C	68a,H;J$4,H,H;D	H,H;A	H,80a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn17124(SB)
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),G;A	80a,I;C	f,(G)(I);C	68a,E
C E,r0+24(FP)
Z(c)
a4:A	E,G;a5:A	I,E;A$24126696,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn17094(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:A	f,E
C E,r0+24(FP)
Z(c)
a7:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn17182(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;A$32,G;A$9130557,I;A$47,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a0;A	f,H;Q	a2;a0:C	E,76a;A	32(F),K;D	E,M;A$4096,G;C	G,(K)(M);A	F,E;A$9130557,I;A$52,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),K;C	76a,G;J$8,G,M;D	M,M;C	E,(K)(M);N	E,a1;A	F,E;A$9130557,I;A$54,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4;A	f,E
C E,r0+16(FP)
Z(c)
a1:A	M,80a;J$4,G,M;D	M,M;A$4096,G;C	G,(K)(M);A	F,E;A$9130557,I;A$58,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),K;C	76a,M;J$20,M,P;D	P,P;C	E,(K)(P);U	E,a3
C	l0+8(FP),G
J$40,G,I;D	I,I;C	M,(K)(I);J$20,G,I;D	I,I;A$1,H;C	H,(K)(I);J$28,G,G;D	G,G;C	f,(K)(G);a2:A	H,E
C E,r0+16(FP)
Z(c)
a3:A	80a,M;C(K)(M),G;A	F,E;A$9130557,I;A$60,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;C	76a,G;A$9130557,I;A$61,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn17258(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a2
C	G,l0+8(FP)
AH$31,I,a0;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;A	E,I
A	m+0(FP),E
a0:C	I,68a;A$24127388,G;A E,8a;C G,16a;O ·gcasmFwdFn17197(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;N	E,a1;A	f,E
C E,r0+16(FP)
Z(c)
a1:A	32(I),G;J$40,E,I;D	I,I;C(G)(I),I;D	I,H;C(G)(H),H;J$8,H,F;J$4,H,K;D	K,K;J$4,I,I;D	I,I;D	F,F;C	68a,M;C	M,(G)(F)
C	l0+8(FP),P
C	P,(G)(K);D	H,H;C	M,(G)(H);C(G)(I),I;A(G)(F),F;J$8,I,K;D	K,K;A	F,(G)(K);A(G)(H),H;D	I,I;A	H,(G)(I);J$36,E,I;D	I,I;C	f,(G)(I);J$28,E,I;D	I,I;C(G)(I),H;AT$512,H,H;C	H,(G)(I)
C E,r0+16(FP)
Z(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$9126314,G;A$90,I;A$8863616,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$32,G;A$786690,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn17449(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;T$16,F,K;C	K,80(E);u	56(E),(K,M);C	G,P;t	M,P;z	ac;J	P<<4,K,K;u(K),(K,y);A	Ty5(SB),G;t	G,K;k	ab
A	E,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,72a;A	P,96a;A(y),F;A	H,G;A	f,I;O(F)
A	m+0(FP),H
C	40(H),F;N	F,a5;R$0,E;AU	a0;A	f,E;Q	a4;a0:C	E,92a;A	E,G;A$9124952,I;A	H,E;A$44,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;N	E,a1;A	F,H;A	f,E;Q	a4;a1:A	32(F),H;C	72a,K;T$4,K,M;D	M,M;C	E,(H)(M);u	56(F),(H,M);A	96a,P;t	M,P;z	aa;J	P<<4,H,H;u(H),(H,y);A	Ty5(SB),G;t	G,H;k	a9;C	E,88a;A(y),H;T$4,K,I;A	F,E
C	l2+16(FP),G
O(H)
A	m+0(FP),E
C	40(E),H;N	H,a5
C	l1+12(FP),G
C	88a,I;C	92a,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;C	92a,K;R	K,E;s	a2;A	f,G;Q	a7;a2:A$1,E;a3:C	E,76a;A	F,E;C	88a,G;A$9124952,I;A$62,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,H;C	76a,E;a4:C	72a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)
a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:C	84a,G;a7:R$0,E;AQ	a8;J	E,G,M;C	M,84a;T	E,K,H;C	H,80a;C	88a,K;J	K,M,I;A	F,E
C	l1+12(FP),G
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;C	80a,K;R	K,E;k	a6;Q	a2;a8:A	f,E;Q	a3;a9:A	H,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	K,E;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);AN$0

TEXT ·Fn17563(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;A$128,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17205(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;AJ$31,E,a0;A	32(K),M
C	l2+16(FP),P
D	P,P;A	P,80a;C	f,(M)(P)
C	l1+12(FP),S
D	S,S;A	S,72a;C	f,(M)(S);A	f,E;Q	a2;a0:A$-1,E
C E,r0+24(FP)
Z(c)
a1:A	80a,P;A	72a,S;A	K,M;A	I,E;A	H,K;a2:C	E,68a;C(M)(P),X;A$10240,W;J	X,W,I;C	I,(M)(P);C(M)(S),G;A	K,E;A$9132289,H;A$965,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18828(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;A	32(K),F;U	E,a4;A	72a,M;C	E,(F)(M);C	68a,F;J	E,F,I;A	K,E
C	l0+8(FP),G
A$10240,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17207(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;R$0,E;AQ	a3;C	E,64a;A	F,E
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn17216(SB);C 24a,E;C	68a,I;C	64a,H;J	H,I,I
A	m+0(FP),H
C	40(H),F;N	F,a6;A	32(H),K;R$1,E;k	a1;A	80a,G;C	I,(K)(G);A$1,E
C E,r0+24(FP)
Z(c)
a3:A	32(F),K;Q	a5;a4:A	F,K
A	m+0(FP),F
a5:A	72a,M;C(K)(M),G;A	F,E;A$9132289,I;A$980,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;N	K,a6;A	32(F),G;A	72a,I;C	f,(G)(I);Q	a0;a6:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn1757(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$24,G,H;D	H,H;A	H,112a;C(I)(H),H;J$16,G,F;D	F,F;C(I)(F),I;MVN	I,I;AE$30,I,$1,I;T	I,H,I;AS$4,I,I;J$72,I,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),F;J$16,E,K;D	K,K;A	f,(F)(K);J$8,E,M;D	M,M;A	f,(F)(M);D	E,M;A	f,(F)(M);A	·_consts+112(SB),M;C(F)(M),M
C	l0+8(FP),G
A	G,H;Q	a2;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	P,G;a2:D	G,P;Y(F)(P),P;R$1,P;k	a3;J$364,G,P;D	P,P;C(F)(P),P;J$84,P,P;D	P,P;C(F)(P),P;R	M,P;s	a4;a3:J$8,G,P;D	P,P;C(F)(P),P;N	P,a1;a4:C	E,80a;A	K,104a;J$4,G,M;D	M,M;C(F)(M),G;C	G,84a;J$8,G,M;D	M,M;A(F)(M),P;Ah	P,a5;A	M,96a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),F;A	96a,I;A(F)(I),P;C	80a,E;C	84a,G
A	m+0(FP),I
C	l0+8(FP),H
A	104a,K;a5:u	·_consts+120(SB),(M,S);C(F)(M),M;C(F)(S),S;AT	P,S,S;J	S<<2,M,S;D	S,S;C(F)(S),S;AD$1,S;s	a6;J	M,S,S;J$24,S,X;D	X,X;C(F)(X),X;R	G,X;s	am;C	M,72a;A	P,88a;Q	an;a6:A	f,G;a7:U	G,a8;D	G,M;C(F)(M),M;Q	a9;a8:A	f,M;a9:C	M,(F)(K);J$24,E,G;C	G,68a;A	I,E;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),H
C	40(H),F;N	F,a0;A	32(H),G;C	80a,I;J$48,I,H;D	H,H;C	f,(G)(H);A	112a,H;C(G)(H),H;U	H,ad
C	l0+8(FP),F
J$19,F,K;D	K,K;Y(G)(K),K;AH$1,K,aa;J$216,F,K;D	K,K;C(G)(K),K;N	K,ab;aa:J$32,F,K;Q	ac;ab:A	·_consts+136(SB),M;C(G)(M),M;J	K,M,M;D	M,M;C(G)(M),K;ac:D	K,K;C(G)(K),K;D	F,F;Y(G)(F),F;J$56,I,I;J	H<<4,K,M;R$1,F;k	ak;r$3,H,F;N	F,ai;Q	ae;ad:C	68a,E
C E,r0+16(FP)
Z(c)
ae:T$1,H,H;r$268435455,H,H;R$3,H;z	ag;Q	ad;af:J$64,I,I;A	H,K;ag:J$8,K,H;D	H,H;A(G)(H),H;J$8,I,F;D	F,F;A	H,(G)(F);D	K,H;A(G)(H),H;D	I,F;A	H,(G)(F);J$24,K,H;D	H,H;A(G)(H),H;J$24,I,F;D	F,F;A	H,(G)(F);J$16,K,H;D	H,H;A(G)(H),H;J$16,I,F;D	F,F;A	H,(G)(F);J$40,K,H;D	H,H;A(G)(H),H;J$40,I,F;D	F,F;A	H,(G)(F);J$32,K,H;D	H,H;A(G)(H),H;J$32,I,F;D	F,F;A	H,(G)(F);J$48,K,H;D	H,H;A(G)(H),H;J$48,I,F;D	F,F;A	H,(G)(F);J$56,K,H;D	H,H;A(G)(H),H;J$56,I,F;D	F,F;A	H,(G)(F);J$64,K,H;R	H,M;k	af;Q	ad;ah:T$1,F,F;ai:J$8,K,P;D	P,P;A(G)(P),P;J$8,I,S;D	S,S;A	P,(G)(S);D	K,P;A(G)(P),P;D	I,S;A	P,(G)(S);J$16,I,I;J$16,K,K;R$1,F;k	ah;Q	ae;aj:J$16,I,I;A	H,K;ak:J$4,K,H;D	H,H;C(G)(H),H;D	K,F;C(G)(F),F;J$8,K,P;D	P,P;C(G)(P),P;J$8,I,S;D	S,S;C	P,(G)(S);J$4,I,S;D	S,S;C	H,(G)(S);D	I,H;C	F,(G)(H);AG$65280,P;s	al;D	F,H;C(G)(H),F;J$1,F,F;C	F,(G)(H);al:J$12,K,H;D	H,H;C(G)(H),H;J$12,I,F;D	F,F;C	H,(G)(F);J$16,K,H;R	H,M;k	aj;Q	ad;am:A	S,G;Q	a7;an:J$16,S,W;D	W,W;A(F)(W),W;t	W,P;k	ao;U	X,ao;J$16,X,W;D	W,W;C(F)(W),W;J$16,G,d;D	d,d;C(F)(d),d;R	W,d;k	ao;C	S,76a;J$20,X,F;J$20,G,K;A	I,E;A	F,G;A	K,I;A	W,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,aq;C	80a,E;C	84a,G;A	F,I
C	l0+8(FP),H
C	72a,M;A	88a,P;C	76a,S;A	K,F;A	104a,K;ao:J$12,S,S;D	S,S;C(F)(S),S;AD$1,S;s	ap;J	M,S,S;J$24,S,X;D	X,X;C(F)(X),X;R	G,X;k	an;Q	am;ap:A	f,G;Q	a7;aq:C	80a,E;A	F,I
C	l0+8(FP),H
A	K,F;C	76a,S;A	104a,K;Q	am

TEXT ·Fn17673(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
q(E),AV;A E,8a;V(G,I),16a;O ·gcasmFwdFn17777(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;N	E,a2;A	32(H),F
C	l1+12(FP),K
J$16,K,M;D	M,M;C(F)(M),M;U	M,a1;J$12,M,P;D	P,P;C(F)(P),P;A	·_consts+968(SB),S;C(F)(S),S;R$0,P;A$-1,X;A$1,E;v	NE,X,E,W;R	P,S;k	aa;J$4,M,S;D	S,S;C(F)(S),S;A	·_consts+976(SB),d;C(F)(d),d;R	S,d;Aa	aa;R$0,P;v	NE,E,X,P;R	S,d;AU	ab;R$0,S;AQ	a0;D	M,M;C(F)(M),M;A	·_consts+984(SB),X;C(F)(X),X;J	S<<2,M,M;J	S<<2,X,X;T$4,M,M;T$4,X,X;J$1,S,S;Q	ad;a0:A	f,G;Q	a4;a1:A$1,E;A$1,G;Q	a4;a2:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$9127586,G;A$326,I;A$8586123,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,G;A$106,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;A	f,E
C E,r0+32(FP)
Z(c)
a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:N	G,a9
C	l2+16(FP),G
U	G,a5;J$8,K,K;D	K,K;C(F)(K),I;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;U	E,a8;A	32(H),F
C	l2+16(FP),K
J$12,K,K;D	K,K;C	f,(F)(K);A$1,E
C	l1+12(FP),K
a5:
C	l3+20(FP),G
U	G,a6;J$12,K,K;D	K,K;C(F)(K),I;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;U	E,a7;A	32(H),G
C	l3+20(FP),I
J$12,I,I;D	I,I;C	f,(G)(I);A$1,E;a6:
C E,r0+32(FP)
Z(c)
a7:A	f,E
C E,r0+32(FP)
Z(c)
a8:A	f,E
C E,r0+32(FP)
Z(c)
a9:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$9127586,G;A$331,I;A$8586123,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,G;A$786689,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;A	f,E
C E,r0+32(FP)
Z(c)
aa:A	W,G;Q	a4;ab:A	P,W;Q	aa;ac:T$4,M,M;T$4,X,X;ad:D	M,d;C(F)(d),d;D	X,g;C(F)(g),g;R	d,g;AW	aa;AI	ab;T$1,S,S;R$2,S;AP	ac;A	f,G;Q	a4

TEXT ·Fn17724(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;C	80(E),K;T$16,K,M;C	M,80(E);T$4,K,P;D	P,P;C	f,(F)(P);T$4,K,P;R$4,K;s	a0;J$8,G,S;D	S,S;C(F)(S),X;J$8,X,X;D	X,X;C(F)(X),X;D	P,W;C	X,(F)(W);C(F)(S),S;D	S,S;C(F)(S),S;T$8,K,X;D	X,X;C	S,(F)(X);a0:C	K,72a;C	P,76a;R$16,K;s	a1;J$4,G,S;D	S,S;C(F)(S),S;D	M,X;C	S,(F)(X);a1:
A	E,m+0(FP)
D	M,K;C(F)(K),G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17723(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;C	72a,M;T$12,M,P;D	P,P;C	E,(K)(P);N	E,a2;A	f,I;Q	a4;a2:A	P,80a;T$8,M,P;D	P,P;C(K)(P),H;T$12,M,G;A	F,E;C	76a,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17699(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;U	E,a3;A	32(F),G;A	80a,I;C(G)(I),G;Q	a7;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$9132419,G;A$833,I;A$9365942,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$16,G;A$142,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),I;A	80a,H;C(I)(H),I;A	E,F;a4:A	F,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn17726(SB)
A	m+0(FP),I
C	40(I),H;U	H,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	I,F;A	f,G;a7:C	72a,I;C	I,80(F);A	G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn18169(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
q(E),AV;U	H,a6;A	32(E),F;D	I,K;q(F)(K),K;AJ$31,K,a6
C	M,l5+28(FP)
D	G,K;A	K,80a;C(F)(K),F;C	F,76a;N	F,a0
C	I,l1+12(FP)
C	H,l2+16(FP)
A E,8a;O ·gcasmFwdFn17308(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a7;A	32(G),F;A	80a,K;C	E,(F)(K);U	E,a5
C	l1+12(FP),I
C	l2+16(FP),H
A	E,F;A	G,E;a0:A	I,G;A	H,I;A	F,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17317(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;C	76a,I;AT	E,I,I;N	I,a4;A	32(F),I;A	80a,H;C(I)(H),G;U	G,a3
C	l5+28(FP),K
J$20,K,K;D	K,K;Y(I)(K),I;AH$0,I,a1;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),I
C	40(I),H;N	H,a7;A	32(I),G;Q	a2;a1:A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),I
C	40(I),H;N	H,a7;A	32(I),G;a2:A	80a,I;C	f,(G)(I);a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:R$0,E;AB	NE,E
C E,r0+32(FP)
Z(c)
a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A$9126178,G;A$122,I;A$8821490,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$13,G;A$219,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a8;a7:A	f,E
C E,r0+32(FP)
Z(c)
a8:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn1820(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,76a;T$16,P,S;C	S,80(E);J$28,G,X;D	X,X;J$27,G,W;D	W,W;Y(M)(W),W;C(M)(X),I;AH$3,W,a0;A$10,G;A	f,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;U	P,a3;Q	a4;a0:
C	G,l0+8(FP)
C	S,100a;C	I,96a;J$48,G,H;C	H,84a;R$0,I;v	NE,H,f,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn1821(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a1;A	H,M;Q	a3;a1:A	32(H),I
C	l0+8(FP),F
J$16,F,F;D	F,F;C(I)(F),I;T$80,I,G;C	G,92a;A	H,E;A E,8a;C G,16a;O ·gcasmFwdFn1813(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;C	96a,G;U	G,a2;A	32(E),F;C	84a,I;Q	a6;a2:C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn1822(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	I,M;a3:C	76a,E;C	E,80(M)
Z(c)
a4:
Z(c)
a5:A	32(E),K;T$1,F,G;C	88a,M;J$16,M,I;A	K,F;a6:C	I,88a;C	G,80a;D	I,K;C(F)(K),I;C	100a,H;D	H,K;C	I,(F)(K);J$4,I,K;D	K,K;C(F)(K),K;r$64,K,K;C	76a,M;T$8,M,M;D	M,M;R$0,K;A$6,K;A$262,P;v	NE,K,P,K;C	K,(F)(M);C	92a,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13284(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a4;C	80a,F;R$1,F;k	a5;Q	a2

TEXT ·Fn18340(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;C	80(E),S;T$32,S,X;C	X,80(E);A	·_consts+992(SB),X;Y(P)(X),X;T$8,S,W;D	W,W;q	X,(P)(W);A	·_consts+1000(SB),X;A(P)(X),X;T$16,S,W;D	W,W;A	X,(P)(W);R$255,K;AZ	a0;A	f,G;Q	a8;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
C	S,76a;T$17,S,F;D	F,F;q	K,(P)(F);T$18,S,F;D	F,F;R$0,H;AB	NE,K;q	K,(P)(F);A$9376737,I;A	M,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18003(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a1;A	F,E;C	76a,S;A	f,G;Q	a8;a1:C	E,80a
C	l1+12(FP),G
A	E,I;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn17991(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;N	E,a2;A	f,I;Q	a5;a2:C	76a,F;T$16,F,I;A	H,E
C	l1+12(FP),G
A$8,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a3;A	F,H;A	f,I;Q	a5;a3:C	76a,K;T$18,K,I;A	F,E
C	l1+12(FP),G
A$2,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a4;A	F,H;A	f,I;Q	a5;a4:A	F,E
C	l1+12(FP),G
C	l3+20(FP),I
C	l4+24(FP),H
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;R$0,E;CSETM	NE,I;A	F,H;a5:C	I,84a;A	H,E;C	80a,G;A E,8a;C G,16a;O ·gcasmFwdFn17981(SB)
A	m+0(FP),I
C	40(I),H;U	H,a7;a6:A	f,E
C E,r0+32(FP)
Z(c)
a7:A	I,E;C	76a,S;C	84a,G;a8:C	S,80(E);A	G,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn18367(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	ac;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	32(E),I;T$32,F,H;C	H,80(E);J$12,G,G;D	G,G;C(I)(G),G;C	G,88a;A E,8a;O ·gcasmFwdFn18877(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a7;N	E,a1;A	f,E;Q	a9;a1:C	E,92a;A	32(G),K;C	88a,M;J$72,M,P;D	P,P;A	P,96a;C(K)(P),F;J$9,M,H;A$9137268,I;A	E,K;A	G,E;A	K,G;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18886(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;N	E,a2;A	f,E;A	f,G;Q	a6;a2:A	32(K),M;C	88a,P;J$68,P,P;D	P,P;C(M)(P),H;N	H,a3;A$2,E;Q	a5;a3:A	96a,P;C(M)(P),F;A	K,E;C	92a,G;A$8438167,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18886(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;N	E,a4;A	f,E;A	f,G;Q	a6;a4:A$3,E;a5:C	E,76a;A	K,E;C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn18887(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a7;u	56(I),(F,K)
C	l2+16(FP),M
t	K,M;z	ab;J	M<<4,F,F;u(F),(F,y);A	Ty0(SB),G;t	G,F;k	aa;C	E,72a;A(y),F
C	l1+12(FP),G
A	E,H;A	I,E;C	76a,I;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a7;A	F,K;A	E,G;C	72a,E;a6:C	G,80a;C	E,84a;A	K,E;C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn18878(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn18935(SB)
A	m+0(FP),I
C	40(I),H;U	H,a8;a7:A	f,E
C E,r0+32(FP)
Z(c)
a8:A	I,G;C	80a,E;a9:C	80(G),I;J$32,I,I;C	I,80(G)
C E,r0+32(FP)
Z(c)
aa:A	F,E;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn18556(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),I;J$24,H,H;D	H,H;A	H,80a;C(I)(H),G;C	G,76a;A E,8a;C G,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;R$408,E;k	a1;A	I,E;C	76a,G;A E,8a;C G,16a;O ·gcasmFwdFn18493(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;U	E,a0;A	32(I),H;J$8,E,F;D	F,F;C(H)(F),G;U	G,a0;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn17770(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F
C	l2+16(FP),H
J$32,H,K;D	K,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),K;R$1,K;k	a3;A	80a,K;C	f,(F)(K);J$20,H,K;D	K,K;C	E,(F)(K);A	I,E
C	l0+8(FP),G
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a2
C E,r0+24(FP)
Z(c)
a0:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$9131175,G;A$1852,I;A$8967593,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$6,G;A$163,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a2;A	f,E
C E,r0+24(FP)
Z(c)
a1:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$9131175,G;A$1859,I;A$8967593,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$6,G;A$224,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn18613(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	al;a0:A	32(E),F;T$16,H,K;C	K,80(E);T$4,H,K;D	K,K;A$-1,M;C	M,(F)(K);T$8,H,P;D	P,P;C	M,(F)(P);J$48,I,M;D	M,M;C(F)(M),S;N	S,a1;A$1,G;Q	ai;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,68a;A	K,96a;A	P,88a;A	M,80a;U	G,a4;D	G,S;C(F)(S),F;U	F,a4;Q	a3;a2:A	F,G;A	H,F;a3:C	G,76a;A$8803965,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a5
A	m+0(FP),E
A	32(E),H;C	76a,F;J$20,F,F;D	F,K;C(H)(K),H;N	H,a2
C	l0+8(FP),G
C	l1+12(FP),I
C	68a,H;A	96a,K;A	80a,M;A	88a,P;a4:A	f,F;Q	a6;a5:
A	m+0(FP),E
C	l0+8(FP),G
C	l1+12(FP),I
C	68a,H;A	96a,K;A	80a,M;A	88a,P;C	76a,F;a6:N	F,a7;A	f,G;Q	ai;a7:T$4,H,I;A	F,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn18895(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ag;N	E,a8;A	H,E;C	68a,H;A	f,G;Q	ai;a8:
C	l0+8(FP),E
U	E,ab;A	32(H),F;D	E,K;C(F)(K),F;U	F,ab;Q	aa;a9:A	F,E;A	H,F
A	m+0(FP),H
aa:C	E,72a;A	H,E;A$8730247,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,ac
A	m+0(FP),E
A	32(E),H;C	72a,F;J$20,F,F;D	F,K;C(H)(K),H;N	H,a9;A	E,H;ab:A	f,E;Q	ad;ac:
A	m+0(FP),H
C	72a,E;ad:N	E,ae;A	H,E;C	68a,H;A	f,G;Q	ai;ae:C	68a,F;T$8,F,I;A	E,G;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn18895(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ag;N	E,af;A	H,E;C	68a,H;A	f,G;Q	ai;af:A	32(H),F
C	l1+12(FP),G
J$52,G,K;D	K,K;C(F)(K),K;A	96a,M;C(F)(M),M;D	K,P;C	M,(F)(P);A	88a,M;C(F)(M),M;J$4,K,K;D	K,K;C	M,(F)(K);A	80a,K;C(F)(K),F;u	56(H),(K,M);t	M,F;z	ak;J	F<<4,K,F;u(F),(E,y);A	Ty6(SB),F;t	F,E;k	aj;A(y),I;A	H,E;O(I)
A	m+0(FP),I
C	40(I),H;U	H,ah;ag:A	f,E
C E,r0+16(FP)
Z(c)
ah:C	68a,H;A	E,G;A	I,E;ai:C	H,80(E);A	G,E
C E,r0+16(FP)
Z(c)
aj:A	F,G;A	Ty1(SB),I;O	Tsig(SB);ak:O	Tbnd(SB);al:Q	al

TEXT ·Fn18779(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;C	G,H;t$10,H;AI	ab;A$·Fn18779_jt40(SB),G;D H,AV;A(G)(AV<<3),AV;Q(AV);j$0xD28FA6FB;j$0xF2BA9CDB;j$0xF2C12A3B;Q a0;j$0xD290B85B;j$0xF2BA9D3B;j$0xF2D0AA3B;Q a1;j$0xD29F8D9B;j$0xF2BA9AFB;j$0xF2C02A3B;Q a2;j$0xD2978EFB;j$0xF2BADC9B;j$0xF2D0A19B;Q a3;j$0xD29492BB;j$0xF2BADBDB;j$0xF2D1219B;Q a4;j$0xD289607B;j$0xF2BADB3B;j$0xF2DFA19B;Q a5;j$0xD286643B;j$0xF2BADA7B;j$0xF2C0219B;Q a6;j$0xD29085FB;j$0xF2BADF7B;j$0xF2D0A19B;Q a7;j$0xD280A25B;j$0xF2BB853B;j$0xF2D6019B;Q a8;j$0xD289B5BB;j$0xF2BC2DBB;j$0xF2DB619B;Q aa;a0:A$9381857,E;Q	ac;a1:A$24244720,E
C E,r0+16(FP)
Z(c)
a2:A$9320600,E
C E,r0+16(FP)
Z(c)
a3:A$9407537,E
C E,r0+16(FP)
Z(c)
a4:A$9594737,E
C E,r0+16(FP)
Z(c)
a5:A$9332461,E
C E,r0+16(FP)
Z(c)
a6:A$9402502,E
C E,r0+16(FP)
Z(c)
a7:A$9584027,E
C E,r0+16(FP)
Z(c)
a8:
A	E,m+0(FP)
A$28161360,G;A$11625,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn19032(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a9;A	f,E
C E,r0+16(FP)
Z(c)
a9:A	32(H),G;A	·_consts+1008(SB),I;Y(G)(I),G;R$0,G;A$28161104,G;A$9332477,I;v	NE,G,I,E
C E,r0+16(FP)
Z(c)
aa:A$9055262,E
C E,r0+16(FP)
Z(c)
ab:A$8953921,E;ac:
C E,r0+16(FP)
Z(c)

TEXT ·Fn18823(SB),$80-8
L
A m+0(FP),E
q(E),AV;A$8,G;A$9132944,I;A$61,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),G;A	·_consts+1016(SB),I;C	E,(G)(I);N	E,a0;A	f,E;Q	a5;a0:A	F,E;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),I;U	E,a1;J$24,E,H;D	H,H;A$11642,F;C	F,(I)(H);a1:A	·_consts+1016(SB),H;C(I)(H),H;D	H,H;C	E,(I)(H);A	G,E;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),I;A	·_consts+1016(SB),H;C(I)(H),H;J$4,H,F;D	F,F;C	E,(I)(F);D	H,H;C(I)(H),H;U	H,a2;U	E,a2;A$1,E;A	I,G;Q	a5;a2:A	G,E;A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),I;A	·_consts+1016(SB),H;C(I)(H),H;J$4,H,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),F;A	·_consts+1016(SB),K;C(F)(K),G;A$9132944,I;A$70,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:
Z(c)
a4:A	32(F),G;A	·_consts+1016(SB),E;C	f,(G)(E);A	f,E;a5:A	·_consts+1024(SB),I;C	E,(G)(I)
Z(c)

TEXT ·Fn18916(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;J$4,G,M;D	M,M;C(K)(M),M;R	M,F;k	a3;J$16,G,M;D	M,M;C	H,(K)(M);J$8,G,M;D	M,M;C(K)(M),P;U	P,a1;J$12,G,S;D	S,S;C(K)(S),X;R	X,H;AI	a2;U	H,a0
C	H,l2+16(FP)
C	F,l3+20(FP)
A	K,80a;A	M,72a;A	S,64a;A	P,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
C	l2+16(FP),H
C	l3+20(FP),F
A	80a,K;A	72a,M;A	64a,S;a0:R$4,F;k	a1;C(K)(S),G;R	G,H;z	a1;C(K)(M),G;J	H,G,G;D	G,G;q	f,(K)(G);a1:A$1,E
C E,r0+24(FP)
Z(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9123201,G;A$1429,I;A$8802288,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$15,G;A$116,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;A	f,E
C E,r0+24(FP)
Z(c)
a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9123201,G;A$1422,I;A$8802288,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$15,G;A$129,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn18926(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),M;C	80(E),P;T$16,P,S;C	S,80(E);T$8,P,S;D	S,S;C	f,(M)(S);T$12,P,X;D	X,X;C	f,(M)(X);N	G,a0;A$-1,G;Q	a7;a0:
A	E,m+0(FP)
C	P,92a;J$8,G,W;D	W,W;C(M)(W),W;N	W,a1;A	f,G;A	f,S;Q	a4;a1:J$12,G,W;D	W,W;C(M)(W),W;N	W,a2;A	f,G;A	f,S;Q	a4;a2:
C	I,l1+12(FP)
C	H,l2+16(FP)
A	S,112a;A	X,104a;T$4,P,S;D	S,S;C	f,(M)(S);T$8,P,I;T$4,P,H;T$12,P,F;A$5,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn18913(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a5;N	E,a3;A	M,E;C	92a,P;A	f,G;Q	a7;a3:A	32(M),K;A	104a,P;C(K)(P),P;A	112a,S;C(K)(S),S;A	M,E
C	l1+12(FP),I
C	l2+16(FP),H
A	K,M;A	P,G;a4:C	S,96a;C	G,100a;D	I,K;A	K,112a;C(M)(K),G;D	H,K;A	K,104a;C(M)(K),I;A$9123201,H;A$1580,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	32(K),G;A	104a,I;C	100a,H;C	H,(G)(I);A	112a,I;C	96a,H;C	H,(G)(I);A	K,E;C	92a,P;A$1,G;a7:C	P,80(E);A	G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn18930(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
q(E),AV;R$0,I;v	NE,G,f,M;U	M,a4;A	32(E),M;J$4,G,P;D	P,P;C(M)(P),P;R	P,F;k	a1;U	H,a0;J$12,G,F;D	F,F;C(M)(F),F;D	H,H;C	F,(M)(H);a0:J$8,G,G;D	G,G;C(M)(G),G;D	G,G;C(M)(G),G;D	I,I;C	G,(M)(I);A$1,E
C E,r0+32(FP)
Z(c)
a1:R	P,K;k	a3;U	H,a2;J$12,G,F;D	F,F;C(M)(F),F;D	H,H;C	F,(M)(H);a2:J$8,G,G;D	G,G;C(M)(G),G;D	I,I;C	G,(M)(I);A$1,E
C E,r0+32(FP)
Z(c)
a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$9123201,G;A$1684,I;A$8802086,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$15,G;A$129,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;A	f,E
C E,r0+32(FP)
Z(c)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$9123201,G;A$1676,I;A$8802086,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$15,G;A$786690,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn19021(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;U	G,aa
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;D	G,K;C(F)(K),K;U	K,a0;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a0:J$4,G,K;D	K,K;C(F)(K),K;U	K,a1;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a1:J$8,G,K;D	K,K;C(F)(K),K;U	K,a2;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a2:J$12,G,K;D	K,K;C(F)(K),K;U	K,a3;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a3:J$16,G,K;D	K,K;C(F)(K),K;U	K,a4;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a4:J$20,G,K;D	K,K;C(F)(K),K;U	K,a5;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a5:J$24,G,K;D	K,K;C(F)(K),K;U	K,a6;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a6:J$28,G,K;D	K,K;C(F)(K),K;U	K,a7;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),F
C	l0+8(FP),G
a7:J$32,G,K;D	K,K;C(F)(K),F;U	F,a8;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn19014(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9
C	l0+8(FP),G
a8:A$9125609,I;A$202,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,aa;a9:
Z(c)
aa:
Z(c)

TEXT ·Fn1914(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;C	F,64a;T$48,F,K;C	K,68a;C	K,80(E);D	I,M;A(H)(M),M;J$8,I,P;D	P,P;C(H)(P),P;D	G,S;A(H)(S),S;J$8,G,X;D	X,X;C(H)(X),X;A	·_consts+144(SB),W;A$2,d;C	d,(H)(W);A	·_consts+152(SB),W;C	K,(H)(W);A	·_consts+160(SB),K;T$32,F,W;C	W,(H)(K);T$24,F,K;D	K,K;C	X,(H)(K);T$32,F,K;D	K,K;A	S,(H)(K);T$8,F,K;D	K,K;C	P,(H)(K);T$16,F,F;D	F,F;A	M,(H)(F);A$27975176,G;A$27975224,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn12021(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;N	E,a3;A	32(H),F;C	64a,K;T$40,K,M;D	M,M;Y(F)(M),M;R$4,M;k	a0;C	68a,G;D	G,G;A(F)(G),G;Q	a4;a0:A	H,E;C	68a,G;A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:C	64a,K;A	E,G;Q	a4;a3:C	64a,K;A	f,G;a4:C	K,80(H);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19285(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;U	G,a0
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),I;D	G,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I
C	l0+8(FP),H
J$8,H,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19264(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I
C	l0+8(FP),H
J$4,H,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19264(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),F
C	l0+8(FP),K
J$16,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$493,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$20,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$495,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$24,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$496,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$28,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$497,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$32,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$498,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$36,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$499,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l0+8(FP),K
J$40,K,K;D	K,K;C(F)(K),G;A$9134113,I;A$500,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1
C	l0+8(FP),G
A$9134113,I;A$502,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a1;a0:
Z(c)
a1:
Z(c)

TEXT ·Fn19292(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;A$36,G;A$9127656,I;A$24,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;U	E,a4;C	E,68a;A	32(F),K;J$16,E,M;D	M,M
C	l2+16(FP),P
C	P,(K)(M);J$20,E,M;D	M,M;J$24,E,S;D	S,S
C	l3+20(FP),X
R$12288,X;A$12288,W;v	HS,W,X,X;C	X,(K)(M)
C	l1+12(FP),M
R$0,M;A$16,W;A$48,d;v	NE,W,d,W;R	W,P;v	HI,P,W,P;R	X,P;v	LO,P,X,G;C	G,(K)(S);U	M,a0;A	F,E;A$9127656,I;A$37,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),K;Q	a1;a0:A	F,E;A$9127656,I;A$39,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),K;a1:C	68a,G;D	G,M;C	E,(K)(M);N	E,a3;A	F,E;A$9127656,I;A$49,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a4;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:J$12,G,I;D	I,I
C	l1+12(FP),H
C	H,(K)(I);J$32,G,I;D	I,I
C	l0+8(FP),H
C	H,(K)(I);A	G,E
C E,r0+24(FP)
Z(c)
a4:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn19309(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;T$16,F,K;A	32(E),M;C	K,80(E);T$4,F,K;R$4,F;s	a0;J$4,I,P;D	P,P;C(M)(P),P;J$8,P,S;D	S,S;C(M)(S),S;D	K,X;C	S,(M)(X);D	P,P;C(M)(P),P;T$8,F,S;D	S,S;C	P,(M)(S);a0:
C	G,l0+8(FP)
R$12,F;s	a1;T$12,F,P;D	I,S;C(M)(S),S;D	P,P;C	S,(M)(P);a1:
A	E,m+0(FP)
C	F,64a;T$8,F,F;D	F,F;C(M)(F),H;A	f,G;A	K,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn19341(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;N	E,a2;A	f,E;Q	aa;a2:C	E,68a;A	32(F),H;C	64a,K;T$12,K,K;D	K,K;C(H)(K),I;A	E,G;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn19354(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a8;U	E,a6;A	32(H),F;C	68a,K;J$88,K,M;D	M,M;C(F)(M),P;r$-61441,P,P;C	P,(F)(M)
C	l0+8(FP),G
J$8,G,S;D	S,S;C(F)(S),X;D	X,X;C(F)(X),X;R$6,X;k	a3;A	f,E;Q	a4;a3:R$912,X;k	a5;A$4096,E;a4:AT	E,P,P;C	P,(F)(M);a5:C(F)(S),M;D	M,M;C(F)(M),I;A	H,E;A	K,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18579(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;U	E,a7;A$1,E;Q	aa;a6:A	H,F;a7:A	F,E;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn19369(SB)
A	m+0(FP),I
C	40(I),H;U	H,a9;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	I,F;A	f,E;aa:C	64a,G;C	G,80(F)
C E,r0+16(FP)
Z(c)

TEXT ·Fn19384(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;U	G,a3;A	32(E),K;J$28,G,M;D	M,M;C(K)(M),K;U	K,a2
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A	I,G;A	K,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H
C	l0+8(FP),F
J$32,F,F;D	F,F;C(H)(F),I
C	l1+12(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H
C	l0+8(FP),F
J$36,F,F;D	F,F;C(H)(F),I
C	l2+16(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H
C	l0+8(FP),F
J$40,F,F;D	F,F;C(H)(F),I
C	l2+16(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H
C	l0+8(FP),F
J$44,F,F;D	F,F;C(H)(F),I
C	l3+20(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H
C	l0+8(FP),F
J$72,F,F;D	F,F;C(H)(F),K;N	K,a0;A$-1,K;Q	a1;a0:D	K,K;C(H)(K),K;a1:R$0,K;AQ	a4;A	F,80a;C	K,68a;A	f,G;Q	a6;a2:
Z(c)
a3:
Z(c)
a4:
Z(c)
a5:A	32(E),M;A	80a,F;C	68a,K;A	H,G;A	M,H;a6:C	G,72a;C(H)(F),M;N	M,a7;A	f,M;Q	aa;a7:AH$31,G,a8;A	f,M;Q	aa;a8:D	M,P;C(H)(P),P;R	P,G;Aa	a9;A	f,M;Q	aa;a9:J$4,M,M;D	M,M;C(H)(M),M;J	G<<2,M,M;D	M,M;C(H)(M),M;aa:C	M,76a;D	M,F;C(H)(F),I
C	l1+12(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H;C	76a,F;J$4,F,F;D	F,F;C(H)(F),I
C	l2+16(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;A	32(E),H;C	76a,F;J$8,F,F;D	F,F;C(H)(F),I
C	l3+20(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,ab;C	72a,H;J$1,H,H;C	68a,F;R	H,F;k	a5;Q	a4;ab:
Z(c)

TEXT ·Fn19444(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a0;A	32(E),F;D	G,K;C(F)(K),M;R$0,M;AQ	a0;J$4,G,P;D	P,P;AS$2,M,S;C(F)(P),P;T$4,S,S;A	f,H;Q	a2;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:J$4,P,P;T$4,S,S;A	X,H;a2:D	P,X;C(F)(X),X;R	X,I;s	a3;J$1,H,X;R	X,M;k	a1;Q	a0;a3:T$1,M,W;R	W,H;s	a5;U	S,a4
C	G,l0+8(FP)
A	F,80a;A	K,72a;C	X,68a;J$4,P,I;A	P,G;A	S,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
C	l0+8(FP),G
A	80a,F;A	72a,K;C	68a,X;a4:C(F)(K),M;T$1,M,H;a5:C	H,(F)(K);J$8,G,G;D	G,G;C(F)(G),I;R$0,I;AB	NE,I;R$3,M;AB	LT,H;AT	H,I,I;C	I,(F)(G);A	X,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19681(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;T$16,F,K;C	K,80(E);J$8,G,M;D	M,M;C(H)(M),M;R$2,M;s	a0;A	f,G;Q	aa;a0:J$16,G,M;D	M,M;C(H)(M),M;D	M,M;Y(H)(M),M;R$48,M;AB	NE,P;R$4,M;AB	NE,M;AG	M,P;s	a1;A	f,G;Q	aa;a1:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,76a;C	K,88a;D	G,I;C(H)(I),I;C	I,92a;A$82,G;A E,8a;C G,16a;O ·gcasmFwdFn19055(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;C	E,84a;A	I,E;A$90,G;A E,8a;C G,16a;O ·gcasmFwdFn19055(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;A	32(I),F;C	92a,K;J$12,K,M;D	M,M;C(F)(M),H;C	84a,P;J$12,P,S;D	S,S;C(F)(S),S;T	S,H,S;N	S,a3;N	H,a2;A	f,S;Q	a3;a2:C	E,80a;A	M,96a;J$16,K,K;D	K,K;C(F)(K),G;J$16,P,K;D	K,K;C(F)(K),F;A	I,E;A	F,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;A	F,I;A	96a,M;A	K,F;A	E,S;C	80a,E;C	92a,K;a3:U	S,a6;C(F)(M),H;J$12,E,M;D	M,M;C(F)(M),M;T	M,H,M;N	M,a5;N	H,a4;A	f,M;Q	a5;a4:J$16,K,K;D	K,K;C(F)(K),G;J$16,E,K;D	K,K;C(F)(K),F;A	I,E;A	F,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),I
C	92a,K;A	E,M;a5:U	M,a6;A	I,E;C	76a,F;A	f,G;Q	aa;a6:
C	l1+12(FP),E
AH$4,E,a7;A	I,E;C	76a,F;A$1,G;Q	aa;a7:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a8;A$9134241,G;A$157,I;A$8743927,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;A	32(E),K;C	92a,M;D	M,M;C(K)(M),M;C	88a,F;D	F,P;C	M,(K)(P);A$11,G;A$146,I;A$8744233,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;U	M,a9;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	K,E;C	76a,F;A$1,G;aa:C	F,80(E);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn19894(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;U	G,a2
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),I;J$20,G,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),H
C	l0+8(FP),F
J$24,F,F;D	F,F;C(H)(F),G;A$12240,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn19451(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H
C	l0+8(FP),F
J$12,F,K;D	K,K;C(H)(K),M;R$0,M;AQ	a0;A	K,80a;J$8,F,I;D	I,I;C(H)(I),I;A	f,G;Q	a5;a0:J$16,F,K;D	K,K;C(H)(K),G;U	G,a1;J$24,G,K;D	K,K;A$12242,M;C	M,(H)(K);a1:A$12237,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn19451(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),F
C	l0+8(FP),K
J$8,K,K;D	K,K;C(F)(K),G;A$9132025,I;A$646,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),G
A$9132025,I;A$647,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;N	F,a3;a2:
Z(c)
a3:
Z(c)
a4:C	76a,M;J$16,M,I;A	F,G;a5:C	I,76a;C	G,72a;D	I,I;C(H)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn20024(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),H;C	76a,F;J$4,F,F;D	F,F;C(H)(F),G;A$12241,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn19451(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),I;C	76a,H;J$8,H,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19888(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),H;C	72a,F;J$1,F,F;A	80a,K;C(H)(K),M;R	F,M;AU	a4
C	l0+8(FP),F
Q	a0

TEXT ·Fn19986(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;A$20,G;A$9131762,I;A$92,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;U	E,a6;C	E,76a;A	F,E;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),I;U	E,a0;J$24,E,H;D	H,H;A$12272,F;C	F,(I)(H);a0:C	76a,H;D	H,F;A	F,80a;C	E,(I)(F);N	E,a1;A$524303,E;A$97,I;Q	a2;a1:A	G,E;A E,8a;O ·gcasmFwdFn17400(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),I;C	76a,H;J$8,H,F;D	F,F;C	E,(I)(F);N	E,a5;A$524295,E;A$101,I;a2:C	E,72a;C	I,68a;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$9131762,G;C	68a,I;A$8436178,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$13,G;C	72a,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),I;A	80a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;C	76a,G;A$9131762,I;A$111,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:
C	l0+8(FP),G
D	G,G;C	H,(I)(G);J$4,H,G;D	G,G;A$1,E;C	E,(I)(G)
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn201(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,84a;T$16,P,S;C	S,80(E);J$28,G,S;D	S,S;C(M)(S),S;R$1,S;k	a1;J$56,G,S;D	S,S;Y(M)(S),S;J$48,G,X;R$7,S;s	a0;A$9,G;A$1,I;A$6,H;Q	a2;a0:
C	I,l1+12(FP)
D	X,H;A	·_consts(SB),F;C(M)(F),F;C(M)(H),H;C	H,80a;A	I,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H
C	l1+12(FP),F
D	F,F;C(H)(F),F;C	84a,K;T$4,K,M;D	M,M;T$8,F,F;C	F,(H)(M);T$4,K,G;C	80a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn202(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a3;A	H,E;A	f,G;A$8522032,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	F,H;Q	a3;a1:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$1,G;A	f,I;A	f,H;A	f,X;a2:A	H,F;A	X,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,a4;A	M,H;a3:C	84a,E;C	E,80(H)
Z(c)
a4:
Z(c)

TEXT ·Fn20209(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$128,G,K;J$116,G,M;D	M,M;C	K,(F)(M);J$56,G,M;D	M,M;A	M,64a;C(F)(M),P;T$1,P,P;R$1,P;AI	a0;J$80,G,P;D	P,P;Y(F)(P),P;AH$1,P,ac;a0:U	I,ab;AD$128,G;s	aa;AS$3,H,H;R$128,H;s	a2;R$256,H;k	a1;R$128,H;Q	a2;a1:R$192,H;k	a9;R$128,H;a2:k	a3;J$368,G,P;D	P,P;A$10,S;C	S,(F)(P);Q	a5;a3:R$192,H;k	a4;J$368,G,P;D	P,P;A$12,S;C	S,(F)(P);R$128,H;Q	a5;a4:J$368,G,P;D	P,P;A$14,S;C	S,(F)(P);R$128,H;a5:D	I,P;C(F)(P),P;D	K,K;J$4,I,S;D	S,S;J$132,G,X;D	X,X;J$8,I,W;D	W,W;J$136,G,d;D	d,d;J$12,I,g;D	g,g;J$140,G,n;D	n,n;Ag$16,P,w;AM	w,P,w;A$4278255360,AC;r	AC,w,w;Ag$8,P,P;AM	w>>8,P,P;C	P,(F)(K);C(F)(S),K;Ag$16,K,S;AM	S,K,S;r	AC,S,S;Ag$8,K,K;AM	S>>8,K,K;C	K,(F)(X);C(F)(W),S;Ag$16,S,X;AM	X,S,X;r	AC,X,X;Ag$8,S,S;AM	X>>8,S,S;C	S,(F)(d);C(F)(g),X;Ag$16,X,W;AM	W,X,W;r	AC,W,W;Ag$8,X,X;AM	W>>8,X,X;C	X,(F)(n);k	a6;A$-160,I;A$24399120,H;Q	ao;a6:J$16,I,W;D	W,W;C(F)(W),W;J$144,G,d;D	d,d;J$20,I,g;D	g,g;J$148,G,n;D	n,n;Ag$16,W,w;AM	w,W,w;r	AC,w,w;Ag$8,W,W;AM	w>>8,W,W;C	W,(F)(d);C(F)(g),W;Ag$16,W,d;AM	d,W,d;r	AC,d,d;Ag$8,W,W;AM	d>>8,W,W;C	W,(F)(n);R$192,H;k	a7;A$-168,I;A$24399120,H;Q	al;a7:J$24,I,W;D	W,W;C(F)(W),W;J$152,G,d;D	d,d;J$28,I,I;D	I,I;J$156,G,g;D	g,g;Ag$16,W,n;AM	n,W,n;r	AC,n,n;Ag$8,W,W;AM	n>>8,W,W;C	W,(F)(d);C(F)(I),I;Ag$16,I,W;AM	W,I,W;r	AC,W,W;Ag$8,I,I;AM	W>>8,I,I;C	I,(F)(g);R$256,H;k	a8;A$-192,H;A$24399120,W;Q	aj;a8:A	f,I;Q	ah;a9:A$-2,I;Q	ah;aa:A$-1,I;Q	ah;ab:A$-1,I;Q	ah;ac:AS$3,H,F;A	I,G;A	F,I;A	K,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn20155(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;A$12492,G;ad:
C	l0+8(FP),I
J$48,I,H;D	H,H;C	G,(K)(H);A	64a,G;C(K)(G),G;J$52,I,I;D	I,I;R$2,G;A$12493,G;v	EQ,G,f,G;C	G,(K)(I);AJ$31,E,ae;A$1,E;Q	af;ae:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,ag;A$9119439,G;A$121,I;A$8411816,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ag;A$57,G;A$101,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,ag;A	f,E;af:
C E,r0+24(FP)
Z(c)
ag:A	f,E
C E,r0+24(FP)
Z(c)
ah:A	F,K;A$12432,G;A	I,E
A	m+0(FP),F
Q	ad;ai:r$255,X,g;u	·_consts+1032(SB),(n,w);J	g<<2,n,g;D	g,g;Y(F)(g),g;J$336,d,n;D	n,n;C(F)(n),n;AE$22,X,$10,AC;r$1020,AC,AC;J	AC,w,w;D	w,w;Y(F)(w),w;AE$14,X,$18,AC;r$1020,AC,AC;u	·_consts+1048(SB),(AL,AY);J	AC,AL,AC;D	AC,AC;Y(F)(AC),AC;AE$6,X,$26,AL;r$1020,AL,AL;J	AY,AL,AL;D	AL,AL;Y(F)(AL),AL;AM	w<<24,n,n;AM	AC<<16,n,n;AM	AL<<8,n,n;AM	g,n,g;J$368,d,n;D	n,n;C	g,(F)(n);J$340,d,n;D	n,n;C(F)(n),n;AM	g,n,g;J$372,d,n;D	n,n;C	g,(F)(n);J$344,d,n;D	n,n;C(F)(n),n;AM	g,n,g;J$376,d,n;D	n,n;C	g,(F)(n);AM	I,g,I;J$380,d,d;D	d,d;C	I,(F)(d);J$32,H,H;J$4,W,W;aj:J	H,G,d;D	W,g;C(F)(g),g;AE$22,I,$10,n;r$1020,n,n;u	·_consts+1032(SB),(w,AC);J	n,w,n;D	n,n;Y(F)(n),n;AE$14,I,$18,w;r$1020,w,w;J	AC,w,w;D	w,w;Y(F)(w),w;AE$6,I,$26,AC;r$1020,AC,AC;u	·_consts+1048(SB),(AL,AY);J	AC,AL,AC;D	AC,AC;Y(F)(AC),AC;r$255,I,AL;J	AL<<2,AY,AL;D	AL,AL;Y(F)(AL),AL;AM	w<<24,P,P;AM	AC<<16,P,P;AM	AL<<8,P,P;AM	n,P,P;AM	P,g,P;J$352,d,g;D	g,g;C	P,(F)(g);AM	K,P,K;J$356,d,g;D	g,g;C	K,(F)(g);AM	K,S,S;J$360,d,g;D	g,g;C	S,(F)(g);AM	S,X,X;J$364,d,g;D	g,g;C	X,(F)(g);N	H,ai;A	f,I;Q	ah;ak:J$312,d,g;D	g,g;C(F)(g),g;AM	g,X,g;J$336,d,n;D	n,n;C	g,(F)(n);AM	W,g,W;J$340,d,d;D	d,d;C	W,(F)(d);J$24,I,I;J$4,H,H;al:J	I,G,d;D	H,g;C(F)(g),g;AE$22,W,$10,n;r$1020,n,n;u	·_consts+1032(SB),(w,AC);J	n,w,n;D	n,n;Y(F)(n),n;AE$14,W,$18,w;r$1020,w,w;J	AC,w,w;D	w,w;Y(F)(w),w;AE$6,W,$26,AC;r$1020,AC,AC;u	·_consts+1048(SB),(AL,AY);J	AC,AL,AC;D	AC,AC;Y(F)(AC),AC;r$255,W,AL;J	AL<<2,AY,AL;D	AL,AL;Y(F)(AL),AL;AM	w<<24,P,P;AM	AC<<16,P,P;AM	AL<<8,P,P;AM	n,P,P;AM	P,g,P;J$320,d,g;D	g,g;C	P,(F)(g);AM	K,P,K;J$324,d,g;D	g,g;C	K,(F)(g);AM	K,S,S;J$328,d,g;D	g,g;C	S,(F)(g);AM	S,X,X;J$332,d,g;D	g,g;C	X,(F)(g);N	I,ak;am:A	f,I;Q	ah;an:J$16,I,I;J$4,H,H;ao:J	I,G,K;D	H,S;C(F)(S),S;J$300,K,X;D	X,X;C(F)(X),X;AE$14,X,$18,W;r$1020,W,W;AE$6,X,$26,d;r$1020,d,d;u	·_consts+1048(SB),(g,n);J	d,g,d;D	d,d;Y(F)(d),d;r$255,X,g;J	g<<2,n,g;D	g,g;Y(F)(g),g;AE$22,X,$10,n;r$1020,n,n;u	·_consts+1032(SB),(w,AC);J	AC,W,W;D	W,W;Y(F)(W),W;J	n,w,n;D	n,n;Y(F)(n),n;AM	W<<24,P,P;AM	d<<16,P,P;AM	g<<8,P,P;AM	n,P,P;AM	P,S,P;J$304,K,S;D	S,S;C	P,(F)(S);J$292,K,S;D	S,S;C(F)(S),S;AM	P,S,S;J$308,K,W;D	W,W;C	S,(F)(W);J$296,K,W;D	W,W;C(F)(W),W;AM	S,W,S;J$312,K,W;D	W,W;C	S,(F)(W);J$316,K,K;D	K,K;AM	S,X,S;C	S,(F)(K);AD$16,I;k	an;Q	am

TEXT ·Fn203(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,84a;T$16,P,S;C	S,80(E);J$28,G,S;D	S,S;C(M)(S),S;R$1,S;k	a1;J$56,G,S;D	S,S;Y(M)(S),S;J$48,G,X;R$7,S;s	a0;A$9,G;A$1,I;A$6,H;Q	a2;a0:
C	I,l1+12(FP)
D	X,H;A	·_consts+8(SB),F;C(M)(F),F;C(M)(H),H;C	H,80a;A	I,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H
C	l1+12(FP),F
D	F,F;C(H)(F),F;C	84a,K;T$4,K,M;D	M,M;T$8,F,F;C	F,(H)(M);T$4,K,G;C	80a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn202(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a3;A	H,E;A	f,G;A$8522120,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	F,H;Q	a3;a1:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$1,G;A	f,I;A	f,H;A	f,X;a2:A	H,F;A	X,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,a4;A	M,H;a3:C	84a,E;C	E,80(H)
Z(c)
a4:
Z(c)

TEXT ·Fn20479(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;A E,8a;V(G,I),16a;O ·gcasmFwdFn20545(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;U	E,a0;A	32(H),K
C	l1+12(FP),E
U	E,a3;D	E,M;C(K)(M),M;U	M,a3;Q	a2;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:A	K,E;a2:C	E,76a;A	H,E;A$8412610,G;A	M,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,a4;C	76a,K;J$20,K,K;D	K,M;C(F)(M),M;N	M,a1;A	F,K;a3:A	f,E;Q	a5;a4:A	F,K;C	76a,E;a5:U	E,ad
C	l0+8(FP),M
J$60,M,P;D	P,P;C(K)(P),P;U	P,a6;C	P,80a;J$120,M,M;D	M,M;C(K)(M),G;J$8,E,M;D	M,M;C(K)(M),I;C	I,84a;A	H,E;A	P,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn19278(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;R$0,E;AU	a9;A	K,H;a6:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A$9125554,G;A$161,I;A$8568740,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$57,G;A$121,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a8;a7:A	f,E
C E,r0+16(FP)
Z(c)
a8:A	f,E;Q	ab;a9:A	32(K),G;A	·_consts+1064(SB),I;C	84a,H;D	H,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$1,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$2,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);J$3,H,I;A	·_consts+1064(SB),F;D	I,I;Y(G)(I),K;J	K,F,F;D	F,F;Y(G)(F),F;q	F,(G)(I);A	·_consts+1064(SB),I;J$4,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$5,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$6,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$7,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);C	80a,I;R$16,I;z	aa;A$1,E;Q	ab;aa:J$8,H,F;A	·_consts+1064(SB),K;D	F,F;Y(G)(F),M;J	M,K,K;D	K,K;Y(G)(K),K;q	K,(G)(F);J$9,H,F;A	·_consts+1064(SB),K;D	F,F;Y(G)(F),M;J	M,K,K;D	K,K;Y(G)(K),K;q	K,(G)(F);J$10,H,F;A	·_consts+1064(SB),K;D	F,F;Y(G)(F),M;J	M,K,K;D	K,K;Y(G)(K),K;q	K,(G)(F);A	·_consts+1064(SB),F;J$11,H,K;D	K,K;Y(G)(K),M;J	M,F,F;D	F,F;Y(G)(F),F;q	F,(G)(K);J$12,H,F;A	·_consts+1064(SB),K;D	F,F;Y(G)(F),M;J	M,K,K;D	K,K;Y(G)(K),K;q	K,(G)(F);A	·_consts+1064(SB),F;J$13,H,K;D	K,K;Y(G)(K),M;J	M,F,F;D	F,F;Y(G)(F),F;q	F,(G)(K);A	·_consts+1064(SB),F;J$14,H,K;D	K,K;Y(G)(K),M;J	M,F,F;D	F,F;Y(G)(F),F;q	F,(G)(K);A	·_consts+1064(SB),F;J$15,H,K;D	K,K;Y(G)(K),M;J	M,F,F;D	F,F;Y(G)(F),F;q	F,(G)(K);R$24,I;z	ac;A$1,E;ab:
C E,r0+16(FP)
Z(c)
ac:J$16,H,I;D	I,I;Y(G)(I),F;A	·_consts+1064(SB),K;J	F,K,F;D	F,F;Y(G)(F),F;q	F,(G)(I);J$17,H,I;A	·_consts+1064(SB),F;D	I,I;Y(G)(I),K;J	K,F,F;D	F,F;Y(G)(F),F;q	F,(G)(I);A	·_consts+1064(SB),I;J$18,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);J$19,H,I;A	·_consts+1064(SB),F;D	I,I;Y(G)(I),K;J	K,F,F;D	F,F;Y(G)(F),F;q	F,(G)(I);J$20,H,I;D	I,I;Y(G)(I),F;A	·_consts+1064(SB),K;J	F,K,F;D	F,F;Y(G)(F),F;q	F,(G)(I);A	·_consts+1064(SB),I;J$21,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$22,H,F;D	F,F;Y(G)(F),K;J	K,I,I;D	I,I;Y(G)(I),I;q	I,(G)(F);A	·_consts+1064(SB),I;J$23,H,H;D	H,H;Y(G)(H),F;J	F,I,I;D	I,I;Y(G)(I),I;q	I,(G)(H);A$1,E
C E,r0+16(FP)
Z(c)
ad:A$1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn2051(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),I;C	I,84a;T$16,I,I;C	I,80(E);T$8,G,G;C	G,92a;A E,8a;C G,16a;O ·gcasmFwdFn1922(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A	32(E),F;C	92a,K;D	K,K;C	84a,M;T$8,M,P;D	P,P
C	l1+12(FP),S
J$8,S,X;D	X,X;C(F)(K),G;A	f,(F)(P);Y(F)(X),K;R$10,K;k	a0;D	S,S;C(F)(S),S;J$16,S,X;D	X,X;Y(F)(X),K;J$8,S,I;Q	a1;a0:A	S,I;a1:r$255,K,K;R$4,K;k	a2;D	I,K;A(F)(K),K;A	K,(F)(P);Q	a4;a2:C	G,88a;A	P,96a;T$8,M,F;A	I,G;A	F,I;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;N	E,a3;A	F,E;C	84a,M;Q	a9;a3:A	32(F),M;A	96a,P;A(M)(P),K;A	F,E;C	88a,G;A	M,F;C	84a,M;a4:AH$63,K,a5;A	f,K;Q	a6;a5:J$32,G,S;D	S,S;A(F)(S),S;t	S,K;AB	LT,K;a6:U	K,a9;A(F)(P),I;A	f,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn1928(SB)
A	m+0(FP),F
C	40(F),K;U	K,a8;a7:
Z(c)
a8:A	F,E;C	84a,M;a9:C	M,80(E)
Z(c)

TEXT ·Fn206(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,76a;T$16,P,S;C	S,80(E);J$28,G,S;D	S,S;C(M)(S),S;R$1,S;k	a2;J$56,G,S;D	S,S;Y(M)(S),S;J$48,G,X;R$7,S;s	a0;A$9,G;A$1,I;A$6,H;Q	a3;a0:J$16,G,H;C	H,84a;D	H,H;C(M)(H),H;T$4,P,F;D	F,F;T$8,H,H;C	H,(M)(F);D	X,H;C(M)(H),I;C	I,80a;T$4,P,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn202(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;N	E,a1;A	H,E;A	f,G;A$8522032,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;Q	a4;a1:A	H,E;C	84a,G;C	80a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn207(SB)
A	m+0(FP),H
C	40(H),F;N	F,a5;A	H,F;Q	a4;a2:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$1,G;A	f,I;A	f,H;A	f,X;a3:A	H,F;A	X,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,a5;A	M,F;a4:C	76a,E;C	E,80(F)
Z(c)
a5:
Z(c)

TEXT ·Fn20657(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	F,68a;T$16,F,K;C	K,80(E);T$4,F,H;A	I,G;A$128,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18855(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;U	E,a0;A	32(F),G
C	l0+8(FP),I
C	68a,H;A	f,E;Q	a4;a0:A	f,E;Q	a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:C	68a,G;C	G,80(F)
C E,r0+16(FP)
Z(c)
a3:J$16,E,E;a4:T$4,H,K;D	K,K;C(G)(K),M;J$1,M,P;C	P,(G)(K);J	I,E,P;J$4,P,S;D	S,S;C(G)(S),S;D	P,X;C(G)(X),X;AT	S<<4,X,S;D	M,M;q	S,(G)(M);C(G)(K),M;J$1,M,S;C	S,(G)(K);J$8,P,K;D	K,K;C(G)(K),K;J$12,P,P;D	P,P;C(G)(P),P;AT	P<<4,K,K;D	M,M;q	K,(G)(M);J$8,E,K;R$1016,K;AW	a3;A$1,E;Q	a2

TEXT ·Fn209(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,76a;T$16,P,S;C	S,80(E);J$28,G,S;D	S,S;C(M)(S),S;R$1,S;k	a2;J$56,G,S;D	S,S;Y(M)(S),S;J$48,G,X;R$7,S;s	a0;A$9,G;A$1,I;A$6,H;Q	a3;a0:J$16,G,H;C	H,84a;D	H,H;C(M)(H),H;T$4,P,F;D	F,F;T$8,H,H;C	H,(M)(F);D	X,H;C(M)(H),I;C	I,80a;T$4,P,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn202(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;N	E,a1;A	H,E;A	f,G;A$8522120,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;Q	a4;a1:A	H,E;C	84a,G;C	80a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn207(SB)
A	m+0(FP),H
C	40(H),F;N	F,a5;A	H,F;Q	a4;a2:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$1,G;A	f,I;A	f,H;A	f,X;a3:A	H,F;A	X,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,a5;A	M,F;a4:C	76a,E;C	E,80(F)
Z(c)
a5:
Z(c)

TEXT ·Fn21041(SB),$144-44
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
A	32(E),H;C	80(E),F;C	F,108a;T$16,F,K;C	K,80(E);T$4,F,F;D	F,F;A	F,128a;C	f,(H)(F);D	G,F;A	F,120a;C(H)(F),G;A E,8a;V(G,I),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a0;A	f,E;Q	a6;a0:C	E,116a;C	108a,F;T$4,F,I;A	E,G;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn17446(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;C	E,104a;A	H,E;C	116a,G;A E,8a;C G,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a4;C	104a,G;AH$31,G,a1;A	E,H;A$1,E;Q	a6;a1:A	32(E),F;A	128a,K;C(F)(K),G;D	G,K;J$4,G,M;D	M,M;C(F)(K),K;C	K,100a;C(F)(M),F;C	F,112a;A$9128616,I;A$111,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),X;A	120a,W;C(X)(W),W;N	W,a2;A	f,X;Q	a3;a2:J$4,W,W;D	W,W;C(X)(W),X;a3:
C	l0+8(FP),W
J$4,W,S;C	112a,G;C	100a,I
C	l3+20(FP),H
C	l4+24(FP),F
C	l5+28(FP),K
C	l6+32(FP),M
A	X,P;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn21038(SB);C 48a,E
A	m+0(FP),X
C	40(X),W;N	W,a4;C	E,96a;A	X,E;C	112a,G;A$9128616,I;A$116,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:A	f,E
C E,r0+40(FP)
Z(c)
a5:A	F,H;C	96a,E;a6:C	108a,G;C	G,80(H)
C E,r0+40(FP)
Z(c)

TEXT ·Fn21146(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
q(E),AV;A E,8a;O ·gcasmFwdFn17051(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a4;U	E,a3;C	E,68a;J$8,E,I
C	l1+12(FP),H
R$920,H;k	a0;A	G,E
C	l0+8(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn18177(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),G;Q	a1;a0:A	G,E
C	l0+8(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn18175(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),G;a1:C	68a,I;D	I,F;C	E,(G)(F);R$0,E;AU	a2;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9118415,G;A$477,I;A$8569717,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,G;A$524301,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn17052(SB)
A	m+0(FP),I
C	40(I),I;N	I,a4;A	f,E
C E,r0+32(FP)
Z(c)
a2:J$4,I,H;D	H,H;A$16,F;C	F,(G)(H)
C	l3+20(FP),H
D	H,H;C	I,(G)(H)
C	l4+24(FP),I
D	I,I;C	F,(G)(I);A$1,E
C E,r0+32(FP)
Z(c)
a3:A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$9118415,G;A$467,I;A$8569717,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,G;A$524301,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn2152(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,80a;T$16,K,H;C	H,80(E);T$4,K,M;D	M,M;A	M,96a;C	f,(F)(M);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$4,K,K;C	K,(F)(M);A$8391991,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a2;A	32(F),H
C	l0+8(FP),K
J$16,K,K;D	K,K;C(H)(K),K;T$8,K,K;D	K,K;C(H)(K),K;D	K,K;C(H)(K),K;J$8,K,M;D	M,M;A	96a,P;C(H)(P),G;C(H)(M),M;U	M,a0;C	G,76a;C	M,88a;D	K,K;C(H)(K),K;C	K,84a;A	K,E;Q	a4;a0:A	f,E;Q	a3;a1:
Z(c)
a2:C	80a,E;C	E,80(F)
Z(c)
a3:
C	l1+12(FP),G
J$8,G,G;D	G,G;R$0,E;A$3,E;A$2,I;v	NE,E,I,E;C	E,(H)(G);Q	a2;a4:J$8,K,P;D	P,P;Y(H)(P),P;U	P,a5;C	K,92a;J$16,K,I;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn13691(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;A	32(H),F;N	E,a6;C	84a,E;C	76a,G;C	92a,K;C	88a,M;A	F,H
A	m+0(FP),F
a5:J$32,K,K;J	M<<5,E,P;R	K,P;AI	a4;A	f,E;Q	a3;a6:C	92a,E;A	F,G;A	H,F;A	G,H;Q	a3

TEXT ·Fn21746(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a4;a0:A	32(E),K;T$112,F,M;C	M,80(E);T$8,F,M;D	M,M;C	I,(K)(M);T$4,F,M;D	M,M;C	G,(K)(M);J$4,H,H;D	H,H;C(K)(H),H;T$80,F,G;T$68,F,M;D	M,M;A$-4294967292,P;A	P,(K)(M);T$72,F,M;D	M,M;T$4,F,S;C	S,(K)(M);T$76,F,M;D	M,M;A$1,S;C	S,(K)(M);D	G,M;A$8803965,X;C	X,(K)(M);T$100,F,M;T$88,F,X;D	X,X;A	P,(K)(X);T$92,F,P;D	P,P;T$8,F,X;C	X,(K)(P);T$96,F,X;D	X,X;C	S,(K)(X);D	M,M;A$8730247,S;C	S,(K)(M);T$24,F,M;D	M,M;C	f,(K)(M);T$32,F,M;D	M,M;A	f,(K)(M);T$40,F,M;D	M,M;A	f,(K)(M);T$100,F,M;D	M,M;A(K)(M),M;T$60,F,S;D	S,S;A	M,(K)(S);A(K)(P),M;T$52,F,P;D	P,P;A	M,(K)(P);T$84,F,M;D	M,M;C(K)(M),M;T$44,F,P;D	P,P;C	M,(K)(P);J$68,H,M;D	M,M;J$64,H,H;D	H,H;C(K)(H),H;u	56(E),(P,S);C(K)(M),I;t	S,H;z	a3;J	H<<4,P,H;u(H),(H,y);A	Ty5(SB),K;t	K,H;k	a2
A	E,m+0(FP)
C	F,36a;A(y),H;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a1;A	f,E
C E,r0+24(FP)
Z(c)
a1:C	36a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)
a2:A	H,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a3:O	Tbnd(SB);a4:AN$0;Q	a4

TEXT ·Fn21755(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;AG$3,H;s	a9;AH$1,H,a0;J$68,I,K;D	K,K;J$68,G,M;D	M,M;C(F)(K),K;C(F)(M),M;U	M,a0;N	K,a6;a0:AH$0,H,a5;J$72,I,K;D	K,K;J$72,G,M;D	M,M;C(F)(K),K;C(F)(M),M;U	M,a4;U	K,a3;U	M,a2;J$12,M,P;D	P,P;C(F)(P),P;J$12,K,S;D	S,S;C(F)(S),S;R$0,P;A$-1,X;A$1,W;v	NE,X,W,d;R	P,S;k	an;J$4,M,S;D	S,S;C(F)(S),S;J$4,K,g;D	g,g;C(F)(g),g;R	S,g;Aa	an;R$0,P;v	NE,W,X,P;R	S,g;AU	ao;R$0,S;AQ	a1;D	M,M;C(F)(M),M;D	K,K;C(F)(K),K;J	S<<2,M,M;J	S<<2,K,K;T$4,M,M;T$4,K,K;J$1,S,S;Q	aq;a1:A	f,K;Q	am;a2:A$-1,K;Q	am;a3:A	f,K;Q	aa;a4:A	f,K;Q	aa;a5:A	f,K;Q	aa;a6:U	M,a8;J$12,M,P;D	P,P;C(F)(P),P;J$12,K,S;D	S,S;C(F)(S),S;R$0,P;A$-1,X;A$1,W;v	NE,X,W,d;R	P,S;k	ai;J$4,M,S;D	S,S;C(F)(S),S;J$4,K,g;D	g,g;C(F)(g),g;R	S,g;Aa	ai;R$0,P;v	NE,W,X,P;R	S,g;AU	aj;R$0,S;AQ	a7;D	M,M;C(F)(M),M;D	K,K;C(F)(K),K;J	S<<2,M,M;J	S<<2,K,K;T$4,M,M;T$4,K,K;J$1,S,S;Q	al;a7:A	f,K;Q	ah;a8:A$-1,K;Q	ah;a9:A$1,K;aa:AH$2,H,ag;N	K,ab;A	f,G;Q	af;ab:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
J$8,G,H;J$8,I,K;D	H,H;C(F)(H),G;D	K,H;C(F)(H),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn17326(SB);C 24a,E;U	E,ac;A	f,E;Q	ae;ac:
A	m+0(FP),E
A	32(E),H
C	l0+8(FP),F
J$16,F,F;D	F,F;C(H)(F),G
C	l1+12(FP),F
J$16,F,F;D	F,F;C(H)(F),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn17326(SB);C 24a,E;U	E,ad;A	f,E;Q	ae;ad:A$1,E;ae:R$0,E;AB	NE,G;af:A	G,E
C E,r0+24(FP)
Z(c)
ag:A	K,E
C E,r0+24(FP)
Z(c)
ah:R$0,K;AB	EQ,K;Q	aa;ai:A	d,K;Q	ah;aj:A	P,d;Q	ai;ak:T$4,M,M;T$4,K,K;al:D	M,X;C(F)(X),X;D	K,W;C(F)(W),W;R	X,W;AW	ai;AI	aj;T$1,S,S;R$2,S;AP	ak;A	f,K;Q	ah;am:R$0,K;AB	EQ,K;Q	aa;an:A	d,K;Q	am;ao:A	P,d;Q	an;ap:T$4,M,M;T$4,K,K;aq:D	M,X;C(F)(X),X;D	K,W;C(F)(W),W;R	X,W;AW	an;AI	ao;T$1,S,S;R$2,S;AP	ap;A	f,K;Q	am

TEXT ·Fn21769(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;T$16,K,M;C	M,80(E);T$4,K,M;D	M,M;C	f,(F)(M);N	G,a0;A	f,P;Q	a1;a0:J$4,G,P;D	P,P;C(F)(P),P;a1:
A	E,m+0(FP)
C	K,68a;U	I,a9;A	M,80a;C	P,76a;D	I,S;C(F)(S),F;U	F,a4;Q	a3;a2:A	K,I;a3:C	I,72a;A$8520368,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a5
A	m+0(FP),E
A	32(E),F;C	72a,K;J$20,K,K;D	K,M;C(F)(M),F;N	F,a2;C	68a,K;A	80a,M;C	76a,P;a4:A	f,G;Q	a6;a5:
A	m+0(FP),E
C	68a,K;A	80a,M;C	76a,P;C	72a,G;a6:U	G,a9;T$4,K,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18922(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,aa;A	32(F),I;A	80a,H;C(I)(H),K;U	E,a8;U	K,a8;J$100,K,H;D	H,H;C(I)(H),G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn18732(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,aa;C	E,64a;A	I,E;C	76a,G;A E,8a;C G,16a;O ·gcasmFwdFn18732(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,aa;A	32(I),H;C	64a,F;R	F,E;s	a7;A	80a,F;C	f,(H)(F);A	I,E;C	76a,P;Q	a9;a7:A	80a,F;C(H)(F),K;J$80,K,K;D	K,K;C(H)(K),M;J$1,M,P;C	P,(H)(K);R$0,M;AQ	ac;C(H)(F),K;A	I,F;a8:N	K,ad;A	F,E;C	76a,P;a9:A	P,G;A E,8a;C G,16a;O ·gcasmFwdFn18225(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,ab;aa:A	f,E
C E,r0+16(FP)
Z(c)
ab:A	I,F;A	E,K;Q	ad;ac:A	I,F;A	f,K;ad:C	68a,G;C	G,80(F);A	K,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn21775(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a4;a0:A	32(E),K;T$112,F,M;C	M,80(E);T$8,F,M;D	M,M;C	I,(K)(M);T$4,F,M;D	M,M;C	G,(K)(M);J$4,H,H;D	H,H;C(K)(H),H;T$80,F,G;T$68,F,M;D	M,M;A$-4294967292,P;A	P,(K)(M);T$72,F,M;D	M,M;T$4,F,S;C	S,(K)(M);T$76,F,M;D	M,M;A$1,S;C	S,(K)(M);D	G,M;A$8803965,X;C	X,(K)(M);T$100,F,M;T$88,F,X;D	X,X;A	P,(K)(X);T$92,F,P;D	P,P;T$8,F,X;C	X,(K)(P);T$96,F,X;D	X,X;C	S,(K)(X);D	M,M;A$8730247,S;C	S,(K)(M);T$24,F,M;D	M,M;C	f,(K)(M);T$32,F,M;D	M,M;A	f,(K)(M);T$40,F,M;D	M,M;A	f,(K)(M);T$100,F,M;D	M,M;A(K)(M),M;T$60,F,S;D	S,S;A	M,(K)(S);A(K)(P),M;T$52,F,P;D	P,P;A	M,(K)(P);T$84,F,M;D	M,M;C(K)(M),M;T$44,F,P;D	P,P;C	M,(K)(P);J$56,H,M;D	M,M;J$52,H,H;D	H,H;C(K)(H),H;u	56(E),(P,S);C(K)(M),I;t	S,H;z	a3;J	H<<4,P,H;u(H),(H,y);A	Ty5(SB),K;t	K,H;k	a2
A	E,m+0(FP)
C	F,36a;A(y),H;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a1;A	f,E
C E,r0+24(FP)
Z(c)
a1:C	36a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)
a2:A	H,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a3:O	Tbnd(SB);a4:AN$0;Q	a4

TEXT ·Fn21781(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;AG$3,H;s	a9;AH$1,H,a0;J$64,I,K;D	K,K;J$64,G,M;D	M,M;C(F)(K),K;C(F)(M),M;U	M,a0;N	K,a6;a0:AH$0,H,a5;J$68,I,K;D	K,K;J$68,G,M;D	M,M;C(F)(K),K;C(F)(M),M;U	M,a4;U	K,a3;U	M,a2;J$12,M,P;D	P,P;C(F)(P),P;J$12,K,S;D	S,S;C(F)(S),S;R$0,P;A$-1,X;A$1,W;v	NE,X,W,d;R	P,S;k	an;J$4,M,S;D	S,S;C(F)(S),S;J$4,K,g;D	g,g;C(F)(g),g;R	S,g;Aa	an;R$0,P;v	NE,W,X,P;R	S,g;AU	ao;R$0,S;AQ	a1;D	M,M;C(F)(M),M;D	K,K;C(F)(K),K;J	S<<2,M,M;J	S<<2,K,K;T$4,M,M;T$4,K,K;J$1,S,S;Q	aq;a1:A	f,K;Q	am;a2:A$-1,K;Q	am;a3:A	f,K;Q	aa;a4:A	f,K;Q	aa;a5:A	f,K;Q	aa;a6:U	M,a8;J$12,M,P;D	P,P;C(F)(P),P;J$12,K,S;D	S,S;C(F)(S),S;R$0,P;A$-1,X;A$1,W;v	NE,X,W,d;R	P,S;k	ai;J$4,M,S;D	S,S;C(F)(S),S;J$4,K,g;D	g,g;C(F)(g),g;R	S,g;Aa	ai;R$0,P;v	NE,W,X,P;R	S,g;AU	aj;R$0,S;AQ	a7;D	M,M;C(F)(M),M;D	K,K;C(F)(K),K;J	S<<2,M,M;J	S<<2,K,K;T$4,M,M;T$4,K,K;J$1,S,S;Q	al;a7:A	f,K;Q	ah;a8:A$-1,K;Q	ah;a9:A$1,K;aa:AH$2,H,ag;N	K,ab;A	f,G;Q	af;ab:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
J$8,G,H;J$8,I,K;D	H,H;C(F)(H),G;D	K,H;C(F)(H),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn17326(SB);C 24a,E;U	E,ac;A	f,E;Q	ae;ac:
A	m+0(FP),E
A	32(E),H
C	l0+8(FP),F
J$16,F,F;D	F,F;C(H)(F),G
C	l1+12(FP),F
J$16,F,F;D	F,F;C(H)(F),I;A E,8a;V(G,I),16a;O ·gcasmFwdFn17326(SB);C 24a,E;U	E,ad;A	f,E;Q	ae;ad:A$1,E;ae:R$0,E;AB	NE,G;af:A	G,E
C E,r0+24(FP)
Z(c)
ag:A	K,E
C E,r0+24(FP)
Z(c)
ah:R$0,K;AB	EQ,K;Q	aa;ai:A	d,K;Q	ah;aj:A	P,d;Q	ai;ak:T$4,M,M;T$4,K,K;al:D	M,X;C(F)(X),X;D	K,W;C(F)(W),W;R	X,W;AW	ai;AI	aj;T$1,S,S;R$2,S;AP	ak;A	f,K;Q	ah;am:R$0,K;AB	EQ,K;Q	aa;an:A	d,K;Q	am;ao:A	P,d;Q	an;ap:T$4,M,M;T$4,K,K;aq:D	M,X;C(F)(X),X;D	K,W;C(F)(W),W;R	X,W;AW	an;AI	ao;T$1,S,S;R$2,S;AP	ap;A	f,K;Q	am

TEXT ·Fn21839(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),K;C	96(E),M;T	M,K,M;R$65536,M;AP	a0;O Hp5(SB);Q	ad;a0:T$32,K,K;C	K,80(E);AG$3,I;k	a1;A	f,G;Q	aa;a1:N	G,a2;A	f,G;Q	aa;a2:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A E,8a;O ·gcasmFwdFn18877(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a8;N	E,a3;A	G,E;A	f,G;Q	aa;a3:C	E,108a;A	32(G),M
C	l0+8(FP),P
J$72,P,S;D	S,S;A	S,112a;C(M)(S),K;J$9,P,F;A	f,I;A$9137268,H;A	E,M;A	G,E;A	M,G;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn18890(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a8;N	E,a4;A	f,E;Q	a7;a4:
C	l1+12(FP),E
AH$0,E,a5;A	32(M),P
C	l0+8(FP),S
J$68,S,S;D	S,S;C(P)(S),F;U	F,a5;A	112a,S;C(P)(S),K;A	M,E;C	108a,G;A	f,I;A$8438167,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn18890(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a8;N	E,a5;A	f,E;Q	a7;a5:A	M,E;C	108a,G;A E,8a;C G,16a;O ·gcasmFwdFn18887(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;N	E,a6;A	I,M;A	f,E;Q	a7;a6:u	56(I),(H,F)
C	l2+16(FP),K
t	F,K;z	ac;J	K<<4,H,H;u(H),(H,y);A	Ty5(SB),G;t	G,H;k	ab;C	E,100a;A(y),H;A	E,G;A	I,E
C	l3+20(FP),I
O(H)
A	m+0(FP),H
C	40(H),F;N	F,a8;C	E,96a;A	H,E;C	100a,G;A E,8a;C G,16a;O ·gcasmFwdFn18936(SB)
A	m+0(FP),E
C	40(E),I;N	I,a8;A	E,M;C	96a,E;a7:C	E,104a;A	M,E;C	108a,G;A E,8a;C G,16a;O ·gcasmFwdFn18878(SB)
A	m+0(FP),I
C	40(I),H;U	H,a9;a8:A	f,E
C E,r0+24(FP)
Z(c)
a9:A	I,E;C	104a,G;aa:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+24(FP)
Z(c)
ab:A	H,E;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn21877(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),K;C	96(E),M;T	M,K,M;R$65536,M;AP	a0;O Hp5(SB);Q	af;a0:T$32,K,K;C	K,80(E);AJ$0,I,a1;A	f,G;Q	ac;a1:N	G,a2;A	f,G;Q	ac;a2:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A E,8a;O ·gcasmFwdFn18877(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,aa;N	E,a3;A	G,E;A	f,G;Q	ac;a3:C	E,100a;A	32(G),M
C	l0+8(FP),P
J$8,P,S;D	S,S;C(M)(S),F;U	F,a5;J$12,P,P;D	P,P;C(M)(P),K;A	f,I;A$8438167,H;A	E,M;A	G,E;A	M,G;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn18890(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,aa;N	E,a4;A	f,E;Q	a9;a4:A	32(M),I;C	100a,E;A	M,G
C	l0+8(FP),P
A	I,M;a5:J$16,P,I;D	I,I;C(M)(I),I;U	I,a7;A	G,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn18079(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,aa;C	100a,G;A$8667458,H;A	E,F;A	I,E;A	f,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18889(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,aa;N	E,a6;A	K,M;A	f,E;Q	a9;a6:C	100a,E;A	K,G;a7:A	E,I;A	G,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn18887(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,aa;N	E,a8;A	I,M;A	f,E;Q	a9;a8:u	56(I),(H,F)
C	l2+16(FP),K
t	F,K;z	ae;J	K<<4,H,H;u(H),(H,y);A	Ty5(SB),G;t	G,H;k	ad;C	E,92a;A(y),H;A	E,G;A	I,E
C	l3+20(FP),I
O(H)
A	m+0(FP),H
C	40(H),F;N	F,aa;C	E,88a;A	H,E;C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn18936(SB)
A	m+0(FP),E
C	40(E),I;N	I,aa;A	E,M;C	88a,E;a9:C	E,96a;A	M,E;C	100a,G;A E,8a;C G,16a;O ·gcasmFwdFn18878(SB)
A	m+0(FP),I
C	40(I),H;U	H,ab;aa:A	f,E
C E,r0+24(FP)
Z(c)
ab:A	I,E;C	96a,G;ac:C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+24(FP)
Z(c)
ad:A	H,E;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn21979(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a4;a0:A	32(E),K;T$112,F,M;C	M,80(E);T$8,F,M;D	M,M;C	I,(K)(M);T$4,F,M;D	M,M;C	G,(K)(M);J$4,H,H;D	H,H;C(K)(H),H;T$80,F,G;T$68,F,M;D	M,M;A$-4294967292,P;A	P,(K)(M);T$72,F,M;D	M,M;T$4,F,S;C	S,(K)(M);T$76,F,M;D	M,M;A$1,S;C	S,(K)(M);D	G,M;A$8803965,X;C	X,(K)(M);T$100,F,M;T$88,F,X;D	X,X;A	P,(K)(X);T$92,F,P;D	P,P;T$8,F,X;C	X,(K)(P);T$96,F,X;D	X,X;C	S,(K)(X);D	M,M;A$8730247,S;C	S,(K)(M);T$24,F,M;D	M,M;C	f,(K)(M);T$32,F,M;D	M,M;A	f,(K)(M);T$40,F,M;D	M,M;A	f,(K)(M);T$100,F,M;D	M,M;A(K)(M),M;T$60,F,S;D	S,S;A	M,(K)(S);A(K)(P),M;T$52,F,P;D	P,P;A	M,(K)(P);T$84,F,M;D	M,M;C(K)(M),M;T$44,F,P;D	P,P;C	M,(K)(P);J$52,H,M;D	M,M;J$48,H,H;D	H,H;C(K)(H),H;u	56(E),(P,S);C(K)(M),I;t	S,H;z	a3;J	H<<4,P,H;u(H),(H,y);A	Ty5(SB),K;t	K,H;k	a2
A	E,m+0(FP)
C	F,36a;A(y),H;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a1;A	f,E
C E,r0+24(FP)
Z(c)
a1:C	36a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)
a2:A	H,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a3:O	Tbnd(SB);a4:AN$0;Q	a4

TEXT ·Fn21986(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$20,G,K;D	K,K;C(F)(K),K;J$20,I,M;D	M,M;C(F)(M),M;R$0,M;v	NE,K,f,P;N	P,a1;U	K,a0;A$-1,K;Q	a9;a0:AB	NE,K;Q	a9;a1:J$12,K,P;D	P,P;C(F)(P),P;J$12,M,S;D	S,S;C(F)(S),S;R$0,P;A$-1,X;A$1,W;v	NE,X,W,d;R	P,S;s	a2;A	d,P;Q	a8;a2:J$4,K,S;D	S,S;C(F)(S),S;J$4,M,g;D	g,g;C(F)(g),g;R	S,g;AP	a3;A	d,P;Q	a8;a3:R$0,P;v	NE,W,X,P;R	S,g;AU	a8;R$0,S;AU	a4;A	f,K;Q	a9;a4:D	K,K;C(F)(K),K;D	M,M;C(F)(M),M;J	S<<2,K,K;J	S<<2,M,M;T$4,K,K;T$4,M,M;J$1,S,S;Q	a6;a5:T$4,K,K;T$4,M,M;a6:D	K,g;C(F)(g),g;D	M,n;C(F)(n),n;R	g,n;AW	a7;AI	a8;T$1,S,S;R$2,S;AP	a5;A	f,K;Q	a9;a7:A	d,P;a8:A	P,K;a9:AG$3,H;s	am;AH$1,H,ae;J$16,G,M;D	M,M;C(F)(M),M;J$16,I,P;D	P,P;C(F)(P),P;R$0,M;AB	NE,S;R$0,P;AB	NE,X;r	X,S,S;U	S,aa;U	K,ab;aa:AG$1,H;AB	EQ,H;AT	H,S,H;U	H,af;A	f,E;Q	an;ab:v	NE,M,f,G;U	G,ad;J$12,M,G;D	G,G;C(F)(G),G;J$12,P,I;D	I,I;C(F)(I),I;R$0,G;A$-1,H;A$1,K;v	NE,H,K,S;R	G,I;k	au;J$4,M,I;D	I,I;C(F)(I),I;J$4,P,X;D	X,X;C(F)(X),X;R	I,X;Aa	au;R$0,G;v	NE,K,H,G;R	I,X;AU	av;R$0,I;AQ	ac;D	M,H;C(F)(H),H;D	P,K;C(F)(K),K;J	I<<2,H,H;J	I<<2,K,K;T$4,H,H;T$4,K,K;J$1,I,I;Q	ax;ac:A	f,X;Q	at;ad:U	M,at;A$-1,X;Q	at;ae:AH$0,H,al;af:J$24,I,I;D	I,I;J$24,G,G;D	G,G;C(F)(I),I;C(F)(G),G;U	G,ak;U	I,aj;N	K,ai;U	G,ah;J$12,G,H;D	H,H;C(F)(H),H;J$12,I,K;D	K,K;C(F)(K),K;R$0,H;A$-1,M;A$1,P;v	NE,M,P,S;R	H,K;k	ap;J$4,G,K;D	K,K;C(F)(K),K;J$4,I,X;D	X,X;C(F)(X),X;R	K,X;Aa	ap;R$0,H;v	NE,P,M,H;R	K,X;AU	aq;R$0,K;AQ	ag;D	G,G;C(F)(G),G;D	I,I;C(F)(I),I;J	K<<2,G,G;J	K<<2,I,I;T$4,G,G;T$4,I,I;J$1,K,K;Q	as;ag:A	f,E;Q	ao;ah:A$-1,E;Q	ao;ai:A	f,E;Q	an;aj:A	f,E
C E,r0+24(FP)
Z(c)
ak:A	f,E
C E,r0+24(FP)
Z(c)
al:A	f,E
C E,r0+24(FP)
Z(c)
am:R$0,K;AB	EQ,E
C E,r0+24(FP)
Z(c)
an:
C E,r0+24(FP)
Z(c)
ao:R$0,E;AB	EQ,E;Q	an;ap:A	S,E;Q	ao;aq:A	H,S;Q	ap;ar:T$4,G,G;T$4,I,I;as:D	G,M;C(F)(M),M;D	I,P;C(F)(P),P;R	M,P;AW	ap;AI	aq;T$1,K,K;R$2,K;AP	ar;A	f,E;Q	ao;at:R$0,X;AB	EQ,E
C E,r0+24(FP)
Z(c)
au:A	S,X;Q	at;av:A	G,S;Q	au;aw:T$4,H,H;T$4,K,K;ax:D	H,M;C(F)(M),M;D	K,P;C(F)(P),P;R	M,P;AW	au;AI	av;T$1,I,I;R$2,I;AP	aw;A	f,X;Q	at

TEXT ·Fn220(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;J$28,G,M;D	M,M;C(K)(M),M;R$1,M;k	a3
C	I,l1+12(FP)
J$56,G,M;D	M,M;Y(K)(M),M;J$48,G,P;R$6,M;k	a0;D	P,M;C(K)(M),M;Q	a1;a0:
C	G,l0+8(FP)
C	P,84a;A	P,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;U	E,a2;A	32(H),K
C	l0+8(FP),G
A	E,M;A	H,E;a1:J$16,G,G;C	G,80a;J$16,M,P;D	P,P;C(K)(P),H;J$20,M,I;A$1,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn219(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;U	E,a5;A	32(K),E;C	80a,G;D	G,G;C(E)(G),G;D	G,I;C(E)(I),H;J$1,H,H;C	H,(E)(I)
C	l1+12(FP),I
J$8,I,H;D	H,H;A$776,F;C	F,(E)(H);D	I,I;C	G,(E)(I);Q	a5;a2:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a4;a3:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,F;a4:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn22236(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),F;C	80(E),K;T$80,K,M;C	M,80(E);T$68,K,M;D	M,M;C	f,(F)(M);N	G,a0;A	f,G;Q	a8;a0:J$340,G,P;D	P,P;C(F)(P),F;N	F,a1;A	f,G;Q	a8;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
C	K,100a;A	M,112a;T$64,K,I;C	I,108a;T$68,K,H;A	F,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a2;A	F,E;C	100a,K;A	f,G;Q	a8;a2:A	32(F),M
C	l0+8(FP),P
J$348,P,S;D	S,S;J$344,P,X;D	X,X;J$336,P,W;D	W,W;C(M)(S),S;C(M)(X),H;A	112a,X;C(M)(X),I;C(M)(W),G;N	G,a3;A	f,E;Q	a4;a3:C	S,96a;C	H,92a;C	I,104a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn18082(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),M;R$0,E;v	GT,E,f,P;C	104a,I;C	92a,H
A	m+0(FP),F
C	96a,S;A	P,E
C	l0+8(FP),P
a4:R	I,E;v	NE,E,f,X;U	X,a5;A	F,E;C	100a,K;A	f,G;Q	a8;a5:J$8,P,P;D	P,P;C(M)(P),K;A	F,E;C	108a,G;A	S,F;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn18217(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;U	P,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:C	100a,K;A	E,G;A	M,E;a8:C	K,80(E);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn2239(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	F,100a;T$160,F,K;C	K,116a;C	K,80(E);J$20,I,G;C	G,104a;T$4,F,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11236(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,aa;N	E,a0;A	f,E;Q	ac;a0:A	F,E;C	104a,G;A$9137603,I;A$8,H;A	f,F
C	l2+16(FP),K
A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11241(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,aa;N	E,a1;A	M,F;A	f,E;Q	ac;a1:C	E,112a;C	100a,H;T$152,H,I;A	E,G;A	M,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn11219(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,aa;N	E,a2;A	32(H),F;C	100a,K;T$127,K,M;D	M,M;Y(F)(M),F;AH$6,F,a2;A$8401602,E;Q	a9;a2:A	H,E
C	l0+8(FP),G
C	112a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn2289(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,aa;N	E,a9;A	32(H),K
C	l0+8(FP),E
N	E,a3;A$28,M;Q	a5;a3:J$44,E,M;D	M,M;Y(K)(M),M;AJ$0,M,a4;A	f,M;Q	a5;a4:J$36,E,M;D	M,M;C(K)(M),M;a5:N	E,a6;A$8761856,P;Q	a8;a6:J$44,E,P;D	P,P;Y(K)(P),P;AJ$0,P,a7;A	f,P;Q	a8;a7:J$16,E,P;D	P,P;C(K)(P),P;a8:C	100a,S;T$156,S,S;D	S,S;C	P,(K)(S);C	116a,F;D	F,P;C	M,(K)(P);A	H,E;A	f,G;A$2,I;A$8609405,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;N	K,aa;A	E,H;A	f,E;a9:C	E,108a;A	H,E;C	112a,G;A$3,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11207(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,ab;aa:A	f,E
C E,r0+24(FP)
Z(c)
ab:A	H,F;C	108a,E;ac:C	100a,G;C	G,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn224(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,76a;T$32,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts(SB),X;C(K)(X),X;T$28,M,W;D	W,W;C	X,(K)(W);A	·_consts+16(SB),X;C(K)(X),X;T$20,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,W;C	W,(K)(X);T$24,M,X;D	X,X;T$8,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9241041,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;AD$1,E;s	a2;A	32(K),F;C	76a,M;T$4,M,P;D	P,P;A	P,80a;C(F)(P),G;T$8,M,M;D	M,M;C(F)(M),I;A	K,E;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn225(SB)
A	m+0(FP),F
C	40(F),K;U	K,a1;a0:
Z(c)
a1:A	32(F),E;A	80a,G;C(E)(G),G;D	G,G;C(E)(G),G;D	G,I;C(E)(I),H;J$1,H,H;C	H,(E)(I)
C	l1+12(FP),I
J$8,I,H;D	H,H;A$776,K;C	K,(E)(H);D	I,I;C	G,(E)(I);A	F,K;a2:C	76a,E;C	E,80(K)
Z(c)

TEXT ·Fn22437(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),P;C	80(E),S;T$80,S,X;C	X,80(E);T$68,S,X;D	X,X;C	f,(P)(X);N	G,a0;A	f,G;Q	a6;a0:J$24,G,W;D	W,W;C(P)(W),W;N	W,a1;A	f,G;Q	a6;a1:
A	E,m+0(FP)
C	S,100a;J$16,G,d;D	d,d;Y(P)(d),P;AH$4,P,a5;N	I,a2;A	f,P;Q	a4;a2:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A	X,112a;A	d,104a;T$64,S,I;T$68,S,H;A	W,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;N	E,a3;A	F,E;C	100a,S;A	f,G;Q	a6;a3:A	32(F),P;A	104a,S;Y(P)(S),X;A$199,W;r	W,X,X;q	X,(P)(S);A	112a,S;C(P)(S),P;A	F,E
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),F
C	100a,S;a4:T$64,S,K;A	P,M;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn22438(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a7;C	100a,S;A	E,G;A	P,E;Q	a6;a5:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A$9129927,G;A$867,I;A$8803161,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$57,G;A$237,I;A	f,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a7;A	K,E;C	100a,S;A	f,G;a6:C	S,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a7:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn226(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,76a;T$32,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts(SB),X;C(K)(X),X;T$28,M,W;D	W,W;C	X,(K)(W);A	·_consts+16(SB),X;C(K)(X),X;T$20,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,W;C	W,(K)(X);T$24,M,X;D	X,X;T$8,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9241041,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;AD$1,E;s	a2;A	32(K),F;C	76a,M;T$4,M,P;D	P,P;A	P,80a;C(F)(P),G;T$8,M,M;D	M,M;C(F)(M),I;A	K,E;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn225(SB)
A	m+0(FP),F
C	40(F),K;U	K,a1;a0:
Z(c)
a1:A	32(F),E;A	80a,G;C(E)(G),G;D	G,G;C(E)(G),G;D	G,I;C(E)(I),H;J$1,H,H;C	H,(E)(I)
C	l1+12(FP),I
J$8,I,H;D	H,H;A$776,K;C	K,(E)(H);D	I,I;C	G,(E)(I);A	F,K;a2:C	76a,E;C	E,80(K)
Z(c)

TEXT ·Fn22766(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),X;C	80(E),W;T$16,W,d;C	d,80(E);J$108,G,d;D	d,d;C(X)(d),g;T$4,W,n;D	n,n;C	g,(X)(n);U	F,a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	W,100a;A	d,128a;A	n,120a;A$1073741824,g;R	g,F;A$1073741824,g;v	HS,g,F,g;Q	a2;a0:C	g,(X)(d);C	W,80(E);A$1,E
C E,r0+24(FP)
Z(c)
a1:C	112a,n;J	n,d,I;C	108a,n;J	n,d,H
C	l0+8(FP),G
A	W,F;C	100a,W;a2:C	H,108a;C	I,112a;C	g,116a;C	F,104a;J$80,G,d;D	d,d;Y(X)(d),X;J$128,G,F;J$32,G,K;T$4,W,M;AE$1,X,$1,P;A	H,G;A	g,H;A$15512,S;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn22759(SB)
A	m+0(FP),E
C	40(E),X;N	X,a3;A	32(E),X;C	104a,W;C	116a,d;T	d,W,W;R	W,d;v	HI,W,d,g;N	W,a1;A	120a,G;C(X)(G),g;C	100a,W;A	128a,d;Q	a0;a3:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn2278(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;T$16,F,K;C	K,80(E);J$8,G,M;D	M,M;C(H)(M),P;R	P,I;z	a0;J$12,G,G;D	G,G;C(H)(G),G;Q	a3;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	F,68a;C	K,76a;J$20,I,P;C	P,(H)(M);J$12,G,M;D	M,M;A	M,80a;AS$4,P,P;C	P,72a;C(H)(M),H;N	H,a1;A	P,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),K;Q	a2;a1:A	H,G;A	P,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11463(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;A	32(H),K;A	H,I;a2:A	80a,M;C	E,(K)(M);U	E,a4;C	68a,F;A	K,H;A	E,G;A	I,E
C	l1+12(FP),I
a3:J	I<<4,G,G;J$12,G,I;D	I,I;C	f,(H)(I);J$4,G,G;D	G,G;A	f,(H)(G);A	f,G;Q	a7;a4:C	76a,F;D	F,M;C	72a,P;C	P,(K)(M);A	·_consts+168(SB),M;C(K)(M),K;A	I,E
C	l0+8(FP),G
A	K,I;A$8581527,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn2270(SB)
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:A	K,E;C	68a,F;A$-1,G;a7:C	F,80(E);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn22806(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;D	G,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn22805(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a7;U	E,a8;C	E,76a;A	32(I),K
C	l0+8(FP),M
J$12,M,P;D	P,P;C(K)(P),G;J$16,M,M;D	M,M;C(K)(M),K;J$12,E,H;J$16,E,F;A	I,E;A	K,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn20074(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;N	E,a0;C	76a,F;Q	a6;a0:A	32(K),M
C	l0+8(FP),P
J$4,P,S;D	S,S;C(M)(S),G;J$8,P,P;D	P,P;C(M)(P),I;C	76a,M;J$4,M,H;J$8,M,F;A	K,E;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn20074(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;N	E,a1;C	76a,F;Q	a6;a1:A	32(K),I
C	l0+8(FP),H
J$24,H,F;D	F,F;C(I)(F),G;N	G,a2;A	f,E;Q	a3;a2:A	F,80a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn17989(SB);C 24a,E;U	E,a4
A	m+0(FP),E
A	32(E),I;A	80a,H;C(I)(H),H;A	E,K;A	H,E
C	l0+8(FP),H
a3:C	76a,F;J$20,F,M;J$20,H,H;J$24,F,P;D	P,P;C	E,(I)(P);D	H,H;C(I)(H),H;D	M,M;C	H,(I)(M);A$1,E;Q	a5;a4:C	76a,F
A	m+0(FP),K
A	f,E;a5:N	E,a9;a6:J$20,F,G;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn20067(SB)
A	m+0(FP),E
C	40(E),I;N	I,a7;A	32(E),F;C	76a,K;J$12,K,K;D	K,K;C(F)(K),G;A$9130771,I;A$62,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),K;C	76a,M;J$4,M,P;D	P,P;C(K)(P),G;J$8,M,M;D	M,M;C(K)(M),I;A$9130771,H;A$63,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;C	76a,G;A$28,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),E
C	40(E),H;N	H,a7;C	76a,G;A$9130771,I;A$73,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a8;a7:A	f,E
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	F,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn22821(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	aa;a0:A	32(E),K;T$48,F,M;C	M,80(E);T$4,F,P;D	P,P;C	f,(K)(P);T$16,F,S;D	S,S;A	f,(K)(S);T$24,F,S;D	S,S;A	f,(K)(S);T$32,F,S;D	S,S;A	f,(K)(S);U	G,a6;D	G,X;C(K)(X),X;U	X,a6;J$12,G,W;D	W,W;C(K)(W),W;U	W,a6;T$36,F,d;D	d,d;A$-4294967292,g;A	g,(K)(d);T$44,F,d;D	d,d;A$6,g;C	g,(K)(d);D	M,d;C	I,(K)(d);T$40,F,d;D	d,d;T$4,F,g;C	g,(K)(d);u	56(E),(K,d);t	d,W;z	a9;J	W<<4,K,K;u(K),(K,y);A	Ty5(SB),G;t	G,K;k	a8
A	E,m+0(FP)
C	H,l2+16(FP)
C	F,36a;A	P,48a;A	S,40a;A(y),H;A	X,G;A	M,I;O(H)
A	m+0(FP),H
C	40(H),F;N	F,a7;N	E,a1;A	H,E
C	l2+16(FP),H
C	36a,F;Q	a6;a1:A	32(H),G;C	36a,I;R$48,I;k	a2;A	f,F;Q	a3;a2:A	40a,F;C(G)(F),F;AD$1,F;AB	NE,F;a3:N	F,a4;A	H,E
C	l2+16(FP),H
A	I,F;Q	a6;a4:A	48a,F;C(G)(F),G;U	G,a5;A	H,E;A	I,F;A	G,H;Q	a6;a5:A	H,E
C	l2+16(FP),H
A	I,F;a6:C	F,80(E);A	H,E
C E,r0+24(FP)
Z(c)
a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	K,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:AN$0;Q	aa

TEXT ·Fn229(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,76a;T$32,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts(SB),X;C(K)(X),X;T$28,M,W;D	W,W;C	X,(K)(W);A	·_consts+24(SB),X;C(K)(X),X;T$20,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,W;C	W,(K)(X);T$24,M,X;D	X,X;T$8,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9241041,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;AD$1,E;s	a2;A	32(K),H;C	76a,F;T$4,F,M;D	M,M;A	M,80a;C(H)(M),G;T$8,F,F;D	F,F;C(H)(F),I;A	K,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn230(SB)
A	m+0(FP),H
C	40(H),F;U	F,a1;a0:
Z(c)
a1:A	32(H),E;A	80a,G;C(E)(G),G;D	G,G;C(E)(G),G;D	G,I;C(E)(I),F;J$1,F,F;C	F,(E)(I)
C	l1+12(FP),I
J$8,I,F;D	F,F;A$776,K;C	K,(E)(F);D	I,I;C	G,(E)(I);A	H,K;a2:C	76a,E;C	E,80(K)
Z(c)

TEXT ·Fn2296(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C	80(E),K;C	K,88a;T$64,K,M;A	32(E),P;C	M,80(E);AH$1,H,a0
C	H,l2+24(FP)
T$56,K,G;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn2261(SB)
A	m+0(FP),E
A	32(E),P;C	88a,H;T$56,H,F;D	F,F;A(P)(F),I
C	l0+8(FP),G
C	l2+24(FP),H
C	88a,K;a0:T$8,K,M;D	M,M;A	I,(P)(M);A$253402318799,M;t	M,I;AU	a7;AH$0,H,a3;T$8,K,M;D	M,M;A(P)(M),M;A$67908586878892801,S;T	S,M,S;A$135817173789408001,X;As	X,S;AW	a2;A	M,96a;T$56,K,M;C	M,76a;T$24,K,G;T$20,K,I;T$16,K,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37816(SB)
A	m+0(FP),E
A	32(E),K;C	88a,M;T$20,M,M;D	M,M;C(K)(M),K;A	96a,M;J	K,M,G;C	76a,I;Az(E,G),8a;C I,24a;O ·gcasmFwdFn37813(SB);C 32a,E
A	m+0(FP),K
A	32(K),M;AJ$31,E,a1;A	K,E
C	l0+8(FP),G
C	88a,K;A	M,P;C	76a,I;Q	a6;a1:A	K,E
C	l0+8(FP),G
C	88a,K;A	M,P;a2:A	·_consts+168(SB),H;A$61,F;C	F,(P)(H);A	f,I;Q	a6;a3:T$56,K,I;C	I,80a;T$8,K,H;D	H,H;A(P)(H),G;Az(E,G),8a;C I,24a;O ·gcasmFwdFn37813(SB);C 32a,E
A	m+0(FP),H
A	32(H),F;AH$31,E,a4;A	·_consts+168(SB),K;A$61,M;C	M,(F)(K);A	f,E;Q	a5;a4:C	88a,K;T$16,K,M;D	M,M;A$26783640,P;C	P,(F)(M);T$24,K,M;D	M,M;A	f,(F)(M);C	80a,E;a5:
C	l0+8(FP),G
C	88a,K;A	E,I;A	F,P;A	H,E;a6:U	I,a7;A	G,H;A	I,G;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37810(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ac;A	32(H),F;N	E,aa;A	H,E
C	l0+8(FP),G
C	88a,K;A	F,P;a7:A$9511032,I;AM	I,G,I;AG$3,I;s	a8;A	G,I;A$25,F;A$9511032,H;Q	al;a8:A	·_consts+184(SB),I;Y(P)(I),I;N	I,a9;A	G,I;A$25,F;A$9511032,H;Q	al;a9:A	G,I;A$9511032,H;A$25,F;Q	ak;aa:C	E,84a;C	80(H),K;C	K,92a;T$32,K,M;C	M,80(H);A	·_consts+176(SB),P;Y(F)(P),P;A	P,S;U	S,ab;A	·_consts+192(SB),X;Y(F)(X),X;U	X,ab;T$8,K,G;D	G,G;A	f,(F)(G);T$16,K,G;D	G,G;A	f,(F)(G);T$24,K,G;D	G,G;A	f,(F)(G);D	M,G;A	f,(F)(G);A$9843599,G;Q	ag;ab:q	P,I;A	E,G;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;Q	ad;ac:A	f,E
C E,r0+32(FP)
Z(c)
ad:C	92a,G;C	G,80(H);D	E,G;q	f,(F)(G);C	84a,E;ae:C	88a,G;C	G,80(H)
C E,r0+32(FP)
Z(c)
af:J$1,G,G;A	I,S;ag:AE$3,S,$29,I;r$28,I,I;J	K,I,I;T$32,I,I;D	I,I;C(F)(I),M;C	S,P;r$31,P,P;A$1,S;AS	P,S,P;C	P,P;AT	P,M,M;C	M,(F)(I);D	G,I;Y(F)(I),I;N	I,af;D	E,G;Y(F)(G),G;U	G,ad;A	E,I;Q	ai;ah:A	G,E;A	M,G;ai:AE$3,G,$29,M;r$28,M,M;J	K,M,M;T$32,M,M;D	M,M;C(F)(M),M;D	M,M;C	G,G;r$31,G,G;Ak	G,M,G;AJ$0,G,ad;J$1,E,G;D	G,M;Y(F)(M),M;N	M,ah;A	G,E;Q	ad;aj:A	M,G;ak:D	H,M;C(P)(M),M;A$16843008,S;T	M,S,X;AT	M,X,X;A$-2139062144,W;r	W,X,X;A$2139062144,W;AD	W,X;k	an;D	G,X;C	M,(P)(X);T$4,F,F;J$4,G,M;J$4,H,H;R$3,F;AI	aj;A	M,G;al:N	F,an;Q	ao;am:T$1,F,F;A	M,G;an:D	H,M;Y(P)(M),M;D	G,S;q	M,(P)(S);U	M,ao;J$1,G,M;J$1,H,H;R$1,F;k	am;A	M,G;ao:D	G,I;q	f,(P)(I);A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),H
C	l0+8(FP),E
Q	ae

TEXT ·Fn22964(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;Q	a1;a0:A	K,G;a1:R	G,H;s	a7;U	I,a2;J$64,G,K;D	K,K;C(F)(K),K;R	K,I;k	a7;a2:C	G,68a;D	G,K;Y(F)(K),M;U	M,a3;R$2,M;k	a6;a3:J$1,G,P;D	P,P;Y(F)(P),S;AJ$6,S,a9;A	K,80a;A	P,72a;R$2,M;k	a4;q	f,(F)(K);Q	a5;a4:J$4,G,M;D	M,M;C	f,(F)(M);a5:A E,8a;C G,16a;O ·gcasmFwdFn23214(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,ab;N	E,a8;A	I,E;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn23215(SB)
A	m+0(FP),E
C	40(E),I;N	I,ab;A	32(E),F;A	80a,I;A$3,H;q	H,(F)(I);A	72a,I;Y(F)(I),H;A$241,K;r	K,H,H;q	H,(F)(I);C	68a,G
C	l1+12(FP),I
C	l2+16(FP),H
Q	a7;a6:A E,8a;C G,16a;O ·gcasmFwdFn23215(SB)
A	m+0(FP),E
C	40(E),I;N	I,ab;A	32(E),F;C	68a,G
C	l1+12(FP),I
C	l2+16(FP),H
a7:J$24,G,K;D	K,K;C(F)(K),K;N	K,a0;Q	aa;a8:A	32(I),G;A	72a,I;Y(G)(I),H;A$241,F;r	F,H,H;q	H,(G)(I)
C E,r0+24(FP)
Z(c)
a9:A$2835,E
C E,r0+24(FP)
Z(c)
aa:A	f,E
C E,r0+24(FP)
Z(c)
ab:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn23094(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,96a;A	32(E),F;T$16,H,I;C	I,80(E);J$4,G,H;D	H,H;C(F)(H),H;J$8,H,H;D	H,H;C(F)(H),H;D	I,K;C	H,(F)(K);A$8449862,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn22877(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a2;C	E,100a;A	32(H),M
C	l0+8(FP),P
J$20,P,S;D	S,S;A$1,F;C	F,(M)(S);D	P,P;C(M)(P),G;A	E,I;A$-1,K;A	H,E;A$-1,H;A E,8a;V(G,I),16a;A H,24a;V(F,K),32a;O ·gcasmFwdFn22917(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a2;C	100a,G;U	G,a3;A	32(E),H;A	·_consts+1072(SB),F;C(H)(F),F;U	F,a1;A	·_consts+1088(SB),F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	a8;J	H<<4,F,H;u(H),(H,y);A	Ty6(SB),F;t	F,H;k	a7;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;A	·_consts+1096(SB),F;C(H)(F),K;T	E,K,K;C	K,(H)(F);A	·_consts+1104(SB),F;C(H)(F),K;T$1,K,K;C	K,(H)(F);A	I,E;C	100a,G;a1:A	·_consts+1080(SB),F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	a6;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a5;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a4;a2:
Z(c)
a3:A	E,I;a4:C	96a,E;C	E,80(I)
Z(c)
a5:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn23160(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$8,G,F;D	F,F;C(H)(F),K;R	K,I;AQ	a8;J$4,G,G;D	G,G;C(H)(G),G;R$2,I;Aa	a0;J$36,G,M;D	M,M;Y(H)(M),M;AJ$2,M,a7;a0:R$1,I;k	a2;J$44,G,K;D	K,K;C(H)(K),K;R$0,K;AU	a1;J$40,G,G;D	G,G;C(H)(G),K;J$1,K,K;C	K,(H)(G);Q	a5;a1:A$5,E
C E,r0+16(FP)
Z(c)
a2:T$2,I,M;R$1,M;AI	a4;R$1,K;k	a5;J$44,G,G;D	G,G;C(H)(G),K;R$0,K;AU	a3;A$1,K;C	K,(H)(G);Q	a5;a3:A$5,E
C E,r0+16(FP)
Z(c)
a4:J$40,G,M;D	M,M;C(H)(M),M;R$1,M;AU	a6;R$1,K;k	a5;J$44,G,G;D	G,G;A$1,K;C	K,(H)(G);a5:C	I,(H)(F);Q	a8;a6:A$5,E
C E,r0+16(FP)
Z(c)
a7:A$8,E
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn23283(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),K;J$16,G,M;D	M,M;AA(K)(M),P;A$36,S;AG	P,S;s	a0;D	G,E;A(K)(E),E;Q	a9;a0:AH$3,P,a6;D	G,E;l(K)(E),F0;l	·gcf64_c3dfffffffffffff(SB),F1;AR	F1,F0;BPL	a1;A$-9223372036854775808,E;Q	a9;a1:l	·gcf64_43dfffffffffffff(SB),F1;AR	F0,F1;BPL	a2;A$9223372036854775807,E;Q	a9;a2:AR	F0,F0;s	a3;A	f,E;Q	a9;a3:l	·gcf64_c3e0000000000000(SB),F1;AR	F1,F0;AI	a4;A$-9223372036854775808,E;Q	a9;a4:l	·gcf64_43e0000000000000(SB),F1;AR	F0,F1;AI	a5;A$9223372036854775807,E;Q	a9;a5:FCVTZSD	F0,E;Q	a9;a6:A$18,S;AG	P,S;k	a7;A	f,E;Q	a9;a7:J$8,G,S;D	S,S;C(K)(S),X;N	X,a8;A	f,E;Q	a9;a8:
A	E,m+0(FP)
C	G,l0+8(FP)
A	M,80a;C	80(E),M;C	M,68a;T$16,M,P;C	P,80(E);T$8,M,P;D	P,P;A	P,72a;A	f,(K)(P);C(K)(S),P;J$12,G,S;D	S,S;C(K)(S),H;J$18,G,S;D	S,S;Y(K)(S),F;T$8,M,I;A	P,G;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn23037(SB);C 32a,E
A	m+0(FP),K
A	32(K),M;A	72a,P;A(M)(P),P;C	68a,S;C	S,80(K);A	80a,K;AA(M)(K),S
C	l0+8(FP),G
A	P,E;A	S,P;A	M,I;A	K,M;A	I,K;a9:D	G,G;A	E,(K)(G);A$62016,E;r	E,P,E;AT$4,E,E;AF	E,(K)(M)
Z(c)

TEXT ·Fn2346(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C l3+28(FP),F
C	80(E),F;C	F,64a;T$256,F,K;C	K,68a;C	K,80(E);T$224,F,G;A	f,I;A$224,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
A	m+0(FP),E
C	l0+8(FP),G
A	l1+16(FP),I
A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn2343(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F;C	64a,K;T$194,K,M;D	M,M;A$1,P;q	P,(F)(M);T$218,K,M;D	M,M;A$257,S;AF	S,(F)(M);T$196,K,M;D	M,M;q	P,(F)(M);T$222,K,M;D	M,M;q	P,(F)(M);C	68a,I;D	I,M;A$72340172838076673,P;A	P,(F)(M);T$248,K,M;D	M,M;A	P,(F)(M);T$240,K,M;D	M,M;A	P,(F)(M);T$232,K,M;D	M,M;A	P,(F)(M)
A	l1+16(FP),G
AH$5,G,a0;T$129,K,G;A$1,I;A$129,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
A	m+0(FP),E
C	68a,I;a0:
C	l0+8(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn2344(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a2;a1:A	f,E
C E,r0+32(FP)
Z(c)
a2:C	64a,G;C	G,80(H);A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn23834(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;J$8,G,F;D	F,F;C(H)(F),F;J$16,F,K;D	K,K;AF(H)(K),K;AH$31,K,a0;J$8,F,I;D	I,I;C(H)(I),I;Q	a1;a0:
C	G,l0+8(FP)
A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn23012(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a8;A	32(H),F
C	l0+8(FP),G
A	F,H;A	E,I
A	m+0(FP),E
a1:N	I,a2;l	f,F1;Q	a4;a2:J$32,I,F;D	F,F;Y(H)(F),F;U	F,a3;D	I,F;J$8,I,I;D	I,I;l(H)(I),F0;l	F0,I;J	I,I,I;l(H)(F),F1;A$9007199254740992,F;As	F,I;z	a4;AK	F0,F1,F1;Q	a4;a3:J$16,I,I;D	I,I;A(H)(I),I;Al	I,F1;a4:D	G,I;C(H)(I),G;J$17,G,I;D	I,I;Y(H)(I),I;A$144,F;AG	F,I;k	a5;J$16,G,E;D	E,E;A$1,I;AF	I,(H)(E);Q	a6;a5:C	G,60a;l	F1,64a;A E,8a;C G,16a;O ·gcasmFwdFn22918(SB)
A	m+0(FP),I
C	40(I),H;N	H,a8;A	32(I),H;C	60a,G;l	64a,F1;a6:AR	F1,F1;k	a7;J$16,G,E;D	E,E;A$8,I;AF	I,(H)(E);D	G,E;l	F1,(H)(E);a7:
Z(c)
a8:
Z(c)

TEXT ·Fn23864(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;D	I,F;Y(H)(F),F;R$168,F;k	a0;J$7,I,F;D	F,F;Y(H)(F),F;AG$3,F;k	a0;J$24,G,F;D	F,F;C(H)(F),F;J$12,F,K;D	K,K;C(H)(K),K;J$44,I,M;D	M,M;C(H)(M),M;R	K,M;k	a0;D	G,G;C(H)(G),G;J$280,G,K;D	K,K;C(H)(K),K;U	K,a0;J$44,I,I;D	K,M;C(H)(M),M;R	I,M;k	a3;J$280,G,G;Q	a1;a0:A	f,E
C E,r0+16(FP)
Z(c)
a1:J$12,K,I;D	I,I;C(H)(I),M;D	G,G;C	M,(H)(G);J$4,F,G;D	G,G;C(H)(G),M;J$1,M,M;C	M,(H)(G);D	F,G;C(H)(G),F;C	F,(H)(I);C	K,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a2:A	G,K;a3:J$12,K,G;D	G,G;C(H)(G),G;U	G,a0;D	G,M;C(H)(M),M;R	I,M;k	a2;U	F,a0;J$12,K,I;A	G,K;A	I,G;Q	a1

TEXT ·Fn2399(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$32,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;A	·_consts+200(SB),M;C(F)(M),M;T$28,K,P;D	P,P;C	M,(F)(P);D	H,M;T$4,K,P;C	P,(F)(M);T$24,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$20,K,M;D	M,M;T$12,K,K;C	K,(F)(M);A$8696296,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a3;A	32(F),K;C	68a,M;T$4,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;T$8,P,P;D	P,P;C(K)(P),G;N	G,a0;A	·_consts+208(SB),M;C(K)(M),G;A	F,E;A$9048492,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:T$8,M,P;D	P,P;C(K)(P),I;T$12,M,M;D	M,M;C(K)(M),H;A	F,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn2426(SB);A 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:
Z(c)
a2:A	32(F),G
C	l1+12(FP),I
J$8,I,H;D	H,H;A$4,K;C	K,(G)(H);D	I,I;A	E,(G)(I);a3:C	68a,E;C	E,80(F)
Z(c)

TEXT ·Fn2410(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;U	G,a7
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),I;A	·_consts+216(SB),H;J	G,H,H;D	H,H;C(I)(H),I;U	I,a0;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn16556(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6
C	l0+8(FP),G
a0:A E,8a;C G,16a;O ·gcasmFwdFn2411(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),H;A	·_consts+224(SB),F
C	l0+8(FP),G
J	G,F,F;D	F,F;C(H)(F),F;U	F,a1;A	·_consts+232(SB),K;J	G,K,K;D	K,K;Y(H)(K),K;R$1,K;k	a1;A	F,G;A$3,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11207(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a6;A	32(E),H
C	l0+8(FP),G
a1:D	G,F;C(H)(F),K;AD$1,K;s	a3;A	·_consts+256(SB),M;J	G,M,M;D	M,M;Y(H)(M),M;R$1,M;k	a2;A	F,64a;A	·_consts+264(SB),F;J	G,F,F;D	F,F;C(H)(F),I;A	K,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn2412(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A	32(E),I;A	64a,H;C(I)(H),K;a2:A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),E
A	32(E),H
C	l0+8(FP),G
a3:A	·_consts+240(SB),I;J	G,I,I;D	I,I;C(H)(I),I;U	I,a4;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),H;A	·_consts+240(SB),I
C	l0+8(FP),G
J	G,I,I;D	I,I;C	f,(H)(I);a4:A	·_consts+248(SB),I;J	G,I,I;D	I,I;C(H)(I),I;U	I,a5;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),I;A	·_consts+248(SB),H
C	l0+8(FP),G
J	G,H,H;D	H,H;C	f,(I)(H);a5:A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;U	I,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn24148(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),X;C	96(E),W;T	W,X,W;R$65536,W;AP	a0;O Hp5(SB);Q	ac;a0:A	32(E),W;T$32,X,X;C	X,80(E);D	G,X;C(W)(X),X;J$12,X,X;D	X,X;C(W)(X),G;J$100,G,d;D	d,d;A	f,(W)(d);N	I,a1;A	f,G;Q	a7;a1:
A	E,m+0(FP)
A	X,112a;J$76,G,g;D	g,g;C(W)(g),n;N	n,a3
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
C	G,92a;A	d,104a;A	g,96a;A E,8a;C G,16a;O ·gcasmFwdFn24023(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),X;U	E,a2;A	X,W;A	E,G;A	I,E;A	112a,X;Q	a7;a2:A	I,E;C	92a,G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),F
C	l4+24(FP),K
A	104a,d;A	96a,g;A	X,W;A	112a,X;a3:J$84,G,n;D	n,n;C(W)(n),n;U	n,a4;J$8,n,P;D	P,P;C(W)(P),P;u	56(E),(S,d);C(W)(g),G;t	d,P;z	ab;J	P<<4,S,P;u(P),(P,y);A	Ty10(SB),S;t	S,P;k	aa;A(y),P;A	K,M;A	H,K;A$8,H;A	I,S;A	F,I;A	S,F;O(P)
A	m+0(FP),P
C	40(P),S;N	S,a5;A	32(P),W;A	112a,X;A	E,G;A	P,E;Q	a7;a4:J$104,G,n;D	n,n;J$80,G,w;D	w,w;C(W)(w),w;J$12,w,w;D	w,w;C(W)(w),w;u	56(E),(AC,AL);C(W)(g),G;C(W)(d),M;C(W)(n),P;t	AL,w;z	a9;J	w<<4,AC,W;u(W),(W,y);A	Ty3(SB),d;t	d,W;k	a8;A(y),X;A	K,S;A	H,K;A$8,H;A	I,W;A	F,I;A	W,F;O(X)
A	m+0(FP),X
C	40(X),W;U	W,a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A	32(X),W;A	E,G;A	X,E;A	112a,X;a7:C(W)(X),I;J$100,I,I;D	I,I;A	f,(W)(I);C	80(E),I;J$32,I,I;C	I,80(E);A	G,E
C E,r0+32(FP)
Z(c)
a8:A	W,E;A	d,G;A	Ty1(SB),I;O	Tsig(SB);a9:A	AL,E;O	Tbnd(SB);aa:A	P,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn24327(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;C	80(E),P;C	P,76a;T$16,P,S;C	S,80(E);T$4,P,S;D	S,S;A	S,80a;C	f,(M)(S);U	I,a0;J$1075,I,X;D	X,X;Y(M)(X),X;AH$6,X,a0;J$2064,I,X;D	X,X;C(M)(X),X;U	X,a1;U	G,a0;J$4,X,X;D	X,X;C(M)(X),X;R$0,X;AU	a2;a0:N	G,a3;A	f,G;Q	a7;a1:U	G,a6;a2:D	G,X;C(M)(X),X;J$8,X,X;D	X,X;C(M)(X),X;R$0,X;AQ	a3
C	G,l0+8(FP)
C	I,l1+12(FP)
A$9243814,H;A	f,F;A	G,K;A	I,G;A	K,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),M
C	l0+8(FP),G
C	l1+12(FP),I
C	76a,P;A	80a,S;a3:D	G,X;C(M)(X),X;J$52,X,X;D	X,X;C(M)(X),M;u	56(E),(X,W);t	W,M;z	a9;J	M<<4,X,M;u(M),(M,y);A	Ty11(SB),X;t	X,M;k	a8;A(y),M;T$4,P,K;A$15,H;A	f,F;O(M)
A	m+0(FP),M
C	40(M),P;U	P,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	32(M),G;A	80a,I;C(G)(I),G;R$0,E;v	EQ,G,f,G;A	M,E;C	76a,P;Q	a7;a6:A	f,G;a7:C	P,80(E);A	G,E
C E,r0+16(FP)
Z(c)
a8:A	M,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AN$0

TEXT ·Fn24423(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
A	32(E),F;C	80(E),K;T$16,K,M;C	M,80(E);T$12,K,M;T$8,K,P;D	P,P;A	f,(F)(P);D	M,M;C	G,(F)(M);D	G,S;C(F)(S),S;U	S,a3;T$4,K,X;D	X,X;C(F)(X),W;U	W,a0;D	W,W;C(F)(W),W;C	W,(F)(X);N	W,a5;a0:C(F)(P),W;J$16,G,d;D	d,d;C(F)(d),d;R	W,d;AZ	a3;J	W<<2,S,S;Q	a2;a1:J$4,S,S;a2:D	S,g;C(F)(g),g;N	g,a4;J$1,W,W;R	W,d;k	a1;a3:A	f,W;Q	a5;a4:C	g,(F)(X);J$1,W,S;C	S,(F)(P);A	g,W;a5:U	W,a6
A	E,m+0(FP)
C	I,l1+12(FP)
A	H,l2+16(FP)
A	F,80a;C	K,44a;A	P,72a;A	M,64a;A$-1,G;A	f,S;Q	a9;a6:A	f,G;a7:C	K,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a8:A	g,W;a9:J$4,W,X;D	X,X;C(F)(X),X;D	X,X;C(F)(X),X;N	X,ah;aa:C(F)(M),X;D	X,W;C(F)(W),W;U	W,ae;T$4,K,d;D	d,d;C(F)(d),g;U	g,ab;D	g,g;C(F)(g),g;C	g,(F)(d);N	g,ag;ab:C(F)(P),g;J$16,X,X;D	X,X;C(F)(X),X;R	g,X;AZ	ae;J	g<<2,W,W;Q	ad;ac:J$4,W,W;ad:D	W,n;C(F)(n),n;N	n,af;J$1,g,g;R	g,X;k	ac;ae:A	f,g;Q	ag;af:C	n,(F)(d);J$1,g,X;C	X,(F)(P);A	n,g;ag:N	g,a8;A	S,G;Q	a7;ah:J$4,X,W;D	W,W;C(F)(W),W;J$444,W,d;D	d,d;C(F)(d),d;N	d,al;J$440,W,d;D	d,d;Y(F)(d),d;A$5,g;AG	g,d;k	al;J$120,W,d;D	I,g;A(F)(g),g;D	d,d;A(F)(d),d;T	d,g,d;A$9223372036854774,g;t	g,d;AQ	ai;A$9223372036854775807,d;Q	ak;ai:As	g,d;AP	aj;A$-9223372036854775808,d;Q	ak;aj:C	X,32a;C	W,36a;A	d,56a;C	S,40a;A	G,48a;J$8,I,I;D	I,I;C(F)(I),I;J$128,W,H;D	H,H;C(F)(H),H;T	H,I,E;A$1000,G;U G,gcasmdivs608;AD$1,G;s gcasmdivs608;SDIVW G,E,E;B gcasmdivd608;gcasmdivs608:V(E,G),8a;O Hp273(SB);C 16a,E;gcasmdivd608:C	E,I;A	56a,H;A$1000,F;MADD	H,I,F,I
A	m+0(FP),E
A	48a,G
A	l2+16(FP),H
A	80a,F;C	44a,K;A	64a,M;A	72a,P;C	40a,S;C	32a,X;C	36a,W;A	I,d
C	l1+12(FP),I
ak:t	G,d;AB	GT,g;t	d,H;AB	LE,n;r	n,g,g;R$0,g;v	NE,d,G,G;v	NE,W,S,S;al:J$12,X,X;D	X,X;C(F)(X),X;N	X,ah;Q	aa

TEXT ·Fn24484(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),M;C	80(E),P;T$16,P,S;C	S,80(E);D	F,X;C	f,(M)(X);N	G,a0;A$2,G;Q	a7;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	P,96a;C	S,108a;A	X,112a;J$4,G,P;D	P,P;C(M)(P),P;J$8,G,S;D	S,S;C(M)(S),S;J$4,S,S;D	S,S;C(M)(S),M;C	M,100a;A	P,G;A	F,K;A	H,F;A	I,H;A	M,I;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn24312(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a5;C	100a,G;N	G,a1;C	96a,P;A	E,G;A	M,E;Q	a7;a1:A	32(M),K;J$1075,G,P;D	P,P;Y(K)(P),P;AJ$6,P,a2;C	96a,P;A	E,G;A	M,E;Q	a7;a2:J$2064,G,P;D	P,P;C(K)(P),P;U	P,a3;J$4,P,P;D	P,P;C(K)(P),P;R$0,P;AU	a3;C	96a,P;A	E,G;A	M,E;Q	a7;a3:
C	l0+8(FP),I
D	I,P;C(K)(P),P;J$8,P,P;D	P,P;C(K)(P),P;R$0,P;AU	a4;C	96a,P;A	E,G;A	M,E;Q	a7;a4:C	E,104a;A	112a,P;C(K)(P),P;C	96a,S;T$8,S,X;D	X,X;C	P,(K)(X);T$12,S,P;D	P,P;C	E,(K)(P);C	108a,F;D	F,P
C	l2+16(FP),S
C	S,(K)(P);A	M,E;A$8441209,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:A	f,E
C E,r0+24(FP)
Z(c)
a6:A	K,E;C	96a,P;C	104a,G;a7:C	P,80(E);A	G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn24494(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),P;T$16,P,S;A	32(E),X;C	S,80(E);U	G,a5;J$1075,G,S;D	S,S;Y(X)(S),S;AH$6,S,a5;J$2064,G,S;D	S,S;C(X)(S),S;U	S,a0;J$4,S,S;D	S,S;C(X)(S),S;R$0,S;AQ	a5;A	·_consts+1112(SB),S;C(X)(S),S;R$0,S;AU	a1;Q	a5;a0:A	·_consts+1112(SB),S;C(X)(S),S;R$0,S;AQ	a5;a1:J$80,G,S;D	S,S;A(X)(S),S;AH$63,S,a2;A	f,S;Q	a4;a2:J$8,G,S;D	S,S;C(X)(S),S;R$15,S;AZ	a3;A$9335841,S;Q	a4;a3:A	·_consts+1120(SB),W;J	S<<2,W,S;D	S,S;C(X)(S),S;a4:
A	E,m+0(FP)
C	P,84a;T$4,P,P;D	P,P;C	H,(X)(P);A	f,F;A	I,K;A	H,M;A$27921240,I;A	S,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn24490(SB)
A	m+0(FP),P
C	40(P),S;N	S,a6;A	P,E;C	84a,P;a5:C	P,80(E)
Z(c)
a6:
Z(c)

TEXT ·Fn24544(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A l4+24(FP),K
q(E),AV;U	H,ac;A	32(E),M;J	I,H,P;T$1,P,P;D	P,P;Y(M)(P),P;R$46,P;k	a0;R$1,H;s	ac;T$1,H,H;a0:A	·_consts+1128(SB),P;C(M)(P),M;u	56(E),(P,S);t	S,M;z	ah;J	M<<4,P,M;u(M),(M,y);A	Ty5(SB),P;t	P,M;k	ag
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	F,l3+20(FP)
A	K,l4+24(FP)
C	H,80a;A(y),F;J$32,H,I;A$1,G;O(F)
A	m+0(FP),H
A	32(H),F;C	40(H),K;N	K,a2;U	E,ad;C	E,84a;C	80a,G;U	G,a1;A	F,96a;J$25,E,F;A	H,E
C	l1+12(FP),I
A	G,H;A	F,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	84a,E
A	m+0(FP),H
A	96a,F;a1:J$16,E,I;D	I,I
A	l4+24(FP),K
A	K,(F)(I);J$24,E,I;D	I,I;Y(F)(I),K;r$254,K,K
C	l3+20(FP),M
AT	M,K,K;q	K,(F)(I)
C	l0+8(FP),I
J$12,I,K;D	K,K;C(F)(K),M;A$10000,P;R	P,M;k	a4;A	K,88a;D	I,I;C(F)(I),G;J$4,G,I;D	I,I;C(F)(I),I;C	I,76a;A	H,E;A E,8a;C G,16a;O ·gcasmFwdFn24677(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),H;A	·_consts+1136(SB),F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	af;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),G;t	G,H;k	ae;A(y),I;C	76a,G;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:A	f,E
C E,r0+32(FP)
Z(c)
a3:A	32(I),F;C	84a,E
C	l0+8(FP),I
A	88a,K;a4:J$4,E,G;D	G,G;C	E,(F)(G);D	E,G;C	I,(F)(G);C(F)(K),G;N	G,a5;J$8,E,H;D	H,H;A	f,(F)(H);D	I,H;C	E,(F)(H);J$4,I,I;D	I,I;C	E,(F)(I);Q	ab;a5:J$4,I,H;D	H,H;C(F)(H),M;J$12,M,P;U	M,a6;A	P,S;Q	a7;a6:A	P,S;A	I,P;a7:D	P,P;C(F)(P),P;J$8,E,X;D	X,X;C	M,(F)(X);J$12,E,X;D	X,X;C	P,(F)(X);U	M,aa;D	S,I;C(F)(I),M;N	M,a8;C	E,(F)(H);Q	a9;a8:J$8,M,H;D	H,H;C	E,(F)(H);a9:C	E,(F)(I);Q	ab;aa:D	I,I;C(F)(I),H;J$8,H,H;D	H,H;C	E,(F)(H);C	E,(F)(I);ab:J$1,G,G;C	G,(F)(K);ac:A	f,E
C E,r0+32(FP)
Z(c)
ad:A$27,E
C E,r0+32(FP)
Z(c)
ae:A	H,E;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:A	M,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ah:O	Tbnd(SB);AN$0

TEXT ·Fn24581(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$1724,G,K;D	K,K;Y(F)(K),M;A$253,P;r	P,M,M;q	M,(F)(K);J$1740,G,K;D	K,K;Y(F)(K),M;r	P,M,M;q	M,(F)(K);J$16,G,K;D	K,K;J$1604,G,M;D	M,M;C(F)(K),K;C	K,76a;J$1600,G,P;C(F)(M),S;U	S,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	P,72a;A	M,80a;D	P,K;C(F)(K),I;A	S,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn24582(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	76a,K;A	80a,M;C	72a,P;a0:C(F)(M),S;U	S,a1;D	P,P;C(F)(P),P;D	P,P;q	f,(F)(P);a1:C	f,(F)(M);N	I,a6;N	H,a6;J$441,K,M;D	M,M;Y(F)(M),M;AH$0,M,a2;A	f,I;Q	a6;a2:J$1072,G,M;D	M,M;Y(F)(M),M;AH$0,M,a3;A	f,I;Q	a6;a3:J$184,G,M;D	M,M;D(F)(M),M;J$136,G,P;D	P,P;A(F)(P),P;J$176,G,S;D	S,S;D(F)(S),F;J	F,P,F;t	F,M;AP	a4;A	f,I;Q	a6;a4:A$8654116,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;C	76a,G;U	G,a5;A E,8a;C G,16a;O ·gcasmFwdFn24323(SB);C 24a,E;N	E,a5
A	m+0(FP),G
A	32(G),G;C	76a,I;J$440,I,I;D	I,I;C(G)(I),H;AT$4,H,H;C	H,(G)(I);a5:A$52,I;a6:A	I,E
C E,r0+24(FP)
Z(c)
a7:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn24676(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),E;J$4,H,F;D	F,F;C	I,(E)(F);D	H,I;C	G,(E)(I);J$12,G,I;D	I,I;C(E)(I),F;N	F,a0;J$8,H,K;D	K,K;A	f,(E)(K);D	G,K;C	H,(E)(K);J$4,G,G;D	G,G;C	H,(E)(G);Q	a6;a0:J$4,G,K;D	K,K;C(E)(K),M;J$12,M,P;U	M,a1;A	P,S;Q	a2;a1:A	P,S;A	G,P;a2:D	P,P;C(E)(P),P;J$8,H,X;D	X,X;C	M,(E)(X);J$12,H,X;D	X,X;C	P,(E)(X);U	M,a5;D	S,G;C(E)(G),M;N	M,a3;C	H,(E)(K);Q	a4;a3:J$8,M,K;D	K,K;C	H,(E)(K);a4:C	H,(E)(G);Q	a6;a5:D	G,G;C(E)(G),K;J$8,K,K;D	K,K;C	H,(E)(K);C	H,(E)(G);a6:J$1,F,G;C	G,(E)(I)
Z(c)

TEXT ·Fn24693(SB),$48-44
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C l3+28(FP),F
C l4+32(FP),K
C l5+36(FP),M
q(E),AV;U	G,a3;A	32(E),P;J$28,G,S;D	S,S;C(P)(S),X;U	X,a1;J$32,G,W;D	W,W;u	56(E),(d,g);C(P)(W),P;t	g,X;z	a5;J	X<<4,d,X;u(X),(X,y);A	Ty4(SB),W;t	W,X;k	a4
A	E,m+0(FP)
C	G,l0+8(FP)
A	I,l1+16(FP)
C	H,l2+24(FP)
C	F,l3+28(FP)
C	K,l4+32(FP)
C	M,l5+36(FP)
A	S,32a;A(y),I;A	P,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),P
C	l0+8(FP),G
A	l1+16(FP),I
C	l2+24(FP),H
C	l3+28(FP),F
C	l4+32(FP),K
C	l5+36(FP),M
A	32a,S;Q	a1;a0:A	f,E
C E,r0+40(FP)
Z(c)
a1:J$24,G,X;D	X,X;A	f,(P)(X);J$16,G,W;D	W,W;A	f,(P)(W);J$100,G,W;D	W,W;C	f,(P)(W);J$92,G,W;D	W,W;A	f,(P)(W);J$64,G,W;D	W,W;A	f,(P)(W);J$36,G,d;D	d,d;C	f,(P)(d);J$8,G,d;D	d,d;C	f,(P)(d);J$360,G,g;D	g,g;A$1,n;C	n,(P)(g);J$72,G,g;D	g,g;C	f,(P)(g);J$12,G,g;D	g,g;C(P)(g),n;r$-5,n,n;C	n,(P)(g);J$32,G,g;D	g,g;C	G,(P)(g);U	H,a2;A	I,(P)(W);C	M,(P)(g);C	K,(P)(S);C	F,(P)(X);J$20,G,G;D	G,G;C	H,(P)(G);A$3,G;C	G,(P)(d);a2:A	f,E
C E,r0+40(FP)
Z(c)
a3:A$43,E
C E,r0+40(FP)
Z(c)
a4:A	X,E;A	W,G;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);AN$0

TEXT ·Fn24744(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;T$16,K,H;C	H,80(E);J$8,G,M;D	M,M;C(F)(M),P;R	P,I;s	a7
A	E,m+0(FP)
C	K,72a;J$1075,G,S;D	S,S;Y(F)(S),S;AH$6,S,a4;J$2064,G,S;D	S,S;C(F)(S),S;U	S,a0;J$4,S,S;D	S,S;C(F)(S),S;R$0,S;AQ	a4;A	·_consts+1112(SB),S;C(F)(S),S;R$0,S;AU	a1;Q	a4;a0:A	·_consts+1112(SB),S;C(F)(S),S;R$0,S;AQ	a4;a1:
C	I,l1+12(FP)
A	M,80a;C	P,76a;R$15,I;AI	a2;A	·_consts+1120(SB),S;J	I<<2,S,S;D	S,S;C(F)(S),S;Q	a3;a2:A$9335841,S;a3:
C	G,l0+8(FP)
D	H,K;C	S,(F)(K);A$9158803,I;A E,8a;V(G,I),16a;C H,24a;O ·Fn24494(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F
C	l0+8(FP),G
C	l1+12(FP),I
C	72a,K;A	80a,M;C	76a,P;a4:C	I,(F)(M);C	I,H;r$31,H,H;A$1,M;AS	H,M,H;A$39927,M;AG	M,H;k	a7;A	·_consts+1144(SB),H;J	I<<2,H,H;D	H,H;C(F)(H),H;u	56(E),(F,M);t	M,H;z	a9;J	H<<4,F,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	a8;A(y),H;A	P,I;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a6;a5:
Z(c)
a6:A	H,E;C	72a,K;a7:C	K,80(E)
Z(c)
a8:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AN$0

TEXT ·Fn25177(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;Aa	a0;A	32(E),F;T$32,H,H;C	H,80(E);J$1,I,H;J$8,G,K;D	K,K;C(F)(K),K;R	H,K;BB	LS,K,I,H;R	H,I;z	a2
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,40a;AS$2,I,K;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a3:J$4,K,K;A	M,I;a4:D	G,M;C(F)(M),P;J	K,P,S;D	S,S;C(F)(S),S;U	S,a6;J$4,G,X;D	X,X;C(F)(X),X;U	X,a5;u	56(E),(F,P);t	P,X;z	a9;J	X<<4,F,F;u(F),(F,y);A	Ty9(SB),P;t	P,F;k	a8;A	M,48a;C	K,44a;C	I,36a;A(y),H;A	I,G;A	S,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a7;A	32(E),F;A	48a,H;C(F)(H),P
C	l0+8(FP),G
C	36a,I;C	40a,H;C	44a,K;a5:J	K,P,M;D	M,M;C	f,(F)(M);J$12,G,M;D	M,M;C(F)(M),P;T$1,P,P;C	P,(F)(M);a6:J$1,I,M;R	M,H;k	a3;Q	a2;a7:
Z(c)
a8:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AN$0

TEXT ·Fn25187(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;N	I,a0;J$2164,G,F;D	F,F;C(H)(F),F;Q	a1;a0:J$440,I,F;D	F,F;C(H)(F),K;r$-65,K,K;C	K,(H)(F);J$2164,G,F;D	F,F;C(H)(F),F;AH$7,F,a1;J$36,I,K;D	K,K;C(H)(K),K;J$25,K,K;D	K,K;Y(H)(K),K;r$16,K,K;r$-129,F,M;R$0,K;v	NE,F,M,F;a1:J$2164,G,K;D	K,K;r$-2049,F,F;C	F,(H)(K);J$1072,G,F;D	F,F;J$279,G,K;D	K,K;Y(H)(K),M;r$254,M,M;C(H)(F),F;AE$29,F,$1,P;AT	M,P,M;q	M,(H)(K);AH$29,F,a2;J$2163,G,F;D	F,F;A$5,K;q	K,(H)(F);a2:
A	E,m+0(FP)
C	G,l0+8(FP)
J$120,G,H;A	G,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn24967(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a3;A	32(H),G
C	l0+8(FP),I
J$1128,I,H;D	H,H;A	f,(G)(H);J$1240,I,H;D	H,H;A	f,(G)(H);J$1136,I,H;D	H,H;A	f,(G)(H);J$1232,I,H;D	H,H;A	f,(G)(H);J$1560,I,H;D	H,H;C	f,(G)(H);J$1584,I,H;D	H,H;A	f,(G)(H);J$1336,I,H;D	H,H;A	f,(G)(H);J$1592,I,H;D	H,H;A	f,(G)(H);J$1564,I,I;D	I,I;Y(G)(I),H;A$249,F;r	F,H,H;q	H,(G)(I);a3:
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn25304(SB),$80-12
L
A m+0(FP),E
A	32(E),I;A	·_consts+1152(SB),H;C(I)(H),H;A$24609188,F;R	F,H;k	a2;A	·_consts+1160(SB),H;C(I)(H),H;U	H,a2
A	E,m+0(FP)
A$9311892,G;A E,8a;C G,16a;O ·gcasmFwdFn24786(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),H;A	·_consts+1160(SB),F;C(H)(F),F;U	E,a1;U	F,a1;A	F,G;A$27921684,K;Q	a6;a0:A	f,E
C E,r0+8(FP)
Z(c)
a1:A	·_consts+1152(SB),K;C	F,(H)(K);A	·_consts+1136(SB),F;C(H)(F),H;u	56(I),(F,K);t	K,H;z	a4;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),G;t	G,H;k	a3;A(y),H;A	E,G;A	I,E;O(H)
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),I;a2:A	·_consts+1152(SB),G;C(I)(G),G;D	G,G;C(I)(G),E
C E,r0+8(FP)
Z(c)
a3:A	H,E;A	Ty1(SB),I;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	F,M;A	K,F;A	M,K;a6:J$4,F,F;D	F,F;C(H)(F),F;N	F,a7;AT	F,E,F;R$0,F;AB	EQ,F;Q	a9;a7:D	E,M;Y(H)(M),M;U	M,a8;J$1,E,P;Q	ac;a8:D	F,M;Y(H)(M),M;R$0,M;AB	EQ,F;a9:N	F,aa;J$4,K,F;D	F,K;C(H)(K),K;N	K,a5;A	G,F;Q	a1;aa:D	K,K;C(H)(K),F;Q	a1;ab:J$1,P,P;ac:A	·_consts+1168(SB),S;J	M,S,M;D	M,M;Y(H)(M),M;D	F,X;Y(H)(X),X;J	X,S,S;D	S,S;Y(H)(S),S;R	M,S;k	ad;D	P,M;Y(H)(M),M;J$1,F,F;N	M,ab;Q	a8;ad:A	f,F;Q	a9

TEXT ·Fn25369(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;C	80(E),M;C	M,100a;T$16,M,P;C	P,80(E);D	K,K;C(F)(K),K;U	K,a0;AD$1,G;s	a0;J$16,K,P;D	P,P;C(F)(P),P;U	P,a0;J$220,P,P;D	P,P;C(F)(P),P;R	P,G;k	a0;A$1,G;Q	a1;a0:A	f,G;a1:
A	E,m+0(FP)
C	K,108a;C	G,104a;J$16,K,H;D	H,H;C(F)(H),H;J	G<<2,H,K;J$200,K,K;D	K,K;A	K,112a;C(F)(K),F;C	F,96a;A	H,G;A$8746260,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;N	E,a2;A$-1,G;Q	a7;a2:A	32(H),M;J$68,E,P;D	P,P;C(M)(P),P;A	112a,S;C	P,(M)(S);C	100a,M;T$4,M,K;A	H,E;C	108a,G;C	104a,I
C	l1+12(FP),H
C	l2+16(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn24340(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a5;A	32(M),K;A	112a,P;C	96a,S;C	S,(K)(P);U	E,a4;R$81,E;k	a3;A	M,H;A$-6,G;Q	a7;a3:A	M,H;A$-1,G;Q	a7;a4:C	100a,P;T$4,P,P;D	P,P;A	P,112a;C(K)(P),F;A	M,E;C	108a,G;A$3,I
C	l1+12(FP),H
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn24485(SB)
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A	32(K),G;A	112a,I;C(G)(I),G;A	K,H;a7:C	100a,I;C	I,80(H);A	G,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn25375(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;C	F,76a;T$16,F,F;C	F,80(E);J$16,G,F;D	F,F;C(H)(F),G;A$8746260,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a8;C	E,84a;A	H,E
C	l0+8(FP),G
A$8398643,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn24524(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a8;C	84a,G;N	G,a0;A	H,K;C	76a,W;A$2,E;Q	a7;a0:N	E,a1;A	H,K;C	76a,W;A$2,E;Q	a7;a1:C	E,80a;Q	a3;a2:C	80a,E;A	I,G;A	K,H;a3:C	76a,K;T$1,K,F;A	G,I
C	l0+8(FP),G
A	E,K;A	H,E;A	K,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn25364(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a8;A	32(K),M;C	84a,I;J$16,I,P;D	P,P;C(M)(P),P
C	l1+12(FP),S
D	S,X;C	76a,W;T$1,W,d;D	d,d;R$0,P;AB	EQ,g;q	g,(M)(X);Y(M)(d),X;N	E,a4;U	P,a4;AH$0,X,a2;a4:AH$0,X,a5;J$52,I,G;D	G,G;C(M)(G),G;J$360,G,G;D	G,G;C(M)(G),G;r$3,G,G;Q	a6;a5:A	f,G;a6:J$44,I,I;D	I,I;C	G,(M)(I);a7:C	W,80(K)
C E,r0+16(FP)
Z(c)
a8:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn25492(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	I,an;A	32(E),H;J$1624,G,F;D	F,F;Y(H)(F),F;A	F,K;AH$0,K,a0;A$-530,G;Q	am;a0:J$492,G,M;D	M,M;C(H)(M),M;R$15,M;k	a1;A$-530,G;Q	am;a1:AJ$1,F,a4;J$24,G,M;D	M,M;C(H)(M),M;J$1452,G,P;D	P,P;C(H)(P),P;R	M,P;k	al;J$1623,G,M;D	M,M;Y(H)(M),M;r$8,F,P;AT	P,M,M;N	M,a2;J$56,G,M;D	M,M;C(H)(M),M;N	M,a3;a2:AG$12,K;s	al;Q	a4;a3:J$1548,G,M;D	M,M;C(H)(M),M;J$1432,G,P;D	P,P;C(H)(P),P;R	M,P;AW	al;AH$2,K,al;a4:AH$1,F,a5;A	f,E;Q	ak;a5:J$328,G,F;D	F,F;C(H)(F),F;U	F,a6;A$1,E;Q	ak;a6:J$32,G,F;D	F,F;C(H)(F),F;U	F,a7;A$1,E;Q	ak;a7:J$44,G,F;D	F,F;C(H)(F),F;U	F,a8;A$1,E;Q	ak;a8:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
J$72,G,G;A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,a9
A	m+0(FP),G
A	32(G),G;Q	ah;a9:
C	l0+8(FP),I
J$104,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,aa
A	m+0(FP),I
A	32(I),G;Q	ah;aa:
C	l0+8(FP),I
J$136,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,ab
A	m+0(FP),I
A	32(I),G;Q	ah;ab:
C	l0+8(FP),I
J$168,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,ac
A	m+0(FP),I
A	32(I),G;Q	ah;ac:
C	l0+8(FP),I
J$200,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,ad
A	m+0(FP),I
A	32(I),G;Q	ah;ad:
C	l0+8(FP),I
J$232,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,ae
A	m+0(FP),I
A	32(I),G;Q	ah;ae:
C	l0+8(FP),I
J$264,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E;N	E,af
A	m+0(FP),I
A	32(I),G;Q	ah;af:
C	l0+8(FP),I
J$296,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn25468(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;U	E,ag;A	I,G
C	l0+8(FP),I
Q	ai;ag:A	I,G;ah:
C	l0+8(FP),I
J$1516,I,H;D	H,H;C(G)(H),H;R$0,H;AQ	ai
C	l1+12(FP),I
A$1,E;A	G,H;Q	ak;ai:J$56,I,H;D	H,H;C(G)(H),H;N	H,aj
C	l1+12(FP),I
A	f,E;A	G,H;Q	ak;aj:J$1548,I,F;D	F,F;C(G)(F),F;J$1432,I,I;D	I,I;C(G)(I),I;R	F,I;AB	LO,I;A	I,E;A	G,H
C	l1+12(FP),I
ak:N	E,al;A$-530,G;Q	am;al:J$93,I,G;D	G,G;Y(H)(G),G;Am$30,G,$8,G;Av$31,G,$1,G;r$-512,G,G;am:A	G,E
C E,r0+16(FP)
Z(c)
an:A$-510,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn25516(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;U	I,a1;A	32(E),X;J$1604,G,W;D	W,W;Y(X)(W),W;AH$0,W,a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
J$1528,G,W;D	W,W;C(X)(W),F;J$1625,G,W;D	W,W;Y(X)(W),K;J$1532,G,W;D	W,W;C(X)(W),S;J$1524,G,I;J$1520,G,X;A	f,M;A	H,P;A	X,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn25517(SB);C 48a,E
A	m+0(FP),X
C	40(X),W;N	W,a2;AD$900,E;Aa	a3;A	32(X),W
C	l0+8(FP),G
J$24,G,d;D	d,d;C(W)(d),d;U	d,a4;J$4,G,d;D	d,d;C(W)(d),d;J$16,G,g;D	g,g;A(W)(g),g;J$28,G,n;D	n,n;C(W)(n),n;A$64,w;T	n,w,w
C	l1+12(FP),AC
AM	AC,g,g;AM	g>>33,g,g;A$-49064778989728563,AL;Aq	g,AL,g;AM	g>>33,g,g;A$-4265267296055464877,AL;Aq	g,AL,g;AM	g>>33,g,g;D	w,w;Ak	w,g,g;J	g<<2,d,w;D	w,w;C(W)(w),w;U	w,a4;D	G,w;C(W)(w),w;A$1,E;Q	a9;a0:A$-519,E
C E,r0+24(FP)
Z(c)
a1:A$-501,E
C E,r0+24(FP)
Z(c)
a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:
C E,r0+24(FP)
Z(c)
a4:A	f,E;a5:U	E,a7;J$92,E,d;D	d,d;Y(W)(d),d;AH$1,d,a6;A	f,E;Q	a3;a6:J$72,E,d;D	d,d;C(W)(d),F;J$95,E,d;D	d,d;Y(W)(d),K;J$56,E,d;D	d,d;C(W)(d),M;J$76,E,d;D	d,d;C(W)(d),S;J$68,E,I;J$64,E,H;A	X,E
C	l2+16(FP),P
A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn25517(SB);C 48a,E
A	m+0(FP),X
C	40(X),X;N	X,a2;AD$901,E;v	LE,E,f,E;Q	a3;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	AL,E;a9:J	g<<3,w,AL;D	AL,AL;A(W)(AL),AL;t	AL,AC;s	aa;J$1,E,AL;J$1,g,g;A	n,AY;r$31,AY,AY;A$-1,Au;AS	AY,Au,AY;C	AY,AY;BIC	AY,g,g;J	g<<2,d,AY;D	AY,AY;C(W)(AY),AY;R	AL,AY;z	a8;Q	a4;aa:J$8,G,d;D	d,d;C(W)(d),d;J	g<<2,d,d;D	d,d;C(W)(d),E;Q	a5

TEXT ·Fn25571(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$88,G,F;D	F,F;C(H)(F),K;A$32896,M;r	K,M,M;R$128,M;k	a1;A$11,M;r	K,M,M;R$1,M;s	a0;A$-1,E;Q	a9;a0:J$8,G,M;D	M,M;A$-1,P;A	P,(H)(M);Q	a7;a1:r$14,K,M;R$14,M;s	a2;A$-1,E;Q	a9;a2:A$17,M;AG	M,K;k	a3;A$-1,E;Q	a9;a3:AH$15,K,a5;A$129,M;r	K,M,M;R$129,M;s	a4;A$-1,E;Q	a9;a4:J$8,G,M;D	M,M;A$-1,P;A	P,(H)(M);Q	a6;a5:A$-1,P;a6:A$10240,M;r	K,M,M;R$8192,M;k	a7;A$4608,M;r	M,K,S;R	M,S;s	a7;A$-1,E;Q	a9;a7:J$8,I,I;D	I,I;Y(H)(I),I;R$5,I;s	a8;A	f,E;Q	a9;a8:J$8,G,G;D	G,G;A	P,(H)(G);r$1920,K,G;C	G,(H)(F);A	f,E;a9:
C E,r0+16(FP)
Z(c)

TEXT ·Fn25803(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$440,G,G;D	G,G;Y(F)(G),G;T$1,I,F;R$8,G;k	a4;R$253,F;AI	a3;D	I,G;Al	G,F2;l	·gcf64_406fe00000000000(SB),F3;Ad	F3,F2,F0;Aj	H,F2;l	·gcf64_3ee4f8b588e368f1(SB),F3;AO	F2,F3,F1;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);l 32a,F0;l	·gcf64_406fe00000000000(SB),F2;AO	F0,F2,F2;l$(0.5),F3;AK	F2,F3,F2;FRINTMD	F2,F2;AR$(0.0),F2;AQ	a1;l	·gcf64_41f0000000000000(SB),F0;AR	F2,F0;AI	a0;A$-1,G;Q	a2;a0:FCVTZSD	F2,G;Q	a2;a1:A	f,G;a2:A	G,I;a3:r$255,I,G;Q	a9;a4:A$65533,G;R	G,F;AI	a8;D	I,G;Al	G,F2;l	·gcf64_40efffe000000000(SB),F3;Ad	F3,F2,F0;Aj	H,F2;l	·gcf64_3ee4f8b588e368f1(SB),F3;AO	F2,F3,F1;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);l 32a,F0;l	·gcf64_40efffe000000000(SB),F2;AO	F0,F2,F2;l$(0.5),F3;AK	F3,F2,F2;FRINTMD	F2,F2;AR$(0.0),F2;AQ	a6;l	·gcf64_41f0000000000000(SB),F0;AR	F2,F0;AI	a5;A$-1,G;Q	a7;a5:FCVTZSD	F2,G;Q	a7;a6:A	f,G;a7:A	G,I;a8:A	I,G;a9:r$65535,G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn25881(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	F,72a;T$16,F,K;C	K,80(E);U	G,a2;T$1,F,I;C	I,76a;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn25836(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F
C	l0+8(FP),G
J$220,G,K;D	K,K;J$391,G,M;D	M,M;Y(F)(M),M;C(F)(K),K;AH$5,M,a0;r$768,K,K;R$768,K;AB	NE,K;Q	a1;a0:AG$2048,K;AB	EQ,K;a1:U	K,a2;J$416,G,K;D	K,K;A	K,80a;C(F)(K),G;C	76a,I;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn14991(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;A	80a,M;C	E,(K)(M);A	F,E
C	l0+8(FP),G
a2:A	f,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn25846(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;U	E,a3;C	72a,K;A	f,E;Q	a9;a3:A	32(F),H;C	72a,K;T$1,K,M;D	M,M;Y(H)(M),M;R$4,M;z	a6
C	l0+8(FP),E
U	E,a4
C	l1+12(FP),G
U	G,a4;J$272,G,I;D	I,I;C	M,(H)(I);J$8,G,G;D	G,G;C(H)(G),I;AT$2048,I,I;C	I,(H)(G);a4:J$356,E,G;D	G,G;Y(H)(G),G;AH$7,G,a5;J$536,E,G;D	G,G;C(H)(G),G;U	G,a5;A$3,E;Q	a9;a5:J$536,E,G;D	G,G;A$45455,I;C	I,(H)(G);A$3,E;Q	a9;a6:A	F,E
C	l0+8(FP),G
A$9018971,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn25816(SB)
A	m+0(FP),H
C	40(H),F;U	F,a8;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	H,F;C	72a,K;A	f,E;a9:C	K,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn26029(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),F;J$8,G,K;D	K,K;C(F)(K),M;J$12,G,P;D	P,P;C(F)(P),S;R	M,S;k	a6;J$4,G,S;D	S,S;C(F)(S),S;Ar	M,S,H;AT	M,H,M;AH$31,M,a0;A	f,G;Q	a7;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	K,88a;A	P,80a;C	H,68a;D	G,M;A	M,72a;C(F)(M),I;C	I,64a;J	H,H,S;N	S,a1;A	f,S;Q	a2;a1:A	S,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),G
C	64a,I;C	68a,H;A	88a,K;A	72a,M;A	80a,P;A	E,S
A	m+0(FP),E
a2:N	S,a3;A	f,G;Q	a7;a3:A	F,96a;C	S,(F)(M);U	H,a4;J	H,S,G;A	f,I;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
A	m+0(FP),E
C	l0+8(FP),G
C	64a,I;C	68a,H;A	96a,F;A	88a,K;A	72a,M;A	80a,P;a4:U	H,a5;C(F)(M),G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
A	m+0(FP),E
C	64a,I;A	96a,F;A	80a,P;a5:C(F)(P),H;J	H,H,H;C	H,(F)(P);A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),F;A	88a,I;C(F)(I),M
C	l0+8(FP),G
A	I,K;a6:J$1,M,I;C	I,(F)(K);D	G,I;C(F)(I),I;J$4,G,G;D	G,G;C(F)(G),G;At	M,I,G,G;a7:A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn26034(SB),$256-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;A	F,240a;D	G,K;A	K,232a;C(F)(K),E;AM	E->63,E,M;J$4,G,P;D	P,P;A	P,224a;T	E->63,M,M;C(F)(P),S;A	S,X;A	X,96a;U	S,a3;A	E,104a;C	S,68a;AM	X->63,X,W;T	X->63,W,W;Q	a1;a0:A	W,G;A	M,W;A	G,M;a1:Ah	W,a2;A	W,152a;A	M,192a;O Hp111(SB);A	104a,E
C	l1+12(FP),I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	192a,M;A	224a,P;C	68a,S;A	96a,X;A	152a,W;a2:An	W,ap;UDIV	W,M,d;MSUB	W,M,d,M;Ah	M,a0;A	W,M;a3:t$2,M;AW	a4;A	M,144a;A	M,G;An G,gcasmdivs228;As$1,G;s gcasmdivs228;Aw G,E,E;B gcasmdivd228;gcasmdivs228:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd228:A	232a,I;A	240a,H;C	E,(H)(I);A	96a,E;A	144a,G;An G,gcasmdivs252;As$1,G;s gcasmdivs252;Aw G,E,E;B gcasmdivd252;gcasmdivs252:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd252:A	224a,I;A	240a,H;C	E,(H)(I)
C	l1+12(FP),I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	224a,P;A	E,S;a4:D	I,M;A	M,216a;C(F)(M),X;J$4,I,I;D	I,I;A	I,208a;A	X,W;A	W,88a;AM	W->63,W,d;T	W->63,d,d;C(F)(I),g;A	g,E;U	g,a8;C	X,72a;C	g,64a;A	E,80a;C	S,76a;AM	E->63,E,n;T	E->63,n,n;Q	a6;a5:A	n,G;A	d,n;A	G,d;a6:Ah	n,a7;A	n,136a;A	d,184a;O Hp111(SB);A	80a,E;A	208a,I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	216a,M;A	224a,P;C	76a,S;C	72a,X;A	88a,W;A	184a,d;C	64a,g;A	136a,n;a7:An	n,ao;UDIV	n,d,w;MSUB	n,d,w,d;Ah	d,a5;A	n,d;a8:t$2,d;AW	a9;A	d,128a;A	d,G;An G,gcasmdivs504;As$1,G;s gcasmdivs504;Aw G,E,E;B gcasmdivd504;gcasmdivs504:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd504:A	E,168a;A	208a,I;A	240a,H;C	E,(H)(I);A	88a,E;A	128a,G;An G,gcasmdivs532;As$1,G;s gcasmdivs532;Aw G,E,E;B gcasmdivd532;gcasmdivs532:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd532:A	216a,I;A	240a,H;C	E,(H)(I);A	224a,F;C(H)(F),S
C	l2+16(FP),H
A	232a,K;A	I,M;A	F,P;A	168a,g;A	E,X;A	208a,I;A	240a,F;a9:R	S,g;k	aa;A$1,I;Q	ae;aa:C(F)(K),W;C	g,d;Aq	W,d,W;A$2147483648,g;J	g,W,n;A$4294967295,w;t	w,n;AZ	ab;A	f,I;Q	ae;ab:C	S,S;Aq	d,S,d;J	g,d,n;t	w,n;AZ	ac;A	f,I;Q	ae;ac:C	X,X;Aq	S,X,S;J	g,S,X;t	w,X;AI	ad;C	W,(F)(K);C	d,(F)(P);C	S,(F)(M);C	d,(F)(I);ad:AB	LS,I;ae:U	I,ag;C(F)(M),I;C(F)(K),K;J	K,I,I;A$2147483648,K;J	K,I,K;A$4294967295,M;t	M,K;AI	af;A	I,160a;D	H,K;A	K,232a;C	I,(F)(K);J$4,H,H;D	H,H;A	H,224a;AM	I->63,I,M;T	I->63,M,M;C(F)(P),P;C	P,(F)(H);A	P,E;U	P,ai;A	E,200a;AM	E->63,E,P;T	E->63,P,P;Q	al;af:A	f,E;Q	ah;ag:A	f,E;ah:
C E,r0+24(FP)
Z(c)
ai:t$2,M;AW	aj;A	M,112a;A	M,G;An G,gcasmdivs868;As$1,G;s gcasmdivs868;Aw G,E,E;B gcasmdivd868;gcasmdivs868:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd868:A	224a,I;A	240a,H;C	E,(H)(I);A	160a,E;A	112a,G;An G,gcasmdivs892;As$1,G;s gcasmdivs892;Aw G,E,E;B gcasmdivd892;gcasmdivs892:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd892:A	232a,I;A	240a,H;C	E,(H)(I);aj:A$1,E;Q	ah;ak:A	P,G;A	M,P;A	G,M;al:Ah	P,am;A	P,120a;A	M,176a;O Hp111(SB);A	200a,E;A	160a,I;A	224a,H;A	240a,F;A	232a,K;A	176a,M;A	120a,P;am:An	P,an;UDIV	P,M,S;MSUB	P,M,S,M;Ah	M,ak;A	P,M;Q	ai;an:O	Tdiv(SB);ao:O	Tdiv(SB);ap:O	Tdiv(SB);AN$0

TEXT ·Fn26035(SB),$256-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;A	F,240a;D	G,K;A	K,232a;C(F)(K),E;AM	E->63,E,M;J$4,G,P;D	P,P;A	P,224a;T	E->63,M,M;C(F)(P),S;A	S,X;A	X,96a;U	S,a3;A	E,104a;C	S,68a;AM	X->63,X,W;T	X->63,W,W;Q	a1;a0:A	W,G;A	M,W;A	G,M;a1:Ah	W,a2;A	W,152a;A	M,192a;O Hp111(SB);A	104a,E
C	l1+12(FP),I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	192a,M;A	224a,P;C	68a,S;A	96a,X;A	152a,W;a2:An	W,ap;UDIV	W,M,d;MSUB	W,M,d,M;Ah	M,a0;A	W,M;a3:t$2,M;AW	a4;A	M,144a;A	M,G;An G,gcasmdivs228;As$1,G;s gcasmdivs228;Aw G,E,E;B gcasmdivd228;gcasmdivs228:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd228:A	232a,I;A	240a,H;C	E,(H)(I);A	96a,E;A	144a,G;An G,gcasmdivs252;As$1,G;s gcasmdivs252;Aw G,E,E;B gcasmdivd252;gcasmdivs252:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd252:A	224a,I;A	240a,H;C	E,(H)(I)
C	l1+12(FP),I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	224a,P;A	E,S;a4:D	I,M;A	M,216a;C(F)(M),X;J$4,I,I;D	I,I;A	I,208a;A	X,W;A	W,88a;AM	W->63,W,d;T	W->63,d,d;C(F)(I),g;A	g,E;U	g,a8;C	X,72a;C	g,64a;A	E,80a;C	S,76a;AM	E->63,E,n;T	E->63,n,n;Q	a6;a5:A	n,G;A	d,n;A	G,d;a6:Ah	n,a7;A	n,136a;A	d,184a;O Hp111(SB);A	80a,E;A	208a,I
C	l2+16(FP),H
A	240a,F;A	232a,K;A	216a,M;A	224a,P;C	76a,S;C	72a,X;A	88a,W;A	184a,d;C	64a,g;A	136a,n;a7:An	n,ao;UDIV	n,d,w;MSUB	n,d,w,d;Ah	d,a5;A	n,d;a8:t$2,d;AW	a9;A	d,128a;A	d,G;An G,gcasmdivs504;As$1,G;s gcasmdivs504;Aw G,E,E;B gcasmdivd504;gcasmdivs504:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd504:A	E,168a;A	208a,I;A	240a,H;C	E,(H)(I);A	88a,E;A	128a,G;An G,gcasmdivs532;As$1,G;s gcasmdivs532;Aw G,E,E;B gcasmdivd532;gcasmdivs532:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd532:A	216a,I;A	240a,H;C	E,(H)(I);A	224a,F;C(H)(F),S
C	l2+16(FP),H
A	232a,K;A	I,M;A	F,P;A	168a,g;A	E,X;A	208a,I;A	240a,F;a9:R	S,g;k	aa;A$1,I;Q	ae;aa:C(F)(K),W;C	g,d;Aq	W,d,W;A$2147483648,g;J	g,W,n;A$4294967295,w;t	w,n;AZ	ab;A	f,I;Q	ae;ab:C	S,S;Aq	d,S,d;J	g,d,n;t	w,n;AZ	ac;A	f,I;Q	ae;ac:C	X,X;Aq	S,X,S;J	g,S,X;t	w,X;AI	ad;C	W,(F)(K);C	d,(F)(P);C	S,(F)(M);C	d,(F)(I);ad:AB	LS,I;ae:U	I,ag;C(F)(K),I;C(F)(M),K;T	K,I,I;A$2147483648,K;J	K,I,K;A$4294967295,M;t	M,K;AI	af;A	I,160a;D	H,K;A	K,232a;C	I,(F)(K);J$4,H,H;D	H,H;A	H,224a;AM	I->63,I,M;T	I->63,M,M;C(F)(P),P;C	P,(F)(H);A	P,E;U	P,ai;A	E,200a;AM	E->63,E,P;T	E->63,P,P;Q	al;af:A	f,E;Q	ah;ag:A	f,E;ah:
C E,r0+24(FP)
Z(c)
ai:t$2,M;AW	aj;A	M,112a;A	M,G;An G,gcasmdivs868;As$1,G;s gcasmdivs868;Aw G,E,E;B gcasmdivd868;gcasmdivs868:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd868:A	224a,I;A	240a,H;C	E,(H)(I);A	160a,E;A	112a,G;An G,gcasmdivs892;As$1,G;s gcasmdivs892;Aw G,E,E;B gcasmdivd892;gcasmdivs892:Az(E,G),8a;O Hp294(SB);A 24a,E;gcasmdivd892:A	232a,I;A	240a,H;C	E,(H)(I);aj:A$1,E;Q	ah;ak:A	P,G;A	M,P;A	G,M;al:Ah	P,am;A	P,120a;A	M,176a;O Hp111(SB);A	200a,E;A	160a,I;A	224a,H;A	240a,F;A	232a,K;A	176a,M;A	120a,P;am:An	P,an;UDIV	P,M,S;MSUB	P,M,S,M;Ah	M,ak;A	P,M;Q	ai;an:O	Tdiv(SB);ao:O	Tdiv(SB);ap:O	Tdiv(SB);AN$0

TEXT ·Fn26047(SB),$160-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),P;C	80(E),S;C	S,116a;T$16,S,X;C	X,80(E);J$82,H,X;D	X,X;AA(P)(X),W;N	W,a0;J$84,H,W;D	W,W;AA(P)(W),W;U	W,at;a0:
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
A	X,144a;U	K,a1;J$16,K,W;J$20,K,d;D	d,d;A	f,(P)(d);D	W,W;J$28,K,d;C	d,(P)(W);a1:
C	G,l0+8(FP)
T$4,S,M;A$8816850,I;A	f,H;A$-1,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn26018(SB);C 40a,E;N	E,a2
A	m+0(FP),E
A	32(E),F;A	144a,K;AA(F)(K),K
C	l0+8(FP),M
J$8,M,P;D	P,P;A	P,144a;C	K,124a;C(F)(P),S;A$16,G;Q	a4;a2:C	116a,G
A	m+0(FP),I
C	G,80(I)
C E,r0+32(FP)
Z(c)
a3:A	n,G;a4:J$4,M,X;D	X,X;A	X,136a;C(F)(X),W;N	S,a6;AD$1,W;s	aa;D	M,S;C(F)(S),d;J$4,d,g;D	g,g;C(F)(g),g;R	W,g;AI	a5;J$1,W,g;r$1048575,g,g;A$1048576,n;T	g,n,w;R$0,g;v	NE,w,f,g;MVN	g,w;R	w,W;z	a9;A	S,128a;C	G,96a;J	W,g,H;J$1,H,I;A	d,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn25954(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a8;A	136a,K;C(F)(K),W;A	128a,M;C(F)(M),d;A	H,E;C	96a,G;C	124a,K
C	l0+8(FP),M
A	144a,P;A	136a,X;a5:D	d,d;C(F)(d),d;J	W,d,d;D	d,d;q	f,(F)(d);C(F)(X),d;J$1,d,W;C	W,(F)(X);C(F)(P),S;a6:A$8,d;T	S,d,g;D	M,n;D	K,w;R	g,G;v	LO,G,g,g;J	S,g,S;C	S,(F)(P);C(F)(n),n;D	n,n;C(F)(n),n;J	W,n,W;T$1,W,W;T	g,G,n;C	g,g;r$31,g,g;A$-1,AC;AS	g,AC,g;C	g,g;C	n,AL;r$31,AL,AL;Ak	AL,w,w;BIC	g,w,g;T	S,d,S;C	S,S;r$31,S,S;AS	S,g,S;C	S,S;D	W,W;Y(F)(W),g;C	g,g;AT	S,g,S;q	S,(F)(W);C(F)(P),S;R$8,S;k	a7;C	f,(F)(P);A	f,S;a7:N	n,a3;Q	ab;a8:
C	l0+8(FP),M
A	144a,P;A	136a,X;A$1048576,n;A	E,G;A	H,E;Q	ac;a9:A$26,G;Q	ac;aa:A$1048576,n;A$26,G;Q	ac;ab:A$1048576,n;A	f,G;ac:N	G,ad
C	l2+16(FP),K
J$84,K,K;D	K,K;AA(F)(K),K;C	K,112a;C(F)(P),S;A$16,G;Q	af;ad:A	G,E;Q	a2;ae:A	w,G;af:C(F)(X),W;N	S,ah;AD$1,W;s	al;D	M,S;C(F)(S),d;J$4,d,g;D	g,g;C(F)(g),g;R	W,g;AI	ag;J$1,W,g;r$1048575,g,g;T	g,n,w;R$0,g;v	NE,w,f,g;MVN	g,w;R	w,W;z	ak;A	S,128a;C	G,92a;J	W,g,H;J$1,H,I;A	d,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn25954(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,aj;A	136a,K;C(F)(K),W;A	128a,M;C(F)(M),d;A	H,E;C	92a,G;C	112a,K
C	l0+8(FP),M
A	144a,P;A	136a,X;A$1048576,n;ag:D	d,d;C(F)(d),d;J	W,d,d;D	d,d;q	f,(F)(d);C(F)(X),d;J$1,d,W;C	W,(F)(X);C(F)(P),S;ah:A$8,d;T	S,d,g;D	M,w;D	K,AC;R	g,G;v	LO,G,g,g;J	S,g,S;C	S,(F)(P);C(F)(w),w;D	w,w;C(F)(w),w;J	W,w,W;T$1,W,W;T	g,G,w;C	g,g;r$31,g,g;A$-1,AL;AS	g,AL,g;C	g,g;C	w,AY;r$31,AY,AY;Ak	AY,AC,AC;BIC	g,AC,g;T	S,d,S;C	S,S;r$31,S,S;AS	S,g,S;C	S,S;D	W,W;Y(F)(W),g;C	g,g;AT	S,g,S;q	S,(F)(W);C(F)(P),S;R$8,S;k	ai;C	f,(F)(P);A	f,S;ai:N	w,ae;Q	am;aj:
C	l0+8(FP),M
A	136a,X;A	E,G;A	H,E;Q	an;ak:A$26,G;Q	an;al:A$26,G;Q	an;am:A	f,G;an:N	G,aq;C	116a,K;T$4,K,P;D	P,P;C(F)(P),P;C(F)(X),S;T	P,S,G;R$8,G;z	ao;A$29,G;Q	ap;ao:C	P,108a;A E,8a;C G,16a;O ·gcasmFwdFn2322(SB);C 24a,E
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),H
D	H,H;C(F)(H),H;D	H,H;C(F)(H),H;C	108a,K;J	K,H,H;D	H,H;C	E,(F)(H);A	I,E;C	116a,K;A	f,G;ap:
C	l4+24(FP),I
U	I,ar;N	G,ar;J$20,I,M;D	M,M;J$8,I,P;D	P,P;C(F)(M),H;C	H,88a;C(F)(P),M;U	M,au;D	I,P;C(F)(P),P;Q	b3;aq:A	G,E;Q	a2;ar:U	G,as;A	G,E;Q	a2;as:A	K,S;at:A	f,E;Q	a2;au:A	I,G;A E,8a;C G,16a;O ·Fn26029(SB);C 24a,E;N	E,av
A	m+0(FP),F
A$26,E;Q	b1;av:
A	m+0(FP),F
A	32(F),K
C	l4+24(FP),M
J$36,M,P;D	P,P;Y(K)(P),S;R$126,S;AZ	aw;A$24,E;Q	b1;aw:J$8,E,X;D	X,X;C	88a,H;C	H,(K)(X);J$1,S,S;D	E,X;A	X,144a;q	S,(K)(X);q	S,(K)(P)
C	l1+12(FP),G
J$4,G,P;D	P,P;C(K)(P),P;J$4,E,S;D	S,S;C	P,(K)(S);J$28,M,M;D	M,M;C(K)(M),I;A	F,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn26017(SB);C 32a,E;U	E,ax
A	m+0(FP),G
Q	b0;ax:
A	m+0(FP),E
A	32(E),I;A	144a,H;Y(I)(H),I;ay:C	I,120a
C	l3+20(FP),G
A E,8a;C G,16a;O ·Fn26029(SB);C 24a,E;N	E,az
A	m+0(FP),F
A$26,E;Q	b1;az:
A	m+0(FP),G
A	32(G),I;J$4,E,H;D	H,H;C	f,(I)(H);D	E,H;C	120a,F;q	F,(I)(H);A	f,E;b0:A	G,F;b1:C	116a,K;A	E,G;A	F,E;Q	ar;b2:T$1,M,M;J$12,P,P;b3:J$8,P,S;D	S,S;C(F)(S),S;R	H,S;k	b4;C	P,100a;C	M,104a
C	l1+12(FP),K
D	K,K;C(F)(K),K;D	K,K;C(F)(K),K;J$4,P,M;D	M,M;C(F)(M),M;J$28,I,P;D	P,P;C(F)(P),I;J	K,M,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,b5;A	F,E
C	l4+24(FP),I
C	88a,H;C	104a,M;C	100a,P;A	K,F;C	116a,K;b4:R$1,M;k	b2;Q	au;b5:C	100a,I;D	I,I;Y(K)(I),I;U	I,b6;A	F,E;Q	ay;b6:A$29,E;Q	b1

TEXT ·Fn26149(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),E;J$20,H,F;D	F,F;C(E)(F),F;U	F,a0;J$36,G,G;D	G,G;C(E)(G),F;C	I,K;r$31,F,F;A$1,M;AS	F,M,P;C	P,P;J	P,K,K;T$1,K,K;C	K,K;ASR	F,K,F;J$28,H,K;D	K,K;C(E)(K),K;C	F,P;r$31,K,K;AS	K,M,M;C	M,M;J	M,P,M;T$1,M,M;C	M,M;ASR	K,M,K;J$320,H,M;A	f,P;A	f,S;Q	a3;a0:J$4,H,G;D	G,G;C(E)(G),G;A$-1,I;a1:J$1,I,I;C	I,F;r$31,F,F;A$1,K;AS	F,K,F;R	F,G;AU	a1;J$28,H,G;D	G,G;C	I,(E)(G)
Z(c)
a2:D	M,X;C	P,(E)(X);J	P,K,P;J$4,M,M;J$1,S,S;a3:R	F,P;Aa	a2;J$4,H,P;D	P,P;C	S,(E)(P);D	M,M;C	F,(E)(M);C(E)(G),G;r$31,G,G;AS	G,K,G;J$36,H,H;D	H,H;R	G,I;v	GT,G,I,G;C	G,(E)(H)
Z(c)

TEXT ·Fn26367(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),S;C	80(E),X;C	X,100a;T$16,X,W;C	W,80(E);T$8,X,W;D	W,W;C	H,(S)(W);T$4,X,d;D	d,d;C	I,(S)(d);J$44,G,g;D	g,g;J$28,G,n;D	n,n;C	K,w;r$31,w,w;A$1,AC;AS	w,AC,w;C(S)(g),g;C(S)(n),n;A$196615,AC;AG	AC,w;s	a2;D	G,w;J$4,G,AC;D	AC,AC;C(S)(AC),AC;C(S)(w),w;AH$0,w,a0;A	·_consts+1176(SB),w;J	G,w,w;D	w,w;C(S)(w),w;U	w,a0;T$4,X,w;D	w,w;C(S)(w),AL;J$1,AL,AL;C	AL,(S)(w);a0:AH$0,AC,a1;A	·_consts+1184(SB),w;J	G,w,w;D	w,w;C(S)(w),w;U	w,a1;T$8,X,w;D	w,w;C(S)(w),AC;J$1,AC,AC;C	AC,(S)(w);a1:C(S)(d),d;C(S)(W),W;Q	a3;a2:A	H,W;A	I,d;a3:
A	E,m+0(FP)
A	·_consts+1192(SB),X;J	G,X,X;D	X,X;C(S)(X),X;J$140,X,X;D	X,X;C(S)(X),S;A$6876,X;J	X,G,G;At	I,H,g,X;J	X<<2,n,I;AE$3,S,$1,P;A	g,H;A	W,K;A	F,M;A	d,F;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;C P,40a;O ·gcasmFwdFn26369(SB)
A	m+0(FP),S
C	40(S),X;U	X,a4
Z(c)
a4:C	100a,E;C	E,80(S)
Z(c)

TEXT ·Fn26861(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),E;A$9,H;T	I,H,H;R$0,I;AB	GT,F;A	f,K;A$4,M;Q	a1;a0:D	K,P;J$24,G,S;D	S,S;J$16,G,X;D	X,X;D	G,W;J$8,G,d;D	d,d;J$48,G,G;J$1,K,K;J$2,M,g;R$4,I;AB	GT,n;J	F,n,n;C	n,n;r$31,n,n;Ak	n,P,P;R	H,P;v	LT,P,H,n;R$0,I;v	GT,n,P,P;R$1,P;A$1,n;v	LE,n,P,P;J	M,P,w;D	P,P;A$72340172838076673,AC;Aq	AC,P,P;A	P,(E)(S);A	P,(E)(X);D	w,P;Aq	AC,P,P;A	P,(E)(W);A	P,(E)(d);A	g,M;a1:R$64,K;k	a0
Z(c)

TEXT ·Fn27021(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),E;J$8,G,I;A$1,H;Q	a1;a0:D	I,F;AF	f,(E)(F);T$1,H,H;J$10,I,I;a1:N	H,a0;A	f,I;Q	a3;a2:J$138,I,I;a3:R$276,I;s	ak;J	G,I,H;J$32,H,F;A$1,K;Q	a5;a4:D	F,M;AF	f,(E)(M);T$1,K,K;J$24,F,F;a5:N	K,a4;J$42,H,F;A$2,K;Q	a7;a6:D	F,M;AF	f,(E)(M);T$1,K,K;J$10,F,F;a7:N	K,a6;J$62,H,F;A$1,K;Q	a9;a8:D	F,M;AF	f,(E)(M);T$1,K,K;J$10,F,F;a9:N	K,a8;J$68,H,F;A$1,K;Q	ab;aa:D	F,M;AF	f,(E)(M);T$1,K,K;J$6,F,F;ab:N	K,aa;J$74,H,F;A$1,K;Q	ad;ac:D	F,M;AF	f,(E)(M);T$1,K,K;J$6,F,F;ad:N	K,ac;J$80,H,F;A$1,K;Q	af;ae:D	F,M;AF	f,(E)(M);T$1,K,K;J$6,F,F;af:N	K,ae;J$86,H,F;A$1,K;Q	ah;ag:D	F,M;AF	f,(E)(M);T$1,K,K;J$6,F,F;ah:N	K,ag;J$92,H,H;A$10,F;Q	aj;ai:D	H,K;AF	f,(E)(K);T$1,F,F;J$6,H,H;aj:N	F,ai;Q	a2;ak:
Z(c)

TEXT ·Fn27090(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),E;J$4,G,H;J$4,I,F;A	f,K;Q	a1;a0:J$1,K,K;J$16,H,H;J$16,F,F;a1:R$8,K;s	a4;J	K<<2,I,M;J$132,M,M;D	M,M;C(E)(M),M;J	K<<2,G,P;J$132,P,P;D	P,P;C	M,(E)(P);A	f,M;Q	a3;a2:J	F,M,P;D	P,P;AA(E)(P),P;J	H,M,S;D	S,S;AF	P,(E)(S);J$2,M,M;a3:R$16,M;k	a2;Q	a0;a4:J$168,I,H;D	H,H;Y(E)(H),H;J$168,G,F;D	F,F;q	H,(E)(F);J$164,I,I;D	I,I;C(E)(I),I;J$164,G,G;D	G,G;C	I,(E)(G)
Z(c)

TEXT ·Fn27488(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
J	H,H,K;R	K,G;AW	a0;A	H,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn27480(SB);C 24a,E;Q	a1;a0:T	H,G,H;T$1,H,H;r$65535,H,H;T	F,G,F;T$1,F,F;r$65535,F,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn27480(SB);C 24a,E;a1:
C	l1+12(FP),G
C	l0+8(FP),I
A	f,H;A	f,F;A$-1,K;Q	a3;a2:J$1,H,H;A	M,F;A	S,K;a3:U	H,a4;J	H,G,M;T$1,M,M;Q	a5;a4:A	G,M;a5:C	M,M;r$31,M,M;A$3,P;AS	M,P,S;C	S,S;C	F,X;J	S,X,S;R	S,I;AQ	a6;A$1,F;AS	M,F,M;C	M,M;J	X,M,M;J$1,K,S;R	M,E;AP	a2;R$1,S;BB	LS,F,K,I;J	G,I,G;J	H,G,E
C E,r0+24(FP)
Z(c)
a6:T	F,I,G;r$65535,G,G;R$2,G;AW	a7;T	F,E,I;r$65535,I,I;CLZW	G,F;AM$31,F,F;C	F,K;r$31,K,K;A$2,M;AS	K,M,K;T	G,K,G;R	G,I;AB	GE,G;J	F,G,G;Q	a8;a7:A	f,G;a8:J	H,G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn27491(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;R$0,I;AU	a0;A$32768,M;Q	a1;a0:J	I<<1,H,M;T$2,M,M;D	M,M;AA(K)(M),M;a1:
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
J$40,G,P;D	P,P;AA(K)(P),P;J	I<<1,H,S;D	S,S;AA(K)(S),S;J$32,G,X;D	X,X;AE$8,P,$24,W;A(K)(X),K;A$32767,X;R	X,M;AI	a2;T	I,F,X;AE$6,M,$26,M;Ar	W,M,M;AE$1,M,$31,M;J	X<<2,M,M;T	F,I,X;J$1,X,X;AS$2,X,X;AE$6,S,$26,S;Ar	S,W,S;D	S,S;T	S>>1,X,S;T	M,P,P;D	P,P;J	S,M,M;J	P,K,K;Q	a3;a2:T	F,I,X;J$1,X,X;J	X<<2,P,P;AE$6,S,$26,S;Ar	S,W,S;D	S,S;T	S>>1,P,M;a3:
A	E,m+0(FP)
C	G,l0+8(FP)
J$16,G,G;A	K,I;A	M,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn27470(SB)
A	m+0(FP),F
A	32(F),F
C	l0+8(FP),K
J$48,K,K;D	K,K;Y(F)(K),K;U	K,a4
C	l3+20(FP),E
T$1,E,G
C	l2+16(FP),H
J	E<<1,H,I;D	I,I;AA(F)(I),K;D	K,M;R$1,G;A$1,P;v	LE,P,G,G;R$3,E;AB	GT,E;J	M>>4,E,E;J$4,E,E
C	l1+12(FP),M
A	f,P;Q	a6;a4:
Z(c)
a5:J$2,H,H;a6:D	H,S;AA(F)(S),X;q	M,W;R	W,P;AP	a7;A$32768,W;T	X,W,d;C	d,d;C	E,g;r$31,g,g;ASR	g,d,d;J	X,d,X;Q	a8;a7:D	X,W;C	E,d;r$31,d,d;Ak	d,W,W;T	W,X,X;A$32768,W;a8:AF	X,(F)(S);J$1,P,P;R	P,G;k	a5;AA(F)(I),E;R$32,K;AB	LO,G;J	E,G,E;AF	E,(F)(I);Q	a4

TEXT ·Fn27583(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;u	·_consts+1200(SB),(K,M);J	G,K,K;D	K,K;J	G,M,M;D	M,M;C(F)(M),M;C(F)(K),K;R$2,M;AW	a7;A	·_consts+1216(SB),M;J	G,M,M;D	M,M;C(F)(M),M;AH$31,M,a0;A$1,E;Q	ab;a0:D	G,G;C(F)(G),G;A	·_consts+1224(SB),P;J	G,P,G;D	G,G;C(F)(G),G;D	G,P;C(F)(P),P;N	P,a1;A$1,E;Q	ab;a1:AS$8,M,S;T	M<<4,S,M;J	P,M,M;J$4,G,G;D	G,G;C(F)(G),G;R	M,G;z	a2;A$1,E;Q	ab;a2:J$96,M,G;D	G,G;l(F)(G),F0;l$(4.0),F1;AO	F1,F0,F0;AR	F0,F0;s	a3;A	f,G;Q	a6;a3:l	·gcf64_c1e0000000000000(SB),F1;AR	F1,F0;AI	a4;A$-2147483648,G;Q	a6;a4:l	·gcf64_41e0000000000000(SB),F1;AR	F0,F1;AI	a5;A$2147483647,G;Q	a6;a5:BA	F0,G;a6:T	G,K,F;R	F,G;v	LT,F,G,K;Q	a8;a7:A	f,G;a8:J	I,H,H;R	H,G;AB	LT,F;R	G,I;AB	LE,G;AG	G,F;k	aa;R	K,I;AQ	a9;A	f,E;Q	ab;a9:R	H,K;Aa	aa;A	f,E;Q	ab;aa:A$1,E;ab:
C E,r0+24(FP)
Z(c)

TEXT ·Fn27584(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;A	·_consts+1232(SB),K;J	G,K,K;D	K,K;A	·_consts+1208(SB),M;J	G,M,M;D	M,M;C(F)(M),M;C(F)(K),K;R$2,M;AW	a7;A	·_consts+1216(SB),M;J	G,M,M;D	M,M;C(F)(M),M;AH$31,M,a0;A$1,E;Q	ab;a0:D	G,G;C(F)(G),G;A	·_consts+1224(SB),P;J	G,P,G;D	G,G;C(F)(G),G;D	G,P;C(F)(P),P;N	P,a1;A$1,E;Q	ab;a1:AS$8,M,S;T	M<<4,S,M;J	P,M,M;J$4,G,G;D	G,G;C(F)(G),G;R	M,G;z	a2;A$1,E;Q	ab;a2:J$104,M,G;D	G,G;l(F)(G),F0;l$(4.0),F1;AO	F1,F0,F0;AR	F0,F0;s	a3;A	f,G;Q	a6;a3:l	·gcf64_c1e0000000000000(SB),F1;AR	F1,F0;AI	a4;A$-2147483648,G;Q	a6;a4:l	·gcf64_41e0000000000000(SB),F1;AR	F0,F1;AI	a5;A$2147483647,G;Q	a6;a5:BA	F0,G;a6:T	G,K,F;R	F,G;v	LT,F,G,K;Q	a8;a7:A	f,G;a8:J	I,H,H;R	H,G;AB	LT,F;R	G,I;AB	LE,G;AG	G,F;k	aa;R	K,I;AQ	a9;A	f,E;Q	ab;a9:R	H,K;Aa	aa;A	f,E;Q	ab;aa:A$1,E;ab:
C E,r0+24(FP)
Z(c)

TEXT ·Fn27597(SB),$16-40
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),S
A	32(E),E;J	P,P,P;J	K,K,K;R$0,G;v	GT,G,f,G;R$0,I;v	GT,I,f,I;A	f,X;Q	a1;a0:J	F<<1,H,H;J	S<<1,P,P;J	M<<1,K,K;J$1,X,X;A	W,I;a1:R	G,X;s	a4;A	I,W;A	f,d;Q	a3;a2:J	K,d,g;D	g,g;AA(E)(g),g;J	P,d,n;D	n,n;AA(E)(n),n;T	n,g,g;J	H,d,n;D	n,n;AF	g,(E)(n);J$2,d,d;T$1,I,I;a3:N	I,a2;Q	a0;a4:
Z(c)

TEXT ·Fn27617(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),E;J$4076,G,K;D	K,K;C(E)(K),K;Ar	I,K,I;J$4072,G,G;D	G,G;C(E)(G),M;J	M,I,M;J	M,H,M;D	M,M;q	f,(E)(M);C	F,M;r$31,M,M;A$1,P;AS	M,P,M;A$399376,P;AG	P,M;s	a0;u	·_consts+1240(SB),(M,P);J	F<<2,M,M;D	M,M;J	F<<2,P,F;D	F,F;C(E)(M),M;C(E)(F),F;J	H,I,I;A	f,H;Q	a2;a0:
Z(c)
a1:J	K<<2,I,I;J$4,H,H;a2:R	M,H;AP	a0;A	f,P;Q	a4;a3:C(E)(G),S;J	I,S,S;J	S,P,S;D	S,S;q	f,(E)(S);J$4,P,P;a4:R	F,P;Aa	a3;Q	a1

TEXT ·Fn28520(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),M;C	96(E),P;T	P,M,P;R$65536,P;Aa	a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
T$32,M,M;A	32(E),P;C	M,80(E);A	f,M;A	f,S;Q	a3;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:A	32(E),P;C	72a,X;J$4,X,S;C	64a,X;J$1,X,M
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),F
C	l4+24(FP),K
a3:R	M,F;AQ	a4;u	56(E),(P,X);C	K,W;t	X,W;z	b1;J	W<<4,P,P;u(P),(P,y);A	Ty8(SB),X;t	X,P;k	b0;C	M,64a;C	S,72a;A(y),K;J	S,G,G;J	S,H,I;A	F,H;O(K)
A	m+0(FP),E
C	40(E),F;U	F,a2;Q	ac;a4:R$0,F;v	GT,F,f,M;A	H,G;A	I,S;A	f,X;Q	a6;a5:J	W<<2,d,I;J$4,g,H;J$1,X,X;A	W,F;a6:R	M,X;s	a9;A	F,W;A	I,d;A	H,g;Q	a8;a7:D	H,n;Ac(P)(n),F0;D	I,n;Ac	F0,(P)(n);J	W<<2,H,H;T$1,F,F;J$4,I,I;a8:N	F,a7;Q	a5;a9:C	M,76a;A	f,I;A	f,H;Q	ab;aa:A	32(E),P;C	68a,X;J$4,X,H;C	60a,X;J$1,X,I
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),K
C	76a,M
C	l1+12(FP),S
ab:R	I,F;AQ	ad;u	56(E),(P,X);C	K,W;t	X,W;z	az;J	W<<4,P,P;u(P),(P,y);A	Ty8(SB),X;t	X,P;k	ay;C	I,60a;C	H,68a;A(y),K;J	H,S,M;J	H,G,I;A	M,G;A	F,H;O(K)
A	m+0(FP),E
C	40(E),F;U	F,aa;ac:
Z(c)
ad:A	G,I;A	S,H;A	f,K;Q	af;ae:J	X<<2,W,S;J$4,d,G;J$1,K,K;A	X,F;af:R	M,K;s	ai;A	F,X;A	S,W;A	G,d;Q	ah;ag:D	G,g;Ac(P)(g),F0;D	S,g;Ac	F0,(P)(g);J	X<<2,G,G;T$1,F,F;J$4,S,S;ah:N	F,ag;Q	ae;ai:A	P,80a;A	F,E;A$2,G;U G,gcasmdivs600;AD$1,G;s gcasmdivs600;SDIVW G,E,E;B gcasmdivd600;gcasmdivs600:V(E,G),8a;O Hp273(SB);C 16a,E;gcasmdivd600:
C	l3+20(FP),I
AS$2,I,H;J$1,E,F;J$4,H,H;Ar	I,I,K;Ar	E,H,H;Ar	I,E,M
C	l2+16(FP),P
J	K<<3,P,K;R$0,F;v	GT,F,f,S;A	80a,X
C	l1+12(FP),W
A	f,G;Q	ak;aj:J	I<<2,g,W;J	I<<3,w,P;T	I<<3,n,K;J$1,G,G;A	AC,E;ak:R	S,G;s	ax;J	G,E,d;R$0,G;AB	NE,g;R	d,I;AB	GT,d;r	g,d,d;A	W,g;A	K,n;A	P,w;A	E,AC;A	f,AL;Q	am;al:J$4,W,W;J$1,AL,AL;J$8,K,K;J$8,P,P;J$1,E,E;am:R	F,AL;s	aj;D	W,AY;Ac(X)(AY),F0;R$0,AL;AB	NE,Au;R	E,I;AB	GT,Af;r	Au,Af,Au;AG	d,Au;s	an;J	H,W,Af;D	Af,Af;Ac(X)(Af),F1;Q	ao;an:Ac	f,F1;ao:D	P,Af;FSUBS	F1,F0,F0;Ac	F0,(X)(Af);U	d,ap;J	M<<2,W,Af;D	Af,Af;Ac(X)(Af),F0;Q	aq;ap:Ac	f,F0;aq:U	Au,ar;J	AC<<2,W,Af;D	Af,Af;Ac(X)(Af),F1;Q	as;ar:Ac	f,F1;as:J$4,P,Af;D	Af,Af;FADDS	F1,F0,F0;Ac	F0,(X)(Af);U	d,al;Ac(X)(AY),F0;s	at;J	H,W,AY;D	AY,AY;Ac(X)(AY),F1;Q	au;at:Ac	f,F1;au:D	K,AY;J	M<<2,W,Af;D	Af,Af;FADDS	F0,F1,F0;Ac	F0,(X)(AY);Ac(X)(Af),F0;U	Au,av;J	AC<<2,W,AY;D	AY,AY;Ac(X)(AY),F1;Q	aw;av:Ac	f,F1;aw:J$4,K,AY;D	AY,AY;FSUBS	F0,F1,F0;Ac	F0,(X)(AY);Q	al;ax:
A	m+0(FP),E
C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
ay:A	P,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);az:O	Tbnd(SB);b0:A	P,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);b1:O	Tbnd(SB);AN$0

TEXT ·Fn28560(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),H;C	H,64a;T$16,H,H;C	H,68a;C	H,80(E);A E,8a;V(G,I),16a;O ·gcasmFwdFn28549(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a2;A	32(H),F;U	E,a1
C	l0+8(FP),K
J$64,K,M;D	M,M;C	f,(F)(M);J$72,K,M;D	M,M;A$4607182418800017408,P;A	P,(F)(M);AD$16,K;k	a0;A	f,E;Q	a4;a0:J$16,K,G;J$24,K,M;D	M,M;A	f,(F)(M);D	G,M;A	f,(F)(M);J$48,K,M;D	M,M;A$20,I;C	I,(F)(M);J$56,K,M;D	M,M;A	f,(F)(M);J$32,K,M;D	M,M;A	f,(F)(M);J$52,K,M;D	M,M;C	f,(F)(M);J$40,K,K;D	K,K
C	l2+16(FP),M
r$31,M,M;A$-1,P;AS	M,P,M;C	M,M;MVN	M,M;D	M,M;Al	M,F0;l	F0,(F)(K);A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn28549(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a2;Q	a4;a1:C	68a,K;D	K,M
C	l1+12(FP),P
C	P,(F)(M);A	·_consts+1256(SB),M;C(F)(M),G;A	H,E;A$9771189,I;A	K,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	F,H;A	f,E;a4:C	64a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)

TEXT ·Fn28564(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),E;J$12,G,H;D	H,H;C(E)(H),H;R$0,H;v	GT,H,f,F;A	f,K;A	f,M;Q	a1;a0:J$4,G,X;D	X,X;C(E)(X),X;J	K<<3,X,X;J$4,I,W;D	W,W;C(E)(W),W;J	K<<3,W,W;D	W,W;l(E)(W),F0;D	X,X;l(E)(X),F1;AK	F1,F0,F0;l	F0,(E)(X);J	S<<3,P,M;J$1,K,K;A	S,H;a1:R	F,K;s	a4;A	M,P;A	H,S;Q	a3;a2:D	G,X;C(E)(X),X;J	X,M,X;D	I,W;C(E)(W),W;J	W,M,W;D	W,W;l(E)(W),F0;D	X,X;l(E)(X),F1;AK	F1,F0,F0;l	F0,(E)(X);J$8,M,M;T$1,H,H;a3:N	H,a2;Q	a0;a4:
Z(c)

TEXT ·Fn28589(SB),$16-40
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;J	H,H,H;J	G,G,G;R$0,M;v	GT,M,f,M;R$0,K;v	GT,K,f,K;A	f,E;A	f,S;Q	a1;a0:J	F<<1,H,H;J	I<<1,G,G;J$1,E,E;A	X,K;a1:R	M,E;s	a4;A	K,X;A	f,W;Q	a3;a2:J	W,G,d;D	d,d;AA(P)(d),d;J	H,W,g;D	g,g;AA(P)(g),g;T	g,d,d;Ar	d,d,d;D	d,d;J	d,S,S;T$1,K,K;J$2,W,W;a3:N	K,a2;Q	a0;a4:A	S,E
A E,r0+32(FP)
Z(c)

TEXT ·Fn29421(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
l l2+16(FP),F0
l l3+24(FP),F1
A	32(E),E;J$64,G,H;D	H,H;l(E)(H),F2;J$160,G,H;D	H,H;l(E)(H),F3;J$72,I,H;D	H,H;J$80,I,F;D	F,F;J$88,I,K;D	K,K;AO	F3,F2,F3;l	F3,M;r$9223372036854775807,M,M;l	M,F4;l	F3,(E)(H);l(E)(F),F5;AK	F3,F5,F3;l	F3,(E)(F);l(E)(K),F3;AK	F4,F3,F3;l	F3,(E)(K);l	·gcf64_3fa999999999999a(SB),F3;AR	F2,F3;BPL	a2;J$136,G,H;D	H,H;l(E)(H),F3;J$128,G,H;D	H,H;l(E)(H),F4;AO	F3,F0,F0;l	F3,H;r$9223372036854775807,H,H;l	H,F3;l	F4,H;r$9223372036854775807,H,H;l	H,F4;l	·gcf64_3eb0c6f7a0b5ed8d(SB),F5;AK	F4,F5,F4;Ad	F4,F3,F3;AR	F0,F3;BMI	a0;l	F0,F3;a0:J$120,G,H;D	H,H;l(E)(H),F0;J$112,G,G;D	G,G;l(E)(G),F4;AO	F0,F1,F1;l	F0,G;r$9223372036854775807,G,G;l	G,F0;l	F4,G;r$9223372036854775807,G,G;l	G,F4;AK	F5,F4,F4;Ad	F4,F0,F0;AR	F1,F0;BMI	a1;l	F1,F0;a1:J$32,I,G;D	G,G;l(E)(G),F1;AO	F2,F3,F3;AO	F2,F0,F0;AK	F1,F0,F0;AK	F0,F3,F0;l	F0,(E)(G);a2:
Z(c)

TEXT ·Fn29439(SB),$96-48
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
l l4+24(FP),F0
l l5+32(FP),F1
q(E),AV;U	I,a9;A	32(E),K;J$32,I,M;D	M,M;l(K)(M),F2;J$8,I,M;D	M,M;l(K)(M),F3;J$184,I,I;D	I,I;l(K)(I),F4;J$88,H,I;D	I,I;l(K)(I),F5;J$96,H,I;D	I,I;l(K)(I),F6;J$16,G,G;D	G,G;C(K)(G),G;Ad	F4,F3,F3;AO	F2,F3,F2;l$(0.5),F3;AO	F3,F5,F5;AK	F6,F6,F6;Aj	G,F7;Ad	F7,F6,F6;AK	F5,F6,F5;l$(1.0),F6;Ay	F5,F6,F5;Ad	F4,F2,F2;AR	F5,F6;BPL	a0;l$(1.0),F4;Q	a1;a0:l	F5,F4;a1:AR	F3,F5;BPL	a2;l$(0.5),F4;a2:l	·gcf64_fff0000000000000(SB),F3;AR	F3,F4;k	a3;l	·gcf64_7ff0000000000000(SB),F3;Q	a4;a3:FSQRTD	F4,F3;l	F3,G;r$9223372036854775807,G,G;l	G,F3;a4:
l	F0,l4+24(FP)
l	F1,l5+32(FP)
l	F3,72a;J$32,H,G;D	G,G;J$8,H,I;D	I,I;l(K)(G),F4;l(K)(I),F5;AR$(0.0),F2;BPL	a5;l	·gcf64_beb0c6f7a0b5ed8d(SB),F6;Q	a6;a5:l	·gcf64_3eb0c6f7a0b5ed8d(SB),F6;a6:l	F2,80a;AO	F4,F5,F3;AK	F2,F6,F2;Ad	F2,F3,F0;Aj	F,F2;l	·gcf64_4059000000000000(SB),F3;Ad	F3,F2,F1;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);l 32a,F0;l	80a,F2;AO	F2,F0,F2;l	72a,F3;AO	F2,F3,F2
l	l5+32(FP),F3
AR	F2,F3;BMI	a7;l	F2,F3;a7:
l	l4+24(FP),F1
AR	F1,F2;BMI	a8;l	F3,F1;a8:l	F1,F0
l F0,r0+40(FP)
Z(c)
a9:l	f,F0
l F0,r0+40(FP)
Z(c)

TEXT ·Fn29496(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;J$192,H,S;D	S,S;J$196,H,H;D	H,H;C(P)(H),H;r$-2,H,X;C(P)(S),S;R$2,X;s	a0;A	S,G;Q	aa;a0:T$3,K,K;R$1,K;AI	a3;R$8,M;s	a3;U	F,a1;J$44,G,G;D	G,G;C(P)(G),G;R$2,G;A$-2,G;v	GE,G,f,G;Q	a2;a1:A	f,G;a2:T$8,M,F;At	G,S,F,G;R$0,G;v	GT,G,f,S;a3:R$2,H;s	a4;A	S,G;Q	aa;a4:A	·_consts+1264(SB),G;J	I,G,G;D	G,G;A(P)(G),G;t$0,G;AU	a5;A	S,G;Q	aa;a5:A	·_consts+1272(SB),H;J	I,H,I;D	I,I;A(P)(I),I;Al	I,F0;UCVTFD	G,F1;Ad	F1,F0,F0;l	·gcf64_3fb999999999999a(SB),F1;AR	F1,F0;BPL	a9;Aj	S,F2;AO	F2,F0,F0;Ad	F1,F0,F0;AR	F0,F0;s	a6;A	f,G;Q	aa;a6:l	·gcf64_c1e0000000000000(SB),F1;AR	F1,F0;AI	a7;A$-2147483648,G;Q	aa;a7:l	·gcf64_41e0000000000000(SB),F1;AR	F0,F1;AI	a8;A$2147483647,G;Q	aa;a8:BA	F0,G;Q	aa;a9:A	S,G;aa:A	G,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn29502(SB),$48-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
q(E),AV;R$8,H;k	a0;R$1,F;AB	HI,H;Am$10,H,$8,H;AT	K<<11,H,H;A$28170640,F;J	H,F,F;A$28174736,M;J	H,M,H;Q	a3;a0:R$10,H;k	a1;R$1,F;AB	HI,M;Am$10,M,$8,M;AT	K<<11,M,M;A$28192144,P;J	M,P,F;A$28196240,P;J	M,P,H;Q	a3;a1:R$12,H;k	a2;R$1,F;AB	HI,M;Am$10,M,$8,M;AT	K<<11,M,M;A$28213648,P;J	M,P,F;A$28217744,P;J	M,P,H;Q	a3;a2:A	f,H;A	f,F;a3:A	32(E),M;J$8,G,P;D	P,P;C(M)(P),P;R$0,K;A$5000,K;A$8000,S;v	NE,K,S,K;A$400,S;A$553,X;v	NE,S,X,S;R	P,K;AP	a4;J	I<<2,F,G;D	G,G;C(M)(G),G;Q	a6;a4:R	P,S;AQ	a5;J	I<<2,H,G;D	G,G;C(M)(G),G;Q	a6;a5:J	I<<2,H,H;D	H,H;C(M)(H),H;J	I<<2,F,I;D	I,I;C(M)(I),I;C	I,36a;T	S,K,G;T	I,H,I;T	P,K,H;AE$1,G,$31,F;At	I,F,H,E;U G,gcasmdivs332;AD$1,G;s gcasmdivs332;SDIVW G,E,E;B gcasmdivd332;gcasmdivs332:V(E,G),8a;O Hp273(SB);C 16a,E;gcasmdivd332:C	36a,I;J	I,E,G;a6:A	G,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn29592(SB),$16-44
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
A l3+24(FP),F
C l4+32(FP),K
A	32(E),M;R$2,K;AU	a0;A	·_consts+1280(SB),P;J	P,G,P;D	P,P;C(M)(P),P;A$638,S;T	P<<1,S,P;Av$8,P,$24,P;R$1,P;A$1,S;v	LE,S,P,P;AS$2,P,P;Q	a1;a0:A$4,P;a1:u	·_consts+1288(SB),(S,X);J	G,S,S;D	S,S;C(M)(S),S;J	I,X,I;D	I,I;Y(M)(I),I;J$7,I,I;C	I,I;r$31,I,I;AS	I,S,I;D	I,I;t	I,H;AQ	a2;A	·_consts+1280(SB),I;J	I,G,G;D	G,G;C(M)(G),G;A	·_consts+1304(SB),I;J	K<<2,I,I;D	I,I;C(M)(I),I;R	G,I;AQ	a3;a2:R$1,K;AU	a4;AE$2,P,$30,G;J	G,G,G;J	G<<1,G,P;Q	a4;a3:A	·_consts+1312(SB),G;J	K<<2,G,G;D	G,G;C(M)(G),G;Ar	G,P,P;a4:C	P,G;Aq	G,H,G;A$9223372036854775807,I;t	I,H;AB	EQ,I;t	G->2,F;AB	LE,G;AT	G,I,E
C E,r0+40(FP)
Z(c)

TEXT ·Fn29593(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
A l3+24(FP),F
C l4+32(FP),K
q(E),AV;t	H,F;s	a2;U	K,a2;C	I,M;r$31,M,M;A$1,P;AS	M,P,M;A$196615,P;AG	P,M;s	a0;R$17,I;AB	LS,M;Q	a1;a0:A	f,M;a1:N	M,a2;A	32(E),E;AS$7,I,M;T	I<<4,M,I;J	G,I,G;A	·_consts+1320(SB),I;J	G,I,I;D	I,I;C(E)(I),M;A$6399,P;R	P,M;AU	a2;J$1,M,M;C	M,(E)(I);A	·_consts+1328(SB),I;J	G,I,I;D	I,I;l(E)(I),F0;T	F,H,M;Al	F,F1;AK	F0,F1,F0;Al	H,F1;AO	F1,F1,F2;Al	M,F3;Aj	K,F4;Ad	F4,F3,F3;AO	F1,F3,F4;l	F0,(E)(I);A	·_consts+1336(SB),I;J	G,I,I;D	I,I;l(E)(I),F0;AK	F0,F1,F0;l	F0,(E)(I);A	·_consts+1344(SB),I;J	G,I,I;D	I,I;l(E)(I),F0;AK	F0,F2,F0;l	F0,(E)(I);A	·_consts+1352(SB),I;J	G,I,I;D	I,I;l(E)(I),F0;AK	F3,F0,F0;l	F0,(E)(I);A	·_consts+1360(SB),I;J	G,I,G;D	G,G;l(E)(G),F0;AK	F0,F4,F0;l	F0,(E)(G);a2:
Z(c)

TEXT ·Fn29643(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
q(E),AV;R$9,H;A$9,P;v	HS,P,H,P;R$3,H;AI	a0;A$3,H;a0:A	32(E),E;R$13,M;AW	a1;T$13,M,M;Q	a3;a1:R$9,M;AI	a2;A	·_consts+1368(SB),S;J	M<<2,S,M;D	M,M;C(E)(M),M;Q	a3;a2:A$-1,M;a3:J	F<<2,M,F;A	·_consts+1376(SB),M;J	F,M,F;D	F,F;Y(E)(F),F;J$253,H,H;Q	a5;a4:C	X,(E)(M);J$3,H,H;a5:r$255,H,H;J$6,P,M;R	M,H;AI	a7;J	F<<2,I,M;A$676,S;At	H,M,S,M;A$97212,X;J	X,M,M;D	M,M;C(E)(M),X;R	F,K;s	a6;J$1,X,W;A	·_consts+1384(SB),d;J	G,d,d;D	d,d;C(E)(d),d;AS$6,d,d;R	W,d;BB	LE,d,X,X;Q	a4;a6:A	X,W;T	W->4,X,X;Q	a4;a7:
Z(c)

TEXT ·Fn29722(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;U	F,a3;A	32(E),K;u	·_consts+1392(SB),(M,P);J	F<<2,M,M;D	M,M;D	I,I;J	F<<2,P,P;D	P,P;D	G,G;u	·_consts+1408(SB),(S,X);J	H,S,S;D	S,S;Y(K)(S),S;J	H,X,H;D	H,H;Y(K)(H),H;Y(K)(M),M;Y(K)(I),I;Y(K)(P),P;Y(K)(G),G;R	S,H;v	LO,S,H,H;D	H,S;l	S,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;l	F0,S;R$1,S;s	a0;A$63,H;Q	a2;a0:RBITW	H,H;CLZW	H,H;T$3,H,S;R$4,S;AZ	a1;A$63,H;Q	a2;a1:A	·_consts+1424(SB),X;J	F,X,F;D	F,F;Y(K)(F),F;Am$3,S,$29,K;A$17247175169,S;Ak	K,S,K;r$7,K,S;R$3,H;AB	NE,H;R	S,F;AB	NE,F;r	F,H,H;T	K<<1,H,H;J	H<<1,H,H;J$24,H,H;r$255,H,H;a2:R	P,G;AB	LO,G;R	M,I;AB	LO,I;J	I,G,G;J	G,H,E
C E,r0+24(FP)
Z(c)
a3:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn29728(SB),$16-48
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
A	32(E),S;R$0,H;v	GT,H,f,H;A	f,E;A	f,X;Q	a1;a0:D	K,W;AF(S)(W),W;J	F,W,W;D	W,W;Y(S)(W),W;D	G,d;C(S)(d),d;D	I,g;C(S)(g),g;T	g,d,g;C	g,g;Aq	W,g,g;Aq	g,g,g;J$512,g,g;Aq	W,d,W;Aq	W,W,W;J$512,W,W;J	W>>10,X,X;J	g>>10,E,E;J$4,G,G;J$4,I,I;T$1,H,H;J$2,K,K;a1:N	H,a0;J	P,P,G;T$16,G,G;C	G,I;r$31,I,I;A$1,H;AS	I,H,I;D	M,H;AE$1,I,$31,I;J	I,X,F;J	I,E,I;D	G,G;Ak	G,F,F;Ak	G,I,E;A	F,(S)(H)
A E,r0+40(FP)
Z(c)

TEXT ·Fn29737(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;u	·_consts+1432(SB),(P,S);J	K,P,P;D	P,P;J	K,S,S;D	S,S;C(M)(S),X;C(M)(P),W;R$7,X;AU	a0;J$1,X,P;C	P,(M)(S);J	X,W,P;Av$31,P,$1,S;D	S,S;J	S>>29,P,S;r$-8,S,S;T	S,P,W;Q	a1;a0:J$1,W,S;Av$31,S,$1,S;D	S,S;J	S>>29,W,S;J$1,S,S;r$-8,S,S;T	S,W,S;J$1,S,S;C	S,(M)(P);a1:A$2120,P;At	P,K,W,K;J$2112,K,P;D	P,P;C	I,(M)(P);A	·_consts+1448(SB),P;J	H,P,P;D	P,P;C(M)(P),P;D	P,P;C(M)(P),P;J$133,P,S;D	S,S;Y(M)(S),S;D	K,X;q	S,(M)(X);J$142,P,S;D	S,S;A(M)(S),S;J$9,K,X;D	X,X;A	S,(M)(X);J$134,P,P;D	P,P;A(M)(P),P;J$1,K,S;D	S,S;A	P,(M)(S);U	G,a2
A	E,m+0(FP)
C	F,l3+20(FP)
C	K,68a;A	·_consts+1456(SB),F;J	H,F,F;D	F,F;C(M)(F),I;J$1041,K,F;A	G,H;A	F,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
A	m+0(FP),E
C	l3+20(FP),F
C	68a,K;a2:J$2072,K,G;A	F,I;A$40,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
Z(c)

TEXT ·Fn29744(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$4048,I,F;D	F,F;C(H)(F),F;D	F,F;C(H)(F),F;J$155,F,K;D	K,K;AA(H)(K),K;r$7,K,K;J	K<<2,I,K;A	·_consts+1464(SB),M;J	K,M,K;D	K,K;C(H)(K),K;U	K,a0;A	f,G;Q	a6;a0:N	G,a1;J$133,F,G;D	G,G;Y(H)(G),G;Q	a6;a1:D	F,F;Y(H)(F),F;A$1336,K;At	G,I,K,G;J$20,G,I;D	I,I;C(H)(I),I;J$24,G,G;D	G,G;C(H)(G),G;Am$2,F,$8,F;J	I<<1,F,I;J	G,I,G;A$24791040,I;J	G,I,G;D	G,G;Y(H)(G),G;A	·_consts+1472(SB),I;J	G,I,G;D	G,G;Y(H)(G),G;T$11,G,I;R$5,I;AU	a3;R$1,I;AI	a2;A$3,G;Q	a6;a2:R$2,I;AP	a6;Q	a5;a3:R$17,G;k	a4;A$9,G;Q	a6;a4:R$18,G;k	a5;A$10,G;Q	a6;a5:R$4,G;k	a6;A$3,G;a6:r$255,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn29751(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),E;J$4076,G,M;D	M,M;C(E)(M),M;Ar	I,M,I;J$4072,G,G;D	G,G;C(E)(G),P;J	P,I,P;J	P,H,P;D	P,P;q	K,(E)(P);C	F,P;r$31,P,P;A$1,S;AS	P,S,P;A$399376,S;AG	S,P;s	a0;u	·_consts+1480(SB),(P,S);J	F<<2,P,P;D	P,P;J	F<<2,S,F;D	F,F;C(E)(P),P;C(E)(F),F;J	H,I,I;A	f,H;Q	a2;a0:
Z(c)
a1:J	M<<2,I,I;J$4,H,H;a2:R	P,H;AP	a0;A	f,S;Q	a4;a3:C(E)(G),X;J	I,X,X;J	X,S,X;D	X,X;q	K,(E)(X);J$4,S,S;a4:R	F,S;Aa	a3;Q	a1

TEXT ·Fn29773(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),F;A	F,80a;C	80(E),F;C	F,76a;T$256,F,G;C	G,80(E);A	f,I;A$256,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
C	l3+20(FP),F
D	F,F;A	80a,K;C	f,(K)(F);C	76a,M
C	l2+16(FP),P
C	l0+8(FP),S
A	f,E;A	f,G;Q	a1;a0:
C	l1+12(FP),H
J	I,H,S;J$1,E,E;a1:R$16,E;s	a4;A	S,I;A$16,H;Q	a3;a2:T$1,H,H;J$1,S,S;a3:U	H,a0;D	S,X;Y(K)(X),X;J	X,M,X;T$256,X,X;D	X,X;Y(K)(X),W;N	W,a2;A$1,W;q	W,(K)(X);J$1,G,X;C	X,(K)(F);R	G,P;AQ	a5;A	X,G;Q	a2;a4:
A	m+0(FP),G
C	M,80(G);AB	GE,E
C E,r0+24(FP)
Z(c)
a5:R$16,E;Q	a4

TEXT ·Fn29814(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),E;J$48,G,H;D	H,H;A$-3,F;C	F,(E)(H);J$16,G,H;D	H,H;A$3,K;C	K,(E)(H);J$52,G,H;D	H,H;T$3,I,M;C	M,(E)(H);J$44,G,H;D	H,H;T	I,F,F;C	F,(E)(H);T	I<<2,I,H;J$32,G,F;D	F,F;C	H,(E)(F);J$20,G,F;D	F,F;T	I,K,K;C	K,(E)(F);J$12,G,F;D	F,F;J$3,I,K;C	K,(E)(F);J	I<<1,I,F;D	G,K;C	F,(E)(K);J$60,G,K;D	K,K;T$1,F,M;C	M,(E)(K);J	I,I,K;J$56,G,M;D	M,M;T$2,K,P;C	P,(E)(M);J$40,G,M;D	M,M;AM$-2,K,P;C	P,(E)(M);J$36,G,M;D	M,M;T$1,H,P;C	P,(E)(M);J$28,G,M;D	M,M;J$1,H,H;C	H,(E)(M);J$24,G,H;D	H,H;A$2,M;T	I<<1,M,I;C	I,(E)(H);J$8,G,I;D	I,I;J$2,K,H;C	H,(E)(I);J$4,G,G;D	G,G;J$1,F,I;C	I,(E)(G)
Z(c)

TEXT ·Fn29978(SB),$16-8
L
A m+0(FP),E
A	32(E),E;u	·_consts+1496(SB),(G,I);C(E)(G),G;C(E)(I),I;R	G,I;s	a0;A	·_consts+1512(SB),I;A$18931,H;C	H,(E)(I);A	·_consts+1520(SB),I;A$18932,F;C	F,(E)(I);A	·_consts+1528(SB),I;C	H,(E)(I);A	·_consts+1536(SB),I;C	F,(E)(I);A	·_consts+1544(SB),I;A$18933,H;C	H,(E)(I);A	·_consts+1552(SB),I;A$18934,F;C	F,(E)(I);A	·_consts+1560(SB),I;A$18935,K;C	K,(E)(I);A	·_consts+1568(SB),I;C	H,(E)(I);A	·_consts+1576(SB),I;C	F,(E)(I);A	·_consts+1584(SB),I;A$18936,H;C	H,(E)(I);A	·_consts+1592(SB),I;A$18937,H;C	H,(E)(I);A	·_consts+1504(SB),I;C	G,(E)(I);a0:
Z(c)

TEXT ·Fn3011(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a6;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,68a;A	32(E),K;T$32,F,H;C	H,80(E);J$28,G,M;D	M,M;C(K)(M),G;A	·_consts+272(SB),M;C(K)(M),M;T$28,F,P;D	P,P;C	M,(K)(P);D	H,M;T$4,F,P;C	P,(K)(M);T$24,F,M;D	M,M;T$8,F,F;C	F,(K)(M);A$9211129,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AD$1,E;s	a3;A	32(F),K;C	68a,M;T$4,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;T$20,P,S;D	S,S;C(K)(S),G;U	G,a1;T$8,M,S;D	S,S;C(K)(S),S;J$16,S,X;D	X,X;T$24,P,P;D	P,P;C(K)(P),P;J$8,P,P;D	P,P;C(K)(P),P;u	56(F),(W,d);C(K)(X),H;t	d,P;z	a5;J	P<<4,W,K;u(K),(E,y);A	Ty8(SB),K;t	K,E;k	a4;A(y),K;J$20,S,I;A	F,E;O(K)
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$3,I;C	I,(E)(G);Q	a3;a1:A	F,E;A$1,G;A$8450104,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:
Z(c)
a3:C	68a,E;C	E,80(F)
Z(c)
a4:A	K,G;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);a6:Q	a6

TEXT ·Fn3015(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a8;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,68a;A	32(E),K;T$16,F,H;C	H,80(E);J$28,G,M;D	M,M;C(K)(M),G;A	·_consts+272(SB),M;C(K)(M),M;T$12,F,P;D	P,P;C	M,(K)(P);D	H,M;T$4,F,F;C	F,(K)(M);A$9242667,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AD$1,E;k	a1;A	F,I;Q	a5;a1:A	32(F),K;C	68a,M;T$4,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),G;T$20,G,P;D	P,P;C(K)(P),P;U	P,a2;J$20,G,H;D	H,H;C(K)(H),H;J$12,H,H;D	H,H;C(K)(H),H;u	56(F),(K,P);t	P,H;z	a7;J	H<<4,K,H;u(H),(E,y);A	Ty6(SB),H;t	H,E;k	a6;A(y),I;A	F,E;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),F
C	l1+12(FP),K
J$8,K,M;D	M,M;A$776,P;C	P,(F)(M);D	K,K;C	E,(F)(K);T$20,E,K;D	K,K;C(F)(K),F;N	F,a5;A	I,E;A	f,G;A$8829905,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;A	F,I;Q	a5;a2:A	F,E;A$1,G;A$8450104,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:
Z(c)
a4:A	F,I;a5:C	68a,E;C	E,80(I)
Z(c)
a6:A	H,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn30604(SB),$128-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;J$312,G,M;D	M,M;C(K)(M),P;R$0,P;AQ	a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
A	K,112a;A	M,104a;D	F,F;C(K)(F),F;C	F,96a;A	f,I;A	f,P;Q	a2;a0:
Z(c)
a1:J$1,P,P;A	S,I;a2:J$112,G,S;D	S,S;C(K)(S),S;U	S,a3;J	I<<2,F,X;D	X,X;J	P<<2,H,W;D	W,W;C(K)(X),X;C(K)(W),W;A	X,d;Q	a8;a3:C	P,92a;C	I,100a;AT$1,I,X;J	S,S,S;C	S,80a;J	X<<2,F,X;J	I<<2,F,W;A$1,d;Q	a5;a4:T$1,d,d;J$4,X,X;J$4,W,W;a5:U	S,a6;C	W,84a;C	X,88a;C	d,76a;D	X,F;C(K)(F),G;D	W,F;C(K)(F),I;A	S,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
A	m+0(FP),E
C	l0+8(FP),G
C	100a,I
C	l2+16(FP),H
C	96a,F;A	112a,K;A	104a,M;C	92a,P;C	80a,S;C	88a,X;C	84a,W;C	76a,d;a6:R$1,d;k	a4;J$2,I,S;C(K)(M),X;R	S,X;AU	a1;Q	a0;a7:J$2,W,W;a8:D	W,g;AA(K)(g),g;J$2,X,n;D	n,n;AF	g,(K)(n);D	X,n;AF	g,(K)(n);J$4,X,X;J	S<<1,d,g;R	X,g;AI	a7;Q	a3

TEXT ·Fn30662(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	96(E),S;T	S,P,S;R$65536,S;AP	a0;O Hp5(SB);Q	a7;a0:
A	E,m+0(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
C	M,l5+28(FP)
A	32(E),S;T$32,P,P;C	P,80(E);J$4,G,P;D	P,P;C(S)(P),P;C	P,68a;R$1,I;s	a1;D	G,X;C(S)(X),W;J$24,W,d;D	d,d;C	I,(S)(d);J$20,W,W;D	W,W;A$14,d;C	d,(S)(W);C(S)(X),X;D	X,X;C(S)(X),S;u	56(E),(X,W);t	W,S;z	a6;J	S<<4,X,S;u(S),(S,y);A	Ty4(SB),X;t	X,S;k	a5
C	G,l0+8(FP)
C	I,l1+12(FP)
A(y),I;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a3
C	l0+8(FP),G
C	l1+12(FP),I
Q	a2;a1:A$1,I;a2:A$128,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn30667(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	32(F),G;J$40,E,I;D	I,I;C	f,(G)(I);J$32,E,I;D	I,I
C	l2+16(FP),H
C	H,(G)(I);J$12,E,I;D	I,I
C	l5+28(FP),H
C	H,(G)(I);J$8,E,I;D	I,I
C	l3+20(FP),H
C	H,(G)(I);J$4,E,I;D	I,I
C	l4+24(FP),H
C	H,(G)(I);D	E,I;C	f,(G)(I);C	68a,I;J$72,I,I;D	I,I;C(G)(I),H;C	E,(G)(I);J$44,E,I;D	I,I;C	H,(G)(I);C	80(F),G;J$32,G,G;C	G,80(F)
C E,r0+32(FP)
Z(c)
a5:A	S,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn30663(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	96(E),S;T	S,P,S;R$65536,S;AP	a0;O Hp5(SB);Q	a7;a0:
A	E,m+0(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
C	M,l5+28(FP)
A	32(E),S;T$32,P,P;C	P,80(E);J$4,G,P;D	P,P;C(S)(P),P;C	P,68a;R$1,I;s	a1;D	G,X;C(S)(X),W;J$24,W,d;D	d,d;C	I,(S)(d);J$20,W,W;D	W,W;A$14,d;C	d,(S)(W);C(S)(X),X;D	X,X;C(S)(X),S;u	56(E),(X,W);t	W,S;z	a6;J	S<<4,X,S;u(S),(S,y);A	Ty4(SB),X;t	X,S;k	a5
C	G,l0+8(FP)
C	I,l1+12(FP)
A(y),I;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a3
C	l0+8(FP),G
C	l1+12(FP),I
Q	a2;a1:A$1,I;a2:A$128,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn30667(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	f,E
C E,r0+32(FP)
Z(c)
a4:A	32(F),G;J$40,E,I;D	I,I;C	f,(G)(I);J$32,E,I;D	I,I
C	l2+16(FP),H
C	H,(G)(I);J$12,E,I;D	I,I
C	l5+28(FP),H
C	H,(G)(I);J$8,E,I;D	I,I
C	l3+20(FP),H
C	H,(G)(I);J$4,E,I;D	I,I
C	l4+24(FP),H
C	H,(G)(I);D	E,I;C	f,(G)(I);C	68a,I;J$68,I,I;D	I,I;C(G)(I),H;C	E,(G)(I);J$44,E,I;D	I,I;C	H,(G)(I);C	80(F),G;J$32,G,G;C	G,80(F)
C E,r0+32(FP)
Z(c)
a5:A	S,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn30691(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;R$0,F;AQ	a0;A	32(E),E;J$112,G,H;D	H,H;C(E)(H),H;U	H,a0;J$460,G,G;D	G,G;C(E)(G),G;J$28,G,G;D	G,G;C(E)(G),G;A	f,K;Q	a2;a0:
Z(c)
a1:A	H,K;A	P,H;a2:J	K<<2,I,M;D	M,M;C(E)(M),M;A	H,P;Q	a4;a3:T$1,H,H;J$3,M,M;a4:D	M,S;Y(E)(S),S;AE$1,S,$7,S;r$124,S,S;J	G,S,S;D	S,S;C(E)(S),S;J$1,M,X;D	X,X;Y(E)(X),X;J$2,M,W;D	W,W;Y(E)(W),W;Am$4,X,$8,X;r$4032,X,X;J	S,X,S;AE$2,W,$6,X;r$62,X,X;J	S,X,S;D	S,S;AA(E)(S),X;J$1,X,W;r$65535,W,d;R	W,d;BB	NE,X,X,X;AF	X,(E)(S);R$1,H;k	a3;J$1,K,H;R	H,F;k	a1;Q	a0

TEXT ·Fn30698(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;R$0,F;AQ	a0;A	32(E),E;J$112,G,H;D	H,H;C(E)(H),H;U	H,a0;J$460,G,G;D	G,G;C(E)(G),G;J$28,G,G;D	G,G;C(E)(G),G;A	f,K;Q	a2;a0:
Z(c)
a1:A	H,K;A	P,H;a2:J	K<<2,I,M;D	M,M;C(E)(M),M;A	H,P;Q	a4;a3:T$1,H,H;J$6,M,M;a4:D	M,S;AF(E)(S),S;Av$7,S,$25,S;J	S<<2,G,S;D	S,S;C(E)(S),S;J$2,M,X;D	X,X;AF(E)(X),X;J$4,M,W;D	W,W;AF(E)(W),W;r$-64,X,X;J	S,X,S;Av$7,W,$25,X;J	X<<1,S,S;D	S,S;AA(E)(S),X;J$1,X,W;r$65535,W,d;R	W,d;BB	NE,X,X,X;AF	X,(E)(S);R$1,H;k	a3;J$1,K,H;R	H,F;k	a1;Q	a0

TEXT ·Fn30800(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;A	I,G;A$8552139,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a0
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),I
J$36,I,H;D	H,H;C(G)(H),H
C	l2+16(FP),F
D	F,K;C	H,(G)(K);J$40,I,H;D	H,H;C(G)(H),H;J$4,F,K;D	K,K;C	H,(G)(K);J$44,I,H;D	H,H;C(G)(H),H;J$8,F,K;D	K,K;C	H,(G)(K);J$48,I,H;D	H,H;C(G)(H),H;J$12,F,K;D	K,K;C	H,(G)(K);J$52,I,H;D	H,H;C(G)(H),H;J$16,F,K;D	K,K;C	H,(G)(K);J$56,I,H;D	H,H;C(G)(H),H;J$20,F,K;D	K,K;C	H,(G)(K);J$60,I,H;D	H,H;C(G)(H),H;J$24,F,K;D	K,K;C	H,(G)(K);J$64,I,I;D	I,I;C(G)(I),I;J$28,F,H;D	H,H;C	I,(G)(H);Q	a3;a0:
A	m+0(FP),E
C	l1+12(FP),G
A$8928551,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a1
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),I
J$28,I,I;D	I,I;C(G)(I),I
C	l2+16(FP),H
D	H,H;C	I,(G)(H);Q	a3;a1:
A	m+0(FP),E
C	l1+12(FP),G
A$8853346,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a2;A$12,E;Q	a4;a2:
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),I
J$32,I,I;D	I,I;Y(G)(I),I
C	l2+16(FP),H
D	H,H;q	I,(G)(H);a3:A	f,E;a4:
C E,r0+24(FP)
Z(c)

TEXT ·Fn30811(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),I;C	96(E),M;T	M,I,M;R$65536,M;AP	a0;O Hp5(SB);Q	ab;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
T$32,I,I;C	I,80(E);A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a
A	m+0(FP),I
A	32(I),H;AD$5,E;Aa	a3
C	l0+8(FP),F
D	F,F;C(H)(F),G;J$4,G,F;D	F,F;C(H)(F),H;u	56(I),(F,K);t	K,H;z	aa;J	H<<4,F,H;u(H),(H,y);A	Ty5(SB),F;t	F,H;k	a9;J$6,E,H;A(y),F;A	I,E;A	H,I;O(F)
A	m+0(FP),H
C	40(H),F;N	F,a2;U	E,a1;A	32(H),F;A	H,I;A	F,H;A	E,G;C	76a,E;Q	a5;a1:A$64,E;Q	a8;a2:A	f,E
C E,r0+32(FP)
Z(c)
a3:AD$6,E;s	a4;A$6,E;Q	a7;a4:A	f,G;a5:U	E,a6;A	H,80a;C	G,72a;A	E,H;A	I,E
C	l2+16(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,E;C	72a,G
A	m+0(FP),I
A	80a,H;a6:J	E,G,F;A	·_consts+1600(SB),K;AA(H)(K),K;J$4,F,M;D	M,M;AF	K,(H)(M);A	·_consts+1608(SB),K;C(H)(K),K;D	F,F;C	K,(H)(F)
C	l3+20(FP),F
D	F,F;C	G,(H)(F)
C	l4+24(FP),G
D	G,G;C	f,(H)(G);A	f,E;a7:A	I,H;a8:C	80(H),G;J$32,G,G;C	G,80(H)
C E,r0+32(FP)
Z(c)
a9:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn30830(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),K;C	96(E),M;T	M,K,M;R$65536,M;AP	a0;O Hp5(SB);Q	ab;a0:A	32(E),M;T$16,K,P;C	P,80(E);J$4,G,P;D	P,P;C(M)(P),P;J$8,G,S;D	S,S;C(M)(S),X;J$3,X,W;R	W,P;AI	a1;A$85,H;A	f,G;Q	a8;a1:J$20,G,P;D	P,P;C(M)(P),P;U	P,a4;u	56(E),(M,W);t	W,P;z	aa;J	P<<4,M,M;u(M),(M,y);A	Ty7(SB),P;t	P,M;k	a9
A	E,m+0(FP)
C	I,l1+12(FP)
C	K,40a;A	S,48a;A(y),M;T$4,K,H;C	H,44a;A	X,I;A$4,F;O(M)
A	m+0(FP),K
C	40(K),M;N	M,a3;A	32(K),G;R$4,E;s	a2;A	K,E
C	l1+12(FP),I
C	40a,K;A$85,H;A	G,M;A	f,G;Q	a8;a2:A	48a,I;C(G)(I),X;A	K,E;C	40a,K;A	I,S;A	G,M;C	44a,H
C	l1+12(FP),I
Q	a6;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:D	G,G;C(M)(G),G;N	G,a5;A	f,G;Q	a7;a5:J	X,G,H;a6:D	H,G;C(M)(G),G;a7:J$4,X,H;C	H,(M)(S);A	f,H;a8:D	I,I;C	H,(M)(I);C	K,80(E);A	G,E
C E,r0+16(FP)
Z(c)
a9:A	M,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:AN$0;Q	ab

TEXT ·Fn3092(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),S;C	80(E),X;T$16,X,W;C	W,80(E);T$8,X,W;D	W,W;C	f,(S)(W);AH$31,H,a0;A	E,S;A	X,W;Q	a4;a0:R	I,H;AQ	a1;A	E,S;A	X,W;Q	a4;a1:A	W,112a;N	H,a2;A	f,H;Q	a3;a2:AP	a3;J	H<<1,G,d;T$2,d,g;D	g,g;AA(S)(g),g;r$64512,g,g;A$55296,n;R	n,g;k	a3;D	d,d;AA(S)(d),S;r$64512,S,S;A$56320,d;R	d,S;AB	EQ,S;T	S,H,H;a3:
A	E,m+0(FP)
C	X,104a;C	H,108a;T$4,X,S;T$8,X,P;A	f,I;A	G,F;A	H,K;A$-1,M;A	f,G;A	S,H;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;C P,40a;O ·gcasmFwdFn35786(SB)
A	m+0(FP),S
A	32(S),X;C	104a,W;T$4,W,d;D	d,d;C(X)(d),d;A	112a,g;C(X)(g),X;R$0,X;C	108a,g;v	GT,g,d,g;R$15,X;v	NE,g,d,H;a4:C	W,80(S);A	H,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn30949(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$340,G,F;D	F,F;C(H)(F),F;J	I<<2,F,I;D	I,I;J$220,G,F;D	F,F;C(H)(I),I;C(H)(F),K;N	K,a3;J$250,G,K;D	K,K;AF(H)(K),K;Ah	K,a0;J$212,G,G;D	G,G;C(H)(G),G;Q	a2;a0:J$248,G,M;D	M,M;AF(H)(M),M;Ah	M,a1;J$216,G,G;D	G,G;C(H)(G),G;Q	a2;a1:
A	E,m+0(FP)
C	I,60a;A	F,64a;J$212,G,I;D	I,I;C(H)(I),I;Aq	M,I,I;J$216,G,F;D	F,F;C(H)(F),F;Aq	K,F,F;C	80(E),K;C	K,56a;T$16,K,M;C	M,80(E);T$4,K,M;D	M,M;J	F->63,F,F;J$8192,F,F;Ak$14,F,F;C	F,(H)(M);T$8,K,F;D	F,F;J	I->63,I,I;J$8192,I,I;Ak$14,I,I;C	I,(H)(F);T$8,K,G;A E,8a;C G,16a;O ·gcasmFwdFn30833(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	56a,F;C	F,80(I);C	60a,I;A	64a,F;A	E,G;a2:C	G,(H)(F);Q	a4;a3:A	K,G;a4:SMULL	I,G,G;J	G->63,G,G;J$32768,G,G;Ak$16,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn30969(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),H;C	H,64a;T$16,H,H;C	H,80(E);A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn30803(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;U	E,a0;C	64a,K;A	E,F;Q	a8;a0:C	64a,F;T$4,F,I;C	I,76a;A	H,E
C	l0+8(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn30802(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;A	32(H),F;C	64a,K;T$4,K,M;D	M,M;C(F)(M),F;N	F,a8;A$32767,F;J	F,E,F;r$65535,F,F;R$2,F;z	a2;C	E,68a;A	M,80a;A	H,E
C	l0+8(FP),G
C	76a,I;A E,8a;V(G,I),16a;O ·Fn30830(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a7;A	32(E),H;A	80a,F;C(H)(F),H;U	H,a1;C	64a,K;A	H,F;A	E,H;Q	a8;a1:C	68a,H;A$32769,F;R	F,H;s	a4;A	E,H;a2:A	H,E
C	l0+8(FP),G
A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn30803(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;U	E,a3;C	64a,K;A	E,F;Q	a8;a3:A	H,E;a4:
C	l0+8(FP),G
C	l2+16(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn30819(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a7;N	E,a6;A	32(H),I
C	l0+8(FP),G
J$32,G,F;D	F,F;C(I)(F),F
C	l2+16(FP),E
U	E,a5
C	l1+12(FP),K
Q	ab;a5:A	f,E;Q	a9;a6:C	64a,K;A	E,F;Q	a8;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:C	K,80(H);A	F,E
C E,r0+24(FP)
Z(c)
a9:C	E,72a;A	H,E;A E,8a;C G,16a;O ·gcasmFwdFn30821(SB)
A	m+0(FP),I
C	40(I),H;N	H,a7;C	72a,G;R$0,G;A$2,G;v	NE,G,f,F;A	I,H;C	64a,K;Q	a8;aa:T$1,E,E;J$1,F,F;J$1,K,K;ab:D	F,M;Y(I)(M),M;D	K,P;Y(I)(P),P;R	M,P;k	ac;R$1,E;k	aa;A	f,E;Q	a9;ac:T	P,M,E;Q	a9

TEXT ·Fn30980(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;D	F,M;A	f,(K)(M);J$496,G,P;D	P,P;C(K)(P),P;U	P,a1;J$40,P,S;D	S,S;C(K)(S),S;N	S,a0;A	f,G;Q	a7;a0:
C	F,l3+20(FP)
A	K,64a;A	M,56a;J$36,P,P;D	P,P;C(K)(P),P;J	S<<4,P,S;AT	I<<16,H,I;C	I,52a;T$16,S,H;Q	a3;a1:A	f,E
C E,r0+24(FP)
Z(c)
a2:A	I,H;a3:C	H,44a;C	P,48a;T	P,H,I;Av$4,I,$28,E;A$2,G;U G,gcasmdivs160;AD$1,G;s gcasmdivs160;SDIVW G,E,E;B gcasmdivd160;gcasmdivs160:V(E,G),8a;O Hp273(SB);C 16a,E;gcasmdivd160:C	48a,I;J	E<<4,I,H;D	H,F;A	64a,K;C(K)(F),F;J$4,H,M;D	M,M;C(K)(M),M;AT	F<<16,M,F;C	52a,M;R	M,F;s	a6;z	a4;J$16,H,P;Q	a5;a4:A	I,P;a5:T$16,H,I;C	44a,H;v	LO,H,I,I;R	I,P;AZ	a2
C	l3+20(FP),F
A	f,G;Q	a7;a6:J$8,H,G;D	G,G;C(K)(G),G;A	56a,I;C	G,(K)(I);J$12,H,G;D	G,G;C(K)(G),G
C	l3+20(FP),F
a7:J$4,F,I;D	I,I;C	G,(K)(I);Q	a1

TEXT ·Fn31028(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;T$16,M,P;C	P,80(E);J$36,G,P;D	P,P;C(K)(P),P;N	P,a0;A	f,G;Q	a8;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	M,76a;J$28,P,P;D	P,P;J$36,G,G;C	G,80a;T$4,M,H;C	H,92a;T$8,M,F;C(K)(P),K;C	K,72a;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn31039(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;A	32(K),F;C	76a,M;T$12,M,P;D	P,P;C	E,(F)(P);U	E,a1;A	K,E;A	f,G;Q	a8;a1:T$4,M,S;D	S,S;C(F)(S),X;N	X,a2;A	K,E;A	f,G;Q	a8;a2:A	P,104a;A	S,96a;T$8,M,P;D	P,P;C(F)(P),F;C	F,88a;J$1,F,I;T$12,M,H;A	K,E;C	72a,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn30775(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;C	E,84a;A	32(F),K;A	104a,M;C(K)(M),M;N	M,a4;C	88a,G;U	G,a3;A	K,112a;A	96a,M;C(K)(M),I;A	G,H;A	E,G;A	F,E;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	84a,E;C	88a,G
A	m+0(FP),F
A	112a,K;a3:J	E,G,H;D	H,H;q	f,(K)(H);a4:
C	l0+8(FP),H
J$68,H,H;D	H,H;C(K)(H),H;U	H,a5;A	F,E;C	76a,M;C	84a,G;Q	a8;a5:C	80a,H;D	H,H;C(K)(H),G;A	F,E;C	92a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn30820(SB)
A	m+0(FP),H
C	40(H),F;U	F,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	H,E;C	76a,M;C	84a,G;a8:C	M,80(E);A	G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn31143(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;C	80(E),F;C	F,72a;T$16,F,K;C	K,80(E);J$4,G,K;D	K,K;C(H)(K),K;J$504,K,M;D	M,M;J$100,K,P;D	P,P;J$84,K,K;D	K,K;C(H)(M),M;C(H)(P),P;C	P,68a;C(H)(K),K;N	K,a0;J$84,M,I;D	I,I;C(H)(I),I;Q	a2;a0:T$4,F,I;A	M,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn30756(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),I;U	E,a1
C	l0+8(FP),F
J$160,F,K;D	K,K;C(I)(K),K;A	I,H;A	K,I;A	E,K
A	m+0(FP),E
Q	a3;a1:C	72a,F;T$4,F,K;D	K,K;C(I)(K),K;A	H,E
C	l0+8(FP),G
C	68a,P;A	I,H;A	K,I;a2:J$160,G,K;D	K,K;C	I,(H)(K);A	f,K;a3:C	K,76a;J$156,I,I;D	I,I;C(H)(I),I;D	I,I;C(H)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn30731(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),H
C	l0+8(FP),F
J$160,F,F;D	F,F;A	F,80a;C(H)(F),F;J$156,F,F;D	F,F;C(H)(F),I;C	68a,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),H
C	40(H),F;U	F,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	32(H),G;A	80a,I;C(G)(I),I
C	l0+8(FP),F
J$156,F,F;D	F,F;J$156,I,I;D	I,I;C	f,(G)(I);C(G)(F),F;C	F,(G)(I);C	72a,G;C	G,80(H);C	76a,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn31191(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$140,G,K;D	K,K;C(F)(K),K;N	K,a0;A$6,E;Q	aa;a0:N	I,a1;A$6,E;Q	aa;a1:J$68,K,M;D	M,M;C(F)(M),M;N	M,a2;A$6,E;Q	aa;a2:D	I,M;Y(F)(M),M;N	M,a3;A$6,E;Q	aa;a3:
A	E,m+0(FP)
C	H,l2+16(FP)
C	K,68a;J$88,K,H;D	H,H;C(F)(H),H;A	I,G;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn30744(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ab;N	E,a4;A$6,E;Q	aa;a4:A	32(H),G;C	68a,I;J$76,I,I;D	I,I;C(G)(I),I;N	I,a5;A$6,E;Q	aa;a5:D	E,H;C(G)(H),H;J	H<<4,I,I;J$4,I,H;D	H,H;C(G)(H),H;R$1,H;k	a6
C	l2+16(FP),H
D	H,F;A$1,K;C	K,(G)(F);J$12,I,I;D	I,I;C(G)(I),I;J$4,H,H;D	H,H;C	I,(G)(H);Q	a8;a6:R$2,H;k	a7
C	l2+16(FP),H
D	H,F;A$2,K;C	K,(G)(F);J$12,I,I;D	I,I;C(G)(I),I;J$4,H,H;D	H,H;C	I,(G)(H);Q	a8;a7:R$3,H;k	a9
C	l2+16(FP),H
D	H,F;A$3,K;C	K,(G)(F);J$12,I,I;D	I,I;C(G)(I),I;J$4,H,H;D	H,H;C	I,(G)(H);a8:A	f,E;Q	aa;a9:A$6,E;aa:
C E,r0+24(FP)
Z(c)
ab:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn31449(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),E;D	G,K;C(E)(K),K;C	F,F;r$31,K,K;C	H,H;ASR	K,F,F;ASR	K,H,H;AJ$31,H,a0;J$104,G,K;D	K,K;C(E)(K),K;R	H,K;AP	a1;a0:AJ$31,F,a5;J$104,G,M;D	M,M;C(E)(M),K;Q	a4;a1:AH$31,F,a2;A	H,F;Q	a4;a2:R	F,K;AP	a3;A	H,F;Q	a4;a3:J$116,G,M;D	M,M;C(E)(M),M;J$112,G,P;D	P,P;C(E)(P),P;C	I,S;J	S->3,M,M;MSUBW	F,M,P,F;D	F,F;Y(E)(F),F;r$7,I,M;AS	M,F,F;AJ$7,F,a5;A	H,F;a4:R	K,F;AU	a5;J$116,G,H;D	H,H;C(E)(H),H;J$112,G,G;D	G,G;C(E)(G),G;C	I,K;J	K->3,H,H;MSUBW	F,H,G,G;D	G,G;Y(E)(G),H;r$7,I,I;A$128,F;Ak	I,F,I;AT	I,H,I;q	I,(E)(G);a5:
Z(c)

TEXT ·Fn31495(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),P;C	80(E),S;C	S,92a;T$16,S,X;C	X,80(E);J$28,G,X;D	X,X;C(P)(X),X;J$8,G,W;D	W,W;A	W,112a;C(P)(W),H;J$4,G,W;D	W,W;C(P)(W),F;C	F,96a;D	G,W;A	W,104a;C(P)(W),K;C	K,100a;T$4,S,M;A	X,G;A$1,I;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn30732(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a0;A	32(P),G;A	104a,I;C	E,(G)(I);C	92a,H;T$4,H,F;D	F,F;C(G)(F),F;N	F,a1;C	100a,F;U	F,a2;R	F,E;s	a2
C	l0+8(FP),E
J$16,E,K;D	K,K;C(G)(K),K;R$0,K;AQ	a2;J$20,E,E;D	E,E;C(G)(E),E;A	E,M;Q	a3;a0:
Z(c)
a1:C	H,80(P)
Z(c)
a2:A	112a,E;C	96a,I;C	I,(G)(E);Q	a1;a3:D	E,S;C(G)(S),X;U	X,a4;C(G)(I),W;T	F,X,X;J	W,X,X;C	X,(G)(S);a4:J$4,E,E;J	K<<2,M,S;R	E,S;AI	a3;Q	a2

TEXT ·Fn31617(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;R$0,I;AU	a1;D	H,K;C	f,(F)(K);J$8,H,K;D	K,K;C	f,(F)(K);J$4,H,K;D	K,K;C(F)(K),K;R$0,K;AQ	a0;AS$2,K,K;U	K,a0;J$12,H,M;D	M,M;C(F)(M),G;A	f,I;A	K,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);a0:A	f,E
C E,r0+24(FP)
Z(c)
a1:
A	E,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
D	G,K;C(F)(K),F;C	F,72a;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn31601(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;C	72a,F;AS$5,F,K;T	F<<2,K,F
C	l1+12(FP),K
R	F,K;AP	a5;N	E,a5;A	32(H),F
C	l2+16(FP),M
D	M,P;C(F)(P),S;AE$1,K,$31,X;A$2454267027,W;Aq	W,X,X;Ak$35,X,W;AS$5,W,d;T	W<<2,d,d;T	d,K,K;R$0,K;AB	NE,d;J	X>>35,d,X;T	X,S,S;R$0,S;AQ	a2;AS$2,S,S;U	S,a2;A	F,96a;A	P,88a;C	K,76a;A	W,80a;J$12,M,K;D	K,K;C(F)(K),F;J	X<<2,F,G;A	H,E;A	f,I;A	S,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);A	96a,F;C	76a,K
C	l2+16(FP),M
A	88a,P;A	80a,W;a2:J$12,M,G;D	G,G;C(F)(G),I;J	W<<2,I,I;D	I,I;C(F)(I),H;C	K,K;r$31,K,K;A$-1,S;AS	K,S,K;C	K,K;BIC	K,H,H;C	H,(F)(I);C(F)(P),I;R$0,I;AQ	a3;C(F)(G),G;J	I<<2,G,G;T$4,G,G;J$1,I,I;Q	a9;a3:N	I,a7;Q	a6;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:
C E,r0+24(FP)
Z(c)
a6:J$8,M,G;D	G,G;C	f,(F)(G);a7:A	f,E;Q	a5;a8:T$4,G,G;a9:D	G,H;C(F)(H),H;N	H,a7;T$2,I,H;C	H,(F)(P);T$1,I,I;R$1,I;AU	a8;Q	a6

TEXT ·Fn3214(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),I;C	80(E),H;C	H,68a;T$16,H,F;C	F,76a;C	F,80(E);T$4,H,H;D	H,H;A	H,80a;C	f,(I)(H);A	f,G;A E,8a;C G,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),K
C	l0+8(FP),M
J$28,M,P;D	P,P;C(K)(P),G;J$24,M,P;D	P,P;Y(K)(P),P;A	·_consts+280(SB),S;C(K)(S),S;C	68a,X;T$12,X,W;D	W,W;C	S,(K)(W);C	76a,F;D	F,S;T$4,X,X;C	X,(K)(S);J$16,M,K;R$8,P;v	EQ,K,f,I;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;AD$1,E;s	a3;A	32(K),I;A	80a,H;C(I)(H),H;D	H,H;C(I)(H),I;C	I,72a;T$32,I,G;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),F;C	72a,K;T$24,K,K;D	K,K;C(F)(K),G;N	G,a0;A	f,G;A$8656298,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;A	F,K;Q	a3;a0:A E,8a;C G,16a;O ·gcasmFwdFn33816(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G
C	l1+12(FP),H
J$8,H,H;D	H,H;R$0,E;A$3,E;A$2,F;v	NE,E,F,E;C	E,(G)(H);A	I,K;a3:C	68a,E;C	E,80(K)
Z(c)

TEXT ·Fn32431(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;C	80(E),K;C	K,64a;T$112,K,M;C	M,80(E);J$56,G,M;D	M,M;Y(F)(M),P;R$1,P;k	a0
C	I,l1+12(FP)
A	M,80a;J$48,G,I;D	I,I;C(F)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a2;A	32(E),F;A	80a,K;q	f,(F)(K)
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	64a,K;a0:J$44,G,M;D	M,M;C	f,(F)(M);J$32,G,M;D	M,M;C	f,(F)(M);J$24,G,M;D	M,M;A	f,(F)(M);J$48,G,M;D	M,M;A	f,(F)(M);J$8,G,M;D	M,M;A	f,(F)(M);J$16,G,M;D	M,M;AF	f,(F)(M);T$88,K,G;C	G,68a;T$80,K,M;D	M,M;A	M,80a;q	f,(F)(M);T$84,K,M;D	M,M;A$34,P;C	P,(F)(M);D	G,M;A	M,72a;T$76,K,P;C	P,(F)(M);T$28,K,M;T$4,K,P;D	P,P;q	f,(F)(P);T$12,K,P;D	P,P;A$8927,S;A	S,(F)(P);T$20,K,S;D	S,S;A$11884901889,X;A	X,(F)(S);D	M,M;A$4294967291705032713,S;A	S,(F)(M);T$16,K,M;D	M,M;A$3,S;C	S,(F)(M);C	f,(F)(P);D	I,M;A(F)(M),M;T$96,K,P;D	P,P;A	M,(F)(P);T$104,K,P;D	P,P;A	M,(F)(P);T$104,K,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn32751(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2
C	l0+8(FP),G
C	68a,I
C	l2+16(FP),H
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn32411(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),I;A	80a,H;Y(I)(H),H;U	H,a1;A	72a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	I,E;a1:C	64a,G;C	G,80(E)
Z(c)
a2:
Z(c)

TEXT ·Fn32533(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;T$32,H,H;C	H,80(E);J$4,G,H;D	H,H;A$25856612,K;C	K,(F)(H);D	G,H;A$25856588,K;C	K,(F)(H);J$264,G,H;D	H,H;C(F)(H),H;U	H,a1;D	H,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),F;u	56(E),(K,M);t	M,F;z	a8;J	F<<4,K,F;u(F),(F,y);A	Ty4(SB),K;t	K,F;k	a7;A(y),I;A	H,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a4
C	l0+8(FP),G
a1:J$24,G,G;A E,8a;C G,16a;O ·gcasmFwdFn32448(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I
C	l0+8(FP),H
J$20,H,F;D	F,F;C(I)(F),F;U	F,a2;T$4,F,G;D	G,K;C(I)(K),I;U	I,a3;C	F,84a;C	G,76a;J	I<<6,F,I;T$64,I,I;Q	a6;a2:C	80(E),G;J$32,G,G;C	G,80(E);A	H,E
C E,r0+16(FP)
Z(c)
a3:A E,8a;C G,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	I,E
C	l0+8(FP),H
Q	a2;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	80a,F;T$64,F,F;A	I,E;A	F,I;a6:C	I,80a;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;C	84a,H;R	H,E;k	a5;A	I,E;C	76a,G;Q	a3;a7:A	F,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32534(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;T$32,H,H;C	H,80(E);J$4,G,H;D	H,H;A$25856612,K;C	K,(F)(H);D	G,H;A$25856588,K;C	K,(F)(H);J$264,G,H;D	H,H;C(F)(H),H;U	H,a1;D	H,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),F;u	56(E),(K,M);t	M,F;z	a8;J	F<<4,K,F;u(F),(F,y);A	Ty4(SB),K;t	K,F;k	a7;A(y),I;A	H,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a3
C	l0+8(FP),G
a1:J$24,G,G;A E,8a;C G,16a;O ·gcasmFwdFn32448(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),I
C	l0+8(FP),G
J$20,G,H;D	H,H;C(I)(H),H;U	H,a2;T$4,H,F;D	F,K;C(I)(K),I;U	I,a4;C	H,84a;C	F,76a;J	I<<6,H,I;T$64,I,I;Q	a6;a2:A E,8a;C G,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;C	80(I),E;J$32,E,E;C	E,80(I)
Z(c)
a3:
Z(c)
a4:A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3
C	l0+8(FP),G
Q	a2;a5:C	80a,F;T$64,F,F;A	I,E;A	F,I;a6:C	I,80a;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;C	84a,H;R	H,E;k	a5;A	I,E;C	76a,F;Q	a4;a7:A	F,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32535(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;T$32,H,H;C	H,80(E);D	G,H;A$25856612,K;C	K,(F)(H);T$4,G,H;C	H,76a;D	H,K;A$25856588,M;C	M,(F)(K);J$260,G,K;D	K,K;C(F)(K),K;U	K,a1;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	a8;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	a7;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a4
C	l0+8(FP),G
a1:J$20,G,G;A E,8a;C G,16a;O ·gcasmFwdFn32448(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I
C	l0+8(FP),H
J$16,H,H;D	H,H;C(I)(H),H;U	H,a2;T$4,H,G;D	G,F;C(I)(F),I;U	I,a3;C	H,84a;C	G,72a;J	I<<6,H,I;T$64,I,I;Q	a6;a2:C	80(E),G;J$32,G,G;C	G,80(E);C	76a,E
C E,r0+16(FP)
Z(c)
a3:A E,8a;C G,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	I,E;Q	a2;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	80a,F;T$64,F,F;A	I,E;A	F,I;a6:C	I,80a;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;C	84a,H;R	H,E;k	a5;A	I,E;C	72a,G;Q	a3;a7:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32645(SB),$176-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),X;C	80(E),W;C	W,104a;T$16,W,d;C	d,80(E);T$4,W,d;D	d,d;C	f,(X)(d);J$16,G,d;D	d,d;A	d,160a;J$24,G,g;D	g,g;A	g,152a;C(X)(g),n;J$252,G,w;D	w,w;A	w,144a;C(X)(d),AC;C(X)(w),AL;R$2,n;AU	a0;U	n,a1;R$1,n;s	a2;R$2,n;k	ag;A	f,n;Q	a6;a0:R$4,n;AU	a3;R$3,n;k	a2;a1:R$4,AL;z	ag;A$25859076,I;Q	a5;a2:R$4,AL;z	ag;A$25859080,I;Q	a5;a3:R$6,n;AU	a4;R$4,AL;z	ag;A$25859084,I;Q	a5;a4:T$7,n,n;R$1,n;AI	ag;R$4,AL;z	ag;A$25859088,I;a5:J	AL,I,n;D	n,n;Y(X)(n),n;a6:
A	E,m+0(FP)
C	G,l0+8(FP)
J$29,G,W;D	W,W;A	W,136a;Y(X)(W),F;J$256,G,W;D	W,W;A	W,128a;C(X)(W),K;J$28,G,W;D	W,W;A	W,120a;Y(X)(W),M;J$264,G,S;C	S,112a;A	AC,G;A$1,I;A	n,H;A	f,P;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn32683(SB)
A	m+0(FP),E
C	40(E),X;N	X,af
C	l0+8(FP),F
J$8,F,I;C	I,108a;C	104a,F;T$4,F,H;C	H,116a;C	112a,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn32358(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,af;C	E,100a;A	32(F),X;A	152a,W;C(X)(W),W;A	160a,d;C(X)(d),G;A	144a,d;C(X)(d),d;R$2,W;AU	a7;U	W,a8;R$1,W;s	a9;R$2,W;k	ae;A	f,W;Q	ad;a7:R$4,W;AU	aa;R$3,W;k	a9;a8:R$4,d;z	ae;A$25859076,I;Q	ac;a9:R$4,d;z	ae;A$25859080,I;Q	ac;aa:R$6,W;AU	ab;R$4,d;z	ae;A$25859084,I;Q	ac;ab:T$7,W,W;R$1,W;AI	ae;R$4,d;z	ae;A$25859088,I;ac:J	d,I,W;D	W,W;Y(X)(W),W;ad:A	136a,d;Y(X)(d),d;A	128a,g;C(X)(g),K;A	120a,g;Y(X)(g),M;A	F,E;A	f,I;A	W,H;A	d,F;A	f,P;C	112a,S;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn32683(SB)
A	m+0(FP),E
C	40(E),X;N	X,af;C	112a,G;C	108a,I;C	116a,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn32358(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,af;C	104a,G;C	G,80(F);C	100a,G;J	G,E,E
C E,r0+16(FP)
Z(c)
ae:O Hp5(SB);Q	ai;af:A	f,E
C E,r0+16(FP)
Z(c)
ag:O Hp5(SB);ah:AN$0;Q	ah;ai:Q	ai

TEXT ·Fn3268(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,76a;T$16,M,P;C	P,80(E);T$4,M,P;D	P,P;A	P,96a;C	f,(K)(P);A	·_consts+288(SB),S;C(K)(S),K;N	K,a0;T$4,M,F;A	f,G;A	f,I;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·Fn34893(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a3;A	32(K),H;A	·_consts+288(SB),F;C	E,(H)(F);C	76a,M;A	E,K
A	m+0(FP),E
a0:T$4,M,I;C	I,92a;A	K,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn33843(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;A	32(H),K;A	96a,M;C(K)(M),K;R$0,K;AQ	a1;A$-1,E;Q	a5;a1:C	E,88a;A	E,G
C	l0+8(FP),I
C	92a,F;A	H,E
C	l1+12(FP),H
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn34894(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;C	88a,G;A E,8a;C G,16a;O ·gcasmFwdFn34897(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;AD$1,E;s	a2;A	f,E;Q	a7;a2:A	f,E;Q	a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:C	E,80a;A	I,E;C	88a,G;A E,8a;C G,16a;O ·gcasmFwdFn32794(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	I,H;C	80a,E;a5:C	76a,G;C	G,80(H)
C E,r0+16(FP)
Z(c)
a6:A	H,E;a7:C	E,84a;A	I,E;C	88a,G;A E,8a;C G,16a;O ·gcasmFwdFn34897(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;C	84a,H;J$1,H,H;AD$1,E;k	a6;A	H,E;Q	a4

TEXT ·Fn32819(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$32,G,F;D	F,F;C(H)(F),K;J$12,G,M;D	M,M;C(H)(M),P;R	K,P;AU	a5;R$0,K;AQ	a5
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	F,104a;C	K,76a;A	M,96a;AS$3,K,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F;N	E,a0
C	l0+8(FP),G
C	l1+12(FP),I
A	F,H;A	104a,F;Q	a5;a0:C	E,72a
C	l0+8(FP),K
J$8,K,M;D	M,M;A	M,88a;A	96a,P;C(F)(P),S;C	76a,X;J	X,X,W;C	W,68a;C(F)(M),G;R	X,S;v	GT,X,S,S;R	W,S;v	LT,S,W,S;AS$2,S,H;U	H,a1;A	F,112a;C	G,64a;A	E,F;A	I,E;A	G,K;A	F,G;A	K,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	72a,E;C	64a,G
A	m+0(FP),I
A	112a,F
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a1:J$16,K,H;D	H,H;Y(F)(H),S;U	S,a4;A	H,80a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	32(I),F;C	72a,E;A	80a,H
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a4:A$1,G;q	G,(F)(H);C	W,(F)(P);C	E,(F)(M);A	K,G
C	l1+12(FP),I
A	F,H;A	104a,F;a5:C(H)(F),E;J$1,E,K;C	K,(H)(F);J$8,G,G;D	G,G;C(H)(G),G;J	E<<2,G,E;D	E,E;C	I,(H)(E)
Z(c)

TEXT ·Fn32820(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,F;D	F,F;C(H)(F),K;J$8,G,M;D	M,M;C(H)(M),P;R	K,P;AU	a5;R$0,K;AQ	a5
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	F,104a;C	K,76a;A	M,96a;AS$3,K,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F;N	E,a0
C	l0+8(FP),G
C	l1+12(FP),I
A	F,H;A	104a,F;Q	a5;a0:C	E,72a
C	l0+8(FP),K
J$4,K,M;D	M,M;A	M,88a;A	96a,P;C(F)(P),S;C	76a,X;J	X,X,W;C	W,68a;C(F)(M),G;R	X,S;v	GT,X,S,S;R	W,S;v	LT,S,W,S;AS$2,S,H;U	H,a1;A	F,112a;C	G,64a;A	E,F;A	I,E;A	G,K;A	F,G;A	K,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	72a,E;C	64a,G
A	m+0(FP),I
A	112a,F
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a1:J$12,K,H;D	H,H;Y(F)(H),S;U	S,a4;A	H,80a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	32(I),F;C	72a,E;A	80a,H
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a4:A$1,G;q	G,(F)(H);C	W,(F)(P);C	E,(F)(M);A	K,G
C	l1+12(FP),I
A	F,H;A	104a,F;a5:C(H)(F),E;J$1,E,K;C	K,(H)(F);J$4,G,G;D	G,G;C(H)(G),G;J	E<<2,G,E;D	E,E;C	I,(H)(E)
Z(c)

TEXT ·Fn32849(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$8,G,F;D	F,F;C(H)(F),K;J$16,G,M;D	M,M;C(H)(M),P;R	K,P;AU	a5;R$0,K;AQ	a5
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	F,104a;C	K,76a;A	M,96a;AS$3,K,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F;N	E,a0
C	l0+8(FP),G
C	l1+12(FP),I
A	F,H;A	104a,F;Q	a5;a0:C	E,72a
C	l0+8(FP),K
J$12,K,M;D	M,M;A	M,88a;A	96a,P;C(F)(P),S;C	76a,X;J	X,X,W;C	W,68a;C(F)(M),G;R	X,S;v	GT,X,S,S;R	W,S;v	LT,S,W,S;AS$2,S,H;U	H,a1;A	F,112a;C	G,64a;A	E,F;A	I,E;A	G,K;A	F,G;A	K,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	72a,E;C	64a,G
A	m+0(FP),I
A	112a,F
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a1:J$20,K,H;D	H,H;Y(F)(H),S;U	S,a4;A	H,80a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	32(I),F;C	72a,E;A	80a,H
C	l0+8(FP),K
A	88a,M;A	96a,P;C	68a,W;a4:A$1,G;q	G,(F)(H);C	W,(F)(P);C	E,(F)(M);A	K,G
C	l1+12(FP),I
A	F,H;A	104a,F;a5:C(H)(F),E;J$1,E,K;C	K,(H)(F);J$12,G,G;D	G,G;C(H)(G),G;J	E<<2,G,E;D	E,E;C	I,(H)(E)
Z(c)

TEXT ·Fn32948(SB),$80-12
L
A m+0(FP),E
A	32(E),I;C	80(E),H;T$160,H,F;C	F,80(E);A	·_consts+1616(SB),F;C(I)(F),F;R$2,F;s	a3
A	E,m+0(FP)
C	H,60a;A$28248148,G;A E,8a;C G,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;N	E,a0;A	I,E;A	H,I;C	60a,H;Q	a3;a0:A	·_consts+1624(SB),F;A$1,K;q	K,(H)(F);C	60a,F;T$152,F,G;C	G,68a;T$128,F,K;D	K,K;A	f,(H)(K);T$132,F,K;D	K,K;q	f,(H)(K);T$140,F,K;D	K,K;A$4294967321,M;A	M,(H)(K);T$120,F,K;D	K,K;A	f,(H)(K);T$112,F,K;D	K,K;A	f,(H)(K);T$104,F,K;D	K,K;A$4785074604081152,M;A	M,(H)(K);T$144,F,K;D	K,K;T$100,F,M;C	M,(H)(K);T$148,F,K;D	K,K;A$26253776,M;C	M,(H)(K);D	G,K;A$26253720,M;C	M,(H)(K);A$-156,E;Q	a2;a1:A	32(E),F;J$2,H,K;C	68a,G;A	E,I;A	K,E;A	F,H;a2:C	E,64a;A	·_consts+1632(SB),F;J	E,F,F;D	F,F;AF(H)(F),H;A	I,E;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a4;C	64a,H;AD$2,H;k	a1;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn35419(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	E,G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn35455(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;A	·_consts+1640(SB),F;C	E,(H)(F);A	I,E;A$13,G;A$21295,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn33793(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a4;A$28248148,G;A E,8a;C G,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),G;A	I,E;C	60a,H;A	G,I;a3:A	·_consts+1640(SB),G;C(I)(G),G;C	H,80(E);A	G,E
C E,r0+8(FP)
Z(c)
a4:A	f,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn32960(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;A$52,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),F;U	E,a2
C	l1+12(FP),K
D	K,M;C(F)(M),P;D	E,S;C	P,(F)(S);J$4,K,X;D	X,X;C(F)(X),W;J$4,E,d;D	d,d;C	W,(F)(d);J$8,K,d;D	d,d;Y(F)(d),g;J$8,E,n;D	n,n;q	g,(F)(n);J$12,K,g;R	g,P;k	a0;J$12,E,G;C	G,(F)(S);AS$2,W,M;J	M<<1,M,H;U	H,a1;C	E,76a;A	F,80a;A	I,E;A	g,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,E;A	80a,F
C	l1+12(FP),K
Q	a1;a0:q	f,(F)(d);A$3,G;C	G,(F)(X);C	g,(F)(M);a1:
C	l0+8(FP),G
D	G,G;C	E,(F)(G);J$48,K,G;D	G,G;C(F)(G),G;J$48,E,E;D	E,E;C	G,(F)(E)
Z(c)
a2:
C	l0+8(FP),E
D	E,E;C	f,(F)(E)
C	l2+16(FP),E
D	E,E;C(F)(E),G;R$0,G;AU	a3;A$7,G;C	G,(F)(E);a3:
Z(c)
a4:
Z(c)

TEXT ·Fn33010(SB),$64-32
L
A m+0(FP),E
C l0+8(FP),G
l l1+16(FP),F0
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	ag;a0:A	32(E),F;T$32,H,H;C	H,80(E);J$8,G,H;D	H,H;C(F)(H),H;N	H,a8
A	E,m+0(FP)
C	G,l0+8(FP)
l	F0,l1+16(FP)
J$24,G,H;D	H,H;A	H,48a;C(F)(H),K;J$80,K,M;D	M,M;C(F)(M),M;U	M,a1;D	M,P;C(F)(P),P;J$56,P,P;D	P,P;C(F)(P),F;u	56(E),(P,S);t	S,F;z	af;J	F<<4,P,F;u(F),(F,y);A	Ty6(SB),P;t	P,F;k	ae;C	K,44a;A(y),I;A	M,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),H;N	E,a3;A	I,E
C	l0+8(FP),G
C	44a,K
l	l1+16(FP),F0
A	H,F;A	48a,H;a1:J$84,K,K;D	K,K;C(F)(K),K;N	K,a2;A	f,I;Q	a4;a2:D	K,M;C(F)(M),M;J$56,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	ad;J	F<<4,M,F;u(F),(F,y);A	Ty6(SB),M;t	M,F;k	ac;A(y),I;A	K,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),H
C	l0+8(FP),G
l	l1+16(FP),F0
A	H,F;A	E,I
A	m+0(FP),E
A	48a,H;Q	a4;a3:A	I,E
C	l0+8(FP),G
l	l1+16(FP),F0
A	H,F;A$1,I;A	48a,H;a4:N	I,a8;C(F)(H),H;J$88,H,H;D	H,H;C(F)(H),H;D	H,K;C(F)(K),K;J$136,K,K;D	K,K;C(F)(K),F;u	56(E),(K,M);t	M,F;z	ab;J	F<<4,K,F;u(F),(F,y);A	Ty6(SB),K;t	K,F;k	aa;A(y),I;A	H,G;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a6;a5:l	f,F0
l F0,r0+24(FP)
Z(c)
a6:A	32(I),G;R$1,E;s	a7
C	l0+8(FP),E
J$16,E,E;D	E,E;A(G)(E),E;Al	E,F1
l	l1+16(FP),F2
Ad	F1,F2,F1;Q	a9;a7:A	I,E
l	l1+16(FP),F0
A	G,F
C	l0+8(FP),G
a8:J$16,G,G;D	G,G;A(F)(G),G;Al	G,F2;Ad	F2,F0,F2;FRINTMD	F2,F1;A	E,I;a9:C	80(I),E;J$32,E,E;C	E,80(I);l	F1,F0
l F0,r0+24(FP)
Z(c)
aa:A	F,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn33053(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),F;C	F,80a;T$64,F,F;C	F,92a;C	F,80(E);J$12,G,G;C	G,88a;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn35527(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a5;A	32(E),H
C	l0+8(FP),F
J$20,F,K;D	K,K;C(H)(K),K;J$16,F,F;D	F,F;A	F,96a;AF(H)(F),H;AE$5,H,$27,F;R$0,H;v	LT,K,F,I;C	88a,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn35564(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5
C	l4+24(FP),F
r$192,F,K;A	32(E),M;R$192,K;k	a2;r$15,F,K;R$10,K;k	a0
C	l1+12(FP),K
J$4,K,P;D	P,P;C(M)(P),P;AE$11,F,$21,F;r$2097148,F,F;J	P,F,F;D	F,F;C(M)(F),F;Q	a3;a0:R$11,K;k	a1
C	l1+12(FP),K
J$4,K,P;D	P,P;C(M)(P),P;D	P,P;C(M)(P),F;Q	a3;a1:R$13,K;k	a2;A$-1,F;a2:
C	l1+12(FP),K
a3:A$207,P;r	P,F,P;R$201,P;k	a4;J$12,K,K;D	K,K;C(M)(K),K;AE$12,F,$20,F;r$1048574,F,F;J	K,F,F;J$4,F,H
C	l0+8(FP),G
C	l3+20(FP),I
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn33052(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),M;a4:
C	l0+8(FP),H
J$8,H,H;D	H,H;C(M)(H),H;C	H,76a;C	92a,G;C	88a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;C	E,84a;A	E,G
C	l3+20(FP),I
A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn35532(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;C	76a,G;A	E,I;A	H,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn35440(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a6;a5:
Z(c)
a6:A	32(I),E;A	96a,G;AA(E)(G),H;r$1,H,F;r$30,H,H;R$0,F;A$2,F;v	NE,F,H,H;AF	H,(E)(G);C	80a,E;C	E,80(I)
Z(c)

TEXT ·Fn33068(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
A	32(E),F;J$8,G,K;D	K,K;A$10,M;C	M,(F)(K);D	G,M;A	I,(F)(M);t$0,I;AQ	a5
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+24(FP)
A	K,80a;A	M,72a;UCVTFD	I,F0;A E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;l	F0,64a
A	m+0(FP),E
A	32(E),G;A	80a,I;C(G)(I),G;Aj	G,F0;A E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;l	64a,F1;Ad	F0,F1,F1;AR	F1,F1;s	a0;A	f,K;Q	a3;a0:l	·gcf64_c1e0000000000000(SB),F0;AR	F0,F1;AI	a1;A$-2147483648,K;Q	a3;a1:l	·gcf64_41e0000000000000(SB),F0;AR	F1,F0;AI	a2;A$2147483647,K;Q	a3;a2:BA	F1,K;a3:
A	m+0(FP),E
A	32(E),M;A	80a,P;C(M)(P),S;U	S,a4;J$1,K,X;r$65535,X,W;r$1,X,X;D	S,S;R$0,X;A$1,X;v	NE,S,X,d;AE$1,W,$31,W;N	W,ag;Q	af;a4:A	f,G;Q	a7;a5:J$12,G,E;D	E,E;AF	f,(F)(E);a6:
Z(c)
a7:A	72a,S;A(M)(S),S
C	l0+8(FP),X
J$12,X,W;D	W,W;J$80,X,d;D	d,d;t	S,G;BB	GT,K,K,K;AF	K,(M)(W);C(M)(d),G;U	G,a8;D	G,S;C(M)(S),S;J$16,S,S;D	S,S;C(M)(S),S;u	56(E),(d,g);C(M)(P),I;t	g,S;z	ae;J	S<<4,d,M;u(M),(M,y);A	Ty12(SB),S;t	S,M;k	ad;A	W,72a;A(y),M;AF	K,H
C	l2+24(FP),F
O(M)
A	m+0(FP),E
C	40(E),K;N	K,a9;A	32(E),M;A	80a,P
C	l0+8(FP),X
A	72a,W;a8:J$84,X,K;D	K,K;C(M)(K),G;U	G,a6;D	G,K;C(M)(K),K;J$16,K,K;D	K,K;C(M)(K),K;u	56(E),(S,X);C(M)(P),I;AF(M)(W),H;t	X,K;z	ac;J	K<<4,S,K;u(K),(K,y);A	Ty12(SB),M;t	M,K;k	ab;A(y),K
C	l2+24(FP),F
O(K)
A	m+0(FP),K
C	40(K),K;U	K,aa;a9:
Z(c)
aa:
Z(c)
ab:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	M,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:A	d,G;Q	a7;ag:Aq	S,S,S;r$1,W,g;R$0,g;v	NE,S,X,g;Aq	d,g,d;AE$1,W,$15,W;N	W,ag;Q	af

TEXT ·Fn33144(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,76a;T$16,K,M;C	M,80(E);J$28,I,M;D	M,M;C(F)(M),M;J$16,I,P;D	P,P;A(F)(P),P;J$48,G,S;D	S,S;C	f,(F)(S);J$40,G,S;D	S,S;A	f,(F)(S);J$32,G,S;D	S,S;A	f,(F)(S);J$12,G,S;D	S,S;C	f,(F)(S);J$4,G,S;D	S,S;A	f,(F)(S);J$24,G,S;D	S,S;C	f,(F)(S);D	G,S;A$25875116,X;C	X,(F)(S);J$16,G,S;D	S,S;A	P,(F)(S);J$28,G,P;D	P,P;C	M,(F)(P);J$52,I,M;D	M,M;C(F)(M),M;J$52,G,P;D	P,P;A	P,80a;C	M,(F)(P);T$4,K,M;D	M,M;C	f,(F)(M);T$4,K,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn33145(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F;A	80a,K;C(F)(K),F;AJ$31,F,a0
C	l0+8(FP),F
J$56,F,G
C	l1+12(FP),F
J$56,F,I;A$768,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB)
A	m+0(FP),E
a0:C	76a,G;C	G,80(E)
C	l0+8(FP),E
C E,r0+16(FP)
Z(c)
a1:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn33312(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	af;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;T$32,H,H;C	H,80(E);D	G,H;A$25880088,K;C	K,(F)(H);J$80,G,H;D	H,H;C(F)(H),K;U	K,a1;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	ae;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	ad;A	H,64a;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a5;A	32(E),F
C	l0+8(FP),G
A	64a,H;a1:C	f,(F)(H);J$68,G,H;D	H,H;C(F)(H),K;U	K,a2;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	ac;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	ab;A	H,64a;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a5;A	32(E),F
C	l0+8(FP),G
A	64a,H;a2:C	f,(F)(H);J$72,G,H;D	H,H;C(F)(H),K;U	K,a3;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	aa;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	a9;A	H,64a;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a5;A	32(E),F;A	64a,H;C	f,(F)(H)
C	l0+8(FP),G
a3:J$76,G,H;D	H,H;C(F)(H),K;U	K,a4;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	a8;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	a7;A	H,64a;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a5;A	32(E),I;A	64a,H;C	f,(I)(H)
C	l0+8(FP),G
a4:A E,8a;C G,16a;O ·gcasmFwdFn33564(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:C	80(I),G;J$32,G,G;C	G,80(I)
C E,r0+16(FP)
Z(c)
a7:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn334(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$12,I,F;D	F,F;J$12,G,K;D	K,K;Y(H)(K),K;Y(H)(F),F;R$1,K;k	a4;AJ$0,F,a0;A$-1,G;Q	a8;a0:D	I,F;A(H)(F),F;D	G,K;A(H)(K),K;t	F,K;AZ	a1;A$-1,G;Q	a8;a1:z	a2;A$1,G;Q	a8;a2:J$8,I,I;D	I,I;C(H)(I),I;J$8,G,G;D	G,G;C(H)(G),G;R	I,G;AZ	a3;A$-1,G;Q	a8;a3:AB	LO,E
C E,r0+16(FP)
Z(c)
a4:AH$0,F,a5;A$1,G;Q	a8;a5:D	G,F;A(H)(F),F;D	I,K;A(H)(K),K;t	F,K;AI	a9;z	a6;A$1,G;Q	a8;a6:J$8,G,G;D	G,G;C(H)(G),G;J$8,I,I;D	I,I;C(H)(I),I;R	G,I;AZ	a7;A$-1,G;Q	a8;a7:AB	LO,G;a8:A	G,E
C E,r0+16(FP)
Z(c)
a9:A$-1,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn33539(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),E;J$4,G,I;D	I,I;C(E)(I),H;D	G,F;C(E)(F),F;J$8,F,K;D	K,K;C(E)(K),K;J$4,F,M;D	M,M;AF(E)(M),M;AE$5,M,$27,P;R$0,M;v	LT,K,P,K;R	H,K;AI	a0;A$65535,S;Q	a3;a0:J$16,F,P;D	P,P;C(E)(P),P;AH$1,M,a1;J$6,F,S;Q	a2;a1:A	P,S;a2:J	H<<1,S,S;D	S,S;AA(E)(S),S;r$64512,S,X;A$55296,W;R	W,X;k	a3;J$8,G,G;D	G,G;C(E)(G),G;J$1,H,X;R	X,G;AU	a4;a3:r$63488,S,G;A$55296,F;R	F,G;A$-1,G;v	EQ,G,S,G;Q	a9;a4:R	H,K;AI	a5;A$65535,F;Q	a8;a5:AH$1,M,a6;J$6,F,P;a6:J	H<<1,P,G;D	G,F;AA(E)(F),F;r$63488,F,M;R	W,M;k	a8;AJ$10,F,a7;R	X,K;s	a8;J	X<<1,P,G;D	G,G;AA(E)(G),G;r$64512,G,K;A$56320,M;R	M,K;k	a8;J	F<<10,G,G;A$56613888,F;T	F,G,G;Q	a9;a7:R$0,H;AQ	a8;T$2,G,G;D	G,G;AA(E)(G),G;r$64512,G,K;R	W,K;k	a8;J	G<<10,F,G;A$56613888,K;T	K,G,F;a8:A	F,G;a9:R$65536,G;A$1,G;A$2,F;v	LO,G,F,G;J	H,G,G;C	G,(E)(I)
Z(c)

TEXT ·Fn3357(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),I;C	80(E),H;C	H,68a;T$16,H,F;C	F,76a;C	F,80(E);T$4,H,H;D	H,H;A	H,80a;C	f,(I)(H);A	f,G;A E,8a;C G,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),K
C	l0+8(FP),M
J$28,M,P;D	P,P;C(K)(P),G;J$24,M,P;D	P,P;Y(K)(P),P;A	·_consts+296(SB),S;C(K)(S),S;C	68a,X;T$12,X,W;D	W,W;C	S,(K)(W);C	76a,F;D	F,S;T$4,X,X;C	X,(K)(S);J$16,M,K;R$8,P;v	EQ,K,f,I;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;AD$1,E;s	a3;A	32(K),I;A	80a,H;C(I)(H),H;D	H,H;C(I)(H),I;C	I,72a;T$16,I,G;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),F;C	72a,K;T$8,K,K;D	K,K;C(F)(K),K;U	K,a0;J$140,K,G;D	G,G;Y(F)(G),G;AE$4,G,$1,G
C	l1+12(FP),I
J$8,I,I;D	I,I;R$0,G;A$3,G;A$2,H;v	NE,G,H,G;C	G,(F)(I);A	E,K;Q	a3;a0:A	f,G;A$8684739,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:
Z(c)
a2:A	F,K;a3:C	68a,E;C	E,80(K)
Z(c)

TEXT ·Fn33582(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
q(E),AV;A	f,G;A$9393026,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn35679(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,ab;C	E,84a;A	E,G;A$8591141,I;A	f,H;A	F,E
C	l2+16(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35666(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,ab;C	E,80a;A	E,G
C	l0+8(FP),I
C	l2+16(FP),H
A	K,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn33583(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,ab;C	E,72a;AD$1,E;s	a0
C	l2+16(FP),M
Q	a1;a0:A	32(F),K
C	l2+16(FP),M
D	M,P;C(K)(P),S;R$0,S;AQ	a2;a1:A	F,E;C	84a,G;A$8588758,I;C	80a,H;A	M,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35666(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,ab;C	E,68a;A	E,G;C	72a,I
C	l1+12(FP),H
C	l2+16(FP),F
A	K,E;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35653(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;N	K,ab;A	E,F;C	68a,E;Q	a3;a2:A$2,I;C	I,(K)(P);C	80a,E;a3:A	E,G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn35641(SB)
A	m+0(FP),E
C	40(E),I;N	I,ab;A	32(E),K
C	l1+12(FP),G
N	G,a4;A$-1,M;Q	a5;a4:J$88,G,M;D	M,M;C(K)(M),M;D	M,M;A	·_consts+1648(SB),P;J	M>>28,P,M;D	M,M;q(K)(M),M;a5:R$7,M;k	ac
C	l2+16(FP),I
N	I,a6;A$-1,K;Q	aa;a6:D	I,M;C(K)(M),P;R$0,P;AQ	a7;A$-1,K;Q	aa;a7:N	G,a8;A$1,P;C	P,(K)(M);A$-1,K;Q	aa;a8:J$88,G,P;D	P,P;C(K)(P),P;r$-268435456,P,S;A$1879048192,X;R	X,S;s	a9;A$17,P;C	P,(K)(M);A$-1,K;Q	aa;a9:Av$0,P,$28,K;aa:C	K,76a;C	84a,G;A	f,H;A	I,F;A$8588758,I;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35666(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,ab;C	E,64a;A	E,G;C	76a,I
C	l1+12(FP),H
C	l2+16(FP),F
A	K,E;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35653(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;N	K,ab;C	64a,G;A E,8a;C G,16a;O ·gcasmFwdFn35641(SB)
A	m+0(FP),I
C	40(I),I;U	I,ac;ab:A	f,E
C E,r0+24(FP)
Z(c)
ac:C	84a,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn33780(SB),$16-44
L
A m+0(FP),E
C l0+8(FP),G
l l1+16(FP),F0
C l2+24(FP),I
C l3+28(FP),H
C l4+32(FP),F
C l5+36(FP),K
A	32(E),M;J$80,G,P;D	P,P;C(M)(P),P;R$0,P;AQ	a0;J$84,G,S;D	S,S;C(M)(S),S;J$76,G,G;D	G,G;J	P<<3,S,S;C(M)(G),G;T$8,S,S;A	P,E;Q	a2;a0:A	f,E
C E,r0+40(FP)
Z(c)
a1:T$1,P,P;T$8,S,S;a2:D	S,X;l(M)(X),F1;R$2,G;s	a3;Aj	I,F2;Ay	F2,F1,F1;a3:N	G,a4;Aj	H,F2;Ay	F2,F1,F1;a4:AR	F0,F1;BMI	a5;R$0,F;AB	EQ,X;AR	F1,F0;AB	EQ,W;AG	W,X;k	a5;D	K,X;l	F1,(M)(X);R$1,P;AI	a1;A	f,P;a5:R	E,P;AB	NE,E
C E,r0+40(FP)
Z(c)

TEXT ·Fn33931(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;D	G,F;C(H)(F),F;T$4,F,F;D	F,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),F;D	I,K;C(H)(K),K;T$4,K,K;D	K,K;C(H)(K),K;J$4,K,K;D	K,K;C(H)(K),K;R	F,K;k	a5;J$16,G,F;D	F,F;C(H)(F),F;J$16,I,K;D	K,K;C(H)(K),K;R	F,K;k	a4;J$360,G,K;D	K,K;C(H)(K),K;J$360,I,M;D	M,M;C(H)(M),M;R	K,M;k	a3;J$368,G,K;D	K,K;C(H)(K),K;J$368,I,M;D	M,M;C(H)(M),M;R	K,M;k	a2;J$372,G,K;D	K,K;Y(H)(K),K;J$372,I,M;D	M,M;Y(H)(M),M;R	K,M;k	a1;R$0,F;AQ	a0;J$24,I,K;D	K,K;J$24,G,M;D	M,M;C(H)(K),K;C(H)(M),M;T$1,F,F;Q	ae;a0:A$1,E;Q	a6;a1:A	f,E;Q	a6;a2:A	f,E;Q	a6;a3:A	f,E;Q	a6;a4:A	f,E;Q	a6;a5:A	f,E;a6:N	E,a7;A	f,G;Q	ab;a7:J$472,G,F;D	F,F;Y(H)(F),F;J$472,I,K;D	K,K;Y(H)(K),K;R	F,K;s	a8;A	f,G;Q	ab;a8:N	F,ac;J$376,G,F;D	F,F;C(H)(F),F;J$392,G,K;D	K,K;C(H)(K),K;J$376,I,M;D	M,M;C(H)(M),M;J$392,I,P;D	P,P;C(H)(P),P;R	F,K;AB	EQ,S;R	M,P;AB	NE,X;R	X,S;k	a9;A	f,G;Q	ab;a9:R	F,K;s	ac;J$388,G,S;D	S,S;C(H)(S),S;J$388,I,X;D	X,X;C(H)(X),X;T	S,K,K;T	X,P,P;R	K,P;s	aa;A	f,G;Q	ab;aa:J$380,G,G;D	G,G;C(H)(G),G;J$380,I,I;D	I,I;C(H)(I),I;T	F,G,G;T	M,I,I;R	G,I;AB	EQ,G;ab:A	G,E
C E,r0+16(FP)
Z(c)
ac:J$380,G,F;D	F,F;C(H)(F),F;J$388,G,G;D	G,G;C(H)(G),G;J$380,I,K;D	K,K;C(H)(K),K;J$388,I,I;D	I,I;C(H)(I),I;T	G,F,G;T	I,K,I;R	G,I;AB	EQ,E
C E,r0+16(FP)
Z(c)
ad:J$8,M,M;J$8,K,K;T$1,F,F;ae:D	M,P;A(H)(P),P;D	K,S;A(H)(S),S;t	P,S;AB	EQ,P;k	af;N	F,ad;A	P,E;Q	a6;af:A	P,E;Q	a6

TEXT ·Fn34094(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),H;C	80(E),F;C	F,100a;T$144,F,K;C	K,80(E);T$60,F,K;D	K,K;A$2,M;AF	M,(H)(K);T$64,F,K;D	K,K;A$26254004,M;C	M,(H)(K);T$128,F,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;C	E,104a;A	32(H),K;J$8,E,M;D	M,M;C(K)(M),M;J$4,E,P;D	P,P;AF(K)(P),P;AE$5,P,$27,S;R$0,P;v	LT,M,S,M;N	M,a0;C	100a,M;T$132,M,P;D	P,P;A	P,112a;A$25891524,S;C	S,(K)(P);T$132,M,K;A	E,G;A$1,I;A$3,F;A	H,E;A	K,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35513(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;A	112a,M;C(K)(M),M;C	100a,P;T$136,P,S;D	S,S;C	M,(K)(S);A	E,H;a0:C	100a,K;T$64,K,F;C	F,108a;A	H,E
C	l1+12(FP),G
C	l2+16(FP),I
C	l3+20(FP),H
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn33970(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),G
C	108a,I;C	104a,H
C	l2+16(FP),F
C	l3+20(FP),K
C	l4+24(FP),M
A	f,P;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;C P,40a;O ·gcasmFwdFn34092(SB)
A	m+0(FP),E
C	40(E),S;N	S,a1;C	104a,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a1;C	108a,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:C	100a,E;C	E,80(I)
Z(c)

TEXT ·Fn34249(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
q(E),AV;A$32,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;U	E,a5;A	32(I),I
C	l0+8(FP),H
J$8,H,F;D	F,F;C(I)(F),F;D	F,F;C(I)(F),F;J$12,H,H;D	H,H;C(I)(H),H
C	l1+12(FP),K
J	K<<3,H,H;D	H,H;C(I)(H),H;A	H,K;AM	K->31,H,H;T	K->31,H,H;J	F,H,H
C	l2+16(FP),F
J	H,F,H
C	l4+24(FP),G
U	G,a0;J$4,G,F;D	F,F;C(I)(F),F;Q	a1;a0:A	f,F;a1:J$1,H,K;J$24,E,M;D	M,M;C	G,(I)(M);J$20,E,M;D	M,M
C	l3+20(FP),P
C	P,(I)(M);J$16,E,M;D	M,M;C	f,(I)(M);J$12,E,M;D	M,M;q	f,(I)(M);J$8,E,M;D	M,M;C	f,(I)(M);J$28,E,M;D	M,M;C	K,(I)(M);D	E,M;A$25895552,S;C	S,(I)(M);A$37,M;At	M,F,P,F;A$298634171,S;J	F,S,S;J$4,E,X;D	X,X;C	S,(I)(X);AD$1,H;s	a3;R$0,P;AQ	a2;C	E,60a;A	I,80a;C	H,68a;C	K,56a;C	F,64a;A	X,72a;T$32,P,E;A$32,G;U G,gcasmdivs360;AD$1,G;s gcasmdivs360;SDIVW G,E,E;B gcasmdivd360;gcasmdivs360:V(E,G),8a;O Hp273(SB);C 16a,E;gcasmdivd360:C	68a,I;A	80a,H
C	l3+20(FP),F
C	56a,K;A	f,G;Q	a7;a2:A	f,G;Q	a6;a3:A	f,G;Q	a6;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:
C E,r0+32(FP)
Z(c)
a6:At	F,G,M,G;A$1835437561,H;T	H,G,G;C	G,(I)(X);Q	a5;a7:D	K,M;Y(H)(M),M;A$37,P;At	P,M,G,G;J	E,K,K;J$1,K,K;J	I,F,M;J$1,M,M;R	K,M;AI	a7;C	60a,E;A	H,I;C	64a,F;A$37,M;A	72a,X;Q	a6

TEXT ·Fn34309(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	ab;a0:A	32(E),F;T$16,H,K;C	K,80(E);J$116,G,K;D	K,K;C(F)(K),M;D	M,P;C(F)(P),P;J$68,P,P;D	P,P;C(F)(P),F;u	56(E),(P,S);t	S,F;z	aa;J	F<<4,P,F;u(F),(F,y);A	Ty5(SB),P;t	P,F;k	a9
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,76a;A	K,80a;A(y),H;A	M,G;O(H)
A	m+0(FP),H
C	40(H),F;N	F,a4;N	E,a1;A	f,G;Q	a6;a1:A	32(H),F
C	l0+8(FP),K
J$112,K,M;D	M,M;C(F)(M),M;J$8,M,M;D	M,M;C(F)(M),M;N	M,a2;A$1,G;Q	a6;a2:J$120,K,M;D	M,M;C	76a,P;T$4,P,S;D	S,S;C(F)(M),I;C	f,(F)(M);C	f,(F)(S);A	80a,S;C(F)(S),G;D	G,S;C(F)(S),S;J$24,S,S;D	S,S;C(F)(S),F;u	56(H),(S,X);t	X,F;z	a8;J	F<<4,S,F;u(F),(E,y);A	Ty0(SB),F;t	F,E;k	a7;A	M,80a;A(y),F;T$4,P,K;A	H,E;A	K,H;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),H;A	80a,K;C(H)(K),G;U	G,a3;C	E,72a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn35801(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),H;C	72a,E
A	m+0(FP),F
A	80a,K;a3:C	E,(H)(K);A	F,E
C	l0+8(FP),G
C	l1+12(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn34303(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:AM$1,E,G;a6:C	76a,I;C	I,80(H);A	G,E
C E,r0+16(FP)
Z(c)
a7:A	F,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:AN$0;Q	ab

TEXT ·Fn34403(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),E;D	G,H;A$25897020,F;C	F,(E)(H);J$4,G,H;D	H,H;q	f,(E)(H);J$4,I,F;D	F,F;Y(E)(F),K;U	K,a2;R$1,K;s	a1;R$2,K;s	a0;O Hp5(SB);Q	a3;a0:A$2,K;q	K,(E)(H);J$28,I,H;D	H,H;C(E)(H),H;J$28,G,K;D	K,K;C	H,(E)(K);q	f,(E)(F);J$13,I,H;D	H,H;C(E)(H),H;J$13,G,F;D	F,F;C	H,(E)(F);J$5,I,H;D	H,H;A(E)(H),H;J$5,G,F;D	F,F;A	H,(E)(F);J$21,I,H;D	H,H;AA(E)(H),H;J$21,G,F;D	F,F;AF	H,(E)(F);J$17,I,H;D	H,H;C(E)(H),H;J$17,G,F;D	F,F;C	H,(E)(F);J$23,I,I;D	I,I;C(E)(I),I;J$23,G,G;D	G,G;C	I,(E)(G);Q	a2;a1:J$28,I,K;D	K,K;A(E)(K),K;J$28,G,M;D	M,M;A	K,(E)(M);J$20,I,K;D	K,K;A(E)(K),K;J$20,G,M;D	M,M;A	K,(E)(M);J$12,I,I;D	I,I;A(E)(I),I;J$12,G,G;D	G,G;A	I,(E)(G);A(E)(F),G;A	G,(E)(H);a2:
Z(c)
a3:Q	a3

TEXT ·Fn34490(SB),$96-32
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	96(E),S;T	S,P,S;R$65536,S;AP	a0;O Hp5(SB);Q	a7;a0:A	32(E),S;T$144,P,I;C	I,80(E);D	M,X;C(S)(X),W;R$0,W;AU	a4;U	K,a1;A$16,G;C	G,(S)(X);Q	a4;a1:
A	E,m+0(FP)
C	G,l0+8(FP)
C	F,l3+20(FP)
C	M,l5+28(FP)
C	P,76a;D	H,H;A(S)(H),H;T$72,P,F;D	F,F;A	H,(S)(F);D	I,F;A	H,(S)(F);T$64,P,G;C	G,84a;A E,8a;V(G,I),16a;O ·gcasmFwdFn35523(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),K;C	76a,M;T$132,M,P;D	P,P;A$2,S;AF	S,(K)(P);T$136,M,P;D	P,P;A$26254004,S;C	S,(K)(P)
C	l0+8(FP),G
D	G,P;C(K)(P),P;J$12,P,P;D	P,P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	a6;J	K<<4,P,K;u(K),(K,y);A	Ty7(SB),P;t	P,K;k	a5;A(y),K;T$136,M,H;C	H,80a;C	84a,I
C	l5+28(FP),F
O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;C	80a,G
C	l3+20(FP),I
A E,8a;V(G,I),16a;O ·gcasmFwdFn35547(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;C	80a,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a2;C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	I,E;C	76a,P;a4:C	P,80(E)
Z(c)
a5:A	K,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn34494(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;D	I,F;C(H)(F),K;R$0,K;AQ	a0;U	G,a2;D	G,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	a7;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a6;A(y),I;O(I)
A	m+0(FP),I
C	40(I),I;N	I,a1;A	f,E
C E,r0+16(FP)
Z(c)
a0:
C	G,l0+8(FP)
A	F,64a;A$44,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;N	E,a3;A	64a,F;A$7,K;C	K,(H)(F)
C	l0+8(FP),E
U	E,a2;D	E,F;C(H)(F),F;J$4,F,F;D	F,F;C(H)(F),H;u	56(I),(F,K);t	K,H;z	a5;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),G;t	G,H;k	a4;A(y),H;A	E,G;A	I,E;O(H)
A	m+0(FP),I
C	40(I),I;U	I,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	f,E
C E,r0+16(FP)
Z(c)
a3:J$8,E,G;D	G,G
C	l0+8(FP),I
C	I,(H)(G);D	E,G;C	I,(H)(G);J$20,E,G;D	G,G;C	I,(H)(G);J$12,E,G;D	G,G;q	f,(H)(G);J$4,E,G;D	G,G;A$25915012,F;C	F,(H)(G);J$28,E,G;D	G,G;C	I,(H)(G);J$16,E,G;D	G,G;A$25914872,K;C	K,(H)(G);J$36,E,G;D	G,G;C	I,(H)(G);J$24,E,G;D	G,G;A$25915152,I;C	I,(H)(G);J$40,E,G;D	G,G;A$1,I;q	I,(H)(G);J$32,E,G;D	G,G;C	F,(H)(G)
C E,r0+16(FP)
Z(c)
a4:A	H,E;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);AN$0

TEXT ·Fn34521(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$4,G,G;D	G,G;r$-1024,I,F;C(H)(G),G;A$55296,K;R	K,F;s	a8;J$32,G,F;D	F,F;C(H)(F),F;J$4,F,K;D	K,K;C(H)(K),K;A$65535,M;R	M,I;AI	a0;D	F,F;C(H)(F),F;AE$5,I,$27,M;r$134217726,M,M;J	F,M,F;D	F,F;AA(H)(F),F;r$63,I,I;J	F,I,I;Q	a7;a0:A$1114111,M;R	M,I;AI	a6;J$16,F,M;D	M,M;C(H)(M),M;R	M,I;Aa	a1;J$12,F,I;D	I,I;C(H)(I),I;T$2,I,I;Q	a7;a1:D	F,M;J$22,F,F;D	F,F;Y(H)(F),F;C(H)(M),M;U	F,a2;A$128,E;Q	a3;a2:A$2040,E;a3:AE$14,I,$18,F;J	F<<1,M,F;J	F,E,F;D	F,F;AA(H)(F),F;AE$8,I,$24,P;r$62,P,P;J	M,P,P;J	F<<1,P,F;D	F,F;AF(H)(F),F;AJ$31,F,a4;r$65535,F,F;AE$3,I,$29,P;r$62,P,P;J	M,P,M;J	F<<1,M,F;D	F,F;AA(H)(F),F;Q	a5;a4:AE$4,I,$5,P;r$32767,F,S;J	S<<1,M,M;AE$2,P,$30,P;r$6,P,P;AE$3,I,$29,S;r$48,S,X;J	M,X,M;J	M,P,M;D	M,P;AA(H)(P),P;r$14,S,S;J	M,S,M;J$2,M,M;D	M,M;AA(H)(M),M;J$2,S,S;C	S,S;r$31,S,S;AS	S,P,P;r$196608,P,P;AT	M,P,F;a5:r$15,I,M;J	F,M,I;Q	a7;a6:J$12,F,F;D	F,F;C(H)(F),F;T$1,F,I;a7:J	I<<1,K,I;D	I,I;AA(H)(I),I;Q	a9;a8:A$1,I;a9:r$65535,I,I;J$10,G,F;D	F,F;AA(H)(F),F;J$30,G,G;D	G,G;AA(H)(G),G;R	I,F;AB	HI,H;R	I,G;AB	LS,G;AT	H,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34553(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),E;J$32,I,M;D	M,M;C(E)(M),M;J$4,G,P;D	P,P;AF	M,(E)(P);J$36,I,M;D	M,M;C(E)(M),M;J$6,G,P;D	P,P;AF	M,(E)(P);J$72,I,M;D	M,M;C(E)(M),M;J$8,G,P;D	P,P;AF	M,(E)(P);J$40,I,M;D	M,M;C(E)(M),M;J$10,G,P;D	P,P;AF	M,(E)(P);J$56,I,M;D	M,M;C(E)(M),M;J$12,G,P;D	P,P;AF	M,(E)(P);J$44,I,M;D	M,M;C(E)(M),M;J$14,G,P;D	P,P;AF	M,(E)(P);J$60,I,M;D	M,M;C(E)(M),M;J$16,G,P;D	P,P;AF	M,(E)(P);J$64,I,M;D	M,M;C(E)(M),M;J$18,G,P;D	P,P;AF	M,(E)(P);J$68,I,M;D	M,M;C(E)(M),M;J$20,G,P;D	P,P;AF	M,(E)(P);J$48,I,M;D	M,M;C(E)(M),M;J$22,G,P;D	P,P;AF	M,(E)(P);J$32,G,M;D	M,M;C	H,(E)(M);J$36,G,H;D	H,H;C	F,(E)(H);J$40,G,H;D	H,H;C	K,(E)(H);J$80,I,H;D	H,H;AA(E)(H),H;J$26,G,F;D	F,F;AF	H,(E)(F);J$84,I,F;D	F,F;C(E)(F),F;J$28,G,K;D	K,K;AF	F,(E)(K);J$52,I,I;D	I,I;C(E)(I),I;J$30,G,F;D	F,F;AF	I,(E)(F);AE$3,H,$13,I;T$65,I,I;J$24,G,G;D	G,G;AF	I,(E)(G)
Z(c)

TEXT ·Fn34598(SB),$64-12
L
A m+0(FP),E
A	32(E),I;A	·_consts+1656(SB),H;C(I)(H),G;U	G,a0;D	G,H;Y(I)(H),H;U	H,a0;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),I;a0:A	·_consts+1664(SB),H;C	f,(I)(H);A	·_consts+1656(SB),H;C	f,(I)(H);A	·_consts+1672(SB),H;C(I)(H),G;U	G,a2;J$8,G,H;D	H,H;Y(I)(H),H;U	H,a1;C	G,52a;D	G,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;C	52a,G;a1:A E,8a;C G,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),I;a2:A	·_consts+1680(SB),H;C	f,(I)(H);A	·_consts+1672(SB),H;C	f,(I)(H);A	·_consts+1688(SB),H;C(I)(H),G;U	G,a5;A	·_consts+1696(SB),H;Y(I)(H),I;AH$0,I,a5;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:A	f,E
C E,r0+8(FP)
Z(c)
a4:A	32(I),G;A	·_consts+1696(SB),I;q	f,(G)(I);A	·_consts+1688(SB),I;C	f,(G)(I);a5:A$1,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn34605(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn35792(SB);A 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),X
C	l0+8(FP),W
J$8,W,d;D	d,d;C(X)(d),g;R	g,E;s	a1;C	E,(X)(d)
C	l2+16(FP),G
D	G,d;C(X)(d),d;J$8,d,d;D	d,d;C(X)(d),X;u	56(I),(d,g);t	g,X;z	a7;J	X<<4,d,X;u(X),(X,y);A	Ty3(SB),d;t	d,X;k	a6;A	E,80a;A(y),X
C	l3+20(FP),d
T	E,d,H;J$20,W,K;J$100,W,M;J$4,W,S;A	I,E
C	l1+12(FP),I
A$20,F;A	f,P;O(X)
A	m+0(FP),X
C	40(X),W;N	W,a3;A	32(X),H
C	l0+8(FP),F
D	F,K;C	E,(H)(K);R$0,E;AQ	a0;A	X,I;A	F,W;A	H,X;A	E,H;A	80a,E;Q	a2;a0:A	80a,H;C	H,I;A	X,E
C	l1+12(FP),G
A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn35793(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),X;A	80a,E
A	m+0(FP),I
C	l0+8(FP),W
a1:D	W,H;C(X)(H),H;R$0,H;AQ	a5;a2:J	H<<2,W,H;J$16,H,H;D	H,H;C(X)(H),H;J	E,H,H;C	H,H;A	I,E
C	l1+12(FP),G
A	H,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn35793(SB)
A	m+0(FP),H
C	40(H),F;U	F,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:A	32(H),X
C	l0+8(FP),G
D	G,I;C(X)(I),H;A	G,W;a5:T$1,H,G;J$12,W,I;D	I,I;C	G,(X)(I);J$16,W,I;D	I,I;C	G,(X)(I);A	H,E
C E,r0+24(FP)
Z(c)
a6:A	X,E;A	d,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);AN$0

TEXT ·Fn34618(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	aa;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),F;T$32,H,H;C	H,80(E);D	G,H;A	H,64a;A$25983800,K;C	K,(F)(H);J$612,G,K;D	K,K;C(F)(K),K;U	K,a1;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	a9;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	a8;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),F
C	l0+8(FP),G
A	64a,H;a1:J$620,G,K;D	K,K;C(F)(K),K;U	K,a2;D	K,M;C(F)(M),M;J$4,M,M;D	M,M;C(F)(M),F;u	56(E),(M,P);t	P,F;z	a7;J	F<<4,M,F;u(F),(F,y);A	Ty4(SB),M;t	M,F;k	a6;A(y),I;A	K,G;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),F
C	l0+8(FP),G
A	64a,H;a2:J$628,G,I;D	I,I;C(F)(I),I;U	I,a3;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4
C	l0+8(FP),G
a3:J$460,G,G;A E,8a;C G,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a4
C	l0+8(FP),I
J$308,I,G;A E,8a;C G,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a4
C	l0+8(FP),I
J$156,I,G;A E,8a;C G,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I;A	64a,H;A$25983124,F;C	F,(I)(H)
C	l0+8(FP),I
J$4,I,G;A E,8a;C G,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:C	80(I),G;J$32,G,G;C	G,80(I)
C	l0+8(FP),E
C E,r0+16(FP)
Z(c)
a6:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34866(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	ad;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	32(E),F;T$32,H,H;C	H,80(E);J$24,G,H;D	H,H;J$20,G,K;D	K,K;A	K,48a;C(F)(K),M;J$8,M,P;D	P,P;C(F)(H),S;C(F)(P),P;AH$31,P,a2;J$8,S,X;D	X,X;C(F)(X),X;R	P,X;AU	a1;J$12,G,X;D	X,X;C(F)(X),X;R	P,X;AP	a2;a1:D	M,P;C(F)(P),P;J$20,P,P;D	P,P;C(F)(P),F;u	56(E),(P,S);t	S,F;z	ac;J	F<<4,P,F;u(F),(F,y);A	Ty9(SB),P;t	P,F;k	ab;A	H,40a;A(y),H;A	M,G;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),F;A	40a,H;C(F)(H),S
C	l0+8(FP),G
C	l1+12(FP),I
A	48a,K;a2:D	S,H;C(F)(H),H;J$20,H,H;D	H,H;C(F)(H),H;u	56(E),(F,M);t	M,H;z	aa;J	H<<4,F,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	a9;A(y),H;A	S,G;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H;A	48a,F;C(H)(F),F;J$8,F,F;D	F,F
C	l1+12(FP),G
D	G,K;C(H)(K),M;J$76,M,M;D	M,M;C(H)(M),M;u	56(E),(P,S);C(H)(F),I;t	S,M;z	a8;J	M<<4,P,H;u(H),(H,y);A	Ty5(SB),F;t	F,H;k	a7;A	K,48a;A(y),H;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H
C	l0+8(FP),F
J$16,F,K;D	K,K;A	48a,M;C(H)(M),M;J$60,M,M;D	M,M;C(H)(M),M;u	56(E),(P,S);AA(H)(K),I;t	S,M;z	a6;J	M<<4,P,H;u(H),(H,y);A	Ty5(SB),G;t	G,H;k	a5;A(y),H
C	l1+12(FP),G
O(H)
A	m+0(FP),H
C	40(H),F;U	F,a4;a3:
Z(c)
a4:A	32(H),G
C	l0+8(FP),I
J$8,I,I;D	I,I;C	E,(G)(I);C	80(H),E;J$32,E,E;C	E,80(H)
Z(c)
a5:A	H,E;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn34867(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	af;a0:A	32(E),F;T$32,H,H;C	H,80(E);J$24,G,H;D	H,H;C(F)(H),H;D	H,K;C(F)(K),K;J$20,K,K;D	K,K;C(F)(K),F;u	56(E),(K,M);t	M,F;z	ae;J	F<<4,K,F;u(F),(F,y);A	Ty9(SB),K;t	K,F;k	ad
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A(y),F;A	H,G;O(F)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),H
C	l0+8(FP),F
J$20,F,K;D	K,K
C	l1+12(FP),G
D	G,M;C(H)(M),P;J$48,P,P;D	P,P;C(H)(P),P;u	56(E),(S,X);C(H)(K),H;t	X,P;z	ac;J	P<<4,S,P;u(P),(P,y);A	Ty6(SB),S;t	S,P;k	ab;A	K,48a;C	H,36a;A	M,40a;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),K;C	36a,M;R	M,E;Aa	a1
C	l0+8(FP),M
J$12,M,P;D	P,P;J$16,M,S;D	S,S;A	40a,X;C(K)(X),X;J$72,X,X;D	X,X;C(K)(X),X;u	56(I),(W,d);q(K)(P),P;C(K)(S),H;A	48a,S;C(K)(S),K;t	d,X;z	aa;J	X<<4,W,S;u(S),(E,y);A	Ty7(SB),G;t	G,E;k	a9;A(y),M;T$1,K,F;A	I,E
C	l1+12(FP),G
A	P,I;O(M)
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),G
C	l0+8(FP),I
J$8,I,I;D	I,I;C	E,(G)(I);Q	a4;a1:A	40a,H;C(K)(H),F;J$60,F,F;D	F,F;C(K)(F),F;u	56(I),(M,P);A	48a,S;C(K)(S),K;t	P,F;z	a8;J	F<<4,M,F;u(F),(E,y);A	Ty5(SB),G;t	G,E;k	a7;A(y),H;T$1,K,F;A	I,E
C	l1+12(FP),G
A	F,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),K
C	l0+8(FP),M
J$12,M,P;D	P,P;J$16,M,S;D	S,S;A	40a,X;C(K)(X),X;J$72,X,X;D	X,X;C(K)(X),X;u	56(E),(W,d);q(K)(P),I;C(K)(S),H;t	d,X;z	a6;J	X<<4,W,K;u(K),(K,y);A	Ty7(SB),G;t	G,K;k	a5;A(y),K
C	l1+12(FP),G
A	f,F;O(K)
A	m+0(FP),K
C	40(K),M;U	M,a3;a2:
Z(c)
a3:A	32(K),G
C	l0+8(FP),I
J$8,I,I;D	I,I;C	E,(G)(I);a4:C	80(K),E;J$32,E,E;C	E,80(K)
Z(c)
a5:A	K,E;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	P,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	F,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:AN$0;Q	af

TEXT ·Fn34882(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A$55295,H;R	H,G;AI	a0;AE$4,G,$28,H;r$268435454,H,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a0:A$65535,H;R	H,G;AI	a3;A$56320,H;R	H,G;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,G,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a3:A$1114111,H;R	H,G;AZ	a4;A$3796,G;Q	a5;a4:AE$10,G,$22,H;r$4194302,H,H;AE$4,G,$28,F;r$126,F,F;u	·_consts+1704(SB),(K,M);J	H,M,H;D	H,H;AA(I)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;a5:A	·_consts+1704(SB),H;J	G<<1,H,G;D	G,G;AA(I)(G),G;r$31,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34885(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A$55295,H;R	H,G;AI	a0;AE$4,G,$28,H;r$268435454,H,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a0:A$65535,H;R	H,G;AI	a3;A$56320,H;R	H,G;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,G,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a3:A$1114111,H;R	H,G;AZ	a4;A$3796,G;Q	a5;a4:AE$10,G,$22,H;r$4194302,H,H;AE$4,G,$28,F;r$126,F,F;u	·_consts+1704(SB),(K,M);J	H,M,H;D	H,H;AA(I)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;a5:A	·_consts+1704(SB),H;J	G<<1,H,G;D	G,G;AA(I)(G),G;AE$5,G,$3,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34886(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A$55295,H;R	H,G;AI	a0;AE$4,G,$28,H;r$268435454,H,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a0:A$65535,H;R	H,G;AI	a3;A$56320,H;R	H,G;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,G,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a3:A$1114111,H;R	H,G;AZ	a4;A$3796,G;Q	a5;a4:AE$10,G,$22,H;r$4194302,H,H;AE$4,G,$28,F;r$126,F,F;u	·_consts+1704(SB),(K,M);J	H,M,H;D	H,H;AA(I)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;a5:A	·_consts+1720(SB),H;J	G<<1,H,G;D	G,G;Y(I)(G),G;r$3,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34893(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),M;C	80(E),P;T$112,P,S;C	S,80(E);D	F,X;C(M)(X),M;R$0,M;AQ	a0;A	f,G;Q	a6;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	P,88a;C	S,100a;A	X,104a;A	G,I;A	f,H;A	f,F;A	f,K;A	S,G;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn34401(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a3;C	E,92a;A	E,G
C	l3+20(FP),I
A	M,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn34211(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;C	E,96a;A	H,E;C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a3;A	32(E),F;A	104a,K;C(F)(K),M;R$0,M;AQ	a1;C	88a,P;A	f,G;Q	a6;a1:C	96a,G;N	G,a2;A$7,G;C	G,(F)(K);C	88a,P;A	f,G;Q	a6;a2:
C	l1+12(FP),I
U	I,a5;A	F,112a;C	100a,G;A	f,I;A$112,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	88a,F;T$100,F,F;D	F,F;A$112,K;A	112a,M;C	K,(M)(F);C	100a,G;D	G,F;A$878368812,K;C	K,(M)(F)
C	l2+16(FP),F
A	F,H
A	m+0(FP),E
C	l1+12(FP),I
C	l3+20(FP),F
A E,8a;V(G,I),16a;A H,24a;C F,32a;O ·gcasmFwdFn35804(SB);C 40a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	96a,G;D	G,K;C(F)(K),K;J$32,K,K;D	K,K;C(F)(K),F;u	56(E),(K,M);t	M,F;z	a8;J	F<<4,K,F;u(F),(F,y);A	Ty8(SB),K;t	K,F;k	a7;A(y),F;C	100a,I
C	l3+20(FP),H
O(F)
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	f,E
C E,r0+24(FP)
Z(c)
a4:A	F,E;C	96a,G;a5:C	88a,P;a6:C	P,80(E);A	G,E
C E,r0+24(FP)
Z(c)
a7:A	F,E;A	K,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AN$0

TEXT ·Fn34915(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A$55295,H;R	H,G;AI	a0;AE$4,G,$28,H;r$268435454,H,H;A	·_consts+1728(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a0:A$65535,H;R	H,G;AI	a3;A$56320,H;R	H,G;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,G,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1728(SB),F;J	F,H,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;Q	a5;a3:A$1114111,H;R	H,G;AZ	a4;A$4756,G;Q	a5;a4:AE$10,G,$22,H;r$4194302,H,H;AE$4,G,$28,F;r$126,F,F;u	·_consts+1728(SB),(K,M);J	H,M,H;D	H,H;AA(I)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(I)(H),H;r$31,G,G;J	H<<2,G,G;a5:A	·_consts+1728(SB),H;J	G<<1,H,G;D	G,G;AA(I)(G),G;r$31,G,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn34962(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	F,68a;T$16,F,K;A	32(E),M;C	K,80(E);A$16383,K;R	K,I;AI	a1;D	G,K;C(M)(K),K;J$60,K,K;D	K,K;C(M)(K),K;u	56(E),(M,P);t	P,K;z	a8;J	K<<4,M,K;u(K),(K,y);A	Ty5(SB),M;t	M,K;k	a7;A(y),F;AT	H<<15,I,I;O(F)
A	m+0(FP),H
C	40(H),F;U	F,a6;Q	a4;a1:AE$16,I,$16,K;A$1073676288,P;R	P,I;AW	a2;T$2,F,P;D	P,P;AF	I,(M)(P);A$32767,I;A$3,P;Q	a3;a2:AT$16384,K,K;A$2,P;A	K,S;A	I,K;A	S,I;a3:T$4,F,S;D	S,S;AF	K,(M)(S);AT	H<<15,I,K;T$6,F,S;D	S,S;AF	K,(M)(S);T$6,F,I;A	P,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn34958(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	F,H;a6:C	68a,G;C	G,80(H)
C E,r0+24(FP)
Z(c)
a7:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn35147(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;D	F,F;C(K)(F),F;R$0,F;AU	a1;D	H,H;C(K)(H),F;U	F,a0;J$8,G,G;D	G,G;C(K)(G),G;D	G,H;A(K)(H),H;J$8,G,F;D	F,F;A(K)(F),F;J$16,G,M;D	M,M;A(K)(M),M;J$24,G,P;D	P,P;A(K)(P),P;J$32,G,S;D	S,S;A(K)(S),S;J$40,G,G;D	G,G;A(K)(G),G;J$34,I,X;D	X,X;A$1,W;q	W,(K)(X);J$300,I,X;D	X,X;A	G,(K)(X);J$292,I,G;D	G,G;A	S,(K)(G);J$284,I,G;D	G,G;A	P,(K)(G);J$276,I,G;D	G,G;A	M,(K)(G);J$268,I,G;D	G,G;A	F,(K)(G);J$260,I,G;D	G,G;A	H,(K)(G);J$8,I,G;D	G,G;J$260,I,H;C	H,(K)(G);Q	a2;a0:A$308,G;C	G,(K)(H);A	f,E
C E,r0+24(FP)
Z(c)
a1:A	f,I;a2:A	I,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35185(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A	·_consts+1744(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a6;A	·_consts+1752(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a5;A	·_consts+1760(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a4;A	·_consts+1768(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a3;A	·_consts+1776(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a2;A	·_consts+1784(SB),H;C(I)(H),H;T	H,G,H;R$128,H;AW	a1;A	·_consts+1792(SB),H;C(I)(H),H;T	H,G,H;R$128,H;z	a0;A$6,E
C E,r0+16(FP)
Z(c)
a0:A	·_consts+1800(SB),H;C(I)(H),I;T	I,G,G;R$128,G;A$7,G;A$-1,I;v	LO,G,I,E
C E,r0+16(FP)
Z(c)
a1:A$5,E
C E,r0+16(FP)
Z(c)
a2:A$4,E
C E,r0+16(FP)
Z(c)
a3:A$3,E
C E,r0+16(FP)
Z(c)
a4:A$2,E
C E,r0+16(FP)
Z(c)
a5:A$1,E
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn35202(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$160,G,H;D	H,H;J$164,G,F;D	F,F;C(I)(F),F;C(I)(H),H;R$0,F;AQ	a0;C	H,60a;J$12,H,K;Q	a7;a0:A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I
C	l0+8(FP),H
J$168,H,F;D	F,F;J$172,H,K;D	K,K;C(I)(K),K;C(I)(F),G;R$0,K;AQ	a2;C	G,52a;J$12,G,F;Q	a4;a1:
Z(c)
a2:A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),I;N	I,a1
Z(c)
a3:T$1,K,K;J$16,F,F;a4:D	F,M;Y(I)(M),M;AH$0,M,a5;C	F,64a;C	K,48a;T$8,F,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I;C	52a,G
C	l0+8(FP),H
C	64a,F;C	48a,K;a5:R$1,K;k	a3;Q	a2;a6:T$1,F,F;J$16,K,K;a7:D	K,M;Y(I)(M),M;AH$0,M,a8;C	K,68a;C	F,56a;T$8,K,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;N	I,a1;A	32(E),I
C	l0+8(FP),G
C	60a,H;C	56a,F;C	68a,K;a8:R$1,F;k	a6;Q	a0

TEXT ·Fn35219(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;D	G,H;C(I)(H),F;R$0,F;AU	a1;A	·_consts+1816(SB),F;C(I)(F),F;R$2,F;s	a0
A	E,m+0(FP)
C	G,l0+8(FP)
A	H,64a;A$28251372,G;A E,8a;C G,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;N	E,a2;A	32(I),I;A	64a,H;a0:A	·_consts+1824(SB),G;C(I)(G),G;R$0,G;AQ	a1;C	G,(I)(H);a1:A	·_consts+1808(SB),G;C(I)(G),E
C E,r0+16(FP)
Z(c)
a2:A	I,E;A$20633,G;A$20634,I;A	f,H
C	l0+8(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn35240(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;A	32(K),H;A	·_consts+1808(SB),F;C	E,(H)(F);A	64a,F;C(H)(F),M;R$0,M;AU	a3;J$20,E,F;D	F,F;A$22842,M;C	M,(H)(F);A	K,E;A$23,G;A$22841,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn34999(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),H;A	64a,I;C(H)(I),M;A	E,K;a3:A	·_consts+1824(SB),I;C	M,(H)(I);A	K,E;A$28251372,G;A E,8a;C G,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),I
C	40(I),H;U	H,a5;a4:A	f,E
C E,r0+16(FP)
Z(c)
a5:A	32(I),G;A	·_consts+1808(SB),I;C(G)(I),E
C E,r0+16(FP)
Z(c)

TEXT ·Fn35288(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;U	I,a0;U	G,a0;A	32(E),K;D	F,F;C(K)(F),K;R$0,K;AQ	a1;a0:U	H,a8;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),I;N	I,a2
Z(c)
a1:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	F,64a;A$16,G;A E,8a;C G,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;N	E,a5
C	l2+16(FP),E
U	E,a4;A	I,E
C	l1+12(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	32(I),H;a4:A	64a,E;A$7,G;C	G,(H)(E)
Z(c)
a5:J$12,E,G;D	G,G
C	l2+16(FP),I
q	I,(H)(G);D	E,G
C	l1+12(FP),I
C	I,(H)(G);J$4,E,G;D	G,G;C	f,(H)(G)
C	l0+8(FP),G
J$12,G,I;D	I,I;C(H)(I),F;N	F,a6;J$8,G,K;D	K,K;C	E,(H)(K);J$4,G,G;D	G,G;C	E,(H)(G);J$8,E,E;D	E,E;C	f,(H)(E);Q	a7;a6:J$8,G,G;J$8,E,K;D	K,K;D	G,G;C(H)(G),M;C	M,(H)(K);J$4,M,K;D	K,K;C	E,(H)(K);C	E,(H)(G);a7:J$1,F,E;C	E,(H)(I);a8:
Z(c)

TEXT ·Fn3535(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;D	I,K;Y(F)(K),K;U	K,a0;J$1,I,M;A$8891405,I;A$6,H;Q	aa;a0:A$8891405,I;A	f,H;a1:D	I,K;Y(F)(K),K;R	K,H;k	a8
A	E,m+0(FP)
D	G,K;A	K,80a;C(F)(K),M;N	M,a2;A$1,S;Q	a3;a2:J$16,M,P;D	P,P;C(F)(P),P;J$1,P,S;J$4,G,X;D	X,X;C(F)(X),X;R	S,X;AI	a4;a3:
C	G,l0+8(FP)
C	S,76a;A	S,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13743(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F;A	80a,K;C(F)(K),M;J$16,M,X;D	X,X;C(F)(X),P
C	l0+8(FP),G
C	76a,S;a4:J	P,M,M;J$20,M,M;D	M,M;A$95,P;q	P,(F)(M);C(F)(K),M;J$16,M,P;D	P,P;C	S,(F)(P);J$1,S,I;J$4,G,P;D	P,P;C(F)(P),P;R	I,P;AI	a7;C	I,72a;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13743(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a6;a5:
Z(c)
a6:A	32(F),F;A	80a,E;C(F)(E),M;J$16,M,G;D	G,G;C(F)(G),S;C	72a,I;A	E,K;a7:J	M,S,E;J$20,E,E;D	E,E;A$120,G;q	G,(F)(E);C(F)(K),E;J$16,E,E;D	E,E;C	I,(F)(E);a8:
Z(c)
a9:J$1,M,M;T$1,H,H;A	P,I;aa:D	I,P;Y(F)(P),P;R	P,K;k	ad;U	P,ac;U	H,ab;D	M,K;Y(F)(K),K;J$1,I,P;N	K,a9;A	f,K;Q	ae;ab:A	I,P;Q	ae;ac:A	I,P;Q	ae;ad:A	I,P;ae:A	P,I;A	K,H;Q	a1

TEXT ·Fn35360(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;A$28251444,G;A E,8a;C G,16a;O ·gcasmFwdFn37806(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;A	·_consts+1832(SB),H;C(I)(H),H;R$1,H;s	b9;a0:A	·_consts+1832(SB),H;C(I)(H),F;N	F,aj;A$1,F;C	F,(I)(H);A	·_consts+1840(SB),H;C(I)(H),H;AG$15,H;k	a1;A	f,F;A	f,G;Q	a6;a1:A	·_consts+1848(SB),F;C(I)(F),F;A$28255056,K;R	K,F;s	a2;C	H,72a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),I;C	72a,H;a2:u	·_consts+1856(SB),(F,K);C(I)(F),F;C(I)(K),K;r$1073741823,K,M;R	M,F;k	a8;r$3,H,F;R$1,F;k	a3;A	·_consts+1872(SB),F;C(I)(F),M;N	M,a7;a3:AH$7,H,a4;A	·_consts+1920(SB),F;A$28251460,M;C	M,(I)(F);a4:AS$29,H,F;r	K<<1,F,F;Av$31,F,$1,F;u	·_consts+1904(SB),(K,M);C(I)(K),K;C(I)(M),M;D	K,P;C	M,(I)(P);r$2147483647,F,F;A$28255128,P;R	P,M;k	a5;AG$15,H;A$28255056,G;Q	a6;a5:T$4,M,M;D	M,M;C	K,(I)(M);AG$15,H;A$28255056,G;a6:A	·_consts+1864(SB),K;C	F,(I)(K);s	a8;AH$7,H,a8;J$80,G,H;D	H,H;C	f,(I)(H);Q	a8;a7:T$1,M,H;C	H,(I)(F);a8:
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn35366(SB)
A	m+0(FP),E
C	40(E),I;N	I,ai;A$28251444,G;A E,8a;C G,16a;O ·gcasmFwdFn37806(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;A	·_consts+1832(SB),H;A$-1,F;C	F,(I)(H);A	·_consts+1840(SB),H;C(I)(H),H;AG$15,H;k	a9;A	f,F;A	f,G;Q	ae;a9:A	·_consts+1848(SB),F;C(I)(F),F;A$28255056,K;R	K,F;s	aa;C	H,68a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),I;C	68a,H;aa:u	·_consts+1856(SB),(F,K);C(I)(F),F;C(I)(K),K;r$1073741823,K,M;R	M,F;k	ag;r$3,H,F;R$1,F;k	ab;A	·_consts+1872(SB),F;C(I)(F),M;N	M,af;ab:AH$7,H,ac;A	·_consts+1920(SB),F;A$28251460,M;C	M,(I)(F);ac:AS$29,H,F;r	K<<1,F,F;Av$31,F,$1,F;u	·_consts+1904(SB),(K,M);C(I)(K),K;C(I)(M),M;D	K,P;C	M,(I)(P);r$2147483647,F,F;A$28255128,P;R	P,M;k	ad;AG$15,H;A$28255056,G;Q	ae;ad:T$4,M,M;D	M,M;C	K,(I)(M);AG$15,H;A$28255056,G;ae:A	·_consts+1864(SB),K;C	F,(I)(K);s	ag;AH$7,H,ag;J$80,G,H;D	H,H;C	f,(I)(H);Q	ag;af:T$1,M,H;C	H,(I)(F);ag:A	·_consts+1880(SB),H;C(I)(H),H;N	H,ah;C	80(E),H;C	H,76a;T$16,H,F;C	F,80(E);A	·_consts+1928(SB),F;T$4,H,K;D	K,K;A	K,80a;C(I)(F),M;R$0,M;A$1,P;v	NE,M,P,S;C	S,(I)(F);C	f,(I)(K);U	M,av;A	·_consts+1928(SB),F;C(I)(F),M;R$1,M;A$2,P;v	EQ,P,M,M;C	M,(I)(F);Q	au;ah:A	·_consts+1888(SB),E;C(I)(E),E;U	E,as;A	·_consts+1896(SB),E;C(I)(E),G;J$1,G,G;C	G,(I)(E);Q	as;ai:
Z(c)
aj:A	·_consts+1840(SB),G;C(I)(G),G;AG$15,G;k	ak;A	f,E;A	f,H;Q	ap;ak:A	·_consts+1848(SB),H;C(I)(H),H;A$28255056,F;R	F,H;s	al;C	G,60a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),G
A	32(G),I;C	60a,G;al:u	·_consts+1856(SB),(E,H);C(I)(E),E;C(I)(H),H;r$1073741823,H,F;R	F,E;k	ar;r$3,G,E;R$1,E;k	am;A	·_consts+1872(SB),E;C(I)(E),F;N	F,aq;am:AH$7,G,an;A	·_consts+1920(SB),E;A$28251460,F;C	F,(I)(E);an:AS$29,G,E;r	H<<1,E,E;Av$31,E,$1,E;u	·_consts+1904(SB),(H,F);C(I)(H),H;C(I)(F),F;D	H,K;C	F,(I)(K);r$2147483647,E,E;A$28255128,K;R	K,F;k	ao;AG$15,G;A$28255056,H;Q	ap;ao:T$4,F,F;D	F,F;C	H,(I)(F);AG$15,G;A$28255056,H;ap:A	·_consts+1864(SB),F;C	E,(I)(F);s	ar;AH$7,G,ar;J$80,H,E;D	E,E;C	f,(I)(E);Q	ar;aq:T$1,F,G;C	G,(I)(E);ar:
Z(c)
as:
Z(c)
at:A$2,P;au:A$28251500,G;A	P,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37801(SB)
A	m+0(FP),E
A	32(E),H;A	·_consts+1928(SB),F;C(H)(F),K;R$0,K;A$2,I;v	NE,K,I,M;C	M,(H)(F);N	K,at;A	80a,K;A$1,P;A	H,I;C	76a,H;av:A	·_consts+1936(SB),F;C(I)(F),F;U	F,aw;A	f,G;A$-1,M;Q	b5;aw:A	f,G;A	f,M;ax:U	M,az;J$4,F,M;D	M,M;C(I)(M),P;U	P,ay;D	P,P;C	f,(I)(P);ay:C	f,(I)(M);Q	b0;az:A	·_consts+1944(SB),M;C	f,(I)(M);b0:A	·_consts+1936(SB),M;C	F,(I)(M);A	·_consts+1928(SB),F;C	f,(I)(F);C(I)(K),F;U	F,b1;C	G,64a;Q	b4;b1:U	G,b2;J$12,G,G;D	G,G;C	f,(I)(G);b2:C	H,80(E);Q	as;b3:C	76a,H;A	K,F;b4:T$4,H,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37801(SB)
A	m+0(FP),E
A	32(E),H;A	80a,F;C(H)(F),K;N	K,b3;C	64a,G;A	H,I;C	76a,H;Q	b1;b5:J$8,F,S;D	S,S;C(I)(S),X;R$0,X;v	NE,X,P,W;C	W,(I)(S);U	X,b6;J$16,F,S;D	S,S;T$4,H,X;C	X,(I)(S);C(I)(K),S;J$1,S,S;C	S,(I)(K);Q	b7;b6:T$1,M,M;R$0,G;v	NE,G,F,G;b7:D	F,F;C(I)(F),F;R$0,F;AB	NE,S;U	M,b8;N	F,b5;A	S,M;Q	ax;b8:A	S,M;Q	ax;b9:A$28251468,G;A$28251444,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37805(SB);C 24a,E
A	m+0(FP),E
A	32(E),H;A	·_consts+1832(SB),F;C(H)(F),F;R$1,F;s	b9;A	H,I;Q	a0

TEXT ·Fn35362(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),F;D	G,K;C(F)(K),K;U	K,a0;J$12,G,K;D	K,K;C(F)(K),K;U	K,a0;J$12,G,K;D	K,M;C(F)(M),P;J$8,G,S;D	S,S;AT$-2147483648,P,P;C	P,(F)(M);C(F)(S),P;J$1,P,P;C	P,(F)(S);C(F)(M),P;AG$2147483647,P;s	a0
A	E,m+0(FP)
C	K,76a;A	M,80a;Q	a1;a0:
Z(c)
a1:C	80(E),S;T$16,S,X;C	X,80(E);A$-100,G;Q	a3;a2:J$2,G,G;a3:C(F)(M),X;R	X,P;k	a4;T$4,S,X;D	X,X;C	f,(F)(X);C(F)(M),W;R	W,P;k	a4;C	f,(F)(X);AD$2,G;k	a2;C(F)(M),X;R	X,P;k	a4;C	S,68a;C	P,72a;Q	a6;a4:C	S,80(E);C(F)(M),P;AG$2147483647,P;k	a1;Q	a0;a5:C	76a,K;A	I,P;a6:A	K,G;A	P,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn38010(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;A	80a,K;C(F)(K),M;C	72a,I;R	M,I;s	a5;C	76a,K;A	80a,M;C	68a,S;Q	a4

TEXT ·Fn35544(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C	80(E),M;T$16,M,P;A	32(E),S;C	P,80(E);AJ$31,K,aa;R$0,K;A$1,P;v	NE,F,P,P;U	P,a9;J$8,G,P;D	P,P;J$4,G,X;D	X,X;AF(S)(X),X;C(S)(P),P;AJ$31,X,a0;AE$5,X,$27,P;a0:R	P,I;AP	a1;A	I,W;Q	a2;a1:A	I,W;A	P,I;a2:AH$31,W,a3;A	f,I;a3:T	I,P,P;R	P,H;v	LT,H,P,P;R$0,H;v	GE,P,f,H;R	H,K;Aa	ac;J$16,G,P;D	P,P;C(S)(P),P;AH$1,X,a4;J$6,G,P;a4:J	I<<1,P,G;R$0,H;AQ	ac;AH$0,H,a7;D	G,I;AA(S)(I),I;R$127,I;AI	a5;AE$3,I,$29,P;r$8188,P,P;A	·_consts+1952(SB),X;J	P,X,P;D	P,P;C(S)(P),P;D	P,P;C	I,X;r$31,X,X;Ak	X,P,P;AJ$0,P,a6;a5:A	f,I;a6:D	F,P;q	I,(S)(P);J$2,G,G;J$1,F,I;T$1,H,P;Q	a8;a7:A	H,P;A	F,I;a8:R$1,H;s	ac;J$2,P,P;Q	ah;a9:A	f,G;Q	ab;aa:A	f,G;ab:C	M,80(E);A	G,E
C E,r0+32(FP)
Z(c)
ac:T$4,M,G;D	G,G;C	f,(S)(G);R$4,M;s	af;AJ$31,H,af;T$4,M,G;D	G,G;C(S)(G),I;R$0,I;AU	af;R	H,K;AQ	ad;J	F,H,I;D	I,I;q	f,(S)(I);C(S)(G),I;AD$124,I;k	af;A	f,I;Q	ae;ad:A$-124,I;A$15,F;v	EQ,I,F,I;ae:C	I,(S)(G);af:A	H,G;Q	ab;ag:J$4,G,G;J$2,I,I;ah:D	G,X;AA(S)(X),X;R$127,X;AI	ai;AE$3,X,$29,W;r$8188,W,W;A	·_consts+1952(SB),d;J	W,d,W;D	W,W;C(S)(W),W;D	W,W;C	X,d;r$31,d,d;Ak	d,W,W;AJ$0,W,aj;ai:A	f,X;aj:D	I,W;q	X,(S)(W);J$2,G,X;D	X,X;AA(S)(X),X;R$127,X;AI	ak;AE$3,X,$29,W;r$8188,W,W;A	·_consts+1952(SB),d;J	W,d,W;D	W,W;C(S)(W),W;D	W,W;C	X,d;r$31,d,d;Ak	d,W,W;AJ$0,W,al;ak:A	f,X;al:J$1,I,W;D	W,W;q	X,(S)(W);T$2,P,P;R$2,P;AU	ag;Q	ac

TEXT ·Fn35595(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),G;A$55295,H;R	H,I;AI	a0;AE$4,I,$28,H;r$268435454,H,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;Q	a5;a0:A$65535,H;R	H,I;AI	a3;A$56320,H;R	H,I;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,I,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;Q	a5;a3:A$1114111,H;R	H,I;AZ	a4;A$3796,I;Q	a5;a4:AE$10,I,$22,H;r$4194302,H,H;AE$4,I,$28,F;r$126,F,F;u	·_consts+1704(SB),(K,M);J	H,M,H;D	H,H;AA(G)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;a5:A	·_consts+1704(SB),H;J	I<<1,H,I;D	I,I;AA(G)(I),G;AE$11,G,$1,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35598(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),G;A$55295,H;R	H,I;AI	a0;AE$4,I,$28,H;r$268435454,H,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;Q	a5;a0:A$65535,H;R	H,I;AI	a3;A$56320,H;R	H,I;z	a1;A$640,E;Q	a2;a1:A	f,E;a2:AE$4,I,$28,H;r$268435454,H,H;J	H,E,H;A	·_consts+1704(SB),F;J	F,H,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;Q	a5;a3:A$1114111,H;R	H,I;AZ	a4;A$3796,I;Q	a5;a4:AE$10,I,$22,H;r$4194302,H,H;AE$4,I,$28,F;r$126,F,F;u	·_consts+1704(SB),(K,M);J	H,M,H;D	H,H;AA(G)(H),H;J	H<<1,F,H;J	H,K,H;D	H,H;AA(G)(H),H;r$31,I,I;J	H<<2,I,I;a5:A	·_consts+1704(SB),H;J	I<<1,H,I;D	I,I;AA(G)(I),G;AE$10,G,$1,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn35754(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	aq;a0:A	32(E),K;T$16,F,M;C	M,80(E);D	G,M;C(K)(M),M;J$20,M,M;D	M,M;C(K)(M),K;u	56(E),(M,P);t	P,K;z	ap;J	K<<4,M,K;u(K),(K,y);A	Ty0(SB),M;t	M,K;k	ao
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	F,76a;A(y),K;T$4,F,F;A	I,H;A	F,I;O(K)
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a1;A	f,E;Q	a7;a1:A	32(F),H
C	l1+12(FP),K
D	K,K;C(H)(K),M;R$0,M;AQ	a2;A	f,E;Q	a7;a2:C	E,64a;A	K,80a;C	76a,M;T$4,M,P;D	P,P;C(H)(P),H;AH$31,H,a3;A	E,G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),F
A	E,H;a3:C	H,72a
C	l0+8(FP),K
J$4,K,G;C	G,68a;J$1,H,I;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn35525(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;A	32(H),G;U	E,a5;C	72a,I;R$0,I;AQ	ae;r$7,I,F;N	F,a4;A	E,M;A	I,F;A	M,P;C	64a,K;Q	aa;a4:C	64a,K;A	E,M;Q	a9;a5:A	80a,I;A$7,F;C	F,(G)(I);A	H,F;A	f,E;Q	a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:C	76a,G;C	G,80(F)
C E,r0+16(FP)
Z(c)
a8:T$1,F,F;A	P,E;a9:D	K,P;Y(G)(P),P;D	E,S;AF	P,(G)(S);J$2,E,P;J$1,K,K;R$1,F;k	a8;r$-8,I,F;aa:R$8,I;z	ab;A	M,E;Q	ae;ab:J$8,F,F;Q	ad;ac:J$8,K,K;J$16,P,P;ad:D	K,S;Y(G)(S),S;D	P,X;AF	S,(G)(X);J$1,K,S;D	S,S;Y(G)(S),S;J$2,P,X;D	X,X;AF	S,(G)(X);J$2,K,S;D	S,S;Y(G)(S),S;J$4,P,X;D	X,X;AF	S,(G)(X);J$3,K,S;D	S,S;Y(G)(S),S;J$6,P,X;D	X,X;AF	S,(G)(X);J$4,K,S;D	S,S;Y(G)(S),S;J$8,P,X;D	X,X;AF	S,(G)(X);J$5,K,S;D	S,S;Y(G)(S),S;J$10,P,X;D	X,X;AF	S,(G)(X);J$6,K,S;D	S,S;Y(G)(S),S;J$12,P,X;D	X,X;AF	S,(G)(X);J$7,K,S;D	S,S;Y(G)(S),S;J$14,P,X;D	X,X;AF	S,(G)(X);T$8,F,F;R$8,F;AU	ac;A	M,E;ae:J	I<<1,E,F;D	F,F;AF	f,(G)(F);AD$1,I;Aa	ai
C	l0+8(FP),F
J$8,F,K;D	K,K;AA(G)(K),M;A	M,P;AH$4,P,ai;J$16,F,S;D	S,S;C(G)(S),S;r$2,M,X;R$0,X;A$29,X;v	NE,X,S,S;AD$1,I;k	ah;J$20,F,I;D	I,I;C(G)(I),I;AH$1,P,af;J$10,F,I;af:R$0,S;AQ	ag;A	I,E;Q	an;ag:A	I,E;Q	am;ah:R	S,I;v	LT,I,S,I;Q	aj;ai:A	H,F;C	68a,E;Q	a7;aj:R$1023,I;AU	ak;r$31,M,F;AT	I<<5,F,I;Q	al;ak:J$12,F,F;D	F,F;C	I,(G)(F);AT$-32,P,I;al:A$65519,F;r	F,I,I;AF	I,(G)(K);Q	ai;am:T	E,I,S;Av$1,S,$31,I;Q	aj;an:D	I,X;AA(G)(X),X;U	X,am;J$2,I,I;J	S<<1,E,X;R	I,X;AI	an;Q	am;ao:A	K,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);ap:O	Tbnd(SB);aq:AN$0;Q	aq

TEXT ·Fn3581(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),X;C	80(E),W;C	W,108a;T$48,W,M;C	M,80(E);T$8,W,d;D	d,d;A$4,g;C	g,(X)(d);T$24,W,d;D	d,d;C	g,(X)(d);T$40,W,d;D	d,d;C	g,(X)(d);T$16,W,d;D	d,d;T$32,W,g;D	g,g;D	M,n;D	G,w;D	F,AC;C	H,AL;C	I,AY;A	AC,(X)(d);A	AL,(X)(g);A	AY,(X)(n);C(X)(w),d;J$6,d,g;D	g,g;Y(X)(g),g;AH$2,g,a1
C	G,l0+8(FP)
C	M,116a;A	w,120a;A E,8a;O ·gcasmFwdFn11446(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a2;C	E,112a;A	32(G),F;A	F,128a;A	120a,K;C(F)(K),I;A$156,H;A	E,F;A	G,E;A	F,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	112a,F;J$8,F,K;D	K,K;A	128a,M;C(M)(K),K;J$4,K,P;D	P,P;Y(M)(P),P;AH$6,P,a0
A	m+0(FP),E
C	l0+8(FP),G
C	116a,M;A	128a,X;A	F,d;Q	a1;a0:D	K,W;C(M)(W),g;J$1,g,g;C	g,(M)(W)
A	m+0(FP),E
C	l0+8(FP),G
C	116a,M;A	128a,X;A	F,d;a1:J$12,G,W;D	W,W;C(X)(W),I;J$8,G,W;D	W,W;C(X)(W),H;A	d,G;A	f,F;A$3,K;A	f,P;A	f,S;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;V(P,S),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),X
C	40(X),W;U	W,a3;a2:A	f,E
C E,r0+24(FP)
Z(c)
a3:A	32(X),G;A	·_consts+304(SB),I;C(G)(I),G;C	108a,I;C	I,80(X);R$0,G;AB	EQ,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36000(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),K;A	·_consts+1960(SB),M;AA(K)(M),M;R$1,M;s	a0
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	f,G;A E,8a;C G,16a;O ·gcasmFwdFn35994(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),K;A	·_consts+1960(SB),M;AA(K)(M),M;R$1,M;k	a3
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
a0:N	G,a1;A	·_consts+1968(SB),E;C	I,(K)(E);A$27933216,E;Q	a2;a1:D	G,M;C(K)(M),P;J$48,P,S;D	S,S;AA(K)(S),S;R$2,S;k	a5;J$148,P,P;D	P,P;C	I,(K)(P);C(K)(M),M;J$48,M,P;D	P,P;AA(K)(P),P;R$2,P;k	a4;J$48,M,E;a2:J$104,E,E;D	E,E;C	H,(K)(E);a3:
Z(c)
a4:A$9560263,G;A$9122989,I;A$484,H;A$8713527,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a6;O Hp5(SB);Q	a8;a5:A$9560263,G;A$9122989,I;A$484,H;A$8713527,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a6;O Hp5(SB);Q	a7;a6:
Z(c)
a7:Q	a7;a8:Q	a8

TEXT ·Fn36026(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),M;C	M,100a;T$288,M,P;C	P,104a;C	P,80(E);T$260,M,G;C	G,116a;T$264,M,I;C	I,112a;A	f,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn17919(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a4;U	E,a0;Q	a1;a0:C	100a,E;C	E,80(M)
Z(c)
a1:C	100a,F;T$256,F,I;C	I,108a;A	E,G;A$256,H;A	M,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17924(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),M
C	l0+8(FP),G
D	G,P;Y(M)(P),P;N	P,a2;C	108a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37985(SB);C 24a,E
A	m+0(FP),E
A	32(E),M
C	l0+8(FP),G
a2:A	·_consts+1976(SB),P;C(M)(P),P;U	P,a3;C	100a,F;T$260,F,K;D	K,K;C(M)(K),K;T$284,F,P;D	P,P;C	K,(M)(P);T$264,F,K;D	K,K;C(M)(K),K;T$280,F,F;D	F,F;C	K,(M)(F);C	104a,H;D	H,F;C	108a,K;C	K,(M)(F);A$-1,G;A$9770216,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn36001(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;a3:C	116a,G;C	112a,I;A	f,H;A	f,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn17919(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a4;N	E,a1;Q	a0;a4:
Z(c)

TEXT ·Fn36034(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),F;C	F,72a;T$272,F,K;C	K,80a;C	K,80(E);T$256,F,G;C	G,84a;A	f,I;A$256,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17920(SB);C 16a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;N	E,a0;A	f,E;Q	a9;a0:C	E,76a;A	E,G;C	84a,I;A$256,H;A	F,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn17924(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),K;C	76a,M;A$167772294,P;R	P,M;k	a5
C	l0+8(FP),G
N	G,a1;A	f,M;Q	a3;a1:D	G,M;C(K)(M),M;U	M,a2;A	f,M;Q	a3;a2:J$1992,G,M;D	M,M;C(K)(M),M;a3:R$103,M;AI	a4;A	·_consts+1984(SB),P;J	M<<2,P,M;D	M,M;C(K)(M),M;Q	a6;a4:A$8646597,M;Q	a6;a5:A	f,M;a6:C	72a,P;T$260,P,S;D	S,S;T$264,P,X;D	X,X;T$268,P,P;D	P,P;C	80a,F;D	F,W;R$0,M;A$9560404,d;A$9844351,g;v	NE,d,g,d;C	d,(K)(S);v	NE,M,g,M;C	M,(K)(X);A$9560758,M;v	NE,M,g,M;C	M,(K)(P);C	84a,M;C	M,(K)(W)
C	l2+16(FP),G
C	l3+20(FP),I
A$8605786,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a8;a7:A	f,E
C E,r0+24(FP)
Z(c)
a8:A	K,F
C	l2+16(FP),E
a9:C	72a,G;C	G,80(F)
C E,r0+24(FP)
Z(c)

TEXT ·Fn36039(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;N	G,a0;A	f,K;Q	a2;a0:D	G,K;C(F)(K),K;U	K,a1;A	f,K;Q	a2;a1:J$952,G,K;D	K,K;C(F)(K),K;a2:A	F,80a;D	I,M;A	M,72a;J$4,I,P;D	P,P;C(F)(M),S;C(F)(P),P;R$0,H;AB	EQ,X;R	X,K;s	a6;N	G,a3;A	f,K;Q	a5;a3:D	G,K;C(F)(K),K;U	K,a4;A	f,K;Q	a5;a4:J$464,G,K;D	K,K;C(F)(K),K;R	S,K;v	HI,S,K,H;U	H,a5;C	K,68a;J$336,G,I;A	P,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);A	80a,F;C	68a,K;A	72a,M;a5:C	K,(F)(M);A	K,E
C E,r0+24(FP)
Z(c)
a6:N	G,a7;A	f,K;Q	a9;a7:D	G,K;C(F)(K),K;U	K,a8;A	f,K;Q	a9;a8:J$596,G,K;D	K,K;C(F)(K),K;R	S,K;v	HI,S,K,H;U	H,a9;C	K,64a;J$468,G,I;A	P,G;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);A	80a,F;C	64a,K;A	72a,M;a9:C	K,(F)(M);A	K,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36090(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a6
A	E,m+0(FP)
A	32(E),K;J$4,G,M;D	M,M;C(K)(M),M;U	M,a2
C	G,l0+8(FP)
C	I,l1+12(FP)
U	I,a1;A	·_consts+1992(SB),P;C(K)(P),P;U	P,a1;J$12,P,P;D	P,P;C(K)(P),K;U	K,a0;u	56(E),(H,F);t	F,K;z	ac;J	K<<4,H,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	ab;A(y),H;A	M,G;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),K
C	l0+8(FP),G
C	l1+12(FP),I
Q	a2;a0:A$9436563,G;A$9118406,I;A$157,H;A$8431971,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;O Hp5(SB);Q	aa;a1:A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),G
C	l1+12(FP),I
a2:U	I,a5;A	·_consts+1992(SB),M;C(K)(M),M;U	M,a5;J$12,M,M;D	M,M;C(K)(M),K;U	K,a3;u	56(E),(H,F);t	F,K;z	a9;J	K<<4,H,H;u(H),(H,y);A	Ty9(SB),F;t	F,H;k	a8;A(y),H;O(H)
A	m+0(FP),H
C	40(H),H;N	H,a4;Q	a6;a3:A$9436563,G;A$9118406,I;A$157,H;A$8431971,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;O Hp5(SB);Q	a7;a4:
Z(c)
a5:A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
Z(c)
a6:
Z(c)
a7:Q	a7;a8:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa;ab:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);AN$0

TEXT ·Fn36165(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;Aa	ap;T$32,F,F;C	F,80(E);R$0,I;AQ	ao
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A$56,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,120a
A	m+0(FP),I
A	32(I),H;U	E,a0;T$4,E,F;D	F,F;Y(H)(F),F;AG$3,F;s	a0;A	H,128a;A	E,G;A$56,H;A	I,E;A	f,I;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	120a,E
A	m+0(FP),I
A	128a,H;a0:
C	l1+12(FP),F
R$1,F;s	al;U	E,ak;C	80(I),H;C	96(I),K;T	K,H,K;R$65536,K;AP	a1;O Hp5(SB);Q	ax;a1:T$32,H,H;C	H,80(I);A	I,E;A$1,G;A$56,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn38024(SB);C 24a,E
C	l2+16(FP),H
J$4,H,F
A	m+0(FP),K
A	32(K),M
C	l1+12(FP),P
R$2,P;k	a3;N	E,a2
C	l0+8(FP),P
A	f,E;Q	a6;a2:D	E,I
C	l0+8(FP),P
C	P,(M)(I);D	F,I;C(M)(I),I;J$12,E,F;D	F,F;C	I,(M)(F);Q	a6;a3:N	E,a4
C	l0+8(FP),P
A	f,E;Q	a6;a4:C	F,72a;C	E,116a;T$2,P,I;J$8,H,H;A	K,E
C	l0+8(FP),G
A E,8a;V(G,I),16a;C H,24a;O ·Fn36165(SB);C 32a,E;U	E,a5
A	m+0(FP),I
A	32(I),M;C	116a,H;D	H,F
C	l0+8(FP),K
C	K,(M)(F);J$16,H,F;D	F,F;C	E,(M)(F);C	72a,F;D	F,F;C(M)(F),F;J$12,H,P;D	P,P;C	F,(M)(P);A	H,E
C	l2+16(FP),H
A	K,P;A	I,K;Q	a6;a5:
A	m+0(FP),E
C	116a,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	116a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),M
C	l2+16(FP),H
A	E,K
C	l0+8(FP),P
A	f,E;a6:C	80(K),I;J$32,I,F;C	F,80(K);N	E,aj;C	96(K),H;T	H,I,H;J$32,H,H;R$65536,H;Aa	ai;C	I,80(K);C	120a,G;D	G,I;C(M)(I),I;R$3,I;AQ	ae;R$5,I;AQ	aa;R$6,I;s	a8;R$8,I;AU	at;J$12,G,I;D	I,I;C(M)(I),I;U	I,a7;C	I,104a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	104a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),M;C	120a,G;A	E,K;a7:J$16,G,I;D	I,I;C(M)(I),I;N	I,av;Q	at;a8:J$12,G,I;D	I,I;C(M)(I),I;U	I,a9;C	I,80a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	80a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),M;C	120a,G;A	E,K;a9:J$32,G,I;D	I,I;C(M)(I),I;U	I,at;C	I,76a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),K
C	76a,I;Q	ah;aa:R$4,I;k	ab;J$12,G,I;D	I,I;C(M)(I),I;U	I,at;C	I,84a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),K
C	84a,I;Q	ah;ab:J$12,G,I;D	I,I;C(M)(I),I;U	I,ac;C	I,96a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	96a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),M;C	120a,G;A	E,K;ac:J$16,G,I;D	I,I;C(M)(I),I;R$3,I;k	at;J$20,G,I;D	I,I;C(M)(I),I;U	I,ad;C	I,92a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),M;C	120a,G;A	E,K;ad:J$24,G,I;D	I,I;C(M)(I),I;U	I,at;C	I,88a;A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),K
C	88a,I;Q	ah;ae:N	I,af;J$48,G,I;D	I,I;C(M)(I),I;U	I,at;J$12,G,I;D	I,I;C(M)(I),I;U	I,at;J$24,G,H;R	H,I;k	ah;Q	at;af:R$1,I;k	ag;J$48,G,I;D	I,I;C(M)(I),I;U	I,at;D	I,H;C(M)(H),H;U	H,ah;C	I,108a;A	K,E;A	H,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
C	108a,I;Q	ah;ag:R$3,I;k	at;J$40,G,I;D	I,I;C(M)(I),I;U	I,at;ah:A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	120a,G
A	m+0(FP),K
Q	at;ai:O Hp5(SB);Q	as;aj:C	120a,G;D	G,I;C	P,(M)(I);J$16,G,I;D	I,I;C	E,(M)(I);D	H,I;C(M)(I),I;J$12,G,H;D	H,H;C	I,(M)(H);Q	an;ak:A	f,G;Q	ar;al:N	E,am;A	f,G;Q	ar;am:D	E,G
C	l0+8(FP),F
C	F,(H)(G)
C	l2+16(FP),G
D	G,G;C(H)(G),G;J$12,E,F;D	F,F;C	G,(H)(F);A	E,G;A	I,K;an:A	K,I;Q	ar;ao:A	E,I;A	f,G;Q	ar;ap:O Hp5(SB);aq:AN$0;Q	aq;ar:C	80(I),H;J$32,H,H;C	H,80(I);A	G,E
C E,r0+24(FP)
Z(c)
as:Q	as;at:C	80(K),I;J$32,I,I;C	I,80(K);A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	f,G;Q	ar;au:
A	m+0(FP),K
A	32(K),M;C	120a,G;A	E,I;av:J$16,I,H;D	H,H;C(M)(H),H;C	H,112a;J$12,I,F;D	F,F;C(M)(F),F;U	F,aw;C	I,124a;C	F,100a;A	K,E;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn36136(SB)
A	m+0(FP),E
C	100a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	124a,I
A	m+0(FP),K
aw:A	K,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	112a,E;N	E,au;C	120a,G
A	m+0(FP),K
Q	at;ax:Q	ax

TEXT ·Fn36337(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a0;T$32,H,H;C	H,80(E);R	G,I;AZ	a2;A	f,H;A$-1,F;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a3:J$1,F,F;T$1,H,H;a4:J	H,I,M;R	M,G;z	a5;D	M,P;Y(K)(P),P;J$95,P,P;r$255,P,P;R$94,P;AW	a3;a5:A	·_consts+2000(SB),P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	aa;J	K<<4,P,K;u(K),(K,y);A	Ty6(SB),G;t	G,K;k	a9
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,48a;C	H,52a;C	M,44a;A(y),I;A	M,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a8;C	44a,G;J	G,E,H
C	l1+12(FP),F
R	H,F;AW	a6;C	48a,G;T	E,G,G;J$1,G,G;r$-2,G,G;J	E,G,G;J	G,F,G;C	52a,H;J	H,G,M;Q	a7;a6:A	G,M;a7:A	I,E;A	M,I;Q	a2;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	K,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);AN$0

TEXT ·Fn36408(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a0;T$32,H,H;C	H,80(E);R	G,I;AZ	a2;A	f,H;A$-1,F;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a3:J$1,F,F;T$1,H,H;a4:J	H,I,M;R	M,G;z	a5;D	M,P;Y(K)(P),P;J$95,P,P;r$255,P,P;R$94,P;AW	a3;a5:A	·_consts+2008(SB),P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	aa;J	K<<4,P,K;u(K),(K,y);A	Ty6(SB),G;t	G,K;k	a9
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,48a;C	H,52a;C	M,44a;A(y),I;A	M,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a8;C	44a,G;J	G,E,H
C	l1+12(FP),F
R	H,F;AW	a6;C	48a,G;T	E,G,G;J$1,G,G;r$-2,G,G;J	E,G,G;J	G,F,G;C	52a,H;J	H,G,M;Q	a7;a6:A	G,M;a7:A	I,E;A	M,I;Q	a2;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	K,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);AN$0

TEXT ·Fn36417(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;A	32(E),K;R$65536,F;Aa	a0;T$32,H,H;C	H,80(E);R	G,I;AZ	a2;A	f,H;A$-1,F;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E);A	I,E
C E,r0+16(FP)
Z(c)
a3:J$1,F,F;T$1,H,H;a4:J	H,I,M;R	M,G;z	a5;D	M,P;Y(K)(P),P;J$95,P,P;r$255,P,P;R$94,P;AW	a3;a5:A	·_consts+2016(SB),P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	aa;J	K<<4,P,K;u(K),(K,y);A	Ty6(SB),G;t	G,K;k	a9
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,48a;C	H,52a;C	M,44a;A(y),I;A	M,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a8;C	44a,G;J	G,E,H
C	l1+12(FP),F
R	H,F;AW	a6;C	48a,G;T	E,G,G;J$1,G,G;r$-2,G,G;J	E,G,G;J	G,F,G;C	52a,H;J	H,G,M;Q	a7;a6:A	G,M;a7:A	I,E;A	M,I;Q	a2;a8:A	f,E
C E,r0+16(FP)
Z(c)
a9:A	K,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);AN$0

TEXT ·Fn36590(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),I;C	I,80a;T$16,I,I;C	I,80(E);A$124,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,100a
A	m+0(FP),I
A	32(I),H;U	E,a0;T$4,E,F;D	F,F;Y(H)(F),F;AG$3,F;s	a0;A	H,104a;A	E,G;A$124,H;A	I,E;A	f,I;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	100a,E
A	m+0(FP),I
A	104a,H;a0:N	E,a1;A	I,H;A	f,E;C	80a,I;Q	aa;a1:J$4,E,F;D	F,F
C	l0+8(FP),K
C	K,(H)(F);J$16,E,F;D	F,F;A$137438953475,K;A	K,(H)(F);A	I,E
C	l2+16(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$1,E,G;C	G,88a
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,96a
A	m+0(FP),I
A	32(I),H;U	E,a2;C	76a,F;AD$1,F;s	a2;A	H,104a;A	E,G;C	88a,H;A	I,E
C	l2+16(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	96a,E
A	m+0(FP),I
A	104a,H;a2:C	100a,G;J$12,G,F;D	F,F;C	E,(H)(F);U	E,a9
C	l1+12(FP),H
N	H,a3;A	I,H;A	G,E;C	80a,I;Q	aa;a3:C	80a,F;T$4,F,F;A	I,E;A	H,G;A	F,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn36788(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,ab;AD$1,E;s	a8;N	E,a4;A	32(H),G;C	80a,I;T$4,I,F;D	F,F;C(G)(F),F;Q	a6;a4:A	H,E
C	l1+12(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$1,E,G;C	G,84a
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;U	E,a5;C	72a,F;AD$1,F;s	a5;C	E,92a;A	H,112a;A	E,G;C	84a,H;A	I,E
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	92a,E
A	m+0(FP),I
A	112a,H;a5:U	E,a7;A	E,F;A	H,G;A	I,H;C	80a,I;a6:C	100a,E;J$8,E,K;D	K,K;C	F,(G)(K);Q	aa;a7:A	I,H;a8:A	H,E;C	96a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	100a,G
A	m+0(FP),I
a9:A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	80a,I
A	m+0(FP),H
A	f,E;aa:C	I,80(H)
C E,r0+24(FP)
Z(c)
ab:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn36599(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;J$184,G,F;D	F,F;A	F,112a;Y(H)(F),K;N	K,a2;J$332,G,K;D	K,K;C(H)(K),K;AD$1,K;s	a2;J$256,G,K;D	K,K;C(H)(K),K;N	K,a2;J$820,G,F;D	F,F;A	F,104a;C(H)(F),H;C	H,72a;J$5,H,H;C	H,68a;A	G,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn36699(SB);C 24a,E;U	E,a0
A	m+0(FP),E
C	l0+8(FP),G
Q	a1;a0:
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),G
J$812,G,H;D	H,H;C(I)(H),H;A	104a,F;C(I)(F),F;J	F,H,H;D	H,H;A$88,F;q	F,(I)(H);J$828,G,H;D	H,H;C	68a,F;C	F,(I)(H);J$824,G,H;D	H,H;C	72a,F;J$1,F,F;C	F,(I)(H);a1:A E,8a;C G,16a;O ·gcasmFwdFn36709(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a9
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn36714(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),H
C	l0+8(FP),G
a2:J$275,G,F;D	F,F;q	f,(H)(F);A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn36594(SB)
A	m+0(FP),E
C	40(E),H;N	H,a9;A	32(E),I
C	l0+8(FP),G
J$276,G,H;D	H,H;C	f,(I)(H);J$264,G,H;D	H,H;C	f,(I)(H);J$256,G,H;D	H,H;A$1,F;A	F,(I)(H);J$212,G,H;D	H,H;C(I)(H),I;U	I,a3;A	H,104a;C	I,84a;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	84a,G;A	E,I
A	m+0(FP),E
A E,8a;V(G,I),16a;O ·gcasmFwdFn30705(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;C	f,(I)(H)
C	l0+8(FP),G
a3:A E,8a;C G,16a;O ·gcasmFwdFn36632(SB)
A	m+0(FP),E
C	40(E),I;N	I,a9;A	32(E),I
C	l0+8(FP),H
AD$884,H;s	a7;J$884,H,F;D	F,F;C(I)(F),K;A$26626304,M;R	M,K;s	a4;J$888,H,F;D	F,F;C	f,(I)(F);D	K,F;q	f,(I)(F);Q	a7;a4:A	F,104a;A$256,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;A	104a,F;C	E,(H)(F);N	E,a5;A$26626304,K;C	K,(H)(F);A	f,E;Q	a6;a5:D	E,F;q	f,(H)(F);A$256,E;a6:
C	l0+8(FP),F
J$888,F,K;D	K,K;C	f,(H)(K);J$892,F,K;D	K,K;C	E,(H)(K);A	I,E;A	H,I;A	F,H;a7:J$896,H,F;D	F,F;C	f,(I)(F);A	112a,F;Y(I)(F),K;N	K,a8;J$696,H,K;D	K,K;C(I)(K),G;U	G,a8;A	K,104a;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;C	f,(I)(H)
C	l0+8(FP),H
A	112a,F;a8:J$296,H,K;D	K,K;C(I)(K),M;U	M,aa;A	K,104a;Q	ah;a9:
Z(c)
aa:A	f,(I)(K);J$740,H,K;D	K,K;C(I)(K),K;N	K,af;ab:J$740,H,F;D	F,F;A	f,(I)(F);J$752,H,F;D	F,F;A	f,(I)(F);J$748,H,F;D	F,F;q	f,(I)(F);J$860,H,F;D	F,F;A$4096,K;C	K,(I)(F);J$628,H,F;D	F,F;C	f,(I)(F);J$660,H,F;D	F,F;A	F,104a;J$268,H,F;D	F,F;A	F,96a;J$768,H,H;D	H,H;A	H,88a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;q	f,(I)(H);A	96a,H;q	f,(I)(H);A	88a,H;C	f,(I)(H)
C	l0+8(FP),H
J$638,H,F;D	F,F;q	f,(I)(F);J$632,H,F;D	F,F;C	f,(I)(F);J$216,H,F;D	F,F;A	F,104a;J$640,H,H;D	H,H;A	H,96a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;q	f,(I)(H);A	96a,H;C	f,(I)(H);A	112a,H;Y(I)(H),H;N	H,ad
C	l0+8(FP),H
J$728,H,F;D	F,F;C	f,(I)(F);J$736,H,F;D	F,F;C(I)(F),G;U	G,ac;A	F,112a;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;A	112a,H;C	f,(I)(H)
C	l0+8(FP),H
ac:J$732,H,E;D	E,E;C	f,(I)(E);ad:
Z(c)
ae:A	G,K;af:D	K,H;C(I)(H),I;C	I,76a;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	76a,G;N	G,ae
C	l0+8(FP),H
Q	ab;ag:A	G,M;ah:J$12,M,H;D	H,H;C(I)(H),I;C	I,80a;A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	80a,G;N	G,ag
C	l0+8(FP),H
A	112a,F;A	104a,K;Q	aa

TEXT ·Fn36691(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C	80(E),I;C	I,96a;T$48,I,I;C	I,80(E);A E,8a;C G,16a;O ·gcasmFwdFn36688(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;AH$31,E,a0;C	96a,H;A$-1,G;Q	a6;a0:
C	l3+20(FP),E
AH$31,E,a1;A	I,E
C	l0+8(FP),G
A$8960555,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	F,I;C	96a,H;A$-1,G;Q	a6;a1:A	32(I),P;C	96a,S;T$16,S,X;D	X,X;C	f,(P)(X);T$24,S,X;D	X,X
C	l1+12(FP),W
C	W,(P)(X);T$32,S,X;D	X,X;A$4294967300,W;A	W,(P)(X);T$12,S,X;D	X,X
C	l2+16(FP),W
C	W,(P)(X);T$20,S,X;D	X,X;C	E,(P)(X)
C	l0+8(FP),G
J$768,G,X;D	X,X;C(P)(X),X;J$48,X,X;D	X,X;C(P)(X),P;T$40,S,H;T$36,S,F;T$32,S,K;A	I,E;A	P,I;A$2,M;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn36661(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a4;N	E,a2;A$7,I;Q	a3;a2:A	32(P),I;J$28,E,H;D	H,H;C(I)(H),I;a3:C	I,100a;A	E,G;A	P,E;A E,8a;C G,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),I
C	40(I),H;U	H,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:A	32(I),G;C	96a,H;T$40,H,F;D	F,F;C(G)(F),G;C	100a,F;R$1,F;A$-1,F;v	NE,F,G,G;a6:C	H,80(I);A	G,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn37022(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),F
A	32(E),F;A	F,112a;C	80(E),F;C	F,92a;T$240,F,G;C	G,84a;C	G,80(E);A	f,I;A$200,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	92a,F;T$12,F,K;D	K,K;A$7936,M;A	112a,P;AF	M,(P)(K);T$16,F,K;D	K,K;C	f,(P)(K)
A	l3+24(FP),E
U	E,a0;A	K,104a
C	l2+16(FP),M
A	f,G;A	f,I;Q	aa;a0:
A	m+0(FP),E
C	80(E),K;T$16,K,M;C	M,80(E);T$12,F,M;D	M,M;Y(P)(M),S;N	S,a4;A	M,104a;T$16,F,S;D	S,S;A	S,96a;C(P)(S),X;R$135,X;k	a1;T$11,F,X;D	X,X;Y(P)(X),X;AM$-128,X,X;Q	a3;a1:C	K,88a;R$136,X;k	a2;C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),I;A	96a,H;C	f,(I)(H);C	92a,F;A	f,X;a2:T$11,F,I;C	84a,G;A	X,H;A$1,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn36923(SB)
A	m+0(FP),E
A	32(E),P;C	88a,K;A$128,X;a3:T$1,K,M;D	M,M;q	X,(P)(M);T$1,K,I;C	84a,G;A$135,H;A$1,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn36923(SB)
A	m+0(FP),E
C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),P;A	104a,K;A$1,M;q	M,(P)(K);A	96a,K;C	f,(P)(K);C	92a,F;a4:
C	l1+12(FP),G
U	G,a5;T$16,F,K;D	K,K;A	K,104a;C(P)(K),M;A	f,I;Q	a7;a5:C	F,80(E);A	f,E
C E,r0+32(FP)
Z(c)
a6:A	S,G;C	92a,F;A	P,M;A	K,I;A	104a,K;a7:C	I,76a;R$136,M;k	a8;C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),I;A	104a,H;C	f,(I)(H)
C	l1+12(FP),G
C	76a,I;A	f,M;a8:A$136,K;T	M,K,K;T	I,G,P
C	l0+8(FP),S
J	I,S,I;R	K,P;v	HI,K,P,F;C	F,72a;C	84a,G;A	M,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn36924(SB)
A	m+0(FP),E
A	32(E),K;A	104a,M;C(K)(M),P;C	72a,S;J	P,S,P;C	P,(K)(M);C	76a,K;J	K,S,K
C	l1+12(FP),S
R	K,S;AI	a6;C	92a,F;Q	a5;a9:A	W,G;A	X,I;aa:R$136,G;k	ab;C	I,80a
A	m+0(FP),E
C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),P;A	104a,I;C	f,(P)(I)
A	l3+24(FP),E
C	80a,I;C	92a,F;A	104a,K
C	l2+16(FP),M
A	f,G;ab:A$136,S;T	G,S,X;T	I,E,W;J	I,M,d;R	X,W;AI	ac;A	W,X;ac:U	X,ah;r$3,X,W;R$4,X;AW	ad;A	f,H;Q	aj;ad:A	f,H;ae:J	G,H,g;J	F,g,g;T$240,g,g;J	d,H,d;Q	ag;af:T$1,W,W;J$1,g,g;J$1,d,d;ag:D	d,n;Y(P)(n),n;D	g,w;Y(P)(w),AC;AM	AC,n,n;q	n,(P)(w);R$1,W;k	af;ah:C(P)(K),W;J	W,X,W;C	W,(P)(K);J	I,X,X;R	X,E;AI	a9;Q	a0;ai:A	g,H;aj:J	F,G,g;J	H,g,g;T$240,g,n;D	n,n;Y(P)(n),w;J	d,H,AC;D	AC,AL;Y(P)(AL),AL;AM	w,AL,w;q	w,(P)(n);T$239,g,n;D	n,n;Y(P)(n),w;J$1,AC,AL;D	AL,AL;Y(P)(AL),AL;AM	w,AL,w;q	w,(P)(n);T$238,g,n;J$2,AC,w;D	w,w;Y(P)(w),w;D	n,n;Y(P)(n),AL;AM	AL,w,w;q	w,(P)(n);T$237,g,g;J$3,AC,n;D	n,n;Y(P)(n),n;D	g,g;Y(P)(g),w;AM	w,n,n;q	n,(P)(g);J$4,H,g;r$-4,X,n;R	g,n;k	ai;U	W,ah;A	g,H;Q	ae

TEXT ·Fn37029(SB),$48-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;A$2147483646,K;R	K,F;AI	a1;J	F,F,K;R	K,I;AZ	a1;A	32(E),E;U	F,a0;A	G,I;Q	a6;a0:A	f,I;Q	a4;a1:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn37036(SB)
A	m+0(FP),G
C	40(G),G;N	G,a2;O Hp5(SB);Q	a3;a2:
Z(c)
a3:Q	a3;a4:J	G,I,G;D	G,G;q	f,(E)(G)
Z(c)
a5:T$1,F,F;J$2,G,G;J$1,H,H;a6:D	H,M;Y(E)(M),M;A	M,P;r$15,M,M;J$1,G,S;D	S,S;D	P,X;AE$4,P,$28,P;A$65526,W;J	W,M,d;A$55552,g;r	d,g,d;J	M<<8,d,M;A$22272,d;J	d,M,M;AE$8,M,$24,M;q	M,(E)(S);J	W,P,M;AE$8,M,$24,M;A$217,P;r	P,M,M;J	X>>4,M,M;J$87,M,M;D	G,P;q	M,(E)(P);R$1,F;k	a5;A	I,G;A	K,I;Q	a4

TEXT ·Fn37037(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),E;T$4,E,E;D	E,E;C	G,(H)(E);U	I,a1;r$3,I,G;R$4,I;AW	a0;A	f,F;Q	a4;a0:A	f,I;Q	a3;a1:
Z(c)
a2:T$1,G,G;J$1,I,I;a3:C(H)(E),F;J	I,F,F;D	F,F;q	f,(H)(F);R$1,G;k	a2;Q	a1;a4:C(H)(E),K;J	K,F,K;D	K,K;q	f,(H)(K);C(H)(E),K;J	F,K,K;J$1,K,K;D	K,K;q	f,(H)(K);C(H)(E),K;J	F,K,K;J$2,K,K;D	K,K;q	f,(H)(K);C(H)(E),K;J	F,K,K;J$3,K,K;D	K,K;q	f,(H)(K);J$4,F,F;r$-4,I,K;R	F,K;k	a4;U	G,a1;A	F,I;Q	a3

TEXT ·Fn37081(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$4,G,F;D	F,F;C(H)(F),F;J$8,G,K;D	K,K;C(H)(K),K;R	F,K;AU	a1;A	·_consts+952(SB),F;C(H)(F),H;u	56(E),(F,M);t	M,H;z	a5;J	H<<4,F,H;u(H),(H,y);A	Ty5(SB),F;t	F,H;k	a4
A	E,m+0(FP)
C	I,l1+12(FP)
A(y),H;AS$2,K,F;J$64,F,I;O(H)
A	m+0(FP),H
C	40(H),F;N	F,a3;N	E,a0;A	f,G;Q	a2;a0:A	32(H),H;J$4,E,G;J$8,E,I;D	I,I;D	G,G;C(H)(G),K;J	K<<2,E,K;J$56,K,M;D	M,M;A	f,(H)(M);J$48,K,M;D	M,M;A	f,(H)(M);J$40,K,M;D	M,M;A	f,(H)(M);J$32,K,M;D	M,M;A	f,(H)(M);J$24,K,K;D	K,K;A	f,(H)(K);C(H)(I),K;J$10,K,K;C	K,(H)(I);C(H)(G),F
C	l1+12(FP),I
A	E,G;a1:J$4,G,K;D	K,K;J$1,F,M;C	M,(H)(K);J	F<<2,G,F;J$24,F,F;D	F,F;C	I,(H)(F);a2:A	G,E
C E,r0+16(FP)
Z(c)
a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);AN$0

TEXT ·Fn37258(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;A	32(E),M;R$65536,K;AP	a0;O Hp5(SB);Q	ae;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
T$32,F,F;C	F,80(E);R$1,I;k	a7;N	G,a1;A	f,K;Q	a5;a1:J$20,G,F;D	F,F;C(M)(F),K;R$0,K;AU	a2;A	f,K;Q	a5;a2:T$1,K,P;C	P,(M)(F);J$28,G,F;D	F,F;C(M)(F),F;R$1,K;s	a3;J	K<<2,F,K;T$8,K,K;D	K,K;C(M)(K),K;Q	a4;a3:A	f,K;a4:J$16,G,S;D	S,S;C	K,(M)(S);J	P<<2,F,F;D	F,F;C(M)(F),K;C	f,(M)(F);a5:C	K,68a;D	K,F;C(M)(F),F;T$1,F,F;C	F,P;r$31,P,P;A$399,S;Ak	P,S,P;R$8,F;AB	LS,S;r	P,S,P;AJ$0,P,a6;u	·_consts+2024(SB),(F,P);C(M)(P),P;u	56(E),(S,X);C(M)(F),F;t	X,P;z	ad;J	P<<4,S,M;u(M),(M,y);A	Ty8(SB),P;t	P,M;k	ac;A(y),K;A	F,G;A$9755685,I;A	f,H;O(K)
A	m+0(FP),E
C	40(E),F;N	F,a8;A	32(E),I
C	l0+8(FP),H
J$8,H,H;D	H,H;A$11,F;C	F,(I)(H);C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn16142(SB)
A	m+0(FP),I
C	40(I),H;N	H,a8;Q	ab;a6:A	·_consts+2040(SB),I;J	F<<2,I,I;D	I,I;C(M)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn16175(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;C	E,64a;A	I,E;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn16142(SB)
A	m+0(FP),E
C	40(E),I;N	I,a8
C	l0+8(FP),G
C	64a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn16145(SB)
A	m+0(FP),H
C	40(H),F;N	F,a8;A	H,I;Q	ab;a7:A$12,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),H
C	40(H),F;U	F,a9;a8:
Z(c)
a9:
C	l0+8(FP),E
N	E,aa;A	H,I;Q	ab;aa:A	32(H),G;J$8,E,E;D	E,E;A$12,I;C	I,(G)(E);A	H,I;ab:C	80(I),E;J$32,E,E;C	E,80(I)
Z(c)
ac:A	M,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn37381(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
q(E),AV;A$104,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;U	E,a2
A	m+0(FP),F
A	32(F),K
C	l0+8(FP),G
N	G,a0;J$32,E,G;D	G,G;A	f,(K)(G);J$20,E,G;D	G,G;A	f,(K)(G);J$16,E,G;D	G,G;A$-1,I;C	I,(K)(G);J$12,E,G;D	G,G;AF	f,(K)(G);J$8,E,G;D	G,G;A$656191,I;C	I,(K)(G);J$6,E,G;D	G,G;A$1,I;AF	I,(K)(G);J$4,E,G;D	G,G;q	f,(K)(G);J$40,E,G;D	G,G;A	f,(K)(G);J$48,E,G;D	G,G;A	f,(K)(G);J$56,E,G;D	G,G;A	f,(K)(G);J$64,E,G;D	G,G;AF	f,(K)(G);J$88,E,G;D	G,G;C	f,(K)(G);J$84,E,G;D	G,G;AF	f,(K)(G);J$80,E,G;D	G,G;C	f,(K)(G);J$72,E,G;D	G,G;A	f,(K)(G);J$68,E,G;D	G,G;A$-2118778880,I;C	I,(K)(G);Q	a1;a0:C	E,76a;A	K,80a;A	G,I;A$104,H;A	E,G;A	F,E;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,E;A	80a,K;a1:J$5,E,G;D	G,G;A$1,I;q	I,(K)(G);D	E,G;C	f,(K)(G);a2:
C E,r0+16(FP)
Z(c)

TEXT ·Fn37545(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	ad;a0:A	32(E),F;T$32,H,H;C	H,80(E);J$16,G,H;D	H,H;C(F)(H),H;U	H,a7
A	E,m+0(FP)
C	G,l0+8(FP)
D	G,H;A	H,64a;J$24,G,K;D	K,K;A	K,56a;C(F)(H),M;C(F)(K),P;U	P,a1;u	56(E),(F,S);t	S,P;z	ac;J	P<<4,F,F;u(F),(F,y);A	Ty9(SB),P;t	P,F;k	ab;A(y),H;A	M,G;O(H)
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),E;A	H,I;Q	a6;a1:U	I,a2;J$4,I,P;D	P,P;C(F)(P),P;N	P,a3;a2:A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),E;Q	a6;a3:J$8,I,S;D	S,S;u	56(E),(X,W);C(F)(S),F;t	W,P;z	aa;J	P<<4,X,P;u(P),(P,y);A	Ty9(SB),S;t	S,P;k	a9;A(y),H;A	F,G;A	M,I;O(H)
A	m+0(FP),H
C	40(H),F;U	F,a5;a4:
Z(c)
a5:A	32(H),E;A	H,I;a6:
C	l0+8(FP),G
J$16,G,H;J$8,G,F;D	F,F;A$-1,K;A	K,(E)(F);A	64a,F;A	f,(E)(F);D	H,H;A	f,(E)(H);A	56a,H;A	f,(E)(H);J$32,G,H;D	H,H;A	f,(E)(H);J$40,G,G;D	G,G;A	f,(E)(G);Q	a8;a7:A	E,I;a8:C	80(I),E;J$32,E,E;C	E,80(I)
Z(c)
a9:A	P,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn37553(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),E;J$60,G,I;D	I,I;C(E)(I),I;J$84,G,H;D	H,H;MVN	I,I;C(E)(H),F;U	F,a0;J$48,G,F;D	F,F;C(E)(F),F;A	f,K;Q	a5;a0:J$88,G,H;D	H,H;C(E)(H),F;U	F,a1;J$52,G,F;D	F,F;C(E)(F),F;A	f,K;Q	a3;a1:J$16,G,G;D	G,G;C(E)(G),H;T	I,H,I;C	I,(E)(G)
Z(c)
a2:J$4,F,F;a3:D	F,M;C(E)(M),P;T	I,P,S;J$1,K,K;R	S,P;v	HS,S,f,P;C	P,(E)(M);C(E)(H),M;R	K,M;AI	a2;Q	a1;a4:J$4,F,F;a5:D	F,M;C(E)(M),P;T	I,P,S;J$1,K,K;R	S,P;v	HS,S,f,P;C	P,(E)(M);C(E)(H),M;R	K,M;AI	a4;Q	a0

TEXT ·Fn37592(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$16,G,K;D	K,K;C(F)(K),M;A$23687,P;R	P,M;s	a0
C	I,l1+12(FP)
A	K,64a;A E,8a;V(G,I),16a;O ·Fn37545(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
A	64a,K;a0:A$23687,M;C	M,(F)(K);U	H,a3;D	G,K;C(F)(K),M;N	M,a1;A	K,64a;A$288,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn37541(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;A	32(H),G;A	64a,I;C	E,(G)(I);U	E,a2
C	l0+8(FP),I
J$24,I,H;D	H,H;A$23688,K;C	K,(G)(H);J$20,I,I;D	I,I;A$23689,H;C	H,(G)(I)
C	l2+16(FP),H
A	E,M;A	G,F;a1:J$264,M,G;D	G,G;C	f,(F)(G);J$256,M,G;D	G,G;C	f,(F)(G);J$248,M,G;D	G,G;C	f,(F)(G);J$240,M,G;D	G,G;C	f,(F)(G);J$232,M,G;D	G,G;C	H,(F)(G);J$280,M,G;D	G,G;A	f,(F)(G);J$4,M,G;D	G,G;C	H,(F)(G);D	M,G;C	f,(F)(G);A	f,E
C E,r0+24(FP)
Z(c)
a2:A$5,E
C E,r0+24(FP)
Z(c)
a3:A$11,E
C E,r0+24(FP)
Z(c)
a4:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn37637(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;D	G,K;C(F)(K),M;N	M,a0
C	G,l0+8(FP)
A	K,80a;A$312,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn37541(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a4;U	E,a6;A	32(H),F
C	l0+8(FP),K
J$24,K,K;D	K,K;A$23706,P;C	P,(F)(K);A	80a,K;C	E,(F)(K);J$8,E,K;D	K,K;A$-1,P;A	P,(F)(K);J$16,E,K;D	K,K;A	f,(F)(K);D	E,K;A	f,(F)(K);J$24,E,K;D	K,K;A	f,(F)(K);J$32,E,K;D	K,K;A	f,(F)(K);J$40,E,K;D	K,K;A	f,(F)(K)
C	l1+12(FP),I
C	l2+16(FP),H
A	E,M
A	m+0(FP),E
a0:J$12,H,K;D	K,K;C(F)(K),K;N	K,a1;A$8,E;Q	a5;a1:D	K,P;C(F)(P),P;U	P,a2;A$8,E;Q	a5;a2:J$4,K,K;D	K,K;C(F)(K),K;T$257,K,P;AD$256,P;z	a3;A$8,E;Q	a5;a3:C	M,76a;J$48,M,P;D	P,P;C	K,(F)(P);J$52,M,G;A	f,I;A$257,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
C	l2+16(FP),F
J$16,F,H
A	m+0(FP),E
C	76a,G
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37544(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	f,E
C E,r0+24(FP)
Z(c)
a5:
C E,r0+24(FP)
Z(c)
a6:A$5,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn3773(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
q(E),AV;U	G,a7;U	I,a6
A	E,m+0(FP)
C	G,l0+8(FP)
A	32(E),H;J$3,I,F;r$-4,F,F;C	F,56a;J$8,G,K;D	K,K;A	K,64a;C	F,(H)(K);A$1,G;A$20,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn4329(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a1;A	32(H),I;U	E,a5;C	E,60a;J$4,E,F;D	F,F;C	f,(I)(F);A	64a,F;C(I)(F),F;C	56a,K;MVN	K,M;J$8,E,P;D	P,P;R	M,F;v	LS,F,f,M;J	K,M,M;R	K,F;v	LO,M,F,G;C	G,(I)(P);A	H,E;A E,8a;C G,16a;O ·gcasmFwdFn4327(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;C	60a,G;D	G,F;C	E,(H)(F);U	E,a0
C	l0+8(FP),I
D	I,F;C	G,(H)(F);Q	a3;a0:A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn4330(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A	32(I),G
C	l0+8(FP),I
D	I,H;C	E,(G)(H);U	E,a4;A	G,H;A	E,G;a3:J$4,I,F;D	F,F;C	G,(H)(F);J$12,I,G;D	G,G;A$1,I;C	I,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a4:A$2,E
C E,r0+16(FP)
Z(c)
a5:
C	l0+8(FP),G
D	G,G;C	f,(I)(G);A$2,E
C E,r0+16(FP)
Z(c)
a6:A$9,E
C E,r0+16(FP)
Z(c)
a7:A$3,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn37764(SB),$96-8
L
A m+0(FP),E
C	80(E),F;C	F,68a;T$16,F,K;C	K,80(E);u	104(E),(K,M);A	56(K),K;T$4,F,I;T$8,F,H;A	E,G;A	M,E;O(K);AG$65535,E;k	a9
A	m+0(FP),E
A	32(E),I;C	68a,H;T$4,H,F;D	F,F;C(I)(F),F;U	F,a7;AD$1,F;s	a4;C	F,72a;T$8,H,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;N	E,a0
A	m+0(FP),E
Q	a4;a0:C	E,76a;C	72a,I;J$1,I,I;AT$4,I,H;Am$2,I,$32,F;R$65536,H;AW	a1;AE$30,I,$2,I;R$0,I;A$-1,I;v	NE,I,F,F;a1:C	F,80a
A	m+0(FP),E
A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,84a;N	E,a2
A	m+0(FP),G
Q	a3;a2:
A	m+0(FP),G
A	32(G),F;T$4,E,K;D	K,K;Y(F)(K),F;AG$3,F;s	a3;C	80a,I;U	I,a3;A	I,H;A	f,I;A	E,F;A	G,E;A	F,G;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	84a,E
A	m+0(FP),G
a3:N	E,a5;A	G,E;C	76a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
a4:A$70,G;A E,8a;C G,16a;O ·gcasmFwdFn37753(SB);O Hp5(SB);Q	ab;a5:u	104(G),(F,K);A	48(F),F;A	E,I;C	76a,H;A	K,E;O(F);AG$65535,E;s	a6
A	m+0(FP),E
C	76a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	84a,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);Q	a9;a6:
A	m+0(FP),G
A	32(G),I;A	G,E;C	68a,H;C	84a,G;Q	a8;a7:A$28254692,G;a8:A	·_consts+360(SB),F;C	G,(I)(F);C	H,80(E)
Z(c)
a9:
A	m+0(FP),E
A$71,G;A E,8a;C G,16a;O ·gcasmFwdFn37753(SB);O Hp5(SB);aa:AN$0;Q	aa;ab:Q	ab

TEXT ·Fn37772(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(E),M;C	M,108a;T$16,M,P;C	P,80(E);T$4,M,I;A$28254700,H;A$28254704,F;A$1,K;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),M
A	32(M),P;AD$1,E;k	a0;A	·_consts+168(SB),G;A$44,I;C	I,(P)(G);A$-1,H;Q	a3;a0:C	E,116a;A	·_consts+808(SB),I;C(P)(I),G;C	G,112a;C	80(M),I;C	I,104a;T$16,I,I;C	I,80(M);A	M,E;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),G
u	104(G),(I,H);A	232(I),I;C	104a,F;T$4,F,P;A	E,F
C	l1+12(FP),K
C	l2+16(FP),M
A	H,E;C	112a,H;A	I,S;C	116a,I;O(S)
A	m+0(FP),I
A	32(I),H;r$65535,E,F;U	F,a1;A	·_consts+168(SB),G;C	F,(H)(G);C	104a,G;A$-1,H;Q	a2;a1:C	104a,G;T$4,G,F;D	F,F;C(H)(F),H;a2:C	G,80(I);A	I,M;a3:C	108a,G;C	G,80(M);A	H,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn37792(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;A	·_consts+2048(SB),H;Y(I)(H),H;U	H,a0;A$-1,E;Q	a5;a0:A	·_consts+2056(SB),H;C(I)(H),F;N	F,a1;A$28254756,F;C	F,(I)(H);a1:A	·_consts+2064(SB),H;C(I)(H),H;R$32,H;k	a4
A	E,m+0(FP)
C	G,l0+8(FP)
A$260,G;A E,8a;C G,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;U	E,a2;T$4,E,F;D	F,F;Y(H)(F),F;AG$3,F;s	a2;C	E,76a;A	H,80a;A	E,G;A$260,H;A	I,E;A	f,I;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);C	76a,E;A	80a,H;a2:N	E,a3;A$-1,E;Q	a5;a3:A	·_consts+2056(SB),G;C(H)(G),G;D	E,K;C	G,(H)(K);A	·_consts+2056(SB),G;C	E,(H)(G)
C	l0+8(FP),G
A	H,I;A	f,H;A	E,F;a4:A	·_consts+2064(SB),K;J$1,H,M;C	M,(I)(K);J	H<<2,F,H;J$132,H,F;D	F,F;C	f,(I)(F);J$4,H,H;D	H,H;C	G,(I)(H);A	f,E;a5:
C E,r0+16(FP)
Z(c)

TEXT ·Fn37859(SB),$80-24
L
A m+0(FP),E
l l0+8(FP),F0
l	F0,G;A	G,64a;AE$52,G,$11,I;r$9223372036854775807,G,H;l	H,F1;R$1049,I;z	aa;R$1024,I;z	a9;R$997,I;AW	ab;AO	F0,F0,F2;l$(1.0),F3;AK	F2,F3,F4;FSQRTD	F4,F4;AK	F4,F3,F4;Ad	F4,F2,F2;AK	F2,F1,F1;l	F1,E;A$4601133429810003967,I;t	I,E;AU	a2;A$4616189618054758400,I;As	E,I;AW	a1;l$(-1.0),F2;AR	F2,F1;k	a0;l	·gcf64_fff0000000000000(SB),F1;Q	ab;a0:Ay	F1,F1,F2;l	f,F3;Ad	F3,F2,F1;Q	ab;a1:Ak$31,E,I;A$2034237440,H;R	H,I;AW	ab;A$4624424114038243328,I;As	E,I;z	a3;l	f,F2;l	f,F3;Q	a8;a2:A$9218868437227405311,I;t	I,E;AI	ab;a3:AK	F3,F1,F2;l	F2,E;Ak$32,E,I;A$614242,H;J	H,I,I;A$1129316351,H;R	H,I;AI	a6;A$1074790399,H;R	H,I;AZ	a4;Ay	F2,F1,F1;AK	F1,F3,F1;Q	a5;a4:l$(-1.0),F3;AK	F2,F3,F4;Ay	F4,F1,F1;a5:Ad	F2,F1,F1;Q	a7;a6:l	f,F1;a7:AE$20,I,$12,H;T$1023,H,H;r$4294967295,E,E;r$1048575,I,I;A$1072079006,F;J	I,F,I;Aj	H,F2;D	I,I;AT	I<<32,E,E;l	·gcf64_3dea39ef35793c76(SB),F3;AO	F2,F3,F3;AK	F3,F1,F3;l	E,F4;l$(-1.0),F5;AK	F4,F5,F1;a8:l	·gcf64_4000000000000000(SB),F4;AK	F1,F4,F4;Ad	F4,F1,F4;l$(0.5),F5;AO	F1,F5,F5;AO	F5,F1,F5;AO	F4,F4,F6;AO	F6,F6,F7;l	·gcf64_3fe62e42fee00000(SB),F8;AO	F8,F2,F2;l	·gcf64_3fc39a09d078c69f(SB),F8;AO	F7,F8,F8;l	·gcf64_3fcc71c51d8e78af(SB),F9;AK	F8,F9,F8;AO	F7,F8,F8;l	·gcf64_3fd999999997fa04(SB),F9;AK	F8,F9,F8;AO	F7,F8,F8;l	·gcf64_3fc2f112df3e5244(SB),F9;AO	F7,F9,F9;l	·gcf64_3fc7466496cb03de(SB),F10;AK	F9,F10,F9;AO	F7,F9,F9;l	·gcf64_3fd2492494229359(SB),F10;AK	F9,F10,F9;AO	F7,F9,F7;l	·gcf64_3fe5555555555593(SB),F9;AK	F7,F9,F7;AO	F6,F7,F6;AK	F6,F8,F6;AK	F6,F5,F6;AO	F4,F6,F4;AK	F4,F3,F3;Ay	F5,F3,F3;AK	F3,F1,F1;AK	F2,F1,F1;Q	ab;a9:AK	F1,F1,F2;AO	F0,F0,F3;l$(1.0),F4;AK	F3,F4,F3;FSQRTD	F3,F3;AK	F3,F1,F1;Ad	F1,F4,F1;AK	F2,F1,F0;A E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;A	64a,G;l	F0,F1;Q	ab;aa:l	F1,F0;A E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;l	·gcf64_3fe62e42fefa39ef(SB),F1;AK	F0,F1,F1;A	64a,G;ab:AH$63,G,ac;l	F1,E;AM$-9223372036854775808,E,E;l	E,F1;ac:l	F1,F0
l F0,r0+16(FP)
Z(c)

TEXT ·Fn37878(SB),$80-32
L
A m+0(FP),E
l l0+8(FP),F0
C l1+16(FP),G
C	80(E),I;C	96(E),H;T	H,I,H;A	32(E),F;R$65536,H;Aa	a8;T$32,I,H;C	H,80(E);l	F0,H;AE$52,H,$11,K;R$2047,K;s	a6;N	K,a5;AR$(0.0),F0;s	a4;C	96(E),H;T	H,I,H;T$32,H,H;l	·gcf64_43f0000000000000(SB),F1;AO	F0,F1,F2;R$65536,H;AP	a0;O Hp5(SB);Q	aa;a0:T$64,I,I;C	I,80(E);l	F2,I;AE$52,I,$11,H;R$2047,H;s	a3;U	H,a1;D	G,K;T$1022,H,H;C	H,(F)(K);r$-9218868437227405313,I,I;AT$4602678819172646912,I,I;l	I,F2;Q	a3;a1:AR$(0.0),F2;k	a2;D	G,I;C	f,(F)(I);Q	a3;a2:
A	E,m+0(FP)
C	G,l1+16(FP)
D	G,I;A	I,64a;AO	F2,F1,F0;A E,8a;l F0,16a;C G,24a;O ·Fn37878(SB);l 32a,F0
A	m+0(FP),I
A	32(I),F;A	64a,H;C(F)(H),K;T$64,K,K;C	K,(F)(H);A	I,E
C	l1+16(FP),G
l	F0,F2;a3:C	80(E),I;J$32,I,I;C	I,80(E);D	G,G;C(F)(G),I;T$64,I,I;C	I,(F)(G);Q	a7;a4:D	G,G;C	f,(F)(G);l	F0,F2;Q	a7;a5:D	G,G;T$1022,K,I;C	I,(F)(G);r$-9218868437227405313,H,G;AT$4602678819172646912,G,G;l	G,F0;a6:l	F0,F2;a7:C	80(E),G;J$32,G,G;C	G,80(E);l	F2,F0
l F0,r0+24(FP)
Z(c)
a8:O Hp5(SB);a9:AN$0;Q	a9;aa:Q	aa

TEXT ·Fn37889(SB),$16-24
L
A m+0(FP),E
l l0+8(FP),F0
l	F0,E;AE$52,E,$11,G;R$1074,G;AI	a3;R$1021,G;AZ	a2;r$9223372036854775807,E,G;l	G,F1;l	·gcf64_4330000000000000(SB),F2;AK	F1,F2,F2;l	·gcf64_c330000000000000(SB),F3;AK	F2,F3,F2;Ay	F1,F2,F2;l$(0.5),F3;AR	F2,F3;BPL	a0;AK	F1,F2,F1;l$(-1.0),F2;AK	F1,F2,F1;Q	a1;a0:AK	F1,F2,F1;l$(-0.5),F3;AR	F3,F2;AI	a1;l$(1.0),F2;AK	F1,F2,F1;a1:AH$63,E,a4;l	F1,E;AM$-9223372036854775808,E,E;l	E,F1;Q	a4;a2:l	f,F1;AO	F1,F0,F0
l F0,r0+16(FP)
Z(c)
a3:l	F0,F1;a4:l	F1,F0
l F0,r0+16(FP)
Z(c)

TEXT ·Fn37891(SB),$16-32
L
A m+0(FP),E
l l0+8(FP),F0
C l1+16(FP),G
R$1024,G;Aa	a1;l	·gcf64_7fe0000000000000(SB),F1;AO	F0,F1,F2;R$2047,G;z	a0;T$1023,G,E;Q	a4;a0:AO	F2,F1,F2;R$3069,G;A$3069,I;v	HS,I,G,G;T$2046,G,E;Q	a4;a1:AD$1023,G;AQ	a2;A	G,E;l	F0,F2;Q	a4;a2:l	·gcf64_0360000000000000(SB),F1;AO	F0,F1,F2;AD$1992,G;AZ	a3;J$969,G,E;Q	a4;a3:AO	F2,F1,F2;AD$2960,G;A$-2960,I;v	LS,I,G,G;J$1938,G,E;a4:J$1023,E,E;Am$52,E,$12,E;l	E,F1;AO	F1,F2,F0
l F0,r0+24(FP)
Z(c)

TEXT ·Fn37906(SB),$16-12
L
A m+0(FP),E
A	32(E),G;u	·_consts+2072(SB),(I,H);C(G)(I),I;C(G)(H),H;N	H,a0;D	I,I;C(G)(I),H;A$1103515245,F;Ar	F,H,H;A$12345,F;J	F,H,H;r$2147483647,H,E;C	E,(G)(I)
C E,r0+8(FP)
Z(c)
a0:u	·_consts+2088(SB),(F,K);C(G)(F),F;J	F<<2,I,M;D	M,M;C(G)(M),P;C(G)(K),K;J	K<<2,I,I;D	I,I;C(G)(I),I;J	I,P,I;C	I,(G)(M);J$1,K,K;A	·_consts+2096(SB),M;J$1,F,F;AE$1,I,$31,E;R	K,H;v	NE,K,f,I;C	I,(G)(M);A	·_consts+2088(SB),I;R	F,H;v	NE,F,f,H;C	H,(G)(I)
C E,r0+8(FP)
Z(c)

TEXT ·Fn37941(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	ac;a0:A	32(E),K;T$16,F,M;C	M,80(E);T$1,F,M;D	M,M;q	I,(K)(M);J$16,G,P;D	P,P;C(K)(P),S;N	S,a4;J$64,G,S;D	S,S;C(K)(S),X;T$1,X,W;AT	W,X,X;C	X,(K)(S);D	G,S;C(K)(S),X;AH$3,X,a1;AT$32,X,X;C	X,(K)(S);A$-1,H;Q	a2;a1:J$4,G,S;D	S,S;A	f,(K)(S);J$40,G,S;D	S,S;C(K)(S),S;J$24,G,X;D	X,X;C	S,(K)(X);J$20,G,X;D	X,X;C	S,(K)(X);J$44,G,X;D	X,X;C(K)(X),X;J	X,S,S;C	S,(K)(P);A	f,H;a2:U	H,a3;A$-1,S;Q	a9;a3:C(K)(P),S;a4:J$20,G,P;D	P,P;C(K)(P),X;R	X,S;s	a5;r$255,I,S;J$72,G,W;D	W,W;C(K)(W),W;R	S,W;k	a8;a5:J$32,G,P;D	P,P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	ab;J	K<<4,P,K;u(K),(K,y);A	Ty0(SB),P;t	P,K;k	aa
A	E,m+0(FP)
C	F,44a;A	M,48a;A(y),K;T$1,F,I;A$1,H;O(K)
A	m+0(FP),F
C	40(F),K;N	K,a7;R$1,E;s	a6;A	F,E;C	44a,F;A$-1,S;Q	a9;a6:A	32(F),G;A	48a,I;Y(G)(I),S;A	F,E;C	44a,F;Q	a9;a7:A	f,E
C E,r0+16(FP)
Z(c)
a8:J$1,X,G;C	G,(K)(P);D	X,G;q	I,(K)(G);a9:C	F,80(E);A	S,E
C E,r0+16(FP)
Z(c)
aa:A	K,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:AN$0;Q	ac

TEXT ·Fn4159(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$16,G,H;D	H,H;C(I)(H),F;N	F,a0;A	H,64a;A E,8a;O ·gcasmFwdFn3767(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),H;A	64a,F;C	E,(H)(F);A$256,I;A	E,H;A	G,E;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn3768(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;A	32(H),I
C	l0+8(FP),F
J$124,F,K;D	K,K;C	E,(I)(K);N	E,a5;J$120,F,K;D	K,K;C(I)(K),M;AT$1,M,M;C	M,(I)(K);A	H,E;A	F,G;a0:J$20,G,H;D	H,H;C(I)(H),F;N	F,a1;A	H,64a;A E,8a;O ·gcasmFwdFn3767(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),H;A	64a,F;C	E,(H)(F);A$256,I;A	E,H;A	G,E;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn3768(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a3;A	32(H),I
C	l0+8(FP),F
J$124,F,K;D	K,K;C	E,(I)(K);N	E,a5;J$120,F,K;D	K,K;C(I)(K),M;AT$2,M,M;C	M,(I)(K);A	H,E;A	F,G;a1:J$24,G,H;D	H,H;C(I)(H),F;N	F,a2;J$28,G,F;D	F,F;C(I)(F),F;C	F,(I)(H);J$120,G,H;D	H,H;C(I)(H),F;AT$4,F,F;C	F,(I)(H);a2:J$36,G,H;D	H,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn3761(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	32(I),G
C	l0+8(FP),I
J$32,I,I;D	I,I;C	E,(G)(I);R$0,E;A$2,G;v	EQ,G,f,E;a5:
C E,r0+16(FP)
Z(c)

TEXT ·Fn4276(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),E;J$16,G,G;D	G,G;C(E)(G),F;J$8,F,K;D	K,K;C(E)(K),K;N	K,a1;a0:
Z(c)
a1:D	F,M;C(E)(M),M;J	K<<2,M,K;T$4,K,K;D	K,K;C(E)(K),K;J$4,K,M;D	M,M;C(E)(M),M;T$113,M,P;R$30,P;AU	a2;R$113,M;s	a5;T$114,M,S;R$27,S;AZ	a0;R$29,P;AP	a5;Q	a4;a2:R$32,P;AU	a3;R$144,M;s	a0;R$145,M;s	a5;Q	a4;a3:R$40,P;AQ	a0;T$154,M,P;R$3,P;AZ	a5;a4:R$44,M;s	a5;R$53,M;k	a0;a5:R	M,I;k	a6;J$12,K,K;D	K,K;C(E)(K),K;R	K,H;s	a0;a6:J$8,F,F;D	F,F;C(E)(F),K;U	K,a7;T$1,K,K;C	K,(E)(F);a7:C(E)(G),F;J$8,F,K;D	K,K;C(E)(K),K;N	K,a1;Q	a0

TEXT ·Fn4476(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	P,96a;T$16,P,S;A	32(E),X;C	S,80(E);N	I,a1;A	·_consts+312(SB),I;C(X)(I),G;U	G,a0;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),X;A	I,E;C	96a,P;a0:A	·_consts+312(SB),G;A	f,(X)(G);A	f,G;Q	a8;a1:
C	M,l5+28(FP)
J$16,I,S;D	S,S;C(X)(S),S;J$20,I,G;T$4,P,H;T$8,P,F;A	S,I;A$1,K;A	f,M;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn4408(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a6;AD$1,E;k	a2;A	P,E;C	96a,P;A$-1,G;Q	a8;a2:A	32(P),I;C	96a,H;T$8,H,F;D	F,F;C(I)(F),F;N	F,a3;A	P,E;A	H,P;A$-1,G;Q	a8;a3:A	·_consts+312(SB),K;C(I)(K),G;U	G,a4;C	F,100a;A	P,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	96a,H;C	100a,F;A	E,P;a4:A	·_consts+320(SB),G;C	F,(I)(G);T$4,H,G;D	G,G;C(I)(G),G;A	·_consts+312(SB),F;C	G,(I)(F)
C	l5+28(FP),G
R$16,G;s	a5;A	P,E;A	H,P;A	f,G;Q	a8;a5:A	P,E;A E,8a;O ·gcasmFwdFn4395(SB)
A	m+0(FP),G
C	40(G),I;U	I,a7;a6:A	f,E
C E,r0+32(FP)
Z(c)
a7:A	G,E;C	96a,P;A	f,G;a8:C	P,80(E);A	G,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn4530(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	af;a0:
A	E,m+0(FP)
A	32(E),F;T$32,H,H;C	H,80(E);J$32,G,H;D	H,H;J$28,G,K;D	K,K;C(F)(K),M;C(F)(H),H;A	f,(F)(K);R$2,M;Aa	a4;J$24,G,K;D	K,K;J$16,G,P;D	P,P;C(F)(P),S;u	56(E),(X,W);C(F)(K),I;t	W,S;z	ae;J	S<<4,X,F;u(F),(F,y);A	Ty5(SB),S;t	S,F;k	ad
C	G,l0+8(FP)
C	H,36a;C	M,32a;A	K,48a;A	P,40a;A(y),F;AE$16,H,$8,G;O(F)
A	m+0(FP),H
C	40(H),F;C	32a,K;R$2,K;N	F,a6;AH$31,E,a1;A$-1,E;Q	a8;a1:A	32(H),F;k	a2;A	H,E
C	l0+8(FP),G
Q	a4;a2:A	40a,K;C(F)(K),K;u	56(H),(M,P);A	48a,S;C(F)(S),I;t	P,K;z	ac;J	K<<4,M,F;u(F),(E,y);A	Ty5(SB),G;t	G,E;k	ab;A(y),F;C	36a,K;AE$8,K,$8,G;A	H,E;O(F)
A	m+0(FP),H
C	40(H),F;N	F,a6;AH$31,E,a3;A$-1,E;Q	a8;a3:A	32(H),F;A	H,E
C	l0+8(FP),G
a4:J$20,G,H;D	H,H;C(F)(H),H;N	H,a5;A	E,H;A	f,E;Q	a8;a5:J$24,G,K;D	K,K;u	56(E),(M,P);C(F)(K),G;t	P,H;z	aa;J	H<<4,M,H;u(H),(H,y);A	Ty6(SB),F;t	F,H;k	a9;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;U	H,a7;a6:A	f,E
C E,r0+16(FP)
Z(c)
a7:A	I,H;A	f,E;a8:C	80(H),G;J$32,G,G;C	G,80(H)
C E,r0+16(FP)
Z(c)
a9:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	F,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn460(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;D	G,F;Y(H)(F),F;T$48,F,F;r$255,F,F;R$9,F;AI	a0;J$1,G,G;Q	a3;a0:A	f,E;a1:
C E,r0+16(FP)
Z(c)
a2:J$1,G,G;a3:D	G,F;Y(H)(F),K;A	K,M;U	M,a4;T$48,M,M;r$255,M,M;R$10,M;AW	a2;A$223,M;r	K,M,K;T$65,K,K;r$255,K,K;R$25,K;AZ	a4;A	f,E;Q	a1;a4:D	I,I;C	G,(H)(I);Y(H)(F),I;U	I,a5;J$1,G,G;Q	a7;a5:A$1,E;Q	a1;a6:J$1,G,G;A	F,I;a7:A$223,F;r	F,I,I;T$65,I,I;r$255,I,I;R$26,I;AB	LO,I;z	a8;D	G,F;Y(H)(F),F;N	F,a6;A	I,E;Q	a1;a8:A	I,E;Q	a1

TEXT ·Fn4906(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$16,G,F;D	F,F;A(H)(F),F;An	F,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
A	·_consts+328(SB),F;J	G,F,F;D	F,F;C(H)(F),F;N	F,a8;A	f,H;Q	a2;a0:D	G,G;C(H)(G),G;a1:D	I,I;C	G,(H)(I);J$8,G,G;D	G,G;A$1,I;C	I,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a2:
A	E,m+0(FP)
C	H,68a;A$16400,G;A E,8a;C G,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),G;J$8,E,I;D	I,I;C	f,(G)(I);D	E,I;A	f,(G)(I);A	·_consts+336(SB),I
C	l0+8(FP),H
J	H,I,I;D	I,I;C(G)(I),F;N	F,a3;C	E,(G)(I);Q	a4;a3:C	68a,I;J$8,I,I;D	I,I;C	E,(G)(I);a4:A	·_consts+328(SB),I;J	H,I,I;D	I,I;C	E,(G)(I);A	f,I;Q	a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:D	E,F;J$1,I,K;A	K,(G)(F);J	I<<4,E,F;J$16,F,F
C	l1+12(FP),I
A	G,H;A	F,G;Q	a1;a7:A	K,F;a8:D	F,K;A(H)(K),K;t$1024,K;k	a9;J$8,F,K;D	K,K;C(H)(K),K;N	K,a7;A	F,H;Q	a2;a9:A	F,E;A	K,I;A	H,G;Q	a6

TEXT ·Fn4907(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$16,G,F;D	F,F;A(H)(F),F;An	F,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
A	·_consts+328(SB),F;J	G,F,F;D	F,F;C(H)(F),F;N	F,a8;A	f,H;Q	a2;a0:D	G,G;C(H)(G),G;a1:D	I,I;C	G,(H)(I);J$8,G,G;D	G,G;A$3,I;C	I,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a2:
A	E,m+0(FP)
C	H,68a;A$16400,G;A E,8a;C G,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),G;J$8,E,I;D	I,I;C	f,(G)(I);D	E,I;A	f,(G)(I);A	·_consts+336(SB),I
C	l0+8(FP),H
J	H,I,I;D	I,I;C(G)(I),F;N	F,a3;C	E,(G)(I);Q	a4;a3:C	68a,I;J$8,I,I;D	I,I;C	E,(G)(I);a4:A	·_consts+328(SB),I;J	H,I,I;D	I,I;C	E,(G)(I);A	f,I;Q	a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:D	E,F;J$1,I,K;A	K,(G)(F);J	I<<4,E,F;J$16,F,F
C	l1+12(FP),I
A	G,H;A	F,G;Q	a1;a7:A	K,F;a8:D	F,K;A(H)(K),K;t$1024,K;k	a9;J$8,F,K;D	K,K;C(H)(K),K;N	K,a7;A	F,H;Q	a2;a9:A	F,E;A	K,I;A	H,G;Q	a6

TEXT ·Fn4908(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$16,G,F;D	F,F;A(H)(F),F;An	F,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
A	·_consts+328(SB),F;J	G,F,F;D	F,F;C(H)(F),F;N	F,a8;A	f,H;Q	a2;a0:D	G,G;C(H)(G),G;a1:D	I,I;C	G,(H)(I);J$8,G,G;D	G,G;A$2,I;C	I,(H)(G);A	f,E
C E,r0+16(FP)
Z(c)
a2:
A	E,m+0(FP)
C	H,68a;A$16400,G;A E,8a;C G,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),G;J$8,E,I;D	I,I;C	f,(G)(I);D	E,I;A	f,(G)(I);A	·_consts+336(SB),I
C	l0+8(FP),H
J	H,I,I;D	I,I;C(G)(I),F;N	F,a3;C	E,(G)(I);Q	a4;a3:C	68a,I;J$8,I,I;D	I,I;C	E,(G)(I);a4:A	·_consts+328(SB),I;J	H,I,I;D	I,I;C	E,(G)(I);A	f,I;Q	a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:D	E,F;J$1,I,K;A	K,(G)(F);J	I<<4,E,F;J$16,F,F
C	l1+12(FP),I
A	G,H;A	F,G;Q	a1;a7:A	K,F;a8:D	F,K;A(H)(K),K;t$1024,K;k	a9;J$8,F,K;D	K,K;C(H)(K),K;N	K,a7;A	F,H;Q	a2;a9:A	F,E;A	K,I;A	H,G;Q	a6

TEXT ·Fn4952(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;A	F,112a;C	80(E),K;C	K,72a;T$560,K,K;C	K,84a;C	K,80(E);D	G,M;A	M,104a;C(F)(M),M;C	M,80a;D	M,M;C(F)(M),M;J$88,M,M;D	M,M;C(F)(M),I;C	I,76a;A	K,G;A$560,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,F;J$532,F,K;D	K,K;A	112a,M;C	f,(M)(K);J$524,F,F;D	F,F;A	f,(M)(F)
C	l1+12(FP),F
D	F,F;C(M)(F),K;D	K,K;C(M)(K),K;J$88,K,K;D	K,K;C(M)(K),K;J$8,K,K;D	K,K;C	80a,G;J$4,G,P;D	P,P;C(M)(P),P;J$48,P,P;D	P,P;C(M)(P),P
A	m+0(FP),E
u	56(E),(S,X);A(M)(K),K;t	X,P;z	a3;J	P<<4,S,H;u(H),(H,y);A	Ty5(SB),M;t	M,H;k	a2;A	F,96a;A	K,88a;A(y),H;A	f,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a0;A	32(E),I;A	104a,H;C	f,(I)(H)
C	l0+8(FP),G
A E,8a;C G,16a;O ·gcasmFwdFn5106(SB)
A	m+0(FP),E
C	40(E),I;N	I,a0;A	32(E),I;A	96a,H;C(I)(H),H;D	H,H;C(I)(H),H;J$136,H,H;D	H,H;C(I)(H),I;J$524,I,G;A E,8a;C G,16a;O ·gcasmFwdFn13518(SB)
A	m+0(FP),E
C	40(E),I;U	I,a1;a0:
Z(c)
a1:A	32(E),F;A	F,112a;A	96a,K;C(F)(K),K;D	K,K;C(F)(K),K;J$136,K,K;D	K,K;C(F)(K),G;C	84a,I;A$560,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);A	96a,F;A	112a,K;C(K)(F),F;D	F,F;C(K)(F),F;J$88,F,F;D	F,F;C(K)(F),F;J$8,F,F;D	F,F;A	88a,M;A	M,(K)(F);C	72a,F
A	m+0(FP),K
C	F,80(K)
Z(c)
a2:A	H,E;A	M,G;A	Ty1(SB),I;O	Tsig(SB);a3:O	Tbnd(SB);AN$0

TEXT ·Fn5138(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$8,I,F;D	F,F;A(H)(F),K;Ah	K,a0
A	E,m+0(FP)
C	G,l0+8(FP)
A	F,88a;J$16,I,F;D	F,F;C(H)(F),H;J$20,I,G;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13773(SB);A 24a,E
A	m+0(FP),H
A	32(H),H;A	88a,F;A	E,(H)(F)
C	l0+8(FP),G
C	l1+12(FP),I
A	E,K;a0:D	G,F;A	·_consts+344(SB),M;A(H)(M),M;J$12,G,G;D	G,G;D(H)(G),G;C(H)(F),F;AM	K,M,K;Ah	G,a1;A	H,96a;C	F,68a;A	K,72a;A	G,80a;O Hp111(SB);A	80a,G
C	l1+12(FP),I
A	96a,H;C	68a,F;A	72a,K;a1:An	G,ad;UDIV	G,K,M;MSUB	G,K,M,G;J	G<<2,F,G;D	G,G;C(H)(G),G;N	G,a3;A	f,E;a2:
C E,r0+16(FP)
Z(c)
a3:D	G,F;A(H)(F),F;t	K,F;k	a9;J$8,G,F;D	F,F;C(H)(F),F;R	F,I;s	aa;J$16,F,M;D	M,M;C(H)(M),M;J$16,I,P;D	P,P;C(H)(P),P;R	M,P;k	a9;N	M,a4;A	f,F;Q	a8;a4:J$20,F,F;J$20,I,P;Q	a6;a5:T$1,M,M;J$1,F,F;J$1,P,P;a6:D	F,S;Y(H)(S),S;D	P,X;Y(H)(X),X;R	S,X;k	a7;R$1,M;k	a5;A	f,F;Q	a8;a7:T	X,S,F;a8:U	F,aa;a9:J$12,G,G;D	G,G;C(H)(G),G;N	G,a3;Q	ac;aa:J$16,G,I;D	I,I;J$20,G,G;D	G,G;Y(H)(G),G;C(H)(I),I;R$1,G;s	ab;A	I,E;Q	a2;ab:J$16,I,G;D	G,G;C(H)(G),E
C E,r0+16(FP)
Z(c)
ac:A	f,E;Q	a2;ad:O	Tdiv(SB);AN$0

TEXT ·Fn5331(SB),$208-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,G;D	G,G;C(H)(G),G;U	G,a1;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a0
Z(c)
a0:
Z(c)
a1:
C	I,l1+12(FP)
A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9317794,G;A$61,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),I;A$9317794,H;R	H,E;s	a5;A	·_consts+352(SB),F;J	E,F,F;T	H,F,F;D	F,F;Y(I)(F),F;T	H,E,H;N	F,a4;A	·_consts+360(SB),F;C(I)(F),F;U	F,a3;D	F,K;C(I)(K),K;U	K,a2;C	E,152a;C	H,80a;J$4,F,F;Q	bj;a2:A	f,E;Q	a6;a3:A	f,E;Q	a6;a4:A	f,E;Q	a6;a5:A	f,E;a6:U	E,ac;C	E,124a;A	E,I;A	G,E;A	I,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;R$1,E;s	ab;R$2,E;k	a8;C	124a,F;D	F,K;Y(H)(K),K;U	K,a7;J$1,F,F;A$8746113,E;A$1,G;Q	bd;a7:A$8746113,E;Q	b9;a8:R$3,E;k	aa;C	124a,F;D	F,K;A	K,192a;Y(H)(K),M;U	M,a9;J$1,F,P;A$8866974,E;A$2,G;Q	b4;a9:A$8866974,E;Q	aq;aa:A$2,E;Q	ao;ab:C	124a,E;D	E,E;Y(H)(E),E;R$49,E;AB	EQ,G;R$121,E;AB	EQ,E;AT	E,G,E;N	E,ap;A$2,E;Q	ao;ac:A	·_consts+368(SB),F;C(I)(F),F;A	G,E;A	F,G;A$9066081,I;A$12,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;N	E,ad;A	f,M;Q	ae;ad:D	E,M;C(K)(M),M;J$20,M,M;D	M,M;A	·_consts+104(SB),P;C(K)(P),P;C(K)(M),M;N	M,ae;A	P,M;ae:N	M,af;A	f,I;Q	am;af:C	M,120a;J$16,M,P;D	P,P;A	P,192a;C(K)(P),K;R$4,K;k	ag;J$20,M,G;A	F,E;A$4,I;A$8879606,H;A	I,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),K
A	32(K),M;U	E,al;A	192a,P;C(M)(P),M;A	K,F;A	M,K;C	120a,M;ag:R$3,K;k	ah;J$20,M,G;A	F,E;A$3,I;A$8578816,H;A	I,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),K
A	32(K),M;U	E,ak;A	192a,P;C(M)(P),M;A	K,F;A	M,K;C	120a,M;ah:R$2,K;k	ai;J$20,M,G;A	F,E;A$2,I;A$8746113,H;A	I,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn13678(SB);C 32a,E;U	E,aj
A	m+0(FP),F
C	120a,M;ai:J$20,M,G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn37968(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;R$0,E;AB	NE,I;Q	am;aj:
A	m+0(FP),E
A	32(E),K;A$1,I;Q	am;ak:A	M,K;A$1,I;Q	am;al:A	M,K;A$1,I;am:U	I,an;A	K,H;Q	ap;an:A$2,E;A	K,H;ao:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(H)(G)
Z(c)
ap:A$3,E;Q	ao;aq:A	f,G;ar:C	E,92a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,128a
A	m+0(FP),E
A	32(E),I;C	92a,H;D	H,H;Y(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;C	128a,F;R	F,E;s	at;A	192a,F;Y(H)(F),F;U	F,as;C	124a,K;J$1,K,K;A$8578816,E;A$2,G;Q	ay;as:A$8578816,E;Q	au;at:A$2,E;Q	ao;au:A	f,G;av:C	E,88a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,144a
A	m+0(FP),E
A	32(E),I;C	88a,H;D	H,H;Y(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;C	144a,H;R	H,E;k	aw;A	I,H;Q	ap;aw:A$2,E;A	I,H;Q	ao;ax:J$1,K,K;T$1,G,G;A	M,E;ay:D	E,M;Y(H)(M),M;U	M,b2;U	G,b1;R	M,F;s	az;C	E,108a;C	M,168a;C	K,176a;C	F,104a;C	G,172a;A	I,E;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,148a
A	m+0(FP),E
C	168a,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	148a,I;R	I,E;k	b0
A	m+0(FP),E
A	32(E),H;C	108a,E;C	172a,G
A	m+0(FP),I
C	176a,K;az:D	K,F;Y(H)(F),F;J$1,E,M;N	F,ax;A	M,E;Q	au;b0:
A	m+0(FP),I
C	104a,G;C	108a,E;Q	av;b1:A	F,G;Q	av;b2:A	F,G;Q	av;b3:J$1,P,P;T$1,G,G;A	S,E;b4:D	E,S;Y(H)(S),S;U	S,b8;U	G,b7;R	S,M;s	b5;C	E,116a;C	S,180a;C	P,188a;C	M,112a;C	G,184a;A	I,E;A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,132a
A	m+0(FP),E
C	180a,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	132a,I;R	I,E;k	b6
A	m+0(FP),E
A	32(E),H;C	116a,E;C	184a,G
A	m+0(FP),I
C	124a,F;A	192a,K;C	188a,P;b5:D	P,M;Y(H)(M),M;J$1,E,S;N	M,b3;A	S,E;Q	aq;b6:
A	m+0(FP),I
C	112a,G;C	116a,E;Q	ar;b7:A	M,G;Q	ar;b8:A	M,G;Q	ar;b9:A	f,G;ba:C	E,84a;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,136a
A	m+0(FP),E
A	32(E),I;C	84a,H;D	H,H;Y(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;C	136a,H;R	H,E;s	bb;A$2,E;A	I,H;Q	ao;bb:A	I,H;Q	ap;bc:J$1,F,F;T$1,G,G;A	M,E;bd:D	E,M;Y(H)(M),M;U	M,bh;U	G,bg;R	M,K;s	be;C	E,100a;C	M,156a;C	F,164a;C	K,96a;C	G,160a;A	I,E;A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,140a
A	m+0(FP),E
C	156a,G;A E,8a;C G,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	140a,I;R	I,E;k	bf
A	m+0(FP),E
A	32(E),H;C	100a,E;C	160a,G
A	m+0(FP),I
C	164a,F;be:D	F,K;Y(H)(K),K;J$1,E,M;N	K,bc;A	M,E;Q	b9;bf:
A	m+0(FP),I
C	96a,G;C	100a,E;Q	ba;bg:A	K,G;Q	ba;bh:A	K,G;Q	ba;bi:J$4,M,M;A	F,G;C	80a,H;A	S,K;A	M,F;bj:C	K,76a;C	F,72a;A	G,E;A$9317794,G;A	K,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;N	E,bk;C	76a,M;C	152a,P;J	P,M,M;A$9317794,S;T	S,M,S;D	S,S;Y(K)(S),S;R$61,S;k	bl;Q	bm;bk:C	152a,P;bl:C	72a,M;D	M,S;C(K)(S),S;N	S,bi;Q	bn;bm:A$9317793,P;T	P,M,E;A	F,G;A	K,I;Q	a6;bn:A	F,G;A	K,I;A	f,E;Q	a6

TEXT ·Fn556(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$4,K,K;C	K,(F)(M);A$9223099,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AD$1,E;s	a6;A	32(F),I;C	68a,H;T$4,H,K;D	K,K;C(I)(K),K;J$16,K,M;D	M,M;C(I)(M),I;N	I,a0;A	F,E;A$1,G;A E,8a;C G,16a;O ·gcasmFwdFn11516(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	I,F;Q	a6;a0:J$20,K,G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn593(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;N	E,a1;A	I,E;A	f,G;A$2,I;A$8776033,H;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),E;A$-1,G;Q	a4;a1:A	32(I),H;J$12,E,F;D	F,F;C(H)(F),H;C	H,64a;A	E,G;A	I,E;A E,8a;C G,16a;O ·gcasmFwdFn595(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	32(I),E;C	64a,G;A	I,K;a4:As$1,G;k	a5
C	l1+12(FP),G
J$8,G,G;D	G,G;A$2,I;C	I,(E)(G);A	K,F;Q	a6;a5:
C	l1+12(FP),I
J$8,I,H;D	H,H;A$4,F;C	F,(E)(H);D	I,I;A	G,(E)(I);A	K,F;a6:C	68a,E;C	E,80(F)
Z(c)

TEXT ·Fn568(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;J$8,G,P;D	P,P;Y(M)(P),S;R$8,S;k	a0;D	G,S;C(M)(S),S;J$16,S,S;D	S,S;C(M)(S),S;A	·_consts+32(SB),X;C(M)(X),X;R	S,X;AB	EQ,S;Q	a1;a0:A	f,S;a1:N	S,a9
A	E,m+0(FP)
D	I,S;A$1,X;q	X,(M)(S);Y(M)(P),P;R$6,P;k	a2;D	G,P;C(M)(P),P;J$4,P,S;D	S,S;Y(M)(S),S;AJ$6,S,a3;D	P,S;C(M)(S),X;J$1,X,X;C	X,(M)(S);Q	a3;a2:
C	H,l2+16(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
A E,8a;C G,16a;O ·gcasmFwdFn13649(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;U	E,a8
C	l2+16(FP),H
C	l3+20(FP),F
C	l4+24(FP),K
A	E,P;A	I,E;a3:C	P,68a;A	P,G;A	H,I;A	F,H;A	K,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn566(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;A	32(K),I;C	68a,G;J$4,G,H;D	H,H;C(I)(H),H;AJ$6,H,a6;D	G,F;C(I)(F),M;T$1,M,P;C	P,(I)(F);R$1,M;k	a6;C	E,64a;AJ$7,H,a7;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;U	I,a5;a4:A	f,E
C E,r0+32(FP)
Z(c)
a5:C	64a,E;a6:
C E,r0+32(FP)
Z(c)
a7:A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB);C	64a,E
C E,r0+32(FP)
Z(c)
a8:A	f,E
C E,r0+32(FP)
Z(c)
a9:D	I,I;q	f,(M)(I);D	G,G;C(M)(G),G;T$8,G,G;D	G,G;C(M)(G),E
C E,r0+32(FP)
Z(c)

TEXT ·Fn5743(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,96a;T$48,K,M;C	M,100a;C	M,80(E);T$4,K,M;D	M,M;A	M,112a;C	f,(F)(M);T$8,K,M;D	M,M;A	M,104a;C	f,(F)(M);J$28,G,M;D	M,M;C(F)(M),G;T$28,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$32,K,M;D	M,M;T$4,K,P;C	P,(F)(M);T$32,K,H;A$9602938,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AD$1,E;k	a0;C	96a,M;Q	a4;a0:A	32(F),K;A	112a,M;C(K)(M),G;A	104a,M;C(K)(M),I;C	96a,K;T$12,K,H;A	F,E;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn5854(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),K;C	96a,M;T$12,M,P;D	P,P;C(K)(P),S;N	S,a1
C	l1+12(FP),G
J$8,G,I;D	I,I;A$262,H;C	H,(K)(I);D	G,G;C	E,(K)(G);Q	a4;a1:A	P,112a;C	100a,M;D	M,P;C	S,(K)(P);A	·_consts+376(SB),P;C(K)(P),G;A	F,E;A	f,I;A$8635152,H;A	M,F;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),I;A	112a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;U	H,a3;a2:
Z(c)
a3:A	I,F;C	96a,M;a4:C	M,80(F)
Z(c)

TEXT ·Fn5745(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,88a;T$48,K,M;C	M,92a;C	M,80(E);T$8,K,M;D	M,M;A	M,96a;C	f,(F)(M);J$28,G,M;D	M,M;C(F)(M),G;T$28,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$32,K,M;D	M,M;T$4,K,P;C	P,(F)(M);T$32,K,H;A$9602884,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;k	a0;A	F,P;C	88a,S;Q	a3;a0:A	F,E;A E,8a;O ·gcasmFwdFn5844(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),P;C	88a,S;T$4,S,X;D	X,X;C(P)(X),X;J$16,X,W;D	W,W;C(P)(W),I;A	96a,W;C(P)(W),H;J$20,X,G;T$12,S,M;A$8,F;A	f,K;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn5825(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a1;A	32(P),K
C	l1+12(FP),M
J$8,M,M;D	M,M;C	88a,S;T$12,S,X;D	X,X;R$0,E;A$2,W;A$3,d;v	NE,W,d,W;C	W,(K)(M);C(K)(X),M;U	M,a3;A	X,96a;C	92a,F;D	F,S;C	M,(K)(S);A	·_consts+376(SB),M;C(K)(M),G;A	P,E;A	f,I;A$8635152,H;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),I;A	96a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	I,P;C	88a,S;a3:C	S,80(P)
Z(c)

TEXT ·Fn5766(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;J$28,G,M;D	M,M;C(K)(M),M;N	M,a3;J$16,G,M;D	M,M;C(K)(M),M;J$20,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;T	P,M,M;D	M,M;C(K)(M),M;U	M,a2;J$12,M,H;D	H,H;C(K)(H),H;U	H,a1
C	I,l1+12(FP)
C	H,100a;J$16,M,I;D	I,I;C(K)(I),I;C	I,108a;J$28,I,I;r$-8,I,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),F;J$16,E,K;D	K,K;C	108a,H;C	H,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	H,a0;C	E,104a;A	F,112a;J$20,E,G;A	I,E;C	100a,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	104a,E;C	108a,H;A	112a,F;a0:
C	l1+12(FP),G
J$8,G,I;D	I,I;A$262,K;C	K,(F)(I);D	G,G;C	E,(F)(G);J	H,E,E;J$20,E,E;D	E,E;q	f,(F)(E);a1:
Z(c)
a2:A	·_consts+384(SB),M;C(K)(M),G;A	f,I;A$8520894,H;A	f,F;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),K;N	K,a4
Z(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn5875(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$4,G,K;D	K,K;C(F)(K),K;J$24,K,M;D	M,M;C(F)(M),M;J$108,M,P;D	P,P;C(F)(P),P;U	P,a0;C	K,100a;A	M,G;A E,8a;C G,16a;O ·gcasmFwdFn5884(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	100a,K;A	E,M
A	m+0(FP),E
a0:J$122,M,P;D	P,P;Y(F)(P),P;AJ$2,P,a1;C	M,96a;J$4,K,M;D	M,M;A	M,128a;C(F)(M),G;J$16,K,M;D	M,M;A	M,120a;A(F)(M),M;J$8,K,K;D	K,K;A	K,112a;A(F)(K),F;J	F,M,I;A	f,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn11225(SB);C 40a,E
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),F;A	128a,K;C(F)(K),G;C	96a,K;D	K,K;A	K,104a;C(F)(K),K;A	112a,M;C(F)(M),F;T	F,K,F
C	l2+16(FP),K
R	F,K;v	LO,K,F,H
C	l1+12(FP),I
A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11211(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),G;A	128a,I;C(G)(I),I;J$120,I,I;D	I,I;A(G)(I),I;A	120a,H;A(G)(H),H;T	H,I,I;A	112a,H;A	I,(G)(H)
C	l0+8(FP),H
J$80,H,H;D	H,H;AA(G)(H),F;A	104a,K;D(G)(K),K;A$65527,M;r	M,F,F;t	I,K;A$8,I;v	EQ,I,f,I;AT	F,I,I;AF	I,(G)(H)
C E,r0+24(FP)
Z(c)
a1:J$80,G,G;D	G,G;AA(F)(G),I;AT$8,I,I;AF	I,(F)(G);A$-1,E
C E,r0+24(FP)
Z(c)
a2:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn5878(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C l3+28(FP),F
A	32(E),K;J$4,G,M;D	M,M;C(K)(M),M;C	M,100a;J$24,M,P;D	P,P;C(K)(P),G;J$108,G,P;D	P,P;C(K)(P),P;U	P,a0
A	I,l1+16(FP)
C	H,l2+24(FP)
A E,8a;C G,16a;O ·gcasmFwdFn5884(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;A	32(I),K
A	l1+16(FP),I
C	l2+24(FP),H
C	l3+28(FP),F
C	100a,M;A	E,G
A	m+0(FP),E
a0:J$16,M,P;D	P,P;A(K)(P),S;N	H,a1;J	I,S,X;Q	a4;a1:R$1,H;k	a2;J$8,M,W;D	W,W;A(K)(W),W;J	I,S,d;J	W,d,X;Q	a4;a2:R$2,H;k	a3;D	G,W;D(K)(W),W;J	I,S,d;J	W,d,X;Q	a4;a3:A	f,X;a4:t	S,X;AP	a5;A$-1,E;Q	a7;a5:D	G,W;D(K)(W),W;J	W,S,S;t	S,X;AQ	a6;A$-1,E;Q	a7;a6:A	P,112a;J$4,M,F;D	F,F;A	F,104a;C(K)(F),G;A	X,I;A	f,H;A E,8a;C G,16a;A I,24a;C H,32a;O ·gcasmFwdFn11225(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;A	32(F),G;A	104a,I;C(G)(I),I;J$120,I,I;D	I,I;A(G)(I),I;A	112a,H;A(G)(H),H;T	H,I,I
C	l3+28(FP),H
D	H,H;A	I,(G)(H);C	100a,H;J$8,H,H;D	H,H;A	I,(G)(H);a7:
C E,r0+32(FP)
Z(c)
a8:A	f,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn5933(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;C	80(E),F;C	F,76a;T$4096,F,K;C	K,80(E);J$28,G,M;D	M,M;C(H)(M),M;N	M,a6
C	I,l1+12(FP)
C	K,92a;A	·_consts+392(SB),M;C(H)(M),G;R$4096,F;k	a0;A E,8a;C G,16a;O ·gcasmFwdFn37993(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;N	E,a2;A	·_consts+168(SB),F;A$48,K;C	K,(H)(F);A	I,E;A	f,G;Q	a3;a0:C	G,80a;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$1,E,I;R$4096,I;AZ	a1
A	m+0(FP),E
A	32(E),H;A	·_consts+168(SB),I;A$68,F;C	F,(H)(I);A	f,G;Q	a3;a1:
A	m+0(FP),E
C	92a,G;C	80a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37991(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;A	H,I;A	F,H;a2:A	E,G;A	I,E;a3:N	G,a4
C	l1+12(FP),G
J$8,G,G;D	G,G;A$2,I;C	I,(H)(G);A	·_consts+168(SB),G;C(H)(G),G;A	·_consts+400(SB),I;C	G,(H)(I);Q	a7;a4:C	92a,G;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,88a;J$28,E,I;r$-8,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a8;A	32(I),F;J$16,E,K;D	K,K;C	88a,H;C	H,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	H,a5;C	E,84a;A	F,96a;J$20,E,G;A	I,E;C	92a,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	84a,E
A	m+0(FP),I
C	88a,H;A	96a,F;a5:
C	l1+12(FP),G
J$8,G,K;D	K,K;A$262,M;C	M,(F)(K);D	G,G;C	E,(F)(G);J	H,E,E;J$20,E,E;D	E,E;q	f,(F)(E);A	I,E;Q	a7;a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a8;A	G,E;a7:C	76a,G;C	G,80(E)
Z(c)
a8:
Z(c)

TEXT ·Fn5937(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,F;D	F,F;C(H)(F),F;R$1,F;k	a4
C	I,l1+12(FP)
J$56,G,F;D	F,F;Y(H)(F),F;J$48,G,G;R$6,F;k	a0;D	G,F;C(H)(F),H;Q	a1;a0:C	G,84a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;U	E,a3;A	E,H
A	m+0(FP),E
a1:J$20,H,G;A E,8a;C G,16a;O ·gcasmFwdFn14093(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;U	E,a2;C	E,80a;A	I,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a6;A	32(G),H
C	l1+12(FP),I
J$8,I,F;D	F,F;A$775,K;C	K,(H)(F);D	I,F;C	E,(H)(F);A	G,E;C	80a,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn5938(SB)
A	m+0(FP),H
C	40(H),H;N	H,a6
Z(c)
a2:A	32(I),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$2,I;C	I,(E)(G);A	·_consts+168(SB),G;C(E)(G),G;A	·_consts+400(SB),I;C	G,(E)(I)
Z(c)
a3:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a5;a4:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,F;a5:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn5940(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,F;D	F,F;C(H)(F),F;R$1,F;k	a4
C	I,l1+12(FP)
J$56,G,F;D	F,F;Y(H)(F),F;J$48,G,G;R$6,F;k	a0;D	G,F;C(H)(F),H;Q	a1;a0:C	G,84a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;U	E,a3;A	E,H
A	m+0(FP),E
a1:J$20,H,G;A E,8a;C G,16a;O ·gcasmFwdFn14092(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;U	E,a2;C	E,80a;A	I,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a6;A	32(G),H
C	l1+12(FP),I
J$8,I,F;D	F,F;A$775,K;C	K,(H)(F);D	I,F;C	E,(H)(F);A	G,E;C	80a,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn5941(SB)
A	m+0(FP),H
C	40(H),H;N	H,a6
Z(c)
a2:A	32(I),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$2,I;C	I,(E)(G);A	·_consts+168(SB),G;C(E)(G),G;A	·_consts+400(SB),I;C	G,(E)(I)
Z(c)
a3:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a5;a4:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,F;a5:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn5947(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,72a;T$16,K,M;C	M,80(E);J$28,G,M;D	M,M;C(F)(M),M;R$1,M;k	ac
C	I,l1+12(FP)
J$56,G,M;D	M,M;Y(F)(M),M;J$48,G,G;R$4,M;k	a0;D	G,M;A(F)(M),M;T$8,K,P;D	P,P;A	M,(F)(P);Q	a1;a0:C	G,76a;T$8,K,I;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,af;U	E,ab;A	32(F),K;C	72a,P;T$8,P,S;D	S,S;A(K)(S),M;A	F,E
C	l1+12(FP),I
A	K,F;A	P,K;a1:R$4,M;k	a3;A	·_consts+408(SB),M;Y(F)(M),M;U	M,a2;A	·_consts+424(SB),G;C(F)(G),G;Q	aa;a2:A	F,80a;A$28118064,G;A$255,I;A$256,H;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB);A	·_consts+416(SB),F;A$1024,K;A	80a,M;A	K,(M)(F);A	·_consts+424(SB),F;A	K,(M)(F);A	·_consts+432(SB),F;A$8388608,K;A	K,(M)(F);A	·_consts+440(SB),F;A	K,(M)(F);A	·_consts+408(SB),F;A$1,K;q	K,(M)(F)
A	m+0(FP),E
C	l1+12(FP),I
A	M,F;C	72a,K;A$1024,G;Q	aa;a3:R$250,M;AI	a9;A	·_consts+448(SB),G;J	M<<1,G,G;D	G,G;AF(F)(G),G;U	G,a9;AD$2,G;AU	aa;r$255,G,H;T$1,H,M;R$3,M;AU	a6;R$1,H;k	a4;A$200809,G;Q	aa;a4:R$2,H;k	a5;A$131072,G;Q	aa;a5:R$4,H;k	aa;A$65536,G;Q	aa;a6:T$6,H,M;R$1,M;AI	a7;A$1,G;Q	aa;a7:R$10,H;k	a8;A	f,G;Q	aa;a8:R$11,H;k	aa;A$2147483647,G;Q	aa;a9:A	·_consts+168(SB),H;A$28,M;C	M,(F)(H);A$-1,G;aa:J$8,I,H;D	H,H;A$4,M;C	M,(F)(H);D	I,I;C	G,G;A	G,(F)(I);Q	ae;ab:A	F,E;A$9,G;A$1,I;C	76a,H;Q	ad;ac:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,af;A$1,G;A	f,I;A	f,H;ad:A	f,F;A	H,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,af;A	M,E;C	72a,K;ae:C	K,80(E)
Z(c)
af:
Z(c)

TEXT ·Fn6010(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;AP	a0;O Hp5(SB);Q	a9;a0:
A	E,m+0(FP)
C	H,68a;A	32(E),F;T$16,H,K;C	K,80(E);J$28,G,M;D	M,M;C(F)(M),M;N	M,a1
C	I,l1+12(FP)
C	K,76a;J$16,G,M;D	M,M;C(F)(M),M;T$12,M,P;D	P,P;T$16,M,M;D	M,M;C(F)(P),P;C	P,64a;C(F)(M),M;C	M,60a;A	f,G;A	f,S;Q	a5;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a3;a2:C	68a,E;C	E,80(G)
Z(c)
a3:
Z(c)
a4:
C	l1+12(FP),I
A	G,K;C	64a,P;A	M,G;A	F,S;C	60a,M;A	H,F;C	68a,H;a5:J$4,M,X;D	X,X;C(F)(X),F;u	56(E),(X,W);t	W,F;z	a8;J	F<<4,X,F;u(F),(F,y);A	Ty9(SB),X;t	X,F;k	a7;A	S,80a;C	G,72a;A(y),H;A	K,G;A	P,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),H;A	·_consts+304(SB),F;C(H)(F),F;N	F,a6;C	76a,G;D	G,F;A(H)(F),F;C	68a,K;T$8,K,M;D	M,M;C(H)(M),M;C	72a,P;J	M,P,M;Am$3,P,$29,P;AS	P,F,F;A	80a,P;AT	P,F,F;R$8,M;AW	a4
C	l1+12(FP),I
J$8,I,M;D	M,M;A$5,P;C	P,(H)(M);D	I,I;Ak$11,F,F;UCVTFD	F,F0;l	·gcf64_3ca0000000000000(SB),F1;AO	F1,F0,F0;l	F0,(H)(I);A	E,G;Q	a2;a6:A	E,G;Q	a2;a7:A	F,E;A	X,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn6037(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),M;C	80(E),P;C	P,92a;T$32,P,H;C	H,104a;C	H,80(E);T$24,P,S;D	S,S;A$1,F;C	F,(M)(S);N	G,a0;A$1,G;Q	a2;a0:
C	G,l0+8(FP)
A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,100a;J$28,E,I;r$-8,I,G
A	m+0(FP),E
A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),M;J$16,E,P;D	P,P;C	100a,H;C	H,(M)(P);J$8,E,P;D	P,P;A	f,(M)(P);D	E,P;A$94489280513,S;A	S,(M)(P);U	H,a1;C	E,96a;A	M,112a;J$20,E,G;A	I,E
C	l0+8(FP),I
A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	96a,E
A	m+0(FP),I
C	100a,H;A	112a,M;a1:J	H,E,P;J$20,P,P;D	P,P;q	f,(M)(P);C	92a,P;T$16,P,S;D	S,S;C	E,(M)(S);A	I,E;C	104a,H;A$1,F;A$262,G;a2:T$8,P,S;D	S,S;C	G,(M)(S);T$16,P,K;C	K,108a;A	f,G;A$27996072,I;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn12020(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a3;C	108a,G;A E,8a;C G,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;N	I,a3;C	104a,G;A E,8a;C G,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),H;U	H,a4;a3:
Z(c)
a4:C	92a,E;C	E,80(I)
Z(c)

TEXT ·Fn6065(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,64a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+456(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;AD$1,E;k	a0;A	f,F;Q	a4;a0:A	32(K),F;C	64a,M;T$4,M,P;D	P,P;C(F)(P),P;J$8,P,S;D	S,S;Y(F)(S),S;R$8,S;s	a1;A	f,F;Q	a4;a1:D	P,P;C(F)(P),P;T$8,P,P;D	P,P;C(F)(P),G;N	G,a2;A	f,F;Q	a4;a2:C	G,68a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a5;AH$31,E,a3;A	I,K;A	f,F;Q	a4;a3:A	32(I),F;C	68a,K;J$88,K,M;D	M,M;C(F)(M),F;R$0,F;v	GT,K,f,F;A	I,K;a4:A	K,E;A	F,G;A$1,I;A	I,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn6490(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a6;a5:
Z(c)
a6:A	32(F),G
C	l1+12(FP),I
J$8,I,I;D	I,I;R$0,E;A$2,E;A$3,H;v	NE,E,H,E;C	E,(G)(I);C	64a,E;C	E,80(F)
Z(c)

TEXT ·Fn6290(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,64a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+456(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;A	32(K),I;AD$1,E;k	a0;C	64a,H;Q	a4;a0:C	64a,H;T$4,H,F;D	F,F;C(I)(F),F;J$8,F,M;D	M,M;Y(I)(M),M;R$8,M;k	a4;D	F,F;C(I)(F),F;T$8,F,F;D	F,F;C(I)(F),G;U	G,a4;C	G,68a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G;AH$31,E,a3;C	64a,H;A	I,K;A	G,I;Q	a4;a3:C	68a,E;J$88,E,H;D	H,H;C(G)(H),H;R$0,H;AU	a5;C	64a,H;A	I,K;A	G,I;a4:A$2,E;Q	a6;a5:J$12,E,E;D	E,E;C(G)(E),E
C	l1+12(FP),H
D	H,F;A	E,(G)(F);C	64a,H;A	I,K;A$4,E;A	G,I;a6:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(I)(G);C	H,80(K)
Z(c)

TEXT ·Fn6293(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,64a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+456(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;A	32(K),I;AD$1,E;k	a0;C	64a,H;Q	a4;a0:C	64a,H;T$4,H,F;D	F,F;C(I)(F),F;J$8,F,M;D	M,M;Y(I)(M),M;R$8,M;k	a4;D	F,F;C(I)(F),F;T$8,F,F;D	F,F;C(I)(F),G;U	G,a4;C	G,68a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G;AH$31,E,a3;C	64a,H;A	I,K;A	G,I;Q	a4;a3:C	68a,E;J$88,E,H;D	H,H;C(G)(H),H;R$0,H;AU	a5;C	64a,H;A	I,K;A	G,I;a4:A$2,E;Q	a6;a5:J$128,E,E;D	E,E;A(G)(E),E
C	l1+12(FP),H
D	H,F;A	E,(G)(F);C	64a,H;A	I,K;A$4,E;A	G,I;a6:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(I)(G);C	H,80(K)
Z(c)

TEXT ·Fn6296(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,64a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+456(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;A	32(K),I;AD$1,E;k	a0;C	64a,H;Q	a4;a0:C	64a,H;T$4,H,F;D	F,F;C(I)(F),F;J$8,F,M;D	M,M;Y(I)(M),M;R$8,M;k	a4;D	F,F;C(I)(F),F;T$8,F,F;D	F,F;C(I)(F),G;U	G,a4;C	G,68a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G;AH$31,E,a3;C	64a,H;A	I,K;A	G,I;Q	a4;a3:C	68a,E;J$88,E,H;D	H,H;C(G)(H),H;R$0,H;AU	a5;C	64a,H;A	I,K;A	G,I;a4:A$2,E;Q	a6;a5:J$24,E,E;D	E,E;l(G)(E),F0
C	l1+12(FP),E
D	E,H;l	F0,(G)(H);C	64a,H;A	I,K;A$5,E;A	G,I;a6:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(I)(G);C	H,80(K)
Z(c)

TEXT ·Fn6297(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,64a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+456(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a1;A	32(K),I;AD$1,E;k	a0;C	64a,H;Q	a4;a0:C	64a,H;T$4,H,F;D	F,F;C(I)(F),F;J$8,F,M;D	M,M;Y(I)(M),M;R$8,M;k	a4;D	F,F;C(I)(F),F;T$8,F,F;D	F,F;C(I)(F),G;U	G,a4;C	G,68a;A	K,E;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G;AH$31,E,a3;C	64a,H;A	I,K;A	G,I;Q	a4;a3:C	68a,E;J$88,E,H;D	H,H;C(G)(H),H;R$0,H;AU	a5;C	64a,H;A	I,K;A	G,I;a4:A$2,E;Q	a6;a5:J$32,E,E;D	E,E;l(G)(E),F0
C	l1+12(FP),E
D	E,H;l	F0,(G)(H);C	64a,H;A	I,K;A$5,E;A	G,I;a6:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(I)(G);C	H,80(K)
Z(c)

TEXT ·Fn6360(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),F;C	80(E),K;C	K,96a;T$80,K,M;C	M,100a;C	M,80(E);J$28,G,M;D	M,M;C(F)(M),G;T$36,K,M;D	M,M;T$24,K,P;C	P,(F)(M);T$40,K,M;D	M,M;T$16,K,P;C	P,(F)(M);T$44,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$48,K,M;D	M,M;T$4,K,P;C	P,(F)(M);T$48,K,H;A$8794247,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;k	a0;A$-1,E;Q	a3;a0:A	32(F),P;C	96a,S;T$24,S,X;D	X,X;A(P)(X),X;T$64,S,W;D	W,W;A	X,(P)(W);T$4,S,X;D	X,X;C(P)(X),X;C	100a,M;D	M,W;C	X,(P)(W);T$8,S,X;D	X,X;C(P)(X),X;T$76,S,W;D	W,W;C	X,(P)(W);T$16,S,X;D	X,X;A(P)(X),X;T$72,S,S;D	S,S;A	X,(P)(S);A	F,E
C	l1+12(FP),G
C	l5+28(FP),I
C	l3+20(FP),H
C	l2+16(FP),F
A$8794559,K;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;U	S,a2;a1:A	f,E
C E,r0+32(FP)
Z(c)
a2:A	32(P),G
C	l4+24(FP),I
D	I,I;C	E,(G)(I);A	P,F;A	f,E;a3:C	96a,G;C	G,80(F)
C E,r0+32(FP)
Z(c)

TEXT ·Fn6401(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;C	80(E),K;C	K,96a;T$48,K,M;C	M,100a;C	M,80(E);J$28,G,M;D	M,M;C(F)(M),G;T$20,K,M;D	M,M;T$16,K,P;C	P,(F)(M);T$24,K,M;D	M,M;T$8,K,P;C	P,(F)(M);T$28,K,M;D	M,M;T$12,K,P;C	P,(F)(M);T$32,K,M;D	M,M;T$4,K,P;C	P,(F)(M);T$32,K,H;A$8549570,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;k	a0;A$-1,E;Q	a3;a0:A	32(F),P;C	96a,S;T$4,S,X;D	X,X;C(P)(X),X;C	100a,M;D	M,W;C	X,(P)(W);T$12,S,X;D	X,X;C(P)(X),X;T$44,S,W;D	W,W;C	X,(P)(W);T$8,S,X;D	X,X;C(P)(X),X;T$40,S,W;D	W,W;C	X,(P)(W);T$16,S,X;D	X,X;C(P)(X),X;T$36,S,S;D	S,S;C	X,(P)(S);A	F,E
C	l1+12(FP),G
C	l4+24(FP),I
C	l2+16(FP),H
A$9250459,F;A$8573340,K;A E,8a;V(G,I),16a;V(H,F),24a;V(K,M),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;U	S,a2;a1:A	f,E
C E,r0+32(FP)
Z(c)
a2:A	32(P),G
C	l3+20(FP),I
D	I,I;C	E,(G)(I);A	P,F;A	f,E;a3:C	96a,G;C	G,80(F)
C E,r0+32(FP)
Z(c)

TEXT ·Fn6510(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	H,64a;T$32,H,F;C	F,80(E);T$24,H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn6499(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;AH$31,E,a0;A	32(H),G
C	l1+12(FP),F
J$8,F,F;D	F,F;A$1,K;C	K,(G)(F);A	H,G;C	64a,M;A	f,F;Q	a5;a0:A	H,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a6;A	32(G),H
C	l1+12(FP),F
J$8,F,K;D	K,K;A$775,M;C	M,(H)(K);D	F,K;C	E,(H)(K);C	64a,M;T$24,M,P;D	P,P;C(H)(P),H;R$0,H;AQ	a5;A	K,80a;Q	a2;a1:T$1,H,H;A	E,G;C	64a,M;a2:C	H,68a;T$20,M,I;A	G,E
C	l0+8(FP),G
A E,8a;V(G,I),16a;O ·gcasmFwdFn6501(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;N	E,a3;A	H,E
C	l1+12(FP),G
A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),E
C	40(E),H;U	H,a4;Q	a6;a3:C	E,72a;A	32(H),K;C	64a,M;T$20,M,P;D	P,P;C(K)(P),K;T$16,M,F;C	F,76a
C	l0+8(FP),G
A	E,I;A	H,E;A	K,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn6502(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),H;A	80a,F;C(H)(F),G;C	76a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13302(SB);C 24a,E
A	m+0(FP),E
C	40(E),H;N	H,a6;C	72a,G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;a4:C	68a,H;R$1,H;k	a1;A	E,G;C	64a,M
C	l1+12(FP),F
a5:C	M,80(G);A	F,E
C E,r0+16(FP)
Z(c)
a6:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn6570(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;C	80(E),K;C	K,64a;T$32,K,M;C	M,80(E);T$8,K,M;D	M,M;A	M,80a;A	f,(F)(M);T$16,K,M;D	M,M;A	M,72a;A	f,(F)(M);T$20,K,I;A	H,G;A E,8a;V(G,I),16a;O ·gcasmFwdFn6499(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;A	32(H),K;AJ$31,E,a0;C	64a,M;T$20,M,P;D	P,P;C(K)(P),I;T$16,M,F;C	F,68a
C	l4+24(FP),K
A$559038242,M;AD	M,K;AB	EQ,K;A	H,E
C	l2+16(FP),G
A	K,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn6569(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;A	32(K),H;AH$31,E,a3;A	H,K
A	m+0(FP),H
a0:
C	l2+16(FP),F
J$148,F,F;D	F,F;AA(K)(F),F;N	F,a1
C	l1+12(FP),G
J$8,G,G;D	G,G;A$2,I;C	I,(K)(G);Q	a2;a1:A	H,E
C	l3+20(FP),G
A	f,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),H
C	40(H),F;N	F,a5;a2:A$-1,E;Q	a7;a3:
C	l2+16(FP),F
J$148,F,F;D	F,F;AA(H)(F),F;N	F,a4;A	80a,G;C(H)(G),G
C	l1+12(FP),I
J$8,I,F;D	F,F;C	G,(H)(F);A	72a,G;A(H)(G),G;D	I,I;A	G,(H)(I);A	K,H;A	f,E;Q	a7;a4:
C	l3+20(FP),F
D	F,F;C(H)(F),G;A	K,E;C	68a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn13302(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;U	F,a6;a5:A	f,E
C E,r0+32(FP)
Z(c)
a6:A	f,E;a7:C	64a,G;C	G,80(H)
C E,r0+32(FP)
Z(c)

TEXT ·Fn6599(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$136,G,F;D	F,F;C(H)(F),F;N	F,a1;J$4,I,G;D	G,G;Y(H)(G),G;AH$6,G,a0;A	I,E
C E,r0+16(FP)
Z(c)
a0:D	I,G;C(H)(G),F;J$1,F,F;C	F,(H)(G);A	I,E
C E,r0+16(FP)
Z(c)
a1:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,72a;J$16,I,I;D	I,I;A	I,88a;C(H)(I),I;J$16,F,F;D	F,F;A	F,80a;C(H)(F),H;J	H,I,I;C	I,68a;J$28,I,I;r$-8,I,G;A E,8a;C G,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;C	E,76a;A	32(I),F;A	F,96a;J$16,E,K;D	K,K;C	68a,M;C	M,(F)(K);J$8,E,K;D	K,K;A	f,(F)(K);D	E,K;A$94489280513,P;A	P,(F)(K);A	80a,K;C(F)(K),H;U	H,a2;C	H,64a;J$20,E,G;C	72a,F;J$20,F,F;A	I,E;A	F,I;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,E
A	m+0(FP),I
C	64a,H;A	96a,F;C	68a,M;a2:A	88a,K;C(F)(K),K;U	K,a3;J	H,E,F;J$20,F,G
C	l1+12(FP),F
J$20,F,F;A	I,E;A	F,I;A	K,H;A E,8a;V(G,I),16a;C H,24a;O Hp2(SB);C	76a,E;A	96a,F;C	68a,M;a3:J	M,E,G;J$20,G,G;D	G,G;q	f,(F)(G)
C E,r0+16(FP)
Z(c)
a4:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn6615(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;D	G,H;C(I)(H),G;U	G,a1
A	E,m+0(FP)
A	H,104a;J$16,G,F;D	F,F;C(I)(F),F;U	F,a2;C	G,80a;J$20,F,F;D	F,F;D	G,K;A	K,96a;C(I)(F),F;C(I)(K),M;N	M,a0;A	I,112a;C	F,64a;C	M,72a;O Hp111(SB)
A	m+0(FP),E
C	80a,G;A	112a,I;A	104a,H;C	64a,F;A	96a,K;C	72a,M;a0:U	M,a9;UDIVW	M,F,P;MSUBW	M,F,P,F;C	F,84a;A	G,P;A	f,S;Q	a5;a1:A	f,E
C E,r0+16(FP)
Z(c)
a2:A E,8a;C G,16a;O ·gcasmFwdFn6614(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),G;A	104a,I;C	f,(G)(I);Q	a1;a3:A	f,E
C E,r0+16(FP)
Z(c)
a4:A	X,G;a5:J$8,G,X;D	X,X;C(I)(X),X;R	F,S;AI	a6;J$4,X,W;D	W,W;C(I)(W),W;J	S,W,W;R	W,F;z	a6;C	X,68a;C	S,76a;D	X,H;A	H,88a;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn6590(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H;U	E,a7;A	96a,F;C(H)(F),M;A	I,E;D	84a,F;A	96a,K;C	80a,P;C	76a,S;C	68a,X;A	H,I;A	104a,H;a6:J$4,X,W;D	W,W;C(I)(W),W;J	S,W,S;R	S,M;AI	a4;A	P,G;Q	a2;a7:A	88a,F;C(H)(F),G;N	G,a8;A	I,E;C	80a,G;Q	a2;a8:C	80a,H;J$12,H,H;A	I,E;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn6616(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;C	80a,G;Q	a2;a9:O	Tdiv(SB);AN$0

TEXT ·Fn7083(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),M;J$16,G,P;D	P,P;A	·_consts+464(SB),S;C(F)(S),S;T$12,K,X;D	X,X;D	H,W;T$4,K,K;C(F)(P),P;C	P,76a;C	S,(F)(X);C	K,(F)(W);A	M,G;A$9242667,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a0;AD$1,E;s	a3;A	32(F),I;C	76a,H;T$12,H,K;D	K,K;T$32,H,G;C(I)(K),M;U	M,a2;C	G,72a;A	K,80a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),H;U	H,a1;a0:
Z(c)
a1:A	32(I),E;C	72a,G;C	76a,H;A	I,F;A	80a,K;A	E,I;a2:T$8,H,E;D	E,E;A$2,M;C	M,(I)(E);C	68a,E;T$4,E,M;D	M,M;C(I)(M),M;D	M,M;C(I)(M),M;D	M,P;C(I)(P),S;J$1,S,S;C	S,(I)(P);T$24,H,H;D	H,H;A$776,P;C	P,(I)(H);D	G,G;C	M,(I)(G);A	·_consts+464(SB),G;C(I)(G),G;C	G,(I)(K);Q	a4;a3:C	68a,E;a4:C	E,80(F)
Z(c)

TEXT ·Fn7208(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$4,K,K;C	K,(F)(M);A$8707474,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AD$1,E;s	a4;A	32(F),K
C	l0+8(FP),M
J$16,M,M;D	M,M;C(K)(M),M;T$16,M,M;D	M,M;C(K)(M),M;U	M,a1;C	68a,E;T$4,E,G;D	G,G;C(K)(G),G;D	G,G;C(K)(G),G;J$16,G,G;D	G,G;C(K)(G),G;R	M,G;s	a5;J$16,M,I;D	I,I;Y(K)(I),I;AH$0,I,a7;J$312,G,I;D	I,I;C(K)(I),I;U	I,a0;J$328,G,G;D	G,G;C(K)(G),G;T$1,I,I;Q	aa;a0:A	f,I;Q	a8;a1:A	·_consts+304(SB),M;C(K)(M),M;U	M,a2;J$16,M,M;D	M,M;C(K)(M),M;A	·_consts+472(SB),P;C(K)(P),K;R	M,K;s	a4;a2:A	F,E;A	f,G;A$8521472,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:
Z(c)
a4:C	68a,E;C	E,80(F)
Z(c)
a5:A$3,G;a6:
C	l1+12(FP),I
J$8,I,I;D	I,I;C	G,(K)(I);Q	a4;a7:J$8,G,G;D	G,G;C(K)(G),G;R	M,G;AB	EQ,I;s	a8;N	G,a7;a8:N	I,a5;A$2,G;Q	a6;a9:J$4,G,G;T$1,I,I;aa:D	G,H;C(K)(H),H;R	M,H;AB	EQ,H;s	ab;N	I,a9;A	H,I;Q	a8;ab:A	H,I;Q	a8

TEXT ·Fn7229(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a5;J$16,G,K;D	K,K;C(F)(K),K;T$16,K,K;D	K,K;C(F)(K),K;U	K,a3;J$16,K,E;D	E,E;Y(F)(E),E;A$83,G;AG	G,E;k	a2;J$296,K,E;D	E,E;C(F)(E),E;R$3895,E;v	NE,E,f,E;N	E,a1;A	·_consts+480(SB),E;C(F)(E),E;R	K,E;s	aa;J$16,E,G;D	G,G;Y(F)(G),G;AH$0,G,ac;J$312,K,G;D	G,G;C(F)(G),G;U	G,a0;J$328,K,H;D	H,H;C(F)(H),H;T$1,G,G;Q	af;a0:A	f,H;Q	ad;a1:A$3,E;Q	a9;a2:J$8,I,E;D	E,E;A$2,G;C	G,(F)(E)
Z(c)
a3:A	·_consts+304(SB),K;C(F)(K),K;U	K,a4;J$16,K,K;D	K,K;C(F)(K),K;A	·_consts+472(SB),M;C(F)(M),F;R	K,F;s	a8;a4:A	f,G;A$8521472,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a7;a6:
Z(c)
a7:
Z(c)
a8:
Z(c)
a9:J$8,I,G;D	G,G;C	E,(F)(G);Q	a8;aa:A$3,E;Q	a9;ab:A	G,K;ac:J$8,K,G;D	G,G;C(F)(G),G;R	E,G;AB	EQ,H;s	ad;N	G,ab;ad:N	H,aa;A$2,E;Q	a9;ae:J$4,H,H;T$1,G,G;af:D	H,K;C(F)(K),K;R	E,K;AB	EQ,K;s	ag;N	G,ae;A	K,H;Q	ad;ag:A	K,H;Q	ad

TEXT ·Fn7311(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$4,K,K;C	K,(F)(M);A$9223099,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;AD$1,E;s	a5;A	32(F),K
C	l0+8(FP),M
J$16,M,M;D	M,M;C(K)(M),M;T$16,M,M;D	M,M;C(K)(M),M;U	M,a2;C	68a,P;T$4,P,S;D	S,S;C(K)(S),G;C	G,84a;J$8,G,S;D	S,S;A(K)(S),X;Ah	X,a0;C	M,72a;A	S,96a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),K;A	96a,I;A(K)(I),X;C	84a,G;A	E,F;C	72a,M;C	68a,P;a0:J$176,M,S;D	S,S;C(K)(S),S;J$172,M,M;D	M,M;C(K)(M),M;AT	X,M,M;J	M<<2,S,M;D	M,M;C(K)(M),M;AD$1,M;s	a1;J	S,M,M;J$24,M,W;D	W,W;C(K)(W),W;R	G,W;s	a8;C	S,76a;A	X,88a;Q	a9;a1:A	f,E;Q	a6;a2:A	·_consts+304(SB),M;C(K)(M),M;U	M,a3;J$16,M,M;D	M,M;C(K)(M),M;A	·_consts+472(SB),P;C(K)(P),K;R	M,K;s	a5;a3:A	F,E;A	f,G;A$8521472,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:
Z(c)
a5:C	68a,E;C	E,80(F)
Z(c)
a6:N	E,a7
C	l1+12(FP),E
J$8,E,E;D	E,E;A$2,G;C	G,(K)(E);Q	a5;a7:D	E,E;C(K)(E),E;J$12,E,E;D	E,E;C(K)(E),E;r$64,E,E
C	l1+12(FP),G
J$8,G,G;D	G,G;R$0,E;A$3,E;A$2,I;v	NE,E,I,E;C	E,(K)(G);Q	a5;a8:A	M,E;Q	a6;a9:J$16,M,d;D	d,d;A(K)(d),d;t	d,X;k	aa;U	W,aa;J$16,W,d;D	d,d;C(K)(d),H;J$16,G,d;D	d,d;C(K)(d),d;R	H,d;k	aa;C	M,80a;J$20,W,K;J$20,G,I;A	F,E;A	K,G;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,ac;C	84a,G;C	80a,M;C	68a,P;C	76a,S;A	88a,X;aa:J$12,M,M;D	M,M;C(K)(M),M;AD$1,M;s	ab;J	S,M,M;J$24,M,W;D	W,W;C(K)(W),W;R	G,W;k	a9;Q	a8;ab:A	f,E;Q	a6;ac:C	68a,P;C	80a,M;Q	a8

TEXT ·Fn7497(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$8,G,F;D	F,F;Y(H)(F),F;R$8,F;k	a7;J$8,I,F;D	F,F;Y(H)(F),F;R$8,F;k	a7;D	G,F;C(H)(F),F;J$20,F,K;D	K,K;C(H)(K),K;J$96,K,K;D	K,K;C(H)(K),K;D	I,M;C(H)(M),M;J$20,M,P;D	P,P;C(H)(P),P;J$96,P,P;D	P,P;C(H)(P),P;R	K,P;k	a7;T$72,M,G;D	G,G;T$72,F,I;D	I,I;C(H)(G),G;C(H)(I),I;U	I,a1;U	G,a0;R	G,I;AB	NE,E
C E,r0+16(FP)
Z(c)
a0:A$1,E
C E,r0+16(FP)
Z(c)
a1:U	G,a2;A$1,E;Q	a6;a2:T$68,F,G;D	G,G;C(H)(G),G;N	G,a3;A$1,E;Q	a6;a3:T$68,M,I;D	I,I;C(H)(I),I;N	I,a4;A$1,E;Q	a6;a4:D	G,G;C(H)(G),G;D	I,I;C(H)(I),I;R	G,I;s	a5;A$1,E;Q	a6;a5:A	f,E;a6:
C E,r0+16(FP)
Z(c)
a7:
A	E,m+0(FP)
A E,8a;V(G,I),16a;O ·gcasmFwdFn13586(SB);C 24a,E
A	m+0(FP),H
C	40(H),H;U	H,a8;A	f,E
C E,r0+16(FP)
Z(c)
a8:
C E,r0+16(FP)
Z(c)

TEXT ·Fn7663(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),H;C	80(E),F;T$16,F,K;C	K,80(E);J$36,G,M;D	M,M;C(H)(M),P;N	P,a0;A$1,G;Q	a2;a0:
A	E,m+0(FP)
C	G,l0+8(FP)
C	F,68a;C	K,72a;A	M,80a;J$8,P,F;D	F,F;C(H)(F),G;A$9437354,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a1
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),K
J$44,K,K;D	K,K;C(F)(K),K;N	K,ac;Q	a3;a1:
A	m+0(FP),E
C	68a,F;A$1,G;a2:C	F,80(E);A	G,E
C E,r0+16(FP)
Z(c)
a3:A	f,G;a4:N	G,a5;C	68a,F;A	f,G;Q	a2;a5:J$12,G,K;D	K,K;C(F)(K),K;N	K,a6;C	68a,F;A	f,G;Q	a2;a6:J$40,K,K;D	K,K;C(F)(K),G;N	G,a7;C	68a,F;A	f,G;Q	a2;a7:D	G,K;Y(F)(K),K;R$49,K;k	a8;J$1,G,K;D	K,K;Y(F)(K),K;U	K,aa;a8:A$8879606,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a9
A	m+0(FP),E
C	68a,F;A	f,G;Q	a2;a9:
A	m+0(FP),E
A	32(E),F;aa:A	80a,K;C(F)(K),K;J$8,K,K;D	K,K;C(F)(K),K;C	72a,H;D	H,M;C	K,(F)(M);A$1,G;A$9566562,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),K;N	K,ab;A	F,E;C	68a,F;A	f,G;Q	a2;ab:A	f,E
C E,r0+16(FP)
Z(c)
ac:J$8,K,M;D	M,M;C(F)(M),G;U	G,af;C	K,76a;A$9051564,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,ad;A	H,E;C	76a,K;Q	af;ad:C	76a,K;J$36,K,M;D	M,M;C(F)(M),M;N	M,ae;A	H,E;Q	af;ae:J$8,M,K;D	K,K;C(F)(K),G;A	H,E;A$9437354,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;U	E,ag;A	H,E;C	76a,K;af:J$24,K,K;D	K,K;C(F)(K),K;N	K,ac;Q	a3;ag:A	H,E;C	76a,G;Q	a4

TEXT ·Fn7824(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;C	80(E),K;C	K,72a;T$16,K,M;C	M,80(E);T$8,K,P;D	P,P;C	I,(F)(P);J$8,G,P;D	P,P;Y(F)(P),P;R$7,P;k	a1;D	G,M;C(F)(M),M;J$24,M,M;D	M,M;C(F)(M),F;U	F,a2
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,76a;A	F,G;A$8,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11465(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),K;C	72a,M;T$4,M,P;D	P,P;A	P,80a;C	E,(K)(P);C	76a,K;AS$3,K,H;U	H,a0;A	E,G;A	f,I;A	F,E;A E,8a;V(G,I),16a;C H,24a;O Hp77(SB)
A	m+0(FP),F
C	72a,M;a0:
C	l2+16(FP),H
J$100,H,G;T$4,M,I;A	F,E;A E,8a;V(G,I),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),K;A	80a,M;C(K)(M),M
C	l1+12(FP),P
J$12,P,S;D	S,S;C	76a,X;C	X,(K)(S);J$8,P,P;D	P,P;C	M,(K)(P);C	72a,K;T$8,K,H
C	l0+8(FP),G
A$5911,I
C	l2+16(FP),F
A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn7826(SB)
A	m+0(FP),K
C	40(K),M;N	M,a3;A	K,E;C	72a,K;Q	a2;a1:D	M,K;A$8913584,P;C	P,(F)(K);A	H,G;A$8635152,I;A	M,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn7818(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;A	F,E;C	72a,K;a2:C	K,80(E)
Z(c)
a3:
Z(c)

TEXT ·Fn812(SB),$80-12
L
A m+0(FP),E
A	32(E),F;A	·_consts+40(SB),K;C(F)(K),K;N	K,a9;A	·_consts+48(SB),K;Y(F)(K),K;R$1,K;s	a0;A	f,G;Q	aa;a0:
A	E,m+0(FP)
A	·_consts+56(SB),K;Y(F)(K),K;R$7,K;s	a1;A	·_consts+72(SB),I;C(F)(I),I;J$292,I,I;D	I,I;C(F)(I),G;A E,8a;C G,16a;O ·gcasmFwdFn11840(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),F;U	E,a9;A	I,E;a1:A	·_consts+64(SB),K;C(F)(K),G;A$9281942,I;A$20,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;N	E,a2;A	K,F;Q	a9;a2:J$8,E,H;D	H,H;Y(K)(H),H;R$6,H;s	a5;C	E,68a;A	E,G;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn13646(SB)
A	m+0(FP),E
C	40(E),I;U	I,a4;a3:A	f,E
C E,r0+8(FP)
Z(c)
a4:A	32(E),K;C	68a,E
A	m+0(FP),F
a5:D	E,H;C(K)(H),H;J$20,H,G;C	G,64a;A	F,E;A$8692068,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn38006(SB);C 24a,E;U	E,a6
A	m+0(FP),G
A	32(G),G;A$31,E;Q	a8;a6:
A	m+0(FP),E
C	64a,G;A$8894581,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn38006(SB);C 24a,E
A	m+0(FP),H
A	32(H),H;N	E,a7;A	H,F;Q	a9;a7:A	H,G;A$15,E;a8:A	·_consts+40(SB),I;C	E,(G)(I);A	G,F;a9:A	·_consts+40(SB),G;C(F)(G),G;aa:A	G,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn8123(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,76a;T$16,K,H;C	H,80(E);J$16,G,M;D	M,M;T$4,K,P;D	P,P;A	P,96a;T$8,K,S;D	S,S;A	S,88a;J$28,G,X;D	X,X;D	H,W;T$4,K,d;T$12,K,g;D	g,g;T$8,K,K;C(F)(M),M;C	M,84a;C	f,(F)(P);C	f,(F)(S);C(F)(X),G;C	d,(F)(W);C	K,(F)(g);A$8527539,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a3;A	32(F),K;C	84a,M;A$4128,P;T	P,M,P;D	P,P;C(K)(P),K;N	K,a0;A	F,E;A	f,G;A$9022530,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:A$4100,I;T	I,M,G;C	G,80a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),H;A	96a,F;C(H)(F),F;A	88a,K;C(H)(K),H;C	80a,G;A	E,K;A	I,E;A	K,I;A	H,M;A	F,H;A	M,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn9274(SB);C 32a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G
C	l1+12(FP),H
D	H,F;C	E,(G)(F);J$4,E,E;D	E,E;C(G)(E),E;r$64,E,E;J$8,H,H;D	H,H;R$0,E;A$6,E;A$262,F;v	NE,E,F,E;C	E,(G)(H);A	I,F;a3:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn8203(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a4;J$16,G,G;D	G,K;C(F)(K),K;A$4128,M;T	M,K,M;D	M,M;C(F)(M),M;U	M,a3;T$4096,K,H;D	H,H;C(F)(H),M;N	M,a0
C	I,l1+12(FP)
A	H,64a;A$4168,H;T	H,K,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn8172(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a5;A	32(H),G;AD$1,E;s	a2;A	64a,E;C(G)(E),M
C	l1+12(FP),I
A	G,F;a0:D	I,E;C	M,(F)(E);J$4,M,E;D	E,E;Y(F)(E),E;AH$6,E,a1;J$8,I,E;D	E,E;A$6,G;C	G,(F)(E)
Z(c)
a1:D	M,E;C(F)(E),G;J$1,G,G;C	G,(F)(E);J$8,I,E;D	E,E;A$262,G;C	G,(F)(E)
Z(c)
a2:
C	l1+12(FP),E
J$8,E,I;D	I,I;A$6,H;C	H,(G)(I);A	·_consts+104(SB),I;C(G)(I),I;D	E,E;C	I,(G)(E)
Z(c)
a3:A	f,G;A$9022530,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a5
Z(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn8223(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a5;J$16,G,K;D	K,K;C(F)(K),K;T$24,K,K;D	K,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),K;U	K,a4;J$16,K,M;D	M,M;Y(F)(M),P;U	P,a4;C(F)(M),E;J$8,K,G;AG$65280,E;k	a0;A	G,E;Q	a3;a0:r$255,E,E;R$10,E;k	a1;D	G,E;C(F)(E),E;J$17,E,G;D	G,G;Y(F)(G),G;J$8,E,E;U	G,a3;Q	a2;a1:A	G,E;a2:D	E,H;C(F)(H),H;D	H,H;C(F)(H),K;J$1,K,K;C	K,(F)(H);a3:D	E,G;A(F)(G),G;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,H;D	H,H;C	E,(F)(H);D	I,E;A	G,(F)(E)
Z(c)
a4:A	·_consts+488(SB),K;C(F)(K),G;A$8908336,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn8224(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a5;J$16,G,K;D	K,K;C(F)(K),K;T$24,K,K;D	K,K;C(F)(K),K;D	K,K;C(F)(K),K;U	K,a4;J$16,K,M;D	M,M;Y(F)(M),P;U	P,a4;C(F)(M),E;J$8,K,G;AG$65280,E;k	a0;A	G,E;Q	a3;a0:r$255,E,E;R$10,E;k	a1;D	G,E;C(F)(E),E;J$17,E,G;D	G,G;Y(F)(G),G;J$8,E,E;U	G,a3;Q	a2;a1:A	G,E;a2:D	E,H;C(F)(H),H;D	H,H;C(F)(H),K;J$1,K,K;C	K,(F)(H);a3:D	E,G;A(F)(G),G;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,H;D	H,H;C	E,(F)(H);D	I,E;A	G,(F)(E)
Z(c)
a4:A	·_consts+488(SB),K;C(F)(K),G;A$8908336,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a7;a6:
Z(c)
a7:
Z(c)

TEXT ·Fn8239(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),I;J$28,G,H;D	H,H;C(I)(H),H;N	H,a4;J$16,G,H;D	H,H;C(I)(H),H;T$12,H,F;D	F,F;T$24,H,K;D	K,K;T$20,H,M;D	M,M;C(I)(F),F;C(I)(K),K;C(I)(M),P;U	P,a0;J$20,P,P;D	P,P;C(I)(P),S;T$1,S,X;C	X,(I)(P);R$1,S;k	a0;C	H,60a;C	F,52a;C	K,56a;A	M,64a;C(I)(M),G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),I;C	60a,H;C	52a,F;C	56a,K;A	64a,M;a0:AH$1,F,a1;J$8,K,E;D	E,E;C(I)(E),E;T$1,E,E;J$4,K,K;Q	a2;a1:A	f,E;a2:T$16,H,G;D	G,G;C	E,(I)(G);D	K,E;C(I)(E),E;C	E,(I)(M);U	E,a3;J$20,E,E;D	E,E;C(I)(E),G;J$1,G,G;C	G,(I)(E);a3:
Z(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a6;a5:
Z(c)
a6:
Z(c)

TEXT ·Fn8267(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,64a;T$16,K,H;C	H,80(E);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$4,K,K;C	K,(F)(M);A$8391991,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a7;A	32(F),I
C	l0+8(FP),H
J$16,H,H;D	H,H;C	64a,K;T$4,K,M;D	M,M;C(I)(M),G;J$8,G,M;D	M,M;Y(I)(M),M;C(I)(H),H;R$4,M;k	a0;D	G,E;A(I)(E),E;Q	a3;a0:C	H,68a;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn8268(SB);A 24a,E
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),G;A	·_consts+304(SB),H;C(G)(H),H;N	H,a5;C	68a,H;A	I,F;C	64a,K;A	G,I;a3:T$32,H,G;D	G,G;A(I)(G),G;t	G,E;AW	a4;A$2,E;Q	a6;a4:T$24,H,H;D	H,H;C(I)(H),H;J	E<<4,H,E;J$8,E,E;D	E,E;Y(I)(E),E;R$1,E;A$2,E;A$3,H;v	EQ,E,H,E;Q	a6;a5:A	I,F;C	64a,K;A$2,E;A	G,I;a6:
C	l1+12(FP),G
J$8,G,G;D	G,G;C	E,(I)(G);Q	a8;a7:C	64a,K;a8:C	K,80(F)
Z(c)

TEXT ·Fn8357(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a3;J$16,G,K;D	K,K;C(F)(K),K;T$88,K,M;D	M,M;C(F)(M),M;U	M,a2;T$84,K,E;D	E,E;C(F)(E),E;AS$3,E,E;J	E<<2,E,E;J	M,E,E;J$16,E,G;D	G,G;C(F)(G),G;J$8,E,E;AG$65280,G;s	a1;r$255,G,G;R$10,G;k	a0;D	E,E;C(F)(E),E;J$17,E,G;D	G,G;Y(F)(G),G;J$8,E,E;U	G,a1;a0:D	E,G;C(F)(G),G;D	G,G;C(F)(G),H;J$1,H,H;C	H,(F)(G);a1:D	E,G;A(F)(G),G;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,H;D	H,H;C	E,(F)(H);D	I,E;A	G,(F)(E)
Z(c)
a2:A	f,G;A$9057933,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4
Z(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a5;a4:
Z(c)
a5:
Z(c)

TEXT ·Fn8366(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,76a;T$16,K,H;C	H,80(E);J$16,G,M;D	M,M;J$28,G,P;D	P,P;C(F)(P),G;D	H,P;T$4,K,K;C(F)(M),M;C	M,72a;C	K,(F)(P);A$9223099,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AD$1,E;s	a5;A	32(F),I;C	72a,H;T$8,H,H;D	H,H;C(I)(H),G;J$4,G,K;D	K,K;C(I)(K),K;AJ$6,K,a3;D	G,M;C(I)(M),P;T$1,P,S;C	S,(I)(M);R$1,P;k	a3;A	H,80a;AH$7,K,a0;A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),H;A	I,F;A	H,I;A	80a,H;Q	a3;a0:A	F,E;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;U	H,a2;a1:
Z(c)
a2:A	32(I),E;A	80a,H;A	I,F;A	E,I;a3:C	76a,E;T$4,E,G;D	G,G;C(I)(G),G;J$4,G,K;D	K,K;Y(I)(K),K;AJ$6,K,a4;D	G,K;C(I)(K),M;J$1,M,M;C	M,(I)(K);a4:C	G,(I)(H);Q	a6;a5:C	76a,E;a6:C	E,80(F)
Z(c)

TEXT ·Fn8426(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$28,G,K;D	K,K;C(F)(K),K;N	K,a6;J$16,G,K;D	K,K;C(F)(K),K;T$56,K,M;D	M,M;C(F)(M),M;AD$1,M;s	a5;T$24,K,E;D	E,E;Y(F)(E),G;U	G,a4;C(F)(E),E;T$32,K,G;AG$65280,E;k	a0;A	G,E;Q	a3;a0:r$255,E,E;R$10,E;k	a1;D	G,E;C(F)(E),E;J$17,E,G;D	G,G;Y(F)(G),G;J$8,E,E;U	G,a3;Q	a2;a1:A	G,E;a2:D	E,H;C(F)(H),H;D	H,H;C(F)(H),K;J$1,K,K;C	K,(F)(H);a3:D	E,G;A(F)(G),G;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,H;D	H,H;C	E,(F)(H);D	I,E;A	G,(F)(E)
Z(c)
a4:J$8,I,E;D	E,E;A$1,G;C	G,(F)(E)
Z(c)
a5:A	f,G;A$9057933,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a7
Z(c)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;U	G,a8;a7:
Z(c)
a8:
Z(c)

TEXT ·Fn8443(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	ab;a0:
A	E,m+0(FP)
A	32(E),K;T$32,F,F;C	F,80(E);J$28,G,F;D	F,F;C(K)(F),F;N	F,a4;J$16,G,F;D	F,F;C(K)(F),F;T$56,F,M;D	M,M;C(K)(M),M;AD$1,M;s	a3;T$104,F,H;D	H,H;T$128,F,G;C(K)(H),M;U	M,a2;J$64,M,P;D	P,P;C(K)(P),P;J$4,P,P;D	P,P;C(K)(P),K;u	56(E),(P,S);t	S,K;z	aa;J	K<<4,P,K;u(K),(K,y);A	Ty6(SB),P;t	P,K;k	a9;C	F,76a;C	G,72a;A	H,80a;A(y),I;A	M,G;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a6;U	E,a1;A	I,E;C	72a,G;Q	a2;a1:A	I,E;C	72a,G;A E,8a;C G,16a;O ·gcasmFwdFn8376(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),H;A	80a,F;C(H)(F),G;J$64,G,F;D	F,F;C(H)(F),F;J$16,F,F;D	F,F;C(H)(F),H;u	56(E),(F,K);t	K,H;z	a8;J	H<<4,F,H;u(H),(H,y);A	Ty4(SB),F;t	F,H;k	a7;A(y),I;O(I)
A	m+0(FP),E
C	40(E),I;N	I,a6;A	32(E),I;C	76a,H;T$64,H,H;D	H,H;A(I)(H),F;J$1,F,F;A	F,(I)(H);C	72a,G;a2:A E,8a;C G,16a;O ·gcasmFwdFn8440(SB)
A	m+0(FP),I
C	40(I),H;N	H,a6;Q	a5;a3:A	f,G;A$9057933,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a6;A	F,I;Q	a5;a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a6;A	G,I;a5:C	80(I),E;J$32,E,E;C	E,80(I)
Z(c)
a6:
Z(c)
a7:A	H,E;A	F,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	K,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn858(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;J$4,G,K;D	K,K;C(F)(K),K;C	K,76a;A	f,M;Q	a1;a0:C	80a,S;J	E,S,I;A	F,E;A	P,H;A	K,F;C	76a,K;a1:C	H,92a;C	M,72a;C	I,80a;D	K,K;A	K,96a;C(F)(K),G;A$2147483647,F;R	F,H;A$2147483647,F;v	HS,F,H,H;C	H,88a;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn15028(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a9;A	32(F),K;A	96a,M;C(K)(M),M;N	M,a2;A	f,M;Q	a4;a2:J$16,M,P;D	P,P;C(K)(P),P;A$7247,S;R	S,P;s	a3;A	f,M;Q	a4;a3:J$76,M,M;D	M,M;C(K)(M),M;a4:U	M,a5
C	l0+8(FP),G
J$80,G,M;D	M,M;AA(K)(M),P;AT$8,P,P;AF	P,(K)(M);Q	a6;a5:
C	l0+8(FP),G
a6:AJ$31,E,a8;C	72a,M;J	E,M,M;C	92a,P;C	88a,S;T	S,P,P;U	P,a7;J$80,G,S;D	S,S;Y(K)(S),S;AH$3,S,a0;a7:A	M,E
C E,r0+24(FP)
Z(c)
a8:C	E,84a;A	F,E;C	88a,I;A$9090479,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn857(SB)
A	m+0(FP),F
C	40(F),F;N	F,a9;C	84a,E
C E,r0+24(FP)
Z(c)
a9:A	f,E
C E,r0+24(FP)
Z(c)

TEXT ·Fn8736(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,F;D	F,F;C(H)(F),F;T$3,F,K;AD$3,K;AZ	a4
C	I,l1+12(FP)
J$48,G,K;R$1,F;s	a0;J$72,G,F;D	F,F;Y(H)(F),H;R$3,H;s	a3;R$2,H;s	a0;C	K,84a;J$64,G,G;C	G,80a;A$2,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11523(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;N	E,a1;A	H,E;C	84a,K;a0:A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn13856(SB)
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$3,I;C	I,(E)(G)
Z(c)
a1:R$2,E;k	a2;A	E,G;A$9,I;C	80a,H
A	m+0(FP),E
Q	a5;a2:A	H,E;C	84a,K;a3:A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn13853(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),G
C	l1+12(FP),I
D	I,H;C	E,(G)(H);J$4,E,E;D	E,E;C(G)(E),E;r$64,E,E;J$8,I,I;D	I,I;R$0,E;A$6,E;A$262,H;v	NE,E,H,E;C	E,(G)(I)
Z(c)
a4:A$1,G;A$2,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A	f,G;A$1,I;A	f,H;a5:A	G,F;A	H,K;A	I,G;A	F,I;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn9020(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,72a;T$16,K,M;C	M,80(E);T$8,K,M;D	M,M;A$4294967295,P;A	P,(F)(M);J$28,G,P;D	P,P;C(F)(P),P;R$2,P;z	a3
C	I,l1+12(FP)
A	M,80a;U	P,a1;J$56,G,P;D	P,P;Y(F)(P),P;J$48,G,G;R$4,P;k	a0;D	G,G;A(F)(G),G;A	G,(F)(M);Q	a1;a0:C	G,76a;T$8,K,I;A$1,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;U	E,a2;A	F,E;a1:A E,8a;O ·gcasmFwdFn10972(SB);C 16a,E
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),I;A	80a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn9011(SB)
A	m+0(FP),E
C	40(E),I;N	I,a6;A E,8a;O ·gcasmFwdFn10966(SB)
A	m+0(FP),G
C	40(G),I;N	I,a6;A	32(G),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$3,H;C	H,(E)(I);Q	a5;a2:A	F,E;A$9,G;A$1,I;C	76a,H;Q	a4;a3:A	f,G;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;a4:A	f,F;A	H,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),P;N	P,a6;A	M,G;a5:C	72a,E;C	E,80(G)
Z(c)
a6:
Z(c)

TEXT ·Fn9160(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;J$16,I,M;D	M,M;C(K)(M),M;R$60,M;s	a0;A$-1,E;Q	a9;a0:J$20,I,M;D	M,M;Y(K)(M),M;R$36,M;s	a1;A$-1,E;Q	a9;a1:J$21,I,M;D	M,M;Y(K)(M),M;R$50,M;s	a2;A$-1,E;Q	a9;a2:J$22,I,M;D	M,M;Y(K)(M),M;R$121,M;s	a3;A$-1,E;Q	a9;a3:J$23,I,M;D	M,M;Y(K)(M),M;R$36,M;s	a4;A$-1,E;Q	a9;a4:J$24,I,M;D	M,M;Y(K)(M),M;A	M,P;T$48,P,P;r$255,P,P;R$9,P;AZ	a5;A$-1,E;Q	a9;a5:J$25,I,P;D	P,P;Y(K)(P),P;T$48,P,P;r$255,P,S;R$9,S;AZ	a6;A$-1,E;Q	a9;a6:J$26,I,S;D	S,S;Y(K)(S),K;R$36,K;s	a7;A$-1,E;Q	a9;a7:r$255,P,K;Am$1,M,$8,M;J	M<<2,M,M;J$32,M,M;r$254,M,M;J	M,K,F;T$4,F,K;t$27,K;AZ	a8;A$-1,E;Q	a9;a8:
A	E,m+0(FP)
A$8455750,I;A$4,H;A E,8a;V(G,I),16a;C H,24a;A F,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),K
C	40(K),K;N	K,aa;A	f,E;a9:
C E,r0+16(FP)
Z(c)
aa:A	f,E
C E,r0+16(FP)
Z(c)

TEXT ·Fn9217(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;J$28,G,P;D	P,P;C(M)(P),P;R$2,P;k	a4;J$56,G,P;D	P,P;Y(M)(P),P;J$48,G,S;R$9,P;s	a0;A$9,G;A$1,I;A$14,H;Q	a5;a0:J$72,G,P;D	P,P;Y(M)(P),P;J$64,G,X;R$7,P;s	a1;A$9,G;A$2,I;A$6,H;A	X,S;Q	a5;a1:
C	I,l1+12(FP)
D	X,I;C(M)(I),I;C	I,84a;A	S,G;A E,8a;C G,16a;O ·gcasmFwdFn9214(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;N	E,a2;A	I,E;A$1,G;A$8448226,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a2:A	E,G;A	I,E;C	84a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn9216(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;AD$1,E;s	a3;A	32(H),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$3,I;C	I,(E)(G);a3:
Z(c)
a4:A$2,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,S;a5:A	H,F;A	S,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn9218(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),M;J$28,G,P;D	P,P;C(M)(P),P;R$2,P;k	a4;J$56,G,P;D	P,P;Y(M)(P),P;J$48,G,S;R$9,P;s	a0;A$9,G;A$1,I;A$14,H;Q	a5;a0:J$72,G,P;D	P,P;Y(M)(P),P;J$64,G,X;R$7,P;s	a1;A$9,G;A$2,I;A$6,H;A	X,S;Q	a5;a1:
C	I,l1+12(FP)
D	X,I;C(M)(I),I;C	I,84a;A	S,G;A E,8a;C G,16a;O ·gcasmFwdFn9214(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;N	E,a2;A	I,E;A$1,G;A$8448226,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Z(c)
a2:A	E,G;A	I,E;C	84a,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn9219(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;AD$1,E;s	a3;A	32(H),E
C	l1+12(FP),G
J$8,G,G;D	G,G;A$3,I;C	I,(E)(G);a3:
Z(c)
a4:A$2,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,S;a5:A	H,F;A	S,K;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn9221(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),G
A	32(E),I;J$8,G,H;D	H,H;A	H,64a;C(I)(H),G;C	G,52a;J$12,G,F;D	F,F;C(I)(F),F;U	F,a1;D	F,K;C(I)(K),M;T$1,M,P;C	P,(I)(K);R$1,M;s	a0;J$4,F,K;D	K,K;C(I)(K),I;A$-1008,K;AG	K,I;k	a1;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;C	52a,G;Q	a1;a0:A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;C	52a,G;a1:A E,8a;C G,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I;C	52a,H;J$16,H,F;D	F,F;C(I)(F),G;U	G,a3;A	F,56a;D	G,K;C(I)(K),M;T$1,M,P;C	P,(I)(K);R$1,M;s	a2;J$4,G,K;D	K,K;C(I)(K),K;A$-1008,M;AG	M,K;k	a3;A E,8a;C G,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I;C	52a,H;A	56a,F;Q	a3;a2:A E,8a;C G,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;N	I,a4;A	32(E),I;C	52a,H;A	56a,F;a3:C	f,(I)(F);J$8,H,F;D	F,F;A	f,(I)(F);D	H,H;A	f,(I)(H);A	64a,H;C(I)(H),G;A E,8a;C G,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),E;A	64a,G;C	f,(E)(G)
Z(c)
a4:
Z(c)

TEXT ·Fn9304(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;J$28,G,M;D	M,M;C(K)(M),M;R$1,M;k	a4
C	I,l1+12(FP)
J$56,G,M;D	M,M;Y(K)(M),M;J$48,G,G;R$6,M;k	a0;D	G,M;C(K)(M),M;Q	a1;a0:C	G,84a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;U	E,a3;A	32(H),K
C	l1+12(FP),I
A	E,M;A	H,E;a1:J$16,M,P;D	P,P;C(K)(P),P;R$1,P;s	a2;C	M,80a;R$0,P;A$9083963,K;A$9043824,M;v	NE,K,M,H;A	f,G;A$8192,I;A	f,F;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a6;A	32(K),K
C	l1+12(FP),I
C	80a,M;a2:J$20,M,E;D	E,E;Y(K)(E),E;J$8,I,G;D	G,G;A$4,H;C	H,(K)(G);D	I,G;A	E,(K)(G)
Z(c)
a3:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a5;a4:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,F;a5:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn9323(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),H;J$28,G,F;D	F,F;C(H)(F),F;R$1,F;k	a4
C	I,l1+12(FP)
J$56,G,F;D	F,F;Y(H)(F),F;J$48,G,G;R$6,F;k	a0;D	G,F;C(H)(F),F;Q	a1;a0:C	G,84a;A$1,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),H
C	40(H),F;N	F,a6;U	E,a3;A	32(H),I;A	I,H;A	E,F
A	m+0(FP),E
C	l1+12(FP),I
a1:J$16,F,K;D	K,K;C(H)(K),K;U	K,a2;A	F,G;A E,8a;C G,16a;O ·gcasmFwdFn9324(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),G
C	l1+12(FP),I
D	I,H;C	E,(G)(H);J$4,E,E;D	E,E;C(G)(E),E;r$64,E,E;J$8,I,I;D	I,I;R$0,E;A$6,E;A$262,H;v	NE,E,H,E;C	E,(G)(I)
Z(c)
a2:J$8,I,E;D	E,E;A$6,G;C	G,(H)(E);A	·_consts+104(SB),E;C(H)(E),E;D	I,G;C	E,(H)(G)
Z(c)
a3:A	H,E;A$9,G;A$1,I;A$4,H;C	84a,F;Q	a5;a4:A$1,G;A	G,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),H;N	H,a6;A$1,G;A	f,I;A	f,H;A	f,F;a5:A	F,K;A	H,F;A	f,H;A E,8a;V(G,I),16a;V(H,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a6
Z(c)
a6:
Z(c)

TEXT ·Fn9432(SB),$64-12
L
A m+0(FP),E
A	32(E),I;A	·_consts+496(SB),H;C(I)(H),H;N	H,a0;A	·_consts+504(SB),H;C(I)(H),H;U	H,a0;A	·_consts+512(SB),G;C(I)(G),G;J$1,H,H;Q	a2;a0:
A	E,m+0(FP)
A$4136,G;A E,8a;C G,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),G;J$24,E,I;D	I,I;A	f,(G)(I);J$4,E,I;D	I,I;A	f,(G)(I);J$12,E,I;D	I,I;A	f,(G)(I);J$56,E,I;D	I,I;C	f,(G)(I);J$48,E,I;D	I,I;A	f,(G)(I);J$40,E,I;D	I,I;q	f,(G)(I);D	E,I;J$48,E,H;C	H,(G)(I);A	·_consts+520(SB),I;A(G)(I),I;J$32,E,H;D	H,H;A	I,(G)(H);A	·_consts+496(SB),I;C(G)(I),I;U	I,a1;A	E,G;Q	a3;a1:A	·_consts+512(SB),I;C	E,(G)(I);A$1,H;A	G,I;A	E,G;a2:A	·_consts+504(SB),F;C	H,(I)(F);a3:A	G,E
C E,r0+8(FP)
Z(c)
a4:A	f,E
C E,r0+8(FP)
Z(c)

TEXT ·Fn9542(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),K;C	80(E),M;C	M,68a;T$16,M,F;C	F,80(E);J$28,G,P;D	P,P;C(K)(P),P;J$24,G,S;D	S,S;Y(K)(S),S;A	·_consts+528(SB),X;C(K)(X),X;T$12,M,W;D	W,W;C	X,(K)(W);D	F,X;T$4,M,M;C	M,(K)(X);J$16,G,K;R$8,S;v	EQ,K,f,I;A	P,G;A$9242667,H;A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;N	E,a4;A	32(K),E;C	68a,G;T$4,G,I;D	I,I;C(E)(I),I;D	I,I;C(E)(I),I;T$4,I,I;D	I,I;C(E)(I),I;D	I,I;C(E)(I),I;N	I,a0;A$-28,I;Q	a3;a0:A	·_consts+536(SB),H;J	I,H,H;D	H,H;C(E)(H),H;U	H,a1;A$2,I;Q	a3;a1:A	·_consts+544(SB),H;J	I,H,H;D	H,H;C(E)(H),H;U	H,a2;A$1,I;Q	a3;a2:A	·_consts+552(SB),H;J	I,H,I;D	I,I;C(E)(I),I;R$0,I;AB	NE,I;a3:
C	l1+12(FP),H
J$8,H,F;D	F,F;A$4,M;C	M,(E)(F);D	H,H;C	I,I;A	I,(E)(H);Q	a5;a4:C	68a,G;a5:C	G,80(K)
Z(c)
a6:
Z(c)

TEXT ·Fn9628(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,92a;A	32(E),K;T$16,F,M;C	M,80(E);J$28,G,P;D	P,P;C(K)(P),P;N	P,a3;J$16,G,P;D	P,P;C(K)(P),P;T$4,P,S;D	S,S;T$8,P,X;D	X,X;C(K)(X),X;J$12,X,X;D	X,X;C(K)(X),X;u	56(E),(W,d);C(K)(S),G;t	d,X;z	a7;J	X<<4,W,K;u(K),(K,y);A	Ty0(SB),S;t	S,K;k	a6
C	I,l1+12(FP)
C	M,100a;C	P,96a;A(y),F;A	f,I;A	f,H;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;N	E,a2;A	·_consts+560(SB),M;C(K)(M),M;U	M,a1;A	F,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;Q	a4;a1:C	96a,M;J$16,M,M;D	M,M;C(K)(M),M;J$4,M,M;D	M,M;C(K)(M),M;C	100a,P;D	P,S;C	M,(K)(S);A	·_consts+568(SB),M;C(K)(M),G;A	F,E;A	f,I;A$8850072,H;A	P,F;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,G;Q	a4;a2:
C	l1+12(FP),G
D	G,I;C	E,(K)(I);J$4,E,E;D	E,E;C(K)(E),E;r$64,E,E;J$8,G,G;D	G,G;R$0,E;A$6,E;A$262,I;v	NE,E,I,E;C	E,(K)(G);A	F,G;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;a4:C	92a,E;C	E,80(G)
Z(c)
a5:
Z(c)
a6:A	K,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9629(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,92a;A	32(E),K;T$16,F,M;C	M,80(E);J$28,G,P;D	P,P;C(K)(P),P;N	P,a3;J$16,G,P;D	P,P;C(K)(P),P;T$4,P,S;D	S,S;T$8,P,X;D	X,X;C(K)(X),X;J$12,X,X;D	X,X;C(K)(X),X;u	56(E),(W,d);C(K)(S),G;t	d,X;z	a7;J	X<<4,W,K;u(K),(K,y);A	Ty0(SB),S;t	S,K;k	a6
C	I,l1+12(FP)
C	M,100a;C	P,96a;A(y),F;A$2,I;A	f,H;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;N	E,a2;A	·_consts+560(SB),M;C(K)(M),M;U	M,a1;A	F,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;Q	a4;a1:C	96a,M;J$16,M,M;D	M,M;C(K)(M),M;J$4,M,M;D	M,M;C(K)(M),M;C	100a,P;D	P,S;C	M,(K)(S);A	·_consts+568(SB),M;C(K)(M),G;A	F,E;A	f,I;A$8850072,H;A	P,F;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,G;Q	a4;a2:
C	l1+12(FP),G
D	G,I;C	E,(K)(I);J$4,E,E;D	E,E;C(K)(E),E;r$64,E,E;J$8,G,G;D	G,G;R$0,E;A$6,E;A$262,I;v	NE,E,I,E;C	E,(K)(G);A	F,G;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;a4:C	92a,E;C	E,80(G)
Z(c)
a5:
Z(c)
a6:A	K,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9641(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),F;C	96(E),K;T	K,F,K;R$65536,K;AP	a0;O Hp5(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,92a;A	32(E),K;T$16,F,M;C	M,80(E);J$28,G,P;D	P,P;C(K)(P),P;N	P,a3;J$16,G,P;D	P,P;C(K)(P),P;T$4,P,S;D	S,S;T$8,P,X;D	X,X;C(K)(X),X;J$12,X,X;D	X,X;C(K)(X),X;u	56(E),(W,d);C(K)(S),G;t	d,X;z	a7;J	X<<4,W,K;u(K),(K,y);A	Ty0(SB),S;t	S,K;k	a6
C	I,l1+12(FP)
C	M,100a;C	P,96a;A(y),F;A$1,I;A	f,H;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;N	E,a2;A	·_consts+560(SB),M;C(K)(M),M;U	M,a1;A	F,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;Q	a4;a1:C	96a,M;J$16,M,M;D	M,M;C(K)(M),M;J$4,M,M;D	M,M;C(K)(M),M;C	100a,P;D	P,S;C	M,(K)(S);A	·_consts+568(SB),M;C(K)(M),G;A	F,E;A	f,I;A$8850072,H;A	P,F;A E,8a;C G,16a;A I,24a;V(H,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,G;Q	a4;a2:
C	l1+12(FP),G
D	G,I;C	E,(K)(I);J$4,E,E;D	E,E;C(K)(E),E;r$64,E,E;J$8,G,G;D	G,G;R$0,E;A$6,E;A$262,I;v	NE,E,I,E;C	E,(K)(G);A	F,G;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a5;a4:C	92a,E;C	E,80(G)
Z(c)
a5:
Z(c)
a6:A	K,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9675(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
A	32(E),K;C	80(E),M;T$16,M,P;C	P,80(E);J$16,G,S;D	S,S;C(K)(S),G;J$20,G,S;D	S,S;C(K)(S),S;J$12,S,S;D	S,S;C(K)(S),K;u	56(E),(S,X);t	X,K;z	a8;J	K<<4,S,K;u(K),(K,y);A	Ty6(SB),S;t	S,K;k	a7
A	E,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
C	M,60a;C	P,68a;C	G,64a;A(y),I;O(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;N	E,a0;A	I,F;Q	a4;a0:A	32(I),F
C	l1+12(FP),K
J$8,K,M;D	M,M;A$776,P;C	P,(F)(M);D	K,K;C	E,(F)(K);C	64a,K;T$8,K,M;D	M,M;C(F)(M),M
C	l2+16(FP),P
J	P<<3,M,M;J$24,M,M;D	M,M;C(F)(M),M;U	M,a1;C	60a,K;T$8,K,P;D	P,P;C	f,(F)(P);T$4,E,P;D	P,P;u	56(I),(S,X);C(F)(P),G;t	X,M;z	a6;J	M<<4,S,F;u(F),(E,y);A	Ty0(SB),F;t	F,E;k	a5;A(y),F;A	I,E
C	l3+20(FP),I
C	68a,H;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a2;AD$1,E;k	a4;A	F,E;C	68a,G;A E,8a;C G,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	I,F;Q	a4;a1:J$16,K,H;D	H,H;C(F)(H),H;J$4,H,H;D	H,H;C(F)(H),H;A	·_consts+72(SB),K;C(F)(K),K;A	·_consts+576(SB),M;J	P,M,M;D	M,M;Y(F)(M),M;J	K,M,K;D	K,K;C(F)(K),F;J$20,H,G;J$20,F,H;A	I,E;A	H,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn12053(SB)
A	m+0(FP),H
C	40(H),F;U	F,a3;a2:
Z(c)
a3:A	H,F;a4:C	60a,E;C	E,80(F)
Z(c)
a5:A	F,G;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	K,E;A	S,G;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AN$0

TEXT ·Fn9678(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;J$8,I,K;D	K,K;Y(F)(K),K;R$1,K;k	a0;A	f,I;A	f,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn9808(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;Q	a1;a0:D	I,K;C(F)(K),K;J$20,K,I;J$16,K,M;D	M,M;C(F)(M),F;J	F,K,F;J$20,F,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn9808(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),K;a1:U	E,a7;R$1,E;s	a4;R$12,E;s	a3;A	·_consts+560(SB),M;C(K)(M),M;U	M,a2;A	F,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5;Q	a6;a2:A	·_consts+568(SB),M;C(K)(M),G;A	F,E;A$8701541,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a5;Q	a6;a3:A	·_consts+584(SB),M;C(K)(M),G;A	F,E;A$8455531,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a5;Q	a6;a4:A	·_consts+584(SB),M;C(K)(M),G;A	F,E;A$9057240,I;A	f,H;A E,8a;V(G,I),16a;A H,24a;O ·Fn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;U	F,a6;a5:A	f,E
C E,r0+16(FP)
Z(c)
a6:A$-1,E;a7:
C E,r0+16(FP)
Z(c)

TEXT ·Fn968(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
A	32(E),F;C	80(E),K;C	K,76a;T$16,K,H;C	H,80(E);T$1,K,M;D	M,M;A	M,80a;q	f,(F)(M);J$28,G,M;D	M,M;C(F)(M),G;D	H,M;T$1,K,K;C	K,(F)(M);A$9136266,I;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AD$1,E;s	a4;A	F,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),H
C	l1+12(FP),F
J$8,F,K;D	K,K;A$775,M;C	M,(H)(K);D	F,K;C	E,(H)(K);A	80a,K;Y(H)(K),H;N	H,a1;A	G,E;A	F,G;A$50,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),H;A	80a,F;Y(H)(F),H;U	H,a0;A	E,G
C	l1+12(FP),F
Q	a1;a0:
C	l1+12(FP),G
A$60,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	E,G
C	l1+12(FP),F
a1:A	G,E;A	F,G;A$70,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$80,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$85,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$90,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$100,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$110,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2
C	l1+12(FP),G
A$120,I;A E,8a;C G,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),H
C	40(H),F;U	F,a3;a2:
Z(c)
a3:A	H,F;a4:C	76a,E;C	E,80(F)
Z(c)

TEXT ·Fn9786(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
q(E),AV;R	I,H;AZ	a0
A	E,m+0(FP)
C	G,l0+8(FP)
C	H,l2+16(FP)
C	F,l3+20(FP)
A	32(E),K;Q	a2;a0:A	H,E
C E,r0+24(FP)
Z(c)
a1:A	M,I;a2:D	I,M;Y(K)(M),M;T$33,M,P;R$28,P;AU	a4;R$13,P;AQ	a3;R$47,M;s	a5;T$48,M,K;R$11,K;AZ	a8;R$61,M;s	a8;Q	ac;a3:R$33,M;s	a8;R$3,P;AP	a8;Q	ac;a4:R$57,P;AU	a7;R$63,M;k	a6;a5:J$1,I,M;Q	a9;a6:R$31,P;AP	a8;Q	ac;a7:R$95,M;s	a8;T$97,M,K;R$25,K;AZ	a8;R$126,M;k	ac;a8:A E,8a;V(G,I),16a;V(H,F),24a;O ·gcasmFwdFn9785(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,ab;U	E,aa;A	32(K),P
C	l0+8(FP),G
C	l2+16(FP),H
C	l3+20(FP),F
A	E,M;A	P,K
A	m+0(FP),E
a9:R	M,H;AI	a1;Q	a0;aa:A	f,E
C E,r0+24(FP)
Z(c)
ab:A	f,E
C E,r0+24(FP)
Z(c)
ac:A	I,H;Q	a0

TEXT ·Fn9823(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
q(E),AV;U	I,a8
A	E,m+0(FP)
C	I,l1+12(FP)
J$20,I,G;C	G,68a;A$8497425,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a0
A	m+0(FP),G
A	32(G),G;A$1,E;Q	a6;a0:
A	m+0(FP),E
C	68a,G;A$8578816,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),H
A	32(H),F;N	E,a1;A$2,E;A	F,G;Q	a6;a1:C	68a,G;D	G,K;Y(F)(K),K;N	K,a2;A$3,E;A	F,G;Q	a6;a2:R$110,K;s	a3;R$49,K;k	a4
C	l1+12(FP),K
J$21,K,K;D	K,K;Y(F)(K),K;N	K,a4;A$2,E;A	F,G;Q	a6;a3:
C	l1+12(FP),K
J$21,K,M;D	M,M;Y(F)(M),M;R$111,M;k	a4;J$22,K,K;D	K,K;Y(F)(K),K;N	K,a4;A$3,E;A	F,G;Q	a6;a4:A	H,E;A$8667964,I;A E,8a;V(G,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a5;A	f,E;Q	a7;a5:
A	m+0(FP),I
A	32(I),G;A$4,E;a6:A	·_consts+592(SB),I;C	E,(G)(I);A$1,E;a7:R$0,E;CSETM	EQ,E
C E,r0+32(FP)
Z(c)
a8:A$-1,E
C E,r0+32(FP)
Z(c)

TEXT ·Fn983(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(E),F;C	80(E),K;C	K,68a;T$16,K,M;C	M,80(E);A	·_consts+72(SB),P;C(F)(P),P;J$92,P,P;D	P,P;C(F)(P),P;R	P,I;s	a1;J$16,I,S;D	S,S;C(F)(S),S;J$16,P,X;D	X,X;C(F)(X),X;R	S,X;k	a4;U	S,a0;J$20,I,X;J$20,P,P;A	S,W;Q	a8;a0:A	f,P;Q	a6;a1:J$16,G,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;T$12,K,K;D	K,K;C	I,(F)(K);D	M,K;C	P,(F)(K);A	f,G;A$9199481,I;A	M,H;A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;a2:C	68a,E;C	E,80(F)
Z(c)
a3:
Z(c)
a4:R$5,S;k	a5;J$20,I,P;D	P,P;C(F)(P),P;J$24,I,S;D	S,S;Y(F)(S),S;A$1818321779,X;AM	P,X,P;A$101,X;AM	S,X,S;AT	S,P,P;U	P,a1;a5:A E,8a;V(G,I),16a;C H,24a;O ·gcasmFwdFn13569(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;Q	a2;a6:U	P,a1;Q	a4;a7:T$1,S,S;J$1,X,X;J$1,P,P;a8:D	X,d;Y(F)(d),d;D	P,g;Y(F)(g),g;R	d,g;k	a9;R$1,S;k	a7;A	W,S;A	f,P;Q	a6;a9:T	g,d,P;A	W,S;Q	a6

TEXT ·Fn9925(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),G
C l1+12(FP),I
C	80(E),H;C	96(E),F;T	F,H,F;R$65536,F;Aa	a0;A	32(E),F;T$32,H,H;C	H,80(E);J$12,G,H;D	H,H;C(F)(H),K;U	K,a2
A	E,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,64a;Q	a4;a0:O Hp5(SB);a1:AN$0;Q	a1;a2:C	80(E),G;J$32,G,G;C	G,80(E)
Z(c)
a3:
C	l0+8(FP),G
A	I,F
C	l1+12(FP),I
a4:J$4,G,K;D	K,K;C(F)(K),K;U	K,a2;J$8,K,M;D	M,M;D	G,P;C(F)(P),S;C(F)(M),M;R	K,S;k	a5;C	M,(F)(P);A	f,P;Q	a6;a5:J$4,K,P;D	P,P;C(F)(P),P;J$8,P,S;D	S,S;C	M,(F)(S);a6:J$8,G,S;D	S,S;R$0,M;v	NE,M,G,M;J$4,M,M;D	M,M;C	P,(F)(M);C(F)(S),M;U	M,a7;D	K,P;u	56(E),(S,X);C(F)(P),F;t	X,M;z	aa;J	M<<4,S,M;u(M),(M,y);A	Ty9(SB),P;t	P,M;k	a9;C	K,60a;A(y),H;A	I,G;A	F,I;O(H)
A	m+0(FP),E
C	40(E),H;N	H,a8;C	60a,K;a7:A	K,G;A E,8a;C G,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	64a,H;C(I)(H),F;T$1,F,K;C	K,(I)(H);R$1,F;k	a3;Q	a2;a8:
Z(c)
a9:A	M,E;A	P,G;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);AN$0

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_406fe00000000000+0(SB)/8,$0x406fe00000000000
GLOBL ·gcf64_406fe00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ee4f8b588e368f1+0(SB)/8,$0x3ee4f8b588e368f1
GLOBL ·gcf64_3ee4f8b588e368f1(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40efffe000000000+0(SB)/8,$0x40efffe000000000
GLOBL ·gcf64_40efffe000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa999999999999a+0(SB)/8,$0x3fa999999999999a
GLOBL ·gcf64_3fa999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_beb0c6f7a0b5ed8d+0(SB)/8,$0xbeb0c6f7a0b5ed8d
GLOBL ·gcf64_beb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb999999999999a+0(SB)/8,$0x3fb999999999999a
GLOBL ·gcf64_3fb999999999999a(SB),RODATA|NOPTR,$8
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
DATA ·gcf64_3fe62e42fefa39ef+0(SB)/8,$0x3fe62e42fefa39ef
GLOBL ·gcf64_3fe62e42fefa39ef(SB),RODATA|NOPTR,$8
DATA ·gcf64_43f0000000000000+0(SB)/8,$0x43f0000000000000
GLOBL ·gcf64_43f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4330000000000000+0(SB)/8,$0x4330000000000000
GLOBL ·gcf64_4330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c330000000000000+0(SB)/8,$0xc330000000000000
GLOBL ·gcf64_c330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fe0000000000000+0(SB)/8,$0x7fe0000000000000
GLOBL ·gcf64_7fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0360000000000000+0(SB)/8,$0x0360000000000000
GLOBL ·gcf64_0360000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ca0000000000000+0(SB)/8,$0x3ca0000000000000
GLOBL ·gcf64_3ca0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn15288_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15288(SB),E
A E,ret+0(FP)
Z
TEXT ·Fn18779_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn18779(SB),E
A E,ret+0(FP)
Z
