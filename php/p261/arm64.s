//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp13 ·gcasmH13
#define Hp15 ·gcasmH15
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
#define F R3
#define G R4
#define H R1
#define I NO_LOCAL_POINTERS
#define J R2
#define K ADD
#define L R5
#define M R6
#define N CBNZW
#define O CALL
#define P CMPW
#define Q R7
#define R JMP
#define S STPW
#define T SUB
#define U CBZW
#define V R8
#define W R10
#define X R30
#define Y RET
#define Z MOVBU
#define c R11
#define d R9
#define f ZR
#define g R12
#define j BNE
#define k MOVB
#define l FMOVD
#define n R13
#define q R16
#define r CMP
#define s R17
#define t LDP
#define u AND
#define v R15
#define w BEQ
#define y UBFX
#define z R26
#define AA R14
#define AB CSEL
#define AC MOVHU
#define AD CSET
#define AE R19
#define AF BHS
#define AG MOVH
#define AH CMNW
#define AI ORR
#define AJ FMULD
#define AK FADDD
#define AL TBZ
#define AM R20
#define AN R27
#define AO BGE
#define AP TBNZ
#define AQ MADDW
#define AR BLE
#define AS BHI
#define AT HINT
#define AU EOR
#define AV BGT
#define AW MULW
#define AY TSTW
#define AZ WORD
#define Aa FCMPD
#define Ac LSL
#define Ad BLO
#define Af BLS
#define Ag LSR
#define Ah R21
#define Aj FSUBD
#define Ak MUL
#define Al SBFX
#define Am SDIVW
#define An MVN
#define Aq R22
#define Ar BLT
#define As FSTPD
#define At R23
#define Au FDIVD
#define Av EXTR
#define Aw F10
#define Ay FMOVS
#define Az MSUBW
#define BA UBFIZ
#define BB FCVTZSDW
#define BC RORW
#define BD FRINTND
#define BE SBFIZ
#define BF SCVTFWD
TEXT ·Fn10030(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,J;A(F)(J),J;D	J,J;A(F)(J),J;A	J,52a;D	J,G;C	G,64a;A(F)(G),L;U	L,a0;C	f,H;C	f,L;R	a4;a0:K$8,J,J;D	J,J;C	J,56a;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	52a,F;K$12,F,F;D	F,F;A(J)(F),H;U	H,a1;C E,8a;A H,16a;O ·gcasmFwdFn9893(SB)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),J;a1:C	56a,E;C	f,(J)(E);C	64a,E;C	f,(J)(E)
Y(X)
a2:
Y(X)
a3:A	48a,M;K$4,M,H;C	F,L;C	J,F;A	52a,J;a4:A	H,48a;A	L,44a;K$8,J,M;D	M,M;A(F)(M),M;K	M,H,M;D	M,M;A(F)(M),M;K$8,M,Q;D	Q,Q;A(F)(Q),F;U	F,a5;A	M,40a;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	40a,M;a5:C	M,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,F;K$1,F,F;C	64a,G;A(J)(G),L;P	F,L;AS	a3;C	J,F;A	52a,J;R	a0

TEXT ·Fn10066(SB),$80-12
I
C m+0(FP),E
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ac;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);C	·_consts+408(SB),F;Z(G)(F),F;AP$2,F,a1;C	G,F;R	a4;a1:C	·_consts+424(SB),F;A	f,(G)(F);C	·_consts+432(SB),F;Z(G)(F),F;P$1,F;w	a2;C	G,F;R	a4;a2:C	·_consts+440(SB),F;A(G)(F),F;K$4,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	ab;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	aa;C(z),J;C$28082012,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),F;C	·_consts+432(SB),G;Z(F)(G),G;P$1,G;j	a3;C	·_consts+456(SB),J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn14042(SB);A 24a,E
C	m+0(FP),E
C	32(E),F;a3:C	·_consts+448(SB),L;C	f,(F)(L);C	·_consts+432(SB),L;k	f,(F)(L);a4:C	·_consts+416(SB),G;A(F)(G),F;U	F,a6;t	56(E),(G,L);r	L,F;AF	a9;K	F<<4,G,F;t(F),(F,z);C	Ty1(SB),H;r	H,F;j	a8;C(z),H;O(H)
C	m+0(FP),H
A	40(H),J;U	J,a7;a5:C	f,E
A E,r0+8(FP)
Y(X)
a6:C	E,H;C	f,E;a7:A	80(H),J;K$32,J,J;A	J,80(H)
A E,r0+8(FP)
Y(X)
a8:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	F,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn10121(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),E;C	·_consts+464(SB),H;A	f,(E)(H);C	·_consts+472(SB),H;C$4294967296,J;C	J,(E)(H);C	·_consts+480(SB),H;A(E)(H),H;K$4,H,J;D	J,J;A(E)(J),J;N	J,a0;C	f,H;C	f,J;R	a2;a0:K$12,H,F;D	F,F;A(E)(F),F;N	F,a1;C	f,J;C	f,H;R	a2;a1:K$8,H,G;D	G,G;A(E)(G),G;T$1,J,J;AQ	G,F,J,J;K$28,J,J;D	J,J;AC(E)(J),J;y$1,J,$15,J;a2:C	·_consts+488(SB),F;A	H,(E)(F);C	·_consts+496(SB),H;A	J,(E)(H)
Y(X)

TEXT ·Fn10126(SB),$128-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$100,H,G;D	G,G;A(F)(G),F;U	F,a0
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C$24,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,80a
C	m+0(FP),J
C	32(J),F;K$4,E,G;D	G,G;C	G,112a;C	f,(F)(G);D	E,G;C	G,104a;C$8410325,L;A	L,(F)(G);K$12,E,G;D	G,G;C	G,96a;C	f,(F)(G);K$20,E,G;D	G,G;C	G,88a;A	f,(F)(G);C	J,E;C$20,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,76a
C	m+0(FP),J
C	32(J),F;K$4,E,G;D	G,G;C$5,L;A	L,(F)(G);D	E,G;C$8565601,L;A	L,(F)(G);C	J,E;C$9413470,H;C$24,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn9952(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	76a,G;K$16,G,L;D	L,L;A	f,(F)(L);K$12,G,L;D	L,L;A	f,(F)(L);K$8,G,L;D	L,L;A	E,(F)(L);A	80a,L;K$8,L,M;C	M,E;R	a2;a0:
Y(X)
a1:K$12,Q,M;a2:D	M,M;A(F)(M),Q;N	Q,a1;A	E,84a;A	G,(F)(M);C	J,E;C$20,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,72a
C	m+0(FP),J
C	32(J),F;K$4,E,G;D	G,G;C$12,L;A	L,(F)(G);D	E,G;C$8835609,L;A	L,(F)(G);C	J,E;C$8835622,H;C$30,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn9952(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	72a,G;K$16,G,L;D	L,L;A	f,(F)(L);K$12,G,L;D	L,L;A	f,(F)(L);K$8,G,L;D	L,L;A	E,(F)(L);A	84a,L;C	L,E;R	a4;a3:K$12,M,L;a4:D	L,L;A(F)(L),M;N	M,a3;A	G,(F)(L);C	J,E;C$20,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,68a
C	m+0(FP),J
C	32(J),F;K$4,E,G;D	G,G;C$4,L;A	L,(F)(G);D	E,G;C$8939413,L;A	L,(F)(G);C	J,E;C$9026235,H;C$19,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn9952(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	68a,G;K$16,G,L;D	L,L;A	f,(F)(L);K$12,G,L;D	L,L;A	f,(F)(L);K$8,G,L;D	L,L;A	E,(F)(L);A	84a,L;R	a6;a5:K$12,M,L;a6:D	L,L;A(F)(L),M;N	M,a5;A	G,(F)(L);C	J,E;C$24,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,64a
C	m+0(FP),J
C	32(J),F;K$4,E,G;D	G,G;C	f,(F)(G);D	E,G;C$8479533,L;A	L,(F)(G);K$12,E,G;D	G,G;C	f,(F)(G);K$20,E,G;D	G,G;A	f,(F)(G);C	E,H;C	J,E
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn10076(SB)
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),F;A	80a,J;K$12,J,G;R	a9;a7:
Y(X)
a8:K$16,L,G;a9:D	G,G;A(F)(G),L;N	L,a8;A	64a,L;A	L,(F)(G)
A	l0+8(FP),H
C E,8a;S(H,J),16a;O ·gcasmFwdFn10068(SB)
C	m+0(FP),E
A	40(E),F;N	F,a7;A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	aa;O Hp2(SB);R	ah;aa:C	32(E),F;T$32,J,J;A	J,80(E);A	80a,H;K$16,H,J;D	J,J;A(F)(J),J;U	J,ab;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn9997(SB)
C	m+0(FP),E
C	32(E),F;A	80a,H;ab:C	96a,J;A(F)(J),J;U	J,ac;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn9997(SB)
C	m+0(FP),E
C	32(E),F;A	80a,H;ac:K$8,H,J;D	J,J;A(F)(J),J;U	J,ad;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn9998(SB)
C	m+0(FP),E
C	32(E),F;A	80a,H;ad:C	88a,J;A(F)(J),J;U	J,ae;C	104a,J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),F;A	80a,H;ae:C	112a,J;A(F)(J),J;U	J,ag;K$4,J,G;D	G,G;A(F)(G),G;U	G,af;D	J,G;A(F)(G),F;U	F,af;A	J,60a;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	60a,J;af:C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	80a,H;ag:C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),J
A	80(J),F;K$32,F,F;A	F,80(J);R	a0;ah:R	ah

TEXT ·Fn10159(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;D	H,G;Z(F)(G),L;U	L,a0;K$1,H,M;C$9604375,J;C$8,Q;R	av;a0:C$9604375,J;C	f,L;a1:D	J,M;Z(F)(M),F;P	F,L;j	a2
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,88a;C$10,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37989(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;D	E,L;Z(G)(L),G;P$10,G;AB	EQ,E,f,G;U	G,a6;C	F,E
A	l0+8(FP),H
C$9605497,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn38006(SB);A 24a,E;N	E,at;C	f,E;R	a4;a2:C	f,E;a3:
A E,r0+16(FP)
Y(X)
a4:U	E,a5
A	l0+8(FP),J
R	a7;a5:
C	m+0(FP),F
a6:C	F,E
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
A	l0+8(FP),J
K	E,J,E;a7:T	J,E,F;A	F,76a;AH$1,F;j	a8;C	f,G;R	a9;a8:K$1,F,G;a9:A	G,72a
C	m+0(FP),E
C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;A	E,80a
C	m+0(FP),J
C	32(J),F;U	E,aa;T$4,E,G;D	G,G;Z(F)(G),G;AY$3,G;w	aa;A	72a,H;U	H,aa;C	F,96a;C	H,F;C	E,H;C	J,E;C	f,J;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);A	80a,E
C	m+0(FP),J
C	96a,F;aa:
A	l0+8(FP),G
AU	G,E,L;AY$3,L;w	ab;A	76a,V;C	E,Q;C	G,M;R	aq;ab:A	76a,L;P$0,L;AD	NE,M;AY$3,G;j	ac;C	E,Q;C	L,V;C	M,G
A	l0+8(FP),M
R	ak;ac:N	L,ad;C	E,Q;C	L,V;C	M,G
A	l0+8(FP),M
R	ak;ad:C	88a,M;Z(F)(M),M;D	E,Q;k	M,(F)(Q);U	M,al;K$1,G,M;K$1,E,Q;T$1,L,V;AY$3,M;w	ae;P$1,L;j	af;ae:P$1,L;AD	NE,G;R	ak;af:D	M,M;Z(F)(M),M;D	Q,d;k	M,(F)(d);U	M,am;K$2,G,M;K$2,E,Q;T$2,L,V;AY$3,M;w	ag;P$2,L;j	ah;ag:P$2,L;AD	NE,G;R	ak;ah:D	M,M;Z(F)(M),M;D	Q,d;k	M,(F)(d);U	M,am;K$3,G,M;K$3,E,Q;T$3,L,V;AY$3,M;w	ai;P$3,L;j	aj;ai:P$3,L;AD	NE,G;R	ak;aj:D	M,M;Z(F)(M),M;D	Q,d;k	M,(F)(d);U	M,am;T$4,L,Q;K$4,E,V;K$4,G,H;P$4,L;AD	NE,M;C	M,G;C	H,M;C	Q,L;C	V,Q;C	L,V;ak:U	G,an;D	M,G;Z(F)(G),G;U	G,am;P$4,V;Ad	aq;R	ap;al:C	L,V;C	E,Q;am:U	V,a3;C	J,E;C	Q,H;C	f,J;C	V,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);A	80a,E;R	a3;an:C	f,V;R	am;ao:C	G,V;ap:D	M,G;A(F)(G),G;C$16843008,L;T	G,L,d;AI	G,d,d;C$-2139062144,W;u	W,d,d;C$2139062144,W;AH	W,d;j	as;D	Q,d;A	G,(F)(d);T$4,V,G;K$4,Q,Q;K$4,M,M;P$3,G;AS	ao;C	G,V;aq:N	V,as;R	an;ar:T$1,V,V;K$1,M,M;C	G,Q;as:D	M,G;Z(F)(G),G;D	Q,L;k	G,(F)(L);U	G,am;K$1,Q,G;P$1,V;j	ar;C	G,Q;R	an;at:A	E,84a;K$1,E,H
C	m+0(FP),E
C$9605497,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn38006(SB);A 24a,E;N	E,at;A	84a,E;R	a4;au:K$1,M,M;T$1,Q,Q;C	V,J;av:D	J,V;Z(F)(V),V;P	V,L;j	ay;U	V,ax;U	Q,aw;D	M,L;Z(F)(L),L;K$1,J,V;N	L,au;C	f,L;R	az;aw:C	J,V;R	az;ax:C	J,V;R	az;ay:C	J,V;az:C	V,J;R	a1

TEXT ·Fn10168(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;C	·_consts+504(SB),G;A(F)(G),H;U	H,a2
C	E,m+0(FP)
A	J,l1+12(FP)
A	H,68a;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a;K$28,E,J;u$-8,J,H
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),G;K$16,E,L;D	L,L;A	76a,F;A	F,(G)(L);K$8,E,L;D	L,L;C	f,(G)(L);D	E,L;C$94489280513,M;C	M,(G)(L);U	F,a0;A	E,72a;C	G,80a;K$20,E,H;C	J,E;A	68a,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	72a,E;A	76a,F;C	80a,G;a0:
A	l1+12(FP),H
D	H,J;A	E,(G)(J);K	F,E,E;K$20,E,E;D	E,E;k	f,(G)(E);K$8,H,E;D	E,E;C$262,H;A	H,(G)(E)
Y(X)
a1:
Y(X)
a2:K$8,J,E;D	E,E;C$2,H;A	H,(F)(E)
Y(X)

TEXT ·Fn10261(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;C	·_consts+512(SB),M;A(G)(M),M;T$12,L,Q;D	Q,Q;A	M,(G)(Q);D	F,M;T$4,L,L;A	L,(G)(M);C$9242667,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;AH$1,E;w	a0;C	32(G),E;A	68a,H;T$4,H,J;D	J,J;A(E)(J),J;D	J,J;A(E)(J),J;T$288,J,J;D	J,J;A(E)(J),J;K$12,J,J;D	J,J;A(E)(J),J;K$36,J,J;D	J,J;A(E)(J),J;K$36,J,F;D	F,F;A(E)(F),F;K$16,J,L;D	L,L;A(E)(L),L;K$12,J,J;D	J,J;A(E)(J),J
A	l1+12(FP),M
K$8,M,Q;D	Q,Q;C$4,V;A	V,(E)(Q);D	M,M;K	L,F,F;T	J,F,J;A	J,J;C	J,(E)(M);R	a1;a0:A	68a,H;a1:A	H,80(G)
Y(X)
a2:
Y(X)

TEXT ·Fn10262(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;C	·_consts+512(SB),M;A(G)(M),M;T$12,L,Q;D	Q,Q;A	M,(G)(Q);D	F,M;T$4,L,L;A	L,(G)(M);C$9242667,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;w	a4;C	32(G),L;A	68a,M;T$4,M,Q;D	Q,Q;A(L)(Q),Q;D	Q,Q;A(L)(Q),Q;T$10,Q,Q;D	Q,Q;Z(L)(Q),Q;P$1,Q;w	a0;C$3,E;R	a3;a0:C	G,E;C	f,H;C$2,J;C$8845947,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:
Y(X)
a2:C	32(L),E;C	L,G;A	68a,M;C	E,L;C$2,E;a3:
A	l1+12(FP),H
K$8,H,H;D	H,H;A	E,(L)(H);R	a5;a4:A	68a,M;a5:A	M,80(G)
Y(X)

TEXT ·Fn10284(SB),$128-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;U	G,a3;D	G,M;A(L)(M),Q;C$28085400,V;P	V,Q;w	a2;C	M,112a;K$8,J,Q;D	Q,Q;C(L)(Q),V;CBNZ	V,a0;C	Q,104a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13772(SB);C 24a,E
C	m+0(FP),E
C	32(E),L;C	104a,J;C(L)(J),V
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
C	112a,M;a0:t	·_consts+520(SB),(Q,d);A(L)(Q),Q;A(L)(d),d;AI	d,V,d;K	d<<2,Q,d;D	d,d;A(L)(d),d;AH$1,d;w	a1;K	Q,d,d;K$24,d,W;D	W,W;A(L)(W),W;P	W,J;w	ag;A	Q,76a;C	V,96a;R	ah;a1:C	f,Q;R	af;a2:K$4,G,M;D	M,M;A(L)(M),M;U	M,a7;R	a9;a3:K$8,J,M;D	M,M;C(L)(M),Q;CBNZ	Q,a4;C	M,112a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13772(SB);C 24a,E
C	m+0(FP),E
C	32(E),L;C	112a,J;C(L)(J),Q
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
a4:t	·_consts+520(SB),(M,V);A(L)(M),M;A(L)(V),V;AI	V,Q,V;K	V<<2,M,V;D	V,V;A(L)(V),V;AH$1,V;w	a5;K	M,V,V;K$24,V,d;D	d,d;A(L)(d),d;P	d,J;w	aa;A	M,72a;C	Q,88a;R	ab;a5:C	f,M;a6:N	M,a9;a7:C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13558(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;N	L,a8
A E,r0+24(FP)
Y(X)
a8:C	f,E
A E,r0+24(FP)
Y(X)
a9:K$16,H,F;D	F,F;A(L)(F),F;K$4,F,F;D	F,F;A(L)(F),F;K$20,F,H;K$20,J,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn12053(SB)
C	m+0(FP),F
A	40(F),F;N	F,a8
A	l2+16(FP),E
A E,r0+24(FP)
Y(X)
aa:C	V,M;R	a6;ab:K$16,V,W;D	W,W;C(L)(W),W;r	W,Q;j	ac;U	d,ac;K$16,d,W;D	W,W;A(L)(W),W;K$16,J,c;D	c,c;A(L)(c),c;P	W,c;j	ac;A	V,80a;K$20,d,H;K$20,J,J;C	W,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37983(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;U	E,ae;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
A	72a,M;C	88a,Q;A	80a,V;ac:K$12,V,V;D	V,V;A(L)(V),V;AH$1,V;w	ad;K	M,V,V;K$24,V,d;D	d,d;A(L)(d),d;P	d,J;j	ab;R	aa;ad:C	f,M;R	a6;ae:C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
A	80a,V;R	aa;af:U	Q,a7;D	Q,Q;A(L)(Q),Q;K$4,G,G;D	G,G;A	Q,(L)(G);C$28085400,G;A	G,(L)(M);R	a9;ag:C	d,Q;R	af;ah:K$16,d,c;D	c,c;C(L)(c),c;r	c,V;j	ai;U	W,ai;K$16,W,c;D	c,c;A(L)(c),c;K$16,J,g;D	g,g;A(L)(g),g;P	c,g;j	ai;A	d,84a;K$20,W,H;K$20,J,J;C	c,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37983(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;U	E,ak;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
C	112a,M;A	76a,Q;C	96a,V;A	84a,d;ai:K$12,d,d;D	d,d;A(L)(d),d;AH$1,d;w	aj;K	Q,d,d;K$24,d,W;D	W,W;A(L)(W),W;P	W,J;j	ah;R	ag;aj:C	f,Q;R	af;ak:C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
C	112a,M;A	84a,d;R	ag

TEXT ·Fn10408(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),H;A	H,48a;T$48,H,H;A	H,52a;A	H,80(E);C E,8a;O ·gcasmFwdFn9005(SB)
C	m+0(FP),E
A	40(E),H;N	H,a0;C	32(E),F;A	48a,G;T$12,G,L;D	L,L;C$9066992,M;A	M,(F)(L);T$16,G,L;D	L,L;C$8467763,M;A	M,(F)(L);T$16,G,J;C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C	32(E),F;A	48a,G;T$28,G,L;D	L,L;C$9433047,M;A	M,(F)(L);T$32,G,L;D	L,L;C$8743459,M;A	M,(F)(L);T$32,G,J;C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C	32(E),F;A	48a,G;T$44,G,G;D	G,G;C$9396243,L;A	L,(F)(G);A	52a,J;D	J,G;C$8743619,L;A	L,(F)(G);C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C E,8a;O ·gcasmFwdFn9008(SB)
C	m+0(FP),E
A	40(E),H;N	H,a0
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn11006(SB)
C	m+0(FP),J
A	40(J),F;U	F,a1;a0:
Y(X)
a1:A	48a,E;A	E,80(J)
Y(X)

TEXT ·Fn1050(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),F;U	F,a0;K$8,H,G;D	G,G;A(J)(G),G;C	f,E;R	a4;a0:C	f,E;a1:K$16,H,H;D	H,H;A(J)(H),H;C	f,J;T	E,J,J;P$0,H;AB	NE,J,E,H;a2:C	H,E
C E,r0+16(FP)
Y(X)
a3:T$1,F,F;K$1,G,G;C	L,E;a4:C$922337203685477580,L;r	L,E;AV	a6;K	E,E,L;K	L<<2,L,L;D	G,M;k(J)(M),M;AU$9223372036854775807,M,Q;r	Q,L;AV	a5;K	M,L,L;P$1,F;j	a3;C	L,E;R	a1;a5:C	f,H;R	a2;a6:C	f,H;R	a2

TEXT ·Fn10548(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$7,J,J;u$-8,J,J;D	H,G;A(F)(G),L;K$4,L,M;D	M,M;A(F)(M),M;D	L,Q;A(F)(Q),V;T	V,M,d;P	d,J;Af	a1
C	E,m+0(FP)
A	J,72a;C	G,80a;A	L,76a;K$16,J,J;T	L,M,F;P	J,F;AB	LO,J,F,H;A	H,68a;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a0;C	f,E
A E,r0+16(FP)
Y(X)
a0:C	32(J),H;K$8,E,J;D	J,J;A	76a,F;A	F,(H)(J);C	80a,J;A	E,(H)(J);K$4,E,J;D	J,J;A	68a,F;K	F,E,F;A	F,(H)(J);K$16,E,J;D	E,F;A	72a,G;K	G,E,G;K$16,G,G;A	G,(H)(F);C	J,E
A E,r0+16(FP)
Y(X)
a1:K	V,J,H;A	H,(F)(Q);C	V,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn10623(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;C	·_consts+536(SB),J;Z(E)(J),J;P$1,J;j	a0;C	·_consts+544(SB),F;A(E)(F),F;U	F,a0;D	F,G;A(E)(G),G;P$52,G;w	a0;K$424,F,F;D	F,F;C(E)(F),G;K$1,G,G;C	G,(E)(F);a0:U	J,a1;K$788,H,J;D	J,J;A(E)(J),J;U	J,a1;D	J,F;A(E)(F),F;P$52,F;w	a1;K$424,J,J;D	J,J;C(E)(J),F;K$1,F,F;C	F,(E)(J);a1:K$128,H,J;D	J,J;A	f,(E)(J);K$712,H,H;D	H,H;A	f,(E)(H)
Y(X)

TEXT ·Fn1088(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),F
A l3+24(FP),G
C	32(E),F;K$8,J,J;D	J,J;A(F)(J),H;N	H,a0;C$-1,E;R	a4;a0:
C	E,m+0(FP)
A	H,68a;C E,8a;A H,16a;O ·gcasmFwdFn15061(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),G;A	68a,H;K$4,H,L;D	L,L;A	f,(G)(L);K$48,H,L;D	L,L;A(G)(L),L;D	H,M;A	L,(G)(M);K$52,H,L;D	L,L;A(G)(L),L;K$16,H,M;D	M,M;A	L,(G)(M);K$60,H,L;D	L,L;A(G)(L),L;K$20,H,M;D	M,M;A	L,(G)(M);K$65,H,L;D	L,L;Z(G)(L),M;AI$4,M,M;k	M,(G)(L);K$68,H,L;D	L,L;A(G)(L),J;K$72,H,L;D	L,L;A(G)(L),F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15057(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;N	E,a1;C	f,E;R	a4;a1:C	G,E;C	f,H;C$2,J;C$8892087,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;U	L,a3;a2:C	f,E
A E,r0+32(FP)
Y(X)
a3:C$-1,E;a4:
A E,r0+32(FP)
Y(X)

TEXT ·Fn10934(SB),$64-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),L;U	J,a0;P$16,M;AD	EQ,Q;P$32,M;AD	EQ,M;AI	M,Q,M;N	M,a1;a0:K	F,G,H;N	J,a4;C	f,J;R	a5;a1:K$16,J,M;D	M,M;A(L)(M),M;U	M,a3;C	·_consts+552(SB),M;A(L)(M),M;U	M,a3
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
K$20,J,H;C E,8a;A H,16a;O ·gcasmFwdFn10881(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;U	E,a2;C$-1,E;R	a6;a2:C	32(J),L
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
a3:K	F,G,H;a4:K$16,J,F;D	F,F;A(L)(F),F;K$20,J,J;P$0,F;AB	NE,J,f,J;a5:D	H,H;A	J,(L)(H);C	f,E;a6:
A E,r0+32(FP)
Y(X)
a7:C	f,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn10935(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),F;A	F,76a;T$16,F,G;A	G,84a;C	32(E),L;A	G,80(E);N	J,a0;C$1073741824,H;R	a1;a0:D	H,F;A(L)(F),F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13421(SB);C 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a4;C	E,H;C	F,E;a1:A	H,80a;C E,8a;A H,16a;O ·gcasmFwdFn11480(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),G;AH$1,E;w	a2;C	·_consts+560(SB),H;A	80a,F;D	F,F;C	F,(G)(H);C	·_consts+568(SB),H;C	F,(G)(H);C	f,E;R	a3;a2:C	·_consts+576(SB),L;A(G)(L),L;K$140,L,L;D	L,L;A(G)(L),L;A	76a,M;T$12,M,M;D	M,M;A	L,(G)(M);A	84a,F;D	F,L;A	80a,M;A	M,(G)(L);C	J,E;C$1,H;C$9518004,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13870(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,J;C$-1,E;a3:A	76a,H;A	H,80(J)
A E,r0+32(FP)
Y(X)
a4:C	f,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn10944(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	J,72a;T$1024,J,J;A	J,92a;A	J,80(E);C E,8a;A H,16a;O ·gcasmFwdFn37789(SB);A 24a,E;A	E,80a;C	E,H
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;P$1024,E;Ad	a0
C	m+0(FP),E
C	32(E),G;C	G,96a;A	92a,H;A	80a,J;C$1023,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	72a,G;T$1,G,L;D	L,L;C	96a,M;k	f,(M)(L);C$68,E;R	a1;a0:K$1,E,F
C	m+0(FP),E
A	92a,H;A	80a,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	f,E;a1:P$0,E;C$8646096,J;A	92a,F;AB	NE,J,F,H;A	H,76a
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,88a;K$28,E,J;u$-8,J,H
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),G;K$16,E,L;D	L,L;A	88a,F;A	F,(G)(L);K$8,E,L;D	L,L;C	f,(G)(L);D	E,L;C$94489280513,M;C	M,(G)(L);U	F,a2;A	E,84a;C	G,96a;K$20,E,H;C	J,E;A	76a,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	84a,E
C	m+0(FP),J
A	88a,F;C	96a,G;a2:K	F,E,H;K$20,H,H;D	H,H;k	f,(G)(H);A	72a,H;A	H,80(J)
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn11003(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,84a;T$32,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;T$20,L,M;D	M,M;T$16,L,Q;A	Q,(G)(M);T$24,L,M;D	M,M;T$8,L,Q;A	Q,(G)(M);T$28,L,M;D	M,M;T$12,L,Q;A	Q,(G)(M);D	F,M;T$4,L,L;A	L,(G)(M);C$8549570,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;AH$1,E;w	a2;C	32(G),M;A	84a,Q;T$4,Q,V;D	V,V;A(M)(V),H;T$12,Q,V;D	V,V;A(M)(V),J;T$8,Q,V;D	V,V;A(M)(V),F;T$16,Q,Q;D	Q,Q;A(M)(Q),M;C	G,E;C	M,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn9387(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a1;a0:
Y(X)
a1:C	32(M),E
A	l1+12(FP),H
K$8,H,H;D	H,H;C$3,J;A	J,(E)(H);C	M,G;a2:A	84a,E;A	E,80(G)
Y(X)

TEXT ·Fn11215(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),V;A	80(E),d;A	d,100a;T$16,d,W;A	W,80(E);T$1,d,W;D	W,W;k	J,(V)(W);D	H,W;A(V)(W),W;D	W,W;A(V)(W),W;U	W,a2
A	H,l0+8(FP)
K$32,H,L;D	L,L;A(V)(L),L;U	L,a0;T$1,d,J;C$1,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11208(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),H;R	a1;a0:T$1,d,J;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11216(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),H;C	G,L;a1:U	E,a3
A	l0+8(FP),E
K$100,E,E;D	E,E;A(H)(E),J;AI$-2147483648,J,J;A	J,(H)(E);R	a3;a2:C	f,J;C$8,F;C	f,G;C$13,L;C$8950865,M;C	f,Q;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn11193(SB)
C	m+0(FP),V
A	40(V),d;N	d,a4;C	V,L;a3:A	100a,E;A	E,80(L)
Y(X)
a4:
Y(X)

TEXT ·Fn11356(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),M;A	80(E),Q;A	Q,84a;T$16,Q,L;A	L,80(E);K$40,J,V;D	V,V;A(M)(V),V;K	F<<5,V,V;K$8,V,V;D	V,V;A(M)(V),V;AL$31,V,a0;C	f,V;C$9272142,d;R	a4;a0:K$68,H,d;D	d,d;A(M)(d),d;N	d,a1;C	f,V;C$9272142,d;R	a4;a1:Ac$5,V,W;T	V<<2,W,V;K	d,V,V;K$24,V,d;D	d,d;Z(M)(d),d;P$213,d;Af	a2;C	f,d;R	a3;a2:C	·_consts+584(SB),W;K	d<<2,W,d;D	d,d;A(M)(d),d;a3:K$20,V,V;D	V,V;A(M)(V),V;a4:
C	E,m+0(FP)
K$104,H,Q;D	Q,Q;A(M)(Q),J;D	L,Q;A	d,(M)(Q);C$2,H;C	V,F;C$8579665,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn13867(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a5
Y(X)
a5:A	84a,E;A	E,80(M)
Y(X)

TEXT ·Fn11461(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;C	·_consts+576(SB),M;A(L)(M),M;D	M,Q;A(L)(Q),Q;U	Q,a0;K$220,M,F;D	F,F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a6;C(z),J;O(J)
C	m+0(FP),J
A	40(J),J;N	J,a3
Y(X)
a0:AY$4095,H;j	a1;u$4292870144,H,Q;A(L)(Q),Q;P	M,Q;w	a2;a1:C$9034478,H;C E,8a;A H,16a;O ·gcasmFwdFn11412(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3;O Hp2(SB);R	a5;a2:u$-2097152,H,Q;K$8,M,V;D	V,V;A(L)(V),d;K$4095,J,W;u$-4096,W,c;T	c,d,d;A	d,(L)(V);y$12,H,$9,F;y$12,W,$20,G;C	M,H;C	Q,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11428(SB)
C	m+0(FP),L
A	40(L),L;U	L,a4;a3:
Y(X)
a4:
Y(X)
a5:R	a5;a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AT$0

TEXT ·Fn11470(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;A	G,72a;T$16,G,F;UMULL	J,H,L;C	32(E),M;A	F,80(E);Ag$32,L,Q;CBZ	Q,a0;C	·_consts+576(SB),L;A(M)(L),L;K$172,L,L;D	L,L;Z(M)(L),L;D	F,Q;A	H,(M)(Q);T$12,G,Q;D	Q,Q;A	J,(M)(Q);T$8,G,G;D	G,G;A	f,(M)(G);C	L,H;C$9513995,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11410(SB)
C	m+0(FP),G
A	40(G),L;N	L,a1;C	f,E;R	a4;a0:C	L,80a;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	80a,H;N	H,a3;C	J,G;R	a4;a3:A	E,76a;C	H,F;C	E,H;C	J,E;C	f,J;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
C	m+0(FP),G
A	76a,E;a4:A	72a,H;A	H,80(G)
A E,r0+16(FP)
Y(X)

TEXT ·Fn11536(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;A	80(E),L;T$16,L,F;A	F,80(E);C	·_consts+64(SB),M;A(G)(M),M;K$12,M,M;D	M,M;A(G)(M),M;K$12,M,Q;D	Q,Q;A(G)(Q),Q;U	Q,a0;K$4,Q,Q;D	Q,Q;A(G)(Q),Q;K$20,Q,Q;R	a1;a0:C$9844351,Q;a1:
C	E,m+0(FP)
D	Q,V;Z(G)(V),V;K$8,M,M;D	M,M;A(G)(M),M;T$4,L,d;D	d,d;A	H,(G)(d);T$8,L,d;D	d,d;A	M,(G)(d);D	F,M;A	Q,(G)(M);T$12,L,L;D	L,L;P$0,V;C$9362338,M;C$9844351,Q;AB	NE,M,Q,M;A	M,(G)(L);C$16,H;C$8632621,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13872(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;O Hp2(SB);R	a3;a2:
Y(X)
a3:R	a3

TEXT ·Fn11557(SB),$112-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,100a;T$16,M,Q;A	Q,80(E);D	H,Q;D	J,V;k(L)(V),d;A(L)(Q),H;P$57,d;AV	a3;P$47,d;AV	a0;P$45,d;j	a3;K$1,J,Q;D	Q,Q;Z(L)(Q),Q;T$58,Q,Q;u$255,Q,Q;P$246,Q;Ad	a3;a0:Z(L)(V),Q;P$45,Q;AD	EQ,d;K	d,J,W;D	W,c;k(L)(c),c;P$1,F;AD	HI,g;r$48,c;AD	EQ,n;AY	n,g;j	a2;T	d,F,g;P$19,g;AV	a1;P$45,Q;C$2,Q;C$1,g;AB	EQ,Q,g,Q;T$8,M,g;T$48,c,c;D	g,g;C	c,(L)(g);P	Q,F;w	a7;An	d,Q;K	F,Q,Q;K$1,W,d;R	ac;a1:C	f,Q;R	a6;a2:C	f,Q;R	a6;a3:C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13293(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a5;a4:A	100a,E;A	E,80(L)
Y(X)
a5:
Y(X)
a6:U	Q,a3;T$8,M,M;D	M,M;C(L)(M),J;C	G,F;C E,8a;A H,16a;C J,24a;A F,32a;O ·gcasmFwdFn13303(SB);A 40a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;C	G,L;R	a4;a7:Z(L)(V),Q;P$45,Q;j	a9;r$1,c;BPL	a8;C	f,Q;R	a6;a8:C	f,Q;T	c,Q,Q;C	Q,(L)(g);R	aa;a9:AL$63,c,aa;C	f,Q;R	a6;aa:C$1,Q;R	a6;ab:T$1,Q,Q;K$1,d,d;C	W,c;ac:D	d,W;Z(L)(W),W;T$48,W,W;u$255,W,n;P$9,n;AS	ad;K	c,c,c;K	c<<2,c,c;u$255,W,W;K	c,W,W;C	W,(L)(g);P$1,Q;j	ab;C	W,c;R	a7;ad:C	f,Q;R	a6

TEXT ·Fn11564(SB),$128-32
I
C m+0(FP),E
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),F
A l3+28(FP),G
A	80(E),J;A	J,100a;T$16,J,J;A	J,108a;A	J,80(E);K$28,G,J;u$-8,J,H;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),G;K$16,E,L;D	L,L
A	l3+28(FP),F
A	F,(G)(L);K$8,E,L;D	L,L;C	f,(G)(L);D	E,L;C$94489280513,M;C	M,(G)(L);U	F,a0;A	E,104a;C	G,112a;K$20,E,H;C	J,E
A	l2+24(FP),J
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	104a,E
C	m+0(FP),J
A	l3+28(FP),F
C	112a,G;a0:K	F,E,L;K$20,L,L;D	L,L;k	f,(G)(L);A	100a,L;T$8,L,L;D	L,L;C$262,M;A	M,(G)(L);A	108a,F;D	F,L;A	E,(G)(L)
A	l0+8(FP),L
D	L,L;A(G)(L),H;C	J,E
C	l1+16(FP),J
C E,8a;A H,16a;C J,24a;A F,32a;O ·gcasmFwdFn13303(SB);A 40a,E
C	m+0(FP),G
A	40(G),L;U	L,a2;a1:
Y(X)
a2:A	100a,E;A	E,80(G)
Y(X)

TEXT ·Fn11572(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),J;A	J,68a;T$16,J,J;A	J,76a;A	J,80(E);K$28,F,J;u$-8,J,H;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),G;K$16,E,L;D	L,L
A	l2+16(FP),F
A	F,(G)(L);K$8,E,L;D	L,L;C	f,(G)(L);D	E,L;C$94489280513,M;C	M,(G)(L);U	F,a0;A	E,72a;C	G,80a;K$20,E,H;C	J,E
A	l1+12(FP),J
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	72a,E
C	m+0(FP),J
A	l2+16(FP),F
C	80a,G;a0:K	F,E,F;K$20,F,F;D	F,F;k	f,(G)(F);A	68a,F;T$8,F,F;D	F,F;C$262,L;A	L,(G)(F);A	76a,F;D	F,L;A	E,(G)(L)
A	l0+8(FP),L
D	L,L;A(G)(L),H;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:
Y(X)
a2:A	68a,E;A	E,80(F)
Y(X)

TEXT ·Fn11725(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),J;K$28,H,H;D	H,H;A(J)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
Y(X)
a0:C E,8a;O ·gcasmFwdFn11438(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;A	E,44a;C	32(H),F;K$16,E,G;D	G,G;C$14,L;A	L,(F)(G);K$8,E,G;D	G,G;C	f,(F)(G);D	E,G;C	G,48a;C$94489280513,L;C	L,(F)(G);K$34,E,G;D	G,G;k	f,(F)(G);C	·_consts+592(SB),G;C(F)(G),G;K$20,E,L;D	L,L;C	G,(F)(L);C	·_consts+600(SB),G;C(F)(G),G;K$26,E,L;D	L,L;C	G,(F)(L);C$9426750,J;C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn13410(SB)
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),J;A	44a,H;K$4,H,F;D	F,F;Z(J)(F),F;AP$6,F,a2;C	48a,F;A(J)(F),G;T$1,G,L;A	L,(J)(F);P$1,G;j	a2;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;U	J,a2;a1:
Y(X)
a2:
Y(X)

TEXT ·Fn11726(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),J;K$28,H,H;D	H,H;A(J)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
Y(X)
a0:C E,8a;O ·gcasmFwdFn11438(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;A	E,44a;C	32(H),F;K$16,E,G;D	G,G;C$14,L;A	L,(F)(G);K$8,E,G;D	G,G;C	f,(F)(G);D	E,G;C	G,48a;C$94489280513,L;C	L,(F)(G);K$34,E,G;D	G,G;k	f,(F)(G);C	·_consts+592(SB),G;C(F)(G),G;K$20,E,L;D	L,L;C	G,(F)(L);C	·_consts+600(SB),G;C(F)(G),G;K$26,E,L;D	L,L;C	G,(F)(L);C$9436744,J;C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn13410(SB)
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),J;A	44a,H;K$4,H,F;D	F,F;Z(J)(F),F;AP$6,F,a2;C	48a,F;A(J)(F),G;T$1,G,L;A	L,(J)(F);P$1,G;j	a2;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;U	J,a2;a1:
Y(X)
a2:
Y(X)

TEXT ·Fn11841(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);C	·_consts+608(SB),M;A(G)(M),M;A	M,84a;T$8,L,L;D	L,L;C$13,Q;A	Q,(G)(L);D	F,L;A	f,(G)(L);C	H,J;C	M,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13284(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;U	E,a4;A	E,80a;C	32(G),J;A	84a,F;K$4,F,F;D	F,F;Z(J)(F),J;AL$7,J,a0;C	G,E;C$12,H;C E,8a;A H,16a;O ·gcasmFwdFn11413(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),H;R	a3;a0:C	G,E;C E,8a;O ·gcasmFwdFn11435(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;U	J,a2;a1:
Y(X)
a2:C	32(H),J;C	J,F;C	H,J;C	F,H;a3:A	80a,F;D	F,F;A	E,(H)(F);K$8,E,F;D	F,F
A	l1+12(FP),G
k	G,(H)(F);K$4,E,F;D	F,F
A	l2+16(FP),G
A	G,(H)(F);D	E,E
A	l0+8(FP),F
A	F,(H)(E);R	a5;a4:C	G,J;a5:A	76a,E;A	E,80(J)
Y(X)

TEXT ·Fn11947(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;T$32,L,F;A	F,80(E);K$19,J,M;D	M,M;Z(G)(M),M;AL$4,M,a1;K$348,J,M;D	M,M;A(G)(M),M;N	M,a0;K$4,J,M;D	M,M;A(G)(M),M;K$4,H,Q;D	Q,Q;A(G)(Q),Q;T$12,L,V;D	V,V;A	Q,(G)(V);T$16,L,Q;D	Q,Q;A	M,(G)(Q);T$16,L,F;C$1,H;C$9204409,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13872(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;O Hp2(SB);R	a4;a0:A	L,80(E);C	f,E
A E,r0+16(FP)
Y(X)
a1:K$4,J,M;D	M,M;A(G)(M),M;K$4,H,Q;D	Q,Q;A(G)(Q),Q;T$28,L,L;D	L,L;A	Q,(G)(L);D	F,L;A	M,(G)(L);C$1,H;C$9204321,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13872(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;O Hp2(SB);R	a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:R	a3;a4:R	a4

TEXT ·Fn11959(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$19,H,G;D	G,G;Z(F)(G),G;AL$0,G,a0;K$216,H,G;D	G,G;A(F)(G),G;N	G,a1;a0:K$160,H,F;R	a3;a1:C	·_consts+152(SB),L;A(F)(L),L;K	G,L,G;D	G,G;A(F)(G),G;U	G,a2;K$4,G,G;D	G,G;A(F)(G),F;N	F,a3;a2:C E,8a;A H,16a;O ·gcasmFwdFn11541(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4
A	l1+12(FP),J
C	E,F
C	m+0(FP),E
a3:A	F,64a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	64a,H
A	l1+12(FP),J
C	E,F
C	m+0(FP),E
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),J
C	32(J),F;D	E,G;A(F)(G),H;K$8,H,G;D	G,G;Z(F)(G),G;P$11,G;j	a6;A	H,68a;K$24,H,G;D	G,G;A(F)(G),F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn12019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	32(F),F;A	68a,H;a6:D	H,H;A(F)(H),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn11960(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$19,H,G;D	G,G;Z(F)(G),G;AL$0,G,a0;K$216,H,G;D	G,G;A(F)(G),G;N	G,a1;a0:K$160,H,G;R	a3;a1:
A	J,l1+12(FP)
C	·_consts+152(SB),L;A(F)(L),L;K	G,L,G;D	G,G;A(F)(G),G;U	G,a2;K$4,G,G;D	G,G;A(F)(G),G;N	G,a3;a2:C E,8a;A H,16a;O ·gcasmFwdFn11541(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),F
A	l1+12(FP),J
C	E,G
C	m+0(FP),E
a3:K$16,G,G;D	G,G;A(F)(G),G;K	J<<5,G,G;T$32,G,G;D	G,G;A(F)(G),H;K$8,H,G;D	G,G;Z(F)(G),G;P$11,G;j	a6;A	H,68a;K$24,H,G;D	G,G;A(F)(G),J;C E,8a;S(H,J),16a;O ·gcasmFwdFn12019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	32(F),F;A	68a,H;a6:D	H,H;A(F)(H),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12011(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$8,H,G;D	G,G;K$12,H,L;D	L,L;A(F)(G),J;A(F)(L),G;U	G,a0;U	J,a1;K$4,G,G;D	G,G;A(F)(G),H;C E,8a;S(H,J),16a;O ·gcasmFwdFn11828(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;N	F,a2
A E,r0+16(FP)
Y(X)
a0:N	J,a4;a1:C E,8a;O ·gcasmFwdFn11437(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;U	J,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	32(H),H;K$24,E,F;D	F,F;k	f,(H)(F);K$16,E,F;D	F,F;C$7955997337506021380,G;C	G,(H)(F);K$8,E,F;D	F,F;C	f,(H)(F);D	E,F;C$94489280513,G;C	G,(H)(F);R	a5;a4:K$4,J,H;D	H,H;Z(F)(H),H;AL$6,H,a6;C	J,E;a5:
A E,r0+16(FP)
Y(X)
a6:D	J,H;A(F)(H),G;K$1,G,G;A	G,(F)(H);C	J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12391(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;D	H,Q;C	Q,80a;A	J,(M)(Q);K$8,J,V;D	V,V;C	V,72a;K$32,J,d;D	d,d;A(M)(d),d;K	H,d,F;K$8,F,d;D	d,d;Z(M)(d),W;A(M)(V),c;N	W,a0;C$1,W;A	W,(M)(d);a0:
C	E,m+0(FP)
A	H,l0+8(FP)
K$16,H,M;K	H,c,Q;C	J,G;C	H,L;C	M,H;C	Q,J;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn12390(SB)
C	m+0(FP),E
A	40(E),M;N	M,a1;C	32(E),J;C	72a,F;A(J)(F),F
A	l0+8(FP),G
K	G,F,F;K$9,F,G;D	G,G;Z(J)(G),G;U	G,a3;D	F,F;A(J)(F),G;D	G,G;A(J)(G),L;T$1,L,M;A	M,(J)(G);P$1,L;j	a3;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn13802(SB)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(J),J;a3:C	80a,H;A(J)(H),H;K$56,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12394(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;D	H,Q;C	Q,80a;A	J,(M)(Q);K$4,J,V;D	V,V;K$8,J,d;D	d,d;K$32,J,W;D	W,W;C	W,72a;A(M)(W),c;K	H,c,c;K$8,c,g;D	g,g;Z(M)(g),g;A(M)(V),V;A(M)(d),d;P$12,g;j	a0;D	c,g;A(M)(g),c;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
K	H,V,M;C	c,F;C	J,G;C	H,L;C	M,H;C	d,J;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn12379(SB)
C	m+0(FP),E
A	40(E),M;N	M,a1;C	32(E),J;C	72a,F;A(J)(F),F
A	l0+8(FP),G
K	G,F,F;K$9,F,G;D	G,G;Z(J)(G),G;U	G,a3;D	F,F;A(J)(F),G;D	G,G;A(J)(G),L;T$1,L,M;A	M,(J)(G);P$1,L;j	a3;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn13802(SB)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(J),J;a3:C	80a,H;A(J)(H),H;K$56,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12460(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$12,J,G;D	G,G;A(F)(G),G;K$8,J,L;D	L,L;A(F)(L),L;K	H,L,L;K$8,L,M;D	M,M;Z(F)(M),Q;K	H,G,G;P$6,Q;j	a1;D	L,H;A(F)(H),H;K$4,H,L;D	L,L;Z(F)(L),L;AP$6,L,a0;D	H,L;A(F)(L),M;K$1,M,M;A	M,(F)(L);a0:D	G,G;A	H,(F)(G);R	a3;a1:
C	E,m+0(FP)
A	G,56a;D	H,Q;C	Q,64a;A	J,(F)(Q);Z(F)(M),J;N	J,a2;A	L,60a;C E,8a;A H,16a;O ·gcasmFwdFn12086(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;A	60a,L;a2:C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn13655(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),H;A	56a,F;D	F,F;A	E,(H)(F);C	64a,F;A(H)(F),J;a3:K$28,J,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12478(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$4,J,G;D	G,G;A(F)(G),G;K$8,H,L;D	L,L;K	G,H,G;A(F)(L),L;N	L,a0;K$9,G,L;D	L,L;Z(F)(L),L;U	L,a1;D	G,G;A(F)(G),L;D	L,L;A(F)(L),M;T$1,M,Q;A	Q,(F)(L);P$1,M;j	a1
A	H,l0+8(FP)
A	J,l1+12(FP)
D	H,L;A	J,(F)(L);A(F)(G),H;C E,8a;A H,16a;O ·gcasmFwdFn13802(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn12476(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;N	F,a2
A E,r0+16(FP)
Y(X)
a0:D	G,M;C(F)(M),M;K$8,G,G;D	G,G;A(F)(G),G;K$8,L,Q;D	Q,Q;A	G,(F)(Q);D	L,G;C	M,(F)(G);a1:C E,8a;S(H,J),16a;O ·gcasmFwdFn12476(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:
A E,r0+16(FP)
Y(X)

TEXT ·Fn1252(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),L;A	L,76a;T$16,L,M;C	32(E),Q;A	M,80(E);N	J,a0;C	f,H;C$2,J;C$9068725,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;N	M,a2;C	L,E;C	f,H;R	a4;a0:D	H,F;T$12,L,H;A	H,84a;K$20,J,J;A(Q)(F),F;A	F,72a;C E,8a;S(H,J),16a;O ·gcasmFwdFn1296(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;A	72a,H;A	84a,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1298(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;A	E,80a;C	32(G),J;A	76a,F;T$4,F,F;D	F,F;A	E,(J)(F);C	G,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn1293(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;A	80a,H;N	H,a1;C$-1,H;R	a4;a1:A	76a,J;T$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn1294(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	J,E;C	f,H;a4:A	76a,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12724(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$8,J,G;D	G,G;A(F)(G),G;T$1,G,G;K$4,H,H;D	H,H;A(F)(H),H;K$12,H,L;D	L,L;A(F)(L),L;K$20,L,M;D	M,M;A(F)(M),M;P	G,M;AS	a0;K$5,L,G;D	G,G;Z(F)(G),G;AL$6,G,a2;R	a1;a0:C	G,M;a1:K$28,L,G;D	G,G;A(F)(G),G;Ac$2,M,L;K	L<<2,L,L;K	G,L,G;K$11,G,G;D	G,G;Z(F)(G),G;AY$6,G;j	a3;a2:K$24,H,H;D	H,H;A(F)(H),G;u$2147483647,G,G;A	G,(F)(H);R	a4;a3:K$24,H,H;D	H,H;A(F)(H),G;AI$-2147483648,G,G;A	G,(F)(H);a4:K$28,J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12756(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;D	H,L;C	L,64a;A	J,(G)(L);K$4,J,M;D	M,M;K$8,J,Q;D	Q,Q;A(G)(Q),Q;K	Q,H,Q;K$8,Q,V;D	V,V;Z(G)(V),V;A(G)(M),M;P$6,V;w	a3;P$10,V;w	a0;N	V,a1;C E,8a;A H,16a;O ·gcasmFwdFn12086(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),G;C	·_consts+264(SB),L;A(G)(L),L;N	L,a6;R	a1;a0:D	Q,Q;A(G)(Q),Q;K$16,Q,V;D	V,V;Z(G)(V),G;P$6,G;w	a2;a1:C	f,H;C$8850268,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),G;R	a6;a2:K$8,Q,Q;a3:C	M,H;C	Q,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn12754(SB)
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	32(F),G;a6:C	64a,H;A(G)(H),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12880(SB),$128-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$40,H,L;D	L,L;A(G)(L),M;K$16,J,Q;D	Q,Q;A(G)(Q),V;K	V,M,M;D	M,M;A(G)(M),M;N	M,a1
C	E,m+0(FP)
A	J,l1+12(FP)
C	L,112a;C	Q,104a;C	·_consts+616(SB),M;A(G)(M),M;K$4,J,V;D	V,V;A(G)(V),V;K$16,V,d;D	d,d;A(G)(d),d;K$16,M,W;D	W,W;A(G)(W),W;K$12,M,M;D	M,M;A(G)(M),M;K$8,d,c;D	c,c;C(G)(c),c;AI	c,M,M;K	M<<2,W,M;D	M,M;A(G)(M),M;AH$1,M;w	a0;K	W,M,M;K$24,M,g;D	g,g;A(G)(g),g;P	d,g;w	a7
A	H,l0+8(FP)
A	V,72a;A	d,84a;A	W,76a;C	c,88a;R	a8;a0:C	f,F;R	a2;a1:K$28,J,E
A E,r0+16(FP)
Y(X)
a2:N	F,a3;C	f,E;R	a4;a3:D	H,L;C	L,96a;A	J,(G)(L);K$8,J,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),G;C	F,H;C	V,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11831(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a6;C	32(G),H;C	·_consts+264(SB),J;A(H)(J),J;N	J,a5
A	l1+12(FP),J
C	112a,L;C	104a,Q;C	H,G;a4:A(G)(L),H;A(G)(Q),F;K	H,F,H;D	H,H;A	E,(G)(H);R	a1;a5:C	96a,J;A(H)(J),E
A E,r0+16(FP)
Y(X)
a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:C	M,F;R	a2;a8:K$16,M,n;D	n,n;C(G)(n),n;r	c,n;j	a9;U	g,a9;K$16,g,n;D	n,n;A(G)(n),F;K$16,d,n;D	n,n;A(G)(n),n;P	F,n;j	a9;A	M,80a;K$20,g,H;K$20,d,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37983(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;U	E,ab;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	80a,M;C	104a,Q;A	72a,V;A	84a,d;A	76a,W;C	88a,c;C	L,G;C	112a,L;a9:K$12,M,M;D	M,M;A(G)(M),M;AH$1,M;w	aa;K	W,M,M;K$24,M,g;D	g,g;A(G)(g),g;P	d,g;j	a8;R	a7;aa:C	f,F;R	a2;ab:C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
C	104a,Q;A	72a,V;C	L,G;A	80a,M;C	112a,L;R	a7

TEXT ·Fn12899(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;C	·_consts+624(SB),G;C(F)(G),G;r$0,G;AV	a3;K$8,J,G;D	G,G;K$27,J,L;D	L,L;Z(F)(L),L;A(F)(G),G;U	L,a0;K$12,J,L;D	L,L;A(F)(L),L;K	L,H,L;K$8,L,L;D	L,L;C$3,M;A	M,(F)(L);a0:
C	E,m+0(FP)
C	·_consts+632(SB),L;A(F)(L),M;T$1,M,Q;A	Q,(F)(L);P$1,M;j	a1
A	H,l0+8(FP)
A	G,68a;C	·_consts+632(SB),J;C$65536,G;A	G,(F)(J);t	120(E),(J,F);C	712(J),J;C	E,H;C	F,E;O(J)
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),H
A	68a,G;a1:C	·_consts+640(SB),L;Z(F)(L),F;P$1,F;j	a4;C	G,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn12112(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a2;C	f,E
A E,r0+16(FP)
Y(X)
a2:
A E,r0+16(FP)
Y(X)
a3:K$28,J,G;a4:C	G,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn12906(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;D	H,Q;C	Q,80a;A	J,(M)(Q);K$4,J,V;D	V,V;A(M)(V),V;K	V,H,V;K$8,V,d;D	d,d;Z(M)(d),d;P$12,d;j	a0;K$8,J,d;D	d,d;D	V,W;A(M)(d),d;A(M)(W),V;R	a1;a0:K$8,J,W;D	W,W;A(M)(W),M;P$10,d;j	a2;C	M,d;a1:C$1,F;C	J,G;C	H,L;C	V,H;C	d,J;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn12598(SB)
C	m+0(FP),M
A	40(M),Q;N	Q,a3;C	32(M),H;R	a5;a2:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	V,76a;A	M,72a;C$8,H;C$8884338,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13870(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3;A	76a,H;A	72a,J;C$1,F
A	l1+12(FP),G
A	l0+8(FP),L
C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn12716(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(M),H;a5:C	80a,J;A(H)(J),H;K$28,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1297(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),L;A	80(E),M;A	M,68a;T$16,M,G;A	G,80(E);D	H,Q;A(L)(Q),Q;U	Q,a0;D	Q,V;Z(L)(V),V;N	V,a2;a0:K$4,H,J;D	J,J;A(L)(J),H;N	H,a1;C	f,H;R	a5;a1:C E,8a;A H,16a;O ·gcasmFwdFn11471(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;A	68a,M;C	E,H;C	J,E;R	a5;a2:K$4,H,V;D	V,V;A(L)(V),V;D	G,d;A	Q,(L)(d);T$12,M,Q;D	Q,Q;T$4,M,H;P$0,V;C$9844351,M;AB	NE,V,M,M;A	M,(L)(Q);C	f,J;C$8607161,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13850(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;U	M,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(L),H;A	68a,J;T$4,J,F;D	F,F;A(H)(F),H;C	L,E;C	J,M;a5:A	M,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn13209(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;K$4,H,J;D	J,J;A(E)(J),F;u$1023,F,G;A	G,(E)(J);C	·_consts+648(SB),J;A(E)(J),J;P$524288,J;Ad	a0;C	·_consts+656(SB),J;A(E)(J),J;y$8,F,$24,F;u$4194300,F,F;K	F,J,F;D	F,G;A(E)(G),G;u$-4,G,G;P	G,H;j	a3;R	a1;a0:y$10,F,$20,H;C	·_consts+672(SB),J;A(E)(J),G;A	H,(E)(J);C	·_consts+680(SB),H;A(E)(H),J;T$1,J,J;A	J,(E)(H);C	·_consts+656(SB),H;A(E)(H),H;y$8,F,$24,J;u$4194300,J,J;K	J,H,H;D	H,H;Ac$2,G,J;AI$1,J,J;A	J,(E)(H)
Y(X)
a1:C	·_consts+672(SB),H;A(E)(H),G;T	J,F,J;Al$2,J,$30,J;A	J,(E)(H);C	·_consts+680(SB),H;A(E)(H),J;T$1,J,J;A	J,(E)(H);D	F,H;Ac$2,G,J;AI$1,J,J;A	J,(E)(H)
Y(X)
a2:C	G,F;a3:K$2097152,F,G;C	·_consts+664(SB),L;K	L,F,F;D	F,F;A(E)(F),F;u$-4,F,F;P	F,H;j	a2;C	G,F;R	a1

TEXT ·Fn13238(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;D	J,L;A(G)(L),M;K$48,M,M;D	M,M;A(G)(M),M;U	M,a2;C	L,80a;U	F,a0;K$12,M,M;D	M,M;A(G)(M),M;K$5,M,M;D	M,M;Z(G)(M),G;AL$4,G,a1;a0:C E,8a;O ·gcasmFwdFn11442(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a3;A	E,76a;C	E,J;C	H,E;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13459(SB)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),H;C	80a,J;A(H)(J),J;D	J,F;A(H)(F),G;K$1,G,G;A	G,(H)(F);A	76a,E;K$64,E,F;D	F,F;C$23707200,G;A	G,(H)(F);K$56,E,F;D	F,F;C$776,G;A	G,(H)(F);K$48,E,F;D	F,F;A	J,(H)(F)
A E,r0+24(FP)
Y(X)
a1:C	f,H;C$8989364,J;C	f,F;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a3;C	f,E
A E,r0+24(FP)
Y(X)
a2:C	f,H;C$8642691,J;C	f,F;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn13341(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),L;K$8,H,M;D	M,M;C	M,80a;Z(L)(M),Q;AL$2,Q,a0
A	J,l1+12(FP)
A	F,l2+16(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13267(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a5;C	32(E),L
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
a0:D	H,M;C	M,72a;A(L)(M),Q;K$1,Q,Q;A	Q,(L)(M);C	F,G;C	J,F;C$309,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13340(SB)
C	m+0(FP),E
A	40(E),L;N	L,a5;C	32(E),J;C	72a,F;A(J)(F),G;T$1,G,L;A	L,(J)(F);P$1,G;w	a4
A	l0+8(FP),F
K$4,F,G;D	G,G;A(J)(G),G;P$26,G;j	a1;K$17,F,F;D	F,F;Z(J)(F),F;AL$1,F,a3;C	80a,F;A(J)(F),H;K$4,H,F;D	F,F;A(J)(F),G;R	a2;a1:C	F,H;a2:C$-1008,J;AY	J,G;j	a3;C E,8a;A H,16a;O ·gcasmFwdFn13207(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5;a3:
Y(X)
a4:
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn13315(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5
Y(X)
a5:
Y(X)

TEXT ·Fn13504(SB),$64-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;T$32,L,M;A	M,80(E);K$16,H,Q;D	Q,Q;A(G)(Q),Q;P	Q,F;j	a0;K$20,H,H;D	H,H;A(G)(H),H;R	ag;a0:N	J,a1;C	f,H;R	ag;a1:C	·_consts+64(SB),F;T$4,L,Q;A(G)(F),F;N	F,a2;P$4,L;j	a4;C$9844351,F;R	a9;a2:K$12,F,V;D	V,V;A(G)(V),V;D	V,d;Z(G)(d),d;P$1,d;w	a6;D	F,F;A(G)(F),F;K$24,F,W;D	W,W;Z(G)(W),W;u$252,W,W;P$204,W;j	a3;C	·_consts+688(SB),W;A(G)(W),W;K$16,F,F;D	F,F;A(G)(F),F;K	F<<2,W,F;D	F,F;A(G)(F),V;D	V,F;Z(G)(F),d;a3:T$1,d,F;u$255,F,F;P$1,F;Af	a6;P$4,L;w	a5;a4:D	Q,F;C$9844351,Q;A	Q,(G)(F);C$9844351,F;R	a9;a5:C$9844351,F;R	a9;a6:K$12,V,F;D	F,F;A(G)(F),F;P$4,L;w	a7;D	Q,Q;P$0,F;C$9362338,V;C$9844351,d;AB	NE,V,d,V;A	V,(G)(Q);a7:N	F,a8;C$9844351,F;R	a9;a8:K$4,F,F;D	F,F;A(G)(F),F;K$20,F,F;a9:T$4,L,Q;D	Q,Q;C	·_consts+64(SB),V;A(G)(Q),Q;A(G)(V),V;N	V,aa;C	f,V;R	af;aa:K$12,V,d;D	d,d;A(G)(d),d;D	d,W;Z(G)(W),W;P$1,W;w	ac;D	V,V;A(G)(V),V;K$24,V,c;D	c,c;Z(G)(c),c;u$252,c,c;P$204,c;j	ab;C	·_consts+688(SB),c;A(G)(c),c;K$16,V,V;D	V,V;A(G)(V),V;K	V<<2,c,V;D	V,V;A(G)(V),d;D	d,V;Z(G)(V),W;ab:P$1,W;j	ad;ac:K$8,d,V;D	V,V;A(G)(V),V;K$20,V,V;R	af;ad:P$2,W;j	ae;K$8,d,V;D	V,V;A(G)(V),V;K$20,V,d;P$0,V;C$8749315,V;AB	NE,d,V,V;R	af;ae:C	f,V;af:
C	E,m+0(FP)
A	L,52a;T$20,L,d;D	d,d;A	J,(G)(d);T$24,L,d;D	d,d;A	V,(G)(d);T$28,L,L;D	L,L;A	Q,(G)(L);D	M,L;A	F,(G)(L);C$8987082,H;C	M,J;C E,8a;S(H,J),16a;O ·Fn13878(SB)
C	m+0(FP),F
A	40(F),G;N	G,ah;C	F,E;A	52a,L;C	f,H;ag:A	L,80(E);C	H,E
A E,r0+24(FP)
Y(X)
ah:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn13518(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;Ar	a0;C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;A(G)(F),L;U	L,a2
C	E,m+0(FP)
A	H,l0+8(FP)
C	F,64a;R	a4;a0:O Hp2(SB);a1:AT$0;R	a1;a2:K$8,H,H;D	H,H;A	f,(G)(H);C	f,(G)(F);A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a3:
A	l0+8(FP),H
C	64a,F;A	56a,L;C	J,G;a4:D	L,M;A(G)(M),M;A	M,56a;K$16,H,Q;D	Q,Q;A(G)(Q),Q;U	Q,a5;t	56(E),(G,V);r	V,Q;AF	aa;K	Q<<4,G,G;t(G),(G,z);C	Ty3(SB),Q;r	Q,G;j	a9;A	L,60a;C(z),J;K$8,L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a8;C	32(E),G
A	l0+8(FP),H
C	64a,F;A	60a,L;A	56a,M;a5:K$20,H,J;D	J,J;Z(G)(J),J;U	J,a6;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;R	a7;a6:C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a8;C	32(E),J;a7:A	56a,H;N	H,a3
A	l0+8(FP),H
C	64a,F;C	J,G;R	a2;a8:
Y(X)
a9:C	G,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);AT$0

TEXT ·Fn1357(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,64a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),M;N	M,a2;K$16,H,M;D	M,M;A(G)(M),M;T$16,M,Q;D	Q,V;A(G)(V),V;N	V,a0;K$16,M,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),L;D	F,M;A	L,(G)(M);C	f,H;C$9202913,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;R	a3;a0:
A	J,l1+12(FP)
A	Q,68a;D	V,J;A(G)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn15381(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;N	E,a1;C	J,E;C$11,H;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	F,G;R	a3;a1:C	E,H;A	68a,F;C	J,E
A	l1+12(FP),J
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1735(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;R	a3;a2:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a4;C	H,G;a3:A	64a,E;A	E,80(G)
Y(X)
a4:
Y(X)

TEXT ·Fn13602(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$24,H,F;D	F,F;A(J)(F),F;K$16,H,G;D	G,G;A(J)(G),J;An	J,J;y$30,J,$1,J;T	J,F,J;Ac$4,J,J;K$48,J,H;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a0;A	E,60a;C	32(J),F;K$16,E,G;D	G,G;C	G,64a
A	l0+8(FP),L
A	L,(F)(G);D	E,G;C$34359738369,M;C	M,(F)(G);K$12,E,G;D	G,G;A	f,(F)(G);K$24,E,G;D	G,G;A	f,(F)(G);K$280,L,G;D	G,G;A(F)(G),G;K$20,E,L;D	L,L;A	G,(F)(L);C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn13595(SB)
C	m+0(FP),J
A	40(J),F;U	F,a1;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(J),H
A	l0+8(FP),J
K$19,J,J;D	J,J;Z(H)(J),J;AL$6,J,a2;C	64a,J;A(H)(J),J;K$24,J,J;D	J,J;A(H)(J),J;A	60a,E;K	J<<4,E,J;K$40,J,J;D	J,J;C	f,(H)(J);R	a3;a2:A	60a,E;a3:
A E,r0+16(FP)
Y(X)

TEXT ·Fn13603(SB),$16-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),E;K$16,H,F;D	F,F;A(E)(F),F;K$18,F,G;D	G,G;Z(E)(G),G;AL$5,G,a0;K$24,F,F;D	F,F;A(E)(F),G;U	G,a0;K$40,H,H;C	f,G;R	a2;a0:
Y(X)
a1:K$16,H,H;a2:U	J,a3;D	H,L;Z(E)(L),L;U	L,a4;K$4,H,L;D	L,L;A(E)(L),M;AI$2,M,M;A	M,(E)(L);R	a4;a3:K$4,H,L;D	L,L;A(E)(L),M;u$-3,M,M;A	M,(E)(L);a4:K$1,G,G;A(E)(F),L;P	G,L;AS	a1;R	a0

TEXT ·Fn13701(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$16,H,F;D	F,F;A(J)(F),F;U	F,a0;K$20,H,G;R	a1;a0:C$1,E
A E,r0+16(FP)
Y(X)
a1:D	G,L;Z(J)(L),L;T$123,L,M;u$255,M,M;P$181,M;Ad	a6;T$58,L,L;u$255,L,M;P$38,M;AS	a2;D	L,L;C$541165879423,M;Ag	L,M,L;AL$0,L,a3;R	a4;a2:C$541165879423,M;a3:K$1,G,G;K	H,F,L;K$20,L,L;P	G,L;AS	a1;R	a5;a4:C	f,E;R	a7;a5:C$1,E;R	a7;a6:C	f,E;a7:
A E,r0+16(FP)
Y(X)

TEXT ·Fn13753(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;K$4,H,M;D	M,M;C	M,72a;A(L)(M),Q;K$8,H,V;D	V,V;A(L)(V),d;P	Q,d;AR	a0;K$12,H,G;D	G,G;A(L)(G),G;R	a1;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
K$16,d,F;A	F,(L)(V);K$12,H,M;D	M,M;C	M,64a;A(L)(M),M;D	H,Q;A(L)(Q),J;C	M,H;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11467(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a3;C	32(L),G;C	64a,M;A	E,(G)(M);C	72a,M;A(G)(M),Q
A	l0+8(FP),H
A	l1+12(FP),J
C	E,F;C	L,E;C	G,L;C	F,G;a1:D	H,V;A(L)(V),F;U	F,a2;C	L,80a;AQ	Q,G,F,H;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	80a,L;C	72a,M;a2:A(L)(M),E;K$1,E,H;A	H,(L)(M)
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn13769(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,G;D	G,G;Z(F)(G),G;K$28,J,L;D	L,L;Z(F)(L),L;P	G,L;j	a6;N	G,a3;K$20,H,H;D	H,H;A(F)(H),H;K$20,J,J;D	J,J;A(F)(J),J;P	H,J;w	a2;K$16,H,G;D	G,G;A(F)(G),G;K$16,J,L;D	L,L;A(F)(L),L;P	G,L;j	a1;U	G,a0;K$20,H,H;K$20,J,J;R	aa;a0:C	f,E;R	a8;a1:C	f,H;R	a7;a2:C$1,E
A E,r0+16(FP)
Y(X)
a3:P$1,G;w	a5;P$2,G;j	a4;D	H,H;A(F)(H),H;D	J,J;A(F)(J),J;P	H,J;AD	EQ,H;R	a7;a4:C	f,H;R	a7;a5:D	H,H;A(F)(H),H;D	J,J;A(F)(J),J;P	H,J;AD	EQ,E
A E,r0+16(FP)
Y(X)
a6:C	f,H;a7:C	H,E
A E,r0+16(FP)
Y(X)
a8:P$0,E;AD	EQ,E
A E,r0+16(FP)
Y(X)
a9:T$1,G,G;K$1,H,H;K$1,J,J;aa:D	H,L;Z(F)(L),L;D	J,M;Z(F)(M),M;P	L,M;j	ab;P$1,G;j	a9;C	f,E;R	a8;ab:T	M,L,E;R	a8

TEXT ·Fn13841(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;T$36,H,L;D	L,L;T$56,H,M;A	M,80a;A(G)(L),L;U	L,a0;T$40,H,Q;D	Q,Q;A(G)(Q),Q;K$16,Q,Q;Ac$5,L,L;R	a3;a0:C	M,H;C E,8a;A H,16a;O ·gcasmFwdFn13316(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;A	80a,H;C E,8a;A H,16a;O ·gcasmFwdFn13313(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1
Y(X)
a1:
Y(X)
a2:T$32,L,L;K$32,Q,Q;a3:T$8,Q,V;D	V,V;Z(G)(V),V;U	V,a4;A	Q,84a;A	L,76a;D	Q,L;A(G)(L),G;Ac$3,G,H;AI$1,M,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13817(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),G
A	l0+8(FP),H
A	76a,L;A	80a,M;A	84a,Q;a4:P$32,L;j	a2;R	a0

TEXT ·Fn13856(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;A	80(E),L;A	L,72a;T$16,L,M;A	M,80(E);T$8,L,M;D	M,M;C	M,80a;C	f,(G)(M);T$8,L,G;C	H,J;C	f,F;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13854(SB)
C	m+0(FP),E
A	40(E),G;N	G,a0;C	32(E),F;C	80a,G;A(F)(G),L;K$16,L,M;D	M,M;A(F)(M),M;K	M,L,L;K$20,L,L;D	L,L;k	f,(F)(L);A(F)(G),G;K$16,G,L;D	L,L;C	·_consts+696(SB),M;A(F)(M),M;t	56(E),(Q,V);A(F)(L),J;r	V,M;AF	a4;K	M<<4,Q,F;t(F),(F,z);C	Ty4(SB),H;r	H,F;j	a3;A	G,76a;C(z),F;K$20,G,H;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a0;C	32(E),J;A	76a,H;K$4,H,F;D	F,F;Z(J)(F),F;AP$6,F,a2;D	H,F;A(J)(F),G;T$1,G,L;A	L,(J)(F);P$1,G;j	a2;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;U	F,a1;a0:
Y(X)
a1:C	J,E;a2:A	72a,H;A	H,80(E)
Y(X)
a3:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);AT$0

TEXT ·Fn13878(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,92a;T$16,L,M;A	M,96a;A	M,80(E);T$4,L,L;D	L,L;A	J,(G)(L);C	J,F;C	H,J;C	f,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13851(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;A	E,100a;C	32(G),L;A	96a,M;D	M,Q;A	E,(L)(Q);C	·_consts+704(SB),Q;A(L)(Q),H;C	G,E;C	f,J;C$9204975,F;C	M,G;C E,8a;A H,16a;C J,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);A 40a,E
C	m+0(FP),E
A	40(E),L;N	L,a1;C	32(E),J;A	100a,H;K$4,H,F;D	F,F;A(J)(F),F;AP$6,F,a3;D	H,G;A(J)(G),L;T$1,L,M;A	M,(J)(G);P$1,L;j	a3;AL$7,F,a0;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
R	a3;a0:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:
Y(X)
a2:C	J,E;a3:A	92a,H;A	H,80(E)
Y(X)

TEXT ·Fn13880(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,92a;T$16,L,M;A	M,96a;A	M,80(E);T$4,L,L;D	L,L;A	J,(G)(L);C	J,F;C	H,J;C	f,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13851(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;A	E,100a;C	32(G),L;A	96a,M;D	M,Q;A	E,(L)(Q);C	·_consts+712(SB),Q;A(L)(Q),H;C	G,E;C	f,J;C$9204975,F;C	M,G;C E,8a;A H,16a;C J,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);A 40a,E
C	m+0(FP),E
A	40(E),L;N	L,a1;C	32(E),J;A	100a,H;K$4,H,F;D	F,F;A(J)(F),F;AP$6,F,a3;D	H,G;A(J)(G),L;T$1,L,M;A	M,(J)(G);P$1,L;j	a3;AL$7,F,a0;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
R	a3;a0:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:
Y(X)
a2:C	J,E;a3:A	92a,H;A	H,80(E)
Y(X)

TEXT ·Fn13895(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),F;A	80(E),G;A	G,72a;T$32,G,G;A	G,76a;A	G,80(E);D	H,G;C	G,80a;A(F)(G),F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13421(SB);C 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;CBNZ	E,a0;C$49152,E;R	a1;a0:C$49151,L;r	L,E;Af	a2;a1:C	·_consts+720(SB),H;C	E,(G)(H);C	f,E;R	a5;a2:C	80a,L;A(G)(L),L;A	72a,M;T$16,M,Q;D	Q,Q;C	E,(G)(Q);T$24,M,M;D	M,M;C$49152,Q;C	Q,(G)(M);A	76a,M;D	M,Q;A	L,(G)(Q);C	F,E;C$2,H;C$9723871,J;C	M,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13870(SB)
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:C	f,E
A E,r0+32(FP)
Y(X)
a4:C	G,F;C$-1,E;a5:A	72a,H;A	H,80(F)
A E,r0+32(FP)
Y(X)

TEXT ·Fn13942(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;K$20,H,L;D	L,L;A(G)(L),L;K$100,L,M;D	M,M;C	M,88a;A(G)(M),H;N	H,a0;A	L,76a;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11473(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),H;A	76a,J;K$104,J,J;D	J,J
A	l2+16(FP),F
A	F,(H)(J);C	88a,J;A	E,(H)(J);C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
K$104,L,L;D	L,L;C	L,80a;A(G)(L),G;K	F,G,F;K$1,F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11469(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:C	32(F),G;C	88a,L;A	E,(G)(L)
A	l2+16(FP),H
U	H,a3;C	G,96a;C	80a,L;A(G)(L),G;K	E,G,G;C	F,E
A	l1+12(FP),J
C	H,F;C	G,H;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l2+16(FP),H
C	96a,G;C	88a,L;a3:C	80a,J;A(G)(J),F;K	H,F,H;A	H,(G)(J);A(G)(L),J;K	J,H,H;D	H,H;k	f,(G)(H);C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn14071(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;AP$31,H,a0;C	32(E),F;C	·_consts+736(SB),G;A(F)(G),G;P	G,H;Ar	a1;a0:AL$31,H,a3;C	f,E;R	a9;a1:C	·_consts+744(SB),G;A(F)(G),G;U	G,a3;Ac$2,H,L;K	L<<2,L,L;K	G,L,G;D	G,L;A(F)(L),L;AP$31,L,a2;C	L,H;R	a3;a2:K$8,G,G;D	G,G;Z(F)(G),G;P$1,G;w	aa;a3:
C	E,m+0(FP)
A	80(E),F;A	F,68a;T$32,F,G;A	G,80(E);T$24,F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37746(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a4;A	68a,H;R	a6;a4:A	68a,H;T$24,H,J;D	J,J;Z(G)(J),J;P$2,J;w	a5;C$59,E;R	a6;a5:T$16,H,J;D	J,J;Z(G)(J),J;C$36,L;AY	L,J;w	a7;C$59,E;a6:C	·_consts+728(SB),J;A	E,(G)(J);C	f,E;R	a8;a7:C$1,E;a8:A	H,80(F);a9:
A E,r0+16(FP)
Y(X)
aa:C	·_consts+728(SB),H;C$8,J;A	J,(F)(H);C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn14105(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),M;A	M,96a;T$16,M,Q;A	Q,80(E);T$4,M,J;C$28254700,F;C$28254704,G;C$1,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn14097(SB);A 40a,E
C	m+0(FP),M
C	32(M),Q;AH$1,E;j	a0;C	·_consts+728(SB),G;C$44,L;A	L,(Q)(G)
A	l1+12(FP),J
C	M,L;C$-1,E;R	a4;a0:C	·_consts+752(SB),L;A(Q)(L),F;A	80(M),L;A	L,92a;T$64,L,G;A	G,100a;A	G,80(M);C	E,H;C	f,J;C	M,E;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37751(SB);A 32a,E
C	m+0(FP),L
C	32(L),M;U	E,a1;C	·_consts+728(SB),G;A	E,(M)(G)
A	l1+12(FP),J
A	92a,G;C$-1,E;R	a3;a1:
A	l1+12(FP),J
K$24,J,G;D	G,G;C	f,(M)(G);A	92a,G;T$40,G,Q;D	Q,Q;C(M)(Q),Q;K$16,J,V;D	V,V;C	Q,(M)(V);T$56,G,Q;D	Q,Q;C(M)(Q),Q;K$8,J,V;D	V,V;C	Q,(M)(V);A	100a,Q;D	Q,Q;C(M)(Q),Q;D	J,V;C	Q,(M)(V);K$32,J,Q;D	Q,Q;C	f,(M)(Q);K$40,J,Q;D	Q,Q;C	f,(M)(Q);K$56,J,Q;D	Q,Q;C	f,(M)(Q);T$32,G,Q;D	Q,Q;C(M)(Q),Q;K$48,J,V;D	V,V;C	Q,(M)(V);K$64,J,Q;D	Q,Q;C	f,(M)(Q);K$100,J,Q;D	Q,Q;A	f,(M)(Q);K$84,J,Q;D	Q,Q;A	f,(M)(Q);T$8,G,Q;D	Q,Q;C(M)(Q),Q;K$104,J,V;D	V,V;T$16,G,d;D	d,d;K$88,J,W;D	W,W;T$24,G,c;D	c,c;K$72,J,g;D	g,g;K$80,J,n;D	n,n;K$96,J,AA;D	AA,AA;K$112,J,v;D	v,v;K$140,J,q;D	q,q;K$132,J,s;D	s,s;K$124,J,AE;D	AE,AE;K$116,J,AM;D	AM,AM;T$48,G,Ah;D	Ah,Ah;Ag$1,Q,Aq;C$-8543223759426509416,At;UMULH	At,Aq,Aq;Ag$28,Aq,Aq;C$1000000000,R24;MSUB	Aq,Q,R24,Q;C	Aq,(M)(V);C(M)(d),V;Ag$1,V,d;UMULH	At,d,d;Ag$28,d,d;MSUB	d,V,R24,V;C	d,(M)(W);C(M)(c),d;Ag$1,d,W;UMULH	At,W,W;Ag$28,W,W;MSUB	W,d,R24,d;C	W,(M)(g);A	d,(M)(n);A	V,(M)(AA);A	Q,(M)(v);A	f,(M)(q);C	f,(M)(s);C	f,(M)(AE);C	f,(M)(AM);Z(M)(Ah),Q;T$2,Q,Q;u$255,Q,Q;P$5,Q;Af	a2;C	f,E;R	a3;a2:C	·_consts+760(SB),V;K	Q<<1,V,Q;D	Q,Q;AC(M)(Q),Q;K$24,J,V;D	V,V;A	Q,(M)(V);C	f,E;a3:A	G,80(L);a4:A	96a,G;A	G,80(L);U	E,a5;C$-1,E;R	a6;a5:C	L,E
A	l0+8(FP),H
C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn14103(SB)
C	m+0(FP),G
A	40(G),G;N	G,a7;C	f,E;a6:
A E,r0+16(FP)
Y(X)
a7:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn14119(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	a7;a0:C	32(E),F;T$32,J,J;A	J,80(E);C	·_consts+768(SB),J;Z(F)(J),G;N	G,a3
C	E,m+0(FP)
A	H,l0+8(FP)
C$1,G;k	G,(F)(J);t	120(E),(J,F);C	480(J),J;C	E,H;C	F,E;O(J)
C	m+0(FP),J
C	32(J),F;CBZ	E,a1;C	·_consts+776(SB),H;C(F)(H),G;AI	E,G,G;C	G,(F)(H);C	J,E;C E,8a;O ·gcasmFwdFn14118(SB)
C	m+0(FP),E
A	40(E),H;N	H,a4;C	32(E),F;C	E,J;a1:C	·_consts+784(SB),G;A(F)(G),G;U	G,a2;t	56(J),(F,L);r	L,G;AF	a6;K	G<<4,F,F;t(F),(E,z);C	Ty3(SB),H;r	H,E;j	a5;C(z),F;C	J,E
A	l0+8(FP),H
O(F)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),F;a2:C	·_consts+768(SB),E;k	f,(F)(E);C	J,E;a3:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a4:
Y(X)
a5:C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn1413(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;N	H,a0;C	f,G;R	a2;a0:D	H,G;A(F)(G),G;N	G,a1;C	f,G;R	a2;a1:D	G,G;A(F)(G),G;a2:
C	E,m+0(FP)
U	G,a5
A	H,l0+8(FP)
A	G,84a;K$32,H,L;D	L,L;A(F)(L),L;C	·_consts+40(SB),M;A(F)(M),M;P	L,M;w	a4;K$16,M,Q;D	Q,Q;Z(F)(Q),Q;AL$0,Q,a8;K$312,L,Q;D	Q,Q;A(F)(Q),Q;U	Q,a3;K$328,L,L;D	L,L;A(F)(L),L;T$1,Q,Q;R	ad;a3:C	f,Q;R	a9;a4:C	·_consts+48(SB),L;A(F)(L),F;R	a7;a5:C$11,H;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),F
A	40(F),F;N	F,a6;C$-1,E
A E,r0+16(FP)
Y(X)
a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:
A	J,l1+12(FP)
C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11547(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a6;C	32(E),Q
A	l1+12(FP),V
D	V,V;A(Q)(V),V;A	84a,d;K$48,d,d;D	d,d;A(Q)(d),F;T$16,V,J
A	l0+8(FP),H
C	f,G;C	f,L;C$10399776,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn1672(SB)
C	m+0(FP),Q
A	40(Q),Q;N	Q,a6;C	f,E
A E,r0+16(FP)
Y(X)
a8:K$8,L,L;D	L,L;A(F)(L),L;P	M,L;AD	EQ,Q;w	a9;N	L,a8;a9:AL$0,Q,aa;C$27973228,L;R	ab;aa:C$27973164,L;ab:D	L,L;A(F)(L),F;R	a7;ac:K$4,L,L;T$1,Q,Q;ad:D	L,V;A(F)(V),V;P	M,V;AD	EQ,V;w	ae;N	Q,ac;C	V,Q;R	a9;ae:C	V,Q;R	a9

TEXT ·Fn1414(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;N	H,a0;C	f,G;R	a2;a0:D	H,G;A(F)(G),G;N	G,a1;C	f,G;R	a2;a1:D	G,G;A(F)(G),G;a2:
C	E,m+0(FP)
U	G,a5
A	H,l0+8(FP)
A	G,84a;K$32,H,L;D	L,L;A(F)(L),L;C	·_consts+40(SB),M;A(F)(M),M;P	L,M;w	a4;K$16,M,Q;D	Q,Q;Z(F)(Q),Q;AL$0,Q,a8;K$312,L,Q;D	Q,Q;A(F)(Q),Q;U	Q,a3;K$328,L,L;D	L,L;A(F)(L),L;T$1,Q,Q;R	ad;a3:C	f,Q;R	a9;a4:C	·_consts+48(SB),L;A(F)(L),F;R	a7;a5:C$11,H;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),F
A	40(F),F;N	F,a6;C$-1,E
A E,r0+16(FP)
Y(X)
a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:
A	J,l1+12(FP)
C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11547(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a6;C	32(E),Q
A	l1+12(FP),V
D	V,V;A(Q)(V),V;A	84a,d;K$36,d,d;D	d,d;A(Q)(d),F;T$16,V,J
A	l0+8(FP),H
C	f,G;C	f,L;C$10399800,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn1672(SB)
C	m+0(FP),Q
A	40(Q),Q;N	Q,a6;C	f,E
A E,r0+16(FP)
Y(X)
a8:K$8,L,L;D	L,L;A(F)(L),L;P	M,L;AD	EQ,Q;w	a9;N	L,a8;a9:AL$0,Q,aa;C$27973228,L;R	ab;aa:C$27973164,L;ab:D	L,L;A(F)(L),F;R	a7;ac:K$4,L,L;T$1,Q,Q;ad:D	L,V;A(F)(V),V;P	M,V;AD	EQ,V;w	ae;N	Q,ac;C	V,Q;R	a9;ae:C	V,Q;R	a9

TEXT ·Fn14156(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;D	J,L;A(G)(L),L;D	F,M;A(G)(M),M;P	L,M;AB	LT,L,M,L;C$76695842,M;P	M,L;Ar	a0;C	E,G;R	a4;a0:K$4,H,M;D	M,M;A(G)(M),G;P	G,L;Ar	a1
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
K$1,L,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn31607(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;N	E,a3;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
a1:C	H,G;C	J,H;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn31595(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a6;U	E,a2;AH$2,E;j	a4;C	G,E;C$9722699,H;C E,8a;A H,16a;O ·gcasmFwdFn14149(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6;O Hp2(SB);R	a9;a2:
Y(X)
a3:AH$2,E;w	a5;C	F,G;a4:C	G,E;C E,8a;O ·gcasmFwdFn14151(SB)
C	m+0(FP),H
A	40(H),H;N	H,a6;O Hp2(SB);R	a8;a5:C	F,E;C$9722699,H;C E,8a;A H,16a;O ·gcasmFwdFn14149(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6;O Hp2(SB);R	a7;a6:
Y(X)
a7:R	a7;a8:R	a8;a9:R	a9

TEXT ·Fn14157(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;D	J,L;A(G)(L),L;D	F,M;A(G)(M),M;P	L,M;AB	LT,L,M,L;C$76695842,M;P	M,L;Ar	a0;C	E,G;R	a4;a0:K$4,H,M;D	M,M;A(G)(M),G;P	G,L;Ar	a1
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
K$1,L,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn31607(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;N	E,a3;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
a1:C	H,G;C	J,H;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn31623(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a6;U	E,a2;AH$2,E;j	a4;C	G,E;C$9722699,H;C E,8a;A H,16a;O ·gcasmFwdFn14149(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6;O Hp2(SB);R	a9;a2:
Y(X)
a3:AH$2,E;w	a5;C	F,G;a4:C	G,E;C E,8a;O ·gcasmFwdFn14151(SB)
C	m+0(FP),H
A	40(H),H;N	H,a6;O Hp2(SB);R	a8;a5:C	F,E;C$9722699,H;C E,8a;A H,16a;O ·gcasmFwdFn14149(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6;O Hp2(SB);R	a7;a6:
Y(X)
a7:R	a7;a8:R	a8;a9:R	a9

TEXT ·Fn14163(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),F;P$0,F;AV	a0;C	f,L;R	a1;a0:K$12,H,G;D	G,G;A(J)(G),G;D	G,L;D(J)(L),L;P$1,F;w	a1;K$4,G,M;D	M,M;D(J)(M),M;AI	M<<28,L,L;P$2,F;w	a1;K$8,G,F;D	F,F;D(J)(F),F;AI	F<<56,L,L;a1:K$8,H,H;D	H,H;A(J)(H),H;P$1,H;j	a2;C	f,H;T	L,H,H;AI$-9223372036854775808,H,H;R	a3;a2:u$9223372036854775807,L,H;a3:C	H,E
C E,r0+16(FP)
Y(X)

TEXT ·Fn1422(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;U	F,a0;C	f,H;C$8989971,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn11444(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;A	E,84a;C	f,J;C$112,F;C	E,G;C	H,E;C	G,H;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
C	m+0(FP),E
A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn13459(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),G
A	l1+12(FP),L
D	L,L;A(G)(L),M;D	M,Q;A(G)(Q),V;K$1,V,V;A	V,(G)(Q);A	84a,Q;K$56,Q,V;D	V,V;C$776,d;A	d,(G)(V);K$48,Q,V;D	V,V;A	M,(G)(V);K$64,Q,M;D	M,M;C$10398936,V;A	V,(G)(M);A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),H;K$52,H,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a4;K	G<<4,L,G;t(G),(G,z);C	Ty5(SB),L;r	L,G;j	a3;C(z),G;K$80,Q,F;C	f,J;O(G)
C	m+0(FP),G
A	40(G),G;U	G,a2;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:A	84a,E
A E,r0+24(FP)
Y(X)
a3:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);AT$0

TEXT ·Fn14437(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	aa;a0:T$32,F,F;A	F,80(E);N	J,a1;C	f,H;R	a7;a1:
C	E,m+0(FP)
A	J,l1+12(FP)
D	J,F;Z(L)(F),F;N	F,a2;C$1,F;R	a3;a2:
A	H,l0+8(FP)
K$1,J,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),L;K$2,E,F;C	J,E
A	l0+8(FP),H
A	l1+12(FP),J
a3:D	H,G;A(L)(G),G;D	G,G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),L;r	L,G;j	a8;C(z),G;C	F,J;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),H
A	l1+12(FP),J
C	f,G;R	a6;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:K$1,G,G;a6:K	J,G,L;D	L,L;Z(H)(L),L;K	E,G,M;D	M,M;k	L,(H)(M);N	L,a5;C	E,H;C	F,E;a7:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a8:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn14440(SB),$16-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a0;U	J,a0;C	32(E),E;D	J,F;Z(E)(F),F;U	F,a1;K$1,J,J;C$19,G;R	a3;a0:
Y(X)
a1:D	H,H;k	f,(E)(H);R	a0;a2:T$1,G,G;K$1,H,H;K$1,J,J;a3:D	H,L;k	F,(E)(L);D	J,F;Z(E)(F),F;U	F,a4;P$1,G;j	a2;K$1,H,H;R	a1;a4:K$1,H,H;R	a1

TEXT ·Fn14470(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	a4;a0:C	32(E),M;T$32,L,L;A	L,80(E);C	·_consts+792(SB),L;K	H,L,L;D	L,L;A(M)(L),H;D	H,L;A(M)(L),L;D	L,L;A(M)(L),L;t	56(E),(M,Q);r	Q,L;AF	a3;K	L<<4,M,L;t(L),(L,z);C	Ty4(SB),M;r	M,L;j	a2
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C(z),F;C$24,J;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a1;C	f,E
A E,r0+24(FP)
Y(X)
a1:C	32(F),H;K$20,E,J;D	J,J;A	f,(H)(J);K$12,E,G;D	G,G;C	f,(H)(G);K$8,E,L;D	L,L
A	l3+20(FP),M
A	M,(H)(L);K$4,E,L;D	L,L;A	f,(H)(L);D	E,L
A	l2+16(FP),M
A	M,(H)(L);K$16,E,L;D	L,L
A	l1+12(FP),M
A	M,(H)(L);C$10130,L;A	L,(H)(J);C$1,J;A	J,(H)(G);A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+24(FP)
Y(X)
a2:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a3:O	Tbnd(SB);a4:AT$0;R	a4

TEXT ·Fn14516(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;C	·_consts+800(SB),L;K	H,L,L;D	L,L;A(G)(L),L;T$4,L,L;AH$3,L;Ad	a4;K$28,J,L;D	L,L;A(G)(L),L;U	L,a4;D	L,L;A(G)(L),G;P$76,G;j	a0;C$729,F;R	a3;a0:T$77,G,L;P$16,L;Af	a4;P$94,G;j	a1;C$728,F;R	a3;a1:P$6,G;w	a2;P$34,G;j	a4;C$730,F;R	a3;a2:C$731,F;a3:
C	E,m+0(FP)
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn14610(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5;a4:
Y(X)
a5:
Y(X)

TEXT ·Fn14517(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;C	·_consts+800(SB),L;K	H,L,L;D	L,L;A(G)(L),L;T$4,L,L;AH$3,L;Ad	a4;K$28,J,L;D	L,L;A(G)(L),L;U	L,a4;D	L,L;A(G)(L),G;P$76,G;j	a0;C$745,F;R	a3;a0:T$77,G,L;P$16,L;Af	a4;P$94,G;j	a1;C$744,F;R	a3;a1:P$6,G;w	a2;P$34,G;j	a4;C$747,F;R	a3;a2:C$746,F;a3:
C	E,m+0(FP)
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn14610(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5;a4:
Y(X)
a5:
Y(X)

TEXT ·Fn14535(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;Ar	a0;T$32,F,F;A	F,80(E);U	J,a2
C	E,m+0(FP)
A	H,l0+8(FP)
R	a4;a0:O Hp2(SB);a1:AT$0;R	a1;a2:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a3:C	F,J;a4:K$8,J,F;D	F,F;K$12,J,G;D	G,G;A(L)(F),F;A(L)(G),G;U	G,a5;A	J,68a;A	F,64a;C	G,J;C E,8a;S(H,J),16a;O ·Fn14535(SB)
C	m+0(FP),E
A	40(E),F;N	F,ad;C	32(E),L
A	l0+8(FP),H
A	68a,J;A	64a,F;a5:N	J,a6;C	f,G;R	a8;a6:K$44,J,G;D	G,G;A(L)(G),G;P$5,G;j	a7;C$1,G;R	a8;a7:P$7,G;AD	EQ,G;a8:N	G,ab;N	J,a9;C	f,G;R	aa;a9:K$44,J,G;D	G,G;A(L)(G),G;P$4,G;AD	EQ,G;aa:U	G,ac;K$36,J,G;D	G,G;A(L)(G),G;K$40,J,M;D	M,M;A(L)(M),M;P	G,M;AS	ac;ab:C E,8a;S(H,J),16a;O ·gcasmFwdFn14534(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,ad;C	32(F),L
A	l0+8(FP),H
C	E,F
C	m+0(FP),E
ac:N	F,a3;R	a2;ad:
Y(X)

TEXT ·Fn14618(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;C	f,E;R	a1;a0:K$24,E,E;a1:C	·_consts+808(SB),F;K	E,F,F;D	F,F;A(J)(F),F;P	F,H;w	a4;C	·_consts+816(SB),F;K	E,F,F;D	F,F;A(J)(F),F;P	F,H;w	a3;C	·_consts+824(SB),F;K	E,F,F;D	F,F;A(J)(F),F;P	F,H;w	a2;P$2304,E;j	a0;C$9317212,E
A E,r0+16(FP)
Y(X)
a2:C	·_consts+848(SB),H;K	E,H,H;D	H,H;A(J)(H),E
A E,r0+16(FP)
Y(X)
a3:C	·_consts+840(SB),H;K	E,H,H;D	H,H;A(J)(H),E
A E,r0+16(FP)
Y(X)
a4:C	·_consts+832(SB),H;K	E,H,H;D	H,H;A(J)(H),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn14696(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;Ar	a0;T$32,F,F;A	F,80(E);U	J,a2
C	E,m+0(FP)
A	H,l0+8(FP)
R	a4;a0:O Hp2(SB);a1:AT$0;R	a1;a2:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a3:C	F,J;a4:K$8,J,F;D	F,F;A(L)(F),F;A	F,52a;K$28,J,G;D	G,G;A(L)(G),G;U	G,a5;K$20,G,G;D	G,G;A(L)(G),G;C$10135,M;P	M,G;w	a6;a5:K$12,J,G;D	G,G;A(L)(G),J;U	J,a7;C E,8a;S(H,J),16a;O ·Fn14696(SB)
C	m+0(FP),E
A	40(E),F;N	F,a8;C	32(E),L
A	l0+8(FP),H
A	52a,F;R	a7;a6:K$68,H,F;D	F,F;A(L)(F),H;K$12,J,F;D	F,F;A(L)(F),J;C E,8a;S(H,J),16a;O ·gcasmFwdFn14688(SB)
C	m+0(FP),E
A	40(E),F;N	F,a8;C	32(E),L
A	l0+8(FP),H
A	52a,F;a7:N	F,a3;R	a2;a8:
Y(X)

TEXT ·Fn14731(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$68,H,G;D	G,G;A(F)(G),G;K$124,G,L;D	L,L;A(F)(L),L;D	L,M;A(F)(M),M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a7;K	F<<4,M,F;t(F),(F,z);C	Ty4(SB),M;r	M,F;j	a6
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,68a;C(z),F;C	L,H;C$68,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a0;A	E,76a;C	32(F),G;C	G,80a;C	E,H;C	f,J;C	F,E;C$68,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);A	76a,G;K$44,G,L;D	L,L;C$4,M;C	80a,Q;A	M,(Q)(L);A	68a,M;D	M,V;C(Q)(V),V;K$48,G,d;D	d,d;C	V,(Q)(d)
A	l1+12(FP),V
C$27832384,E;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:K$256,E,E;a2:T$96,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a3;T$64,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;T$32,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;D	E,F;A(Q)(F),F;P	F,V;w	a4;K$32,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;K$64,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;K$96,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;K$128,E,F;D	F,d;A(Q)(d),d;P	d,V;w	a5;K$160,E,F;C$27837152,d;P	d,F;Ad	a1;C	f,F;R	a5;a3:C	F,E;a4:C	E,F;a5:A	F,72a;K$60,G,G;D	G,G;C$1,M;A	M,(Q)(G);C$5,G;A	G,(Q)(L);C	·_consts+792(SB),G
A	l0+8(FP),L
K	L,G,G;D	G,G;A(Q)(G),H;K$4,F,F;D	F,F;A(Q)(F),J
C	m+0(FP),E
C E,8a;S(H,J),16a;O ·Fn14437(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H;A	76a,J;K$28,J,F;D	F,F;A	72a,G;A	G,(H)(F);K$32,J,F;D	F,F;A	E,(H)(F);A	68a,F;K$48,F,F;D	F,F;C(H)(F),F;K$36,J,G;D	G,G;C	F,(H)(G);C	J,E
A E,r0+16(FP)
Y(X)
a6:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AT$0

TEXT ·Fn1481(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;A	80(E),Q;A	Q,84a;T$16,Q,F;A	F,80(E);K$28,H,V;D	V,V;K$27,H,d;D	d,d;Z(M)(d),d;A(M)(V),J;AP$3,d,a1;K$16,H,G;D	G,G;A(M)(G),G;T$16,G,L;D	L,V;A(M)(V),V;N	V,a0;K$16,G,G;D	G,G;A(M)(G),G;K$4,G,G;D	G,G;A(M)(G),G;D	F,L;A	G,(M)(L);C	f,H;C$9202913,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a0:K$48,H,G;P$0,J;AB	NE,G,f,G;C	L,H;C	J,F;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1720(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a1:C$10,H;C	f,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),Q;N	Q,a3;C	M,G;a2:A	84a,E;A	E,80(G)
Y(X)
a3:
Y(X)

TEXT ·Fn1484(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;A	80(E),Q;A	Q,84a;T$16,Q,F;A	F,80(E);K$28,H,V;D	V,V;K$27,H,d;D	d,d;Z(M)(d),d;A(M)(V),J;AP$3,d,a1;K$16,H,G;D	G,G;A(M)(G),G;T$16,G,L;D	L,V;A(M)(V),V;N	V,a0;K$16,G,G;D	G,G;A(M)(G),G;K$4,G,G;D	G,G;A(M)(G),G;D	F,L;A	G,(M)(L);C	f,H;C$9202913,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a0:K$48,H,G;P$0,J;AB	NE,G,f,G;C	L,H;C	J,F;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1722(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a1:C$10,H;C	f,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),Q;N	Q,a3;C	M,G;a2:A	84a,E;A	E,80(G)
Y(X)
a3:
Y(X)

TEXT ·Fn15094(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a1;U	J,a1
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;P$0,E;AB	GT,E,f,F;U	F,a4;A	F,76a
C	m+0(FP),E
C	32(E),G
A	l0+8(FP),H
K$8,H,L;D	L,L;A(G)(L),L;K$4,H,M;D	M,M;C	M,88a;A(G)(M),Q;T	Q,L,L;P	L,F;Ad	a0;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn15090(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;AP$31,E,a2;C	32(F),G;C	88a,L;A(G)(L),Q;C	F,E
A	l0+8(FP),H
A	76a,F;a0:C	G,96a;D	H,L;C	L,80a;A(G)(L),G;K	G,Q,H
A	l1+12(FP),J
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	88a,G;C	96a,L;A(L)(G),M;A	76a,Q;K	M,Q,M;A	M,(L)(G);C	80a,G;A(L)(G),G;K	G,M,G;D	G,G;k	f,(L)(G);a1:
Y(X)
a2:
Y(X)
a3:
Y(X)
a4:
Y(X)

TEXT ·Fn15118(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	J,a6;C	32(E),Q;D	J,V;A	f,(Q)(V);T$32,H,d;AH$31,d;AF	a0;C$32,E;R	a2;a0:P$1,H;w	a5;Ac$5,H,d;A	H,W;u$31,W,W;C$1,c;Ac	W,c,W;T	H<<2,d,d;C$2118122481,c;AY	W,c;w	a4;C$385,V;AY	W,V;w	a1;C$32,E;R	a2;a1:
C	E,m+0(FP)
C	·_consts+856(SB),V;K	V,d,V;D	V,V;A(Q)(V),H;C$3,F;C	f,G;C	f,L;C	J,M;C	H,J;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn15119(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),Q;N	Q,a3;a2:
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C$24050576,H;K	H,d,H;A	H,(Q)(V);C	f,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)
a6:C$115,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn15255(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),G;K$36,H,L;D	L,L;A(G)(L),L;A	L,72a;K$16,L,L;D	L,L;A(G)(L),L;A	L,68a;K$204,H,M;D	M,M;C	M,80a;A(G)(M),G;P$0,G;AB	NE,G,J,G;K	L,G,H;A	H,76a;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn38006(SB);A 24a,E
C	m+0(FP),F
C	32(F),F;N	E,a1;A	72a,H;K$20,H,H;D	H,H;A(F)(H),H
A	l3+20(FP),J
T	J,H,E;A	76a,G;T	G,H,H;P	H,J;CSINC	HI,G,E,H;A	68a,J;T	J,H,H;AP$31,H,a0;C	80a,J;A	H,(F)(J);C	f,E
A E,r0+24(FP)
Y(X)
a0:C	80a,H;A	f,(F)(H)
A E,r0+24(FP)
Y(X)
a1:C	80a,H;A	f,(F)(H)
A E,r0+24(FP)
Y(X)

TEXT ·Fn15318(SB),$96-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;U	H,a1;C	32(E),L;K$8,H,M;D	M,M;A(L)(M),Q;U	Q,a1;K$32,H,V;D	V,V;A(L)(V),V;U	V,a0;K$172,H,V;D	V,V;A(L)(V),V;P$1,V;j	a1;a0:K$12,Q,V;D	V,V;A(L)(V),V;N	V,a6;R	a2;a1:
Y(X)
a2:K$44,Q,V;D	V,V;A(L)(V),L;a3:
C	E,m+0(FP)
A	H,l0+8(FP)
C	M,80a;U	L,a4
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
A	L,76a;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn15401(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn15358(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),L;C	80a,M;A(L)(M),Q;K$44,Q,V;D	V,V;A	f,(L)(V)
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
a4:C	Q,H;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn15361(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a5;C	32(L),J;C	80a,F;A(J)(F),F;K$44,F,F;D	F,F;A	E,(J)(F);N	E,a1;C	L,E
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn15273(SB)
C	m+0(FP),J
A	40(J),J;U	J,a1;a5:
Y(X)
a6:K$4,V,d;D	d,d;A(L)(d),d;P$14,d;w	a7;K$24,V,V;D	V,V;A(L)(V),V;N	V,a6;R	a2;a7:C	V,L;R	a3

TEXT ·Fn1542(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	ad;a0:T$32,G,G;C	32(E),L;A	G,80(E);N	H,a1;C	f,G;R	a3;a1:D	H,G;A(L)(G),G;N	G,a2;C	f,G;R	a3;a2:D	G,G;A(L)(G),G;a3:
C	E,m+0(FP)
U	G,a8;D	J,M;A(L)(M),M;K$16,M,Q;D	Q,Q;A(L)(Q),F;N	F,a4;C	f,F;R	a6;a4:A	G,76a;K$20,M,J;C$21380656,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn3787(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;N	E,a5;C	G,E;A	76a,G;C	f,F;R	a6;a5:K$4,E,F;D	F,F;A(L)(F),F;C	G,E;A	76a,G;a6:U	F,a7;K$60,G,G;D	G,G;C	·_consts+56(SB),M;A(L)(M),M;t	56(E),(Q,V);A(L)(G),H;r	V,M;AF	ac;K	M<<4,Q,L;t(L),(L,z);C	Ty3(SB),M;r	M,L;j	ab;A	F,72a;C	G,80a;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,aa;C	32(E),J;A	72a,F;K$20,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·Fn15578(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,aa;C	32(J),H;C	80a,F;A	E,(H)(F);C	f,E;R	a9;a7:C$8856294,H;C	f,J;C E,8a;S(H,J),16a;O ·Fn13880(SB)
C	m+0(FP),F
A	40(F),G;N	G,aa;C	F,J;C$-1,E;R	a9;a8:C$11,H;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
C	m+0(FP),F
A	40(F),G;N	G,aa;C	F,J;C$-1,E;a9:A	80(J),H;K$32,H,H;A	H,80(J)
A E,r0+16(FP)
Y(X)
aa:C	f,E
A E,r0+16(FP)
Y(X)
ab:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn15475(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a5
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(E),F;D	H,G;C	G,48a;A(F)(G),L;R	a1;a0:C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C	G,F;A	44a,L;C	48a,G;a1:D	L,L;A(F)(L),L;A	L,44a;A(F)(G),M;P	L,M;w	a2;K$8,L,M;D	M,M;K$8,H,Q;D	Q,Q;A(F)(Q),Q;t	56(E),(V,d);A(F)(M),F;r	d,Q;AF	a9;K	Q<<4,V,M;t(M),(M,z);C	Ty4(SB),Q;r	Q,M;j	a8;C(z),G;C	F,H;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;AP$31,E,a0;C	F,E
A	l1+12(FP),J
A	44a,L;C	G,F;a2:C	·_consts+864(SB),G;A(F)(G),F;t	56(E),(G,M);r	M,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	a6;C(z),J;C$12,H;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:
Y(X)
a4:U	E,a5;C	32(J),H;A	44a,J;K$4,J,J;D	J,J;A(H)(J),J;D	J,F;A(H)(F),G;K$4,G,L;D	L,L;A	E,(H)(L);D	E,L;A	G,(H)(L);K$8,E,G;D	G,G
A	l1+12(FP),L
A	L,(H)(G);K$4,E,G;D	G,G;A	J,(H)(G);A	E,(H)(F);a5:
Y(X)
a6:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	M,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);AT$0

TEXT ·Fn15480(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:T$32,F,F;A	F,80(E);N	H,a1;C	f,H;R	a3;a1:D	H,F;C	·_consts+864(SB),G;A(L)(G),G;t	56(E),(M,Q);A(L)(F),F;r	Q,G;AF	a6;K	G<<4,M,G;t(G),(G,z);C	Ty0(SB),H;r	H,G;j	a5
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,36a;C(z),J;C$12,H;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;U	E,a2;C	32(J),H;A	36a,F;D	F,G;A(H)(G),L;K$4,L,M;D	M,M;A	E,(H)(M);D	E,M;A	L,(H)(M);K$8,E,L;D	L,L
A	l1+12(FP),M
A	M,(H)(L);K$4,E,L;D	L,L;A	F,(H)(L);A	E,(H)(G);a2:P$0,E;AD	NE,H;C	J,E;a3:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AT$0;R	a7

TEXT ·Fn15500(SB),$48-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	af;a0:T$32,F,F;A	F,80(E);U	H,a5
C	E,m+0(FP)
A	H,l0+8(FP)
D	H,F;A(L)(F),F;U	F,a1;C	·_consts+56(SB),G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	ae;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	ad;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),L
A	l0+8(FP),H
a1:K$4,H,F;D	F,F;A(L)(F),F;U	F,a2;C	·_consts+56(SB),G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	ac;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	ab;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),L
A	l0+8(FP),H
a2:K$8,H,F;D	F,F;A(L)(F),F;U	F,a3;C	·_consts+56(SB),G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	aa;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a9;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),L
A	l0+8(FP),H
a3:C	·_consts+56(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a7;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a6;a4:
Y(X)
a5:C	E,J;a6:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn15578(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	aa;a0:T$32,J,J;A	J,80(E);N	H,a1;C	f,H;R	a6;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;AL$31,E,a2
C	m+0(FP),J
C	f,E;R	a5;a2:
C	m+0(FP),F
C	32(F),G;C	·_consts+864(SB),L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty0(SB),H;r	H,G;j	a8;A	E,76a;C(z),J;K$1,E,H;C	F,E;O(J)
C	m+0(FP),J
C	32(J),F;A	40(J),G;N	G,a7;N	E,a3;C	f,E;R	a5;a3:A	76a,H;U	H,a4;A	E,72a;C	F,80a;C	H,F;C	E,H;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	72a,E;A	76a,H
C	m+0(FP),J
C	80a,F;a4:K	E,H,H;D	H,H;k	f,(F)(H);a5:C	E,H;C	J,E;a6:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn15585(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;P	H,J;w	a2;P$0,F;AR	a2;U	H,a1;U	J,a0;C	32(E),G;T$1,F,F;R	a5;a0:C$1,E
A E,r0+24(FP)
Y(X)
a1:C$-1,E
A E,r0+24(FP)
Y(X)
a2:C	f,E;a3:
A E,r0+24(FP)
Y(X)
a4:K$1,H,H;K$1,J,J;T$1,F,F;a5:D	H,L;Z(G)(L),L;C	·_consts+872(SB),M;K	L,M,L;D	L,L;Z(G)(L),L;D	J,Q;Z(G)(Q),Q;K	M,Q,M;D	M,M;Z(G)(M),M;T	M,L,L;N	L,a6;U	F,a2;N	Q,a4;R	a2;a6:C	L,E;R	a3

TEXT ·Fn15649(SB),$16-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a2;C	32(E),E;K$288,H,F;D	F,F;C$1,G;A	G,(E)(F);u$256,J,F;K$208,H,G;D	G,G;y$8,F,$24,F;K$360,H,L;D	L,L;C$74000869,M;u	J,M,M;P$0,F;AD	EQ,F;A	F,(E)(G);A(E)(L),F;C$6889572,G;u	F,G,F;AI	M,F,F;A	F,(E)(L);AL$8,J,a0;D	H,F;A(E)(F),F;K$72,F,F;D	F,F;C$10349,G;A	G,(E)(F);a0:AL$19,J,a1;K$296,H,J;D	J,J;A(E)(J),J;U	J,a1;K$28,J,J;D	J,J;A	f,(E)(J);a1:K$364,H,H;D	H,H;A	f,(E)(H)
Y(X)
a2:
Y(X)

TEXT ·Fn15677(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;K$12,J,M;D	M,M;A(L)(M),M;U	M,a0
C	E,m+0(FP)
A	H,l0+8(FP)
K$8,H,Q;D	Q,Q;C	Q,80a;A(L)(Q),V;A	V,72a;R	a1;a0:
Y(X)
a1:A	M,76a;K$4,M,d;D	d,d;A(L)(d),d;P$3,d;w	a2;P$5,d;j	a3;C	V,H;C$1,J;C$9582293,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15539(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a4;C	32(E),F;A	76a,G;K$8,G,G;D	G,G;A(F)(G),J;A	72a,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn15573(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a4;A	72a,H;C$1,J;C$9360477,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15539(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a4;C	32(E),L
A	l0+8(FP),H
A	76a,M;C	80a,Q;A	72a,V;R	a3;a2:A(L)(Q),Q;K$40,M,M;D	M,M;A(L)(M),J;D	H,M;A(L)(M),L;P$0,L;C$1,L;C$3,M;AB	NE,L,M,G;C	Q,H;C$-1,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn15538(SB)
C	m+0(FP),E
A	40(E),L;N	L,a4;C	32(E),L
A	l0+8(FP),H
A	76a,M;C	80a,Q;A	72a,V;a3:K$24,M,M;D	M,M;A(L)(M),M;N	M,a1;R	a0;a4:
Y(X)

TEXT ·Fn15681(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	ac;a0:T$32,F,F;A	F,80(E);N	H,a1;C$-1,H;R	a6;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
K$8,H,F;D	F,F;C	F,80a;A(L)(F),G;N	G,a2;C$-1,J;R	a3;a2:C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn15551(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;C	32(J),L
A	l0+8(FP),H
C	80a,F;C	E,J
C	m+0(FP),E
a3:A	J,76a;D	H,G;A(L)(G),G;U	G,a4;C	·_consts+56(SB),M;A(L)(M),L;t	56(E),(M,Q);r	Q,L;AF	ab;K	L<<4,M,L;t(L),(L,z);C	Ty3(SB),M;r	M,L;j	aa;C(z),J;C	G,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),L
A	l0+8(FP),H
A	76a,J;C	80a,F;a4:A(L)(F),F;U	F,a5;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn15550(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),L
A	l0+8(FP),H
A	76a,J;a5:C	·_consts+56(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a9;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a8;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a7;C	J,E;A	76a,H;a6:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn15684(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;U	F,a0;D	F,L;A	f,(G)(L);a0:U	J,a8;D	J,J;A	f,(G)(J);U	H,a8
C	E,m+0(FP)
A	H,l0+8(FP)
A	F,l2+16(FP)
C	J,80a;C	f,H;C E,8a;A H,16a;O ·gcasmFwdFn15549(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;N	E,a1;C	J,E;C	f,H;C	f,J;C	f,F;C$7,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),M
A	40(M),M;N	M,a7
Y(X)
a1:A	E,76a;C	E,H;C	f,F;C	f,G;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn15685(SB)
C	m+0(FP),E
A	40(E),L;N	L,a7;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn15551(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),J;A	76a,H;K$28,H,F;D	F,F;A(J)(F),F;N	F,a6
A	l2+16(FP),F
U	F,a5;K$16,H,G;D	G,G;A(J)(G),G;N	G,a2;C	f,G;R	a4;a2:K$20,G,L;D	L,L;Z(J)(L),L;AY$3,L;w	a3;C	f,G;R	a4;a3:K$8,G,G;D	G,G;A(J)(G),G;a4:D	F,F;A	G,(J)(F);a5:K$16,H,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn15072(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;C	32(J),F;C	80a,G;A	E,(F)(G);C	J,E;A	76a,H;a6:C E,8a;A H,16a;O ·gcasmFwdFn15550(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;U	J,a8;a7:
Y(X)
a8:
Y(X)

TEXT ·Fn15752(SB),$192-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),q;A	80(E),s;A	s,172a;T$16,s,v;A	v,80(E);K$12,H,s;D	s,s;C	s,176a;C$1450,Q;A	Q,(q)(s);K$4,H,s;D	s,s;A(q)(s),s;D	H,AE;A(q)(AE),c;D	v,AE;A	J,(q)(AE);T	c,s,n;C	f,H;C	f,F;C	f,G;C	f,L;C$14,M;C$3,V;C	f,d;C	J,W;C	f,g;C$9740734,AA;C	f,J;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;S(d,W),48a;S(c,g),56a;S(n,AA),64a;A v,72a;O ·gcasmFwdFn15158(SB);A 80a,E
C	m+0(FP),q
A	40(q),s;N	s,a0;AL$31,E,a2;C	32(q),M;C	176a,Q;C$2,V;A	V,(M)(Q);C	q,E;C	f,H;C	f,J;C	f,F;C$14,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a1;a0:
Y(X)
a1:C	M,q;a2:A	172a,E;A	E,80(q)
Y(X)

TEXT ·Fn15878(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a2
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),F;K$32,H,G;D	G,G;A(F)(G),G;U	G,a0;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn16058(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),F
A	l0+8(FP),H
a0:K$36,H,G;D	G,G;A(F)(G),G;U	G,a1;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn15766(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),F
A	l0+8(FP),H
a1:K$16,H,G;D	G,G;A(F)(G),G;U	G,a5;D	G,L;C	·_consts+56(SB),M;A(F)(M),M;t	56(E),(Q,V);A(F)(L),F;r	V,M;AF	ab;K	M<<4,Q,L;t(L),(L,z);C	Ty3(SB),M;r	M,L;j	aa;A	F,48a;C(z),J;C	G,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),F;A	48a,H;N	H,a4
A	l0+8(FP),H
R	a5;a2:
Y(X)
a3:
Y(X)
a4:D	H,G;A(F)(G),G;C	·_consts+56(SB),L;A(F)(L),F;t	56(E),(L,M);r	M,F;AF	a9;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),L;r	L,F;j	a8;A	G,52a;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),F;A	52a,H;N	H,a4
A	l0+8(FP),H
a5:C	·_consts+56(SB),G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a6;C(z),J;O(J)
C	m+0(FP),J
A	40(J),J;N	J,a3;R	a2;a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);AT$0

TEXT ·Fn15909(SB),$128-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
C	32(E),G;A	80(E),L;A	L,108a;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;C	M,112a;A	f,(G)(M);T$4,L,G;C	H,J;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15903(SB)
C	m+0(FP),E
A	40(E),G;N	G,a0;C	32(E),F;C	112a,G;A(F)(G),H
A	l3+20(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;C	112a,L;A	E,(G)(L);C	E,H;C$9822789,J;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),c;C	112a,g;A	E,(c)(g)
A	l0+8(FP),H
C$1,J
A	l2+16(FP),G
C	f,L;C	E,M
A	l4+24(FP),Q
A	l5+28(FP),V
A	l6+32(FP),d
C	f,W;C	F,E
A	l1+12(FP),F
C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;S(d,W),48a;O ·gcasmFwdFn15894(SB)
C	m+0(FP),E
A	40(E),c;N	c,a0;C	32(E),F;C	112a,G;A(F)(G),H;U	H,a1;C	·_consts+56(SB),G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a4;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a3;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a2;a0:
Y(X)
a1:C	E,J;a2:A	108a,E;A	E,80(J)
Y(X)
a3:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);AT$0

TEXT ·Fn15926(SB),$112-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn15408(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;U	E,a0;C	32(J),G;R	a1;a0:C	J,E;C$9844351,H;C E,8a;A H,16a;O ·Fn15578(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),G;a1:A	E,100a
A	l0+8(FP),L
K$80,L,L;D	L,L;A(G)(L),H;C$-1,F;C	E,G;C	J,E;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15102(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;C	32(G),F;C	·_consts+56(SB),L;A(F)(L),F;t	56(G),(L,M);r	M,F;AF	a6;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	a5;A	E,96a;C(z),J;C	G,E;A	100a,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;A	96a,H;N	H,a2;C	32(E),M
A	l0+8(FP),Q
K$16,Q,V;D	V,V;C$2,d;A	d,(M)(V);K$20,Q,V;D	V,V;A(M)(V),d;K$1,d,d;A	d,(M)(V);K$24,Q,V;D	V,V;A(M)(V),H;K$8,Q,V;D	V,V;A(M)(V),J;K$4,Q,Q;D	Q,Q;A(M)(Q),F;C$16,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn15147(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3;A	96a,H;a2:
A	l1+12(FP),J
A	l2+16(FP),F
C	H,G
A	l3+20(FP),L
A	l4+24(FP),M
A	l0+8(FP),H
C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn16017(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),Q;U	Q,a4;a3:C	f,E
A E,r0+32(FP)
Y(X)
a4:
A E,r0+32(FP)
Y(X)
a5:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AT$0

TEXT ·Fn15997(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn15408(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),F;C$8879606,G;P	G,E;j	a0;C$1,H;R	a6;a0:N	E,a1;C	f,H;R	a6;a1:C	E,H;C$8879606,G;R	a4;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:K$1,E,E;K$1,G,G;a4:D	E,L;Z(F)(L),L;D	G,M;Z(F)(M),M;P	L,M;j	a5;N	L,a3;C	H,E;C$1,H;R	a6;a5:C	H,E;C	f,H;a6:N	H,a9;C$8905609,G;P	G,E;j	a7;C$1,H;R	ah;a7:N	E,a8;C	f,H;R	ah;a8:C	E,H;C$8905609,G;R	af;a9:C$1,H;aa:U	E,ab;C	·_consts+56(SB),G;A(F)(G),F;t	56(J),(G,L);r	L,F;AF	ad;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	ac;A	H,96a;C(z),F;C	E,H;C	J,E;O(F)
C	m+0(FP),J
A	40(J),J;N	J,a2;A	96a,H;ab:C	H,E
A E,r0+16(FP)
Y(X)
ac:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:K$1,E,E;K$1,G,G;af:D	E,L;Z(F)(L),L;D	G,M;Z(F)(M),M;P	L,M;j	ag;N	L,ae;C	H,E;C$1,H;R	ah;ag:C	H,E;C	f,H;ah:N	H,ak;C$9426750,G;P	G,E;j	ai;C$1,H;R	ao;ai:N	E,aj;C	f,H;R	ao;aj:C	E,H;C$9426750,G;R	am;ak:C	f,H;R	aa;al:K$1,E,E;K$1,G,G;am:D	E,L;Z(F)(L),L;D	G,M;Z(F)(M),M;P	L,M;j	an;N	L,al;C	H,E;C$1,H;R	ao;an:C	H,E;C	f,H;ao:N	H,ar;C$9436744,G;P	G,E;w	aq;U	E,ap;C	E,H;C$9436744,G;R	av;ap:C	f,H;R	as;aq:C$1,H;R	as;ar:C$1,H;R	aa;as:U	H,at;C	f,H;R	aa;at:A	E,100a;C	J,E;C$15,H;C E,8a;A H,16a;O ·gcasmFwdFn16054(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2
A	l0+8(FP),H
A	l1+12(FP),F
C	E,G;C	f,L;A	100a,M;C	f,Q;C	J,E;C$1714,J;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn15914(SB)
C	m+0(FP),E
A	40(E),V;N	V,a2;C	32(E),F;A	100a,E
C	m+0(FP),J
C	f,H;R	aa;au:K$1,E,E;K$1,G,G;av:D	E,L;Z(F)(L),L;D	G,M;Z(F)(M),M;P	L,M;j	aw;N	L,au;C	H,E;C$1,H;R	as;aw:C	H,E;C	f,H;R	as

TEXT ·Fn16026(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;Ar	a9;C	32(E),G;T$32,F,F;A	F,80(E);K$80,J,F;D	F,F;A(G)(F),L;U	L,a6;P	L,H;w	a8;K$48,L,M;D	M,M;A(G)(M),Q;AP$9,Q,a5;AI$512,Q,Q;A	Q,(G)(M);A	80(E),M;A	96(E),Q;T	Q,M,Q;P$65536,Q;AO	a0;O Hp2(SB);R	ab;a0:T$32,M,M;A	M,80(E);K$80,L,M;D	M,M;A(G)(M),J;N	J,a1;C	f,H;R	a3;a1:P	J,H;w	a4;K$48,J,L;D	L,L;A(G)(L),Q;AL$9,Q,a2;C	f,H;R	a3;a2:
C	E,m+0(FP)
C	F,64a;C	M,56a;AI$512,Q,F;A	F,(G)(L);C E,8a;S(H,J),16a;O ·Fn16026(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;C	56a,L;A(G)(L),L;K$48,L,L;D	L,L;A(G)(L),M;AU$512,M,M;A	M,(G)(L);C	E,H;C	F,E;C	64a,F;a3:C	H,L;a4:A	80(E),H;K$32,H,H;A	H,80(E);A(G)(F),H;K$48,H,H;D	H,H;A(G)(H),J;AU$512,J,J;A	J,(G)(H);R	a7;a5:C	f,L;R	a7;a6:C	f,L;a7:C	L,J;a8:A	80(E),H;K$32,H,H;A	H,80(E);C	J,E
A E,r0+16(FP)
Y(X)
a9:O Hp2(SB);aa:AT$0;R	aa;ab:R	ab

TEXT ·Fn16094(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;N	H,a0;C$-1,E;R	ab;a0:C	32(E),F;K$4,H,G;D	G,G;A(F)(G),L;N	L,a1;C	f,L;R	a2;a1:D	L,L;A(F)(L),L;D	L,L;A(F)(L),L;a2:N	L,a3;C$-1,E;R	ab;a3:K$8,L,L;D	L,L;A(F)(L),L;N	L,a4;C$-1,E;R	ab;a4:K$4,L,L;D	L,L;A(F)(L),L;T$9,L,L;P$1,L;Af	a5;C$-1,E;R	ab;a5:
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,80a;D	H,G;C	G,72a;A(F)(G),H;C$9358281,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn15573(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a9;AL$31,E,a6;C$-1,E;R	ab;a6:C	32(F),G
A	l0+8(FP),L
K$16,L,L;D	L,L;A(G)(L),L;U	L,a8;A	E,68a;C	72a,L;A(G)(L),H;C	F,E;C$9843598,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn15573(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a9;AL$31,E,a7;C$-1,E;R	ab;a7:C	32(F),G;A	68a,J;K	E,J,E;a8:A	E,64a;C	80a,J;A(G)(J),H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn15479(SB)
C	m+0(FP),J
A	40(J),J;U	J,aa;a9:C	f,E
A E,r0+16(FP)
Y(X)
aa:A	64a,E;ab:
A E,r0+16(FP)
Y(X)

TEXT ·Fn16095(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;N	H,a0;C$-1,E;R	ab;a0:C	32(E),F;K$4,H,G;D	G,G;A(F)(G),L;N	L,a1;C	f,L;R	a2;a1:D	L,L;A(F)(L),L;D	L,L;A(F)(L),L;a2:N	L,a3;C$-1,E;R	ab;a3:K$8,L,L;D	L,L;A(F)(L),L;N	L,a4;C$-1,E;R	ab;a4:K$4,L,L;D	L,L;A(F)(L),L;T$11,L,L;P$1,L;Af	a5;C$-1,E;R	ab;a5:
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,80a;D	H,G;C	G,72a;A(F)(G),H;C$9358281,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn15573(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a9;AL$31,E,a6;C$-1,E;R	ab;a6:C	32(F),G
A	l0+8(FP),L
K$16,L,L;D	L,L;A(G)(L),L;U	L,a8;A	E,68a;C	72a,L;A(G)(L),H;C	F,E;C$9843598,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn15573(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a9;AL$31,E,a7;C$-1,E;R	ab;a7:C	32(F),G;A	68a,J;K	E,J,E;a8:A	E,64a;C	80a,J;A(G)(J),H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn15479(SB)
C	m+0(FP),J
A	40(J),J;U	J,aa;a9:C	f,E
A E,r0+16(FP)
Y(X)
aa:A	64a,E;ab:
A E,r0+16(FP)
Y(X)

TEXT ·Fn16227(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;A	80(E),M;A	M,68a;T$16,M,G;A	G,80(E);K$12,H,Q;D	Q,Q;A(L)(Q),Q;K$204,Q,V;D	V,V;A(L)(V),V;P	V,J;AS	a0;K$208,Q,d;D	d,d;A(L)(d),W;T	J,V,c;P	c,W;AS	a0;K	W,J,H;A	H,(L)(d);C	f,H;R	a1;a0:
C	E,m+0(FP)
K$208,Q,M;D	M,M;A	V,(L)(M);D	G,M;C$9074634,Q;A	Q,(L)(M);C$25,J;C$9742251,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn16140(SB)
C	m+0(FP),L
A	40(L),M;N	M,a2;C	L,E;A	68a,M;C$-1,H;a1:A	M,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a2:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1629(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),M;N	M,a3;K$16,H,M;D	M,M;A(G)(M),M;T$16,M,Q;D	Q,Q;A(G)(Q),Q;U	Q,a2;D	Q,H;A(G)(H),H;K$4,H,F;D	F,F;A(G)(F),F;C	F,M;u$31,M,M;C$10855,Q;Ag	M,Q,M;P$14,F;AD	HI,F;AI	M,F,F;AL$0,F,a0;K$12,H,H;D	H,H;A(G)(H),H;P$0,H;C$3,H;C$2,F;AB	NE,H,F,H;R	a1;a0:C$2,H;a1:K$8,J,J;D	J,J;A	H,(G)(J);R	a4;a2:K$16,M,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),L;D	F,M;A	L,(G)(M);C	f,H;C$9202913,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a5;C	G,E;A	68a,L;R	a4;a3:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a5;C	H,E;A	68a,L;a4:A	L,80(E)
Y(X)
a5:
Y(X)

TEXT ·Fn16314(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$24127388,H;C E,8a;A H,16a;O ·gcasmFwdFn17197(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;N	E,a0;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C$9133198,H;C$30,J;C$9117945,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l0+8(FP),H
C$80,J;C$524320,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn16899(SB)
C	m+0(FP),M
A	40(M),M;N	M,a1;C	f,E
A E,r0+16(FP)
Y(X)
a0:A	E,84a;C	32(J),F
A	l0+8(FP),G
K$292,G,G;D	G,G;C	G,96a;A(F)(G),H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn17198(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),J;C	96a,F;A	f,(J)(F)
A	l0+8(FP),F
K$296,F,F;D	F,F;C	F,88a;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17985(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),L;C	96a,M;A	84a,H;A	H,(L)(M);C	88a,M;A	f,(L)(M);C$9,J;C$1,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17205(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;U	L,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1632(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),M;N	M,a3;K$16,H,M;D	M,M;A(G)(M),M;T$16,M,Q;D	Q,Q;A(G)(Q),Q;U	Q,a2;D	Q,H;A(G)(H),H;K$4,H,F;D	F,F;A(G)(F),F;P$1,F;j	a0;K$44,H,H;D	H,H;A(G)(H),H;P$0,H;C$3,H;C$2,F;AB	NE,H,F,H;R	a1;a0:C$2,H;a1:K$8,J,J;D	J,J;A	H,(G)(J);R	a4;a2:K$16,M,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),L;D	F,M;A	L,(G)(M);C	f,H;C$9202913,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a5;C	G,E;A	68a,L;R	a4;a3:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a5;C	H,E;A	68a,L;a4:A	L,80(E)
Y(X)
a5:
Y(X)

TEXT ·Fn16343(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;A	f,(G)(M);N	J,a0;C	f,H;R	a4;a0:
C	E,m+0(FP)
A	L,72a;C	M,80a;K$4,H,L;D	L,L;A(G)(L),L;D	L,M;A(G)(M),H;K$672,L,L;D	L,L;A(G)(L),F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18623(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;U	E,a3;A	E,76a;C	E,H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn18611(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a5;P$0,E;AV	a1;A	76a,E;C	J,G;R	a3;a1:A	72a,F;T$4,F,F;C	J,E;A	76a,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18615(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;P$0,E;AR	a2;A	76a,E;C	F,G;R	a3;a2:C	32(F),J;C	80a,G;A(J)(G),H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),J;C	80a,F;A	f,(J)(F);A	76a,E
C	m+0(FP),G
a3:C	E,H;C	G,E;C E,8a;A H,16a;O ·Fn18622(SB)
C	m+0(FP),J
A	40(J),F;N	F,a5;C	32(J),H;C	80a,F;A(H)(F),H;C	J,E;A	72a,L;a4:A	L,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn16346(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),L;K$12,H,M;D	M,M;A(L)(M),M;K$116,M,Q;D	Q,Q;A(L)(Q),Q;K$40,Q,Q;D	Q,Q;Z(L)(Q),Q;AP$3,Q,a0;D	M,M;A(L)(M),M;P$772,M;Ar	a0;P$65536,M;j	a1;a0:C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn16342(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;N	L,a7;R	a4;a1:K$952,H,G;D	G,G;A(L)(G),G;N	G,a6
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
K$4,H,J;D	J,J;A(L)(J),J;A	J,100a;C E,8a;A H,16a;O ·gcasmFwdFn16340(SB);A 24a,E;u$255,E,J;P$14,J;AS	a2
C	m+0(FP),E
C	32(E),Q;A	100a,V;K	J<<2,V,V;K$840,V,V;D	V,V;A(Q)(V),Q;R	a3;a2:
C	m+0(FP),E
C	f,Q;a3:
A	l0+8(FP),H
K$1016,H,M;C	Q,J;C	f,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn16644(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),V;N	V,a7;N	E,a5;C	f,E;a4:
A E,r0+24(FP)
Y(X)
a5:C	Q,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
a6:C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16645(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a8;a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:P$0,E;AD	NE,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn16397(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;N	H,a0;C	f,E;R	a7;a0:C	32(E),F;D	H,G;A(F)(G),F;U	F,a1;C	f,E;R	a7;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,80a;K$1008,H,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn16394(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;C	32(F),L
A	l0+8(FP),M
K$1000,M,Q;D	Q,Q;K$1000,M,J;A(L)(Q),Q;N	Q,a4;C	80a,Q;A(L)(Q),Q;N	Q,a2;K$4,M,Q;D	Q,Q;A(L)(Q),Q;U	Q,a2;K$8,Q,Q;D	Q,Q;A(L)(Q),Q;N	Q,a3;a2:C	f,Q;a3:U	Q,a4;A	J,76a;A	E,72a;C	F,E;C	Q,H;C E,8a;A H,16a;O ·gcasmFwdFn19434(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a6;C	32(J),L;A	76a,M;D	M,Q;A	E,(L)(Q);A	72a,E;C	M,J
C	m+0(FP),F
A	l0+8(FP),M
a4:N	E,a5;C	f,E;R	a7;a5:D	J,Q;A(L)(Q),Q;U	Q,a8;K$4,M,Q;D	Q,Q;A(L)(Q),H;K$1008,M,Q;D	Q,Q;A(L)(Q),G;K$1004,M,L;C	F,E;C	L,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn16395(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;U	L,a7;a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:
A E,r0+16(FP)
Y(X)
a8:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn16413(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a1
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;K$4,H,L;D	L,L;A(G)(L),H;C$9131380,J;C$87,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),G
A	l0+8(FP),L
K$12,L,L;D	L,L;A(G)(L),H;C$9131380,J;C$88,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),J
A	l0+8(FP),F
K$40,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),G
A	l0+8(FP),L
K$52,L,L;D	L,L;A(G)(L),H;C$9131380,J;C$90,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),G
A	l0+8(FP),L
K$20,L,L;D	L,L;A(G)(L),H;C$9131380,J;C$91,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),F
A	l0+8(FP),G
K$28,G,L;D	L,L;A(F)(L),H;U	H,a0;K$24,H,L;D	L,L;C$10585,M;A	M,(F)(L);a0:C$10586,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19451(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2
A	l0+8(FP),H
C$9131380,J;C$93,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;a1:
Y(X)
a2:
Y(X)

TEXT ·Fn16446(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a1;C	32(E),F;K$216,H,G;D	G,G;A(F)(G),G;D	G,G;A(F)(G),G;D	G,L;A(F)(L),H;U	H,a1;K$4,G,G;D	G,G;A(F)(G),J;N	J,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9133944,H;C$2122,J;C$8413686,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$20,H;C$190,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a0:C E,8a;S(H,J),16a;O ·gcasmFwdFn19830(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;N	F,a2
A E,r0+16(FP)
Y(X)
a1:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9133944,H;C$2118,J;C$8413686,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$20,H;C$177,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn16543(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;N	J,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9134436,H;C$246,J;C$8897589,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$20,H;C$786690,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,F;C$1,G;C	H,J;C	f,H;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn16638(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a2;P$1,E;w	a1;A	E,68a;C	L,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9134436,H;C$252,J;C$8897589,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$20,H;A	68a,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(L),G
A	l0+8(FP),F
K$216,F,M;D	M,M;A(G)(M),H;C	L,E
A	l1+12(FP),J
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16540(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:
A E,r0+16(FP)
Y(X)

TEXT ·Fn1659(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$8,H,G;D	G,G;A(F)(G),G;K$8,J,L;D	L,L;A(F)(L),L;P	G,L;j	a0;C$1,G;R	a5;a0:N	G,a1;C	f,G;R	a5;a1:N	L,a3;C	f,G;R	a5;a2:K$1,G,G;K$1,L,L;a3:D	G,M;Z(F)(M),M;D	L,Q;Z(F)(Q),Q;P	M,Q;j	a4;N	M,a2;C$1,G;R	a5;a4:C	f,G;a5:U	G,ac;K$36,H,G;D	G,G;A(F)(G),G;U	G,a6;K$8,G,G;D	G,G;A(F)(G),G;R	a7;a6:C	f,G;a7:K$36,J,L;D	L,L;A(F)(L),L;U	L,a8;K$8,L,L;D	L,L;A(F)(L),L;R	a9;a8:C	f,L;a9:P	G,L;w	ab;U	G,aa;N	L,as;C	f,F;R	ad;aa:C	f,F;R	ad;ab:C$1,F;R	ad;ac:C	f,E
A E,r0+16(FP)
Y(X)
ad:U	F,ah
C	E,m+0(FP)
A	J,l1+12(FP)
C E,8a;A H,16a;O ·gcasmFwdFn15408(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,ai;A	E,80a;C	J,E
A	l1+12(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn15408(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,ai;C	32(J),F;A	80a,H;P	H,E;w	ag;U	H,af;U	E,ae;C	H,G;C	E,L;R	ap;ae:C	f,G;R	aj;af:C	f,G;R	aj;ag:C$1,G;R	aj;ah:C	f,E
A E,r0+16(FP)
Y(X)
ai:C	f,E
A E,r0+16(FP)
Y(X)
aj:C	·_consts+56(SB),L;A(F)(L),F;t	56(J),(L,M);r	M,F;AF	an;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),L;r	L,F;j	am;A	E,76a;A	G,84a;C(z),F;C	J,E;O(F)
C	m+0(FP),E
A	40(E),J;N	J,ai;C	32(E),F;C	·_consts+56(SB),G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	al;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	ak;C(z),J;A	76a,H;O(J)
C	m+0(FP),J
A	40(J),J;N	J,ai;A	84a,H;P$0,H;AD	NE,E
A E,r0+16(FP)
Y(X)
ak:C	F,E;C	Ty2(SB),J;O	Tsig(SB);al:O	Tbnd(SB);am:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);an:O	Tbnd(SB);ao:K$1,H,H;K$1,E,E;ap:D	H,M;Z(F)(M),M;D	E,Q;Z(F)(Q),Q;P	M,Q;j	aq;N	M,ao;C	L,E;C	G,H;C$1,G;R	aj;aq:C	L,E;C	G,H;C	f,G;R	aj;ar:K$1,G,G;K$1,L,L;as:D	G,M;Z(F)(M),M;D	L,Q;Z(F)(Q),Q;P	M,Q;j	at;N	M,ar;C$1,F;R	ad;at:C	f,F;R	ad

TEXT ·Fn1669(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	L,84a;T$32,L,M;C	32(E),Q;A	M,80(E);N	J,a0;K$16,H,G;D	G,G;A(Q)(G),G;K$4,G,G;D	G,G;A(Q)(G),G;D	M,L;A	G,(Q)(L);C	f,H;C$9202082,J;C	M,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a2;C	f,E;R	a4;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
T$16,L,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn1668(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),G;A	84a,L;T$8,L,M;D	M,M;A(G)(M),M;P$1,M;AS	a1
A	l0+8(FP),L
K$16,L,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),H
A	l1+12(FP),J
A	l2+16(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13877(SB)
C	m+0(FP),G
A	40(G),L;N	L,a2;C	f,E;R	a4;a1:
A	l0+8(FP),M
T$16,M,M;D	M,M;A(G)(M),H;T$16,L,L;D	L,L;C(G)(L),J
A	l3+20(FP),F
C E,8a;A H,16a;C J,24a;A F,32a;O ·gcasmFwdFn1673(SB)
C	m+0(FP),G
A	40(G),L;U	L,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:
A	l3+20(FP),E
a4:A	84a,H;A	H,80(G)
A E,r0+24(FP)
Y(X)

TEXT ·Fn16704(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;K$2504,H,L;D	L,L;A(G)(L),L;U	L,a1;K$2508,H,M;D	M,M;A(G)(M),Q;K	J,Q,J;D	L,L;D	F,F;K	F,L,F;D	J,L;r	F,L;Af	a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9125522,H;C$513,J;C$8807083,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2
A	l0+8(FP),H
C$10,J;C$164,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16699(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;C	f,E
A E,r0+24(FP)
Y(X)
a0:A	J,(G)(M);C$1,E
A E,r0+24(FP)
Y(X)
a1:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9125522,H;C$504,J;C$8807083,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2
A	l0+8(FP),H
C$10,J;C$164,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16699(SB)
C	m+0(FP),G
A	40(G),G;U	G,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn16705(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,G;A(F)(G),G;K$12,H,L;D	L,L;A(F)(L),L;P	G,L;j	a2;K$8,J,J;D	J,J;A(F)(J),J;K$2492,H,G;D	G,G;A(F)(G),F;P$0,F;C$17728,F;C$16704,G;AB	NE,F,G,F;P	J,F;Ad	a0;C$1,E;R	a1;a0:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9125522,H;C$962,J;C$8677687,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3
A	l0+8(FP),H
C$22,J;C$150,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16699(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3;C	f,E;a1:
A E,r0+16(FP)
Y(X)
a2:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9125522,H;C$947,J;C$8677687,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3
A	l0+8(FP),H
C$70,J;C$267,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn16699(SB)
C	m+0(FP),G
A	40(G),G;U	G,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1677(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;D	H,L;A(G)(L),L;N	L,a0;C	f,M;R	a2;a0:D	L,M;A(G)(M),M;N	M,a1;C	f,M;R	a2;a1:D	M,M;A(G)(M),M;a2:N	M,a3;C	f,E;R	a9;a3:
C	E,m+0(FP)
N	F,a6;K$4,L,L;D	L,L;A(G)(L),L;U	L,a4;K$24,L,L;D	L,L;Z(G)(L),L;P$2,L;w	a5;a4:K$20,J,J;C	M,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn15436(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;N	F,a7;R	a9;a5:K$16,J,L;D	L,L;A(G)(L),F;K$20,J,J;C	M,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1791(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a7
A E,r0+24(FP)
Y(X)
a6:K$20,J,J;C	M,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15437(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a8;a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:U	E,ab;C	32(G),H;K$4,E,J;D	J,J;A(H)(J),H;P$16,H;j	aa;C	f,E;a9:
A E,r0+24(FP)
Y(X)
aa:
A E,r0+24(FP)
Y(X)
ab:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn16839(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$4,H,M;D	M,M;A(L)(M),M;U	M,a0;D	H,H;A(L)(H),H;C	f,E;R	a3;a0:C	f,E;a1:
A E,r0+24(FP)
Y(X)
a2:K$36,H,H;C	Q,E;a3:D	H,Q;AC(L)(Q),Q;P	Q,F;j	a4;P$2,J;w	a5;K$4,H,Q;D	Q,Q;A(L)(Q),Q;P	Q,J;w	a5;P$2,Q;w	a5;a4:K$1,E,Q;P	Q,M;j	a2;R	a0;a5:N	G,a6;C	H,E;R	a1;a6:D	G,J;A	E,(L)(J);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn16850(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	a8;a0:C	32(E),M;T$32,L,L;A	L,80(E);K$2192,H,L;D	L,L;A(M)(L),L;N	L,a1;C	E,L;C$1,E;R	a5;a1:K$32,H,Q;D	Q,Q;D	J,V;K$8,J,d;D	d,d;K$2196,H,W;D	W,W;t	56(E),(c,g);A(M)(Q),Q;A(M)(V),J;A(M)(d),F;A(M)(W),G;r	g,L;AF	a7;K	L<<4,c,L;t(L),(L,z);C	Ty6(SB),M;r	M,L;j	a6
C	E,m+0(FP)
A	H,l0+8(FP)
C(z),L;C	Q,H;O(L)
C	m+0(FP),L
A	40(L),M;N	M,a3;U	E,a2;C$1,E;R	a5;a2:C	L,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9123752,H;C$276,J;C$8512828,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3
A	l0+8(FP),H
C$80,J;C$786691,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn16899(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a4;a3:C	f,E
A E,r0+32(FP)
Y(X)
a4:C	M,L;C	f,E;a5:A	80(L),H;K$32,H,H;A	H,80(L)
A E,r0+32(FP)
Y(X)
a6:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AT$0;R	a8

TEXT ·Fn17046(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
AP$31,J,a1;P$31,F;Ar	a0;C$1,E;R	a7;a0:C$1,E;R	a2;a1:C$-1,E
A E,r0+24(FP)
Y(X)
a2:P$2,H;w	a3;K$1,E,H;P$128,J;Ad	a4;C	J,E;R	a5;a3:K$3,E,H;a4:AU$2147483647,J,F;K	J,H,J;P	F,H;C$-1,H;AB	GE,H,J,E
A E,r0+24(FP)
Y(X)
a5:K$1,H,H;y$8,J,$24,J;N	J,a5;C	E,J;R	a4;a6:C	G,E;a7:K$1,E,G;y$7,F,$25,F;N	F,a6;C	G,E;R	a2

TEXT ·Fn17222(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a0;C	32(E),F;R	a3;a0:
C	E,m+0(FP)
C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C$9133859,H;C$838,J;C$8916473,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C$32,H;C$786690,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:K$4,H,G;D	G,G;A(F)(G),G;U	G,a5;D	G,G;A(F)(G),G;AY$255,J;j	a4;AY	G,J;w	a5;R	a6;a4:P	G,J;w	a6;a5:K$44,H,H;D	H,H;A(F)(H),H;N	H,a3;C	f,H;a6:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn17312(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;P	H,J;w	a7;C	32(E),G;K$16,J,L;D	L,L;Z(G)(L),L;AL$2,L,a0;C$8,F;R	a1;a0:C$4,F;a1:
A	H,l0+8(FP)
A	J,l1+12(FP)
K	F,J,L;D	L,L;A(G)(L),L;K$8,H,M;D	M,M;A(G)(M),M;P	L,M;AO	a2
C	E,m+0(FP)
A	L,68a;C	L,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17310(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;U	E,a5;C	32(F),G;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,L;a2:K$4,J,M;D	M,M;A(G)(M),Q;P$0,Q;AR	a4;Ac$2,L,F;U	F,a3;C	G,80a;C	M,72a;D	H,L;A(G)(L),H;D	J,L;A(G)(L),J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l0+8(FP),H
A	l1+12(FP),J
C	80a,G;C	72a,M;a3:A(G)(M),Q;a4:K$4,H,F;D	F,F;A	Q,(G)(F);K$12,J,J;D	J,J;A(G)(J),J;K$12,H,F;D	F,F;A	J,(G)(F);R	a7;a5:C	f,E
A E,r0+16(FP)
Y(X)
a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn17427(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,68a;T$32,M,Q;A	Q,80(E);T$4,M,V;D	V,V;A	f,(L)(V);T$16,M,V;D	V,V;C$17179869188,d;C	d,(L)(V);T$28,M,V;D	V,V;A	F,(L)(V);D	Q,V;A	J,(L)(V);Ac$3,G,V;T$20,M,d;D	d,d;T$8,M,W;D	W,W;T$20,M,c;T$24,M,g;D	g,g;T$16,M,M;BC$16,V,n;AU	G<<3,n,G;C$4278255360,n;u	n,G,G;BC$8,V,V;AU	G>>8,V,G;A	G,(L)(d);A	c,(L)(W);A	M,(L)(g);C	H,J;C$24146420,F;C	Q,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17089(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a0;C	f,E
A E,r0+24(FP)
Y(X)
a0:A	68a,H;A	H,80(G)
A E,r0+24(FP)
Y(X)

TEXT ·Fn1751(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	L,84a;T$16,L,F;C	32(E),M;A	F,80(E);U	J,a2
A	H,l0+8(FP)
A	G,l3+20(FP)
K$8,J,F;D	F,F;Z(M)(F),F;P$10,F;j	a0;D	J,F;A(M)(F),F;K$8,F,J;a0:T$8,L,F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn1766(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),G;U	E,a1
A	l3+20(FP),H
K$8,H,J;D	J,J;C$1,L;A	L,(G)(J);R	a3;a1:
A	l0+8(FP),L
T$16,L,L;D	L,L;A(G)(L),H;A	84a,L;T$8,L,L;D	L,L;C(G)(L),J;C	F,E
A	l3+20(FP),F
C E,8a;A H,16a;C J,24a;A F,32a;O ·gcasmFwdFn1673(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,F
A	l3+20(FP),H
R	a3;a2:K$16,H,G;D	G,G;A(M)(G),G;K$4,G,G;D	G,G;A(M)(G),G;D	F,L;A	G,(M)(L);C	f,H;C$8506863,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,F;C	f,H;a3:A	84a,J;A	J,80(F);C	H,E
A E,r0+24(FP)
Y(X)
a4:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn17539(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn19726(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a0;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9133598,H;C$777,J;C$9016454,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$46,H;C$160,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a0:C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn17050(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a1;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9133598,H;C$782,J;C$9016454,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$46,H;C$524301,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a1:A	E,76a;C	32(J),F
A	l0+8(FP),G
D	G,G;C	G,80a;A(F)(G),H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn17052(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	32(J),H;C	80a,J;A	76a,F;A	F,(H)(J);C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn17585(SB),$128-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;C$8746113,G;R	a1;a0:A	108a,L;K$1,L,H;A	92a,L;K$1,L,G;C	J,E;a1:A	H,108a;A	G,92a;D	H,J;C	J,112a;k(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,88a
C	m+0(FP),E
C	32(E),J;A	92a,F;D	F,F;k(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	88a,G;P	G,E;j	a2;C	112a,L;Z(F)(L),L;N	L,a0;C	G,E;R	a3;a2:C	E,H;C	G,E;C	H,G;a3:P	G,E;j	a4;C$1,E;R	aj;a4:
A	l0+8(FP),E
C$8879606,H;R	a6;a5:A	104a,G;K$1,G,E;A	84a,G;K$1,G,H;a6:A	E,104a;A	H,84a;D	E,G;C	G,112a;k(F)(G),H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,80a
C	m+0(FP),E
C	32(E),J;A	84a,F;D	F,F;k(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	80a,G;P	G,E;j	a7;C	112a,L;Z(F)(L),L;N	L,a5;C	G,E;R	a8;a7:C	E,H;C	G,E;C	H,G;a8:P	G,E;j	a9;C$1,E;R	aj;a9:
A	l0+8(FP),E
C$8866974,H;R	ab;aa:A	100a,G;K$1,G,E;A	76a,G;K$1,G,H;ab:A	E,100a;A	H,76a;D	E,G;C	G,112a;k(F)(G),H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,72a
C	m+0(FP),E
C	32(E),J;A	76a,F;D	F,F;k(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	72a,G;P	G,E;j	ac;C	112a,L;Z(F)(L),L;N	L,aa;C	G,E;R	ad;ac:C	E,H;C	G,E;C	H,G;ad:P	G,E;j	ae;C	f,E;R	aj;ae:
A	l0+8(FP),E
C$8905609,H;R	ag;af:A	96a,G;K$1,G,E;A	68a,G;K$1,G,H;ag:A	E,96a;A	H,68a;D	E,G;C	G,112a;k(F)(G),H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E;A	E,64a
C	m+0(FP),E
C	32(E),J;A	68a,F;D	F,F;k(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18778(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	64a,G;P	G,E;j	ah;C	112a,L;Z(F)(L),L;N	L,af;C	G,E;R	ai;ah:C	E,H;C	G,E;C	H,G;ai:P	G,E;j	ak;C	f,E;aj:
A	l1+12(FP),H
D	H,H;A	E,(F)(H);C$1,E
A E,r0+16(FP)
Y(X)
ak:C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,al;C$9130627,H;C$201,J;C$8787260,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,al;C$14,H;C$122,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,am;al:C	f,E
A E,r0+16(FP)
Y(X)
am:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn17619(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;C	M,96a;A	f,(G)(M);D	J,M;C	M,88a;A(G)(M),M;T$8,L,Q;D	Q,Q;C	Q,80a;A	M,(G)(Q);T$4,L,H;T$8,L,J;A	J,76a;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17106(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;N	E,a0;C	f,E;R	a4;a0:C	32(G),L;C	96a,M;A(L)(M),M;K$8,M,Q;D	Q,Q;A(L)(Q),Q;C	80a,V;A	Q,(L)(V);D	M,M;A(L)(M),F;C	G,E
A	l0+8(FP),H
A	76a,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17618(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;A	E,72a;C	32(G),J;U	E,a1;C	88a,F;A(J)(F),L
A	l2+16(FP),M
K	L,M,L;A	L,(J)(F);a1:C	96a,F;A(J)(F),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn17052(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C	J,G;A	72a,E;a4:A	68a,H;A	H,80(G)
A E,r0+24(FP)
Y(X)

TEXT ·Fn17631(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;N	H,a0;C$163,H;C$786690,J;R	a3;a0:N	J,a1;C$163,H;C$786690,J;R	a3;a1:C	32(E),F;D	H,G;A(F)(G),G;K$12,G,G;D	G,G;A(F)(G),F;N	F,a2;C$167,H;C$108,J;R	a3;a2:t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	a7;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a4;N	E,a6;C	F,E;C$171,H;C$106,J;a3:A	J,68a;A	H,64a;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a4;C$9133838,H;A	64a,J;C$9108634,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a4;C$37,H;A	68a,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	f,E;a6:
A E,r0+16(FP)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);AT$0

TEXT ·Fn17676(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
T$32,G,F;A	F,80(E);C E,8a;S(H,J),16a;O ·gcasmFwdFn17777(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;U	E,a1;C	F,G;C$1,E;R	a6;a1:C	32(F),G
A	l1+12(FP),J
K$12,J,L;D	L,L;A(G)(L),M;K$4,M,M;D	M,M;A(G)(M),M;N	M,a2;C	F,G;C$1,E;R	a6;a2:
A	l0+8(FP),H
D	H,M;A(G)(M),M;K$108,M,M;D	M,M;A(G)(M),G;N	G,a3;C	F,G;C	f,E;R	a6;a3:t	56(F),(M,Q);r	Q,G;AF	a8;K	G<<4,M,G;t(G),(E,z);C	Ty7(SB),G;r	G,E;j	a7;C	L,64a;C(z),G;C	F,E
A	l2+16(FP),F
O(G)
C	m+0(FP),G
A	40(G),L;N	L,a5;N	E,a4;C	f,E;R	a6;a4:C	32(G),L;C	64a,M;A(L)(M),F
A	l1+12(FP),M
K$8,M,M;D	M,M;A(L)(M),J;C	G,E;C	F,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17652(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a6;a5:C	f,E
A E,r0+24(FP)
Y(X)
a6:A	80(G),H;K$32,H,H;A	H,80(G)
A E,r0+24(FP)
Y(X)
a7:C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn17764(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	aa;a0:C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;A(G)(F),F;K$36,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a9;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a8
C	E,m+0(FP)
C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a7;P$511,E;AR	a1;C$256,E;R	a6;a1:P$383,E;AR	a2;C$192,E;R	a6;a2:P$255,E;AR	a3;C$128,E;R	a6;a3:P$223,E;AR	a4;C$112,E;R	a6;a4:P$159,E;AR	a5;C$80,E;R	a6;a5:C$2,H;U H,gcasmdivs228;AH$1,H;w gcasmdivs228;Am H,E,E;B gcasmdivd228;gcasmdivs228:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd228:
C	m+0(FP),J
a6:A	80(J),H;K$32,H,H;A	H,80(J)
A E,r0+16(FP)
Y(X)
a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:AT$0;R	aa

TEXT ·Fn17789(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a1;C	32(E),G;K$24,H,L;D	L,L;A(G)(L),M;T$1,M,Q;A	Q,(G)(L);P$1,M;AV	a1
C	E,m+0(FP)
K$16,H,L;D	L,L;A(G)(L),M;U	M,a0
A	H,l0+8(FP)
D	M,Q;A(G)(Q),G;U	G,a3;C	L,80a;K$4,M,J;R	a5;a0:C$9122186,J;C$101,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;a1:
Y(X)
a2:
Y(X)
a3:C	M,H;C$9122186,J;C$98,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2
A	l0+8(FP),H
R	a0;a4:K$4,L,J;C	M,G;a5:A	J,76a;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn17756(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),G;A	76a,L;D	L,M;A(G)(M),M;N	M,a4;C	80a,L;A(G)(L),M;R	a3

TEXT ·Fn17801(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
C	32(E),d;A	80(E),W;A	W,96a;T$16,W,c;A	c,80(E);T$4,W,c;D	c,c;A	G,(d)(c);N	G,a0;P$0,Q;AB	NE,M,f,d;U	d,a2;a0:C	J,H;C	F,J;C	M,F;C	Q,G;C	V,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn17807(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;N	Q,a3;N	E,a1;C	32(M),H
A	l4+24(FP),J
D	J,J;A	f,(H)(J);C	f,E;R	a6;a1:A	E,100a;A	96a,F;T$4,F,F
A	l3+20(FP),G
P$0,G;AB	NE,F,f,J;C	E,H;C	M,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17707(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),J
A	l4+24(FP),G
D	G,G;A	E,(J)(G);C	F,E;A	100a,H;C E,8a;A H,16a;O ·gcasmFwdFn17705(SB)
C	m+0(FP),J
A	40(J),F;N	F,a3;R	a5;a2:C	V,H;C E,8a;A H,16a;O ·gcasmFwdFn17710(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:C	f,E
A E,r0+40(FP)
Y(X)
a4:C	32(J),H
A	l4+24(FP),F
D	F,F;A	E,(H)(F);a5:C	J,M;C$1,E;a6:A	96a,H;A	H,80(M)
A E,r0+40(FP)
Y(X)

TEXT ·Fn1782(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a1;C	32(E),F;U	J,a0;D	J,G;Z(F)(G),G;U	G,a0;K$48,H,H;D	H,H;A(F)(H),H;N	H,a5;R	a1;a0:K$48,H,H;D	H,H;A(F)(H),H;N	H,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:K$12,H,J;D	J,J;A(F)(J),J;N	J,a3;K$8,H,J;D	J,J;A(F)(J),J;N	J,a4;a3:D	H,H;A(F)(H),H;N	H,a2;R	a1;a4:C	H,E
A E,r0+16(FP)
Y(X)
a5:K$12,H,G;D	G,G;A(F)(G),G;U	G,ab;P	G,J;j	a6;C$1,E;R	aa;a6:C	J,E;R	a8;a7:K$1,J,J;K$1,G,G;a8:D	J,L;Z(F)(L),L;D	G,M;Z(F)(M),M;P	L,M;j	a9;N	L,a7;C	E,J;C$1,E;R	aa;a9:C	E,J;C	f,E;aa:N	E,ac;ab:D	H,H;A(F)(H),H;N	H,a5;R	a1;ac:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1783(SB),$96-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;U	H,a0;K$32,H,M;D	M,M;A(L)(M),M;R	a1;a0:C	f,M;a1:
C	E,m+0(FP)
A	J,l1+12(FP)
A	M,68a;K$8,J,G;D	G,G;C	G,80a;A(L)(G),J;C	f,H;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15353(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;A	E,64a;C	32(G),L
A	l1+12(FP),M
K$12,M,M;D	M,M;A(L)(M),H;N	H,a2;C$8565601,Q;R	a3;a2:C	M,72a;C	G,E;C E,8a;A H,16a;O ·Fn15578(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),L;A	64a,M;K$12,M,Q;D	Q,Q;A	E,(L)(Q);C	72a,Q;A(L)(Q),Q;C	J,G;a3:C	80a,M;A(L)(M),L;C	G,E;A	68a,H;C	f,J;C	Q,F;C	L,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn15378(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),G;K$36,E,M;D	M,M;A	64a,Q;A	Q,(G)(M);K$20,E,M;D	M,M
A	l0+8(FP),Q
A	Q,(G)(M);K$4,E,M;D	M,M;C$18,Q;A	Q,(G)(M);C	E,H
A	l2+16(FP),J
A	l3+20(FP),F
C	L,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1735(SB)
C	m+0(FP),G
A	40(G),L;U	L,a5;a4:
Y(X)
a5:C	32(G),E
A	l2+16(FP),H
D	H,H;A(E)(H),H;T$24,H,H;D	H,H
A	l3+20(FP),J
A	J,(E)(H)
Y(X)

TEXT ·Fn17969(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;N	J,a0;C	f,F;R	aa;a0:P$0,F;AV	a1;C	f,F;R	aa;a1:C	32(E),G;K$40,H,L;D	L,L;A(G)(L),L;N	H,a2;C	f,M;R	a3;a2:K$44,H,M;D	M,M;A(G)(M),M;a3:
C	E,m+0(FP)
A	H,l0+8(FP)
A	M,80a;N	L,a4;C	f,F;R	a6;a4:N	M,a5;C	f,F;R	a6;a5:
A	J,l1+12(FP)
A	L,76a;C	M,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17210(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;C	32(G),L
A	l0+8(FP),H
A	l1+12(FP),J
A	80a,M;C	L,G;C	E,F
C	m+0(FP),E
A	76a,L;a6:K$20,H,Q;D	Q,Q;A(G)(Q),Q;U	Q,a9;P$0,F;AR	a9;A	F,84a;C	L,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17992(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a8;a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:C	32(G),H;U	E,ab;A	84a,F;A	80a,M;C	H,G
A	l0+8(FP),H
a9:U	M,aa;K$28,H,J;D	J,J;A(G)(J),L;u$-16,L,L;A	L,(G)(J);K$44,H,L;D	L,L;A(G)(L),L;K$32,L,M;D	M,M;A(G)(M),M;K$32,H,H;D	H,H;A	M,(G)(H);A(G)(J),H;K$28,L,L;D	L,L;A(G)(L),L;u$15,L,L;AI	L,H,H;A	H,(G)(J);aa:C	F,E
A E,r0+24(FP)
Y(X)
ab:
A	l0+8(FP),J
K$28,J,J;D	J,J;A(H)(J),F;u$-16,F,F;A	F,(H)(J);C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn18022(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;A	f,(G)(M);D	H,M;A(G)(M),Q;N	Q,a0;C	f,H;R	ag;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	M,56a;A	Q,44a;N	H,a1;C$24173120,d;C$24172864,V;R	a5;a1:K$88,H,V;D	V,V;A(G)(V),V;AL$1,V,a2;C$24172608,d;R	a3;a2:C$24173120,d;a3:AL$1,V,a4;C$24172352,V;R	a5;a4:C$24172864,V;a5:C	G,64a;A	L,52a;A	d,48a;A	V,40a;T$4,L,J;D	J,J;A(G)(J),E;C$4,H;U H,gcasmdivs212;AH$1,H;w gcasmdivs212;Am H,E,E;B gcasmdivd212;gcasmdivs212:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd212:K	E<<1,E,J;A	44a,F;P$3,F;Ar	a6;A	48a,E;A	40a,H;C	64a,G
A	l1+12(FP),L
A	l0+8(FP),M
C	L,Q;C	f,V;C	f,d;R	ai;a6:C	f,E
A	l1+12(FP),H
C	f,G;C$2,L;a7:An	E,M;K	F,M,F;N	F,a8
A	l0+8(FP),F
K	F,E,L;K$4,L,L;D	L,L;C	64a,M;Z(M)(L),L;C	L,Q;K$2,H,V;D	V,V;C$15677,d;AG	d,(M)(V);A	40a,V;K	Q,V,Q;D	Q,Q;Z(M)(Q),Q;D	H,V;k	Q,(M)(V);BA$4,L,$8,L;u$48,L,L;A	48a,Q;K	L,Q,L;D	L,L;Z(M)(L),L;K$1,H,Q;D	Q,Q;k	L,(M)(Q);K$4,G,L;K$4,H,Q;U	F,ab;K	E,J,E;K$1,E,J;A	J,J;C$2863311531,V;Ak	V,J,V;ASR$37,V,V;T	J->63,V,J;Ac$4,J,J;K	J<<1,J,J;T	J,E,E;AH$1,E;j	ab;K$88,F,E;D	E,E;Z(M)(E),E;AP$0,E,ab;K$4,H,E;D	E,E;C$10,J;k	J,(M)(E);K$5,G,L;K$5,H,Q;R	ab;a8:P$1,F;j	aa
A	l0+8(FP),F
K	F,E,E;K$4,E,M;K$5,E,E;D	E,E;C	64a,Q;Z(Q)(E),E;C	E,V;D	M,M;Z(Q)(M),M;C	M,d;K$3,H,W;D	W,W;C$61,c;k	c,(Q)(W);A	40a,W;K	d,W,d;D	d,d;Z(Q)(d),d;D	H,W;k	d,(Q)(W);BA$2,E,$8,E;u$60,E,E;A	48a,d;K	E,d,E;D	E,E;Z(Q)(E),E;K$2,H,W;D	W,W;k	E,(Q)(W);BA$4,M,$8,E;u$48,E,E;K	E,d,E;D	V,M;K	M>>4,E,E;D	E,E;Z(Q)(E),E;K$1,H,M;D	M,M;k	E,(Q)(M);K$4,G,E;K$4,H,M;U	F,a9;K	J,L,J;A	J,L;C$2863311531,V;Ak	V,L,V;ASR$37,V,V;T	L->63,V,L;Ac$4,L,L;K	L<<1,L,L;P	J,L;j	a9;K$88,F,J;D	J,J;Z(Q)(J),J;AP$0,J,a9;K$4,H,J;D	J,J;C$10,L;k	L,(Q)(J);K$5,G,E;K$5,H,M;a9:C	E,L;C	M,H;C	Q,M;C	H,Q;R	ab;aa:
A	l0+8(FP),F
C	64a,M;C	H,Q;C	G,L;ab:D	Q,E;k	f,(M)(E);N	L,ac;C	f,L;R	af;ac:K$88,F,E;D	E,E;Z(M)(E),E;AL$0,E,ad
A	l1+12(FP),E
R	ae;ad:
A	l1+12(FP),E
K	L,E,H;D	H,H;C$10,J;k	J,(M)(H);K$1,L,L;ae:K	E,L,E;D	E,E;k	f,(M)(E);C	56a,E;A	f,(M)(E);af:
C	m+0(FP),E
A	l2+16(FP),F
C	M,G;C	L,H;A	52a,L;ag:D	F,J;A	H,(G)(J);A	L,80(E)
Y(X)
ah:C	c,L;C	W,d;ai:K	V,M,W;K$4,W,c;K$5,W,g;D	g,g;Z(G)(g),g;C	g,n;K$6,W,W;D	W,W;Z(G)(W),W;D	c,c;Z(G)(c),c;C	c,AA;K	AA,H,AA;D	AA,AA;Z(G)(AA),AA;D	L,v;k	AA,(G)(v);K	E,W,AA;D	AA,AA;Z(G)(AA),AA;K$3,L,v;D	v,v;k	AA,(G)(v);BA$4,c,$8,c;u$48,c,c;K	c,E,c;D	n,n;K	n>>4,c,c;D	c,c;Z(G)(c),c;K$1,L,n;D	n,n;k	c,(G)(n);BA$2,g,$8,c;u$60,c,c;K	c,E,c;D	W,W;K	W>>6,c,W;D	W,W;Z(G)(W),W;K$2,L,c;D	c,c;k	W,(G)(c);K$4,d,W;K$4,L,c;U	M,aj;K	V,J,g;K$3,g,n;A	n,n;C$2863311531,AA;Ak	AA,n,AA;ASR$37,AA,AA;T	n->63,AA,n;Ac$4,n,n;K	n<<1,n,n;T	n,g,g;AH$3,g;j	aj;K$88,M,g;D	g,g;Z(G)(g),g;AP$0,g,aj;K$4,L,g;D	g,g;C$10,n;k	n,(G)(g);K$5,L,c;K$5,d,W;aj:K$5,V,L;K$3,V,V;P	L,F;AV	ah;T$3,F,d;D	d,d;C$2863311531,g;Ak	d,g,d;Ag$33,d,d;K	d<<1,d,d;K	F,d,d;T	F,d,d;K$5,d,L;C	V,E;C	c,H;C	W,G;R	a7

TEXT ·Fn18116(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	F,68a;T$96,F,G;C	32(E),L;A	G,80(E);N	J,a0;C	f,G;R	a1;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,F;C	E,G
C	m+0(FP),E
a1:T$64,F,M;T$48,F,Q;D	Q,Q;C$-1,V;A	V,(L)(Q);T$52,F,Q;D	Q,Q;A	G,(L)(Q);T$56,F,G;D	G,G;A	J,(L)(G);T$60,F,G;D	G,G;C$4,Q;A	Q,(L)(G);D	M,G;C$8667458,d;A	d,(L)(G);T$84,F,G;T$68,F,d;D	d,d;A	V,(L)(d);T$72,F,V;D	V,V;A	f,(L)(V);T$76,F,V;D	V,V;A	f,(L)(V);T$80,F,W;D	W,W;A	Q,(L)(W);D	G,G;C$8594220,Q;A	Q,(L)(G);T$8,F,G;D	G,G;A	f,(L)(G);T$16,F,G;D	G,G;C	f,(L)(G);T$24,F,G;D	G,G;C	f,(L)(G);T$84,F,G;D	G,G;C(L)(G),G;T$44,F,Q;D	Q,Q;C	G,(L)(Q);C(L)(V),G;T$36,F,Q;D	Q,Q;C	G,(L)(Q);A(L)(d),G;T$28,F,F;D	F,F;A	G,(L)(F);C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18109(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;C	f,E
A E,r0+16(FP)
Y(X)
a2:A	68a,H;A	H,80(F)
A E,r0+16(FP)
Y(X)

TEXT ·Fn18121(SB),$128-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$12,J,G;D	G,G;A(F)(G),L;N	L,a7
A	H,l0+8(FP)
C	G,112a;N	H,a0;C	f,L;R	a1;a0:D	H,L;A(F)(L),L;a1:
C	E,m+0(FP)
A	J,l1+12(FP)
D	J,J;A(F)(J),J;A	J,100a;K$48,J,J;D	J,J;C	J,104a;A(F)(J),J;K$20,J,J;D	J,J;A(F)(J),J;A	J,96a;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn18107(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),M;A	96a,Q;P	Q,E;j	a2;A	100a,H;K$52,H,H;R	a5;a2:
A	l1+12(FP),L
K$8,L,Q;D	Q,Q
A	l0+8(FP),V
A	V,(M)(Q);C	104a,Q;A(M)(Q),H;A	100a,Q;K$52,Q,Q;D	Q,Q;A(M)(Q),Q;K$4,L,V;D	V,V;A(M)(V),M;BA$1,M,$1,V;AI	M,V,F;C	J,E;C	Q,J;C$11373,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn18445(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;U	Q,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:U	E,a6;C	32(M),M
A	l1+12(FP),J
K$16,J,H;a5:D	H,H;A(M)(H),L;C	112a,H;A	L,(M)(H);R	a7;a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:C	L,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn18127(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;C	32(E),M;P$65536,L;AO	a0;O Hp2(SB);R	ac;a0:T$32,G,G;A	G,80(E);N	H,a1;C$1,H;R	a7;a1:
C	E,m+0(FP)
D	H,G;A(M)(G),G;P$1,G;j	a3;K$8,H,G;D	G,G;A(M)(G),G;N	G,a2;C$1,H;R	a7;a2:K$4,H,L;D	L,L;t	56(E),(Q,V);A(M)(L),L;r	V,G;AF	ab;K	G<<4,Q,G;t(G),(G,z);C	Ty8(SB),H;r	H,G;j	aa;C(z),G;C	J,H;C	F,J;C	L,F;O(G)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,E;C$1,H;R	a7;a3:P$2,G;j	a5;K$8,H,G;D	G,G;A(M)(G),G;t	56(E),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty7(SB),L;r	L,G;j	a8;C(z),G;C	H,L;C	J,H;C	F,J;C	L,F;O(G)
C	m+0(FP),G
A	40(G),L;U	L,a6;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	E,G;C	f,E;a6:C	E,H;C	G,E;a7:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a8:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	G,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn18139(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;C E,8a;O ·gcasmFwdFn17308(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a3;U	E,a5;A	E,84a;C	32(H),V
A	l1+12(FP),d
K$76,d,W;D	W,W;Z(V)(W),W;AP$0,W,a0;C	f,J;R	a1;a0:K$104,d,L;D	L,L;A(V)(L),J;K$8,d,L;D	L,L;A(V)(L),F;K$80,d,L;C	H,E;C	L,H
A	l0+8(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17376(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a3;U	E,a2;C	32(L),V;C	L,H
A	l1+12(FP),d
C	E,J;A	84a,E;a1:
A	l2+16(FP),W
D	W,c;C(V)(c),c;D	E,g;C	c,(V)(g);K$8,W,c;D	c,c;C(V)(c),c;K$8,E,g;D	g,g;C	c,(V)(g);K$16,W,W;D	W,W;A(V)(W),W;K$16,E,c;D	c,c;A(V)(c),g;u$-4,W,W;u$1,g,g;AI	W,g,W;AI$6,W,W;A	W,(V)(c);K$16,d,W;D	W,W;K$8,d,c;D	c,c;K$100,d,g;D	g,g;A(V)(g),g;K$12,g,g;D	g,g;A(V)(g),g;t	56(H),(n,AA);A(V)(W),F;A(V)(c),L;r	AA,g;AF	a7;K	g<<4,n,V;t(V),(V,z);C	Ty9(SB),W;r	W,V;j	a6;C(z),V;C	E,G
A	l0+8(FP),M
C	J,Q;C	H,E;C	d,H
A	l3+20(FP),J
O(V)
C	m+0(FP),V
A	40(V),d;N	d,a3;A	E,80a;C	V,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn17305(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3;A	80a,H;P$0,H;AD	NE,E
A E,r0+24(FP)
Y(X)
a2:C	L,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn17305(SB)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	f,E
A E,r0+24(FP)
Y(X)
a6:C	V,E;C	W,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AT$0

TEXT ·Fn1828(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;U	F,a0;C	f,H;C$8989971,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4;C	f,E
A E,r0+24(FP)
Y(X)
a0:C	32(E),F;D	J,J;C	J,80a;A(F)(J),J;A	J,72a;T$80,J,H;C E,8a;A H,16a;O ·gcasmFwdFn1813(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C E,8a;O ·gcasmFwdFn11443(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a4;A	E,76a;C	E,J;C	H,E;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13459(SB)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),H;A	72a,J;T$60,J,F;D	F,F;T$72,J,G;D	G,G;Z(H)(G),G;A	76a,E;K$80,E,L;A(H)(F),F;AL$2,G,a2;U	F,a1;T$64,J,G;D	G,G;A(H)(G),G;K$8,G,G;C	f,M;R	ab;a1:D	L,F;A	f,(H)(F);R	a5;a2:U	F,a3;T$64,J,G;D	G,G;A(H)(G),G;K$8,G,G;C	f,M;R	a7;a3:D	L,F;A	f,(H)(F);R	a5;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	80a,F;A(H)(F),F;D	F,G;A(H)(G),L;K$1,L,L;A	L,(H)(G);K$56,E,G;D	G,G;C$776,L;A	L,(H)(G);K$48,E,G;D	G,G;A	F,(H)(G);K$64,E,F;D	F,F;C$10420544,G;A	G,(H)(F);T$20,J,J;D	J,J;A(H)(J),J;K$84,E,F;D	F,F;A	J,(H)(F)
A E,r0+24(FP)
Y(X)
a6:K$32,G,G;a7:D	G,Q;Z(H)(Q),Q;N	Q,a8;K$1,M,M;P	M,F;j	a6;R	a9;a8:D	L,F;A	M,(H)(F);R	a5;a9:C	F,M;R	a8;aa:K$16,G,G;ab:D	G,Q;Z(H)(Q),Q;N	Q,a8;K$1,M,M;P	M,F;j	aa;R	a9

TEXT ·Fn18285(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;P$3,J;j	a1;D	H,H;A(L)(H),H;P$1172,H;w	a0;D	G,H;C$672,J;A	J,(L)(H);C$1,E
A E,r0+24(FP)
Y(X)
a0:D	G,H;C$1143,J;A	J,(L)(H);C$2,E
A E,r0+24(FP)
Y(X)
a1:
C	E,m+0(FP)
A	G,l3+20(FP)
P$9,J;j	a4;D	H,J;A(L)(J),J;N	J,a2;C	f,E;R	a7;a2:K$48,H,J;D	J,J;A(L)(J),J;U	J,a3;C	f,E;R	a7;a3:
A	F,l2+16(FP)
C E,8a;A H,16a;O ·gcasmFwdFn18493(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a6;C	E,H
A	l2+16(FP),F
C	f,G;C	J,E
A	l3+20(FP),J
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17747(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;N	L,a6
A E,r0+24(FP)
Y(X)
a4:P$10,J;w	a5;C$-2,E;R	a7;a5:C E,8a;A H,16a;O ·gcasmFwdFn18493(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a6;C	E,H
A	l3+20(FP),F
C	J,E;C$4,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17746(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a7;a6:C	f,E
A E,r0+24(FP)
Y(X)
a7:
A E,r0+24(FP)
Y(X)

TEXT ·Fn18319(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;A	80(E),F;T$64,F,G;A	G,80(E);K$56,H,L;D	L,L;C(J)(L),L;T$8,F,M;D	M,M;C	L,(J)(M);K$48,H,Q;D	Q,Q;C(J)(Q),Q;T$16,F,V;D	V,V;C	Q,(J)(V);K$40,H,Q;D	Q,Q;C(J)(Q),Q;T$24,F,V;D	V,V;C	Q,(J)(V);K$32,H,Q;D	Q,Q;C(J)(Q),Q;T$32,F,V;D	V,V;C	Q,(J)(V);K$24,H,d;D	d,d;C(J)(d),d;T$40,F,W;D	W,W;C	d,(J)(W);K$16,H,d;D	d,d;C(J)(d),d;T$48,F,W;D	W,W;C	d,(J)(W);K$8,H,d;D	d,d;C(J)(d),d;T$56,F,W;D	W,W;C	d,(J)(W);D	H,H;C(J)(H),H;D	G,G;C	H,(J)(G);u$72057594037927935,H,d;K	L>>56,d,d;T$56,F,W;D	W,W;C(J)(W),c;u$72057594037927935,c,g;K	H>>56,g,H;T$48,F,g;D	g,g;C(J)(g),n;u$72057594037927935,n,AA;K	c>>56,AA,c;T$40,F,AA;D	AA,AA;C(J)(AA),v;u$72057594037927935,v,q;K	n>>56,q,n;C$72057594037927935,q;T	q,d,s;u$72057594037927935,s,AE;K	L>>56,Q,Q;u$72057594037927935,Q,AM;K	v>>56,AM,v;T$24,F,AM;D	AM,AM;C(J)(AM),Ah;u$72057594037927935,Ah,Aq;K	Q>>56,Aq,Q;T$16,F,Aq;D	Aq,Aq;C(J)(Aq),At;u$72057594037927935,At,R24;K	Ah>>56,R24,Ah;u$72057594037927935,L,L;K	At>>56,L,L;r	s,d;AD	HI,d;D	d,d;T$1,d,At;Av$56,s,At,s;K	H,s,H;T	q,H,At;u$72057594037927935,At,R24;r	H,s;AD	HI,s;D	s,s;K	d,s,d;r	H,At;AD	LO,H;D	H,H;K	H,d,H;T$2,H,H;Av$56,At,H,d;K	c,d,c;T	q,c,s;u$72057594037927935,s,At;r	c,d;AD	HI,d;D	d,d;K	H->56,d,H;r	c,s;AD	LO,d;D	d,d;K	d,H,H;T$1,H,H;Av$56,s,H,d;K	n,d,c;T	q,c,n;u$72057594037927935,n,s;r	c,d;AD	HI,d;D	d,d;K	H->56,d,H;r	c,n;AD	LO,d;D	d,d;K	d,H,H;T$1,H,H;Av$56,n,H,d;K	d,v,c;C$72057594037927934,n;T	n,c,n;u$72057594037927935,n,v;r	c,d;AD	HI,d;D	d,d;K	H->56,d,H;r	c,n;AD	LO,d;D	d,d;K	H,d,H;T$1,H,H;Av$56,n,H,d;K	d,Q,Q;T	q,Q,c;u$72057594037927935,c,n;r	Q,d;AD	HI,d;D	d,d;K	H->56,d,H;r	Q,c;AD	LO,Q;D	Q,Q;K	Q,H,H;T$1,H,H;Av$56,c,H,Q;K	Ah,Q,d;T	q,d,c;u$72057594037927935,c,Ah;r	d,Q;AD	HI,Q;D	Q,Q;K	H->56,Q,H;r	d,c;AD	LO,Q;D	Q,Q;K	Q,H,H;T$1,H,H;Av$56,c,H,Q;K	Q,L,L;T	q,L,d;r	L,Q;AD	HI,Q;D	Q,Q;K	H->56,Q,H;r	L,d;AD	LO,Q;D	Q,Q;K	Q,H,H;Av$56,d,H,H;T$256,H,Q;u$72057594037927935,Q,d;K	d,AE,c;u$72057594037927935,c,q;C	q,(J)(G);u$72057594037927934,Q,Q;r	c,AE;AD	HI,q;D	q,q;Av$56,c,q,c;K	R24,c,q;K	d,q,AE;u$72057594037927935,AE,R24;C	R24,(J)(W);r	q,c;AD	HI,W;D	W,W;r	q,AE;AD	LO,c;D	c,c;K	W,c,W;Av$56,AE,W,W;K	W,At,c;K	d,c,q;u$72057594037927935,q,AE;C	AE,(J)(g);r	c,W;AD	HI,W;D	W,W;r	c,q;AD	LO,c;D	c,c;K	W,c,W;Av$56,q,W,W;K	W,s,c;K	d,c,g;u$72057594037927935,g,q;C	q,(J)(AA);r	c,W;AD	HI,W;D	W,W;r	c,g;AD	LO,c;D	c,c;K	c,W,W;Av$56,g,W,W;K	W,v,c;K	c,Q,Q;u$72057594037927935,Q,g;C	g,(J)(V);r	c,W;AD	HI,V;D	V,V;r	c,Q;AD	LO,W;D	W,W;K	V,W,V;Av$56,Q,V,Q;K	n,Q,V;K	d,V,W;u$72057594037927935,W,c;C	c,(J)(AM);r	V,Q;AD	HI,Q;D	Q,Q;r	V,W;AD	LO,V;D	V,V;K	Q,V,Q;Av$56,W,Q,Q;K	Q,Ah,V;K	d,V,d;u$72057594037927935,d,W;C	W,(J)(Aq);r	V,Q;AD	HI,Q;D	Q,Q;r	V,d;AD	LO,V;D	V,V;K	V,Q,Q;Av$56,d,Q,Q;K	Q,L,L;K	L,H,H;C$72057594037928191,L;T	L,H,H;u$72057594037927935,H,H;C	H,(J)(M);C(J)(G),H;A	F,80(E);u$1,H,H;C	f,J;T	H,J,E
C E,r0+16(FP)
Y(X)

TEXT ·Fn18424(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$60,H,H;D	H,H;A(F)(H),H;N	H,a0;C$-1,G;R	a1;a0:D	H,G;A(F)(G),G;a1:P$0,G;AR	a2;C	f,E;R	a5;a2:C	f,E;a3:
A E,r0+16(FP)
Y(X)
a4:C	L,E;a5:N	H,a6;C	f,L;R	a9;a6:AL$31,E,a7;C	f,L;R	a9;a7:D	H,L;A(F)(L),L;P	L,E;Ar	a8;C	f,L;R	a9;a8:K$4,H,L;D	L,L;A(F)(L),L;K	E<<2,L,L;D	L,L;A(F)(L),L;a9:K$8,L,M;D	M,M;A(F)(M),M;C$135,Q;u	Q,M,M;P$135,M;j	aa;D	L,M;A(F)(M),M;P	M,J;w	ac;K$4,J,Q;D	Q,Q;A(F)(Q),Q;K$4,M,V;D	V,V;A(F)(V),V;P	Q,V;j	aa;K$20,J,Q;D	Q,Q;A(F)(Q),Q;K$20,M,M;D	M,M;A(F)(M),M;P	Q,M;w	ab;aa:K$1,E,L;P	L,G;j	a4;R	a2;ab:C	L,E;R	a3;ac:C	L,E;R	a3

TEXT ·Fn18622(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a0
C	E,m+0(FP)
A	H,l0+8(FP)
C E,8a;A H,16a;O ·gcasmFwdFn18624(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),G
A	l0+8(FP),L
K$32,L,L;D	L,L;A(G)(L),H;C$9134002,J;C$1237,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),G
A	l0+8(FP),L
K$28,L,L;D	L,L;C	L,64a;A(G)(L),H;C$9134002,J;C$1238,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),J;C	64a,F;C	f,(J)(F)
A	l0+8(FP),F
K$16,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18433(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),G
A	l0+8(FP),L
K$8,L,L;D	L,L;A(G)(L),H;C$9134002,J;C$247,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),J
A	l0+8(FP),F
K$64,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),J
A	l0+8(FP),F
K$68,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),J
A	l0+8(FP),F
K$76,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1
A	l0+8(FP),H
C$9134002,J;C$251,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;a0:
Y(X)
a1:
Y(X)

TEXT ·Fn18668(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;C	F,80a;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),J
A	l0+8(FP),F
K$4,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),J
A	l0+8(FP),F
K$8,F,F;D	F,F;C	F,72a;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),J
A	l0+8(FP),F
K$12,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),G
A	l0+8(FP),L
K$16,L,L;D	L,L;C	L,64a;A(G)(L),H;C$9123177,J;C$41,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;U	L,a1;a0:
Y(X)
a1:C	32(G),E
A	l0+8(FP),H
K$48,H,J;D	J,J;K$40,H,F;D	F,F;C	f,(E)(F);K$32,H,G;D	G,G;C	f,(E)(G);K$24,H,H;D	H,H;C	f,(E)(H);C	f,(E)(J);C	64a,J;C	f,(E)(J);C	72a,J;C	f,(E)(J);C	80a,J;C	f,(E)(J);C$3,J;A	J,(E)(F);C$-1,J;A	J,(E)(G);A	J,(E)(H)
Y(X)

TEXT ·Fn18691(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;T$80,L,M;A	M,80(E);D	H,Q;A(G)(Q),Q;U	Q,a6
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	L,72a;A	M,76a;K$4,H,Q;D	Q,Q;C	Q,80a;A(G)(Q),H;T$4,L,F;C	M,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17994(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a0;C	G,E;A	72a,L;R	a6;a0:C	32(G),F;C	80a,L;A(F)(L),H
A	l0+8(FP),L
K$12,L,L;D	L,L;A(F)(L),J;C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17999(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a1;C	F,E;A	72a,L;R	a6;a1:C	32(F),G;C	80a,L;A(G)(L),H;A	72a,L;T$4,L,L;D	L,L;A(G)(L),G;C	F,E;A	76a,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17992(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a2;C	G,E;A	72a,L;R	a6;a2:C	32(G),L;C	80a,M;A(L)(M),H;C	G,E
A	l1+12(FP),J
A	l2+16(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17994(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:U	E,a5;C	G,E;A	72a,L;C$1,H;R	a7;a5:C	G,E;A	72a,L;a6:C	f,H;a7:A	L,80(E);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn1871(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),Q;A	96(E),V;T	V,Q,V;P$65536,V;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
C	32(E),V;T$32,Q,Q;A	Q,80(E);C	·_consts+64(SB),Q;A(V)(Q),Q;U	Q,a2;K$12,H,Q;D	Q,Q;A(V)(Q),Q;K$128,Q,Q;D	Q,Q;A(V)(Q),Q;N	Q,a1;C$9729228,F;R	a3;a1:K$24,Q,L;C	J,F;C	f,G;C$1236,M;C	H,J;C	Q,H;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn1863(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a4;R	a6;a2:C$9774929,F;a3:t	·_consts+72(SB),(G,L);A(V)(L),L;t	56(E),(M,Q);A(V)(G),G;r	Q,L;AF	a8;K	L<<4,M,L;t(L),(L,z);C	Ty8(SB),M;r	M,L;j	a7
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),L;C	G,H;C	F,J;C	f,F;O(L)
C	m+0(FP),E
A	40(E),G;N	G,a4
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:
Y(X)
a5:C	F,Q;a6:A	80(Q),E;K$32,E,E;A	E,80(Q)
Y(X)
a7:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn1872(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),Q;A	96(E),V;T	V,Q,V;P$65536,V;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
C	32(E),V;T$32,Q,Q;A	Q,80(E);C	·_consts+64(SB),Q;A(V)(Q),Q;U	Q,a2;K$12,H,Q;D	Q,Q;A(V)(Q),Q;K$128,Q,Q;D	Q,Q;A(V)(Q),Q;N	Q,a1;C$9729228,F;R	a3;a1:K$24,Q,L;C	J,F;C$1,G;C$1236,M;C	H,J;C	Q,H;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn1863(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a4;R	a6;a2:C$9774929,F;a3:t	·_consts+72(SB),(G,L);A(V)(L),L;t	56(E),(M,Q);A(V)(G),G;r	Q,L;AF	a8;K	L<<4,M,L;t(L),(L,z);C	Ty8(SB),M;r	M,L;j	a7
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),L;C	G,H;C	F,J;C	f,F;O(L)
C	m+0(FP),E
A	40(E),G;N	G,a4
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:
Y(X)
a5:C	F,Q;a6:A	80(Q),E;K$32,E,E;A	E,80(Q)
Y(X)
a7:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn18841(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;U	H,a1;U	J,a0;C	32(E),L;C	H,M;C	J,Q;R	a8;a0:C	H,J;R	a3;a1:C	f,E;a2:
A E,r0+24(FP)
Y(X)
a3:
C	E,m+0(FP)
A	J,76a;T	J,H,L;A	L,72a;K$1,L,H;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18826(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;A	40(G),M;N	M,a6;N	E,a4;C	f,E;R	a2;a4:A	72a,H;U	H,a5;A	E,68a;C	L,80a;A	76a,J;C	H,F;C	E,H;C	G,E;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	68a,E;A	72a,H;C	80a,L;a5:K	H,E,H;D	H,H;k	f,(L)(H);R	a2;a6:C	f,E
A E,r0+24(FP)
Y(X)
a7:T$1,J,J;K$1,H,H;a8:D	H,V;Z(L)(V),V;U	V,a9;P$1,J;j	a7;K	M,Q,H;C	M,J;R	a3;a9:C	M,J;R	a3

TEXT ·Fn1887(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),M;A	96(E),Q;T	Q,M,Q;P$65536,Q;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
C	32(E),Q;T$32,M,M;A	M,80(E);C	·_consts+64(SB),M;A(Q)(M),M;U	M,a2;K$12,H,M;D	M,M;A(Q)(M),M;K$128,M,M;D	M,M;A(Q)(M),M;N	M,a1;C$9729228,F;R	a3;a1:K$24,M,G;C	J,F;C$1236,L;C	H,J;C	M,H;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn1866(SB)
C	m+0(FP),M
A	40(M),Q;N	Q,a4;R	a6;a2:C$9774929,F;a3:t	·_consts+72(SB),(G,L);A(Q)(L),L;t	56(E),(M,V);A(Q)(G),G;r	V,L;AF	a8;K	L<<4,M,L;t(L),(L,z);C	Ty8(SB),M;r	M,L;j	a7
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),L;C	G,H;C	F,J;C	f,F;O(L)
C	m+0(FP),E
A	40(E),G;N	G,a4
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:
Y(X)
a5:C	F,M;a6:A	80(M),E;K$32,E,E;A	E,80(M)
Y(X)
a7:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn18936(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a0;C	32(E),L;T$16,H,M;R	a2;a0:
Y(X)
a1:C	Q,M;a2:K$20,M,Q;K$16,M,V;D	V,V;A(L)(V),V;N	V,a1
C	E,m+0(FP)
A	H,l0+8(FP)
D	Q,Q;A(L)(Q),Q;P$127,Q;j	a3;A	M,68a;K$24,M,Q;D	Q,Q;A(L)(Q),H;K$28,M,M;D	M,M;A(L)(M),J;C$9124641,F;C$254,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn18836(SB)
C	m+0(FP),E
A	40(E),L;N	L,a5;C	32(E),L
A	l0+8(FP),H
A	68a,M;a3:K$32,M,G;D	G,G;A(L)(G),J;T$1,J,G;AH$3,G;AS	a4;C E,8a;S(H,J),16a;O ·gcasmFwdFn18832(SB)
C	m+0(FP),E
A	40(E),F;N	F,a5
A	l0+8(FP),H
a4:C$9124641,J;C$257,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;U	G,a0;a5:
Y(X)

TEXT ·Fn19100(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$4,H,F;D	F,F;A(J)(F),F;N	F,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9127908,H;C$120,J;C$9113688,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$39,H;C$108,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a0:A	F,68a;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn19065(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;P$365,E;w	a1;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9127908,H;C$124,J;C$9113688,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$39,H;C$104,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(J),F;A	68a,G;K$4,G,G;D	G,G;A(F)(G),H;C	J,E;C$24337348,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17061(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:
A E,r0+16(FP)
Y(X)

TEXT ·Fn1923(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$40,H,F;D	F,F;A(J)(F),G;N	G,a0
C	E,m+0(FP)
A	H,l0+8(FP)
K$32,H,F;D	F,F;C(J)(F),F;r$0,F;AR	a1;K$8,H,G;D	G,G;K$16,H,L;D	L,L;C(J)(G),G;C	G,48a;C(J)(L),L;R	a4;a0:T$1,G,E;A	E,(J)(F)
Y(X)
a1:D	H,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2
Y(X)
a2:
Y(X)
a3:T$1,F,F;C	64a,M;K$1,M,L
A	l0+8(FP),H
C	48a,G;a4:C	L,64a;C	F,56a;D	H,F;A(J)(F),J;C$4294967295,F;K	F,G,F;u	F,L,F;K	F<<4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),J;C	56a,F;r$1,F;j	a3
A	l0+8(FP),H
R	a1

TEXT ·Fn19279(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C E,8a;A H,16a;O ·gcasmFwdFn18732(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;U	E,a4;A	E,100a;C$1,H;C	E,F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a5;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn19275(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;U	E,a4;A	E,92a;C	F,E;C$2,H;A	100a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a1;C	F,E;C	f,H;A	100a,J;C$11858,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18825(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a0;C	f,E;R	a5;a0:C	G,F;a1:C	F,E;A	100a,H;A	92a,J;C$65536,F;C$420,G;C E,8a;S(H,J),16a;A F,24a;C G,32a;O ·gcasmFwdFn19281(SB);A 40a,E
C	m+0(FP),L
A	40(L),M;N	M,a3;A	E,96a;C$1,H;A	100a,J;C	E,F;C	L,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn19022(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;U	E,a2;A	96a,E;R	a5;a2:C	G,E;A	96a,H;C E,8a;A H,16a;O ·gcasmFwdFn19264(SB)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	f,E;a5:
A E,r0+16(FP)
Y(X)

TEXT ·Fn19283(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C E,8a;A H,16a;O ·gcasmFwdFn18732(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;U	E,a4;A	E,100a;C$2,H;C	E,F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a5;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn19275(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;U	E,a4;A	E,92a;C	F,E;C$1,H;A	100a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19019(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a1;C	F,E;C	f,H;A	100a,J;C$11858,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18825(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a0;C	f,E;R	a5;a0:C	G,F;a1:C	F,E;A	100a,H;A	92a,J;C$65536,F;C$420,G;C E,8a;S(H,J),16a;A F,24a;C G,32a;O ·gcasmFwdFn19281(SB);A 40a,E
C	m+0(FP),L
A	40(L),M;N	M,a3;A	E,96a;C$2,H;A	100a,J;C	E,F;C	L,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn19022(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;U	E,a2;A	96a,E;R	a5;a2:C	G,E;A	96a,H;C E,8a;A H,16a;O ·gcasmFwdFn19264(SB)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	f,E;a5:
A E,r0+16(FP)
Y(X)

TEXT ·Fn19306(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;C$24342612,H;C E,8a;A H,16a;O ·gcasmFwdFn17099(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;N	E,a0;C	E,H;R	a6;a0:A	E,68a
A	l2+16(FP),F
P$20,F;w	a2;C	J,E;C$2,H;C E,8a;A H,16a;O ·gcasmFwdFn17054(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;C	32(J),F;A	68a,H;K$8,H,G;D	G,G;A	E,(F)(G);U	E,a6;C	E,H;C	J,E
A	l2+16(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn17000(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a1;A	68a,H;C	F,J;R	a6;a1:A	68a,E;C	F,J;a2:C	E,H;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn17147(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a3;A	68a,H;C	F,J;R	a6;a3:A	68a,G;K$4,G,H
A	l1+12(FP),G
P$0,G
A	l0+8(FP),L
AB	NE,G,L,J;A	J,64a;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17150(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a4;A	68a,H;C	F,J;R	a6;a4:A	68a,G;K$16,G,H;C	F,E;A	64a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17147(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;U	E,a5;A	68a,E;R	a9;a5:A	68a,H;C	F,J;a6:C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn19337(SB)
C	m+0(FP),J
A	40(J),J;U	J,a8;a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:C	f,E;a9:
A E,r0+24(FP)
Y(X)

TEXT ·Fn19372(SB),$64-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$16,H,M;D	M,M;A(L)(M),Q;AI	J,Q,V;N	V,a0;C	f,E;R	a5;a0:K$20,H,V;D	V,V;A(L)(V),d;AI	F,d,d;N	d,a1;C	f,E;R	a5;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C	V,48a;U	J,a2
A	J,l1+12(FP)
C	M,40a;C	Q,H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a6;C	32(E),L;C	40a,J
A	l1+12(FP),F
A	F,(L)(J)
A	l0+8(FP),H
A	l2+16(FP),F
A	l3+20(FP),G
C	48a,V;a2:U	F,a3;A(L)(V),H;C E,8a;A H,16a;O ·gcasmFwdFn17307(SB)
C	m+0(FP),E
A	40(E),J;N	J,a6;C	32(E),L;C	48a,J
A	l2+16(FP),F
A	F,(L)(J)
A	l0+8(FP),H
A	l3+20(FP),G
a3:U	G,a4;K$24,H,J;D	J,J;C	J,48a;A(L)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn17305(SB)
C	m+0(FP),J
A	40(J),F;N	F,a6;C	32(J),L;C	48a,H
A	l3+20(FP),J
A	J,(L)(H);K$16,J,H;D	H,H;A(L)(H),J;AI$4,J,J;A	J,(L)(H)
A	l0+8(FP),H
a4:K$112,H,H;D	H,H;A(L)(H),J;K$1,J,J;A	J,(L)(H);C$1,E;a5:
A E,r0+24(FP)
Y(X)
a6:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn19422(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;T$672,H,J;P$1,J;AV	a1;P$672,H;j	a0;C$24343696,H;R	a6;a0:P$673,H;j	a3;C$24343704,H;R	a6;a1:P$674,H;j	a2;C$24343712,H;R	a6;a2:P$675,H;j	a3;C$24343688,H;R	a6;a3:P$1094,H;j	a4;C$24343720,H;R	a6;a4:P$1095,H;j	a5;C$24343728,H;R	a6;a5:P$64,H;j	a7;C$24343680,H;a6:C	32(E),J;K$4,H,H;D	H,H;A(J)(H),H;R	a8;a7:C	f,H;a8:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn19449(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;N	H,a0;C	f,V;R	a5;a0:C	32(E),G;D	H,L;A(G)(L),M;N	M,a1;C	f,V;R	a5;a1:K$4,H,Q;D	Q,Q;A(G)(Q),Q;D	Q,V;A(G)(V),V;P$1,M;w	a3;T$1,M,M;Ac$2,M,F;U	F,a2
A	H,l0+8(FP)
C	G,80a;C	L,72a;A	V,68a;K$4,Q,J;C	Q,H;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l0+8(FP),H
C	80a,G;C	72a,L;A	68a,V;a2:A(G)(L),J;T$1,J,F;P$3,J;AD	LT,J;R	a4;a3:C	f,F;C$1,J;a4:A	F,(G)(L);K$8,H,H;D	H,H;A(G)(H),F;P$0,F;AD	NE,F;AI	F,J,J;A	J,(G)(H);a5:C	V,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn19462(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$36,H,G;D	G,G;A(F)(G),L;U	L,a1;D	L,J;A(F)(J),J;U	J,a0;C	f,E;R	a3;a0:C	G,48a;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn19439(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F;C	48a,G;A	f,(F)(G)
A	l0+8(FP),H
a1:K$4,H,G;D	G,G;A(F)(G),L;U	L,a2;K$8,H,L;D	L,L;D	H,M;A(F)(M),M;K$84,M,M;D	M,M;A(F)(M),M;t	56(E),(Q,V);A(F)(L),F;r	V,M;AF	a8;K	M<<4,Q,L;t(L),(L,z);C	Ty0(SB),M;r	M,L;j	a7;C	G,48a;C(z),J;C	F,H;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),F;C	48a,G;A(F)(G),G;N	G,a3;C	J,E
A	l0+8(FP),H
a2:K$8,H,G;D	G,G;D	H,L;A(F)(L),L;K$28,L,L;D	L,L;A(F)(L),L;t	56(E),(M,Q);A(F)(G),H;r	Q,L;AF	a6;K	L<<4,M,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),J
A	40(J),J;N	J,a4;a3:P$0,E;AD	NE,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);AT$0

TEXT ·Fn19489(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
k(E),AN;C	J,H;C$1,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn19490(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;U	E,a7;A	E,76a;C	32(L),F
A	l0+8(FP),G
K$4,G,G;D	G,G;A(F)(G),M;N	M,a1;C	G,80a;C	L,E;C E,8a;O ·gcasmFwdFn19435(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),F;U	E,a0;K$24,E,G;D	G,G;C$11942,L;A	L,(F)(G);a0:C	80a,G;A	E,(F)(G);U	E,a2;A	76a,E;C	H,L;a1:K$28,E,M;D	M,M;A	f,(F)(M);K$24,E,M;D	M,M
A	l5+28(FP),Q
A	Q,(F)(M);K$20,E,M;D	M,M
A	l4+24(FP),Q
A	Q,(F)(M);A(F)(G),H;C	E,J;C	L,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn19448(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a4;P$0,E;AV	a6;T$1,E,J;R	a3;a2:C	H,F;C$-1,J;a3:A	J,72a;C	F,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn19487(SB)
C	m+0(FP),J
A	40(J),J;U	J,a5;a4:C	f,E
A E,r0+32(FP)
Y(X)
a5:A	72a,E;a6:
A E,r0+32(FP)
Y(X)
a7:C$-1,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn19491(SB),$96-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
k(E),AN;C	J,H;C$2,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn19490(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;U	E,a7;A	E,76a;C	32(L),F
A	l0+8(FP),G
K$4,G,G;D	G,G;A(F)(G),M;N	M,a1;C	G,80a;C	L,E;C E,8a;O ·gcasmFwdFn19435(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),F;U	E,a0;K$24,E,G;D	G,G;C$11942,L;A	L,(F)(G);a0:C	80a,G;A	E,(F)(G);U	E,a2;A	76a,E;C	H,L;a1:K$28,E,M;D	M,M
A	l6+32(FP),Q
A	Q,(F)(M);K$24,E,M;D	M,M
A	l5+28(FP),Q
A	Q,(F)(M);K$20,E,M;D	M,M
A	l4+24(FP),Q
A	Q,(F)(M);A(F)(G),H;C	E,J;C	L,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn19448(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a4;P$0,E;AV	a6;T$1,E,J;R	a3;a2:C	H,F;C$-1,J;a3:A	J,72a;C	F,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn19487(SB)
C	m+0(FP),J
A	40(J),J;U	J,a5;a4:C	f,E
A E,r0+40(FP)
Y(X)
a5:A	72a,E;a6:
A E,r0+40(FP)
Y(X)
a7:C$-1,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn19503(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;P$2,J;w	a0;C	f,E;R	a6;a0:
C	E,m+0(FP)
C	32(E),L;K$12,H,M;D	M,M;A(L)(M),H;P$3,G;j	a5;A	H,72a;C E,8a;O ·gcasmFwdFn37763(SB)
C	m+0(FP),E
C$9229000,H;C$61,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37989(SB);A 24a,E;C$9229000,H;P	H,E;w	a4
C	m+0(FP),G
C	32(G),L;C	·_consts+880(SB),M;K	E,M,M;T	H,M,M;D	M,M;Z(L)(M),M;T	H,E,F;N	M,a3;C	·_consts+888(SB),M;A(L)(M),M;U	M,a2;D	M,Q;A(L)(Q),L;U	L,a1;A	E,68a;A	F,84a;K$4,M,M;R	ab;a1:C	f,E;R	a8;a2:C	f,E;R	a8;a3:C	f,E;R	a8;a4:C	f,E;R	a8;a5:C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn19504(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a7;a6:
A E,r0+32(FP)
Y(X)
a7:C	f,E
A E,r0+32(FP)
Y(X)
a8:P$0,E;C$8533930,G;AB	EQ,G,E,J
C	m+0(FP),E
A	72a,H;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn19504(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;U	E,a9;C$1,E;R	a6;a9:C	G,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a7;C$9124096,H;C$99,J;C$8785628,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a7;C$11,H;C$103,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a7;C	f,E
A E,r0+32(FP)
Y(X)
aa:K$4,M,M;A	84a,F;ab:A	L,80a;A	M,76a;C	G,E;C$9229000,H;C	L,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn38000(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;N	E,ac;A	80a,M;A	68a,Q;K	Q,M,M;C$9229000,V;T	V,M,V;D	V,V;Z(L)(V),V;P$61,V;j	ad;R	ae;ac:A	68a,Q;ad:A	76a,M;D	M,V;A(L)(V),L;N	L,aa;R	af;ae:C$9228999,L;T	L,M,E;R	a8;af:C	f,E;R	a8

TEXT ·Fn19531(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);K$24,H,F;D	F,F;A(G)(F),F;U	F,a1;K$20,H,L;D	L,L;A(G)(L),L;U	L,a1;K$4,L,L;D	L,L;A(G)(L),G;U	G,a1;t	56(E),(L,M);r	M,G;AF	a6;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),H;r	H,G;j	a5;C(z),G;C	F,H;O(G)
C	m+0(FP),F
A	40(F),G;U	G,a4;R	a2;a1:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9130474,H;C$483,J;C$8722630,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$34,H;C$148,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),M;U	M,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	L,F;C	f,E;a4:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
a5:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn19560(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
N	F,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9134846,H;C$48,J;C$9280791,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3;C$34,H;C$107,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	F,l2+16(FP)
C$22,H;C E,8a;A H,16a;O ·gcasmFwdFn17054(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;N	E,a1;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9134846,H;C$52,J;C$9280791,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3;C$34,H;C$524301,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;C	f,E
A E,r0+24(FP)
Y(X)
a1:A	E,68a;C	J,E
A	l2+16(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	68a,H
A	l2+16(FP),J
C	E,F
C	m+0(FP),E
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17049(SB);A 32a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;U	E,a2;A	68a,E;R	a5;a2:C	J,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn17052(SB)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:C	f,E;a5:
A E,r0+24(FP)
Y(X)

TEXT ·Fn19717(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;T$16,F,G;C	32(E),L;A	G,80(E);N	H,a0;C$24,H;R	a5;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	F,76a;K$20,J,J;D	J,J;A(L)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn19065(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;A	76a,G;T$4,G,F;C	E,H;C	J,E;C	f,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn19074(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a1;C	G,E;A	76a,F;C$76,H;R	a5;a1:C	32(G),J;A	76a,F;T$4,F,F;D	F,F;C	F,80a;A(J)(F),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn19057(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3
A	l0+8(FP),H
C	E,F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18588(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;U	E,a2;C	F,E;A	76a,F;C	f,H;R	a5;a2:C	F,E
A	l0+8(FP),H
C$9328761,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18588(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(F),H;C	80a,J;A(H)(J),H;P$912,H;C$77,H;AB	NE,H,f,J;P$0,E;AB	NE,J,H,H;C	F,E;A	76a,F;a5:A	F,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn19733(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;U	F,a5;C	32(E),H;K$132,J,F;D	F,F;A(H)(F),F;AL$1,F,a0;K$136,J,G;D	G,G;Z(H)(G),G;AL$2,G,a1;a0:AP$0,F,a4;C$8256,G;u	G,F,L;P	G,L;C$3,G;C$4,L;AB	EQ,G,L,G;w	a2;AP$1,F,a2;AL$3,F,a1;K$144,J,J;D	J,J;Z(H)(J),H;AY$7,H;j	a3;a1:C	f,G;a2:C	G,E
A E,r0+24(FP)
Y(X)
a3:C$5,E
A E,r0+24(FP)
Y(X)
a4:y$4,F,$1,E
A E,r0+24(FP)
Y(X)
a5:C$1,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn19753(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),J;A	J,64a;T$16,J,J;A	J,80(E);C$4,H;C E,8a;A H,16a;O ·gcasmFwdFn17054(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a0;C	J,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9132669,H;C$40,J;C$9279310,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$34,H;C$524301,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),M;N	M,a2;C	L,F;A	64a,G;C	f,H;R	a4;a0:A	E,68a;A	64a,F;T$4,F,F;C	J,E
A	l2+16(FP),H
C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18849(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),J;A	68a,H;K$8,H,G;D	G,G;A	E,(J)(G);U	E,a1;A	64a,G;T$4,G,L;D	L,L;A(J)(L),L;D	H,M;A	L,(J)(M);R	a4;a1:C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn17052(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C	J,F;A	64a,G;C	f,H;a4:A	G,80(F);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn19778(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	J,a2;C	32(E),G;D	J,L;A(G)(L),G;U	G,a2
A	J,l1+12(FP)
C	L,72a;K$1,G,H;C$9134697,J;C$39,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18826(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;U	E,a1;C	32(G),L;C	72a,M;A(L)(M),F;U	F,a0;A	E,68a;C	L,80a;A	F,64a
A	l1+12(FP),M
K$8,M,M;D	M,M;A(L)(M),J;C	E,H;C	G,E;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	68a,E;A	64a,F;C	80a,L;a0:K	F,E,H;D	H,H;k	f,(L)(H)
A E,r0+16(FP)
Y(X)
a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a3;C$9134697,H;C$36,J;C$9280751,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3;C$34,H;C$786690,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn1978(SB),$80-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	H,M;A(L)(M),H;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1956(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;AH$1,E;j	a0;C	32(G),L
A	l2+16(FP),E
U	E,a1;D	E,H;A(L)(H),H;K$4,E,J;D	J,J;A(L)(J),J;K$8,E,E;D	E,E;A(L)(E),E
A	l3+20(FP),F
K$8,F,G;D	G,G;A	E,(L)(G);K$4,F,G;D	G,G;A	J,(L)(G);D	F,J;A	H,(L)(J);AY$65280,E;w	a0;D	H,E;A(L)(E),H;K$1,H,H;A	H,(L)(E);a0:
Y(X)
a1:C	·_consts+88(SB),M;A(L)(M),H;C	G,E;C$9001928,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1920(SB)
C	m+0(FP),G
A	40(G),L;U	L,a3;a2:
Y(X)
a3:C	32(G),E
A	l3+20(FP),H
K$8,H,H;D	H,H;C$1,J;A	J,(E)(H)
Y(X)

TEXT ·Fn19833(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C E,8a;A H,16a;O ·gcasmFwdFn19434(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a0;U	E,a1;C	32(J),F;D	E,G;A(F)(G),L;P$0,L;AR	a2;C	f,H;R	a4;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:
A E,r0+16(FP)
Y(X)
a3:C	L,H;a4:AL$31,H,a5;C	f,L;R	a7;a5:A(F)(G),L;P	L,H;Ar	a6;C	f,L;R	a7;a6:K$4,E,L;D	L,L;A(F)(L),L;K	H<<2,L,L;D	L,L;A(F)(L),L;a7:K$112,L,L;D	L,L;A(F)(L),M;K$1,M,Q;A	Q,(F)(L);P$0,M;AR	a8;K$1,H,L;A(F)(G),M;P	L,M;AV	a3;R	a2;a8:U	H,a9;A	E,60a;C	G,64a;K$1,H,L;R	ab;a9:C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn19439(SB)
C	m+0(FP),J
A	40(J),J;N	J,a0;R	a1;aa:C	32(E),F;A	60a,E;C	64a,G;C	J,L
C	m+0(FP),J
ab:A	L,56a;T$2,L,M;AL$31,M,ac;C	f,F;R	ae;ac:A(F)(G),Q;P	M,Q;AV	ad;C	f,F;R	ae;ad:K$4,E,Q;D	Q,Q;A(F)(Q),Q;K	M<<2,Q,M;D	M,M;A(F)(M),F;ae:C	J,E;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn20024(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;A	56a,J;T$1,J,J;P$1,J;AV	aa;A	60a,E
C	m+0(FP),J
R	a9

TEXT ·Fn19944(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),M;A	80(E),Q;A	Q,100a;T$96,Q,V;A	V,80(E);T$88,Q,V;D	V,V;A	H,(M)(V);C	·_consts+896(SB),V;A(M)(V),H;U	H,a0;C E,8a;A H,16a;O ·gcasmFwdFn19455(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),F;C	·_consts+896(SB),G;A(F)(G),H;A	100a,F;T$88,F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn19446(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;AL$31,E,a2;C	F,E;A	100a,Q;a0:T$88,Q,H;C$24361648,J;C$6,F;C$88,G;C$12261,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn19067(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;U	Q,a6;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(F),H;C	·_consts+896(SB),J;A(H)(J),J;N	J,a3;C	f,H;R	a5;a3:D	J,G;A(H)(G),G;P	G,E;Ar	a4;C	f,H;R	a5;a4:K$4,J,J;D	J,J;A(H)(J),J;K	E<<2,J,J;D	J,J;A(H)(J),H;a5:C	F,M;C	H,E;a6:A	100a,H;A	H,80(M)
A E,r0+16(FP)
Y(X)

TEXT ·Fn1999(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$1,H;C$4,J;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;A	E,72a;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),G;D	E,L;A	G,(J)(L);K$24,G,G;D	G,G;A(J)(G),L;K$1,L,L;A	L,(J)(G);C	·_consts+96(SB),G;A(J)(G),G;K$24,G,L;D	L,L;A(J)(L),L;K$16,G,G;D	G,G;A(J)(G),J;An	J,J;y$30,J,$1,J;T	J,L,J;Ac$4,J,J;K$56,J,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a0;A	E,76a;C	32(J),F;D	E,G;C	G,80a;C	f,(F)(G);K$8,E,H;A	H,68a;C	·_consts+96(SB),G;A(F)(G),F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;U	G,a1;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(F),H;C	80a,J;A	72a,F;A	F,(H)(J);A	76a,J;K$28,J,J;D	J,J;C$27974840,F;A	F,(H)(J);A	68a,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn20095(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$16,H;C$9133227,J;C$139,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a8;U	E,a9;C	32(G),L
A	l0+8(FP),M
D	M,Q;C(L)(Q),Q;D	E,V;C	Q,(L)(V);K$8,E,Q;D	Q,Q;C	f,(L)(Q);K$4,E,Q;D	Q,Q;A(L)(Q),V;U	V,a0;K$28,V,V;D	V,V;A(L)(V),d;K$1,d,W;A	W,(L)(V);P$0,d;AR	a6;a0:A	E,68a;K$12,M,J;D	J,J;K$8,E,F;A	F,64a;A(L)(J),H;N	H,a1;C	f,H;R	a2;a1:C	Q,80a;C	J,72a;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn17989(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;U	E,a3;C	72a,G;A(F)(G),G;A	68a,E
A	l0+8(FP),M
C	80a,Q;C	F,L;C	G,H;A	64a,F;C	J,G;a2:K$8,M,J;K$12,E,M;D	M,M;A	H,(L)(M);D	J,J;A(L)(J),J;D	F,M;A	J,(L)(M);C$1,H;R	a4;a3:A	68a,E;C	J,G;C	80a,Q;C	f,H;C	F,L;A	64a,F;a4:N	H,a5;A(L)(Q),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn17726(SB)
C	m+0(FP),E
A	40(E),J;N	J,a8;A	64a,H;C E,8a;A H,16a;O ·gcasmFwdFn20067(SB)
C	m+0(FP),E
A	40(E),J;N	J,a8;A	68a,E
C	m+0(FP),G
C$131,H;R	a7;a5:
A E,r0+16(FP)
Y(X)
a6:C$147,H;a7:C$9133227,J;C	H,F;C	E,H;C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;U	G,a9;a8:C	f,E
A E,r0+16(FP)
Y(X)
a9:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn2016(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$1,H;C$4,J;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;A	E,72a;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),G;D	E,L;A	G,(J)(L);K$24,G,G;D	G,G;A(J)(G),L;K$1,L,L;A	L,(J)(G);C	·_consts+104(SB),G;A(J)(G),G;K$24,G,L;D	L,L;A(J)(L),L;K$16,G,G;D	G,G;A(J)(G),J;An	J,J;y$30,J,$1,J;T	J,L,J;Ac$4,J,J;K$56,J,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a0;A	E,76a;C	32(J),F;D	E,G;C	G,80a;C	f,(F)(G);K$8,E,H;A	H,68a;C	·_consts+104(SB),G;A(F)(G),F;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;U	G,a1;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(F),H;C	80a,J;A	72a,F;A	F,(H)(J);A	76a,J;K$28,J,J;D	J,J;C$27974736,F;A	F,(H)(J);A	68a,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn20402(SB),$112-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),Q;A	96(E),V;T	V,Q,V;P$65536,V;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	G,l3+20(FP)
A	M,l5+28(FP)
T$32,Q,Q;A	Q,80(E);C	f,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn20534(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),V;N	V,a4;A	E,100a
A	l3+20(FP),H
U	H,a1;N	E,a2;a1:N	E,a3;C	f,H;R	a6;a2:C	32(Q),F
A	l0+8(FP),H
K$112,H,G;D	G,G;A(F)(G),G;K$16,G,G;D	G,G;A(F)(G),F;t	56(Q),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a7;C(z),J;C	Q,E;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F
A	l0+8(FP),H
K$696,H,G;D	G,G;C$1,L;A	L,(F)(G);C	E,Q;a3:C	Q,E
A	l0+8(FP),H
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn20403(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+32(FP)
Y(X)
a5:P$0,E;A	100a,H;AB	NE,H,f,H;C	F,Q;a6:A	80(Q),J;K$32,J,J;A	J,80(Q);C	H,E
A E,r0+32(FP)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn20404(SB),$112-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),Q;A	96(E),V;T	V,Q,V;P$65536,V;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	G,l3+20(FP)
A	M,l5+28(FP)
T$32,Q,Q;A	Q,80(E);C	f,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn20537(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),V;N	V,a4;A	E,100a
A	l3+20(FP),H
U	H,a1;N	E,a2;a1:N	E,a3;C	f,H;R	a6;a2:C	32(Q),F
A	l0+8(FP),H
K$112,H,G;D	G,G;A(F)(G),G;K$16,G,G;D	G,G;A(F)(G),F;t	56(Q),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a7;C(z),J;C	Q,E;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F
A	l0+8(FP),H
K$696,H,G;D	G,G;C$1,L;A	L,(F)(G);C	E,Q;a3:C	Q,E
A	l0+8(FP),H
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn20403(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+32(FP)
Y(X)
a5:P$0,E;A	100a,H;AB	NE,H,f,H;C	F,Q;a6:A	80(Q),J;K$32,J,J;A	J,80(Q);C	H,E
A E,r0+32(FP)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn20661(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;T$12,G,L;D	L,L;P$15,H;AD	LO,M;A	M,(F)(L);AF	a0;C$13109,L;AW	H,L,L;y$16,L,$16,L;NEG	L,L;K	L<<2,L,L;K	L,H,H;C$2,L;T	H,L,L;C$8380420,M;T	M,H,M;u	L,M,M;A	M,Q;Al$31,M,$1,M;T$8,G,V;D	V,V;A	M,(F)(V);An	Q->31,M;T$4,G,G;D	G,G;A	M,(F)(G);D	J,J;u	L,M,G;C$8380419,L;T	H,L,H;u	Q->31,H,H;AI	H,G,H;A	H,(F)(J);C$1,E
A E,r0+16(FP)
Y(X)
a0:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn2077(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;A	80(E),M;A	M,68a;T$16,M,F;A	F,80(E);K$28,H,Q;D	Q,Q;A(L)(Q),Q;U	Q,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
D	F,G;T$4,M,V;A	V,(L)(G);T$12,M,G;D	G,G;T$8,M,M;A	M,(L)(G);C	Q,H;C$8635180,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;w	a3;C	32(G),L
A	l0+8(FP),M
K$16,M,M;D	M,M;A(L)(M),M;T$8,M,M;D	M,M;A(L)(M),H;A	68a,M;T$4,M,Q;D	Q,Q;A(L)(Q),J;T$8,M,M;D	M,M;A(L)(M),F;C	G,E
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn1930(SB)
C	m+0(FP),L
A	40(L),M;N	M,a1;C	L,G;R	a3;a0:K$16,H,M;D	M,M;A(L)(M),M;T$8,M,M;D	M,M;A(L)(M),H;C	f,F;C	J,G;C	f,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn1930(SB)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:
Y(X)
a2:C	L,G;a3:A	68a,E;A	E,80(G)
Y(X)

TEXT ·Fn20917(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),F;A	80(E),M;A	M,76a;T$16,M,M;A	M,80(E);K$20,L,L;D	L,L;A(F)(L),J;C	G,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a0;C	f,H;R	a9;a0:C	32(F),G;A	76a,L;T$4,L,L;D	L,L;C	L,80a;C$64,M;A	M,(G)(L);C	F,E
A	l3+20(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17992(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;N	E,a1;C	G,F;C	f,H;R	a9;a1:C	32(G),L
A	l3+20(FP),E
N	E,a2;C	f,M;R	a3;a2:D	E,M;A(L)(M),M;a3:N	M,a4;C	f,L;R	a5;a4:K$12,M,M;D	M,M;A(L)(M),L;y$1,L,$1,L;a5:U	L,a6;C	E,H
A	l0+8(FP),J
C$64,F;C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17995(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;P$0,E;AD	NE,H;C	G,F;R	a9;a6:A	76a,L;T$4,L,F;C	E,H
A	l0+8(FP),J
C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17994(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a8;a7:C	f,E
A E,r0+32(FP)
Y(X)
a8:C	32(G),H;C	80a,J;A(H)(J),H;P$0,E;AD	NE,J;P$64,H;AD	EQ,H;u	H,J,H;C	G,F;a9:A	76a,J;A	J,80(F);C	H,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn20929(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),F;A	80(E),M;A	M,76a;T$16,M,M;A	M,80(E);K$12,L,L;D	L,L;A(F)(L),J;C	G,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn17991(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a0;C	f,H;R	a9;a0:C	32(F),G;A	76a,L;T$4,L,L;D	L,L;C	L,80a
A	l1+12(FP),M
A	M,(G)(L);C	F,E
A	l3+20(FP),H
A	l2+16(FP),J
C$33,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17992(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;N	E,a1;C	G,F;C	f,H;R	a9;a1:C	32(G),L
A	l3+20(FP),E
N	E,a2;C	f,M;R	a3;a2:D	E,M;A(L)(M),M;a3:N	M,a4;C	f,L;R	a5;a4:K$12,M,M;D	M,M;A(L)(M),L;y$1,L,$1,L;a5:U	L,a6;C	E,H
A	l0+8(FP),J
A	l1+12(FP),F
C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17995(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;P$0,E;AD	NE,H;C	G,F;R	a9;a6:A	76a,L;T$4,L,F;C	E,H
A	l0+8(FP),J
C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17994(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a8;a7:C	f,E
A E,r0+32(FP)
Y(X)
a8:C	32(G),H;C	80a,J;A(H)(J),H;P$0,E;AD	NE,J
A	l1+12(FP),F
P	H,F;AD	EQ,H;u	H,J,H;C	G,F;a9:A	76a,J;A	J,80(F);C	H,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn21012(SB),$128-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),M;A	80(E),Q;A	Q,92a;T$16,Q,V;A	V,80(E);D	H,V;C	V,112a;A(M)(V),V;T$4,Q,d;D	d,d;C	d,104a;A	V,(M)(d);T$4,Q,H;C	f,F;C	f,G;C$1,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn20003(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;N	Q,a2;N	E,a0;C	f,E;R	a5;a0:C	32(M),J;D	E,F;A(J)(F),J;P$28,J;w	a1;C	E,H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	J,M;C	f,E;R	a5;a1:A	E,100a;C	E,H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn18584(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;A	E,96a;C	J,E;A	100a,H;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	96a,E;N	E,a4;C	J,M;C	f,E;R	a5;a4:C	32(J),H;C	104a,F;A(H)(F),F;C	112a,G;A	F,(H)(G);C	J,M;a5:A	92a,H;A	H,80(M)
A E,r0+24(FP)
Y(X)

TEXT ·Fn21013(SB),$128-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),M;A	80(E),Q;A	Q,92a;T$16,Q,V;A	V,80(E);D	H,V;C	V,112a;A(M)(V),V;T$4,Q,d;D	d,d;C	d,104a;A	V,(M)(d);T$4,Q,H;C	f,F;C	f,G;C$1,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn20003(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;N	Q,a2;N	E,a0;C	f,E;R	a5;a0:C	32(M),J;D	E,F;A(J)(F),J;P$920,J;w	a1;C	E,H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	J,M;C	f,E;R	a5;a1:A	E,100a;C	E,H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn18584(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;A	E,96a;C	J,E;A	100a,H;C E,8a;A H,16a;O ·gcasmFwdFn18570(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	96a,E;N	E,a4;C	J,M;C	f,E;R	a5;a4:C	32(J),H;C	104a,F;A(H)(F),F;C	112a,G;A	F,(H)(G);C	J,M;a5:A	92a,H;A	H,80(M)
A E,r0+24(FP)
Y(X)

TEXT ·Fn2114(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;A	80(E),M;A	M,68a;T$16,M,F;A	F,80(E);K$28,H,Q;D	Q,Q;A(L)(Q),Q;U	Q,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
D	F,G;T$4,M,V;A	V,(L)(G);T$12,M,G;D	G,G;T$8,M,M;A	M,(L)(G);C	Q,H;C$8635180,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;w	a3;C	32(G),L
A	l0+8(FP),M
K$16,M,M;D	M,M;A(L)(M),M;T$8,M,M;D	M,M;A(L)(M),H;A	68a,M;T$4,M,Q;D	Q,Q;A(L)(Q),J;T$8,M,M;D	M,M;A(L)(M),F;C	G,E
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn1966(SB)
C	m+0(FP),L
A	40(L),M;N	M,a1;C	L,G;R	a3;a0:K$16,H,M;D	M,M;A(L)(M),M;T$8,M,M;D	M,M;A(L)(M),H;C	f,F;C	J,G;C	f,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn1966(SB)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:
Y(X)
a2:C	L,G;a3:A	68a,E;A	E,80(G)
Y(X)

TEXT ·Fn21147(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;K$72,H,G;D	G,G;A(F)(G),H;N	H,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$518,J;C$8678887,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$221,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17002(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a1;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$522,J;C$8678887,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$160,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a1:A	E,68a;C	E,H
A	l1+12(FP),J
C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17111(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,64a;C	F,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn17055(SB)
C	m+0(FP),J
A	40(J),J;U	J,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	64a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn21152(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;K$68,H,G;D	G,G;A(F)(G),H;N	H,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$496,J;C$8678950,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$220,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17002(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a1;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$500,J;C$8678950,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$160,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a1:A	E,68a;C	E,H
A	l1+12(FP),J
C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17111(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,64a;C	F,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn17055(SB)
C	m+0(FP),J
A	40(J),J;U	J,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	64a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn21161(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;K$68,H,G;D	G,G;A(F)(G),H;N	H,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$634,J;C$8678910,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$221,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17002(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a1;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$638,J;C$8678910,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$160,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a1:A	E,68a;C	E,H
A	l1+12(FP),J
C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17111(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,64a;C	F,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn17055(SB)
C	m+0(FP),J
A	40(J),J;U	J,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	64a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn21166(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;K$64,H,G;D	G,G;A(F)(G),H;N	H,a0;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$612,J;C$8678992,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$220,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17002(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a1;C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a2;C$9118415,H;C$616,J;C$8678992,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C$57,H;C$160,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	f,E
A E,r0+24(FP)
Y(X)
a1:A	E,68a;C	E,H
A	l1+12(FP),J
C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17111(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,64a;C	F,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn17055(SB)
C	m+0(FP),J
A	40(J),J;U	J,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	64a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn2117(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);T$4,L,M;D	M,M;C	M,96a;A	f,(G)(M);T$8,L,M;D	M,M;C	M,88a;A	f,(G)(M);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,Q;A	Q,(G)(M);T$12,L,M;D	M,M;T$8,L,L;A	L,(G)(M);C$9511338,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;AH$1,E;w	a1;C	32(G),J
A	l0+8(FP),F
K$16,F,F;D	F,F;C	F,80a;A(J)(F),F;T$8,F,F;D	F,F;A(J)(F),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn1973(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),G;C	80a,L;A(G)(L),L;T$8,L,L;D	L,L;A(G)(L),H;C	88a,L;A(G)(L),J;C	96a,L;A(G)(L),F;C E,8a;A H,16a;C J,24a;A F,32a;O ·gcasmFwdFn1962(SB)
C	m+0(FP),G
A	40(G),L;U	L,a1;a0:
Y(X)
a1:A	76a,E;A	E,80(G)
Y(X)

TEXT ·Fn2146(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);T$4,L,M;D	M,M;C	M,96a;A	f,(G)(M);T$8,L,M;D	M,M;C	M,88a;A	f,(G)(M);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,Q;A	Q,(G)(M);T$12,L,M;D	M,M;T$8,L,L;A	L,(G)(M);C$8391203,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;AH$1,E;w	a1;C	32(G),J
A	l0+8(FP),F
K$16,F,F;D	F,F;C	F,80a;A(J)(F),F;T$8,F,F;D	F,F;A(J)(F),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn1973(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),G;C	80a,L;A(G)(L),L;T$8,L,L;D	L,L;A(G)(L),H;C	96a,L;A(G)(L),J;C	88a,L;A(G)(L),F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn1976(SB)
C	m+0(FP),G
A	40(G),L;U	L,a1;a0:
Y(X)
a1:A	76a,E;A	E,80(G)
Y(X)

TEXT ·Fn21466(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),F;A	80(E),G;A	G,68a;T$16,G,L;A	L,80(E);T$4,G,G;D	G,G;C	G,80a;A	f,(F)(G);C E,8a;S(H,J),16a;O ·gcasmFwdFn20062(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a0;C	f,H;R	a4;a0:A	E,76a;A	68a,G;T$4,G,J;C	E,H;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn17446(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,72a;AP$31,E,a1;C	32(F),G;C	80a,L;A(G)(L),H;K$4,H,L;D	L,L;A(G)(L),L
A	l2+16(FP),M
D	M,M;A	L,(G)(M);D	H,L;A(G)(L),L
A	l3+20(FP),M
D	M,M;A	L,(G)(M);C	F,E;C$9125633,J;C$99,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	E,F;a1:C	F,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn17198(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	72a,H;An	H,H;y$31,H,$1,H;C	J,F;a4:A	68a,J;A	J,80(F);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn2150(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);T$4,L,M;D	M,M;C	M,96a;A	f,(G)(M);T$8,L,M;D	M,M;C	M,88a;A	f,(G)(M);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,Q;A	Q,(G)(M);T$12,L,M;D	M,M;T$8,L,L;A	L,(G)(M);C$8391105,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;AH$1,E;w	a2;C	32(G),J
A	l0+8(FP),F
K$16,F,F;D	F,F;C	F,80a;A(J)(F),F;T$8,F,F;D	F,F;A(J)(F),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn1973(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),L;C	80a,M;A(L)(M),M;T$8,M,M;D	M,M;A(L)(M),H;C	96a,M;A(L)(M),J;C	88a,M;A(L)(M),F
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·Fn1978(SB)
C	m+0(FP),L
A	40(L),M;U	M,a1;a0:
Y(X)
a1:C	L,G;a2:A	76a,E;A	E,80(G)
Y(X)

TEXT ·Fn21655(SB),$112-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a0
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),J;D	H,F;C	F,96a;K$4,H,G;D	G,G;C	G,88a;A(J)(G),H;A(J)(F),J;A	J,68a;C E,8a;A H,16a;O ·gcasmFwdFn18459(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),J
A	l0+8(FP),F
K$8,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn18459(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),L
A	l0+8(FP),M
K$12,M,Q;D	Q,Q;C	Q,80a;A(L)(Q),H;K$16,M,M;D	M,M;A(L)(M),J;C$9130394,F;C$156,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
C	m+0(FP),E
A	40(E),L;N	L,a1;C	32(E),L
A	l0+8(FP),M
K$20,M,Q;D	Q,Q;C	Q,72a;A(L)(Q),H;K$24,M,M;D	M,M;A(L)(M),J;C$9130394,F;C$157,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
C	m+0(FP),E
A	40(E),L;N	L,a1;C	32(E),G;C	72a,L;C	f,(G)(L);C	80a,L;C	f,(G)(L);C	88a,L;C	f,(G)(L);C	96a,L;A	68a,M;A	M,(G)(L)
A	l0+8(FP),H
C$9130394,J;C$145,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;a0:
Y(X)
a1:
Y(X)

TEXT ·Fn21815(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	ab;a0:T$32,F,F;A	F,80(E);N	H,a1;C	f,F;R	a2;a1:K$4,H,F;D	F,F;A(L)(F),F;a2:
C	E,m+0(FP)
A	F,64a;C	F,H;C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17752(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;U	E,a7;A	E,68a;C	F,E;A	64a,H;C$1172,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn17634(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),G;A	68a,H;K$8,H,L;D	L,L;A	E,(G)(L);U	E,a4;D	H,L;A(G)(L),L;K$20,L,L;D	L,L;A(G)(L),G;U	G,a8;t	56(F),(L,M);r	M,G;AF	aa;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),L;r	L,G;j	a9;C(z),G;C	E,J;C	F,E;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a5;U	E,a3;A	68a,H;R	a8;a3:A	68a,H;a4:C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn17726(SB)
C	m+0(FP),J
A	40(J),F;U	F,a6;a5:C	f,E
A E,r0+16(FP)
Y(X)
a6:C	J,F;a7:C	f,H;a8:A	80(F),J;K$32,J,J;A	J,80(F);C	H,E
A E,r0+16(FP)
Y(X)
a9:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn21841(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;N	H,a0;C	f,L;R	a1;a0:C	32(E),L;K$4,H,M;D	M,M;A(L)(M),L;a1:
C	E,m+0(FP)
A	L,64a;C$24,H;C$9121762,J;C$520,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;U	E,a3;A	E,68a;C	32(G),F;K$12,E,L;D	L,L
A	l1+12(FP),M
A	M,(F)(L);K$8,E,L;D	L,L
A	l3+20(FP),M
A	M,(F)(L);D	E,L;A	64a,M;A	M,(F)(L);C	E,H
A	l2+16(FP),J
C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn21842(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a4;C	32(F),L;A	68a,M;K$16,M,Q;D	Q,Q;A(L)(Q),H;K$20,M,M;D	M,M;A(L)(M),J;C	F,E;C$9121762,F;C$863,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
C	m+0(FP),E
A	40(E),L;N	L,a2;C	32(E),G;A	68a,L;K$4,L,L;D	L,L;A(G)(L),H;C$9121762,J;C$864,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;A	68a,H;C$9121762,J;C$865,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;U	G,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:A	68a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn2190(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),J;K$28,H,F;D	F,F;A(J)(F),F;U	F,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
Y(X)
a0:K$16,H,F;D	F,F;C	F,80a;A(J)(F),J;T$80,J,H;C E,8a;A H,16a;O ·gcasmFwdFn1984(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F;C	80a,G;A(F)(G),G;T$80,G,G;D	G,G;A(F)(G),G;A	G,76a;K$8,G,L;D	L,L;A(F)(L),M;U	M,a1;C	L,80a;C	f,H;C	f,J;R	a4;a1:A	f,(F)(L);D	G,G;C	G,80a;A(F)(G),H;C$128,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11463(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),H;A	76a,J;K$4,J,J;D	J,J;C$8,F;A	F,(H)(J);C	80a,J;A	E,(H)(J)
Y(X)
a2:
Y(X)
a3:A	72a,M;K$16,M,H;C	G,J;A	76a,G;a4:A	H,72a;A	J,68a;D	G,J;A(F)(J),J;K	J,H,H;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F;A	68a,G;K$1,G,G;C	80a,L;A(F)(L),M;P	G,M;AS	a3;A	76a,G;R	a1

TEXT ·Fn21926(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;C$5,L;AY	L,J;w	a2
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C$84,H;C$9121808,J;C$733,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;U	E,a2;A	E,68a;C	32(G),F;K$12,E,L;D	L,L
A	l3+20(FP),M
A	M,(F)(L);K$8,E,L;D	L,L
A	l1+12(FP),M
A	M,(F)(L);D	E,L
A	l0+8(FP),M
A	M,(F)(L);C	E,H
A	l2+16(FP),J
C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn21927(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;N	E,a3;C	32(F),G;A	68a,L;K$80,L,M;D	M,M;A(G)(M),H;U	H,a0;C	F,E;C$64,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18832(SB)
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),G;C	E,F;A	68a,L;a0:K$4,L,L;D	L,L;A(G)(L),H;C	F,E;C$9121808,J;C$805,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;A	68a,H;C$9121808,J;C$806,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;U	G,a2;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	68a,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn21993(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;T$16,G,L;C	32(E),M;A	L,80(E);N	H,a0;C	f,L;R	a1;a0:K$4,H,L;D	L,L;A(M)(L),L;a1:
C	E,m+0(FP)
A	G,72a;A	L,76a;T$4,G,Q;D	Q,Q;C	Q,80a;A	f,(M)(Q);T$4,G,G;C	L,H;C	J,F;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn21973(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a2;C	f,J;R	a6;a2:C	32(G),J;C	80a,F;A(J)(F),J;N	J,a6;C	G,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn19368(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(J),H;C	80a,F;A	E,(H)(F);N	E,a5;C	J,G;C	f,J;R	a6;a5:K$88,E,G;D	G,G;A(H)(G),L;u$-61441,L,L;A	L,(H)(G);A(H)(F),G;K$88,G,G;D	G,G;A(H)(G),L;AI$4096,L,L;A	L,(H)(G);A(H)(F),H;C	J,G;C	H,J;a6:A	72a,H;A	H,80(G);C	J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn2205(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),L;T$16,L,M;C	32(E),Q;A	M,80(E);U	J,a1
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
A	L,76a;A	M,84a;K$20,J,H;A	H,80a;K$16,J,M;D	M,M;A(Q)(M),J;T$4,L,F;T$8,L,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13534(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a3;C	32(L),M;AH$1,E;j	a0;A	84a,G;D	G,Q;A	80a,V;A	V,(M)(Q);C	L,E;C	f,H;C$2,J;C$9571327,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;N	M,a3;C	L,E;A	76a,L;C$-1,H;R	a2;a0:A	76a,J;T$4,J,J;D	J,J;A(M)(J),H;C	L,E;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),Q;C	J,E
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
A	76a,L;a1:K	F,G,H;D	H,H;K$20,J,F;P$0,J;AB	NE,F,f,J;A	J,(Q)(H);C	f,H;a2:A	L,80(E);C	H,E
A E,r0+32(FP)
Y(X)
a3:C	f,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn22087(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,M;A	M,80(E);K$24,H,M;D	M,M;A(G)(M),M;U	M,a2;K$112,H,M;D	M,M;A(G)(M),Q;N	Q,a0;C	f,H;R	a5;a0:U	F,a1;D	F,V;A	Q,(G)(V);A(G)(M),Q;a1:U	Q,a4;K$48,H,G;C	J,H;C	G,J;C	Q,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
C	m+0(FP),E
A	68a,L;R	a4;a2:
A	F,l2+16(FP)
K$4,H,M;D	M,M;A(G)(M),H;T$4,L,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn18691(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a6;N	E,a3;C	G,E;A	68a,L;C	f,H;R	a5;a3:C	32(G),H;A	68a,J;T$4,J,F;D	F,F;A(H)(F),F
A	l2+16(FP),L
D	L,L;A	F,(H)(L);C	G,E;C	J,L;a4:C$1,H;a5:A	L,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a6:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn22145(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$144,H;C$9123900,J;C$649,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn18827(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;U	E,a1;C	32(G),H
A	l0+8(FP),J
K$140,J,F;D	F,F;A	E,(H)(F);K$24,E,F;D	F,F;C$1,G;A	G,(H)(F);K$92,J,F;D	F,F;C$2147483647,L;A	L,(H)(F);K$84,J,F;D	F,F;C$9223372034707292159,L;C	L,(H)(F);K$76,J,F;D	F,F;C$2147483647,L;C	L,(H)(F);K$68,J,F;D	F,F;C$65536,L;C	L,(H)(F);K$20,E,F;D	F,F;A(H)(F),F;U	F,a0;K$72,J,L;D	L,L;A	F,(H)(L);K$80,J,J;D	J,J;y$1,F,$31,F;A	F,(H)(J);a0:C	G,E
A E,r0+16(FP)
Y(X)
a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn22654(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;C E,8a;S(H,J),16a;O ·gcasmFwdFn20545(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;U	E,a0;C	32(F),L
A	l1+12(FP),E
U	E,a3;D	E,M;A(L)(M),M;U	M,a3;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	L,E;a2:A	E,64a;C	F,E;C$8412610,H;C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a4;A	64a,L;K$20,L,L;D	L,M;A(G)(M),M;N	M,a1;C	G,L;a3:C	f,E;R	a5;a4:C	G,L;A	64a,E;a5:U	E,aa
A	l0+8(FP),M
K$60,M,Q;D	Q,Q;A(L)(Q),Q;U	Q,a6;K$120,M,M;D	M,M;A(L)(M),H;K$8,E,M;D	M,M;A(L)(M),J;A	J,68a;C	F,E;C	Q,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn19278(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a7;P$0,E;AV	a9;C	L,F;a6:C	F,E;C E,8a;O ·gcasmFwdFn17928(SB)
C	m+0(FP),E
A	40(E),H;N	H,a7;C$9123446,H;C$144,J;C$8568746,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn17929(SB)
C	m+0(FP),E
A	40(E),G;N	G,a7;C$57,H;C$121,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;U	L,a8;a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	f,E
A E,r0+16(FP)
Y(X)
a9:C	32(L),H;C	·_consts+904(SB),J;A	68a,F;D	F,G;Z(H)(G),L;K	L,J,J;D	J,J;Z(H)(J),J;k	J,(H)(G);K$1,F,J;C	·_consts+904(SB),G;D	J,J;Z(H)(J),L;K	L,G,G;D	G,G;Z(H)(G),G;k	G,(H)(J);C	·_consts+904(SB),J;K$2,F,G;D	G,G;Z(H)(G),L;K	L,J,J;D	J,J;Z(H)(J),J;k	J,(H)(G);C	·_consts+904(SB),J;K$3,F,G;D	G,G;Z(H)(G),L;K	L,J,J;D	J,J;Z(H)(J),J;k	J,(H)(G);K$4,F,J;C	·_consts+904(SB),G;D	J,J;Z(H)(J),L;K	L,G,G;D	G,G;Z(H)(G),G;k	G,(H)(J);C	·_consts+904(SB),J;K$5,F,G;D	G,G;Z(H)(G),L;K	L,J,J;D	J,J;Z(H)(J),J;k	J,(H)(G);C	·_consts+904(SB),J;K$6,F,G;D	G,G;Z(H)(G),L;K	L,J,J;D	J,J;Z(H)(J),J;k	J,(H)(G);C	·_consts+904(SB),J;K$7,F,F;D	F,F;Z(H)(F),G;K	G,J,J;D	J,J;Z(H)(J),J;k	J,(H)(F);C$1,E
A E,r0+16(FP)
Y(X)
aa:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn22744(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;P$13,F;w	a0;C	f,E;R	a9;a0:
A	J,l1+12(FP)
C	32(E),G;K$12,J,L;D	L,L;Z(G)(L),L;K$11,J,M;D	M,M;Z(G)(M),Q;K$80,H,V;D	V,V;Z(G)(V),V;AI	Q<<8,L,L;AP$1,V,a2;P$16,L;AF	a1;C	f,E;R	a9;a1:T$16,L,L;u$65280,L,Q;y$8,Q,$24,Q;AI	L<<8,Q,Q;AG	Q,(G)(M);a2:
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,96a;K$668,H,M;D	M,M;A	L,(G)(M);K$576,H,G;A	G,80a;K$392,H,J;C	G,H;C$92,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l0+8(FP),G
K$596,G,L;D	L,L;C	96a,M;A(M)(L),Q;K$592,G,V;D	V,V;A(M)(V),d;K$104,d,W;A	W,(M)(V);K$664,G,V;D	V,V;C	V,88a;P	W,d;CSINC	LS,Q,Q,Q;A	Q,(M)(L);A(M)(V),L;U	L,a5;K	L,G,Q;K$13,L,d;C$13,W;AI	W,d,d;K$600,Q,H;P$64,d;Ad	a4;A	L,72a;C$64,M;T	L,M,F;U	F,a3
C	m+0(FP),E
A	l1+12(FP),J
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l0+8(FP),G
a3:K$600,G,J;A	J,64a
C	m+0(FP),E
A	80a,H;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn20622(SB)
A	l1+12(FP),G
A	72a,L;T	L,G,G;A	G,84a
C	m+0(FP),E
C	32(E),G;C	G,96a;A	64a,H;C	f,J;C$68,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);A	84a,G;K$64,G,J;A	72a,G;T$51,G,G;C	88a,V;C	G,E;C	96a,M
A	l0+8(FP),G
R	a6;a4:
C	m+0(FP),E
A	l1+12(FP),J
C$13,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	88a,G;C	96a,L;A(L)(G),M;K$13,M,M;A	M,(L)(G);R	a8;a5:C$13,E
A	l1+12(FP),J
a6:y$6,E,$26,F;U	F,a7;A	E,76a;A	J,68a
C	m+0(FP),E
A	80a,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn20622(SB);A	76a,G;u$-64,G,L
C	m+0(FP),E
C	32(E),M;A	68a,Q;K	Q,L,J;u$63,G,G;C	88a,V;C	G,E
A	l0+8(FP),G
a7:U	E,a8;A	E,(M)(V);K$600,G,H;C	E,F
C	m+0(FP),E
C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);a8:C$16,E;a9:
A E,r0+24(FP)
Y(X)

TEXT ·Fn22835(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),Q;K$52,H,V;D	V,V;A(Q)(V),V;U	V,a0;K$116,H,d;D	d,d;K$80,H,W;D	W,W;t	56(E),(c,g);A(Q)(d),d;Z(Q)(W),Q;r	g,V;AF	a5;K	V<<4,c,V;t(V),(V,z);C	Ty10(SB),W;r	W,V;j	a4;C(z),V;K$32,H,L;y$1,Q,$1,M;C	F,H;C	G,F;C	d,G;O(V)
C	m+0(FP),Q
A	40(Q),Q;N	Q,a2;C$1,E
A E,r0+24(FP)
Y(X)
a0:K$48,H,V;D	V,V;K$116,H,d;D	d,d;K$80,H,W;D	W,W;Z(Q)(W),W;K$32,H,L;A(Q)(V),M;A(Q)(d),Q;AL$1,W,a1;C	F,H;C	G,F;C	Q,G;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn20206(SB)
C	m+0(FP),Q
A	40(Q),Q;N	Q,a2;C$1,E
A E,r0+24(FP)
Y(X)
a1:C	F,H;C	G,F;C	Q,G;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn20207(SB)
C	m+0(FP),Q
A	40(Q),Q;U	Q,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C$1,E
A E,r0+24(FP)
Y(X)
a4:C	V,E;C	W,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);AT$0

TEXT ·Fn22852(SB),$48-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a8;a0:T$32,F,F;C	32(E),G;A	F,80(E);U	H,a2;K$360,H,F;D	F,F;A(G)(F),F;P	F,J;AF	a2;K$348,H,F;D	F,F;A(G)(F),F;P	F,J;Ad	a1;C$128,J;R	a5;a1:K$352,H,F;D	F,F;A(G)(F),F;P	F,J;AF	a4;a2:C	·_consts+912(SB),F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a6
C	E,m+0(FP)
A	H,l0+8(FP)
C(z),F;C	J,H;O(F)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),G
A	l0+8(FP),H
C	E,F;C	J,E;C	F,J;R	a5;a3:
Y(X)
a4:K$310,H,J;D	J,J;AC(G)(J),J;a5:K$528,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),F;K	F,J,J;A	J,(G)(H);A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AT$0;R	a8

TEXT ·Fn22860(SB),$48-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:T$32,F,F;A	F,80(E);U	H,a3
C	E,m+0(FP)
C	·_consts+920(SB),F;A(L)(F),F;U	F,a1;C	·_consts+912(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a7
A	H,l0+8(FP)
C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),L;C	·_consts+928(SB),F;A(L)(F),G;T	E,G,G;A	G,(L)(F);C	·_consts+936(SB),F;A(L)(F),G;T$1,G,G;A	G,(L)(F);C	J,E
A	l0+8(FP),H
a1:C	·_consts+944(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a4;a2:
Y(X)
a3:C	E,J;a4:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn22889(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	ab;a0:
C	E,m+0(FP)
A	G,l3+20(FP)
A	L,36a;T$144,L,M;C	32(E),Q;A	M,80(E);N	F,a3;C	·_consts+952(SB),F;A(Q)(F),F;t	56(E),(Q,V);r	V,F;AF	aa;K	F<<4,Q,F;t(F),(F,z);C	Ty4(SB),H;r	H,F;j	a9;C(z),F;C	J,H;C	M,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),H;U	E,a1;A	36a,J;C	f,G;R	a2;a1:A	36a,J;T$120,J,G;D	G,G;A(H)(G),G;T$96,J,L;D	L,L;C(H)(L),L;u$61440,G,G;P$32768,G;AD	NE,G;r$0,L;AD	GT,L;AI	L,G,G;a2:
A	l3+20(FP),L
D	L,L;A	G,(H)(L);R	a6;a3:C	·_consts+960(SB),F;A(Q)(F),F;t	56(E),(M,Q);r	Q,F;AF	a8;K	F<<4,M,F;t(F),(F,z);C	Ty4(SB),H;r	H,F;j	a7;C(z),F;C	J,H;C$6,J;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a5;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	32(F),H
A	l3+20(FP),J
D	J,J;P$0,E;AD	EQ,G;A	G,(H)(J);A	36a,J;a6:A	J,80(F);C	f,E
A E,r0+24(FP)
Y(X)
a7:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	F,E;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn22980(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;D	H,L;C	L,72a;A(G)(L),M;K$12,H,Q;D	Q,Q;C	Q,64a;A(G)(Q),V;K	M,V,M;P$0,M;AV	a1;K$16,H,M;D	M,M;Z(G)(M),G;AP$4,G,a0;C	f,E;R	a4;a0:C$1,M;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
C	M,J;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn22914(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;U	E,a2;C$7,E;R	a4;a2:C	32(G),L;C	72a,M;A(L)(M),F;U	F,a3;C	L,80a
A	l0+8(FP),M
K$8,M,M;D	M,M;A(L)(M),M;C	64a,Q;A(L)(Q),L;K	M,L,H;C	G,E;C	f,J;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);C	80a,L;C	72a,M;a3:C	64a,H;A(L)(H),J;A(L)(M),F;K	J,F,J;A	J,(L)(H)
A	l0+8(FP),H
K$16,H,H;D	H,H;AC(L)(H),J;C$63999,F;u	F,J,J;AG	J,(L)(H);C	f,E;a4:
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn23156(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C l3+24(FP),G
C	32(E),L;K$4,H,M;D	M,M;A(L)(M),M;D	M,Q;C(L)(Q),V;A	F,d;K	d,G,d;r	d,V;AO	a3;U	F,a0
C	E,m+0(FP)
A	J,l1+12(FP)
C	G,l3+24(FP)
C	L,80a;A	M,68a;C	Q,72a;C	J,H;C	f,J;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
C	m+0(FP),E
A	l1+12(FP),J
C	l3+24(FP),G
C	80a,L;A	68a,M;C	72a,Q;a0:C(L)(Q),Q;r	Q,G;Ar	a1;C$522,E;R	a5;a1:T	G,Q,F;N	F,a2;C$522,E;R	a5;a2:K$24,M,M;D	M,M;A(L)(M),L;K	G,L,G;C	J,H;C	G,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C$522,E
A E,r0+32(FP)
Y(X)
a3:U	F,a4;K$24,M,M;D	M,M;A(L)(M),L;K	G,L,G;C	J,H;C	G,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);a4:C	f,E;a5:
A E,r0+32(FP)
Y(X)

TEXT ·Fn23360(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:T$32,F,F;A	F,80(E);U	H,a3
C	E,m+0(FP)
C	·_consts+920(SB),F;A(L)(F),F;U	F,a1;C	·_consts+912(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a7
A	H,l0+8(FP)
C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),L;C	·_consts+928(SB),F;A(L)(F),G;T	E,G,G;A	G,(L)(F);C	·_consts+936(SB),F;A(L)(F),G;T$1,G,G;A	G,(L)(F);C	J,E
A	l0+8(FP),H
a1:C	·_consts+944(SB),F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a4;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	E,J;a4:A	80(J),H;K$32,H,H;A	H,80(J);C	f,E
A E,r0+16(FP)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn23688(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;T$16,G,L;A	L,80(E);K$24,J,M;D	M,M;A(F)(M),M;K$24,H,Q;D	Q,Q;A(F)(Q),V;D	V,d;A(F)(d),d;P	M,d;j	a0;C	f,H;R	a2;a0:D	M,d;A(F)(d),d;N	d,a1;C	f,H;R	a2;a1:
C	E,m+0(FP)
A	J,l1+12(FP)
A	G,56a;C	Q,64a;A	V,60a;T$4,G,d;D	d,d;A	V,(F)(d);D	L,V;A	M,(F)(V);T$12,G,G;D	G,G;C	f,(F)(G);A	L,(F)(Q);C E,8a;S(H,J),16a;O ·gcasmFwdFn23505(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),H;C	64a,J;A	60a,G;A	G,(H)(J)
A	l1+12(FP),J
K$4,J,J;D	J,J;A(H)(J),G;u$-1073741825,G,G;A	G,(H)(J);C	F,E;A	56a,G;C$1,H;a2:A	G,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn23879(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$8,H,G;D	G,G;A(F)(G),G;K$16,G,L;D	L,L;AG(F)(L),L;AL$31,L,a0;K$8,G,G;D	G,G;A(F)(G),G;R	a1;a0:
A	H,l0+8(FP)
C$24,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn23012(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),L
A	l0+8(FP),H
C	L,F;C	E,G
C	m+0(FP),E
a1:U	G,a4;D	G,L;K$8,G,G;D	G,G;C(F)(L),M;C(F)(G),Q;CBZ	Q,a2;C	f,(F)(G);K$1,M,M;C	M,(F)(L);a2:D	H,G;A(F)(G),H;K$17,H,G;D	G,G;Z(F)(G),G;C$144,L;AY	L,G;j	a3;K$16,H,E;D	E,E;C$4,J;AG	J,(F)(E);D	H,E;C	M,(F)(E);R	a4;a3:C	M,J;C E,8a;A H,16a;C J,24a;O ·gcasmFwdFn22916(SB)
C	m+0(FP),F
A	40(F),F;N	F,a5
Y(X)
a4:
Y(X)
a5:
Y(X)

TEXT ·Fn23885(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$8,H,G;D	G,G;A(F)(G),G;K$16,G,L;D	L,L;AG(F)(L),L;AL$31,L,a0;K$8,G,J;D	J,J;A(F)(J),J;R	a1;a0:
A	H,l0+8(FP)
C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn23012(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),G
A	l0+8(FP),H
C	G,F;C	E,J
C	m+0(FP),E
a1:U	J,a4;K$8,J,G;D	G,G;C(F)(G),G;K$16,J,J;D	J,J;C(F)(J),J;D	H,L;A(F)(L),H;K$17,H,L;D	L,L;Z(F)(L),L;SCVTFD	G,F0;SCVTFD	J,F1;Au	F1,F0,F0;C$144,J;AY	J,L;j	a2;K$16,H,E;D	E,E;C$1,J;AG	J,(F)(E);R	a3;a2:l	F0,64a;A	H,60a;C E,8a;A H,16a;O ·gcasmFwdFn22918(SB)
C	m+0(FP),J
A	40(J),F;N	F,a5;C	32(J),F;A	60a,H;l	64a,F0;a3:Aa	F0,F0;j	a4;K$16,H,E;D	E,E;C$8,J;AG	J,(F)(E);D	H,E;l	F0,(F)(E);a4:
Y(X)
a5:
Y(X)

TEXT ·Fn23956(SB),$32-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;K$56,H,L;D	L,L;K$52,H,M;D	M,M;A(E)(L),L;A(E)(M),M;N	M,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C	E,16a;A	L,12a;A	M,8a;O ·gcasmH297(SB);C	16a,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
A	12a,L;A	8a,M;a0:U	M,a4;UDIVW	M,F,Q;Az	M,F,Q,F;K	F<<2,L,F;R	a2;a1:K$16,Q,F;a2:D	F,F;A(E)(F),Q;P	Q,J;j	a1;K$16,J,Q;D	Q,Q;A(E)(Q),V;A	V,(E)(F);K$8,J,F;D	F,F;K$36,H,H;D	H,H;UDIVW	M,G,V;Az	M,G,V,M;K	M<<2,L,L;D	L,L;A(E)(L),M;A	M,(E)(Q);A	G,(E)(F);A	J,(E)(L);A(E)(H),J;P	J,G;Af	a3;A	G,(E)(H);a3:
Y(X)
a4:O	Tdiv(SB);AT$0

TEXT ·Fn2416(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;K$24,H,H;C	f,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn18785(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;C	·_consts+112(SB),L;K	E,L,L;D	L,L;A(G)(L),H;U	H,a0;A	E,68a;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn16556(SB)
C	m+0(FP),J
A	40(J),F;N	F,a5;C	32(J),G;A	68a,E;a0:
A	l0+8(FP),H
K$20,H,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),J;P$1,J;j	a3;D	H,J;A(G)(J),J;U	J,a1;C	f,H;R	a4;a1:K$1896,H,H;D	H,H;A(G)(H),H;N	H,a2;C	f,H;R	a4;a2:K$800,H,J;D	J,J;A(G)(J),F;K$1,F,L;A	L,(G)(J);P$0,F;AB	GT,H,f,H;R	a4;a3:C	f,H;a4:C	·_consts+112(SB),J;K	E,J,J;D	J,J;A	H,(G)(J);C	f,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn24309(SB),$80-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K	F<<2,J,M;K$192,M,M;D	M,M;A(L)(M),Q;K$4,G,V;D	V,V;A	Q,(L)(V);K$16,G,Q;D	Q,Q;k	F,(L)(Q);K$12,G,Q;D	Q,Q;A	J,(L)(Q);A	G,(L)(M);U	H,a1;K$1075,H,M;D	M,M;Z(L)(M),M;AL$6,M,a1;K$2064,H,M;D	M,M;A(L)(M),M;U	M,a0;K$4,M,M;D	M,M;A(L)(M),M;P$0,M;AR	a1;a0:D	G,M;A(L)(M),M;K$8,M,M;D	M,M;A(L)(M),L;P$0,L;AR	a1
C	E,m+0(FP)
C	G,J;C$9075429,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn24491(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;a1:
Y(X)
a2:
Y(X)

TEXT ·Fn24313(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;K$192,J,Q;D	Q,Q;A(M)(Q),Q;U	Q,a0
A	J,l1+12(FP)
R	a7;a0:K$196,J,Q;D	Q,Q;A(M)(Q),Q;N	Q,a2;a1:
Y(X)
a2:D	Q,V;A(M)(V),V;K$40,V,V;D	V,V;A(M)(V),V;C$16107,d;P	d,V;w	a3;t	56(E),(M,d);r	d,V;AF	a6;K	V<<4,M,M;t(M),(M,z);C	Ty11(SB),V;r	V,M;j	a5;A	Q,48a;C(z),M;C	H,J;C$256,F;C	f,G;C	f,L;C	Q,H;O(M)
C	m+0(FP),E
A	40(E),M;N	M,a4;C	32(E),M
A	l0+8(FP),H
A	48a,Q;a3:K$4,Q,Q;D	Q,Q;A(M)(Q),Q;N	Q,a2;R	a1;a4:
Y(X)
a5:C	M,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:D	Q,V;A(M)(V),V;K$40,V,V;D	V,V;A(M)(V),V;C$16107,d;P	d,V;w	a8;t	56(E),(M,d);r	d,V;AF	aa;K	V<<4,M,M;t(M),(M,z);C	Ty11(SB),V;r	V,M;j	a9;A	Q,52a;C(z),M;C	H,J;C$256,F;C	f,G;C	f,L;C	Q,H;O(M)
C	m+0(FP),E
A	40(E),M;N	M,a4;C	32(E),M
A	l0+8(FP),H
A	l1+12(FP),J
A	52a,Q;a8:K$4,Q,Q;D	Q,Q;A(M)(Q),Q;N	Q,a7;R	a0;a9:C	M,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);AT$0

TEXT ·Fn24411(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a0;C	32(E),F;D	H,G;A(F)(G),G;U	G,a1
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,80a;C	G,L;R	a4;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	f,E;a2:
A E,r0+16(FP)
Y(X)
a3:C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C	G,F;C	L,G;A	80a,L;a4:K$4,G,M;D	M,M;A(F)(M),M;U	J,a6;A	G,84a;K$100,M,G;D	G,G;A(F)(G),F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a5;A	84a,L;K$12,L,L;D	L,L;A(G)(L),L;N	L,a3;R	a1;a5:C	F,E;A	84a,L;C	G,F;a6:K$4,L,J;D	J,J;A(F)(J),J;A	J,76a;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn24677(SB)
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),G
A	l0+8(FP),L
K$16,L,L;D	L,L;A(G)(L),L;K$144,L,L;D	L,L;A(G)(L),H;A	76a,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn24410(SB)
C	m+0(FP),G
A	40(G),G;U	G,a8;a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C$1,E;R	a2

TEXT ·Fn24495(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+968(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+968(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921248,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24496(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+976(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+976(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921256,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24497(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+984(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+984(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921264,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24498(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+992(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+992(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921288,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24499(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+1000(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+1000(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921296,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24500(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+1008(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+1008(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921304,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24501(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+1016(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+1016(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921312,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24502(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),Q;T$16,Q,V;C	32(E),d;A	V,80(E);U	H,a2;K$1075,H,V;D	V,V;Z(d)(V),V;AL$6,V,a2;K$2064,H,V;D	V,V;A(d)(V),V;U	V,a0;K$4,V,V;D	V,V;A(d)(V),V;P$0,V;AR	a2;C	·_consts+1024(SB),V;A(d)(V),V;P$0,V;AV	a1;R	a2;a0:C	·_consts+1024(SB),V;A(d)(V),V;P$0,V;AR	a2;a1:
C	E,m+0(FP)
A	Q,84a;T$4,Q,Q;D	Q,Q;A	F,(d)(Q);C	f,G;C	J,L;C	F,M;C$27921320,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn24490(SB)
C	m+0(FP),Q
A	40(Q),V;N	V,a3;C	Q,E;A	84a,Q;a2:A	Q,80(E)
Y(X)
a3:
Y(X)

TEXT ·Fn24504(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;D	H,G;C	G,48a;A(F)(G),L;N	L,a0;C	f,L;R	a3;a0:K$4,H,M;D	M,M;A(F)(M),Q;U	Q,a3;C	M,40a;C	f,J;C	f,L;R	a2;a1:A	36a,Q;K$4,Q,J
A	l0+8(FP),H
C	L,M;C	G,L;C	48a,G;a2:A(F)(G),Q;K	Q,J,Q;D	Q,Q;C	·_consts+1032(SB),V;A(F)(V),V;t	56(E),(d,W);A(F)(Q),F;r	W,V;AF	a8;K	V<<4,d,Q;t(Q),(Q,z);C	Ty3(SB),V;r	V,Q;j	a7;A	J,36a;A	L,32a;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F;A	32a,G;K$1,G,G;C	40a,L;A(F)(L),M;P	G,M;AS	a1;C	48a,G;A(F)(G),L
A	l0+8(FP),H
a3:C	·_consts+1032(SB),M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a6;K	F<<4,M,F;t(F),(F,z);C	Ty3(SB),M;r	M,F;j	a5;C(z),J;C	L,H;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),E
A	l0+8(FP),H
K$16,H,J;D	J,J;A	f,(E)(J);C	48a,J;C	f,(E)(J);K$8,H,H;D	H,H;A	f,(E)(H)
Y(X)
a4:
Y(X)
a5:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	Q,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);AT$0

TEXT ·Fn24535(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	ab;a0:C	32(E),L;T$32,G,G;A	G,80(E);D	H,G;A(L)(G),G;N	G,a1;C	f,H;R	a6;a1:K$16,H,M;D	M,M;K$4,H,Q;D	Q,Q;A(L)(Q),Q;t	56(E),(V,d);A(L)(M),L;r	d,Q;AF	aa;K	Q<<4,V,M;t(M),(M,z);C	Ty7(SB),Q;r	Q,M;j	a9
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,36a;C(z),G;C	J,H;C	F,J;C	L,F;O(G)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),L;A	36a,M;K	E<<2,M,M;R	a3;a2:C	L,G;C	M,L;A	32a,M;a3:D	M,M;A(L)(M),M;U	M,a5;K$12,M,Q;D	Q,Q
A	l0+8(FP),V
K$8,V,d;D	d,d;A(L)(d),d;t	56(G),(W,c);A(L)(Q),J;r	c,d;AF	a8;K	d<<4,W,L;t(L),(E,z);C	Ty6(SB),H;r	H,E;j	a7;A	M,32a;C(z),L;K$16,M,H;C	G,E
A	l1+12(FP),F
A	l2+16(FP),G
O(L)
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),M;U	E,a2;A	32a,H;K$4,H,H;D	H,H;A(M)(H),H;C	L,E;R	a6;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	G,E;C	f,H;a6:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a7:C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	M,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:AT$0;R	ab

TEXT ·Fn24554(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;A	G,64a;T$16,G,G;A	G,68a;A	G,80(E);C	·_consts+1040(SB),G;K	J,G,G;D	G,G;C$16195,L;A	L,(F)(G);C	·_consts+1048(SB),G;K	J,G,G;D	G,G;C$16196,L;A	L,(F)(G);C$16408,F;K	F,J,H;C E,8a;A H,16a;O ·gcasmFwdFn15007(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),G;U	E,a3;C	·_consts+1056(SB),L
A	l1+12(FP),M
K	M,L,L;D	L,L;A(G)(L),L;U	L,a0;A	68a,F;D	F,M;A	L,(G)(M);C	J,E
A	l0+8(FP),H
C$8626078,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn24486(SB)
C	m+0(FP),G
A	40(G),L;N	L,a1;C$61,E;R	a4;a0:C	J,E
A	l0+8(FP),H
C$9472877,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn24486(SB)
C	m+0(FP),G
A	40(G),L;U	L,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C$61,E;R	a4;a3:
A	l1+12(FP),H
K$16,H,H;D	H,H;C$1,F;A	F,(G)(H);C	J,G;C	f,E;a4:A	64a,H;A	H,80(G)
A E,r0+16(FP)
Y(X)

TEXT ·Fn24587(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;A	80(E),G;A	G,76a;T$16,G,L;A	L,80(E);T$4,G,L;D	L,L;A	H,(F)(L);T$4,G,L;D	L,L;C	L,80a;A(F)(L),H;A	H,68a;T$12,G,F;A	F,72a;C$9362314,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37992(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a0;A	72a,L;D	L,M;A	68a,Q;A	Q,(G)(M);K	Q,E,M;C	80a,Q;A	M,(G)(Q);A	76a,M;T$8,M,V;D	V,V;A	E,(G)(V);C	f,E;R	a1;a0:A	72a,L;D	L,M;A	f,(G)(M);A	76a,M;T$8,M,Q;D	Q,Q;A	f,(G)(Q);C	80a,Q;C$2,E;a1:N	E,a9;A(G)(Q),V;D	V,d;Z(G)(d),d;P$58,d;j	a2;K$1,V,V;A	V,(G)(Q);C	f,E;R	a3;a2:C$5,E;a3:U	E,a6;A(G)(Q),V;D	V,d;Z(G)(d),d;P$59,d;j	a4;K$1,V,V;A	V,(G)(Q);C	f,E;R	a5;a4:C$5,E;a5:U	E,a6;C$1,E;R	aa;a6:A(G)(Q),H;A	H,64a;C	F,E;C$9836296,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37992(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a7;A	72a,H;D	H,J;A	64a,L;A	L,(G)(J);K	L,E,J;C	80a,L;A	J,(G)(L);A	76a,J;T$8,J,L;D	L,L;A	E,(G)(L);R	a8;a7:A	72a,H;D	H,J;A	f,(G)(J);A	76a,J;T$8,J,L;D	L,L;A	f,(G)(L);a8:T$8,J,L;D	L,L;A(G)(L),M;U	M,ab;D	H,H;A(G)(H),Q;T$1,M,M;R	ad;a9:C$1,E;aa:A	M,80(F)
A E,r0+16(FP)
Y(X)
ab:A(G)(L),H;P$0,H;AD	EQ,E;C	J,M;R	aa;ac:T$1,M,M;ad:D	Q,V;Z(G)(V),V;P$32,V;AD	NE,d;P$9,V;AD	NE,V;AY	d,V;j	ae;A	M,(G)(L);K$1,Q,Q;A	Q,(G)(H);N	M,ac;R	ab;ae:A(G)(H),H;R	ag;af:T$1,M,M;ag:K	H,M,Q;D	Q,Q;Z(G)(Q),Q;P$32,Q;AD	NE,V;P$9,Q;AD	NE,Q;AY	V,Q;j	ab;A	M,(G)(L);N	M,af;R	ab

TEXT ·Fn24595(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;P$3,F;w	a0;C$-1,J;C$43,E;R	a4;a0:D	J,F;Z(G)(F),F;C	F,L;T$58,L,L;u$255,L,L;P$246,L;AF	a1;C$43,E;C$-1,J;R	a4;a1:K$1,J,L;D	L,L;Z(G)(L),L;T$58,L,M;u$255,M,M;P$246,M;AF	a2;C$43,E;C$-1,J;R	a4;a2:K$2,J,J;D	J,J;Z(G)(J),J;T$58,J,M;u$255,M,M;P$246,M;AF	a3;C$43,E;C$-1,J;R	a4;a3:BA$1,F,$8,F;K	F<<2,F,F;K	L,F,F;K	F,F,F;K	F<<2,F,F;K	J,F,J;C$5328,F;T	F,J,J;C	f,E;a4:D	H,H;A	J,(G)(H)
A E,r0+24(FP)
Y(X)

TEXT ·Fn24682(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a0;C	32(E),E;D	H,H;A(E)(H),J;U	J,a0;K$28,J,F;D	F,F;A	f,(E)(F);K$20,J,F;D	F,F;C	f,(E)(F);K$100,J,F;D	F,F;A	f,(E)(F);K$92,J,F;D	F,F;C	f,(E)(F);K$64,J,F;D	F,F;C	f,(E)(F);K$36,J,F;D	F,F;A	f,(E)(F);K$16,J,F;D	F,F;A	f,(E)(F);K$8,J,F;D	F,F;A	f,(E)(F);K$360,J,F;D	F,F;C$1,G;A	G,(E)(F);K$72,J,F;D	F,F;A	f,(E)(F);A	f,(E)(H);K$12,J,H;D	H,H;A(E)(H),F;u$-5,F,F;A	F,(E)(H);K$32,J,H;D	H,H;A	J,(E)(H);a0:
Y(X)

TEXT ·Fn24721(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,76a;T$16,M,Q;A	Q,80(E);T$4,M,Q;D	Q,Q;C	Q,96a;A	J,(L)(Q);T$8,M,Q;D	Q,Q;C	Q,88a;A	f,(L)(Q);T$12,M,Q;D	Q,Q;C	Q,80a;A	H,(L)(Q);T$12,M,H;C$16281,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn24723(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a2;C	32(L),H;C	96a,J;A(H)(J),J;U	J,a1;C	88a,F;A(H)(F),F;C	80a,G;A(H)(G),G;P	J,F;j	a0;T$1,G,J;D	J,J;k	f,(H)(J);T$1,E,E;R	a1;a0:D	G,J;k	f,(H)(J);a1:A	76a,H;A	H,80(L)
A E,r0+24(FP)
Y(X)
a2:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn24886(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;A	80(E),M;T$16,M,Q;A	Q,80(E);D	H,Q;A(L)(Q),Q;K$34,Q,Q;D	Q,Q;Z(L)(Q),Q;AP$0,Q,a0;C	f,H;R	a4;a0:
C	E,m+0(FP)
A	M,64a;K$4,J,Q;D	Q,Q;A(L)(Q),H;U	H,a3;K$8,J,Q;D	Q,Q;A(L)(Q),L;N	L,a1;C	f,H;R	a4;a1:
A	J,l1+12(FP)
T$4,M,F;T$8,M,G;C	L,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn25389(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a5;U	E,a2;A	64a,M;C	E,H;C	L,E;R	a4;a2:A	E,68a;C	32(L),M;A	64a,Q;T$4,Q,V;D	V,V;A(M)(V),J;T$8,Q,Q;D	Q,Q;A(M)(Q),F;C	L,E
A	l1+12(FP),H
C$16188,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn24513(SB)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	L,E;A	64a,M;A	68a,H;R	a4;a3:C	J,H;C$9844351,J;C	f,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn24513(SB)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	L,E;A	64a,M;C	f,H;a4:A	M,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn24953(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;Z(J)(F),F;C	·_consts+1064(SB),G;K	F,G,F;D	F,F;Z(J)(F),F;P$103,F;j	a2;K$1,H,F;AH$1,H;w	a1;C	·_consts+1072(SB),H;Z(J)(H),H;U	H,a0;C$6,E;C$8555855,G;R	aq;a0:C$6,E;R	an;a1:C$8555854,H;AI	F,H,H;P$0,H;AD	EQ,H;u$1,H,H;R	am;a2:P$115,F;j	a5;K$1,H,F;AH$1,H;j	a3;C$9154851,G;AI	F,G,G;P$0,G;AD	EQ,G;u$1,G,G;AH$1,H;R	ab;a3:C	·_consts+1088(SB),G;Z(J)(G),G;N	G,a4;C	F,E;C$6,Q;R	a8;a4:C	F,E;C$6,L;C$9154852,M;R	a7;a5:C	f,E
A E,r0+16(FP)
Y(X)
a6:K$1,M,M;C	Q,L;a7:D	F,Q;Z(J)(Q),Q;C	·_consts+1080(SB),V;K	G,V,G;D	G,G;Z(J)(G),G;K	V,Q,Q;D	Q,Q;Z(J)(Q),Q;P	G,Q;j	aa;D	M,G;Z(J)(G),G;K$1,F,F;T$1,L,Q;AH$1,H;U	G,a8;P$1,L;j	a6;AH$1,H;a8:N	Q,a9;C	E,F;C$1,G;R	ab;a9:C	·_consts+1080(SB),L;K	G,L,M;D	M,M;Z(J)(M),M;D	F,F;Z(J)(F),F;K	L,F,F;D	F,F;Z(J)(F),F;P	M,F;AD	EQ,G;AH$1,H;C	E,F;R	ab;aa:AH$1,H;C	E,F;C	f,G;ab:N	G,ae;w	ad;C	·_consts+1096(SB),H;Z(J)(H),H;U	H,ac;C$6,E;C$8835365,G;R	aj;ac:C$6,E;R	ag;ad:C$8835364,H;AI	F,H,H;P$0,H;AD	EQ,H;u$1,H,H;R	af;ae:C$24604440,E
A E,r0+16(FP)
Y(X)
af:U	H,a5;C$24604504,E
A E,r0+16(FP)
Y(X)
ag:N	E,ah;C$1,H;R	af;ah:C	·_consts+1080(SB),G;K	H,G,L;D	L,L;Z(J)(L),L;D	F,F;Z(J)(F),F;K	G,F,F;D	F,F;Z(J)(F),J;P	L,J;AD	EQ,H;R	af;ai:K$1,G,G;C	L,E;aj:C	·_consts+1080(SB),L;K	H,L,H;D	H,H;Z(J)(H),H;D	F,M;Z(J)(M),M;K	L,M,L;D	L,L;Z(J)(L),L;P	H,L;j	al;D	G,H;Z(J)(H),H;K$1,F,F;T$1,E,L;U	H,ak;P$1,E;j	ai;C	L,E;R	ag;ak:C	L,E;R	ag;al:C	f,H;R	af;am:U	H,a5;C$24603800,E
A E,r0+16(FP)
Y(X)
an:N	E,ao;C$1,H;R	am;ao:D	F,F;Z(J)(F),F;C	·_consts+1080(SB),G;K	H,G,L;D	L,L;Z(J)(L),L;K	G,F,F;D	F,F;Z(J)(F),J;P	L,J;AD	EQ,H;R	am;ap:K$1,G,G;C	L,E;aq:D	F,L;Z(J)(L),L;C	·_consts+1080(SB),M;K	H,M,H;D	H,H;Z(J)(H),H;K	M,L,L;D	L,L;Z(J)(L),L;P	H,L;j	as;D	G,H;Z(J)(H),H;K$1,F,F;T$1,E,L;U	H,ar;P$1,E;j	ap;C	L,E;R	an;ar:C	L,E;R	an;as:C	f,H;R	am

TEXT ·Fn25021(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$28,F,M;D	M,M;C	·_consts+1104(SB),Q;A(L)(Q),Q;t	56(E),(V,d);A(L)(M),L;r	d,Q;AF	ab;K	Q<<4,V,M;t(M),(M,z);C	Ty4(SB),Q;r	Q,M;j	aa
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C(z),F;C$1,H;C	L,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;N	E,a0
A	l0+8(FP),L
D	L,L;A	f,(G)(L);C$27,H;R	a2;a0:K$12,E,L;D	L,L
A	l3+20(FP),M
A	M,(G)(L);D	E,L
A	l2+16(FP),M
A	M,(G)(L);K$8,E,L;D	L,L;A	E,(G)(L);K$12,M,L;D	L,L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),H;r	H,G;j	a8;A	E,36a;C(z),G
A	l1+12(FP),H
C	E,J;C	F,E;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G
A	l0+8(FP),L
D	L,L;P$0,E;A	36a,H;AB	EQ,H,f,M;A	M,(G)(L);N	E,a1;C	f,E;R	a5;a1:C	E,J;C	H,E;C	J,H;a2:C	·_consts+1032(SB),L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	a7;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a6;A	H,32a;C(z),J;C	E,H;C	F,E;O(J)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:A	32a,E;a5:
A E,r0+24(FP)
Y(X)
a6:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	M,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);AT$0

TEXT ·Fn25030(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$40,F,M;D	M,M;C	·_consts+1104(SB),Q;A(L)(Q),Q;t	56(E),(V,d);A(L)(M),L;r	d,Q;AF	ab;K	Q<<4,V,M;t(M),(M,z);C	Ty4(SB),Q;r	Q,M;j	aa
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C(z),F;C$1,H;C	L,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;N	E,a0
A	l0+8(FP),L
D	L,L;A	f,(G)(L);C$27,H;R	a2;a0:K$12,E,L;D	L,L
A	l3+20(FP),M
A	M,(G)(L);D	E,L
A	l2+16(FP),M
A	M,(G)(L);K$8,E,L;D	L,L;A	E,(G)(L);K$4,M,L;D	L,L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),H;r	H,G;j	a8;A	E,36a;C(z),G
A	l1+12(FP),H
C	E,J;C	F,E;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G
A	l0+8(FP),L
D	L,L;P$0,E;A	36a,H;AB	EQ,H,f,M;A	M,(G)(L);N	E,a1;C	f,E;R	a5;a1:C	E,J;C	H,E;C	J,H;a2:C	·_consts+1032(SB),L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	a7;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a6;A	H,32a;C(z),J;C	E,H;C	F,E;O(J)
C	m+0(FP),J
A	40(J),J;U	J,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:A	32a,E;a5:
A E,r0+24(FP)
Y(X)
a6:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	M,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);AT$0

TEXT ·Fn25281(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),J;A	J,76a;T$16,J,J;A	J,80(E);C$24127388,H;C E,8a;A H,16a;O ·gcasmFwdFn17197(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;N	E,a0;C$27,E;R	a6;a0:C	32(J),L
A	l1+12(FP),M
K$4,M,Q;D	Q,Q;A(L)(Q),V;U	V,a1;D	M,V;A(L)(V),V;D	V,V;k	f,(L)(V);a1:A	E,84a;A	f,(L)(Q);C	E,H;C	f,F;C$197403,G;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17025(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;AH$1,E;j	a2;C$27,E;R	a3;a2:A	76a,M;T$4,M,G;C	L,E;A	84a,H;C$115,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn17205(SB);A 32a,E
C	m+0(FP),E
A	40(E),L;N	L,a4;C	32(E),G;A	76a,L;T$4,L,L;D	L,L;A(G)(L),L;K$4,L,M;D	M,M;A(G)(M),J;D	L,L;A(G)(L),F
A	l1+12(FP),H
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn25394(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,L;a3:A	E,80a;C	L,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn17198(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:A	80a,E;a6:A	76a,H;A	H,80(J)
A E,r0+16(FP)
Y(X)

TEXT ·Fn25317(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	aa;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);K$8,H,F;D	F,F;C	F,48a;A(G)(F),L;K$36,L,M;D	M,M;D	L,L;A(G)(M),Q;A	Q,44a;A	J,(G)(M);A(G)(L),L;K$32,L,L;D	L,L;A(G)(L),L;U	L,a2;t	56(E),(G,M);r	M,L;AF	a9;K	L<<4,G,G;t(G),(G,z);C	Ty4(SB),L;r	L,G;j	a8
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;U	E,a1;C$1,E;R	a5;a1:C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C	48a,F;A	44a,Q;a2:K$4,H,L;D	L,L;A(G)(L),H;D	H,L;A(G)(L),L;K$28,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a7;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),L;r	L,G;j	a6;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(F),G;a5:C	48a,H;A(G)(H),H;K$36,H,H;D	H,H;A	44a,J;A	J,(G)(H);A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
a6:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn25409(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	H,H;D	J,M;A(L)(H),Q;C	f,(L)(M);C	f,E;R	a1;a0:C	V,E;a1:K	Q,E,V;D	V,d;Z(L)(d),d;U	d,a2;u$255,G,W;P	W,d;w	a2;K$1,E,V;P	V,F;AF	a0;C$1,E;R	a3;a2:U	E,a4;A(L)(H),F;A	F,(L)(M);K$4,J,J;D	J,J;A	E,(L)(J);A	V,(L)(H);C	f,E;a3:
A E,r0+24(FP)
Y(X)
a4:C$2,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn25487(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;K$48,J,M;D	M,M;A	f,(L)(M);K$92,J,M;D	M,M;Z(L)(M),Q;C$243,V;u	V,Q,Q;k	Q,(L)(M);K$94,J,M;D	M,M;Z(L)(M),Q;U	Q,a1
C	E,m+0(FP)
P$1,Q;j	a2;K$96,J,Q;D	Q,Q;Z(L)(Q),L;u$127,L,L;P$8,L;Ad	a0;C$9214071,H;C$9125777,J;C$915,F;C$8874198,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;O Hp2(SB);R	a5;a0:C	M,64a;K	L<<5,H,F;K$72,F,H;K$4,J,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn25467(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),E;C	64a,H;k	f,(E)(H);a1:
Y(X)
a2:C$9426600,H;C$9125777,J;C$911,F;C$8874198,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;O Hp2(SB);R	a4;a3:
Y(X)
a4:R	a4;a5:R	a5

TEXT ·Fn25575(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;K$25,F,J;C	G,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25565(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;U	E,a1;C	32(F),G
A	l0+8(FP),L
D	L,L;A	E,(G)(L)
A	l3+20(FP),M
D	M,Q;A(G)(Q),Q;K$8,M,M;D	M,M;A(G)(M),M;K$4,E,V;D	V,V;A	M,(G)(V);D	E,M;A	Q,(G)(M);K$12,E,M;D	M,M
A	l2+16(FP),Q
K$1,Q,V;A	V,(G)(M);K$8,E,M;D	M,M;K$24,E,V;A	V,(G)(M);K$16,E,M;D	M,M;C$1,V;C	V,(G)(M);A(G)(L),L;K$12,L,M;D	M,M;A	Q,(G)(M);K$8,L,L;D	L,L;A(G)(L),H;U	Q,a0;C	G,80a;A	H,76a;C	F,E
A	l1+12(FP),J
C	Q,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l2+16(FP),G
A	76a,L;K	L,G,H;C	80a,G;a0:D	H,H;k	f,(G)(H);C	f,E
A E,r0+24(FP)
Y(X)
a1:C$-901,E
A E,r0+24(FP)
Y(X)
a2:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn25577(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),L;A	96(E),M;T	M,L,M;C	32(E),Q;P$65536,M;AO	a0;O Hp2(SB);R	a7;a0:T$32,L,L;A	L,80(E);U	H,a1;K$16,H,L;D	L,L;A(Q)(L),M;AH$1,M;w	a1
C	E,m+0(FP)
P$0,M;AR	a2;T$1,M,F;A	F,(Q)(L);P$1,M;j	a1;D	H,F;K$4,H,G;D	G,G;A(Q)(G),G;t	56(E),(L,M);A(Q)(F),J;r	M,G;AF	a6;K	G<<4,L,F;t(F),(F,z);C	Ty12(SB),G;r	G,F;j	a5;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	F,E;a1:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a2:C$9435856,H;C$9130334,J;C$90,F;C$8867737,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;O Hp2(SB);R	a4;a3:
Y(X)
a4:R	a4;a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn25757(SB),$64-24
I
C m+0(FP),E
A l0+8(FP),H
C l1+16(FP),J
k(E),AN;U	H,a5;C	32(E),F;C	·_consts+1112(SB),G;K	H,G,G;D	G,G;C(F)(G),L;r	L,J;j	a0;C	·_consts+1120(SB),L;K	H,L,L;D	L,L;C(F)(L),L;r	L,J;w	a5;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	J,(F)(G);C	·_consts+1120(SB),G;K	H,G,G;D	G,G;C	J,(F)(G);C E,8a;A H,16a;O ·gcasmFwdFn25754(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),F;C	·_consts+1128(SB),G
A	l0+8(FP),L
K	L,G,G;D	G,G;A(F)(G),G;U	G,a3;C	·_consts+1144(SB),G;K	L,G,G;D	G,G;K$12,L,M;D	M,M;A(F)(M),M;D	M,M;A(F)(M),M;K$76,M,M;D	M,M;A(F)(M),J;K$12,J,M;D	M,M;A(F)(M),M;t	56(E),(Q,V);A(F)(G),H;r	V,M;AF	a7;K	M<<4,Q,F;t(F),(F,z);C	Ty12(SB),G;r	G,F;j	a6;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:
Y(X)
a2:C	32(F),F;C	·_consts+1128(SB),E
A	l0+8(FP),H
K	H,E,E;D	E,E;A	f,(F)(E);C	·_consts+1144(SB),E;K	H,E,E;D	E,E;C	f,(F)(E);R	a4;a3:C	L,H;a4:C	·_consts+1136(SB),E;K	H,E,E;D	E,E;k	f,(F)(E);a5:
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AT$0

TEXT ·Fn25793(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;T$5,G,G;D	G,G;BC$16,J,L;AU	L,J,L;C$4278255360,M;u	M,L,L;BC$8,J,J;AU	L>>8,J,J;A	J,(F)(G);U	H,a0;K$724,H,G;D	G,G;A(F)(G),G;U	G,a0;K$728,H,H;D	H,H;A(F)(H),H;K	G<<2,G,G;K	H,G,G;T$5,G,G;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:T$5,G,G;a2:D	G,L;A(F)(L),L;P	J,L;w	a3;P	H,G;AS	a1;R	a0;a3:K$4,G,H;D	H,H;Z(F)(H),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn25936(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;AL$0,J,a1;K$12,H,G;D	G,G;A(F)(G),G;U	G,a1;K$48,H,G;D	G,G;A(F)(G),L;U	L,a0
A	J,l1+12(FP)
C	G,48a;K$24,H,J;D	J,J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J
A	l0+8(FP),F
K$28,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J
A	l0+8(FP),F
K$32,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),H
A	l1+12(FP),J
C	48a,G;a0:A	f,(F)(G);K$40,H,G;D	G,G;C	f,(F)(G);K$32,H,G;D	G,G;C	f,(F)(G);K$24,H,G;D	G,G;C	f,(F)(G);a1:AL$1,J,a3;K$60,H,J;D	J,J;A(F)(J),G;U	G,a2;C	J,48a;K$52,H,J;D	J,J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),F
A	l0+8(FP),H
C	48a,J;a2:A	f,(F)(J);K$52,H,E;D	E,E;C	f,(F)(E);a3:
Y(X)

TEXT ·Fn26043(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);K$4,H,M;D	M,M;A(G)(M),Q;P$4,L;w	a0;T$4,L,V;D	V,V;A	Q,(G)(V);a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	L,72a;C	M,88a;An	Q,V;P$12,V;AF	a1;C$1048576,g;C$26,F;R	a5;a1:K$12,Q,V;D	H,d;C	d,80a;A(G)(d),W;K$4,W,c;D	c,c;A(G)(c),c;P	V,c;AF	a4;u$1048575,V,c;C$1048576,g;T	c,g,n;P$0,c;AB	NE,n,f,c;An	c,n;P	V,n;AF	a2;C$26,F;R	a5;a2:K	c,Q,F;K$12,F,J;C	W,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25954(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a3
A	l0+8(FP),H
A	l1+12(FP),J
A	72a,L;C	88a,M;C$1048576,g;C	E,F
C	m+0(FP),E
R	a5;a3:C	80a,L;A(G)(L),W;C	88a,M;A(G)(M),Q;C	F,E;a4:D	W,L;A(G)(L),G;K	Q,G,H;C	f,J;C$12,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
C	m+0(FP),E
C$12,H;C E,8a;A H,16a;O ·gcasmFwdFn2322(SB);A 24a,E
C	m+0(FP),G
C	32(G),L;C	80a,M;A(L)(M),Q;D	Q,Q;A(L)(Q),Q;C	88a,V;A(L)(V),d;K	Q,d,Q;D	Q,Q;A	E,(L)(Q);A(L)(M),Q;D	Q,Q;A(L)(Q),Q;A(L)(V),d;C	·_consts+1152(SB),W;A(L)(W),W;K	Q,d,Q;K$4,Q,Q;D	Q,Q;A	W,(L)(Q);A(L)(M),Q;D	Q,Q;A(L)(Q),Q;A(L)(V),d;K	Q,d,Q;K$8,Q,Q;D	Q,Q;k	f,(L)(Q);A(L)(M),Q;D	Q,Q;A(L)(Q),Q;A(L)(V),d;K	Q,d,Q;K$9,Q,Q;D	Q,Q;k	f,(L)(Q);A(L)(M),Q;D	Q,Q;A(L)(Q),Q;A(L)(V),d;K	Q,d,Q;K$10,Q,Q;D	Q,Q;k	f,(L)(Q);A(L)(M),M;D	M,M;A(L)(M),M;A(L)(V),Q;K	M,Q,M;K$11,M,M;D	M,M;k	f,(L)(M);A(L)(V),M;K$12,M,M;A	M,(L)(V);C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
C	V,M;C$1048576,g;C	L,G;C	f,F;A	72a,L;a5:U	F,a6;C	F,H;R	aw;a6:A(G)(M),Q;AH$5,Q;Af	a7;C$26,F;R	ab;a7:K$4,Q,V;D	H,d;C	d,80a;A(G)(d),W;K$4,W,c;D	c,c;A(G)(c),c;P	V,c;AF	aa;u$1048575,V,c;T	c,g,n;P$0,c;AB	NE,n,f,c;An	c,n;P	V,n;AF	a8;C$26,F;R	ab;a8:K	c,Q,F;K$4,F,J;C	W,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25954(SB);A 24a,E;U	E,a9
C	m+0(FP),L
C	32(L),G
A	l0+8(FP),H
A	l1+12(FP),J
A	72a,L;C	88a,M;C$1048576,g;C	E,F
C	m+0(FP),E
R	ab;a9:
C	m+0(FP),E
aa:C	f,H;C E,8a;A H,16a;O ·gcasmFwdFn2322(SB);A 24a,E
C	m+0(FP),J
C	32(J),G;C	80a,F;A(G)(F),F;D	F,F;A(G)(F),F;C	88a,L;A(G)(L),M;K	F,M,F;D	F,F;A	E,(G)(F);A(G)(L),F;K$4,F,F;A	F,(G)(L);C	J,E
A	l0+8(FP),H
A	l1+12(FP),J
A	72a,L;C	88a,M;C$1048576,g;C	f,F;ab:U	F,ac;C	F,H;R	aw;ac:A(G)(M),Q;An	Q,V;P$4,V;AF	ad;C$26,J;R	ah;ad:K$4,Q,V;D	H,d;A(G)(d),W;K$4,W,c;D	c,c;A(G)(c),c;P	V,c;AF	ag;u$1048575,V,c;T	c,g,n;P$0,c;AB	NE,n,f,c;An	c,n;P	V,n;AF	ae;C$26,J;R	ah;ae:C	d,80a;K	c,Q,F;K$4,F,J;C	W,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25954(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,af
A	l0+8(FP),H
A	72a,L;C	88a,M;C$1048576,g;C	E,J;C	F,E;R	ah;af:C	80a,L;A(G)(L),W;C	88a,L;A(G)(L),Q;C	F,E
A	l1+12(FP),J
ag:C	G,96a;D	W,L;A(G)(L),G;K	Q,G,H;C$4,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	88a,G;C	96a,L;A(L)(G),M;K$4,M,M;A	M,(L)(G)
C	m+0(FP),E
A	l0+8(FP),H
A	72a,L;C	G,M;C$1048576,g;C	96a,G;C	f,J;ah:U	J,ai;C	J,H;R	aw;ai:A(G)(M),Q;An	Q,V;P$12,V;AF	aj;C$26,J;R	an;aj:K$12,Q,V;D	H,d;A(G)(d),W;K$4,W,c;D	c,c;A(G)(c),c;P	V,c;AF	am;u$1048575,V,c;T	c,g,n;P$0,c;AB	NE,n,f,c;An	c,n;P	V,n;AF	ak;C$26,J;R	an;ak:C	d,80a;K	c,Q,F;K$12,F,J;C	W,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25954(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,al
A	l0+8(FP),H
A	72a,L;C	88a,M;C$1048576,g;C	E,J;C	F,E;R	an;al:C	80a,L;A(G)(L),W;C	88a,L;A(G)(L),Q;C	F,E;am:C	G,96a;D	W,L;A(G)(L),G;K	Q,G,H;C	f,J;C$12,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);C	88a,G;C	96a,L;A(L)(G),M;K$12,M,M;A	M,(L)(G)
C	m+0(FP),E
A	l0+8(FP),H
A	72a,L;C	G,M;C$1048576,g;C	96a,G;C	f,J;an:U	J,ao;C	J,H;R	aw;ao:A(G)(M),Q;An	Q,V;N	V,ap;C$26,J;R	at;ap:K$1,Q,V;D	H,d;A(G)(d),W;K$4,W,c;D	c,c;A(G)(c),c;P	V,c;AF	as;u$1048575,V,F;T	F,g,c;P$0,F;AB	NE,c,f,F;An	F,c;P	V,c;AF	aq;C$26,J;R	at;aq:C	d,80a;K	Q,F,F;K$1,F,J;C	W,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn25954(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,ar
A	l0+8(FP),H
A	72a,L;C	88a,M;C	E,J;C	F,E;R	at;ar:C	80a,L;A(G)(L),W;C	88a,L;A(G)(L),Q;C	F,E;as:C	G,96a;D	W,L;A(G)(L),G;K	Q,G,H;C$9844351,J;C$1,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	88a,G;C	96a,L;A(L)(G),M;K$1,M,M;A	M,(L)(G)
C	m+0(FP),E
A	l0+8(FP),H
A	72a,L;C	G,M;C	f,J;C	96a,G;at:U	J,au;C	J,H;R	aw;au:T$4,L,J;D	J,J;A(G)(J),J;A(G)(M),F;T	J,F,F;P$8,F;AF	av;C$29,H;R	aw;av:A	J,76a;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn2322(SB);A 24a,E
C	m+0(FP),J
C	32(J),F
A	l0+8(FP),G
D	G,G;A(F)(G),G;D	G,G;A(F)(G),G;A	76a,L;K	L,G,G;D	G,G;A	E,(F)(G);C	J,E;A	72a,L;C	f,H;aw:A	L,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn2624(SB),$144-32
I
C m+0(FP),E
l l0+8(FP),F0
l l1+16(FP),F1
k(E),AN;Aa$(0.0),F0;w	a9
l	F0,l0+8(FP)
l	F1,l1+16(FP)
A	80(E),J;A	J,100a;T$16,J,H;l	·gcf64_400921fb54442d18(SB),F2;AJ	F0,F2,F3;l	F3,128a;l	F3,F;y$32,F,$31,F;A	H,80(E);C$1072243195,G;P	G,F;AS	a1;C$1045430272,G;P	G,F;AF	a0;l	F3,F4;R	a8;a0:l	F3,F0;l	f,F1;C	f,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0
C	m+0(FP),E
A	100a,J
l	l1+16(FP),F1
l	·gcf64_400921fb54442d18(SB),F2;l	128a,F4;l	F0,F3
l	l0+8(FP),F0
R	a8;a1:C$2146435072,G;P	G,F;Ad	a2;Aj	F3,F3,F4;R	a7;a2:A	H,92a;l	F3,F0;C E,8a;l F0,16a;A H,24a;O ·gcasmFwdFn37864(SB);A 32a,E
C	m+0(FP),J
C	32(J),F;A	100a,G;T$8,G,L;D	L,L;A	92a,M;D	M,M;u$3,E,Q;l(F)(L),F1;l(F)(M),F0;P$1,Q;w	a5;P$2,Q;w	a4;P$3,Q;j	a3;C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;l	F0,H;AU$-9223372036854775808,H,H;l	H,F2;R	a6;a3:C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;l	F0,F2;R	a6;a4:C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;l	F0,J;AU$-9223372036854775808,J,J;l	J,F2;R	a6;a5:C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;l	F0,F2;a6:
C	m+0(FP),E
A	100a,J
l	l0+8(FP),F0
l	l1+16(FP),F1
l	128a,F3;l	F2,F4;l	·gcf64_400921fb54442d18(SB),F2;a7:l	F4,F5;l	F3,F4;l	F5,F3;a8:A	J,80(E);Au	F4,F3,F3;R	aa;a9:l	·gcf64_400921fb54442d18(SB),F2;l$(1.0),F3;aa:l	F3,112a;A	80(E),J;A	J,96a;T$16,J,H;A	H,88a;Au	F1,F0,F4;l	F4,104a;l	·gcf64_401921fb54442d18(SB),F5;AJ	F4,F5,F0;l	F0,F;y$32,F,$31,F;A	H,80(E);C$1072243195,G;P	G,F;AS	ac;C$1044816030,L;P	L,F;AF	ab;l$(1.0),F0;R	aj;ab:l	f,F1;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0
C	m+0(FP),E
A	88a,H;A	96a,J;C$1072243195,G;l	·gcf64_400921fb54442d18(SB),F2;l	112a,F3;l	104a,F4;R	aj;ac:C$2146435072,L;P	L,F;Ad	ad;Aj	F0,F0,F5;R	ai;ad:C E,8a;l F0,16a;A H,24a;O ·gcasmFwdFn37864(SB);A 32a,E
C	m+0(FP),J
C	32(J),F;A	96a,G;T$8,G,L;D	L,L;A	88a,M;D	M,Q;u$3,E,V;l(F)(L),F1;l(F)(Q),F0;P$1,V;w	ag;P$2,V;w	af;P$3,V;j	ae;C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;R	ah;ae:C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;R	ah;af:C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;l	F0,H;AU$-9223372036854775808,H,H;l	H,F0;R	ah;ag:C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;l	F0,J;AU$-9223372036854775808,J,J;l	J,F0;ah:
C	m+0(FP),E
A	88a,H;A	96a,J;C$1072243195,G;l	·gcf64_400921fb54442d18(SB),F2;l	112a,F3;l	104a,F4;l	F0,F5;ai:l	F5,F0;aj:l	F0,120a;AJ	F4,F2,F2;l	F2,F;y$32,F,$31,F;A	H,80(E);P	G,F;AS	al;C$1044816030,H;P	H,F;AF	ak;l$(1.0),F1;R	ar;ak:l	F2,F0;l	f,F1;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0
C	m+0(FP),E
A	96a,J;l	112a,F3;l	F0,F1;l	120a,F0;R	ar;al:C$2146435072,G;P	G,F;Ad	am;Aj	F2,F2,F1;R	ar;am:l	F2,F0;C E,8a;l F0,16a;A H,24a;O ·gcasmFwdFn37864(SB);A 32a,E
C	m+0(FP),J
C	32(J),F;A	96a,G;T$8,G,L;D	L,L;A	88a,M;D	M,M;u$3,E,Q;l(F)(L),F1;l(F)(M),F0;P$1,Q;w	ap;P$2,Q;w	ao;P$3,Q;j	an;C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;R	aq;an:C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;R	aq;ao:C	J,E;C E,8a;As(F0,F1),16a;O ·gcasmFwdFn37863(SB);l 32a,F0;l	F0,H;AU$-9223372036854775808,H,H;l	H,F0;R	aq;ap:C	J,E;C$1,H;C E,8a;As(F0,F1),16a;A H,32a;O ·gcasmFwdFn37865(SB);l 40a,F0;l	F0,J;AU$-9223372036854775808,J,J;l	J,F0;aq:
C	m+0(FP),E
A	96a,J;l	112a,F3;l	F0,F1;l	120a,F0;ar:A	J,80(E);l	·gcf64_3fb47ae140000000(SB),F2;AJ	F2,F0,F2;l$(0.5),F4;AJ	F4,F1,F1;l	·gcf64_3fdae147a0000000(SB),F4;AK	F1,F4,F1;AK	F1,F2,F1;AJ	F1,F3,F0
l F0,r0+24(FP)
Y(X)

TEXT ·Fn2625(SB),$16-32
I
C m+0(FP),E
l l0+8(FP),F0
l l1+16(FP),F1
Aa$(0.0),F0;BPL	a0;l	F0,E;AU$-9223372036854775808,E,E;l	E,F0;a0:l$(0.5),F1;Aa	F1,F0;Af	a3;l$(1.5),F2;Aa	F2,F0;AS	a1;AJ	F0,F1,F1;AJ	F1,F0,F1;l$(-1.5),F2;AJ	F0,F2,F2;AK	F2,F1,F1;l$(1.125),F2;AK	F1,F2,F1;R	a2;a1:l	f,F1;a2:l	F1,F0
l F0,r0+24(FP)
Y(X)
a3:AJ	F0,F0,F1;l$(0.75),F2;Aj	F1,F2,F0
l F0,r0+24(FP)
Y(X)

TEXT ·Fn2653(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,G;A(F)(G),F;t	56(E),(L,M);r	M,F;AF	af;K	F<<4,L,F;t(F),(F,z);C	Ty0(SB),L;r	L,F;j	ae
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,48a;C(z),F;C	J,H;O(F)
C	m+0(FP),J
A	40(J),F;N	F,a3;AH$1,E;j	a0;C	f,E;R	a7;a0:C	32(J),F;C	48a,G;A(F)(G),F;t	56(J),(L,M);r	M,F;AF	ad;K	F<<4,L,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	ac;A	E,44a;C(z),F;C	J,E
A	l1+12(FP),H
O(F)
C	m+0(FP),J
A	40(J),F;N	F,a3;AH$1,E;j	a1;C	f,E;R	a7;a1:C	32(J),F;C	48a,G;A(F)(G),F;t	56(J),(L,M);r	M,F;AF	ab;K	F<<4,L,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	aa;A	E,40a;C(z),F;C	J,E
A	l1+12(FP),H
O(F)
C	m+0(FP),J
A	40(J),F;N	F,a3;AH$1,E;j	a2;C	f,E;R	a7;a2:C	32(J),F;C	48a,G;A(F)(G),F;t	56(J),(G,L);r	L,F;AF	a9;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	a8;A	E,36a;C(z),F;C	J,E
A	l1+12(FP),H
O(F)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:AH$1,E;j	a5;C	f,E;R	a7;a5:
A	l0+8(FP),H
N	H,a6;C$1,E;R	a7;a6:C	32(J),J;D	H,H;A	40a,F;Ac$8,F,F;A	36a,G;AI	G<<16,F,F;AI	E<<24,F,F;A	44a,G;AI	G,F,F;A	F,(J)(H);C$1,E;a7:
A E,r0+16(FP)
Y(X)
a8:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	F,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	F,E;C	Ty2(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);af:O	Tbnd(SB);AT$0

TEXT ·Fn26606(SB),$16-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),E;T$2,L,Q;D	Q,Q;AC(E)(Q),Q;C	f,V;R	a1;a0:K	J<<1,H,H;K$1,V,V;a1:P	V,G;w	a4;C	f,d;R	a3;a2:K	V<<1,M,W;D	W,W;AC(E)(W),W;K	L,d,c;D	c,c;AC(E)(c),c;K	W,c,g;K	Q,c,n;T	n,g,n;A	n,AA;AU	AA->31,n,n;T	AA->31,n,n;K	Q,Q,AA;T	AA,g,AA;A	AA,v;AU	v->31,AA,AA;T	v->31,AA,AA;K	Q,W,v;T	v,g,g;A	g,v;AU	v->31,g,g;T	v->31,g,g;K	H,d,v;D	v,v;K$2,d,d;P	n,AA;AB	LO,Q,c,c;P	AA,g;AB	HI,c,W,W;P	n,g;AB	HI,c,W,W;AG	W,(E)(v);a3:K	F,F,W;P	W,d;j	a2;R	a0;a4:
Y(X)

TEXT ·Fn26839(SB),$192-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),Q;K$2,H,V;C$4,H;R	a1;a0:A	G,84a;A	124a,L;T	G,L,H;C	F,E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;A	E,L;C	176a,M;K	M,L,L;C	160a,M;AG	L,(G)(M);A	84a,G;A	128a,L;K	L,G,H;C	F,E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E
C	m+0(FP),F
C	32(F),Q;A	E,G;C	176a,L;K	L,G,G;C	168a,L;AG	G,(Q)(L);A	96a,G
A	l1+12(FP),J
K	J<<1,G,V;A	88a,G;T$1,G,H;C	F,E
A	l2+16(FP),F
A	l3+20(FP),G
A	l4+24(FP),L
A	l5+28(FP),M
a1:U	H,a3;A	V,96a;A	H,88a;D	G,G;Z(Q)(G),G;D	F,F;Z(Q)(F),F;T$6,V,d;T$4,V,W;T$2,V,c;T$8,M,g;A	g,g;u$31,g,g;Ac	g,G,G;D	L,L;Z(Q)(L),L;D	d,d;C	d,168a;AC(Q)(d),d;A	d,80a;C$128,n;Ac	g,n,n;A	n,92a;T	n,d,AA;D	V,V;C	V,160a;AC(Q)(V),V;A	V,76a;T	V,d,v;A	v,q;T	n,V,s;Ac	g,L,L;D	W,W;C	W,152a;AC(Q)(W),W;T	W,d,d;A	d,AE;D	c,c;C	c,144a;AC(Q)(c),Q;T	Q,W,W;A	W,c;T	Q,V,Q;A	Q,V;AU	q->31,v,v;T	q->31,v,v;y$1,v,$31,v;AU	c->31,W,W;T	c->31,W,W;K	W<<1,v,W;A	W,140a;Ac	g,F,F;AU	AE->31,d,d;T	AE->31,d,d;A	d,136a;AU	V->31,Q,Q;T	V->31,Q,Q;A	Q,132a;A	n,Q;C	Q,176a;AG	G,G;A	G,72a;AG	AA,G;A	G,128a;AG	s,Q;A	Q,124a;T	Q,G,H;AG	L,G;A	G,120a;AG	F,F;A	F,68a;C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;C	152a,L;AC(G)(L),L;A	80a,M;T	L,M,M;A	M,Q;C	144a,V;AC(G)(V),G;A	76a,V;T	G,V,V;A	V,d;AU	Q->31,M,M;T	Q->31,M,M;AU	d->31,V,Q;T	d->31,Q,Q;A	92a,V;T	V,G,G;T	V,L,L;AG	G,G;A	G,116a;AG	L,L;A	L,112a;T	L,G,G;K	G<<1,G,G;A	120a,L;P	M,L;AD	GE,M;k	M,67a;P	Q,L;AD	GE,L;k	L,66a;u	M,L,L;P$0,L;AB	EQ,E,f,L;K	G,L,H;C	F,E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E;A	68a,F;A	140a,G;P	G,F;AD	GE,F;A	72a,G;A	136a,L;P	L,G;AD	GE,L;A	132a,M;P	M,G;AD	GE,G;u	L,G,G;u	F,G,F;C	f,G;T	F,G,F;u	E,F,F;A	F,108a;K$4,F,H
C	m+0(FP),E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E;A	E,104a;A	108a,F;K$3,F,H
C	m+0(FP),E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E;A	E,100a;A	104a,F;A	116a,G;T	F->3,G,H
C	m+0(FP),E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;A	E,L;C	176a,M;K	L,M,L;C	144a,M;AG	L,(G)(M);A	100a,G;A	112a,L;K	G->3,L,H;C	F,E
A	l5+28(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;A	E,L;C	176a,M;K	M,L,L;C	152a,Q;AG	L,(G)(Q);Z	67a,G;Z	66a,L;AY	L,G;w	a2;A	104a,G;Al$3,G,$29,G;K$1,G,G;Al$1,G,$31,G;R	a0;a2:C	f,G;R	a0;a3:
Y(X)

TEXT ·Fn26908(SB),$16-36
I
C m+0(FP),E
C l0+8(FP),H
A l1+16(FP),J
A l2+20(FP),F
A l3+24(FP),G
k(E),AN;C	H,L;C	f,M;a0:K$1,M,M;Ag$7,H,H;CBNZ	H,a0;C$4294967295,H;r	H,L;AS	a5;P$8,M;AS	a4;U	G,a3;U	F,a2;P	M,J;Ad	a1;C	32(E),J;C	f,E;R	a8;a1:C$-1,E;R	a6;a2:C$-1,E;R	a6;a3:C$-1,E;R	a6;a4:C$-1,E;R	a6;a5:C$-1,E;a6:
A E,r0+32(FP)
Y(X)
a7:u$127,L,H;K	F,E,Q;D	Q,Q;Ag$7,L,L;K$1,E,E;r$0,L;C$-128,V;AB	NE,V,f,d;AI	d,H,H;k	H,(J)(Q);a8:P	M,E;j	a7;D	G,H;A	M,(J)(H);C	f,E;R	a6

TEXT ·Fn26909(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;A(G)(F),F;K$8,H,L;D	L,L;A(G)(L),M;D	M,Q;K	Q>>3,F,F;K$4,H,Q;D	Q,Q;A(G)(Q),Q;P	F,Q;Af	a1;D	F,H;Z(G)(H),H;K$1,M,J;A	J,(G)(L);D	H,H;An	M,J;u$7,J,J;Ag	J,H,H;u$1,H,H;R	a4;a1:K$16,H,F;D	F,F;A(G)(F),F;U	F,a2;K$12,H,L;D	L,L;t	56(E),(M,Q);A(G)(L),H;r	Q,F;AF	a6;K	F<<4,M,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5
C	E,m+0(FP)
C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a3;C	f,E
A E,r0+16(FP)
Y(X)
a2:C	E,J;a3:C	J,E;C	f,H;a4:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AT$0;R	a7

TEXT ·Fn26943(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,J;A(F)(J),J;U	J,a0
A	H,l0+8(FP)
C	F,48a;A	J,40a;K$4,J,G;D	G,G;A(F)(G),G;C	·_consts+1160(SB),L;K	H,L,L;D	L,L;A	G,(F)(L);K$408,H,L;C	f,E;R	a3;a0:C$8,E;a1:
A E,r0+16(FP)
Y(X)
a2:A	L,44a;K$140,L,J;D	J,J;A	G,(F)(J);C(F)(Ah),J;K$92,L,G;D	G,G;C	J,(F)(G);K$120,M,J;D	J,J;A(F)(J),J;K$144,L,G;D	G,G;A	J,(F)(G);A(F)(v),J;K$31,J,J;u$-32,J,J;T	J,g,E;C$2,H;U H,gcasmdivs188;AH$1,H;w gcasmdivs188;Am H,E,E;B gcasmdivd188;gcasmdivs188:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd188:A	44a,J;K$84,J,F;D	F,F;A	36a,G;K$1,G,G;K$148,J,L;P$0,E;AB	GT,E,f,J;C	48a,M;A	J,(M)(F);C	·_consts+1160(SB),J
A	l0+8(FP),H
K	H,J,J;D	J,J;A(M)(J),J;C	M,F;C	G,E;C	J,G;A	40a,J;a3:P	E,G;AR	a5;A	E,36a;D	J,G;A(F)(G),M;K$128,M,Q;A	Q,(F)(G);K$64,M,G;D	G,G;A(F)(G),G;K$40,L,Q;D	Q,Q;A	G,(F)(Q);K$68,M,V;D	V,V;A(F)(V),V;K$44,L,d;D	d,d;A	V,(F)(d);K$72,M,W;D	W,W;A(F)(W),W;K$48,L,c;D	c,c;A	W,(F)(c);K$40,M,g;D	g,g;A(F)(g),g;K$16,L,n;D	n,n;A	g,(F)(n);K$44,M,n;D	n,n;A(F)(n),n;K$24,L,AA;D	AA,AA;A	n,(F)(AA);K$48,M,AA;D	AA,AA;C(F)(AA),AA;K$28,M,v;D	v,v;A(F)(v),q;D	L,s;A	q,(F)(s);K$32,M,s;D	s,s;A(F)(s),s;K$8,L,AE;D	AE,AE;A	s,(F)(AE);K$4,L,AE;D	AE,AE;K$12,L,AM;D	AM,AM;K$56,M,Ah;D	Ah,Ah;A(F)(Ah),Aq;K	q,Aq,q;D	q,q;u$31,Aq,Aq;Ag	Aq,q,q;A	q,(F)(AE);K$20,L,q;D	q,q;K$128,L,AE;D	AE,AE;K$60,M,Aq;D	Aq,Aq;A(F)(Aq),At;K	s,At,s;D	s,s;u$31,At,At;Ag	At,s,s;A	s,(F)(AM);A(F)(Ah),s;K	g,s,g;D	g,g;u$31,s,s;Ag	s,g,g;A	g,(F)(q);C	AA,(F)(AE);A(F)(Aq),g;K$28,L,AA;D	AA,AA;K	n,g,n;D	n,n;u$31,g,g;Ag	g,n,g;A	g,(F)(AA);K$76,M,g;D	g,g;A(F)(g),g;K$32,L,n;D	n,n;A	g,(F)(n);K$80,M,AA;D	AA,AA;A(F)(AA),AA;K$36,L,q;D	q,q;A	AA,(F)(q);K$4,M,s;D	s,s;A(F)(s),s;K$104,L,AE;D	AE,AE;A	s,(F)(AE);K$8,M,s;D	s,s;C(F)(s),s;K$108,L,AE;D	AE,AE;C	s,(F)(AE);K$20,M,s;D	s,s;C(F)(s),s;K$120,L,AE;D	AE,AE;C	s,(F)(AE);K$16,M,s;D	s,s;A(F)(s),s;K$116,L,AE;D	AE,AE;k	s,(F)(AE);K$1,M,s;D	s,s;Z(F)(s),s;AP$3,s,a4;C	f,G;R	a2;a4:y$1,W,$31,W;A	W,(F)(c);y$1,V,$31,V;A	V,(F)(d);y$1,G,$31,G;A	G,(F)(Q);Al$1,AA,$31,G;A	G,(F)(q);Al$1,g,$31,g;A	g,(F)(n);C$8,G;R	a2;a5:C	f,E;R	a1

TEXT ·Fn26951(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;T$16,G,L;A	L,80(E);D	J,J;A(F)(J),J;U	J,a2;C	·_consts+1168(SB),L;K	H,L,H;D	H,H;A(F)(H),H;U	H,a1;K$16,H,H;D	H,H;A(F)(H),H;D	H,H;A(F)(H),H;C	·_consts+1176(SB),L;K	H,L,L;D	L,L;T$4,G,M;T$8,G,Q;A(F)(L),L;N	L,a0;C$26612,L;K	H,L,L;C	f,V;R	a7;a0:C	·_consts+1184(SB),L;K	H,L,L;D	L,L;A(F)(L),L;D	M,M;A	L,(F)(M);C	·_consts+1192(SB),L;K	H,L,H;D	H,H;A(F)(H),H;D	Q,L;A	H,(F)(L);C$1,H;R	a4;a1:C$1,H;R	a3;a2:C$8,H;a3:A	G,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a4:N	H,a5;C$7,H;R	a3;a5:T$8,G,L;D	L,L;A(F)(L),L;T$4,G,M;D	M,M;A(F)(M),M;D	J,J;Ac$2,L,L;K	M<<18,L,L;A	L,(F)(J);C	f,H;R	a3;a6:D	M,W;A	d,(F)(W);K$4,L,L;K$1,V,V;a7:C	·_consts+1200(SB),d;K	H,d,d;D	d,d;A(F)(d),d;P	d,V;AO	a8;C	·_consts+1208(SB),d;K	H,d,d;D	d,d;A(F)(d),d;K$32,d,d;D	d,d;A(F)(d),d;D	L,W;A(F)(W),W;T$4,L,c;D	c,c;A(F)(c),c;T	c,W,W;AW	d,W,d;U	V,a6;D	M,W;A(F)(W),W;P	d,W;w	a6;C	f,H;R	a4;a8:C$26872,L;K	H,L,L;C	f,M;R	aa;a9:D	Q,V;A	d,(F)(V);K$4,L,L;K$1,M,M;aa:C	·_consts+1216(SB),V;K	H,V,V;D	V,V;A(F)(V),V;P	V,M;AD	GE,V;AO	ab;C	·_consts+1208(SB),d;K	H,d,d;D	d,d;A(F)(d),d;K$32,d,d;D	d,d;A(F)(d),d;D	L,W;A(F)(W),W;T$4,L,c;D	c,c;A(F)(c),c;T	c,W,W;AW	d,W,d;U	M,a9;D	Q,W;A(F)(W),W;P	d,W;w	a9;C	V,H;R	a4;ab:C	V,H;R	a4

TEXT ·Fn26987(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;K$4080,G,L;D	L,L;A(E)(L),L;T	J<<3,L,L;T$128,L,L;K$2,H,M;D	M,M;AG(E)(M),Q;K$4084,G,V;D	V,V;A(E)(V),V;K	J<<3,V,J;K$128,J,J;K$4088,G,V;D	V,V;D	H,H;K$4092,G,G;D	G,G;P	J,Q;AB	LT,Q,J,J;P	L,Q;AB	LT,L,J,J;AG	J,(E)(M);A(E)(V),J;T	F<<3,J,J;T$128,J,J;AG(E)(H),L;A(E)(G),G;K	F<<3,G,F;K$128,F,F;P	F,L;AB	LT,L,F,F;P	J,L;AB	LT,J,F,J;AG	J,(E)(H)
Y(X)

TEXT ·Fn26993(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;C	·_consts+1224(SB),J;K	H,J,J;D	J,J;A(E)(J),J;K$40,J,F;C$15988,G;K	G,H,G;C$1,L;R	a1;a0:D	G,Q;A	M,(E)(Q);K$1,L,L;K$4,G,G;a1:P$8,L;w	a7;T$1,L,M;u$255,M,M;P$7,M;Af	a2;C	f,M;R	a4;a2:K	L<<2,H,M;K$216,M,M;D	M,M;A(E)(M),M;AH$1,M;j	a3;C	f,M;R	a4;a3:K	M<<2,H,M;K$396,M,M;D	M,M;A(E)(M),M;a4:D	F,Q;A(E)(Q),Q;N	Q,a5;C	f,M;R	a0;a5:N	M,a6;C	f,M;R	a0;a6:K$4,M,M;D	M,M;A(E)(M),M;K$4,H,Q;D	Q,Q;A(E)(Q),Q;T	Q,M,M;K$44,J,Q;D	Q,Q;A(E)(Q),Q;u$31,Q,Q;C$1,V;Ac	Q,V,Q;T$1,Q,d;u	d,M,d;u	M,Q,M;T	M,d,M;P$0,M;AD	GT,M;R	a0;a7:
Y(X)

TEXT ·Fn27068(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;C	·_consts+1232(SB),J;K	H,J,J;D	J,J;A	f,(E)(J);C	·_consts+1240(SB),J;K	H,J,J;D	J,J;A(E)(J),J;U	J,a8;C	·_consts+1248(SB),J;K	H,J,J;D	J,J;A(E)(J),J;N	J,a0;C	·_consts+1256(SB),J;K	H,J,J;D	J,J;A(E)(J),J;P$0,J;AD	EQ,J;R	a1;a0:C	f,J;a1:C	·_consts+1264(SB),F;K	H,F,F;D	F,F;A(E)(F),F;U	F,a2;C	f,F;R	a4;a2:C	·_consts+1272(SB),F;K	H,F,F;D	F,F;A(E)(F),F;U	F,a3;C	f,F;R	a4;a3:C	·_consts+1280(SB),F;K	H,F,F;D	F,F;A(E)(F),F;P$0,F;AD	EQ,F;a4:C	·_consts+1288(SB),G;K	H,G,G;D	G,G;A(E)(G),G;U	G,a5;C	f,G;R	a7;a5:C	·_consts+1296(SB),G;K	H,G,G;D	G,G;A(E)(G),G;U	G,a6;C	f,G;R	a7;a6:C	·_consts+1304(SB),G;K	H,G,G;D	G,G;A(E)(G),G;P$0,G;AD	EQ,G;a7:C	·_consts+1232(SB),L;K	H,L,H;D	H,H;u	F,J,J;u	J,G,J;A	J,(E)(H);a8:
Y(X)

TEXT ·Fn27139(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;t	·_consts+1312(SB),(L,M);K	F<<2,L,L;D	L,L;K	F<<2,M,F;D	F,F;t	·_consts+1328(SB),(M,Q);K	M,G,G;D	G,G;Z(E)(G),G;K	Q,G,M;D	M,M;C	·_consts+1344(SB),Q;K	G,Q,G;D	G,G;Z(E)(G),G;A(E)(L),L;A(E)(F),F;Z(E)(M),M;R	a1;a0:D	J,Q;k	L,(E)(Q);K$1,J,J;T$1,G,G;a1:N	G,a0;R	a3;a2:D	H,J;k	F,(E)(J);K$1,H,H;T$1,M,M;a3:N	M,a2
Y(X)

TEXT ·Fn27196(SB),$64-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$4048,J,M;D	M,M;A(L)(M),Q;D	Q,Q;A(L)(Q),Q;K$155,Q,V;D	V,V;Z(L)(V),V;AP$7,V,a0;K$16,Q,Q;D	Q,Q;k(L)(Q),Q;P$0,Q;AV	a0
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C	M,48a;C	f,Q;R	a2;a0:
Y(X)
a1:K$1,Q,Q;a2:C	·_consts+1208(SB),V;K	H,V,V;D	V,V;A(L)(V),V;K$77,V,V;D	V,V;Z(L)(V),V;P$0,V;C$1,V;C$2,d;AB	NE,V,d,W;P	W,Q;AF	a0;U	Q,a3;K$12,J,W;D	W,W;Z(L)(W),W;P$1,W;j	a1;a3:A(L)(M),W;D	W,W;A(L)(W),W;K	W,Q,W;K$130,W,W;D	W,W;Z(L)(W),W;U	W,a1;t	56(E),(L,W);A	G,c;r	W,c;AF	a6;K	c<<4,L,L;t(L),(L,z);C	Ty8(SB),W;r	W,L;j	a5;A	Q,44a;C(z),G;C	J,H;C	Q,J;O(G)
C	m+0(FP),E
A	40(E),G;N	G,a4;C	32(E),L
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
C	48a,M;A	44a,Q;C$1,V;C$2,d;R	a1;a4:
Y(X)
a5:C	L,E;C	W,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AT$0

TEXT ·Fn27199(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$8,H,G;D	G,G;A(F)(G),G;K$8,J,L;D	L,L;A(F)(L),L;P	G,L;w	a0;C	f,H;R	a7;a0:D	H,G;A(F)(G),G;D	J,L;A(F)(L),L;P	G,L;w	a1;C	f,H;R	a7;a1:K$12,H,G;D	G,G;A(F)(G),G;K$12,J,L;D	L,L;A(F)(L),L;P	G,L;w	a2;C	f,H;R	a7;a2:K$4,H,G;D	G,G;A(F)(G),G;K$4,J,L;D	L,L;A(F)(L),L;P	G,L;w	a3;C	f,H;R	a7;a3:K$32,H,G;D	G,G;A(F)(G),G;K$32,J,L;D	L,L;A(F)(L),L;P	G,L;w	a4;C	f,H;R	a7;a4:K$36,H,G;D	G,G;A(F)(G),G;K$36,J,L;D	L,L;A(F)(L),L;P	G,L;w	a5;C	f,H;R	a7;a5:K$84,H,G;D	G,G;A(F)(G),G;K$84,J,L;D	L,L;A(F)(L),L;P	G,L;w	a6;C	f,H;R	a7;a6:K$140,J,J;D	J,J;A(F)(J),J;K$140,H,H;D	H,H;A(F)(H),H;EON	H,J,H;y$3,H,$1,H;a7:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn27274(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,J;A(F)(J),J;T$5,J,G;AH$4,G;AF	a0;C$8,E;R	a3;a0:K$2824,H,G;D	G,G;A(F)(G),G;C	·_consts+1352(SB),L;K	G,L,L;D	L,L;A(F)(L),L;U	L,a1;C$8,E;R	a3;a1:C	·_consts+1360(SB),L;K	G,L,L;D	L,L;A	J,(F)(L);K$228,G,L;D	L,L;A(F)(L),L;C	·_consts+1368(SB),M;K	L,M,L;D	L,L;A(F)(L),M;T$1,J,J;K$240,G,G;D	G,G;P	J,M;AB	LT,M,J,J;P$0,M;AB	GE,J,f,J;A	J,(F)(L);A(F)(G),J;U	J,a2;C	f,E;R	a3;a2:
C	E,m+0(FP)
C E,8a;A H,16a;O ·gcasmFwdFn27256(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a4;a3:
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn27378(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;t	·_consts+1376(SB),(F,G);K	H,F,F;D	F,F;A(J)(F),F;K	H,G,G;D	G,G;A(J)(G),G;P	F,G;AF	a1
A	H,l0+8(FP)
C	J,80a;D	H,F;A(J)(F),F;C	·_consts+1352(SB),L;K	F,L,L;D	L,L;A(J)(L),L;U	L,a0;P$0,G;AB	GT,G,f,F;A	F,56a;C	f,E;C	f,G;R	a3;a0:A	F,76a;t	·_consts+1408(SB),(F,G);K	H,F,F;D	F,F;A(J)(F),F;Al$1,F,$31,F;A	F,44a;K	H,G,F;D	F,F;A(J)(F),E;A	E,40a;C$3,H;U H,gcasmdivs192;AH$1,H;w gcasmdivs192;Am H,E,E;B gcasmdivd192;gcasmdivs192:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd192:A	44a,J;P	J,E;AD	LE,F;A	40a,G;P	J,G;AD	GE,J;AY	F,J;j	a1;C	·_consts+1424(SB),E
A	l0+8(FP),H
K	H,E,E;D	E,E;C	80a,H;C	f,(H)(E);t	·_consts+1432(SB),(E,J);A	76a,F;K	F,E,E;D	E,E;C(H)(E),E;K	F,J,J;D	J,J;C	E,(H)(J);C	·_consts+1448(SB),J;K	F,J,J;D	J,J;C	E,(H)(J);a1:
Y(X)
a2:C$13568,M;K	F,M,G;A	72a,M;K$1,M,E
A	l0+8(FP),H
C	L,J;A	56a,F;a3:P	F,E;w	a9;A	E,72a;A	G,64a;t	·_consts+1392(SB),(L,M);K	H,L,L;D	L,L;A(J)(L),L;A	L,52a;K	H,M,M;D	M,M;A(J)(M),M;A	M,68a;AW	M,E,Q;C$13568,V;AQ	V,L,Q,Q;AQ	V,Q,M,d;C$13044,W;T	W,d,W;D	W,W;A(J)(W),W;U	W,a4;C$13032,c;T	c,d,d;D	d,d;A(J)(d),d;N	d,a5;a4:K$536,Q,c;D	c,c;K$524,Q,Q;D	Q,Q;A(J)(c),d;A(J)(Q),W;a5:A	d,48a;A	W,60a;C	W,E;C$3,H;U H,gcasmdivs512;AH$1,H;w gcasmdivs512;Am H,E,E;B gcasmdivd512;gcasmdivs512:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd512:A	48a,J;Al$1,J,$31,J;P	J,E;AD	LE,F;A	60a,G;P	J,G;AD	GE,J;AY	F,J;w	a6;A	64a,F;C	80a,L;R	a2;a6:A	52a,J;A	64a,F;A	68a,G;AQ	F,J,G,J;P$0,G;AB	GT,G,f,G;C	80a,L;R	a8;a7:K$588,J,M;D	M,M;C	f,(L)(M);t	·_consts+1456(SB),(M,Q);K	M,J,M;D	M,M;C(L)(M),M;K	Q,J,Q;D	Q,Q;C	M,(L)(Q);C	·_consts+1472(SB),Q;K	Q,J,Q;D	Q,Q;C	M,(L)(Q);C$13568,M;K	J,M,J;T$1,G,G;a8:N	G,a7;R	a2;a9:
Y(X)

TEXT ·Fn27424(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),E;D	H,G;AG(E)(G),G;K	J<<1,H,L;D	L,L;AG(E)(L),L;T	L,G,M;A	M,Q;Al$1,M,$31,M;K	J<<2,H,V;D	V,V;AG(E)(V),V;K	J,J,J;K	J<<1,J,J;K	J,H,H;D	H,H;AG(E)(H),H;T	H,V,J;A	J,d;Al$1,J,$31,J;T	d->1,M,M;K$6,F,d;D	d,d;AG	M,(E)(d);K	G,L,G;A	G,L;Al$1,G,$31,G;K	V,H,H;A	H,M;Al$1,H,$31,H;T	M->1,G,G;K$4,F,M;D	M,M;AG	G,(E)(M);K	Q->1,J,J;K$2,F,G;D	G,G;AG	J,(E)(G);K	L->1,H,H;D	F,J;AG	H,(E)(J)
Y(X)

TEXT ·Fn2743(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),E;K$8,H,M;D	M,M;A(E)(M),M;T$1,M,M;C	·_consts+120(SB),Q;K	H,Q,Q;D	Q,Q;K$4,H,V;D	V,V;P$0,L;AB	GT,L,f,L;P	M,L;AB	LT,L,M,L;A	L,(E)(Q);A(E)(V),L;T$1,L,L;C	·_consts+128(SB),Q;K	H,Q,Q;D	Q,Q;P$0,G;AB	GT,G,f,G;P	L,G;AB	LT,G,L,G;A	G,(E)(Q);C	·_consts+136(SB),G;K	H,G,G;D	G,G;P$0,F;AB	GT,F,f,F;P	M,F;AB	LT,F,M,F;A	F,(E)(G);C	·_consts+144(SB),F;K	H,F,H;D	H,H;P$0,J;AB	GT,J,f,J;P	L,J;AB	LT,J,L,J;A	J,(E)(H)
Y(X)

TEXT ·Fn27434(SB),$16-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),E;P$0,L;AB	GT,L,f,L;P$0,G;AB	GT,G,f,G;C	f,Q;R	a1;a0:A	M,V;u$31,V,V;K	Q<<1,H,W;D	W,W;AG	d,d;ASR	V,d,V;AG	V,(E)(W);K	J,F,J;K$1,Q,Q;a1:P	L,Q;w	a4;C	f,V;C	f,d;R	a3;a2:K	V,J,W;D	W,W;Z(E)(W),W;K	d,W,d;K$1,V,V;a3:P	G,V;j	a2;R	a0;a4:
Y(X)

TEXT ·Fn27521(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),M;C	·_consts+1480(SB),Q;K	H,Q,Q;D	Q,Q;Z(M)(Q),Q;U	Q,a0;K	F<<2,H,Q;C	·_consts+1488(SB),V;K	Q,V,Q;D	Q,Q;Z(M)(Q),Q;AL$6,Q,a0;C$1,E;R	a6;a0:K$4056,J,Q;D	Q,Q;K$4060,J,V;D	V,V;A(M)(Q),Q;A(M)(V),V;U	V,a1;K$132,V,V;D	V,V;Z(M)(V),V;R	a2;a1:C	f,V;a2:K$132,G,d;D	d,d;C	·_consts+1496(SB),W;K	J,W,W;D	W,W;Z(M)(d),d;A(M)(W),W;U	Q,a3;K$132,Q,Q;D	Q,Q;Z(M)(Q),M;R	a4;a3:C	f,M;a4:
C	E,m+0(FP)
A	L,l4+24(FP)
k	d,75a;C	d,J;A	J,80a;K	M,M,M;K	M<<1,M,M;K	W,M,M;K	V,V,Q;K	Q<<1,Q,Q;K	Q,M,M;A	M,84a;C$11870,Q;K	M,Q,F;A	F,76a;K$16,L,H;C$2,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn27472(SB)
C	m+0(FP),L
C	32(L),L
A	l4+24(FP),M
K$48,M,M;D	M,M;Z(L)(M),M;U	M,a5;C	·_consts+1504(SB),H;A	84a,J;K	J,H,H;D	H,H;AC(L)(H),H;y$4,H,$28,G;K$4,G,G;Z	75a,M;A	76a,F;C	f,E;R	a8;a5:A	80a,E;a6:
A E,r0+32(FP)
Y(X)
a7:K$1,E,E;K$2,F,F;a8:D	F,Q;AC(L)(Q),V;k	M,d;P	d,E;AO	a9;C$32768,d;T	V,d,W;A	W,W;A	G,c;u$31,c,c;ASR	c,W,W;K	V,W,V;R	aa;a9:D	V,d;A	G,W;u$31,W,W;Ag	W,d,d;T	d,V,V;C$32768,d;aa:AG	V,(L)(Q);N	E,a7;C	·_consts+1504(SB),F;K	J,F,J;D	J,J;AC(L)(J),F;P$32,H;AD	LO,H;K	F,H,H;AG	H,(L)(J);R	a5

TEXT ·Fn27527(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),E;t	·_consts+1512(SB),(G,L);K	J,G,G;D	G,G;A(E)(G),G;D	G,G;A(E)(G),G;K$2,G,M;D	M,M;Z(E)(M),M;K$155,G,Q;D	Q,Q;AC(E)(Q),Q;T$21,M,M;u$255,M,M;y$4,Q,$2,Q;K	J,L,J;D	J,J;K$17,G,L;D	L,L;k(E)(L),L;A(E)(J),J;P$2,M;AD	LO,M;K	M,Q,M;P$0,L;AR	a2;U	F,a0;C$4,F;R	a1;a0:C	f,F;a1:K	M<<3,J,J;K	J,F,J;R	a4;a2:K$16,G,F;D	F,F;K$40,J,G;D	G,G;Z(E)(G),G;k(E)(F),F;P	M,G;Af	a3;K	M<<3,J,J;R	a4;a3:K	F<<2,J,F;K$44,F,J;a4:D	J,J;A(E)(J),J;D	H,H;A	J,(E)(H)
Y(X)

TEXT ·Fn27535(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;t	·_consts+1528(SB),(L,M);K	F<<2,L,L;D	L,L;K	F<<2,M,F;D	F,F;t	·_consts+1544(SB),(M,Q);K	M,G,G;D	G,G;Z(E)(G),G;K	Q,G,M;D	M,M;C	·_consts+1560(SB),Q;K	G,Q,G;D	G,G;Z(E)(G),G;A(E)(L),L;A(E)(F),F;Z(E)(M),M;R	a1;a0:D	J,Q;k	L,(E)(Q);K$1,J,J;T$1,G,G;a1:N	G,a0;R	a3;a2:D	H,J;k	F,(E)(J);K$1,H,H;T$1,M,M;a3:N	M,a2
Y(X)

TEXT ·Fn27595(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;C	·_consts+1224(SB),G;K	H,G,G;D	G,G;A(F)(G),G;K$77,G,G;D	G,G;Z(F)(G),G;P$0,G;C$72,G;C$216,L;AB	NE,G,L,G;A	G,64a;C	f,L;R	a1;a0:K$72,M,L;C	J,E
A	l0+8(FP),H
C	Q,J;A	64a,G;a1:P	G,L;w	a7;A	L,68a;U	L,a2;C	·_consts+1224(SB),M;K	H,M,M;D	M,M;A(F)(M),M;K$100,M,Q;D	Q,Q;A(F)(Q),Q;K$96,M,M;D	M,M;A(F)(M),F;K	F,Q,F;R	a3;a2:C	f,F;a3:A	F,J;u$31,J,J;C$16384,F;Ag	J,F,J;K	J,J,J;K$35,J,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;N	E,a4;C	f,L;R	a5;a4:K$35,E,L;u$-32,L,L;T$4,L,M;D	M,M;A	E,(F)(M);a5:A	68a,M
A	l1+12(FP),Q
K	Q,M,V;D	V,V;A	L,(F)(V);N	L,a0
A	l0+8(FP),L
K$44,L,L;D	L,L;A(F)(L),H;C	J,E;C$2,J;C$8867072,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn26098(SB)
C	m+0(FP),E
A	40(E),L;N	L,a6;C	32(E),F;C	E,J;A	68a,M
A	l1+12(FP),Q
R	a0;a6:
Y(X)
a7:
Y(X)

TEXT ·Fn27658(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;C$4160,W;T	W,d,W;C	32(E),c;A	W,80(E);T$2112,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$32,v,H;K$64,g,g;K$1,AA,AA;a1:P$33,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$64,v;j	a2;R	a0;a4:T$3136,d,AA;C	AA,H;C	f,J;R	a6;a5:K$32,AA,AA;K$1,J,J;a6:P$32,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$64,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$32,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$32,W,W;K$32,V,V;K$32,H,H;K$1,F,F;ab:P$32,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$32,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$32,J;C	L,F;C	M,G;C	J,L;C	J,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>10,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27661(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$2112,d,W;C	32(E),c;A	W,80(E);T$1088,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$32,v,H;K$64,g,g;K$1,AA,AA;a1:P$17,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$64,v;j	a2;R	a0;a4:T$1600,d,AA;C	AA,H;C	f,J;R	a6;a5:K$32,AA,AA;K$1,J,J;a6:P$16,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$64,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$32,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$32,W,W;K$32,V,V;K$32,H,H;K$1,F,F;ab:P$16,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$32,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$32,J;C	L,F;C	M,G;C	J,L;C$16,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>9,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27664(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$2080,d,W;C	32(E),c;A	W,80(E);T$1056,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$16,v,H;K$32,g,g;K$1,AA,AA;a1:P$33,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$32,v;j	a2;R	a0;a4:T$1568,d,AA;C	AA,H;C	f,J;R	a6;a5:K$16,AA,AA;K$1,J,J;a6:P$32,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$32,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$16,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$16,W,W;K$16,V,V;K$16,H,H;K$1,F,F;ab:P$32,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$16,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$16,J;C	L,F;C	M,G;C	J,L;C$32,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>9,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27667(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$1056,d,W;C	32(E),c;A	W,80(E);T$544,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$16,v,H;K$32,g,g;K$1,AA,AA;a1:P$17,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$32,v;j	a2;R	a0;a4:T$800,d,AA;C	AA,H;C	f,J;R	a6;a5:K$16,AA,AA;K$1,J,J;a6:P$16,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$32,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$16,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$16,W,W;K$16,V,V;K$16,H,H;K$1,F,F;ab:P$16,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$16,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$16,J;C	L,F;C	M,G;C	J,L;C	J,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>8,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27670(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$544,d,W;C	32(E),c;A	W,80(E);T$288,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$16,v,H;K$32,g,g;K$1,AA,AA;a1:P$9,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$32,v;j	a2;R	a0;a4:T$416,d,AA;C	AA,H;C	f,J;R	a6;a5:K$16,AA,AA;K$1,J,J;a6:P$8,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$32,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$16,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$16,W,W;K$16,V,V;K$16,H,H;K$1,F,F;ab:P$8,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$16,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$16,J;C	L,F;C	M,G;C	J,L;C$8,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>7,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27673(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$528,d,W;C	32(E),c;A	W,80(E);T$272,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$8,v,H;K$16,g,g;K$1,AA,AA;a1:P$17,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$16,v;j	a2;R	a0;a4:T$400,d,AA;C	AA,H;C	f,J;R	a6;a5:K$8,AA,AA;K$1,J,J;a6:P$16,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$16,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$8,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$8,W,W;K$8,V,V;K$8,H,H;K$1,F,F;ab:P$16,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$8,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$8,J;C	L,F;C	M,G;C	J,L;C$16,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>7,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27676(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$272,d,W;C	32(E),c;A	W,80(E);T$144,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$8,v,H;K$16,g,g;K$1,AA,AA;a1:P$9,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$16,v;j	a2;R	a0;a4:T$208,d,AA;C	AA,H;C	f,J;R	a6;a5:K$8,AA,AA;K$1,J,J;a6:P$8,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$16,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$8,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$8,W,W;K$8,V,V;K$8,H,H;K$1,F,F;ab:P$8,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$8,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$8,J;C	L,F;C	M,G;C	J,L;C	J,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>6,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27679(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$144,d,W;C	32(E),c;A	W,80(E);T$80,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$8,v,H;K$16,g,g;K$1,AA,AA;a1:P$5,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$16,v;j	a2;R	a0;a4:T$112,d,AA;C	AA,H;C	f,J;R	a6;a5:K$8,AA,AA;K$1,J,J;a6:P$4,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$16,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$8,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$8,W,W;K$8,V,V;K$8,H,H;K$1,F,F;ab:P$4,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$8,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$8,J;C	L,F;C	M,G;C	J,L;C$4,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>5,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27682(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$144,d,W;C	32(E),c;A	W,80(E);T$80,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$4,v,H;K$8,g,g;K$1,AA,AA;a1:P$9,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$8,v;j	a2;R	a0;a4:T$112,d,AA;C	AA,H;C	f,J;R	a6;a5:K$4,AA,AA;K$1,J,J;a6:P$8,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$8,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$4,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$4,W,W;K$4,V,V;K$4,H,H;K$1,F,F;ab:P$8,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$4,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$4,J;C	L,F;C	M,G;C	J,L;C$8,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>5,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27685(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$80,d,W;C	32(E),c;A	W,80(E);T$48,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$4,v,H;K$8,g,g;K$1,AA,AA;a1:P$5,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$8,v;j	a2;R	a0;a4:T$64,d,AA;C	AA,H;C	f,J;R	a6;a5:K$4,AA,AA;K$1,J,J;a6:P$4,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$8,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$4,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$4,W,W;K$4,V,V;K$4,H,H;K$1,F,F;ab:P$4,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$4,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$4,J;C	L,F;C	M,G;C	J,L;C	J,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>4,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27688(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$272,d,W;C	32(E),c;A	W,80(E);T$144,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$4,v,H;K$8,g,g;K$1,AA,AA;a1:P$17,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$8,v;j	a2;R	a0;a4:T$208,d,AA;C	AA,H;C	f,J;R	a6;a5:K$4,AA,AA;K$1,J,J;a6:P$16,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$8,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$4,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$4,W,W;K$4,V,V;K$4,H,H;K$1,F,F;ab:P$16,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$4,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$4,J;C	L,F;C	M,G;C	J,L;C$16,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>6,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27691(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$288,d,W;C	32(E),c;A	W,80(E);T$160,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$16,v,H;K$32,g,g;K$1,AA,AA;a1:P$5,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$32,v;j	a2;R	a0;a4:T$224,d,AA;C	AA,H;C	f,J;R	a6;a5:K$16,AA,AA;K$1,J,J;a6:P$4,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$32,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$16,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$16,W,W;K$16,V,V;K$16,H,H;K$1,F,F;ab:P$4,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$16,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$16,J;C	L,F;C	M,G;C	J,L;C$4,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>6,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27694(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$1040,d,W;C	32(E),c;A	W,80(E);T$528,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$8,v,H;K$16,g,g;K$1,AA,AA;a1:P$33,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$16,v;j	a2;R	a0;a4:T$784,d,AA;C	AA,H;C	f,J;R	a6;a5:K$8,AA,AA;K$1,J,J;a6:P$32,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$16,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$8,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$8,W,W;K$8,V,V;K$8,H,H;K$1,F,F;ab:P$32,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$8,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$8,J;C	L,F;C	M,G;C	J,L;C$32,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>8,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn27697(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
A	80(E),d;T$1088,d,W;C	32(E),c;A	W,80(E);T$576,d,g;C	g,n;C	f,AA;R	a1;a0:K	H,J,v;T$32,v,H;K$64,g,g;K$1,AA,AA;a1:P$9,AA;w	a4;C	f,v;R	a3;a2:t	·_consts+1568(SB),(q,s);K	F<<1,q,q;D	q,q;Z(c)(q),q;D	H,AE;Z(c)(AE),AE;K	F<<1,s,s;D	s,s;Z(c)(s),s;AW	q,AE,q;K	v,g,AE;D	AE,AE;K$1,H,H;D	H,AM;Z(c)(AM),AM;AQ	AM,q,s,q;K$64,q,q;y$7,q,$25,q;AG	q,(c)(AE);K$2,v,v;a3:P$64,v;j	a2;R	a0;a4:T$832,d,AA;C	AA,H;C	f,J;R	a6;a5:K$32,AA,AA;K$1,J,J;a6:P$8,J;w	a9;C	f,F;R	a8;a7:D	n,g;AC(c)(g),g;t	·_consts+1568(SB),(v,q);K	G<<1,v,v;D	v,v;Z(c)(v),v;K$64,n,s;D	s,s;AC(c)(s),s;K	G<<1,q,q;D	q,q;Z(c)(q),q;AW	v,g,g;AQ	s,g,q,g;K$64,g,g;y$7,g,$25,g;K	F,AA,v;D	v,v;k	g,(c)(v);K$2,n,n;K$1,F,F;a8:P$32,F;j	a7;R	a5;a9:C	W,J;C	f,F;R	ab;aa:K$32,W,W;K$32,V,V;K$32,H,H;K$1,F,F;ab:P$8,F;w	ae;C	f,G;R	ad;ac:K	V,G,g;D	g,g;Z(c)(g),g;K	H,G,n;D	n,n;Z(c)(n),n;K	n,g,g;K$1,g,g;y$1,g,$31,g;K	W,G,n;D	n,n;k	g,(c)(n);K$1,G,G;ad:P$32,G;j	ac;R	aa;ae:
C	E,m+0(FP)
A	Q,l6+32(FP)
A	d,100a;A	80(E),d;A	d,96a;T$16,d,W;A	W,80(E);T$4,d,V;C	J,H;C$32,J;C	L,F;C	M,G;C	J,L;C$8,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn27634(SB)
C	m+0(FP),d
C	32(d),W;A	96a,c;T$4,c,c;D	c,c;A(W)(c),c
A	l6+32(FP),g
D	g,g;A(W)(g),W;A	100a,g;A	g,80(d);Ak	c,c,d;T	d>>8,W,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn282(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,H;D	H,H;A(F)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
Y(X)
a0:
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn166(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;U	E,a4;C	32(H),J;D	E,F;A(J)(F),J;A	J,68a;C	H,E;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E;A	E,76a;K$28,E,J;u$-8,J,H
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:
Y(X)
a2:C	32(J),G;K$16,E,L;D	L,L;A	76a,F;A	F,(G)(L);K$8,E,L;D	L,L;C	f,(G)(L);D	E,L;C$94489280513,M;C	M,(G)(L);U	F,a3;A	E,72a;C	G,80a;K$20,E,H;C	J,E;A	68a,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	72a,E;A	76a,F;C	80a,G;a3:
A	l1+12(FP),H
K$8,H,J;D	J,J;C$262,L;A	L,(G)(J);D	H,H;A	E,(G)(H);K	F,E,E;K$20,E,E;D	E,E;k	f,(G)(E);a4:
Y(X)

TEXT ·Fn2851(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),E;D	H,H;A(E)(H),G;y$16,G,$16,L;u$65535,G,G;N	F,a2;a0:D	G,J;D	L,F;C$2147975281,M;Ak	M,J,J;Ag$47,J,J;C$65521,Q;Az	Q,G,J,J;Ak	M,F,F;Ag$47,F,F;Az	F,L,Q,F;AI	F<<16,J,J;A	J,(E)(H)
Y(X)
a1:T$1,F,F;K$1,J,J;a2:D	J,M;Z(E)(M),M;K	G,M,G;K	L,G,L;C$2147483647,M;P	M,L;Ad	a3;D	L,M;D	G,Q;C$2147975281,V;Ak	V,M,M;Ag$47,M,M;Ak	V,Q,Q;Ag$47,Q,Q;C$65521,V;Az	M,L,V,L;Az	V,G,Q,G;R	a4;a3:C$65521,V;a4:P$1,F;j	a1;R	a0

TEXT ·Fn28574(SB),$16-40
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),Q;P$0,M;AB	GT,M,f,M;P$0,L;AB	GT,L,f,L;C	f,E;C	f,V;R	a1;a0:K	H,J,H;K	F,G,F;K$1,E,E;a1:P	M,E;w	a4;C	f,d;R	a3;a2:K	H,d,W;D	W,W;Z(Q)(W),W;K	F,d,c;D	c,c;Z(Q)(c),c;T	c,W,W;AW	W,W,W;D	W,W;K	W,V,V;K$1,d,d;a3:P	L,d;j	a2;R	a0;a4:C	V,E
C E,r0+32(FP)
Y(X)

TEXT ·Fn29052(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;C	G,32a;K$7,F,F;Al$2,F,$30,F;K$12,H,L;D	L,L;u$-2,F,M;A	M,(G)(L);K$7,J,J;Al$2,J,$30,J;K$16,H,L;D	L,L;u$-2,J,M;A	M,(G)(L);K$30,J,L;u$-32,L,L;K$44,H,M;D	M,M;A	L,(G)(M);K$2,J,J;Al$2,J,$30,J;K$4,H,M;D	M,M;A	J,(G)(M);K$2,F,F;Al$2,F,$30,F;D	H,M;A	F,(G)(M);K$8,H,M;D	M,M;AW	F,J,J;A	J,(G)(M);K$32,H,J;D	J,J;Z(G)(J),J;C	·_consts+1584(SB),F;K	J,F,J;D	J,J;Z(G)(J),H;K	H,L,J;T$1,J,E;U H,gcasmdivs196;AH$1,H;w gcasmdivs196;Am H,E,E;B gcasmdivd196;gcasmdivs196:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd196:
A	l0+8(FP),J
K$28,J,J;D	J,J;C	32a,F;A	E,(F)(J)
Y(X)

TEXT ·Fn29094(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;K	J<<2,H,L;C	·_consts+1592(SB),M;K	L,M,L;D	L,L;A(G)(L),L;P$2,L;AO	a0;C	f,H;R	af;a0:P$8,J;w	aa;C	·_consts+1600(SB),J;K	J,H,J;D	J,J;A(G)(J),J;K$67,J,F;D	F,F;Z(G)(F),F;N	F,a1;C	f,F;R	a3;a1:C	·_consts+1608(SB),F;K	H,F,F;D	F,F;Z(G)(F),F;U	F,a2;C	f,F;R	a3;a2:C	·_consts+1616(SB),F;K	F,H,F;D	F,F;A(G)(F),F;P$0,F;AD	EQ,F;a3:N	F,a4;C	f,H;R	af;a4:D	H,F;A(G)(F),F;C	·_consts+1640(SB),L;K	F,L,F;D	F,F;A(G)(F),F;U	F,a5;C	f,H;R	af;a5:K$68,J,J;D	J,J;Z(G)(J),J;N	J,a6;C	f,J;R	a8;a6:C	·_consts+1624(SB),J;K	J,H,J;D	J,J;Z(G)(J),J;U	J,a7;C	f,J;R	a8;a7:C	·_consts+1616(SB),J;K	J,H,J;D	J,J;A(G)(J),J;P$0,J;AD	EQ,J;a8:U	J,a9;C	f,H;R	af;a9:t	·_consts+1648(SB),(J,F);K	H,J,J;D	J,J;A(G)(J),J;K	H,F,H;D	H,H;A(G)(H),H;P	J,H;AD	EQ,E
A E,r0+24(FP)
Y(X)
aa:C	·_consts+1600(SB),J;K	J,H,J;D	J,J;A(G)(J),J;K$68,J,J;D	J,J;Z(G)(J),J;N	J,ab;C	f,J;R	ad;ab:C	·_consts+1624(SB),J;K	J,H,J;D	J,J;Z(G)(J),J;U	J,ac;C	f,J;R	ad;ac:C	·_consts+1616(SB),J;K	J,H,J;D	J,J;A(G)(J),J;P$0,J;AD	EQ,J;ad:N	J,ae;C	f,H;R	af;ae:C$44,J;AQ	F,H,J,H;C	·_consts+1632(SB),J;K	H,J,H;D	H,H;A(G)(H),H;P$0,H;AD	NE,H;af:C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn29194(SB),$16-20
I
C m+0(FP),E
l l0+8(FP),F0
A l1+16(FP),H
C	32(E),J;A	80(E),F;T$32,F,G;A	G,80(E);T$8,F,L;D	L,L;T$16,F,M;D	M,M;T$24,F,Q;D	Q,Q;D	G,G;AJ	F0,F0,F1;AJ	F1,F0,F2;l$(-0.5),F3;AJ	F1,F3,F4;l$(0.5),F5;AJ	F2,F5,F6;AK	F4,F6,F4;l$(-1.5),F6;AJ	F2,F6,F6;AJ	F0,F5,F5;AK	F1,F1,F7;AK	F7,F5,F5;AK	F5,F6,F5;l$(1.5),F6;AJ	F2,F6,F6;l$(-2.5),F7;AJ	F1,F7,F7;l$(1.0),F8;AK	F7,F8,F7;AK	F6,F7,F6;AJ	F3,F2,F2;AJ	F0,F3,F0;AK	F1,F0,F0;AK	F0,F2,F0;l	·gcf64_40d0000000000000(SB),F1;AJ	F0,F1,F2;BD	F2,F2;l	F4,(J)(L);l	F5,(J)(M);l	F6,(J)(Q);l	F0,(J)(G);Aa	F2,F2;w	a0;C	f,G;R	a3;a0:l	·gcf64_c1e0000000000000(SB),F0;Aa	F0,F2;AS	a1;C$-2147483648,G;R	a3;a1:l	·gcf64_41e0000000000000(SB),F3;Aa	F2,F3;AS	a2;C$2147483647,G;R	a3;a2:BB	F2,G;a3:D	H,V;A	G,(J)(V);l(J)(Q),F0;AJ	F1,F0,F0;BD	F0,F0;Aa	F0,F0;w	a4;C	f,G;R	a7;a4:l	·gcf64_c1e0000000000000(SB),F2;Aa	F2,F0;AS	a5;C$-2147483648,G;R	a7;a5:l	·gcf64_41e0000000000000(SB),F3;Aa	F0,F3;AS	a6;C$2147483647,G;R	a7;a6:BB	F0,G;a7:K$4,H,Q;D	Q,Q;A	G,(J)(Q);l(J)(M),F0;AJ	F1,F0,F0;BD	F0,F0;Aa	F0,F0;w	a8;C	f,G;R	ab;a8:l	·gcf64_c1e0000000000000(SB),F2;Aa	F2,F0;AS	a9;C$-2147483648,G;R	ab;a9:l	·gcf64_41e0000000000000(SB),F3;Aa	F0,F3;AS	aa;C$2147483647,G;R	ab;aa:BB	F0,G;ab:K$8,H,M;D	M,M;A	G,(J)(M);l(J)(L),F0;AJ	F1,F0,F0;BD	F0,F0;Aa	F0,F0;w	ac;C	f,G;R	af;ac:l	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	ad;C$-2147483648,G;R	af;ad:l	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	ae;C$2147483647,G;R	af;ae:BB	F0,G;af:K$12,H,H;D	H,H;A	G,(J)(H);A	F,80(E)
Y(X)

TEXT ·Fn29269(SB),$64-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),d;K$16,H,W;D	W,W;K$16,J,c;D	c,c;D	J,g;K$4,H,n;D	n,n;K$20,H,AA;D	AA,AA;A(d)(W),L;A(d)(c),J;A(d)(g),W;A(d)(n),c;A(d)(AA),M;U	M,a0;K$24,H,g;D	g,g;K$28,H,n;D	n,n;K$36,c,c;D	c,c;A(d)(c),c;t	56(E),(AA,v);A(d)(g),Q;A(d)(n),V;r	v,c;AF	a9;K	c<<4,AA,d;t(d),(d,z);C	Ty13(SB),H;r	H,d;j	a8;C(z),d;C	W,H;O(d)
C	m+0(FP),d
A	40(d),d;N	d,a2
A E,r0+24(FP)
Y(X)
a0:U	L,a1;K$8,c,M;D	M,M;A(d)(M),M;t	56(E),(Q,V);r	V,M;AF	a7;K	M<<4,Q,M;t(M),(M,z);C	Ty11(SB),H;r	H,M;j	a6;C(z),M;C	W,H;O(M)
C	m+0(FP),M
A	40(M),M;N	M,a2
A E,r0+24(FP)
Y(X)
a1:K$132,H,L;D	L,L;A(d)(L),L;t	56(E),(M,Q);r	Q,L;AF	a5;K	L<<4,M,L;t(L),(L,z);C	Ty6(SB),H;r	H,L;j	a4;C(z),L;C	W,H;O(L)
C	m+0(FP),L
A	40(L),L;U	L,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:
A E,r0+24(FP)
Y(X)
a4:C	L,E;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:C	M,E;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	d,E;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);AT$0

TEXT ·Fn29392(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;t	·_consts+1664(SB),(L,M);K	F<<2,L,L;D	L,L;K	F<<2,M,F;D	F,F;t	·_consts+1680(SB),(M,Q);K	M,G,G;D	G,G;Z(E)(G),G;K	Q,G,M;D	M,M;C	·_consts+1696(SB),Q;K	G,Q,G;D	G,G;Z(E)(G),G;A(E)(L),L;A(E)(F),F;Z(E)(M),M;R	a1;a0:D	J,Q;k	L,(E)(Q);K$1,J,J;T$1,G,G;a1:N	G,a0;R	a3;a2:D	H,J;k	F,(E)(J);K$1,H,H;T$1,M,M;a3:N	M,a2
Y(X)

TEXT ·Fn29401(SB),$176-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;C	f,M;R	a1;a0:K$1044,G,G;K$1,M,M;a1:P$4,M;w	ab;P	M,F;w	a0;K$52,J,Q;D	Q,Q;A(L)(Q),Q;A	M,V;u$31,V,V;C$1,d;Ac	V,d,V;AY	V,Q;w	a0;K$56,J,Q;D	Q,Q;A(L)(Q),Q;P$0,Q;AV	a2;K$4,H,V;D	V,V;A(L)(V),Q;a2:A	M,112a;A	Q,116a;A	G,120a;K$8,H,V;D	V,V;C	V,152a;A(L)(V),W;K$12,H,c;D	c,c;C	c,144a;A(L)(c),g;AW	W,g,n;AW	n,Q,AA;D	G,v;A(L)(v),q;P	AA,q;AO	a3;A	W,100a;A	g,80a;A	n,76a;A	AA,96a;C	v,136a;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn29400(SB);A	96a,J;Ac$2,J,H;A	120a,J;K$20,J,J;D	J,J;C	J,128a
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn26112(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;C	128a,G;A	E,(F)(G);U	E,a4;C	136a,G;A	96a,M;A	M,(F)(G);C	J,E
A	l0+8(FP),H
A	l1+12(FP),J
A	120a,G;A	112a,M;A	116a,Q;C	152a,V;C$1,d;A	100a,W;C	144a,c;A	80a,g;A	76a,n;C	F,L
A	l2+16(FP),F
a3:K$16,G,AA;D	AA,AA;A	W,(L)(AA);K$12,G,AA;D	AA,AA;A	g,(L)(AA);K$8,G,g;D	g,g;A	W,(L)(g);K$4,G,W;D	W,W;A	Q,(L)(W);Ac$2,n,W;K$24,G,g;P$1,Q;AB	LE,d,Q,AA;T$1,AA,AA;R	ai;a4:C	f,E;a5:U	E,ac;C	F,160a
A	l0+8(FP),G
K$16,G,L;D	L,L;A(F)(L),M;A	120a,Q;K$8,Q,V;D	V,V;A(F)(V),d;P	M,d;j	a6;K$16,Q,d;D	d,d;A(F)(d),d;P	M,d;w	a7;a6:C	L,152a;C	V,144a;A	116a,M;P$0,M;AB	GT,M,f,M;A	M,124a;C	f,E;R	ae;a7:K$20,Q,L;K$20,G,M;A	116a,V;P$0,V;AB	GT,V,f,V;C	152a,d;C	144a,W;R	a9;a8:T$1,V,V;K$4,L,L;K$4,M,M;a9:U	V,aa;A(F)(d),c;A(F)(W),g;AW	c,g,c;Ac$2,c,c;U	c,a8;A	V,92a;A	M,84a;A	L,88a;D	L,G;A(F)(G),H;D	M,G;A(F)(G),G;C	J,E;C	G,J;C	c,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
C	m+0(FP),J
C	160a,F
A	l0+8(FP),G
A	88a,L;A	84a,M;A	120a,Q;A	92a,V;C	152a,d;C	144a,W;R	a8;aa:C	J,E;C	G,H
A	l1+12(FP),J
A	l2+16(FP),F
C	Q,G;A	112a,M;C	160a,L;R	a0;ab:P$3,M;AD	HI,E
A E,r0+24(FP)
Y(X)
ac:A	112a,M;R	ab;ad:K$1,E,E;ae:P	M,E;w	aa;A	E,104a;C	f,H;R	ag;af:K$1,H,H;ag:K$12,Q,d;D	d,d;A(F)(d),d;P	d,H;AO	ad;A(F)(V),d;Ac$2,d,d;U	d,af;A	H,108a;K	E<<2,Q,M;K$20,M,M;D	M,M;A(F)(M),M;K$16,Q,Q;D	Q,Q;A(F)(Q),Q;K	E<<2,G,G;K$20,G,G;D	G,G;A(F)(G),G;A(F)(L),L;AW	H,Q,Q;K	Q<<2,M,M;AW	H,L,L;K	L<<2,G,G;C	J,E;C	M,H;C	G,J;C	d,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	104a,E;A	108a,H
C	m+0(FP),J
C	160a,F
A	l0+8(FP),G
C	152a,L;A	124a,M;A	120a,Q;C	144a,V;R	af;ah:K$20,G,v;D	v,v;A(L)(v),v;D	g,q;K	v,W,v;A	v,(L)(q);K	n<<2,W,W;T$1,AA,AA;K$4,g,g;ai:N	AA,ah;C	E,J;C	L,F;C$1,E;R	a5

TEXT ·Fn29423(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;K$40,H,J;D	J,J;l(E)(J),F1;K$32,H,J;D	J,J;l(E)(J),F2;K$56,H,J;D	J,J;l(E)(J),F3;Aj	F2,F1,F1;l	·gcf64_3f847ae147ae147b(SB),F4;Aa	F2,F4;BPL	a1;K$16,H,J;D	J,J;l(E)(J),F5;l	·gcf64_3eb0c6f7a0b5ed8d(SB),F6;AK	F2,F6,F2;Au	F2,F5,F2;l$(5.0),F5;Aa	F5,F2;BPL	a0;K$80,H,J;D	J,J;l(E)(J),F2;Aj	F2,F3,F2;R	a2;a0:l	F3,F2;R	a2;a1:l	F3,F2;a2:Aa	F1,F4;BPL	a3;K$16,H,J;D	J,J;l(E)(J),F4;l$(1.0),F5;Aj	F2,F5,F2;l	·gcf64_4059000000000000(SB),F6;AJ	F2,F6,F2;l	·gcf64_bf747ae147ae147b(SB),F6;AJ	F2,F6,F2;l$(-0.25),F6;AJ	F1,F6,F1;Au	F4,F1,F1;AK	F1,F5,F1;AK	F1,F2,F1;R	a4;a3:l$(1.0),F5;l$(1.0),F1;a4:l$(0.75),F2;Aa	F1,F2;BMI	a5;l$(0.75),F1;a5:K$64,H,H;D	H,H;l(E)(H),F2;Aj	F2,F3,F2;l$(0.5),F3;AJ	F2,F3,F2;Aa	F2,F5;BPL	a6;l$(1.0),F2;R	a7;a6:Aa$(0.0),F2;BPL	a7;l	f,F2;a7:Aj	F1,F5,F3;AJ	F3,F2,F3;AK	F3,F1,F1;Aa	F2,F1;BMI	a8;l	F1,F2;a8:l	F2,F0
l F0,r0+16(FP)
Y(X)

TEXT ·Fn29541(SB),$16-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),E;C	·_consts+1224(SB),Q;K	H,Q,H;D	H,H;A(E)(H),H;K$28,H,H;D	H,H;Z(E)(H),H;P	H,G;Af	a0;C	G,V;C	V,H;R	a1;a0:K$2,G,Q;T$2,G,V;P	Q,H;AB	HI,Q,H,H;P	V,G;AF	a1;C	f,V;a1:u$255,V,G;u$255,H,H;Ac$6,F,F;P$0,M;AD	NE,Q;AY$1,Q;AB	NE,M,f,M;C	f,Q;R	a3;a2:K$1,Q,Q;C	V,G;a3:P	M,Q;w	a7;C	G,V;R	a5;a4:A	W,(E)(d);K$1,G,G;a5:u$255,G,d;P	H,d;AS	a2;K	Q<<2,J,W;C$676,c;AQ	c,W,d,d;D	d,d;A(E)(d),W;P	Q,L;w	a6;K$1,W,g;P	g,F;CSINC	LE,F,W,W;R	a4;a6:C	W,g;T	g->4,W,W;R	a4;a7:C$156,M;R	a9;a8:K$1,M,M;C	Q,G;a9:P$169,M;w	ad;C	G,Q;R	ab;aa:A	d,(E)(V);K$1,G,G;ab:u$255,G,V;P	H,V;AS	a8;K	M<<2,J,d;C$676,W;AQ	V,d,W,V;D	V,V;A(E)(V),d;P	M,L;w	ac;K$1,d,c;P	c,F;CSINC	LE,F,d,d;R	aa;ac:C	d,c;T	c->4,d,d;R	aa;ad:
Y(X)

TEXT ·Fn29552(SB),$16-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),F
C l3+24(FP),G
A l4+32(FP),L
C	32(E),M;t	·_consts+1704(SB),(Q,V);K	H,Q,Q;D	Q,Q;A(M)(Q),Q;K	V,J,J;D	J,J;Z(M)(J),J;K$7,J,J;A	J,J;u$31,J,J;Ac	J,Q,J;D	J,J;r	J,F;AV	a0;C$4,H;R	a2;a0:t	·_consts+1720(SB),(J,Q);K	H,J,H;D	H,H;A(M)(H),H;K	L<<2,Q,J;D	J,J;A(M)(J),J;P	H,J;AR	a1;C$4,H;R	a2;a1:C	·_consts+1736(SB),H;K	L<<2,H,H;D	H,H;A(M)(H),H;BE$2,H,$30,H;a2:C	·_consts+1744(SB),J;K	L<<2,J,J;D	J,J;A(M)(J),J;Ak	F,H,H;Ak	H,J,H;C$9223372036854775807,J;r	J,F;AD	EQ,J;r	H->6,G;AD	LE,H;AI	H,J,E
A E,r0+40(FP)
Y(X)

TEXT ·Fn29596(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;K$3,H,L;D	L,L;k	f,(E)(L);K$2,H,L;D	L,L;k	J,(E)(L);K$155,H,J;D	J,J;AC(E)(J),L;C$65487,M;u	M,L,L;AG	L,(E)(J);D	F,J;Z(E)(J),J;K$16,H,L;D	L,L;k	J,(E)(L);K$1,F,J;D	J,J;Z(E)(J),J;K$130,H,F;D	F,F;AG	f,(E)(F);K$17,H,F;D	F,F;k	J,(E)(F);K$8,H,J;D	J,J;C	f,(E)(J);K$79,H,J;D	J,J;k	f,(E)(J);K$64,H,J;D	J,J;C$-1,F;k	F,(E)(J);K$24,H,J;D	J,J;k	f,(E)(J);K$453,G,J;D	J,J;Z(E)(J),J;K$20,H,H;D	H,H;P$4,J;AB	NE,J,f,J;K	J<<16,J,J;A	J,(E)(H)
Y(X)

TEXT ·Fn296(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$48,H,F;D	F,F;A(J)(F),F;T$20,F,G;D	G,G;A(J)(G),G;U	G,a2;T$24,F,H;D	H,H;A(J)(H),H;K$176,H,L;D	L,L;C(J)(L),L;K$176,G,M;D	M,M;C(J)(M),M;r	L,M;j	a1;K$48,G,G;D	G,G;K$48,H,H;D	H,H;T$6,F,F;D	F,F;Z(J)(F),F;C(J)(G),G;C(J)(H),H;P$1,F;j	a0;r	G,H;AD	GT,H;R	a3;a0:r	G,H;AD	GE,H;R	a3;a1:AD	LE,H;R	a3;a2:K$100,H,G;D	G,G;A(J)(G),G;T$12,F,F;D	F,F;A(J)(F),J;P	G,J;AD	LE,H;a3:C	f,J;T	H,J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn29610(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$17,J,G;D	G,G;Z(F)(G),G;K$16,J,J;D	J,J;Z(F)(J),J;A	80(E),L;K$16,H,M;D	M,M;Z(F)(M),M;T$2,L,Q;D	Q,Q;k	M,(F)(Q);K$17,H,H;D	H,H;k(F)(H),H;C	H,M;T$1,L,Q;D	Q,Q;k	H,(F)(Q);T$2,L,H;P$0,M;C$2,L;C$1,M;AB	GT,L,M,L;C	f,E;R	a1;a0:D	H,Q;Z(F)(Q),Q;K$1,H,H;T$1,L,L;P	G,Q;AB	EQ,M,E,V;P	J,Q;AB	EQ,M,V,E;a1:N	L,a0
A E,r0+16(FP)
Y(X)

TEXT ·Fn29616(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),E;C	·_consts+1752(SB),F;K	H,F,F;D	F,F;Ay(E)(F),F1;FCMPS$(0.0),F1;AS	a0;Ay	f,F1;R	a4;a0:C	·_consts+1760(SB),F;K	H,F,F;D	F,F;Z(E)(F),F;U	F,a1;Ay	f,F1;R	a4;a1:K$16,J,F;D	F,F;k(E)(F),F;BE$2,F,$8,F;K	F<<3,F,F;K	H,F,F;C$258792,G;K	G,F,F;D	F,F;Z(E)(F),F;K$2,J,L;D	L,L;Z(E)(L),L;D	J,M;Z(E)(M),M;t	·_consts+1768(SB),(Q,V);K	M,Q,Q;D	Q,Q;Z(E)(Q),Q;K	M,V,M;D	M,M;Z(E)(M),M;P	Q,M;AB	HI,Q,M,M;P$1,F;AD	HI,F;P$15,L;AD	EQ,Q;P$23,L;AD	EQ,L;AI	Q,L,L;u	L,F,F;P$7,M;AD	HI,M;AY	M,F;j	a5;K$17,J,J;D	J,J;k(E)(J),J;C	J,F;P$0,F;AV	a2;Ay	f,F1;R	a4;a2:BE$2,J,$8,J;K	J<<3,J,J;K	H,J,H;K	G,H,H;D	H,H;Z(E)(H),E;P$1,E;AD	HI,E;u	L,E,E;AY	M,E;j	a3;Ay	f,F1;R	a4;a3:Ay	·gcf32_42c80000(SB),F2;FDIVS	F2,F1,F1;a4:Ay	F1,F0
Ay F0,r0+16(FP)
Y(X)
a5:Ay	·gcf32_42c80000(SB),F2;FDIVS	F2,F1,F0
Ay F0,r0+16(FP)
Y(X)

TEXT ·Fn29653(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),E;U	L,a0;C$25576536,G;C$25576536,J;R	a1;a0:D	J,L;Z(E)(L),L;K$2,J,J;D	J,J;Z(E)(J),J;P$4,L;C$25577728,M;C$25579136,Q;AB	NE,M,Q,V;P$5,G;AB	GE,Q,V,G;K	L<<3,G,G;P$4,J;AB	NE,M,Q,L;P$5,F;AB	GE,Q,L,F;K	J<<3,F,J;a1:K$4,H,F;D	F,F;A	G,(E)(F);D	H,H;A	J,(E)(H)
Y(X)

TEXT ·Fn29713(SB),$16-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),M;K	H,J,Q;D	Q,Q;Z(M)(Q),Q;u$254,Q,V;P$4,V;j	a0;C$1,E;R	a4;a0:C	·_consts+1784(SB),V;K	V,H,V;D	V,V;A(M)(V),V;P$95,V;C$95,d;AB	GE,d,V,V;U	G,a2;K	J<<2,H,H;K$752,H,H;D	H,H;A(M)(H),H;P$2,F;C$3,F;C$2,G;AB	EQ,F,G,F;P	H,F;AO	a1;C$1,E;R	a4;a1:P	V,J;Ar	a2;C$1,E;R	a4;a2:U	L,a3;C	Q,H;P$1,H;j	a3;P	V,J;AO	a3;C$1,E;R	a4;a3:C	f,E;a4:
A E,r0+32(FP)
Y(X)

TEXT ·Fn29752(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;t	·_consts+1792(SB),(L,M);K	F<<2,L,L;D	L,L;K	F<<2,M,F;D	F,F;t	·_consts+1808(SB),(M,Q);K	M,G,G;D	G,G;Z(E)(G),G;K	Q,G,M;D	M,M;C	·_consts+1824(SB),Q;K	G,Q,G;D	G,G;Z(E)(G),G;A(E)(L),L;A(E)(F),F;Z(E)(M),M;R	a1;a0:D	J,Q;k	L,(E)(Q);K$1,J,J;T$1,G,G;a1:N	G,a0;R	a3;a2:D	H,J;k	F,(E)(J);K$1,H,H;T$1,M,M;a3:N	M,a2
Y(X)

TEXT ·Fn29798(SB),$16-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;P$0,G;AB	GT,G,f,G;C	f,E;R	a1;a0:D	J,M;AG(L)(M),M;D	F,Q;Z(L)(Q),Q;D	H,V;AG(L)(V),V;BE$6,V,$16,V;AQ	Q,V,M,M;K$2,H,H;K$2,J,J;K$1,F,F;T$1,G,G;AH$32768,M;C$-32768,Q;AB	LE,Q,M,M;C$32767,V;P	V,M;C$32767,V;AB	GE,V,M,M;AW	M,M,M;D	M,M;K	M,E,E;a1:N	G,a0;K$2048,E,H;Ag$12,H,E
C E,r0+24(FP)
Y(X)

TEXT ·Fn29826(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ab;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$12,H,F;D	F,F;A(G)(F),F;P$0,F;AV	a1;C	E,F;C	f,E;R	a6;a1:K$16,H,F;D	F,F;A(G)(F),F;P$0,F;AV	a2;C	E,F;C	f,E;R	a6;a2:K$40,H,F;D	F,F;A(G)(F),J;K$44,J,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	aa;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	a9
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,36a;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;A	36a,J;K$48,J,L;D	L,L;A(G)(L),L;U	L,a5;t	56(F),(G,M);r	M,L;AF	a8;K	L<<4,G,G;t(G),(G,z);C	Ty7(SB),H;r	H,G;j	a7;A	E,32a;C(z),G
A	l0+8(FP),H
C	E,L;C	F,E;C	L,F;O(G)
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(G),H;A	32a,E;A	36a,J;C	G,F;C	H,G;a5:K$16,J,H;D	H,H;A(G)(H),J;K	J,E,J;A	J,(G)(H);C$1,E;a6:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
a7:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:AT$0;R	ab

TEXT ·Fn30073(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$65535,J;P	J,H;AS	a0;C	32(E),J;D	H,F;C	·_consts+1832(SB),G;CLZW	H,L;AU$31,L,L;T$7,L,L;A	L,M;u$31,M,M;Ag	M,F,F;K	F<<2,G,F;D	F,F;A(J)(F),J;K	L<<23,J,J;P$4096,H;Ad	a4;C$-1,F;Ac	M,F,F;A	F,F;BIC	F,H,F;y$1,H,$31,G;D	H,H;D	F,F;C$12102203,L;MADD	F,G,L,F;UDIV	H,F,H;K	H,J,E
A E,r0+16(FP)
Y(X)
a0:D	H,H;SCVTFD	H,F0;C E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;l	·gcf64_41671547652b82fe(SB),F1;AJ	F1,F0,F1;l$(0.5),F2;AK	F2,F1,F1;Aa$(0.0),F1;AR	a2;l	·gcf64_41f0000000000000(SB),F0;Aa	F1,F0;AS	a1;C$-1,H;R	a3;a1:FCVTZSD	F1,H;R	a3;a2:C	f,H;a3:C	H,J;a4:C	J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn30084(SB),$112-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),L;C	L,96a;T$4,H,M;R	a2;a0:
Y(X)
a1:T$1,J,Q;A	80a,V;K$4,V,J;K$4,M,G;C	F,M;C	Q,F;a2:A	F,60a;A	G,64a;A	M,68a;A	J,80a;D	J,F;A(L)(F),F;D	M,G;A(L)(G),G;AU	G,F,M;y$1,M,$31,M;C$2139062143,Q;u	M,Q,M;u	F,G,F;K	F,M,F;A	F,76a;D	F,G;C	G,88a;y$24,F,$8,F;T$4,J,J;D	J,J;A(L)(J),J;A	J,72a;D	J,J;T	J>>24,F,E;C$2,H;U H,gcasmdivs192;AH$1,H;w gcasmdivs192;Am H,E,E;B gcasmdivd192;gcasmdivs192:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd192:AG	E,J;C	88a,F;K	F>>24,J,J;P$256,J;Ad	a3;An	J,F;y$24,F,$8,J;a3:A	J,56a;A	76a,J;u$255,J,J;A	J,52a;A	72a,F;u$255,F,F;T	F,J,E;C$2,H;U H,gcasmdivs256;AH$1,H;w gcasmdivs256;Am H,E,E;B gcasmdivd256;gcasmdivs256:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd256:AG	E,J;A	52a,F;K	J,F,J;P$256,J;Ad	a4;An	J,F;y$24,F,$8,J;a4:A	J,48a;A	76a,J;y$16,J,$8,J;A	J,44a;A	72a,F;y$16,F,$8,F;T	F,J,E;C$2,H;U H,gcasmdivs320;AH$1,H;w gcasmdivs320;Am H,E,E;B gcasmdivd320;gcasmdivs320:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd320:AG	E,J;A	44a,F;K	J,F,J;P$256,J;Ad	a5;An	J,F;y$24,F,$8,J;a5:A	J,40a;A	76a,J;y$8,J,$8,J;A	J,84a;A	72a,F;y$8,F,$8,F;T	F,J,E;C$2,H;U H,gcasmdivs384;AH$1,H;w gcasmdivs384;Am H,E,E;B gcasmdivd384;gcasmdivs384:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd384:AG	E,J;A	84a,F;K	J,F,J;P$256,J;Ad	a6;An	J,F;y$24,F,$8,J;a6:A	48a,F;A	56a,G;K	G<<24,F,F;A	40a,G;K	G<<16,F,F;K	J<<8,F,J;A	68a,F;K$4,F,F;D	F,G;C	96a,L;A(L)(G),G;A	64a,M;D	M,Q;AI$16711680,G,V;C$-16711936,d;u	d,J,W;T	W,V,V;u	d,V,V;AI$65280,G,G;C$16711935,d;u	d,J,J;T	J,G,J;u	d,J,J;AI	V,J,J;A	J,(L)(Q);A	60a,J;P$1,J;j	a1;R	a0

TEXT ·Fn30085(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:D	J,L;A(E)(L),L;D	H,M;A(E)(M),M;T$4,J,Q;D	Q,Q;A(E)(Q),Q;y$24,L,$8,V;D	M,d;K	d>>24,V,V;D	Q,d;T	d>>24,V,V;P$256,V;Ad	a3;An	V,d;y$24,d,$8,V;a3:u$255,L,d;u$255,M,W;K	W,d,d;u$255,Q,W;T	W,d,d;P$256,d;Ad	a4;An	d,W;y$24,W,$8,d;a4:y$16,L,$8,W;y$16,M,$8,c;K	c,W,W;y$16,Q,$8,c;T	c,W,W;P$256,W;Ad	a5;An	W,c;y$24,c,$8,W;a5:y$8,L,$8,L;y$8,M,$8,M;K	M,L,L;y$8,Q,$8,M;T	M,L,L;P$256,L;Ad	a6;An	L,M;y$24,M,$8,L;a6:K	V<<24,d,M;K	W<<16,M,M;K	L<<8,M,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30086(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:D	J,L;A(E)(L),L;D	H,M;A(E)(M),M;T$4,J,Q;D	Q,Q;A(E)(Q),Q;u$255,Q,V;u$255,M,d;T	V,d,d;A	d,W;D	Q,c;y$24,M,$8,g;T	c>>24,g,g;A	g,n;y$8,Q,$8,AA;y$8,M,$8,v;T	AA,v,v;A	v,q;y$24,L,$8,s;T	c>>24,s,c;A	c,s;u$255,L,AE;T	V,AE,V;A	V,AE;y$8,L,$8,AM;T	AA,AM,AA;A	AA,AM;y$16,Q,$8,Q;y$16,L,$8,Ah;T	Q,Ah,Ah;A	Ah,Aq;y$16,M,$8,At;T	Q,At,Q;A	Q,At;AU	W->31,d,d;T	W->31,d,d;AU	n->31,g,W;T	n->31,W,W;K	d,W,d;AU	q->31,v,W;T	q->31,W,W;K	d,W,d;AU	s->31,c,W;T	s->31,W,W;AU	AE->31,V,V;T	AE->31,V,V;K	W,V,V;AU	AM->31,AA,W;T	AM->31,W,W;K	V,W,V;AU	Aq->31,Ah,W;T	Aq->31,W,W;K	V,W,V;T	V,d,V;AU	At->31,Q,Q;T	At->31,Q,Q;K	Q,V,Q;K$4,H,H;D	H,V;A(E)(V),V;D	G,d;AI$16711680,V,W;AI$65280,V,V;P$0,Q;AB	LE,L,M,L;C$-16711936,M;u	M,L,Q;T	Q,W,Q;u	M,Q,M;C$16711935,Q;u	Q,L,L;T	L,V,L;u	Q,L,L;AI	M,L,L;A	L,(E)(d);P$1,F;j	a1;R	a0

TEXT ·Fn30087(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:K$4,J,L;D	L,L;A(E)(L),L;D	J,M;A(E)(M),M;AU	L,M,Q;y$1,Q,$31,Q;u	L,M,L;T$4,J,M;D	M,M;A(E)(M),M;D	H,V;A(E)(V),V;AU	M,V,d;y$1,d,$31,d;u	M,V,M;C$2139062143,V;u	V,Q,Q;K	Q,L,L;u	V,d,Q;K	Q,M,M;AU	M,L,Q;y$1,Q,$31,Q;u	V,Q,Q;u	L,M,L;K	Q,L,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30088(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:K$4,J,L;D	L,L;A(E)(L),L;D	J,M;A(E)(M),M;AU	M,L,Q;y$1,Q,$31,Q;C$2139062143,V;u	V,Q,Q;u	L,M,L;K	L,Q,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30089(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:D	J,L;A(E)(L),L;T$4,J,M;D	M,M;A(E)(M),M;AU	M,L,Q;y$1,Q,$31,Q;C$2139062143,V;u	V,Q,Q;u	L,M,L;K	L,Q,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30090(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:D	J,L;A(E)(L),L;D	H,M;A(E)(M),M;AU	M,L,Q;y$1,Q,$31,Q;C$2139062143,V;u	Q,V,Q;u	L,M,L;K	L,Q,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30091(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:T$4,J,L;D	L,L;A(E)(L),L;D	H,M;A(E)(M),M;AU	M,L,Q;y$1,Q,$31,Q;C$2139062143,V;u	V,Q,Q;u	L,M,L;K	L,Q,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30092(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:K$4,J,L;D	L,L;A(E)(L),L;D	H,M;A(E)(M),M;AU	L,M,Q;y$1,Q,$31,Q;u	L,M,L;D	J,M;A(E)(M),M;C$2139062143,V;u	V,Q,Q;K	Q,L,L;AU	L,M,Q;y$1,Q,$31,Q;u	V,Q,Q;u	L,M,L;K	Q,L,L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30093(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$0,F;AR	a0;C	32(E),E;T$4,H,H;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,J,J;K$4,G,G;a2:T$4,J,L;D	L,L;A(E)(L),L;K$4,H,H;D	H,M;A(E)(M),M;D	G,Q;AI$16711680,M,V;C$-16711936,d;u	d,L,W;T	W,V,V;u	d,V,V;AI$65280,M,M;C$16711935,d;u	d,L,L;T	L,M,L;u	d,L,L;AI	V,L,L;A	L,(E)(Q);P$1,F;j	a1;R	a0

TEXT ·Fn30198(SB),$16-40
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;P$0,G;AR	a0;A	L,L;u$31,L,L;C$-1,M;Ac	L,M,L;A	L,L;C	32(E),M;An	L,Q;C	f,E;R	a2;a0:C	f,E
C E,r0+32(FP)
Y(X)
a1:T$1,G,G;K$2,H,H;K$2,J,J;K$2,F,F;a2:D	H,V;AC(M)(V),V;D	J,d;AC(M)(d),d;T	d,V,V;D	F,d;AC(M)(d),W;K	W,V,W;A	V,c;AU	c->31,V,V;T	c->31,V,V;D	V,V;K	V,E,E;P	W,Q;CSINV	GT,W,L,V;P$0,W;AB	GE,V,f,V;AG	V,(M)(d);P$1,G;j	a1
C E,r0+32(FP)
Y(X)

TEXT ·Fn30206(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;P$0,F;AR	a0;C	32(E),E;R	a2;a0:
Y(X)
a1:T$1,F,F;K$4,H,H;K$4,J,J;a2:D	H,G;A(E)(G),L;C$16777217,M;AH	M,L;AS	a3;D	L,M;C$256,Q;T	M>>24,Q,M;D	J,V;A(E)(V),V;y$8,V,$24,d;C$16711935,W;u	W,d,d;AW	M,d,d;C$-16711936,c;u	d,c,d;K	L,d,L;u	W,V,V;AW	M,V,M;y$8,M,$24,M;u	W,M,M;K	M,L,L;A	L,(E)(G);R	a4;a3:C$256,Q;a4:P$1,F;j	a1;R	a0

TEXT ·Fn30276(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;C	G,48a;C	f,E;R	a1;a0:K$4,E,E;K$2,H,H;a1:A	H,40a;A	E,44a;K	E,J,L;D	L,L;K	E,F,M;D	M,M;A(G)(L),L;A(G)(M),M;AL$31,M,a4;Al$1,L,$31,Q;T	M,Q,M;P	M,L;AR	a2;C	f,L;R	a3;a2:C	M,E;C	L,H;U H,gcasmdivs124;AH$1,H;w gcasmdivs124;Am H,E,E;B gcasmdivd124;gcasmdivs124:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd124:A	40a,H
A	l1+12(FP),J
A	l2+16(FP),F
C	48a,G;C	E,L;A	44a,E;a3:C	f,M;T	L,M,L;R	a7;a4:C	L,Q;K	Q->1,M,M;P	M,L;AR	a5;C	f,L;R	a6;a5:C	M,E;C	L,H;U H,gcasmdivs196;AH$1,H;w gcasmdivs196;Am H,E,E;B gcasmdivd196;gcasmdivs196:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd196:A	40a,H
A	l1+12(FP),J
A	l2+16(FP),F
C	48a,G;C	E,L;A	44a,E;a6:C	f,M;a7:D	H,Q;AG	L,(G)(Q);P$252,E;j	a0
Y(X)

TEXT ·Fn30336(SB),$48-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$24,H,F;D	F,F;A(G)(F),F;D	F,L;A(G)(L),M;K$1,M,Q;A	Q,(G)(L);D	M,L;k	J,(G)(L);K$4,F,L;D	L,L;A(G)(L),M;T$1,M,Q;A	Q,(G)(L);P$1,M;j	a4;K$12,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a7
C	E,m+0(FP)
A	H,l0+8(FP)
C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a2;U	E,a1;C	J,E;R	a4;a1:C	32(J),F
A	l0+8(FP),H
D	H,G;A(F)(G),G;K$20,G,L;D	L,L;C$24,M;A	M,(F)(L);D	G,G;A(F)(G),F;t	56(J),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(E,z);C	Ty3(SB),F;r	F,E;j	a5;C(z),F;C	J,E;O(F)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:
Y(X)
a3:C	J,E;a4:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a5:C	F,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:AT$0;R	a9

TEXT ·Fn30502(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),F;C	F,80a;T$32,J,J;A	J,80(E);K$444,H,J;D	J,J;A(F)(J),J;A	J,68a;K$24,J,J;D	J,J;A(F)(J),E;A	f,(F)(J);K$440,H,J;D	J,J;A(F)(J),J;A	J,64a;K$24,J,J;D	J,J;C	J,72a;A(F)(J),J;A	J,60a;C$8,H;U H,gcasmdivs148;AH$1,H;w gcasmdivs148;Am H,E,E;B gcasmdivd148;gcasmdivs148:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd148:A	60a,J;K	E,J,J;C	72a,F;C	80a,G;A	J,(G)(F);A	64a,J;K$8,J,J;D	J,J;A(G)(J),J
C	m+0(FP),E
t	56(E),(F,G);r	G,J;AF	a6;K	J<<4,F,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	a5;C(z),J
A	l0+8(FP),H
O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;N	E,a1;C	f,E;R	a3;a1:C	32(J),H
A	l0+8(FP),F
K$416,F,F;D	F,F;A(H)(F),F;N	F,a2;A	68a,F;K$16,F,F;D	F,F;A	f,(H)(F);a2:C$1,E;a3:A	80(J),H;K$32,H,H;A	H,80(J)
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn3061(SB),$112-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),F
A l3+24(FP),G
C	32(E),F;A	80(E),G;A	G,68a;T$16,G,G;A	G,76a;A	G,80(E);K$8,J,G;D	G,G;A(F)(G),G;A	G,84a;K$152,G,L;D	L,L;A	f,(F)(L);K$8,G,L;D	L,L;C	L,96a;A(F)(L),H;K$16,G,G;D	G,G;C	G,88a;A(F)(G),J;C E,8a;S(H,J),16a;O ·gcasmFwdFn14354(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),L;AH$1,E;w	a4;A	E,72a;A	84a,J;D	J,J;C	J,96a;A(L)(J),G;A	G,80a;D	G,M;A(L)(M),H;AH$1,H;w	a0;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn37849(SB)
C	m+0(FP),E
C	32(E),L;A	72a,E;C	96a,J
C	m+0(FP),F
A	80a,G;a0:K$4,G,M;D	M,M;A(L)(M),H;AH$1,H;w	a1;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn37849(SB)
C	m+0(FP),E
C	32(E),L;A	72a,E;C	96a,J
C	m+0(FP),F
A	80a,G;a1:K$8,G,M;D	M,M;A(L)(M),H;AH$1,H;w	a2;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn37849(SB)
C	m+0(FP),E
C	32(E),L;C	E,F;A	80a,G;a2:K$20,G,J;D	J,J;C	J,88a;A(L)(J),H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	80a,H;K$24,H,F;D	F,F;A(J)(F),F;C	88a,G;A(J)(G),J;P	F,J;w	a3;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	80a,H;a3:C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),F;C	96a,G;A	72a,L;A	L,(F)(G);C	f,E;R	a7;a4:C	88a,M;A(L)(M),M;C	96a,Q;A(L)(Q),Q;A	68a,V;T$12,V,V;D	V,V;A	Q,(L)(V);A	76a,G;D	G,Q;A	M,(L)(Q);C	F,E;C	f,H;C$2,J;C$8892137,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;U	M,a6;a5:C	f,E
A E,r0+32(FP)
Y(X)
a6:C	L,J;C$-1,E;a7:A	68a,H;A	H,80(J)
A E,r0+32(FP)
Y(X)

TEXT ·Fn30614(SB),$48-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ab;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;A(G)(F),F;AL$31,J,a3;K$108,F,L;D	L,L;A(G)(L),M;U	M,a1;K$104,F,Q;D	Q,Q;A(G)(Q),Q;P$3,Q;Ar	a2;a1:K$8,F,F;D	F,F;A(G)(F),F;t	56(E),(G,M);r	M,F;AF	aa;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a9;C	L,32a;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),G;C	32a,E;A(G)(E),M;C	E,L;C	J,E;a2:K$1,M,H;A	H,(G)(L);R	a6;a3:K$104,F,L;D	L,L;A(G)(L),L;P	L,J;AV	a6;K$8,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a7;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:
Y(X)
a5:C	J,E;a6:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn30736(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a6;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$16,H,F;D	F,F;C$19629,L;A	L,(G)(F);K$12,H,F;D	F,F;C$19630,L;A	L,(G)(F);K$8,H,F;D	F,F;A	f,(G)(F);D	H,F;C$1035087118416,L;C	L,(G)(F);K$4,J,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a5;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	a4
C	E,m+0(FP)
A	H,l0+8(FP)
C(z),F;C	J,H;C$964,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;N	E,a1
A	l0+8(FP),H
K$20,H,H;D	H,H;A	f,(G)(H);C$64,E;R	a2;a1:A	E,76a;C	G,80a;C	E,H;C	f,J;C	F,E;C$964,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
A	l0+8(FP),G
K$20,G,G;D	G,G;A	76a,L;C	80a,M;A	L,(M)(G)
C	m+0(FP),F
C	f,E;a2:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:AT$0;R	a6

TEXT ·Fn30739(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a6;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$16,H,F;D	F,F;C$19631,L;A	L,(G)(F);K$12,H,F;D	F,F;C$19632,L;A	L,(G)(F);K$8,H,F;D	F,F;A	f,(G)(F);D	H,F;C$1035087118416,L;C	L,(G)(F);K$4,J,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a5;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	a4
C	E,m+0(FP)
A	H,l0+8(FP)
C(z),F;C	J,H;C$964,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;N	E,a1
A	l0+8(FP),H
K$20,H,H;D	H,H;A	f,(G)(H);C$64,E;R	a2;a1:A	E,76a;C	G,80a;C	E,H;C	f,J;C	F,E;C$964,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB)
A	l0+8(FP),G
K$20,G,G;D	G,G;A	76a,L;C	80a,M;A	L,(M)(G)
C	m+0(FP),F
C	f,E;a2:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:AT$0;R	a6

TEXT ·Fn30762(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	F,G;C	f,L;T	G,L,M;P$0,F;AB	LT,M,G,G;CBNZ	G,a0;C$2147483647,G;R	a1;a0:Ag$1,G,M;A	J,Q;T	Q,L,V;A	H,d;T	d,L,L;P$0,J;AB	LT,V,Q,Q;P$0,H;AB	LT,L,d,L;MADD	Q,M,L,L;UDIV	G,L,G;a1:Al$31,H,$1,H;AI$1,H,H;C	f,L;T	H,L,M;T	G,L,Q;P$0,J;AB	LT,M,H,H;T	H,L,J;P$0,F;AB	LT,J,H,H;P$0,H;AB	LT,Q,G,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn30782(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	ad;a0:T$32,F,F;A	F,80(E);N	H,a1;C$35,AA;R	a9;a1:K$8,H,F;D	F,F;Z(L)(F),G;AP$1,G,a2;C$35,AA;R	a9;a2:AL$31,J,a3;C$6,AA;R	a9;a3:K$28,H,G;D	G,G;A(L)(G),G;P	G,J;Ar	a4;C$6,AA;R	a9;a4:K$96,H,G;D	G,G;A(L)(G),G;K$12,G,G;D	G,G;A(L)(G),G;K$92,G,G;D	G,G;A(L)(G),G;U	G,a5;K$88,H,F;D	F,F;t	56(E),(M,Q);A(L)(F),H;r	Q,G;AF	ac;K	G<<4,M,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	ab
C	E,m+0(FP)
C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;U	G,aa;C	f,E
A E,r0+16(FP)
Y(X)
a5:K$88,H,G;D	G,G;A(L)(G),G;K$32,H,M;D	M,M;A(L)(M),M;K	J<<4,M,J;K$8,J,M;D	M,M;A(L)(M),M;K$32,M,Q;y$6,Q,$26,Q;K$12,G,V;D	V,V;AG	Q,(L)(V);K$12,J,Q;D	Q,Q;A(L)(Q),Q;K$32,Q,V;y$6,V,$26,V;K$14,G,d;D	d,d;AG	V,(L)(d);Z(L)(F),F;AL$0,F,a8;K$68,H,J;D	J,J;AC(L)(J),J;C	J,F;CBNZ	F,a6;y$31,Q,$1,J;P$0,M;C$-2147483647,F;C$2147483647,M;AB	LT,F,M,F;R	a7;a6:y$1,J,$15,V;C	M,d;C	f,W;T	d,W,c;C	Q,g;T	g,W,W;y$31,Q,$1,J;P$0,M;AB	LT,c,d,M;AI	M<<16,V,M;UDIV	F,M,M;C	f,d;T	M,d,c;AB	LT,c,M,M;P$0,Q;AB	LT,W,g,Q;AI	Q<<16,V,Q;UDIV	F,Q,Q;C	M,F;C	Q,M;a7:K$16,G,Q;D	Q,Q;A	F,(L)(Q);K$20,G,Q;D	Q,Q;K$72,H,V;D	V,V;K$28,G,d;D	d,d;K$70,H,W;D	W,W;K$24,G,c;D	c,c;K$74,H,g;D	g,g;K$32,G,n;D	n,n;K$76,H,H;D	H,H;K$36,G,G;D	G,G;C	f,AA;T	M,AA,v;A	F,F;P$0,J;AB	NE,v,M,J;A	J,(L)(Q);AG(L)(V),M;A	J,J;Ak	J,M,M;K	M->63,M,M;K$32768,M,M;Ag$16,M,M;u$-64,M,M;A	M,(L)(d);AG(L)(W),M;Ak	J,M,M;K	M->63,M,M;K$32768,M,M;Ag$16,M,M;K$63,M,M;u$-64,M,M;A	M,(L)(c);AG(L)(g),M;Ak	J,M,J;K	J->63,J,J;K$32768,J,J;Ag$16,J,J;K$32,J,J;u$-64,J,J;A	J,(L)(n);AG(L)(H),H;Ak	H,F,H;K	H->63,H,H;K$32768,H,H;Ag$16,H,H;K$32,H,H;u$-64,H,H;A	H,(L)(G);R	a9;a8:K$28,G,H;D	H,H;A	f,(L)(H);K$24,G,H;D	H,H;A	Q,(L)(H);K$16,G,H;D	H,H;C$281474976776192,F;C	F,(L)(H);D	J,H;AG(L)(H),H;K$32,G,J;D	J,J;BE$6,H,$16,H;A	H,(L)(J);K$36,G,H;D	H,H;A	M,(L)(H);C	f,AA;a9:C	E,F;C	AA,E;aa:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
ab:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:AT$0;R	ad

TEXT ·Fn30784(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,68a;T$32,M,Q;A	Q,80(E);T$20,M,Q;D	Q,Q;A	f,(L)(Q);T$8,M,Q;D	Q,Q;T$4,M,V;D	V,V;T$16,M,d;D	d,d;T$12,M,W;D	W,W;T$20,M,M;P$0,F;AB	NE,F,G,c;P$0,c;C$72,g;AB	NE,c,g,n;A	n,(L)(Q);P$0,G;AB	NE,G,F,Q;P$0,F;AB	NE,Q,G,F;P$0,c;AB	NE,F,g,F;A	F,(L)(V);P$64,J;C$64,F;AB	LE,F,J,F;A	F,(L)(d);A	F,(L)(W);C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn30783(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a0;C	f,E
A E,r0+24(FP)
Y(X)
a0:A	68a,H;A	H,80(F)
A E,r0+24(FP)
Y(X)

TEXT ·Fn30816(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$4,H,M;D	M,M;A(L)(M),M;P	M,J;AF	a3
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l3+20(FP)
K$20,H,Q;D	Q,Q;A(L)(Q),Q;U	Q,a1;t	56(E),(L,M);r	M,Q;AF	a6;K	Q<<4,L,L;t(L),(L,z);C	Ty6(SB),M;r	M,L;j	a5
C	E,m+0(FP)
C(z),L;O(L)
C	m+0(FP),L
A	40(L),M;N	M,a0;C	32(L),L
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),G
C	E,M;R	a2;a0:C	f,E
A E,r0+24(FP)
Y(X)
a1:T	J,M,M;P	M,G;AB	HI,M,G,M;U	G,a2;U	M,a2;C	L,80a;A	M,76a;D	H,G;A(L)(G),G;K	G,J,J;C	F,H;C	M,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),G
A	76a,M;C	80a,L;a2:K$8,H,H;D	H,H;K	J,M,J;A	J,(L)(H);P	M,G;C$85,H;AB	HI,H,f,H;R	a4;a3:C$85,H;a4:C	H,E
A E,r0+24(FP)
Y(X)
a5:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AT$0

TEXT ·Fn30839(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
A	G,l3+20(FP)
T$32,L,L;C	32(E),M;A	L,80(E);P$0,F;AR	a2;K$4,H,L;D	L,L;A(M)(L),L;t	56(E),(M,Q);r	Q,L;AF	a6;K	L<<4,M,L;t(L),(L,z);C	Ty4(SB),M;r	M,L;j	a5
A	J,l1+12(FP)
A	F,l2+16(FP)
C(z),G;C	F,J;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),M;P$0,E;C$64,G;AB	EQ,G,f,G
A	l1+12(FP),J
A	l2+16(FP),F
C	E,H;C	G,L
C	m+0(FP),E
A	l3+20(FP),G
R	a3;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:C$6,L;AB	NE,L,f,L;C	f,H;a3:U	F,a4;U	J,a4;N	L,a4;A	H,76a;A	L,72a;C	M,80a;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB)
C	m+0(FP),E
A	76a,H
A	l3+20(FP),G
A	72a,L;C	80a,M;a4:D	G,J;A	L,(M)(J);A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a5:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn30869(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ak;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
T$32,F,F;C	32(E),G;A	F,80(E);U	J,a3;C	·_consts+1840(SB),F;A(G)(F),F;U	F,a3;C$25724308,G;R	a2;a1:K$8,L,G;C	F,E
A	l1+12(FP),J
C	M,F;a2:A	G,84a;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,a4;A	84a,L;K$4,L,M;D	M,M;A(G)(M),M;N	M,a1;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
a3:C	f,L;R	a5;a4:A	84a,L;D	L,L;A(G)(L),L;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
a5:U	L,a6;C	E,F;C	L,E;R	ag;a6:N	H,a7;C	E,F;C	f,E;R	ag;a7:K$4,H,F;D	F,F;A(G)(F),F;N	F,a8;C	E,F;C	f,E;R	ag;a8:K$16,F,L;D	L,L;A(G)(L),L;N	L,a9;C	f,F;R	ad;a9:A	F,80a;A	L,72a;K$20,F,M;R	ab;aa:C	F,E;C	L,M;ab:A	M,76a;D	M,F;A(G)(F),F;A	F,68a;D	F,F;A(G)(F),F;K$8,F,F;D	F,F;A(G)(F),H;C$8482298,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E
C	m+0(FP),F
C	32(F),G;U	E,ac;A	76a,L;K$4,L,L;A	80a,M;A	72a,Q;K	Q<<2,M,V;K$20,V,V;P	L,V;AS	aa;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C	f,F;R	ad;ac:C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,F;ad:N	F,ae;C	E,F;C	f,E;R	ag;ae:D	F,F;A(G)(F),F;K$20,F,F;D	F,F;A(G)(F),F;N	F,af;C	E,F;C	f,E;R	ag;af:K$16,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	aj;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	ai;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,ah;ag:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+16(FP)
Y(X)
ah:C	f,E
A E,r0+16(FP)
Y(X)
ai:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);aj:O	Tbnd(SB);ak:R	ak

TEXT ·Fn30895(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	ab;a0:
C	E,m+0(FP)
C	32(E),L;T$32,G,G;A	G,80(E);K$100,H,G;D	G,G;A	J,(L)(G);D	H,M;A(L)(M),M;K$8,M,Q;D	Q,Q;Z(L)(Q),V;AL$0,V,a5;K$88,M,F;D	F,F;A(L)(F),F;K$32,M,G;D	G,G;A(L)(G),G;K	J<<4,G,J;K$8,J,G;D	G,G;A(L)(G),G;K$32,G,V;y$6,V,$26,V;K$12,F,d;D	d,d;AG	V,(L)(d);K$12,J,V;D	V,V;A(L)(V),V;K$32,V,d;y$6,d,$26,d;K$14,F,W;D	W,W;AG	d,(L)(W);Z(L)(Q),Q;AL$0,Q,a3;K$68,M,J;D	J,J;AC(L)(J),J;C	J,Q;CBNZ	Q,a1;y$31,V,$1,J;P$0,G;C$-2147483647,G;C$2147483647,Q;AB	LT,G,Q,G;R	a2;a1:y$1,J,$15,d;C	G,W;C	f,c;T	W,c,g;C	V,n;T	n,c,c;y$31,V,$1,J;P$0,G;AB	LT,g,W,W;AI	W<<16,d,W;UDIV	Q,W,W;C	f,g;T	W,g,AA;AB	LT,AA,W,G;P$0,V;AB	LT,c,n,V;AI	V<<16,d,V;UDIV	Q,V,Q;a2:K$16,F,V;D	V,V;A	G,(L)(V);K$20,F,V;D	V,V;K$72,M,d;D	d,d;K$28,F,W;D	W,W;K$70,M,c;D	c,c;K$24,F,g;D	g,g;K$74,M,n;D	n,n;K$32,F,AA;D	AA,AA;K$76,M,M;D	M,M;K$36,F,F;D	F,F;C	f,v;T	Q,v,q;A	G,G;P$0,J;AB	NE,q,Q,J;A	J,(L)(V);AG(L)(d),Q;A	J,J;Ak	J,Q,Q;K	Q->63,Q,Q;K$32768,Q,Q;Ag$16,Q,Q;u$-64,Q,Q;A	Q,(L)(W);AG(L)(c),Q;Ak	J,Q,Q;K	Q->63,Q,Q;K$32768,Q,Q;Ag$16,Q,Q;K$63,Q,Q;u$-64,Q,Q;A	Q,(L)(g);AG(L)(n),Q;Ak	J,Q,J;K	J->63,J,J;K$32768,J,J;Ag$16,J,J;K$32,J,J;u$-64,J,J;A	J,(L)(AA);AG(L)(M),J;Ak	J,G,J;K	J->63,J,J;K$32768,J,J;Ag$16,J,J;K$32,J,J;u$-64,J,J;A	J,(L)(F);R	a4;a3:K$28,F,M;D	M,M;A	f,(L)(M);K$24,F,M;D	M,M;A	V,(L)(M);K$16,F,M;D	M,M;C$281474976776192,Q;C	Q,(L)(M);D	J,J;AG(L)(J),J;K$32,F,M;D	M,M;BE$6,J,$16,J;A	J,(L)(M);K$36,F,J;D	J,J;A	G,(L)(J);a4:C E,8a;A H,16a;O ·gcasmFwdFn30894(SB);A 24a,E
C	m+0(FP),G
C	f,E;R	a7;a5:K$580,M,Q;D	Q,Q;A(L)(Q),Q;K$116,Q,Q;D	Q,Q;A(L)(Q),L;t	56(E),(Q,V);r	V,L;AF	aa;K	L<<4,Q,L;t(L),(L,z);C	Ty7(SB),Q;r	Q,L;j	a9;C	G,64a;C(z),G;K$12,H,F;C	M,H;O(G)
C	m+0(FP),G
A	40(G),L;N	L,a8;N	E,a6;C	f,E;R	a7;a6:C	32(G),H;C	64a,J;C$-1,F;A	F,(H)(J);a7:A	80(G),H;K$32,H,H;A	H,80(G)
A E,r0+16(FP)
Y(X)
a8:C	f,E
A E,r0+16(FP)
Y(X)
a9:C	L,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn3091(SB),$128-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),V;A	80(E),d;T$16,d,W;A	W,80(E);D	F,W;A(V)(W),c;AL$31,c,a0;C$1,J;R	a4;a0:P	c,J;AF	a1;C$1,J;R	a4;a1:
C	E,m+0(FP)
A	d,100a;C	W,112a;D	G,c;C	c,104a;A	f,(V)(c);A(V)(W),L;T$4,d,F;C	f,J;C$-1,M;C	G,Q;C	H,G;C	f,H;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn35784(SB)
C	m+0(FP),V
C	32(V),d;C	104a,W;A(d)(W),c;P$15,c;AD	NE,g;P$0,c;AD	GT,c;u	c,g,c;U	c,a2;A	100a,H;R	a3;a2:A	f,(d)(W);A	100a,H;T$4,H,J;D	J,J;A(d)(J),J;C	112a,F;A	J,(d)(F);a3:P$0,c;AD	EQ,J;C	V,E;C	H,d;a4:A	d,80(E);C	J,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn30923(SB),$16-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
C	32(E),M;K$784,H,H;D	H,H;A(M)(H),H;U	H,a3;U	J,a0;D	H,Q;A(M)(Q),Q;D	J,J;A	Q,(M)(J);a0:U	F,a1;K$4,H,J;D	J,J;A(M)(J),J;D	F,F;A	J,(M)(F);a1:U	G,a2;K$8,H,J;D	J,J;A(M)(J),J;D	G,F;A	J,(M)(F);a2:U	L,a7;K$12,H,H;D	H,H;A(M)(H),H;R	a6;a3:U	J,a4;D	J,H;A	f,(M)(H);a4:U	F,a5;D	F,H;A	f,(M)(H);a5:U	L,a7;C	f,H;a6:D	L,J;A	H,(M)(J);a7:C	f,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn30959(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;K$468,H,L;D	L,L;A(E)(L),L;U	L,a0;K$4,J,M;D	M,M;A(E)(M),M;K	F<<3,M,M;D	M,M;A(E)(M),Q;SMULL	G,L,L;K	L->63,L,L;K$32768,L,L;K	L>>16,Q,L;A	L,(E)(M);a0:K$472,H,H;D	H,H;A(E)(H),H;U	H,a1;K$4,J,J;D	J,J;A(E)(J),J;K	F<<3,J,J;K$4,J,J;D	J,J;A(E)(J),F;SMULL	G,H,H;K	H->63,H,H;K$32768,H,H;K	H>>16,F,H;A	H,(E)(J);a1:
Y(X)

TEXT ·Fn30982(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;C$65535,G;P	G,J;AS	a1;C	32(E),G;K$288,F,L;D	L,L;A(G)(L),L;P$0,L;AR	a0
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	L,64a;K$292,F,F;D	F,F;A(G)(F),F;C	f,M;R	a4;a0:C	f,E;R	a2;a1:C	f,E;a2:
A E,r0+24(FP)
Y(X)
a3:K$4,F,F;a4:D	F,Q;A(G)(Q),Q;U	Q,af;D	Q,V;Z(G)(V),d;D	H,W;Z(G)(W),W;P	d,W;j	af;A	F,72a;A	Q,76a;C	V,80a;A	M,68a;C	Q,H;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),F
A	l1+12(FP),G
P	G,E;w	a5;C	J,E
A	l0+8(FP),H
C	G,J;A	64a,L;A	68a,M;C	F,G;A	72a,F;R	af;a5:N	G,a6
A	l0+8(FP),E
C	f,L;R	ae;a6:C	80a,L;Z(F)(L),L;N	L,a7
A	l0+8(FP),E
C	f,L;C	E,V;R	ad;a7:A	76a,M;K$1,M,M;T$1,G,Q
A	l0+8(FP),H
C	H,E;R	a9;a8:K$1,M,M;T$1,Q,Q;C	V,H;a9:D	H,V;Z(F)(V),V;P	V,L;j	ac;U	V,ab;U	Q,aa;D	M,L;Z(F)(L),L;K$1,H,V;N	L,a8;C	f,L;R	ad;aa:C	H,V;R	ad;ab:C	H,V;R	ad;ac:C	H,V;ad:D	V,M;Z(F)(M),M;T	M,L,L;ae:U	L,ag;C	J,E
A	l0+8(FP),H
C	G,J;A	64a,L;A	68a,M;C	F,G;A	72a,F;af:K$1,M,M;P	M,L;j	a3;C	f,E;R	a2;ag:A	68a,E;R	a2

TEXT ·Fn31037(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
A	L,68a;C	32(E),M;T$16,L,Q;A	Q,80(E);K$128,H,Q;D	Q,Q;A(M)(Q),Q;K$52,Q,Q;D	Q,Q;A(M)(Q),Q;U	Q,a1;K$4,Q,V;D	V,V;D	Q,Q;A(M)(Q),Q;D	Q,Q;A(M)(Q),Q;t	56(E),(d,W);A(M)(V),H;r	W,Q;AF	a6;K	Q<<4,d,M;t(M),(M,z);C	Ty7(SB),Q;r	Q,M;j	a5
A	F,l2+16(FP)
A	G,l3+20(FP)
C(z),G;T$8,L,F;O(G)
C	m+0(FP),G
A	40(G),L;N	L,a2;C	32(G),H;A	68a,J;T$8,J,F;D	F,F;A(H)(F),F
A	l2+16(FP),L
D	L,L;A	F,(H)(L);T$4,J,F;D	F,F;A(H)(F),F
A	l3+20(FP),L
D	L,L;A	F,(H)(L);R	a4;a1:K$760,H,L;D	L,L;A(M)(L),L;K$1204,L,H;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn31039(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;U	M,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	68a,J;C	L,G;a4:A	J,80(G)
A E,r0+24(FP)
Y(X)
a5:C	M,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn31038(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
A	G,52a;C	32(E),L;T$16,G,M;A	M,80(E);K$128,H,M;D	M,M;A(L)(M),M;K$52,M,M;D	M,M;A(L)(M),M;U	M,a1;T$4,G,Q;D	Q,Q;A	F,(L)(Q);D	J,F;A(L)(F),F;T$8,G,Q;D	Q,Q;A	F,(L)(Q);K$4,M,F;D	F,F;D	M,M;A(L)(M),M;K$4,M,M;D	M,M;A(L)(M),M;t	56(E),(Q,V);A(L)(F),H;r	V,M;AF	a6;K	M<<4,Q,F;t(F),(F,z);C	Ty12(SB),L;r	L,F;j	a5;C(z),F;T$8,G,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	F,E;A	52a,G;R	a4;a1:K$760,H,F;D	F,F;A(L)(F),F;K$1236,F,M;D	M,M;A(L)(M),M;N	M,a4;K$1204,F,F;D	F,F;A(L)(F),H;C E,8a;S(H,J),16a;O ·gcasmFwdFn30820(SB)
C	m+0(FP),F
A	40(F),G;U	G,a3;a2:
Y(X)
a3:C	F,E;A	52a,G;a4:A	G,80(E)
Y(X)
a5:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn31134(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;A	f,(G)(M);K$80,F,Q;D	Q,Q;A(G)(Q),V;U	V,a0;C	f,V;R	a3;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	L,72a;C	M,88a;C	Q,80a;D	F,M;A(G)(M),G;T	H,J,M;A	M,76a;K$1,M,J;T$4,L,F;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn30775(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),L;C	80a,M;A	E,(L)(M);C	88a,Q;A(L)(Q),V;U	V,a1;C	G,E;A	72a,L;R	a3;a1:A	76a,H;U	H,a2;C	L,96a
A	l0+8(FP),J
C	H,F;C	E,H;C	G,E;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	76a,H
C	m+0(FP),G
C	96a,L;C	80a,M;C	88a,Q;a2:A(L)(M),J;K	J,H,H;D	H,H;k	f,(L)(H);A(L)(Q),H;C	G,E;A	72a,L;C	H,V;a3:A	L,80(E);C	V,E
A E,r0+24(FP)
Y(X)
a4:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn31287(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),L;A	96(E),M;T	M,L,M;P$65536,M;AO	a0;O Hp2(SB);R	a8;a0:C	32(E),M;T$32,L,L;A	L,80(E);K$556,H,L;D	L,L;A(M)(L),L;t	56(E),(M,Q);r	Q,L;AF	a7;K	L<<4,M,L;t(L),(L,z);C	Ty6(SB),M;r	M,L;j	a6
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),L;C	J,F;C	f,G;C$1886352244,J;O(L)
C	m+0(FP),L
A	40(L),M;N	M,a1;N	E,a5
A	l0+8(FP),G
K$492,G,F;A	F,68a;C	L,E
A	l1+12(FP),H
C$25741584,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn30831(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:U	E,a3;C	G,L;R	a5;a3:C	32(G),H;A	68a,J;D	J,J;A(H)(J),J;T$65536,J,J;BC$12,J,J;P$32,J;Af	a4;C	G,L;C$154,E;R	a5;a4:C	·_consts+1848(SB),F;K	J,F,J;D	J,J;Z(H)(J),E;C	G,L;a5:A	80(L),H;K$32,H,H;A	H,80(L)
A E,r0+16(FP)
Y(X)
a6:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AT$0;R	a8

TEXT ·Fn31311(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a8;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$928,H,F;D	F,F;A(G)(F),F;U	F,a2;K$100,H,L;D	L,L;K$104,H,M;D	M,M;K$588,H,Q;D	Q,Q;A(G)(Q),Q;K$64,Q,V;D	V,V;A(G)(V),V;t	56(E),(d,W);A(G)(L),L;A(G)(M),G;r	W,V;AF	a7;K	V<<4,d,M;t(M),(M,z);C	Ty12(SB),V;r	V,M;j	a6
C	E,m+0(FP)
A	H,l0+8(FP)
A	F,68a;A	L,60a;A	G,56a;A	Q,64a;C(z),G;K$68,F,J;O(G)
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),F;A	64a,G;K$60,G,G;D	G,G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a5;K	F<<4,G,F;t(F),(F,z);C	Ty12(SB),H;r	H,F;j	a4;C(z),F;A	68a,G;K$40,G,J
A	l0+8(FP),H
O(F)
C	m+0(FP),E
A	40(E),F;N	F,a1;A	68a,F;K$80,F,J;A	56a,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn30820(SB)
C	m+0(FP),E
A	40(E),F;N	F,a1;A	60a,H;A	68a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn30730(SB)
C	m+0(FP),F
A	40(F),G;U	G,a3;a1:
Y(X)
a2:C	E,F;a3:A	80(F),E;K$32,E,E;A	E,80(F)
Y(X)
a4:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:C	M,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AT$0;R	a8

TEXT ·Fn31319(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	F,F;A(L)(F),M;K$36,H,Q;D	Q,Q;A(L)(Q),V;P	M,V;Af	a0;C	f,H;R	a5;a0:K$80,H,V;D	V,V;A(L)(V),V;K$84,H,H;D	H,H;A(L)(H),H;K	H,V,H;T$4,H,V;P	V,M;Af	a1;C	f,H;R	a5;a1:K$3,M,V;A	V,(L)(F);K$2,M,F;D	F,F;Z(L)(F),F;K$1,M,V;D	V,V;Z(L)(V),V;D	M,M;Z(L)(M),M;BA$8,V,$8,V;AI	M<<16,V,M;AI	F,M,F;N	F,a2;C	f,H;R	a5;a2:K	J,F,J;P	H,J;Ad	a3;C	f,H;R	a5;a3:A(L)(Q),H;P	J,H;AS	a4;D	G,H;A	J,(L)(H);a4:AD	LS,H;a5:C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn31341(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;P$2,J;AV	a2;U	J,a1;P$1,J;w	a0;P$2,J;j	a5;K$388,H,J;D	J,J;AC(F)(J),J;K$388,H,H;C$65535,F;P	F,J;AB	NE,H,f,E
A E,r0+16(FP)
Y(X)
a0:K$268,H,E
A E,r0+16(FP)
Y(X)
a1:K$160,H,E
A E,r0+16(FP)
Y(X)
a2:P$4,J;AV	a4;P$3,J;j	a3;K$216,H,E
A E,r0+16(FP)
Y(X)
a3:K$305,H,J;D	J,J;Z(F)(J),J;K$308,H,H;P$0,J;AB	NE,H,f,E
A E,r0+16(FP)
Y(X)
a4:P$5,J;w	a7;P$6,J;j	a5;K$620,H,J;D	J,J;A(F)(J),J;K$620,H,H;P$0,J;AB	NE,H,f,H;R	a6;a5:C	f,H;a6:C	H,E
A E,r0+16(FP)
Y(X)
a7:K$492,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn31360(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$2756,H,G;D	G,G;A	J,(F)(G);K$48,J,G;D	G,G;C(F)(G),G;K$4,H,L;D	L,L;C	G,(F)(L);K$500,J,G;D	G,G;C(F)(G),G;K$12,H,L;D	L,L;C	G,(F)(L);K$28,J,G;D	G,G;A(F)(G),G;K$2748,H,L;D	L,L;AI$4,G,G;A	G,(F)(L);K$24,J,J;D	J,J;A(F)(J),J;u$-2,J,G;u$-3,J,L;K$2752,H,H;D	H,H;P$2,G;AD	EQ,G;AI$2,G,M;P$4,J;AB	EQ,M,G,G;P$2,J;AB	EQ,M,G,G;AI$4,G,M;P$1,L;AB	EQ,G,M,G;AI$8,G,L;P$2,J;AB	EQ,L,G,J;A	J,(F)(H);C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn3138(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;A	L,68a;T$32,L,M;A	M,80(E);K$8,J,Q;D	Q,Q;Z(G)(Q),Q;P$6,Q;w	a0;C	f,Q;R	a1;a0:
A	F,l2+16(FP)
A	M,84a;T$16,L,F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn3126(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),G
A	l0+8(FP),H
A	l2+16(FP),F
A	68a,L;A	84a,M;C	E,Q;C	Q,J
C	m+0(FP),E
a1:A	Q,80a;K$8,F,V;D	V,V;Z(G)(V),G;P$6,G;w	a2;C	f,G;R	a3;a2:A	J,72a;C	F,H;C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn3126(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;A	72a,J;C	E,F;C	F,G
C	m+0(FP),E
a3:A	G,76a;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13683(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),J
A	l0+8(FP),G
K$8,G,L;D	L,L;C$4,M;A	M,(J)(L);D	G,G;A	E,L;C	L,(J)(G);A	80a,E;U	E,a4;C	E,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	E,F;a4:A	76a,E;U	E,a7;C	E,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),F;U	F,a6;a5:C	f,E
A E,r0+24(FP)
Y(X)
a6:C	J,F;a7:A	68a,H;A	H,80(F);C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn31478(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);D	J,M;T$4,L,Q;D	Q,Q;A(G)(M),M;A	f,(G)(Q);N	M,a0;C$6,J;R	a2;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	L,76a;C	Q,80a;T$4,L,F;C	M,H;C$16,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn30775(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;C	32(G),H;C	80a,J;A(H)(J),J;U	J,a1;C	G,E;A	76a,L;R	a2;a1:K$8,E,F;D	F,F;C	f,(H)(F);D	E,F;C	f,(H)(F)
A	l0+8(FP),L
D	L,L;C(H)(L),L;C	L,(H)(F)
A	l1+12(FP),F
K$4,F,F;D	F,F;A(H)(F),L;K$12,E,M;D	M,M;A	L,(H)(M);A	E,(H)(F);C	G,E;A	76a,L;C	f,J;a2:A	L,80(E);C	J,E
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn31545(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;K$20,H,L;D	L,L;K$65,H,M;D	M,M;Z(G)(M),M;A(G)(L),L;U	M,a3;K$12,H,M;D	M,M;A(G)(M),H;K$56,H,M;D	M,M;AC(G)(M),M;K$20,H,Q;D	Q,Q;AC(G)(Q),Q;K$8,H,V;D	V,V;A(G)(V),V;K	Q,M,M;P	M,V;AS	a0
C	E,m+0(FP)
A	L,68a;C	f,J;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn30733(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;N	E,a5;C	32(G),G;A	68a,L;a0:D	L,H;AC(G)(H),H;N	H,a1;C$1,H;R	a4;a1:K$12,L,J;D	J,J;A(G)(J),J;K$2,L,F;D	F,F;AC(G)(F),F;T$1,F,F;K	H<<1,J,H;T$2,H,H;D	H,H;AG	F,(G)(H);R	a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:D	L,H;AC(G)(H),H;K$1,H,H;a4:D	L,J;AG	H,(G)(J);C	f,E;a5:
A E,r0+16(FP)
Y(X)

TEXT ·Fn31574(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$12,H,G;D	G,G;A(F)(G),G;K$8,H,L;D	L,L;A(F)(L),L;T	L,G,G;Al$3,G,$29,G;P	G,J;Ad	a2;K$4,H,H;D	H,H;A(F)(H),H;N	H,a0;C	f,J;R	a4;a0:D	H,H;A(F)(H),J;U	J,a1;C	f,J;R	a4;a1:C$130,J;A	J,(F)(H);C	f,E
A E,r0+16(FP)
Y(X)
a2:K	J<<3,L,H;D	H,J;K$4,H,H;D	H,H;A(F)(H),H;A(F)(J),J;P$1,H;j	a3;C	J,H;K	H->31,J,H;K$8192,H,H;Al$14,H,$18,J;R	a4;a3:P$2,H;w	a5;a4:C	J,E
A E,r0+16(FP)
Y(X)
a5:Ac$16,J,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn31575(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$12,H,F;D	F,F;A(J)(F),G;K$8,H,L;D	L,L;A(J)(L),L;P	G,L;j	a2;K$4,H,H;D	H,H;A(J)(H),H;N	H,a0;C	f,H;R	a6;a0:D	H,H;A(J)(H),F;U	F,a1;C	f,H;R	a6;a1:C$161,F;A	F,(J)(H);C	f,E
A E,r0+16(FP)
Y(X)
a2:T$4,G,L;D	L,L;A(J)(L),L;P$2,L;w	a5;K$4,H,H;D	H,H;A(J)(H),H;N	H,a3;C	f,H;R	a6;a3:D	H,H;A(J)(H),F;U	F,a4;C	f,H;R	a6;a4:C$160,F;A	F,(J)(H);C	f,E
A E,r0+16(FP)
Y(X)
a5:T$8,G,H;A	H,(J)(F);D	H,H;A(J)(H),H;a6:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn31576(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$12,H,F;D	F,F;A(J)(F),G;K$8,H,L;D	L,L;A(J)(L),L;P	G,L;j	a2;K$4,H,H;D	H,H;A(J)(H),H;N	H,a0;C	f,H;R	a4;a0:D	H,H;A(J)(H),F;U	F,a1;C	f,H;R	a4;a1:C$161,F;A	F,(J)(H);C	f,E
A E,r0+16(FP)
Y(X)
a2:T$8,G,H;A	H,(J)(F);D	H,H;T$4,G,F;D	F,F;A(J)(F),F;A(J)(H),H;P$1,F;j	a3;C	H,J;K	J->31,H,J;K$8192,J,J;Al$14,J,$18,H;R	a4;a3:P$2,F;w	a5;a4:C	H,E
A E,r0+16(FP)
Y(X)
a5:Ac$16,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn31743(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A	80(E),F;A	96(E),L;T	L,F,L;P$65536,L;AO	a0;O Hp2(SB);R	a8;a0:C	32(E),L;T$48,F,M;A	M,80(E);D	G,M;A(L)(M),L;P$0,L;AR	a1;C	f,H;R	a4;a1:
C	E,m+0(FP)
A	J,l1+12(FP)
A	G,l3+20(FP)
A	F,68a;C	M,80a;T$36,F,H;C E,8a;A H,16a;O ·gcasmFwdFn34399(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a5;C	32(J),F
A	l1+12(FP),H
D	H,G;A(F)(G),G;K$44,G,G;D	G,G;A(F)(G),F;t	56(J),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty4(SB),G;r	G,F;j	a6;A	E,76a;C(z),F;C	E,G;C	J,E;C	G,J;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a5;C$256,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a5;A	E,72a;N	E,a2;C	32(J),F;C	80a,G;C$7,L;A	L,(F)(G);R	a3;a2:C	E,H
A	l3+20(FP),F
C	J,E;A	76a,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn32112(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a5;C	E,J;a3:C	J,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn34397(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a5;C	J,E;A	68a,F;A	72a,H;a4:A	F,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a5:C	f,E
A E,r0+24(FP)
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn31778(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	G,M;A(L)(M),L;P$0,L;AV	a0
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l3+20(FP)
C	M,96a;R	a2;a0:C	f,E
A E,r0+24(FP)
Y(X)
a1:
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),G
C	E,F
C	m+0(FP),E
a2:P	F,J;AV	a8;A	F,92a;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn31796(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;A	E,88a;A	92a,L;K$25,L,L;BF	L,F0;C	G,E
A	l0+8(FP),H
C$1,J
A	l3+20(FP),F
C E,8a;A H,16a;l F0,24a;S(J,F),32a;O ·gcasmFwdFn31771(SB);A 40a,E
C	m+0(FP),G
A	40(G),L;N	L,a7
A	l0+8(FP),H
C	E,J
A	l3+20(FP),F
C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn31796(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;A	88a,L;P	L,E;j	a3;C	32(G),L;C	96a,M;A(L)(M),L;P$0,L;AR	a4;a3:A	92a,L;T$25,L,L;BF	L,F0;C	G,E
A	l0+8(FP),H
C	f,J
A	l3+20(FP),F
C E,8a;A H,16a;l F0,24a;S(J,F),32a;O ·gcasmFwdFn31771(SB);A 40a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;C	32(G),L;C	96a,M;A(L)(M),L;P$0,L;AR	a1;R	a5;a4:C$1,E;R	a6;a5:C	f,E;a6:
A E,r0+24(FP)
Y(X)
a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn31940(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	aa;a0:T$16,F,G;A	G,80(E);U	J,a5
C	E,m+0(FP)
A	F,60a;K$112,H,G;D	G,G;A(L)(G),G;U	G,a2;K$744,G,G;D	G,G;A(L)(G),M;U	M,a1;D	M,Q;A(L)(Q),Q;K$4,Q,Q;D	Q,Q;A(L)(Q),L;t	56(E),(Q,V);r	V,L;AF	a9;K	L<<4,Q,L;t(L),(L,z);C	Ty3(SB),Q;r	Q,L;j	a8
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,64a;C(z),J;C	M,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),L
A	l0+8(FP),H
A	l1+12(FP),J
A	60a,F;C	64a,G;a1:A	J,(L)(G);T$4,F,G;D	G,G;A	f,(L)(G);T$4,F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn31908(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	F,E;A	60a,F;R	a5;a2:D	J,G;A(L)(G),G;K$4,G,G;D	G,G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	a7;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),H;r	H,G;j	a6;C(z),F;C	J,H;O(F)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:
Y(X)
a4:C	J,E;A	60a,F;a5:A	F,80(E)
Y(X)
a6:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	L,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn31943(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	aa;a0:
C	E,m+0(FP)
A	F,60a;C	32(E),G;T$16,F,L;A	L,80(E);K$112,H,L;D	L,L;A(G)(L),L;U	L,a2;K$40,L,L;D	L,L;A(G)(L),M;U	M,a1;D	M,Q;A(G)(Q),Q;K$4,Q,Q;D	Q,Q;A(G)(Q),G;t	56(E),(Q,V);r	V,G;AF	a9;K	G<<4,Q,G;t(G),(G,z);C	Ty3(SB),Q;r	Q,G;j	a8
A	H,l0+8(FP)
A	J,l1+12(FP)
C	L,64a;C(z),J;C	M,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),G
A	l0+8(FP),H
A	l1+12(FP),J
A	60a,F;C	64a,L;a1:A	J,(G)(L);T$4,F,L;D	L,L;A	f,(G)(L);T$4,F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn31908(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	F,E;A	60a,F;R	a5;a2:U	J,a5;D	J,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a7;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),H;r	H,G;j	a6;C(z),F;C	J,H;O(F)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:
Y(X)
a4:C	J,E;A	60a,F;a5:A	F,80(E)
Y(X)
a6:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	G,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn32013(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;C$25840732,L;A	L,(G)(F);K$140,H,F;D	F,F;A(G)(F),F;U	F,a1;D	F,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a8;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a7;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),H
a1:K$72,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),F
A	l0+8(FP),G
K$68,G,L;D	L,L;A(F)(L),H;U	H,a2;D	H,L;A(F)(L),L;K$4,L,L;D	L,L;A(F)(L),F;t	56(E),(L,M);r	M,F;AF	a6;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),L;r	L,F;j	a5;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),G
a2:K$4,G,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:
Y(X)
a4:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a5:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn32176(SB),$64-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;A	F,(G)(M);P$12,F;Ad	a4
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	G,48a;A	L,36a;C	M,40a;AP$31,F,a0;C	F,E;C$12,H;U H,gcasmdivs96;AH$1,H;w gcasmdivs96;Am H,E,E;B gcasmdivd96;gcasmdivs96:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd96:R	a1;a0:K$1,F,E;C$12,H;U H,gcasmdivs112;AH$1,H;w gcasmdivs112;Am H,E,E;B gcasmdivd112;gcasmdivs112:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd112:T$1,E,E;a1:A	36a,H;P$4,H;w	a2;T$4,H,J;D	J,J;Ac$2,E,F;K	F<<1,F,F
A	l2+16(FP),G
T	F,G,F;C	48a,G;A	F,(G)(J);R	a3;a2:C	48a,G;a3:
A	l1+12(FP),F
K	F,E,J
C	m+0(FP),E
C	H,L;C	40a,M;a4:K$78,J,H;AY$3,H;w	a5;C	f,H;R	a7;a5:A	H,H;C$2748779070,F;Ak	H,F,F;ASR$38,F,Q;T	H->63,Q,Q;C$100,V;Az	V,J,Q,Q;AH$78,Q;w	a6;C$1,H;R	a7;a6:ASR$40,F,F;T	H->63,F,H;C$400,F;Az	F,J,H,H;AH$78,H;AD	EQ,H;a7:A(G)(M),J;A	L,80(E);T$1,J,F;P$5,F;C$31,F;C$30,G;AB	LO,F,G,G;P$0,J;AB	NE,G,F,J;P$0,H;AB	NE,J,G,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn32199(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;C	J,F;C$19,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn31686(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),H
A	l1+12(FP),J
D	J,J;A(H)(J),H;P$0,H;AV	a2;P$1397,E;Ar	a0;T$1397,E,H;D	H,H;C$4102655328,J;Ak	J,H,H;Ag$38,H,H;C$67,J;Az	H,E,J,J;T$1397,J,J;P$32,J;CSETM	HI,J;T	H<<1,J,H;R	a1;a0:C$1396,J;T	E,J,F;D	F,F;C$4102655328,G;Ak	G,F,F;Ag$38,F,F;K	F,F,G;C$67,L;AQ	F,E,L,F;T	F,J,J;P$34,J;AD	LO,J;T	J,G,J;K$2,J,H;a1:K	E,H,H;K$579,H,H;R	a3;a2:C	f,H;a3:C	H,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn32236(SB),$16-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),E;D	G,G;A(E)(G),L;P$0,L;AV	a2;K$8,H,L;D	L,L;A(E)(L),L;P	L,J;Ar	a0;T	L,J,J;K$4,H,L;D	L,L;A(E)(L),L;P	J,L;AR	a0;D	H,H;A(E)(H),H;K	J<<2,H,H;D	H,H;A(E)(H),H;N	H,a1;a0:C$1,H;A	H,(E)(G);R	a2;a1:K$8,F,J;D	J,J;u$255,H,G;A	G,(E)(J);K$4,F,J;D	J,J;y$8,H,$8,G;A	G,(E)(J);Al$16,H,$16,J;D	F,F;C$2147483391,G;AH	G,H;C$-1,H;AB	EQ,H,J,H;A	H,(E)(F)
Y(X)
a2:
Y(X)

TEXT ·Fn32306(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a8;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(E),J;T$32,F,F;A	F,80(E);D	H,F;C$25852212,G;A	G,(J)(F);K$8,H,H;C E,8a;A H,16a;O ·gcasmFwdFn32037(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),F
A	l0+8(FP),G
K$104,G,L;D	L,L;A	f,(F)(L)
A	l1+12(FP),F
P	G,F;w	a5;C	L,64a;K$8,F,F;C	E,H;C	J,E;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn32041(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),F
A	l1+12(FP),G
K$104,G,G;D	G,G;A(F)(G),H;U	H,a3;D	H,G;A(F)(G),G;K$12,G,G;D	G,G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a6;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(J),F;R	a4;a3:C	E,J;C	f,E;a4:C	64a,H;A	E,(F)(H)
A	l0+8(FP),G
a5:A	80(J),H;K$32,H,H;A	H,80(J);C	G,E
A E,r0+16(FP)
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn32520(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,G;Z(F)(G),G;P$100,G;w	a2;P$103,G;w	a0;P$112,G;j	a3;K$1,H,G;D	G,G;Z(F)(G),G;P$101,G;j	a3;K$2,H,G;D	G,G;Z(F)(G),G;P$114,G;j	a3;K$3,H,G;D	G,G;Z(F)(G),G;N	G,a3;C$9,E
A E,r0+16(FP)
Y(X)
a0:K$1,H,H;C$8676787,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E;U	E,a1
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),H
A	l1+12(FP),J
R	a3;a1:C$10,E
A E,r0+16(FP)
Y(X)
a2:K$1,H,H;C$8781194,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);A 24a,E;U	E,a6
C	m+0(FP),E
C	32(E),F
A	l0+8(FP),H
A	l1+12(FP),J
a3:D	J,J;A(F)(J),F;P$0,F;AR	a4;C$5,E;R	a5;a4:C	J,64a;C E,8a;A H,16a;O ·gcasmFwdFn33533(SB);A 24a,E;AL$31,E,a5
C	m+0(FP),H
C	32(H),H;C	64a,J;C$1,F;A	F,(H)(J);C$5,E;a5:
A E,r0+16(FP)
Y(X)
a6:C$8,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn32545(SB),$128-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),M;A	80(E),Q;A	Q,92a;T$16,Q,V;A	V,80(E);T$4,Q,V;D	V,V;C	V,112a;A	f,(M)(V);K$16,J,H;A	H,96a;K$24,J,V;D	V,V;A(M)(V),J;C	·_consts+1856(SB),V;K	F<<2,V,V;D	V,V;A(M)(V),F;T$4,Q,M;C	G,L;C	M,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn35200(SB);A 40a,E
C	m+0(FP),M
A	40(M),Q;N	Q,a9;A	96a,J;P	J,E;w	a8;C	32(M),J;A	92a,F;T$8,F,G;D	G,G;A	E,(J)(G)
A	l0+8(FP),L
K$4,L,Q;D	Q,Q;D	L,V;T$8,F,d;D	d,d;C	112a,W;A(J)(W),W;C$8,c;AG	c,(J)(Q);C$26254004,c;A	c,(J)(V);A(J)(d),H;N	H,a0;C$2,E;AG	E,(J)(Q);R	a7;a0:AH$1,W;Ar	a1;w	a3;K	W<<1,H,E;D	E,E;AC(J)(E),E;U	E,a2;a1:C$1,E;AG	E,(J)(Q);K$12,L,E;D	E,E;C	f,(J)(E);R	a7;a2:C$8,E;R	a4;a3:C	G,112a;C	Q,104a;A	H,100a;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn35766(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;C	104a,G;AC(F)(G),L;A	100a,H;C	J,M;C	G,Q;C	E,W;C	F,J;C	L,E;A	92a,F;C	112a,G
A	l0+8(FP),L
a4:P$1023,W;AV	a5;u$31,E,E;AI	W<<5,E,E;R	a6;a5:K$8,L,V;D	V,V;A	W,(J)(V);AI$-32,E,E;a6:K$16,L,V;D	V,V;A	H,(J)(V);AG	E,(J)(Q);K$12,L,E;D	E,E;K$1,W,H;A	H,(J)(E);a7:A(J)(G),E;T$12,F,H;D	H,H;A	E,(J)(H);R	ab;a8:C	M,E
A	l0+8(FP),H
C$3,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn35508(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,aa;a9:
Y(X)
aa:A	92a,F;C	G,M;ab:A	F,80(M)
Y(X)

TEXT ·Fn32652(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$8,H,F;D	F,F;C$25858472,G;A	G,(J)(F);K$4,H,F;D	F,F;C$25858428,G;A	G,(J)(F);D	H,F;C$25858376,G;A	G,(J)(F);K$264,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a1
A	l0+8(FP),J
K$184,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a1
A	l0+8(FP),J
K$120,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),J
A	l0+8(FP),F
K$72,F,G;D	G,G;Z(J)(G),G;U	G,a0;K$64,F,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1
A	l0+8(FP),F
a0:K$44,F,H;C E,8a;A H,16a;O ·gcasmFwdFn32298(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;U	J,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)

TEXT ·Fn3271(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$4,H,L;D	L,L;AC(G)(L),L;C	L,M;AL$0,M,a0;K$4,J,H;D	H,H;AC(G)(H),H;C	H,G;R	a3;a0:K$4,J,M;D	M,M;AC(G)(M),M;C	M,Q;AL$0,Q,a1;C	f,G;R	a3;a1:K$8,H,Q;D	Q,Q;A(G)(Q),Q;K$8,J,V;D	V,V;A(G)(V),V;AG	L,d;y$5,d,$27,W;AG	M,M;y$5,M,$27,c;P$0,d;AB	LT,Q,W,Q;P$0,M;AB	LT,V,c,V;P	Q,V;w	a2;C	f,G;R	a3;a2:K$16,J,V;D	V,V;A(G)(V),V;u$2,M,M;K$6,J,d;K$16,H,W;D	W,W;A(G)(W),G;u$2,L,L;K$6,H,W;K	Q,Q,F;P$0,M;AB	NE,d,V,J;P$0,L;AB	NE,W,G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37983(SB);A 32a,E;P$0,E;AD	EQ,G;a3:u$1,G,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn32735(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),J;U	J,a3
C	E,m+0(FP)
A	J,60a;K$52,J,H;C E,8a;A H,16a;O ·gcasmFwdFn32728(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),J;A	60a,H;K$4,H,F;D	F,F;A(J)(F),G;P$0,G;AR	a1;C	F,64a;C	f,L;C	f,M;R	a5;a0:
Y(X)
a1:K$16,H,F;D	F,F;Z(J)(F),F;U	F,a2;K$8,H,F;D	F,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;A	60a,H;a2:C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;N	J,a0;a3:
Y(X)
a4:K$4,L,L;a5:K$8,H,Q;D	Q,Q;A(J)(Q),Q;K	Q,L,Q;D	Q,Q;A(J)(Q),Q;U	Q,a6;A	L,56a;A	Q,52a;A	M,48a;K$8,Q,H;C E,8a;A H,16a;O ·gcasmFwdFn32729(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;A	52a,H;C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;C	32(E),J;C	64a,F;A(J)(F),G;A	60a,H;A	56a,L;A	48a,M;a6:K$1,M,M;P	M,G;AV	a4;R	a1

TEXT ·Fn32759(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;C E,8a;S(H,J),16a;O ·gcasmFwdFn32062(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;D	E,L;C$25861952,M;A	M,(G)(L)
A	l1+12(FP),J
P	J,E;w	a4;A	E,68a;C	E,H;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn32063(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),H
A	l1+12(FP),J
K$76,J,F;D	F,F;Z(H)(F),F;A	68a,E;K$76,E,G;D	G,G;k	F,(H)(G);K$80,J,F;D	F,F;C(H)(F),F;K$80,E,G;D	G,G;C	F,(H)(G);K$88,J,F;D	F,F;C(H)(F),F;K$88,E,G;D	G,G;C	F,(H)(G);K$96,J,F;D	F,F;Z(H)(F),F;K$96,E,G;D	G,G;k	F,(H)(G);K$98,E,F;K$98,J,G;C$3,L;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:K$2,F,F;K$2,G,G;T$1,L,L;a2:D	G,M;AC(H)(M),M;D	F,Q;AG	M,(H)(Q);U	M,a3;P$1,L;AS	a1;a3:K$104,E,F;D	F,F;AG	f,(H)(F);K$97,J,F;D	F,F;Z(H)(F),F;K$97,E,G;D	G,G;k	F,(H)(G);K$108,J,J;D	J,J;A(H)(J),J;K$108,E,F;D	F,F;A	J,(H)(F);a4:
A E,r0+16(FP)
Y(X)

TEXT ·Fn32782(SB),$64-12
I
C m+0(FP),E
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);C	·_consts+1864(SB),F;A	f,(G)(F);C	·_consts+1872(SB),F;A(G)(F),H;U	H,a1;D	H,F;A(G)(F),F;K$4,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),G;C	·_consts+1872(SB),J;A	f,(G)(J);a1:C	·_consts+1880(SB),J;A	f,(G)(J);C	·_consts+1888(SB),J;A(G)(J),H;U	H,a4;C E,8a;A H,16a;O ·gcasmFwdFn35245(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+8(FP)
Y(X)
a3:C	32(J),H;C	·_consts+1888(SB),F;A	f,(H)(F);C	J,E;a4:A	80(E),H;K$32,H,H;A	H,80(E);C$1,E
A E,r0+8(FP)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn32951(SB),$64-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),H;D	F,F;A(H)(F),F;P$0,F;AV	a6;C	·_consts+1896(SB),F;Z(H)(F),H;P$0,H;C$1502,H;AB	NE,H,f,H;P	H,J;Ar	a2
C	E,m+0(FP)
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn32948(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a0
A	l1+12(FP),J
C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn35425(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;N	E,a3;C	32(F),H;C	·_consts+1896(SB),J;Z(H)(J),H;P$0,H;C$1502,H;AB	NE,H,f,H
A	l1+12(FP),J
P	H,J;AR	a2;C	F,E;C E,8a;O ·gcasmFwdFn32948(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a0
A	l1+12(FP),F
T$1,F,J;C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn35425(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a1;a0:C	f,E
A E,r0+24(FP)
Y(X)
a1:N	E,a5
A	l1+12(FP),J
a2:A	J,H;C$25,J;Ak	H,J,H;K$11,H,J;C$8943875914525843208,F;SMULH	F,J,F;ASR$4,F,F;T	J->63,F,J;K	J<<5,J,J;T	J,H,H;K$11,H,H;r$8,H;Ar	a4;a3:C$365,E;R	a7;a4:C$366,E
A E,r0+24(FP)
Y(X)
a5:C$366,E
A E,r0+24(FP)
Y(X)
a6:C	f,E;a7:
A E,r0+24(FP)
Y(X)

TEXT ·Fn33051(SB),$112-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,84a;T$112,M,Q;A	Q,80(E);T$104,M,Q;D	Q,Q;C	Q,96a;A	G,(L)(Q);K$80,H,F;A	F,88a;T$100,M,H;T$104,M,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn34966(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;A	E,92a;C	32(G),F;C	96a,L;A(F)(L),L;A	84a,M;T$108,M,M;D	M,M;A	L,(F)(M);C	E,H;A	88a,J;C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn34968(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;U	E,a0;C	32(F),M;R	a3;a0:C	F,E;A	92a,H;C E,8a;A H,16a;O ·gcasmFwdFn34967(SB)
C	m+0(FP),J
A	40(J),F;N	F,a1;A	84a,E;A	E,80(J)
Y(X)
a1:
Y(X)
a2:C	32(F),M;a3:A	92a,Q;K$92,Q,V;D	V,V;A(M)(V),L;K$24,Q,M;C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
C	M,F
A	l2+16(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn33053(SB)
C	m+0(FP),E
A	40(E),M;N	M,a1;A	92a,H;A	88a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn34968(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;N	E,a2;R	a0

TEXT ·Fn33070(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$80,H,G;D	G,G;C	G,80a;A(F)(G),L;K$84,H,M;D	M,M;A(F)(M),Q;P	L,Q;w	a1;U	Q,a0;D	Q,L;A(F)(L),L;K$4,L,L;D	L,L;A(F)(L),F;t	56(E),(L,V);r	V,F;AF	ab;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),L;r	L,F;j	aa;C	M,72a;C(z),J;C	Q,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F;C	80a,G;A(F)(G),L
A	l0+8(FP),H
C	72a,M;a0:A	f,(F)(M);a1:U	L,a2;D	L,M;A(F)(M),M;K$4,M,M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a9;K	F<<4,M,F;t(F),(F,z);C	Ty3(SB),M;r	M,F;j	a8;C(z),J;C	L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F
A	l0+8(FP),H
C	80a,G;a2:A	f,(F)(G);K$92,H,G;D	G,G;A(F)(G),L;U	L,a3;D	L,M;A(F)(M),M;K$4,M,M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a7;K	F<<4,M,F;t(F),(F,z);C	Ty3(SB),M;r	M,F;j	a6;C	G,80a;C(z),J;C	L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F
A	l0+8(FP),H
C	80a,G;a3:A	f,(F)(G);K$16,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;U	J,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)
a6:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);AT$0

TEXT ·Fn33118(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	J,G;A(F)(G),L;P$0,L;AV	a2;K$12,H,L;D	L,L;A(F)(L),L;P$0,L;AV	a4
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,64a;C$136,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),G;N	E,a0;C	64a,H;A(G)(H),J;P$0,J;AV	a2;C$7,J;A	J,(G)(H);C	f,E
A E,r0+16(FP)
Y(X)
a0:
A	l0+8(FP),L
K$4,L,L;D	L,L;A(G)(L),G;C	E,H
A	l1+12(FP),F
C	J,E;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn33119(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;C	32(G),F;C	64a,L;A(F)(L),L;P$0,L;AR	a3;D	E,L;A(F)(L),L;K$4,L,L;D	L,L;A(F)(L),F;t	56(G),(L,M);r	M,F;AF	a6;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	a5;C(z),J;C	E,H;C	G,E;O(J)
C	m+0(FP),J
A	40(J),J;U	J,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:
A E,r0+16(FP)
Y(X)
a4:A	L,(F)(G);C	f,E
A E,r0+16(FP)
Y(X)
a5:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AT$0

TEXT ·Fn33128(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;C$25874360,L;A	L,(G)(F);K$68,H,F;D	F,F;A(G)(F),F;U	F,a1;D	F,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a8;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a7;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),G
A	l0+8(FP),H
a1:K$72,H,F;D	F,F;A(G)(F),F;U	F,a2;D	F,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a6;K	G<<4,L,G;t(G),(G,z);C	Ty3(SB),L;r	L,G;j	a5;C(z),J;C	F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),H
a2:K$140,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),J
K$76,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a3
A	l0+8(FP),J
K$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)
a5:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn33471(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),Q;K$4,H,V;D	V,V;AG(Q)(V),d;N	J,a0;AP$0,d,a2;a0:K$8,H,W;D	W,W;A(Q)(W),c;y$5,d,$27,g;P$0,d;AB	LT,c,g,c;P	c,J;AF	a3;P$1023,J;AV	a1;u$31,d,d;AI	J<<5,d,d;AG	d,(Q)(V);R	a3;a1:A	J,(Q)(W);AI$65504,d,d;AG	d,(Q)(V);R	a3;a2:Z(Q)(V),d;AL$0,d,a3;C$2,d;AG	d,(Q)(V);a3:
C	E,m+0(FP)
C	f,J;C	f,F;C	f,G;C	f,L;C	f,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn35518(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),Q;U	Q,a4
Y(X)
a4:
Y(X)

TEXT ·Fn33530(SB),$80-12
I
C m+0(FP),E
C	32(E),J;C	·_consts+1904(SB),F;A(J)(F),H;U	H,a4
C	E,m+0(FP)
A	H,60a;D	H,F;A(J)(F),G;U	G,a0;C	F,64a;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),J;A	60a,H;C	64a,F;a0:A	f,(J)(F);K$4,H,F;D	F,F;A(J)(F),G;U	G,a1;C	F,64a;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),J;A	60a,H;C	64a,F;a1:A	f,(J)(F);K$8,H,F;D	F,F;A(J)(F),J;U	J,a2;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;A	60a,H;a2:C E,8a;A H,16a;O ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),J;R	a4;a3:C	f,E
A E,r0+8(FP)
Y(X)
a4:C	·_consts+1912(SB),H;A	f,(J)(H);C	·_consts+1904(SB),H;A	f,(J)(H);C$1,E
A E,r0+8(FP)
Y(X)

TEXT ·Fn33546(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;T$16,G,L;A	L,80(E);D	J,L;A(F)(L),L;K$4,L,M;D	M,M;AC(F)(M),M;C$17,Q;AY	Q,M;w	a0;C	f,L;R	a2;a0:AL$1,M,a1;K$6,L,L;R	a2;a1:K$16,L,L;D	L,L;A(F)(L),L;a2:K$4,J,M;D	M,M;A(F)(M),M;T$4,G,Q;D	Q,Q;K	M<<1,L,L;A	L,(F)(Q);K$8,J,J;D	J,J;A(F)(J),J;K$4,H,L;D	L,L;C$8,V;AG	V,(F)(L);D	H,V;C$26254004,d;A	d,(F)(V);T$4,G,V;D	V,V;T	M,J,J;A(F)(V),M;N	M,a3;C$2,H;AG	H,(F)(L);R	aa;a3:AH$1,J;Ar	a4;AD	EQ,V;AL$0,V,a5;a4:C$1,J;AG	J,(F)(L);K$12,H,H;D	H,H;C	f,(F)(H);R	aa;a5:w	a6;C$8,V;R	a7;a6:
C	E,m+0(FP)
A	H,l0+8(FP)
A	G,64a;C	Q,80a;C	L,72a;A	M,68a;C	M,H;C E,8a;A H,16a;O ·gcasmFwdFn35766(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;C	72a,G;AC(F)(G),L
A	l0+8(FP),H
A	68a,M;C	80a,Q;C	L,V;C	G,L;A	64a,G;C	E,d;C	J,E;C	d,J;a7:P$1023,J;AV	a8;u$31,V,V;AI	J<<5,V,V;R	a9;a8:K$8,H,d;D	d,d;A	J,(F)(d);AI$-32,V,V;a9:K$16,H,d;D	d,d;A	M,(F)(d);AG	V,(F)(L);K$12,H,H;D	H,H;A	J,(F)(H);aa:A(F)(Q),H;T$8,G,J;D	J,J;A	H,(F)(J);A	G,80(E)
Y(X)

TEXT ·Fn33584(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;A	80(E),L;A	L,80a;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;C	M,96a;A	f,(G)(M);T$4,L,F;A	F,92a;C	f,H;C$9393026,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn35679(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;A	E,84a;C	E,H;C$8591141,J;C	f,F;C	G,E;A	92a,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35666(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a0;A	E,88a;C	E,H
A	l0+8(FP),J
A	92a,F;C	L,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn33583(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;A	88a,H;C	E,J;C	f,F;C	G,E;A	92a,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35656(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a0;A	E,76a;C	32(L),J;C	96a,F;A(J)(F),J;A	J,72a;C	L,E;A	88a,H;C E,8a;A H,16a;O ·gcasmFwdFn35641(SB)
C	m+0(FP),E
A	40(E),J;N	J,a0;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn35641(SB)
C	m+0(FP),J
A	40(J),F;U	F,a1;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:A	80a,H;A	H,80(J);A	72a,H;P$0,H;A	76a,H;AB	LE,H,f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn33585(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;D	J,L;A(G)(L),G;P$0,G;AR	a0;C	f,H;R	a3;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	L,96a;C	f,H;C	J,F;C$9393026,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn35679(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;A	E,88a;C	E,H;C$8591141,J;C	f,F;C	G,E
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35666(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a1;A	E,92a;C	E,H
A	l0+8(FP),J
A	l1+12(FP),F
C	L,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn33583(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;A	E,84a;C	G,E;A	88a,H;C$8565323,J;A	92a,F
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35666(SB);A 32a,E
C	m+0(FP),E
A	40(E),L;N	L,a1;A	92a,H;A	84a,J;C	f,F
A	l1+12(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35656(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a1;A	E,80a;C	32(L),J;C	96a,F;A(J)(F),J;A	J,76a;C	L,E;A	92a,H;C E,8a;A H,16a;O ·gcasmFwdFn35641(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;A	88a,H;C E,8a;A H,16a;O ·gcasmFwdFn35641(SB)
C	m+0(FP),J
A	40(J),J;U	J,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:A	76a,H;P$0,H;A	80a,H;AB	LE,H,f,H;a3:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn33674(SB),$96-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
l l3+24(FP),F0
A l4+32(FP),G
C	32(E),L;A	80(E),M;T$128,M,Q;A	Q,80(E);D	H,V;A(L)(V),d;K$40,d,d;D	d,d;A(L)(d),L;t	56(E),(d,W);r	W,L;AF	aa;K	L<<4,d,L;t(L),(L,z);C	Ty6(SB),d;r	d,L;j	a9
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
l	F0,l3+24(FP)
A	G,l4+32(FP)
A	M,72a;A	Q,76a;C	V,80a;C(z),L;O(L)
C	m+0(FP),E
A	40(E),L;N	L,a2;C	32(E),G
A	l4+32(FP),L
K$4,L,M;D	M,M;AC(G)(M),M;P$31,M;AS	a4;A	72a,M;T$124,M,Q;D	Q,Q;AG	f,(G)(Q);A	76a,F;D	F,V;C$26254004,d;A	d,(G)(V);P$64,M;j	a0;C$2,V;AG	V,(G)(Q);R	a1;a0:T$64,M,V;T$112,M,d;D	d,d;A	V,(G)(d);AG	f,(G)(Q);T$116,M,Q;D	Q,Q;C$32,V;A	V,(G)(Q);a1:C	80a,Q;A(G)(Q),V;K$28,V,V;D	V,V;A(G)(V),G;t	56(E),(V,d);r	d,G;AF	a8;K	G<<4,V,G;t(G),(G,z);C	Ty14(SB),H;r	H,G;j	a7;C(z),G
A	l0+8(FP),H
A	l1+12(FP),J
l	l3+24(FP),F0
O(G)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),L;C	80a,M;A(L)(M),M;K$36,M,M;D	M,M;A(L)(M),L;t	56(E),(M,Q);r	Q,L;AF	a6;K	L<<4,M,L;t(L),(L,z);C	Ty6(SB),H;r	H,L;j	a5;C(z),L
A	l0+8(FP),H
A	76a,J
A	l2+16(FP),F
A	l4+32(FP),G
O(L)
C	m+0(FP),E
A	40(E),L;N	L,a2;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+40(FP)
Y(X)
a3:C	J,E
A	l4+32(FP),L
a4:A	72a,H;A	H,80(E);C	L,E
A E,r0+40(FP)
Y(X)
a5:C	L,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	G,E;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	L,E;C	d,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);AT$0

TEXT ·Fn33739(SB),$64-12
I
C m+0(FP),E
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
C	32(E),G;T$32,F,F;A	F,80(E);C	·_consts+1920(SB),F;A(G)(F),H;U	H,a1;C E,8a;A H,16a;O ·gcasmFwdFn35245(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),G;C	·_consts+1920(SB),F;A	f,(G)(F);a1:C	·_consts+1928(SB),F;A	f,(G)(F);C	·_consts+1936(SB),F;A(G)(F),H;U	H,a2;D	H,F;A(G)(F),F;K$4,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),G;C	·_consts+1936(SB),H;A	f,(G)(H);R	a3;a2:C	E,J;a3:C	·_consts+1944(SB),H;A	f,(G)(H);A	80(J),H;K$32,H,H;A	H,80(J);C$1,E
A E,r0+8(FP)
Y(X)
a4:C	f,E
A E,r0+8(FP)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn33764(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;P	H,J;w	af;C	32(E),F;D	H,G;A(F)(G),G;T$4,G,G;D	G,G;A(F)(G),G;K$4,G,G;D	G,G;A(F)(G),G;D	J,L;A(F)(L),L;T$4,L,L;D	L,L;A(F)(L),L;K$4,L,L;D	L,L;A(F)(L),L;P	G,L;w	a0;C	f,H;R	ae;a0:K$68,H,G;D	G,G;A(F)(G),G;K$68,J,L;D	L,L;A(F)(L),L;P	G,L;w	a1;C	f,H;R	ae;a1:K$72,H,G;D	G,G;A(F)(G),G;K$72,J,L;D	L,L;A(F)(L),L;P	G,L;w	a2;C	f,H;R	ae;a2:K$76,H,G;D	G,G;A(F)(G),G;K$76,J,L;D	L,L;A(F)(L),L;P	G,L;j	a3;C$1,G;R	ab;a3:D	G,M;A(F)(M),M;T$4,M,M;D	M,M;A(F)(M),M;K$4,M,M;D	M,M;A(F)(M),M;D	L,Q;A(F)(Q),Q;T$4,Q,Q;D	Q,Q;A(F)(Q),Q;K$4,Q,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a4;C	f,G;R	ab;a4:K$4,G,M;D	M,M;A(F)(M),M;K$4,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a5;C	f,G;R	ab;a5:K$8,G,M;D	M,M;A(F)(M),M;K$8,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a6;C	f,G;R	ab;a6:K$12,G,M;D	M,M;A(F)(M),M;K$12,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a7;C	f,G;R	ab;a7:K$16,G,M;D	M,M;A(F)(M),M;K$16,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a8;C	f,G;R	ab;a8:K$20,G,M;D	M,M;A(F)(M),M;K$20,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	a9;C	f,G;R	ab;a9:K$24,G,M;D	M,M;A(F)(M),M;K$24,L,Q;D	Q,Q;A(F)(Q),Q;P	M,Q;w	aa;C	f,G;R	ab;aa:K$28,G,G;D	G,G;A(F)(G),G;K$28,L,L;D	L,L;A(F)(L),L;P	G,L;AD	EQ,G;ab:N	G,ac;C	f,H;R	ae;ac:K$80,H,G;D	G,G;A(F)(G),G;K$80,J,L;D	L,L;A(F)(L),L;P	G,L;w	ad;C	f,H;R	ae;ad:K$84,H,H;D	H,H;A(F)(H),H;K$84,J,J;D	J,J;A(F)(J),J;P	H,J;AD	EQ,H;ae:C	H,E
A E,r0+16(FP)
Y(X)
af:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn33855(SB),$80-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;A	80(E),M;A	M,64a;T$48,M,Q;A	Q,80(E);T$32,M,Q;D	Q,Q;C	f,(L)(Q);T$40,M,Q;D	Q,Q;A	f,(L)(Q);T$24,M,Q;D	Q,Q;C	f,(L)(Q);T$8,M,Q;D	Q,Q;AG	f,(L)(Q);T$12,M,Q;D	Q,Q;C$9844351,V;A	V,(L)(Q);T$16,M,Q;D	Q,Q;A	V,(L)(Q);D	H,Q;A(L)(Q),J;K$4,H,Q;D	Q,Q;A(L)(Q),F;A	F,68a;T$40,M,H;T$44,M,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn32386(SB);l 32a,F0
C	m+0(FP),L
C	32(L),M;A	64a,Q;T$44,Q,V;D	V,V;A(M)(V),V;A	68a,d;P	d,V;w	a0
A	l1+12(FP),E
D	E,E;C$3,H;A	H,(M)(E);a0:A	Q,80(L)
l F0,r0+16(FP)
Y(X)

TEXT ·Fn33926(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),J;K$380,H,F;D	F,F;A(J)(F),G;K$376,H,H;D	H,H;A(J)(H),H;P	G,H;w	a1;T$2,G,L;A	L,(J)(F);D	L,M;AC(J)(M),M;C	M,Q;P	L,H;w	a0;u$64512,M,H;C$56320,L;P	L,H;j	a0;T$4,G,H;D	H,G;AC(J)(G),G;u$64512,G,L;C$55296,M;P	M,L;j	a0;A	H,(J)(F);C	G,H;K	H<<10,Q,H;C$56613888,J;T	J,H,Q;a0:C	Q,E
A E,r0+16(FP)
Y(X)
a1:C$-1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn34024(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ac;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$20,H,F;D	F,F;A(G)(F),F;K$16,H,L;D	L,L;AG(G)(L),L;y$5,L,$27,M;P$0,L;AB	LT,F,M,F;N	F,a1;C$1,H;R	a9;a1:
A	J,l1+12(FP)
N	F,a2;C$65535,L;R	a4;a2:K$28,H,M;D	M,M;A(G)(M),M;AL$1,L,a3;K$18,H,M;a3:D	M,L;AC(G)(L),L;u$63488,L,Q;C$55296,V;P	V,Q;j	a4;AP$10,L,a4;P$1,F;w	a4;K$2,M,F;D	F,F;AC(G)(F),F;u$64512,F,M;C$56320,Q;P	Q,M;j	a4;K	L<<10,F,F;C$56613888,L;T	L,F,F;R	a5;a4:C	L,F;a5:
C	E,m+0(FP)
A	F,68a;K$76,H,L;D	L,L;A(G)(L),H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn33996(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a6;A	68a,H;u$255,H,H
A	l1+12(FP),J
P	H,J;AD	EQ,H;C	F,E;R	a9;a6:C	32(F),G;D	E,L;A(G)(L),L;K$16,L,L;D	L,L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	ab;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),H;r	H,G;j	aa;C(z),G;C	E,H
A	l1+12(FP),J
C	F,E;O(G)
C	m+0(FP),F
A	40(F),G;U	G,a8;a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	E,H;C	F,E;a9:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
aa:C	G,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn34025(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	ac;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$16,H,F;D	F,F;A(G)(F),F;K$12,H,L;D	L,L;AG(G)(L),L;y$5,L,$27,M;P$0,L;AB	LT,F,M,F;N	F,a1;C$1,H;R	a9;a1:
A	J,l1+12(FP)
N	F,a2;C$65535,L;R	a4;a2:K$24,H,M;D	M,M;A(G)(M),M;AL$1,L,a3;K$14,H,M;a3:D	M,L;AC(G)(L),L;u$63488,L,Q;C$55296,V;P	V,Q;j	a4;AP$10,L,a4;P$1,F;w	a4;K$2,M,F;D	F,F;AC(G)(F),F;u$64512,F,M;C$56320,Q;P	Q,M;j	a4;K	L<<10,F,F;C$56613888,L;T	L,F,F;R	a5;a4:C	L,F;a5:
C	E,m+0(FP)
A	F,68a;K$72,H,L;D	L,L;A(G)(L),H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn33996(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;N	E,a6;A	68a,H;u$255,H,H
A	l1+12(FP),J
P	H,J;AD	EQ,H;C	F,E;R	a9;a6:C	32(F),G;D	E,L;A(G)(L),L;K$16,L,L;D	L,L;A(G)(L),G;t	56(F),(L,M);r	M,G;AF	ab;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),H;r	H,G;j	aa;C(z),G;C	E,H
A	l1+12(FP),J
C	F,E;O(G)
C	m+0(FP),F
A	40(F),G;U	G,a8;a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	E,H;C	F,E;a9:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+16(FP)
Y(X)
aa:C	G,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn34155(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C$80,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a0;U	E,a4;A	E,88a;C	E,H;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn34168(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),J;D	E,G;C$25893512,L;A	L,(J)(G)
A	l0+8(FP),G
K$76,G,G;D	G,G;A(J)(G),G;C	f,H;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	L,H;a2:K$2,H,L;K	G,H,M;D	M,M;AC(J)(M),M;C$65535,Q;P	Q,M;j	a1;A	E,76a;A	G,72a;A	H,84a;A	L,92a;C	F,E;C	L,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	40(J),G;N	G,a0;U	E,a3;A	84a,G;AH$2,G;w	a3;A	E,80a;C	F,96a;C	E,H;A	92a,F;C	J,E;A	72a,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	80a,E;C	96a,F;a3:A	76a,H;K$76,H,H;D	H,H;A	E,(F)(H);A	88a,E;a4:
A E,r0+16(FP)
Y(X)

TEXT ·Fn34158(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;A	G,72a;T$16,G,G;A	G,80(E);D	J,J;A(F)(J),H;A	H,76a;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	76a,H;K	E,H,G;K$1,G,G;D	G,G;k(F)(G),G;A	72a,L;T$4,L,M;D	M,M;C	M,80a;A	f,(F)(M);T$4,L,F;C	J,E;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn34336(SB);A 32a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),F;C	80a,G;A(F)(G),F;P$0,F;AR	a0;C	f,E;R	a4;a0:A	E,68a;C	J,E;C$80,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a1;C	f,E;R	a4;a1:C	E,H;C	f,F;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn34166(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	32(G),H;K$76,E,J;D	J,J;A	68a,F;A	F,(H)(J);D	E,J;C$25894088,F;A	F,(H)(J);C	G,J;a4:A	72a,H;A	H,80(J)
A E,r0+16(FP)
Y(X)

TEXT ·Fn34197(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),L;A	L,80a;T$80,L,L;A	L,80(E);C$25885348,J;C$25866540,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn15043(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a1;C	32(L),F;U	E,a0
A	l0+8(FP),H
K$116,H,H;D	H,H;A(F)(H),H;R	a3;a0:A	80a,G;T$4,G,M;D	M,M;A	f,(F)(M);T$64,G,M;D	M,M;C$2,Q;AG	Q,(F)(M);T$68,G,M;D	M,M;C$26254004,Q;A	Q,(F)(M);T$68,G,H;A	H,84a
A	l0+8(FP),F
K$4,F,J;C	L,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a1;A	80a,F;T$4,F,J;A	84a,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn34194(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;A	E,76a;C	F,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	J,L;A	76a,H;a3:A	80a,J;A	J,80(L);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn3423(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$24,H,F;D	F,F;C	F,96a;A(J)(F),F;K$16,H,G;D	G,G;A(J)(G),J;An	J,J;y$30,J,$1,J;T	J,F,J;Ac$4,J,J;K$88,J,H;C E,8a;A H,16a;O ·gcasmFwdFn11462(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;A	E,68a;C	32(J),F;K$32,E,G;D	G,G;C	G,88a;C	f,(F)(G);K$24,E,G;D	G,G;C	G,80a;C	f,(F)(G);K$16,E,G;D	G,G;C	f,(F)(G);K$8,E,G;D	G,G;C	G,72a;C	f,(F)(G);D	E,G;C	f,(F)(G);K$40,E,H;A	H,64a;C	J,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),H;A	68a,J;K$64,J,F;D	F,F;A	f,(H)(F);C	96a,F;A(H)(F),F;U	F,a4
A	l0+8(FP),G
K$19,G,L;D	L,L;Z(H)(L),L;AL$1,L,a0;K$216,G,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,G,L;R	a2;a1:C	·_consts+152(SB),M;A(H)(M),M;K	L,M,M;D	M,M;A(H)(M),L;a2:D	L,L;A(H)(L),L;D	G,G;Z(H)(G),G;K$72,J,M;K	F<<4,L,Q;P$1,G;j	ab;u$3,F,G;N	G,a9;R	a5;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:P$0,J;C$27981276,F;AB	NE,J,F,J;D	J,J;C	f,(H)(J);C	88a,J;A	f,(H)(J);C	72a,J;A	f,(H)(J);C	80a,J;A	f,(H)(J);A	64a,E
A E,r0+16(FP)
Y(X)
a5:T$1,F,F;u$268435455,F,F;P$3,F;AF	a7;R	a4;a6:K$64,M,M;C	F,L;a7:K$8,L,F;D	F,F;C(H)(F),F;K$8,M,G;D	G,G;C	F,(H)(G);D	L,F;C(H)(F),F;D	M,G;C	F,(H)(G);K$24,L,F;D	F,F;C(H)(F),F;K$24,M,G;D	G,G;C	F,(H)(G);K$16,L,F;D	F,F;C(H)(F),F;K$16,M,G;D	G,G;C	F,(H)(G);K$40,L,F;D	F,F;C(H)(F),F;K$40,M,G;D	G,G;C	F,(H)(G);K$32,L,F;D	F,F;C(H)(F),F;K$32,M,G;D	G,G;C	F,(H)(G);K$48,L,F;D	F,F;C(H)(F),F;K$48,M,G;D	G,G;C	F,(H)(G);K$56,L,F;D	F,F;C(H)(F),F;K$56,M,G;D	G,G;C	F,(H)(G);K$64,L,F;P	F,Q;j	a6;R	a4;a8:T$1,G,G;a9:K$8,L,V;D	V,V;C(H)(V),V;K$8,M,d;D	d,d;C	V,(H)(d);D	L,V;C(H)(V),V;D	M,d;C	V,(H)(d);K$16,M,M;K$16,L,L;P$1,G;j	a8;R	a5;aa:K$16,M,M;C	F,L;ab:K$4,L,F;D	F,F;A(H)(F),F;D	L,G;A(H)(G),G;K$8,L,V;D	V,V;A(H)(V),V;K$8,M,d;D	d,d;A	V,(H)(d);K$4,M,d;D	d,d;A	F,(H)(d);D	M,F;A	G,(H)(F);AY$65280,V;w	ac;D	G,F;A(H)(F),G;K$1,G,G;A	G,(H)(F);ac:K$12,L,F;D	F,F;A(H)(F),F;K$12,M,G;D	G,G;A	F,(H)(G);K$16,L,F;P	F,Q;j	aa;R	a4

TEXT ·Fn34316(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,H;A(F)(H),H;K$4,H,G;D	G,G;AG(F)(G),L;D	J,J;A(F)(J),J;K$4,J,M;D	M,M;AC(F)(M),M;C	M,Q;AP$0,Q,a8;K$8,H,Q;D	Q,Q;A(F)(Q),Q;y$5,L,$27,V;K$16,J,d;D	d,d;A(F)(d),d;P$0,L;AB	LT,Q,V,L;AG	M,M;AL$1,M,a0;K$6,J,d;a0:K$8,J,J;D	J,J;A(F)(J),J;AP$31,M,a1;y$5,M,$27,J;a1:AC(F)(G),G;C	G,M;AP$0,M,a7;AG	G,G;AP$31,G,a2;y$5,G,$27,Q;a2:P$0,Q;AR	a3;C	f,E;R	a4;a3:C	Q,E;a4:T	E,Q,M;P	M,L;AB	LT,L,M,M;P$0,L;AB	GE,M,f,L;U	d,a6;K$16,H,M;D	M,M;A	J,Q;u	Q->31,J,Q;A(F)(M),M;K	Q<<1,d,Q;P$0,J;AB	GT,J,f,J;P	J,L;AD	LT,V;AD	GT,d;AB	LT,L,J,J;T	V,d,L;P$0,J;AR	a9;AL$1,G,a5;K$6,H,M;a5:K	E<<1,M,H;P	Q,H;w	a9;K$1,J,J;R	ac;a6:P$0,L;AD	NE,H;k	H,H;R	aa;a7:C$255,L;R	a9;a8:An	L,H;u$1,H,E
A E,r0+16(FP)
Y(X)
a9:k	L,H;aa:C	H,E
A E,r0+16(FP)
Y(X)
ab:K$2,H,H;K$2,Q,Q;ac:D	H,G;AC(F)(G),G;D	Q,M;AC(F)(M),M;P	G,M;j	ad;T$1,J,J;P$1,J;AV	ab;R	a9;ad:T	M,G,H;y$15,H,$17,H;AI$1,H,L;R	a9

TEXT ·Fn3433(SB),$96-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	a6;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),F;T$32,J,J;A	J,80(E);K$48,H,J;D	J,J;A(F)(J),J;A	J,76a;T$40,J,H;A	H,72a;C E,8a;A H,16a;O ·gcasmFwdFn3105(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),G;A	76a,L;T$32,L,L;D	L,L;A(G)(L),M;N	M,a1;C	L,80a;A	72a,H;C$27,J;C$9036502,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn3102(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),G;C	80a,F;A(G)(F),M;a1:D	M,F;A(G)(F),F;K$40,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a5;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),H;r	H,F;j	a4;C(z),J;C	M,H;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:
Y(X)
a3:C	32(J),H
A	l0+8(FP),F
K$88,F,G;D	G,G;C$4,L;A	L,(H)(G);K$80,F,F;D	F,F;A	E,E;C	E,(H)(F);A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a4:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:R	a6

TEXT ·Fn34335(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),G;P$0,G;AV	a5;C	·_consts+1952(SB),G;A(J)(G),G;P$2,G;w	a0
C	E,m+0(FP)
A	H,l0+8(FP)
C	F,64a;C$28249756,H;C E,8a;A H,16a;O ·gcasmFwdFn35370(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a1;C	32(J),J;C	64a,F;a0:C	·_consts+1960(SB),H;A(J)(H),H;P$0,H;AR	a4;A	H,(J)(F);R	a4;a1:C	J,E;C$9113263,H
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn34333(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),J;C	64a,F;A(J)(F),F;C	·_consts+1960(SB),G;A	F,(J)(G);C$28249756,H;C E,8a;A H,16a;O ·gcasmFwdFn35371(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	32(J),J;a4:C	·_consts+1968(SB),H;A(J)(H),H;R	a6;a5:C	f,H;a6:K$4,H,J;P$0,H;AB	NE,J,f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn34341(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),G;P$0,G;AV	a5;C	·_consts+1952(SB),G;A(J)(G),G;P$2,G;w	a0
C	E,m+0(FP)
A	H,l0+8(FP)
C	F,64a;C$28249756,H;C E,8a;A H,16a;O ·gcasmFwdFn35370(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a2;N	E,a1;C	32(J),J;C	64a,F;a0:C	·_consts+1960(SB),H;A(J)(H),H;P$0,H;AR	a4;A	H,(J)(F);R	a4;a1:C	J,E;C$9113263,H
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn34333(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),J;C	64a,F;A(J)(F),F;C	·_consts+1960(SB),G;A	F,(J)(G);C$28249756,H;C E,8a;A H,16a;O ·gcasmFwdFn35371(SB)
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	32(J),J;a4:C	·_consts+1968(SB),H;A(J)(H),H;R	a6;a5:C	f,H;a6:K$16,H,J;P$0,H;AB	NE,J,f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn34373(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;K$8,F,L;D	L,L;A(G)(L),L;K$4,F,M;D	M,M;AG(G)(M),M;y$5,M,$27,Q;P$0,M;AB	LT,L,Q,L;P$0,L;AR	ad;N	L,a0;C$65535,M;R	a2;a0:K$16,F,Q;D	Q,Q;A(G)(Q),Q;AL$1,M,a1;K$6,F,Q;a1:D	Q,M;AC(G)(M),M;u$63488,M,V;C$55296,d;P	d,V;j	a2;AP$10,M,a2;P$1,L;w	a2;K$2,Q,L;D	L,L;AC(G)(L),L;u$64512,L,Q;C$56320,V;P	V,Q;j	a2;K	M<<10,L,L;C$56613888,M;T	M,L,L;R	a3;a2:C	M,L;a3:C$55295,M;P	M,L;AS	a4;y$4,L,$28,M;u$268435454,M,M;C	·_consts+1984(SB),Q;K	Q,M,M;D	M,M;AC(G)(M),M;u$31,L,L;K	M<<2,L,L;R	a9;a4:C$65535,M;P	M,L;AS	a7;C$56320,M;P	M,L;AF	a5;C$640,M;R	a6;a5:C	f,M;a6:y$4,L,$28,Q;u$268435454,Q,Q;K	Q,M,M;C	·_consts+1984(SB),Q;K	Q,M,M;D	M,M;AC(G)(M),M;u$31,L,Q;K	M<<2,Q,L;R	a9;a7:C$1114111,M;P	M,L;Af	a8;C$4756,L;R	a9;a8:y$10,L,$22,M;u$4194302,M,M;t	·_consts+1976(SB),(Q,V);K	M,Q,M;D	M,M;AC(G)(M),M;y$4,L,$28,Q;u$126,Q,Q;K	M<<1,Q,M;K	M,V,M;D	M,M;AC(G)(M),M;u$31,L,Q;K	M<<2,Q,L;a9:C	·_consts+1984(SB),M;K	L<<1,M,L;D	L,L;AC(G)(L),L;u$31,L,L;P$2,L;j	ad;K$332,H,L;D	L,L;A(G)(L),M;U	M,ad
A	H,l0+8(FP)
A	F,l2+16(FP)
C	L,64a;K$328,H,M;D	M,M;A(G)(M),M;P$258,M;w	aa;K	H,J,J;K$600,J,J;D	J,J;Z(G)(J),J;P$1,J;j	ad;aa:
C	E,m+0(FP)
C$28249832,H;C E,8a;A H,16a;O ·gcasmFwdFn35368(SB)
C	m+0(FP),E
A	40(E),J;N	J,ab;C	32(E),L;C	64a,M;A(L)(M),J
A	l0+8(FP),L
K$4,L,F
A	l2+16(FP),H
C$768,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35582(SB)
C	m+0(FP),E
A	40(E),L;U	L,ac;ab:C	f,E
A E,r0+24(FP)
Y(X)
ac:C	32(E),J;C	·_consts+1992(SB),F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn37808(SB)
A	l2+16(FP),F
ad:C	F,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn34379(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),M;K$592,H,Q;D	Q,Q;A(M)(Q),Q;P$513,Q;j	a0
A	J,l1+12(FP)
K$44,H,H;C	J,G;C	F,L;C$8468674,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3;C	32(E),M
A	l2+16(FP),L
K$4,L,Q;D	Q,Q;Z(M)(Q),Q;AL$0,Q,a2
A	l0+8(FP),H
A	l1+12(FP),J
C	L,F;a0:K$596,H,Q;D	Q,Q;A(M)(Q),M;K$44,H,Q;P$768,M;j	a1;C	Q,H;C	J,G;C	F,L;C$8534527,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34368(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
R	a2;a1:C	Q,H;C	J,G;C	F,L;C$8534527,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
a2:
A	l0+8(FP),H
C$1,J;C	L,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn34373(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:
A E,r0+24(FP)
Y(X)

TEXT ·Fn34380(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;C$4106,H;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn34585(SB);A 32a,E
C	m+0(FP),G
C	32(G),L
A	l0+8(FP),M
K$592,M,Q;D	Q,Q;A(L)(Q),Q;P$513,Q;j	a0;A	E,84a;K$44,M,H;C$8468674,J;C	f,F
A	l2+16(FP),L
C	E,M;C	G,E;C	M,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3;C	32(E),M
A	l2+16(FP),L
K$4,L,Q;D	Q,Q;Z(M)(Q),Q;AL$0,Q,a2;A	84a,E
C	m+0(FP),G
C	M,L
A	l0+8(FP),M
a0:K$596,M,Q;D	Q,Q;A(L)(Q),Q;K$44,M,H;P$768,Q;j	a1;C$8534527,J;C	f,F
A	l2+16(FP),L
C	E,M;C	G,E;C	M,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34368(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
R	a2;a1:C$8534527,J;C	f,F
A	l2+16(FP),L
C	E,M;C	G,E;C	M,G;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
a2:
A	l0+8(FP),H
C$1,J;C	L,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn34373(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:
A E,r0+24(FP)
Y(X)

TEXT ·Fn34381(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),M;K$592,H,Q;D	Q,Q;A(M)(Q),Q;P$513,Q;j	a0
A	J,l1+12(FP)
K$84,H,H;C	J,G;C	F,L;C$8468700,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3;C	32(E),M
A	l2+16(FP),L
K$4,L,Q;D	Q,Q;Z(M)(Q),Q;AL$0,Q,a2
A	l0+8(FP),H
A	l1+12(FP),J
C	L,F;a0:K$596,H,Q;D	Q,Q;A(M)(Q),M;K$84,H,Q;P$768,M;j	a1;C	Q,H;C	J,G;C	F,L;C$8594886,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34368(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
R	a2;a1:C	Q,H;C	J,G;C	F,L;C$8594886,J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn34369(SB)
C	m+0(FP),E
A	40(E),M;N	M,a3
A	l2+16(FP),L
a2:
A	l0+8(FP),H
C$2,J;C	L,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn34373(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:
A E,r0+24(FP)
Y(X)

TEXT ·Fn34491(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a6;a0:C	32(E),L;T$80,G,M;A	M,80(E);D	F,Q;A(L)(Q),Q;P$0,Q;AR	a1;C	f,H;R	a2;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
A	F,l2+16(FP)
A	G,80a;D	J,F;C(L)(F),F;T$72,G,Q;D	Q,Q;C	F,(L)(Q);D	M,Q;C	F,(L)(Q);T$64,G,H;A	H,84a;C	M,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn35523(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C	32(E),G
A	l0+8(FP),H
D	H,L;A(G)(L),L;K$44,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a5;K	G<<4,L,G;t(G),(G,z);C	Ty7(SB),L;r	L,G;j	a4;C(z),G;A	84a,J
A	l2+16(FP),F
O(G)
C	m+0(FP),G
A	40(G),L;N	L,a3;A	E,76a;C	G,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;A	76a,H;P$0,H;AD	NE,H;C	J,E;A	80a,G;a2:A	G,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:R	a6

TEXT ·Fn3450(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a8;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
T$32,F,J;A	J,80(E);C	f,H;C E,8a;A H,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),J
A	l0+8(FP),F
K$28,F,G;D	G,G;A(J)(G),G;U	G,a1;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a3;R	a5;a1:K$16,F,F;D	F,F;A(J)(F),J;A	J,68a;T$40,J,H;C E,8a;A H,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),G;A	68a,L;T$32,L,L;D	L,L;A(G)(L),H;U	H,a2;D	H,F;A(G)(F),F;K$56,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a6;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),H
A	l1+12(FP),F
K$8,F,G;D	G,G;C$4,L;A	L,(H)(G);D	F,F;A	E,E;C	E,(H)(F);C	J,H;R	a5;a2:C	f,H;C$8641601,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:
Y(X)
a4:C	G,H;a5:A	80(H),E;K$32,E,E;A	E,80(H)
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn34522(SB),$112-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),d;A	96(E),W;T	W,d,W;P$65536,W;AO	a0;O Hp2(SB);R	a7;a0:C	32(E),W;T$32,d,d;A	d,80(E);D	M,d;A(W)(d),d;P$0,d;AV	a3;AP$13,J,a1;U	L,a1;K$16,L,d;D	d,d;C	f,(W)(d);K$8,L,d;D	d,d;C	f,(W)(d);a1:
C	E,m+0(FP)
A	G,l3+20(FP)
K$4,H,d;D	d,d;A(W)(d),d;K$8,H,c;D	c,c;k(W)(c),c;D	F,g;A(W)(g),g;K$4,F,n;D	n,n;A(W)(n),W;K	W,g,W;C	d,H;C	c,F;C	L,Q;C	M,V;C	W,L;C	G,M;C	g,G;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn34572(SB);A 48a,E
C	m+0(FP),E
A	40(E),d;N	d,a2;C	32(E),F
A	l3+20(FP),H
D	H,G;A(F)(G),G;K$16,G,G;D	G,G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a5;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a4;a2:
Y(X)
a3:C	E,J;a4:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn34539(SB),$64-32
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),Q;A	96(E),V;T	V,Q,V;P$65536,V;AO	a0;O Hp2(SB);R	ab;a0:C	32(E),V;T$32,Q,Q;A	Q,80(E);D	M,M;A(V)(M),M;P$0,M;AV	a5
C	E,m+0(FP)
A	G,l3+20(FP)
U	L,a2
A	J,l1+12(FP)
AP$13,J,a1;K$16,L,M;D	M,M;C	f,(V)(M);K$8,L,M;D	M,M;C	f,(V)(M);a1:
A	F,l2+16(FP)
K$4,F,F;D	F,F;A(V)(F),J;C	L,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn34292(SB)
C	m+0(FP),E
A	40(E),F;N	F,a4;C	32(E),V
A	l1+12(FP),J
A	l2+16(FP),F
A	l3+20(FP),G
a2:AP$14,J,a3;D	F,L;K$4,F,M;D	M,M;D	G,Q;A(V)(Q),Q;K$8,Q,Q;D	Q,Q;A(V)(Q),Q;t	56(E),(d,W);A(V)(L),J;A(V)(M),F;r	W,Q;AF	aa;K	Q<<4,d,L;t(L),(L,z);C	Ty8(SB),H;r	H,L;j	a9;C(z),L;C	G,H;O(L)
C	m+0(FP),E
A	40(E),G;N	G,a4;C	32(E),V
A	l3+20(FP),G
a3:D	G,F;A(V)(F),F;K$16,F,F;D	F,F;A(V)(F),F;t	56(E),(L,M);r	M,F;AF	a8;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	a7;C(z),J;C	G,H;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a6;a4:
Y(X)
a5:C	E,J;a6:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a7:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:C	L,E;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn3460(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a8;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
T$32,F,J;A	J,80(E);C	f,H;C E,8a;A H,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),J
A	l0+8(FP),F
K$28,F,G;D	G,G;A(J)(G),G;U	G,a1;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a3;R	a5;a1:K$16,F,F;D	F,F;A(J)(F),J;A	J,68a;T$40,J,H;C E,8a;A H,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),G;A	68a,L;T$32,L,L;D	L,L;A(G)(L),H;U	H,a2;D	H,F;A(G)(F),F;K$76,F,F;D	F,F;A(G)(F),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty0(SB),G;r	G,F;j	a6;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),H
A	l1+12(FP),F
K$8,F,G;D	G,G;C$4,L;A	L,(H)(G);D	F,F;A	E,E;C	E,(H)(F);C	J,H;R	a5;a2:C	f,H;C$8641601,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:
Y(X)
a4:C	G,H;a5:A	80(H),E;K$32,E,E;A	E,80(H)
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn34609(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a6;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;C	F,64a;C$25983320,L;A	L,(G)(F);K$612,H,L;D	L,L;A(G)(L),L;U	L,a1;D	L,M;A(G)(M),M;K$4,M,M;D	M,M;A(G)(M),G;t	56(E),(M,Q);r	Q,G;AF	a5;K	G<<4,M,G;t(G),(G,z);C	Ty3(SB),M;r	M,G;j	a4;C(z),J;C	L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
a1:K$460,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$308,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$156,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),J;C	64a,F;C$25983124,G;A	G,(J)(F)
A	l0+8(FP),J
K$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)
a4:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:R	a6

TEXT ·Fn34612(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a6;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;C	F,64a;C$25983480,L;A	L,(G)(F);K$612,H,L;D	L,L;A(G)(L),L;U	L,a1;D	L,M;A(G)(M),M;K$4,M,M;D	M,M;A(G)(M),G;t	56(E),(M,Q);r	Q,G;AF	a5;K	G<<4,M,G;t(G),(G,z);C	Ty3(SB),M;r	M,G;j	a4;C(z),J;C	L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
a1:K$460,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$308,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$156,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),J;C	64a,F;C$25983124,G;A	G,(J)(F)
A	l0+8(FP),J
K$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)
a4:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:R	a6

TEXT ·Fn34614(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a6;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;C	F,64a;C$25983640,L;A	L,(G)(F);K$612,H,L;D	L,L;A(G)(L),L;U	L,a1;D	L,M;A(G)(M),M;K$4,M,M;D	M,M;A(G)(M),G;t	56(E),(M,Q);r	Q,G;AF	a5;K	G<<4,M,G;t(G),(G,z);C	Ty3(SB),M;r	M,G;j	a4;C(z),J;C	L,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
a1:K$460,H,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$308,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),J
K$156,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),J;C	64a,F;C$25983124,G;A	G,(J)(F)
A	l0+8(FP),J
K$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn35414(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),E
A E,r0+16(FP)
Y(X)
a4:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:R	a6

TEXT ·Fn34644(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;A	G,76a;T$16,G,L;A	L,80(E);K$4,H,L;D	L,L;C	L,80a;A(F)(L),F;N	F,a1;C$152,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),F;N	E,a0;C	80a,E;A	f,(F)(E);R	a5;a0:K$24,E,G;D	G,G;C	f,(F)(G);K$20,E,G;D	G,G;k	f,(F)(G);K$12,E,G;D	G,G;C$4294967321,L;C	L,(F)(G);K$32,E,G;D	G,G;C	f,(F)(G);K$40,E,G;D	G,G;C	f,(F)(G);K$48,E,G;D	G,G;C$4785074604081152,L;C	L,(F)(G);K$8,E,G;D	G,G;K$52,E,L;A	L,(F)(G);K$4,E,G;D	G,G;C$26253776,L;A	L,(F)(G);D	E,G;C$26253720,L;A	L,(F)(G);C	80a,G;A	E,(F)(G)
A	l1+12(FP),J
C	E,F
C	m+0(FP),E
a1:C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn35425(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;U	E,a2;C	F,J;R	a5;a2:C	32(F),G;A	76a,L;T$4,L,L;D	L,L;A	f,(G)(L);C	F,E
A	l1+12(FP),H
C$4106,J;C E,8a;S(H,J),16a;O ·Fn35586(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),L;C	80a,M;A(L)(M),H;A	76a,L;T$4,L,G;C$4106,J;C	E,L;C	F,E;C	L,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35488(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;U	M,a4;a3:
Y(X)
a4:C	L,J;a5:A	76a,E;A	E,80(J)
Y(X)

TEXT ·Fn34724(SB),$96-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	G,M;A(L)(M),Q;P$0,Q;AV	a0
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
A	G,l3+20(FP)
C	M,80a;K$8,H,F;D	F,F;C	F,72a;A(L)(F),H;C E,8a;S(H,J),16a;O ·gcasmFwdFn35250(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;N	E,a3;C	F,E;C$72,H;C E,8a;A H,16a;O ·gcasmFwdFn34278(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),F;U	E,a2;A	E,68a;K$68,E,G;D	G,G;C	G,80a;A	f,(F)(G);K$8,E,G;D	G,G;C$2,L;AG	L,(F)(G);K$4,E,G;D	G,G;C$26254004,L;A	L,(F)(G);K$4,E,H;A	H,64a;C	J,E
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),L;C	80a,M
A	l2+16(FP),Q
A	Q,(L)(M);C	72a,M;A(L)(M),H;A	64a,J;A	68a,F
A	l3+20(FP),G
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35252(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;a0:
Y(X)
a1:
Y(X)
a2:C	80a,E;C$7,H;A	H,(F)(E)
Y(X)
a3:C	32(F),E;C	80a,H;C$66054,J;A	J,(E)(H)
Y(X)

TEXT ·Fn34746(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$4,J,L;D	L,L;AC(G)(L),L;C	L,M;AL$0,M,a0;K$8,H,H;D	H,H;AC(G)(H),H;C	H,G;R	a3;a0:K$8,H,M;D	M,M;AC(G)(M),M;C	M,Q;AL$0,Q,a1;C	f,G;R	a3;a1:K$8,J,Q;D	Q,Q;A(G)(Q),Q;K$12,H,V;D	V,V;A(G)(V),V;AG	L,d;y$5,d,$27,W;AG	M,M;y$5,M,$27,c;P$0,d;AB	LT,Q,W,Q;P$0,M;AB	LT,V,c,V;P	Q,V;w	a2;C	f,G;R	a3;a2:K$20,H,V;D	V,V;A(G)(V),V;u$2,M,M;K$10,H,d;K$16,J,W;D	W,W;A(G)(W),G;u$2,L,L;K$6,J,W;K	Q,Q,F;P$0,M;AB	NE,d,V,J;P$0,L;AB	NE,W,G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37983(SB);A 32a,E;P$0,E;AD	EQ,G;a3:u$1,G,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn34755(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	a8;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),F;T$32,J,J;A	J,80(E);D	H,J;C	J,64a;C$25987556,G;A	G,(F)(J);C$28250416,H;C E,8a;A H,16a;O ·gcasmFwdFn35368(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F;C	64a,G;A(F)(G),G;K$72,G,G;D	G,G;A(F)(G),F;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	a6;C(z),J
A	l0+8(FP),H
O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F
A	l0+8(FP),G
K$76,G,L;D	L,L;A(F)(L),H;U	H,a1;D	H,M;A(F)(M),M;K$4,M,M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a5;K	F<<4,M,F;t(F),(F,z);C	Ty3(SB),M;r	M,F;j	a4;C	L,64a;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F;C	64a,L;a1:A	f,(F)(L);C	·_consts+2000(SB),J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn37808(SB)
A	l0+8(FP),J
K$8,J,H
C	m+0(FP),E
C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a2
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn34809(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A E,r0+16(FP)
Y(X)
a4:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn34787(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a9;a0:C	32(E),L;T$64,G,M;A	M,80(E);D	H,Q;A(L)(Q),Q;K$32,Q,Q;D	Q,Q;A(L)(Q),L;t	56(E),(Q,V);r	V,L;AF	a8;K	L<<4,Q,L;t(L),(L,z);C	Ty4(SB),Q;r	Q,L;j	a7
C	E,m+0(FP)
A	J,l1+12(FP)
A	G,76a;A	M,84a;C(z),G;C	F,J;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a1;C	f,H;R	a4;a1:C	32(F),G;A	76a,L;T$60,L,M;D	M,M;C$2,Q;AG	Q,(G)(M);A	84a,J;D	J,M;C$26254004,Q;A	Q,(G)(M)
A	l1+12(FP),H
D	H,M;A(G)(M),M;K$20,M,M;D	M,M;A(G)(M),G;t	56(F),(M,Q);r	Q,G;AF	a6;K	G<<4,M,G;t(G),(G,z);C	Ty4(SB),M;r	M,G;j	a5;A	E,80a;C(z),G;C	F,E;O(G)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;A	80a,G;D	G,G;A(F)(G),H;A	84a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn35250(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,72a;C	F,E;A	84a,H;C E,8a;A H,16a;O ·gcasmFwdFn35521(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:A	72a,H;P$0,H;AD	NE,H;C	J,F;a4:A	76a,J;A	J,80(F);C	H,E
A E,r0+24(FP)
Y(X)
a5:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	L,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:AT$0;R	a9

TEXT ·Fn34812(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	96(E),F;T	F,J,F;P$65536,F;AO	a0;O Hp2(SB);R	aa;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
T$32,J,J;A	J,80(E);C$28250484,H;C E,8a;A H,16a;O ·gcasmFwdFn35368(SB)
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),F
A	l0+8(FP),H
K$4,H,G;D	G,G;A(F)(G),L;U	L,a6;K$4,L,L;D	L,L;A(F)(L),L;P$0,L;AR	a6;C	G,64a;A	L,56a;C	f,J;R	a2;a1:
A	l0+8(FP),H
C	F,J;C	G,F;C	64a,G;a2:A(F)(G),M;AL$31,J,a3;C	f,M;R	a5;a3:K$4,M,Q;D	Q,Q;A(F)(Q),Q;P	Q,J;Ar	a4;C	f,M;R	a5;a4:K$12,M,M;D	M,M;A(F)(M),M;K	J<<2,M,M;D	M,M;A(F)(M),M;a5:D	H,Q;A(F)(Q),Q;K$24,Q,Q;D	Q,Q;A(F)(Q),F;t	56(E),(Q,V);r	V,F;AF	a9;K	F<<4,Q,F;t(F),(F,z);C	Ty12(SB),Q;r	Q,F;j	a8;A	J,60a;C(z),F;C	M,J;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a7;A	60a,F;K$1,F,F;C	32(E),G;A	56a,L;P	F,L;j	a1;C	G,F;a6:C	·_consts+2008(SB),J;A(F)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn37808(SB)
C	m+0(FP),J
A	80(J),F;K$32,F,F;A	F,80(J)
Y(X)
a7:
Y(X)
a8:C	F,E;C	Q,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn34859(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;P	H,J;w	a6;C	32(E),F;D	H,G;A(F)(G),G;T$4,G,G;D	G,G;A(F)(G),G;K$4,G,G;D	G,G;A(F)(G),G;D	J,L;A(F)(L),L;T$4,L,L;D	L,L;A(F)(L),L;K$4,L,L;D	L,L;A(F)(L),L;P	G,L;w	a0;C	f,H;R	a5;a0:K$4,H,G;D	G,G;A(F)(G),G;K$4,J,L;D	L,L;A(F)(L),L;P	G,L;w	a1;C	f,H;R	a5;a1:K$12,H,G;D	G,G;Z(F)(G),G;K$12,J,L;D	L,L;Z(F)(L),L;P	G,L;w	a2;C	f,H;R	a5;a2:U	G,a3;K$16,H,G;D	G,G;A(F)(G),G;K$16,J,L;D	L,L;A(F)(L),L;P	G,L;w	a3;C	f,H;R	a5;a3:K$20,H,G;D	G,G;A(F)(G),G;K$20,J,L;D	L,L;A(F)(L),L;P	G,L;w	a4;C	f,H;R	a5;a4:K$24,H,H;D	H,H;A(F)(H),H;K$24,J,J;D	J,J;A(F)(J),J;P	H,J;AD	EQ,H;a5:C	H,E
A E,r0+16(FP)
Y(X)
a6:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn34957(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:C	32(E),G;T$32,F,F;A	F,80(E);K$24,H,F;D	F,F;A(G)(F),F;D	F,L;A(G)(L),L;K$20,L,L;D	L,L;A(G)(L),G;t	56(E),(L,M);r	M,G;AF	a8;K	G<<4,L,G;t(G),(G,z);C	Ty12(SB),L;r	L,G;j	a7
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(z),G;C	F,H;O(G)
C	m+0(FP),E
A	40(E),F;N	F,a1;C	32(E),G
A	l0+8(FP),L
K$28,L,M;D	M,M;A(G)(M),J;K$20,L,L;D	L,L;C	L,80a;A(G)(L),F
A	l1+12(FP),H
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn34958(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),F
A	l0+8(FP),G
K$12,G,L;D	L,L;K$16,G,M;D	M,M
A	l1+12(FP),H
D	H,Q;A(F)(Q),V;K$48,V,V;D	V,V;A(F)(V),V;t	56(E),(d,W);k(F)(L),L;A(F)(M),F;r	W,V;AF	a6;K	V<<4,d,M;t(M),(M,z);C	Ty0(SB),V;r	V,M;j	a5;k	L,67a;A	F,68a;C	Q,72a;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;N	F,a1;C	32(J),L;C	72a,M;A(L)(M),M;K$72,M,M;D	M,M;A(L)(M),M;t	56(J),(Q,V);C	80a,d;A(L)(d),L;r	V,M;AF	a4;K	M<<4,Q,M;t(M),(M,z);C	Ty6(SB),H;r	H,M;j	a3;k	67a,M;C(z),Q;K	E,L,L;T$1,L,G;C	J,E
A	l1+12(FP),H
C	M,J;A	68a,F;O(Q)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:
Y(X)
a2:C	32(L),H
A	l0+8(FP),J
K$8,J,J;D	J,J;A	E,(H)(J);A	80(L),E;K$32,E,E;A	E,80(L)
Y(X)
a3:C	M,E;C	Ty2(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);a5:C	M,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:AT$0;R	a9

TEXT ·Fn35030(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:T$32,F,F;A	F,80(E);U	H,a6;K$4,H,F;D	F,F;A(L)(F),G;U	G,a1;T$1,G,M;A	M,(L)(F);P$1,G;j	a6;a1:K$16,H,F;D	F,F;Z(L)(F),F;N	F,a6
C	E,m+0(FP)
A	H,l0+8(FP)
K$20,H,F;D	F,F;A(L)(F),F;K$8,F,F;D	F,F;A(L)(F),F;U	F,a2;t	56(E),(G,L);r	L,F;AF	a8;K	F<<4,G,F;t(F),(F,z);C	Ty3(SB),G;r	G,F;j	a7;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),L
A	l0+8(FP),H
a2:K$8,H,J;D	J,J;A(L)(J),J;U	J,a3;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn35230(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4
A	l0+8(FP),H
a3:C E,8a;A H,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:
Y(X)
a5:C	J,E;a6:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a7:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn35066(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;K$4,H,G;D	G,G;A(F)(G),G;D	G,G;AC(F)(G),L;C	·_consts+2016(SB),M;A(F)(M),M;P	M,L;AF	a0;K$1,L,M;AG	M,(F)(G);t	·_consts+2024(SB),(G,M);A(F)(G),G;A(F)(M),M;K	L<<1,M,L;D	L,L;AC(F)(L),F;K	F<<1,G,H;U	J,a3
C	E,m+0(FP)
A	J,l1+12(FP)
A	H,68a;C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),F
A	l1+12(FP),J
A	68a,H;R	a2;a0:N	J,a1;C	f,H;R	a3;a1:C	f,E;C	f,H;a2:D	J,J;A	E,(F)(J);a3:C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn35238(SB),$48-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;C	32(E),M;P$65536,L;AO	a0;O Hp2(SB);R	ac;a0:T$16,G,L;A	L,80(E);N	H,a1;C	f,H;R	a7;a1:D	F,L;A(M)(L),Q;P$0,Q;AR	a2;C	f,H;R	a7;a2:K$20,H,Q;D	Q,Q;A(M)(Q),Q;U	Q,a6
C	E,m+0(FP)
A	G,36a;U	J,a3;t	56(E),(L,M);r	M,Q;AF	ab;K	Q<<4,L,L;t(L),(L,z);C	Ty7(SB),M;r	M,L;j	aa;C(z),G;O(G)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	E,H;C	G,E;A	36a,G;R	a7;a3:T$4,G,L;D	L,L;A	f,(M)(L);t	56(E),(L,M);r	M,Q;AF	a9;K	Q<<4,L,L;t(L),(L,z);C	Ty7(SB),M;r	M,L;j	a8;C(z),L;T$4,G,J;O(L)
C	m+0(FP),G
A	40(G),L;U	L,a5;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	E,H;C	G,E;A	36a,G;R	a7;a6:C$16,H;A	H,(M)(L);C	f,H;a7:A	G,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a8:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	L,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn35269(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,H;A(F)(H),H;D	J,J;A(F)(J),J;P	H,J;w	a4;U	H,a3;U	J,a2;K$4,H,G;D	G,G;A(F)(G),G;K$4,J,L;D	L,L;A(F)(L),L;P	G,L;j	a1;U	G,a0;C	f,E;R	a7;a0:C$1,E
A E,r0+16(FP)
Y(X)
a1:C	f,E;R	a5;a2:C	f,E;R	a5;a3:C	f,E;R	a5;a4:C$1,E
A E,r0+16(FP)
Y(X)
a5:
A E,r0+16(FP)
Y(X)
a6:C	M,E;a7:D	H,L;A(F)(L),L;K	L,E,L;D	L,L;k(F)(L),L;T$65,L,M;u$255,M,M;D	J,Q;A(F)(Q),Q;K	E,Q,Q;D	Q,Q;k(F)(Q),Q;T$65,Q,V;u$255,V,V;AI$32,L,d;AI$32,Q,W;P$26,M;AB	LO,d,L,L;P$26,V;AB	LO,W,Q,M;P	L,M;AD	EQ,L;j	a8;K$1,E,M;P	M,G;AS	a6;C	L,E;R	a5;a8:C	L,E;R	a5

TEXT ·Fn35302(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),V;A	80(E),d;T$32,d,W;A	W,80(E);K$52,H,W;D	W,W;A	f,(V)(W);K$4,H,W;D	W,W;C$40,c;A	c,(V)(W);K$8,H,W;D	W,W;AG	f,(V)(W);D	H,W;K$9,H,c;A	c,(V)(W);D	F,W;A(V)(W),W;P$0,W;AV	a0
C	E,m+0(FP)
A	d,100a;T$16,d,W;T$12,d,c;D	c,c;A	H,(V)(c);D	W,c;C$25895284,g;A	g,(V)(c);D	J,c;C(V)(c),c;T$8,d,g;D	g,g;C	c,(V)(g);T$24,d,g;D	g,g;C	c,(V)(g);T$24,d,H;C	W,J;C	f,G;C	f,L;C	f,M;C	F,Q;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn35303(SB)
C	m+0(FP),V
A	40(V),d;N	d,a1;C	V,E;A	100a,d;a0:A	d,80(E)
Y(X)
a1:
Y(X)

TEXT ·Fn35304(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),V;A	80(E),d;T$32,d,W;A	W,80(E);K$52,H,W;D	W,W;A	f,(V)(W);K$4,H,W;D	W,W;C$40,c;A	c,(V)(W);K$8,H,W;D	W,W;AG	f,(V)(W);D	H,W;K$9,H,c;A	c,(V)(W);D	F,W;A(V)(W),W;P$0,W;AV	a0
C	E,m+0(FP)
A	d,100a;T$16,d,W;T$12,d,c;D	c,c;A	H,(V)(c);D	W,c;C$25895284,g;A	g,(V)(c);D	J,c;C(V)(c),c;T$8,d,g;D	g,g;C	c,(V)(g);T$24,d,g;D	g,g;C	c,(V)(g);T$24,d,H;C	f,J;C	f,G;C	f,L;C	f,M;C	F,Q;C	W,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn35303(SB)
C	m+0(FP),V
A	40(V),d;N	d,a1;C	V,E;A	100a,d;a0:A	d,80(E)
Y(X)
a1:
Y(X)

TEXT ·Fn35305(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),V;A	80(E),d;T$32,d,W;A	W,80(E);K$52,H,W;D	W,W;A	f,(V)(W);K$4,H,W;D	W,W;C$40,c;A	c,(V)(W);K$8,H,W;D	W,W;AG	f,(V)(W);D	H,W;K$9,H,c;A	c,(V)(W);D	F,W;A(V)(W),W;P$0,W;AV	a0
C	E,m+0(FP)
A	d,100a;T$16,d,G;T$12,d,W;D	W,W;A	H,(V)(W);D	G,W;C$25895284,c;A	c,(V)(W);D	J,W;C(V)(W),W;T$8,d,c;D	c,c;C	W,(V)(c);T$24,d,c;D	c,c;C	W,(V)(c);T$24,d,H;C	f,J;C	f,L;C	f,M;C	F,Q;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn35303(SB)
C	m+0(FP),V
A	40(V),d;N	d,a1;C	V,E;A	100a,d;a0:A	d,80(E)
Y(X)
a1:
Y(X)

TEXT ·Fn35306(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),V;A	80(E),d;T$32,d,W;A	W,80(E);K$52,H,W;D	W,W;A	f,(V)(W);K$4,H,W;D	W,W;C$40,c;A	c,(V)(W);K$8,H,W;D	W,W;AG	f,(V)(W);D	H,W;K$9,H,c;A	c,(V)(W);D	F,W;A(V)(W),W;P$0,W;AV	a0
C	E,m+0(FP)
A	d,100a;T$16,d,L;T$12,d,W;D	W,W;A	H,(V)(W);D	L,W;C$25895284,c;A	c,(V)(W);D	J,W;C(V)(W),W;T$8,d,c;D	c,c;C	W,(V)(c);T$24,d,c;D	c,c;C	W,(V)(c);T$24,d,H;C	f,J;C	f,G;C	f,M;C	F,Q;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn35303(SB)
C	m+0(FP),V
A	40(V),d;N	d,a1;C	V,E;A	100a,d;a0:A	d,80(E)
Y(X)
a1:
Y(X)

TEXT ·Fn35446(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),L;T$16,L,M;C	32(E),Q;A	M,80(E);P$0,F;AB	GT,F,f,M;P$0,J;AB	GT,J,f,V;C$1114111,d;P	d,V;C$1114111,W;AB	GE,W,V,V;P	V,M;Ad	a0
C	E,m+0(FP)
A	L,68a;T$4,L,c;D	c,c;C$1114112,g;A	g,(Q)(c);T$12,L,c;D	c,c;A	V,(Q)(c);T$8,L,V;D	V,V;T$12,L,J;P	d,M;AB	HS,W,M,L;K$1,L,L;A	L,(Q)(V);C$2,F;C	F,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35442(SB)
C	m+0(FP),L
A	40(L),M;N	M,a1;C	L,E;A	68a,L;a0:A	L,80(E)
Y(X)
a1:
Y(X)

TEXT ·Fn35480(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),J;C	J,96a;A	80(E),F;A	F,76a;T$16,F,F;A	F,80(E);K$16,H,F;D	F,F;C	F,88a;A(J)(F),E;A	E,60a;C$2,H;U H,gcasmdivs84;AH$1,H;w gcasmdivs84;Am H,E,E;B gcasmdivd84;gcasmdivs84:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd84:A	60a,J;P$2,J;Ar	a1
A	l0+8(FP),F
K$8,F,G;D	G,G;T$1,E,L;u$3,E,M;C	96a,Q;A(Q)(G),G;P$3,L;Ad	a0;C	G,H;C	f,J;C	f,L;R	ad;a0:C	f,E;C	f,H;R	a9;a1:C	f,E;a2:
A	l0+8(FP),F
K$44,F,G;D	G,G;C	96a,L;A(L)(G),G;U	G,a3;K$4,G,G;D	G,G;A(L)(G),G;R	a4;a3:C	f,G;a4:K	G,E,G;P$30,G;Ar	a8;A	76a,F;T$4,F,G;D	G,G;C	G,80a;A	f,(L)(G);T$4,F,J
C	m+0(FP),E
C$34,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn35474(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;C	32(F),J;C	80a,G;A(J)(G),G;P$0,G;AR	a5
A	l0+8(FP),F
R	a8;a5:A	E,72a;C	J,96a;C	88a,F;A(J)(F),E;C$2,H;U H,gcasmdivs320;AH$1,H;w gcasmdivs320;Am H,E,E;B gcasmdivd320;gcasmdivs320:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd320:A	E,68a;A	72a,J;K$16,J,J;D	J,J;C	96a,F;A(F)(J),E;C$2,H;U H,gcasmdivs352;AH$1,H;w gcasmdivs352;Am H,E,E;B gcasmdivd352;gcasmdivs352:S(E,H),8a;O Hp186(SB);A 16a,E;gcasmdivd352:A	E,64a;A	68a,J;P	J,E;A	72a,J
A	l0+8(FP),F
AB	LT,J,F,J
C	m+0(FP),E
A	l1+12(FP),H
C E,8a;S(H,J),16a;O ·gcasmFwdFn35443(SB)
C	m+0(FP),E
A	40(E),J;A	64a,F;A	68a,G;P	G,F;N	J,a6
A	l0+8(FP),F
A	72a,G;AB	LT,F,G,J
A	l1+12(FP),H
C E,8a;S(H,J),16a;O ·gcasmFwdFn35443(SB)
C	m+0(FP),F
A	40(F),G;U	G,a7;a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:
A	l1+12(FP),F
a8:A	76a,H
C	m+0(FP),J
A	H,80(J);C	F,E
A E,r0+16(FP)
Y(X)
a9:K	E<<3,G,G;R	ab;aa:T$1,M,M;K$8,G,G;C	L,H;ab:K$4,G,L;D	L,L;A(Q)(L),L;D	G,V;A(Q)(V),V;K	H,L,L;T	V,L,L;P$1,M;j	aa;C	L,E;R	a2;ac:K$32,G,G;C	V,J;ad:K$28,G,V;D	V,V;A(Q)(V),V;K$20,G,d;D	d,d;A(Q)(d),d;K$12,G,W;D	W,W;A(Q)(W),W;K$4,G,c;D	c,c;A(Q)(c),c;K$24,G,g;D	g,g;A(Q)(g),g;K$16,G,n;D	n,n;A(Q)(n),n;D	G,AA;A(Q)(AA),AA;K$8,G,v;D	v,v;A(Q)(v),v;K	J,c,c;K	W,c,W;K	d,W,d;K	d,V,V;K	v,AA,d;K	n,d,d;K	g,d,d;T	d,V,V;K$4,L,L;u$1073741820,E,d;P	L,d;j	ac;U	M,ae;C	H,G;C	L,E;C	V,H;R	a9;ae:C	V,E;R	a2

TEXT ·Fn35492(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;T$16,F,G;C	32(E),L;A	G,80(E);P$4,F;w	a6;C$55295,G;P	G,H;AS	a0;y$4,H,$28,G;u$268435454,G,G;C	·_consts+2040(SB),M;K	M,G,G;D	G,G;AC(L)(G),G;u$31,H,H;K	G<<2,H,H;R	a5;a0:C$65535,G;P	G,H;AS	a3;C$56320,G;P	G,H;AF	a1;C$640,G;R	a2;a1:C	f,G;a2:y$4,H,$28,M;u$268435454,M,M;K	M,G,G;C	·_consts+2040(SB),M;K	M,G,G;D	G,G;AC(L)(G),G;u$31,H,H;K	G<<2,H,H;R	a5;a3:C$1114111,G;P	G,H;Af	a4;C$6052,H;R	a5;a4:y$10,H,$22,G;u$4194302,G,G;y$4,H,$28,M;u$126,M,M;t	·_consts+2040(SB),(Q,V);K	G,V,G;D	G,G;AC(L)(G),G;K	G<<1,M,G;K	G,Q,G;D	G,G;AC(L)(G),G;u$31,H,H;K	G<<2,H,H;a5:T$4,F,G;T$2,F,M;D	M,M;AG	f,(L)(M);C	·_consts+2040(SB),M;K	H<<1,M,H;D	H,H;AC(L)(H),H;C	·_consts+2056(SB),M;K	H<<2,M,H;D	H,H;A(L)(H),H;y$26,H,$6,M;D	G,G;k	M,(L)(G);y$24,H,$2,H;T$3,F,G;D	G,G;k	H,(L)(G);a6:T$4,F,H;D	H,H;A(L)(H),H;BC$16,H,G;AU	G,H,G;C$4278255360,M;u	M,G,G;BC$8,H,H;AU	G>>8,H,H;U	H,a7;D	J,J;A(L)(J),J;BC$16,J,G;AU	G,J,G;u	M,G,G;BC$8,J,J;AU	G>>8,J,J;P	H,J;AD	HS,H;R	a8;a7:C	f,H;a8:A	F,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn35559(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),Q;K$4,H,V;D	V,V;AC(Q)(V),d;C$17,W;AY	W,d;j	a3
C	E,m+0(FP)
K$4,F,W;D	W,W;A(Q)(W),M;AL$31,M,a1;AL$2,d,a0;K$16,H,J;D	J,J;A(Q)(J),F;T$4,F,F;D	F,F;A(Q)(F),G;T$1,G,L;A	L,(Q)(F);P$1,G;j	a0
A	H,l0+8(FP)
C	V,96a;A(Q)(J),J;T$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),Q
A	l0+8(FP),H
C	96a,V;a0:C$1,E;AG	E,(Q)(V);K$12,H,E;D	E,E;C	f,(Q)(E)
Y(X)
a1:D	F,V;A(Q)(V),G;C	J,F;C	f,L;C	f,J;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn35518(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),Q;U	Q,a3;a2:
Y(X)
a3:
Y(X)

TEXT ·Fn35561(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;K$4,H,M;D	M,M;AC(L)(M),Q;C$17,V;AY	V,Q;j	a3;K$4,J,V;D	V,V;A(L)(V),G;U	G,a3
C	E,m+0(FP)
AL$31,G,a1;AL$2,Q,a0;K$16,H,J;D	J,J;A(L)(J),F;T$4,F,F;D	F,F;A(L)(F),G;T$1,G,Q;A	Q,(L)(F);P$1,G;j	a0
A	H,l0+8(FP)
C	M,64a;A(L)(J),J;T$4,J,H;C E,8a;A H,16a;O ·gcasmFwdFn34280(SB)
C	m+0(FP),J
A	40(J),F;N	F,a2;C	32(J),L
A	l0+8(FP),H
C	64a,M;a0:C$1,E;AG	E,(L)(M);K$12,H,E;D	E,E;C	f,(L)(E)
Y(X)
a1:D	J,M;A(L)(M),J;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35502(SB);A 32a,E
C	m+0(FP),L
A	40(L),L;U	L,a3;a2:
Y(X)
a3:
Y(X)

TEXT ·Fn35567(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),L;T$16,L,M;C	32(E),Q;A	M,80(E);C$65535,M;P	M,J;AS	a0;T$4,L,M;D	M,M;AG	J,(Q)(M);C$1,J;R	a2;a0:C$1114111,M;P	M,J;Af	a1;C	f,H;R	a3;a1:u$1023,J,M;C$56320,V;AI	V,M,M;T$2,L,V;D	V,V;AG	M,(Q)(V);y$10,J,$22,M;C$10304,V;T	V,M,M;T$4,L,V;D	V,V;AG	M,(Q)(V);C$2,J;a2:
C	E,m+0(FP)
A	L,68a;K$4,H,M;D	M,M;A(Q)(M),H;T$4,L,L;C	f,F;C	J,G;C	L,J;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35502(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),H;K$4,E,J;D	J,J;Z(H)(J),H;C$17,J;AY	J,H;AD	EQ,H;C	L,E;A	68a,L;a3:A	L,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a4:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn35586(SB),$48-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;P$4095,J;AV	a1;P$75,J;AS	a0;Ac$2,J,L;K	L<<1,L,L;C	·_consts+2064(SB),M;K	L,M,M;D	M,M;A(G)(M),G;t	56(E),(M,Q);r	Q,G;AF	af;K	G<<4,M,G;t(G),(G,z);C	Ty7(SB),M;r	M,G;j	ae;C(z),G;C$26254256,M;K	L,M,L;C	J,F;C	H,J;C	L,H;O(G)
C	m+0(FP),G
A	40(G),G;N	G,a2
A E,r0+16(FP)
Y(X)
a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C$4122,L;P	L,J;AS	a4;Ac$2,J,L;K	L<<2,L,L;C	·_consts+2072(SB),M;K	L,M,M;D	M,M;A(G)(M),G;t	56(E),(M,Q);r	Q,G;AF	ad;K	G<<4,M,G;t(G),(G,z);C	Ty7(SB),M;r	M,G;j	ac;C(z),G;C$26173248,M;K	L,M,L;C	J,F;C	H,J;C	L,H;O(G)
C	m+0(FP),G
A	40(G),G;U	G,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:
A E,r0+16(FP)
Y(X)
a4:P$8192,J;j	ab;C$55295,J;P	J,H;AS	a5;y$4,H,$28,J;u$268435454,J,J;C	·_consts+1984(SB),F;K	F,J,J;D	J,J;AC(G)(J),J;u$31,H,H;K	J<<2,H,H;R	aa;a5:C$65535,J;P	J,H;AS	a8;C$56320,J;P	J,H;AF	a6;C$640,E;R	a7;a6:C	f,E;a7:y$4,H,$28,J;u$268435454,J,J;K	J,E,J;C	·_consts+1984(SB),F;K	F,J,J;D	J,J;AC(G)(J),J;u$31,H,F;K	J<<2,F,H;R	aa;a8:C$1114111,J;P	J,H;Af	a9;C$4756,H;R	aa;a9:y$10,H,$22,J;u$4194302,J,J;t	·_consts+1976(SB),(F,L);K	J,F,J;D	J,J;AC(G)(J),J;y$4,H,$28,F;u$126,F,F;K	J<<1,F,J;K	J,L,J;D	J,J;AC(G)(J),J;u$31,H,F;K	J<<2,F,H;aa:C	·_consts+1984(SB),J;K	H<<1,J,H;D	H,H;AC(G)(H),H;u$31,H,H;C$1,J;Ac	H,J,E
A E,r0+16(FP)
Y(X)
ab:C	f,E
A E,r0+16(FP)
Y(X)
ac:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);af:O	Tbnd(SB);AT$0

TEXT ·Fn35652(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;u$-268435456,J,M;C$805306368,Q;P	Q,M;w	ab;C	32(E),F;K$4,H,L;D	L,L;A(F)(L),L;C$1610612736,Q;P	Q,M;j	a5;u$268435455,J,J;K$48,L,M;D	M,M;A(F)(M),M;P	J,M;AR	a0;K$44,L,L;D	L,L;A(F)(L),L;K	J<<1,L,J;R	a1;a0:K$28,L,L;D	L,L;A(F)(L),L;T	M,J,M;K	M<<1,L,J;a1:D	J,L;AC(F)(L),L;u$64512,L,M;C$56320,Q;P	Q,M;j	a4;C	L,H;C$57326,M;P	M,H;AS	a2;K$2,J,H;u$1023,L,J;R	a9;a2:C$57342,L;P	L,H;AS	a3;K$2,J,L;D	L,L;AC(F)(L),L;AI	H<<16,L,H;K$4,J,J;C$537985024,L;K	L,H,H;C	H,E;C	J,H;C	E,J;R	a9;a3:K$4,J,H;D	H,H;AC(F)(H),H;K$2,J,L;D	L,L;AC(F)(L),L;K$6,J,J;AI	L<<16,H,H;C	H,E;C	J,H;C	E,J;R	a9;a4:A	J,72a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn35766(SB);A 24a,E
C	m+0(FP),J
C	32(J),F
A	l3+20(FP),G
A	72a,H;C	E,J;R	a9;a5:C$268435455,H;P	H,J;Af	a6;C	f,H;C	f,J;R	a9;a6:U	J,a7;K$24,L,H;D	H,H;A(F)(H),H;K	J<<2,H,H;R	a8;a7:C$26272368,H;a8:D	H,J;A(F)(J),J;K$4,H,H;a9:U	G,aa;D	G,G;A	J,(F)(G);aa:C	H,E
A E,r0+32(FP)
Y(X)
ab:
A	L,l4+24(FP)
C	F,J;C	f,F;C	L,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn35653(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,ar;C	32(L),J
A	l4+24(FP),F
D	F,F;A(J)(F),G;P$0,G;AR	ac;C	f,G;R	aq;ac:U	E,ao;K$4,E,G;D	G,G;K$88,E,M;D	M,M;A(J)(M),M;u$-268435456,M,Q;A(J)(G),G;C$1610612736,V;P	V,Q;j	ai;u$268435455,M,M;K$48,G,Q;D	Q,Q;A(J)(Q),Q;P	M,Q;AR	ad;K$44,G,G;D	G,G;A(J)(G),G;K	M<<1,G,G;R	ae;ad:K$28,G,V;D	V,V;A(J)(V),V;T	Q,M,M;K	M<<1,V,G;ae:D	G,M;AC(J)(M),M;u$64512,M,Q;C$56320,V;P	V,Q;j	ah;C	M,Q;C$57326,V;P	V,Q;AS	af;K$2,G,G;u$1023,M,M;R	am;af:C$57342,M;P	M,Q;AS	ag;K$2,G,M;D	M,M;AC(J)(M),M;AI	Q<<16,M,M;K$4,G,G;C$537985024,Q;K	Q,M,M;R	am;ag:K$4,G,M;D	M,M;AC(J)(M),M;K$2,G,Q;D	Q,Q;AC(J)(Q),Q;K$6,G,G;AI	Q<<16,M,M;R	am;ah:A	E,68a;C	F,80a;A	G,76a;C	L,E;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn35766(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;C	J,L;A	76a,G;C	F,J;C	E,M;A	68a,E;C	80a,F;R	am;ai:C$268435455,Q;P	Q,M;Af	aj;C	f,G;C	f,M;R	am;aj:U	M,ak;K$24,G,G;D	G,G;A(J)(G),G;K	M<<2,G,G;R	al;ak:C$26272368,G;al:D	G,M;A(J)(M),M;K$4,G,G;am:
A	l3+20(FP),H
U	H,an;D	H,Q;A	M,(J)(Q);an:N	G,aq;C$17,H;R	ap;ao:C$1,H;ap:A	H,(J)(F);C	f,G;aq:A	G,64a;C	E,H;C	L,E;C E,8a;A H,16a;O ·gcasmFwdFn35641(SB)
C	m+0(FP),J
A	40(J),J;U	J,as;ar:C	f,E
A E,r0+32(FP)
Y(X)
as:A	64a,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn35695(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;y$28,J,$4,F;A	F,F;r$14,F;AS	a4;C	32(E),G;u$268435455,J,J;C$·Fn35695_jt28(SB),E;D F,AN;C(E)(AN<<3),AN;R(AN);AZ$0xD29D635B;AZ$0xF2AA37BB;AZ$0xF2D6679B;R a3;AZ$0xD2857A1B;AZ$0xF2B0237B;AZ$0xF2C2137B;R a0;AZ$0xD2944A3B;AZ$0xF2B0247B;AZ$0xF2C4937B;R a1;AZ$0xD285677B;AZ$0xF2AA38DB;AZ$0xF2D4E79B;R a2;AZ$0xD2946F7B;AZ$0xF2AA3A3B;AZ$0xF2C6679B;R a4;a0:U	J,a4;K$4,H,H;D	H,H;A(G)(H),H;K	J<<2,H,H;D	H,H;AC(G)(H),E
A E,r0+16(FP)
Y(X)
a1:U	J,a4;K$4,H,H;D	H,H;A(G)(H),H;K	J<<2,H,H;D	H,H;A(G)(H),E
A E,r0+16(FP)
Y(X)
a2:K$8,H,H;D	H,H;A(G)(H),H;K	J<<1,H,H;D	H,H;AC(G)(H),E
A E,r0+16(FP)
Y(X)
a3:C$1,E;R	a5;a4:C	f,E;a5:
A E,r0+16(FP)
Y(X)

TEXT ·Fn35753(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a9;a0:C	32(E),L;T$32,G,G;A	G,80(E);D	H,G;A(L)(G),G;K$28,G,G;D	G,G;A(L)(G),G;t	56(E),(L,M);r	M,G;AF	a8;K	G<<4,L,G;t(G),(G,z);C	Ty4(SB),L;r	L,G;j	a7
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C(z),G;C	F,J;O(G)
C	m+0(FP),F
A	40(F),G;N	G,a4;N	E,a1;C	f,E;R	a6;a1:C	32(F),G
A	l2+16(FP),L
D	L,L;A(G)(L),G;P$0,G;AR	a2;C	f,E;R	a6;a2:
A	l0+8(FP),G
K$4,G,H;A	H,68a;C	E,J;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn35527(SB);A 24a,E
C	m+0(FP),E
A	40(E),F;N	F,a4
A	l1+12(FP),H
U	H,a3;C	32(E),J
A	l0+8(FP),F
K$12,F,G;D	G,G;A(J)(G),G;K$8,F,F;D	F,F;AG(J)(F),F;y$5,F,$27,L;D	H,M;P$0,F;AB	LT,G,L,F;A	F,(J)(M);a3:A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn35554(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	J,F;a6:A	80(F),H;K$32,H,H;A	H,80(F)
A E,r0+24(FP)
Y(X)
a7:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:AT$0;R	a9

TEXT ·Fn35760(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,100a;T$16,L,M;A	M,80(E);K$108,H,M;D	M,M;A(G)(M),H;T$4,L,G;C	J,F;C	G,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn35237(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;N	E,a0;C	f,E;R	a5;a0:C	32(G),Q
A	l1+12(FP),V
D	V,V;A(Q)(V),V;P$0,V;AR	a1;C	f,E;R	a5;a1:A	100a,V;T$4,V,d;D	d,d
A	l0+8(FP),W
K$8,W,c;D	c,c;Z(Q)(c),g;A(Q)(d),M;AL$0,g,a2;C$2,d;AG	d,(Q)(c);a2:K$4,W,H;K$12,W,V;D	V,V;A(Q)(V),V;AG(Q)(c),Q;y$5,Q,$27,d;P$0,Q;AB	LT,V,d,F;C	f,J;C	f,L;C	E,Q;C	G,E;C	Q,G;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn35518(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),V;U	V,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	Q,G;a5:A	100a,H;A	H,80(G)
A E,r0+16(FP)
Y(X)

TEXT ·Fn35851(SB),$96-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;D	G,G;A(L)(G),M;P$0,M;AV	a4;P$1114112,J;AF	a3;K$52,H,M;D	M,M;A(L)(M),H;U	H,a2;C	·_consts+2080(SB),M;K	H,M,M;D	M,M;Z(L)(M),M;N	M,a2
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	G,80a;A	H,76a;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn35850(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;C	32(G),H;AP$31,E,a0;C	·_consts+2088(SB),J;A	76a,F;K	F,J,J;D	J,J;A(H)(J),J;K	E<<2,J,E
A	l1+12(FP),J
u$31,J,J;K	J<<2,E,E;D	E,E
A	l2+16(FP),J
A	J,(H)(E);R	a4;a0:C	80a,E;C$7,J;A	J,(H)(E)
Y(X)
a1:
Y(X)
a2:C$30,E;A	E,(L)(G)
Y(X)
a3:C$1,E;A	E,(L)(G)
Y(X)
a4:
Y(X)

TEXT ·Fn3595(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),J;A	J,68a;T$16,J,J;A	J,80(E);C	f,H;C E,8a;A H,16a;O ·gcasmFwdFn3096(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),H
A	l0+8(FP),J
K$28,J,J;D	J,J;A(H)(J),J;N	J,a1;A	68a,J;P$4,J;w	a0;T$4,J,F;D	F,F;C$17,G;A	G,(H)(F);a0:C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),F
A	l1+12(FP),G
K$8,G,L;D	L,L;C$775,M;A	M,(F)(L);D	G,L;A	E,(F)(L);A	68a,L;T$4,L,L;D	L,L;Z(F)(L),J;C	H,E;C	G,H;C E,8a;A H,16a;C J,24a;O ·gcasmFwdFn11565(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;A	68a,G;T$3,G,G;D	G,G;Z(F)(G),J
A	l1+12(FP),H
C E,8a;A H,16a;C J,24a;O ·gcasmFwdFn11565(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;A	68a,G;T$2,G,G;D	G,G;Z(F)(G),J
A	l1+12(FP),H
C E,8a;A H,16a;C J,24a;O ·gcasmFwdFn11565(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;A	68a,G;T$1,G,G;D	G,G;Z(F)(G),J
A	l1+12(FP),H
C E,8a;A H,16a;C J,24a;O ·gcasmFwdFn11565(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;R	a4;a1:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;U	J,a3;a2:
Y(X)
a3:C	H,F;a4:A	68a,E;A	E,80(F)
Y(X)

TEXT ·Fn35957(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a1;C	32(E),L;D	H,M;A(L)(M),M;K$48,M,M;D	M,M;AC(L)(M),M;P$2,M;j	a0;N	J,a7;C$9260256,H;C$9118395,J;C$48,F;C$8398999,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;O Hp2(SB);R	a5;a0:C$9560263,H;C$9118395,J;C$47,F;C$8398999,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;O Hp2(SB);R	a4;a1:C$9260851,H;C$9118395,J;C$46,F;C$8398999,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;O Hp2(SB);R	a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:R	a3;a4:R	a4;a5:R	a5;a6:C	E,J;a7:K$12,J,H;D	H,H;A(L)(H),E;U	E,a8;K$4,E,H;D	H,H;A(L)(H),H;P$100,H;j	a6;a8:
A E,r0+16(FP)
Y(X)

TEXT ·Fn36053(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	ac;a0:T$32,F,F;A	F,80(E);N	H,a1;C	f,J;R	a9;a1:
A	H,l0+8(FP)
K$12,H,F;D	F,F;Z(L)(F),F;U	F,a2;C	f,F;R	a3;a2:K$4,H,F;D	F,F;A(L)(F),F;a3:
C	E,m+0(FP)
A	J,l1+12(FP)
C	F,H;C E,8a;S(H,J),16a;O ·Fn36053(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;A	E,68a;C	32(F),G
A	l0+8(FP),L
K$13,L,M;D	M,M;Z(G)(M),M;U	M,a4;C	f,G;R	a5;a4:K$8,L,M;D	M,M;A(G)(M),G;a5:C	F,E;C	G,H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·Fn36053(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;A	E,64a
A	l1+12(FP),H
U	H,a8;C	32(F),G
A	l0+8(FP),L
D	L,M;t	56(F),(Q,V);C	H,d;A(G)(M),H;r	V,d;AF	ab;K	d<<4,Q,G;t(G),(G,z);C	Ty3(SB),M;r	M,G;j	aa;C(z),J;C	F,E;O(J)
C	m+0(FP),E
A	40(E),J;U	J,a7;a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:C	E,F;a8:C	F,E
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn38023(SB);A	64a,J;A	68a,F;K	F,J,J;K$1,J,J
C	m+0(FP),E
a9:A	80(E),H;K$32,H,H;A	H,80(E);C	J,E
A E,r0+16(FP)
Y(X)
aa:C	G,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn36092(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a0;C	32(E),J;T$8,H,F;C	f,G;R	a2;a0:
Y(X)
a1:C	M,G;C	L,F;a2:K$4,F,L;K$1,G,M;K$8,F,F;D	F,F;A(J)(F),F;N	F,a1;U	G,a3
C	E,m+0(FP)
A	H,l0+8(FP)
R	a5;a3:C E,8a;A H,16a;O ·gcasmFwdFn38023(SB);R	a0;a4:T$4,L,L;C	F,M;a5:D	L,F;A(J)(F),F;U	F,a7;A	M,44a;A	L,52a;K$4,F,G;D	G,G;A(J)(G),J;U	J,a6;A	F,48a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	48a,F;a6:C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J
A	l0+8(FP),H
A	52a,L;A	44a,M;a7:T$1,M,F;P$1,F;AV	a4;R	a3

TEXT ·Fn36121(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,G;A(F)(G),G;D	J,L;A(F)(L),L;P	G,L;j	a2;K$4,H,G;D	G,G;A(F)(G),G;K$4,J,L;D	L,L;A(F)(L),L;P	G,L;j	a1;K$12,H,G;D	G,G;A(F)(G),G;K$8,H,H;D	H,H;A(F)(H),H;K$12,J,L;D	L,L;A(F)(L),L;K$8,J,J;D	J,J;A(F)(J),J;T	H,G,M;T	J,L,L;P	M,L;j	a0;P	G,H;Ad	a6;R	a4;a0:C$1,E;R	a3;a1:C$1,E;R	a3;a2:C$1,E;a3:
A E,r0+16(FP)
Y(X)
a4:C	f,E;R	a3;a5:K$1,J,J;a6:D	H,L;Z(F)(L),L;D	J,M;Z(F)(M),M;T	M,L,L;N	L,a7;K$1,H,H;P	H,G;j	a5;R	a4;a7:C	L,E;R	a3

TEXT ·Fn36314(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;T$1,J,F;P	F,H;AF	a0;C	32(E),G;R	a1;a0:P	H,J;AD	EQ,E
A E,r0+16(FP)
Y(X)
a1:K$1,H,L;D	L,L;Z(G)(L),L;C	L,M;C	·_consts+2096(SB),Q;K	M<<2,Q,M;D	M,M;u$252,L,L;A(G)(M),M;P$216,L;j	a2;K$3,H,L;P	L,J;Af	a3;D	L,L;Z(G)(L),L;u$252,L,L;P$220,L;w	a3;R	a4;a2:P$220,L;w	a5;a3:K	H,M,H;P	H,F;AS	a1;R	a0;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn36331(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;P$128,H;Ad	a4;u$16711680,H,J;P$9371648,J;w	a3;N	J,a1;C	32(E),J;AY$65280,H;w	a0;y$6,H,$26,H;u$1020,H,H;C	·_consts+2104(SB),F;K	F,H,H;D	H,H;A(J)(H),H;P$2,H;j	a1;C$2,E;R	a2;a0:P$255,H;AS	a1;C	·_consts+2104(SB),F;K	H<<2,F,H;D	H,H;A(J)(H),H;P$1,H;j	a1;C$1,E;R	a2;a1:C$-400,E;a2:
A E,r0+16(FP)
Y(X)
a3:C$3,E
A E,r0+16(FP)
Y(X)
a4:C$1,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn36426(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;P	H,J;Af	a0;C	32(E),F;R	a2;a0:C$1,E;a1:
A E,r0+16(FP)
Y(X)
a2:D	H,G;k(F)(G),G;AL$31,G,a3;K$1,G,G;u$255,G,G;P$162,G;Ad	a9;K$1,H,G;P	G,J;Af	a8;D	G,G;Z(F)(G),G;P$64,G;Ad	a7;P$255,G;w	a6;T$127,G,G;u$255,G,G;P$34,G;Ad	a5;C$2,E;R	a4;a3:C$1,E;a4:K	H,E,H;P	H,J;AS	a2;R	a0;a5:C	f,E;R	a1;a6:C	f,E;R	a1;a7:C	f,E;R	a1;a8:C	f,E;R	a1;a9:C	f,E;R	a1

TEXT ·Fn36640(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(E),F;A	F,96a;T$16,F,F;A	F,100a;A	F,80(E);C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn36637(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;N	E,a0;C	f,E;R	a5;a0:
A	l1+12(FP),E
U	E,a2
A	l2+16(FP),G
P$65536,G;Ad	a1;C	32(F),G;A	100a,L;D	L,M;C$65535,Q;A	Q,(G)(M);C	F,E
A	l0+8(FP),H
C$9101901,J;C	L,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn36713(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;C	G,F;C	f,E;R	a5;a1:
A	l0+8(FP),H
C	E,J
A	l3+20(FP),L
A	l4+24(FP),M
A	l5+28(FP),Q
A	l6+32(FP),V
C	F,E;C$9844351,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn36641(SB);A 48a,E
C	m+0(FP),d
A	40(d),W;N	W,a3;C	d,F;R	a5;a2:C	F,E
A	l0+8(FP),H
C$8657358,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn36713(SB)
C	m+0(FP),G
A	40(G),L;U	L,a4;a3:C	f,E
A E,r0+40(FP)
Y(X)
a4:C	G,F;C	f,E;a5:A	96a,H;A	H,80(F)
A E,r0+40(FP)
Y(X)

TEXT ·Fn36671(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;A	80(E),L;T$16,L,M;A	M,80(E);T$4,L,M;D	M,M;A	f,(G)(M);U	H,a1;K$32,H,Q;D	Q,Q;Z(G)(Q),Q;U	Q,a0;K$33,H,V;C$9607861,J;C$6,F;R	aa;a0:C$9607861,J;C	f,F;R	a3;a1:C	f,H;a2:A	L,80(E);C	H,E
A E,r0+16(FP)
Y(X)
a3:D	J,Q;Z(G)(Q),Q;P	Q,F;w	a4;C	f,H;R	a2;a4:K$39,H,Q;D	Q,Q;Z(G)(Q),G;T$58,G,G;u$255,G,G;P$246,G;AF	a5;C	f,H;R	a2;a5:
C	E,m+0(FP)
A	L,76a;C	M,80a;K$39,H,H;T$4,L,J;C$10,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37980(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a8;C	32(G),H;C	80a,J;A(H)(J),J;N	J,a6;C	G,E;A	76a,L;C	f,H;R	a2;a6:D	J,J;Z(H)(J),H;AI$32,H,H;P$32,H;w	a7;C	G,E;A	76a,L;C	f,H;R	a2;a7:A	76a,L;C	E,H;C	G,E;R	a2;a8:C	f,E
A E,r0+16(FP)
Y(X)
a9:K$1,V,V;T$1,F,F;C	d,J;aa:D	J,d;Z(G)(d),d;P	d,Q;j	ad;U	d,ac;U	F,ab;D	V,Q;Z(G)(Q),Q;K$1,J,d;N	Q,a9;C	f,Q;R	ae;ab:C	J,d;R	ae;ac:C	J,d;R	ae;ad:C	J,d;ae:C	d,J;C	Q,F;R	a3

TEXT ·Fn36693(SB),$112-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),J;A	J,96a;T$32,J,J;A	J,80(E);C E,8a;A H,16a;O ·gcasmFwdFn36688(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;AL$31,E,a0;A	96a,F;C	f,H;R	a5;a0:C	32(J),Q;A	96a,V;T$4,V,d;D	d,d;C$393216,W;A	W,(Q)(d);T$12,V,d;D	d,d;C$4294967300,W;C	W,(Q)(d)
A	l0+8(FP),H
K$768,H,d;D	d,d;A(Q)(d),d;K$8,d,d;D	d,d;A(Q)(d),Q;T$16,V,F;T$20,V,G;T$12,V,L;C	J,E;C	Q,J;C$1,M;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn36661(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),V;N	V,a3;N	E,a1;C$7,J;R	a2;a1:C	32(Q),J;K$28,E,F;D	F,F;A(J)(F),J;a2:A	J,100a;C	E,H;C	Q,E;C E,8a;A H,16a;O ·gcasmFwdFn36628(SB)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C	32(J),H;A	96a,F;T$16,F,G;D	G,G;A(H)(G),H;A	100a,G;P$1,G;AB	EQ,H,f,H;a5:A	F,80(J);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn36859(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C E,8a;O ·gcasmFwdFn19277(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;P$1,E;w	a0;C	H,E;C E,8a;O ·gcasmFwdFn19273(SB)
C	m+0(FP),E
A	40(E),H;N	H,a1;C	E,H;a0:C	H,E
A	l0+8(FP),H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn19284(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:P$1,E;AD	EQ,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn36976(SB),$272-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),F;A	F,76a;T$176,F,G;A	G,72a;A	G,80(E);T$80,F,H;A	H,80a;K$80,J,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn36968(SB);A	76a,F;T$128,F,H;A	H,84a
C	m+0(FP),E
A	l1+12(FP),J
A	80a,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn36970(SB)
A	l1+12(FP),F
K$40,F,J
C	m+0(FP),E
A	72a,H;A	80a,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn36970(SB)
C	m+0(FP),F
C	32(F),G;A	76a,L;T$144,L,M;D	M,M;A(G)(M),M;T$148,L,Q;D	Q,Q;A(G)(Q),Q;T$152,L,V;D	V,V;A(G)(V),V;T$156,L,d;D	d,d;A(G)(d),d;T$160,L,W;D	W,W;A(G)(W),W;T$164,L,c;D	c,c;A(G)(c),c;T$168,L,g;D	g,g;A(G)(g),g;T$172,L,n;D	n,n;A(G)(n),n;A	72a,AA;D	AA,AA;A(G)(AA),AA;T$140,L,v;D	v,v;A(G)(v),v;C$19,q;AW	v,q,s;C$16777216,AE;K	AE,s,s;D	s,s;K	s>>25,AA,s;A	s,s;K	s->26,n,s;A	s,s;K	s->25,g,s;A	s,s;K	s->26,c,s;A	s,s;K	s->25,W,s;A	s,s;K	s->26,d,s;A	s,s;K	s->25,V,s;A	s,s;K	s->26,Q,s;A	s,s;K	s->25,M,s;A	s,s;K	s->26,v,s;Al$25,s,$7,s;AQ	q,AA,s,AA
A	l0+8(FP),s
D	s,AM;k	AA,(G)(AM);y$16,AA,$16,AM;K$2,s,Ah;D	Ah,Ah;k	AM,(G)(Ah);y$8,AA,$24,AM;K$1,s,Ah;D	Ah,Ah;k	AM,(G)(Ah);A	AA,AM;K	AM->26,n,n;y$14,n,$18,AM;K$5,s,Ah;D	Ah,Ah;k	AM,(G)(Ah);y$6,n,$26,AM;K$4,s,Ah;D	Ah,Ah;k	AM,(G)(Ah);y$24,AA,$2,AA;AI	n<<2,AA,AA;K$3,s,AM;D	AM,AM;k	AA,(G)(AM);A	n,AA;K	AA->25,g,g;y$13,g,$19,AA;K$8,s,AM;D	AM,AM;k	AA,(G)(AM);y$5,g,$27,AA;K$7,s,AM;D	AM,AM;k	AA,(G)(AM);u$29360128,n,n;y$22,n,$10,n;AI	g<<3,n,n;K$6,s,AA;D	AA,AA;k	n,(G)(AA);A	g,n;K	n->26,c,c;y$11,c,$21,n;K$11,s,AA;D	AA,AA;k	n,(G)(AA);y$3,c,$29,n;K$10,s,AA;D	AA,AA;k	n,(G)(AA);u$65011712,g,g;y$21,g,$11,g;AI	c<<5,g,g;K$9,s,n;D	n,n;k	g,(G)(n);A	c,g;K	g->25,W,W;y$18,W,$14,g;K$15,s,n;D	n,n;k	g,(G)(n);y$10,W,$22,g;K$14,s,n;D	n,n;k	g,(G)(n);y$2,W,$30,g;K$13,s,n;D	n,n;k	g,(G)(n);A	W,g;K	g->26,d,d;K$16,s,g;D	g,g;k	d,(G)(g);u$33030144,c,c;y$19,c,$13,c;AI	W<<6,c,W;K$12,s,c;D	c,c;k	W,(G)(c);y$16,d,$16,W;K$18,s,c;D	c,c;k	W,(G)(c);y$8,d,$24,W;K$17,s,c;D	c,c;k	W,(G)(c);A	d,W;K	W->25,V,V;y$15,V,$17,W;K$21,s,c;D	c,c;k	W,(G)(c);y$7,V,$25,W;K$20,s,c;D	c,c;k	W,(G)(c);y$24,d,$1,d;AI	V<<1,d,d;K$19,s,W;D	W,W;k	d,(G)(W);A	V,d;K	d->26,Q,Q;y$13,Q,$19,d;K$24,s,W;D	W,W;k	d,(G)(W);y$5,Q,$27,d;K$23,s,W;D	W,W;k	d,(G)(W);u$58720256,V,V;y$23,V,$9,V;AI	Q<<3,V,V;K$22,s,d;D	d,d;k	V,(G)(d);A	Q,V;K	V->25,M,M;y$12,M,$20,V;K$27,s,d;D	d,d;k	V,(G)(d);y$4,M,$28,V;K$26,s,d;D	d,d;k	V,(G)(d);u$31457280,Q,Q;y$21,Q,$11,Q;AI	M<<4,Q,Q;K$25,s,V;D	V,V;k	Q,(G)(V);A	M,Q;K	Q->26,v,Q;y$10,Q,$22,V;K$30,s,d;D	d,d;k	V,(G)(d);y$2,Q,$30,V;K$29,s,d;D	d,d;k	V,(G)(d);u$33292288,Q,V;y$18,V,$14,V;u$66060288,M,M;y$20,M,$12,M;AI	Q<<6,M,M;K$28,s,Q;D	Q,Q;T$96,L,d;D	d,d;T$100,L,W;D	W,W;T$104,L,c;D	c,c;T$108,L,g;D	g,g;T$112,L,n;D	n,n;T$116,L,AA;D	AA,AA;T$120,L,v;D	v,v;T$124,L,AM;D	AM,AM;A	84a,Ah;D	Ah,Ah;T$92,L,Aq;D	Aq,Aq;T$32,L,At;D	At,At;T$30,L,R24;D	R24,R24;T$31,L,R25;D	R25,R25;T$27,L,z;D	z,z;T$28,L,X;D	X,X;T$29,L,E;D	E,E;T$24,L,H;D	H,H;T$25,L,J;D	J,J;T$26,L,F;D	F,F;C	F,256a;T$21,L,F;D	F,F;C	F,248a;T$22,L,F;D	F,F;C	F,240a;T$23,L,F;D	F,F;C	F,232a;T$17,L,F;D	F,F;C	F,224a;T$18,L,F;D	F,F;C	F,216a;T$19,L,F;D	F,F;C	F,208a;T$16,L,F;D	F,F;C	F,200a;T$20,L,F;D	F,F;C	F,192a;T$14,L,F;D	F,F;C	F,184a;T$15,L,F;D	F,F;C	F,176a;T$11,L,F;D	F,F;C	F,168a;T$12,L,F;D	F,F;C	F,160a;T$13,L,F;D	F,F;C	F,152a;T$8,L,F;D	F,F;C	F,144a;T$9,L,F;D	F,F;C	F,136a;T$10,L,F;D	F,F;C	F,128a;T$5,L,F;D	F,F;C	F,120a;T$6,L,F;D	F,F;C	F,112a;T$7,L,F;D	F,F;C	F,104a;T$2,L,F;D	F,F;C	F,96a;T$3,L,F;D	F,F;C	F,88a;T$1,L,F;D	F,F;T$4,L,L;D	L,L;K$31,s,s;D	s,s;k	V,(G)(s);k	M,(G)(Q);A(G)(d),M;A(G)(W),Q;A(G)(c),V;A(G)(g),d;A(G)(n),W;A(G)(AA),c;A(G)(v),g;A(G)(AM),n;A(G)(Ah),AA;A(G)(Aq),v;AW	q,v,AM;K	AE,AM,AE;D	AE,AE;K	AE>>25,AA,AE;A	AE,AE;K	AE->26,n,AE;A	AE,AE;K	AE->25,g,AE;A	AE,AE;K	AE->26,c,AE;A	AE,AE;K	AE->25,W,AE;A	AE,AE;K	AE->26,d,AE;A	AE,AE;K	AE->25,V,AE;A	AE,AE;K	AE->26,Q,AE;A	AE,AE;K	AE->25,M,AE;A	AE,AE;K	AE->26,v,AE;Al$25,AE,$7,AE;AQ	q,AA,AE,AA;k	AA,(G)(At);y$16,AA,$16,q;k	q,(G)(R24);y$8,AA,$24,q;k	q,(G)(R25);A	AA,q;K	q->26,n,n;y$14,n,$18,q;k	q,(G)(z);y$6,n,$26,q;k	q,(G)(X);y$24,AA,$2,AA;AI	n<<2,AA,AA;k	AA,(G)(E);A	n,AA;K	AA->25,g,g;y$13,g,$19,AA;k	AA,(G)(H);y$5,g,$27,AA;k	AA,(G)(J);u$29360128,n,n;y$22,n,$10,n;AI	g<<3,n,n;C	256a,AA;k	n,(G)(AA);A	g,n;K	n->26,c,c;y$11,c,$21,n;C	248a,AA;k	n,(G)(AA);y$3,c,$29,n;C	240a,AA;k	n,(G)(AA);u$65011712,g,g;y$21,g,$11,g;AI	c<<5,g,g;C	232a,n;k	g,(G)(n);A	c,g;K	g->25,W,W;y$18,W,$14,g;C	224a,n;k	g,(G)(n);y$10,W,$22,g;C	216a,n;k	g,(G)(n);y$2,W,$30,g;C	208a,n;k	g,(G)(n);A	W,g;K	g->26,d,d;C	200a,g;k	d,(G)(g);u$33030144,c,c;y$19,c,$13,c;AI	W<<6,c,W;C	192a,c;k	W,(G)(c);y$16,d,$16,W;C	184a,c;k	W,(G)(c);y$8,d,$24,W;C	176a,c;k	W,(G)(c);A	d,W;K	W->25,V,V;y$15,V,$17,W;C	168a,c;k	W,(G)(c);y$7,V,$25,W;C	160a,c;k	W,(G)(c);y$24,d,$1,d;AI	V<<1,d,d;C	152a,W;k	d,(G)(W);A	V,d;K	d->26,Q,Q;y$13,Q,$19,d;C	144a,W;k	d,(G)(W);y$5,Q,$27,d;C	136a,W;k	d,(G)(W);u$58720256,V,V;y$23,V,$9,V;AI	Q<<3,V,V;C	128a,d;k	V,(G)(d);A	Q,V;K	V->25,M,M;y$12,M,$20,V;C	120a,d;k	V,(G)(d);y$4,M,$28,V;C	112a,d;k	V,(G)(d);u$31457280,Q,Q;y$21,Q,$11,Q;AI	M<<4,Q,Q;C	104a,V;k	Q,(G)(V);A	M,Q;K	Q->26,v,Q;y$10,Q,$22,V;C	96a,d;k	V,(G)(d);y$2,Q,$30,V;C	88a,d;k	V,(G)(d);u$33292288,Q,V;y$18,V,$14,V;k	V,(G)(F);u$66060288,M,F;y$20,F,$12,F;AI	Q<<6,F,F;k	F,(G)(L);Z(G)(s),F;A	76a,L;T$32,L,M;D	M,M;Z(G)(M),M;AU	M<<7,F,F;k	F,(G)(s)
C	m+0(FP),F
A	L,80(F)
Y(X)

TEXT ·Fn37104(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;D	F,L;A	f,(G)(L);U	H,a1;U	J,a0
C	E,m+0(FP)
D	J,M;Z(G)(M),M;P$58,M;w	a3;C$1,F;R	a6;a0:C	f,E;R	a2;a1:C	f,E;a2:
A E,r0+24(FP)
Y(X)
a3:C$-1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15102(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a2;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:K	J,F,Q;D	Q,Q;Z(G)(Q),M;K$1,F,F;a6:U	M,a3;P$58,M;j	a5
A	H,l0+8(FP)
A	J,l1+12(FP)
C	L,80a;A	F,76a;T$1,F,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15102(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a4;C	32(G),L;C	80a,M;A	E,(L)(M);A	76a,L
A	l1+12(FP),M
K	M,L,J;C	G,E
A	l0+8(FP),H
R	a3

TEXT ·Fn37139(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;N	H,a0;C	f,E;R	a9;a0:N	J,a1;C	f,E;R	a9;a1:N	F,a2;C	f,E;R	a9;a2:C	32(E),M;K$4,J,Q;D	Q,Q;A(M)(Q),M;P$1,M;w	a3;C	f,E;R	a9;a3:
C	E,m+0(FP)
A	H,l0+8(FP)
A	L,l4+24(FP)
C	J,H;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37095(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;C	32(G),L;U	E,a4
A	l4+24(FP),M
D	M,M;C$1,Q;A	Q,(L)(M);D	E,M;Z(L)(M),M;U	M,a6;C	E,H;R	af;a4:
A	l4+24(FP),H
D	H,H;A	f,(L)(H);C	f,E
A E,r0+32(FP)
Y(X)
a5:C	f,E
A E,r0+32(FP)
Y(X)
a6:C	f,H;a7:U	H,a8;C	·_consts+56(SB),F;A(L)(F),F;t	56(G),(L,M);r	M,F;AF	ad;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	ac;C(z),J;C	E,H;C	G,E;O(J)
C	m+0(FP),J
A	40(J),J;N	J,a5;C	f,E
A E,r0+32(FP)
Y(X)
a8:A	E,68a
A	l0+8(FP),M
K$184,M,M;D	M,M;A(L)(M),H;C	E,J;C$-1,F;C	G,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn15102(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;C	32(G),F;C	·_consts+56(SB),L;A(F)(L),F;t	56(G),(L,M);r	M,F;AF	ab;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),H;r	H,F;j	aa;A	E,64a;C(z),J;C	G,E;A	68a,H;O(J)
C	m+0(FP),J
A	40(J),J;N	J,a5;A	64a,E;a9:
A E,r0+32(FP)
Y(X)
aa:C	F,E;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:C	F,E;C	Ty2(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:C	M,E;C	Q,M;af:P$123,M;w	ag;K$1,E,M;D	M,Q;Z(L)(Q),Q;N	Q,ae;C	H,E;R	a6;ag:C	E,J;C	H,E;C	J,H;R	a7

TEXT ·Fn37362(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
C l1+16(FP),J
k(E),AN;C$4294967295,F;r	F,J;Af	a0;C	f,E;R	a6;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	J,l1+16(FP)
N	H,a3;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;N	E,a1;C	f,E;R	a6;a1:A	E,68a
C	m+0(FP),E
C$24,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;U	E,a2
C	m+0(FP),J
C	32(J),J;A	68a,H;R	a5;a2:
C	m+0(FP),E
A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB);C	f,E
A E,r0+24(FP)
Y(X)
a3:C$24,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;N	E,a4;C	f,E;R	a6;a4:
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a5:K$16,E,F;D	F,F;C	f,(J)(F);K$8,E,F;D	F,F
C	l1+16(FP),G
C	G,(J)(F);K$4,E,F;D	F,F;A	H,(J)(F);D	E,H;C$1,F;k	F,(J)(H);K$1,E,H;D	H,H
A	l0+8(FP),F
P$0,F;AD	EQ,F;k	F,(J)(H);a6:
A E,r0+24(FP)
Y(X)

TEXT ·Fn37378(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),F
k(E),AN;CBZ	J,a4
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;K$16,H,L;D	L,L;C(G)(L),M;K	M,J,Q;r	Q,M;AS	a1;C$268435455,M;r	M,Q;AS	a1
A	F,l2+24(FP)
C	L,80a;C	Q,64a;D	H,F;C	F,72a;A(G)(F),H;Ac$4,Q,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn38025(SB);A 24a,E;U	E,a0
C	m+0(FP),H
C	32(H),H;C	80a,J;C	64a,F;C	F,(H)(J);C	72a,J;A	E,(H)(J);C$1,E;R	a2;a0:
C	m+0(FP),E
A	l2+24(FP),H
C$14,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37398(SB)
C	m+0(FP),G
C	32(G),H;C	f,E;R	a2;a1:C	F,H;C$14,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37398(SB)
C	m+0(FP),G
C	32(G),H;C	f,E;a2:U	E,a3
A	l0+8(FP),J
K$8,J,F;D	F,F;C(H)(F),G;K$16,J,L;D	L,L;C(H)(L),M;r	G,M;Af	a6;Ac$4,G,M;R	a8;a3:C	f,E;R	a5;a4:C$1,E;a5:
A E,r0+32(FP)
Y(X)
a6:C	M,(H)(F);C$1,E;R	a5;a7:K$16,M,M;a8:D	J,Q;A(H)(Q),Q;K	Q,M,Q;K$5,Q,V;D	V,V;C	f,(H)(V);D	Q,Q;C	f,(H)(Q);K$1,G,G;C(H)(L),Q;r	G,Q;AS	a7;C	Q,M;R	a6

TEXT ·Fn37424(SB),$112-36
I
C m+0(FP),E
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),F
A l3+28(FP),G
k(E),AN;U	G,a0;C	32(E),M;D	G,Q;Z(M)(Q),M;P$0,M;AB	NE,G,f,M;R	a1;a0:C	f,M;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
K$8,H,L;A	L,100a;C	M,G;C E,8a;A H,16a;C J,24a;S(F,G),32a;A L,40a;O ·gcasmFwdFn37508(SB);A 48a,E
C	m+0(FP),M
A	40(M),Q;N	Q,a7;N	E,a2;C	f,E;R	aa;a2:A	E,96a;C	E,H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn37488(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a7;AL$31,E,a5;C	J,E;A	96a,H;C E,8a;A H,16a;O ·gcasmFwdFn37471(SB);A 24a,E
A	l0+8(FP),J
AH$8,J;j	a3
C	m+0(FP),F
R	a4;a3:
C	m+0(FP),F
C	32(F),G;D	E,L;A(G)(L),L;A	100a,M;D	M,M;A	L,(G)(M);K$4,E,L;D	L,L;A(G)(L),L;K$12,J,J;D	J,J;A	L,(G)(J);a4:C	F,E;A	96a,H;C E,8a;A H,16a;O ·gcasmFwdFn37479(SB)
C	m+0(FP),J
A	40(J),J;N	J,a7;C	f,E
A E,r0+32(FP)
Y(X)
a5:C	J,E;C$16,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;N	E,a9
A	l0+8(FP),G
AH$8,G;w	a6;K$12,G,G;D	G,G;A	f,(F)(G);A	100a,G;D	G,G;C$14,L;A	L,(F)(G);a6:C	J,E;A	96a,H;C E,8a;A H,16a;O ·gcasmFwdFn37479(SB)
C	m+0(FP),J
A	40(J),J;U	J,a8;a7:C	f,E
A E,r0+32(FP)
Y(X)
a8:C	f,E
A E,r0+32(FP)
Y(X)
a9:K$8,E,H;D	H,H;A	f,(F)(H);D	E,H;C	f,(F)(H);K$12,E,H;D	H,H;A	96a,J;A	J,(F)(H);aa:
A E,r0+32(FP)
Y(X)

TEXT ·Fn3745(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$8,H,G;D	G,G;A(F)(G),L;K$4,H,M;D	M,M;A(F)(M),Q;P	L,Q;Af	a0;D	H,J;A(F)(J),J;R	a3;a0:AH$129,L;Af	a1;C	f,H;R	a4;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
C	G,80a;C	M,72a;D	H,G;C	G,64a;A(F)(G),G;K$128,L,L;A	L,60a;K$12,H,M;D	M,M;A(F)(M),F;AW	F,L,F;Ac$2,F,J;C	G,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn4328(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;N	E,a2;C	f,H;R	a4;a2:C	32(F),F;C	72a,H;A	60a,J;A	J,(F)(H);C	64a,H;A	E,(F)(H);C	80a,H;A(F)(H),L;C	H,G;C	E,J
A	l0+8(FP),H
a3:K$1,L,M;A	M,(F)(G);K$12,H,H;D	H,H;A(F)(H),H;AQ	L,J,H,H;a4:C	H,E
A E,r0+16(FP)
Y(X)
a5:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn37528(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$24,H,L;D	L,L;A(G)(L),H;D	F,L;C$438,M;A	M,(G)(L);C$67108864,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn14064(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AL$31,E,a0;C	32(G),H
A	l0+8(FP),J
K$28,J,F;D	F,F;A	f,(H)(F);R	a4;a0:C	E,H;C$9137603,J;C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn37915(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(F),H
A	l0+8(FP),J
K$28,J,G;D	G,G;A	E,(H)(G);U	E,a3;C	F,G;C$1,E;R	a6;a3:C	F,G;a4:C	·_consts+728(SB),F;A(H)(F),F;U	J,a5;K$4,J,L;D	L,L;A	F,(H)(L);D	J,J;C$11,F;A	F,(H)(J);a5:C	f,E;a6:A	68a,H;A	H,80(G)
A E,r0+16(FP)
Y(X)

TEXT ·Fn3757(SB),$16-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;U	H,a2;U	G,a0;C$21365376,E;R	a1;a0:C$21365344,E;a1:C	H,F;C	f,G;R	a6;a2:U	F,a3;D	J,H;C$48,J;k	J,(L)(H);C$1,E;R	a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:
A E,r0+24(FP)
Y(X)
a5:C	M,G;a6:K$1,G,M;y$4,H,$28,H;N	H,a5;K	G,J,J;R	a8;a7:T$1,J,J;C	H,F;a8:u$15,F,H;K	H,E,H;D	H,H;Z(L)(H),H;D	J,G;k	H,(L)(G);y$4,F,$28,H;N	H,a7;C	M,E;R	a4

TEXT ·Fn3768(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a4
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),F;K$12,H,H;D	H,H;C	H,80a;P$32,J;C$32,G;AB	LS,G,J,J;A	J,72a;A	J,(F)(H);C E,8a;O ·gcasmFwdFn3740(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a0;C	32(H),G
A	l0+8(FP),L
D	L,L;A	E,(G)(L);A	72a,G;y$1,G,$31,J;A	J,76a;C$40,F;C	E,G;C	H,E;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn3758(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;N	E,a2;C	G,E;C E,8a;O ·gcasmFwdFn3747(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a0;C	32(H),F
A	l0+8(FP),G
K$4,G,G;D	G,G;A	E,(F)(G);D	76a,F;Ac$2,F,F;K	F<<1,F,J;C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·Fn3776(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a0;N	E,a2;C	32(F),G;C	80a,L;A(G)(L),H;C	F,E;C$4,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn4329(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a1;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(F),H
A	l0+8(FP),J
K$8,J,F;D	F,F;A	E,(H)(F);U	E,a3;K$16,J,J;D	J,J;C$40,F;A	F,(H)(J);C	f,E;a2:
A E,r0+16(FP)
Y(X)
a3:C$2,E
A E,r0+16(FP)
Y(X)
a4:C$3,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn37684(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
k(E),AN;P$1,G;w	a0;C$8,E;R	a4;a0:C	32(E),G;D	F,F;Z(G)(F),G;P$40,G;Af	a1;C$8,E;R	a4;a1:
C	E,m+0(FP)
A	H,l0+8(FP)
C	F,64a;C$96,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn37541(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a6;U	E,a5;C	32(F),H;C	64a,J;Z(H)(J),F;C	F,G;P$40,G;w	a2;u$1,F,F;AI$2,F,F;D	E,G;A	F,(H)(G);Z(H)(J),J;y$1,J,$7,J;K$11,J,J;A	J,J;u$31,J,J;Ac	J,F,J;R	a3;a2:C$-1,J;a3:K$4,E,F;D	F,F;C	f,(H)(F);D	E,F;A	J,(H)(F)
A	l0+8(FP),J
D	J,J;A	E,(H)(J);C	f,E;a4:
A E,r0+24(FP)
Y(X)
a5:C$5,E
A E,r0+24(FP)
Y(X)
a6:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn3776(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;U	H,a7;U	J,a6
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn3740(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),F
A	l0+8(FP),G
D	G,G;A	E,(F)(G)
A	l1+12(FP),F
K$4,F,J;C	E,F;C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn3773(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;N	E,a5;C	F,E;C E,8a;O ·gcasmFwdFn3747(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),J
A	l0+8(FP),F
K$4,F,G;D	G,G;A	E,(J)(G);N	E,a0;C$3,E;R	a4;a0:A	E,68a;C	H,E;C E,8a;O ·gcasmFwdFn3740(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),G;A	68a,L;D	L,L;A	E,(G)(L);C$512,J;C$24,F;C	E,G;C	H,E;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn3758(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a2;a1:C	f,E
A E,r0+16(FP)
Y(X)
a2:C	32(G),H;N	E,a3;A	68a,J;K$4,J,J;D	J,J;C	f,(H)(J);C	f,E;a3:
A	l0+8(FP),F
C	H,J;a4:N	E,a5;K$8,F,H;D	H,H;A	f,(J)(H);C	f,E;a5:
A E,r0+16(FP)
Y(X)
a6:C$9,E
A E,r0+16(FP)
Y(X)
a7:C$3,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn37776(SB),$144-20
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),M;A	M,108a;T$16,M,Q;A	Q,80(E);T$4,M,J;C$28254700,F;C$28254704,G;C$1,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn14097(SB);A 40a,E
C	m+0(FP),M
C	32(M),Q;AH$1,E;j	a0;C	·_consts+728(SB),H;C$44,J;A	J,(Q)(H);C	f,H;R	ae;a0:C	·_consts+752(SB),G;A(Q)(G),J;C	E,H;C$67117060,F;C	M,E;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37757(SB);A 32a,E;AH$1,E;j	a1
C	m+0(FP),J
C	f,H;R	ad;a1:A	E,120a;AL$31,E,a2
C	m+0(FP),J
R	a3;a2:
C	m+0(FP),J
C	32(J),F;C	·_consts+736(SB),G;A(F)(G),G;P	G,E;Ar	a4;a3:AL$31,E,a6;C	f,H;R	ac;a4:C	·_consts+744(SB),G;A(F)(G),G;U	G,a6;Ac$2,E,L;K	L<<2,L,L;K	G,L,G;D	G,L;A(F)(L),L;AP$31,L,a5;C	L,E;R	a6;a5:K$8,G,G;D	G,G;Z(F)(G),G;P$1,G;w	ab;a6:A	E,116a;C	J,E;C$40,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E;N	E,a7
C	m+0(FP),M
C	f,E;R	aa;a7:A	E,124a;K$16,E,J;D	J,J;C	J,128a
C	m+0(FP),E
C$4096,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;C	128a,G;A	E,(F)(G);N	E,a8;C	J,E;A	124a,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),M
C	f,E;R	aa;a8:A	124a,M;K$28,M,L;A	116a,H;C$4096,F;C	f,G;C	E,M;C	J,E;C	M,J;C E,8a;S(H,J),16a;A F,24a;C G,32a;A L,40a;O ·gcasmFwdFn37749(SB);A 48a,E
C	m+0(FP),M
C	32(M),Q;N	E,a9;A	124a,E;K$32,E,J;D	J,J;C$4294967296,F;C	F,(Q)(J);K$20,E,J;D	J,J;C$17592186044416,F;C	F,(Q)(J);K$8,E,J;D	J,J;C	f,(Q)(J);D	E,J;A	116a,F;A	F,(Q)(J);R	aa;a9:A	E,112a;C	128a,J;A(Q)(J),H;C	M,E;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	124a,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;C	·_consts+728(SB),F;A	112a,G;A	G,(J)(F);C	E,M;C	f,E;aa:C	M,J;C	E,H;A	120a,E;R	ac;ab:C	·_consts+728(SB),G;C$8,L;A	L,(F)(G);C	f,H;ac:N	H,ad;C	E,H;C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn14042(SB);A 24a,E
C	m+0(FP),J
C	f,H;ad:C	J,M;ae:A	108a,J;A	J,80(M);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn37857(SB),$64-24
I
C m+0(FP),E
l l0+8(FP),F0
l	F0,H;y$52,H,$11,H;P$1023,H;AS	ab;l$(-1.0),F1;AK	F0,F1,F2;AJ	F2,F2,F3;AK	F2,F2,F4;AK	F3,F4,F3;FSQRTD	F3,F3;AK	F2,F3,F2;l	F2,E;C$4601133429810003967,H;r	H,E;AV	a2;C$4616189618054758400,H;CMN	E,H;Ad	a1;Aa	F1,F2;j	a0;l	·gcf64_fff0000000000000(SB),F1;R	a9;a0:Aj	F2,F2,F1;l	f,F3;Au	F3,F1,F2;R	aa;a1:Ag$31,E,H;C$2034237440,J;P	J,H;Ad	aa;C$4624424114038243328,H;CMN	E,H;AF	a3;l	f,F3;l	f,F4;R	a8;a2:C$9218868437227405311,H;r	H,E;AS	aa;a3:l$(1.0),F3;AK	F2,F3,F4;l	F4,E;Ag$32,E,H;C$614242,J;K	H,J,H;C$1129316351,J;P	J,H;AS	a6;C$1074790399,J;P	J,H;Af	a4;Aj	F4,F2,F2;AK	F2,F3,F2;R	a5;a4:AK	F1,F4,F3;Aj	F3,F2,F2;a5:Au	F4,F2,F2;R	a7;a6:l	f,F2;a7:y$20,H,$12,J;T$1023,J,J;u$4294967295,E,E;u$1048575,H,H;C$1072079006,F;K	H,F,H;BF	J,F3;D	H,H;AI	H<<32,E,E;l	·gcf64_3dea39ef35793c76(SB),F4;AJ	F3,F4,F4;AK	F4,F2,F4;l	E,F5;AK	F1,F5,F2;a8:l	·gcf64_4000000000000000(SB),F1;AK	F2,F1,F1;Au	F1,F2,F1;l$(0.5),F5;AJ	F2,F5,F5;AJ	F5,F2,F5;AJ	F1,F1,F6;AJ	F6,F6,F7;l	·gcf64_3fe62e42fee00000(SB),F8;AJ	F8,F3,F3;l	·gcf64_3fc39a09d078c69f(SB),F8;AJ	F7,F8,F8;l	·gcf64_3fcc71c51d8e78af(SB),F9;AK	F8,F9,F8;AJ	F7,F8,F8;l	·gcf64_3fd999999997fa04(SB),F9;AK	F8,F9,F8;AJ	F7,F8,F8;l	·gcf64_3fc2f112df3e5244(SB),F9;AJ	F7,F9,F9;l	·gcf64_3fc7466496cb03de(SB),Aw;AK	F9,Aw,F9;AJ	F7,F9,F9;l	·gcf64_3fd2492494229359(SB),Aw;AK	F9,Aw,F9;AJ	F7,F9,F7;l	·gcf64_3fe5555555555593(SB),F9;AK	F7,F9,F7;AJ	F6,F7,F6;AK	F6,F8,F6;AK	F6,F5,F6;AJ	F1,F6,F1;AK	F1,F4,F1;Aj	F5,F1,F1;AK	F1,F2,F1;AK	F3,F1,F1;a9:l	F1,F2;aa:l	F2,F0
l F0,r0+16(FP)
Y(X)
ab:P$1048,H;AS	ac;AK	F0,F0,F1;AJ	F0,F0,F2;l$(-1.0),F3;AK	F3,F2,F2;FSQRTD	F2,F2;AK	F2,F0,F2;Au	F2,F3,F2;AK	F1,F2,F0;C E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0
l F0,r0+16(FP)
Y(X)
ac:C E,8a;l F0,16a;O ·gcasmFwdFn37880(SB);l 24a,F0;l	·gcf64_3fe62e42fefa39ef(SB),F1;AK	F0,F1,F0
l F0,r0+16(FP)
Y(X)

TEXT ·Fn37862(SB),$16-24
I
C m+0(FP),E
l l0+8(FP),F0
l	F0,E;y$52,E,$11,H;u$9223372036854775807,E,J;l	J,F1;P$1021,H;AS	a0;P$991,H;Ad	ac;AK	F1,F1,F2;AJ	F2,F1,F3;l$(1.0),F4;Aj	F1,F4,F1;Au	F1,F3,F1;AK	F2,F1,F1;R	a1;a0:l$(1.0),F2;Aj	F1,F2,F3;Au	F3,F1,F3;AK	F3,F3,F1;l$(1.0),F4;a1:l	F1,H;C$4601133429810003967,J;r	J,H;AV	a4;C$4616189618054758400,J;CMN	H,J;Ad	a3;l$(-1.0),F2;Aa	F2,F1;j	a2;l	·gcf64_fff0000000000000(SB),F1;R	ab;a2:Aj	F1,F1,F2;l	f,F3;Au	F3,F2,F1;R	ab;a3:Ag$31,H,J;C$2034237440,F;P	F,J;Ad	ab;C$4624424114038243328,J;CMN	H,J;AF	a5;l	f,F2;l	f,F3;R	aa;a4:C$9218868437227405311,J;r	J,H;AS	ab;a5:AK	F4,F1,F2;l	F2,H;Ag$32,H,J;C$614242,F;K	F,J,J;C$1129316351,F;P	F,J;AS	a8;C$1074790399,F;P	F,J;Af	a6;Aj	F2,F1,F1;AK	F1,F4,F1;R	a7;a6:l$(-1.0),F3;AK	F2,F3,F4;Aj	F4,F1,F1;a7:Au	F2,F1,F1;R	a9;a8:l	f,F1;a9:y$20,J,$12,F;T$1023,F,F;u$4294967295,H,H;u$1048575,J,J;C$1072079006,G;K	J,G,J;BF	F,F2;D	J,J;AI	J<<32,H,H;l	·gcf64_3dea39ef35793c76(SB),F3;AJ	F2,F3,F3;AK	F3,F1,F3;l	H,F4;l$(-1.0),F5;AK	F4,F5,F1;aa:l	·gcf64_4000000000000000(SB),F4;AK	F1,F4,F4;Au	F4,F1,F4;l$(0.5),F5;AJ	F5,F1,F6;AJ	F6,F1,F6;AJ	F4,F4,F7;AJ	F7,F7,F8;l	·gcf64_3fe62e42fee00000(SB),F9;AJ	F9,F2,F2;l	·gcf64_3fc39a09d078c69f(SB),F9;AJ	F8,F9,F9;l	·gcf64_3fcc71c51d8e78af(SB),Aw;AK	F9,Aw,F9;AJ	F8,F9,F9;l	·gcf64_3fd999999997fa04(SB),Aw;AK	F9,Aw,F9;AJ	F8,F9,F9;l	·gcf64_3fc2f112df3e5244(SB),Aw;AJ	F8,Aw,Aw;l	·gcf64_3fc7466496cb03de(SB),F11;AK	Aw,F11,Aw;AJ	F8,Aw,Aw;l	·gcf64_3fd2492494229359(SB),F11;AK	Aw,F11,Aw;AJ	F8,Aw,F8;l	·gcf64_3fe5555555555593(SB),Aw;AK	F8,Aw,F8;AJ	F7,F8,F7;AK	F7,F9,F7;AK	F7,F6,F7;AJ	F4,F7,F4;AK	F4,F3,F3;Aj	F6,F3,F3;AK	F3,F1,F1;AK	F2,F1,F1;ab:l$(0.5),F2;AJ	F1,F2,F1;ac:AL$63,E,ad;l	F1,E;AU$-9223372036854775808,E,E;l	E,F1;ad:l	F1,F0
l F0,r0+16(FP)
Y(X)

TEXT ·Fn3796(SB),$16-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),E;K$4,H,J;D	J,J;A(E)(J),F;U	F,a0;D	H,H;A(E)(H),H;C	f,G;C	f,L;R	a1;a0:A	f,(E)(J)
Y(X)
a1:K	H,G,M;D	M,M;Z(E)(M),M;C	M,Q;T$9,Q,Q;P$23,Q;Af	a2;C$1,V;R	a3;a2:A	Q,Q;u$31,Q,Q;C$1,V;Ac	Q,V,Q;C$8388635,d;AY	d,Q;w	a3;K	H,L,Q;D	Q,Q;k	M,(E)(Q);A(E)(J),F;K$1,L,L;a3:K$1,G,G;P	G,F;AS	a1;A	L,(E)(J)
Y(X)

TEXT ·Fn37964(SB),$144-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),G;C	G,128a;A	80(E),L;A	L,76a;T$144,L,M;A	M,84a;A	M,80(E);T$2,L,Q;T$12,L,V;D	V,V;T$8,L,d;D	d,d;T$72,L,W;D	W,W;C	W,120a;T$112,L,W;D	W,W;C	W,112a;T$68,L,W;D	W,W;C	W,104a;T$12,L,W;A	W,92a;T$104,L,W;D	W,W;C	W,96a;T$1,L,L;A	L,88a;P$0,J;AD	NE,L;AB	NE,H,Q,Q;A	Q,80a;A	Q,(G)(V);T	L,J,L;A	L,(G)(d);C	M,H;C	f,J;C$128,F;C E,8a;S(H,J),16a;A F,24a;O Hp13(SB);A	80a,G;D	G,G;C	128a,L;k	f,(L)(G);C	120a,G;C$-1,M;A	M,(L)(G);C	112a,G;C$23809,M;A	M,(L)(G);C	104a,G;A	92a,M;A	M,(L)(G);C	96a,G;A	88a,M;A	M,(L)(G)
C	m+0(FP),E
A	84a,H
A	l2+16(FP),J
A	l3+20(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn38011(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;U	L,a0;C	f,E
A E,r0+24(FP)
Y(X)
a0:A	76a,H;A	H,80(G)
A E,r0+24(FP)
Y(X)

TEXT ·Fn37970(SB),$64-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A	80(E),M;A	96(E),Q;T	Q,M,Q;P$65536,Q;AO	a0;O Hp2(SB);R	ab;a0:T$32,M,M;A	M,80(E);U	F,a1
C	E,m+0(FP)
A	H,l0+8(FP)
A	G,l3+20(FP)
A	L,l4+24(FP)
R	a4;a1:C	f,H;a2:A	80(E),J;K$32,J,J;A	J,80(E);C	H,E
A E,r0+32(FP)
Y(X)
a3:C	F,E
A	l0+8(FP),H
C	V,G
A	l4+24(FP),L
C	M,F;a4:y$1,F,$31,M;t	56(E),(Q,V);A	L,d;AQ	M,J,G,W;r	V,d;AF	aa;K	d<<4,Q,Q;t(Q),(Q,z);C	Ty4(SB),V;r	V,Q;j	a9;A	F,44a;A	M,52a;A	J,48a;A	W,40a;C(z),F;C	W,J;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a8;AL$31,E,a5
A	l3+20(FP),V
D	52a,M;A	48a,J;R	a6;a5:U	E,a7;A	44a,G;D	G,L;An	L>>1,L;A	40a,Q
A	l3+20(FP),V
K	V,Q,J;K	G,L,M;a6:N	M,a3;C	F,E;R	a1;a7:C	F,E;A	40a,H;R	a2;a8:C	f,E
A E,r0+32(FP)
Y(X)
a9:C	Q,E;C	V,H;C	Ty2(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn37986(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,G;Z(F)(G),G;U	G,a0;K$1,H,H;R	a3;a0:C	f,E;a1:T$65,E,H;D	J,J;Z(F)(J),J;T$65,J,F;AI$32,E,G;AI$32,J,L;P$26,H;AB	LO,G,E,H;P$26,F;AB	LO,L,J,J;T	J,H,E
A E,r0+16(FP)
Y(X)
a2:K$1,H,H;a3:D	J,L;Z(F)(L),L;U	L,a6;P	L,G;w	a4;T$65,G,M;T$65,L,Q;AI$32,G,V;AI$32,L,d;P$26,M;AB	LO,V,G,M;P$26,Q;AB	LO,d,L,L;P	M,L;j	a5;a4:D	H,G;Z(F)(G),G;K$1,J,J;N	G,a2;C	f,E;R	a1;a5:C	G,E;R	a1;a6:C	G,E;R	a1

TEXT ·Fn3915(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,ab
C	E,m+0(FP)
C	32(E),F;K$44,H,G;D	G,G;A(F)(G),G;T$1,G,G;A	G,G;r$10,G;AS	a8;C$·Fn3915_jt68(SB),J;D G,AN;C(J)(AN<<3),AN;R(AN);AZ$0xD299E61B;AZ$0xF2AF4FFB;AZ$0xF2D4E39B;R a0;AZ$0xD28F22BB;AZ$0xF2A1D61B;AZ$0xF2C7CC9B;R a8;AZ$0xD2954D1B;AZ$0xF2A0903B;AZ$0xF2CD0C9B;R a1;AZ$0xD28C267B;AZ$0xF2A08F1B;AZ$0xF2DB0C9B;R a2;AZ$0xD2860D3B;AZ$0xF2A08E7B;AZ$0xF2CC8C9B;R a3;AZ$0xD29E999B;AZ$0xF2A08D3B;AZ$0xF2DB8C9B;R a4;AZ$0xD29A039B;AZ$0xF2A12CDB;AZ$0xF2D06C9B;R a5;AZ$0xD292C2BB;AZ$0xF2A12F5B;AZ$0xF2C16C9B;R a6;AZ$0xD280B95B;AZ$0xF2A1307B;AZ$0xF2C36C9B;R a7;a0:C E,8a;A H,16a;O ·gcasmFwdFn3936(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a1:C E,8a;A H,16a;O ·gcasmFwdFn3927(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a2:C E,8a;A H,16a;O ·gcasmFwdFn3923(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a3:C E,8a;A H,16a;O ·gcasmFwdFn3946(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a4:C E,8a;A H,16a;O ·gcasmFwdFn3927(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a5:C E,8a;A H,16a;O ·gcasmFwdFn3928(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a6:C E,8a;A H,16a;O ·gcasmFwdFn3930(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a7:C E,8a;A H,16a;O ·gcasmFwdFn3928(SB);A 24a,E
C	m+0(FP),J
A	40(J),J;N	J,a9
A E,r0+16(FP)
Y(X)
a8:K$16,H,G;D	G,G;A(F)(G),G;K$84,G,G;D	G,G;A(F)(G),F;C	H,J;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn3782(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,aa;a9:C	f,E
A E,r0+16(FP)
Y(X)
aa:
A E,r0+16(FP)
Y(X)
ab:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn4115(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;C	32(E),M;P$65536,L;AO	a0;O Hp2(SB);R	aa;a0:
C	E,m+0(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
T$32,G,G;A	G,80(E);P$198,J;Ad	a1;P$2,F;j	a2;C E,8a;A H,16a;O ·gcasmFwdFn4134(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),H;R	a6;a1:P$7,F;Af	a3;a2:C E,8a;A H,16a;O ·gcasmFwdFn3934(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;C	32(J),H;R	a6;a3:Ac$5,J,G;K	F<<2,G,G;C	·_consts+160(SB),L;K	G,L,G;D	G,G;A(M)(G),G;t	56(E),(L,M);r	M,G;AF	a9;K	G<<4,L,G;t(G),(G,z);C	Ty0(SB),L;r	L,G;j	a8;C(z),J;O(J)
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:C	f,E
A E,r0+24(FP)
Y(X)
a5:C	32(J),H;a6:U	E,a7;K$12,E,F;D	F,F
A	l2+16(FP),G
A	G,(H)(F);K$4,E,F;D	F,F
A	l1+12(FP),G
A	G,(H)(F);a7:A	80(J),H;K$32,H,H;A	H,80(J)
A E,r0+24(FP)
Y(X)
a8:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn4268(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;A	80(E),L;T$4,L,M;T$32,L,Q;A	Q,80(E);D	M,M;A	f,(G)(M);K$16,H,Q;D	Q,Q;A(G)(Q),V;K$8,V,d;D	d,d;A(G)(d),d;N	d,a0;C	f,V;R	a1;a0:D	V,V;A(G)(V),V;K	d<<2,V,V;T$4,V,V;D	V,V;A(G)(V),V;a1:
C	E,m+0(FP)
A	L,80a;C	Q,96a;K$40,H,d;D	d,d;Z(G)(d),d;P$1,d;j	aa;K$12,V,d;D	d,d;A(G)(d),d;P$2,d;j	ab;K$4,V,d;D	d,d;A(G)(d),d;T$178,d,d;P$11,d;AS	ab;A	d,d;u$31,d,d;C$1,W;Ac	d,W,d;C$2371,W;AY	W,d;w	ab
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	M,88a;T$20,L,F;T$24,L,G;A	G,84a;C$181,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn4325(SB);A 32a,E;A	E,68a
C	m+0(FP),E
A	l0+8(FP),H
C$178,J;A	84a,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn4325(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;A	68a,H;U	H,a4;U	E,a2;A	80a,M;T$20,M,Q;D	Q,Q;A(L)(Q),Q;T$24,M,V;D	V,V;A(L)(V),V;P	Q,V;AF	a5;R	a3;a2:A	80a,M;a3:K$92,H,Q;D	Q,Q;A(L)(Q),L;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	96a,Q;C	L,V;C	M,L;R	ad;a4:U	E,a8;A	80a,M;a5:K$28,E,Q;D	Q,Q;A(L)(Q),Q;U	Q,a6;C	88a,Q;C$1,d;A	d,(L)(Q)
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	96a,Q;C	E,V;C	L,G
C	m+0(FP),E
C	M,L;R	aa;a6:T$24,M,Q;D	Q,Q;A(L)(Q),Q;T$1,Q,Q;C	96a,V;A(L)(V),d;K$8,d,W;D	W,W;A(L)(W),W;P	Q,W;AS	a7;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	V,Q;C	f,V;C	L,G;C	M,L;R	aa;a7:D	d,d;A(L)(d),d;K	Q<<2,d,Q;D	Q,Q;A(L)(Q),Q;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	Q,V;C	L,G;C	M,L;C	96a,Q;R	aa;a8:C	96a,M;A(L)(M),Q;K$8,Q,V;D	V,V;A(L)(V),V;N	V,a9;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	M,Q;C	f,V;C	L,G;A	80a,L;R	aa;a9:D	Q,Q;A(L)(Q),Q;D	Q,Q;A(L)(Q),V;C	G,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C	M,Q;C	L,G;A	80a,L;aa:U	V,ac;ab:K$4,V,M;D	M,M;A(G)(M),M;P$181,M;j	ad;K$12,V,M;D	M,M;A(G)(M),M;P$2,M;j	ad;K$92,V,M;D	M,M;A(G)(M),G;C	G,V;R	ad;ac:C	f,V;ad:T$16,L,G;A	G,80(E);N	V,ae;C	f,H;R	aq;ae:A	V,72a;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn4269(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,ao;N	E,af;C	G,E;A	80a,L;C	f,H;R	aq;af:C	32(G),F;A	80a,L;T$4,L,M;D	M,M;A(F)(M),M;P$1,M;j	aj;A	72a,M;K$24,M,Q;D	Q,Q;A(F)(Q),V;U	V,ag;K$20,V,d;D	d,d;A	E,(F)(d);K$28,M,d;D	d,d;A(F)(d),d;R	ai;ag:K$28,M,d;D	d,d;A(F)(d),d;N	d,ah;C	f,d;R	ai;ah:K$32,d,W;D	W,W;A	E,(F)(W);ai:K$24,E,W;D	W,W;A	V,(F)(W);K$20,E,V;D	V,V;A	M,(F)(V);K$28,E,M;D	M,M;A	d,(F)(M);A	E,(F)(Q);R	am;aj:A	72a,M;K$36,M,Q;D	Q,Q;A(F)(Q),V;U	V,ak;K$20,V,d;D	d,d;A	E,(F)(d);R	al;ak:K$32,M,d;D	d,d;A	E,(F)(d);al:K$24,E,d;D	d,d;A	V,(F)(d);K$20,E,V;D	V,V;A	f,(F)(V);K$28,E,V;D	V,V;A	M,(F)(V);A	E,(F)(Q);am:A	E,76a;C	96a,L;A(F)(L),H;C	E,J;C	G,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn3749(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,ao;N	E,an;C	F,E;A	80a,L;A	76a,H;R	aq;an:C	F,E;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn4117(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,ap;ao:C	f,E
A E,r0+24(FP)
Y(X)
ap:A	80a,L;C	E,H;C	J,E;aq:A	L,80(E);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn4364(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
k(E),AN;T	H,J,J;P$2,J;AF	a0;C	f,H;R	a5;a0:C	32(E),F;D	H,G;Z(F)(G),G;C$223,L;u	L,G,G;T$65,G,G;u$255,G,G;P$25,G;Af	a1;C	f,H;R	a5;a1:K$1,H,G;D	G,G;Z(F)(G),G;P$124,G;AD	NE,L;P$58,G;AD	NE,G;AY	G,L;w	a2;C	f,H;R	a5;a2:P$2,J;j	a3;C$1,H;R	a5;a3:K$2,H,H;D	H,H;Z(F)(H),H;T$35,H,H;u$255,H,J;P$57,J;Af	a4;C	f,H;R	a5;a4:D	H,H;C$144115188344295425,J;Ag	H,J,H;a5:u$1,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn4366(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),L;D	H,M;A(L)(M),Q;U	Q,a5
C	E,m+0(FP)
D	J,V;C	V,80a;A(L)(V),d;U	d,a2;K$4,H,G;D	G,G;A(L)(G),G;K$4,J,W;D	W,W;A(L)(W),L;P	G,L;Ad	a1;AH$1,G;w	a0;K$1,G,F;C	d,H;C	Q,J;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);a0:C	f,E
A E,r0+24(FP)
Y(X)
a1:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	M,72a;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn3790(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C	32(E),L;C	72a,M;A(L)(M),Q
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
a2:K$4,H,M;D	M,M;A(L)(M),G;C	J,H;C	F,J;C	Q,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn3789(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;U	M,a4;a3:C	f,E
A E,r0+24(FP)
Y(X)
a4:C	32(L),H;C	80a,J;A(H)(J),H;P$0,H;C$2,H;AB	EQ,H,f,E
A E,r0+24(FP)
Y(X)
a5:C(L)(M),H;D	J,J;C	H,(L)(J);C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn4485(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),V;A	80(E),d;T$16,d,W;A	W,80(E);C	·_consts+168(SB),W;A(V)(W),W;U	F,a0;C	F,L;R	a1;a0:C	F,L;C	W,F;a1:C	·_consts+176(SB),W;A(V)(W),W;P$0,L;AB	NE,G,W,L;P$1,L;j	a2;D	F,W;A(V)(W),W;C$23254548,c;P	c,W;j	a2;C	f,H;R	a3;a2:
C	E,m+0(FP)
A	d,100a;T$4,d,W;D	W,W;A	H,(V)(W);T$8,d,W;D	W,W;A	J,(V)(W);T$4,d,H;T$8,d,J;C	F,G;C	f,M;C	f,Q;C$1,F;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn4434(SB);A 48a,E
C	m+0(FP),V
A	40(V),d;N	d,a4;A	100a,d;C	E,H;C	V,E;a3:A	d,80(E);C	H,E
A E,r0+24(FP)
Y(X)
a4:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn4503(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),Q;K$12,M,M;D	M,M;C	M,80a;A(Q)(M),G;C	J,F;C	H,J;C	L,H;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn36128(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),M;C	80a,Q;A(M)(Q),Q;K$8,Q,V;D	V,V;A(M)(V),V;K	E<<2,V,V;D	V,V;A(M)(V),V;AL$31,V,a0
A	l5+28(FP),d
R	a2;a0:K$12,Q,Q;D	Q,Q;A(M)(Q),Q;K	E<<2,Q,Q;D	Q,Q;A(M)(Q),Q;P	V,Q;AV	a1
A	l5+28(FP),d
R	a2;a1:
A	l5+28(FP),d
K$8,d,W;D	W,W;A(M)(W),W;P	Q,W;AF	a3;a2:D	d,Q;A(M)(Q),H
A	l1+12(FP),M
A	l0+8(FP),J
T	J,M,F;C	L,E;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11552(SB)
C	m+0(FP),L
A	40(L),L;N	L,a4;C	f,E
A E,r0+32(FP)
Y(X)
a3:D	d,W;A(M)(W),H;K$4,d,d;D	d,d;A(M)(d),M
A	l1+12(FP),d
A	l0+8(FP),J
T	J,d,F;K	V,M,G;T	V,Q,M;C	L,E;C	M,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11556(SB)
C	m+0(FP),M
A	40(M),M;U	M,a5;a4:C	f,E
A E,r0+32(FP)
Y(X)
a5:C	f,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn4713(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
T$33,H,J;P$29,J;AV	a0;P$5,J;Af	a2;P$42,H;w	a2;P$26,J;AO	a2;R	a3;a0:P$58,J;AV	a1;P$64,H;w	a2;P$91,H;w	a2;R	a3;a1:T$93,H,J;P$3,J;Af	a2;T$123,H,H;P$2,H;AS	a3;a2:C$1,E;R	a4;a3:C	f,E;a4:
A E,r0+16(FP)
Y(X)

TEXT ·Fn4723(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
T$65,H,J;u$255,J,F;P$26,F;Ad	a1;T$97,H,J;u$255,J,J;P$25,J;Af	a3;T$48,H,J;u$255,J,J;P$9,J;Af	a2;T$43,H,H;u$255,H,J;P$2,J;Af	a0;C$255,J;R	a1;a0:BA$3,H,$5,H;u$31,H,H;C$16531262,F;Ag	H,F,J;a1:u$255,J,E
A E,r0+16(FP)
Y(X)
a2:K$4,H,H;u$255,H,E
A E,r0+16(FP)
Y(X)
a3:T$71,H,H;u$255,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn4822(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,M;A	M,80(E);K$28,H,M;D	M,M;A(G)(M),M;N	M,a1;K$16,H,M;D	M,M;A(G)(M),M;T$16,M,M;D	M,M;A(G)(M),Q;N	Q,a0;C	f,H;C$9058008,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a0:
A	J,l1+12(FP)
C	M,80a;T$4,L,H;D	H,H;C$3555,J;A	J,(G)(H);C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),G
A	l1+12(FP),F
K$8,F,L;D	L,L;C$775,M;A	M,(G)(L);D	F,L;A	E,(G)(L);C	80a,L;A(G)(L),G;A	76a,L;T$4,L,J;C	H,E;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn36492(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;R	a2;a1:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a3;C	H,G;a2:A	76a,E;A	E,80(G)
Y(X)
a3:
Y(X)

TEXT ·Fn4881(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),J;A	80(E),F;A	F,68a;T$16,F,G;A	G,72a;A	G,80(E);D	G,G;C	G,80a;C	f,(J)(G);T$4,F,H;A	H,76a;C E,8a;A H,16a;O ·gcasmFwdFn4889(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),G;A	68a,L;T$4,L,L;D	L,L;A(G)(L),F;A	72a,H
A	l2+16(FP),J
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn4891(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;A	76a,H;C E,8a;A H,16a;O ·gcasmFwdFn4890(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),F;C	80a,G;A(F)(G),L;N	L,a0;C	f,H;R	a3;a0:K$16,L,M;D	M,M;A(F)(M),M;K	M,L,L;K$20,L,L;D	L,L;k	f,(F)(L);A(F)(G),G;K$16,G,L;D	L,L;A(F)(L),J;K$20,G,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn11472(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:C	32(F),H
A	l0+8(FP),J
D	J,J;A	E,(H)(J);C	80a,J;A(H)(J),J;K$16,J,J;D	J,J;A(H)(J),J
A	l1+12(FP),G
D	G,G;A	J,(H)(G);C	F,E;C$1,H;a3:A	68a,J;A	J,80(E);C	H,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn5159(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A	80(E),L;T$32,L,M;C	32(E),Q;A	M,80(E);K$20,J,V;R	a1;a0:C	d,V;a1:K$1,V,d;D	V,W;k(Q)(W),W;u$255,W,c;P$32,c;j	a2;C	d,V;R	a1;a2:T$14,W,g;AH$6,g;AS	a0;P$43,c;j	a3;C$1,H;R	a4;a3:P$45,c;j	a5;C	f,H;a4:D	d,c;k(Q)(c),W;R	a6;a5:C	V,d;C$1,H;a6:T$48,W,V;P$9,V;AS	a7;K$1,d,d;C	f,J;R	ae;a7:C	f,J;a8:
C	E,m+0(FP)
A	L,68a;C	f,V;T	J,V,d;P$0,H;AB	NE,d,J,d;P$199,d;AR	aa;C$1000001,M;P	M,d;AF	a9;K	F,G,H;D	H,H;A	d,J;C	J,(Q)(H);R	ab;a9:T$16,L,G;D	G,G;C$1000000,M;A	M,(Q)(G);T$16,L,F;C$2,H;C$9819663,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn5134(SB)
C	m+0(FP),G
A	40(G),L;N	L,ac;C	G,E;A	68a,L;C$-1,V;R	ab;aa:D	M,G;C$200,L;A	L,(Q)(G);C$2,H;C$9819723,J;C	M,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn5134(SB)
C	m+0(FP),G
A	40(G),L;N	L,ac;C	G,E;A	68a,L;C$-1,V;ab:A	L,80(E);C	V,E
A E,r0+32(FP)
Y(X)
ac:C	f,E
A E,r0+32(FP)
Y(X)
ad:K$1,d,d;C	V,J;C	W,V;ae:K	J,J,W;K	W<<2,W,W;T	V,W,V;D	d,W;k(Q)(W),W;T$48,W,W;P$10,W;Ad	ad;C	V,J;R	a8

TEXT ·Fn5333(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,H;D	H,H;A(F)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
Y(X)
a0:
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),G
A	l1+12(FP),L
K$8,L,M;D	M,M;C$775,Q;A	Q,(G)(M);D	L,M;A	E,(G)(M);C	·_consts+184(SB),M;A(G)(M),M;U	M,a2;C	·_consts+192(SB),Q;A(G)(Q),Q;Ac$5,M,M;R	a4;a1:
Y(X)
a2:
Y(X)
a3:T$32,M,M;K$32,Q,Q;a4:K$8,Q,V;D	V,V;Z(G)(V),V;U	V,a5;A	Q,68a;A	M,64a;D	Q,M;A(G)(M),M;D	M,Q;A(G)(Q),J;K$4,M,M;D	M,M;A(G)(M),F;C	H,E;C	L,H;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1;C	32(E),G;C	E,H
A	l1+12(FP),L
A	64a,M;A	68a,Q;a5:P$32,M;j	a3;R	a2

TEXT ·Fn5409(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),F;D	H,G;A(F)(G),G;A	G,76a;K$16,G,G;D	G,G;A(F)(G),F;K$48,F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn13252(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a3;C	32(F),G;A	76a,L;T$32,L,M;D	M,M;A(G)(M),Q;U	Q,a1;K$56,Q,Q;D	Q,Q;A(G)(Q),Q;N	Q,a0;C	M,80a;T$28,L,L;D	L,L;A(G)(L),G;T$8,G,H;C	F,E;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn5364(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;U	E,a1;C	32(F),G;C	80a,L;A(G)(L),L;K$56,L,L;D	L,L;A(G)(L),G;U	G,a1;C	G,Q;a0:C	F,E;C	Q,H
A	l1+12(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn13252(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;N	E,a3;a1:C	F,E
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13579(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a3;a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:
A E,r0+24(FP)
Y(X)

TEXT ·Fn5489(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),M;N	M,a4;K$16,H,M;D	M,M;A(G)(M),M;T$8,M,Q;D	Q,Q;A(G)(Q),Q;K$60,Q,V;D	V,V;A(G)(V),V;U	V,a3;K$4,Q,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;N	H,a0;C	f,H;R	a2;a0:K$256,H,F;D	F,F;A(G)(F),F;U	F,a1;C	f,H;R	a2;a1:K$728,H,H;D	H,H;A(G)(H),H;a2:K$8,J,F;D	F,F;C$4,M;A	M,(G)(F);D	J,J;A	H,H;C	H,(G)(J);R	a5;a3:K$16,M,L;D	L,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),L;D	F,M;K$20,L,L;A	L,(G)(M);C	f,H;C$9022203,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a6;C	G,E;A	68a,L;R	a5;a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a6;C	H,E;A	68a,L;a5:A	L,80(E)
Y(X)
a6:
Y(X)

TEXT ·Fn5539(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;K$4,H,F;D	F,F;A(J)(F),J;U	J,a8
C	E,m+0(FP)
A	H,l0+8(FP)
C	F,64a;A	J,52a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn5540(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),J;A	52a,H;D	H,F;A(J)(F),G;U	G,a0;C	F,56a;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn23087(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),J;C	56a,F;A	f,(J)(F);A	52a,H;a0:K$16,H,F;D	F,F;A(J)(F),G;U	G,a3;C	F,56a
A	l0+8(FP),L
K$16,L,M;D	M,M;Z(J)(M),J;AL$0,J,a1;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;R	a2;a1:C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a5;C	32(E),J;a2:C	56a,F;A	f,(J)(F);A	52a,H;a3:
A	l0+8(FP),F
K$16,F,F;D	F,F;Z(J)(F),J;AL$0,J,a4;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;R	a7;a4:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;U	F,a6;a5:
Y(X)
a6:C	32(J),J;a7:C	64a,E;A	f,(J)(E);a8:
Y(X)

TEXT ·Fn5749(SB),$128-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,108a;T$32,L,F;A	F,80(E);T$17,L,M;D	M,M;C	M,112a;C$1,Q;k	Q,(G)(M);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,Q;A	Q,(G)(M);T$28,L,M;D	M,M;T$12,L,Q;A	Q,(G)(M);T$24,L,M;D	M,M;T$17,L,L;A	L,(G)(M);C$9136247,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;AH$1,E;w	a2;C	32(G),V;A	108a,d;T$4,d,W;D	W,W;A(V)(W),H;T$12,d,W;D	W,W;A(V)(W),J;C	112a,W;Z(V)(W),L;T$8,d,F;T$16,d,V;C	G,E;C	V,G;C$2,M;C$1,Q;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn5841(SB);A 48a,E
C	m+0(FP),V
A	40(V),d;U	d,a1;a0:
Y(X)
a1:C	32(V),H
A	l1+12(FP),J
K$8,J,J;D	J,J;P$0,E;C$2,E;C$3,F;AB	NE,E,F,E;A	E,(H)(J);C	V,G;a2:A	108a,E;A	E,80(G)
Y(X)

TEXT ·Fn5751(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,H;D	H,H;A(F)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
Y(X)
a0:
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),G
A	l1+12(FP),L
K$8,L,M;D	M,M;C$775,Q;A	Q,(G)(M);D	L,M;A	E,(G)(M);C	H,E;C	L,H;C$9385462,J;C$3,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9425641,J;C$5,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9380586,J;C$7,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9409776,J;C$7,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9256246,J;C$7,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9377628,J;C$14,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),E
A	40(E),G;N	G,a1
A	l1+12(FP),H
C$9409421,J;C$14,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn11572(SB)
C	m+0(FP),G
A	40(G),G;U	G,a2;a1:
Y(X)
a2:
Y(X)

TEXT ·Fn6050(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$24,H,G;D	G,G;C	G,72a;A(F)(G),G;K$16,H,L;D	L,L;A(F)(L),F;An	F,F;y$30,F,$1,F;T	F,G,F;Ac$4,F,F;K$56,F,J;C$1,H;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;A	E,68a;C	32(F),G;D	E,L;A	f,(G)(L);K$8,E,H;A	H,64a;C	F,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C	32(E),G;C	G,80a;A	68a,L;K$32,L,M;D	M,M;A	f,(G)(M);C	72a,M;A(G)(M),M;U	M,a4
A	l0+8(FP),Q
K$19,Q,V;D	V,V;Z(G)(V),V;AL$1,V,a0;K$216,Q,V;D	V,V;A(G)(V),V;N	V,a1;a0:K$32,Q,V;R	a2;a1:C	·_consts+152(SB),d;A(G)(d),d;K	V,d,d;D	d,d;A(G)(d),V;a2:D	V,V;A(G)(V),V;D	Q,Q;Z(G)(Q),Q;K$40,L,d;K	M<<4,V,W;P$1,Q;j	ab;u$3,M,Q;N	Q,a9;R	a5;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C$27996204,H;C$23768808,J;C$104,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	·_consts+200(SB),G;C$4574,L;C	80a,M;A	L,(M)(G);C	·_consts+208(SB),G;C$8,L;A	L,(M)(G);A	68a,G;K$28,G,G;D	G,G;C$27996204,L;A	L,(M)(G);C	·_consts+216(SB),G;A	f,(M)(G);A	64a,E
A E,r0+16(FP)
Y(X)
a5:T$1,M,M;u$268435455,M,M;P$3,M;AF	a7;R	a4;a6:K$64,d,d;C	M,V;a7:K$8,V,M;D	M,M;C(G)(M),M;K$8,d,Q;D	Q,Q;C	M,(G)(Q);D	V,M;C(G)(M),M;D	d,Q;C	M,(G)(Q);K$24,V,M;D	M,M;C(G)(M),M;K$24,d,Q;D	Q,Q;C	M,(G)(Q);K$16,V,M;D	M,M;C(G)(M),M;K$16,d,Q;D	Q,Q;C	M,(G)(Q);K$40,V,M;D	M,M;C(G)(M),M;K$40,d,Q;D	Q,Q;C	M,(G)(Q);K$32,V,M;D	M,M;C(G)(M),M;K$32,d,Q;D	Q,Q;C	M,(G)(Q);K$48,V,M;D	M,M;C(G)(M),M;K$48,d,Q;D	Q,Q;C	M,(G)(Q);K$56,V,M;D	M,M;C(G)(M),M;K$56,d,Q;D	Q,Q;C	M,(G)(Q);K$64,V,M;P	M,W;j	a6;R	a4;a8:T$1,Q,Q;a9:K$8,V,c;D	c,c;C(G)(c),c;K$8,d,g;D	g,g;C	c,(G)(g);D	V,c;C(G)(c),c;D	d,g;C	c,(G)(g);K$16,d,d;K$16,V,V;P$1,Q;j	a8;R	a5;aa:K$16,d,d;C	M,V;ab:K$4,V,M;D	M,M;A(G)(M),M;D	V,Q;A(G)(Q),Q;K$8,V,c;D	c,c;A(G)(c),c;K$8,d,g;D	g,g;A	c,(G)(g);K$4,d,g;D	g,g;A	M,(G)(g);D	d,M;A	Q,(G)(M);AY$65280,c;w	ac;D	Q,M;A(G)(M),Q;K$1,Q,Q;A	Q,(G)(M);ac:K$12,V,M;D	M,M;A(G)(M),M;K$12,d,Q;D	Q,Q;A	M,(G)(Q);K$16,V,M;P	M,W;j	aa;R	a4

TEXT ·Fn641(SB),$48-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;C	32(E),L;P$65536,G;AO	a0;O Hp2(SB);R	a9;a0:T$32,F,F;A	F,80(E);U	H,a3
C	E,m+0(FP)
K$74,H,F;D	F,F;Z(L)(F),F;AL$2,F,a1;K$12,H,F;D	F,F;A(L)(F),F;K$1088,F,G;D	G,G;A(L)(G),M;U	M,a1;T$1,M,Q;A	Q,(L)(G);P$1,M;j	a1;K$8,H,G;D	G,G;K$4,H,M;D	M,M;A(L)(M),M;t	56(E),(Q,V);A(L)(G),J;r	V,M;AF	a8;K	M<<4,Q,G;t(G),(G,z);C	Ty12(SB),L;r	L,G;j	a7
A	H,l0+8(FP)
C(z),G;C	F,H;O(G)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),L
A	l0+8(FP),H
a1:K$8,H,F;D	F,F;K$4,H,G;D	G,G;A(L)(G),G;t	56(E),(M,Q);A(L)(F),J;r	Q,G;AF	a6;K	G<<4,M,F;t(F),(F,z);C	Ty12(SB),G;r	G,F;j	a5;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a4;a2:
Y(X)
a3:C	E,F;a4:A	80(F),E;K$32,E,E;A	E,80(F)
Y(X)
a5:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	G,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn6462(SB),$112-44
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),V
C	32(E),G;A	80(E),L;A	L,96a;T$32,L,M;A	M,100a;A	M,80(E);K$28,H,M;D	M,M;A(G)(M),H;T$16,L,M;D	M,M;T$4,L,Q;A	Q,(G)(M);T$16,L,F;C$9223099,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;j	a0;C$-1,E;R	a3;a0:C	G,E
A	l3+20(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn37997(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;A	100a,M;D	M,G
A	l3+20(FP),L
A	L,(F)(G);A	96a,G;T$28,G,L;D	L,L;A	E,(F)(L);T$4,G,L;D	L,L;A(F)(L),L;T$24,G,G;D	G,G;A	L,(F)(G);C	J,E
A	l2+16(FP),H
A	l6+32(FP),J
A	l4+24(FP),F
C$9263237,G;C$9198487,L;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn6514(SB);A 40a,E
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+40(FP)
Y(X)
a2:C	32(J),H
A	l5+28(FP),F
D	F,F;A	E,(H)(F);C	J,G;C	f,E;a3:A	96a,H;A	H,80(G)
A E,r0+40(FP)
Y(X)

TEXT ·Fn6516(SB),$112-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
C	32(E),G;K$136,H,L;D	L,L;A(G)(L),M;U	M,a3
C	E,m+0(FP)
A	J,l1+12(FP)
C	L,88a;D	F,F;C	F,80a;A(G)(F),F;K$16,M,L;D	L,L;A(G)(L),G;K	G,F,F;A	F,68a;K$1,F,H;C$1,J;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;A	E,76a;C	32(F),G;C	G,96a;C	88a,L;A(G)(L),L;K$16,L,M;D	M,M;A(G)(M),M;U	M,a0;A	M,72a;K$20,L,J;C	E,H;C	F,E;C	M,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	76a,E
C	m+0(FP),F
C	96a,G;A	72a,M;a0:C	80a,L;A(G)(L),Q;U	Q,a1
A	l1+12(FP),L
D	L,L;A(G)(L),J;K	M,E,H;C	F,E;C	Q,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	76a,E;C	96a,G;C	80a,L;a1:A	68a,H;A	H,(G)(L)
A	l1+12(FP),H
D	H,H;A	E,(G)(H);C$1,E
A E,r0+24(FP)
Y(X)
a2:C	f,E
A E,r0+24(FP)
Y(X)
a3:C	f,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn6536(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A	80(E),G;A	G,68a;T$32,G,L;A	L,80(E);T$4,G,J;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn6501(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G;N	E,a0
A	l1+12(FP),H
K$8,H,H;D	H,H;C$2,J;A	J,(G)(H);C	F,E;A	68a,H;C$-1,J;R	a4;a0:A	E,72a;A	68a,L;T$16,L,M;D	M,M;C	M,80a;A	f,(G)(M);T$24,L,J;A	J,76a;C	E,H;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn6537(SB)
C	m+0(FP),E
A	40(E),F;N	F,a2;A	72a,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a2;C	32(E),F
A	l2+16(FP),G
K$148,G,G;D	G,G;AC(F)(G),G;N	G,a1;C	80a,H;A(F)(H),H
A	l1+12(FP),J
K$8,J,G;D	G,G;A	H,(F)(G);A	68a,H;T$24,H,G;D	G,G;C(F)(G),G;D	J,J;C	G,(F)(J);C	f,J;R	a4;a1:
A	l3+20(FP),G
D	G,G;A(F)(G),H;A	76a,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn13302(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a3;a2:C	f,E
A E,r0+32(FP)
Y(X)
a3:C	F,E;A	68a,H;C	f,J;a4:A	H,80(E);C	J,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn6548(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A	80(E),G;A	G,64a;T$16,G,L;A	L,80(E);T$4,G,J;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn6501(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;N	E,a0;C	f,E;R	a1;a0:D	E,J;Z(G)(J),J;k	J,63a;C	E,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;Z	63a,F;C	32(E),G;P$43,F;AD	EQ,F;C	F,E
C	m+0(FP),F
a1:
A	l2+16(FP),L
K$148,L,M;D	M,M;AC(G)(M),M;N	M,a2
A	l1+12(FP),H
K$8,H,H;D	H,H;P$0,E;C$3,J;C$2,M;AB	NE,J,M,J;A	J,(G)(H);R	a5;a2:A	E,68a
A	l3+20(FP),H
C	E,J;C	F,E;C E,8a;S(H,J),16a;O ·gcasmFwdFn11567(SB)
C	m+0(FP),F
A	40(F),G;U	G,a4;a3:C	f,E
A E,r0+32(FP)
Y(X)
a4:C	32(F),G;A	68a,E
A	l2+16(FP),L
a5:U	E,a6;K$128,L,H;D	H,H
A	l4+24(FP),J
D	J,J;C	J,(G)(H);C	f,E;R	a7;a6:C$-1,E;a7:A	64a,H;A	H,80(F)
A E,r0+32(FP)
Y(X)

TEXT ·Fn6632(SB),$96-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),F;K$24,H,G;D	G,G;C	G,72a;A(F)(G),G;K$16,H,L;D	L,L;A(F)(L),F;An	F,F;y$30,F,$1,F;T	F,G,F;Ac$4,F,F;K$56,F,J;C$1,H;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a3;A	E,68a;C	32(F),G;D	E,L;A	f,(G)(L);K$8,E,H;A	H,64a;C	F,E
A	l0+8(FP),J
C E,8a;S(H,J),16a;O ·gcasmFwdFn13598(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C	32(E),G;C	G,80a;A	68a,L;K$32,L,M;D	M,M;A	f,(G)(M);C	72a,M;A(G)(M),M;U	M,a4
A	l0+8(FP),Q
K$19,Q,V;D	V,V;Z(G)(V),V;AL$1,V,a0;K$216,Q,V;D	V,V;A(G)(V),V;N	V,a1;a0:K$32,Q,V;R	a2;a1:C	·_consts+152(SB),d;A(G)(d),d;K	V,d,d;D	d,d;A(G)(d),V;a2:D	V,V;A(G)(V),V;D	Q,Q;Z(G)(Q),Q;K$40,L,d;K	M<<4,V,W;P$1,Q;j	ab;u$3,M,Q;N	Q,a9;R	a5;a3:C	f,E
A E,r0+16(FP)
Y(X)
a4:C$27996332,H;C$23768808,J;C$104,F;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);C	·_consts+224(SB),G;C$4940,L;C	80a,M;A	L,(M)(G);C	·_consts+232(SB),G;C$8,L;A	L,(M)(G);A	68a,G;K$28,G,G;D	G,G;C$27996332,L;A	L,(M)(G);C	·_consts+240(SB),G;A	f,(M)(G);A	64a,E
A E,r0+16(FP)
Y(X)
a5:T$1,M,M;u$268435455,M,M;P$3,M;AF	a7;R	a4;a6:K$64,d,d;C	M,V;a7:K$8,V,M;D	M,M;C(G)(M),M;K$8,d,Q;D	Q,Q;C	M,(G)(Q);D	V,M;C(G)(M),M;D	d,Q;C	M,(G)(Q);K$24,V,M;D	M,M;C(G)(M),M;K$24,d,Q;D	Q,Q;C	M,(G)(Q);K$16,V,M;D	M,M;C(G)(M),M;K$16,d,Q;D	Q,Q;C	M,(G)(Q);K$40,V,M;D	M,M;C(G)(M),M;K$40,d,Q;D	Q,Q;C	M,(G)(Q);K$32,V,M;D	M,M;C(G)(M),M;K$32,d,Q;D	Q,Q;C	M,(G)(Q);K$48,V,M;D	M,M;C(G)(M),M;K$48,d,Q;D	Q,Q;C	M,(G)(Q);K$56,V,M;D	M,M;C(G)(M),M;K$56,d,Q;D	Q,Q;C	M,(G)(Q);K$64,V,M;P	M,W;j	a6;R	a4;a8:T$1,Q,Q;a9:K$8,V,c;D	c,c;C(G)(c),c;K$8,d,g;D	g,g;C	c,(G)(g);D	V,c;C(G)(c),c;D	d,g;C	c,(G)(g);K$16,d,d;K$16,V,V;P$1,Q;j	a8;R	a5;aa:K$16,d,d;C	M,V;ab:K$4,V,M;D	M,M;A(G)(M),M;D	V,Q;A(G)(Q),Q;K$8,V,c;D	c,c;A(G)(c),c;K$8,d,g;D	g,g;A	c,(G)(g);K$4,d,g;D	g,g;A	M,(G)(g);D	d,M;A	Q,(G)(M);AY$65280,c;w	ac;D	Q,M;A(G)(M),Q;K$1,Q,Q;A	Q,(G)(M);ac:K$12,V,M;D	M,M;A(G)(M),M;K$12,d,Q;D	Q,Q;A	M,(G)(Q);K$16,V,M;P	M,W;j	aa;R	a4

TEXT ·Fn6674(SB),$16-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;D	H,G;A(F)(G),G;P$0,G;AR	a0;K$4,H,L;D	L,L;A(F)(L),L;C	f,E;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:T$1,G,G;K$4,L,L;T$16,E,E;a2:D	L,M;A(F)(M),M;P	M,J;w	a9;K$16,J,Q;D	Q,Q;A(F)(Q),Q;K$16,M,V;D	V,V;A(F)(V),V;P	Q,V;j	a8;N	Q,a3;C	f,M;R	a7;a3:K$20,J,V;K$20,M,M;R	a5;a4:T$1,Q,Q;K$1,V,V;K$1,M,M;a5:D	V,d;Z(F)(d),d;D	M,W;Z(F)(W),W;P	d,W;j	a6;P$1,Q;j	a4;C	f,M;R	a7;a6:T	W,d,M;a7:U	M,a9;a8:P$1,G;j	a1;R	a0;a9:K$8,H,H;D	H,H;A(F)(H),H;T	E,H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn6699(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;K$20,J,M;D	M,M;D	F,Q;K$8,J,V;D	V,V;A(L)(M),M;A(L)(Q),Q;A(L)(V),V;AL$2,V,a1;P	M,Q;AF	a0;K$16,J,d;D	d,d;A(L)(d),d;K	Q<<4,d,d;K$8,d,d;R	b8;a0:C	f,J;R	a3;a1:P	M,Q;AF	a2;K$16,J,d;D	d,d;A(L)(d),d;K	Q<<5,d,d;K$8,d,d;R	b3;a2:C	f,J;a3:
C	E,m+0(FP)
U	J,a6
A	G,l3+20(FP)
K$8,J,M;D	M,M;Z(L)(M),M;P$6,M;w	a4
A	H,l0+8(FP)
A	J,68a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13646(SB)
C	m+0(FP),E
A	40(E),J;N	J,a7;C	32(E),L
A	l0+8(FP),H
A	68a,J
A	l3+20(FP),G
a4:K$24,G,M;D	M,M;C	M,80a;D	J,Q;A(L)(Q),V;K$20,V,V;A	V,(L)(M);A(L)(Q),M;K$16,M,M;D	M,M;A(L)(M),M;K$28,G,Q;D	Q,Q;C	Q,72a;A	M,(L)(Q);D	H,M;A(L)(M),H;K$24,G,J;K$28,G,F;C E,8a;S(H,J),16a;A F,24a;O ·Fn6516(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a7;C	32(G),H
A	l3+20(FP),J
K$32,J,F;D	F,F;A	E,(H)(F);C	72a,F;A(H)(F),F;C	80a,G;A(H)(G),G;P$0,F;AV	a5;C	f,E;R	ab;a5:C	f,E;R	aa;a6:C	·_consts+256(SB),G;A(L)(G),H;C$8648449,J;C	f,F;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a8;a7:C	f,E
A E,r0+24(FP)
Y(X)
a8:C$-1,E
A E,r0+24(FP)
Y(X)
a9:C	L,E;aa:K	G,E,L;D	L,L;Z(H)(L),L;P$123,L;w	ab;K$1,E,L;P	L,F;j	a9;P$0,F;R	ac;ab:P	F,E;j	af;P$0,F;ac:AR	ae;P$1,F;w	ad;u$2147483646,F,L;C	f,E;R	b0;ad:C	f,E;R	ay;ae:C	f,E;R	ap;af:K$1,E,L;P	L,F;AV	ag;P$0,F;R	am;ag:C	f,L;ah:K	G,E,M;K	M,L,Q;K$1,Q,Q;D	Q,Q;Z(H)(Q),Q;P$125,Q;w	ai;K$1,L,L;An	E,M;K	M,F,M;P	M,L;j	ah;P$0,F;R	am;ai:An	E,Q;K	Q,F,Q;P	Q,L;j	aj;P$0,F;R	am;aj:P$0,F;U	L,am;P$0,L;AR	al;P$1,L;w	ak;u$2147483646,L,F;C	f,E;R	aw;ak:C	f,E;R	au;al:C	f,E;R	ap;am:AR	ao;P$1,F;w	an;u$2147483646,F,L;C	f,E;R	as;an:C	f,E;R	aq;ao:C	f,E;ap:u$16383,E,F;K$36,J,J;D	J,J;AG	F,(H)(J);C	f,E
A E,r0+24(FP)
Y(X)
aq:D	G,F;Z(H)(F),F;u$65280,E,G;AU	G>>8,F,F;C	·_consts+248(SB),G;K	F<<1,G,F;D	F,F;AC(H)(F),F;AU	E<<8,F,E;R	ap;ar:T$2,L,L;C	M,E;as:K$1,G,M;D	M,M;Z(H)(M),M;D	G,Q;Z(H)(Q),Q;u$65280,E,V;AU	V>>8,Q,Q;C	·_consts+248(SB),V;K	Q<<1,V,Q;D	Q,Q;AC(H)(Q),Q;AU	E<<8,Q,d;u$65280,d,d;AU	d>>8,M,M;K	M<<1,V,M;D	M,M;AC(H)(M),M;AU	Q<<8,M,M;K$2,G,G;P$2,L;j	ar;AP$0,F,at;C	M,E;R	ap;at:C	M,E;R	aq;au:K$1,M,F;D	F,F;Z(H)(F),F;u$65280,E,G;AU	G>>8,F,F;C	·_consts+248(SB),G;K	F<<1,G,F;D	F,F;AC(H)(F),F;AU	E<<8,F,E;R	ap;av:T$2,F,F;C	G,E;aw:K$1,M,G;D	G,G;Z(H)(G),G;u$65280,E,Q;AU	Q>>8,G,G;C	·_consts+248(SB),Q;K	G<<1,Q,G;D	G,G;AC(H)(G),G;K$2,M,M;D	M,V;Z(H)(V),V;AU	E<<8,G,d;u$65280,d,d;AU	d>>8,V,V;K	V<<1,Q,Q;D	Q,Q;AC(H)(Q),Q;AU	G<<8,Q,G;P$2,F;j	av;AP$0,L,ax;C	G,E;R	ap;ax:C	G,E;R	au;ay:D	G,F;Z(H)(F),F;u$65280,E,G;AU	G>>8,F,F;C	·_consts+248(SB),G;K	F<<1,G,F;D	F,F;AC(H)(F),F;AU	E<<8,F,E;R	ap;az:T$2,L,L;C	M,E;b0:K$1,G,M;D	M,M;Z(H)(M),M;D	G,Q;Z(H)(Q),Q;u$65280,E,V;AU	V>>8,Q,Q;C	·_consts+248(SB),V;K	Q<<1,V,Q;D	Q,Q;AC(H)(Q),Q;AU	E<<8,Q,d;u$65280,d,d;AU	d>>8,M,M;K	M<<1,V,M;D	M,M;AC(H)(M),M;AU	Q<<8,M,M;K$2,G,G;P$2,L;j	az;AP$0,F,b1;C	M,E;R	ap;b1:C	M,E;R	ay;b2:K$32,d,d;b3:D	d,W;Z(L)(W),W;N	W,b4;K$1,Q,Q;P	Q,M;j	b2;C	f,J;R	a3;b4:P	M,Q;Ad	b5;C	f,J;R	a3;b5:K$16,J,M;D	M,M;A(L)(M),M;AL$2,V,b6;K	Q<<4,M,J;R	a3;b6:K	Q<<5,M,J;R	a3;b7:K$16,d,d;b8:D	d,W;Z(L)(W),W;N	W,b4;K$1,Q,Q;P	Q,M;j	b7;C	f,J;R	a3

TEXT ·Fn695(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;A	80(E),G;A	G,68a;T$16,G,L;A	L,80(E);T$4,G,L;D	L,L;A	H,(F)(L);C	·_consts(SB),M;Z(F)(M),M;N	M,a6;N	H,a5;P$4,G;w	a3;N	J,a0;C$-51,H;R	a4;a0:K$56,J,M;D	M,M;A(F)(M),M;C$1346589253,Q;P	Q,M;w	a1;C$-31,H;R	a4;a1:K$72,J,M;D	M,M;A(F)(M),M;AP$0,M,a2;C$-32,H;R	a4;a2:T$4,G,M;K$104,J,Q;D	Q,Q;AC(F)(Q),Q;D	M,M;A	Q,(F)(M);C	f,H;R	a4;a3:C$4,H;a4:AP$31,H,a6;A(F)(L),H;a5:K$1,H,L;P$32,L;Af	a8;a6:
C	E,m+0(FP)
C	·_consts+8(SB),G;A(F)(G),F;C	J,H;C	F,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn672(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a7;A	68a,G;C	E,H;C	F,E;R	a9;a7:C	f,E
A E,r0+16(FP)
Y(X)
a8:C	·_consts(SB),H;C$1,J;k	J,(F)(H);C	·_consts+16(SB),H;A(F)(H),H;a9:A	G,80(E);C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn7069(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a1:D	L,E;Z(G)(E),E;P$2,E;w	a3;K$8,J,E;D	E,E;C$2,H;A	H,(G)(E);a2:
Y(X)
a3:K$108,L,E;D	E,E;D(G)(E),E;K$8,J,H;D	H,H;C$4,F;A	F,(G)(H);D	J,H;C	E,(G)(H)
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn7070(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a1:D	L,E;Z(G)(E),E;P$2,E;w	a3;K$8,J,E;D	E,E;C$2,H;A	H,(G)(E);a2:
Y(X)
a3:K$112,L,E;D	E,E;D(G)(E),E;K$8,J,H;D	H,H;C$4,F;A	F,(G)(H);D	J,H;C	E,(G)(H)
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn7102(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a1:K$8,L,E;D	E,E;A(G)(E),E;K$8,E,E;D	E,E;A(G)(E),E;AP$21,E,a3;C$262141,H;u	H,E,E;K$8,J,H;D	H,H;P$128,E;C$3,E;C$2,J;AB	EQ,E,J,E;A	E,(G)(H);a2:
Y(X)
a3:K$8,J,E;D	E,E;C$2,H;A	H,(G)(E)
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn7141(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a5;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a4;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a6
Y(X)
a1:K$5,L,E;D	E,E;Z(G)(E),E;AL$5,E,a2;K$28,L,E;D	E,E;A(G)(E),E;T$9,E,E;D	E,E;Z(G)(E),E;u$32,E,E;P$0,E;C$2,E;C$3,H;AB	NE,E,H,E;R	a3;a2:C$2,E;a3:K$8,J,H;D	H,H;A	E,(G)(H);a4:
Y(X)
a5:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a7;a6:
Y(X)
a7:
Y(X)

TEXT ·Fn7143(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a5;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a4;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a6
Y(X)
a1:K$5,L,E;D	E,E;Z(G)(E),E;AL$5,E,a2;K$28,L,E;D	E,E;A(G)(E),E;T$9,E,E;D	E,E;Z(G)(E),E;u$32,E,E;P$0,E;C$3,E;C$2,H;AB	NE,E,H,E;R	a3;a2:C$2,E;a3:K$8,J,H;D	H,H;A	E,(G)(H);a4:
Y(X)
a5:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a7;a6:
Y(X)
a7:
Y(X)

TEXT ·Fn7166(SB),$112-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),V;K$16,H,d;D	d,d;A(V)(d),d;T$16,d,d;D	d,d;A(V)(d),d;N	d,a1;C	·_consts+264(SB),G;A(V)(G),G;U	G,a0;K$16,G,G;D	G,G;A(V)(G),G;C	·_consts+272(SB),L;A(V)(L),L;P	G,L;w	a5;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4
Y(X)
a1:K$20,d,W;D	W,W;K$24,d,d;D	d,d;A(V)(d),L;D	L,d;Z(V)(d),d;A(V)(W),F;P$2,d;j	a2;K$360,L,d;D	d,d;A(V)(d),V;R	a3;a2:C	f,V;a3:C	f,G;C$16,M;C	V,Q;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;A Q,40a;O ·gcasmFwdFn7073(SB)
C	m+0(FP),V
A	40(V),V;U	V,a5;a4:
Y(X)
a5:
Y(X)

TEXT ·Fn7174(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a3;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4
Y(X)
a1:
A	J,l1+12(FP)
A	L,68a;C E,8a;O ·gcasmFwdFn13254(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),J
A	l1+12(FP),F
K$8,F,G;D	G,G;C$775,L;A	L,(J)(G);D	F,F;A	E,(J)(F);C	H,E;A	68a,H;C E,8a;A H,16a;O ·gcasmFwdFn11543(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;N	E,a2;C	J,E;A	68a,H;C$1,J
A	l1+12(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn7175(SB)
C	m+0(FP),E
A	40(E),G;N	G,a4;A	68a,H;C	f,J
A	l1+12(FP),F
C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn7175(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4;a2:
Y(X)
a3:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a5;a4:
Y(X)
a5:
Y(X)

TEXT ·Fn7182(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a1:D	L,E;Z(G)(E),E;P$2,E;w	a3;K$8,J,E;D	E,E;C$2,H;A	H,(G)(E);a2:
Y(X)
a3:K$364,L,E;D	E,E;D(G)(E),E;K$8,J,H;D	H,H;C$4,F;A	F,(G)(H);D	J,H;C	E,(G)(H)
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn7183(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),L;N	L,a1;C	·_consts+264(SB),L;A(G)(L),L;U	L,a0;K$16,L,L;D	L,L;A(G)(L),L;C	·_consts+272(SB),M;A(G)(M),G;P	L,G;w	a2;a0:C	f,H;C$8521472,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a1:D	L,E;Z(G)(E),E;P$2,E;w	a3;K$8,J,E;D	E,E;C$2,H;A	H,(G)(E);a2:
Y(X)
a3:K$368,L,E;D	E,E;D(G)(E),E;K$8,J,H;D	H,H;C$4,F;A	F,(G)(H);D	J,H;C	E,(G)(H)
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn7383(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;K$28,H,M;D	M,M;A(L)(M),M;N	M,a2
A	J,l1+12(FP)
C	·_consts+280(SB),M;Z(L)(M),M;P$10,M;j	a0;C	·_consts+288(SB),M;A(L)(M),M;K$16,M,M;D	M,M;Z(L)(M),M;P$7,M;j	a0;C	·_consts+296(SB),F;A(L)(F),F;K$4,F,F;D	F,F;A(L)(F),F;t	56(E),(G,L);r	L,F;AF	a6;K	F<<4,G,F;t(F),(F,z);C	Ty1(SB),H;r	H,F;j	a5;C(z),H;O(H)
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),H;U	E,a1
A	l1+12(FP),J
D	J,F;A	E,(H)(F);K$4,E,E;D	E,E;A(H)(E),E;u$64,E,E;K$8,J,J;D	J,J;P$0,E;C$6,E;C$262,F;AB	NE,E,F,E;A	E,(H)(J)
Y(X)
a0:C	f,H;C$2,J;C$8736836,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;N	M,a3;C	32(L),H;a1:
A	l1+12(FP),E
K$8,E,E;D	E,E;C$2,J;A	J,(H)(E)
Y(X)
a2:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a4;a3:
Y(X)
a4:
Y(X)
a5:C	F,E;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AT$0

TEXT ·Fn7384(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);T$4,L,M;D	M,M;C	M,80a;A	f,(G)(M);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,L;A	L,(G)(M);C$9223099,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;w	a4;C	32(G),L;C	·_consts+304(SB),M;A(L)(M),M;P$2,M;w	a0;C	G,E;C	f,H;C$2,J;C$8737269,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;N	M,a1;C	32(L),E;C$2,F;R	a3;a0:C	80a,J;A(L)(J),H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn7370(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:
Y(X)
a2:C	32(J),H;P$0,E;C$2,F;C$3,G;AB	NE,F,G,F;C	J,L;C	H,E;a3:
A	l1+12(FP),H
K$8,H,H;D	H,H;A	F,(E)(H);R	a5;a4:C	G,L;a5:A	76a,E;A	E,80(L)
Y(X)

TEXT ·Fn7394(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$32,L,M;A	M,80(E);T$8,L,M;D	M,M;C	f,(G)(M);T$16,L,M;D	M,M;C	f,(G)(M);T$24,L,M;D	M,M;C	f,(G)(M);K$28,H,M;D	M,M;A(G)(M),M;U	M,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;U	J,a6;R	a4;a0:C	·_consts+312(SB),L;A(G)(L),H;C$8902858,J;C$19,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13251(SB);A 32a,E
C	m+0(FP),G
C	32(G),L;U	E,a1;D	E,J;A(L)(J),J;R	a2;a1:C	f,J;a2:A	68a,F;T$28,F,M;D	M,M;A	J,(L)(M);T$28,F,H;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn8722(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;U	E,a3;C	J,H;R	a6;a3:C	J,E;C E,8a;O ·gcasmFwdFn7371(SB);A 16a,E
C	m+0(FP),E
A	40(E),H;N	H,a4;C	f,H;C$2,J;C$9052442,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;U	M,a5;a4:
Y(X)
a5:C	L,H;a6:A	68a,E;A	E,80(H)
Y(X)

TEXT ·Fn7415(SB),$96-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),Q;P$16,M;j	a0;C	·_consts+320(SB),V;Z(Q)(V),V;AP$0,V,a4;a0:C	·_consts+304(SB),V;A(Q)(V),V;P$2,V;w	a3;P$8,M;w	a1;C	·_consts+328(SB),V;Z(Q)(V),Q;AP$0,Q,a2;a1:C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;O ·gcasmFwdFn13426(SB);A 40a,E
C	m+0(FP),Q
A	40(Q),Q;N	Q,a5
A E,r0+32(FP)
Y(X)
a2:C$8485191,H;C E,8a;A H,16a;O ·gcasmFwdFn7365(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5;C$-1,E
A E,r0+32(FP)
Y(X)
a3:C$2,H;C$8875545,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn7367(SB)
C	m+0(FP),F
A	40(F),F;N	F,a5;C$-1,E
A E,r0+32(FP)
Y(X)
a4:C	f,H;C$8767830,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;U	G,a6;a5:C	f,E
A E,r0+32(FP)
Y(X)
a6:C$-1,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn7419(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),L;P$16,M;j	a0;C	·_consts+320(SB),Q;Z(L)(Q),Q;AP$0,Q,a4;a0:C	·_consts+304(SB),Q;A(L)(Q),Q;P$2,Q;w	a3
A	F,l2+16(FP)
A	G,l3+20(FP)
P$8,M;w	a1;C	·_consts+328(SB),M;Z(L)(M),L;AP$0,L,a2;a1:C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13417(SB);A 24a,E
C	m+0(FP),J
C	32(J),J
A	l2+16(FP),F
A	l3+20(FP),G
K	G,F,F;D	F,F;k	E,(J)(F);C	f,E
A E,r0+32(FP)
Y(X)
a2:C$8485191,H;C E,8a;A H,16a;O ·gcasmFwdFn7365(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5;C$-1,E
A E,r0+32(FP)
Y(X)
a3:C$2,H;C$8875545,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn7367(SB)
C	m+0(FP),F
A	40(F),F;N	F,a5;C$-1,E
A E,r0+32(FP)
Y(X)
a4:C	f,H;C$8767830,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;U	G,a6;a5:C	f,E
A E,r0+32(FP)
Y(X)
a6:C$-1,E
A E,r0+32(FP)
Y(X)

TEXT ·Fn743(SB),$80-24
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
C	32(E),L;A	80(E),M;A	M,64a;T$16,M,Q;A	Q,68a;A	Q,80(E);T$4,M,Q;D	Q,Q;A	G,(L)(Q);T$8,M,H;C	F,J;C	G,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13849(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a3;C	32(E),L
A	l0+8(FP),H
U	H,a0;K$1,H,M;D	M,M;Z(L)(M),M;P$1,M;w	a1;a0:A	64a,M;T$8,M,M;D	M,M;A(L)(M),M;A	68a,G;D	G,Q;A	M,(L)(Q);C	f,H;C$2,J;C$8635152,F;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),E
A	40(E),L;N	L,a3;C	32(E),J;R	a2;a1:C	·_consts+24(SB),G;A(L)(G),H;A	64a,G;T$8,G,G;D	G,G;A(L)(G),J
A	l1+12(FP),G
C	G,F;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),E
A	40(E),G;N	G,a3;C	32(E),J;a2:A	64a,F;T$8,F,G;D	G,G;A(J)(G),H;U	H,a5;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),F;U	F,a4;a3:
Y(X)
a4:C	J,E;A	64a,F;a5:A	F,80(E)
Y(X)

TEXT ·Fn7458(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;C	·_consts+336(SB),M;A(G)(M),M;T$12,L,Q;D	Q,Q;A	M,(G)(Q);D	F,M;T$4,L,L;A	L,(G)(M);C$9242667,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;w	a4;C	32(G),L;A	68a,M;T$4,M,M;D	M,M;A(L)(M),M;D	M,M;A(L)(M),M;T$32,M,M;D	M,M;A(L)(M),H;C	G,E;C	f,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn14137(SB);A 32a,E;N	E,a0
C	m+0(FP),E
C	32(E),H;C$3,J;R	a3;a0:
C	m+0(FP),E
C	f,H;C$2,J;C$9543276,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:
Y(X)
a2:C	32(L),H;C	L,E;C$2,J;a3:
A	l1+12(FP),F
K$8,F,F;D	F,F;A	J,(H)(F);C	E,G;a4:A	68a,E;A	E,80(G)
Y(X)

TEXT ·Fn7485(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a2;K$16,H,L;D	L,L;A(G)(L),L;T$32,L,M;D	M,M;Z(G)(M),Q;U	Q,a1;C	M,80a;T$40,L,H;A	H,72a;D	H,Q;A(G)(Q),Q;T$72,Q,Q;D	Q,Q;A(G)(Q),Q;U	Q,a0;D	Q,Q;A(G)(Q),G;U	G,a0;A	L,76a;A	G,68a;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a3;C	32(E),G;C	80a,L;A	f,(G)(L);A	68a,L;K$24,L,L;D	L,L;A(G)(L),J;A	76a,G;T$72,G,H;C$1,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn7461(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a3;R	a1;a0:C	f,H;C$9022258,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),E
A	40(E),G;N	G,a3;A	72a,H;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),E;C	80a,H;A	f,(E)(H)
Y(X)
a1:
Y(X)
a2:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a4;a3:
Y(X)
a4:
Y(X)

TEXT ·Fn752(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,64a;T$16,L,F;A	F,80(E);K$16,H,M;D	M,M;K$28,H,Q;D	Q,Q;A(G)(Q),H;D	F,Q;T$8,L,L;A(G)(M),M;A	M,68a;A	L,(G)(Q);C$8805266,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;AH$1,E;j	a0;A	64a,H;R	a4;a0:C	32(G),L;A	68a,M;T$72,M,Q;D	Q,Q;Z(L)(Q),Q;U	Q,a1;T$68,M,E;D	E,E;A(L)(E),E;A	64a,H;T$8,H,J;D	J,J;A(L)(J),J;K$456,E,F;D	F,F;A	f,(L)(F);K$500,E,F;D	F,F;K$452,E,M;D	M,M;K$448,E,Q;D	Q,Q
A	l1+12(FP),V
K$8,V,V;D	V,V;P$0,J;AB	GT,J,f,J;A	J,(L)(F);AB	GT,E,f,E;A	E,(L)(M);C$15582,E;AB	GT,E,f,E;A	E,(L)(Q);C$3,E;A	E,(L)(V);R	a4;a1:C	G,E;C	f,H;C$9048417,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;U	L,a3;a2:
Y(X)
a3:A	64a,H;a4:A	H,80(G)
Y(X)

TEXT ·Fn7587(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),H;A	H,52a;K$8,H,F;D	F,F;A(J)(F),F;U	F,a0;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;A	52a,H;a0:K$4,H,F;D	F,F;A(J)(F),F;U	F,a1;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;A	52a,H;a1:K$20,H,F;D	F,F;A(J)(F),F;U	F,a2;A	F,48a;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;A	48a,J;K$16,J,H;C E,8a;A H,16a;O ·gcasmFwdFn13803(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;A	48a,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;A	52a,H;a2:K$12,H,F;D	F,F;A(J)(F),F;U	F,a3;K$4,F,G;D	G,G;Z(J)(G),G;AP$6,G,a3;D	F,G;A(J)(G),L;T$1,L,M;A	M,(J)(G);P$1,L;j	a3;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;A	52a,H;a3:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4
Y(X)
a4:
Y(X)

TEXT ·Fn7630(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;D	H,F;A(J)(F),H;A	H,44a;K$12,H,F;D	F,F;A(J)(F),F;U	F,a0;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,H;a0:K$16,H,F;D	F,F;A(J)(F),F;U	F,a1;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,H;a1:D	H,F;A(J)(F),F;U	F,a2;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,H;a2:K$4,H,F;D	F,F;A(J)(F),F;U	F,a3;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,H;a3:K$8,H,F;D	F,F;A(J)(F),F;U	F,a4;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;A	44a,H;a4:K$28,H,F;D	F,F;A(J)(F),J;U	J,a5;C	F,48a;C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13313(SB)
C	m+0(FP),E
A	40(E),J;N	J,a6;C	32(E),J;C	48a,F;A(J)(F),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	44a,H;a5:C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
Y(X)
a6:
Y(X)

TEXT ·Fn7736(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;D	F,M;T$4,L,L;A	L,(G)(M);C$8391991,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a3;C	32(G),H;N	E,a2;A	68a,E;T$4,E,J;D	J,J;A(H)(J),J;K$8,J,F;D	F,F;Z(H)(F),F;P$8,F;j	a4;D	J,J;A(H)(J),J;K$16,J,J;D	J,J;A(H)(J),J;C	·_consts+344(SB),F;A(H)(F),F;P	J,F;w	a1;K$16,F,L;D	L,L;Z(H)(L),L;AL$0,L,a6;K$312,J,L;D	L,L;A(H)(L),L;U	L,a0;K$328,J,J;D	J,J;A(H)(J),J;T$1,L,L;R	a9;a0:C	f,L;R	a7;a1:C$3,J;R	a5;a2:A	68a,E;R	a4;a3:
Y(X)
a4:C$2,J;a5:
A	l1+12(FP),F
K$8,F,F;D	F,F;A	J,(H)(F);A	E,80(G)
Y(X)
a6:K$8,J,J;D	J,J;A(H)(J),J;P	F,J;AD	EQ,L;w	a7;N	J,a6;a7:U	L,a4;C$3,J;R	a5;a8:K$4,J,J;T$1,L,L;a9:D	J,M;A(H)(M),M;P	F,M;AD	EQ,M;w	aa;N	L,a8;C	M,L;R	a7;aa:C	M,L;R	a7

TEXT ·Fn7971(SB),$64-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,H;D	H,H;A(F)(H),H;U	H,a0;C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a8
Y(X)
a0:
A	J,l1+12(FP)
C E,8a;O ·gcasmFwdFn11440(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a8;A	E,52a;C	32(H),F;K$16,E,G;D	G,G;C$32,J;A	J,(F)(G);K$8,E,G;D	G,G;C	f,(F)(G);D	E,G;C$94489280513,L;C	L,(F)(G);K$20,E,F;A	F,48a;R	a2;a1:C	E,H;C$32,J;A	48a,F;a2:C	H,E;C	F,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn37028(SB)
C	m+0(FP),E
A	40(E),F;N	F,a8;C	32(E),F;A	52a,G;K$51,G,L;D	L,L;Z(F)(L),M;u$31,M,M;k	M,(F)(L);C$32,H;C$1,J;C	f,L;R	a4;a3:AU	Q,V,M;T$1,M,M;A	M,M;u	M->8,W,J;T$2,H,H;a4:K	H,G,M;K$18,M,Q;D	Q,Q;Z(F)(Q),Q;C$26720334,V;K	H,V,V;D	V,V;Z(F)(V),V;C$26720335,d;K	H,d,d;D	d,d;Z(F)(d),d;K$19,M,M;D	M,M;Z(F)(M),M;AU	d,M,W;T$1,W,W;A	W,W;u	W->8,J,W;T	V,Q,c;A	c,c;u	c->8,W,c;T	d,M,M;A	M,M;u	M->8,J,M;AI	M,L,L;AI	c,L,L;P$2,H;j	a3;U	L,a5;A	80(E),L;T$1,L,L;D	L,L;k	f,(F)(L);C	f,H;R	a7;a5:C	E,H;C$32,J;A	48a,F;R	a2;a6:K$4,H,H;a7:K	G,H,M;K$20,M,Q;D	Q,Q;Z(F)(Q),Q;Z(F)(L),V;AI	V,Q,Q;k	Q,(F)(L);K$21,M,V;D	V,V;Z(F)(V),V;Z	Q,Q;AI	Q,V,Q;k	Q,(F)(L);K$22,M,V;D	V,V;Z(F)(V),V;Z	Q,Q;AI	Q,V,Q;k	Q,(F)(L);K$23,M,M;D	M,M;Z(F)(M),M;Z	Q,Q;AI	Q,M,M;k	M,(F)(L);P$28,H;j	a6;Z	M,L;T$1,L,L;y$31,L,$1,L;N	L,a1;R	a9;a8:
Y(X)
a9:
A	l1+12(FP),E
K$8,E,H;D	H,H;C$262,J;A	J,(F)(H);D	E,E;A	G,(F)(E);K$52,G,E;D	E,E;k	f,(F)(E)
Y(X)

TEXT ·Fn8076(SB),$128-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;T$32,L,F;A	F,80(E);T$16,L,M;D	M,M;C	f,(G)(M);K$28,H,Q;D	Q,Q;A(G)(Q),V;U	V,a3
C	E,m+0(FP)
A	H,l0+8(FP)
A	L,100a;C	M,112a;C	Q,104a;T$28,L,M;D	M,M;T$16,L,Q;A	Q,(G)(M);D	F,M;T$4,L,L;A	L,(G)(M);C	V,H;C$8805118,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a1;AH$1,E;j	a0;C	G,E;A	100a,L;R	a3;a0:C	32(G),M;C	112a,Q;AC(M)(Q),V;C	V,(M)(Q)
A	l0+8(FP),Q
K$16,Q,d;D	d,d;A(M)(d),d;A	100a,W;T$4,W,W;D	W,W;A(M)(W),F;C	104a,W;A(M)(W),M;K$16,Q,H;T$56,d,J;P$1,M;AD	EQ,L;C	G,E;C	V,G;C E,8a;S(H,J),16a;A F,24a;C G,32a;A L,40a;O ·gcasmFwdFn8054(SB)
C	m+0(FP),M
A	40(M),Q;U	Q,a2;a1:
Y(X)
a2:C	M,E;A	100a,L;a3:A	L,80(E)
Y(X)

TEXT ·Fn8183(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,68a;T$16,L,F;A	F,80(E);K$16,H,M;D	M,M;K$28,H,Q;D	Q,Q;A(G)(Q),H;D	F,Q;T$8,L,L;A(G)(M),M;A	M,64a;A	L,(G)(Q);C$8805266,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a2;AH$1,E;j	a0;A	68a,M;R	a4;a0:C	32(G),L;A	68a,M;T$8,M,Q;D	Q,Q;C(L)(Q),Q;AP$63,Q,a1;A	64a,E;T$4092,E,E;D	E,E;C$4026531840,H;r	H,Q;C$4026531840,H;AB	HS,H,Q,H;A	H,(L)(E);R	a4;a1:C	G,E;C$1,H;C$9434711,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11511(SB)
C	m+0(FP),G
A	40(G),L;U	L,a3;a2:
Y(X)
a3:A	68a,M;a4:A	M,80(G)
Y(X)

TEXT ·Fn8206(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;C E,8a;A H,16a;O ·gcasmFwdFn13601(SB)
C	m+0(FP),E
A	40(E),J;N	J,a1;C	32(E),F
A	l0+8(FP),G
C$4148,L;T	L,G,L;D	L,L;A(F)(L),L;P$1,L;j	a0;C$4128,L;T	L,G,G;D	G,G;A(F)(G),H;U	H,a3;C	G,64a;C$3,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11207(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),E;C	64a,H;A	f,(E)(H)
Y(X)
a0:P$2,L;j	a3;C$4128,L;T	L,G,L;D	L,L;A(F)(L),H;U	H,a3;C	L,64a;K$80,H,G;D	G,G;AC(F)(G),F;u$1,F,F;P$0,F;C$19,F;C$3,G;AB	NE,F,G,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11207(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;U	G,a2;a1:
Y(X)
a2:C	32(F),E
A	l0+8(FP),H
T$4072,H,H;D	H,H;A	f,(E)(H);C	64a,H;A	f,(E)(H);a3:
Y(X)

TEXT ·Fn8208(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;U	F,a0;C	f,H;C$8989971,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;C	f,E
A E,r0+24(FP)
Y(X)
a0:
A	J,l1+12(FP)
C	32(E),F;D	J,G;C	G,80a;A(F)(G),F;A	F,72a;C$1,H;C$104,J;C E,8a;S(H,J),16a;O ·Fn11470(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a1;A	E,76a;C	32(F),J;K$96,E,G;D	G,G;A	72a,L;C$4168,M;T	M,L,L;A	L,(J)(G);C	E,H;C	F,E;C E,8a;A H,16a;O ·gcasmFwdFn13459(SB)
C	m+0(FP),J
A	40(J),F;U	F,a2;a1:C	f,E
A E,r0+24(FP)
Y(X)
a2:C	32(J),H;C	80a,J;A(H)(J),F;D	F,G;A(H)(G),L;K$1,L,L;A	L,(H)(G);A	76a,E;K$64,E,G;D	G,G;C$23402192,L;A	L,(H)(G);K$56,E,G;D	G,G;C$776,L;A	L,(H)(G);K$48,E,G;D	G,G;A	F,(H)(G);C(H)(J),J;K$80,E,F;D	F,F;C	J,(H)(F)
A	l1+12(FP),J
K$8,J,J;D	J,J;C(H)(J),J;K$88,E,F;D	F,F;C	J,(H)(F)
A E,r0+24(FP)
Y(X)

TEXT ·Fn8296(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,F;D	F,L;A(G)(L),L;T$16,L,L;D	L,L;A(G)(L),H;K$20,H,L;D	L,L;A(G)(L),L;AL$0,L,a0;C$9477748,H;R	a1;a0:AL$1,L,a2;C$9478948,H;a1:C	·_consts+352(SB),L;A(G)(L),G;C	H,J;C	f,F;C	G,H;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a2:C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn8297(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a5;AH$1,E;j	a3;C	32(G),L;C	·_consts+352(SB),M;A(L)(M),H;C	G,E;C$8695615,J;C	f,F;C E,8a;S(H,J),16a;C F,24a;O ·gcasmFwdFn11970(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a5;a3:
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn8430(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a8;a0:
C	E,m+0(FP)
C	32(E),L;T$32,G,G;A	G,80(E);K$28,H,G;D	G,G;A(L)(G),G;N	G,a3;K$16,H,G;D	G,G;A(L)(G),G;T$56,G,M;D	M,M;A(L)(M),M;AH$1,M;w	a2;T$104,G,F;D	F,F;A(L)(F),H;K$64,H,F;D	F,F;A(L)(F),F;K$12,F,F;D	F,F;A(L)(F),F;U	F,a1;t	56(E),(G,L);r	L,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty12(SB),G;r	G,F;j	a6;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;N	G,a5;R	a4;a1:K$8,J,H;D	H,H;C$1,J;A	J,(L)(H);C	E,F;R	a4;a2:C	f,H;C$9057933,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a5;C	G,F;R	a4;a3:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a5;C	H,F;a4:A	80(F),E;K$32,E,E;A	E,80(F)
Y(X)
a5:
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn8442(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
C	32(E),L;T$32,G,G;A	G,80(E);K$28,H,G;D	G,G;A(L)(G),G;N	G,a2;K$16,H,G;D	G,G;A(L)(G),G;T$56,G,M;D	M,M;A(L)(M),M;AH$1,M;w	a1;T$32,G,F;D	F,F;A(L)(F),H;K$64,H,F;D	F,F;A(L)(F),F;K$20,F,F;D	F,F;A(L)(F),F;t	56(E),(L,M);r	M,F;AF	a6;K	F<<4,L,F;t(F),(F,z);C	Ty3(SB),L;r	L,F;j	a5;A	G,68a;C(z),J;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;A	68a,J;T$128,J,H;A	H,64a;C E,8a;A H,16a;O ·gcasmFwdFn8439(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a4;N	E,a3;C	J,E;A	64a,H;C E,8a;A H,16a;O ·gcasmFwdFn8440(SB)
C	m+0(FP),J
A	40(J),F;N	F,a4;R	a3;a1:C	f,H;C$9057933,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;N	L,a4;C	G,J;R	a3;a2:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a4;C	H,J;a3:A	80(J),E;K$32,E,E;A	E,80(J)
Y(X)
a4:
Y(X)
a5:C	F,E;C	L,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn8468(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),M;K$28,H,Q;D	Q,Q;A(M)(Q),Q;T$3,Q,V;AH$3,V;Af	a1;K$56,H,V;D	V,V;Z(M)(V),V;P$8,V;w	a0;K$48,H,M;C$9,H;C$1,J;C$18,F;R	a2;a0:K$16,H,G;D	G,G;A(M)(G),G;K$48,H,L;D	L,L;A(M)(L),J;T$88,G,G;K$64,H,L;P$1,Q;AB	NE,L,f,F;C	G,H;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn8469(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;N	G,a3
Y(X)
a1:C$1,H;C$2,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C$1,H;C	f,J;C	f,F;C	f,M;a2:C	F,G;C	M,L;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3
Y(X)
a3:
Y(X)

TEXT ·Fn8486(SB),$48-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,G;D	G,G;A(F)(G),G;N	G,a3;K$16,H,E;D	E,E;A(F)(E),E;T$68,E,H;D	H,H;T$24,E,G;D	G,G;T$80,E,L;D	L,L;A(F)(H),H;A(F)(G),G;A(F)(L),L;AL$2,L,a1;P	H,G;AF	a0;T$72,E,M;D	M,M;A(F)(M),M;K	G<<4,M,M;K$8,M,M;R	ae;a0:C	f,E;R	a5;a1:P	H,G;AF	a2;T$72,E,M;D	M,M;A(F)(M),M;K	G<<5,M,M;K$8,M,M;R	a9;a2:C	f,E;R	a5;a3:
C	E,m+0(FP)
C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a4
Y(X)
a4:
Y(X)
a5:U	E,a7;D	E,E;A(F)(E),E;K$8,E,H;D	H,H;A(F)(H),H;K$12,E,G;D	G,G;A(F)(G),G;K$16,E,E;D	E,E;A(F)(E),E;K$8,J,L;D	L,L;A	E,(F)(L);K$4,J,L;D	L,L;A	G,(F)(L);D	J,J;A	H,(F)(J);AY$65280,E;w	a6;D	H,E;A(F)(E),H;K$1,H,H;A	H,(F)(E);a6:
Y(X)
a7:K$8,J,E;D	E,E;C$1,H;A	H,(F)(E)
Y(X)
a8:K$32,M,M;a9:D	M,Q;Z(F)(Q),Q;N	Q,aa;K$1,G,G;P	G,H;j	a8;C	f,E;R	a5;aa:P	H,G;Ad	ab;C	f,E;R	a5;ab:T$72,E,E;D	E,E;A(F)(E),E;AL$2,L,ac;K	G<<4,E,E;R	a5;ac:K	G<<5,E,E;R	a5;ad:K$16,M,M;ae:D	M,Q;Z(F)(Q),Q;N	Q,aa;K$1,G,G;P	G,H;j	ad;C	f,E;R	a5

TEXT ·Fn8719(SB),$144-20
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),d;D	H,W;A(d)(W),W;K$20,W,c;D	c,c;K$24,W,g;D	g,g;D	W,n;A(d)(n),AA;K$6,AA,v;D	v,v;Z(d)(v),v;A(d)(c),M;A(d)(g),L;AL$2,v,a1;A	W,116a;A	M,108a;A	L,104a;C	n,120a;C E,8a;O ·gcasmFwdFn11446(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a2;A	E,112a;C	32(H),G;C	G,128a;C	120a,L;A(G)(L),J;C$156,F;C	E,G;C	H,E;C	G,H;C E,8a;S(H,J),16a;A F,24a;O Hp15(SB);A	112a,G;K$8,G,L;D	L,L;C	128a,M;A(M)(L),L;K$4,L,Q;D	Q,Q;Z(M)(Q),Q;AL$6,Q,a0
C	m+0(FP),E
A	104a,L;A	108a,M;A	116a,W;C	128a,d;C	G,AA;R	a1;a0:D	L,W;A(M)(W),c;K$1,c,c;A	c,(M)(W)
C	m+0(FP),E
A	104a,L;A	108a,M;A	116a,W;C	128a,d;C	G,AA;a1:K$12,W,c;D	c,c;A(d)(c),J;K$8,W,W;D	W,W;A(d)(W),F;C	AA,H;C	f,G;C	f,Q;C	f,V;C E,8a;S(H,J),16a;S(F,G),24a;S(L,M),32a;S(Q,V),40a;O ·gcasmFwdFn12023(SB)
C	m+0(FP),d
A	40(d),d;U	d,a3;a2:C	f,E
A E,r0+16(FP)
Y(X)
a3:C	f,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn872(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
k(E),AN;U	H,a5;C	32(E),J;K$8,H,F;D	F,F;A(J)(F),H;U	H,a5
C	E,m+0(FP)
A	H,60a;C E,8a;A H,16a;O ·gcasmFwdFn14995(SB);A 24a,E
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;A	60a,F;K$56,F,G;D	G,G;K$76,F,L;D	L,L;C	L,64a;Z(J)(L),M;A(J)(G),H;P$1,M;j	a0;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;R	a1;a0:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;a1:A	60a,F;K$64,F,G;D	G,G;C	64a,L;Z(J)(L),M;A(J)(G),H;P$1,M;j	a2;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J;R	a3;a2:C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;a3:C	64a,F;Z(J)(F),J;P$1,J;w	a6;A	60a,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;U	J,a5;a4:
Y(X)
a5:
Y(X)
a6:A	60a,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
Y(X)

TEXT ·Fn880(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;P$1,L;j	a3;K$56,H,L;D	L,L;Z(G)(L),L;K$48,H,H;P$6,L;j	a0;D	H,L;A(G)(L),L;R	a1;a0:
A	J,l1+12(FP)
A	H,84a;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11520(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a5;U	E,a2;C	32(F),G
A	l1+12(FP),J
C	E,L;C	F,E;a1:C	·_consts+32(SB),M;A(G)(M),H;C	J,F;C	L,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn919(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a2:C	F,E;C$9,H;C$1,J;C$4,F;A	84a,G;R	a4;a3:C$1,H;C	H,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
C	m+0(FP),E
A	40(E),F;N	F,a5;C$1,H;C	f,J;C	f,F;C	f,G;a4:C	G,L;C	F,G;C	f,F;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a5
Y(X)
a5:
Y(X)

TEXT ·Fn8929(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),L;D	J,M;C	M,64a;k	f,(L)(M);C$511,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11221(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a6;U	E,a0;C	32(L),M;R	a2;a0:C	f,E
A E,r0+16(FP)
Y(X)
a1:C	32(L),M;a2:C	64a,Q;Z(M)(Q),V;T$48,V,V;u$255,V,V;P$9,V;Af	a3
A	l1+12(FP),H
R	a4;a3:
A	l1+12(FP),H
K$1,H,V;D	V,V;Z(M)(V),V;T$48,V,V;u$255,V,V;P$9,V;AS	a4;K$2,H,V;D	V,V;Z(M)(V),V;T$48,V,V;u$255,V,V;P$9,V;AS	a4;K$3,H,V;D	V,V;Z(M)(V),M;P$32,M;w	a5;a4:C	L,E;C	H,J;C$511,F;C	f,G
A	l0+8(FP),H
C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn11221(SB);A 32a,E
C	m+0(FP),L
A	40(L),M;N	M,a6;N	E,a1;R	a0;a5:C	L,E;C	f,J;C$10,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn37981(SB);A 32a,E
C	m+0(FP),G
A	40(G),G;U	G,a7;a6:C	f,E
A E,r0+16(FP)
Y(X)
a7:
A E,r0+16(FP)
Y(X)

TEXT ·Fn9370(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,G;D	G,G;A(F)(G),G;P$1,G;j	a2;K$56,H,G;D	G,G;Z(F)(G),G;K$48,H,H;P$6,G;j	a0;D	H,E;A(F)(E),E;K$4,E,H;D	H,H;Z(F)(H),H;AP$6,H,a1;D	E,H;A(F)(H),G;K$1,G,G;A	G,(F)(H);R	a1;a0:
A	J,l1+12(FP)
C E,8a;A H,16a;O ·gcasmFwdFn13655(SB);A 24a,E
C	m+0(FP),J
A	40(J),F;N	F,a3;C	32(J),F
A	l1+12(FP),J
a1:D	J,H;A	E,(F)(H);K$4,E,E;D	E,E;A(F)(E),E;u$64,E,E;K$8,J,H;D	H,H;P$0,E;C$6,E;C$262,J;AB	NE,E,J,E;A	E,(F)(H)
Y(X)
a2:C$1,H;C	H,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
C	m+0(FP),E
A	40(E),F;N	F,a3;C$1,H;C	f,J;C	f,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;U	M,a4;a3:
Y(X)
a4:
Y(X)

TEXT ·Fn9385(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;K$28,H,G;D	G,G;A(F)(G),G;P$1,G;j	a4;K$56,H,E;D	E,E;Z(F)(E),E;P$7,E;w	a3;P$8,E;j	a2;K$48,H,E;D	E,E;A(F)(E),E;K$20,E,H;D	H,H;A(F)(H),H;K$76,H,H;D	H,H;A(F)(H),H;N	H,a1;K$16,E,E;D	E,E;A(F)(E),E;C	·_consts+360(SB),H;K$312,E,G;D	G,G;A(F)(H),H;A(F)(G),G;U	G,a0;K$328,E,E;D	E,E;A(F)(E),E;T$1,G,G;R	a9;a0:C	f,E;R	a7;a1:K$8,J,E;D	E,E;C$3,H;A	H,(F)(E)
Y(X)
a2:K$8,J,E;D	E,E;C$2,H;A	H,(F)(E)
Y(X)
a3:K$8,J,E;D	E,E;C$3,H;A	H,(F)(E)
Y(X)
a4:
C	E,m+0(FP)
C$1,H;C	H,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
C	m+0(FP),E
A	40(E),F;N	F,a5;C$1,H;C	f,J;C	f,F;C	f,G;C	f,L;C E,8a;S(H,J),16a;S(F,G),24a;A L,32a;O ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;U	M,a6;a5:
Y(X)
a6:
Y(X)
a7:K$8,J,H;D	H,H;P$0,E;C$3,E;C$2,J;AB	NE,E,J,E;A	E,(F)(H)
Y(X)
a8:K$4,E,E;T$1,G,G;a9:D	E,L;A(F)(L),L;P	H,L;w	aa;N	G,a8;aa:AD	EQ,E;R	a7

TEXT ·Fn9394(SB),$80-36
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),M
C	32(E),L;K$16,J,M;D	M,M;A(L)(M),M;P$32,M;Ad	a0;K$20,J,M;D	M,M;C(L)(M),M;K$28,J,Q;D	Q,Q;C(L)(Q),Q;K$36,J,V;D	V,V;C(L)(V),V;K$44,J,d;D	d,d;C(L)(d),L;C$7002084106551442785,d;AU	M,d,M;C$7378429356548384114,d;AU	Q,d,Q;AI	M,Q,M;C$8303904808401790508,Q;AU	V,Q,Q;C$4426319831556186994,V;AU	L,V,L;AI	Q,L,L;AI	L,M,L;CBZ	L,a1;a0:C$8729643,H;C$8192,J;C$9043285,F;C	f,G;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
C	m+0(FP),E
A	40(E),L;N	L,a2
A	l1+12(FP),J
a1:C	J,H;C$1,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn9395(SB);A 24a,E
C	m+0(FP),F
A	40(F),F;U	F,a3;a2:C	f,E
A E,r0+32(FP)
Y(X)
a3:
A E,r0+32(FP)
Y(X)

TEXT ·Fn9457(SB),$80-12
I
C m+0(FP),E
C	32(E),H;C	·_consts+368(SB),J;A(H)(J),J;N	J,a0;C	·_consts+376(SB),J;A(H)(J),J;U	J,a0;C	·_consts+384(SB),F;A(H)(F),F;K$1,J,J;R	a4;a0:
C	E,m+0(FP)
C E,8a;O ·gcasmFwdFn11441(SB);A 16a,E
C	m+0(FP),H
A	40(H),J;N	J,a1;A	E,68a;C$16,J;C$501,F;C	f,G;C	E,L;C	H,E;C	L,H;C E,8a;S(H,J),16a;S(F,G),24a;O ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),M;U	M,a2;a1:C	f,E
A E,r0+8(FP)
Y(X)
a2:C	32(L),H;A	68a,J;K$60,J,F;D	F,F;k	f,(H)(F);K$56,J,F;D	F,F;A	f,(H)(F);C	·_consts+368(SB),F;A(H)(F),F;U	F,a3;C	J,F;R	a5;a3:C	·_consts+384(SB),F;A	J,(H)(F);C$1,J;A	68a,F;a4:C	·_consts+376(SB),G;A	J,(H)(G);a5:C	F,E
A E,r0+8(FP)
Y(X)

TEXT ·Fn9505(SB),$96-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;A	80(E),L;A	L,76a;T$16,L,F;A	F,80(E);K$28,H,M;D	M,M;A(G)(M),H;C	·_consts+392(SB),M;A(G)(M),M;T$12,L,Q;D	Q,Q;A	M,(G)(Q);D	F,M;T$4,L,L;A	L,(G)(M);C$9242667,J;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn11538(SB);A 32a,E
C	m+0(FP),G
A	40(G),L;N	L,a0;N	E,a2;C	32(G),L;A	76a,M;T$4,M,Q;D	Q,Q;A(L)(Q),Q;D	Q,Q;A(L)(Q),Q;T$8,Q,Q;D	Q,Q;A(L)(Q),H;N	H,a1;C	G,E;C	f,H;C$9023170,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;U	L,a2;a0:
Y(X)
a1:C	Q,80a;C	G,E;C E,8a;A H,16a;O ·gcasmFwdFn14136(SB)
C	m+0(FP),J
C	32(J),F;C	80a,G;A	f,(F)(G)
A	l1+12(FP),G
K$8,G,G;D	G,G;C$3,L;A	L,(F)(G);C	J,G;a2:A	76a,E;A	E,80(G)
Y(X)

TEXT ·Fn9525(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),H;A	H,48a;T$48,H,H;A	H,52a;A	H,80(E);C E,8a;O ·gcasmFwdFn9005(SB)
C	m+0(FP),E
A	40(E),H;N	H,a0;C	32(E),F;A	48a,G;T$12,G,L;D	L,L;C$9066992,M;A	M,(F)(L);T$16,G,L;D	L,L;C$8466160,M;A	M,(F)(L);T$16,G,J;C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C	32(E),F;A	48a,G;T$28,G,L;D	L,L;C$24013385,M;A	M,(F)(L);T$32,G,L;D	L,L;C$8743176,M;A	M,(F)(L);T$32,G,J;C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C	32(E),F;A	48a,G;T$44,G,G;D	G,G;C$24013374,L;A	L,(F)(G);A	52a,J;D	J,G;C$8906442,L;A	L,(F)(G);C$2,H;C E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
C	m+0(FP),E
A	40(E),F;N	F,a0;C E,8a;O ·gcasmFwdFn9008(SB)
C	m+0(FP),E
A	40(E),H;N	H,a0
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn11006(SB)
C	m+0(FP),J
A	40(J),F;U	F,a1;a0:
Y(X)
a1:A	48a,E;A	E,80(J)
Y(X)

TEXT ·Fn9580(SB),$80-16
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),G;K$28,H,L;D	L,L;A(G)(L),L;N	L,a4;K$16,H,L;D	L,L;A(G)(L),L;K$40,L,M;D	M,M;Z(G)(M),M;U	M,a3;K$32,L,E;P$10,M;j	a0;D	E,H;A(G)(H),H;K$8,H,E;a0:D	E,E;C(G)(E),E;T$392,E,E;r$5,E;AS	a1;C	·_consts+400(SB),H;K	E,H,E;D	E,E;Z(G)(E),E;R	a2;a1:C$2,E;a2:K$8,J,H;D	H,H;A	E,(G)(H)
Y(X)
a3:C	f,H;C$8726495,J;C	f,F;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5
Y(X)
a4:C E,8a;O ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;U	H,a6;a5:
Y(X)
a6:
Y(X)

TEXT ·Fn9672(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
C	32(E),F;N	H,a2;K$4,J,G;D	G,G;Z(F)(G),G;AL$6,G,a0;C	f,H;R	a7;a0:D	J,G;A(F)(G),L;T$1,L,M;A	M,(F)(G);P$1,L;w	a1;C	f,H;R	a7;a1:C	J,H;C E,8a;A H,16a;O ·gcasmFwdFn13315(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4;C	f,E
A E,r0+16(FP)
Y(X)
a2:D	H,G;A(F)(G),H;K$24,H,G;D	G,G;A(F)(G),F;U	F,a3;C E,8a;S(H,J),16a;O ·gcasmFwdFn11622(SB);A 24a,E
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),H;R	a6;a3:
A	J,l1+12(FP)
A	H,68a;K$8,H,H;C E,8a;A H,16a;O ·gcasmFwdFn13804(SB)
C	m+0(FP),J
A	40(J),F;U	F,a5;a4:C	f,E
A E,r0+16(FP)
Y(X)
a5:C	32(J),H;A	68a,J;K$16,J,F;D	F,F;C$775,G;A	G,(H)(F);K$8,J,J;D	J,J
A	l1+12(FP),F
A	F,(H)(J);a6:C	·_consts+264(SB),J;A(H)(J),H;P$0,H;CSETM	NE,H;a7:C	H,E
A E,r0+16(FP)
Y(X)

TEXT ·Fn9753(SB),$80-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;C E,8a;S(H,J),16a;A F,24a;O ·gcasmFwdFn9764(SB)
C	m+0(FP),E
A	40(E),G;N	G,a2;C	32(E),F
A	l0+8(FP),G
K$24,G,L;D	L,L;A(F)(L),J;U	J,a0
A	l2+16(FP),H
K$16,H,M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	ab;K	F<<4,M,F;t(F),(F,z);C	Ty12(SB),M;r	M,F;j	aa;C	L,64a;C(z),F;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;C	64a,G;A	f,(F)(G)
A	l0+8(FP),G
R	a1;a0:K$28,G,L;D	L,L;A(F)(L),J;U	J,a1
A	l2+16(FP),H
K$16,H,M;D	M,M;A(F)(M),F;t	56(E),(M,Q);r	Q,F;AF	a9;K	F<<4,M,F;t(F),(F,z);C	Ty12(SB),M;r	M,F;j	a8;C	L,64a;C(z),F;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a2;C	32(E),F;C	64a,G;A	f,(F)(G)
A	l0+8(FP),G
a1:
A	l1+12(FP),L
P$64,L;Ad	a5;K$40,G,L;D	L,L;A(F)(L),J;K$44,G,G;D	G,G;A(F)(G),G;P	J,G;w	a4
A	l2+16(FP),H
K$16,H,G;D	G,G;A(F)(G),F;t	56(E),(G,M);r	M,F;AF	a7;K	F<<4,G,F;t(F),(F,z);C	Ty12(SB),G;r	G,F;j	a6;C	L,64a;C(z),F;O(F)
C	m+0(FP),F
A	40(F),G;U	G,a3;a2:
Y(X)
a3:C	32(F),F;C	64a,L;a4:C	f,(F)(L);a5:
Y(X)
a6:C	F,E;C	G,H;C	Ty2(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:C	F,E;C	M,H;C	Ty2(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);AT$0

TEXT ·Fn982(SB),$64-12
I
C m+0(FP),E
A l0+8(FP),H
C	32(E),J;T$8,H,F;D	F,G;A(J)(G),L;U	L,a0;C	G,48a;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn1045(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J;C	48a,F;A	f,(J)(F)
A	l0+8(FP),H
a0:T$16,H,F;D	F,F;A(J)(F),G;U	G,a3;K$4,G,L;D	L,L;A(J)(L),L;AP$6,L,a2;D	G,M;A(J)(M),Q;T$1,Q,V;A	V,(J)(M);P$1,Q;j	a2;C	F,48a;AL$7,L,a1;C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),J
A	l0+8(FP),H
C	48a,F;R	a2;a1:C	G,H;C E,8a;A H,16a;O ·gcasmFwdFn11415(SB)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),J
A	l0+8(FP),H
C	48a,F;a2:A	f,(J)(F);a3:C E,8a;A H,16a;O ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4
Y(X)
a4:
Y(X)

TEXT ·Fn9853(SB),$80-12
I
C m+0(FP),E
A l0+8(FP),H
A	80(E),F;A	96(E),G;T	G,F,G;P$65536,G;AO	a0;O Hp2(SB);R	a7;a0:
C	E,m+0(FP)
A	H,l0+8(FP)
C	32(E),G;T$32,F,F;A	F,80(E);D	H,F;A(G)(F),F;A	F,60a;K$4,F,L;D	L,L;A(G)(L),M;U	M,a1;C	L,64a;R	a3;a1:K$12,F,J;D	J,J;A(G)(J),H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	60a,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
A	l0+8(FP),H
C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),J
A	80(J),F;K$32,F,F;A	F,80(J)
Y(X)
a2:
A	l0+8(FP),H
C	G,L;C	F,G;A	60a,F;a3:K$12,F,Q;D	Q,Q;K$8,F,V;D	V,V;K$16,F,d;D	d,d;A(G)(d),d;t	56(E),(W,c);A(G)(Q),Q;A(G)(V),G;r	c,d;AF	a6;K	d<<4,W,V;t(V),(V,z);C	Ty3(SB),d;r	d,V;j	a5;C(z),J;T$1,M,F;AQ	G,Q,F,H;O(J)
C	m+0(FP),E
A	40(E),J;N	J,a4;C	32(E),F;C	64a,G;A(F)(G),L;T$1,L,M;A	M,(F)(G);P$1,L;j	a2;C	F,G;A	60a,F;R	a1;a4:
Y(X)
a5:C	V,E;C	d,H;C	Ty2(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn9890(SB),$64-20
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A	80(E),G;A	96(E),L;T	L,G,L;P$65536,L;Ar	a0;C	32(E),L;T$32,G,G;A	G,80(E);K$12,H,G;D	G,G;A(L)(G),M;P$0,M;AR	a2
C	E,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	F,l2+16(FP)
C	G,48a;C	f,Q;R	a3;a0:O Hp2(SB);a1:AT$0;R	a1;a2:A	80(E),H;K$32,H,H;A	H,80(E)
Y(X)
a3:D	H,V;A(L)(V),V;K	Q<<2,V,V;D	V,V;A(L)(V),V;D	V,V;A(L)(V),V;U	V,a6;A	Q,44a;R	a5;a4:
A	l0+8(FP),H
A	l1+12(FP),J
A	44a,Q;C	G,V;C	F,L
A	l2+16(FP),F
C	48a,G;a5:D	V,M;t	56(E),(d,W);A	F,c;A(L)(M),L;r	W,c;AF	a9;K	c<<4,d,M;t(M),(M,z);C	Ty12(SB),d;r	d,M;j	a8;A	V,40a;C(z),F;C	J,H;C	L,J;O(F)
C	m+0(FP),E
A	40(E),F;N	F,a7;C	32(E),F;A	40a,G;K$8,G,G;D	G,G;A(F)(G),G;N	G,a4;C	48a,G;A(F)(G),M
A	l0+8(FP),H
A	l1+12(FP),J
A	44a,Q;C	F,L
A	l2+16(FP),F
a6:K$1,Q,Q;P	Q,M;AV	a3;R	a2;a7:
Y(X)
a8:C	M,E;C	d,H;C	Ty2(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);AT$0

TEXT ·Fn9923(SB),$80-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
k(E),AN;N	J,a0;C	32(E),G;K$4,H,L;D	L,L;A(G)(L),J;a0:
C	E,m+0(FP)
A	J,68a;C$12,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),J
C	32(J),J;D	E,F
A	l2+16(FP),G
A	G,(J)(F)
A	l0+8(FP),F
K$12,F,G;D	G,G;A(J)(G),L;N	L,a1;K$4,E,H;D	H,H;C	f,(J)(H);D	F,H;A	E,(J)(H);K$4,F,H;D	H,H;A	E,(J)(H);R	a2;a1:K$4,E,H;D	H,H;A	68a,M;A	M,(J)(H);K$8,M,H;D	H,H;A(J)(H),M;K$8,E,Q;D	Q,Q;A	M,(J)(Q);P$0,M;AB	NE,M,F,F;K$4,F,F;D	F,F;A	E,(J)(F);A	E,(J)(H);a2:K$1,L,H;A	H,(J)(G);C$1,E
A E,r0+24(FP)
Y(X)

TEXT ·Fn9996(SB),$96-28
I
C m+0(FP),E
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),F
A l3+20(FP),G
A l4+24(FP),L
k(E),AN;C$16,H;C E,8a;A H,16a;O ·gcasmFwdFn38022(SB);A 24a,E
C	m+0(FP),J
C	32(J),F;K$8,E,G;D	G,G;C	G,80a
A	l4+24(FP),L
A	L,(F)(G);K$4,E,M;D	M,M
A	l3+20(FP),Q
A	Q,(F)(M)
A	l0+8(FP),M
K$4,M,M;D	M,M;A(F)(M),H;U	H,a1;A	E,68a;C	M,72a;K$4,H,Q;D	Q,Q;A(F)(Q),Q;U	Q,a0;D	H,Q;A(F)(Q),F;U	F,a0;A	H,64a;C	J,E;C	F,H;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB);A	68a,E;A	64a,H
C	m+0(FP),J
C	80a,G
A	l4+24(FP),L
C	72a,M;a0:C	J,E;C E,8a;A H,16a;O ·gcasmFwdFn38023(SB)
C	m+0(FP),E
C	32(E),F;A	68a,E
C	m+0(FP),J
C	80a,G
A	l4+24(FP),L
C	72a,M;a1:K$12,E,Q;D	Q,Q
A	l2+16(FP),V
A	V,(F)(Q);D	E,Q
A	l1+12(FP),H
A	H,(F)(Q);A	E,(F)(M);N	L,a2;C	J,E;C$9357596,J;C E,8a;S(H,J),16a;O ·gcasmFwdFn38006(SB);A 24a,E;U	E,a2
C	m+0(FP),E
C	32(E),E;C	80a,H;C$1,J;A	J,(E)(H);a2:
Y(X)

DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb47ae140000000+0(SB)/8,$0x3fb47ae140000000
GLOBL ·gcf64_3fb47ae140000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fdae147a0000000+0(SB)/8,$0x3fdae147a0000000
GLOBL ·gcf64_3fdae147a0000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40d0000000000000+0(SB)/8,$0x40d0000000000000
GLOBL ·gcf64_40d0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf747ae147ae147b+0(SB)/8,$0xbf747ae147ae147b
GLOBL ·gcf64_bf747ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf32_42c80000+0(SB)/4,$0x42c80000
GLOBL ·gcf32_42c80000(SB),RODATA|NOPTR,$4
DATA ·gcf64_41671547652b82fe+0(SB)/8,$0x41671547652b82fe
GLOBL ·gcf64_41671547652b82fe(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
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
DATA ·gcf64_3fe62e42fefa39ef+0(SB)/8,$0x3fe62e42fefa39ef
GLOBL ·gcf64_3fe62e42fefa39ef(SB),RODATA|NOPTR,$8
TEXT ·Fn35695_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn35695(SB),E
C E,ret+0(FP)
Y
TEXT ·Fn3915_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn3915(SB),E
C E,ret+0(FP)
Y
