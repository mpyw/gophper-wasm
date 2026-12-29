//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp25 ·gcasmH25
#define Hp27 ·gcasmH27
#define Hp301 ·gcasmH301
#define Hp51 ·gcasmH51
#define Tbnd ·gcasmTrapBounds
#define Tsig ·gcasmTrapIndirectSig
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty10 ·gcasmType10
#define Ty11 ·gcasmType11
#define Ty12 ·gcasmType12
#define Ty13 ·gcasmType13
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
#define F R3
#define G R4
#define H R1
#define I ADD
#define J R5
#define K R2
#define L R6
#define M NO_LOCAL_POINTERS
#define N CBNZW
#define O CALL
#define P R7
#define Q CMPW
#define R JMP
#define S R8
#define T R10
#define U SUB
#define V STPW
#define W CBZW
#define X R9
#define Y MOVBU
#define Z R11
#define c R30
#define d RET
#define f ZR
#define g R12
#define j BNE
#define k MOVB
#define l R13
#define n R26
#define q R14
#define r R16
#define s R15
#define t FMOVD
#define u R19
#define v CMP
#define w R21
#define y R20
#define z R17
#define AA BEQ
#define AB AND
#define AC LDP
#define AD CMNW
#define AE R22
#define AF CSEL
#define AG MOVHU
#define AH EOR
#define AI R23
#define AJ UBFX
#define AK BHS
#define AL FMOVS
#define AM RORW
#define AN R24
#define AO ORR
#define AP R25
#define AQ TBNZ
#define AR BGT
#define AS BHI
#define AT CSET
#define AU TBZ
#define AV WORD
#define AW FMULS
#define AY FSUBS
#define AZ FADDS
#define Aa FCMPD
#define Ac MOVH
#define Ad BLE
#define Af HINT
#define Ag TSTW
#define Ah SCVTFWD
#define Aj BGE
#define Ak LSL
#define Al SCVTFD
#define Am BLO
#define An BLT
#define Aq UBFIZ
#define Ar R27
#define As FADDD
#define At BLS
#define Au MULW
#define Av FCVTZSDW
#define Aw LSR
#define Ay MSUBW
#define Az FCMPS
#define BA FMULD
#define BB MUL
#define BC ASR
#define BD FSUBD
#define BE MADDW
#define BF SDIVW
#define BG FDIVS
#define BH SBFX
#define BI FDIVD
TEXT ·Fn10027(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,76a;U$16,J,F;C	F,80(E);U$8,J,L;D	L,L;A	f,(G)(L);A	·_consts+672(SB),P;Y(G)(P),P;AQ$1,P,a0;A$2,H;A$9573760,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	32(G),E;A$2,H;R	a3;a0:A	L,80a;I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$8,J,J;C	J,(G)(L);A$8784403,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:AD$1,E;AA	a4;A	32(G),E;A	·_consts+688(SB),H;A$1,K;k	K,(E)(H);A	80a,H;Y(E)(H),H;A	H,K;AB$1,H,H;A	·_consts+696(SB),F;k	H,(E)(F);AJ$2,K,$1,H;A	·_consts+704(SB),F;k	H,(E)(F);AJ$1,K,$1,H;A	·_consts+712(SB),K;k	H,(E)(K);A$3,H;a3:
C	l1+12(FP),K
I$8,K,K;D	K,K;C	H,(E)(K);a4:C	76a,E;C	E,80(G)
d(c)

TEXT ·Fn10080(SB),$160-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,88a;U$32,G,J;C	J,124a;C	J,80(E);D	K,K;C(F)(K),K;I$4,K,L;D	L,L;C(F)(L),L;I$8,K,P;D	P,P;U$48,G,S;U$36,G,X;D	X,X;D	L,T;t	T,F1;VCNT	V1.B8,V1.B8;VUADDLV	V1.B8,V1;t	F1,T;C(F)(P),H;C	S,80(E);C	f,(F)(X);Q$1,T;j	a4;C	K,112a;C	H,120a;A	X,144a;RBITW	L,L;CLZW	L,L;Q$1,L;Ad	a1;U$2,L,P;Q$1,P;At	a0;Q$4,L;j	a4;A	·_consts+728(SB),K;C(F)(K),K;C	K,128a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	88a,K;U$36,K,G;C	128a,H;C	120a,K;A	E,F
A	m+0(FP),E
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn9889(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;C	112a,K;C	124a,J;A	144a,X;R	a4;a0:A	·_consts+736(SB),K;C(F)(K),K;C	K,132a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	88a,K;U$36,K,G;C	132a,H;C	120a,K;A	E,F
A	m+0(FP),E
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn9889(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;C	112a,K;C	124a,J;A	144a,X;R	a4;a1:A E,8a;O ·gcasmFwdFn9867(SB);C 16a,E;C	E,108a;A$9582906,H;C	120a,K;A	E,F;A$-1,G
A	m+0(FP),E
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn9870(SB)
A	m+0(FP),E
A	32(E),H;A	·_consts+744(SB),K;C(H)(K),K;D	K,K;C(H)(K),K;W	K,a2;C	K,96a;C	108a,K;I$4,K,K;D	K,K;C(H)(K),K;C	K,92a;I$4,K,K;D	K,K;C(H)(K),H;A E,8a;C H,16a;O ·Fn37968(SB);C 24a,E;C	E,84a
A	m+0(FP),K
A	32(K),F;C	96a,G;R	ah;a2:A	f,K;a3:A	144a,F;C	K,(H)(F);C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn9868(SB)
A	m+0(FP),E
A	32(E),F;C	112a,K;C	124a,J;A	144a,X;a4:C(F)(X),H;C	H,100a;C	J,80(E);I$4,H,H;D	H,H;A	H,144a;C(F)(H),H;D	K,K;A	K,136a;Ah	H,F0;A E,8a;t F0,16a;O ·gcasmFwdFn37884(SB);t 24a,F0
A	m+0(FP),E
A	32(E),H;A	136a,K;C(H)(K),K;Aa	F0,F0;AA	a5;A	f,L;R	a8;a5:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	a6;A$-2147483648,L;R	a8;a6:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	a7;A$2147483647,L;R	a8;a7:Av	F0,L;a8:A	·_consts+720(SB),P;I	L<<3,P,L;D	L,L;C(H)(L),L;C	88a,P;U$12,P,S;D	S,S;C	L,(H)(S);U$16,P,L;D	L,L;C	K,(H)(L);U$16,P,J;A$2,H;A$10,K;A	f,F;A$9498129,G;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn9927(SB)
A	m+0(FP),E
C	40(E),L;N	L,ae;A	32(E),K;A	144a,F;C(K)(F),K;U$1,K,F;Q$1,F;AS	a9;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn10087(SB)
A	m+0(FP),K
C	40(K),F;N	F,ae;R	ag;a9:Ah	K,F0;A E,8a;t F0,16a;O ·gcasmFwdFn37884(SB);t 24a,F0;Aa	F0,F0;AA	aa;A	f,L;R	ad;aa:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	ab;A$-2147483648,L;R	ad;ab:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	ac;A$2147483647,L;R	ad;ac:Av	F0,L;ad:
A	m+0(FP),E
A	32(E),P;A	·_consts+720(SB),S;I	L<<3,S,L;D	L,L;C(P)(L),L;C	124a,J;D	J,S;C	L,(P)(S);A$2,H;A$10,K;A	f,F;A$9476897,G;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn9927(SB)
A	m+0(FP),L
C	40(L),P;W	P,af;ae:
d(c)
af:A	L,K;ag:C	88a,E;C	E,80(K)
d(c)
ah:D	G,J;C(F)(J),J;I$32,J,L;D	L,L;C(F)(L),L;Q	L,E;j	ai;C	G,104a;C	J,116a;I$28,J,G;D	G,G;C(F)(G),G;C	92a,J;D	J,J;C(F)(J),J;I$16,G,L;D	L,L;C(F)(L),F;I$20,G,H;A	K,E;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,aj;C	84a,E;A	G,K;C	104a,G;A	J,F;C	116a,J;ai:I$8,G,G;D	G,G;C(F)(G),G;N	G,ah;A	K,E;A	J,K;A	F,H;R	a3;aj:A	G,E;C	116a,K;A	J,H;R	a3

TEXT ·Fn10150(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,76a;U$32,J,F;C	F,80(E);U$8,J,L;D	L,L;A$2,P;A	P,(G)(L);A	·_consts+672(SB),P;Y(G)(P),P;AQ$0,P,a0;D	F,J;A$8690115,L;C	L,(G)(J);A$2,H;A$9565637,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),G
C	40(G),J;W	J,a9;R	a1;a0:
C	K,l1+12(FP)
A	L,80a;I$28,H,L;D	L,L;C(G)(L),H;U$16,J,L;D	L,L;U$8,J,P;C	P,(G)(L);U$16,J,F;A$8784403,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:AD$1,E;AA	a9;A	32(G),E;A	80a,H;C(E)(H),H;AU$31,H,a3;A	f,H;R	a7;a3:A	·_consts+752(SB),K;C(E)(K),K;N	K,a4;A	f,H;R	a7;a4:I$4,K,F;D	F,F;C(E)(F),F;Q	H,F;AS	a5;A	f,H;R	a7;a5:MVN	H,H;I	F,H,H;Q	H,F;AS	a6;A	f,H;R	a7;a6:I$12,K,F;D	F,F;C(E)(F),F;I$8,K,K;D	K,K;C(E)(K),K;BE	K,F,H,H;a7:W	H,a9;I$72,H,H;D	H,H;C(E)(H),H
C	l1+12(FP),K
D	K,F;C	H,(E)(F);I$4,H,F;D	F,F;Y(E)(F),F;AU$6,F,a8;I$8,K,H;D	H,H;A$6,K;C	K,(E)(H);R	a9;a8:D	H,H;C(E)(H),F;I$1,F,F;C	F,(E)(H);I$8,K,H;D	H,H;A$262,K;C	K,(E)(H);a9:C	76a,E;C	E,80(G)
d(c)

TEXT ·Fn1028(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,64a;U$16,G,J;C	J,80(E);I$28,H,L;D	L,L;C(F)(L),L;W	L,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;W	K,a6;R	a4;a0:
C	K,l1+12(FP)
C	J,76a;I$16,H,H;D	H,H;C(F)(H),H;C	H,72a;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;A	32(H),G
C	l1+12(FP),J
I$8,J,L;D	L,L;A$775,P;C	P,(G)(L);D	J,J;C	E,(G)(J);C	72a,J;U$16,J,L;D	L,L;C(G)(L),P;N	P,a1;C	E,68a;A	L,80a;U$8,J,F;D	F,F;C(G)(F),F;U$12,J,J;D	J,J;C(G)(J),K;A	H,E;A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn1051(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a4;A	32(F),G;A	80a,J;C	E,(G)(J);A	F,H;A	E,P;C	68a,E;a1:C	76a,F;D	F,J;C	P,(G)(J);I$4,P,J;D	J,J;Y(G)(J),J;AU$6,J,a2;A$6,K;R	a3;a2:D	P,J;C(G)(J),L;I$1,L,L;C	L,(G)(J);A$262,K;a3:C	64a,J;U$8,J,J;D	J,J;C	K,(G)(J);A	·_consts+96(SB),J;C(G)(J),J;I$92,J,J;D	J,J;C(G)(J),K;A	E,G;A	H,E;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13286(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a5;a4:
d(c)
a5:A	G,H;a6:C	64a,E;C	E,80(H)
d(c)

TEXT ·Fn10402(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;Q$2,J;AK	a6;I$16,H,L;D	L,L;C(G)(L),L;N	J,a0;A	f,H;A	f,G;R	a4;a0:I$56,H,J;D	J,J;Y(G)(J),J;I$48,H,H;Q$6,J;j	a1;D	H,J;C(G)(J),G;A	G,H;A	f,G;R	a4;a1:Q$1,J;j	a2;A	f,H;A	f,G;R	a4;a2:Q$7,J;j	a3;D	H,J;C(G)(J),G;A	f,H;R	a4;a3:C	L,80a;C	H,84a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a8;W	E,a5;C	80a,L;A	E,H;A	f,G;A	F,E;a4:U$24,L,J;A	H,K;A	G,F;A	J,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1860(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;N	G,a8
d(c)
a5:A	F,E;A$9,H;A$1,K;A$27,F;C	84a,G;R	a7;a6:A	f,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;A$1,H;A	f,K;A	f,F;A	f,G;a7:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a8
d(c)
a8:
d(c)

TEXT ·Fn10457(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,64a;U$32,J,F;C	F,80(E);U$12,J,L;D	L,L;C	f,(G)(L);U$16,J,L;D	L,L;C	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$4,J,P;C	P,(G)(L);U$28,J,L;D	L,L;U$8,J,P;C	P,(G)(L);U$24,J,L;D	L,L;U$12,J,P;C	P,(G)(L);U$20,J,L;D	L,L;U$16,J,J;C	J,(G)(L);A$8527519,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;AD$1,E;AA	a2;A	32(G),J;C	64a,L;U$8,L,L;D	L,L;C(J)(L),L;D	L,L;C(J)(L),H;A	·_consts+760(SB),L;C(J)(L),F;A	G,E;A$8399737,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;W	E,a2;C	E,68a;A	32(G),J;C	64a,L;U$4,L,L;D	L,L;C(J)(L),L;D	L,L;C(J)(L),H;A	·_consts+768(SB),L;C(J)(L),F;A	G,E;A$8401704,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a1;a0:
d(c)
a1:W	E,a2;A	32(G),E;C	68a,H;D	H,H;C(E)(H),H
C	l1+12(FP),K
I$8,K,K;D	K,K;Q$0,H;A$3,H;A$2,F;AF	NE,H,F,H;C	H,(E)(K);a2:C	64a,E;C	E,80(G)
d(c)

TEXT ·Fn10468(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$16,J,F;C	F,80(E);I$28,H,L;D	L,L;C(G)(L),H;U$12,J,L;D	L,L;U$8,J,P;C	P,(G)(L);D	F,L;U$4,J,J;C	J,(G)(L);A$8635180,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a9;AD$1,E;j	a0;C	68a,K;R	ab;a0:A	32(G),J
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;U$32,L,L;D	L,L;C(J)(L),L;W	L,a8;D	L,P;C(J)(P),P;W	P,a8;I$14,L,L;D	L,L;Y(J)(L),L;Q$1,L;AA	a7;C	68a,K;U$8,K,F;D	F,F;C(J)(F),F;N	F,a1
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(J)(E);R	ab;a1:C	P,76a;U$4,K,K;D	K,K;I$28,P,F;D	F,F;A	F,80a;C(J)(F),H;C(J)(K),K;C	K,72a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	72a,H;W	H,a2;D	H,F;Y(K)(F),F;N	F,a3;a2:A	80a,H;C	f,(K)(H);R	a4;a3:A E,8a;C H,16a;O ·gcasmFwdFn37993(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	80a,G;C	E,(F)(G);W	E,a5;A	K,E;A	F,K;a4:A	f,H;R	a6;a5:C	76a,G;I$8,G,H;A	K,E;A$14,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),G
A	32(G),K;A	G,E;A$-1,H;a6:
C	l1+12(FP),F
I$8,F,F;D	F,F;Q$0,H;A$2,H;A$3,G;AF	NE,H,G,H;C	H,(K)(F);C	68a,K;A	E,G;R	ab;a7:A	G,E;A	f,H;A$9049254,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a9;C	68a,K;R	ab;a8:A	G,E;A$8521288,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),F
C	40(F),G;W	G,aa;a9:
d(c)
aa:C	68a,K;A	F,G;ab:C	K,80(G)
d(c)

TEXT ·Fn10734(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	af;a0:
A	E,m+0(FP)
U$32,F,F;A	32(E),G;C	F,80(E);N	H,a1;A$1,K;R	a6;a1:D	H,F;C(G)(F),F;N	F,a2;A$1,K;R	a6;a2:A	·_consts+784(SB),J;Y(G)(J),J;Q$1,J;j	a5;A	·_consts+792(SB),J;C(G)(J),J;W	J,a5;W	K,a3;A$64,L;R	a4;a3:A$63,L;a4:D	J,P;C(G)(P),P;Q	P,L;AA	a5;I	L<<3,J,J;I$8,J,J;D	J,J;A(G)(J),L;I$1,L,L;A	L,(G)(J);a5:I$4,H,J;D	J,J;C(G)(J),J;I$44,J,J;D	J,J;C(G)(J),G;AC	56(E),(J,L);v	L,G;AK	ae;I	G<<4,J,G;AC(G),(G,n);A	Ty0(SB),J;v	J,G;j	ad
C	H,l0+8(FP)
C	F,48a;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a7;A	32(F),G;A	·_consts+776(SB),J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	ac;I	G<<4,J,G;AC(G),(G,n);A	Ty1(SB),H;v	H,G;j	ab;C	E,44a;A(n),K;A	F,E;C	48a,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),G
C	l0+8(FP),H
C	44a,K;a6:A	·_consts+776(SB),F;C(G)(F),F;AC	56(E),(G,J);v	J,F;AK	aa;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a9;C	K,52a;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:C	80(K),H;I$32,H,H;C	H,80(K);C	52a,E
C E,r0+16(FP)
d(c)
a9:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn10738(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),L;U	L,J,L;A	32(E),P;Q$65536,L;Aj	a0;O Hp25(SB);R	ag;a0:U$32,J,J;C	J,80(E);N	H,a1;A$1,H;R	a8;a1:D	H,J;C(P)(J),J;N	J,a2;A$1,H;R	a8;a2:D	J,L;C(P)(L),L;N	L,a3;A$1,H;R	a8;a3:
A	E,m+0(FP)
I$24,J,S;D	S,S;C(P)(S),S;N	S,a4;I$88,J,J;D	J,J;C(P)(J),H;I$556,H,J;D	J,J;C(P)(J),J;I$4,J,J;D	J,J;C(P)(J),J;AC	56(E),(L,P);v	P,J;AK	af;I	J<<4,L,J;AC(J),(J,n);A	Ty3(SB),L;v	L,J;j	ae;A(n),J;A$2030,K;A$9431854,F;A$9052991,G;O(J)
A	m+0(FP),J
C	40(J),L;N	L,a5;A$1,H;R	a9;a4:I$88,J,F;D	F,F;C(P)(F),H;I$556,H,F;D	F,F;C(P)(F),F;D	F,F;C(P)(F),F;AC	56(E),(G,P);v	P,F;AK	ad;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	ac;C	J,36a;C	L,32a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;C	32a,G;I$136,G,G;D	G,G;C(F)(G),H;I$556,H,G;D	G,G;C(F)(G),G;D	G,G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	ab;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	aa;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	32(K),H;C	36a,F;I$36,F,G;D	G,G;C(H)(G),G;N	G,a7;A	K,E;A	f,H;R	a8;a7:I$40,F,F;D	F,F;A$1,G;k	G,(H)(F);A	K,E;A	f,H;a8:A	E,J;a9:C	80(J),K;I$32,K,K;C	K,80(J);A	H,E
C E,r0+16(FP)
d(c)
aa:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	J,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn10820(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;N	K,a0;A$-2,H;R	a6;a0:A	32(E),F;D	H,H;C(F)(H),G;D	G,J;Y(F)(J),L;Q$250,L;At	a8;Q$251,L;AA	a7;Q$252,L;j	a2;Q$3,K;AK	a1;A$-2,H;R	a6;a1:I$3,G,K;C	K,(F)(H);I$1,G,H;D	H,H;AG(F)(H),E
A E,r0+16(FP)
d(c)
a2:Q$253,L;j	a4;Q$4,K;AK	a3;A$-2,H;R	a6;a3:I$4,G,K;C	K,(F)(H);I$1,G,H;D	H,H;AG(F)(H),H;I$3,G,K;D	K,K;Y(F)(K),K;AO	K<<16,H,E
A E,r0+16(FP)
d(c)
a4:Q$9,K;AK	a5;A$-2,H;R	a6;a5:I$9,G,K;C	K,(F)(H);I$1,G,H;D	H,H;D(F)(H),H;a6:A	H,E
A E,r0+16(FP)
d(c)
a7:I$1,G,K;C	K,(F)(H);A$-1,E
A E,r0+16(FP)
d(c)
a8:I$1,G,K;C	K,(F)(H);Y(F)(J),E
A E,r0+16(FP)
d(c)

TEXT ·Fn10860(SB),$160-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),T;C	96(E),Z;U	Z,T,Z;Q$65536,Z;Aj	a0;O Hp25(SB);R	a8;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
A	32(E),Z;U$32,T,T;C	T,80(E);D	H,T;C(Z)(T),T;I$4,H,g;D	g,g;C(Z)(g),F;I$788,H,g;D	g,g;C(Z)(g),G;I$136,H,g;D	g,g;C(Z)(g),J;D	T,g;C(Z)(g),P;C	P,124a;I$4,T,g;D	g,g;C(Z)(g),S;I$700,H,L;A	K,H;A	T,K;A$10,X;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;C X,48a;O ·gcasmFwdFn10846(SB);C 56a,E
A	m+0(FP),T
C	40(T),Z;N	Z,a1;N	E,a4;A	32(T),F
C	l1+12(FP),G
D	G,J;A	·_consts+800(SB),L;C(F)(L),L;AC	56(T),(P,S);C(F)(J),F;v	S,L;AK	a7;I	L<<4,P,L;AC(L),(E,n);A	Ty4(SB),H;v	H,E;j	a6;A	J,136a;A(n),K;I$1,F,H;A	T,E;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	32(K),G
C	l1+12(FP),J
I$12,J,L;D	L,L;C	E,(G)(L);A	136a,P;C(G)(P),F;W	F,a3;A	G,144a;A	L,128a;A	E,H;A	K,E;C	124a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),K
A	144a,G
C	l1+12(FP),J
A	128a,L;A	136a,P;a3:C(G)(L),H;C(G)(P),F;I	F,H,H;D	H,H;k	f,(G)(H);C(G)(P),H;I$16,J,F;D	F,F;C	H,(G)(F);A	f,E;R	a5;a4:A	T,K;A$1,E;a5:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+16(FP)
d(c)
a6:A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn10941(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),H;I$16,K,F;D	F,F;C(H)(F),F;Q$3,F;j	a2;I$20,K,F;D	F,F;AG(H)(F),F;I$22,K,K;D	K,K;Y(H)(K),K;A$27745,G;AH	F,G,G;A$108,J;AH	K,J,J;AO	G,J,G;W	G,a1;A$24946,G;AH	F,G,F;A$119,G;AH	K,G,K;AO	F,K,K;W	K,a0;A$-1,E;R	a8;a0:A$3,E;R	a6;a1:A	f,E;R	a6;a2:Q$5,F;j	a4;I$20,K,F;D	F,F;C(H)(F),F;I$24,K,K;D	K,K;Y(H)(K),K;A$1768125281,G;AH	F,G,F;A$105,G;AH	K,G,K;AO	F,K,K;W	K,a3;A$-1,E;R	a8;a3:A$2,E;R	a6;a4:Q$7,F;j	a7;I$20,K,F;D	F,F;C(H)(F),F;I$23,K,K;D	K,K;C(H)(K),K;A$1663922030,G;AH	F,G,F;A$1819440227,G;AH	K,G,K;AO	F,K,K;W	K,a5;A$-1,E;R	a8;a5:A$1,E;a6:A	·_consts+808(SB),K;A	E,(H)(K);A	f,E;R	a8;a7:A$-1,E;a8:
C E,r0+32(FP)
d(c)

TEXT ·Fn10957(SB),$48-8
M
A m+0(FP),E
A	32(E),H;A	·_consts+816(SB),K;Y(H)(K),K;N	K,a1;A	·_consts+824(SB),K;C(H)(K),F;N	F,a2;A	·_consts+832(SB),F;Y(H)(F),F;N	F,a0;A	·_consts+840(SB),F;C(H)(F),F;W	F,a5;A	·_consts+848(SB),G;C(H)(G),G;N	G,aa;N	F,a6;A	f,G;R	aa;a0:A	·_consts+880(SB),F;C(H)(F),F;C	F,(H)(K);A	·_consts+888(SB),K;C(H)(K),K;R	a4;a1:
d(c)
a2:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11074(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a3;A	32(H),H;A	·_consts+872(SB),K;Y(H)(K),K;AH$1,K,K;AD$1,E;AT	NE,E;Ag	E,K;j	a1;A	·_consts+616(SB),E;C(H)(E),K;AO$2,K,K;C	K,(H)(E);R	a1;a3:
d(c)
a4:A	·_consts+864(SB),F;C	K,(H)(F);a5:A	·_consts+824(SB),K;C(H)(K),K;W	K,a2;I$4,K,F;D	F,F;Y(H)(F),F;AQ$6,F,a2;D	K,K;C(H)(K),F;I$1,F,F;C	F,(H)(K);R	a2;a6:I$12,F,G;D	G,G;C(H)(G),G;W	G,a7;D	G,J;Y(H)(J),J;Q$1,J;j	a8;a7:I$32,F,F;D	F,F;C(H)(F),F;N	F,a6;R	a9;a8:I$104,G,F;D	F,F;C(H)(F),G;R	aa;a9:A	f,G;aa:C	G,(H)(K);A	·_consts+856(SB),K;A(H)(K),K;CMN$1,K;j	a4;A	·_consts+840(SB),K;C(H)(K),K;N	K,ab;A	f,K;R	a4;ab:I$12,K,F;D	F,F;C(H)(F),F;W	F,ac;D	F,G;Y(H)(G),G;Q$1,G;j	ad;ac:I$32,K,K;D	K,K;C(H)(K),K;N	K,ab;R	ah;ad:D	K,K;C(H)(K),K;N	K,ae;I$68,F,F;D	F,F;C(H)(F),F;I$20,F,F;D	F,F;C(H)(F),K;R	a4;ae:A	·_consts+456(SB),F;C(H)(F),F;W	F,af;I$24,K,F;D	F,F;Y(H)(F),F;Q$149,F;j	af;I$20,K,F;D	F,F;C(H)(F),F;N	F,af;A	·_consts+896(SB),F;C(H)(F),F;N	F,ag;af:I$20,K,F;D	F,F;C(H)(F),K;R	a4;ag:I$20,F,F;D	F,F;C(H)(F),K;R	a4;ah:A	f,K;R	a4

TEXT ·Fn11000(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a1;A	32(H),J
C	l1+12(FP),L
I$8,L,P;D	P,P;A$775,S;C	S,(J)(P);D	L,P;C	E,(J)(P)
C	l0+8(FP),P
D	P,S;C(J)(S),G;I$4,G,S;D	S,S;Y(J)(S),S;AQ$6,S,a0;D	G,S;C(J)(S),X;I$1,X,X;C	X,(J)(S);a0:A	H,E;A	L,H;A$8939413,K;A$4,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11554(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),L
I$4,L,L;D	L,L;A	L,80a;D(J)(L),J;AB$15,J,G
C	l1+12(FP),H
A$8922776,K;A$4,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J;A	80a,L;C(J)(L),G
C	l1+12(FP),H
A$8577833,K;A$5,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),L
I$8,L,L;D	L,L;C(J)(L),G
C	l1+12(FP),H
A$8798479,K;A$5,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),L
I$12,L,L;D	L,L;D(J)(L),G
C	l1+12(FP),H
A$8870184,K;A$10,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),L
I$20,L,L;D	L,L;D(J)(L),G
C	l1+12(FP),H
A$8870058,K;A$11,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),L
I$24,L,L;D	L,L;D(J)(L),G
C	l1+12(FP),H
A$9045880,K;A$11,F;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),J
C	40(J),J;W	J,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:
C	l1+12(FP),E
C E,r0+16(FP)
d(c)

TEXT ·Fn11021(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$16,H,F;D	F,F;C(K)(F),G;W	G,a0
C	H,l0+8(FP)
A	F,64a;D	H,J;C(K)(J),J;W	J,a5;I$8,H,L;D	L,L;C(K)(L),L;I	L<<2,G,G;R	a7;a0:I$20,H,F;D	F,F;C(K)(F),G;W	G,a1;A	F,64a;D	H,J;C(K)(J),L;W	L,a2;A	J,56a;A	f,H;A	f,G;R	a4;a1:
d(c)
a2:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	64a,F;C	f,(K)(F);R	a1;a3:C	48a,J;I$4,J,H;A	F,G;A	64a,F;a4:C	G,40a;C	H,48a;C(K)(F),F;I	F,H,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	40a,F;I$1,F,F;A	56a,G;C(K)(G),J;Q	F,J;AS	a3;A	64a,F;C(K)(F),G;R	a2;a5:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	64a,F;C	f,(K)(F)
C	l0+8(FP),H
R	a0;a6:U$1,F,J;C	52a,F;I$4,F,G;a7:C	J,44a;C	G,52a;D	G,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	44a,F;Q$1,F;j	a6;A	64a,F;C(K)(F),G;R	a5

TEXT ·Fn11036(SB),$96-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),J;C	J,68a;U$16,J,L;A	32(E),P;C	L,80(E);Q$2,F;AK	a1;N	F,a0;A	·_consts+128(SB),S;C(P)(S),S;R	a2;a0:D	K,X;Y(P)(X),X;A	·_consts+904(SB),T;I	X<<2,T,X;D	X,X;C(P)(X),S;R	a2;a1:
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	L,76a;A	F,H;A$1,K;A$24,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11465(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;C	E,72a;A	32(G),J;A	J,80a;I$16,E,L;D	L,L
C	l2+16(FP),F
C	F,(J)(L);I$8,E,L;D	L,L;A	f,(J)(L);D	E,L;A$94489280513,P;A	P,(J)(L);I$20,E,H;A	G,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,S
C	l2+16(FP),G
I	G,S,G;I$20,G,G;D	G,G;A	80a,P;k	f,(P)(G)
A	m+0(FP),E
C	l0+8(FP),H
C	l3+20(FP),G
C	68a,J;C	76a,L;a2:D	L,X;C	S,(P)(X);I$4,S,S;D	S,S;C(P)(S),S;AB$64,S,S;U$8,J,J;D	J,J;Q$0,S;A$6,S;A$262,X;AF	NE,S,X,S;C	S,(P)(J);A	L,K;A	G,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11035(SB)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:
d(c)
a4:C	68a,E;C	E,80(G)
d(c)

TEXT ·Fn11081(SB),$144-16
M
A m+0(FP),E
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a8;a0:A	32(E),J;U$16,G,L;C	L,80(E);A	·_consts+912(SB),P;t(J)(P),F1;Aa$(0.0),F1;j	a4
A	E,m+0(FP)
C	G,104a;A	·_consts+920(SB),P;C(J)(P),P;W	P,a1;AC	56(E),(F,J);v	J,P;AK	a7;I	P<<4,F,F;AC(F),(F,n);A	Ty4(SB),H;v	H,F;j	a6;C	L,108a;A(n),K;A$28087448,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),G;AD$1,E;j	a3;A	K,E;C	108a,L;A	G,J;C	104a,G;a1:U$8,G,P;D	P,P;A	f,(J)(P);D	L,L;A	f,(J)(L);C	80(E),S;U$16,S,X;C	X,80(E);Q$16,G;AA	a2;A	P,128a;A	L,120a;C	S,100a;U$8,S,G;D	G,G;A	G,112a;A	f,(J)(G);U$8,S,F;A	f,H;A$1000,K;A E,8a;C H,16a;A K,24a;C F,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),G
A	32(G),J;A	112a,L;A(J)(L),L;Aw$1,L,P;A$-8543223759426509416,S;UMULH	S,P,P;Aw$28,P,P;A$1000000000,S;MSUB	P,L,S,L;D	L,L;A$2199023256,S;BB	S,L,L;Aw$41,L,L;A	120a,S;A	P,(J)(S);A	128a,P;A	L,(J)(P);A	G,E;C	104a,G;A	S,L;C	100a,S;a2:C	S,80(E);A(J)(P),H;A(J)(L),K;A	·_consts+912(SB),F;Al	H,F2;t	·gcf64_412e848000000000(SB),F3;BI	F3,F2,F2;Al	K,F3;As	F3,F2,F1;t	F1,(J)(F);R	a4;a3:A	·_consts+912(SB),E;t(G)(E),F1;A	K,E;C	104a,G;a4:C	G,80(E);t	F1,F0
t F0,r0+8(FP)
d(c)
a5:t	f,F0
t F0,r0+8(FP)
d(c)
a6:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn11188(SB),$48-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A	·_consts+928(SB),F;C(K)(F),G;N	G,a7;A	·_consts+936(SB),F;C(K)(F),F;W	F,a6;I$8,F,G;D	G,G;C(K)(G),G;N	G,a3;A	·_consts+944(SB),E;C(K)(E),H;U$1,H,G;C	G,(K)(E);A	·_consts+952(SB),E;C(K)(E),E;Q	G,E;Am	a0;A	f,E;R	a2;a0:Q$8,G;AS	a1;Ak$2,H,E;I	E<<1,E,E;A$28009964,H;I	E,H,E;R	a2;a1:A	·_consts+960(SB),E;C(K)(E),E;Ak$2,H,H;I	H<<1,H,H;I	E,H,E;U$120,E,E;a2:D	F,H;A	f,(K)(H);A	·_consts+936(SB),H;C	E,(K)(H)
d(c)
a3:I$116,H,F;D	F,F;C(K)(F),F;W	F,a4;I$20,F,F;D	F,F;C(K)(F),K;R	a5;a4:A	f,K;a5:
A	E,m+0(FP)
A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11186(SB)
A	m+0(FP),K
C	40(K),K;W	K,a6
d(c)
a6:
d(c)
a7:U$1,G,E;C	E,(K)(F)
d(c)

TEXT ·Fn11259(SB),$160-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,100a;U$32,J,L;C	L,124a;C	L,80(E);I$28,H,L;D	L,L;C(G)(L),H;U$16,J,L;D	L,L;U$4,J,P;C	P,(G)(L);U$16,J,F;A$9223099,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;AD$1,E;AA	a4;A	32(G),J;A	·_consts+968(SB),L;C(J)(L),L;N	L,a0;A$28087856,L;a0:C	100a,P;U$4,P,S;D	S,S;A	S,144a;C(J)(S),H;C	H,120a;I$8,H,X;D	X,X;A(J)(X),T;CBNZ	T,a1;A	X,136a;C	L,108a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),J;A	136a,K;A(J)(K),T;C	120a,H;A	E,G;C	108a,L;C	100a,P;A	144a,S;a1:I$16,L,X;D	X,X;C(J)(X),X;I$12,L,L;D	L,L;C(J)(L),L;AO	T,L,L;I	L<<2,X,L;D	L,L;C(J)(L),L;AD$1,L;AA	a2;I	X,L,L;I$24,L,Z;D	Z,Z;C(J)(Z),Z;Q	H,Z;AA	ab;C	X,104a;A	T,128a;R	ac;a2:A	f,E;R	a5;a3:
d(c)
a4:C	100a,E;C	E,80(G)
d(c)
a5:W	E,a6;D	E,K;C(J)(K),K;R	a7;a6:A	f,K;a7:C	K,112a;C(J)(S),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11235(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),X;AD$1,E;AA	a9;C	112a,F;D	F,G;C(X)(G),G;A$23673504,J;Q	J,G;AA	a8;A$3,E;R	aa;a8:I$16,F,F;D	F,F;C(X)(F),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn13499(SB)
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),X;A$3,E;R	aa;a9:A	144a,T;C(X)(T),T;C	124a,S;D	S,Z;I$20,T,T;C	T,(X)(Z);A	K,E;C	112a,H;A	f,K;A$8,F;A$2,G;A$1,J;A$46,L;A$9439166,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;O ·gcasmFwdFn11192(SB)
A	m+0(FP),X
C	40(X),T;N	T,a3;A	32(X),E;A	X,K;A	E,X;A$2,E;aa:
C	l1+12(FP),H
I$8,H,H;D	H,H;C	E,(X)(H);A	K,G;R	a4;ab:A	L,E;R	a5;ac:I$16,L,g;D	g,g;A(J)(g),g;v	g,T;j	ad;W	Z,ad;I$16,Z,g;D	g,g;C(J)(g),F;I$16,H,g;D	g,g;C(J)(g),g;Q	F,g;j	ad;C	L,116a;I$20,Z,J;I$20,H,K;A	G,E;A	J,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,af;C	120a,H;C	116a,L;C	100a,P;A	144a,S;C	104a,X;A	128a,T;ad:I$12,L,L;D	L,L;C(J)(L),L;AD$1,L;AA	ae;I	X,L,L;I$24,L,Z;D	Z,Z;C(J)(Z),Z;Q	H,Z;j	ac;R	ab;ae:A	f,E;R	a5;af:C	100a,P;A	144a,S;C	116a,L;R	ab

TEXT ·Fn11286(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$4,H,J;D	J,J;C(G)(J),J;N	J,a0;A$-1,E;R	aa;a0:Q$3,K;AR	a4;N	K,a3;W	F,a2
A	E,m+0(FP)
C	F,l2+16(FP)
D	J,F;C(G)(F),F;I$82,H,K;A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn37915(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a1;A	f,E
C E,r0+24(FP)
d(c)
a1:A	32(F),H
C	l2+16(FP),K
D	K,K;C	E,(H)(K);Q$0,E;CSETM	EQ,E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:Q$0,K;AR	a7;R	a9;a4:Q$4,K;j	a6;N	F,a5;A	f,E;R	aa;a5:I$4,F,H;D	H,H;A$2,K;C	K,(G)(H);D	J,H;C(G)(H),H;D	F,K;C	H,(G)(K);I$8,J,H;D	H,H;A(G)(H),H;I$8,F,K;D	K,K;A	H,(G)(K);I$16,J,H;D	H,H;A(G)(H),H;I$16,F,K;D	K,K;A	H,(G)(K);I$4,J,H;D	H,H;Y(G)(H),H;I$24,F,K;D	K,K;Y(G)(K),F;AB$254,F,F;AO	F,H,H;k	H,(G)(K);A	f,E;R	aa;a6:Q$5,K;j	a9;a7:N	F,a8;A	f,E;R	aa;a8:D	J,H;C(G)(H),H;D	F,K;C	H,(G)(K);A	f,E
C E,r0+24(FP)
d(c)
a9:A$-1,E;aa:
C E,r0+24(FP)
d(c)

TEXT ·Fn11295(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),J;C	80(E),L;C	L,64a;U$16,L,L;C	L,84a;C	L,80(E);I$124,K,L;D	L,L;C(J)(L),L;I	F<<4,L,F;D	F,F;C(J)(F),H;I	G<<4,L,F;D	F,F;C(J)(F),K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11828(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;C	E,88a;A	32(F),G;I$16,E,J;D	J,J;A	J,112a;C(G)(J),K;I$20,E,H;C	H,92a;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn13773(SB);A 24a,E
A	m+0(FP),F
A	32(F),G;C	88a,K;I$8,K,J;D	J,J
C	l4+24(FP),L
D	L,P;I	P,E,P;A	P,(G)(J);CBNZ	P,a0;A	J,104a;A	F,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),G;A	104a,K;A(G)(K),P;C	88a,K;A	E,F
C	l4+24(FP),L
a0:
C	l0+8(FP),H
I$16,H,J;D	J,J;C(G)(J),J;I$12,H,S;D	S,S;C(G)(S),S;AO	P,S,S;I	S<<2,J,S;D	S,S;C(G)(S),S;AD$1,S;AA	a1;I	J,S,S;I$24,S,X;D	X,X;C(G)(X),X;Q	X,K;AA	a7;C	J,76a;A	P,96a;A	112a,T;R	a8;a1:A	f,E;R	a3;a2:A	f,E
C E,r0+32(FP)
d(c)
a3:W	E,a4;D	E,J;C(G)(J),J;R	a5;a4:
C	l5+28(FP),J
D	J,J;C(G)(J),P;C	P,72a;C	64a,S;U$8,S,S;D	S,S;C	84a,X;D	X,T;D	P,Z;Q$3,L;A$12,L;A$8,g;AF	EQ,L,g,L;I	P,L,L;C	L,(G)(J);A$4,J;C	J,(G)(S);A	Z,(G)(T);A	F,E;A	X,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13284(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;C	88a,K;A	E,F;C	72a,J;a5:I$4,K,L;D	L,L;Y(G)(L),L;AQ$6,L,a6;D	K,L;C(G)(L),P;U$1,P,S;C	S,(G)(L);Q$1,P;j	a6;C	J,68a;A	F,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;N	F,a2;A	K,F;C	68a,J;a6:C	64a,H;C	H,80(F);A	J,E
C E,r0+32(FP)
d(c)
a7:A	S,E;R	a3;a8:I$16,S,Z;D	Z,Z;A(G)(Z),Z;v	Z,P;j	a9;W	X,a9;I$16,X,Z;D	Z,Z;C(G)(Z),Z;C(G)(T),g;Q	Z,g;j	a9;C	S,80a;I$20,X,H;A	F,E;C	92a,K;A	Z,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,ab
C	l0+8(FP),H
C	88a,K;A	G,F
C	l4+24(FP),L
A	96a,P;C	80a,S;A	112a,T;A	J,G;C	76a,J;a9:I$12,S,S;D	S,S;C(G)(S),S;AD$1,S;AA	aa;I	J,S,S;I$24,S,X;D	X,X;C(G)(X),X;Q	X,K;j	a8;R	a7;aa:A	f,E;R	a3;ab:
C	l0+8(FP),H
C	88a,K;A	G,F
C	l4+24(FP),L
A	J,G;C	80a,S;R	a7

TEXT ·Fn11323(SB),$48-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$8,F,J;D	J,J;Y(G)(J),L;Q$5,L;At	a0;A$-1,E;R	a8;a0:C	L,L;AB$31,L,L;A$1,P;Ak	L,P,L;A$50,P;Ag	P,L;j	a1;A$-1,E;R	a8;a1:D	F,L;C(G)(L),L;I$4,F,F;D	F,F;C(G)(F),F;C(G)(J),P;I$8,H,S;D	S,S;C	P,(G)(S);I$4,H,S;D	S,S;C	F,(G)(S);D	H,F;C	L,(G)(F);Ag$65280,P;AA	a2;D	L,F;C(G)(F),L;I$1,L,L;C	L,(G)(F);a2:
A	E,m+0(FP)
Q$34,K;AA	a3;Q$35,K;AA	a4;Q$36,K;AA	a3;Q$132,K;AA	a3;Q$134,K;j	a4;a3:A E,8a;C H,16a;O ·gcasmFwdFn13702(SB)
A	m+0(FP),K
C	40(K),K;W	K,a7;R	a6;a4:Y(G)(J),K;Q$1,K;j	a5;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),K;N	K,a6;A$-1,E
C E,r0+24(FP)
d(c)
a5:A E,8a;C H,16a;O ·gcasmFwdFn13704(SB)
A	m+0(FP),K
C	40(K),K;W	K,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:A	f,E;a8:
C E,r0+24(FP)
d(c)

TEXT ·Fn11453(SB),$80-12
M
A m+0(FP),E
A	32(E),F;A	·_consts+976(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;W	G,a0;I$216,H,G;D	G,G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),H;v	H,F;j	a6;A(n),K;A$1280,H;O(K)
A	m+0(FP),K
C	40(K),K;N	K,a3
C E,r0+8(FP)
d(c)
a0:I$8,H,G;D	G,G;C(F)(G),J;I$1280,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$116,H,P;D	P,P;Q	J,L;AF	HI,L,J,J;C	J,(F)(G);C(F)(P),G;W	G,a2;D	G,K;C(F)(K),K;W	K,a1;I$16,H,J;D	J,J;C(F)(J),J;I$1276,G,L;D	L,L;C(F)(L),L;I$1276,G,S;AH	L,S,L;AH	J,L,J;AM$16,J,L;AH	J,L,L;A$4278255360,S;AB	S,L,L;AM$8,J,J;AH	L>>8,J,J;Q	J,K;AA	a1;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;O Hp25(SB);R	a5;a1:C	K,(F)(P);A	G,E
C E,r0+8(FP)
d(c)
a2:A$24,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;W	F,a4;a3:A	f,E
C E,r0+8(FP)
d(c)
a4:
C E,r0+8(FP)
d(c)
a5:R	a5;a6:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Af$0

TEXT ·Fn11475(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$16,J,F;C	F,80(E);A	·_consts+976(SB),L;C(G)(L),L;I$172,L,L;D	L,L;UMULL	H,K,P;Y(G)(L),S;k	S,71a;A$1,X;k	X,(G)(L);Aw$32,P,L;CBZ	L,a0;U$8,J,L;D	L,L;C	f,(G)(L);U$12,J,J;D	J,J;C	K,(G)(J);D	F,J;C	H,(G)(J);A$1,H;A$9513995,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11410(SB)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	32(G),H;A	·_consts+976(SB),K;C(H)(K),K;I$172,K,K;D	K,K;Y	71a,F;k	F,(H)(K);A	f,E;R	a5;a0:A	P,80a;A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	32(K),G;A	·_consts+976(SB),J;C(G)(J),J;I$172,J,J;D	J,J;Y	71a,L;k	L,(G)(J);N	E,a3;A	K,G;A	f,E;R	a5;a3:A	80a,H;W	H,a4;C	E,76a;A	H,F;A	E,H;A	K,E;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	76a,E
A	m+0(FP),K
a4:A	K,G;a5:C	72a,H;C	H,80(G)
C E,r0+16(FP)
d(c)

TEXT ·Fn11544(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,64a;U$16,G,J;C	J,80(E);I$28,K,L;D	L,L;C(F)(L),L;Ag$33554431,L;AA	a3
C	H,l0+8(FP)
I$8,H,L;D	L,L;A	L,96a;C(F)(L),P;U$8,G,S;D	S,S;A	S,88a;C	P,(F)(S);I$4,H,X;D	X,X;C(F)(X),X;U$12,G,T;D	T,T;C	X,(F)(T);D	H,X;A	X,80a;C(F)(X),T;D	J,Z;A	Z,72a;C	T,(F)(Z);Ag$65280,P;AA	a0;D	T,P;C(F)(P),T;I$1,T,T;C	T,(F)(P);a0:
C	K,l1+12(FP)
C	J,68a;I$20,K,G;D	G,G;C(F)(G),K;A	J,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn12019(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a4;N	E,a1;A	F,E
C	l1+12(FP),H
C	68a,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn12057(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;N	E,a2;A	G,F;a1:A	F,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;A$-1,E;R	a6;a2:A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),H;A	88a,F;C(H)(F),F;A	96a,G;C	F,(H)(G);A	72a,F;A(H)(F),F;A	80a,G;A	F,(H)(G);A	f,E;R	a6;a3:I$20,K,G;D	G,G;C(F)(G),K;A E,8a;V(H,K),16a;O ·gcasmFwdFn12019(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	F,K;a6:C	64a,H;C	H,80(K)
C E,r0+16(FP)
d(c)

TEXT ·Fn11696(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$16,J,L;C	L,80(E);U$8,J,L;D	L,L;A$127,P;A	P,(G)(L);I$28,H,P;D	P,P;C(G)(P),P;Q$2,P;AK	a4;N	P,a0;A$127,K;R	a2;a0:I$56,H,P;D	P,P;Y(G)(P),P;I$48,H,S;Q$4,P;j	a1;D	S,K;A(G)(K),K;R	a2;a1:
C	H,l0+8(FP)
A	L,80a;C	S,76a;U$8,J,K;A	S,H;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a7;W	E,a3;A	32(G),E;A	80a,H;A(E)(H),K
C	l0+8(FP),H
C	72a,J;A	E,F;A	G,E;A	F,G;a2:I$16,H,H;D	H,H;C(G)(H),H;I$40,H,F;D	F,F;A$4,L;C	L,(G)(F);I$32,H,H;D	H,H;A	K,(G)(H);R	a6;a3:A	G,E;A$9,H;A$1,K;C	76a,F;R	a5;a4:A	f,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$1,H;A	f,K;A	f,F;a5:A	f,G;A	F,J;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a7;A	L,E;C	72a,J;a6:C	J,80(E)
d(c)
a7:
d(c)

TEXT ·Fn11824(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
U$22,H,K;Q$38,K;AR	a1;Q$13,K;AR	a0;Q$7,K;At	a3;Q$12,K;Aj	a3;R	a4;a0:U$38,H,K;Q$1,K;At	a3;Q$60,H;AA	a3;R	a4;a1:Q$111,K;AR	a2;Q$73,H;AA	a3;Q$107,K;Aj	a3;R	a4;a2:Q$160,H;AA	a3;Q$166,H;j	a4;a3:A$1,E;R	a5;a4:A	f,E;a5:
C E,r0+16(FP)
d(c)

TEXT ·Fn11993(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,80a;U$32,J,L;C	L,84a;C	L,80(E);U$4,J,J;D	J,J;C	K,(G)(J);A	K,F;A	H,K;A	f,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13851(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;C	E,76a;A	32(G),K;A	·_consts+456(SB),F;C(K)(F),H;C	f,(K)(F);D	H,F;C	80a,J;U$16,J,L;D	L,L;U$24,J,P;D	P,P;C(K)(F),S;A$776,X;C	X,(K)(L);C	H,(K)(P);C	S,(K)(F);W	S,a0;I$4,H,F;D	F,F;C(K)(F),F;A$-1008,L;Ag	L,F;j	a1;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;C	76a,E
A	m+0(FP),G
C	80a,J;R	a1;a0:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;C	76a,E
A	m+0(FP),G
C	80a,J;a1:A	·_consts+840(SB),F;C(K)(F),F;W	F,a2;A	·_consts+896(SB),L;C(K)(L),L;D	F,F;C	L,(K)(F);a2:U$24,J,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),G;C	80a,J;U$28,J,J;D	J,J;C	E,(G)(J);C	84a,F;D	F,J;C	76a,L;C	L,(G)(J);A	K,E;A$1,H;A$9200948,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13872(SB)
A	m+0(FP),G
C	40(G),G;N	G,a3;O Hp25(SB);R	a4;a3:
d(c)
a4:R	a4

TEXT ·Fn12046(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),K;C	K,76a;U$32,K,K;C	K,84a;C	K,80(E);A E,8a;C H,16a;O ·gcasmFwdFn12011(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),G
C	l0+8(FP),H
N	H,a0
C	l1+12(FP),F
A	f,J;R	a3;a0:
C	l1+12(FP),F
N	F,a1;A	f,J;R	a3;a1:I$20,H,J;D	J,J;C(G)(J),J;Q	J,F;At	a2;A	f,J;R	a3;a2:I$28,H,J;D	J,J;C(G)(J),J;Ak$2,F,L;I	L<<2,L,L;I	J,L,J;U$20,J,J;D	J,J;C(G)(J),J;I$20,J,J;a3:C	E,80a;C	76a,L;U$16,L,P;D	P,P;U$28,L,S;D	S,S;C	84a,X;D	X,T;U$20,L,Z;D	Z,Z;U$24,L,L;D	L,L;Q$0,J;A$9560404,g;A$9844351,l;AF	NE,g,l,g;C	g,(G)(P);C	F,(G)(S);C	E,(G)(T);AF	NE,J,l,J;C	J,(G)(Z);A$9582593,J;AF	NE,J,l,J;C	J,(G)(L);A	K,E;A	f,H;A$8990024,K;A	X,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),K;C	80a,H;I$4,H,F;D	F,F;C(K)(F),F;AQ$6,F,a7;D	H,G;C(K)(G),J;U$1,J,L;C	L,(K)(G);Q$1,J;j	a7;AU$7,F,a4;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
R	a7;a4:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:
d(c)
a6:A	K,E;a7:C	76a,H;C	H,80(E)
d(c)

TEXT ·Fn12061(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,J;C(G)(J),J;W	J,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	J,64a;I$4,H,L;R	a2;a0:A$1,E;a1:
C E,r0+16(FP)
d(c)
a2:C	L,68a;D	L,P;C(G)(P),P;I$4,P,S;D	S,S;Y(G)(S),S;AU$5,S,a4;A	·_consts+984(SB),S;C(G)(S),S;D	P,X;C(G)(X),X;U$1,X,T;AJ$2,T,$30,T;Q	T,S;At	a3;A	·_consts(SB),S;C(G)(S),S;I	X,S,S;D	S,S;C(G)(S),S;N	S,a5;a3:A	P,H;A	f,K;A$128,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn12027(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,af;W	E,ad;A	32(G),J
C	l0+8(FP),H
C	l1+12(FP),K
C	68a,L;A	E,S;A	J,G
A	m+0(FP),E
C	64a,J;R	a5;a4:A	P,H;A$388,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn12035(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,af;W	E,ae;A	32(F),J
C	l0+8(FP),H
C	l1+12(FP),K
C	68a,L;A	E,S;A	J,G;A	F,E;C	64a,J;a5:Q	S,K;AA	ac;I$16,S,P;D	P,P;Y(G)(P),P;AU$0,P,a7;I$312,K,P;D	P,P;C(G)(P),P;N	P,a6;A	f,X;R	ab;a6:I$328,K,X;D	X,X;C(G)(X),X;U$1,P,P;R	ai;a7:A	K,F;R	a9;a8:A	P,K;a9:I$8,K,P;D	P,P;C(G)(P),P;Q	P,S;AT	EQ,X;AA	aa;N	P,a8;aa:A	F,K;ab:W	X,ag;ac:I$8,L,L;I	J<<3,H,P;I$4,P,P;Q	L,P;AS	a2;R	a0;ad:A	f,E;R	a1;ae:A	f,E
C E,r0+16(FP)
d(c)
af:A	f,E
C E,r0+16(FP)
d(c)
ag:A	f,E
C E,r0+16(FP)
d(c)
ah:I$4,X,X;U$1,P,P;ai:D	X,T;C(G)(T),T;Q	T,S;AT	EQ,T;AA	aj;N	P,ah;A	K,F;A	T,X;R	aa;aj:A	K,F;A	T,X;R	aa

TEXT ·Fn12396(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,P;A	P,96a;C	K,(L)(P);I$4,K,S;D	S,S;I$8,K,X;D	X,X;A	X,88a;I$32,K,T;D	T,T;A	T,80a;C(L)(T),Z;I	H,Z,Z;I$8,Z,g;D	g,g;Y(L)(g),g;C(L)(S),S;C(L)(X),l;Q$12,g;j	a0;D	Z,g;C(L)(g),Z;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
I	H,S,L;I	H,l,P;A	Z,F;A	K,G;A	H,J;A	L,H;A	P,K;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn12382(SB)
A	m+0(FP),E
C	40(E),L;N	L,a2;A	32(E),K;A	88a,F;C(K)(F),F
C	l0+8(FP),G
I	G,F,F;I$9,F,J;D	J,J;Y(K)(J),J;W	J,a1;D	F,F;C(K)(F),J;D	J,J;C(K)(J),L;U$1,L,P;C	P,(K)(J);Q$1,L;j	a1;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),G
a1:A	80a,F;C(K)(F),F;I	G,F,F;I$9,F,G;D	G,G;Y(K)(G),G;W	G,a4;D	F,F;C(K)(F),G;D	G,G;C(K)(G),J;U$1,J,L;C	L,(K)(G);Q$1,J;j	a4;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	32(K),K;a4:A	96a,H;C(K)(H),H;I$56,H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn1241(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;C	80(E),J;C	J,64a;U$32,J,L;C	L,80(E);D	H,L;C(G)(L),L;U$8,J,P;D	P,P;I$20,K,S;C	S,(G)(P);I$16,K,S;D	S,S;C(G)(S),S;U$4,J,X;D	X,X;C	S,(G)(X);A(G)(P),P;U$24,J,S;D	S,S;A	P,(G)(S);U$16,J,H;U$24,J,F;A	L,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1292(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),K;C	64a,F;U$16,F,G;D	G,G;C(K)(G),G;N	G,a0;A	f,H;R	a4;a0:C	G,68a;U$12,F,F;D	F,F;C(K)(F),K;C	K,76a;I$28,K,K;AB$-8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;C	E,72a;A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a1;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E
A	m+0(FP),K
C	76a,F;A	80a,G;a1:I	F,E,F;I$20,F,F;D	F,F;k	f,(G)(F);A	K,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+24(FP)
d(c)
a3:A	K,E;C	64a,F;C	72a,H;a4:C	F,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn1254(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,F;C(K)(F),H;C	H,84a;I$16,H,F;D	F,F;A	F,88a;C(K)(F),G;W	G,a0;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),K;C	84a,H;A	88a,F;a0:I$20,H,G;D	G,G;C(K)(G),G;W	G,a1;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),K;C	84a,H;A	88a,F;a1:A	f,(K)(F);I$24,H,F;D	F,F;C(K)(F),G;W	G,a2;A	F,88a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),K;C	84a,H;A	88a,F;a2:A	f,(K)(F);A E,8a;C H,16a;O ·gcasmFwdFn1300(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;W	E,a4;C	84a,F;I$16,F,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn1297(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;C	E,72a;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,80a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;C	E,76a;A	32(K),G;I$16,E,J;D	J,J;C	80a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a3;A	G,96a;I$20,E,H;A	K,E;C	72a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	76a,E
A	m+0(FP),K
C	80a,F;A	96a,G;a3:I	F,E,F;I$20,F,F;D	F,F;k	f,(G)(F);A	K,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;C	76a,E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn12737(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,J;A	J,80a;C	K,(G)(J);I$4,K,L;D	L,L;A	L,72a;C(G)(L),P;I	H,P,P;I$8,P,S;D	S,S;Y(G)(S),S;Q$8,S;j	a1;I$9,P,K;D	K,K;Y(G)(K),K;W	K,a0;D	P,K;C(G)(K),K;D	K,K;C(G)(K),F;I$1,F,F;C	F,(G)(K);a0:A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn11994(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;A	72a,F;C(K)(F),F
C	l0+8(FP),G
I	G,F,F;I$9,F,G;D	G,G;Y(K)(G),G;W	G,a5;D	F,G;C(K)(G),G;D	G,G;C(K)(G),J;U$1,J,L;C	L,(K)(G);Q$1,J;j	a5;R	a2;a1:A	f,H;A$8542591,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K;A	72a,F;C(K)(F),F
C	l0+8(FP),G
I	G,F,F;I$9,F,G;D	G,G;Y(K)(G),G;W	G,a5;D	F,G;C(K)(G),G;D	G,G;C(K)(G),J;U$1,J,L;C	L,(K)(G);Q$1,J;j	a5;a2:D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	32(K),K;a5:A	80a,H;C(K)(H),E
C E,r0+16(FP)
d(c)

TEXT ·Fn1275(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,68a;A	32(E),J;U$16,G,F;C	F,80(E);I$28,H,L;D	L,L;C(J)(L),H;A	·_consts+104(SB),L;C(J)(L),L;U$12,G,P;D	P,P;C	L,(J)(P);D	F,L;U$4,G,G;C	G,(J)(L);A$9242667,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;AD$1,E;AA	a4;A	32(G),J;C	68a,L;U$4,L,P;D	P,P;C(J)(P),P;D	P,P;C(J)(P),P;U$8,P,P;D	P,P;C(J)(P),H;W	H,a2;I$44,H,F;D	F,F;C(J)(F),F;I$32,F,F;D	F,F;C(J)(F),F;AC	56(G),(J,P);v	P,F;AK	a6;I	F<<4,J,F;AC(F),(E,n);A	Ty4(SB),F;v	F,E;j	a5;A(n),K;A	G,E;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),H;W	E,a1
C	l1+12(FP),F
D	F,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;AB$64,E,E;I$8,F,F;D	F,F;Q$0,E;A$6,E;A$262,G;AF	NE,E,G,E;C	E,(H)(F);A	K,G;R	a4;a1:
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,F;C	F,(H)(E);A	K,G;R	a4;a2:A	G,E;A	f,H;A$9049024,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:
d(c)
a4:C	68a,E;C	E,80(G)
d(c)
a5:A	F,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn1276(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,68a;A	32(E),J;U$16,G,F;C	F,80(E);I$28,H,L;D	L,L;C(J)(L),H;A	·_consts+104(SB),L;C(J)(L),L;U$12,G,P;D	P,P;C	L,(J)(P);D	F,L;U$4,G,G;C	G,(J)(L);A$9242667,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;AD$1,E;AA	a4;A	32(G),J;C	68a,L;U$4,L,P;D	P,P;C(J)(P),P;D	P,P;C(J)(P),P;U$8,P,P;D	P,P;C(J)(P),H;W	H,a2;I$44,H,F;D	F,F;C(J)(F),F;I$36,F,F;D	F,F;C(J)(F),F;AC	56(G),(J,P);v	P,F;AK	a6;I	F<<4,J,F;AC(F),(E,n);A	Ty4(SB),F;v	F,E;j	a5;A(n),K;A	G,E;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),H;W	E,a1
C	l1+12(FP),F
D	F,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;AB$64,E,E;I$8,F,F;D	F,F;Q$0,E;A$6,E;A$262,G;AF	NE,E,G,E;C	E,(H)(F);A	K,G;R	a4;a1:
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,F;C	F,(H)(E);A	K,G;R	a4;a2:A	G,E;A	f,H;A$9049024,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:
d(c)
a4:C	68a,E;C	E,80(G)
d(c)
a5:A	F,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn12864(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ac;a0:
A	E,m+0(FP)
A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;A	F,80a;C	K,(G)(F);I$4,K,J;D	J,J;C(G)(J),H;I$8,H,J;D	J,J;Y(G)(J),J;Q$6,J;j	a1;D	H,J;C(G)(J),J;I$16,J,L;D	L,L;C(G)(L),K;W	K,a7;A	·_consts+992(SB),L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	ab;I	G<<4,L,G;AC(G),(G,n);A	Ty0(SB),H;v	H,G;j	aa;A(n),F;I$20,J,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a5;A	32(F),G;A	F,E;A	80a,F;R	a7;a1:A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),F;I$16,E,G;D	G,G;C(F)(G),G;W	G,a2;A	·_consts+992(SB),J;C(F)(J),F;AC	56(K),(J,L);v	L,F;AK	a9;I	F<<4,J,F;AC(F),(F,n);A	Ty0(SB),H;v	H,F;j	a8;C	E,76a;A(n),F;I$20,E,H;A	K,E;A	G,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F;C	76a,E
A	m+0(FP),K
a2:I$4,E,G;D	G,G;Y(F)(G),G;AU$6,G,a3;A	K,E;A	F,G;A	80a,F;R	a7;a3:D	E,G;C(F)(G),J;U$1,J,L;C	L,(F)(G);Q$1,J;AA	a4;A	K,E;A	F,G;A	80a,F;R	a7;a4:A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	32(K),F;A	K,E;A	F,G;A	80a,F;a7:C(G)(F),H;C	80(E),K;I$32,K,K;C	K,80(E);I$28,H,E
C E,r0+16(FP)
d(c)
a8:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	G,E;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn12940(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;D	H,G;C	K,(F)(G);I$8,H,G;D	G,G;I$4,K,J;D	J,J;C(F)(J),J;I	J,H,J;I$8,J,L;D	L,L;Y(F)(L),P;C(F)(G),G;Q$10,P;j	a1;D	J,J;C(F)(J),J;I$8,J,L;D	L,L;A(F)(L),P;I$16,J,S;D	S,S;C(F)(S),S;I$96,G,X;D	X,X;C	S,(F)(X);I$88,G,S;D	S,S;A	P,(F)(S);D	J,P;C(F)(P),S;U$1,S,X;C	X,(F)(P);Q$1,S;AA	a0;I$17,J,J;D	J,J;Y(F)(J),J;W	J,a2;C(F)(L),J;D	J,J;C(F)(J),L;I$1,L,L;C	L,(F)(J);R	a2;a0:
C	H,l0+8(FP)
C	G,52a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn11458(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F
C	l0+8(FP),H
C	52a,G;R	a2;a1:D	J,J;A(F)(J),J;C(F)(L),L;I$96,G,P;D	P,P;C	L,(F)(P);I$88,G,L;D	L,L;A	J,(F)(L);a2:I$32,H,J;D	J,J;C(F)(J),J;A	·_consts+840(SB),L;C	J,(F)(L);A	G,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13221(SB)
A	m+0(FP),F
C	40(F),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A$1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn132(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$16,H,F;D	F,F;C(K)(F),F;C	F,76a;I$24,F,G;D	G,G;A	G,80a;C(K)(G),G;I$16,F,F;D	F,F;C(K)(F),K;MVN	K,K;AJ$30,K,$1,K;U	K,G,K;Ak$4,K,K;I$56,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;C	E,72a;A	32(K),F;D	E,G;A	G,88a;A	f,(F)(G);I$8,E,H;C	H,68a;A	K,E;C	76a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	72a,G;I$32,G,J;D	J,J;C	f,(F)(J);A	80a,J;C(F)(J),J;W	J,a4;C	76a,L;I$19,L,P;D	P,P;Y(F)(P),P;AU$1,P,a0;I$216,L,P;D	P,P;C(F)(P),P;N	P,a1;a0:I$32,L,P;R	a2;a1:A	·_consts(SB),S;C(F)(S),S;I	P,S,S;D	S,S;C(F)(S),P;a2:D	P,P;C(F)(P),P;D	L,L;Y(F)(L),L;I$40,G,G;I	J<<4,P,S;Q$1,L;j	ae;AB$3,J,L;N	L,ac;R	a8;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:C	68a,H
C	l0+8(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),H
C	l0+8(FP),K
U$8,K,K;D	K,K;C(H)(K),H;W	H,a7;A	K,80a;A E,8a;O ·gcasmFwdFn368(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a3;A	32(H),G;A	G,96a;A	88a,J;C	E,(G)(J);A	80a,J;C(G)(J),K;A$224,F;A	E,G;A	H,E;A	G,H;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);A	80a,G;A	96a,J;C(J)(G),L;I$60,L,P;D	P,P;C(J)(P),H;N	H,a5;A	88a,H;A	J,G;R	a6;a5:
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),G;A	88a,H;C(G)(H),K;I$60,K,K;D	K,K;C	E,(G)(K);A	80a,K;C(G)(K),L;a6:I$64,L,K;D	K,K;C(G)(K),K;W	K,a7;C(G)(H),H;I$64,H,H;D	H,H;C	K,(G)(H);a7:C	68a,E
C E,r0+16(FP)
d(c)
a8:U$1,J,J;AB$268435455,J,J;Q$3,J;AK	aa;R	a4;a9:I$64,G,G;A	J,P;aa:I$8,P,J;D	J,J;A(F)(J),J;I$8,G,L;D	L,L;A	J,(F)(L);D	P,J;A(F)(J),J;D	G,L;A	J,(F)(L);I$24,P,J;D	J,J;A(F)(J),J;I$24,G,L;D	L,L;A	J,(F)(L);I$16,P,J;D	J,J;A(F)(J),J;I$16,G,L;D	L,L;A	J,(F)(L);I$40,P,J;D	J,J;A(F)(J),J;I$40,G,L;D	L,L;A	J,(F)(L);I$32,P,J;D	J,J;A(F)(J),J;I$32,G,L;D	L,L;A	J,(F)(L);I$48,P,J;D	J,J;A(F)(J),J;I$48,G,L;D	L,L;A	J,(F)(L);I$56,P,J;D	J,J;A(F)(J),J;I$56,G,L;D	L,L;A	J,(F)(L);I$64,P,J;Q	J,S;j	a9;R	a4;ab:U$1,L,L;ac:I$8,P,X;D	X,X;A(F)(X),X;I$8,G,T;D	T,T;A	X,(F)(T);D	P,X;A(F)(X),X;D	G,T;A	X,(F)(T);I$16,G,G;I$16,P,P;Q$1,L;j	ab;R	a8;ad:I$16,G,G;A	J,P;ae:I$4,P,J;D	J,J;C(F)(J),J;D	P,L;C(F)(L),L;I$8,P,X;D	X,X;C(F)(X),X;I$8,G,T;D	T,T;C	X,(F)(T);I$4,G,T;D	T,T;C	J,(F)(T);D	G,J;C	L,(F)(J);Ag$65280,X;AA	af;D	L,J;C(F)(J),L;I$1,L,L;C	L,(F)(J);af:I$12,P,J;D	J,J;C(F)(J),J;I$12,G,L;D	L,L;C	J,(F)(L);I$16,P,J;Q	J,S;j	ad;R	a4

TEXT ·Fn13281(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A	·_consts+1000(SB),F;C(K)(F),F;Ak$2,H,G;I	G<<1,G,G;I	F,G,F;D	F,J;C(K)(J),L;U$1,L,P;AD$3,P;AS	a0;I$10,L,L;D	L,L;Y(K)(L),P;Q$255,P;AA	a0;U$1,P,P;k	P,(K)(L);a0:C	f,(K)(J);I$8,F,F;D	F,F;C(K)(F),F;Q	F,H;AA	a2;C	80(E),F;C	96(E),J;U	J,F,J;Q$65536,J;An	a1;U$32,F,F;C	F,80(E);A	·_consts+1000(SB),F;C(K)(F),F;I	F,G,J;I$8,J,J;D	J,J;C(K)(J),L;Q	L,H;AA	a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,44a;A	J,64a;C	G,60a;R	ab;a1:O Hp25(SB);R	a8;a2:A	·_consts+1008(SB),E;C(K)(E),F;U$1,F,F;Q	F,H;j	a4;W	H,a3;A	·_consts+1000(SB),F;C(K)(F),F;I	G,F,F;U$12,F,F;R	a7;a3:A	f,H;R	a5;a4:
d(c)
a5:C	H,(K)(E);R	a4;a6:U$1,H,H;U$12,F,F;a7:D	F,G;C(K)(G),G;N	G,a5;Q$1,H;j	a6;A	f,H;R	a5;a8:R	a8;a9:C	H,(K)(J);C	80(E),F;I$32,F,F;C	F,80(E);R	a2;aa:A	X,L;ab:Ak$2,L,P;I	P<<1,P,P;I	P,F,S;I$8,S,S;D	S,S;C(K)(S),X;C	L,(K)(S);A	·_consts+1000(SB),S;C(K)(S),S;I	P,S,S;D	S,T;C(K)(T),Z;U$1,Z,g;AD$3,g;AS	ac;I$10,Z,Z;D	Z,Z;Y(K)(Z),g;Q$255,g;AA	ac;U$1,g,g;k	g,(K)(Z);ac:C	f,(K)(T);I$8,S,S;D	S,S;C(K)(S),S;Q	S,L;AA	ad;C	P,56a;C	L,48a;C	X,52a;A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn13277(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	44a,F;C	60a,G;A	64a,J;C	48a,L;C	56a,P;C	52a,X;ad:A	·_consts+1008(SB),S;C(K)(S),T;U$1,T,T;Q	T,L;j	af;N	L,ae;A	f,L;R	ai;ae:A	·_consts+1000(SB),T;C(K)(T),T;I	P,T,P;U$12,P,P;R	ah;af:Q	X,H;j	aa;R	a9;ag:U$1,L,L;U$12,P,P;ah:D	P,T;C(K)(T),T;N	T,ai;Q$1,L;j	ag;A	f,L;ai:C	L,(K)(S);R	af

TEXT ·Fn13443(SB),$160-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),F;C	F,132a;U$16,F,F;C	F,140a;C	F,80(E);A E,8a;V(H,K),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;W	E,a0;A$-1,H;R	a4;a0:
C	l3+20(FP),K
I$28,K,K;AB$-8,K,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),T;I$16,E,Z;D	Z,Z
C	l3+20(FP),F
C	F,(T)(Z);I$8,E,Z;D	Z,Z;A	f,(T)(Z);D	E,Z;A$94489280513,g;A	g,(T)(Z);W	F,a1;C	E,136a;A	T,144a;I$20,E,H;A	K,E
C	l2+16(FP),K
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	136a,E
A	m+0(FP),K
C	l3+20(FP),F
A	144a,T;a1:I	E,F,Z;I$20,Z,Z;D	Z,Z;k	f,(T)(Z);C	132a,Z;U$8,Z,Z;D	Z,Z;A$262,g;C	g,(T)(Z);C	140a,S;D	S,Z;C	E,(T)(Z)
C	l0+8(FP),Z
D	Z,Z;C(T)(Z),H;I$16,H,Z;D	Z,Z;C(T)(Z),T;A	K,E;A	T,K;A	f,F;A$8872586,G;A$11,J;A	f,L;A$1,P;A	f,X;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;C X,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),T;N	T,a2;C	140a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+32(FP)
d(c)
a3:A	32(K),H;A	·_consts+456(SB),F;C(H)(F),H;Q$0,H;CSETM	NE,H;A	K,F;a4:C	132a,K;C	K,80(F);A	H,E
C E,r0+32(FP)
d(c)

TEXT ·Fn13737(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;I$136,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K
C	l0+8(FP),F
I$144,F,G;D	G,G;C	f,(K)(G);I$129,F,G;D	G,G;Y(K)(G),G;W	G,a0;I$120,F,G;D	G,G;C(K)(G),J;D	J,J;C(K)(J),L;U$1,L,P;C	P,(K)(J);Q$1,L;j	a0;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K
C	l0+8(FP),F
a0:I$128,F,G;D	G,G;C	f,(K)(G);I$81,F,G;D	G,G;Y(K)(G),J;N	J,a2;I$88,F,E;D	E,E;C(K)(E),E;I$32,E,H;I$20,E,F;D	F,F;D	H,H;I$8,E,J;D	J,J;C(K)(F),L;C(K)(H),P;C(K)(J),S;AU$2,S,a1;Q	L,P;AK	at;I$16,E,X;D	X,X;C(K)(X),X;I	P<<4,X,X;I$8,X,X;R	b8;a1:Q	L,P;AK	at;I$16,E,X;D	X,X;C(K)(X),X;I	P<<5,X,X;I$8,X,X;R	am;a2:I$104,F,G;D	G,G;Y(K)(G),G;N	G,a4;I$112,F,G;D	G,G;C(K)(G),H;I$48,F,F;D	F,F;C(K)(F),F;I$24,F,F;D	F,F;C(K)(F),F;A	·_consts+1000(SB),J;C(K)(J),J;Ak$2,H,L;I	L<<1,L,L;I	L,J,L;D	L,P;C(K)(P),S;Q	F,S;AA	a5;I$8,L,X;D	X,X;C(K)(X),X;Q	H,X;AA	a7;A	G,64a;C	L,48a;R	ah;a3:
d(c)
a4:
d(c)
a5:I$4,L,E;D	E,E;C(K)(E),E;a6:A	·_consts+1000(SB),H;C(K)(H),H;C(K)(G),F;Ak$2,F,F;I	F<<1,F,F;I	F,H,H;I$4,H,H;D	H,H;I$1,E,E;C	E,(K)(H);R	a4;a7:U$1,S,E;AD$3,E;AS	a8;I$10,S,E;D	E,E;Y(K)(E),H;Q$255,H;AA	a8;U$1,H,H;k	H,(K)(E);a8:I$10,F,E;D	E,E;Y(K)(E),H;Q$255,H;AA	a9;I$1,H,H;k	H,(K)(E);a9:C	F,(K)(P);I$20,F,E;D	E,E;I$32,F,H;D	H,H;I$8,F,J;D	J,J;Y(K)(J),J;C(K)(E),E;C(K)(H),H;AU$2,J,aa;Q	E,H;AK	ab;I$16,F,F;D	F,F;C(K)(F),F;I	H<<4,F,F;I$8,F,F;R	ag;aa:Q	E,H;AK	ab;I$16,F,F;D	F,F;C(K)(F),F;I	H<<5,F,F;I$8,F,F;R	ad;ab:I$4,L,E;D	E,E;C	H,(K)(E);R	a5;ac:I$32,F,F;ad:D	F,J;Y(K)(J),J;N	J,ab;I$1,H,H;Q	H,E;j	ac;ae:A	E,H;R	ab;af:I$16,F,F;ag:D	F,J;Y(K)(J),J;N	J,ab;I$1,H,H;Q	H,E;j	af;R	ae;ah:Ak$2,X,X;I	X<<1,X,X;I	J,X,X;D	X,T;C(K)(T),Z;Q	F,Z;AA	ai;I$8,X,X;D	X,X;C(K)(X),X;Q	H,X;j	ah;C	F,52a;A	P,56a;A E,8a;C H,16a;O ·gcasmFwdFn13277(SB)
A	m+0(FP),K
A	32(K),K;A	56a,P;C(K)(P),S;C	52a,F;A	64a,G;C	48a,L;R	a7;ai:U$1,S,J;AD$3,J;AS	aj;I$10,S,J;D	J,J;Y(K)(J),S;Q$255,S;AA	aj;U$1,S,S;k	S,(K)(J);aj:I$10,F,F;D	F,F;Y(K)(F),J;Q$255,J;AA	ak;I$1,J,J;k	J,(K)(F);ak:A(K)(T),F;A	F,(K)(P);A E,8a;C H,16a;O ·gcasmFwdFn13277(SB)
A	m+0(FP),K
A	32(K),K;C	48a,F;I$4,F,F;D	F,F;C(K)(F),E;A	64a,G;R	a6;al:I$32,X,X;am:D	X,T;Y(K)(T),T;N	T,an;I$1,P,P;Q	P,L;j	al;R	at;an:Q	L,P;AK	at;U$1,L,X;AU$2,S,ao;Q	X,P;AA	as;I$16,E,S;D	S,S;C(K)(S),S;I	P<<4,S,S;I$24,S,S;I$1,P,P;R	b5;ao:Q	X,P;AA	as;I$16,E,S;D	S,S;C(K)(S),S;I	P<<5,S,S;I$40,S,S;I$1,P,P;R	aq;ap:I$32,S,S;aq:D	S,X;Y(K)(X),X;N	X,ar;I$1,P,P;Q	P,L;j	ap;R	as;ar:A	P,L;as:C	L,(K)(H);at:C(K)(F),F;C(K)(H),H;C(K)(J),J;AQ$2,J,au;Q	F,H;AK	az;I$16,E,L;D	L,L;C(K)(L),L;I	H<<5,L,L;I$8,L,L;R	b3;au:Q	F,H;AK	av;I$16,E,L;D	L,L;C(K)(L),L;I	H<<4,L,L;I$8,L,L;R	ay;av:A$3,E;aw:Q$3,E;j	a4;A$1,E;k	E,(K)(G)
d(c)
ax:I$16,L,L;ay:D	L,P;Y(K)(P),P;N	P,az;I$1,H,H;Q	H,F;j	ax;A$3,E;R	aw;az:Q	F,H;A$3,F;A$2,L;AF	HS,F,L,F;AU$2,J,b0;A	F,E;R	aw;b0:Am	b1;A	F,E;R	aw;b1:I$16,E,F;D	F,F;C(K)(F),F;I	H<<5,F,H;I$24,H,H;D	H,H;C(K)(H),H;Q$0,H;A$1,H;AF	NE,H,L,E;R	aw;b2:I$32,L,L;b3:D	L,P;Y(K)(P),P;N	P,az;I$1,H,H;Q	H,F;j	b2;A$3,E;R	aw;b4:I$16,S,S;b5:D	S,X;Y(K)(X),X;N	X,b6;I$1,P,P;Q	P,L;j	b4;R	as;b6:A	P,L;R	as;b7:I$16,X,X;b8:D	X,T;Y(K)(T),T;N	T,an;I$1,P,P;Q	P,L;j	b7;R	at

TEXT ·Fn13748(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,J;A	J,64a;C(G)(J),L;N	L,a2;I$4,H,F;D	F,F;C	f,(G)(F);Q$255,K;At	a1;AO$4095,K,F;I$8,H,L;D	L,L;C	F,(G)(L);AB$-4096,K,K;I$4096,K,H;A$2097150,K;Q	K,F;AS	a0;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),H;A	64a,K;C	E,(H)(K)
d(c)
a0:A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),H;A	64a,K;C	E,(H)(K)
d(c)
a1:I$8,H,H;D	H,H;A$255,K;C	K,(G)(H);A E,8a;O ·gcasmFwdFn11449(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;A	32(H),H;A	64a,K;C	E,(H)(K)
d(c)
a2:I$4,H,P;D	P,P;C(G)(P),F;MVN	F,P;Q	P,K;AS	a3;I	F,K,J;I$8,H,P;D	P,P;AO$4095,J,S;C	S,(G)(P);AB$-4096,J,G;I$4096,G,K;A	L,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11464(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;A	32(G),H;A	64a,K;C	E,(H)(K)
d(c)
a3:A$1,H;A$8435332,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13872(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4;O Hp25(SB);R	a5;a4:
d(c)
a5:R	a5

TEXT ·Fn13807(SB),$112-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$8,H,F;D	F,F;A	F,88a;Y(K)(F),G;Q$7,G;AA	a2;D	H,G;C(K)(G),G;I$4,G,J;D	J,J;Y(K)(J),J;AU$6,J,a0;A$262,E;R	a3;a0:C	G,76a;I$16,G,F;D	F,F;C(K)(F),K;C	K,84a;I$28,K,K;AB$-8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),G;I$16,E,J;D	J,J;C	84a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a1;C	E,80a;A	G,96a;I$20,E,H;C	76a,G;I$20,G,G;A	K,E;A	G,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	80a,E;C	84a,F;A	96a,G;a1:I	E,F,H;I$20,H,H;D	H,H;k	f,(G)(H)
C	l0+8(FP),H
A	88a,F;A	G,K;A	E,G;A$262,E;R	a3;a2:D	H,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),G
C	l0+8(FP),H
A	88a,F;A	G,K;A	E,G;A$775,E;a3:C	E,(K)(F);D	H,E;C	G,(K)(E)
d(c)
a4:
d(c)

TEXT ·Fn13829(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$16,J,F;C	F,80(E);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$4,J,J;C	J,(G)(L);A$8391991,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;AD$1,E;AA	a5;A	32(G),F;C	68a,J;U$4,J,L;D	L,L;C(F)(L),L;I$8,L,P;D	P,P;Y(F)(P),P;Q$10,P;j	a0;D	L,S;C(F)(S),S;I$16,S,X;D	X,X;Y(F)(X),P;I$8,S,L;a0:AB$255,P,P;Q$8,P;j	a3
C	l0+8(FP),E
I$16,E,E;D	E,E;C(F)(E),E;D	L,H;C(F)(H),H;D	H,K;U$48,E,L;D	L,L;Y(F)(L),L;AJ$3,K,$32,P;AQ$2,L,a1;U$40,E,H;D	H,H;C(F)(H),H;U$44,E,E;D	E,E;C(F)(E),E;AO	K>>3,E,E;I	E<<2,H,E;D	E,E;C(F)(E),E;AD$1,E;j	ab;A	f,E;R	a8;a1:U$36,E,K;D	K,K;D(F)(K),K;v	P,K;At	a2;AJ$3,H,$29,H;U$40,E,E;D	E,E;C(F)(E),E;I	H<<4,E,E;I$8,E,H;D	H,H;Y(F)(H),H;N	H,a8;a2:A	f,E;R	a8;a3:A	G,E;A$8521776,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),F
C	40(F),G;N	G,a4;A	32(F),E;R	a6;a4:
d(c)
a5:C	68a,E;C	E,80(G)
d(c)
a6:A$2,H;a7:
C	l1+12(FP),K
I$8,K,K;D	K,K;C	H,(E)(K);A	F,G;R	a5;a8:N	E,a9;A	F,E;A	G,F;R	a6;a9:I$8,E,E;D	E,E;Y(F)(E),E;Q$1,E;AA	aa;A$3,H;A	F,E;A	G,F;R	a7;aa:A	F,E;A	G,F;R	a6;ab:I	H,E,E;I$16,E,K;D	K,K;A(F)(K),K;v	P,K;j	ac;I$24,E,K;D	K,K;C(F)(K),K;W	K,a8;ac:I$12,E,E;D	E,E;C(F)(E),E;AD$1,E;j	ab;A	f,E;R	a8

TEXT ·Fn13882(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ad;a0:A	32(E),G;U$32,F,F;C	F,80(E);A	·_consts+1016(SB),F;C(G)(F),F;AC	56(E),(G,J);v	J,F;AK	ac;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	ab
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(n),F;A	K,H;A$8,K;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a8;C	E,68a;A	32(F),G
C	l1+12(FP),J
I$24,J,J;D	J,J;C(G)(J),K;W	K,a1;A	F,E;A$28089272,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn13298(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a8;C	68a,E
A	m+0(FP),F
a1:N	E,a2;A$-1,E;R	aa;a2:A	E,H
C	l0+8(FP),K
A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn12113(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;A	32(E),F;A	·_consts+64(SB),G;C(F)(G),G;W	G,a3;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),E
C	40(E),H;N	H,a8;A	32(E),F;a3:A	·_consts+456(SB),G;C(F)(G),G;N	G,a4;A	f,H;R	a7;a4:A	·_consts+1024(SB),J;Y(F)(J),F;W	F,a6;A E,8a;O ·gcasmFwdFn13881(SB)
A	m+0(FP),E
C	40(E),H;N	H,a8;A	32(E),F;A	·_consts+456(SB),G;C(F)(G),F;N	F,a5;A	f,H;R	a7;a5:A	F,G;a6:A	G,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11966(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a8;A	E,H;A	F,E;a7:C	H,64a;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn13624(SB)
A	m+0(FP),E
C	40(E),K;N	K,a8;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn13619(SB)
A	m+0(FP),E
C	40(E),K;N	K,a8;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn11460(SB)
A	m+0(FP),K
C	40(K),F;W	F,a9;a8:A	f,E
C E,r0+16(FP)
d(c)
a9:A	K,F;C	64a,E;aa:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
d(c)
ab:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Af$0;R	ad

TEXT ·Fn14063(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;A	·_consts+1032(SB),G;C(F)(G),G;AQ$31,H,a0;Q	G,H;An	a1;a0:AU$31,H,a3;A	f,G;R	a7;a1:A	·_consts+1040(SB),J;C(F)(J),J;W	J,a3;Ak$2,H,L;I	L<<2,L,L;I	J,L,J;D	J,L;C(F)(L),L;AQ$31,L,a2;A	L,H;R	a3;a2:I$8,J,J;D	J,J;Y(F)(J),J;Q$1,J;AA	a8;a3:Q	G,H;An	a4;A	f,G;R	a7;a4:A	·_consts+1040(SB),G;C(F)(G),G;N	G,a5;A	f,G;R	a7;a5:Ak$2,H,H;I	H<<2,H,H;I	G,H,H;I$12,H,G;D	G,G;C(F)(G),G;N	G,a6;A	f,G;R	a7;a6:I$16,H,H;D	H,H;C(F)(H),H;D	K,K;C	H,(F)(K);a7:A	G,E
C E,r0+16(FP)
d(c)
a8:A	·_consts+544(SB),H;A$8,K;C	K,(F)(H);A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn14172(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$12,H,G;D	G,G;C(F)(G),F;Q	F,K;An	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,64a;R	a2;a0:I	K<<4,H,H;I$16,H,E
C E,r0+16(FP)
d(c)
a1:A	F,E
C	l0+8(FP),H
A	P,F;a2:I	F<<4,H,F;I$16,F,H;A$8,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn31610(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a4;A	32(F),G;A	64a,J;C(G)(J),L
C	l0+8(FP),P
I	L<<4,P,H;D	H,L;C(G)(L),G;A$38347922,L;Q	L,G;Aj	a5;I$16,H,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn31622(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a3;A	32(F),G;A	64a,J;C(G)(J),L;I$1,L,P;C	P,(G)(J)
C	l1+12(FP),G
Q	L,G;AR	a1
C	l0+8(FP),H
A	G,K;R	a0;a3:AD$2,E;j	a5;A	F,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),K
C	40(K),K;N	K,a7;O Hp25(SB);R	aa;a4:AD$2,E;AA	a6;a5:A	F,E;A E,8a;O ·gcasmFwdFn14151(SB)
A	m+0(FP),H
C	40(H),H;N	H,a7;O Hp25(SB);R	a9;a6:A	F,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),K
C	40(K),K;N	K,a7;O Hp25(SB);R	a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:R	a8;a9:R	a9;aa:R	aa

TEXT ·Fn14225(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$28,H,F;D	F,F;C(K)(F),G;W	G,a0;A	F,80a;A	f,J;R	a1;a0:I$24,H,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),F
I$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),F
I$8,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),F
I$12,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
d(c)
a1:I$24,H,L;D	L,L;C(K)(L),L;I	J<<2,L,L;D	L,L;C(K)(L),L;I$8,L,P;D	P,P;C(K)(P),S;U$1,S,X;C	X,(K)(P);Q$1,S;AR	a2;A$28158248,G;R	a4;a2:I$1,J,J;Q	J,G;AS	a1;R	a0;a3:A	P,G;a4:D	G,G;C(K)(G),P;Q	L,P;j	a3;C	L,52a;C	J,44a;D	L,F;C(K)(F),F;C	F,(K)(G);A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn14229(SB)
A	m+0(FP),E
A	32(E),K;C	52a,F;I$100,F,G;D	G,G;C(K)(G),J;W	J,a5;A	G,72a;A$4,H;A	f,J;R	a7;a5:I$96,F,F;D	F,F;A	F,72a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	72a,F;A	f,(K)(F);C	52a,F;I$104,F,F;D	F,F;A	F,72a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	72a,F;C	f,(K)(F);C	52a,F;I$112,F,G;I$128,F,J;D	J,J;A	J,72a;I$120,F,F;D	F,F;A	F,64a;D	G,F;A	F,56a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	72a,F;A	f,(K)(F);A	64a,F;A	f,(K)(F);A	56a,F;A	f,(K)(F);C	52a,F;I$64,F,F;D	F,F;A	F,72a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	72a,F;A	f,(K)(F);C	52a,F;I$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	52a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	80a,F;C(K)(F),G
C	l0+8(FP),H
C	44a,J;R	a2;a6:C	48a,L;I$12,L,H;A	F,J;C	52a,F;a7:C	J,40a;C	H,48a;I$96,F,F;D	F,F;A	F,64a;C(K)(F),F;I	F,H,F;U$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	64a,F;C(K)(F),F;C	48a,G;I	F,G,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	40a,F;I$1,F,F;A	72a,G;C(K)(G),J;Q	F,J;AS	a6;C	52a,F;R	a5

TEXT ·Fn14274(SB),$16-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;A	·_consts+1048(SB),K;Y(E)(K),K;Q$45,H;j	a1;AQ$0,K,a0;A	·_consts+1064(SB),H;A$-1,K;C	K,(E)(H);A	·_consts+1056(SB),H;A$1,K;k	K,(E)(H);R	a5;a0:A	·_consts+1056(SB),H;Y(E)(H),K;AH$1,K,K;k	K,(E)(H);A$1,K;R	a5;a1:AQ$0,K,a2;A	·_consts+1056(SB),K;k	f,(E)(K);A$-1,K;R	a3;a2:A	·_consts+1064(SB),K;C(E)(K),K;A$9999,F;Q	F,K;Ad	a3;A$99999,H;R	a4;a3:Q$0,K;AF	GT,K,f,K;I	K,K,K;I	K<<2,K,K;I	H,K,H;U$48,H,H;a4:A	·_consts+1064(SB),K;C	H,(E)(K);A$1,K;a5:A	·_consts+1048(SB),H;k	K,(E)(H);A	·_consts+1072(SB),H;k	K,(E)(H)
d(c)

TEXT ·Fn14466(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;A	·_consts+1080(SB),J;I	H,J,J;D	J,J;C(G)(J),J;D	J,L;C(G)(L),L;D	L,L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	a5;I	G<<4,L,G;AC(G),(G,n);A	Ty0(SB),L;v	L,G;j	a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A(n),F;A	J,H;A$324,K;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a0;C	E,76a;A	32(F),G;A	G,80a;I$4,E,H;A	F,E;A	f,K;A$316,F;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	76a,G;I$296,G,J;D	J,J
C	l2+16(FP),L
A	80a,P;C	L,(P)(J);I$288,G,J;D	J,J;A$4294967297,L;A	L,(P)(J);I$320,G,J;D	J,J
C	l0+8(FP),L
C	L,(P)(J);D	G,J;C	f,(P)(J);I$20,G,J;D	J,J;A$5,S;C	S,(P)(J);A	·_consts+1080(SB),J;I	L,J,J;D	J,J;C(P)(J),H;I$8,G,J;D	J,J;C	H,(P)(J);D	H,J;C(P)(J),J;D	J,J;C(P)(J),J
A	m+0(FP),E
AC	56(E),(L,P);v	P,J;AK	a3;I	J<<4,L,F;AC(F),(F,n);A	Ty0(SB),J;v	J,F;j	a2;A(n),F;A$20,K;O(F)
A	m+0(FP),F
C	40(F),G;W	G,a1;a0:A	f,E
C E,r0+24(FP)
d(c)
a1:A	32(F),H;C	76a,K;I$284,K,F;D	F,F;C	f,(H)(F);I$12,K,F;D	F,F;C	E,(H)(F);I$304,K,F;I$316,K,G;D	G,G;A$10127,J;C	J,(H)(G);I$308,K,G;D	G,G;A$10128,J;C	J,(H)(G);I$312,K,G;D	G,G;A$10129,J;C	J,(H)(G);D	F,F
C	l1+12(FP),G
C	G,(H)(F);I$300,K,F;D	F,F;A$1,G;C	G,(H)(F);A	K,E
C E,r0+24(FP)
d(c)
a2:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a3:O	Tbnd(SB);a4:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);Af$0

TEXT ·Fn14506(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$12,H,J;D	J,J;C(G)(J),L;I$1,L,P;I$8,H,S;D	S,S;C(G)(S),X;Q	P,X;AS	a0;Q$0,X;A$256,T;AF	NE,X,T,X;R	a2;a0:I$4,H,E;D	E,E;C(G)(E),E;I	L<<2,E,E;D	E,E;C	K,(G)(E);C(G)(J),E;I$1,E,E;C	E,(G)(J)
d(c)
a1:I	X,X,X;a2:Q	P,X;At	a1;D	H,P;C(G)(P),P;I$4,H,T;D	T,T;D	P,Z;C(G)(Z),Z;I$4,Z,Z;D	Z,Z;C(G)(Z),Z;AC	56(E),(g,l);C(G)(T),G;v	l,Z;AK	a7;I	Z<<4,g,Z;AC(Z),(Z,n);A	Ty5(SB),g;v	g,Z;j	a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	J,104a;C	L,76a;A	S,96a;C	X,84a;A	T,88a;A(n),J;Ak$2,X,F;A	P,H;A	G,K;O(J)
A	m+0(FP),G
C	40(G),J;N	J,a5;A	32(G),J;N	E,a3
C	l0+8(FP),H
C	l1+12(FP),K
C	76a,L;A	J,G;A	104a,J;R	a0;a3:A	96a,L;C(J)(L),P;C	84a,S;U	P,S,X;Ak$2,X,F;W	F,a4;C	E,80a;A	J,112a;I	P<<2,E,H;A	G,E;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	80a,E;A	112a,J;A	96a,L;C	84a,S;a4:A	88a,F;C	E,(J)(F);C	S,(J)(L)
C	l0+8(FP),H
C	l1+12(FP),K
C	76a,L;A	J,G;A	104a,J;R	a0;a5:
d(c)
a6:A	Z,E;A	g,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Af$0

TEXT ·Fn14526(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a2;U$32,F,F;A	32(E),G;C	F,80(E);N	K,a0;A	f,F;R	a1;a0:I$44,K,F;D	F,F;C(G)(F),F;Q$4,F;AT	EQ,F;a1:W	F,a4;I$36,K,F;D	F,F;C(G)(F),F;I$40,K,J;D	J,J;C(G)(J),L;Q	F,L;AS	ah;R	a5;a2:O Hp25(SB);a3:Af$0;R	a3;a4:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a5:I$12,K,K;D	K,K;C(G)(K),K;W	K,a4
A	E,m+0(FP)
C	H,l0+8(FP)
R	a7;a6:A	K,E
C	l0+8(FP),H
A	F,K;a7:C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	ad;C	K,68a;U$32,F,F;C	F,80(E);A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn14579(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;N	E,a8;C	68a,G;R	ac;a8:C	68a,G;I$36,G,J;D	J,J;C(F)(J),J;I$40,G,L;D	L,L;C(F)(L),P;Q	J,P;At	a9
C	l0+8(FP),H
R	ag;a9:I$12,G,J;D	J,J;C(F)(J),J;W	J,ac;R	ab;aa:A	E,K;A	G,J;ab:C	J,64a;A	K,E
C	l0+8(FP),H
A	J,K;A E,8a;V(H,K),16a;O ·Fn14526(SB)
A	m+0(FP),E
A	32(E),F;C	64a,G;I$8,G,G;D	G,G;C(F)(G),G;N	G,aa;A	E,K;C	68a,G;ac:C	80(K),J;I$32,J,J;C	J,80(K);I$8,G,G;D	G,G;C(F)(G),F;N	F,a6;R	af;ad:O Hp25(SB);ae:Af$0;R	ae;af:A	K,E;R	a4;ag:A	·_consts+1088(SB),P;I	H,P,P;D	P,P;C(F)(P),S;Q$126,S;AR	ac;I$68,H,X;D	X,X;C(F)(X),X;I$84,X,X;D	X,X;C(F)(X),X;I	X,J,X;D	X,X;Y(F)(X),X;I$1,S,T;C	T,(F)(P);I	H,S,P;A$6464,S;I	S,P,P;D	P,P;k	X,(F)(P);I$1,J,J;C(F)(L),P;Q	J,P;AS	ag;R	a9;ah:A	·_consts+1088(SB),L;I	H,L,L;D	L,L;C(G)(L),P;Q$126,P;AR	a4;I$68,H,S;D	S,S;C(G)(S),S;I$84,S,S;D	S,S;C(G)(S),S;I	S,F,S;D	S,S;Y(G)(S),S;I$1,P,X;C	X,(G)(L);I	H,P,L;A$6464,P;I	P,L,L;D	L,L;k	S,(G)(L);I$1,F,F;C(G)(J),L;Q	F,L;AS	ah;R	a5

TEXT ·Fn1459(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;C	80(E),J;C	J,84a;U$32,J,L;C	L,92a;C	L,80(E);I$28,H,L;D	L,L;C(G)(L),H;U$16,J,L;D	L,L;U$4,J,P;C	P,(G)(L);U$16,J,F;A$9240643,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;AD$1,E;AA	a3;A	32(G),J;C	84a,L;U$4,L,P;D	P,P;C(J)(P),S;I$16,S,S;D	S,S;C(J)(S),S;AQ$31,S,a1
C	l0+8(FP),S
I$16,S,S;D	S,S;C(J)(S),S;U$16,S,X;D	X,T;C(J)(T),T;N	T,a0;I$16,S,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;C	92a,F;D	F,P;C	L,(J)(P);A	G,E;A	f,H;A$9202913,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a2;R	a3;a0:A	P,96a;C	X,88a;A	G,E
C	l1+12(FP),H
C	l2+16(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),P
C	l1+12(FP),S
D	S,S;C(P)(S),S;A	96a,X;C(P)(X),G;U$16,S,K;C	88a,H;A	f,F;A	f,J;A$10399680,L;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn1672(SB)
A	m+0(FP),P
C	40(P),S;N	S,a2;A	P,G;R	a3;a1:A	G,E;A$1,H;A$8841766,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),G
C	40(G),J;W	J,a3;a2:
d(c)
a3:C	84a,E;C	E,80(G)
d(c)

TEXT ·Fn14665(SB),$192-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;W	F,a4;A	32(E),J;I$24,F,L;D	L,L;C(J)(L),P;W	P,a3;D	P,G;k(J)(G),G;Q$127,G;AS	a0;A	·_consts+1128(SB),S;I	G<<2,S,S;D	S,S;C(J)(S),J;AJ$1,J,$1,J;R	a1;a0:A	f,J;a1:N	J,a6
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	L,176a;C	P,80a;C	G,76a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,104a
A	m+0(FP),E
A	32(E),K;A	·_consts+1096(SB),F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	104a,G;Q	G,E;j	a2;C	76a,E;A$8808122,H;C	80a,G;R	av;a2:C	80a,E;A$8808122,H;R	a7;a3:A$598,G;R	a5;a4:A$598,G;a5:A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn14611(SB)
A	m+0(FP),J
C	40(J),J;W	J,a6
d(c)
a6:
d(c)
a7:D	E,J;k(F)(J),J;D	H,L;k(F)(L),L;Q	J,L;A$1,J;A$-1,L;AF	LT,J,L,J;a8:W	J,a6;A	176a,J;C(F)(J),L;W	L,aa;C	L,92a;D	L,G;k(F)(G),H;C	H,172a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,96a
A	m+0(FP),E
A	32(E),K;A	·_consts+1104(SB),F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	96a,G;Q	G,E;j	a9;C	172a,E;A$8866373,H;C	92a,G;R	as;a9:C	92a,E;A$8866373,H;R	ab;aa:A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$555,G;R	a5;ab:D	E,J;k(F)(J),J;D	H,L;k(F)(L),L;Q	J,L;A$1,J;A$-1,L;AF	LT,J,L,J;ac:W	J,a6;A	176a,J;C(F)(J),L;W	L,ae;C	L,88a;D	L,G;k(F)(G),H;C	H,156a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,136a
A	m+0(FP),E
A	32(E),K;A	·_consts+1112(SB),F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	136a,G;Q	G,E;j	ad;C	156a,E;A$8485787,H;C	88a,G;R	ap;ad:C	88a,E;A$8485787,H;R	af;ae:A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$555,G;R	a5;af:D	E,J;k(F)(J),J;D	H,L;k(F)(L),L;Q	J,L;A$1,J;A$-1,L;AF	LT,J,L,J;ag:W	J,a6;A	176a,J;C(F)(J),J;W	J,ai;C	J,84a;D	J,G;k(F)(G),H;C	H,120a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,128a
A	m+0(FP),E
A	32(E),K;A	·_consts+1120(SB),F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	128a,G;Q	G,E;j	ah;C	120a,E;A$8689801,H;C	84a,G;R	am;ah:C	84a,E;A$8689801,H;R	aj;ai:A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$555,G;R	a5;aj:D	E,J;k(F)(J),J;D	H,L;k(F)(L),L;Q	J,L;A$1,J;A$-1,L;AF	LT,J,L,J;ak:W	J,a6;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$555,G;R	a5;al:C	108a,E;C	112a,H;C	116a,G;am:Ag$255,E;AA	an;C	H,112a;I$1,G,G;C	G,116a;D	G,G;k(F)(G),H;C	H,108a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,124a
A	m+0(FP),E
A	32(E),K;C	112a,F;I$1,F,F;C	F,112a;D	F,F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	124a,G;Q	G,E;AA	al;C	116a,E;C	112a,H;R	aj;an:A	f,J;R	ak;ao:C	144a,E;C	148a,H;C	152a,G;ap:Ag$255,E;AA	aq;C	H,148a;I$1,G,G;C	G,152a;D	G,G;k(F)(G),H;C	H,144a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,132a
A	m+0(FP),E
A	32(E),K;C	148a,F;I$1,F,F;C	F,148a;D	F,F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	132a,G;Q	G,E;AA	ao;C	152a,E;C	148a,H;R	af;aq:A	f,J;R	ag;ar:C	160a,E;C	164a,H;C	168a,G;as:Ag$255,E;AA	at;C	H,164a;I$1,G,G;C	G,168a;D	G,G;k(F)(G),H;C	H,160a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,140a
A	m+0(FP),E
A	32(E),K;C	164a,F;I$1,F,F;C	F,164a;D	F,F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	140a,G;Q	G,E;AA	ar;C	168a,E;C	164a,H;R	ab;at:A	f,J;R	ac;au:C	64a,E;C	68a,H;C	72a,G;av:Ag$255,E;AA	aw;C	H,68a;I$1,G,G;C	G,72a;D	G,G;k(F)(G),H;C	H,64a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),K;C	68a,F;I$1,F,F;C	F,68a;D	F,F;k(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14713(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	100a,G;Q	G,E;AA	au;C	72a,E;C	68a,H;R	a7;aw:A	f,J;R	a8

TEXT ·Fn1485(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$48,J,L;C	L,76a;C	L,80(E);I$28,H,L;D	L,L;C(G)(L),H;A	·_consts+112(SB),L;C(G)(L),L;U$24,J,P;D	P,P;C	L,(G)(P);U$32,J,L;D	L,L;U$4,J,P;C	P,(G)(L);U$28,J,L;D	L,L;U$12,J,P;C	P,(G)(L);U$32,J,F;A$9240855,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ae;N	E,ag;A	32(G),J;C	68a,L;U$4,L,P;D	P,P;C(J)(P),P;C	P,72a;I$16,P,S;D	S,S;A	S,80a;C(J)(S),X;Q$11,X;j	a1;I$20,P,H;A	G,E;A$11,K;A$8747646,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;N	E,a0;A$1,E;R	a8;a0:A	80a,P;C(L)(P),X;A	J,G;C	72a,P;A	80a,S;A	L,J;C	68a,L;a1:Q$10,X;j	a3;I$20,P,H;A	G,E;A$10,K;A$8747635,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;N	E,a2;A$2,E;R	a8;a2:A	80a,P;C(L)(P),X;A	J,G;C	72a,P;A	80a,S;A	L,J;C	68a,L;a3:Q$9,X;j	a5;I$20,P,H;A	G,E;A$9,K;A$9006939,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;N	E,a4;A$3,E;R	a8;a4:A	80a,P;C(L)(P),X;A	J,G;C	72a,P;A	L,J;C	68a,L;a5:Q$8,X;AA	a6;A$-1,E;R	a9;a6:I$20,P,H;A	G,E;A$8,K;A$9006521,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;W	E,a7;A	J,G;A	L,J;A$-1,E;C	68a,L;R	a9;a7:A$4,E;a8:C	68a,P;U$8,P,S;D	S,S;C	E,(L)(S);A	J,G;A	L,J;A	f,E;A	P,L;a9:W	E,ad
C	l0+8(FP),P
I$16,P,P;D	P,P;C(J)(P),P;U$16,P,S;D	S,S;C(J)(S),S;W	S,ac;U$12,P,F;D	F,F;C(J)(F),F;W	F,aa;I$4,F,F;D	F,F;C(J)(F),F;N	F,ab;aa:A$10401464,F;ab:I$9,F,F;D	F,F;Y(J)(F),K;A	G,E;A$12,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),G;N	G,ae;A	F,G;R	ag;ac:I$16,P,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;C	76a,F;D	F,P;C	L,(J)(P);A	G,E;A	f,H;A$9202913,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,ae;R	ag;ad:U$8,L,P;D	P,P;C(J)(P),F;U$12,L,L;D	L,L;C(J)(L),J;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
A	J,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn1487(SB)
A	m+0(FP),J
C	40(J),L;W	L,af;ae:
d(c)
af:A	J,G;ag:C	68a,E;C	E,80(G)
d(c)

TEXT ·Fn1486(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$16,K,G;D	G,G;C(F)(G),G;Q$11,G;j	a1;A$8747626,J;Q	J,K;j	a0;A	f,J;R	aq;a0:I$20,K,J;A$8747646,E;A$11,L;R	ao;a1:Q$10,G;j	a3;A$8747615,J;Q	J,K;j	a2;A	f,J;R	am;a2:I$20,K,J;A$8747635,E;A$10,L;R	ak;a3:Q$9,G;j	a5;A$9006919,J;Q	J,K;j	a4;A	f,J;R	ai;a4:I$20,K,J;A$9006939,E;A$9,L;R	ag;a5:Q$8,G;j	a7;A$9006501,G;Q	G,K;AA	a6;I$20,K,K;A$9006521,E;A$8,G;R	ad;a6:A	f,E;R	a9;a7:A$-1,E;a8:
C E,r0+16(FP)
d(c)
a9:W	E,aa;A$-1,E;R	a8;aa:A$4,E;ab:D	H,H;C	E,(F)(H);A	f,E;R	a8;ac:U$1,G,G;I$1,K,K;I$1,E,E;ad:D	K,J;Y(F)(J),J;A	·_consts+120(SB),L;I	L,J,J;D	J,J;Y(F)(J),J;D	E,P;Y(F)(P),P;I	L,P,L;D	L,L;Y(F)(L),L;Q	J,L;j	ae;Q$1,G;j	ac;A	f,E;R	a9;ae:U	L,J,E;R	a9;af:U$1,L,L;I$1,J,J;I$1,E,E;ag:D	J,P;Y(F)(P),P;A	·_consts+120(SB),S;I	S,P,P;D	P,P;Y(F)(P),P;D	E,X;Y(F)(X),X;I	S,X,S;D	S,S;Y(F)(S),S;Q	P,S;j	ah;Q$1,L;j	af;A	f,J;R	ai;ah:U	S,P,J;ai:N	J,a5;A$3,E;R	ab;aj:U$1,L,L;I$1,J,J;I$1,E,E;ak:D	J,P;Y(F)(P),P;A	·_consts+120(SB),S;I	S,P,P;D	P,P;Y(F)(P),P;D	E,X;Y(F)(X),X;I	S,X,S;D	S,S;Y(F)(S),S;Q	P,S;j	al;Q$1,L;j	aj;A	f,J;R	am;al:U	S,P,J;am:N	J,a3;A$2,E;R	ab;an:U$1,L,L;I$1,J,J;I$1,E,E;ao:D	J,P;Y(F)(P),P;A	·_consts+120(SB),S;I	S,P,P;D	P,P;Y(F)(P),P;D	E,X;Y(F)(X),X;I	S,X,S;D	S,S;Y(F)(S),S;Q	P,S;j	ap;Q$1,L;j	an;A	f,J;R	aq;ap:U	S,P,J;aq:N	J,a1;A$1,E;R	ab

TEXT ·Fn15011(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;W	H,ad;A	32(E),G;I$32,H,J;D	J,J;C(G)(J),J;W	J,ac;I$36,H,J;D	J,J;C(G)(J),J;W	J,ab;I$28,H,J;D	J,J;C(G)(J),J;W	J,aa;D	J,L;C(G)(L),L;Q	L,H;j	a9;I$4,J,L;D	L,L;C(G)(L),P;A$16180,S;U	S,P,S;Q$31,S;AS	a8;C	J,76a;A	L,80a;I$12,J,S;D	S,S;C(G)(S),S;W	S,a0;A$16190,S;Q	S,P;AA	a1;A$-2,E;R	ae;a0:A$16190,S;Q	S,P;j	af;a1:Q$1,F;AA	a7;W	K,a6;Q$16,F;Am	a3;A$5552,P;Q	P,F;Am	a2;A	F,S;A	K,X;A	f,T;A$1,Z;R	b1;a2:A	F,P;A	K,S;A$1,X;A	f,T;R	aq;a3:W	F,a5;AB$3,F,P;N	P,a4;A	K,P;A	F,S;A	f,Z;A$1,T;R	am;a4:A	K,S;A	F,X;A$1,T;A	f,Z;R	al;a5:A$1,P;A	f,S;R	aj;a6:A$1,P;R	ai;a7:D	K,P;Y(G)(P),P;I$1,P,P;Ak$16,P,S;I$983040,S,X;A$65520,T;Q	T,P;AF	HI,X,S,S;AO	P,S,P;R	ai;a8:A$-2,E;R	ae;a9:A$-2,E;R	ae;aa:A$-2,E;R	ae;ab:A$-2,E;R	ae;ac:A$-2,E;R	ae;ad:A$-2,E;ae:
C E,r0+24(FP)
d(c)
af:
A	E,m+0(FP)
I	K,F,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15009(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ah;A	32(G),H;N	E,ag;C	76a,K;I$16,K,K;D	K,K;A$1,F;C	F,(H)(K);A	f,E;R	ae;ag:A	80a,K;A$16210,F;C	F,(H)(K);A$-4,E
C E,r0+24(FP)
d(c)
ah:A	f,E
C E,r0+24(FP)
d(c)
ai:I$28,J,S;D	S,S;C(G)(S),G;Q	G,P;AA	af;A$-3,E;R	ae;aj:A$65521,X;U	X,P,X;D	S,T;A$2147975281,Z;BB	Z,T,T;Aw$47,T,T;A$65521,Z;Ay	T,S,Z,S;A$65520,T;Q	T,P;AF	HI,X,P,X;AO	S<<16,X,P;R	ai;ak:U$1,P,P;A	g,K;A	l,F;al:I$1,K,g;U$1,F,l;D	K,q;Y(G)(q),q;I	T,q,T;I	Z,T,Z;Q$1,P;j	ak;A	S,P;A	X,S;A	g,K;A	l,F;am:Q$4,S;AK	ao;A	P,K;A	S,F;A	T,P;A	Z,S;R	aj;an:U$4,F,F;I$4,K,K;A	l,T;A	X,Z;ao:D	K,X;Y(G)(X),X;I	T,X,X;I$1,K,T;D	T,T;Y(G)(T),T;I	T,X,T;I$2,K,g;D	g,g;Y(G)(g),g;I	g,T,g;I$3,K,l;D	l,l;Y(G)(l),l;I	l,g,l;I	Z,X,X;I	T,X,X;I	g,X,X;I	l,X,X;Q$4,F;j	an;A	P,K;A	S,F;A	l,P;A	X,S;R	aj;ap:A	T,K;A	Z,F;A	X,T;A	n,X;aq:D	K,Z;Y(G)(Z),Z;I	X,Z,X;I$1,K,Z;D	Z,Z;Y(G)(Z),Z;I	Z,X,Z;I$2,K,g;D	g,g;Y(G)(g),g;I	g,Z,g;I$3,K,l;D	l,l;Y(G)(l),l;I	l,g,l;I$4,K,q;D	q,q;Y(G)(q),q;I	q,l,q;I$5,K,s;D	s,s;Y(G)(s),s;I	s,q,s;I$6,K,r;D	r,r;Y(G)(r),r;I	r,s,r;I$7,K,z;D	z,z;Y(G)(z),z;I	z,r,z;I$8,K,u;D	u,u;Y(G)(u),u;I	u,z,u;I$9,K,y;D	y,y;Y(G)(y),y;I	y,u,y;I$10,K,w;D	w,w;Y(G)(w),w;I	w,y,w;I$11,K,AE;D	AE,AE;Y(G)(AE),AE;I	AE,w,AE;I$12,K,AI;D	AI,AI;Y(G)(AI),AI;I	AI,AE,AI;I$13,K,AN;D	AN,AN;Y(G)(AN),AN;I	AN,AI,AN;I$14,K,AP;D	AP,AP;Y(G)(AP),AP;I	AP,AN,AP;I$15,K,n;D	n,n;Y(G)(n),n;I	n,AP,n;I	T,X,X;I	Z,X,X;I	g,X,X;I	l,X,X;I	q,X,X;I	s,X,X;I	r,X,X;I	z,X,X;I	u,X,X;I	y,X,X;I	w,X,X;I	AE,X,X;I	AI,X,X;I	AN,X,X;I	AP,X,X;I	n,X,X;I$16,K,T;U$16,F,Z;Q$15,Z;AS	ap;Q$16,F;j	at;ar:D	X,T;D	n,Z;A$2147975281,g;BB	g,T,T;Aw$47,T,T;BB	g,Z,Z;Aw$47,Z,Z;A$65521,g;Ay	g,X,T,X;Ay	g,n,Z,T;as:AO	X<<16,T,X;A	S,K;A	P,F;A	X,P;R	ai;at:AB$3,Z,g;W	g,au;A	Z,K;R	az;au:A	Z,K;av:Q$4,K;AK	ax;R	ar;aw:U$4,Z,Z;I$4,T,T;A	s,n;ax:D	T,g;Y(G)(g),g;I	n,g,g;I$1,T,l;D	l,l;Y(G)(l),l;I	l,g,l;I$2,T,q;D	q,q;Y(G)(q),q;I	q,l,q;I$3,T,s;D	s,s;Y(G)(s),s;I	s,q,s;I	X,g,X;I	l,X,X;I	q,X,X;I	s,X,X;Q$4,Z;j	aw;A	s,n;R	ar;ay:U$1,g,g;A	T,n;A	l,T;az:I$1,T,l;U$1,Z,Z;D	T,T;Y(G)(T),T;I	n,T,T;I	X,T,X;Q$1,g;j	ay;A	T,n;A	l,T;R	av;b0:A	T,F;A	q,K;A	L,T;A	80a,L;b1:A	f,g;R	b3;b2:I$16,g,g;A	l,Z;A	L,T;A	80a,L;b3:I	g,K,l;D	l,q;Y(G)(q),q;I	Z,q,Z;I$1,l,q;D	q,q;Y(G)(q),q;I	q,Z,q;I$2,l,s;D	s,s;Y(G)(s),s;I	s,q,s;I$3,l,r;D	r,r;Y(G)(r),r;I	r,s,r;I$4,l,z;D	z,z;Y(G)(z),z;I	z,r,z;I$5,l,u;D	u,u;Y(G)(u),u;I	u,z,u;I$6,l,y;D	y,y;Y(G)(y),y;I	y,u,y;I$7,l,w;D	w,w;Y(G)(w),w;I	w,y,w;I$8,l,AE;D	AE,AE;Y(G)(AE),AE;I	AE,w,AE;I$9,l,AI;D	AI,AI;Y(G)(AI),AI;I	AI,AE,AI;I$10,l,AN;D	AN,AN;Y(G)(AN),AN;I	AN,AI,AN;I$11,l,AP;D	AP,AP;Y(G)(AP),AP;I	AP,AN,AP;I$12,l,n;D	n,n;Y(G)(n),n;I	n,AP,n;I$13,l,c;D	c,c;Y(G)(c),c;I	c,n,c;I$14,l,L;D	L,L;Y(G)(L),L;I	L,c,L;I$15,l,l;D	l,l;Y(G)(l),l;I	l,L,l;I	T,Z,T;I	q,T,T;I	s,T,T;I	r,T,T;I	z,T,T;I	u,T,T;I	y,T,T;I	w,T,T;I	AE,T,T;I	AI,T,T;I	AN,T,T;I	AP,T,T;I	n,T,T;I	c,T,T;I	L,T,L;I	l,L,L;A$5536,T;Q	T,g;j	b2;U	P,F,T;D	L,Z;D	l,g;A$2147975281,q;BB	q,Z,Z;Aw$47,Z,Z;BB	q,g,g;Aw$47,g,g;I	K,P,q;A$65521,s;Ay	Z,L,s,L;Ay	g,l,s,Z;A$5551,g;Q	g,T;AS	b0;Q	P,F;AA	b5;Q$16,T;AK	b4;A	S,P;A	X,S;A	Z,n;A	L,X;A	80a,L;A	T,Z;A	q,T;R	at;b4:A	S,P;A	X,S;A	T,F;A	Z,X;A	L,T;A	q,K;A	80a,L;R	aq;b5:A	S,P;A	X,S;A	L,X;A	Z,T;A	80a,L;R	as

TEXT ·Fn15061(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;A	32(E),J;Q$65536,G;Aj	a0;O Hp25(SB);R	ai;a0:U$32,F,F;C	F,80(E);N	H,a1;A$-2,H;R	a9;a1:I$32,H,F;D	F,F;C(J)(F),G;N	G,a2;A$-2,H;R	a9;a2:D	G,L;C(J)(L),L;Q	L,H;AA	a3;A$-2,H;R	a9;a3:
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,48a;C	G,44a;I$16,G,L;D	L,L;C(J)(L),K;W	K,a4;I$44,H,L;D	L,L;I$40,H,P;D	P,P;C(J)(P),P;AC	56(E),(S,X);C(J)(L),J;v	X,P;AK	ah;I	P<<4,S,L;AC(L),(L,n);A	Ty6(SB),P;v	P,L;j	ag;A(n),F;A	J,H;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),J
C	l0+8(FP),H
A	48a,F;C	44a,G;a4:I$20,G,L;D	L,L;C(J)(L),K;W	K,a5;I$44,H,L;D	L,L;I$40,H,P;D	P,P;C(J)(P),P;AC	56(E),(S,X);C(J)(L),J;v	X,P;AK	af;I	P<<4,S,L;AC(L),(L,n);A	Ty6(SB),P;v	P,L;j	ae;A(n),F;A	J,H;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),J
C	l0+8(FP),H
A	48a,F;C	44a,G;a5:I$24,G,G;D	G,G;C(J)(G),K;W	K,a6;I$44,H,G;D	G,G;I$40,H,L;D	L,L;C(J)(L),L;AC	56(E),(P,S);C(J)(G),G;v	S,L;AK	ad;I	L<<4,P,J;AC(J),(J,n);A	Ty6(SB),L;v	L,J;j	ac;A(n),F;A	G,H;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),J
C	l0+8(FP),H
A	48a,F;a6:I$44,H,G;D	G,G;I$40,H,L;D	L,L;C(J)(L),L;AC	56(E),(P,S);C(J)(G),H;C(J)(F),K;v	S,L;AK	ab;I	L<<4,P,G;AC(G),(G,n);A	Ty6(SB),J;v	J,G;j	aa;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;W	G,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:A	32(F),H;A	48a,K;C	f,(H)(K);A	F,E;A	f,H;a9:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
d(c)
aa:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	J,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:R	ai

TEXT ·Fn1508(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;N	H,a0;A	f,G;R	a2;a0:D	H,G;C(F)(G),G;N	G,a1;A	f,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
W	G,a6;I$48,G,J;D	J,J;C(F)(J),J;Q$3,J;j	a5;I$40,G,G;D	G,G;C(F)(G),H;W	H,a4
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a3;C	E,72a;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E;C	76a,F;A	80a,G;a3:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(G)(K);D	H,H;C	E,(G)(H);I	F,E,H;I$20,H,H;D	H,H;k	f,(G)(H);A	f,E
C E,r0+16(FP)
d(c)
a4:I$8,K,H;D	H,H;A$6,G;C	G,(F)(H);A	·_consts+128(SB),H;C(F)(H),H;D	K,K;C	H,(F)(K);A	f,E
C E,r0+16(FP)
d(c)
a5:I$8,K,H;D	H,H;A$1,K;C	K,(F)(H);A	f,E
C E,r0+16(FP)
d(c)
a6:A$11,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;W	F,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:A$-1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn15100(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$24,H,H;D	H,H;C(F)(H),H;A$15104,G;AH	H,G,G;AM$17,H,H;A	f,E;R	a1;a0:I	J,G,J;I	J<<3,J,G;I	G,H,J;AM$25,J,J;I	J<<2,J,H;I$2,E,E;a1:I	E,K,J;D	J,L;Y(F)(L),L;W	L,a2;I	G,L,G;I	G<<3,G,G;I	H,G,H;AM$25,H,H;I	H<<2,H,H;AD$2,E;AA	a2;I$1,J,J;D	J,J;Y(F)(J),J;N	J,a0;a2:AH	H,G,K;AM$18,H,F;I	K,F,K;AH	H,K,H;AM$6,K,F;I	H,F,H;AH	K,H,K;AM$27,H,F;I	K,F,K;AH	H,K,H;AM$8,K,K;I	H,K,H;AO$-2147483648,H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn1517(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,80a;U$16,J,L;C	L,80(E);I$28,H,L;D	L,L;C(G)(L),L;Q$1,L;j	a4
C	K,l1+12(FP)
I$56,H,L;D	L,L;Y(G)(L),L;I$48,H,P;Q$6,L;j	a0;D	P,L;C(G)(L),L;R	a1;a0:
C	H,l0+8(FP)
C	P,84a;A	P,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;W	E,a3;A	32(F),G
C	l0+8(FP),H
C	80a,J;A	E,L;A	F,E;a1:I$16,H,P;D	P,P;C(G)(P),F;U$8,J,H;A	L,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1518(SB)
A	m+0(FP),E
C	40(E),G;N	G,a7;A	32(E),G;C	80a,J;U$4,J,L;D	L,L;C(G)(L),H;N	H,a2
C	l1+12(FP),H
I$8,H,H;D	H,H;A$1,K;C	K,(G)(H);R	a6;a2:U$8,J,J;D	J,J;C(G)(J),F
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1735(SB)
A	m+0(FP),G
C	40(G),J;N	J,a7;A	G,E;C	80a,J;R	a6;a3:A	F,E;A$9,H;A$1,K;A$4,F;C	84a,G;R	a5;a4:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$1,H;A	f,K;A	f,F;A	f,G;a5:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a7;A	L,E;C	80a,J;a6:C	J,80(E)
d(c)
a7:
d(c)

TEXT ·Fn15382(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;A	·_consts+48(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a9;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A(n),K;A$60,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a4;W	E,a5;C	E,76a;A	32(K),F;I$8,E,G;D	G,G;A	f,(F)(G);D	E,J;A	f,(F)(J);I$56,E,J;D	J,J;C	f,(F)(J);I$48,E,J;D	J,J;A	f,(F)(J);I$40,E,J;D	J,J;A	f,(F)(J);I$32,E,L;D	L,L;A	f,(F)(L);I$24,E,L;D	L,L;A	f,(F)(L);I$16,E,L;D	L,L;A	f,(F)(L);A$24056016,L;C	L,(F)(G);I$4,E,G;D	G,G;A$3,L;C	L,(F)(G)
C	l0+8(FP),H
W	H,a0;A	J,80a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),F;A	80a,G;C	E,(F)(G);W	E,a3;C	76a,E;a0:A	·_consts+1136(SB),G;C(F)(G),G;W	G,a2;A	·_consts+1144(SB),G;C(F)(G),F;W	F,a1;AC	56(K),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),H;v	H,F;j	a6;A(n),F;A	E,H;A	K,E;O(F)
A	m+0(FP),K
C	40(K),K;N	K,a4;C	76a,E
C E,r0+16(FP)
d(c)
a1:
C E,r0+16(FP)
d(c)
a2:
C E,r0+16(FP)
d(c)
a3:A	K,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn15359(SB)
A	m+0(FP),K
C	40(K),K;W	K,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Af$0

TEXT ·Fn15531(SB),$160-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),Z;U$16,Z,T;A	32(E),g;C	T,80(E);N	H,a0;A	f,H;R	a5;a0:
A	E,m+0(FP)
C	Z,124a;W	K,a4;I$28,H,G;D	G,G;A	G,144a;Y(g)(G),J;AU$1,J,a1;D	H,J;C(g)(J),J;I$36,J,L;D	L,L;C(g)(L),P;C	f,(g)(L);R	a2;a1:A	f,J;A	f,P;a2:C	P,128a;C	J,132a;I$36,H,G;D	G,G;A	G,136a;A$1,J;C	J,(g)(G);I$32,H,G;D	G,G;C	K,(g)(G);I$68,K,G;D	G,G;C(g)(G),G;A$10366,K;A	H,F;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15180(SB)
A	m+0(FP),G
C	40(G),J;N	J,a6;A	32(G),H;A	144a,K;Y(H)(K),K;AU$1,K,a3;C	132a,K;I$36,K,K;D	K,K;C	128a,F;C	F,(H)(K);a3:A	136a,K;C(H)(K),H;A	G,E;C	124a,Z;R	a5;a4:D	T,Z;C	f,(g)(Z);A	f,K;A$521,F;A$2,G;A	f,J;A	f,L;A	f,P;A	f,S;A$9776118,X;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;O ·gcasmFwdFn15486(SB);C 56a,E
A	m+0(FP),Z
C	40(Z),g;N	g,a6;A	Z,E;C	124a,Z;A	f,H;a5:C	Z,80(E);A	H,E
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn15536(SB),$208-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),Z;U$16,Z,T;A	32(E),g;C	T,80(E);W	H,a1;I$48,H,l;D	l,l;C(g)(l),l;Q$3,l;j	a1;I$40,H,l;D	l,l;C(g)(l),J;W	J,a1;I$32,H,l;D	l,l;C(g)(l),l;W	l,a2;I$44,l,q;D	q,q;C(g)(q),q;W	q,a2
A	E,m+0(FP)
C	K,l1+12(FP)
C	Z,180a;C	T,140a;C	J,160a;C	l,136a;I$36,q,q;D	q,q;C(g)(q),q;W	q,a3;I$4,q,s;D	s,s;C(g)(s),s;N	s,a0;A	f,q;R	b0;a0:I$16,q,r;D	r,r;C(g)(r),r;D	J,z;Y(g)(z),z;A$15104,u;AH	r,u,u;AM$17,r,r;W	z,an;I$1,J,y;R	b2;a1:C	Z,80(E)
d(c)
a2:I$36,K,H;D	H,H;C	f,(g)(H);R	a1;a3:I$48,l,q;D	q,q;C(g)(q),q;W	q,a5;I$36,q,q;D	q,q;C(g)(q),q;W	q,a5;I$4,q,s;D	s,s;C(g)(s),s;W	s,a4;I$16,q,r;D	r,r;C(g)(r),r;D	J,z;Y(g)(z),z;A$15104,u;AH	r,u,u;AM$17,r,r;W	z,a8;I$1,J,y;R	am;a4:A	f,H;R	a7;a5:U$12,Z,Z;D	Z,Z;A	f,(g)(Z);D	T,Z;C	J,(g)(Z);A	K,H;A	l,K;A$537,F;A$2,G;A	f,L;A	f,P;A	f,S;A$9766266,X;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;O ·gcasmFwdFn15486(SB);C 56a,E
A	m+0(FP),Z
C	40(Z),g;N	g,a6;A	32(Z),g;A	Z,E
C	l1+12(FP),K
C	180a,Z;R	a2;a6:
d(c)
a7:N	H,a1;R	a5;a8:D	q,z;C(g)(z),z;A$81,y;Au	u,y,y;I	u<<3,u,u;I	r,u,r;U$1,s,s;AM$25,r,r;I	r<<2,r,r;I	y,r,r;AM$25,r,r;I	r<<2,r,r;AH	r,y,u;AM$18,r,y;I	y,u,u;AH	r,u,r;AM$6,u,y;I	y,r,r;AH	r,u,u;AM$27,r,y;I	y,u,u;AH	r,u,r;AM$8,u,u;I	r,u,r;AB	r,s,u;Ak$2,u,y;I	y<<2,y,y;I	z,y,y;D	y,w;C(g)(w),w;W	w,a9;C	q,144a;C	z,168a;C	r,164a;C	s,196a;C	u,184a;A	f,H;R	ab;a9:A	f,H;R	a7;aa:A	AE,w;A	AI,H;ab:AO$-2147483648,r,AE;Q	AE,w;j	af;C	y,152a;C	H,192a;I$4,y,w;D	w,w;I$12,q,AE;D	AE,AE;C(g)(w),w;C(g)(AE),AE;W	AE,ac;Q	J,w;j	ac;I$8,y,AE;D	AE,AE;C(g)(AE),AE;N	AE,ac;I$12,y,AE;D	AE,AE;C(g)(AE),AE;W	AE,ak;ac:A	w,H;A	J,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,ad;A	F,E;C	192a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	180a,Z;C	136a,l;C	144a,q;C	196a,s;C	164a,r;C	168a,z;C	184a,u;C	152a,y;A	G,g;R	af;ad:C	152a,Z;I$8,Z,g;D	g,g;C(G)(g),g;W	g,ae;A	F,E;C	192a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;C	144a,q;C	196a,s;C	164a,r;C	168a,z;C	184a,u;A	Z,y;A	G,g;C	180a,Z;R	af;ae:I$12,Z,g;D	g,g;C(G)(g),g;W	g,aj;A	F,E;C	192a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;C	144a,q;C	196a,s;C	164a,r;C	168a,z;C	184a,u;A	Z,y;A	G,g;C	180a,Z;af:I	H,u,w;I$1,w,AE;Ag	s,AE;AA	ag;I$20,y,y;R	ah;ag:A	z,y;ah:D	y,AE;C(g)(AE),AE;W	AE,ai;I$1,H,AI;U	AE,w,w;I$1,w,w;AB	s,w,w;Q	AI,w;AK	aa;A	f,H;R	a7;ai:A	f,H;R	a7;aj:A	F,E
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;A	Z,y;A	G,g;C	180a,Z;ak:I$16,y,q;D	q,q;C(g)(q),H;R	a7;al:I$1,y,y;A	u,H;A	z,u;A	H,z;am:AB$255,z,z;I	u,z,z;I	z<<3,z,z;I	r,z,r;D	y,u;Y(g)(u),u;AM$25,r,r;I	r<<2,r,r;N	u,al;A	z,u;R	a8;an:D	q,z;C(g)(z),z;A$81,y;Au	u,y,w;I	u<<3,u,u;I	r,u,r;U$1,s,s;AM$25,r,r;I	r<<2,r,r;I	r,w,r;AM$25,r,r;I	r<<2,r,r;AH	r,w,u;AM$18,r,w;I	w,u,u;AH	r,u,r;AM$6,u,w;I	w,r,r;AH	r,u,u;AM$27,r,w;I	w,u,u;AH	r,u,r;AM$8,u,u;I	r,u,r;AB	r,s,u;Ak$2,u,w;I	w<<2,w,w;I	z,w,w;D	w,AE;C(g)(AE),AE;N	AE,ao;A	f,q;R	b0;ao:C	q,148a;C	z,188a;C	r,176a;C	s,132a;C	u,172a;A	f,H;R	aq;ap:A	AI,AE;A	AN,H;aq:AO$-2147483648,r,AI;Q	AI,AE;j	au;C	w,156a;C	H,128a;I$4,w,AE;D	AE,AE;I$12,q,AI;D	AI,AI;C(g)(AE),AE;C(g)(AI),AI;W	AI,ar;Q	J,AE;j	ar;I$8,w,AI;D	AI,AI;C(g)(AI),AI;N	AI,ar;I$12,w,AI;D	AI,AI;C(g)(AI),AI;W	AI,az;ar:A	AE,H;A	J,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,as;A	F,E;C	128a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	180a,Z;C	136a,l;C	148a,q;C	132a,s;C	176a,r;C	188a,z;C	172a,u;A$81,y;C	156a,w;A	G,g;R	au;as:C	156a,Z;I$8,Z,g;D	g,g;C(G)(g),g;W	g,at;A	F,E;C	128a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;C	148a,q;C	132a,s;C	176a,r;C	188a,z;C	172a,u;A$81,y;A	Z,w;A	G,g;C	180a,Z;R	au;at:I$12,Z,g;D	g,g;C(G)(g),g;W	g,ay;A	F,E;C	128a,H
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;C	148a,q;C	132a,s;C	176a,r;C	188a,z;C	172a,u;A$81,y;A	Z,w;A	G,g;C	180a,Z;au:I	H,u,AE;I$1,AE,AI;Ag	s,AI;AA	av;I$20,w,w;R	aw;av:A	z,w;aw:D	w,AI;C(g)(AI),AI;W	AI,ax;I$1,H,AN;U	AI,AE,AE;I$1,AE,AE;AB	s,AE,AE;Q	AN,AE;AK	ap;A	f,q;R	b0;ax:A	f,q;R	b0;ay:A	F,E
C	l1+12(FP),K
C	160a,J;C	140a,T;C	136a,l;A$81,y;A	Z,w;A	G,g;C	180a,Z;az:I$16,w,q;D	q,q;C(g)(q),q;b0:W	q,a3;R	a1;b1:I$1,y,y;A	u,H;A	z,u;A	H,z;b2:AB$255,z,z;I	u,z,z;I	z<<3,z,z;I	r,z,r;D	y,u;Y(g)(u),u;AM$25,r,r;I	r<<2,r,r;N	u,b1;A	z,u;R	an

TEXT ·Fn15587(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	H,a1;W	K,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;Q$0,E;Ad	a0
A	m+0(FP),H
A	32(H),H
C	l0+8(FP),K
D	K,F;Y(H)(F),F;W	F,a1
C	l1+12(FP),G
D	G,J;Y(H)(J),J;R	a3;a0:
C	l0+8(FP),E
C E,r0+16(FP)
d(c)
a1:A	f,E
C E,r0+16(FP)
d(c)
a2:I$1,K,K;a3:AB$255,F,F;Q	F,J;j	a6;Q	K,G;AA	a7;A	f,F;R	a5;a4:I$1,F,F;a5:I	K,F,L;D	L,L;Y(H)(L),L;I	G,F,P;D	P,P;Y(H)(P),P;Q	L,P;j	a6;U$1,E,P;Q	P,F;AA	a9;N	L,a4;R	a8;a6:I$1,K,F;D	F,F;Y(H)(F),F;N	F,a2;R	a1;a7:A	K,E
C E,r0+16(FP)
d(c)
a8:A	K,E
C E,r0+16(FP)
d(c)
a9:A	K,E
C E,r0+16(FP)
d(c)

TEXT ·Fn15719(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;U$16,G,J;A	32(E),L;C	J,80(E);N	H,a0;A	f,H;R	ab;a0:I$64,H,J;D	J,J;C(L)(J),J;N	J,a1;A	f,H;R	ab;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,84a;U$4,G,F;A	J,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15405(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a8;A	32(G),L;AU$31,E,a3
C	l0+8(FP),P
I$20,P,S;D	S,S;C(L)(S),H;W	H,a2;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15273(SB)
A	m+0(FP),K
C	40(K),F;N	F,a8;A	32(K),H;R	aa;a2:A	G,E;A	f,H;A	f,K;A	f,F;A$1,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),L
C	40(L),P;N	P,a8;A	32(L),H;A	L,K;R	aa;a3:C	84a,K;U$4,K,F;D	F,F;C(L)(F),F;N	F,a4;A	G,E;A	K,G;A	f,H;R	ab;a4:I$8,F,F;D	F,F;C(L)(F),H;N	H,a5;A	G,E;A	K,G;A	f,H;R	ab;a5:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a8;W	E,a6;C	84a,G;A	E,H;A	K,E;R	ab;a6:A	32(K),L
C	l0+8(FP),P
I$20,P,S;D	S,S;C(L)(S),H;W	H,a7;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn15273(SB)
A	m+0(FP),K
C	40(K),F;N	F,a8;A	32(K),H;R	aa;a7:A	K,E;A	f,H;A	f,K;A	f,F;A$1,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),L
C	40(L),P;W	P,a9;a8:A	f,E
C E,r0+16(FP)
d(c)
a9:A	32(L),H;A	L,K;aa:
C	l0+8(FP),F
I$16,F,G;D	G,G;A$6,J;C	J,(H)(G);D	F,F;A$2,G;C	G,(H)(F);A	K,E;C	84a,G;A	f,H;ab:C	G,80(E);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn15836(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$60,H,P;D	P,P;C(L)(P),P;I$4,P,S;D	S,S;C(L)(S),X;W	X,a6;a0:I$4,X,T;D	T,T;C(L)(T),T;Q$20,T;AS	a5;AB$31,T,T;A$1,Z;Ak	T,Z,T;A$1573248,g;Ag	g,T;j	a4;Ag$24,T;AA	a5;I$28,H,T;D	T,T;Y(L)(T),T;AQ$2,T,a4;I$40,X,T;D	T,T;C(L)(T),T;W	T,a4;R	a2;a1:I$1,T,T;a2:D	T,g;Y(L)(g),g;Q$10,g;AR	a3;W	g,a4;Q$9,g;Aj	a1;R	a5;a3:Q$13,g;AA	a1;Q$32,g;AA	a1;R	a5;a4:I$24,X,X;D	X,X;C(L)(X),X;N	X,a0;R	ag;a5:C	X,(L)(S);N	X,a7;a6:I$8,P,S;D	S,S;C(L)(S),S;Q$0,S;Ad	ab;I$28,P,X;D	X,X;C(L)(X),X;A	f,F;R	ad;a7:N	K,a8;A$-1,E;R	aa;a8:D	P,P;C(L)(P),P;I$8,P,P;D	P,P;C(L)(P),F;I$8,X,P;D	P,P;C(L)(P),G;A$26,K;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15828(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9;A$-1,E
C E,r0+16(FP)
d(c)
a9:A	f,E
C E,r0+16(FP)
d(c)
aa:
C E,r0+16(FP)
d(c)
ab:A	f,E;R	aa;ac:I$4,X,X;A	T,F;ad:D	X,T;C(L)(T),T;N	T,ae;I$1,F,T;Q	T,S;j	ac;R	ab;ae:W	K,af;C	F,84a;I$8,T,S;D	S,S;C(L)(S),F;D	P,P;C(L)(P),P;I$8,P,P;D	P,P;C(L)(P),G;A$27,K;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15828(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9;C	84a,F;af:MVN	F,E
C E,r0+16(FP)
d(c)
ag:A	f,X;R	a5

TEXT ·Fn15884(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;W	H,a4;A	32(E),F;A	·_consts+48(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	aa;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	a9
A	E,m+0(FP)
C	H,l0+8(FP)
A(n),K;A$140,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a2;N	E,a0;A	K,E;A	f,H;A	f,K;A	f,F;A$16,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),L
C	40(L),L;N	L,a2;A	f,E
C E,r0+16(FP)
d(c)
a0:C	E,76a;A	32(K),G;A	G,80a;I$4,E,H;A	K,E;A	f,K;A$136,F;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	76a,G;D	G,J;A$1,L;A	80a,P;C	L,(P)(J);A	·_consts+48(SB),J;C(P)(J),J
A	m+0(FP),E
AC	56(E),(L,P);v	P,J;AK	a8;I	J<<4,L,F;AC(F),(F,n);A	Ty4(SB),H;v	H,F;j	a7;A(n),K;A$12,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a2;N	E,a1;A	K,E;A	f,H;A	f,K;A	f,F;A$16,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),E
C	40(E),L;N	L,a2;A	32(E),F;C	76a,H;I$128,H,G;D	G,G;C	f,(F)(G);A	·_consts+1152(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a6;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a5;A(n),K;O(K)
A	m+0(FP),K
C	40(K),K;N	K,a2;A	f,E
C E,r0+16(FP)
d(c)
a1:A	32(K),H;I$8,E,F;D	F,F;C	f,(H)(F);D	E,F;A	f,(H)(F);C	76a,F;I$128,F,F;D	F,F;C	E,(H)(F);A	K,E;A E,8a;O ·gcasmFwdFn15095(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a2;A	32(H),G;C	76a,J;I$80,J,J;D	J,J;C	E,(G)(J)
C	l0+8(FP),K
A$-1,F;A	E,G;A	H,E;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15102(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	32(G),H;C	76a,K;I$44,K,F;D	F,F;C	E,(H)(F);A	K,E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);Af$0

TEXT ·Fn15935(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,64a;U$16,G,J;C	J,80(E);U$4,G,J;D	J,J;A	J,80a;C	f,(F)(J);D	H,L;A	L,72a;D	K,P;C(F)(P),P;C(F)(L),H;Q$1,P;AA	aj;U$1,P,F;C	F,F;v$25,F;AS	ag;A$·Fn15935_jt108(SB),P;D F,Ar;A(P)(Ar<<3),Ar;R(Ar);AV$0xD296CADB;AV$0xF2B224BB;AV$0xF2C2AE7B;R a1;AV$0xD2998F3B;AV$0xF2B2251B;AV$0xF2D32E7B;R a0;AV$0xD285365B;AV$0xF2B3699B;AV$0xF2DCEE7B;R ai;AV$0xD295B97B;AV$0xF2B2245B;AV$0xF2D32E7B;R a2;AV$0xD28FA03B;AV$0xF2B223BB;AV$0xF2C4AE7B;R a3;AV$0xD28CDBDB;AV$0xF2B2235B;AV$0xF2D42E7B;R a4;AV$0xD288647B;AV$0xF2B222FB;AV$0xF2C2AE7B;R a5;AV$0xD286799B;AV$0xF2B2229B;AV$0xF2D2AE7B;R a6;AV$0xD28DEF5B;AV$0xF2B2C2DB;AV$0xF2D98E7B;R a7;AV$0xD2810A1B;AV$0xF2B2C23B;AV$0xF2C70E7B;R a8;AV$0xD2889E7B;AV$0xF2B2C27B;AV$0xF2C78E7B;R a9;AV$0xD297DE5B;AV$0xF2B2C43B;AV$0xF2C80E7B;R aa;AV$0xD299C93B;AV$0xF2B2C49B;AV$0xF2D80E7B;R ab;AV$0xD290EB9B;AV$0xF2B2C39B;AV$0xF2D90E7B;R ac;AV$0xD288995B;AV$0xF2B2C5BB;AV$0xF2DA8E7B;R ad;AV$0xD2856B3B;AV$0xF2B2C61B;AV$0xF2C78E7B;R ae;AV$0xD297DC3B;AV$0xF2B36B5B;AV$0xF2DF6E7B;R af;a0:A$9512072,F;R	ak;a1:A$8718872,F;R	ak;a2:A$8718586,F;R	ak;a3:A$9530657,F;R	ak;a4:A$9530713,F;R	ak;a5:A$9526375,F;R	ak;a6:A$8731438,F;R	ak;a7:A$8731494,F;R	ak;a8:A$8718477,F;R	ak;a9:A$8718454,F;R	ak;aa:A$8731458,F;R	ak;ab:A$8480636,F;R	ak;ac:A$8480585,F;R	ak;ad:A$8480609,F;R	ak;ae:A$8949671,F;R	ak;af:A$8901933,F;R	ak;ag:Q$2000,P;j	ah;A$8990488,F;R	ak;ah:Q$2001,P;j	ai;A$8719903,F;R	ak;ai:A$8486425,F;R	ak;aj:I$88,K,P;D	P,P;C(F)(P),P;Q$45,P;A$8718586,P;A$8718872,S;AF	EQ,P,S,F;ak:
A	E,m+0(FP)
A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,al;A	32(F),G;A	72a,J;C	E,(G)(J);A	E,H;A$9582283,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,al;C	E,68a;A	32(F),G;A	72a,J;C	E,(G)(J);C	64a,G;U$4,G,H;A	F,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn15945(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,al;C	68a,H;A	E,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,al;A	32(F),G;A	72a,J;C	E,(G)(J);A	E,H;A$9582284,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,al;A	32(F),G;A	72a,J;C	E,(G)(J);A	80a,L;C(G)(L),H;W	H,an;A	·_consts+1152(SB),L;C(G)(L),G;AC	56(F),(L,P);v	P,G;AK	aq;I	G<<4,L,G;AC(G),(E,n);A	Ty1(SB),G;v	G,E;j	ap;A(n),K;A	F,E;O(K)
A	m+0(FP),K
C	40(K),F;W	F,am;al:A	f,E
C E,r0+16(FP)
d(c)
am:A	32(K),H;A	72a,F;C(H)(F),E;R	ao;an:A	F,K;ao:C	64a,H;C	H,80(K)
C E,r0+16(FP)
d(c)
ap:A	G,H;A	Ty2(SB),K;O	Tsig(SB);aq:O	Tbnd(SB);Af$0

TEXT ·Fn16051(SB),$80-8
M
A m+0(FP),E
A	32(E),F;A	·_consts+1160(SB),G;C(F)(G),G;W	G,a3;I$84,G,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn15877(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	·_consts+1160(SB),G;C(F)(G),G;I$28,G,J;D	J,J;C(F)(J),H;W	H,a2;I$12,H,G;D	G,G;C(F)(G),J;W	J,a1;C	H,60a;I$12,J,L;D	L,L;C(F)(L),L;W	L,a0;A	G,64a;I$12,L,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn15877(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	64a,G;C(F)(G),J;I$12,J,J;D	J,J;A	·_consts+1152(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	ab;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	aa;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	64a,G;C(F)(G),J;C	60a,H;a0:A	·_consts+1152(SB),G;C(F)(G),F;AC	56(E),(G,L);v	L,F;AK	a9;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a8;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;C	60a,H;a1:A	·_consts+1152(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a6;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),F;A	·_consts+1160(SB),J;C(F)(J),G;a2:I$28,G,G;D	G,G;C	f,(F)(G);A	·_consts+1160(SB),G;C	f,(F)(G);a3:A	·_consts+1168(SB),G;C(F)(G),H;A$10457,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn15165(SB)
A	m+0(FP),F
C	40(F),G;W	G,a5;a4:
d(c)
a5:A	32(F),E;A	·_consts+1168(SB),H;C	f,(E)(H)
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Af$0

TEXT ·Fn16076(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;D	H,J;Y(G)(J),J;W	J,a0;I$1,H,H;R	a3;a0:D	K,H;Y(G)(H),H;N	H,a1;A	f,E
C E,r0+24(FP)
d(c)
a1:Q$0,F;A$1,H;A$-1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
a2:I$1,H,H;a3:D	K,L;Y(G)(L),L;W	L,ab;U$9,L,P;Q$1,P;At	a4;Q$13,L;j	a5;a4:Q$32,J;AA	a6;R	a7;a5:Q	L,J;Am	aa;j	a9;a6:D	H,J;Y(G)(J),J;I$1,K,K;N	J,a2;R	a0;a7:Q$31,J;AS	a8;Q$0,F;A$1,H;A$-1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
a8:Q$0,F;A$-1,H;A$1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
a9:Q$0,F;A$-1,H;A$1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
aa:Q$0,F;A$1,H;A$-1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
ab:Q$0,F;A$-1,H;A$1,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)

TEXT ·Fn16087(SB),$192-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	G,172a;U$32,G,G;C	G,180a;C	G,80(E);A	f,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15558(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;N	E,a0;A	32(G),r;C	180a,s;D	s,z;A$9754865,u;C	u,(r)(z);A	G,E;A	f,H;A	f,K;A	f,F;A	f,G;A	f,J;A$25,L;A$1516,P;A$3,S;A	f,X;A	f,T;A	f,Z;A	f,g;A	f,l;A$8635152,q;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;V(Z,g),56a;V(l,q),64a;C s,72a;O ·gcasmFwdFn15158(SB);C 80a,E
A	m+0(FP),r
C	40(r),z;N	z,a2;A	f,E;R	a4;a0:C	E,176a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn16081(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),r;W	E,a1;I$16,E,H;D	H,H;A	f,(r)(H);A	K,r;R	a4;a1:C	172a,z;U$16,z,u;D	u,u;A$9830526,y;C	y,(r)(u);U$16,z,s;A	K,E;A	f,H;A	f,K;A	f,F;A	f,G;A	f,J;A$25,L;A$2,P;A$3,S;A	f,X;A	f,T;A	f,Z;A	f,g;A	f,l;A$8635152,q;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;V(Z,g),56a;V(l,q),64a;C s,72a;O ·gcasmFwdFn15158(SB);C 80a,E
A	m+0(FP),E
C	40(E),r;N	r,a2;C	176a,H;A E,8a;C H,16a;O ·gcasmFwdFn15550(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	K,r;A	f,E;a4:C	172a,H;C	H,80(r)
C E,r0+16(FP)
d(c)

TEXT ·Fn16363(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	K,a1;A	32(E),F;I$24,H,G;D	G,G;C(F)(G),J;W	J,a0;I$20,H,L;D	L,L;C(F)(L),P;A	J,S;R	a4;a0:A	f,E;R	a2;a1:A	f,E;a2:
C E,r0+16(FP)
d(c)
a3:U$1,J,J;I$20,P,P;a4:D	P,X;C(F)(X),X;Q	X,K;j	a5;I$4,P,X;D	X,X;C(F)(X),X;N	X,aa;a5:Q$1,J;j	a3
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,80a;A	L,72a;A	f,J;A	f,P;R	a7;a6:I$20,J,J;a7:C(F)(L),X;I	X,J,X;I$4,X,T;D	T,T;C(F)(T),T;W	T,a8;D	X,T;C(F)(T),T;W	T,a8;C	J,68a;C	X,64a;C	P,60a;A	T,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn19822(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ab;A	32(F),G;W	E,a9;A	80a,J;C(G)(J),S;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	68a,J;A	72a,L;C	60a,P;A	G,F;A	80a,G;a8:I$1,P,P;Q	P,S;AS	a6;A	f,E
C E,r0+16(FP)
d(c)
a9:
C	l0+8(FP),H
C	64a,P;A	G,F;aa:D	H,H;C	P,(F)(H);A$1,E;R	a2;ab:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn16401(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;W	H,a9;A	32(E),K;I$32,H,H;D	H,H;C(K)(H),H;Q$769,H;AA	a8;U$768,H,K;Q$1,K;AR	a0;Q$768,H;j	a3;A$9396827,E;R	a7;a0:Q$770,H;j	a1;A$9425258,E;R	a7;a1:Q$771,H;j	a2;A$9412260,E;R	a7;a2:Q$772,H;j	a3;A$9402257,E;R	a7;a3:A$65277,K;Q	K,H;j	a4;A$9412259,E;R	a7;a4:A$65278,K;Q	K,H;AA	a6;A$65279,K;Q	K,H;j	a5;A$9413517,E;R	a7;a5:Q$256,H;j	a6;A$9364997,E;R	a7;a6:A$8707918,E;a7:
C E,r0+16(FP)
d(c)
a8:A$9433096,E
C E,r0+16(FP)
d(c)
a9:A$9542638,E
C E,r0+16(FP)
d(c)

TEXT ·Fn16466(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),P;I$16,H,S;D	S,S;C(P)(S),S;I$216,H,X;D	X,X;C(P)(X),L;I$8,H,F;I$12,H,G;A	K,J;A	S,K;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn16398(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a2;W	E,a1;A	32(P),F
C	l0+8(FP),G
I$4,G,G;D	G,G;C(F)(G),G;I$104,G,G;D	G,G;C(F)(G),F;AC	56(P),(G,J);v	J,F;AK	ab;I	F<<4,G,F;AC(F),(F,n);A	Ty7(SB),H;v	H,F;j	aa;C	E,100a;A(n),H;A	P,E;O(H)
A	m+0(FP),H
C	40(H),K;N	K,a2;Q$0,E;Ad	a0;A	32(H),K;C	100a,F;D	F,G;C(K)(G),G;Q$0,G;Ad	a4;A	f,E;A	f,J;R	a6;a0:A$1,E;R	a3;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:
C E,r0+16(FP)
d(c)
a4:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9133944,H;A$3563,K;A$8459076,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$20,H;A$185,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;A	f,E;R	a3;a5:A	L,E;a6:AU$31,J,a7;A	f,L;R	a9;a7:Q	G,J;An	a8;A	f,L;R	a9;a8:I$4,F,L;D	L,L;C(K)(L),L;I	J<<2,L,L;D	L,L;C(K)(L),L;a9:I$32,L,L;D	L,L;C(K)(L),L;I$1,J,J;Q$772,L;AT	LT,L;I	E,L,L;Q	J,G;AR	a5;W	L,a4;A$1,E
C E,r0+16(FP)
d(c)
aa:A	F,E;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Af$0

TEXT ·Fn16648(SB),$144-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),X;C	80(E),T;C	T,108a;U$16,T,L;C	L,80(E);U$12,T,Z;D	Z,Z;A	Z,128a;C	f,(X)(Z);I$1896,H,Z;D	Z,Z;C(X)(Z),K;I$608,H,Z;D	Z,Z;C(X)(Z),Z;I$716,K,g;D	g,g;C	Z,(X)(g);D	L,Z;A	Z,120a;C	f,(X)(Z);I$4,H,Z;D	Z,Z;C(X)(Z),H;U$4,T,F;U$8,T,G;U$12,T,J;A	f,P;A	f,S;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;O ·gcasmFwdFn16389(SB);C 48a,E
A	m+0(FP),X
C	40(X),T;N	T,a1;N	E,a0;A	X,E
C	l0+8(FP),H
A$80,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn16898(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A	F,K;C	108a,F;A	f,E;R	a3;a0:A	32(X),K
C	l0+8(FP),F
I$668,F,F;D	F,F;A	F,112a;C(K)(F),H;A	X,E;A E,8a;C H,16a;O ·gcasmFwdFn16474(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;C	108a,F;U$4,F,F;D	F,F;C(K)(F),F;A	112a,G;C	F,(K)(G)
C	l0+8(FP),F
I$672,F,F;D	F,F;A	F,112a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn16473(SB)
A	m+0(FP),K
C	40(K),F;W	F,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	32(K),H;C	108a,F;U$8,F,G;D	G,G;C(H)(G),G;A	112a,J;C	G,(H)(J);A	128a,G;C(H)(G),G
C	l0+8(FP),J
I$676,J,L;D	L,L;C	G,(H)(L);A	120a,G;C(H)(G),G;I$680,J,J;D	J,J;C	G,(H)(J);A$1,E;a3:C	F,80(K)
C E,r0+16(FP)
d(c)

TEXT ·Fn17032(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	K,100a;U$32,K,F;C	F,80(E);Q$0,H;AR	a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9132646,H;A$133,K;A$8515658,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$13,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;N	L,a2;A	f,H;R	a8;a0:
C	H,l0+8(FP)
A$64,H;STP(E,H),8a;O ·gcasmFwdFn18804(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),L;C	100a,P;U$20,P,S;D	S,S
C	l0+8(FP),X
C	X,(L)(S);A	·_consts+1176(SB),S;C(L)(S),H;W	H,a1;A E,8a;C H,16a;O ·gcasmFwdFn19455(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),F;A	·_consts+1176(SB),G;C(F)(G),H;C	100a,F;U$20,F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn19446(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;AU$31,E,a4;A	F,E;C	100a,P;a1:U$20,P,H;A$24125120,K;A$28,F;A$20,G;A$10926,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn19067(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;W	P,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	L,J;A	E,H;R	a8;a4:A	32(F),H;A	·_consts+1176(SB),K;C(H)(K),K;N	K,a5;A	f,H;R	a7;a5:D	K,G;C(H)(G),G;Q	G,E;An	a6;A	f,H;R	a7;a6:I$4,K,K;D	K,K;C(H)(K),K;I	E<<2,K,K;D	K,K;C(H)(K),H;a7:A	F,J;a8:C	100a,K;C	K,80(J);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn17260(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$40,H,J;D	J,J;C(G)(J),J;I$28,H,L;D	L,L;C(G)(L),P;MVN	P,S;AJ$7,S,$25,S;AB$4,S,S;I	J,S,J;D	J,J;AB$-16,P,P;C(G)(J),J;C	P,(G)(L);AQ$31,F,a0;D	J,S;C(G)(S),S;Q	S,F;AS	a1;a0:A	F,S;a1:W	K,a2;Q$0,S;AR	a6;a2:D	J,K;C(G)(K),K;N	K,a4;I$36,H,H;D	H,H;C(G)(H),H;W	H,a3;A$9,K;AO	K,P,K;C	K,(G)(L);R	a5;a3:A	f,E
C E,r0+24(FP)
d(c)
a4:A	S,H;a5:A	H,E
C E,r0+24(FP)
d(c)
a6:A	G,96a;C	S,68a;D	J,L;A	L,88a;I$8,J,L;D	L,L;A	L,80a;I$4,J,J;D	J,J;A	J,72a;C(G)(J),G;A	K,H;A	G,K;A	S,F;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);A	88a,G;A	96a,J;C(J)(G),L;C	68a,E;U	E,L,L;C	L,(J)(G);A	80a,G;C(J)(G),L;U	E,L,L;C	L,(J)(G);A	72a,G;C(J)(G),L;I	L,E,L;C	L,(J)(G)
C E,r0+24(FP)
d(c)

TEXT ·Fn17271(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),J;A	·_consts+544(SB),L;C	f,(J)(L);I$36,H,L;D	L,L;I$40,H,P;D	P,P;C(J)(P),P;I$116,P,P;D	P,P;C(J)(L),L;C(J)(P),G;N	G,a0;A	L,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn14037(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a1;A	32(G),H;R	a3;a0:A	L,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn14035(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;W	L,a2;a1:A	f,E
C E,r0+24(FP)
d(c)
a2:A	32(J),H;a3:
C	l0+8(FP),K
I$28,K,K;D	K,K;C(H)(K),F;AB$-16,F,F;C	F,(H)(K);I$1,E,G;Q$1,G;AS	a6;A	·_consts+544(SB),G;C(H)(G),G;U$6,G,J;Q$21,J;AR	a4;Q$1,J;At	a5;Q$20,J;Aj	a5;R	a6;a4:Q$53,G;AA	a5;Q$65,G;j	a6;a5:A$10,G;AO	G,F,F;C	F,(H)(K);a6:
C E,r0+24(FP)
d(c)

TEXT ·Fn17458(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),L;U	L,J,L;A	32(E),P;Q$65536,L;Aj	a0;O Hp25(SB);R	ac;a0:U$32,J,J;C	J,80(E);N	H,a1;A	f,H;R	a7;a1:I$40,H,J;D	J,J;C(P)(J),L;N	L,a2;A	f,H;R	a7;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
A	J,80a;C	L,76a;I$36,L,S;D	S,S;C(P)(S),S;W	S,a3;AC	56(E),(P,X);v	X,S;AK	ab;I	S<<4,P,P;AC(P),(P,n);A	Ty8(SB),S;v	S,P;j	aa;A(n),J;I$48,L,K;I$52,L,F;I$60,L,G;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),P
C	l0+8(FP),H
A	80a,J;C	76a,L;a3:I$44,L,S;D	S,S;C(P)(S),S;W	S,a4;AC	56(E),(P,X);v	X,S;AK	a9;I	S<<4,P,P;AC(P),(P,n);A	Ty8(SB),S;v	S,P;j	a8;A(n),J;I$48,L,K;I$52,L,F;I$60,L,G;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),P;C	76a,L;a4:I$4,L,G;D	G,G;C(P)(G),H;A$9135497,K;A$146,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;C	76a,H;A$9135497,K;A$147,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),J;W	J,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	32(G),H;A	80a,K;C	f,(H)(K)
C	l0+8(FP),K
I$20,K,K;D	K,K;C	f,(H)(K);A	G,E;A$1,H;a7:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
d(c)
a8:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn17569(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;U$16,G,J;A	32(E),L;C	J,80(E);N	F,a0;A	f,H;R	ae;a0:
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,92a;W	H,a8;I$8,H,J;D	J,J;C(L)(J),H;N	H,a1;A	f,H;R	ae;a1:W	K,an
C	K,l1+12(FP)
A	J,96a;U$12,G,J;D	J,J;C	K,(L)(J);U$8,G,J;D	J,J;C	F,(L)(J);U$12,G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn18716(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ao;W	E,a2;A	32(F),H;I$8,E,K;D	K,K;C(H)(K),H;A	F,E;C	92a,G;R	ae;a2:A	F,E
C	l1+12(FP),H
A$9178871,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;W	E,a3
A	m+0(FP),E
A	32(E),L
C	l2+16(FP),F
C	92a,G;A	96a,J;R	an;a3:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
C	l2+16(FP),H
A$61,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),H
A	32(H),K
C	l2+16(FP),F
Q	F,E;AA	a7;D	E,G;Y(K)(G),G;U	F,E,J;N	G,a6;A	·_consts+1184(SB),G;C(K)(G),G;W	G,a5;D	G,L;C(K)(L),L;W	L,a4;C	J,76a;I$4,G,G;R	as;a4:A	f,E;R	al;a5:A	f,E;R	al;a6:A	f,E;R	al;a7:A	f,E;R	al;a8:A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
C	l2+16(FP),H
A$61,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
C	l2+16(FP),H
Q	H,E;AA	ac
A	m+0(FP),G
A	32(G),J;D	E,L;Y(J)(L),L;U	H,E,F;N	L,ab;A	·_consts+1184(SB),L;C(J)(L),L;W	L,aa;D	L,P;C(J)(P),J;W	J,a9;C	F,88a;I$4,L,L;R	ag;a9:A	f,E;R	ad;aa:A	f,E;R	ad;ab:A	f,E;R	ad;ac:A	f,E;ad:C	92a,G;A	E,H
A	m+0(FP),E
ae:C	G,80(E);A	H,E
C E,r0+24(FP)
d(c)
af:I$4,L,L
C	l2+16(FP),H
ag:C	J,84a;C	L,80a;A	G,E;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;N	E,ah;C	88a,F;C	84a,L;I	L,F,L;D	L,P;Y(J)(P),P;Q$61,P;j	ai;R	aj;ah:C	88a,F;ai:C	80a,L;D	L,P;C(J)(P),J;N	J,af;R	ak;aj:I$1,L,E;R	ad;ak:A	f,E;R	ad;al:W	E,am;C	92a,G;A	E,K;A	H,E;A	K,H;R	ae;am:A	H,E;C	92a,G;A	96a,J;A	K,L;an:U$8,G,P;D	P,P;C	F,(L)(P);U$12,G,F;D	F,F;A$8497425,P;C	P,(L)(F);C(L)(J),H;U$12,G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn18716(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,ap;ao:A	f,E
C E,r0+24(FP)
d(c)
ap:N	E,aq;A	F,E;C	92a,G;A	f,H;R	ae;aq:A	32(F),K;I$8,E,J;D	J,J;C(K)(J),H;A	F,E;C	92a,G;R	ae;ar:I$4,L,S;A	G,H
C	l2+16(FP),F
C	76a,J;A	P,L;A	S,G;as:C	L,72a;C	G,68a;A	H,E;A	F,H;A	L,K;A	J,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;N	E,at;C	76a,F;C	72a,L;I	L,F,L;D	L,P;Y(J)(P),P;Q$61,P;j	au;R	av;at:C	76a,F;au:C	68a,L;D	L,P;C(J)(P),P;N	P,ar;R	aw;av:I$1,L,E;A	G,H
C	l2+16(FP),F
A	J,K;R	al;aw:A	G,H
C	l2+16(FP),F
A	J,K;A	f,E;R	al

TEXT ·Fn17680(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$20,K,J;D	J,J;C(G)(J),G;W	G,a0;A$1,E;R	ag;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	J,112a;A E,8a;V(H,K),16a;O ·gcasmFwdFn17777(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ae;W	E,a1;A$1,E;R	ag;a1:
C	l2+16(FP),E
W	E,a2;A	f,H;R	a3;a2:A	F,E;A E,8a;O ·gcasmFwdFn17282(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,ae;W	E,ad;A	H,F;A	E,H;a3:C	E,108a;C	H,96a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17286(SB)
A	m+0(FP),E
C	40(E),K;N	K,ae;C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn17288(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ae;C	E,92a;A	K,E;C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn17288(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ae;N	E,a4;A	32(K),F;A	f,E;R	a9;a4:C	E,100a
C	l0+8(FP),H
C	92a,F;A	E,G;C	108a,J;A	K,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn17776(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,ae;A	32(L),F;N	E,a5;A	L,K;A	f,E;R	a9;a5:
C	l1+12(FP),G
I$8,G,G;D	G,G;C(F)(G),H;A	L,E;C	92a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ae;A	32(F),G;N	E,a6;A	F,K;A	G,F;A	f,E;R	a9;a6:
C	l1+12(FP),J
I$12,J,J;D	J,J;C(G)(J),H;A	F,E;C	100a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ae;A	32(F),G;N	E,a7;A	F,K;A	G,F;A	f,E;R	a9;a7:
C	l1+12(FP),J
I$16,J,J;D	J,J;C(G)(J),H;A	F,E;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17316(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ae;A	32(F),K;N	E,a8;A	K,F;A	f,E
A	m+0(FP),K
R	a9;a8:A	112a,G;A$1,J;C	J,(K)(G);A	K,F;A$1,E
A	m+0(FP),K
a9:C	E,104a;C	108a,H;W	H,af;I$36,H,G;D	G,G;C(F)(G),J;N	J,ac;I$24,H,G;D	G,G;C(F)(G),J;U$1,J,J;C	J,(F)(G);I$32,H,G;D	G,G;C(F)(G),L;I$20,H,P;D	P,P;C(F)(P),P;I	J<<2,P,J;D	J,J;C(F)(J),J;Q	L,J;AK	ah;I$12,H,P;D	P,P;C(F)(P),S;I	J,S,X;U	L,X,X;C	X,(F)(P);U$1,S,P;AB$15,P,P;U	J,L,S;AU$0,S,ab;U$1,S,S;W	P,aa;U$1,P,P;R	ab;aa:I$4,H,X;D	X,X;C(F)(X),T;I$320,T,T;D	T,T;C(F)(T),T;C	T,(F)(X);A$15,P;ab:I$1,J,X;Q	X,L;j	aj;R	ah;ac:U$1,J,J;C	J,(F)(G);R	af;ad:A	f,E
C E,r0+24(FP)
d(c)
ae:A	f,E
C E,r0+24(FP)
d(c)
af:A	K,E;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),K
C	40(K),K;N	K,ae;C	104a,E;ag:
C E,r0+24(FP)
d(c)
ah:I$40,H,L;D	L,L;C	f,(F)(L);C	J,(F)(G);R	af;ai:U$2,S,S;A	L,P;aj:N	P,ak;I$4,H,L;D	L,L;C(F)(L),P;I$320,P,P;D	P,P;C(F)(P),P;C	P,(F)(L);A$15,L;R	al;ak:U$1,P,L;al:W	L,am;U$1,L,L;R	an;am:I$4,H,P;D	P,P;C(F)(P),X;I$320,X,X;D	X,X;C(F)(X),X;C	X,(F)(P);A$15,L;an:Q$2,S;j	ai;R	ah

TEXT ·Fn17701(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;N	H,a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9135555,H;A$1094,K;A$8553180,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$16,H;A$786690,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+16(FP)
d(c)
a0:
C	K,l1+12(FP)
A	32(E),F;I$8,H,G;D	G,G;C(F)(G),H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17696(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a3;N	E,a1;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9135555,H;A$915,K;A$8553129,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$16,H;A$120,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E;R	a5;a1:C	E,68a;A	E,H
C	l1+12(FP),K
A	F,E;A$24167288,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17089(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;N	E,a2;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9135555,H;A$919,K;A$8553129,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$16,H;A$121,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	E,G;A	f,E;a2:C	E,64a;A	G,E;C	68a,H;A$24167288,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17094(SB)
A	m+0(FP),F
C	40(F),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:C	64a,E;a5:
C E,r0+16(FP)
d(c)

TEXT ·Fn1775(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$4,K,G;D	G,G;C(F)(G),G;Q$1,G;j	a0
A	E,m+0(FP)
I$48,K,G;D	G,G;C(F)(G),J;W	J,a1
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,80a;I$20,K,L;D	L,L;C(F)(L),L;C	L,56a;A	f,P;R	a4;a0:
d(c)
a1:A E,8a;V(H,K),16a;O ·gcasmFwdFn15435(SB)
A	m+0(FP),F
C	40(F),F;W	F,a0;a2:
d(c)
a3:A	J,P;A	X,J;a4:D	J,S;C(F)(S),X;I$8,J,T;D	T,T;C(F)(T),T;W	T,aa;C	J,64a;A	S,72a;C	X,68a;C	P,60a;A	L,H;A	T,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn15434(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;A	32(F),G;N	E,a5;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	56a,L;C	68a,X;C	64a,J;A	G,F;A	80a,G;R	aa;a5:C	64a,K;I$12,K,J;D	J,J;C(G)(J),J;W	J,a7;I$12,E,L;D	L,L;C(G)(L),L;Q	J,L;j	a6;A$1,E;R	ae;a6:N	L,ac;A	f,E;R	ae;a7:A	72a,J;C	f,(G)(J);C	60a,E;N	E,a8;A	80a,J;C	68a,L;C	L,(G)(J);R	a9;a8:D	E,J;C	68a,L;C	L,(G)(J);a9:A	F,E
C	l0+8(FP),H
A E,8a;V(H,K),16a;O ·Fn414(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),G
C	l0+8(FP),H
C	l1+12(FP),K
C	56a,L;C	68a,X;C	60a,J;A	G,F;A	80a,G;aa:N	X,a3;R	a1;ab:I$1,L,L;I$1,J,J;ac:D	L,P;Y(G)(P),P;D	J,S;Y(G)(S),S;Q	P,S;j	ad;N	P,ab;A$1,E;R	ae;ad:A	f,E;ae:N	E,a7;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	56a,L;C	68a,X;C	64a,J;A	G,F;A	80a,G;R	aa

TEXT ·Fn1791(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$32,H,J;D	J,J;C(G)(J),J;N	J,a0;A	f,J;R	a7;a0:I$4,J,J;D	J,J;C(G)(J),J;Q$13,J;AA	a1;A	f,J;R	a7;a1:I$36,H,J;D	J,J;C(G)(J),J;N	J,a2;A	f,J;R	a7;a2:I$16,J,L;D	L,L;C(G)(L),P;A	·_consts+136(SB),S;C(G)(S),S;Q	P,S;j	a3;A$1,J;R	a7;a3:AB$1,P,X;Q$0,X;AF	EQ,P,f,P;W	P,a4;A	f,J;R	a7;a4:
C	F,l2+16(FP)
A	L,80a;C	S,56a;I$8,J,F;D	F,F;C(G)(F),H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn15581(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;N	E,a5;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A	f,J;R	a7;a5:A	80a,J;C(G)(J),L;W	L,a6;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$1,J;R	a7;a6:C	56a,L;C	L,(G)(J);A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A$1,J;a7:N	J,a8;A	K,F;R	aa;a8:A	K,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13711(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ac;N	E,a9
C	l1+12(FP),E
a9:A	32(F),G
C	l0+8(FP),H
C	l1+12(FP),F
A	E,K
A	m+0(FP),E
aa:I$44,H,J;D	J,J;C(G)(J),J;W	J,ab;C	K,76a;R	ag;ab:A	f,H;R	ad;ac:A	f,E
C E,r0+24(FP)
d(c)
ad:Q	K,F;AA	ae;C	H,60a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;N	K,ac;C	60a,H;ae:A	H,E
C E,r0+24(FP)
d(c)
af:A	K,E;A	H,K;A	G,J;A	F,G
C	l1+12(FP),F
ag:C	J,72a;I$8,J,L;D	L,L;I$36,J,P;D	P,P;C(G)(L),L;C(G)(P),P;W	P,ah;I$12,P,P;D	P,P;C(G)(P),H;N	H,al;ah:Q	L,K;j	ai;A$1,H;R	b4;ai:N	L,aj;A	f,H;R	b4;aj:N	K,ak;A	f,H;R	b4;ak:A	K,H;R	b2;al:C	L,68a;C	H,64a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;N	E,am;C	76a,H;A	f,G;R	ar;am:C	76a,H;D	H,G;Y(F)(G),G;N	G,an;A	f,G;C	64a,P;R	aq;an:I$1,H,J;U$1,E,L;C	64a,P;R	ap;ao:I$1,J,J;U$1,L,L;ap:D	P,S;Y(F)(S),S;Q	S,G;j	aq;W	S,aq;W	L,aq;D	J,G;Y(F)(G),G;I$1,P,P;N	G,ao;A	f,G;aq:D	P,J;Y(F)(J),J;U	J,G,G;ar:N	G,ay;I	E,H,G;D	G,J;Y(F)(J),J;Q$58,J;j	ay;I$1,G,J;C	68a,L;Q	J,L;j	as;A$1,E;R	ax;as:AD$1,G;j	at;A	f,E;R	ax;at:N	L,av;A	f,E;R	ax;au:I$1,J,J;I$1,L,L;av:D	J,G;Y(F)(G),G;D	L,P;Y(F)(P),P;Q	G,P;j	aw;N	G,au;A$1,E;R	ax;aw:A	f,E;ax:N	E,az;ay:C	72a,G;I$24,G,G;D	G,G;C(F)(G),G;N	G,af;R	b0;az:A	K,E;A	H,K
C	l1+12(FP),F
C	72a,H;R	ad;b0:A	K,E;A	H,K
C	l1+12(FP),F
A	f,H;R	ad;b1:I$1,L,L;I$1,K,K;b2:D	L,P;Y(G)(P),P;D	K,S;Y(G)(S),S;Q	P,S;j	b3;N	P,b1;A	H,K;A$1,H;R	b4;b3:A	H,K;A	f,H;b4:N	H,b5;A	K,H;A	E,K;A	G,F;R	ay;b5:A	J,H;R	ad

TEXT ·Fn17910(SB),$80-12
M
A m+0(FP),E
k(E),Ar;A$28160892,H;A$11285,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn19032(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a0;A	f,E;R	a4;a0:A	32(F),G;A	·_consts+1192(SB),J;C(G)(J),J;N	J,a1;A	f,E;R	a4;a1:A	·_consts+1200(SB),J;C(G)(J),J;D	J,J;C(G)(J),J;Q$1,J;j	a2;A$24168816,E;R	a9;a2:A	·_consts+1200(SB),J;C(G)(J),J;D	J,J;C(G)(J),J;Q$1,J;j	a3;A$24169168,E;R	a6;a3:A$1,E;a4:
C E,r0+8(FP)
d(c)
a5:A	G,E;A	F,G
A	m+0(FP),F
a6:C	E,64a;A	·_consts+1208(SB),J;C(G)(J),H;A	E,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn18714(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F;C	64a,G;I$8,G,G;D	G,J;C(F)(J),J;N	J,a5;A$1,E;R	a4;a7:A	f,E
C E,r0+8(FP)
d(c)
a8:A	G,E;A	F,G
A	m+0(FP),F
a9:C	E,68a;A	·_consts+1208(SB),J;C(G)(J),H;A	E,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn18714(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F;C	68a,G;I$8,G,G;D	G,J;C(F)(J),J;N	J,a8;A	F,G;A	E,F;R	a2

TEXT ·Fn18002(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),S;C	S,100a;U$16,S,S;C	S,80(E);A$1,K;A$9409721,F;A	f,G;A$11322,J;A$11323,L;A$11324,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;C P,40a;O ·gcasmFwdFn18051(SB);C 48a,E
A	m+0(FP),S
C	40(S),X;N	X,a3;A	32(S),L;C	100a,P;U$4,P,X;D	X,X;C	f,(L)(X);N	E,a0;A	f,E;R	a5;a0:C	E,108a;A	X,112a;U$4,P,G
C	l1+12(FP),H
C	l2+16(FP),K
C	l3+20(FP),F
A	E,J;A	S,E;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn18001(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a3;A	32(L),G;C	108a,J;I$16,J,P;D	P,P;C(G)(P),P;W	P,a1;C	100a,P;A	L,S;A	112a,X;A	G,L;R	a5;a1:I$40,J,P;D	P,P;C(G)(P),S;U$1,S,X;C	X,(G)(P);Q$1,S;Ad	a2;C	100a,P;A	L,S;A	112a,X;A	G,L;R	a5;a2:C	E,104a;I$28,J,J;D	J,J;C(G)(J),H;A	L,E;A$9121063,K;A$1011,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K;C	108a,F;I$36,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18963(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;C	108a,H;A$9121063,K;A$1014,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:A	f,E
C E,r0+32(FP)
d(c)
a4:A	32(G),L;C	100a,P;A	G,S;A	112a,X;C	104a,E;a5:
C	l4+24(FP),H
W	H,a6;C(L)(X),K;D	H,H;C	K,(L)(H);a6:C	P,80(S)
C E,r0+32(FP)
d(c)

TEXT ·Fn1801(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$32,J,F;C	F,80(E);U$8,J,L;D	L,L;A	L,96a;C	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;U$20,J,L;D	L,L;U$16,J,P;C	P,(G)(L);U$24,J,L;D	L,L;U$8,J,P;C	P,(G)(L);U$28,J,L;D	L,L;U$12,J,P;C	P,(G)(L);D	F,L;U$4,J,J;C	J,(G)(L);A$8527515,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ab;AD$1,E;AA	ad;A	32(G),J;C	72a,L;U$4,L,P;D	P,P;C(J)(P),H;N	H,a0;A$-1,E;R	a4;a0:A	P,88a;C	H,80a;A	G,E;A$-1,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15204(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;N	E,a1;A$1,L;R	a3;a1:C	80a,L;Q	L,E;j	a2;A$1,L;R	a3;a2:D	E,L;Y(J)(L),L;Ag$255,L;AT	NE,L;a3:A	88a,P;A	L,E;C	72a,L;a4:W	E,a5;A	G,E;A$5,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),G;N	G,ab;A	F,G;R	ad;a5:C(J)(P),K;A	96a,L;C(J)(L),F;A	G,E;A	f,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn15377(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ab;W	E,aa;A	32(G),J
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;U$16,L,F;Q$16,L;j	a6;A	f,J;R	a8;a6:D	F,L;C(J)(L),L;N	L,a7;A	f,J;R	a8;a7:D	L,L;C(J)(L),J;a8:W	J,a9;C	E,76a;C	F,84a;A	G,E;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn448(SB)
A	m+0(FP),E
C	40(E),K;N	K,ab;C	76a,E;C	84a,F
A	m+0(FP),G
a9:A	F,H;A	E,K;A	G,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn443(SB)
A	m+0(FP),G
C	40(G),J;N	J,ab;R	ad;aa:A	G,E;A$11,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),G;W	G,ac;ab:
d(c)
ac:A	F,G;ad:C	72a,E;C	E,80(G)
d(c)

TEXT ·Fn18034(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	am;a0:A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;N	F,a1;A	E,F;A	f,E;R	ab;a1:I$100,F,F;D	F,F;C(G)(F),F;N	F,a2;A	E,F;A	f,E;R	ab;a2:I$144,H,J;D	J,J;AC	56(E),(L,P);C(G)(J),G;v	P,F;AK	al;I	F<<4,L,F;AC(F),(F,n);A	Ty0(SB),J;v	J,F;j	ak
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(n),F;A	G,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,ah;Q$0,E;Ad	ab;C	E,84a;A	32(F),G
C	l1+12(FP),H
W	H,a5;D	H,J;C(G)(J),J;W	J,a5;R	a4;a3:A	J,H;A	L,J;a4:C	H,80a;A	F,E;A$8762350,H;A	J,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,a6;C	80a,J;I$20,J,J;D	J,L;C(G)(L),L;N	L,a3;C	84a,E
C	l1+12(FP),H
a5:A	f,K;R	a7;a6:C	84a,E
C	l1+12(FP),H
C	80a,K;a7:W	K,a8
C	l0+8(FP),G
I$84,G,G;C	G,72a;A	F,E;A	K,H;A	G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn18895(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ah;A	32(F),G;W	E,a9;C	84a,E
C	l1+12(FP),H
a8:W	H,ae;D	H,J;C(G)(J),G;W	G,ae;R	ad;a9:C	72a,H;D	H,H;A$-1,K;C	K,(G)(H);aa:A	f,E;ab:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
d(c)
ac:A	G,H;A	F,G;A	E,F;ad:C	H,76a;A	F,E;A$8762364,H;A	G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;W	E,af
A	m+0(FP),E
A	32(E),F;C	76a,G;I$20,G,G;D	G,J;C(F)(J),F;N	F,ac;C	84a,E
A	m+0(FP),F
ae:A	f,H;R	ag;af:C	84a,E
A	m+0(FP),F
C	76a,H;ag:W	H,ab
C	l0+8(FP),G
I$88,G,K;C	K,68a;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn18895(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,ai;ah:A	f,E
C E,r0+16(FP)
d(c)
ai:W	E,aj;C	84a,E;R	ab;aj:A	32(F),H;C	68a,K;D	K,K;A$-1,G;C	G,(H)(K);R	aa;ak:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);al:O	Tbnd(SB);am:Af$0;R	am

TEXT ·Fn18095(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),L;U$32,L,P;A	32(E),S;C	P,80(E);N	K,a0;A	f,H;R	ac;a0:
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	L,100a;U$20,L,P;D	P,P;C	K,(S)(P);U$24,L,P;D	P,P;C	H,(S)(P);A	·_consts+1216(SB),P;C(S)(P),H;W	H,a5;A E,8a;C H,16a;O ·gcasmFwdFn19455(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F;A	·_consts+1216(SB),G;C(F)(G),H;C	100a,F;U$24,F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn19446(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),L;A	·_consts+1216(SB),P;C(L)(P),P;N	P,a1;A	f,P;R	a4;a1:AU$31,E,a2;A	f,P;R	a4;a2:D	P,S;C(L)(S),S;Q	S,E;An	a3;A	f,P;R	a4;a3:I$4,P,P;D	P,P;C(L)(P),P;I	E<<2,P,P;D	P,P;C(L)(P),P;a4:N	P,a9;A	F,E;C	100a,L;a5:U$24,L,H;A$24173968,K;A$34,F;A$24,G;A$11339,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn19067(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;W	P,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:N	E,a8;A	L,E;C	100a,L;A	f,H;R	ac;a8:A	32(L),H;A	L,F;A	H,L;A	E,P;a9:
C	l2+16(FP),E
W	E,aa;I$12,P,H;D	H,H;C(L)(H),H;D	E,K;C	H,(L)(K);aa:
C	l3+20(FP),E
N	E,ab;A	F,E;C	100a,L;A$1,H;R	ac;ab:I$20,P,H;D	H,H;C(L)(H),H;D	E,K;C	H,(L)(K);A	F,E;C	100a,L;A$1,H;ac:C	L,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn18181(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;C	80(E),J;U$16,J,L;C	L,80(E);U$4,J,L;D	L,L;C	f,(G)(L);U$8,J,P;D	P,P;C	f,(G)(P);N	H,a0;A	f,H;R	ai;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	J,68a;A	L,96a;A	P,88a;W	K,a3;D	K,S;C(G)(S),S;W	S,a3
C	K,l1+12(FP)
R	a2;a1:A	F,E;A	L,S;A	J,K;a2:C	K,84a;A$8438167,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,a4;C	84a,J;I$20,J,J;D	J,L;C(G)(L),L;N	L,a1;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	68a,J;A	96a,L;A	88a,P;a3:A	f,S;R	a5;a4:A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	68a,J;A	96a,L;A	88a,P;C	84a,S;a5:W	K,a8;D	K,X;C(G)(X),X;W	X,a8;C	S,80a;R	a7;a6:A	F,E;A	L,X;A	J,K;a7:C	K,76a;A$9137268,H;A	X,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,a9;C	76a,J;I$20,J,J;D	J,L;C(G)(L),L;N	L,a6;A	F,E
C	l0+8(FP),H
C	l2+16(FP),F
C	68a,J;A	96a,L;A	88a,P;C	80a,S;a8:A	f,K;R	aa;a9:A	F,E
C	l0+8(FP),H
C	l2+16(FP),F
C	68a,J;A	96a,L;A	88a,P;C	80a,S;C	76a,K;aa:W	F,ab;W	S,ab;C	K,72a;U$4,J,K;A	S,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn18909(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ag;A	32(F),G;W	E,af;A	F,E
C	l0+8(FP),H
C	72a,K;C	68a,J;A	96a,L;A	88a,P;ab:N	K,ac;A	f,K;R	ad;ac:U$8,J,F;A	K,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn18909(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ag;A	32(F),G;W	E,af;A	88a,J;C(G)(J),L;A	F,E
C	l0+8(FP),H
A	L,K;A	96a,L;ad:C(G)(L),F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18156(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ag;W	E,ae;A	G,E;C	68a,J;A$1,H;R	ai;ae:A	32(G),K;A	G,F;A	K,G;af:A	96a,K;C(G)(K),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;N	K,ag;A	32(E),K;A	88a,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),K
C	40(K),F;W	F,ah;ag:A	f,E
C E,r0+24(FP)
d(c)
ah:A	K,E;C	68a,J;A	f,H;ai:C	J,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn1819(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$1,G;j	a7
C	H,l0+8(FP)
C	K,l1+12(FP)
I$56,H,G;D	G,G;Y(F)(G),G;I$48,H,J;C	J,80a;Q$6,G;j	a0;D	J,G;C(F)(G),G;N	G,a1;A	f,G;R	a2;a0:A	J,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a9;W	E,a6;A	32(F),K;A	E,G;A	K,F
A	m+0(FP),E
a1:C	G,88a;I$16,G,K;D	K,K;C(F)(K),K;C	K,100a;I$20,G,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	100a,K;Q	K,E;j	a5
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	88a,G;a2:C	G,92a;I$16,H,K;D	K,K;C(F)(K),K;C	K,96a;U$80,K,H;A E,8a;C H,16a;O ·gcasmFwdFn1813(SB)
A	m+0(FP),E
C	40(E),K;N	K,a9;A	32(E),G;C	92a,H;I$8,H,J;D	J,J;A(G)(J),L;CBNZ	L,a3;A	J,112a;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),G;A	112a,K;A(G)(K),L;C	92a,H;a3:C	96a,J;U$64,J,P;D	P,P;C(G)(P),P;U$68,J,J;D	J,J;C(G)(J),J;AO	L,J,J;I	J<<2,P,J;D	J,J;C(G)(J),J;AD$1,J;AA	a4;I	P,J,J;I$24,J,S;D	S,S;C(G)(S),S;Q	S,H;AA	ab;C	P,76a;A	L,104a;R	ac;a4:A	f,E;R	aa;a5:
A	m+0(FP),F
a6:A	F,E;A$9,H;A$1,K;A$16,F;C	80a,G;R	a8;a7:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$1,H;A	f,K;A	f,F;A	f,G;a8:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9
d(c)
a9:
d(c)
aa:
C	l1+12(FP),H
I$8,H,H;D	H,H;Q$0,E;A$3,E;A$2,K;AF	NE,E,K,E;C	E,(G)(H)
d(c)
ab:A	J,E;R	aa;ac:I$16,J,X;D	X,X;A(G)(X),X;v	X,L;j	ad;W	S,ad;I$16,S,X;D	X,X;C(G)(X),F;I$16,H,X;D	X,X;C(G)(X),X;Q	F,X;j	ad;C	J,84a;I$20,S,G;I$20,H,K;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,af;A	G,E;C	92a,H;A	104a,L;C	76a,P;A	J,G;C	84a,J;ad:I$12,J,J;D	J,J;C(G)(J),J;AD$1,J;AA	ae;I	P,J,J;I$24,J,S;D	S,S;C(G)(S),S;Q	S,H;j	ac;R	ab;ae:A	f,E;R	aa;af:A	J,G;C	84a,J;R	ab

TEXT ·Fn1821(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	K,a0
A	E,m+0(FP)
C	K,l1+12(FP)
A	32(E),G;A	·_consts+144(SB),J;C(G)(J),J;C	J,64a;A	f,F;R	a2;a0:A$1,E
C E,r0+16(FP)
d(c)
a1:C	84a,P;I$16,P,H;A	F,E;A	L,K;A	J,F;C	64a,J;a2:I$8,H,L;D	L,L;Y(G)(L),L;Q$6,L;j	a6;C	H,84a;C	F,80a;D	H,K;C(G)(K),K;C	K,72a;I$16,K,F;D	F,F;C(G)(F),F;C	F,68a;I$20,K,H;C	H,76a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	68a,K;Q	K,E;j	a5;W	K,a4
A	m+0(FP),E
C	76a,H;C	64a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37992(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	72a,J;I	E,J,J;I$20,J,J;D	J,L;Y(G)(L),L;Q$0,L;AF	NE,J,f,J;N	J,a3;C	80a,J;I$1,J,J
C	l1+12(FP),L
Q	J,L;j	a1;A$1,E
C E,r0+16(FP)
d(c)
a3:A	F,E;A$5,H;A$8993907,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1427(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7;A	f,E
C E,r0+16(FP)
d(c)
a4:
A	m+0(FP),E
A$12,H;A$8763780,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1427(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7;A	f,E
C E,r0+16(FP)
d(c)
a5:C	80a,G;I$1,G,H
A	m+0(FP),E
A$8582139,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7;A	f,E
C E,r0+16(FP)
d(c)
a6:I$1,F,G;A$4,K;A	H,F;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11508(SB)
A	m+0(FP),G
C	40(G),G;W	G,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn18458(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	ac;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
U$32,G,G;C	G,80(E);A$8,H;A$9134155,K;A$24,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;N	E,a1;A	f,E;R	a7;a1:A	32(G),F;D	E,J
C	l0+8(FP),L
C	L,(F)(J);I$20,L,J;D	J,J;D	L,P;C(F)(J),J;C(F)(P),P;N	P,a2;A	f,F;R	a3;a2:I$108,P,P;D	P,P;C(F)(P),F;a3:AC	56(G),(P,S);v	S,J;AK	ab;I	J<<4,P,J;AC(J),(J,n);A	Ty4(SB),H;v	H,J;j	aa;C	E,68a;A(n),K;A	G,E;A	F,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),F;C	68a,G;I$4,G,J;D	J,J;C	E,(F)(J);N	E,a6
C	l0+8(FP),J
I$28,J,J;D	J,J;C(F)(J),F;AC	56(K),(J,L);v	L,F;AK	a9;I	F<<4,J,F;AC(F),(E,n);A	Ty1(SB),H;v	H,E;j	a8;A(n),F;A	K,E;A	f,H;O(F)
A	m+0(FP),E
C	40(E),K;N	K,a4;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9134155,H;A$31,K;A$8436587,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$6,H;A$524294,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	68a,H;A$9134155,K;A$32,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),J;W	J,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	f,E;R	a7;a6:
C	l0+8(FP),H
I$16,H,H;D	H,H;C(F)(H),J;I$1,J,J;C	J,(F)(H);A	K,G;C	68a,E;a7:C	80(G),H;I$32,H,H;C	H,80(G)
C E,r0+16(FP)
d(c)
a8:A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	J,E;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn18565(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	ab;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
U$32,K,K;C	K,80(E);A E,8a;C H,16a;O ·gcasmFwdFn18422(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F
C	l0+8(FP),H
I$8,H,G;D	G,G;C(F)(G),G;N	G,a2;I$16,H,G;D	G,G;C(F)(G),G;W	G,a5;D	H,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn18383(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;N	E,a1;A	K,E
C	l0+8(FP),H
R	a5;a1:
C	l0+8(FP),H
A	E,G;A	K,E;a2:I$16,H,J;D	J,J;C(F)(J),L;W	L,a3;C	f,(F)(J);I$12,H,J;D	J,J;C	L,(F)(J);a3:I$88,G,G;D	G,G;C(F)(G),G;W	G,a4;AC	56(E),(F,J);v	J,G;AK	aa;I	G<<4,F,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a9;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F
C	l0+8(FP),H
a4:I$12,H,G;D	G,G;C	f,(F)(G);a5:I$48,H,G;D	G,G;C(F)(G),J;W	J,a8;A	G,64a;I$52,H,G;D	G,G;C(F)(G),K;A	J,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn18439(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A	32(E),K;A	64a,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18433(SB)
A	m+0(FP),K
C	40(K),F;W	F,a7;a6:
d(c)
a7:A	32(K),F;A	64a,E;A	f,(F)(E);A	K,E
C	l0+8(FP),H
a8:D	H,H;C	f,(F)(H);C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a9:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn1861(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	G,92a;U$16,G,J;A	32(E),L;C	J,80(E);W	K,a3
C	K,l1+12(FP)
C	J,88a;I$4,H,P;D	P,P;A	P,112a;C(L)(P),S;N	S,a0;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;A	32(H),L;A	112a,G;C	E,(L)(G)
C	l1+12(FP),K
C	92a,G;C	88a,J;A	112a,P;A	E,S;A	H,E;a0:I$8,K,X;D	X,X;A(L)(X),T;CBNZ	T,a1;A	X,104a;C	S,72a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),L;A	104a,K;A(L)(K),T
C	l1+12(FP),K
C	92a,G;C	88a,J;A	112a,P;C	72a,S;a1:I$16,S,X;D	X,X;C(L)(X),X;I$12,S,S;D	S,S;C(L)(S),S;AO	T,S,S;I	S<<2,X,S;D	S,S;C(L)(S),S;AD$1,S;AA	a2;I	X,S,S;I$24,S,Z;D	Z,Z;C(L)(Z),Z;Q	Z,K;AA	a8;C	X,68a;A	T,96a;R	a9;a2:A	f,H;R	a6;a3:D	H,H;C(L)(H),K;N	K,a5;A	H,112a;A E,8a;O ·gcasmFwdFn11441(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;C	E,76a;A	32(H),J;A	112a,L;C	E,(J)(L);A	f,K;A$1233,F;A	f,G;A	E,J;A	H,E;A	J,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),J
C	40(J),L;N	L,a4;A	32(J),H;C	76a,F;I$56,F,F;D	F,F;C	f,(H)(F);A	112a,F;C(H)(F),K;A	J,E;C	92a,G;R	a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:C	G,80(E);A	K,E
C E,r0+16(FP)
d(c)
a6:W	H,a7;D	H,H;C(L)(H),K;R	a5;a7:A E,8a;O ·gcasmFwdFn11441(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;C	E,80a;A	f,K;A$1233,F;A	f,G;A	E,J;A	H,E;A	J,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),G;C	80a,J;I$56,J,L;D	L,L;C	f,(G)(L);A	112a,L;C(G)(L),H;C	92a,L;U$8,L,L;D	L,L;A$13,P;C	P,(G)(L);C	88a,F;D	F,L;C	J,(G)(L)
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13285(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;A	G,E;C	92a,G;C	80a,K;R	a5;a8:A	S,H;R	a6;a9:I$16,S,g;D	g,g;A(L)(g),g;v	g,T;j	aa;W	Z,aa;I$16,Z,g;D	g,g;C(L)(g),F;I$16,K,g;D	g,g;C(L)(g),g;Q	F,g;j	aa;C	S,84a;I$20,Z,H;I$20,K,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,ac;A	G,E
C	l1+12(FP),K
C	92a,G;A	112a,P;C	84a,S;C	68a,X;A	96a,T;A	J,L;C	88a,J;aa:I$12,S,S;D	S,S;C(L)(S),S;AD$1,S;AA	ab;I	X,S,S;I$24,S,Z;D	Z,Z;C(L)(Z),Z;Q	Z,K;j	a9;R	a8;ab:A	f,H;R	a6;ac:A	G,E
C	l1+12(FP),K
C	92a,G;A	112a,P;A	J,L;C	84a,S;C	88a,J;R	a8

TEXT ·Fn18702(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
Q$17,H;AR	a2;W	H,a1;Q$16,H;j	a0;A$24243824,E;R	a3;a0:Q$17,H;j	a4;A$24243860,E
C E,r0+16(FP)
d(c)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9127827,H;A$181,K;A$9020940,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$57,H;A$176,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a5;A	f,E
C E,r0+16(FP)
d(c)
a2:Q$18,H;AA	a8;Q$32,H;AA	a7;Q$33,H;j	a4;A$24243968,E;a3:
C E,r0+16(FP)
d(c)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9127827,H;A$188,K;A$9020940,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$57,H;A$176,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;W	J,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)
a7:A$24243932,E
C E,r0+16(FP)
d(c)
a8:A$24243896,E
C E,r0+16(FP)
d(c)

TEXT ·Fn18997(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	ac;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	32(E),K;U$32,G,F;C	F,80(E);I$40,H,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19286(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;W	E,a3;A	32(K),J;D	E,L;C(J)(L),P;I$92,P,S;D	S,S;C(J)(S),S;W	S,a3;C	E,76a;A	L,80a;I$56,P,G;D	G,G;C(J)(G),G;W	G,a1;I$4,E,F;D	F,F;AC	56(K),(P,S);C(J)(F),H;v	S,G;AK	ab;I	G<<4,P,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	aa;A(n),F;A	K,E;O(F)
A	m+0(FP),K
C	40(K),F;N	F,a5;W	E,a4;A	32(K),J;A	80a,G;C(J)(G),P;C	76a,E;A	G,L;a1:I$96,P,G;D	G,G;C(J)(G),G;W	G,a2;I$4,E,P;D	P,P;AC	56(K),(S,X);C(J)(P),H;v	X,G;AK	a9;I	G<<4,S,G;AC(G),(G,n);A	Ty9(SB),J;v	J,G;j	a8;A(n),G;A	K,E
C	l1+12(FP),K
C	l2+16(FP),F
O(G)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),J;A	80a,F;C(J)(F),P;C	76a,E
A	m+0(FP),K
a2:I$60,P,F;D	F,F;C(J)(F),F;W	F,a4;I$4,E,G;D	G,G;AC	56(K),(L,P);C(J)(G),H;v	P,F;AK	a7;I	F<<4,L,F;AC(F),(E,n);A	Ty1(SB),F;v	F,E;j	a6;A(n),F;A	K,E;O(F)
A	m+0(FP),K
C	40(K),F;N	F,a5;R	a4;a3:A	K,E
C	l1+12(FP),H
C	l2+16(FP),K
A$9132750,F;A$71,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn18836(SB)
A	m+0(FP),J
C	40(J),L;N	L,a5;A	J,K;a4:C	80(K),E;I$32,E,E;C	E,80(K)
d(c)
a5:
d(c)
a6:A	F,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn19268(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ad;a0:
A	E,m+0(FP)
C	F,48a;A	32(E),G;U$64,F,J;C	J,80(E);U$48,F,K;U$36,F,J;D	J,J;A$-4294967292,L;A	L,(G)(J);U$40,F,J;D	J,J;U$52,F,L;C	L,(G)(J);U$44,F,J;D	J,J;A$1,L;C	L,(G)(J);D	K,J;A$8892664,L;C	L,(G)(J);U$12,F,J;D	J,J;C	f,(G)(J);U$20,F,J;D	J,J;A	f,(G)(J);U$28,F,J;D	J,J;A	f,(G)(J);D	H,J;A	J,64a;C(G)(J),L;I$56,L,P;D	P,P;C(G)(P),P;W	P,a2;I$4,H,L;D	L,L;AC	56(E),(S,X);C(G)(L),G;v	X,P;AK	ac;I	P<<4,S,L;AC(L),(L,n);A	Ty4(SB),P;v	P,L;j	ab
C	H,l0+8(FP)
C	K,52a;A(n),K;A	G,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a3;N	E,a1;C	48a,H;A	K,F;A$2,K;R	a6;a1:A	32(K),G;A	64a,F;C(G)(F),L;A	K,E
C	l0+8(FP),H
C	52a,K;C	48a,F;A	64a,J;a2:I$4,H,P;D	P,P;I$80,L,L;D	L,L;C(G)(L),L;AC	56(E),(S,X);C(G)(P),H;v	X,L;AK	aa;I	L<<4,S,G;AC(G),(G,n);A	Ty0(SB),L;v	L,G;j	a9;A	P,56a;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a3;A	32(F),G;A	64a,J;C(G)(J),J;I$60,J,J;D	J,J;C(G)(J),J;W	J,a5;AC	56(F),(L,P);A	56a,S;C(G)(S),H;v	P,J;AK	a8;I	J<<4,L,G;AC(G),(G,n);A	Ty1(SB),J;v	J,G;j	a7;C	E,44a;A(n),K;A	F,E;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	32(K),G;C	44a,E;A	K,F;a5:C	48a,H;U$52,H,K;D	K,K;C(G)(K),K;Q$0,E;A$2,G;AF	NE,K,G,K;a6:C	H,80(F);A	K,E
C E,r0+16(FP)
d(c)
a7:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn1931(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$32,H,G;D	G,G;A(F)(G),F;CBNZ	F,a0;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a5;A	32(H),H
C	l1+12(FP),K
I$8,K,F;D	F,F;A$775,G;C	G,(H)(F);D	K,K;C	E,(H)(K)
d(c)
a0:
C	H,l0+8(FP)
A	G,96a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),F
C	l1+12(FP),G
I$8,G,J;D	J,J;A$775,L;C	L,(F)(J);D	G,G;C	E,(F)(G);A	96a,J;A(F)(J),J;v$0,J;Ad	a1;A	G,96a
C	l0+8(FP),L
I$8,L,P;D	P,P;I$16,L,S;D	S,S;A(F)(P),P;A	P,72a;A(F)(S),S;R	a3;a1:
d(c)
a2:U$1,G,J;A	88a,X;I$1,X,S;A	E,K;A	96a,G
C	l0+8(FP),L
A	72a,P;a3:A	S,88a;A	J,80a;C(F)(G),H;D	L,G;C(F)(G),F;A$4294967295,G;I	G,P,G;AB	G,S,G;I	G<<4,F,F;C	F,68a;A	K,E;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F;C	68a,G;I$9,G,J;D	J,J;Y(F)(J),J;W	J,a4;D	G,G;C(F)(G),G;D	G,G;C(F)(G),J;I$1,J,J;C	J,(F)(G);a4:A	80a,G;v$1,G;j	a2;R	a1;a5:
d(c)

TEXT ·Fn19394(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$72,H,F;D	F,F;C(K)(F),G;N	G,a0;A$-1,K;R	a1;a0:D	G,G;C(K)(G),K;a1:
A	E,m+0(FP)
Q$0,K;Ad	a2
C	H,l0+8(FP)
A	F,96a;C	K,84a;A E,8a;O ·gcasmFwdFn17282(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,af;N	E,a3;A	H,E;a2:A	f,H;R	ad;a3:C	E,92a;A	32(H),J
C	l0+8(FP),L
I$28,L,P;I$32,L,L;A	f,K;R	a5;a4:A	32(J),S;C	92a,E;A	J,H;A	S,J;C	80a,P;A	L,K;C	76a,L;a5:D	L,L;D	P,P;C(J)(L),F;C(J)(P),L;A	96a,P;C(J)(P),S;N	S,a6;A	f,S;R	a9;a6:AU$31,K,a7;A	f,S;R	a9;a7:D	S,X;C(J)(X),X;Q	X,K;An	a8;A	f,S;R	a9;a8:I$4,S,S;D	S,S;C(J)(S),S;I	K<<2,S,S;D	S,S;C(J)(S),S;a9:C	S,76a;C	K,88a;I$12,S,X;D	X,X;I$12,S,T;C	T,80a;C(J)(X),J;N	J,aa;C	F,68a;C	L,64a;A	H,E;A E,8a;O ·gcasmFwdFn17309(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,af;A	32(H),J;C	80a,L;D	L,P;C	E,(J)(P);W	E,ac;C	68a,F;C	64a,L;A	E,J;C	92a,E;aa:A	L,K;A	E,G;A	H,E;A	J,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17381(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,af;W	E,ab;C	88a,L;I$1,L,L;C	84a,P;Q	L,P;j	a4;A	J,E;C	92a,H;A$1,K;R	ae;ab:A	J,E;C	92a,H;R	ad;ac:A	H,E;C	92a,H;ad:A	f,K;ae:C	K,72a;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),K
C	40(K),K;N	K,af;C	72a,E
C E,r0+16(FP)
d(c)
af:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn1941(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,F;I$12,H,G;D	G,G;C(K)(F),J;C(K)(G),G;W	G,a0;I$8,H,G;D	G,G;C(K)(G),L;W	L,a2;A	F,80a;C	J,48a;A	G,72a;C	L,44a;A	J,P;R	a3;a0:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K
C	l0+8(FP),F
I$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;N	K,a1
d(c)
a1:
d(c)
a2:A	f,(K)(G);I$16,H,F;D	F,F;C(K)(F),F;I$20,H,G;D	G,G;C	F,(K)(G);R	a0;a3:I$8,J,S;D	S,S;Y(K)(S),X;W	X,a6;C	J,52a;A	S,64a;I$24,J,X;D	X,X;Y(K)(X),K;W	K,a4;A	X,56a;I$16,J,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;A	56a,F;C	f,(K)(F);A	64a,F;Y(K)(F),G;W	G,a5;C	52a,J;a4:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;A	64a,F;C	f,(K)(F);a5:C	52a,F;I$28,F,G;D	G,G;A$-1,J;C	J,(K)(G)
C	l0+8(FP),H
A	72a,G;A	F,J;C	44a,L;C	48a,P;A	80a,F;a6:I$32,J,J;I	L<<5,P,S;Q	J,S;AS	a3;C(K)(F),J;R	a2

TEXT ·Fn19716(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	K,aa
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	32(E),G;D	K,J;C(G)(J),J;W	J,a3;I$148,H,L;D	L,L;C(G)(L),L;W	L,a3;D	J,P;C(G)(P),F;D	L,P;C(G)(P),P;U	P,F,P;N	P,a2;W	F,a1;C	J,84a;C	L,80a;I$8,J,J;D	J,J;C(G)(J),H;I$8,L,J;D	J,J;C(G)(J),K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,a0
C	l0+8(FP),H
C	l1+12(FP),K
A	E,P;A	J,G
A	m+0(FP),E
R	a2;a0:A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
C	80a,L;A	J,G;C	84a,J;a1:I$4,J,F;D	F,F;C(G)(F),F;I$4,L,J;D	J,J;C(G)(J),J;U	J,F,P;a2:N	P,a9;a3:I$8,K,F;D	F,F;C(G)(F),F;W	F,a6;I$8,H,J;D	J,J;C(G)(J),J;AB$256,J,J;I$4,F,L;D	L,L;C(G)(L),L;AB$256,L,L;Q	J,L;AA	a4;Q$0,J;A$-1,F;A$1,J;AF	NE,F,J,F;R	a5;a4:C	J,76a;I$4,H,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	f,F;U	E,F,G
A	m+0(FP),J
A	32(J),L;C	76a,P;Q$0,P;AF	NE,G,E,G;A	J,E
C	l0+8(FP),H
C	l1+12(FP),K
A	G,F;A	L,G;a5:N	F,aj;a6:I$4,K,F;D	F,F;C(G)(F),F;W	F,a8;D	F,J;C(G)(J),J;Q$0,J;Ad	a7;A	f,K;R	ad;a7:A	f,E;R	ab;a8:A	f,E;R	ab;a9:A$30,E
C E,r0+16(FP)
d(c)
aa:A	f,E;ab:
C E,r0+16(FP)
d(c)
ac:A	L,K;ad:AU$31,K,ae;A	f,L;R	ag;ae:Q	J,K;An	af;A	f,L;R	ag;af:I$4,F,L;D	L,L;C(G)(L),L;I	K<<2,L,L;D	L,L;C(G)(L),L;ag:D	L,P;C(G)(P),P;Q$4,P;AA	ah;I$1,K,L;Q	L,J;AR	ac;A	f,E;R	ab;ah:I$4,L,F;D	F,F;C(G)(F),F;N	F,ai;A	f,E;R	ab;ai:I$28,H,J;D	J,J;C(G)(J),K;A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn19817(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;N	F,ak;N	E,aj;A	f,E;R	ab;aj:A$31,E;R	ab;ak:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn19771(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;U$48,G,J;C	J,80(E);U$8,G,L;D	L,L;A	f,(F)(L);U$16,G,P;D	P,P;A	f,(F)(P);U$24,G,S;D	S,S;A	f,(F)(S);D	H,X;C(F)(X),F;N	F,a0;A	f,H;R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,72a;C	J,76a;A	L,96a;A	P,88a;A	S,80a;U$8,G,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn16997(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a1;A	F,E;C	72a,G;A	f,H;R	a9;a1:A	32(F),G
C	l0+8(FP),J
I$4,J,L;D	L,L;C(G)(L),K;W	K,a3;C	72a,G;U$16,G,H;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn16997(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a2;A	F,E;C	72a,G;A	f,H;R	a9;a2:A	32(F),G
C	l0+8(FP),J
a3:I$8,J,J;D	J,J;C(G)(J),K;N	K,a4;A	f,J;R	a6;a4:C	72a,G;U$24,G,H;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn16997(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a5;A	F,E;C	72a,G;A	f,H;R	a9;a5:A	32(F),G;A	80a,J;A(G)(J),J;a6:C	72a,L;U$32,L,P;D	P,P;A	J,(G)(P);A	96a,J;A(G)(J),J;C	76a,P;D	P,S;A	J,(G)(S);A	88a,J;A(G)(J),J;U$40,L,L;D	L,L;A	J,(G)(L);A	F,E
C	l1+12(FP),H
A$9010509,K;A	P,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17237(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:Q$0,E;AT	GT,H;A	G,E;C	72a,G;a9:C	G,80(E);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn19866(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,76a;U$16,J,J;C	J,80(E);I$24,H,J;D	J,J;A	J,80a;C(G)(J),H;A$-1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn19807(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;AU$31,E,a0;A	G,E;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a2;W	E,a4;A	32(H),K;I$24,E,F;D	F,F;A$12225,G;C	G,(K)(F);R	a4;a0:A	32(G),F;A	80a,J;C(F)(J),H;A	E,K;A	G,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn19808(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;A	E,H;A	f,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn19816(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;W	E,a1;A	32(F),J;D	E,L;C(J)(L),L;Q$16,L;j	a1;I$4,E,L;D	L,L;C(J)(L),L;I$8,L,P;D	P,P;C(J)(P),P;C	76a,S;U$4,S,X;D	X,X;C	P,(J)(X);D	L,L;C(J)(L),J;U$4,S,K;A	F,E;A	f,H;A	J,F;A$24362780,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17080(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a2;A	J,H;R	a4;a1:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9124577,H;A$133,K;A$9017440,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A$11,H;A$122,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;W	L,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	J,H;A	f,E;a4:C	76a,K;C	K,80(H)
C E,r0+16(FP)
d(c)

TEXT ·Fn1989(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;U$16,G,J;A	32(E),L;C	J,80(E);W	K,a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,76a;I$8,K,J;D	J,J;Y(L)(J),J;Q$7,J;j	a0;D	K,J;C(L)(J),J;I$20,J,P;D	P,P;C(L)(P),P;W	P,a5;I$8,J,S;D	S,S;I$16,J,J;D	J,J;C(L)(S),S;C	S,72a;C(L)(J),J;R	a8;a0:Q$8,J;AA	a1;A	f,J;R	a3;a1:D	K,J;C(L)(J),J;I$16,J,J;D	J,J;C(L)(J),J;A	·_consts+152(SB),P;C(L)(P),P;Q	J,P;j	a2;A$1,J;R	a3;a2:
C	K,l1+12(FP)
A	J,H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13700(SB);C 24a,E
A	m+0(FP),F
A	32(F),L
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	76a,G;A	E,J
A	m+0(FP),E
a3:W	J,a4;U$4,G,J;D	J,J;C	F,(L)(J);U$8,G,J;D	J,J;C	H,(L)(J);U$8,G,F;A	K,H;A$1261,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn8446(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;A	G,E;C	76a,G;R	a5;a4:A	·_consts+160(SB),G;C(L)(G),H;A$8522245,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),G
C	40(G),J;N	J,a6;A	G,E;C	76a,G;a5:C	G,80(E)
d(c)
a6:
d(c)
a7:Ak$2,S,X;AB$16,X,X;U	X,J,X;I$32,X,J;U$1,P,P;a8:I$8,J,X;D	X,X;Y(L)(X),X;W	X,a9;C	J,84a;C	P,80a;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1987(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),L
C	l0+8(FP),H
C	l2+16(FP),F
C	76a,G;C	84a,J;C	80a,P;C	72a,S;a9:Q$1,P;j	a7;R	a5

TEXT ·Fn19952(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	G,80a;U$16,G,J;C	J,80(E);Q$0,K;AR	a0;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;A	E,K
A	m+0(FP),E
a0:C	K,72a;I$1,K,H;A$9128593,K;A$38,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;W	E,a2;A	32(G),J;C	72a,L;Q$0,L;AR	a1;A	L,K
C	l0+8(FP),H
R	ac;a1:
C	l0+8(FP),H
A	H,K;A	L,F;R	a6;a2:A	f,E;R	a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:C	80a,H;C	H,80(G)
C E,r0+16(FP)
d(c)
a5:U$1,L,L;I$1,H,H;a6:D	H,P;k(J)(P),P;AQ$31,P,a7;A	·_consts+1224(SB),S;I	S,P,P;D	P,P;Y(J)(P),P;Q$224,P;j	a7;Q$1,L;AR	a5;A	f,H;R	ag;a7:Q$4,L;AK	a8;A	L,K;R	ac;a8:A	f,P;R	aa;a9:U$1,P,P;aa:I	K,F,S;I	S,P,S;U$1,S,S;D	S,S;k(J)(S),S;AQ$31,S,ab;A	·_consts+1224(SB),X;I	X,S,S;D	S,S;Y(J)(S),S;A$236,X;AB	X,S,S;Q$224,S;j	ab;I	P,L,S;Q$4,S;AR	a9;A$-1,H;R	ag;ab:I	P,L,K;ac:Ag$3,K;j	af;W	K,ae;Q$5,K;An	ad;A	f,F;A	f,L;R	at;ad:A	E,K;A$3,F;R	ai;ae:A	f,H;R	ag;af:A$-1,H;ag:C	E,76a;AU$31,H,ah;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9128593,H;A$42,K;A$8983674,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$11,H;A$118,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;C	76a,H;A$9128593,K;A$43,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),J;N	J,a3;A	f,E;R	a4;ah:C	80a,L;U$4,L,P;D	P,P;C	E,(J)(P);U$4,L,K;A	G,E;A	H,F;A$24127064,G;A	f,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17080(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a3;C	E,84a;A	J,E;C	76a,H;A$9128593,K;A$48,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),J;N	J,a3;C	84a,E;R	a4;ai:D	H,L;k(J)(L),L;AQ$31,L,aj;A	·_consts+1224(SB),P;I	P,L,L;D	L,L;Y(J)(L),L;R	ak;aj:A$255,L;ak:I$1,H,P;D	P,P;k(J)(P),P;AQ$31,P,al;A	·_consts+1224(SB),S;I	S,P,P;D	P,P;Y(J)(P),P;R	am;al:A$255,P;am:I$2,H,S;D	S,S;k(J)(S),S;AQ$31,S,an;A	·_consts+1224(SB),X;I	X,S,S;D	S,S;Y(J)(S),S;R	ao;an:A$255,S;ao:I$3,H,X;D	X,X;k(J)(X),X;AQ$31,X,ap;A	·_consts+1224(SB),T;I	T,X,X;D	X,X;Y(J)(X),X;R	aq;ap:A$255,X;aq:AO	P,L,T;AO	T,S,T;AO	T,X,T;k	T,T;AU$31,T,ar;A	K,E;A$-1,H;R	ag;ar:Aq$12,P,$8,P;AB$255,L,L;AO	L<<18,P,L;Aq$6,S,$8,P;AO	L,P,S;AJ$16,L,$16,L;D	E,T;k	L,(J)(T);AO	X,P,L;I$2,E,P;D	P,P;k	L,(J)(P);AJ$8,S,$24,L;I$1,E,P;D	P,P;k	L,(J)(P);A	K,E;A	F,H;R	ag;as:I$3,L,L;A	S,F;at:I	H,F,P;D	P,S;k(J)(S),S;AQ$31,S,au;A	·_consts+1224(SB),X;I	X,S,S;D	S,S;Y(J)(S),S;R	av;au:A$255,S;av:I$1,P,X;D	X,X;k(J)(X),X;AQ$31,X,aw;A	·_consts+1224(SB),T;I	T,X,X;D	X,X;Y(J)(X),X;R	ax;aw:A$255,X;ax:I$2,P,T;D	T,T;k(J)(T),T;AQ$31,T,ay;A	·_consts+1224(SB),Z;I	Z,T,T;D	T,T;Y(J)(T),T;R	az;ay:A$255,T;az:I$3,P,Z;D	Z,Z;k(J)(Z),Z;AQ$31,Z,b0;A	·_consts+1224(SB),g;I	g,Z,Z;D	Z,Z;Y(J)(Z),Z;R	b1;b0:A$255,Z;b1:AO	X,S,g;AO	g,T,g;AO	g,Z,g;k	g,g;AQ$31,g,b2;I	E,L,g;Ak$6,T,l;AO	T<<6,Z,T;I$2,g,Z;D	Z,Z;k	T,(J)(Z);Ak$12,X,T;AB$16128,l,Z;AO	X<<12,Z,X;AJ$8,X,$24,X;I$1,g,Z;D	Z,Z;k	X,(J)(Z);AB$983040,T,X;AO	S<<18,X,S;AJ$16,S,$16,S;D	g,X;k	S,(J)(X);I$4,F,S;U$4,K,X;Q	S,X;AR	as;I$3,g,S;I$4,P,H;I$6,L,F;A	E,K;A	S,E;R	ai;b2:A$-1,H;R	ag

TEXT ·Fn2008(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,56a;U$48,G,J;C	J,60a;C	J,80(E);D	K,L;A(F)(L),L;I$8,K,P;D	P,P;C(F)(P),P;D	H,S;A(F)(S),S;I$8,H,X;D	X,X;C(F)(X),X;A	·_consts+168(SB),T;A$2,Z;C	Z,(F)(T);A	·_consts+176(SB),T;C	J,(F)(T);A	·_consts+184(SB),J;U$32,G,T;C	T,(F)(J);U$24,G,J;D	J,J;C	X,(F)(J);U$32,G,J;D	J,J;A	S,(F)(J);U$8,G,J;D	J,J;C	P,(F)(J);U$16,G,G;D	G,G;A	L,(F)(G);A$27975176,H;A$27975224,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn12021(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;N	E,a4;A	32(F),G;C	56a,J;U$40,J,L;D	L,L;Y(G)(L),L;Q$4,L;j	a0;C	60a,H;D	H,K;A(G)(K),K;R	a1;a0:A	F,E;C	60a,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;C	60a,H;A	E,K;a1:A	K,64a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	K,F;A	64a,E;R	a5;a4:A	f,E;a5:C	56a,H;C	H,80(F)
C E,r0+16(FP)
d(c)

TEXT ·Fn20514(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
k(E),Ar;Q$8,G;Am	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A	32(E),J;I$384,H,L;C	L,76a;I$256,H,P;C	P,72a;I$128,H,S;C	S,68a;A	f,X;R	a2;a0:A$1,E
C E,r0+24(FP)
d(c)
a1:
C	l0+8(FP),H
A	P,K
C	l2+16(FP),F
C	76a,L;C	72a,P;C	68a,S;A	J,X;A	G,J
C	l3+20(FP),G
a2:C	X,80a;I$80,H,T;D	T,T;Y(J)(T),T;C	80(E),Z;C	Z,92a;U$16,Z,g;C	g,80(E);I	F,X,g;D	g,g;A(J)(g),g;U$8,Z,l;D	l,l;A	l,112a;A	g,(J)(l);AJ$1,T,$7,T;AU$0,T,a3;U$8,Z,H;C	H,88a;U$4,Z,G;D	G,G;A	G,104a;C(J)(G),L;D	L,P;D	H,X;A	X,96a;C(J)(X),T;AH	P>>4,T,P;A$252645135,Z;AB	P,Z,P;AH	P<<4,L,L;AH	P,T,P;AB$65535,L,T;D	P,Z;AH	Z>>16,T,T;AH	T,L,L;AH	T<<16,P,P;D	L,T;AH	T>>2,P,T;A$858993459,Z;AB	T,Z,T;AH	T,P,P;AH	T<<2,L,L;D	P,T;AH	T>>8,L,T;A$16711935,Z;AB	T,Z,T;AH	T,L,L;AH	T<<8,P,P;D	L,T;AH	T>>1,P,T;A$1431655765,Z;AB	T,Z,T;AH	T,P,P;C	P,(J)(X);AH	T<<1,L,L;C	L,(J)(G);A	S,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
C	88a,H;C	72a,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
C	88a,H;C	76a,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
A	32(E),G;A	96a,J;C(G)(J),L;A	104a,P;C(G)(P),S;D	S,X;AH	X>>1,L,X;A$1431655765,T;AB	T,X,X;AH	X,L,L;AH	X<<1,S,S;D	L,X;AH	X>>8,S,X;A$16711935,T;AB	T,X,X;AH	S,X,S;AH	X<<8,L,L;D	S,X;AH	X>>2,L,X;A$858993459,T;AB	T,X,X;AH	X<<2,S,S;AH	X,L,L;AB$65535,S,X;D	L,T;AH	T>>16,X,X;AH	X,S,S;AH	X<<16,L,L;D	S,X;AH	X>>4,L,X;A$252645135,T;AB	T,X,X;AH	X,L,L;C	L,(G)(J);AH	X<<4,S,J;C	J,(G)(P);R	a4;a3:U$8,Z,H;C	H,84a;U$4,Z,G;D	G,G;A	G,104a;C(J)(G),P;D	P,S;D	H,X;A	X,96a;C(J)(X),T;AH	S>>4,T,S;A$252645135,Z;AB	S,Z,S;AH	S<<4,P,P;AH	S,T,S;AB$65535,P,T;D	S,Z;AH	Z>>16,T,T;AH	T,P,P;AH	T<<16,S,S;D	P,T;AH	T>>2,S,T;A$858993459,Z;AB	T,Z,T;AH	T,S,S;AH	T<<2,P,P;D	S,T;AH	T>>8,P,T;A$16711935,Z;AB	T,Z,T;AH	T,P,P;AH	T<<8,S,S;D	P,T;AH	T>>1,S,T;A$1431655765,Z;AB	T,Z,T;AH	T,S,S;C	S,(J)(X);AH	T<<1,P,P;C	P,(J)(G);A	L,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
C	84a,H;C	72a,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
C	84a,H;C	68a,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20498(SB)
A	m+0(FP),E
A	32(E),G;A	96a,J;C(G)(J),L;A	104a,P;C(G)(P),S;D	S,X;AH	X>>1,L,X;A$1431655765,T;AB	T,X,X;AH	X,L,L;AH	X<<1,S,S;D	L,X;AH	X>>8,S,X;A$16711935,T;AB	T,X,X;AH	S,X,S;AH	X<<8,L,L;D	S,X;AH	X>>2,L,X;A$858993459,T;AB	T,X,X;AH	X<<2,S,S;AH	X,L,L;AB$65535,S,X;D	L,T;AH	T>>16,X,X;AH	X,S,S;AH	X<<16,L,L;D	S,X;AH	X>>4,L,X;A$252645135,T;AB	T,X,X;AH	X,L,L;C	L,(G)(J);AH	X<<4,S,J;C	J,(G)(P);a4:A	112a,J;A(G)(J),J;C	80a,L
C	l1+12(FP),P
I	P,L,S;D	S,S;A	J,(G)(S);C	92a,J;C	J,80(E);I$8,L,J
C	l3+20(FP),L
U$8,L,S;Q	J,S;AK	a1;R	a0

TEXT ·Fn21025(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),L;C	80(E),P;C	P,92a;U$16,P,S;C	S,80(E);D	H,S;A	S,112a;C(L)(S),S;U$4,P,X;D	X,X;A	X,104a;C	S,(L)(X);U$4,P,H;A	f,F;A	f,G;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn20003(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a4;N	E,a0;A	f,E;R	a7;a0:C	E,100a;A	32(L),K;D	E,F;C(K)(F),H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn18392(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;Q$1087,E;AA	a1;A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9133819,H;A$876,K;A$9170248,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A$6,H;A$219,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	f,F;R	a3;a1:A	K,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn18580(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;N	E,a2;A	K,E;A	f,F;R	a3;a2:A	32(K),F;I$80,E,G;D	G,G;C(F)(G),J;I$1,J,L;C	L,(F)(G);Q$0,J;AF	GT,E,f,F;A	K,E;a3:C	F,96a;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),K
C	40(K),F;W	F,a5;a4:A	f,E
C E,r0+24(FP)
d(c)
a5:C	96a,E;N	E,a6;A	K,L;A	f,E;R	a7;a6:A	32(K),H;A	104a,F;C(H)(F),F;A	112a,G;C	F,(H)(G);A	K,L;a7:C	92a,H;C	H,80(L)
C E,r0+24(FP)
d(c)

TEXT ·Fn21088(SB),$144-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
N	G,a2;AQ$0,J,a1;AU$1,J,a0;A$6,G;A$9172248,J;A	L,S;A	P,X;A$13346,T;A$13348,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1502,K;A$8973940,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+40(FP)
d(c)
a1:A$6,G;A$9171583,J;A	L,S;A	P,X;A$13346,T;A$13347,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1502,K;A$8973940,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;W	J,a4;a3:A	f,E
C E,r0+40(FP)
d(c)
a4:A	f,E
C E,r0+40(FP)
d(c)

TEXT ·Fn21340(SB),$144-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
N	G,a2;AQ$0,J,a1;AU$1,J,a0;A$6,G;A$9172248,J;A	L,S;A	P,X;A$13346,T;A$13348,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1726,K;A$8978132,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+40(FP)
d(c)
a1:A$6,G;A$9171583,J;A	L,S;A	P,X;A$13346,T;A$13347,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1726,K;A$8978132,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;W	J,a4;a3:A	f,E
C E,r0+40(FP)
d(c)
a4:A	f,E
C E,r0+40(FP)
d(c)

TEXT ·Fn21350(SB),$144-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
N	G,a2;AQ$0,J,a1;AU$1,J,a0;A$6,G;A$9172248,J;A	L,S;A	P,X;A$13346,T;A$13348,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1748,K;A$8978273,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+40(FP)
d(c)
a1:A$6,G;A$9171583,J;A	L,S;A	P,X;A$13346,T;A$13347,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1748,K;A$8978273,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;W	J,a4;a3:A	f,E
C E,r0+40(FP)
d(c)
a4:A	f,E
C E,r0+40(FP)
d(c)

TEXT ·Fn21352(SB),$144-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
N	G,a2;AQ$0,J,a1;AU$1,J,a0;A$912,G;A$9172195,J;A	L,S;A	P,X;A$13346,T;A$13348,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1750,K;A$8978246,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+40(FP)
d(c)
a1:A$912,G;A$9171505,J;A	L,S;A	P,X;A$13346,T;A$13347,Z;A$13344,L;A$13345,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;C Z,56a;O ·gcasmFwdFn21093(SB);C 64a,E
A	m+0(FP),g
C	40(g),g;N	g,a3
C E,r0+40(FP)
d(c)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118415,H;A$1750,K;A$8978246,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A$57,H;A$524550,K;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;W	J,a4;a3:A	f,E
C E,r0+40(FP)
d(c)
a4:A	f,E
C E,r0+40(FP)
d(c)

TEXT ·Fn214(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,80a;U$16,L,P;C	P,80(E);I$28,H,P;D	P,P;C(J)(P),P;Q$1,P;j	a3
C	K,l1+12(FP)
I$56,H,P;D	P,P;Y(J)(P),P;I$48,H,H;Q$6,P;j	a0;D	H,P;C(J)(P),P;R	a1;a0:C	H,84a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;W	E,a2;A	32(F),J;C	80a,L;A	E,P;A	F,E;a1:I$16,P,S;D	S,S;C(J)(S),K;A	·_consts+8(SB),S;C(J)(S),J;I$20,P,H;U$4,L,F;Q$0,J;A$10236884,L;AF	NE,J,L,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn337(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a6;A	32(J),G;C	80a,L;U$4,L,L;D	L,L;C(G)(L),F
C	l1+12(FP),H
A	E,K;A	J,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn215(SB)
A	m+0(FP),G
C	40(G),J;N	J,a6;R	a5;a2:A	F,E;A$9,H;A$1,K;A$4,F;C	84a,G;R	a4;a3:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A$1,H;A	f,K;A	f,F;A	f,G;a4:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,G;a5:C	80a,E;C	E,80(G)
d(c)
a6:
d(c)

TEXT ·Fn2148(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$16,J,F;C	F,80(E);U$4,J,L;D	L,L;A	L,80a;C	f,(G)(L);U$8,J,L;D	L,L;A	L,72a;C	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$4,J,P;C	P,(G)(L);U$12,J,L;D	L,L;U$8,J,J;C	J,(G)(L);A$8391105,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;AD$1,E;AA	a2;A	32(G),J
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;U$8,L,L;D	L,L;C(J)(L),H;A	80a,L;C(J)(L),K;A	72a,L;C(J)(L),F;A	G,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1977(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a1;a0:
d(c)
a1:W	E,a2;A	32(G),H;D	E,K;C(H)(K),K;I$4,E,F;D	F,F;C(H)(F),F;I$8,E,E;D	E,E;C(H)(E),E
C	l1+12(FP),J
I$8,J,L;D	L,L;C	E,(H)(L);I$4,J,L;D	L,L;C	F,(H)(L);D	J,F;C	K,(H)(F);Ag$65280,E;AA	a2;D	K,E;C(H)(E),K;I$1,K,K;C	K,(H)(E);a2:C	68a,E;C	E,80(G)
d(c)

TEXT ·Fn2186(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;U$16,J,F;C	F,80(E);I$16,H,L;D	L,L;A	L,112a;C(G)(L),P;C	P,72a;U$4,P,S;D	S,S;Y(G)(S),S;Q$1,S;j	a0;U$32,P,S;D	S,S;A(G)(S),S;A	·_consts+192(SB),X;A	S,(G)(X);U$40,P,S;D	S,S;A(G)(S),S;A	·_consts+200(SB),X;A	S,(G)(X);U$48,P,S;D	S,S;A(G)(S),S;A	·_consts+176(SB),X;A	S,(G)(X);U$56,P,S;D	S,S;A(G)(S),S;A	·_consts+208(SB),X;A	S,(G)(X);U$64,P,S;D	S,S;A(G)(S),S;A	·_consts+216(SB),X;A	S,(G)(X);U$72,P,S;D	S,S;A(G)(S),S;A	·_consts+224(SB),X;A	S,(G)(X);U$24,P,S;D	S,S;A(G)(S),S;A	·_consts+232(SB),X;A	S,(G)(X);U$16,P,S;D	S,S;A(G)(S),S;A	·_consts+240(SB),X;A	S,(G)(X);U$8,P,S;D	S,S;C(G)(S),S;A	·_consts+248(SB),X;C	S,(G)(X);A$1263,K;R	a1;a0:A$1262,K;a1:
A	E,m+0(FP)
C	J,76a;C	K,84a;U$4,J,L;D	L,L;A	L,104a;C	f,(G)(L);U$8,J,L;D	L,L;A	L,96a;C	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$4,J,P;C	P,(G)(L);U$12,J,L;D	L,L;U$8,J,J;C	J,(G)(L);A$9511338,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;AD$1,E;AA	a5;A	32(G),K;A	112a,F;C(K)(F),K;U$80,K,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn1984(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;A	96a,J;C(G)(J),L;Q$0,L;AR	a2;A	E,G;R	a5;a2:C	72a,L;U$80,L,L;C	L,92a;A	f,H;A	f,K;R	a4;a3:C	88a,P;I$16,P,H;C	92a,L;A	J,K;a4:C	H,88a;C	K,80a;D	L,J;C(G)(J),J;A	104a,L;C(G)(L),G;I	G,H,K;A	J,H;C	84a,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn1987(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),G;C	80a,J;I$1,J,J;A	96a,L;C(G)(L),P;Q	J,P;AR	a3;A	E,G;a5:C	76a,E;C	E,80(G)
d(c)
a6:
d(c)

TEXT ·Fn22076(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),L;U$16,L,P;A	32(E),S;C	P,80(E);N	F,a0;A$1,H;R	a7;a0:
A	E,m+0(FP)
C	L,92a;I$4,H,P;D	P,P;C(S)(P),H;AU$31,F,a4
C	K,l1+12(FP)
C	F,l2+16(FP)
C	H,96a;U$4,L,F;C	F,100a;A	K,G;A$2147483647,J;A	f,K;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn18036(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a5;N	E,a1;A	L,E;C	92a,L;A	f,H;R	a7;a1:
C	l1+12(FP),P
A$2147483647,S;I	S,P,G
C	l2+16(FP),X
U	S,X,S;AQ$31,S,a2;A	L,E;C	96a,H;C	92a,L;A	G,K;A	S,F;R	a4;a2:A	L,E;C	96a,H;A	f,K;C	100a,F;A$2147483647,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn18036(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a5;N	E,a3;A	L,E;C	92a,L;A	f,H;R	a7;a3:
C	l1+12(FP),P
U$2,P,K;A	L,E;C	96a,H;C	92a,L;A$1,F;a4:U$4,L,L;A	K,G;A	F,J;A	f,K;A	L,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn18036(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;W	P,a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:A	E,H;A	L,E;C	92a,L;a7:C	L,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn22298(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),P;C	80(E),S;C	S,88a;U$80,S,X;C	X,80(E);I$12,H,X;D	X,X;C(P)(X),X;Q$16384,X;j	a5
C	F,l2+16(FP)
N	K,a1;I$336,H,K;D	K,K;C(P)(K),K;N	K,a0;A	f,H;R	a8;a0:I$8,H,K;D	K,K;C(P)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn17710(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),H
C	l2+16(FP),F
D	F,F;C	E,(H)(F);A	K,E;C	88a,S;A$1,H;R	a8;a1:
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l3+20(FP)
I$336,H,G;D	G,G;A	G,96a;C(P)(G),H;A	J,K;A	L,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;Q$0,E;AR	a2;A	G,E;C	88a,S;A	f,H;R	a8;a2:A	32(G),J;C	88a,L;U$68,L,P;D	P,P;C	f,(J)(P);A	96a,S;C(J)(S),H;N	H,a3;A	G,E;A	L,S;A	f,H;R	a8;a3:A	P,96a;U$64,L,K;C	K,92a;U$68,L,F;A	G,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;N	E,a4;A	G,E;C	88a,S;A	f,H;R	a8;a4:A	32(G),P;A	96a,S;C(P)(S),L;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
C	92a,J;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn22299(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a6;C	88a,S;A	E,H;A	P,E;R	a8;a5:A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn22299(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;W	S,a7;a6:A	f,E
C E,r0+32(FP)
d(c)
a7:C	88a,S;A	E,H;A	P,E;a8:C	S,80(E);A	H,E
C E,r0+32(FP)
d(c)

TEXT ·Fn22426(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;A$596,K;A$9130069,F;A$121,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;W	E,a6;C	E,68a;A	32(J),L
C	l0+8(FP),P
I$588,P,S;D	S,S;C(L)(S),H;W	H,a0;I$592,P,P;D	P,P;C(L)(P),K;A	J,E;A$9130069,F;A$127,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	32(J),G;C	68a,H;I$588,H,L;D	L,L;C	E,(G)(L);W	E,a3;A	H,E
C	l0+8(FP),P
A	G,L;a0:I$584,P,K;D	K,K;C(L)(K),H;W	H,a2;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn17998(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),F;C	68a,G;I$584,G,J;D	J,J;C	E,(F)(J);N	E,a1;A	K,E;A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;C	68a,G;I$300,G,J;D	J,J;C(F)(J),K;I$268,G,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),G;C	68a,J;I$588,J,J;D	J,J;C(G)(J),H;A$9130069,K;A$82,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;C	68a,H;A	E,J;A$83,E;R	a4;a1:A	G,E
C E,r0+16(FP)
d(c)
a2:
C E,r0+16(FP)
d(c)
a3:A$133,E;a4:A$9130069,K;A	E,F;A	J,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;W	G,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn22609(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),E;D	H,F;C(E)(F),G;D	K,J;k	G,(E)(J);C(E)(F),F;AJ$8,F,$24,F;I$1,K,G;D	G,G;k	F,(E)(G);I$2,H,F;D	F,F;AG(E)(F),F;I$2,K,G;D	G,G;k	F,(E)(G);I$3,H,F;D	F,F;Y(E)(F),F;I$3,K,G;D	G,G;k	F,(E)(G);I$4,K,F;D	F,F;I$4,H,G;D	G,G;C(E)(G),J;k	J,(E)(F);C(E)(G),F;AJ$8,F,$24,F;I$5,K,G;D	G,G;k	F,(E)(G);I$6,H,F;D	F,F;AG(E)(F),F;I$6,K,G;D	G,G;k	F,(E)(G);I$7,H,F;D	F,F;Y(E)(F),F;I$7,K,G;D	G,G;k	F,(E)(G);I$8,K,F;D	F,F;I$8,H,G;D	G,G;C(E)(G),J;k	J,(E)(F);C(E)(G),F;AJ$8,F,$24,F;I$9,K,G;D	G,G;k	F,(E)(G);I$10,H,F;D	F,F;AG(E)(F),F;I$10,K,G;D	G,G;k	F,(E)(G);I$11,H,F;D	F,F;Y(E)(F),F;I$11,K,G;D	G,G;k	F,(E)(G);I$12,K,F;D	F,F;I$12,H,G;D	G,G;C(E)(G),J;k	J,(E)(F);C(E)(G),F;AJ$8,F,$24,F;I$13,K,G;D	G,G;k	F,(E)(G);I$14,H,F;D	F,F;AG(E)(F),F;I$14,K,G;D	G,G;k	F,(E)(G);I$15,H,H;D	H,H;Y(E)(H),H;I$15,K,K;D	K,K;k	H,(E)(K)
d(c)

TEXT ·Fn22630(SB),$256-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,88a;U$16,L,P;C	P,80(E);I$108,H,P;D	P,P;A	P,240a;C(J)(P),S;U$4,L,X;D	X,X;A	X,232a;C	S,(J)(X);I$128,H,S;C	S,100a;A$1073741824,T;Q	T,G;Am	a0
C	H,l0+8(FP)
I$32,H,Z;C	Z,68a;R	a7;a0:W	G,a1;I$32,H,T;U$4,L,Z;C	80(E),g;C	g,96a;U$16,g,l;C	l,72a;C	l,80(E);D	Z,Z;A	Z,224a;C(J)(Z),q;I$39,H,s;D	s,s;A	s,216a;Y(J)(s),r;A	r,z;U$1,g,u;D	u,u;k	r,(J)(u);I$38,H,r;D	r,r;A	r,208a;Y(J)(r),u;A	u,y;U$2,g,w;D	w,w;k	u,(J)(w);I$37,H,u;D	u,u;A	u,200a;Y(J)(u),w;A	w,AE;U$3,g,AI;D	AI,AI;k	w,(J)(AI);I$36,H,w;D	w,w;A	w,192a;Y(J)(w),AI;U$4,g,AN;D	AN,AN;A	AN,184a;k	AI,(J)(AN);I$35,H,AP;D	AP,AP;A	AP,176a;Y(J)(AP),n;A	n,c;U$5,g,AN;D	AN,AN;k	n,(J)(AN);I$34,H,AN;D	AN,AN;A	AN,168a;Y(J)(AN),n;A	n,L;U$6,g,P;D	P,P;k	n,(J)(P);I$33,H,P;D	P,P;A	P,160a;Y(J)(P),n;A	n,H;U$7,g,X;D	X,X;k	n,(J)(X);D	T,X;A	X,152a;Y(J)(X),T;U$8,g,n;D	n,n;A	n,144a;k	T,(J)(n);Aq$24,AI,$8,AI;AO	AE<<16,AI,AE;AO	y<<8,AE,y;AO	y,z,z;U$12,g,y;D	y,y;A	y,136a;C	z,(J)(y);Aq$24,T,$8,T;AO	H<<16,T,T;AO	L<<8,T,L;AO	L,c,L;D	l,T;A	T,128a;C	L,(J)(T);AB$7,q,q;A	f,H;R	a3;a1:C(J)(X),H;C	H,(J)(P);C	L,80(E);A$1,E
C E,r0+24(FP)
d(c)
a2:U$1,G,G;I$1,F,F;I$1,K,K;a3:N	q,a4;C	H,104a;C	G,92a;C	K,108a;C	F,112a;C	q,60a;A	l,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22623(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),L;AM$16,L,G;AH	G,L,G;A$4278255360,P;AB	P,G,G;AM$8,L,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),z;AM$16,z,X;AH	X,z,X;AB	P,X,P;AM$8,z,X;AH	P>>8,X,P;A	184a,X;C	P,(J)(X);C	104a,P;I$1,P,H;C	108a,K;C	112a,F;C	92a,G;A	160a,P;C	100a,S;A	152a,X;A	128a,T;A	224a,Z;C	96a,g;C	72a,l;C	60a,q;A	216a,s;A	208a,r;A	200a,u;A	136a,y;A	192a,w;A	168a,AN;A	176a,AP;A	144a,n;a4:I	q,g,AE;U$8,AE,AE;D	AE,AE;Y(J)(AE),AE;D	F,AI;Y(J)(AI),AI;AH	AE,AI,AE;D	K,AI;k	AE,(J)(AI);I$1,q,q;AB$7,q,q;Q$1,G;j	a2;W	H,a5;k	z,(J)(s);k	L,(J)(AP);AJ$8,z,$24,H;k	H,(J)(r);AJ$16,z,$16,H;k	H,(J)(u);AJ$24,z,$8,H;k	H,(J)(w);AJ$8,L,$24,H;k	H,(J)(AN);AJ$16,L,$16,H;k	H,(J)(P);AJ$24,L,$8,H;k	H,(J)(X);a5:C	q,(J)(Z);C	g,80(E);C	88a,L;A	240a,P;A	232a,X;R	a1;a6:
C	l0+8(FP),H
C	88a,L;A	232a,X;C	68a,Z;A	F,K;A	G,F;A	P,G;A	240a,P;a7:C	G,48a;C	K,56a;C	F,52a;U$4,L,g;C	80(E),l;C	l,84a;U$16,l,q;C	q,76a;C	q,80(E);D	g,g;A	g,224a;C(J)(g),s;I$39,H,r;D	r,r;A	r,216a;Y(J)(r),z;A	z,u;U$1,l,y;D	y,y;k	z,(J)(y);I$38,H,z;D	z,z;A	z,208a;Y(J)(z),y;A	y,w;U$2,l,AE;D	AE,AE;k	y,(J)(AE);I$37,H,y;D	y,y;A	y,200a;Y(J)(y),AE;A	AE,AI;U$3,l,AN;D	AN,AN;k	AE,(J)(AN);I$36,H,AE;D	AE,AE;A	AE,192a;Y(J)(AE),AN;U$4,l,AP;D	AP,AP;A	AP,184a;k	AN,(J)(AP);I$35,H,n;D	n,n;A	n,176a;Y(J)(n),c;A	c,P;U$5,l,X;D	X,X;k	c,(J)(X);I$34,H,X;D	X,X;A	X,168a;Y(J)(X),c;A	c,AP;U$6,l,L;D	L,L;k	c,(J)(L);I$33,H,L;D	L,L;A	L,160a;Y(J)(L),c;A	c,H;U$7,l,G;D	G,G;k	c,(J)(G);D	Z,G;A	G,152a;Y(J)(G),c;U$8,l,Z;D	Z,Z;A	Z,144a;k	c,(J)(Z);Aq$24,AN,$8,AN;AO	AI<<16,AN,AI;AO	w<<8,AI,w;AO	w,u,u;U$12,l,w;D	w,w;A	w,136a;C	u,(J)(w);Aq$24,c,$8,AI;AO	H<<16,AI,AI;AO	AP<<8,AI,AI;AO	AI,P,P;D	q,AI;A	AI,128a;C	P,(J)(AI);AB$7,s,s;A	K,H;A	F,AN;A	f,AP;A$1073741824,c;R	a9;a8:U$1,c,c;I$1,F,F;I$1,K,K;A	136a,w;A	Z,s;A	144a,Z;a9:N	s,aa;C	AP,116a;C	c,80a;C	K,120a;C	F,124a;C	s,64a;A	q,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22623(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),P;AM$16,P,G;AH	G,P,G;A$4278255360,L;AB	L,G,G;AM$8,P,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),u;AM$16,u,X;AH	X,u,X;AB	L,X,L;AM$8,u,X;AH	L>>8,X,L;A	184a,X;C	L,(J)(X);C	116a,L;I$1,L,AP;C	56a,H;C	120a,K;C	124a,F;A	152a,G;A	160a,L;C	100a,S;A	168a,X;A$1073741824,T;A	144a,Z;A	224a,g;C	84a,l;C	76a,q;C	64a,s;A	216a,r;A	208a,z;A	200a,y;A	136a,w;A	192a,AE;A	128a,AI;C	52a,AN;A	176a,n;C	80a,c;aa:I	s,l,w;U$8,w,w;D	w,w;Y(J)(w),w;D	F,Z;Y(J)(Z),Z;AH	w,Z,Z;D	K,w;k	Z,(J)(w);I$1,s,Z;AB$7,Z,Z;Q$1,c;j	a8;W	AP,ab;k	u,(J)(r);k	P,(J)(n);AJ$8,u,$24,F;k	F,(J)(z);AJ$16,u,$16,F;k	F,(J)(y);AJ$24,u,$8,F;k	F,(J)(AE);AJ$8,P,$24,F;k	F,(J)(X);AJ$16,P,$16,F;k	F,(J)(L);AJ$24,P,$8,F;k	F,(J)(G);ab:C	Z,(J)(g);C	l,80(E);I	T,H,F;I	T,AN,G;C	48a,L;U	T,L,P;Q	T,L;An	a6
C	l0+8(FP),H
C	88a,L;A	232a,X;A	F,K;A	G,F;A	P,G;A	240a,P;R	a0

TEXT ·Fn22645(SB),$256-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,88a;U$16,L,P;C	P,80(E);I$108,H,P;D	P,P;A	P,240a;C(J)(P),S;U$4,L,X;D	X,X;A	X,232a;C	S,(J)(X);I$128,H,S;C	S,100a;A$1073741824,T;Q	T,G;Am	a0
C	H,l0+8(FP)
I$32,H,Z;C	Z,68a;R	a7;a0:W	G,a1;I$32,H,T;U$4,L,Z;C	80(E),g;C	g,96a;U$16,g,l;C	l,72a;C	l,80(E);D	Z,Z;A	Z,224a;C(J)(Z),q;I$39,H,s;D	s,s;A	s,216a;Y(J)(s),r;A	r,z;U$1,g,u;D	u,u;k	r,(J)(u);I$38,H,r;D	r,r;A	r,208a;Y(J)(r),u;A	u,y;U$2,g,w;D	w,w;k	u,(J)(w);I$37,H,u;D	u,u;A	u,200a;Y(J)(u),w;A	w,AE;U$3,g,AI;D	AI,AI;k	w,(J)(AI);I$36,H,w;D	w,w;A	w,192a;Y(J)(w),AI;U$4,g,AN;D	AN,AN;A	AN,184a;k	AI,(J)(AN);I$35,H,AP;D	AP,AP;A	AP,176a;Y(J)(AP),n;A	n,c;U$5,g,AN;D	AN,AN;k	n,(J)(AN);I$34,H,AN;D	AN,AN;A	AN,168a;Y(J)(AN),n;A	n,L;U$6,g,P;D	P,P;k	n,(J)(P);I$33,H,P;D	P,P;A	P,160a;Y(J)(P),n;A	n,H;U$7,g,X;D	X,X;k	n,(J)(X);D	T,X;A	X,152a;Y(J)(X),T;U$8,g,n;D	n,n;A	n,144a;k	T,(J)(n);Aq$24,AI,$8,AI;AO	AE<<16,AI,AE;AO	y<<8,AE,y;AO	y,z,z;U$12,g,y;D	y,y;A	y,136a;C	z,(J)(y);Aq$24,T,$8,T;AO	H<<16,T,T;AO	L<<8,T,L;AO	L,c,L;D	l,T;A	T,128a;C	L,(J)(T);AB$7,q,q;A	f,H;R	a3;a1:C(J)(X),H;C	H,(J)(P);C	L,80(E);A$1,E
C E,r0+24(FP)
d(c)
a2:U$1,G,G;I$1,F,F;I$1,K,K;a3:N	q,a4;C	H,104a;C	G,92a;C	K,108a;C	F,112a;C	q,60a;A	l,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22638(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),L;AM$16,L,G;AH	G,L,G;A$4278255360,P;AB	P,G,G;AM$8,L,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),z;AM$16,z,X;AH	X,z,X;AB	P,X,P;AM$8,z,X;AH	P>>8,X,P;A	184a,X;C	P,(J)(X);C	104a,P;I$1,P,H;C	108a,K;C	112a,F;C	92a,G;A	160a,P;C	100a,S;A	152a,X;A	128a,T;A	224a,Z;C	96a,g;C	72a,l;C	60a,q;A	216a,s;A	208a,r;A	200a,u;A	136a,y;A	192a,w;A	168a,AN;A	176a,AP;A	144a,n;a4:I	q,g,AE;U$8,AE,AE;D	AE,AE;Y(J)(AE),AE;D	F,AI;Y(J)(AI),AI;AH	AE,AI,AE;D	K,AI;k	AE,(J)(AI);I$1,q,q;AB$7,q,q;Q$1,G;j	a2;W	H,a5;k	z,(J)(s);k	L,(J)(AP);AJ$8,z,$24,H;k	H,(J)(r);AJ$16,z,$16,H;k	H,(J)(u);AJ$24,z,$8,H;k	H,(J)(w);AJ$8,L,$24,H;k	H,(J)(AN);AJ$16,L,$16,H;k	H,(J)(P);AJ$24,L,$8,H;k	H,(J)(X);a5:C	q,(J)(Z);C	g,80(E);C	88a,L;A	240a,P;A	232a,X;R	a1;a6:
C	l0+8(FP),H
C	88a,L;A	232a,X;C	68a,Z;A	F,K;A	G,F;A	P,G;A	240a,P;a7:C	G,48a;C	K,56a;C	F,52a;U$4,L,g;C	80(E),l;C	l,84a;U$16,l,q;C	q,76a;C	q,80(E);D	g,g;A	g,224a;C(J)(g),s;I$39,H,r;D	r,r;A	r,216a;Y(J)(r),z;A	z,u;U$1,l,y;D	y,y;k	z,(J)(y);I$38,H,z;D	z,z;A	z,208a;Y(J)(z),y;A	y,w;U$2,l,AE;D	AE,AE;k	y,(J)(AE);I$37,H,y;D	y,y;A	y,200a;Y(J)(y),AE;A	AE,AI;U$3,l,AN;D	AN,AN;k	AE,(J)(AN);I$36,H,AE;D	AE,AE;A	AE,192a;Y(J)(AE),AN;U$4,l,AP;D	AP,AP;A	AP,184a;k	AN,(J)(AP);I$35,H,n;D	n,n;A	n,176a;Y(J)(n),c;A	c,P;U$5,l,X;D	X,X;k	c,(J)(X);I$34,H,X;D	X,X;A	X,168a;Y(J)(X),c;A	c,AP;U$6,l,L;D	L,L;k	c,(J)(L);I$33,H,L;D	L,L;A	L,160a;Y(J)(L),c;A	c,H;U$7,l,G;D	G,G;k	c,(J)(G);D	Z,G;A	G,152a;Y(J)(G),c;U$8,l,Z;D	Z,Z;A	Z,144a;k	c,(J)(Z);Aq$24,AN,$8,AN;AO	AI<<16,AN,AI;AO	w<<8,AI,w;AO	w,u,u;U$12,l,w;D	w,w;A	w,136a;C	u,(J)(w);Aq$24,c,$8,AI;AO	H<<16,AI,AI;AO	AP<<8,AI,AI;AO	AI,P,P;D	q,AI;A	AI,128a;C	P,(J)(AI);AB$7,s,s;A	K,H;A	F,AN;A	f,AP;A$1073741824,c;R	a9;a8:U$1,c,c;I$1,F,F;I$1,K,K;A	136a,w;A	Z,s;A	144a,Z;a9:N	s,aa;C	AP,116a;C	c,80a;C	K,120a;C	F,124a;C	s,64a;A	q,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22638(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),P;AM$16,P,G;AH	G,P,G;A$4278255360,L;AB	L,G,G;AM$8,P,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),u;AM$16,u,X;AH	X,u,X;AB	L,X,L;AM$8,u,X;AH	L>>8,X,L;A	184a,X;C	L,(J)(X);C	116a,L;I$1,L,AP;C	56a,H;C	120a,K;C	124a,F;A	152a,G;A	160a,L;C	100a,S;A	168a,X;A$1073741824,T;A	144a,Z;A	224a,g;C	84a,l;C	76a,q;C	64a,s;A	216a,r;A	208a,z;A	200a,y;A	136a,w;A	192a,AE;A	128a,AI;C	52a,AN;A	176a,n;C	80a,c;aa:I	s,l,w;U$8,w,w;D	w,w;Y(J)(w),w;D	F,Z;Y(J)(Z),Z;AH	w,Z,Z;D	K,w;k	Z,(J)(w);I$1,s,Z;AB$7,Z,Z;Q$1,c;j	a8;W	AP,ab;k	u,(J)(r);k	P,(J)(n);AJ$8,u,$24,F;k	F,(J)(z);AJ$16,u,$16,F;k	F,(J)(y);AJ$24,u,$8,F;k	F,(J)(AE);AJ$8,P,$24,F;k	F,(J)(X);AJ$16,P,$16,F;k	F,(J)(L);AJ$24,P,$8,F;k	F,(J)(G);ab:C	Z,(J)(g);C	l,80(E);I	T,H,F;I	T,AN,G;C	48a,L;U	T,L,P;Q	T,L;An	a6
C	l0+8(FP),H
C	88a,L;A	232a,X;A	F,K;A	G,F;A	P,G;A	240a,P;R	a0

TEXT ·Fn22670(SB),$224-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,128a;U$16,L,P;C	P,80(E);I$108,H,P;D	P,P;A	P,208a;C(J)(P),S;U$4,L,X;D	X,X;A	X,200a;C	S,(J)(X);I$128,H,S;C	S,136a;A$1073741824,T;Q	T,G;Am	a0
C	H,l0+8(FP)
I$32,H,Z;C	Z,104a;R	a7;a0:W	G,a1;I$32,H,T;U$4,L,Z;C	80(E),g;C	g,120a;U$16,g,l;C	l,108a;C	l,80(E);D	Z,Z;A	Z,192a;C(J)(Z),q;I$39,H,s;D	s,s;Y(J)(s),s;A	s,r;U$1,g,z;D	z,z;k	s,(J)(z);I$38,H,s;D	s,s;Y(J)(s),s;A	s,z;U$2,g,u;D	u,u;k	s,(J)(u);I$37,H,s;D	s,s;Y(J)(s),s;A	s,u;U$3,g,y;D	y,y;k	s,(J)(y);I$36,H,s;D	s,s;A	s,184a;Y(J)(s),y;A	y,w;U$4,g,AE;D	AE,AE;A	AE,176a;k	y,(J)(AE);I$35,H,y;D	y,y;Y(J)(y),y;A	y,AI;U$5,g,AN;D	AN,AN;k	y,(J)(AN);I$34,H,y;D	y,y;Y(J)(y),y;A	y,AN;U$6,g,AP;D	AP,AP;k	y,(J)(AP);I$33,H,y;D	y,y;Y(J)(y),y;A	y,AP;U$7,g,n;D	n,n;k	y,(J)(n);D	T,T;A	T,168a;Y(J)(T),y;A	y,n;U$8,g,c;D	c,c;A	c,160a;k	y,(J)(c);AO	u<<8,w,u;AO	z<<16,u,z;AO	r<<24,z,r;U$12,g,z;D	z,z;A	z,152a;C	r,(J)(z);AO	AP<<8,n,u;AO	AN<<16,u,u;AO	AI<<24,u,u;D	l,y;A	y,144a;C	u,(J)(y);AB$7,q,q;A	f,H;R	a3;a1:C(J)(X),H;C	H,(J)(P);C	L,80(E);A$1,E
C E,r0+24(FP)
d(c)
a2:U$1,G,G;I$1,F,F;I$1,K,K;a3:N	q,a4;C	H,140a;C	G,116a;C	K,64a;C	F,68a;C	q,96a;A	l,H;A	S,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20497(SB)
A	m+0(FP),E
A	32(E),J;A	144a,G;C(J)(G),u;A	160a,L;C	u,(J)(L);A	152a,P;C(J)(P),r;A	176a,S;C	r,(J)(S);C	140a,X;I$1,X,H;C	64a,K;C	68a,F;C	116a,G;C	128a,L;A	208a,P;C	136a,S;A	200a,X;A	168a,T;A	192a,Z;C	120a,g;C	108a,l;C	96a,q;A	184a,s;A	152a,z;A	144a,y;A	176a,AE;A	160a,c;a4:I	q,g,w;U$8,w,w;D	w,w;Y(J)(w),w;D	F,AI;Y(J)(AI),AI;AH	w,AI,w;D	K,AI;k	w,(J)(AI);I$1,q,q;AB$7,q,q;Q$1,G;j	a2;W	H,a5;C	r,(J)(s);C	u,(J)(T);a5:C	q,(J)(Z);C	g,80(E);R	a1;a6:A	g,G;A	P,K;A	X,F;A	208a,P;A	200a,X;a7:C	G,84a;C	K,92a;C	F,88a;U$4,L,g;C	80(E),l;C	l,124a;U$16,l,q;C	q,112a;C	q,80(E);D	g,g;A	g,192a;C(J)(g),s;I$39,H,r;D	r,r;Y(J)(r),r;A	r,z;U$1,l,u;D	u,u;k	r,(J)(u);I$38,H,r;D	r,r;Y(J)(r),r;A	r,u;U$2,l,y;D	y,y;k	r,(J)(y);I$37,H,r;D	r,r;Y(J)(r),r;A	r,y;U$3,l,w;D	w,w;k	r,(J)(w);I$36,H,r;D	r,r;A	r,184a;Y(J)(r),w;A	w,AE;U$4,l,AI;D	AI,AI;A	AI,176a;k	w,(J)(AI);I$35,H,w;D	w,w;Y(J)(w),w;A	w,AN;U$5,l,AP;D	AP,AP;k	w,(J)(AP);I$34,H,w;D	w,w;Y(J)(w),w;A	w,AP;U$6,l,n;D	n,n;k	w,(J)(n);I$33,H,w;D	w,w;Y(J)(w),w;A	w,n;U$7,l,c;D	c,c;k	w,(J)(c);D	Z,w;A	w,168a;Y(J)(w),c;A	c,P;U$8,l,X;D	X,X;A	X,160a;k	c,(J)(X);AO	y<<8,AE,y;AO	u<<16,y,u;AO	z<<24,u,z;U$12,l,u;D	u,u;A	u,152a;C	z,(J)(u);AO	n<<8,P,P;AO	AP<<16,P,P;AO	AN<<24,P,P;D	q,y;A	y,144a;C	P,(J)(y);AB$7,s,s;A	K,AE;A	F,AN;A	f,AP;A$1073741824,n;R	a9;a8:U$1,n,n;I$1,F,F;I$1,K,K;A	176a,AI;a9:N	s,aa;C	AP,72a;C	n,132a;C	K,76a;C	F,80a;C	s,100a;A	q,H;A	S,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn20497(SB)
A	m+0(FP),E
A	32(E),J;A	144a,G;C(J)(G),P;A	160a,L;C	P,(J)(L);A	152a,S;C(J)(S),z;A	176a,X;C	z,(J)(X);C	72a,T;I$1,T,AP
C	l0+8(FP),H
C	76a,K;C	80a,F;C	84a,G;C	128a,L;C	136a,S;A	160a,X;A$1073741824,T;C	104a,Z;A	192a,g;C	124a,l;C	112a,q;C	100a,s;A	184a,r;A	152a,u;A	144a,y;A	168a,w;C	92a,AE;A	176a,AI;C	88a,AN;C	132a,n;aa:I	s,l,c;U$8,c,c;D	c,c;Y(J)(c),c;D	F,AI;Y(J)(AI),AI;AH	AI,c,AI;D	K,c;k	AI,(J)(c);I$1,s,s;AB$7,s,s;Q$1,n;j	a8;W	AP,ab;C	z,(J)(r);C	P,(J)(w);ab:C	s,(J)(g);C	l,80(E);I	T,AE,P;I	T,AN,X;U	T,G,g;Q	T,G;An	a6;A	g,G;A	P,K;A	X,F;A	208a,P;A	200a,X;R	a0

TEXT ·Fn22694(SB),$256-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,84a;U$16,L,P;C	P,80(E);I$108,H,P;D	P,P;A	P,240a;C(J)(P),S;U$4,L,X;D	X,X;A	X,232a;C	S,(J)(X);I$128,H,S;C	S,96a;A$1073741824,T;Q	T,G;Am	a0
C	H,l0+8(FP)
I$32,H,Z;C	Z,64a;R	a9;a0:W	G,a2;U$4,L,T;C	80(E),Z;U$16,Z,g;C	g,80(E);D	T,T;C(J)(T),l;AQ$31,l,a1;C	Z,92a;C	g,68a;A	T,224a;I$32,H,q;I$39,H,s;D	s,s;A	s,216a;Y(J)(s),r;A	r,z;U$1,Z,u;D	u,u;k	r,(J)(u);I$38,H,r;D	r,r;A	r,208a;Y(J)(r),u;A	u,y;U$2,Z,w;D	w,w;k	u,(J)(w);I$37,H,u;D	u,u;A	u,200a;Y(J)(u),w;A	w,AE;U$3,Z,AI;D	AI,AI;k	w,(J)(AI);I$36,H,w;D	w,w;A	w,192a;Y(J)(w),AI;U$4,Z,AN;D	AN,AN;A	AN,184a;k	AI,(J)(AN);I$35,H,AP;D	AP,AP;A	AP,176a;Y(J)(AP),n;A	n,c;U$5,Z,AN;D	AN,AN;k	n,(J)(AN);I$34,H,AN;D	AN,AN;A	AN,168a;Y(J)(AN),n;A	n,L;U$6,Z,P;D	P,P;k	n,(J)(P);I$33,H,P;D	P,P;A	P,160a;Y(J)(P),n;A	n,H;U$7,Z,X;D	X,X;k	n,(J)(X);D	q,X;A	X,152a;Y(J)(X),q;U$8,Z,n;D	n,n;A	n,144a;k	q,(J)(n);Aq$24,AI,$8,AI;AO	AE<<16,AI,AE;AO	y<<8,AE,y;AO	y,z,z;U$12,Z,y;D	y,y;A	y,136a;C	z,(J)(y);Aq$24,q,$8,q;AO	H<<16,q,q;AO	L<<8,q,L;AO	L,c,L;D	g,q;A	q,128a;C	L,(J)(q);AB$7,l,l;A	f,H;R	a5;a1:A$-1,H;R	a3;a2:C(J)(X),H;C	H,(J)(P);C	L,80(E);A$1,E
C E,r0+24(FP)
d(c)
a3:C	H,(J)(T);C	Z,80(E);R	a2;a4:U$1,G,G;I$1,F,F;I$1,K,K;a5:N	l,a6;C	H,100a;C	G,88a;C	K,104a;C	F,108a;C	l,56a;A	g,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22690(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),L;AM$16,L,G;AH	G,L,G;A$4278255360,P;AB	P,G,G;AM$8,L,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),z;AM$16,z,X;AH	X,z,X;AB	P,X,P;AM$8,z,X;AH	P>>8,X,P;A	184a,X;C	P,(J)(X);C	100a,P;I$1,P,H;C	104a,K;C	108a,F;C	88a,G;A	160a,P;C	96a,S;A	152a,X;A	224a,T;C	92a,Z;C	68a,g;C	56a,l;A	128a,q;A	216a,s;A	208a,r;A	200a,u;A	136a,y;A	192a,w;A	168a,AN;A	176a,AP;A	144a,n;a6:I	l,Z,AE;U$8,AE,AE;D	AE,AE;Y(J)(AE),AE;D	F,AI;Y(J)(AI),AI;AH	AE,AI,AE;D	K,AI;k	AE,(J)(AI);I$1,l,l;AB$7,l,l;Q$1,G;j	a4;W	H,a7;k	z,(J)(s);k	L,(J)(AP);AJ$8,z,$24,H;k	H,(J)(r);AJ$16,z,$16,H;k	H,(J)(u);AJ$24,z,$8,H;k	H,(J)(w);AJ$8,L,$24,H;k	H,(J)(AN);AJ$16,L,$16,H;k	H,(J)(P);AJ$24,L,$8,H;k	H,(J)(X);a7:C	84a,L;A	240a,P;A	232a,X;A	l,H;R	a3;a8:A	g,K;A	l,G;a9:U$4,L,g;C	80(E),l;U$16,l,q;C	q,80(E);D	g,g;C(J)(g),s;AU$31,s,aa;A$-1,q;R	af;aa:C	l,80a;C	q,72a;A	g,224a;C	K,52a;C	F,48a;C	G,124a;I$39,H,r;D	r,r;A	r,216a;Y(J)(r),z;A	z,u;U$1,l,y;D	y,y;k	z,(J)(y);I$38,H,z;D	z,z;A	z,208a;Y(J)(z),y;A	y,w;U$2,l,AE;D	AE,AE;k	y,(J)(AE);I$37,H,y;D	y,y;A	y,200a;Y(J)(y),AE;A	AE,AI;U$3,l,AN;D	AN,AN;k	AE,(J)(AN);I$36,H,AE;D	AE,AE;A	AE,192a;Y(J)(AE),AN;U$4,l,AP;D	AP,AP;A	AP,184a;k	AN,(J)(AP);I$35,H,n;D	n,n;A	n,176a;Y(J)(n),c;A	c,P;U$5,l,X;D	X,X;k	c,(J)(X);I$34,H,X;D	X,X;A	X,168a;Y(J)(X),c;A	c,AP;U$6,l,L;D	L,L;k	c,(J)(L);I$33,H,L;D	L,L;A	L,160a;Y(J)(L),c;A	c,H;U$7,l,G;D	G,G;k	c,(J)(G);D	Z,G;A	G,152a;Y(J)(G),c;U$8,l,Z;D	Z,Z;A	Z,144a;k	c,(J)(Z);Aq$24,AN,$8,AN;AO	AI<<16,AN,AI;AO	w<<8,AI,w;AO	w,u,u;U$12,l,w;D	w,w;A	w,136a;C	u,(J)(w);Aq$24,c,$8,AI;AO	H<<16,AI,AI;AO	AP<<8,AI,AI;AO	AI,P,P;D	q,AI;A	AI,128a;C	P,(J)(AI);AB$7,s,s;A	K,H;A	F,AN;A	f,AP;A$1073741824,c;R	ac;ab:U$1,c,c;I$1,F,F;I$1,K,K;A	136a,w;A	Z,s;A	144a,Z;ac:N	s,ad;C	AP,112a;C	c,76a;C	K,116a;C	F,120a;C	s,60a;A	q,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22690(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),P;AM$16,P,G;AH	G,P,G;A$4278255360,L;AB	L,G,G;AM$8,P,S;AH	G>>8,S,G;A	144a,S;C	G,(J)(S);A	136a,G;C(J)(G),u;AM$16,u,X;AH	X,u,X;AB	L,X,L;AM$8,u,X;AH	L>>8,X,L;A	184a,X;C	L,(J)(X);C	112a,L;I$1,L,AP;C	52a,H;C	116a,K;C	120a,F;A	152a,G;A	160a,L;C	96a,S;A	168a,X;A$1073741824,T;A	144a,Z;A	224a,g;C	80a,l;C	72a,q;C	60a,s;A	216a,r;A	208a,z;A	200a,y;A	136a,w;A	192a,AE;A	128a,AI;C	48a,AN;A	176a,n;C	76a,c;ad:I	s,l,w;U$8,w,w;D	w,w;Y(J)(w),w;D	F,Z;Y(J)(Z),Z;AH	w,Z,Z;D	K,w;k	Z,(J)(w);I$1,s,Z;AB$7,Z,Z;Q$1,c;j	ab;W	AP,ae;k	u,(J)(r);k	P,(J)(n);AJ$8,u,$24,F;k	F,(J)(z);AJ$16,u,$16,F;k	F,(J)(y);AJ$24,u,$8,F;k	F,(J)(AE);AJ$8,P,$24,F;k	F,(J)(X);AJ$16,P,$16,F;k	F,(J)(L);AJ$24,P,$8,F;k	F,(J)(G);ae:A	H,K;A	AN,F;C	124a,G;C	84a,L;A	240a,P;A	232a,X;A	Z,q
C	l0+8(FP),H
C	64a,Z;af:C	q,(J)(g);C	l,80(E);I	T,K,g;I	T,F,F;U	T,G,l;Q	T,G;An	a8;A	l,G;A	g,K;R	a0

TEXT ·Fn22720(SB),$208-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,112a;U$16,L,P;C	P,80(E);I$108,H,P;D	P,P;A	P,192a;C(J)(P),S;U$4,L,X;D	X,X;A	X,184a;C	S,(J)(X);I$128,H,S;C	S,120a;A$1073741824,T;Q	T,G;Am	a0
C	H,l0+8(FP)
I$32,H,Z;C	Z,88a;R	a7;a0:W	G,a1;I$32,H,T;U$4,L,Z;C	80(E),g;C	g,104a;U$16,g,l;C	l,92a;C	l,80(E);D	Z,Z;A	Z,176a;C(J)(Z),q;I$39,H,s;D	s,s;Y(J)(s),s;A	s,r;U$1,g,z;D	z,z;k	s,(J)(z);I$38,H,s;D	s,s;Y(J)(s),s;A	s,z;U$2,g,u;D	u,u;k	s,(J)(u);I$37,H,s;D	s,s;Y(J)(s),s;A	s,u;U$3,g,y;D	y,y;k	s,(J)(y);I$36,H,s;D	s,s;A	s,168a;Y(J)(s),y;A	y,w;U$4,g,AE;D	AE,AE;A	AE,160a;k	y,(J)(AE);I$35,H,y;D	y,y;Y(J)(y),y;A	y,AI;U$5,g,AN;D	AN,AN;k	y,(J)(AN);I$34,H,y;D	y,y;Y(J)(y),y;A	y,AN;U$6,g,AP;D	AP,AP;k	y,(J)(AP);I$33,H,y;D	y,y;Y(J)(y),y;A	y,AP;U$7,g,n;D	n,n;k	y,(J)(n);D	T,T;A	T,152a;Y(J)(T),y;A	y,n;U$8,g,c;D	c,c;A	c,144a;k	y,(J)(c);AO	u<<8,w,u;AO	z<<16,u,z;AO	r<<24,z,r;U$12,g,z;D	z,z;A	z,136a;C	r,(J)(z);AO	AP<<8,n,u;AO	AN<<16,u,u;AO	AI<<24,u,u;D	l,y;A	y,128a;C	u,(J)(y);AB$7,q,q;A	f,H;R	a3;a1:C(J)(X),H;C	H,(J)(P);C	L,80(E);A$1,E
C E,r0+24(FP)
d(c)
a2:U$1,G,G;I$1,F,F;I$1,K,K;a3:N	q,a4;C	H,124a;C	G,100a;C	K,48a;C	F,52a;C	q,80a;A	l,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22714(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),u;A	144a,G;C	u,(J)(G);A	136a,L;C(J)(L),r;A	160a,P;C	r,(J)(P);C	124a,S;I$1,S,H;C	48a,K;C	52a,F;C	100a,G;C	112a,L;A	192a,P;C	120a,S;A	184a,X;A	152a,T;A	176a,Z;C	104a,g;C	92a,l;C	80a,q;A	168a,s;A	136a,z;A	128a,y;A	160a,AE;A	144a,c;a4:I	q,g,w;U$8,w,w;D	w,w;Y(J)(w),w;D	F,AI;Y(J)(AI),AI;AH	w,AI,w;D	K,AI;k	w,(J)(AI);I$1,q,q;AB$7,q,q;Q$1,G;j	a2;W	H,a5;C	r,(J)(s);C	u,(J)(T);a5:C	q,(J)(Z);C	g,80(E);R	a1;a6:A	X,G;A	F,K;A	P,F;A	192a,P;A	184a,X;a7:C	G,68a;C	K,76a;C	F,72a;U$4,L,g;C	80(E),l;C	l,108a;U$16,l,q;C	q,96a;C	q,80(E);D	g,g;A	g,176a;C(J)(g),s;I$39,H,r;D	r,r;Y(J)(r),r;A	r,z;U$1,l,u;D	u,u;k	r,(J)(u);I$38,H,r;D	r,r;Y(J)(r),r;A	r,u;U$2,l,y;D	y,y;k	r,(J)(y);I$37,H,r;D	r,r;Y(J)(r),r;A	r,y;U$3,l,w;D	w,w;k	r,(J)(w);I$36,H,r;D	r,r;A	r,168a;Y(J)(r),w;A	w,AE;U$4,l,AI;D	AI,AI;A	AI,160a;k	w,(J)(AI);I$35,H,w;D	w,w;Y(J)(w),w;A	w,AN;U$5,l,AP;D	AP,AP;k	w,(J)(AP);I$34,H,w;D	w,w;Y(J)(w),w;A	w,AP;U$6,l,n;D	n,n;k	w,(J)(n);I$33,H,w;D	w,w;Y(J)(w),w;A	w,n;U$7,l,c;D	c,c;k	w,(J)(c);D	Z,w;A	w,152a;Y(J)(w),c;A	c,P;U$8,l,X;D	X,X;A	X,144a;k	c,(J)(X);AO	y<<8,AE,y;AO	u<<16,y,u;AO	z<<24,u,z;U$12,l,u;D	u,u;A	u,136a;C	z,(J)(u);AO	n<<8,P,P;AO	AP<<16,P,P;AO	AN<<24,P,P;D	q,y;A	y,128a;C	P,(J)(y);AB$7,s,s;A	K,AE;A	F,AN;A	f,AP;A$1073741824,n;R	a9;a8:U$1,n,n;I$1,F,F;I$1,K,K;A	160a,AI;a9:N	s,aa;C	AP,56a;C	n,116a;C	K,60a;C	F,64a;C	s,84a;A	q,H;A	S,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22714(SB)
A	m+0(FP),E
A	32(E),J;A	128a,F;C(J)(F),P;A	144a,G;C	P,(J)(G);A	136a,L;C(J)(L),z;A	160a,S;C	z,(J)(S);C	56a,X;I$1,X,AP
C	l0+8(FP),H
C	60a,K;C	64a,F;C	68a,G;C	112a,L;C	120a,S;A	144a,X;A$1073741824,T;C	88a,Z;A	176a,g;C	108a,l;C	96a,q;C	84a,s;A	168a,r;A	136a,u;A	128a,y;A	152a,w;C	76a,AE;A	160a,AI;C	72a,AN;C	116a,n;aa:I	s,l,c;U$8,c,c;D	c,c;Y(J)(c),c;D	F,AI;Y(J)(AI),AI;AH	AI,c,AI;D	K,c;k	AI,(J)(c);I$1,s,s;AB$7,s,s;Q$1,n;j	a8;W	AP,ab;C	z,(J)(r);C	P,(J)(w);ab:C	s,(J)(g);C	l,80(E);I	T,AE,F;I	T,AN,P;U	T,G,X;Q	T,G;An	a6;A	X,G;A	F,K;A	P,F;A	192a,P;A	184a,X;R	a0

TEXT ·Fn22765(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),P;C	80(E),S;C	S,84a;U$16,S,X;C	X,80(E);I$108,H,X;D	X,X;A	X,112a;C(P)(X),T;U$4,S,Z;D	Z,Z;A	Z,104a;C	T,(P)(Z);I$128,H,T;A$1073741824,g;Q	g,G;Am	a0
C	H,l0+8(FP)
C	T,88a;R	a4;a0:W	G,a1;I$32,H,J;U$4,S,L;A	F,H;A	G,F;A	T,G;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn22758(SB)
A	m+0(FP),P
C	40(P),S;N	S,a2;A	32(P),H;A	P,E;C	84a,S;A	112a,X;A	104a,Z;A	H,P;a1:C(P)(Z),H;C	H,(P)(X);C	S,80(E);A$1,E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:
C	l0+8(FP),H
C	84a,S;C	88a,T;A	X,F;A	P,K;A	Z,G;a4:C	F,96a;C	K,100a;C	G,92a;I$32,H,J;U$4,S,L;A	F,H;A$1073741824,F;A	T,G;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn22758(SB)
A	m+0(FP),E
C	40(E),P;N	P,a2;C	100a,P;A$1073741824,S;I	S,P,P;C	96a,X;I	S,X,X;C	92a,T;U	S,T,Z;Q	S,T;An	a3;A	32(E),g
C	l0+8(FP),H
C	84a,S;C	88a,T;A	Z,G;A	P,K;A	X,F;A	g,P;A	112a,X;A	104a,Z;R	a0

TEXT ·Fn22877(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),H;C	H,64a;U$112,H,H;C	H,80(E);A E,8a;O ·gcasmFwdFn22857(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a5;W	E,a0;A	H,E;C	64a,G;A	f,H;R	a7;a0:A	32(H),K;C	64a,F;U$108,F,F;D	F,F
C	l1+12(FP),G
C	G,(K)(F);A	H,E;A E,8a;O ·gcasmFwdFn22857(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a5;W	E,a1;A	H,E;C	64a,G;A	f,H;R	a7;a1:A	32(H),G;C	64a,J;U$84,J,L;D	L,L;Ac	f,(G)(L);U$88,J,L;D	L,L;A	L,80a;C	f,(G)(L);U$96,J,L;D	L,L;A$4294967296000000070,P;A	P,(G)(L);U$104,J,L;D	L,L;C	f,(G)(L);U$100,J,L;D	L,L;A	L,72a;U$80,J,P;C	P,(G)(L);U$104,J,G;C	G,68a;A	H,E;A	G,H
C	l0+8(FP),K
C	l1+12(FP),F
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn22862(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),K;A	72a,F;C(K)(F),G;N	G,a2;C	64a,G;R	a3;a2:A	80a,J;C(K)(J),J;I	J,G,G;D	G,G;k	f,(K)(G);C	64a,G;U$92,G,J;D	J,J;C(K)(J),J;W	J,a3;U$83,G,J;D	J,J;Y(K)(J),J;AU$2,J,a4;a3:C(K)(F),H;R	a7;a4:C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn22875(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:C	64a,G;A	E,H;A	K,E;a7:C	G,80(E);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn23067(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),L;D	H,P;Y(L)(P),S;Q$3,S;Am	a0;A	P,96a;A E,8a;C H,16a;O ·gcasmFwdFn23068(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;N	E,a3;A	32(K),L;A	96a,P;Y(L)(P),S;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
a0:Ag$255,S;j	a1;I$20,H,P;D	P,P;C(L)(P),P;I$8,P,P;D	P,P;C(L)(P),P;W	P,a4;I$64,H,S;D	S,S;C(L)(S),S;R	a7;a1:A$4,E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:
C E,r0+24(FP)
d(c)
a4:I$1,H,P;D	P,P;Y(L)(P),S;A$223,X;AB	X,S,S;k	S,(L)(P);a5:AU$0,S,a6;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn23065(SB);C 40a,E
A	m+0(FP),L
C	40(L),L;N	L,a2;R	a3;a6:A$8,E
C E,r0+24(FP)
d(c)
a7:Q	P,H;AA	a8;W	S,a9;I$64,P,X;D	X,X;C(L)(X),X;Q	S,X;AA	a9;a8:I$24,P,P;D	P,P;C(L)(P),P;N	P,a7;R	a4;a9:A	S,K;A	H,F;A	P,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn22964(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),L
C	l0+8(FP),H
I$1,H,P;D	P,P;Y(L)(P),S
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
R	a5

TEXT ·Fn23098(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;U$32,G,J;A	32(E),L;C	J,80(E);N	H,a0;A$7,H;R	a6;a0:I$97,H,P;D	P,P;Y(L)(P),P;Q$109,P;AA	a1;C	J,68a;U$110,P,S;Q$7,S;At	a3;Q$118,P;AA	a1;Q$186,P;j	a3;a1:I$87,H,K;D	K,K;Y(L)(K),K;W	K,a2;A$7,H;R	a6;a2:I$72,H,K;D	K,K;C(L)(K),K;I$64,H,H;D	H,H;C(L)(H),H;AB	H,K,H;R	a6;a3:
A	E,m+0(FP)
C	G,64a;U$16,G,J;D	J,J;A$9018971,P;C	P,(L)(J);U$16,G,F;A$21,H;A$8657264,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn22847(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),G;C	64a,J;U$24,J,L;D	L,L;A$9116851,P;C	P,(G)(L);U$28,J,J;D	J,J;A$190208,L;C	L,(G)(J);C	68a,F;D	F,J;A$8900726,L;C	L,(G)(J);A$21,H;A$9158234,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn22847(SB)
A	m+0(FP),G
C	40(G),J;W	J,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	G,E;C	64a,G;A$21,H;a6:C	G,80(E);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn23564(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;A	32(E),L;Q$65536,J;An	a0;U$32,G,G;C	G,80(E);W	H,a2
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
R	a4;a0:O Hp25(SB);a1:Af$0;R	a1;a2:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a3:A	G,H;a4:C	H,96a;I$36,H,G;D	G,G;C	K,(L)(G);I$4,H,G;D	G,G;C(L)(G),J;AO	F,J,P;C	P,(L)(G);AQ$12,J,ad;I$20,H,G;D	G,G;C(L)(G),J;W	J,ad;D	J,P;C(L)(P),P;Q$0,P;Ad	ad;A	G,112a;A$8,P;A	f,S;R	a6;a5:I$16,P,P;A	J,X;A	S,J;A	X,S;a6:I	J,P,J;D	J,J;C	80(E),X;C	96(E),T;U	T,X,T;C(L)(J),J;Q$65536,T;An	ak;U$32,X,X;C	X,80(E);W	J,ac;C	P,84a;C	S,72a;R	a8;a7:C	96a,H
C	l1+12(FP),K
C	l2+16(FP),F
C	84a,P;C	72a,S;A	G,L;A	112a,G;a8:C	J,92a;I$36,J,X;D	X,X;C	K,(L)(X);I$4,J,X;D	X,X;C(L)(X),T;AO	F,T,Z;C	Z,(L)(X);AQ$12,T,ab;I$20,J,X;D	X,X;C(L)(X),T;W	T,ab;D	T,Z;C(L)(Z),Z;Q$0,Z;Ad	ab;A	X,104a;A$8,Z;A	f,g;R	aa;a9:C	80a,S;I$16,S,Z
C	l1+12(FP),K
C	l2+16(FP),F
A	P,T;A	G,L;A	J,g;aa:C	Z,80a;C	g,68a;I	T,Z,G;D	G,G;C(L)(G),H;A E,8a;V(H,K),16a;C F,24a;O ·Fn23564(SB)
A	m+0(FP),E
A	32(E),G;C	68a,J;I$1,J,J;A	104a,L;C(G)(L),P;D	P,S;C(G)(S),S;Q	J,S;AR	a9
C	l1+12(FP),K
C	l2+16(FP),F
C	92a,J;A	G,L;ab:I$12,J,G;D	G,G;C(L)(G),H;A E,8a;V(H,K),16a;C F,24a;O ·Fn23564(SB)
A	m+0(FP),E
A	32(E),G;C	92a,J;I$16,J,J;D	J,J;C(G)(J),J;N	J,a7;C	96a,H
C	l1+12(FP),K
C	l2+16(FP),F
C	84a,P;C	72a,S;A	G,L;A	112a,G;ac:C	80(E),J;I$32,J,J;C	J,80(E);I$1,S,J;C(L)(G),S;D	S,X;C(L)(X),X;Q	J,X;AR	a5;ad:I$12,H,G;D	G,G;C	80(E),J;C	96(E),P;U	P,J,P;C(L)(G),G;Q$65536,P;An	am;U$32,J,J;C	J,80(E);W	G,aj;R	af;ae:C	96a,H
C	l1+12(FP),K
C	l2+16(FP),F
A	G,L;A	J,G;af:C	G,88a;I$36,G,J;D	J,J;C	K,(L)(J);I$4,G,J;D	J,J;C(L)(J),P;AO	F,P,S;C	S,(L)(J);AQ$12,P,ai;I$20,G,J;D	J,J;C(L)(J),P;W	P,ai;D	P,S;C(L)(S),S;Q$0,S;Ad	ai;A	J,112a;A$8,S;A	f,X;R	ah;ag:C	76a,T;I$16,T,S
C	l1+12(FP),K
C	l2+16(FP),F
A	G,L;A	J,X;ah:C	S,76a;C	X,100a;I	P,S,G;D	G,G;C(L)(G),H;A E,8a;V(H,K),16a;C F,24a;O ·Fn23564(SB)
A	m+0(FP),E
A	32(E),G;C	100a,J;I$1,J,J;A	112a,L;C(G)(L),P;D	P,S;C(G)(S),S;Q	J,S;AR	ag
C	l1+12(FP),K
C	l2+16(FP),F
A	G,L;C	88a,G;ai:I$12,G,G;D	G,G;C(L)(G),H;A E,8a;V(H,K),16a;C F,24a;O ·Fn23564(SB)
A	m+0(FP),E
A	32(E),G;C	88a,J;I$16,J,J;D	J,J;C(G)(J),J;N	J,ae;C	96a,H
C	l1+12(FP),K
C	l2+16(FP),F
A	G,L;aj:C	80(E),G;I$32,G,G;C	G,80(E);I$16,H,G;D	G,G;C(L)(G),G;N	G,a3;R	a2;ak:O Hp25(SB);al:Af$0;R	al;am:O Hp25(SB);an:Af$0;R	an

TEXT ·Fn23630(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),L;I$8,H,P;D	P,P;C(L)(P),S;W	S,a2
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	P,96a;D	H,X;C(L)(X),X;I$16,X,X;D	X,X;C(L)(X),X;I	K<<4,X,X;I$12,X,X;D	X,X;C(L)(X),X;D	X,X;C(L)(X),X;I$108,S,T;D	T,T;C(L)(T),Z;I$112,S,g;D	g,g;C(L)(g),g;I$1,X,J;Q	Z,g;Ad	a0;I$1,Z,X;C	X,(L)(T);I$104,S,S;D	S,S;C(L)(S),S;Ak$2,Z,X;I	X<<2,X,X;I	S,X,S;I$16,S,X;D	X,X;C	f,(L)(X);I$12,S,X;D	X,X;C	J,(L)(X);I$8,S,J;D	J,J;A$1,X;C	X,(L)(J);I$4,S,J;D	J,J;C	K,(L)(J);D	S,J;A$102,S;C	S,(L)(J);R	a1;a0:A	S,H;A	K,F;A$1,G;A$102,K;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn23055(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a3;A	32(E),L
C	l1+12(FP),K
C	l2+16(FP),F
A	96a,P;a1:C(L)(P),H;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn23498(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3
C	l1+12(FP),J
Q$1,J;AA	a2;A	32(E),J;A	96a,L;C(J)(L),H;A$1,K;A	f,F
C	l2+16(FP),G
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn23498(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;a2:
d(c)
a3:
d(c)

TEXT ·Fn23675(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;An	a0
A	E,m+0(FP)
U$32,K,K;A	32(E),F;C	K,80(E);A	f,K;R	a3;a0:O Hp25(SB);a1:Af$0;R	a1;a2:A	G,H;a3:I$4,H,G;D	G,G;C(F)(G),G;AU$17,G,a4;A$52,P;R	a6;a4:I$12,H,J;D	J,J;C(F)(J),J;W	J,a5;A$28,P;R	a6;a5:I$20,H,J;D	J,J;C(F)(J),J;Q$0,J;A$28,J;A$12,L;AF	NE,J,L,P;a6:C	H,84a;C	K,68a;AQ$11,G,a7;I$8,H,G;D	G,G;C(F)(G),G;W	G,a7;C	P,76a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;AB$1073741823,E,K;C	76a,F;I	K,F,K
A	m+0(FP),E
A	32(E),F;I$1,K,P;C	84a,H;C	68a,K;a7:I$7,P,G;I$12,H,J;D	J,J;AB$-8,G,G;C(F)(J),J;W	J,a8;C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;An	a9;C	G,64a;U$32,L,L;C	L,80(E);A	f,L;R	ac;a8:I$16,H,J;D	J,J;I	K,G,K;C(F)(J),G;N	G,a2;R	aa;a9:O Hp25(SB);R	ab;aa:C	80(E),H;I$32,H,H;C	H,80(E);A	K,E
C E,r0+16(FP)
d(c)
ab:R	ab;ac:I$4,J,P;D	P,P;C(F)(P),P;AU$17,P,ad;A$52,T;R	af;ad:I$12,J,S;D	S,S;C(F)(S),S;W	S,ae;A$28,T;R	af;ae:I$20,J,S;D	S,S;C(F)(S),S;Q$0,S;A$28,S;A$12,X;AF	NE,S,X,T;af:C	J,80a;C	L,60a;AQ$11,P,ag;I$8,J,P;D	P,P;C(F)(P),P;W	P,ag;C	T,72a;A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;AB$1073741823,E,K;C	72a,F;I	K,F,K
A	m+0(FP),E
A	32(E),F;I$1,K,T;C	84a,H;C	68a,K;C	64a,G;C	80a,J;C	60a,L;ag:I$7,T,P;I$12,J,S;D	S,S;AB$-8,P,P;C(F)(S),S;W	S,ah;C	P,56a;A	S,H;A E,8a;C H,16a;O ·Fn23675(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	56a,G;I	E,G,P;A	K,E;C	84a,H;C	68a,K;C	64a,G;C	80a,J;C	60a,L;ah:I$16,J,J;D	J,J;I	L,P,L;C(F)(J),J;N	J,ac;C	80(E),J;I$32,J,J;C	J,80(E);I	G,L,G;R	a8

TEXT ·Fn23749(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),J;C	96(E),L;U	L,J,L;Q$65536,L;An	a0
A	E,m+0(FP)
C	K,l1+12(FP)
A	32(E),L;U$32,J,J;C	J,80(E);D	H,J;Y(L)(J),J;Q$44,J;j	a4
C	F,l2+16(FP)
R	a3;a0:O Hp25(SB);a1:Af$0;R	a1;a2:
C	l1+12(FP),K
C	l2+16(FP),F
A	L,H;A	J,L;a3:C	H,80a;I$12,H,G;D	G,G;C(L)(G),H;A E,8a;V(H,K),16a;C F,24a;O ·Fn23749(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),J;C	80a,L;I$16,L,L;D	L,L;C(J)(L),L;D	L,P;Y(J)(P),P;Q$44,P;AA	a2
C	l1+12(FP),K
C	l2+16(FP),F
A	L,H;A	J,L;a4:I$12,F,J;D	J,J;C(L)(J),P;Q$0,P;Ad	a6;A	J,96a;C	H,76a;I$24,F,P;D	P,P;C(L)(P),P;A	f,F;R	a8;a5:
d(c)
a6:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a7:I$48,P,P;A	S,F;a8:I$10,P,S;D	S,S;Y(L)(S),X;AQ$2,X,aa;C	P,84a;A	S,88a;C	F,72a;D	P,J;C(L)(J),J;A	H,F;A	K,G;A	f,H;A	J,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn23652(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	32(J),L;W	E,a9;A	J,E;C	76a,H
C	l1+12(FP),K
C	72a,F;A	96a,J;C	84a,P;R	aa;a9:A	88a,P;AG(L)(P),S;AO$4,S,S;Ac	S,(L)(P);A	J,E;C	76a,H
C	l1+12(FP),K
C	72a,F;A	96a,J;C	84a,P;aa:I$1,F,S;C(L)(J),X;Q	S,X;AR	a7;R	a6

TEXT ·Fn23840(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	aa;a0:
A	E,m+0(FP)
A	32(E),G;U$32,F,F;C	F,80(E);I$8,H,F;D	F,F;C(G)(F),F;I$16,F,J;D	J,J;Ac(G)(J),J;AU$31,J,a1;I$8,F,F;D	F,F;C(G)(F),F;R	a2;a1:
C	H,l0+8(FP)
A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn23012(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a5
C	l0+8(FP),H
A	E,F
A	m+0(FP),E
a2:W	F,a4;C	F,68a;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn23791(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),F;C	68a,G;I$32,G,G;D	G,G;C(F)(G),H;W	H,a4;A	·_consts+1232(SB),G;C(F)(G),G;W	G,a3;A	·_consts+1248(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a9;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	a8;C	H,64a;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),F;A	·_consts+1256(SB),G;C(F)(G),J;U	E,J,J;C	J,(F)(G);A	·_consts+1264(SB),G;C(F)(G),J;U$1,J,J;C	J,(F)(G);A	K,E;C	64a,H;a3:A	·_consts+1240(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a6;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a5;A	K,E;a4:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a5:
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn23933(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$8,H,J;D	J,J;C(G)(J),J;I$16,J,L;D	L,L;Ac(G)(L),L;AU$31,L,a0;I$8,J,J;D	J,J;C(G)(J),J;R	a1;a0:A$128,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn23012(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),G
C	l0+8(FP),H
C	l2+16(FP),F
A	E,J
A	m+0(FP),E
a1:W	J,a5;I$4,J,L;D	L,L;C(G)(L),P;N	P,a2;I$24,J,P;D	P,P;A$1,S;k	S,(G)(P);I$8,J,P;D	P,P;A$100,S;A	S,(G)(P);I$25,J,P;D	P,P;A$23296,S;Ac	S,(G)(P);I$16,J,P;D	P,P;A$1,S;A	S,(G)(P);I$26,J,P;C	P,(G)(L);R	a4;a2:I$16,J,L;D	L,L;A(G)(L),S;v$2,S;Am	a4;I$8,J,X;D	X,X;A(G)(X),X;v	S,X;At	a3;I$1,S,X;A	X,(G)(L);I	P,S,L;D	L,L;A$44,P;k	P,(G)(L);R	a4;a3:C	J,68a;A	J,H;A$44,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn23405(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A	32(E),G
C	l0+8(FP),H
C	l2+16(FP),F
C	68a,J;a4:D	J,L;C	H,(G)(L);D	F,F;C(G)(F),K;A	J,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn23918(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6;a5:
d(c)
a6:
d(c)

TEXT ·Fn23991(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$16,K,G;D	G,G;AG(F)(G),F;A$1,J;Ak	F,J,F;A$281474976776193,J;TST	J,F;j	a0;A	f,H;R	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,64a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn22979(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),F;A	64a,G;AG(F)(G),G;AQ$1,G,a1
C	l1+12(FP),H
R	a2;a1:
C	l1+12(FP),H
I$18,H,J;D	J,J;Y(F)(J),J;Q$1,J;AA	a7;a2:AU$4,G,a3;I$12,H,K;D	K,K;C(F)(K),K;AU$10,G,a8;D	H,H;C(F)(H),H;I	K,H,K;R	a8;a3:AU$0,G,a4;A	f,H;R	aa;a4:C	E,60a;A	K,E;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn22983(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:A	32(F),F;A	E,K;C	60a,E;R	a8;a7:I$12,H,H;D	H,H;C(F)(H),H;A	H,K;a8:Q$17,K;Aj	a9;A	f,H;R	aa;a9:D	E,H;A(F)(H),H
C	l0+8(FP),K
I$4,K,K;D	K,K;C(F)(K),K;I$56,K,G;D	G,G;A(F)(G),G;I$8,E,J;D	J,J;A(F)(J),J;I$64,K,K;D	K,K;A(F)(K),K;AH	H,G,H;AH	J,K,K;AO	K,H,H;v$0,H;AT	EQ,H;aa:A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn24098(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;An	a2;A	32(E),F;U$32,K,K;C	K,80(E);D	H,K;C(F)(K),K;Q$4,K;AA	a0;Q$9,K;j	a1;a0:I$32,H,H;D	H,H;C(F)(H),H;I$8,H,K;D	K,K;C(F)(K),G;Q$0,G;Ad	a4;I$12,H,H;A	f,G;R	ah;a1:I$36,H,K;D	K,K;C(F)(K),G;Q$0,G;Ad	a4
A	E,m+0(FP)
A	K,64a;I$40,H,G;A	f,H;R	a6;a2:O Hp25(SB);a3:Af$0;R	a3;a4:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a5:I$4,G,G;A	J,H;a6:D	G,J;C	80(E),L;C	96(E),P;U	P,L,P;C(F)(J),J;Q$65536,P;An	ac;U$32,L,L;C	L,80(E);D	J,L;C(F)(L),L;Q$4,L;AA	a7;Q$9,L;j	a8;a7:I$32,J,J;D	J,J;C(F)(J),J;I$8,J,L;D	L,L;C(F)(L),P;Q$0,P;Ad	ab;I$12,J,J;A	f,P;R	af;a8:I$36,J,L;D	L,L;C(F)(L),P;Q$0,P;Ad	ab;C	G,52a;A	L,56a;C	H,44a;I$40,J,J;A	f,P;R	aa;a9:C	48a,L;I$4,L,J;A	F,P;A	K,F;aa:C	J,48a;C	P,40a;D	J,K;C(F)(K),H;A E,8a;C H,16a;O ·Fn24098(SB)
A	m+0(FP),E
A	32(E),K;C	40a,F;I$1,F,F;A	56a,G;C(K)(G),J;Q	F,J;AR	a9;C	44a,H;C	52a,G;A	K,F;A	64a,K;ab:C	80(E),J;I$32,J,J;C	J,80(E);I$1,H,J;C(F)(K),L;Q	J,L;AR	a5;R	a4;ac:O Hp25(SB);ad:Af$0;R	ad;ae:I$4,J,J;af:D	J,S;C(F)(S),S;I$8,S,S;D	S,S;C	f,(F)(S);I$1,P,P;C(F)(L),S;Q	P,S;AR	ae;R	ab;ag:I$4,H,H;ah:D	H,J;C(F)(J),J;I$8,J,J;D	J,J;C	f,(F)(J);I$1,G,G;C(F)(K),J;Q	G,J;AR	ag;R	a4

TEXT ·Fn24289(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
A	32(E),K;U$32,L,F;C	F,80(E);D	J,F;A	F,80a;C	f,(K)(F);A E,8a;C H,16a;O ·gcasmFwdFn24282(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),J;N	E,a1
C	l0+8(FP),H
I$16,H,F;D	F,F;C(J)(F),F;I$20,H,H;D	H,H;C(J)(H),H;Q	F,H;A$27,H;A$81,F;AF	HI,H,F,H;R	a7;a1:I$4,E,L;D	L,L;C(J)(L),L;I$12,E,P;D	P,P;C(J)(P),S;A	80a,X;C	f,(J)(X);Q	L,S;j	a2;A$81,E;R	a6;a2:U	S,L,J;AC	56(K),(L,T)
C	l2+16(FP),Z
C	l1+12(FP),g
Q	J,g;AF	HI,J,g,l;Q$0,g;AF	NE,l,J,F;v	T,Z;AK	a9;I	Z<<4,L,J;AC(J),(J,n);A	Ty8(SB),H;v	H,J;j	a8;A	P,72a;A(n),J;I	E,S,L;I$16,L,L;A	K,E
C	l3+20(FP),H
A	L,K
C	l4+24(FP),G
O(J)
A	m+0(FP),J
C	40(J),L;W	L,a4;a3:A	f,E
C E,r0+32(FP)
d(c)
a4:W	E,a5;A	J,K;R	a6;a5:A	32(J),H;A	72a,K;C(H)(K),F;A	80a,G;C(H)(G),G;I	G,F,F;C	F,(H)(K);A	J,K;A	f,E;a6:A	E,H;a7:C	80(K),F;I$32,F,F;C	F,80(K);A	H,E
C E,r0+32(FP)
d(c)
a8:A	J,E;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn24391(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a1
A	E,m+0(FP)
A	32(E),G;U$32,F,F;C	F,80(E);I$17,H,F;D	F,F;Y(G)(F),F;AQ$0,F,a0;I$8,H,F;D	F,F;C(G)(F),F;I$88,F,J;D	J,J;C(G)(J),L;W	L,a7
C	K,l1+12(FP)
A	J,48a;I$40,F,F;A	f,H;R	a9;a0:I$4,H,F;D	F,F;C(G)(F),H;D	H,F;C(G)(F),F;I$28,F,F;D	F,F;C(G)(F),F;AC	56(E),(G,J);v	J,F;AK	a6;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	a5;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a4;R	a3;a1:O Hp25(SB);a2:Af$0;R	a2;a3:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	E,F;A	f,E;R	a3;a8:I$28,F,F;A	P,H;a9:U$4,F,P;D	P,P;C(G)(P),P;W	P,aa;D	F,S;C(G)(S),S;N	S,aa;D	P,L;C(G)(L),L;I$28,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,S);v	S,G;AK	ad;I	G<<4,L,G;AC(G),(G,n);A	Ty0(SB),L;v	L,G;j	ac;C	F,44a;C	H,40a;A(n),F;A	P,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a4;N	E,ab;A	32(F),G;A	48a,J;C(G)(J),L;A	F,E;C	40a,H
C	l1+12(FP),K
C	44a,F;aa:I$1,H,P;Q	P,L;AS	a8;R	a7;ab:A$1,E;R	a3;ac:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);Af$0

TEXT ·Fn24634(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,80a;U$32,J,J;C	J,84a;C	J,80(E);I$8,H,J;D	J,J;A	J,96a;C(G)(J),J;I$4,J,L;D	L,L;D	J,J;A	J,88a;C(G)(L),P;C	P,76a;C	K,(G)(L);C(G)(J),H;A	f,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·Fn25508(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,ce;A	32(G),J;W	E,b6;I$905,E,L;Q$382,L;AR	aj;Q$371,L;AR	a8;Q$4,L;AR	a4;Q$1,L;AR	a1;AD$905,E;j	a0;A$8933204,H;R	b5;a0:AD$904,E;j	b4;A$9049275,H;R	b5;a1:AD$903,E;j	a2;A$8849130,H;R	b5;a2:AD$902,E;j	a3;A$9060292,H;R	b5;a3:AD$901,E;j	b4;A$8402354,H;R	b5;a4:Q$368,L;AR	a5;Q$367,L;Ad	b4;AD$537,E;j	b4;A$8595096,H;R	b5;a5:AD$536,E;j	a6;A$8932834,H;R	b5;a6:AD$535,E;j	a7;A$8799831,H;R	b5;a7:AD$534,E;j	b4;A$8647445,H;R	b5;a8:Q$376,L;AR	ad;Q$373,L;AR	aa;AD$533,E;j	a9;A$9045665,H;R	b5;a9:AD$532,E;j	b4;A$8941492,H;R	b5;aa:AD$531,E;j	ab;A$9026714,H;R	b5;ab:AD$530,E;j	ac;A$8846342,H;R	b5;ac:AD$529,E;j	b4;A$8782736,H;R	b5;ad:Q$379,L;AR	ag;AD$528,E;j	ae;A$8671278,H;R	b5;ae:AD$527,E;j	af;A$9215392,H;R	b5;af:AD$526,E;j	b4;A$8735527,H;R	b5;ag:AD$525,E;j	ah;A$8720935,H;R	b5;ah:AD$524,E;j	ai;A$8646998,H;R	b5;ai:AD$523,E;j	b4;A$8646745,H;R	b5;aj:Q$393,L;AR	at;Q$387,L;AR	an;Q$384,L;AR	al;AD$522,E;j	ak;A$9018200,H;R	b5;ak:AD$521,E;j	b4;A$8647198,H;R	b5;al:AD$520,E;AA	b4;AD$519,E;j	am;A$8892496,H;R	b5;am:AD$518,E;j	b4;A$8809508,H;R	b5;an:Q$390,L;AR	aq;AD$517,E;j	ao;A$8484807,H;R	b5;ao:AD$516,E;j	ap;A$9024240,H;R	b5;ap:AD$515,E;j	b4;A$9049827,H;R	b5;aq:AD$514,E;j	ar;A$8892233,H;R	b5;ar:AD$513,E;j	as;A$9018330,H;R	b5;as:AD$512,E;j	b4;A$8782116,H;R	b5;at:Q$398,L;AR	ay;Q$395,L;AR	av;AD$511,E;j	au;A$8846373,H;R	b5;au:AD$510,E;j	b4;A$9018546,H;R	b5;av:AD$509,E;j	aw;A$8954436,H;R	b5;aw:AD$508,E;j	ax;A$9049804,H;R	b5;ax:AD$507,E;j	b4;A$9285035,H;R	b5;ay:Q$401,L;AR	b1;AD$506,E;j	az;A$8541680,H;R	b5;az:AD$505,E;j	b0;A$8647063,H;R	b5;b0:AD$504,E;j	b4;A$8809529,H;R	b5;b1:AD$503,E;j	b2;A$8742246,H;R	b5;b2:AD$502,E;j	b3;A$8994827,H;R	b5;b3:AD$501,E;j	b4;A$8487519,H;R	b5;b4:A$8984268,H;b5:C	80a,L;U$12,L,P;D	P,P;C	E,(J)(P);U$16,L,P;D	P,P;C	H,(J)(P);U$16,L,F;A	G,E
C	l1+12(FP),H
A$9534977,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;N	J,ce;A	32(G),H;A$16,E;R	cg;b6:A	88a,K;C(J)(K),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn25499(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ce;A	32(K),G;N	E,b7;A	G,H;A	f,E;A	K,G;R	cg;b7:I$905,E,J;Q$382,J;AR	br;Q$371,J;AR	bg;Q$4,J;AR	bc;Q$1,J;AR	b9;AD$905,E;j	b8;A$8933204,H;R	cd;b8:AD$904,E;j	cc;A$9049275,H;R	cd;b9:AD$903,E;j	ba;A$8849130,H;R	cd;ba:AD$902,E;j	bb;A$9060292,H;R	cd;bb:AD$901,E;j	cc;A$8402354,H;R	cd;bc:Q$368,J;AR	bd;Q$367,J;Ad	cc;AD$537,E;j	cc;A$8595096,H;R	cd;bd:AD$536,E;j	be;A$8932834,H;R	cd;be:AD$535,E;j	bf;A$8799831,H;R	cd;bf:AD$534,E;j	cc;A$8647445,H;R	cd;bg:Q$376,J;AR	bl;Q$373,J;AR	bi;AD$533,E;j	bh;A$9045665,H;R	cd;bh:AD$532,E;j	cc;A$8941492,H;R	cd;bi:AD$531,E;j	bj;A$9026714,H;R	cd;bj:AD$530,E;j	bk;A$8846342,H;R	cd;bk:AD$529,E;j	cc;A$8782736,H;R	cd;bl:Q$379,J;AR	bo;AD$528,E;j	bm;A$8671278,H;R	cd;bm:AD$527,E;j	bn;A$9215392,H;R	cd;bn:AD$526,E;j	cc;A$8735527,H;R	cd;bo:AD$525,E;j	bp;A$8720935,H;R	cd;bp:AD$524,E;j	bq;A$8646998,H;R	cd;bq:AD$523,E;j	cc;A$8646745,H;R	cd;br:Q$393,J;AR	c1;Q$387,J;AR	bv;Q$384,J;AR	bt;AD$522,E;j	bs;A$9018200,H;R	cd;bs:AD$521,E;j	cc;A$8647198,H;R	cd;bt:AD$520,E;AA	cc;AD$519,E;j	bu;A$8892496,H;R	cd;bu:AD$518,E;j	cc;A$8809508,H;R	cd;bv:Q$390,J;AR	by;AD$517,E;j	bw;A$8484807,H;R	cd;bw:AD$516,E;j	bx;A$9024240,H;R	cd;bx:AD$515,E;j	cc;A$9049827,H;R	cd;by:AD$514,E;j	bz;A$8892233,H;R	cd;bz:AD$513,E;j	c0;A$9018330,H;R	cd;c0:AD$512,E;j	cc;A$8782116,H;R	cd;c1:Q$398,J;AR	c6;Q$395,J;AR	c3;AD$511,E;j	c2;A$8846373,H;R	cd;c2:AD$510,E;j	cc;A$9018546,H;R	cd;c3:AD$509,E;j	c4;A$8954436,H;R	cd;c4:AD$508,E;j	c5;A$9049804,H;R	cd;c5:AD$507,E;j	cc;A$9285035,H;R	cd;c6:Q$401,J;AR	c9;AD$506,E;j	c7;A$8541680,H;R	cd;c7:AD$505,E;j	c8;A$8647063,H;R	cd;c8:AD$504,E;j	cc;A$8809529,H;R	cd;c9:AD$503,E;j	ca;A$8742246,H;R	cd;ca:AD$502,E;j	cb;A$8994827,H;R	cd;cb:AD$501,E;j	cc;A$8487519,H;R	cd;cc:A$8984268,H;cd:C	80a,J;U$28,J,J;D	J,J;C	E,(G)(J);C	84a,F;D	F,J;C	H,(G)(J);A	K,E
C	l1+12(FP),H
A$9535125,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;W	J,cf;ce:A	f,E
C E,r0+16(FP)
d(c)
cf:A	32(G),H;A$55,E;cg:A	96a,K;C(H)(K),K;I$4,K,K;D	K,K;C	76a,F;C	F,(H)(K);C	80a,H;C	H,80(G)
C E,r0+16(FP)
d(c)

TEXT ·Fn24755(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;U$16,J,F;C	F,80(E);I$24,H,L;D	L,L;C(G)(L),L;I$16,H,P;Q	L,K;AK	a0;D	P,L;C(G)(L),L;I	K<<2,L,L;D	L,L;C(G)(L),L;R	a1;a0:A	f,L;a1:W	L,a2;D	L,S;C(G)(S),S;A$1059136595,X;AD	X,S;AA	a8;a2:
A	E,m+0(FP)
C	J,64a;I$144,H,L;D	L,L;C(G)(L),H;W	H,a5;I$1075,H,L;D	L,L;Y(G)(L),L;AU$6,L,a5;C	P,68a;I$2064,H,L;D	L,L;C(G)(L),L;W	L,a3;I$4,L,L;D	L,L;C(G)(L),L;Q$0,L;Ad	a5;A	·_consts+1272(SB),L;C(G)(L),L;Q$0,L;AR	a4;R	a5;a3:A	·_consts+1272(SB),L;C(G)(L),L;Q$0,L;Ad	a5;a4:
C	K,l1+12(FP)
D	F,J;C	K,(G)(J);A$8443834,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24494(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6
C	l1+12(FP),K
C	68a,P;a5:A	P,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn25177(SB)
A	m+0(FP),F
C	40(F),G;W	G,a7;a6:A	f,E
C E,r0+16(FP)
d(c)
a7:A	F,E;C	64a,J;A	f,L;a8:C	J,80(E);A	L,E
C E,r0+16(FP)
d(c)

TEXT ·Fn24799(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;Q	H,K;AA	a9;W	H,a8;W	K,a7;A	32(E),F;I$20,H,G;D	G,G;AG(F)(G),G;I$20,K,J;D	J,J;AG(F)(J),J;Q	G,J;j	a6;I$22,H,G;D	G,G;Y(F)(G),G;AB$1,G,J;I$22,K,L;D	L,L;Y(F)(L),L;AB$1,L,P;Q	J,P;j	a5;A	G,J;AH	L,J,J;Ag$6,J;j	a4
C	H,l0+8(FP)
C	K,l1+12(FP)
I$4,K,J;D	J,J;I$4,H,L;D	L,L;C(F)(J),J;C(F)(L),L;AQ$0,G,a2;W	L,a0;N	J,a1;a0:AO	J,L,G;Q$0,G;AT	EQ,G;R	al;a1:D	L,G;Y(F)(G),G;W	G,ak;I$1,L,L;R	an;a2:
A	E,m+0(FP)
A	L,H;A	J,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a3
A	m+0(FP),H
A	32(H),F;R	ab;a3:A	f,E;R	aa;a4:A	f,E;R	aa;a5:A	f,E;R	aa;a6:A	f,E;R	aa;a7:A	f,E;R	aa;a8:A	f,E;R	aa;a9:A$1,E
C E,r0+16(FP)
d(c)
aa:
C E,r0+16(FP)
d(c)
ab:
C	l0+8(FP),H
I$16,H,K;D	K,K;C(F)(K),K
C	l1+12(FP),G
I$16,G,J;D	J,J;C(F)(J),J;Q	K,J;j	ae;N	K,ad;I$8,H,H;D	H,H;I$8,G,K;D	K,K;C(F)(K),K;C(F)(H),H;W	H,ac;W	K,ac;D	H,G;Y(F)(G),G;W	G,ag;I$1,H,H;R	ai;ac:AO	H,K,H;Q$0,H;AT	EQ,H;R	af;ad:A$1,E
C E,r0+16(FP)
d(c)
ae:A	f,E;R	aa;af:Q$0,H;AT	NE,E;R	aa;ag:D	K,K;Y(F)(K),K;Q$0,K;AT	EQ,H;R	af;ah:I$1,H,H;ai:A	·_consts+1280(SB),J;I	G,J,G;D	G,G;Y(F)(G),G;D	K,L;Y(F)(L),L;I	L,J,J;D	J,J;Y(F)(J),J;Q	G,J;j	aj;D	H,G;Y(F)(G),G;I$1,K,K;N	G,ah;R	ag;aj:A	f,H;R	af;ak:D	J,J;Y(F)(J),J;Q$0,J;AT	EQ,G;al:N	G,ab;A	f,E;R	aa;am:I$1,L,L;an:A	·_consts+1280(SB),P;I	G,P,G;D	G,G;Y(F)(G),G;D	J,S;Y(F)(S),S;I	S,P,P;D	P,P;Y(F)(P),P;Q	G,P;j	ao;D	L,G;Y(F)(G),G;I$1,J,J;N	G,am;R	ak;ao:A	f,G;R	al

TEXT ·Fn24905(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;U$16,L,P;C	P,80(E);I$143,K,P;D	P,P;Y(J)(P),S;A	S,X;AQ$1,X,a8;I$16,H,X;D	X,X;C(J)(X),T;I$28,T,T;D	T,T;C(J)(T),T;W	T,a0;A$1,T;R	a1;a0:I$100,K,T;D	T,T;AG(J)(T),T;I$102,K,Z;D	Z,Z;AG(J)(Z),Z;AB	Z,T,T;AB$32,T,T;AJ$5,T,$27,T;a1:W	T,a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	L,64a;A	P,80a;A	X,72a;AB$16,S,J;AJ$4,J,$28,F;U$4,L,G;I$88,K,J;C	J,68a;A	H,K;A	J,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn24885(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a6;W	E,a2;C	64a,L;R	a9;a2:A	32(J),G;C	64a,L;U$4,L,P;D	P,P;C(G)(P),P;Q$1,P;j	a3
C	l1+12(FP),H
I$128,H,H;D	H,H;A$5,K;C	K,(G)(H);A	f,E;R	a9;a3:A	80a,P;Y(G)(P),P;AQ$3,P,a4
C	l1+12(FP),K
I$141,K,P;D	P,P;Y(G)(P),P;AQ$0,P,a5;a4:A	J,E;C	68a,H
C	l0+8(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn24889(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	F,J;C	64a,L;R	a9;a5:A	72a,L;C(G)(L),F;A	J,E
C	l0+8(FP),H
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24906(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a7;a6:A	f,E
C E,r0+16(FP)
d(c)
a7:A	G,J;C	64a,L;R	a9;a8:I$128,K,H;D	H,H;C	f,(J)(H);A	E,J;A	f,E;a9:C	L,80(J)
C E,r0+16(FP)
d(c)

TEXT ·Fn24949(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$2,H,F;D	F,F;Y(K)(F),F;A	·_consts+1288(SB),G;I	F,G,F;D	F,F;Y(K)(F),F;I$1,H,J;D	J,J;Y(K)(J),J;I	G,J,J;D	J,J;Y(K)(J),J;D	H,H;Y(K)(H),H;I	G,H,H;D	H,H;Y(K)(H),H;Q$102,H;j	a0;Q$116,J;j	a4;Q$112,F;j	a4;A$24603704,E
C E,r0+16(FP)
d(c)
a0:Q$115,H;j	a3;Q$99,J;j	a1;Q$112,F;AA	a2;a1:Q$109,J;j	a4;Q$98,F;j	a4;A$24604248,E
C E,r0+16(FP)
d(c)
a2:A$24604216,E
C E,r0+16(FP)
d(c)
a3:Q$119,H;j	a4;Q$115,J;j	a4;Q$115,F;j	a4;A$24604632,E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn24995(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;D	H,J;A	J,80a;C(G)(J),L;I$16,H,P;Q	P,L;AA	a0;A	·_consts+1296(SB),F;C(G)(F),F;AC	56(E),(G,S);v	S,F;AK	a9;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a8;C	P,68a;A(n),K;A	L,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),G;A	80a,J;C	68a,P;C	P,(G)(J)
C	l0+8(FP),H
A	P,L;a0:I$4,H,P;D	P,P;C(G)(P),S;I$24,H,X;Q	X,S;AA	a1;A	·_consts+1296(SB),F;C(G)(F),F;AC	56(E),(G,L);v	L,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a6;A	P,72a;C	X,64a;A(n),K;A	S,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),G;A	72a,J;C	64a,X;C	X,(G)(J);A	80a,J;C(G)(J),L
C	l0+8(FP),H
A	X,S;a1:I$8,H,J;D	J,J;A$8589934592,P;A	P,(G)(J);A	f,K;R	a4;a2:
d(c)
a3:I$4,L,L;A	J,K;a4:D	L,J;A$-1,P;C	P,(G)(J);I$1,K,J;I$12,H,X;D	X,X;C(G)(X),F;Q	J,F;AS	a3;W	F,a5;A	S,H;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);a5:
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Af$0

TEXT ·Fn25062(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;D	K,G;A	f,(F)(G);W	H,a1;D	H,J;Y(F)(J),J;W	J,a0;I$1,H,L;A$8796765,K;R	am;a0:A$8796765,K;R	ak;a1:A	f,K;a2:N	K,a3
A	E,m+0(FP)
A	G,80a;R	a5;a3:A$-1,H;A	H,(F)(G);A	f,E
C E,r0+16(FP)
d(c)
a4:I$1,E,H;A	F,E;a5:C	H,76a;A$44,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;D	E,J;Y(G)(J),J;Q$44,J;AA	a6;A	f,E;a6:C	E,72a;W	E,a7;C	76a,H;U	H,E,J;R	a8;a7:A	F,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	76a,H;A	K,F;A	E,J;C	72a,E;a8:W	J,ab;U$8,J,L;AD$6,L;AK	a9;A	f,H;R	aa;a9:A	·_consts+1304(SB),L;I	J<<2,L,J;D	J,J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	aj;I	G<<4,J,G;AC(G),(G,n);A	Ty4(SB),J;v	J,G;j	ai;A(n),K;A	F,E;O(K)
A	m+0(FP),K
C	40(K),F;N	F,af;A	32(K),G;A	K,F;A	E,H;C	72a,E;aa:W	H,ae;I$4,H,J;D	J,J;C(G)(J),J;W	J,ad;A	80a,J;A(G)(J),L;I$8,H,P;D	P,P;A(G)(P),P;AO	P,L,L;A	L,(G)(J);R	ac;ab:A	80a,J;ac:N	E,a4;R	ag;ad:A$1,H;R	ah;ae:A$1,H;R	ah;af:A	f,E
C E,r0+16(FP)
d(c)
ag:A(G)(J),H;v$0,H;A$43,H;AF	EQ,H,f,H;ah:A	H,E
C E,r0+16(FP)
d(c)
ai:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);aj:O	Tbnd(SB);ak:D	K,J;Y(F)(J),J;Q$0,J;AT	EQ,K;R	a2;al:I$1,L,L;A	P,K;am:A	·_consts+1280(SB),P;I	J,P,J;D	J,J;Y(F)(J),J;D	K,S;Y(F)(S),S;I	S,P,P;D	P,P;Y(F)(P),P;Q	J,P;j	an;D	L,J;Y(F)(J),J;I$1,K,P;N	J,al;A	P,K;R	ak;an:A	f,K;R	a2

TEXT ·Fn25096(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;C	80(E),P;C	P,100a;U$16,P,S;C	S,96a;C	S,80(E);D	J,X;A	X,112a;k	f,(L)(X);I$4,H,T;C	T,92a;R	a1;a0:A	L,E
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
C	96a,S;A	112a,X;C	92a,T;A	P,L;C	100a,P;a1:D	T,Z;C(L)(Z),g;N	g,a2;A	f,l;R	a5;a2:A	g,H;A	f,J;R	a4;a3:A	l,J;a4:I$12,g,l;D	l,l;C(L)(l),l;I$8,g,q;D	q,q;C(L)(q),q;I	J,l,l;U	q,l,l;D	g,g;C(L)(g),g;N	g,a3;A	H,g;a5:Q	l,G;At	a8;A	Z,104a;I$4,K,l;D	l,l;C(L)(l),H;W	g,a6;A	f,J;R	an;a6:A	f,J;a7:U	J,G,G;U$4,P,J;A	F,K;A	T,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn24304(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,ah;A	32(L),P;N	E,ad;C	100a,S;U$4,S,X;D	X,X;C(P)(X),X;N	X,a0;R	ab;a8:A$1,H;k	H,(L)(X);a9:A	f,H;aa:C	P,80(E);A	H,E
C E,r0+32(FP)
d(c)
ab:A	104a,G;C(P)(G),G;W	G,ac;A	f,E;R	al;ac:A	f,E;R	ai;ad:Q$81,E;j	ae;A	L,E;C	100a,P;R	a9;ae:Q$101,E;AS	af;A	·_consts+1312(SB),G;I	E<<2,G,G;D	G,G;C(P)(G),G;R	ag;af:A$8646096,G;ag:C	96a,F;D	F,J;C	G,(P)(J);A	L,E
C	l2+16(FP),H
A$8626711,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;N	J,ah;A	G,E;C	100a,P;A$15,H;R	aa;ah:A	f,E
C E,r0+32(FP)
d(c)
ai:
C	l3+20(FP),G
Q	E,G;AS	aj;A	L,E;A	112a,X;A	P,L;A	S,P;R	a8;aj:A	L,E
C	l2+16(FP),H
A$8723848,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;N	J,ah;A	G,E;C	100a,P;A$15,H;R	aa;ak:A	J,E;al:I$12,G,J;D	J,J;C(P)(J),J;I$8,G,X;D	X,X;C(P)(X),X;I	E,J,J;U	X,J,J;D	G,G;C(P)(G),G;N	G,ak;A	J,E;R	ai;am:A	l,J;an:I$12,g,l;D	l,l;C(L)(l),l;I$8,g,q;D	q,q;C(L)(q),q;I	J,l,l;U	q,l,l;D	g,g;C(L)(g),g;N	g,am;A	l,J;R	a7

TEXT ·Fn25097(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,76a;U$16,L,P;C	P,80(E);I$40,H,P;D	P,P;C(J)(P),P;W	P,a2
C	H,l0+8(FP)
C	K,l1+12(FP)
D	P,K;C(J)(K),H;C	H,84a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;Q$256,E;Am	a0
A	m+0(FP),E
C	l1+12(FP),H
A$8933897,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;N	J,a3;C	76a,K;A	G,J;A$11,E;R	a7;a0:I$1,E,F;C	F,80a
C	l0+8(FP),J
I$4,J,H;C	76a,J;U$4,J,G
A	m+0(FP),E
C	84a,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn24281(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a3;W	E,a1;C	76a,K;A$30,E;R	a7;a1:A	32(J),H;C	76a,K;U$4,K,F;D	F,F;C(H)(F),H;C	80a,F;Q	F,H;AA	a6;A$30,E;R	a7;a2:U$5,L,P;D	P,P;k	f,(J)(P);I$4,H,H;U$5,L,K;U$4,L,G;A$1,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn24281(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;W	L,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:W	E,a5;C	76a,K;A$30,E;R	a7;a5:A	32(J),H;C	76a,K;U$4,K,F;D	F,F;C(H)(F),H;Q$1,H;AA	a6;A$30,E;R	a7;a6:A	f,E;a7:C	K,80(J)
C E,r0+16(FP)
d(c)

TEXT ·Fn25199(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;W	H,a1;A	32(E),F;D	H,G;A	·_consts+1296(SB),J;C(F)(J),J;AC	56(E),(L,P);C(F)(G),F;v	P,J;AK	al;I	J<<4,L,G;AC(G),(G,n);A	Ty1(SB),J;v	J,G;j	ak
A	E,m+0(FP)
C	H,l0+8(FP)
A(n),K;A	F,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$4,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	aj;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	ai;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K
C	l0+8(FP),F
I$8,F,F;D	F,F;A	F,48a;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn25407(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	·_consts+1296(SB),G;C(F)(G),G;AC	56(E),(J,L);A	48a,P;C(F)(P),H;v	L,G;AK	ah;I	G<<4,J,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	ag;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$12,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	af;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	ae;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$16,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	ad;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	ac;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$20,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	ab;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	aa;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$24,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a9;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	a8;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$28,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a7;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	a6;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$32,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a5;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	a4;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	·_consts+1296(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a3;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),H;v	H,F;j	a2;A(n),K
C	l0+8(FP),H
O(K)
A	m+0(FP),K
C	40(K),K;W	K,a1;a0:
d(c)
a1:
d(c)
a2:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a3:O	Tbnd(SB);a4:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);aj:O	Tbnd(SB);ak:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);al:O	Tbnd(SB);Af$0

TEXT ·Fn25226(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),H
k(E),Ar;I$4,H,H;A E,8a;C H,16a;O ·gcasmFwdFn24796(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn24664(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F
C	l0+8(FP),G
I$8,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	ad;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	ac;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	48a,G;C	f,(F)(G)
C	l0+8(FP),G
I$12,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	ab;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	aa;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	48a,G;C	f,(F)(G)
C	l0+8(FP),G
I$16,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a9;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	a8;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	48a,G;C	f,(F)(G)
C	l0+8(FP),G
I$20,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a7;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	a6;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	48a,G;C	f,(F)(G)
C	l0+8(FP),G
I$24,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a5;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	a4;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),F;A	48a,G;C	f,(F)(G)
C	l0+8(FP),G
I$28,G,J;D	J,J;A	·_consts+1296(SB),L;C(F)(L),L;AC	56(E),(P,S);C(F)(J),H;v	S,L;AK	a3;I	L<<4,P,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	a2;A	J,48a;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a1;a0:
d(c)
a1:A	32(K),E
C	l0+8(FP),H
I$36,H,K;D	K,K;k	f,(E)(K);A	48a,K;A	f,(E)(K);I$37,H,H;D	H,H;Y(E)(H),K;AB$252,K,K;k	K,(E)(H)
d(c)
a2:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a3:O	Tbnd(SB);a4:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);Af$0

TEXT ·Fn25320(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	L,96a;A	32(E),P;U$16,L,S;C	S,80(E);D	J,S;C	f,(P)(S);I$8,H,S;D	S,S;A	S,112a;C(P)(S),X;I$36,X,T;D	T,T;I$108,X,Z;D	Z,Z;C(P)(T),g;C	g,92a;C	K,(P)(T);C(P)(Z),T;Q$1,T;j	a1
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	X,100a;U$1,L,S;D	S,S;A	S,104a;k	f,(P)(S);U$1,L,J;A	f,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn25319(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a2;A	32(L),P;A	104a,S;Y(P)(S),S;Q$0,S;A$81,X;AF	EQ,X,f,X;Q$0,E;AF	NE,E,X,X;N	E,a4;W	S,a4;A	L,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
C	l4+24(FP),J
C	96a,L;A	112a,S;C	100a,X;C	92a,g;a1:D	X,X;C(P)(X),X;I$80,X,X;D	X,X;C(P)(X),P;AC	56(E),(X,T);v	T,P;AK	a6;I	P<<4,X,P;AC(P),(P,n);A	Ty10(SB),X;v	X,P;j	a5;A(n),L;O(L)
A	m+0(FP),L
C	40(L),P;W	P,a3;a2:A	f,E
C E,r0+32(FP)
d(c)
a3:A	32(L),P;A	E,X;a4:A	112a,H;C(P)(H),H;I$36,H,H;D	H,H;C	92a,K;C	K,(P)(H);C	96a,H;C	H,80(L);A	X,E
C E,r0+32(FP)
d(c)
a5:A	P,E;A	X,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn25354(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;C	80(E),J;U$16,J,F;C	F,80(E);I$40,H,L;D	L,L;C(G)(L),P;W	P,a0;I$160,P,P;D	P,P;C(G)(P),P;N	P,a1;a0:I$20,H,P;D	P,P;C(G)(P),P;W	P,af;I$188,P,P;D	P,P;C(G)(P),P;W	P,af;a1:
A	E,m+0(FP)
C	J,64a;D	P,S;C(G)(S),S;A$922961,X;Q	X,S;AA	a2;D	F,J;C	P,(G)(J);A$9067878,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),J;N	J,ad;A	G,E;C	64a,J;R	af;a2:
C	H,l0+8(FP)
A	L,80a;C	P,76a;I$20,P,H;C	H,72a;A E,8a;C H,16a;O ·gcasmFwdFn37806(SB);C 24a,E
A	m+0(FP),E
A	32(E),K;C	76a,F;I$44,F,G;D	G,G;C	f,(K)(G);I$48,F,G;D	G,G;Y(K)(G),J;AB$254,J,J;k	J,(K)(G);C	72a,G;D	G,G;C(K)(G),G;Ag$15,G;j	a3;A	f,J;A	f,H;R	a8;a3:A	·_consts+1320(SB),J;C(K)(J),J;A$28255056,L;Q	L,J;AA	a4;C	G,68a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),K;C	76a,F;C	68a,G;a4:A	·_consts+1328(SB),J;C(K)(J),J;I$24,F,L;D	L,L;C(K)(L),L;AB$1073741823,L,P;Q	P,J;j	aa;AB$3,G,J;Q$1,J;j	a5;I$40,F,J;D	J,J;C(K)(J),P;N	P,a9;a5:AU$7,G,a6;A	·_consts+1336(SB),J;I$36,F,P;C	P,(K)(J);a6:I	L,L,J;AB	G<<29,J,J;BH$31,J,$1,J;I$32,F,L;D	L,L;C(K)(L),L;I$36,F,P;D	P,P;C(K)(P),P;D	L,S;C	P,(K)(S);AB$2147483647,J,J;A$28255128,S;Q	S,P;j	a7;Ag$15,G;A$28255056,H;R	a8;a7:U$4,P,P;D	P,P;C	L,(K)(P);Ag$15,G;A$28255056,H;a8:I$24,F,F;D	F,F;C	J,(K)(F);AA	aa;AU$7,G,aa;I$80,H,F;D	F,F;C	f,(K)(F);R	aa;a9:U$1,P,F;C	F,(K)(J);aa:A	80a,F;C(K)(F),F;N	F,ab;C	64a,J;R	af;ab:I$4,F,F;D	F,F;Y(K)(F),F;AQ$4,F,ac;C	64a,J;R	af;ac:
C	l0+8(FP),H
A$4,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn24449(SB)
A	m+0(FP),F
C	40(F),G;W	G,ae;ad:
d(c)
ae:A	F,E;C	64a,J;af:C	J,80(E)
d(c)

TEXT ·Fn25370(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),G;C	80(E),L;C	L,100a;U$16,L,P;C	P,80(E);D	J,J;C(G)(J),J;W	J,a0;AD$1,H;AA	a0;I$16,J,P;D	P,P;C(G)(P),P;W	P,a0;I$220,P,P;D	P,P;C(G)(P),P;Q	P,H;j	a0;A$1,H;R	a1;a0:A	f,H;a1:
A	E,m+0(FP)
C	J,108a;C	H,104a;I$16,J,F;D	F,F;C(G)(F),F;I	H<<2,F,J;I$208,J,J;D	J,J;A	J,112a;C(G)(J),G;C	G,96a;A	F,H;A$8746260,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a5;N	E,a2;A$-1,H;R	a7;a2:A	32(F),P;I$72,E,S;D	S,S;C(P)(S),S;A	112a,X;C	S,(P)(X);C	100a,P;U$4,P,L;A	F,E;C	108a,H;C	104a,K
C	l1+12(FP),F
C	l2+16(FP),G
A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn24341(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a5;A	32(P),J;A	112a,L;C	96a,S;C	S,(J)(L);W	E,a4;Q$81,E;j	a3;A	P,F;A$-6,H;R	a7;a3:A	P,F;A$-1,H;R	a7;a4:C	100a,L;U$4,L,L;D	L,L;A	L,112a;C(J)(L),G;A	P,E;C	108a,H;A$4,K
C	l1+12(FP),F
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn24485(SB)
A	m+0(FP),J
C	40(J),L;W	L,a6;a5:A	f,E
C E,r0+32(FP)
d(c)
a6:A	32(J),H;A	112a,K;C(H)(K),H;A	J,F;a7:C	100a,K;C	K,80(F);A	H,E
C E,r0+32(FP)
d(c)

TEXT ·Fn25429(SB),$112-20
M
A m+0(FP),E
A l0+8(FP),H
C	80(E),L;U$16,L,P;A	32(E),S;C	P,80(E);CBNZ	H,a0;A	f,H;R	a5;a0:AU$63,H,a1;A	·_consts+544(SB),H;A$28,K;C	K,(S)(H);A$-1,H;R	a5;a1:C	L,100a;Q$16,L;j	a2;A	f,P;R	a3;a2:D	P,X;U$8,L,T;D	T,T;Aw$1,H,Z;A$-9002011107970261188,g;UMULH	g,Z,Z;Aw$8,Z,Z;A$1000,g;MSUB	Z,H,g,l;BB	g,l,g;A	Z,(S)(X);A	g,(S)(T);a3:
A	E,m+0(FP)
A	f,H;A	f,K;A	f,F;A	f,G;A	P,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn14049(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;N	E,a4;A	L,E;C	100a,L;A	f,H;R	a5;a4:A	32(L),H;A	·_consts+544(SB),K;C(H)(K),H;AD$1,E;AT	NE,K;Q$27,H;AT	NE,H;AO	H,K,H;A	f,K;U	H,K,H;A	L,E;C	100a,L;a5:C	L,80(E);A	H,E
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn25494(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;D	K,L;C(J)(L),P;I$256,P,S;Q$16384,S;A$16384,X;AF	HS,X,S,F;Q	P,F;AS	a0;A	P,L;R	a4;a0:I$1284,H,S;D	S,S;C(J)(S),S;N	S,a1;I$1280,H,S;D	S,S;C(J)(S),S;N	S,a1;A	P,L;R	a5;a1:I$1352,H,P;D	P,P;AC	56(E),(X,T);C	S,S;C(J)(P),G;v	T,S;AK	aa;I	S<<4,X,J;AC(J),(J,n);A	Ty8(SB),P;v	P,J;j	a9
C	H,l0+8(FP)
A	L,80a;C	F,76a;A(n),J;O(J)
A	m+0(FP),J
C	40(J),L;N	L,a6;C	76a,L;Q	L,E;Ad	a2;A$-902,P;R	a8;a2:A	32(J),L;A	80a,P;C(L)(P),L;Q	L,E;Aj	a3;A$-902,P;R	a8;a3:
C	l0+8(FP),H
C	l1+12(FP),K
A	E,P;A	J,E;a4:AD$900,P;An	a8;a5:U	L,P,F;C	F,72a;I$332,H,H;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn25459(SB)
A	m+0(FP),J
C	40(J),L;W	L,a7;a6:A	f,E
C E,r0+16(FP)
d(c)
a7:A	32(J),H
C	l1+12(FP),K
I$12,K,K;D	K,K;C	72a,F;C	F,(H)(K);A	f,P;a8:A	P,E
C E,r0+16(FP)
d(c)
a9:A	J,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);Af$0

TEXT ·Fn25508(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;AU$0,K,a0;A	32(E),G;I$1460,H,J;D	J,J;C(G)(J),J;I$1464,H,L;D	L,L;C(G)(L),G;Q	J,G;At	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
I$1332,H,H;C	H,64a;A$96,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn25565(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a5;W	E,a7;A	32(F),G;I$85,E,J;D	J,J;A	f,(G)(J);I$80,E,J;D	J,J;A	f,(G)(J);I$72,E,J;D	J,J;A	f,(G)(J);I$64,E,J;D	J,J;A	f,(G)(J);I$56,E,J;D	J,J;A	f,(G)(J);I$10,E,J;D	J,J;Ac	f,(G)(J);I$9,E,J;D	J,J
C	l1+12(FP),L
k	L,(G)(J);I$8,E,J;D	J,J;A$6,P;k	P,(G)(J);D	E,J;A$8,P;A	P,(G)(J)
C	l2+16(FP),H
N	H,a1;I$12,E,J;D	J,J;A	f,(G)(J);R	a2;a1:D	H,J;A(G)(J),J;I$12,E,P;D	P,P;A	J,(G)(P);a2:C	E,68a
C	l0+8(FP),H
A	E,K;A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn25482(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a5;N	E,a4
C	l1+12(FP),E
AU$0,E,a3;A	32(F),H
C	l0+8(FP),K
I$1460,K,K;D	K,K;C(H)(K),F;I$1,F,F;C	F,(H)(K);a3:A	f,E
C E,r0+24(FP)
d(c)
a4:C	E,60a;A	F,E;C	64a,H;C	68a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn25566(SB)
A	m+0(FP),F
C	40(F),F;W	F,a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:C	60a,E
C E,r0+24(FP)
d(c)
a7:A$-901,E
C E,r0+24(FP)
d(c)
a8:A$-904,E
C E,r0+24(FP)
d(c)

TEXT ·Fn2551(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$16,J,F;C	F,80(E);A	·_consts+256(SB),L;C(G)(L),L;U$12,J,P;D	P,P;C	L,(G)(P);D	F,L;U$4,J,J;C	J,(G)(L);A$1,H;A$9242667,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;AD$1,E;AA	a2;A	32(G),F;C	68a,J;U$4,J,J;D	J,J;C(F)(J),J;D	J,J;C(F)(J),J;U$8,J,J;D	J,J;C(F)(J),H;C	80(G),J;C	J,64a;U$48,J,K;C	K,80(G);D	K,L;A	f,(F)(L);U$24,J,P;D	P,P;A	f,(F)(P);U$32,J,P;D	P,P;A	f,(F)(P);U$40,J,P;D	P,P;A	f,(F)(P);U$16,J,J;D	J,J;A$-1077936128,P;C	P,(F)(J);A$1069547520,J;C	J,(F)(L);A	G,E;AL$(1.0),F0;AL	·gcf32_42fe0000(SB),F1;A E,8a;V(H,K),16a;FSTPS(F0,F1),24a;O ·gcasmFwdFn2582(SB);C 32a,E
A	m+0(FP),F
C	40(F),G;W	G,a1;a0:
d(c)
a1:A	32(F),H;C	64a,K;C	K,80(F)
C	l1+12(FP),K
I$8,K,K;D	K,K;Q$1,E;A$3,E;A$2,G;AF	EQ,E,G,E;C	E,(H)(K);A	F,G;a2:C	68a,E;C	E,80(G)
d(c)

TEXT ·Fn2578(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),J;U$16,J,L;C	L,80(E);Q$0,F;Ad	a0
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l3+20(FP)
C	J,56a;C	L,68a;I$3088,H,P;R	a3;a0:A	f,H;a1:C	J,80(E);A	H,E
C E,r0+24(FP)
d(c)
a2:U$1,G,G;I$4,J,P;A	F,E
C	l1+12(FP),K
A	L,J;A	G,F;a3:C	F,60a;C	P,64a;U$12,J,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn2649(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,aa;W	E,a9;C	56a,G;U$8,G,H;A	F,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn2649(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,aa;W	E,a8;C	56a,G;U$4,G,H;A	F,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn2649(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,aa;W	E,a7
C	l3+20(FP),E
N	E,a4;A	32(F),G;R	a5;a4:A	F,E;C	68a,H
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn2649(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,aa;W	E,a6;A	32(F),G
C	l3+20(FP),E
a5:C	64a,J;D	J,L;A$1,P;C	P,(G)(L);C	56a,L;U$4,L,P;D	P,P;C(G)(P),P;U$3072,J,S;D	S,S;C	P,(G)(S);U$8,L,P;D	P,P;C(G)(P),P;U$2048,J,S;D	S,S;C	P,(G)(S);U$12,L,P;D	P,P;C(G)(P),P;U$1024,J,S;D	S,S;C	P,(G)(S);C	60a,G;Q$1,G;j	a2;A	F,E;A	L,J;R	a0;a6:A	F,E;C	56a,J;A$1,H;R	a1;a7:A	F,E;C	56a,J;A$1,H;R	a1;a8:A	F,E;C	56a,J;A$1,H;R	a1;a9:A	F,E;C	56a,J;A$1,H;R	a1;aa:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn25951(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;D	F,F;C	f,(G)(F);Q$1,H;At	a0;A$15,H;R	a5;a0:Q$3,K;At	a1;A$15,H;R	a5;a1:
A	E,m+0(FP)
A	F,88a;A$48,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;N	E,a2;A	f,E;R	a4;a2:C	E,76a;I$24,E,G;D	G,G;A	f,(F)(G);I$16,E,G;D	G,G;A	f,(F)(G);I$8,E,G;D	G,G;A	f,(F)(G);D	E,G;A	f,(F)(G);I$44,E,G;D	G,G;A$16704,J;C	J,(F)(G);I$40,E,G;D	G,G;A$16705,J;C	J,(F)(G);I$36,E,G;D	G,G;A$16706,J;C	J,(F)(G);I$32,E,G;D	G,G;A$16707,J;C	J,(F)(G);I$4,E,F;D	F,F;A	F,80a;A	K,E;A$984,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	80a,G;C	E,(F)(G);N	E,a3;A	K,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),F;A	f,E;R	a4;a3:A	F,96a;A	E,H;A$984,F;A	K,E;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);A	96a,F;C	76a,E;a4:A	88a,H;C	E,(F)(H);Q$0,E;A$26,H;AF	EQ,H,f,H;a5:A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn26040(SB),$16-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$348,H,K;D	K,K;C(E)(K),K;I$8,H,F;D	F,F;A(E)(F),F;I$64,K,G;D	G,G;A	F,(E)(G);I$24,H,F;D	F,F;A(E)(F),F;I$80,K,G;D	G,G;A	F,(E)(G);D	H,F;A(E)(F),F;I$56,K,G;D	G,G;A	F,(E)(G);I$16,H,F;D	F,F;A(E)(F),F;I$72,K,G;D	G,G;A	F,(E)(G);I$40,H,F;D	F,F;C(E)(F),F;I$96,K,G;D	G,G;C	F,(E)(G);I$44,H,F;D	F,F;C(E)(F),F;I$100,K,G;D	G,G;C	F,(E)(G);I$48,H,F;D	F,F;C(E)(F),F;I$104,K,G;D	G,G;C	F,(E)(G);I$52,H,F;D	F,F;C(E)(F),F;I$108,K,G;D	G,G;C	F,(E)(G);I$404,K,F;D	F,F;C	K,(E)(F);I$32,K,F;D	F,F;C(E)(F),F;I$448,K,G;D	G,G;C	F,(E)(G);I$36,K,F;D	F,F;C(E)(F),F;I$452,K,G;D	G,G;C	F,(E)(G);I$44,K,F;D	F,F;C(E)(F),F;I$456,K,G;D	G,G;C	F,(E)(G);I$48,K,F;D	F,F;C(E)(F),F;I$460,K,G;D	G,G;C	F,(E)(G);I$76,H,F;D	F,F;A(E)(F),F;I$132,K,G;D	G,G;A	F,(E)(G);I$68,H,F;D	F,F;A(E)(F),F;I$124,K,G;D	G,G;A	F,(E)(G);I$384,H,H;D	H,H;C(E)(H),H;I$440,K,K;D	K,K;C	H,(E)(K)
d(c)

TEXT ·Fn26095(SB),$48-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;U$16,G,J;A	32(E),L;C	J,80(E);W	H,a1;W	K,a0;I$4,H,J;D	J,J;C(L)(J),J;W	J,a4;I$24,H,P;D	P,P;C(L)(P),S;W	S,a4;I$20,J,J;D	J,J;C(L)(J),J;N	J,a6;R	a4;a0:A$8,K;R	a3;a1:A$8,H;a2:C	G,80(E);A	H,E
C E,r0+24(FP)
d(c)
a3:I$8,H,F;D	F,F;C	K,(L)(F);A	K,H;R	a2;a4:A$1,K;R	a3;a5:I$8,J,J;a6:D	J,X;C(L)(X),X;N	X,a7;I$4,J,T;D	T,T;C(L)(T),T;W	T,a8;a7:Q	X,K;j	a5;R	a9;a8:D	S,K;A$9314142,F;C	F,(L)(K);R	a4;a9:U$4,G,S;D	S,S;C	F,(L)(S);I$4,J,J;D	J,J;C(L)(J),J;AC	56(E),(S,X);C(L)(P),L;v	X,J;AK	ac;I	J<<4,S,J;AC(J),(J,n);A	Ty0(SB),P;v	P,J;j	ab
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,36a;A(n),G;A	L,H;A	F,K;O(G)
A	m+0(FP),F
C	40(F),G;N	G,aa;A	32(F),L
C	l0+8(FP),H
C	36a,G;A	E,K;A	F,E;R	a3;aa:A	f,E
C E,r0+24(FP)
d(c)
ab:A	J,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Af$0

TEXT ·Fn26146(SB),$16-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;AC	·_consts+1344(SB),(K,F);I	H,K,K;D	K,K;C(E)(K),K;I$36,K,K;D	K,K;C(E)(K),K;I$2,K,G;C	G,J;AB$31,J,J;A$4096,L;Aw	J,L,J;I	H,F,F;D	F,F;C	J,(E)(F);I$480,H,F;D	F,F;AB$31,K,K;A$-1,L;Ak	K,L,P;C	P,P;MVN	P,P;I$484,H,S;D	S,S;C(E)(S),S;I	P,S,S;C	S,S;C(E)(F),F;BC	K,S,S;R	a1;a0:A	X,L;a1:I$1,L,X;C	X,T;AB$31,T,T;Ak	T,J,T;Q	T,S;AR	a0;A	·_consts+1360(SB),J;I	H,J,J;D	J,J;C	X,(E)(J);Q$64,S;A$64,J;AF	GE,J,S,T;A$-1,Z;a2:I$1,Z,Z;C	Z,g;AB$31,g,g;A$1,l;Ak	g,l,g;Q	g,T;AR	a2;A	·_consts+1368(SB),T;I	H,T,T;D	T,T;C	Z,(E)(T);I	F,P,F;C	F,F;BC	K,F,K;Q$64,K;AF	GE,J,K,F;A$-1,J;a3:I$1,J,J;C	J,P;AB$31,P,P;Ak	P,l,P;Q	P,F;AR	a3;A	·_consts+1376(SB),F;I	H,F,F;D	F,F;C	J,(E)(F);A$-1,F;a4:I$1,F,F;SBFIZ$1,G,$31,J;AB$31,J,J;A$9437184,P;Aw	J,P,J;C	F,P;AB$31,P,P;Ak	P,J,J;Au	S,K,P;Q	P,J;An	a4;A	·_consts+1384(SB),K;I	H,K,H;D	H,H;Q	X,F;CSINC	GT,F,L,K;C	K,(E)(H)
d(c)

TEXT ·Fn26216(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A	f,F;R	a1;a0:C	f,(K)(G);I$44,F,F;a1:Q$132,F;AA	a2;I	H,F,G;A$13876,J;I	J,G,G;D	G,G;C(K)(G),J;W	J,a0;A	G,80a;C	F,76a;U$4,J,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	76a,F;A	80a,G;R	a0;a2:A	·_consts+1392(SB),F;I	H,F,F;D	F,F;C(K)(F),F;W	F,a3;U$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
a3:A	·_consts+1392(SB),F;I	H,F,F;D	F,F;C	f,(K)(F);A	·_consts+1400(SB),F;I	H,F,F;D	F,F;C(K)(F),F;W	F,a4;U$4,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
a4:A	·_consts+1400(SB),F;I	H,F,F;D	F,F;C	f,(K)(F);A	f,F;R	a6;a5:A	·_consts+1408(SB),J;I	G,J,G;D	G,G;A	f,(K)(G);I$44,F,F;a6:Q$132,F;AA	a8;C	F,72a;I	H,F,G;C	G,68a;A	·_consts+1408(SB),J;I	G,J,J;D	J,J;C(K)(J),J;W	J,a7;U$4,J,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	72a,F;C	68a,G;a7:A	·_consts+1416(SB),J;I	G,J,J;D	J,J;C(K)(J),J;W	J,a5;U$4,J,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	72a,F;C	68a,G;R	a5;a8:A$13996,F;I	F,H,G;AD	F,H;AA	ac;C	G,64a;A	·_consts+1424(SB),F;I	H,F,F;D	F,F;C(K)(F),F;W	F,a9;A	·_consts+1432(SB),F;I	H,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn26114(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	64a,G;a9:A	·_consts+1440(SB),F;I	H,F,F;D	F,F;C(K)(F),F;W	F,aa;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn26177(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	64a,G;aa:A	·_consts+1448(SB),F;I	H,F,F;D	F,F;C(K)(F),H;W	H,ab;A E,8a;C H,16a;O ·gcasmFwdFn26180(SB)
A	m+0(FP),E
C	64a,G;ab:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn26182(SB)
A	m+0(FP),E
C	64a,H;A	f,K;A$148,F;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);ac:
d(c)

TEXT ·Fn27125(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$28,H,J;D	J,J;AG(G)(J),J;I$24,H,L;D	L,L;AJ$8,J,$24,P;C(G)(L),L;Ak$2,F,S;A	K,X;A$-1,T;R	a1;a0:AJ$1,Z,$31,Z;U	T,F,g;I	g<<2,Z,Z;U$8,Z,J;U$4,S,S;I$2,K,K;A	l,T;a1:D	K,Z;AG(G)(Z),Z;AJ$6,Z,$10,Z;Au	Z,P,Z;D	Z,g;I$1,T,l;AJ$16,L,$16,q;I	g>>1,S,s;U$4,s,s;Q	s,q;Am	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	X,68a
C	F,l2+16(FP)
C	l,64a;I$8,H,H;U	s<<16,L,K;U	g>>1,J,G;U	S,G,G;I$4,G,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn27038(SB)
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),J
I$32,J,J;D	J,J;Y(G)(J),J;W	J,a2
C	l2+16(FP),H
U$2,H,F;C	68a,K;I	H<<1,K,J;D	J,J;AG(G)(J),L;D	L,P;Q	F,H;AF	HS,F,f,F;Q$3,H;AT	HI,H;I	P>>4,H,H;I$4,H,H;C	64a,E;A	f,P;R	a4;a2:C	64a,E
C E,r0+24(FP)
d(c)
a3:I$2,K,K;a4:D	K,S;AG(G)(S),X;k	E,T;Q	T,P;Aj	a5;A$32768,T;U	X,T,Z;C	Z,Z;C	H,g;AB$31,g,g;BC	g,Z,Z;I	X,Z,X;R	a6;a5:D	X,T;C	H,Z;AB$31,Z,Z;Aw	Z,T,T;U	T,X,X;A$32768,T;a6:Ac	X,(G)(S);I$1,P,P;I$1,F,S;Q	P,S;j	a3;AG(G)(J),H;Q$32,L;AT	LO,K;I	H,K,H;Ac	H,(G)(J);R	a2

TEXT ·Fn27158(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$28,H,J;D	J,J;AG(G)(J),J;I$24,H,L;D	L,L;AJ$8,J,$24,P;C(G)(L),L;Ak$2,F,S;A	K,X;A$-1,T;R	a1;a0:AJ$1,Z,$31,Z;U	T,F,g;I	g<<2,Z,Z;U$8,Z,J;U$4,S,S;I$2,K,K;A	l,T;a1:D	K,Z;AG(G)(Z),Z;AJ$6,Z,$10,Z;Au	Z,P,Z;D	Z,g;I$1,T,l;AJ$16,L,$16,q;I	g>>1,S,s;U$4,s,s;Q	s,q;Am	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	X,68a
C	F,l2+16(FP)
C	l,64a;I$8,H,H;U	s<<16,L,K;U	g>>1,J,G;U	S,G,G;I$4,G,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn27038(SB)
A	m+0(FP),G
A	32(G),G
C	l0+8(FP),J
I$32,J,J;D	J,J;Y(G)(J),J;W	J,a2
C	l2+16(FP),H
U$1,H,F;C	68a,K;I	H<<1,K,J;D	J,J;AG(G)(J),L;D	L,P;Q$1,F;A$1,S;AF	LE,S,F,F;Q$3,H;AT	GT,H;I	P>>4,H,H;I$4,H,H;C	64a,E;A	f,P;R	a4;a2:C	64a,E
C E,r0+24(FP)
d(c)
a3:I$2,K,K;a4:D	K,S;AG(G)(S),X;k	E,T;Q	T,P;Aj	a5;A$32768,T;U	X,T,Z;C	Z,Z;C	H,g;AB$31,g,g;BC	g,Z,Z;I	X,Z,X;R	a6;a5:D	X,T;C	H,Z;AB$31,Z,Z;Aw	Z,T,T;U	T,X,X;A$32768,T;a6:Ac	X,(G)(S);I$1,P,P;Q	P,F;j	a3;AG(G)(J),H;Q$32,L;AT	LO,K;I	H,K,H;Ac	H,(G)(J);R	a2

TEXT ·Fn27225(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$16,J,L;C	L,76a;C	L,80(E);I$8,H,L;D	L,L;A	L,80a;C(G)(L),H;U$4,J,K;A$10,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37980(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;A	32(G),J
C	l1+12(FP),H
N	H,a0;A	80a,L;C(J)(L),L;D	L,L;Y(J)(L),L;W	L,a6;R	a1;a0:D	H,L;k	f,(J)(L);A	80a,L;C(J)(L),L;D	L,L;Y(J)(L),L;W	L,a2;a1:C	72a,L;U$4,L,P;D	P,P;C(J)(P),P;D	P,P;Y(J)(P),P;Q$0,P;AF	EQ,E,f,S;W	H,a7;W	P,a7;R	a3;a2:C	72a,L;U$4,L,S;D	S,S;C(J)(S),S;D	S,S;Y(J)(S),P;a3:
C	l0+8(FP),S
I$4,S,S;D	S,S;C(J)(S),S;U$12,L,L;D	L,L;C	76a,X;D	X,T;k	P,P;C	P,(J)(L);C	S,(J)(T);A	G,E;A$200,K;A$9828206,F;A	X,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;W	L,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	J,G;a6:C	72a,L;A	f,S;a7:C	L,80(G);A	S,E
C E,r0+16(FP)
d(c)

TEXT ·Fn27226(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$16,J,L;C	L,76a;C	L,80(E);I$8,H,L;D	L,L;A	L,80a;C(G)(L),H;U$4,J,K;A$10,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37981(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;A	32(G),J
C	l1+12(FP),H
N	H,a0;A	80a,L;C(J)(L),L;D	L,L;Y(J)(L),L;W	L,a6;R	a1;a0:D	H,L;k	f,(J)(L);A	80a,L;C(J)(L),L;D	L,L;Y(J)(L),L;W	L,a2;a1:C	72a,L;U$4,L,P;D	P,P;C(J)(P),P;D	P,P;Y(J)(P),P;Q$0,P;AF	EQ,E,f,S;W	H,a7;W	P,a7;R	a3;a2:C	72a,L;U$4,L,S;D	S,S;C(J)(S),S;D	S,S;Y(J)(S),P;a3:
C	l0+8(FP),S
I$4,S,S;D	S,S;C(J)(S),S;U$12,L,L;D	L,L;C	76a,X;D	X,T;k	P,P;C	P,(J)(L);C	S,(J)(T);A	G,E;A$200,K;A$9828206,F;A	X,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;W	L,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	J,G;a6:C	72a,L;A	f,S;a7:C	L,80(G);A	S,E
C E,r0+16(FP)
d(c)

TEXT ·Fn27556(SB),$64-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),P;C	80(E),S;U$16,S,X;C	X,80(E);D	H,X;C(P)(X),X;A$1336,T;BE	T,K,J,T;I$20,T,Z;D	Z,Z;C(P)(Z),Z;I$24,T,T;D	T,T;C(P)(T),T;Ak$2,G,g;I	Z<<1,g,Z;I	T,Z,T;A$24791040,Z;I	T,Z,T;D	T,T;Y(P)(T),T;A	T,Z;Aq$6,T,$8,T;U	Z<<3,T,T;I	X,T,X;AC	·_consts+1456(SB),(T,g);I	X,T,X;D	X,X;I$16,F,T;D	T,T;D	F,l;I	Z,g,Z;D	Z,Z;C(P)(X),X;C(P)(T),T;C(P)(l),H;Y(P)(Z),Z;W	L,a0;AC	·_consts+1472(SB),(L,g);I	K,L,L;D	L,L;C(P)(L),L;I	L,L,L;U$16,L,L;AB$-4,L,L;I	L,g,L;D	L,L;C(P)(L),L;AJ$1,L,$31,L;R	a1;a0:A$25355360,L;a1:AC	56(E),(P,g);v	g,X;AK	a4;I	X<<4,P,P;AC(P),(P,n);A	Ty10(SB),X;v	X,P;j	a3
A	E,m+0(FP)
C	S,52a;k	Z,51a;A(n),P;U$4,S,J;A	T,K;A	L,F;A	f,G;O(P)
A	m+0(FP),L
C	40(L),P;W	P,a2;A	f,E
C E,r0+32(FP)
d(c)
a2:C	52a,H;C	H,80(L);Y	51a,H;C	H,H;AB$31,H,H;A$1,K;Ak	H,K,K;C	K,K;I	K->1,E,K;D	K,K;Aw	H,K,E
C E,r0+32(FP)
d(c)
a3:A	P,E;A	X,H;A	Ty2(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);Af$0

TEXT ·Fn27722(SB),$16-32
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),E;I	J,J,J;I	K,K,K;I	H,H,H;Q$0,G;AF	GT,G,f,G;Q$0,F;AF	GT,F,f,P;A	f,S;R	a1;a0:I	L<<1,J,J;I	F<<1,K,K;I	F<<1,H,H;I$1,S,S;A	X,P;a1:Q	G,S;AA	a4;A	P,X;A	f,T;R	a3;a2:I	K,T,Z;D	Z,Z;AG(E)(Z),Z;I	J,T,g;D	g,g;AG(E)(g),g;I	g,Z,Z;I$1,Z,Z;AJ$1,Z,$31,Z;I	H,T,g;D	g,g;Ac	Z,(E)(g);I$2,T,T;U$1,P,P;a3:N	P,a2;R	a0;a4:
d(c)

TEXT ·Fn2791(SB),$80-36
M
A m+0(FP),E
A l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),F
C l3+28(FP),G
k(E),Ar;v$0,H;Ad	a7;AB$3,K,J;Q$2,J;j	a0;A$-1,H;R	a1;a0:Q$3,J;AA	a6;A$1,H;a1:A	32(E),J;D	F,L;C	H,(J)(L);AB$28,K,L;v$16,L;AS	a3;U$1,L,P;Q$3,P;AR	a2;Q$2,P;At	a3;Q$4,L;j	a4;D	G,H;A$-1,K;C	K,(J)(H);A$1,E
C E,r0+32(FP)
d(c)
a2:Q$6,P;Ad	a3;Q$8,L;AA	a5;U$9,L,L;Q$6,L;AS	a4;a3:A$3,H;A$8561613,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),G
C	40(G),G;N	G,a8;A	f,E
C E,r0+32(FP)
d(c)
a4:D	G,H;C	f,(J)(H);A$1,E
C E,r0+32(FP)
d(c)
a5:D	G,H;A$1,E;C	E,(J)(H)
C E,r0+32(FP)
d(c)
a6:A$3,H;A$8561574,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),G
C	40(G),G;N	G,a8;A	f,E
C E,r0+32(FP)
d(c)
a7:A$2,H;A$9426023,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),G
C	40(G),G;W	G,a9;a8:A	f,E
C E,r0+32(FP)
d(c)
a9:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn2855(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;W	F,a1;A	32(E),E;D	H,H;C(E)(H),G;Q$1,F;AA	a0;A	f,J;R	a3;a0:A	f,F;R	a2;a1:
d(c)
a2:I	F,K,K;D	K,K;Y(E)(K),K;D	G,F;AH	F>>24,K,K;A	·_consts+264(SB),F;I	K<<2,F,K;D	K,K;C(E)(K),K;AH	G<<8,K,K;C	K,(E)(H);R	a1;a3:I	J,K,L;D	L,P;Y(E)(P),P;D	G,S;AH	S>>24,P,P;A	·_consts+264(SB),S;I	P<<2,S,P;D	P,P;C(E)(P),P;AH	G<<8,P,G;C	G,(E)(H);I$1,L,L;D	L,L;Y(E)(L),L;D	G,P;AH	P>>24,L,L;A	·_consts+264(SB),P;I	L<<2,P,L;D	L,L;C(E)(L),L;AH	G<<8,L,G;C	G,(E)(H);I$2,J,J;AB$-2,F,L;Q	J,L;j	a3;AU$0,F,a1;A	J,F;R	a2

TEXT ·Fn2912(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),E;D	K,F;I$8,K,G;D	G,G;I$4,K,J;D	J,J;C(E)(J),J;C(E)(F),L;C(E)(G),G;AB$3,J,P;W	P,a0;D	J,J;A$32,S;U	P<<3,S,P;C	P,P;AB$31,P,P;Aw	P,J,J;A$-862048943,P;Au	J,P,P;D	P,P;A$380141568,S;Au	J,S,J;AO	P>>17,J,J;A$461845907,P;Au	J,P,J;AH	L,J,L;a0:AH	G,L,G;D	G,J;AH	J>>16,G,G;A$-2048144789,J;Au	G,J,G;D	G,J;AH	J>>13,G,G;A$-1028477387,J;Au	G,J,G;D	G,J;AH	J>>16,G,G;C	G,(E)(F);AJ$24,G,$8,G;D	H,J;k	G,(E)(J);I$2,K,K;D	K,K;AG(E)(K),K;I$1,H,G;D	G,G;k	K,(E)(G);C(E)(F),K;AJ$8,K,$24,K;I$2,H,G;D	G,G;k	K,(E)(G);C(E)(F),K;I$3,H,H;D	H,H;k	K,(E)(H)
d(c)

TEXT ·Fn29171(SB),$224-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
A	32(E),r;I$4,P,z;D	z,z;C(r)(z),z;C	z,180a;D	P,u;C(r)(u),u;I$28,u,y;D	y,y;Y(r)(y),K;I$61,u,u;D	u,u;Y(r)(u),u;A$1336,y;BE	y,z,H,y;I$356,y,w;D	w,w;Y(r)(w),w;I$357,y,AE;D	AE,AE;Y(r)(AE),J;A	·_consts+1488(SB),AE;I	z,AE,AE;D	AE,AE;C(r)(AE),AE;D	AE,AE;C(r)(AE),AE;I$2,AE,AE;D	AE,AE;Y(r)(AE),P;Ak$3,H,AE;I	AE<<3,AE,AE;I	AE,z,AE;C	AE,176a;I$24,AE,AI;D	AI,AI;A	AI,208a;C(r)(AI),AI;I$40,AE,AE;D	AE,AE;A	AE,200a;C(r)(AE),g;I$252,y,AE;D	AE,AE;A	AE,192a;C(r)(AE),AE;I$268,y,y;D	y,y;A	y,184a;C(r)(y),q;V(F,H),88a;I$224,z,H;BE	g,G,F,r;I	r<<2,AI,Z;BE	q,G,F,r;I	r<<2,AE,l;A	u,F;A	f,S;A	f,X;A$5,T;A	G,s;A	w,G;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;V(Z,g),56a;V(l,q),64a;C s,72a;C 88a,Ar;C Ar,76a;C 92a,Ar;C Ar,80a;O ·gcasmFwdFn26774(SB)
A	m+0(FP),E
C	40(E),r;W	r,a0
d(c)
a0:A	32(E),r
C	l6+32(FP),z
I$8,z,z;D	z,z;Y(r)(z),s;AC	·_consts+1496(SB),(z,u)
C	l5+28(FP),y
I	y<<2,z,z;D	z,z;C(r)(z),K;I	y<<2,u,z;D	z,z;C(r)(z),F;C	176a,z;D	z,z;C(r)(z),z;A	·_consts+1512(SB),u
C	l4+24(FP),Z
I	Z,u,u;D	u,u;Y(r)(u),J;A	208a,u;C(r)(u),u;A	200a,y;C(r)(y),P;A	192a,y;C(r)(y),y;A	184a,w;C(r)(w),X
C	l3+20(FP),g
C	l2+16(FP),l
BE	l,g,J,r;I	r<<3,z,G;BE	P,g,l,r;I	r<<2,u,L;BE	X,g,l,r;I	r<<2,y,S;C	180a,H
C	l0+8(FP),T
A	f,q;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;V(X,T),48a;V(Z,g),56a;V(l,q),64a;C s,72a;O ·gcasmFwdFn27598(SB)
d(c)

TEXT ·Fn29189(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
t l3+24(FP),F0
C l4+32(FP),G
A	32(E),E;A	f,J;R	a1;a0:I	S<<3,L,H;I$1,J,J;A	P,F;A	S,G;a1:Q	J,G;AA	a5;A	H,L;A	F,P;A	G,S;R	a3;a2:I	J<<3,P,X;D	X,X;t(E)(X),F1;D	F,X;t(E)(X),F2;D	H,X;t(E)(X),F3;BA	F1,F2,F1;As	F3,F1,F1;t	F1,(E)(X);I$8,H,H;U$1,G,G;I$8,F,F;a3:N	G,a2;R	a0;a4:D	F,H;t(E)(H),F1;D	K,H;t(E)(H),F2;BA	F0,F1,F1;As	F2,F1,F1;t	F1,(E)(H);I$8,K,K;I$8,F,F;U$1,G,G;a5:N	G,a4
d(c)

TEXT ·Fn29560(SB),$176-40
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
C l7+36(FP),S
A	32(E),q;C	80(E),s;C	s,132a;U$48,s,r;C	r,80(E);U$32,s,r;D	r,r;A	r,160a;A	f,(q)(r);U$40,s,z;D	z,z;A	f,(q)(z);U$24,s,z;D	z,z;A	f,(q)(z);U$16,s,z;D	z,z;A	z,152a;A	f,(q)(z);U$8,s,u;D	u,u;A	u,144a;A$1,y;k	y,(q)(u);I$224,H,y;N	S,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
C	y,136a;I$224,H,X;D	X,X;C(q)(X),X;I$228,H,T;D	T,T;C(q)(T),T;A$243744,Z;I	Z,K,H;A	y,K;A	J,P;A	L,S;A	G,J;A	F,L;A	X,F;A	T,G;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;O ·gcasmFwdFn29655(SB)
A	m+0(FP),E
C	40(E),X;N	X,a6;A	32(E),q
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	l6+32(FP),P
C	132a,s;A	160a,r;A	152a,z;A	144a,u;C	136a,y;a0:AC	·_consts+1520(SB),(w,AE);I	w,K,w;D	w,w;C(q)(w),w;AC	56(E),(AI,AN);Q$0,w;AT	EQ,w;I	w<<2,AE,w;D	w,w;C(q)(w),q;v	AN,q;AK	a8;I	q<<4,AI,q;AC(q),(q,n);A	Ty11(SB),w;v	w,q;j	a7;A(n),q;U$40,s,P;C	P,140a;U$32,s,S;U$8,s,X;U$16,s,T;A	y,G;A	f,Z;A	f,g;A	f,l;A	H,s;A	K,H;A	F,K;A	s,F;O(q)
A	m+0(FP),q
C	40(q),s;N	s,a6;A	32(q),E
C	l6+32(FP),H
D	H,K;C(E)(K),F;A$2147483647,G;Q	G,F;AA	a4;C	140a,J;D	J,J;C(E)(J),J;Q	G,J;AA	a4;I$4,H,L;D	L,L;I	F,J,F;v	G,F;A$2147483647,G;AF	GE,G,F,F;C	F,(E)(K);C(E)(L),K;N	K,a1;C	132a,K;U$36,K,F;D	F,F;C(E)(F),F;C	F,(E)(L);R	a2;a1:C	132a,K;a2:A	160a,F;A(E)(F),F;I$8,H,G;D	G,G;A(E)(G),J;I	J,F,F;A	F,(E)(G);I$24,H,F;D	F,F;A(E)(F),G;A$9223372036854775807,J;v	J,G;AA	a3;A	152a,L;A(E)(L),L;v	J,L;AA	a3;I	G,L,G;A	G,(E)(F);a3:A	144a,F;Y(E)(F),F;I$32,H,H;D	H,H;Y(E)(H),G;AB	F,G,F;k	F,(E)(H);R	a5;a4:I$32,H,F;D	F,F;k	f,(E)(F);I$24,H,F;D	F,F;A$9223372036854775807,G;A	G,(E)(F);I$16,H,F;D	F,F;A	G,(E)(F);I$8,H,H;D	H,H;A	G,(E)(H);A$2147483647,H;A	H,(E)(K);C	132a,K;a5:C	K,80(q)
d(c)
a6:
d(c)
a7:A	q,E;A	w,H;A	Ty2(SB),K;O	Tsig(SB);a8:A	AN,E;O	Tbnd(SB);Af$0

TEXT ·Fn29959(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
k(E),Ar;Q$0,F;Ad	a0;A	32(E),E;U$4,G,J;D	J,J;C(E)(J),J;R	a2;a0:
d(c)
a1:U$1,F,F;I$4,H,H;I$4,G,G;A	K,J;A	L,K;a2:I$4,K,L;D	L,P;C(E)(P),P;AH	P,J,S;AJ$1,S,$31,S;AB	J,P,J;D	K,K;C(E)(K),K;A$2139062143,P;AB	P,S,S;I	S,J,J;AH	K,J,S;AJ$1,S,$31,S;AB	P,S,P;AB	K,J,K;I	P,K,K;D	H,J;C(E)(J),J;A$-16711936,P;AB	P,K,S;AB	J,P,X;I	S,X,S;AB	P,S,P;A$16711935,S;AB	S,K,K;AB	J,S,J;I	K,J,K;AB	S,K,K;AO	K,P,K;D	G,J;C	K,(E)(J);Q$1,F;j	a1;R	a0

TEXT ·Fn30037(SB),$16-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),E;I$8,H,F;D	F,F;A(E)(F),F;I$8,K,G;D	G,G;A	F,(E)(G);D	H,F;A(E)(F),F;D	K,G;A	F,(E)(G);I$32,H,F;D	F,F;A(E)(F),F;I$32,K,G;D	G,G;A	F,(E)(G);I$40,H,F;D	F,F;A(E)(F),F;I$40,K,G;D	G,G;A	F,(E)(G);I$64,H,F;D	F,F;A(E)(F),F;I$64,K,G;D	G,G;A	F,(E)(G);I$72,H,F;D	F,F;A(E)(F),F;I$72,K,G;D	G,G;A	F,(E)(G);I$96,H,F;D	F,F;A(E)(F),F;I$96,K,G;D	G,G;A	F,(E)(G);I$104,H,F;D	F,F;A(E)(F),F;I$104,K,G;D	G,G;A	F,(E)(G);I$136,H,F;D	F,F;A(E)(F),F;I$136,K,G;D	G,G;A	F,(E)(G);I$128,H,F;D	F,F;A(E)(F),F;I$128,K,G;D	G,G;A	F,(E)(G);I$168,H,F;D	F,F;A(E)(F),F;I$168,K,G;D	G,G;A	F,(E)(G);I$160,H,F;D	F,F;A(E)(F),F;I$160,K,G;D	G,G;A	F,(E)(G);I$200,H,F;D	F,F;A(E)(F),F;I$200,K,G;D	G,G;A	F,(E)(G);I$192,H,F;D	F,F;A(E)(F),F;I$192,K,G;D	G,G;A	F,(E)(G);I$232,H,F;D	F,F;A(E)(F),F;I$232,K,G;D	G,G;A	F,(E)(G);I$224,H,H;D	H,H;A(E)(H),H;I$224,K,K;D	K,K;A	H,(E)(K)
d(c)

TEXT ·Fn30080(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
k(E),Ar;Q$0,G;Ad	a1;A	32(E),E;Q$1,G;AA	a0;A	K,J;A	H,L;A	F,P;A	f,S;R	a4;a0:A	f,G;R	a2;a1:
d(c)
a2:I	G<<2,K,K;D	K,K;C(E)(K),K;I	G<<2,H,H;D	H,H;C(E)(H),H;I	G<<2,F,F;D	F,F;I	K,H,H;C	H,(E)(F);R	a1;a3:I$8,F,F;I$8,K,K;I$8,H,H;a4:D	K,X;C(E)(X),X;D	H,T;C(E)(T),T;D	F,Z;I	X,T,X;C	X,(E)(Z);I$4,K,X;D	X,X;C(E)(X),X;I$4,H,T;D	T,T;C(E)(T),T;I$4,F,Z;D	Z,Z;I	T,X,X;C	X,(E)(Z);I$2,S,S;AB$2147483646,G,X;Q	S,X;j	a3;AU$0,G,a1;A	L,H;A	J,K;A	P,F;A	S,G;R	a2

TEXT ·Fn30105(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$20,H,G;D	G,G;C(F)(G),J;W	J,a0;I$8,J,L;D	L,L;C(F)(L),L;D	H,P;C(F)(P),P;Q	L,P;j	a6;a0:I$16,H,J;D	J,J;C(F)(J),L;N	L,a4;D	H,J;C(F)(J),J;Ak$3,J,J;I$12,J,J;D	J,L;A$2147418112,P;v	P,L;At	a1;A	f,E;R	a2;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,64a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),F
C	l0+8(FP),H
C	l1+12(FP),K
A	64a,G;a2:W	E,a3;I$4,E,J;D	J,J;I$12,E,P;C	P,(F)(J);R	a5;a3:I$4,H,E;D	E,E;C(F)(E),H;AO$1,H,H;C	H,(F)(E)
d(c)
a4:D	L,E;C(F)(E),E;C	E,(F)(J);A	L,E;a5:I$12,H,H;I$8,E,J;D	J,J;D	H,H;C(F)(H),L;D	L,L;C	E,(F)(L);C	f,(F)(J);C	E,(F)(H);D	E,H;C	f,(F)(H);C	E,(F)(G);A	E,J;A	f,L;a6:I$8,J,E;D	E,E;I$1,L,H;C	H,(F)(E);I$4,J,E;D	E,E;C(F)(E),E;D	K,H;A(F)(H),H;I	L<<3,E,E;D	E,E;A	H,(F)(E)
d(c)

TEXT ·Fn30264(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	L,76a;A	32(E),P;U$16,L,K;C	K,80(E);I$244,H,S;D	S,S;C(P)(S),X;Q$0,X;Ad	a1
C	H,l0+8(FP)
C	K,92a;A	S,96a;I$344,H,X;D	X,X;C(P)(X),X;C	X,84a;I$248,H,T;A	f,F;R	a4;a1:A E,8a;V(H,K),16a;O ·gcasmFwdFn30262(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;C	76a,H;C	H,80(F)
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:C	88a,Z;I$4,Z,Z;A	L,E
C	l0+8(FP),H
C	92a,K;A	S,L;A	T,S;A	Z,T;A	X,F;C	84a,X;a4:D	T,Z;C(P)(Z),Z;I$4,Z,g;D	g,g;C(P)(g),g;I	g<<2,X,l;I$152,l,l;D	l,l;I$12,Z,Z;D	Z,Z;I$16,X,q;D	q,q;I$4,H,s;D	s,s;C(P)(s),s;I$28,s,s;D	s,s;C(P)(s),s;AC	56(E),(r,z);C(P)(l),l;C(P)(Z),G;C(P)(q),P;v	z,s;AK	a6;I	s<<4,r,Z;AC(Z),(Z,n);A	Ty10(SB),q;v	q,Z;j	a5;C	T,88a;C	g,72a;C	F,80a;A(n),L;Au	P,G,F;A	l,K;A	f,J;O(L)
A	m+0(FP),L
C	40(L),P;N	P,a2;A	32(L),P;C	76a,S;C	72a,X;I	X<<2,S,X;U$16,X,X;D	X,X;C	E,(P)(X);C	80a,X;I$1,X,X;A	96a,T;C(P)(T),Z;Q	X,Z;AR	a3;A	L,E
C	l0+8(FP),H
C	92a,K;R	a1;a5:A	Z,E;A	q,H;A	Ty2(SB),K;O	Tsig(SB);a6:A	z,E;O	Tbnd(SB);a7:R	a7

TEXT ·Fn30508(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	L,80a;A	32(E),P;U$16,L,K;C	K,80(E);I$328,H,S;D	S,S;C(P)(S),X;Q$0,X;Ad	a1
C	H,l0+8(FP)
C	K,92a;A	S,96a;I$428,H,X;D	X,X;C(P)(X),X;C	X,76a;I$332,H,T;A	f,F;R	a4;a1:A E,8a;V(H,K),16a;O ·gcasmFwdFn30509(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;C	80a,H;C	H,80(F)
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:C	88a,Z;I$4,Z,Z;A	L,E
C	l0+8(FP),H
C	92a,K;A	S,L;A	T,S;A	Z,T;A	X,F;C	76a,X;a4:D	T,Z;C(P)(Z),Z;I$4,Z,g;D	g,g;C(P)(g),g;I	g<<2,X,l;I$136,l,l;D	l,l;I$12,Z,Z;D	Z,Z;I$148,H,q;D	q,q;I$4,H,s;D	s,s;C(P)(s),s;I$28,s,s;D	s,s;C(P)(s),s;AC	56(E),(r,z);C(P)(l),l;C(P)(Z),G;C(P)(q),P;v	z,s;AK	a6;I	s<<4,r,Z;AC(Z),(Z,n);A	Ty10(SB),q;v	q,Z;j	a5;C	T,88a;C	g,72a;C	F,84a;A(n),L;Au	P,G,F;A	l,K;A$1,J;O(L)
A	m+0(FP),L
C	40(L),P;N	P,a2;A	32(L),P;C	80a,S;C	72a,X;I	X<<2,S,X;U$16,X,X;D	X,X;C	E,(P)(X);C	84a,X;I$1,X,X;A	96a,T;C(P)(T),Z;Q	X,Z;AR	a3;A	L,E
C	l0+8(FP),H
C	92a,K;R	a1;a5:A	Z,E;A	q,H;A	Ty2(SB),K;O	Tsig(SB);a6:A	z,E;O	Tbnd(SB);a7:R	a7

TEXT ·Fn30597(SB),$128-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;I$312,H,L;D	L,L;C(J)(L),P;Q$0,P;Ad	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
A	J,112a;A	L,104a;D	G,G;C(J)(G),G;C	G,96a;A	f,K;A	f,P;R	a2;a0:
d(c)
a1:I$1,P,P;A	S,K;a2:I$112,H,S;D	S,S;C(J)(S),X;W	X,a3;I	K<<2,G,T;D	T,T;I	P<<2,F,Z;D	Z,Z;C(J)(T),T;C(J)(Z),Z;A	T,g;R	a9;a3:A	f,S;a4:C	P,92a;C	S,88a;C	K,100a;AO$1,K,X;I	K<<2,G,T;I	X<<2,G,X;A$1,Z;R	a6;a5:U$1,Z,Z;I$4,T,T;I$4,X,X;a6:W	S,a7;C	X,80a;C	T,84a;C	Z,76a;D	X,G;C(J)(G),H;D	T,G;C(J)(G),K;A	S,F;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	100a,K
C	l2+16(FP),F
C	96a,G;A	112a,J;A	104a,L;C	92a,P;C	88a,S;C	80a,X;C	84a,T;C	76a,Z;a7:Q$1,Z;j	a5;I$2,K,S;C(J)(L),X;Q	S,X;AR	a1;R	a0;a8:I$1,Z,Z;a9:D	Z,l;Y(J)(l),l;I$1,T,q;D	q,q;k	l,(J)(q);D	T,q;k	l,(J)(q);I$2,T,T;I	X,g,l;Q	l,T;Am	a8;C(J)(S),S;R	a4

TEXT ·Fn30793(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;A	32(E),L;Q$65536,J;An	a2;U$32,G,G;C	G,80(E);W	H,a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
D	H,G;C(L)(G),G;I$32,G,G;D	G,G;C(L)(G),G;N	G,a0;A	f,G;R	a1;a0:AC	56(E),(J,L);v	L,G;AK	ad;I	G<<4,J,G;AC(G),(G,n);A	Ty0(SB),J;v	J,G;j	ac
C	F,l2+16(FP)
A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),L
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
A	E,G
A	m+0(FP),E
a1:W	F,a5;N	G,a5;I$4,H,F;D	F,F;C(L)(F),F;I$16,F,G;D	G,G;C(L)(G),G;W	G,a4;C	F,48a;C	G,44a;I$20,F,J;R	a7;a2:O Hp25(SB);a3:Af$0;R	a3;a4:A	f,G;a5:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+24(FP)
d(c)
a6:A	f,E
C E,r0+24(FP)
d(c)
a7:D	J,P;C(L)(P),P;Q	P,H;AA	a8;D	P,S;C(L)(S),S;I$32,S,S;D	S,S;C(L)(S),S;W	S,a8;AC	56(E),(L,X);v	X,S;AK	ab;I	S<<4,L,L;AC(L),(L,n);A	Ty0(SB),S;v	S,L;j	aa;C	J,52a;A(n),F;A	P,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a6;N	E,a9;A	32(F),L;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	48a,F;C	44a,G;C	52a,J;a8:I$4,J,J;I	G<<2,F,P;I$20,P,P;Q	J,P;AS	a7;R	a4;a9:A	E,G;A	F,E;R	a5;aa:A	L,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);Af$0

TEXT ·Fn30796(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	H,a3;W	K,a3;A	32(E),G;I$2,H,J;D	J,J;AG(G)(J),L;A	L,P;I$2,K,S;D	S,S;AG(G)(S),S;Q	P,S;j	a3;D	H,S;AG(G)(S),X;D	K,T;AG(G)(T),T;Q	X,T;j	a3;Q	H,K;AA	a3
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,80a;W	P,a1
A	E,m+0(FP)
A	J,72a;A	S,64a;Aq$3,L,$16,F;I$4,K,J;D	J,J;C(G)(J),J;I$4,H,L;D	L,L;C(G)(L),K;A	J,H;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);A	72a,G;A	80a,J;AG(J)(G),F;W	F,a0
C	l1+12(FP),G
I$8,G,G;D	G,G;C(J)(G),H
C	l0+8(FP),G
I$8,G,G;D	G,G;C(J)(G),K
A	m+0(FP),E
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);A	80a,J;a0:A	64a,G;AG(J)(G),X
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),K
A	J,G;a1:W	X,a2;I	X,X,F;I$12,K,J;D	J,J;C(G)(J),J;I$12,H,L;D	L,L;C(G)(L),K;A	J,H;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
C	l0+8(FP),H
C	l1+12(FP),K
A	80a,G;a2:I$16,H,E;D	E,E;C(G)(E),E;I$16,K,H;D	H,H;C(G)(H),K;AB$-2,E,E;AB$1,K,K;AO	K,E,E;C	E,(G)(H);a3:
d(c)

TEXT ·Fn30810(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),K;C	96(E),L;U	L,K,L;Q$65536,L;Aj	a0;O Hp25(SB);R	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
U$32,K,K;C	K,80(E);A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a
A	m+0(FP),K
A	32(K),F;AD$17,E;An	a3
C	l0+8(FP),G
D	G,G;C(F)(G),H;I$4,H,G;D	G,G;C(F)(G),F;AC	56(K),(G,J);v	J,F;AK	a9;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	a8;I$18,E,F;A(n),G;A	K,E;A	F,K;O(G)
A	m+0(FP),F
C	40(F),G;N	G,a2;W	E,a1;A	32(F),G;A	F,K;A	G,F;A	E,H;C	76a,E;R	a5;a1:A$64,E;R	a7;a2:A	f,E
C E,r0+32(FP)
d(c)
a3:AD$18,E;AA	a4;A	K,F;A$6,E;R	a7;a4:A	f,H;a5:W	E,a6;A	F,80a;C	H,72a;A	E,F;A	K,E
C	l2+16(FP),K
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	76a,E;C	72a,H
A	m+0(FP),K
A	80a,F;a6:I	E,H,G;A	·_consts+1536(SB),J;AG(F)(J),J;I$16,G,L;D	L,L;Ac	J,(F)(L);A	·_consts+1544(SB),J;A(F)(J),J;I$8,G,L;D	L,L;A	J,(F)(L);A	·_consts+1552(SB),J;A(F)(J),J;D	G,G;A	J,(F)(G)
C	l3+20(FP),G
D	G,G;C	H,(F)(G)
C	l4+24(FP),H
D	H,H;C	f,(F)(H);A	K,F;A	f,E;a7:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+32(FP)
d(c)
a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn30828(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),J;C	96(E),L;U	L,J,L;Q$65536,L;Aj	a0;O Hp25(SB);R	ab;a0:A	32(E),L;U$16,J,P;C	P,80(E);I$4,H,P;D	P,P;C(L)(P),P;I$8,H,S;D	S,S;C(L)(S),X;I$1,X,T;Q	T,P;AS	a1;A$85,F;A	f,H;R	a8;a1:I$20,H,P;D	P,P;C(L)(P),P;W	P,a4;AC	56(E),(L,T);v	T,P;AK	aa;I	P<<4,L,L;AC(L),(L,n);A	Ty8(SB),P;v	P,L;j	a9
A	E,m+0(FP)
C	K,l1+12(FP)
C	J,40a;A	S,48a;A(n),L;U$2,J,F;C	F,44a;A	X,K;A$2,G;O(L)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),H;Q$2,E;AA	a2;A	J,E
C	l1+12(FP),K
C	40a,J;A$85,F;A	H,L;A	f,H;R	a8;a2:A	48a,K;C(H)(K),X;A	J,E;C	40a,J;A	K,S;A	H,L;C	44a,F
C	l1+12(FP),K
R	a6;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:D	H,H;C(L)(H),H;N	H,a5;A	f,H;R	a7;a5:I	X,H,F;a6:D	F,H;AG(L)(H),H;a7:I$2,X,F;C	F,(L)(S);A	f,F;a8:D	K,K;C	F,(L)(K);C	J,80(E);AB$65535,H,E
C E,r0+16(FP)
d(c)
a9:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Af$0;R	ab

TEXT ·Fn30829(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;U$16,L,P;C	P,80(E);I$4,H,P;D	P,P;C(J)(P),P;I$8,H,S;D	S,S;C(J)(S),X;I$2,X,T;Q	T,P;AS	a0;A$85,F;A	f,H;R	a7;a0:I$20,H,P;D	P,P;C(J)(P),P;W	P,a3;AC	56(E),(J,T);v	T,P;AK	a9;I	P<<4,J,J;AC(J),(J,n);A	Ty8(SB),P;v	P,J;j	a8
A	E,m+0(FP)
C	K,l1+12(FP)
C	L,40a;A	S,48a;A(n),J;U$3,L,F;C	F,44a;A	X,K;A$3,G;O(J)
A	m+0(FP),J
C	40(J),L;N	L,a2;A	32(J),H;Q$3,E;AA	a1;A	J,E
C	l1+12(FP),K
C	40a,L;A$85,F;A	H,J;A	f,H;R	a7;a1:A	48a,K;C(H)(K),X;A	J,E;C	40a,L;A	K,S;A	H,J;C	44a,F
C	l1+12(FP),K
R	a5;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:D	H,H;C(J)(H),H;N	H,a4;A	f,H;R	a6;a4:I	X,H,F;a5:I$2,F,H;D	H,H;Y(J)(H),H;I$1,F,G;D	G,G;Y(J)(G),G;D	F,F;Y(J)(F),F;Aq$8,G,$8,G;AO	F<<16,G,F;AO	H,F,H;a6:I$3,X,F;C	F,(J)(S);A	f,F;a7:D	K,K;C	F,(J)(K);C	L,80(E);A	H,E
C E,r0+16(FP)
d(c)
a8:A	J,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Af$0

TEXT ·Fn30847(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	b0;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
U$32,G,F;C	F,80(E);A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,84a
A	m+0(FP),E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	84a,K;I	E,K,K;A$2147483646,F;Q	F,K;At	a2;AD$1,K;j	a1
A	m+0(FP),F
A	f,E;R	a3;a1:A	f,E;R	an;a2:
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
I$4,H,G;D	G,G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	az;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	ay;I$1,K,K;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,ak;W	E,aj;a3:C	E,80a;A	F,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;I$1,E,F
A	m+0(FP),E
C	l1+12(FP),H
A$47,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37984(SB);C 32a,E
A	m+0(FP),K
A	32(K),F;W	E,ai
C	l1+12(FP),G
U	G,E,J;C	80a,H;AH	G,H,L;I$1,J,P;Ag$3,L;AA	a4;A	H,L;R	at;a4:AD$1,J;AT	NE,L;Ag$3,G;j	a5;A	J,S;A	P,J;A	L,G;A	H,P
C	l1+12(FP),L
R	ad;a5:AD$1,J;j	a6;A	J,S;A	P,J;A	L,G;A	H,P
C	l1+12(FP),L
R	ad;a6:D	G,L;Y(F)(L),L;D	H,S;k	L,(F)(S);W	L,ah;I$1,G,L;I$1,H,P;Ag$3,L;AA	a7;N	J,a8;a7:Q$0,J;AT	NE,G;A	J,S;R	ad;a8:D	L,L;Y(F)(L),L;D	P,S;k	L,(F)(S);W	L,ag;I$2,G,L;I$2,H,P;U$1,J,S;Ag$3,L;AA	a9;Q$1,J;j	aa;a9:Q$1,J;AT	NE,G;A	S,X;A	J,S;A	X,J;R	ad;aa:D	L,L;Y(F)(L),L;D	P,X;k	L,(F)(X);W	L,af;I$3,G,L;I$3,H,P;U$2,J,S;Ag$3,L;AA	ab;Q$2,J;j	ac;ab:Q$2,J;AT	NE,G;A	S,X;A	J,S;A	X,J;R	ad;ac:D	L,L;Y(F)(L),L;D	P,X;k	L,(F)(X);W	L,ae;U$3,J,P;I$4,H,S;I$4,G,G;Q$3,J;AT	NE,L;A	S,X;A	J,S;A	P,J;A	X,P;A	L,T;A	G,L;A	T,G;ad:W	G,aq;D	L,G;Y(F)(G),G;W	G,ao;Q$4,J;AK	as;A	P,H;A	L,G;C	80a,L;A	J,P;A	S,J;R	at;ae:A	S,G;A	J,S;A	G,J;R	ao;af:A	S,G;A	J,S;A	G,J;R	ao;ag:A	J,S;R	ao;ah:A	J,S;A	P,J;A	H,P;R	ao;ai:C	80a,H;D	H,G;k	f,(F)(G)
C	l1+12(FP),E
R	am;aj:A	f,E;R	al;ak:A	f,E
C E,r0+24(FP)
d(c)
al:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+24(FP)
d(c)
am:C	E,88a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	80a,K;I	E,K,H
A	m+0(FP),E
C	l2+16(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn37991(SB);C 24a,E
A	m+0(FP),E
C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	80a,K;I	E,K,H
A	m+0(FP),E
C	88a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37991(SB);C 24a,E;C	80a,E;an:
A	m+0(FP),F
R	al;ao:W	J,ap;C	E,76a;A	F,96a;C	S,92a;A	K,E;A	P,H;A	f,K;A	J,F;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	76a,E;C	80a,H
A	m+0(FP),K
A	96a,F;C	92a,S;ap:I	S,H,G;I$1,G,G;D	G,G;k	f,(F)(G);I$1,E,E;R	am;aq:A	f,J;R	ao;ar:A	J,P;A	G,J;as:D	L,G;C(F)(G),G;A$16843008,X;U	G,X,T;AO	G,T,T;A$-2139062144,Z;AB	Z,T,T;A$2139062144,Z;AD	Z,T;j	au;D	P,T;C	G,(F)(T);U$4,J,G;I$4,P,J;I$4,L,L;Q$3,G;AS	ar;A	G,P;A	J,H;A	L,G;A	S,J;C	80a,L;at:N	P,aw;A	J,S;A	H,P;A	L,H;R	aq;au:A	P,H;A	L,G;A	J,P;A	S,J;C	80a,L;R	aw;av:U$1,P,P;I$1,G,G;A	S,H;aw:D	G,S;Y(F)(S),S;D	H,X;k	S,(F)(X);W	S,ax;I$1,H,S;Q$1,P;j	av;A	L,H;A	S,P;A	J,S;R	aq;ax:A	J,S;A	P,J;A	H,P;A	L,H;R	ao;ay:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);az:O	Tbnd(SB);b0:R	b0

TEXT ·Fn30926(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;U$16,J,L;C	L,80(E);I$100,H,L;D	L,L;U$4,J,P;D	P,P;I$784,H,S;D	S,S;C(G)(L),H;C	f,(G)(P);C(G)(S),L;W	L,a0;D	L,H;C(G)(H),H;Q	H,K;A$8,H;AF	NE,H,f,H;R	a5;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	J,88a;C	H,92a;A	P,112a;A	S,104a;U$4,J,F;C	F,100a;A$96,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn30728(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;A	32(G),P;A	112a,S;C(P)(S),X;W	X,a1;A	G,E;C	88a,J;A	X,H;R	a5;a1:C	E,96a;A	104a,S;C	E,(P)(S);D	E,S
C	l1+12(FP),X
C	X,(P)(S);A	G,E;C	92a,H;A$4,K;A	f,F;A	X,G;A	f,J;C	100a,L;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn30732(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a3;A	32(P),F;C	96a,K;I$8,K,G;D	G,G;C	E,(F)(G);A	112a,G;C(F)(G),F;N	F,a2;A	P,E;C	88a,J;A	f,H;R	a5;a2:A	P,E;C	92a,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn30730(SB)
A	m+0(FP),F
C	40(F),G;W	G,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	32(F),H;A	104a,K;C	f,(H)(K);A	112a,K;C(H)(K),X;A	F,E;C	88a,J;A	X,H;a5:C	J,80(E);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn30932(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),J;I$781,H,L;D	L,L;Y(J)(L),L;W	L,a4;I$784,H,L;D	L,L;C(J)(L),P;W	P,a4
A	E,m+0(FP)
C	F,l2+16(FP)
I$32,P,S;D	S,S;Y(J)(S),S;N	S,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
A	L,64a;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn30887(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),J;A	64a,L;C(J)(L),P;I$36,P,L;D	L,L;C	E,(J)(L);A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
a0:I$33,P,L;D	L,L;Y(J)(L),L;W	L,a5;I$40,P,L;D	L,L;C(J)(L),L;I$36,L,P;D	P,P;C(J)(P),P;W	P,a2;I$28,L,S;D	S,S;C(J)(S),S;Q	S,K;Am	a1;U$1,S,K;a1:I	K<<2,P,P;D	P,P;I$32,L,S;D	S,S;C(J)(S),S;I	K<<2,S,S;D	S,S;C(J)(P),K;C(J)(S),J;R	a3;a2:A	f,J;a3:A	J,F;A	K,G;A	L,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn30888(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a6;W	E,a4;A	32(J),H
C	l2+16(FP),K
D	K,K;C(H)(K),F;I	E,F,F;C	F,(H)(K);a4:A	f,E
C E,r0+24(FP)
d(c)
a5:I$36,P,H;D	H,H;C(J)(H),E
C E,r0+24(FP)
d(c)
a6:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn30933(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),J;I$781,H,L;D	L,L;Y(J)(L),L;W	L,a4;I$784,H,L;D	L,L;C(J)(L),P;W	P,a4
A	E,m+0(FP)
C	F,l2+16(FP)
I$44,P,S;D	S,S;Y(J)(S),S;N	S,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
A	L,64a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn30887(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),J;A	64a,L;C(J)(L),P;I$48,P,L;D	L,L;C	E,(J)(L);A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
a0:I$45,P,L;D	L,L;Y(J)(L),L;W	L,a5;I$52,P,L;D	L,L;C(J)(L),L;I$36,L,P;D	P,P;C(J)(P),P;W	P,a2;I$28,L,S;D	S,S;C(J)(S),S;Q	S,K;Am	a1;U$1,S,K;a1:I	K<<2,P,P;D	P,P;I$32,L,S;D	S,S;C(J)(S),S;I	K<<2,S,S;D	S,S;C(J)(P),K;C(J)(S),J;R	a3;a2:A	f,J;a3:A	J,F;A	K,G;A	L,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn30888(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a6;W	E,a4;A	32(J),H
C	l2+16(FP),K
D	K,K;C(H)(K),F;I	E,F,F;C	F,(H)(K);a4:A	f,E
C E,r0+24(FP)
d(c)
a5:I$48,P,H;D	H,H;C(J)(H),E
C E,r0+24(FP)
d(c)
a6:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn31222(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$10,H,G;C	G,52a;I$168,K,J;D	J,J;C(F)(J),L;Q	G,L;AK	a0
C	H,l0+8(FP)
A	J,64a;A	K,H;A$8,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn30746(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
C	52a,G;A	64a,J;a0:I$9,H,L;D	L,L;Y(F)(L),L;I$8,H,P;D	P,P;Y(F)(P),P;C(F)(J),J;I$3,H,S;D	S,S;Y(F)(S),S;I$2,H,X;D	X,X;Y(F)(X),X;AO	X<<8,S,S;I	S,H,X;AO	P<<8,L,L;C	L,56a;Q	X,J;Am	a1;I	L,L,J;I$10,J,J;Q	J,S;AK	a2;a1:A	K,H;A$8,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn30746(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F
C	l1+12(FP),K
C	52a,G;C	56a,L;a2:I$172,K,J;D	J,J;C(F)(J),J;W	J,a4;N	L,a6;R	a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:U$1,L,L;I$2,G,G;a6:I$180,K,J;D	J,J;C(F)(J),J;I$1,G,P;D	P,P;Y(F)(P),P;D	G,S;Y(F)(S),S;AO	S<<8,P,P;Q	P,J;AS	a7;C	G,60a;C	L,48a;A	K,H;A$16,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn30746(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F
C	l1+12(FP),K
C	60a,G;C	48a,L;a7:Q$1,L;j	a5;R	a4

TEXT ·Fn31323(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),P;C	80(E),S;C	S,96a;U$16,S,X;C	X,80(E);I$16,H,X;D	X,X;I$8,H,T;D	T,T;AG(P)(T),T;AJ$1,T,$15,T;C	T,100a;I$1,T,G;U$4,S,L;C(P)(X),P;C	P,92a;A	K,H;A$1,K;A	f,F;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn30786(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a2;A	32(P),H;C	96a,K;U$4,K,F;D	F,F;C(H)(F),F;N	F,a1;D	100a,F;W	F,a0;C	92a,G;A	f,J;R	a6;a0:A	f,F;R	a4;a1:A	f,E;R	a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:C	K,80(P)
C E,r0+16(FP)
d(c)
a4:I	E,F,F;D	F,F;k	f,(H)(F);R	a3;a5:I$2,G,G;a6:I$1,G,L;D	L,L;Y(H)(L),L;D	G,S;Y(H)(S),S;AO	S<<8,L,S;W	S,a7;U$128,S,S;I	J,E,X;D	X,X;I$1,J,J;AD$96,S;A$63,S;AF	LO,S,L,L;k	L,(H)(X);Q	J,F;j	a5;R	a4;a7:A	J,F;R	a4

TEXT ·Fn31540(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$12,H,F;D	F,F;C(K)(F),G;Q$0,G;AR	aa;D	H,G;C(K)(G),J;I$8,H,L;D	L,L;C(K)(L),L;Q	J,L;AS	a1;A$3,E;R	a9;a0:A	P,J;a1:I$1,J,P;C	P,(K)(G);D	J,J;Y(K)(J),J;U$9,J,S;Q$4,S;AR	a2;Q$9,J;AA	a3;R	a4;a2:Q$26,J;AA	a8;Q$32,J;j	a7;a3:Q	P,L;j	a0;R	a6;a4:Q$10,J;AA	a5;Q$13,J;j	aa;a5:A$2,E;R	a9;a6:A$3,E;R	a9;a7:Q$59,J;j	aa;A$1,E;R	a9;a8:A$3,E;a9:C	E,(K)(F);aa:C(K)(F),G;Q$0,G;AR	ab;D	H,G;C(K)(G),J;I$8,H,H;D	H,H;C(K)(H),H;U$1,J,L;Q	J,H;AS	af;A$3,E;R	ad;ab:A	f,E;ac:
C E,r0+16(FP)
d(c)
ad:C	E,(K)(F);A	L,E;R	ac;ae:A	P,J;af:I$1,J,P;C	P,(K)(G);D	J,J;Y(K)(J),J;U$9,J,S;Q$4,S;AR	ag;Q$9,J;AA	al;Q$10,J;AA	ai;Q$13,J;j	ah;R	ai;ag:Q$26,J;AA	am;Q$32,J;AA	al;Q$59,J;AA	ak;ah:Q	P,H;AS	ae;R	aj;ai:A$2,E;R	ad;aj:A$3,E;R	ad;ak:A$1,E;R	ad;al:A	L,E;R	ac;am:A$3,E;R	ad

TEXT ·Fn31614(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;Q$0,K;Ad	a3;A	32(E),G;D	H,J;C(G)(J),L;W	L,a2;I	K,L,P;I$4,H,S;D	S,S;C(G)(S),S;Q	P,S;Aj	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	J,64a;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn31607(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a1;N	E,a4;A	32(F),G;A	64a,J;C(G)(J),L
C	l1+12(FP),S
I	S,L,P;A	F,E
C	l0+8(FP),H
A	S,K;a0:C	P,(G)(J);I$12,H,J;D	J,J;C(G)(J),H;Q$0,L;Ad	a5;I	P<<2,H,J;U$4,J,J;R	a8;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	f,E;R	a4;a3:A	f,E;a4:
C E,r0+16(FP)
d(c)
a5:Ak$2,K,F;N	F,a6;A	f,E;R	a4;a6:A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);A	f,E;R	a4;a7:U$4,J,J;A	L,P;a8:U	K<<2,J,L;D	L,L;C(G)(L),L;D	J,S;C	L,(G)(S);U$1,P,L;Q	L,K;An	a7;R	a5

TEXT ·Fn31716(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	ae;a0:
A	E,m+0(FP)
U$32,G,G;A	32(E),J;C	G,80(E);Q$22,K;AS	a2;C	K,G;AB$31,G,G;A$1,L;Ak	G,L,G;A$7732864,L;Ag	L,G;AA	a1;Ak$4,K,H;I	F<<2,H,H;A	·_consts+1560(SB),K;I	H,K,H;D	H,H;C(J)(H),H;R	a9;a1:Q$4,K;AA	a3;a2:D	H,G;C(J)(G),G;I$152,G,G;D	G,G;C(J)(G),G;AC	56(E),(J,L);v	L,G;AK	ad;I	G<<4,J,G;AC(G),(G,n);A	Ty5(SB),J;v	J,G;j	ac;A(n),G;O(G)
A	m+0(FP),G
C	40(G),J;N	J,a7;R	a5;a3:N	F,a4;I$143,H,K;D	K,K;Y(J)(K),K;Q$1,K;AT	EQ,H;R	a9;a4:Q$1,F;j	a6;A	E,G;A	F,E;a5:A	E,H;A	G,E;R	a9;a6:I$143,H,G;D	G,G;D	H,L;C(J)(L),L;I$152,L,L;D	L,L;C(J)(L),L;AC	56(E),(P,S);Y(J)(G),G;Q$2,F;A$7,J;A$13,X;AF	EQ,J,X,J;v	S,L;AK	ab;I	L<<4,P,L;AC(L),(L,n);A	Ty5(SB),P;v	P,L;j	aa;k	G,51a;C	J,52a;A(n),G;A$5,K;O(G)
A	m+0(FP),G
C	40(G),J;W	J,a8;a7:A	f,E
C E,r0+24(FP)
d(c)
a8:Y	51a,K;C	52a,F;U	K,F,K;I	E,K,E;A$7,H;W H,gcasmdivs436;AD$1,H;AA gcasmdivs436;BF H,E,E;B gcasmdivd436;gcasmdivs436:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd436:A	E,H
A	m+0(FP),E
a9:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+24(FP)
d(c)
aa:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn31944(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ae;a0:A	32(E),G;U$16,F,J;C	J,80(E);I$112,H,J;D	J,J;C(G)(J),J;W	J,a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,68a;I$40,J,J;D	J,J;C(G)(J),G;N	G,a5
C	K,l1+12(FP)
A	J,80a;A$20,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;N	E,a1;A	32(K),F;R	a2;a1:C	E,76a;A	E,H;A	K,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn31898(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F;C	76a,H;I$16,H,G;D	G,G;C(F)(G),G;Q$0,G;Ad	a3;D	H,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	ad;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	ac;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),F;A	E,K;a2:A	K,E;A	f,H;a3:A	80a,G;C(F)(G),J;W	J,a4;D	J,L;C(F)(L),L;I$4,L,L;D	L,L;C(F)(L),F;AC	56(E),(L,P);v	P,F;AK	ab;I	F<<4,L,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	aa;C	H,72a;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	32(E),F;C	72a,H;A	80a,G;a4:C	H,(F)(G);R	a6;a5:A	G,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn31899(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),F;a6:C	68a,G;U$4,G,J;D	J,J;C	f,(F)(J);U$4,G,K
C	l0+8(FP),H
A E,8a;V(H,K),16a;O ·gcasmFwdFn31908(SB)
A	m+0(FP),F
C	40(F),G;W	G,a8;a7:
d(c)
a8:A	F,E;C	68a,F;a9:C	F,80(E)
d(c)
aa:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn31987(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;D	K,G;C(F)(G),J;Q$0,J;AR	a7;A	·_consts+1568(SB),J;I	H,J,J;D	J,J;C(F)(J),F;N	F,a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,96a;A$56,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),L;W	E,a6;D	E,P;C	f,(L)(P);A	96a,S;C(L)(S),L;Q$0,L;AR	a3;C	E,84a;A	P,88a;I$4,E,H;C	H,80a;A	K,E;A$20637,K;A$20638,F;A	f,G
C	l1+12(FP),J
A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn35243(SB)
A	m+0(FP),E
C	40(E),L;N	L,a4;A	32(E),K;A	96a,F;C(K)(F),G;Q$0,G;Ad	a0;C	84a,H;A	88a,G;R	a1;a0:A	88a,G;C	80a,J;C	J,(K)(G);C	84a,H;I$20,H,J;D	J,J;A$20621,L;C	L,(K)(J);C(K)(F),F;Q$0,F;Ad	a5;a1:C(K)(G),K;N	K,a2;A	H,E
A	m+0(FP),K
R	a3;a2:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	84a,E
A	m+0(FP),K
a3:A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),K
C	40(K),K;W	K,a7;a4:
d(c)
a5:A	·_consts+1568(SB),E
C	l0+8(FP),F
I	F,E,E;D	E,E;C	H,(K)(E)
d(c)
a6:A	96a,E;C(L)(E),H;Q$0,H;Ad	a8;a7:
d(c)
a8:A$7,H;C	H,(L)(E)
d(c)

TEXT ·Fn32073(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$124,H,G;D	G,G;I$4,H,J;D	J,J;D	H,L;Y(F)(L),L;C(F)(G),G;C(F)(J),J;N	L,a0;I$4,H,J;a0:I	G<<1,J,G;I	K<<1,G,J;D	J,L;AG(F)(L),L;AB$63488,L,P;A$55296,S;Q	S,P;j	a2;AQ$10,L,a1;I$1,K,K;I$128,H,H;D	H,H;C(F)(H),H;Q	K,H;AA	a2;I	K<<1,G,H;D	H,H;AG(F)(H),H;AB$64512,H,K;A$56320,F;Q	F,K;j	a2;I	L<<10,H,H;A$56613888,K;U	K,H,E
C E,r0+16(FP)
d(c)
a1:Q$0,K;Ad	a2;U$2,J,H;D	H,H;AG(F)(H),H;AB$64512,H,K;Q	S,K;j	a2;I	H<<10,L,H;A$56613888,K;U	K,H,L;a2:A	L,E
C E,r0+16(FP)
d(c)

TEXT ·Fn32123(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),G;C	80(E),J;U$16,J,L;C	L,80(E);U$4,J,L;D	L,L;C	F,(G)(L);Q$12,F;Am	a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	G,48a;C	J,36a;A	L,40a;AQ$31,F,a0;A	F,E;A$12,H;W H,gcasmdivs100;AD$1,H;AA gcasmdivs100;BF H,E,E;B gcasmdivd100;gcasmdivs100:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd100:R	a1;a0:I$1,F,E;A$12,H;W H,gcasmdivs116;AD$1,H;AA gcasmdivs116;BF H,E,E;B gcasmdivd116;gcasmdivs116:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd116:U$1,E,E;a1:C	36a,H;Q$4,H;AA	a2;U$4,H,K;D	K,K;Ak$2,E,F;I	F<<1,F,F
C	l2+16(FP),G
U	F,G,F;A	48a,G;C	F,(G)(K);R	a3;a2:A	48a,G;a3:
C	l1+12(FP),F
I	F,E,K
A	m+0(FP),E
A	H,J;A	40a,L
C	l0+8(FP),H
a4:I$244,H,H;D	H,H;C(G)(H),H;AB$3,K,F;Q	H,K;An	a5;W	F,a7;a5:C(G)(L),H;An	a6;A$25842996,K;R	ab;a6:W	F,a9;A$25842996,K;R	ab;a7:C	K,H;A$2748779070,F;BB	H,F,F;BC$38,F,P;U	H->63,P,P;A$100,S;Au	P,S,P;Q	P,K;AA	a8;C(G)(L),H;R	a9;a8:BC$40,F,F;U	H->63,F,H;A$400,F;Au	H,F,H;C(G)(L),F;Q	H,K;j	aa;A	F,H;a9:A$25842984,K;R	ab;aa:A	F,H;A$25842996,K;ab:I	K,H,H;D	H,H;k(G)(H),H;C	J,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn32239(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;D	H,G;C(F)(G),J;Q$0,J;AR	a7;A	·_consts+1576(SB),J;C(F)(J),J;Q$2,J;AA	a5
C	H,l0+8(FP)
A	G,80a;A$28247208,H;A E,8a;C H,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;W	E,a4;A	K,E;A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9328904,H;A$61,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),H
A	32(H),K;A$9328904,F;Q	F,E;j	a0;A	f,L;R	ae;a0:A	·_consts+1584(SB),G;I	E,G,G;U	F,G,G;D	G,G;Y(K)(G),G;U	F,E,F;W	G,a1;A	f,L;R	ae;a1:A	·_consts+1184(SB),G;C(K)(G),G;N	G,a2;A	f,L;R	ae;a2:D	G,J;C(K)(J),J;N	J,a3;A	f,L;R	ae;a3:C	E,64a;C	F,76a;I$4,G,G;R	a9;a4:A	32(K),F;A	K,E;A	80a,G;a5:A	·_consts+1600(SB),J;C(F)(J),J;Q$0,J;Ad	a7;C	J,(F)(G);R	a7;a6:
d(c)
a7:A$7,H;A$20821,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33793(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
d(c)
a8:I$4,L,L;A	G,H;C	76a,F;A	S,J;A	L,G;a9:C	J,72a;C	G,68a;A	H,E;A$9328904,H;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;N	E,aa;C	72a,L;C	64a,P;I	P,L,L;A$9328904,S;U	S,L,S;D	S,S;Y(J)(S),S;Q$61,S;j	ab;R	ac;aa:C	64a,P;ab:C	68a,L;D	L,S;C(J)(S),S;N	S,a8;R	ad;ac:A$9328903,P;U	P,L,L;A	G,H;A	J,K;R	ae;ad:A	G,H;A	J,K;A	f,L;ae:W	L,af;A	·_consts+1608(SB),G;Y(K)(G),G;D	L,J;Y(K)(J),J;W	J,ai;I$1,L,L;A$8879607,E;R	al;af:A	f,E;ag:A	E,K
C	l0+8(FP),F
A	H,E;A$8905990,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32235(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;A	32(G),K;A	·_consts+1592(SB),F;C	E,(K)(F);A	80a,F;C(K)(F),F;Q$0,F;AR	ah;I$16,E,J;D	J,J;C(K)(J),J;A	·_consts+1616(SB),L;C	J,(K)(L);ah:A	·_consts+1600(SB),J;C	F,(K)(J);A	G,E;A$28247208,H;A E,8a;C H,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;R	a7;ai:AB$255,G,G;Q$0,G;CSETM	NE,G;aj:Q$0,G;AT	EQ,E;R	ag;ak:I$1,L,L;I$1,E,E;al:Ag$255,G;AA	am;U$65,J,P;AB$255,P,P;U$65,G,S;AB$255,S,S;AO$32,J,X;AO$32,G,T;Q$26,P;AF	LO,X,J,J;AB$255,J,J;Q$26,S;AF	LO,T,G,G;AB$255,G,G;U	G,J,G;N	G,aj;D	E,G;Y(K)(G),G;D	L,J;Y(K)(J),J;N	J,ak;R	ai;am:A$1,G;R	aj

TEXT ·Fn32459(SB),$48-12
M
A m+0(FP),E
A	32(E),K;A	·_consts+1624(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1624(SB),F;C	f,(K)(F);A	·_consts+1632(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1632(SB),F;C	f,(K)(F);A	·_consts+1640(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1640(SB),F;C	f,(K)(F);A	·_consts+1648(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1648(SB),F;C	f,(K)(F);A	·_consts+1656(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1656(SB),F;C	f,(K)(F);A	·_consts+1664(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K;A	·_consts+1664(SB),F;C	f,(K)(F);A	·_consts+1672(SB),F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),F;W	F,a1;a0:A	f,E
C E,r0+8(FP)
d(c)
a1:A	32(K),H;A	·_consts+1680(SB),K;C	f,(H)(K);A	·_consts+1672(SB),K;C	f,(H)(K);A	·_consts+1688(SB),K;C	f,(H)(K);A$1,E
C E,r0+8(FP)
d(c)

TEXT ·Fn32479(SB),$112-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	G,72a;U$64,G,G;C	G,84a;C	G,80(E);A	K,F;A	H,K;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32474(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),K
C	l1+12(FP),F
D	F,F;C(K)(F),G;Q$0,G;Ad	a0;C	72a,F;A	f,G;R	a2;a0:C	84a,G;D	G,G;C(K)(G),G;Q$2,G;Am	a1;A$1,G;C	G,(K)(F);C	72a,F;A	f,G;R	a2;a1:C	72a,F;U$8,F,G;D	G,G;A(K)(G),G;a2:A	G,88a;U$12,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;C	72a,F;U$60,F,G;D	G,G;C(K)(G),J;Q$0,J;Ad	a4;A	G,96a;A	f,H;A	f,L;R	a7;a3:A	f,E
A E,r0+16(FP)
d(c)
a4:U$48,F,G;D	G,G;Y(K)(G),G;W	G,a5;U$56,F,F;D	F,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),F;N	F,a3;A	K,E;C	72a,F;a5:C	F,80(E);A	88a,E
A E,r0+16(FP)
d(c)
a6:I$4,H,H;a7:U$56,F,P;D	P,P;C(K)(P),P;I	P,H,P;D	P,P;C(K)(P),P;W	P,a8;C	H,80a;C	L,76a;A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;A	96a,F;C(K)(F),J;C	80a,H;C	72a,F;A	96a,G;C	76a,L;a8:I$1,L,L;Q	L,J;AR	a6;R	a4

TEXT ·Fn32536(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;A$25856612,J;C	J,(G)(F);U$4,H,F;C	F,76a;D	F,J;A$25856588,L;C	L,(G)(J);I$260,H,J;D	J,J;C(G)(J),J;W	J,a1;D	J,L;C(G)(L),L;I$4,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	a8;I	G<<4,L,G;AC(G),(G,n);A	Ty1(SB),L;v	L,G;j	a7;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),H
a1:I$20,H,H;A E,8a;C H,16a;O ·gcasmFwdFn32448(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K
C	l0+8(FP),F
I$16,F,F;D	F,F;C(K)(F),F;W	F,a2;U$4,F,H;D	H,G;C(K)(G),K;W	K,a4;C	F,84a;C	H,72a;I	K<<6,F,K;U$64,K,K;R	a6;a2:C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),K
C	40(K),F;N	F,a3;C	80(K),E;I$32,E,E;C	E,80(K)
d(c)
a3:
d(c)
a4:A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;R	a2;a5:C	80a,G;U$64,G,G;A	K,E;A	G,K;a6:C	K,80a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;C	84a,F;Q	F,E;j	a5;A	K,E;C	72a,H;R	a4;a7:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn32541(SB),$256-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),P;C	80(E),S;C	S,104a;U$32,S,X;C	X,80(E);D	K,X;C(P)(X),X;W	X,a1;I$16,K,T;D	T,T;C(P)(T),T;Q$0,T;Ad	a0;C	X,176a;I$4,J,Z;D	Z,Z;C(P)(Z),Z;C	Z,100a;I$20,Z,g;D	g,g;C(P)(g),g;C	g,172a;A	f,l;R	cj;a0:A	f,K;R	a3;a1:I$16,K,X;D	X,X;C(P)(X),X;Q$0,X;Ad	a2;I$4,K,T;D	T,T;I$4,J,Z;D	Z,Z;C(P)(T),T;C	T,124a;C(P)(Z),Z;C	Z,76a;A	f,g;R	c8;a2:A	f,K;a3:N	K,a4;A	f,H;R	aq;a4:D	J,X;C(P)(X),X;I$44,X,X;D	X,X;C(P)(X),P;AC	56(E),(X,T);v	T,P;AK	c6;I	P<<4,X,P;AC(P),(P,n);A	Ty9(SB),X;v	X,P;j	c5;A(n),G;U$24,S,H;A	J,K;A	L,F;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a8;A	32(E),F;C	104a,G;U$11,G,J;D	J,J;A(F)(J),J
C	l3+20(FP),L
I$13,L,P;D	P,P;A	J,(F)(P);U$16,G,J;D	J,J;A(F)(J),J;I$8,L,P;D	P,P;A	P,240a;A	J,(F)(P);U$24,G,J;D	J,J;A(F)(J),J;D	L,S;A	J,(F)(S)
C	l0+8(FP),J
I$8,J,J;D	J,J;C(F)(J),H;D	H,X;Y(F)(X),X;W	X,b3;A	S,232a;A	J,224a;C	H,216a;C(F)(S),X;W	X,a6;I$16,L,T;D	T,T;C(F)(T),T;Q$0,T;AR	a5;A	f,H;R	ak;a5:C	X,168a
C	l4+24(FP),Z
I$4,Z,g;D	g,g;C(F)(g),g;C	g,96a;I$20,g,l;D	l,l;C(F)(l),l;C	l,164a;A	f,K;R	bz;a6:I$16,L,X;D	X,X;C(F)(X),X;Q$0,X;AR	a7;A	f,H;R	ak;a7:I$4,L,T;D	T,T
C	l4+24(FP),Z
I$4,Z,g;D	g,g;C(F)(T),T;C	T,120a;C(F)(g),g;C	g,204a;A	f,K;R	aa;a8:A	f,E
C E,r0+32(FP)
d(c)
a9:C	216a,H;A	224a,J
C	l3+20(FP),L
A	240a,P;A	232a,S;C	120a,T
C	l4+24(FP),Z
C	204a,g;A	E,X;A	G,F
A	m+0(FP),E
C	104a,G;aa:C	X,200a;C	K,196a;I	K,X,l;AJ$1,l,$31,l;C	l,220a;I	l<<2,T,q;D	q,q;C(F)(q),q;AQ$31,q,ab;I$4,g,s;D	s,s;C(F)(s),F;I	q,F,F;R	ac;ab:I$12,g,s;D	s,s;C(F)(s),s;AB$2147483647,q,q;I	s,q,F;ac:A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,ad;C	196a,K;D	220a,E;R	ae;ad:W	E,af;D	220a,J;I$1,J,K;C	200a,E;ae:Q	K,E;AR	a9;A	F,E;A	224a,J
C	l3+20(FP),L
A	240a,P;A	232a,S;A	f,H;A	G,F;C	104a,G;R	ak;af:C	204a,E;D	220a,H;ag:A	240a,J;C(G)(J),L;W	L,ai;I	H<<1,L,L;D	L,L;AG(G)(L),L;I$32,E,P;D	P,P;C(G)(P),P;Q	P,L;An	ah;I$28,E,S;D	S,S;C(G)(S),S;U	P,L,P;I	S,P,L;ah:AO$1610612736,L,L
C	l3+20(FP),P
R	aj;ai:
C	l3+20(FP),P
I$12,P,S;D	S,S;C(G)(S),S;I	H<<2,S,S;D	S,S;C(G)(S),L;aj:
C	l4+24(FP),S
I$12,S,X;D	X,X;C	L,(G)(X);A	F,E;A	224a,J;A	P,L;A	240a,P;A	232a,S;A$1,H;A	G,F;C	104a,G;ak:N	H,ap;C(F)(J),H;A$8876480,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;N	E,al;A	F,E
C	l3+20(FP),L
A	240a,P;A	232a,S;A	G,F;C	104a,G;R	b3;al:A	232a,J;C(G)(J),L;W	L,an
C	l3+20(FP),P
I$16,P,S;D	S,S;C(G)(S),S;Q$0,S;AR	am;A	240a,J
C	l4+24(FP),S
A	f,E;R	b2;am:C	L,184a
C	l4+24(FP),X
I$4,X,T;D	T,T;C(G)(T),T;C	T,92a;I$20,T,Z;D	Z,Z;C(G)(Z),Z;C	Z,180a;A	f,E;R	bs;an:
C	l3+20(FP),L
I$16,L,P;D	P,P;C(G)(P),P;Q$0,P;AR	ao;A	240a,J;A	L,P
C	l4+24(FP),S
A	f,E;R	b2;ao:I$4,L,S;D	S,S
C	l4+24(FP),X
I$4,X,T;D	T,T;C(G)(S),S;C	S,116a;C(G)(T),T;C	T,160a;A	f,E;R	as;ap:A	G,S;A$1,H;aq:C	S,80(E);A	H,E
C E,r0+32(FP)
d(c)
ar:A	232a,J
C	l3+20(FP),L
C	116a,S
C	l4+24(FP),X
C	160a,T;A	H,P;as:C	P,156a;C	E,152a;I	E,P,Z;AJ$1,Z,$31,Z;C	Z,220a;I	Z<<2,S,g;D	g,g;C(G)(g),g;AQ$31,g,at;I$4,T,l;D	l,l;C(G)(l),G;I	g,G,G;R	au;at:I$12,T,l;D	l,l;C(G)(l),l;AB$2147483647,g,g;I	l,g,G;au:A	F,E;A$8876480,H;A	G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,av;C	152a,E;D	220a,H;R	aw;av:W	E,ax;D	220a,J;I$1,J,E;C	156a,H;aw:Q	E,H;AR	ar;A	240a,J
C	l3+20(FP),P
C	l4+24(FP),S
A	f,E;R	b2;ax:C	160a,E;D	220a,H;ay:A	240a,J;C(G)(J),L;W	L,b0;I	H<<1,L,L;D	L,L;AG(G)(L),L;I$32,E,P;D	P,P;C(G)(P),P;Q	P,L;An	az;I$28,E,S;D	S,S;C(G)(S),S;U	P,L,P;I	S,P,L;az:AO$1610612736,L,L
C	l3+20(FP),P
R	b1;b0:
C	l3+20(FP),P
I$12,P,S;D	S,S;C(G)(S),S;I	H<<2,S,S;D	S,S;C(G)(S),L;b1:
C	l4+24(FP),S
I$12,S,X;D	X,X;C	L,(G)(X);A$1,E;b2:N	E,b7;A	F,E;A	P,L;A	J,P;A	232a,S;A	G,F;C	104a,G;b3:C(F)(S),J;W	J,b5;I$16,L,S;D	S,S;C(F)(S),S;Q$0,S;Ad	b4;C	J,112a
C	l4+24(FP),X
I$4,X,T;D	T,T;C(F)(T),T;C	T,88a;I$20,T,Z;D	Z,Z;C(F)(Z),Z;C	Z,108a;A	f,H;R	bl;b4:A	f,H;R	b8;b5:I$16,L,J;D	J,J;C(F)(J),J;Q$0,J;Ad	b6;I$4,L,S;D	S,S
C	l4+24(FP),X
I$4,X,T;D	T,T;C(F)(S),S;C	S,128a;C(F)(T),T;C	T,140a;A	f,H;R	ba;b6:A	f,H;R	b8;b7:A	F,E;C	104a,S;A$1,H;R	aq;b8:Q$0,H;AT	NE,H;A	G,S;R	aq;b9:
C	l3+20(FP),L
A	240a,P;C	128a,S
C	l4+24(FP),X
C	140a,T;A	E,J;A	G,F
A	m+0(FP),E
C	104a,G;ba:C	J,136a;C	H,132a;I	H,J,Z;AJ$1,Z,$31,Z;C	Z,220a;I	Z<<2,S,g;D	g,g;C(F)(g),g;AQ$31,g,bb;I$4,T,l;D	l,l;C(F)(l),F;I	g,F,F;R	bc;bb:I$12,T,l;D	l,l;C(F)(l),l;AB$2147483647,g,g;I	l,g,F;bc:A$9155648,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,bd;C	132a,H;D	220a,E;R	be;bd:W	E,bf;D	220a,L;I$1,L,H;C	136a,E;be:Q	H,E;AR	b9;A	F,E;C	104a,G;A	f,H;R	b8;bf:C	140a,E;D	220a,H;bg:A	240a,K;C(G)(K),K;W	K,bi;I	H<<1,K,H;D	H,H;AG(G)(H),H;I$32,E,K;D	K,K;C(G)(K),K;Q	K,H;An	bh;I$28,E,J;D	J,J;C(G)(J),J;U	K,H,K;I	J,K,H;bh:AO$1610612736,H,H;R	bj;bi:
C	l3+20(FP),K
I$12,K,K;D	K,K;C(G)(K),K;I	H<<2,K,K;D	K,K;C(G)(K),H;bj:
C	l4+24(FP),K
I$12,K,K;D	K,K;C	H,(G)(K);A	F,E;C	104a,G;A$1,H;R	b8;bk:C	112a,J
C	l3+20(FP),L
A	240a,P
C	l4+24(FP),X
C	88a,T;C	108a,Z;A	E,S;A	G,F
A	m+0(FP),E
C	104a,G;bl:C	S,148a;C	H,144a;I	H,S,g;AB$-2,g,l;I	J,l,l;D	l,l;AG(F)(l),l;Q	Z,l;Aj	bm;I$4,T,q;D	q,q;C(F)(q),F;I	l,F,F;R	bn;bm:I$12,T,q;D	q,q;C(F)(q),q;I	l,q,l;U	Z,l,F;bn:AJ$1,g,$31,G;C	G,220a;A$9155648,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,bo;C	144a,H;D	220a,E;R	bp;bo:W	E,bq;D	220a,J;I$1,J,H;C	148a,E;bp:Q	H,E;AR	bk;A	F,E;C	104a,G;A	f,H;R	b8;bq:C	88a,E;D	220a,H;R	bg;br:A	232a,J;C	184a,L
C	l3+20(FP),P
C	l4+24(FP),X
C	92a,T;C	180a,Z;A	H,S;bs:C	S,192a;C	E,188a;I	E,S,g;AB$-2,g,l;I	L,l,l;D	l,l;AG(G)(l),l;Q	Z,l;Aj	bt;I$4,T,q;D	q,q;C(G)(q),G;I	l,G,G;R	bu;bt:I$12,T,q;D	q,q;C(G)(q),q;I	l,q,l;U	Z,l,G;bu:AJ$1,g,$31,J;C	J,220a;A	F,E;A$8876480,H;A	G,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,bv;C	188a,E;D	220a,H;R	bw;bv:W	E,bx;D	220a,J;I$1,J,E;C	192a,H;bw:Q	E,H;AR	br;A	240a,J
C	l3+20(FP),P
C	l4+24(FP),S
A	f,E;R	b2;bx:C	92a,E;D	220a,H;R	ay;by:C	216a,H;A	224a,J
C	l3+20(FP),L
A	240a,P;A	232a,S;C	168a,X
C	l4+24(FP),Z
C	96a,g;C	164a,l;A	E,T;A	G,F
A	m+0(FP),E
C	104a,G;bz:C	T,212a;C	K,208a;I	K,T,q;AB$-2,q,s;I	X,s,s;D	s,s;AG(F)(s),s;Q	l,s;Aj	c0;I$4,g,r;D	r,r;C(F)(r),F;I	s,F,F;R	c1;c0:I$12,g,r;D	r,r;C(F)(r),r;I	s,r,s;U	l,s,F;c1:AJ$1,q,$31,G;C	G,220a;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,c2;C	208a,K;D	220a,E;R	c3;c2:W	E,c4;D	220a,J;I$1,J,K;C	212a,E;c3:Q	K,E;AR	by;A	F,E;A	224a,J
C	l3+20(FP),L
A	240a,P;A	232a,S;A	f,H;A	G,F;C	104a,G;R	ak;c4:C	96a,E;D	220a,H;R	ag;c5:A	P,E;A	X,H;A	Ty2(SB),K;O	Tsig(SB);c6:O	Tbnd(SB);c7:
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,S;C	124a,T;C	76a,Z;A	E,X;A	G,P
A	m+0(FP),E
C	l3+20(FP),G
c8:C	X,72a;C	g,68a;I	g,X,l;AJ$1,l,$31,l;C	l,220a;I	l<<2,T,q;D	q,q;C(P)(q),q;AQ$31,q,c9;I$4,Z,s;D	s,s;C(P)(s),P;I	q,P,P;R	ca;c9:I$12,Z,s;D	s,s;C(P)(s),s;AB$2147483647,q,q;I	s,q,P;ca:A	F,H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,cb;C	68a,g;D	220a,E;R	cc;cb:W	E,cd;D	220a,J;I$1,J,g;C	72a,E;cc:Q	g,E;AR	c7;A	F,E
C	l0+8(FP),H
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,S;A	G,P;A	f,K
C	l3+20(FP),G
R	a3;cd:C	76a,E;D	220a,H;ce:
C	l1+12(FP),J
I$8,J,L;D	L,L;C(G)(L),L;W	L,cg;I	H<<1,L,J;D	J,J;AG(G)(J),J;I$32,E,L;D	L,L;C(G)(L),L;Q	L,J;An	cf;I$28,E,P;D	P,P;C(G)(P),P;U	L,J,L;I	P,L,J;cf:AO$1610612736,J,J;R	ch;cg:I$12,J,L;D	L,L;C(G)(L),L;I	H<<2,L,L;D	L,L;C(G)(L),J;ch:
C	l4+24(FP),K
I$12,K,X;D	X,X;C	J,(G)(X);A	F,E
C	l0+8(FP),H
A	K,J
C	l5+28(FP),L
C	104a,S;A	G,P;A$1,K
C	l3+20(FP),G
R	a3;ci:
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,S;C	176a,X;C	100a,Z;C	172a,g;A	E,T;A	G,P
A	m+0(FP),E
C	l3+20(FP),G
cj:C	T,84a;C	l,80a;I	l,T,q;AB$-2,q,s;I	X,s,s;D	s,s;AG(P)(s),s;Q	g,s;Aj	ck;I$4,Z,r;D	r,r;C(P)(r),P;I	s,P,P;R	cl;ck:I$12,Z,r;D	r,r;C(P)(r),r;I	s,r,s;U	g,s,P;cl:AJ$1,q,$31,G;C	G,220a;A	F,H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;AU$31,E,cm;C	80a,l;D	220a,E;R	cn;cm:W	E,co;D	220a,J;I$1,J,l;C	84a,E;cn:Q	l,E;AR	ci;A	F,E
C	l0+8(FP),H
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,S;A	G,P;A	f,K
C	l3+20(FP),G
R	a3;co:C	100a,E;D	220a,H;R	ce

TEXT ·Fn32584(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;A	K,H;A$25857320,K;A$25857404,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn15043(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a8;N	E,a0;A	f,H;R	a7;a0:A	32(J),G
C	l0+8(FP),L
I$8,L,P;D	P,P;AG(G)(P),P;A	P,S;AU$0,S,a1;I$8,E,H;D	H,H;AG(G)(H),H;AQ$0,H,a4;A	f,H;R	a7;a1:I$8,E,S;D	S,S;AG(G)(S),S;AU$0,S,a2;A	f,H;R	a7;a2:I$12,L,X;D	X,X;C(G)(X),X;I$12,E,T;D	T,T;C(G)(T),T;Ac	P,Z;AJ$5,Z,$27,g;Ac	S,S;AJ$5,S,$27,l;Q$0,Z;AF	LT,X,g,X;Q$0,S;AF	LT,T,l,T;Q	X,T;AA	a3;A	f,H;R	a7;a3:C	E,68a;I$20,E,T;D	T,T;C(G)(T),T;AB$2,S,S;I$20,L,Z;D	Z,Z;C(G)(Z),G;AB$2,P,P;I	X,X,F;I$10,E,X;I$10,L,L;Q$0,S;AF	NE,X,T,K;Q$0,P;AF	NE,L,G,H;A	J,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E;N	E,a6
A	m+0(FP),H
A	32(H),G;C	68a,E
C	l0+8(FP),L
a4:I$68,L,H;D	H,H;Y(G)(H),H;I$68,E,K;D	K,K;Y(G)(K),K;Q	H,K;AA	a5;A	f,H;R	a7;a5:I$69,L,H;D	H,H;Y(G)(H),H;I$69,E,K;D	K,K;Y(G)(K),K;Q	H,K;AT	EQ,H;R	a7;a6:A	f,H;a7:A	H,E
C E,r0+16(FP)
d(c)
a8:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn32667(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;AB$1536,K,G;Q$1536,G;j	a0;A$384,G;R	a5;a0:AU$10,K,a1;A$224,G;R	a5;a1:AB$768,K,G;Q$768,G;j	a2;A$368,G;R	a5;a2:AU$9,K,a3;A$376,G;R	a4;a3:A$216,G;a4:AU$8,K,a5;A$208,G;a5:AQ$31,F,a6;A	32(E),K;I	H,G,G;I$4,G,J;D	J,J;C(K)(J),J;D	G,G;C(K)(G),G;U	G,J,J;Q	J,F;An	a7;a6:O Hp25(SB);R	ab;a7:I	G,F,F;I$12,H,G;D	G,G;C(K)(G),G;I$8,H,J;D	J,J;Ac(K)(J),J;AJ$5,J,$27,L;Q$0,J;AF	LT,G,L,G;Q	F,G;At	a9;I$20,H,G;D	G,G;C(K)(G),G;AU$1,J,a8;I$10,H,G;a8:I	F<<1,G,H;D	H,H;AG(K)(H),H;R	aa;a9:A$65535,H;aa:AB$65535,H,E
C E,r0+24(FP)
d(c)
ab:R	ab

TEXT ·Fn32691(SB),$128-24
M
A m+0(FP),E
C l0+8(FP),H
t l1+16(FP),F0
C	80(E),K;U$64,K,F;A	32(E),G;C	F,80(E);Aa$(0.0),F0;AR	a0;I$8,H,F;D	F,F;A$65810,J;C	J,(G)(F);A$9,F;R	a4;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,76a;C	F,72a;U$56,K,J;D	J,J;A	J,112a;A	f,(G)(J);U$60,K,J;D	J,J;k	f,(G)(J);U$48,K,J;D	J,J;A	J,104a;Ac	f,(G)(J);U$40,K,J;D	J,J;A	f,(G)(J);U$32,K,J;D	J,J;A	f,(G)(J);U$24,K,J;D	J,J;A	f,(G)(J);U$16,K,J;D	J,J;A	J,96a;A	f,(G)(J);U$8,K,K;D	K,K;A	K,88a;Ac	f,(G)(K);D	F,K;A$25855028,J;C	J,(G)(K);A	F,H;A E,8a;C H,16a;t F0,24a;O ·gcasmFwdFn32429(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn32434(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K;C	76a,F;U$52,F,G;D	G,G;U$20,F,J;D	J,J;A	112a,L;C(K)(L),P;C	f,(K)(L);C(K)(G),G;C(K)(J),J;I	G,J,L;U$1,L,L;AQ$31,L,a1;A	88a,S;Y(K)(S),S;Ak$2,L,X;D	L,L;A	96a,T;A(K)(T),T;U$1,G,Z;U	J<<2,X,J;I$1,L,L;A	f,H;R	a6;a1:A	f,H;R	a3;a2:
d(c)
a3:A	104a,F;Y(K)(F),F;AB$1,F,F
C	l0+8(FP),G
I$20,G,J;D	J,J;C	f,(K)(J);I$16,G,J;D	J,J;Ac	P,(K)(J);I$8,G,J;D	J,J;I$18,G,G;D	G,G;A	f,L;U	H,L,L;A	f,S;U	P,S,X;Ac	P,P;Q$0,F;AF	NE,L,H,F;A	F,80a;A	F,(K)(J);Q$0,P;AF	LE,X,f,F;Ac	F,(K)(G);C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn32393(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),G;A	80a,E;v$5,E;A$7,H;A$5,F;AF	EQ,H,F,H;v$1,E;A$6,E;AF	EQ,E,H,E
C	l0+8(FP),H
A	E,F;A	K,E;C	76a,K;a4:I$24,H,J;D	J,J;C	f,(G)(J);D	H,H;C	F,(G)(H);C	K,80(E)
d(c)
a5:U$1,Z,Z;U$4,J,J;A	X,H;a6:AU$0,S,a9;AU$31,Z,a7;A	f,X;R	ab;a7:Q	G,Z;An	a8;A	f,X;R	ab;a8:I	Z,T,X;D	X,X;Y(K)(X),X;R	ab;a9:Q$15,Z;At	aa;A	f,X;R	ab;aa:D	J,X;Aw	X,T,X;AB$15,X,X;ab:I	H,H,g;I	g<<2,g,g;U$1,L,L;D	X,X;k	X,X;I	g,X,X;v$0,L;AR	a5;A	X,H;R	a3

TEXT ·Fn32715(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;Q	H,K;AA	a9
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;D	H,G;C(F)(G),J;U$1,J,J;Q$1,J;AS	a0;I$4,H,J;D	J,J;C(F)(J),J;W	J,a0;D	J,L;C(F)(L),L;I$4,L,L;D	L,L;C(F)(L),F;AC	56(E),(L,P);v	P,F;AK	ab;I	F<<4,L,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	aa
C	K,l1+12(FP)
A	G,64a;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
A	64a,G;a0:D	K,J;C(F)(J),J;C	J,(F)(G);Q$1,J;j	a3;I$4,K,K;D	K,K;C(F)(K),G;N	G,a1;A	f,E;R	a8;a1:A	K,64a;A$2436,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;N	E,a2
C	l0+8(FP),H
A	f,E;R	a8;a2:A	64a,G;C(F)(G),F;A	E,H;A	K,E;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn31892(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),F
C	l0+8(FP),H
R	a8;a3:Q$2,J;j	a9;I$4,K,K;D	K,K;C(F)(K),G;N	G,a4;A	f,E;R	a8;a4:A	K,64a;A$84,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;N	E,a5
C	l0+8(FP),H
A	f,E;R	a8;a5:A	64a,G;C(F)(G),F;A	E,H;A	K,E;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn32905(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a7;a6:
d(c)
a7:A	32(F),F
C	l0+8(FP),H
a8:I$4,H,H;D	H,H;C	E,(F)(H);a9:
d(c)
aa:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Af$0

TEXT ·Fn32752(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;Q$34,E;AR	a0
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),J
D	J,L;C(G)(L),L;A$34,S;R	a3;a0:C	E,68a;I$12,E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),G
C	l0+8(FP),J
D	J,L;C(G)(L),H;N	E,a1;A	K,E;C	68a,S;A	H,L;R	a3;a1:I$8,H,P;D	P,P;C(G)(P),P;I$8,E,S;D	S,S;C	P,(G)(S);D	H,P;A(G)(P),P;D	E,S;A	P,(G)(S);I$8,J,P;D	P,P;Y(G)(P),S;W	S,a2;C	E,64a;A	L,80a;A	P,72a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;C	64a,E
A	m+0(FP),K
C	l0+8(FP),J
A	80a,L;A	72a,P;a2:A$1,S;k	S,(G)(P);I$4,J,P;D	P,P;C	68a,S;C	S,(G)(P);C	E,(G)(L);A	E,L;A	K,E;a3:I$60,J,P;D	P,P;C	S,(G)(P);I$60,J,F;A	L,H
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32738(SB)
A	m+0(FP),G
C	40(G),J;W	J,a5;a4:
d(c)
a5:A	32(G),E
C	l0+8(FP),H
I$80,H,H;D	H,H;C(E)(H),H;AU$0,H,a6;A$65808,H;R	a7;a6:W	H,a8;A$16,H;a7:
C	l2+16(FP),K
D	K,K;C	H,(E)(K);a8:
d(c)

TEXT ·Fn32793(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;An	aa
C	F,l2+16(FP)
A	32(E),P;U$48,L,S;C	S,80(E);I$16,H,S;D	S,S;Y(P)(S),S;W	S,a2;Q$1,S;AA	a1;Q$2,S;AA	a0;O Hp25(SB);R	ae;a0:I$40,H,S;D	S,S;C(P)(S),S;I$4,S,S;D	S,S;C(P)(S),P;Q$0,P;A$9844351,S;AF	NE,P,S,P;R	a3;a1:I$31,H,P;R	a3;a2:A$9844351,P;a3:
A	E,m+0(FP)
C	L,100a;U$36,L,H;A	P,K;A	f,F;A	f,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn34401(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a6;C	E,104a;A	E,H;A$1,K
C	l2+16(FP),F
A	L,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32780(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;C	E,108a;A	G,E;C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K
C	l2+16(FP),F
D	F,F;C(K)(F),K;Q$0,K;Ad	a4;A	f,H;R	a9;a4:A	F,112a;A$20,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;N	E,a8;A	112a,G;A$7,J;C	J,(F)(G);C	108a,E;N	E,a5;A	K,E;A	f,H;R	a9;a5:D	E,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),F;AC	56(K),(G,J);v	J,F;AK	ad;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),H;v	H,F;j	ac;A(n),F;A	E,H;A	K,E;O(F)
A	m+0(FP),K
C	40(K),F;W	F,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:A	K,E;A	f,H;R	a9;a8:I$12,E,H;D	H,H;C	f,(F)(H);I$4,E,H;D	H,H;A	f,(F)(H);I$16,E,H;D	H,H;C	108a,G;C	G,(F)(H);D	E,H;A$25862108,G;C	G,(F)(H);I$8,E,H;D	H,H;C(F)(H),G;I$1,G,G;C	G,(F)(H);A	E,H;A	K,E;a9:C	100a,K;C	K,80(E);A	H,E
C E,r0+24(FP)
d(c)
aa:O Hp25(SB);ab:Af$0;R	ab;ac:A	F,E;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn32844(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,F;A$25863604,G;C	G,(K)(F);I$168,H,F;D	F,F;C(K)(F),F;W	F,a0;U$4,F,G;D	G,J;C(K)(J),K;W	K,a5;C	F,68a;C	G,60a;I	K<<6,F,K;U$64,K,K;R	a7;a0:I$164,H,F;D	F,F;C(K)(F),F;W	F,a1;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),H
a1:I$160,H,F;D	F,F;C(K)(F),F;W	F,a2;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),H
a2:I$156,H,F;D	F,F;C(K)(F),K;W	K,a3;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),H
a3:I$76,H,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),K
I$12,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,a4
C	l0+8(FP),E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),H
R	a0;a6:C	64a,G;U$64,G,G;A	K,E;A	G,K;a7:C	K,64a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;C	68a,F;Q	F,E;j	a6;A	K,E;C	60a,G;R	a5

TEXT ·Fn3287(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a8;a0:
A	E,m+0(FP)
A	32(E),J;U$32,G,G;C	G,80(E);I$8,H,G;D	G,G;Y(J)(G),G;Q$8,G;j	a3;I$8,K,G;D	G,G;Y(J)(G),G;Q$8,G;j	a3;D	H,G;C(J)(G),G;I$20,G,L;D	L,L;C(J)(L),L;I$96,L,L;D	L,L;C(J)(L),L;D	K,P;C(J)(P),P;I$20,P,S;D	S,S;C(J)(S),S;I$96,S,S;D	S,S;C(J)(S),S;Q	L,S;j	a3;U$8,G,G;D	G,G;C(J)(G),H;W	H,a1;U$8,P,G;D	G,G;C(J)(G),K;W	K,a1;D	H,F;C(J)(F),F;I$12,F,F;D	F,F;C(J)(F),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	a6;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a4;W	E,a2;A	f,E;R	a5;a1:A	f,H;A$9007504,K;A	f,F;A E,8a;V(H,K),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;A	G,F;a2:A$1,E;R	a5;a3:A E,8a;V(H,K),16a;O ·gcasmFwdFn13586(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn32989(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ac;a0:A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;U$4,F,F;D	F,F;C(G)(F),F;I$4,F,F;D	F,F;C(G)(F),F;D	K,J;C(G)(J),J;U$4,J,J;D	J,J;C(G)(J),J;I$4,J,J;D	J,J;C(G)(J),J;Q	F,J;AA	a1;A	f,H;R	a9;a1:I$4,H,F;D	F,F;C(G)(F),F;I$4,K,J;D	J,J;C(G)(J),J;Q	F,J;AA	a2;A	f,H;R	a9;a2:I$8,H,F;D	F,F;C(G)(F),F;I$8,K,J;D	J,J;C(G)(J),J;Q$0,F;AT	EQ,F;Q$0,J;AT	NE,J;Q	J,F;j	a3;A	f,H;R	a9;a3:I$12,K,F;D	F,F;I$12,H,J;D	J,J;C(G)(F),F;C(G)(J),J;W	J,a6;D	J,L;C(G)(L),L;I$12,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	ab;I	G<<4,L,G;AC(G),(G,n);A	Ty0(SB),L;v	L,G;j	aa
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(n),G;A	J,H;A	F,K;O(G)
A	m+0(FP),F
C	40(F),G;N	G,a5;W	E,a4;A	32(F),G;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
R	a7;a4:A	F,E;A	f,H;R	a9;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:W	F,a7;A	f,H;R	a9;a7:I$16,H,F;D	F,F;A(G)(F),F;I$16,K,J;D	J,J;A(G)(J),J;v	F,J;AA	a8;A	f,H;R	a9;a8:I$24,H,H;D	H,H;C(G)(H),H;I$24,K,K;D	K,K;C(G)(K),K;Q	H,K;AT	EQ,H;a9:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
d(c)
aa:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:Af$0;R	ac

TEXT ·Fn33032(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C	K,F;U	F->8,H,F;AB$127,K,G;AJ$40,K,$8,K;BE	F,K,G,K;C	K,52a;U$2,K,E;A$254,H;W H,gcasmdivs60;AD$1,H;AA gcasmdivs60;BF H,E,E;B gcasmdivd60;gcasmdivs60:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd60:C	E,48a
A	l1+16(FP),K
AJ$48,K,$8,F;I	E,F,F;C	F,44a;AU$7,K,a0;U$4,F,E;A$251,H;W H,gcasmdivs96;AD$1,H;AA gcasmdivs96;BF H,E,E;B gcasmdivd96;gcasmdivs96:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd96:C	44a,K;A$251,F;Ay	E,K,F,K;U$4,K,K;Ak$16,K,K;I$262144,K,K;R	a1;a0:U$2,F,E;A$254,H;W H,gcasmdivs136;AD$1,H;AA gcasmdivs136;BF H,E,E;B gcasmdivd136;gcasmdivs136:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd136:Ak$8,E,K;U	E<<1,K,K;C	44a,F;U	K,F,K;U$2,K,K;Ak$16,K,K;I$131072,K,K;a1:
A	l1+16(FP),H
Aw$32,H,H;AB$-16777216,H,H;I	E<<24,H,H;C	48a,F;Ak$8,F,G;U	F<<1,G,F;C	52a,G;U	F,G,F;U$2,F,F;Ak$8,F,F;I$512,F,F;AO	F,K,K;AO	K,H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn33136(SB),$96-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;Q$2,K;AR	a9;W	K,a6;Q$1,K;AA	a0;Q$2,K;j	aa;I$24,H,E;D	E,E;A(F)(E),E;Al	E,F0
t F0,r0+16(FP)
d(c)
a0:I$48,H,K;D	K,K;C(F)(K),K;W	K,a5;I$40,H,H;D	H,H;A(F)(H),H;Ah	K,F1;Al	H,F2;t	F2,72a;t$(10.0),F0;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);t 32a,F0;t	72a,F2;BA	F0,F2,F2;Aa	F2,F2;AA	a1;A	f,E;R	a4;a1:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F2;AS	a2;A$-2147483648,E;R	a4;a2:t	·gcf64_41e0000000000000(SB),F1;Aa	F2,F1;AS	a3;A$2147483647,E;R	a4;a3:Av	F2,E;a4:C	E,E;Al	E,F1;R	a7;a5:I$40,H,E;D	E,E;A(F)(E),E;Al	E,F0
t F0,r0+16(FP)
d(c)
a6:I$8,H,K;D	K,K;I$48,H,H;D	H,H;t(F)(K),F2;C(F)(H),H;N	H,a8;t	F2,F1;a7:t	F1,F0
t F0,r0+16(FP)
d(c)
a8:t	F2,80a;Ah	H,F1;t$(10.0),F0;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);t 32a,F0;t	80a,F2;BA	F0,F2,F0
t F0,r0+16(FP)
d(c)
a9:Q$4,K;Ad	ad;Q$6,K;AA	ac;Q$7,K;AA	ab;aa:O Hp25(SB);R	af;ab:I$48,H,E;D	E,E;C(F)(E),E;Ah	E,F0
t F0,r0+16(FP)
d(c)
ac:I$48,H,E;D	E,E;C(F)(E),E;Ah	E,F0
t F0,r0+16(FP)
d(c)
ad:Q$3,K;j	ae;I$32,H,E;D	E,E;A(F)(E),E;Al	E,F0
t F0,r0+16(FP)
d(c)
ae:I$16,H,E;D	E,E;C(F)(E),E;Ah	E,F0
t F0,r0+16(FP)
d(c)
af:R	af

TEXT ·Fn33172(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),J;C	96(E),L;U	L,J,L;Q$65536,L;Aj	a0;O Hp25(SB);R	ae;a0:A	32(E),L;U$48,J,P;C	P,80(E);D	H,P;C(L)(P),P;I$24,P,P;D	P,P;C(L)(P),L;AC	56(E),(P,S);v	S,L;AK	ad;I	L<<4,P,L;AC(L),(L,n);A	Ty5(SB),P;v	P,L;j	ac
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l3+20(FP)
C	J,76a;A(n),J;A	G,F;O(J)
A	m+0(FP),G
C	40(G),J;N	J,a7;N	E,a1;A	f,E;R	a9;a1:C	76a,K;U$36,K,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn34399(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;A	32(K),F
C	l1+12(FP),H
D	H,G;C(F)(G),G;I$44,G,G;D	G,G;C(F)(G),F;AC	56(K),(G,J);v	J,F;AK	ab;I	F<<4,G,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	aa;C	E,92a;A(n),F;A	E,G;A	K,E;A	G,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a7;C	92a,H
C	l3+20(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn33805(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;A	32(F),K
C	l3+20(FP),G
D	G,G;C(K)(G),K;Q$0,K;AR	a2;C	E,88a;A	G,96a;A	F,E;A$64,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;N	E,a4;A	32(K),F;A	96a,G;A$7,J;C	J,(F)(G);C	88a,E;A	K,F;a2:N	E,a3;A	f,E;R	a6;a3:A	f,H;R	a5;a4:A	E,H;A	K,E;C	88a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33365(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;A	E,H;C	88a,E;a5:C	H,84a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn34825(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;A	E,F;C	84a,E;a6:C	E,80a;A	F,E;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a8;a7:A	f,E
C E,r0+24(FP)
d(c)
a8:A	K,G;C	80a,E;a9:C	76a,H;C	H,80(G)
C E,r0+24(FP)
d(c)
aa:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Af$0;R	ae

TEXT ·Fn33226(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;U$32,K,K;C	K,80(E);D	H,K;A$25879196,G;C	G,(F)(K);I$16,H,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn35846(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F
C	l0+8(FP),G
I$612,G,J;D	J,J;C(F)(J),H;W	H,a1;D	H,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),F;AC	56(E),(J,L);v	L,F;AK	a8;I	F<<4,J,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	a7;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),F
C	l0+8(FP),G
a1:I$616,G,J;D	J,J;C(F)(J),H;W	H,a2;D	H,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),F;AC	56(E),(J,L);v	L,F;AK	a6;I	F<<4,J,F;AC(F),(F,n);A	Ty1(SB),J;v	J,F;j	a5;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),G
a2:I$456,G,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$304,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$236,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$84,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$60,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35874(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$40,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35905(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;N	K,a3
C	l0+8(FP),K
I$20,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35896(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:C	80(K),H;I$32,H,H;C	H,80(K)
C	l0+8(FP),E
C E,r0+16(FP)
d(c)
a5:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn33262(SB),$112-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),P
A	32(E),S;C	80(E),X;U$256,X,T;C	T,80(E);D	P,Z;C(S)(Z),Z;Q$0,Z;AR	a5
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
C	P,l6+32(FP)
C	X,84a;C	T,92a;I$36,H,J;D	J,J;A	J,96a;C(S)(J),H;A	T,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn33244(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),L
C	l4+24(FP),F
Q	F,E;j	a2;Q$0,F;Ad	a0
C	l3+20(FP),G
C	92a,T;A	G,E;A	F,H;R	a9;a0:A	J,E;C	84a,X
C	l5+28(FP),L
R	a5;a1:A	f,E
C E,r0+40(FP)
d(c)
a2:
C	l5+28(FP),P
AD$1,P;j	a3;A	96a,P;C(L)(P),H;D	H,S;C(L)(S),S;I$16,S,S;D	S,S;C(L)(S),L;AC	56(J),(S,X);v	X,L;AK	a7;I	L<<4,S,L;AC(L),(E,n);A	Ty8(SB),L;v	L,E;j	a6;A(n),L;A	J,E
C	l3+20(FP),K
C	l6+32(FP),G
O(L)
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),L;R	a4;a3:A	P,E;a4:C	E,88a;A	96a,P;C(L)(P),H
C	l1+12(FP),K
C	l2+16(FP),F
A	E,G;A	J,E
C	l6+32(FP),J
A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn33231(SB)
A	m+0(FP),L
C	40(L),P;N	P,a1;A	L,E;C	84a,X;C	88a,L;a5:C	X,80(E);A	L,E
C E,r0+40(FP)
d(c)
a6:A	L,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:U$1,F,F;I$8,T,T;I$8,G,G;a9:D	G,P;A(L)(P),P;D	T,S;A(L)(S),S;v	P,S;j	aa;Q$1,F;j	a8;A	J,E;C	84a,X
C	l5+28(FP),L
R	a5;aa:A	H,F;R	a2

TEXT ·Fn33357(SB),$64-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
C	80(E),P;C	96(E),S;U	S,P,S;Q$65536,S;Aj	a0;O Hp25(SB);R	a9;a0:U$32,P,P;A	32(E),S;C	P,80(E);Q	K,J;AT	GE,P;Q$0,K;AT	GT,X;Ag	X,P;j	a1;D	L,H;C	f,(S)(H);A	f,H;R	a5;a1:I$16,H,P;D	P,P;C(S)(P),P;Q$0,P;AR	a3;I$8,H,P;D	P,P;C(S)(P),X;I$12,H,T;D	T,T;C(S)(T),Z;U	Z,X,X;Q	X,K;AR	a2;D	L,K;C	X,(S)(K);I$4,H,H;D	H,H;C(S)(H),H;C(S)(T),K;I	H,K,H;R	a5;a2:D	H,X;C(S)(X),X;I$24,X,X;D	X,X;C(S)(X),S;AC	56(E),(X,g);v	g,S;AK	a8;I	S<<4,X,S;AC(S),(S,n);A	Ty5(SB),X;v	X,S;j	a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
A	P,48a;A	T,40a;A(n),G;A	F,K;A	Z,F;O(G)
A	m+0(FP),G
C	40(G),J;N	J,a6;A	32(G),H;N	E,a4;A	G,E
C	l3+20(FP),G
C	l4+24(FP),J
C	l5+28(FP),L
A	H,S;a3:D	L,H;C	J,(S)(H);A	G,H;R	a5;a4:A	48a,K;C(H)(K),K;A	40a,F;C(H)(F),J
C	l5+28(FP),L
D	L,L;U	J,K,K;C	K,(H)(L)
C	l0+8(FP),K
I$4,K,K;D	K,K;C(H)(K),K;C(H)(F),H;I	K,H,H;A	G,E;a5:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+32(FP)
d(c)
a6:A	f,E
C E,r0+32(FP)
d(c)
a7:A	S,E;A	X,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Af$0;R	a9

TEXT ·Fn33376(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;D	F,F;C(G)(F),J;Q$0,J;AR	aa;C	K,K;v$7,K;AS	a9;A$·Fn33376_jt32(SB),E;D K,Ar;A(E)(Ar<<3),Ar;R(Ar);AV$0xD29C91FB;AV$0xF2BFDF3B;AV$0xF2C61CBB;R a0;AV$0xD29B809B;AV$0xF2BFDEDB;AV$0xF2D69CBB;R a1;AV$0xD2941D5B;AV$0xF2A545DB;AV$0xF2D05A1B;R a2;AV$0xD282F29B;AV$0xF2A543BB;AV$0xF2DFDA1B;R a3;AV$0xD284DD7B;AV$0xF2A5441B;AV$0xF2CFDA1B;R a4;AV$0xD296E6DB;AV$0xF2A542FB;AV$0xF2CDDA1B;R a5;AV$0xD289F89B;AV$0xF2A49CFB;AV$0xF2DB7A1B;R a6;AV$0xD287343B;AV$0xF2A49C9B;AV$0xF2CAFA1B;R a7;a0:A$2048,E;R	a8;a1:I$8,H,H;D	H,H;C(G)(H),H;I$16,H,H;D	H,H;Y(G)(H),H;AB$12,H,H;Q$0,H;A$20,H;A$21,K;AF	NE,H,K,E
C E,r0+24(FP)
d(c)
a2:I$8,H,H;D	H,H;C(G)(H),H;I$16,H,H;D	H,H;C(G)(H),H;AB$768,H,H;Q$512,H;A$24,K;A$25,F;AF	EQ,K,F,K;Q$0,H;A$16,H;AF	NE,K,H,E
C E,r0+24(FP)
d(c)
a3:A$1024,E;R	a8;a4:A$1,E;R	a8;a5:I$8,H,H;D	H,H;C(G)(H),H;I$16,H,H;D	H,H;C(G)(H),H;BH$12,H,$20,E
C E,r0+24(FP)
d(c)
a6:A$16,H;R	ab;a7:A$2,E;a8:I$8,H,H;D	H,H;C(G)(H),H;I$16,H,H;D	H,H;C(G)(H),H;AB	H,E,H;Q$0,H;A$17,H;A$16,K;AF	NE,H,K,H;R	ab;a9:A$1,H;C	H,(G)(F);A$-1,E
C E,r0+24(FP)
d(c)
aa:A$-1,H;ab:A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn33421(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	af;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;A$25881952,J;C	J,(G)(F);I$120,H,F;D	F,F;C(G)(F),F;W	F,a1;D	F,J;C(G)(J),J;I$4,J,J;D	J,J;C(G)(J),G;AC	56(E),(J,L);v	L,G;AK	ae;I	G<<4,J,G;AC(G),(G,n);A	Ty1(SB),J;v	J,G;j	ad;A(n),K;A	F,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),H
a1:I$124,H,F;D	F,F;C(G)(F),F;W	F,a2;D	F,J;C(G)(J),J;I$4,J,J;D	J,J;C(G)(J),G;AC	56(E),(J,L);v	L,G;AK	ac;I	G<<4,J,G;AC(G),(G,n);A	Ty1(SB),J;v	J,G;j	ab;A(n),K;A	F,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),H
a2:I$128,H,F;D	F,F;A	F,64a;C(G)(F),J;W	J,a3;D	J,L;C(G)(L),L;I$4,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	aa;I	G<<4,L,G;AC(G),(G,n);A	Ty1(SB),L;v	L,G;j	a9;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),H
A	64a,F;a3:I$132,H,J;D	J,J;C(G)(J),J;W	J,a4;D	J,L;C(G)(L),L;I$4,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,P);v	P,G;AK	a8;I	G<<4,L,G;AC(G),(G,n);A	Ty1(SB),L;v	L,G;j	a7;A(n),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),G
C	l0+8(FP),H
A	64a,F;a4:I$120,H,K;D	K,K;A	f,(G)(K);I$116,H,K;D	K,K;k	f,(G)(K);A	f,(G)(F);A E,8a;C H,16a;O ·gcasmFwdFn33564(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:A	f,E
C E,r0+16(FP)
d(c)
a6:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+16(FP)
d(c)
a7:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn33519(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;C	80(E),J;U$80,J,L;C	L,80(E);U$68,J,P;D	P,P;A$2,S;Ac	S,(G)(P);U$72,J,P;D	P,P;A$26254004,S;C	S,(G)(P);A	·_consts+1696(SB),P;AG(G)(P),P;W	P,a0;A$25882146,P;A	f,S;R	a5;a0:A	f,P;a1:
A	E,m+0(FP)
C	J,80a;U$4,J,F;D	F,F;C	P,(G)(F);U$8,J,F;D	F,F;A$25882144,P;C	P,(G)(F);A(G)(F),F;D	L,P;A	F,(G)(P);U$72,J,H;C	H,84a;A	L,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35561(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),L
C	l0+8(FP),P
I$320,P,S;D	S,S;C(L)(S),L;I$92,P,H;I$352,L,G
C	l1+12(FP),K
C	84a,F
C	l2+16(FP),J
A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn33517(SB)
A	m+0(FP),E
C	40(E),L;N	L,a2;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+24(FP)
d(c)
a3:C	80a,H;C	H,80(K)
C	l1+12(FP),E
C E,r0+24(FP)
d(c)
a4:I$2,P,P;a5:I$1,S,S;D	P,X;AG(G)(X),X;N	X,a4;A	S,P;R	a1

TEXT ·Fn3364(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;C	80(E),F;C	F,68a;U$16,F,G;C	G,76a;C	G,80(E);U$4,F,F;D	F,F;A	F,80a;C	f,(K)(F);A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),J
C	l0+8(FP),L
I$28,L,P;D	P,P;C(J)(P),H;I$24,L,P;D	P,P;Y(J)(P),P;A	·_consts+272(SB),S;C(J)(S),S;C	68a,X;U$12,X,T;D	T,T;C	S,(J)(T);C	76a,G;D	G,S;U$4,X,X;C	X,(J)(S);I$16,L,J;Q$8,P;AF	EQ,J,f,K;A$9242667,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;AD$1,E;AA	a3;A	32(J),K;A	80a,F;C(K)(F),F;D	F,F;C(K)(F),K;C	K,72a;U$16,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G;C	72a,J;U$8,J,J;D	J,J;C(G)(J),J;W	J,a0;I$140,J,H;D	H,H;Y(G)(H),H
C	l1+12(FP),K
I$8,K,F;D	F,F;A$4,J;C	J,(G)(F);D	K,K;AJ$5,H,$3,H;A	H,(G)(K);A	E,J;R	a3;a0:A	f,H;A$8684739,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:A	G,J;a3:C	68a,E;C	E,80(J)
d(c)

TEXT ·Fn3365(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;C	80(E),F;C	F,68a;U$16,F,G;C	G,76a;C	G,80(E);U$4,F,F;D	F,F;A	F,80a;C	f,(K)(F);A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),J
C	l0+8(FP),L
I$28,L,P;D	P,P;C(J)(P),H;I$24,L,P;D	P,P;Y(J)(P),P;A	·_consts+272(SB),S;C(J)(S),S;C	68a,X;U$12,X,T;D	T,T;C	S,(J)(T);C	76a,G;D	G,S;U$4,X,X;C	X,(J)(S);I$16,L,J;Q$8,P;AF	EQ,J,f,K;A$9242667,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;AD$1,E;AA	a3;A	32(J),K;A	80a,F;C(K)(F),F;D	F,F;C(K)(F),K;C	K,72a;U$16,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G;C	72a,J;U$8,J,J;D	J,J;C(G)(J),J;W	J,a0;I$141,J,H;D	H,H;AG(G)(H),H
C	l1+12(FP),K
I$8,K,F;D	F,F;A$4,J;C	J,(G)(F);D	K,K;AB$7,H,H;A	H,(G)(K);A	E,J;R	a3;a0:A	f,H;A$8684739,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:A	G,J;a3:C	68a,E;C	E,80(J)
d(c)

TEXT ·Fn33714(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;C	K,72a;U$16,K,K;C	K,80(E);A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K
C	l1+12(FP),F
I$4,F,G;D	G,G;AG(K)(G),K;Q$32,K;AK	a0;C	72a,F;A	E,J;R	a8;a0:A$28249164,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	72a,J;U$4,J,L;D	L,L;A	L,80a;C	f,(G)(L);U$4,J,F
C	l0+8(FP),H
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn33704(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;C	E,76a;A	32(G),K;A	·_consts+1704(SB),F;C(K)(F),H;A	80a,F;C(K)(F),K;C	K,68a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB);C	76a,E;N	E,a1;C	72a,F
A	m+0(FP),J
R	a8;a1:C	68a,J;Q$0,J;Ad	a2;C	72a,F
A	m+0(FP),J
R	a8;a2:
C	l2+16(FP),J
D	J,L;t	L,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;t	F0,L;Q$1,L;AA	a3;C	72a,F
A	m+0(FP),J
R	a8;a3:RBITW	J,J;CLZW	J,J;Q$6,J;At	a4;C	72a,F
A	m+0(FP),J
R	a8;a4:
A	m+0(FP),L
A	32(L),P;A	·_consts+1712(SB),S;I	J,S,J;D	J,J;Y(P)(J),J;I	J<<2,E,J;D	J,J;C(P)(J),J;N	J,a5;C	72a,F;A	L,J;R	a8;a5:C	72a,S;U$8,S,X;D	X,X;A	X,80a;C	J,(P)(X);U$8,S,F;A	L,E
C	l3+20(FP),H
A$1,K;A$-1,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35513(SB)
A	m+0(FP),J
C	40(J),L;W	L,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:A	32(J),H;A	80a,K;C(H)(K),K;C	72a,F;U$12,F,G;D	G,G;C	K,(H)(G);a8:C	F,80(J)
C	l3+20(FP),E
C E,r0+24(FP)
d(c)

TEXT ·Fn33715(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;C	K,72a;U$16,K,K;C	K,80(E);A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K
C	l1+12(FP),F
I$4,F,G;D	G,G;AG(K)(G),K;Q$32,K;AK	a0;C	72a,F;A	E,J;R	a8;a0:A$28249164,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),G;C	72a,J;U$4,J,L;D	L,L;A	L,80a;C	f,(G)(L);U$4,J,F
C	l0+8(FP),H
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn33703(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a6;C	E,76a;A	32(G),K;A	·_consts+1704(SB),F;C(K)(F),H;A	80a,F;C(K)(F),K;C	K,68a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB);C	76a,E;N	E,a1;C	72a,F
A	m+0(FP),J
R	a8;a1:C	68a,J;Q$0,J;Ad	a2;C	72a,F
A	m+0(FP),J
R	a8;a2:
C	l2+16(FP),J
D	J,L;t	L,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;t	F0,L;Q$1,L;AA	a3;C	72a,F
A	m+0(FP),J
R	a8;a3:RBITW	J,J;CLZW	J,J;Q$6,J;At	a4;C	72a,F
A	m+0(FP),J
R	a8;a4:
A	m+0(FP),L
A	32(L),P;A	·_consts+1712(SB),S;I	J,S,J;D	J,J;Y(P)(J),J;I	J<<2,E,J;D	J,J;C(P)(J),J;N	J,a5;C	72a,F;A	L,J;R	a8;a5:C	72a,S;U$8,S,X;D	X,X;A	X,80a;C	J,(P)(X);U$8,S,F;A	L,E
C	l3+20(FP),H
A$1,K;A$-1,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35513(SB)
A	m+0(FP),J
C	40(J),L;W	L,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:A	32(J),H;A	80a,K;C(H)(K),K;C	72a,F;U$12,F,G;D	G,G;C	K,(H)(G);a8:C	F,80(J)
C	l3+20(FP),E
C E,r0+24(FP)
d(c)

TEXT ·Fn33719(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
k(E),Ar;A$28249088,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),F
C	l0+8(FP),G
I$76,G,J;D	J,J;I$56,G,H;C	H,100a;C(F)(J),J;W	J,a0
C	l4+24(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn33689(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),F;a0:A	·_consts+1720(SB),K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),F
I$64,F,G;D	G,G;C(K)(G),G;W	G,a1;C	100a,H;A	G,K
C	l2+16(FP),F
C	l3+20(FP),G
A	G,J
C	l1+12(FP),L
C	l4+24(FP),P
A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;C P,40a;O ·gcasmFwdFn33691(SB)
A	m+0(FP),E
C	40(E),S;N	S,a2;A	32(E),K
C	l0+8(FP),F
a1:
C	l4+24(FP),G
D	G,G;C(K)(G),G;Q$0,G;AR	a3
C	l1+12(FP),G
I$12,G,J;D	J,J;I$8,G,G;D	G,G;C(K)(G),L;C(K)(J),H;A	f,(K)(G);W	H,a3
C	l2+16(FP),G
I$8,G,J;D	J,J;C(K)(J),J;I$4,G,G;D	G,G;Ac(K)(G),G;AJ$5,G,$27,P;Q$0,G;AF	LT,J,P,G
C	l3+20(FP),J
U	J,G,G;Q	G,L;AA	a5;I$52,F,F;D	F,F;Y(K)(F),F;N	F,a4;D	H,F;C(K)(F),F;I$4,F,F;D	F,F;C(K)(F),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),G;v	G,F;j	a6;A(n),K;O(K)
A	m+0(FP),K
C	40(K),K;W	K,a3;a2:A	f,E
C E,r0+32(FP)
d(c)
a3:A	f,E
C E,r0+32(FP)
d(c)
a4:A	H,E
C E,r0+32(FP)
d(c)
a5:A	H,E
C E,r0+32(FP)
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);Af$0

TEXT ·Fn33722(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;D	J,P;C(L)(P),S;Q$0,S;AR	a0;I$28,H,S;D	S,S;Y(L)(S),X;N	X,a0
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
A	P,80a;A$1,X;k	X,(L)(S);A	f,S;R	a2;a0:
d(c)
a1:I$4,H,H;I$1,S,S;a2:D	H,X;C(L)(X),X;N	X,a3;Q$5,S;At	a1;R	a0;a3:C	H,72a;C	X,68a;C	S,76a;A$12,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),J;W	E,a4;I$4,E,L;D	L,L
C	l2+16(FP),P
C	P,(J)(L);I$8,E,L;D	L,L
C	l1+12(FP),P
C	P,(J)(L);A	·_consts+1728(SB),L;C	76a,P;I	P,L,L;D	L,L;Y(J)(L),L;D	E,P;C	L,(J)(P)
C	l3+20(FP),H
A	E,F
C	l4+24(FP),G
A	K,E;C	68a,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn33687(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),K;A	80a,F;C(K)(F),K;C	K,64a;A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;C	64a,K;Q$0,K;AR	a0;C	76a,K;Q$6,K;AK	a0;A	32(E),L;C	72a,H
C	l2+16(FP),F
C	l3+20(FP),G
C	l4+24(FP),J
A	80a,P;A	K,S
C	l1+12(FP),K
R	a1;a4:A	80a,F;A$7,G;C	G,(J)(F);A	K,E;A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5
d(c)
a5:
d(c)

TEXT ·Fn33767(SB),$128-44
M
A m+0(FP),E
C l0+8(FP),H
t l1+16(FP),F0
C l2+24(FP),K
C l3+28(FP),F
C l4+32(FP),G
C l5+36(FP),J
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	bt;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
t	F0,l1+16(FP)
C	K,l2+24(FP)
C	F,l3+28(FP)
C	G,l4+32(FP)
C	J,l5+36(FP)
C	L,84a;A	32(E),P;U$16,L,S;C	S,72a;C	S,80(E);U$4,L,X;D	X,X;C	f,(P)(X);U$4,L,X;C	80(E),T;U$16,T,Z;C	Z,80(E);D	X,Z;C(P)(Z),g;Q$0,g;Ad	a1;A	f,X;R	a7;a1:t	·gcf64_4194997000000000(SB),F1;BI	F1,F0,F1;FRINTMD	F1,F1;t	·gcf64_41dfffffffc00000(SB),F2;Aa	F1,F2;AT	MI,g;t	·gcf64_c1e0000000000000(SB),F2;Aa	F2,F1;AT	MI,l;AO	l,g,g;W	g,a2;A$1,X;C	X,(P)(Z);A	f,X;R	a7;a2:Aa	F1,F1;AA	a3;A	f,P;R	a6;a3:Aa	F2,F1;AS	a4;A$-2147483648,P;R	a6;a4:t	·gcf64_41e0000000000000(SB),F2;Aa	F1,F2;AS	a5;A$2147483647,P;R	a6;a5:Av	F1,P;a6:C	T,80a;U$2,T,K;A	P,H;A	X,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32145(SB);C 32a,E
A	m+0(FP),G
A	32(G),P
C	l0+8(FP),H
C	l2+24(FP),K
C	l3+28(FP),F
C	l4+32(FP),G
C	l5+36(FP),J
C	84a,L;C	72a,S;C	80a,T
t	l1+16(FP),F0
A	E,X
A	m+0(FP),E
a7:C	T,80(E);I$80,H,T;D	T,T;C(P)(T),Z;Q	Z,X;Aj	a9;D	H,S;C(P)(S),S;I$28,S,S;D	S,S;C(P)(S),P;AC	56(E),(S,X);v	X,P;AK	bs;I	P<<4,S,P;AC(P),(P,n);A	Ty8(SB),S;v	S,P;j	br;A(n),L;A	J,G;O(L)
A	m+0(FP),J
C	40(J),L;N	L,a8;C	84a,L;A	E,H;A	J,E;R	bq;a8:A	f,E
C E,r0+40(FP)
d(c)
a9:I$84,H,Z;D	Z,Z;C(P)(Z),g;Q	g,X;Ad	aa;A	f,g;R	ay;aa:A	T,112a;C	X,76a;A	Z,104a;I$76,H,g;D	g,g;A	g,96a;C(P)(g),l;I$24,l,q;D	q,q;C(P)(q),q;W	q,at;Q$1,q;j	ag;I$16,l,q;D	q,q;C(P)(q),q;C	q,64a;I$4,l,l;D	l,l;C(P)(l),l;Q$0,q;AR	af;Ag$3,X;AA	ab;A	f,s;R	ae;ab:C	X,s;A$2748779070,r;BB	s,r,r;BC$38,r,z;U	s->63,z,z;A$100,u;Au	z,u,z;Q	z,X;AA	ac;A$12,s;R	ae;ac:BC$40,r,r;U	s->63,r,s;A$400,r;Au	s,r,s;Q	s,X;AA	ad;A	f,s;R	ae;ad:A$12,s;ae:I	l,s,G;A$25843488,J;I	J,G,G;D	G,G;k(P)(G),F;A	X,H;A	l,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	64a,G;Ak$3,G,J;U	G,J,G;I$7,G,G;Ah	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),E
A	32(E),G;A$1,H;R	ak;af:A	X,H;A	l,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	64a,G;Ak$3,G,J;U	G,J,G;U$7,G,G;D	G,G;Al	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),E
A	32(E),G;A	f,H;R	ak;ag:C	q,68a;I$4,l,s;D	s,s;I$8,l,l;D	l,l;C(P)(s),s;C(P)(l),P;Q$3,q;j	aj;Q$1,s;j	aj;Q$29,P;j	aj;Ag$3,X;AA	ah;A$28,P;R	aj;ah:C	X,P;A$2748779070,l;BB	P,l,l;BC$38,l,r;U	P->63,r,r;A$100,z;Au	r,z,r;Q	r,X;AA	ai;A$29,P;R	aj;ai:BC$40,l,l;U	P->63,l,l;A$400,r;Au	l,r,l;Q	l,X;A$28,l;A$29,r;AF	NE,l,r,P;aj:A	X,H;A	s,K;A	P,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	68a,G;Q$3,G;AT	EQ,G
A	m+0(FP),J
A	32(J),L;Al	E,F0;A	J,E;A	G,H;A	L,G;ak:A	96a,J;C(G)(J),L;I$12,L,L;D	L,L;C(G)(L),L;Aa	F0,F0;AA	al;A	f,P;R	ao;al:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	am;A$-2147483648,P;R	ao;am:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	an;A$2147483647,P;R	ao;an:Av	F0,P;ao:AD$5,P;An	ap;I$5,P,S;D	S,X;Aq$32,S,$32,S;A$613566757,T;BB	T,X,X;U	X,S,S;I	S>>1,X,S;Aw$34,S,S;R	aq;ap:A$-6,X;U	P,X,X;D	X,T;Aq$32,X,$32,X;A$613566757,Z;BB	Z,T,T;U	T,X,X;I	X>>1,T,X;MVN	X>>34,S;aq:U	S<<3,S,S;I	S,P,P;I$5,P,S;AD$5,P;A$7,P;AF	NE,S,P,S;U	S,L,L;Q$0,H;A$-7,S;AF	NE,S,P,P;W	H,ar;Q$0,L;AT	GT,S;R	as;ar:Q$0,L;AT	LT,S;as:Q$0,S;AF	NE,P,f,P;I	L,P,L;Ah	L,F1;As	F1,F0,F0;R	au;at:I$4,l,G;D	G,G;C(P)(G),K;I$8,l,G;D	G,G;C(P)(G),F;A	X,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E
A	m+0(FP),G
A	32(G),J;Al	E,F0;A	G,E;A	J,G;A	96a,J;au:C(G)(J),L;I$20,L,L;D	L,L;C(G)(L),L;C	72a,P;D	P,S;t	·gcf64_4194997000000000(SB),F1;BA	F1,F0,F0;Ah	L,F1;As	F0,F1,F0;t	F0,(G)(S);C(G)(J),L;I$28,L,L;D	L,L;C(G)(L),L;Q$2,L;AA	av
C	l2+24(FP),L
Ah	L,F1;BD	F1,F0,F0;t	F0,(G)(S);R	aw;av:
C	l2+24(FP),L
aw:C(G)(J),J;I$28,J,J;D	J,J;C(G)(J),J;W	J,ax
C	l0+8(FP),H
A	L,K
C	l3+28(FP),F
C	l5+36(FP),J
C	84a,L;A	P,S;C	76a,X;A	112a,T;A	104a,Z
t	l1+16(FP),F0
A	G,P;A$1,g
C	l4+32(FP),G
R	ay;ax:t(G)(S),F0
C	l3+28(FP),J
Ah	J,F1;BD	F1,F0,F0;t	F0,(G)(S)
C	l0+8(FP),H
A	L,K;A	J,F
C	l5+36(FP),J
C	84a,L;A	P,S;C	76a,X;A	112a,T;A	104a,Z
t	l1+16(FP),F0
A	G,P;A$1,g
C	l4+32(FP),G
ay:N	g,az;A	f,H;R	bq;az:D	S,S;t(P)(S),F1;Aa	F0,F1;BMI	b1;N	G,b0;Aa	F1,F0;AA	b1;b0:D	J,H;t	F1,(P)(H);A$1,H;R	bq;b1:I$1,X,G;C(P)(T),S;Q	G,S;Ad	b2;A	f,H;R	bq;b2:C(P)(Z),S;Q	G,S;Aj	b3;A	f,H;R	bq;b3:I$76,H,S;D	S,S;A	S,112a;C(P)(S),T;I$24,T,Z;D	Z,Z;C(P)(Z),Z;W	Z,bm;Q$1,Z;j	b9;I$16,T,Z;D	Z,Z;C(P)(Z),Z;C	Z,88a;I$4,T,T;D	T,T;C(P)(T),T;Q$0,Z;AR	b8;Ag$3,G;AA	b4;A	f,H;R	b7;b4:C	G,g;A$2748779070,l;BB	g,l,l;BC$38,l,q;U	g->63,q,q;A$100,s;Ay	s,X,q,q;AD$1,q;AA	b5;A$12,H;R	b7;b5:BC$40,l,l;U	g->63,l,g;A$400,l;Ay	l,X,g,X;AD$1,X;AA	b6;A	f,H;R	b7;b6:A$12,H;b7:I	T,H,J;A$25843488,L;I	L,J,J;D	J,J;k(P)(J),F;A	G,H;A	T,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	88a,G;Ak$3,G,J;U	G,J,G;I$7,G,G;Ah	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),G
A	32(G),J;A$1,E;R	bd;b8:A	G,H;A	T,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	88a,G;Ak$3,G,J;U	G,J,G;U$7,G,G;D	G,G;Al	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),G
A	32(G),J;A	f,E;R	bd;b9:C	Z,92a;I$4,T,g;D	g,g;I$8,T,T;D	T,T;C(P)(g),g;C(P)(T),P;Q$3,Z;j	bc;Q$1,g;j	bc;Q$29,P;j	bc;Ag$3,G;AA	ba;A$28,P;R	bc;ba:C	G,P;A$2748779070,T;BB	P,T,T;BC$38,T,l;U	P->63,l,l;A$100,q;Ay	q,X,l,l;AD$1,l;AA	bb;A$29,P;R	bc;bb:BC$40,T,T;U	P->63,T,T;A$400,l;Ay	l,X,T,X;AD$1,X;A$28,X;A$29,T;AF	NE,X,T,P;bc:A	G,H;A	g,K;A	P,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	92a,G;Q$3,G;AT	EQ,G
A	m+0(FP),J
A	32(J),L;Al	E,F0;A	G,E;A	J,G;A	L,J;bd:A	112a,H;C(J)(H),K;I$12,K,K;D	K,K;C(J)(K),K;Aa	F0,F0;AA	be;A	f,F;R	bh;be:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	bf;A$-2147483648,F;R	bh;bf:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	bg;A$2147483647,F;R	bh;bg:Av	F0,F;bh:AD$5,F;An	bi;I$5,F,L;D	L,P;Aq$32,L,$32,L;A$613566757,S;BB	S,P,P;U	P,L,L;I	L>>1,P,L;Aw$34,L,L;R	bj;bi:A$-6,P;U	F,P,P;D	P,S;Aq$32,P,$32,P;A$613566757,X;BB	X,S,S;U	S,P,P;I	P>>1,S,P;MVN	P>>34,L;bj:U	L<<3,L,L;I	L,F,F;I$5,F,L;AD$5,F;A$7,F;AF	NE,L,F,L;U	L,K,K;Q$0,E;A$-7,L;AF	NE,L,F,F;W	E,bk;Q$0,K;AT	GT,L;R	bl;bk:Q$0,K;AT	LT,L;bl:Q$0,L;AF	NE,F,f,F;I	K,F,K;Ah	K,F1;As	F1,F0,F0;R	bn;bm:I$4,T,J;D	J,J;C(P)(J),K;I$8,T,J;D	J,J;C(P)(J),F;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E
A	m+0(FP),G
A	32(G),J;Al	E,F0;A	112a,H;bn:C(J)(H),K;I$20,K,K;D	K,K;C(J)(K),K
C	l5+36(FP),F
D	F,F;t	·gcf64_4194997000000000(SB),F1;BA	F1,F0,F0;Ah	K,F1;As	F0,F1,F0;t	F0,(J)(F);C(J)(H),K;I$28,K,K;D	K,K;C(J)(K),K;Q$2,K;AA	bo
C	l2+24(FP),K
Ah	K,F1;BD	F1,F0,F0;t	F0,(J)(F);bo:C(J)(H),H;I$28,H,H;D	H,H;C(J)(H),H;W	H,bp;A	G,E;C	84a,L;A$1,H;R	bq;bp:t(J)(F),F0
C	l3+28(FP),H
Ah	H,F1;BD	F1,F0,F0;t	F0,(J)(F);A	G,E;C	84a,L;A$1,H;bq:C	L,80(E);A	H,E
C E,r0+40(FP)
d(c)
br:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);bs:O	Tbnd(SB);bt:R	bt

TEXT ·Fn33768(SB),$128-44
M
A m+0(FP),E
C l0+8(FP),H
t l1+16(FP),F0
C l2+24(FP),K
C l3+28(FP),F
C l4+32(FP),G
C l5+36(FP),J
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	bt;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
t	F0,l1+16(FP)
C	K,l2+24(FP)
C	F,l3+28(FP)
C	G,l4+32(FP)
C	J,l5+36(FP)
C	L,84a;A	32(E),P;U$16,L,S;C	S,72a;C	S,80(E);U$4,L,X;D	X,X;C	f,(P)(X);U$4,L,X;C	80(E),T;U$16,T,Z;C	Z,80(E);D	X,Z;C(P)(Z),g;Q$0,g;Ad	a1;A	f,X;R	a7;a1:t	·gcf64_4194997000000000(SB),F1;BI	F1,F0,F1;FRINTMD	F1,F1;t	·gcf64_41dfffffffc00000(SB),F2;Aa	F1,F2;AT	MI,g;t	·gcf64_c1e0000000000000(SB),F2;Aa	F2,F1;AT	MI,l;AO	l,g,g;W	g,a2;A$1,X;C	X,(P)(Z);A	f,X;R	a7;a2:Aa	F1,F1;AA	a3;A	f,P;R	a6;a3:Aa	F2,F1;AS	a4;A$-2147483648,P;R	a6;a4:t	·gcf64_41e0000000000000(SB),F2;Aa	F1,F2;AS	a5;A$2147483647,P;R	a6;a5:Av	F1,P;a6:C	T,80a;U$2,T,K;A	P,H;A	X,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32145(SB);C 32a,E
A	m+0(FP),G
A	32(G),P
C	l0+8(FP),H
C	l2+24(FP),K
C	l3+28(FP),F
C	l4+32(FP),G
C	l5+36(FP),J
C	84a,L;C	72a,S;C	80a,T
t	l1+16(FP),F0
A	E,X
A	m+0(FP),E
a7:C	T,80(E);I$84,H,T;D	T,T;C(P)(T),Z;Q	Z,X;Ad	a9;D	H,S;C(P)(S),S;I$32,S,S;D	S,S;C(P)(S),P;AC	56(E),(S,X);v	X,P;AK	bs;I	P<<4,S,P;AC(P),(P,n);A	Ty8(SB),S;v	S,P;j	br;A(n),L;A	J,G;O(L)
A	m+0(FP),J
C	40(J),L;N	L,a8;C	84a,L;A	E,H;A	J,E;R	bq;a8:A	f,E
C E,r0+40(FP)
d(c)
a9:I$80,H,Z;D	Z,Z;C(P)(Z),g;Q	g,X;Aj	aa;A	f,g;R	ay;aa:A	T,112a;C	X,76a;A	Z,104a;I$76,H,g;D	g,g;A	g,96a;C(P)(g),l;I$24,l,q;D	q,q;C(P)(q),q;W	q,at;Q$1,q;j	ag;I$16,l,q;D	q,q;C(P)(q),q;C	q,64a;I$4,l,l;D	l,l;C(P)(l),l;Q$0,q;AR	af;Ag$3,X;AA	ab;A	f,s;R	ae;ab:C	X,s;A$2748779070,r;BB	s,r,r;BC$38,r,z;U	s->63,z,z;A$100,u;Au	z,u,z;Q	z,X;AA	ac;A$12,s;R	ae;ac:BC$40,r,r;U	s->63,r,s;A$400,r;Au	s,r,s;Q	s,X;AA	ad;A	f,s;R	ae;ad:A$12,s;ae:I	l,s,G;A$25843488,J;I	J,G,G;D	G,G;k(P)(G),F;A	X,H;A	l,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	64a,G;Ak$3,G,J;U	G,J,G;I$7,G,G;Ah	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),E
A	32(E),G;A$1,H;R	ak;af:A	X,H;A	l,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	64a,G;Ak$3,G,J;U	G,J,G;U$7,G,G;D	G,G;Al	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),E
A	32(E),G;A	f,H;R	ak;ag:C	q,68a;I$4,l,s;D	s,s;I$8,l,l;D	l,l;C(P)(s),s;C(P)(l),P;Q$3,q;j	aj;Q$1,s;j	aj;Q$29,P;j	aj;Ag$3,X;AA	ah;A$28,P;R	aj;ah:C	X,P;A$2748779070,l;BB	P,l,l;BC$38,l,r;U	P->63,r,r;A$100,z;Au	r,z,r;Q	r,X;AA	ai;A$29,P;R	aj;ai:BC$40,l,l;U	P->63,l,l;A$400,r;Au	l,r,l;Q	l,X;A$28,l;A$29,r;AF	NE,l,r,P;aj:A	X,H;A	s,K;A	P,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	68a,G;Q$3,G;AT	EQ,G
A	m+0(FP),J
A	32(J),L;Al	E,F0;A	J,E;A	G,H;A	L,G;ak:A	96a,J;C(G)(J),L;I$12,L,L;D	L,L;C(G)(L),L;Aa	F0,F0;AA	al;A	f,P;R	ao;al:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	am;A$-2147483648,P;R	ao;am:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	an;A$2147483647,P;R	ao;an:Av	F0,P;ao:AD$5,P;An	ap;I$5,P,S;D	S,X;Aq$32,S,$32,S;A$613566757,T;BB	T,X,X;U	X,S,S;I	S>>1,X,S;Aw$34,S,S;R	aq;ap:A$-6,X;U	P,X,X;D	X,T;Aq$32,X,$32,X;A$613566757,Z;BB	Z,T,T;U	T,X,X;I	X>>1,T,X;MVN	X>>34,S;aq:U	S<<3,S,S;I	S,P,P;I$5,P,S;AD$5,P;A$7,P;AF	NE,S,P,S;U	S,L,L;Q$0,H;A$-7,S;AF	NE,S,P,P;W	H,ar;Q$0,L;AT	GT,S;R	as;ar:Q$0,L;AT	LT,S;as:Q$0,S;AF	NE,P,f,P;I	L,P,L;Ah	L,F1;As	F1,F0,F0;R	au;at:I$4,l,G;D	G,G;C(P)(G),K;I$8,l,G;D	G,G;C(P)(G),F;A	X,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E
A	m+0(FP),G
A	32(G),J;Al	E,F0;A	G,E;A	J,G;A	96a,J;au:C(G)(J),L;I$20,L,L;D	L,L;C(G)(L),L;C	72a,P;D	P,S;t	·gcf64_4194997000000000(SB),F1;BA	F1,F0,F0;Ah	L,F1;As	F0,F1,F0;t	F0,(G)(S);C(G)(J),L;I$28,L,L;D	L,L;C(G)(L),L;Q$2,L;AA	av
C	l2+24(FP),L
Ah	L,F1;BD	F1,F0,F0;t	F0,(G)(S);R	aw;av:
C	l2+24(FP),L
aw:C(G)(J),J;I$28,J,J;D	J,J;C(G)(J),J;W	J,ax
C	l0+8(FP),H
A	L,K
C	l3+28(FP),F
C	l5+36(FP),J
C	84a,L;A	P,S;C	76a,X;A	112a,T;A	104a,Z
t	l1+16(FP),F0
A	G,P;A$1,g
C	l4+32(FP),G
R	ay;ax:t(G)(S),F0
C	l3+28(FP),J
Ah	J,F1;BD	F1,F0,F0;t	F0,(G)(S)
C	l0+8(FP),H
A	L,K;A	J,F
C	l5+36(FP),J
C	84a,L;A	P,S;C	76a,X;A	112a,T;A	104a,Z
t	l1+16(FP),F0
A	G,P;A$1,g
C	l4+32(FP),G
ay:N	g,az;A	f,H;R	bq;az:D	S,S;t(P)(S),F1;Aa	F1,F0;BMI	b1;N	G,b0;AA	b1;b0:D	J,H;t	F1,(P)(H);A$1,H;R	bq;b1:U$1,X,G;C(P)(Z),S;Q	G,S;Ad	b2;A	f,H;R	bq;b2:C(P)(T),S;Q	G,S;Aj	b3;A	f,H;R	bq;b3:I$76,H,S;D	S,S;A	S,112a;C(P)(S),T;I$24,T,Z;D	Z,Z;C(P)(Z),Z;W	Z,bm;Q$1,Z;j	b9;I$16,T,Z;D	Z,Z;C(P)(Z),Z;C	Z,88a;I$4,T,T;D	T,T;C(P)(T),T;Q$0,Z;AR	b8;Ag$3,G;AA	b4;A	f,H;R	b7;b4:C	G,g;A$2748779070,l;BB	g,l,l;BC$38,l,q;U	g->63,q,q;A$100,s;Ay	s,X,q,q;Q$1,q;AA	b5;A$12,H;R	b7;b5:BC$40,l,l;U	g->63,l,g;A$400,l;Ay	l,X,g,X;Q$1,X;AA	b6;A	f,H;R	b7;b6:A$12,H;b7:I	T,H,J;A$25843488,L;I	L,J,J;D	J,J;k(P)(J),F;A	G,H;A	T,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	88a,G;Ak$3,G,J;U	G,J,G;I$7,G,G;Ah	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),G
A	32(G),J;A$1,E;R	bd;b8:A	G,H;A	T,K;A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	88a,G;Ak$3,G,J;U	G,J,G;U$7,G,G;D	G,G;Al	G,F0;Al	E,F1;As	F0,F1,F0
A	m+0(FP),G
A	32(G),J;A	f,E;R	bd;b9:C	Z,92a;I$4,T,g;D	g,g;I$8,T,T;D	T,T;C(P)(g),g;C(P)(T),P;Q$3,Z;j	bc;Q$1,g;j	bc;Q$29,P;j	bc;Ag$3,G;AA	ba;A$28,P;R	bc;ba:C	G,P;A$2748779070,T;BB	P,T,T;BC$38,T,l;U	P->63,l,l;A$100,q;Ay	q,X,l,l;Q$1,l;AA	bb;A$29,P;R	bc;bb:BC$40,T,T;U	P->63,T,T;A$400,l;Ay	l,X,T,X;Q$1,X;A$28,X;A$29,T;AF	NE,X,T,P;bc:A	G,H;A	g,K;A	P,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E;C	92a,G;Q$3,G;AT	EQ,G
A	m+0(FP),J
A	32(J),L;Al	E,F0;A	G,E;A	J,G;A	L,J;bd:A	112a,H;C(J)(H),K;I$12,K,K;D	K,K;C(J)(K),K;Aa	F0,F0;AA	be;A	f,F;R	bh;be:t	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AS	bf;A$-2147483648,F;R	bh;bf:t	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AS	bg;A$2147483647,F;R	bh;bg:Av	F0,F;bh:AD$5,F;An	bi;I$5,F,L;D	L,P;Aq$32,L,$32,L;A$613566757,S;BB	S,P,P;U	P,L,L;I	L>>1,P,L;Aw$34,L,L;R	bj;bi:A$-6,P;U	F,P,P;D	P,S;Aq$32,P,$32,P;A$613566757,X;BB	X,S,S;U	S,P,P;I	P>>1,S,P;MVN	P>>34,L;bj:U	L<<3,L,L;I	L,F,F;I$5,F,L;AD$5,F;A$7,F;AF	NE,L,F,L;U	L,K,K;Q$0,E;A$-7,L;AF	NE,L,F,F;W	E,bk;Q$0,K;AT	GT,L;R	bl;bk:Q$0,K;AT	LT,L;bl:Q$0,L;AF	NE,F,f,F;I	K,F,K;Ah	K,F1;As	F1,F0,F0;R	bn;bm:I$4,T,J;D	J,J;C(P)(J),K;I$8,T,J;D	J,J;C(P)(J),F;A	G,H;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn32143(SB);A 32a,E
A	m+0(FP),G
A	32(G),J;Al	E,F0;A	112a,H;bn:C(J)(H),K;I$20,K,K;D	K,K;C(J)(K),K
C	l5+36(FP),F
D	F,F;t	·gcf64_4194997000000000(SB),F1;BA	F1,F0,F0;Ah	K,F1;As	F0,F1,F0;t	F0,(J)(F);C(J)(H),K;I$28,K,K;D	K,K;C(J)(K),K;Q$2,K;AA	bo
C	l2+24(FP),K
Ah	K,F1;BD	F1,F0,F0;t	F0,(J)(F);bo:C(J)(H),H;I$28,H,H;D	H,H;C(J)(H),H;W	H,bp;A	G,E;C	84a,L;A$1,H;R	bq;bp:t(J)(F),F0
C	l3+28(FP),H
Ah	H,F1;BD	F1,F0,F0;t	F0,(J)(F);A	G,E;C	84a,L;A$1,H;bq:C	L,80(E);A	H,E
C E,r0+40(FP)
d(c)
br:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);bs:O	Tbnd(SB);bt:R	bt

TEXT ·Fn33777(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;Q	H,K;AA	a1;A	32(E),F;D	H,G;C(F)(G),G;U$4,G,G;D	G,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),G;D	K,J;C(F)(J),J;U$4,J,J;D	J,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),J;Q	G,J;j	a2;I$68,H,G;D	G,G;C(F)(G),G;I$68,K,J;D	J,J;C(F)(J),J;Q	G,J;j	a2;I$72,H,G;D	G,G;C(F)(G),G;I$72,K,J;D	J,J;C(F)(J),J;Q	G,J;j	a2;I$76,H,G;D	G,G;C(F)(G),G;I$76,K,J;D	J,J;C(F)(J),J;Q	G,J;j	a2;I$80,H,G;D	G,G;C(F)(G),G;I$80,K,J;D	J,J;C(F)(J),J;Q	G,J;j	a2;Q$0,G;Ad	a0;I$84,K,K;D	K,K;I$84,H,H;D	H,H;C(F)(K),K;C(F)(H),H;R	a4;a0:A$1,E
C E,r0+16(FP)
d(c)
a1:A$1,E
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:U$1,G,G;I$8,H,H;I$8,K,K;a4:D	H,J;t(F)(J),F0;D	K,J;t(F)(J),F1;Aa	F1,F0;j	a2;Q$1,G;j	a3;A$1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn3379(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;C	80(E),F;C	F,68a;U$16,F,G;C	G,76a;C	G,80(E);U$4,F,F;D	F,F;A	F,80a;C	f,(K)(F);A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),J
C	l0+8(FP),L
I$28,L,P;D	P,P;C(J)(P),H;I$24,L,P;D	P,P;Y(J)(P),P;A	·_consts+280(SB),S;C(J)(S),S;C	68a,X;U$12,X,T;D	T,T;C	S,(J)(T);C	76a,G;D	G,S;U$4,X,X;C	X,(J)(S);I$16,L,J;Q$8,P;AF	EQ,J,f,K;A$9242667,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;AD$1,E;AA	a3;A	32(J),K;A	80a,F;C(K)(F),F;D	F,F;C(K)(F),K;C	K,72a;U$16,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G;C	72a,J;U$8,J,J;D	J,J;C(G)(J),J;W	J,a0;I$232,J,H;D	H,H;t(G)(H),F0
C	l1+12(FP),H
I$8,H,K;D	K,K;A$5,F;C	F,(G)(K);D	H,H;t	F0,(G)(H);A	E,J;R	a3;a0:A	f,H;A$8684739,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:A	G,J;a3:C	68a,E;C	E,80(J)
d(c)

TEXT ·Fn33869(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C	80(E),L;C	96(E),P;U	P,L,P;A	32(E),S;Q$65536,P;Aj	a0;O Hp25(SB);R	ae;a0:U$16,L,P;C	P,80(E);N	J,a1;A	f,F;R	ab;a1:D	J,P;C(S)(P),X;Q$0,X;Ad	a2;A	f,F;R	ab;a2:Q$29,K;AF	LO,H,f,X;N	X,a3;A$1,H;C	H,(S)(P);A	f,F;R	ab;a3:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	L,64a;A	P,80a;A$25862280,K;A$25838992,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn15043(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	32(J),F;N	E,a4;A	80a,H;A$16,K;C	K,(F)(H);A	J,E;C	64a,L;A	f,F;R	ab;a4:D	E,G;C(F)(G),G;I$156,G,G;D	G,G;C(F)(G),F;AC	56(J),(G,L);v	L,F;AK	ad;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),H;v	H,F;j	ac;A(n),K;A	E,H;A	J,E;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:A	f,E
C E,r0+32(FP)
d(c)
a6:A	32(K),J;C	64a,L;U$4,L,P;D	P,P
C	l2+16(FP),S
C	S,(J)(P)
C	l1+12(FP),S
I	S<<6,E,S;I$12,S,X;D	X,X;C(J)(X),X;I$8,S,T;D	T,T;Ac(J)(T),T;AJ$5,T,$27,Z;A	80a,g;C(J)(g),l;Q$0,T;AF	LT,X,Z,F;Q$0,l;AR	aa
C	l3+20(FP),E
AQ$31,E,a9;AQ$0,T,a9;U$4,L,X;D	X,X;C(J)(X),H;W	E,a7;W	H,a9;a7:A	P,80a;Q$0,F;Ad	a8;Q	F,E;An	a8;I$20,S,Z;D	Z,Z;C(J)(Z),J;AB$2,T,T;I$10,S,S;Q$0,T;AF	NE,S,J,J;Q	H,J;AA	a8;A	X,72a;C	F,68a;A	K,E;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35776(SB)
A	m+0(FP),E
A	32(E),G;A	72a,J;C(G)(J),H
C	l3+20(FP),E
A	m+0(FP),K
C	68a,F;a8:
C	l4+24(FP),G
A	E,J;A	K,E;A	J,K;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35780(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;A	J,K;A	80a,P;A	L,J;A	E,F;C	64a,L;R	aa;a9:A$1,H;C	H,(J)(g);aa:C(J)(P),H;U$8,L,G;D	G,G;C	H,(J)(G);A	K,E;ab:C	L,80(E);A	F,E
C E,r0+32(FP)
d(c)
ac:A	F,E;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn33870(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a9;a0:A	32(E),J;U$16,G,L;C	L,80(E);I$272,H,L;D	L,L;C	K,(J)(L);I$260,H,L;D	L,L;A$68719476736,P;A	P,(J)(L);I$256,H,L;D	L,L;C	H,(J)(L);I$8,K,L;D	L,L;C(J)(L),L;U$4,G,P;D	P,P;C	f,(J)(P);D	L,P;C(J)(P),S;I$96,S,S;D	S,S;C(J)(S),J;AC	56(E),(S,X);v	X,J;AK	a8;I	J<<4,S,J;AC(J),(J,n);A	Ty5(SB),S;v	S,J;j	a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,36a;C	L,40a;A	P,48a;A(n),J;U$4,G,F;C	F,44a;A	L,H;A$5,K;O(J)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	32(G),J
C	l0+8(FP),L
I$276,L,P;D	P,P;C	E,(J)(P);A	48a,P;C(J)(P),S;I$96,S,S;D	S,S;C(J)(S),J;AC	56(G),(S,X);v	X,J;AK	a6;I	J<<4,S,J;AC(J),(E,n);A	Ty5(SB),H;v	H,E;j	a5;A(n),J;A	G,E;C	40a,H;A$1,K;C	44a,F;O(J)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	32(G),F
C	l0+8(FP),J
I$281,J,L;D	L,L;k	f,(F)(L);I$280,J,L;D	L,L;Q$20,E;AT	EQ,P;k	P,(F)(L);A	48a,L;C(F)(L),L;I$120,L,L;D	L,L;C(F)(L),F;AC	56(G),(L,P);v	P,F;AK	a4;I	F<<4,L,F;AC(F),(E,n);A	Ty0(SB),H;v	H,E;j	a3;A(n),F;A	G,E;C	40a,H;C	44a,K;O(F)
A	m+0(FP),F
C	40(F),G;W	G,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	32(F),H
C	l0+8(FP),K
I$284,K,G;D	G,G;C	E,(H)(G);C	36a,H;C	H,80(F);A	K,E
C E,r0+16(FP)
d(c)
a3:A	Ty2(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	J,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Af$0;R	a9

TEXT ·Fn33994(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;U$32,F,F;C	F,80(E);I$1108,H,F;D	F,F;Y(G)(F),F;W	F,a2;I$1104,H,F;D	F,F;C(G)(F),J;W	J,a2;I$1112,H,J;D	J,J;C(G)(J),L;Q$0,L;Ad	a2;A	F,80a;A	J,72a;A	f,K;A	f,P;R	a6;a0:O Hp25(SB);a1:Af$0;R	a1;a2:I$1104,H,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),F
I$1048,F,G;D	G,G;C(K)(G),H;W	H,a3;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),F
a3:I$4,F,H;A E,8a;C H,16a;O ·gcasmFwdFn33987(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;C	80(K),H;I$32,H,H;C	H,80(K)
C	l0+8(FP),E
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:I$4,K,K;a6:C(G)(F),S;I	S,K,S;D	S,S;C(G)(S),S;W	S,a7;D	S,L;C(G)(L),L;I$4,L,L;D	L,L;C(G)(L),G;AC	56(E),(L,X);v	X,G;AK	a9;I	G<<4,L,G;AC(G),(G,n);A	Ty1(SB),L;v	L,G;j	a8;C	K,68a;C	P,64a;A(n),K;A	S,H;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;A	72a,F;C(G)(F),L
C	l0+8(FP),H
C	68a,K;A	80a,F;A	72a,J;C	64a,P;a7:I$1,P,P;Q	P,L;AR	a5;R	a2;a8:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Af$0

TEXT ·Fn34008(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ag;a0:A	32(E),G;U$32,F,F;C	F,80(E);I$16,H,F;D	F,F;C(G)(F),J;I$12,H,L;D	L,L;Ac(G)(L),P;AJ$5,P,$27,S;Q$0,P;AF	LT,J,S,J;Q$0,J;Ad	a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;A	L,72a;A	f,J;R	a3;a1:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a2:
C	l0+8(FP),H
C	l1+12(FP),K
A	P,L;A	G,J;A	F,G;A	80a,F;a3:C	J,68a;C(G)(F),P;Ac(G)(L),S;AJ$5,S,$27,X;Q$0,S;AF	LT,P,X,P;Q	P,J;Am	a4;A$65535,T;R	a7;a4:I$24,H,X;D	X,X;C(G)(X),X;AU$1,S,a5;I$14,H,X;a5:I	J<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a7;AQ$10,T,a6;I$1,J,S;Q	S,P;AA	a7;I	S<<1,X,P;D	P,P;AG(G)(P),P;AB$64512,P,S;A$56320,X;Q	X,S;j	a7;I	T<<10,P,P;A$56613888,S;U	S,P,P;R	a8;a6:Q$0,J;Ad	a7;U$2,S,P;D	P,P;AG(G)(P),P;AB$64512,P,S;Q	g,S;j	a7;I	P<<10,T,P;A$56613888,S;U	S,P,T;a7:A	T,P;a8:C	P,64a;I$80,H,F;D	F,F;C(G)(F),H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33997(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ad;W	E,a9;A	32(F),G;D	E,J;C(G)(J),J;I$16,J,J;D	J,J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	af;I	G<<4,J,G;AC(G),(G,n);A	Ty6(SB),H;v	H,G;j	ae;A(n),G;A	E,H
C	l1+12(FP),K
A	F,E;O(G)
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;R	aa;a9:A	F,E
C	l1+12(FP),H
C	64a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;aa:C	64a,G;Q$65536,G;AK	ab;A$1,H;R	ac;ab:A$2,H;ac:C	68a,G;I	H,G,G;A	80a,J;C(F)(J),L;A	72a,P;Ac(F)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	G,L;AR	a2;R	a1;ad:
d(c)
ae:A	G,E;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn34009(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ag;a0:A	32(E),G;U$32,F,F;C	F,80(E);I$12,H,F;D	F,F;C(G)(F),J;I$8,H,L;D	L,L;Ac(G)(L),P;AJ$5,P,$27,S;Q$0,P;AF	LT,J,S,J;Q$0,J;Ad	a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;A	L,72a;A	f,J;R	a3;a1:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a2:
C	l0+8(FP),H
C	l1+12(FP),K
A	P,L;A	G,J;A	F,G;A	80a,F;a3:C	J,68a;C(G)(F),P;Ac(G)(L),S;AJ$5,S,$27,X;Q$0,S;AF	LT,P,X,P;Q	P,J;Am	a4;A$65535,T;R	a7;a4:I$20,H,X;D	X,X;C(G)(X),X;AU$1,S,a5;I$10,H,X;a5:I	J<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a7;AQ$10,T,a6;I$1,J,S;Q	S,P;AA	a7;I	S<<1,X,P;D	P,P;AG(G)(P),P;AB$64512,P,S;A$56320,X;Q	X,S;j	a7;I	T<<10,P,P;A$56613888,S;U	S,P,P;R	a8;a6:Q$0,J;Ad	a7;U$2,S,P;D	P,P;AG(G)(P),P;AB$64512,P,S;Q	g,S;j	a7;I	P<<10,T,P;A$56613888,S;U	S,P,T;a7:A	T,P;a8:C	P,64a;I$76,H,F;D	F,F;C(G)(F),H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33997(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ad;W	E,a9;A	32(F),G;D	E,J;C(G)(J),J;I$16,J,J;D	J,J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	af;I	G<<4,J,G;AC(G),(G,n);A	Ty6(SB),H;v	H,G;j	ae;A(n),G;A	E,H
C	l1+12(FP),K
A	F,E;O(G)
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;R	aa;a9:A	F,E
C	l1+12(FP),H
C	64a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;aa:C	64a,G;Q$65536,G;AK	ab;A$1,H;R	ac;ab:A$2,H;ac:C	68a,G;I	H,G,G;A	80a,J;C(F)(J),L;A	72a,P;Ac(F)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	G,L;AR	a2;R	a1;ad:
d(c)
ae:A	G,E;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn34010(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a0;A	32(E),G;U$32,F,F;C	F,80(E);I$80,H,F;D	F,F;C	K,(G)(F);I$16,H,J;D	J,J;C(G)(J),L;I$12,H,P;D	P,P;Ac(G)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q$0,L;Ad	a2
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,64a;A	J,56a;A	P,48a;A	f,K;R	a4;a0:O Hp25(SB);a1:Af$0;R	a1;a2:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a3:A	L,K;a4:C(G)(J),L;Ac(G)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	L,K;Am	a5;A$65535,T;R	a8;a5:I$24,H,X;D	X,X;C(G)(X),X;AU$1,S,a6;I$14,H,X;a6:I	K<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a8;AQ$10,T,a7;I$1,K,S;Q	S,L;AA	a8;I	S<<1,X,L;D	L,L;AG(G)(L),L;AB$64512,L,S;A$56320,X;Q	X,S;j	a8;I	T<<10,L,L;A$56613888,S;U	S,L,L;R	a9;a7:Q$0,K;Ad	a8;U$2,S,L;D	L,L;AG(G)(L),L;AB$64512,L,S;Q	g,S;j	a8;I	L<<10,T,L;A$56613888,S;U	S,L,T;a8:A	T,L;a9:C(G)(F),S;I$1110,S,X;D	X,X;AG(G)(X),X;U	X,L,X;AU$31,X,aa;A	f,X;R	ac;aa:I$1112,S,T;D	T,T;C(G)(T),T;Q	X,T;AR	ab;A	f,X;R	ac;ab:I$1104,S,T;D	T,T;C(G)(T),T;I	X<<2,T,X;D	X,X;C(G)(X),X;ac:W	X,ad;D	X,T;C(G)(T),T;I$24,T,T;D	T,T;C(G)(T),G;AC	56(E),(T,Z);v	Z,G;AK	ai;I	G<<4,T,G;AC(G),(G,n);A	Ty6(SB),T;v	T,G;j	ah;C	L,40a;C	K,44a;A(n),F;A	X,H;A	S,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,ag;A	32(E),G
C	l0+8(FP),H
C	44a,K;A	64a,F;A	56a,J;C	40a,L;A	48a,P;ad:Q$65536,L;AK	ae;A$1,L;R	af;ae:A$2,L;af:I	L,K,L;C(G)(J),S;Ac(G)(P),X;AJ$5,X,$27,T;Q$0,X;AF	LT,S,T,S;Q	L,S;AR	a3;R	a2;ag:
d(c)
ah:A	G,E;A	T,H;A	Ty2(SB),K;O	Tsig(SB);ai:O	Tbnd(SB);Af$0

TEXT ·Fn34026(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ag;a0:A	32(E),G;U$32,F,F;C	F,80(E);I$20,H,F;D	F,F;C(G)(F),J;I$16,H,L;D	L,L;Ac(G)(L),P;AJ$5,P,$27,S;Q$0,P;AF	LT,J,S,J;Q$0,J;Ad	a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;A	L,72a;A	f,J;R	a3;a1:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a2:
C	l0+8(FP),H
C	l1+12(FP),K
A	P,L;A	G,J;A	F,G;A	80a,F;a3:C	J,68a;C(G)(F),P;Ac(G)(L),S;AJ$5,S,$27,X;Q$0,S;AF	LT,P,X,P;Q	P,J;Am	a4;A$65535,T;R	a7;a4:I$28,H,X;D	X,X;C(G)(X),X;AU$1,S,a5;I$18,H,X;a5:I	J<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a7;AQ$10,T,a6;I$1,J,S;Q	S,P;AA	a7;I	S<<1,X,P;D	P,P;AG(G)(P),P;AB$64512,P,S;A$56320,X;Q	X,S;j	a7;I	T<<10,P,P;A$56613888,S;U	S,P,P;R	a8;a6:Q$0,J;Ad	a7;U$2,S,P;D	P,P;AG(G)(P),P;AB$64512,P,S;Q	g,S;j	a7;I	P<<10,T,P;A$56613888,S;U	S,P,T;a7:A	T,P;a8:C	P,64a;I$76,H,F;D	F,F;C(G)(F),H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33996(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ad;W	E,a9;A	32(F),G;D	E,J;C(G)(J),J;I$20,J,J;D	J,J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	af;I	G<<4,J,G;AC(G),(G,n);A	Ty6(SB),H;v	H,G;j	ae;A(n),G;A	E,H
C	l1+12(FP),K
A	F,E;O(G)
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;R	aa;a9:A	F,E
C	l1+12(FP),H
C	64a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;aa:C	64a,G;Q$65536,G;AK	ab;A$1,H;R	ac;ab:A$2,H;ac:C	68a,G;I	H,G,G;A	80a,J;C(F)(J),L;A	72a,P;Ac(F)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	G,L;AR	a2;R	a1;ad:
d(c)
ae:A	G,E;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn34027(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ag;a0:A	32(E),G;U$32,F,F;C	F,80(E);I$16,H,F;D	F,F;C(G)(F),J;I$12,H,L;D	L,L;Ac(G)(L),P;AJ$5,P,$27,S;Q$0,P;AF	LT,J,S,J;Q$0,J;Ad	a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;A	L,72a;A	f,J;R	a3;a1:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a2:
C	l0+8(FP),H
C	l1+12(FP),K
A	P,L;A	G,J;A	F,G;A	80a,F;a3:C	J,68a;C(G)(F),P;Ac(G)(L),S;AJ$5,S,$27,X;Q$0,S;AF	LT,P,X,P;Q	P,J;Am	a4;A$65535,T;R	a7;a4:I$24,H,X;D	X,X;C(G)(X),X;AU$1,S,a5;I$14,H,X;a5:I	J<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a7;AQ$10,T,a6;I$1,J,S;Q	S,P;AA	a7;I	S<<1,X,P;D	P,P;AG(G)(P),P;AB$64512,P,S;A$56320,X;Q	X,S;j	a7;I	T<<10,P,P;A$56613888,S;U	S,P,P;R	a8;a6:Q$0,J;Ad	a7;U$2,S,P;D	P,P;AG(G)(P),P;AB$64512,P,S;Q	g,S;j	a7;I	P<<10,T,P;A$56613888,S;U	S,P,T;a7:A	T,P;a8:C	P,64a;I$72,H,F;D	F,F;C(G)(F),H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn33996(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ad;W	E,a9;A	32(F),G;D	E,J;C(G)(J),J;I$20,J,J;D	J,J;C(G)(J),G;AC	56(F),(J,L);v	L,G;AK	af;I	G<<4,J,G;AC(G),(G,n);A	Ty6(SB),H;v	H,G;j	ae;A(n),G;A	E,H
C	l1+12(FP),K
A	F,E;O(G)
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;R	aa;a9:A	F,E
C	l1+12(FP),H
C	64a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,ad;A	32(E),F;aa:C	64a,G;Q$65536,G;AK	ab;A$1,H;R	ac;ab:A$2,H;ac:C	68a,G;I	H,G,G;A	80a,J;C(F)(J),L;A	72a,P;Ac(F)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	G,L;AR	a2;R	a1;ad:
d(c)
ae:A	G,E;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn34032(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a0;A	32(E),G;U$32,F,F;C	F,80(E);I$76,H,F;D	F,F;C	K,(G)(F);I$20,H,J;D	J,J;C(G)(J),L;I$16,H,P;D	P,P;Ac(G)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q$0,L;Ad	a2
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,64a;A	J,56a;A	P,48a;A	f,K;R	a4;a0:O Hp25(SB);a1:Af$0;R	a1;a2:C	80(E),H;I$32,H,H;C	H,80(E)
d(c)
a3:A	L,K;a4:C(G)(J),L;Ac(G)(P),S;AJ$5,S,$27,X;Q$0,S;AF	LT,L,X,L;Q	L,K;Am	a5;A$65535,T;R	a8;a5:I$28,H,X;D	X,X;C(G)(X),X;AU$1,S,a6;I$18,H,X;a6:I	K<<1,X,S;D	S,T;AG(G)(T),T;AB$63488,T,Z;A$55296,g;Q	g,Z;j	a8;AQ$10,T,a7;I$1,K,S;Q	S,L;AA	a8;I	S<<1,X,L;D	L,L;AG(G)(L),L;AB$64512,L,S;A$56320,X;Q	X,S;j	a8;I	T<<10,L,L;A$56613888,S;U	S,L,L;R	a9;a7:Q$0,K;Ad	a8;U$2,S,L;D	L,L;AG(G)(L),L;AB$64512,L,S;Q	g,S;j	a8;I	L<<10,T,L;A$56613888,S;U	S,L,T;a8:A	T,L;a9:C(G)(F),S;I$1110,S,X;D	X,X;AG(G)(X),X;U	X,L,X;AU$31,X,aa;A	f,X;R	ac;aa:I$1112,S,T;D	T,T;C(G)(T),T;Q	X,T;AR	ab;A	f,X;R	ac;ab:I$1104,S,T;D	T,T;C(G)(T),T;I	X<<2,T,X;D	X,X;C(G)(X),X;ac:W	X,ad;D	X,T;C(G)(T),T;I$24,T,T;D	T,T;C(G)(T),G;AC	56(E),(T,Z);v	Z,G;AK	ai;I	G<<4,T,G;AC(G),(G,n);A	Ty6(SB),T;v	T,G;j	ah;C	L,40a;C	K,44a;A(n),F;A	X,H;A	S,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,ag;A	32(E),G
C	l0+8(FP),H
C	44a,K;A	64a,F;A	56a,J;C	40a,L;A	48a,P;ad:Q$65536,L;AK	ae;A$1,L;R	af;ae:A$2,L;af:I	L,K,L;C(G)(J),S;Ac(G)(P),X;AJ$5,X,$27,T;Q$0,X;AF	LT,S,T,S;Q	L,S;AR	a3;R	a2;ag:
d(c)
ah:A	G,E;A	T,H;A	Ty2(SB),K;O	Tsig(SB);ai:O	Tbnd(SB);Af$0

TEXT ·Fn34066(SB),$144-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;A	L,128a;C	80(E),P;C	P,100a;U$16,P,S;C	S,80(E);I$96,H,S;D	S,S;C(L)(S),S;C	S,96a;I$68,S,X;D	X,X;C	G,(L)(X);I$64,S,X;D	X,X;C	f,(L)(X);U$15,G,X;I$72,S,H;I$16,F,T;D	T,T;C(L)(T),Z;I$4,F,g;D	g,g;AG(L)(g),l;AB$2,l,q;I$6,F,s;I$8,F,r;D	r,r;C(L)(r),z;Ac	l,l;AJ$5,l,$27,u;Q$0,X;AF	GT,X,f,X;U	X,G,y;Q$0,q;AF	NE,s,Z,Z;Q$0,l;AF	LT,z,u,l;Q	l,X;AF	LT,X,l,X;I	X<<1,Z,Z;Q	H,Z;AA	a0;U	X,l,X;Q	y,X;AF	GT,y,X,X;Q$0,y;AF	GE,X,f,X;Q$0,X;Ad	a0;C	y,92a;C	H,88a;A	T,120a;A	g,112a;C	s,76a;A	r,104a;I	X,X,F;A	Z,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	88a,H
C	l1+12(FP),K
C	l3+20(FP),G
C	l4+24(FP),J
A	128a,L;C	100a,P;C	96a,S;A	120a,T;A	112a,g;C	76a,s;A	104a,r;C	92a,y;a0:U$4,P,X;D	X,X;C	H,(L)(X);I	y<<1,S,X;I$72,X,X;D	X,X;Ac	f,(L)(X);I$15,G,X;C(L)(r),Z;Ac(L)(g),l;AJ$5,l,$27,q;I$104,S,H;C(L)(T),T;AG(L)(g),g;AB$2,g,r;Ac	g,g;AJ$5,g,$27,z;Q$0,l;AF	LT,Z,q,l;Q	X,l;AF	GT,X,l,X;U	G,X,X;Q$0,r;AF	NE,s,T,T;Q$0,g;AF	LT,Z,z,Z;Q	Z,G;AF	LT,G,Z,g;Q$0,G;AF	GE,g,f,g;I	g<<1,T,T;Q	H,T;AA	a1;U	g,Z,Z;Q	X,Z;AF	GT,X,Z,Z;Q$0,X;AF	GE,Z,f,Z;Q$0,Z;Ad	a1;C	X,84a;C	H,80a;I	Z,Z,F;A	T,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	80a,H
C	l1+12(FP),K
C	l3+20(FP),G
C	l4+24(FP),J
A	128a,L;C	100a,P;C	96a,S;C	84a,X;a1:U$8,P,F;D	F,F;C	H,(L)(F);D	J,H;C	K,(L)(H);I	X<<1,S,H;I$104,H,H;D	H,H;Ac	f,(L)(H);C	P,80(E);A	G,E
C E,r0+32(FP)
d(c)

TEXT ·Fn3407(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;C	80(E),F;C	F,64a;U$32,F,G;C	G,76a;C	G,80(E);U$8,F,F;D	F,F;A	F,80a;C	f,(K)(F);A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),J
C	l0+8(FP),L
I$28,L,P;D	P,P;C(J)(P),H;I$24,L,P;D	P,P;Y(J)(P),P;A	·_consts+288(SB),S;C(J)(S),S;C	64a,X;U$28,X,T;D	T,T;C	S,(J)(T);C	76a,G;D	G,S;U$8,X,T;C	T,(J)(S);U$24,X,S;D	S,S;U$4,X,X;C	X,(J)(S);I$16,L,J;Q$8,P;AF	EQ,J,f,K;A$9154809,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;AD$1,E;AA	a3;A	32(J),K;A	80a,F;C(K)(F),F;D	F,F;C(K)(F),K;C	K,72a;U$32,K,H;C	H,68a;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G;C	72a,J;U$24,J,J;D	J,J;C(G)(J),J;N	J,a0;A	f,H;A$8656438,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	G,J;R	a3;a0:C	64a,J;U$4,J,J;D	J,J;C(G)(J),K;C	68a,H
C	l1+12(FP),F
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn3408(SB)
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:A	G,J;a3:C	64a,E;C	E,80(J)
d(c)

TEXT ·Fn34072(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;A	L,112a;C	80(E),P;C	P,84a;U$16,P,S;C	S,80(E);I$64,H,S;D	S,S;C	f,(L)(S);I$68,H,S;D	S,S;C	G,(L)(S);U$15,G,S;I$72,H,X;I$16,F,T;D	T,T;C(L)(T),Z;I$4,F,g;D	g,g;AG(L)(g),l;AB$2,l,q;I$6,F,s;I$8,F,r;D	r,r;C(L)(r),z;Ac	l,l;AJ$5,l,$27,u;Q$0,S;AF	GT,S,f,S;U	S,G,y;Q$0,q;AF	NE,s,Z,Z;Q$0,l;AF	LT,z,u,l;Q	l,S;AF	LT,S,l,S;I	S<<1,Z,Z;Q	X,Z;AA	a0;U	S,l,S;Q	y,S;AF	GT,y,S,S;Q$0,y;AF	GE,S,f,S;Q$0,S;Ad	a0;C	y,80a;C	X,76a;A	T,104a;A	g,96a;C	s,64a;A	r,88a;I	S,S,F;A	X,H;A	Z,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),K
C	l3+20(FP),G
C	l4+24(FP),J
A	112a,L;C	84a,P;C	76a,X;A	104a,T;A	96a,g;C	64a,s;A	88a,r;C	80a,y;a0:U$4,P,S;D	S,S;C	X,(L)(S);I	y<<1,H,S;I$72,S,S;D	S,S;Ac	f,(L)(S);I$15,G,S;C(L)(r),X;Ac(L)(g),Z;AJ$5,Z,$27,l;I$104,H,q;C(L)(T),T;AG(L)(g),g;AB$2,g,r;Ac	g,g;AJ$5,g,$27,z;Q$0,Z;AF	LT,X,l,Z;Q	S,Z;AF	GT,S,Z,S;U	G,S,S;Q$0,r;AF	NE,s,T,T;Q$0,g;AF	LT,X,z,X;Q	X,G;AF	LT,G,X,Z;Q$0,G;AF	GE,Z,f,Z;I	Z<<1,T,T;Q	q,T;AA	a1;U	Z,X,X;Q	S,X;AF	GT,S,X,X;Q$0,S;AF	GE,X,f,X;Q$0,X;Ad	a1;C	S,72a;C	q,68a;I	X,X,F;A	q,H;A	T,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),K
C	l3+20(FP),G
C	l4+24(FP),J
A	112a,L;C	84a,P;C	72a,S;C	68a,q;a1:U$8,P,F;D	F,F;C	q,(L)(F);D	J,F;C	K,(L)(F);I	S<<1,H,H;I$104,H,H;D	H,H;Ac	f,(L)(H);C	P,80(E);A	G,E
C E,r0+32(FP)
d(c)

TEXT ·Fn3427(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
U$32,K,K;C	K,80(E);U$24,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F
C	l0+8(FP),G
U$32,G,J;D	J,J;C(F)(J),H;W	H,a1;D	H,L;C(F)(L),L;I$4,L,L;D	L,L;C(F)(L),F;AC	56(E),(L,P);v	P,F;AK	a8;I	F<<4,L,F;AC(F),(F,n);A	Ty1(SB),L;v	L,F;j	a7;A	J,48a;A(n),K;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;A	48a,K;C	f,(F)(K)
C	l0+8(FP),G
a1:U$8,G,K;D	K,K;C(F)(K),H;W	H,a4;I$4,H,J;D	J,J;C(F)(J),J;AQ$6,J,a3;D	H,L;C(F)(L),P;U$1,P,S;C	S,(F)(L);Q$1,P;j	a3;A	K,48a;AU$7,J,a2;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F;A	48a,K
C	l0+8(FP),G
R	a3;a2:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5;A	32(E),F;A	48a,K
C	l0+8(FP),G
a3:C	f,(F)(K);a4:U$40,G,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a5
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),K
C	40(K),F;W	F,a6;a5:
d(c)
a6:C	80(K),E;I$32,E,E;C	E,80(K)
d(c)
a7:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn34276(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),J;I$4,K,L;D	L,L;AG(J)(L),L;A	L,P;Ac	L,L;A$17,S;Ag	S,P;AA	a0;A	f,P;R	a2;a0:AU$1,L,a1;I$6,K,P;R	a2;a1:I$16,K,P;D	P,P;C(J)(P),P;a2:D	F,S;C(J)(S),X;Q$0,X;AR	a3;I$8,K,X;D	X,X;C(J)(X),X;AJ$5,L,$27,T;Q$0,L;AF	LT,X,T,L;A	L,K;A	P,G;R	a5;a3:A	H,E
C E,r0+24(FP)
d(c)
a4:I$2,P,P;a5:AU$31,L,a6;D	P,X;AG(J)(X),X;N	X,a7;R	a8;a6:W	L,aa;D	P,T;AG(J)(T),X;U$1,L,L;a7:Q$127,X;AS	a9;AJ$3,X,$29,T;AB$8188,T,T;A	·_consts+1736(SB),Z;I	T,Z,T;D	T,T;C(J)(T),T;D	T,T;C	X,X;AB$31,X,X;Aw	X,T,X;AQ$0,X,a4;R	a9;a8:A$1,L;R	ab;a9:A	f,L;R	ab;aa:A$1,L;ab:W	L,ai
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,76a;C	G,72a;I$52,H,L;D	L,L;A	L,80a;C(J)(L),J;I	K,J,J;I$1,J,K;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn34269(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,ah;W	E,ag;A	32(J),H
C	l0+8(FP),E
D	E,K;C(H)(K),F;A	80a,G;C(H)(G),J;I	J,F,F;C	76a,J;Q$0,J;Ad	aj;AU$0,J,ae;C	72a,L;D	L,P;AG(H)(P),P;Q$127,P;AS	ac;AJ$3,P,$29,S;AB$8188,S,S;A	·_consts+1736(SB),X;I	S,X,S;D	S,S;C(H)(S),S;D	S,S;C	P,X;AB$31,X,X;Aw	X,S,S;AQ$0,S,ad;ac:A	f,P;ad:D	F,S;k	P,(H)(S);I$2,L,P;I$1,F,F;U$1,J,L;R	af;ae:A	J,L;C	72a,P;af:Q$1,J;AA	aj;I$2,L,L;R	al;ag:
C	l0+8(FP),H
R	a3;ah:A	f,E
C E,r0+24(FP)
d(c)
ai:A$26,K;C	K,(J)(S);A	H,E
C E,r0+24(FP)
d(c)
aj:C(H)(G),F;I	J,F,F;C	F,(H)(G);C(H)(K),K;I	K,F,K;D	K,K;k	f,(H)(K);A	E,H;R	a3;ak:I$4,P,P;I$2,F,F;al:D	P,S;AG(H)(S),S;Q$127,S;AS	am;AJ$3,S,$29,X;AB$8188,X,X;A	·_consts+1736(SB),T;I	X,T,X;D	X,X;C(H)(X),X;D	X,X;C	S,T;AB$31,T,T;Aw	T,X,X;AQ$0,X,an;am:A	f,S;an:D	F,X;k	S,(H)(X);I$2,P,S;D	S,S;AG(H)(S),S;Q$127,S;AS	ao;AJ$3,S,$29,X;AB$8188,X,X;A	·_consts+1736(SB),T;I	X,T,X;D	X,X;C(H)(X),X;D	X,X;C	S,T;AB$31,T,T;Aw	T,X,X;AQ$0,X,ap;ao:A	f,S;ap:I$1,F,X;D	X,X;k	S,(H)(X);U$2,L,L;Q$2,L;AR	ak;R	aj

TEXT ·Fn34355(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),F;U$16,F,G;C	G,80(E);D	H,G;C(K)(G),J;Q$0,J;AR	a6;A	·_consts+1744(SB),J;C(K)(J),J;Q$2,J;AA	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,72a;A	G,80a;A$28249812,H;A E,8a;C H,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;N	E,a1;A	32(K),E;C	72a,F;A	80a,G;A	E,H;A	K,E;A	H,K;a0:A	·_consts+1752(SB),H;C(K)(H),H;Q$0,H;Ad	a6;C	H,(K)(G);R	a6;a1:A	K,E;A$12,H;A$22321,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn34999(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	f,H;A$8428450,K
C	l0+8(FP),F
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35679(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;C	E,76a;A	32(G),J;C	72a,L;U$4,L,P;D	P,P;A$25896464,S;C	S,(J)(P);U$4,L,F;A	E,H;A$9844351,K;A	G,E
C	l0+8(FP),G
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35664(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	76a,H;N	H,a2;A	32(E),K;R	a3;a2:A E,8a;C H,16a;O ·gcasmFwdFn35641(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;a3:A	80a,F;C(K)(F),F;A	·_consts+1752(SB),G;C	F,(K)(G);A$28249812,H;A E,8a;C H,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),K
C	40(K),F;W	F,a5;a4:
d(c)
a5:A	K,E;C	72a,F;a6:C	F,80(E)
d(c)

TEXT ·Fn34368(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),S;C	80(E),X;U$80,X,T;C	T,80(E);U$4,X,T;D	T,T;A	T,112a;C	f,(S)(T);U$8,X,Z;D	Z,Z;A	Z,104a;C	f,(S)(Z);D	H,g;I$8,H,l;D	l,l;Y(S)(l),l;C(S)(g),g;W	l,a2;Q$1,l;AA	a1;Q$2,l;AA	a0;O Hp25(SB);R	aa;a0:I$32,H,l;D	l,l;C(S)(l),l;I$4,l,l;D	l,l;C(S)(l),S;Q$0,S;A$9844351,l;AF	NE,S,l,S;R	a3;a1:I$23,H,S;R	a3;a2:A$9844351,S;a3:
A	E,m+0(FP)
C	G,l3+20(FP)
C	X,96a;U$8,X,L;U$4,X,P;A	g,H;A	G,J;A	F,G;A	K,F;A	S,K;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;C P,40a;O ·gcasmFwdFn34460(SB);C 48a,E
A	m+0(FP),S
C	40(S),X;N	X,a7;A	32(S),P;A	112a,X;C(P)(X),X;Q$0,X;AR	a4;A	104a,X;C(P)(X),L;Q$0,L;AR	a5;a4:C	96a,G;U$72,G,H;A	S,E
C	l3+20(FP),K
A$-1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35512(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a7;C	E,100a
C	l4+24(FP),H
A	E,K;A	f,F;A	G,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35515(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;N	G,a7;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;R	a9;a5:
C	l4+24(FP),H
I$4,H,X;D	X,X;Y(P)(X),T;AU$0,T,a6;A$2,T;Ac	T,(P)(X);a6:I$8,H,T;D	T,T;C(P)(T),T;Ac(P)(X),P;AJ$5,P,$27,X;Q$0,P;AF	LT,T,X,F;A	f,K;A	E,G;A	f,J;A	S,E;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn35518(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;W	S,a8;a7:
d(c)
a8:A	P,K;a9:C	96a,E;C	E,80(K)
d(c)
aa:R	aa

TEXT ·Fn34599(SB),$96-12
M
A m+0(FP),E
A	32(E),K;A	·_consts+1760(SB),F;C(K)(F),F;Q$2,F;AA	ac
A	E,m+0(FP)
A$28250124,H;A E,8a;C H,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,aa;A	32(K),F;N	E,a0;A	F,K;R	ac;a0:A	·_consts+1768(SB),G;C(F)(G),F;N	F,a9;A	K,E;A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9327991,H;A$61,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),H
A	32(H),K;A$9327991,F;Q	F,E;AA	a4;A	·_consts+1776(SB),G;I	E,G,G;U	F,G,G;D	G,G;Y(K)(G),G;U	F,E,F;N	G,a3;A	·_consts+1184(SB),G;C(K)(G),G;W	G,a2;D	G,J;C(K)(J),J;W	J,a1;C	E,64a;C	F,84a;I$4,G,G;R	ae;a1:A	f,E;R	a5;a2:A	f,E;R	a5;a3:A	f,E;R	a5;a4:A	f,E;a5:W	E,a6;D	E,F;Y(K)(F),K;N	K,a7;a6:A$8442951,E;a7:C	E,72a;A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;I$2,E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,aa;W	E,a9;C	E,68a;A	E,H;A	K,E;C	72a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E
A	m+0(FP),E
A	32(E),F;A	·_consts+1768(SB),G;C(F)(G),H;W	H,a8;D	H,G;Y(F)(G),G;W	G,a8;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;N	K,aa;A	32(E),F;a8:A	·_consts+1768(SB),G;C	68a,J;C	J,(F)(G);A$24,H;A$22435,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn34999(SB)
A	m+0(FP),E
C	40(E),F;N	F,aa;A	E,K;a9:A	K,E;A$28250124,H;A E,8a;C H,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),K
C	40(K),F;W	F,ab;aa:A	f,E
C E,r0+8(FP)
d(c)
ab:A	32(K),K;ac:A	·_consts+1768(SB),H;C(K)(H),E
C E,r0+8(FP)
d(c)
ad:I$4,L,L;A	G,H;C	84a,F;A	S,J;A	L,G;ae:C	J,80a;C	G,76a;A	H,E;A$9327991,H;A	J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;N	E,af;C	80a,L;C	64a,P;I	P,L,L;A$9327991,S;U	S,L,S;D	S,S;Y(J)(S),S;Q$61,S;j	ag;R	ah;af:C	64a,P;ag:C	76a,L;D	L,S;C(J)(S),S;N	S,ad;R	ai;ah:A$9327990,F;U	F,L,E;A	G,H;A	J,K;R	a5;ai:A	G,H;A	J,K;A	f,E;R	a5

TEXT ·Fn3467(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,76a;U$16,K,K;C	K,80(E);A$124,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;W	E,a6;C	E,80a;A	E,H;A	K,E
C	l0+8(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn34214(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;A	32(F),G;I$120,E,J;D	J,J;C	f,(G)(J);I$112,E,L;D	L,L;A$-4294967296,P;A	P,(G)(L);D	E,P;A$21352072,S;C	S,(G)(P);C	76a,P;U$4,P,S;D	S,S;C	f,(G)(S)
C	l0+8(FP),S
Q	S,E;j	a1;C	80a,E;A	F,K;R	a6;a1:C	E,84a;A	J,96a;A	L,88a;I$112,S,J;D	J,J;C(G)(J),K;U$4,P,G;A	F,E;A	f,H;A	G,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35799(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;A	32(G),F;A	88a,J;C	E,(F)(J);A	96a,J;C(F)(J),H;W	H,a4;D	H,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),F;AC	56(G),(J,L);v	L,F;AK	a8;I	F<<4,J,F;AC(F),(E,n);A	Ty1(SB),F;v	F,E;j	a7;A(n),K;A	G,E;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a3;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A	32(K),F;R	a5;a4:A	G,K;a5:C	84a,H;I$116,H,H;D	H,H;A$4294967295,G;A	G,(F)(H)
C	l0+8(FP),G
I$116,G,G;D	G,G;C(F)(G),G;C	G,(F)(H);C	80a,E;a6:C	76a,H;C	H,80(K)
C E,r0+16(FP)
d(c)
a7:A	F,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn34715(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$16,H,J;D	J,J;A	f,(G)(J);D	K,L;A(G)(L),L;D	H,P;A	L,(G)(P);I$8,K,L;D	L,L;C(G)(L),L;I$8,H,P;D	P,P;C	L,(G)(P);I$12,K,L;D	L,L;AG(G)(L),L;I$12,H,P;D	P,P;Ac	L,(G)(P);D	F,L;C(G)(L),G;Q$0,G;AR	a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	J,80a;A	L,72a;A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a9;W	E,a2;A	E,H;A	K,E
C	l2+16(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn35870(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a9;A	32(F),G;A	80a,J;C	E,(G)(J);A	72a,L;C(G)(L),L;Q$0,L;Ad	a0
C	l0+8(FP),H
R	a8;a0:
C	l1+12(FP),L
I$16,L,L;D	L,L;C(G)(L),P;I$4,P,S;D	S,S;C(G)(S),S;Q$0,S;AR	a1
C	l0+8(FP),H
R	a8;a1:A	L,72a;A	f,E;R	a4;a2:A	32(K),H;A	80a,K;C	f,(H)(K);A	72a,K;A$7,F;C	F,(H)(K)
C	l0+8(FP),E
C E,r0+24(FP)
d(c)
a3:A	E,F;A	J,E;A	80a,J;a4:C	E,68a;C(G)(J),H;AU$31,E,a5;A	f,G;R	a7;a5:I$4,P,S;D	S,S;C(G)(S),S;Q	S,E;An	a6;A	f,G;R	a7;a6:I$12,P,P;D	P,P;C(G)(P),P;I	E<<2,P,P;D	P,P;C(G)(P),G;a7:A	F,E;A	G,K
C	l2+16(FP),F
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35878(SB)
A	m+0(FP),E
C	40(E),G;N	G,a9;A	32(E),G;C	68a,J;I$1,J,J;A	72a,L;C(G)(L),P;I$4,P,S;D	S,S;C(G)(S),S;Q	J,S;AR	a3
C	l0+8(FP),H
a8:A	H,E
C E,r0+24(FP)
d(c)
a9:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn34801(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,68a;A	32(E),F;U$16,K,G;C	G,80(E);U$4,K,K;D	K,K;A	K,96a;C	f,(F)(K);A$144,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;N	E,a1;A	f,E;R	a5;a1:C	E,72a;A	32(K),J;I$104,E,L;D	L,L;A$32,P;C	P,(J)(L);I$8,E,L;D	L,L;A$2,P;Ac	P,(J)(L);I$100,E,L;D	L,L;I$68,E,P;C	P,(J)(L);I$4,E,L;D	L,L;A$26254004,P;C	P,(J)(L);I$108,E,L;D	L,L;A	L,88a
C	l0+8(FP),P
C	P,(J)(L);D	E,L;A	L,80a;A$25988120,S;C	S,(J)(L);I$72,P,L;D	L,L;C(J)(L),L;I$112,E,P;D	P,P;C	L,(J)(P);I$116,E,H;C	68a,J;U$4,J,G;C	G,76a;A	K,E;A$20621,K;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35873(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),G;C	72a,L;I$140,L,L;D	L,L;C	f,(G)(L);A	88a,L;C(G)(L),H;A	E,K;C	76a,F;A	J,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn34759(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),F;A	96a,G;C(F)(G),G;Q$0,G;AR	a2;A	E,K;C	72a,E;R	a5;a2:A	80a,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty1(SB),H;v	H,F;j	a6;A(n),K;C	72a,H;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	f,E;a5:C	68a,H;C	H,80(K)
C E,r0+16(FP)
d(c)
a6:A	F,E;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn34883(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A$55295,F;Q	F,H;AS	a0;AJ$4,H,$28,F;AB$268435454,F,F;A	·_consts+1784(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a0:A$65535,F;Q	F,H;AS	a3;A$56320,F;Q	F,H;AK	a1;A$640,E;R	a2;a1:A	f,E;a2:AJ$4,H,$28,F;AB$268435454,F,F;I	F,E,F;A	·_consts+1784(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a3:A$1114111,F;Q	F,H;At	a4;A$3796,H;R	a5;a4:AJ$10,H,$22,F;AB$4194302,F,F;AJ$4,H,$28,G;AB$126,G,G;AC	·_consts+1784(SB),(J,L);I	F,L,F;D	F,F;AG(K)(F),F;I	F<<1,G,F;I	F,J,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;a5:A	·_consts+1784(SB),F;I	H<<1,F,H;D	H,H;AG(K)(H),H;AJ$12,H,$1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn34918(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A$55295,F;Q	F,H;AS	a0;AJ$4,H,$28,F;AB$268435454,F,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a0:A$65535,F;Q	F,H;AS	a3;A$56320,F;Q	F,H;AK	a1;A$640,E;R	a2;a1:A	f,E;a2:AJ$4,H,$28,F;AB$268435454,F,F;I	F,E,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a3:A$1114111,F;Q	F,H;At	a4;A$4756,H;R	a5;a4:AJ$10,H,$22,F;AB$4194302,F,F;AJ$4,H,$28,G;AB$126,G,G;AC	·_consts+1800(SB),(J,L);I	F,L,F;D	F,F;AG(K)(F),F;I	F<<1,G,F;I	F,J,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;a5:A	·_consts+1800(SB),F;I	H<<1,F,H;D	H,H;AG(K)(H),H;AB$31,H,H;Q$2,H;AT	EQ,E
C E,r0+16(FP)
d(c)

TEXT ·Fn34919(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A$55295,F;Q	F,H;AS	a0;AJ$4,H,$28,F;AB$268435454,F,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a0:A$65535,F;Q	F,H;AS	a3;A$56320,F;Q	F,H;AK	a1;A$640,E;R	a2;a1:A	f,E;a2:AJ$4,H,$28,F;AB$268435454,F,F;I	F,E,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a3:A$1114111,F;Q	F,H;At	a4;A$4756,H;R	a5;a4:AJ$10,H,$22,F;AB$4194302,F,F;AJ$4,H,$28,G;AB$126,G,G;AC	·_consts+1800(SB),(J,L);I	F,L,F;D	F,F;AG(K)(F),F;I	F<<1,G,F;I	F,J,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;a5:A	·_consts+1800(SB),F;I	H<<1,F,H;D	H,H;AG(K)(H),H;AB$31,H,H;Q$9,H;AT	EQ,E
C E,r0+16(FP)
d(c)

TEXT ·Fn34923(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A$55295,F;Q	F,H;AS	a0;AJ$4,H,$28,F;AB$268435454,F,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a0:A$65535,F;Q	F,H;AS	a3;A$56320,F;Q	F,H;AK	a1;A$640,E;R	a2;a1:A	f,E;a2:AJ$4,H,$28,F;AB$268435454,F,F;I	F,E,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;R	a5;a3:A$1114111,F;Q	F,H;At	a4;A$4756,H;R	a5;a4:AJ$10,H,$22,F;AB$4194302,F,F;AJ$4,H,$28,G;AB$126,G,G;AC	·_consts+1800(SB),(J,L);I	F,L,F;D	F,F;AG(K)(F),F;I	F<<1,G,F;I	F,J,F;D	F,F;AG(K)(F),F;AB$31,H,H;I	F<<2,H,H;a5:A	·_consts+1800(SB),F;I	H<<1,F,H;D	H,H;AG(K)(H),H;C	H,H;AB$31,H,H;A$28672,K;Aw	H,K,H;AB$1,H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn34963(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),J;C	96(E),L;U	L,J,L;Q$65536,L;Aj	a0;O Hp25(SB);R	aa;a0:
A	E,m+0(FP)
C	J,68a;U$16,J,L;A	32(E),P;C	L,80(E);N	K,a1;D	H,F;C(P)(F),F;I$60,F,F;D	F,F;C(P)(F),F;AC	56(E),(L,P);v	P,F;AK	a9;I	F<<4,L,F;AC(F),(F,n);A	Ty0(SB),L;v	L,F;j	a8;A(n),F;A	G,K;O(F)
A	m+0(FP),F
C	40(F),G;W	G,a7;R	a5;a1:Q$16646144,F;Am	a2;U$4,J,L;D	L,L;AM$16,F,S;C	S,(P)(L);A$32704,L;A$3,K;R	a4;a2:Q$255,F;AS	a3;Ak$6,F,L;I$64,L,L;A$1,K;R	a4;a3:U$4,J,S;D	S,S;Ac	F,(P)(S);AJ$10,F,$22,S;AB$16320,S,S;A$16448,X;I	X,S,L;A$2,K;a4:AO	G,L,G;U$6,J,L;D	L,L;Ac	G,(P)(L);U$6,J,G;A	K,F;A	G,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn34958(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:A	G,F;a7:C	68a,H;C	H,80(F)
C E,r0+24(FP)
d(c)
a8:A	F,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn34964(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	G,68a;A	32(E),J;U$16,G,L;C	L,80(E);I$92,H,L;D	L,L;C(J)(L),L;U	K,L,K;A$64511,L;Q	L,K;AR	a1;D	H,F;C(J)(F),F;I$60,F,F;D	F,F;C(J)(F),F;AC	56(E),(J,L);v	L,F;AK	a8;I	F<<4,J,F;AC(F),(F,n);A	Ty0(SB),J;v	J,F;j	a7;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;W	G,a6;R	a4;a1:AJ$16,K,$16,L;A$67043327,P;Q	P,K;AS	a2;U$4,G,P;AO$-1024,L,L;A$2,F;R	a3;a2:U$4,G,S;D	S,S;Ac	L,(J)(S);U$2,G,P;A$65535,L;A$3,F;a3:D	P,P;Ac	K,(J)(P);U$6,G,P;D	P,P;Ac	L,(J)(P);U$6,G,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn34958(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	G,F;a6:C	68a,H;C	H,80(F)
C E,r0+16(FP)
d(c)
a7:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn35050(SB),$112-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	ae;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A	32(E),P;U$32,L,L;C	L,80(E);I$8,H,L;D	L,L;C(P)(L),L;C	L,80a;A$4,H;R	a2;a1:I$4,P,H
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A	L,P;C	80a,L;a2:C	H,84a;I	L,H,L;D	L,L;C(P)(L),H;I$200,H,L;D	L,L;Y(P)(L),L;Q$219,L;AT	EQ,L;A	G,J;A	L,G;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn35158(SB)
A	m+0(FP),E
C	40(E),L;N	L,a3;A	32(E),L;C	84a,P;Q$76,P;j	a1
C	l1+12(FP),F
D	F,G;I$4,F,J;D	J,J;C(L)(J),P;AC	56(E),(S,X);C(L)(G),H;v	X,P;AK	ad;I	P<<4,S,L;AC(L),(L,n);A	Ty6(SB),P;v	P,L;j	ac;A	G,96a;A	J,88a;A(n),F;A	f,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;A	88a,G;C(F)(G),J;AC	56(E),(L,P);A	96a,S;C(F)(S),H;v	P,J;AK	ab;I	J<<4,L,F;AC(F),(F,n);A	Ty6(SB),J;v	J,F;j	aa;A(n),F;A$9,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;A	88a,G;C(F)(G),G;AC	56(E),(J,L);A	96a,P;C(F)(P),H;v	L,G;AK	a9;I	G<<4,J,F;AC(F),(F,n);A	Ty6(SB),G;v	G,F;j	a8;A(n),F;A$10,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),G
C	l1+12(FP),J
I$8,J,J;D	J,J;C(G)(J),L;AC	56(E),(P,S);A	96a,X;C(G)(X),H;v	S,L;AK	a7;I	L<<4,P,G;AC(G),(G,n);A	Ty9(SB),L;v	L,G;j	a6;A	J,88a;A(n),G;A$32,K;A$127,F;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),G;A	88a,J;C(G)(J),J;AC	56(E),(L,P);A	96a,S;C(G)(S),H;v	P,J;AK	a5;I	J<<4,L,G;AC(G),(G,n);A	Ty9(SB),J;v	J,G;j	a4;A(n),G;A$160,K;A$255,F;O(G)
A	m+0(FP),G
C	40(G),J;N	J,a3;C	80(G),E;I$32,E,E;C	E,80(G)
d(c)
a3:
d(c)
a4:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn35298(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;C	80(E),P;U$48,P,S;C	S,80(E);D	J,S;C(L)(S),X;Q$0,X;Ad	a0;A	E,K;A	P,G;A	f,J;R	a7;a0:W	K,a6;D	K,X;Y(L)(X),X;W	X,a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	P,68a;A	S,112a;U$32,P,J;C	J,72a;U$20,P,S;D	S,S;A	f,(L)(S);U$28,P,S;D	S,S;C	F,(L)(S);U$12,P,F;D	F,F;A	F,104a;k	f,(L)(F);D	J,F;A$25895356,J;C	J,(L)(F);U$24,P,F;D	F,F;U$8,P,J;D	J,J;A	J,96a;U$4,P,S;D	S,S;A	S,88a;U$40,P,S;D	S,S;A	S,80a;U$40,P,P;C	P,76a;Q$0,G;AF	GT,G,f,G;C	G,(L)(F);C	K,(L)(J);A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	88a,G;C	E,(F)(G);A	96a,G;A(F)(G),G;A	80a,J;A	G,(F)(J);A	K,E
C	l0+8(FP),H
C	76a,K;C	72a,F
C	l4+24(FP),G
A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35299(SB)
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;A	112a,F;C(H)(F),G;Q$0,G;Ad	a1;C	68a,G;A	f,J;R	a7;a1:C	68a,G;U$16,G,J;D	J,J;A	104a,L;Y(H)(L),L;C(H)(J),J;W	L,a2;A$15,L;C	L,(H)(F);R	a7;a2:
C	l4+24(FP),E
W	E,a7;AQ$31,J,a7
C	l3+20(FP),L
Q	J,L;Ad	a3
C	l2+16(FP),L
I	J,L,L;D	L,L;k	f,(H)(L);C(H)(F),L;AD$124,L;j	a7;A	f,L;R	a4;a3:A$-124,L;A$15,P;AF	EQ,L,P,L;a4:C	L,(H)(F);R	a7;a5:A	f,E
C E,r0+32(FP)
d(c)
a6:A$1,H;C	H,(L)(S);A	E,K;A	P,G;A	f,J;a7:C	G,80(K);A	J,E
C E,r0+32(FP)
d(c)

TEXT ·Fn3543(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;C	80(E),F;C	F,68a;U$16,F,G;C	G,76a;C	G,80(E);U$4,F,F;D	F,F;A	F,80a;C	f,(K)(F);A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),J
C	l0+8(FP),L
I$28,L,P;D	P,P;C(J)(P),H;I$24,L,P;D	P,P;Y(J)(P),P;A	·_consts+296(SB),S;C(J)(S),S;C	68a,X;U$12,X,T;D	T,T;C	S,(J)(T);C	76a,G;D	G,S;U$4,X,X;C	X,(J)(S);I$16,L,J;Q$8,P;AF	EQ,J,f,K;A$9242667,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a1;AD$1,E;AA	a3;A	32(J),K;A	80a,F;C(K)(F),F;D	F,F;C(K)(F),K;C	K,72a;U$16,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),G;C	72a,J;U$8,J,J;D	J,J;C(G)(J),J;W	J,a0;I$108,J,H;D	H,H;C(G)(H),H
C	l1+12(FP),K
I$8,K,F;D	F,F;A$4,J;C	J,(G)(F);D	K,K;A	H,(G)(K);A	E,J;R	a3;a0:A	f,H;A$8948204,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;W	J,a2;a1:
d(c)
a2:A	G,J;a3:C	68a,E;C	E,80(J)
d(c)

TEXT ·Fn35440(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$24,H,G;D	G,G;C(F)(G),G;I$48,H,J;D	J,J;C(F)(J),J;AO	J,G,G;N	G,a9;I$20,H,G;D	G,G;Y(F)(G),G;AQ$0,G,a9
A	E,m+0(FP)
I$8,K,G;D	G,G;C(F)(G),G;I$4,K,J;D	J,J;Ac(F)(J),J;AJ$5,J,$27,L;Q$0,J;AF	LT,G,L,G;Q$1,G;j	a1;I$16,K,G;D	G,G;C(F)(G),G;AU$1,J,a0;I$6,K,G;a0:D	G,G;AG(F)(G),F;R	a6;a1:Q$2,G;j	a7;N	G,a2;A$65535,J;R	a4;a2:I$16,K,L;D	L,L;C(F)(L),L;AU$1,J,a3;I$6,K,L;a3:D	L,J;AG(F)(J),J;AB$63488,J,P;A$55296,S;Q	S,P;j	a4;Q$1,G;AQ$10,J,a4;AA	a4;I$2,L,G;D	G,G;AG(F)(G),G;AB$64512,G,L;A$56320,P;Q	P,L;j	a4;I	J<<10,G,G;A$56613888,J;U	J,G,G;R	a5;a4:A	J,G;a5:A$65535,J;Q	J,G;Ad	a7;A	G,F;a6:A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn35407(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;N	F,ab;R	a9;a7:
C	H,l0+8(FP)
I$44,H,G;D	G,G;C(F)(G),F;W	F,a8
C	K,l1+12(FP)
A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn35887(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,ab;AU$31,E,a9;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
a8:A E,8a;V(H,K),16a;O ·gcasmFwdFn35435(SB)
A	m+0(FP),E
C	40(E),F;N	F,ab;A	32(E),K
C	l0+8(FP),F
I$36,F,F;D	F,F;C(K)(F),H;N	H,aa;a9:
d(c)
aa:A	F,64a;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),F;W	F,ac;ab:
d(c)
ac:A	32(K),E;A	64a,H;A	f,(E)(H)
d(c)

TEXT ·Fn35570(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),P;Q	K,J;AT	GE,S;Q$0,K;AT	GT,X;Ag	X,S;AA	a3;I$4,H,S;D	S,S;C(P)(S),H;I$8,H,X;D	X,X;C(P)(X),X;I$4,H,T;D	T,T;Ac(P)(T),T;AJ$5,T,$27,Z;Q$0,T;AF	LT,X,Z,X;A$2147483637,T;U	X,T,T;Q	T,K;AR	a0;Q	T,F;AR	a0
A	E,m+0(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
A	S,96a;C	X,92a;I	K,X,K;I	F,X,F;A$1,G;A	f,J;A	f,L;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn35509(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a2;A	32(P),H;N	E,a1
C	l3+20(FP),G
C	l4+24(FP),J
C	l5+28(FP),L
A	H,P;a0:D	L,H;C	J,(P)(H);A	G,E
C E,r0+32(FP)
d(c)
a1:A	96a,K;C(H)(K),K;I$12,K,F;D	F,F;C(H)(F),F;I$4,K,G;D	G,G;AG(H)(G),J;AB$2,J,J
C	l5+28(FP),L
D	L,L;I$16,K,P;D	P,P;I$6,K,K;Q$0,J;A$29,J;AF	NE,J,F,F;C	92a,J;U	J,F,F;C	F,(H)(L);C(H)(P),F;Y(H)(G),H;AB$2,H,H;Q$0,H;AF	NE,K,F,H;I	J<<1,H,E
C E,r0+32(FP)
d(c)
a2:A	f,E
C E,r0+32(FP)
d(c)
a3:D	L,H;C	f,(P)(H);A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn35572(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;D	H,H;C(F)(H),H;D	K,K;C(F)(K),K;Q	H,K;AA	a7;W	H,a6;W	K,a5;I$4,H,G;D	G,G;AG(F)(G),G;A	G,J;AQ$0,J,a4;I$4,K,J;D	J,J;AG(F)(J),J;A	J,L;AQ$0,L,a3;I$8,H,L;D	L,L;C(F)(L),L;I$8,K,P;D	P,P;C(F)(P),P;Ac	G,G;AJ$5,G,$27,S;Ac	J,J;AJ$5,J,$27,X;Q$0,G;AF	LT,L,S,L;Q$0,J;AF	LT,P,X,P;Q	L,P;j	a2;I$16,H,P;D	P,P;C(F)(P),P;AU$1,G,a0;I$6,H,P;a0:I$16,K,H;D	H,H;C(F)(H),H;AU$1,J,a1;I$6,K,H;a1:I	L,L,K;N	K,ac;A	f,E;R	aa;a2:A	f,H;R	a9;a3:A	f,H;R	a9;a4:I$4,K,H;D	H,H;AG(F)(H),H;R	a9;a5:A	f,E;R	a8;a6:A	f,E;R	a8;a7:A$1,E
C E,r0+16(FP)
d(c)
a8:
C E,r0+16(FP)
d(c)
a9:AB$1,H,E;R	a8;aa:Q$0,E;AT	EQ,H;R	a9;ab:U$1,K,K;I$1,P,P;I$1,H,H;ac:D	P,G;Y(F)(G),G;D	H,J;Y(F)(J),J;Q	G,J;j	ad;Q$1,K;j	ab;A	f,E;R	aa;ad:U	J,G,E;R	aa

TEXT ·Fn35604(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),H;A$55295,F;Q	F,K;AS	a0;AJ$4,K,$28,F;AB$268435454,F,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(H)(F),F;AB$31,K,K;I	F<<2,K,K;R	a5;a0:A$65535,F;Q	F,K;AS	a3;A$56320,F;Q	F,K;AK	a1;A$640,E;R	a2;a1:A	f,E;a2:AJ$4,K,$28,F;AB$268435454,F,F;I	F,E,F;A	·_consts+1800(SB),G;I	G,F,F;D	F,F;AG(H)(F),F;AB$31,K,K;I	F<<2,K,K;R	a5;a3:A$1114111,F;Q	F,K;At	a4;A$4756,K;R	a5;a4:AJ$10,K,$22,F;AB$4194302,F,F;AJ$4,K,$28,G;AB$126,G,G;AC	·_consts+1800(SB),(J,L);I	F,L,F;D	F,F;AG(H)(F),F;I	F<<1,G,F;I	F,J,F;D	F,F;AG(H)(F),F;AB$31,K,K;I	F<<2,K,K;a5:A	·_consts+1800(SB),F;I	K<<1,F,K;D	K,K;AG(H)(K),H;C	H,H;AB$31,H,H;A$4294643710,K;Aw	H,K,H;AB$1,H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn35643(SB),$96-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;I$84,H,L;D	L,L;I$16,H,P;D	P,P;C(J)(L),S;C(J)(P),X;W	X,a0;A	S,T;R	a1;a0:I$20,H,T;D	T,T;k	f,(J)(T);I$20,H,X;C	X,(J)(P);A	S,T;A	f,S;a1:I	S,F,F;C	F,(J)(L);Q$63,F;An	a6
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l3+20(FP)
C	T,76a;A	P,80a;I$20,H,J;I$1,F,H;Q	J,X;j	a3;C	J,68a;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),F;A	80a,G;C	E,(F)(G);W	E,a2;C	E,72a;A	E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E
A	m+0(FP),E
C	l1+12(FP),K
C	76a,T;C	72a,X;R	a6;a2:
C	l3+20(FP),E
D	E,E;A$7,H;C	H,(F)(E)
d(c)
a3:A	H,K;A	X,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn34279(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a5;a4:
d(c)
a5:A	32(F),G;W	E,a7;A	80a,J;C	E,(G)(J)
C	l1+12(FP),K
C	76a,T;A	E,X;A	F,E;a6:I	T,X,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn37985(SB);C 24a,E
d(c)
a7:
C	l3+20(FP),E
D	E,E;A$7,H;C	H,(G)(E)
d(c)

TEXT ·Fn35723(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$44,H,G;D	G,G;C	f,(F)(G);I$16,H,G;D	G,G;C	K,(F)(G);D	H,J;A$26273368,L;C	L,(F)(J);N	K,a0;I$40,H,K;D	K,K;C	f,(F)(K);I$20,H,K;D	K,K;A$4294967295,G;A	G,(F)(K);I$28,H,K;D	K,K;A	G,(F)(K);R	a4;a0:
C	H,l0+8(FP)
A	F,48a;A	G,40a;I$16,K,K;D	K,K;C(F)(K),E;A$2,H;W H,gcasmdivs144;AD$1,H;AA gcasmdivs144;BF H,E,E;B gcasmdivd144;gcasmdivs144:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd144:
C	l0+8(FP),K
I$20,K,F;D	F,F;U$1,E,G;A	48a,J;C	G,(J)(F);A	40a,G;C(J)(G),L;I$44,L,L;D	L,L;C(J)(L),L;N	L,a1;A	f,H;R	a2;a1:I$4,L,H;D	H,H;C(J)(H),H;a2:I$40,K,L;D	L,L;C	H,(J)(L);I$32,K,H;D	H,H;C	f,(J)(H);I$24,K,L;D	L,L;A$-4294967296,P;A	P,(J)(L);C(J)(F),F;AQ$31,F,a3;C(J)(G),F;I$8,F,F;D	F,F;C(J)(F),F;D	F,F;C(J)(F),F;C	F,(J)(H);C(J)(G),H;I$8,H,H;D	H,H;C(J)(H),H;I$4,H,H;D	H,H;C(J)(H),H;I$28,K,F;D	F,F;U$1,H,H;C	H,(J)(F);a3:A	K,H;A	J,F;a4:I$12,H,K;D	K,K;C	f,(F)(K);I$36,H,K;D	K,K;C	f,(F)(K);A	H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn35927(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;C	80(E),L;C	L,100a;U$16,L,P;C	P,80(E);A	·_consts+1816(SB),P;Y(J)(P),J;AU$0,J,a0;A$1,H;A$9724791,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36001(SB)
A	m+0(FP),E
C	40(E),G;N	G,a9
C	l0+8(FP),H
a0:A E,8a;C H,16a;O ·gcasmFwdFn35922(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a9;W	E,a1;A	K,J;C	100a,L;R	a8;a1:C	100a,L;U$4,L,J;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn35926(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,a9;A	32(L),J;N	E,a2;A	L,G
C	l1+12(FP),E
R	a4;a2:C	100a,G;U$4,G,G;D	G,G;C(J)(G),F
C	l0+8(FP),H
A	E,K;A	L,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35965(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a9;AQ$31,E,a3
C	l0+8(FP),H
R	a5;a3:A	32(G),J;a4:
C	l0+8(FP),H
I$4,H,L;D	L,L;C(J)(L),J;W	J,a5;C	100a,L;A	J,E;A	G,J;R	a8;a5:C	100a,J;U$8,J,J;A	E,K;A	f,F;A	G,E;A	J,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn35910(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a9;A	32(J),G;AD$1,E;AA	a6;C	100a,L;U$8,L,P;D	P,P;C(G)(P),K;W	K,a7;A	J,E
C	l0+8(FP),H
A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn35914(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a9;A	G,J;C	100a,L;R	a8;a6:C	100a,L;a7:
C	l0+8(FP),H
I$4,H,H;D	H,H;C(G)(H),E;a8:C	L,80(J)
C E,r0+24(FP)
d(c)
a9:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn36098(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),L;U	L,J,L;A	32(E),P;Q$65536,L;An	a2
A	E,m+0(FP)
U$32,J,J;C	J,80(E);W	H,a1;D	H,J;AG(P)(J),J;Q$3,J;j	a0
C	H,l0+8(FP)
I$8,H,F;D	F,F;C(P)(F),F;W	F,a7;R	a9;a0:A$9560313,H;A$9130324,K;A$72,F;A$8967702,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;O Hp25(SB);R	a6;a1:A$9260885,H;A$9130324,K;A$71,F;A$8967702,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;O Hp25(SB);R	a5;a2:O Hp25(SB);a3:Af$0;R	a3;a4:
d(c)
a5:R	a5;a6:R	a6;a7:I$12,H,K;D	K,K;A$-1,F;C	F,(P)(K);a8:A E,8a;C H,16a;O ·gcasmFwdFn36099(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
C	80(K),F;I$32,F,F;C	F,80(K)
d(c)
a9:I$8,F,G;D	G,G;C(P)(G),G;I$20,G,G;D	G,G;C(P)(G),G;W	G,aa;AC	56(E),(J,L);v	L,G;AK	ad;I	G<<4,J,G;AC(G),(G,n);A	Ty4(SB),J;v	J,G;j	ac;C	F,68a;A(n),K;A	F,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a4;AQ$31,E,ab;A	32(K),P;A	K,E
C	l0+8(FP),H
C	68a,F;aa:I$16,F,F;D	F,F;C(P)(F),F;N	F,a9;R	a7;ab:A	K,E
C	l0+8(FP),H
R	a8;ac:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);Af$0

TEXT ·Fn36105(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	H,a1;A	32(E),J;D	H,L;AG(J)(L),L;Q$3,L;j	a0;I$8,H,F;D	F,F;C(J)(F),F;W	F,a5;I$8,H,G;R	a7;a0:A$9560313,H;A$9130324,K;A$219,F;A$8700958,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;O Hp25(SB);R	a4;a1:A$9260885,H;A$9130324,K;A$218,F;A$8700958,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;O Hp25(SB);R	a3;a2:
d(c)
a3:R	a3;a4:R	a4;a5:
d(c)
a6:I$16,F,L;A	G,F;A	L,G;a7:D	F,L;C(J)(L),L;Q$20,L;j	a8;I$8,F,L;D	L,L;C(J)(L),L;Q	L,K;AA	a9;a8:I$16,F,G;D	G,G;C(J)(G),G;N	G,a6;R	a5;a9:I$4,L,L;D	L,L;C(J)(L),L;W	L,aa;AC	56(E),(J,P);v	P,L;AK	ac;I	L<<4,J,J;AC(J),(J,n);A	Ty4(SB),H;v	H,J;j	ab;C	F,68a;C	G,64a;A(n),K;A	F,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a2;AQ$31,E,a5;A	32(K),J;A	K,E;C	68a,F;C	64a,G;aa:I$16,F,K;D	K,K;C(J)(K),K;D	G,G;C	K,(J)(G);W	F,a5;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);R	a5;ab:A	J,E;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Af$0

TEXT ·Fn36501(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	G,68a;U$16,G,J;A	32(E),L;C	J,80(E);W	F,a0
C	H,l0+8(FP)
A	F,J;R	a4;a0:U$8,G,F;A$1,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36500(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;Q$0,E
C	l2+16(FP),H
A$-1,K;AF	NE,H,K,H;a1:C	68a,K;C	K,80(G);A	H,E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:I	K,T,K;A	P,F;a4:C	F,80a;C	K,76a;I$108,H,P;D	P,P;C(L)(P),S;A$8196,X;U	S,X,T;Q	T,F;AF	HI,T,F,T;C	T,84a;W	T,a5;A	L,96a;A	P,88a;C	S,72a;I	H,S,G;A$8344,J;I	G,J,H;A	T,F;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	76a,K;C	80a,F;C	68a,G
C	l2+16(FP),J
A	96a,L;A	88a,P;C	72a,S;A$8196,X;C	84a,T;a5:I	S,T,S;C	S,(L)(P);A$8196,P;Q	P,S;j	a6;U$4,G,F;A$1,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36500(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;W	E,a7;A	32(G),L;A	G,E
C	l0+8(FP),H
C	76a,K;C	80a,F;C	68a,G
C	l2+16(FP),J
A$8196,X;C	84a,T;a6:U	T,F,P;N	P,a3;R	a0;a7:A$-1,H;R	a1

TEXT ·Fn36549(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	H,a1
A	E,m+0(FP)
W	K,a0
C	H,l0+8(FP)
R	a8;a0:A	32(E),G;R	a2;a1:
d(c)
a2:I$128,H,J;D	J,J;C(G)(J),J;W	J,a3;I$508,J,L;D	L,L;I$496,J,P;D	P,P;C(G)(P),P;AC	56(E),(S,X);C(G)(L),F;v	X,P;AK	a6;I	P<<4,S,G;AC(G),(G,n);A	Ty9(SB),L;v	L,G;j	a5;A(n),G;A	H,K;A	J,H;O(G)
A	m+0(FP),G
C	40(G),G;N	G,a4
d(c)
a3:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);R	a1;a4:
d(c)
a5:A	G,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A$16800,F;I	F,K,H;U$1,J,K;a8:C	H,56a;C	K,48a;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn36530(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),K;C	56a,H;I$112,H,F;D	F,F;C(K)(F),G;W	G,a9;A	F,64a;R	ag;a9:A E,8a;C H,16a;O ·gcasmFwdFn36467(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),G;C	56a,K;D	K,J;Y(G)(J),J;Q$1,J;AA	aa;I$1,K,J;D	J,J;k	f,(G)(J);R	ac;aa:I$128,K,J;D	J,J;C(G)(J),H;N	H,ab;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;C	56a,K;R	ac;ab:I$508,H,J;D	J,J;I$496,H,L;D	L,L;C(G)(L),L;AC	56(E),(P,S);C(G)(J),F;v	S,L;AK	ae;I	L<<4,P,G;AC(G),(G,n);A	Ty9(SB),J;v	J,G;j	ad;A(n),G;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),G;C	56a,K;ac:C	48a,J;Q$1,J;j	a7
C	l0+8(FP),H
R	a2;ad:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:A	H,G;ag:C	G,52a;I$28,G,F;D	F,F;I$24,G,G;D	G,G;C(K)(G),H;C(K)(F),K;C	K,60a;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	52a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	60a,H;N	H,af;A	64a,F;A	f,(K)(F);C	56a,H;R	a9

TEXT ·Fn36598(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),G;C	80(E),J;C	J,72a;U$16,J,L;C	L,76a;C	L,80(E);D	K,L;A	L,80a;C	f,(G)(L);A	·_consts+544(SB),L;C	f,(G)(L);U$4,J,K;A$10,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37981(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;A	32(G),J;C	72a,L;U$4,L,P;D	P,P;C(J)(P),P
C	l0+8(FP),S
Q	P,S;AA	a1;A	·_consts+544(SB),X;C(J)(X),X;W	X,a4;R	a1;a0:A	f,E
C E,r0+24(FP)
d(c)
a1:U$12,L,L;D	L,L
C	l3+20(FP),P
C	P,(J)(L);C	76a,F;D	F,L;C	S,(J)(L);A	G,E
C	l2+16(FP),H
A$9590165,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),G
C	40(G),J;N	J,a0;A	f,E;a2:C	72a,H;C	H,80(G)
C E,r0+24(FP)
d(c)
a3:I$1,P,P;a4:D	P,X;Y(J)(X),X;U$9,X,T;Q$5,T;Am	a3;Q$32,X;AA	a3;N	X,a1;A	80a,H;C	E,(J)(H);A$1,E;R	a2

TEXT ·Fn36673(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;U$32,G,J;A	32(E),L;C	J,80(E);N	H,a0;A	f,H;R	a3;a0:
A	E,m+0(FP)
C	G,68a;D	H,P;C(L)(P),P;Q	P,K;AT	LT,S;Q$0,K;AT	GE,X;Ag	X,S;AA	a2;I$4,H,P;D	P,P;C(L)(P),P;Q	P,F;AT	LT,S;Q$0,F;AT	GE,X;Ag	X,S;AA	a1;I$12,H,H;D	H,H;C(L)(H),H;I	K<<2,H,H;D	H,H;C(L)(H),H;I	F<<3,H,H;I$4,H,H;D	H,H;C(L)(H),H;R	a3;a1:D	J,S;C	F,(L)(S);U$28,G,G;D	G,G;U$1,P,P;C	P,(L)(G);I$100,H,H;A$9095395,K;A	J,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36630(SB)
A	m+0(FP),G
C	40(G),J;N	J,a4;A	G,E;C	68a,G;A	f,H;R	a3;a2:U$16,G,J;D	J,J;C	K,(L)(J);U$12,G,J;D	J,J;U$1,P,P;C	P,(L)(J);I$100,H,H;U$16,G,F;A$9095359,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36630(SB)
A	m+0(FP),G
C	40(G),J;N	J,a4;A	G,E;C	68a,G;A	f,H;a3:C	G,80(E);A	H,E
C E,r0+24(FP)
d(c)
a4:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn36767(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;C	80(E),J;C	J,76a;U$16,J,F;C	F,80(E);I$16,H,L;D	L,L;A	L,80a;C(G)(L),P;W	P,a0;I$24,H,P;D	P,P;C(G)(P),P;W	P,a2;I$20,H,J;D	J,J;C(G)(J),J;D	F,L;C	J,(G)(L);I$4,H,H;A$8850325,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36745(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),G;R	a1;a0:I$4,H,H;A$8521806,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36745(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),G;a1:
C	l0+8(FP),J
I$4,J,L;D	L,L;C(G)(L),L;D	J,P;C	L,(G)(P);A	J,H;C	76a,J;A	80a,L;a2:C(G)(L),P;I$1,P,P;C	P,(G)(L);Q$9,P;An	a3;I$4,H,H;A$9028173,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn36745(SB)
A	m+0(FP),G
C	40(G),J;N	J,a6;A	32(G),H
C	l0+8(FP),K
I$4,K,F;D	F,F;C(H)(F),F;D	K,J;C	F,(H)(J);A	G,E;C	76a,J;A	H,G;A	K,H;a3:I$12,H,K;D	K,K;C(G)(K),K;W	K,a4;D	H,H;C(G)(H),H;Q$0,H;A$23,H;AF	NE,H,f,H;R	a5;a4:A$23,H;a5:C	J,80(E);A	H,E
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn37008(SB),$304-36
M
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),F
C l3+28(FP),G
C	80(E),J;U$64,J,L;A	32(E),P;C	L,80(E);CBZ	K,a1
A	E,m+0(FP)
C	J,92a;C	L,84a;U$56,J,S;D	S,S;A$7719281312240119090,X;A	X,(P)(S);D	L,S;A$3684054920433006693,X;A	X,(P)(S);U$16,J,X;D	X,X;A	f,(P)(X);D	G,X;C(P)(X),X;U$48,J,T;D	T,T;C	X,(P)(T);D	F,X;A(P)(X),X;U$8,J,T;D	T,T;A	X,(P)(T);I$4,G,X;D	X,X;A(P)(X),X;U$44,J,T;D	T,T;A	X,(P)(T);I$12,G,X;D	X,X;A(P)(X),X;U$36,J,T;D	T,T;A	X,(P)(T);I$20,G,X;D	X,X;A(P)(X),X;U$28,J,T;D	T,T;A	X,(P)(T);I$28,G,G;D	G,G;C(P)(G),G;U$20,J,X;D	X,X;C	G,(P)(X);W	K,a0
C	H,l0+8(FP)
A	K,l1+16(FP)
A	P,280a;A	S,272a;A	K,F;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB)
A	m+0(FP),E
C	l0+8(FP),H
A	l1+16(FP),K
C	92a,J;C	84a,L;A	280a,P;A	272a,S;a0:C	80(E),F;C	F,100a;U$4,J,G;D	G,G;U$8,J,X;D	X,X;U$12,J,T;D	T,T;A	T,272a;U$16,J,Z;D	Z,Z;A	Z,264a;U$20,J,g;D	g,g;U$24,J,l;D	l,l;U$28,J,q;D	q,q;U$32,J,s;D	s,s;U$36,J,r;D	r,r;U$40,J,z;D	z,z;U$44,J,u;D	u,u;U$48,J,y;D	y,y;U$52,J,w;D	w,w;U$56,J,AE;D	AE,AE;U$60,J,AI;D	AI,AI;U$64,F,AN;C	AN,80a;C(P)(G),G;C	G,172a;C(P)(X),X;C	X,168a;C(P)(T),AP;C(P)(Z),n;C(P)(g),g;C	g,164a;C(P)(l),l;C	l,160a;C(P)(q),q;C	q,156a;C(P)(s),s;C	s,152a;C(P)(r),r;C	r,148a;C(P)(z),z;C	z,144a;C(P)(u),u;C	u,140a;C(P)(y),y;C	y,136a;C(P)(w),w;C	w,132a;C(P)(AE),AE;C	AE,128a;C(P)(AI),AI;C	AI,124a;C(P)(S),S;C	S,120a;A	f,c;R	a3;a1:C	J,80(E);A	f,E
C E,r0+32(FP)
d(c)
a2:C	88a,E;I$64,E,E;U$64,J,J;C	84a,L;C	120a,S;C	168a,X;A	272a,T;A	264a,Z;C	164a,g;C	160a,l;C	156a,q;C	152a,s;A	AP,r;A	AI,z;A	n,u;C	136a,y;A	c,w;A	H,AE;A	K,AI;C	80a,AN;A	J,K;A	G,n;A	E,H;A	F,AP;C	116a,c
A	m+0(FP),E
C	100a,F;C	172a,G;C	92a,J;a3:v$63,K;AS	a6;U$8,F,c;D	c,c;A	f,(P)(c);U$16,F,c;D	c,c;A	f,(P)(c);U$24,F,c;D	c,c;A	f,(P)(c);U$32,F,c;D	c,c;A	f,(P)(c);U$40,F,c;D	c,c;A	f,(P)(c);U$48,F,c;D	c,c;A	f,(P)(c);U$56,F,c;D	c,c;A	f,(P)(c);D	AN,c;A	f,(P)(c);A	f,c;R	a5;a4:C	84a,L;A	J,c;C	92a,J;a5:I	H,c,J;D	J,J;Y(P)(J),J;I	F,c,L;U$64,L,L;D	L,L;k	J,(P)(L);I$1,c,J;D	J,L;v	L,K;AS	a4;C	92a,J;C	84a,L;A	H,c;A	AN,H;a6:C	n,72a;C	AP,76a;A	E,288a;A$-20,E;C	E,104a;A	288a,E;R	a8;a7:I$2,n,n;C	n,104a;A	AP,n;A	AE,AP;A	w,AE;A	J,w;C	92a,J;A	u,J;A	q,u;A	y,q;A	J,y;C	92a,J;A	z,J;A	l,z;A	X,l;A	J,X;C	92a,J;a8:I	S,y,S;AH	S,n,n;I	w,r,w;AH	w,G,G;I	AE,z,AE;AH	AE,X,X;I	AI,u,AI;AH	AI,AP,AP;AM$16,n,n;I	s,n,s;AH	y,s,y;AM$20,y,y;I	S,y,S;AH	S,n,n;AM$24,n,n;I	n,s,s;AH	y,s,y;AM$25,y,y;AM$16,G,G;I	G,g,g;AH	g,r,r;AM$20,r,r;I	w,r,w;I	y,w,J;AH	G,w,G;AM$16,X,X;I	X,l,l;AH	l,z,z;AM$20,z,z;I	AE,z,w;AH	X,w,X;AM$24,X,X;AH	J,X,AE;I	l,X,X;AH	X,z,l;AM$16,AE,z;AM$16,AP,AE;I	q,AE,q;AH	u,q,u;AM$20,u,u;I	AI,u,AI;AH	AI,AE,AE;AM$24,AE,AE;I	AE,q,q;I	z,q,AP;AH	y,AP,y;AH	u,q,q;AM$20,y,u;I	u,J,J;AH	J,z,z;AM$24,z,z;I	z,AP,y;AH	u,y,u;AM$25,u,u;AM$24,G,G;I	g,G,g;AH	g,r,r;AM$25,r,r;I	w,r,w;AH	w,AE,AE;AM$16,AE,AE;I	AE,s,s;AH	r,s,r;AM$20,r,r;I	r,w,w;AH	w,AE,AE;AM$24,AE,AE;I	AE,s,s;AH	r,s,r;AM$25,r,r;AM$25,l,l;I	AI,l,AI;AH	AI,n,AP;AM$16,AP,AP;I	g,AP,g;AH	l,g,l;AM$20,l,l;I	AI,l,AI;AH	AI,AP,AP;AM$24,AP,AP;I	g,AP,g;AH	l,g,l;AM$25,l,l;AM$25,q,q;I	S,q,S;AH	S,G,G;AM$16,G,G;I	X,G,X;AH	q,X,q;AM$20,q,q;I	S,q,S;AH	S,G,G;AM$24,G,G;I	X,G,X;AH	q,X,q;AM$25,q,q;C	104a,n;AD$2,n;j	a7;C	w,108a;C	AI,112a;C	c,116a;C	H,88a;A	K,176a;I$4,H,n;D	n,n;A	n,256a;C(P)(n),L;C	L,96a;I$8,H,E;I$12,H,Z;D	Z,Z;A	Z,248a;C(P)(Z),T;I$16,H,AN;I$20,H,F;D	F,F;A	F,240a;C(P)(F),c;I$24,H,K;D	K,K;A	K,232a;C(P)(K),n;I$28,H,L;D	L,L;A	L,224a;C(P)(L),AI;I$32,H,w;I$40,H,Z;I$60,H,F;D	H,K;A	K,216a;C(P)(K),L;C	120a,K;I	S,K,S;AH	S,L,L;D	F,F;C(P)(F),S;C	172a,K;I	G,K,G;AH	G,S,G;I$56,H,S;D	S,S;A	S,208a;C(P)(S),K;C	168a,S;I	z,S,z;AH	z,K,K;I$52,H,z;D	z,z;A	z,200a;C(P)(z),S;C	76a,z;I	AE,z,AE;AH	AE,S,S;I$48,H,AE;D	AE,AE;A	AE,192a;C(P)(AE),z;C	72a,AE;I	AP,AE,AP;AH	AP,z,z;I$44,H,AP;D	AP,AP;A	AP,184a;C(P)(AP),AE;C	164a,AP;I	g,AP,g;AH	g,AE,g;D	Z,Z;C(P)(Z),AE;C	160a,AP;I	X,AP,X;AH	X,AE,X;I$36,H,AE;D	AE,AE;C(P)(AE),AP;C	156a,H;I	y,H,y;AH	y,AP,y;D	w,w;C(P)(w),AP;C	152a,H;I	s,H,s;AH	s,AP,s;C	148a,AP;I	r,AP,r;AH	r,AI,r;C	144a,AI;I	l,AI,l;AH	l,n,l;C	140a,n;I	q,n,q;AH	q,c,q;D	AN,AN;C(P)(AN),c;C	136a,H;I	u,H,u;AH	u,c,u;C	132a,c;I	J,c,J;AH	J,T,J;D	E,T;C(P)(T),E;A	216a,H;C	L,(P)(H);C	G,(P)(F);A	208a,H;C	K,(P)(H);A	200a,H;C	S,(P)(H);A	192a,H;C	z,(P)(H);A	184a,H;C	g,(P)(H);C	X,(P)(Z);C	y,(P)(AE);C	s,(P)(w);A	224a,H;C	r,(P)(H);A	232a,H;C	l,(P)(H);A	240a,H;C	q,(P)(H);C	u,(P)(AN);A	248a,H;C	J,(P)(H);C	128a,H;C	108a,K;I	K,H,K;AH	K,E,K;C	K,(P)(T);C	124a,K;C	112a,F;I	F,K,F;C	96a,G;AH	F,G,F;A	256a,G;C	F,(P)(G);C	72a,F;I$1,F,G;AD$1,F;AT	EQ,F;C	76a,J;I	J,F,F;A	176a,J;v$64,J;AS	a2;v$63,J;AS	a9;C	88a,H;C	116a,K;A	f,E;R	ad;a9:A	272a,H;C	F,(P)(H);A	264a,H;C	G,(P)(H)
A	m+0(FP),H
C	80(H),K;U$4,K,K;D	K,K;C	84a,F;C	F,(P)(K);A	f,E;R	ab;aa:I$4,E,E;ab:C(P)(K),F;I	F,E,F;D	F,F;k	f,(P)(F);C(P)(K),F;I	F,E,F;I$1,F,F;D	F,F;k	f,(P)(F);C(P)(K),F;I	F,E,F;I$2,F,F;D	F,F;k	f,(P)(F);C(P)(K),F;I	F,E,F;I$3,F,F;D	F,F;k	f,(P)(F);Q$60,E;j	aa;A	H,E;C	92a,J;R	a1;ac:A	L,E;ad:I	E,H,L;D	L,L;Y(P)(L),L;I	K,E,S;D	S,S;k	L,(P)(S);I$1,E,L;Q	L,J;AS	ac;R	a9

TEXT ·Fn37012(SB),$192-44
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),F
C l3+24(FP),G
C l4+28(FP),J
C l5+32(FP),L
C	80(E),P;U$64,P,S;A	32(E),X;C	S,80(E);CBZ	F,a0
A	E,m+0(FP)
C	P,40a;C	S,32a;U$56,P,T;D	T,T;A$7719281312240119090,Z;A	Z,(X)(T);D	S,T;A$3684054920433006693,Z;A	Z,(X)(T);U$16,P,Z;D	Z,Z;C	J,(X)(Z);D	L,J;C(X)(J),J;U$48,P,Z;D	Z,Z;C	J,(X)(Z);D	G,J;A(X)(J),J;U$12,P,Z;D	Z,Z;A	J,(X)(Z);I$4,L,J;D	J,J;A(X)(J),J;U$44,P,Z;D	Z,Z;A	J,(X)(Z);I$12,L,J;D	J,J;A(X)(J),J;U$36,P,Z;D	Z,Z;A	J,(X)(Z);I$20,L,J;D	J,J;A(X)(J),J;U$28,P,Z;D	Z,Z;A	J,(X)(Z);I$28,L,J;D	J,J;C(X)(J),J;U$20,P,L;D	L,L;C	J,(X)(L);I$8,G,G;D	G,G;C(X)(G),G;U$4,P,J;D	J,J;C	G,(X)(J);C	80(E),G;C	G,64a;U$4,P,J;D	J,J;U$8,P,L;D	L,L;U$12,P,Z;D	Z,Z;A	Z,168a;U$16,P,g;D	g,g;A	g,160a;U$20,P,l;D	l,l;U$24,P,q;D	q,q;U$28,P,s;D	s,s;U$32,P,r;D	r,r;U$36,P,z;D	z,z;U$40,P,u;D	u,u;U$44,P,y;D	y,y;U$48,P,w;D	w,w;U$52,P,AE;D	AE,AE;U$56,P,AI;D	AI,AI;U$60,P,AN;D	AN,AN;U$64,G,AP;C	AP,28a;C(X)(J),J;C	J,140a;C(X)(L),L;C	L,136a;C(X)(Z),n;C(X)(g),P;C(X)(l),l;C	l,132a;C(X)(q),q;C	q,128a;C(X)(s),s;C	s,124a;C(X)(r),r;C	r,120a;C(X)(z),z;C	z,116a;C(X)(u),u;C	u,112a;C(X)(y),y;C	y,108a;C(X)(w),w;C	w,104a;C(X)(AE),AE;C	AE,100a;C(X)(AI),AI;C	AI,96a;C(X)(AN),AN;C	AN,92a;C(X)(T),T;C	T,88a;C	f,84a;R	a2;a0:C	P,80(E);A	f,E;I$184,RSP,R29
C E,r0+40(FP)
d(c)
a1:C	36a,E;I$64,E,E;I$64,H,H;U$64,Z,Z;C	64a,G;A	T,J;C	136a,L;A	s,T;A	160a,g;A	P,l;C	128a,q;C	124a,s;C	120a,r;C	116a,z;A	F,u;C	108a,y;C	104a,w;C	100a,AE;C	96a,AI;C	92a,AN;C	28a,AP;A	Z,F;A	K,P;A	S,n;A	E,K
A	m+0(FP),E
C	32a,S;A	168a,Z;a2:v$63,F;AS	a5;U$8,G,S;D	S,S;A	f,(X)(S);U$16,G,S;D	S,S;A	f,(X)(S);U$24,G,S;D	S,S;A	f,(X)(S);U$32,G,S;D	S,S;A	f,(X)(S);U$40,G,S;D	S,S;A	f,(X)(S);U$48,G,S;D	S,S;A	f,(X)(S);U$56,G,S;D	S,S;A	f,(X)(S);D	AP,S;A	f,(X)(S);A	f,S;R	a4;a3:A	160a,g;a4:I	K,S,E;D	E,E;Y(X)(E),E;I	G,S,g;U$64,g,g;D	g,g;k	E,(X)(g);I$1,S,S;D	S,g;v	g,F;AS	a3
A	m+0(FP),E
C	32a,S;A	160a,g;C	H,84a;A	AP,K;A	K,H;a5:C	P,20a;C	n,24a;A	E,176a;A$-20,E;C	E,68a;A	176a,E;R	a7;a6:I$2,n,n;C	n,68a;A	AI,n;A	AE,AI;A	S,AE;C	32a,S;A	y,S;A	s,y;A	w,s;A	S,w;C	32a,S;A	u,S;A	q,u;A	L,q;A	S,L;C	32a,S;a7:I	T,w,T;AH	T,P,P;I	AE,z,AE;AH	AE,J,J;I	AI,u,AI;AH	AI,L,L;I	AN,y,AN;AH	AN,n,n;AM$16,P,P;I	r,P,r;AH	w,r,w;AM$20,w,w;I	T,w,T;AH	T,P,P;AM$24,P,P;I	P,r,r;AH	w,r,w;AM$25,w,w;AM$16,J,J;I	J,l,l;AH	l,z,z;AM$20,z,z;I	z,AE,AE;I	w,AE,S;AH	J,AE,J;AM$16,L,L;I	L,q,q;AH	q,u,u;AM$20,u,u;I	u,AI,AE;AH	L,AE,L;AM$24,L,L;AH	S,L,AI;I	L,q,L;AH	u,L,q;AM$16,AI,u;AM$16,n,AI;I	s,AI,s;AH	y,s,y;AM$20,y,y;I	AN,y,AN;AH	AN,AI,AI;AM$24,AI,AI;I	AI,s,s;I	u,s,n;AH	w,n,w;AH	y,s,s;AM$20,w,y;I	S,y,S;AH	S,u,u;AM$24,u,u;I	u,n,w;AH	y,w,y;AM$25,y,y;AM$24,J,J;I	J,l,l;AH	z,l,z;AM$25,z,z;I	z,AE,AE;AH	AE,AI,AI;AM$16,AI,AI;I	AI,r,r;AH	z,r,z;AM$20,z,z;I	AE,z,AE;AH	AE,AI,AI;AM$24,AI,AI;I	AI,r,r;AH	z,r,z;AM$25,z,z;AM$25,q,q;I	q,AN,AN;AH	AN,P,P;AM$16,P,P;I	l,P,l;AH	q,l,q;AM$20,q,q;I	AN,q,AN;AH	AN,P,P;AM$24,P,P;I	l,P,l;AH	l,q,q;AM$25,q,q;AM$25,s,s;I	T,s,T;AH	T,J,J;AM$16,J,J;I	L,J,L;AH	L,s,s;AM$20,s,s;I	T,s,T;AH	T,J,J;AM$24,J,J;I	L,J,L;AH	L,s,s;AM$25,s,s;C	68a,n;AD$2,n;j	a6;C	S,72a;C	y,148a;C	AE,76a;C	AN,80a;C	s,144a;C	K,36a;A	F,152a;I$4,K,n;D	n,n;C(X)(n),n;C	n,60a;I$8,K,E;D	E,E;C(X)(E),E;C	E,56a;I$12,K,g;D	g,g;C(X)(g),g;C	g,52a;I$16,K,Z;D	Z,Z;C(X)(Z),Z;C	Z,48a;I$20,K,AP;D	AP,AP;C(X)(AP),AP;C	AP,44a;I$24,K,G;D	G,G;C(X)(G),G;I$28,K,F;D	F,F;C(X)(F),F;I$32,K,n;D	n,n;C(X)(n),n;I$36,K,AN;D	AN,AN;C(X)(AN),AN;I$40,K,E;D	E,E;C(X)(E),E;I$44,K,AE;D	AE,AE;C(X)(AE),AE;I$48,K,g;D	g,g;C(X)(g),g;I$52,K,S;D	S,S;C(X)(S),S;I$56,K,Z;D	Z,Z;C(X)(Z),Z;I$60,K,y;D	y,y;C(X)(y),y;D	K,K;C(X)(K),K;D	H,AP;C	88a,s;I	T,s,T;AH	T,K,K;C	K,(X)(AP);I$60,H,K;D	K,K;C	140a,T;I	J,T,J;AH	J,y,J;C	J,(X)(K);I$56,H,K;D	K,K;C	136a,J;I	u,J,u;AH	u,Z,Z;C	Z,(X)(K);I$52,H,K;D	K,K;C	24a,Z;I	AI,Z,u;AH	S,u,S;C	S,(X)(K);I$48,H,K;D	K,K;C	20a,S;I	P,S,P;AH	g,P,P;C	P,(X)(K);I$44,H,K;D	K,K;C	132a,P;I	l,P,g;AH	g,AE,g;C	g,(X)(K);I$40,H,K;D	K,K;C	128a,g;I	L,g,L;AH	L,E,L;C	L,(X)(K);I$36,H,K;D	K,K;C	124a,L;I	w,L,l;AH	l,AN,l;C	l,(X)(K);I$32,H,K;D	K,K;C	120a,l;I	r,l,r;AH	r,n,r;C	r,(X)(K);I$28,H,K;D	K,K;C	116a,r;I	z,r,z;AH	z,F,F;C	F,(X)(K);I$24,H,K;D	K,K;C	112a,F;I	q,F,q;AH	q,G,G;C	G,(X)(K);I$20,H,K;D	K,K;C	108a,G;D	144a,q;I	q,G,q;C	44a,z;AH	q,z,q;C	q,(X)(K);I$16,H,K;D	K,K;C	104a,q;D	148a,z;I	z,q,z;C	48a,u;AH	z,u,z;C	z,(X)(K);I$12,H,K;D	K,K;C	100a,z;C	72a,u;I	u,z,u;C	52a,y;AH	u,y,u;C	u,(X)(K);I$8,H,K;D	K,K;C	96a,u;C	76a,y;I	y,u,y;C	56a,w;AH	y,w,y;C	y,(X)(K);I$4,H,K;D	K,K;C	92a,y;C	80a,w;I	w,y,w;C	60a,AE;AH	w,AE,w;C	w,(X)(K);I$1,S,K;AD$1,S;AT	EQ,S;I	Z,S,S;A	152a,Z;v$64,Z;AS	a1;v$63,Z;AS	a8;C	84a,F;A	f,E;R	ac;a8:A	168a,H;C	S,(X)(H);A	160a,H;C	K,(X)(H)
A	m+0(FP),H
C	80(H),K;U$4,K,K;D	K,K;C	32a,F;C	F,(X)(K);A	f,E;R	aa;a9:I$4,E,E;aa:C(X)(K),F;I	F,E,F;D	F,F;k	f,(X)(F);C(X)(K),F;I	F,E,F;I$1,F,F;D	F,F;k	f,(X)(F);C(X)(K),F;I	F,E,F;I$2,F,F;D	F,F;k	f,(X)(F);C(X)(K),F;I	F,E,F;I$3,F,F;D	F,F;k	f,(X)(F);Q$60,E;j	a9;A	H,E;C	40a,P;R	a0;ab:A	G,E;ac:I	E,H,G;D	G,G;Y(X)(G),G;I	F,E,J;D	J,J;k	G,(X)(J);I$1,E,G;Q	G,Z;AS	ab;R	a8

TEXT ·Fn37018(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),F
A	32(E),G;I$228,H,J;D	J,J;Y(G)(J),L;N	L,a0;A	f,J;R	a1;a0:A	J,48a;A E,8a;C H,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
I$224,H,K;D	K,K;C	f,(G)(K);A	48a,K;k	f,(G)(K)
C	l1+12(FP),K
A	l2+16(FP),F
A$-1,J;a1:W	F,a2;C	J,40a;I$224,H,L;D	L,L;A	L,48a;C(G)(L),P;A	f,S;R	a3;a2:A	J,E
C E,r0+24(FP)
d(c)
a3:Q$168,P;j	a4;C	S,44a;A E,8a;C H,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),G;A	48a,K;C	f,(G)(K)
C	l0+8(FP),H
C	l1+12(FP),K
A	l2+16(FP),F
C	40a,J;A	48a,L;C	44a,S;A	f,P;a4:A$168,X;U	P,X,T;U	S,F,Z;I	S,K,g;Q	T,Z;AS	a5;A	Z,T;a5:W	T,aa;AB$3,T,Z;Q$4,T;Am	a6;A	f,l;R	ab;a6:A	f,l;a7:I	P,l,P;I	P,H,P;I	g,l,g;R	a9;a8:U$1,Z,Z;I$1,P,P;I$1,g,g;a9:D	P,l;Y(G)(l),q;D	g,s;Y(G)(s),s;AH	q,s,q;k	q,(G)(l);Q$1,Z;j	a8;aa:C(G)(L),P;I	P,T,P;C	P,(G)(L);I	S,T,S;Q	S,F;AS	a3;R	a2;ab:I	H,P,q;I	l,q,q;D	q,s;Y(G)(s),r;I	g,l,z;D	z,u;Y(G)(u),u;AH	r,u,r;k	r,(G)(s);I$1,q,s;D	s,s;Y(G)(s),r;I$1,z,u;D	u,u;Y(G)(u),u;AH	r,u,r;k	r,(G)(s);I$2,q,s;I$2,z,r;D	r,r;Y(G)(r),r;D	s,s;Y(G)(s),u;AH	r,u,r;k	r,(G)(s);I$3,q,q;D	q,q;Y(G)(q),s;I$3,z,r;D	r,r;Y(G)(r),r;AH	r,s,s;k	s,(G)(q);I$4,l,l;AB$-4,T,q;Q	l,q;j	ab;W	Z,aa;R	a7

TEXT ·Fn37023(SB),$64-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),F
A	32(E),G;I$228,H,J;D	J,J;Y(G)(J),L;N	L,a0;A	f,J;R	a1;a0:A	J,48a;A E,8a;C H,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
I$224,H,K;D	K,K;C	f,(G)(K);A	48a,K;k	f,(G)(K)
C	l1+12(FP),K
A	l2+16(FP),F
A$-1,J;a1:W	F,a2;C	J,40a;I$224,H,L;D	L,L;A	L,48a;C(G)(L),P;A	f,S;R	a3;a2:A	J,E
C E,r0+24(FP)
d(c)
a3:Q$136,P;j	a4;C	S,44a;A E,8a;C H,16a;O ·gcasmFwdFn36922(SB)
A	m+0(FP),E
A	32(E),G;A	48a,K;C	f,(G)(K)
C	l0+8(FP),H
C	l1+12(FP),K
A	l2+16(FP),F
C	40a,J;A	48a,L;C	44a,S;A	f,P;a4:A$136,X;U	P,X,T;U	S,F,Z;I	S,K,g;Q	T,Z;AS	a5;A	Z,T;a5:W	T,aa;AB$3,T,Z;Q$4,T;Am	a6;A	f,l;R	ab;a6:A	f,l;a7:I	P,l,P;I	P,H,P;I	g,l,g;R	a9;a8:U$1,Z,Z;I$1,P,P;I$1,g,g;a9:D	P,l;Y(G)(l),q;D	g,s;Y(G)(s),s;AH	q,s,q;k	q,(G)(l);Q$1,Z;j	a8;aa:C(G)(L),P;I	P,T,P;C	P,(G)(L);I	S,T,S;Q	S,F;AS	a3;R	a2;ab:I	H,P,q;I	l,q,q;D	q,s;Y(G)(s),r;I	g,l,z;D	z,u;Y(G)(u),u;AH	r,u,r;k	r,(G)(s);I$1,q,s;D	s,s;Y(G)(s),r;I$1,z,u;D	u,u;Y(G)(u),u;AH	r,u,r;k	r,(G)(s);I$2,q,s;I$2,z,r;D	r,r;Y(G)(r),r;D	s,s;Y(G)(s),u;AH	r,u,r;k	r,(G)(s);I$3,q,q;D	q,q;Y(G)(q),s;I$3,z,r;D	r,r;Y(G)(r),r;AH	r,s,s;k	s,(G)(q);I$4,l,l;AB$-4,T,q;Q	l,q;j	ab;W	Z,aa;R	a7

TEXT ·Fn37084(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;A	·_consts+48(SB),G;C(F)(G),F;AC	56(E),(G,J);v	J,F;AK	a4;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	a3
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(n),K;A$52,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a0;W	E,a2;C	E,68a;A	32(K),F;I$48,E,G;D	G,G
C	l0+8(FP),J
C	J,(F)(G);D	E,G;C	f,(F)(G);I$4,E,G;D	G,G
C	l1+12(FP),J
C	J,(F)(G);A	K,E;A$9582957,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$8,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9360477,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$12,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9510092,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$28,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9510910,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$32,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9582496,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$36,G,G;D	G,G;C	E,(F)(G);A	K,E;A$26753144,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$40,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9436744,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$44,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9510599,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$16,G,G;D	G,G;C	E,(F)(G);A	K,E;A$8397116,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a0;A	32(K),F;C	68a,G;I$20,G,G;D	G,G;C	E,(F)(G);A	K,E;A$9242706,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a1;a0:A	f,E
C E,r0+16(FP)
d(c)
a1:A	32(K),H;C	68a,K;I$24,K,F;D	F,F;C	E,(H)(F);A	K,E;a2:
C E,r0+16(FP)
d(c)
a3:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);Af$0

TEXT ·Fn37195(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	a8;a0:A	32(E),G;U$32,F,F;C	F,80(E);A	·_consts+48(SB),F;C(G)(F),F;AC	56(E),(G,J);v	J,F;AK	a7;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(n),K;A$28,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a3;W	E,a2;A	32(K),H;I$8,E,F;D	F,F;A	f,(H)(F);I$24,E,G;D	G,G;C	f,(H)(G);I$16,E,G;D	G,G;A	f,(H)(G);D	E,G;A	f,(H)(G)
C	l1+12(FP),J
C	J,(H)(F)
C	l0+8(FP),F
W	F,a5;W	J,a1;I$4,J,L;D	L,L;C(H)(L),L;Q$9,L;j	a1;I$8,J,J;D	J,J;C(H)(J),J;W	J,a1;D	J,J;Y(H)(J),J;Q$32,J;AA	a5;a1:I$64,F,F;D	F,F;C(H)(F),J;C	J,(H)(G);C	E,(H)(F);R	a5;a2:C	E,84a;A	K,E
C	l0+8(FP),H
A	f,K
C	l1+12(FP),F
A$9768116,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),L
C	40(L),P;W	P,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:C	84a,E;A	L,K;a5:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+16(FP)
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Af$0;R	a8

TEXT ·Fn37363(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),F
C l3+28(FP),G
k(E),Ar;A$4294967295,J;v	J,K;At	a0;A	32(E),H;R	a4;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	K,l1+16(FP)
C	F,l2+24(FP)
C	G,l3+28(FP)
N	F,a3;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;N	E,a1
A	m+0(FP),K
A	32(K),H
C	l3+28(FP),G
R	a4;a1:C	E,96a
A	m+0(FP),E
A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;W	E,a2
A	m+0(FP),J
A	32(J),L;A	J,K;A	L,F;C	96a,H;R	a7;a2:
A	m+0(FP),E
C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),H
C	l3+28(FP),G
R	a4;a3:A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;N	E,a6
C	l3+28(FP),G
A	F,H;a4:W	G,a5;I$4,G,K;D	K,K;C	f,(H)(K);D	G,K;A$14,F;C	F,(H)(K);a5:A	f,E
C E,r0+32(FP)
d(c)
a6:
C	l2+24(FP),H
a7:C	E,100a;I$16,E,J;D	J,J;A	f,(F)(J);I$8,E,J;D	J,J
A	l1+16(FP),L
A	L,(F)(J);I$4,E,J;D	J,J;A	J,112a;C	H,(F)(J);D	E,J;A$1,P;k	P,(F)(J);I$1,E,J;D	J,J;A	J,104a
C	l2+24(FP),P
Q$0,P;AT	EQ,P;k	P,(F)(J);A	K,E;A	H,K;A	L,F
C	l3+28(FP),G
C	l0+8(FP),H
A E,8a;V(H,K),16a;A F,24a;C G,32a;O ·gcasmFwdFn37434(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;N	L,ab;AU$31,E,a9;A	32(J),K;A	104a,F;Y(K)(F),F;Q$1,F;j	a8;A	112a,F;C(K)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
a8:A	J,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E;R	aa;a9:C	100a,E;aa:
C E,r0+32(FP)
d(c)
ab:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn37375(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
k(E),Ar;A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;N	E,a0
A	m+0(FP),E
A	32(E),G;A	f,H;R	a2;a0:C	E,76a
A	m+0(FP),E
A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;W	E,a1
A	m+0(FP),J
A	32(J),G;I$16,E,L;D	L,L;A	f,(G)(L);I$8,E,L;D	L,L;A$24,P;A	P,(G)(L);I$4,E,L;D	L,L;C	76a,P;C	P,(G)(L);D	E,L;A$1,P;k	P,(G)(L);I$1,E,L;D	L,L;k	P,(G)(L);A	E,H;A	J,E;R	a2;a1:
A	m+0(FP),E
C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;A	f,H;a2:N	H,a4
C	l0+8(FP),H
AD$8,H;AA	a3;I$8,H,K;I$12,H,H;D	H,H;C	f,(G)(H);D	K,H;A$14,K;C	K,(G)(H);a3:A$-1,E
C E,r0+24(FP)
d(c)
a4:C	H,80a;D	H,J;Y(G)(J),L;Q$1,L;j	a5;I$16,H,L;D	L,L;A(G)(L),P;I$4,P,S;v	S,P;AS	a5;I$8,H,X;D	X,X;A(G)(X),X;v	S,X;Am	a5;I$4,H,X;D	X,X;C(G)(X),X;W	X,a6;A	J,88a;A	G,96a;A	S,(G)(L);I	P,X,H;A$9844191,K;A$4,F;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),E
C	80a,H;A	96a,G;A	88a,J;R	a6;a5:k	f,(G)(J);a6:
C	l1+12(FP),L
I$24,L,P;D	P,P;Y(G)(J),S;C(G)(P),P;Q$1,S;j	a7;I$16,H,S;D	S,S;A(G)(S),X;CMN$5,X;AS	a7;I$4,X,T;I$8,H,Z;D	Z,Z;A(G)(Z),Z;v	T,Z;Am	a7;I$4,H,Z;D	Z,Z;C(G)(Z),Z;W	Z,a8;A	T,(G)(S);I	Z,X,S;D	S,S;C	P,(G)(S);R	a8;a7:k	f,(G)(J);a8:I$32,L,P;D	P,P;A(G)(P),P
C	l2+16(FP),K
W	K,ac;Y(G)(J),S;Q$1,S;j	a9;I$16,H,S;D	S,S;A(G)(S),X;CMN$9,X;AS	a9;I$8,X,T;I$8,H,Z;D	Z,Z;A(G)(Z),Z;v	T,Z;Am	a9;I$4,H,Z;D	Z,Z;C(G)(Z),Z;W	Z,aa;A	T,(G)(S);I	X,Z,S;D	S,S;A	P,(G)(S);R	aa;a9:k	f,(G)(J);aa:I$40,L,L;D	L,L;Y(G)(J),P;A(G)(L),L;Q$1,P;j	ab;I$16,H,P;D	P,P;A(G)(P),S;CMN$9,S;AS	ab;I$8,S,X;I$8,H,T;D	T,T;A(G)(T),T;v	X,T;Am	ab;I$4,H,T;D	T,T;C(G)(T),T;W	T,ag;A	X,(G)(P);I	S,T,P;D	P,P;A	L,(G)(P);R	ag;ab:k	f,(G)(J);R	ag;ac:Y(G)(J),S;Q$1,S;j	ad;I$16,H,S;D	S,S;A(G)(S),X;CMN$5,X;AS	ad;I$4,X,T;I$8,H,Z;D	Z,Z;A(G)(Z),Z;v	T,Z;Am	ad;I$4,H,Z;D	Z,Z;C(G)(Z),Z;W	Z,ae;A	T,(G)(S);I	X,Z,S;D	S,S;C	P,(G)(S);R	ae;ad:k	f,(G)(J);ae:I$40,L,L;D	L,L;Y(G)(J),P;C(G)(L),L;Q$1,P;j	af;I$16,H,P;D	P,P;A(G)(P),S;CMN$5,S;AS	af;I$4,S,X;I$8,H,T;D	T,T;A(G)(T),T;v	X,T;Am	af;I$4,H,T;D	T,T;C(G)(T),T;W	T,ag;A	X,(G)(P);I	S,T,P;D	P,P;C	L,(G)(P);R	ag;af:k	f,(G)(J);ag:Y(G)(J),J;N	J,aj
C	l0+8(FP),K
AD$8,K;AA	ah;I$8,K,F;I$12,K,K;D	K,K;C	f,(G)(K);D	F,K;A$20,F;C	F,(G)(K);ah:I$1,H,K;D	K,K;Y(G)(K),K;Q$1,K;j	ai;I$4,H,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	80a,H;ai:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A$-1,E
C E,r0+24(FP)
d(c)
aj:I$4,H,L;D	L,L;A	L,88a;C(G)(L),K;Q$1,J;j	ak;I$16,H,J;D	J,J;A(G)(J),G;R	al;ak:A	f,G;al:
C	l0+8(FP),H
A	G,F;A E,8a;V(H,K),16a;A F,24a;O ·gcasmFwdFn37437(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,an;C	E,84a;A	32(G),K;C	80a,H;I$1,H,F;D	F,F;Y(K)(F),F;Q$1,F;j	am;A	88a,F;C(K)(F),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);C	80a,H
A	m+0(FP),G
am:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);C	84a,E
C E,r0+24(FP)
d(c)
an:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn37417(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),F
A	32(E),J;I$48,H,L;D	L,L;A(J)(L),L;v	L,K;AK	ac
A	E,m+0(FP)
C	H,l0+8(FP)
A	K,l1+16(FP)
C	F,l2+24(FP)
W	F,a0;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;Q$65536,E;AK	ab;A	K,E
C	l0+8(FP),H
A	l1+16(FP),K
A	F,J
C	l2+24(FP),F
a0:I$24,H,L;D	L,L;Y(J)(L),L;AU$1,L,a2;AD$8,H;AA	a1;I$8,H,K;I$12,H,H;D	H,H;C	f,(J)(H);D	K,H;A$25,K;C	K,(J)(H);a1:A$-1,E
C E,r0+32(FP)
d(c)
a2:I$8,H,G;C	G,96a;A	f,F;A E,8a;C H,16a;A K,24a;V(F,G),32a;O ·gcasmFwdFn37387(SB);C 40a,E;N	E,a3;A	f,E;R	a4;a3:
A	m+0(FP),J
A	32(J),L;I$48,E,P;D	P,P;C(L)(P),H;A	J,E;A	f,K;A	f,F;C	96a,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn37517(SB);C 32a,E;a4:W	E,aa;C	E,100a
C	l2+24(FP),H
N	H,a5;A	f,F;R	a6;a5:
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),F
C	l2+24(FP),G
I	E,G,J;U$1,J,J;D	J,J;Y(F)(J),F;Q$47,F;AT	EQ,F;C	100a,E;a6:C	F,92a;A	E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;C	100a,G;I	E,G,G;U$1,G,G;D	G,G;Y(F)(G),G;Q$47,G;AT	EQ,G;C	92a,J;Q	G,J;AA	a8
C	l0+8(FP),H
AD$8,H;AA	a7;I$12,H,H;D	H,H;C	f,(F)(H);C	96a,H;D	H,H;A$18,K;C	K,(F)(H);a7:A$-1,E
C E,r0+32(FP)
d(c)
a8:A	K,E
C	l0+8(FP),H
A	l1+16(FP),K
C	l2+24(FP),F
A	f,G;A E,8a;C H,16a;A K,24a;V(F,G),32a;O ·gcasmFwdFn37450(SB);C 40a,E
A	m+0(FP),J
C	40(J),J;W	J,a9;A	f,E
C E,r0+32(FP)
d(c)
a9:
C E,r0+32(FP)
d(c)
aa:A$-1,E
C E,r0+32(FP)
d(c)
ab:
C	l0+8(FP),H
A	F,J;ac:AD$8,H;AA	ad;I$8,H,K;I$12,H,H;D	H,H;C	f,(J)(H);D	K,H;A$18,K;C	K,(J)(H);ad:A$-1,E
C E,r0+32(FP)
d(c)

TEXT ·Fn37486(SB),$128-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C	80(E),L;U$16,L,P;A	32(E),S;C	P,80(E);N	H,a0;A	f,F;R	a8;a0:I$24,K,P;D	P,P;A(S)(P),P;U$8,L,X;D	X,X;A	P,(S)(X);AC	56(E),(P,S);C	F,X;v	S,X;AK	ac;I	X<<4,P,P;AC(P),(P,n);A	Ty12(SB),S;v	S,P;j	ab
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	L,92a;A	X,112a;A(n),P;U$8,L,F;A	K,H;A	G,K;A$8,G;A$14,J;O(P)
A	m+0(FP),L
C	40(L),P;N	P,a2
C	l0+8(FP),P
I$8,P,F;AU$63,E,a4;AD$8,P;AA	a1;A	32(L),S;I$12,P,P;D	P,P;C	f,(S)(P);D	F,P;A$18,X;C	X,(S)(P);a1:AC	56(L),(P,S);A	112a,X;v	S,X;AK	aa;I	X<<4,P,P;AC(P),(E,n);A	Ty12(SB),H;v	H,E;j	a9;A(n),P;A	L,E
C	l1+12(FP),H
C	l3+20(FP),K
A$12,G;A$4,J;O(P)
A	m+0(FP),L
C	40(L),P;W	P,a3;a2:A	f,E
C E,r0+24(FP)
d(c)
a3:A	L,E;C	92a,L;A	f,F;R	a8;a4:C	F,96a;A	E,104a;A	L,E;A$64,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,100a;N	E,a5
A	m+0(FP),E
C	96a,H;A$14,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),G
A	32(G),J;A	G,K;C	100a,F;R	a6;a5:
A	m+0(FP),K
A	32(K),F;I$8,E,G;D	G,G;C	f,(F)(G);D	E,G;A	f,(F)(G);I$32,E,G;D	G,G;A	f,(F)(G);I$40,E,G;D	G,G;k	f,(F)(G);I$44,E,G;D	G,G;A$4294967296,J;A	J,(F)(G);I$12,E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn1855(SB)
A	m+0(FP),K
A	32(K),J;C	100a,F;I$56,F,G;D	G,G;A	f,(J)(G);I$52,F,G;D	G,G;Ac	f,(J)(G);a6:N	F,a7;A	K,E;C	92a,L;A	f,F;R	a8;a7:I$8,F,H;D	H,H
C	l3+20(FP),G
C	G,(J)(H);I$4,F,H;D	H,H
C	l2+16(FP),G
C	G,(J)(H);D	F,H
C	l1+12(FP),G
C	G,(J)(H);I$24,F,H;D	H,H;A	104a,G;A$9223372036854726911,L;AB	L,G,G;A	G,(J)(H);A	K,E;C	92a,L;a8:C	L,80(E);A	F,E
C E,r0+24(FP)
d(c)
a9:A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Af$0

TEXT ·Fn37493(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;Q$1,F;j	a9;W	K,a9;W	J,a9;I$8,H,F;AU$0,G,a1;AD$8,H;AA	a0;I$12,H,H;D	H,H;C	f,(L)(H);D	F,H;A$24,K;C	K,(L)(H);a0:A	f,E
C E,r0+32(FP)
d(c)
a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	J,l4+24(FP)
C	F,84a;A$28,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;N	E,a3
C	l0+8(FP),H
AD$8,H;AA	a2
A	m+0(FP),K
A	32(K),K;I$12,H,H;D	H,H;C	f,(K)(H);C	84a,H;D	H,H;A$14,F;C	F,(K)(H);a2:A	f,E
C E,r0+32(FP)
d(c)
a3:C	E,80a
A	m+0(FP),E
C	l4+24(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,68a;I$1,E,H;C	H,72a
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;W	E,a4;C	68a,J;AD$1,J;AA	a4;C	E,76a;A	F,96a;A	E,H;C	72a,F;A	K,E
C	l4+24(FP),K
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	76a,E
A	m+0(FP),K
A	96a,F;a4:C	80a,G;D	G,J;C	E,(F)(J);N	E,a6
C	l0+8(FP),J
AD$8,J;AA	a5;I$12,J,J;D	J,J;C	f,(F)(J);C	84a,J;D	J,J;A$14,L;C	L,(F)(J);a5:A	K,E;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E
C E,r0+32(FP)
d(c)
a6:A	J,88a;I$16,G,J;I$24,G,L;D	L,L;C	f,(F)(L);D	J,J;A	f,(F)(J);A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
A$23644,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·Fn37486(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a8;N	E,a7;A	32(J),K;A	88a,F;C(K)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E;a7:
C E,r0+32(FP)
d(c)
a8:A	f,E
C E,r0+32(FP)
d(c)
a9:AD$8,H;AA	aa;I$8,H,K;I$12,H,H;D	H,H;C	f,(L)(H);D	K,H;A$18,K;C	K,(L)(H);aa:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn3765(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
k(E),Ar;W	K,a1;A	32(E),F;Q$1,K;AA	a0;A	f,E;A	f,G;R	a6;a0:A	f,E;A	f,K;R	a3;a1:A	f,E;a2:D	E,H;AH	H>>11,E,H;I	H<<15,H,E
C E,r0+16(FP)
d(c)
a3:I	E,H,H;D	H,H;Y(F)(H),H;A	·_consts+304(SB),G;I	G,H,H;D	H,H;Y(F)(H),H;I	K,H,H;I	H<<10,H,H;D	H,K;AH	K>>6,H,H;a4:I	H<<3,H,E;R	a2;a5:A	J,E;a6:I	E,H,J;D	J,L;Y(F)(L),L;A	·_consts+304(SB),P;I	P,L,L;D	L,L;Y(F)(L),L;I	G,L,G;I	G<<10,G,G;I$1,J,J;D	J,J;Y(F)(J),J;I	P,J,J;D	J,J;Y(F)(J),J;D	G,L;AH	L>>6,G,G;I	J,G,G;I	G<<10,G,G;D	G,J;AH	J>>6,G,G;I$2,E,J;AB$-2,K,L;Q	J,L;j	a5;AQ$0,K,a7;A	G,H;R	a4;a7:A	J,E;A	G,K;R	a3

TEXT ·Fn37778(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),L;C	L,100a;U$16,L,P;C	P,80(E);U$8,L,K;A$28254708,F;A$28254712,G;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),L
A	32(L),P;AD$1,E;AA	a0;C	E,116a;A	·_consts+1824(SB),S;C	100a,X;U$4,X,K;C(P)(S),P;C	P,112a;A	L,E
C	l1+12(FP),H
A$28254700,F;A$28254704,G;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),L
A	32(L),P;AD$1,E;j	a1;a0:A	·_consts+544(SB),H;A$44,K;C	K,(P)(H);A$-1,E;R	a4;a1:C	E,108a;A	·_consts+1832(SB),K;C(P)(K),K;C	K,104a;A	L,E;C	112a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,96a
A	m+0(FP),E
C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),H
AC	104(H),(K,F);A	248(K),K;C	96a,G;C	108a,J;C	104a,L;A	E,P;A	F,E;C	112a,F;A	K,S;C	116a,K;O(S);AB$65535,E,K;N	K,a2
A	m+0(FP),H
A	f,E;R	a3;a2:
A	m+0(FP),H
A	32(H),F;A	·_consts+544(SB),G;C	K,(F)(G);A$-1,E;a3:A	H,L;a4:C	100a,H;C	H,80(L)
C E,r0+16(FP)
d(c)

TEXT ·Fn37898(SB),$32-20
M
A m+0(FP),E
AL l0+8(FP),F0
AL	F0,E;AB$2147483647,E,H;C	H,20a;D	20a,K;AL	H,F1;A$1057791829,H;Q	H,K;Am	ao;A$1092616193,H;Q	H,K;Am	a0;AL	f,F2;BG	F1,F2,F2;AL$(1.0),F3;AZ	F3,F2,F1;R	by;a0:AZ	F1,F1,F1;AL	F1,H;AB$2147483647,H,K;A$1100331076,F;Q	F,K;Am	a2;A$2139095040,F;Q	F,K;AS	am;AU$31,H,a1;AL$(1.0),F7;AL$(-1.0),F1;R	an;a1:A$1118925336,H;Q	H,K;Am	a4;AL	·gcf32_7f000000(SB),F2;AW	F1,F2,F1;AL$(1.0),F7;R	an;a2:A$1051816473,F;Q	F,K;AK	a3;A$855638016,H;Q	H,K;Am	am;A	f,H;AL	f,F3;R	ac;a3:A$1065686417,F;Q	F,K;At	a9;a4:AL	·gcf32_3fb8aa3b(SB),F2;AW	F1,F2,F2;FCVTSD	F1,F3;t	F3,H;AB$-9223372036854775808,H,H;AO$4602678819172646912,H,H;t	H,F3;FCVTDS	F3,F3;AZ	F3,F2,F2;Az	F2,F2;AA	a5;A	f,H;R	a8;a5:AL	·gcf32_cf000000(SB),F3;Az	F3,F2;AS	a6;A$-2147483648,H;R	a8;a6:AL	·gcf32_4f000000(SB),F3;Az	F2,F3;AS	a7;A$2147483647,H;R	a8;a7:FCVTZSSW	F2,H;a8:SCVTFWS	H,F2;AL	·gcf32_3717f7d1(SB),F3;AW	F2,F3,F3;AL	·gcf32_bf317180(SB),F4;AW	F2,F4,F2;AZ	F1,F2,F1;R	ab;a9:AQ$31,H,aa;AL	·gcf32_bf317180(SB),F2;AZ	F1,F2,F1;AL	·gcf32_3717f7d1(SB),F3;A$1,H;R	ab;aa:AL	·gcf32_3f317180(SB),F2;AZ	F1,F2,F1;AL	·gcf32_b717f7d1(SB),F3;A$-1,H;ab:AY	F3,F1,F2;AY	F2,F1,F4;AY	F3,F4,F3;AL	F2,F1;ac:AL$(0.5),F2;AW	F1,F2,F4;AW	F1,F4,F5;AL	·gcf32_3acf3010(SB),F6;AW	F5,F6,F6;AL	·gcf32_bd088868(SB),F7;AZ	F7,F6,F6;AW	F5,F6,F6;AL$(1.0),F7;AZ	F7,F6,F6;AW	F6,F4,F4;AL$(3.0),F8;AY	F4,F8,F4;AY	F4,F6,F6;AW	F4,F1,F4;AL$(6.0),F8;AY	F4,F8,F4;BG	F4,F6,F4;AW	F4,F5,F4;N	H,ad;AW	F4,F1,F2;AY	F5,F2,F2;AY	F2,F1,F1;R	an;ad:AY	F3,F4,F4;AW	F4,F1,F4;AY	F3,F4,F3;AY	F5,F3,F3;AD$1,H;j	ae;AY	F3,F1,F3;AW	F3,F2,F2;AL$(-0.5),F3;AZ	F2,F3,F1;R	an;ae:Q$1,H;j	ag;AL$(-0.25),F4;Az	F4,F1;BPL	af;AZ	F1,F2,F2;AY	F2,F3,F2;AL$(-2.0),F3;AW	F3,F2,F1;R	an;af:AY	F3,F1,F2;AZ	F2,F2,F2;AZ	F7,F2,F1;R	an;ag:Ak$23,H,K;A$1065353216,F;I	F,K,K;AL	K,F2;Q$57,H;Am	aj;AY	F3,F1,F1;AZ	F1,F7,F1;Q$128,H;j	ah;AZ	F1,F1,F1;AL	·gcf32_7f000000(SB),F2;AW	F2,F1,F1;R	ai;ah:AW	F1,F2,F1;ai:AL$(-1.0),F2;AZ	F2,F1,F1;R	an;aj:A$1065353216,K;U	H<<23,K,K;AL	K,F4;Q$22,H;AS	ak;AY	F4,F7,F4;AY	F3,F1,F1;AZ	F1,F4,F1;R	al;ak:AZ	F3,F4,F3;AY	F3,F1,F3;AZ	F7,F3,F1;al:AW	F2,F1,F1;am:AL$(1.0),F7;an:AL	·gcf32_40000000(SB),F2;AZ	F2,F1,F3;BG	F3,F2,F2;AY	F2,F7,F1;R	by;ao:A$1048757625,H;Q	H,K;Am	bb;AZ	F1,F1,F1;AL	F1,H;AB$2147483647,H,K;A$1100331076,F;Q	F,K;Am	aq;A$2139095040,F;Q	F,K;AS	ba;AU$31,H,ap;AL$(-1.0),F1;R	ba;ap:A$1118925336,H;Q	H,K;Am	as;AL	·gcf32_7f000000(SB),F2;AW	F1,F2,F1;R	ba;aq:A$1051816473,F;Q	F,K;AK	ar;A$855638016,H;Q	H,K;Am	ba;A	f,H;AL	f,F3;R	b0;ar:A$1065686417,F;Q	F,K;At	ax;as:AL	·gcf32_3fb8aa3b(SB),F2;AW	F1,F2,F2;FCVTSD	F1,F3;t	F3,H;AB$-9223372036854775808,H,H;AO$4602678819172646912,H,H;t	H,F3;FCVTDS	F3,F3;AZ	F3,F2,F2;Az	F2,F2;AA	at;A	f,H;R	aw;at:AL	·gcf32_cf000000(SB),F3;Az	F3,F2;AS	au;A$-2147483648,H;R	aw;au:AL	·gcf32_4f000000(SB),F3;Az	F2,F3;AS	av;A$2147483647,H;R	aw;av:FCVTZSSW	F2,H;aw:SCVTFWS	H,F2;AL	·gcf32_3717f7d1(SB),F3;AW	F3,F2,F3;AL	·gcf32_bf317180(SB),F4;AW	F4,F2,F2;AZ	F1,F2,F1;R	az;ax:AQ$31,H,ay;AL	·gcf32_bf317180(SB),F2;AZ	F1,F2,F1;AL	·gcf32_3717f7d1(SB),F3;A$1,H;R	az;ay:AL	·gcf32_3f317180(SB),F2;AZ	F1,F2,F1;AL	·gcf32_b717f7d1(SB),F3;A$-1,H;az:AY	F3,F1,F2;AY	F2,F1,F4;AY	F3,F4,F3;AL	F2,F1;b0:AL$(0.5),F2;AW	F1,F2,F4;AW	F1,F4,F5;AL	·gcf32_3acf3010(SB),F6;AW	F5,F6,F6;AL	·gcf32_bd088868(SB),F7;AZ	F7,F6,F6;AW	F5,F6,F6;AL$(1.0),F7;AZ	F7,F6,F6;AW	F6,F4,F4;AL$(3.0),F8;AY	F4,F8,F4;AY	F4,F6,F6;AW	F4,F1,F4;AL$(6.0),F8;AY	F4,F8,F4;BG	F4,F6,F4;AW	F4,F5,F4;N	H,b1;AW	F4,F1,F2;AY	F5,F2,F2;AY	F2,F1,F1;R	ba;b1:AY	F3,F4,F4;AW	F1,F4,F4;AY	F3,F4,F3;AY	F5,F3,F3;AD$1,H;j	b2;AY	F3,F1,F3;AW	F3,F2,F2;AL$(-0.5),F3;AZ	F3,F2,F1;R	ba;b2:Q$1,H;j	b4;AL$(-0.25),F4;Az	F4,F1;BPL	b3;AZ	F1,F2,F2;AY	F2,F3,F2;AL$(-2.0),F3;AW	F3,F2,F1;R	ba;b3:AY	F3,F1,F2;AZ	F2,F2,F2;AZ	F7,F2,F1;R	ba;b4:Ak$23,H,K;A$1065353216,F;I	F,K,K;AL	K,F2;Q$57,H;Am	b7;AY	F3,F1,F1;AZ	F1,F7,F1;Q$128,H;j	b5;AZ	F1,F1,F1;AL	·gcf32_7f000000(SB),F2;AW	F2,F1,F1;R	b6;b5:AW	F1,F2,F1;b6:AL$(-1.0),F2;AZ	F2,F1,F1;R	ba;b7:A$1065353216,K;U	H<<23,K,K;AL	K,F4;Q$22,H;AS	b8;AY	F4,F7,F4;AY	F3,F1,F1;AZ	F1,F4,F1;R	b9;b8:AZ	F3,F4,F3;AY	F3,F1,F3;AZ	F7,F3,F1;b9:AW	F2,F1,F1;ba:AL	·gcf32_40000000(SB),F2;AZ	F2,F1,F2;BG	F2,F1,F1;R	by;bb:Q$8388608,K;Am	by;AL$(-2.0),F2;AW	F1,F2,F1;AL	F1,H;AB$2147483647,H,K;A$1100331076,F;Q	F,K;Am	bd;A$2139095040,F;Q	F,K;AS	bx;AU$31,H,bc;AL$(-1.0),F1;R	bx;bc:A$1118925336,H;Q	H,K;Am	bf;AL	·gcf32_7f000000(SB),F2;AW	F1,F2,F1;R	bx;bd:A$1051816473,F;Q	F,K;AK	be;A$855638016,H;Q	H,K;Am	bx;A	f,H;AL	f,F4;R	bn;be:A$1065686417,F;Q	F,K;At	bk;bf:AL	·gcf32_3fb8aa3b(SB),F3;AW	F1,F3,F3;FCVTSD	F1,F4;t	F4,H;AB$-9223372036854775808,H,H;AO$4602678819172646912,H,H;t	H,F4;FCVTDS	F4,F4;AZ	F4,F3,F3;Az	F3,F3;AA	bg;A	f,H;R	bj;bg:AL	·gcf32_cf000000(SB),F4;Az	F4,F3;AS	bh;A$-2147483648,H;R	bj;bh:AL	·gcf32_4f000000(SB),F4;Az	F3,F4;AS	bi;A$2147483647,H;R	bj;bi:FCVTZSSW	F3,H;bj:SCVTFWS	H,F3;AL	·gcf32_3717f7d1(SB),F4;AW	F4,F3,F4;AL	·gcf32_bf317180(SB),F5;AW	F5,F3,F3;AZ	F3,F1,F1;R	bm;bk:AQ$31,H,bl;AL	·gcf32_bf317180(SB),F3;AZ	F1,F3,F1;AL	·gcf32_3717f7d1(SB),F4;A$1,H;R	bm;bl:AL	·gcf32_3f317180(SB),F3;AZ	F1,F3,F1;AL	·gcf32_b717f7d1(SB),F4;A$-1,H;bm:AY	F4,F1,F3;AY	F3,F1,F5;AY	F4,F5,F4;AL	F3,F1;bn:AL$(0.5),F3;AW	F1,F3,F5;AW	F1,F5,F6;AL	·gcf32_3acf3010(SB),F7;AW	F6,F7,F7;AL	·gcf32_bd088868(SB),F8;AZ	F7,F8,F7;AW	F6,F7,F7;AL$(1.0),F8;AZ	F7,F8,F7;AW	F7,F5,F5;AL$(3.0),F9;AY	F5,F9,F5;AY	F5,F7,F7;AW	F5,F1,F5;AL$(6.0),F9;AY	F5,F9,F5;BG	F5,F7,F5;AW	F5,F6,F5;N	H,bo;AW	F5,F1,F2;AY	F6,F2,F2;AY	F2,F1,F1;R	bx;bo:AY	F4,F5,F5;AW	F5,F1,F5;AY	F4,F5,F4;AY	F6,F4,F4;AD$1,H;j	bp;AY	F4,F1,F2;AW	F2,F3,F2;AL$(-0.5),F3;AZ	F3,F2,F1;R	bx;bp:Q$1,H;j	br;AL$(-0.25),F5;Az	F5,F1;BPL	bq;AZ	F1,F3,F3;AY	F3,F4,F3;AW	F2,F3,F1;R	bx;bq:AY	F4,F1,F2;AZ	F2,F2,F2;AZ	F8,F2,F1;R	bx;br:Ak$23,H,K;A$1065353216,F;I	F,K,K;AL	K,F2;Q$57,H;Am	bu;AY	F4,F1,F1;AZ	F1,F8,F1;Q$128,H;j	bs;AZ	F1,F1,F1;AL	·gcf32_7f000000(SB),F2;AW	F2,F1,F1;R	bt;bs:AW	F1,F2,F1;bt:AL$(-1.0),F2;AZ	F2,F1,F1;R	bx;bu:A$1065353216,K;U	H<<23,K,K;AL	K,F3;Q$22,H;AS	bv;AY	F3,F8,F3;AY	F4,F1,F1;AZ	F1,F3,F1;R	bw;bv:AZ	F4,F3,F3;AY	F3,F1,F3;AZ	F8,F3,F1;bw:AW	F2,F1,F1;bx:AL	·gcf32_40000000(SB),F2;AZ	F1,F2,F2;AL	F1,H;AH$-2147483648,H,H;AL	H,F3;BG	F2,F3,F1;by:AU$31,E,bz;AL	F1,E;AH$-2147483648,E,E;AL	E,F1;bz:AL	F1,F0;I$24,RSP,R29
AL F0,r0+16(FP)
d(c)

TEXT ·Fn37934(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,J;A	J,112a;k(G)(J),K;A$9140770,H;A$4,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,a5;A	112a,F;Y(J)(F),F;k	F,91a;A	G,E
C	l1+12(FP),H
A$43,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37988(SB);C 24a,E;C	E,100a
A	m+0(FP),E
C	l1+12(FP),H
A$120,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37988(SB);C 24a,E;C	E,96a;Y	91a,F;C	F,108a
A	m+0(FP),E
C	80(E),F;C	F,92a;U$16,F,G;C	G,80(E);U$4,F,K
C	l0+8(FP),H
A$28254700,F;A$28254704,G;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),F
A	32(F),G;C	108a,J;Q$114,J;A$67108864,L;A$268435456,P;AF	EQ,L,P,L;C	100a,P;Q$0,P;A$335544320,P;AF	NE,P,L,L;AO$16384,L,P;C	96a,S;Q$0,S;AF	NE,P,L,L;AO$4096,L,P;Q$114,J;AF	EQ,L,P,L;AO$32768,L,P;Q$119,J;AF	EQ,P,L,L;AD$1,E;j	a0;A	·_consts+544(SB),J;A$44,L;C	L,(G)(J);A$-1,E;R	a1;a0:A	·_consts+1832(SB),P;C(G)(P),K;Q$97,J;AT	EQ,G;AO	G,L,G;A	E,H;A	F,E;A	G,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37757(SB);C 32a,E
A	m+0(FP),F
a1:C	92a,G;C	G,80(F);AU$31,E,a2;A	f,E;R	a3;a2:C	E,104a;A	E,H
C	l1+12(FP),K
A	F,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn37915(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a4;N	E,a3;A	F,E;C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn14042(SB);C 24a,E;A	f,E;a3:
C E,r0+16(FP)
d(c)
a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	·_consts+544(SB),H;A$28,K;C	K,(J)(H);A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn37936(SB),$96-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a9;a0:A	32(E),J;U$32,G,G;C	G,80(E);I$76,H,G;D	G,G;C(J)(G),G;I$8,G,L;D	L,L;C(J)(L),P;W	P,a6
A	E,m+0(FP)
C	H,l0+8(FP)
I$20,H,S;D	S,S;C(J)(S),X;I$24,H,T;D	T,T;A	T,80a;C(J)(T),Z;Q	X,Z;AA	a2
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,68a;A	L,72a;C	Z,(J)(S);U	Z,X,F;C	F,64a;A	Z,K;A E,8a;V(H,K),16a;C F,24a;O ·Fn37936(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;C	64a,J;Q	J,E;AK	a1;A	f,E;R	a5;a1:A	32(G),J;A	72a,L;C(J)(L),P;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),F
C	68a,G;A	80a,T;a2:D	G,G;AC	56(E),(L,S);C	P,P;C(J)(G),G;v	S,P;AK	a8;I	P<<4,L,J;AC(J),(J,n);A	Ty5(SB),L;v	L,J;j	a7;A(n),J;A	G,H;O(J)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:A	f,E
C E,r0+24(FP)
d(c)
a4:AU$31,E,a5;A	32(G),H;A	80a,K;C	f,(H)(K)
C	l0+8(FP),K
I$16,K,F;D	F,F;A	f,(H)(F);D	K,K;C(H)(K),F;AO$32,F,F;C	F,(H)(K);A	f,E;a5:A	E,F;A	G,E;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	F,E
C E,r0+24(FP)
d(c)
a7:A	J,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn37949(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;I$68,H,J;D	J,J;C(G)(J),J;AQ$31,J,a4;A	·_consts+1320(SB),L;C(G)(L),L;A$28255056,P;Q	P,L;AA	a0;C	J,92a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	92a,J;a0:A	·_consts+1328(SB),L;C(G)(L),L;AB$-1073741825,J,J;Q	J,L;AA	a3;I$68,H,J;D	J,P;C(G)(P),S;Q$0,S;AF	NE,S,L,X;C	X,(G)(P);W	S,a2;AO$1073741824,L,L;Q$0,X;AF	NE,X,L,S;C	S,(G)(P);W	X,a1;C	J,84a;A	P,96a;C	L,76a;R	aj;a1:A$1,K;R	ah;a2:A$1,K;R	ah;a3:A	f,K;R	ah;a4:A$1,K;a5:I$36,H,J;D	J,J;D	H,L;Y(G)(L),L;C(G)(J),J;AU$7,L,a6;I$20,H,L;D	L,L;C(G)(L),L;I$24,H,P;D	P,P;C(G)(P),G;Q	L,G;A$1,G;A$2,L;AF	EQ,G,L,G;R	a7;a6:A$1,G;a7:AC	56(E),(L,P);v	P,J;AK	ag;I	J<<4,L,J;AC(J),(J,n);A	Ty13(SB),L;v	L,J;j	af;C	K,72a;A(n),J;A	f,K;A	G,F;O(J)
A	m+0(FP),G
C	40(G),J;N	J,ae;A	32(G),H;AU$63,E,a8
C	l0+8(FP),K
R	ab;a8:
C	l0+8(FP),K
I$8,K,F;D	F,F;C(H)(F),F;W	F,a9;A$4,G;R	aa;a9:I$24,K,F;D	F,F;C(H)(F),F;W	F,ab;A$20,G;aa:I	G,K,G;D	G,G;C(H)(G),G;U	F,G,F;C	F,F;I	F,E,E;ab:C	72a,F;N	F,ac;I$68,K,K;D	K,K;C	f,(H)(K);ac:A$2147483648,K;v	K,E;An	ad;A	·_consts+544(SB),K;A$61,F;C	F,(H)(K);A$-1,E
C E,r0+16(FP)
d(c)
ad:
C E,r0+16(FP)
d(c)
ae:A	f,E
C E,r0+16(FP)
d(c)
af:A	J,E;A	L,H;A	Ty2(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);ah:Q$0,K;AT	EQ,K;R	a5;ai:A	S,X;aj:AQ$30,X,ak;AO$1073741824,X,S;C(G)(P),T;Q	T,X;AF	EQ,S,T,X;C	X,(G)(P);j	ap;R	al;ak:A	X,S;al:C	80(E),X;U$16,X,T;C	T,80(E);A$-100,K;R	an;am:I$4,K,K;an:C(G)(P),T;Q	T,S;j	ao;U$4,X,T;D	T,T;C	f,(G)(T);C(G)(P),Z;Q	Z,S;j	ao;C	f,(G)(T);C(G)(P),Z;Q	Z,S;j	ao;C	f,(G)(T);C(G)(P),Z;Q	Z,S;j	ao;C	f,(G)(T);AD$4,K;j	am;C(G)(P),T;Q	T,S;j	ao;C	X,88a;C	S,80a;R	ar;ao:C	X,80(E);ap:C(G)(P),S;Q$0,S;AF	NE,S,L,X;C	X,(G)(P);N	S,ai;A$1,K;R	ah;aq:C	84a,J;A	K,S;ar:A	J,H;A	S,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn38010(SB);C 32a,E
A	m+0(FP),E
A	32(E),G;A	96a,J;C(G)(J),L;C	80a,K;Q	L,K;AA	aq
C	l0+8(FP),H
C	84a,J;C	76a,L;A	96a,P;C	88a,X;R	ao

TEXT ·Fn37968(SB),$16-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;R	a1;a0:A	F,H;a1:I$1,H,F;D	H,G;k(K)(G),G;AB$255,G,J;Q$32,J;j	a2;A	F,H;R	a1;a2:U$14,G,L;AD$6,L;AS	a0;Q$43,J;j	a3;A$1,E;R	a4;a3:Q$45,J;j	a5;A	f,E;a4:D	F,J;k(K)(J),G;R	a6;a5:A	H,F;A$1,E;a6:U$48,G,H;Q$9,H;AS	a7;I$1,F,F;A	f,G;R	aa;a7:A	f,H;a8:A	f,K;U	H,K,K;Q$0,E;AF	NE,K,H,E
C E,r0+16(FP)
d(c)
a9:I$1,F,F;A	G,J;A	H,G;A	J,H;aa:I	G,G,G;I	G<<2,G,G;U	H,G,H;D	F,G;k(K)(G),G;U$48,G,G;Q$10,G;Am	a9;R	a8

TEXT ·Fn37969(SB),$16-24
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;R	a1;a0:A	F,H;a1:I$1,H,F;D	H,G;k(K)(G),G;AB$255,G,J;Q$32,J;j	a2;A	F,H;R	a1;a2:U$14,G,L;AD$6,L;AS	a0;Q$43,J;j	a3;A$1,E;R	a4;a3:Q$45,J;j	a5;A	f,E;a4:D	F,J;k(K)(J),G;R	a6;a5:A	H,F;A$1,E;a6:U$48,G,H;Q$9,H;AS	a7;I$1,F,F;A	f,G;R	aa;a7:A	f,H;a8:A	f,K;U	H,K,K;Q$0,E;AF	NE,K,H,E
A E,r0+16(FP)
d(c)
a9:I$1,F,F;A	H,G;A	J,H;aa:I	G,G,G;I	G<<2,G,G;D	F,J;k(K)(J),J;U$48,J,J;D	H,H;U	H,G,H;Q$10,J;Am	a9;R	a8

TEXT ·Fn3808(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),L;I$32,H,P;D	P,P;C(L)(P),S;I$12,S,X;C	X,(L)(P);I$28,H,T;D	T,T;C(L)(T),Z;Q	X,Z;At	a0;I$20,S,P;D	P,P;k	J,(L)(P);I$16,S,J;D	J,J;C	G,(L)(J);I$12,S,G;D	G,G;C	F,(L)(G);R	a2;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	J,l4+24(FP)
A	L,96a;A	P,88a;A	T,80a;I$24,H,K;D	K,K;A	K,72a;C(L)(K),K;C	K,64a;U	K,S,K;C	K,68a;I$12,K,E;A$12,H;W H,gcasmdivs180;AD$1,H;AA gcasmdivs180;BF H,E,E;B gcasmdivd180;gcasmdivs180:V(E,H),8a;O Hp301(SB);C 16a,E;gcasmdivd180:AD$1025,E;At	a1;A	96a,H;R	a3;a1:C	68a,F;A$12300,G;I	G,F,K
A	m+0(FP),E
C	64a,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a4;A	32(F),H;W	E,a3;A	72a,K;C	E,(H)(K);C	68a,K;I	E,K,K;I$12,K,X;A	88a,F;C	X,(H)(F);I$20,K,F;D	F,F
C	l4+24(FP),G
k	G,(H)(F);I$16,K,F;D	F,F
C	l3+20(FP),G
C	G,(H)(F);D	X,F
C	l2+16(FP),G
C	G,(H)(F);A$12300,F;I	F,K,K;A	80a,F;C	K,(H)(F)
C	l1+12(FP),K
A	H,L
C	l0+8(FP),H
a2:I$20,H,H;D	H,H;C(L)(H),H;I$4,H,H;D	H,H;C	K,(L)(H);A	X,E
C E,r0+32(FP)
d(c)
a3:
C	l0+8(FP),K
I$164,K,K;D	K,K;A$2,F;C	F,(H)(K);A	f,E
C E,r0+32(FP)
d(c)
a4:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn3890(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;D	F,L;Y(J)(L),L;Q$43,L;AA	a0;Q$45,L;j	a1;a0:I$1,F,L;Q	L,G;At	a3;D	L,P;Y(J)(P),P;U$48,P,S;AB$255,S,S;Q$10,S;AK	a2;R	a4;a1:U$48,L,P;AB$255,P,P;Q$10,P;Am	a4;A	L,P;A	F,L;a2:AB$255,P,P;Q$46,P;j	a3;I$1,L,L;Q	L,G;At	a3;D	L,L;Y(J)(L),L;U$48,L,L;AB$255,L,L;Q$9,L;At	a4;a3:I$12,K,H;D	H,H;A$46,G;C	G,(J)(H);I$56,K,H;D	H,H;A$12,G;C	G,(J)(H);I$4,K,H;D	H,H;A$1,K;C	K,(J)(H);I$1,F,E
C E,r0+24(FP)
d(c)
a4:
A	E,m+0(FP)
I$25,K,L;D	L,L;k	f,(J)(L);A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn3885(SB);C 32a,E
A	m+0(FP),J
C	40(J),J;W	J,a5;A	f,E
C E,r0+24(FP)
d(c)
a5:
C E,r0+24(FP)
d(c)

TEXT ·Fn3988(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;D	K,K;C(G)(K),J;Q	J,F;At	a0;I$12,H,L;D	L,L;C(G)(L),P;I$8,H,S;D	S,S;C(G)(S),S;Ak$2,P,X;R	a2;a0:A	f,E
C E,r0+24(FP)
d(c)
a1:I$4,X,X;a2:D	J,T;k(G)(T),Z;AQ$31,Z,a3;Q	S,P;AK	a5;I$1,J,J;C	J,(G)(K);Y(G)(T),T;R	a4;a3:Q	S,P;AK	a6;I$1,J,J;C	J,(G)(K);Y(G)(T),Z;A$63232,g;AO	g,Z,T;a4:I$1,P,P;C	P,(G)(L);I$4,H,Z;D	Z,Z;C(G)(Z),Z;I	Z,X,Z;D	Z,Z;C	T,(G)(Z);Q	J,F;AS	a1;R	a0;a5:A$15,E
C E,r0+24(FP)
d(c)
a6:A$15,E
C E,r0+24(FP)
d(c)

TEXT ·Fn410(SB),$48-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;A	·_consts+16(SB),F;C(K)(F),F;W	F,a5
A	E,m+0(FP)
A	·_consts+24(SB),F;C(K)(F),H;W	H,a1;D	H,F;C(K)(F),G;U$1,G,J;C	J,(K)(F);Q$1,G;AA	a0;I$4,H,F;D	F,F;C(K)(F),K;A$-1008,F;Ag	F,K;j	a1;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;R	a1;a0:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;a1:A$27964156,H;A E,8a;C H,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;A	·_consts+32(SB),F;C(K)(F),H;W	H,a3;D	H,F;C(K)(F),G;U$1,G,J;C	J,(K)(F);Q$1,G;AA	a2;I$4,H,F;D	F,F;C(K)(F),F;A$-1008,G;Ag	G,F;j	a3;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),K;R	a3;a2:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),K;a3:A	·_consts+40(SB),H;A	f,(K)(H);A	·_consts+16(SB),H;A	f,(K)(H);A	·_consts+32(SB),H;C	f,(K)(H);R	a5;a4:A	f,E
C E,r0+16(FP)
d(c)
a5:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn4117(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;A	32(E),J;Q$65536,G;Aj	a0;O Hp25(SB);R	ag;a0:U$32,F,F;C	F,80(E);N	H,a1;A	E,K;A	f,E;R	ad;a1:
A	E,m+0(FP)
I$44,H,F;D	F,F;C(J)(F),F;U$1,F,G;Q$2,G;AR	a3;Q$1,F;AA	a6;Q$2,F;AA	a2;Q$3,F;AA	a6;R	aa;a2:A E,8a;C H,16a;O ·gcasmFwdFn3920(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ac;R	ad;a3:Q$6,G;AR	a5;Q$4,F;AA	a4;Q$7,F;j	aa;A E,8a;C H,16a;O ·gcasmFwdFn3946(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ac;R	ad;a4:A E,8a;C H,16a;O ·gcasmFwdFn3923(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ac;R	ad;a5:Q$9,G;AR	a9;a6:I$4,H,F;D	F,F;C(J)(F),F;Q$198,F;Am	a8;I$12,H,K;D	K,K;C(J)(K),K;Q$2,K;j	a7;A E,8a;C H,16a;O ·gcasmFwdFn3928(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,ad;R	ac;a7:A E,8a;C H,16a;O ·gcasmFwdFn3936(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,ac;R	ad;a8:I$12,H,G;D	G,G;C(J)(G),G;Ak$5,F,F;I	G<<2,F,F;A	·_consts+312(SB),G;I	F,G,F;D	F,F;C(J)(F),F;AC	56(E),(G,J);v	J,F;AK	af;I	F<<4,G,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	ae;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;N	F,ac;R	ad;a9:Q$11,F;AA	ab;aa:A	E,K;A	f,E;R	ad;ab:A E,8a;C H,16a;O ·gcasmFwdFn3928(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,ad;ac:A	f,E
C E,r0+16(FP)
d(c)
ad:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+16(FP)
d(c)
ae:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn414(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;A	32(E),J;Q$65536,G;Aj	a0;O Hp25(SB);R	a8;a0:U$32,F,F;C	F,80(E);N	H,a1;A	E,K;R	a5;a1:I$52,H,F;D	F,F;C(J)(F),G;N	G,a3;A	·_consts+48(SB),G;C(J)(G),G;AC	56(E),(J,L);v	L,G;AK	a7;I	G<<4,J,G;AC(G),(G,n);A	Ty4(SB),H;v	H,G;j	a6
A	E,m+0(FP)
C	K,l1+12(FP)
A	F,64a;A(n),K;A$24,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),F;A	64a,G;C	E,(F)(G);W	E,a5;I$16,E,J;D	J,J;A	f,(F)(J);I$8,E,J;D	J,J;A	f,(F)(J);D	E,J;A	f,(F)(J);C(F)(G),G;I$4,G,G;D	G,G;A$18,J;C	J,(F)(G);A	K,E;A$8994066,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),F;A	64a,G;C(F)(G),G;I$8,G,G;D	G,G;C	E,(F)(G);A	K,E;A$8792038,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a2;A	32(K),J;A	64a,H;C(J)(H),G;I$12,G,H;D	H,H;C	E,(J)(H);A	K,E
C	l1+12(FP),K
R	a4;a2:
d(c)
a3:D	G,H;C(J)(H),H;D	K,F;C	H,(J)(F);a4:D	G,H;C	K,(J)(H);A	E,K;a5:C	80(K),E;I$32,E,E;C	E,80(K)
d(c)
a6:A	G,E;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Af$0;R	a8

TEXT ·Fn4221(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$68,H,J;D	J,J;D	K,L;Y(G)(L),L;A	·_consts+320(SB),P;I	L<<2,P,L;D	L,L;C(G)(L),L;C(G)(J),P;Q$255,L;AA	a0;I$64,H,L;D	L,L;C(G)(L),L;I$100,H,S;D	S,S;U	L,P,L;I$1,L,L;C	L,(G)(S);A$3148,L;R	a1;a0:A$3143,L;a1:D	H,S;C	L,(G)(S);I$72,H,L;D	L,L;C(G)(L),S;I$1,P,X;Q	X,S;AK	a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	J,96a;C	P,72a;A	L,88a;I$64,H,F;D	F,F;A	F,80a;C(G)(F),H;C	H,68a;U	H,S,F;C	F,76a;A$4097,G;I	G,F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a4;A	32(F),H;A	80a,K;C	E,(H)(K);W	E,a3;C	76a,K;I	K,E,K;A$4097,F;I	F,K,K;A	88a,F;C	K,(H)(F);C	72a,K;C	68a,F;U	F,K,K;I	E,K,P
C	l1+12(FP),K
A	96a,J;A	H,G;a2:D	P,H;A$47,F;k	F,(G)(H);I$1,P,H;C	H,(G)(J);A	K,E
C E,r0+24(FP)
d(c)
a3:
C	l0+8(FP),K
I$124,K,K;D	K,K;A$2,F;C	F,(H)(K)
C	l2+16(FP),E
C E,r0+24(FP)
d(c)
a4:A	f,E
C E,r0+24(FP)
d(c)

TEXT ·Fn4239(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$112,H,J;D	J,J;C	f,(G)(J);D	K,J;Y(G)(J),L;AO$32,L,P;Q$120,P;j	a3;I$72,H,P;D	P,P;C(G)(P),S;I$68,H,X;D	X,X;C(G)(X),T;I$1,T,Z;Q	Z,S;AK	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	J,96a;A	P,88a;A	X,80a;C	T,64a;I$64,H,F;D	F,F;A	F,72a;C(G)(F),H;C	H,60a;U	H,S,F;C	F,68a;A$4097,G;I	G,F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a2;A	32(F),H;A	72a,K;C	E,(H)(K);W	E,a1;C	68a,K;I	K,E,K;A$4097,F;I	F,K,K;A	88a,F;C	K,(H)(F);C	64a,K;C	60a,F;U	F,K,K;I	E,K,T;A	80a,K;C	T,(H)(K);A	96a,F;Y(H)(F),L;A	K,X;A	H,G
C	l0+8(FP),H
C	l1+12(FP),K
a0:D	T,F;k	L,(G)(F);D	H,H;A$3168,F;C	F,(G)(H);I$1,T,H;C	H,(G)(X);I$1,K,E
C E,r0+24(FP)
d(c)
a1:
C	l0+8(FP),K
I$124,K,K;D	K,K;A$2,F;C	F,(H)(K)
C	l2+16(FP),E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:D	H,H;A$3169,F;C	F,(G)(H);A	K,E
C E,r0+24(FP)
d(c)

TEXT ·Fn4266(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;I$12,H,J;D	J,J;C(G)(J),J;Q$3,J;j	a3;I$4,H,J;D	J,J;C(G)(J),G;Q$16,G;j	a7
A	E,m+0(FP)
A$8857443,K;A$8,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn3937(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a2;W	E,a1;A	32(G),H;I$60,E,K;D	K,K;C(H)(K),K;W	K,a0;I$4,K,F;D	F,F;C(H)(F),F;Q$9,F;j	a8;D	K,G;C(H)(G),G;D	G,J;Y(H)(J),J;A	·_consts+304(SB),L;A	·_consts+336(SB),P;Y(H)(P),P;I	L,P,P;D	P,P;Y(H)(P),P;I	J,L,S;D	S,S;Y(H)(S),S;Q	S,P;AT	EQ,P;W	J,ae;j	ae;I$1,G,G;A$8792239,E;R	ad;a0:A	f,E;R	a6;a1:A	f,E;R	a6;a2:A	f,E
C E,r0+16(FP)
d(c)
a3:Q$4,J;j	a7;I$4,H,H;D	H,H;C(G)(H),H;Q$46,H;j	a4;A$1,E;R	a6;a4:Q$188,H;j	a5;A$1,E;R	a6;a5:Q$86,H;j	a7;A$1,E;a6:
C E,r0+16(FP)
d(c)
a7:A	f,E
C E,r0+16(FP)
d(c)
a8:Q$21,F;j	a7;D	K,K;C(H)(K),K;D	K,F;Y(H)(F),F;A	·_consts+304(SB),G;A	·_consts+328(SB),J;Y(H)(J),J;I	G,J,J;D	J,J;Y(H)(J),J;I	F,G,L;D	L,L;Y(H)(L),L;Q	L,J;AT	EQ,J;W	F,a9;j	a9;I$1,K,K;A$8790193,E;R	ab;a9:W	J,a7;A$1,E
C E,r0+16(FP)
d(c)
aa:I$1,K,K;I$1,E,E;ab:D	K,F;Y(H)(F),F;D	E,J;Y(H)(J),J;I	G,J,J;D	J,J;Y(H)(J),J;I	G,F,L;D	L,L;Y(H)(L),L;Q	L,J;AT	EQ,J;W	F,a9;AA	aa;R	a9;ac:I$1,G,G;I$1,E,E;ad:D	G,J;Y(H)(J),J;D	E,P;Y(H)(P),P;I	L,P,P;D	P,P;Y(H)(P),P;I	L,J,S;D	S,S;Y(H)(S),S;Q	S,P;AT	EQ,P;W	J,ae;AA	ac;ae:W	P,a8;A$1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn435(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,56a;U$16,G,J;C	J,80(E);I$28,H,L;D	L,L;C(F)(L),L;N	L,a3;A	·_consts+56(SB),L;C(F)(L),L;N	L,a0;I$8,K,H;D	H,H;A$7,J;C	J,(F)(H);D	K,H;A$23707240,K;C	K,(F)(H);R	a5;a0:
C	K,l1+12(FP)
C	J,60a;I$8,L,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),F
C	l1+12(FP),G
I$8,G,J;D	J,J;A$775,L;C	L,(F)(J);D	G,G;C	E,(F)(G);A	·_consts+56(SB),J;C(F)(J),J;D	J,L;C(F)(L),L;I$24,J,J;D	J,J;C	L,(F)(J);I$8,L,J;Q$0,L;AF	NE,J,f,J;N	J,a1;A	K,E;C	56a,G;R	a5;a1:A	·_consts+64(SB),L;C(F)(L),F;W	F,a2;A	K,E;C	56a,G;R	a5;a2:A	G,64a;R	a7;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;N	K,a4;A	H,E;C	56a,G;R	a5;a4:
d(c)
a5:C	G,80(E)
d(c)
a6:A	E,K;A	G,J;a7:A	K,E;C	60a,H;A	J,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn434(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;A	64a,G;C(F)(G),H;C	60a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;A	·_consts+56(SB),G;C(F)(G),G;I$24,G,G;D	G,G;C(F)(G),J;N	J,a8;A	f,G;R	a9;a8:D	J,J;C(F)(J),J;C	J,(F)(G);I$8,J,G;Q$0,J;AF	NE,G,f,G;a9:W	G,aa;A	·_consts+64(SB),J;C(F)(J),F;W	F,a6;C	56a,G;R	a5;aa:C	56a,G;R	a5

TEXT ·Fn438(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$2,G;AK	a5;N	G,a0;A$1,E;R	a3;a0:I$56,H,G;D	G,G;Y(F)(G),G;Q$3,G;j	a1;A$1,E;R	a3;a1:Q$2,G;j	a2;A	f,E;R	a3;a2:
C	K,l1+12(FP)
I$48,H,H;C	H,84a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11523(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;Q$2,E;AA	a4;A	32(F),F;Q$0,E;AT	NE,E
C	l1+12(FP),K
a3:A	·_consts+72(SB),H;Y(F)(H),G;k	E,(F)(H);I$8,K,E;D	E,E;Q$0,G;A$3,H;A$2,K;AF	NE,H,K,H;C	H,(F)(E)
d(c)
a4:A	F,E;A$9,H;A$1,K;A$2,F;C	84a,G;R	a6;a5:A	f,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$1,H;A	f,K;A	f,F;A	f,G;a6:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a7
d(c)
a7:
d(c)

TEXT ·Fn4400(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),P;C	P,96a;U$16,P,S;A	32(E),X;C	S,80(E);Q$4,K;j	a1;D	H,S;Y(X)(S),S;W	S,a0;I$1,H,T;A$8547355,F;A$3,G;R	a9;a0:A$8547355,F;A	f,G;R	a7;a1:U$4,P,F;U$8,P,G;A$1,J;A	f,L;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn4408(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a6;AD$1,E;j	a2;C	96a,F;A$-1,E;R	a5;a2:A	32(P),K;C	96a,F;U$8,F,G;D	G,G;C(K)(G),G;N	G,a3;A$-1,E;R	a5;a3:A	·_consts+344(SB),J;C(K)(J),H;W	H,a4;C	G,100a;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),F;C	100a,G;A	K,P;A	F,K;C	96a,F;a4:A	·_consts+352(SB),H;C	G,(K)(H);U$4,F,H;D	H,H;C(K)(H),H;A	·_consts+344(SB),G;C	H,(K)(G);A	f,E;a5:C	F,80(P)
C E,r0+16(FP)
d(c)
a6:A	f,E
C E,r0+16(FP)
d(c)
a7:D	F,S;Y(X)(S),S;Q	S,G;j	a1;A$1,H;A$4,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11492(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;A	32(F),K;D	E,J;A$23254548,L;C	L,(K)(J);C	96a,J;U$4,J,L;D	L,L;C	E,(K)(L);A	J,F
A	m+0(FP),P
A$1,G;R	a3;a8:I$1,T,T;U$1,G,G;A	Z,F;a9:D	F,Z;Y(X)(Z),Z;Q	Z,S;j	ac;W	Z,ab;W	G,aa;D	T,S;Y(X)(S),S;I$1,F,Z;N	S,a8;A	f,S;R	ad;aa:A	F,Z;R	ad;ab:A	F,Z;R	ad;ac:A	F,Z;ad:A	Z,F;A	S,G;R	a7

TEXT ·Fn4642(SB),$64-20
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ai;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;U$32,F,F;C	F,80(E);I$32,H,F;D	F,F;I$28,H,J;D	J,J;C(G)(J),L;C(G)(F),F;A	f,(G)(J);Q$1,L;j	a2;I$24,H,F;D	F,F;I$16,H,J;D	J,J;C(G)(J),J;AC	56(E),(L,P);C(G)(F),K;v	P,J;AK	ah;I	J<<4,L,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	ag;A(n),F;A$61,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a7;AQ$31,E,a1;A	32(F),G;A	F,E
C	l0+8(FP),H
R	a5;a1:A$-1,E;R	a9;a2:Q$2,L;j	a5;I$24,H,J;D	J,J;I$16,H,L;D	L,L;C(G)(L),P;AC	56(E),(S,X);C(G)(J),K;v	X,P;AK	af;I	P<<4,S,G;AC(G),(G,n);A	Ty0(SB),P;v	P,G;j	ae;C	F,36a;A	J,48a;A	L,40a;A(n),F;A$61,H;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a7;AU$31,E,a3;A$-1,E;R	a9;a3:A	32(F),G;A	40a,J;C(G)(J),J;AC	56(F),(L,P);A	48a,S;C(G)(S),K;v	P,J;AK	ad;I	J<<4,L,G;AC(G),(E,n);A	Ty0(SB),H;v	H,E;j	ac;A(n),G;A	F,E;C	36a,H;O(G)
A	m+0(FP),F
C	40(F),G;N	G,a7;AU$31,E,a4;A$-1,E;R	a9;a4:A	32(F),G;A	F,E
C	l0+8(FP),H
a5:I$20,H,F;D	F,F;C(G)(F),F;N	F,a6;A	E,F;A	f,E;R	a9;a6:I$24,H,J;D	J,J;AC	56(E),(L,P);C(G)(J),H;v	P,F;AK	ab;I	F<<4,L,F;AC(F),(F,n);A	Ty4(SB),G;v	G,F;j	aa;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;W	F,a8;a7:A	f,E
C E,r0+16(FP)
d(c)
a8:A	K,F;A	f,E;a9:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
d(c)
aa:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	G,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);ah:O	Tbnd(SB);ai:R	ai

TEXT ·Fn4672(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+360(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4674(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AD$97,P;AR	a4;A	·_consts+368(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4676(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+376(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4678(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+384(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4680(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+392(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4682(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+400(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn4684(SB),$16-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),P;I	P,L,S;W	P,a1;W	G,a0;A	F,E;R	a3;a0:A	F,E;R	a2;a1:A	F,E;a2:C	L,(J)(H);U	L,S,H;C	H,(J)(K);U	E,F,H;BH$2,H,$30,E
C E,r0+32(FP)
d(c)
a3:D	L,P;k(J)(P),P;AB$255,P,X;AU$31,P,a4;A	·_consts+408(SB),P;I	X<<1,P,P;D	P,P;AG(J)(P),P;Q$0,P;A$-1,T;AF	NE,P,T,X;R	a5;a4:A$-1,T;a5:D	F,P;C	X,(J)(P);I$1,L,L;I$4,F,F;Q	S,L;AK	a2;I	G<<2,E,P;Q	F,P;AS	a3;R	a2

TEXT ·Fn474(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a3;I$16,H,J;D	J,J;C(G)(J),J;U$8,J,J;D	J,J;C(G)(J),J;W	J,a2;I$716,J,F;D	F,F;C(G)(F),F;W	F,a1
C	K,l1+12(FP)
I$4,F,K;D	K,K;C(G)(K),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a0;C	E,72a;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E;C	76a,F;A	80a,G;a0:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(G)(K);D	H,H;C	E,(G)(H);I	F,E,E;I$20,E,E;D	E,E;k	f,(G)(E)
d(c)
a1:I$8,K,E;D	E,E;A$1,H;C	H,(G)(E)
d(c)
a2:A	·_consts+80(SB),J;C(G)(J),H;A$9019099,K;A	f,F;A E,8a;V(H,K),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;N	G,a4
d(c)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a5;a4:
d(c)
a5:
d(c)

TEXT ·Fn4872(SB),$128-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;D	H,L;C(J)(L),H;N	H,a0;A	f,H;A$2,K;A$8883298,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;A$-1,E
C E,r0+16(FP)
d(c)
a0:C	H,100a;I$16,K,L;D	L,L;C(J)(L),F;I$20,K,K;A	f,G;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn36453(SB);C 40a,E
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J;C	100a,H;I$104,H,L;D	L,L;C(J)(L),L;I$2,L,P;D	P,P;Y(J)(P),S;Q$1,S;j	a2;j	a2;A	P,112a;I$4,L,L;D	L,L;A	L,104a;C(J)(L),L;I$16,L,P;D	P,P;C(J)(P),F;I$20,L,K;A	f,G;A E,8a;V(H,K),16a;C F,24a;A G,32a;O ·gcasmFwdFn36453(SB);C 40a,E
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),K;A	112a,F;k	f,(K)(F);A	104a,F;C(K)(F),H;I$4,H,F;D	F,F;C(K)(F),F;AQ$6,F,a2;D	H,G;C(K)(G),J;U$1,J,L;C	L,(K)(G);Q$1,J;j	a2;AQ$7,F,a3;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;W	K,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn4887(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$32,J,F;C	F,80(E);U$16,J,L;D	L,L;A	L,80a;A	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$8,J,J;C	J,(G)(L);A$8391991,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;AD$1,E;AA	a4;A	32(G),K;C	72a,F;U$8,F,J;D	J,J;U$4,F,H;C	H,76a;C(K)(J),K;C	K,68a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn4889(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),G;C	72a,J;U$4,J,L;D	L,L;C(G)(L),F;U$16,J,H;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn4891(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn4890(SB)
A	m+0(FP),K
C	40(K),F;W	F,a1;a0:
d(c)
a1:A	32(K),E;A	80a,H;C(E)(H),F;W	F,a2;I$16,F,G;D	G,G;C(E)(G),G;I	G,F,F;I$20,F,F;D	F,F;k	f,(E)(F);C(E)(H),H
C	l1+12(FP),F
D	F,G;C	H,(E)(G);I$4,H,H;D	H,H;Y(E)(H),H;AB$64,H,H;Q$0,H;A$6,H;A$262,G;AF	NE,H,G,H;R	a3;a2:A	·_consts+128(SB),F;C(E)(F),F
C	l1+12(FP),G
D	G,J;C	F,(E)(J);A	G,F;A$6,H;a3:I$8,F,F;D	F,F;C	H,(E)(F);A	K,G;a4:C	72a,E;C	E,80(G)
d(c)

TEXT ·Fn4888(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,72a;U$32,J,F;C	F,80(E);U$8,J,L;D	L,L;A	L,80a;C	f,(G)(L);I$28,H,L;D	L,L;C(G)(L),H;D	F,L;U$4,J,P;C	P,(G)(L);U$28,J,L;D	L,L;U$8,J,J;C	J,(G)(L);A$8391131,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;AD$1,E;j	a0;C	72a,L;R	a6;a0:A	32(G),J;C	72a,L;U$4,L,P;D	P,P;C(J)(P),P;N	P,a1
C	l1+12(FP),E
I$8,E,E;D	E,E;A$1,H;C	H,(J)(E);R	a6;a1:A	80a,S;C(J)(S),X;N	X,a2;I$16,P,L;D	L,L;C(J)(L),F;I$20,P,K;A	G,E
C	l1+12(FP),H
A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn4886(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;C	72a,L;R	a6;a2:I$16,P,S;D	S,S;C(J)(S),F;U$24,L,H;C	H,76a;I$20,P,K;A	G,E;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn4886(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),G;A	80a,J;C(G)(J),K
C	l1+12(FP),H
C	76a,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn4936(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a4;W	E,a3;A	32(G),K
C	l1+12(FP),F
I$8,F,F;D	F,F;A$1,J;C	J,(K)(F);a3:A	G,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;W	F,a5;a4:
d(c)
a5:A	K,G;C	72a,L;a6:C	L,80(G)
d(c)

TEXT ·Fn4900(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$16,H,J;D	J,J;A(G)(J),J;CBZ	J,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	·_consts+416(SB),J;I	H,J,J;D	J,J;C(G)(J),J;N	J,a8;A	f,G;R	a2;a0:D	H,H;C(G)(H),H;a1:D	F,F;C	H,(G)(F);I$8,H,F;D	F,F;A$4,J;C	J,(G)(F);D	H,H;D	K,K;A	K,(G)(H);A	f,E
C E,r0+24(FP)
d(c)
a2:
A	E,m+0(FP)
C	G,68a;A$16400,H;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;I$8,E,K;D	K,K;C	f,(H)(K);D	E,K;A	f,(H)(K);A	·_consts+424(SB),K
C	l0+8(FP),F
I	F,K,K;D	K,K;C(H)(K),G;N	G,a3;C	E,(H)(K);R	a4;a3:C	68a,K;I$8,K,K;D	K,K;C	E,(H)(K);a4:A	·_consts+416(SB),K;I	F,K,K;D	K,K;C	E,(H)(K);A	f,K;R	a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:D	E,J;I$1,K,L;A	L,(H)(J);I	K<<4,E,J;I$16,J,J
C	l1+12(FP),K
C	l2+16(FP),F
A	H,G;A	J,H;R	a1;a7:A	L,J;a8:D	J,L;A(G)(L),L;v$1024,L;j	a9;I$8,J,L;D	L,L;C(G)(L),L;N	L,a7;A	J,G;R	a2;a9:A	J,E;A	L,K;A	G,H;R	a6

TEXT ·Fn4902(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$16,H,J;D	J,J;A(G)(J),J;CBZ	J,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l2+16(FP)
A	·_consts+416(SB),J;I	H,J,J;D	J,J;C(G)(J),J;N	J,a8;A	f,G;R	a2;a0:D	H,H;C(G)(H),H;a1:D	F,F;C	H,(G)(F);I$8,H,F;D	F,F;A$4,J;C	J,(G)(F);D	H,H;C	K,K;A	K,(G)(H);A	f,E
C E,r0+24(FP)
d(c)
a2:
A	E,m+0(FP)
C	G,68a;A$16400,H;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;I$8,E,K;D	K,K;C	f,(H)(K);D	E,K;A	f,(H)(K);A	·_consts+424(SB),K
C	l0+8(FP),F
I	F,K,K;D	K,K;C(H)(K),G;N	G,a3;C	E,(H)(K);R	a4;a3:C	68a,K;I$8,K,K;D	K,K;C	E,(H)(K);a4:A	·_consts+416(SB),K;I	F,K,K;D	K,K;C	E,(H)(K);A	f,K;R	a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:D	E,J;I$1,K,L;A	L,(H)(J);I	K<<4,E,J;I$16,J,J
C	l1+12(FP),K
C	l2+16(FP),F
A	H,G;A	J,H;R	a1;a7:A	L,J;a8:D	J,L;A(G)(L),L;v$1024,L;j	a9;I$8,J,L;D	L,L;C(G)(L),L;N	L,a7;A	J,G;R	a2;a9:A	J,E;A	L,K;A	G,H;R	a6

TEXT ·Fn4903(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),F
A	32(E),G;I$16,H,J;D	J,J;A(G)(J),J;CBZ	J,a0
C	H,l0+8(FP)
A	K,l1+16(FP)
C	F,l2+24(FP)
A	·_consts+416(SB),J;I	H,J,J;D	J,J;C(G)(J),J;N	J,a8;A	f,G;R	a2;a0:D	H,H;C(G)(H),H;a1:D	F,F;C	H,(G)(F);I$8,H,F;D	F,F;A$4,J;C	J,(G)(F);D	H,H;A	K,(G)(H);A	f,E
C E,r0+32(FP)
d(c)
a2:
A	E,m+0(FP)
C	G,68a;A$16400,H;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;I$8,E,K;D	K,K;C	f,(H)(K);D	E,K;A	f,(H)(K);A	·_consts+424(SB),K
C	l0+8(FP),F
I	F,K,K;D	K,K;C(H)(K),G;N	G,a3;C	E,(H)(K);R	a4;a3:C	68a,K;I$8,K,K;D	K,K;C	E,(H)(K);a4:A	·_consts+416(SB),K;I	F,K,K;D	K,K;C	E,(H)(K);A	f,K;R	a6;a5:A	f,E
C E,r0+32(FP)
d(c)
a6:D	E,J;I$1,K,L;A	L,(H)(J);I	K<<4,E,J;I$16,J,J
A	l1+16(FP),K
C	l2+24(FP),F
A	H,G;A	J,H;R	a1;a7:A	L,J;a8:D	J,L;A(G)(L),L;v$1024,L;j	a9;I$8,J,L;D	L,L;C(G)(L),L;N	L,a7;A	J,G;R	a2;a9:A	J,E;A	L,K;A	G,H;R	a6

TEXT ·Fn4904(SB),$80-28
M
A m+0(FP),E
C l0+8(FP),H
AL l1+12(FP),F0
C l2+16(FP),K
A	32(E),F;I$16,H,G;D	G,G;A(F)(G),G;CBZ	G,a0
C	H,l0+8(FP)
AL	F0,l1+12(FP)
C	K,l2+16(FP)
A	·_consts+416(SB),G;I	H,G,G;D	G,G;C(F)(G),G;N	G,a8;A	f,F;R	a2;a0:D	H,H;C(F)(H),H;a1:D	K,K;C	H,(F)(K);I$8,H,K;D	K,K;A$5,G;C	G,(F)(K);D	H,H;FCVTSD	F0,F0;t	F0,(F)(H);A	f,E
C E,r0+24(FP)
d(c)
a2:
A	E,m+0(FP)
C	F,68a;A$16400,H;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;I$8,E,K;D	K,K;C	f,(H)(K);D	E,K;A	f,(H)(K);A	·_consts+424(SB),K
C	l0+8(FP),F
I	F,K,K;D	K,K;C(H)(K),G;N	G,a3;C	E,(H)(K);R	a4;a3:C	68a,K;I$8,K,K;D	K,K;C	E,(H)(K);a4:A	·_consts+416(SB),K;I	F,K,K;D	K,K;C	E,(H)(K);A	f,K;R	a6;a5:A	f,E
C E,r0+24(FP)
d(c)
a6:D	E,G;I$1,K,J;A	J,(H)(G);I	K<<4,E,G;I$16,G,G
C	l2+16(FP),K
AL	l1+12(FP),F0
A	H,F;A	G,H;R	a1;a7:A	J,G;a8:D	G,J;A(F)(J),J;v$1024,J;j	a9;I$8,G,J;D	J,J;C(F)(J),J;N	J,a7;A	G,F;R	a2;a9:A	G,E;A	J,K;A	F,H;R	a6

TEXT ·Fn4905(SB),$80-36
M
A m+0(FP),E
C l0+8(FP),H
t l1+16(FP),F0
C l2+24(FP),K
A	32(E),F;I$16,H,G;D	G,G;A(F)(G),G;CBZ	G,a0
C	H,l0+8(FP)
t	F0,l1+16(FP)
C	K,l2+24(FP)
A	·_consts+416(SB),G;I	H,G,G;D	G,G;C(F)(G),G;N	G,a8;A	f,F;R	a2;a0:D	H,H;C(F)(H),H;a1:D	K,K;C	H,(F)(K);I$8,H,K;D	K,K;A$5,G;C	G,(F)(K);D	H,H;t	F0,(F)(H);A	f,E
C E,r0+32(FP)
d(c)
a2:
A	E,m+0(FP)
C	F,68a;A$16400,H;A E,8a;C H,16a;O ·gcasmFwdFn11454(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),H;I$8,E,K;D	K,K;C	f,(H)(K);D	E,K;A	f,(H)(K);A	·_consts+424(SB),K
C	l0+8(FP),F
I	F,K,K;D	K,K;C(H)(K),G;N	G,a3;C	E,(H)(K);R	a4;a3:C	68a,K;I$8,K,K;D	K,K;C	E,(H)(K);a4:A	·_consts+416(SB),K;I	F,K,K;D	K,K;C	E,(H)(K);A	f,K;R	a6;a5:A	f,E
C E,r0+32(FP)
d(c)
a6:D	E,G;I$1,K,J;A	J,(H)(G);I	K<<4,E,G;I$16,G,G
C	l2+24(FP),K
t	l1+16(FP),F0
A	H,F;A	G,H;R	a1;a7:A	J,G;a8:D	G,J;A(F)(J),J;v$1024,J;j	a9;I$8,G,J;D	J,J;C(F)(J),J;N	J,a7;A	G,F;R	a2;a9:A	G,E;A	J,K;A	F,H;R	a6

TEXT ·Fn5025(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),P;C	80(E),S;C	S,100a;U$16,S,L;C	L,80(E);I$28,H,X;D	X,X;C(P)(X),X;W	X,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;W	K,a6;R	a3;a0:
C	K,l1+12(FP)
A	·_consts+432(SB),S;C(P)(S),S;I$16,H,X;D	X,X;C(P)(X),K;A	S,H;A$8891539,F;A$8,G;A$1,J;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn11640(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a3;A	32(P),K;I$8,E,F;D	F,F;Y(K)(F),F;Q$10,F;j	a1;D	E,G;C(K)(G),G;I$16,G,J;D	J,J;Y(K)(J),F;I$8,G,E;a1:AB$255,F,F;Q$6,F;j	a2;D	E,E;C(K)(E),E;I$4,E,H;D	H,H;Y(K)(H),H;AQ$6,H,a5;D	E,H;C(K)(H),F;I$1,F,F;C	F,(K)(H);R	a5;a2:A	E,H;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:
d(c)
a4:A	32(K),H;A	K,P;A	H,K;a5:
C	l1+12(FP),H
D	H,F;C	E,(K)(F);I$4,E,E;D	E,E;C(K)(E),E;AB$64,E,E;I$8,H,H;D	H,H;Q$0,E;A$6,E;A$262,F;AF	NE,E,F,E;C	E,(K)(H);A	P,H;a6:C	100a,E;C	E,80(H)
d(c)

TEXT ·Fn5096(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),J;U	J,G,J;Q$65536,J;Aj	a0;O Hp25(SB);R	a5;a0:
A	E,m+0(FP)
C	G,80a;A	32(E),J;U$32,G,F;C	F,80(E);I$80,H,L;D	L,L;C(J)(L),L;D	L,P;C(J)(P),P;W	P,a2;I$8,P,S;D	S,S;C(J)(S),S;Q$1,S;AS	a1;I$24,L,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;U$16,G,P;D	P,P;C	L,(J)(P);U$16,G,F;A	f,H;A$9022407,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a4;R	a3;a1:
C	H,l0+8(FP)
D	P,K;I$88,H,H;C	H,84a;C(J)(K),K;C	K,76a;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	84a,H;C	76a,K;A$1,F;A E,8a;V(H,K),16a;A F,24a;O ·gcasmFwdFn5127(SB)
A	m+0(FP),G
C	40(G),J;N	J,a4;A	32(G),E
C	l0+8(FP),H
I$96,H,K;D	K,K;Y(E)(K),K;Q$7,K;j	a3;I$104,H,H;D	H,H;A(E)(H),K;I$1,K,K;A	K,(E)(H);R	a3;a2:I$24,L,G;D	G,G;C(J)(G),G;I$4,G,G;D	G,G;C(J)(G),G;D	F,L;C	G,(J)(L);A	f,H;A$9048228,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a4;a3:C	80a,E;C	E,80(G)
d(c)
a4:
d(c)
a5:R	a5

TEXT ·Fn5267(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a2;A	32(E),G;U$16,F,J;C	J,80(E);I$6,K,J;D	J,J;Y(G)(J),J;AU$6,J,a0;D	K,J;C(G)(J),J;D	J,L;C(G)(L),L;I	L<<3,J,L;I$4,J,K;I$4,L,J;R	a1;a0:I$8,K,J;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,52a;C	J,56a;R	a5;a2:O Hp25(SB);a3:Af$0;R	a3;a4:A	L,K;a5:C	K,60a;I$4,K,L;D	L,L;C(G)(L),P;AU$22,P,a6;A	L,64a;D	K,J;A(G)(J),J;U$8,F,L;D	L,L;A	J,(G)(L);U$8,F,K;A E,8a;V(H,K),16a;O ·Fn5267(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8;A	32(E),G;A	64a,F;C(G)(F),P
C	l0+8(FP),H
C	60a,K;C	52a,F;C	56a,J;a6:AU$24,P,a7;D	K,L;AC	56(E),(P,S);C	H,X;C(G)(L),G;v	S,X;AK	aa;I	X<<4,P,P;AC(P),(P,n);A	Ty4(SB),S;v	S,P;j	a9;A	L,64a;A(n),K;A	G,H;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a8;A	32(K),G;A	64a,F;C	E,(G)(F);A	K,E
C	l0+8(FP),H
C	60a,K;C	52a,F;C	56a,J;a7:I$8,K,L;Q	L,J;AS	a4;C	F,80(E)
d(c)
a8:
d(c)
a9:A	P,E;A	S,H;A	Ty2(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);Af$0

TEXT ·Fn5483(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$44,H,F;D	F,F;C(K)(F),H;W	H,a5
A	E,m+0(FP)
A	F,64a;C	H,52a;I$12,H,G;D	G,G;C(K)(G),G;W	G,a1;D	G,J;C(K)(J),L;U$1,L,P;C	P,(K)(J);Q$1,L;AA	a0;I$4,G,J;D	J,J;C(K)(J),K;A$-1008,J;Ag	J,K;j	a1;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	52a,H;R	a1;a0:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	52a,H;a1:A E,8a;C H,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;C	52a,F;I$16,F,G;D	G,G;C(K)(G),H;W	H,a3;A	G,56a;D	H,J;C(K)(J),L;U$1,L,P;C	P,(K)(J);Q$1,L;AA	a2;I$4,H,J;D	J,J;C(K)(J),J;A$-1008,L;Ag	L,J;j	a3;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;C	52a,F;A	56a,G;R	a3;a2:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K;C	52a,F;A	56a,G;a3:C	f,(K)(G);I$8,F,G;D	G,G;A	f,(K)(G);D	F,F;A	f,(K)(F);A	64a,F;C(K)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;A	32(K),E;A	64a,H;C	f,(E)(H);R	a5;a4:
d(c)
a5:
d(c)

TEXT ·Fn5558(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;I$4,H,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;N	L,a0;A	f,P;R	a1;a0:I$144,L,P;D	P,P;AG(J)(P),P;a1:
A	E,m+0(FP)
Q	P,K;An	a2;I$64,H,L;D	L,L;C(J)(L),J;A	H,K;A$9121568,F;A$245,G;A	J,H;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn5529(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;A	f,E
C E,r0+16(FP)
d(c)
a2:
C	H,l0+8(FP)
C	K,l1+12(FP)
A	L,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn22922(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a3;C	E,68a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a5;C	E,72a;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E;C	76a,F;A	80a,G;a5:I	F,E,H;I$20,H,H;D	H,H;k	f,(G)(H)
C	l0+8(FP),H
I$28,H,H;D	H,H;C(G)(H),H
C	l1+12(FP),K
Ak$3,K,K;I	K<<1,K,K;I	H,K,H;I$16,H,K;D	K,K;A	f,(G)(K);I$8,H,K;D	K,K;A$-1,F;A	F,(G)(K);D	H,H;C	E,(G)(H);A$1,E
C E,r0+16(FP)
d(c)

TEXT ·Fn5764(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,92a;U$144,L,F;C	F,80(E);I$28,H,P;D	P,P;C(J)(P),P;N	P,a3;I$16,H,P;D	P,P;C(J)(P),P;I$20,P,S;D	S,S;C(J)(S),S;D	S,S;C(J)(S),S;U	S,P,P;D	P,P;C(J)(P),S;W	S,a2;I$268,S,X;D	X,X;Y(J)(X),X;AQ$2,X,a0;I$8,K,H;D	H,H;A$2,K;C	K,(J)(H);R	a4;a0:
C	K,l1+12(FP)
A	P,96a;D	S,L;C(J)(L),J;I$20,J,H;A	f,K;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11238(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	32(J),H;W	E,a1;A	96a,E;C(H)(E),E;I$268,E,E;D	E,E;AG(H)(E),E;AB$8,E,E
C	l1+12(FP),K
I$8,K,K;D	K,K;Q$0,E;A$3,E;A$2,F;AF	NE,E,F,E;C	E,(H)(K);A	J,E;C	92a,L;R	a4;a1:C	92a,E;U$120,E,K;D	K,K;C(H)(K),K;A$146,F;AB	F,K,K
C	l1+12(FP),F
I$8,F,F;D	F,F;Q$0,K;A$3,K;A$2,G;AF	NE,K,G,K;C	K,(H)(F);A	E,L;A	J,E;R	a4;a2:A	·_consts+440(SB),L;C(J)(L),H;A	f,K;A$8520894,F;A	f,G;A E,8a;C H,16a;A K,24a;V(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	J,E;C	92a,L;R	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;N	K,a5;A	H,E;C	92a,L;a4:C	L,80(E)
d(c)
a5:
d(c)

TEXT ·Fn5961(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	a8;a0:
A	E,m+0(FP)
C	F,68a;A	32(E),G;U$16,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),L;W	L,a1;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;W	K,a5;R	a3;a1:
C	K,l1+12(FP)
C	J,76a;I$16,H,H;D	H,H;C(G)(H),H;C	H,72a;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a3;A	32(H),F
C	l1+12(FP),G
I$8,G,J;D	J,J;A$775,L;C	L,(F)(J);D	G,G;A	G,96a;C	E,(F)(G);C	68a,G;U$8,G,G;D	G,G;A	G,88a;A$7,J;C	J,(F)(G);C	76a,K;D	K,G;A	G,80a;A$23707240,J;C	J,(F)(G);A	E,F;A	H,E;A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a3;A	32(H),F;A	88a,G;A$775,J;C	J,(F)(G);A	80a,G;C	E,(F)(G);A	96a,G;C(F)(G),F;A	H,E;A	F,H;C	76a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	72a,G;U$4,G,J;D	J,J;U$8,G,G;D	G,G;C(F)(G),G;I$12,G,G;D	G,G;C(F)(G),G;AC	56(E),(L,P);C(F)(J),H;A	80a,J;C(F)(J),K;v	P,G;AK	a7;I	G<<4,L,F;AC(F),(F,n);A	Ty0(SB),G;v	G,F;j	a6;A(n),F;O(F)
A	m+0(FP),F
C	40(F),G;N	G,a3;W	E,a2;A	F,H;R	a5;a2:A	F,E;A	f,H;A$9062412,K;A	f,F;A E,8a;V(H,K),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:
d(c)
a4:A	G,H;a5:C	68a,E;C	E,80(H)
d(c)
a6:A	F,E;A	G,H;A	Ty2(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn6361(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),P;C	80(E),S;C	S,92a;U$16,S,X;C	X,80(E);I$28,H,T;D	T,T;C(P)(T),T;Q$1,T;j	a3
C	J,l4+24(FP)
I$56,H,T;D	T,T;Y(P)(T),T;I$48,H,H;Q$6,T;j	a0;D	H,T;C(P)(T),T;R	a1;a0:
C	K,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	L,l5+28(FP)
C	X,100a;C	H,96a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;W	E,a2;A	32(F),P
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
C	l5+28(FP),L
C	92a,S;C	100a,X;A	E,T
A	m+0(FP),E
a1:I$16,T,Z;D	Z,Z;C(P)(Z),Z;U$12,S,S;D	S,S;C	Z,(P)(S);D	X,S;I$20,T,T;C	T,(P)(S);A	K,H;A	L,K;A$8813435,J;A	X,L;A	F,P;A	G,F;A	P,G;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;N	S,a6;A	32(P),H
C	l4+24(FP),K
D	K,K;C	E,(H)(K);A	f,E;R	a5;a2:A	F,E;A$9,H;A$1,K;A$4,F;C	96a,G;R	a4;a3:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A$1,H;A	f,K;A	f,F;A	f,G;a4:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),P;N	P,a6;A	L,P;A$-1,E;a5:C	92a,H;C	H,80(P)
C E,r0+32(FP)
d(c)
a6:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn6421(SB),$112-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),G;C	80(E),J;C	J,96a;U$80,J,L;C	L,100a;C	L,80(E);I$28,H,L;D	L,L;C(G)(L),H;U$36,J,L;D	L,L;U$20,J,P;C	P,(G)(L);U$40,J,L;D	L,L;U$16,J,P;C	P,(G)(L);U$44,J,L;D	L,L;U$8,J,P;C	P,(G)(L);U$48,J,L;D	L,L;U$4,J,P;C	P,(G)(L);U$48,J,F;A$8391839,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a1;AD$1,E;j	a0;A$-1,E;R	a3;a0:A	32(G),P;C	96a,S;U$20,S,X;D	X,X;C(P)(X),X;U$64,S,T;D	T,T;C	X,(P)(T);U$4,S,X;D	X,X;C(P)(X),X;C	100a,L;D	L,T;C	X,(P)(T);U$8,S,X;D	X,X;C(P)(X),X;U$76,S,T;D	T,T;C	X,(P)(T);U$16,S,X;D	X,X;t(P)(X),F0;U$72,S,S;D	S,S;t	F0,(P)(S);A	G,E
C	l1+12(FP),H
C	l4+24(FP),K
C	l2+16(FP),F
A$9172831,G;A$8438394,J;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),S;W	S,a2;a1:A	f,E
C E,r0+32(FP)
d(c)
a2:A	32(P),H
C	l3+20(FP),K
D	K,K;C	E,(H)(K);A	P,G;A	f,E;a3:C	96a,H;C	H,80(G)
C E,r0+32(FP)
d(c)

TEXT ·Fn6454(SB),$128-24
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),S;C	80(E),X;C	X,104a;U$32,X,G;C	G,80(E);I$8,K,T;D	T,T;Y(S)(T),T;Q$4,T;j	a0;D	K,J;A(S)(J),J;R	ab;a0:Q$5,T;j	a4;D	K,J;t(S)(J),F0;Aa	F0,F0;AA	a1;A	f,J;R	ab;a1:t	·gcf64_c3e0000000000000(SB),F1;Aa	F1,F0;AS	a2;A$-9223372036854775808,J;R	ab;a2:t	·gcf64_43e0000000000000(SB),F1;Aa	F0,F1;AS	a3;A$9223372036854775807,J;R	ab;a3:FCVTZSD	F0,J;R	ab;a4:Q$6,T;j	ad;D	K,T;C(S)(T),T;I$20,T,Z;D	Z,Z;k(S)(Z),Z;Q$57,Z;Ad	a5;A$-1,J;R	ae;a5:
C	H,l0+8(FP)
C	G,108a;I$16,T,Z;D	Z,Z;C(S)(Z),K;I$20,T,H;U$8,X,F;U$16,X,G;A$1,J;A	f,L;A	f,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;C P,40a;O ·gcasmFwdFn13637(SB);C 48a,E
A	m+0(FP),S
C	40(S),X;N	X,af;A	32(S),J;Q$4,E;j	a6;C	104a,L;U$8,L,P;D	P,P;A(J)(P),P;A	S,E
C	l0+8(FP),H
C	108a,G;A	L,X;A	J,S;A	P,J;R	ab;a6:Q$5,E;j	ac;C	104a,L;U$16,L,P;D	P,P;t(J)(P),F0;Aa	F0,F0;AA	a7;A	f,P;R	aa;a7:t	·gcf64_c3e0000000000000(SB),F1;Aa	F1,F0;AS	a8;A$-9223372036854775808,P;R	aa;a8:t	·gcf64_43e0000000000000(SB),F1;Aa	F0,F1;AS	a9;A$9223372036854775807,P;R	aa;a9:FCVTZSD	F0,P;aa:A	S,E
C	l0+8(FP),H
C	108a,G;A	L,X;A	J,S;A	P,J;ab:AU$63,J,ah;R	ae;ac:A	S,E
C	l0+8(FP),H
C	108a,G;A	J,S;A$-1,J;R	ae;ad:A$-1,J;ae:A	J,112a;D	G,J;C	H,(S)(J);A	f,H;A$2,K;A$9050505,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;W	L,ag;af:A	f,E
A E,r0+16(FP)
d(c)
ag:A	J,E;C	104a,X;A	112a,J;ah:C	X,80(E);A	J,E
A E,r0+16(FP)
d(c)

TEXT ·Fn6488(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;I$176,H,J;D	J,J;A	J,72a;C(G)(J),H;W	H,a2;I$4,H,L;D	L,L;C(G)(L),L;AQ$6,L,a1;D	H,P;C(G)(P),S;U$1,S,X;C	X,(G)(P);Q$1,S;j	a1;AU$7,L,a0;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),K
C	l2+16(FP),F
A	72a,J;R	a1;a0:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),G
C	l1+12(FP),K
C	l2+16(FP),F
A	72a,J;a1:C	f,(G)(J);a2:W	K,a5;Q$0,F;Ad	a5;I$28,F,K;AB$-8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:
d(c)
a4:C	E,68a;A	32(K),G;A	G,80a;I$16,E,J;D	J,J
C	l2+16(FP),F
C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);I$20,E,H;A	K,E
C	l1+12(FP),K
A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);A	72a,G;C	68a,J;A	80a,L;C	J,(L)(G)
C	l2+16(FP),G
I	G,J,G;I$20,G,G;D	G,G;k	f,(L)(G);a5:
d(c)

TEXT ·Fn6547(SB),$144-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
A	32(E),G;A	G,128a;C	80(E),G;C	G,108a;U$1056,G,J;C	J,80(E);U$1024,G,H;C	H,104a;A	f,K;A$1024,F;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	108a,G;U$1032,G,J;D	J,J;A	J,120a;A	128a,L;A	f,(L)(J);U$1040,G,J;D	J,J;A	J,112a;A	f,(L)(J);U$1044,G,G
A	m+0(FP),E
C	l2+16(FP),H
C	104a,K;A$1024,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn6487(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a0;A	32(G),L;AQ$31,E,a1;C	108a,P;U$1024,P,S;D	S,S;k(L)(S),F;C	104a,S;AO$1,S,S;R	a6;a0:A	f,E
C E,r0+32(FP)
d(c)
a1:A	120a,F;A$2,J;C	J,(L)(F);A$-1,E;a2:
C	l2+16(FP),J
I$148,J,J;D	J,J;AG(L)(J),J;N	J,a3;C(L)(F),H
C	l1+12(FP),K
I$8,K,F;D	F,F;C	H,(L)(F);A	112a,H;A(L)(H),H;D	K,K;A	H,(L)(K);R	a4;a3:C	E,100a
C	l3+20(FP),F
D	F,F;C(L)(F),H;C	108a,F;U$1040,F,K;A	G,E;A E,8a;V(H,K),16a;O ·gcasmFwdFn13302(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a0;C	100a,E;A	F,G;a4:C	108a,H;C	H,80(G)
C E,r0+32(FP)
d(c)
a5:A	X,S;a6:I$1,S,X;D	S,T;k(L)(T),T;AB$255,T,Z;Q$32,Z;j	a7;A	X,S;R	a6;a7:U$14,T,g;AD$6,g;AS	a5;Q$43,Z;j	a8;A$1,E;R	a9;a8:Q$45,Z;j	aa;A	f,E;a9:D	X,Z;k(L)(Z),T;R	ab;aa:A	S,X;A$1,E;ab:U$48,T,S;Q$9,S;AS	ac;I$1,X,X;A	f,H;R	ag;ac:A	f,H;ad:U$1040,P,L;A	f,P;U	H,P,P;Q$0,E;AF	NE,P,H,P;A	G,E;A	L,H
C	l2+16(FP),K
A	P,G
C	l4+24(FP),J
A E,8a;V(H,K),16a;C F,24a;A G,32a;C J,40a;O ·gcasmFwdFn6546(SB);C 48a,E
A	m+0(FP),L
C	40(L),P;N	P,a0;A	32(L),F;AQ$31,E,ae;A	L,G;A	F,L;A	f,E;A	120a,F;R	a2;ae:A	L,G;A	F,L;R	a1;af:I$1,X,X;A	S,H;A	Z,S;ag:I	H,H,T;I	T<<2,T,T;D	X,Z;k(L)(Z),Z;U$48,Z,Z;D	S,S;U	S,T,S;Q$10,Z;Am	af;A	S,H;R	ad

TEXT ·Fn6576(SB),$96-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),F
C l3+24(FP),G
C	80(E),K;C	K,64a;U$32,K,K;C	K,80(E);A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a7;A	32(K),F
C	l1+12(FP),G
I$8,G,J;D	J,J;A$775,L;C	L,(F)(J);D	G,G;C	E,(F)(G)
A	l2+16(FP),F
v$0,F;Ad	a0;A	G,80a;R	a3;a0:A	f,E;a1:C	64a,H;C	H,80(K)
C E,r0+32(FP)
d(c)
a2:U$1,F,F;A	E,K;a3:A	F,72a;C	64a,F;U$20,F,F;A	K,E
C	l0+8(FP),H
A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn6499(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;AQ$31,E,a6;A	F,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a7;A	32(H),J;C	64a,L;U$8,L,P;D	P,P;A$775,S;C	S,(J)(P);U$16,L,P;D	P,P;C	E,(J)(P);U$20,L,P;D	P,P;C(J)(P),F;U$16,L,K;C	K,68a;A	H,E
C	l0+8(FP),H
A$1,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn6500(SB)
A	m+0(FP),E
C	40(E),J;N	J,a7
C	l3+24(FP),F
A$559038242,G;AD	G,F;AA	a4;A	32(E),G;R	a5;a4:C	68a,H;A$2,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn6551(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A	32(E),G;a5:A	80a,F;C(G)(F),H;C	68a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a7;A	72a,F;v$1,F;j	a2;A	E,K;R	a0;a6:A	F,K;A$-1,E;R	a1;a7:A	f,E
C E,r0+32(FP)
d(c)

TEXT ·Fn6668(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,76a;U$16,L,G;C	G,80(E);I$28,H,P;D	P,P;C(J)(P),P;I$24,H,S;D	S,S;Y(J)(S),S;A	·_consts+448(SB),X;C(J)(X),X;U$12,L,T;D	T,T;C	X,(J)(T);D	G,X;U$4,L,L;C	L,(J)(X);I$16,H,J;Q$8,S;AF	EQ,J,f,K;A	P,H;A$9242667,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),G;AD$1,E;j	a0
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(G)(E);C	76a,L;R	a5;a0:C	76a,L;U$4,L,P;D	P,P;C(G)(P),P;I$8,P,S;D	S,S;Y(G)(S),S;Q$8,S;j	a1;D	P,P;C(G)(P),P;U$8,P,P;D	P,P;C(G)(P),P;W	P,a1;I$12,P,P;D	P,P;C(G)(P),H;N	H,a2;a1:
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(G)(E);R	a5;a2:A	P,80a;A	J,E
C	l1+12(FP),K
A$1,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn6678(SB)
A	m+0(FP),G
C	40(G),J;W	J,a4;a3:
d(c)
a4:A	32(G),E;A	80a,H;C	f,(E)(H);A	G,J;C	76a,L;a5:C	L,80(J)
d(c)

TEXT ·Fn6952(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;U$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;U$36,F,J;Q$6,J;AR	a1;Q$36,F;AA	a2;Q$42,F;j	a3;I$32,H,F;D	F,F;C(G)(F),J;W	J,a3;I$24,H,L;D	L,L;A(G)(L),P;v$0,P;Ad	a5
C	K,l1+12(FP)
A	F,64a;A	L,56a;A	f,J;A	f,P;R	a7;a1:Q$43,F;AA	a2;Q$45,F;j	a3;a2:W	K,a3;I$16,H,K;D	K,K;C(G)(K),K;W	K,a3;A	K,J;R	a5;a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),F;N	F,a4;C	80(K),E;I$32,E,E;C	E,80(K)
d(c)
a4:
d(c)
a5:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l0+8(FP),H
R	a3;a6:C	44a,S;I$4,S,S
C	l0+8(FP),H
C	l1+12(FP),K
A	J,L;A	S,J;A	G,P;A	F,G;A	64a,F;a7:C(G)(F),S;I	S,J,X;D	X,X;C(G)(X),G;W	G,a8;C	J,44a;A	P,48a;A	G,H;A E,8a;V(H,K),16a;O ·Fn6952(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;A	48a,G;I$1,G,G;A	56a,J;A(F)(J),L;v	G,L;AR	a6;A	64a,K;C(F)(K),J;R	a5;a8:A	S,J;R	a5;a9:R	a9

TEXT ·Fn7210(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,100a;U$16,L,G;C	G,80(E);I$16,H,P;D	P,P;C(J)(P),P;U$16,P,P;D	P,P;C(J)(P),P;N	P,a1;A	·_consts+456(SB),G;C(J)(G),G;W	G,a0;I$16,G,G;D	G,G;C(J)(G),G;A	·_consts+464(SB),P;C(J)(P),J;Q	G,J;AA	a7;a0:A	f,H;A$8521472,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a5;A	G,E;C	100a,L;R	a7;a1:I$28,H,S;D	S,S;C(J)(S),S;N	S,a4;D	P,S;Y(J)(S),S;Q$1,S;j	a2;I$292,P,S;D	S,S;C(J)(S),S;W	S,a2;I$16,P,S;D	S,S;Y(J)(S),S;AQ$5,S,a3;a2:A	K,H;A	P,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a5;A	F,E;C	100a,L;R	a7;a3:I$4,P,L;D	L,L;C(J)(L),L;D	G,P;C	L,(J)(P);A	·_consts+464(SB),L;C(J)(L),H;A	f,K;A$8638912,F;A E,8a;C H,16a;A K,24a;V(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;N	L,a5;A	J,E;C	100a,L;R	a7;a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;W	K,a6;a5:
d(c)
a6:A	H,E;C	100a,L;a7:C	L,80(E)
d(c)

TEXT ·Fn7279(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a4;I$16,H,J;D	J,J;C(G)(J),J;U$16,J,J;D	J,J;C(G)(J),J;N	J,a1;A	·_consts+456(SB),J;C(G)(J),J;W	J,a0;I$16,J,J;D	J,J;C(G)(J),J;A	·_consts+464(SB),L;C(G)(L),G;Q	J,G;AA	a3;a0:A	f,H;A$8521472,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5
d(c)
a1:
C	K,l1+12(FP)
I$20,J,K;D	K,K;C(G)(K),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a2;C	E,72a;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E;C	76a,F;A	80a,G;a2:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(G)(K);D	H,H;C	E,(G)(H);I	F,E,E;I$20,E,E;D	E,E;k	f,(G)(E);a3:
d(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a6;a5:
d(c)
a6:
d(c)

TEXT ·Fn728(SB),$96-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	F,80a;U$64,F,F;C	F,84a;C	F,80(E);A$11,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn663(SB);C 24a,E;I$1,E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,76a;A$11,H;A	E,K
A	m+0(FP),E
A E,8a;V(H,K),16a;O ·gcasmFwdFn663(SB);C 24a,E;W	E,a0;C	76a,E;R	a1;a0:
A	m+0(FP),E
C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E;a1:C	E,72a
A	m+0(FP),E
A$10,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn663(SB);C 24a,E;I$1,E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,68a;A$10,H;A	E,K
A	m+0(FP),E
A E,8a;V(H,K),16a;O ·gcasmFwdFn663(SB);C 24a,E;W	E,a2;C	68a,E;R	a3;a2:
A	m+0(FP),E
C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	f,E;a3:C	E,64a
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A	32(E),F;C	80a,G;U$12,G,J;D	J,J;A$9066992,L;C	L,(F)(J);U$16,G,J;D	J,J;A$8467899,L;C	L,(F)(J);U$16,G,K;A$2,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;C	80a,G;U$28,G,J;D	J,J;C	72a,L;C	L,(F)(J);U$32,G,J;D	J,J;A$8743155,L;C	L,(F)(J);U$32,G,K;A$2,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	80a,F;U$44,F,G;D	G,G;C	64a,J;C	J,(K)(G);U$48,F,G;D	G,G;A$8743474,J;C	J,(K)(G);U$48,F,K;A$2,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;C	80a,F;U$60,F,F;D	F,F;A$8750055,G;C	G,(K)(F);C	84a,F;D	F,G;A$8467626,J;C	J,(K)(G);A$2,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11006(SB)
A	m+0(FP),K
C	40(K),F;W	F,a5;a4:
d(c)
a5:C	80a,E;C	E,80(K)
d(c)

TEXT ·Fn7292(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a4;I$16,H,J;D	J,J;C(G)(J),J;U$16,J,J;D	J,J;C(G)(J),J;N	J,a1;A	·_consts+456(SB),J;C(G)(J),J;W	J,a0;I$16,J,J;D	J,J;C(G)(J),J;A	·_consts+464(SB),L;C(G)(L),G;Q	J,G;AA	a3;a0:A	f,H;A$8521472,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5
d(c)
a1:
C	K,l1+12(FP)
D	J,K;C(G)(K),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;AB$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;A	32(K),G;I$16,E,J;D	J,J;C	76a,F;C	F,(G)(J);I$8,E,J;D	J,J;A	f,(G)(J);D	E,J;A$94489280513,L;A	L,(G)(J);W	F,a2;C	E,72a;A	G,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB);C	72a,E;C	76a,F;A	80a,G;a2:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(G)(K);D	H,H;C	E,(G)(H);I	F,E,E;I$20,E,E;D	E,E;k	f,(G)(E);a3:
d(c)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a6;a5:
d(c)
a6:
d(c)

TEXT ·Fn744(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$16,J,L;C	L,80(E);I$28,H,P;D	P,P;C(G)(P),P;N	P,a4;I$16,H,P;D	P,P;C(G)(P),P;U$72,P,S;D	S,X;Y(G)(X),T;Q$1,T;j	a3;U$36,P,T;D	T,T;C(G)(T),G;W	G,a0;A	f,H;A$8812656,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),J;N	J,a6;A	G,E;C	68a,J;R	a5;a0:
C	K,l1+12(FP)
C	L,84a;C	P,80a;C	S,76a;A	X,96a;U$32,P,H;A E,8a;C H,16a;O ·gcasmFwdFn13518(SB)
A	m+0(FP),E
C	40(E),K;N	K,a6;A	32(E),K;C	80a,F;U$68,F,F;D	F,F;C(K)(F),H;W	H,a1;A	F,88a;A E,8a;C H,16a;O ·gcasmFwdFn23084(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;N	E,a2;A	K,E;A	F,K;a1:A	96a,H;k	f,(K)(H);C	68a,J;A	K,G
C	l1+12(FP),K
R	a3;a2:C	E,72a;A	88a,G;C(F)(G),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn22924(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),J;C	84a,G;D	G,L;C	E,(J)(L);A	K,E;C	76a,H;C	72a,K;A$8626846,F;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn743(SB)
A	m+0(FP),J
C	40(J),L;N	L,a6;A	32(J),E
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,K;C	K,(E)(H);A	J,E;C	68a,J;R	a5;a3:I$8,K,H;D	H,H;A$3,K;C	K,(G)(H);R	a5;a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;N	K,a6;A	H,E;C	68a,J;a5:C	J,80(E)
d(c)
a6:
d(c)

TEXT ·Fn7634(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,J;A	J,96a;C(G)(J),L;N	L,a0
C	H,l0+8(FP)
A E,8a;O ·gcasmFwdFn11434(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a1;A	32(H),G;A	96a,J;C	E,(G)(J)
C	l0+8(FP),H
A	E,L
A	m+0(FP),E
a0:D	L,L;A	f,(G)(L);I$44,H,L;D	L,L;C(G)(L),P;W	P,a2;A	L,88a;R	al;a1:
d(c)
a2:A	f,H;a3:C(G)(J),P;I$4,P,P;D	P,P;k	f,(G)(P);W	H,ad;I$12,H,S;D	S,S;C(G)(S),S;I$40,S,S;D	S,S;C(G)(S),S;D	S,X;Y(G)(X),X;N	X,a4;A$8879606,Z;A	f,H;R	ab;a4:I$1,S,T;A	X,H;A$8879606,K;A$4,F;R	a6;a5:I$1,T,T;U$1,F,F;A	Z,K;a6:D	K,Z;Y(G)(Z),Z;Q	Z,X;j	a9;W	Z,a8;W	F,a7;D	T,X;Y(G)(X),X;I$1,K,Z;N	X,a5;A	f,X;R	aa;a7:A	K,Z;R	aa;a8:A	K,Z;R	aa;a9:A	K,Z;aa:A	X,K;A	H,X;A	K,H;ab:D	Z,T;Y(G)(T),T;Q	T,H;AA	ac;Q$49,X;j	ad;I$1,S,S;D	S,S;Y(G)(S),S;N	S,ad;ac:A$1,S;k	S,(G)(P);ad:C(G)(L),L;N	L,ah;ae:A	f,H;af:N	H,ag;C	H,76a;A$1,H;A$8882527,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;C	76a,H;ag:I$12,H,K;D	K,K;C(G)(K),K;I$40,K,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a1;A	32(K),H;A	96a,K;C(H)(K),K;D	K,K;C	E,(H)(K)
d(c)
ah:I$8,L,P;D	P,P;C(G)(P),H;W	H,aj;C	L,80a;A$8884994,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,ai;A	F,E;A	96a,J;C	80a,L;R	aj;ai:C	80a,J;I$36,J,L;D	L,L;C(G)(L),L;W	L,ak;A	F,E;A	J,L;A	96a,J;aj:I$24,L,L;D	L,L;C(G)(L),L;N	L,ah;R	ae;ak:A	F,E;A	96a,J;C	80a,H;R	af;al:I$8,P,S;D	S,S;C(G)(S),H;W	H,an;C	P,84a;A$9023392,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;W	E,am;A	F,E;A	96a,J;A	88a,L;C	84a,P;R	an;am:C	84a,J;I$36,J,L;D	L,L;C(G)(L),L;W	L,ao;A	F,E;A	88a,L;A	J,P;A	96a,J;an:I$24,P,P;D	P,P;C(G)(P),P;N	P,al;R	a2;ao:A	F,E;A	96a,J;A	88a,L;C	84a,H;R	a3

TEXT ·Fn7829(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C	80(E),G;C	G,64a;U$32,G,G;C	G,72a;C	G,80(E);A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn7817(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a1;A	32(F),G
C	l2+16(FP),H
I$56,H,J;D	J,J;C(G)(J),J;N	J,a3;A$104857601,J;v	J,E;Am	a0;C	64a,J;U$24,J,J;D	J,J;A	E,(G)(J);C	72a,J;D	J,L;A$104857600,P;A	P,(G)(L);A	F,E;A$9012003,K;A	J,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn7818(SB)
A	m+0(FP),G
C	40(G),J;N	J,a1;A	G,F;R	a3;a0:A	E,80a
C	l1+12(FP),H
I$12,H,H;D	H,H;A$1,K;C	K,(G)(H);A	F,E;A E,8a;O ·gcasmFwdFn11434(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a1;A	32(H),F;C	64a,G;U$4,G,J;D	J,J;A	J,96a;C	E,(F)(J)
C	l2+16(FP),F
I$100,F,F;C	F,68a;U$4,G,K;C	K,76a;A	H,E;A	F,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;A	96a,F;C(K)(F),F
C	l1+12(FP),G
I$8,G,G;D	G,G;A	G,88a;C	F,(K)(G);A	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a1;A	32(K),F;A	96a,G;C	E,(F)(G);A	K,E;C	68a,H;C	76a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),F
C	40(F),G;W	G,a2;a1:
d(c)
a2:A	32(F),E;A	96a,H;C(E)(H),H;A	88a,K;C(E)(K),K;I$4,K,G;D	G,G;A	80a,J;C	J,(E)(G);D	K,K;C	H,(E)(K);a3:C	64a,E;C	E,80(F)
d(c)

TEXT ·Fn7884(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),J;C	J,68a;U$32,J,F;C	F,80(E);I$28,H,L;D	L,L;C(G)(L),H;U$20,J,L;D	L,L;U$16,J,P;C	P,(G)(L);U$24,J,L;D	L,L;U$8,J,P;C	P,(G)(L);U$28,J,L;D	L,L;U$12,J,P;C	P,(G)(L);D	F,L;U$4,J,J;C	J,(G)(L);A$8549570,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),J;N	J,a3;A	32(G),J;AD$1,E;AA	a2;C	68a,L;U$12,L,P;D	P,P;C(J)(P),P;U$16,L,S;D	S,S;C(J)(S),S;Q	P,S;j	a1;U$4,L,E;D	E,E;C(J)(E),E;U$8,L,H;D	H,H;C(J)(H),H;C	80(G),K;U$4,K,F;D	F,F;C	E,(J)(F);U$8,K,E;D	E,E;C	H,(J)(E);U$9,K,H;D	H,H;k	f,(J)(H);W	P,a5;Q$1,P;AA	a0;A	f,K;R	a7;a0:A	f,K;R	a6;a1:A	·_consts+472(SB),L;C(J)(L),H;A	G,E;A$1,K;A$8825874,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn11514(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;R	a4;a2:A	·_consts+456(SB),K;C(J)(K),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn7880(SB)
A	m+0(FP),K
C	40(K),F;N	F,a3;A	K,J;R	a4;a3:
d(c)
a4:C	68a,E;C	E,80(J)
d(c)
a5:Y(J)(H),E
C	l1+12(FP),H
I$8,H,K;D	K,K;A$4,F;C	F,(J)(K);D	H,H;U$1,E,E;AJ$31,E,$1,E;U$1,E,E;C	E,E;A	E,(J)(H);A	G,J;R	a4;a6:Y(J)(H),P;C(J)(E),E;I	E,K,E;D	E,E;Y(J)(E),E;C(J)(F),F;I	K,F,K;D	K,K;Y(J)(K),K;AH	K,E,E;AO	P,E,E;k	E,(J)(H);R	a5;a7:Y(J)(H),S;C(J)(E),X;I	X,K,X;D	X,T;Y(J)(T),T;C(J)(F),Z;I	K,Z,Z;D	Z,g;Y(J)(g),g;AH	g,T,T;AO	S,T,S;k	S,(J)(H);Y	S,S;I$1,X,X;D	X,X;Y(J)(X),X;I$1,Z,T;D	T,T;Y(J)(T),T;AH	T,X,X;AO	X,S,S;k	S,(J)(H);I$2,K,K;AB$-2,P,S;Q	K,S;j	a7;AU$0,P,a5;R	a6

TEXT ·Fn8030(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;N	G,a2;C	80(E),G;U$16,G,J;C	J,80(E);A	·_consts+480(SB),L;C(F)(L),L;N	L,a0;A$7,H;A$23707240,J;R	a4;a0:
C	K,l1+12(FP)
C	G,68a;C	J,84a;I$24,L,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;A	32(K),F;A	·_consts+480(SB),G;C(F)(G),G;I$20,G,J;D	J,J;C(F)(J),J;W	J,a1;C	E,76a;I$16,G,G;D	G,G;C(F)(G),G;Ak$5,J,J;R	a6;a1:C	68a,G;A$775,H;A	E,J;A	K,E
C	l1+12(FP),K
R	a4;a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a3
d(c)
a3:
d(c)
a4:I$8,K,L;D	L,L;C	H,(F)(L);D	K,H;C	J,(F)(H);C	G,80(E)
d(c)
a5:U$32,J,J;I$32,G,G;a6:I$8,G,L;D	L,L;Y(F)(L),L;W	L,a7;C	G,80a;C	J,72a;D	G,G;C(F)(G),H;A	K,E;C	84a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11609(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;C	76a,H;C	84a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	76a,E
A	m+0(FP),K
C	80a,G;C	72a,J;a7:Q$32,J;j	a5;A	K,E
C	l1+12(FP),K
C	68a,G;A$775,H;C	76a,J;R	a4

TEXT ·Fn8215(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$96,H,F;D	F,F;C(K)(F),F;C	F,92a;I$24,F,G;D	G,G;C(K)(G),G;AB$240,G,G;W	G,a3;Q$32,G;AA	a0;I$48,H,H;A	H,J;R	a4;a0:I$88,H,G;D	G,G;Y(K)(G),K;I$80,H,J;N	K,a4;C	J,88a;A	G,96a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn8125(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;AD$1,E;AA	a2;A	32(K),H;C	92a,K;I$16,K,K;D	K,K;C(H)(K),K;C	88a,E;D	E,F;C	K,(H)(F);I$4,K,F;D	F,F;Y(H)(F),F;AU$6,F,a1;A	96a,K;A$6,F;C	F,(H)(K)
C E,r0+16(FP)
d(c)
a1:D	K,K;C(H)(K),F;I$1,F,F;C	F,(H)(K);A	96a,K;A$262,F;C	F,(H)(K)
C E,r0+16(FP)
d(c)
a2:A	f,E
C E,r0+16(FP)
d(c)
a3:I$88,H,G;D	G,G;Y(K)(G),K;I$80,H,G;W	K,a5;A	G,J;a4:A	J,E
C E,r0+16(FP)
d(c)
a5:C	G,84a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn8125(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a6;AD$1,E;AA	a8;A	K,E;A	f,H;C	92a,K;A	f,F;A	f,G;C	84a,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn8128(SB)
A	m+0(FP),L
C	40(L),L;W	L,a7;a6:A	f,E
C E,r0+16(FP)
d(c)
a7:C	84a,E
C E,r0+16(FP)
d(c)
a8:A	f,E
C E,r0+16(FP)
d(c)

TEXT ·Fn8299(SB),$144-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),T;C	80(E),Z;U$16,Z,L;C	L,80(E);A	·_consts+456(SB),g;C(T)(g),g;W	g,a0;A	f,H;R	a8;a0:
A	E,m+0(FP)
C	Z,120a;I$16,K,X;I$16,H,S;W	F,a1;D	F,g;C(T)(g),H;U$8,H,F;D	F,g;C(T)(g),g;N	g,a2;a1:A	S,H;A	X,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13685(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;C	120a,Z;A	E,H;A	F,E;R	a8;a2:C	L,124a;I$16,H,Z;D	Z,Z;C(T)(Z),K;A$8914091,G;A$7,J;A$2,P;A E,8a;V(H,K),16a;V(F,G),24a;V(J,L),32a;V(P,S),40a;C X,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),T;N	T,a6;A	32(E),F;A	·_consts+456(SB),G;C(F)(G),G;W	G,a3;C	120a,Z;A	f,H;R	a8;a3:C	120a,G;U$8,G,J;D	J,J;Y(F)(J),J;Q$4,J;j	a4;C	124a,H;D	H,K;A(F)(K),K;R	a5;a4:C	124a,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a6;C	124a,H;A	E,K;A	F,E;a5:A	K,128a;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;W	F,a7;a6:A	f,E
C E,r0+24(FP)
d(c)
a7:A	128a,H;v$0,H;AT	GT,H;AT	LT,F;U	F,H,H;A	K,E;C	120a,Z;a8:C	Z,80(E);A	H,E
C E,r0+24(FP)
d(c)

TEXT ·Fn8374(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a6;I$16,H,J;D	J,J;C(G)(J),J;U$56,J,L;D	L,L;C(G)(L),L;AD$1,L;AA	a5;U$120,J,E;D	E,E;Y(G)(E),H;W	H,a4;C(G)(E),E;U$128,J,H;Ag$65280,E;j	a0;A	H,E;R	a3;a0:AB$255,E,E;Q$10,E;j	a1;D	H,E;C(G)(E),E;I$17,E,H;D	H,H;Y(G)(H),H;I$8,E,E;W	H,a3;R	a2;a1:A	H,E;a2:D	E,F;C(G)(F),F;D	F,F;C(G)(F),J;I$1,J,J;C	J,(G)(F);a3:D	E,H;A(G)(H),H;I$8,E,E;D	E,E;C(G)(E),E;I$8,K,F;D	F,F;C	E,(G)(F);D	K,E;A	H,(G)(E)
d(c)
a4:I$8,K,E;D	E,E;A$1,H;C	H,(G)(E)
d(c)
a5:A	f,H;A$9057933,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7
d(c)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a8;a7:
d(c)
a8:
d(c)

TEXT ·Fn8378(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a6;I$16,H,J;D	J,J;C(G)(J),J;U$56,J,L;D	L,L;C(G)(L),L;AD$1,L;AA	a5;U$72,J,E;D	E,E;Y(G)(E),H;W	H,a4;C(G)(E),E;U$80,J,H;Ag$65280,E;j	a0;A	H,E;R	a3;a0:AB$255,E,E;Q$10,E;j	a1;D	H,E;C(G)(E),E;I$17,E,H;D	H,H;Y(G)(H),H;I$8,E,E;W	H,a3;R	a2;a1:A	H,E;a2:D	E,F;C(G)(F),F;D	F,F;C(G)(F),J;I$1,J,J;C	J,(G)(F);a3:D	E,H;A(G)(H),H;I$8,E,E;D	E,E;C(G)(E),E;I$8,K,F;D	F,F;C	E,(G)(F);D	K,E;A	H,(G)(E)
d(c)
a4:I$8,K,E;D	E,E;A$1,H;C	H,(G)(E)
d(c)
a5:A	f,H;A$9057933,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7
d(c)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a8;a7:
d(c)
a8:
d(c)

TEXT ·Fn8379(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;N	J,a6;I$16,H,J;D	J,J;C(G)(J),J;U$56,J,L;D	L,L;C(G)(L),L;AD$1,L;AA	a5;U$88,J,E;D	E,E;Y(G)(E),H;W	H,a4;C(G)(E),E;U$96,J,H;Ag$65280,E;j	a0;A	H,E;R	a3;a0:AB$255,E,E;Q$10,E;j	a1;D	H,E;C(G)(E),E;I$17,E,H;D	H,H;Y(G)(H),H;I$8,E,E;W	H,a3;R	a2;a1:A	H,E;a2:D	E,F;C(G)(F),F;D	F,F;C(G)(F),J;I$1,J,J;C	J,(G)(F);a3:D	E,H;A(G)(H),H;I$8,E,E;D	E,E;C(G)(E),E;I$8,K,F;D	F,F;C	E,(G)(F);D	K,E;A	H,(G)(E)
d(c)
a4:I$8,K,E;D	E,E;A$1,H;C	H,(G)(E)
d(c)
a5:A	f,H;A$9057933,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;N	G,a7
d(c)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;W	H,a8;a7:
d(c)
a8:
d(c)

TEXT ·Fn8437(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),L;C	96(E),P;U	P,L,P;Q$65536,P;Aj	a0;O Hp25(SB);R	a7;a0:
A	E,m+0(FP)
C	L,92a;A	32(E),P;U$16,L,G;C	G,80(E);I$28,H,S;D	S,S;C(P)(S),S;N	S,a2;I$16,H,S;D	S,S;C(P)(S),S;U$56,S,X;D	X,X;C(P)(X),T;AD$1,T;AA	a1;A	·_consts+488(SB),J;C(P)(J),J;I$4,J,J;D	J,J;C(P)(J),J;D	G,L;C	J,(P)(L);A	·_consts+440(SB),J;C(P)(J),H;A	f,K;A$8991349,F;A E,8a;C H,16a;A K,24a;V(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;N	L,a4;R	a3;a1:C	S,100a;A$7,L;C	L,(P)(X);U$48,S,H;C	H,96a;A	·_consts+496(SB),L;C(P)(L),K;A	f,F;A	f,G;A	f,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11548(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;N	L,a4;A	32(E),G;A	·_consts+496(SB),J;C(G)(J),H;I$296,H,J;D	J,J;C(G)(J),G;AC	56(E),(J,L);v	L,G;AK	a6;I	G<<4,J,G;AC(G),(G,n);A	Ty5(SB),J;v	J,G;j	a5;A(n),G;C	96a,K;A	f,F;O(G)
A	m+0(FP),G
C	40(G),J;N	J,a4;A	32(G),H;C	100a,K;U$32,K,K;D	K,K;C	E,(H)(K);A	G,J;R	a3;a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;N	K,a4;A	H,J;a3:C	92a,E;C	E,80(J)
d(c)
a4:
d(c)
a5:A	G,E;A	J,H;A	Ty2(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn8449(SB),$96-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;Aj	a0;O Hp25(SB);R	ae;a0:A	32(E),G;U$16,F,J;C	J,80(E);I$64,H,L;D	L,L;C(G)(L),P;I$8,P,P;D	P,P;C(G)(P),G;AC	56(E),(P,S);v	S,G;AK	ad;I	G<<4,P,G;AC(G),(G,n);A	Ty4(SB),P;v	P,G;j	ac
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,68a;C	J,76a;A	L,80a;A(n),K;O(K)
A	m+0(FP),K
C	40(K),F;N	F,a6;A	32(K),F;A	·_consts+456(SB),G;C(F)(G),G;W	G,a1;A	K,E;A$2,H;R	a9;a1:N	E,a2;A	K,E;A$2,H;R	a9;a2:A	80a,G;C(F)(G),G;I$12,G,G;D	G,G;C(F)(G),G;W	G,a4;AC	56(K),(F,J);v	J,G;AK	ab;I	G<<4,F,F;AC(F),(F,n);A	Ty6(SB),H;v	H,F;j	aa;C	E,72a;A(n),F;A	K,E
C	l0+8(FP),H
C	76a,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a6;A	32(E),G;A	·_consts+456(SB),J;C(G)(J),J;W	J,a3;A$2,H;R	a9;a3:
C	l1+12(FP),J
D	J,J;C(G)(J),H;C	76a,K;C	72a,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11573(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;N	G,a6;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;N	F,a6;R	a8;a4:I$9,E,G;D	G,G;Y(F)(G),G;W	G,a5;D	E,G;C(F)(G),G;D	G,G;C(F)(G),J;I$1,J,J;C	J,(F)(G);a5:
C	l1+12(FP),G
D	G,G;C(F)(G),H;A	E,F;A	K,E;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;W	G,a7;a6:A	f,E
C E,r0+16(FP)
d(c)
a7:A	F,K;a8:A	K,E;A	f,H;a9:C	68a,K;C	K,80(E);A	H,E
C E,r0+16(FP)
d(c)
aa:A	F,E;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:Af$0;R	ae

TEXT ·Fn8462(SB),$80-12
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;I$48,H,G;D	G,G;C(F)(G),G;U$88,G,J;D	J,J;C(F)(J),L;W	L,a0
C	H,l0+8(FP)
A	J,64a;U$84,G,G;D	G,G;A	G,56a;C(F)(G),P;Q$0,P;AR	a4;R	a2;a0:I$48,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),K;N	K,a1
d(c)
a1:
d(c)
a2:A	L,H;A$40,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11463(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a1;A	32(F),K;A	56a,G;C	f,(K)(G);A	64a,G;C	E,(K)(G);A	F,E
C	l0+8(FP),H
R	a0;a3:A	L,P;a4:C(F)(J),L;Ak$3,P,S;I	S<<2,S,S;I	S,L,L;I$16,L,S;D	S,S;Y(F)(S),S;W	S,a5;D	L,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn13460(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),K;A	64a,F;C(K)(F),F;A	56a,G;C(K)(G),K;Ak$3,K,K;I	K<<2,K,K;I	K,F,K;I$8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;N	K,a1;A	32(E),F;A	56a,G;C(F)(G),P
C	l0+8(FP),H
A	64a,J;a5:U$1,P,L;C	L,(F)(G);Q$1,P;AR	a3;C(F)(J),L;R	a2

TEXT ·Fn8632(SB),$80-20
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,56a;U$48,G,J;C	J,60a;C	J,80(E);D	K,L;A(F)(L),L;I$8,K,P;D	P,P;C(F)(P),P;D	H,S;A(F)(S),S;I$8,H,X;D	X,X;C(F)(X),X;A	·_consts+504(SB),T;A$2,Z;C	Z,(F)(T);A	·_consts+512(SB),T;C	J,(F)(T);A	·_consts+520(SB),J;U$32,G,T;C	T,(F)(J);U$24,G,J;D	J,J;C	X,(F)(J);U$32,G,J;D	J,J;A	S,(F)(J);U$8,G,J;D	J,J;C	P,(F)(J);U$16,G,G;D	G,G;A	L,(F)(G);A$28000792,H;A$28000840,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn12021(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F;C	56a,G;U$40,G,J;D	J,J;Y(F)(J),J;Q$4,J;j	a0;C	60a,H;D	H,H;A(F)(H),H;R	a3;a0:C	60a,H;A	f,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a1;A	E,64a;A	F,E;C	60a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),F;W	F,a2;a1:A	f,E
C E,r0+16(FP)
d(c)
a2:A	K,E;C	56a,G;A	64a,H;a3:C	G,80(E);v$0,H;AT	GT,H;AT	LT,K;U	K,H,E
C E,r0+16(FP)
d(c)

TEXT ·Fn8733(SB),$128-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,J;D	J,J;C(G)(J),J;Q$1,J;j	a5;I$56,H,J;D	J,J;Y(G)(J),J;I$48,H,H;Q$6,J;j	a0;D	H,J;C(G)(J),J;R	a1;a0:C	H,92a;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;W	E,a4;A	32(F),G;A	E,J;A	F,E;a1:C	J,100a;A	·_consts+528(SB),L;I$8,J,P;D	P,P;C(G)(L),L;A(G)(P),S;CBNZ	S,a2;C	L,84a;A	P,112a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),G;A	112a,K;A(G)(K),S;C	100a,J;C	84a,L;a2:I$16,L,P;D	P,P;C(G)(P),P;I$12,L,L;D	L,L;C(G)(L),L;AO	S,L,L;I	L<<2,P,L;D	L,L;C(G)(L),L;AD$1,L;AA	a3;I	P,L,L;I$24,L,X;D	X,X;C(G)(X),X;Q	X,J;AA	aa;C	P,88a;A	S,104a;R	ab;a3:A	f,H;R	a8;a4:A	F,E;A$9,H;A$1,K;A$4,F;C	92a,G;R	a6;a5:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$1,H;A	f,K;A	f,F;A	f,G;a6:A	G,J;A	F,G;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a7
d(c)
a7:
d(c)
a8:W	H,a9;D	H,F;C(G)(F),H;I$36,H,F;D	F,F;Y(G)(F),F;AU$0,F,a9;A	·_consts+536(SB),F;C(G)(F),F;W	F,a9;A$16,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13403(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;N	G,a7;N	E,a9;A	32(F),G;A	·_consts+536(SB),J;C(G)(J),H;A	F,E;C	100a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13309(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;N	F,a7;a9:
d(c)
aa:A	L,H;R	a8;ab:I$16,L,T;D	T,T;A(G)(T),T;v	T,S;j	ac;W	X,ac;I$16,X,T;D	T,T;C(G)(T),F;I$16,J,T;D	T,T;C(G)(T),T;Q	F,T;j	ac;C	L,96a;I$20,X,H;I$20,J,K;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,ae;A	G,E;C	96a,L;C	88a,P;A	104a,S;A	J,G;C	100a,J;ac:I$12,L,L;D	L,L;C(G)(L),L;AD$1,L;AA	ad;I	P,L,L;I$24,L,X;D	X,X;C(G)(X),X;Q	X,J;j	ab;R	aa;ad:A	f,H;R	a8;ae:A	G,E;A	J,G;C	96a,L;C	100a,J;R	aa

TEXT ·Fn8756(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),G;C	G,84a;U$32,G,J;C	J,80(E);I$28,H,L;D	L,L;C(F)(L),F;W	F,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;N	K,a4;A	H,F;R	a5;a0:
C	K,l1+12(FP)
C	J,92a;U$64,G,K;C	K,88a;C	K,80(E);AC	120(E),(F,G);A	232(F),F;A	E,H;A	G,E;O(F)
A	m+0(FP),F
A	32(F),G;AU$31,E,a1;A	·_consts+544(SB),H;A	f,K;U	E,K,K;C	K,(G)(H);A$-1,E;R	a2;a1:A	G,96a;A	F,E;C	92a,H;C	88a,K;A$24,F;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
A	m+0(FP),F
A	96a,G;A$3,E;a2:C	92a,H;C	H,80(F);AD$1,E;j	a3
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(G)(E);R	a5;a3:A	F,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;N	K,a4;A	32(H),F
C	l1+12(FP),G
I$8,G,J;D	J,J;A$775,L;C	L,(F)(J);D	G,J;C	E,(F)(J);C	92a,J;D	J,J;t(F)(J),F0;A	H,E;A	G,H;A	f,K;A E,8a;C H,16a;A K,24a;t F0,32a;O ·gcasmFwdFn11561(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;C	84a,G;U$24,G,G;D	G,G;t(F)(G),F0
C	l1+12(FP),H
A$1,K;A E,8a;C H,16a;A K,24a;t F0,32a;O ·gcasmFwdFn11561(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;C	84a,G;U$16,G,G;D	G,G;t(F)(G),F0
C	l1+12(FP),H
A$2,K;A E,8a;C H,16a;A K,24a;t F0,32a;O ·gcasmFwdFn11561(SB)
A	m+0(FP),F
C	40(F),G;W	G,a5;a4:
d(c)
a5:C	84a,E;C	E,80(F)
d(c)

TEXT ·Fn8838(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$28,H,P;D	P,P;C(L)(P),P;Q$1,P;j	a3;I$56,H,P;D	P,P;Y(L)(P),P;I$48,H,S;Q$9,P;j	a2
C	K,l1+12(FP)
A	·_consts+552(SB),G;C(L)(G),G;D	S,J;C(L)(J),J;I$16,J,P;D	P,P;C(L)(P),P;Q	G,P;AA	a0;A	·_consts+560(SB),G;C(L)(G),G;Q	P,G;j	a1;a0:I$20,J,H;D	H,H;C(L)(H),H;C	H,80a;A E,8a;O ·gcasmFwdFn11185(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;C	80a,H
C	l1+12(FP),K
A E,8a;V(H,K),16a;O ·gcasmFwdFn8837(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;C	80a,H;A E,8a;C H,16a;O ·Fn11188(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5
d(c)
a1:C	S,84a;A$1,H;A$8987137,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),L;C	84a,S;a2:A	·_consts+456(SB),P;C(L)(P),L;Q$0,L;A$1,L;A$9,P;AF	NE,L,P,L;A$14,P;AF	EQ,P,f,P;A$1,H;R	a4;a3:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$1,L;A	f,H;A	f,P;A	f,S;a4:A	H,K;A	f,F;A	P,G;A	S,J;A	L,H;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a5
d(c)
a5:
d(c)

TEXT ·Fn9096(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$2,G;j	am
C	K,l1+12(FP)
I$56,H,G;D	G,G;Y(F)(G),G;I$48,H,J;Q$5,G;j	a0;D	J,G;t(F)(G),F1;R	a2;a0:
C	H,l0+8(FP)
C	J,88a;A	J,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,ao;Aa	F0,F0;AA	a1;A$1,H;C	88a,K;R	al;a1:A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
t	F0,F1;a2:I$72,H,G;D	G,G;Y(F)(G),G;I$64,H,H;Q$5,G;j	a3;D	H,H;t(F)(H),F2;R	a4;a3:C	H,84a;t	F1,96a;A$2,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,ao;Aa	F0,F0;j	ak;A	32(E),F
C	l1+12(FP),K
t	96a,F1;t	F0,F2;a4:I$8,K,H;D	H,H;A$5,G;C	G,(F)(H);Aa	F2,F2;AT	EQ,H;Aa	F1,F1;AT	EQ,G;Ag	G,H;j	a5;As	F2,F1,F0;R	aj;a5:t	F2,H;Aw$32,H,G;A$1072693248,J;U	J,G,J;AO	H,J,J;W	J,ai;AJ$30,G,$2,G;AB$2,G,J;t	F1,L;AJ$32,L,$31,P;AO	L>>63,J,J;AO	L,P,S;N	S,a7;Q$2,J;j	a6;t	·gcf64_400921fb54442d18(SB),F0;R	aj;a6:Q$3,J;j	ag;t	·gcf64_c00921fb54442d18(SB),F0;R	aj;a7:AJ$32,H,$31,S;AO	S,H,H;N	H,a8;AB$-9223372036854775808,L,E;A$4609753056924675352,H;AO	H,E,E;t	E,F0;R	aj;a8:A$2146435072,H;Q	H,S;AA	af;A$67108864,X;I	X,S,T;Q	H,P;AT	NE,H;Q	T,P;AT	LS,T;Ag	H,T;j	a9;AB$-9223372036854775808,L,E;A$4609753056924675352,H;AO	H,E,E;t	E,F0;R	aj;a9:C	J,92a;AU$1,G,aa;I	X,P,H;Q	H,S;At	aa;t	f,F0;R	ab;aa:BI	F2,F1,F1;t	F1,H;AB$9223372036854775807,H,H;t	H,F0;A E,8a;t F0,16a;O ·gcasmFwdFn37860(SB);t 24a,F0
A	m+0(FP),H
A	32(H),F
C	l1+12(FP),K
C	92a,J;ab:Q$1,J;j	ac;t	F0,E;AH$-9223372036854775808,E,E;t	E,F0;R	aj;ac:Q$2,J;j	ad;t	·gcf64_bca1a62633145c07(SB),F1;As	F1,F0,F1;t	·gcf64_400921fb54442d18(SB),F2;BD	F1,F2,F0;R	aj;ad:Q$3,J;j	ae;t	·gcf64_bca1a62633145c07(SB),F1;As	F1,F0,F1;t	·gcf64_c00921fb54442d18(SB),F2;As	F1,F2,F0;R	aj;ae:t	F0,F1;R	ag;af:Q	H,P;AA	ah;A	·_consts+576(SB),E;I	J<<3,E,E;D	E,E;t(F)(E),F0;t	F0,F1;ag:t	F1,F0;R	aj;ah:A	·_consts+568(SB),E;I	J<<3,E,E;D	E,E;t(F)(E),F0;R	aj;ai:t	F1,F0;A E,8a;t F0,16a;O ·gcasmFwdFn37860(SB);t 24a,F0
A	m+0(FP),H
A	32(H),F
C	l1+12(FP),K
aj:D	K,E;t	F0,(F)(E)
d(c)
ak:A$2,H;C	84a,K;al:A$9,F;A$20,G;R	an;am:A$2,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,ao;A$1,F;A	f,H;A	f,G;A	f,K;an:A	K,J;A	H,K;A	F,H;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,ao
d(c)
ao:
d(c)

TEXT ·Fn9128(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$2,G;j	ab
C	K,l1+12(FP)
I$56,H,G;D	G,G;Y(F)(G),G;I$48,H,J;Q$5,G;j	a0;D	J,G;t(F)(G),F0;R	a1;a0:
C	H,l0+8(FP)
C	J,76a;A	J,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,ad;Aa	F0,F0;j	a9;A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
a1:I$72,H,G;D	G,G;Y(F)(G),G;I$64,H,H;Q$5,G;j	a2;D	H,E;t(F)(E),F1;R	a3;a2:C	H,72a;t	F0,80a;A$2,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,ad;Aa	F0,F0;j	a8;A	32(E),F
C	l1+12(FP),K
t	F0,F1;t	80a,F0;a3:I$8,K,E;D	E,E;A$5,H;C	H,(F)(E);t	F1,E;I	E,E,H;CBZ	H,a7;Aa	F1,F1;j	a7;t	F0,H;AJ$52,H,$11,G;Q$2047,G;AA	a7;I	H,H,J;v	E<<1,J;At	a6;N	G,a5;Ak$12,H,G;AQ$63,G,a4;A	f,J;R	az;a4:A	f,G;R	ay;a5:AB$4503599627370495,H,J;AO$4503599627370496,J,J;R	af;a6:j	ae;t	f,F1;BA	F1,F0,F0;R	ae;a7:BA	F1,F0,F1;BI	F1,F1,F0;R	ae;a8:A$2,H;C	72a,K;R	aa;a9:A$1,H;C	76a,K;aa:A$9,F;A$20,G;R	ac;ab:A$2,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,ad;A$1,F;A	f,H;A	f,G;A	f,K;ac:A	K,J;A	H,K;A	F,H;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,ad
d(c)
ad:
d(c)
ae:D	K,E;t	F0,(F)(E)
d(c)
af:AJ$52,E,$11,L;N	L,ah;Ak$12,E,L;AQ$63,L,ag;A	f,P;R	ax;ag:A	f,L;R	aw;ah:AB$4503599627370495,E,E;AO$4503599627370496,E,E;ai:Q	G,L;An	as;aj:U	E,J,E;AU$63,E,ak;A	J,E;R	al;ak:CBZ	E,am;al:A$4503599627370495,J;v	J,E;At	ar;R	an;am:t	f,F1;BA	F1,F0,F0;R	ae;an:Q$0,G;Ad	ao;A$4503599627370496,J;U	J,E,E;D	G,G;AO	G<<52,E,E;R	ap;ao:A$1,J;U	G,J,G;D	G,G;Aw	G,E,E;ap:AB$-9223372036854775808,H,H;AO	E,H,E;t	E,F0;R	ae;aq:A	J,E;ar:U$1,G,G;I	E,E,J;A$2251799813685248,L;v	L,E;Am	aq;A	J,E;R	an;as:U	E,J,P;AU$63,P,at;A	J,P;R	au;at:CBZ	P,av;au:U$1,G,G;I	P,P,J;Q	G,L;An	as;A	L,G;R	aj;av:t	f,F1;BA	F1,F0,F0;R	ae;aw:A$1,P;U	L,P,S;D	S,S;Ak	S,E,E;R	ai;ax:U$1,P,P;I	L,L,L;AU$63,L,ax;A	P,L;R	aw;ay:A$1,L;U	G,L,P;D	P,P;Ak	P,H,J;R	af;az:U$1,J,J;I	G,G,G;AU$63,G,az;A	J,G;R	ay

TEXT ·Fn9129(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$2,G;j	a7
C	K,l1+12(FP)
I$56,H,G;D	G,G;Y(F)(G),G;I$48,H,J;Q$5,G;j	a0;D	J,G;t(F)(G),F0;R	a2;a0:
C	H,l0+8(FP)
C	J,76a;A	J,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,a9;Aa	F0,F0;AA	a1;A$1,H;C	76a,K;R	a6;a1:A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
a2:I$72,H,G;D	G,G;Y(F)(G),G;I$64,H,H;Q$5,G;j	a3;D	H,E;t(F)(E),F1;R	a4;a3:C	H,72a;t	F0,80a;A$2,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,a9;Aa	F0,F0;j	a5;A	32(E),F
C	l1+12(FP),K
t	F0,F1;t	80a,F0;a4:I$8,K,E;D	E,E;A$5,H;C	H,(F)(E);D	K,E;BI	F1,F0,F0;t	F0,(F)(E)
d(c)
a5:A$2,H;C	72a,K;a6:A$9,F;A$20,G;R	a8;a7:A$2,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$1,F;A	f,H;A	f,G;A	f,K;a8:A	K,J;A	H,K;A	F,H;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9
d(c)
a9:
d(c)

TEXT ·Fn9130(SB),$96-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;Q$2,G;j	a7
C	K,l1+12(FP)
I$56,H,G;D	G,G;Y(F)(G),G;I$48,H,J;Q$5,G;j	a0;D	J,G;t(F)(G),F2;R	a2;a0:
C	H,l0+8(FP)
C	J,76a;A	J,H;A$1,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,a9;Aa	F0,F0;AA	a1;A$1,H;C	76a,K;R	a6;a1:A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),K
t	F0,F2;a2:I$72,H,G;D	G,G;Y(F)(G),G;I$64,H,H;Q$5,G;j	a3;D	H,H;t(F)(H),F3;R	a4;a3:C	H,72a;t	F2,80a;A$2,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11529(SB);t 24a,F0
A	m+0(FP),E
C	40(E),F;N	F,a9;Aa	F0,F0;j	a5;A	32(E),F
C	l1+12(FP),K
t	80a,F2;t	F0,F3;a4:I$8,K,H;D	H,H;A$5,K;C	K,(F)(H);t	F2,F0;t	F3,F1;A E,8a;FSTPD(F0,F1),16a;O ·gcasmFwdFn37887(SB);t 32a,F0
A	m+0(FP),H
A	32(H),H
C	l1+12(FP),K
D	K,K;t	F0,(H)(K)
d(c)
a5:A$2,H;C	72a,K;a6:A$9,F;A$20,G;R	a8;a7:A$2,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$1,F;A	f,H;A	f,G;A	f,K;a8:A	K,J;A	H,K;A	F,H;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a9
d(c)
a9:
d(c)

TEXT ·Fn9151(SB),$48-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,H;D	H,H;C(F)(H),H;W	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a1
d(c)
a0:
C	K,l1+12(FP)
A E,8a;O ·gcasmFwdFn11079(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;W	K,a2;a1:
d(c)
a2:A	32(H),K;A	·_consts+584(SB),F;A(K)(F),G;CMN$1,G;AA	a3;A	·_consts+592(SB),G;A(K)(G),G;CMN$1,G;AA	a3;AU$63,G,a5
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(K)(E)
d(c)
a3:W	E,a4;I$28,E,H;D	H,H;D(K)(H),H;A	H,(K)(F);I$32,E,H;D	H,H;D(K)(H),G;A	·_consts+592(SB),H;A	G,(K)(H);I$8,E,H;D	H,H;A(K)(H),H;A	·_consts+600(SB),F;A	H,(K)(F);I$88,E,E;D	E,E;A(K)(E),E;A	·_consts+608(SB),H;A	E,(K)(H);R	a5;a4:A	H,E;A E,8a;O ·gcasmFwdFn14085(SB);C 16a,E
A	m+0(FP),H
A	32(H),K;A	·_consts+584(SB),F;D	E,G;A	G,(K)(F);A	H,E;A E,8a;O ·gcasmFwdFn14086(SB);C 16a,E
A	m+0(FP),H
A	32(H),K;A	·_consts+592(SB),H;D	E,G;A	G,(K)(H);a5:
C	l1+12(FP),E
I$8,E,H;D	H,H;A$4,F;C	F,(K)(H);D	E,E;A	G,(K)(E)
d(c)

TEXT ·Fn9213(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$28,H,P;D	P,P;C(L)(P),P;Q$1,P;j	a3;I$56,H,P;D	P,P;Y(L)(P),L;I$48,H,H;Q$9,L;AA	a0;A$9,K;A$1,F;A$14,G;R	a4;a0:
C	K,l1+12(FP)
A E,8a;C H,16a;O ·gcasmFwdFn9214(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a5;W	E,a2;A	32(K),H;I$8,E,K;D	K,K;C(H)(K),K;I$12,E,F;D	F,F;C(H)(F),F;I$16,E,E;D	E,E;C(H)(E),E
C	l1+12(FP),G
I$8,G,J;D	J,J;C	E,(H)(J);I$4,G,J;D	J,J;C	F,(H)(J);D	G,F;C	K,(H)(F);Ag$65280,E;AA	a1;D	K,E;C(H)(E),K;I$1,K,K;C	K,(H)(E);a1:
d(c)
a2:A	K,E;A$1,H;A$8448226,K;A	f,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5
d(c)
a3:A$1,H;A	H,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$1,K;A	f,F;A	f,G;A	f,H;a4:A	H,J;A	K,H;A	F,K;A	f,F;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;N	L,a5
d(c)
a5:
d(c)

TEXT ·Fn9412(SB),$16-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
A	32(E),G;W	F,a0;A	H,E;R	a3;a0:A	H,E;a1:D	H,K;k	f,(G)(K);U	E,H,E
C E,r0+24(FP)
d(c)
a2:I$1,K,K;A	L,F;a3:D	K,J;U$1,F,L;Y(G)(J),J;Q$2,L;Am	a4;A	J,P;Q$37,P;j	a4;I$1,K,P;D	P,P;Y(G)(P),P;U$48,P,S;AO$32,P,X;U$97,X,X;Q$10,S;AT	LO,S;Q$6,X;AT	LO,X;AO	X,S,S;W	S,a4;I$2,K,S;D	S,S;Y(G)(S),S;A	S,X;U$48,X,T;AO$32,X,Z;U$97,Z,Z;Q$10,T;AT	LO,T;Q$6,Z;AT	LO,Z;AO	Z,T,T;N	T,a5;a4:D	H,F;k	J,(G)(F);R	a6;a5:AJ$6,X,$26,J;I	J<<3,J,J;AB$15,S,S;AJ$6,P,$26,X;I	X<<3,X,X;I	X,P,P;AO	P<<4,S,P;I	J,P,J;D	H,P;k	J,(G)(P);I$2,K,K;U$3,F,L;a6:I$1,H,H;N	L,a2;R	a1

TEXT ·Fn9440(SB),$112-28
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
A	32(E),J;D	G,L;C(J)(L),L;D	L,L;C(J)(L),L;N	L,a0;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn9441(SB);C 32a,E
A	m+0(FP),J
C	40(J),J;N	J,a2
C E,r0+24(FP)
d(c)
a0:C	L,76a;D	L,L;A	L,88a;A(J)(L),J;A	J,80a;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn9441(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;N	L,a2;N	E,a3;C	E,68a;A	32(J),G;A	G,96a;A	88a,L;A(G)(L),L;A	80a,P;v	P,L;Ad	a1;U	P,L,L;Ak$2,L,F;W	F,a1;C	76a,G;I	P<<2,G,G;I$12,G,H;A	J,E;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	68a,E;A	96a,G
A	m+0(FP),J
a1:C	76a,L;I$8,L,L;D	L,L;C(G)(L),L;N	L,a4;A	f,E
C E,r0+24(FP)
d(c)
a2:A	f,E
C E,r0+24(FP)
d(c)
a3:
C E,r0+24(FP)
d(c)
a4:D	L,P;A(G)(P),P;v$0,P;Ad	a5;Ak$2,P,F;W	F,a5;C	L,72a;I$12,L,H;A	J,E;A	f,K;A E,8a;V(H,K),16a;C F,24a;O Hp51(SB);C	68a,E;A	96a,G
A	m+0(FP),J
C	72a,L;a5:I$8,L,L;D	L,L;C(G)(L),L;N	L,a4;R	a3

TEXT ·Fn9571(SB),$128-36
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),J
C l5+28(FP),L
A	32(E),J;N	K,a0;A	f,H;R	a7;a0:
C	K,l1+12(FP)
C	L,l5+28(FP)
I$16,K,P;D	P,P;A	P,112a;C(J)(P),J;Q$4,J;j	a1;I$20,K,H;A$4,K;A$8879606,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;W	E,a6;A	112a,P;C(L)(P),L;A	J,E
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A	L,J
C	l5+28(FP),L
a1:Q$3,J;j	a2;I$20,K,H;A$3,K;A$8578816,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E
A	m+0(FP),J
A	32(J),L;W	E,a5;A	112a,P;C(L)(P),L;A	J,E
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A	L,J
C	l5+28(FP),L
a2:Q$2,J;j	a3;I$20,K,H;A$2,K;A$8746113,F;A	K,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn13678(SB);C 32a,E;W	E,a4
A	m+0(FP),E
C	l1+12(FP),K
a3:I$20,K,H;A E,8a;C H,16a;O ·Fn37968(SB);C 24a,E
A	m+0(FP),K
A	32(K),J;Q$0,E;AT	NE,F;A	K,E
C	l1+12(FP),K
C	l3+20(FP),G
C	l5+28(FP),L
A	F,H
C	l2+16(FP),F
R	a7;a4:
A	m+0(FP),E
A	32(E),J
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
C	l5+28(FP),L
A$1,H;R	a7;a5:A	J,E
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A	L,J;A$1,H
C	l5+28(FP),L
R	a7;a6:A	J,E
C	l1+12(FP),K
C	l2+16(FP),F
C	l3+20(FP),G
A	L,J;A$1,H
C	l5+28(FP),L
a7:Q$16,L;j	aa;AC	·_consts+616(SB),(L,P);Y(J)(L),L;C(J)(P),P;A	·_consts+632(SB),S;C(J)(S),J;Q$0,P;A$16,P;AF	NE,P,f,P;AO	L,P,L;Q$0,J;A$32,J;AF	NE,J,f,J;AO	L,J,J;AB$4,J,L;AB	L>>2,H,L;N	L,a9;AU$3,J,a8;A	f,H;A$2,K;A$8484415,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),J;N	J,ab;A$-1,E
C E,r0+32(FP)
d(c)
a8:C	H,108a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13417(SB);C 24a,E
A	m+0(FP),K
A	32(K),F
C	l3+20(FP),G
C	l2+16(FP),J
I	J,G,G;D	G,G;k	E,(F)(G);C	108a,E;W	E,ac;A	·_consts+624(SB),L;C(F)(L),L;W	L,ad;A	·_consts+640(SB),L;C(F)(L),L;W	L,ad;A	·_consts+648(SB),P;C(F)(P),P;Q$0,L;AR	ag;R	ad;a9:A	f,H;A$2,K;A$8452113,F;A	f,G;A E,8a;V(H,K),16a;V(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),J;N	J,ab;A$-1,E
C E,r0+32(FP)
d(c)
aa:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13417(SB);C 24a,E
A	m+0(FP),K
A	32(K),K
C	l3+20(FP),F
C	l2+16(FP),G
I	G,F,F;D	F,F;k	E,(K)(F);A	f,E
C E,r0+32(FP)
d(c)
ab:A	f,E
C E,r0+32(FP)
d(c)
ac:A	f,E
C E,r0+32(FP)
d(c)
ad:A	f,E;ae:N	E,ac;A	·_consts+656(SB),L;Y(F)(L),L;AU$0,L,ac;A	K,E;A$8663296,H;A$14,K;A$7388,F;A	f,G;A$112,J;A E,8a;V(H,K),16a;V(F,G),24a;C J,32a;O ·gcasmFwdFn10974(SB);C 40a,E
A	m+0(FP),L
C	40(L),P;N	P,ab;W	E,ac;A	E,H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn10975(SB);C 24a,E
A	m+0(FP),K
C	40(K),K;N	K,ab;R	ac;af:U$1,L,L;I$4,P,P;ag:D	P,S;C(F)(S),S;D	S,S;C(F)(S),S;I$16,S,X;D	X,X;C(F)(X),X;Q$14,X;j	ah;C	P,104a;C	L,100a;I$20,S,H;A	K,E;A$8663296,K;A$14,F;A E,8a;V(H,K),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),J;W	E,ai;A	G,K;C	100a,L;C	104a,P;A	J,F;ah:Q$1,L;j	af;R	ad;ai:A	G,K;A$1,E;A	J,F;R	ae

TEXT ·Fn9644(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,G;D	G,G;C(F)(G),G;N	G,a0;I$16,H,G;D	G,G;C(F)(G),J;I$16,J,L;D	L,L;C(F)(L),L;I$24,L,L;D	L,L;C(F)(L),L;W	L,a2
C	H,l0+8(FP)
C	K,l1+12(FP)
A	G,64a;C	J,60a;C	L,52a;I$32,J,F;R	a5;a0:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a1
d(c)
a1:
d(c)
a2:I$104,J,E;D	E,E;A$6,L;C	L,(F)(E);A	·_consts+128(SB),E;C(F)(E),E;I$96,J,J;D	J,J;C	E,(F)(J);C(F)(G),E;I$24,H,G;D	G,G;C(F)(G),G;I$20,H,H;D	H,H;C(F)(H),H;I$4,K,J;D	J,J;C	H,(F)(J);I$8,K,H;D	H,H;C	G,(F)(H);D	K,H;C	E,(F)(H);Ag$65280,G;AA	a3;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);a3:
d(c)
a4:A	H,J;A	G,F;a5:C	F,56a;A	J,H;A	F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13599(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F;C	56a,G;I$8,G,J;D	J,J;A$1,L;C	L,(F)(J);I$16,G,G;C	60a,H;C	52a,J;I	J<<4,H,L;I$32,L,L;Q	G,L;j	a4;A	64a,G;C(F)(G),J
C	l0+8(FP),H
C	l1+12(FP),K
R	a2

TEXT ·Fn981(SB),$112-20
M
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A	·_consts+88(SB),F;C(K)(F),F;C	F,76a;I$24,F,G;D	G,G;A	G,96a;C(K)(G),G;I$16,F,F;D	F,F;C(K)(F),K;MVN	K,K;AJ$30,K,$1,K;U	K,G,K;Ak$4,K,K;I$64,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),F;N	F,a3;C	E,72a;A	32(K),F;I$8,E,G;D	G,G;A	G,88a;A	f,(F)(G);D	E,G;A	G,80a;A	f,(F)(G);I$16,E,H;C	H,68a;A	K,E;C	76a,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A	32(F),H;C	72a,K;I$40,K,F;D	F,F;C	f,(H)(F);A	96a,F;C(H)(F),F;W	F,a4;C	76a,G;I$19,G,J;D	J,J;Y(H)(J),J;AU$1,J,a0;I$216,G,J;D	J,J;C(H)(J),J;N	J,a1;a0:I$32,G,J;R	a2;a1:A	·_consts(SB),L;C(H)(L),L;I	J,L,L;D	L,L;C(H)(L),J;a2:D	J,J;C(H)(J),J;D	G,G;Y(H)(G),G;I$48,K,L;I	F<<4,J,P;Q$1,G;j	ad;AB$3,F,G;N	G,ab;R	a7;a3:A	f,E
C E,r0+16(FP)
d(c)
a4:I$4,K,K;D	K,K;A$1,F;C	F,(H)(K)
C	l0+8(FP),F
U$8,F,G;D	G,G;C(H)(G),G;A	88a,J;C	G,(H)(J);I$12,G,G;D	G,G;C(H)(G),J;I$1,J,J;C	J,(H)(G);U$16,F,G;D	G,G;C(H)(G),G;W	G,a6;I$4,G,J;D	J,J;Y(H)(J),J;AQ$6,J,a5;D	G,J;C(H)(J),L;I$1,L,L;C	L,(H)(J);a5:A	80a,J;C	G,(H)(J);a6:U$12,F,F;D	F,F;C(H)(F),F;C	F,(H)(K);C	68a,E
C E,r0+16(FP)
d(c)
a7:U$1,F,F;AB$268435455,F,F;Q$3,F;AK	a9;R	a4;a8:I$64,L,L;A	F,J;a9:I$8,J,F;D	F,F;A(H)(F),F;I$8,L,G;D	G,G;A	F,(H)(G);D	J,F;A(H)(F),F;D	L,G;A	F,(H)(G);I$24,J,F;D	F,F;A(H)(F),F;I$24,L,G;D	G,G;A	F,(H)(G);I$16,J,F;D	F,F;A(H)(F),F;I$16,L,G;D	G,G;A	F,(H)(G);I$40,J,F;D	F,F;A(H)(F),F;I$40,L,G;D	G,G;A	F,(H)(G);I$32,J,F;D	F,F;A(H)(F),F;I$32,L,G;D	G,G;A	F,(H)(G);I$48,J,F;D	F,F;A(H)(F),F;I$48,L,G;D	G,G;A	F,(H)(G);I$56,J,F;D	F,F;A(H)(F),F;I$56,L,G;D	G,G;A	F,(H)(G);I$64,J,F;Q	F,P;j	a8;R	a4;aa:U$1,G,G;ab:I$8,J,S;D	S,S;A(H)(S),S;I$8,L,X;D	X,X;A	S,(H)(X);D	J,S;A(H)(S),S;D	L,X;A	S,(H)(X);I$16,L,L;I$16,J,J;Q$1,G;j	aa;R	a7;ac:I$16,L,L;A	F,J;ad:I$4,J,F;D	F,F;C(H)(F),F;D	J,G;C(H)(G),G;I$8,J,S;D	S,S;C(H)(S),S;I$8,L,X;D	X,X;C	S,(H)(X);I$4,L,X;D	X,X;C	F,(H)(X);D	L,F;C	G,(H)(F);Ag$65280,S;AA	ae;D	G,F;C(H)(F),G;I$1,G,G;C	G,(H)(F);ae:I$12,J,F;D	F,F;C(H)(F),F;I$12,L,G;D	G,G;C	F,(H)(G);I$16,J,F;Q	F,P;j	ac;R	a4

TEXT ·Fn9813(SB),$64-12
M
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),F;U	F,K,F;Q$65536,F;Aj	a0;O Hp25(SB);R	a5;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,44a;U$16,K,H;C	H,48a;C	H,80(E);A E,8a;O ·gcasmFwdFn9929(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),K;A	·_consts+664(SB),F;C(K)(F),F;N	F,a1;A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),F;C	48a,K;D	K,G;A$9248527,J;C	J,(F)(G);A$1,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9006(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),K;a1:A	·_consts+672(SB),F;Y(K)(F),K;AU$2,K,a2;C	80(E),H;C	H,40a;U$32,H,H;C	H,52a;C	H,80(E);A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A	32(E),F;C	40a,G;U$12,G,J;D	J,J;A$9066992,L;C	L,(F)(J);U$16,G,J;D	J,J;A$8667929,L;C	L,(F)(J);U$16,G,K;A$2,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9006(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F;C	52a,K;D	K,G;A$8419188,J;C	J,(F)(G);A	·_consts+680(SB),G;C(F)(G),G;C	40a,J;U$28,J,J;D	J,J;C	G,(F)(J);A$2,H;A E,8a;V(H,K),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;C	40a,K;C	K,80(E);a2:
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11006(SB)
A	m+0(FP),K
C	40(K),F;W	F,a4;a3:
d(c)
a4:C	44a,E;C	E,80(K)
d(c)
a5:R	a5

TEXT ·Fn9926(SB),$80-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),G;U	G,F,G;Q$65536,G;An	a0
A	E,m+0(FP)
A	32(E),G;U$32,F,F;C	F,80(E);I$12,H,F;D	F,F;C(G)(F),J;W	J,a2
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,64a;R	a4;a0:O Hp25(SB);a1:Af$0;R	a1;a2:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
C	80(K),F;I$32,F,F;C	F,80(K)
d(c)
a3:
C	l0+8(FP),H
A	K,G
C	l1+12(FP),K
a4:I$4,H,J;D	J,J;C(G)(J),J;W	J,a2;I$8,J,L;D	L,L;D	H,P;C(G)(P),S;C(G)(L),L;Q	J,S;j	a5;C	L,(G)(P);A	f,P;R	a6;a5:I$4,J,P;D	P,P;C(G)(P),P;I$8,P,S;D	S,S;C	L,(G)(S);a6:I$8,H,S;D	S,S;Q$0,L;AF	NE,L,H,L;I$4,L,L;D	L,L;C	P,(G)(L);C(G)(S),L;W	L,a7;D	J,P;AC	56(E),(S,X);C(G)(P),G;v	X,L;AK	ab;I	L<<4,S,L;AC(L),(L,n);A	Ty6(SB),P;v	P,L;j	aa;C	J,60a;A(n),F;A	K,H;A	G,K;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a8;C	60a,J;a7:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	64a,F;C(K)(F),G;U$1,G,J;C	J,(K)(F);Q$1,G;j	a3;R	a9;a8:
d(c)
a9:
C	l0+8(FP),H
R	a2;aa:A	L,E;A	P,H;A	Ty2(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Af$0

TEXT ·Fn9944(SB),$112-16
M
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$16,K,J;D	J,J;I$4,H,L;D	L,L;A	L,88a;C(G)(J),F;C	F,76a;C(G)(L),J;W	J,a0;D	H,P;C(G)(P),P;W	P,a0;U$1,J,S;I	F,P,X;Q	X,S;AK	a2;a0:
A	E,m+0(FP)
I$8,H,L;D	L,L;A	L,80a;C(G)(L),H;I	F,J,F;I$1024,F,K;A E,8a;V(H,K),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	80a,J;C	E,(G)(J);A	88a,J;C(G)(J),L;C	76a,P;I	P,L,L;I$1024,L,L;C	L,(G)(J)
C	l0+8(FP),J
D	J,L;C(G)(L),L;W	L,a1;A	J,H
C	l1+12(FP),K
A	L,P;A	E,J;A	F,E;C	76a,F;R	a3;a1:D	E,L;k	f,(G)(L);A	J,H
C	l1+12(FP),K
A	f,P;A	E,J;A	F,E;C	76a,F;R	a3;a2:I$8,H,J;D	J,J;C(G)(J),J;a3:W	F,a4;A	G,96a;I	P,J,H;I$20,K,K;A E,8a;V(H,K),16a;C F,24a;O Hp27(SB)
C	l0+8(FP),H
C	76a,F;A	96a,G;a4:I$8,H,E;D	E,E;C(G)(E),E;D	H,H;C(G)(H),K;I	E,K,E;I	F,E,E;D	E,E;k	f,(G)(E);C(G)(H),E;I	F,E,E;C	E,(G)(H)
d(c)

DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_412e848000000000+0(SB)/8,$0x412e848000000000
GLOBL ·gcf64_412e848000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_42fe0000+0(SB)/4,$0x42fe0000
GLOBL ·gcf32_42fe0000(SB),RODATA|NOPTR,$4
DATA ·gcf64_4194997000000000+0(SB)/8,$0x4194997000000000
GLOBL ·gcf64_4194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf32_7f000000+0(SB)/4,$0x7f000000
GLOBL ·gcf32_7f000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3fb8aa3b+0(SB)/4,$0x3fb8aa3b
GLOBL ·gcf32_3fb8aa3b(SB),RODATA|NOPTR,$4
DATA ·gcf32_cf000000+0(SB)/4,$0xcf000000
GLOBL ·gcf32_cf000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_4f000000+0(SB)/4,$0x4f000000
GLOBL ·gcf32_4f000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3717f7d1+0(SB)/4,$0x3717f7d1
GLOBL ·gcf32_3717f7d1(SB),RODATA|NOPTR,$4
DATA ·gcf32_bf317180+0(SB)/4,$0xbf317180
GLOBL ·gcf32_bf317180(SB),RODATA|NOPTR,$4
DATA ·gcf32_3f317180+0(SB)/4,$0x3f317180
GLOBL ·gcf32_3f317180(SB),RODATA|NOPTR,$4
DATA ·gcf32_b717f7d1+0(SB)/4,$0xb717f7d1
GLOBL ·gcf32_b717f7d1(SB),RODATA|NOPTR,$4
DATA ·gcf32_3acf3010+0(SB)/4,$0x3acf3010
GLOBL ·gcf32_3acf3010(SB),RODATA|NOPTR,$4
DATA ·gcf32_bd088868+0(SB)/4,$0xbd088868
GLOBL ·gcf32_bd088868(SB),RODATA|NOPTR,$4
DATA ·gcf32_40000000+0(SB)/4,$0x40000000
GLOBL ·gcf32_40000000(SB),RODATA|NOPTR,$4
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_c00921fb54442d18+0(SB)/8,$0xc00921fb54442d18
GLOBL ·gcf64_c00921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_bca1a62633145c07+0(SB)/8,$0xbca1a62633145c07
GLOBL ·gcf64_bca1a62633145c07(SB),RODATA|NOPTR,$8
TEXT ·Fn15935_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15935(SB),E
A E,ret+0(FP)
d
TEXT ·Fn33376_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn33376(SB),E
A E,ret+0(FP)
d
