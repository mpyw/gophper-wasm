//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp16 ·gcasmH16
#define Hp27 ·gcasmH27
#define Hp28 ·gcasmH28
#define Hp318 ·gcasmH318
#define Hp64 ·gcasmH64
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
#define E ADD
#define F R0
#define G R3
#define H R1
#define I NO_LOCAL_POINTERS
#define J R4
#define K R2
#define L R5
#define M R6
#define N CBNZW
#define O R10
#define P CALL
#define Q R7
#define R R12
#define S JMP
#define T CMPW
#define U R8
#define V R13
#define W R11
#define X SUB
#define Y R9
#define Z CBZW
#define c R14
#define d STPW
#define f R30
#define g RET
#define j MOVBU
#define k R15
#define l ZR
#define n R16
#define q UBFX
#define r AND
#define s EOR
#define t R17
#define u MOVB
#define v BNE
#define w R19
#define y MOVHU
#define z LDP
#define AA BEQ
#define AB FMOVD
#define AC CMP
#define AD R26
#define AE R20
#define AF CSEL
#define AG MOVH
#define AH WORD
#define AI RORW
#define AJ BHS
#define AK CSET
#define AL MADDW
#define AM MULW
#define AN ORR
#define AO TBZ
#define AP R27
#define AQ CMNW
#define AR R21
#define AS TSTW
#define AT HINT
#define AU BGE
#define AV LSL
#define AW TBNZ
#define AY R22
#define AZ BGT
#define Aa BHI
#define Ac FCMPD
#define Ad R25
#define Af BLS
#define Ag BLE
#define Ah MUL
#define Aj R24
#define Ak R23
#define Al LSR
#define Am FADDD
#define An FMULD
#define Aq BLO
#define Ar BLT
#define As UBFIZ
#define At SBFIZ
#define Au FSTPD
#define Av MADD
#define Aw CMN
#define Ay CBNZ
#define Az FDIVD
#define BA FSUBD
#define BB SDIVW
#define BC SCVTFD
#define BD SBFX
#define BE UMULH
TEXT ·Fn10120(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;C	·_consts+440(SB),H;C$1,K;A	K,(F)(H);C	·_consts+448(SB),H;C	l,(F)(H);C	·_consts+416(SB),H;A(F)(H),H;E$4,H,K;D	K,K;A(F)(K),K;Z	K,a0;E$12,H,G;D	G,G;A(F)(G),G;N	G,a1;a0:C	·_consts+456(SB),H;C$-1,K;A	K,(F)(H);S	a2;a1:E$8,H,H;D	H,H;A(F)(H),H;X$1,K,K;AL	H,G,K,H;E$28,H,K;D	K,K;y(F)(K),K;C	·_consts+456(SB),G;q$1,K,$15,K;A	K,(F)(G);E$24,H,H;D	H,H;A(F)(H),H;C	H,K;a2:C	·_consts+464(SB),H;A	K,(F)(H)
g(f)

TEXT ·Fn10167(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;A	J,56a;X$16,J,L;A	L,68a;A	L,80(F);C	·_consts+472(SB),M;j(G)(M),H;A	H,64a;T$1,H;v	a0;C$9790755,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn10895(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a4;A	64a,H;a0:C F,8a;A H,16a;P ·gcasmFwdFn10163(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;Z	F,a1;A	F,60a;C	32(K),G;A	68a,J;D	J,L;A	F,(G)(L);C	K,F;C$8635152,H;C	J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn10895(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a4;A	60a,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
S	a2;a1:C	K,F;C$9780394,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn10895(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a4;a2:A	64a,H;Z	H,a3;C$9783798,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn10895(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a4;C	G,F;a3:A	56a,H;A	H,80(F)
g(f)
a4:
g(f)

TEXT ·Fn10225(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;X$48,H,H;A	H,52a;A	H,80(F);C F,8a;P ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,J;X$12,J,L;D	L,L;C$8876453,M;A	M,(G)(L);X$16,J,L;D	L,L;C$8467738,M;A	M,(G)(L);X$16,J,K;C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,J;X$28,J,L;D	L,L;C$8876453,M;A	M,(G)(L);X$32,J,L;D	L,L;C$8467542,M;A	M,(G)(L);X$32,J,K;C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,J;X$44,J,J;D	J,J;C$9395937,L;A	L,(G)(J);A	52a,K;D	K,J;C$8743749,L;A	L,(G)(J);C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;P ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),K;Z	K,a1;a0:
g(f)
a1:A	48a,F;A	F,80(H)
g(f)

TEXT ·Fn10259(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;C	·_consts+480(SB),M;A(J)(M),M;X$12,L,Q;D	Q,Q;A	M,(J)(Q);D	G,M;X$4,L,L;A	L,(J)(M);C$9242667,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;AQ$1,F;AA	a0;C	32(J),F;A	68a,H;X$4,H,K;D	K,K;A(F)(K),K;D	K,K;A(F)(K),K;X$288,K,K;D	K,K;A(F)(K),K;E$12,K,K;D	K,K;A(F)(K),K;E$36,K,K;D	K,K;A(F)(K),K;E$28,K,K;D	K,K;A(F)(K),K
A	l1+12(FP),G
E$8,G,L;D	L,L;C$4,M;A	M,(F)(L);D	G,G;C	K,(F)(G);S	a1;a0:A	68a,H;a1:A	H,80(J)
g(f)
a2:
g(f)

TEXT ·Fn10260(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;C	·_consts+480(SB),M;A(J)(M),M;X$12,L,Q;D	Q,Q;A	M,(J)(Q);D	G,M;X$4,L,L;A	L,(J)(M);C$9242667,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;AQ$1,F;AA	a0;C	32(J),F;A	68a,H;X$4,H,K;D	K,K;A(F)(K),K;D	K,K;A(F)(K),K;X$288,K,K;D	K,K;A(F)(K),K;E$12,K,K;D	K,K;A(F)(K),K;E$36,K,K;D	K,K;A(F)(K),K;E$32,K,K;D	K,K;A(F)(K),K
A	l1+12(FP),G
E$8,G,L;D	L,L;C$4,M;A	M,(F)(L);D	G,G;C	K,(F)(G);S	a1;a0:A	68a,H;a1:A	H,80(J)
g(f)
a2:
g(f)

TEXT ·Fn1027(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),J;N	J,a2;E$16,H,J;D	J,J;A(G)(J),J;X$16,J,L;D	L,L;A(G)(L),M;N	M,a0
A	K,l1+12(FP)
C	L,64a;X$8,J,L;D	L,L;A(G)(L),H;X$12,J,J;D	J,J;A(G)(J),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn1051(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),G;C	64a,H;A	F,(G)(H)
A	l1+12(FP),K
C	F,M;a0:D	K,F;A	M,(G)(F);E$4,M,F;D	F,F;j(G)(F),F;AO$6,F,a1;E$8,K,F;D	F,F;C$6,H;A	H,(G)(F)
g(f)
a1:D	M,F;A(G)(F),H;E$1,H,H;A	H,(G)(F);E$8,K,F;D	F,F;C$262,H;A	H,(G)(F)
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn10292(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),J;N	J,a3
A	K,l1+12(FP)
E$16,H,J;D	J,J;A(G)(J),J;A	J,44a;X$12,J,L;D	L,L;A(G)(L),H;Z	H,a0;C	L,48a;C F,8a;A H,16a;P ·gcasmFwdFn15548(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),G;C	48a,K;A	l,(G)(K)
A	l1+12(FP),K
A	44a,J;a0:X$16,J,L;D	L,L;A(G)(L),H;Z	H,a1;C	L,48a;C F,8a;A H,16a;P ·gcasmFwdFn15716(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),G;C	48a,K;A	l,(G)(K)
A	l1+12(FP),K
A	44a,J;a1:X$8,J,J;D	J,J;A(G)(J),H;Z	H,a2;C	J,48a;C F,8a;A H,16a;P ·gcasmFwdFn15790(SB)
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),G;C	48a,F;A	l,(G)(F)
A	l1+12(FP),K
a2:E$8,K,F;D	F,F;C$3,H;A	H,(G)(F)
g(f)
a3:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn10302(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),J;N	J,a6;E$16,H,F;D	F,F;A(G)(F),F;X$16,F,F;D	F,F;A(G)(F),F;Z	F,a4;E$64,F,H;D	H,H;A(G)(H),H;N	H,a0;C$-1,F;S	a3;a0:E$4,H,H;D	H,H;A(G)(H),H;T$1,H;AA	a1;C	l,F;S	a3;a1:E$68,F,F;D	F,F;A(G)(F),H;N	H,a2;C	l,F;S	a3;a2:A	l,(G)(F);C$1,F;a3:T$1,F;AA	a5;a4:E$8,K,F;D	F,F;C$2,H;A	H,(G)(F)
g(f)
a5:E$8,K,F;D	F,F;C$3,H;A	H,(G)(F)
g(f)
a6:
C	F,m+0(FP)
C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a7
g(f)
a7:
g(f)

TEXT ·Fn10441(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;A	80(F),M;A	M,68a;X$16,M,Q;A	Q,80(F);X$28,H,U;D	U,U;A(L)(U),U;Z	U,a2
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	Q,84a;E$8,K,Y;D	Y,Y;C(L)(Y),O;Ay	O,a0;A	U,76a;C	Y,96a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),L;C	96a,K;C(L)(K),O
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	68a,M;A	84a,Q;A	76a,U;a0:E$16,U,Y;D	Y,Y;A(L)(Y),Y;E$12,U,U;D	U,U;A(L)(U),U;AN	O,U,U;E	U<<2,Y,U;D	U,U;A(L)(U),U;AQ$1,U;AA	a1;E	Y,U,U;E$24,U,W;D	W,W;A(L)(W),W;T	W,K;AA	a5;A	Y,72a;C	O,88a;S	a6;a1:C	l,U;S	a5;a2:C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn13558(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a4;a3:A	68a,H;A	H,80(L)
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:Z	U,a2;E$16,H,J;D	J,J;A(L)(J),J;E$4,J,J;D	J,J;A(L)(J),J;X$12,M,M;D	M,M;A	K,(L)(M);D	Q,M;A	J,(L)(M);C	l,H;C$9199618,K;C	Q,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,L;C$28089064,F;S	a3;a6:E$16,U,R;D	R,R;C(L)(R),R;AC	R,O;v	a7;Z	W,a7;E$16,W,R;D	R,R;A(L)(R),R;E$16,K,V;D	V,V;A(L)(V),V;T	R,V;v	a7;A	U,80a;E$20,W,H;E$20,K,K;C	R,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;Z	F,a9;C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	68a,M;A	84a,Q;A	80a,U;A	72a,Y;C	88a,O;a7:E$12,U,U;D	U,U;A(L)(U),U;AQ$1,U;AA	a8;E	Y,U,U;E$24,U,W;D	W,W;A(L)(W),W;T	W,K;v	a6;S	a5;a8:C	l,U;S	a5;a9:C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	68a,M;A	84a,Q;A	80a,U;S	a5

TEXT ·Fn10565(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	aa;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$704,H,G;D	G,G;A(J)(G),G;D	G,G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a9;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a8
C	F,m+0(FP)
A	H,l0+8(FP)
C(AD),K;E$700,H,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a3;T$6,F;Aa	a1;A	F,L;r$31,L,L;C$1,M;AV	L,M,L;C$67,M;AS	M,L;v	a2;a1:C	32(K),G
A	l0+8(FP),H
E$864,H,J;D	J,J;A(G)(J),J;E$160,J,J;D	J,J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(F,AD);C	Ty1(SB),G;AC	G,F;v	a6;C(AD),G;C	K,F;C	l,K;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a5;S	a3;a2:C	K,F;C	l,H;C$2,K;C$9049135,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;Z	M,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	L,G;C$1,F;a5:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a6:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:AT$0;S	aa

TEXT ·Fn1062(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+48(SB),J;A(G)(J),J;T	J,H;AA	a1;D	H,J;A(G)(J),J;E$4,H,L;D	L,L;A(G)(L),L;T	L,K;AF	LO,K,L,K;E	J,K,K;Z	K,a0;E$8,H,H;D	H,H;A(G)(H),H;X$1,K,K;S	a4;a0:C$1,F;S	a2;a1:C$1,F;a2:
A F,r0+16(FP)
g(f)
a3:E$1,H,H;X$1,K,K;a4:D	H,J;j(G)(J),J;T$0,J;AK	EQ,L;N	J,a5;N	K,a3;C	L,F;S	a2;a5:C	L,F;S	a2

TEXT ·Fn10624(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$712,H,G;D	G,G;A(J)(G),L;Z	L,a1;E$108,L,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a8;E	J<<4,M,J;z(J),(J,AD);C	Ty1(SB),M;AC	M,J;v	a7;C	G,32a;C(AD),G;C	L,H;C$1,K;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),J;C	32a,G;A	l,(J)(G)
A	l0+8(FP),H
a1:E$128,H,G;D	G,G;A(J)(G),L;Z	L,a4;C	·_consts+488(SB),M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a6;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a5;C	G,32a;C(AD),K;C	L,H;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
g(f)
a3:C	32(K),J;C	32a,F;C	l,(J)(F);C	K,F
A	l0+8(FP),H
a4:E$136,H,K;D	K,K;E$140,H,H;A	H,(J)(K);A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a5:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn10704(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	aa;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$8,H,G;D	G,G;C	G,32a;A(J)(G),L;E$20,L,M;D	M,M;A(J)(M),M;Z	M,a1;E$28,M,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a9;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a8
A	H,l0+8(FP)
C(AD),K;E$20,L,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),J;C	32a,G;A(J)(G),L
A	l0+8(FP),H
a1:E$16,L,L;D	L,L;A(J)(L),L;Z	L,a4;E$12,H,M;D	M,M;C	·_consts+496(SB),Q;A(J)(Q),Q;z	56(F),(U,Y);j(J)(M),K;AC	Y,Q;AJ	a7;E	Q<<4,U,J;z(J),(J,AD);C	Ty4(SB),H;AC	H,J;v	a6;C(AD),G;C	L,H;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a3;a2:
g(f)
a3:C	32(G),F;C	32a,H;A(F)(H),H;E$16,H,H;D	H,H;A	l,(F)(H);S	a5;a4:C	F,G;a5:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a6:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:S	aa

TEXT ·Fn10864(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$584,H,G;D	G,G;A(J)(G),L;Z	L,a1;C	·_consts+488(SB),M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a8;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a7;C	G,32a;C(AD),K;C	L,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),J;C	32a,G;A	l,(J)(G)
A	l0+8(FP),H
a1:E$588,H,G;D	G,G;A	l,(J)(G);E$592,H,G;D	G,G;A(J)(G),L;Z	L,a4;C	·_consts+488(SB),M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a6;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a5;C	G,32a;C(AD),K;C	L,H;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
g(f)
a3:C	32(K),J;C	32a,F;A	l,(J)(F);C	K,F
A	l0+8(FP),H
a4:E$596,H,H;D	H,H;A	l,(J)(H);A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a5:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn1089(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$8,H,G;D	G,G;A(K)(G),H;Z	H,a4
C	F,m+0(FP)
A	H,60a;C F,8a;A H,16a;P ·gcasmFwdFn15061(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),K;A	60a,G;E$48,G,J;D	J,J;E$64,G,L;D	L,L;C	L,64a;j(K)(L),M;A(K)(J),H;T$1,M;v	a0;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;S	a1;a0:C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),K;a1:A	60a,G;E$52,G,J;D	J,J;C	64a,L;j(K)(L),M;A(K)(J),H;T$1,M;v	a2;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;S	a3;a2:C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),K;a3:C	64a,G;j(K)(G),K;T$1,K;AA	a6;A	60a,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a5;a4:
g(f)
a5:
g(f)
a6:A	60a,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
g(f)

TEXT ·Fn1098(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$48,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$40,L,M;D	M,M;X$8,L,Q;A	Q,(J)(M);X$44,L,M;D	M,M;X$24,L,Q;A	Q,(J)(M);D	G,M;X$16,L,L;A	L,(J)(M);C$8794555,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a9;AQ$1,F;AA	a7;C	32(J),F;A	68a,H;X$8,H,K;D	K,K;X$16,H,G;D	G,G;X$24,H,L;D	L,L;C(F)(G),G;C(F)(L),L;C(F)(K),K;Ay	K,a0;C	l,K;S	a6;a0:C$2147478848,M;X	M,K,M;C$2147483562,Q;Aw	M,Q;AJ	a1;C	l,K;S	a6;a1:X$13,G,M;Aw$12,M;AJ	a2;C	l,K;S	a6;a2:X$32,L,M;Aw$31,M;AJ	a3;C	l,K;S	a6;a3:C$4714,M;Aw	M,K;v	a5;AC$11,G;AJ	a4;C	l,K;S	a6;a4:v	a5;AC$25,L;AJ	a5;C	l,K;S	a6;a5:AC$0,K;C$4801,M;C$4800,Q;AF	LT,M,Q,M;E	K,M,K;AC$3,G;AK	LO,M;C$9,Q;C$65533,U;AF	LO,Q,U,Q;E	G,Q,G;C$153,Q;AM	G,Q,G;E$2,G,G;D	M,M;X	M,K,K;q$1,K,$31,M;C$2748779070,Q;Ah	M,Q,M;Al$37,M,M;C$100,Q;MSUBW	Q,K,M,K;C$1461,Q;AM	K,Q,K;C$146097,Q;Ah	Q,M,M;q$2,K,$30,K;E	L,K,K;E	M>>2,K,K;r$65535,G,G;C$3435973837,L;Ah	G,L,G;E	G>>34,K,K;C$32045,G;X	G,K,K;a6:
A	l1+12(FP),G
E$8,G,L;D	L,L;C$4,M;A	M,(F)(L);D	G,G;C	K,(F)(G);S	a8;a7:A	68a,H;a8:A	H,80(J)
g(f)
a9:
g(f)

TEXT ·Fn10980(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+504(SB),J;A(G)(J),J;Z	J,a0;C	·_consts+512(SB),J;A(G)(J),J;Z	J,a0;C	·_consts+520(SB),L;A(G)(L),L;T$0,J;AZ	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:X$1,J,J;E$4,L,L;a2:D	L,M;A(G)(M),M;D	M,M;A(G)(M),M;E$16,M,Q;D	Q,Q;A(G)(Q),Q;T	Q,K;v	a8;N	K,a3;C	l,F;S	a7;a3:E$20,M,M;C	H,F;C	K,Q;S	a5;a4:X$1,K,K;E$1,M,M;E$1,H,H;a5:D	M,U;j(G)(U),U;D	H,Y;j(G)(Y),Y;T	U,Y;v	a6;T$1,K;v	a4;C	F,H;C	Q,K;C	l,F;S	a7;a6:X	Y,U,H;C	Q,K;C	H,M;C	F,H;C	M,F;a7:Z	F,a9;a8:T$1,J;v	a1;S	a0;a9:C$1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1100(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$48,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$40,L,M;D	M,M;X$8,L,Q;A	Q,(J)(M);X$44,L,M;D	M,M;X$24,L,Q;A	Q,(J)(M);D	G,M;X$16,L,L;A	L,(J)(M);C$8794555,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a8;AQ$1,F;AA	a6;C	32(J),F;A	68a,H;X$8,H,K;D	K,K;X$16,H,G;D	G,G;X$24,H,L;D	L,L;C(F)(G),G;C(F)(L),L;C(F)(K),K;Ay	K,a0;C	l,K;S	a5;a0:C$2147478848,M;X	M,K,M;C$2147483561,Q;Aw	M,Q;AJ	a1;C	l,K;S	a5;a1:X$13,G,M;Aw$12,M;AJ	a2;C	l,K;S	a5;a2:X$32,L,M;Aw$31,M;AJ	a3;C	l,K;S	a5;a3:C$4713,M;Aw	K,M;v	a4;AC$1,G;v	a4;AC$1,L;v	a4;C	l,K;S	a5;a4:AC$0,K;C$4801,M;C$4800,Q;AF	LT,M,Q,M;E	K,M,K;AC$3,G;AK	LO,M;C$9,Q;C$65533,U;AF	LO,Q,U,Q;E	G,Q,G;C$153,Q;AM	Q,G,G;E$2,G,G;D	M,M;X	M,K,K;C$1461,M;Ah	M,K,K;E	K>>2,L,K;r$65535,G,G;C$3435973837,L;Ah	L,G,G;E	G>>34,K,K;C$32083,G;X	G,K,K;a5:
A	l1+12(FP),G
E$8,G,L;D	L,L;C$4,M;A	M,(F)(L);D	G,G;C	K,(F)(G);S	a7;a6:A	68a,H;a7:A	H,80(J)
g(f)
a8:
g(f)

TEXT ·Fn1105(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$48,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$40,L,M;D	M,M;X$8,L,Q;A	Q,(J)(M);X$44,L,M;D	M,M;X$24,L,Q;A	Q,(J)(M);D	G,M;X$16,L,L;A	L,(J)(M);C$8794555,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;AQ$1,F;AA	a4;C	32(J),F;A	68a,H;X$8,H,K;D	K,K;C(F)(K),K;X$16,H,G;D	G,G;X$24,H,L;D	L,L;X$15,K,M;C(F)(G),G;C(F)(L),L;Aw$14,M;AJ	a0;C	l,K;S	a3;a0:X$14,G,M;Aw$13,M;AJ	a1;C	l,K;S	a3;a1:X$31,L,M;Aw$30,M;AJ	a2;C	l,K;S	a3;a2:AV$5,G,M;X	G<<1,M,G;C$1461,M;Ah	K,M,K;E	K>>2,G,K;E	L,K,K;C$2375444,G;E	K,G,K;a3:
A	l1+12(FP),G
E$8,G,L;D	L,L;C$4,M;A	M,(F)(L);D	G,G;C	K,(F)(G);S	a5;a4:A	68a,H;a5:A	H,80(J)
g(f)
a6:
g(f)

TEXT ·Fn11052(SB),$112-8
I
C m+0(FP),F
C	32(F),M;C	·_consts+528(SB),Q;A(M)(Q),Q;E$20,Q,U;D	U,U;A(M)(U),U;Z	U,a0;E$16,Q,Q;D	Q,Q;A(M)(Q),Q;AV$5,U,U;S	a4;a0:C	Q,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	·_consts+528(SB),G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11459(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),F;C	·_consts+528(SB),H;A	l,(F)(H)
g(f)
a3:X$32,U,U;E$32,Q,Q;a4:E$8,Q,Y;D	Y,Y;j(M)(Y),Y;Z	Y,a7;A	Q,100a;A	U,96a;D	Q,Q;A(M)(Q),M;A	80(F),Q;A	Q,92a;X$16,Q,U;A	U,80(F);E$20,M,H;X$4,Q,K;C$28254700,G;C$28254704,J;C$1,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn14097(SB);A 40a,F
C	m+0(FP),M
C	32(M),Q;AQ$1,F;v	a5;C	·_consts+120(SB),U;C$44,Y;A	Y,(Q)(U);S	a6;a5:C	·_consts+536(SB),G;A(Q)(G),K;C	F,H;C	M,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn37760(SB);A 24a,F
C	m+0(FP),F
C	32(F),Q;C	F,M;a6:A	92a,U;A	U,80(M);C	M,F;A	96a,U;C	Q,M;A	100a,Q;a7:T$32,U;v	a3;C	·_consts+528(SB),K;A(M)(K),Q;S	a0

TEXT ·Fn11066(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);C	·_consts+544(SB),G;A(J)(G),G;Z	G,a3;C	·_consts+552(SB),L;A(J)(L),L;Z	L,a3;E$12,G,G;D	G,G;A(J)(G),G;z	56(F),(J,M);AC	M,G;AJ	a5;E	G<<4,J,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a4
C	F,m+0(FP)
C(AD),G;C	H,K;C	L,H;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),K;C	·_consts+552(SB),G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),H;C	·_consts+552(SB),K;A	l,(H)(K);C	·_consts+560(SB),K;A(H)(K),H;Z	H,a3;C F,8a;P ·gcasmFwdFn11491(SB)
C	m+0(FP),H
A	40(H),K;Z	K,a2;a1:
g(f)
a2:C	H,F;a3:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a4:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn11127(SB),$64-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
u(F),AP;Z	G,a0;C$64,H;C F,8a;A H,16a;P ·gcasmFwdFn11413(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;S	a3;a0:C F,8a;P ·gcasmFwdFn11441(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;Z	K,a2;a1:C	l,F
A F,r0+32(FP)
g(f)
a2:C	32(H),H;a3:E$32,F,K;D	K,K;C	l,(H)(K);D	F,G;C	l,(H)(G);E$40,F,J;D	J,J;C	l,(H)(J);E$8,F,L;D	L,L;C	l,(H)(L);E$56,F,M;D	M,M;C	l,(H)(M);E$48,F,M;D	M,M;C	l,(H)(M);E$24,F,M;D	M,M;C	l,(H)(M);E$16,F,M;D	M,M;C	l,(H)(M);E$36,F,M;D	M,M
A	l4+24(FP),Q
A	Q,(H)(M)
A	l3+20(FP),M
A	M,(H)(K)
A	l0+8(FP),K
A	K,(H)(G)
A	l2+16(FP),K
u	K,(H)(J)
A	l1+12(FP),K
A	K,(H)(L)
A F,r0+32(FP)
g(f)

TEXT ·Fn11141(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$4,H,L;D	L,L;A(J)(L),L;D	L,M;A(J)(M),M;E$16,M,Q;D	Q,Q;A(J)(Q),Q;E$4,L,L;D	L,L;A(J)(L),U;T	Q,U;AJ	a1;E	U,G,Y;X	U,Q,O;T	Y,Q;AF	LO,O,G,G;N	G,a0;C	l,F
A F,r0+24(FP)
g(f)
a0:C	J,80a;C	L,72a;A	G,68a;E	M,U,J;E$20,J,J;C	K,H;C	J,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	72a,J;C	80a,L;A(L)(J),M;A	68a,F;E	M,F,M;A	M,(L)(J)
A F,r0+24(FP)
g(f)
a1:E$80,H,H;D	H,H;y(J)(H),K;AN$8,K,K;AG	K,(J)(H);C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn11183(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
C	32(F),K;S	a2;a0:
g(f)
a1:C	32(F),K;a2:A	H,48a;E$24,H,G;D	G,G;A(K)(G),G;A	G,52a;D	H,J;A(K)(J),J;E$4,J,L;D	L,L;A(K)(L),L;AW$6,L,a4;D	J,M;A(K)(M),Q;X$1,Q,U;A	U,(K)(M);T$1,Q;v	a4;AO$7,L,a3;C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	48a,H;S	a4;a3:C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),K;A	48a,H;a4:E$8,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),K;A	48a,G;E$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;A	48a,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;A	52a,H;N	H,a1;S	a0;a5:
g(f)

TEXT ·Fn11219(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),L;C	L,64a;X$32,J,J;A	J,80(F);C	K,H;C	l,K;C$144,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
A	l0+8(FP),K
E$56,K,J;D	J,J;C	64a,L;A(L)(J),H;Z	H,a1;D	H,J;A(L)(J),J;E$8,J,J;D	J,J;A(L)(J),J;N	J,a3;a1:D	K,G;A(L)(G),G;E$28,G,G;D	G,G;A(L)(G),G;N	G,a2
C	m+0(FP),G
C$-1,F;S	a6;a2:
C	m+0(FP),F
z	56(F),(J,L);AC	L,G;AJ	aa;E	G<<4,J,G;z(G),(G,AD);C	Ty1(SB),H;AC	H,G;v	a9;C(AD),G;C	K,H
A	l1+12(FP),K
P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a6;S	a4;a3:
C	m+0(FP),F
z	56(F),(L,M);AC	M,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty5(SB),L;AC	L,J;v	a7;C(AD),J
A	l1+12(FP),G
P(J)
C	m+0(FP),J
A	40(J),L;Z	L,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	J,G;a6:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	G,F;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn11238(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;AU	a0;P Hp16(SB);S	a8;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,76a;C	32(F),J;X$16,L,M;A	M,80(F);X$4,L,L;D	L,L;C	L,80a;A	H,(J)(L);C	G,H;C	l,K;C$144,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB);A	76a,J;X$4,J,K
C	m+0(FP),F
A	l0+8(FP),H
C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11236(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a1;C$-1,F;S	a5;a1:C	32(J),M;D	F,Q;A(M)(Q),Q;E$12,Q,Q;D	Q,Q;A(M)(Q),Q;N	Q,a2;C$-1,F;S	a5;a2:z	56(J),(U,Y);C	80a,O;A(M)(O),K;AC	Y,Q;AJ	a7;E	Q<<4,U,M;z(M),(M,AD);C	Ty6(SB),H;AC	H,M;v	a6;C(AD),M;C	F,H
A	l1+12(FP),G
A	l3+20(FP),L
C	J,F
A	l2+16(FP),J
P(M)
C	m+0(FP),M
A	40(M),Q;Z	Q,a4;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	M,J;a5:A	76a,H;A	H,80(J)
A F,r0+24(FP)
g(f)
a6:C	M,F;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn11251(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,76a;X$16,K,K;A	K,84a;A	K,80(F);C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;C	·_consts+568(SB),J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a4;E	G<<4,J,J;z(J),(J,AD);C	Ty5(SB),H;AC	H,J;v	a3;C(AD),J
A	l0+8(FP),H
C$1,G;C	F,L;C	K,F;C	L,K;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a0;A	F,80a;C	32(J),L;A	76a,M;X$8,M,M;D	M,M;C$13,Q;A	Q,(L)(M);A	84a,G;D	G,M
A	l1+12(FP),Q
A	Q,(L)(M);C$28087912,H;C	F,K;C	J,F;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13286(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;Z	J,a1;a0:
g(f)
a1:C	32(F),K;A	80a,H;E$4,H,G;D	G,G;j(K)(G),G;AW$6,G,a2;D	H,G;A(K)(G),J;X$1,J,L;A	L,(K)(G);T$1,J;v	a2;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
a2:A	76a,H;A	H,80(F)
g(f)
a3:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);AT$0

TEXT ·Fn11381(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;E$8,K,L;D	L,L;A(G)(J),J;A	J,56a;C(G)(L),M;Ay	M,a0
A	H,l0+8(FP)
C	L,64a;E$16,K,J;D	J,J;A(G)(J),G;E$20,K,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13773(SB);C 24a,F
C	m+0(FP),G
C	32(G),J;C	64a,L;C	F,(J)(L);C	G,F
A	l0+8(FP),H
C	J,G;a0:E$116,H,J;D	J,J;A(G)(J),L;A	L,60a;E$1,L,L;A	L,(G)(J);E$124,H,J;D	J,J;C	J,64a;A(G)(J),H;AV$4,L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11463(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a1
g(f)
a1:C	32(G),H;C	64a,K;A	F,(H)(K);A	60a,G;E	G<<4,F,F;A	56a,J;r$64,J,J;E$8,F,L;D	L,L;D	F,F;T$0,J;C$6,J;C$262,M;AF	NE,J,M,J;A	J,(H)(L)
A	l1+12(FP),J
A	J,(H)(F);A(H)(K),F;E	G<<4,F,F;E$12,F,F;D	F,F;A	l,(H)(F)
g(f)

TEXT ·Fn11432(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$176,H,J;D	J,J;A(G)(J),J;N	J,a3;a0:C$9034478,H;C F,8a;A H,16a;P ·gcasmFwdFn11412(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;P Hp16(SB);S	a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:S	a2;a3:D	J,L;A(G)(L),L;T	L,K;AA	a4;E$8,J,J;D	J,J;A(G)(J),J;N	J,a3;S	a0;a4:E$4,J,K;D	K,K;A(G)(K),K;Z	K,a5;C	·_consts+576(SB),J;A(G)(J),J;X$1,J,J;AS	K,J;AA	a6;a5:C$9034478,H;C F,8a;A H,16a;P ·gcasmFwdFn11412(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;P Hp16(SB);S	a9;a6:E$140,H,J;D	J,J;A(G)(J),G;T	K,G;AJ	a7;C$9034478,H;C F,8a;A H,16a;P ·gcasmFwdFn11412(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;P Hp16(SB);S	a8;a7:C	K,F
A F,r0+16(FP)
g(f)
a8:S	a8;a9:S	a9

TEXT ·Fn11712(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,M;A	M,80(F);E$16,G,Q;D	Q,Q;A(J)(Q),Q;AO$1,Q,a0;C$9200854,H;S	a4;a0:AO$0,Q,a1;C$9204558,H;S	a4;a1:AO$28,Q,a2;C$9202675,H;S	a4;a2:AW$6,Q,a3;C	l,H;S	a5;a3:C$9201059,H;a4:
C	F,m+0(FP)
E$4,G,L;D	L,L;A(J)(L),L;D	M,Q;A	L,(J)(Q);C	H,K;C	M,G;C	l,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13852(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;A	68a,L;C	F,H;C	J,F;a5:A	L,80(F);C	H,F
A F,r0+24(FP)
g(f)
a6:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn11771(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),J;N	J,a5;C	·_consts+584(SB),J;j(G)(J),J;Z	J,a0
A	K,l1+12(FP)
C$28089648,H;C F,8a;A H,16a;P ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;N	G,a6;C	32(K),G
A	l1+12(FP),K
a0:C	·_consts+592(SB),F;A(G)(F),F;N	F,a1;C	·_consts+584(SB),F;A	l,(G)(F);S	a4;a1:T$0,F;AZ	a2;C	l,F;S	a3;a2:z	·_consts+600(SB),(H,J);A(G)(H),H;A(G)(J),J;X$1,F,F;AL	J,H,F,F;a3:D	F,H;C(G)(H),H;E$8,F,F;D	F,F;A(G)(F),F;C	·_consts+584(SB),J;A	F,(G)(J);C	·_consts+616(SB),F;C	H,(G)(F);C	·_consts+592(SB),F;A(G)(F),H;X$1,H,H;A	H,(G)(F);a4:E$8,K,F;D	F,F;C$3,H;A	H,(G)(F)
g(f)
a5:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn11780(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$28,H,Q;D	Q,Q;A(M)(Q),Q;T$1,Q;v	a1;E$56,H,Q;D	Q,Q;j(M)(Q),Q;E$48,H,U;T$9,Q;AA	a0;C$9,H;C$1,K;C$14,G;S	a2;a0:D	U,F;A(M)(F),F;E$8,F,F;D	F,F;C(M)(F),F;E$8,K,H;D	H,H;C$4,G;A	G,(M)(H);D	K,H;C	F,(M)(H)
g(f)
a1:C$1,H;C	H,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C$1,H;C	l,K;C	l,G;C	l,U;a2:C	G,J;C	U,L;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3
g(f)
a3:
g(f)

TEXT ·Fn11938(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;X$32,L,M;A	M,80(F);C	·_consts+568(SB),Q;A(J)(Q),J;z	56(F),(Q,U);AC	U,J;AJ	a5;E	J<<4,Q,J;z(J),(J,AD);C	Ty5(SB),Q;AC	Q,J;v	a4
C	F,m+0(FP)
A	G,l2+16(FP)
A	L,64a;A	M,68a;C(AD),J;C	l,G;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a0;C	32(J),L;A	68a,M;D	M,Q;A	F,(L)(Q);A	64a,Q;X$20,Q,U;D	U,U
A	l2+16(FP),Y
AV$8,Y,Y;AN$4,Y,Y;A	Y,(L)(U);E$4,F,U;D	U,U;A(L)(U),U;r$64,U,U;X$24,Q,Y;D	Y,Y;T$0,U;C$6,U;C$262,O;AF	NE,U,O,U;A	U,(L)(Y);C	·_consts+568(SB),U;A(L)(U),L;z	56(J),(U,Y);AC	Y,L;AJ	a3;E	L<<4,U,L;z(L),(F,AD);C	Ty5(SB),H;AC	H,F;v	a2;C(AD),L;C	J,F;C$9313275,H;C$3,K;C	l,G;P(L)
C	m+0(FP),J
A	40(J),L;N	L,a0;C	32(J),K;A	64a,G;X$16,G,G;D	G,G;A	F,(K)(G);C	J,F;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn11933(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:C	l,F
A F,r0+24(FP)
g(f)
a1:A	64a,H;A	H,80(K)
A F,r0+24(FP)
g(f)
a2:C	Ty2(SB),K;P	Tsig(SB);a3:P	Tbnd(SB);a4:C	J,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);AT$0

TEXT ·Fn11958(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$19,H,L;D	L,L;j(J)(L),L;AO$0,L,a0;E$216,H,L;D	L,L;A(J)(L),L;N	L,a1;a0:E$160,H,L;S	a3;a1:C	·_consts+80(SB),M;A(J)(M),M;E	L,M,L;D	L,L;A(J)(L),L;Z	L,a2;E$4,L,L;D	L,L;A(J)(L),L;N	L,a3;a2:C F,8a;A H,16a;P ·gcasmFwdFn11541(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a6;C	32(K),J
A	l1+12(FP),K
C	F,L
C	m+0(FP),F
a3:E$8,K,M;D	M,M;C(J)(M),Q;Ay	Q,a4;C	M,96a;A	L,84a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),J;C	96a,K;C(J)(K),Q
A	l1+12(FP),K
A	84a,L;a4:E$16,L,M;D	M,M;A(J)(M),M;E$12,L,L;D	L,L;A(J)(L),L;AN	Q,L,L;E	L<<2,M,L;D	L,L;A(J)(L),L;AQ$1,L;AA	a5;E	M,L,L;E$24,L,U;D	U,U;A(J)(U),U;T	U,K;AA	a9;A	M,72a;C	Q,88a;S	aa;a5:C	l,H;S	a7;a6:C	l,F
A F,r0+16(FP)
g(f)
a7:D	H,G;A(J)(G),H;E$8,H,G;D	G,G;j(J)(G),G;T$11,G;v	a8;A	H,76a;E$24,H,G;D	G,G;A(J)(G),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn12019(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;C	32(G),J;A	76a,H;a8:D	H,H;A(J)(H),F
A F,r0+16(FP)
g(f)
a9:C	L,H;S	a7;aa:E$16,L,Y;D	Y,Y;C(J)(Y),Y;AC	Y,Q;v	ab;Z	U,ab;E$16,U,Y;D	Y,Y;A(J)(Y),G;E$16,K,Y;D	Y,Y;A(J)(Y),Y;T	G,Y;v	ab;A	L,80a;E$20,U,H;E$20,K,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;Z	F,ad;C	J,F
A	l1+12(FP),K
A	72a,M;C	88a,Q;C	L,J;A	80a,L;ab:E$12,L,L;D	L,L;A(J)(L),L;AQ$1,L;AA	ac;E	M,L,L;E$24,L,U;D	U,U;A(J)(U),U;T	U,K;v	aa;S	a9;ac:C	l,H;S	a7;ad:C	J,F;C	L,J;A	80a,L;S	a9

TEXT ·Fn11992(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	J,64a;X$16,J,J;A	J,68a;A	J,80(F);C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11971(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1
A	l0+8(FP),H
Z	H,a2;C	32(J),L;C	·_consts+624(SB),M;A(L)(M),M;T	M,H;AA	a3;E$16,M,Q;D	Q,Q;j(L)(Q),Q;AO$0,Q,a5;E$312,H,Q;D	Q,Q;A(L)(Q),Q;Z	Q,a0;E$328,H,U;D	U,U;A(L)(U),U;X$1,Q,Q;S	a8;a0:C	l,U;S	a6;a1:
g(f)
a2:A	64a,F;A	F,80(J)
g(f)
a3:A	64a,Q;X$8,Q,Q;D	Q,Q;C$4,U;A	U,(L)(Q);A	68a,Q;D	Q,U
A	l2+16(FP),Y
C	Y,(L)(U);C	·_consts+632(SB),U;A(L)(U),U;E$116,U,U;D	U,U;A(L)(U),G;C	M,H;C	F,K;C	J,F;C	Q,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn11630(SB)
C	m+0(FP),L
A	40(L),M;N	M,a1;C	L,J;S	a2;a4:C	Q,H;a5:E$8,H,Q;D	Q,Q;A(L)(Q),Q;T	M,Q;AK	EQ,U;AA	a6;N	Q,a4;a6:Z	U,a2;S	a3;a7:E$4,U,U;X$1,Q,Q;a8:D	U,Y;A(L)(Y),Y;T	M,Y;AK	EQ,Y;AA	a9;N	Q,a7;C	Y,U;S	a6;a9:C	Y,U;S	a6

TEXT ·Fn11998(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$8,H,G;D	G,G;j(K)(G),G;T$12,G;v	a0;D	H,G;A(K)(G),H;a0:E$9,H,G;D	G,G;j(K)(G),G;Z	G,a2
C	F,m+0(FP)
D	H,G;A(K)(G),H;D	H,G;A(K)(G),J;X$1,J,L;A	L,(K)(G);T$1,J;AA	a3;E$4,H,G;D	G,G;A(K)(G),G;T$26,G;v	a1;E$17,H,G;D	G,G;j(K)(G),G;AO$1,G,a2;E$8,H,J;D	J,J;A(K)(J),H;E$4,H,J;D	J,J;A(K)(J),G;a1:C$-1008,K;AS	K,G;v	a2;C F,8a;A H,16a;P ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),K;N	K,a4;a2:
g(f)
a3:C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn12020(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;A	80(F),Q;X$48,Q,U;A	U,80(F);D	U,Y;C$48,O;A	O,(M)(Y);Z	H,a0;D	H,Y;A(M)(Y),Y;S	a1;a0:C	l,Y;a1:
C	F,m+0(FP)
A	Q,68a;X$16,Q,O;D	O,O;A	Y,(M)(O);X$12,Q,Y;D	Y,Y;A	J,(M)(Y);X$24,Q,J;D	J,J;A	G,(M)(J);X$4,Q,G;D	G,G;A	l,(M)(G);X$20,Q,G;D	G,G;A	L,(M)(G);X$8,Q,G;D	G,G;A	l,(M)(G);E$8,K,G;D	G,G;A(M)(G),G;X$32,Q,J;D	J,J;A	G,(M)(J);D	K,G;C(M)(G),G;X$40,Q,J;D	J,J;C	G,(M)(J);C	U,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn12021(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;C	l,F
A F,r0+32(FP)
g(f)
a2:A	68a,H;A	H,80(G)
A F,r0+32(FP)
g(f)

TEXT ·Fn12036(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,72a;X$32,L,M;A	M,76a;A	M,80(F);X$4,L,M;D	M,M;A	G,(J)(M);X$8,L,M;D	M,M;C	M,80a;A	l,(J)(M);X$8,L,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,L;A(J)(L),M
A	l0+8(FP),H
AO$9,H,a0;A	72a,L;X$16,L,Q;D	Q,Q;A	M,(J)(Q);X$16,L,G;C	l,H;C$8635152,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),K;C	80a,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;A	72a,F;A	F,80(K)
g(f)
a0:A	76a,G;D	G,L;A	M,(J)(L);C$1,H;C$8635152,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13872(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;P Hp16(SB);S	a2;a1:
g(f)
a2:S	a2

TEXT ·Fn12072(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),G;E$4,H,J;D	J,J;C	J,96a;j(G)(J),L;AW$6,L,a0;D	H,L;A(G)(L),M;E$1,M,M;A	M,(G)(L);a0:
C	F,m+0(FP)
C	K,l1+16(FP)
C	K,H;STP(F,H),8a;P ·gcasmFwdFn12073(SB)
C	m+0(FP),F
A	40(F),K;N	K,a7;C	32(F),J;C	96a,L;j(J)(L),L;AO$6,L,a1
A	l0+8(FP),H
S	a2;a1:
A	l0+8(FP),H
D	H,L;A(J)(L),M;X$1,M,Q;A	Q,(J)(L);T$1,M;AA	a6;T$2,M;v	a4;a2:C	·_consts+312(SB),L;A(J)(L),J;Z	J,a3;C	l,F;S	a5;a3:
C	l1+16(FP),K
C$28089048,G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn13300(SB);A 40a,F
C	m+0(FP),J
A	40(J),J;N	J,a7;S	a5;a4:C	l,F;a5:
A F,r0+24(FP)
g(f)
a6:C F,8a;A H,16a;P ·gcasmFwdFn13315(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a8;a7:C	l,F
A F,r0+24(FP)
g(f)
a8:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn12147(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;A(L)(M),M;E$4,K,Q;D	Q,Q;A(L)(Q),G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;E	H,M,J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12146(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;AV	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12148(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;E$4,K,Q;D	Q,Q;A(L)(Q),Q;E	H,Q,G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;A(L)(M),J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12146(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;AV	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12149(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;A(L)(M),M;E$4,K,Q;D	Q,Q;A(L)(Q),Q;E	H,Q,G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;E	H,M,J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12146(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;AV	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12152(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;A(L)(M),M;E$4,K,Q;D	Q,Q;A(L)(Q),G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;E	H,M,J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12151(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;ASR	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12153(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;E$4,K,Q;D	Q,Q;A(L)(Q),Q;E	H,Q,G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;A(L)(M),J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12151(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;ASR	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12154(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$8,K,M;D	M,M;A(L)(M),M;E$4,K,Q;D	Q,Q;A(L)(Q),Q;E	H,Q,G;E$8,G,Q;D	Q,Q;A(L)(Q),Q;E	H,M,J;T$4,Q;v	a0;E$8,J,M;D	M,M;A(L)(M),M;T$4,M;v	a0;D	J,M;C(L)(M),M;AC$63,M;Af	a2;a0:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12151(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a1
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:D	G,G;C(L)(G),G;E$12,K,J;D	J,J;A(L)(J),J;E	H,J,H;E$8,H,J;D	J,J;C$4,Q;A	Q,(L)(J);D	H,H;ASR	M,G,G;C	G,(L)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12185(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	H,L;C	L,64a;A	K,(J)(L);E$8,G,M;D	M,M;j(J)(M),M;N	M,a0;C F,8a;A H,16a;P ·gcasmFwdFn12084(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),J
A	l0+8(FP),H
A	l1+12(FP),K
C$28089048,G;a0:E$12,K,L;D	L,L;A(J)(L),J;E	H,J,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13671(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),K
A	l1+12(FP),G
E$25,G,J;D	J,J;j(K)(J),J;AS$6,J;AA	a1;E$4,G,G;D	G,G;A(K)(G),G
A	l0+8(FP),J
E	J,G,G;E$9,G,J;D	J,J;j(K)(J),J;Z	J,a1;D	G,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a1;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;a1:C	64a,H;A(K)(H),H;E$28,H,F
A F,r0+24(FP)
g(f)
a2:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn12386(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;D	H,Q;C	Q,80a;A	K,(M)(Q);E$8,K,U;D	U,U;E$32,K,Y;D	Y,Y;C	Y,72a;A(M)(Y),O;E	H,O,O;E$8,O,W;D	W,W;j(M)(W),W;A(M)(U),U;T$12,W;v	a0;D	O,W;A(M)(W),O;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
E$16,H,M;C	O,G;C	K,J;C	H,L;C	M,H;C	U,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn12387(SB)
C	m+0(FP),F
A	40(F),M;N	M,a1;C	32(F),K;C	72a,G;A(K)(G),G
A	l0+8(FP),J
E	J,G,G;E$9,G,J;D	J,J;j(K)(J),J;Z	J,a3;D	G,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a3;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(K),K;a3:C	80a,H;A(K)(H),H;E$56,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12534(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,J;C	J,80a;A	K,(G)(J);E$4,K,L;D	L,L;A(G)(L),L;E$9,L,M;D	M,M;C	M,72a;j(G)(M),Q;Z	Q,a0;D	L,Q;A(G)(Q),Q;D	Q,Q;A(G)(Q),U;E$1,U,U;A	U,(G)(Q);a0:
C	F,m+0(FP)
A	L,68a;E$12,K,J;D	J,J;A(G)(J),J;E	J,H,J;D	J,J;A(G)(J),H;C	L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a4;Z	F,a1;C	32(G),H;S	a6;a1:C	G,F;C F,8a;P ·gcasmFwdFn12079(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;C	32(F),K;C	72a,G;j(K)(G),G;N	G,a2;C	K,H;S	a6;a2:A	68a,G;D	G,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;AA	a3;C	K,H;S	a6;a3:A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	32(K),H;a6:C	80a,K;A(H)(K),H;E$28,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12666(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$4,H,Q;D	Q,Q;A(M)(Q),Q;E$24,Q,Q;D	Q,Q;A(M)(Q),Q;AO$31,Q,a0;C F,8a;d(H,K),16a;P ·gcasmFwdFn12665(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a1
A F,r0+16(FP)
g(f)
a0:
A	H,l0+8(FP)
D	H,Q;C	Q,80a;A	K,(M)(Q);E$4,K,Q;D	Q,Q;A(M)(Q),Q;E$8,K,U;D	U,U;C	U,72a;A(M)(U),M;E	H,M,M;C$2,G;C	K,J;C	H,L;C	Q,H;C	M,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn12572(SB)
C	m+0(FP),F
A	40(F),M;N	M,a1;C	32(F),K;C	72a,G;A(K)(G),G
A	l0+8(FP),J
E	J,G,G;E$9,G,J;D	J,J;j(K)(J),J;Z	J,a3;D	G,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a3;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(K),K;a3:C	80a,H;A(K)(H),H;E$28,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12879(SB),$144-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,L;A	K,(J)(L);E$4,K,M;D	M,M;E$26,K,Q;D	Q,Q;j(J)(Q),Q;A(J)(M),M;T$1,Q;v	a0;E$8,K,Q;D	Q,Q;A(J)(Q),Q;D	Q,Q;A(J)(Q),Q;S	a1;a0:C	l,Q;a1:
C	F,m+0(FP)
C	L,128a;C	·_consts+640(SB),U;A(J)(U),U;E$16,M,Y;D	Y,Y;A(J)(Y),Y;E$16,U,O;D	O,O;A(J)(O),O;E$12,U,U;D	U,U;A(J)(U),U;E$8,Y,W;D	W,W;C(J)(W),W;AN	U,W,U;E	U<<2,O,U;D	U,U;A(J)(U),U;AQ$1,U;v	a2;C	l,U;S	a7;a2:E	O,U,U;E$24,U,R;D	R,R;A(J)(R),R;T	Y,R;AA	a7;A	M,80a;A	Y,92a;A	O,76a;C	W,112a;A	Q,68a;a3:E$16,U,V;D	V,V;C(J)(V),V;AC	W,V;v	a4;Z	R,a4;E$16,R,V;D	V,V;A(J)(V),G;E$16,Y,V;D	V,V;A(J)(V),V;T	G,V;v	a4;A	U,88a;E$20,R,H;E$20,Y,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;Z	F,a6;C	J,F;A	80a,M;A	68a,Q;A	88a,U;A	92a,Y;A	76a,O;C	112a,W;C	L,J;C	128a,L;a4:E$12,U,U;D	U,U;A(J)(U),U;AQ$1,U;AA	a5;E	O,U,U;E$24,U,R;D	R,R;A(J)(R),R;T	Y,R;v	a3;S	a7;a5:C	l,U;S	a7;a6:C	J,F;A	80a,M;A	68a,Q;C	L,J;A	88a,U;C	128a,L;a7:N	U,aa;C	·_consts+640(SB),Q;D	M,M;A(J)(M),H;A	H,96a;E$8,H,M;D	M,M;A(J)(Q),Q;C(J)(M),U;Ay	U,a8;A	Q,100a;C	M,120a;C F,8a;A H,16a;P ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),J;C	120a,K;C(J)(K),U;A	96a,H;C	128a,L;A	100a,Q;a8:E$16,Q,M;D	M,M;A(J)(M),M;E$12,Q,Q;D	Q,Q;A(J)(Q),Q;AN	Q,U,Q;E	Q<<2,M,Q;D	Q,Q;A(J)(Q),Q;AQ$1,Q;AA	a9;E	M,Q,Q;E$24,Q,Y;D	Y,Y;A(J)(Y),Y;T	H,Y;AA	ae;A	M,72a;C	U,104a;S	af;a9:C	l,H;S	ad;aa:C	U,H;C	M,K;C	Q,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11831(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,ac;C	32(J),H;ab:C	128a,K;A(H)(K),H;E$28,H,F
A F,r0+16(FP)
g(f)
ac:C	l,F
A F,r0+16(FP)
g(f)
ad:D	H,G;A(J)(G),K;C$64,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn11518(SB)
C	m+0(FP),G
A	40(G),J;N	J,ac;C	32(G),H;S	ab;ae:C	Q,H;S	ad;af:E$16,Q,O;D	O,O;C(J)(O),O;AC	O,U;v	ag;Z	Y,ag;E$16,Y,O;D	O,O;A(J)(O),G;E$16,H,O;D	O,O;A(J)(O),O;T	G,O;v	ag;A	Q,84a;E$20,Y,J;E$20,H,K;C	J,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;Z	F,ai;C	J,F;A	96a,H;A	72a,M;A	84a,Q;C	104a,U;C	L,J;C	128a,L;ag:E$12,Q,Q;D	Q,Q;A(J)(Q),Q;AQ$1,Q;AA	ah;E	M,Q,Q;E$24,Q,Y;D	Y,Y;A(J)(Y),Y;T	H,Y;v	af;S	ae;ah:C	l,H;S	ad;ai:C	J,F;C	L,J;A	84a,Q;C	128a,L;S	ae

TEXT ·Fn12937(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,J;A	K,(G)(J);E$4,K,J;D	J,J;A(G)(J),J;D	J,L;A(G)(L),L;E$4,J,M;D	M,M;A(G)(M),M;E$8,H,Q;D	Q,Q;A(G)(Q),Q;E$8,J,J;D	J,J;A(G)(J),J;E$96,Q,U;D	U,U;A	J,(G)(U);E$92,Q,U;D	U,U;A	M,(G)(U);E$88,Q,M;D	M,M;A	L,(G)(M);AS$65280,J;AA	a0;D	L,J;A(G)(J),L;E$1,L,L;A	L,(G)(J);a0:
C	F,m+0(FP)
E$32,H,J;D	J,J;A(G)(J),J;C	·_consts+232(SB),L;A	J,(G)(L);C	Q,H;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13221(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a1;C	l,F
A F,r0+16(FP)
g(f)
a1:C$1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12942(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,64a;E$12,K,J;D	J,J;A(G)(J),J;E	J,H,J;A	J,60a;D	J,J;A	l,(G)(J);E$12,H,J;D	J,J;A(G)(J),J;E$68,J,J;D	J,J;A(G)(J),G;X	G,K,F;C$28,H;Z H,gcasmdivs104;AQ$1,H;AA gcasmdivs104;BB H,F,F;B gcasmdivd104;gcasmdivs104:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd104:A	60a,K;E$12,K,K;D	K,K;C	64a,G;A	F,(G)(K);C	·_consts+648(SB),K;A(G)(K),J;X$1,J,L;A	L,(G)(K)
A	l1+12(FP),K
E$4,K,K;D	K,K;A(G)(K),K;T$1,J;v	a0;A	K,56a;C	·_consts+648(SB),K;C$65536,J;A	J,(G)(K)
C	m+0(FP),H
z	120(H),(K,F);C	712(K),K;P(K)
C	m+0(FP),F
C	32(F),G;A	56a,K;a0:C	·_consts+656(SB),J;j(G)(J),G;T$1,G;v	a1
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;d(H,K),16a;P ·gcasmFwdFn12112(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;C	F,K;a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn12982(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$24,H,L;D	L,L;j(J)(L),L;T$8,L;AA	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
D	H,L;C	L,64a;A	K,(J)(L);C	l,H;C$8448552,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a1;C	32(J),H
A	l1+12(FP),K
E$27,K,G;D	G,G;j(H)(G),G;AS$6,G;AA	a0;E$12,K,K;D	K,K;A(H)(K),K
A	l0+8(FP),G
E	G,K,K;E$8,K,K;D	K,K;A	l,(H)(K);a0:C	64a,K;A(H)(K),F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:E$16,H,G;D	G,G;A(J)(G),G;E$12,K,L;D	L,L;A(J)(L),L;E	H,L,H;E$8,H,L;D	L,L;C$776,M;A	M,(J)(L);D	H,H;A	G,(J)(H);D	G,H;A(J)(H),G;E$1,G,G;A	G,(J)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13048(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,J;A(G)(J),J;E$24,J,L;D	L,L;D(G)(L),L;E$12,K,M;D	M,M;A(G)(M),M;E	H,M,M;E$8,M,Q;D	Q,Q;C$4,U;A	U,(G)(Q);D	M,M;C	L,(G)(M);E$4,J,L;D	L,L;j(G)(L),L;AW$6,L,a0;D	J,L;A(G)(L),M;X$1,M,Q;A	Q,(G)(L);T$1,M;v	a0
C	F,m+0(FP)
A	K,l1+12(FP)
D	H,L;C	L,48a;A	K,(G)(L);C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn13315(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),H;C	·_consts+312(SB),K;A(H)(K),K;N	K,a1
A	l1+12(FP),K
a0:E$28,K,F
A F,r0+16(FP)
g(f)
a1:C	48a,K;A(H)(K),F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13115(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,J;AB(G)(J),F0;E$8,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,J;AB(G)(J),F1;Ac	F1,F0;BPL	a3
C	F,m+0(FP)
C	·_consts+648(SB),J;A(G)(J),L;X$1,L,M;A	M,(G)(J);E$36,K,J;D	J,J;A(G)(J),K;T$1,L;v	a0
A	H,l0+8(FP)
A	K,68a;C	·_consts+648(SB),K;C$65536,J;A	J,(G)(K);z	120(F),(K,G);C	712(K),K;C	F,H;C	G,F;P(K)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	68a,K;a0:C	·_consts+656(SB),J;j(G)(J),G;T$1,G;v	a1;C F,8a;d(H,K),16a;P ·gcasmFwdFn12112(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;C	F,K;a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)
a3:E$56,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13133(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,J;AB(G)(J),F0;E$8,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,J;AB(G)(J),F1;Ac	F1,F0;Aa	a3
C	F,m+0(FP)
C	·_consts+648(SB),J;A(G)(J),L;X$1,L,M;A	M,(G)(J);E$36,K,J;D	J,J;A(G)(J),K;T$1,L;v	a0
A	H,l0+8(FP)
A	K,68a;C	·_consts+648(SB),K;C$65536,J;A	J,(G)(K);z	120(F),(K,G);C	712(K),K;C	F,H;C	G,F;P(K)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	68a,K;a0:C	·_consts+656(SB),J;j(G)(J),G;T$1,G;v	a1;C F,8a;d(H,K),16a;P ·gcasmFwdFn12112(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;C	F,K;a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)
a3:E$56,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13137(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,L;C(G)(L),M;E$1,M,Q;AC	Q,M;Ag	a0;E$8,J,J;D	J,J;C$5,M;A	M,(G)(J);C$4890909195324358656,Q;S	a1;a0:E$8,J,J;D	J,J;A(G)(J),J;C	J,M;a1:C	Q,(G)(L);E$12,K,J;D	J,J;A(G)(J),J;E	H,J,H;E$8,H,J;D	J,J;A	M,(G)(J);Al$32,Q,J;E$4,H,L;D	L,L;A	J,(G)(L);D	H,H;A	Q,(G)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13141(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,K,J;D	J,J;A(G)(J),J;E	H,J,J;D	J,L;C(G)(L),M;X$1,M,Q;AC	Q,M;AZ	a0;E$8,J,J;D	J,J;C$5,M;A	M,(G)(J);C$-4332462841530417152,Q;S	a1;a0:E$8,J,J;D	J,J;A(G)(J),J;C	J,M;a1:C	Q,(G)(L);E$12,K,J;D	J,J;A(G)(J),J;E	H,J,H;E$8,H,J;D	J,J;A	M,(G)(J);Al$32,Q,J;E$4,H,L;D	L,L;A	J,(G)(L);D	H,H;A	Q,(G)(H);E$28,K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13210(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;C	·_consts+664(SB),G;A(F)(G),G;E	K<<2,G,K;D	K,J;A(F)(J),J;r$-4,J,J;T	J,H;v	a2;a0:C	·_consts+680(SB),H;A(F)(H),J;X	G,K,G;BD$2,G,$30,G;A	G,(F)(H);C	·_consts+688(SB),H;A(F)(H),G;X$1,G,G;A	G,(F)(H);D	K,H;AV$2,J,K;AN$1,K,K;A	K,(F)(H)
g(f)
a1:C	J,K;a2:E$2097152,K,J;C	·_consts+672(SB),L;E	L,K,K;D	K,K;A(F)(K),K;r$-4,K,K;T	K,H;v	a1;C	J,K;S	a0

TEXT ·Fn13264(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$28,H,G;D	G,G;E$4,H,J;D	J,J;j(K)(J),J;A(K)(G),K;AW$7,J,a1;T$8,K;v	a0;C$136,H;C F,8a;A H,16a;P ·gcasmFwdFn11474(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),H;S	a2;a0:AV$4,K,K;AN$8,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11474(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),H;S	a2;a1:AV$4,K,K;AN$8,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11413(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),H;a2:N	F,a3;C$-1,F
A F,r0+16(FP)
g(f)
a3:
A	l0+8(FP),K
E$8,K,G;D	G,G;C$20,J;u	J,(H)(G);E$12,K,G;D	G,G;A(H)(G),G;X	G<<2,F,G;E$16,K,K;D	K,K;A	G,(H)(K);X$8,G,K;D	K,K;C$-1,G;C	G,(H)(K);C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13371(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),J;A	J,72a;X$32,J,L;A	L,76a;A	L,80(F);E$24,K,L;D	L,L;C	L,80a;A(G)(L),L;E$28,K,M;D	M,M;C(G)(M),M;X$8,J,Q;D	Q,Q;C	M,(G)(Q);X$8,J,H;C	L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11832(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a0;C	32(G),J
A	l0+8(FP),L
E$24,L,L;D	L,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),L;C	80a,M;A(J)(M),M;E$4,M,M;D	M,M;A(J)(M),M;A	72a,Q;X$16,Q,U;D	U,U;A	F,(J)(U);X$20,Q,U;D	U,U
A	l2+16(FP),Y
A	Y,(J)(U);X$24,Q,U;D	U,U;A	M,(J)(U);X$28,Q,M;D	M,M;A	Y,(J)(M);A	76a,M;D	M,Q;A	L,(J)(Q);C	G,F;C$64,H;C$9203886,K;C	M,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13872(SB)
C	m+0(FP),J
A	40(J),J;N	J,a0;P Hp16(SB);S	a1;a0:
g(f)
a1:S	a1

TEXT ·Fn13516(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$12,H,J;D	J,J;C	J,72a;A(G)(J),L;E$20,H,M;D	M,M;j(G)(M),G;E$11,L,L;Z	G,a0;C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn11413(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),J;S	a3;a0:C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),J;a3:D	F,L;A	l,(J)(L)
A	l0+8(FP),L
E$4,L,M;D	M,M;A(J)(M),Q;E$4,F,U;D	U,U;A	Q,(J)(U);T$0,Q;AF	NE,Q,L,Q;D	Q,Q;A	F,(J)(Q);A	F,(J)(M);C	72a,M;A(J)(M),G;Z	G,a4;C	J,80a;E$8,F,H;C	K,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	80a,J
A	l0+8(FP),L
a4:E$8,L,F;D	F,F;A(J)(F),H;E$1,H,H;A	H,(J)(F)
g(f)

TEXT ·Fn1353(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	ab;a0:X$32,G,G;C	32(F),J;A	G,80(F);N	H,a1;C	l,G;S	a3;a1:D	H,G;A(J)(G),G;N	G,a2;C	l,G;S	a3;a2:D	G,G;A(J)(G),G;a3:
C	F,m+0(FP)
Z	G,a6;E$8,K,L;D	L,L;j(J)(L),L;T$1,L;v	a4;C$28094516,K;a4:D	K,L;E$72,G,G;D	G,G;C	G,80a;A(J)(L),L;A(J)(G),H;Z	H,a5;C	·_consts+56(SB),M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	aa;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a9;A	L,76a;C(AD),K;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a8;A	76a,L;a5:E$20,L,H;C F,8a;A H,16a;P ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a8;C	32(K),H;C	80a,G;A	F,(H)(G);C	l,F;S	a7;a6:C$11,H;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),J;N	J,a8;C	G,K;C$-1,F;a7:A	80(K),H;E$32,H,H;A	H,80(K)
A F,r0+16(FP)
g(f)
a8:C	l,F
A F,r0+16(FP)
g(f)
a9:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn13559(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+232(SB),J;A(G)(J),J;N	J,a0;C$1,F;S	a7;a0:E$12,J,L;D	L,L;A(G)(L),L;N	L,a1;C$1,F;S	a7;a1:E$52,L,L;D	L,L;A(G)(L),L;N	L,a2;C$1,F;S	a7;a2:E$32,H,M;D	M,M;A(G)(M),M;E$32,L,L;D	L,L;A(G)(L),L;T	M,L;AA	a3;C$1,F;S	a7;a3:E$16,J,J;D	J,J;A(G)(J),J;T	J,K;v	a4;C	l,F;S	a7;a4:E$12,J,L;D	L,L;A(G)(L),L;r$-1073741824,L,L;C$1073741824,M;T	M,L;v	a6;E$15,J,L;D	L,L;j(G)(L),L;AO$6,L,a5
C	F,m+0(FP)
A	K,l1+12(FP)
E$8,J,J;D	J,J;D(G)(J),K;C$28089768,H;C F,8a;A H,16a;C K,24a;P ·gcasmFwdFn13327(SB);A 32a,F
C	m+0(FP),G
C	32(G),G;D	F,J;A(G)(J),J;D	J,J;A(G)(J),J
A	l1+12(FP),K
a5:T	J,K;v	a6;C	l,F;S	a7;a6:C$1,F;a7:
A F,r0+16(FP)
g(f)

TEXT ·Fn13678(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T	H,G;AA	a0;T	K,J;AF	HI,K,J,L;Z	L,a1;C	32(F),M;S	a3;a0:C	l,F
A F,r0+24(FP)
g(f)
a1:AK	HI,H;AK	LO,K;X	H,K,F
A F,r0+24(FP)
g(f)
a2:X$1,L,L;E$1,H,H;E$1,G,G;a3:D	H,Q;j(M)(Q),Q;C	·_consts+696(SB),U;E	Q,U,Q;D	Q,Q;j(M)(Q),Q;D	G,Y;j(M)(Y),Y;E	U,Y,U;D	U,U;j(M)(U),U;T	Q,U;v	a4;T$1,L;v	a2;T	K,J;S	a1;a4:X	U,Q,F
A F,r0+24(FP)
g(f)

TEXT ·Fn13700(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$16,K,J;D	J,J;j(G)(J),J;AO$0,J,a1;E$312,H,J;D	J,J;A(G)(J),J;Z	J,a0;E$328,H,H;D	H,H;A(G)(H),H;X$1,J,J;S	a4;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:E$8,H,H;D	H,H;A(G)(H),H;T	H,K;AK	EQ,J;AA	a2;N	H,a1;a2:C	J,F
A F,r0+16(FP)
g(f)
a3:E$4,H,H;X$1,J,J;a4:D	H,L;A(G)(L),L;T	L,K;AK	EQ,L;AA	a5;N	J,a3;C	L,J;S	a2;a5:C	L,J;S	a2

TEXT ·Fn13799(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	H,G;j(F)(G),G;Z	G,a1;X$56,G,J;r$255,J,J;T$248,J;Aq	a0;AB	l,F0;S	a7;a0:AB	l,F0;S	a5;a1:N	K,a2;AB	l,F0;S	a4;a2:AB	l,F0;a3:D	K,K;A	H,(F)(K);a4:
AB F0,r0+16(FP)
g(f)
a5:Z	K,a4;S	a3;a6:C	J,G;AB	F2,F0;a7:E$1,H,H;D	H,J;j(F)(J),J;X$56,J,L;r$255,L,L;AB$(8.0),F1;An	F1,F0,F2;D	G,G;BC	G,F3;Am	F2,F3,F2;AB	·gcf64_c048000000000000(SB),F3;Am	F2,F3,F2;T$247,L;Aa	a6;AB	F2,F0;S	a5

TEXT ·Fn13839(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$24,H,G;D	G,G;A(K)(G),G;E$16,H,J;D	J,J;A(K)(J),K;MVN	K,K;q$30,K,$1,K;X	K,G,K;AV$4,K,K;E$104,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;A	F,68a;C	32(K),G;E$48,F,J;D	J,J;C	l,(G)(J);E$40,F,J;D	J,J;C	l,(G)(J);E$32,F,J;D	J,J;C	l,(G)(J);E$24,F,J;D	J,J;C	l,(G)(J);E$16,F,J;D	J,J;C	l,(G)(J);E$8,F,J;D	J,J;C	l,(G)(J);D	F,J;C	l,(G)(J);E$56,F,H;A	H,64a;C	K,F
A	l0+8(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;A	68a,H;C	l,K;C$501,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:A	64a,F
A F,r0+16(FP)
g(f)

TEXT ·Fn13846(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;X$16,J,L;A	L,80(F);E$48,H,M;D	M,M;A(G)(M),M;C	·_consts+328(SB),Q;A(G)(Q),Q;E$80,H,H;D	H,H;A(G)(H),H;X$36,M,U;D	U,U;AV$2,H,H;E	H<<1,H,H;E	Q,H,H;E$4,H,H;D	H,H;X$48,M,Q;D	Q,Q;A(G)(U),U;A(G)(H),H;A(G)(Q),Q;AO$2,Q,a1;T	U,H;AJ	a0;X$40,M,Y;D	Y,Y;A(G)(Y),Y;E	H<<4,Y,Y;E$8,Y,Y;S	ae;a0:C$3,H;S	a3;a1:T	U,H;AJ	a2;X$40,M,Y;D	Y,Y;A(G)(Y),Y;E	H<<5,Y,Y;E$8,Y,Y;S	a7;a2:C$3,H;a3:T$3,H;AA	a4;D	L,H;A(G)(H),H;AV$3,H,L;As$3,H,$29,H;A(G)(H),M;E$1,M,M;A	M,(G)(H);D	K,H;A	L,(G)(H);C$776,H;S	a5;a4:C$1,H;a5:E$8,K,K;D	K,K;A	H,(G)(K);A	J,80(F)
g(f)
a6:E$32,Y,Y;a7:D	Y,O;j(G)(O),O;N	O,a8;E$1,H,H;T	H,U;v	a6;C$3,H;S	a3;a8:T	U,H;Aq	a9;C$3,H;S	a3;a9:AO$2,Q,aa;D	L,M;D	H,H;C	H,(G)(M);S	ac;aa:X$40,M,M;D	M,M;A(G)(M),M;E	H<<5,M,H;E$24,H,M;D	M,M;A(G)(M),M;Z	M,ab;X$4,J,Q;D	Q,Q;A	M,(G)(Q);C$1,H;S	a3;ab:E$16,H,H;D	H,H;C(G)(H),H;D	L,M;C	H,(G)(M);ac:C$2,H;S	a3;ad:E$16,Y,Y;ae:D	Y,O;j(G)(O),O;N	O,a8;E$1,H,H;T	H,U;v	ad;C$3,H;S	a3

TEXT ·Fn14034(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),U;AW$31,H,a2;C	·_consts+704(SB),Y;A(U)(Y),Y;T	Y,H;AU	a2;C	·_consts+712(SB),Y;A(U)(Y),Y;Z	Y,a2;AV$2,H,O;E	O<<2,O,O;E	Y,O,Y;D	Y,O;A(U)(O),O;AO$31,O,a1;E$8,Y,Y;D	Y,Y;j(U)(Y),Y;T$1,Y;AA	a0;C	H,O;S	a1;a0:C	·_consts+120(SB),Y;C$8,W;A	W,(U)(Y);C$-1,O;a1:C	O,H;a2:AO$31,H,a3;C$-1,K;S	a9;a3:
C	F,m+0(FP)
C	·_consts+720(SB),Y;A(U)(Y),Y;T	Y,H;AU	a4;C	·_consts+728(SB),Y;A(U)(Y),Y;AV$2,H,O;E	O<<1,O,O;E	Y,O,Y;D	Y,O;j(U)(O),O;T$1,O;AA	aa;a4:Z	G,a6
A	K,l1+12(FP)
A	G,l2+16(FP)
A	H,100a;C F,8a;A H,16a;P ·gcasmFwdFn14033(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,ab;N	F,a5;C$-1,K;S	a9;a5:C	32(K),U;C	K,F;A	100a,H
A	l1+12(FP),K
A	l2+16(FP),G
a6:A	80(F),L;A	L,96a;X$16,L,M;A	M,80(F);X$4,L,M;D	M,M;A	G,(U)(M);X$8,L,M;D	M,M;A	K,(U)(M);X$8,L,K;X$12,L,J;C$1,G;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37748(SB);A 32a,F
C	m+0(FP),L
C	32(L),M;Z	F,a7;C	·_consts+120(SB),H;T$76,F;C$8,K;AF	EQ,K,F,K;A	K,(M)(H);A	96a,H;C$-1,K;S	a8;a7:A	96a,H;X$12,H,K;D	K,K;A(M)(K),K;a8:A	H,80(L);a9:C	K,F
A F,r0+24(FP)
g(f)
aa:C	G,J;C	l,L;C	l,M;C	l,Q;C	K,G;C	H,K;C	Y,H;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;A Q,40a;P ·gcasmFwdFn14032(SB);A 48a,F
C	m+0(FP),U
A	40(U),U;Z	U,ac;ab:C	l,F
A F,r0+24(FP)
g(f)
ac:
A F,r0+24(FP)
g(f)

TEXT ·Fn14104(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),M;A	M,96a;X$16,M,Q;A	Q,80(F);X$4,M,K;C$28254700,G;C$28254704,J;C$1,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn14097(SB);A 40a,F
C	m+0(FP),M
C	32(M),Q;AQ$1,F;v	a0;C	·_consts+120(SB),J;C$44,L;A	L,(Q)(J)
A	l1+12(FP),K
C	M,L;C$-1,F;S	a4;a0:C	·_consts+536(SB),L;A(Q)(L),G;A	80(M),L;A	L,92a;X$64,L,J;A	J,100a;A	J,80(M);C	F,H;C$1,K;C	M,F;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37751(SB);A 32a,F
C	m+0(FP),L
C	32(L),M;Z	F,a1;C	·_consts+120(SB),J;A	F,(M)(J)
A	l1+12(FP),K
A	92a,J;C$-1,F;S	a3;a1:
A	l1+12(FP),K
E$24,K,J;D	J,J;C	l,(M)(J);A	92a,J;X$40,J,Q;D	Q,Q;C(M)(Q),Q;E$16,K,U;D	U,U;C	Q,(M)(U);X$56,J,Q;D	Q,Q;C(M)(Q),Q;E$8,K,U;D	U,U;C	Q,(M)(U);A	100a,Q;D	Q,Q;C(M)(Q),Q;D	K,U;C	Q,(M)(U);E$32,K,Q;D	Q,Q;C	l,(M)(Q);E$40,K,Q;D	Q,Q;C	l,(M)(Q);E$56,K,Q;D	Q,Q;C	l,(M)(Q);X$32,J,Q;D	Q,Q;C(M)(Q),Q;E$48,K,U;D	U,U;C	Q,(M)(U);E$64,K,Q;D	Q,Q;C	l,(M)(Q);E$100,K,Q;D	Q,Q;A	l,(M)(Q);E$84,K,Q;D	Q,Q;A	l,(M)(Q);X$8,J,Q;D	Q,Q;C(M)(Q),Q;E$104,K,U;D	U,U;X$16,J,Y;D	Y,Y;E$88,K,O;D	O,O;X$24,J,W;D	W,W;E$72,K,R;D	R,R;E$80,K,V;D	V,V;E$96,K,c;D	c,c;E$112,K,k;D	k,k;E$140,K,n;D	n,n;E$132,K,t;D	t,t;E$124,K,w;D	w,w;E$116,K,AE;D	AE,AE;X$48,J,AR;D	AR,AR;Al$1,Q,AY;C$-8543223759426509416,Ak;BE	Ak,AY,AY;Al$28,AY,AY;C$1000000000,Aj;MSUB	AY,Q,Aj,Q;C	AY,(M)(U);C(M)(Y),U;Al$1,U,Y;BE	Ak,Y,Y;Al$28,Y,Y;MSUB	Y,U,Aj,U;C	Y,(M)(O);C(M)(W),Y;Al$1,Y,O;BE	Ak,O,O;Al$28,O,O;MSUB	O,Y,Aj,Y;C	O,(M)(R);A	Y,(M)(V);A	U,(M)(c);A	Q,(M)(k);A	l,(M)(n);C	l,(M)(t);C	l,(M)(w);C	l,(M)(AE);j(M)(AR),Q;X$2,Q,Q;r$255,Q,Q;T$5,Q;Af	a2;C	l,F;S	a3;a2:C	·_consts+736(SB),U;E	Q<<1,U,Q;D	Q,Q;y(M)(Q),Q;E$24,K,U;D	U,U;A	Q,(M)(U);C	l,F;a3:A	J,80(L);a4:A	96a,J;A	J,80(L);Z	F,a5;C$-1,F;S	a6;a5:C	L,F
A	l0+8(FP),H
C$1,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn14103(SB)
C	m+0(FP),J
A	40(J),J;N	J,a7;C	l,F;a6:
A F,r0+16(FP)
g(f)
a7:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn14294(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,64a;X$32,L,M;A	M,68a;A	M,80(F);X$4,L,M;D	M,M;A	G,(J)(M);X$8,L,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),L;A	68a,J;D	J,M
A	l0+8(FP),Q
A	Q,(L)(M);A	64a,M;X$8,M,Q;D	Q,Q;C	Q,80a;A(L)(Q),Q;X$28,M,U;D	U,U;A	Q,(L)(U);X$12,M,H;C	l,K;C$8623275,G;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn13850(SB);A 32a,F
C	m+0(FP),H
A	40(H),L;N	L,a0;C	32(H),J;A	64a,L;X$12,L,L;D	L,L;C	L,72a;A(J)(L),K;z	120(H),(J,L);C	72(J),J;C	F,G;C	L,F;P(J)
C	m+0(FP),F
C	32(F),J;C	80a,L;A(J)(L),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),K;C	72a,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:
g(f)
a1:C	32(K),F;C	·_consts+744(SB),H;C$1,G;u	G,(F)(H);A	64a,F;A	F,80(K)
g(f)

TEXT ·Fn14331(SB),$80-20
I
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),K
C	32(F),G;C	·_consts+752(SB),J;A(G)(J),J;Al$32,H,L;T	L,J;v	a2;C	·_consts+760(SB),J;A(G)(J),J;Z	J,a2;E$8,J,L;D	L,L;j(G)(L),L;r$4294967295,H,M;AW$2,L,a0;E$16,J,L;D	L,L;A(G)(L),L;E$12,J,J;D	J,J;A(G)(J),J;AN	H,J,J;E	J<<2,L,J;D	J,J;A(G)(J),J;AQ$1,J;v	a5;C	l,J;S	a4;a0:E$20,J,L;D	L,L;D(G)(L),L;AC	M,L;Af	a1;E$16,J,J;D	J,J;A(G)(J),J;E	H<<4,J,J;E$8,J,L;D	L,L;j(G)(L),L;N	L,a4;a1:C	l,H;S	a3;a2:
g(f)
a3:Z	H,a2;D	H,J;A(G)(J),J;E$16,J,J;D	J,J;A(G)(J),L;X	K,L,Q;T	Q,L;AF	HS,Q,l,Q;A	Q,(G)(J);T	L,K;Aq	a2
C	F,m+0(FP)
C	·_consts+760(SB),J;A(G)(J),H;C	M,K;C F,8a;A H,16a;C K,24a;P ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2
g(f)
a4:C	J,H;S	a3;a5:E	L,J,J;E$16,J,Q;D	Q,Q;C(G)(Q),Q;AC	M,Q;v	a6;E$24,J,Q;D	Q,Q;A(G)(Q),Q;Z	Q,a7;a6:E$12,J,J;D	J,J;A(G)(J),J;AQ$1,J;v	a5;C	l,J;S	a4;a7:C	J,H;S	a3

TEXT ·Fn14345(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a5;E$16,H,L;D	L,L;A(J)(L),L;X$40,L,M;D	M,M;j(J)(M),M;X$48,L,H;T$1,M;v	a1;D	H,M;C(J)(M),M;CBZ	M,a0;X$39,L,L;D	L,L;j(J)(L),J;N	J,a2;S	a4;a0:C	l,H;C$8642691,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a6
g(f)
a1:X$39,L,L;D	L,L;j(J)(L),J;T$1,J;v	a3;a2:C	l,H;C$8708624,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a6
g(f)
a3:C F,8a;A H,16a;P ·gcasmFwdFn14341(SB)
C	m+0(FP),K
A	40(K),K;N	K,a6;a4:
g(f)
a5:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn14439(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;N	K,a0;C	l,F;S	a6;a0:N	G,a1;C	l,F;S	a6;a1:C	32(F),J;D	H,L;A(J)(L),L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a7
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(AD),J;E$1,G,K;P(J)
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),H
A	l2+16(FP),K
A	l1+12(FP),G
C	l,J;S	a4;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:E$1,J,J;a4:E	G,J,L;D	L,L;j(H)(L),L;E	F,J,M;D	M,Q;u	L,(H)(Q);Z	L,a5;X$1,K,L;T	L,J;v	a3;a5:E$1,M,K;D	K,K;u	l,(H)(K);a6:
A F,r0+24(FP)
g(f)
a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn14446(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	H,L;u(J)(L),L;T$127,L;Af	a0;C	L,F;S	a2;a0:C	·_consts+768(SB),M;E	L<<2,M,M;D	M,M;A(J)(M),M;AW$6,M,a1;C	L,F;S	a2;a1:E$32,L,M;C	L,F;C	M,L;a2:D	K,M;u(J)(M),M;T$127,M;Aa	a3;C	·_consts+768(SB),Q;E	M<<2,Q,Q;D	Q,Q;A(J)(Q),Q;AO$6,Q,a3;E$32,M,M;a3:T	L,M;AA	a7;a4:Z	G,a5;D	H,H;u(J)(H),H;D	K,K;u(J)(K),K;T	H,K;C$1,H;C$-1,K;AF	LT,H,K,H;S	a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	H,F
A F,r0+24(FP)
g(f)
a7:AS$255,F;AA	ad;Z	G,ac;E$1,H,H;D	H,L;u(J)(L),L;T$127,L;Af	a8;C	L,F;S	aa;a8:C	·_consts+768(SB),M;E	L<<2,M,M;D	M,M;A(J)(M),M;AW$6,M,a9;C	L,F;S	aa;a9:E$32,L,M;C	L,F;C	M,L;aa:E$1,K,K;D	K,M;u(J)(M),M;T$127,M;Aa	ab;C	·_consts+768(SB),Q;E	M<<2,Q,Q;D	Q,Q;A(J)(Q),Q;AO$6,Q,ab;E$32,M,M;ab:X$1,G,G;T	L,M;AA	a7;S	a4;ac:C	l,H;S	a6;ad:C	l,H;S	a6

TEXT ·Fn14729(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),K;E$12,H,H;D	H,H;A(K)(H),H;N	H,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:E$28,H,G;D	G,G;A(K)(G),G;Z	G,a2;D	G,G;A(K)(G),G;T$48,G;AA	a3;a2:E$8,H,H;D	H,H;A(K)(H),H;N	H,a1;S	a0;a3:E$12,H,H;D	H,H;A(K)(H),H;Z	H,a0;a4:E$28,H,G;D	G,G;A(K)(G),G;Z	G,a5;D	G,G;A(K)(G),G;T$46,G;AA	a6;a5:E$8,H,H;D	H,H;A(K)(H),H;N	H,a4;S	a0;a6:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn14742(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;C	·_consts+776(SB),L;E	H,L,L;D	L,L;A(J)(L),L;D	L,M;A(J)(M),M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a3;E	J<<4,M,J;z(J),(J,AD);C	Ty1(SB),M;AC	M,J;v	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(AD),G;C	L,H;C$28,K;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a0;A	F,68a;C	32(G),J;E$24,F,L;D	L,L;C	L,80a;A	l,(J)(L);E$16,F,L;D	L,L;C	L,72a;C	l,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C	l,(J)(L);C	·_consts+776(SB),L
A	l0+8(FP),M
E	M,L,L;D	L,L;A(J)(L),H;C	G,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn14437(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a0;C	32(G),J;A	68a,L;E$20,L,L;D	L,L;A	F,(J)(L);C	·_consts+776(SB),L
A	l0+8(FP),M
E	M,L,L;D	L,L;A(J)(L),H;C	G,F
A	l2+16(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn14437(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a0;C	32(G),J;C	72a,L;C$34,M;A	M,(J)(L);C	80a,L;A	F,(J)(L);C	G,F
A	l0+8(FP),H
A	68a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn14627(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a1;a0:C	l,F
A F,r0+24(FP)
g(f)
a1:C	32(G),H;A	68a,K;E$4,K,G;D	G,G;A	F,(H)(G);C	K,F
A F,r0+24(FP)
g(f)
a2:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a3:P	Tbnd(SB);AT$0

TEXT ·Fn15093(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a1;Z	K,a2;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),M;T	M,K;Aa	a1;X	K,M,M;A	M,(J)(L);D	H,L;A(J)(L),Q;E$12,H,U;D	U,U;A(J)(U),U;E	Q,K,Y;T$3,U;v	a0;A	Y,(J)(L);E$8,H,F;D	F,F;A(J)(F),H;X	K,H,H;A	H,(J)(F);S	a1;a0:AQ$1,M;AA	a1;E$1,M,G;C	Q,H;C	Y,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);a1:
g(f)
a2:
g(f)

TEXT ·Fn15129(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;AU	a0;P Hp16(SB);S	ad;a0:X$32,G,G;A	G,80(F);Z	H,a4;E$24,H,G;D	G,G;j(L)(G),G;AW$0,G,a4;D	H,G;C	·_consts+56(SB),J;A(L)(J),J;z	56(F),(M,Q);A(L)(G),G;AC	Q,J;AJ	ac;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	ab
C	F,m+0(FP)
A	H,l0+8(FP)
C(AD),K;C	G,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G
A	l0+8(FP),H
E$20,H,J;D	J,J;A(G)(J),L;Z	L,a1;E$12,H,M;D	M,M;z	56(F),(Q,U);A(G)(M),G;AC	U,L;AJ	aa;E	L<<4,Q,L;z(L),(L,AD);C	Ty3(SB),M;AC	M,L;v	a9;C	J,32a;C(AD),K;C	G,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G
A	l0+8(FP),J
E$16,J,L;D	L,L;C	32a,M;A(G)(M),M;z	56(F),(Q,U);A(G)(L),H;AC	U,M;AJ	a8;E	M<<4,Q,G;z(G),(G,AD);C	Ty3(SB),L;AC	L,G;v	a7;C(AD),K;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G
A	l0+8(FP),H
a1:C	·_consts+56(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),J;AC	J,G;v	a5;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
g(f)
a3:C	K,F;a4:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	L,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);ac:P	Tbnd(SB);ad:AT$0;S	ad

TEXT ·Fn15282(SB),$16-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;E$36,H,H;D	H,H;A(F)(H),H;D	H,K;A(F)(K),K;Z	K,a5;E$16,H,G;D	G,G;A(F)(G),J;E$12,H,L;D	L,L;A(F)(L),M;X	M,J,Q;T$81,Q;Aq	a5;E$16,K,K;D	K,K;A(F)(K),U;N	U,a0;C	l,Y;S	a3;a0:E$20,U,Y;D	Y,Y;A(F)(Y),Y;AS$3,Y;AA	a1;C	l,Y;S	a3;a1:X$80,Q,Y;E$8,U,O;D	O,O;A(F)(O),W;T	Y,W;AJ	a2;C	l,Y;S	a3;a2:E	M,W,W;X	J,W,W;E$80,W,W;A	W,(F)(O);D	U,O;A(F)(O),W;E	W,Q,W;X$80,W,W;A	W,(F)(O);E$12,U,U;D	U,U;A(F)(U),O;E	M,O,O;X	J,O,O;E$80,O,O;A	O,(F)(U);a3:Z	Y,a4;E$36,H,U;D	U,U;A(F)(U),O;E	Y,O,W;E	M,Y,M;X	M,J,Q;T	W,O;C$-1,J;AF	HI,J,W,J;A	J,(F)(U);a4:A(F)(K),K;Z	K,a5;Z	H,a5;D	K,J;A(F)(J),J;A	J,(F)(L);E	J,Q,L;A	L,(F)(G);E$8,K,K;D	K,K;A(F)(K),K;E$20,H,H;D	H,H;E	J,K,K;A	K,(F)(H);a5:
g(f)

TEXT ·Fn15348(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a0;Z	K,a0;C	32(F),G;D	H,J;j(G)(J),J;T$58,J;AA	a0;C	l,F;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:E	H,F,L;E$1,L,L;D	L,L;j(G)(L),J;E$1,F,F;a2:r$255,J,J;Z	J,a0;T$58,J;v	a1;E	H,F,H;E$1,H,H;D	H,J;j(G)(J),J;Z	J,a0;D	K,K;A	F,(G)(K);C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn15422(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;N	J,a0;C$1,H;S	a7;a0:
C	F,m+0(FP)
C	32(F),L;D	J,M;C	M,64a;A	l,(L)(M);C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn15396(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a4;N	F,a1;C$1,H;S	a7;a1:C	32(L),K;E$4,F,G;D	G,G;A(K)(G),G;T$2,G;AA	a3;T$16,G;AA	a2;C	l,F;S	a6;a2:E$48,F,G;D	G,G;A(K)(G),H;C	L,F;C F,8a;A H,16a;P ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),K;S	a6;a3:C	F,H;C	L,F;C F,8a;A H,16a;P ·gcasmFwdFn15408(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	32(K),K;a6:C	64a,H;A	F,(K)(H);T$0,F;CSETM	EQ,H;a7:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn15444(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),K;E$4,H,G;D	G,G;A(K)(G),G;X$3,G,G;T$1,G;Aa	a0;E$40,H,H;D	H,H;A(K)(H),H;N	H,a3;C$1,F;S	a1;a0:C	l,F;a1:
A F,r0+16(FP)
g(f)
a2:E$1,H,H;a3:D	H,G;j(K)(G),G;T$10,G;AZ	a4;Z	G,a5;T$9,G;AU	a2;S	a0;a4:T$13,G;AA	a2;T$32,G;AA	a2;S	a0;a5:C$1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn15447(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;AN	K,H,G;Z	G,a1;C	32(F),G;Z	K,a3;C$9251038,J;T	J,K;v	a0;C$1,F;S	ap;a0:C	K,F;C$9251038,J;S	an;a1:C$-1,F;a2:
A F,r0+16(FP)
g(f)
a3:Z	H,a5;C$8997261,K;T	K,H;v	a4;C$1,F;S	a9;a4:C	H,F;C$8997261,K;S	a7;a5:C	l,F;S	a2;a6:E$1,H,H;E$1,K,K;a7:D	H,J;j(G)(J),J;D	K,L;j(G)(L),L;T	J,L;v	a8;N	J,a6;C	F,H;C$1,F;S	a9;a8:C	F,H;C	l,F;a9:N	F,ab;C$8997070,K;T	K,H;v	aa;C$1,F;S	af;aa:C	H,F;C$8997070,K;S	ad;ab:C$1,F;S	a2;ac:E$1,H,H;E$1,K,K;ad:D	H,J;j(G)(J),J;D	K,L;j(G)(L),L;T	J,L;v	ae;N	J,ac;C	F,H;C$1,F;S	af;ae:C	F,H;C	l,F;af:N	F,ah;C$8997370,K;T	K,H;AA	ag;C$8997370,F;S	ak;ag:C$1,F;S	ai;ah:C$1,F;S	a2;ai:Z	F,a5;C$1,F;S	a2;aj:E$1,H,H;E$1,F,F;ak:D	H,K;j(G)(K),K;D	F,J;j(G)(J),J;T	K,J;v	al;N	K,aj;C$1,F;S	ai;al:C	l,F;S	ai;am:E$1,K,K;E$1,J,J;an:D	K,L;j(G)(L),L;D	J,M;j(G)(M),M;T	L,M;v	ao;N	L,am;C	F,K;C$1,F;S	ap;ao:C	F,K;C	l,F;ap:N	F,ar;C$9251003,J;T	J,K;v	aq;C$1,F;S	av;aq:C	K,F;C$9251003,J;S	at;ar:C$1,F;S	a2;as:E$1,K,K;E$1,J,J;at:D	K,L;j(G)(L),L;D	J,M;j(G)(M),M;T	L,M;v	au;N	L,as;C	F,K;C$1,F;S	av;au:C	F,K;C	l,F;av:N	F,ax;C$9251148,J;T	J,K;v	aw;C$1,F;S	b1;aw:C$9251148,F;S	az;ax:C$1,F;S	a2;ay:E$1,K,K;E$1,F,F;az:D	K,J;j(G)(J),J;D	F,L;j(G)(L),L;T	J,L;v	b0;N	J,ay;C$1,F;S	b1;b0:C	l,F;b1:Z	F,a3;C$1,F;S	a2

TEXT ·Fn15517(SB),$128-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;X$16,L,M;A	M,80(F);X$4,L,M;D	M,M;A	l,(J)(M);N	H,a0;C	l,H;S	ab;a0:N	G,a1;C	l,H;S	ab;a1:N	K,a2;C	l,H;S	ab;a2:E$44,H,Q;D	Q,Q;A(J)(Q),J;N	J,a3;C	l,H;S	ab;a3:
C	F,m+0(FP)
A	K,l1+12(FP)
A	L,92a;C	M,112a;A	J,104a;X$4,L,K;C	G,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn15349(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a9;N	F,a4;C	G,F;A	92a,L;C	l,H;S	ab;a4:C	32(G),M;A	80(G),Q;X$16,Q,U;A	104a,Y;E$4,Y,O;D	O,O;C	112a,W;A(M)(W),R;A	U,80(G);A(M)(O),U;N	U,a5;C	l,F;S	a7;a5:A	F,100a;A	R,96a;A	Q,88a;E$16,Y,Q;D	Q,Q;A(M)(Q),H;C	F,K
A	l1+12(FP),J
C	l,L;C	G,F;C	R,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn15169(SB);A 40a,F;A	88a,M;X$4,M,M;A	104a,H;A	100a,K;A	96a,G
A	l1+12(FP),J
C	F,L
C	m+0(FP),F
C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn15170(SB);A 40a,F
C	m+0(FP),M
C	32(M),Q;A	88a,U;X$4,U,Y;D	Y,Y;A(Q)(Y),Y;N	Y,a6;C	M,G;C	112a,W;C	Q,M;C	l,F;C	U,Q;S	a7;a6:E$16,F,G;D	G,G;A(Q)(G),G;C	112a,W;C	Q,M;C	G,F
C	m+0(FP),G
C	U,Q;a7:A	Q,80(G);A(M)(W),H;N	H,a8;A	92a,L;C	F,H;C	G,F;S	ab;a8:C	·_consts+56(SB),J;A(M)(J),J;z	56(G),(L,M);AC	M,J;AJ	ad;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	ac;A	F,108a;C(AD),K;C	G,F;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,aa;a9:C	l,F
A F,r0+24(FP)
g(f)
aa:C	K,F;A	92a,L;A	108a,H;ab:A	L,80(F);C	H,F
A F,r0+24(FP)
g(f)
ac:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);ad:P	Tbnd(SB);AT$0

TEXT ·Fn15566(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+784(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(AD),K;C$36,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a1;A	F,76a;C	32(K),G;E$24,F,J;D	J,J;C	l,(G)(J);E$32,F,L;D	L,L;A	l,(G)(L);E$16,F,L;D	L,L;C	L,80a;C	l,(G)(L);E$8,F,L;D	L,L;C	l,(G)(L);D	F,L;C	l,(G)(L);C$-1,L;A	L,(G)(J);C	K,F
A	l0+8(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
A	l1+12(FP),K
q$1,K,$1,G
A	l0+8(FP),H
C	F,K
C	m+0(FP),F
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn15071(SB);A 32a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;C	80a,J;A	F,(G)(J);N	F,a2;C	·_consts+56(SB),J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a4;E	G<<4,J,G;z(G),(F,AD);C	Ty3(SB),H;AC	H,F;v	a3;C(AD),G;C	K,F;A	76a,H;P(G)
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:A	76a,F
A F,r0+16(FP)
g(f)
a3:C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);AT$0

TEXT ·Fn15705(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a1
C	F,m+0(FP)
C	32(F),K;E$4,H,G;D	G,G;A(K)(G),G;N	G,a0;E$64,H,G;D	G,G;A(K)(G),J;Z	J,a5;E$4,J,L;D	L,L;A(K)(L),L;T$1,L;v	a5;E$16,H,L;D	L,L;A(K)(L),L;T$2,L;AA	a5;T$4,L;AA	a5;E$58,J,L;D	L,L;j(K)(L),K;AW$0,K,a5
A	H,l0+8(FP)
C	G,64a;A	J,60a;S	a4;a0:C F,8a;A H,16a;P ·gcasmFwdFn15706(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a2
A F,r0+16(FP)
g(f)
a1:C$-1,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	K,F
A	l0+8(FP),H
a4:C F,8a;A H,16a;P ·gcasmFwdFn15694(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;T$1,F;v	a6;C	32(K),G;C	64a,J;A(G)(J),G;A	60a,L;T	L,G;v	a3;C	K,F
A	l0+8(FP),H
a5:C F,8a;A H,16a;P ·gcasmFwdFn15694(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a2;a6:
A F,r0+16(FP)
g(f)

TEXT ·Fn15738(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
u(F),AP;Z	H,a5
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
A	M,l5+28(FP)
C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn15567(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;N	F,a0
A	l1+12(FP),F
Z	F,a3;z	56(L),(G,J);C	F,M;AC	J,M;AJ	a7;E	M<<4,G,G;z(G),(F,AD);C	Ty0(SB),H;AC	H,F;v	a6;C(AD),K;C	L,F
A	l2+16(FP),H
P(K)
C	m+0(FP),K
A	40(K),K;N	K,a2;C	l,F
A F,r0+32(FP)
g(f)
a0:A	F,64a;C	F,H
A	l3+20(FP),K
C	L,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn15708(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a1;C	G,F;A	64a,H;C F,8a;A H,16a;P ·gcasmFwdFn15548(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2;C	l,F
A F,r0+32(FP)
g(f)
a1:A	F,68a;C	32(G),L;E$12,F,M;D	M,M;A(L)(M),Q;AN$1,Q,Q;A	Q,(L)(M);C	F,H
A	l3+20(FP),K
A	l5+28(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn15737(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;AO$31,F,a4;C	L,F;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn15716(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:C	l,F
A F,r0+32(FP)
g(f)
a4:A	68a,F
A F,r0+32(FP)
g(f)
a5:C	l,F
A F,r0+32(FP)
g(f)
a6:C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);AT$0

TEXT ·Fn15791(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a8;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$4,H,G;D	G,G;A(J)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;P ·Fn15791(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),J
A	l0+8(FP),H
a1:E$8,H,G;D	G,G;A(J)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;P ·Fn15791(SB)
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),J
A	l0+8(FP),H
a2:E$28,H,G;D	G,G;A(J)(G),G;Z	G,a3;C	G,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn15165(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),J
A	l0+8(FP),H
a3:E$24,H,G;D	G,G;A(J)(G),G;Z	G,a4;C	G,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn15165(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),J
A	l0+8(FP),H
a4:C	·_consts+56(SB),G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),J;AC	J,G;v	a6;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a5;A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a5:
g(f)
a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn1581(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$32,H,G;D	G,G;A(K)(G),G;Z	G,a7;E$4,G,G;D	G,G;A(K)(G),G;T$13,G;v	a6;E$36,H,H;D	H,H;A(K)(H),H;Z	H,a5;E$16,H,G;D	G,G;A(K)(G),J;C	·_consts+64(SB),L;A(K)(L),L;T	J,L;AA	a4;r$1,J,M;T$0,M;AF	EQ,J,l,M;N	M,a3;E$8,H,H;D	H,H;A(K)(H),H;T	L,H;AA	a2;Z	H,a1;Z	L,a0;C	L,F;S	ad;a0:C	l,F;S	a9;a1:C	l,F;S	a9;a2:C$1,F;S	a9;a3:C	l,F;S	a8;a4:C$1,F
A F,r0+16(FP)
g(f)
a5:C	l,F;S	a8;a6:C	l,F;S	a8;a7:C	l,F;a8:
A F,r0+16(FP)
g(f)
a9:N	F,aa;C	l,F;S	a8;aa:Z	J,ab;C$1,F;S	a8;ab:A	L,(K)(G);C$1,F;S	a8;ac:E$1,H,H;E$1,L,L;ad:D	H,M;j(K)(M),M;D	L,Q;j(K)(Q),Q;T	M,Q;v	ae;N	M,ac;C	F,L;C$1,F;S	a9;ae:C	F,L;C	l,F;S	a9

TEXT ·Fn1582(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$36,H,J;D	J,J;A(G)(J),L;Z	L,a4
C	F,m+0(FP)
C	J,64a;E$20,H,J;D	J,J;A(G)(J),H;A	H,60a;E$12,L,J;D	J,J;A(G)(J),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn15433(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),J;Z	F,a3;E$8,F,L;D	L,L;A(J)(L),L;C	64a,M;A(J)(M),Q;E$8,Q,Q;D	Q,Q;A(J)(Q),Q;T	L,Q;AA	a1;Z	L,a0;N	Q,a7;C	l,H;S	a5;a0:C	l,H;S	a5;a1:C$1,H;S	a5;a2:
g(f)
a3:C	64a,L;A(J)(L),L;E$12,L,L;D	L,L;A(J)(L),L;Z	L,a4;A	60a,K;E$32,K,L;D	L,L;A(J)(L),H;C	G,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn15435(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;a4:
g(f)
a5:Z	H,a3;A	F,(J)(M)
g(f)
a6:E$1,L,L;E$1,Q,Q;a7:D	L,U;j(J)(U),U;D	Q,Y;j(J)(Y),Y;T	U,Y;v	a8;N	U,a6;C$1,H;S	a5;a8:C	l,H;S	a5

TEXT ·Fn15846(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+784(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a5;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(AD),K;C$116,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a0;N	F,a2;C	K,F;C	l,H;C	l,K;C	l,G;C$19,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn15147(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:A	F,76a;C	32(K),J;C	J,80a;C	F,H;C$116,G;C	K,F;C	l,K;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB);A	76a,F;E$44,F,J;D	J,J;C	80a,L;C	l,(L)(J);E$20,F,J;D	J,J
A	l0+8(FP),M
A	M,(L)(J);E$52,F,J;D	J,J;C	l,(L)(J);Z	M,a3;E$12,M,H;D	H,H;A(L)(H),H;E$36,F,K;D	K,K;A	H,(L)(K);a3:E$80,F,H;D	H,H;A	l,(L)(H);E$64,F,H;D	H,H;C	l,(L)(H);E$40,F,H;D	H,H;A	l,(L)(H)
A F,r0+16(FP)
g(f)
a4:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);AT$0

TEXT ·Fn15941(SB),$160-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a4;Z	K,a3;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),L;T	L,G;v	a0;C$1,L;S	a8;a0:N	G,a1;C	l,L;S	a8;a1:N	L,a2;C	l,L;S	a8;a2:C	G,M;S	a6;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:E$1,G,G;E$1,L,L;a6:D	G,Q;j(J)(Q),Q;D	L,U;j(J)(U),U;T	Q,U;v	a7;N	Q,a5;C	M,G;C$1,L;S	a8;a7:C	M,G;C	l,L;a8:
C	F,m+0(FP)
A	K,l1+12(FP)
Z	L,ab;E$32,H,L;D	L,L;A(J)(L),L;N	L,a9;C	l,L;S	bv;a9:E$4,L,M;D	M,M;A(J)(M),M;N	M,aa;C	l,L;S	bv;aa:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	K,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,bi;E$1,K,O;S	bx;ab:E$48,H,L;D	L,L;A(J)(L),L;N	L,ac;C$-1,M;S	ad;ac:E$8,L,M;D	M,M;A(J)(M),M;ad:T$2,M;Ar	ai;N	G,ae;C$9582942,G;ae:N	L,af;C$81,O;C	l,G;S	aw;af:N	G,ag;C$81,O;C	l,G;S	aw;ag:E$4,L,M;D	M,M;A(J)(M),M;N	M,ah;C$81,O;C	l,G;S	aw;ah:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	G,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,aj;E$1,G,O;S	bh;ai:C	l,F
A F,r0+24(FP)
g(f)
aj:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	W,Q,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,ak;C	l,G;S	aw;ak:A	L,124a;A	U,120a;A	Q,116a;A	M,140a;A	Y,112a;A	G,72a;C	l,H;S	am;al:C	V,R;C	c,H;am:AN$-2147483648,Q,V;T	V,R;v	aq;A	W,80a;A	H,136a;E$4,W,R;D	R,R;E$12,L,V;D	V,V;A(J)(R),R;A(J)(V),V;Z	V,an;T	R,G;v	an;E$8,W,V;D	V,V;A(J)(V),V;N	V,an;E$12,W,V;D	V,V;A(J)(V),V;Z	V,av;an:C	R,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,ao;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	124a,L;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;A	80a,W;S	aq;ao:A	80a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,ap;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;S	aq;ap:E$12,L,M;D	M,M;A(J)(M),M;Z	M,au;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;aq:E	H,Y,R;E$1,R,V;AS	M,V;AA	ar;E$20,W,W;S	as;ar:C	U,W;as:D	W,V;A(J)(V),V;Z	V,at;E$1,H,c;X	V,R,R;E$1,R,R;r	M,R,R;T	c,R;AJ	al;C	l,G;S	aw;at:C	l,G;S	aw;au:C	G,F
A	l1+12(FP),K
C$81,O;C	L,W;av:E$16,W,G;D	G,G;A(J)(G),G;aw:Z	G,az;E$52,G,G;D	G,G;A(J)(G),G;E$32,G,G;D	G,G;A(J)(G),G;Z	G,ay;E$4,G,L;D	L,L;A(J)(L),L;Z	L,ax;E$16,G,M;D	M,M;A(J)(M),M;D	K,Q;j(J)(Q),Q;C$15104,U;s	M,U,U;AI$17,M,M;Z	Q,b1;E$1,K,Y;S	bf;ax:C	l,F;S	b0;ay:C	l,F;S	b0;az:C	l,F;b0:
A F,r0+24(FP)
g(f)
b1:D	G,Q;A(J)(Q),Q;AM	U,O,Y;E	U<<3,U,U;E	M,U,M;X$1,L,L;AI$25,M,M;E	M<<2,M,M;E	M,Y,M;AI$25,M,M;E	M<<2,M,M;s	M,Y,U;AI$18,M,Y;E	Y,U,U;s	M,U,M;AI$6,U,Y;E	Y,M,M;s	U,M,U;AI$27,M,Y;E	Y,U,U;s	U,M,M;AI$8,U,U;E	U,M,M;r	M,L,U;AV$2,U,Y;E	Y<<2,Y,Y;E	Y,Q,Y;D	Y,O;A(J)(O),O;Z	O,b2;A	G,64a;A	Q,92a;A	M,88a;A	L,132a;A	U,84a;C	l,H;S	b4;b2:C	l,F;S	b0;b3:C	W,O;C	R,H;b4:AN$-2147483648,M,W;T	W,O;v	b8;A	Y,76a;A	H,128a;E$4,Y,O;D	O,O;E$12,G,W;D	W,W;A(J)(O),O;A(J)(W),W;Z	W,b5;T	O,K;v	b5;E$8,Y,W;D	W,W;A(J)(W),W;N	W,b5;E$12,Y,W;D	W,W;A(J)(W),W;Z	W,bc;b5:C	O,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,b6;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	132a,L;A	88a,M;A	92a,Q;A	84a,U;A	76a,Y;S	b8;b6:A	76a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,b7;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;S	b8;b7:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bd;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;b8:E	H,U,O;E$1,O,W;AS	L,W;AA	b9;E$20,Y,Y;S	ba;b9:C	Q,Y;ba:D	Y,W;A(J)(W),W;Z	W,bb;E$1,H,R;X	W,O,O;E$1,O,O;r	L,O,O;T	R,O;AJ	b3;C	l,F;S	b0;bb:C	l,F;S	b0;bc:C	Y,L;bd:E$16,L,H;D	H,H;A(J)(H),F;S	b0;be:E$1,Y,Y;C	U,H;C	Q,U;C	H,Q;bf:r$255,Q,Q;E	U,Q,Q;E	Q<<3,Q,Q;E	M,Q,M;D	Y,U;j(J)(U),U;AI$25,M,M;E	M<<2,M,M;N	U,be;C	Q,U;S	b1;bg:E$1,O,O;C	Y,H;C	U,Y;C	H,U;bh:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bg;C	U,Y;S	aj;bi:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	Q,W,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,bj;C	l,L;S	bv;bj:
A	H,l0+8(FP)
A	G,l2+16(FP)
A	L,68a;A	U,108a;A	Q,104a;A	M,148a;A	Y,100a;C	l,V;S	bl;bk:C	c,R;bl:AN$-2147483648,Q,c;T	c,R;v	bp;A	W,96a;A	V,144a;E$4,W,R;D	R,R;E$12,L,c;D	c,c;A(J)(R),R;A(J)(c),c;Z	c,bm;T	R,K;v	bm;E$8,W,c;D	c,c;A(J)(c),c;N	c,bm;E$12,W,c;D	c,c;A(J)(c),c;Z	c,bu;bm:C	R,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,bn;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	68a,L;A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;A	96a,W;A	144a,V;S	bp;bn:A	96a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,bo;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;S	bp;bo:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bt;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;bp:E	V,Y,R;E$1,R,c;AS	M,c;AA	bq;E$20,W,W;S	br;bq:C	U,W;br:D	W,c;A(J)(c),c;Z	c,bs;E$1,V,V;X	c,R,R;E$1,R,R;r	M,R,R;T	V,R;AJ	bk;C	l,L;S	bv;bs:C	l,L;S	bv;bt:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C$81,O;C	L,W;bu:E$16,W,L;D	L,L;A(J)(L),L;bv:Z	L,ab;C	L,F;S	b0;bw:E$1,O,O;C	Y,W;C	U,Y;C	W,U;bx:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bw;C	U,Y;S	bi

TEXT ·Fn15965(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),M;E$96,H,Q;D	Q,Q;A(M)(Q),Q;AW$31,Q,a3;E$176,H,U;D	U,U;A(M)(U),U;AQ$1,U;AK	NE,Y;T	Q,U;AK	LE,Q;AS	Q,Y;v	a3;E$108,H,Q;D	Q,Q;A(M)(Q),Q;E$32,Q,Q;D	Q,Q;A(M)(Q),U;AO$5,U,a0;r$-33,U,U;A	U,(M)(Q);a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,J;C$3,L;C	K,G;C	L,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn15959(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a1;AQ$1,F;v	a3;C	M,F
A	l0+8(FP),H
C$8724768,K;C$9551394,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn15891(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:
g(f)
a2:C	32(J),F
A	l0+8(FP),H
E$52,H,K;D	K,K;C$-1,G;A	G,(F)(K);E$40,H,H;D	H,H;A(F)(H),H;Z	H,a3;E$212,H,K;D	K,K;C$2,G;A	G,(F)(K);E$84,H,K;D	K,K;A(F)(K),G;N	G,a3;E$388,H,G;D	G,G;C$111,J;A	J,(F)(G);A	J,(F)(K);E$12,H,H;D	H,H;A	l,(F)(H);a3:
g(f)

TEXT ·Fn15966(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),M;E$96,H,Q;D	Q,Q;A(M)(Q),Q;AW$31,Q,a3;E$176,H,U;D	U,U;A(M)(U),U;AQ$1,U;AK	NE,Y;T	Q,U;AK	LE,Q;AS	Q,Y;v	a3;E$108,H,Q;D	Q,Q;A(M)(Q),Q;E$32,Q,Q;D	Q,Q;A(M)(Q),U;AO$5,U,a0;r$-33,U,U;A	U,(M)(Q);a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,J;C$3,L;C	K,G;C$4,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn15959(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a1;AQ$1,F;v	a3;C	M,F
A	l0+8(FP),H
C$8724768,K;C$9551394,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn15891(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:
g(f)
a2:C	32(J),F
A	l0+8(FP),H
E$52,H,K;D	K,K;C$-1,G;A	G,(F)(K);E$40,H,H;D	H,H;A(F)(H),H;Z	H,a3;E$212,H,K;D	K,K;C$2,G;A	G,(F)(K);E$84,H,K;D	K,K;A(F)(K),G;N	G,a3;E$388,H,G;D	G,G;C$111,J;A	J,(F)(G);A	J,(F)(K);E$12,H,H;D	H,H;A	l,(F)(H);a3:
g(f)

TEXT ·Fn16019(SB),$160-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a4;Z	K,a3;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),L;T	L,G;v	a0;C$1,L;S	a8;a0:N	G,a1;C	l,L;S	a8;a1:N	L,a2;C	l,L;S	a8;a2:C	G,M;S	a6;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:E$1,G,G;E$1,L,L;a6:D	G,Q;j(J)(Q),Q;D	L,U;j(J)(U),U;T	Q,U;v	a7;N	Q,a5;C	M,G;C$1,L;S	a8;a7:C	M,G;C	l,L;a8:
C	F,m+0(FP)
A	K,l1+12(FP)
Z	L,ab;E$40,H,L;D	L,L;A(J)(L),L;N	L,a9;C	l,L;S	bv;a9:E$4,L,M;D	M,M;A(J)(M),M;N	M,aa;C	l,L;S	bv;aa:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	K,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,bi;E$1,K,O;S	bx;ab:E$48,H,L;D	L,L;A(J)(L),L;N	L,ac;C$-1,M;S	ad;ac:E$8,L,M;D	M,M;A(J)(M),M;ad:T$2,M;Ar	ai;N	G,ae;C$9582942,G;ae:N	L,af;C$81,O;C	l,G;S	aw;af:N	G,ag;C$81,O;C	l,G;S	aw;ag:E$4,L,M;D	M,M;A(J)(M),M;N	M,ah;C$81,O;C	l,G;S	aw;ah:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	G,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,aj;E$1,G,O;S	bh;ai:C	l,F
A F,r0+24(FP)
g(f)
aj:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	W,Q,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,ak;C	l,G;S	aw;ak:A	L,124a;A	U,120a;A	Q,116a;A	M,140a;A	Y,112a;A	G,72a;C	l,H;S	am;al:C	V,R;C	c,H;am:AN$-2147483648,Q,V;T	V,R;v	aq;A	W,80a;A	H,136a;E$4,W,R;D	R,R;E$12,L,V;D	V,V;A(J)(R),R;A(J)(V),V;Z	V,an;T	R,G;v	an;E$8,W,V;D	V,V;A(J)(V),V;N	V,an;E$12,W,V;D	V,V;A(J)(V),V;Z	V,av;an:C	R,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,ao;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	124a,L;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;A	80a,W;S	aq;ao:A	80a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,ap;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;S	aq;ap:E$12,L,M;D	M,M;A(J)(M),M;Z	M,au;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;aq:E	H,Y,R;E$1,R,V;AS	M,V;AA	ar;E$20,W,W;S	as;ar:C	U,W;as:D	W,V;A(J)(V),V;Z	V,at;E$1,H,c;X	V,R,R;E$1,R,R;r	M,R,R;T	c,R;AJ	al;C	l,G;S	aw;at:C	l,G;S	aw;au:C	G,F
A	l1+12(FP),K
C$81,O;C	L,W;av:E$16,W,G;D	G,G;A(J)(G),G;aw:Z	G,az;E$52,G,G;D	G,G;A(J)(G),G;E$40,G,G;D	G,G;A(J)(G),G;Z	G,ay;E$4,G,L;D	L,L;A(J)(L),L;Z	L,ax;E$16,G,M;D	M,M;A(J)(M),M;D	K,Q;j(J)(Q),Q;C$15104,U;s	M,U,U;AI$17,M,M;Z	Q,b1;E$1,K,Y;S	bf;ax:C	l,F;S	b0;ay:C	l,F;S	b0;az:C	l,F;b0:
A F,r0+24(FP)
g(f)
b1:D	G,Q;A(J)(Q),Q;AM	U,O,Y;E	U<<3,U,U;E	M,U,M;X$1,L,L;AI$25,M,M;E	M<<2,M,M;E	M,Y,M;AI$25,M,M;E	M<<2,M,M;s	M,Y,U;AI$18,M,Y;E	Y,U,U;s	M,U,M;AI$6,U,Y;E	Y,M,M;s	U,M,U;AI$27,M,Y;E	Y,U,U;s	U,M,M;AI$8,U,U;E	U,M,M;r	M,L,U;AV$2,U,Y;E	Y<<2,Y,Y;E	Y,Q,Y;D	Y,O;A(J)(O),O;Z	O,b2;A	G,64a;A	Q,92a;A	M,88a;A	L,132a;A	U,84a;C	l,H;S	b4;b2:C	l,F;S	b0;b3:C	W,O;C	R,H;b4:AN$-2147483648,M,W;T	W,O;v	b8;A	Y,76a;A	H,128a;E$4,Y,O;D	O,O;E$12,G,W;D	W,W;A(J)(O),O;A(J)(W),W;Z	W,b5;T	O,K;v	b5;E$8,Y,W;D	W,W;A(J)(W),W;N	W,b5;E$12,Y,W;D	W,W;A(J)(W),W;Z	W,bc;b5:C	O,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,b6;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	132a,L;A	88a,M;A	92a,Q;A	84a,U;A	76a,Y;S	b8;b6:A	76a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,b7;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;S	b8;b7:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bd;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;b8:E	H,U,O;E$1,O,W;AS	L,W;AA	b9;E$20,Y,Y;S	ba;b9:C	Q,Y;ba:D	Y,W;A(J)(W),W;Z	W,bb;E$1,H,R;X	W,O,O;E$1,O,O;r	L,O,O;T	R,O;AJ	b3;C	l,F;S	b0;bb:C	l,F;S	b0;bc:C	Y,L;bd:E$16,L,H;D	H,H;A(J)(H),F;S	b0;be:E$1,Y,Y;C	U,H;C	Q,U;C	H,Q;bf:r$255,Q,Q;E	U,Q,Q;E	Q<<3,Q,Q;E	M,Q,M;D	Y,U;j(J)(U),U;AI$25,M,M;E	M<<2,M,M;N	U,be;C	Q,U;S	b1;bg:E$1,O,O;C	Y,H;C	U,Y;C	H,U;bh:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bg;C	U,Y;S	aj;bi:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	Q,W,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,bj;C	l,L;S	bv;bj:
A	H,l0+8(FP)
A	G,l2+16(FP)
A	L,68a;A	U,108a;A	Q,104a;A	M,148a;A	Y,100a;C	l,V;S	bl;bk:C	c,R;bl:AN$-2147483648,Q,c;T	c,R;v	bp;A	W,96a;A	V,144a;E$4,W,R;D	R,R;E$12,L,c;D	c,c;A(J)(R),R;A(J)(c),c;Z	c,bm;T	R,K;v	bm;E$8,W,c;D	c,c;A(J)(c),c;N	c,bm;E$12,W,c;D	c,c;A(J)(c),c;Z	c,bu;bm:C	R,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,bn;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	68a,L;A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;A	96a,W;A	144a,V;S	bp;bn:A	96a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,bo;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;S	bp;bo:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bt;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;bp:E	V,Y,R;E$1,R,c;AS	M,c;AA	bq;E$20,W,W;S	br;bq:C	U,W;br:D	W,c;A(J)(c),c;Z	c,bs;E$1,V,V;X	c,R,R;E$1,R,R;r	M,R,R;T	V,R;AJ	bk;C	l,L;S	bv;bs:C	l,L;S	bv;bt:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C$81,O;C	L,W;bu:E$16,W,L;D	L,L;A(J)(L),L;bv:Z	L,ab;C	L,F;S	b0;bw:E$1,O,O;C	Y,W;C	U,Y;C	W,U;bx:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bw;C	U,Y;S	bi

TEXT ·Fn16034(SB),$160-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a4;Z	K,a3;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),L;T	L,G;v	a0;C$1,L;S	a8;a0:N	G,a1;C	l,L;S	a8;a1:N	L,a2;C	l,L;S	a8;a2:C	G,M;S	a6;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:E$1,G,G;E$1,L,L;a6:D	G,Q;j(J)(Q),Q;D	L,U;j(J)(U),U;T	Q,U;v	a7;N	Q,a5;C	M,G;C$1,L;S	a8;a7:C	M,G;C	l,L;a8:
C	F,m+0(FP)
A	K,l1+12(FP)
Z	L,ab;E$44,H,L;D	L,L;A(J)(L),L;N	L,a9;C	l,L;S	bv;a9:E$4,L,M;D	M,M;A(J)(M),M;N	M,aa;C	l,L;S	bv;aa:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	K,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,bi;E$1,K,O;S	bx;ab:E$48,H,L;D	L,L;A(J)(L),L;N	L,ac;C$-1,M;S	ad;ac:E$8,L,M;D	M,M;A(J)(M),M;ad:T$2,M;Ar	ai;N	G,ae;C$9582942,G;ae:N	L,af;C$81,O;C	l,G;S	aw;af:N	G,ag;C$81,O;C	l,G;S	aw;ag:E$4,L,M;D	M,M;A(J)(M),M;N	M,ah;C$81,O;C	l,G;S	aw;ah:E$16,L,Q;D	Q,Q;A(J)(Q),Q;D	G,U;j(J)(U),U;C$15104,Y;s	Q,Y,Y;AI$17,Q,Q;Z	U,aj;E$1,G,O;S	bh;ai:C	l,F
A F,r0+24(FP)
g(f)
aj:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	W,Q,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,ak;C	l,G;S	aw;ak:A	L,124a;A	U,120a;A	Q,116a;A	M,140a;A	Y,112a;A	G,72a;C	l,H;S	am;al:C	V,R;C	c,H;am:AN$-2147483648,Q,V;T	V,R;v	aq;A	W,80a;A	H,136a;E$4,W,R;D	R,R;E$12,L,V;D	V,V;A(J)(R),R;A(J)(V),V;Z	V,an;T	R,G;v	an;E$8,W,V;D	V,V;A(J)(V),V;N	V,an;E$12,W,V;D	V,V;A(J)(V),V;Z	V,av;an:C	R,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,ao;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	124a,L;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;A	80a,W;S	aq;ao:A	80a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,ap;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;S	aq;ap:E$12,L,M;D	M,M;A(J)(M),M;Z	M,au;C	G,F;A	136a,H
A	l1+12(FP),K
A	72a,G;A	140a,M;A	116a,Q;A	120a,U;A	112a,Y;C$81,O;C	L,W;A	124a,L;aq:E	H,Y,R;E$1,R,V;AS	M,V;AA	ar;E$20,W,W;S	as;ar:C	U,W;as:D	W,V;A(J)(V),V;Z	V,at;E$1,H,c;X	V,R,R;E$1,R,R;r	M,R,R;T	c,R;AJ	al;C	l,G;S	aw;at:C	l,G;S	aw;au:C	G,F
A	l1+12(FP),K
C$81,O;C	L,W;av:E$16,W,G;D	G,G;A(J)(G),G;aw:Z	G,az;E$52,G,G;D	G,G;A(J)(G),G;E$44,G,G;D	G,G;A(J)(G),G;Z	G,ay;E$4,G,L;D	L,L;A(J)(L),L;Z	L,ax;E$16,G,M;D	M,M;A(J)(M),M;D	K,Q;j(J)(Q),Q;C$15104,U;s	M,U,U;AI$17,M,M;Z	Q,b1;E$1,K,Y;S	bf;ax:C	l,F;S	b0;ay:C	l,F;S	b0;az:C	l,F;b0:
A F,r0+24(FP)
g(f)
b1:D	G,Q;A(J)(Q),Q;AM	U,O,Y;E	U<<3,U,U;E	M,U,M;X$1,L,L;AI$25,M,M;E	M<<2,M,M;E	M,Y,M;AI$25,M,M;E	M<<2,M,M;s	M,Y,U;AI$18,M,Y;E	Y,U,U;s	M,U,M;AI$6,U,Y;E	Y,M,M;s	U,M,U;AI$27,M,Y;E	Y,U,U;s	U,M,M;AI$8,U,U;E	U,M,M;r	M,L,U;AV$2,U,Y;E	Y<<2,Y,Y;E	Y,Q,Y;D	Y,O;A(J)(O),O;Z	O,b2;A	G,64a;A	Q,92a;A	M,88a;A	L,132a;A	U,84a;C	l,H;S	b4;b2:C	l,F;S	b0;b3:C	W,O;C	R,H;b4:AN$-2147483648,M,W;T	W,O;v	b8;A	Y,76a;A	H,128a;E$4,Y,O;D	O,O;E$12,G,W;D	W,W;A(J)(O),O;A(J)(W),W;Z	W,b5;T	O,K;v	b5;E$8,Y,W;D	W,W;A(J)(W),W;N	W,b5;E$12,Y,W;D	W,W;A(J)(W),W;Z	W,bc;b5:C	O,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,b6;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	132a,L;A	88a,M;A	92a,Q;A	84a,U;A	76a,Y;S	b8;b6:A	76a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,b7;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;S	b8;b7:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bd;C	G,F;A	128a,H
A	l1+12(FP),K
A	64a,G;A	88a,M;A	92a,Q;A	84a,U;C	L,Y;A	132a,L;b8:E	H,U,O;E$1,O,W;AS	L,W;AA	b9;E$20,Y,Y;S	ba;b9:C	Q,Y;ba:D	Y,W;A(J)(W),W;Z	W,bb;E$1,H,R;X	W,O,O;E$1,O,O;r	L,O,O;T	R,O;AJ	b3;C	l,F;S	b0;bb:C	l,F;S	b0;bc:C	Y,L;bd:E$16,L,H;D	H,H;A(J)(H),F;S	b0;be:E$1,Y,Y;C	U,H;C	Q,U;C	H,Q;bf:r$255,Q,Q;E	U,Q,Q;E	Q<<3,Q,Q;E	M,Q,M;D	Y,U;j(J)(U),U;AI$25,M,M;E	M<<2,M,M;N	U,be;C	Q,U;S	b1;bg:E$1,O,O;C	Y,H;C	U,Y;C	H,U;bh:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bg;C	U,Y;S	aj;bi:D	L,U;A(J)(U),U;C$81,O;AM	Y,O,W;E	Y<<3,Y,Y;E	Q,Y,Q;X$1,M,M;AI$25,Q,Q;E	Q<<2,Q,Q;E	Q,W,Q;AI$25,Q,Q;E	Q<<2,Q,Q;s	Q,W,Y;AI$18,Q,W;E	W,Y,Y;s	Q,Y,Q;AI$6,Y,W;E	W,Q,Q;s	Y,Q,Y;AI$27,Q,W;E	W,Y,Y;s	Y,Q,Q;AI$8,Y,Y;E	Y,Q,Q;r	Q,M,Y;AV$2,Y,W;E	W<<2,W,W;E	U,W,W;D	W,R;A(J)(R),R;N	R,bj;C	l,L;S	bv;bj:
A	H,l0+8(FP)
A	G,l2+16(FP)
A	L,68a;A	U,108a;A	Q,104a;A	M,148a;A	Y,100a;C	l,V;S	bl;bk:C	c,R;bl:AN$-2147483648,Q,c;T	c,R;v	bp;A	W,96a;A	V,144a;E$4,W,R;D	R,R;E$12,L,c;D	c,c;A(J)(R),R;A(J)(c),c;Z	c,bm;T	R,K;v	bm;E$8,W,c;D	c,c;A(J)(c),c;N	c,bm;E$12,W,c;D	c,c;A(J)(c),c;Z	c,bu;bm:C	R,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,bn;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	68a,L;A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;A	96a,W;A	144a,V;S	bp;bn:A	96a,L;E$8,L,M;D	M,M;A(J)(M),M;Z	M,bo;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;S	bp;bo:E$12,L,M;D	M,M;A(J)(M),M;Z	M,bt;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	148a,M;A	104a,Q;A	108a,U;A	100a,Y;C$81,O;C	L,W;A	144a,V;A	68a,L;bp:E	V,Y,R;E$1,R,c;AS	M,c;AA	bq;E$20,W,W;S	br;bq:C	U,W;br:D	W,c;A(J)(c),c;Z	c,bs;E$1,V,V;X	c,R,R;E$1,R,R;r	M,R,R;T	V,R;AJ	bk;C	l,L;S	bv;bs:C	l,L;S	bv;bt:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C$81,O;C	L,W;bu:E$16,W,L;D	L,L;A(J)(L),L;bv:Z	L,ab;C	L,F;S	b0;bw:E$1,O,O;C	Y,W;C	U,Y;C	W,U;bx:r$255,U,U;E	Y,U,U;E	U<<3,U,U;E	Q,U,Q;D	O,Y;j(J)(Y),Y;AI$25,Q,Q;E	Q<<2,Q,Q;N	Y,bw;C	U,Y;S	bi

TEXT ·Fn16163(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+784(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C(AD),K;C$48,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a1;A	F,68a;C	32(K),G;D	F,J;C	l,(G)(J);E$40,F,L;D	L,L;C	l,(G)(L);E$32,F,L;D	L,L;C	l,(G)(L);E$24,F,L;D	L,L;C	l,(G)(L);E$16,F,L;D	L,L;C	l,(G)(L);E$8,F,L;D	L,L;C	l,(G)(L);C$1,L;A	L,(G)(J);C	K,F
A	l0+8(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn16156(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;A	68a,H;E$4,H,J;D	J,J;A	F,(G)(J);N	F,a2;C	·_consts+56(SB),J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a4;E	G<<4,J,G;z(G),(F,AD);C	Ty3(SB),G;AC	G,F;v	a3;C(AD),G;C	K,F;P(G)
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	H,F
A F,r0+16(FP)
g(f)
a3:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);AT$0

TEXT ·Fn162(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;C	·_consts(SB),G;A(K)(G),H;Z	H,a0;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;a0:C	·_consts(SB),G;A	l,(K)(G);C	·_consts+8(SB),G;A(K)(G),H;Z	H,a1;D	H,G;A(K)(G),J;X$1,J,L;A	L,(K)(G);T$1,J;AA	a2;E$4,H,G;D	G,G;A(K)(G),G;C$-1008,J;AS	J,G;v	a1;C F,8a;A H,16a;P ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),K;a1:C	·_consts+8(SB),H;A	l,(K)(H);C	l,F
A F,r0+16(FP)
g(f)
a2:C F,8a;A H,16a;P ·gcasmFwdFn13596(SB)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),H;C	·_consts+8(SB),K;A	l,(H)(K);C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn16280(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$940,H,J;D	J,J;A(G)(J),L;E$276,L,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),M;Z	M,a0;E$12,M,Q;D	Q,Q;A(G)(Q),Q;A	Q,(G)(L);a0:Z	M,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,64a;S	a3;a1:
g(f)
a2:
A	l0+8(FP),H
a3:A	M,56a;E$8,M,L;D	L,L;A(G)(L),L;E$20,L,Q;D	Q,Q;A(G)(Q),Q;Z	Q,a4;E$24,L,Q;D	Q,Q;A(G)(Q),Q;Z	Q,a4;E$28,L,U;D	U,U;A(G)(U),U;E$2732,H,Y;D	Y,Y;A(G)(Y),Y;T	U,Y;AA	a4;E$4,Q,Q;D	Q,Q;A(G)(Q),G;z	56(F),(Q,Y);AC	Y,G;AJ	a8;E	G<<4,Q,G;z(G),(G,AD);C	Ty0(SB),Q;AC	Q,G;v	a7;A	L,60a;C(AD),K;C	U,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a6;A	60a,L;a4:C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn16928(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;A	56a,H;C F,8a;A H,16a;P ·gcasmFwdFn16305(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),G;C	64a,J;A(G)(J),L;E$276,L,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),M;Z	M,a5;E$12,M,Q;D	Q,Q;A(G)(Q),Q;A	Q,(G)(L);a5:N	M,a2;S	a1;a6:
g(f)
a7:C	G,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn16326(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;N	H,a0;C	l,F;S	a8;a0:C	32(F),J;D	H,L;A(J)(L),L;Z	L,a1;C	l,F;S	a8;a1:T$6,K;v	a2;E$1784,H,H;D	H,H;A(J)(H),H;E$8,H,H;D	H,H;A	G,(J)(H);S	a7;a2:X$7,K,L;T$7,L;Aa	a3;C	l,F;S	a8;a3:T$15,K;v	a4;E$944,H,H;D	H,H;A	G,(J)(H);S	a7;a4:T$56,K;v	a5;E$2084,H,H;D	H,H;A	G,(J)(H);S	a7;a5:T$79,K;AA	a6;C	l,F;S	a8;a6:E$2704,H,H;D	H,H;A	G,(J)(H);a7:C$1,F;a8:
A F,r0+24(FP)
g(f)

TEXT ·Fn16335(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	H,a0;C	l,F;S	aa;a0:C	32(F),G;D	H,J;A(G)(J),L;Z	L,a1;C	l,F;S	aa;a1:E$320,H,L;D	L,L;A(G)(L),G;N	G,a2;C	l,F;S	aa;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,64a;C	L,56a;E$2708,H,H;C F,8a;A H,16a;P ·gcasmFwdFn16669(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a8;Z	F,a3;C	l,F;S	aa;a3:C	32(K),G
A	l0+8(FP),H
E$2760,H,J;D	J,J;A(G)(J),J;Z	J,a4;C	l,F;S	aa;a4:
A	l1+12(FP),F
N	F,a7;C	64a,J;A(G)(J),J;Z	J,a5;C	l,G;S	a6;a5:E$128,H,J;D	J,J;A(G)(J),G;a6:Z	G,a7;C	l,F;S	aa;a7:C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn16897(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a9;a8:C	l,F
A F,r0+16(FP)
g(f)
a9:C	32(K),H;C	56a,K;A	l,(H)(K)
A	l0+8(FP),K
E$328,K,G;D	G,G;A(H)(G),J;E$1,J,J;A	J,(H)(G);E$324,K,K;D	K,K;A(H)(K),G;E$1,G,G;A	G,(H)(K);C$1,F;aa:
A F,r0+16(FP)
g(f)

TEXT ·Fn16509(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	H,a0;C	l,F;S	a5;a0:C	32(F),G;D	H,J;A(G)(J),G;Z	G,a1;C	l,F;S	a5;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn18558(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3
A	l0+8(FP),H
C	F,G;C	l,J
A	l1+12(FP),L
C	K,F;C$262151,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn16383(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a3;N	F,a2;C	M,F;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9133944,H;C$7788,K;C$8412400,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C$20,H;C$394,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a3;C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(M),K
A	l0+8(FP),G
E$1784,G,G;D	G,G;C	G,96a;A(K)(G),G;E$4,G,G;D	G,G;A(K)(G),H;C	M,F;C F,8a;A H,16a;P ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(K),H;C	96a,K;A(H)(K),K;E$4,K,K;D	K,K
A	l1+12(FP),G
A	G,(H)(K);C$1,F;a5:
A F,r0+16(FP)
g(f)

TEXT ·Fn1653(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),M;N	M,a1;E$16,H,M;D	M,M;A(J)(M),M;X$16,M,Q;D	Q,Q;A(J)(Q),Q;N	Q,a0;E$16,M,L;D	L,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),L;D	G,M;A	L,(J)(M);C	l,H;C$9202913,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;S	a2;a0:
A	K,l1+12(FP)
D	Q,G;A(J)(G),H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn15417(SB);A 24a,F
C	m+0(FP),G
C	32(G),J
A	l1+12(FP),L
E$8,L,M;D	M,M;C$4,Q;A	Q,(J)(M);D	L,L;A	F,M;C	M,(J)(L);C	G,J;S	a2;a1:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a3;C	H,J;a2:A	68a,F;A	F,80(J)
g(f)
a3:
g(f)

TEXT ·Fn16624(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;D	H,M;A(L)(M),M;N	M,a4;E$4,H,J;D	J,J;A(L)(J),M;Z	M,a3
A	G,l2+16(FP)
A	80(F),M;A	M,68a;X$16,M,Q;A	Q,80(F);A(L)(J),H;X$4,M,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18691(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;T$0,F;AZ	a0;A	68a,K;C	l,F;S	a2;a0:
A	l2+16(FP),F
N	F,a1;A	68a,K;C$1,F;S	a2;a1:C	32(J),H;A	68a,K;X$4,K,G;D	G,G;A(H)(G),G;D	F,L;A	G,(H)(L);C$1,F;a2:A	K,80(J)
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	M,H;C$64,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18464(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:
A F,r0+24(FP)
g(f)

TEXT ·Fn16676(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	aa;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$2720,H,G;D	G,G;A(J)(G),G;N	G,a1;C	l,H;S	a5;a1:E$2724,H,L;D	L,L;A(J)(L),M;N	M,a2;C	l,H;S	a5;a2:E$2728,H,M;D	M,M;E$36,H,Q;D	Q,Q;E$48,G,G;D	G,G;A(J)(G),G;z	56(F),(U,Y);A(J)(M),M;A(J)(Q),K;AC	Y,G;AJ	a9;E	G<<4,U,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	a8
C	F,m+0(FP)
A	H,l0+8(FP)
C	L,48a;C	Q,40a;C(AD),G;C	M,H;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G
A	l0+8(FP),J
E$2732,J,J;D	J,J;C	48a,L;A(G)(L),L;E$48,L,L;D	L,L;A(G)(L),L;z	56(F),(M,Q);A(G)(J),H;C	40a,J;A(G)(J),K;AC	Q,L;AJ	a7;E	L<<4,M,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	a6;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	G,F;C$1,H;a5:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:AT$0;S	aa

TEXT ·Fn16770(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$224,H,G;D	G,G;A(K)(G),G;C$4608,J;r	J,G,J;T$4096,J;v	a0;C$1530,K;S	a4;a0:E$60,H,J;D	J,J;A(K)(J),J;Z	J,a1;C$1,F;S	a7;a1:E$952,H,J;D	J,J;A(K)(J),J;N	J,a2;C$1,F;S	a7;a2:E$1896,H,J;D	J,J;A(K)(J),J;E$784,J,J;D	J,J;A(K)(J),K;D	G,G;s	G>>9,K,K;AW$0,K,a3;C$1,F;S	a7;a3:C$1539,K;a4:
C	F,m+0(FP)
A	K,84a;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9123030,H;A	84a,K;C$8567199,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5
A	l0+8(FP),H
C$40,K;C$104,G;C	l,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn16899(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	l,F;a7:
A F,r0+24(FP)
g(f)

TEXT ·Fn16872(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),G;E$2132,H,J;D	J,J;A(G)(J),L;Z	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,96a;C F,8a;A H,16a;P ·gcasmFwdFn16618(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a1;C	32(K),G;C	96a,J;a0:A	l,(G)(J);C$2,F
A F,r0+32(FP)
g(f)
a1:C	K,F
A	l1+12(FP),H
C$35,K;C$2,G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;Z	F,a2;C	J,F
A	l1+12(FP),H
C	l,K;C$2,G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;Z	F,a2;C$1,F;S	a5;a2:C	J,F;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9123752,H;C$1748,K;C$8512858,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3
A	l0+8(FP),H
C$80,K;C$786691,G;C	l,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn16899(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a4;a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C	l,F;a5:
A F,r0+32(FP)
g(f)

TEXT ·Fn16884(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),J;E$952,H,L;D	L,L;A(J)(L),J;Z	J,a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	K,H;C$41,K;C$2,G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a1;C	J,F
A	l1+12(FP),H
C$2,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18859(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a0;C	G,J;S	a1;a0:C	32(G),J
A	l0+8(FP),L
E$2256,L,L;D	L,L;A(J)(L),K;C	G,F
A	l1+12(FP),H
C$2,G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a1;C	J,F
A	l1+12(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn18860(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a4;C	K,J;a1:C	J,F;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9123752,H;C$2282,K;C$8805648,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
C$80,K;C$786691,G;C	l,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn16899(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C$1,F
A F,r0+32(FP)
g(f)
a5:C$2,F
A F,r0+32(FP)
g(f)

TEXT ·Fn17006(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;X$16,J,L;C	32(F),M;A	L,80(F);N	H,a0;C	l,H;S	a5;a0:E$4,H,L;D	L,L;A(M)(L),L;r$-257,L,L;T$10,L;AA	a1;C$-1,H;S	a5;a1:D	H,L;A(M)(L),L;T$4,L;Ag	a2;C$-1,H;S	a5;a2:
C	F,m+0(FP)
A	J,68a;X$8,J,J;C	H,K;C$10,G;C	J,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn16998(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;N	F,a3;C	J,F;A	68a,J;C$-1,H;S	a5;a3:C	32(J),H;A	68a,K;X$8,K,G;D	G,G;C(H)(G),H;C$2147483648,G;X	G,H,G;C$4294967296,L;Aw	L,G;AJ	a4;C$-1,H;a4:C	J,F;C	K,J;a5:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a6:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17038(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	H,a0;C$-1,F;S	a9;a0:N	K,a1;C$-1,F;S	a9;a1:C	32(F),J;D	H,L;A(J)(L),L;D	K,M;A(J)(M),M;T	L,M;AA	a2;C$-1,F;S	a9;a2:T$1,L;AA	aa;T$5,L;v	a3;C	l,F;S	a9;a3:T$6,L;v	a6;E$4,H,L;D	L,L;A(J)(L),L;E$4,K,M;D	M,M;A(J)(M),M;E$12,L,Q;D	Q,Q;A(J)(Q),G;E$12,M,Q;D	Q,Q;A(J)(Q),Q;X	Q,G,Q;N	Q,a5;N	G,a4;C	l,Q;S	a5;a4:E$16,L,L;D	L,L;A(J)(L),H;E$16,M,L;D	L,L;A(J)(L),K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F;C	F,Q;a5:C	Q,F
A F,r0+16(FP)
g(f)
a6:E$4,H,L;D	L,L;A(J)(L),L;E$4,K,M;D	M,M;A(J)(M),M;D	L,Q;A(J)(Q),G;D	M,Q;A(J)(Q),Q;X	Q,G,Q;Z	Q,a7;C	Q,F;S	a9;a7:Z	G,a8
C	F,m+0(FP)
A	L,68a;A	M,64a;E$8,L,L;D	L,L;A(J)(L),H;E$8,M,L;D	L,L;A(J)(L),K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F;N	F,a9
C	m+0(FP),H
C	32(H),J;A	68a,L;A	64a,M;a8:E$4,L,H;D	H,H;A(J)(H),H;E$4,M,K;D	K,K;A(J)(K),K;X	K,H,Q;C	Q,F;a9:
A F,r0+16(FP)
g(f)
aa:E$4,H,H;D	H,H;A(J)(H),H;E$4,K,K;D	K,K;A(J)(K),K;X	K,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1710(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$56,H,J;D	J,J;j(G)(J),J;E$48,H,L;N	J,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	L,76a;C	·_consts+72(SB),J;A(G)(J),K;C	L,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),Q;A	76a,U;D	U,U;C	U,80a;A(Q)(U),Q;X$16,Q,K
A	l0+8(FP),H
C	l,G;C	l,J;C	l,L;C$10399824,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn1672(SB)
C	m+0(FP),F
A	40(F),Q;N	Q,a1;C	32(F),K
A	l0+8(FP),G
E$16,G,G;D	G,G;A(K)(G),G;T$2,G;AA	a0;A	76a,L;C	K,G
A	l1+12(FP),K
S	a3;a0:C	80a,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(K),G
A	l1+12(FP),K
A	76a,L;a3:D	L,H;A(G)(H),H;D	H,J;A(G)(J),L;E$1,L,L;A	L,(G)(J);E$8,K,J;D	J,J;C$776,L;A	L,(G)(J);D	K,K;A	H,(G)(K);C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17266(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a4
C	F,m+0(FP)
C	32(F),J;E$40,H,L;D	L,L;E$24,H,M;D	M,M;A(J)(L),L;A	L,68a;A(J)(M),M;Z	M,a1;E$20,H,M;D	M,M;A(J)(M),M;Z	M,a1;Z	L,a1;D	L,K;E$29,H,G;D	G,G;j(J)(G),G;A(J)(K),H;AO$1,G,a0;E$4,H,K;D	K,K;A	l,(J)(K);a0:C F,8a;A H,16a;P ·gcasmFwdFn17401(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),J;A	68a,L;a1:E$4,L,L;D	L,L;A(J)(L),H;C$9126314,K;C$153,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9126314,K;C$154,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C$1,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17301(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,32a;C	K,F;C$32,H;Z H,gcasmdivs48;AQ$1,H;AA gcasmdivs48;BB H,F,F;B gcasmdivd48;gcasmdivs48:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd48:
A	l1+12(FP),K
AQ$31,K;AU	a0;C	l,L;S	a2;a0:
A	l0+8(FP),H
E$4,H,G;D	G,G;C	32a,J;A(J)(G),G;T	G,F;Ar	a1;C	l,L;S	a2;a1:D	H,H;A(J)(H),H;E	F<<2,H,L;D	L,L;A(J)(L),L;X	F<<5,K,K;Z	K,a2;D	L,L;A	K,M;r$31,M,M;E$1,F,Q;Al	M,L,L;T	Q,G;Ag	a2;E	Q<<2,H,H;D	H,H;A(J)(H),H;C$32,G;X	K,G,K;A	K,K;r$31,K,K;AV	K,H,H;A	H,H;A	L,K;AN	K,H,L;a2:C	L,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17334(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C$15359,G;T	G,H;Ag	a0;C$256,F;S	a4;a0:C$7679,G;T	G,H;Ag	a1;C$192,F;S	a4;a1:T$3071,H;Ag	a2;C$128,F;S	a4;a2:T$2047,H;Ag	a3;C$112,F;S	a4;a3:T$1024,H;Ar	a7;C$80,F;a4:AQ$1,K;AA	a6;T$160,K;Ar	a5;q$1,K,$31,H;T	H,F;AF	HI,H,F,F;S	a6;a5:C	l,F
A F,r0+16(FP)
g(f)
a6:
A F,r0+16(FP)
g(f)
a7:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17367(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;E$4,G,Q;D	Q,Q;A(M)(Q),Q;E$4,K,U;D	U,U;A(M)(U),U;E$24,J,Y;D	Y,Y;A(M)(Y),M;E	Q,U,Q;E	M,M,M;T	Q,M;AU	a0;C	l,F;S	aa;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn17286(SB)
C	m+0(FP),F
A	40(F),K;N	K,a9
A	l4+24(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn17288(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a9;N	F,a1;C	32(K),H;C	l,F;S	a5;a1:A	F,68a
A	l2+16(FP),G
A	l1+12(FP),L
T	L,G;v	a2;C	F,H
A	l4+24(FP),G
C	K,F;C	L,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17392(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a9;N	F,a4;C	32(J),H;C	l,F;S	a5;a2:C	F,H
A	l4+24(FP),J
C	K,F;C	L,K;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17382(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a9;N	F,a3;C	32(L),H;C	l,F;S	a5;a3:C	L,J;a4:C	J,F
A	l0+8(FP),H
A	68a,K
A	l3+20(FP),G
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17368(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a9;C	32(J),H;a5:
A	l4+24(FP),K
Z	K,aa;E$36,K,G;D	G,G;A(H)(G),J;N	J,a8;E$24,K,G;D	G,G;A(H)(G),J;X$1,J,J;A	J,(H)(G);E$32,K,G;D	G,G;A(H)(G),L;E$20,K,M;D	M,M;A(H)(M),M;E	J<<2,M,J;D	J,J;A(H)(J),J;T	L,J;AJ	ab;E$12,K,M;D	M,M;A(H)(M),Q;E	J,Q,U;X	L,U,U;A	U,(H)(M);X$1,Q,M;r$15,M,M;X	J,L,Q;AO$0,Q,a7;X$1,Q,Q;Z	M,a6;X$1,M,M;S	a7;a6:E$4,K,U;D	U,U;A(H)(U),Y;E$320,Y,Y;D	Y,Y;A(H)(Y),Y;A	Y,(H)(U);C$15,M;a7:E$1,J,U;T	U,L;v	ad;S	ab;a8:X$1,J,K;A	K,(H)(G);S	aa;a9:C	l,F
A F,r0+32(FP)
g(f)
aa:
A F,r0+32(FP)
g(f)
ab:E$40,K,K;D	K,K;A	l,(H)(K);A	J,(H)(G);S	aa;ac:X$2,Q,Q;C	L,M;ad:N	M,ae;E$4,K,L;D	L,L;A(H)(L),M;E$320,M,M;D	M,M;A(H)(M),M;A	M,(H)(L);C$15,L;S	af;ae:X$1,M,L;af:Z	L,ag;X$1,L,L;S	ah;ag:E$4,K,M;D	M,M;A(H)(M),U;E$320,U,U;D	U,U;A(H)(U),U;A	U,(H)(M);C$15,L;ah:T$2,Q;v	ac;S	ab

TEXT ·Fn17399(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,H,J;D	J,J;A(G)(J),L;Z	L,a3;Z	K,a2;D	H,M;A(G)(M),Q;T$0,L;Ag	a1;T$4,L;Aq	a0;D	K,U;C	l,Y;S	ae;a0:C	l,U;S	a7;a1:C	l,K;S	a4;a2:A	l,(G)(J);E$12,H,H;D	H,H;A	l,(G)(H);C$1,F
A F,r0+16(FP)
g(f)
a3:C$1,F
A F,r0+16(FP)
g(f)
a4:Z	K,a3
C	F,m+0(FP)
C	J,80a;C	M,72a;A	K,68a;A(G)(J),G;E$1,G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17313(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;Z	F,a5;C	32(G),H;C	80a,K;A(H)(K),G;E$1,G,J;A	J,(H)(K);C	72a,K;A(H)(K),K;E	G<<2,K,K;D	K,K;A	68a,G;A	G,(H)(K);S	a3;a5:C	l,F
A F,r0+16(FP)
g(f)
a6:C	l,F
A F,r0+16(FP)
g(f)
a7:D	K,Y;C	L,K;C	l,O;S	a9;a8:E$4,O,O;C	R,L;a9:E	O,Q,W;D	W,R;D(G)(R),V;Av	V,U,Y,U;A	U,(G)(R);Al$32,U,U;X$1,L,R;T$1,L;v	a8;T$4,K;Aq	aa;C	l,K;C	l,L;S	ac;aa:C	U,K;S	a4;ab:E$16,K,K;C	Q,U;ac:E	K,W,Q;E$4,Q,O;D	O,O;D(G)(O),V;Av	V,U,Y,U;A	U,(G)(O);Al$32,U,U;E$8,Q,O;D	O,O;D(G)(O),V;Av	V,U,Y,U;A	U,(G)(O);E$12,Q,O;D	O,O;D(G)(O),V;Al$32,U,U;Av	V,U,Y,U;A	U,(G)(O);E$16,Q,Q;D	Q,Q;D(G)(Q),O;Al$32,U,U;Av	O,U,Y,U;A	U,(G)(Q);Al$32,U,Q;E$4,L,L;T	L,R;v	ab;C	Q,U;S	aa;ad:C	O,L;ae:D	Q,O;D(G)(O),W;Av	W,Y,U,Y;A	Y,(G)(O);E$4,Q,O;D	O,O;D(G)(O),W;Al$32,Y,Y;Av	W,Y,U,Y;A	Y,(G)(O);E$8,Q,O;Al$32,Y,Y;D	O,O;D(G)(O),W;Av	W,Y,U,Y;A	Y,(G)(O);Al$32,Y,Y;E$12,Q,O;D	O,O;D(G)(O),W;Av	W,Y,U,Y;A	Y,(G)(O);Al$32,Y,Y;E$16,Q,Q;X$4,L,O;T$4,O;AJ	ad;T$4,L;AA	af;C	Y,U;C	O,L;S	a7;af:C	Y,U;S	aa

TEXT ·Fn17457(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;C$64,H;C$9135497,K;C$101,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a0;C	l,K;S	a1;a0:A	F,68a;C	J,F;C$20,H;C$9135497,K;C$121,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;C	32(J),L;A	68a,H;E$4,H,M;D	M,M;A	F,(L)(M);Z	F,a2;E$24,H,K;D	K,K;C$17179869184,G;C	G,(L)(K);E$8,H,K;D	K,K;C$20,G;A	G,(L)(K);D	H,K;A	l,(L)(K)
A	l0+8(FP),K
E$40,K,G;D	G,G;A	H,(L)(G);E$20,K,H;D	H,H;C$1,K;A	K,(L)(H);a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	J,F;C$9135497,K;C$106,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn17479(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),J;A	80(F),L;A	L,96a;X$32,L,M;A	M,100a;A	M,80(F);X$16,L,M;D	M,M;C$9212818,Q;A	Q,(J)(M);X$16,L,G;C$9822792,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;AO$31,F,a0;C	l,H;S	a4;a0:C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
C$24145020,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn17465(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a2;N	F,a1;C	M,J;C	l,H;S	a4;a1:C	32(M),J;A	100a,G;D	G,L;C$9212818,Q;A	Q,(J)(L);C	M,F
A	l0+8(FP),H
C$9822812,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:MVN	F,H;q$31,H,$1,H;a4:A	96a,K;A	K,80(J);C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn17492(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,88a;X$16,J,L;C	32(F),M;A	L,80(F);N	H,a1
A	K,l1+12(FP)
A	L,92a;X$32,J,L;A	L,80(F);X$24,J,L;D	L,L;C	L,96a;C	l,(M)(L);X$24,J,G;C	l,H;C$1000000000,K;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),F
C	32(F),J;C	96a,L;C(J)(L),L;Al$1,L,L;A	88a,M;X$8,M,Q;C$-8543223759426509416,U;BE	U,L,L;T$8,M;AA	a0;D	Q,G;Al$28,L,L;C	L,(J)(G);a0:A	92a,G;A	G,80(F)
A	l1+12(FP),K
E$40,K,G;D	G,G;C	l,(J)(G);E$32,K,G;D	G,G;C	l,(J)(G);E$24,K,G;D	G,G;C	l,(J)(G);E$16,K,G;D	G,G;C	l,(J)(G);E$8,K,G;D	G,G;C	l,(J)(G);D	K,G;C	l,(J)(G);D	Q,G;C(J)(G),H;STP(F,H),8a;A K,24a;P ·gcasmFwdFn17482(SB);A 32a,F;T$0,F
A	l1+12(FP),G
AF	NE,G,l,G;T$0,G;AK	NE,G;S	a2;a1:C	H,G;C	K,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17490(SB);A 24a,F;C	F,G;a2:A	88a,H
C	m+0(FP),K
A	H,80(K);C	G,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1759(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$24,H,G;D	G,G;C	G,64a;A(K)(G),G;E$16,H,J;D	J,J;A(K)(J),K;MVN	K,K;q$30,K,$1,K;X	K,G,K;AV$4,K,K;E$88,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;E$32,F,J;E$24,F,L;D	L,L;E$16,F,M;E$8,F,Q;D	Q,Q;D	F,U;D	J,J;C	l,(G)(J);C	l,(G)(L);D	M,L;C	l,(G)(L);C	l,(G)(Q);A	l,(G)(Q);C	l,(G)(U);C$27974512,M;A	M,(G)(J);C$1,J;u	J,(G)(L);E$40,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),H;A	60a,K;E$64,K,G;D	G,G;A	l,(H)(G);C	64a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),J
E$19,J,L;D	L,L;j(H)(L),L;AO$1,L,a0;E$216,J,L;D	L,L;A(H)(L),L;N	L,a1;a0:E$32,J,L;S	a2;a1:C	·_consts+80(SB),M;A(H)(M),M;E	L,M,M;D	M,M;A(H)(M),L;a2:D	L,L;A(H)(L),L;D	J,J;j(H)(J),J;E$72,K,K;E	G<<4,L,M;T$1,J;v	ab;r$3,G,J;N	J,a9;S	a5;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:A	56a,F
A F,r0+16(FP)
g(f)
a5:X$1,G,G;r$268435455,G,G;T$3,G;AJ	a7;S	a4;a6:E$64,K,K;C	G,L;a7:E$8,L,G;D	G,G;C(H)(G),G;E$8,K,J;D	J,J;C	G,(H)(J);D	L,G;C(H)(G),G;D	K,J;C	G,(H)(J);E$24,L,G;D	G,G;C(H)(G),G;E$24,K,J;D	J,J;C	G,(H)(J);E$16,L,G;D	G,G;C(H)(G),G;E$16,K,J;D	J,J;C	G,(H)(J);E$40,L,G;D	G,G;C(H)(G),G;E$40,K,J;D	J,J;C	G,(H)(J);E$32,L,G;D	G,G;C(H)(G),G;E$32,K,J;D	J,J;C	G,(H)(J);E$48,L,G;D	G,G;C(H)(G),G;E$48,K,J;D	J,J;C	G,(H)(J);E$56,L,G;D	G,G;C(H)(G),G;E$56,K,J;D	J,J;C	G,(H)(J);E$64,L,G;T	G,M;v	a6;S	a4;a8:X$1,J,J;a9:E$8,L,Q;D	Q,Q;C(H)(Q),Q;E$8,K,U;D	U,U;C	Q,(H)(U);D	L,Q;C(H)(Q),Q;D	K,U;C	Q,(H)(U);E$16,K,K;E$16,L,L;T$1,J;v	a8;S	a5;aa:E$16,K,K;C	G,L;ab:E$4,L,G;D	G,G;A(H)(G),G;D	L,J;A(H)(J),J;E$8,L,Q;D	Q,Q;A(H)(Q),Q;E$8,K,U;D	U,U;A	Q,(H)(U);E$4,K,U;D	U,U;A	G,(H)(U);D	K,G;A	J,(H)(G);AS$65280,Q;AA	ac;D	J,G;A(H)(G),J;E$1,J,J;A	J,(H)(G);ac:E$12,L,G;D	G,G;A(H)(G),G;E$12,K,J;D	J,J;A	G,(H)(J);E$16,L,G;T	G,M;v	aa;S	a4

TEXT ·Fn17607(SB),$80-8
I
C m+0(FP),F
u(F),AP;C$8722716,H;C$11114,K;C$11115,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$8722676,H;C$11120,K;C$11121,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$8722689,H;C$11326,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$8865102,H;C$11128,K;C$11129,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$8556888,H;C$11655,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$8773743,H;C$11859,K;C$11860,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17612(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a1;a0:
g(f)
a1:C	32(J),F;C	·_consts+792(SB),H;C$1,K;u	K,(F)(H)
g(f)

TEXT ·Fn17748(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$8,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn17763(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),K;C	K,96a;E$7,F,F;C$8,H;Z H,gcasmdivs88;AQ$1,H;AA gcasmdivs88;BB H,F,F;B gcasmdivd88;gcasmdivs88:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd88:
A	l0+8(FP),K
E$16,K,K;D	K,K;C	96a,G;A(G)(K),H;N	H,a0;C	l,F;S	a6;a0:
A	l1+12(FP),K
Z	K,a7
A	l2+16(FP),M
T	M,F;Af	a1;C	l,F;S	a6;a1:AO$31,F,a2;C$-1,H;S	a3;a2:A	F,92a;C	F,G;C	l,J;C$1,L
C	m+0(FP),F
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn17320(SB);A 40a,F;C	F,H;A	92a,F;a3:AQ$1,H;v	a6
C	m+0(FP),F
C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;C$9118823,H;C$945,K;C$8517734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C$16,H;C$100,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	l,F;a6:
A F,r0+24(FP)
g(f)
a7:
A F,r0+24(FP)
g(f)

TEXT ·Fn17785(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a4;C	32(F),G;D	H,J;A(G)(J),J;E$4,J,J;D	J,J;A(G)(J),J;T$407,J;v	a1;E$44,H,J;D	J,J;A(G)(J),J;Z	J,a1;E$48,H,J;D	J,J;A(G)(J),J;Z	J,a1;E$52,H,H;D	H,H;A(G)(H),H;N	H,a1;Z	K,a0;D	K,H;A	J,(G)(H);a0:C$1,F
A F,r0+16(FP)
g(f)
a1:
C	F,m+0(FP)
C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9134136,H;C$1383,K;C$8573579,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C$16,H;C$786689,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1781(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;Z	J,a2
A	J,l3+20(FP)
C	J,H;C$8792038,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;N	F,a0
C	m+0(FP),F
A	l1+12(FP),H
C$8994066,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;Z	F,a0
C	m+0(FP),H
C	32(H),H;S	a6;a0:
C	m+0(FP),F
A	l3+20(FP),H
C$8565601,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;A	F,68a
C	m+0(FP),F
A	l1+12(FP),H
C$9437078,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;A	68a,G;T$0,G;AK	EQ,G;T$0,F;AK	EQ,J;s	J,G,G;Z	G,a1
C	m+0(FP),K
C	32(K),H;S	a6;a1:
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l3+20(FP),J
a2:C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn15353(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a4;Z	F,a3;C	32(J),H;C	l,K;S	a7;a3:C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn1780(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	32(G),H;Z	F,a6;C	l,K;S	a7;a6:C$14,K;C	l,F;a7:
A	l2+16(FP),G
D	G,G;A	K,(H)(G)
A F,r0+24(FP)
g(f)

TEXT ·Fn17886(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	G,G;A(J)(G),L;T$0,L;AZ	a2
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,64a;D	H,L;A(J)(L),L;N	L,a0;C	l,J;S	a1;a0:E$40,L,L;D	L,L;A(J)(L),J;a1:C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn18764(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;C	F,H;C	K,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn18763(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;C	32(G),H;C	64a,K;A	F,(H)(K);T$0,F;Ag	a6;C	F,L;C	H,J
A	l0+8(FP),H
S	a3;a2:Z	H,a4;a3:E$4,H,H;D	H,H;A(J)(H),H;T	H,L;AK	EQ,F
A F,r0+24(FP)
g(f)
a4:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9128999,H;C$494,K;C$8679105,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C$60,H;C$786690,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn17935(SB),$48-12
I
C m+0(FP),F
u(F),AP;C F,8a;P ·gcasmFwdFn17915(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;Z	F,a0;C	32(H),H;E$580,F,K;D	K,K;A(H)(K),K;E$576,F,G;D	G,G;A(H)(G),G;T	K,G;v	a3;C	l,F;S	a2;a0:C	l,F;S	a2;a1:C	l,F
A F,r0+8(FP)
g(f)
a2:
A F,r0+8(FP)
g(f)
a3:E	G<<2,F,J;E$64,J,J;D	J,J;A(H)(J),L;N	L,a6;T$0,G;AZ	a4;C$15,G;S	a5;a4:X$1,G,G;a5:T	K,G;v	a3;C	l,F;S	a2;a6:X$1,L,K;A	K,(H)(J);C$1,F;S	a2

TEXT ·Fn17967(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;C$8512,H;C$9133106,K;C$73,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a0;C	l,K;S	a1;a0:A	F,68a;C	J,F;C F,8a;P ·gcasmFwdFn18029(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),J;A	68a,L;E$20,L,M;D	M,M;A	F,(J)(M);Z	F,a2;E$16,L,H;D	H,H;C$1,K;A	K,(J)(H);E$8,L,H;D	H,H;A	K,(J)(H);E$320,L,H;E$28,L,G;D	G,G;A	H,(J)(G);E$24,L,G;D	G,G;A	H,(J)(G)
A	l0+8(FP),H
E$40,H,G;D	G,G;A	L,(J)(G);E$20,H,H;D	H,H;A	K,(J)(H);a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	H,F;C	L,H;C$9133106,K;C$78,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1798(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;E$16,H,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K
A	l0+8(FP),H
E$72,H,G;D	G,G;A(K)(G),J;Z	J,a1;C	G,48a;E$20,J,L;D	L,L;A(K)(L),L;Z	L,a2;E$16,J,J;D	J,J;A(K)(J),J;AV$5,L,L;S	a4;a0:
g(f)
a1:C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a0
g(f)
a2:C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K;C	48a,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11459(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
S	a1;a3:X$32,L,L;E$32,J,J;a4:E$8,J,M;D	M,M;j(K)(M),M;Z	M,a5;A	J,44a;A	L,40a;D	J,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn15359(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K
A	l0+8(FP),H
C	48a,G;A	44a,J;A	40a,L;a5:T$32,L;v	a3;A(K)(G),J;S	a2

TEXT ·Fn1817(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;C	K,80a;A(G)(K),K;A	K,76a;E$16,K,J;D	J,J;A(G)(J),G;A	G,72a;E$20,K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	72a,K;T	K,F;v	a3
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),M
E$4,M,Q;D	Q,Q;A(L)(Q),Q;N	Q,a0;A	76a,K;S	a2;a0:E$8,Q,Q;D	Q,Q;A(L)(Q),U;AQ$1,U;v	a1;A	76a,K;S	a2;a1:E$1,U,U;A	U,(L)(Q);C	80a,Q;A(L)(Q),K;a2:D	M,M;A(L)(M),M;D	M,M;A(L)(M),H;E$20,K,J;C	l,K;C$8549002,G;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn1785(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a4;C	l,F
A F,r0+16(FP)
g(f)
a3:
C	m+0(FP),F
C$8582133,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13880(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C$-1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn1823(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$28,H,Q;D	Q,Q;E$27,H,U;D	U,U;j(M)(U),U;A(M)(Q),K;AO$3,U,a0;C$10,H;C	l,G;C	l,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3
g(f)
a0:
A	H,l0+8(FP)
A	K,100a;E$48,H,G;A	G,88a;T$0,K;AF	NE,G,l,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn1821(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;Z	F,a2;C	32(G),K
A	l0+8(FP),J
E$16,J,J;D	J,J;A(K)(J),K;X$80,K,H;A	H,96a;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn1813(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	100a,H;Z	H,a1;C	32(F),J;A	88a,K;S	a5;a1:A	96a,H;C F,8a;A H,16a;P ·gcasmFwdFn1822(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;a2:
g(f)
a3:
g(f)
a4:C	32(F),J;X$1,G,H;A	92a,G;E$16,G,K;a5:A	K,92a;A	H,84a;D	K,G;A(J)(G),K;A	96a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn13309(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a3;A	84a,G;T$1,G;v	a4;S	a1

TEXT ·Fn18298(SB),$272-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,68a;X$176,G,J;A	J,64a;A	J,80(F);X$80,G,H;A	H,72a;E$80,K,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18304(SB);A	68a,G;X$128,G,H;A	H,76a
C	m+0(FP),F
A	l1+12(FP),K
A	72a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18302(SB)
A	l1+12(FP),G
E$40,G,K
C	m+0(FP),F
A	64a,H;A	72a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18302(SB)
C	m+0(FP),G
C	32(G),J;A	68a,L;X$144,L,M;D	M,M;A(J)(M),M;X$148,L,Q;D	Q,Q;A(J)(Q),Q;X$152,L,U;D	U,U;A(J)(U),U;X$156,L,Y;D	Y,Y;A(J)(Y),Y;X$160,L,O;D	O,O;A(J)(O),O;X$164,L,W;D	W,W;A(J)(W),W;X$168,L,R;D	R,R;A(J)(R),R;X$172,L,V;D	V,V;A(J)(V),V;A	64a,c;D	c,c;A(J)(c),c;X$140,L,k;D	k,k;A(J)(k),k;C$19,n;AM	k,n,t;C$16777216,w;E	w,t,t;A	t,t;E	t->25,c,t;A	t,t;E	t->26,V,t;A	t,t;E	t->25,R,t;A	t,t;E	t->26,W,t;A	t,t;E	t->25,O,t;A	t,t;E	t->26,Y,t;A	t,t;E	t->25,U,t;A	t,t;E	t->26,Q,t;A	t,t;E	t->25,M,t;A	t,t;E	t->26,k,t;BD$25,t,$7,t;AL	n,c,t,c
A	l0+8(FP),t
D	t,AE;u	c,(J)(AE);q$16,c,$16,AE;E$2,t,AR;D	AR,AR;u	AE,(J)(AR);q$8,c,$24,AE;E$1,t,AR;D	AR,AR;u	AE,(J)(AR);A	c,AE;E	AE->26,V,V;q$14,V,$18,AE;E$5,t,AR;D	AR,AR;u	AE,(J)(AR);q$6,V,$26,AE;E$4,t,AR;D	AR,AR;u	AE,(J)(AR);q$24,c,$2,c;AN	V<<2,c,c;E$3,t,AE;D	AE,AE;u	c,(J)(AE);A	V,c;E	c->25,R,R;q$13,R,$19,c;E$8,t,AE;D	AE,AE;u	c,(J)(AE);q$5,R,$27,c;E$7,t,AE;D	AE,AE;u	c,(J)(AE);r$29360128,V,V;q$22,V,$10,V;AN	R<<3,V,V;E$6,t,c;D	c,c;u	V,(J)(c);A	R,V;E	V->26,W,W;q$11,W,$21,V;E$11,t,c;D	c,c;u	V,(J)(c);q$3,W,$29,V;E$10,t,c;D	c,c;u	V,(J)(c);r$65011712,R,R;q$21,R,$11,R;AN	W<<5,R,R;E$9,t,V;D	V,V;u	R,(J)(V);A	W,R;E	R->25,O,O;q$18,O,$14,R;E$15,t,V;D	V,V;u	R,(J)(V);q$10,O,$22,R;E$14,t,V;D	V,V;u	R,(J)(V);q$2,O,$30,R;E$13,t,V;D	V,V;u	R,(J)(V);A	O,R;E	R->26,Y,Y;E$16,t,R;D	R,R;u	Y,(J)(R);r$33030144,W,W;q$19,W,$13,W;AN	O<<6,W,O;E$12,t,W;D	W,W;u	O,(J)(W);q$16,Y,$16,O;E$18,t,W;D	W,W;u	O,(J)(W);q$8,Y,$24,O;E$17,t,W;D	W,W;u	O,(J)(W);A	Y,O;E	O->25,U,U;q$15,U,$17,O;E$21,t,W;D	W,W;u	O,(J)(W);q$7,U,$25,O;E$20,t,W;D	W,W;u	O,(J)(W);q$24,Y,$1,Y;AN	U<<1,Y,Y;E$19,t,O;D	O,O;u	Y,(J)(O);A	U,Y;E	Y->26,Q,Q;q$13,Q,$19,Y;E$24,t,O;D	O,O;u	Y,(J)(O);q$5,Q,$27,Y;E$23,t,O;D	O,O;u	Y,(J)(O);r$58720256,U,U;q$23,U,$9,U;AN	Q<<3,U,U;E$22,t,Y;D	Y,Y;u	U,(J)(Y);A	Q,U;E	U->25,M,M;q$12,M,$20,U;E$27,t,Y;D	Y,Y;u	U,(J)(Y);q$4,M,$28,U;E$26,t,Y;D	Y,Y;u	U,(J)(Y);r$31457280,Q,Q;q$21,Q,$11,Q;AN	M<<4,Q,Q;E$25,t,U;D	U,U;u	Q,(J)(U);A	M,Q;E	Q->26,k,Q;q$10,Q,$22,U;E$30,t,Y;D	Y,Y;u	U,(J)(Y);q$2,Q,$30,U;E$29,t,Y;D	Y,Y;u	U,(J)(Y);r$33292288,Q,U;q$18,U,$14,U;r$66060288,M,M;q$20,M,$12,M;AN	Q<<6,M,M;E$28,t,Q;D	Q,Q;X$32,L,Y;X$96,L,O;D	O,O;X$100,L,W;D	W,W;X$104,L,R;D	R,R;X$108,L,V;D	V,V;X$112,L,c;D	c,c;X$116,L,k;D	k,k;X$120,L,AE;D	AE,AE;X$124,L,AR;D	AR,AR;A	76a,AY;D	AY,AY;X$92,L,Ak;D	Ak,Ak;D	Y,Y;X$30,L,Aj;D	Aj,Aj;X$31,L,Ad;D	Ad,Ad;X$27,L,AD;D	AD,AD;X$28,L,f;D	f,f;X$29,L,F;D	F,F;X$24,L,H;D	H,H;X$25,L,K;D	K,K;X$26,L,G;D	G,G;C	G,256a;X$21,L,G;D	G,G;C	G,248a;X$22,L,G;D	G,G;C	G,240a;X$23,L,G;D	G,G;C	G,232a;X$17,L,G;D	G,G;C	G,224a;X$18,L,G;D	G,G;C	G,216a;X$19,L,G;D	G,G;C	G,208a;X$16,L,G;D	G,G;C	G,200a;X$20,L,G;D	G,G;C	G,192a;X$14,L,G;D	G,G;C	G,184a;X$15,L,G;D	G,G;C	G,176a;X$11,L,G;D	G,G;C	G,168a;X$12,L,G;D	G,G;C	G,160a;X$13,L,G;D	G,G;C	G,152a;X$8,L,G;D	G,G;C	G,144a;X$9,L,G;D	G,G;C	G,136a;X$10,L,G;D	G,G;C	G,128a;X$5,L,G;D	G,G;C	G,120a;X$6,L,G;D	G,G;C	G,112a;X$7,L,G;D	G,G;C	G,104a;X$2,L,G;D	G,G;C	G,96a;X$3,L,G;D	G,G;C	G,88a;X$1,L,G;D	G,G;C	G,80a;X$4,L,G;D	G,G;X$32,L,L;D	L,L;E$31,t,t;D	t,t;u	U,(J)(t);u	M,(J)(Q);A(J)(O),M;A(J)(W),Q;A(J)(R),U;A(J)(V),O;A(J)(c),W;A(J)(k),R;A(J)(AE),V;A(J)(AR),c;A(J)(AY),k;A(J)(Ak),AE;AM	n,AE,AR;E	w,AR,w;A	w,w;E	w->25,k,w;A	w,w;E	w->26,c,w;A	w,w;E	w->25,V,w;A	w,w;E	w->26,R,w;A	w,w;E	w->25,W,w;A	w,w;E	w->26,O,w;A	w,w;E	w->25,U,w;A	w,w;E	w->26,Q,w;A	w,w;E	w->25,M,w;A	w,w;E	w->26,AE,w;BD$25,w,$7,w;AL	n,k,w,k;u	k,(J)(Y);q$16,k,$16,Y;u	Y,(J)(Aj);q$8,k,$24,Y;u	Y,(J)(Ad);A	k,Y;E	Y->26,c,Y;q$14,Y,$18,c;u	c,(J)(AD);q$6,Y,$26,c;u	c,(J)(f);q$24,k,$2,c;AN	Y<<2,c,c;u	c,(J)(F);A	Y,c;E	c->25,V,V;q$13,V,$19,c;u	c,(J)(H);q$5,V,$27,c;u	c,(J)(K);r$29360128,Y,Y;q$22,Y,$10,Y;AN	V<<3,Y,Y;C	256a,c;u	Y,(J)(c);A	V,Y;E	Y->26,R,Y;q$11,Y,$21,R;C	248a,c;u	R,(J)(c);q$3,Y,$29,R;C	240a,c;u	R,(J)(c);r$65011712,V,R;q$21,R,$11,R;AN	Y<<5,R,R;C	232a,V;u	R,(J)(V);A	Y,R;E	R->25,W,W;q$18,W,$14,R;C	224a,V;u	R,(J)(V);q$10,W,$22,R;C	216a,V;u	R,(J)(V);q$2,W,$30,R;C	208a,V;u	R,(J)(V);A	W,R;E	R->26,O,O;C	200a,R;u	O,(J)(R);r$33030144,Y,Y;q$19,Y,$13,Y;AN	W<<6,Y,Y;C	192a,W;u	Y,(J)(W);q$16,O,$16,Y;C	184a,W;u	Y,(J)(W);q$8,O,$24,Y;C	176a,W;u	Y,(J)(W);A	O,Y;E	Y->25,U,U;q$15,U,$17,Y;C	168a,W;u	Y,(J)(W);q$7,U,$25,Y;C	160a,W;u	Y,(J)(W);q$24,O,$1,Y;AN	U<<1,Y,Y;C	152a,O;u	Y,(J)(O);A	U,Y;E	Y->26,Q,Q;q$13,Q,$19,Y;C	144a,O;u	Y,(J)(O);q$5,Q,$27,Y;C	136a,O;u	Y,(J)(O);r$58720256,U,U;q$23,U,$9,U;AN	Q<<3,U,U;C	128a,Y;u	U,(J)(Y);A	Q,U;E	U->25,M,M;q$12,M,$20,U;C	120a,Y;u	U,(J)(Y);q$4,M,$28,U;C	112a,Y;u	U,(J)(Y);r$31457280,Q,Q;q$21,Q,$11,Q;AN	M<<4,Q,Q;C	104a,U;u	Q,(J)(U);A	M,Q;E	Q->26,AE,Q;q$10,Q,$22,U;C	96a,Y;u	U,(J)(Y);q$2,Q,$30,U;C	88a,Y;u	U,(J)(Y);r$33292288,Q,U;q$18,U,$14,U;C	80a,Y;u	U,(J)(Y);r$66060288,M,M;q$20,M,$12,M;AN	Q<<6,M,M;u	M,(J)(G);j(J)(t),G;j(J)(L),L;s	L<<7,G,G;u	G,(J)(t);A	68a,G
C	m+0(FP),J
A	G,80(J)
g(f)

TEXT ·Fn18351(SB),$128-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),U;X$16,U,Y;C	32(F),O;A	Y,80(F);T$4,U;AA	a0;X$4,U,Y;E$4,K,W;D	W,W;A(O)(W),W;E$8,W,R;D	R,R;A(O)(R),R;D	Y,Y;A	R,(O)(Y);D	W,Y;A(O)(Y),Y;X$8,U,W;D	W,W;A	Y,(O)(W);a0:T$12,U;AA	a1;X$12,U,Y;D	K,W;A(O)(W),W;D	Y,Y;A	W,(O)(Y);a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	U,108a;X$12,U,Y;D	Y,Y;A(O)(Y),Y;X$4,U,W;D	W,W;A(O)(W),K;X$8,U,U;D	U,U;A(O)(U),G;E$8,H,U;D	U,U;C	U,112a;A(O)(U),U;D	U,U;A(O)(U),J;C	Y,H;C	l,L;C	l,M;C	l,Q;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;A Q,40a;P ·gcasmFwdFn18349(SB);A 48a,F
C	m+0(FP),U
A	40(U),Y;N	Y,a3;N	F,a2;C	l,F;S	a5;a2:C	32(U),J;C	112a,L;A(J)(L),L;D	L,L;A(J)(L),K
A	l0+8(FP),H
C	F,G;C	U,F;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	J,U;C$1,F;a5:A	108a,H;A	H,80(U)
A F,r0+16(FP)
g(f)

TEXT ·Fn18353(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$12,H,J;D	J,J;A(G)(J),J;Z	J,a5;E$12,K,K;D	K,K;A(G)(K),K;Z	K,a4;E$8,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;T$1034,H;v	a0;C$32,F;S	a3;a0:T$1035,H;v	a1;C$56,F;S	a3;a1:T$1087,H;v	a2;C$32,F;S	a3;a2:C$57,F;a3:C	l,H;C	l,L;S	a7;a4:C$-2,F;S	a6;a5:C$-2,F;a6:
A F,r0+16(FP)
g(f)
a7:E	J,H,M;E$9,M,Q;D	Q,Q;j(G)(Q),Q;E	K,H,U;E$9,U,Y;D	Y,Y;j(G)(Y),Y;E$10,M,M;D	M,M;j(G)(M),M;E$10,U,U;D	U,U;j(G)(U),U;s	Y,Q,Q;AN	Q,L,L;s	U,M,M;AN	M,L,L;E$2,H,H;r$-2,F,M;T	H,M;v	a7;AO$0,F,a8;E	J,H,J;E$9,J,J;D	J,J;j(G)(J),J;E	K,H,H;E$9,H,H;D	H,H;j(G)(H),H;s	H,J,H;AN	L,H,L;a8:T$0,L;AK	EQ,F;S	a6

TEXT ·Fn18393(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;C	32(F),M;T$65536,L;AU	a0;P Hp16(SB);S	a8;a0:X$32,J,J;A	J,80(F);N	H,a1;C	l,H;S	a4;a1:E$36,H,J;D	J,J;A(M)(J),J;N	J,a2;C$-1,H;S	a4;a2:
C	F,m+0(FP)
E$96,H,J;D	J,J;A(M)(J),J;Z	J,a3;z	56(F),(L,M);AC	M,J;AJ	a7;E	J<<4,L,J;z(J),(J,AD);C	Ty1(SB),H;AC	H,J;v	a6;C(AD),J;C	K,H;C	G,K;P(J)
C	m+0(FP),G
A	40(G),J;N	J,a5;C	F,H;C	G,F;S	a4;a3:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9123352,H;C$65,K;C$8636882,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C$6,H;C$197,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	L,F;C	l,H;a4:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn18394(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;C	32(F),M;T$65536,L;AU	a0;P Hp16(SB);S	a8;a0:X$32,J,J;A	J,80(F);N	H,a1;C	l,H;S	a4;a1:E$36,H,J;D	J,J;A(M)(J),J;N	J,a2;C$-1,H;S	a4;a2:
C	F,m+0(FP)
E$100,H,J;D	J,J;A(M)(J),J;Z	J,a3;z	56(F),(L,M);AC	M,J;AJ	a7;E	J<<4,L,J;z(J),(J,AD);C	Ty1(SB),H;AC	H,J;v	a6;C(AD),J;C	K,H;C	G,K;P(J)
C	m+0(FP),G
A	40(G),J;N	J,a5;C	F,H;C	G,F;S	a4;a3:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9123352,H;C$70,K;C$8636875,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C$6,H;C$198,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	L,F;C	l,H;a4:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn18473(SB),$96-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;C	G,80a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn19057(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;A	F,76a;C	F,H
A	l0+8(FP),G
C	K,F;C$1,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;Z	F,a3;C	32(J),K;C	80a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn19058(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	F,H
A	l0+8(FP),G
C	K,F;C$1,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;Z	F,a2;C	32(J),K
A	l0+8(FP),G
E$4,G,G;D	G,G;A(K)(G),H;Z	H,a1;C	80a,L;A(K)(L),K;T	H,K;AA	a1;C	G,80a;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn19057(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	F,H;A	76a,G;C	K,F;C$32769,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;Z	F,a1;C	32(J),K;C	80a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn19058(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	F,H;A	76a,G;C	K,F;C$32769,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn19044(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;Z	J,a1;a0:
g(f)
a1:
g(f)
a2:
g(f)
a3:
g(f)

TEXT ·Fn18602(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;X$80,J,L;C	32(F),M;A	L,80(F);N	K,a0;C	l,K;S	a4;a0:
C	F,m+0(FP)
A	J,68a;X$48,J,L;X$36,J,Q;D	Q,Q;C$-4294967292,U;C	U,(M)(Q);X$40,J,Q;D	Q,Q;A	G,(M)(Q);X$44,J,G;D	G,G;C$1,Q;A	Q,(M)(G);D	L,G;A	K,(M)(G);X$68,J,G;X$52,J,Q;X$60,J,U;D	G,G;D	Q,Q;A	l,(M)(Q);X$12,J,Y;D	Y,Y;D	U,U;C	l,(M)(U);C	l,(M)(G);A(M)(Q),G;A	G,(M)(Y);C(M)(U),G;X$20,J,Q;D	Q,Q;C	G,(M)(Q);X$68,J,G;D	G,G;C(M)(G),G;X$28,J,J;D	J,J;C	G,(M)(J);C	L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18593(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;N	F,a1;C	G,F;A	68a,J;C	l,K;S	a4;a1:A	68a,H;T$48,H;v	a2;C	l,K;S	a3;a2:C	32(G),K;X$32,H,J;D	J,J;A(K)(J),K;AQ$1,K;AK	NE,K;a3:T$0,K;AK	NE,K;C	G,F;C	H,J;a4:A	J,80(F);C	K,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn18675(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$16,H,M;D	M,M;C	M,64a;A(L)(M),Q;Z	Q,a0;T	Q,K;AA	a6
A	K,l1+12(FP)
C	Q,H;C$9123177,K;C$88,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),L
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
C	64a,M;a0:Z	K,a1;N	G,a2;a1:A	l,(L)(M);C	l,F;S	a5;a2:C	K,H;C	G,K;C$9123177,G;C$92,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;Z	M,a4;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	32(L),H;C	64a,K;A	F,(H)(K);Z	F,a7
A	l3+20(FP),J
C	H,L
A	l2+16(FP),F
A	l0+8(FP),H
a5:E$20,H,K;D	K,K;A	F,(L)(K);a6:E$24,H,H;D	H,H;A	J,(L)(H);C$1,F
A F,r0+24(FP)
g(f)
a7:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn18740(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;N	H,a9
C	F,m+0(FP)
C$28161076,H;C$11602,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19032(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),J;N	F,a0;C	l,K;S	a8;a0:C	·_consts+808(SB),L;A(J)(L),L;N	L,a1;C	l,K;S	a8;a1:C	G,F;C$28161084,H;C$11603,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19032(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	32(G),H;N	F,a4;C	H,J;C	l,K;S	a8;a4:C	·_consts+816(SB),K;A(H)(K),K;N	K,a5;C	H,J;C	l,K;S	a8;a5:C	·_consts+824(SB),K;A(H)(K),K;T$255,K;Aa	a6;C	·_consts+832(SB),G;E	K<<3,G,K;D	K,K;A(H)(K),K;S	a7;a6:C	l,K;a7:C	H,J;a8:C	·_consts+800(SB),G;j(J)(G),G;r$1,G,G;T$0,G;C$28160908,G;AF	NE,G,K,G;T$0,K;AF	NE,K,G,H;a9:E$4,H,K;T$0,H;AF	NE,K,l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn18862(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;X$16,J,L;C	32(F),M;A	L,80(F);N	K,a0;C	l,H;S	a3;a0:N	G,a1;C	l,H;S	a3;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,68a;D	H,J;A	l,(M)(J);E$4,H,J;D	J,J;A	K,(M)(J);E$24,H,J;D	J,J;j(M)(J),L;r$254,L,L;u	L,(M)(J);E$16,H,J;D	J,J;A	G,(M)(J);E$8,H,J;D	J,J;C	l,(M)(J);C$20,H;C$9122434,K;C$110,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a4;C	32(J),H
A	l0+8(FP),K
E$20,K,K;D	K,K;A	F,(H)(K);N	F,a2;C	J,F;A	68a,J;C	l,H;S	a3;a2:C	J,F;A	68a,J;C$1,H;a3:A	J,80(F);C	H,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn18871(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,L;A	L,80(F);N	K,a0;C$1,H;S	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,68a;X$4,J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18856(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a4;N	F,a1;C	J,F;A	68a,J;C	l,H;S	a3;a1:C	32(J),L
A	l0+8(FP),M
E$12,M,Q;D	Q,Q;A(L)(Q),U
A	l1+12(FP),G
E	G,U,U;A	U,(L)(Q);E$8,M,M;D	M,M;A(L)(M),Q;E	G,Q,Q;A	Q,(L)(M);A	68a,M;X$4,M,Q;D	Q,Q;A(L)(Q),H;N	H,a2;C	J,F;C	M,J;C$1,H;S	a3;a2:C	J,F;C	l,K;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
C	m+0(FP),F
A	68a,J;C$1,H;a3:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn18872(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;X$16,J,L;A	L,80(F);N	G,a0;C$1,H;S	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,68a;X$4,J,J;C	G,K;C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18856(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a4;N	F,a1;C	J,F;A	68a,J;C	l,H;S	a3;a1:C	32(J),L
A	l0+8(FP),M
E$12,M,Q;D	Q,Q;A(L)(Q),U
A	l2+16(FP),G
E	G,U,U;A	U,(L)(Q);E$8,M,M;D	M,M;A(L)(M),Q;E	G,Q,Q;A	Q,(L)(M);A	68a,M;X$4,M,Q;D	Q,Q;A(L)(Q),H;N	H,a2;C	J,F;C	M,J;C$1,H;S	a3;a2:C	J,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
C	m+0(FP),F
A	68a,J;C$1,H;a3:A	J,80(F);C	H,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn18949(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	aa;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
X$32,G,G;A	G,80(F);C	K,H;C$18,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;N	F,a1;C	G,J;C	l,F;S	a7;a1:C	32(G),J;E$24,F,L;D	L,L;A(J)(L),J;z	56(G),(L,M);AC	M,J;AJ	a9;E	J<<4,L,J;z(J),(F,AD);C	Ty0(SB),H;AC	H,F;v	a8;C(AD),K;C	G,F
A	l0+8(FP),H
P(K)
C	m+0(FP),K
A	40(K),G;N	G,a3
A	l1+12(FP),H
C$1,G;C	F,J;C	K,F;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18965(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a2;C	l,F;S	a7;a2:A	F,68a;C	F,H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G;A	68a,H;E$104,H,J;D	J,J;j(G)(J),G;AO$0,G,a6;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18972(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:N	F,a5;C	G,J;C	l,F;S	a7;a5:C	G,F;a6:C	F,J;C$1,F;a7:A	80(J),H;E$32,H,H;A	H,80(J)
A F,r0+16(FP)
g(f)
a8:C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:S	aa

TEXT ·Fn19041(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;Ar	a8
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);C	·_consts+840(SB),G;A(J)(G),G;Z	G,a0;D	G,L;A(J)(L),L;D	H,M;A(J)(M),M;T	L,M;Ar	a3;a0:E$8,H,K;D	K,K;A(J)(K),K;Z	K,a2;D	K,G;j(J)(G),G;Z	G,a1;E$1,K,K;C$256,L;C	l,M;S	af;a1:C	l,K;S	ad;a2:C	l,K;S	ad;a3:AO$31,M,a4;C	l,G;S	a6;a4:T	M,L;AZ	a5;C	l,G;S	a6;a5:E$4,G,G;D	G,G;A(J)(G),G;E	M<<2,G,G;D	G,G;A(J)(G),G;a6:E$8,H,L;D	L,L;D	G,G;A(J)(G),G;z	56(F),(M,Q);A(J)(L),J;AC	Q,G;AJ	ac;E	G<<4,M,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	ab
C	F,m+0(FP)
C(AD),K;C	J,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a7;C	32(K),J;S	aa;a7:C	l,F
A F,r0+16(FP)
g(f)
a8:P Hp16(SB);a9:AT$0;S	a9;aa:
A	l0+8(FP),H
D	H,H;A(J)(H),H;A	80(K),G;E$32,G,G;A	G,80(K);s	H,F,F
A F,r0+16(FP)
g(f)
ab:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);ac:P	Tbnd(SB);ad:C	K,G;C	F,K;C	G,F;S	aa;ae:E$1,K,K;E$256,L,L;C	G,M;C	O,G;af:C$223,Q;r	Q,G,U;r	Q,G,Q;s	Q>>2,G,G;r$15,G,Q;r$15,G,G;AV	G,M,G;A	G,G;C$32,Y;X	Q,Y,Q;D	K,O;j(J)(O),O;u	U,U;AN	U,L,U;AM	U,U,U;D	M,M;D	Q,Q;Al	Q,M,M;A	M,M;AN	M,G,G;s	G,U,G;N	O,ae;D	G,L;s	L>>16,G,K;S	ad

TEXT ·Fn19056(SB),$64-8
I
C m+0(FP),F
u(F),AP;C F,8a;P ·gcasmFwdFn19029(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),G;C	·_consts+848(SB),J;A	F,(G)(J);N	F,a0;C	l,F;S	a5;a0:C	H,F;C$11740,H;C$11741,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18710(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),K;Z	F,a1;E$24,F,J;D	J,J;C$11745,L;A	L,(K)(J);E$20,F,J;D	J,J;C$11744,L;A	L,(K)(J);E$12,F,J;D	J,J;C$11742,L;A	L,(K)(J);E$16,F,J;D	J,J;C$11743,L;A	L,(K)(J);a1:C	·_consts+864(SB),J;A	F,(K)(J);Z	F,a2;C$1,F;C	K,G;S	a5;a2:C	·_consts+848(SB),J;A(K)(J),H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn19031(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:
g(f)
a4:C	32(K),G;C	·_consts+848(SB),F;A	l,(G)(F);C	l,F;a5:C	·_consts+856(SB),H;A	F,(G)(H)
g(f)

TEXT ·Fn19272(SB),$48-8
I
C m+0(FP),F
u(F),AP;C F,8a;P ·gcasmFwdFn19029(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;C	32(H),K;C	·_consts+872(SB),G;A	F,(K)(G);Z	F,a0;C	·_consts+880(SB),F;C$-1,H;A	H,(K)(F);C	·_consts+888(SB),F;A	H,(K)(F);C	·_consts+896(SB),F;A	H,(K)(F);C	·_consts+904(SB),F;A	H,(K)(F);C	·_consts+912(SB),F;C$1,H;u	H,(K)(F);C$1,F;S	a3;a0:C	H,F;C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn19031(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),K;C	·_consts+872(SB),F;A	l,(K)(F);C	l,F;a3:C	·_consts+920(SB),H;A	F,(K)(H)
g(f)

TEXT ·Fn19425(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
u(F),AP;C	H,G;C	K,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;Z	F,a0;C	32(G),J
A	l1+12(FP),L
E$16,L,M;D	M,M;A(J)(M),Q;AN$4,Q,Q;A	Q,(J)(M);C$1,F;S	a2;a0:C	l,F
A F,r0+32(FP)
g(f)
a1:A	68a,J;E$1,J,F;a2:A	F,68a
A	l4+24(FP),H
C	l,K;C	F,J;C	G,F;C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18127(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a6
A	l1+12(FP),H
A	l3+20(FP),K
A	l2+16(FP),G
A	l4+24(FP),J
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18131(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a6;T$0,F;AZ	a4;AW$31,F,a3;C	L,F
A	l1+12(FP),H
C$2,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17397(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;N	F,a1;C	l,F;S	a5;a3:C	l,F;S	a5;a4:C	L,F
A	l4+24(FP),H
C$2,K;A	68a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18127(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a6;C$1,F;a5:
A F,r0+32(FP)
g(f)
a6:C	l,F
A F,r0+32(FP)
g(f)

TEXT ·Fn19488(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:X$32,G,G;A	G,80(F);Z	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
E$20,H,G;D	G,G;j(L)(G),G;AO$1,G,a1;E$8,H,G;D	G,G;D	H,J;A(L)(J),J;E$28,J,J;D	J,J;A(L)(J),J;z	56(F),(M,Q);A(L)(G),K;AC	Q,J;AJ	a6;E	J<<4,M,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a5;C(AD),G;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),L
A	l0+8(FP),H
a1:E$4,H,G;D	G,G;A(L)(G),H;C$11941,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2
A	l0+8(FP),K
E$12,K,G;C$11,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18789(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),K
A	l0+8(FP),G
E$24,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn19031(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
C$9133983,K;C$81,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a4;a2:
g(f)
a3:C	F,J;a4:A	80(J),F;E$32,F,F;A	F,80(J)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn19493(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	a7;a0:C	32(F),L;X$48,J,M;A	M,80(F);X$4,J,M;D	M,M;A	l,(L)(M);X$12,J,M;D	M,M;C	l,(L)(M);X$20,J,M;D	M,M;C	l,(L)(M);X$28,J,M;D	M,M;C	l,(L)(M);X$32,J,M;D	M,M;A	H,(L)(M);X$36,J,M;D	M,M;C$5,Q;A	Q,(L)(M);D	G,M;A(L)(M),M;E$8,M,M;D	M,M;A(L)(M),L;N	L,a1;C	l,H;S	a3;a1:z	56(F),(M,Q);AC	Q,L;AJ	a6;E	L<<4,M,L;z(L),(L,AD);C	Ty1(SB),H;AC	H,L;v	a5
C	F,m+0(FP)
A	J,36a;C(AD),L;X$36,J,K;C	G,H;P(L)
C	m+0(FP),G
A	40(G),J;N	J,a4;T$0,F;Ag	a2;C	G,F;A	36a,J;C	l,H;S	a3;a2:C	G,F;A	36a,J;C$-1,H;a3:A	J,80(F);C	H,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	L,F;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:AT$0;S	a7

TEXT ·Fn19739(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;N	K,a0;C$-1,L;S	a1;a0:D	K,L;A(J)(L),L;a1:
C	F,m+0(FP)
T$0,L;Ag	a2
A	K,l1+12(FP)
A	G,l2+16(FP)
C	G,H;C	l,L;S	a7;a2:N	G,a4;C F,8a;P ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a5;Z	F,a3;C	32(H),H;E$24,F,K;D	K,K;C$12167,G;A	G,(H)(K);a3:C	F,G;a4:C	G,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)
a6:
A	l2+16(FP),H
A	l1+12(FP),K
C	F,G;C	M,L
C	m+0(FP),F
a7:A	L,68a;N	K,a8;C	l,J;S	ab;a8:AO$31,L,a9;C	l,J;S	ab;a9:D	K,M;A(J)(M),M;T	M,L;Ar	aa;C	l,J;S	ab;aa:E$4,K,M;D	M,M;A(J)(M),M;E	L<<2,M,M;D	M,M;A(J)(M),J;ab:A	G,64a;C	J,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19740(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;Z	F,ae;C	32(G),J
A	l1+12(FP),H
N	H,ac;C$-1,L;S	ad;ac:D	H,L;A(J)(L),L;ad:A	68a,M;E$1,M,M;T	M,L;AZ	a6;C	F,G;S	a4;ae:
A	l2+16(FP),F
Z	F,af;C	l,G;S	a4;af:C	G,F;A	64a,H;C$11122,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19451(SB)
C	m+0(FP),G
A	40(G),G;N	G,a5;C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn19785(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
Z	K,a5
C	F,m+0(FP)
C	K,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17003(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;A	F,84a;N	F,a0;C$189,H;C$524301,K;S	a1;a0:C	F,H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn19784(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a2;C	K,G;C$191,H;C$524322,K;a1:A	K,76a;A	H,80a;C	G,F;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9127126,H;A	80a,K;C$9232727,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C$34,H;A	76a,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),F
A	40(F),L;N	L,a3;C	F,K;C	l,F;a2:A	F,72a;C	K,F;A	84a,H;C F,8a;A H,16a;P ·gcasmFwdFn17307(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:A	72a,F
A F,r0+16(FP)
g(f)
a5:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn19789(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;A	80(F),G;A	G,56a;X$16,G,G;A	G,60a;A	G,80(F);E$8,H,G;D	G,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn19786(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G;Z	F,a0
A	l1+12(FP),H
D	H,H;A	F,(G)(H);C$1,F;S	a3;a0:
A	l0+8(FP),J
E$4,J,J;D	J,J;A(G)(J),J;C	64a,L;A(G)(L),L;A	56a,M;X$4,M,Q;D	Q,Q;A	L,(G)(Q);X$8,M,L;D	L,L;C$9358681,Q;A	Q,(G)(L);X$12,M,L;D	L,L;A	J,(G)(L);A	60a,J;D	J,L;C$9358730,M;A	M,(G)(L);C	K,F;C$4,H;C	J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17926(SB)
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	G,K;C	l,F;a3:A	56a,H;A	H,80(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn19808(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a4;C	32(F),G;D	H,J;A(G)(J),J;T	J,K;AK	LT,L;T$0,K;AK	GE,M;AS	M,L;AA	a3;T	J,K;AO$31,K,a0;C	l,H;S	a2;a0:Ar	a1;C	l,H;S	a2;a1:E$4,H,H;D	H,H;A(G)(H),H;E	K<<2,H,H;D	H,H;A(G)(H),H;a2:C	H,F
A F,r0+16(FP)
g(f)
a3:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9120913,H;C$63,K;C$8635592,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C$11,H;C$524550,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a5;C	l,F
A F,r0+16(FP)
g(f)
a4:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a5;C$9120913,H;C$59,K;C$8635592,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C$11,H;C$786690,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a6;a5:C	l,F
A F,r0+16(FP)
g(f)
a6:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn19956(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;C	K,H;C$9420218,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18072(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),U;N	F,a0
A	l0+8(FP),Y
S	a1;a0:
A	l0+8(FP),Y
E$132,Y,O;D	O,O;A(U)(O),O;C$1048832,W;r	W,O,O;T$256,O;AA	a4;a1:E$216,Y,O;D	O,O;A(U)(O),M;E$220,Y,O;D	O,O;A(U)(O),Q;C	G,F;C$24363748,H
A	l1+12(FP),K
C	Y,G
A	l2+16(FP),J
A	l3+20(FP),L
C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;A Q,40a;P ·gcasmFwdFn17564(SB);A 48a,F
C	m+0(FP),U
A	40(U),U;Z	U,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:
A F,r0+24(FP)
g(f)
a4:
A	l3+20(FP),F
Z	F,a5;D	F,H;C$20,K;A	K,(U)(H);a5:E$196,Y,H;D	H,H;A(U)(H),H
A	l2+16(FP),K
E$16,K,G;D	G,G;A	H,(U)(G);E$188,Y,H;D	H,H;C(U)(H),H;E$8,K,G;D	G,G;C	H,(U)(G);E$180,Y,H;D	H,H;C(U)(H),H;D	K,K;C	H,(U)(K);C$1,F
A F,r0+24(FP)
g(f)

TEXT ·Fn2003(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;C	·_consts+88(SB),G;A(K)(G),G;A	G,76a;E$24,G,J;D	J,J;C	J,80a;A(K)(J),J;E$16,G,G;D	G,G;A(K)(G),K;MVN	K,K;q$30,K,$1,K;X	K,J,K;AV$4,K,K;E$48,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,72a;C	F,H;C	K,F;A	76a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),M;A	72a,K;E$24,K,Q;D	Q,Q;A	l,(M)(Q);C	80a,Q;A(M)(Q),Q;Z	Q,a4;A	76a,U;E$19,U,Y;D	Y,Y;j(M)(Y),Y;AO$1,Y,a0;E$216,U,Y;D	Y,Y;A(M)(Y),Y;N	Y,a1;a0:E$32,U,Y;S	a2;a1:C	·_consts+80(SB),O;A(M)(O),O;E	Y,O,O;D	O,O;A(M)(O),Y;a2:D	Y,Y;A(M)(Y),Y;D	U,U;j(M)(U),U;E$32,K,O;E	Q<<4,Y,W;T$1,U;v	ab;r$3,Q,U;N	U,a9;S	a5;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:E$20,K,Q;D	Q,Q;C$27974944,U;A	U,(M)(Q);C	·_consts+88(SB),Q;A(M)(Q),H;C$8418371,G;C$3,J
A	l0+8(FP),L
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11631(SB)
C	m+0(FP),F
A	40(F),M;N	M,a3;C	32(F),M;C	·_consts+88(SB),Q;A(M)(Q),H;A	72a,K;C$8884994,G;C$5,J
A	l1+12(FP),L
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11631(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3;A	72a,F
A F,r0+16(FP)
g(f)
a5:X$1,Q,Q;r$268435455,Q,Q;T$3,Q;AJ	a7;S	a4;a6:E$64,O,O;C	Q,Y;a7:E$8,Y,Q;D	Q,Q;C(M)(Q),Q;E$8,O,U;D	U,U;C	Q,(M)(U);D	Y,Q;C(M)(Q),Q;D	O,U;C	Q,(M)(U);E$24,Y,Q;D	Q,Q;C(M)(Q),Q;E$24,O,U;D	U,U;C	Q,(M)(U);E$16,Y,Q;D	Q,Q;C(M)(Q),Q;E$16,O,U;D	U,U;C	Q,(M)(U);E$40,Y,Q;D	Q,Q;C(M)(Q),Q;E$40,O,U;D	U,U;C	Q,(M)(U);E$32,Y,Q;D	Q,Q;C(M)(Q),Q;E$32,O,U;D	U,U;C	Q,(M)(U);E$48,Y,Q;D	Q,Q;C(M)(Q),Q;E$48,O,U;D	U,U;C	Q,(M)(U);E$56,Y,Q;D	Q,Q;C(M)(Q),Q;E$56,O,U;D	U,U;C	Q,(M)(U);E$64,Y,Q;T	Q,W;v	a6;S	a4;a8:X$1,U,U;a9:E$8,Y,R;D	R,R;C(M)(R),R;E$8,O,V;D	V,V;C	R,(M)(V);D	Y,R;C(M)(R),R;D	O,V;C	R,(M)(V);E$16,O,O;E$16,Y,Y;T$1,U;v	a8;S	a5;aa:E$16,O,O;C	Q,Y;ab:E$4,Y,Q;D	Q,Q;A(M)(Q),Q;D	Y,U;A(M)(U),U;E$8,Y,R;D	R,R;A(M)(R),R;E$8,O,V;D	V,V;A	R,(M)(V);E$4,O,V;D	V,V;A	Q,(M)(V);D	O,Q;A	U,(M)(Q);AS$65280,R;AA	ac;D	U,Q;A(M)(Q),U;E$1,U,U;A	U,(M)(Q);ac:E$12,Y,Q;D	Q,Q;A(M)(Q),Q;E$12,O,U;D	U,U;A	Q,(M)(U);E$16,Y,Q;T	Q,W;v	aa;S	a4

TEXT ·Fn2019(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	G,a0;C	32(F),J;C	·_consts+96(SB),L;A(J)(L),H;C$9030014,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn1920(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;C	l,F
A F,r0+24(FP)
g(f)
a0:
A	K,l1+12(FP)
C$1,H;C$96,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1;A	F,68a;C	F,H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn13459(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:C	32(K),H
A	l1+12(FP),K
D	K,K;A(H)(K),G;X$8,G,G;D	G,G;A(H)(G),G;E$40,G,J;D	J,J;A(H)(J),L;E$1,L,L;A	L,(H)(J);A	68a,F;E$64,F,J;D	J,J;C$26961024,L;A	L,(H)(J);E$88,F,J;D	J,J;C	l,(H)(J);E$84,F,J;D	J,J;A	G,(H)(J);A(H)(K),K;E$80,F,G;D	G,G;A	K,(H)(G);D	K,K;A(H)(K),G;E$1,G,G;A	G,(H)(K)
A F,r0+24(FP)
g(f)

TEXT ·Fn20258(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;AQ$16,H;AA	a0;E$48,H,G;D	G,G;C	G,48a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn18030(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	48a,G;A	l,(K)(G)
A	l0+8(FP),G
E$56,G,G;D	G,G;C	G,48a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn18459(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	48a,G;A	l,(K)(G)
A	l0+8(FP),G
E$52,G,G;D	G,G;C	G,48a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn18470(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),G
E$16,G,H;C	32(F),G;C	48a,J;A	l,(G)(J);C$16,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1
A	l0+8(FP),G
E$32,G,H;C$16,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),K
A	l0+8(FP),G
E$60,G,J;D	J,J;C$8589934591,L;C	L,(K)(J);C	G,H;a0:E$76,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn18028(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K
A	l0+8(FP),G
E$72,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn18028(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1
g(f)
a1:
g(f)

TEXT ·Fn20271(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a1
C	F,m+0(FP)
C$384,K;C$9124718,G;C$78,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;Z	F,a1;C	32(L),M;E$88,F,Q;D	Q,Q;A(M)(Q),H;Z	H,a4;E$92,F,U;D	U,U;A(M)(U),U;Z	U,a3;A	F,76a;C	Q,80a;E$96,F,Q;D	Q,Q;A(M)(Q),K;C	L,F;C$9124718,G;C$82,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;C	32(L),J;C	80a,M;A	F,(J)(M);N	F,a2;C	L,F;A	76a,H;C$9124718,K;C$84,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:A	76a,F
A F,r0+16(FP)
g(f)
a3:
A F,r0+16(FP)
g(f)
a4:
A F,r0+16(FP)
g(f)

TEXT ·Fn20385(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),Q;A	96(F),U;X	U,Q,U;T$65536,U;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l3+20(FP)
A	M,l5+28(FP)
X$32,Q,Q;A	Q,80(F);C	l,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn20534(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a4;A	F,100a
A	l3+20(FP),H
Z	H,a1;N	F,a2;a1:N	F,a3;C	l,H;S	a6;a2:C	32(Q),G
A	l0+8(FP),H
E$112,H,J;D	J,J;A(G)(J),J;E$12,J,J;D	J,J;A(G)(J),G;z	56(Q),(J,L);AC	L,G;AJ	a8;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7;C(AD),K;C	Q,F;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	F,Q;a3:C	Q,F
A	l0+8(FP),H
A	l5+28(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn20386(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a5;a4:C	l,F
A F,r0+32(FP)
g(f)
a5:T$0,F;A	100a,H;AF	NE,H,l,H;C	G,Q;a6:A	80(Q),K;E$32,K,K;A	K,80(Q);C	H,F
A F,r0+32(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn20387(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),Q;A	96(F),U;X	U,Q,U;T$65536,U;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l3+20(FP)
A	M,l5+28(FP)
X$32,Q,Q;A	Q,80(F);C	l,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn20537(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a4;A	F,100a
A	l3+20(FP),H
Z	H,a1;N	F,a2;a1:N	F,a3;C	l,H;S	a6;a2:C	32(Q),G
A	l0+8(FP),H
E$112,H,J;D	J,J;A(G)(J),J;E$12,J,J;D	J,J;A(G)(J),G;z	56(Q),(J,L);AC	L,G;AJ	a8;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7;C(AD),K;C	Q,F;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	F,Q;a3:C	Q,F
A	l0+8(FP),H
A	l5+28(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn20386(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a5;a4:C	l,F
A F,r0+32(FP)
g(f)
a5:T$0,F;A	100a,H;AF	NE,H,l,H;C	G,Q;a6:A	80(Q),K;E$32,K,K;A	K,80(Q);C	H,F
A F,r0+32(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn20390(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a1
C	F,m+0(FP)
C$248,K;C$9135708,G;C$83,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;Z	F,a1;C	32(L),M;E$88,F,Q;D	Q,Q;A(M)(Q),H;Z	H,a4;E$92,F,U;D	U,U;A(M)(U),U;Z	U,a3;A	F,76a;C	Q,80a;E$96,F,Q;D	Q,Q;A(M)(Q),K;C	L,F;C$9135708,G;C$86,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;C	32(L),J;C	80a,M;A	F,(J)(M);N	F,a2;C	L,F;A	76a,H;C$9135708,K;C$88,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:A	76a,F
A F,r0+16(FP)
g(f)
a3:
A F,r0+16(FP)
g(f)
a4:
A F,r0+16(FP)
g(f)

TEXT ·Fn20401(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a1
C	F,m+0(FP)
C$704,K;C$9134896,G;C$70,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;Z	F,a1;C	32(L),M;E$88,F,Q;D	Q,Q;A(M)(Q),H;Z	H,a4;E$92,F,U;D	U,U;A(M)(U),U;Z	U,a3;A	F,76a;C	Q,80a;E$96,F,Q;D	Q,Q;A(M)(Q),K;C	L,F;C$9134896,G;C$73,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18843(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a0;C	32(L),J;C	80a,M;A	F,(J)(M);N	F,a2;C	L,F;A	76a,H;C$9134896,K;C$75,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:A	76a,F
A F,r0+16(FP)
g(f)
a3:
A F,r0+16(FP)
g(f)
a4:
A F,r0+16(FP)
g(f)

TEXT ·Fn20407(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),Q;A	96(F),U;X	U,Q,U;T$65536,U;AU	a0;P Hp16(SB);S	a6;a0:
C	F,m+0(FP)
C	32(F),U;X$32,Q,Q;A	Q,80(F);E$112,H,Q;D	Q,Q;A(U)(Q),Q;T	J,M;Aa	a1;E$12,Q,Q;D	Q,Q;A(U)(Q),Q;z	56(F),(U,Y);AC	Y,Q;AJ	a5;E	Q<<4,U,Q;z(Q),(Q,AD);C	Ty6(SB),U;AC	U,Q;v	a4;C(AD),Q;C	L,J;C	M,L;P(Q)
C	m+0(FP),M
A	40(M),Q;N	Q,a3;T$0,F;AK	NE,H;S	a2;a1:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9134896,H;C$295,K;C$8667158,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C$57,H;C$106,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),M;N	M,a3;C	L,M;C	l,H;a2:A	80(M),K;E$32,K,K;A	K,80(M);C	H,F
A F,r0+32(FP)
g(f)
a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C	Q,F;C	U,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:S	a6

TEXT ·Fn20524(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),Q;D	G,U;A	l,(Q)(U);N	M,a0;C$1,F;S	a6;a0:
C	F,m+0(FP)
T	J,M;Af	a1;C$160,H;C$106,K;S	a3;a1:C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn20522(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a4;Z	F,a2;C$1,F;S	a6;a2:C	Q,F;C$165,H;C$102,K;a3:A	K,96a;A	H,100a;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;C$9125017,H;A	100a,K;C$8895718,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C$57,H;A	96a,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a5;a4:C	l,F
A F,r0+32(FP)
g(f)
a5:C	l,F;a6:
A F,r0+32(FP)
g(f)

TEXT ·Fn20546(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;T$16,G;Aa	a2;C	32(F),J;E$64,H,L;D	L,L;A(J)(L),L;T	L,G;v	a2;E$80,H,L;D	L,L;j(J)(L),M;AN$4,M,M;u	M,(J)(L);Z	G,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
E$32,H,H;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
a0:Z	G,a1;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);a1:C$1,F
A F,r0+24(FP)
g(f)
a2:C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9125473,H;C$680,K;C$8438039,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C$57,H;C$109,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a4;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn20547(SB),$16-48
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C l5+32(FP),M
A l6+40(FP),Q
A l7+44(FP),U
C	32(F),F;AO$9,M,a0;E$80,H,Y;D	Y,Y;j(F)(Y),O;AN$64,O,O;u	O,(F)(Y);a0:E$112,H,Y;D	Y,Y;A	Q,(F)(Y);E$56,H,Q;D	Q,Q;A	L,(F)(Q);E$64,H,L;D	L,L;q$3,J,$29,J;A	J,(F)(L);E$60,H,J;D	J,J;q$3,K,$29,K;A	K,(F)(J);E$68,H,K;D	K,K;q$3,G,$29,G;A	G,(F)(K);E$80,H,K;D	K,K;j(F)(K),G;q$3,M,$29,J;r$32,J,J;AN	G,J,G;AN$1,G,G;u	G,(F)(K);Z	U,a1;E$4,U,K;D	K,K;A(F)(K),K;E$120,H,H;D	H,H;A	K,(F)(H);a1:
g(f)

TEXT ·Fn20557(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),M;A	80(F),Q;X$16,Q,U;A	U,80(F);X$1,Q,U;D	U,U;u	l,(M)(U);X$2,Q,U;D	U,U;u	l,(M)(U);D	H,U;j(M)(U),U;C	U,Y;AW$1,Y,a0;C	l,H;S	a3;a0:AO$2,Y,a2;C$9,Y;r	Y,U,U;T$9,U;AA	a2
C	F,m+0(FP)
A	G,l2+16(FP)
A	Q,100a;X$2,Q,K;X$1,Q,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn20556(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a4;N	F,a1;C	M,F;A	100a,Q;C	l,H;S	a3;a1:C	32(M),H;C	M,F
A	l2+16(FP),G
A	100a,Q;C	H,M;a2:D	G,H;A	l,(M)(H);C$1,H;a3:A	Q,80(F);C	H,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn2061(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,M;A	M,80(F);E$8,K,Q;D	Q,Q;j(J)(Q),Q;T$4,Q;v	a2;Z	G,a0;T$3,G;v	a1;a0:X$8,H,G;D	G,G;A(J)(G),H;D	K,G;C(J)(G),K;C F,8a;A H,16a;C K,24a;P ·gcasmFwdFn1965(SB);A 32a,F
C	m+0(FP),G
A	40(G),J;N	J,a4;A	68a,L;C	F,H;C	G,F;S	a3;a1:C$28089048,H;S	a3;a2:z	·_consts+104(SB),(L,U);A(J)(L),H;E	Q<<2,U,L;D	L,L;A(J)(L),L;D	M,Q;A	L,(J)(Q);C$8754563,K;C	M,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn1920(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,F;A	68a,L;C	l,H;a3:A	L,80(F);C	H,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn20641(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	J,80a;E$16,H,H;C	l,K;C$76,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
A	l0+8(FP),J
E$8,J,L;D	L,L;C$1167088121787636990,M;C	80a,Q;C	M,(Q)(L);D	J,L;C$-1167088121787636991,M;C	M,(Q)(L);E$92,J,L;A	L,76a;E$112,J,H
C	m+0(FP),F
C	l,K;C$76,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
A	l0+8(FP),J
E$108,J,L;D	L,L;C$-1009589776,M;C	80a,Q;A	M,(Q)(L);E$100,J,L;D	L,L;C$1167088121787636990,M;C	M,(Q)(L);A	76a,L;D	L,L;C$-1167088121787636991,M;C	M,(Q)(L);N	J,a0;C	l,H;S	a8;a0:
A	l1+12(FP),F
N	F,a1;C$1,H;S	a8;a1:D	F,G;A(Q)(G),G;N	G,a3;C$1,H;S	a8;a2:C	M,G;C	L,F;a3:A	F,72a
C	m+0(FP),F
C$8570374,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,a4;A	72a,L;E$20,L,L;D	L,M;A(J)(M),M;N	M,a2;C	l,F;S	a5;a4:A	72a,F;a5:N	F,a6;C$1,H;S	a8;a6:E$4,F,L;D	L,L;A(J)(L),L;T$5,L;AA	a7;C$1,H;S	a8;a7:E$12,F,L;D	L,L;A(J)(L),K;E$8,F,L;D	L,L;A(J)(L),J;C	G,F
A	l0+8(FP),H
C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn20634(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a9;T$0,F;AK	NE,H;a8:C	H,F
A F,r0+16(FP)
g(f)
a9:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn20786(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$376,H,L;D	L,L;A(J)(L),L;E	H,L,M;E$368,H,Q;D	Q,Q;A(J)(Q),Q;A	Q,88a;E$200,M,M;X	L,Q,L;Z	L,a0;C	J,96a;A	M,80a;C	M,H;C	l,K;C	L,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	96a,J;A	80a,M;A	88a,Q;a0:E$380,H,L;D	L,L;j(J)(L),L;D	M,M;u	L,(J)(M);E	H,Q,L;E$199,L,L;D	L,L;j(J)(L),M;AN$128,M,M;u	M,(J)(L);E$200,H,L;q$3,Q,$29,M;A	M,92a;C	Q,U;S	a2;a1:
C	m+0(FP),F
C	32(F),Y
A	l0+8(FP),H
A	l2+16(FP),G
D	92a,M;C	J,U;C	Y,J;A	84a,L;C	K,Q
A	l1+12(FP),K
a2:A	Q,76a;Z	M,a3;C	M,Y;C	H,O;S	a5;a3:A	L,84a;C F,8a;A H,16a;P ·gcasmFwdFn20777(SB);A	76a,K;A	88a,J;X	J,K,K;T	K,J;Af	a1
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn20779(SB);C$1,F
A F,r0+24(FP)
g(f)
a4:X$1,M,M;E$8,H,H;a5:D	H,W;C(J)(W),R;E$4,L,V;D	V,V;A(J)(V),V;D	L,c;A(J)(c),c;C$1431655765,k;r	k,V,n;r	k,V,t;AN	t>>1,n,n;C$858993459,t;r	t,n,w;r	t,n,n;AN	n>>2,w,n;C$252645135,w;r	w,n,AE;r	w,n,n;AN	n>>4,AE,n;r	k,c,AE;r	k,c,k;AN	k>>1,AE,k;r	t,k,AE;r	t,k,k;AN	k>>2,AE,k;r	w,k,t;r	w,k,k;AN	k>>4,t,k;C$-1431655766,t;r	t,V,V;E	V<<1,V,V;C$-858993460,w;r	w,V,V;E	V<<2,V,V;C$-252645136,AE;r	AE,V,V;E	V<<4,V,AR;r$-16777216,AR,AR;r	t,c,c;E	c<<1,c,c;r	w,c,c;E	c<<2,c,c;r	AE,c,c;E	c<<4,c,c;C$-16711936,t;r	c,t,c;E	c<<8,c,c;D	c,c;AN	c>>16,AR,c;AV$8,V,V;E	V<<4,V,V;r$16711680,V,V;AN	c,V,V;C$16711935,c;r	c,n,t;r	c,n,c;AN	c>>8,t,c;r$255,k,n;q$8,k,$24,k;r$65280,k,k;AN	n,k,k;AN	c<<16,k,c;E$8,L,L;D	V,V;D	c,c;AN	V<<32,c,V;s	V,R,R;C	R,(J)(W);T$1,M;v	a4;C	O,H;S	a3

TEXT ·Fn20875(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),J;C	J,96a;A	80(F),L;A	L,80a;X$32,L,L;A	L,88a;A	L,80(F);D	H,L;A(J)(L),L;E$144,L,L;D	L,L;A(J)(L),L;E$12,L,L;D	L,L;A(J)(L),L;A	L,84a;E$4,H,L;D	L,L;A(J)(L),H;A	H,92a;C	l,K;C$200,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB);A	92a,H;E$396,H,J;D	J,J;C	96a,L;A	l,(L)(J);E$376,H,J;D	J,J;A	l,(L)(J)
C	m+0(FP),F
A	l1+12(FP),K
A	84a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;A	92a,H
A	l2+16(FP),K
A	84a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;A	92a,H
A	l3+20(FP),K
A	l4+24(FP),G
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;A	92a,H;A	88a,K;A	84a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn20784(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l5+28(FP),H
A	88a,K;A	84a,G;C F,8a;d(H,K),16a;A G,24a;P ·Fn18872(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;A	F,76a;C	J,F;A	88a,H;C$32,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),J;Z	J,a1;a0:C	l,F
A F,r0+32(FP)
g(f)
a1:A	80a,H;A	H,80(G);A	76a,F
A F,r0+32(FP)
g(f)

TEXT ·Fn20910(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	K,a0;C	l,H;S	a2;a0:C	32(F),G;E$48,K,J;D	J,J;A(G)(J),J;Z	J,a1;E$24,J,L;D	L,L;C(G)(L),L;E$24,H,M;D	M,M;C	L,(G)(M);E$16,J,L;D	L,L;C(G)(L),L;E$16,H,M;D	M,M;C	L,(G)(M);E$8,J,L;D	L,L;C(G)(L),L;E$8,H,M;D	M,M;C	L,(G)(M);D	J,L;C(G)(L),L;D	H,M;C	L,(G)(M);E$44,K,K;D	K,K;A(G)(K),K;E$8,K,L;D	L,L;C(G)(L),L;E$40,H,M;D	M,M;C	L,(G)(M);E$16,K,L;D	L,L;C(G)(L),L;E$48,H,M;D	M,M;C	L,(G)(M);E$24,K,L;D	L,L;C(G)(L),L;E$56,H,M;D	M,M;C	L,(G)(M);D	K,K;C(G)(K),K;E$32,H,H;D	H,H;C	K,(G)(H);a1:T$0,J;AK	NE,H;a2:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn2100(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,76a;X$32,L,G;A	G,80(F);X$8,L,M;D	M,M;C	M,96a;C	l,(J)(M);X$12,L,M;D	M,M;C	M,88a;A	l,(J)(M);E$28,H,M;D	M,M;A(J)(M),H;D	G,M;X$8,L,Q;A	Q,(J)(M);X$28,L,M;D	M,M;X$12,L,L;A	L,(J)(M);C$8391719,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;AQ$1,F;AA	a1;C	32(J),K
A	l0+8(FP),G
E$16,G,G;D	G,G;C	G,80a;A(K)(G),K;X$8,K,H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn1922(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),J;C	80a,L;A(J)(L),L;X$8,L,L;D	L,L;A(J)(L),H;C	96a,L;C(J)(L),K;C	88a,L;A(J)(L),G;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn1927(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a1;a0:
g(f)
a1:A	76a,F;A	F,80(J)
g(f)

TEXT ·Fn21556(SB),$96-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;E$144,H,G;D	G,G;C	G,80a;D	H,J;A(K)(J),H;A(K)(G),K;A	K,76a;C F,8a;A H,16a;P ·gcasmFwdFn18459(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),K
E$4,K,H;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),L
A	l0+8(FP),M
E$148,M,Q;D	Q,Q;A(L)(Q),H;E$156,M,M;D	M,M;A(L)(M),K;C$9130928,G;C$73,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),L
A	l0+8(FP),M
E$152,M,Q;D	Q,Q;A(L)(Q),H;E$160,M,M;D	M,M;A(L)(M),K;C$9130928,G;C$74,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1
A	l0+8(FP),H
C$168,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),J;C	80a,L;A	76a,M;A	M,(J)(L)
A	l0+8(FP),H
C$9130928,K;C$85,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21575(SB),$112-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,G;C	G,96a;E$4,H,H;A(K)(G),K;A	K,76a;C F,8a;A H,16a;P ·gcasmFwdFn20064(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),L
A	l0+8(FP),M
E$12,M,Q;D	Q,Q;C	Q,88a;A(L)(Q),H;E$16,M,M;D	M,M;A(L)(M),K;C$9130974,G;C$90,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),L
A	l0+8(FP),M
E$20,M,Q;D	Q,Q;C	Q,80a;A(L)(Q),H;E$24,M,M;D	M,M;A(L)(M),K;C$9130974,G;C$91,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J;C	80a,L;C	l,(J)(L);C	88a,L;C	l,(J)(L)
A	l0+8(FP),H
E$4,H,L;D	L,L;C	l,(J)(L);C	96a,L;A	76a,M;A	M,(J)(L);C$9130974,K;C$80,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21584(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
E$32,H,H;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),J
A	l0+8(FP),L
E$12,L,L;D	L,L;A(J)(L),H;C$9135365,K;C$131,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),L
A	l0+8(FP),M
E$4,M,Q;D	Q,Q;A(L)(Q),H;E$8,M,M;D	M,M;C	M,64a;A(L)(M),K;C$9135365,G;C$133,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J
A	l0+8(FP),H
E$40,H,L;D	L,L;C	l,(J)(L);E$32,H,L;D	L,L;C	l,(J)(L);E$24,H,L;D	L,L;C	l,(J)(L);E$16,H,L;D	L,L;C	l,(J)(L);C	64a,L;C	l,(J)(L);D	H,L;C	l,(J)(L);C$9135365,K;C$143,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21593(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
E$4,H,H;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),J
A	l0+8(FP),L
E$20,L,L;D	L,L;A(J)(L),H;C$9131056,K;C$156,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),L
A	l0+8(FP),M
E$12,M,Q;D	Q,Q;A(L)(Q),H;E$16,M,M;D	M,M;C	M,64a;A(L)(M),K;C$9131056,G;C$157,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J
A	l0+8(FP),H
E$40,H,L;D	L,L;C	l,(J)(L);E$32,H,L;D	L,L;C	l,(J)(L);E$24,H,L;D	L,L;C	l,(J)(L);C	64a,L;C	l,(J)(L);E$8,H,L;D	L,L;C	l,(J)(L);D	H,L;C	l,(J)(L);C$9131056,K;C$167,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21612(SB),$112-12
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,G;C	G,96a;E$4,H,H;A(K)(G),K;A	K,76a;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),L
A	l0+8(FP),M
E$12,M,Q;D	Q,Q;C	Q,88a;A(L)(Q),H;E$16,M,M;D	M,M;A(L)(M),K;C$9130730,G;C$113,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),L
A	l0+8(FP),M
E$20,M,Q;D	Q,Q;C	Q,80a;A(L)(Q),H;E$24,M,M;D	M,M;A(L)(M),K;C$9130730,G;C$114,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J;C	80a,L;C	l,(J)(L);C	88a,L;C	l,(J)(L)
A	l0+8(FP),H
E$4,H,L;D	L,L;C	l,(J)(L);C	96a,L;A	76a,M;A	M,(J)(L);C$9130730,K;C$103,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21683(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;D	H,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;N	K,ao;C	32(F),K;C	64a,G;A	l,(K)(G)
A	l1+12(FP),H
Z	H,am;E$8,H,J;D	J,J;A(K)(J),J;E$16,J,J;D	J,J;A(K)(J),J;X$713,J,L;A	L,L;AC$21,L;Aa	ae;C$·Fn21683_jt128(SB),J;D L,AP;C(J)(AP<<3),AP;S(AP);AH$0xD29EF69B;AH$0xF2AFFEFB;AH$0xF2D0769B;S a0;AH$0xD28E92FB;AH$0xF2B1EF3B;AH$0xF2CF969B;S a7;AH$0xD2868AFB;AH$0xF2AFFF5B;AH$0xF2D0F69B;S a1;AH$0xD2879C5B;AH$0xF2AFFFBB;AH$0xF2C0769B;S a2;AH$0xD298249B;AH$0xF2AFFD7B;AH$0xF2D0F69B;S a3;AH$0xD29AE8FB;AH$0xF2AFFDDB;AH$0xF2C1769B;S a4;AH$0xD287A03B;AH$0xF2B1EE9B;AH$0xF2C0969B;S a5;AH$0xD284DBDB;AH$0xF2B1EE3B;AH$0xF2D0169B;S a6;AH$0xD2854B9B;AH$0xF2B1EEFB;AH$0xF2CE169B;S a8;AH$0xD298983B;AH$0xF2B1ED1B;AH$0xF2CF169B;S a9;AH$0xD282177B;AH$0xF2B1EDDB;AH$0xF2DF969B;S aa;AH$0xD29E799B;AH$0xF2B1ED5B;AH$0xF2CE969B;S ab;AH$0xD29D313B;AH$0xF2B1F15B;AH$0xF2DE969B;S ac;AH$0xD29A6CDB;AH$0xF2B1F0FB;AH$0xF2CE169B;S ad;a0:C$24172312,J;S	ag;a1:C$24172328,J;S	ag;a2:C$24172336,J;S	ag;a3:C$24172264,J;S	ag;a4:C$24172224,J;S	ag;a5:C$24172272,J;S	ag;a6:C$24172232,J;S	ag;a7:C	l,K;S	ai;a8:C$24172280,J;S	ag;a9:C$24172240,J;S	ag;aa:C$24172288,J;S	ag;ab:C$24172248,J;S	ag;ac:C$24172296,J;S	ag;ad:C$24172256,J;S	ag;ae:T$409,J;v	af;C$24172304,J;S	ag;af:T$415,J;v	ah;C$24172320,J;ag:D	J,J;A(K)(J),K;S	ai;ah:C	l,K;ai:N	K,aj;C$-2,F;S	an;aj:C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn18701(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,ao;C	32(K),H
A	l0+8(FP),K
E$36,K,G;D	G,G;A	F,(H)(G);N	F,ak;C$-2,F;S	an;ak:
A	l1+12(FP),G
E$28,G,J;D	J,J;A(H)(J),L;E$1,L,M;A	M,(H)(J);T$0,L;Ag	al;E$32,K,K;D	K,K;C$9286569,J;A	J,(H)(K);C	64a,K;A	G,(H)(K);C$1,F;S	an;al:C	l,F
A F,r0+16(FP)
g(f)
am:C$1,F;an:
A F,r0+16(FP)
g(f)
ao:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn21701(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$68,K,L;D	L,L;A(J)(L),L;N	L,a0;C	l,F;S	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
D	H,K;C	K,64a;A(J)(K),H;C F,8a;A H,16a;P ·gcasmFwdFn18343(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;C	64a,G;A	l,(K)(G)
A	l1+12(FP),G
E$76,G,G;D	G,G;A(K)(G),K;T$0,K;C$9368451,K;C$9364157,G;AF	NE,K,G,H;C F,8a;A H,16a;P ·gcasmFwdFn18701(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G
A	l0+8(FP),H
E$36,H,J;D	J,J;A	F,(G)(J);Z	F,a4;E$32,H,J;D	J,J;C$9286569,L;A	L,(G)(J)
A	l1+12(FP),J
E$80,J,L;D	L,L;A(G)(L),M;E$1,M,Q;A	Q,(G)(L);T$0,M;AZ	a1;C	l,F;S	a3;a1:E$20,H,L;D	L,L;C$8192,M;A	M,(G)(L);C	64a,L;A	J,(G)(L);C	K,F
A	l2+16(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn21698(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:
A F,r0+24(FP)
g(f)
a4:C$-2,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21737(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;X$16,L,M;A	M,80(F);X$4,L,M;D	M,M;C	M,80a;A	l,(J)(M);N	H,a0;C	l,J;S	a1;a0:E$4,H,Q;D	Q,Q;A(J)(Q),J;a1:
C	F,m+0(FP)
A	L,76a;X$4,L,L;C	J,H;C	K,G;C	L,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn21738(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;N	F,a2;C	l,L;S	a8;a2:C	32(J),K;C	80a,G;A(K)(G),L;N	L,a8
A	l0+8(FP),F
N	F,a3;C	l,K;S	a4;a3:E$4,F,L;D	L,L;A(K)(L),K;a4:C	J,F;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn18146(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a6;a5:C	l,F
A F,r0+16(FP)
g(f)
a6:C	32(K),H;C	80a,G;A	F,(H)(G);N	F,a7;C	K,J;C	l,L;S	a8;a7:E$76,F,J;D	J,J;A(H)(J),L;r$-61441,L,L;A	L,(H)(J);A(H)(G),H;C	K,J;C	H,L;a8:A	76a,H;A	H,80(J);C	L,F
A F,r0+16(FP)
g(f)

TEXT ·Fn21762(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;X$16,L,M;A	M,80(F);X$4,L,M;D	M,M;C	M,80a;A	l,(J)(M);N	H,a0;C	l,J;S	a1;a0:E$4,H,Q;D	Q,Q;A(J)(Q),J;a1:
C	F,m+0(FP)
A	L,76a;X$4,L,L;C	J,H;C	K,G;C	L,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn21738(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;N	F,a2;C	l,L;S	a8;a2:C	32(J),K;C	80a,G;A(K)(G),L;N	L,a8
A	l0+8(FP),F
N	F,a3;C	l,K;S	a4;a3:E$4,F,L;D	L,L;A(K)(L),K;a4:C	J,F;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn18146(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a6;a5:C	l,F
A F,r0+16(FP)
g(f)
a6:C	32(K),H;C	80a,G;A	F,(H)(G);N	F,a7;C	K,J;C	l,L;S	a8;a7:E$76,F,J;D	J,J;A(H)(J),L;r$-61441,L,L;A	L,(H)(J);A(H)(G),J;E$76,J,J;D	J,J;A(H)(J),L;AN$4096,L,L;A	L,(H)(J);A(H)(G),H;C	K,J;C	H,L;a8:A	76a,H;A	H,80(J);C	L,F
A F,r0+16(FP)
g(f)

TEXT ·Fn21906(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,L;A(J)(L),L;E$4,H,M;D	M,M;A(J)(M),J;C	L,H;C	K,G;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn21891(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a4;A	F,100a;C	32(J),U
A	l0+8(FP),Y
E$40,Y,O;D	O,O;A(U)(O),L;Z	L,a0;E$8,Y,U;C	F,H;C	l,K;C	l,G;C	l,M;C	l,Q;C	J,F;C	U,J;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;A Q,40a;P ·gcasmFwdFn20668(SB);A 48a,F
C	m+0(FP),U
A	40(U),Y;N	Y,a2;Z	F,a1;A	100a,F;C	U,J;a0:C	F,H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn20674(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a3;C	K,F;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9121993,H;C$494,K;C$8765033,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C$57,H;C$121,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),F
A	40(F),L;N	L,a2;C	F,U;a1:C	U,F;A	100a,H;C F,8a;A H,16a;P ·gcasmFwdFn20671(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:A	100a,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn21941(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:
C	F,m+0(FP)
A	J,68a;C$28,H;C$9121716,K;C$95,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;N	F,a4;C	J,F;C	l,H;C$9121716,K;C$108,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(J),H;D	F,K;A	68a,G;A	G,(H)(K);C	·_consts+928(SB),K;A(H)(K),K;E$24,F,G;D	G,G;A	l,(H)(G);E$16,F,G;D	G,G;C	l,(H)(G);E$12,F,G;D	G,G;C$24496240,J;A	J,(H)(G);E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn21950(SB),$64-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$24,K,L;D	L,L;E$24,H,M;D	M,M;E$12,H,Q;D	Q,Q;A(J)(Q),Q;E$12,K,U;D	U,U;A(J)(U),U;A(J)(L),L;A(J)(M),M;T	Q,U;AA	a0;C	l,G;S	a3;a0:AS$3,G;AA	a5;T$0,M;AK	NE,G;T$0,L;AK	NE,Q;s	Q,G,G;T$0,G;AK	EQ,G;Z	M,a3;Z	L,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
E$16,H,G;D	G,G;A(J)(G),H;E$16,K,G;D	G,G;A(J)(G),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18571(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1;Z	F,a4;C	32(G),J
A	l0+8(FP),L
E$20,L,L;D	L,L;A(J)(L),H
A	l1+12(FP),L
E$20,L,L;D	L,L;A(J)(L),K;C	G,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn18571(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:T$0,F;AK	NE,H;C	H,G;a3:C	G,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C$1,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21951(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:C$5,L;AS	L,K;AA	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C$16,H;C$9121716,K;C$658,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a3;A	F,68a;C	32(J),G;E$8,F,L;D	L,L
A	l1+12(FP),M
A	M,(G)(L);D	F,L;A	64a,M;A	M,(G)(L);E$12,F,L;D	L,L;A	l,(G)(L);C	F,H
A	l2+16(FP),K
C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn21952(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),J;A	68a,L;E$4,L,L;D	L,L;A(J)(L),H;C	G,F;C$9121716,K;C$734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9121716,K;C$735,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:A	68a,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21961(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:
C	F,m+0(FP)
A	J,68a;C$28,H;C$9121716,K;C$95,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;N	F,a4;C	J,F;C	l,H;C$9121716,K;C$108,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(J),H;D	F,K;A	68a,G;A	G,(H)(K);C	·_consts+936(SB),K;A(H)(K),K;E$24,F,G;D	G,G;A	l,(H)(G);E$16,F,G;D	G,G;C	l,(H)(G);E$12,F,G;D	G,G;C$24496268,J;A	J,(H)(G);E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn21962(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:C$5,L;AS	L,K;AA	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C$16,H;C$9121716,K;C$658,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a3;A	F,68a;C	32(J),G;E$8,F,L;D	L,L
A	l1+12(FP),M
A	M,(G)(L);D	F,L;A	64a,M;A	M,(G)(L);E$12,F,L;D	L,L;C$1,M;A	M,(G)(L);C	F,H
A	l2+16(FP),K
C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn21952(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),J;A	68a,L;E$4,L,L;D	L,L;A(J)(L),H;C	G,F;C$9121716,K;C$734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9121716,K;C$735,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:A	68a,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21963(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:
C	F,m+0(FP)
A	J,68a;C$28,H;C$9121716,K;C$95,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;N	F,a4;C	J,F;C	l,H;C$9121716,K;C$108,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(J),H;D	F,K;A	68a,G;A	G,(H)(K);C	·_consts+928(SB),K;A(H)(K),K;E$24,F,G;D	G,G;A	l,(H)(G);E$16,F,G;D	G,G;C	l,(H)(G);E$12,F,G;D	G,G;C$24496296,J;A	J,(H)(G);E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn21964(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:C$5,L;AS	L,K;AA	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C$16,H;C$9121716,K;C$658,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a3;A	F,68a;C	32(J),G;E$8,F,L;D	L,L
A	l1+12(FP),M
A	M,(G)(L);D	F,L;A	64a,M;A	M,(G)(L);E$12,F,L;D	L,L;C$2,M;A	M,(G)(L);C	F,H
A	l2+16(FP),K
C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn21952(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),J;A	68a,L;E$4,L,L;D	L,L;A(J)(L),H;C	G,F;C$9121716,K;C$734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9121716,K;C$735,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:A	68a,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21965(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:
C	F,m+0(FP)
A	J,68a;C$28,H;C$9121716,K;C$95,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;N	F,a4;C	J,F;C	l,H;C$9121716,K;C$108,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(J),H;D	F,K;A	68a,G;A	G,(H)(K);C	·_consts+936(SB),K;A(H)(K),K;E$24,F,G;D	G,G;A	l,(H)(G);E$16,F,G;D	G,G;C	l,(H)(G);E$12,F,G;D	G,G;C$24496324,J;A	J,(H)(G);E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn21966(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:C$5,L;AS	L,K;AA	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C$16,H;C$9121716,K;C$658,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a3;A	F,68a;C	32(J),G;E$8,F,L;D	L,L
A	l1+12(FP),M
A	M,(G)(L);D	F,L;A	64a,M;A	M,(G)(L);E$12,F,L;D	L,L;C$3,M;A	M,(G)(L);C	F,H
A	l2+16(FP),K
C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn21952(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),J;A	68a,L;E$4,L,L;D	L,L;A(J)(L),H;C	G,F;C$9121716,K;C$734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9121716,K;C$735,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:A	68a,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21967(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:
C	F,m+0(FP)
A	J,68a;C$28,H;C$9121716,K;C$95,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;N	F,a4;C	J,F;C	l,H;C$9121716,K;C$108,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(J),H;D	F,K;A	68a,G;A	G,(H)(K);C	·_consts+928(SB),K;A(H)(K),K;E$24,F,G;D	G,G;A	l,(H)(G);E$16,F,G;D	G,G;C	l,(H)(G);E$12,F,G;D	G,G;C$24496352,J;A	J,(H)(G);E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn21968(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0;C	32(F),J;E$4,H,L;D	L,L;A(J)(L),J;S	a1;a0:C	l,J;a1:C$5,L;AS	L,K;AA	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C$16,H;C$9121716,K;C$658,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a3;A	F,68a;C	32(J),G;E$8,F,L;D	L,L
A	l1+12(FP),M
A	M,(G)(L);D	F,L;A	64a,M;A	M,(G)(L);E$12,F,L;D	L,L;C$4,M;A	M,(G)(L);C	F,H
A	l2+16(FP),K
C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn21952(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),J;A	68a,L;E$4,L,L;D	L,L;A(J)(L),H;C	G,F;C$9121716,K;C$734,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	68a,H;C$9121716,K;C$735,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:A	68a,F
A F,r0+24(FP)
g(f)

TEXT ·Fn21972(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,L;C	32(F),M;A	L,80(F);N	H,a0;C	l,L;S	a1;a0:E$4,H,L;D	L,L;A(M)(L),L;a1:
C	F,m+0(FP)
A	J,72a;A	L,76a;X$4,J,Q;D	Q,Q;C	Q,80a;A	l,(M)(Q);X$4,J,J;C	L,H;C	K,G;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn21973(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a2;C	l,K;S	a6;a2:C	32(J),K;C	80a,G;A(K)(G),K;N	K,a6;C	J,F;A	76a,H;C F,8a;A H,16a;P ·gcasmFwdFn19368(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(K),H;C	80a,G;A	F,(H)(G);N	F,a5;C	K,J;C	l,K;S	a6;a5:E$88,F,J;D	J,J;A(H)(J),L;r$-61441,L,L;A	L,(H)(J);A(H)(G),H;C	K,J;C	H,K;a6:A	72a,H;A	H,80(J);C	K,F
A F,r0+16(FP)
g(f)

TEXT ·Fn22094(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;C$1220,H;C$9119955,K;C$171,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a0;C	l,G;S	a1;a0:A	F,68a;C	J,F;C F,8a;P ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),K;A	68a,G;E$4,G,J;D	J,J;A	F,(K)(J);Z	F,a2;D	G,H
A	l0+8(FP),J
A	J,(K)(H);a1:C	G,F
A F,r0+16(FP)
g(f)
a2:C	H,F;C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	68a,K;E$8,K,H;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G;A	68a,J;E$20,J,L;D	L,L;A(G)(L),K;E$32,J,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;A	68a,J;E$24,J,L;D	L,L;A(G)(L),K;E$704,J,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;A	68a,H;C$9119955,K;C$155,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn22154(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,J;A(G)(J),J;Z	J,a0;D	J,J;A(G)(J),J;T$1,J;v	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
E$140,H,J;D	J,J;A(G)(J),G;A	G,52a;E$28,G,H;C$32,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	52a,G;E$60,G,H;C$16,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	52a,G;E$76,G,H;C$16,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	52a,G;E$96,G,H;C$48,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(G),H;A	52a,K;E$92,K,K;D	K,K;A	l,(H)(K)
A	l0+8(FP),K
E$136,K,K;D	K,K;A	l,(H)(K);C$1,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn22432(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C$168,H;C$9129927,K;C$246,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;Z	F,a5
A	l1+12(FP),H
N	H,a0;C	32(J),H;C	l,K;S	a1;a0:A	F,68a;C	J,F;C$9129927,K;C$248,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18840(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;Z	F,a4;C	32(J),H;C	F,K;A	68a,F;a1:
A	l0+8(FP),G
N	G,a2;C	l,G;S	a3;a2:E$4,G,G;D	G,G;A(H)(G),G;a3:D	F,J;A	G,(H)(J);E$148,F,G;D	G,G;C$-4,J;C	J,(H)(G);E$4,F,G;D	G,G;A	K,(H)(G);E$16,F,K;D	K,K;j(H)(K),G;AN$2,G,G;u	G,(H)(K)
A F,r0+16(FP)
g(f)
a4:A	68a,F;a5:C	F,H;C$9129927,K;C$249,G;C	J,F;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18829(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a7;a6:C	l,F
A F,r0+16(FP)
g(f)
a7:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn22448(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;N	H,a0;C	l,F;S	a5;a0:C	32(F),J;E$16,H,L;D	L,L;j(J)(L),M;C	M,Q;AO$0,Q,a1;C	l,F;S	a5;a1:E$24,H,U;D	U,U;A(J)(U),H;N	H,a2;C	l,F;S	a5;a2:
C	F,m+0(FP)
AW$3,Q,a3;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;C$9129927,H;C$847,K;C$8895945,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C$57,H;C$240,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a4;C	l,F
A F,r0+24(FP)
g(f)
a3:C$222,Q;r	Q,M,M;u	M,(J)(L);C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;Z	J,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:
A F,r0+24(FP)
g(f)

TEXT ·Fn22568(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),K;A	80(F),G;A	G,92a;X$16,G,G;A	G,80(F);E$8,H,G;D	G,G;C	G,96a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn17710(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),M
A	l1+12(FP),H
Z	H,a5
A	l3+20(FP),Q
T	Q,F;Af	a0;C	K,M;C	l,F;A	92a,K;S	a7;a0:
A	l0+8(FP),Q
E$332,Q,Q;D	Q,Q;A(M)(Q),Q
A	l5+28(FP),U
T	Q,U;AF	NE,Q,l,Q;Z	Q,a1;C	K,M;C	l,F;A	92a,K;S	a7;a1:C	96a,Q;A(M)(Q),L;A	92a,M;X$4,M,J;C	K,F;C	U,K;C	H,G
A	l4+24(FP),H
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn22563(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;Z	Q,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:T$0,F;AZ	a4;A	92a,K;C	l,F;S	a7;a4:C	32(M),H;A	92a,K;X$4,K,G;D	G,G;A(H)(G),F;S	a6;a5:C	M,H;C	K,M;A	92a,K;a6:
A	l2+16(FP),G
D	G,G;A	F,(H)(G);C$1,F;a7:A	K,80(M)
A F,r0+32(FP)
g(f)

TEXT ·Fn22594(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C F,8a;d(H,K),16a;P ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a0;Z	F,a3;A	F,68a;C	G,F;C$48,H;C$9131400,K;C$132,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;N	F,a2;C	J,F;C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn22592(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9131400,H;C$161,K;C$8781526,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$57,H;C$524345,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(J),H;E$12,F,K;D	K,K;A	68a,G;A	G,(H)(K);D	F,K
A	l0+8(FP),G
A	G,(H)(K);E$8,F,K;D	K,K;A	l,(H)(K)
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn22764(SB),$320-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$68,H,M;D	M,M;A(L)(M),M;T	M,J;Aq	a0
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	M,180a;E$128,H,Q;A	Q,176a;C	l,F;S	a2;a0:C$1,F;E$312,RSP,R29
A F,r0+24(FP)
g(f)
a1:
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	180a,M;A	176a,Q;C	H,F
A	l0+8(FP),H
a2:A	F,20a;E$80,H,U;D	U,U;j(L)(U),U;E	G,F,Y;E	K,F,O;q$1,U,$7,U;AO$0,U,a3;E$248,H,U;D	U,U;A(L)(U),U;A	U,172a;E$252,H,W;D	W,W;A(L)(W),W;A	W,168a;E$8,Y,R;D	R,R;A(L)(R),R;D	Q,V;A(L)(V),V;E$132,H,c;D	c,c;A(L)(c),c;E$12,Y,k;D	k,k;A(L)(k),k;E$4,Y,n;D	n,n;A(L)(n),n;E$140,H,t;D	t,t;A(L)(t),t;D	Y,Y;A(L)(Y),Y;E$136,H,w;D	w,w;A(L)(w),w;E$148,H,AE;D	AE,AE;A(L)(AE),AE;E$144,H,AR;D	AR,AR;A(L)(AR),AR;E$156,H,AY;D	AY,AY;A(L)(AY),AY;E$152,H,Ak;D	Ak,Ak;A(L)(Ak),Ak;E$164,H,Aj;D	Aj,Aj;A(L)(Aj),Aj;E$160,H,Ad;D	Ad,Ad;A(L)(Ad),Ad;E$172,H,AD;D	AD,AD;A(L)(AD),AD;E$168,H,Q;D	Q,Q;A(L)(Q),Q;E$180,H,K;D	K,K;A(L)(K),K;A	K,164a;E$176,H,G;D	G,G;A(L)(G),G;E$188,H,J;D	J,J;A(L)(J),J;A	J,144a;E$184,H,F;D	F,F;A(L)(F),F;A	F,140a;z	·_consts+960(SB),(M,W);E$196,H,U;D	U,U;A(L)(U),U;A	U,136a;E$192,H,U;D	U,U;A(L)(U),U;A	U,132a;z	·_consts+944(SB),(U,J);E$204,H,F;D	F,F;A(L)(F),F;A	F,160a;E$200,H,F;D	F,F;A(L)(F),F;A	F,156a;E$212,H,F;D	F,F;A(L)(F),F;A	F,152a;E$208,H,F;D	F,F;A(L)(F),F;A	F,148a;E$220,H,F;D	F,F;A(L)(F),F;A	F,112a;E$216,H,F;D	F,F;A(L)(F),F;A	F,108a;E$228,H,F;D	F,F;A(L)(F),F;A	F,104a;E$224,H,F;D	F,F;A(L)(F),F;A	F,100a;E$236,H,F;D	F,F;A(L)(F),F;A	F,128a;E$232,H,F;D	F,F;A(L)(F),F;A	F,124a;E$244,H,F;D	F,F;A(L)(F),F;A	F,120a;E$240,H,H;D	H,H;A(L)(H),H;A	H,116a;E$15,O,F;D	F,F;C	F,304a;E$14,O,F;D	F,F;C	F,296a;E$13,O,F;D	F,F;C	F,288a;E$12,O,F;D	F,F;C	F,280a;E$11,O,F;D	F,F;C	F,272a;E$10,O,F;D	F,F;C	F,264a;E$9,O,F;D	F,F;C	F,256a;E$8,O,F;D	F,F;C	F,248a;E$7,O,F;D	F,F;C	F,240a;E$6,O,F;D	F,F;C	F,232a;E$5,O,F;D	F,F;C	F,224a;E$4,O,F;D	F,F;C	F,216a;E$3,O,F;D	F,F;C	F,208a;E$2,O,F;D	F,F;C	F,200a;E$1,O,F;D	F,F;C	F,192a;D	O,O;C	O,184a;AI$16,R,O;s	O,R,O;C$4278255360,H;r	O,H,O;AI$8,R,R;s	O>>8,R,O;s	O,V,R;s	c,R,V;AI$16,k,c;s	c,k,c;r	c,H,c;AI$8,k,k;s	c>>8,k,c;s	c,V,V;q$6,V,$26,k;r$1020,k,k;E	U,k,k;D	k,k;A(L)(k),k;r$255,V,F;E	F<<2,J,F;D	F,F;A(L)(F),F;q$14,V,$18,K;r$1020,K,K;E	M,K,K;D	K,K;A(L)(K),K;q$22,V,$10,V;r$1020,V,V;E	W,V,V;D	V,V;A(L)(V),V;s	k,F,k;s	K,k,K;s	V,K,K;E	K,R,R;q$6,R,$26,V;r$1020,V,V;E	U,V,V;D	V,V;A(L)(V),V;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,F;r$1020,F,F;E	M,F,F;D	F,F;A(L)(F),F;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	V,k,V;s	F,V,V;s	R,V,R;E	K,R,K;q$6,K,$26,V;r$1020,V,V;E	U,V,V;D	V,V;A(L)(V),V;r$255,K,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,K,$18,F;r$1020,F,F;E	M,F,F;D	F,F;A(L)(F),F;q$22,K,$10,K;r$1020,K,K;E	W,K,K;D	K,K;A(L)(K),K;s	V,k,V;s	F,V,V;s	K,V,K;E	K,R,R;AI$16,n,V;s	V,n,V;r	V,H,V;AI$8,n,k;s	V>>8,k,V;s	V,K,K;s	t,K,V;AI$16,Y,k;s	k,Y,k;r	k,H,H;AI$8,Y,Y;s	H>>8,Y,H;s	H,R,H;s	w,H,Y;s	Y,V,R;q$6,R,$26,V;r$1020,V,V;E	U,V,V;D	V,V;A(L)(V),V;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	V,k,V;s	n,V,V;s	R,V,R;E	R,Y,Y;q$6,Y,$26,V;r$1020,V,V;E	U,V,V;D	V,V;A(L)(V),V;r$255,Y,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,Y,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	V,k,V;s	n,V,V;s	Y,V,Y;E	Y,R,R;q$6,R,$26,V;r$1020,V,V;E	U,V,V;D	V,V;A(L)(V),V;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	V,k,V;s	V,n,V;s	R,V,R;s	c,R,V;E	R,Y,Y;s	O,Y,Y;s	AR,Y,O;s	AE,V,R;s	O,R,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	n,c,c;s	R,c,R;E	R,O,O;q$6,O,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,O,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,O,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,O,$10,O;r$1020,O,O;E	W,O,O;D	O,O;A(L)(O),O;s	c,k,c;s	n,c,c;s	O,c,O;E	O,R,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	c,n,c;s	R,c,R;s	K,R,K;E	R,O,O;s	H,O,H;s	Ak,H,O;s	AY,K,R;s	O,R,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	n,c,c;s	R,c,R;E	R,O,O;q$6,O,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,O,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,O,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,O,$10,O;r$1020,O,O;E	W,O,O;D	O,O;A(L)(O),O;s	c,k,c;s	n,c,c;s	O,c,O;E	R,O,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	n,c,c;s	c,R,R;s	V,R,V;E	R,O,O;s	Y,O,Y;s	Ad,Y,O;s	Aj,V,R;s	O,R,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	n,c,c;s	R,c,R;E	R,O,O;q$6,O,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,O,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,O,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,O,$10,O;r$1020,O,O;E	W,O,O;D	O,O;A(L)(O),O;s	c,k,c;s	n,c,c;s	O,c,O;E	R,O,R;q$6,R,$26,c;r$1020,c,c;E	U,c,c;D	c,c;A(L)(c),c;r$255,R,k;E	k<<2,J,k;D	k,k;A(L)(k),k;q$14,R,$18,n;r$1020,n,n;E	M,n,n;D	n,n;A(L)(n),n;q$22,R,$10,R;r$1020,R,R;E	W,R,R;D	R,R;A(L)(R),R;s	c,k,c;s	n,c,c;s	c,R,R;s	K,R,K;E	R,O,O;s	H,O,H;s	H,Q,Q;s	K,AD,O;s	Q,O,O;q$6,O,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,O,c;E	c<<2,J,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	M,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	W,O,O;D	O,O;A(L)(O),O;s	R,c,R;s	k,R,R;s	O,R,O;E	O,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,c;E	c<<2,J,c;D	c,c;A(L)(c),c;q$14,Q,$18,k;r$1020,k,k;E	M,k,k;D	k,k;A(L)(k),k;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,c,R;s	k,R,R;s	Q,R,Q;E	O,Q,O;q$6,O,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,O,c;E	c<<2,J,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	M,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	W,O,O;D	O,O;A(L)(O),O;s	R,c,R;s	k,R,R;s	O,R,O;s	V,O,R;E	O,Q,Q;s	Y,Q,Q;s	Q,G,G;A	164a,Y;s	R,Y,Y;s	G,Y,Y;q$6,Y,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	c,O,O;s	Y,O,Y;E	Y,G,G;q$6,G,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,G,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,G,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,G,$10,G;r$1020,G,G;E	W,G,G;D	G,G;A(L)(G),G;s	O,V,O;s	c,O,O;s	G,O,G;E	Y,G,Y;q$6,Y,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	c,O,O;s	Y,O,Y;s	K,Y,K;E	Y,G,G;s	H,G,H;A	140a,G;s	H,G,G;A	144a,Y;s	K,Y,Y;s	G,Y,Y;q$6,Y,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	O,c,O;s	O,Y,Y;E	G,Y,G;q$6,G,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,G,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,G,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,G,$10,G;r$1020,G,G;E	W,G,G;D	G,G;A(L)(G),G;s	O,V,O;s	c,O,O;s	G,O,G;E	G,Y,Y;q$6,Y,$26,O;r$1020,O,O;E	U,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	c,O,O;s	Y,O,Y;s	R,Y,O;E	Y,G,G;s	G,Q,G;A	132a,Q;s	G,Q,Q;A	136a,Y;s	O,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	R,Y,Y;E	Q,Y,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	K,Y,K;E	Q,Y,Q;s	Q,H,H;A	156a,Q;s	H,Q,Q;A	160a,Y;s	K,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	O,Y,O;E	Y,Q,Q;s	Q,G,G;A	148a,Q;s	G,Q,Q;A	152a,Y;s	O,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	K,Y,K;E	Y,Q,Q;s	H,Q,H;A	108a,Q;s	Q,H,Q;A	112a,Y;s	K,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Y,Q,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	O,Y,O;E	Y,Q,Q;s	G,Q,G;A	100a,Q;s	Q,G,Q;A	104a,Y;s	O,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Y,Q,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	K,Y,K;E	Y,Q,Q;s	H,Q,H;A	124a,Q;s	Q,H,Q;A	128a,Y;s	K,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Y,Q,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;s	O,Y,O;E	Y,Q,Q;s	G,Q,G;A	116a,Q;s	Q,G,Q;A	120a,Y;s	O,Y,Y;s	Q,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	c,R,R;s	Y,R,Y;E	Y,Q,Q;q$6,Q,$26,R;r$1020,R,R;E	U,R,R;D	R,R;A(L)(R),R;r$255,Q,V;E	V<<2,J,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	M,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	W,Q,Q;D	Q,Q;A(L)(Q),Q;s	R,V,R;s	c,R,R;s	Q,R,Q;E	Y,Q,Y;q$6,Y,$26,R;r$1020,R,R;E	U,R,U;D	U,U;A(L)(U),U;r$255,Y,R;E	R<<2,J,J;D	J,J;A(L)(J),J;q$14,Y,$18,R;r$1020,R,R;E	M,R,M;D	M,M;A(L)(M),M;q$22,Y,$10,Y;r$1020,Y,Y;E	W,Y,Y;D	Y,Y;A(L)(Y),Y;s	U,J,J;s	M,J,J;s	Y,J,J;s	K,J,K;q$8,K,$24,M;q$16,K,$16,U;q$24,K,$8,Y;E	J,Q,J;s	H,J,H;q$8,H,$24,J;q$16,H,$16,Q;q$24,H,$8,W;A	172a,R;s	R,H,R;A	168a,V;s	K,V,V;s	R,V,V;q$6,V,$26,c;r$1020,c,c;r$255,V,k;q$14,V,$18,n;r$1020,n,n;q$22,V,$10,V;r$1020,V,V;C	304a,t;u	K,(L)(t);C	296a,K;u	M,(L)(K);C	288a,K;u	U,(L)(K);C	280a,K;u	Y,(L)(K);C	272a,K;u	H,(L)(K);C	264a,H;u	J,(L)(H);C	256a,H;u	Q,(L)(H);C	248a,H;u	W,(L)(H);z	·_consts+960(SB),(H,K);E	n,H,J;D	J,J;A(L)(J),J;E	V,K,M;D	M,M;A(L)(M),M;z	·_consts+944(SB),(Q,U);E	c,Q,Y;D	Y,Y;A(L)(Y),Y;E	k<<2,U,W;D	W,W;A(L)(W),W;s	Y,W,Y;s	J,Y,J;s	M,J,J;E	J,R,M;q$6,M,$26,Y;r$1020,Y,Y;E	Y,Q,Y;D	Y,Y;A(L)(Y),Y;r$255,M,W;E	W<<2,U,W;D	W,W;A(L)(W),W;q$14,M,$18,R;r$1020,R,R;E	H,R,R;D	R,R;A(L)(R),R;q$22,M,$10,M;r$1020,M,M;E	M,K,M;D	M,M;A(L)(M),M;s	Y,W,Y;s	R,Y,Y;s	M,Y,M;E	M,J,J;q$6,J,$26,Y;r$1020,Y,Y;E	Q,Y,Q;D	Q,Q;A(L)(Q),Q;r$255,J,Y;E	Y<<2,U,U;D	U,U;A(L)(U),U;q$14,J,$18,Y;r$1020,Y,Y;E	H,Y,H;D	H,H;A(L)(H),H;q$22,J,$10,J;r$1020,J,J;E	K,J,K;D	K,K;A(L)(K),K;s	Q,U,J;s	H,J,H;s	K,H,H;s	H,O,K;C	240a,J;u	K,(L)(J);q$8,K,$24,J;C	232a,Q;u	J,(L)(Q);q$16,K,$16,J;C	224a,Q;u	J,(L)(Q);q$24,K,$8,K;C	216a,J;u	K,(L)(J);E	H,M,H;s	H,G,H;C	208a,K;u	H,(L)(K);q$8,H,$24,K;C	200a,G;u	K,(L)(G);q$16,H,$16,K;C	192a,G;u	K,(L)(G);q$24,H,$8,H;C	184a,K;u	H,(L)(K);S	a4;a3:D	Q,U;A(L)(U),U;A	U,96a;E$132,H,W;D	W,W;A(L)(W),W;A	W,92a;E$8,Y,R;D	R,R;A(L)(R),R;E$248,H,V;D	V,V;A(L)(V),V;E$252,H,c;D	c,c;A(L)(c),c;E$12,Y,k;D	k,k;A(L)(k),k;E$4,Y,n;D	n,n;A(L)(n),n;E$244,H,t;D	t,t;A(L)(t),t;D	Y,Y;A(L)(Y),Y;E$240,H,w;D	w,w;A(L)(w),w;z	·_consts+960(SB),(AE,AR);E$236,H,AY;D	AY,AY;A(L)(AY),AY;E$232,H,Ak;D	Ak,Ak;A(L)(Ak),Ak;E$228,H,Aj;D	Aj,Aj;A(L)(Aj),Aj;E$224,H,Ad;D	Ad,Ad;A(L)(Ad),Ad;E$220,H,AD;D	AD,AD;A(L)(AD),AD;E$216,H,Q;D	Q,Q;A(L)(Q),Q;z	·_consts+944(SB),(K,G);E$212,H,J;D	J,J;A(L)(J),J;E$208,H,F;D	F,F;A(L)(F),F;E$204,H,M;D	M,M;A(L)(M),M;A	M,80a;E$200,H,W;D	W,W;A(L)(W),W;E$196,H,U;D	U,U;A(L)(U),U;A	U,88a;E$192,H,U;D	U,U;A(L)(U),U;A	U,84a;E$188,H,U;D	U,U;A(L)(U),U;A	U,56a;E$184,H,U;D	U,U;A(L)(U),U;A	U,52a;E$180,H,U;D	U,U;A(L)(U),U;A	U,48a;E$176,H,U;D	U,U;A(L)(U),U;A	U,68a;E$172,H,U;D	U,U;A(L)(U),U;A	U,64a;E$168,H,U;D	U,U;A(L)(U),U;A	U,60a;E$164,H,U;D	U,U;A(L)(U),U;A	U,76a;E$160,H,U;D	U,U;A(L)(U),U;A	U,72a;E$156,H,U;D	U,U;A(L)(U),U;A	U,36a;E$152,H,U;D	U,U;A(L)(U),U;A	U,32a;E$148,H,U;D	U,U;A(L)(U),U;A	U,28a;E$144,H,U;D	U,U;A(L)(U),U;A	U,24a;E$140,H,U;D	U,U;A(L)(U),U;A	U,44a;E$136,H,H;D	H,H;A(L)(H),H;A	H,40a;E$15,O,U;D	U,U;C	U,304a;E$14,O,U;D	U,U;C	U,296a;E$13,O,U;D	U,U;C	U,288a;E$12,O,U;D	U,U;C	U,280a;E$11,O,U;D	U,U;C	U,272a;E$10,O,U;D	U,U;C	U,264a;E$9,O,U;D	U,U;C	U,256a;E$8,O,U;D	U,U;C	U,248a;E$7,O,U;D	U,U;C	U,240a;E$6,O,U;D	U,U;C	U,232a;E$5,O,U;D	U,U;C	U,224a;E$4,O,U;D	U,U;C	U,216a;E$3,O,U;D	U,U;C	U,208a;E$2,O,U;D	U,U;C	U,200a;E$1,O,U;D	U,U;C	U,192a;D	O,O;C	O,184a;AI$16,R,O;s	O,R,O;C$4278255360,U;r	O,U,O;AI$8,R,R;s	O>>8,R,O;s	O,V,R;s	c,R,V;AI$16,k,c;s	c,k,c;r	c,U,c;AI$8,k,k;s	c>>8,k,c;s	c,V,V;q$6,V,$26,k;r$1020,k,k;E	K,k,k;D	k,k;A(L)(k),k;r$255,V,H;E	H<<2,G,H;D	H,H;A(L)(H),H;q$14,V,$18,M;r$1020,M,M;E	AE,M,M;D	M,M;A(L)(M),M;q$22,V,$10,V;r$1020,V,V;E	AR,V,V;D	V,V;A(L)(V),V;s	k,H,H;s	M,H,H;s	V,H,H;E	H,R,M;q$6,M,$26,R;r$1020,R,R;E	K,R,R;D	R,R;A(L)(R),R;r$255,M,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,M,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,M,$10,M;r$1020,M,M;E	AR,M,M;D	M,M;A(L)(M),M;s	R,V,R;s	k,R,R;s	M,R,M;E	H,M,H;q$6,H,$26,R;r$1020,R,R;E	K,R,R;D	R,R;A(L)(R),R;r$255,H,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,H,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,H,$10,H;r$1020,H,H;E	AR,H,H;D	H,H;A(L)(H),H;s	R,V,R;s	k,R,R;s	H,R,H;E	H,M,M;AI$16,n,R;s	R,n,R;r	R,U,R;AI$8,n,V;s	R>>8,V,R;s	R,H,H;s	t,H,R;AI$16,Y,V;s	V,Y,V;r	V,U,U;AI$8,Y,Y;s	U>>8,Y,U;s	U,M,M;s	w,M,U;s	U,R,Y;q$6,Y,$26,R;r$1020,R,R;E	K,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,Y,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	k,R,R;s	Y,R,Y;E	Y,U,U;q$6,U,$26,R;r$1020,R,R;E	K,R,R;D	R,R;A(L)(R),R;r$255,U,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,U,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	R,V,R;s	k,R,R;s	U,R,U;E	U,Y,Y;q$6,Y,$26,R;r$1020,R,R;E	K,R,R;D	R,R;A(L)(R),R;r$255,Y,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,Y,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	R,V,R;s	R,k,R;s	Y,R,Y;s	c,Y,R;E	Y,U,U;s	O,U,U;s	Ak,U,Y;s	AY,R,O;s	Y,O,O;q$6,O,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,O,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	AR,O,O;D	O,O;A(L)(O),O;s	V,c,V;s	k,V,V;s	O,V,O;E	O,Y,Y;q$6,Y,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,Y,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,Y,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	V,c,V;s	k,V,V;s	Y,V,Y;E	Y,O,O;q$6,O,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,O,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	AR,O,O;D	O,O;A(L)(O),O;s	V,c,V;s	V,k,V;s	O,V,O;s	H,O,H;E	O,Y,Y;s	M,Y,M;s	Ad,M,Y;s	Aj,H,O;s	Y,O,O;q$6,O,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,O,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	AR,O,O;D	O,O;A(L)(O),O;s	V,c,V;s	k,V,V;s	O,V,O;E	O,Y,Y;q$6,Y,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,Y,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,Y,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	V,c,V;s	k,V,V;s	Y,V,Y;E	O,Y,O;q$6,O,$26,V;r$1020,V,V;E	K,V,V;D	V,V;A(L)(V),V;r$255,O,c;E	c<<2,G,c;D	c,c;A(L)(c),c;q$14,O,$18,k;r$1020,k,k;E	AE,k,k;D	k,k;A(L)(k),k;q$22,O,$10,O;r$1020,O,O;E	AR,O,O;D	O,O;A(L)(O),O;s	V,c,V;s	k,V,V;s	V,O,O;s	R,O,R;E	O,Y,Y;s	U,Y,U;s	Q,U,Q;s	AD,R,Y;s	Q,Y,Y;q$6,Y,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	AE,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	c,O,O;s	Y,O,Y;E	Y,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,Q,$18,c;r$1020,c,c;E	AE,c,c;D	c,c;A(L)(c),c;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,V,O;s	c,O,O;s	Q,O,Q;E	Y,Q,Y;q$6,Y,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Y,V;E	V<<2,G,V;D	V,V;A(L)(V),V;q$14,Y,$18,c;r$1020,c,c;E	AE,c,c;D	c,c;A(L)(c),c;q$22,Y,$10,Y;r$1020,Y,Y;E	AR,Y,Y;D	Y,Y;A(L)(Y),Y;s	O,V,O;s	c,O,O;s	O,Y,Y;s	H,Y,H;E	Y,Q,Q;s	M,Q,M;s	M,F,Q;s	H,J,J;s	Q,J,J;q$6,J,$26,Y;r$1020,Y,Y;E	K,Y,Y;D	Y,Y;A(L)(Y),Y;r$255,J,O;E	O<<2,G,O;D	O,O;A(L)(O),O;q$14,J,$18,V;r$1020,V,V;E	AE,V,V;D	V,V;A(L)(V),V;q$22,J,$10,J;r$1020,J,J;E	AR,J,J;D	J,J;A(L)(J),J;s	Y,O,Y;s	V,Y,Y;s	J,Y,J;E	J,Q,Q;q$6,Q,$26,Y;r$1020,Y,Y;E	K,Y,Y;D	Y,Y;A(L)(Y),Y;r$255,Q,O;E	O<<2,G,O;D	O,O;A(L)(O),O;q$14,Q,$18,V;r$1020,V,V;E	AE,V,V;D	V,V;A(L)(V),V;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	Y,O,Y;s	V,Y,Y;s	Q,Y,Q;E	Q,J,J;q$6,J,$26,Y;r$1020,Y,Y;E	K,Y,Y;D	Y,Y;A(L)(Y),Y;r$255,J,O;E	O<<2,G,O;D	O,O;A(L)(O),O;q$14,J,$18,V;r$1020,V,V;E	AE,V,V;D	V,V;A(L)(V),V;q$22,J,$10,J;r$1020,J,J;E	AR,J,J;D	J,J;A(L)(J),J;s	Y,O,Y;s	V,Y,Y;s	J,Y,J;s	R,J,Y;E	J,Q,J;s	U,J,J;s	J,W,Q;A	80a,U;s	Y,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	H,U,H;E	U,Q,Q;s	Q,M,M;A	84a,Q;s	M,Q,Q;A	88a,U;s	H,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	O,U,U;E	Q,U,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	Y,U,Y;E	Q,U,Q;s	Q,J,J;A	52a,Q;s	J,Q,Q;A	56a,U;s	Y,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	O,R,O;s	O,U,U;E	Q,U,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	H,U,H;E	U,Q,Q;s	Q,M,M;A	68a,Q;s	M,Q,Q;A	48a,U;s	H,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	Y,U,Y;E	U,Q,Q;s	J,Q,J;A	60a,Q;s	J,Q,Q;A	64a,U;s	Y,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	H,U,H;E	U,Q,Q;s	M,Q,M;A	72a,Q;s	Q,M,Q;A	76a,U;s	H,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	Y,U,Y;E	U,Q,Q;s	J,Q,J;A	32a,Q;s	Q,J,Q;A	36a,U;s	Y,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	H,U,H;E	U,Q,Q;s	M,Q,M;A	24a,Q;s	Q,M,Q;A	28a,U;s	H,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;s	Y,U,Y;E	U,Q,Q;s	J,Q,J;A	40a,Q;s	Q,J,Q;A	44a,U;s	Y,U,U;s	Q,U,U;q$6,U,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,U,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,U,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	O,W,O;s	R,O,O;s	U,O,U;E	U,Q,Q;q$6,Q,$26,O;r$1020,O,O;E	K,O,O;D	O,O;A(L)(O),O;r$255,Q,W;E	W<<2,G,W;D	W,W;A(L)(W),W;q$14,Q,$18,R;r$1020,R,R;E	AE,R,R;D	R,R;A(L)(R),R;q$22,Q,$10,Q;r$1020,Q,Q;E	AR,Q,Q;D	Q,Q;A(L)(Q),Q;s	O,W,O;s	R,O,O;s	Q,O,Q;E	U,Q,U;q$6,U,$26,O;r$1020,O,O;E	K,O,K;D	K,K;A(L)(K),K;r$255,U,O;E	O<<2,G,G;D	G,G;A(L)(G),G;q$14,U,$18,O;r$1020,O,O;E	AE,O,O;D	O,O;A(L)(O),O;q$22,U,$10,U;r$1020,U,U;E	AR,U,U;D	U,U;A(L)(U),U;s	K,G,K;s	O,K,K;s	U,K,K;s	H,K,H;q$8,H,$24,G;q$16,H,$16,U;q$24,H,$8,O;E	K,Q,K;s	M,K,K;q$8,K,$24,M;q$16,K,$16,Q;q$24,K,$8,W;A	96a,R;s	R,K,R;A	92a,V;s	H,V,V;s	R,V,V;q$6,V,$26,c;r$1020,c,c;r$255,V,k;q$14,V,$18,n;r$1020,n,n;q$22,V,$10,V;r$1020,V,V;C	304a,t;u	H,(L)(t);C	296a,H;u	G,(L)(H);C	288a,H;u	U,(L)(H);C	280a,H;u	O,(L)(H);C	272a,H;u	K,(L)(H);C	264a,H;u	M,(L)(H);C	256a,H;u	Q,(L)(H);C	248a,H;u	W,(L)(H);z	·_consts+944(SB),(H,K);E	c,H,G;D	G,G;A(L)(G),G;E	k<<2,K,M;D	M,M;A(L)(M),M;z	·_consts+960(SB),(Q,U);E	n,Q,O;D	O,O;A(L)(O),O;E	V,U,W;D	W,W;A(L)(W),W;s	G,M,G;s	O,G,G;s	W,G,G;E	G,R,M;q$6,M,$26,O;r$1020,O,O;E	H,O,O;D	O,O;A(L)(O),O;r$255,M,W;E	W<<2,K,W;D	W,W;A(L)(W),W;q$14,M,$18,R;r$1020,R,R;E	Q,R,R;D	R,R;A(L)(R),R;q$22,M,$10,M;r$1020,M,M;E	U,M,M;D	M,M;A(L)(M),M;s	O,W,O;s	R,O,O;s	M,O,M;E	M,G,G;q$6,G,$26,O;r$1020,O,O;E	H,O,H;D	H,H;A(L)(H),H;r$255,G,O;E	O<<2,K,K;D	K,K;A(L)(K),K;q$14,G,$18,O;r$1020,O,O;E	Q,O,Q;D	Q,Q;A(L)(Q),Q;q$22,G,$10,G;r$1020,G,G;E	U,G,G;D	G,G;A(L)(G),G;s	H,K,H;s	Q,H,H;s	G,H,H;s	H,Y,K;C	240a,G;u	K,(L)(G);q$8,K,$24,G;C	232a,Q;u	G,(L)(Q);q$16,K,$16,G;C	224a,Q;u	G,(L)(Q);q$24,K,$8,K;C	216a,G;u	K,(L)(G);E	H,M,H;s	H,J,H;C	208a,K;u	H,(L)(K);q$8,H,$24,K;C	200a,G;u	K,(L)(G);q$16,H,$16,K;C	192a,G;u	K,(L)(G);q$24,H,$8,H;C	184a,K;u	H,(L)(K);a4:A	20a,H;A	180a,K;E	K,H,H
A	l3+20(FP),G
X	K,G,J;T	H,J;AJ	a1;S	a0

TEXT ·Fn22805(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	J,72a;X$32,J,J;A	J,80(F);C$28,H;C$9130771,K;C$51,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;Z	F,a4;A	F,84a;C	32(J),K;D	F,G
A	l0+8(FP),L
A	L,(K)(G);N	L,a0;C	l,K;S	a1;a0:E$4,L,G;D	G,G;A(K)(G),K;a1:A	K,80a;C	J,F;C$9420218,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	72a,K;X$20,K,G
C	m+0(FP),J
C	32(J),L;X$4,K,M;D	M,M;C$-1,Q;A	Q,(L)(M);X$8,K,M;D	M,M;A	F,(L)(M);X$12,K,M;D	M,M;C$9420218,Q;A	Q,(L)(M);X$16,K,K;D	K,K;C$4,M;A	M,(L)(K);D	G,K;C$8464842,M;A	M,(L)(K);A	84a,K;E$20,K,H;A	H,76a;C	J,F;C	G,K;C	l,G;A	80a,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn20070(SB);A 32a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a3;C	K,F;A	76a,H;C F,8a;A H,16a;P ·gcasmFwdFn20067(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	K,J;A	84a,F;S	a5;a4:C	l,F;a5:A	72a,H;A	H,80(J)
A F,r0+16(FP)
g(f)

TEXT ·Fn22824(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;D	L,L;A(M)(L),Q;Z	Q,a3;D	K,U;A(M)(U),Y;E	Q,Y,O;T	O,G;AJ	a2
C	F,m+0(FP)
C F,8a;P ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9128040,H;C$70,K;C$9141870,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C$57,H;C$786691,K;C	l,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	l,F
A F,r0+32(FP)
g(f)
a1:C	l,F
A F,r0+32(FP)
g(f)
a2:C	M,80a;C	L,72a;C	U,64a;D	J,J;A(M)(J),K;E	Y,H,H;C	Q,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	64a,J;C	80a,L;A(L)(J),M;C	72a,Q;A(L)(Q),U;E	M,U,M;A	M,(L)(J);A	l,(L)(Q);a3:C$1,F
A F,r0+32(FP)
g(f)

TEXT ·Fn22825(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$56,H,M;D	M,M;j(L)(M),Q;r$7,Q,U;C$14,Y;X	U,Y,U;T	U,G;AJ	a0;C$-1,F;S	a1;a0:E$64,H,Y;D	Y,Y;C	l,(L)(Y);E$71,H,Y;D	Y,Y;u	J,(L)(Y);q$8,J,$24,Y;E$70,H,O;D	O,O;u	Y,(L)(O);q$16,J,$16,Y;E$69,H,O;D	O,O;u	Y,(L)(O);q$24,J,$8,J;E$68,H,Y;D	Y,Y;u	J,(L)(Y);C$191,J;r	J,Q,J;u	J,(L)(M);E$57,H,H;C	U,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	l,F;a1:T$0,F;AK	EQ,F
A F,r0+24(FP)
g(f)

TEXT ·Fn22834(SB),$48-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),U
A	80(F),U;A	96(F),Y;X	Y,U,Y;T$65536,Y;AU	a0;P Hp16(SB);S	ac;a0:C	32(F),Y;X$32,U,U;A	U,80(F);E$204,H,U;D	U,U;A(Y)(U),O;E$8,O,O;D	O,O;A(Y)(O),Y;z	56(F),(O,W);AC	W,Y;AJ	ab;E	Y<<4,O,Y;z(Y),(Y,AD);C	Ty5(SB),O;AC	O,Y;v	aa
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
A	M,l5+28(FP)
A	Q,l6+32(FP)
C	U,32a;C(AD),J;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a3;N	F,a1;C	l,H;S	a5;a1:C	32(J),L;C	32a,M;A(L)(M),Q;E$12,Q,Q;D	Q,Q;A(L)(Q),L;z	56(J),(Q,U);AC	U,L;AJ	a9;E	L<<4,Q,L;z(L),(F,AD);C	Ty7(SB),H;AC	H,F;v	a8;C(AD),L;C	J,F
A	l0+8(FP),H
A	l3+20(FP),K
A	l4+24(FP),G
A	l5+28(FP),J
P(L)
C	m+0(FP),L
A	40(L),M;N	M,a3;N	F,a2;C	L,J;C	l,H;S	a5;a2:C	32(L),G
A	l0+8(FP),H
E$12,H,J;D	J,J;C$16,M;A	M,(G)(J);C	32a,J;A(G)(J),J;E$16,J,J;D	J,J;A(G)(J),G;z	56(L),(J,M);AC	M,G;AJ	a7;E	G<<4,J,G;z(G),(F,AD);C	Ty1(SB),G;AC	G,F;v	a6;C(AD),G;C	L,F
A	l6+32(FP),K
P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a4;a3:C	l,F
A F,r0+40(FP)
g(f)
a4:T$0,F;AK	NE,H;C	G,J;a5:A	80(J),K;E$32,K,K;A	K,80(J);C	H,F
A F,r0+40(FP)
g(f)
a6:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:C	Y,F;C	O,H;C	Ty2(SB),K;P	Tsig(SB);ab:P	Tbnd(SB);ac:AT$0;S	ac

TEXT ·Fn2284(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;S	a1;a0:E$1,H,H;a1:D	H,G;j(K)(G),G;X$9,G,J;T$5,J;Aq	a0;T$32,G;AA	a0
C	F,m+0(FP)
A	H,68a;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;Z	F,a2;A	68a,H;E	H,F,K
C	m+0(FP),G
C	32(G),G;X$1,K,K;S	a4;a2:A	68a,F
A F,r0+16(FP)
g(f)
a3:X$1,K,K;a4:D	K,J;j(G)(J),J;X$9,J,L;T$5,L;AK	HS,L;T$32,J;AK	NE,J;AS	J,L;AA	a3;E$1,K,K;D	K,K;u	l,(G)(K);S	a2

TEXT ·Fn2295(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,M;A	M,64a;A	M,80(F);C	·_consts+120(SB),M;A	l,(J)(M);X$4,L,K;C	G,H;C$8,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37978(SB);C 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;C	32(J),L;A	68a,M;X$4,M,Q;D	Q,Q;A(L)(Q),Q;D	Q,Q;j(L)(Q),Q;N	Q,a0;C	·_consts+120(SB),Q;A(L)(Q),Q;N	Q,a0;A	64a,M;D	M,Q;C	F,(L)(Q);C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
C$8442292,G;C	M,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn11088(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a6;AO$31,F,a7;C	32(L),K;C	L,J;A	68a,M;C	K,L;a0:
A	l1+12(FP),F
Z	F,a5
A	l0+8(FP),K
C$9510960,G;s	G,K,G;X$1,F,Q;AS$3,G;AA	a1;C	K,F;C$9510960,H;S	ac;a1:T$1,F;AA	a4;C	·_consts+128(SB),G;j(L)(G),G;N	G,a2;C	K,F;C$9510960,H;S	ac;a2:T$4,Q;AJ	a3;C	K,F;C$9510960,H;S	ac;a3:C	K,F;C$9510960,H;S	ab;a4:C	K,F;C$9510960,H;S	a9;a5:C$9510960,F;S	a8;a6:C	l,F
A F,r0+24(FP)
g(f)
a7:A	68a,H;A	H,80(L)
A	l0+8(FP),F
A F,r0+24(FP)
g(f)
a8:C	F,H;C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),L
S	a7;a9:D	K,K;u	l,(L)(K);C	H,F;S	a8;aa:C	Q,H;C	G,Q;ab:D	H,G;A(L)(G),G;C$16843008,U;X	G,U,Y;AN	G,Y,Y;C$-2139062144,O;r	O,Y,Y;C$2139062144,O;AQ	O,Y;v	ae;D	K,Y;A	G,(L)(Y);X$4,Q,G;E$4,K,K;E$4,H,Q;T$3,G;Aa	aa;C	Q,H;C	G,Q;ac:N	Q,ae;S	a9;ad:X$1,Q,Q;C	G,H;ae:D	H,G;j(L)(G),G;D	K,U;u	G,(L)(U);Z	G,a9;E$1,K,K;E$1,H,G;T$1,Q;v	ad;C	G,H;S	a9

TEXT ·Fn22985(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;E$16,H,M;D	M,M;y(L)(M),M;C$36,Q;AS	M,Q;v	aa;AO$3,M,a6;D	H,H;AB(L)(H),F0;AB	·gcf64_c3dfffffffffffff(SB),F1;Ac	F1,F0;BMI	a5;AB	·gcf64_43dfffffffffffff(SB),F1;Ac	F0,F1;BMI	a4;Ac	F0,F0;AA	a0;C	l,H;S	a3;a0:AB	·gcf64_c3e0000000000000(SB),F1;Ac	F1,F0;Aa	a1;C$-9223372036854775808,H;S	a3;a1:AB	·gcf64_43e0000000000000(SB),F1;Ac	F0,F1;Aa	a2;C$9223372036854775807,H;S	a3;a2:FCVTZSD	F0,H;a3:C	H,F
A F,r0+16(FP)
g(f)
a4:C$-1,F
A F,r0+16(FP)
g(f)
a5:C	l,F
A F,r0+16(FP)
g(f)
a6:C$18,Q;AS	M,Q;v	a7;C	l,M;S	a9;a7:E$8,H,M;D	M,M;A(L)(M),Q;N	Q,a8;C	l,M;S	a9;a8:
C	F,m+0(FP)
A	80(F),Q;A	Q,76a;X$16,Q,U;A	U,80(F);X$8,Q,U;D	U,U;C	U,80a;C	l,(L)(U);A(L)(M),M;E$12,H,U;D	U,U;A(L)(U),G;E$18,H,U;D	U,U;j(L)(U),J;X$8,Q,K;C	M,H;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn23037(SB);A 32a,F
C	m+0(FP),L
C	32(L),M;C	80a,Q;C(M)(Q),M;A	76a,Q;A	Q,80(L);a9:C	M,F
A F,r0+16(FP)
g(f)
aa:D	H,H;C(L)(H),F
A F,r0+16(FP)
g(f)

TEXT ·Fn2299(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),H
C	F,K
C	m+0(FP),F
C F,8a;d(H,K),16a;P ·gcasmFwdFn13708(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;C	32(K),G
A	l1+12(FP),J
D	J,L;A(G)(L),G;N	G,a0;C	l,H;S	a4;a0:A	F,72a;E$4,J,J;S	a2;a1:E$8,G,J;C	K,G;C	F,K;a2:A	G,80a;A	J,84a;C	K,F;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	80a,H;C	F,K
C	m+0(FP),F
C F,8a;d(H,K),16a;P ·gcasmFwdFn13708(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;A	F,68a;A	72a,H;C	F,G;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn38006(SB);A 24a,F;A	F,64a
C	m+0(FP),F
A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),K;A	64a,H;N	H,a3;A	84a,G;E$4,G,J;D	J,J;A(K)(J),K;N	K,a1;A	72a,F
C	m+0(FP),K
C	l,H;S	a4;a3:A	84a,G;D	G,G;A(K)(G),K;A	72a,F;C	K,H
C	m+0(FP),K
a4:A	H,76a;C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a5;A	76a,F
A F,r0+16(FP)
g(f)
a5:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn23056(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),Q;E$108,H,U;D	U,U;A(Q)(U),Y;E$112,H,O;D	O,O;A(Q)(O),O;T	Y,O;AZ	a1
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn23044(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;Z	Q,a0;C	l,F
A F,r0+32(FP)
g(f)
a0:
A F,r0+32(FP)
g(f)
a1:E$1,Y,O;A	O,(Q)(U);E$104,H,H;D	H,H;A(Q)(H),H;AV$2,Y,U;E	U<<2,U,U;E	H,U,H;E$16,H,U;D	U,U;A	M,(Q)(U);E$12,H,M;D	M,M;A	L,(Q)(M);E$8,H,L;D	L,L;A	J,(Q)(L);E$4,H,J;D	J,J;A	G,(Q)(J);E$2,H,G;D	G,G;AG	l,(Q)(G);D	H,G;u	K,(Q)(G);E$1,H,H;D	H,H;C$-3,K;u	K,(Q)(H);C	Y,F
A F,r0+32(FP)
g(f)

TEXT ·Fn23170(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	aa;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$4,H,G;D	G,G;A(J)(G),G;E$448,G,L;D	L,L;A(J)(L),L;N	L,a1;C	l,H;S	a7;a1:E$456,G,M;D	M,M;A(J)(M),K;AW$31,K,a5;E$452,G,G;D	G,G;z	56(F),(Q,U);A(J)(G),H;AC	U,L;AJ	a9;E	L<<4,Q,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	a8
C	F,m+0(FP)
C	M,32a;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a4;C	32(G),H;Z	F,a2;C	32a,K;A(H)(K),J;E$1,J,J;S	a3;a2:C	32a,K;C$-1,J;a3:A	J,(H)(K);S	a6;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	F,G;C	l,F;a6:C	F,H;C	G,F;a7:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
a8:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:AT$0;S	aa

TEXT ·Fn23231(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,J;A(G)(J),L;Z	L,a0;E$4,L,L;D	L,L;A(G)(L),G;z	56(F),(L,M);AC	M,G;AJ	a9;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	a8;C	J,32a;C(AD),K;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;C	32a,J;A	l,(G)(J)
A	l0+8(FP),H
a0:C	·_consts+976(SB),J;A(G)(J),J;Z	J,a1;C	·_consts+984(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a6;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;C	·_consts+1000(SB),J;A(G)(J),L;X	F,L,L;A	L,(G)(J);C	·_consts+1008(SB),J;A(G)(J),L;X$1,L,L;A	L,(G)(J);C	K,F
A	l0+8(FP),H
a1:C	·_consts+992(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a5;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),J;AC	J,G;v	a4;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:
g(f)
a3:
g(f)
a4:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);AT$0

TEXT ·Fn23316(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;Ar	a0
C	F,m+0(FP)
A	G,l2+16(FP)
A	J,76a;X$16,J,L;C	32(F),M;A	L,80(F);S	a3;a0:P Hp16(SB);a1:AT$0;S	a1;a2:E$8,H,K;C	L,H;a3:E$12,H,L;D	L,L;A(M)(L),L;Z	L,a4;A	80(F),Q;A	96(F),U;X	U,Q,U;T$65536,U;Ar	a6;A	H,84a;A	Q,72a;X$16,Q,U;A	U,80(F);S	aa;a4:D	K,L;A	H,(M)(L);a5:E$8,H,L;D	L,L;A(M)(L),L;N	L,a2;S	a7;a6:P Hp16(SB);S	a8;a7:D	G,K;A	H,(M)(K);A	J,80(F)
g(f)
a8:S	a8;a9:E$8,L,K;C	U,L;aa:E$12,L,U;D	U,U;A(M)(U),U;N	U,ab;D	K,U;A	L,(M)(U);S	ac;ab:A	L,80a;X$4,Q,G;C	U,H;C F,8a;d(H,K),16a;A G,24a;P ·Fn23316(SB)
C	m+0(FP),F
C	32(F),M;A	72a,J;X$4,J,L;D	L,L;A(M)(L),L;E$8,L,L;D	L,L;A	80a,Q;A	Q,(M)(L);A	84a,H
A	l2+16(FP),G
A	76a,J;C	Q,L;A	72a,Q;ac:E$8,L,U;D	U,U;A(M)(U),U;N	U,a9;X$4,J,U;D	U,U;A	L,(M)(U);A	Q,80(F);X$4,J,L;D	L,L;A(M)(L),L;E$8,L,L;D	L,L;A	H,(M)(L);S	a5

TEXT ·Fn23396(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$1,H,G;D	G,G;j(K)(G),G;D	H,J;j(K)(J),J;E$2,H,L;D	L,L;j(K)(L),L;E$3,H,H;D	H,H;j(K)(H),H;At$1,G,$7,K;q$7,K,$25,K;C$9,M;r	M,K,K;E	K,G,K;As$8,K,$4,K;At$1,J,$7,G;q$7,G,$25,G;r	M,G,G;E	G,J,G;r$15,G,G;AN	G<<12,K,K;At$1,L,$7,G;q$7,G,$25,G;r	M,G,G;E	G,L,G;As$4,G,$4,G;AN	K,G,K;At$1,H,$7,G;q$7,G,$25,G;r	M,G,G;E	G,H,H;r$15,H,H;AN	K,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn23493(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$108,H,Q;D	Q,Q;A(M)(Q),U;E$112,H,Y;D	Y,Y;A(M)(Y),Y;T	U,Y;Ag	a0;E$1,U,F;A	F,(M)(Q);E$104,H,F;D	F,F;A(M)(F),F;AV$2,U,G;E	G<<2,G,G;E	F,G,F;E$16,F,G;D	G,G;A	l,(M)(G);E$8,F,G;D	G,G;C	l,(M)(G);E$4,F,G;D	G,G;A	K,(M)(G);D	F,F;C$70,K;A	K,(M)(F);S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,G;C	l,J;C	l,L;C$70,K;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn23055(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a2;C	32(M),M
A	l0+8(FP),H
a1:E$12,H,F;D	F,F;A(M)(F),F;E$32,F,H;D	H,H;A	l,(M)(H);E$19,F,F;D	F,F;u	l,(M)(F)
g(f)
a2:
g(f)

TEXT ·Fn23501(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,H;A(G)(H),H;E$280,H,H;D	H,H;A(G)(H),H;Z	H,a0;C	H,F;S	a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:D	H,J;A(G)(J),L;T	L,K;AA	a2;E$12,H,H;D	H,H;A(G)(H),H;N	H,a1;S	a3;a2:A	l,(G)(J);a3:E$7,K,H;D	H,H;j(G)(H),H;AS$3,H;AA	a5;S	a0;a4:C	H,F;a5:D	F,H;A(G)(H),J;E$44,K,L;T	L,J;AA	a6;E$12,F,H;D	H,H;A(G)(H),H;N	H,a4;S	a0;a6:A	l,(G)(H);C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn23573(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$5,K,M;D	M,M;j(J)(M),M;AW$1,M,a2;D	K,M;j(J)(M),M;E$120,M,M;r$255,M,M;T$2,M;Aa	a0;C	·_consts+1016(SB),Q;E	M<<2,Q,M;D	M,M;A(J)(M),M;S	a1;a0:C$9248590,M;a1:D	G,L;A	M,(J)(L);C$8565386,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn22913(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;S	a3;a2:C$8566552,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn22913(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;a3:A	68a,F;A	F,80(J)
g(f)
a4:
g(f)

TEXT ·Fn23702(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$24,H,L;D	L,L;A(J)(L),H;E$16,H,L;D	L,L;A(J)(L),M;Z	M,an;D	K,M;j(J)(M),M;X$54,M,Q;T$5,Q;AK	HS,Q;T$45,M;AK	NE,M;AS	Q,M;v	an
A	K,l1+12(FP)
A	H,68a;C	L,80a;E$12,K,L;D	L,L;C	L,72a;A(J)(L),K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn23734(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;A	68a,H;E$4,H,L;D	L,L;A(J)(L),L;D	L,L;j(J)(L),L;N	L,a0;C	72a,L;A(J)(L),L;S	a4;a0:C$1,F;S	a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:
A F,r0+16(FP)
g(f)
a3:E$12,L,M;D	M,M;A(J)(M),L;a4:D	L,M;j(J)(M),M
A	l1+12(FP),K
C	80a,Q;a5:X$139,M,U;A	U,U;AC$39,U;Aa	a8;C$·Fn23702_jt268(SB),G;D U,AP;C(G)(AP<<3),AP;S(AP);AH$0xD28C52DB;AH$0xF2A2CF1B;AH$0xF2DBC03B;S aa;AH$0xD28D5F1B;AH$0xF2A2D2BB;AH$0xF2DE403B;S a9;AH$0xD2818BBB;AH$0xF2A3F49B;AH$0xF2C8803B;S ad;AH$0xD29C315B;AH$0xF2A22C9B;AH$0xF2C9603B;S a6;AH$0xD28C4DBB;AH$0xF2A2D25B;AH$0xF2CEC03B;S a7;AH$0xD29B21BB;AH$0xF2A37BFB;AH$0xF2C4203B;S ab;AH$0xD28CBB5B;AH$0xF2A37A3B;AH$0xF2C4203B;S ac;a6:E$44,L,U;D	U,U;A(J)(U),U;Z	U,a9;S	ae;a7:E$1,L,U;D	U,U;j(J)(U),U;T$88,U;v	a9;S	ab;a8:T$36,M;AA	ak;a9:E$5,L,U;D	U,U;y(J)(U),U;C$1056,Y;AS	U,Y;v	a3;T$176,M;v	ai;E$2,L,M;D	M,M;j(J)(M),M;T$176,M;v	a5;S	ai;aa:E$20,L,M;D	M,M;A(J)(M),M;E$20,M,M;D	M,M;A(J)(M),M;E$8,M,M;D	M,M;A(J)(M),L;S	a4;ab:E$20,L,M;D	M,M;A(J)(M),M;E$8,M,M;D	M,M;A(J)(M),L;S	a4;ac:E$12,L,M;D	M,M;A(J)(M),M;E$20,M,M;D	M,M;A(J)(M),M;E$20,M,M;D	M,M;A(J)(M),M;E$32,L,U;D	U,U;AG(J)(U),U;E	U<<4,M,M;E$8,M,M;D	M,M;A(J)(M),L;S	a4;ad:E$44,L,M;D	M,M;A(J)(M),M;S	af;ae:C	U,M;af:E$32,L,L;D	L,L;AG(J)(L),L;C	L,U;AO$31,U,ag;C$68,L;S	aj;ag:E$34,M,Y;D	Y,Y;AG(J)(Y),Y;T	U,Y;AZ	ah;C$68,L;S	aj;ah:E$4,M,M;D	M,M;A(J)(M),M;At$2,L,$16,L;E	L<<1,L,L;E	M,L,L;E$5,L,L;D	L,L;j(J)(L),L;u	L,L;S	al;ai:E$1,L,L;D	L,L;j(J)(L),L;aj:u	L,L;S	al;ak:E$8,L,G;D	G,G;A(J)(G),H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn23415(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;u	F,L;C	G,F;A	68a,H
A	l1+12(FP),K
C	80a,Q;al:T$66,L;v	am;C	Q,L;S	an;am:E$16,K,L;D	L,L;A(J)(L),K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn23734(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;A	68a,H
A	l1+12(FP),K
C	80a,L;an:A(J)(L),G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn23734(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a1;S	a2

TEXT ·Fn23750(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,J;j(G)(J),J;T$168,J;v	a1;E$28,K,J;D	J,J;A(G)(J),J;E$24,H,L;D	L,L;A(G)(L),L;E$4,L,M;D	M,M;A(G)(M),M;T	J,M;v	a0;D	L,J;A(G)(J),J;E$52,J,L;D	L,L;y(G)(L),L;Z	L,a3;E$4,J,J;D	J,J;E$32,K,K;D	K,K;y(G)(K),K;A(G)(J),J;S	a5;a0:C	l,F;S	a2;a1:C	l,F;a2:
A F,r0+16(FP)
g(f)
a3:E$20,H,H;D	H,H;C$1,K;AG	K,(G)(H);C$2,F;S	a2;a4:X$1,L,L;E$2,J,J;a5:D	J,M;y(G)(M),M;T	K,M;AA	a6;T$1,L;v	a4;S	a3;a6:C	l,F;S	a2

TEXT ·Fn23951(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$20,H,J;D	J,J;A(G)(J),J;Z	J,a0
C	F,m+0(FP)
E$28,H,J;D	J,J;A(G)(J),L;D	H,M;A(G)(M),M;E$4,M,Q;D	Q,Q;A(G)(Q),U;X	U,L,Y;C$2147418112,O;E	Y,O,Y;E$32,H,O;D	O,O;E$8,M,W;D	W,W;E$12,M,M;D	M,M;T	Y,K;AF	LO,K,Y,K;A	K,(G)(J);X	L,K,J;E	U,J,J;A	J,(G)(Q);E	K<<3,K,K;D	K,K;C$3435973837,L;Ah	L,K,K;Al$35,K,K;A	K,(G)(O);A(G)(W),K;X	K,J,K;E$10,K,K;A	K,(G)(M);C F,8a;A H,16a;P ·gcasmFwdFn23952(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn24155(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;AO$31,K,a0;C$25,F;S	a4;a0:C	32(F),L;D	H,M;A(L)(M),M;E$12,M,M;D	M,M;A(L)(M),Q;E$16,Q,U;D	U,U;A(L)(U),U;T	U,K;Ar	a1;C$25,F;S	a4;a1:E$36,Q,Q;D	Q,Q;A(L)(Q),Q;T$1,Q;AA	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C	M,96a;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn24007(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a4;C	32(G),M;C	96a,Q;A(M)(Q),H
A	l0+8(FP),Q
E$48,Q,Q;D	Q,Q;A(M)(Q),K;C	G,F
A	l1+12(FP),G
A	l2+16(FP),J
A	l3+20(FP),L
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn24008(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;Z	Q,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	32(M),H;C	96a,K;A(H)(K),K;E$100,K,K;D	K,K;C	l,(H)(K);a4:
A F,r0+24(FP)
g(f)
a5:D	J,H;A	l,(L)(H);D	G,H;A	l,(L)(H);C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn24248(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;A	80(F),Q;A	Q,64a;X$16,Q,Q;A	Q,68a;A	Q,80(F);E$12,H,Q;D	Q,Q;A(M)(Q),Q;E$32,H,U;D	U,U;C	U,80a;A(M)(U),K;E$36,H,U;D	U,U;A(M)(U),G;C	Q,H;C	L,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24210(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a1;N	F,a3;C	32(L),G
A	l4+24(FP),J
D	J,J;A(G)(J),M;N	M,a0;C	l,F;S	a3;a0:C	J,72a;C	80a,J;C(G)(J),J;A	64a,Q;X$8,Q,Q;D	Q,Q;A	M,(G)(Q);A	68a,K;D	K,M;C	J,(G)(M);C	L,F;C$8391970,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn22877(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+32(FP)
g(f)
a2:C	32(G),H;C	72a,K;A	F,(H)(K);T$0,F;C$7,H;AF	EQ,H,l,F;C	G,L;a3:A	64a,H;A	H,80(L)
A F,r0+32(FP)
g(f)

TEXT ·Fn24286(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	K,a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;S	a1;a0:C	32(F),G
A	l0+8(FP),H
a1:D	H,J;A(G)(J),J;Z	J,a5;A	K,52a;E$12,J,L;D	L,L;A(G)(L),L;E$8,J,J;D	J,J;A(G)(J),M;T	L,M;v	a2;C	l,Q;S	a3;a2:X	M,L,Q;T	Q,K;AF	HI,Q,K,Q;E	M,Q,M;A	M,(G)(J);T	M,L;v	a3;C	l,(G)(J);a3:A	Q,48a;C F,8a;A H,16a;P ·gcasmFwdFn24284(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;A	52a,K;A	48a,G;X	G,K,K;N	K,a0;S	a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn24306(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),Q;X$16,Q,U;C	32(F),Y;A	U,80(F);T$0,K;AF	NE,H,l,U;N	U,a0;D	M,H;A	l,(Y)(H);C$43,H;S	a5;a0:
C	F,m+0(FP)
A	Q,100a;X$4,Q,U;D	U,U;A	H,(Y)(U);X$8,Q,U;D	U,U;A	K,(Y)(U);Z	J,a1;N	L,a2;a1:X$8,Q,L;C	G,H;C$16106,K;C	L,G;C	M,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24287(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a3;A	100a,Q;C	F,H;C	L,F;S	a5;a2:X$8,Q,Q;C	G,H;C	J,K;C	L,G;C$16106,J;C	Q,L;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn24288(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;Z	U,a4;a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C	F,H;C	Q,F;A	100a,Q;a5:A	Q,80(F);C	H,F
A F,r0+32(FP)
g(f)

TEXT ·Fn24329(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;Ar	a1;X$32,G,G;A	G,80(F);T$1,K;Aa	a0;E$16,H,G;D	G,G;A(L)(G),G;E	K<<2,G,G;E$192,G,G;D	G,G;A(L)(G),G;N	G,a4;C	l,H;S	a3;a0:C	l,H;S	a3;a1:P Hp16(SB);a2:AT$0;S	a2;a3:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:E$17,G,J;D	J,J;j(L)(J),J;AW$0,J,a5;E$4,G,G;D	G,G;A(L)(G),G;N	G,a4;C	l,H;S	a3;a5:D	G,J;A(L)(J),J;E$28,J,J;D	J,J;A(L)(J),J;z	56(F),(L,M);AC	M,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a7
C	F,m+0(FP)
C(AD),J;C	H,K;C	G,H;P(J)
C	m+0(FP),G
A	40(G),J;N	J,a6;C	F,H;C	G,F;S	a3;a6:C	l,F
A F,r0+16(FP)
g(f)
a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn24340(SB),$48-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A	80(F),M;A	96(F),Q;X	Q,M,Q;C	32(F),U;T$65536,Q;AU	a0;P Hp16(SB);S	a8;a0:X$32,M,M;A	M,80(F);T$1,K;Aa	a3;Z	H,a1;E$16,H,M;D	M,M;A(U)(M),M;Z	M,a1;E	K<<2,M,M;E$200,M,M;D	M,M;A(U)(M),M;N	M,a2;a1:D	L,H;A	l,(U)(H);C$2,H;S	a4;a2:z	56(F),(Q,U);AC	U,M;AJ	a7;E	M<<4,Q,M;z(M),(M,AD);C	Ty6(SB),Q;AC	Q,M;v	a6
C	F,m+0(FP)
C(AD),M;P(M)
C	m+0(FP),M
A	40(M),Q;Z	Q,a5;C	l,F
A F,r0+32(FP)
g(f)
a3:C$43,H;a4:C	F,M;C	H,F;a5:A	80(M),H;E$32,H,H;A	H,80(M)
A F,r0+32(FP)
g(f)
a6:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:AT$0;S	a8

TEXT ·Fn24506(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),K
A	l0+8(FP),G
E$4,G,J;D	J,J;A(K)(J),J;Z	J,a0
A	l1+12(FP),H
C	J,L;C	l,M;C	l,Q;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:E$4,M,M;a2:D	G,U;A(K)(U),U;E	U,M,U;D	U,U;A(K)(U),U;E$8,U,Y;D	Y,Y;A(K)(Y),Y;T	Y,F;v	a7;D	U,J;A(K)(J),J;Z	J,a3;N	H,a4;a3:AN	H,J,J;T$0,J;AK	EQ,J;T$0,F;AK	NE,Y;r	Y,J,J;S	ae;a4:D	J,Y;j(K)(Y),Y;N	F,a5;C	F,J;C	H,O;S	ab;a5:N	Y,a6;C	F,J;C	H,O;S	ab;a6:E$1,J,J;C	H,O;C	F,W;S	a9;a7:E$1,Q,Q;T	Q,J;Aa	a1;S	a0;a8:E$1,J,J;C	R,F;a9:C	·_consts+1024(SB),R;E	Y,R,Y;D	Y,Y;j(K)(Y),Y;D	H,V;j(K)(V),V;E	R,V,R;D	R,R;j(K)(R),R;T	Y,R;v	ad;D	J,Y;j(K)(Y),Y;E$1,H,H;X$1,F,R;Z	Y,aa;T$1,F;v	a8;C	W,J;C	R,F;S	ab;aa:C	W,J;C	R,F;ab:N	F,ac;C	J,F;C	O,H;C$1,J;S	ae;ac:C	·_consts+1024(SB),W;E	Y,W,Y;D	Y,Y;j(K)(Y),Y;D	H,H;j(K)(H),H;E	W,H,H;D	H,H;j(K)(H),H;T	Y,H;AK	EQ,H;C	J,F;C	H,J;C	O,H;S	ae;ad:C	W,F;C	O,H;C	l,J;ae:N	J,af;C	L,J;S	a7;af:C	U,F
A F,r0+16(FP)
g(f)

TEXT ·Fn24571(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),J;X$16,J,L;A	L,80(F);X$4,J,L;D	L,L;A	H,(G)(L);X$4,J,L;X$12,J,M;D	L,L;D	M,M;A(G)(L),Q;C	l,(G)(M);C	l,H;S	a1;a0:C	U,H;a1:E	Q,H,U;D	U,Y;j(G)(Y),Y;Z	Y,a2;T$58,Y;AA	a2;E$1,H,U;T$307200,U;Af	a0;C$1,H;S	a4;a2:N	H,a3;C$2,H;S	a4;a3:A(G)(L),Q;A	Q,(G)(M);X$8,J,Q;D	Q,Q;A	H,(G)(Q);A	U,(G)(L);C	l,H;a4:N	H,a8;A(G)(L),Q;D	Q,U;j(G)(U),U;T$58,U;v	a5;E$1,Q,Q;A	Q,(G)(L);C	l,H;S	a6;a5:C$5,H;a6:N	H,a7;A(G)(L),Q;C	l,(G)(M);C	l,H;S	ab;a7:C	l,H;S	a9;a8:C	l,H;a9:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
aa:C	U,H;ab:E	Q,H,U;D	U,Y;j(G)(Y),Y;A	Y,O;r$31,O,O;C$1,W;AV	O,W,O;C$9217,R;AS	O,R;AA	ac;T$13,Y;AK	LS,Y;S	ad;ac:C	l,Y;ad:N	Y,ae;E$1,H,U;T$307200,U;Af	aa;S	af;ae:Z	H,af;A(G)(L),Q;A	Q,(G)(M);X$8,J,Q;D	Q,Q;A	H,(G)(Q);A	U,(G)(L);af:X$8,J,L;D	L,L;A(G)(L),Q;Z	Q,ag;A(G)(M),U;X$1,Q,Q;S	aj;ag:
C	F,m+0(FP)
A	J,68a;X$12,J,J;D	J,J;A(G)(J),H;A(G)(L),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn25405(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,ah;A	68a,J;C	F,H;C	G,F;S	a9;ah:C	l,F
A F,r0+16(FP)
g(f)
ai:X$1,Q,Q;aj:D	U,Y;j(G)(Y),Y;T$32,Y;AK	NE,O;T$9,Y;AK	NE,Y;AS	O,Y;v	ak;A	Q,(G)(L);E$1,U,U;A	U,(G)(M);N	Q,ai;S	ag;ak:A(G)(M),M;S	am;al:X$1,Q,Q;am:E	M,Q,U;D	U,U;j(G)(U),U;T$32,U;AK	NE,Y;T$9,U;AK	NE,U;AS	Y,U;v	ag;A	Q,(G)(L);N	Q,al;S	ag

TEXT ·Fn24580(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$16,H,Q;D	Q,Q;E$199,H,U;D	U,U;j(M)(U),U;A(M)(Q),Q;A	Q,100a;AO$0,U,a0;E$216,Q,Q;D	Q,Q;A(M)(Q),G;C$1,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn24996(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a2;N	F,a3;C	M,F
A	l0+8(FP),H
a0:C F,8a;A H,16a;P ·gcasmFwdFn24974(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,a1;C	32(K),M
A	l0+8(FP),H
E$208,H,Q;D	Q,Q;A(M)(Q),Q;N	Q,a7;S	a4;a1:C	l,F;S	a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:
A F,r0+16(FP)
g(f)
a4:C	l,F;a5:Z	F,a6;E$8,F,Q;D	Q,Q;A(M)(Q),Q;E$32,Q,Q;D	Q,Q;A(M)(Q),Q;T$1,Q;v	a6;C	l,F;S	a3;a6:A	100a,Q;E$216,Q,Q;D	Q,Q;A(M)(Q),G;C	K,F
A	l1+12(FP),K
C$2,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn24996(SB);A 40a,F
C	m+0(FP),M
A	40(M),M;N	M,a2;S	a3;a7:D	Q,U;A(M)(U),U;C$24600860,Y;T	Y,U;AA	a8;E$4,Q,Q;D	Q,Q;A(M)(Q),Q;N	Q,a7;S	a4;a8:C	Q,F;S	a5

TEXT ·Fn24594(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	L,68a;X$16,L,M;A	M,80(F);X$4,L,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24592(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a4;Z	F,a0;A	68a,Q;S	a6;a0:C	32(L),M
A	l0+8(FP),H
E$277,H,Q;D	Q,Q;y(M)(Q),Q;AO$1,Q,a1;A	68a,Q;C	l,F;S	a6;a1:AO$0,Q,a2;A	68a,Q;C	l,F;S	a6;a2:A	68a,Q;X$4,Q,U;D	U,U;A(M)(U),M
A	l2+16(FP),U
T	M,U;AK	NE,Y
A	l3+20(FP),O
AN	Y,O,Y;N	Y,a3;C	l,F;S	a6;a3:
A	l1+12(FP),Q
E	M,Q,G;X	M,U,J;T$0,O;C$129,M;C$1,Q;AF	NE,M,Q,K;C	L,F;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn25019(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;Z	M,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:A	68a,Q;a6:A	Q,80(L)
A F,r0+24(FP)
g(f)

TEXT ·Fn24666(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,J;A(G)(J),H;T	H,K;AA	a4;Z	H,a3
A	K,l1+12(FP)
C	J,64a;A	l,(G)(J);E$20,H,L;D	L,L;A(G)(L),M;Z	M,a0;X$1,M,Q;A	Q,(G)(L);T$1,M;v	a3;a0:
C	F,m+0(FP)
A	H,60a;E$28,H,J;D	J,J;A(G)(J),G;E$36,G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn25406(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	·_consts+1032(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),H;AC	H,G;v	a5;C(AD),K;A	60a,H;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),G
A	l1+12(FP),K
C	64a,J;a3:A	K,(G)(J);Z	K,a4;E$20,K,F;D	F,F;A(G)(F),H;E$1,H,H;A	H,(G)(F);a4:
g(f)
a5:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);AT$0

TEXT ·Fn24667(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T	H,K;AA	a4;Z	H,a3;Z	K,a2;C	32(F),G;D	H,J;D	K,L;A(G)(L),L;A(G)(J),J;Z	J,a0;N	L,a1;a0:AN	J,L,J;T$0,J;AK	NE,J;S	a9;a1:C	l,F;S	a7;a2:C	l,F;S	a5;a3:C	l,F;S	a5;a4:C$1,F
A F,r0+16(FP)
g(f)
a5:
A F,r0+16(FP)
g(f)
a6:E$1,J,J;E$1,L,L;C	U,F;a7:D	L,M;j(G)(M),M;D	J,Q;j(G)(Q),Q;s	M,Q,U;u	U,U;AN	F,U,U;Z	Q,a8;N	M,a6;C	U,J;S	a9;a8:C	U,J;a9:N	J,ac;E$4,H,J;D	J,J;E$4,K,L;D	L,L;A(G)(L),L;A(G)(J),J;Z	J,aa;N	L,ab;aa:AN	J,L,J;T$0,J;AK	NE,J;S	ag;ab:C	l,F;S	ae;ac:C	l,F;S	a5;ad:E$1,J,J;E$1,L,L;C	U,F;ae:D	L,M;j(G)(M),M;D	J,Q;j(G)(Q),Q;s	Q,M,U;u	U,U;AN	F,U,U;Z	Q,af;N	M,ad;C	U,J;S	ag;af:C	U,J;ag:N	J,aj;E$8,H,J;D	J,J;E$8,K,L;D	L,L;A(G)(L),L;A(G)(J),J;Z	J,ah;N	L,ai;ah:AN	J,L,J;T$0,J;AK	NE,J;S	an;ai:C	l,F;S	al;aj:C	l,F;S	a5;ak:E$1,J,J;E$1,L,L;C	U,F;al:D	L,M;j(G)(M),M;D	J,Q;j(G)(Q),Q;s	Q,M,U;u	U,U;AN	F,U,U;Z	Q,am;N	M,ak;C	U,J;S	an;am:C	U,J;an:N	J,aq;E$12,H,J;D	J,J;E$12,K,L;D	L,L;A(G)(L),L;A(G)(J),J;Z	J,ao;N	L,ap;ao:AN	J,L,J;T$0,J;AK	NE,J;S	au;ap:C	l,F;S	as;aq:C	l,F;S	a5;ar:E$1,J,J;E$1,L,L;C	U,F;as:D	L,M;j(G)(M),M;D	J,Q;j(G)(Q),Q;s	M,Q,U;u	U,U;AN	F,U,U;Z	Q,at;N	M,ar;C	U,J;S	au;at:C	U,J;au:N	J,aw;E$16,H,H;D	H,H;E$16,K,K;D	K,K;A(G)(K),K;A(G)(H),H;Z	H,av;Z	K,av;C	l,F;S	az;av:AN	H,K,H;T$0,H;AK	NE,H;S	ax;aw:C	l,F;S	a5;ax:T$0,H;AK	EQ,F;S	a5;ay:E$1,H,H;E$1,K,K;C	M,F;az:D	K,J;j(G)(J),J;D	H,L;j(G)(L),L;s	L,J,M;u	M,M;AN	M,F,M;Z	L,b0;N	J,ay;C	M,H;S	ax;b0:C	M,H;S	ax

TEXT ·Fn24719(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;X	G,K,G;C	32(F),J;T$65536,G;Ar	a2;X$32,K,K;A	K,80(F);Z	H,a4;E$360,H,K;D	K,K;A(J)(K),G;C$268435457,L;T	L,G;v	a0;C$1,G;A	G,(J)(K);S	a1;a0:C$1,G;a1:E$8,H,K;D	K,K;A(J)(K),K;T$4,K;v	a4;E$32,H,K;D	K,K;A(J)(K),K;Z	K,a4;E$4,K,K;D	K,K;A(J)(K),K;Z	K,a4
C	F,m+0(FP)
S	a5;a2:P Hp16(SB);a3:AT$0;S	a3;a4:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a5:A	80(F),M;A	96(F),Q;X	Q,M,Q;T$65536,Q;Ar	aa;X$32,M,M;A	M,80(F);Z	K,a9;E$360,K,M;D	M,M;A(J)(M),Q;T	L,Q;v	a6;A	G,(J)(M);a6:E$8,K,M;D	M,M;A(J)(M),M;T$4,M;v	a9;E$32,K,M;D	M,M;A(J)(M),M;Z	M,a9;E$4,M,M;D	M,M;A(J)(M),M;Z	M,a9;A	K,52a;S	a8;a7:C	G,M;a8:A	M,48a;C	M,H;C F,8a;A H,16a;P ·Fn24719(SB)
C	m+0(FP),F
C	32(F),K;A	48a,G;E$4,G,G;D	G,G;A(K)(G),G;N	G,a7;C$1,G;C$268435457,L;C	K,J;A	52a,K;a9:A	80(F),M;E$32,M,M;A	M,80(F);E$4,K,K;D	K,K;A(J)(K),K;N	K,a5;S	a4;aa:P Hp16(SB);ab:AT$0;S	ab

TEXT ·Fn24752(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),L;A	L,64a;X$16,L,M;A	M,80(F);X$8,L,M;A	M,68a;X$12,L,J;C	H,K;C$11,G;C	M,H;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24345(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a4;C	32(L),G
A	l0+8(FP),H
N	H,a0;A	64a,H;S	a7;a0:N	F,a1;A	64a,H;S	a7;a1:
A	l1+12(FP),F
N	F,a2;C$2,F;S	a6;a2:D	F,J;A(G)(J),J;C$1059136595,M;AQ	M,J;AA	a3;C$2,F;S	a6;a3:C	F,K;C	L,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn24747(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	32(G),H;C	G,L;C	H,G;a6:A	64a,H;X$12,H,K;D	K,K;A	F,(G)(K);a7:X$4,H,K;D	K,K;y(G)(K),K;Z	K,a8;A	68a,J;D	J,J;A(G)(J),J;Z	J,a8;D	J,M;A(G)(M),M;C$764702,Q;T	Q,M;v	a8;E$84,J,J;D	J,J;y(G)(J),M;T	K,M;Aq	a8;X$1,K,K;AG	K,(G)(J);a8:X$12,H,K;D	K,K;A(G)(K),F;A	H,80(L)
A F,r0+16(FP)
g(f)

TEXT ·Fn24828(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:
C	F,m+0(FP)
X$32,G,G;A	G,80(F);C$8398663,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn24524(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;N	F,a1;C	G,F;S	a4;a1:C	32(G),J;E$4,F,L;D	L,L;C	·_consts+1032(SB),M;A(J)(M),M;z	56(G),(Q,U);A(J)(L),H;AC	U,M;AJ	a6;E	M<<4,Q,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a5;A	F,76a;C(AD),K;C	G,F;P(K)
C	m+0(FP),F
A	40(F),K;Z	K,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	32(F),K;A	76a,G;E$12,G,J;D	J,J;u	l,(K)(J);D	G,J;C	l,(K)(J);E$8,G,G;D	G,G;A(K)(G),H;AQ$1,H;AA	a4;C	G,80a;C F,8a;A H,16a;P ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;C	80a,J;C$-1,L;A	L,(G)(J);C	K,F;a4:A	80(F),H;E$32,H,H;A	H,80(F);C	l,F
A F,r0+24(FP)
g(f)
a5:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn24902(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C$8398622,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn24524(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;N	F,a0;C$2,F;S	a5;a0:A	F,72a;C	32(G),J
A	l0+8(FP),L
E$16,L,L;D	L,L;A(J)(L),H;C	G,F;C$8746239,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),L
A	l1+12(FP),M
D	M,M;u	l,(L)(M);N	F,a1;C$2,F;S	a5;a1:A	F,76a;C	M,80a
A	l0+8(FP),H
C	F,K;C	l,J;C	G,F;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24830(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a3;C	32(L),K;A	76a,G;E$128,G,G;D	G,G;A(K)(G),G;T$0,G;AK	EQ,J;C	80a,M;u	J,(K)(M);AN	F,G,G;N	G,a5;A	72a,G;D	G,G;A(K)(G),K;N	K,a2;C	l,F;S	a5;a2:C	L,F
A	l0+8(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn25138(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	l,F;a5:
A F,r0+16(FP)
g(f)

TEXT ·Fn24927(SB),$64-12
I
C m+0(FP),F
C	32(F),G;C	·_consts+1040(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	ad;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	ac
C	F,m+0(FP)
C(AD),K;C$8,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,a3;C	32(K),G;z	·_consts+1040(SB),(J,L);A(G)(J),J;z	56(K),(M,Q);A(G)(L),H;AC	Q,J;AJ	ab;E	J<<4,M,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	aa;A	F,44a;C(AD),G;C	K,F;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	44a,H;E$4,H,J;D	J,J;A	F,(G)(J);Z	F,a1;D	H,L;C$24603368,M;A	M,(G)(L);C	·_consts+1056(SB),L;A(G)(L),G;z	56(K),(L,M);AC	M,G;AJ	a9;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	a8;C	J,48a;C(AD),G;C	F,H;C	K,F;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,a0;C	32(K),G;C	·_consts+1032(SB),J;A(G)(J),J;z	56(K),(L,M);C	48a,Q;A(G)(Q),H;AC	M,J;AJ	a7;E	J<<4,L,G;z(G),(F,AD);C	Ty3(SB),G;AC	G,F;v	a6;C(AD),G;C	K,F;P(G)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;A	44a,H;C	F,K;S	a1;a0:A	44a,F
A F,r0+8(FP)
g(f)
a1:C	·_consts+1032(SB),J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a5;E	G<<4,J,G;z(G),(F,AD);C	Ty3(SB),G;AC	G,F;v	a4;C(AD),G;C	K,F;P(G)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	l,F
A F,r0+8(FP)
g(f)
a3:C	l,F
A F,r0+8(FP)
g(f)
a4:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);ab:P	Tbnd(SB);ac:C	G,F;C	Ty2(SB),K;P	Tsig(SB);ad:P	Tbnd(SB);AT$0

TEXT ·Fn24956(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;X$16,J,L;C	32(F),M;A	L,80(F);T$1,G;AA	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,60a;X$1,G,G;S	a3;a0:D	K,H;u	l,(M)(H);C	l,H;a1:A	J,80(F);C	H,F
A F,r0+24(FP)
g(f)
a2:X$1,M,M;C	G,F
A	l0+8(FP),H
C	L,J;C	Q,K;C	M,G;a3:A	G,64a;A	K,68a;X$4,J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn25310(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;N	F,a5;C	32(G),J;A	60a,L;X$4,L,M;D	M,M;A(J)(M),M;AQ$5,M;Af	a4;C	G,F
A	l0+8(FP),H
C	L,J;A	68a,K;A	64a,G;S	a3;a4:C	·_consts+1064(SB),Q;A	68a,U;D	U,Y;q$1,M,$31,O;C$2216757315,W;Ah	W,O,O;Al$36,O,O;AV$6,O,W;X	O<<1,W,O;X	O,M,M;E	M,Q,M;D	M,M;j(J)(M),M;E$1,U,Q;u	M,(J)(Y);A	64a,M;T$1,M;v	a2;C	G,F;C	Q,K;C	J,M;C	L,J;S	a0;a5:A	60a,J;C	F,H;C	G,F;S	a1;a6:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn24998(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),F;E$8,H,L;D	L,L;A(F)(L),L;Z	L,a0;D	H,M;A(F)(M),M;C	l,Q;S	a2;a0:D	J,H;u	l,(F)(H);D	G,H;u	l,(F)(H)
g(f)
a1:E$4,M,M;a2:D	M,U;A(F)(U),U;T	U,K;AA	a3;E$1,Q,Q;T	Q,L;v	a1;S	a0;a3:E$4,H,H;D	H,H;A(F)(H),H;E	H,Q,H;D	H,H;j(F)(H),K;r$1,K,K;D	G,G;u	K,(F)(G);j(F)(H),H;q$1,H,$1,H;D	J,K;u	H,(F)(K)
g(f)

TEXT ·Fn25002(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;E$8,K,Q;D	Q,Q;A(M)(Q),Q;AW$0,G,a0;AO$2,G,a1;E$1075,H,U;D	U,U;j(M)(U),M;AO$2,M,a1;a0:
A	H,l0+8(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
A	Q,100a;r$256,G,M;q$8,M,$24,M;T$0,L;C$1,U;C$2,Y;AF	NE,U,Y,Y;T$0,M;AF	NE,Y,U,G;C	H,K;C	Q,H;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn25003(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a2;N	F,a5;C	M,F
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
A	100a,Q;a1:AS$6,G;AA	a4;C	H,K;C$3,G;C	Q,H;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn25003(SB);A 40a,F
C	m+0(FP),M
A	40(M),M;Z	M,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:N	F,a5;a4:C	l,F;a5:
A F,r0+32(FP)
g(f)

TEXT ·Fn25042(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A	80(F),M;A	96(F),Q;X	Q,M,Q;T$65536,Q;AU	a0;P Hp16(SB);S	a8;a0:
C	F,m+0(FP)
X$32,M,M;C	32(F),Q;A	M,80(F);AO$0,G,a1;E$1075,H,M;D	M,M;j(Q)(M),M;AO$6,M,a1;E$278,H,M;D	M,M;j(Q)(M),M;AW$2,M,a1
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
C$3,K;C	J,G;C	L,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24485(SB)
C	m+0(FP),F
A	40(F),L;N	L,a3;C	32(F),Q
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
a1:E$4,K,M;D	M,M;A(Q)(M),K;N	K,a2;C$23,H;S	a5;a2:D	K,M;A(Q)(M),M;E$16,M,M;D	M,M;A(Q)(M),M;z	56(F),(Q,U);AC	U,M;AJ	a7;E	M<<4,Q,M;z(M),(M,AD);C	Ty6(SB),Q;AC	Q,M;v	a6;C(AD),M;P(M)
C	m+0(FP),M
A	40(M),Q;Z	Q,a4;a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C	F,H;C	M,F;a5:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+32(FP)
g(f)
a6:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn25231(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;X$16,G,J;C	32(F),L;A	J,80(F);N	H,a0;C$9844351,M;C$9844351,Q;S	a1;a0:E$8,H,M;D	M,M;D	H,Q;A(L)(M),M;A(L)(Q),Q;a1:
C	F,m+0(FP)
A	G,64a;X$12,G,G;D	G,G;A	M,(L)(G);D	J,G;A	Q,(L)(G);C$9844285,H;C	J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn24729(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;N	F,a2;C$27,F;S	a5;a2:A	F,68a;C	F,H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
A	l1+12(FP),H
A	68a,K;C	F,G;C$16188,J
C	m+0(FP),F
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn24513(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	K,G;C	l,F;a5:A	64a,H;A	H,80(G)
A F,r0+16(FP)
g(f)

TEXT ·Fn25241(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E	K<<2,H,L;E$192,L,L;D	L,L;A(J)(L),L;Z	L,a0
C	F,m+0(FP)
A	G,l2+16(FP)
S	a2;a0:C$2,F;a1:
A F,r0+24(FP)
g(f)
a2:D	L,M;A(J)(M),M;C$27921624,Q;T	Q,M;v	ae;E$8,L,M;D	M,M;A(J)(M),M;E$4,M,Q;D	Q,Q;A(J)(Q),Q;T	Q,G;v	a3;C$1,H;S	ad;a3:N	Q,a4;C	l,H;S	ad;a4:N	G,a5;C	l,H;S	ad;a5:E$20,Q,U;D	U,U;y(J)(U),U;E$20,G,Y;D	Y,Y;y(J)(Y),Y;T	U,Y;AA	a6;C	l,H;S	ad;a6:E$22,Q,U;D	U,U;j(J)(U),U;r$1,U,Y;E$22,G,O;D	O,O;j(J)(O),O;r$1,O,W;T	Y,W;AA	a7;C	l,H;S	ad;a7:C	U,Y;s	O,Y,Y;AS$6,Y;AA	a8;C	l,H;S	ad;a8:A	L,64a;A	M,60a;A	Q,68a;E$4,G,Y;D	Y,Y;E$4,Q,O;D	O,O;A(J)(Y),K;A(J)(O),H;AW$0,U,a9;C F,8a;d(H,K),16a;P ·gcasmFwdFn25109(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;N	F,aa;C	G,F
A	l2+16(FP),G
A	64a,L;A	60a,M;C	l,H;S	ad;a9:C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,aa;C	G,F
A	l2+16(FP),G
A	64a,L;A	60a,M;C	l,H;S	ad;aa:A	68a,L;E$16,L,M;D	M,M;A(J)(M),M
A	l2+16(FP),Q
E$16,Q,U;D	U,U;A(J)(U),U;T	M,U;AA	ab;C	G,F;C	Q,G;A	64a,L;A	60a,M;C	l,H;S	ad;ab:Z	M,ac;C	G,F;C	Q,G;A	64a,L;A	60a,M;C$1,H;S	ad;ac:E$8,L,L;D	L,L;A(J)(L),H;E$8,Q,L;D	L,L;A(J)(L),K;C	G,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn25109(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;T$0,F;AK	NE,L;C	G,F
A	l2+16(FP),G
A	60a,M;C	L,H;A	64a,L;ad:Z	H,ae;E$28,M,Q;D	Q,Q;j(J)(Q),Q;AS$3,Q;v	af;ae:E$4,L,L;D	L,L;A(J)(L),L;N	L,a2;C$2,F;S	a1;af:E$8,M,H;D	H,H;D	M,K;A(J)(H),H;A(J)(K),K;Z	K,ag;C	H,F;S	a1;ag:T$0,H;C$81,K;AF	NE,H,K,F
A F,r0+24(FP)
g(f)

TEXT ·Fn25283(SB),$96-12
I
C m+0(FP),F
u(F),AP;C$64,H;STP(F,H),8a;P ·gcasmFwdFn16409(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a5;C	32(F),H;C	·_consts+1072(SB),K;A(H)(K),H;N	H,a8;C F,8a;P ·gcasmFwdFn37763(SB)
C	m+0(FP),F
C$9302945,H;C$61,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),H
C	32(H),K;C$9302945,G;T	G,F;AA	a3;C	·_consts+1080(SB),J;E	F,J,J;X	G,J,J;D	J,J;j(K)(J),J;X	G,F,G;N	J,a2;C	·_consts+1088(SB),J;A(K)(J),J;Z	J,a1;D	J,L;A(K)(L),L;Z	L,a0;A	F,72a;A	G,84a;E$4,J,J;S	aa;a0:C	l,F;S	a4;a1:C	l,F;S	a4;a2:C	l,F;S	a4;a3:C	l,F;a4:C	·_consts+1096(SB),G;A	F,(K)(G);Z	F,a8;C$9154951,K;C	F,G;C	H,F;C	G,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37934(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a6;a5:C	l,F
A F,r0+8(FP)
g(f)
a6:C	32(G),H;C	·_consts+1072(SB),K;A	F,(H)(K);Z	F,a8;E$72,F,K;D	K,K;C$-1,G;A	G,(H)(K);E$44,F,G;D	G,G;A(H)(G),G;Z	G,a7;C$10,G;A	G,(H)(K);a7:D	F,K;A(H)(K),G;AN$64,G,G;A	G,(H)(K);a8:C$1,F
A F,r0+8(FP)
g(f)
a9:E$4,M,M;C	J,H;A	84a,G;C	U,L;C	M,J;aa:A	L,80a;A	J,76a;C	H,F;C$9302945,H;C	L,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn38000(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;N	F,ab;A	80a,M;A	72a,Q;E	Q,M,M;C$9302945,U;X	U,M,U;D	U,U;j(L)(U),U;T$61,U;v	ac;S	ad;ab:A	72a,Q;ac:A	76a,M;D	M,U;A(L)(U),U;N	U,a9;S	ae;ad:C$9302944,G;X	G,M,F;C	J,H;C	L,K;S	a4;ae:C	J,H;C	L,K;C	l,F;S	a4

TEXT ·Fn25288(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a3
A	H,l0+8(FP)
C	32(F),J;E$20,H,L;D	L,L;C	L,64a;A(J)(L),M;Z	M,a0;E$488,M,M;D	M,M;j(J)(M),J;AW$3,J,a4;a0:C F,8a;P ·gcasmFwdFn19277(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a5;Z	F,a2;C	32(H),G;C	64a,J;A(G)(J),J;N	J,a1;C	H,F
A	l1+12(FP),K
A	l2+16(FP),G
S	a4;a1:E$488,J,J;D	J,J;y(G)(J),L;AN$8,L,L;AG	L,(G)(J);C	H,F
A	l1+12(FP),K
A	l2+16(FP),G
S	a4;a2:C	H,F
A	l0+8(FP),H
C$8546084,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn24486(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5;C$2,F
A F,r0+24(FP)
g(f)
a3:C F,8a;P ·gcasmFwdFn19277(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a5;Z	F,a7;C	H,F
A	l1+12(FP),K
A	l2+16(FP),G
a4:r$2147483647,G,G;C	K,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn19284(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:T$1,F;C$2,H;AF	NE,H,l,F
A F,r0+24(FP)
g(f)
a7:C$2,F
A F,r0+24(FP)
g(f)

TEXT ·Fn25298(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;E$8,H,G;D	G,G;A(K)(G),G;E$124,G,J;D	J,J;j(K)(J),L;C$251,M;r	M,L,L;u	L,(K)(J);E$32,G,G;D	G,G;A(K)(G),G;A	G,44a;E$4,G,J;D	J,J;A(K)(J),H;Z	H,a0;C	J,48a;C F,8a;A H,16a;P ·gcasmFwdFn16430(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;C	48a,G;A	l,(K)(G);A	44a,G;a0:D	G,J;A(K)(J),H;Z	H,a1;C	J,48a;C F,8a;A H,16a;P ·gcasmFwdFn16427(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;C	48a,G;A	l,(K)(G);A	44a,G;E$20,G,J;D	J,J;j(K)(J),L;r$254,L,L;u	L,(K)(J);a1:E$8,G,G;D	G,G;A(K)(G),H;Z	H,a2;C	G,48a;C F,8a;A H,16a;P ·gcasmFwdFn17227(SB)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),F;C	48a,H;A	l,(F)(H);a2:
g(f)
a3:
g(f)

TEXT ·Fn25308(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$2276,H,J;D	J,J;A(G)(J),L;Z	L,a0
C	F,m+0(FP)
C	J,64a;E$2280,H,M;D	M,M;A(G)(M),Q;T$0,L;Ag	a1;C	M,56a;C	l,H;C	l,K;S	a6;a0:
g(f)
a1:C	·_consts+1032(SB),L;A(G)(L),G;z	56(F),(L,M);AC	M,G;AJ	a4;E	G<<4,L,G;z(G),(G,AD);C	Ty3(SB),H;AC	H,G;v	a3;C(AD),K;C	Q,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),F;C	64a,H;C	l,(F)(H);S	a0;a2:
g(f)
a3:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:E$4,M,H;C	Q,K;C	L,Q;a6:A	H,52a;A	K,48a;E	Q,H,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;P ·gcasmFwdFn25070(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;C	56a,J;A(G)(J),L;A	52a,M;E	M,L,Q;D	Q,Q;A	l,(G)(Q);A	48a,Q;E$1,Q,Q;C	64a,U;A(G)(U),Y;T	Q,Y;AZ	a5;C	U,J;C	L,Q;S	a1

TEXT ·Fn25393(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$4,H,L;D	L,L;A(J)(L),M;T	M,K;Aa	a2;AA	a1;N	K,a0;D	H,H;A(J)(H),H;D	H,H;u	l,(J)(H);A	l,(J)(L);C	l,F
A F,r0+16(FP)
g(f)
a0:
A	K,l1+12(FP)
C	J,80a;C	L,72a;D	H,L;C	L,64a;A(J)(L),H;X	K,M,J;E	H,J,J;C	K,G;C	J,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	72a,J
A	l1+12(FP),L
C	80a,M;A	L,(M)(J);C	64a,J;A(M)(J),J;E	J,L,J;D	J,J;u	l,(M)(J);C	l,F
A F,r0+16(FP)
g(f)
a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C$43,F
A F,r0+16(FP)
g(f)

TEXT ·Fn25501(SB),$160-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$1624,H,J;D	J,J;j(G)(J),G;AO$0,G,a0;C	l,F;S	aa;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,144a;A	80(F),G;A	G,112a;X$16,G,K;A	K,116a;A	K,80(F);C$26781864,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37733(SB);A 24a,F;AQ$1,F;AA	a1
C	m+0(FP),F
C	32(F),Q;A	112a,U;X$8,U,Y;D	Y,Y;A(Q)(Y),Y;A	116a,H;D	H,O;C(Q)(O),O;C$1000000000,W;Av	W,Y,O,Y;S	a2;a1:
C	m+0(FP),F
C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn37737(SB);C 24a,F;C$1000000000,K;Ah	F,K,K
C	m+0(FP),G
C	32(G),Q;Aw$1,F;AF	NE,K,l,Y;C	G,F;A	116a,H;A	112a,U;a2:
A	l0+8(FP),O
E$1416,O,W;D	W,W;Al$1,Y,Y;C$-8543223759426509416,R;BE	R,Y,Y;A	H,80(F);C(Q)(W),R;AC	Y>>28,R;AA	a5;E$1400,O,M;D	M,M;X$8,U,U;D	U,U;C	U,136a;Al$28,Y,U;C	U,(Q)(W);X	R,U,U;C$1,Y;AF	HS,Y,U,K;C	K,128a;C(Q)(M),J;C	J,120a;C	l,G;C	l,L;C F,8a;A H,16a;STP(K,G),24a;STP(J,L),40a;P ·gcasmFwdFn38032(SB)
C	m+0(FP),F
C	32(F),M
A	l0+8(FP),H
E$1392,H,Q;C	136a,U;C(M)(U),U;CBZ	U,a3;D	Q,U;C(M)(U),U;E$1408,H,Y;D	Y,Y;C	U,(M)(Y);A	112a,U;C	H,O;C	M,Q;S	a5;a3:E$1408,H,U;D	U,U;C(M)(U),Y;C	128a,O;C	120a,W;Ah	W,O,O;MVN	O,W;AC	W,Y;Af	a4;D	Q,Y;C(M)(Y),Y;C	Y,(M)(U);A	112a,U;C	H,O;C	M,Q;S	a5;a4:E	Y,O,Y;D	Q,O;C(M)(O),O;AC	Y,O;AF	HI,Y,O,Y;C	Y,(M)(U);A	112a,U;C	H,O;C	M,Q;a5:A	U,80(F);E$1408,O,U;D	U,U;C(Q)(U),Y;CBZ	Y,a6;X$1,Y,Y;C	Y,(Q)(U);C	l,H;S	a7;a6:C$-1,H;a7:N	H,a8;C	l,F;S	aa;a8:C	144a,U;j(Q)(U),Y;AO$0,Y,a9;C	l,F;S	aa;a9:E$492,O,U;D	U,U;C$15,Y;A	Y,(Q)(U);E$1500,O,U;D	U,U;A(Q)(U),K;C	O,H;C$11,G;C	l,J;C	l,L;C$1,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn25474(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,ab;N	F,aa;C	32(Q),H;C	144a,K;j(H)(K),G;AN$1,G,G;u	G,(H)(K);C	l,F;aa:
A F,r0+16(FP)
g(f)
ab:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn25594(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$336,H,J;D	J,J;A(G)(J),J;N	J,a6;a0:E$348,H,H;D	H,H;A(G)(H),H;N	H,a2;C	l,F;a1:
A F,r0+16(FP)
g(f)
a2:E$28,H,J;D	J,J;A(G)(J),J;N	J,a4;a3:D	H,H;A(G)(H),H;N	H,a2;C	l,F;S	a1;a4:E$28,J,L;D	L,L;A(G)(L),L;T	L,K;AA	a5;D	J,J;A(G)(J),J;N	J,a4;S	a3;a5:C	J,F
A F,r0+16(FP)
g(f)
a6:E$28,J,L;D	L,L;A(G)(L),L;T	L,K;AA	a7;D	J,J;A(G)(J),J;N	J,a6;S	a0;a7:C	J,F;S	a1

TEXT ·Fn25602(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0;C	32(F),K;E$76,H,G;D	G,G;A(K)(G),G;E$328,G,G;D	G,G;A(K)(G),G;N	G,a3;S	a1;a0:C$-39,F
A F,r0+16(FP)
g(f)
a1:E$65,H,H;D	H,H;u(K)(H),F
A F,r0+16(FP)
g(f)
a2:C	J,G;a3:D	G,J;A(K)(J),J;E$16,G,L;D	L,L;A(K)(L),L;Z	L,a4;T$5,L;Aq	a4;E$12,G,G;D	G,G;A(K)(G),G;D	G,L;j(K)(L),L;r$254,L,L;T$94,L;v	a4;E$28,H,L;D	L,L;A(K)(L),L;E$1,G,G;D	G,G;A(K)(G),G;AI$16,G,M;s	G,M,M;C$4278255360,Q;r	Q,M,M;AI$8,G,G;s	M>>8,G,G;T	G,L;AA	a5;a4:N	J,a2;S	a1;a5:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn25663(SB),$208-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),H;D	M,M;A	80(F),Q;X$16,Q,U;A(H)(M),M;A	U,80(F);T$4,J;Aq	a0
C	F,m+0(FP)
A	L,l4+24(FP)
A	Q,24a;X$12,Q,J;D	U,U;A	J,(H)(U);r$65280,K,Y;AV$40,Y,Y;r$16711680,K,O;r$4278190080,K,W;AV$8,W,W;AN	O<<24,W,O;q$8,K,$24,W;r$4278190080,W,W;q$24,K,$8,R;r$16711680,R,R;AN	W,R,W;E$76,M,R;E$124,M,V;D	J,J;X$8,Q,c;D	c,c;E$136,M,k;D	k,k;E$132,M,n;D	n,n;E$128,M,t;D	t,t;D	V,V;E$120,M,w;D	w,w;E$116,M,AE;D	AE,AE;E$112,M,AR;D	AR,AR;E$108,M,AY;D	AY,AY;E$104,M,Ak;D	Ak,Ak;E$100,M,Aj;D	Aj,Aj;E$96,M,Ad;D	Ad,Ad;E$92,M,AD;D	AD,AD;E$88,M,L;D	L,L;E$84,M,Q;D	Q,Q;E$80,M,M;D	M,M;D	R,R;D	K,K;AN	K<<56,Y,K;AN	K,O,K;AN	W,K,K;C	K,(H)(J);A(H)(U),K;E$8,K,K;A	K,(H)(U);A	l,(H)(V);A	l,(H)(t);A(H)(J),K;A	K,(H)(n);A(H)(c),K;A	K,(H)(k);A	80(F),J;A(H)(n),U;A(H)(t),Y;A(H)(V),O;A(H)(w),W;A(H)(AE),c;A(H)(AR),k;A(H)(AY),n;A(H)(Ak),w;A(H)(Aj),AE;A(H)(Ad),AR;A(H)(AD),AY;A(H)(L),L;A(H)(Q),Q;A(H)(M),M;A(H)(R),R;C	l,Ak;S	a2;a0:C$-1,H;a1:A	Q,80(F);C	H,F;E$200,RSP,R29
A F,r0+32(FP)
g(f)
a2:E	J,Ak,Aj;X$64,Aj,Ad;E	G,Ak,AD;D	AD,F;j(H)(F),F;D	Ad,Ad;u	F,(H)(Ad);E$1,AD,Ad;D	Ad,Ad;j(H)(Ad),Ad;X$63,Aj,F;D	F,F;u	Ad,(H)(F);E$2,AD,Ad;D	Ad,Ad;j(H)(Ad),Ad;X$62,Aj,F;D	F,F;u	Ad,(H)(F);E$3,AD,Ad;D	Ad,Ad;j(H)(Ad),Ad;X$61,Aj,Aj;D	Aj,Aj;u	Ad,(H)(Aj);E$4,Ak,Ak;T$4,Ak;v	a2;A	K,20a;A	U,76a;A	Y,16a;C	V,192a;A	W,64a;A	c,60a;A	k,56a;A	n,52a;A	L,48a;A	Q,44a;A	M,40a;C	AY,F;C	AR,G;C	AE,Ak;C	w,Aj;C	R,Ad;C	O,AD;C$-20,F;A	F,68a;C	AY,F;S	a4;a3:E$2,AY,AY;A	AY,68a;C	AE,AY;C	U,AE;C	c,U;C	L,c;C	V,L;C	192a,V;C	AR,V;C	k,AR;C	V,k;C	192a,V;a4:E	R,AY,R;s	R,O,O;E	L,w,L;s	L,K,K;E	Q,AE,Q;s	Q,U,U;E	M,AR,M;s	M,Y,Y;AI$16,O,O;E	O,n,n;s	AY,n,AY;AI$20,AY,AY;E	R,AY,R;s	R,O,O;AI$24,O,O;E	O,n,n;s	AY,n,AY;AI$25,AY,AY;AI$16,K,K;E	K,W,W;s	W,w,w;AI$20,w,w;E	L,w,L;E	AY,L,V;s	L,K,K;AI$16,U,L;E	L,c,U;s	U,AE,c;AI$20,c,c;E	Q,c,Q;s	Q,L,L;AI$24,L,L;s	V,L,AE;E	L,U,L;s	c,L,U;AI$16,AE,c;AI$16,Y,Y;E	Y,k,k;s	k,AR,AE;AI$20,AE,AE;E	M,AE,M;s	M,Y,Y;AI$24,Y,Y;E	Y,k,k;E	c,k,AR;s	AY,AR,AY;s	AE,k,k;AI$20,AY,AE;E	AE,V,V;s	c,V,c;AI$24,c,c;E	c,AR,AR;s	AE,AR,AE;AI$25,AE,AE;AI$24,K,K;E	W,K,W;s	w,W,w;AI$25,w,w;E	Q,w,Q;s	Y,Q,Y;AI$16,Y,Y;E	Y,n,n;s	w,n,w;AI$20,w,w;E	w,Q,Q;s	Y,Q,Y;AI$24,Y,Y;E	Y,n,n;s	w,n,w;AI$25,w,w;AI$25,U,U;E	M,U,M;s	O,M,O;AI$16,O,O;E	O,W,W;s	U,W,U;AI$20,U,U;E	U,M,M;s	O,M,O;AI$24,O,O;E	O,W,W;s	U,W,U;AI$25,U,U;AI$25,k,k;E	R,k,R;s	R,K,K;AI$16,K,K;E	L,K,L;s	k,L,k;AI$20,k,k;E	k,R,R;s	R,K,K;AI$24,K,K;E	L,K,L;s	k,L,k;AI$25,k,k;A	68a,AY;AQ$2,AY;v	a3;C	t,184a;A	AD,116a;A	G,112a;A	F,108a;A	Ad,104a;A	V,72a;A	AE,100a;A	Q,28a;A	M,32a;A	R,36a;A	k,96a;X$64,J,AY;A	AY,8a;D	AY,t;C	t,176a;A(H)(t),AY;A	AY,12a;X$60,J,t;A	t,92a;X$56,J,AY;A	AY,88a;X$52,J,R;A	R,84a;X$48,J,Ad;A	Ad,80a;X$44,J,M;X$40,J,t;D	t,t;C	t,168a;A(H)(t),t;X$36,J,Q;X$32,J,AY;D	AY,AY;C	AY,160a;A(H)(AY),AY;X$28,J,V;X$24,J,R;X$20,J,F;X$16,J,AE;D	AE,AE;C	AE,152a;A(H)(AE),AE;X$12,J,Ad;D	Ad,Ad;C	Ad,144a;A(H)(Ad),Ad;X$8,J,G;D	G,G;C	G,136a;A(H)(G),G;X$4,J,J;D	J,J;C	J,128a;A(H)(J),J;A	20a,k;E	K,k,K;s	K,J,K;A	76a,J;E	c,J,J;s	J,G,G;A	16a,J;E	Y,J,Y;s	Y,Ad,Y;E	O,AD,O;s	O,AE,O;D	F,c;A(H)(c),k;A	64a,AE;E	W,AE,W;s	W,k,W;D	R,R;A(H)(R),k;A	60a,AE;E	L,AE,L;s	L,k,L;D	V,V;A(H)(V),k;A	56a,AE;E	AR,AE,AE;s	AE,k,k;A	52a,AE;E	n,AE,n;s	n,AY,n;D	Q,Q;A(H)(Q),AE;E	w,Aj,w;s	w,AE,w;E	U,Ak,U;s	U,t,U;D	M,M;A(H)(M),t;A	112a,AE;D	96a,AR;E	AR,AE,AE;s	AE,t,t;D	80a,AE;A(H)(AE),AR;A	108a,AY;D	100a,Ak;E	Ak,AY,AY;s	AY,AR,AR;D	84a,AY;A(H)(AY),Ak;A	48a,Aj;A	72a,Ad;E	Ad,Aj,Aj;s	Aj,Ak,Ak;D	88a,Aj;A(H)(Aj),Ad;C	J,F;A	44a,J;A	28a,AD;E	AD,J,J;s	J,Ad,J;D	92a,Ad;C	Ad,120a;A(H)(Ad),AD;C	128a,Ad;A	K,(H)(Ad);C	136a,K;A	G,(H)(K);C	144a,K;A	Y,(H)(K);C	152a,K;A	O,(H)(K);A	W,(H)(c);A	L,(H)(R);A	k,(H)(V);C	160a,K;A	n,(H)(K);A	w,(H)(Q);C	168a,K;A	U,(H)(K);A	t,(H)(M);A	AR,(H)(AE);A	Ak,(H)(AY);A	J,(H)(Aj);A	40a,K;A	32a,G;E	G,K,K;s	K,AD,K;C	120a,G;A	K,(H)(G);A	104a,K;A	36a,G;E	G,K,K;A	12a,G;s	K,G,K;C	176a,G;A	K,(H)(G);A	116a,K;AQ$1,K;AK	EQ,G;E	F,G,G;A	24a,J;X$4,J,L;A	8a,M;C	l,F;S	a6;a5:C	Q,F;a6:E	M,F,Q;D	Q,Q;j(H)(Q),Q;E	L,F,U;D	U,U;u	Q,(H)(U);E$1,F,Q;T$4,Q;Aq	a5;C	184a,M;A	G,(H)(M);E$1,K,K;C	192a,G;A	K,(H)(G);D	L,K;A(H)(K),K
A	l4+24(FP),G
D	G,G;AI$16,K,L;s	K,L,L;C$4278255360,M;r	M,L,L;AI$8,K,K;s	L>>8,K,K;A	K,(H)(G)
C	m+0(FP),F
C	J,Q;C	l,H;S	a1

TEXT ·Fn25807(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;Z	H,a0;T	K,G;AJ	a0;C	32(F),L;Z	J,a1;D	J,M;j(L)(M),M;Z	M,a1;X$1,K,K;T	K,G;AJ	a1;E$1,J,J;S	a3;a0:C	G,F
A F,r0+24(FP)
g(f)
a1:E	H,G,H;D	H,H;u	l,(L)(H);S	a0;a2:E$1,J,J;a3:E	G,H,Q;D	Q,Q;u	M,(L)(Q);E$1,G,G;D	J,M;j(L)(M),M;Z	M,a1;T	G,K;Aa	a2;S	a1

TEXT ·Fn25825(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;AU	a0;P Hp16(SB);S	ab;a0:X$32,G,G;A	G,80(F);N	H,a1;C	l,H;S	a5;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
E$756,H,G;D	G,G;A(L)(G),G;Z	G,a2;z	56(F),(J,L);AC	L,G;AJ	aa;E	G<<4,J,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	a9;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a3;S	a7;a2:C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),G
a3:Z	F,a6
A	l1+12(FP),H
Z	H,a4;A	F,68a;C	l,K;C	F,J;C	G,F;C	H,L;C	J,H;C	L,G;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB);A	68a,F
C	m+0(FP),G
a4:C	F,H;C	G,F;a5:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
a6:C	G,F
A	l0+8(FP),H
C$8402354,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn25806(SB)
C	m+0(FP),G
A	40(G),G;N	G,a7;P Hp16(SB);S	a8;a7:C	l,F
A F,r0+16(FP)
g(f)
a8:S	a8;a9:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn25898(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;E$9,H,G;D	G,G;j(F)(G),G;T$7,G;Aa	a3;E$4,H,H;D	H,H;A(F)(H),H;T$1,G;v	a0;C$24778896,G;S	a2;a0:T$2,G;v	a1;C$24779152,G;S	a2;a1:T$4,G;v	a3;C$24779408,G;a2:Z	H,a3;C	K,J;S	a4;a3:
g(f)
a4:D	K,L;j(F)(L),M;E	M,G,M;D	M,M;j(F)(M),M;u	M,(F)(L);E$1,K,K;E	J,H,L;T	L,K;Aq	a4;S	a3

TEXT ·Fn25954(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,H,J;D	J,J;A(G)(J),L;T	L,K;AA	a4
C	F,m+0(FP)
C	J,88a;N	K,a0;C	l,K;C	l,L;S	a2;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;Z	F,a3
C	m+0(FP),J
C	32(J),L;C	88a,M;A(L)(M),Q;N	Q,a1
A	l0+8(FP),H
C	L,G
A	l1+12(FP),K
C	F,L;C	J,F;S	a2;a1:A	F,68a;C	L,96a
A	l0+8(FP),M
D	M,M;A(L)(M),K
A	l1+12(FP),L
T	Q,L;AF	HI,Q,L,G;C	F,H;C	J,F;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
C	m+0(FP),F
A	l0+8(FP),H
C	96a,G
A	l1+12(FP),K
A	68a,L;a2:A	K,76a;A	L,72a;D	H,K;C	K,80a;A(G)(K),H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),K;C	88a,G;A	76a,J;A	J,(K)(G);C	80a,G;A	72a,J;A	J,(K)(G);S	a4;a3:C$26,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn26028(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$12,H,L;D	L,L;A	G,(J)(L);E$8,H,M;D	M,M;A	l,(J)(M);E$4,H,M;D	M,M;T$1,K;C$1,Q;AF	LS,Q,K,U;A	U,(J)(M);UMULL	G,U,M;Al$32,M,M;Ay	M,a4;AM	G,U,G;N	G,a0;C	l,K;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	L,80a;A	G,76a;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J
A	l0+8(FP),H
A	76a,G;C	80a,L;C$1,Q;C	F,M;C	K,F;C	M,K;a1:D	H,M;A	K,(J)(M);Z	K,a3;Z	G,a2;C	K,H;C	l,K;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB);C$1,Q;a2:C	Q,F
A F,r0+24(FP)
g(f)
a3:A	l,(J)(L);C	l,F
A F,r0+24(FP)
g(f)
a4:A	l,(J)(L);D	H,H;A	l,(J)(H);C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn26088(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;Z	F,a3
A	l2+16(FP),F
Z	F,a0;C$9362102,H;S	a1;a0:C$9361119,H;a1:
C	m+0(FP),G
C	32(G),J
A	l0+8(FP),L
D	L,M;j(J)(M),Q;N	Q,a2;C	l,Q;S	ab;a2:E$1,L,U;C$5,K;S	a6;a3:C$1,F;a4:
A F,r0+24(FP)
g(f)
a5:E$1,U,U;X$1,K,K;C	Y,H;a6:D	H,Y;j(J)(Y),Y;T	Y,Q;v	a9;Z	Y,a8;Z	K,a7;D	U,Q;j(J)(Q),Q;E$1,H,Y;N	Q,a5;C	l,Q;S	aa;a7:C	H,Y;S	aa;a8:C	H,Y;S	aa;a9:C	H,Y;aa:C	Y,H;ab:D	H,U;j(J)(U),U;T	U,Q;v	ac;C	M,64a;E$6,L,H;C	G,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;Z	F,ag
C	m+0(FP),F
C	32(F),J;C	F,G
A	l0+8(FP),L
C	64a,M
A	l2+16(FP),F
ac:Z	F,ad;C$9362106,F;S	ae;ad:C$9362088,F;ae:j(J)(M),M;Z	M,af;E$1,L,Q;C$1,H;S	ak;af:C	l,H;S	ah;ag:C$1,F;S	a4;ah:D	F,M;j(J)(M),J;T	J,H;AA	ai;C	l,F;S	a4;ai:E$2,L,H;C	G,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;T$0,F;AK	EQ,F;S	a4;aj:E$1,Q,Q;X$1,H,H;C	U,F;ak:D	F,U;j(J)(U),U;T	U,M;v	an;Z	U,am;Z	H,al;D	Q,M;j(J)(M),M;E$1,F,U;N	M,aj;C	l,M;S	ao;al:C	F,U;S	ao;am:C	F,U;S	ao;an:C	F,U;ao:C	U,F;C	M,H;S	ah

TEXT ·Fn26094(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;AU	a0;P Hp16(SB);S	a8;a0:X$32,G,G;A	G,80(F);Z	H,a4;E$4,H,G;D	G,G;A(L)(G),G;N	G,a1;C	F,K;C	H,F;C$1,H;S	a3;a1:E$24,H,J;D	J,J;A(L)(J),M;N	M,a2;C	F,K;C	H,F;C$1,H;S	a3;a2:E$16,G,G;D	G,G;A(L)(G),G;z	56(F),(L,Q);AC	Q,G;AJ	a7;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	a6
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,32a;C(AD),K;C	M,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a5;C	32(K),L;C	32a,F;A	l,(L)(F)
A	l0+8(FP),F
D	F,H;C	l,(L)(H);C	l,H;a3:E$8,F,F;D	F,F;A	H,(L)(F);C	K,F;a4:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a5:
g(f)
a6:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:AT$0;S	a8

TEXT ·Fn2618(SB),$16-32
I
C m+0(FP),F
AB l0+8(FP),F0
AB l1+16(FP),F1
Ac$(0.0),F0;BPL	a0;AB	F0,F;s$-9223372036854775808,F,F;AB	F,F0;a0:AB$(0.5),F1;Ac	F1,F0;Af	a3;AB$(1.5),F1;Ac	F1,F0;Aa	a1;An	F0,F0,F2;AB$(-2.5),F3;An	F0,F3,F3;Am	F3,F2,F2;Am	F2,F1,F1;S	a2;a1:AB	l,F1;a2:AB	F1,F0
AB F0,r0+24(FP)
g(f)
a3:Am	F0,F0,F1;An	F0,F1,F1;AB$(1.0),F2;BA	F1,F2,F0
AB F0,r0+24(FP)
g(f)

TEXT ·Fn2622(SB),$128-32
I
C m+0(FP),F
AB l0+8(FP),F0
AB l1+16(FP),F1
u(F),AP;Ac$(0.0),F0;v	a0;AB$(1.0),F1;S	aj;a0:BPL	a1;AB	F0,K;s$-9223372036854775808,K,K;AB	K,F0;a1:Ac	F1,F0;BPL	ai
C	F,m+0(FP)
AB	F1,l1+16(FP)
AB	F0,96a;A	80(F),K;A	K,92a;X$16,K,H;A	H,88a;AB	·gcf64_400921fb54442d18(SB),F2;An	F0,F2,F3;AB	F3,112a;AB	F3,G;q$32,G,$31,G;A	H,80(F);C$1072243195,J;T	J,G;Aa	a3;C$1045430272,L;T	L,G;AJ	a2;AB	F3,F4;S	aa;a2:AB	F3,F0;AB	l,F1;C	l,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0
C	m+0(FP),F
A	88a,H;A	92a,K;C$1072243195,J
AB	l1+16(FP),F1
AB	·gcf64_400921fb54442d18(SB),F2;AB	112a,F4;AB	F0,F3;AB	96a,F0;S	aa;a3:C$2146435072,L;T	L,G;Aq	a4;BA	F3,F3,F4;S	a9;a4:AB	F3,F0;C F,8a;AB F0,16a;A H,24a;P ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),K
C	32(K),G;A	92a,J;X$8,J,L;D	L,L;A	88a,M;D	M,Q;r$3,F,U;AB(G)(L),F1;AB(G)(Q),F0;T$1,U;AA	a7;T$2,U;AA	a6;T$3,U;v	a5;C	K,F;C F,8a;Au(F0,F1),16a;P ·gcasmFwdFn37863(SB);AB 32a,F0;AB	F0,H;s$-9223372036854775808,H,H;AB	H,F2;S	a8;a5:C	K,F;C$1,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0;AB	F0,F2;S	a8;a6:C	K,F;C$1,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0;AB	F0,K;s$-9223372036854775808,K,K;AB	K,F2;S	a8;a7:C	K,F;C F,8a;Au(F0,F1),16a;P ·gcasmFwdFn37863(SB);AB 32a,F0;AB	F0,F2;a8:
C	m+0(FP),F
A	88a,H;A	92a,K;C$1072243195,J;AB	96a,F0
AB	l1+16(FP),F1
AB	112a,F3;AB	F2,F4;AB	·gcf64_400921fb54442d18(SB),F2;a9:AB	F4,F3;AB	112a,F4;aa:AB	F3,104a;Az	F1,F4,F5;AB	F5,G;q$32,G,$31,G;A	H,80(F);T	J,G;Aa	ab;C$1045430272,J;T	J,G;Aq	ah;AB	F5,F0;AB	l,F1;C	l,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0
C	m+0(FP),F
A	92a,K
AB	l1+16(FP),F1
AB	·gcf64_400921fb54442d18(SB),F2;AB	104a,F3;AB	112a,F4;AB	F0,F5;AB	96a,F0;S	ah;ab:C$2146435072,J;T	J,G;Aq	ac;BA	F5,F5,F5;S	ah;ac:AB	F5,F0;C F,8a;AB F0,16a;A H,24a;P ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),K
C	32(K),G;A	92a,J;X$8,J,L;D	L,L;A	88a,M;D	M,M;r$3,F,Q;AB(G)(L),F1;AB(G)(M),F0;T$1,Q;AA	af;T$2,Q;AA	ae;T$3,Q;v	ad;C	K,F;C F,8a;Au(F0,F1),16a;P ·gcasmFwdFn37863(SB);AB 32a,F0;AB	F0,H;s$-9223372036854775808,H,H;AB	H,F2;S	ag;ad:C	K,F;C$1,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0;AB	F0,F2;S	ag;ae:C	K,F;C$1,H;C F,8a;Au(F0,F1),16a;A H,32a;P ·gcasmFwdFn37865(SB);AB 40a,F0;AB	F0,K;s$-9223372036854775808,K,K;AB	K,F2;S	ag;af:C	K,F;C F,8a;Au(F0,F1),16a;P ·gcasmFwdFn37863(SB);AB 32a,F0;AB	F0,F2;ag:
C	m+0(FP),F
A	92a,K;AB	96a,F0
AB	l1+16(FP),F1
AB	104a,F3;AB	112a,F4;AB	F2,F5;AB	·gcf64_400921fb54442d18(SB),F2;ah:A	K,80(F);An	F1,F3,F1;An	F1,F5,F1;An	F4,F0,F3;An	F3,F2,F2;Az	F2,F1,F1;S	aj;ai:AB	l,F1;aj:AB	F1,F0
AB F0,r0+24(FP)
g(f)

TEXT ·Fn26338(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),F;C	l,M;S	a1;a0:E	K<<1,Q,H;E$64,G,G;E$1,M,M;a1:T	M,L;AA	a4;C	H,Q;C	l,U;S	a3;a2:E$2,H,Y;D	Y,Y;y(F)(Y),Y;D	H,O;y(F)(O),O;E	O,Y,Y;AV$2,Y,Y;E	U,G,O;D	O,O;AG	Y,(F)(O);E$2,U,U;E$4,H,H;a3:T	U,J;Aa	a2;S	a0;a4:
g(f)

TEXT ·Fn2652(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,J;A(G)(J),G;z	56(F),(L,M);AC	M,G;AJ	ae;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	ad
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,48a;C(AD),G;C	K,H;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a3;AQ$1,F;v	a0;C	l,F;S	a6;a0:C	32(K),G;C	48a,J;A(G)(J),G;z	56(K),(L,M);AC	M,G;AJ	ac;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	ab;A	F,44a;C(AD),G;C	K,F
A	l1+12(FP),H
P(G)
C	m+0(FP),K
A	40(K),G;N	G,a3;AQ$1,F;v	a1;C	l,F;S	a6;a1:C	32(K),G;C	48a,J;A(G)(J),G;z	56(K),(L,M);AC	M,G;AJ	aa;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	a9;A	F,40a;C(AD),G;C	K,F
A	l1+12(FP),H
P(G)
C	m+0(FP),K
A	40(K),G;N	G,a3;AQ$1,F;v	a2;C	l,F;S	a6;a2:C	32(K),G;C	48a,J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a8;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	a7;A	F,36a;C(AD),G;C	K,F
A	l1+12(FP),H
P(G)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:AQ$1,F;v	a5;C	l,F;S	a6;a5:C	32(K),H
A	l0+8(FP),K
D	K,K;A	40a,G;AV$16,G,G;A	44a,J;AN	J<<24,G,G;A	36a,J;AN	J<<8,G,G;AN	F,G,G;A	G,(H)(K);C$1,F;a6:
A F,r0+16(FP)
g(f)
a7:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	G,F;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:C	G,F;C	Ty2(SB),K;P	Tsig(SB);ac:P	Tbnd(SB);ad:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);ae:P	Tbnd(SB);AT$0

TEXT ·Fn2659(SB),$96-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:C	32(F),J;X$224,G,L;A	L,80(F);D	H,M;A(J)(M),M;E$12,M,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a6;E	J<<4,M,J;z(J),(J,AD);C	Ty4(SB),M;AC	M,J;v	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	L,80a;C(AD),J;X$208,G,K;A	K,84a;P(J)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),J;A	80a,G;D	G,L;A	84a,M;A	M,(J)(L);C$4,H;C$8623555,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn2709(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),K
A	l0+8(FP),H
E$12,H,G;D	G,G;A(K)(G),K;A	K,76a;C F,8a;A H,16a;P ·gcasmFwdFn30352(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	76a,H;Z	H,a1;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn14365(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;P Hp16(SB);S	a4;a1:C$3,H;C$9755846,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn2709(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C$99,H;C F,8a;A H,16a;P ·gcasmFwdFn37793(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2;P Hp16(SB);S	a3;a2:
g(f)
a3:S	a3;a4:S	a4;a5:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:AT$0;S	a7

TEXT ·Fn26796(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$4048,K,Q;D	Q,Q;A(M)(Q),Q;D	Q,Q;A(M)(Q),Q;E$26,Q,U;D	U,U;u	l,(M)(U);D	Q,U;j(M)(U),U;z	·_consts+1104(SB),(Y,O);E	U,Y,Y;D	Y,Y;j(M)(Y),Y;E	U,O,U;D	U,U;j(M)(U),M;T	Y,M;AF	HI,Y,M,M;T$8,M;Aq	a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
E$26,Q,L;A	L,84a;C$2147483647,G;C$17228,J;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn26798(SB)
C	m+0(FP),F
A	40(F),M;N	M,a0;C	32(F),M;A	84a,L;D	L,Q;j(M)(Q),M;N	M,a1
A	l0+8(FP),H
A	l1+12(FP),K
C$2147483647,G;C$17228,J;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn26799(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn26814(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),F;E$1,H,H;C$4,M;S	a1;a0:u	L,O;X	O,k,W;E	w,O,O;E	H,K,H;X$1,M,M;T$127,W;AF	GE,Aj,W,W;AQ$128,W;AF	LE,Ad,W,W;s$128,W,W;u	W,(F)(c);T$127,O;AF	GE,Aj,O,O;AQ$128,O;AF	LE,Ad,O,O;s$128,O,O;u	O,(F)(Y)
A	l4+24(FP),L
a1:Z	M,a3;D	J,Q;j(F)(Q),Q;D	G,U;j(F)(U),U;X$3,H,Y;X$2,H,O;D	O,O;j(F)(O),W;X$1,H,R;D	R,R;j(F)(R),V;D	H,c;j(F)(c),k;X	V,k,n;A	n,t;X	V,W,w;A	w,AE;D	L,AR;j(F)(AR),AR;s$128,V,V;D	Y,Y;j(F)(Y),AY;X	W,AY,Ak;A	Ak,Aj;X	k,AY,Ad;A	Ad,AD;s$128,AY,AY;s$128,k,k;s	Aj->31,Ak,Ak;X	Aj->31,Ak,Ak;s	t->31,n,n;X	t->31,n,n;s$128,W,W;s	AE->31,w,t;X	AE->31,t,t;s	AD->31,Ad,w;X	AD->31,w,w;q$1,w,$31,w;E	t<<1,w,t;u	V,V;u	AY,w;u	k,k;X	k,w,AE;u	W,W;X	W,V,AY;E	AY<<1,AY,AY;T$127,AE;C$127,Aj;AF	GE,Aj,AE,AE;AQ$128,AE;C$-128,Ad;AF	LE,Ad,AE,AE;T	Ak,AR;AK	HS,AD;T	n,AR;AK	HS,AR;r	AR,AD,L;T$0,L;AF	EQ,AE,l,L;E	AY,L,L;AQ$128,L;AF	LE,Ad,L,L;T$127,L;AF	GE,Aj,L,L;T	Ak,Q;AK	HS,AE;T	n,Q;AK	HS,Q;r	AE,Q,Q;T	t,U;AK	HS,U;r	U,Q,Q;C	l,U;X	Q,U,Q;r	Q,L,L;T$123,L;C$123,Q;AF	GE,Q,L,n;E$4,n,n;u	n,n;C	n,t;X	t->3,V,V;T$127,V;AF	GE,Aj,V,V;AQ$128,V;AF	LE,Ad,V,V;s$128,V,V;u	V,(F)(R);T$124,L;C$124,R;AF	GE,R,L,L;E$3,L,L;u	L,L;E	L->3,W,L;T$127,L;AF	GE,Aj,L,L;AQ$128,L;AF	LE,Ad,L,L;s$128,L,L;u	L,(F)(O);AS	AR,AD;AA	a2;BD$3,n,$29,L;E$1,L,L;q$1,L,$31,L;S	a0;a2:C	l,L;S	a0;a3:
g(f)

TEXT ·Fn26835(SB),$16-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
X$8,Q,Q;X	M,G,U;A	U,Y;X	L,J,O;A	O,W;X	J,G,G;A	G,J;A	Q,Q;r$31,Q,Q;AV	Q,H,H;X	L,M,L;A	L,M;s	Y->31,U,U;X	Y->31,U,U;q$1,U,$31,U;s	W->31,O,Y;X	W->31,Y,Y;E	Y<<1,U,U;AV	Q,K,K;s	J->31,G,G;X	J->31,G,G;s	M->31,L,J;X	M->31,J,J;AG	H,H;AG	K,K;T	U,K;AK	GE,K;T	G,H;AK	GE,G;T	J,H;AK	GE,H;r	H,G,H;r	K,H,H;C	l,K;X	H,K,F
A F,r0+40(FP)
g(f)

TEXT ·Fn2684(SB),$64-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;E$17,F,K
A	l1+12(FP),G
T	K,G;Af	a2
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),K
D	K,G;C(H)(G),G;E$8,K,J;D	J,J;C(H)(J),J;E$16,K,L;D	L,L;j(H)(L),L;C$7381244140190130514,M;s	M,G,G;C$7309475734889000041,M;s	J,M,J;AN	J,G,G;s$32,L,J;AN	G,J,G;Ay	G,a1;Z	F,a0;E$17,K,J
A	l2+16(FP),G
C	F,L;S	a7;a0:C	l,G;S	a4;a1:C	l,F;S	a3;a2:C	l,F;a3:
A F,r0+24(FP)
g(f)
a4:Z	G,a5;C	l,F;S	a3;a5:E	K,F,K;E$17,K,K;D	K,K;j(H)(K),H;T$0,H;AK	EQ,F;S	a3;a6:X$1,F,F;E$1,J,J;E$1,G,G;a7:D	J,M;j(H)(M),M;D	G,Q;j(H)(Q),Q;T	M,Q;v	a8;T$1,F;v	a6;C	L,F;C	l,G;S	a4;a8:X	Q,M,G;C	L,F;S	a4

TEXT ·Fn26959(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;Z	K,a4;C	·_consts+1120(SB),J;E	H,J,H;D	H,H;A(G)(H),H;N	H,a0;C$1,H;S	a3;a0:E$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1128(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T$63,J;Af	a1;C$1,H;S	a3;a1:C	·_consts+1136(SB),L;E	H,L,L;D	L,L;A(G)(L),L;T$63,L;Aa	a2;E	J<<9,H,H;E	L<<3,H,H;C	·_consts+1144(SB),J;E	H,J,H;D	H,H;C(G)(H),H;D	K,K;ROR$32,H,H;C	H,(G)(K);a2:AK	HI,H;a3:C	H,F
A F,r0+16(FP)
g(f)
a4:C$8,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27059(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
D	G,J;X$1,J,J;C$1,L;AV	J,L,J;C	32(F),F;C	l,L;X	J,L,L;X$1,J,J;T$0,K;AF	GT,K,l,K;S	a1;a0:A	Q,(F)(M);E$4,H,H;X$1,K,K;a1:Z	K,a2;D	H,M;A(F)(M),Q;C	Q,U;AC	J,U;AF	LT,U,J,Y;AC	L,U;AF	LT,L,Y,U;T$0,G;Ag	a0;C	U,Q;S	a0;a2:
g(f)

TEXT ·Fn27102(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;A	J,36a;X$16,J,L;A	L,80(F);X$4,J,L;D	L,L;C	L,48a;A	l,(G)(L);AV$5,K,M;X	K<<2,M,M;X$28,M,M;S	a1;a0:A	36a,J;X$4,J,Q;C	32(K),G;D	Q,Q;A(G)(Q),U;A	44a,Y;X$1,Y,Y;A	40a,O;X$28,O,M;T$0,F;AK	EQ,O;AN	O,U,U;A	U,(G)(Q);C	K,F
A	l0+8(FP),H
C	48a,L;C	Y,K;a1:T$0,K;Ag	a2;z	·_consts+1152(SB),(Q,U);E	Q,H,Q;D	Q,Q;A(G)(U),U;z	56(F),(Y,O);A(G)(Q),G;AC	O,U;AJ	a4;E	U<<4,Y,Q;z(Q),(Q,AD);C	Ty0(SB),U;AC	U,Q;v	a3;A	K,44a;A	M,40a;C(AD),K;E	G,M,H;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a0
g(f)
a2:A(G)(L),K;C	·_consts+1168(SB),L;E	H,L,H;D	H,H;A	K,(G)(H);A	J,80(F)
g(f)
a3:C	Q,F;C	U,H;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);AT$0

TEXT ·Fn27124(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$255,K;v	a0;C$255,H;S	a9;a0:T$3,H;AZ	a1;Z	H,a7;X$1,H,G;T$1,G;Af	a3;T$3,H;v	a5;C$1,H;S	a7;a1:T$6,H;AZ	a2;T$5,H;Ag	a3;T$6,H;v	a5;C$2,H;S	a7;a2:T$8,H;AZ	a4;a3:C$255,H;S	a9;a4:T$9,H;v	a5;C$3,H;S	a7;a5:T$12,H;v	a6;C$4,H;S	a7;a6:T$15,H;v	a8;C$5,H;a7:C	32(F),G;E	K,K,K;E	K<<1,K,K;E	H,K,H;C	·_consts+1176(SB),K;E	K,H,H;D	H,H;j(G)(H),H;S	a9;a8:C$255,H;a9:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27130(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),F;E$133,H,H;S	a1;a0:X$109,H,L;D	L,L;A(F)(L),L;As$2,G,$30,M;r$31,L,L;Al	L,M,L;r$255,L,L;D	H,M;X$113,H,Q;D	Q,Q;As$2,K,$30,U;X$1,H,Y;D	Y,Y;E$1336,H,H;X$1,J,J;T$4,L;C$4,O;AF	LS,O,L,L;u	L,(F)(M);A(F)(Q),L;r$31,L,L;Al	L,U,L;r$255,L,L;T$4,L;AF	LS,O,L,L;u	L,(F)(Y);a1:N	J,a0
g(f)

TEXT ·Fn27160(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;C	·_consts+1184(SB),M;E	H,M,M;D	M,M;j(L)(M),M;Z	M,a0;E	G<<2,H,M;C	·_consts+1192(SB),Q;E	M,Q,M;D	M,M;j(L)(M),M;AO$6,M,a0;C$1,F;S	a5;a0:E$4056,K,M;D	M,M;E$4060,K,Q;D	Q,Q;A(L)(M),M;A(L)(Q),Q;Z	Q,a1;E$132,Q,Q;D	Q,Q;j(L)(Q),Q;S	a2;a1:C	l,Q;a2:C	·_consts+1200(SB),U;E	K,U,U;D	U,U;A(L)(U),U;Z	M,a3;E$132,M,M;D	M,M;j(L)(M),L;S	a4;a3:C	l,L;a4:
C	F,m+0(FP)
A	J,l3+20(FP)
E	L,L,L;E	L<<1,L,L;E	U,L,L;E	Q,Q,M;E	M<<1,M,M;E	M,L,L;A	L,68a;C$11870,M;E	L,M,K;A	K,64a;E$8,J,H;C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27039(SB);A 32a,F
C	m+0(FP),J
C	32(J),J
A	l3+20(FP),L
E$32,L,L;D	L,L;j(J)(L),L;Z	L,a5;C	·_consts+1208(SB),H;A	68a,G;E	G,H,H;D	H,H;y(J)(H),H;q$4,H,$28,L;E$4,L,L;A	64a,K;C	l,M;S	a7;a5:
A F,r0+24(FP)
g(f)
a6:E$1,M,M;E$2,K,K;a7:D	K,Q;y(J)(Q),U;u	F,Y;T	Y,M;AU	a8;C$32768,Y;X	U,Y,O;A	O,O;A	L,W;r$31,W,W;ASR	W,O,O;E	U,O,U;S	a9;a8:D	U,Y;A	L,O;r$31,O,O;Al	O,Y,Y;X	Y,U,U;C$32768,Y;a9:AG	U,(J)(Q);N	M,a6;C	·_consts+1208(SB),K;E	G,K,K;D	K,K;y(J)(K),G;T$32,H;AK	LO,H;E	G,H,H;AG	H,(J)(K);S	a5

TEXT ·Fn27163(SB),$160-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
u(F),AP;E$8,H,H;C	J,K;C$4,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27039(SB);A 32a,F
C	m+0(FP),J
C	32(J),L
A	l0+8(FP),H
E$32,H,M;D	M,M;j(L)(M),M;Z	M,a0
A	l3+20(FP),M
E$8,M,Q;D	Q,Q;y(L)(Q),U;q$4,U,$28,Y;E$5,Y,Y;C	M,K;C	l,G;S	aq;a0:r$254,F,M;T$2,M;AA	a1;C	l,M;S	aa;a1:A	F,92a
A	l3+20(FP),L
E$10,L,M;A	M,88a;E$64,L,K;C	J,F;C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	F,124a
C	m+0(FP),F
A	l0+8(FP),H
A	88a,K;C$11,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	F,108a;T$0,F;Z	F,a2;AF	GT,F,l,J;A	J,144a
C	m+0(FP),L
C	32(L),M
A	l3+20(FP),Q
E$88,Q,U;C	l,H;C	l,K;S	ao;a2:
A	l3+20(FP),J
E$82,J,K
C	m+0(FP),F
A	l0+8(FP),H
C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;C$1,H;a3:
A	l4+24(FP),K
AW$31,K,a8;A	F,76a;A	H,140a;A	108a,G;Z	G,a4
A	l3+20(FP),L
E$54,L,M;S	a5;a4:E	F,F,L;E	L<<2,L,L
A	l3+20(FP),Q
E	Q,L,L;E$34,L,M;a5:C	J,F
A	l0+8(FP),H
C	M,K;C$4,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
A	l4+24(FP),J
T$0,J;AZ	a6
C	m+0(FP),L
C	32(L),M;C$1,H;S	a7;a6:A	F,120a;A	108a,J;T$0,J;C$66,J;C$60,L;AF	NE,J,L,J
A	l3+20(FP),L
E	L,J,J;E$10,J,K
C	m+0(FP),F
A	l0+8(FP),H
C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
C	m+0(FP),J
C	32(J),M
A	l4+24(FP),J
C	m+0(FP),L
C	F,H;A	120a,F;a7:E	F,F,Q;A	76a,F;C	J,K;C	L,J;C	H,G;C	M,L;A	140a,H;S	a9;a8:C$6,Q;C$1,G;a9:AN	F<<3,G,M;AN	Q,M,M;E	H,M,M;C	l,Q;X	M,Q,U;A	124a,Y;T$0,Y;AF	NE,U,M,M;A	92a,F
A	l0+8(FP),H
aa:C$253,Q;r	Q,F,Q;T$1,Q;v	ac;A	M,136a
A	l3+20(FP),L
E$148,L,M;A	M,72a;E$202,L,K;C	J,F;C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	F,116a
C	m+0(FP),F
A	l0+8(FP),H
A	72a,K;C$11,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	F,104a;T$0,F;Z	F,ab;AF	GT,F,l,J;A	J,132a
C	m+0(FP),L
C	32(L),M
A	l3+20(FP),Q
E$226,Q,U;C	l,H;C	l,K;S	am;ab:
A	l3+20(FP),J
E$220,J,K
C	m+0(FP),F
A	l0+8(FP),H
C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;C$1,H;S	ae;ac:C	l,F;ad:
A	l2+16(FP),H
D	H,K;y(L)(K),K;E	K,M,K
A	l1+12(FP),G
D	G,J;AG	K,(L)(J);E$2,H,H;D	H,H;y(L)(H),H;E	H,F,F;E$2,G,H;D	H,H;AG	F,(L)(H)
g(f)
ae:
A	l4+24(FP),K
AW$31,K,aj;A	F,148a;A	H,128a;A	104a,G;Z	G,af
A	l3+20(FP),L
E$192,L,M;S	ag;af:E	F,F,L;E	L<<2,L,L
A	l3+20(FP),Q
E	Q,L,L;E$172,L,M;ag:C	J,F
A	l0+8(FP),H
C	M,K;C$4,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
A	l4+24(FP),J
T$0,J;AZ	ah
C	m+0(FP),H
C	32(H),H;C$1,K;S	ai;ah:A	F,112a;A	104a,J;T$0,J;C$66,J;C$60,L;AF	NE,J,L,J
A	l3+20(FP),L
E	L,J,J;E$148,J,K
C	m+0(FP),F
A	l0+8(FP),H
C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F
C	m+0(FP),J
C	32(J),H;C	F,K;A	112a,F;ai:E	F,F,F;C	K,G;C	H,L;A	128a,H;C	F,K;A	148a,F;S	ak;aj:C$6,K;C$1,G;ak:AN	F<<3,G,G;AN	K,G,K;E	H,K,H;C	l,K;X	H,K,K;A	116a,G;T$0,G;AF	NE,K,H,F;A	136a,M;S	ad;al:A	K,64a;A	U,68a;A	H,96a;C	L,F
A	l0+8(FP),H
C	U,K;C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	96a,J;C	J,L;r$31,L,L;AV	L,F,L;A	L,L;A	64a,M
C	m+0(FP),F
C	32(F),Q;AN	L,M,K;E$1,J,H;A	68a,J;E$6,J,U;A	104a,F;A	132a,J
C	m+0(FP),L
C	Q,M
A	l3+20(FP),Q
am:T	J,H;v	al;E$2,F,U;A	U,U;r$31,U,U;C$2,Y;AV	U,Y,U;A	U,U;AN$1,U,H;C	L,J;C	K,F;C	M,L;S	ae;an:A	K,80a;A	U,84a;A	H,100a;C	L,F
A	l0+8(FP),H
C	U,K;C$2,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27158(SB);A 32a,F;A	100a,J;C	J,L;r$31,L,L;AV	L,F,L;A	L,L;A	80a,M
C	m+0(FP),F
C	32(F),Q;AN	L,M,K;E$1,J,H;A	84a,J;E$6,J,U;A	108a,F;A	144a,J
C	m+0(FP),L
C	Q,M
A	l3+20(FP),Q
ao:T	J,H;v	an;E$2,F,U;A	U,U;r$31,U,U;C$2,G;AV	U,G,U;A	U,U;AN$1,U,H;C	L,J;C	K,F;C	M,L;S	a3;ap:E$1,G,G;E$2,M,M;aq:D	M,O;y(L)(O),W;u	F,R;T	R,G;AU	ar;C$32768,R;X	W,R,V;A	V,V;A	Y,c;r$31,c,c;ASR	c,V,V;E	W,V,W;S	as;ar:D	W,R;A	Y,V;r$31,V,V;Al	V,R,R;X	R,W,W;C$32768,R;as:AG	W,(L)(O);T$2,G;v	ap;y(L)(Q),M;T$32,U;AK	LO,U;E	M,U,M;AG	M,(L)(Q);S	a0

TEXT ·Fn27183(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$12,H,M;D	M,M;A(L)(M),M;E$16,H,H;D	H,H;A(L)(H),H;T	M,G;AK	LT,M;C$8,F;S	a1;a0:C	l,M;a1:AO$0,M,a4;T	H,J;AK	LT,M;S	a3;a2:r$255,F,Q;AL	H,K,G,U;E	U,J,U;D	U,U;j(L)(U),U;T	Q,U;AF	HI,Q,U,F;C	l,M;a3:AW$0,M,a2;S	a0;a4:r$255,F,F
A F,r0+24(FP)
g(f)

TEXT ·Fn2719(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;AQ$1,K;AA	a3;Ar	a1;C	·_consts+144(SB),G;E	H,G,G;D	G,G;A(F)(G),G;N	G,a2;T$255,K;Aa	a1;C	·_consts+136(SB),G;E	G,H,G;D	G,G;A(F)(G),G;AQ$1,G;AA	a0;E	G<<2,H,G;C	·_consts+152(SB),J;E	G,J,G;D	G,G;A	l,(F)(G);a0:C	·_consts+136(SB),G;E	H,G,G;D	G,G;A	K,(F)(G);E	K<<2,H,H;C	·_consts+152(SB),K;E	H,K,H;D	H,H;C$127,K;A	K,(F)(H);a1:
g(f)
a2:C	·_consts+136(SB),G;E	G,H,H;D	H,H;A	K,(F)(H)
g(f)
a3:C	·_consts+136(SB),K;E	K,H,H;D	H,H;C$-1,K;A	K,(F)(H)
g(f)

TEXT ·Fn2724(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;C	·_consts+160(SB),L;E	H,L,L;D	L,L;A(J)(L),L;T	L,G;AU	a0;C	l,H;S	a4;a0:C	·_consts+168(SB),L;E	H,L,L;D	L,L;A(J)(L),L;T	L,G;Ag	a1;C	l,H;S	a4;a1:C	·_consts+176(SB),L;E	H,L,L;D	L,L;A(J)(L),L;T	L,K;AU	a2;C	l,H;S	a4;a2:C	·_consts+184(SB),L;E	H,L,L;D	L,L;A(J)(L),L;T	L,K;Ag	a3;C	l,H;S	a4;a3:C	·_consts+144(SB),L;E	H,L,L;D	L,L;A(J)(L),L;N	L,a5;D	H,H;A(J)(H),H;E	G<<2,H,H;D	H,H;A(J)(H),H;E	H,K,H;D	H,H;j(J)(H),H;a4:C	H,F
A F,r0+24(FP)
g(f)
a5:C	·_consts+192(SB),L;E	H,L,H;D	H,H;A(J)(H),H;E	G<<2,H,H;D	H,H;A(J)(H),H;E	K<<2,H,H;D	H,H;A(J)(H),F
A F,r0+24(FP)
g(f)

TEXT ·Fn27366(SB),$128-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	J,112a;A	80(F),J;A	J,76a;X$592,J,L;A	L,80(F);X$588,J,J;A	J,100a;E$1076,H,K;C	J,H;C$588,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l1+12(FP),J
D	J,J;C	112a,L;A(L)(J),H;N	H,a0;A	76a,G;X$328,G,J;D	J,J;A	l,(L)(J);S	a8;a0:A	H,96a;A	76a,G;X$328,G,J
A	l0+8(FP),M
E$2824,M,Q;D	Q,Q;A(L)(Q),Q;D	J,J;C	J,104a;C$51776,U;E	U,Q,Q;A	Q,80a;A(L)(J),K;Z	K,a2;A	K,92a
C	m+0(FP),F
C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;N	F,a1
C	m+0(FP),K
S	a5;a1:A	96a,H;A	92a,K;A	76a,G;C	104a,J
A	l0+8(FP),M
A	80a,Q;a2:Z	K,a3
C	m+0(FP),F
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn26114(SB);A	96a,H;a3:
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,72a;E$1,F,H;A	H,88a
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn26112(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;Z	F,a6;A	72a,J;AQ$1,J;AA	a4;A	F,84a;C	G,112a;C	F,H;A	88a,G;C	K,F;A	96a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	84a,F
C	m+0(FP),K
C	112a,G;a4:C	104a,J;A	F,(G)(J);a5:C	l,F;S	a7;a6:C	K,F;A	80a,H;C$9449089,K;C$50,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
C	m+0(FP),K
C$2,F;a7:Z	F,a8;C	K,G;S	a9;a8:
C	m+0(FP),F
A	l0+8(FP),H
A	100a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,aa;a9:A	76a,H;A	H,80(G)
A F,r0+16(FP)
g(f)
aa:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27392(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;X$592,L,M;A	M,80(F);D	K,M;A(J)(M),M;T$63,M;Af	a0;C$8,H;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,80a;A	L,68a;A	M,76a;X$588,L,J;A	J,72a;E$1076,H,K;C	J,H;C$588,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l0+8(FP),H
E$312,H,J;D	J,J;A	76a,L;C	80a,M;A	L,(M)(J);E$316,H,J;D	J,J;A	L,(M)(J);E$2824,H,J;D	J,J;A(M)(J),J;E$228,J,J;D	J,J;A(M)(J),J;C	·_consts+1216(SB),L;E	J,L,J;D	J,J;C$1,L;A	L,(M)(J);A	68a,J;X$396,J,J;D	J,J;u	l,(M)(J)
C	m+0(FP),F
A	72a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;A	68a,L;C	F,H;C	J,F;a1:A	L,80(F);C	H,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27415(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;Z	K,a0;E$2824,H,H;D	H,H;A(G)(H),H;C	l,F;S	a2;a0:C$8,F
A F,r0+16(FP)
g(f)
a1:E$1,F,F;E$4,K,K;a2:C	·_consts+1224(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T	J,F;AZ	a3;D	K,J;C$31,L;A	L,(G)(J);C	·_consts+1232(SB),M;E	H,M,M;D	M,M;A(G)(M),M;D	M,M;A	F,Q;r$31,Q,Q;Al	Q,M,M;AO$0,M,a1;E	F,H,M;C$24036,Q;E	M,Q,M;D	M,M;j(G)(M),M;A	M,(G)(J);S	a1;a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27466(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
T$41,H;AU	a0;C$10,H;S	a7;a0:T$61,H;AJ	a1;C$9,H;S	a7;a1:T$91,H;AJ	a2;C$8,H;S	a7;a2:T$121,H;AJ	a3;C$7,H;S	a7;a3:T$131,H;AJ	a4;C$6,H;S	a7;a4:T$141,H;AJ	a5;C$5,H;S	a7;a5:T$161,H;AJ	a6;C$4,H;S	a7;a6:T$201,H;C$3,H;C$2,J;AF	LO,H,J,H;a7:T	H,G;AF	GT,H,G,G;T	H,K;AF	GT,K,G,F
A F,r0+24(FP)
g(f)

TEXT ·Fn27475(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;C	K,48a;E$4,H,G;D	G,G;C	G,40a;A(K)(G),F;A	F,36a;C$8,H;Z H,gcasmdivs64;AQ$1,H;AA gcasmdivs64;BB H,F,F;B gcasmdivd64;gcasmdivs64:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd64:
A	l0+8(FP),K
D	K,K;C	48a,G;A(G)(K),J;E	F,J,J;A	36a,L;X	F<<3,L,M;N	M,a0
A	l1+12(FP),F
AV$7,F,F;D	J,H;u	F,(G)(H);S	a1;a0:D	J,H;j(G)(H),J;C$7,Q;X	M,Q,M;A	M,Q;r$31,Q,Q
A	l1+12(FP),U
AV	Q,U,Q;A	Q,Q;r$31,M,M;NEG	M,M;C$-2,U;AI	M,U,M;r	J,M,J;u	J,(G)(H);A(G)(K),H;E	F,H,F;D	F,F;j(G)(F),H;A	H,H;AN	Q,H,H;u	H,(G)(F);a1:E$1,L,F;C	40a,H;A	F,(G)(H)
g(f)

TEXT ·Fn27477(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;C	J,48a;S	a1;a0:A	G,36a;E$4,H,K;D	K,K;C	K,40a;A(J)(K),F;A	F,32a;C$8,H;Z H,gcasmdivs72;AQ$1,H;AA gcasmdivs72;BB H,F,F;B gcasmdivd72;gcasmdivs72:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd72:
A	l0+8(FP),H
D	H,K;C	48a,J;A(J)(K),G;E	F,G,G;D	G,G;j(J)(G),L;AV$3,F,M;A	32a,Q;X	Q,M,M;E$7,M,M
A	l1+12(FP),U
D	U,Y;A	M,O;r$31,O,O;E$1,Q,Q;r$31,M,M;NEG	M,M;C$-2,W;AI	M,W,M;r	L,M,L;u	L,(J)(G);A(J)(K),K;E	F,K,K;D	K,K;j(J)(K),G;A	G,G;A	36a,L;X$1,L,L;A	L,M;r$31,M,M;Al	M,Y,M;r$1,M,M;AV	O,M,M;A	M,M;AN	M,G,G;u	G,(J)(K);C	40a,K;A	Q,(J)(K);C	U,K;C	L,G;a1:T$0,G;AZ	a0
g(f)

TEXT ·Fn27515(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$255,K;v	a0;C$255,H;S	a9;a0:T$3,H;AZ	a1;Z	H,a7;X$1,H,G;T$1,G;Af	a3;T$3,H;v	a5;C$1,H;S	a7;a1:T$6,H;AZ	a2;T$5,H;Ag	a3;T$6,H;v	a5;C$2,H;S	a7;a2:T$8,H;AZ	a4;a3:C$255,H;S	a9;a4:T$9,H;v	a5;C$3,H;S	a7;a5:T$12,H;v	a6;C$4,H;S	a7;a6:T$15,H;v	a8;C$5,H;a7:C	32(F),G;E	K,K,K;E	K<<1,K,K;E	H,K,H;C	·_consts+1240(SB),K;E	K,H,H;D	H,H;j(G)(H),H;S	a9;a8:C$255,H;a9:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn27542(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	J,64a;C$160,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l0+8(FP),J
E$160,J,H
A	l1+12(FP),J
E$160,J,K
C	m+0(FP),F
C$84,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l1+12(FP),J
E$316,J,L;D	L,L
A	l0+8(FP),M
E$316,M,Q;D	Q,Q;E$320,J,U;D	U,U;E$320,M,Y;D	Y,Y;C	64a,O;A(O)(L),G;A	G,(O)(Q);A(O)(U),L;A	L,(O)(Y);Z	G,a0;E$312,M,L;D	L,L;A(O)(L),H;E$312,J,J;D	J,J;A(O)(J),K
C	m+0(FP),F
C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l1+12(FP),J
A	l0+8(FP),M
a0:E$328,M,H;E$328,J,K
C	m+0(FP),F
C$40,G;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB)
A	l1+12(FP),J
E$368,J,J;D	J,J;C	64a,L;A(L)(J),J
A	l0+8(FP),M
E$368,M,M;D	M,M;A	J,(L)(M)
g(f)

TEXT ·Fn27631(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;A	80(F),Q;X$16,Q,U;A	U,80(F);X$1,Q,U;D	U,U;C$-1,Y;u	Y,(M)(U);X$2,Q,Y;D	Y,Y;u	G,(M)(Y);X$2,Q,G;D	G,G;u(M)(G),Y;u(M)(U),O;T$0,O;AZ	a1;E	Y,K,O;E$1160,O,O;D	O,O;j(M)(O),O;Z	O,a0;E	Y<<5,K,Y;S	a6;a0:E	Y<<2,K,O;E$1192,O,Y;S	a6;a1:T$5,Y;AK	LT,W;T$5,O;AK	HS,R;AS	W,R;v	a4;C	l,W;S	a3;a2:E$1,W,W;a3:T$9,W;AA	a4;C	·_consts+1248(SB),R;E	R,W,R;D	R,R;j(M)(R),R;r$255,Y,V;T	V,R;v	a2;C	·_consts+1256(SB),R;E	R,W,R;D	R,R;j(M)(R),R;r$255,O,V;T	V,R;v	a2;E$20,W,Y;S	a5;a4:E	O<<2,Y,O;X$13,O,Y;a5:u	Y,O;E	O<<5,K,Y;a6:X$8,Q,O;D	O,O;D	J,W;D	Y,Y;A(M)(Y),Y;X$8,Q,R;D	R,R;A	Y,(M)(R);A(M)(O),Y;A	Y,(M)(W);N	H,a9;y(M)(W),Y;C	Y,O;AO$0,O,a7;AG	Y,Y;T$0,Y;C$1,O;C$-1,R;AF	LE,O,R,V;E	V,Y,Y;AG	Y,(M)(W);S	a8;a7:C$1,O;C$-1,R;a8:E$2,J,J;D	J,J;y(M)(J),Y;C	Y,W;AO$0,W,a9;AG	Y,Y;T$0,Y;AF	LE,O,R,W;E	W,Y,Y;AG	Y,(M)(J);a9:u(M)(G),G;u(M)(U),J;T$0,J;Ag	aa;T$5,G;AK	LT,U;T$5,J;AK	HS,Y;AS	U,Y;v	ag;C	l,U;S	aj;aa:E	G,K,J;E$1160,J,J;D	J,J;j(M)(J),J;T$1,J;Ag	ab;E	G<<5,K,K;E$8,K,K;S	ac;ab:E	G<<2,K,G;E$1192,G,K;ac:X$12,Q,G;D	G,G;D	L,J;D	K,K;A(M)(K),K;X$12,Q,U;D	U,U;A	K,(M)(U);A(M)(G),K;A	K,(M)(J);N	H,af;y(M)(J),H;C	H,K;AO$0,K,ad;AG	H,H;T$0,H;C$1,K;C$-1,G;AF	LE,K,G,U;E	U,H,H;AG	H,(M)(J);S	ae;ad:C$1,K;C$-1,G;ae:E$2,L,H;D	H,H;y(M)(H),J;C	J,L;AO$0,L,af;AG	J,J;T$0,J;AF	LE,K,G,K;E	K,J,K;AG	K,(M)(H);af:A	Q,80(F)
g(f)
ag:E	J<<2,G,G;X$13,G,G;ah:u	G,G;E	G<<5,K,G;E$8,G,K;S	ac;ai:E$1,U,U;aj:T$9,U;AA	ag;C	·_consts+1248(SB),Y;E	Y,U,Y;D	Y,Y;j(M)(Y),Y;r$255,G,O;T	O,Y;v	ai;C	·_consts+1256(SB),Y;E	Y,U,Y;D	Y,Y;j(M)(Y),Y;r$255,J,O;T	O,Y;v	ai;E$20,U,G;S	ah

TEXT ·Fn27636(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$49408,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$33024,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$128,c,H;E$256,R,R;E$1,V,V;a1:T$129,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$256,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$128,O,O;E$1,K,K;a6:T$128,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$256,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$128,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27634(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>14,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27642(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$24832,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$16640,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$128,c,H;E$256,R,R;E$1,V,V;a1:T$65,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$256,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$128,O,O;E$1,K,K;a6:T$64,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$256,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$128,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27634(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27645(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$24704,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$16512,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$64,c,H;E$128,R,R;E$1,V,V;a1:T$129,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$128,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$64,O,O;E$1,K,K;a6:T$128,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$128,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$64,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27634(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27648(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$12416,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$8320,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$64,c,H;E$128,R,R;E$1,V,V;a1:T$65,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$128,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$64,O,O;E$1,K,K;a6:T$64,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$128,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$64,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27634(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>12,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27718(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27713(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>14,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27719(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27715(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>14,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27720(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27717(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>14,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27728(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27713(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27729(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27715(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27730(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27717(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27737(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27713(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27738(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27715(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27739(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27717(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27746(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27713(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>12,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27747(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27715(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>12,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27748(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27717(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>12,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27755(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27713(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>11,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27756(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27715(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>11,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn27757(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn27717(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>11,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28042(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$12416,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$8320,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$64,c,H;E$128,R,R;E$1,V,V;a1:T$65,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$128,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$64,O,O;E$1,K,K;a6:T$64,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$128,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$64,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28017(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>12,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28044(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$24704,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$16512,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$64,c,H;E$128,R,R;E$1,V,V;a1:T$129,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$128,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$64,O,O;E$1,K,K;a6:T$128,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$128,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$64,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28017(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28046(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$24832,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$16640,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$128,c,H;E$256,R,R;E$1,V,V;a1:T$65,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$256,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$128,O,O;E$1,K,K;a6:T$64,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$256,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$128,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28017(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28048(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$49408,O;X	O,Y,O;C	32(F),W;A	O,80(F);C$33024,R;X	R,Y,R;C	R,U;C	l,V;S	a1;a0:E	H,K,c;X$128,c,H;E$256,R,R;E$1,V,V;a1:T$129,V;AA	a4;C	l,c;S	a3;a2:z	·_consts+1264(SB),(k,n);E	G<<1,k,k;D	k,k;j(W)(k),k;D	H,t;j(W)(t),t;E	G<<1,n,n;D	n,n;j(W)(n),n;AM	k,t,k;E	c,R,t;D	t,t;E$1,H,H;D	H,w;j(W)(w),w;AL	w,k,n,k;E$64,k,k;q$7,k,$25,k;AG	k,(W)(t);E$2,c,c;a3:T$256,c;v	a2;S	a0;a4:C	O,H;C	l,K;S	a6;a5:E$128,O,O;E$1,K,K;a6:T$128,K;AA	a9;C	l,G;S	a8;a7:D	U,R;y(W)(R),R;z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E$256,U,k;D	k,k;y(W)(k),k;E	J<<1,c,c;D	c,c;j(W)(c),c;AM	V,R,R;AL	c,R,k,R;E$64,R,R;q$7,R,$25,R;E	G,O,V;D	V,V;u	R,(W)(V);E$2,U,U;E$1,G,G;a8:T$128,G;v	a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28017(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>14,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28134(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28062(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>11,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28135(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28065(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>11,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28136(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$8320,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$4224,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$33,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$32,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$32,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28067(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>11,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28140(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28062(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>12,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28141(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28065(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>12,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28142(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$16512,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$8320,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28067(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>12,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28146(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28062(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28147(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28065(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28148(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$32896,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16512,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$128,c,R;E$128,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$64,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$128,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$64,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$128,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$64,K;C	L,G;C	M,J;C	K,L;C$128,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28067(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28152(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28062(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>13,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28153(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28065(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28154(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$33024,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$16640,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$65,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$64,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C$64,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28067(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>13,O,O;AO$63,O,aa;C	l,O;aa:A	96a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28158(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,96a;A	80(F),Y;A	Y,100a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28062(SB)
C	m+0(FP),Y
C	32(Y),O;A	100a,W;X$4,W,W;D	W,W;A(O)(W),W
A	l6+32(FP),R
D	R,R;A(O)(R),O;A	96a,R;A	R,80(Y);Ah	W,W,Y;X	Y>>14,O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28159(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28065(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>14,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28160(SB),$112-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A	80(F),Y;C$65792,O;X	O,Y,O;C	32(F),W;A	O,80(F);E	H,H,R;C$33024,V;X	V,Y,V;C	V,H;C	l,U;S	a1;a0:E	K<<1,R,k;E	c,k,c;X$256,c,R;E$256,V,V;E$1,U,U;a1:T$129,U;AA	a4;C	l,c;C$128,k;S	a3;a2:z	·_consts+1264(SB),(n,t);E	G<<1,n,n;D	n,n;j(W)(n),n;E	c,R,w;D	w,AE;y(W)(AE),AE;E	G<<1,t,t;D	t,t;j(W)(t),t;E$2,w,w;D	w,w;y(W)(w),w;AM	n,AE,n;AL	w,n,t,n;E$64,n,n;q$7,n,$25,n;E	V,c,t;D	t,t;AG	n,(W)(t);E$2,c,c;X$1,k,k;a3:N	k,a2;S	a0;a4:C	O,K;C	l,G;S	a6;a5:E	U,H,H;E$256,O,O;E$1,G,G;a6:T$128,G;AA	a9;C	l,U;C$128,R;S	a8;a7:z	·_consts+1264(SB),(V,c);E	J<<1,V,V;D	V,V;j(W)(V),V;E	U,H,k;D	k,n;y(W)(n),n;E	J<<1,c,c;D	c,c;j(W)(c),c;E$256,k,k;D	k,k;y(W)(k),k;AM	V,n,V;AL	k,V,c,V;E$64,V,V;q$7,V,$25,V;E	O,U,c;D	c,c;AG	V,(W)(c);E$2,U,U;X$1,R,R;a8:N	R,a7;S	a5;a9:
C	F,m+0(FP)
A	Q,l6+32(FP)
A	Y,100a;A	80(F),Y;A	Y,96a;X$16,Y,O;A	O,80(F);q$1,K,$31,H;X$4,Y,U;C$128,K;C	L,G;C	M,J;C	K,L;C	K,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn28067(SB)
C	m+0(FP),Y
C	32(Y),O;A	96a,W;X$4,W,R;D	R,R;A(O)(R),R
A	l6+32(FP),V
D	V,V;D(O)(V),O;A	W,80(Y);Ah	R,R,W;X	W>>14,O,O;AO$63,O,aa;C	l,O;aa:A	100a,H;A	H,80(Y);C	O,F
A F,r0+40(FP)
g(f)

TEXT ·Fn28563(SB),$96-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;E$12,H,L;D	L,L;A(J)(L),M;AV$3,M,G;Z	G,a0
A	H,l0+8(FP)
C	J,80a;C	L,72a;A	M,68a;E$8,H,L;D	L,L;A(J)(L),H;C	l,K;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
A	l0+8(FP),H
C	80a,J;C	72a,L;A	68a,M;a0:D	H,F;A(J)(F),F;X$1,M,K;A(J)(L),G;E$1,G,G;AM	G,K,G;E	G<<3,F,F;D	F,F;AB(J)(F),F0;AB	F0,F;r$9223372036854775807,F,F;AB	F,F1;AB	·gcf64_3eb0c6f7a0b5ed8d(SB),F2;Ac	F1,F2;BPL	a1;E$8,H,F;D	F,F;A(J)(F),F;E$4,H,H;D	H,H;A(J)(H),H;E	K<<3,H,H;D	H,H;AB(J)(H),F1;E	K<<3,F,F;D	F,F;Az	F0,F1,F0;AB	F0,(J)(F);a1:
g(f)

TEXT ·Fn2910(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	K,a0;C	32(F),F;C	l,K;S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,H;C$9072615,K;C$4,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;N	F,a1
A	l0+8(FP),H
C	L,F;C	l,K;S	a4;a1:E$8,F,M;D	M,M;j(L)(M),M;T$10,M;v	a2;D	F,Q;A(L)(Q),Q;E$16,Q,U;D	U,U;j(L)(U),M;E$8,Q,F;a2:r$255,M,M;T$4,M;v	a3;D	F,H;A(L)(H),H;C	L,F;C	H,K
A	l0+8(FP),H
S	a4;a3:C	J,F;C	l,H;C$8192,K;C$9435162,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	32(L),F
A	l0+8(FP),H
C	l,K;a4:E$4,H,G;D	G,G;C	l,(F)(G);D	H,H;A	K,(F)(H)
g(f)
a5:
g(f)

TEXT ·Fn29151(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E	H,G,L;z	·_consts+1280(SB),(M,Q);E	L,M,M;D	M,M;u(J)(M),M;E	G<<2,H,U;E	U,Q,Q;D	Q,Q;A(J)(Q),Q;T	Q,M;Ar	a0;C	l,H;S	a2;a0:C	·_consts+1296(SB),Q;E	L,Q,Q;D	Q,Q;j(J)(Q),Q;N	Q,a1;AV$6,G,U;X	G<<3,U,G;E	H,G,H;E	M<<3,H,H;C	·_consts+1304(SB),G;E	H,G,H;D	H,H;u(J)(H),H;D	K,K;A	H,(J)(K);C	·_consts+1280(SB),H;E	L,H,H;D	H,H;j(J)(H),K;E$1,K,K;u	K,(J)(H);a1:T$0,Q;AK	EQ,H;a2:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn29219(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;C	l,J;C	l,L;S	a1;a0:E	K<<1,H,H;E$2,L,L;E$1,J,J;a1:T$2,J;AA	a4;C	l,M;S	a3;a2:E	H,M,Q;D	Q,Q;y(F)(Q),Q;E	L<<1,G,U;E	U,M,U;D	U,U;AG	Q,(F)(U);E$2,M,M;a3:T$4,M;v	a2;S	a0;a4:
g(f)

TEXT ·Fn29307(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
C	32(F),U;A	80(F),Y;X$16,Y,O;A	O,80(F);D	M,M;A(U)(M),O;T	O,H;AJ	a5;E	J<<3,G,W;D	W,R;y(U)(R),R;D	K,V;y(U)(V),V;E	R,V,R;X$4,Y,V;D	V,V;AG	R,(U)(V);E$2,W,W;D	W,W;y(U)(W),W;E$2,K,R;D	R,R;y(U)(R),R;E	W,R,W;X$2,Y,R;D	R,R;AG	W,(U)(R);X$4,Y,W;A	80(F),V;X$16,V,c;A	c,80(F);E$28,L,c;D	c,c;E$12,L,k;D	k,k;E$8,L,n;D	n,n;j(U)(n),n;D	W,W;y(U)(W),W;E$4,L,t;D	t,t;y(U)(t),t;X	t,W,W;AV$3,W,t;X$4,V,w;D	w,w;E$6,L,AE;D	AE,AE;X$2,V,AR;D	AR,AR;A(U)(c),c;A(U)(k),K;AG	t,(U)(w);y(U)(R),R;y(U)(AE),k;X	k,R,R;AV$3,R,k;AG	k,(U)(AR);T$1,n;AZ	a1;Z	n,a0;At$3,R,$13,K;A	K,G;s	G->31,K,K;X	G->31,K,K;At$3,W,$13,G;A	G,L;s	L->31,G,G;X	L->31,G,G;E	G,K,K;AV$2,K,K;S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l3+20(FP)
A	Q,l6+32(FP)
A	Y,76a;C	M,80a;A	O,64a;A	V,72a;A	c,68a;X$4,V,H;E$16,L,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn29264(SB);A 32a,F;A	68a,J;AM	J,F,J;E$256,J,J
C	m+0(FP),L
C	32(L),U;q$9,J,$23,K;C	L,F
A	l0+8(FP),H
A	l3+20(FP),J
C	80a,M
A	l6+32(FP),Q
A	76a,Y;A	64a,O;A	72a,V;S	a4;a1:T$2,n;v	a2;At$3,R,$13,G;A	G,L;s	L->31,G,G;X	L->31,G,G;At$3,W,$13,L;A	L,W;s	W->31,L,L;X	W->31,L,L;E	L,G,G;AV$4,G,L;X	G,L,G;q$3,G,$29,K;S	a4;a2:T$3,n;v	a3;At$3,R,$13,G;A	G,L;s	L->31,G,G;X	L->31,G,G;At$3,W,$13,L;A	L,W;s	W->31,L,L;X	W->31,L,L;E	L,G,K;S	a4;a3:C	l,K;a4:A	V,80(F);E	H,K,H;T	H,O;Af	a5;A	H,(U)(M);D	Q,H;A	J,(U)(H);a5:A	Y,80(F)
g(f)

TEXT ·Fn29409(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$255,K;v	a0;C$255,H;S	a9;a0:T$3,H;AZ	a1;Z	H,a7;X$1,H,G;T$1,G;Af	a3;T$3,H;v	a5;C$1,H;S	a7;a1:T$6,H;AZ	a2;T$5,H;Ag	a3;T$6,H;v	a5;C$2,H;S	a7;a2:T$8,H;AZ	a4;a3:C$255,H;S	a9;a4:T$9,H;v	a5;C$3,H;S	a7;a5:T$12,H;v	a6;C$4,H;S	a7;a6:T$15,H;v	a8;C$5,H;a7:C	32(F),G;E	K,K,K;E	K<<1,K,K;E	H,K,H;C	·_consts+1312(SB),K;E	K,H,H;D	H,H;j(G)(H),H;S	a9;a8:C$255,H;a9:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn29428(SB),$64-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
N	K,a0;C	l,K;S	a3;a0:AC$0,G;AZ	a1;C	l,K;S	a3;a1:T$0,H;Ag	a4;C$100,J;AL	H,K,J,J;T$1024,K;Ar	a2;q$10,K,$22,L;UDIVW	L,J,J;UDIVW	L,K,K;a2:A	K,K;Ah	K,G,F;A	J,H;CBZ H,gcasmdivs116;Aw$1,H;AA gcasmdivs116;SDIV H,F,F;B gcasmdivd116;gcasmdivs116:STP(F,H),8a;P Hp318(SB);C 24a,F;gcasmdivd116:T$0,F;AF	GT,F,l,K;a3:C	K,F
A F,r0+24(FP)
g(f)
a4:C$2147483647,H;AC	H,G;C$2147483647,H;AF	HS,H,G,F
A F,r0+24(FP)
g(f)

TEXT ·Fn29441(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;AB	l,F0;C	l,F;AB	l,F1;S	a1;a0:E$32,H,L;D	L,L;AB(J)(L),F2;E$16,H,L;D	L,L;AB(J)(L),F3;Am	F0,F2,F0;Am	F1,F3,F1;E$240,H,H;E$1,F,F;a1:T	H,K;Af	a2;T	F,G;AZ	a0;a2:Ac$(0.0),F0;BPL	a3;AB	·gcf64_beb0c6f7a0b5ed8d(SB),F2;S	a4;a3:AB	·gcf64_3eb0c6f7a0b5ed8d(SB),F2;a4:Am	F0,F2,F0;Az	F0,F1,F0;Ac	F0,F0;AA	a5;C	l,H;S	a8;a5:AB	·gcf64_c1e0000000000000(SB),F1;Ac	F1,F0;Aa	a6;C$-2147483648,H;S	a8;a6:AB	·gcf64_41e0000000000000(SB),F1;Ac	F0,F1;Aa	a7;C$2147483647,H;S	a8;a7:FCVTZSDW	F0,H;a8:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn29488(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
AB l2+16(FP),F0
AB$(0.125),F1;An	F0,F1,F1;Ac	F1,F1;AA	a0;C	l,G;S	a3;a0:AB	·gcf64_c1e0000000000000(SB),F2;Ac	F2,F1;Aa	a1;C$-2147483648,G;S	a3;a1:AB	·gcf64_41e0000000000000(SB),F3;Ac	F1,F3;Aa	a2;C$2147483647,G;S	a3;a2:FCVTZSDW	F1,G;a3:SCVTFWD	H,F1;SCVTFWD	K,F2;An	F2,F1,F1;An	F1,F0,F0;T$4,G;C$4,H;AF	LE,H,G,H;T$32,H;C$32,K;AF	GE,K,H,H;AB	·gcf64_41a3c68000000000(SB),F1;Ac	F1,F0;Af	a8;AB$(4.0),F2;An	F0,F2,F0;Az	F1,F0,F0;AB$(0.5),F1;Am	F1,F0,F0;Ac	F0,F0;AA	a4;C	l,K;S	a7;a4:AB	·gcf64_c1e0000000000000(SB),F1;Ac	F1,F0;Aa	a5;C$-2147483648,K;S	a7;a5:AB	·gcf64_41e0000000000000(SB),F1;Ac	F0,F1;Aa	a6;C$2147483647,K;S	a7;a6:FCVTZSDW	F0,K;a7:T	H,K;AF	LT,H,K,H;a8:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn29534(SB),$16-32
I
C m+0(FP),F
A l0+8(FP),H
AB l1+16(FP),F0
C	32(F),F;E$8,H,K;D	K,K;AB(F)(K),F1;E$16,H,K;D	K,K;AB(F)(K),F2;E$24,H,K;D	K,K;AB(F)(K),F3;D	H,H;AB(F)(H),F4;AB$(0.5),F5;An	F0,F5,F5;BA	F2,F1,F6;AB$(3.0),F7;An	F6,F7,F6;Am	F3,F6,F6;BA	F4,F6,F6;An	F6,F0,F6;AB$(4.0),F7;An	F2,F7,F7;Am	F4,F4,F8;AB$(-5.0),F9;An	F1,F9,F9;Am	F8,F9,F8;Am	F8,F7,F7;BA	F3,F7,F3;Am	F3,F6,F3;An	F3,F0,F3;BA	F4,F2,F2;Am	F2,F3,F2;An	F2,F5,F2;Am	F1,F2,F0
AB F0,r0+24(FP)
g(f)

TEXT ·Fn29540(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$4,G;v	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l3+20(FP)
C	32(F),L;E$4048,K,M;D	M,M;C	M,96a;A(L)(M),Q;D	Q,Q;A(L)(Q),Q;A	Q,68a;C	l,G;C	l,U;S	a3;a0:C	l,F;a1:
A F,r0+24(FP)
g(f)
a2:E	Q,W,W;D	W,W;j(L)(W),W;AV$2,O,O;E	O<<1,O,O;E	H,O,O;E	W<<2,O,O;C$31608,W;E	W,O,O;D	O,O;A(L)(O),O;E	U,O,U;E$1,G,G;a3:T$2,G;AA	ag;T$0,G;C$1,Y;AF	NE,J,Y,O;Z	O,af;A	G,92a;A	U,88a;A(L)(M),O;D	O,W;A(L)(W),W;E$17,W,R;D	R,R;E$16,W,W;D	W,W;u(L)(W),W;E$4053,K,V;D	V,V;j(L)(V),V;u(L)(R),R;T$1,V;AA	a4;C$3,V;S	a5;a4:A	O,80a;u	R,67a;A	W,76a;X$4,O,J;D	J,J;A(L)(J),H;C	G,K;C	W,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27145(SB);A 32a,F
C	m+0(FP),J
C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),K
A	92a,G
A	l3+20(FP),J
C	96a,M;A	68a,Q;A	88a,U;C$1,Y;A	80a,O;A	76a,W;u	67a,R;C	F,V
C	m+0(FP),F
a5:T$0,R;Ag	a6;C$4,R;S	a7;a6:C	l,R;a7:E$4052,K,c;D	c,c;j(L)(c),c;T$1,c;AA	a8;C$3,O;S	a9;a8:A	V,84a;A	R,72a;E$8,K,J;D	J,J;A(L)(J),J;X	J<<2,O,J;D	J,J;A(L)(J),H;C	G,K;C	W,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn27145(SB);A 32a,F
C	m+0(FP),J
C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),K
A	92a,G
A	l3+20(FP),J
C	96a,M;A	68a,Q;A	88a,U;C$1,Y;A	72a,R;A	84a,V;C	F,O
C	m+0(FP),F
a9:As$3,G,$1,W;AN	W,R,W;T	V,O;AA	ab;T$3,V;v	aa;E	W,O,O;S	ad;aa:T$3,O;v	ac;ab:E	W,V,O;S	ad;ac:AN$3,W,O;ad:Z	G,ae;C$22,W;S	a2;ae:C$20,W;S	a2;af:C	U,F;S	a1;ag:C	U,F;S	a1

TEXT ·Fn29607(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	K,L;u(J)(L),L;E$1,K,K;D	K,K;u(J)(K),K;T$0,K;Ag	a0;T$5,L;AK	LT,M;T$5,K;AK	HS,Q;AS	Q,M;v	a5;C	l,F;S	a7;a0:T$18,G;AA	a1;X$19,G,K;T$1,K;Af	a3;T$21,G;v	a2;a1:C$1,K;S	a4;a2:T$14,G;v	a3;C$1,K;S	a4;a3:T$22,G;AK	EQ,K;a4:C	·_consts+1344(SB),M;C$247,Q;r	Q,G,G;u	L,L;E	L,H,H;E	H,M,H;D	H,H;j(J)(H),H;X	K,H,J;T$3,J;C$3,L;AF	GE,L,J,J;T$1,H;C$1,L;AF	LS,L,J,M;T$16,G;AF	NE,L,M,G;T$2,H;AF	HI,J,G,H;T$0,K;AF	NE,H,G,F
A F,r0+24(FP)
g(f)
a5:E	K<<2,L,K;X$13,K,L;S	a0;a6:E$1,F,F;a7:T$9,F;AA	a5;C	·_consts+1336(SB),M;E	F,M,M;D	M,M;j(J)(M),M;r$255,L,Q;T	Q,M;v	a6;C	·_consts+1352(SB),M;E	F,M,M;D	M,M;j(J)(M),M;r$255,K,Q;T	Q,M;v	a6;E$20,F,L;S	a0

TEXT ·Fn29641(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+1360(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T$1,J;v	a1;C	·_consts+1368(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T$11,J;Ar	a1;C	·_consts+1376(SB),J;E	H,J,J;D	J,J;A(G)(J),J;Z	J,a1;C	·_consts+1384(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T$2,J;Ag	a0;C$1,H;S	a4;a0:C	·_consts+1392(SB),J;E	H,J,J;D	J,J;A(G)(J),J;Z	J,a1;C	·_consts+1400(SB),J;E	H,J,J;D	J,J;C(G)(J),J;AC$1199,J;Af	a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	·_consts+1408(SB),J;E	H,J,J;D	J,J;A(G)(J),J;T$4,J;Ag	a3;C	l,H;S	a4;a3:C	·_consts+1416(SB),J;E	H,J,H;D	H,H;A(G)(H),H;T$4000,K;AK	LO,K;T$98,H;AK	GT,H;r	H,K,H;a4:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn29808(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;C	·_consts+1424(SB),M;E	H,M,M;D	M,M;A(L)(M),M;T	M,G;AU	a0;C	·_consts+1432(SB),M;E	H,M,M;D	M,M;A(L)(M),M;T	M,K;AU	a0
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C	L,64a;z	·_consts+1440(SB),(G,J);E	H,G,G;D	G,G;A(L)(G),G;A	G,56a;E	H,J,G;D	G,G;A(L)(G),G;A	G,52a;z	·_consts+1456(SB),(G,J);E	H,G,G;D	G,G;A(L)(G),G;A	G,48a;E	H,J,G;D	G,G;A(L)(G),G;A	G,44a;z	·_consts+1472(SB),(G,J);E	H,G,G;D	G,G;j(L)(G),G;E	G,J,G;D	G,G;j(L)(G),H;A	H,60a;C	K,F;Z H,gcasmdivs232;AQ$1,H;AA gcasmdivs232;BB H,F,F;B gcasmdivd232;gcasmdivs232:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd232:A	F,40a
A	l2+16(FP),F
A	60a,H;Z H,gcasmdivs248;AQ$1,H;AA gcasmdivs248;BB H,F,F;B gcasmdivd248;gcasmdivs248:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd248:A	40a,K;A	44a,G;AM	G,K,K;AV$5,K,K;E	K<<2,K,K;A	48a,G;E	G,K,K;AV$5,F,G;E	G<<2,G,G;E	G,K,K;A	52a,G
A	l1+12(FP),J
AM	J,G,G;A	56a,J;E	G<<2,J,G
A	l2+16(FP),J
E	J<<2,G,G;D	G,G;C	64a,J;A	K,(J)(G);D	K,K
A	l3+20(FP),G
u	G,(J)(K);a0:
g(f)

TEXT ·Fn29857(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;S	a2;a0:
g(f)
a1:X$1,G,G;E$1,H,H;E$1,K,K;a2:D	K,L;j(F)(L),L;T$255,L;v	a3;C$-16777216,M;S	a7;a3:N	L,a4;D	H,L;u	l,(F)(L);C$-16777216,M;S	a7;a4:Z	J,a5;C$-16777216,M;UDIVW	L,M,L;S	a6;a5:C$65793,M;AM	L,M,L;C$-16777216,M;a6:D	H,Q;j(F)(Q),U;AM	U,L,L;E$8388608,L,L;q$24,L,$8,L;u	L,(F)(Q);a7:T$1,G;v	a1;S	a0

TEXT ·Fn29960(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;X$4,K,K;S	a2;a0:
g(f)
a1:X$1,G,G;E$4,H,H;E$4,K,K;E$4,J,J;a2:D	H,L;A(F)(L),L;D	K,M;A(F)(M),M;D	J,Q;C$-16711936,U;r	U,L,Y;r	U,M,O;E	O,Y,Y;r	U,Y,U;C$16711935,Y;r	Y,L,L;r	Y,M,M;E	M,L,L;r	Y,L,L;AN	L,U,L;A	L,(F)(Q);T$1,G;v	a1;S	a0

TEXT ·Fn29961(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;E$4,K,K;S	a2;a0:
g(f)
a1:X$1,G,G;E$4,H,H;E$4,K,K;E$4,J,J;a2:D	H,L;A(F)(L),L;D	K,M;A(F)(M),M;D	J,Q;C$-16711936,U;r	U,L,Y;r	U,M,O;E	Y,O,Y;r	U,Y,U;C$16711935,Y;r	Y,L,L;r	Y,M,M;E	L,M,L;r	Y,L,L;AN	L,U,L;A	L,(F)(Q);T$1,G;v	a1;S	a0

TEXT ·Fn29962(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;S	a2;a0:
g(f)
a1:X$1,G,G;E$4,H,H;E$4,K,K;E$4,J,J;a2:D	H,L;A(F)(L),L;D	K,M;A(F)(M),M;D	J,Q;C$-16711936,U;r	U,L,Y;r	U,M,O;E	O,Y,Y;r	U,Y,U;C$16711935,Y;r	Y,L,L;r	Y,M,M;E	M,L,L;r	Y,L,L;AN	L,U,L;A	L,(F)(Q);T$1,G;v	a1;S	a0

TEXT ·Fn30094(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;X$4,H,H;S	a2;a0:
g(f)
a1:X$1,G,G;E$4,K,K;E$4,J,J;a2:E$4,H,H;D	H,L;A(F)(L),L;E$4,K,M;D	M,M;A(F)(M),M;D	J,Q;AN$16711680,L,U;C$-16711936,Y;r	Y,M,O;X	O,U,U;r	Y,U,U;AN$65280,L,L;C$16711935,Y;r	Y,M,M;X	M,L,L;r	Y,L,L;AN	U,L,L;A	L,(F)(Q);T$1,G;v	a1;S	a0

TEXT ·Fn30095(SB),$16-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$0,G;Ag	a0;C	32(F),F;X$4,H,H;S	a2;a0:
g(f)
a1:X$1,G,G;E$4,K,K;E$4,J,J;a2:E$4,H,H;D	H,L;A(F)(L),L;D	K,M;A(F)(M),M;D	J,Q;AN$16711680,L,U;C$-16711936,Y;r	Y,M,O;X	O,U,U;r	Y,U,U;AN$65280,L,L;C$16711935,Y;r	Y,M,M;X	M,L,L;r	Y,L,L;AN	U,L,L;A	L,(F)(Q);T$1,G;v	a1;S	a0

TEXT ·Fn30100(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,32a;C	K,F;Z H,gcasmdivs44;AQ$1,H;AA gcasmdivs44;BB H,F,F;B gcasmdivd44;gcasmdivs44:d(F,H),8a;P Hp64(SB);A 16a,F;gcasmdivd44:
A	l1+12(FP),K
A	l0+8(FP),G
MSUBW	F,K,G,J;T$7,F;AZ	a0;T$8,J;Ag	a3;a0:T$6,F;AZ	a1;X$8,G,H;T	H,J;AZ	a2;a1:E$120,K,F
A F,r0+16(FP)
g(f)
a2:X	J,G,H;E	F<<4,H,H;C	·_consts+1496(SB),K;E	H,K,H;D	H,H;C	32a,K;j(K)(H),H;E$1,H,F
A F,r0+16(FP)
g(f)
a3:AV$4,F,H;AN$8,H,H;X	J,H,H;C	·_consts+1488(SB),K;E	H,K,H;D	H,H;C	32a,K;j(K)(H),H;E$1,H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn30150(SB),$16-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;E$16,H,K;D	K,K;A(F)(K),G;E$20,H,J;D	J,J;A(F)(J),J;T	G,J;Aa	a1;E$28,H,K;D	K,K;A(F)(K),G;N	G,a0;C$1,G;A	G,(F)(K);D	H,K;C(F)(K),G;AV$8,G,G;C	G,(F)(K);E$12,H,H;D	H,H;A(F)(H),K;E$8,K,K;A	K,(F)(H)
g(f)
a0:E$12,H,H;D	H,H;A	l,(F)(H)
g(f)
a1:E$1,G,J;A	J,(F)(K);E$12,H,K;D	K,K;A(F)(K),J;E$8,J,J;A	J,(F)(K);D	G,K;j(F)(K),K;D	H,H;C(F)(H),G;AN	G<<8,K,K;C	K,(F)(H)
g(f)

TEXT ·Fn30177(SB),$96-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;Ar	a0;C	32(F),M;X$32,L,L;A	L,80(F);E$8,H,L;D	L,L;A(M)(L),L;AW$31,L,a2
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
S	a4;a0:P Hp16(SB);a1:AT$0;S	a1;a2:E$4,H,H;D	H,H;A(M)(H),H;E	G,H,H;D	H,H;u	J,(M)(H);A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a3:C	L,H;C	Q,L;a4:A	80(F),Q;A	96(F),U;X	U,Q,U;E	L<<4,K,L;T$65536,U;Ar	a9;X$32,Q,Q;A	Q,80(F);E$8,L,Q;D	Q,Q;E$1,J,U;A(M)(Q),Q;AO$31,Q,a5;C	U,J;S	a8;a5:A	U,80a;A	H,84a;S	a7;a6:
A	l2+16(FP),G
A	72a,U;C	M,L;a7:A	L,76a;E$1,U,J;A	J,72a;E	Q<<4,K,H;C F,8a;d(H,K),16a;d(G,J),24a;P ·Fn30177(SB)
C	m+0(FP),F
C	32(F),L;A	76a,M;E$12,M,M;D	M,M;A(L)(M),M
A	l1+12(FP),K
E	M<<4,K,M;E$8,M,Q;D	Q,Q;A(L)(Q),Q;AO$31,Q,a6;A	84a,H
A	l2+16(FP),G
A	80a,J;A	72a,U;C	M,Q;C	L,M;C	Q,L;a8:E$4,L,L;D	L,L;A(M)(L),L;E	G,L,L;D	L,L;u	U,(M)(L);A	80(F),L;E$32,L,L;A	L,80(F);E$12,H,L;D	L,L;A(M)(L),L;E	L<<4,K,L;E$8,L,Q;D	Q,Q;A(M)(Q),Q;AO$31,Q,a3;S	ab;a9:P Hp16(SB);aa:AT$0;S	aa;ab:C	L,H;S	a2

TEXT ·Fn3028(SB),$96-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;X$20,H,L;D	L,L;X$24,H,M;A(J)(L),Q;Z	Q,a1;A	M,68a;C	L,72a;D	M,K;A(J)(K),K;E$48,K,K;D	K,K;A(J)(K),K;Z	K,a0;X$1,Q,K;D	K,K;j(J)(K),K;X	K,Q,Q;a0:C	Q,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),J;C	72a,L;A	l,(J)(L)
A	l0+8(FP),H
A	68a,M;a1:X$8,H,L;D	L,L;A(J)(L),Q;Z	Q,a3;C	L,72a;D	M,M;A(J)(M),M;E$36,M,M;D	M,M;A(J)(M),G;Z	G,a2;C	J,80a;C	Q,H;C	l,K;C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
C	m+0(FP),F
C	80a,J;C	72a,L;a2:A(J)(L),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K;C	72a,G;A	l,(K)(G)
A	l0+8(FP),H
a3:C F,8a;A H,16a;P ·gcasmFwdFn13600(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn30330(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$176,H,G;D	G,G;A(J)(G),G;N	G,a3;E$336,H,G;D	G,G;A(J)(G),G;Z	K,a2;D	H,L;A(J)(L),L;E$20,L,M;D	M,M;C$4,Q;A	Q,(J)(M);D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a4
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,36a;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),J;C	K,F
A	l1+12(FP),K
A	36a,G;S	a2;a1:
g(f)
a2:E$28,G,H;D	H,H;A	K,(J)(H);E$24,G,H;D	H,H;A	l,(J)(H);E$16,G,H;D	H,H;C	l,(J)(H);E$4,G,H;D	H,H;C$19194,K;A	K,(J)(H);a3:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn30332(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$176,H,G;D	G,G;A(J)(G),G;N	G,a3;E$336,H,G;D	G,G;A(J)(G),G;Z	K,a2;D	H,L;A(J)(L),L;E$20,L,M;D	M,M;C$4,Q;A	Q,(J)(M);D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a4
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,36a;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),J;C	K,F
A	l1+12(FP),K
A	36a,G;S	a2;a1:
g(f)
a2:E$28,G,H;D	H,H;A	K,(J)(H);E$24,G,H;D	H,H;A	l,(J)(H);E$16,G,H;D	H,H;C	l,(J)(H);E$8,G,H;D	H,H;C$19196,K;A	K,(J)(H);a3:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn30334(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$176,H,G;D	G,G;A(J)(G),G;N	G,a3;E$336,H,G;D	G,G;A(J)(G),G;Z	K,a2;D	H,L;A(J)(L),L;E$20,L,M;D	M,M;C$4,Q;A	Q,(J)(M);D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a4
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,36a;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),J;C	K,F
A	l1+12(FP),K
A	36a,G;S	a2;a1:
g(f)
a2:E$28,G,H;D	H,H;A	K,(J)(H);E$24,G,H;D	H,H;A	l,(J)(H);E$16,G,H;D	H,H;C	l,(J)(H);E$12,G,H;D	H,H;C$19198,K;A	K,(J)(H);a3:A	80(F),H;E$32,H,H;A	H,80(F)
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn30726(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a6;Z	G,a5;C	32(F),M;E$16,H,Q;D	Q,Q;A(M)(Q),Q;T	Q,K;AJ	a4
C	F,m+0(FP)
A	G,l2+16(FP)
E$96,H,Q;D	Q,Q;A(M)(Q),Q;E$12,Q,Q;D	Q,Q;A(M)(Q),Q;E$84,Q,Q;D	Q,Q;A(M)(Q),Q;Z	Q,a0;z	56(F),(M,U);AC	U,Q;AJ	a8;E	Q<<4,M,M;z(M),(M,AD);C	Ty6(SB),Q;AC	Q,M;v	a7
A	H,l0+8(FP)
A	K,l1+12(FP)
C(AD),M;C$2051,J;C	G,L;C$1,G;P(M)
C	m+0(FP),M
A	40(M),Q;N	Q,a1;Z	F,a3;r$255,F,J;T$7,J;v	a3;C	32(M),J;C	M,F
A	l0+8(FP),H
A	l1+12(FP),K
C	J,M;a0:E$84,H,J;D	J,J;A(M)(J),J;A	J,84a;C$2307,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn30727(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:
g(f)
a2:N	F,a3;C	32(J),F;A	84a,H;E$64,H,H;D	H,H;A(F)(H),H
A	l2+16(FP),K
D	K,K;A	H,(F)(K);a3:
g(f)
a4:
g(f)
a5:
g(f)
a6:
g(f)
a7:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn30728(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	a7;a0:X$32,J,J;C	32(F),L;A	J,80(F);T$0,K;AZ	a1;C$6,H;AF	NE,H,l,H;D	G,K;A	H,(L)(K);C	F,G;C	l,F;S	a3;a1:E$4,H,J;D	J,J;A(L)(J),J;z	56(F),(L,M);AC	M,J;AJ	a6;E	J<<4,L,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a5
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a4;C	32(G),J;N	F,a2
A	l2+16(FP),H
D	H,H;C$64,K;A	K,(J)(H);C	l,F;S	a3;a2:A	F,76a;C	J,80a;C	F,H;C	l,K;C	G,F
A	l1+12(FP),G
C F,8a;d(H,K),16a;A G,24a;P Hp28(SB)
A	l2+16(FP),J
D	J,J;C	80a,L;A	l,(L)(J)
C	m+0(FP),G
A	76a,F;a3:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:AT$0;S	a7

TEXT ·Fn30804(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),L;A	96(F),M;X	M,L,M;C	32(F),Q;T$65536,M;AU	a0;P Hp16(SB);S	a9;a0:X$32,L,L;A	L,80(F);AO$31,K,a1;C	F,L;C$85,F;S	a6;a1:E$8,H,L;D	L,L;A(Q)(L),M;E$20,H,U;D	U,U;E	M,K,K;A(Q)(U),M;Z	M,a4;z	56(F),(Q,U);AC	U,M;AJ	a8;E	M<<4,Q,M;z(M),(M,AD);C	Ty7(SB),Q;AC	Q,M;v	a7
C	F,m+0(FP)
C	L,48a;A	K,44a;C(AD),L;C	l,G;C	l,J;P(L)
C	m+0(FP),L
A	40(L),M;N	M,a3;N	F,a2;C	32(L),Q;C	L,F;A	44a,K;C	48a,L;S	a5;a2:C$85,F;S	a6;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:E$4,H,H;D	H,H;A(Q)(H),H;T	K,H;AJ	a5;C	F,L;C$85,F;S	a6;a5:A	K,(Q)(L);C	F,L;C	l,F;a6:A	80(L),H;E$32,H,H;A	H,80(L)
A F,r0+16(FP)
g(f)
a7:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:AT$0;S	a9

TEXT ·Fn31148(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$420,H,J;D	J,J;A(G)(J),J;T$0,J;Ag	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
E$424,H,L;D	L,L;D	K,M;j(G)(M),M;A(G)(L),L;A	L,76a;A	M,72a;C	l,Q;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:X$1,J,J;E$4,Q,Q;a2:E	L,Q,U;D	U,U;A(G)(U),U;D	U,Y;j(G)(Y),Y;T	M,Y;v	a3;A	Q,84a;A	J,80a;C	K,H;C	U,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,a4;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	76a,L;A	72a,M;A	84a,Q;C	J,G;A	80a,J;a3:T$1,J;v	a1;S	a0;a4:
A	l0+8(FP),L
E$428,L,L;D	L,L;A(J)(L),L;A	84a,M;E	M,L,L;D	L,L;A(J)(L),H;C	G,F;C	l,K;C$10,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37981(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;Z	J,a5;C	l,F
A F,r0+16(FP)
g(f)
a5:
A F,r0+16(FP)
g(f)

TEXT ·Fn31228(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$16,H,H;D	H,H;A(G)(H),H;E$12,H,J;D	J,J;A(G)(J),J;AI$16,J,L;s	L,J,L;C$4278255360,M;r	M,L,L;AI$8,J,J;s	L>>8,J,J;T	J,K;AJ	a0;C	l,H;S	a2;a0:X	J,K,K;E$16,H,J;D	J,J;A(G)(J),J;AI$16,J,L;s	L,J,L;r	M,L,L;AI$8,J,J;s	L>>8,J,J;T	K,J;Aa	a1;C	l,H;S	a2;a1:E	K<<1,H,H;E$20,H,K;D	K,K;j(G)(K),K;E$21,H,H;D	H,H;j(G)(H),H;AN	K<<8,H,H;a2:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn31266(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	aa;a0:
C	F,m+0(FP)
C	32(F),L;X$32,J,J;A	J,80(F);E$28,H,J;D	J,J;A(L)(J),J;E$12,J,M;D	M,M;A(L)(M),M;E$24,M,M;D	M,M;A(L)(M),M;Z	M,a1;z	56(F),(L,Q);AC	Q,M;AJ	a9;E	M<<4,L,L;z(L),(L,AD);C	Ty5(SB),M;AC	M,L;v	a8
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(AD),L;C	J,H;P(L)
C	m+0(FP),J
A	40(J),L;N	L,a3;AQ$1,F;v	a4;C	32(J),L;C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
a1:E$24,H,J;D	J,J;A(L)(J),J;E$24,J,J;D	J,J;A(L)(J),J;N	J,a2;C$-1,H;S	a5;a2:z	56(F),(L,M);AC	M,J;AJ	a7;E	J<<4,L,J;z(J),(J,AD);C	Ty5(SB),L;AC	L,J;v	a6;C(AD),J;P(J)
C	m+0(FP),J
A	40(J),L;Z	L,a4;a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	F,H;C	J,F;a5:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
g(f)
a6:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	L,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:S	aa

TEXT ·Fn31269(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;X$32,J,J;A	J,80(F);E$24,H,J;D	J,J;E$28,H,M;D	M,M;A(L)(M),M;E$12,M,Q;D	Q,Q;A(L)(Q),Q;E$32,Q,Q;D	Q,Q;A(L)(J),J;A(L)(Q),Q;Z	Q,a1;z	56(F),(L,U);AC	U,Q;AJ	aa;E	Q<<4,L,L;z(L),(L,AD);C	Ty5(SB),Q;AC	Q,L;v	a9
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C(AD),J;C	M,H;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a5;C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	64a,J;C	F,M
C	m+0(FP),F
S	a2;a1:C	l,M;a2:E$32,J,J;D	J,J;A(L)(J),J;Z	J,a3;z	56(F),(L,Q);AC	Q,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty5(SB),L;AC	L,J;v	a7;A	M,68a;C(AD),J;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a5
A	l0+8(FP),H
A	68a,M;C	F,K;C	J,F;S	a4;a3:C	l,K;a4:C	K,G;C	M,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31268(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:A	80(J),H;E$32,H,H;A	H,80(J)
A F,r0+24(FP)
g(f)
a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	L,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn31270(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;X$32,J,J;A	J,80(F);E$24,H,J;D	J,J;E$28,H,M;D	M,M;A(L)(M),M;E$12,M,Q;D	Q,Q;A(L)(Q),Q;E$36,Q,Q;D	Q,Q;A(L)(J),J;A(L)(Q),Q;Z	Q,a1;z	56(F),(L,U);AC	U,Q;AJ	aa;E	Q<<4,L,L;z(L),(L,AD);C	Ty5(SB),Q;AC	Q,L;v	a9
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,64a;C(AD),J;C	M,H;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a5;C	32(J),L
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	64a,J;C	F,M
C	m+0(FP),F
S	a2;a1:C	l,M;a2:E$36,J,J;D	J,J;A(L)(J),J;Z	J,a3;z	56(F),(L,Q);AC	Q,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty5(SB),L;AC	L,J;v	a7;A	M,68a;C(AD),J;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a5
A	l0+8(FP),H
A	68a,M;C	F,K;C	J,F;S	a4;a3:C	l,K;a4:C	K,G;C	M,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31268(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a6;a5:C	l,F
A F,r0+24(FP)
g(f)
a6:A	80(J),H;E$32,H,H;A	H,80(J)
A F,r0+24(FP)
g(f)
a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	L,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn31272(SB),$64-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$152,H,M;D	M,M;y(L)(M),M;Z	M,a0;E$156,H,Q;D	Q,Q;A(L)(Q),Q;C	Q,H;S	a2;a0:C$142,F;a1:
A F,r0+24(FP)
g(f)
a2:D	Q,U;A(L)(U),U;T	U,K;v	a3;E$12,Q,U;D	U,U;A(L)(U),U;N	U,a4;a3:E$16,Q,Q;E	M<<4,H,U;T	Q,U;Aa	a2;S	a6;a4:Z	J,a5;D	J,J;A	U,(L)(J);a5:
C	F,m+0(FP)
E$8,Q,J;D	J,J;A(L)(J),K;C	G,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn30803(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a1;C	l,F
A F,r0+24(FP)
g(f)
a6:C$142,F;S	a1

TEXT ·Fn31320(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;E$36,H,M;D	M,M;A(L)(M),M;T	M,K;AJ	a0;C	l,H;S	a3;a0:E$80,H,M;D	M,M;A(L)(M),M;E$84,H,H;D	H,H;A(L)(H),H;E	H,M,H;X$3,H,H;T	H,K;Af	a1;C	l,H;S	a3;a1:D	K,H;j(L)(H),H;T$2,H;Aa	a2;D	G,M;A	H,(L)(M);E$2,K,H;D	H,H;j(L)(H),H;E$1,K,M;D	M,M;j(L)(M),M;E$12,G,Q;D	Q,Q;E$3,K,K;A	K,(L)(Q);E$16,G,K;D	K,K;u	J,(L)(K);E$8,G,K;D	K,K;A	l,(L)(K);E$4,G,K;D	K,K;AN	M<<8,H,H;A	H,(L)(K);a2:AK	LS,H;a3:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn31350(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	J,64a;X$16,J,G;A	G,68a;A	G,80(F);C$9167335,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31351(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;Z	F,a0;A	64a,K;S	a6;a0:A	64a,L;X$8,L,G;C	J,F
A	l0+8(FP),H
C$9282012,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31351(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:Z	F,a3;A	64a,K;S	a6;a3:C	32(J),H;A	68a,K;D	K,K;A(H)(K),K;T$1,K;AA	a4;A	64a,K;C$6,F;S	a6;a4:A	64a,K;X$8,K,G;D	G,G;A(H)(G),G;T$1,G;AA	a5;C$6,F;S	a6;a5:X$4,K,G;D	G,G;A(H)(G),G
A	l1+12(FP),L
D	L,L;A	G,(H)(L);X$12,K,G;D	G,G;A(H)(G),G
A	l2+16(FP),L
D	L,L;A	G,(H)(L);C	l,F;a6:A	K,80(J)
A F,r0+24(FP)
g(f)

TEXT ·Fn31486(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$28,H,J;D	J,J;E$12,H,L;D	L,L;A(G)(J),J;A(G)(L),M;Z	M,a0
A	H,l0+8(FP)
A	J,56a;C	L,64a;A	M,60a;E$12,M,H;C F,8a;A H,16a;P ·gcasmFwdFn15010(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;A	60a,K;E$52,K,J;D	J,J;A	l,(G)(J);E$44,K,J;D	J,J;C	l,(G)(J);E$24,K,J;D	J,J;C	l,(G)(J);D	K,J;C	l,(G)(J);E$8,K,J;D	J,J;C	l,(G)(J);E$16,K,J;D	J,J;A	l,(G)(J);A	56a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn30730(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G;C	64a,J;A	l,(G)(J)
A	l0+8(FP),H
A	56a,J;a0:E$20,H,L;D	L,L;A(G)(L),L;N	L,a1;D	H,L;C	L,64a;A(G)(L),K;C	J,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn30730(SB)
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),F;C	64a,H;A	l,(F)(H);a1:
g(f)
a2:
g(f)

TEXT ·Fn31557(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),J;E$1,J,J;E$16,H,L;D	L,L;A(G)(L),L;T	J,L;Aq	a0;C	L,J;a0:E$20,H,M;D	M,M;A(G)(M),M;E	L,M,L;T	L,J;AJ	a1;E$24,H,H;D	H,H;A(G)(H),H;E	J<<1,H,H;S	a4;a1:C	l,F;C	l,H;a2:A	F,(G)(K);C	H,F
A F,r0+16(FP)
g(f)
a3:E$2,H,H;a4:D	H,M;y(G)(M),M;N	M,a5;E$1,J,J;T	L,J;v	a3;S	a1;a5:C	J,F;C	M,H;S	a2

TEXT ·Fn3156(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a8;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
X$32,G,K;A	K,80(F);C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K
A	l0+8(FP),G
E$28,G,J;D	J,J;A(K)(J),J;Z	J,a1;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a3;S	a5;a1:E$16,G,G;D	G,G;A(K)(G),K;A	K,68a;X$16,K,H;C F,8a;A H,16a;P ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),J;A	68a,L;X$8,L,L;D	L,L;A(J)(L),H;Z	H,a2;E$64,H,G;D	G,G;A(J)(G),G;E$4,G,G;D	G,G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a6;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),H
A	l1+12(FP),G
E$8,G,G;D	G,G;T$0,F;C$2,F;C$3,J;AF	NE,F,J,F;A	F,(H)(G);C	K,H;S	a5;a2:C	l,H;C$8641336,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a4;a3:
g(f)
a4:C	J,H;a5:A	80(H),F;E$32,F,F;A	F,80(H)
g(f)
a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:S	a8

TEXT ·Fn31616(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),J;A	J,76a;X$16,J,H;A	H,84a;A	H,80(F);D	K,J;A(G)(J),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn31610(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a4;N	F,a6;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
C	l,G;A	84a,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn31615(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a4;Z	F,a0;A	84a,H;S	a3;a0:C	32(L),J;A	84a,H;D	H,M;A(J)(M),Q;Z	Q,a1;A	76a,Q;X$8,Q,U;D	U,U;A(J)(U),U
A	l1+12(FP),Y
E$8,Y,O;D	O,O;A(J)(O),O;T	U,O;AA	a2;C	L,F;C	H,K
A	l2+16(FP),G
C	Y,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31595(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a4;A	84a,H;C	J,L;S	a3;a1:A	76a,Q;a2:X$8,Q,K;D	K,K;C(J)(K),G
A	l2+16(FP),U
E$8,U,Y;D	Y,Y;C(J)(Y),O;C	O,(J)(K);C(J)(M),K;D	U,U;C(J)(U),O;C	O,(J)(M);C	K,(J)(U);C	G,(J)(Y);C	l,F;a3:A	F,80a;C	L,F;C F,8a;A H,16a;P ·gcasmFwdFn31597(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C	K,G;A	80a,F;a6:A	76a,H;A	H,80(G)
A F,r0+24(FP)
g(f)

TEXT ·Fn317(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a2;E$16,H,L;D	L,L;A(J)(L),L;X$4,L,M;D	M,M;j(J)(M),M;N	M,a0;E$20,H,F;D	F,F;A(J)(F),F;E$24,H,H;D	H,H;A(J)(H),H;E$8,K,G;D	G,G;A	H,(J)(G);E$4,K,G;D	G,G;A	F,(J)(G);D	K,F;A	L,(J)(F);AS$65280,H;AA	a1;D	L,F;A(J)(F),H;E$1,H,H;A	H,(J)(F)
g(f)
a0:X$16,L,M;D	M,M;C(J)(M),M;X$8,L,L;D	L,L;D(J)(L),G;C	K,H;C	M,K;C F,8a;A H,16a;STP(K,G),24a;P ·gcasmFwdFn309(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3;a1:
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn31779(SB),$96-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;T$23,K;AK	NE,L;T$2,K;AK	NE,M;AS	M,L;v	a0;Z	G,a2
A	H,l0+8(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C$5,K;C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;C	32(J),L
A	l3+20(FP),G
D	G,M;A(L)(M),L;T$0,L;AZ	a2;A	F,76a;C	M,80a;C	J,F
A	l0+8(FP),H
C$20,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;C	32(J),M;C	80a,Q;A(M)(Q),Q;T$0,Q;AZ	a2
A	l0+8(FP),H
D	H,Q;A(M)(Q),Q;E$228,Q,Q;D	Q,Q;A(M)(Q),M;z	56(J),(Q,U);AC	U,M;AJ	a4;E	M<<4,Q,M;z(M),(M,AD);C	Ty8(SB),Q;AC	Q,M;v	a3;C(AD),M;A	76a,G;X	G,F,Q;C$2440587,U;X	U,Q,K;C	J,F
A	l2+16(FP),J
A	l3+20(FP),L
P(M)
C	m+0(FP),M
A	40(M),M;N	M,a1
g(f)
a0:C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn31703(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a2;a1:
g(f)
a2:
g(f)
a3:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);AT$0

TEXT ·Fn31918(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;X$16,J,L;A	L,80(F);E$112,H,L;D	L,L;A(G)(L),M;Z	M,a1;E$448,M,Q;D	Q,Q;j(G)(Q),Q;T$0,K;AK	EQ,U;N	Q,a0;E$452,M,M;D	M,M;A(G)(M),M;T	M,U;AA	a1;a0:
C	F,m+0(FP)
A	J,52a;E$97,H,M;D	M,M;u	K,(G)(M);A(G)(L),L;E$452,L,M;D	M,M;A	U,(G)(M);E$448,L,L;D	L,L;u	l,(G)(L);X$4,J,L;D	L,L;A	l,(G)(L);X$4,J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),J;N	J,a2;C	G,F;A	52a,J;a1:A	J,80(F)
g(f)
a2:
g(f)

TEXT ·Fn31977(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	a9;a0:C	32(F),L;X$64,J,M;A	M,80(F);D	G,Q;A(L)(Q),U;T$0,U;AZ	a4;E$112,H,U;D	U,U;A(L)(U),U;N	U,a1;C$7,H;A	H,(L)(Q);S	a4;a1:D	H,Q;A(L)(Q),U;E$156,U,U;D	U,U;A(L)(U),L;z	56(F),(U,Y);AC	Y,L;AJ	a8;E	L<<4,U,L;z(L),(L,AD);C	Ty0(SB),U;AC	U,L;v	a7
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,72a;A	M,76a;C	Q,80a;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;A	76a,H;C	F,G;C	l,J
A	l2+16(FP),L
C	K,F
A	l1+12(FP),K
C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn32682(SB)
C	m+0(FP),F
A	40(F),M;N	M,a2;C	32(F),J;C	80a,L;A(J)(L),L;E$284,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a6;E	J<<4,L,J;z(J),(J,AD);C	Ty9(SB),H;AC	H,J;v	a5;C(AD),J
A	l0+8(FP),H
A	76a,K
A	l2+16(FP),G
P(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	76a,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
g(f)
a3:C	K,F;A	72a,J;a4:A	J,80(F)
g(f)
a5:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	L,F;C	U,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:AT$0;S	a9

TEXT ·Fn31980(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;X$16,J,L;A	L,80(F);E$112,H,L;D	L,L;A(G)(L),L;Z	L,a1;E$76,L,M;D	M,M;A(G)(M),Q;T	Q,K;AA	a1;E$92,L,L;D	L,L;T$999,K;C$999,Q;AF	GE,Q,K,Q;A(G)(L),U;AW$31,U,a0;T	U,Q;AU	a0;A	Q,(G)(L);a0:
C	F,m+0(FP)
A	J,52a;A	Q,(G)(M);X$4,J,L;D	L,L;A	l,(G)(L);X$4,J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),J;N	J,a2;C	G,F;A	52a,J;a1:A	J,80(F)
g(f)
a2:
g(f)

TEXT ·Fn32012(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25840732,L;A	L,(J)(G);E$140,H,G;D	G,G;A(J)(G),G;Z	G,a1;D	G,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a8;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a7;C(AD),K;C	G,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a1:E$72,H,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l0+8(FP),J
E$68,J,L;D	L,L;A(G)(L),H;Z	H,a2;D	H,L;A(G)(L),L;E$4,L,L;D	L,L;A(G)(L),G;z	56(F),(L,M);AC	M,G;AJ	a6;E	G<<4,L,G;z(G),(G,AD);C	Ty3(SB),L;AC	L,G;v	a5;C(AD),K;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),J
a2:E$4,J,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:A	80(K),H;E$32,H,H;A	H,80(K)
A	l0+8(FP),F
A F,r0+16(FP)
g(f)
a5:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn32218(SB),$80-32
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;D	H,M;A(L)(M),Q;E$228,Q,Q;D	Q,Q;A(L)(Q),L;z	56(F),(Q,U);AC	U,L;AJ	a9;E	L<<4,Q,L;z(L),(L,AD);C	Ty10(SB),Q;AC	Q,L;v	a8
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C	M,64a;C(AD),L;C	J,G;P(L)
C	m+0(FP),J
A	40(J),L;N	L,a5;C	32(J),L
A	l3+20(FP),M
D	M,Q;A(L)(Q),U;T$0,U;AZ	a0
A	l2+16(FP),U
T$0,U;Ag	a1;C	Q,56a;C	l,H;S	a3;a0:C	l,F
C F,r0+24(FP)
g(f)
a1:
C F,r0+24(FP)
g(f)
a2:C	L,J;C	M,L;C	U,H;C	Y,F
A	l3+20(FP),M
C	O,U;a3:C	64a,Y;A(L)(Y),O;E$164,O,O;D	O,O;A(L)(O),L;z	56(J),(O,W);AC	W,L;AJ	a7;E	L<<4,O,L;z(L),(L,AD);C	Ty7(SB),O;AC	O,L;v	a6;C	F,48a;A	H,44a;C(AD),L;C	J,F
A	l1+12(FP),K
C	H,G;C	M,J
A	l0+8(FP),H
P(L)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	32(L),M;C	56a,Q;A(M)(Q),U;T$0,U;AZ	a4;A	44a,U;E$1,U,U;A	F,Y;C	48a,O;E	Y,O,Y
A	l2+16(FP),O
T	U,O;v	a2;C	Y,F;S	a1;a4:C	l,F
C F,r0+24(FP)
g(f)
a5:C	l,F
C F,r0+24(FP)
g(f)
a6:C	L,F;C	O,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	L,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);AT$0

TEXT ·Fn32265(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25849140,L;A	L,(J)(G);E$4,H,G;D	G,G;A(J)(G),G;Z	G,a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,68a;E$140,G,L;D	L,L;A(J)(L),L;Z	L,a1;D	L,M;A(J)(M),M;E$4,M,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a6;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a5;C(AD),K;C	L,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	68a,G;a1:E$72,G,H;C F,8a;A H,16a;P ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a2;A	68a,K;E$4,K,H;C F,8a;A H,16a;P ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a2;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	K,F
A	l0+8(FP),H
a4:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
a5:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn32500(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;E$60,K,G;D	G,G;j(F)(G),G;T$1,G;AA	a0;C	l,K;C$65534,G;C$65535,J;C$65535,L;S	a1;a0:E$56,K,G;D	G,G;AG(F)(G),G;E$728,K,J;D	J,J;y(F)(J),J;C	J,L;E$88,K,K;D	K,K;AG	J,J;A(F)(K),K;T$0,J;AF	LE,G,L,J;T$0,G;AF	GT,G,J,G;C	G,L;C	K,G;C$5,K;a1:E$8,H,M;D	M,M;A	K,(F)(M);E$4,H,K;D	K,K;AG	G,(F)(K);E$2,H,K;D	K,K;AG	J,(F)(K);D	H,H;AG	L,(F)(H)
g(f)

TEXT ·Fn32504(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;E$8,K,J;D	J,J;j(F)(J),L;T$1,L;AA	a3;D	K,K;AG(F)(K),K;T$999,G;Aa	a0;C	K,J;T	J,G;AU	a2;a0:AQ$1,G;AA	a1;E$8,H,K;D	K,K;C$1,G;u	G,(F)(K);D	H,H;C$65810,K;A	K,(F)(H)
g(f)
a1:E$4,H,G;D	G,G;u	l,(F)(G);E$2,H,G;D	G,G;C$-1,J;AG	J,(F)(G);D	H,G;AG	K,(F)(G);E$8,H,H;D	H,H;u	l,(F)(H)
g(f)
a2:E$4,H,J;D	J,J;u	l,(F)(J);E$2,H,J;D	J,J;AG	G,(F)(J);D	H,G;AG	K,(F)(G);E$8,H,H;D	H,H;u	l,(F)(H)
g(f)
a3:A(F)(J),G;E$8,H,J;D	J,J;A	G,(F)(J);D	K,K;C(F)(K),K;D	H,H;C	K,(F)(H)
g(f)

TEXT ·Fn32505(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	G,G;A(J)(G),L;T$0,L;AZ	a5;E$8,H,L;D	L,L;j(J)(L),L;T$1,L;AA	a4;E$2,H,L;D	L,L;AG(J)(L),M;AQ$1,M;v	a1;D	H,F;AG(J)(F),F;E$36,K,H;D	H,H;A(J)(H),K;T	K,F;Ag	a0;A	F,(J)(H);a0:
g(f)
a1:E$4,H,Q;D	Q,Q;j(J)(Q),Q;T$1,Q;v	a2;E$8,K,Q;D	Q,Q;A(J)(Q),Q;E$12,K,U;D	U,U;A(J)(U),U;E	U,Q,Q;X$1,Q,Q;T	Q,M;AU	a2;C$1,M;A	M,(J)(G);a2:D	H,G;AG(J)(G),G;E$36,K,M;D	M,M;A(J)(M),Q;T	Q,G;Ag	a3;A	G,(J)(M);a3:
C	F,m+0(FP)
AG(J)(L),G;C	K,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn32401(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a5
g(f)
a4:C$1,F;A	F,(J)(G)
g(f)
a5:
g(f)

TEXT ·Fn32604(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;X$16,G,J;C	32(F),L;A	J,80(F);T	H,K;AA	a5;D	K,J;A(L)(J),J;D	H,M;A	J,(L)(M);E$4,K,J;D	J,J;A(L)(J),M;N	M,a0;E$4,H,J;D	J,J;A	l,(L)(J);S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,72a;C	J,80a;X$4,G,K;D	K,K;A	l,(L)(K);C$88,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),J;Z	F,a3;A	F,76a;C	80a,L;A(J)(L),J;A	72a,L;X$4,L,G;C	F,H;C	K,F;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn32750(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:
g(f)
a2:C	32(J),F;C	J,K;C	F,J;A	76a,F;a3:
A	l0+8(FP),H
E$4,H,G;D	G,G;A	F,(J)(G);C	K,F
A	l1+12(FP),K
A	72a,G;C	J,L;a4:E$8,K,K;D	K,K;A(L)(K),K;E$8,H,H;D	H,H;A	K,(L)(H);a5:A	G,80(F)
g(f)

TEXT ·Fn32710(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;E$4,H,G;D	G,G;AG(F)(G),J;N	K,a0;AW$0,J,a3;a0:E$8,H,H;D	H,H;A(F)(H),L;q$5,J,$27,M;T$0,J;AF	LT,L,M,L;T	L,K;AJ	a2;T$1023,K;AZ	a1;r$31,J,H;AN	K<<5,H,H;AG	H,(F)(G);S	a2;a1:A	K,(F)(H);AN$65504,J,H;AG	H,(F)(G);a2:
g(f)
a3:j(F)(G),H;AO$0,H,a4;C$2,H;AG	H,(F)(G);a4:
g(f)

TEXT ·Fn32801(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;AU	a0;P Hp16(SB);S	a7;a0:
C	F,m+0(FP)
A	J,l3+20(FP)
A	L,84a;X$48,L,L;A	L,80(F);C	K,H;C$25987672,K;C$25987892,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn15043(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a1;C	32(L),G;D	F,J;A(G)(J),M;E$40,M,M;D	M,M;A(G)(M),G;z	56(L),(M,Q);AC	Q,G;AJ	a6;E	G<<4,M,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	a5;A	F,92a;C	J,96a;C(AD),K;C	F,H;C	L,F;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;A	F,80a;A	84a,G;X$36,G,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn34399(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G;C	96a,J;A(G)(J),J;E$48,J,J;D	J,J;A(G)(J),G;z	56(K),(J,L);AC	L,G;AJ	a4;E	G<<4,J,G;z(G),(G,AD);C	Ty1(SB),H;AC	H,G;v	a3;A	F,88a;C(AD),G;A	92a,H;C	F,J;C	K,F;C	J,K;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	88a,H;A	80a,K
A	l3+20(FP),G
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn32783(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;A	F,76a;C	J,F;A	88a,H;C F,8a;A H,16a;P ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:A	84a,H;A	H,80(K);A	76a,F
A F,r0+24(FP)
g(f)
a3:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn32870(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$8,H,G;D	G,G;C$2,J;AG	J,(K)(G);E$4,H,G;D	G,G;C$26254004,J;A	J,(K)(G);D	H,G;C	G,64a;C$25864188,J;A	J,(K)(G);C$11,H;C F,8a;A H,16a;P ·gcasmFwdFn34834(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),J
E$68,J,J;D	J,J;A	F,(G)(J)
A	l1+12(FP),G
E$388,G,G;A	G,60a;C	F,H;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35426(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1
A	l0+8(FP),J
E$4,J,H;Z	F,a0;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;S	a3;a0:C	G,F;A	60a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35527(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:C	32(G),H;a3:
A	l0+8(FP),F
E$72,F,K;D	K,K
A	l2+16(FP),G
u	G,(H)(K);C	64a,K;C$25864368,G;A	G,(H)(K)
A F,r0+24(FP)
g(f)

TEXT ·Fn32881(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$8,H,G;D	G,G;C$2,J;AG	J,(K)(G);E$4,H,G;D	G,G;C$26254004,J;A	J,(K)(G);D	H,G;C	G,64a;C$25864188,J;A	J,(K)(G);C$12,H;C F,8a;A H,16a;P ·gcasmFwdFn34834(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),J
E$68,J,J;D	J,J;A	F,(G)(J)
A	l1+12(FP),G
E$452,G,G;A	G,60a;C	F,H;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35426(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1
A	l0+8(FP),J
E$4,J,H;Z	F,a0;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;S	a3;a0:C	G,F;A	60a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35527(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:C	32(G),H;a3:
A	l0+8(FP),F
E$72,F,K;D	K,K
A	l2+16(FP),G
u	G,(H)(K);C	64a,K;C$25864588,G;A	G,(H)(K)
A F,r0+24(FP)
g(f)

TEXT ·Fn32883(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$8,H,G;D	G,G;C$2,J;AG	J,(K)(G);E$4,H,G;D	G,G;C$26254004,J;A	J,(K)(G);D	H,G;C	G,64a;C$25864188,J;A	J,(K)(G);C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn34834(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),J
E$68,J,J;D	J,J;A	F,(G)(J)
A	l1+12(FP),G
E$1796,G,G;A	G,60a;C	F,H;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35426(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1
A	l0+8(FP),J
E$4,J,H;Z	F,a0;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;S	a3;a0:C	G,F;A	60a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35527(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:C	l,F
A F,r0+24(FP)
g(f)
a2:C	32(G),H;a3:
A	l0+8(FP),F
E$72,F,K;D	K,K
A	l2+16(FP),G
u	G,(H)(K);C	64a,K;C$25864632,G;A	G,(H)(K)
A F,r0+24(FP)
g(f)

TEXT ·Fn32927(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),L;X	L,J,L;C	32(F),M;T$65536,L;AU	a0;P Hp16(SB);S	ad;a0:X$32,J,J;A	J,80(F);T	H,K;v	a1;C$1,H;S	a9;a1:D	H,J;A(M)(J),L;X$4,L,L;D	L,L;A(M)(L),L;E$4,L,L;D	L,L;A(M)(L),L;D	K,Q;A(M)(Q),Q;X$4,Q,Q;D	Q,Q;A(M)(Q),Q;E$4,Q,Q;D	Q,Q;A(M)(Q),Q;T	L,Q;AA	a2;C	F,G;C	l,H;S	a8;a2:
C	F,m+0(FP)
E$8,H,L;D	L,L;y(M)(L),L;C	L,Q;AO$0,Q,a3;E$8,K,G;D	G,G;y(M)(G),G;S	a6;a3:E$8,K,Q;D	Q,Q;y(M)(Q),Q;C	Q,U;AO$0,U,a4;C	l,G;S	a6;a4:E$12,H,U;D	U,U;A(M)(U),U;E$12,K,Y;D	Y,Y;A(M)(Y),Y;AG	L,L;q$5,L,$27,O;AG	Q,Q;q$5,Q,$27,W;T$0,L;AF	LT,U,O,G;T$0,Q;AF	LT,Y,W,L;T	G,L;AA	a5;C	l,G;S	a6;a5:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,64a;E$20,K,J;D	J,J;A(M)(J),J;r$2,Q,L;E$4,H,H;E$10,K,M;T$0,L;AF	NE,M,J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn35533(SB);A 32a,F
C	m+0(FP),J
C	32(J),M;T$0,F;AK	NE,G;C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
C	64a,J;a6:AW$0,G,a7;C	F,G;C	l,H;S	a8;a7:A(M)(J),G;E$44,G,G;D	G,G;A(M)(G),G;z	56(F),(J,L);AC	L,G;AJ	ac;E	G<<4,J,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	ab;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;N	J,aa;T$0,F;AK	NE,H;a8:C	G,F;a9:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
g(f)
aa:C	l,F
A F,r0+16(FP)
g(f)
ab:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);ac:P	Tbnd(SB);ad:S	ad

TEXT ·Fn32929(SB),$64-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),U
C	32(F),O;T$12,J;Aq	a1;D	U,H;A(O)(H),K;T$0,K;Ag	a0;C	l,F;S	a6;a0:C$1,K;A	K,(O)(H);C	l,F
A F,r0+40(FP)
g(f)
a1:AS$3,G;AA	a2;C	l,Y;S	a5;a2:A	G,W;C$2748779070,R;Ah	W,R,R;ASR$38,R,V;X	W->63,V,V;C$100,c;AM	V,c,V;T	V,G;AA	a3;C$12,Y;S	a5;a3:ASR$40,R,R;X	W->63,R,W;C$400,R;AM	W,R,W;T	W,G;AA	a4;C	l,Y;S	a5;a4:C$12,Y;a5:E	J,Y,W;C$25843488,R;E	W,R,W;D	W,W;D	H,R;A(O)(R),R;E$20,R,R;D	R,R;A(O)(R),R;z	56(F),(V,c);u(O)(W),O;AC	c,R;AJ	a9;E	R<<4,V,W;z(W),(W,AD);C	Ty11(SB),R;AC	R,W;v	a8
C	F,m+0(FP)
C(AD),W;C	U,Y;C	O,U;P(W)
C	m+0(FP),O
A	40(O),O;N	O,a7;a6:
A F,r0+40(FP)
g(f)
a7:C	l,F
A F,r0+40(FP)
g(f)
a8:C	W,F;C	R,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);AT$0

TEXT ·Fn32932(SB),$64-40
I
C m+0(FP),F
A l0+8(FP),H
AB l1+16(FP),F0
A l2+24(FP),K
A l3+28(FP),G
A l4+32(FP),J
A l5+36(FP),L
A	80(F),M;A	96(F),Q;X	Q,M,Q;T$65536,Q;Ar	a9;C	32(F),Q;X$32,M,M;A	M,80(F);D	L,M;A(Q)(M),M;T$0,M;AZ	a8;E$100,H,M;D	M,M;A(Q)(M),M;Z	M,a0;E$104,H,U;D	U,U;AB(Q)(U),F1;Ac	F0,F1;Af	a7;a0:E$72,H,L;D	L,L;y(Q)(L),L;E$70,H,M;D	M,M;y(Q)(M),U;E$68,H,Y;D	Y,Y;y(Q)(Y),O;E	O,U,U;E	L,U,L;AG	L,L;T$0,L;Ag	a6;AB	·gcf64_408f400000000000(SB),F1;Az	F1,F0,F0;FRINTMD	F0,F0;N	K,a4;AG(Q)(Y),U;T$0,U;Ag	a1;E$76,H,U;D	U,U;A(Q)(U),U;D	U,O;D(Q)(O),O;E$4,U,U;D	U,U;D(Q)(U),U;AN	O<<32,U,U;S	a3;a1:C	l,O;X	U,O,U;AG(Q)(M),O;AG	U,U;T	O,U;AU	a2;E$80,H,O;D	O,O;A(Q)(O),O;E	U<<2,O,O;D	O,O;A(Q)(O),U;S	a3;a2:E$84,H,W;D	W,W;A(Q)(W),W;X	O,U,O;AG	O,O;E	O<<3,W,O;D	O,W;D(Q)(W),W;E$4,O,O;D	O,O;D(Q)(O),O;AN	W<<32,O,U;a3:BC	U,F1;Ac	F1,F0;BMI	a5;a4:AG(Q)(Y),U;r$65535,L,Y;X$1,Y,Y;S	ag;a5:E$92,H,H;D	H,H;A(Q)(H),H;D	H,K;A(Q)(K),K;D	G,G;C$1000,L;AM	K,L,K;A	K,(Q)(G);E$4,H,H;S	ae;a6:E$92,H,K;D	K,K;A(Q)(K),K;D	K,L;A(Q)(L),L;D	G,G;C$1000,M;AM	L,M,L;A	L,(Q)(G);E$4,K,H;C$1000,L;S	ae;a7:D	M,U;A(Q)(U),U;E$24,U,U;D	U,U;A(Q)(U),Q;z	56(F),(U,Y);AC	Y,Q;AJ	ad;E	Q<<4,U,Q;z(Q),(Q,AD);C	Ty12(SB),H;AC	H,Q;v	ac
C	F,m+0(FP)
C(AD),Q;C	M,H;P(Q)
C	m+0(FP),M
A	40(M),Q;Z	Q,ab
g(f)
a8:C	F,M;S	ab;a9:P Hp16(SB);aa:AT$0;S	aa;ab:A	80(M),F;E$32,F,F;A	F,80(M)
g(f)
ac:C	Q,F;C	Ty2(SB),K;P	Tsig(SB);ad:P	Tbnd(SB);ae:D	H,H;A(Q)(H),H;D	J,K;AM	L,H,H;A	H,(Q)(K);C	F,M;S	ab;af:X$1,Y,Y;ag:AG	L,O;X$1,L,W;T	U,O;AZ	ah;E$76,H,L;D	L,L;A(Q)(L),L;r$65535,W,O;E	O<<3,L,L;D	L,O;D(Q)(O),O;E$4,L,L;D	L,L;D(Q)(L),L;AN	O<<32,L,L;S	aj;ah:X	U,L,L;X$1,L,L;AG(Q)(M),O;AG	L,L;T	O,L;AU	ai;E$80,H,O;D	O,O;A(Q)(O),O;E	L<<2,O,O;D	O,O;A(Q)(O),L;S	aj;ai:E$84,H,R;D	R,R;A(Q)(R),R;X	O,L,O;AG	O,O;E	O<<3,R,O;D	O,R;D(Q)(R),R;E$4,O,O;D	O,O;D(Q)(O),O;AN	R<<32,O,L;aj:Z	K,am;C$86400,O;X	O,L,O;BC	O,F1;Ac	F0,F1;Aa	am;N	Y,ak;E$92,H,O;D	O,O;E$96,H,R;D	R,R;A(Q)(O),O;A(Q)(R),R;S	al;ak:E$92,H,V;D	V,V;E$96,H,c;D	c,c;A(Q)(V),O;A(Q)(c),R;al:r$65535,W,V;E	R,V,R;D	R,R;j(Q)(R),R;E	R<<3,O,O;E$4,O,R;D	R,R;A(Q)(R),R;D	O,O;A(Q)(O),O;E	R,O,O;A	O,O;E	O,L,L;am:BC	L,F1;Ac	F0,F1;Af	an;AG	Y,L;T$0,L;AZ	af;E$92,H,H;D	H,H;A(Q)(H),H;D	H,K;A(Q)(K),K;D	G,G;C$1000,L;AM	K,L,K;A	K,(Q)(G);C$1,G;S	ao;an:E$92,H,K;D	K,K;A(Q)(K),K;E$96,H,L;D	L,L;A(Q)(L),L;r$65535,W,M;E	L,M,L;D	L,L;j(Q)(L),M;E	M<<3,K,M;D	M,M;A(Q)(M),M;D	G,G;C$1000,U;AM	U,M,M;A	M,(Q)(G);j(Q)(L),G;As$1,G,$8,G;AN$1,G,G;C$1000,L;C	K,H;ao:E	G<<2,H,H;S	ae

TEXT ·Fn32933(SB),$64-44
I
C m+0(FP),F
A l0+8(FP),H
AB l1+16(FP),F0
A l2+24(FP),K
A l3+28(FP),G
A l4+32(FP),J
A l5+36(FP),L
A l6+40(FP),M
A	80(F),Q;A	96(F),U;X	U,Q,U;T$65536,U;Ar	a4;C	32(F),U;X$32,Q,Q;A	Q,80(F);D	M,Q;A(U)(Q),Q;T$0,Q;AZ	a3;E$100,H,Q;D	Q,Q;A(U)(Q),Q;Z	Q,a0;E$104,H,Y;D	Y,Y;AB(U)(Y),F1;Ac	F0,F1;Af	a2;a0:E$72,H,M;D	M,M;y(U)(M),M;E$70,H,Q;D	Q,Q;y(U)(Q),Y;E$68,H,O;D	O,O;y(U)(O),W;E	W,Y,Y;E	M,Y,M;AG	M,M;T$0,M;Ag	a1;AG(U)(O),Y;r$65535,M,O;AB	·gcf64_408f400000000000(SB),F1;Az	F1,F0,F0;r$3,G,W;r$3,K,R;X$1,O,O;FRINTMD	F0,F0;S	ab;a1:E$92,H,H;D	H,H;A(U)(H),H;D	H,K;A(U)(K),K;D	J,G;C$1000,J;AM	K,J,K;A	K,(U)(G);E$4,H,H;S	a9;a2:D	Q,Y;A(U)(Y),Y;E$80,Y,Y;D	Y,Y;A(U)(Y),U;z	56(F),(Y,O);AC	O,U;AJ	a8;E	U<<4,Y,U;z(U),(U,AD);C	Ty13(SB),H;AC	H,U;v	a7
C	F,m+0(FP)
C(AD),U;C	Q,H;P(U)
C	m+0(FP),Q
A	40(Q),U;Z	U,a6
g(f)
a3:C	F,Q;S	a6;a4:P Hp16(SB);a5:AT$0;S	a5;a6:A	80(Q),F;E$32,F,F;A	F,80(Q)
g(f)
a7:C	U,F;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:D	H,H;A(U)(H),H;D	L,K;AM	J,H,H;A	H,(U)(K);C	F,Q;S	a6;aa:X$1,O,O;ab:AG	M,V;X$1,M,c;T	Y,V;AZ	ac;E$76,H,M;D	M,M;A(U)(M),M;r$65535,c,V;E	V<<3,M,M;D	M,V;D(U)(V),V;E$4,M,M;D	M,M;D(U)(M),M;AN	V<<32,M,M;S	ae;ac:X	Y,M,M;X$1,M,M;AG(U)(Q),V;AG	M,M;T	V,M;AU	ad;E$80,H,V;D	V,V;A(U)(V),V;E	M<<2,V,V;D	V,V;A(U)(V),M;S	ae;ad:E$84,H,k;D	k,k;A(U)(k),k;X	V,M,V;AG	V,V;E	V<<3,k,V;D	V,k;D(U)(k),k;E$4,V,V;D	V,V;D(U)(V),V;AN	k<<32,V,M;ae:C$86400,V;X	V,M,V;BC	V,F1;Ac	F0,F1;Aa	al;N	O,af;E$92,H,V;D	V,V;A(U)(V),V;E$4,V,k;D	k,k;A(U)(k),k;D	V,n;A(U)(n),n;E$96,H,t;D	t,t;A(U)(t),t;E	n,k,k;C$1,n;S	ag;af:E$92,H,n;D	n,n;A(U)(n),V;E$96,H,n;D	n,n;A(U)(n),t;X$1,O,n;r$65535,n,n;E	t,n,n;D	n,n;j(U)(n),n;C	n,w;E	w<<3,V,w;E$4,w,AE;D	AE,AE;A(U)(AE),AE;D	w,w;A(U)(w),w;As$1,n,$8,n;E	AE,w,k;AN$1,n,n;ag:E	n<<2,V,n;D	n,n;A(U)(n),n;r$65535,c,w;E	t,w,t;D	t,t;j(U)(t),t;E	t<<3,V,V;E$4,V,t;D	t,t;A(U)(t),t;D	V,V;A(U)(V),V;E	t,V,V;T$0,n;AK	EQ,n;T$0,t;AK	NE,t;AN	n,t,w;r	n,t,n;s$1,w,t;T	V,k;AZ	ah;T$1,R;AK	EQ,w;AS	t,w;v	ak;T$3,R;AK	EQ,w;AS	n,w;v	ak;r$12,K,w;T$12,w;AF	NE,V,k,w;T$0,t;AF	NE,V,w,t;T$3,R;AF	EQ,t,w,t;T$0,n;AF	NE,V,t,V;T$1,R;AF	EQ,V,t,k;S	ak;ah:T$1,W;AK	EQ,w;AS	t,w;AA	ai;C	V,k;S	ak;ai:T$3,W;AK	EQ,w;AS	n,w;AA	aj;C	V,k;S	ak;aj:r$12,G,w;T$4,w;AF	EQ,k,V,V;T$0,t;AF	NE,k,V,t;T$3,W;AF	EQ,t,V,V;T$0,n;AF	NE,k,V,n;T$1,W;AF	EQ,n,V,k;ak:A	k,V;E	V,M,M;al:BC	M,F1;Ac	F0,F1;Af	am;AG	O,M;T$0,M;AZ	aa;E$92,H,H;D	H,H;A(U)(H),H;D	H,K;A(U)(K),K;D	J,G;C$1000,J;AM	K,J,K;A	K,(U)(G);C$1,G;S	an;am:E$92,H,K;D	K,K;A(U)(K),K;E$96,H,G;D	G,G;A(U)(G),G;r$65535,c,M;E	G,M,G;D	G,G;j(U)(G),M;E	M<<3,K,M;D	M,M;A(U)(M),M;D	J,J;C$1000,Q;AM	Q,M,M;A	M,(U)(J);j(U)(G),G;As$1,G,$8,G;AN$1,G,G;C$1000,J;C	K,H;an:E	G<<2,H,H;S	a9

TEXT ·Fn33046(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;AO$31,K,a0;C	l,H;S	a5;a0:C	32(F),G;E$60,H,J;D	J,J;A(G)(J),J;T	J,K;AU	a1;E$64,H,J;D	J,J;A(G)(J),J;E	K<<1,J,K;S	a3;a1:r$2147483640,K,L;T$4096,L;AA	a2;C	l,H;S	a5;a2:E$64,H,L;D	L,L;A(G)(L),L;E	J<<1,L,J;E	K<<1,J,J;X$8192,J,K;a3:D	K,K;y(G)(K),K;N	K,a4;C	l,H;S	a5;a4:E$68,H,H;D	H,H;A(G)(H),H;E	K<<1,H,H;D	H,H;y(G)(H),H;As$16,H,$16,H;a5:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn33047(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;AO$31,K,a0;C	l,H;S	a5;a0:C	32(F),G;E$60,H,J;D	J,J;A(G)(J),J;T	J,K;AU	a1;E$64,H,J;D	J,J;A(G)(J),J;E	K<<1,J,K;S	a3;a1:r$2147483640,K,L;T$4096,L;AA	a2;C	l,H;S	a5;a2:E$64,H,L;D	L,L;A(G)(L),L;E	J<<1,L,J;E	K<<1,J,J;X$8192,J,K;a3:D	K,K;y(G)(K),K;N	K,a4;C	l,H;S	a5;a4:E$68,H,H;D	H,H;A(G)(H),H;E	K<<1,H,H;E$2,H,H;D	H,H;y(G)(H),H;As$16,H,$16,H;X$1,H,H;a5:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn33060(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;E$16,H,J;D	J,J;u(G)(J),J;AO$31,J,a0;E$20,H,J;D	J,J;A(G)(J),J;Z	J,a0;E$4,J,L;D	L,L;A(G)(L),L;N	L,a1;a0:E$4,H,J;D	J,J;A(G)(J),H;D	H,J;A(G)(J),J;E$20,J,J;D	J,J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a5
C	F,m+0(FP)
C(AD),K;P(K)
C	m+0(FP),K
A	40(K),K;Z	K,a3;C	l,F
A F,r0+16(FP)
g(f)
a1:E$4,H,K;D	K,K;A(G)(K),K;E$16,K,K;D	K,K;A(G)(K),K;E$12,H,H;D	H,H;A(G)(H),H;T$0,H;AK	NE,H;E	K,H,H;AO$31,H,a2;C	l,F;S	a3;a2:T	H,L;AZ	a4;C	l,F;a3:
A F,r0+16(FP)
g(f)
a4:E$16,J,K;D	K,K;A(G)(K),K;E	H<<2,K,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);AT$0

TEXT ·Fn33073(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,H,J;D	J,J;A(G)(J),L;E$8,H,M;D	M,M;A(G)(M),Q;T	L,Q;AA	a0;D	H,F;A(G)(F),F;S	a1;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
C	J,80a;C	M,72a;E$10,L,J;A	J,(G)(M);D	H,L;C	L,64a;A(G)(L),H;AV$2,J,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn34279(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),G;C	64a,H;A	F,(G)(H)
A	l1+12(FP),K
C	80a,J;C	72a,M;a1:Z	F,a2;A(G)(J),H;E	H<<2,F,F;D	F,F;A	K,(G)(F);E$1,H,F;A	F,(G)(J)
g(f)
a2:A	l,(G)(M);A	l,(G)(J)
g(f)
a3:
g(f)

TEXT ·Fn33151(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),F;D	L,L;A(F)(L),M;T$0,M;AZ	a3;AQ$1,G;AA	a2;T$16,G;AA	a1;T$17,G;AA	a0;C$1,H;A	H,(F)(L);S	a3;a0:E$16,H,H;D	H,H;A(F)(H),G;AN	K,G,K;A	K,(F)(H)
g(f)
a1:E$16,H,H;D	H,H;A(F)(H),G;BIC	K,G,K;A	K,(F)(H)
g(f)
a2:E$16,H,H;D	H,H;A(F)(H),G;s	G,J,J;r	J,K,K;s	G,K,K;A	K,(F)(H)
g(f)
a3:
g(f)

TEXT ·Fn33181(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;AU	a0;P Hp16(SB);S	ae;a0:C	32(F),M;X$128,L,Q;A	Q,80(F);D	J,U;A(M)(U),U;T$0,U;AZ	aa
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l3+20(FP)
A	L,68a;A	Q,76a;D	K,U;E$4,K,Y;D	Y,Y;X$64,L,K;A	K,72a;A(M)(U),U;A(M)(Y),Y;T$64,L;AA	a4;Z	U,a1;AQ$1,Y;AU	a2;a1:C	·_consts+1504(SB),U;C(M)(U),U;X$8,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1512(SB),U;C(M)(U),U;X$16,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1520(SB),U;C(M)(U),U;X$24,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1528(SB),U;C(M)(U),U;X$32,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1536(SB),U;C(M)(U),U;X$40,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1544(SB),U;C(M)(U),U;X$48,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1552(SB),U;C(M)(U),U;X$56,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1560(SB),U;C(M)(U),U;D	K,Y;C	U,(M)(Y);S	a4;a2:C	·_consts+1568(SB),O;C(M)(O),O;D	K,W;C	O,(M)(W);C	·_consts+1576(SB),O;C(M)(O),O;X$8,L,R;D	R,R;C	O,(M)(R);C	·_consts+1584(SB),O;C(M)(O),O;X$16,L,R;D	R,R;C	O,(M)(R);C	·_consts+1592(SB),O;C(M)(O),O;X$24,L,R;D	R,R;C	O,(M)(R);C	·_consts+1600(SB),O;C(M)(O),O;X$32,L,R;D	R,R;C	O,(M)(R);C	·_consts+1608(SB),O;C(M)(O),O;X$40,L,R;D	R,R;C	O,(M)(R);C	·_consts+1616(SB),O;C(M)(O),O;X$48,L,R;D	R,R;C	O,(M)(R);C	·_consts+1624(SB),O;C(M)(O),O;X$56,L,V;D	V,V;C	O,(M)(V);A	U,(M)(W);AO$31,Y,a3
A	G,l2+16(FP)
C	R,80a;C	U,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),M
A	l0+8(FP),H
A	72a,K
A	l2+16(FP),G
A	l3+20(FP),J
A	68a,L;A	76a,Q;C	80a,R;C	F,Y
C	m+0(FP),F
a3:A	Y,(M)(R);X$60,L,U;D	U,U;T$2,Y;C$-1,O;AF	GE,O,Y,Y;A	Y,(M)(U);a4:D	G,U;E$4,G,Y;D	Y,Y;A(M)(U),U;A(M)(Y),Y;T$128,L;AA	a8;Z	U,a5;AQ$1,Y;AU	a6;a5:C	·_consts+1504(SB),U;C(M)(U),U;X$72,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1512(SB),U;C(M)(U),U;X$80,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1520(SB),U;C(M)(U),U;X$88,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1528(SB),U;C(M)(U),U;X$96,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1536(SB),U;C(M)(U),U;X$104,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1544(SB),U;C(M)(U),U;X$112,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1552(SB),U;C(M)(U),U;X$120,L,Y;D	Y,Y;C	U,(M)(Y);C	·_consts+1560(SB),U;C(M)(U),U;D	Q,Y;C	U,(M)(Y);S	a8;a6:C	·_consts+1568(SB),O;C(M)(O),O;D	Q,W;C	O,(M)(W);C	·_consts+1576(SB),O;C(M)(O),O;X$72,L,R;D	R,R;C	O,(M)(R);C	·_consts+1584(SB),O;C(M)(O),O;X$80,L,R;D	R,R;C	O,(M)(R);C	·_consts+1592(SB),O;C(M)(O),O;X$88,L,R;D	R,R;C	O,(M)(R);C	·_consts+1600(SB),O;C(M)(O),O;X$96,L,R;D	R,R;C	O,(M)(R);C	·_consts+1608(SB),O;C(M)(O),O;X$104,L,R;D	R,R;C	O,(M)(R);C	·_consts+1616(SB),O;C(M)(O),O;X$112,L,R;D	R,R;C	O,(M)(R);C	·_consts+1624(SB),O;C(M)(O),O;X$120,L,V;D	V,V;C	O,(M)(V);A	U,(M)(W);AO$31,Y,a7;C	R,80a;C	U,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),M
A	l0+8(FP),H
A	72a,K
A	l3+20(FP),J
A	68a,L;A	76a,Q;C	80a,R;C	F,Y
C	m+0(FP),F
a7:A	Y,(M)(R);X$124,L,U;D	U,U;T$2,Y;C$-1,O;AF	GE,O,Y,Y;A	Y,(M)(U);a8:D	H,U;A(M)(U),U;E$48,U,U;D	U,U;A(M)(U),M;z	56(F),(U,Y);AC	Y,M;AJ	ad;E	M<<4,U,M;z(M),(M,AD);C	Ty7(SB),U;AC	U,M;v	ac;C(AD),L;C	Q,G;P(L)
C	m+0(FP),L
A	40(L),M;N	M,a9;C	F,H;C	L,F;A	68a,L;S	ab;a9:C	l,F
A F,r0+24(FP)
g(f)
aa:C	l,H;ab:A	L,80(F);C	H,F
A F,r0+24(FP)
g(f)
ac:C	M,F;C	U,H;C	Ty2(SB),K;P	Tsig(SB);ad:P	Tbnd(SB);ae:S	ae

TEXT ·Fn33317(SB),$64-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A l6+32(FP),Q
A l7+36(FP),U
C	32(F),O;D	U,W;A(O)(W),R;T$0,R;AZ	a5;T$12,J;AJ	a4;AS$3,G;AA	a0;C	l,Y;S	a3;a0:A	G,W;C$2748779070,R;Ah	W,R,R;ASR$38,R,V;X	W->63,V,V;C$100,c;AM	V,c,V;T	V,G;AA	a1;C$12,Y;S	a3;a1:ASR$40,R,R;X	W->63,R,W;C$400,R;AM	W,R,W;T	W,G;AA	a2;C	l,Y;S	a3;a2:C$12,Y;a3:E	J,Y,W;C$25843488,R;E	W,R,W;D	W,W;D	H,R;A(O)(R),R;E$20,R,R;D	R,R;A(O)(R),R;z	56(F),(V,c);u(O)(W),O;AC	c,R;AJ	a8;E	R<<4,V,W;z(W),(W,AD);C	Ty11(SB),R;AC	R,W;v	a7
C	F,m+0(FP)
C(AD),W;C	U,Y;C	O,U;P(W)
C	m+0(FP),O
A	40(O),O;Z	O,a6;C	l,F
A F,r0+40(FP)
g(f)
a4:C$1,H;A	H,(O)(W);C	l,F
A F,r0+40(FP)
g(f)
a5:C	l,F;a6:
A F,r0+40(FP)
g(f)
a7:C	W,F;C	R,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn33368(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;C$64,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;A	F,68a;C	32(K),G;D	F,J;C$25880872,L;A	L,(G)(J)
A	l0+8(FP),J
E$4,J,L;D	L,L;C(G)(L),L;E$4,F,M;D	M,M;C	L,(G)(M);E$12,J,L;D	L,L;C(G)(L),L;E$12,F,M;D	M,M;C	L,(G)(M);E$20,F,H;E$20,J,G;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·Fn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	32(G),H
A	l0+8(FP),K
E$56,K,G;D	G,G;A(H)(G),G;A	68a,F;E$56,F,J;D	J,J;A	G,(H)(J);E$60,K,K;D	K,K;j(H)(K),K;E$60,F,G;D	G,G;u	K,(H)(G);E$8,F,K;D	K,K;A(H)(K),K;E$8,K,K;D	K,K;A(H)(K),G;E$1,G,G;A	G,(H)(K);E$16,F,K;D	K,K;A(H)(K),K;E$8,K,K;D	K,K;A(H)(K),G;E$1,G,G;A	G,(H)(K);a2:
A F,r0+16(FP)
g(f)

TEXT ·Fn33384(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;D	J,J;A(L)(J),M;T$0,M;Ag	a0;C	l,Q;S	a2;a0:AW$31,G,a5;N	K,a1;N	G,a5;a1:E$8,H,M;D	M,M;A(L)(M),M;E$44,M,Q;D	Q,Q;A(L)(Q),Q;Z	Q,a4;T	Q,G;Ar	a3;AV$2,Q,G;Z	G,a2;A	Q,68a;E$40,M,J;D	J,J;A(L)(J),J;C	K,H;C	J,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	68a,Q;a2:C	Q,F
A F,r0+24(FP)
g(f)
a3:C$15,H;A	H,(L)(J);C	Q,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)
a5:C$1,H;A	H,(L)(J);C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn33391(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),Q;D	M,U;A(Q)(U),Y;T$0,Y;AZ	a3;T$0,G;C$1,Y;AF	NE,K,Y,O;Z	O,a2;N	J,a0;N	L,a2;a0:AW$31,G,a1;AO$31,L,a5;C	l,L;S	a9;a1:AW$31,L,a5;C	l,G;S	a7;a2:A	Y,(Q)(U);C	l,F
A F,r0+32(FP)
g(f)
a3:C	l,F;a4:
A F,r0+32(FP)
g(f)
a5:
C	F,m+0(FP)
C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn33387(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;Z	Q,a4;C	l,F
A F,r0+32(FP)
g(f)
a6:E$2,G,G;a7:E	K,G,U;D	U,U;y(Q)(U),U;N	U,a6;BD$1,G,$31,G;S	a5;a8:E$2,L,L;a9:E	J,L,U;D	U,U;y(Q)(U),U;N	U,a8;BD$1,L,$31,L;S	a5

TEXT ·Fn33394(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),Q;D	M,U;A(Q)(U),Y;T$0,Y;AZ	a4;T$0,G;C$1,Y;AF	NE,K,Y,O;Z	O,a3;N	J,a0;N	L,a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l3+20(FP)
A	M,l5+28(FP)
AW$31,G,a1;AO$31,L,a2
A	G,l2+16(FP)
C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l3+20(FP),J
A	l5+28(FP),M
A	l2+16(FP),G
C	F,L
C	m+0(FP),F
S	a2;a1:AW$31,L,a2
A	L,l4+24(FP)
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l3+20(FP),J
A	l5+28(FP),M
C	F,G
A	l4+24(FP),L
C	m+0(FP),F
a2:C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn33393(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;Z	Q,a5;C	l,F
A F,r0+32(FP)
g(f)
a3:A	Y,(Q)(U);C	l,F
A F,r0+32(FP)
g(f)
a4:C	l,F;a5:
A F,r0+32(FP)
g(f)

TEXT ·Fn33420(SB),$64-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn32917(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a0;C	l,F
A F,r0+24(FP)
g(f)
a0:C	32(G),H;E$88,F,K;D	K,K;C	l,(H)(K);E$70,F,K;D	K,K;u	l,(H)(K);E$68,F,K;D	K,K;AG	l,(H)(K);D	F,K;C$25881952,G;A	G,(H)(K);E$72,F,K;D	K,K;C	l,(H)(K);E$79,F,K;D	K,K;C	l,(H)(K);E$120,F,K;D	K,K;C	l,(H)(K);E$116,F,K;D	K,K;u	l,(H)(K);E$112,F,K;D	K,K;C$3600000,G;A	G,(H)(K);E$104,F,K;D	K,K;C$4294967297,G;C	G,(H)(K);E$100,F,K;D	K,K;u	l,(H)(K);E$96,F,K;D	K,K
A	l1+12(FP),G
A	G,(H)(K);E$128,F,K;D	K,K;C	l,(H)(K)
A F,r0+24(FP)
g(f)

TEXT ·Fn33644(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$4,K,L;D	L,L;y(J)(L),J;T$31,J;Aa	a0;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2
g(f)
a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C$28248980,H;C F,8a;A H,16a;P ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn33642(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;A	F,100a;C	32(G),K;C	·_consts+1640(SB),J;A(K)(J),H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn37808(SB);A	100a,F;Z	F,a1
C	m+0(FP),Q
C	32(Q),U;C	l,H;S	a4;a1:
C	m+0(FP),F
A	l2+16(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2
g(f)
a2:
g(f)
a3:E$2,H,H;a4:E	F,H,Y;D	Y,Y;y(U)(Y),Y;N	Y,a3
A	l2+16(FP),Y
E$4,Y,O;D	O,O;j(U)(O),W;AO$0,W,a5;C$2,W;AG	W,(U)(O);a5:E$8,Y,W;D	W,W;A(U)(W),W;AG(U)(O),U;q$5,U,$27,O;BD$1,H,$31,M;T$0,U;AF	LT,W,O,G;C	Y,H;C	l,K;C	F,J;C	l,L;C	Q,F;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;N	Q,a2
g(f)

TEXT ·Fn33693(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Q;D	K,U;A(Q)(U),U;T$0,U;Ag	a0;C	l,F;S	a7;a0:E$116,H,U;D	U,U;A(Q)(U),U;N	U,a1;C	l,F;S	a7;a1:E$112,H,Y;D	Y,Y;A(Q)(Y),O;E$108,H,W;D	W,W;A(Q)(W),W;T	O,W;AZ	a2;C	l,F;S	a7;a2:E$1,O,W;A	W,(Q)(Y);AO$31,O,a3;C	l,U;S	a5;a3:E$4,U,Y;D	Y,Y;A(Q)(Y),Y;T	O,Y;AZ	a4;C	l,U;S	a5;a4:E$12,U,U;D	U,U;A(Q)(U),U;E	O<<2,U,U;D	U,U;A(Q)(U),U;a5:E$8,H,Y;D	Y,Y;j(Q)(Y),O;AO$0,O,a6;C$2,O;AG	O,(Q)(Y);a6:
C	F,m+0(FP)
E$4,H,O;A	O,100a;E$12,H,W;D	W,W;A(Q)(W),W;AG(Q)(Y),Q;q$5,Q,$27,Y;T$0,Q;AF	LT,W,Y,G;C	O,H;C	l,K;C	U,J;C	l,L;C$-1,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;N	Q,a8;A	100a,F;a7:
A F,r0+16(FP)
g(f)
a8:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn33709(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),G;A	G,76a;X$16,G,J;A	J,80(F);X$4,G,G;D	G,G;A	l,(K)(G);C$88,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;A	F,84a;C	32(K),G;D	F,J;C$25886648,L;A	L,(G)(J)
A	l0+8(FP),G
E$4,G,G;A	G,80a;E$4,F,H;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·Fn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),J;A	84a,H;E$46,H,L;D	L,L;C	l,(J)(L);E$40,H,L;D	L,L;C	l,(J)(L);E$56,H,L;E$64,H,M;D	M,M;C	l,(J)(M);E$60,H,M;D	M,M;C$1,Q;u	Q,(J)(M);E$72,H,M;D	M,M;C	l,(J)(M);E$84,H,M;D	M,M;C$21814,U;A	U,(J)(M);E$80,H,M;D	M,M;u	Q,(J)(M);D	L,L;C$25886556,M;A	M,(J)(L);A	76a,J;X$4,J,G;A	80a,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn33701(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:A	84a,F;C	J,K;a2:A	76a,H;A	H,80(K)
A F,r0+16(FP)
g(f)

TEXT ·Fn33825(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$376,H,G;D	G,G;A(J)(G),G;E$44,G,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty0(SB),L;AC	L,J;v	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(AD),K;C	G,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),H
A	l1+12(FP),G
D	G,G;A	F,(H)(G);AO$31,F,a1;C$192,H;S	a2;a1:
A	l0+8(FP),G
E$4,G,G;D	G,G;A(H)(G),G;E$8,G,J;D	J,J;A(H)(J),J;D	G,G;A(H)(G),G;q$4,F,$28,L;r$268435454,L,L;E	G,L,G;D	G,G;y(H)(G),G;E	G<<4,J,G;r$31,F,J;E	J<<2,G,G;D	G,G;A(H)(G),H;a2:A	80(K),G;E$32,G,G;A	G,80(K);C	H,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn33834(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$380,H,G;D	G,G;A(J)(G),G;T$1,G;AZ	a1;E$376,H,G;D	G,G;A(J)(G),H;E$24,H,G;D	G,G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty1(SB),J;AC	J,G;v	a5
C	F,m+0(FP)
C(AD),G;C$1,K;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a4;C	l,F
A F,r0+16(FP)
g(f)
a1:E$388,H,K;D	K,K;A(J)(K),K;T$2,G;AA	a3;Z	K,a2;E$392,H,H;D	H,H;A(J)(H),K;S	a3;a2:E$384,H,H;D	H,H;A(J)(H),H;C	F,G;C	H,F;S	a4;a3:C	F,G;C	K,F;a4:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:AT$0;S	a7

TEXT ·Fn33878(SB),$112-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;A	80(F),M;X$80,M,Q;A	Q,80(F);D	J,Q;A(L)(Q),U;T$0,U;AZ	ae;N	K,a0;N	G,ad;a0:
C	F,m+0(FP)
A	M,72a;X$68,M,Q;D	Q,Q;A	K,(L)(Q);X$64,M,K;A	K,80a;X$60,M,U;D	U,U;C$8,Y;AG	Y,(L)(U);D	K,Y;C$26254004,O;A	O,(L)(Y);X$68,M,Y;D	Y,Y;A(L)(Y),Y;N	Y,a1;C$2,Y;AG	Y,(L)(U);S	aa;a1:AQ$1,G;Ar	a5;AK	EQ,O;q$31,G,$1,W;T$0,W;AK	EQ,R;AS	O,R;v	a5;AQ$1,G;Z	W,a2;v	a4;a2:AA	a3;C$8,O;S	a7;a3:
A	H,l0+8(FP)
A	J,l3+20(FP)
C	Q,96a;A	W,84a;C	U,88a;A	Y,76a;C	Y,H;C F,8a;A H,16a;P ·gcasmFwdFn35766(SB);A 24a,F
C	m+0(FP),K
C	32(K),L;C	88a,G;y(L)(G),J
A	l0+8(FP),H
A	80a,K;A	72a,M;C	96a,Q;C	G,U;A	76a,Y;D	84a,W;C	F,G;C	J,O
C	m+0(FP),F
A	l3+20(FP),J
S	a7;a4:E	G<<1,Y,O;D	O,O;y(L)(O),O;Z	O,a6;a5:C$1,Y;AG	Y,(L)(U);X$52,M,U;D	U,U;C	l,(L)(U);S	aa;a6:C$8,O;a7:T$1023,G;AZ	a8;r$31,O,O;AN	G<<5,O,O;T$0,W;S	a9;a8:X$56,M,R;D	R,R;A	G,(L)(R);AN$-32,O,O;T$0,W;a9:AK	NE,W;X$48,M,R;D	R,R;A	Y,(L)(R);AG	O,(L)(U);X$52,M,U;D	U,U;E	G,W,Y;A	Y,(L)(U);aa:A(L)(Q),Q;X$72,M,M;D	M,M;A	Q,(L)(M);C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn33063(SB)
C	m+0(FP),F
A	40(F),J;N	J,ab;A	80a,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,ac;ab:
g(f)
ac:C	K,F;A	72a,M;S	ae;ad:C$1,H;A	H,(L)(Q);ae:A	M,80(F)
g(f)

TEXT ·Fn33889(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,H,J;D	J,J;A(G)(J),J;T	J,K;Ar	a0;C$-1,L;S	a1;a0:D	H,H;A(G)(H),H;E	K<<1,H,L;D	L,L;y(G)(L),L;r$64512,L,M;C$55296,Q;T	Q,M;v	a1;E$1,K,K;T	K,J;AA	a1;E	K<<1,H,H;D	H,H;y(G)(H),H;r$64512,H,K;C$56320,G;T	G,K;v	a1;E	L<<10,H,H;C$56613888,K;X	K,H,L;a1:C	L,F
A F,r0+16(FP)
g(f)

TEXT ·Fn33908(SB),$64-12
I
C m+0(FP),F
C	32(F),K;C	·_consts+1648(SB),G;A(K)(G),H;Z	H,a4;E$16,H,G;D	G,G;A(K)(G),J;X$1,J,L;A	L,(K)(G);T$1,J;v	a3
C	F,m+0(FP)
A	H,52a;E$4,H,G;D	G,G;j(K)(G),G;Z	G,a0;D	H,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,H;a0:D	H,G;A	l,(K)(G);E$8,H,G;D	G,G;A(K)(G),K;Z	K,a1;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn35230(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	52a,H;a1:C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;S	a3;a2:C	l,F
A F,r0+8(FP)
g(f)
a3:C	·_consts+1656(SB),H;A	l,(K)(H);C	·_consts+1648(SB),H;A	l,(K)(H);a4:C$1,F
A F,r0+8(FP)
g(f)

TEXT ·Fn33956(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$388,H,G;D	G,G;A(K)(G),G;T$3,G;v	a3;E$380,H,G;D	G,G;A(K)(G),J;E$412,H,L;D	L,L;A(K)(L),L;E$408,H,M;D	M,M;AG(K)(M),M;q$5,M,$27,Q;T$0,M;AF	LT,L,Q,L;T	J,L;Af	a2;E$420,H,L;D	L,L;A(K)(L),L;AO$1,M,a0;E$410,H,L;a0:E	J<<1,L,H;D	H,H;y(K)(H),H;r$64512,H,L;C$56320,M;T	M,L;v	a1;E$1,J,J;A	J,(K)(G);a1:C	H,F
A F,r0+16(FP)
g(f)
a2:C$65535,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn34030(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),M;X$16,M,Q;A	Q,80(F);E$4,K,Q;D	Q,Q;y(L)(Q),U;C	U,Y;AO$0,Y,a0;j(L)(Q),U;AO$0,U,a1;C$2,U;AG	U,(L)(Q);S	a1;a0:E$8,K,Y;D	Y,Y;A(L)(Y),Y;AG	U,U;q$5,U,$27,O;T$0,U;AF	LT,Y,O,Y;Z	Y,a1;r$30,U,U;AG	U,(L)(Q);a1:
C	F,m+0(FP)
A	K,l1+12(FP)
A	M,68a;X$2,M,Q;D	Q,Q;C$36,U;AG	U,(L)(Q);X$2,M,L;C	K,H;C	L,K;C	l,G;C$1,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn35502(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a2;C	32(F),L
A	l0+8(FP),M
E$80,M,M;D	M,M;A(L)(M),K
A	l1+12(FP),H
C$10,G;C$1,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn35833(SB)
C	m+0(FP),L
A	40(L),M;Z	M,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:A	68a,H;A	H,80(L)
A	l1+12(FP),F
A F,r0+24(FP)
g(f)

TEXT ·Fn34031(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),M;X$16,M,Q;A	Q,80(F);E$4,K,Q;D	Q,Q;y(L)(Q),U;C	U,Y;AO$0,Y,a0;j(L)(Q),U;AO$0,U,a1;C$2,U;AG	U,(L)(Q);S	a1;a0:E$8,K,Y;D	Y,Y;A(L)(Y),Y;AG	U,U;q$5,U,$27,O;T$0,U;AF	LT,Y,O,Y;Z	Y,a1;r$30,U,U;AG	U,(L)(Q);a1:
C	F,m+0(FP)
A	K,l1+12(FP)
A	M,68a;X$2,M,Q;D	Q,Q;C$36,U;AG	U,(L)(Q);X$2,M,L;C	K,H;C	L,K;C	l,G;C$1,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn35502(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a2;C	32(F),L
A	l0+8(FP),M
E$72,M,M;D	M,M;A(L)(M),K
A	l1+12(FP),H
C$10,G;C$1,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn35833(SB)
C	m+0(FP),L
A	40(L),M;Z	M,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:A	68a,H;A	H,80(L)
A	l1+12(FP),F
A F,r0+24(FP)
g(f)

TEXT ·Fn34050(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25890900,L;A	L,(J)(G);X$4,H,G;A	G,36a;D	G,L;C$25890852,M;A	M,(J)(L);E$4,H,L;D	L,L;A(J)(L),L;Z	L,a1;D	L,M;A(J)(M),M;E$4,M,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a8;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a7
A	H,l0+8(FP)
C(AD),K;C	L,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),J
A	l0+8(FP),H
A	36a,G;a1:E$8,H,L;D	L,L;A(J)(L),H;Z	H,a4;D	H,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a6;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a5;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	K,F;A	36a,G;a4:A	80(F),H;E$32,H,H;A	H,80(F);C	G,F
A F,r0+16(FP)
g(f)
a5:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn34052(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25890900,L;A	L,(J)(G);X$4,H,G;A	G,52a;D	G,L;C$25890852,M;A	M,(J)(L);E$4,H,L;D	L,L;A(J)(L),L;Z	L,a1;D	L,M;A(J)(M),M;E$4,M,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	a8;E	J<<4,M,J;z(J),(J,AD);C	Ty3(SB),M;AC	M,J;v	a7
A	H,l0+8(FP)
C(AD),K;C	L,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),J
A	l0+8(FP),H
A	52a,G;a1:E$8,H,L;D	L,L;A(J)(L),H;Z	H,a2;D	H,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a6;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a5;C(AD),K;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	52a,G;a2:C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:
g(f)
a4:A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a5:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn34053(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;X	G,K,G;T$65536,G;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
X$32,K,K;A	K,80(F);C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;Z	F,a3;C	32(K),G;E$4,F,J;D	J,J;C$25890900,L;A	L,(G)(J);D	F,J;C$25890852,L;A	L,(G)(J)
A	l0+8(FP),J
E$8,J,L;D	L,L;A(G)(L),H;D	H,L;A(G)(L),L;E$12,L,L;D	L,L;A(G)(L),G;z	56(K),(L,M);AC	M,G;AJ	a8;E	G<<4,L,G;z(G),(G,AD);C	Ty0(SB),L;AC	L,G;v	a7;A	F,68a;C(AD),G;C	K,F;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G;A	68a,J;E$8,J,L;D	L,L;A	F,(G)(L)
A	l0+8(FP),L
E$12,L,L;D	L,L;A(G)(L),H;D	H,L;A(G)(L),L;E$12,L,L;D	L,L;A(G)(L),G;z	56(K),(L,M);AC	M,G;AJ	a6;E	G<<4,L,G;z(G),(F,AD);C	Ty0(SB),G;AC	G,F;v	a5;C(AD),G;C	K,F;P(G)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(K),H;A	68a,G;E$12,G,J;D	J,J;A	F,(H)(J);S	a4;a3:C	F,G;a4:A	80(K),H;E$32,H,H;A	H,80(K);C	G,F
A F,r0+16(FP)
g(f)
a5:C	G,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn34124(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;X	G,K,G;T$65536,G;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;X$32,K,K;A	K,80(F);D	H,K;C$25892712,J;A	J,(G)(K);E$84,H,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l0+8(FP),H
E$80,H,J;D	J,J;A(G)(J),J;Z	J,a1;D	J,L;A(G)(L),L;E$4,L,L;D	L,L;A(G)(L),G;z	56(F),(L,M);AC	M,G;AJ	a8;E	G<<4,L,G;z(G),(G,AD);C	Ty3(SB),L;AC	L,G;v	a7;C(AD),K;C	J,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l0+8(FP),H
a1:E$76,H,J;D	J,J;A(G)(J),J;Z	J,a2;D	J,L;A(G)(L),L;E$4,L,L;D	L,L;A(G)(L),G;z	56(F),(L,M);AC	M,G;AJ	a6;E	G<<4,L,G;z(G),(G,AD);C	Ty3(SB),L;AC	L,G;v	a5;C(AD),K;C	J,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a2:C F,8a;A H,16a;P ·gcasmFwdFn34167(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:
g(f)
a4:A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a5:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn34132(SB),$96-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;AU	a0;P Hp16(SB);S	a5;a0:C	32(F),M;X$64,L,J;A	J,80(F);X$60,L,Q;D	Q,Q;C$2,U;AG	U,(M)(Q);D	J,Q;C$26254004,U;A	U,(M)(Q);E$8,G,Q;D	Q,Q;E$12,G,U;D	U,U;D	K,Y;A(M)(Y),Y;E$16,Y,Y;D	Y,Y;A(M)(Y),Y;z	56(F),(O,W);A(M)(Q),R;A(M)(U),M;AC	W,Y;AJ	a4;E	Y<<4,O,Y;z(Y),(Y,AD);C	Ty14(SB),H;AC	H,Y;v	a3
C	F,m+0(FP)
A	G,l2+16(FP)
A	L,64a;A	J,68a;C	Q,80a;C	U,72a;C(AD),L;C	K,H;C	R,K;C	M,G;P(L)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),K;C	72a,G;A(K)(G),J;C	80a,L;A(K)(L),L;A	L,(K)(G)
A	l2+16(FP),G
E$4,G,G;D	G,G;A(K)(G),M;X	J,L,J;E	M,J,J;A	J,(K)(G);A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:A	64a,F;A	F,80(K)
g(f)
a3:C	Y,F;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:AT$0;S	a5

TEXT ·Fn34348(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),M;D	J,Q;A(M)(Q),Q;T$0,Q;AZ	a4;E$4,G,Q;D	Q,Q;j(M)(Q),Q;Z	Q,a4;T$1,Q;AA	a1;T$2,Q;AA	a0;P Hp16(SB);S	ad;a0:E$28,G,Q;D	Q,Q;A(M)(Q),Q;E$4,Q,Q;D	Q,Q;A(M)(Q),Q;N	Q,a2;C$9844351,Q;S	a2;a1:E$19,G,Q;a2:D	Q,Q;j(M)(Q),Q;Z	Q,a4
C	F,m+0(FP)
C	J,L;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn34454(SB)
C	m+0(FP),M
A	40(M),M;Z	M,a3
g(f)
a3:
g(f)
a4:E$12,H,F;D	F,F;A	l,(M)(F);E$8,H,F;D	F,F;C$9844351,K;A	K,(M)(F);E$4,H,F;D	F,F;A	K,(M)(F);D	H,F;C$9005765,K;A	K,(M)(F);C	·_consts+1664(SB),F;u(M)(F),F;C	F,K;X$48,K,G;r$255,G,G;T$9,G;Aa	a8;C	·_consts+1672(SB),K;u(M)(K),K;X$58,K,G;r$255,G,G;T$246,G;AJ	a5;C	l,F;S	ac;a5:C	·_consts+1680(SB),G;u(M)(G),G;X$58,G,J;r$255,J,J;T$246,J;AJ	a6;C	l,F;S	ac;a6:C	·_consts+1688(SB),J;j(M)(J),J;Z	J,a7;C	l,F;S	ac;a7:At$1,F,$8,F;E	F<<2,F,F;E	K,F,F;E	F,F,F;E	F<<2,F,F;E	G,F,F;C$5327,K;X	K,F,F;S	ac;a8:X$65,K,F;T$25,F;Af	a9;C	l,F;S	ac;a9:C	·_consts+1672(SB),F;u(M)(F),F;X$65,F,G;T$25,G;Af	aa;C	l,F;S	ac;aa:C	·_consts+1680(SB),G;j(M)(G),G;Z	G,ab;C	l,F;S	ac;ab:C$26,G;AL	G,F,K,F;X$754,F,F;ac:E$20,H,K;D	K,K;C$7,G;C	G,(M)(K);E$16,H,H;D	H,H;A	F,(M)(H)
g(f)
ad:S	ad

TEXT ·Fn34356(SB),$80-12
I
C m+0(FP),F
C	32(F),K;C	·_consts+1696(SB),G;A(K)(G),G;Z	G,a0
C	F,m+0(FP)
X$4,G,H;D	H,J;A(K)(J),K;Z	K,a1;A	G,68a;A	H,60a;AV$2,K,K;E	K<<3,K,K;E	G,K,K;X$36,K,K;S	a4;a0:C	·_consts+1704(SB),H;A	l,(K)(H);C	·_consts+1712(SB),H;A	l,(K)(H);C$1,F
A F,r0+8(FP)
g(f)
a1:C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;C	·_consts+1696(SB),H;A	l,(K)(H);S	a0;a2:C	l,F
A F,r0+8(FP)
g(f)
a3:A	64a,J;X$36,J,J;C	K,F;C	J,K;a4:A	K,64a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;A	68a,G;T	G,F;v	a3;C	K,F;A	60a,H;S	a1

TEXT ·Fn34402(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,J;C$25897020,L;A	L,(G)(J);E$4,H,J;D	J,L;u	l,(G)(L);E$4,K,M;D	M,Q;j(G)(Q),U;Z	U,a3;T$1,U;AA	a2;T$2,U;AA	a0;P Hp16(SB);S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,H;C	M,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn34388(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1
A	l0+8(FP),H
S	a3;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:E$28,K,J;D	J,J;C(G)(J),J;E$28,H,M;D	M,M;C	J,(G)(M);E$20,K,J;D	J,J;C(G)(J),J;E$20,H,M;D	M,M;C	J,(G)(M);E$12,K,K;D	K,K;C(G)(K),K;E$12,H,J;D	J,J;C	K,(G)(J);C(G)(Q),K;C	K,(G)(L);a3:C	H,F
A F,r0+16(FP)
g(f)
a4:S	a4

TEXT ·Fn3442(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C	l,H;C F,8a;A H,16a;P ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K
A	l0+8(FP),G
E$28,G,G;D	G,G;A(K)(G),K;Z	K,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
g(f)
a0:C$124,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,a1;A	F,100a;A	80(K),G;A	G,92a;X$16,G,G;A	G,80(K);C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn34213(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;A	F,96a;C	32(K),L;E$116,F,M;D	M,M;C$4294967295,Q;C	Q,(L)(M);D	F,M;C$21352072,Q;A	Q,(L)(M);A	92a,M;X$4,M,Q;D	Q,Q;A	l,(L)(Q);X$4,M,J;C	K,F;C	l,H;C	l,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;A J,32a;P ·gcasmFwdFn35804(SB);A 40a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;C	32(L),J;A	96a,M;E$112,M,M;D	M,M;A	F,(J)(M);A	92a,J;A	J,80(L);A	100a,F;C	L,K;a1:
A	l1+12(FP),H
C$1,G;C	F,J;C	K,F;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn3422(SB)
C	m+0(FP),J
A	40(J),J;Z	J,a3;a2:
g(f)
a3:
g(f)

TEXT ·Fn34434(SB),$64-12
I
C m+0(FP),F
C	32(F),K;C	·_consts+1720(SB),G;A	l,(K)(G);C	·_consts+1728(SB),G;A(K)(G),G;Z	G,a3
C	F,m+0(FP)
A	G,52a;E$24,G,J;D	J,J;A(K)(J),H;Z	H,a1;E$8,H,J;D	J,J;j(K)(J),J;Z	J,a0;A	H,48a;D	H,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	48a,H;a0:C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,G;a1:E$20,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,G;E$16,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,G;E$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,G;E$8,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,G;E$4,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	52a,H;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	l,F
A F,r0+8(FP)
g(f)
a3:C$1,F
A F,r0+8(FP)
g(f)

TEXT ·Fn34450(SB),$80-12
I
C m+0(FP),F
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a7;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);C	·_consts+1736(SB),G;A(J)(G),H;Z	H,a1;C F,8a;A H,16a;P ·gcasmFwdFn34449(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),J;a1:C	·_consts+1736(SB),G;A	l,(J)(G);C	·_consts+1744(SB),G;A(J)(G),H;Z	H,a2;D	H,G;A(J)(G),G;E$4,G,G;D	G,G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),J;AC	J,G;v	a5;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),J;S	a3;a2:C	F,K;a3:C	·_consts+1752(SB),H;A	l,(J)(H);C	·_consts+1744(SB),H;A	l,(J)(H);A	80(K),H;E$32,H,H;A	H,80(K);C$1,F
A F,r0+8(FP)
g(f)
a4:C	l,F
A F,r0+8(FP)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn34469(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$12,H,J;D	J,J;A(G)(J),L;Z	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,48a;C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G
A	l0+8(FP),H
A	l1+12(FP),K
C	48a,J;a0:D	K,L;C(G)(L),M;D	H,Q;C	M,(G)(Q);E$8,K,M;D	M,M;A(G)(M),M;E$8,H,Q;D	Q,Q;A	M,(G)(Q);E$16,K,M;D	M,M;A(G)(M),M;E$16,H,Q;D	Q,Q;A	M,(G)(Q);E$12,K,M;D	M,M;E$20,K,Q;D	Q,Q;E$20,H,U;D	U,U;A(G)(M),Y;A	Y,(G)(J);C(G)(Q),J;C	J,(G)(U);Z	Y,a1;E$24,K,J;D	J,J;A	l,(G)(J);A	l,(G)(M);C$9844351,J;A	J,(G)(L);E$4,K,K;D	K,K;A	J,(G)(K);a1:C	H,F
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn34513(SB),$112-32
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),U;A	96(F),Y;X	Y,U,Y;T$65536,Y;AU	a0;P Hp16(SB);S	a7;a0:C	32(F),Y;X$32,U,U;A	U,80(F);D	M,U;A(Y)(U),U;T$0,U;AZ	a3;AW$13,K,a1;Z	L,a1;E$16,L,U;D	U,U;C	l,(Y)(U);E$8,L,U;D	U,U;C	l,(Y)(U);a1:
C	F,m+0(FP)
A	J,l3+20(FP)
E$4,H,U;D	U,U;A(Y)(U),H;D	G,U;A(Y)(U),U;E$4,G,O;D	O,O;A(Y)(O),Y;E	Y,U,Y;C	U,G;C	M,Q;C	L,M;C	J,L;C	Y,J;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;A Q,40a;P ·gcasmFwdFn34564(SB);A 48a,F
C	m+0(FP),F
A	40(F),U;N	U,a2;C	32(F),G
A	l3+20(FP),H
D	H,J;A(G)(J),J;E$16,J,J;D	J,J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),J;AC	J,G;v	a5;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a2:
g(f)
a3:C	F,K;a4:A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn34543(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),J;E$4,H,L;D	L,L;C	L,64a;A	G,(J)(L);D	H,L;A	K,(J)(L);C	G,H;C$8,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35525(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a1;C	32(G),H
A	l0+8(FP),K
E$16,K,G;D	G,G;A	F,(H)(G);E$12,K,G;D	G,G;A	F,(H)(G);E$8,K,G;D	G,G;A	F,(H)(G);C	64a,G;A(H)(G),G;E$12,G,J;D	J,J;A(H)(J),J;E$4,G,G;D	G,G;y(H)(G),G;E$24,K,L;D	L,L;u	l,(H)(L);r$2,G,G;E$20,K,K;D	K,K;T$0,G;C$29,G;AF	NE,G,J,G;A	G,(H)(K);N	F,a0
A	l3+20(FP),F
D	F,F;A(H)(F),K;T$0,K;AZ	a0;C$7,K;A	K,(H)(F);a0:
g(f)
a1:
g(f)

TEXT ·Fn34627(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25984512,L;A	L,(J)(G);E$156,H,G;D	G,G;A(J)(G),G;Z	G,a1;A	G,68a;D	G,K;A(J)(K),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;A	68a,G;E$144,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35641(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),J
A	l0+8(FP),H
a1:E$160,H,G;D	G,G;A(J)(G),G;Z	G,a2;D	G,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a4;C(AD),K;C	G,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a2:C F,8a;A H,16a;P ·gcasmFwdFn34601(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	80(K),H;E$32,H,H;A	H,80(K)
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:S	a6

TEXT ·Fn34628(SB),$80-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;X$32,G,G;A	G,80(F);D	H,G;C$25984512,L;A	L,(J)(G);E$156,H,G;D	G,G;A(J)(G),G;Z	G,a1;A	G,68a;D	G,K;A(J)(K),H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;A	68a,G;E$144,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35641(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),J
A	l0+8(FP),H
a1:E$160,H,G;D	G,G;A(J)(G),G;Z	G,a2;D	G,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty3(SB),L;AC	L,J;v	a4;C(AD),K;C	G,H;P(K)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a2:C F,8a;A H,16a;P ·gcasmFwdFn34601(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;N	G,a3;A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a3:
g(f)
a4:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:S	a6

TEXT ·Fn34685(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$224,H,G;D	G,G;A(K)(G),G;N	G,a5;C	·_consts+1760(SB),G;A(K)(G),G;T$2,G;AA	a4
C	F,m+0(FP)
C$28250368,H;C F,8a;A H,16a;P ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a0;C	32(K),K;S	a4;a0:C	K,F;C$64,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;Z	F,a1;E$4,F,J;D	J,J;C$2,L;AG	L,(G)(J);D	F,J;C$26254004,L;A	L,(G)(J);a1:C	·_consts+1768(SB),J;A	F,(G)(J);C	K,F;C$3,H;C$22504,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn34999(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C$28250368,H;C F,8a;A H,16a;P ·gcasmFwdFn35371(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	32(K),K;a4:C	·_consts+1768(SB),H;A(K)(H),F
A F,r0+16(FP)
g(f)
a5:E$36,G,F
A F,r0+16(FP)
g(f)

TEXT ·Fn3474(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$112,H,G;D	G,G;C	G,80a;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn35791(SB);C 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	F,72a;C	32(K),G;C	80a,J;A(G)(J),H;E$32,H,J;D	J,J;C(G)(J),J;A	F,L;X	J,L,J;AW$63,J,a0;E$28,H,M;D	M,M;A(G)(M),M;AC	J,M;Ag	a0;E$48,H,M;D	M,M;A(G)(M),M;E	J<<1,M,M;D	M,M;y(G)(M),M;C$56319,Q;T	Q,M;Af	a2;a0:C	K,F;C	L,K;C F,8a;A H,16a;C K,24a;P ·gcasmFwdFn35793(SB)
C	m+0(FP),G
A	40(G),J;N	J,a1;C	32(G),G;C	72a,F;S	a3;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:E$40,H,H;D	H,H;A	J,(G)(H);a3:
A	l0+8(FP),H
E$116,H,H;D	H,H;C$-1,K;A	K,(G)(H)
A F,r0+16(FP)
g(f)

TEXT ·Fn34802(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;C F,8a;P ·gcasmFwdFn34393(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,ab;A	F,60a;C	H,F;C$28250452,H;C F,8a;A H,16a;P ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;N	K,ab;C	32(F),G
A	l0+8(FP),J
E$96,J,L;D	L,L;j(G)(L),L;N	L,a0;C$9844351,L;S	a2;a0:T$1,L;v	a1;E$111,J,L;S	a2;a1:T$2,L;v	aa;E$120,J,M;D	M,M;A(G)(M),M;E$4,M,M;D	M,M;A(G)(M),M;T$0,M;C$9844351,Q;AF	NE,M,Q,L;a2:A	60a,M;E$4,M,Q;D	Q,Q;j(G)(Q),Q;Z	Q,a4;T$1,Q;AA	a3;T$2,Q;v	aa;E$28,M,Q;D	Q,Q;A(G)(Q),Q;E$4,Q,Q;D	Q,Q;A(G)(Q),G;T$0,G;C$9844351,Q;AF	NE,G,Q,G;S	a5;a3:E$19,M,G;S	a5;a4:C$9844351,G;a5:C	L,H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;N	F,a6
C	m+0(FP),F
C	32(F),K;S	a9;a6:
A	l0+8(FP),G
E$92,G,H
C	m+0(FP),F
A	60a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn34404(SB)
C	m+0(FP),F
A	40(F),G;N	G,ab
A	l0+8(FP),G
E$128,G,K;A	60a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn34463(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,ab;C	32(F),K
A	l0+8(FP),G
E$80,G,J;D	J,J;A(K)(J),H;Z	H,a8;C	J,64a;D	H,L;A(K)(L),K;Z	K,a7;A	H,56a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;N	K,ab;A	56a,H;a7:C F,8a;A H,16a;P ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,ab;C	32(F),K
A	l0+8(FP),G
C	64a,J;a8:A	l,(K)(J);a9:C	·_consts+1776(SB),G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn37808(SB)
A	l0+8(FP),K
E$128,K,F
A F,r0+16(FP)
g(f)
aa:P Hp16(SB);S	ac;ab:C	l,F
A F,r0+16(FP)
g(f)
ac:S	ac

TEXT ·Fn34836(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C$152,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;A	F,68a;C	32(K),G;E$24,F,J;D	J,J;C	l,(G)(J);E$20,F,J;D	J,J;u	l,(G)(J);E$12,F,J;D	J,J;C$4294967321,L;C	L,(G)(J);E$32,F,J;D	J,J;C	l,(G)(J);E$40,F,J;D	J,J;C	l,(G)(J);E$48,F,J;D	J,J;C$4785074604081152,L;C	L,(G)(J);E$8,F,J;D	J,J;E$52,F,L;A	L,(G)(J);E$4,F,J;D	J,J;C$26253776,L;A	L,(G)(J);D	F,J;C$26253720,L;A	L,(G)(J);C	·_consts+1784(SB),J
A	l0+8(FP),L
E	L<<2,J,J;D	J,J;A(G)(J),G;T$0,G;C$28250520,J;AF	NE,G,J,G;C	F,H;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn35434(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;C	·_consts+1784(SB),J
A	l1+12(FP),L
E	L<<2,J,J;D	J,J;A(G)(J),G;T$0,G;C$28250520,J;AF	NE,G,J,K;A	68a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn35434(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;C	·_consts+1792(SB),J;A(G)(J),G;T$0,G;C$28250520,J;AF	NE,G,J,K;A	68a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn35434(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn35455(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:A	68a,F;a2:
A F,r0+16(FP)
g(f)

TEXT ·Fn34856(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T	H,K;AA	a5;C	32(F),G;D	H,J;A(G)(J),J;X$4,J,J;D	J,J;A(G)(J),J;E$4,J,J;D	J,J;A(G)(J),J;D	K,L;A(G)(L),L;X$4,L,L;D	L,L;A(G)(L),L;E$4,L,L;D	L,L;A(G)(L),L;T	J,L;AA	a0;C	l,H;S	a4;a0:E$4,H,J;D	J,J;A(G)(J),J;E$4,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a1;C	l,H;S	a4;a1:E$12,H,J;D	J,J;j(G)(J),J;E$12,K,L;D	L,L;j(G)(L),L;T	J,L;AA	a2;C	l,H;S	a4;a2:Z	J,a3;E$16,H,J;D	J,J;A(G)(J),J;E$16,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a3;C	l,H;S	a4;a3:E$20,H,H;D	H,H;A(G)(H),H;E$20,K,K;D	K,K;A(G)(K),K;T	H,K;AK	EQ,H;a4:C	H,F
A F,r0+16(FP)
g(f)
a5:C$1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn34945(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C	K,G;C	l,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn34946(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),K
A	l1+12(FP),G
D	G,G;A(K)(G),K;T$0,K;Ag	a0;C	l,F;S	a3;a0:C	G,64a;C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	l,F
A F,r0+16(FP)
g(f)
a2:C	32(K),H;Z	F,a4;E$12,F,K;D	K,K;C$-1,G;A	G,(H)(K)
A	l0+8(FP),K
E$84,K,G;D	G,G;A(H)(G),J;D	F,L;A	J,(H)(L);E$88,K,L;D	L,L;A(H)(L),L;C	l,(H)(G);E$92,K,K;D	K,K;A(H)(K),K;X	K,L,K;E	K<<1,J,K;E$8,F,G;D	G,G;A	K,(H)(G);E$4,F,G;D	G,G;A	K,(H)(G);a3:
A F,r0+16(FP)
g(f)
a4:C	64a,K;C$7,G;A	G,(H)(K);C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn34974(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T	H,K;AA	a6;C	32(F),G;D	H,J;A(G)(J),J;X$4,J,J;D	J,J;A(G)(J),J;E$4,J,J;D	J,J;A(G)(J),J;D	K,L;A(G)(L),L;X$4,L,L;D	L,L;A(G)(L),L;E$4,L,L;D	L,L;A(G)(L),L;T	J,L;AA	a0;C	l,H;S	a5;a0:E$20,H,J;D	J,J;A(G)(J),J;E$20,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a1;C	l,H;S	a5;a1:E$4,H,J;D	J,J;A(G)(J),J;E$4,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a2;C	l,H;S	a5;a2:E$8,H,J;D	J,J;A(G)(J),J;E$8,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a3;C	l,H;S	a5;a3:E$12,H,J;D	J,J;A(G)(J),J;E$12,K,L;D	L,L;A(G)(L),L;T	J,L;AA	a4;C	l,H;S	a5;a4:E$16,H,H;D	H,H;A(G)(H),H;E$16,K,K;D	K,K;A(G)(K),K;T	H,K;AK	EQ,H;a5:C	H,F
A F,r0+16(FP)
g(f)
a6:C$1,F
A F,r0+16(FP)
g(f)

TEXT ·Fn34995(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;N	G,a0;E$12,H,G;D	G,G;A(J)(G),G;E	K,G,K;S	a2;a0:T$1,G;v	a1;E$8,H,G;D	G,G;A(J)(G),G;E	G,K,K;S	a2;a1:T$2,G;v	a3;E$16,H,G;D	G,G;A(J)(G),G;E	K,G,K;a2:E$8,H,G;D	G,G;A	K,(J)(G);S	a4;a3:E$8,H,G;D	G,G;A(J)(G),K;a4:E$12,H,G;D	G,G;A(J)(G),G;T	G,K;Ar	a5;E$16,H,G;D	G,G;A(J)(G),G;T	G,K;Ag	a6;a5:E$8,H,H;D	H,H;A	G,(J)(H);C	G,K;a6:C	K,F
A F,r0+24(FP)
g(f)

TEXT ·Fn350(SB),$112-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;D	H,J;j(K)(J),K;X$9,K,J;T$5,J;Aq	a9;T$32,K;AA	a9
C	F,m+0(FP)
C	G,96a;A	H,84a;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,80a
C	m+0(FP),F
C$9008724,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	84a,J;C$9008724,L;T	L,J;AA	a0;A	80a,L;T	L,F;AF	HI,L,F,M;T$2,M;C$2,Q;AF	HI,Q,M,M;Z	M,am;C$9008724,H;S	ao;a0:C	l,F;a1:Z	F,a8;C	96a,J;A(G)(J),H;A	H,64a;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a
C	m+0(FP),F
C$9000166,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	64a,J;C$9000166,L;T	L,J;AA	a2;A	76a,L;T	L,F;AF	HI,L,F,M;T$2,M;C$2,Q;AF	HI,Q,M,M;Z	M,ai;C$9000166,H;S	ak;a2:C	l,F;a3:Z	F,a8;C	96a,J;A(G)(J),H;A	H,92a;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,72a
C	m+0(FP),F
C$8465723,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	92a,J;C$8465723,L;T	L,J;AA	a4;A	72a,L;T	L,F;AF	HI,L,F,M;T$2,M;C$2,Q;AF	HI,Q,M,M;Z	M,ae;C$8465723,H;S	ag;a4:C	l,F;a5:Z	F,a8;C	96a,J;A(G)(J),H;A	H,88a;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C$8828291,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;A	88a,G;C$8828291,J;T	J,G;AA	a6;A	68a,H;T	H,F;AF	HI,H,F,J;T$2,J;C$2,L;AF	HI,L,J,J;Z	J,aa;C$8828291,M;S	ac;a6:C	l,F;a7:N	F,a9;C	K,G;a8:C	96a,F;A(G)(F),H;E$2,H,H;A	H,(G)(F);a9:
g(f)
aa:T$2,H;AF	HI,L,H,H;T$2,F;AF	HI,L,F,G;X	G,H,F;S	a7;ab:X$1,J,J;E$1,G,G;E$1,M,M;ac:D	G,Q;j(K)(Q),Q;C	·_consts+16(SB),U;E	Q,U,Q;D	Q,Q;j(K)(Q),Q;D	M,Y;j(K)(Y),Y;E	U,Y,U;D	U,U;j(K)(U),U;T	Q,U;v	ad;T$1,J;v	ab;S	aa;ad:X	U,Q,F;S	a7;ae:T$2,L;AF	HI,Q,L,J;T$2,F;AF	HI,Q,F,L;X	L,J,F;S	a5;af:X$1,M,M;E$1,J,J;E$1,H,H;ag:D	J,U;j(G)(U),U;C	·_consts+16(SB),Y;E	U,Y,U;D	U,U;j(G)(U),U;D	H,O;j(G)(O),O;E	Y,O,Y;D	Y,Y;j(G)(Y),Y;T	U,Y;v	ah;T$1,M;v	af;S	ae;ah:X	Y,U,F;S	a5;ai:T$2,L;AF	HI,Q,L,J;T$2,F;AF	HI,Q,F,L;X	L,J,F;S	a3;aj:X$1,M,M;E$1,J,J;E$1,H,H;ak:D	J,U;j(G)(U),U;C	·_consts+16(SB),Y;E	U,Y,U;D	U,U;j(G)(U),U;D	H,O;j(G)(O),O;E	Y,O,Y;D	Y,Y;j(G)(Y),Y;T	U,Y;v	al;T$1,M;v	aj;S	ai;al:X	Y,U,F;S	a3;am:T$2,L;AF	HI,Q,L,J;T$2,F;AF	HI,Q,F,L;X	L,J,F;S	a1;an:X$1,M,M;E$1,J,J;E$1,H,H;ao:D	J,U;j(G)(U),U;C	·_consts+16(SB),Y;E	U,Y,U;D	U,U;j(G)(U),U;D	H,O;j(G)(O),O;E	Y,O,Y;D	Y,Y;j(G)(Y),Y;T	U,Y;v	ap;T$1,M;v	an;S	am;ap:X	Y,U,F;S	a1

TEXT ·Fn3504(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,H;D	H,H;A(G)(H),H;Z	H,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
g(f)
a0:
A	K,l1+12(FP)
C F,8a;P ·gcasmFwdFn3107(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,68a;C	F,K;C	H,F;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;E$28,F,K;r$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a3;A	F,72a;C	J,80a;E$20,F,H;C	K,F;A	68a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a3:
A	l1+12(FP),H
E$8,H,K;D	K,K;C$262,L;A	L,(J)(K);D	H,H;A	F,(J)(H);E	G,F,F;E$20,F,F;D	F,F;u	l,(J)(F)
g(f)

TEXT ·Fn35175(SB),$96-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),M;A	96(F),Q;X	Q,M,Q;T$65536,Q;AU	a0;P Hp16(SB);S	a9;a0:
C	F,m+0(FP)
C	32(F),Q;X$32,M,M;A	M,80(F);E$29,H,M;D	M,M;j(Q)(M),M;AO$7,M,a1;D	K,J;E$8,K,L;D	L,L;A(Q)(L),M;z	56(F),(U,Y);A(Q)(J),H;AC	Y,M;AJ	a8;E	M<<4,U,M;z(M),(M,AD);C	Ty9(SB),Q;AC	Q,M;v	a7;C	J,80a;C	L,72a;C(AD),J;C	l,K;C$55295,G;P(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;C	72a,L;A(J)(L),L;z	56(F),(M,Q);C	80a,U;A(J)(U),H;AC	Q,L;AJ	a6;E	L<<4,M,J;z(J),(J,AD);C	Ty9(SB),L;AC	L,J;v	a5;C(AD),J;C$57344,K;C$1114111,G;P(J)
C	m+0(FP),J
A	40(J),L;Z	L,a4;S	a2;a1:E$24,H,M;D	M,M;A(Q)(M),H;E$200,H,M;D	M,M;j(Q)(M),M;T$219,M;AK	EQ,M;C	J,L;C	M,J;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn35158(SB)
C	m+0(FP),M
A	40(M),Q;Z	Q,a3;a2:
g(f)
a3:C	M,J;a4:A	80(J),F;E$32,F,F;A	F,80(J)
g(f)
a5:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn35354(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;T$1114112,K;AJ	a2;E$40,H,J;D	J,J;A(G)(J),J;T	J,K;AU	a1;D	K,J;E	J>>4,H,J;E$52,J,J;D	J,J;j(G)(J),J;q$4,K,$28,L;N	J,a0;D	H,H;A(G)(H),H;E	L<<2,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
g(f)
a0:E$12,H,J;D	J,J;A(G)(J),J;D	H,H;A(G)(H),H;E	L<<2,H,H;D	H,H;A(G)(H),H;E	H<<2,J,H;r$15,K,K;E	K<<2,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
g(f)
a1:E$44,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
g(f)
a2:E$36,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
g(f)

TEXT ·Fn35507(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$4,H,J;D	J,J;C$2,L;AG	L,(G)(J);D	H,L;C$26254004,M;A	M,(G)(L);C$65535,L;T	L,K;Aa	a0;C$6,F;C$34,L;S	a1;a0:C$1114111,L;T	L,K;Aa	a2;q$10,K,$22,L;C$10304,M;X	M,L,L;E$6,H,M;D	M,M;AG	L,(G)(M);r$1023,K,L;C$-9216,M;AN	M,L,K;C$8,F;C$66,L;a1:E	F,H,M;D	M,M;AG	K,(G)(M);AG	L,(G)(J);a2:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn35519(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),Q;E$4,H,U;D	U,U;C$2,Y;AG	Y,(Q)(U);D	H,U;C$26254004,Y;A	Y,(Q)(U);E$16,K,U;D	U,U;A(Q)(U),U;E$4,K,Y;D	Y,Y;AG(Q)(Y),Y;r$2,Y,O;E$6,K,W;E$8,K,R;D	R,R;A(Q)(R),Q;q$5,Y,$27,R;T$0,O;AF	NE,W,U,U;T$0,Y;AF	LT,Q,R,Q;T	Q,G;AF	LT,G,Q,Y;T$0,G;AF	GE,Y,l,L;X	L,Q,Q;T	Q,J;AF	LT,J,Q,Q;T$0,J;AF	GE,Q,l,M;C	l,K;C	l,G;C	U,J;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),Q;Z	Q,a0;C	l,F
A F,r0+24(FP)
g(f)
a0:
A	l0+8(FP),F
A F,r0+24(FP)
g(f)

TEXT ·Fn35539(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$8,H,J;D	J,J;A(G)(J),J;E$4,H,L;D	L,L;AG(G)(L),L;q$5,L,$27,M;T$0,L;AF	LT,J,M,J;T	J,K;AJ	a3;T$0,K;Ag	a2;E$16,H,J;D	J,J;A(G)(J),J;AO$1,L,a0;E$6,H,J;a0:E	K<<1,J,H;D	H,J;y(G)(J),J;r$64512,J,J;C$56320,L;T	L,J;v	a1;X$2,H,H;D	H,H;y(G)(H),H;r$64512,H,H;C$55296,G;T	G,H;AK	EQ,H;X	H,K,H;S	a4;a1:C	K,F
A F,r0+16(FP)
g(f)
a2:C	K,F
A F,r0+16(FP)
g(f)
a3:C	l,H;a4:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn35556(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),Q;E$4,H,U;D	U,U;C	U,96a;E$8,H,Y;D	Y,Y;AG(Q)(U),U;AG	U,90a;A(Q)(Y),Q;A	Q,92a;C$-1,K;C	K,G;C$1,J;C	l,L;C	l,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn35509(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a1;Z	F,a0;AG	90a,F;q$5,F,$27,H;T$0,F;A	92a,F;AF	LT,F,H,F;T$0,F;Ag	a0;C	32(Q),H;X$1,F,F
A	l0+8(FP),K
E$16,K,G;D	G,G;A(H)(G),G;C	96a,J;y(H)(J),J;r$2,J,J;E$6,K,K
A	l1+12(FP),L
T	F,L;AF	LO,L,F,F;T$0,L;AF	GE,F,l,F;T$0,J;AF	NE,K,G,K;E	F<<1,K,F;D	F,F
A	l2+16(FP),K
AG	K,(H)(F);a0:
g(f)
a1:
g(f)

TEXT ·Fn35692(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),K;E$12,J,G;D	G,G;A(K)(G),L;D	H,H;A	L,(K)(H);D	J,H;y(K)(H),H;T$20,H;AJ	a0;C	l,H;S	a8;a0:E$4,J,H;D	H,H;j(K)(H),H;Z	H,a1;C	l,H;S	a8;a1:E$5,J,H;D	H,H;j(K)(H),H;Z	H,a2;C	l,H;S	a8;a2:E$6,J,H;D	H,H;j(K)(H),H;T$2,H;AA	a3;C	l,H;S	a8;a3:E$8,J,H;D	H,H;j(K)(H),H;T$82,H;AA	a4;C	l,H;S	a8;a4:E$9,J,H;D	H,H;j(K)(H),H;T$101,H;AA	a5;C	l,H;S	a8;a5:E$10,J,H;D	H,H;j(K)(H),H;T$115,H;AA	a6;C	l,H;S	a8;a6:E$11,J,H;D	H,H;j(K)(H),H;T$66,H;AA	a7;C	l,H;S	a8;a7:j(K)(G),H;X$1,H,H;r$255,H,H;T$3,H;AK	LO,H;a8:C	H,F
A F,r0+24(FP)
g(f)

TEXT ·Fn35716(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;AO$31,K,a0;C	l,F;S	a5;a0:C	32(F),J;E$8,H,L;D	L,L;A(J)(L),L;T	L,K;Ar	a1;C	l,F;S	a5;a1:D	H,L;A(J)(L),L;Z	L,a3;E	K<<1,L,H;D	H,H;y(J)(H),H;E$4,G,K;D	K,K;A(J)(K),K;E$32,K,L;D	L,L;A(J)(L),L;T	L,H;Ar	a2;E$28,K,K;D	K,K;A(J)(K),K;X	L,H,L;E	K,L,H;a2:AN$1610612736,H,H;S	a4;a3:E$4,H,L;D	L,L;A(J)(L),L;E	K<<2,L,K;D	K,K;A(J)(K),H;a4:E$12,G,K;D	K,K;A	H,(J)(K);C$1,F;a5:
A F,r0+24(FP)
g(f)

TEXT ·Fn35799(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),L;A	96(F),M;X	M,L,M;T$65536,M;AU	a0;P Hp16(SB);S	a8;a0:C	32(F),M;X$32,L,L;A	L,80(F);D	G,L;A(M)(L),Q;T$0,Q;AZ	a3;E$52,K,Q;D	Q,Q;A(M)(Q),Q;E$16,Q,Q;D	Q,Q;A(M)(Q),M;z	56(F),(Q,U);AC	U,M;AJ	a7;E	M<<4,Q,M;z(M),(M,AD);C	Ty7(SB),Q;AC	Q,M;v	a6
C	F,m+0(FP)
C	L,32a;C(AD),L;C	G,J;C	l,G;P(L)
C	m+0(FP),L
A	40(L),M;N	M,a5;C	32(L),H;C	32a,K;A(H)(K),G;T$0,G;Ag	a1;C	F,H;C	L,F;S	a3;a1:N	F,a2;C$7,G;A	G,(H)(K);C	l,H;S	a4;a2:E$8,F,K;D	K,K;A(H)(K),G;r$-9,G,G;A	G,(H)(K);C	F,H;C	L,F;a3:C	F,L;a4:A	80(L),K;E$32,K,K;A	K,80(L);C	H,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	M,F;C	Q,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:AT$0;S	a8

TEXT ·Fn35806(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
u(F),AP;C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn35807(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2
A	l2+16(FP),H
N	H,a0;C	F,H;S	a5;a0:C	32(J),G
A	l3+20(FP),L
D	L,L;A(G)(L),M;T$0,M;Ag	a1;C	F,H;S	a5;a1:
A	l1+12(FP),H
E$52,H,M;D	M,M;A(G)(M),M;E$20,M,M;D	M,M;A(G)(M),G;z	56(J),(M,Q);AC	Q,G;AJ	a8;E	G<<4,M,G;z(G),(G,AD);C	Ty15(SB),M;AC	M,G;v	a7;A	F,76a;C	L,88a;C(AD),K;C	J,F;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	F,80a;E$1,F,H;A	H,72a;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	32(K),J;Z	F,a6;C	80a,L;AQ$1,L;AA	a4;A	F,68a;C	J,96a
A	l1+12(FP),L
E$60,L,L;D	L,L;A(J)(L),J;C	F,H;A	72a,G;C	K,F;C	J,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	68a,F;C	96a,J;a4:A	76a,H;E$60,H,K;D	K,K;A	F,(J)(K);E$8,H,K;D	K,K;A(J)(K),G;AN$32,G,G;A	G,(J)(K);a5:C	H,F
A F,r0+24(FP)
g(f)
a6:C	88a,H;C$7,K;A	K,(J)(H);A	76a,F
A F,r0+24(FP)
g(f)
a7:C	G,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn35841(SB),$112-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),M;E$8,K,Q;D	Q,Q;A(M)(Q),U;E$4,K,Y;D	Y,Y;AG(M)(Y),O;q$5,O,$27,W;T$0,O;AF	LT,U,W,U;T$0,U;Ag	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C	Q,96a;C	Y,88a;C	l,L;C	l,U;S	a2;a0:
g(f)
a1:A	84a,R;E$2,R,L
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
C	O,Y;C	W,O;C	Q,U;C	96a,Q;a2:A	U,80a;E$16,K,W;D	W,W;A(M)(W),W;AO$1,O,a3;E$6,K,W;a3:A	L,84a;E	L,W,Q;D	Q,Q;y(M)(Q),K;C	J,L;C	G,J;C$1,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn35840(SB)
C	m+0(FP),F
A	40(F),M;N	M,a4;C	32(F),M;A	80a,Q;E$1,Q,Q;C	96a,U;A(M)(U),Y;C	88a,O;AG(M)(O),W;q$5,W,$27,R;T$0,W;AF	LT,Y,R,Y;T	Q,Y;AZ	a1;S	a0;a4:
g(f)

TEXT ·Fn35871(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;E$20,H,Q;D	Q,Q;A	G,(M)(Q);E$16,H,G;D	G,G;A	K,(M)(G);E$12,H,K;D	K,K;A	l,(M)(K);E$4,H,G;D	G,G;C	l,(M)(G);D	H,G;C$26276404,Q;A	Q,(M)(G);D	L,G;A(M)(G),L;T$0,L;AZ	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,80a;C	G,72a;C$536870912,K;X	K,J,K;C$536870911,G;AQ	G,K;C$8,K;AF	LO,K,J,K;A	K,68a;AV$2,K,H;C F,8a;A H,16a;P ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),H;C	80a,K;A	F,(H)(K);Z	F,a1
A	l0+8(FP),F
E$8,F,K;D	K,K;A	68a,G;A	G,(H)(K);C	F,H;a0:C	H,F
A F,r0+32(FP)
g(f)
a1:C	72a,K;C$7,G;A	G,(H)(K)
A	l0+8(FP),F
A F,r0+32(FP)
g(f)
a2:C	l,F
A F,r0+32(FP)
g(f)

TEXT ·Fn35990(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
C	l,K;C	l,G;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	H,K;C	G,H;C	F,G
C	m+0(FP),F
a2:A	H,64a;A	G,68a;A	K,60a;C F,8a;A H,16a;P ·gcasmFwdFn35989(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a6;C	32(K),G;Z	F,a5;A	60a,H;Z	H,a3;D	H,J;A	F,(G)(J);C	F,H;A	68a,F;S	a4;a3:C	F,H;a4:A	64a,J;D	J,J;A(G)(J),G;N	G,a1;S	a9;a5:A	68a,F;N	F,a8;C	l,F;S	a9;a6:C	l,F
A F,r0+16(FP)
g(f)
a7:C	32(F),G;C	F,K;C	H,F;a8:D	F,J;A(G)(J),G;A	G,56a;C	F,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn35987(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;A	56a,H;N	H,a7;C	l,F;a9:
A F,r0+16(FP)
g(f)

TEXT ·Fn35997(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+1800(SB),J;AG	l,(G)(J);C	·_consts+1808(SB),J;A(G)(J),H;Z	H,a0;C F,8a;A H,16a;P ·gcasmFwdFn35991(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G;C	·_consts+1808(SB),J;A	l,(G)(J);a0:C	·_consts+1816(SB),J;A(G)(J),H;Z	H,a1;C	l,K;C F,8a;d(H,K),16a;P ·Fn36083(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;C	·_consts+1816(SB),J;A	l,(G)(J);a1:C	·_consts+1824(SB),J;A(G)(J),H;Z	H,a2;C	l,K;C F,8a;d(H,K),16a;P ·Fn36083(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),K;C	·_consts+1824(SB),G;A	l,(K)(G);a2:C$27933216,H;C F,8a;A H,16a;P ·gcasmFwdFn36007(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3
g(f)
a3:
g(f)

TEXT ·Fn36043(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,56a;X$16,G,J;C	32(F),L;A	J,80(F);N	H,a0;C	l,H;S	a4;a0:D	H,J;A(L)(J),J;Z	J,a1;C	l,H;S	a4;a1:E$1896,H,J;D	J,J;A(L)(J),J;N	J,a2;C	l,H;S	a4;a2:E$672,J,J;D	J,J;A(L)(J),H;N	H,a3;C	l,H;S	a4;a3:A	H,64a;C F,8a;A H,16a;P ·gcasmFwdFn16428(SB);A 24a,F;T$0,F;A	64a,K;AF	NE,K,l,K
C	m+0(FP),F
A	56a,G;C	K,H
A	l1+12(FP),K
a4:N	H,a5;C$-1,H;S	aa;a5:A	H,68a;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn20023(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a8;C	32(G),J
A	l1+12(FP),L
D	L,L;A	F,(J)(L);C	F,H;C	l,K;C	G,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn36085(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a8;C	32(G),J
A	l1+12(FP),L
E$4,L,L;D	L,L;A	F,(J)(L);N	F,a6;C$-1,F;S	a7;a6:A	56a,L;X$4,L,M;D	M,M;A	F,(J)(M);X$4,L,K;C	G,F;A	68a,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn20023(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a8;C	F,G;C	l,F;a7:A	F,60a;C	G,F;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn20024(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a9;a8:C	l,F
A F,r0+16(FP)
g(f)
a9:C	K,F;A	56a,G;A	60a,H;aa:A	G,80(F);C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36079(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;X$1040,L,M;C	32(F),Q;A	M,80(F);Z	G,a1;AS	K,H;AA	a0;A	L,64a;X$1028,L,M;D	M,M;A	J,(Q)(M);X$1,L,M;D	M,M;u	l,(Q)(M);X$1024,L,H;A	H,68a;C$1023,K;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a2;C	32(F),G;C	·_consts+1832(SB),J;A(G)(J),G;z	56(F),(J,L);AC	L,G;AJ	a5;E	G<<4,J,G;z(G),(G,AD);C	Ty3(SB),H;AC	H,G;v	a4;C(AD),K;A	68a,H;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	K,F;A	64a,L;a0:A	L,80(F)
g(f)
a1:C$9260377,H;C$9121416,K;C$128,G;C$8863927,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;P Hp16(SB);S	a3;a2:
g(f)
a3:S	a3;a4:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);AT$0

TEXT ·Fn36083(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),L;A	96(F),M;X	M,L,M;C	32(F),Q;T$65536,M;AU	a0;P Hp16(SB);S	a9;a0:X$32,L,L;A	L,80(F);Z	H,a4
C	F,m+0(FP)
Z	K,a3;C	·_consts+1840(SB),L;A(Q)(L),L;Z	L,a3;E$12,L,L;D	L,L;A(Q)(L),L;Z	L,a1;z	56(F),(G,J);AC	J,L;AJ	a8;E	L<<4,G,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a7;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a2;S	a5;a1:C$9436563,H;C$9118406,K;C$157,G;C$8431971,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;P Hp16(SB);S	a6;a2:
g(f)
a3:C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),G
S	a5;a4:C	F,G;a5:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a6:S	a6;a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:S	a9

TEXT ·Fn36202(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,J;A(G)(J),J;Z	J,a0;C	J,F;C	l,L;S	a4;a0:C	l,F;a1:T	J,F;AJ	a2;E	F<<3,H,H;E$4,H,H;D	H,H;A(G)(H),H;T	H,K;AK	HS,H;S	a3;a2:C	l,H;a3:C	H,F
A F,r0+16(FP)
g(f)
a4:E	L,J,M;AV$2,M,Q;AN$4,Q,Q;E	H,Q,Q;E$4,Q,Q;D	Q,Q;A(G)(Q),Q;q$1,M,$31,M;T	Q,K;Af	a5;E$1,M,L;a5:Aa	a6;C	M,J;a6:T	L,J;Aa	a4;C	F,J;C	L,F;S	a1

TEXT ·Fn36235(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$40,H,J;D	J,J;C	J,64a;A(G)(J),L;E$40,L,L;D	L,L;A(G)(L),L;E$28,L,M;D	M,M;A(G)(M),M;E$8,H,Q;D	Q,Q;A(G)(Q),U;E	U<<6,M,M;X$64,M,U;D	U,U;A(G)(U),Y;E$24,L,L;D	L,L;A(G)(L),O;T	Y,O;AA	a0;X$8,M,Y;D	Y,Y;C	l,(G)(Y);X$16,M,Y;D	Y,Y;C	l,(G)(Y);X$24,M,Y;D	Y,Y;C	l,(G)(Y);X$32,M,Y;D	Y,Y;C	l,(G)(Y);X$40,M,Y;D	Y,Y;C	l,(G)(Y);X$48,M,Y;D	Y,Y;C	l,(G)(Y);X$56,M,M;D	M,M;C	l,(G)(M);C	l,(G)(U);A(G)(L),L;A	L,(G)(U);a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	Q,56a;E$12,H,J;D	J,J;A(G)(J),H;A(G)(Q),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36132(SB);A 24a,F;N	F,a1;C$-30,F;S	ad;a1:
C	m+0(FP),H
C	32(H),H;E$4,F,K;D	K,K;A(H)(K),K;T$1,K;AA	a2;C$-30,F;S	ad;a2:E$60,F,K;D	K,K;A(H)(K),K;X$60,K,G;T$28,G;Af	a3;C$-232,F;S	ad;a3:A	G,G;r$31,G,G;C$1,J;AV	G,J,G;C$268435461,L;AS	L,G;v	a4;C$-232,F;S	ad;a4:C	56a,G;A(H)(G),L;T$0,L;AZ	a5;C$-30,F;S	ad;a5:C	64a,M;A(H)(M),Q;E$40,Q,Q;D	Q,Q;A(H)(Q),Q;E$28,Q,U;D	U,U;A(H)(U),U;E	L<<6,U,L;X$56,L,U;D	U,U;X$60,L,Y;D	Y,Y;C(H)(U),O;A(H)(Y),W;Z	W,a6;C	O,F;S	a7;a6:C	O,F;C	l,O;a7:
A	l0+8(FP),W
D	W,W;A(H)(W),W;T$2,W;v	aa;T$88,K;v	a8;X$1,O,O;C$2,K;S	ab;a8:T$60,K;AA	a9;C$2,K;S	ab;a9:E$1,O,O;C$2,K;S	ab;aa:T$60,K;AK	NE,K;E	K,O,O;C$1,K;ab:r$-4294967296,F,W;E$24,Q,Q;D	Q,Q;X$64,L,L;D	L,L;D	O,O;AN	O,W,O;C	O,(H)(U);A	J,(H)(Y);A(H)(Q),Q;A	Q,(H)(L);A(H)(G),G;T$0,G;AZ	ac;C$-30,F;S	ad;ac:A(H)(M),L;E$40,L,L;D	L,L;A(H)(L),L;E$28,L,M;D	M,M;A(H)(M),M;E	G<<6,M,G;AV$2,K,K;E	K<<1,K,K;E	G,K,K;X$60,K,M;X$56,K,K;D	K,K;C(H)(K),Q;D	M,M;A(H)(M),U;E$24,L,L;D	L,L;X$64,G,G;D	G,G;T$0,U;C$1,U;CSINC	EQ,U,Q,Q;A	Q,(H)(K);A	J,(H)(M);A(H)(L),K;A	K,(H)(G);C	l,F;ad:
A F,r0+16(FP)
g(f)

TEXT ·Fn36256(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;D	H,L;A(J)(L),J;z	56(F),(L,M);AC	M,J;AJ	a5;E	J<<4,L,J;z(J),(J,AD);C	Ty0(SB),H;AC	H,J;v	a4
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(AD),G;C	K,H;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),H
A	l1+12(FP),K
D	K,G;j(H)(G),G;T$1,F;AA	a1;T$2,F;Ar	a1;E$1,K,J
A	l2+16(FP),L
T	J,L;Af	a1;C	l,J;S	a3;a0:C	l,F
A F,r0+24(FP)
g(f)
a1:C	G,F
A F,r0+24(FP)
g(f)
a2:E$1,J,J;a3:E	J,K,M;E$1,M,Q;D	Q,Q;j(H)(Q),Q;AN	G<<8,Q,G;E$2,J,Q;T	Q,F;Ag	a1;E$2,M,M;T	M,L;Aa	a2;S	a1;a4:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);AT$0

TEXT ·Fn36278(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C$1085,F;C	l,G;a0:E	F,G,J;q$1,J,$31,J;AV$2,J,L;E	L<<1,L,L;C	·_consts+1848(SB),M;E	L,M,L;D	L,L;A(K)(L),L;T	L,H;Af	a1;E$1,J,G;a1:Aa	a2;C	J,F;a2:T	G,F;Aa	a0;T$1084,G;Af	a3;C	l,H;S	a5;a3:AV$2,G,G;E	G<<1,G,G;C	·_consts+1856(SB),J;E	G,J,J;D	J,J;A(K)(J),J;T	J,H;AJ	a4;C	l,H;S	a5;a4:C	·_consts+1864(SB),H;E	G,H,H;D	H,H;A(K)(H),H;a5:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36280(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;T$255,H;Aa	a0;T$14,K;Af	a5;a0:T$629,K;Aq	a3;X$629,K,K;C	·_consts+1872(SB),J;A(G)(J),J;T	K,J;Ag	a2;C	·_consts+1880(SB),J;E	K<<3,J,K;D	K,K;A(G)(K),K;D	K,J;A(G)(J),J;Z	J,a1;C	J,F;C	l,L;S	af;a1:C	l,F;S	ac;a2:C$-6,H;S	a8;a3:C	·_consts+1888(SB),J;E	K<<2,J,K;D	K,K;A(G)(K),K;D	K,J;A(G)(J),J;Z	J,a4;C	J,F;C	l,L;S	a9;a4:C	l,F;S	a6;a5:C	·_consts+1896(SB),J;E	H<<1,J,H;D	H,H;y(G)(H),H;D	H,H;A	K,K;r$31,K,K;Al	K,H,H;r$1,H,F
A F,r0+16(FP)
g(f)
a6:T	J,F;AJ	a7;E	F<<3,K,K;E$4,K,K;D	K,K;A(G)(K),K;T	K,H;AK	HS,H;S	a8;a7:C	l,H;a8:C	H,F
A F,r0+16(FP)
g(f)
a9:E	L,J,M;AV$2,M,Q;AN$4,Q,Q;E	Q,K,Q;E$4,Q,Q;D	Q,Q;A(G)(Q),Q;q$1,M,$31,M;T	Q,H;Af	aa;E$1,M,L;aa:Aa	ab;C	M,J;ab:T	L,J;Aa	a9;C	F,J;C	L,F;S	a6;ac:T	J,F;AJ	ad;E	F<<3,K,K;E$4,K,K;D	K,K;A(G)(K),K;T	K,H;AK	HS,H;S	ae;ad:C	l,H;ae:C	H,F
A F,r0+16(FP)
g(f)
af:E	L,J,M;AV$2,M,Q;AN$4,Q,Q;E	Q,K,Q;E$4,Q,Q;D	Q,Q;A(G)(Q),Q;q$1,M,$31,M;T	Q,H;Af	ag;E$1,M,L;ag:Aa	ah;C	M,J;ah:T	L,J;Aa	af;C	F,J;C	L,F;S	ac

TEXT ·Fn36305(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T	H,K;Af	a0;C	32(F),G;S	a1;a0:T	H,K;AK	EQ,F
A F,r0+16(FP)
g(f)
a1:D	H,J;j(G)(J),J;C	J,L;C	·_consts+1904(SB),M;E	L<<2,M,L;D	L,L;r$252,J,J;A(G)(L),L;T$216,J;v	a2;E$2,H,J;T	J,K;Af	a4;D	J,J;j(G)(J),J;r$252,J,J;T$220,J;AA	a3;S	a4;a2:T$220,J;AA	a4;a3:E	H,L,H;T	H,K;Aa	a1;S	a0;a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36326(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),M;D	K,Q;A(M)(Q),U;D	U,Y;u(M)(Y),Y;AW$31,Y,a0;E$1,U,O;D	O,O;j(M)(O),O;N	O,a0;E$2,U,O;D	O,O;j(M)(O),O;N	O,a0;E$3,U,U;D	U,U;j(M)(U),U;Z	U,a2;a0:
C	F,m+0(FP)
C	J,L;C	G,J;C	K,G;C	H,K;C$27953112,H;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn36274(SB);A 40a,F
C	m+0(FP),M
A	40(M),M;N	M,a1
A F,r0+24(FP)
g(f)
a1:C	l,F
A F,r0+24(FP)
g(f)
a2:E$3,J,H;D	H,H;u	l,(M)(H);E$1,J,H;D	H,H;AG	l,(M)(H);r$255,Y,H;C	·_consts+1912(SB),K;E	H,K,H;D	H,H;j(M)(H),H;D	J,K;u	H,(M)(K);A(M)(Q),H;E$4,H,H;A	H,(M)(Q);C$4,F
A F,r0+24(FP)
g(f)

TEXT ·Fn36476(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a1;C	32(F),K;E$36,H,G;D	G,G;A(K)(G),J;Z	J,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,80a;C	l,J;C	l,L;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C$38,F
A F,r0+16(FP)
g(f)
a2:E$40,H,M;D	M,M;A(K)(M),M;C$16800,Q;AL	J,M,Q,M;E$108,M,U;D	U,U;A(K)(U),U;Z	U,a4;A	J,72a;E$20,M,U;D	U,U;A(K)(U),K;AQ$1,K;v	a3;A	M,76a;C	M,H;C F,8a;A H,16a;P ·gcasmFwdFn36452(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a7;N	F,a5;C	K,F;A	76a,M;C	l,L;a3:A	L,68a;C	M,H;C F,8a;A H,16a;P ·gcasmFwdFn36499(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a7;C	32(K),G;T$0,F;A	68a,J;C$19,M;AF	NE,J,M,L;C	K,F
A	l0+8(FP),H
A	72a,J;C$16800,Q;C	G,K;C	80a,G;a4:E$1,J,J;A(K)(G),M;T	J,M;Aa	a2;S	a6;a5:C	F,L;a6:C	L,F
A F,r0+16(FP)
g(f)
a7:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36561(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;N	H,a0;C	l,G;S	a5;a0:C	32(F),G;D	H,J;A(G)(J),L;E$4,H,M;D	M,M;A(G)(M),G;T	L,G;v	a1;C	l,G;S	a5;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,64a;C	M,56a;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36556(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a6;T$15,F;AZ	a2;Z	F,a3;AA	a3;S	a4;a2:X$21,F,H;T$4,H;Af	a3;T$32,F;AA	a3;T$42,F;v	a4;a3:C	32(G),H;C	64a,K;A(H)(K),G;D	G,G;u	l,(H)(G)
A	l0+8(FP),G
E$8,G,G;D	G,G;A	l,(H)(G);C	56a,G;A(H)(G),G;C	l,(H)(K);S	a5;a4:C	l,G;a5:C	G,F
A F,r0+16(FP)
g(f)
a6:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36644(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
A	80(F),G;A	G,96a;X$16,G,G;A	G,100a;A	G,80(F);C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36637(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a3;N	F,a0;C	l,F;S	a5;a0:
A	l1+12(FP),F
Z	F,a2
A	l2+16(FP),J
T$65536,J;Aq	a1;C	32(G),J;A	100a,L;D	L,M;C$65535,Q;A	Q,(J)(M);C	G,F
A	l0+8(FP),H
C$9101901,K;C	L,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36713(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,G;C	l,F;S	a5;a1:
A	l0+8(FP),H
C	l,K;C	l,L
A	l3+20(FP),M
A	l4+24(FP),Q
A	l5+28(FP),U
C	F,Y;C	G,F;C	Y,G;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;P ·gcasmFwdFn36641(SB);A 48a,F
C	m+0(FP),Y
A	40(Y),O;N	O,a3;C	Y,G;S	a5;a2:C	G,F
A	l0+8(FP),H
C$8657391,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36713(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a4;a3:C	l,F
A F,r0+32(FP)
g(f)
a4:C	J,G;C	l,F;a5:A	96a,H;A	H,80(G)
A F,r0+32(FP)
g(f)

TEXT ·Fn36666(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,G;C	32(F),L;A	G,80(F);N	H,a0;C	l,H;S	a3;a0:E$4,H,M;D	M,M;A(L)(M),M;T	M,K;AK	LT,Q;T$0,K;AK	GE,U;AS	U,Q;AA	a2;E$8,H,H;D	H,H;A(L)(H),H;N	H,a1;C	l,H;S	a3;a1:AV$5,K,G;X	K<<2,G,K;E	H,K,H;D	H,H;A(L)(H),H;S	a3;a2:
C	F,m+0(FP)
A	J,68a;D	G,Q;A	K,(L)(Q);X$12,J,J;D	J,J;X$1,M,M;A	M,(L)(J);E$100,H,H;C$9095395,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36630(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,F;A	68a,J;C	l,H;a3:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36668(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,G;C	32(F),L;A	G,80(F);N	H,a0;C	l,H;S	a3;a0:E$4,H,M;D	M,M;A(L)(M),M;T	M,K;AK	LT,Q;T$0,K;AK	GE,U;AS	U,Q;AA	a2;E$8,H,H;D	H,H;A(L)(H),H;N	H,a1;C	l,H;S	a3;a1:AV$5,K,G;X	K<<2,G,K;E	H,K,H;E$4,H,H;D	H,H;A(L)(H),H;S	a3;a2:
C	F,m+0(FP)
A	J,68a;D	G,Q;A	K,(L)(Q);X$12,J,J;D	J,J;X$1,M,M;A	M,(L)(J);E$100,H,H;C$9095395,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36630(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,F;A	68a,J;C	l,H;a3:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36669(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,G;C	32(F),L;A	G,80(F);N	H,a0;C	l,H;S	a3;a0:E$4,H,M;D	M,M;A(L)(M),M;T	M,K;AK	LT,Q;T$0,K;AK	GE,U;AS	U,Q;AA	a2;E$8,H,H;D	H,H;A(L)(H),H;N	H,a1;C	l,H;S	a3;a1:AV$5,K,G;X	K<<2,G,K;E	H,K,H;E$16,H,H;D	H,H;A(L)(H),H;S	a3;a2:
C	F,m+0(FP)
A	J,68a;D	G,Q;A	K,(L)(Q);X$12,J,J;D	J,J;X$1,M,M;A	M,(L)(J);E$100,H,H;C$9095395,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36630(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,F;A	68a,J;C	l,H;a3:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36670(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;X$16,J,G;C	32(F),L;A	G,80(F);N	H,a0;C	l,H;S	a3;a0:E$4,H,M;D	M,M;A(L)(M),M;T	M,K;AK	LT,Q;T$0,K;AK	GE,U;AS	U,Q;AA	a2;E$8,H,H;D	H,H;A(L)(H),H;N	H,a1;C	l,H;S	a3;a1:AV$5,K,G;X	K<<2,G,K;E	H,K,H;E$20,H,H;D	H,H;A(L)(H),H;S	a3;a2:
C	F,m+0(FP)
A	J,68a;D	G,Q;A	K,(L)(Q);X$12,J,J;D	J,J;X$1,M,M;A	M,(L)(J);E$100,H,H;C$9095395,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36630(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,F;A	68a,J;C	l,H;a3:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36689(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,96a;X$32,K,K;A	K,80(F);C F,8a;A H,16a;P ·gcasmFwdFn36688(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;AO$31,F,a0;A	96a,G;C$-1,H;S	a5;a0:C	32(K),Q;A	96a,U;X$4,U,Y;D	Y,Y
A	l1+12(FP),O
A	O,(Q)(Y);X$12,U,Y;D	Y,Y;C$4294967300,O;C	O,(Q)(Y)
A	l0+8(FP),H
E$768,H,Y;D	Y,Y;A(Q)(Y),Y;E$4,Y,Y;D	Y,Y;A(Q)(Y),Q;X$16,U,G;X$20,U,J;X$12,U,L;C	K,F;C	Q,K;C$1,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn36661(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a3;N	F,a1;C$7,K;S	a2;a1:C	32(Q),K;E$28,F,G;D	G,G;A(K)(G),K;a2:A	K,100a;C	F,H;C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn36628(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(K),H;A	96a,G;X$16,G,J;D	J,J;A(H)(J),H;A	100a,J;T$1,J;C$-1,J;AF	NE,J,H,H;a5:A	G,80(K);C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn36695(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,96a;X$32,K,K;A	K,80(F);C F,8a;A H,16a;P ·gcasmFwdFn36688(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;AO$31,F,a0;A	96a,G;C$-1,H;S	a5;a0:C	32(K),Q;A	96a,U;X$4,U,Y;D	Y,Y
A	l1+12(FP),O
A	O,(Q)(Y);X$12,U,Y;D	Y,Y;C$4294967300,O;C	O,(Q)(Y)
A	l0+8(FP),H
E$768,H,Y;D	Y,Y;A(Q)(Y),Y;E$16,Y,Y;D	Y,Y;A(Q)(Y),Q;X$20,U,G;X$16,U,J;X$12,U,L;C	K,F;C	Q,K;C$1,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn36661(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a3;N	F,a1;C$7,K;S	a2;a1:C	32(Q),K;E$28,F,G;D	G,G;A(K)(G),K;a2:A	K,100a;C	F,H;C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn36628(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	32(K),H;A	96a,G;X$20,G,J;D	J,J;A(H)(J),H;A	100a,J;T$1,J;C$-1,J;AF	NE,J,H,H;a5:A	G,80(K);C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn3675(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;C	·_consts+200(SB),M;A(J)(M),M;X$12,L,Q;D	Q,Q;A	M,(J)(Q);D	G,M;X$4,L,L;A	L,(J)(M);C$9242667,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;N	F,a3;C	32(J),L;A	68a,M;X$4,M,Q;D	Q,Q;A(L)(Q),Q;D	Q,Q;A(L)(Q),Q;X$24,Q,H;D	H,Q;A(L)(Q),L;N	L,a0;C	J,F;C	l,H;C$9048938,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a1;S	a3;a0:C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn3669(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),F
A	l1+12(FP),H
E$8,H,H;D	H,H;C$3,G;A	G,(F)(H);C	K,J;a3:A	68a,F;A	F,80(J)
g(f)

TEXT ·Fn36787(SB),$16-32
I
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
u(F),AP;CBZ	K,a0;C	32(F),G;E$8,H,J;D	J,J;D	H,H;C(G)(J),L;C(G)(H),M;S	a2;a0:C	l,F
C F,r0+24(FP)
g(f)
a1:C	L,M;C	U,L;a2:s	L,M,L;E	M<<2,M,Q;ROR$27,L,U;ROR$40,M,M;s	L<<16,M,M;s	L,M,L;ROR$57,Q,M;E	M<<3,M,M;CLZ	K,Q;Al	Q,M,F;AC	F,K;Aq	a1;C	U,(G)(J);C	L,(G)(H)
C F,r0+24(FP)
g(f)

TEXT ·Fn36793(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
u(F),AP;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn36851(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;Z	F,a7;A	F,68a;C	F,H
A	l2+16(FP),G
C	K,F
A	l0+8(FP),K
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36852(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a0;C	32(J),K;S	a2;a0:C	J,F;A	68a,H;C$8419151,K;C$10,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36853(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a1;C	32(J),K;S	a2;a1:C	J,F;A	68a,H
A	l3+20(FP),K
A	l2+16(FP),G
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36854(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a4;C	32(J),K;a2:A	68a,H;E$12,H,G;D	G,G;A(K)(G),G;N	G,a3;E$8,H,L;D	L,L;A(K)(L),L;T$1,L;C$8795351,M;C$8546690,Q;AF	EQ,M,Q,M;T$2,L;C$8911985,L;AF	EQ,L,M,G;a3:
A	l4+24(FP),L
D	L,L;A	G,(K)(L);C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn36855(SB)
C	m+0(FP),K
A	40(K),K;N	K,a5;C$-1,F
A F,r0+32(FP)
g(f)
a4:C	J,F;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn36855(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a6;a5:C	l,F
A F,r0+32(FP)
g(f)
a6:C	l,F
A F,r0+32(FP)
g(f)
a7:C	32(K),H
A	l4+24(FP),K
D	K,K;C$8402340,G;A	G,(H)(K);C$-1,F
A F,r0+32(FP)
g(f)

TEXT ·Fn36794(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
u(F),AP;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn36851(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;Z	F,a7;A	F,68a;C	F,H
A	l2+16(FP),G
C	K,F
A	l0+8(FP),K
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36852(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a0;C	32(J),K;S	a2;a0:C	J,F;A	68a,H;C$8419162,K;C$10,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36853(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a1;C	32(J),K;S	a2;a1:C	J,F;A	68a,H
A	l3+20(FP),K
A	l2+16(FP),G
C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36854(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;AO$31,F,a4;C	32(J),K;a2:A	68a,H;E$12,H,G;D	G,G;A(K)(G),G;N	G,a3;E$8,H,L;D	L,L;A(K)(L),L;T$1,L;C$8795351,M;C$8546690,Q;AF	EQ,M,Q,M;T$2,L;C$8911985,L;AF	EQ,L,M,G;a3:
A	l4+24(FP),L
D	L,L;A	G,(K)(L);C	J,F;C F,8a;A H,16a;P ·gcasmFwdFn36855(SB)
C	m+0(FP),K
A	40(K),K;N	K,a5;C$-1,F
A F,r0+32(FP)
g(f)
a4:C	J,F;A	68a,H;C F,8a;A H,16a;P ·gcasmFwdFn36855(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a6;a5:C	l,F
A F,r0+32(FP)
g(f)
a6:C	l,F
A F,r0+32(FP)
g(f)
a7:C	32(K),H
A	l4+24(FP),K
D	K,K;C$8402340,G;A	G,(H)(K);C$-1,F
A F,r0+32(FP)
g(f)

TEXT ·Fn36814(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$0,K;Ag	a0;C	32(F),G;C	H,F;S	a2;a0:C	H,F;a1:X	F,H,F
A F,r0+16(FP)
g(f)
a2:D	H,J;u(G)(J),J;AW$31,J,a3;Z	J,a1;C$1,J;S	a4;a3:T$1,K;AA	a1;E$95,J,J;r$255,J,J;T$93,J;Aa	a1;E$1,H,J;D	J,J;j(G)(J),J;E$95,J,J;r$255,J,J;T$93,J;Aa	a1;C$2,J;a4:X	J,K,K;E	H,J,H;T$0,K;AZ	a2;S	a1

TEXT ·Fn36842(SB),$48-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),J;A	96(F),L;X	L,J,L;C	32(F),M;T$65536,L;AU	a0;P Hp16(SB);S	a8;a0:X$32,J,J;A	J,80(F);N	G,a1;C$2147483647,H;S	a4;a1:T$39,H;v	a2;T$1,G;v	a3;D	K,G;u(M)(G),G;AO$31,G,a3;C$2147483647,H;S	a4;a2:T$41,H;Af	a3;C$1,H;S	a4;a3:AV$5,H,G;X	H<<2,G,G;C	·_consts+1920(SB),J;E	J,G,G;D	G,G;A(M)(G),G;z	56(F),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),H;AC	H,G;v	a6
C	F,m+0(FP)
C(AD),G;C	K,H;P(G)
C	m+0(FP),K
A	40(K),G;N	G,a5;C	F,H;C	K,F;a4:A	80(F),K;E$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)
a6:C	G,F;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:AT$0;S	a8

TEXT ·Fn36869(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,68a;X$32,L,M;A	M,80(F);X$28,L,M;D	M,M;A	G,(J)(M);X$16,L,M;D	M,M;C	l,(J)(M);X$20,L,M;D	M,M;C	M,80a;A	H,(J)(M);X$24,L,M;D	M,M;C	M,72a;A	H,(J)(M);X$11,L,M;D	M,M;C	l,(J)(M);X$24,L,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36863(SB)
C	m+0(FP),J
A	40(J),L;N	L,a2;C	32(J),H;C	72a,K;A(H)(K),K;D	K,G;u	l,(H)(G);A	68a,G;X$8,G,L;D	L,L;X$4,G,M;D	M,M;j(H)(M),M;C	80a,Q;A(H)(Q),Q;A(H)(L),H;A	G,80(J);Z	M,a0;C$-1,H;S	a1;a0:X	Q,K,K;E	H,K,H;a1:C	H,F
A F,r0+24(FP)
g(f)
a2:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn37113(SB),$16-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;E$4,H,K;D	K,K;A(F)(K),K;T$13,K;Aa	a2;C	K,G;r$31,G,G;C$1,J;AV	G,J,G;C$410,J;AS	G,J;v	a1;C$8704,J;AS	G,J;AA	a0;E$92,H,H;D	H,H;A(F)(H),K;r$-2013265921,K,K;A	K,(F)(H);S	a2;a0:T$2,K;v	a2;E$40,H,H;D	H,H;A(F)(H),K;r$-2013265921,K,K;A	K,(F)(H);S	a2;a1:E$58,H,H;D	H,H;y(F)(H),K;r$4095,K,K;AG	K,(F)(H);a2:
g(f)

TEXT ·Fn37141(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a3;Z	K,a3;C	32(F),F;E$36,K,G;D	G,G;C$1,J;A	J,(F)(G);E$28,K,G;D	G,G;A	l,(F)(G);E$240,H,G;D	G,G;A(F)(G),G;Z	G,a0;E$44,G,J;D	J,J;j(F)(J),J;AW$1,J,a2;a0:E$244,H,H;D	H,H;E$24,K,G;D	G,G;A(F)(H),J;A	J,(F)(G);Z	J,a1;E$28,J,G;D	G,G;A	K,(F)(G);a1:A	K,(F)(H);S	a3;a2:E$32,G,H;D	H,H;A(F)(H),G;E$24,K,J;D	J,J;A	G,(F)(J);A	K,(F)(H);a3:
g(f)

TEXT ·Fn37179(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	K,a2;Z	G,a1
C	F,m+0(FP)
C	32(F),Q;Z	H,a8;E$48,H,U;D	U,U;A(Q)(U),H;Z	H,a8;A	80(F),U;X$16,U,Y;A	Y,80(F);E$4,H,Y;D	Y,Y;A(Q)(Y),Y;N	Y,a0;C	l,Y;S	a7;a0:E$16,H,Y;D	Y,Y;A(Q)(Y),Y;D	K,O;j(Q)(O),O;C$15104,W;s	W,Y,W;AI$17,Y,Y;Z	O,a4;E$1,K,R;S	ao;a1:C	l,F;S	a3;a2:C	l,F;a3:
A F,r0+24(FP)
g(f)
a4:E	W<<3,W,O;E	Y,O,Y;D	G,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;Z	W,a5;E$1,G,R;S	am;a5:
A	K,l1+12(FP)
A	G,l2+16(FP)
A	U,92a;E	O<<3,O,Q;E	Y,Q,Y;X$4,U,M;X$4,U,U;D	U,U;C	U,96a;AI$25,Y,U;E	U<<2,U,U;s	U,Q,Q;AI$18,U,Y;E	Y,Q,Q;s	Q,U,U;AI$6,Q,Y;E	Y,U,U;s	Q,U,Q;AI$27,U,Y;E	Y,Q,Q;s	Q,U,U;AI$8,Q,Q;E	Q,U,L;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn15170(SB);A 40a,F
C	m+0(FP),Q
C	32(Q),U;C	96a,Y;A(U)(Y),Y;N	Y,a6;C	Q,F
A	l1+12(FP),K
A	l2+16(FP),G
C	U,Q;C	l,Y;A	92a,U;S	a7;a6:E$16,F,Y;D	Y,Y;A(U)(Y),Y;C	Q,F
A	l1+12(FP),K
A	l2+16(FP),G
C	U,Q;A	92a,U;a7:A	U,80(F);N	Y,ab;a8:C	·_consts+1928(SB),U;A(Q)(U),H;Z	H,aa;A	80(F),U;X$16,U,Y;A	Y,80(F);E$4,H,Y;D	Y,Y;A(Q)(Y),Y;Z	Y,a9;E$16,H,Y;D	Y,Y;A(Q)(Y),Y;D	K,O;j(Q)(O),O;C$15104,W;s	W,Y,W;AI$17,Y,Y;Z	O,ae;E$1,K,R;S	ak;a9:C	l,H;S	ac;aa:C	l,F;S	a3;ab:C	Y,F;S	a3;ac:A	U,80(F);N	H,ad;C	l,F;S	a3;ad:E$4,H,H;D	H,H;A(Q)(H),F;S	a3;ae:E	W<<3,W,O;E	Y,O,Y;D	G,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;Z	W,af;E$1,G,R;S	ai;af:A	U,88a;E	O<<3,O,Q;E	Y,Q,Y;X$4,U,M;X$4,U,U;D	U,U;C	U,96a;AI$25,Y,U;E	U<<2,U,U;s	U,Q,Q;AI$18,U,Y;E	Y,Q,Q;s	Q,U,U;AI$6,Q,Y;E	Y,U,U;s	Q,U,Q;AI$27,U,Y;E	Y,Q,Q;s	Q,U,U;AI$8,Q,Q;E	Q,U,L;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn15170(SB);A 40a,F
C	m+0(FP),Q
C	32(Q),U;C	96a,Y;A(U)(Y),Y;N	Y,ag;C	Q,F;C	U,Q;C	l,H;A	88a,U;S	ac;ag:E$16,F,K;D	K,K;A(U)(K),H;C	Q,F;C	U,Q;A	88a,U;S	ac;ah:E$1,R,R;ai:r$255,W,W;E	O,W,O;E	O<<3,O,O;E	Y,O,Y;D	R,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;N	W,ah;S	af;aj:E$1,R,R;C	W,J;C	O,W;C	J,O;ak:r$255,O,O;E	W,O,O;E	O<<3,O,O;E	Y,O,Y;D	R,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;N	W,aj;C	O,W;S	ae;al:E$1,R,R;am:r$255,W,W;E	O,W,O;E	O<<3,O,O;E	Y,O,Y;D	R,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;N	W,al;S	a5;an:E$1,R,R;C	W,J;C	O,W;C	J,O;ao:r$255,O,O;E	W,O,O;E	O<<3,O,O;E	Y,O,Y;D	R,W;j(Q)(W),W;AI$25,Y,Y;E	Y<<2,Y,Y;N	W,an;C	O,W;S	a4

TEXT ·Fn37182(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;T$1,K;AA	a3;N	H,a0;C	l,M;S	a2;a0:E$12,H,Q;D	Q,Q;A(M)(Q),Q;N	Q,a1;C	l,M;S	a2;a1:E$100,Q,Q;D	Q,Q;A(M)(Q),M;a2:C	M,H;C	l,K;C	l,G;C$9755643,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn37099(SB)
C	m+0(FP),M
A	40(M),Q;N	Q,a9;C	32(M),F
A	l0+8(FP),H
E$8,H,H;D	H,H;C$12,K;A	K,(F)(H)
g(f)
a3:E$16,H,Q;D	Q,Q;A(M)(Q),Q;Z	Q,a5;D	Q,Q;A(M)(Q),U;T$1,U;AA	a4;T$9,U;v	a5;C$1,F;A	F,(M)(Q);a4:
g(f)
a5:N	H,a6;C	l,M;S	a8;a6:E$12,H,Q;D	Q,Q;A(M)(Q),Q;N	Q,a7;C	l,M;S	a8;a7:E$100,Q,Q;D	Q,Q;A(M)(Q),M;a8:C	M,H;C	l,K;C	l,G;C$9762305,J;C	l,L;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn37099(SB)
C	m+0(FP),M
A	40(M),Q;Z	Q,aa;a9:
g(f)
aa:C	32(M),F
A	l0+8(FP),H
E$8,H,H;D	H,H;C$11,K;A	K,(F)(H)
g(f)

TEXT ·Fn37267(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$2,K;AA	a0;C$12,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),J;N	J,a2
A	l0+8(FP),F
Z	F,a3;C	32(G),H;E$8,F,F;D	F,F;C$12,K;A	K,(H)(F)
g(f)
a0:C F,8a;A H,16a;P ·gcasmFwdFn16147(SB);AB 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K
A	l0+8(FP),H
E$8,H,G;D	G,G;A(K)(G),K;N	K,a3;AB	F0,72a;C	G,80a;C F,8a;A H,16a;P ·gcasmFwdFn16147(SB);AB 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),H;C	80a,K;A(H)(K),H;N	H,a3;C$9221120237041090560,H;AB	H,F2;Ac	F0,F0;v	a1;AB	72a,F1;Ac	F1,F1;v	a1;C F,8a;Au(F0,F1),16a;P ·gcasmFwdFn37887(SB);AB 32a,F0
C	m+0(FP),F
AB	F0,F2;a1:AB	F2,F0;C F,8a;AB F0,16a;P ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),K;N	K,a2;C	F,K;C	H,F
A	l0+8(FP),H
C F,8a;d(H,K),16a;P ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:
g(f)
a3:
g(f)

TEXT ·Fn37275(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;T$2,K;AA	a0;C$12,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),J;N	J,af
A	l0+8(FP),F
Z	F,ag;C	32(G),H;E$8,F,F;D	F,F;C$12,K;A	K,(H)(F)
g(f)
a0:C F,8a;A H,16a;P ·gcasmFwdFn16147(SB);AB 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,af;C	32(F),K
A	l0+8(FP),H
E$8,H,G;D	G,G;A(K)(G),K;N	K,ag;AB	F0,72a;C	G,80a;C F,8a;A H,16a;P ·gcasmFwdFn16147(SB);AB 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,af;C	32(F),H;C	80a,K;A(H)(K),K;N	K,ag;C$9221120237041090560,K;AB	K,F1;Ac	F0,F0;v	ae;AB	72a,F2;Ac	F2,F2;v	ae;AK	EQ,K;Ac	F0,F0;AK	EQ,G;AS	G,K;v	a1;Am	F2,F0,F1;S	ae;a1:AB	F2,K;Al$32,K,G;C$1072693248,J;X	J,G,J;AN	K,J,J;Z	J,ad;q$30,G,$2,G;r$2,G,J;AB	F0,L;q$32,L,$31,M;AN	L>>63,J,J;AN	L,M,Q;N	Q,a3;T$2,J;v	a2;AB	·gcf64_400921fb54442d18(SB),F1;S	ae;a2:T$3,J;v	ab;AB	·gcf64_c00921fb54442d18(SB),F1;S	ae;a3:q$32,K,$31,Q;AN	Q,K,K;N	K,a4;r$-9223372036854775808,L,H;C$4609753056924675352,K;AN	K,H,H;AB	H,F1;S	ae;a4:C$2146435072,K;T	K,Q;AA	aa;C$67108864,H;E	H,Q,U;T	K,M;AK	NE,K;T	U,M;AK	LS,U;AS	K,U;v	a5;r$-9223372036854775808,L,H;C$4609753056924675352,K;AN	K,H,H;AB	H,F1;S	ae;a5:A	J,68a;AO$1,G,a6;E	H,M,H;T	H,Q;Af	a6;AB	l,F0;S	a7;a6:Az	F2,F0,F1;AB	F1,H;r$9223372036854775807,H,H;AB	H,F0;C F,8a;AB F0,16a;P ·gcasmFwdFn37860(SB);AB 24a,F0
C	m+0(FP),F
A	68a,J;a7:T$1,J;v	a8;AB	F0,H;s$-9223372036854775808,H,H;AB	H,F1;S	ae;a8:T$2,J;v	a9;AB	·gcf64_bca1a62633145c07(SB),F2;Am	F2,F0,F2;AB	·gcf64_400921fb54442d18(SB),F3;BA	F2,F3,F1;S	ae;a9:T$3,J;v	ab;AB	·gcf64_bca1a62633145c07(SB),F2;Am	F2,F0,F2;AB	·gcf64_c00921fb54442d18(SB),F3;Am	F2,F3,F1;S	ae;aa:T	K,M;AA	ac;C	·_consts+1944(SB),K;E	J<<3,K,K;D	K,K;AB(H)(K),F0;ab:AB	F0,F1;S	ae;ac:C	·_consts+1936(SB),K;E	J<<3,K,K;D	K,K;AB(H)(K),F1;S	ae;ad:C F,8a;AB F0,16a;P ·gcasmFwdFn37860(SB);AB 24a,F0
C	m+0(FP),F
AB	F0,F1;ae:AB	F1,F0;C F,8a;AB F0,16a;P ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),K;N	K,af;C	F,K;C	H,F
A	l0+8(FP),H
C F,8a;d(H,K),16a;P ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Z	G,ag;af:
g(f)
ag:
g(f)

TEXT ·Fn37447(SB),$96-44
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
C l3+24(FP),J
A l4+32(FP),L
u(F),AP;CBZ	J,a5;C	32(F),M;D	K,Q;C(M)(Q),U;E	J,U,J;AC	J,U;Aa	a3
C	F,m+0(FP)
A	L,l4+32(FP)
C	Q,72a;C	J,56a;Ay	G,a0
A	H,l0+8(FP)
C	G,l2+16(FP)
C	M,80a;P ·gcasmH432(SB)
C	m+0(FP),F
A	l0+8(FP),H
C	l2+16(FP),G
C	56a,J
A	l4+32(FP),L
C	80a,M;C	72a,Q;a0:CBZ	G,a6;C$4294967295,U;UDIV	G,U,U;AC	J,U;Aq	a3;D	H,L;C	L,64a;A(M)(L),H;Ah	J,G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),G;N	F,a2
A	l4+32(FP),F
Z	F,a1;E$4,F,H;D	H,H;A	l,(G)(H);D	F,H;C$14,K;A	K,(G)(H);a1:C	l,F
A F,r0+40(FP)
g(f)
a2:C	72a,H;C	56a,K;C	K,(G)(H);C	64a,H;A	F,(G)(H);S	a5;a3:Z	L,a4;E$4,L,H;D	H,H;A	l,(M)(H);D	L,H;C$14,K;A	K,(M)(H);a4:C	l,F
A F,r0+40(FP)
g(f)
a5:C$1,F
A F,r0+40(FP)
g(f)
a6:P	Tdiv(SB);AT$0

TEXT ·Fn37469(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;N	H,a1;Z	G,a0;C	32(F),H;E$4,G,K;D	K,K;A	l,(H)(K);D	G,K;C$18,G;A	G,(H)(K);a0:C	l,F
A F,r0+24(FP)
g(f)
a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C$56,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;N	F,a3
A	l2+16(FP),F
Z	F,a2;E$4,F,H;D	H,H;A	l,(G)(H);D	F,H;C$14,K;A	K,(G)(H);a2:C	l,F
A F,r0+24(FP)
g(f)
a3:E$8,F,L;E$16,F,M;D	M,M;A	l,(G)(M);D	L,L;C	l,(G)(L);E$40,F,L;D	L,L;C	l,(G)(L);E$4,F,L;D	L,L;A	l,(G)(L);D	F,L
A	l1+12(FP),M
A	M,(G)(L);E$24,F,L;D	L,L;C	l,(G)(L);E$48,F,L;D	L,L;A	l,(G)(L)
A	l0+8(FP),H
C	F,G
A	l2+16(FP),J
C	K,F;C$23637,K;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37487(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a4;C	l,F
A F,r0+24(FP)
g(f)
a4:
A F,r0+24(FP)
g(f)

TEXT ·Fn37499(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),G
C	32(F),L;A	80(F),M;X$16,M,Q;A	Q,80(F);E$40,H,U;D	U,U;j(L)(U),U;Z	U,a0;C$-1,H;S	a5;a0:T$2,G;Aa	a3;E$32,H,U;D	U,U;A(L)(U),U;Z	U,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	M,100a;X$8,M,M;D	M,M;A	G,(L)(M);D	Q,M;C	K,(L)(M);C	Q,K;C$16,G;C$6,J;C F,8a;d(H,K),16a;C G,24a;A J,32a;P ·gcasmFwdFn37455(SB);C 40a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;AO$63,F,a1;C	L,F;A	100a,M;C$-1,H;S	a5;a1:C	32(L),H
A	l0+8(FP),K
E$52,K,K;D	K,K;u	l,(H)(K);C	L,F;A	100a,M;C	l,H;S	a5;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:AQ$12,H;AA	a4;E$12,H,K;E$16,H,H;D	H,H;A	l,(L)(H);D	K,H;C$18,K;A	K,(L)(H);a4:C$-1,H;a5:A	M,80(F);C	H,F
A F,r0+32(FP)
g(f)

TEXT ·Fn37501(SB),$112-28
I
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),L;A	80(F),M;X$16,M,Q;A	Q,80(F);D	H,U;A(L)(U),U;Z	U,a1;AQ$12,H;AA	a0;E$12,H,K;E$16,H,H;D	H,H;A	l,(L)(H);D	K,H;C$28,K;A	K,(L)(H);a0:C$-1,H;S	a4;a1:E$36,H,U;D	U,U;A(L)(U),U;T$1,U;AA	a3;AQ$12,H;AA	a2;E$12,H,K;E$16,H,H;D	H,H;A	l,(L)(H);D	K,H;C$18,K;A	K,(L)(H);a2:C$-1,H;S	a4;a3:
C	F,m+0(FP)
A	M,100a;X$8,M,M;D	M,M;A	l,(L)(M);D	Q,M;C	K,(L)(M);C	Q,K;C$16,G;C$12,J;C F,8a;d(H,K),16a;C G,24a;A J,32a;P ·gcasmFwdFn37455(SB);C 40a,F
C	m+0(FP),L
A	40(L),M;N	M,a5;ASR$63,F,H;C	L,F;A	100a,M;a4:A	M,80(F);C	H,F
A F,r0+24(FP)
g(f)
a5:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn37662(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
X$32,G,G;A	G,80(F);E$48,H,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37545(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G
A	l0+8(FP),J
D	J,J;A(G)(J),H
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37542(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G
A	l0+8(FP),J
E$24,J,L;D	L,L;E$40,J,M;D	M,M;A(G)(L),H;A(G)(M),G;Z	G,a1;z	56(F),(L,M);AC	M,G;AJ	a5;E	G<<4,L,G;z(G),(G,AD);C	Ty4(SB),L;AC	L,G;v	a4;C(AD),G
A	l1+12(FP),K
P(G)
C	m+0(FP),F
A	40(F),G;N	G,a2
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),J;N	J,a2;S	a3;a1:
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37542(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),J;Z	J,a3;a2:
g(f)
a3:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a4:C	G,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:S	a6

TEXT ·Fn38007(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;N	H,a0;C	·_consts+1952(SB),J;A(G)(J),J;N	J,a1;C	l,F;S	aa;a0:C	H,J;a1:A	80(F),L;X$32,L,M;X$8,L,Q;D	Q,Q;C	l,(G)(Q);X$16,L,Q;D	Q,Q;C	l,(G)(Q);X$24,L,Q;D	Q,Q;C	l,(G)(Q);D	M,M;C	l,(G)(M);D	K,M;j(G)(M),Q;N	Q,a2;C	l,H;S	a6;a2:E$1,K,U;D	U,U;j(G)(U),U;Z	U,a3;E$1,K,U;S	ai;a3:C	l,H;S	a5;a4:E$1,H,H;a5:E	H,J,L;D	L,L;j(G)(L),L;T	Q,L;AA	a4;a6:E	H,J,H;D	H,J;j(G)(J),L;Z	L,a8;A	H,64a;A	80(F),L;A	L,68a;X$32,L,Q;A	Q,80(F);j(G)(M),M;C	M,U;Z	U,a7;E$1,K,Y;D	Y,Y;j(G)(Y),Y;Z	Y,a7;X$8,L,M;D	M,M;C	l,(G)(M);X$16,L,M;D	M,M;C	l,(G)(M);X$24,L,M;D	M,M;C	l,(G)(M);D	Q,M;C	l,(G)(M);E$1,K,K;S	ad;a7:
C	F,m+0(FP)
u	M,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;S	a9;a8:C	·_consts+1952(SB),H;A	l,(G)(H);C	l,F
A F,r0+16(FP)
g(f)
a9:A	68a,H;A	H,80(G);D	F,H;j(J)(H),K;N	K,ab;C	·_consts+1952(SB),K;A	l,(J)(K);A	64a,F;aa:
A F,r0+16(FP)
g(f)
ab:C	·_consts+1952(SB),K;E$1,F,G;A	G,(J)(K);u	l,(J)(H);A	64a,F
A F,r0+16(FP)
g(f)
ac:E$1,K,K;C	M,U;ad:q$3,U,$29,M;r$28,M,M;E	L,M,M;X$32,M,M;D	M,M;A(G)(M),Q;A	U,U;r$31,U,U;C$1,Y;AV	U,Y,U;A	U,U;AN	U,Q,Q;A	Q,(G)(M);D	K,M;j(G)(M),M;N	M,ac;j(G)(J),K;Z	K,ae;C	H,J;S	af;ae:C	G,J;C	F,G;C	H,F;S	a9;af:q$3,K,$29,M;r$28,M,M;E	L,M,M;X$32,M,M;D	M,M;A(G)(M),M;D	M,M;A	K,K;r$31,K,K;Al	K,M,K;AW$0,K,ag;E$1,H,H;D	H,K;j(G)(K),K;N	K,af;C	G,J;C	F,G;C	H,F;S	a9;ag:C	G,J;C	F,G;C	H,F;S	a9;ah:E$1,U,U;ai:q$3,Q,$29,Y;r$28,Y,Y;E	L,Y,Y;X$32,Y,Y;D	Y,Y;A(G)(Y),O;A	Q,Q;r$31,Q,Q;C$1,W;AV	Q,W,Q;A	Q,Q;AN	Q,O,Q;A	Q,(G)(Y);D	U,Q;j(G)(Q),Q;N	Q,ah;D	J,Q;j(G)(Q),Q;N	Q,aj;C	J,H;S	al;aj:C	J,H;ak:q$3,Q,$29,U;r$28,U,U;E	L,U,U;X$32,U,U;D	U,U;A(G)(U),U;D	U,U;A	Q,Q;r$31,Q,Q;Al	Q,U,Q;AO$0,Q,al;E$1,J,J;D	J,Q;j(G)(Q),Q;N	Q,ak;al:X	H,J,L;C	H,J;C	L,H;S	a6

TEXT ·Fn386(SB),$144-24
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	K,128a;E$16,H,G;D	G,G;C(K)(G),G;C	G,72a;E$8,H,G;D	G,G;C(K)(G),K;C	K,96a;D	H,G;C	G,120a;AC$2,K;C$-3,G;C$9,J;AF	GT,G,J,G;E	K,G,K;C$153,G;Ah	K,G,K;E$2,K,F;C$5,H;CBZ H,gcasmdivs108;Aw$1,H;AA gcasmdivs108;SDIV H,F,F;B gcasmdivd108;gcasmdivs108:STP(F,H),8a;P Hp318(SB);C 24a,F;gcasmdivd108:C	120a,K;C	128a,G;C(G)(K),K;C	72a,G;E	F,G,G;C	G,112a;C	96a,G;AC$3,G;AK	LT,G;D	G,G;X	G,K,K;C	K,104a;X$399,K,G;AC$0,K;AF	LT,G,K,F;C$400,H;CBZ H,gcasmdivs176;Aw$1,H;AA gcasmdivs176;SDIV H,F,F;B gcasmdivd176;gcasmdivs176:STP(F,H),8a;P Hp318(SB);C 24a,F;gcasmdivd176:C	F,80a;C	104a,K;C$-400,G;Av	G,K,F,F;C	F,88a;C$4,H;CBZ H,gcasmdivs204;Aw$1,H;AA gcasmdivs204;SDIV H,F,F;B gcasmdivd204;gcasmdivs204:STP(F,H),8a;P Hp318(SB);C 24a,F;gcasmdivd204:C	F,64a;C	88a,F;C$-100,H;CBZ H,gcasmdivs220;Aw$1,H;AA gcasmdivs220;SDIV H,F,F;B gcasmdivd220;gcasmdivs220:STP(F,H),8a;P Hp318(SB);C 24a,F;gcasmdivd220:C	112a,K;C$146097,G;C	80a,J;Av	G,K,J,K;C	64a,G;E	K,G,K;C$365,G;C	88a,J;Av	G,K,J,K;E	K,F,K;C$719469,G;X	G,K,F
C F,r0+16(FP)
g(f)

TEXT ·Fn3944(SB),$16-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;E$28,H,K;D	K,K;A(F)(K),G;Z	G,a1;E$32,G,J;D	J,J;A(F)(J),L;T	L,H;v	a0;E$20,H,L;D	L,L;A(F)(L),L;A	L,(F)(J);a0:E$36,G,G;D	G,G;A(F)(G),J;T	J,H;v	a1;E$24,H,J;D	J,J;A(F)(J),J;A	J,(F)(G);a1:E$24,H,G;D	G,G;E$20,H,H;D	H,H;A(F)(G),G;A(F)(H),J;Z	J,a2;E$24,J,L;D	L,L;A	G,(F)(L);a2:Z	G,a3;E$20,G,G;D	G,G;A	J,(F)(G);a3:C	l,(F)(H);A	l,(F)(K)
g(f)

TEXT ·Fn4278(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$16,H,H;D	H,H;A(J)(H),H;E$8,H,L;D	L,L;A(J)(L),L;Z	L,a0;D	H,H;A(J)(H),H;E	L<<2,H,H;X$4,H,H;S	a3;a0:C	l,F;a1:
A F,r0+24(FP)
g(f)
a2:X$1,L,L;X$4,H,H;C	F,G;a3:D	H,M;A(J)(M),M;E$12,M,Q;D	Q,Q;A(J)(Q),Q;E$4,M,U;D	U,U;A(J)(U),U;T	U,K;AK	EQ,Y;T$2,Q;AK	EQ,O;AS	Y,O;v	a7;T$197,U;Af	a4;C	G,F;S	a6;a4:T$7,Q;Af	a5;C	G,F;S	a6;a5:AV$5,U,M;E	Q<<2,M,M;C$27810752,Q;E	Q,M,M;D	M,M;A(J)(M),M;AS	G,M;AK	NE,M;C	G,F;C	M,G;a6:AW$0,G,a0;T$1,L;v	a2;S	a0;a7:C	M,F;S	a1

TEXT ·Fn4280(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$16,H,H;D	H,H;A(K)(H),H;E$8,H,G;D	G,G;A(K)(G),G;Z	G,a0;D	H,H;A(K)(H),H;E	G<<2,H,H;X$4,H,H;S	a3;a0:C	l,F;a1:
A F,r0+16(FP)
g(f)
a2:X$1,G,G;X$4,H,H;a3:D	H,J;A(K)(J),J;E$4,J,L;D	L,L;A(K)(L),L;r$-2,L,M;T$142,M;v	a4;E$12,J,M;D	M,M;A(K)(M),M;T$2,M;AA	a7;a4:T$197,L;Af	a5;C$8,J;S	a6;a5:C	·_consts+208(SB),J;E	L<<5,J,J;D	J,J;A(K)(J),J;AS$8,J;AK	NE,J;a6:AW$0,J,a0;T$1,G;v	a2;S	a0;a7:C	J,F;S	a1

TEXT ·Fn4302(SB),$16-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$52,H,J;D	J,J;A(G)(J),J;E$48,H,L;D	L,L;A	J,(G)(L);E$40,K,J;D	J,J;A(G)(J),J;T$2,J;v	a1;E$16,K,J;D	J,J;A(G)(J),L;E$20,K,M;D	M,M;A(G)(M),Q;T	L,Q;Af	a0;D	L,Q;j(G)(Q),Q;T$10,Q;v	a0;E$1,L,L;A	L,(G)(J);D	K,K;A(G)(K),L;E$1,L,L;A	L,(G)(K);a0:E$60,H,H;D	H,H;A	l,(G)(H);A(G)(J),H;A(G)(M),K;T	H,K;AK	EQ,H;S	a2;a1:C	l,H;a2:C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn4322(SB),$16-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$16,H,H;D	H,H;A(J)(H),H;E$8,H,L;D	L,L;A(J)(L),L;Z	L,a0;D	H,H;A(J)(H),H;C	l,F;S	a5;a0:N	G,a1;C	l,H;S	a3;a1:C	l,F;C	l,H;a2:D	G,K;A	F,(J)(K);a3:C	H,F
A F,r0+24(FP)
g(f)
a4:E$4,H,H;C	M,F;a5:D	H,M;A(J)(M),M;T	M,K;AA	a6;E$1,F,M;T	M,L;v	a4;S	a0;a6:Z	G,a7;C$1,H;S	a2;a7:C$1,H;S	a3

TEXT ·Fn4339(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	K,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	32(F),J;C	H,L;C	L,M;S	a3;a0:C	l,F;a1:
A F,r0+24(FP)
g(f)
a2:C	U,H;a3:D	H,Q;A(J)(Q),U;T$46,U;v	a4;A	H,76a;C	Q,80a;C	H,K;C	M,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn4340(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a6;N	F,a1;C	32(J),L;A	76a,Q;E$4,Q,M;C	J,F;C	Q,H
A	l1+12(FP),K
A	l2+16(FP),G
C	80a,Q;C	L,J
A	l0+8(FP),L
a4:E$4,H,U;E	K<<2,L,Y;T	U,Y;Aa	a2;T	U,M;Aq	a5;A(J)(Q),J;T$46,J;AA	a5;C	l,F;S	a1;a5:C	M,H;C	U,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn4340(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;Z	J,a1;a6:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn4481(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
u(F),AP;Z	K,a6
C	F,m+0(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13417(SB);A 24a,F
C	m+0(FP),K
C	32(K),G
A	l2+16(FP),J
A	l3+20(FP),L
E	L,J,J;D	J,J;u	F,(G)(J);C	·_consts+216(SB),J;j(G)(J),J;Z	J,a0;C$22471312,F;S	a1;a0:C$22467936,F;a1:A	J,68a;C	·_consts+224(SB),L;j(G)(L),L;T$1,L;v	a2;C	·_consts+232(SB),L;A(G)(L),L;N	L,a3;a2:D	F,J;A(G)(J),J;E$4,F,L;D	L,L;A(G)(L),G;C	K,F;C$28087456,H;C	J,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13311(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a4;C	F,K;A	68a,J;a3:T$0,J;C$22467936,G;C$22471312,J;AF	NE,G,J,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn11075(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	l,F
A F,r0+32(FP)
g(f)
a5:C	l,F
A F,r0+32(FP)
g(f)
a6:C$-1,F
A F,r0+32(FP)
g(f)

TEXT ·Fn4600(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$28,H,G;D	G,G;j(J)(G),L;AS$15,L;AA	a2;E$24,H,L;D	L,L;E$16,H,M;D	M,M;A(J)(M),M;z	56(F),(Q,U);A(J)(L),K;AC	U,M;AJ	aa;E	M<<4,Q,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a9
A	H,l0+8(FP)
C	G,32a;C(AD),G;C$-1,H;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a4;AO$31,F,a1;C$-1,F;S	a6;a1:C	32(G),J;C	G,F
A	l0+8(FP),H
C	32a,G;a2:A	l,(J)(G);E$20,H,G;D	G,G;A(J)(G),G;N	G,a3;C	F,G;C	l,F;S	a6;a3:E$24,H,L;D	L,L;z	56(F),(M,Q);A(J)(L),H;AC	Q,G;AJ	a8;E	G<<4,M,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	K,G;C	l,F;a6:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn4609(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$28,H,G;D	G,G;j(J)(G),L;AS$15,L;AA	a2;E$24,H,L;D	L,L;E$16,H,M;D	M,M;A(J)(M),M;z	56(F),(Q,U);A(J)(L),K;AC	U,M;AJ	aa;E	M<<4,Q,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a9
A	H,l0+8(FP)
C	G,32a;C(AD),G;C$-1,H;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a4;AO$31,F,a1;C$-1,F;S	a6;a1:C	32(G),J;C	G,F
A	l0+8(FP),H
C	32a,G;a2:A	l,(J)(G);E$20,H,G;D	G,G;A(J)(G),G;N	G,a3;C	F,G;C	l,F;S	a6;a3:E$24,H,L;D	L,L;z	56(F),(M,Q);A(J)(L),H;AC	Q,G;AJ	a8;E	G<<4,M,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	K,G;a6:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn4625(SB),$48-20
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	ab;a0:
C	F,m+0(FP)
C	32(F),J;X$32,G,G;A	G,80(F);E$28,H,G;D	G,G;A(J)(G),L;T$17,L;v	a2;E$24,H,L;D	L,L;E$16,H,M;D	M,M;A(J)(M),M;z	56(F),(Q,U);A(J)(L),K;AC	U,M;AJ	aa;E	M<<4,Q,J;z(J),(J,AD);C	Ty1(SB),L;AC	L,J;v	a9
A	H,l0+8(FP)
C	G,32a;C(AD),G;C$-1,H;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a4;AO$31,F,a1;C$-1,F;S	a6;a1:C	32(G),J;C	G,F
A	l0+8(FP),H
C	32a,G;a2:A	l,(J)(G);E$20,H,G;D	G,G;A(J)(G),G;N	G,a3;C	F,G;C	l,F;S	a6;a3:E$24,H,L;D	L,L;z	56(F),(M,Q);A(J)(L),H;AC	Q,G;AJ	a8;E	G<<4,M,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7;C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	K,G;C	l,F;a6:A	80(G),H;E$32,H,H;A	H,80(G)
A F,r0+16(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);aa:P	Tbnd(SB);ab:S	ab

TEXT ·Fn492(SB),$80-8
I
C m+0(FP),F
u(F),AP;C F,8a;P ·gcasmFwdFn17917(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a5;Z	F,a1;C	32(H),G;C	·_consts+24(SB),J;A(G)(J),J;N	J,a0;A	F,64a;C	H,F;C$1,H;C$72,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11492(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;C	32(G),H;C	·_consts+24(SB),K;A	F,(H)(K);C	F,J;C	H,G;A	64a,F
C	m+0(FP),H
a0:A	J,68a;S	a3;a1:
g(f)
a2:C	32(H),G;A	68a,J;a3:E$64,J,K;D	K,K;A(G)(K),L;E$1,L,M;E$68,J,Q;D	Q,Q;BD$31,M,$1,M;D	M,M;E	M>>28,L,M;E$1,M,M;r$-16,M,M;X	M,L,L;E$1,L,M;A	M,(G)(K);A(G)(Q),K;T	M,K;v	a4;E$2,L,K;u	K,K;BD$31,K,$1,L;D	L,L;E	L>>28,K,L;r$-16,L,L;X	L,K,K;A	K,(G)(Q);a4:E	M<<2,J,K;D	K,K;A	F,(G)(K);C	H,F;C F,8a;P ·gcasmFwdFn17917(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a5;N	F,a2;S	a1;a5:
g(f)

TEXT ·Fn4927(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;E$16,H,G;D	G,G;A(K)(G),G;A	G,44a;C$24688,J;X	J,G,J;D	J,J;A(K)(J),H;Z	H,a1;E$4,H,L;D	L,L;j(K)(L),L;AW$6,L,a0;D	H,L;A(K)(L),M;X$1,M,Q;A	Q,(K)(L);T$1,M;v	a0;C	J,48a;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	44a,G;C	48a,J;a0:A	l,(K)(J);a1:C$24684,J;X	J,G,J;D	J,J;A	l,(K)(J);C$24680,K;X	K,G,H;C F,8a;A H,16a;P ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;A	44a,J;X$4,J,L;D	L,L;A(G)(L),G;C$16440,L;X	L,J,H;T$0,G;AK	NE,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn4899(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:
g(f)
a3:
g(f)

TEXT ·Fn4973(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),G;Z	G,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
g(f)
a0:
A	K,l1+12(FP)
C$1,H;C$20,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;A	F,68a;C	G,F;C$1,H;C F,8a;A H,16a;P ·gcasmFwdFn10649(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;D	H,J;A	F,(G)(J);N	F,a1;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),F
A	l1+12(FP),H
E$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
g(f)
a1:C	K,F;C$1,H;C$12,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;A	F,64a;C	32(G),K;E$8,F,J;D	J,J;C$1,L;A	L,(K)(J);D	F,J;A	68a,L;A	L,(K)(J);C	·_consts+240(SB),J;A(K)(J),H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn5112(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
g(f)
a3:C	32(K),H
A	l1+12(FP),K
E$8,K,G;D	G,G;C$776,J;A	J,(H)(G);D	K,K;A	F,(H)(K);X$8,F,F;D	F,F;A	64a,K;A	K,(H)(F)
g(f)

TEXT ·Fn5059(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;C	·_consts+248(SB),J;A(G)(J),H;N	H,a0;C$1,F;S	a2;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
A	H,68a;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;E$28,F,K;r$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a1;A	F,72a;C	J,80a;E$20,F,H;C	K,F;A	68a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a1:
A	l1+12(FP),H
D	H,K;A	F,(J)(K);E	G,F,K;E$20,K,K;D	K,K;u	l,(J)(K);C	H,K;C$262,F;C	J,G;a2:E$8,K,H;D	H,H;A	F,(G)(H);C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn5103(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;X$16,L,M;A	M,80(F);D	H,Q;A(J)(Q),Q;Z	Q,a0;D	Q,Q;A(J)(Q),Q;Z	Q,a0;E$32,Q,H;D	H,H;A(J)(H),H;E$8,K,G;D	G,G;C$4,M;A	M,(J)(G);D	K,K;C	H,(J)(K);C	l,H;S	a2;a0:Z	G,a1;C$-1,H;S	a2;a1:
C	F,m+0(FP)
A	L,68a;E$24,H,L;D	L,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),L;D	M,Q;A	L,(J)(Q);C	l,H;C$9048228,K;C	M,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,F;A	68a,L;C$-1,H;a2:A	L,80(F);C	H,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn5107(SB),$128-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A	80(F),M;A	96(F),Q;X	Q,M,Q;T$65536,Q;Ar	a2
C	F,m+0(FP)
C	32(F),Q;X$32,M,M;A	M,80(F);X$4,H,M;D	M,M;A(Q)(M),M;Z	M,a4
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
E$8,K,U;D	U,U;C(Q)(U),Y;Ay	Y,a0;A	M,96a;C	U,112a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),Q;C	112a,K;C(Q)(K),Y
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
A	96a,M;a0:E$16,M,U;D	U,U;A(Q)(U),U;E$12,M,M;D	M,M;A(Q)(M),M;AN	Y,M,M;E	M<<2,U,M;D	M,M;A(Q)(M),M;AQ$1,M;AA	a1;E	U,M,M;E$24,M,O;D	O,O;A(Q)(O),O;T	O,K;AA	a7;A	U,92a;C	Y,104a;S	aa;a1:C	l,M;S	a7;a2:P Hp16(SB);a3:AT$0;S	a3;a4:C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn13554(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;N	Q,a6;a5:A	80(M),H;E$32,H,H;A	H,80(M)
A F,r0+32(FP)
g(f)
a6:C	l,F
A F,r0+32(FP)
g(f)
a7:Z	M,a4;D	M,J;A(Q)(J),J;D	J,J;A(Q)(J),J;z	56(F),(M,Q);AC	Q,J;AJ	a9;E	J<<4,M,J;z(J),(J,AD);C	Ty5(SB),M;AC	M,J;v	a8;C(AD),J;X$8,H,H;T$3,G;AK	EQ,G;C	L,K;P(J)
C	m+0(FP),J
A	40(J),L;N	L,a6;T$0,F;C$28089048,H
A	l4+24(FP),K
AF	NE,H,K,F;C	J,M;S	a5;a8:C	J,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:E$16,M,W;D	W,W;C(Q)(W),W;AC	W,Y;v	ab;Z	O,ab;E$16,O,W;D	W,W;A(Q)(W),W;E$16,K,R;D	R,R;A(Q)(R),R;T	W,R;v	ab;A	M,100a;E$20,O,H;E$20,K,K;C	W,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),J
C	32(J),L;Z	F,ad;C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	100a,M;A	92a,U;C	104a,Y;C	L,Q
A	l4+24(FP),L
ab:E$12,M,M;D	M,M;A(Q)(M),M;AQ$1,M;AA	ac;E	U,M,M;E$24,M,O;D	O,O;A(Q)(O),O;T	O,K;v	aa;S	a7;ac:C	l,M;S	a7;ad:C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
C	L,Q;A	100a,M
A	l4+24(FP),L
S	a7

TEXT ·Fn5157(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
A l5+28(FP),M
C	32(F),L;C	·_consts+256(SB),M;j(L)(M),M;T$1,M;AA	a0;E$20,K,M;S	a4;a0:C	·_consts+264(SB),G;A(L)(G),H;C$8817738,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;N	F,a1
C	m+0(FP),F
C$2,H;C$9777482,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn5134(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;C$-1,F
A F,r0+32(FP)
g(f)
a1:
C	m+0(FP),F
C$2,H;C$9802552,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn5134(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;C$-1,F
A F,r0+32(FP)
g(f)
a2:C	l,F
A F,r0+32(FP)
g(f)
a3:C	Q,M;a4:E$1,M,Q;D	M,U;u(L)(U),U;r$255,U,Y;T$32,Y;v	a5;C	Q,M;S	a4;a5:X$14,U,O;AQ$6,O;Aa	a3;T$43,Y;v	a6;C$1,H;S	a7;a6:T$45,Y;v	a8;C	l,H;a7:D	Q,Y;u(L)(Y),U;S	a9;a8:C	M,Q;C$1,H;a9:X$48,U,M;T$9,M;Aa	aa;E$1,Q,Q;C	l,K;S	ae;aa:C	l,K;ab:C	l,M;X	K,M,Q;T$0,H;AF	NE,Q,K,Q;T$7,Q;AZ	ac;C$2,H;C$9817584,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn5134(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;C$-1,F
A F,r0+32(FP)
g(f)
ac:E	G,J,H;D	H,H;As$20,Q,$32,K;C	K,(L)(H);C	l,F
A F,r0+32(FP)
g(f)
ad:E$1,Q,Q;C	M,K;C	U,M;ae:E	K,K,U;E	U<<2,U,U;X	M,U,M;D	Q,U;u(L)(U),U;X$48,U,U;T$10,U;Aq	ad;C	M,K;S	ab

TEXT ·Fn5163(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;N	K,a0;C	32(F),K;E$236,H,G;D	G,G;A	l,(K)(G);E$180,H,G;D	G,G;A	l,(K)(G);S	a1;a0:E$4,H,H;C F,8a;A H,16a;P ·gcasmFwdFn13619(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a1:E$160,H,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),K
E$216,K,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K
A	l0+8(FP),H
D	H,G;A(K)(G),G;Z	G,a2;E$4,G,J;D	J,J;j(K)(J),J;AW$6,J,a2;D	G,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a2;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a2:C F,8a;A H,16a;P ·gcasmFwdFn5164(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn5237(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$288,H,J;D	J,J;C(G)(J),J;Ay	J,a0;C	l,F;S	a3;a0:C	·_consts+272(SB),J;C(G)(J),J;CBZ	J,a1;E$352,H,J;D	J,J;C(G)(J),J;C	·_consts+280(SB),L;C(G)(L),G;AC	J,G;AZ	a1;C	l,F;S	a3;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;d(H,K),16a;P ·gcasmFwdFn5236(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a4;AQ$1,F;v	a2;C$-1,F;S	a3;a2:C	32(G),H;z	·_consts+272(SB),(K,G);C(H)(K),K;C(H)(G),G
A	l0+8(FP),J
E$352,J,J;D	J,J;E	G,K,K;C	K,(H)(J);C	l,F;a3:
A F,r0+16(FP)
g(f)
a4:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn5355(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;X$16,J,L;A	L,80(F);E$8,K,M;D	M,M;j(G)(M),M;T$2,M;AA	am;T$3,M;AA	al
C	F,m+0(FP)
A	J,68a;T$4,M;AA	ai;T$10,M;v	a0;D	K,Q;A(G)(Q),Q;E$16,Q,U;D	U,U;j(G)(U),M;E$8,Q,K;a0:r$255,M,M;X$2,M,M;A	M,M;AC$17,M;Aa	ag;C$·Fn5355_jt136(SB),H;D M,AP;C(H)(AP<<3),AP;S(AP);AH$0xD295E79B;AH$0xF2B5D25B;AH$0xF2C1AB5B;S a1;AH$0xD293FCBB;AH$0xF2B5D1FB;AH$0xF2D1AB5B;S a2;AH$0xD28C685B;AH$0xF2B5D1BB;AH$0xF2D12B5B;S a3;AH$0xD29EF7FB;AH$0xF2B5D6FB;AH$0xF2C2AB5B;S a4;AH$0xD290C75B;AH$0xF2B67CBB;AH$0xF2C90B5B;S a5;AH$0xD28D993B;AH$0xF2B67D1B;AH$0xF2D60B5B;S a6;AH$0xD2866E9B;AH$0xF2B67C1B;AH$0xF2D80B5B;S a7;AH$0xD292109B;AH$0xF2B67D7B;AH$0xF2C78B5B;S a8;AH$0xD29B23FB;AH$0xF2B725FB;AH$0xF2CCEB5B;S ad;AH$0xD2946A5B;AH$0xF2B679DB;AH$0xF2C70B5B;S a9;AH$0xD298083B;AH$0xF2B67A3B;AH$0xF2D80B5B;S aa;AH$0xD2959B3B;AH$0xF2B7253B;AH$0xF2CBEB5B;S ab;AH$0xD28E06DB;AH$0xF2B724FB;AH$0xF2CB6B5B;S ac;AH$0xD29A129B;AH$0xF2B7259B;AH$0xF2DD6B5B;S ae;AH$0xD289F93B;AH$0xF2B723DB;AH$0xF2DC6B5B;S af;a1:C$8905609,H;S	ah;a2:C$8879606,H;S	ah;a3:C$8482294,H;S	ah;a4:C$8524692,H;S	ah;a5:C$8850815,H;S	ah;a6:C$8423666,H;S	ah;a7:D	K,M;A(G)(M),M;E$16,M,M;D	M,M;A(G)(M),M;E$4,M,M;D	M,M;A(G)(M),M;E$20,M,M;C	M,H;S	ah;a8:C$8987399,H;S	ah;a9:C$8952984,H;S	ah;aa:C$8952703,H;S	ah;ab:C$9017202,H;S	ah;ac:C$9023364,H;S	ah;ad:P Hp16(SB);S	ao;ae:C$8787396,H;S	ah;af:C$8524527,H;S	ah;ag:C$8793884,H;ah:D	L,J;A	H,(G)(J);C$8756936,H;C	L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),J;N	J,aj;C	G,F;A	68a,J;C	l,H;S	an;ai:
A	H,l0+8(FP)
C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13668(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,ak;aj:C	l,F
A F,r0+16(FP)
g(f)
ak:C	32(K),H
A	l0+8(FP),G
D	G,G;u	F,(H)(G);C	K,F;A	68a,J;C$1,H;S	an;al:D	H,H;C$1,K;u	K,(G)(H);C$1,H;S	an;am:D	H,H;u	l,(G)(H);C$1,H;an:A	J,80(F);C	H,F
A F,r0+16(FP)
g(f)
ao:S	ao

TEXT ·Fn5393(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),M;N	M,a1;E$16,H,M;D	M,M;A(J)(M),M;X$32,M,Q;D	Q,Q;A(J)(Q),Q;Z	Q,a0;X$24,M,H;D	H,H;C(J)(H),H;E$8,K,G;D	G,G;C$4,M;A	M,(J)(G);D	K,K;C	H,(J)(K);S	a2;a0:E$16,M,L;D	L,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),L;D	G,M;E$20,L,L;A	L,(J)(M);C	l,H;C$9022203,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,F;A	68a,L;S	a2;a1:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a3;C	H,F;A	68a,L;a2:A	L,80(F)
g(f)
a3:
g(f)

TEXT ·Fn5398(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),M;N	M,a1;E$16,H,M;D	M,M;A(J)(M),M;X$32,M,Q;D	Q,Q;A(J)(Q),Q;Z	Q,a0;X$64,M,H;D	H,H;A(J)(H),H;E$8,K,G;D	G,G;C$4,M;A	M,(J)(G);D	K,K;C	H,(J)(K);S	a2;a0:E$16,M,L;D	L,L;A(J)(L),L;E$4,L,L;D	L,L;A(J)(L),L;D	G,M;E$20,L,L;A	L,(J)(M);C	l,H;C$9022203,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,F;A	68a,L;S	a2;a1:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a3;C	H,F;A	68a,L;a2:A	L,80(F)
g(f)
a3:
g(f)

TEXT ·Fn5537(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
u(F),AP;Z	H,a0
C	F,m+0(FP)
C	32(F),K;D	H,G;j(K)(G),G;Z	G,a1
A	H,l0+8(FP)
E$1,H,J;C$9361858,L;C$4,M;S	a4;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C F,8a;A H,16a;P ·gcasmFwdFn11471(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a2
A F,r0+16(FP)
g(f)
a2:C	l,F
A F,r0+16(FP)
g(f)
a3:E$1,J,J;X$1,M,M;a4:D	L,Q;j(K)(Q),Q;Z	Q,a7;Z	M,a7;T	Q,G;AA	a5;A	L,100a;A	Q,76a;A	J,84a;A	G,96a;A	M,80a;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn37838(SB);A 24a,F;A	F,72a
C	m+0(FP),F
A	76a,H;C F,8a;A H,16a;P ·gcasmFwdFn37838(SB);A 24a,F;A	72a,K;T	K,F;v	a6
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
A	84a,J;A	100a,L;A	80a,M;a5:D	J,G;j(K)(G),G;E$1,L,L;N	G,a3;C	l,G;S	a7;a6:
C	m+0(FP),F
A	96a,G;A	100a,L;a7:A	L,92a;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn37838(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),K;A	92a,G;D	G,G;j(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn37838(SB);A 24a,F;A	68a,K;T	K,F;v	a9
C	m+0(FP),F
C	32(F),K;C	·_consts+288(SB),G;A(K)(G),G;N	G,a8
A	l0+8(FP),H
S	a1;a8:D	G,G;j(K)(G),K;N	K,a0
A	l0+8(FP),H
S	a1;a9:
C	m+0(FP),F
A	l0+8(FP),H
C$9360528,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;N	F,aa
C	m+0(FP),F
A	l0+8(FP),H
S	a1;aa:
C	m+0(FP),F
A	l0+8(FP),H
C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn10879(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;Z	F,a0;A	F,88a;C	F,H;C	G,F;C F,8a;A H,16a;P ·gcasmFwdFn10881(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,ab;C	K,F;A	88a,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2;S	a0;ab:A	88a,F
A F,r0+16(FP)
g(f)

TEXT ·Fn5561(SB),$80-36
I
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),G
A	80(F),J;X$16,J,L;C	32(F),M;A	L,80(F);AC$1004,K;v	am
C	F,m+0(FP)
A	J,68a;E$8,G,Q;D	Q,Q;j(M)(Q),Q;T$4,Q;AA	ai;T$10,Q;v	a0;D	G,U;A(M)(U),U;E$16,U,Y;D	Y,Y;j(M)(Y),Q;E$8,U,G;a0:r$255,Q,Q;X$2,Q,Q;A	Q,Q;AC$17,Q;Aa	ag;C$·Fn5561_jt128(SB),H;D Q,AP;C(H)(AP<<3),AP;S(AP);AH$0xD293963B;AH$0xF2BACE3B;AH$0xF2C5C63B;S a1;AH$0xD28C01DB;AH$0xF2BACDFB;AH$0xF2C5463B;S a2;AH$0xD295B8FB;AH$0xF2BACEFB;AH$0xF2C4C63B;S a3;AH$0xD29A683B;AH$0xF2BACFBB;AH$0xF2C5463B;S a4;AH$0xD297A3DB;AH$0xF2BACF5B;AH$0xF2D4C63B;S a5;AH$0xD29D7C9B;AH$0xF2B90CDB;AH$0xF2D5A63B;S a6;AH$0xD28040FB;AH$0xF2B90D5B;AH$0xF2C6263B;S a7;AH$0xD28DCDDB;AH$0xF2B90F1B;AH$0xF2C5A63B;S a8;AH$0xD29DEA3B;AH$0xF2B9B4BB;AH$0xF2CB063B;S ad;AH$0xD2916BBB;AH$0xF2B90F7B;AH$0xF2D6A63B;S a9;AH$0xD2811F9B;AH$0xF2B90A1B;AH$0xF2D3A63B;S aa;AH$0xD283E3FB;AH$0xF2B90A7B;AH$0xF2C4263B;S ab;AH$0xD29F337B;AH$0xF2B9B57B;AH$0xF2C9863B;S ac;AH$0xD29C373B;AH$0xF2B9B4BB;AH$0xF2CA063B;S ae;AH$0xD28F14FB;AH$0xF2B9B6FB;AH$0xF2DB863B;S af;a1:C$8905609,H;S	ah;a2:C$8879606,H;S	ah;a3:C$8482294,H;S	ah;a4:C$8524692,H;S	ah;a5:C$8850815,H;S	ah;a6:C$8423666,H;S	ah;a7:D	G,G;A(M)(G),G;E$16,G,G;D	G,G;A(M)(G),G;E$4,G,G;D	G,G;A(M)(G),G;E$20,G,G;C	G,H;S	ah;a8:C$8987399,H;S	ah;a9:C$8952984,H;S	ah;aa:C$8952703,H;S	ah;ab:C$9017202,H;S	ah;ac:C$9023364,H;S	ah;ad:P Hp16(SB);S	ao;ae:C$8787396,H;S	ah;af:C$8524527,H;S	ah;ag:C$8793884,H;ah:D	L,G;A	H,(M)(G);C$8753079,H;C	L,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),J;N	J,ak;C	G,F;A	68a,J;C	l,H;S	an;ai:D	G,G;C(M)(G),K;AC$3,K;Aq	aj;C$8539963,H;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13880(SB)
C	m+0(FP),G
A	40(G),J;N	J,ak;C	G,F;A	68a,J;C	l,H;S	an;aj:E$4,H,G;D	G,G;A(M)(G),G;E$4,G,G;D	G,G;A(M)(G),H;C F,8a;d(H,K),16a;P ·gcasmFwdFn23030(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,al;ak:C	l,F
A F,r0+32(FP)
g(f)
al:T$0,F;AK	EQ,H;C	G,F;A	68a,J;S	an;am:C	l,H;an:A	J,80(F);C	H,F
A F,r0+32(FP)
g(f)
ao:S	ao

TEXT ·Fn565(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$52,H,G;D	G,G;A(K)(G),J;Z	J,a0;C	G,48a;C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K;C	48a,G;A	l,(K)(G)
A	l0+8(FP),H
a0:D	H,G;A(K)(G),J;Z	J,a1;C	G,48a;C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn17596(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K;C	48a,G;A	l,(K)(G)
A	l0+8(FP),H
a1:E$4,H,G;D	G,G;A(K)(G),J;Z	J,a2;C	G,48a;C	J,H;C F,8a;A H,16a;P ·gcasmFwdFn17596(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K;C	48a,G;A	l,(K)(G)
A	l0+8(FP),H
a2:E$8,H,G;D	G,G;A(K)(G),G;Z	G,a3;C$24237676,J;T	J,G;AA	a3;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn592(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a3:E$56,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn595(SB)
C	m+0(FP),K
A	40(K),K;N	K,a4
g(f)
a4:
g(f)

TEXT ·Fn5767(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;E$28,H,M;D	M,M;A(L)(M),M;N	M,a2;E$16,H,M;D	M,M;A(L)(M),M;E$20,M,Q;D	Q,Q;A(L)(Q),Q;D	Q,Q;A(L)(Q),Q;X	Q,M,M;D	M,M;A(L)(M),M;Z	M,a1;D	M,F;A(L)(F),F;D	K,H;A	F,(L)(H);E$4,F,H;D	H,H;j(L)(H),H;AO$6,H,a0;E$8,K,F;D	F,F;C$6,H;A	H,(L)(F)
g(f)
a0:D	F,F;A(L)(F),H;E$1,H,H;A	H,(L)(F);E$8,K,F;D	F,F;C$262,H;A	H,(L)(F)
g(f)
a1:C	·_consts+296(SB),M;A(L)(M),H;C	l,K;C$8520894,G;C	l,J;C F,8a;A H,16a;C K,24a;d(G,J),32a;P ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a3
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn5904(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;A	80(F),L;A	L,64a;X$16,L,L;A	L,68a;A	L,80(F);D	G,L;A	l,(J)(L);C	K,H;C	G,K;C$1,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn5897(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;AQ$1,F;v	a0;C	l,F;S	a4;a0:C	J,F
A	l1+12(FP),H
C	l,K;C$1,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn5888(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a2;AQ$1,F;AA	a1
A	l1+12(FP),F
S	a4;a1:C	32(J),L
A	l1+12(FP),M
E$48,M,M;D	M,M;A(L)(M),M
A	l0+8(FP),Q
D	Q,Q;A(L)(Q),Q;A	64a,U;X$12,U,U;D	U,U;E$20,Q,Q;A	Q,(L)(U);A	68a,Q;D	Q,U;E$20,M,M;A	M,(L)(U);C	J,F
A	l2+16(FP),H
C$4096,K;C$9587216,G;C	Q,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn13850(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;Z	M,a3;a2:C	l,F
A F,r0+24(FP)
g(f)
a3:C	L,J;C	l,F;a4:A	64a,H;A	H,80(J)
A F,r0+24(FP)
g(f)

TEXT ·Fn5954(SB),$16-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,G;A(F)(G),J;T$624,J;Aq	a1;E$8,K,J;D	J,J;E$4,K,L;D	L,L;A(F)(J),M;A(F)(L),L;Z	L,a0;C	l,L;S	a8;a0:C	l,L;S	a3;a1:E$8,H,L;D	L,L;C$4,M;C	M,(F)(L);E$1,J,L;A	L,(F)(G);E	J<<2,K,K;E$8,K,K;D	K,K;A(F)(K),K;D	K,G;s	G>>11,K,K;AV$7,K,G;C$-1658038656,J;r	J,G,G;s	G,K,K;AV$15,K,G;C$-272236544,J;r	J,G,G;s	K,G,K;D	H,H;D	K,G;s	G>>18,K,K;D	K,K;C	K,(F)(H)
g(f)
a2:E$1600,Q,U;D	U,U;A(F)(U),U;E$16,Q,Q;D	Q,Q;A(F)(Q),M;r$2147483646,M,Q;r$-2147483648,O,O;AN	Q,O,Q;D	Q,Q;s	Q>>1,U,Q;r$1,M,U;X	U,R,U;r	V,U,U;s	U,Q,Q;A	Q,(F)(Y);E$8,L,L;a3:E	L,K,Q;E$1596,Q,U;D	U,U;A(F)(U),U;E$12,Q,Y;D	Y,Y;A(F)(Y),O;E$8,Q,W;D	W,W;r$2147483646,O,R;r$-2147483648,M,M;AN	R,M,M;D	M,M;s	M>>1,U,M;r$1,O,U;C	l,R;X	U,R,U;C$-1727483681,V;r	V,U,U;s	U,M,M;A	M,(F)(W);T$904,L;v	a2;X$896,Q,L;C$-396,M;S	a5;a4:E$2,M,M;C	Y,O;a5:D	L,Q;A(F)(Q),Q;E$912,L,U;E$908,L,Y;D	Y,Y;r$-2147483648,O,O;E$4,L,W;D	W,W;E$916,L,c;D	c,c;D	U,U;A(F)(U),k;r$2147483646,k,n;AN	n,O,O;D	O,O;s	O>>1,Q,Q;r$1,k,O;X	O,R,O;r	V,O,O;s	O,Q,Q;A	Q,(F)(Y);A(F)(W),Q;A(F)(c),Y;r$2147483646,Y,O;r$-2147483648,k,W;AN	O,W,O;D	O,O;s	O>>1,Q,Q;r$1,Y,O;X	O,R,O;r	V,O,O;s	O,Q,Q;A	Q,(F)(U);E$8,L,L;AQ$2,M;v	a4;D	L,L;A(F)(L),L;A(F)(J),J;r$2147483646,J,M;r$-2147483648,Y,Q;AN	M,Q,M;D	M,M;s	M>>1,L,L;r$1,J,J;X	J,R,J;r	V,J,J;s	J,L,J;A	J,(F)(c);a6:A	R,(F)(G);C	l,J;S	a1;a7:E$1600,Q,U;D	U,U;A(F)(U),U;E$16,Q,Q;D	Q,Q;A(F)(Q),M;r$1,O,Q;X	Q,V,Q;r	c,Q,Q;s	Q,U,Q;r$2147483646,M,U;r$-2147483648,O,O;AN	U,O,U;D	U,U;s	U>>1,Q,Q;A	Q,(F)(Y);E$8,L,L;a8:E	L,K,Q;E$1596,Q,U;D	U,U;A(F)(U),U;E$12,Q,Y;D	Y,Y;A(F)(Y),O;E$8,Q,W;D	W,W;r$1,M,R;C	l,V;X	R,V,R;C$-1727483681,c;r	c,R,R;s	R,U,U;r$2147483646,O,R;r$-2147483648,M,M;AN	R,M,M;D	M,M;s	M>>1,U,M;A	M,(F)(W);T$904,L;v	a7;X$896,Q,L;C$-396,M;S	aa;a9:E$2,M,M;C	Y,O;aa:D	L,Q;A(F)(Q),Q;E$912,L,U;E$908,L,Y;D	Y,Y;r$1,O,W;X	W,V,W;r	c,W,W;s	W,Q,Q;r$-2147483648,O,O;E$4,L,W;D	W,W;E$916,L,R;D	R,R;D	U,U;A(F)(U),k;r$2147483646,k,n;AN	n,O,O;D	O,O;s	O>>1,Q,Q;A	Q,(F)(Y);A(F)(W),Q;A(F)(R),Y;r$1,k,O;X	O,V,O;r	c,O,O;s	O,Q,Q;r$2147483646,Y,O;r$-2147483648,k,W;AN	O,W,O;D	O,O;s	O>>1,Q,Q;A	Q,(F)(U);E$8,L,L;AQ$2,M;v	a9;D	L,L;A(F)(L),L;A(F)(J),J;r$1,Y,M;X	M,V,M;r	c,M,M;s	M,L,L;r$2147483646,J,J;r$-2147483648,Y,M;AN	J,M,J;D	J,J;s	J>>1,L,J;A	J,(F)(R);C	l,R;S	a6

TEXT ·Fn6034(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+304(SB),J;A(G)(J),J;N	K,a3;E$20,J,K;D	K,K;E$8,J,L;D	L,L;j(G)(L),L;E$32,J,M;A(G)(K),K;AO$2,L,a1;Z	K,a0;E$16,J,L;D	L,L;A(G)(L),L;E$8,L,L;C	l,Q;S	bd;a0:D	M,K;A	l,(G)(K);S	a3;a1:Z	K,a2;E$16,J,L;D	L,L;A(G)(L),L;E$8,L,L;C	l,Q;S	b9;a2:D	M,K;A	l,(G)(K);a3:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,80a;E$32,J,K;A	K,72a;S	a5;a4:C	K,F
A	l0+8(FP),H
A	72a,K;A	80a,J;a5:E$20,J,L;D	L,L;D	K,M;E$8,J,Q;D	Q,Q;A(G)(L),L;A(G)(M),U;A(G)(Q),Q;AO$2,Q,a7;T	L,U;Aq	a6;C	l,Y;S	ae;a6:E$16,J,Y;D	Y,Y;A(G)(Y),Y;E	U<<4,Y,Y;E$8,Y,Y;C	U,O;S	b7;a7:T	L,U;Aq	a8;C	l,Y;S	ae;a8:E$16,J,Y;D	Y,Y;A(G)(Y),Y;E	U<<5,Y,Y;E$8,Y,Y;C	U,O;S	aa;a9:E$32,Y,Y;aa:D	Y,W;j(G)(W),W;N	W,ab;E$1,U,U;T	U,L;v	a9;C	O,U;C	l,Y;S	ae;ab:T	L,U;Aq	ac;C	O,U;C	l,Y;S	ae;ac:E$16,J,Y;D	Y,Y;A(G)(Y),Y;AO$2,Q,ad;E	U<<4,Y,U;S	af;ad:E	U<<5,Y,U;C	U,Y;C	O,U;ae:C	U,O;C	Y,U;af:Z	U,ap;AO$2,Q,ag;T	L,O;AJ	ah;E$16,J,Y;D	Y,Y;A(G)(Y),Y;E	O<<4,Y,Y;E$8,Y,Y;S	b5;ag:T	L,O;AJ	ah;E$16,J,Y;D	Y,Y;A(G)(Y),Y;E	O<<5,Y,Y;E$8,Y,Y;S	au;ah:E$8,U,L;D	L,L;j(G)(L),L;T$6,L;AA	ai;A	U,76a;C	U,H;C F,8a;A H,16a;P ·gcasmFwdFn13646(SB)
C	m+0(FP),F
A	40(F),K;N	K,aq;C	32(F),G
A	l0+8(FP),H
A	76a,U;ai:D	U,K;A(G)(K),K;A	K,84a;E$20,K,K;A	K,100a;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;N	F,aj
A	l0+8(FP),F
A	100a,H;C	l,J;S	ao;aj:A	100a,H;D	H,J;j(G)(J),J;N	J,ak
A	l0+8(FP),F
C	l,J;C	F,Q;S	an;ak:A	84a,L;E$21,L,L;X$1,F,M
A	l0+8(FP),Q
C	Q,F;S	am;al:E$1,L,L;X$1,M,M;am:D	Q,U;j(G)(U),U;T	U,J;v	an;Z	U,an;Z	M,an;D	L,J;j(G)(J),J;E$1,Q,Q;N	J,al;C	l,J;an:D	Q,L;j(G)(L),L;X	L,J,J;ao:N	J,a4;S	ar;ap:C	l,F
A F,r0+16(FP)
g(f)
aq:C	l,F
A F,r0+16(FP)
g(f)
ar:C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,88a;E$1,F,H;A	H,96a
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;Z	F,as;A	88a,J;AQ$1,J;AA	as;A	F,92a;C	F,H;A	100a,K;A	96a,G
C	m+0(FP),F
C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	92a,F;as:
A F,r0+16(FP)
g(f)
at:E$32,Y,Y;au:D	Y,W;j(G)(W),W;N	W,av;E$1,O,O;T	O,L;v	at;S	ah;av:T	L,O;AJ	ah;X$1,L,Y;AO$2,Q,aw;T	Y,O;AA	ax;E$16,J,Q;D	Q,Q;A(G)(Q),Q;E	O<<4,Q,Q;E$24,Q,Q;E$1,O,Y;S	b2;aw:T	Y,O;AA	ax;E$16,J,Q;D	Q,Q;A(G)(Q),Q;E	O<<5,Q,Q;E$40,Q,Q;E$1,O,Y;S	az;ax:A	L,(G)(M);S	ah;ay:E$32,Q,Q;az:D	Q,O;j(G)(O),O;N	O,b0;E$1,Y,Y;T	Y,L;v	ay;S	ax;b0:C	Y,L;S	ax;b1:E$16,Q,Q;b2:D	Q,O;j(G)(O),O;N	O,b3;E$1,Y,Y;T	Y,L;v	b1;S	ax;b3:C	Y,L;S	ax;b4:E$16,Y,Y;b5:D	Y,W;j(G)(W),W;N	W,av;E$1,O,O;T	O,L;v	b4;S	ah;b6:E$16,Y,Y;b7:D	Y,W;j(G)(W),W;N	W,ab;E$1,U,U;T	U,L;v	b6;C	O,U;C	l,Y;S	ae;b8:E$32,L,L;b9:D	L,U;j(G)(U),U;N	U,ba;E$1,Q,Q;T	Q,K;v	b8;S	bb;ba:D	M,K;A	Q,(G)(K);S	a3;bb:C	K,Q;S	ba;bc:E$16,L,L;bd:D	L,U;j(G)(U),U;N	U,ba;E$1,Q,Q;T	Q,K;v	bc;S	bb

TEXT ·Fn604(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),J;A	J,92a;X$16,J,J;A	J,80(F);z	·_consts+32(SB),(J,L);A(G)(J),H;A(G)(L),K;C F,8a;d(H,K),16a;P ·gcasmFwdFn17524(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a2;C	32(G),Q;A	92a,U;X$4,U,Y;D	Y,Y;A	F,(Q)(Y);N	F,a0;C	l,H;S	a4;a0:C	Y,96a;X$4,U,J;C	G,F;C$11080,H;C$9212818,K
A	l0+8(FP),G
C	l,L;C	l,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn19127(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a2;C	32(Q),K;C	96a,G;A(K)(G),H;Z	F,a1;C	Q,G;A	92a,U;S	a4;a1:C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn17520(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+16(FP)
g(f)
a3:C	K,G;A	92a,U;C	l,H;a4:A	U,80(G);C	H,F
A F,r0+16(FP)
g(f)

TEXT ·Fn6597(SB),$96-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;E$120,H,Q;D	Q,Q;A(M)(Q),Q;T$2,Q;v	a4
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
A	80(F),M;A	M,68a;X$48,M,H;A	H,76a;A	H,80(F);C	J,K;C	L,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn14975(SB);A 32a,F
C	m+0(FP),L
C	32(L),M;A	68a,Q;X$28,Q,U;D	U,U;A(M)(U),U;A	76a,Y;D	Y,Y;C(M)(Y),Y;A	Q,80(L);T$1,U;AF	NE,Y,l,Q;T$0,F;C$-2,U;AF	NE,U,Q,H;C$2147483647,Q;AC	Q,H;Af	a0
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
S	a4;a0:C	H,80a;C	L,F;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;A	F,72a;C	F,H
A	l3+20(FP),G
A	l4+24(FP),J
C	K,F;C	80a,K;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn14978(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;C	32(L),K
A	l2+16(FP),G
D	G,J;A	F,(K)(J);AQ$120,F;Aa	a1;D	F,J;C	80a,M;AC	J,M;AA	a5;a1:C	L,F;A	72a,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:C	32(K),M
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
a4:D	G,H;A	L,(M)(H);D	K,H;A	J,(M)(H);C	l,F
A F,r0+32(FP)
g(f)
a5:
A	l1+12(FP),H
D	H,H;A	72a,G;A	G,(K)(H);C$1,F
A F,r0+32(FP)
g(f)

TEXT ·Fn6612(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$8,H,L;D	L,L;j(J)(L),L;T$1,L;AA	a3;T$6,L;v	a2;D	H,L;A(J)(L),M;E$16,M,Q;D	Q,Q;A(J)(Q),Q;T$1,Q;v	a0;E$20,M,M;D	M,M;j(J)(M),M;T$48,M;AK	EQ,M;S	a1;a0:C	l,M;a1:D	K,Q;u	M,(J)(Q);A(J)(L),J;E$20,J,H;C	l,K;C$10,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37978(SB);C 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a4
C F,r0+16(FP)
g(f)
a2:D	H,H;C(J)(H),G;D	K,K;AC$0,G;AK	EQ,G;u	G,(J)(K);C(J)(H),F
C F,r0+16(FP)
g(f)
a3:
A	K,l1+12(FP)
C F,8a;A H,16a;P ·gcasmFwdFn13640(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:C	l,F
C F,r0+16(FP)
g(f)
a5:C	32(K),H
A	l1+12(FP),K
D	K,K;u	l,(H)(K);C	l,F
C F,r0+16(FP)
g(f)

TEXT ·Fn6698(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C F,8a;P ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,92a;C	H,F;C F,8a;P ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;C	32(H),Q;A	92a,L;E$8,L,U;D	U,U;C$775,Y;A	Y,(Q)(U);D	L,U;C	U,96a;A	F,(Q)(U);C	H,F
A	l0+8(FP),H
A	l1+12(FP),K
C$9195952,G;C$4,J;C$4982,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn6695(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a1;AO$31,F,a3;C	32(Q),K;A	92a,H;E$9,H,G;D	G,G;j(K)(G),G;Z	G,a0;C	96a,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a0;A(K)(G),H;C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;A	92a,H;C	F,Q;a0:C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),F
A	l1+12(FP),H
E$8,H,H;D	H,H;C$2,K;A	K,(F)(H);a3:
g(f)

TEXT ·Fn6704(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C F,8a;P ·gcasmFwdFn11435(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,92a;C	H,F;C F,8a;P ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;C	32(H),Q;A	92a,L;E$8,L,U;D	U,U;C$775,Y;A	Y,(Q)(U);D	L,U;C	U,96a;A	F,(Q)(U);C	H,F
A	l0+8(FP),H
A	l1+12(FP),K
C$9174068,G;C$6,J;C$4984,M;C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;P ·gcasmFwdFn6702(SB);A 40a,F
C	m+0(FP),Q
A	40(Q),U;N	U,a1;AQ$1,F;v	a3;C	32(Q),K;A	92a,H;E$9,H,G;D	G,G;j(K)(G),G;Z	G,a0;C	96a,G;A(K)(G),J;D	J,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a0;A(K)(G),H;C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn13802(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;A	92a,H;C	F,Q;a0:C	Q,F;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),F
A	l1+12(FP),H
E$8,H,H;D	H,H;C$2,K;A	K,(F)(H);a3:
g(f)

TEXT ·Fn673(SB),$48-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),J;X	J,G,J;C	32(F),L;T$65536,J;AU	a0;P Hp16(SB);S	ac;a0:X$32,G,G;A	G,80(F);Z	H,a4
C	F,m+0(FP)
A	H,l0+8(FP)
E$24,H,G;D	G,G;A(L)(G),G;Z	G,a1;E$8,H,J;D	J,J;E$4,H,M;D	M,M;A(L)(M),M;z	56(F),(Q,U);A(L)(J),K;AC	U,M;AJ	ab;E	M<<4,Q,J;z(J),(J,AD);C	Ty4(SB),L;AC	L,J;v	aa;C(AD),J;C	G,H;P(J)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),L
A	l0+8(FP),H
a1:E$49,H,G;D	G,G;j(L)(G),G;AO$0,G,a2;E$16,H,G;D	G,G;E$8,H,J;D	J,J;E$4,H,M;D	M,M;A(L)(M),M;z	56(F),(Q,U);A(L)(G),G;A(L)(J),K;AC	U,M;AJ	a9;E	M<<4,Q,J;z(J),(J,AD);C	Ty4(SB),L;AC	L,J;v	a8;C(AD),J;C	G,H;P(J)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),L
A	l0+8(FP),H
a2:E$8,H,G;D	G,G;E$4,H,J;D	J,J;A(L)(J),J;z	56(F),(M,Q);A(L)(G),K;AC	Q,J;AJ	a7;E	J<<4,M,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a6;C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a5;a3:
g(f)
a4:C	F,G;a5:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);a9:P	Tbnd(SB);aa:C	J,F;C	L,H;C	Ty2(SB),K;P	Tsig(SB);ab:P	Tbnd(SB);ac:S	ac

TEXT ·Fn7029(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;Z	H,a0
C	F,m+0(FP)
Z	K,a1
A	H,l0+8(FP)
C	32(F),G;C	H,J;S	a4;a0:
g(f)
a1:C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a0;a2:
g(f)
a3:X$1,K,K;E$4,H,H;a4:D	H,L;A(G)(L),L;E$4,L,M;D	M,M;A(G)(M),M;AW$6,M,a6;D	L,Q;A(G)(Q),U;X$1,U,Y;A	Y,(G)(Q);T$1,U;v	a6;A	H,52a;A	K,48a;AO$7,M,a5;C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	52a,H;A	48a,K
A	l0+8(FP),J
S	a6;a5:C	L,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;A	52a,H;A	48a,K
A	l0+8(FP),J
a6:T$1,K;v	a3;C	J,H;S	a1

TEXT ·Fn7078(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a3;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,L;D	L,L;A(J)(L),L;N	L,a1;C	·_consts+312(SB),L;A(J)(L),L;Z	L,a0;E$16,L,L;D	L,L;A(J)(L),L;C	·_consts+320(SB),M;A(J)(M),J;T	L,J;AA	a2;a0:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4
g(f)
a1:E$20,L,F;D	F,F;A(J)(F),F;E$4,L,H;D	H,H;A(J)(H),H;E$8,K,G;D	G,G;C$4,L;A	L,(J)(G);D	K,K;q$14,H,$1,H;E	F,H,F;D	F,F;C	F,(J)(K);a2:
g(f)
a3:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn7086(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a2;E$16,H,L;D	L,L;A(J)(L),L;X$32,L,L;D	L,L;A(J)(L),L;E$48,L,L;D	L,L;A(J)(L),L;Z	L,a1;E$12,L,F;D	F,F;A(J)(F),F;E$104,F,F;D	F,F;A(J)(F),F;D	K,H;A	F,(J)(H);E$4,F,H;D	H,H;j(J)(H),H;AO$6,H,a0;E$8,K,F;D	F,F;C$6,H;A	H,(J)(F)
g(f)
a0:D	F,F;A(J)(F),H;E$1,H,H;A	H,(J)(F);E$8,K,F;D	F,F;C$262,H;A	H,(J)(F)
g(f)
a1:C	·_consts+320(SB),L;A(J)(L),H;C$8643020,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn7104(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a3;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,L;D	L,L;A(J)(L),L;N	L,a1;C	·_consts+312(SB),L;A(J)(L),L;Z	L,a0;E$16,L,L;D	L,L;A(J)(L),L;C	·_consts+320(SB),M;A(J)(M),J;T	L,J;AA	a2;a0:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4
g(f)
a1:E$8,L,F;D	F,F;A(J)(F),F;E$8,F,F;D	F,F;A(J)(F),F;r$2,F,H;q$1,H,$31,H;r$33554431,F,F;E$8,K,K;D	K,K;T$0,H;C$3,H;C$2,G;AF	NE,H,G,G;T$0,F;AF	NE,G,H,F;A	F,(J)(K);a2:
g(f)
a3:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn7251(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a5;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,L;D	L,L;A(J)(L),L;N	L,a1;C	·_consts+312(SB),L;A(J)(L),L;Z	L,a0;E$16,L,L;D	L,L;A(J)(L),L;C	·_consts+320(SB),M;A(J)(M),J;T	L,J;AA	a4;a0:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6
g(f)
a1:D	L,F;A(J)(F),F;Z	F,a2;E$4,F,F;D	F,F;D(J)(F),F;C$7927,H;r	H,F,F;S	a3;a2:C$1,F;a3:E$8,K,H;D	H,H;C$4,G;A	G,(J)(H);D	K,H;C	F,(J)(H);a4:
g(f)
a5:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7266(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a5;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,L;D	L,L;A(J)(L),L;N	L,a1;C	·_consts+312(SB),L;A(J)(L),L;Z	L,a0;E$16,L,L;D	L,L;A(J)(L),L;C	·_consts+320(SB),M;A(J)(M),J;T	L,J;AA	a4;a0:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6
g(f)
a1:D	L,F;A(J)(F),F;Z	F,a2;E$28,F,F;D	F,F;A(J)(F),F;r$33554431,F,F;T$0,F;C$3,F;C$2,H;AF	NE,F,H,F;S	a3;a2:C$2,F;a3:E$8,K,H;D	H,H;A	F,(J)(H);a4:
g(f)
a5:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7303(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a2;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,L;D	L,L;A(J)(L),L;Z	L,a0;E$4,L,F;D	F,F;A(J)(F),F;D	F,F;A(J)(F),F;E$16,F,H;D	H,H;A(J)(H),H;N	H,a8;C	l,F;S	a6;a0:C	·_consts+312(SB),L;A(J)(L),L;Z	L,a1;E$16,L,L;D	L,L;A(J)(L),L;C	·_consts+320(SB),M;A(J)(M),J;T	L,J;AA	a5;a1:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)
a5:
g(f)
a6:E$8,K,H;D	H,H;T$0,F;C$3,F;C$2,K;AF	NE,F,K,F;A	F,(J)(H);S	a5;a7:X$1,H,H;a8:E	F,H,G;E$19,G,G;D	G,L;j(J)(L),L;T$92,L;AA	a9;T$1,H;v	a7;C	l,F;S	a6;a9:C	G,F;S	a6

TEXT ·Fn7310(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,96a;X$16,G,G;A	G,100a;A	G,80(F);C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn7170(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),L;C	·_consts+312(SB),M;A(L)(M),M;N	M,a3
A	l0+8(FP),M
E$16,M,M;D	M,M;A(L)(M),M;X$16,M,M;D	M,M;A(L)(M),M;Z	M,a0;E$19,M,Q;D	Q,Q;j(L)(Q),Q;AW$4,Q,a3;E$4,M,M;D	M,M;A(L)(M),M;A	100a,J;D	J,Q;A	M,(L)(Q);C	·_consts+320(SB),M;A(L)(M),H;C$-1,K;C$8769380,G;C F,8a;A H,16a;C K,24a;d(G,J),32a;P ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),M;N	M,a1;C	L,F;S	a3;a0:C	l,H;C$8521472,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;Z	L,a2;a1:
g(f)
a2:C	J,F;a3:A	96a,H;A	H,80(F)
g(f)

TEXT ·Fn7605(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;A	H,44a;E$12,H,G;D	G,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;A	44a,H;a0:E$16,H,G;D	G,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;A	44a,H;a1:D	H,G;A(K)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;A	44a,H;a2:E$4,H,G;D	G,G;A(K)(G),G;Z	G,a3;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;A	44a,H;a3:E$8,H,G;D	G,G;A(K)(G),G;Z	G,a4;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;A	44a,H;a4:E$28,H,G;D	G,G;A(K)(G),K;Z	K,a5;C	G,48a;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;C	32(F),K;C	48a,G;A(K)(G),H;C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6;A	44a,H;a5:C F,8a;A H,16a;P ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a6
g(f)
a6:
g(f)

TEXT ·Fn7689(SB),$80-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	32(F),J;S	a3;a0:C	l,F;a1:
A F,r0+24(FP)
g(f)
a2:C	L,H;a3:A	H,68a;Z	K,a5;E$8,H,L;D	L,L;A(J)(L),L;Z	L,a8;C	L,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,a4;C	G,F;A	68a,H
A	l1+12(FP),K
A	l2+16(FP),G
S	a8;a4:C	G,F;A	68a,H
A	l1+12(FP),K
A	l2+16(FP),G
a5:Z	G,ab;E$36,H,L;D	L,L;A(J)(L),L;N	L,a7;C	l,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn15433(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,aa;C	32(G),J;N	F,a6;C	G,F;A	68a,H
A	l1+12(FP),K
A	l2+16(FP),G
S	a8;a6:
A	l2+16(FP),G
C	F,L
C	m+0(FP),F
a7:E$8,L,L;D	L,L;A(J)(L),H;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37990(SB);A 24a,F;Z	F,a9
C	m+0(FP),F
C	32(F),J;A	68a,H
A	l1+12(FP),K
A	l2+16(FP),G
a8:E$24,H,L;D	L,L;A(J)(L),L;N	L,a2;S	a0;a9:A	68a,F;S	a1;aa:C	l,F
A F,r0+24(FP)
g(f)
ab:C	H,F;S	a1

TEXT ·Fn771(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a2;E$16,H,L;D	L,L;A(J)(L),L;X$12,L,M;D	M,M;A(J)(M),M;Z	M,a1;X$8,L,M;D	M,M;j(J)(M),M;Z	M,a1;X$16,L,L;D	L,L;A(J)(L),L;N	L,a0;C	l,H;C$9048257,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a0:E$8,K,F;D	F,F;D	K,H;E$16,L,K;D	K,K;AG(J)(K),K;C$4,G;A	G,(J)(F);A	K,F;C	F,(J)(H)
g(f)
a1:C	l,H;C$9048417,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn7738(SB),$144-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,116a;X$16,L,G;A	G,80(F);X$4,L,M;D	M,M;C	M,128a;A	l,(J)(M);X$8,L,M;D	M,M;C	M,120a;A	l,(J)(M);E$28,H,M;D	M,M;A(J)(M),H;D	G,M;X$4,L,Q;A	Q,(J)(M);X$12,L,M;D	M,M;X$8,L,L;A	L,(J)(M);C$8835352,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;AQ$1,F;AA	a2;C	32(J),W;C	128a,R;A(W)(R),H;C	120a,R;A(W)(R),K;C	J,F;C	l,G;C	l,J;C	l,L;C	l,M;C	l,Q;C	l,U
A	l0+8(FP),Y
A	l1+12(FP),O
C F,8a;d(H,K),16a;d(G,J),24a;d(L,M),32a;d(Q,U),40a;d(Y,O),48a;P ·gcasmFwdFn7739(SB)
C	m+0(FP),W
A	40(W),R;Z	R,a1;a0:
g(f)
a1:C	W,J;a2:A	116a,F;A	F,80(J)
g(f)

TEXT ·Fn7760(SB),$112-20
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;E$24,H,G;D	G,G;C	G,96a;A(K)(G),G;E$16,H,J;D	J,J;A(K)(J),K;MVN	K,K;q$30,K,$1,K;X	K,G,K;AV$4,K,K;E$80,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,68a;C	32(K),G;E$24,F,J;D	J,J;C	J,88a;C	l,(G)(J);E$16,F,J;D	J,J;C	l,(G)(J);E$8,F,J;D	J,J;C	J,80a;C	l,(G)(J);D	F,J;C	J,72a;C	l,(G)(J);E$32,F,H;A	H,64a;C	K,F
A	l0+8(FP),K
C F,8a;d(H,K),16a;P ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),J;N	J,a3;C	32(G),H;A	68a,K;E$56,K,G;D	G,G;A	l,(H)(G);C	96a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),J
E$19,J,L;D	L,L;j(H)(L),L;AO$1,L,a0;E$216,J,L;D	L,L;A(H)(L),L;N	L,a1;a0:E$32,J,L;S	a2;a1:C	·_consts+80(SB),M;A(H)(M),M;E	L,M,M;D	M,M;A(H)(M),L;a2:D	L,L;A(H)(L),L;D	J,J;j(H)(J),J;E$64,K,K;E	G<<4,L,M;T$1,J;v	ab;r$3,G,J;N	J,a9;S	a5;a3:C	l,F
A F,r0+16(FP)
g(f)
a4:C	88a,K;A	l,(H)(K);C	80a,K;C$4294967296,G;C	G,(H)(K);C	72a,K;C$4294967295,G;C	G,(H)(K);A	64a,F
A F,r0+16(FP)
g(f)
a5:X$1,G,G;r$268435455,G,G;T$3,G;AJ	a7;S	a4;a6:E$64,K,K;C	G,L;a7:E$8,L,G;D	G,G;C(H)(G),G;E$8,K,J;D	J,J;C	G,(H)(J);D	L,G;C(H)(G),G;D	K,J;C	G,(H)(J);E$24,L,G;D	G,G;C(H)(G),G;E$24,K,J;D	J,J;C	G,(H)(J);E$16,L,G;D	G,G;C(H)(G),G;E$16,K,J;D	J,J;C	G,(H)(J);E$40,L,G;D	G,G;C(H)(G),G;E$40,K,J;D	J,J;C	G,(H)(J);E$32,L,G;D	G,G;C(H)(G),G;E$32,K,J;D	J,J;C	G,(H)(J);E$48,L,G;D	G,G;C(H)(G),G;E$48,K,J;D	J,J;C	G,(H)(J);E$56,L,G;D	G,G;C(H)(G),G;E$56,K,J;D	J,J;C	G,(H)(J);E$64,L,G;T	G,M;v	a6;S	a4;a8:X$1,J,J;a9:E$8,L,Q;D	Q,Q;C(H)(Q),Q;E$8,K,U;D	U,U;C	Q,(H)(U);D	L,Q;C(H)(Q),Q;D	K,U;C	Q,(H)(U);E$16,K,K;E$16,L,L;T$1,J;v	a8;S	a5;aa:E$16,K,K;C	G,L;ab:E$4,L,G;D	G,G;A(H)(G),G;D	L,J;A(H)(J),J;E$8,L,Q;D	Q,Q;A(H)(Q),Q;E$8,K,U;D	U,U;A	Q,(H)(U);E$4,K,U;D	U,U;A	G,(H)(U);D	K,G;A	J,(H)(G);AS$65280,Q;AA	ac;D	J,G;A(H)(G),J;E$1,J,J;A	J,(H)(G);ac:E$12,L,G;D	G,G;A(H)(G),G;E$12,K,J;D	J,J;A	G,(H)(J);E$16,L,G;T	G,M;v	aa;S	a4

TEXT ·Fn7841(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$32,L,G;A	G,80(F);E$8,H,M;D	M,M;j(J)(M),M;T$7,M;v	a1;D	H,M;A(J)(M),M;E$24,M,M;D	M,M;A(J)(M),M;Z	M,a0;AV$2,M,H;S	a2;a0:D	G,L;C$8422239,M;A	M,(J)(L);C	K,H;C$8635152,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn7818(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,F;A	68a,L;C$-1,H;S	a2;a1:X$16,L,M;D	M,M;C$8913584,Q;A	Q,(J)(M);X$16,L,G;C	K,H;C$8635152,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn7818(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;C	J,F;A	68a,L;C$-1,H;a2:A	L,80(F);C	H,F
A F,r0+16(FP)
g(f)
a3:C	l,F
A F,r0+16(FP)
g(f)

TEXT ·Fn7879(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;X$48,H,H;A	H,52a;A	H,80(F);C F,8a;P ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,J;X$12,J,L;D	L,L;C$9066992,M;A	M,(G)(L);X$16,J,L;D	L,L;C$8466583,M;A	M,(G)(L);X$16,J,K;C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,J;X$28,J,L;D	L,L;C$9408452,M;A	M,(G)(L);X$32,J,L;D	L,L;C$8741107,M;A	M,(G)(L);X$32,J,K;C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,J;X$44,J,J;D	J,J;C$9408452,L;A	L,(G)(J);A	52a,K;D	K,J;C$8740935,L;A	L,(G)(J);C$2,H;C F,8a;d(H,K),16a;P ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;P ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),K;Z	K,a1;a0:
g(f)
a1:A	48a,F;A	F,80(H)
g(f)

TEXT ·Fn7919(SB),$112-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,100a;X$48,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$36,L,M;D	M,M;X$16,L,Q;A	Q,(J)(M);X$40,L,M;D	M,M;X$24,L,Q;A	Q,(J)(M);X$44,L,M;D	M,M;X$28,L,Q;A	Q,(J)(M);D	G,M;X$4,L,L;A	L,(J)(M);C$8794247,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a0;AQ$1,F;AA	a2;C	32(J),L;A	100a,M;X$4,M,Q;D	Q,Q;A(L)(Q),H;X$24,M,Q;D	Q,Q;C(L)(Q),K;X$16,M,M;D	M,M;A(L)(M),G;C	J,F;C F,8a;A H,16a;C K,24a;A G,32a;P ·gcasmFwdFn36965(SB);A 40a,F
C	m+0(FP),J
A	40(J),L;Z	L,a1;a0:
g(f)
a1:C	32(J),H
A	l1+12(FP),K
E$8,K,K;D	K,K;T$0,F;C$3,F;C$2,G;AF	NE,F,G,F;A	F,(H)(K);a2:A	100a,F;A	F,80(J)
g(f)

TEXT ·Fn7952(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),J;A	J,48a;X$16,J,L;A	L,80(F);E$28,H,M;D	M,M;A(G)(M),G;Z	G,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a1;A	48a,G;S	a3;a0:
A	K,l1+12(FP)
A	L,52a;C	L,H;C$16,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37028(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C F,8a;P ·gcasmFwdFn11438(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;Z	K,a2;a1:
g(f)
a2:C	32(H),K;E$16,F,G;D	G,G;C$16,J;A	J,(K)(G);E$8,F,G;D	G,G;C	l,(K)(G);D	F,G;C$94489280513,J;C	J,(K)(G);E$36,F,G;D	G,G;u	l,(K)(G)
A	l1+12(FP),G
E$8,G,J;D	J,J;C$262,L;A	L,(K)(J);D	G,G;A	F,(K)(G);A	52a,G;D	G,G;C(K)(G),G;E$20,F,J;D	J,J;C	G,(K)(J);A	48a,G;X$8,G,J;D	J,J;C(K)(J),J;E$28,F,F;D	F,F;C	J,(K)(F);a3:A	G,80(H)
g(f)

TEXT ·Fn7965(SB),$128-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,H;D	H,H;A(G)(H),H;Z	H,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
g(f)
a0:
A	K,l1+12(FP)
C F,8a;P ·gcasmFwdFn11440(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,112a;C	32(H),G;E$16,F,J;D	J,J;C$32,L;A	L,(G)(J);E$8,F,J;D	J,J;C	l,(G)(J);D	F,J;C$94489280513,L;C	L,(G)(J);A	80(H),G;A	G,100a;X$64,G,G;A	G,108a;A	G,80(H);C	H,F;C	G,H;C$64,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37028(SB)
C	m+0(FP),F
A	40(F),G;Z	G,a2;a1:
g(f)
a2:A	80(F),G;A	G,64a;X$896,G,J;A	J,116a;A	J,80(F);X$48,G,H;A	H,96a;A	108a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36966(SB);A	64a,G;X$96,G,H;A	H,92a;A	100a,G;X$32,G,K
C	m+0(FP),F
C F,8a;d(H,K),16a;P ·gcasmFwdFn36966(SB);A	64a,G;X$576,G,H;A	H,88a
C	m+0(FP),F
A	96a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36993(SB);A	64a,G;X$736,G,H;A	H,84a
C	m+0(FP),F
A	92a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36993(SB);A	64a,G;X$256,G,H;A	H,80a
C	m+0(FP),F
A	84a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36975(SB);A	64a,G;X$416,G,H;A	H,104a
C	m+0(FP),F
A	88a,K;A	80a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36971(SB);A	64a,G;X$296,G,G;A	G,76a
C	m+0(FP),F
A	116a,H;A	104a,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36970(SB);A	64a,G;X$376,G,K;A	K,72a;X$336,G,J;A	J,68a;X$856,G,H
C	m+0(FP),F
C	J,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36970(SB);A	64a,G;X$816,G,H
C	m+0(FP),F
A	68a,K;A	76a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36970(SB);A	64a,G;X$776,G,H
C	m+0(FP),F
A	104a,K;A	72a,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn36970(SB);A	112a,G;E$20,G,H
C	m+0(FP),F
A	116a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn36991(SB)
C	m+0(FP),G
C	32(G),J;A	100a,L;A	L,80(G)
A	l1+12(FP),G
E$8,G,L;D	L,L;C$262,M;A	M,(J)(L);D	G,G;A	112a,L;A	L,(J)(G);E$52,L,G;D	G,G;u	l,(J)(G)
g(f)

TEXT ·Fn8024(SB),$80-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A	80(F),L;X$16,L,M;C	32(F),Q;A	M,80(F);Z	G,a0;E$16,K,U;D	U,U;j(Q)(U),U;AW$0,U,a4;a0:Z	J,a1;E$16,K,J;D	J,J;j(Q)(J),J;AO$0,J,a4;a1:E$4,K,J;D	J,J;A(Q)(J),K;D	M,J;A	K,(Q)(J);E$4,K,J;D	J,J;j(Q)(J),J;AO$6,J,a2;C$6,G;S	a3;a2:D	K,J;A(Q)(J),U;E$1,U,U;A	U,(Q)(J);C$262,G;a3:
C	F,m+0(FP)
A	L,68a;X$8,L,J;D	J,J;A	G,(Q)(J);C	M,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13284(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a5;C	J,F;A	68a,L;a4:A	L,80(F)
g(f)
a5:
g(f)

TEXT ·Fn8032(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),M;E$28,H,Q;D	Q,Q;A(M)(Q),Q;T$1,Q;v	a1;E$56,H,Q;D	Q,Q;j(M)(Q),Q;E$48,H,U;T$8,Q;AA	a0;C$9,H;C$1,K;C$18,G;S	a2;a0:D	U,F;A(M)(F),F;E$8,F,F;D	F,F;D(M)(F),F;E$8,K,H;D	H,H;C$4,G;A	G,(M)(H);D	K,H;C	F,(M)(H)
g(f)
a1:C$1,H;C	H,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C$1,H;C	l,K;C	l,G;C	l,U;a2:C	G,J;C	U,L;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a3
g(f)
a3:
g(f)

TEXT ·Fn8083(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;E$16,H,G;D	G,G;A(K)(G),K;A	K,72a;X$56,K,H;A	H,68a;C F,8a;A H,16a;P ·gcasmFwdFn8039(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),G
A	l0+8(FP),J
E$28,J,J;D	J,J;A(G)(J),J;N	J,a3;D	F,J;A	72a,L;X$36,L,L;D	L,L;A(G)(L),M;A(G)(J),H;AQ$1,M;v	a0;A	H,76a;C	L,80a;C	K,F;A	68a,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn8050(SB)
C	m+0(FP),G
A	40(G),J;N	J,a4;C	32(G),G;C	80a,F;A(G)(F),M;A	76a,H;a0:C	·_consts+328(SB),F;A(G)(F),F;E$20,H,K;D	K,K;AV$2,M,J;E	J<<1,J,J;E	F,J,F;E$4,F,F;D	F,F;E$8,H,J;D	J,J;A(G)(K),K;A(G)(F),F;A(G)(J),J;AW$2,J,a1;T	K,F;AJ	a8;E$16,H,L;D	L,L;A(G)(L),L;E	F<<5,L,L;E$8,L,L;S	ac;a1:T	K,F;AJ	a2;E$16,H,L;D	L,L;A(G)(L),L;E	F<<4,L,L;E$8,L,L;S	a7;a2:C$3,F;S	a5;a3:C	K,F;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a4
g(f)
a4:
g(f)
a5:
A	l1+12(FP),H
E$8,H,H;D	H,H;T$3,F;C$2,F;C$3,K;AF	EQ,F,K,F;A	F,(G)(H)
g(f)
a6:E$16,L,L;a7:D	L,M;j(G)(M),M;N	M,a8;E$1,F,F;T	F,K;v	a6;C$3,F;S	a5;a8:T	K,F;C$3,K;C$2,L;AF	HS,K,L,M;AO$2,J,a9;C	M,F;S	a5;a9:Aq	aa;C	M,F;S	a5;aa:E$16,H,H;D	H,H;A(G)(H),H;E	F<<5,H,H;E$24,H,H;D	H,H;A(G)(H),H;T$0,H;C$1,H;AF	NE,H,L,F;S	a5;ab:E$32,L,L;ac:D	L,M;j(G)(M),M;N	M,a8;E$1,F,F;T	F,K;v	ab;C$3,F;S	a5

TEXT ·Fn8099(SB),$112-36
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
A l4+24(FP),L
C	32(F),M;A	80(F),Q;A	Q,96a;X$16,Q,U;A	U,80(F);X$32,H,Y;D	Y,Y;j(M)(Y),M;AO$1,M,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	J,l3+20(FP)
A	L,l4+24(FP)
A	U,100a;C$2,G;C	l,J;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn13588(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;N	M,a2;Z	F,a1;C	L,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),J
A	l4+24(FP),L
a0:C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn13554(SB);A 40a,F
C	m+0(FP),M
A	40(M),Q;Z	Q,a4;S	a2;a1:C	32(L),M;A	100a,K;D	K,Q
A	l1+12(FP),U
A	U,(M)(Q);E$4,U,Q;D	Q,Q;A(M)(Q),Q;r$64,Q,Q;A	96a,U;X$8,U,U;D	U,U;T$0,Q;C$6,Q;C$262,Y;AF	NE,Q,Y,Q;A	Q,(M)(U);C	L,F
A	l0+8(FP),H
A	l2+16(FP),G
A	l4+24(FP),J
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn8088(SB);A 32a,F
C	m+0(FP),L
A	40(L),M;Z	M,a3;a2:C	l,F
A F,r0+32(FP)
g(f)
a3:C	L,M;a4:A	96a,H;A	H,80(M)
A F,r0+32(FP)
g(f)

TEXT ·Fn8130(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a5;E$16,H,L;D	L,L;A(J)(L),L;C$4128,M;X	M,L,M;D	M,M;A(J)(M),M;Z	M,a4;C$4100,F;X	F,L,F;D	F,F;j(J)(F),F;T$46,F;AA	a0;C$2,F;S	a3;a0:C$4099,F;X	F,L,F;D	F,F;j(J)(F),F;Z	F,a2;T$46,F;AA	a1;C$2,F;S	a3;a1:C$4098,F;X	F,L,F;D	F,F;j(J)(F),F;Z	F,a2;C$2,F;S	a3;a2:C$3,F;a3:E$8,K,H;D	H,H;A	F,(J)(H)
g(f)
a4:C	l,H;C$9022530,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a6
g(f)
a5:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn8167(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a6;E$16,H,L;D	L,L;A(J)(L),L;C$4128,M;X	M,L,L;D	L,L;A(J)(L),L;Z	L,a0;D	L,M;A(J)(M),M;C$23672768,Q;T	Q,M;AA	a1;a0:C	l,H;C$9022708,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a7
g(f)
a1:E$4,L,F;D	F,F;A(J)(F),F;Z	F,a4;E$80,F,H;D	H,H;j(J)(H),H;Z	H,a2;C$76,H;S	a3;a2:C	l,H;a3:E	F,H,F;D	F,F;A(J)(F),F;S	a5;a4:C	l,F;a5:E$8,K,H;D	H,H;C$4,G;A	G,(J)(H);D	K,H;A	F,F;C	F,(J)(H)
g(f)
a6:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a8;a7:
g(f)
a8:
g(f)

TEXT ·Fn8174(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),J;N	J,a4;E$16,H,J;D	J,J;A(G)(J),J;C$4144,L;X	L,J,L;D	L,L;j(G)(L),L;AO$1,L,a2;X$4096,J,F;D	F,F;A(G)(F),F;Z	F,a0;C$3,F;S	a1;a0:C$4104,F;X	F,J,F;D	F,F;j(G)(F),F;T$0,F;C$3,F;C$2,H;AF	NE,F,H,F;a1:E$8,K,H;D	H,H;A	F,(G)(H)
g(f)
a2:C$4128,L;X	L,J,J;D	J,J;A(G)(J),H;Z	H,a3
A	K,l1+12(FP)
C F,8a;A H,16a;P ·gcasmFwdFn11213(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;C	32(K),H
A	l1+12(FP),K
E$8,K,K;D	K,K;T$0,F;C$2,F;C$3,G;AF	NE,F,G,F;A	F,(H)(K)
g(f)
a3:E$8,K,F;D	F,F;C$2,H;A	H,(G)(F)
g(f)
a4:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a6;a5:
g(f)
a6:
g(f)

TEXT ·Fn8277(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),M;A	M,68a;X$16,M,Q;A	Q,80(F);E$16,H,U;D	U,U;A(L)(U),U;C	·_consts+336(SB),Y;A(L)(Y),Y;T	U,Y;AA	a0;E$288,U,U;D	U,U;A(L)(U),U;E$8,U,U;D	U,U;A(L)(U),U;E$12,U,O;D	O,O;A(L)(O),O;T	Y,O;v	a1;a0:X$32,H,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn8271(SB)
C	m+0(FP),J
A	40(J),L;N	L,a3;S	a5;a1:N	K,a2;X$8,M,Y;D	Y,Y;C$1,O;A	O,(L)(Y);C	Q,K;a2:C	G,J;C	K,G;C	H,K;C	U,H;C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn12024(SB)
C	m+0(FP),L
A	40(L),M;Z	M,a4;a3:
g(f)
a4:C	L,J;a5:A	68a,F;A	F,80(J)
g(f)

TEXT ·Fn8305(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a2;E$16,H,L;D	L,L;A(J)(L),L;X$16,L,M;D	M,M;A(J)(M),M;E$20,M,Q;D	Q,Q;j(J)(Q),Q;AW$0,Q,a1;E$16,M,Q;D	Q,Q;A(J)(Q),Q;Z	Q,a0;D	M,M;A(J)(M),M;Z	M,a0;X$12,L,L;D	L,L;A(J)(L),G;C	K,H;C	M,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn8303(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a0:C	·_consts+344(SB),L;A(J)(L),H;C$8695587,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a1:C	·_consts+344(SB),L;A(J)(L),H;C$9477748,K;C	l,G;C F,8a;d(H,K),16a;C G,24a;P ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;N	J,a3
g(f)
a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn8309(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$12,L,M;D	M,M;X$8,L,Q;A	Q,(J)(M);D	G,M;X$4,L,L;A	L,(J)(M);C$8391203,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;AQ$1,F;AA	a4;C	32(J),G;C	·_consts+312(SB),L;A(G)(L),L;Z	L,a0;C	l,F;S	a3;a0:A	68a,L;X$4,L,M;D	M,M;A(G)(M),H;X$8,L,L;D	L,L;A(G)(L),K;C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn13685(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:
g(f)
a2:C	32(G),H;A	F,F;C	G,J;C	H,G;a3:
A	l1+12(FP),H
E$8,H,K;D	K,K;C$4,L;A	L,(G)(K);D	H,H;C	F,(G)(H);a4:A	68a,F;A	F,80(J)
g(f)

TEXT ·Fn8312(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),L;A	L,68a;X$16,L,G;A	G,80(F);E$28,H,M;D	M,M;A(J)(M),H;X$12,L,M;D	M,M;X$8,L,Q;A	Q,(J)(M);D	G,M;X$4,L,L;A	L,(J)(M);C$8391203,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;N	L,a1;AQ$1,F;AA	a4;C	32(J),G;C	·_consts+312(SB),L;A(G)(L),L;Z	L,a0;C	l,F;S	a3;a0:A	68a,L;X$8,L,M;D	M,M;A(G)(M),H;X$4,L,L;D	L,L;A(G)(L),K;C	J,F;C F,8a;d(H,K),16a;P ·gcasmFwdFn13685(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a2;a1:
g(f)
a2:C	32(G),H;A	F,F;C	G,J;C	H,G;a3:
A	l1+12(FP),H
E$8,H,K;D	K,K;C$4,L;A	L,(G)(K);D	H,H;C	F,(G)(H);a4:A	68a,F;A	F,80(J)
g(f)

TEXT ·Fn8406(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a3;E$16,H,L;D	L,L;A(J)(L),L;X$56,L,M;D	M,M;A(J)(M),M;AQ$1,M;AA	a2;X$40,L,F;D	F,F;C(J)(F),F;Aw$1,F;AA	a0;X$64,L,H;D	H,H;C(J)(H),H;X$48,L,G;D	G,G;C(J)(G),G;X	G,H,H;AC	H,F;AZ	a0;C$2,F;S	a1;a0:X$88,L,F;D	F,F;j(J)(F),F;T$0,F;C$3,F;C$2,H;AF	NE,F,H,F;a1:E$8,K,H;D	H,H;A	F,(J)(H)
g(f)
a2:C	l,H;C$9057933,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4
g(f)
a3:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a5;a4:
g(f)
a5:
g(f)

TEXT ·Fn8429(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),L;X	L,J,L;T$65536,L;AU	a0;P Hp16(SB);S	a7;a0:
C	F,m+0(FP)
C	32(F),L;X$32,J,J;A	J,80(F);E$28,H,J;D	J,J;A(L)(J),J;N	J,a2;E$16,H,J;D	J,J;A(L)(J),J;X$56,J,M;D	M,M;A(L)(M),M;AQ$1,M;AA	a1;X$104,J,G;D	G,G;A(L)(G),H;E$64,H,G;D	G,G;A(L)(G),G;E$4,G,G;D	G,G;A(L)(G),G;z	56(F),(J,L);AC	L,G;AJ	a6;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a5
A	K,l1+12(FP)
C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),H
A	l1+12(FP),G
E$8,G,G;D	G,G;T$0,F;C$2,F;C$3,J;AF	NE,F,J,F;A	F,(H)(G);S	a3;a1:C	l,H;C$9057933,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),L;N	L,a4;C	J,K;S	a3;a2:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a4;C	H,K;a3:A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a4:
g(f)
a5:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:S	a7

TEXT ·Fn8448(SB),$80-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a9;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$64,H,G;D	G,G;A(J)(G),G;E$8,G,G;D	G,G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a8;E	G<<4,J,G;z(G),(G,AD);C	Ty0(SB),J;AC	J,G;v	a7
C	F,m+0(FP)
A	K,l1+12(FP)
C(AD),K;P(K)
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),G;C	·_consts+312(SB),J;A(G)(J),J;Z	J,a1;C$2,F;S	a6;a1:N	F,a2;C$2,F;S	a6;a2:E$9,F,J;D	J,J;j(G)(J),J;Z	J,a3;D	F,J;A(G)(J),J;D	J,J;A(G)(J),L;E$1,L,L;A	L,(G)(J);a3:
A	l1+12(FP),J
D	J,J;A(G)(J),H;C	F,G;C	K,F;C	G,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;Z	J,a5;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	G,K;C	l,F;a6:A	80(K),H;E$32,H,H;A	H,80(K)
A F,r0+16(FP)
g(f)
a7:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);a9:AT$0;S	a9

TEXT ·Fn8465(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a5;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$48,H,G;D	G,G;A(J)(G),G;X$88,G,L;D	L,L;A(J)(L),L;X$84,G,G;D	G,G;A(J)(G),G;AV$3,G,G;E	G<<2,G,G;E	L,G,G;D	G,G;A(J)(G),G;E$64,G,L;D	L,L;A(J)(L),L;E$12,L,L;D	L,L;A(J)(L),L;Z	L,a1;z	56(F),(J,M);AC	M,L;AJ	a4;E	L<<4,J,J;z(J),(J,AD);C	Ty4(SB),H;AC	H,J;v	a3
C	F,m+0(FP)
C(AD),J;C	G,H;P(J)
C	m+0(FP),G
A	40(G),J;Z	J,a2
g(f)
a1:E$72,H,H;D	H,H;C(J)(H),H;E$8,K,G;D	G,G;C$4,L;A	L,(J)(G);D	K,K;C	H,(J)(K);C	F,G;a2:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a3:C	J,F;C	Ty2(SB),K;P	Tsig(SB);a4:P	Tbnd(SB);a5:AT$0;S	a5

TEXT ·Fn8760(SB),$64-12
I
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;A	H,52a;D	H,G;A(K)(G),G;E$4,G,J;D	J,J;j(K)(J),J;AW$6,J,a0;D	G,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a0;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	52a,H;a0:E$4,H,G;D	G,G;A(K)(G),G;Z	G,a1;E$4,G,J;D	J,J;j(K)(J),J;AW$6,J,a1;D	G,J;A(K)(J),L;X$1,L,M;A	M,(K)(J);T$1,L;v	a1;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;a1:C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
g(f)

TEXT ·Fn8850(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,H;D	H,H;A(G)(H),H;Z	H,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
g(f)
a0:
A	K,l1+12(FP)
C F,8a;P ·gcasmFwdFn11022(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,68a;C	F,K;C	H,F;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;E$28,F,K;r$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a3;A	F,72a;C	J,80a;E$20,F,H;C	K,F;A	68a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a3:
A	l1+12(FP),H
E$8,H,K;D	K,K;C$262,L;A	L,(J)(K);D	H,H;A	F,(J)(H);E	G,F,F;E$20,F,F;D	F,F;u	l,(J)(F)
g(f)

TEXT ·Fn8976(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,H;D	H,H;A(G)(H),H;N	H,a2;C	·_consts+352(SB),F;j(G)(F),H;Z	H,a0;z	·_consts+360(SB),(H,J);A(G)(H),H;A(G)(J),J;A(G)(F),F;E$8,K,L;D	L,L;A	F,(G)(L);E$4,K,L;D	L,L;A	J,(G)(L);D	K,K;A	H,(G)(K);AS$65280,F;AA	a1;D	H,F;A(G)(F),H;E$1,H,H;A	H,(G)(F)
g(f)
a0:E$8,K,F;D	F,F;C$1,H;A	H,(G)(F);a1:
g(f)
a2:
C	F,m+0(FP)
C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a3
g(f)
a3:
g(f)

TEXT ·Fn9118(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;T$1,L;v	a3;E$56,H,L;D	L,L;j(J)(L),L;E$48,H,H;T$6,L;v	a0;D	H,L;A(J)(L),J;S	a1;a0:
A	K,l1+12(FP)
A	H,84a;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11520(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;Z	F,a2
A	l1+12(FP),K
C	F,J;C	G,F;a1:C	J,H;C	K,G;C$2,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn9117(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5
g(f)
a2:C	G,F;C$9,H;C$1,K;C$4,G;A	84a,J;S	a4;a3:C$1,H;C	H,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C$1,H;C	l,K;C	l,G;C	l,J;a4:C	J,L;C	G,J;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a5
g(f)
a5:
g(f)

TEXT ·Fn9119(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;T$1,L;v	a3;E$56,H,L;D	L,L;j(J)(L),L;E$48,H,H;T$6,L;v	a0;D	H,L;A(J)(L),J;S	a1;a0:
A	K,l1+12(FP)
A	H,84a;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11520(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;Z	F,a2
A	l1+12(FP),K
C	F,J;C	G,F;a1:C	J,H;C	K,G;C$16,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn9117(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5
g(f)
a2:C	G,F;C$9,H;C$1,K;C$4,G;A	84a,J;S	a4;a3:C$1,H;C	H,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C$1,H;C	l,K;C	l,G;C	l,J;a4:C	J,L;C	G,J;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a5
g(f)
a5:
g(f)

TEXT ·Fn9120(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;T$1,L;v	a3;E$56,H,L;D	L,L;j(J)(L),L;E$48,H,H;T$6,L;v	a0;D	H,L;A(J)(L),J;S	a1;a0:
A	K,l1+12(FP)
A	H,84a;C$1,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11520(SB);A 24a,F
C	m+0(FP),G
A	40(G),J;N	J,a5;Z	F,a2
A	l1+12(FP),K
C	F,J;C	G,F;a1:C	J,H;C	K,G;C$8,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn9117(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5
g(f)
a2:C	G,F;C$9,H;C$1,K;C$4,G;A	84a,J;S	a4;a3:C$1,H;C	H,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C$1,H;C	l,K;C	l,G;C	l,J;a4:C	J,L;C	G,J;C	l,G;C F,8a;d(H,K),16a;d(G,J),24a;A L,32a;P ·gcasmFwdFn11503(SB)
C	m+0(FP),M
A	40(M),M;N	M,a5
g(f)
a5:
g(f)

TEXT ·Fn9392(SB),$96-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),J;E$32,H,L;D	L,L;E$32,H,M;A	M,72a;X	K,G,G;A	G,76a;A(J)(L),L;Z	L,a0;E$16,L,Q;D	Q,Q;A(J)(Q),Q;E	Q,G,U;E$36,H,Y;D	Y,Y;A(J)(Y),Y;T	U,Y;Aa	a2;S	a1;a0:C	G,U;a1:
C	F,m+0(FP)
A	U,68a;C	M,H;C	U,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13743(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J;A	72a,M;D	M,Y;A(J)(Y),L;E$16,L,Y;D	Y,Y;A(J)(Y),Q
A	l1+12(FP),K
A	76a,G;A	68a,U;a2:Z	G,a3;A	U,64a;C	J,80a;E	Q,L,J;E$20,J,H;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	80a,J;A	72a,M;A	64a,U;a3:D	M,F;A(J)(F),F;E$16,F,F;D	F,F;A	U,(J)(F)
g(f)
a4:
g(f)

TEXT ·Fn9538(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$28,H,J;D	J,J;A(G)(J),G;Z	G,a0;C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
g(f)
a0:
A	K,l1+12(FP)
C$24013374,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;E$28,F,K;r$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
g(f)
a2:C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a3;A	F,72a;C	J,80a;E$20,F,H;C	K,F;C$24013374,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a3:
A	l1+12(FP),H
E$8,H,K;D	K,K;C$262,L;A	L,(J)(K);D	H,H;A	F,(J)(H);E	G,F,F;E$20,F,F;D	F,F;u	l,(J)(F)
g(f)

TEXT ·Fn9560(SB),$80-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;E$28,H,L;D	L,L;A(J)(L),L;N	L,a4;E$16,H,L;D	L,L;A(J)(L),L;X$4,L,M;D	M,M;A(J)(M),M;Z	M,a2;X$8,L,Q;D	Q,Q;A(J)(Q),Q;E$12,M,M;D	M,M;A(J)(M),M;T	Q,M;v	a1;X$16,L,F;D	F,F;A(J)(F),F;N	F,a0;E$8,K,F;D	F,F;C$2,H;A	H,(J)(F)
g(f)
a0:E$8,F,F;D	F,F;A(J)(F),F;E$8,K,H;D	H,H;T$0,F;C$3,F;C$2,K;AF	NE,F,K,F;A	F,(J)(H)
g(f)
a1:C$9047372,H;S	a3;a2:C$9022647,H;a3:C	H,K;C	l,G;C	l,H;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13876(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5
g(f)
a4:C F,8a;P ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a6;a5:
g(f)
a6:
g(f)

TEXT ·Fn9718(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
u(F),AP;Z	H,a3;Z	K,a3
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),J;D	G,L;C	L,72a;A(J)(L),M;Z	M,a0;E$16,M,Q;D	Q,Q;A(J)(Q),Q;E	Q,K,U;E$4,G,Y;D	Y,Y;A(J)(Y),Y;T	U,Y;Aa	a2;S	a1;a0:C	K,U;a1:
C	F,m+0(FP)
A	U,68a;C	G,H;C	U,K;C	l,G;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn13743(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J;C	72a,L;A(J)(L),M;E$16,M,Y;D	Y,Y;A(J)(Y),Q
A	l0+8(FP),H
A	l1+12(FP),K
A	68a,U;a2:A	U,64a;C	J,80a;E	Q,M,J;E$20,J,J;C	K,G;C	H,K;C	J,H;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);C	72a,J;C	80a,L;A(L)(J),J;E$16,J,J;D	J,J;A	64a,M;A	M,(L)(J);a3:C	l,F
A F,r0+24(FP)
g(f)
a4:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn9726(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$68,H,J;D	J,J;A(K)(J),J;N	J,a0;C$1,F;S	a2;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
A	J,68a;E$72,H,G;D	G,G;A(K)(G),K;A	K,76a;E$28,K,K;r$-8,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a1;A	F,72a;C	J,80a;E$20,F,H;C	K,F;A	68a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a1:
A	l2+16(FP),H
D	H,L;A	F,(J)(L);E	G,F,G;E$20,G,G;D	G,G;u	l,(J)(G);C	H,G;C$262,F;C	J,K;a2:E$8,G,H;D	H,H;A	F,(K)(H);C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn9727(SB),$96-28
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;E$76,H,J;D	J,J;A(K)(J),J;N	J,a0;C$1,F;S	a2;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
A	J,68a;E$80,H,G;D	G,G;A(K)(G),K;A	K,76a;E$28,K,K;r$-8,K,H;C F,8a;A H,16a;P ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),J;E$16,F,L;D	L,L;A	76a,G;A	G,(J)(L);E$8,F,L;D	L,L;C	l,(J)(L);D	F,L;C$94489280513,M;C	M,(J)(L);Z	G,a1;A	F,72a;C	J,80a;E$20,F,H;C	K,F;A	68a,K;C F,8a;d(H,K),16a;A G,24a;P Hp27(SB);A	72a,F;A	76a,G;C	80a,J;a1:
A	l2+16(FP),H
D	H,L;A	F,(J)(L);E	G,F,G;E$20,G,G;D	G,G;u	l,(J)(G);C	H,G;C$262,F;C	J,K;a2:E$8,G,H;D	H,H;A	F,(K)(H);C	l,F
A F,r0+24(FP)
g(f)
a3:C	l,F
A F,r0+24(FP)
g(f)

TEXT ·Fn9739(SB),$64-20
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;E$48,H,J;D	J,J;A(G)(J),L;Z	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,48a;S	a2;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:
A	l0+8(FP),H
A	l1+12(FP),K
C	48a,J;A	32a,L;a2:E$8,L,M;D	M,M;A(G)(M),Q;A	Q,32a;E$76,H,U;D	U,U;A(G)(U),U;T$1,U;v	a3;D	L,U;A(G)(U),U;E$4,L,Y;D	Y,Y;A(G)(Y),Y;T	U,Y;AA	a3;E$16,K,Y;D	Y,Y;A(G)(Y),G;z	56(F),(Y,O);AC	O,G;AJ	a8;E	G<<4,Y,G;z(G),(G,AD);C	Ty4(SB),Y;AC	Y,G;v	a7;A	L,36a;C	M,40a;C(AD),G;C	K,H;C	U,K;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),G
A	l0+8(FP),H
A	l1+12(FP),K
C	48a,J;A	36a,L;C	40a,M;A	32a,Q;a3:A	l,(G)(M);D	L,M;C	l,(G)(M);E$16,K,M;D	M,M;A(G)(M),G;z	56(F),(M,U);AC	U,G;AJ	a6;E	G<<4,M,G;z(G),(G,AD);C	Ty4(SB),M;AC	M,G;v	a5;C(AD),G;C	K,H;C	L,K;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),G;A	32a,H;N	H,a1;C	48a,H;C	l,(G)(H);S	a0;a4:C	l,F
A F,r0+16(FP)
g(f)
a5:C	G,F;C	M,H;C	Ty2(SB),K;P	Tsig(SB);a6:P	Tbnd(SB);a7:C	G,F;C	Y,H;C	Ty2(SB),K;P	Tsig(SB);a8:P	Tbnd(SB);AT$0

TEXT ·Fn9751(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	ac;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$72,H,G;D	G,G;A(J)(G),G;Z	G,a1;C	F,G;S	a8;a1:E$16,H,G;D	G,G;A(J)(G),G;Z	G,a2;C	F,G;S	a8;a2:E$24,H,G;D	G,G;A(J)(G),G;Z	G,a3;C	F,G;S	a8;a3:E$28,H,G;D	G,G;A(J)(G),G;Z	G,a4;C	F,G;S	a8;a4:E$48,H,G;D	G,G;A(J)(G),L;N	L,a5;C	F,G;S	a8;a5:E$8,L,M;D	M,M;A(J)(M),M;Z	M,a6;C	F,G;S	a8;a6:D	L,M;A(J)(M),M;E$4,L,Q;D	Q,Q;A(J)(Q),Q;T	M,Q;AA	a7;C	F,G;S	a8;a7:E$16,K,M;D	M,M;A(J)(M),J;z	56(F),(M,Q);AC	Q,J;AJ	ab;E	J<<4,M,J;z(J),(J,AD);C	Ty4(SB),H;AC	H,J;v	aa
C	F,m+0(FP)
C	G,32a;C(AD),G;C	K,H;C	L,K;P(G)
C	m+0(FP),G
A	40(G),J;N	J,a9;C	32(G),F;C	32a,H;C	l,(F)(H);a8:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a9:
g(f)
aa:C	J,F;C	Ty2(SB),K;P	Tsig(SB);ab:P	Tbnd(SB);ac:AT$0;S	ac

TEXT ·Fn9842(SB),$48-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a6;a0:C	32(F),J;X$32,G,G;A	G,80(F);E$28,H,G;D	G,G;A(J)(G),G;N	G,a1;C	·_consts+384(SB),G;j(J)(G),G;AO$0,G,a1;C	·_consts+392(SB),G;j(J)(G),G;AW$0,G,a2;a1:C	·_consts+376(SB),G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a5;E	G<<4,J,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a4
C	F,m+0(FP)
C(AD),G;P(G)
C	m+0(FP),G
A	40(G),J;Z	J,a3
g(f)
a2:C	·_consts+400(SB),H;C(J)(H),H;E$8,K,G;D	G,G;C$4,L;A	L,(J)(G);D	K,K;C	H,(J)(K);C	F,G;a3:A	80(G),F;E$32,F,F;A	F,80(G)
g(f)
a4:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a5:P	Tbnd(SB);a6:AT$0;S	a6

TEXT ·Fn9845(SB),$64-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),J;X	J,G,J;T$65536,J;AU	a0;P Hp16(SB);S	a8;a0:C	32(F),J;X$32,G,G;A	G,80(F);C	·_consts+408(SB),G;A(J)(G),G;z	56(F),(J,L);AC	L,G;AJ	a7;E	G<<4,J,G;z(G),(G,AD);C	Ty4(SB),J;AC	J,G;v	a6
C	F,m+0(FP)
C(AD),G;P(G)
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),K;C	·_consts+416(SB),G;A(K)(G),G;E$4,G,J;D	J,J;A(K)(J),J;Z	J,a1;E$12,G,L;D	L,L;A(K)(L),L;E$8,G,G;D	G,G;A(K)(G),G;X$1,J,J;AL	G,L,J,G;S	a2;a1:C	l,G;a2:C	·_consts+424(SB),J;j(K)(J),K;T$1,K;v	a3;A	G,52a;C F,8a;P ·gcasmFwdFn10176(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;A	52a,G;a3:C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn10177(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a5;a4:
g(f)
a5:A	80(K),F;E$32,F,F;A	F,80(K)
g(f)
a6:C	G,F;C	J,H;C	Ty2(SB),K;P	Tsig(SB);a7:P	Tbnd(SB);a8:AT$0;S	a8

TEXT ·Fn9960(SB),$96-20
I
C m+0(FP),F
C l0+8(FP),H
C	32(F),K;A	80(F),G;A	G,64a;X$16,G,J;A	J,72a;A	J,80(F);X$8,G,J;D	J,J;X$8,G,G;A	G,76a;Al$1,H,G;C$-8543223759426509416,L;BE	L,G,G;Al$28,G,G;C	G,80a;C	G,(K)(J);C$30,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;A	F,68a
C	m+0(FP),F
A	76a,H;C$28255196,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn37814(SB);A 24a,F;A	68a,H;C$20,K;C$9222809,G;C	F,J
C	m+0(FP),F
C F,8a;d(H,K),16a;d(G,J),24a;P ·gcasmFwdFn37822(SB);A 32a,F
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),J
C	l0+8(FP),L
C	80a,M;C$1000000000,Q;MSUB	M,L,Q,L;A	72a,G;D	G,M;A	L,(J)(M);A	68a,J;E$19,J,H;C$8443156,K;C F,8a;d(H,K),16a;A G,24a;P ·gcasmFwdFn37959(SB);A 32a,F
C	m+0(FP),J
A	40(J),L;Z	L,a1;a0:C	l,F
A F,r0+16(FP)
g(f)
a1:C	32(J),H;A	68a,F;E$26,F,K;D	K,K;u	l,(H)(K);A	64a,H;A	H,80(J)
A F,r0+16(FP)
g(f)

TEXT ·Fn9986(SB),$128-24
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),J
C	32(F),L;A	80(F),M;A	M,96a;X$16,M,Q;A	Q,80(F);E$20,H,Q;D	Q,Q;A(L)(Q),L;Z	L,a0;C$24,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;A	F,88a
C	m+0(FP),K
C	32(K),G;E$4,F,J;D	J,J;C	J,112a;C	l,(G)(J);D	F,J;C$8884994,L;A	L,(G)(J);E$12,F,J;D	J,J;C	l,(G)(J);E$20,F,J;D	J,J;A	l,(G)(J);C	K,F;C$20,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),K
C	32(K),G;E$4,F,J;D	J,J;C$8,L;A	L,(G)(J);D	F,J;C$8857443,L;A	L,(G)(J);C	K,F;C$9393127,H;C$6,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn9952(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	84a,J;E$16,J,L;D	L,L;A	l,(G)(L);E$12,J,L;D	L,L;A	l,(G)(L);E$8,J,L;D	L,L;A	F,(G)(L);A	88a,L;E$8,L,M;S	a5;a0:C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;E$8,F,J;D	J,J;C$1,L;A	L,(G)(J);E$4,F,J;D	J,J;A	L,(G)(J)
A	l1+12(FP),J
E$4,J,J;D	J,J;A(G)(J),H;Z	H,a2;A	F,76a;C	J,112a;E$4,H,L;D	L,L;A(G)(L),L;Z	L,a1;D	H,L;A(G)(L),G;Z	G,a1;A	H,68a;C	K,F;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB);A	76a,F;A	68a,H
C	m+0(FP),K
C	112a,J;a1:C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;A	76a,F;C	112a,J;a2:E$12,F,H;D	H,H
A	l3+20(FP),L
A	L,(G)(H);D	F,H
A	l2+16(FP),L
A	L,(G)(H);A	F,(G)(J);a3:A	96a,F;A	F,80(K)
g(f)
a4:E$12,Q,M;a5:D	M,M;A(G)(M),Q;N	Q,a4;A	J,(G)(M)
A	l3+20(FP),G
E$2,G,G;D	G,G;C$2863311531,J;Ah	J,G,G;Al$33,G,G;AV$2,G,G;E$4,G,H;C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G
A	l3+20(FP),J
T$3,J;Aq	a6
A	l2+16(FP),L
C	F,H;C	L,M;S	ah;a6:C	F,H
A	l2+16(FP),L
a7:Z	J,aa;D	L,M;j(G)(M),M;C	M,Q;D	Q,Q;C	·_consts+432(SB),U;E	Q>>2,U,Q;D	Q,Q;j(G)(Q),Q;D	F,U;u	Q,(G)(U);As$4,M,$8,M;r$48,M,M;T$2,J;v	a8;E$3,F,J;D	J,J;C$61,Q;u	Q,(G)(J);E$1,L,J;D	J,J;j(G)(J),J;C	J,L;D	L,L;AN	L>>4,M,L;C	·_consts+432(SB),M;E	L,M,L;D	L,L;j(G)(L),L;E$1,F,M;D	M,M;u	L,(G)(M);As$2,J,$8,J;r$60,J,J;C	·_consts+432(SB),L;E	L,J,J;D	J,J;j(G)(J),J;E$2,F,L;D	L,L;u	J,(G)(L);S	a9;a8:E$2,F,J;D	J,J;C$15677,L;AG	L,(G)(J);C	·_consts+432(SB),J;E	J,M,J;D	J,J;j(G)(J),J;E$1,F,L;D	L,L;u	J,(G)(L);a9:E$4,F,F;aa:A	H,100a;D	F,J;u	l,(G)(J);A	96a,J;X$4,J,L;D	L,L;X	H,F,M;A	M,(G)(L);X$4,J,J;D	J,J;A(G)(J),G;A	G,92a;C	K,F;C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;E$8,F,J;D	J,J;C	J,104a;A	l,(G)(J);E$4,F,L;D	L,L;C$1,M;A	M,(G)(L);C	112a,L;A(G)(L),H;Z	H,ac;A	F,80a;E$4,H,M;D	M,M;A(G)(M),M;Z	M,ab;D	H,M;A(G)(M),G;Z	G,ab;A	H,72a;C	K,F;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB);A	80a,F;A	72a,H
C	m+0(FP),K
C	104a,J;C	112a,L;ab:C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	80a,F
C	m+0(FP),K
C	112a,L;ac:E$12,F,J;D	J,J;A	92a,M;A	M,(G)(J);D	F,J;A	100a,H;A	H,(G)(J);A	F,(G)(L);C	K,F;C$9357596,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn38006(SB);A 24a,F
C	m+0(FP),G
C	32(G),J;Z	F,ad;C	104a,K;C$1,L;A	L,(J)(K);ad:
A	l1+12(FP),K
E$12,K,K;S	af;ae:E$16,L,K;af:D	K,K;A(J)(K),L;N	L,ae;A	88a,L;A	L,(J)(K);C	G,F
A	l2+16(FP),H
C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),K
S	a3;ag:C	Q,F;ah:D	L,Q;j(G)(Q),Q;C	Q,U;D	U,U;C	·_consts+432(SB),Y;E	U>>2,Y,U;D	U,U;j(G)(U),U;D	F,Y;u	U,(G)(Y);E$1,L,U;D	U,U;j(G)(U),U;C	U,Y;As$4,Q,$8,Q;r$48,Q,Q;D	Y,Y;AN	Y>>4,Q,Q;C	·_consts+432(SB),Y;E	Q,Y,Q;D	Q,Q;j(G)(Q),Q;E$1,F,Y;D	Y,Y;u	Q,(G)(Y);E$2,L,Q;D	Q,Q;j(G)(Q),Q;C	Q,Y;r$63,Q,Q;C	·_consts+432(SB),O;E	O,Q,Q;D	Q,Q;j(G)(Q),Q;E$3,F,O;D	O,O;u	Q,(G)(O);As$2,U,$8,Q;r$60,Q,Q;D	Y,U;AN	U>>6,Q,Q;C	·_consts+432(SB),U;E	U,Q,Q;D	Q,Q;j(G)(Q),Q;E$2,F,U;D	U,U;u	Q,(G)(U);E$3,L,L;E$4,F,Q;X$3,J,J;T$2,J;Aa	ag;C	Q,F;S	a7

TEXT ·Fn9995(SB),$96-16
I
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
u(F),AP;C	K,H;C F,8a;A H,16a;P ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C$16,H;C F,8a;A H,16a;P ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a
C	m+0(FP),K
C	32(K),G;E$4,F,J;D	J,J;C$1,L;C	L,(G)(J)
A	l0+8(FP),J
E$4,J,J;D	J,J;A(G)(J),H;Z	H,a1;C	J,80a;E$4,H,L;D	L,L;A(G)(L),L;Z	L,a0;D	H,L;A(G)(L),G;Z	G,a0;A	H,72a;C	K,F;C	G,H;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB);A	76a,F;A	72a,H
C	m+0(FP),K
C	80a,J;a0:C	K,F;C F,8a;A H,16a;P ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	76a,F
C	m+0(FP),K
C	80a,J;a1:E$12,F,L;D	L,L;A	68a,M;A	M,(G)(L);D	F,L
A	l1+12(FP),H
A	H,(G)(L);A	F,(G)(J);C	K,F;C$9357596,K;C F,8a;d(H,K),16a;P ·gcasmFwdFn38006(SB);A 24a,F;Z	F,a2
C	m+0(FP),F
C	32(F),F;A	76a,H;E$8,H,H;D	H,H;C$1,K;A	K,(F)(H);a2:
g(f)

DATA ·gcf64_c048000000000000+0(SB)/8,$0xc048000000000000
GLOBL ·gcf64_c048000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_beb0c6f7a0b5ed8d+0(SB)/8,$0xbeb0c6f7a0b5ed8d
GLOBL ·gcf64_beb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41a3c68000000000+0(SB)/8,$0x41a3c68000000000
GLOBL ·gcf64_41a3c68000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c00921fb54442d18+0(SB)/8,$0xc00921fb54442d18
GLOBL ·gcf64_c00921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_bca1a62633145c07+0(SB)/8,$0xbca1a62633145c07
GLOBL ·gcf64_bca1a62633145c07(SB),RODATA|NOPTR,$8
TEXT ·Fn21683_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn21683(SB),F
C F,ret+0(FP)
g
TEXT ·Fn23702_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn23702(SB),F
C F,ret+0(FP)
g
TEXT ·Fn5355_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn5355(SB),F
C F,ret+0(FP)
g
TEXT ·Fn5561_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn5561(SB),F
C F,ret+0(FP)
g
